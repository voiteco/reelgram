package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/voiteco/reelgram/internal/config"
)

type ContentMeta struct {
	Type         string    `json:"type"` // reel, post, story
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	VideoURL     string    `json:"video_url,omitempty"`
	ImageURL     string    `json:"image_url,omitempty"`
	ThumbnailURL string    `json:"thumbnail_url"`
	Author       string    `json:"author"`
	AuthorURL    string    `json:"author_url"`
	Width        int       `json:"width,omitempty"`
	Height       int       `json:"height,omitempty"`
	CachedAt     time.Time `json:"cached_at"`
}

type Cache interface {
	Get(ctx context.Context, key string) (*ContentMeta, error)
	Set(ctx context.Context, key string, meta *ContentMeta) error
	Close() error
}

type RedisCache struct {
	client *redis.Client
	ttl    time.Duration
}

func NewRedisCache(cfg config.RedisConfig) (*RedisCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  cfg.DialTimeout,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping failed: %w", err)
	}

	return &RedisCache{
		client: client,
		ttl:    cfg.CacheTTL,
	}, nil
}

func (c *RedisCache) Get(ctx context.Context, key string) (*ContentMeta, error) {
	data, err := c.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil // Cache miss
	}
	if err != nil {
		return nil, fmt.Errorf("redis get failed: %w", err)
	}

	var meta ContentMeta
	if err := json.Unmarshal([]byte(data), &meta); err != nil {
		return nil, fmt.Errorf("json unmarshal failed: %w", err)
	}

	return &meta, nil
}

func (c *RedisCache) Set(ctx context.Context, key string, meta *ContentMeta) error {
	meta.CachedAt = time.Now()

	data, err := json.Marshal(meta)
	if err != nil {
		return fmt.Errorf("json marshal failed: %w", err)
	}

	if err := c.client.Set(ctx, key, data, c.ttl).Err(); err != nil {
		return fmt.Errorf("redis set failed: %w", err)
	}

	return nil
}

func (c *RedisCache) Close() error {
	return c.client.Close()
}

// GenerateKey creates a cache key from Instagram URL components
func GenerateKey(contentType, id string) string {
	return fmt.Sprintf("instagram:%s:%s", contentType, id)
}
