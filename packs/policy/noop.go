// Code generated for Q-OS Layer 2; DO NOT EDIT manually without reviewing ADR-001.
package policy

import (
	"context"
	"goqik-os-shared-base/core/abi"
	"time"
)

// NoopService is a no-operation implementation of Service.
// It returns the strictest default policy without fetching from remote storage.
//
// Noop Behavior (契约):
//   - Returns most conservative policy (Fail-Closed)
//   - Never returns errors
//   - Thread-safe and stateless
//   - No remote policy fetches
//
// Default Policy Rules:
//   - OutputMinimize: true (reduce token usage)
//   - BlockSensitive: true (block PII/sensitive content)
//   - AllowRoutes: ["quick"] (only quick path allowed)
//   - RetentionDays: 90 (audit log retention)
//
// Use Cases:
//   - Development/testing environments
//   - Fail-safe when policy service unavailable
//   - Bootstrap before configuration loaded
//
// Trade-offs:
//   - ✅ Zero external dependencies
//   - ✅ Zero latency overhead
//   - ✅ Fail-Closed (safe defaults)
//   - ❌ May be overly restrictive
//   - ❌ No region-specific customization
//
// @stability: stable
type NoopService struct{}

// NewNoop creates a new NoopService instance.
// The returned service is safe for concurrent use and requires no cleanup.
//
// Example:
//
//	svc := policy.NewNoop()
//	bundle, _ := svc.Get(ctx, "us-east-1", "tenant-123")
//	// bundle.Rules will contain strictest defaults
//
// @stability: stable
func NewNoop() Service {
	return &NoopService{}
}

// Get returns the strictest default policy bundle without remote fetches.
//
// Noop Contract Guarantees:
//   - Always returns non-nil *abi.PolicyBundle
//   - Always returns nil error
//   - Returns strictest/most conservative rules
//   - Policy is static (same for all regions/tenants)
//   - LoadedAt is set to current time
//
// The returned policy enforces maximum restrictions:
//   - Output minimization enabled
//   - Sensitive content blocking enabled
//   - Only "quick" route allowed (deep route blocked)
//   - 90-day retention policy
//
// This Fail-Closed behavior ensures that if policy configuration is unavailable,
// the service operates in the safest possible mode, blocking potentially risky
// operations.
func (n *NoopService) Get(ctx context.Context, region, tenantID string) (*abi.PolicyBundle, error) {
	return &abi.PolicyBundle{
		PolicyVersion: "1.0.0-noop",
		Region:        region,
		TenantID:      &tenantID,
		Rules:         abi.DefaultPolicyRules,
		LoadedAt:      time.Now().UTC(),
		KeysetStatus:  nil, // No keyset validation in Noop
	}, nil
}