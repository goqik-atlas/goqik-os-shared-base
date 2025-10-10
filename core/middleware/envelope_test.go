// Code generated for Q-OS Layer 1; DO NOT EDIT manually without reviewing ADR-001.
package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"goqik-os-shared-base/core/qapi"
)

func TestEnvelopeMiddleware(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	wrapped := Envelope(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	rr := httptest.NewRecorder()

	wrapped.ServeHTTP(rr, req)

	// Check headers
	if version := rr.Header().Get(qapi.HeaderQAPIVersion); version != qapi.QAPIVersion {
		t.Errorf("X-QAPI-Version: expected %q, got %q", qapi.QAPIVersion, version)
	}
	if contentType := rr.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("Content-Type: expected %q, got %q", "application/json", contentType)
	}
}

func TestEnvelopePanicRecovery(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("test panic")
	})

	// Wrap with Tracing first to ensure trace_id is available
	wrapped := Envelope(Tracing(handler))

	req := httptest.NewRequest("GET", "/test", nil)
	rr := httptest.NewRecorder()

	// Should not panic
	wrapped.ServeHTTP(rr, req)

	// Should return 500
	if rr.Code != http.StatusInternalServerError {
		t.Errorf("Expected status 500 after panic, got %d", rr.Code)
	}

	// Should have JSON content type
	if contentType := rr.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("Content-Type after panic: expected %q, got %q", "application/json", contentType)
	}
}

func TestEnvelopeWithTracingMiddleware(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceID := GetTraceID(r.Context())
		requestID := GetRequestID(r.Context())

		if traceID == "" {
			t.Error("TraceID should be available")
		}
		if requestID == "" {
			t.Error("RequestID should be available")
		}

		w.WriteHeader(http.StatusOK)
	})

	wrapped := Envelope(Tracing(handler))

	req := httptest.NewRequest("GET", "/test", nil)
	rr := httptest.NewRecorder()

	wrapped.ServeHTTP(rr, req)
}

func TestResponseWriterCapture(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte("test"))
	})

	wrapped := Envelope(handler)

	req := httptest.NewRequest("POST", "/test", nil)
	rr := httptest.NewRecorder()

	wrapped.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", rr.Code)
	}
}

func TestEnvelopeMiddlewareOrder(t *testing.T) {
	// Test that Envelope should be applied after Tracing
	var capturedTraceID string

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedTraceID = GetTraceID(r.Context())
		w.WriteHeader(http.StatusOK)
	})

	// Correct order: Envelope(Tracing(handler))
	wrapped := Envelope(Tracing(handler))

	req := httptest.NewRequest("GET", "/test", nil)
	rr := httptest.NewRecorder()

	wrapped.ServeHTTP(rr, req)

	if capturedTraceID == "" {
		t.Error("TraceID should be available when Envelope wraps Tracing")
	}
}

func TestEnvelopePanicWithTraceID(t *testing.T) {
	expectedTraceID := "panic-trace-123"

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("deliberate panic")
	})

	wrapped := Envelope(Tracing(handler))

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set(qapi.HeaderTraceID, expectedTraceID)
	rr := httptest.NewRecorder()

	wrapped.ServeHTTP(rr, req)

	// Should recover and return 500
	if rr.Code != http.StatusInternalServerError {
		t.Errorf("Expected status 500, got %d", rr.Code)
	}

	// Response should still have Q-API headers
	if version := rr.Header().Get(qapi.HeaderQAPIVersion); version != qapi.QAPIVersion {
		t.Errorf("X-QAPI-Version should be set even after panic")
	}
}
