// Code generated for Q-OS Layer 2; DO NOT EDIT manually without reviewing ADR-001.
package policy

import (
	"context"
	"goqik-os-shared-base/core/abi"
)

// Service defines the interface for compliance policy management.
// Implementations fetch and cache regional policy bundles for enforcement.
//
// The policy service provides region-specific compliance rules that govern:
//   - Output minimization (reduce token usage)
//   - Sensitive content blocking (PII, GDPR, etc.)
//   - Route allowlists (which AI routes are permitted)
//   - Data retention policies (audit log TTL)
//
// Example usage:
//
//	svc := policy.NewNoop()
//	bundle, err := svc.Get(ctx, "us-east-1", "tenant-123")
//	if err != nil {
//	    // Policy unavailable, use cached or default
//	}
//	if bundle.Rules.BlockSensitive {
//	    // Filter sensitive content from prompts
//	}
//	if !contains(bundle.Rules.AllowRoutes, "deep") {
//	    // Block deep route
//	}
//
// @stability: stable
type Service interface {
	// Get retrieves the policy bundle for a region and tenant.
	//
	// Parameters:
	//   - ctx: Request context (contains trace_id)
	//   - region: Deployment region (e.g., "us-east-1", "eu-west-1")
	//   - tenantID: Tenant identifier
	//
	// Returns:
	//   - *abi.PolicyBundle: Policy rules to enforce
	//   - error: nil on success, error if policy unavailable
	//
	// Implementations should:
	//   - Cache policies with TTL (default 1 hour)
	//   - Validate policy schema before returning
	//   - Fall back to last-known-good on validation failure
	//   - Use strictest defaults if no policy available
	//
	// Failure Modes:
	//   - Remote fetch failed: Use cached policy
	//   - Cache miss + remote failed: Use default strictest policy
	//   - Validation failed: Use last-known-good version
	//
	// Fail-Closed Behavior:
	//   - On error: Return most conservative policy (block everything)
	//   - Never return permissive defaults on failure
	Get(ctx context.Context, region, tenantID string) (*abi.PolicyBundle, error)
}