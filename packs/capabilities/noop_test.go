// Code generated for Q-OS Layer 2; DO NOT EDIT manually without reviewing ADR-001.
package capabilities

import (
	"context"
	"sync"
	"testing"

	"goqik-os-shared-base/core/abi"
)

// TestNoopServiceContract verifies the Noop contract behavior as defined in
// docs/noop-contracts.yaml and ADR-001.
func TestNoopServiceContract(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	caps, err := svc.Get(ctx)

	// Contract: Never returns error
	if err != nil {
		t.Errorf("Noop should never return error, got: %v", err)
	}

	// Contract: Returns non-nil capabilities
	if caps == nil {
		t.Fatal("Capabilities should not be nil")
	}

	// Contract: Returns empty feature map
	if len(caps.Features) != 0 {
		t.Errorf("Noop should return empty features, got: %d features", len(caps.Features))
	}

	// Contract: Returns valid structure with expected defaults
	if caps.ABIVersion == "" {
		t.Error("ABIVersion should not be empty")
	}
	if caps.ABIVersion != "1.0.0" {
		t.Errorf("ABIVersion should be 1.0.0, got: %s", caps.ABIVersion)
	}
	if caps.Region != "unknown" {
		t.Errorf("Region should be 'unknown', got: %s", caps.Region)
	}
	if caps.TenantID != "" {
		t.Errorf("TenantID should be empty string, got: %s", caps.TenantID)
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

	// Launch concurrent Get() calls
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := svc.Get(ctx)
			if err != nil {
				errChan <- err
			}
		}()
	}

	wg.Wait()
	close(errChan)

	// Check for any errors from concurrent calls
	for err := range errChan {
		t.Errorf("Concurrent call failed: %v", err)
	}
}

// TestNoopServiceReturnsConsistentResults verifies that multiple calls to Get()
// return consistent results (idempotent behavior).
func TestNoopServiceReturnsConsistentResults(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	// Multiple calls should return consistent results
	caps1, _ := svc.Get(ctx)
	caps2, _ := svc.Get(ctx)

	if len(caps1.Features) != len(caps2.Features) {
		t.Error("Noop should return consistent results across calls")
	}

	if caps1.ABIVersion != caps2.ABIVersion {
		t.Error("ABIVersion should be consistent across calls")
	}

	if caps1.Region != caps2.Region {
		t.Error("Region should be consistent across calls")
	}
}

// TestNoopServiceNoSideEffects verifies that calling Get() has no side effects
// and does not modify any shared state.
func TestNoopServiceNoSideEffects(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	// Get initial state
	caps1, _ := svc.Get(ctx)
	initialFeaturesLen := len(caps1.Features)

	// Modify returned capabilities (should not affect service)
	caps1.Features["test_feature"] = abi.CapabilityStatus{
		Enabled:   true,
		Stability: abi.StabilityStable,
		Version:   "1.0.0",
	}

	// Get again - should be unchanged
	caps2, _ := svc.Get(ctx)
	if len(caps2.Features) != initialFeaturesLen {
		t.Error("Noop should have no side effects - modifying returned value should not affect subsequent calls")
	}
}

// TestNoopServiceContextIndependent verifies that the Noop implementation
// ignores context values and returns the same result regardless of context.
func TestNoopServiceContextIndependent(t *testing.T) {
	svc := NewNoop()

	// Test with different contexts
	ctx1 := context.Background()
	ctx2 := context.WithValue(context.Background(), "tenant_id", "test-tenant")

	caps1, _ := svc.Get(ctx1)
	caps2, _ := svc.Get(ctx2)

	// Results should be identical regardless of context
	if len(caps1.Features) != len(caps2.Features) {
		t.Error("Noop should ignore context and return consistent results")
	}

	if caps1.TenantID != caps2.TenantID {
		t.Error("Noop should not extract tenant_id from context")
	}
}

// BenchmarkNoopServiceGet measures the performance of the Noop Get() method.
func BenchmarkNoopServiceGet(b *testing.B) {
	svc := NewNoop()
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = svc.Get(ctx)
	}
}

// BenchmarkNoopServiceGetParallel measures concurrent performance.
func BenchmarkNoopServiceGetParallel(b *testing.B) {
	svc := NewNoop()
	ctx := context.Background()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = svc.Get(ctx)
		}
	})
}