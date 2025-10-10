// Code generated for Q-OS Layer 3; DO NOT EDIT manually without reviewing ADR-001.
package facade

// Config defines the configuration for SharedBase facade.
// It controls which OS packs are enabled and provides deployment metadata.
//
// Configuration Priority (high to low):
//   1. Environment variables (OS_SHARED_BASE_*)
//   2. Command-line arguments (--enable-idempotency, --redis-addr, etc.)
//   3. Configuration file (config/shared-base.yaml)
//   4. Default values (returned by DefaultConfig())
//
// Design Principles:
//   - Fail-Closed by default: All features disabled unless explicitly enabled
//   - Zero external dependencies: Noop implementations require no configuration
//   - Clear semantics: Each field documents its default and behavior when disabled
//
// Example usage:
//
//	// Start with default (all disabled)
//	cfg := facade.DefaultConfig()
//
//	// Enable needed features
//	cfg.EnableIdempotency = true
//	cfg.EnableAudit = true
//
//	// Set deployment context
//	cfg.Region = "us-east-1"
//	cfg.TenantID = "tenant-123"
//
//	// Initialize SharedBase
//	sb := facade.NewSharedBase(cfg)
//
// @stability: stable
type Config struct {
	// ===== Feature Switches =====
	// Each switch controls whether a pack uses real implementation or Noop.
	// In P0 phase, all packs use Noop regardless of these flags.
	// In P1 phase, true = real implementation, false = Noop.

	// EnableCapabilities controls the capabilities pack.
	// - true: Return enabled features bitmap
	// - false: Return empty feature map (all capabilities disabled)
	// Default: false (fail-closed)
	// Degradation: Fail-Closed - clients see no features available
	EnableCapabilities bool

	// EnableIdempotency controls the idempotency pack.
	// - true: Check Redis for duplicate requests
	// - false: Always return DecisionAccept (Noop, allows all requests)
	// Default: false (fail-open for observability)
	// Degradation: Fail-Open - duplicate requests not detected, but service continues
	EnableIdempotency bool

	// EnableAudit controls the audit pack.
	// - true: Write events to WORM storage via Outbox pattern
	// - false: Silently discard all audit events (Noop)
	// Default: false (fail-open, but MUST be enabled in production)
	// Degradation: Fail-Open - no audit trail, but requests continue
	// ⚠️ Security: Production systems should set this to true for compliance
	EnableAudit bool

	// EnableBudget controls the budget pack.
	// - true: Call Wallet.Hold() to freeze funds before expensive operations
	// - false: Return mock hold ID "mock-hold-id" (Noop)
	// Default: false (fail-closed for cost control)
	// Degradation: Fail-Closed - Deep path should be blocked when budget disabled
	// Note: Quick path can continue with mock holds
	EnableBudget bool

	// EnableMeter controls the meter pack.
	// - true: Submit usage to UsageBilling and settle with Wallet
	// - false: Return "pending_settle" status (Noop, queued for reconciliation)
	// Default: false (fail-closed for billing accuracy)
	// Degradation: Fail-Closed - usage tracked locally, reconciled when enabled
	// ⚠️ Billing: Production systems should enable to avoid revenue loss
	EnableMeter bool

	// EnablePolicy controls the policy pack.
	// - true: Load and enforce region/tenant-specific policies
	// - false: Return strictest policy (BlockSensitive=true, OutputMinimize=true)
	// Default: false (fail-closed for compliance)
	// Degradation: Fail-Closed - most restrictive policy applied
	EnablePolicy bool

	// EnableTimebase controls the timebase pack.
	// - true: Sync with NTP servers for trusted timestamps
	// - false: Use system clock with Trusted=false (Noop)
	// Default: false (fail-open, but time may drift)
	// Degradation: Fail-Open - system time used, audit events marked clock_suspect=true
	// ⚠️ Compliance: Affects audit trail reliability
	EnableTimebase bool

	// ===== Deployment Metadata =====
	// These fields provide context for capability announcement and policy lookups.
	// They can be overridden per-request via HTTP headers.

	// Region specifies the deployment region identifier.
	// Used for:
	//   - Policy lookups (region-specific compliance rules)
	//   - Capability announcements (region-specific feature flags)
	//   - Logging and observability context
	// Examples: "us-east-1", "eu-west-1", "ap-southeast-1"
	// Default: "" (empty string)
	// If empty: Capabilities will report region as "unknown"
	Region string

	// TenantID specifies the default tenant context for this service instance.
	// Individual requests can override this via X-Tenant-ID header.
	// Used for:
	//   - Multi-tenant isolation
	//   - Policy lookups (tenant-specific rules)
	//   - Logging and audit context
	// Default: "" (empty string)
	// If empty: Requests MUST provide X-Tenant-ID header
	TenantID string
}

// DefaultConfig returns a Config with all features disabled.
// This is the recommended starting point for P0 deployments.
//
// Fail-Closed Philosophy:
//   - All features are disabled by default (zero trust)
//   - Services must explicitly opt-in to each capability
//   - Prevents accidental exposure of uninitialized features
//   - Safe for development/testing without external dependencies
//
// P0 Phase Behavior:
//   - All packs use Noop implementations regardless of Enable* flags
//   - This allows facade layer testing without Redis/Kafka/Wallet/etc.
//   - Services can enable flags in preparation for P1 real implementations
//
// Example:
//
//	cfg := facade.DefaultConfig()
//	// cfg.EnableCapabilities == false
//	// cfg.EnableIdempotency == false
//	// cfg.EnableAudit == false
//	// cfg.EnableBudget == false
//	// cfg.EnableMeter == false
//	// cfg.EnablePolicy == false
//	// cfg.EnableTimebase == false
//	// cfg.Region == ""
//	// cfg.TenantID == ""
//
// Next Steps:
//  1. Enable features: cfg.EnableIdempotency = true
//  2. Set region: cfg.Region = "us-east-1"
//  3. Set tenant: cfg.TenantID = "tenant-123"
//  4. Create SharedBase: sb := facade.NewSharedBase(cfg)
//
// @stability: stable
func DefaultConfig() Config {
	return Config{
		// All features disabled (fail-closed)
		EnableCapabilities: false,
		EnableIdempotency:  false,
		EnableAudit:        false,
		EnableBudget:       false,
		EnableMeter:        false,
		EnablePolicy:       false,
		EnableTimebase:     false,

		// No deployment context (must be provided)
		Region:   "",
		TenantID: "",
	}
}