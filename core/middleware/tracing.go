// Code generated for Q-OS Layer 1; DO NOT EDIT manually without reviewing ADR-001.
package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"goqik-os-shared-base/core/qapi"
)

// contextKey is a private type for context keys to prevent collisions
type contextKey string

const (
	contextKeyTraceID   contextKey = "qapi.trace_id"
	contextKeyRequestID contextKey = "qapi.request_id"
)

// Tracing is a middleware that extracts or generates trace_id and request_id.
// These identifiers are injected into the request context for downstream use.
//
// Behavior:
//   - If X-Trace-ID header is present, use it; otherwise generate a new UUID
//   - If X-Request-ID header is present, use it; otherwise generate a new UUID
//   - Both IDs are stored in the request context for retrieval by handlers
//
// Example:
//
//	router := http.NewServeMux()
//	router.HandleFunc("/api", myHandler)
//	wrapped := middleware.Tracing(router)
//	http.ListenAndServe(":8080", wrapped)
//
// @stability: stable
func Tracing(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract or generate trace_id
		traceID := r.Header.Get(qapi.HeaderTraceID)
		if traceID == "" {
			traceID = uuid.New().String()
		}

		// Extract or generate request_id
		requestID := r.Header.Get(qapi.HeaderRequestID)
		if requestID == "" {
			requestID = uuid.New().String()
		}

		// Inject into context
		ctx := context.WithValue(r.Context(), contextKeyTraceID, traceID)
		ctx = context.WithValue(ctx, contextKeyRequestID, requestID)

		// Pass to next handler with enriched context
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetTraceID retrieves the trace_id from the request context.
// Returns an empty string if the trace_id is not present.
//
// Example:
//
//	func myHandler(w http.ResponseWriter, r *http.Request) {
//	    traceID := middleware.GetTraceID(r.Context())
//	    log.Printf("Processing request with trace_id=%s", traceID)
//	}
//
// @stability: stable
func GetTraceID(ctx context.Context) string {
	if v := ctx.Value(contextKeyTraceID); v != nil {
		return v.(string)
	}
	return ""
}

// GetRequestID retrieves the request_id from the request context.
// Returns an empty string if the request_id is not present.
//
// Example:
//
//	func myHandler(w http.ResponseWriter, r *http.Request) {
//	    requestID := middleware.GetRequestID(r.Context())
//	    envelope := qapi.OKWithRequestID(myData, requestID)
//	    json.NewEncoder(w).Encode(envelope)
//	}
//
// @stability: stable
func GetRequestID(ctx context.Context) string {
	if v := ctx.Value(contextKeyRequestID); v != nil {
		return v.(string)
	}
	return ""
}
