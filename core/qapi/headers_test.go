// Code generated for Q-OS Layer 1; DO NOT EDIT manually without reviewing ADR-001.
package qapi

import "testing"

func TestHeaderConstants(t *testing.T) {
	tests := []struct {
		name     string
		constant string
		expected string
	}{
		{"QAPI Version Header", HeaderQAPIVersion, "X-QAPI-Version"},
		{"Request ID Header", HeaderRequestID, "X-Request-ID"},
		{"Trace ID Header", HeaderTraceID, "X-Trace-ID"},
		{"Tenant ID Header", HeaderTenantID, "X-Tenant-ID"},
		{"Idempotency Key Header", HeaderIdempotencyKey, "Idempotency-Key"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.constant != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, tt.constant)
			}
		})
	}
}

func TestQAPIVersionConstant(t *testing.T) {
	expected := "3.3"
	if QAPIVersion != expected {
		t.Errorf("QAPIVersion: expected %q, got %q", expected, QAPIVersion)
	}
}

func TestHeaderNamesAreNonEmpty(t *testing.T) {
	headers := []struct {
		name  string
		value string
	}{
		{"HeaderQAPIVersion", HeaderQAPIVersion},
		{"HeaderRequestID", HeaderRequestID},
		{"HeaderTraceID", HeaderTraceID},
		{"HeaderTenantID", HeaderTenantID},
		{"HeaderIdempotencyKey", HeaderIdempotencyKey},
	}

	for _, h := range headers {
		t.Run(h.name, func(t *testing.T) {
			if h.value == "" {
				t.Errorf("%s should not be empty", h.name)
			}
		})
	}
}
