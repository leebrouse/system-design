package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"shortlink/internal/domain"
	"shortlink/internal/security"
)

var (
	ErrEmailTaken           = errors.New("email is already registered")
	ErrInvalidCredentials   = errors.New("invalid email or password")
	ErrUnauthenticated      = errors.New("authentication required")
	ErrRegistrationDisabled = errors.New("registration is disabled")
	dummyPasswordHash       string
)

func init() {
	hash, err := security.HashPassword("shortlink-dummy-password")
	if err == nil {
		dummyPasswordHash = hash
	}
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

type Service struct {
	db           *gorm.DB
	redis        *redis.Client
	sessionTTL   time.Duration
	registration bool
}

func NewService(db *gorm.DB, redisClient *redis.Client, sessionTTL time.Duration, registrationEnabled bool) *Service {
	return &Service{
		db:           db,
		redis:        redisClient,
		sessionTTL:   sessionTTL,
		registration: registrationEnabled,
	}
}

type RegisterInput struct {
	Email       string
	DisplayName string
	Password    string
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (*domain.User, error) {
	if !s.registration {
		return nil, ErrRegistrationDisabled
	}
	email, err := normalizeEmail(input.Email)
	if err != nil {
		return nil, err
	}
	displayName := strings.TrimSpace(input.DisplayName)
	if len(displayName) < 1 || len(displayName) > 80 {
		return nil, &ValidationError{Field: "display_name", Message: "显示名称长度必须在 1 到 80 个字符之间"}
	}
	if len(input.Password) < 8 {
		return nil, &ValidationError{Field: "password", Message: "密码至少需要 8 个字符"}
	}

	passwordHash, err := security.HashPassword(input.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	user := domain.User{
		Email:        email,
		DisplayName:  displayName,
		PasswordHash: passwordHash,
		Role:         domain.RoleUser,
	}
	if err := s.db.WithContext(ctx).Create(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, ErrEmailTaken
		}
		return nil, fmt.Errorf("create user: %w", err)
	}
	return &user, nil
}

func (s *Service) Login(ctx context.Context, emailInput, password string) (*domain.User, string, error) {
	email, err := normalizeEmail(emailInput)
	if err != nil {
		return nil, "", ErrInvalidCredentials
	}
	var user domain.User
	err = s.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		security.VerifyPassword(dummyPasswordHash, password)
		return nil, "", ErrInvalidCredentials
	}
	if err != nil {
		return nil, "", fmt.Errorf("find login user: %w", err)
	}
	if !security.VerifyPassword(user.PasswordHash, password) {
		return nil, "", ErrInvalidCredentials
	}

	token, err := newSessionToken()
	if err != nil {
		return nil, "", fmt.Errorf("create session token: %w", err)
	}
	key := sessionKey(token)
	if err := s.redis.Set(ctx, key, user.ID, s.sessionTTL).Err(); err != nil {
		return nil, "", fmt.Errorf("save session: %w", err)
	}
	return &user, token, nil
}

func (s *Service) Authenticate(ctx context.Context, token string) (*domain.User, error) {
	if token == "" {
		return nil, ErrUnauthenticated
	}
	userID, err := s.redis.Get(ctx, sessionKey(token)).Uint64()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, ErrUnauthenticated
		}
		return nil, fmt.Errorf("read session: %w", err)
	}
	var user domain.User
	if err := s.db.WithContext(ctx).First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUnauthenticated
		}
		return nil, fmt.Errorf("read session user: %w", err)
	}
	return &user, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.redis.Del(ctx, sessionKey(token)).Err()
}

func normalizeEmail(raw string) (string, error) {
	value := strings.ToLower(strings.TrimSpace(raw))
	address, err := mail.ParseAddress(value)
	if err != nil || address.Address != value || len(value) > 320 {
		return "", &ValidationError{Field: "email", Message: "请输入有效的邮箱地址"}
	}
	local, domainPart, ok := strings.Cut(value, "@")
	if !ok || local == "" || !strings.Contains(domainPart, ".") {
		return "", &ValidationError{Field: "email", Message: "请输入有效的邮箱地址"}
	}
	return value, nil
}

func newSessionToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func sessionKey(token string) string {
	digest := sha256.Sum256([]byte(token))
	return "session:" + hex.EncodeToString(digest[:])
}
