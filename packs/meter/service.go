// Code generated for Q-OS Layer 2; DO NOT EDIT manually without reviewing ADR-001.
package meter

import (
	"context"
	"goqik-os-shared-base/core/abi"
)

// Service defines the interface for usage metering and billing settlement.
// Implementations report actual usage to UsageBilling and settle holds with Wallet.
//
// The meter service completes the budget lifecycle:
// 1. Budget.Hold() freezes estimated funds
// 2. Process operation (actual usage occurs)
// 3. Meter.Submit() reports actual usage and settles/refunds
//
// Submit triggers two actions:
//   - UsageBilling.Record(): Store usage for analytics/reporting
//   - Wallet.Settle() or Wallet.Rollback(): Confirm or release hold
//
// Example usage:
//
//	svc := meter.NewNoop()
//	usage := &abi.UsageActual{
//	    RequestID:    "req-123",
//	    ActualTokens: 850,
//	    ActualCostUS: 0.017,
//	    Model:        "gpt-4",
//	    Provider:     "openai",
//	    HoldID:       &holdID, // from budget.Hold()
//	}
//	status, err := svc.Submit(ctx, usage)
//	if err != nil {
//	    // Settlement failed, entry queued for retry
//	}
//	// status: "committed" or "pending_settle"
//
// @stability: preview (P1 will refine reconciliation semantics)
type Service interface {
	// Submit reports actual usage and triggers settlement.
	//
	// Parameters:
	//   - ctx: Request context (contains trace_id, tenant_id)
	//   - usage: Actual usage data with costs
	//
	// Returns:
	//   - string: Settlement status ("committed", "pending_settle", "failed")
	//   - error: nil on success, error if UsageBilling/Wallet unavailable
	//
	// Implementations should:
	//   - Call UsageBilling.Record() to store usage
	//   - Call Wallet.Settle() if HoldID present
	//   - Call Wallet.Rollback() if operation failed
	//   - Queue for retry if settlement fails (compensating transaction)
	//
	// Failure Modes:
	//   - UsageBilling unavailable: Return "pending_settle", queue for retry
	//   - Wallet unavailable: Return "pending_settle", queue for retry
	//   - Both available: Return "committed"
	//
	// Fail-Closed Behavior:
	//   - Never lose usage data (persist locally if needed)
	//   - Compensating transactions for failed settlements
	//   - Maximum retry window: 24 hours
	Submit(ctx context.Context, usage *abi.UsageActual) (string, error)
}