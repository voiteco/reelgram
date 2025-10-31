package parser

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand"
	"strings"
	"time"

	"github.com/gocolly/colly/v2"
	"github.com/voiteco/reelgram/internal/cache"
	"github.com/voiteco/reelgram/internal/config"
)

var userAgents = []string{
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:109.0) Gecko/20100101 Firefox/121.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.1 Safari/605.1.15",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Edge/120.0.0.0",
	// Mobile user agents for better Instagram compatibility
	"Mozilla/5.0 (iPhone; CPU iPhone OS 17_1_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.1 Mobile/15E148 Safari/604.1",
	"Mozilla/5.0 (Linux; Android 14; SM-S918B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36",
}

type InstagramParser struct {
	cfg config.ParserConfig
}

func NewInstagramParser(cfg config.ParserConfig) *InstagramParser {
	return &InstagramParser{
		cfg: cfg,
	}
}

func (p *InstagramParser) getRandomUserAgent() string {
	// Use global rand which is thread-safe since Go 1.20
	return userAgents[rand.Intn(len(userAgents))]
}

func (p *InstagramParser) ParseContent(ctx context.Context, contentType, id string) (*cache.ContentMeta, error) {
	url := p.buildInstagramURL(contentType, id)

	c := colly.NewCollector(
		colly.UserAgent(p.getRandomUserAgent()),
		colly.Async(false),
	)

	// Set timeout
	c.SetRequestTimeout(p.cfg.Timeout)

	meta := &cache.ContentMeta{
		Type: contentType,
	}

	// Parse Open Graph meta tags
	c.OnHTML("meta[property^='og:']", func(e *colly.HTMLElement) {
		property := e.Attr("property")
		content := e.Attr("content")

		switch property {
		case "og:title":
			meta.Title = content
		case "og:description":
			meta.Description = content
		case "og:image":
			meta.ThumbnailURL = content
		case "og:video", "og:video:url":
			meta.VideoURL = content
		case "og:video:width":
			// Parse width if needed
		case "og:video:height":
			// Parse height if needed
		}
	})

	// Parse additional meta tags
	c.OnHTML("meta[property='twitter:title']", func(e *colly.HTMLElement) {
		if meta.Title == "" {
			meta.Title = e.Attr("content")
		}
	})

	c.OnHTML("meta[property='twitter:description']", func(e *colly.HTMLElement) {
		if meta.Description == "" {
			meta.Description = e.Attr("content")
		}
	})

	c.OnHTML("meta[property='twitter:image']", func(e *colly.HTMLElement) {
		if meta.ThumbnailURL == "" {
			meta.ThumbnailURL = e.Attr("content")
		}
	})

	// Parse author information
	c.OnHTML("meta[name='twitter:creator']", func(e *colly.HTMLElement) {
		meta.Author = strings.TrimPrefix(e.Attr("content"), "@")
		if meta.Author != "" {
			meta.AuthorURL = fmt.Sprintf("https://www.instagram.com/%s/", meta.Author)
		}
	})

	// Alternative author parsing from JSON-LD
	c.OnHTML("script[type='application/ld+json']", func(e *colly.HTMLElement) {
		// Parse JSON-LD for additional metadata if needed
		// This contains structured data that Instagram provides
	})

	var parseErr error
	c.OnError(func(r *colly.Response, err error) {
		slog.Error("colly error", "url", url, "status", r.StatusCode, "error", err)
		parseErr = fmt.Errorf("failed to fetch Instagram page: %w", err)
	})

	// Visit the Instagram URL
	if err := c.Visit(url); err != nil {
		return nil, fmt.Errorf("failed to visit URL: %w", err)
	}

	// Wait for async operations
	c.Wait()

	if parseErr != nil {
		return nil, parseErr
	}

	// Validate required fields
	if meta.Title == "" && meta.Description == "" {
		return nil, fmt.Errorf("no metadata found for %s", url)
	}

	// Set default values if missing
	if meta.ThumbnailURL == "" && meta.ImageURL != "" {
		meta.ThumbnailURL = meta.ImageURL
	}

	return meta, nil
}

func (p *InstagramParser) buildInstagramURL(contentType, id string) string {
	base := "https://www.instagram.com"

	switch contentType {
	case "reel":
		return fmt.Sprintf("%s/reel/%s/", base, id)
	case "post", "p":
		return fmt.Sprintf("%s/p/%s/", base, id)
	case "story", "stories":
		// Stories might need username too
		return fmt.Sprintf("%s/stories/%s/", base, id)
	default:
		return fmt.Sprintf("%s/%s/%s/", base, contentType, id)
	}
}

// ParseWithRetry attempts to parse content with retries
func (p *InstagramParser) ParseWithRetry(ctx context.Context, contentType, id string) (*cache.ContentMeta, error) {
	var lastErr error

	for i := 0; i < p.cfg.MaxRetries; i++ {
		if i > 0 {
			// Wait before retry with exponential backoff
			delay := time.Duration(i) * p.cfg.RetryDelay
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		meta, err := p.ParseContent(ctx, contentType, id)
		if err == nil {
			return meta, nil
		}

		slog.Warn("parse attempt failed",
			"attempt", i+1,
			"max_retries", p.cfg.MaxRetries,
			"error", err)
		lastErr = err
	}

	return nil, fmt.Errorf("all retries exhausted: %w", lastErr)
}
