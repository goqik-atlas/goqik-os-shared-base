// Code generated for Q-OS Layer 2; DO NOT EDIT manually without reviewing ADR-001.
package audit

import (
	"context"
	"goqik-os-shared-base/core/abi"
)

// NoopService is a no-operation implementation of Service.
// It silently discards all audit events without writing to storage.
//
// Noop Behavior (契约):
//   - Silently discards all events
//   - Never returns errors
//   - Thread-safe and stateless
//   - No I/O or external calls
//
// Use Cases:
//   - Development/testing environments without WORM storage
//   - Services that don't require audit logging
//   - Graceful degradation when audit storage is unavailable
//
// Trade-offs:
//   - ✅ Zero external dependencies
//   - ✅ Zero latency overhead
//   - ✅ Never blocks request processing
//   - ❌ No audit trail (compliance risk)
//   - ❌ Events are lost permanently
//
// Security Considerations:
//   - Only use in non-production environments
//   - Production should use Outbox buffering instead
//   - Violates SOC2/GDPR audit requirements if used in production
//
// @stability: stable
type NoopService struct{}

// NewNoop creates a new NoopService instance.
// The returned service is safe for concurrent use and requires no cleanup.
//
// Example:
//
//	svc := audit.NewNoop()
//	err := svc.Submit(ctx, event)
//	// err will always be nil, event is discarded
//
// @stability: stable
func NewNoop() Service {
	return &NoopService{}
}

// Submit silently discards the audit event without writing to any storage.
//
// Noop Contract Guarantees:
//   - Always returns nil error
//   - No storage writes performed
//   - No side effects
//   - Event is immediately discarded
//   - No validation performed on event
//
// This implementation is suitable for development/testing but should NOT be used
// in production environments that require compliance audit trails.
//
// The Noop allows services to start without WORM storage configured, enabling
// graceful degradation in non-critical environments.
func (n *NoopService) Submit(ctx context.Context, event *abi.AuditEvent) error {
	// Silently discard the event
	return nil
}