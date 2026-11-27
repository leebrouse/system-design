package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"shortlink/internal/auth"
	"shortlink/internal/cache"
	"shortlink/internal/config"
	"shortlink/internal/domain"
	"shortlink/internal/events"
	"shortlink/internal/links"
	"shortlink/internal/ratelimit"
)

type Dependencies struct {
	Config    config.Config
	DB        *gorm.DB
	Redis     *redis.Client
	Publisher events.Publisher
}

type Handler struct {
	cfg       config.Config
	db        *gorm.DB
	redis     *redis.Client
	auth      *auth.Service
	links     *links.Service
	publisher events.Publisher
	limiter   *ratelimit.Limiter
}

func NewRouter(deps Dependencies) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	_ = router.SetTrustedProxies([]string{
		"127.0.0.1",
		"::1",
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
	})

	handler := &Handler{
		cfg:       deps.Config,
		db:        deps.DB,
		redis:     deps.Redis,
		auth:      auth.NewService(deps.DB, deps.Redis, deps.Config.SessionTTL, deps.Config.RegistrationEnabled),
		publisher: deps.Publisher,
		limiter:   ratelimit.NewLimiter(deps.Redis),
	}
	router.Use(handler.originGuard)
	linkCache := cache.NewLinkCache(deps.Redis, deps.Config.LinkCacheTTL, deps.Config.NegativeCacheTTL)
	handler.links = links.NewService(
		deps.DB,
		linkCache,
		links.URLPolicy{SelfHost: deps.Config.PublicHost, AllowPrivate: deps.Config.AllowPrivateURLs},
		deps.Config.PublicBaseURL,
	)
	api := router.Group("/api/v1")
	{
		api.GET("/healthz", handler.health)
		api.GET("/readyz", handler.readiness)
		api.POST("/auth/register", handler.register)
		api.POST("/auth/login", handler.login)
		api.POST("/auth/logout", handler.logout)
		api.GET("/auth/me", handler.authenticate(), handler.me)
		api.GET("/dashboard", handler.authenticate(), handler.dashboard)
		api.POST("/links", handler.authenticate(), handler.createLink)
		api.GET("/links", handler.authenticate(), handler.listLinks)
		api.GET("/links/:code", handler.authenticate(), handler.getLink)
		api.PATCH("/links/:code", handler.authenticate(), handler.updateLink)
		api.DELETE("/links/:code", handler.authenticate(), handler.deleteLink)
		api.GET("/links/:code/stats", handler.authenticate(), handler.linkStats)
	}
	router.GET("/healthz", handler.health)
	router.GET("/readyz", handler.readiness)
	router.NoRoute(handler.notFound)
	return router
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&domain.User{},
		&domain.Link{},
		&domain.ClickEvent{},
		&domain.ClickAggregate{},
	)
}

func (h *Handler) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) readiness(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	sqlDB, err := h.db.DB()
	if err != nil || sqlDB.PingContext(ctx) != nil {
		writeError(c, http.StatusServiceUnavailable, "not_ready", "数据库尚未就绪")
		return
	}
	redisStatus := "ready"
	if err := h.redis.Ping(ctx).Err(); err != nil {
		redisStatus = "degraded"
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "ready",
		"redis":  redisStatus,
	})
}

func (h *Handler) register(c *gin.Context) {
	if !h.enforceRateLimit(c, "register", c.ClientIP(), h.cfg.RegisterRateLimit, h.cfg.AuthRateWindow, false) {
		return
	}
	var request struct {
		Email       string `json:"email"`
		DisplayName string `json:"display_name"`
		Password    string `json:"password"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_json", "请求内容格式不正确")
		return
	}
	user, err := h.auth.Register(c.Request.Context(), auth.RegisterInput{
		Email:       request.Email,
		DisplayName: request.DisplayName,
		Password:    request.Password,
	})
	if err != nil {
		h.writeAuthError(c, err)
		return
	}
	c.JSON(http.StatusCreated, userResponse(user))
}

func (h *Handler) login(c *gin.Context) {
	if !h.enforceRateLimit(c, "login", c.ClientIP(), h.cfg.LoginRateLimit, h.cfg.AuthRateWindow, false) {
		return
	}
	var request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_json", "请求内容格式不正确")
		return
	}
	user, token, err := h.auth.Login(c.Request.Context(), request.Email, request.Password)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			writeError(c, http.StatusUnauthorized, "invalid_credentials", "邮箱或密码不正确")
			return
		}
		writeError(c, http.StatusServiceUnavailable, "auth_unavailable", "登录服务暂时不可用")
		return
	}
	h.setSessionCookie(c, token)
	c.JSON(http.StatusOK, userResponse(user))
}

func (h *Handler) logout(c *gin.Context) {
	token, _ := c.Cookie(h.cfg.CookieName)
	if err := h.auth.Logout(c.Request.Context(), token); err != nil {
		writeError(c, http.StatusServiceUnavailable, "auth_unavailable", "退出服务暂时不可用")
		return
	}
	h.clearSessionCookie(c)
	c.Status(http.StatusNoContent)
}

func (h *Handler) me(c *gin.Context) {
	user := currentUser(c)
	c.JSON(http.StatusOK, userResponse(user))
}

func (h *Handler) createLink(c *gin.Context) {
	user := currentUser(c)
	if !h.enforceRateLimit(c, "create", strconv.FormatUint(uint64(user.ID), 10), h.cfg.CreateRateLimit, h.cfg.CreateRateWindow, false) {
		return
	}
	var request struct {
		LongURL     string  `json:"long_url"`
		CustomAlias string  `json:"custom_alias"`
		ExpiresAt   *string `json:"expires_at"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_json", "请求内容格式不正确")
		return
	}
	expiresAt, err := parseOptionalTime(request.ExpiresAt)
	if err != nil {
		writeError(c, http.StatusUnprocessableEntity, "validation_error", "过期时间格式不正确")
		return
	}
	link, err := h.links.Create(c.Request.Context(), links.CreateInput{
		OwnerID:     user.ID,
		LongURL:     request.LongURL,
		CustomAlias: strings.TrimSpace(request.CustomAlias),
		ExpiresAt:   expiresAt,
	})
	if err != nil {
		h.writeLinkError(c, err)
		return
	}
	c.JSON(http.StatusCreated, h.linkResponse(links.LinkView{
		Link:   *link,
		Status: link.EffectiveStatus(time.Now().UTC()),
	}))
}

func (h *Handler) listLinks(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	result, err := h.links.List(c.Request.Context(), links.ListInput{
		OwnerID:  currentUser(c).ID,
		Query:    c.Query("q"),
		Status:   c.Query("status"),
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "读取链接失败")
		return
	}
	items := make([]gin.H, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, h.linkResponse(item))
	}
	c.JSON(http.StatusOK, gin.H{
		"items":     items,
		"total":     result.Total,
		"page":      result.Page,
		"page_size": result.PageSize,
	})
}

func (h *Handler) getLink(c *gin.Context) {
	item, err := h.links.Get(c.Request.Context(), currentUser(c).ID, c.Param("code"))
	if err != nil {
		h.writeLinkError(c, err)
		return
	}
	c.JSON(http.StatusOK, h.linkResponse(item))
}

func (h *Handler) updateLink(c *gin.Context) {
	var request struct {
		LongURL     *string `json:"long_url"`
		IsActive    *bool   `json:"is_active"`
		ExpiresAt   *string `json:"expires_at"`
		ClearExpiry bool    `json:"clear_expiry"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_json", "请求内容格式不正确")
		return
	}
	expiresAt, err := parseOptionalTime(request.ExpiresAt)
	if err != nil {
		writeError(c, http.StatusUnprocessableEntity, "validation_error", "过期时间格式不正确")
		return
	}
	item, err := h.links.Update(c.Request.Context(), currentUser(c).ID, c.Param("code"), links.UpdateInput{
		LongURL:     request.LongURL,
		IsActive:    request.IsActive,
		ExpiresAt:   expiresAt,
		ClearExpiry: request.ClearExpiry,
		UpdatedBy:   currentUser(c).ID,
	})
	if err != nil {
		h.writeLinkError(c, err)
		return
	}
	c.JSON(http.StatusOK, h.linkResponse(item))
}

func (h *Handler) deleteLink(c *gin.Context) {
	if err := h.links.Delete(c.Request.Context(), currentUser(c).ID, c.Param("code")); err != nil {
		h.writeLinkError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) linkStats(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "30"))
	stats, err := h.links.Stats(c.Request.Context(), currentUser(c).ID, c.Param("code"), days)
	if err != nil {
		h.writeLinkError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"link":         h.linkResponse(links.LinkView{Link: stats.Link, Status: stats.Status, TotalClicks: stats.TotalClicks}),
		"total_clicks": stats.TotalClicks,
		"days":         stats.Days,
	})
}

func (h *Handler) dashboard(c *gin.Context) {
	summary, err := h.links.Dashboard(c.Request.Context(), currentUser(c).ID)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal_error", "读取概览失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"total_links":   summary.TotalLinks,
		"active_links":  summary.ActiveLinks,
		"today_clicks":  summary.TodayClicks,
		"recent_clicks": summary.RecentClicks,
	})
}

func (h *Handler) authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(h.cfg.CookieName)
		if err != nil {
			writeError(c, http.StatusUnauthorized, "unauthenticated", "请先登录")
			c.Abort()
			return
		}
		user, err := h.auth.Authenticate(c.Request.Context(), token)
		if err != nil {
			writeError(c, http.StatusUnauthorized, "unauthenticated", "请先登录")
			c.Abort()
			return
		}
		c.Set("current_user", user)
		c.Next()
	}
}

func (h *Handler) originGuard(c *gin.Context) {
	c.Header("X-Content-Type-Options", "nosniff")
	switch c.Request.Method {
	case http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete:
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 128<<10)
		origin := c.GetHeader("Origin")
		if !originAllowed(c, origin, h.cfg.AllowedOrigins) {
			writeError(c, http.StatusForbidden, "origin_forbidden", "请求来源不受信任")
			c.Abort()
			return
		}
	}
	c.Next()
}

func (h *Handler) enforceRateLimit(c *gin.Context, scope, subject string, limit int, window time.Duration, failOpen bool) bool {
	allowed, err := h.limiter.Allow(c.Request.Context(), scope, subject, limit, window)
	if err != nil {
		if failOpen {
			return true
		}
		writeError(c, http.StatusServiceUnavailable, "rate_limit_unavailable", "请求保护服务暂时不可用")
		return false
	}
	if !allowed {
		writeError(c, http.StatusTooManyRequests, "rate_limited", "请求过于频繁，请稍后重试")
		return false
	}
	return true
}

func (h *Handler) notFound(c *gin.Context) {
	if c.Request.Method == http.MethodGet {
		code := strings.Trim(c.Request.URL.Path, "/")
		if code != "" && !strings.Contains(code, "/") {
			h.redirect(c, code)
			return
		}
	}
	writeError(c, http.StatusNotFound, "not_found", "请求的资源不存在")
}

func (h *Handler) redirect(c *gin.Context, code string) {
	if !h.enforceRateLimit(c, "redirect", c.ClientIP(), h.cfg.RedirectRateLimit, h.cfg.RedirectRateWindow, true) {
		return
	}
	link, err := h.links.Resolve(c.Request.Context(), code)
	if err != nil {
		h.writeLinkError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store, private")
	c.Header("Location", link.LongURL)
	c.Status(http.StatusFound)
	if h.publisher != nil {
		h.publisher.Enqueue(events.ClickEvent{
			EventID:    uuid.NewString(),
			LinkID:     link.ID,
			Code:       link.Code,
			OwnerID:    link.OwnerID,
			OccurredAt: time.Now().UTC(),
			RequestID:  uuid.NewString(),
			IPHash:     hashIP(c.ClientIP(), h.cfg.IPHashSalt),
			UserAgent:  c.Request.UserAgent(),
			Referer:    c.Request.Referer(),
		})
	}
}

func (h *Handler) writeLinkError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, links.ErrNotFound):
		writeError(c, http.StatusNotFound, "not_found", "短链不存在")
	case errors.Is(err, links.ErrGone):
		writeError(c, http.StatusGone, "link_gone", "短链已失效")
	case errors.Is(err, links.ErrAliasConflict):
		writeError(c, http.StatusConflict, "alias_conflict", "该别名已被占用")
	case errors.Is(err, links.ErrReservedAlias):
		writeError(c, http.StatusUnprocessableEntity, "reserved_alias", "该别名不可使用")
	case errors.Is(err, links.ErrInvalidAlias):
		writeError(c, http.StatusUnprocessableEntity, "invalid_alias", "别名需为 4 到 16 位 URL 安全字符")
	case errors.Is(err, links.ErrInvalidURL),
		errors.Is(err, links.ErrUnsupportedScheme),
		errors.Is(err, links.ErrCredentialsInURL),
		errors.Is(err, links.ErrSelfReference),
		errors.Is(err, links.ErrPrivateAddress),
		errors.Is(err, links.ErrUnresolvableHost),
		errors.Is(err, links.ErrURLTooLong):
		writeError(c, http.StatusUnprocessableEntity, "invalid_target", err.Error())
	case errors.Is(err, links.ErrCodeExhausted):
		writeError(c, http.StatusServiceUnavailable, "code_exhausted", "暂时无法分配短码")
	default:
		writeError(c, http.StatusInternalServerError, "internal_error", "服务暂时不可用")
	}
}

func (h *Handler) linkResponse(item links.LinkView) gin.H {
	link := item.Link
	return gin.H{
		"id":               link.ID,
		"code":             link.Code,
		"short_url":        h.links.PublicURL(link.Code),
		"long_url":         link.LongURL,
		"status":           item.Status,
		"is_active":        link.IsActive,
		"is_custom_alias":  link.IsCustomAlias,
		"expires_at":       link.ExpiresAt,
		"created_at":       link.CreatedAt,
		"updated_at":       link.UpdatedAt,
		"last_modified_by": link.LastModifiedBy,
		"total_clicks":     item.TotalClicks,
	}
}

func parseOptionalTime(raw *string) (*time.Time, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	value, err := time.Parse(time.RFC3339, strings.TrimSpace(*raw))
	if err != nil {
		return nil, err
	}
	utc := value.UTC()
	return &utc, nil
}

func hashIP(ip, salt string) string {
	digest := sha256.Sum256([]byte(salt + ":" + ip))
	return hex.EncodeToString(digest[:])
}

func (h *Handler) writeAuthError(c *gin.Context, err error) {
	var validationError *auth.ValidationError
	switch {
	case errors.As(err, &validationError):
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": gin.H{
				"code":    "validation_error",
				"message": validationError.Message,
				"field":   validationError.Field,
			},
		})
	case errors.Is(err, auth.ErrEmailTaken):
		writeError(c, http.StatusConflict, "email_taken", "该邮箱已注册")
	case errors.Is(err, auth.ErrRegistrationDisabled):
		writeError(c, http.StatusForbidden, "registration_disabled", "当前环境未开放注册")
	default:
		writeError(c, http.StatusInternalServerError, "internal_error", "服务暂时不可用")
	}
}

func (h *Handler) setSessionCookie(c *gin.Context, token string) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     h.cfg.CookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(h.cfg.SessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   h.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handler) clearSessionCookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     h.cfg.CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func currentUser(c *gin.Context) *domain.User {
	value, _ := c.Get("current_user")
	user, _ := value.(*domain.User)
	return user
}

func userResponse(user *domain.User) gin.H {
	if user == nil {
		return nil
	}
	return gin.H{
		"id":           user.ID,
		"email":        user.Email,
		"display_name": user.DisplayName,
		"role":         user.Role,
	}
}

func writeError(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{
		"error": gin.H{
			"code":    code,
			"message": message,
		},
	})
}

func originAllowed(c *gin.Context, origin string, allowed []string) bool {
	if origin == "" {
		return false
	}
	for _, candidate := range allowed {
		if strings.EqualFold(strings.TrimRight(candidate, "/"), strings.TrimRight(origin, "/")) {
			return true
		}
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Host == "" {
		return false
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return false
	}

	requestScheme := firstHeaderValue(c.GetHeader("X-Forwarded-Proto"))
	if requestScheme == "" {
		if c.Request.TLS != nil {
			requestScheme = "https"
		} else {
			requestScheme = "http"
		}
	}
	requestHost := firstHeaderValue(c.GetHeader("X-Forwarded-Host"))
	if requestHost == "" {
		requestHost = c.Request.Host
	}
	if !strings.EqualFold(scheme, requestScheme) {
		return false
	}
	return canonicalAuthority(parsed.Host, scheme) == canonicalAuthority(requestHost, requestScheme)
}

func canonicalAuthority(authority, scheme string) string {
	authority = strings.ToLower(strings.TrimSpace(authority))
	parsed, err := url.Parse("//" + authority)
	if err != nil || parsed.Hostname() == "" {
		return ""
	}
	port := parsed.Port()
	if port == "" {
		if scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	return net.JoinHostPort(strings.TrimSuffix(parsed.Hostname(), "."), port)
}

func firstHeaderValue(value string) string {
	first, _, _ := strings.Cut(value, ",")
	return strings.ToLower(strings.TrimSpace(first))
}
