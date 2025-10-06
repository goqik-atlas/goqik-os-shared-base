// Code generated for Q-OS Layer 2; DO NOT EDIT manually without reviewing ADR-001.
package idempotency

import (
	"context"
)

// NoopService is a no-operation implementation of Service.
// It always returns DecisionAccept, effectively disabling idempotency checking.
//
// Noop Behavior (契约):
//   - Always returns DecisionAccept (never blocks requests)
//   - Never returns errors
//   - Thread-safe and stateless
//   - No duplicate detection (Quick-only mode)
//
// Use Cases:
//   - Development/testing environments
//   - Services that don't require idempotency protection
//   - Fallback when Redis/storage is unavailable
//   - Quick path routing (no deep path allowed)
//
// Trade-offs:
//   - ✅ Zero external dependencies
//   - ✅ Zero latency overhead
//   - ❌ No duplicate detection
//   - ❌ May process duplicate requests multiple times
//
// @stability: stable
type NoopService struct{}

// NewNoop creates a new NoopService instance.
// The returned service is safe for concurrent use and requires no cleanup.
//
// Example:
//
//	svc := idempotency.NewNoop()
//	decision, _ := svc.Check(ctx, "any-key")
//	// decision will always be DecisionAccept
//
// @stability: stable
func NewNoop() Service {
	return &NoopService{}
}

// Check always returns DecisionAccept without performing any duplicate detection.
//
// Noop Contract Guarantees:
//   - Always returns DecisionAccept (never DecisionReplay)
//   - Always returns nil error
//   - No state is stored or checked
//   - Ignores the key parameter
//   - No side effects
//
// This implementation enables "Quick-only" mode where all requests are accepted
// and processed, with no duplicate detection. This is acceptable for:
//   - Read-only operations
//   - Operations with natural idempotency
//   - Dev/test environments
func (n *NoopService) Check(ctx context.Context, key string) (Decision, error) {
	return DecisionAccept, nil
}