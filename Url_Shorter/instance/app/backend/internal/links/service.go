package links

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
	"gorm.io/gorm"

	"shortlink/internal/cache"
	"shortlink/internal/domain"
)

const (
	maxCodeRetries  = 5
	defaultPageSize = 20
	maxPageSize     = 100
)

var (
	ErrNotFound      = errors.New("short link not found")
	ErrGone          = errors.New("short link is no longer available")
	ErrAliasConflict = errors.New("custom alias is already in use")
	ErrCodeExhausted = errors.New("could not allocate a unique short code")
)

type Service struct {
	db            *gorm.DB
	cache         *cache.LinkCache
	urlPolicy     URLPolicy
	publicBaseURL string
	group         singleflight.Group
	codeLocks     sync.Map
}

func NewService(db *gorm.DB, linkCache *cache.LinkCache, urlPolicy URLPolicy, publicBaseURL string) *Service {
	return &Service{
		db:            db,
		cache:         linkCache,
		urlPolicy:     urlPolicy,
		publicBaseURL: strings.TrimRight(publicBaseURL, "/"),
	}
}

type CreateInput struct {
	OwnerID     uint
	LongURL     string
	CustomAlias string
	ExpiresAt   *time.Time
}

type UpdateInput struct {
	LongURL     *string
	IsActive    *bool
	ExpiresAt   *time.Time
	ClearExpiry bool
	UpdatedBy   uint
}

type ListInput struct {
	OwnerID  uint
	Query    string
	Status   string
	Page     int
	PageSize int
}

type LinkView struct {
	Link        domain.Link
	TotalClicks int64
	Status      string
}

type Page struct {
	Items    []LinkView
	Total    int64
	Page     int
	PageSize int
}

type DailyClicks struct {
	Day   string `json:"day"`
	Count int64  `json:"count"`
}

type Stats struct {
	Link        domain.Link
	Status      string
	TotalClicks int64
	Days        []DailyClicks
}

type Dashboard struct {
	TotalLinks   int64
	ActiveLinks  int64
	TodayClicks  int64
	RecentClicks int64
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*domain.Link, error) {
	longURL, err := s.urlPolicy.ValidateContext(ctx, input.LongURL)
	if err != nil {
		return nil, err
	}

	if input.CustomAlias != "" {
		if err := ValidateAlias(input.CustomAlias); err != nil {
			return nil, err
		}
		lock := s.lockFor(input.CustomAlias)
		lock.Lock()
		defer lock.Unlock()
		link := &domain.Link{
			Code:           input.CustomAlias,
			LongURL:        longURL,
			OwnerID:        input.OwnerID,
			IsActive:       true,
			IsCustomAlias:  true,
			ExpiresAt:      input.ExpiresAt,
			LastModifiedBy: input.OwnerID,
			Version:        1,
		}
		if err := s.db.WithContext(ctx).Create(link).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return nil, ErrAliasConflict
			}
			return nil, fmt.Errorf("create custom link: %w", err)
		}
		if err := s.updateCacheState(ctx, link.Code, link.Version); err != nil {
			return nil, fmt.Errorf("update new custom link cache state: %w", err)
		}
		return link, nil
	}

	for attempt := 1; attempt <= maxCodeRetries; attempt++ {
		code, err := GenerateCode()
		if err != nil {
			return nil, fmt.Errorf("generate code: %w", err)
		}
		lock := s.lockFor(code)
		lock.Lock()
		link := &domain.Link{
			Code:           code,
			LongURL:        longURL,
			OwnerID:        input.OwnerID,
			IsActive:       true,
			ExpiresAt:      input.ExpiresAt,
			LastModifiedBy: input.OwnerID,
			Version:        1,
		}
		if err := s.db.WithContext(ctx).Create(link).Error; err == nil {
			lock.Unlock()
			if err := s.updateCacheState(ctx, link.Code, link.Version); err != nil {
				return nil, fmt.Errorf("update new link cache state: %w", err)
			}
			return link, nil
		} else if !errors.Is(err, gorm.ErrDuplicatedKey) {
			lock.Unlock()
			return nil, fmt.Errorf("create link: %w", err)
		} else {
			lock.Unlock()
			slog.Warn("short code collision", "attempt", attempt, "code", code)
		}
	}
	slog.Error("short code allocation exhausted", "attempts", maxCodeRetries)
	return nil, ErrCodeExhausted
}

func (s *Service) List(ctx context.Context, input ListInput) (Page, error) {
	page := input.Page
	if page < 1 {
		page = 1
	}
	pageSize := input.PageSize
	if pageSize < 1 {
		pageSize = defaultPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}

	query := s.db.WithContext(ctx).Model(&domain.Link{}).Where("owner_id = ?", input.OwnerID)
	if search := strings.TrimSpace(input.Query); search != "" {
		like := "%" + search + "%"
		query = query.Where("code ILIKE ? OR long_url ILIKE ?", like, like)
	}
	now := time.Now().UTC()
	switch input.Status {
	case "active":
		query = query.Where("is_active = ? AND (expires_at IS NULL OR expires_at > ?)", true, now)
	case "disabled":
		query = query.Where("is_active = ? AND (expires_at IS NULL OR expires_at > ?)", false, now)
	case "expired":
		query = query.Where("expires_at IS NOT NULL AND expires_at <= ?", now)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return Page{}, fmt.Errorf("count links: %w", err)
	}

	var links []domain.Link
	if err := query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&links).Error; err != nil {
		return Page{}, fmt.Errorf("list links: %w", err)
	}
	clicks, err := s.clickCounts(ctx, linkIDs(links))
	if err != nil {
		return Page{}, err
	}
	items := make([]LinkView, 0, len(links))
	for _, link := range links {
		items = append(items, LinkView{
			Link:        link,
			TotalClicks: clicks[link.ID],
			Status:      link.EffectiveStatus(now),
		})
	}
	return Page{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *Service) Get(ctx context.Context, ownerID uint, code string) (LinkView, error) {
	var link domain.Link
	err := s.db.WithContext(ctx).Where("owner_id = ? AND code = ?", ownerID, code).First(&link).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return LinkView{}, ErrNotFound
		}
		return LinkView{}, fmt.Errorf("get link: %w", err)
	}
	clicks, err := s.clickCounts(ctx, []uint{link.ID})
	if err != nil {
		return LinkView{}, err
	}
	return LinkView{
		Link:        link,
		TotalClicks: clicks[link.ID],
		Status:      link.EffectiveStatus(time.Now().UTC()),
	}, nil
}

func (s *Service) Update(ctx context.Context, ownerID uint, code string, input UpdateInput) (LinkView, error) {
	lock := s.lockFor(code)
	lock.Lock()
	defer lock.Unlock()
	var link domain.Link
	err := s.db.WithContext(ctx).Where("owner_id = ? AND code = ?", ownerID, code).First(&link).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return LinkView{}, ErrNotFound
		}
		return LinkView{}, fmt.Errorf("find link to update: %w", err)
	}

	updates := map[string]any{
		"last_modified_by": input.UpdatedBy,
	}
	if input.LongURL != nil {
		longURL, err := s.urlPolicy.ValidateContext(ctx, *input.LongURL)
		if err != nil {
			return LinkView{}, err
		}
		updates["long_url"] = longURL
	}
	if input.IsActive != nil {
		updates["is_active"] = *input.IsActive
	}
	switch {
	case input.ClearExpiry:
		updates["expires_at"] = nil
	case input.ExpiresAt != nil:
		updates["expires_at"] = *input.ExpiresAt
	}
	updates["version"] = gorm.Expr("version + 1")
	if err := s.db.WithContext(ctx).Model(&link).Updates(updates).Error; err != nil {
		return LinkView{}, fmt.Errorf("update link: %w", err)
	}
	if err := s.updateCacheState(ctx, code, link.Version+1); err != nil {
		return LinkView{}, fmt.Errorf("update link cache state: %w", err)
	}
	return s.Get(ctx, ownerID, code)
}

func (s *Service) Delete(ctx context.Context, ownerID uint, code string) error {
	lock := s.lockFor(code)
	lock.Lock()
	defer lock.Unlock()
	result := s.db.WithContext(ctx).Where("owner_id = ? AND code = ?", ownerID, code).Delete(&domain.Link{})
	if result.Error != nil {
		return fmt.Errorf("delete link: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	if err := s.deleteCacheState(ctx, code); err != nil {
		return fmt.Errorf("delete link cache state: %w", err)
	}
	return nil
}

func (s *Service) Resolve(ctx context.Context, code string) (*domain.Link, error) {
	if !validLookupCode(code) {
		return nil, ErrNotFound
	}
	lock := s.lockFor(code)
	lock.RLock()
	defer lock.RUnlock()
	if s.cache.IsMissing(ctx, code) {
		return nil, ErrNotFound
	}
	if cached, err := s.cache.Get(ctx, code); err == nil {
		currentVersion, versionErr := s.cache.CurrentVersion(ctx, code)
		if versionErr == nil && currentVersion == uintVersion(cached.Version) {
			return resolvedFromCache(cached)
		}
	}

	value, err, _ := s.group.Do(code, func() (any, error) {
		var link domain.Link
		err := s.db.WithContext(ctx).Unscoped().Where("code = ?", code).First(&link).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			_ = s.cache.MarkMissing(ctx, code)
			return nil, ErrNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("resolve link: %w", err)
		}
		if link.DeletedAt.Valid {
			return nil, ErrGone
		}
		_ = s.cache.RecordVersion(ctx, link.Code, link.Version)
		if setErr := s.cache.Set(ctx, &link); setErr != nil {
			_ = setErr
		}
		return &link, nil
	})
	if err != nil {
		return nil, err
	}
	link := cachedFromLink(value.(*domain.Link))
	return resolvedFromCache(&link)
}

func (s *Service) Stats(ctx context.Context, ownerID uint, code string, days int) (Stats, error) {
	if days < 1 || days > 90 {
		days = 30
	}
	view, err := s.Get(ctx, ownerID, code)
	if err != nil {
		return Stats{}, err
	}
	now := time.Now().UTC()
	start := startOfDay(now).AddDate(0, 0, -(days - 1))
	var rows []domain.ClickAggregate
	if err := s.db.WithContext(ctx).
		Where("link_id = ? AND day >= ?", view.Link.ID, start.Format("2006-01-02")).
		Order("day ASC").
		Find(&rows).Error; err != nil {
		return Stats{}, fmt.Errorf("query stats: %w", err)
	}
	counts := make(map[string]int64, len(rows))
	for _, row := range rows {
		counts[row.Day] = row.ClickCount
	}
	result := make([]DailyClicks, 0, days)
	for day := start; !day.After(startOfDay(now)); day = day.AddDate(0, 0, 1) {
		key := day.Format("2006-01-02")
		result = append(result, DailyClicks{Day: key, Count: counts[key]})
	}
	return Stats{
		Link:        view.Link,
		Status:      view.Status,
		TotalClicks: view.TotalClicks,
		Days:        result,
	}, nil
}

func (s *Service) Dashboard(ctx context.Context, ownerID uint) (Dashboard, error) {
	now := time.Now().UTC()
	var dashboard Dashboard
	if err := s.db.WithContext(ctx).Model(&domain.Link{}).
		Where("owner_id = ?", ownerID).
		Count(&dashboard.TotalLinks).Error; err != nil {
		return Dashboard{}, fmt.Errorf("count total links: %w", err)
	}
	if err := s.db.WithContext(ctx).Model(&domain.Link{}).
		Where("owner_id = ? AND is_active = ? AND (expires_at IS NULL OR expires_at > ?)", ownerID, true, now).
		Count(&dashboard.ActiveLinks).Error; err != nil {
		return Dashboard{}, fmt.Errorf("count active links: %w", err)
	}
	today := startOfDay(now).Format("2006-01-02")
	if err := s.sumClicks(ctx, ownerID, today, &dashboard.TodayClicks); err != nil {
		return Dashboard{}, err
	}
	recentStart := startOfDay(now).AddDate(0, 0, -29).Format("2006-01-02")
	if err := s.sumClicks(ctx, ownerID, recentStart, &dashboard.RecentClicks); err != nil {
		return Dashboard{}, err
	}
	return dashboard, nil
}

func (s *Service) PublicURL(code string) string {
	return s.publicBaseURL + "/" + code
}

func (s *Service) sumClicks(ctx context.Context, ownerID uint, start string, target *int64) error {
	err := s.db.WithContext(ctx).
		Model(&domain.ClickAggregate{}).
		Select("COALESCE(SUM(click_aggregates.click_count), 0)").
		Joins("JOIN links ON links.id = click_aggregates.link_id").
		Where("links.owner_id = ? AND links.deleted_at IS NULL AND click_aggregates.day >= ?", ownerID, start).
		Scan(target).Error
	if err != nil {
		return fmt.Errorf("sum clicks: %w", err)
	}
	return nil
}

func (s *Service) clickCounts(ctx context.Context, ids []uint) (map[uint]int64, error) {
	result := make(map[uint]int64, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var rows []struct {
		LinkID      uint
		TotalClicks int64
	}
	err := s.db.WithContext(ctx).
		Model(&domain.ClickAggregate{}).
		Select("link_id, COALESCE(SUM(click_count), 0) AS total_clicks").
		Where("link_id IN ?", ids).
		Group("link_id").
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("query click counts: %w", err)
	}
	for _, row := range rows {
		result[row.LinkID] = row.TotalClicks
	}
	return result, nil
}

func linkIDs(links []domain.Link) []uint {
	ids := make([]uint, 0, len(links))
	for _, link := range links {
		ids = append(ids, link.ID)
	}
	return ids
}

func validLookupCode(code string) bool {
	if len(code) < 4 || len(code) > 16 {
		return false
	}
	for _, char := range code {
		if (char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '_' || char == '-' {
			continue
		}
		return false
	}
	return true
}

func cachedFromLink(link *domain.Link) cache.CachedLink {
	return cache.CachedLink{
		ID:        link.ID,
		Code:      link.Code,
		LongURL:   link.LongURL,
		OwnerID:   link.OwnerID,
		IsActive:  link.IsActive,
		ExpiresAt: link.ExpiresAt,
		Version:   link.Version,
	}
}

func resolvedFromCache(link *cache.CachedLink) (*domain.Link, error) {
	if !link.IsActive {
		return nil, ErrGone
	}
	if link.ExpiresAt != nil && !link.ExpiresAt.After(time.Now().UTC()) {
		return nil, ErrGone
	}
	return &domain.Link{
		ID:        link.ID,
		Code:      link.Code,
		LongURL:   link.LongURL,
		OwnerID:   link.OwnerID,
		IsActive:  link.IsActive,
		ExpiresAt: link.ExpiresAt,
		Version:   link.Version,
	}, nil
}

func startOfDay(value time.Time) time.Time {
	value = value.UTC()
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}

func (s *Service) lockFor(code string) *sync.RWMutex {
	value, _ := s.codeLocks.LoadOrStore(code, &sync.RWMutex{})
	return value.(*sync.RWMutex)
}

func (s *Service) invalidate(ctx context.Context, code string) error {
	err := s.cache.Invalidate(ctx, code)
	if err == nil {
		return nil
	}
	time.AfterFunc(2*time.Second, func() {
		_ = s.cache.Invalidate(context.Background(), code)
	})
	return err
}

func (s *Service) updateCacheState(ctx context.Context, code string, version uint64) error {
	recordErr := s.cache.RecordVersion(ctx, code, version)
	if recordErr != nil {
		time.AfterFunc(2*time.Second, func() {
			_ = s.cache.RecordVersion(context.Background(), code, version)
		})
	}
	invalidateErr := s.invalidate(ctx, code)
	return errors.Join(recordErr, invalidateErr)
}

func (s *Service) deleteCacheState(ctx context.Context, code string) error {
	recordErr := s.cache.RecordDeleted(ctx, code)
	if recordErr != nil {
		time.AfterFunc(2*time.Second, func() {
			_ = s.cache.RecordDeleted(context.Background(), code)
		})
	}
	invalidateErr := s.invalidate(ctx, code)
	return errors.Join(recordErr, invalidateErr)
}

func uintVersion(version uint64) string {
	return strconv.FormatUint(version, 10)
}
