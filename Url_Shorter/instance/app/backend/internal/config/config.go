package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv              string
	HTTPAddr            string
	WorkerHealthAddr    string
	PublicBaseURL       string
	PublicHost          string
	DatabaseURL         string
	RedisAddr           string
	RedisPassword       string
	RedisDB             int
	KafkaBrokers        []string
	KafkaClickTopic     string
	KafkaDLQTopic       string
	SessionTTL          time.Duration
	CookieName          string
	CookieSecure        bool
	RegistrationEnabled bool
	AllowPrivateURLs    bool
	AllowedOrigins      []string
	IPHashSalt          string
	AuthRateWindow      time.Duration
	LoginRateLimit      int
	RegisterRateLimit   int
	CreateRateWindow    time.Duration
	CreateRateLimit     int
	RedirectRateWindow  time.Duration
	RedirectRateLimit   int
	LinkCacheTTL        time.Duration
	NegativeCacheTTL    time.Duration
	ClickQueueSize      int
}

func Load() (Config, error) {
	publicBaseURL := envString("PUBLIC_BASE_URL", "http://localhost:8080")
	publicHost, err := hostFromURL(publicBaseURL)
	if err != nil {
		return Config{}, fmt.Errorf("PUBLIC_BASE_URL: %w", err)
	}
	appEnv := envString("APP_ENV", "development")
	cookieSecure := envBool("COOKIE_SECURE", appEnv == "production")
	if appEnv == "production" && !cookieSecure {
		return Config{}, fmt.Errorf("COOKIE_SECURE must be true when APP_ENV=production")
	}

	cfg := Config{
		AppEnv:              appEnv,
		HTTPAddr:            envString("HTTP_ADDR", ":8080"),
		WorkerHealthAddr:    envString("WORKER_HEALTH_ADDR", ":8090"),
		PublicBaseURL:       strings.TrimRight(publicBaseURL, "/"),
		PublicHost:          publicHost,
		DatabaseURL:         envString("DATABASE_URL", "postgres://shortlink:shortlink@localhost:5432/shortlink?sslmode=disable"),
		RedisAddr:           envString("REDIS_ADDR", "localhost:6379"),
		RedisPassword:       os.Getenv("REDIS_PASSWORD"),
		RedisDB:             envInt("REDIS_DB", 0),
		KafkaBrokers:        splitCSV(envString("KAFKA_BROKERS", "localhost:29092")),
		KafkaClickTopic:     envString("KAFKA_CLICK_TOPIC", "link-clicks"),
		KafkaDLQTopic:       envString("KAFKA_DLQ_TOPIC", "link-clicks-dlq"),
		SessionTTL:          envDuration("SESSION_TTL", 7*24*time.Hour),
		CookieName:          envString("COOKIE_NAME", "shortlink_session"),
		CookieSecure:        cookieSecure,
		RegistrationEnabled: envBool("REGISTRATION_ENABLED", true),
		AllowPrivateURLs:    envBool("ALLOW_PRIVATE_URLS", false),
		AllowedOrigins:      splitCSV(envString("ALLOWED_ORIGINS", "http://localhost:5173,http://localhost:3000,http://localhost:8080")),
		IPHashSalt:          envString("IP_HASH_SALT", "local-development-salt"),
		AuthRateWindow:      envDuration("AUTH_RATE_WINDOW", time.Minute),
		LoginRateLimit:      envInt("LOGIN_RATE_LIMIT", 10),
		RegisterRateLimit:   envInt("REGISTER_RATE_LIMIT", 10),
		CreateRateWindow:    envDuration("CREATE_RATE_WINDOW", time.Hour),
		CreateRateLimit:     envInt("CREATE_RATE_LIMIT", 30),
		RedirectRateWindow:  envDuration("REDIRECT_RATE_WINDOW", time.Minute),
		RedirectRateLimit:   envInt("REDIRECT_RATE_LIMIT", 600),
		LinkCacheTTL:        envDuration("LINK_CACHE_TTL", 5*time.Minute),
		NegativeCacheTTL:    envDuration("NEGATIVE_CACHE_TTL", 30*time.Second),
		ClickQueueSize:      envInt("CLICK_QUEUE_SIZE", 4096),
	}
	return cfg, nil
}

func TestConfig() Config {
	return Config{
		AppEnv:              "test",
		HTTPAddr:            ":0",
		WorkerHealthAddr:    ":0",
		PublicBaseURL:       "http://sho.rt",
		PublicHost:          "sho.rt",
		SessionTTL:          time.Hour,
		CookieName:          "shortlink_session",
		RegistrationEnabled: true,
		AllowPrivateURLs:    true,
		AllowedOrigins:      []string{"http://localhost:3000"},
		IPHashSalt:          "test-salt",
		AuthRateWindow:      time.Minute,
		LoginRateLimit:      100,
		RegisterRateLimit:   100,
		CreateRateWindow:    time.Hour,
		CreateRateLimit:     100,
		RedirectRateWindow:  time.Minute,
		RedirectRateLimit:   1000,
		LinkCacheTTL:        time.Minute,
		NegativeCacheTTL:    time.Second,
		ClickQueueSize:      16,
	}
}

func envString(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envDuration(key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func hostFromURL(raw string) (string, error) {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Hostname() == "" {
		return "", fmt.Errorf("must be an absolute URL")
	}
	return parsed.Hostname(), nil
}
