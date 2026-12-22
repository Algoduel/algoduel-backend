// Package config читает настройки бэкенда из переменных окружения.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// Config — настройки запуска бэкенда.
type Config struct {
	Addr            string        // ADDR: адрес HTTP-сервера
	DatabaseURL     string        // DATABASE_URL: строка подключения к PostgreSQL
	RedisURL        string        // REDIS_URL: строка подключения к Redis
	LogLevel        slog.Level    // LOG_LEVEL: debug, info, warn или error
	ShutdownTimeout time.Duration // SHUTDOWN_TIMEOUT: сколько ждать завершения запросов
}

// Load собирает настройки через getenv (обычно os.Getenv) и сообщает сразу обо всех ошибках.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		Addr:            ":8080",
		DatabaseURL:     getenv("DATABASE_URL"),
		RedisURL:        getenv("REDIS_URL"),
		LogLevel:        slog.LevelInfo,
		ShutdownTimeout: 10 * time.Second,
	}
	var errs []error

	if v := getenv("ADDR"); v != "" {
		cfg.Addr = v
	}
	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	if cfg.RedisURL == "" {
		errs = append(errs, errors.New("REDIS_URL is required"))
	}
	if v := getenv("LOG_LEVEL"); v != "" {
		if err := cfg.LogLevel.UnmarshalText([]byte(v)); err != nil {
			errs = append(errs, fmt.Errorf("LOG_LEVEL: %w", err))
		}
	}
	if v := getenv("SHUTDOWN_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err == nil && d <= 0 {
			err = fmt.Errorf("must be positive, got %s", v)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("SHUTDOWN_TIMEOUT: %w", err))
		}
		cfg.ShutdownTimeout = d
	}

	if err := errors.Join(errs...); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
