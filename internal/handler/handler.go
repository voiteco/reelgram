package handler

import (
	"context"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
	"github.com/voiteco/reelgram/internal/cache"
	"github.com/voiteco/reelgram/internal/config"
	"github.com/voiteco/reelgram/internal/parser"
)

type Handler struct {
	cache  cache.Cache
	parser *parser.InstagramParser
	cfg    *config.Config
	tmpl   *template.Template
}

func NewHandler(cache cache.Cache, parser *parser.InstagramParser, cfg *config.Config) *Handler {
	tmpl := template.Must(template.New("preview").Parse(previewTemplate))

	return &Handler{
		cache:  cache,
		parser: parser,
		cfg:    cfg,
		tmpl:   tmpl,
	}
}

func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	// Rate limiting
	r.Use(httprate.LimitByIP(
		h.cfg.RateLimit.RequestsPerMinute,
		time.Minute,
	))

	// Health check
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Ready check (includes Redis connectivity)
	r.Get("/readyz", h.handleReady)

	// Instagram content routes
	r.Get("/reel/{id}", h.handleContent("reel"))
	r.Get("/reel/{id}/*", h.handleContent("reel")) // Handle query params
	r.Get("/p/{id}", h.handleContent("post"))
	r.Get("/p/{id}/*", h.handleContent("post"))
	r.Get("/stories/{username}/{id}", h.handleStories)
	r.Get("/stories/{username}/{id}/*", h.handleStories)

	// Catch-all for home page
	r.Get("/", h.handleHome)

	return r
}

func (h *Handler) handleContent(contentType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if id == "" {
			http.Error(w, "Missing content ID", http.StatusBadRequest)
			return
		}

		// Detect if request is from a bot or human
		userAgent := r.Header.Get("User-Agent")
		isBot := h.isBot(userAgent)
		isMobile := h.isMobile(userAgent)

		// If human visitor on mobile, redirect to Instagram app
		if !isBot && isMobile {
			instagramURL := h.buildInstagramDeepLink(contentType, id, r.URL.RawQuery)
			http.Redirect(w, r, instagramURL, http.StatusFound)
			return
		}

		// If human visitor on desktop, redirect to Instagram web
		if !isBot {
			instagramURL := h.buildInstagramURL(contentType, id, r.URL.RawQuery)
			http.Redirect(w, r, instagramURL, http.StatusFound)
			return
		}

		// For bots, generate preview page
		ctx := r.Context()
		cacheKey := cache.GenerateKey(contentType, id)

		// Try cache first
		meta, err := h.cache.Get(ctx, cacheKey)
		if err != nil {
			slog.Error("cache get failed", "key", cacheKey, "error", err)
		}

		// If not in cache, parse Instagram
		if meta == nil {
			meta, err = h.parser.ParseWithRetry(ctx, contentType, id)
			if err != nil {
				slog.Error("parse failed", "type", contentType, "id", id, "error", err)
				// Return basic preview even on error
				meta = h.getFallbackMeta(contentType, id)
			} else {
				// Cache successful parse
				if err := h.cache.Set(ctx, cacheKey, meta); err != nil {
					slog.Error("cache set failed", "key", cacheKey, "error", err)
				}
			}
		}

		// Generate and serve HTML
		h.servePreview(w, r, meta, contentType, id)
	}
}

func (h *Handler) handleStories(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")
	id := chi.URLParam(r, "id")

	if username == "" || id == "" {
		http.Error(w, "Missing username or story ID", http.StatusBadRequest)
		return
	}

	// Combine username and id for stories
	fullID := fmt.Sprintf("%s/%s", username, id)

	// Reuse content handler logic
	h.handleContentInternal(w, r, "story", fullID)
}

func (h *Handler) handleContentInternal(w http.ResponseWriter, r *http.Request, contentType, id string) {
	// Similar logic to handleContent but with custom ID
	userAgent := r.Header.Get("User-Agent")
	isBot := h.isBot(userAgent)
	isMobile := h.isMobile(userAgent)

	if !isBot && isMobile {
		instagramURL := h.buildInstagramDeepLink(contentType, id, r.URL.RawQuery)
		http.Redirect(w, r, instagramURL, http.StatusFound)
		return
	}

	if !isBot {
		instagramURL := h.buildInstagramURL(contentType, id, r.URL.RawQuery)
		http.Redirect(w, r, instagramURL, http.StatusFound)
		return
	}

	ctx := r.Context()
	cacheKey := cache.GenerateKey(contentType, id)

	meta, err := h.cache.Get(ctx, cacheKey)
	if err != nil {
		slog.Error("cache get failed", "key", cacheKey, "error", err)
	}

	if meta == nil {
		meta, err = h.parser.ParseWithRetry(ctx, contentType, id)
		if err != nil {
			slog.Error("parse failed", "type", contentType, "id", id, "error", err)
			meta = h.getFallbackMeta(contentType, id)
		} else {
			if err := h.cache.Set(ctx, cacheKey, meta); err != nil {
				slog.Error("cache set failed", "key", cacheKey, "error", err)
			}
		}
	}

	h.servePreview(w, r, meta, contentType, id)
}

func (h *Handler) isBot(userAgent string) bool {
	userAgent = strings.ToLower(userAgent)

	bots := []string{
		"telegrambot",
		"whatsapp",
		"facebookexternalhit",
		"facebookcatalog",
		"discordbot",
		"twitterbot",
		"linkedinbot",
		"slackbot",
		"skypeuripreview",
		"viberbot",
		"rakutenviber",
		"line-poker",
		"daum", // KakaoTalk
		"bot",
		"crawler",
		"spider",
		"scraper",
	}

	for _, bot := range bots {
		if strings.Contains(userAgent, bot) {
			return true
		}
	}

	return false
}

func (h *Handler) isMobile(userAgent string) bool {
	userAgent = strings.ToLower(userAgent)

	mobile := []string{
		"mobile",
		"android",
		"iphone",
		"ipad",
		"ipod",
		"blackberry",
		"windows phone",
		"opera mini",
		"opera mobi",
	}

	for _, m := range mobile {
		if strings.Contains(userAgent, m) {
			return true
		}
	}

	return false
}

func (h *Handler) buildInstagramURL(contentType, id, query string) string {
	base := "https://www.instagram.com"

	var url string
	switch contentType {
	case "reel":
		url = fmt.Sprintf("%s/reel/%s/", base, id)
	case "post":
		url = fmt.Sprintf("%s/p/%s/", base, id)
	case "story":
		url = fmt.Sprintf("%s/stories/%s/", base, id)
	default:
		url = fmt.Sprintf("%s/%s/%s/", base, contentType, id)
	}

	if query != "" {
		url += "?" + query
	}

	return url
}

func (h *Handler) buildInstagramDeepLink(contentType, id, query string) string {
	// Instagram app deep links
	switch contentType {
	case "reel":
		return fmt.Sprintf("instagram://reel?id=%s", id)
	case "post":
		return fmt.Sprintf("instagram://media?id=%s", id)
	case "story":
		// Stories might need different handling
		return h.buildInstagramURL(contentType, id, query)
	default:
		return h.buildInstagramURL(contentType, id, query)
	}
}

func (h *Handler) getFallbackMeta(contentType, id string) *cache.ContentMeta {
	// Capitalize first letter manually instead of using deprecated strings.Title
	titleType := contentType
	if len(titleType) > 0 {
		titleType = strings.ToUpper(titleType[:1]) + titleType[1:]
	}
	return &cache.ContentMeta{
		Type:         contentType,
		Title:        fmt.Sprintf("Instagram %s", titleType),
		Description:  "View this content on Instagram",
		ThumbnailURL: "https://www.instagram.com/static/images/ico/favicon-192.png/68d99ba29cc8.png",
	}
}

func (h *Handler) servePreview(w http.ResponseWriter, r *http.Request, meta *cache.ContentMeta, contentType, id string) {
	data := struct {
		*cache.ContentMeta
		InstagramURL string
		SiteName     string
		CurrentURL   string
	}{
		ContentMeta:  meta,
		InstagramURL: h.buildInstagramURL(contentType, id, r.URL.RawQuery),
		SiteName:     r.Host,
		CurrentURL:   fmt.Sprintf("https://%s%s", r.Host, r.URL.Path),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")

	if err := h.tmpl.Execute(w, data); err != nil {
		slog.Error("template execution failed", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

func (h *Handler) handleReady(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	// Check Redis connectivity
	if _, err := h.cache.Get(ctx, "health:check"); err != nil {
		// Ignore not found errors
		if err.Error() != "redis get failed: redis: nil" {
			http.Error(w, "Redis not ready", http.StatusServiceUnavailable)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Ready"))
}

func (h *Handler) handleHome(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html>
<head>
    <title>ReelGram - Instagram Preview Service</title>
    <meta charset="utf-8">
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; 
               max-width: 600px; margin: 50px auto; padding: 20px; }
        h1 { color: #E1306C; }
        .example { background: #f5f5f5; padding: 10px; border-radius: 5px; margin: 10px 0; 
                   word-break: break-all; }
        code { background: #f0f0f0; padding: 2px 5px; border-radius: 3px; }
    </style>
</head>
<body>
    <h1>🎬 ReelGram</h1>
    <p>Instagram content preview service for messengers.</p>
    
    <h2>How to use:</h2>
    <p>Simply replace <code>instagram.com</code> with <code>` + r.Host + `</code> in any Instagram URL:</p>
    
    <div class="example">
        <strong>Original:</strong><br>
        https://www.instagram.com/reel/ABC123/<br><br>
        <strong>ReelGram:</strong><br>
        https://` + r.Host + `/reel/ABC123/
    </div>
    
    <p>Works with:</p>
    <ul>
        <li>✅ Reels (<code>/reel/</code>)</li>
        <li>✅ Posts (<code>/p/</code>)</li>
        <li>✅ Stories (<code>/stories/</code>)</li>
    </ul>
    
    <p>Share the ReelGram URL in Telegram, WhatsApp, Discord, or any messenger to see a rich preview!</p>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

const previewTemplate = `<!DOCTYPE html>
<html>
<head>
    <meta charset="utf-8">
    <title>{{.Title}}</title>
    
    <!-- Open Graph Meta Tags -->
    <meta property="og:title" content="{{.Title}}">
    <meta property="og:description" content="{{.Description}}">
    <meta property="og:image" content="{{.ThumbnailURL}}">
    <meta property="og:url" content="{{.CurrentURL}}">
    <meta property="og:type" content="video.other">
    <meta property="og:site_name" content="Instagram (via {{.SiteName}})">
    
    {{if .VideoURL}}
    <meta property="og:video" content="{{.VideoURL}}">
    <meta property="og:video:url" content="{{.VideoURL}}">
    <meta property="og:video:secure_url" content="{{.VideoURL}}">
    <meta property="og:video:type" content="video/mp4">
    {{if .Width}}<meta property="og:video:width" content="{{.Width}}">{{end}}
    {{if .Height}}<meta property="og:video:height" content="{{.Height}}">{{end}}
    {{end}}
    
    <!-- Twitter Card Meta Tags -->
    <meta name="twitter:card" content="{{if .VideoURL}}player{{else}}summary_large_image{{end}}">
    <meta name="twitter:title" content="{{.Title}}">
    <meta name="twitter:description" content="{{.Description}}">
    <meta name="twitter:image" content="{{.ThumbnailURL}}">
    {{if .VideoURL}}
    <meta name="twitter:player" content="{{.VideoURL}}">
    {{if .Width}}<meta name="twitter:player:width" content="{{.Width}}">{{end}}
    {{if .Height}}<meta name="twitter:player:height" content="{{.Height}}">{{end}}
    {{end}}
    
    <!-- Telegram Meta Tags -->
    <meta property="telegram:channel" content="@{{.Author}}">
    
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
            display: flex;
            justify-content: center;
            align-items: center;
            min-height: 100vh;
            margin: 0;
            background: linear-gradient(45deg, #405DE6, #5851DB, #833AB4, #C13584, #E1306C, #FD1D1D);
        }
        .container {
            background: white;
            border-radius: 12px;
            padding: 30px;
            text-align: center;
            box-shadow: 0 4px 6px rgba(0,0,0,0.1);
            max-width: 400px;
        }
        h1 { color: #262626; margin-bottom: 10px; }
        p { color: #8e8e8e; margin-bottom: 20px; }
        .button {
            display: inline-block;
            background: #E1306C;
            color: white;
            padding: 12px 24px;
            border-radius: 8px;
            text-decoration: none;
            font-weight: 600;
        }
        .button:hover {
            background: #C13584;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>{{.Title}}</h1>
        <p>{{.Description}}</p>
        <a href="{{.InstagramURL}}" class="button">Open in Instagram</a>
    </div>
</body>
</html>`
