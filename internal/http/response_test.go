package http

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func decodeJSON[T any](t *testing.T, res *http.Response) T {
	t.Helper()
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read body error: %v", err)
	}
	var v T
	if err := json.Unmarshal(body, &v); err != nil {
		t.Fatalf("unmarshal error: %v (body=%q)", err, body)
	}
	return v
}

func TestWriteJSONSetsContentTypeAndStatus(t *testing.T) {
	type payload struct {
		OK    bool   `json:"ok"`
		Count int    `json:"count"`
		Name  string `json:"name"`
	}
	rec := httptest.NewRecorder()

	if err := WriteJSON(rec, http.StatusCreated, payload{OK: true, Count: 3, Name: "a"}); err != nil {
		t.Fatalf("WriteJSON error: %v", err)
	}

	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("content-type = %q, want application/json", ct)
	}
	var got payload
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !got.OK || got.Count != 3 || got.Name != "a" {
		t.Errorf("payload = %+v", got)
	}
}

func TestWriteErrorStableCodesAndHeaders(t *testing.T) {
	cases := []struct {
		code   string
		status int
	}{
		{CodeInvalidRequest, http.StatusBadRequest},
		{CodeNotFound, http.StatusNotFound},
		{CodeUnauthorized, http.StatusUnauthorized},
		{CodeForbidden, http.StatusForbidden},
		{CodeTooManyRequests, http.StatusTooManyRequests},
		{CodeConflict, http.StatusConflict},
		{CodeInternalError, http.StatusInternalServerError},
		{CodeServiceUnavailable, http.StatusServiceUnavailable},
		{"unknown_code", http.StatusInternalServerError},
	}
	for _, tc := range cases {
		t.Run(tc.code, func(t *testing.T) {
			rec := httptest.NewRecorder()
			WriteError(rec, tc.status, tc.code, "something happened")

			if rec.Code != tc.status {
				t.Errorf("status = %d, want %d", rec.Code, tc.status)
			}
			if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
				t.Errorf("content-type = %q, want application/json", ct)
			}
			got := decodeJSON[ErrorResponse](t, rec.Result())
			if got.Error != tc.code {
				t.Errorf("error = %q, want %q", got.Error, tc.code)
			}
			if got.Message != "something happened" {
				t.Errorf("message = %q, want %q", got.Message, "something happened")
			}
		})
	}
}

func TestInternalErrorDoesNotLeakCause(t *testing.T) {
	cause := errors.New("secret db connection string leaked")
	err := InternalError(cause)

	rec := httptest.NewRecorder()
	WriteAppError(rec, err, "req-123")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	got := decodeJSON[ErrorResponse](t, rec.Result())
	if got.Error != CodeInternalError {
		t.Errorf("error = %q, want %q", got.Error, CodeInternalError)
	}
	if got.Message != "An unexpected error occurred" {
		t.Errorf("message = %q, want generic message", got.Message)
	}
	if got.RequestID != "req-123" {
		t.Errorf("request_id = %q, want %q", got.RequestID, "req-123")
	}
	// The internal cause must not appear anywhere in the response.
	body := rec.Body.String()
	if strings.Contains(body, "secret db connection string") {
		t.Error("response leaked internal cause")
	}
	if strings.Contains(body, cause.Error()) {
		t.Error("response leaked internal cause text")
	}
}

func TestAppErrorUnwrapReturnsCause(t *testing.T) {
	cause := errors.New("underlying cause")
	err := NewAppError(CodeNotFound, "not found", cause)
	if errors.Unwrap(err) != cause {
		t.Error("Unwrap did not return the cause")
	}
	if err.Error() != "not found: underlying cause" {
		t.Errorf("Error() = %q", err.Error())
	}
}
