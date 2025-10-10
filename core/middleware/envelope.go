// Code generated for Q-OS Layer 1; DO NOT EDIT manually without reviewing ADR-001.
package middleware

import (
	"encoding/json"
	"net/http"

	"goqik-os-shared-base/core/qapi"
)

// Envelope is a middleware that ensures all responses follow Q-API 3.3 standards.
// It adds required headers and handles panic recovery with error envelopes.
//
// Behavior:
//   - Adds X-QAPI-Version: 3.3 header to all responses
//   - Sets Content-Type: application/json for all responses
//   - Recovers from panics and returns a 500 error envelope with trace_id
//
// Important: This middleware should be applied early in the chain, typically
// after Tracing middleware to ensure trace_id is available for error responses.
//
// Example:
//
//	router := http.NewServeMux()
//	router.HandleFunc("/api", myHandler)
//	wrapped := middleware.Envelope(middleware.Tracing(router))
//	http.ListenAndServe(":8080", wrapped)
//
// @stability: stable
func Envelope(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Create response wrapper to capture status code
		rw := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		// Add standard Q-API headers
		w.Header().Set(qapi.HeaderQAPIVersion, qapi.QAPIVersion)
		w.Header().Set("Content-Type", "application/json")

		// Panic recovery: convert panics to error envelopes
		defer func() {
			if err := recover(); err != nil {
				requestID := GetRequestID(r.Context())
				traceID := GetTraceID(r.Context())

				qerr := qapi.Internal("Internal server error")
				qerr.TraceID = traceID

				envelope := qapi.FailWithRequestID(qerr, requestID)
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(envelope)
			}
		}()

		// Pass request to next handler
		next.ServeHTTP(rw, r)
	})
}

// responseWriter wraps http.ResponseWriter to capture the HTTP status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader captures the status code and delegates to the underlying ResponseWriter
func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
