// Code generated for Q-OS Layer 1; DO NOT EDIT manually without reviewing ADR-001.
package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"goqik-os-shared-base/core/qapi"
)

func TestIdempotencyMiddleware(t *testing.T) {
	expectedKey := "key-123"

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := GetIdempotencyKey(r.Context())
		if key != expectedKey {
			t.Errorf("IdempotencyKey: expected %q, got %q", expectedKey, key)
		}
		w.WriteHeader(http.StatusOK)
	})

	wrapped := Idempotency(handler)

	req := httptest.NewRequest("POST", "/test", nil)
	req.Header.Set(qapi.HeaderIdempotencyKey, expectedKey)
	rr := httptest.NewRecorder()

	wrapped.ServeHTTP(rr, req)
}

func TestIdempotencyWithoutHeader(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := GetIdempotencyKey(r.Context())
		if key != "" {
			t.Errorf("IdempotencyKey should be empty, got %q", key)
		}
		if HasIdempotencyKey(r.Context()) {
			t.Error("HasIdempotencyKey should return false")
		}
		w.WriteHeader(http.StatusOK)
	})

	wrapped := Idempotency(handler)

	req := httptest.NewRequest("POST", "/test", nil)
	rr := httptest.NewRecorder()

	wrapped.ServeHTTP(rr, req)
}

func TestGetIdempotencyKeyReturnsEmpty(t *testing.T) {
	req := httptest.NewRequest("GET", "/test", nil)
	key := GetIdempotencyKey(req.Context())

	if key != "" {
		t.Errorf("Expected empty string, got %q", key)
	}
}

func TestHasIdempotencyKey(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		expected bool
	}{
		{"With key", "key-123", true},
		{"Empty key", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hasKey := HasIdempotencyKey(r.Context())
				if hasKey != tt.expected {
					t.Errorf("HasIdempotencyKey: expected %v, got %v", tt.expected, hasKey)
				}
				w.WriteHeader(http.StatusOK)
			})

			wrapped := Idempotency(handler)

			req := httptest.NewRequest("POST", "/test", nil)
			if tt.key != "" {
				req.Header.Set(qapi.HeaderIdempotencyKey, tt.key)
			}
			rr := httptest.NewRecorder()

			wrapped.ServeHTTP(rr, req)
		})
	}
}

func TestIdempotencyDoesNotValidateFormat(t *testing.T) {
	// Middleware should not validate UUID format
	invalidKeys := []string{
		"not-a-uuid",
		"12345",
		"abc",
	}

	for _, key := range invalidKeys {
		t.Run(key, func(t *testing.T) {
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				extractedKey := GetIdempotencyKey(r.Context())
				if extractedKey != key {
					t.Errorf("Key should be extracted as-is: expected %q, got %q", key, extractedKey)
				}
				w.WriteHeader(http.StatusOK)
			})

			wrapped := Idempotency(handler)

			req := httptest.NewRequest("POST", "/test", nil)
			req.Header.Set(qapi.HeaderIdempotencyKey, key)
			rr := httptest.NewRecorder()

			wrapped.ServeHTTP(rr, req)
		})
	}
}

func TestIdempotencyMiddlewareChaining(t *testing.T) {
	expectedKey := "chained-key"

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := GetIdempotencyKey(r.Context())
		if key != expectedKey {
			t.Errorf("Key not available in final handler: expected %q, got %q", expectedKey, key)
		}
		w.WriteHeader(http.StatusOK)
	})

	otherMiddleware := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Should still have access to idempotency key
			key := GetIdempotencyKey(r.Context())
			if key != expectedKey {
				t.Errorf("Key not available in chained middleware: expected %q, got %q", expectedKey, key)
			}
			next.ServeHTTP(w, r)
		})
	}

	wrapped := Idempotency(otherMiddleware(handler))

	req := httptest.NewRequest("POST", "/test", nil)
	req.Header.Set(qapi.HeaderIdempotencyKey, expectedKey)
	rr := httptest.NewRecorder()

	wrapped.ServeHTTP(rr, req)
}
