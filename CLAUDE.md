# ReelGram - Instagram Preview Service

## 🎯 Project Overview

ReelGram is a Go-based web service that generates rich preview cards for Instagram content (Reels, Posts, Stories) when shared in messaging apps like Telegram, WhatsApp, and Discord. It works by replacing `instagram.com` with your domain in any Instagram URL.

**Core Concept**: When a bot (Telegram/WhatsApp) accesses the URL, it receives HTML with Open Graph meta tags. When a human visits, they're redirected to Instagram.

## 🏗️ Architecture

```
User shares link → Messenger bot → ReelGram server → Parse Instagram → Return OG tags
                                          ↓
                                    Redis Cache (1hr TTL)
```

## 📁 Project Structure

```
reelgram/
├── cmd/server/main.go          # Entry point with graceful shutdown
├── internal/
│   ├── cache/redis.go          # Redis caching layer for metadata
│   ├── config/config.go        # Environment-based configuration
│   ├── handler/handler.go      # HTTP routing and bot detection
│   ├── parser/instagram.go     # Instagram scraping with UA rotation
│   └── server/server.go        # HTTP server configuration
├── docker-compose.yml          # Local Redis setup
├── Makefile                    # Build and dev commands
└── .env.example               # Configuration template
```

## 🔑 Key Components

### 1. **Bot Detection** (`handler/handler.go`)
- Detects bots by User-Agent (Telegram, WhatsApp, Discord, etc.)
- Bots get HTML with Open Graph tags
- Humans get redirected to Instagram (deep links on mobile)

### 2. **Instagram Parser** (`parser/instagram.go`)
- Uses Colly v2 for scraping
- Rotates through 8 different User-Agents
- Retries with exponential backoff
- Extracts: title, description, video URL, thumbnail

### 3. **Redis Cache** (`cache/redis.go`)
- Caches parsed metadata for 1 hour
- Key format: `instagram:TYPE:ID` (e.g., `instagram:reel:ABC123`)
- Stores JSON-serialized ContentMeta struct

### 4. **Rate Limiting** (`handler/handler.go`)
- Per-IP rate limiting (10 req/min default)
- Configurable via environment variables
- Uses go-chi/httprate middleware

## 🛠️ Development Tasks

### Current Implementation Status
- ✅ Basic routing for Reels, Posts, Stories
- ✅ User-Agent rotation
- ✅ Redis caching
- ✅ Bot detection
- ✅ Mobile deep links
- ✅ Rate limiting
- ✅ Graceful shutdown
- ✅ Health checks

### TODO / Improvements

#### High Priority
- [ ] **Proxy Support**: Add proxy rotation to avoid Instagram rate limiting
    - Consider residential proxies for better success rate
    - Implement proxy health checks

- [ ] **Better Instagram Parsing**:
    - Parse JSON-LD data for richer metadata
    - Extract video dimensions (width/height)
    - Get author info more reliably

- [ ] **Error Handling**:
    - Better fallback when Instagram blocks requests
    - Retry logic with different strategies
    - Circuit breaker pattern for Instagram failures

#### Medium Priority
- [ ] **Monitoring**:
    - Add Prometheus metrics endpoint
    - Track: cache hit ratio, parse success rate, response times
    - Instagram block detection

- [ ] **Video Proxy**:
    - Some messengers can't embed Instagram videos directly
    - Consider proxying video content with proper headers

- [ ] **URL Variations**:
    - Support instagram.com/tv/ (IGTV)
    - Support instagram.com/s/ (shortened links)
    - Handle URL parameters better

#### Low Priority
- [ ] **Admin API**:
    - Cache management endpoints
    - Force refresh specific content
    - View statistics

- [ ] **Webhooks**:
    - Notify when Instagram changes structure
    - Alert on high failure rates

- [ ] **Multi-region**:
    - Deploy in multiple regions
    - Use different Instagram endpoints

## 🐛 Known Issues

1. **Instagram Rate Limiting**: After ~50-100 requests, Instagram may start blocking
    - Solution: Implement proxy rotation

2. **Stories Parsing**: Stories URLs need username + ID, parsing incomplete
    - Need to handle `/stories/highlights/` differently

3. **Video Embeds**: Some platforms can't embed Instagram videos due to CORS
    - May need to proxy video content

## 🔧 Configuration

All via environment variables (see `.env.example`):

```env
# Critical settings
REDIS_ADDR=localhost:6379        # Redis connection
CACHE_TTL=1h                     # How long to cache metadata
PARSER_TIMEOUT=5s                # Instagram fetch timeout
RATE_LIMIT_RPM=10               # Requests per minute per IP

# Performance tuning
PARSER_MAX_RETRIES=3            # Retry attempts for failed parses
SERVER_WRITE_TIMEOUT=30s        # HTTP write timeout
```

## 🧪 Testing Scenarios

### Test Bot Detection
```bash
# Should return HTML with meta tags
curl -H "User-Agent: TelegramBot" http://localhost:8080/reel/ABC123/

# Should redirect to Instagram
curl -I http://localhost:8080/reel/ABC123/
```

### Test Caching
```bash
# First request - will parse Instagram
time curl -H "User-Agent: TelegramBot" http://localhost:8080/reel/REAL_ID/

# Second request - should be instant (from cache)
time curl -H "User-Agent: TelegramBot" http://localhost:8080/reel/REAL_ID/
```

### Test Rate Limiting
```bash
# Should get 429 after 10 requests
for i in {1..15}; do
  curl -o /dev/null -w "%{http_code}\n" http://localhost:8080/healthz
done
```

## 📝 Code Style Guidelines

1. **Error Handling**: Always wrap errors with context using `fmt.Errorf("context: %w", err)`
2. **Logging**: Use structured logging with slog, include relevant fields
3. **Context**: Pass context.Context for all I/O operations
4. **Timeouts**: Always set timeouts on external calls
5. **Testing**: Table-driven tests preferred

## 🚀 Deployment Checklist

- [ ] Set production Redis instance
- [ ] Configure proper domain
- [ ] Setup HTTPS with Let's Encrypt
- [ ] Configure nginx reverse proxy
- [ ] Setup monitoring (Prometheus/Grafana)
- [ ] Configure log aggregation
- [ ] Setup uptime monitoring
- [ ] Create systemd service or Docker container
- [ ] Configure firewall rules
- [ ] Setup backup strategy for Redis

## 📊 Performance Targets

- Response time: <500ms for cached content
- Cache hit ratio: >80%
- Uptime: 99.9%
- Concurrent requests: 100+
- Memory usage: <100MB
- CPU usage: <10% idle

## 🔒 Security Considerations

1. **Input Validation**: Validate Instagram URLs format
2. **Rate Limiting**: Prevent abuse
3. **No Content Storage**: Don't store Instagram content
4. **HTTPS Only**: In production
5. **Security Headers**: Add CSP, HSTS, etc.

## 💡 Quick Commands

```bash
# Local development
make dev                # Start Redis + server

# Testing
make test              # Run tests with race detector
make test-coverage     # Generate coverage report

# Building
make build            # Build production binary

# Docker
make docker-up        # Start Redis
make docker-down      # Stop Redis

# Code quality
make lint             # Run linter
make fmt              # Format code
make vuln-check       # Check vulnerabilities
```

## 🤝 Contributing Guidelines

1. Keep functions small and focused
2. Add tests for new features
3. Update documentation
4. Run linter before committing
5. Use conventional commits

## 📚 Resources

- [Instagram URL Patterns](https://developers.facebook.com/docs/instagram)
- [Open Graph Protocol](https://ogp.me/)
- [Telegram Bot API](https://core.telegram.org/bots/api)
- [Colly Documentation](http://go-colly.org/)
- [go-chi Router](https://github.com/go-chi/chi)

## 🆘 Troubleshooting

### "Instagram returns 429"
- Increase retry delay
- Add more User-Agents
- Implement proxy rotation

### "No preview in Telegram"
1. Check if bot User-Agent is detected correctly
2. Verify Open Graph tags in HTML output
3. Clear Telegram cache by adding `?v=timestamp`

### "Redis connection refused"
```bash
docker-compose up -d
docker-compose logs redis
```

### "Parse failed: no metadata found"
- Instagram might have changed HTML structure
- Check if Instagram is blocking your IP
- Try with different User-Agent

## 📈 Future Ideas

1. **Analytics Dashboard**: Track popular content, usage patterns
2. **Browser Extension**: Auto-convert Instagram links
3. **API Mode**: JSON API for programmatic access
4. **Batch Processing**: Handle multiple URLs at once
5. **ML-based Description**: Generate better descriptions using AI
6. **Multi-platform**: Support TikTok, YouTube Shorts

---

*This CLAUDE.md file is designed to provide context for Claude Code or any AI assistant working on this project. Keep it updated as the project evolves.*
