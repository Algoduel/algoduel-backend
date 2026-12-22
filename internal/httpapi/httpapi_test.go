package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

var discard = slog.New(slog.NewTextHandler(io.Discard, nil))

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestHealth(t *testing.T) {
	// Сервер жив, даже когда зависимости недоступны.
	h := New(Deps{Log: discard, Checks: map[string]Check{
		"postgres": func(context.Context) error { return errors.New("down") },
	}})
	rec := get(t, h, "/healthz")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", rec.Code)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"status":"ok"}` {
		t.Errorf("body %s", got)
	}
}

func TestReadiness(t *testing.T) {
	up := func(context.Context) error { return nil }
	down := func(context.Context) error { return errors.New("dial tcp 10.0.0.5: refused") }
	tests := []struct {
		name       string
		checks     map[string]Check
		wantCode   int
		wantStatus string
		wantRedis  string
	}{
		{"all up", map[string]Check{"postgres": up, "redis": up}, 200, "ok", "ok"},
		{"redis down", map[string]Check{"postgres": up, "redis": down}, 503, "unavailable", "unavailable"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := get(t, New(Deps{Log: discard, Checks: tt.checks}), "/readyz")
			if rec.Code != tt.wantCode {
				t.Errorf("status %d, want %d", rec.Code, tt.wantCode)
			}
			var body struct {
				Status string
				Checks map[string]string
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Status != tt.wantStatus || body.Checks["postgres"] != "ok" || body.Checks["redis"] != tt.wantRedis {
				t.Errorf("body %+v", body)
			}
			if strings.Contains(rec.Body.String(), "10.0.0.5") {
				t.Error("response leaks the error text")
			}
		})
	}
}

func TestRecovery(t *testing.T) {
	h := withLogging(discard, withRecovery(discard, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})))
	if rec := get(t, h, "/"); rec.Code != http.StatusInternalServerError {
		t.Errorf("status %d, want 500", rec.Code)
	}
}

// Клиент генерируется по docs/openapi.yaml, поэтому файл не должен отставать от кода.
func TestOpenAPIFileIsUpToDate(t *testing.T) {
	want, err := OpenAPI()
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../docs/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Error("docs/openapi.yaml is stale, run: go generate ./...")
	}
}
