package server

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/swalihu/barberflow-api/internal/config"
	"github.com/swalihu/barberflow-api/internal/logging"
)

func testServer(t *testing.T) *Server {
	t.Helper()
	cfg := &config.Config{
		HTTPAddr:         ":0",
		HTTPReadTimeout:  5 * time.Second,
		HTTPWriteTimeout: 10 * time.Second,
		HTTPIdleTimeout:  30 * time.Second,
	}
	logger, err := logging.New(logging.Options{Output: io.Discard, Level: "error"})
	if err != nil {
		t.Fatalf("logging.New error: %v", err)
	}
	return New(cfg, logger, nil)
}

func TestHealthEndpointReturnsOK(t *testing.T) {
	srv := testServer(t)
	ts := httptest.NewServer(srv.Handler)
	defer ts.Close()

	res, err := http.Get(ts.URL + "/health/live")
	if err != nil {
		t.Fatalf("GET /health/live error: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want %d", res.StatusCode, http.StatusOK)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read body error: %v", err)
	}
	if !strings.Contains(string(body), `"status":"ok"`) {
		t.Errorf("body = %q, want status ok", body)
	}
	if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("content-type = %q, want application/json", ct)
	}
}

func TestHTTPTimeoutsAreBounded(t *testing.T) {
	srv := testServer(t)

	if srv.ReadHeaderTimeout == 0 {
		t.Error("ReadHeaderTimeout is zero (unbounded)")
	}
	if srv.ReadTimeout == 0 {
		t.Error("ReadTimeout is zero (unbounded)")
	}
	if srv.WriteTimeout == 0 {
		t.Error("WriteTimeout is zero (unbounded)")
	}
	if srv.IdleTimeout == 0 {
		t.Error("IdleTimeout is zero (unbounded)")
	}
	if srv.ReadHeaderTimeout > time.Minute {
		t.Errorf("ReadHeaderTimeout = %v, unexpectedly large", srv.ReadHeaderTimeout)
	}
	if srv.ReadTimeout > time.Minute {
		t.Errorf("ReadTimeout = %v, unexpectedly large", srv.ReadTimeout)
	}
	if srv.WriteTimeout > time.Minute {
		t.Errorf("WriteTimeout = %v, unexpectedly large", srv.WriteTimeout)
	}
}

func TestUnknownRouteReturns404(t *testing.T) {
	srv := testServer(t)
	ts := httptest.NewServer(srv.Handler)
	defer ts.Close()

	res, err := http.Get(ts.URL + "/no-such-route")
	if err != nil {
		t.Fatalf("GET /no-such-route error: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want %d", res.StatusCode, http.StatusNotFound)
	}
}

func TestReadinessReturns503WhenDBDown(t *testing.T) {
	// testServer builds with a nil pool, simulating a database outage.
	srv := testServer(t)
	ts := httptest.NewServer(srv.Handler)
	defer ts.Close()

	// Liveness stays up without contacting dependencies.
	live, err := http.Get(ts.URL + "/health/live")
	if err != nil {
		t.Fatalf("GET /health/live error: %v", err)
	}
	defer live.Body.Close()
	if live.StatusCode != http.StatusOK {
		t.Errorf("liveness status = %d, want %d", live.StatusCode, http.StatusOK)
	}

	// Readiness reports not ready when the database is unreachable.
	ready, err := http.Get(ts.URL + "/health/ready")
	if err != nil {
		t.Fatalf("GET /health/ready error: %v", err)
	}
	defer ready.Body.Close()
	if ready.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("readiness status = %d, want %d", ready.StatusCode, http.StatusServiceUnavailable)
	}
	body, err := io.ReadAll(ready.Body)
	if err != nil {
		t.Fatalf("read body error: %v", err)
	}
	if !strings.Contains(string(body), `"status":"not ready"`) {
		t.Errorf("readiness body = %q, want not ready", body)
	}
}

func TestGracefulShutdown(t *testing.T) {
	srv := testServer(t)
	done := make(chan error, 1)
	go func() {
		done <- srv.ListenAndServe()
	}()
	// Allow the server to begin listening.
	time.Sleep(50 * time.Millisecond)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		t.Fatalf("Shutdown error: %v", err)
	}
	if err := <-done; err != http.ErrServerClosed {
		t.Errorf("ListenAndServe returned %v, want http.ErrServerClosed", err)
	}
}
