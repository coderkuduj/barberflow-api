// Package middleware provides HTTP middleware for the BarberFlow API,
// including request ID correlation and request logging that never logs
// credentials or request bodies.
package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	httperr "github.com/swalihu/barberflow-api/internal/http"
	"github.com/swalihu/barberflow-api/internal/logging"
)

type ctxKey int

const requestIDKey ctxKey = 0

// newRequestID returns a random request identifier.
func newRequestID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("req-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf[:])
}

// GetRequestID returns the request ID bound to ctx, or "" if none.
func GetRequestID(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDKey).(string); ok {
		return id
	}
	return ""
}

// RequestID generates (or echoes an inbound) X-Request-ID, binds it to the
// request context, and echoes it on the response header so clients and
// services can correlate a request across hops.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimSpace(r.Header.Get("X-Request-ID"))
		if id == "" {
			id = newRequestID()
		}
		w.Header().Set("X-Request-ID", id)
		ctx := context.WithValue(r.Context(), requestIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// statusRecorder captures the response status code without buffering the body.
type statusRecorder struct {
	http.ResponseWriter
	code  int
	wrote bool
}

func (rw *statusRecorder) WriteHeader(code int) {
	rw.code = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *statusRecorder) Write(b []byte) (int, error) {
	if !rw.wrote {
		rw.wrote = true
		if rw.code == 0 {
			rw.code = http.StatusOK
		}
	}
	return rw.ResponseWriter.Write(b)
}

// Logging returns middleware that logs each completed request with its request
// ID, method, path, status, and duration. It deliberately does not log
// request bodies, headers (which may carry credentials), or query values.
func Logging(logger *logging.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			id := GetRequestID(r.Context())
			rw := &statusRecorder{ResponseWriter: w}
			next.ServeHTTP(rw, r)
			if rw.code == 0 {
				rw.code = http.StatusOK
			}
			logger.Info("request completed",
				"request_id", id,
				"method", r.Method,
				"path", r.URL.Path,
				"status", rw.code,
				"duration", time.Since(start).String(),
			)
		})
	}
}

// Recovery recovers from panics in downstream handlers, logs the incident with
// the request ID, and returns a 500 with a client-safe message. The panic
// value and stack trace are never sent to the client.
func Recovery(logger *logging.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					logger.Error("panic recovered",
						"request_id", GetRequestID(r.Context()),
						"panic", fmt.Sprint(rec),
					)
					httperr.WriteAppError(w, httperr.InternalError(errors.New("internal panic")), GetRequestID(r.Context()))
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// BodyLimit rejects requests whose body exceeds maxBytes with a 413. It wraps
// the request body so any read past the limit fails with an oversized-body
// error.
func BodyLimit(maxBytes int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			next.ServeHTTP(w, r)
		})
	}
}
