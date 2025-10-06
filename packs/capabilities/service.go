// Code generated for Q-OS Layer 2; DO NOT EDIT manually without reviewing ADR-001.
package capabilities

import (
	"context"
	"goqik-os-shared-base/core/abi"
)

// Service defines the interface for OS capability announcement.
// Implementations return a bitmap indicating which features are enabled.
//
// The capabilities service provides a discovery mechanism for clients to determine
// which OS packs are currently enabled in the deployment. This allows graceful
// degradation when optional capabilities are disabled.
//
// Example usage:
//
//	svc := capabilities.NewNoop()
//	caps, err := svc.Get(ctx)
//	if err != nil {
//	    // Handle error
//	}
//	if caps.Features["idempotency"].Enabled {
//	    // Use idempotency feature
//	}
//
// @stability: stable
type Service interface {
	// Get returns the current OS capabilities for the given context.
	// The context should contain tenant_id and region information extracted
	// from the request headers by middleware.
	//
	// Returns:
	//   - *abi.OsCapabilities: Capability bitmap with enabled features
	//   - error: nil on success, error on failure (rare in production)
	//
	// Thread-safety: Implementations must be safe for concurrent use.
	Get(ctx context.Context) (*abi.OsCapabilities, error)
}