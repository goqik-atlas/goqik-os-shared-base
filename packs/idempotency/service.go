// Code generated for Q-OS Layer 2; DO NOT EDIT manually without reviewing ADR-001.
package idempotency

import (
	"context"
)

// Decision represents the idempotency check result.
type Decision string

const (
	// DecisionAccept indicates the request is new and should be processed.
	DecisionAccept Decision = "accept"

	// DecisionReplay indicates the request is a duplicate and should return cached result.
	DecisionReplay Decision = "replay"
)

// Service defines the interface for idempotency checking.
// Implementations track request keys to detect duplicate submissions.
//
// The idempotency service prevents duplicate processing of requests by tracking
// unique keys (typically from the Idempotency-Key header). When a duplicate is
// detected, the service returns DecisionReplay, allowing the caller to return
// the cached response without re-executing the request.
//
// Example usage:
//
//	svc := idempotency.NewNoop()
//	decision, err := svc.Check(ctx, "idempotency-key-123")
//	if err != nil {
//	    // Handle error
//	}
//	switch decision {
//	case idempotency.DecisionAccept:
//	    // Process request normally
//	case idempotency.DecisionReplay:
//	    // Return cached response
//	}
//
// @stability: stable
type Service interface {
	// Check verifies whether a request with the given key has been seen before.
	//
	// Parameters:
	//   - ctx: Request context (may contain trace_id, tenant_id)
	//   - key: Idempotency key from Idempotency-Key header
	//
	// Returns:
	//   - Decision: DecisionAccept for new requests, DecisionReplay for duplicates
	//   - error: nil on success, error on storage/network failures
	//
	// Implementations should:
	//   - Store keys with TTL (typically 24 hours)
	//   - Be thread-safe
	//   - Handle storage failures gracefully
	Check(ctx context.Context, key string) (Decision, error)
}