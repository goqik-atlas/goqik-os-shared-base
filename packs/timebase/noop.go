// Code generated for Q-OS Layer 2; DO NOT EDIT manually without reviewing ADR-001.
package timebase

import (
	"context"
	"time"
)

// NoopService is a no-operation implementation of Service.
// It returns system time with Trusted=false, indicating no NTP synchronization.
//
// Noop Behavior (契约):
//   - Returns system time (time.Now().UTC())
//   - Always sets Trusted=false
//   - Never returns errors
//   - Thread-safe and stateless
//   - No NTP synchronization
//
// Use Cases:
//   - Development/testing environments without NTP
//   - Services that don't require strict time accuracy
//   - Graceful degradation when NTP unavailable
//
// Trade-offs:
//   - ✅ Zero external dependencies
//   - ✅ Zero latency overhead
//   - ✅ Never blocks operations
//   - ❌ Time may drift (system clock inaccuracy)
//   - ❌ Audit events marked with clock_suspect=true
//
// Compliance Considerations:
//   - Audit events will be marked as clock_suspect
//   - May not meet strict forensic requirements
//   - Acceptable for development, not for production audit trails
//
// @stability: stable
type NoopService struct{}

// NewNoop creates a new NoopService instance.
// The returned service is safe for concurrent use and requires no cleanup.
//
// Example:
//
//	svc := timebase.NewNoop()
//	timeInfo, _ := svc.GetTime(ctx)
//	// timeInfo.Trusted will always be false
//	// timeInfo.Now will be current system time
//
// @stability: stable
func NewNoop() Service {
	return &NoopService{}
}

// GetTime returns system time marked as untrusted.
//
// Noop Contract Guarantees:
//   - Always returns non-nil *TimeInfo
//   - Always returns nil error
//   - Now is set to current system time (UTC)
//   - Trusted is always false
//   - Source is always "system"
//   - Offset is always nil (no NTP sync)
//
// This implementation allows services to continue operating when NTP is unavailable,
// but callers should mark time-sensitive operations (like audit events) as
// clock_suspect=true.
//
// The untrusted time is acceptable for:
//   - Request timestamps (informational)
//   - TTL calculations (approximate)
//   - Performance metrics (relative timing)
//
// The untrusted time is NOT acceptable for:
//   - Legal/compliance audit trails (without clock_suspect marking)
//   - Financial transactions requiring precise timing
//   - Distributed consensus protocols
func (n *NoopService) GetTime(ctx context.Context) (*TimeInfo, error) {
	return &TimeInfo{
		Now:     time.Now().UTC(),
		Trusted: false,
		Source:  "system",
		Offset:  nil,
	}, nil
}