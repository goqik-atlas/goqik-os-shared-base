// Code generated for Q-OS Layer 2; DO NOT EDIT manually without reviewing ADR-001.
package audit

import (
	"context"
	"goqik-os-shared-base/core/abi"
	"sync"
	"testing"
	"time"
)

// TestNoopServiceContract verifies the Noop contract behavior as defined in
// docs/noop-contracts.yaml and ADR-001.
func TestNoopServiceContract(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	event := &abi.AuditEvent{
		Who:     "user-123",
		What:    "DELETE /api/resources/xyz",
		When:    time.Now().UTC(),
		Where:   "192.168.1.100",
		TraceID: "trace-abc-123",
	}

	err := svc.Submit(ctx, event)

	// Contract: Never returns error
	if err != nil {
		t.Errorf("Noop should never return error, got: %v", err)
	}
}

// TestNoopServiceSilentDiscard verifies that events are discarded without side effects.
func TestNoopServiceSilentDiscard(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	// Submit multiple events
	for i := 0; i < 100; i++ {
		event := &abi.AuditEvent{
			Who:     "user-" + string(rune(i)),
			What:    "ACTION-" + string(rune(i)),
			When:    time.Now().UTC(),
			Where:   "test-location",
			TraceID: "trace-" + string(rune(i)),
		}

		err := svc.Submit(ctx, event)
		if err != nil {
			t.Fatalf("Submit %d failed: %v", i, err)
		}
	}

	// All events should be silently discarded (no way to verify, but no errors)
}

// TestNoopServiceAcceptsInvalidEvents verifies that Noop doesn't validate events.
func TestNoopServiceAcceptsInvalidEvents(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	invalidEvents := []*abi.AuditEvent{
		// Empty event
		{},
		// Missing required fields
		{Who: "user-123"},
		// Zero time
		{
			Who:  "user-123",
			What: "TEST",
			When: time.Time{},
		},
	}

	for i, event := range invalidEvents {
		err := svc.Submit(ctx, event)

		// Contract: Noop accepts everything without validation
		if err != nil {
			t.Errorf("Test %d: Noop should accept invalid events, got error: %v", i, err)
		}
	}
}

// TestNoopServiceThreadSafe verifies that the Noop implementation is safe
// for concurrent use from multiple goroutines.
func TestNoopServiceThreadSafe(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	const goroutines = 100
	var wg sync.WaitGroup
	errChan := make(chan error, goroutines)

	// Launch concurrent Submit() calls
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			event := &abi.AuditEvent{
				Who:     "user-concurrent",
				What:    "CONCURRENT-TEST",
				When:    time.Now().UTC(),
				Where:   "test",
				TraceID: "trace-concurrent",
			}

			err := svc.Submit(ctx, event)
			if err != nil {
				errChan <- err
			}
		}(i)
	}

	wg.Wait()
	close(errChan)

	// Check for any errors from concurrent calls
	for err := range errChan {
		t.Errorf("Concurrent call failed: %v", err)
	}
}

// TestNoopServiceNoSideEffects verifies that calling Submit() has no side effects.
func TestNoopServiceNoSideEffects(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	// Create event
	event := &abi.AuditEvent{
		Who:     "user-123",
		What:    "TEST",
		When:    time.Now().UTC(),
		Where:   "test",
		TraceID: "trace-test",
	}

	// Submit event
	err := svc.Submit(ctx, event)
	if err != nil {
		t.Fatalf("Submit failed: %v", err)
	}

	// Modify event after submission
	event.Who = "modified-user"
	event.What = "MODIFIED"

	// Submit again - should still succeed (no state stored)
	err = svc.Submit(ctx, event)
	if err != nil {
		t.Error("Noop should have no side effects - subsequent submissions should succeed")
	}
}

// TestNoopServiceHandlesNilEvent verifies behavior with nil event.
func TestNoopServiceHandlesNilEvent(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	// This might panic in real implementations, but Noop should handle it gracefully
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Noop panicked with nil event: %v", r)
		}
	}()

	// Note: Passing nil violates the interface contract, but we test defensive behavior
	err := svc.Submit(ctx, nil)

	// Contract: Even with nil, should not return error (silent discard)
	if err != nil {
		t.Errorf("Noop should handle nil event gracefully, got error: %v", err)
	}
}

// TestNoopServiceContextIndependent verifies that the Noop implementation
// ignores context values.
func TestNoopServiceContextIndependent(t *testing.T) {
	svc := NewNoop()

	event := &abi.AuditEvent{
		Who:     "user-123",
		What:    "TEST",
		When:    time.Now().UTC(),
		Where:   "test",
		TraceID: "trace-test",
	}

	contexts := []context.Context{
		context.Background(),
		context.WithValue(context.Background(), "trace_id", "test-trace"),
		context.WithValue(context.Background(), "tenant_id", "test-tenant"),
	}

	for i, ctx := range contexts {
		err := svc.Submit(ctx, event)
		if err != nil {
			t.Errorf("Context %d: Submit failed: %v", i, err)
		}
	}
}

// BenchmarkNoopServiceSubmit measures the performance of the Noop Submit() method.
func BenchmarkNoopServiceSubmit(b *testing.B) {
	svc := NewNoop()
	ctx := context.Background()

	event := &abi.AuditEvent{
		Who:     "user-benchmark",
		What:    "BENCHMARK-TEST",
		When:    time.Now().UTC(),
		Where:   "benchmark",
		TraceID: "trace-benchmark",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = svc.Submit(ctx, event)
	}
}

// BenchmarkNoopServiceSubmitParallel measures concurrent performance.
func BenchmarkNoopServiceSubmitParallel(b *testing.B) {
	svc := NewNoop()
	ctx := context.Background()

	event := &abi.AuditEvent{
		Who:     "user-benchmark",
		What:    "BENCHMARK-TEST",
		When:    time.Now().UTC(),
		Where:   "benchmark",
		TraceID: "trace-benchmark",
	}

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = svc.Submit(ctx, event)
		}
	})
}