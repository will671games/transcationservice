package config

import (
	"log/slog"

	"github.com/ilyakaznacheev/cleanenv"
)

func NewConfigFromEnv[T any]() T {
	cfg := new(T)
	err := cleanenv.ReadEnv(cfg)
	if err != nil {
		slog.Error("failed to read config", slog.String("error", err.Error()))
	}
	return *cfg
}

type GlobalConfig struct {
	LogLevel    int  `env:"LOG_LEVEL" env-default:"-4"`
	Development bool `env:"DEVELOPMENT" env-default:"false"`
}

func (g GlobalConfig) Level() slog.Level {
	return slog.Level(g.LogLevel)
}

type HttpConfig struct {
	Port      string `env:"LISTEN_PORT" env-default:"8080"`
	AuthToken string `env:"AUTH_TOKEN" env-default:""`
}

type DBConfig struct {
	Host         string `env:"DB_HOST" env-default:"localhost"`
	Port         string `env:"DB_PORT" env-default:"5432"`
	User         string `env:"DB_USER" env-default:"postgres"`
	Password     string `env:"DB_PASSWORD" env-default:"postgres"`
	Database     string `env:"DB_NAME" env-default:"transactions"`
	SSLMode      string `env:"DB_SSL_MODE" env-default:"disable"`
	PoolMaxConns int    `env:"DB_POOL_MAX_CONNS" env-default:"64"`
	Migrate      bool   `env:"DB_MIGRATE" env-default:"true"`
}
