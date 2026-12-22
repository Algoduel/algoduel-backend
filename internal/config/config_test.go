package config

import (
	"log/slog"
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadDefaults(t *testing.T) {
	got, err := Load(env(map[string]string{"DATABASE_URL": "postgres://db", "REDIS_URL": "redis://r"}))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		Addr:            ":8080",
		DatabaseURL:     "postgres://db",
		RedisURL:        "redis://r",
		LogLevel:        slog.LevelInfo,
		ShutdownTimeout: 10 * time.Second,
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestLoadOverrides(t *testing.T) {
	got, err := Load(env(map[string]string{
		"ADDR": "127.0.0.1:9000", "DATABASE_URL": "postgres://db", "REDIS_URL": "redis://r",
		"LOG_LEVEL": "debug", "SHUTDOWN_TIMEOUT": "3s",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if got.Addr != "127.0.0.1:9000" || got.LogLevel != slog.LevelDebug || got.ShutdownTimeout != 3*time.Second {
		t.Errorf("overrides not applied: %+v", got)
	}
}

func TestLoadReportsAllErrors(t *testing.T) {
	_, err := Load(env(map[string]string{"LOG_LEVEL": "loud", "SHUTDOWN_TIMEOUT": "-1s"}))
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, name := range []string{"DATABASE_URL", "REDIS_URL", "LOG_LEVEL", "SHUTDOWN_TIMEOUT"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error does not mention %s: %v", name, err)
		}
	}
}
