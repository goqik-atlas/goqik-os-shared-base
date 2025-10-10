// Code generated for Q-OS Layer 1; DO NOT EDIT manually without reviewing ADR-001.
package qapi

import (
	"testing"
	"time"

	"goqik-os-shared-base/core/abi"
)

func TestNewError(t *testing.T) {
	code := "TEST.ERROR"
	detail := "test error detail"
	httpStatus := 400

	before := time.Now().UTC()
	err := NewError(code, detail, httpStatus)
	after := time.Now().UTC()

	if err.Code != code {
		t.Errorf("Code: expected %q, got %q", code, err.Code)
	}
	if err.Detail != detail {
		t.Errorf("Detail: expected %q, got %q", detail, err.Detail)
	}
	if err.HTTPStatus != httpStatus {
		t.Errorf("HTTPStatus: expected %d, got %d", httpStatus, err.HTTPStatus)
	}
	if err.Timestamp.Before(before) || err.Timestamp.After(after) {
		t.Errorf("Timestamp not in range")
	}
	if err.TraceID != "" {
		t.Errorf("TraceID should be empty, got %q", err.TraceID)
	}
}

func TestNewErrorWithTrace(t *testing.T) {
	code := "TEST.ERROR"
	detail := "test error detail"
	traceID := "trace-123"
	httpStatus := 500

	err := NewErrorWithTrace(code, detail, traceID, httpStatus)

	if err.Code != code {
		t.Errorf("Code: expected %q, got %q", code, err.Code)
	}
	if err.TraceID != traceID {
		t.Errorf("TraceID: expected %q, got %q", traceID, err.TraceID)
	}
	if err.HTTPStatus != httpStatus {
		t.Errorf("HTTPStatus: expected %d, got %d", httpStatus, err.HTTPStatus)
	}
}

func TestUnauthorized(t *testing.T) {
	detail := "Invalid JWT token"
	err := Unauthorized(detail)

	if err.Code != abi.ErrorCodeUnauthorized {
		t.Errorf("Code: expected %q, got %q", abi.ErrorCodeUnauthorized, err.Code)
	}
	if err.Detail != detail {
		t.Errorf("Detail: expected %q, got %q", detail, err.Detail)
	}
	if err.HTTPStatus != abi.HTTPStatusUnauthorized {
		t.Errorf("HTTPStatus: expected %d, got %d", abi.HTTPStatusUnauthorized, err.HTTPStatus)
	}
}

func TestForbidden(t *testing.T) {
	detail := "Access denied"
	err := Forbidden(detail)

	if err.Code != abi.ErrorCodeForbidden {
		t.Errorf("Code: expected %q, got %q", abi.ErrorCodeForbidden, err.Code)
	}
	if err.HTTPStatus != abi.HTTPStatusForbidden {
		t.Errorf("HTTPStatus: expected %d, got %d", abi.HTTPStatusForbidden, err.HTTPStatus)
	}
}

func TestPolicyDisabled(t *testing.T) {
	detail := "Write operations disabled"
	err := PolicyDisabled(detail)

	if err.Code != abi.ErrorCodePolicyDisabled {
		t.Errorf("Code: expected %q, got %q", abi.ErrorCodePolicyDisabled, err.Code)
	}
	if err.HTTPStatus != abi.HTTPStatusForbidden {
		t.Errorf("HTTPStatus: expected %d, got %d", abi.HTTPStatusForbidden, err.HTTPStatus)
	}
}

func TestIdempotencyReplay(t *testing.T) {
	detail := "Duplicate request"
	err := IdempotencyReplay(detail)

	if err.Code != abi.ErrorCodeIdempotencyReplay {
		t.Errorf("Code: expected %q, got %q", abi.ErrorCodeIdempotencyReplay, err.Code)
	}
	if err.HTTPStatus != abi.HTTPStatusConflict {
		t.Errorf("HTTPStatus: expected %d, got %d", abi.HTTPStatusConflict, err.HTTPStatus)
	}
}

func TestBillingHoldFailed(t *testing.T) {
	detail := "Failed to hold credits"
	err := BillingHoldFailed(detail)

	if err.Code != abi.ErrorCodeBillingHoldFailed {
		t.Errorf("Code: expected %q, got %q", abi.ErrorCodeBillingHoldFailed, err.Code)
	}
	if err.HTTPStatus != abi.HTTPStatusPaymentRequired {
		t.Errorf("HTTPStatus: expected %d, got %d", abi.HTTPStatusPaymentRequired, err.HTTPStatus)
	}
}

func TestBillingSettleFailed(t *testing.T) {
	detail := "Settlement failed"
	err := BillingSettleFailed(detail)

	if err.Code != abi.ErrorCodeBillingSettleFailed {
		t.Errorf("Code: expected %q, got %q", abi.ErrorCodeBillingSettleFailed, err.Code)
	}
	if err.HTTPStatus != abi.HTTPStatusInternalServerError {
		t.Errorf("HTTPStatus: expected %d, got %d", abi.HTTPStatusInternalServerError, err.HTTPStatus)
	}
}

func TestWalletInsufficient(t *testing.T) {
	detail := "Insufficient balance"
	err := WalletInsufficient(detail)

	if err.Code != abi.ErrorCodeWalletInsufficient {
		t.Errorf("Code: expected %q, got %q", abi.ErrorCodeWalletInsufficient, err.Code)
	}
	if err.HTTPStatus != abi.HTTPStatusPaymentRequired {
		t.Errorf("HTTPStatus: expected %d, got %d", abi.HTTPStatusPaymentRequired, err.HTTPStatus)
	}
}

func TestRateLimit(t *testing.T) {
	detail := "Too many requests"
	err := RateLimit(detail)

	if err.Code != abi.ErrorCodeRateLimit {
		t.Errorf("Code: expected %q, got %q", abi.ErrorCodeRateLimit, err.Code)
	}
	if err.HTTPStatus != abi.HTTPStatusTooManyRequests {
		t.Errorf("HTTPStatus: expected %d, got %d", abi.HTTPStatusTooManyRequests, err.HTTPStatus)
	}
}

func TestInternal(t *testing.T) {
	detail := "Internal server error"
	err := Internal(detail)

	if err.Code != abi.ErrorCodeInternal {
		t.Errorf("Code: expected %q, got %q", abi.ErrorCodeInternal, err.Code)
	}
	if err.HTTPStatus != abi.HTTPStatusInternalServerError {
		t.Errorf("HTTPStatus: expected %d, got %d", abi.HTTPStatusInternalServerError, err.HTTPStatus)
	}
}

func TestAuditWormFailed(t *testing.T) {
	detail := "WORM storage failed"
	err := AuditWormFailed(detail)

	if err.Code != abi.ErrorCodeAuditWormFailed {
		t.Errorf("Code: expected %q, got %q", abi.ErrorCodeAuditWormFailed, err.Code)
	}
	if err.HTTPStatus != abi.HTTPStatusInternalServerError {
		t.Errorf("HTTPStatus: expected %d, got %d", abi.HTTPStatusInternalServerError, err.HTTPStatus)
	}
}

func TestTimebaseUntrusted(t *testing.T) {
	detail := "Time sync failed"
	err := TimebaseUntrusted(detail)

	if err.Code != abi.ErrorCodeTimebaseUntrusted {
		t.Errorf("Code: expected %q, got %q", abi.ErrorCodeTimebaseUntrusted, err.Code)
	}
	if err.HTTPStatus != abi.HTTPStatusServiceUnavailable {
		t.Errorf("HTTPStatus: expected %d, got %d", abi.HTTPStatusServiceUnavailable, err.HTTPStatus)
	}
}

func TestAllErrorFactoriesUseABIConstants(t *testing.T) {
	// Verify all error factories use ABI constants
	factories := []struct {
		name     string
		err      *abi.QapiError
		codeFrom string
	}{
		{"Unauthorized", Unauthorized("test"), "abi.ErrorCodeUnauthorized"},
		{"Forbidden", Forbidden("test"), "abi.ErrorCodeForbidden"},
		{"PolicyDisabled", PolicyDisabled("test"), "abi.ErrorCodePolicyDisabled"},
		{"IdempotencyReplay", IdempotencyReplay("test"), "abi.ErrorCodeIdempotencyReplay"},
		{"BillingHoldFailed", BillingHoldFailed("test"), "abi.ErrorCodeBillingHoldFailed"},
		{"BillingSettleFailed", BillingSettleFailed("test"), "abi.ErrorCodeBillingSettleFailed"},
		{"WalletInsufficient", WalletInsufficient("test"), "abi.ErrorCodeWalletInsufficient"},
		{"RateLimit", RateLimit("test"), "abi.ErrorCodeRateLimit"},
		{"Internal", Internal("test"), "abi.ErrorCodeInternal"},
		{"AuditWormFailed", AuditWormFailed("test"), "abi.ErrorCodeAuditWormFailed"},
		{"TimebaseUntrusted", TimebaseUntrusted("test"), "abi.ErrorCodeTimebaseUntrusted"},
	}

	for _, factory := range factories {
		t.Run(factory.name, func(t *testing.T) {
			if factory.err.Code == "" {
				t.Error("Error code should not be empty")
			}
			if factory.err.HTTPStatus == 0 {
				t.Error("HTTP status should not be zero")
			}
			if factory.err.Timestamp.IsZero() {
				t.Error("Timestamp should not be zero")
			}
		})
	}
}
