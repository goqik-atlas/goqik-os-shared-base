// Code generated for Q-OS Layer 2; DO NOT EDIT manually without reviewing ADR-001.
package budget

import (
	"context"
	"goqik-os-shared-base/core/abi"
)

// Service defines the interface for budget management and fund holds.
// Implementations interact with the Wallet service to freeze funds before expensive operations.
//
// The budget service implements a pre-authorization pattern:
// 1. Hold: Freeze estimated amount before processing (Wallet.Hold)
// 2. Process: Execute the expensive operation
// 3. Settle/Rollback: Confirm actual usage or release hold (via Meter service)
//
// Example usage:
//
//	svc := budget.NewNoop()
//	req := &abi.BudgetRequest{
//	    RequestID: "req-123",
//	    Estimate: abi.UsageEstimate{
//	        EstimatedTokens: 1000,
//	        EstimatedCostUS: 0.02,
//	    },
//	}
//	holdID, err := svc.Hold(ctx, req)
//	if err != nil {
//	    // Insufficient funds or Wallet unavailable
//	    // Block Deep path, allow Quick path only
//	}
//	// Continue with processing...
//	// Later: meter.Submit() will settle using holdID
//
// @stability: stable
type Service interface {
	// Hold freezes budget for an estimated operation cost.
	//
	// Parameters:
	//   - ctx: Request context (contains trace_id, tenant_id)
	//   - req: Budget request with cost estimate
	//
	// Returns:
	//   - string: Hold ID for later settlement (via Meter service)
	//   - error: nil on success, error if insufficient funds or Wallet unavailable
	//
	// Implementations should:
	//   - Call Wallet.Hold() to freeze funds
	//   - Set TTL (default 1 hour, expired holds auto-release)
	//   - Return hold_id for correlation with meter settlement
	//
	// Failure Modes:
	//   - Insufficient funds: Return error (ErrorCodeWalletInsufficient)
	//   - Wallet unavailable: Return error (ErrorCodeBillingHoldFailed)
	//   - Timeout: Return error after 5s
	//
	// Fail-Closed Behavior:
	//   - On error: Block Deep path, allow Quick path only
	Hold(ctx context.Context, req *abi.BudgetRequest) (string, error)
}