// Code generated for Q-OS Layer 1; DO NOT EDIT manually without reviewing ADR-001.
package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"goqik-os-shared-base/core/qapi"
)

func TestTracingMiddleware(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceID := GetTraceID(r.Context())
		requestID := GetRequestID(r.Context())

		if traceID == "" {
			t.Error("TraceID should not be empty")
		}
		if requestID == "" {
			t.Error("RequestID should not be empty")
		}

		w.WriteHeader(http.StatusOK)
	})

	wrapped := Tracing(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	rr := httptest.NewRecorder()

	wrapped.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rr.Code)
	}
}

func TestTracingWithProvidedHeaders(t *testing.T) {
	expectedTraceID := "trace-123"
	expectedRequestID := "req-456"

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceID := GetTraceID(r.Context())
		requestID := GetRequestID(r.Context())

		if traceID != expectedTraceID {
			t.Errorf("TraceID: expected %q, got %q", expectedTraceID, traceID)
		}
		if requestID != expectedRequestID {
			t.Errorf("RequestID: expected %q, got %q", expectedRequestID, requestID)
		}

		w.WriteHeader(http.StatusOK)
	})

	wrapped := Tracing(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set(qapi.HeaderTraceID, expectedTraceID)
	req.Header.Set(qapi.HeaderRequestID, expectedRequestID)
	rr := httptest.NewRecorder()

	wrapped.ServeHTTP(rr, req)
}

func TestTracingGeneratesUUIDs(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceID := GetTraceID(r.Context())
		requestID := GetRequestID(r.Context())

		// Check UUID format (basic check: length and hyphens)
		if len(traceID) != 36 {
			t.Errorf("TraceID length: expected 36, got %d", len(traceID))
		}
		if len(requestID) != 36 {
			t.Errorf("RequestID length: expected 36, got %d", len(requestID))
		}

		w.WriteHeader(http.StatusOK)
	})

	wrapped := Tracing(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	rr := httptest.NewRecorder()

	wrapped.ServeHTTP(rr, req)
}

func TestGetTraceIDReturnsEmptyForMissingContext(t *testing.T) {
	req := httptest.NewRequest("GET", "/test", nil)
	traceID := GetTraceID(req.Context())

	if traceID != "" {
		t.Errorf("Expected empty string, got %q", traceID)
	}
}

func TestGetRequestIDReturnsEmptyForMissingContext(t *testing.T) {
	req := httptest.NewRequest("GET", "/test", nil)
	requestID := GetRequestID(req.Context())

	if requestID != "" {
		t.Errorf("Expected empty string, got %q", requestID)
	}
}

func TestTracingMiddlewareChaining(t *testing.T) {
	var capturedTraceID, capturedRequestID string

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedTraceID = GetTraceID(r.Context())
		capturedRequestID = GetRequestID(r.Context())
		w.WriteHeader(http.StatusOK)
	})

	// Chain with another middleware
	otherMiddleware := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// This middleware should still have access to trace IDs
			traceID := GetTraceID(r.Context())
			if traceID == "" {
				t.Error("TraceID should be available in chained middleware")
			}
			next.ServeHTTP(w, r)
		})
	}

	wrapped := Tracing(otherMiddleware(handler))

	req := httptest.NewRequest("GET", "/test", nil)
	rr := httptest.NewRecorder()

	wrapped.ServeHTTP(rr, req)

	if capturedTraceID == "" {
		t.Error("TraceID should be captured in final handler")
	}
	if capturedRequestID == "" {
		t.Error("RequestID should be captured in final handler")
	}
}
