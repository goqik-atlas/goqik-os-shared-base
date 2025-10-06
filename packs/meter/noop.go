// Code generated for Q-OS Layer 2; DO NOT EDIT manually without reviewing ADR-001.
package meter

import (
	"context"
	"goqik-os-shared-base/core/abi"
)

// NoopService is a no-operation implementation of Service.
// It returns "pending_settle" status without calling UsageBilling or Wallet.
//
// Noop Behavior (契约):
//   - Always returns status "pending_settle"
//   - Never returns errors
//   - Thread-safe and stateless
//   - No UsageBilling or Wallet interaction
//
// Use Cases:
//   - Development/testing environments without billing infrastructure
//   - Services that don't require usage tracking
//   - Graceful degradation when billing services unavailable
//
// Trade-offs:
//   - ✅ Zero external dependencies
//   - ✅ Zero latency overhead
//   - ✅ Never blocks request completion
//   - ❌ Usage data is lost (no billing)
//   - ❌ Budget holds are not settled (funds remain frozen)
//
// Security Considerations:
//   - Only use in non-production environments
//   - Production should buffer usage offline for later reconciliation
//   - Violates financial compliance if used in production
//
// @stability: preview (P1 will add reconciliation queue)
type NoopService struct{}

// NewNoop creates a new NoopService instance.
// The returned service is safe for concurrent use and requires no cleanup.
//
// Example:
//
//	svc := meter.NewNoop()
//	status, _ := svc.Submit(ctx, usage)
//	// status will always be "pending_settle"
//
// @stability: preview
func NewNoop() Service {
	return &NoopService{}
}

// Submit returns "pending_settle" status without reporting usage or settling holds.
//
// Noop Contract Guarantees:
//   - Always returns abi.MeteringStatusPendingSettle ("pending_settle")
//   - Always returns nil error
//   - No UsageBilling.Record() call made
//   - No Wallet.Settle() or Wallet.Rollback() calls made
//   - No validation of usage data
//
// This implementation allows the service to complete requests when billing
// infrastructure is unavailable, but usage data and budget holds are lost.
//
// The "pending_settle" status indicates that settlement will happen later
// (offline reconciliation), but in the Noop case, this never actually occurs.
//
// Callers should:
//   - Log usage data locally for manual reconciliation
//   - Monitor for extended "pending_settle" periods
//   - Alert on billing infrastructure outages
func (n *NoopService) Submit(ctx context.Context, usage *abi.UsageActual) (string, error) {
	return abi.MeteringStatusPendingSettle, nil
}