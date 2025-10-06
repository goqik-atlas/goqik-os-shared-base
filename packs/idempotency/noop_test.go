// Code generated for Q-OS Layer 2; DO NOT EDIT manually without reviewing ADR-001.
package idempotency

import (
	"context"
	"sync"
	"testing"
)

// TestNoopServiceContract verifies the Noop contract behavior as defined in
// docs/noop-contracts.yaml and ADR-001.
func TestNoopServiceContract(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	tests := []struct {
		name string
		key  string
	}{
		{"first_call", "key-001"},
		{"second_call_same_key", "key-001"}, // Should still accept (no replay detection)
		{"different_key", "key-002"},
		{"empty_key", ""},
		{"long_key", "very-long-idempotency-key-with-many-characters-12345678901234567890"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decision, err := svc.Check(ctx, tt.key)

			// Contract: Never returns error
			if err != nil {
				t.Errorf("Noop should never return error, got: %v", err)
			}

			// Contract: Always returns DecisionAccept
			if decision != DecisionAccept {
				t.Errorf("Noop should always return DecisionAccept, got: %v", decision)
			}
		})
	}
}

// TestNoopServiceNoDuplicateDetection verifies that the Noop implementation
// does not detect duplicates (always accepts).
func TestNoopServiceNoDuplicateDetection(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()
	key := "duplicate-test-key"

	// Call multiple times with same key
	for i := 0; i < 5; i++ {
		decision, err := svc.Check(ctx, key)

		if err != nil {
			t.Fatalf("Call %d failed: %v", i, err)
		}

		// Contract: Noop never returns DecisionReplay
		if decision != DecisionAccept {
			t.Errorf("Call %d: expected DecisionAccept, got %v", i, decision)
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

	// Launch concurrent Check() calls with same key
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			decision, err := svc.Check(ctx, "concurrent-key")
			if err != nil {
				errChan <- err
				return
			}
			if decision != DecisionAccept {
				t.Errorf("Goroutine %d: expected DecisionAccept, got %v", id, decision)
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

// TestNoopServiceNoSideEffects verifies that calling Check() has no side effects.
func TestNoopServiceNoSideEffects(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	// Call with key
	decision1, _ := svc.Check(ctx, "test-key")

	// Call again with same key
	decision2, _ := svc.Check(ctx, "test-key")

	// Both should be accept (no state stored)
	if decision1 != DecisionAccept || decision2 != DecisionAccept {
		t.Error("Noop should have no side effects - all calls should return Accept")
	}
}

// TestNoopServiceIgnoresKey verifies that the Noop implementation ignores
// the key parameter and returns the same result regardless.
func TestNoopServiceIgnoresKey(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	keys := []string{"", "short", "very-long-key-1234567890", "special-chars-!@#$%"}

	for _, key := range keys {
		decision, err := svc.Check(ctx, key)

		if err != nil {
			t.Errorf("Check(%q) failed: %v", key, err)
		}

		if decision != DecisionAccept {
			t.Errorf("Check(%q) expected DecisionAccept, got %v", key, decision)
		}
	}
}

// TestNoopServiceContextIndependent verifies that the Noop implementation
// ignores context values.
func TestNoopServiceContextIndependent(t *testing.T) {
	svc := NewNoop()

	ctx1 := context.Background()
	ctx2 := context.WithValue(context.Background(), "trace_id", "test-trace")
	ctx3 := context.WithValue(context.Background(), "tenant_id", "test-tenant")

	decision1, _ := svc.Check(ctx1, "test-key")
	decision2, _ := svc.Check(ctx2, "test-key")
	decision3, _ := svc.Check(ctx3, "test-key")

	// All should return same result
	if decision1 != DecisionAccept || decision2 != DecisionAccept || decision3 != DecisionAccept {
		t.Error("Noop should ignore context and return consistent results")
	}
}

// BenchmarkNoopServiceCheck measures the performance of the Noop Check() method.
func BenchmarkNoopServiceCheck(b *testing.B) {
	svc := NewNoop()
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = svc.Check(ctx, "benchmark-key")
	}
}

// BenchmarkNoopServiceCheckParallel measures concurrent performance.
func BenchmarkNoopServiceCheckParallel(b *testing.B) {
	svc := NewNoop()
	ctx := context.Background()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = svc.Check(ctx, "benchmark-key")
		}
	})
}

// BenchmarkNoopServiceCheckDifferentKeys measures performance with varying keys.
func BenchmarkNoopServiceCheckDifferentKeys(b *testing.B) {
	svc := NewNoop()
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := "key-" + string(rune(i%1000))
		_, _ = svc.Check(ctx, key)
	}
}