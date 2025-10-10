// Code generated for Q-OS Layer 1; DO NOT EDIT manually without reviewing ADR-001.
package middleware

import (
	"context"
	"net/http"

	"goqik-os-shared-base/core/qapi"
)

const contextKeyIdempotencyKey contextKey = "qapi.idempotency_key"

// Idempotency is a middleware that extracts the Idempotency-Key header.
// The key is stored in the request context for downstream idempotency checks.
//
// Note: This middleware only extracts the key; it does NOT perform idempotency validation.
// Validation must be done by the idempotency pack in the application layer.
//
// Behavior:
//   - If Idempotency-Key header is present, store it in context
//   - If header is absent, the context value will be nil (no error)
//   - No UUID format validation is performed at this layer
//
// Example:
//
//	router := http.NewServeMux()
//	router.HandleFunc("/api", myHandler)
//	wrapped := middleware.Idempotency(middleware.Tracing(router))
//	http.ListenAndServe(":8080", wrapped)
//
// @stability: stable
func Idempotency(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get(qapi.HeaderIdempotencyKey)
		if key != "" {
			ctx := context.WithValue(r.Context(), contextKeyIdempotencyKey, key)
			r = r.WithContext(ctx)
		}
		next.ServeHTTP(w, r)
	})
}

// GetIdempotencyKey retrieves the idempotency key from the request context.
// Returns an empty string if the idempotency key is not present.
//
// Example:
//
//	func myWriteHandler(w http.ResponseWriter, r *http.Request) {
//	    key := middleware.GetIdempotencyKey(r.Context())
//	    if key != "" {
//	        decision, err := sharedBase.CheckIdempotency(r.Context(), key)
//	        if decision == abi.DecisionReplay {
//	            // Return cached response
//	        }
//	    }
//	    // Process request normally
//	}
//
// @stability: stable
func GetIdempotencyKey(ctx context.Context) string {
	if v := ctx.Value(contextKeyIdempotencyKey); v != nil {
		return v.(string)
	}
	return ""
}

// HasIdempotencyKey checks if an idempotency key is present in the context.
// Returns true if the key exists, false otherwise.
//
// Example:
//
//	func myWriteHandler(w http.ResponseWriter, r *http.Request) {
//	    if !middleware.HasIdempotencyKey(r.Context()) {
//	        // Idempotency key is required for this operation
//	        envelope := qapi.Fail(qapi.NewError(
//	            "OS.REQUEST.MISSING_IDEMPOTENCY_KEY",
//	            "Idempotency-Key header is required for write operations",
//	            400,
//	        ))
//	        w.WriteHeader(400)
//	        json.NewEncoder(w).Encode(envelope)
//	        return
//	    }
//	    // Process request
//	}
//
// @stability: stable
func HasIdempotencyKey(ctx context.Context) bool {
	return ctx.Value(contextKeyIdempotencyKey) != nil
}
