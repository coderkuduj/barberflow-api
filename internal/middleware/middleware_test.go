package middleware

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/swalihu/barberflow-api/internal/logging"
)

func TestRequestIDGeneratedWhenAbsent(t *testing.T) {
	var seen string
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = GetRequestID(r.Context())
		w.WriteHeader(http.StatusOK)
	})
	h := RequestID(next)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	id := rec.Header().Get("X-Request-ID")
	if id == "" {
		t.Error("response missing X-Request-ID header")
	}
	if seen != id {
		t.Errorf("context request_id = %q, header = %q", seen, id)
	}
}

func TestRequestIDEchoedWhenPresent(t *testing.T) {
	const inbound = "client-req-42"
	var seen string
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = GetRequestID(r.Context())
		w.WriteHeader(http.StatusOK)
	})
	h := RequestID(next)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("X-Request-ID", inbound)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	id := rec.Header().Get("X-Request-ID")
	if id != inbound {
		t.Errorf("echoed id = %q, want %q", id, inbound)
	}
	if seen != inbound {
		t.Errorf("context id = %q, want %q", seen, inbound)
	}
}

func TestLoggingOmitsCredentials(t *testing.T) {
	var buf bytes.Buffer
	logger, err := logging.New(logging.Options{Output: &buf, Level: "info"})
	if err != nil {
		t.Fatalf("logging.New error: %v", err)
	}

	secret := "super-secret-token"
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.Header.Get("Authorization") // credentials present but not logged
		w.WriteHeader(http.StatusOK)
	})
	h := RequestID(Logging(logger)(next))

	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	req.Header.Set("Authorization", "Bearer "+secret)
	req.Header.Set("X-Request-ID", "fixed-id")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	out := buf.String()
	if strings.Contains(out, secret) {
		t.Error("log leaked bearer token")
	}
	if strings.Contains(out, "Authorization") {
		t.Error("log leaked Authorization header name")
	}
	for _, field := range []string{"fixed-id", "POST", "/login", "200"} {
		if !strings.Contains(out, field) {
			t.Errorf("log missing %q: %q", field, out)
		}
	}
}

func TestStatusDefaultsToOK(t *testing.T) {
	var buf bytes.Buffer
	logger, _ := logging.New(logging.Options{Output: &buf, Level: "info"})
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// intentionally never calls WriteHeader
	})
	h := Logging(logger)(next)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	out := buf.String()
	if !strings.Contains(out, `"status":200`) {
		t.Errorf("log did not record default 200 status: %q", out)
	}
}
