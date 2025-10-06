// Code generated for Q-OS Layer 2; DO NOT EDIT manually without reviewing ADR-001.
package meter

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

	holdID := "mock-hold-id"
	usage := &abi.UsageActual{
		RequestID:    "req-123",
		ActualTokens: 850,
		ActualCostUS: 0.017,
		RouteType:    abi.RouteTypeQuick,
		Model:        "gpt-4",
		Provider:     "openai",
		CompletedAt:  time.Now().UTC(),
		HoldID:       &holdID,
	}

	status, err := svc.Submit(ctx, usage)

	// Contract: Never returns error
	if err != nil {
		t.Errorf("Noop should never return error, got: %v", err)
	}

	// Contract: Always returns "pending_settle" status
	if status != abi.MeteringStatusPendingSettle {
		t.Errorf("Noop should return 'pending_settle', got: %s", status)
	}
}

// TestNoopServiceConsistentStatus verifies that all calls return the same status.
func TestNoopServiceConsistentStatus(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	usages := []*abi.UsageActual{
		{
			RequestID:    "req-001",
			ActualTokens: 100,
			ActualCostUS: 0.01,
		},
		{
			RequestID:    "req-002",
			ActualTokens: 10000,
			ActualCostUS: 1.00,
		},
		{
			RequestID:    "req-003",
			ActualTokens: 0,
			ActualCostUS: 0.00,
		},
	}

	for i, usage := range usages {
		status, err := svc.Submit(ctx, usage)

		if err != nil {
			t.Errorf("Usage %d failed: %v", i, err)
		}

		// Contract: Always returns same status regardless of usage
		if status != abi.MeteringStatusPendingSettle {
			t.Errorf("Usage %d: expected 'pending_settle', got %s", i, status)
		}
	}
}

// TestNoopServiceAcceptsInvalidUsage verifies that Noop doesn't validate usage.
func TestNoopServiceAcceptsInvalidUsage(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	invalidUsages := []*abi.UsageActual{
		// Empty usage
		{},
		// Missing required fields
		{RequestID: "req-001"},
		// Negative cost
		{
			RequestID:    "req-002",
			ActualCostUS: -10.0,
		},
	}

	for i, usage := range invalidUsages {
		status, err := svc.Submit(ctx, usage)

		// Contract: Noop accepts everything without validation
		if err != nil {
			t.Errorf("Invalid usage %d: Noop should accept, got error: %v", i, err)
		}

		if status != abi.MeteringStatusPendingSettle {
			t.Errorf("Invalid usage %d: expected 'pending_settle', got %s", i, status)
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
	results := make(chan string, goroutines)
	errors := make(chan error, goroutines)

	// Launch concurrent Submit() calls
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			usage := &abi.UsageActual{
				RequestID:    "req-concurrent",
				ActualTokens: 1000,
				ActualCostUS: 0.02,
			}

			status, err := svc.Submit(ctx, usage)
			if err != nil {
				errors <- err
				return
			}
			results <- status
		}(i)
	}

	wg.Wait()
	close(results)
	close(errors)

	// Check for errors
	for err := range errors {
		t.Errorf("Concurrent call failed: %v", err)
	}

	// Verify all results are consistent
	for status := range results {
		if status != abi.MeteringStatusPendingSettle {
			t.Errorf("Concurrent call returned unexpected status: %s", status)
		}
	}
}

// TestNoopServiceNoSideEffects verifies that calling Submit() has no side effects.
func TestNoopServiceNoSideEffects(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	usage := &abi.UsageActual{
		RequestID:    "req-test",
		ActualTokens: 1000,
		ActualCostUS: 0.02,
	}

	// Call Submit
	status1, _ := svc.Submit(ctx, usage)

	// Modify usage
	usage.ActualCostUS = 999.99

	// Call again - should still work (no state stored)
	status2, _ := svc.Submit(ctx, usage)

	// Both should return same status
	if status1 != status2 || status1 != abi.MeteringStatusPendingSettle {
		t.Error("Noop should have no side effects - all calls should return same status")
	}
}

// TestNoopServiceHandlesNilUsage verifies behavior with nil usage.
func TestNoopServiceHandlesNilUsage(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Noop panicked with nil usage: %v", r)
		}
	}()

	// Note: Passing nil violates the interface contract, but we test defensive behavior
	status, err := svc.Submit(ctx, nil)

	// Contract: Even with nil, should not return error
	if err != nil {
		t.Errorf("Noop should handle nil usage gracefully, got error: %v", err)
	}

	// Should still return pending_settle status
	if status != abi.MeteringStatusPendingSettle {
		t.Errorf("Noop should return pending_settle even with nil usage, got: %s", status)
	}
}

// TestNoopServiceContextIndependent verifies that the Noop implementation
// ignores context values.
func TestNoopServiceContextIndependent(t *testing.T) {
	svc := NewNoop()

	usage := &abi.UsageActual{
		RequestID:    "req-test",
		ActualTokens: 1000,
		ActualCostUS: 0.02,
	}

	contexts := []context.Context{
		context.Background(),
		context.WithValue(context.Background(), "trace_id", "test-trace"),
		context.WithValue(context.Background(), "tenant_id", "test-tenant"),
	}

	for i, ctx := range contexts {
		status, err := svc.Submit(ctx, usage)

		if err != nil {
			t.Errorf("Context %d: Submit failed: %v", i, err)
		}

		if status != abi.MeteringStatusPendingSettle {
			t.Errorf("Context %d: expected 'pending_settle', got %s", i, status)
		}
	}
}

// TestNoopServiceIgnoresHoldID verifies that Noop doesn't process hold IDs.
func TestNoopServiceIgnoresHoldID(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	// Usage with hold ID
	holdID := "real-hold-id"
	usage1 := &abi.UsageActual{
		RequestID:    "req-001",
		ActualTokens: 1000,
		ActualCostUS: 0.02,
		HoldID:       &holdID,
	}

	// Usage without hold ID
	usage2 := &abi.UsageActual{
		RequestID:    "req-002",
		ActualTokens: 1000,
		ActualCostUS: 0.02,
		HoldID:       nil,
	}

	status1, _ := svc.Submit(ctx, usage1)
	status2, _ := svc.Submit(ctx, usage2)

	// Both should return same status (HoldID is ignored)
	if status1 != status2 || status1 != abi.MeteringStatusPendingSettle {
		t.Error("Noop should ignore HoldID and return consistent status")
	}
}

// BenchmarkNoopServiceSubmit measures the performance of the Noop Submit() method.
func BenchmarkNoopServiceSubmit(b *testing.B) {
	svc := NewNoop()
	ctx := context.Background()

	usage := &abi.UsageActual{
		RequestID:    "req-benchmark",
		ActualTokens: 1000,
		ActualCostUS: 0.02,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = svc.Submit(ctx, usage)
	}
}

// BenchmarkNoopServiceSubmitParallel measures concurrent performance.
func BenchmarkNoopServiceSubmitParallel(b *testing.B) {
	svc := NewNoop()
	ctx := context.Background()

	usage := &abi.UsageActual{
		RequestID:    "req-benchmark",
		ActualTokens: 1000,
		ActualCostUS: 0.02,
	}

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = svc.Submit(ctx, usage)
		}
	})
}