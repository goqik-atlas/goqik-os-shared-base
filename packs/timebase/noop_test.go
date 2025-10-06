// Code generated for Q-OS Layer 2; DO NOT EDIT manually without reviewing ADR-001.
package timebase

import (
	"context"
	"sync"
	"testing"
	"time"
)

// TestNoopServiceContract verifies the Noop contract behavior as defined in
// docs/noop-contracts.yaml and ADR-001.
func TestNoopServiceContract(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	timeInfo, err := svc.GetTime(ctx)

	// Contract: Never returns error
	if err != nil {
		t.Errorf("Noop should never return error, got: %v", err)
	}

	// Contract: Returns non-nil TimeInfo
	if timeInfo == nil {
		t.Fatal("TimeInfo should not be nil")
	}

	// Contract: Trusted is always false
	if timeInfo.Trusted {
		t.Error("Noop should always return Trusted=false")
	}

	// Contract: Source is "system"
	if timeInfo.Source != "system" {
		t.Errorf("Noop should return Source='system', got: %s", timeInfo.Source)
	}

	// Contract: Offset is nil (no NTP)
	if timeInfo.Offset != nil {
		t.Error("Noop should return Offset=nil (no NTP sync)")
	}

	// Contract: Now is set to current time
	if timeInfo.Now.IsZero() {
		t.Error("Noop should return non-zero Now timestamp")
	}

	// Verify Now is UTC
	if timeInfo.Now.Location() != time.UTC {
		t.Error("Noop should return time in UTC")
	}
}

// TestNoopServiceTimeProgresses verifies that subsequent calls return
// progressively later timestamps.
func TestNoopServiceTimeProgresses(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	timeInfo1, _ := svc.GetTime(ctx)
	time.Sleep(10 * time.Millisecond)
	timeInfo2, _ := svc.GetTime(ctx)

	if !timeInfo2.Now.After(timeInfo1.Now) {
		t.Error("Subsequent calls should return later timestamps")
	}
}

// TestNoopServiceTimeReasonable verifies that returned time is close to actual time.
func TestNoopServiceTimeReasonable(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	before := time.Now().UTC()
	timeInfo, _ := svc.GetTime(ctx)
	after := time.Now().UTC()

	// Time should be between before and after (with generous tolerance)
	// Use 10 second tolerance to account for slow systems
	if timeInfo.Now.Before(before.Add(-10*time.Second)) || timeInfo.Now.After(after.Add(10*time.Second)) {
		t.Errorf("Returned time should be close to actual system time. Got: %v, expected between %v and %v", 
			timeInfo.Now, before, after)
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

	// Launch concurrent GetTime() calls
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			timeInfo, err := svc.GetTime(ctx)
			if err != nil {
				errChan <- err
				return
			}
			if timeInfo == nil {
				t.Errorf("Goroutine %d: timeInfo is nil", id)
			}
			if timeInfo.Trusted {
				t.Errorf("Goroutine %d: Trusted should be false", id)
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

// TestNoopServiceNoSideEffects verifies that calling GetTime() has no side effects.
func TestNoopServiceNoSideEffects(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	// Get time
	timeInfo1, _ := svc.GetTime(ctx)

	// Modify returned TimeInfo (should not affect service)
	timeInfo1.Trusted = true
	timeInfo1.Source = "modified"
	offset := int64(100)
	timeInfo1.Offset = &offset

	// Get again - should be unchanged (not affected by modification)
	timeInfo2, _ := svc.GetTime(ctx)

	if timeInfo2.Trusted {
		t.Error("Noop should have no side effects - Trusted should still be false")
	}
	if timeInfo2.Source != "system" {
		t.Error("Noop should have no side effects - Source should still be 'system'")
	}
	if timeInfo2.Offset != nil {
		t.Error("Noop should have no side effects - Offset should still be nil")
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
		timeInfo, err := svc.GetTime(ctx)

		if err != nil {
			t.Errorf("Context %d: GetTime failed: %v", i, err)
		}

		// Should return same structure regardless of context
		if timeInfo.Trusted {
			t.Errorf("Context %d: Trusted should be false", i)
		}
		if timeInfo.Source != "system" {
			t.Errorf("Context %d: Source should be 'system'", i)
		}
	}
}

// TestNoopServiceAlwaysUntrusted verifies that Noop never returns trusted time.
func TestNoopServiceAlwaysUntrusted(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	// Call multiple times - should always be untrusted
	for i := 0; i < 10; i++ {
		timeInfo, _ := svc.GetTime(ctx)

		if timeInfo.Trusted {
			t.Errorf("Call %d: Noop should never return Trusted=true", i)
		}
	}
}

// TestNoopServiceNoOffset verifies that Noop never provides NTP offset.
func TestNoopServiceNoOffset(t *testing.T) {
	svc := NewNoop()
	ctx := context.Background()

	// Call multiple times - should never have offset
	for i := 0; i < 10; i++ {
		timeInfo, _ := svc.GetTime(ctx)

		if timeInfo.Offset != nil {
			t.Errorf("Call %d: Noop should never return Offset (no NTP sync)", i)
		}
	}
}

// BenchmarkNoopServiceGetTime measures the performance of the Noop GetTime() method.
func BenchmarkNoopServiceGetTime(b *testing.B) {
	svc := NewNoop()
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = svc.GetTime(ctx)
	}
}

// BenchmarkNoopServiceGetTimeParallel measures concurrent performance.
func BenchmarkNoopServiceGetTimeParallel(b *testing.B) {
	svc := NewNoop()
	ctx := context.Background()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = svc.GetTime(ctx)
		}
	})
}

// BenchmarkTimeNowUTC provides baseline comparison for time.Now().UTC() performance.
func BenchmarkTimeNowUTC(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = time.Now().UTC()
	}
}