// Code generated for Q-OS Layer 2; DO NOT EDIT manually without reviewing ADR-001.
package policy

import (
	"context"
	"goqik-os-shared-base/core/abi"
	"sync"
	"testing"
)

// TestNoopServiceContract verifies the Noop contract behavior as defined in
// docs/noop-contracts.yaml and ADR-001.
func TestNoopServiceContract(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	bundle, err := svc.Get(ctx, "us-east-1", "tenant-123")

	// Contract: Never returns error
	if err != nil {
		t.Errorf("Noop should never return error, got: %v", err)
	}

	// Contract: Returns non-nil bundle
	if bundle == nil {
		t.Fatal("PolicyBundle should not be nil")
	}

	// Contract: Returns strictest/most conservative policy
	if !bundle.Rules.OutputMinimize {
		t.Error("Noop should enable OutputMinimize (conservative)")
	}
	if !bundle.Rules.BlockSensitive {
		t.Error("Noop should enable BlockSensitive (conservative)")
	}
	if len(bundle.Rules.AllowRoutes) != 1 || bundle.Rules.AllowRoutes[0] != abi.RouteTypeQuick {
		t.Error("Noop should only allow 'quick' route (conservative)")
	}
	if bundle.Rules.RetentionDays != 90 {
		t.Errorf("Noop should set RetentionDays to 90, got: %d", bundle.Rules.RetentionDays)
	}
}

// TestNoopServiceFailClosed verifies that Noop returns safe/conservative defaults.
func TestNoopServiceFailClosed(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	bundle, _ := svc.Get(ctx, "any-region", "any-tenant")

	// Verify Fail-Closed behavior: all restrictions enabled
	if !bundle.Rules.OutputMinimize {
		t.Error("Fail-Closed: OutputMinimize should be true")
	}
	if !bundle.Rules.BlockSensitive {
		t.Error("Fail-Closed: BlockSensitive should be true")
	}

	// Verify minimal permissions: only quick route allowed
	allowsQuick := false
	allowsDeep := false
	for _, route := range bundle.Rules.AllowRoutes {
		if route == abi.RouteTypeQuick {
			allowsQuick = true
		}
		if route == abi.RouteTypeDeep {
			allowsDeep = true
		}
	}

	if !allowsQuick {
		t.Error("Fail-Closed: Should allow 'quick' route")
	}
	if allowsDeep {
		t.Error("Fail-Closed: Should NOT allow 'deep' route")
	}
}

// TestNoopServiceRegionIndependent verifies that Noop returns same policy
// regardless of region or tenant.
func TestNoopServiceRegionIndependent(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	regions := []string{"us-east-1", "eu-west-1", "ap-southeast-1", ""}
	tenants := []string{"tenant-123", "tenant-456", ""}

	var previousBundle *abi.PolicyBundle

	for _, region := range regions {
		for _, tenant := range tenants {
			bundle, err := svc.Get(ctx, region, tenant)

			if err != nil {
				t.Errorf("Get(%s, %s) failed: %v", region, tenant, err)
			}

			// Compare policy rules (should be identical)
			if previousBundle != nil {
				if bundle.Rules.OutputMinimize != previousBundle.Rules.OutputMinimize {
					t.Error("Noop should return consistent OutputMinimize across all regions/tenants")
				}
				if bundle.Rules.BlockSensitive != previousBundle.Rules.BlockSensitive {
					t.Error("Noop should return consistent BlockSensitive across all regions/tenants")
				}
				if len(bundle.Rules.AllowRoutes) != len(previousBundle.Rules.AllowRoutes) {
					t.Error("Noop should return consistent AllowRoutes across all regions/tenants")
				}
			}

			previousBundle = bundle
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

	// Launch concurrent Get() calls
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			bundle, err := svc.Get(ctx, "us-east-1", "tenant-concurrent")
			if err != nil {
				errChan <- err
				return
			}
			if bundle == nil {
				t.Errorf("Goroutine %d: bundle is nil", id)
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

// TestNoopServiceNoSideEffects verifies that calling Get() has no side effects.
func TestNoopServiceNoSideEffects(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	// Get bundle
	bundle1, _ := svc.Get(ctx, "us-east-1", "tenant-123")

	// Modify returned bundle (should not affect service)
	bundle1.Rules.OutputMinimize = false
	bundle1.Rules.BlockSensitive = false
	bundle1.Rules.AllowRoutes = []string{"quick", "deep"}

	// Get again - should be unchanged
	bundle2, _ := svc.Get(ctx, "us-east-1", "tenant-123")

	if !bundle2.Rules.OutputMinimize {
		t.Error("Noop should have no side effects - modifying returned value should not affect subsequent calls")
	}
	if !bundle2.Rules.BlockSensitive {
		t.Error("Noop should have no side effects - BlockSensitive should still be true")
	}
}

// TestNoopServiceContextIndependent verifies that the Noop implementation
// ignores context values.
func TestNoopServiceContextIndependent(t *testing.T) {
	svc := NewNoop()

	contexts := []context.Context{
		context.Background(),
		context.WithValue(context.Background(), "trace_id", "test-trace"),
		context.WithValue(context.Background(), "tenant_id", "test-tenant"),
	}

	for i, ctx := range contexts {
		bundle, err := svc.Get(ctx, "us-east-1", "tenant-123")

		if err != nil {
			t.Errorf("Context %d: Get failed: %v", i, err)
		}

		// Should return same conservative policy regardless of context
		if !bundle.Rules.OutputMinimize || !bundle.Rules.BlockSensitive {
			t.Errorf("Context %d: should return conservative policy", i)
		}
	}
}

// TestNoopServicePolicyVersion verifies that Noop returns a valid version string.
func TestNoopServicePolicyVersion(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	bundle, _ := svc.Get(ctx, "us-east-1", "tenant-123")

	if bundle.PolicyVersion == "" {
		t.Error("PolicyVersion should not be empty")
	}

	// Noop should mark its version distinctly
	if bundle.PolicyVersion != "1.0.0-noop" {
		t.Errorf("Expected version '1.0.0-noop', got: %s", bundle.PolicyVersion)
	}
}

// TestNoopServiceLoadedAtTimestamp verifies that LoadedAt is set.
func TestNoopServiceLoadedAtTimestamp(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	bundle, _ := svc.Get(ctx, "us-east-1", "tenant-123")

	if bundle.LoadedAt.IsZero() {
		t.Error("LoadedAt should be set to current time")
	}
}

// TestNoopServiceNoKeysetStatus verifies that Noop doesn't set KeysetStatus.
func TestNoopServiceNoKeysetStatus(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	bundle, _ := svc.Get(ctx, "us-east-1", "tenant-123")

	// Noop should not provide keyset status (no crypto validation)
	if bundle.KeysetStatus != nil {
		t.Error("Noop should not set KeysetStatus")
	}
}

// BenchmarkNoopServiceGet measures the performance of the Noop Get() method.
func BenchmarkNoopServiceGet(b *testing.B) {
	svc := NewNoop()
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = svc.Get(ctx, "us-east-1", "tenant-benchmark")
	}
}

// BenchmarkNoopServiceGetParallel measures concurrent performance.
func BenchmarkNoopServiceGetParallel(b *testing.B) {
	svc := NewNoop()
	ctx := context.Background()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = svc.Get(ctx, "us-east-1", "tenant-benchmark")
		}
	})
}