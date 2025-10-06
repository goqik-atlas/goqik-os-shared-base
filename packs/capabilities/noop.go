// Code generated for Q-OS Layer 2; DO NOT EDIT manually without reviewing ADR-001.
package capabilities

import (
	"context"
	"goqik-os-shared-base/core/abi"
)

// NoopService is a no-operation implementation of Service.
// It returns an empty capability bitmap, indicating no features are enabled.
//
// Noop Behavior (契约):
//   - Returns empty feature map (all capabilities disabled)
//   - Never returns errors
//   - Thread-safe and stateless
//   - Indicates region as "unknown" and tenant_id as empty string
//
// Use Cases:
//   - Development/testing environments without external dependencies
//   - Graceful degradation when all packs are disabled
//   - Initial bootstrap before configuration is loaded
//
// @stability: stable
type NoopService struct{}

// NewNoop creates a new NoopService instance.
// The returned service is safe for concurrent use and requires no cleanup.
//
// Example:
//
//	svc := capabilities.NewNoop()
//	caps, _ := svc.Get(context.Background())
//	// caps.Features will be empty
//
// @stability: stable
func NewNoop() Service {
	return &NoopService{}
}

// Get returns an empty OS capabilities structure.
// All features are marked as disabled by returning an empty feature map.
//
// Noop Contract Guarantees:
//   - Always returns non-nil *abi.OsCapabilities
//   - Always returns nil error
//   - Features map is always empty (len == 0)
//   - ABIVersion is always set to "1.0.0"
//   - Region is always "unknown"
//   - TenantID is always empty string
//
// This implementation is stateless and has no side effects.
func (n *NoopService) Get(ctx context.Context) (*abi.OsCapabilities, error) {
	return &abi.OsCapabilities{
		ABIVersion: "1.0.0",
		Region:     "unknown",
		TenantID:   "",
		Features:   make(map[string]abi.CapabilityStatus),
	}, nil
}