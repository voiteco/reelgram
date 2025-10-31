# 🎬 ReelGram

Instagram content preview service that generates rich previews for Reels, Posts, and Stories in messaging apps like Telegram, WhatsApp, and Discord.

## 🚀 Features

- **Universal Instagram Support**: Works with Reels (`/reel/`), Posts (`/p/`), and Stories (`/stories/`)
- **Smart Routing**: Bots get preview pages, humans get redirected to Instagram
- **Mobile Deep Links**: Opens Instagram app on mobile devices
- **User-Agent Rotation**: Avoids Instagram rate limiting
- **Redis Caching**: 1-hour cache for parsed metadata
- **Rate Limiting**: Configurable per-IP limits
- **Production Ready**: Structured logging, graceful shutdown, health checks

## 📦 Installation

### Prerequisites

- Go 1.22+
- Redis 7.0+
- Make (optional)

### Quick Start

1. Clone the repository:
```bash
git clone https://github.com/voiteco/reelgram.git
cd reelgram
```

2. Start Redis:
```bash
docker-compose up -d
# OR use your existing Redis instance
```

3. Copy environment config:
```bash
cp .env.example .env
# Edit .env if needed
```

4. Run the service:
```bash
make run
# OR
go run cmd/server/main.go
```

The service will be available at `http://localhost:8080`

## 🔧 Usage

### Basic Usage

Simply replace `instagram.com` with your domain in any Instagram URL:

```
Original: https://www.instagram.com/reel/ABC123XYZ/
ReelGram: https://yourdomain.com/reel/ABC123XYZ/
```

### Examples

```bash
# Reels
https://yourdomain.com/reel/DQcAAdiEUo1/?igsh=bWdodHI4azhnNW44

# Posts
https://yourdomain.com/p/C0nFuS3d_ID/

# Stories
https://yourdomain.com/stories/username/3012345678901234567/
```

### How It Works

1. **Bot Detection**: When Telegram/WhatsApp bot accesses the URL, it receives an HTML page with Open Graph meta tags
2. **Human Visitors**: Regular users are redirected to Instagram (app on mobile, web on desktop)
3. **Caching**: Metadata is cached in Redis for 1 hour to reduce Instagram requests

## ⚙️ Configuration

All configuration is done via environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_ADDR` | `:8080` | Server listen address |
| `SERVER_WRITE_TIMEOUT` | `30s` | HTTP write timeout |
| `REDIS_ADDR` | `localhost:6379` | Redis server address |
| `CACHE_TTL` | `1h` | Cache TTL for metadata |
| `RATE_LIMIT_RPM` | `10` | Requests per minute per IP |
| `PARSER_TIMEOUT` | `5s` | Instagram fetch timeout |
| `PARSER_MAX_RETRIES` | `3` | Max retry attempts |

See `.env.example` for all options.

## 🏗️ Development

### Project Structure

```
reelgram/
├── cmd/server/         # Application entry point
├── internal/
│   ├── cache/         # Redis cache implementation
│   ├── config/        # Configuration management
│   ├── handler/       # HTTP handlers and routing
│   ├── parser/        # Instagram content parser
│   └── server/        # HTTP server setup
├── docker-compose.yml # Local Redis setup
├── Makefile          # Build commands
└── .env.example      # Configuration template
```

### Available Commands

```bash
make help          # Show all commands
make run          # Run the application
make build        # Build binary
make test         # Run tests with race detector
make lint         # Run linter
make docker-up    # Start Redis
make dev          # Start full dev environment
```

### Running Tests

```bash
# Run all tests
make test

# With coverage
make test-coverage

# Specific package
go test -race ./internal/cache/...
```

## 🐛 Troubleshooting

### Instagram Returns 429 (Rate Limited)

- Increase `PARSER_RETRY_DELAY` 
- Add more User-Agents to rotation
- Consider using proxy rotation

### Redis Connection Failed

```bash
# Check Redis is running
docker-compose ps

# Check Redis connectivity
redis-cli ping
```

### No Preview in Telegram

1. Check the `/healthz` endpoint
2. Verify Open Graph tags are present in HTML
3. Clear Telegram's cache: send URL with `?v=timestamp`

## 🚀 Production Deployment

### Binary Deployment

```bash
# Build for production
CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o reelgram cmd/server/main.go

# Run with systemd
sudo systemctl start reelgram
```

### Docker Deployment

```dockerfile
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -ldflags="-w -s" -o reelgram cmd/server/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
COPY --from=builder /app/reelgram /reelgram
EXPOSE 8080
CMD ["/reelgram"]
```

### Nginx Proxy

```nginx
server {
    listen 80;
    server_name reelgram.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header Host $host;
    }
}
```

## 📊 Monitoring

### Health Checks

- `/healthz` - Basic health check
- `/readyz` - Readiness probe (includes Redis check)

### Metrics (Future)

Planning to add Prometheus metrics at `/metrics`:
- Request count by endpoint
- Cache hit/miss ratio
- Instagram parse duration
- Rate limit hits

## 🗺️ Roadmap

- [ ] Proxy support for avoiding rate limits
- [ ] Webhook notifications for parse failures
- [ ] Admin API for cache management
- [ ] Multi-region cache replication
- [ ] Analytics dashboard
- [ ] IGTV support
- [ ] Highlights support

## 🔒 Security

- Input validation on all Instagram URLs
- Rate limiting per IP address
- No storage of Instagram content
- Read-only Redis access for cache
- Secure headers in responses

## 📄 License

MIT License - see LICENSE file

## 🤝 Contributing

Contributions are welcome! Please:

1. Fork the repository
2. Create a feature branch
3. Run tests and linter
4. Submit a pull request

## ⚠️ Disclaimer

This tool is for educational purposes. Respect Instagram's Terms of Service and robots.txt. The tool does not download or store Instagram content, it only parses publicly available metadata.

## 💬 Support

- GitHub Issues: [github.com/voiteco/reelgram/issues](https://github.com/voiteco/reelgram/issues)
- Email: support@reelgram.com

---

Built with ❤️ using Go
