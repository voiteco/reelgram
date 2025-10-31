package config

import (
	"time"

	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

type Config struct {
	Server    ServerConfig
	Redis     RedisConfig
	Parser    ParserConfig
	RateLimit RateLimitConfig
}

type ServerConfig struct {
	Addr         string        `env:"SERVER_ADDR" envDefault:":8080"`
	ReadTimeout  time.Duration `env:"SERVER_READ_TIMEOUT" envDefault:"10s"`
	WriteTimeout time.Duration `env:"SERVER_WRITE_TIMEOUT" envDefault:"30s"`
	IdleTimeout  time.Duration `env:"SERVER_IDLE_TIMEOUT" envDefault:"60s"`
}

type RedisConfig struct {
	Addr         string        `env:"REDIS_ADDR" envDefault:"localhost:6379"`
	Password     string        `env:"REDIS_PASSWORD"`
	DB           int           `env:"REDIS_DB" envDefault:"0"`
	CacheTTL     time.Duration `env:"CACHE_TTL" envDefault:"1h"`
	DialTimeout  time.Duration `env:"REDIS_DIAL_TIMEOUT" envDefault:"5s"`
	ReadTimeout  time.Duration `env:"REDIS_READ_TIMEOUT" envDefault:"3s"`
	WriteTimeout time.Duration `env:"REDIS_WRITE_TIMEOUT" envDefault:"3s"`
}

type ParserConfig struct {
	Timeout         time.Duration `env:"PARSER_TIMEOUT" envDefault:"5s"`
	MaxRetries      int           `env:"PARSER_MAX_RETRIES" envDefault:"3"`
	RetryDelay      time.Duration `env:"PARSER_RETRY_DELAY" envDefault:"1s"`
	CacheUserAgents bool          `env:"PARSER_CACHE_USER_AGENTS" envDefault:"true"`
}

type RateLimitConfig struct {
	RequestsPerMinute int           `env:"RATE_LIMIT_RPM" envDefault:"10"`
	BurstSize         int           `env:"RATE_LIMIT_BURST" envDefault:"20"`
	TTL               time.Duration `env:"RATE_LIMIT_TTL" envDefault:"1m"`
}

func Load() (*Config, error) {
	// Load .env file if exists (for local development)
	_ = godotenv.Load()

	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
