package main

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"testing"
	"time"
)

// Полный запуск с настоящими PostgreSQL и Redis: сервер готов к работе и штатно завершается.
func TestRun(t *testing.T) {
	env := map[string]string{
		"ADDR":         "127.0.0.1:0",
		"DATABASE_URL": os.Getenv("TEST_DATABASE_URL"),
		"REDIS_URL":    os.Getenv("TEST_REDIS_URL"),
	}
	if env["DATABASE_URL"] == "" || env["REDIS_URL"] == "" {
		t.Skip("TEST_DATABASE_URL and TEST_REDIS_URL are not set")
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	logReader, logWriter := io.Pipe()
	done := make(chan error, 1)
	go func() {
		err := run(ctx, func(k string) string { return env[k] }, logWriter)
		logWriter.Close()
		done <- err
	}()

	// Порт выбирает система, узнаём его из лога.
	addr := make(chan string, 1)
	go func() {
		defer close(addr)
		for sc := bufio.NewScanner(logReader); sc.Scan(); {
			var line struct{ Msg, Addr string }
			if json.Unmarshal(sc.Bytes(), &line) == nil && line.Msg == "backend listening" {
				addr <- line.Addr
			}
		}
	}()
	a, ok := <-addr
	if !ok {
		t.Fatalf("server did not start: %v", <-done)
	}

	resp, err := http.Get("http://" + a + "/readyz")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Errorf("readyz: status %d, body %s", resp.StatusCode, body)
	}

	cancel()
	if err := waitFor(t, done); err != nil {
		t.Errorf("run returned %v", err)
	}
}

func TestRunRejectsBadConfig(t *testing.T) {
	if err := run(t.Context(), func(string) string { return "" }, io.Discard); err == nil {
		t.Error("expected a configuration error")
	}
}

// Запрос, начатый до остановки, должен получить ответ.
func TestServeFinishesActiveRequests(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		io.WriteString(w, "done")
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	served := make(chan error, 1)
	go func() {
		served <- serve(ctx, slog.New(slog.DiscardHandler), ln, h, 5*time.Second)
	}()

	type result struct {
		body string
		err  error
	}
	got := make(chan result, 1)
	go func() {
		resp, err := http.Get("http://" + ln.Addr().String())
		if err != nil {
			got <- result{err: err}
			return
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		got <- result{string(b), err}
	}()

	<-started
	cancel()
	select {
	case err := <-served:
		t.Fatalf("serve returned before the request finished: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	close(release)

	if r := <-got; r.err != nil || r.body != "done" {
		t.Errorf("active request: body %q, error %v", r.body, r.err)
	}
	if err := waitFor(t, served); err != nil {
		t.Errorf("serve returned %v", err)
	}
}

func waitFor(t *testing.T, done <-chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(10 * time.Second):
		t.Fatal("server did not stop")
		return nil
	}
}
