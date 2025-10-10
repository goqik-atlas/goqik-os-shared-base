// Code generated for Q-OS Layer 3; DO NOT EDIT manually without reviewing ADR-001.
package facade

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"goqik-os-shared-base/core/abi"
	"goqik-os-shared-base/packs/idempotency"
)

// ============================================================================
// Constructor Tests
// ============================================================================

// TestNewSharedBase verifies that NewSharedBase creates a valid instance.
func TestNewSharedBase(t *testing.T) {
	cfg := DefaultConfig()
	sb := NewSharedBase(cfg)

	if sb == nil {
		t.Fatal("NewSharedBase returned nil")
	}

	// Verify all services are initialized (non-nil)
	if sb.capabilities == nil {
		t.Error("capabilities service not initialized")
	}
	if sb.idempotency == nil {
		t.Error("idempotency service not initialized")
	}
	if sb.audit == nil {
		t.Error("audit service not initialized")
	}
	if sb.budget == nil {
		t.Error("budget service not initialized")
	}
	if sb.meter == nil {
		t.Error("meter service not initialized")
	}
	if sb.policy == nil {
		t.Error("policy service not initialized")
	}
	if sb.timebase == nil {
		t.Error("timebase service not initialized")
	}
}

// TestDefaultConfig verifies that DefaultConfig returns all features disabled.
func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	// All features should be disabled by default (fail-closed)
	if cfg.EnableCapabilities {
		t.Error("EnableCapabilities should be false by default")
	}
	if cfg.EnableIdempotency {
		t.Error("EnableIdempotency should be false by default")
	}
	if cfg.EnableAudit {
		t.Error("EnableAudit should be false by default")
	}
	if cfg.EnableBudget {
		t.Error("EnableBudget should be false by default")
	}
	if cfg.EnableMeter {
		t.Error("EnableMeter should be false by default")
	}
	if cfg.EnablePolicy {
		t.Error("EnablePolicy should be false by default")
	}
	if cfg.EnableTimebase {
		t.Error("EnableTimebase should be false by default")
	}

	// Metadata should be empty
	if cfg.Region != "" {
		t.Errorf("Region should be empty by default, got: %s", cfg.Region)
	}
	if cfg.TenantID != "" {
		t.Errorf("TenantID should be empty by default, got: %s", cfg.TenantID)
	}
}

// ============================================================================
// All Noop Integration Test (P0 Contract)
// ============================================================================

// TestSharedBaseAllDisabled tests the P0 contract: all packs use Noop implementation.
// This is the most critical test verifying that SharedBase works with all features disabled.
func TestSharedBaseAllDisabled(t *testing.T) {
	cfg := DefaultConfig()
	sb := NewSharedBase(cfg)
	ctx := context.Background()

	// ===== 1. Capabilities: Returns empty feature map =====
	t.Run("Capabilities_EmptyFeatureMap", func(t *testing.T) {
		caps, err := sb.GetCapabilities(ctx)
		if err != nil {
			t.Fatalf("GetCapabilities failed: %v", err)
		}
		if caps == nil {
			t.Fatal("GetCapabilities returned nil")
		}
		if len(caps.Features) != 0 {
			t.Errorf("Noop should return empty feature map, got %d features", len(caps.Features))
		}
		if caps.ABIVersion != "1.0.0" {
			t.Errorf("Expected ABIVersion=1.0.0, got: %s", caps.ABIVersion)
		}
	})

	// ===== 2. Idempotency: Always returns accept =====
	t.Run("Idempotency_AlwaysAccept", func(t *testing.T) {
		decision1, err := sb.CheckIdempotency(ctx, "test-key-001")
		if err != nil {
			t.Fatalf("CheckIdempotency failed: %v", err)
		}
		if decision1 != idempotency.DecisionAccept {
			t.Errorf("Expected DecisionAccept, got: %v", decision1)
		}

		// Second call should also accept (Noop doesn't track state)
		decision2, err := sb.CheckIdempotency(ctx, "test-key-001")
		if err != nil {
			t.Fatalf("CheckIdempotency second call failed: %v", err)
		}
		if decision2 != idempotency.DecisionAccept {
			t.Errorf("Noop should always accept, got: %v", decision2)
		}
	})

	// ===== 3. Audit: Silently discards events =====
	t.Run("Audit_SilentDiscard", func(t *testing.T) {
		event := &abi.AuditEvent{
			Who:     "user-test",
			What:    "TEST_ACTION",
			When:    time.Now().UTC(),
			Where:   "test-location",
			TraceID: "trace-test-001",
		}

		err := sb.SubmitAudit(ctx, event)
		if err != nil {
			t.Errorf("Noop audit should never return error, got: %v", err)
		}

		// Multiple submissions should all succeed
		for i := 0; i < 10; i++ {
			err := sb.SubmitAudit(ctx, event)
			if err != nil {
				t.Errorf("Audit submission %d failed: %v", i, err)
			}
		}
	})

	// ===== 4. Budget: Returns mock hold ID =====
	t.Run("Budget_MockHoldID", func(t *testing.T) {
		req := &abi.BudgetRequest{
			RequestID: "req-test-001",
			Estimate: abi.UsageEstimate{
				RequestID:       "req-test-001",
				EstimatedTokens: 1000,
				EstimatedCostUS: 0.02,
				RouteType:       abi.RouteTypeDeep,
				CreatedAt:       time.Now().UTC(),
			},
		}

		holdID, err := sb.HoldBudget(ctx, req)
		if err != nil {
			t.Fatalf("HoldBudget failed: %v", err)
		}
		if holdID != "mock-hold-id" {
			t.Errorf("Expected 'mock-hold-id', got: %s", holdID)
		}
	})

	// ===== 5. Meter: Returns pending_settle =====
	t.Run("Meter_PendingSettle", func(t *testing.T) {
		holdID := "mock-hold-id"
		usage := &abi.UsageActual{
			RequestID:    "req-test-001",
			ActualTokens: 850,
			ActualCostUS: 0.017,
			RouteType:    abi.RouteTypeQuick,
			Model:        "test-model",
			Provider:     "test-provider",
			CompletedAt:  time.Now().UTC(),
			HoldID:       &holdID,
		}

		status, err := sb.SubmitMeter(ctx, usage)
		if err != nil {
			t.Fatalf("SubmitMeter failed: %v", err)
		}
		if status != abi.MeteringStatusPendingSettle {
			t.Errorf("Expected %s, got: %s", abi.MeteringStatusPendingSettle, status)
		}
	})

	// ===== 6. Policy: Returns strictest policy =====
	t.Run("Policy_StrictestPolicy", func(t *testing.T) {
		policy, err := sb.GetPolicy(ctx, "us-east-1", "tenant-test")
		if err != nil {
			t.Fatalf("GetPolicy failed: %v", err)
		}
		if policy == nil {
			t.Fatal("GetPolicy returned nil")
		}

		// Noop returns conservative/strict policy
		if !policy.Rules.OutputMinimize {
			t.Error("Noop policy should have OutputMinimize=true")
		}
		if !policy.Rules.BlockSensitive {
			t.Error("Noop policy should have BlockSensitive=true")
		}
		if policy.PolicyVersion != "1.0.0-noop" {
			t.Errorf("Expected version '1.0.0-noop', got: %s", policy.PolicyVersion)
		}
	})

	// ===== 7. Timebase: Returns system time + untrusted =====
	t.Run("Timebase_UntrustedTime", func(t *testing.T) {
		timeInfo, err := sb.GetTime(ctx)
		if err != nil {
			t.Fatalf("GetTime failed: %v", err)
		}
		if timeInfo == nil {
			t.Fatal("GetTime returned nil")
		}

		if timeInfo.Trusted {
			t.Error("Noop timebase should return Trusted=false")
		}
		if timeInfo.Source != "system" {
			t.Errorf("Expected Source='system', got: %s", timeInfo.Source)
		}
		if timeInfo.Offset != nil {
			t.Error("Noop timebase should not provide NTP offset")
		}
		if timeInfo.Now.IsZero() {
			t.Error("Now should not be zero time")
		}
	})
}

// ============================================================================
// Middleware Tests
// ============================================================================

// TestSharedBaseMiddleware tests that middleware functions work correctly.
func TestSharedBaseMiddleware(t *testing.T) {
	cfg := DefaultConfig()
	sb := NewSharedBase(cfg)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("test"))
	})

	// Test Tracing middleware
	t.Run("Tracing_Middleware", func(t *testing.T) {
		wrapped := sb.Tracing(handler)
		if wrapped == nil {
			t.Fatal("Tracing returned nil handler")
		}

		req := httptest.NewRequest("GET", "/test", nil)
		rec := httptest.NewRecorder()

		wrapped.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("Expected status 200, got: %d", rec.Code)
		}
	})

	// Test Envelope middleware
	t.Run("Envelope_Middleware", func(t *testing.T) {
		wrapped := sb.Envelope(handler)
		if wrapped == nil {
			t.Fatal("Envelope returned nil handler")
		}

		req := httptest.NewRequest("GET", "/test", nil)
		rec := httptest.NewRecorder()

		wrapped.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("Expected status 200, got: %d", rec.Code)
		}
	})

	// Test Idempotency middleware
	t.Run("Idempotency_Middleware", func(t *testing.T) {
		wrapped := sb.Idempotency(handler)
		if wrapped == nil {
			t.Fatal("Idempotency returned nil handler")
		}

		req := httptest.NewRequest("POST", "/test", nil)
		req.Header.Set("Idempotency-Key", "test-key-123")
		rec := httptest.NewRecorder()

		wrapped.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("Expected status 200, got: %d", rec.Code)
		}
	})

	// Test middleware chaining
	t.Run("Middleware_Chaining", func(t *testing.T) {
		wrapped := sb.Tracing(sb.Envelope(sb.Idempotency(handler)))
		if wrapped == nil {
			t.Fatal("Chained middleware returned nil")
		}

		req := httptest.NewRequest("POST", "/test", nil)
		req.Header.Set("Idempotency-Key", "chain-test-key")
		rec := httptest.NewRecorder()

		wrapped.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("Expected status 200, got: %d", rec.Code)
		}
	})
}

// ============================================================================
// Health Check Tests
// ============================================================================

// TestSharedBaseHealthChecks tests the health and readiness endpoints.
func TestSharedBaseHealthChecks(t *testing.T) {
	cfg := DefaultConfig()
	sb := NewSharedBase(cfg)

	// Test HealthCheck
	t.Run("HealthCheck_Returns200", func(t *testing.T) {
		handler := sb.HealthCheck()
		req := httptest.NewRequest("GET", "/_health", nil)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("Expected status 200, got: %d", rec.Code)
		}
		if rec.Body.String() != "OK" {
			t.Errorf("Expected body 'OK', got: %s", rec.Body.String())
		}
	})

	// Test ReadinessCheck
	t.Run("ReadinessCheck_Returns200", func(t *testing.T) {
		handler := sb.ReadinessCheck()
		req := httptest.NewRequest("GET", "/_ready", nil)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("Expected status 200, got: %d", rec.Code)
		}
		if rec.Body.String() != "READY" {
			t.Errorf("Expected body 'READY', got: %s", rec.Body.String())
		}
	})
}

// ============================================================================
// Thread Safety Tests
// ============================================================================

// TestSharedBaseThreadSafe verifies that SharedBase is safe for concurrent use.
func TestSharedBaseThreadSafe(t *testing.T) {
	cfg := DefaultConfig()
	sb := NewSharedBase(cfg)
	ctx := context.Background()

	const goroutines = 100
	var wg sync.WaitGroup
	errChan := make(chan error, goroutines*7)

	// Launch concurrent calls to all methods
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			// 1. GetCapabilities
			if _, err := sb.GetCapabilities(ctx); err != nil {
				errChan <- err
			}

			// 2. CheckIdempotency
			if _, err := sb.CheckIdempotency(ctx, "concurrent-key"); err != nil {
				errChan <- err
			}

			// 3. SubmitAudit
			event := &abi.AuditEvent{
				Who:     "concurrent-test",
				What:    "TEST",
				When:    time.Now().UTC(),
				Where:   "test",
				TraceID: "trace-concurrent",
			}
			if err := sb.SubmitAudit(ctx, event); err != nil {
				errChan <- err
			}

			// 4. HoldBudget
			req := &abi.BudgetRequest{
				RequestID: "concurrent-req",
				Estimate: abi.UsageEstimate{
					EstimatedTokens: 100,
					EstimatedCostUS: 0.01,
				},
			}
			if _, err := sb.HoldBudget(ctx, req); err != nil {
				errChan <- err
			}

			// 5. SubmitMeter
			usage := &abi.UsageActual{
				RequestID:    "concurrent-req",
				ActualTokens: 90,
				ActualCostUS: 0.009,
			}
			if _, err := sb.SubmitMeter(ctx, usage); err != nil {
				errChan <- err
			}

			// 6. GetPolicy
			if _, err := sb.GetPolicy(ctx, "us-east-1", "tenant-concurrent"); err != nil {
				errChan <- err
			}

			// 7. GetTime
			if _, err := sb.GetTime(ctx); err != nil {
				errChan <- err
			}
		}(i)
	}

	wg.Wait()
	close(errChan)

	// Check for any errors
	errorCount := 0
	for err := range errChan {
		t.Errorf("Concurrent call failed: %v", err)
		errorCount++
	}

	if errorCount > 0 {
		t.Fatalf("Thread safety test failed with %d errors", errorCount)
	}
}

// ============================================================================
// Configuration Tests
// ============================================================================

// TestSharedBaseWithCustomConfig tests SharedBase with custom configuration.
func TestSharedBaseWithCustomConfig(t *testing.T) {
	cfg := Config{
		EnableCapabilities: true,
		EnableIdempotency:  true,
		EnableAudit:        true,
		EnableBudget:       true,
		EnableMeter:        true,
		EnablePolicy:       true,
		EnableTimebase:     true,
		Region:             "us-west-2",
		TenantID:           "tenant-custom",
	}

	sb := NewSharedBase(cfg)

	if sb == nil {
		t.Fatal("NewSharedBase with custom config returned nil")
	}

	// Verify config is stored
	if sb.config.Region != "us-west-2" {
		t.Errorf("Expected Region='us-west-2', got: %s", sb.config.Region)
	}
	if sb.config.TenantID != "tenant-custom" {
		t.Errorf("Expected TenantID='tenant-custom', got: %s", sb.config.TenantID)
	}

	// P0: All services should still be Noop regardless of Enable flags
	ctx := context.Background()

	// Should still return empty capabilities (Noop behavior)
	caps, _ := sb.GetCapabilities(ctx)
	if len(caps.Features) != 0 {
		t.Error("P0: Should use Noop regardless of EnableCapabilities flag")
	}
}

// ============================================================================
// Edge Cases and Error Handling
// ============================================================================

// TestSharedBaseWithNilContext tests that methods handle nil context gracefully.
func TestSharedBaseWithNilContext(t *testing.T) {
	cfg := DefaultConfig()
	sb := NewSharedBase(cfg)

	t.Run("GetCapabilities_NilContext", func(t *testing.T) {
		// Note: Passing nil context violates API contract, but we test defensive behavior
		defer func() {
			if r := recover(); r != nil {
				t.Logf("GetCapabilities panicked with nil context (expected): %v", r)
			}
		}()

		// If no panic, check result
		caps, err := sb.GetCapabilities(nil)
		if err == nil && caps != nil {
			t.Log("GetCapabilities handled nil context gracefully")
		}
	})
}

// TestSharedBaseEmptyInputs tests methods with empty/zero-value inputs.
func TestSharedBaseEmptyInputs(t *testing.T) {
	cfg := DefaultConfig()
	sb := NewSharedBase(cfg)
	ctx := context.Background()

	// CheckIdempotency with empty key
	t.Run("CheckIdempotency_EmptyKey", func(t *testing.T) {
		decision, err := sb.CheckIdempotency(ctx, "")
		if err != nil {
			t.Errorf("Empty key should not cause error (Noop accepts all), got: %v", err)
		}
		if decision != idempotency.DecisionAccept {
			t.Error("Noop should accept empty key")
		}
	})

	// SubmitAudit with minimal event
	t.Run("SubmitAudit_MinimalEvent", func(t *testing.T) {
		event := &abi.AuditEvent{}
		err := sb.SubmitAudit(ctx, event)
		if err != nil {
			t.Errorf("Noop should accept minimal event, got: %v", err)
		}
	})

	// GetPolicy with empty strings
	t.Run("GetPolicy_EmptyInputs", func(t *testing.T) {
		policy, err := sb.GetPolicy(ctx, "", "")
		if err != nil {
			t.Errorf("Noop should handle empty inputs, got: %v", err)
		}
		if policy == nil {
			t.Error("Policy should not be nil")
		}
	})
}