// Code generated for Q-OS Layer 2; DO NOT EDIT manually without reviewing ADR-001.
package audit

import (
	"context"
	"goqik-os-shared-base/core/abi"
)

// Service defines the interface for audit event submission.
// Implementations write events to WORM (Write Once Read Many) storage for compliance.
//
// The audit service provides tamper-proof logging for compliance and forensic purposes.
// All events follow the 5W1H model (Who, What, When, Where, Why, + trace context).
// Events must be retained for at least 7 years in immutable storage.
//
// Example usage:
//
//	svc := audit.NewNoop()
//	event := &abi.AuditEvent{
//	    Who:     "user-123",
//	    What:    "DELETE /api/resources/xyz",
//	    When:    time.Now().UTC(),
//	    Where:   "192.168.1.100",
//	    TraceID: "trace-abc",
//	}
//	err := svc.Submit(ctx, event)
//	if err != nil {
//	    // Handle error (Fail-Closed for Deep path)
//	}
//
// @stability: stable
type Service interface {
	// Submit writes an audit event to storage.
	//
	// Parameters:
	//   - ctx: Request context (contains trace_id, tenant_id)
	//   - event: Audit event following 5W1H model
	//
	// Returns:
	//   - error: nil on success, error on storage failures
	//
	// Implementations should:
	//   - Write to WORM storage (≥7 year retention)
	//   - Use Outbox pattern for offline buffering (≤12h)
	//   - Never block for more than 100ms (async write)
	//   - Include payload_hash for tamper detection
	//
	// Failure Modes:
	//   - WORM unavailable: Buffer in Outbox, replay when available
	//   - Outbox full: Return error (Fail-Closed)
	//   - Clock suspect: Mark event with clock_suspect=true
	Submit(ctx context.Context, event *abi.AuditEvent) error
}