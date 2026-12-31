package logging

import (
	"bytes"
	"strings"
	"testing"
)

func TestRedactionHidesSensitiveValues(t *testing.T) {
	buf := &bytes.Buffer{}
	logger, err := New(Options{Level: "info", Output: buf})
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	logger.Info("connecting", "db_password", "super-secret", "db_host", "localhost")
	logger.Warn("auth", "token", "abc123secret", "user", "alice")
	logger.Error("boom", "secret", "should-not-appear", "code", 500)

	out := buf.String()

	// Sensitive values must be redacted.
	if strings.Contains(out, "super-secret") {
		t.Error("output leaked db_password value")
	}
	if strings.Contains(out, "abc123secret") {
		t.Error("output leaked token value")
	}
	if strings.Contains(out, "should-not-appear") {
		t.Error("output leaked secret value")
	}
	if !strings.Contains(out, "[REDACTED]") {
		t.Error("output does not contain redaction placeholder")
	}

	// Non-sensitive values must be present.
	if !strings.Contains(out, "localhost") {
		t.Error("output missing non-sensitive db_host value")
	}
	if !strings.Contains(out, "alice") {
		t.Error("output missing non-sensitive user value")
	}
}

func TestNoRedactionWhenNoSensitiveAttrs(t *testing.T) {
	buf := &bytes.Buffer{}
	logger, err := New(Options{Output: buf})
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	logger.Info("startup", "port", 8080, "env", "test")
	out := buf.String()
	if strings.Contains(out, "[REDACTED]") {
		t.Error("output contains redaction placeholder with no sensitive attrs")
	}
	if !strings.Contains(out, "8080") {
		t.Error("output missing port value")
	}
}
