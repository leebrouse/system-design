//go:build integration

package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"shortlink/internal/config"
	"shortlink/internal/events"
	"shortlink/internal/httpapi"
)

func TestRegisteredUserCanLoginAndReadProfile(t *testing.T) {
	db, redisClient := openTestDependencies(t)
	cfg := config.TestConfig()
	router := httpapi.NewRouter(httpapi.Dependencies{
		Config:    cfg,
		DB:        db,
		Redis:     redisClient,
		Publisher: events.NewNoopPublisher(),
	})
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)

	registerBody := map[string]any{
		"email":        "owner@example.com",
		"display_name": "Link Owner",
		"password":     "correct horse battery staple",
	}
	assertStatus(t, postJSON(t, server.URL+"/api/v1/auth/register", registerBody, nil), http.StatusCreated)

	loginResponse := postJSON(t, server.URL+"/api/v1/auth/login", map[string]any{
		"email":    "owner@example.com",
		"password": "correct horse battery staple",
	}, nil)
	assertStatus(t, loginResponse, http.StatusOK)
	cookie := responseCookie(t, loginResponse, "shortlink_session")

	request, err := http.NewRequest(http.MethodGet, server.URL+"/api/v1/auth/me", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.AddCookie(cookie)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	assertStatus(t, response, http.StatusOK)
	defer response.Body.Close()

	var profile struct {
		Email       string `json:"email"`
		DisplayName string `json:"display_name"`
	}
	if err := json.NewDecoder(response.Body).Decode(&profile); err != nil {
		t.Fatal(err)
	}
	if profile.Email != "owner@example.com" || profile.DisplayName != "Link Owner" {
		t.Fatalf("profile = %+v, want registered owner", profile)
	}
}

func TestAuthenticatedUserCanCreateAndResolveShortLink(t *testing.T) {
	db, redisClient := openTestDependencies(t)
	cfg := config.TestConfig()
	router := httpapi.NewRouter(httpapi.Dependencies{
		Config:    cfg,
		DB:        db,
		Redis:     redisClient,
		Publisher: events.NewNoopPublisher(),
	})
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)

	cookie := registerAndLogin(t, server.URL)
	response := postJSON(t, server.URL+"/api/v1/links", map[string]any{
		"long_url":     "https://example.com/campaign/2026",
		"custom_alias": "campaign",
	}, cookie)
	assertStatus(t, response, http.StatusCreated)
	defer response.Body.Close()

	var created struct {
		Code     string `json:"code"`
		ShortURL string `json:"short_url"`
	}
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	if created.Code != "campaign" {
		t.Fatalf("code = %q, want campaign", created.Code)
	}
	if created.ShortURL != "http://sho.rt/campaign" {
		t.Fatalf("short_url = %q, want public short URL", created.ShortURL)
	}

	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	redirectResponse, err := client.Get(server.URL + "/campaign")
	if err != nil {
		t.Fatal(err)
	}
	defer redirectResponse.Body.Close()
	if redirectResponse.StatusCode != http.StatusFound {
		t.Fatalf("redirect status = %d, want %d", redirectResponse.StatusCode, http.StatusFound)
	}
	if got := redirectResponse.Header.Get("Location"); got != "https://example.com/campaign/2026" {
		t.Fatalf("Location = %q, want original target", got)
	}
	if got := redirectResponse.Header.Get("Cache-Control"); got != "no-store, private" {
		t.Fatalf("Cache-Control = %q, want no-store, private", got)
	}
}

func TestUserCannotManageAnotherUsersLink(t *testing.T) {
	db, redisClient := openTestDependencies(t)
	cfg := config.TestConfig()
	router := httpapi.NewRouter(httpapi.Dependencies{
		Config:    cfg,
		DB:        db,
		Redis:     redisClient,
		Publisher: events.NewNoopPublisher(),
	})
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)

	alice := registerUserAndLogin(t, server.URL, "alice@example.com", "Alice")
	createResponse := postJSON(t, server.URL+"/api/v1/links", map[string]any{
		"long_url":     "https://example.com/alice",
		"custom_alias": "alice-link",
	}, alice)
	assertStatus(t, createResponse, http.StatusCreated)
	createResponse.Body.Close()

	bob := registerUserAndLogin(t, server.URL, "bob@example.com", "Bob")
	request, err := http.NewRequest(http.MethodGet, server.URL+"/api/v1/links/alice-link", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.AddCookie(bob)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	assertStatus(t, response, http.StatusNotFound)
}

func TestDisabledAndDeletedLinksStopRedirecting(t *testing.T) {
	db, redisClient := openTestDependencies(t)
	cfg := config.TestConfig()
	router := httpapi.NewRouter(httpapi.Dependencies{
		Config:    cfg,
		DB:        db,
		Redis:     redisClient,
		Publisher: events.NewNoopPublisher(),
	})
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)

	cookie := registerAndLogin(t, server.URL)
	createResponse := postJSON(t, server.URL+"/api/v1/links", map[string]any{
		"long_url":     "https://example.com/temporary",
		"custom_alias": "temporary",
	}, cookie)
	assertStatus(t, createResponse, http.StatusCreated)
	createResponse.Body.Close()

	disableResponse := sendJSON(t, http.MethodPatch, server.URL+"/api/v1/links/temporary", map[string]any{
		"is_active": false,
	}, cookie, "")
	assertStatus(t, disableResponse, http.StatusOK)
	disableResponse.Body.Close()

	client := noRedirectClient()
	disabledRedirect, err := client.Get(server.URL + "/temporary")
	if err != nil {
		t.Fatal(err)
	}
	disabledRedirect.Body.Close()
	assertStatus(t, disabledRedirect, http.StatusGone)

	deleteResponse := sendJSON(t, http.MethodDelete, server.URL+"/api/v1/links/temporary", nil, cookie, "")
	assertStatus(t, deleteResponse, http.StatusNoContent)
	deleteResponse.Body.Close()

	deletedRedirect, err := client.Get(server.URL + "/temporary")
	if err != nil {
		t.Fatal(err)
	}
	deletedRedirect.Body.Close()
	assertStatus(t, deletedRedirect, http.StatusGone)

	otherUser := registerUserAndLogin(t, server.URL, "other@example.com", "Other")
	reuseResponse := postJSON(t, server.URL+"/api/v1/links", map[string]any{
		"long_url":     "https://example.com/other",
		"custom_alias": "temporary",
	}, otherUser)
	assertStatus(t, reuseResponse, http.StatusConflict)
	reuseResponse.Body.Close()
}

func TestLogoutInvalidatesSessionAndUntrustedOriginIsRejected(t *testing.T) {
	db, redisClient := openTestDependencies(t)
	cfg := config.TestConfig()
	router := httpapi.NewRouter(httpapi.Dependencies{
		Config:    cfg,
		DB:        db,
		Redis:     redisClient,
		Publisher: events.NewNoopPublisher(),
	})
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)

	cookie := registerAndLogin(t, server.URL)
	logoutResponse := sendJSON(t, http.MethodPost, server.URL+"/api/v1/auth/logout", nil, cookie, "")
	assertStatus(t, logoutResponse, http.StatusNoContent)
	logoutResponse.Body.Close()

	meRequest, err := http.NewRequest(http.MethodGet, server.URL+"/api/v1/auth/me", nil)
	if err != nil {
		t.Fatal(err)
	}
	meRequest.AddCookie(cookie)
	meResponse, err := http.DefaultClient.Do(meRequest)
	if err != nil {
		t.Fatal(err)
	}
	meResponse.Body.Close()
	assertStatus(t, meResponse, http.StatusUnauthorized)

	originResponse := sendJSON(t, http.MethodPost, server.URL+"/api/v1/auth/login", map[string]any{
		"email":    "owner@example.com",
		"password": "correct horse battery staple",
	}, nil, "https://evil.example")
	originResponse.Body.Close()
	assertStatus(t, originResponse, http.StatusForbidden)
}

func TestMutationAllowsMatchingRequestOrigin(t *testing.T) {
	db, redisClient := openTestDependencies(t)
	cfg := config.TestConfig()
	router := httpapi.NewRouter(httpapi.Dependencies{
		Config:    cfg,
		DB:        db,
		Redis:     redisClient,
		Publisher: events.NewNoopPublisher(),
	})
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)

	payload, err := json.Marshal(map[string]any{
		"email":        "invalid",
		"display_name": "",
		"password":     "short",
	})
	if err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequest(http.MethodPost, server.URL+"/api/v1/auth/register", bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	request.Host = "127.0.0.1:3000"
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "http://127.0.0.1:3000")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	assertStatus(t, response, http.StatusUnprocessableEntity)
}

func TestLinkUpdateInvalidatesCacheAndRedirectSurvivesRedisOutage(t *testing.T) {
	db, redisClient := openTestDependencies(t)
	cfg := config.TestConfig()
	router := httpapi.NewRouter(httpapi.Dependencies{
		Config:    cfg,
		DB:        db,
		Redis:     redisClient,
		Publisher: events.NewNoopPublisher(),
	})
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)

	cookie := registerAndLogin(t, server.URL)
	createResponse := postJSON(t, server.URL+"/api/v1/links", map[string]any{
		"long_url":     "https://example.com/before",
		"custom_alias": "cache-test",
	}, cookie)
	assertStatus(t, createResponse, http.StatusCreated)
	createResponse.Body.Close()

	client := noRedirectClient()
	firstRedirect, err := client.Get(server.URL + "/cache-test")
	if err != nil {
		t.Fatal(err)
	}
	firstRedirect.Body.Close()
	if got := firstRedirect.Header.Get("Location"); got != "https://example.com/before" {
		t.Fatalf("initial Location = %q", got)
	}

	updateResponse := sendJSON(t, http.MethodPatch, server.URL+"/api/v1/links/cache-test", map[string]any{
		"long_url": "https://example.com/after",
	}, cookie, "")
	assertStatus(t, updateResponse, http.StatusOK)
	updateResponse.Body.Close()

	secondRedirect, err := client.Get(server.URL + "/cache-test")
	if err != nil {
		t.Fatal(err)
	}
	secondRedirect.Body.Close()
	if got := secondRedirect.Header.Get("Location"); got != "https://example.com/after" {
		t.Fatalf("updated Location = %q, stale cache was not invalidated", got)
	}

	unavailableRedis := redis.NewClient(&redis.Options{
		Addr:         "127.0.0.1:1",
		MaxRetries:   0,
		DialTimeout:  100 * time.Millisecond,
		ReadTimeout:  100 * time.Millisecond,
		WriteTimeout: 100 * time.Millisecond,
	})
	t.Cleanup(func() {
		_ = unavailableRedis.Close()
	})
	fallbackRouter := httpapi.NewRouter(httpapi.Dependencies{
		Config:    cfg,
		DB:        db,
		Redis:     unavailableRedis,
		Publisher: events.NewNoopPublisher(),
	})
	fallbackServer := httptest.NewServer(fallbackRouter)
	t.Cleanup(fallbackServer.Close)

	fallbackRedirect, err := client.Get(fallbackServer.URL + "/cache-test")
	if err != nil {
		t.Fatal(err)
	}
	fallbackRedirect.Body.Close()
	if fallbackRedirect.StatusCode != http.StatusFound {
		t.Fatalf("redirect status with unavailable Redis = %d, want 302", fallbackRedirect.StatusCode)
	}
	if got := fallbackRedirect.Header.Get("Location"); got != "https://example.com/after" {
		t.Fatalf("fallback Location = %q", got)
	}

	readyResponse, err := http.Get(fallbackServer.URL + "/readyz")
	if err != nil {
		t.Fatal(err)
	}
	defer readyResponse.Body.Close()
	assertStatus(t, readyResponse, http.StatusOK)
	var readiness struct {
		Redis string `json:"redis"`
	}
	if err := json.NewDecoder(readyResponse.Body).Decode(&readiness); err != nil {
		t.Fatal(err)
	}
	if readiness.Redis != "degraded" {
		t.Fatalf("readiness redis = %q, want degraded", readiness.Redis)
	}
}

func registerAndLogin(t *testing.T, baseURL string) *http.Cookie {
	t.Helper()
	return registerUserAndLogin(t, baseURL, "owner@example.com", "Link Owner")
}

func registerUserAndLogin(t *testing.T, baseURL, email, displayName string) *http.Cookie {
	t.Helper()
	password := "correct horse battery staple"
	registerResponse := postJSON(t, baseURL+"/api/v1/auth/register", map[string]any{
		"email":        email,
		"display_name": displayName,
		"password":     password,
	}, nil)
	assertStatus(t, registerResponse, http.StatusCreated)
	registerResponse.Body.Close()

	loginResponse := postJSON(t, baseURL+"/api/v1/auth/login", map[string]any{
		"email":    email,
		"password": password,
	}, nil)
	assertStatus(t, loginResponse, http.StatusOK)
	cookie := responseCookie(t, loginResponse, "shortlink_session")
	loginResponse.Body.Close()
	return cookie
}

func openTestDependencies(t *testing.T) (*gorm.DB, *redis.Client) {
	t.Helper()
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

	redisClient := redis.NewClient(&redis.Options{Addr: redisAddr, DB: 15})
	if err := redisClient.FlushDB(context.Background()).Err(); err != nil {
		t.Fatalf("flush redis: %v", err)
	}
	t.Cleanup(func() {
		_ = redisClient.Close()
	})
	return db, redisClient
}

func postJSON(t *testing.T, url string, body, cookie any) *http.Response {
	t.Helper()
	return sendJSON(t, http.MethodPost, url, body, cookie, "")
}

func sendJSON(t *testing.T, method, url string, body, cookie any, origin string) *http.Response {
	t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	if body == nil {
		payload = nil
	}
	request, err := http.NewRequest(method, url, bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	if origin == "" {
		origin = "http://localhost:3000"
	}
	request.Header.Set("Origin", origin)
	if typedCookie, ok := cookie.(*http.Cookie); ok {
		request.AddCookie(typedCookie)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func noRedirectClient() *http.Client {
	return &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func assertStatus(t *testing.T, response *http.Response, want int) {
	t.Helper()
	if response.StatusCode != want {
		t.Fatalf("status = %d, want %d", response.StatusCode, want)
	}
}

func responseCookie(t *testing.T, response *http.Response, name string) *http.Cookie {
	t.Helper()
	for _, cookie := range response.Cookies() {
		if cookie.Name == name {
			return cookie
		}
	}
	t.Fatalf("response did not set cookie %q", name)
	return nil
}
