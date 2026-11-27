package cache

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"shortlink/internal/domain"
)

var ErrMiss = errors.New("cache miss")

const deletedVersion = "deleted"

var recordVersionScript = redis.NewScript(`
if redis.call("GET", KEYS[1]) == "deleted" then
  return 0
end
local current = redis.call("GET", KEYS[1])
if not current or tonumber(ARGV[1]) >= tonumber(current) then
  redis.call("SET", KEYS[1], ARGV[1])
  return 1
end
return 0
`)

type CachedLink struct {
	ID        uint       `json:"id"`
	Code      string     `json:"code"`
	LongURL   string     `json:"long_url"`
	OwnerID   uint       `json:"owner_id"`
	IsActive  bool       `json:"is_active"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	Version   uint64     `json:"version"`
}

type LinkCache struct {
	redis       *redis.Client
	positiveTTL time.Duration
	negativeTTL time.Duration
}

func NewLinkCache(redisClient *redis.Client, positiveTTL, negativeTTL time.Duration) *LinkCache {
	return &LinkCache{
		redis:       redisClient,
		positiveTTL: positiveTTL,
		negativeTTL: negativeTTL,
	}
}

func (c *LinkCache) Get(ctx context.Context, code string) (*CachedLink, error) {
	raw, err := c.redis.Get(ctx, linkKey(code)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, ErrMiss
		}
		return nil, err
	}
	var link CachedLink
	if err := json.Unmarshal(raw, &link); err != nil {
		_ = c.redis.Del(ctx, linkKey(code)).Err()
		return nil, ErrMiss
	}
	return &link, nil
}

func (c *LinkCache) Set(ctx context.Context, link *domain.Link) error {
	payload, err := json.Marshal(CachedLink{
		ID:        link.ID,
		Code:      link.Code,
		LongURL:   link.LongURL,
		OwnerID:   link.OwnerID,
		IsActive:  link.IsActive,
		ExpiresAt: link.ExpiresAt,
		Version:   link.Version,
	})
	if err != nil {
		return err
	}

	ttl := c.positiveTTL + jitter(30*time.Second)
	if link.ExpiresAt != nil {
		remaining := time.Until(*link.ExpiresAt)
		if remaining <= 0 {
			ttl = c.negativeTTL
		} else if remaining < ttl {
			ttl = remaining
		}
	}
	if ttl <= 0 {
		return nil
	}
	return c.redis.Set(ctx, linkKey(link.Code), payload, ttl).Err()
}

func (c *LinkCache) MarkMissing(ctx context.Context, code string) error {
	return c.redis.Set(ctx, missingKey(code), "1", c.negativeTTL).Err()
}

func (c *LinkCache) IsMissing(ctx context.Context, code string) bool {
	exists, err := c.redis.Exists(ctx, missingKey(code)).Result()
	return err == nil && exists == 1
}

func (c *LinkCache) Invalidate(ctx context.Context, code string) error {
	return c.redis.Del(ctx, linkKey(code), missingKey(code)).Err()
}

func (c *LinkCache) RecordVersion(ctx context.Context, code string, version uint64) error {
	return recordVersionScript.Run(
		ctx,
		c.redis,
		[]string{versionKey(code)},
		strconv.FormatUint(version, 10),
	).Err()
}

func (c *LinkCache) RecordDeleted(ctx context.Context, code string) error {
	return c.redis.Set(ctx, versionKey(code), deletedVersion, 0).Err()
}

func (c *LinkCache) CurrentVersion(ctx context.Context, code string) (string, error) {
	value, err := c.redis.Get(ctx, versionKey(code)).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrMiss
	}
	return value, err
}

func linkKey(code string) string {
	return "link:" + code
}

func missingKey(code string) string {
	return "miss:" + code
}

func versionKey(code string) string {
	return "linkver:" + code
}

func jitter(max time.Duration) time.Duration {
	if max <= 0 {
		return 0
	}
	return time.Duration(time.Now().UnixNano() % int64(max))
}
