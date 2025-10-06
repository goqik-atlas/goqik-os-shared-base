// Code generated for Q-OS Layer 2; DO NOT EDIT manually without reviewing ADR-001.
package budget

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

	req := &abi.BudgetRequest{
		RequestID: "req-123",
		Estimate: abi.UsageEstimate{
			RequestID:       "req-123",
			EstimatedTokens: 1000,
			EstimatedCostUS: 0.02,
			RouteType:       abi.RouteTypeDeep,
			CreatedAt:       time.Now().UTC(),
		},
	}

	holdID, err := svc.Hold(ctx, req)

	// Contract: Never returns error
	if err != nil {
		t.Errorf("Noop should never return error, got: %v", err)
	}

	// Contract: Returns fixed mock hold ID
	if holdID != "mock-hold-id" {
		t.Errorf("Noop should return 'mock-hold-id', got: %s", holdID)
	}
}

// TestNoopServiceConsistentHoldID verifies that all calls return the same hold ID.
func TestNoopServiceConsistentHoldID(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	requests := []*abi.BudgetRequest{
		{
			RequestID: "req-001",
			Estimate: abi.UsageEstimate{
				EstimatedTokens: 100,
				EstimatedCostUS: 0.01,
			},
		},
		{
			RequestID: "req-002",
			Estimate: abi.UsageEstimate{
				EstimatedTokens: 10000,
				EstimatedCostUS: 1.00,
			},
		},
		{
			RequestID: "req-003",
			Estimate: abi.UsageEstimate{
				EstimatedTokens: 0,
				EstimatedCostUS: 0.00,
			},
		},
	}

	for i, req := range requests {
		holdID, err := svc.Hold(ctx, req)

		if err != nil {
			t.Errorf("Request %d failed: %v", i, err)
		}

		// Contract: Always returns same mock ID regardless of request
		if holdID != "mock-hold-id" {
			t.Errorf("Request %d: expected 'mock-hold-id', got %s", i, holdID)
		}
	}
}

// TestNoopServiceAcceptsInvalidRequests verifies that Noop doesn't validate requests.
func TestNoopServiceAcceptsInvalidRequests(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	invalidRequests := []*abi.BudgetRequest{
		// Empty request
		{},
		// Missing estimate
		{RequestID: "req-001"},
		// Negative cost
		{
			RequestID: "req-002",
			Estimate: abi.UsageEstimate{
				EstimatedCostUS: -10.0,
			},
		},
	}

	for i, req := range invalidRequests {
		holdID, err := svc.Hold(ctx, req)

		// Contract: Noop accepts everything without validation
		if err != nil {
			t.Errorf("Invalid request %d: Noop should accept, got error: %v", i, err)
		}

		if holdID != "mock-hold-id" {
			t.Errorf("Invalid request %d: expected 'mock-hold-id', got %s", i, holdID)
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

	// Launch concurrent Hold() calls
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			req := &abi.BudgetRequest{
				RequestID: "req-concurrent",
				Estimate: abi.UsageEstimate{
					EstimatedTokens: 1000,
					EstimatedCostUS: 0.02,
				},
			}

			holdID, err := svc.Hold(ctx, req)
			if err != nil {
				errors <- err
				return
			}
			results <- holdID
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
	for holdID := range results {
		if holdID != "mock-hold-id" {
			t.Errorf("Concurrent call returned unexpected hold ID: %s", holdID)
		}
	}
}

// TestNoopServiceNoSideEffects verifies that calling Hold() has no side effects.
func TestNoopServiceNoSideEffects(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	req := &abi.BudgetRequest{
		RequestID: "req-test",
		Estimate: abi.UsageEstimate{
			EstimatedTokens: 1000,
			EstimatedCostUS: 0.02,
		},
	}

	// Call Hold
	holdID1, _ := svc.Hold(ctx, req)

	// Modify request
	req.Estimate.EstimatedCostUS = 999.99

	// Call again - should still work (no state stored)
	holdID2, _ := svc.Hold(ctx, req)

	// Both should return same mock ID
	if holdID1 != holdID2 || holdID1 != "mock-hold-id" {
		t.Error("Noop should have no side effects - all calls should return same mock ID")
	}
}

// TestNoopServiceHandlesNilRequest verifies behavior with nil request.
func TestNoopServiceHandlesNilRequest(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Noop panicked with nil request: %v", r)
		}
	}()

	// Note: Passing nil violates the interface contract, but we test defensive behavior
	holdID, err := svc.Hold(ctx, nil)

	// Contract: Even with nil, should not return error
	if err != nil {
		t.Errorf("Noop should handle nil request gracefully, got error: %v", err)
	}

	// Should still return mock hold ID
	if holdID != "mock-hold-id" {
		t.Errorf("Noop should return mock hold ID even with nil request, got: %s", holdID)
	}
}

// TestNoopServiceContextIndependent verifies that the Noop implementation
// ignores context values.
func TestNoopServiceContextIndependent(t *testing.T) {
	svc := NewNoop()

	req := &abi.BudgetRequest{
		RequestID: "req-test",
		Estimate: abi.UsageEstimate{
			EstimatedTokens: 1000,
			EstimatedCostUS: 0.02,
		},
	}

	contexts := []context.Context{
		context.Background(),
		context.WithValue(context.Background(), "trace_id", "test-trace"),
		context.WithValue(context.Background(), "tenant_id", "test-tenant"),
	}

	for i, ctx := range contexts {
		holdID, err := svc.Hold(ctx, req)

		if err != nil {
			t.Errorf("Context %d: Hold failed: %v", i, err)
		}

		if holdID != "mock-hold-id" {
			t.Errorf("Context %d: expected 'mock-hold-id', got %s", i, holdID)
		}
	}
}

// BenchmarkNoopServiceHold measures the performance of the Noop Hold() method.
func BenchmarkNoopServiceHold(b *testing.B) {
	svc := NewNoop()
	ctx := context.Background()

	req := &abi.BudgetRequest{
		RequestID: "req-benchmark",
		Estimate: abi.UsageEstimate{
			EstimatedTokens: 1000,
			EstimatedCostUS: 0.02,
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = svc.Hold(ctx, req)
	}
}

// BenchmarkNoopServiceHoldParallel measures concurrent performance.
func BenchmarkNoopServiceHoldParallel(b *testing.B) {
	svc := NewNoop()
	ctx := context.Background()

	req := &abi.BudgetRequest{
		RequestID: "req-benchmark",
		Estimate: abi.UsageEstimate{
			EstimatedTokens: 1000,
			EstimatedCostUS: 0.02,
		},
	}

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = svc.Hold(ctx, req)
		}
	})
}