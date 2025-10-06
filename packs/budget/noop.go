// Code generated for Q-OS Layer 2; DO NOT EDIT manually without reviewing ADR-001.
package budget

import (
	"context"
	"goqik-os-shared-base/core/abi"
)

// NoopService is a no-operation implementation of Service.
// It returns a mock hold ID without calling the Wallet service.
//
// Noop Behavior (契约):
//   - Returns fixed mock hold_id: "mock-hold-id"
//   - Never returns errors
//   - Thread-safe and stateless
//   - No actual Wallet interaction
//
// Use Cases:
//   - Development/testing environments without Wallet service
//   - Services that don't require budget enforcement
//   - Graceful degradation when Wallet is unavailable
//
// Trade-offs:
//   - ✅ Zero external dependencies
//   - ✅ Zero latency overhead
//   - ✅ Allows Quick path to continue
//   - ❌ No actual fund holds (billing risk)
//   - ❌ Deep path should be blocked
//
// Security Considerations:
//   - Only use in non-production or trusted environments
//   - Production should fail-closed when Wallet unavailable
//   - No fraud detection or budget enforcement
//
// @stability: stable
type NoopService struct{}

// NewNoop creates a new NoopService instance.
// The returned service is safe for concurrent use and requires no cleanup.
//
// Example:
//
//	svc := budget.NewNoop()
//	holdID, _ := svc.Hold(ctx, req)
//	// holdID will always be "mock-hold-id"
//
// @stability: stable
func NewNoop() Service {
	return &NoopService{}
}

// Hold returns a mock hold ID without interacting with the Wallet service.
//
// Noop Contract Guarantees:
//   - Always returns "mock-hold-id" as hold ID
//   - Always returns nil error
//   - No Wallet API calls made
//   - No fund freezing performed
//   - No validation of request
//
// This implementation allows the service to continue operating when Wallet is
// unavailable, but should block Deep path operations to prevent unbounded costs.
//
// Routing Behavior:
//   - Quick path: Allowed (low cost, acceptable risk)
//   - Deep path: Should be blocked by caller (high cost, requires real hold)
//
// The mock hold_id can be used by the Meter service for accounting purposes,
// but no actual settlement will occur since no real hold exists.
func (n *NoopService) Hold(ctx context.Context, req *abi.BudgetRequest) (string, error) {
	return "mock-hold-id", nil
}