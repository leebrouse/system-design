//go:build integration

package analytics_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"shortlink/internal/analytics"
	"shortlink/internal/cache"
	"shortlink/internal/domain"
	"shortlink/internal/events"
	"shortlink/internal/httpapi"
	"shortlink/internal/links"
)

func TestDuplicateClickEventIsCountedOnce(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	redisAddr := os.Getenv("TEST_REDIS_ADDR")
	if databaseURL == "" || redisAddr == "" {
		t.Skip("set TEST_DATABASE_URL and TEST_REDIS_ADDR to run integration tests")
	}

	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{TranslateError: true})
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	if err := httpapi.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := db.Exec("TRUNCATE click_aggregates, click_events, links, users RESTART IDENTITY CASCADE").Error; err != nil {
		t.Fatalf("truncate database: %v", err)
	}
	redisClient := redis.NewClient(&redis.Options{Addr: redisAddr, DB: 14})
	if err := redisClient.FlushDB(context.Background()).Err(); err != nil {
		t.Fatalf("flush redis: %v", err)
	}
	t.Cleanup(func() {
		_ = redisClient.Close()
	})

	user := domain.User{
		Email:        "analytics@example.com",
		DisplayName:  "Analytics Owner",
		PasswordHash: "unused",
		Role:         domain.RoleUser,
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	link := domain.Link{
		Code:           "analytics",
		LongURL:        "https://example.com/report",
		OwnerID:        user.ID,
		IsActive:       true,
		LastModifiedBy: user.ID,
	}
	if err := db.Create(&link).Error; err != nil {
		t.Fatalf("create link: %v", err)
	}

	event := events.ClickEvent{
		EventID:    "f32a9087-5f6f-4dd1-b6d5-3ea6d6ea38cd",
		LinkID:     link.ID,
		Code:       link.Code,
		OwnerID:    user.ID,
		OccurredAt: time.Now().UTC(),
		RequestID:  "request-1",
		IPHash:     "hashed-ip",
	}
	processor := analytics.NewProcessor(db)
	if err := processor.Process(context.Background(), event); err != nil {
		t.Fatalf("first Process() error = %v", err)
	}
	if err := processor.Process(context.Background(), event); err != nil {
		t.Fatalf("duplicate Process() error = %v", err)
	}

	linkCache := cache.NewLinkCache(redisClient, time.Minute, time.Second)
	linkService := links.NewService(
		db,
		linkCache,
		links.URLPolicy{SelfHost: "sho.rt"},
		"http://sho.rt",
	)
	stats, err := linkService.Stats(context.Background(), user.ID, link.Code, 7)
	if err != nil {
		t.Fatalf("Stats() error = %v", err)
	}
	if stats.TotalClicks != 1 {
		t.Fatalf("TotalClicks = %d, want 1 after duplicate delivery", stats.TotalClicks)
	}
}
