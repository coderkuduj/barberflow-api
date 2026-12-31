// Package http provides standardized JSON responses and errors for the
// BarberFlow HTTP API. All responses use the application/json content type,
// status codes are stable per error kind, and internal errors never leak
// stack traces, SQL, or provider failures to the client.
package http

import (
	"encoding/json"
	"net/http"
)

// ErrorResponse is the standardized error body returned to clients.
type ErrorResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message,omitempty"`
	RequestID string `json:"request_id,omitempty"`
}

// AppError is an application error with a stable, client-safe code. The
// internal cause (err) is kept out of the public message.
type AppError struct {
	Code    string
	Message string
	err     error
}

// Error implements the error interface.
func (e *AppError) Error() string {
	if e.err != nil {
		return e.Message + ": " + e.err.Error()
	}
	return e.Message
}

// Unwrap returns the internal cause for logging; it is never sent to clients.
func (e *AppError) Unwrap() error {
	return e.err
}

// NewAppError creates an application error with a stable code and a
// client-safe message. The internal cause is recorded for logging only.
func NewAppError(code, message string, cause error) *AppError {
	return &AppError{Code: code, Message: message, err: cause}
}

// Standard error codes.
const (
	CodeInvalidRequest     = "invalid_request"
	CodeNotFound           = "not_found"
	CodeUnauthorized       = "unauthorized"
	CodeForbidden          = "forbidden"
	CodeTooManyRequests    = "rate_limited"
	CodeConflict           = "conflict"
	CodeInternalError      = "internal_error"
	CodeServiceUnavailable = "service_unavailable"
)

// InternalError wraps an unexpected internal failure into a client-safe
// error. The message is generic so no internals are exposed.
func InternalError(cause error) *AppError {
	return &AppError{
		Code:    CodeInternalError,
		Message: "An unexpected error occurred",
		err:     cause,
	}
}

// WriteJSON marshals v as JSON and writes it with the given status and the
// application/json content type.
func WriteJSON(w http.ResponseWriter, status int, v any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(v)
}

// WriteError writes a standardized ErrorResponse with the given status.
func WriteError(w http.ResponseWriter, status int, errCode, message string) {
	_ = WriteJSON(w, status, ErrorResponse{
		Error:   errCode,
		Message: message,
	})
}

// WriteAppError writes an AppError using a status derived from its code and a
// client-safe message. Internal causes are not exposed.
func WriteAppError(w http.ResponseWriter, err *AppError, requestID string) {
	status := statusForCode(err.Code)
	_ = WriteJSON(w, status, ErrorResponse{
		Error:     err.Code,
		Message:   err.Message,
		RequestID: requestID,
	})
}

// statusForCode maps an error code to an HTTP status code.
func statusForCode(code string) int {
	switch code {
	case CodeInvalidRequest:
		return http.StatusBadRequest
	case CodeNotFound:
		return http.StatusNotFound
	case CodeUnauthorized:
		return http.StatusUnauthorized
	case CodeForbidden:
		return http.StatusForbidden
	case CodeTooManyRequests:
		return http.StatusTooManyRequests
	case CodeConflict:
		return http.StatusConflict
	case CodeServiceUnavailable:
		return http.StatusServiceUnavailable
	case CodeInternalError:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}
