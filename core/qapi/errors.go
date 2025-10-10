// Code generated for Q-OS Layer 1; DO NOT EDIT manually without reviewing ADR-001.
package qapi

import (
	"time"

	"goqik-os-shared-base/core/abi"
)

// NewError creates a standard Q-API error structure.
// All errors in Q-OS must use this factory to ensure consistent error formatting.
//
// Parameters:
//   - code: Error code from abi.ErrorCode* constants (e.g., abi.ErrorCodeUnauthorized)
//   - detail: Human-readable error description for debugging
//   - httpStatus: HTTP status code from abi.HTTPStatus* constants
//
// Returns:
//   - *abi.QapiError: A fully constructed error ready to be included in QapiEnvelope
//
// @stability: stable
func NewError(code, detail string, httpStatus int) *abi.QapiError {
	return &abi.QapiError{
		Code:       code,
		Detail:     detail,
		HTTPStatus: httpStatus,
		Timestamp:  time.Now().UTC(),
	}
}

// NewErrorWithTrace creates a standard Q-API error with trace ID.
// Use this variant when you have the trace_id from the request context.
//
// Parameters:
//   - code: Error code from abi.ErrorCode* constants
//   - detail: Human-readable error description
//   - traceID: The X-Trace-ID from the request context
//   - httpStatus: HTTP status code from abi.HTTPStatus* constants
//
// Returns:
//   - *abi.QapiError: A fully constructed error with trace ID
//
// @stability: stable
func NewErrorWithTrace(code, detail, traceID string, httpStatus int) *abi.QapiError {
	err := NewError(code, detail, httpStatus)
	err.TraceID = traceID
	return err
}

// --------------------------------------------------------------------
// Predefined Error Factory Functions
// These functions create errors for common Q-OS scenarios using
// the standardized error codes from the ABI layer.
// --------------------------------------------------------------------

// Unauthorized creates an authentication error (401).
// Use when the request lacks valid authentication credentials.
//
// Example:
//
//	return qapi.Unauthorized("Invalid or expired JWT token")
//
// @stability: stable
func Unauthorized(detail string) *abi.QapiError {
	return NewError(
		abi.ErrorCodeUnauthorized,
		detail,
		abi.HTTPStatusUnauthorized,
	)
}

// Forbidden creates an authorization error (403).
// Use when the authenticated user lacks permission for the requested operation.
//
// Example:
//
//	return qapi.Forbidden("Tenant does not have access to this resource")
//
// @stability: stable
func Forbidden(detail string) *abi.QapiError {
	return NewError(
		abi.ErrorCodeForbidden,
		detail,
		abi.HTTPStatusForbidden,
	)
}

// PolicyDisabled creates a policy enforcement error (403).
// Use when a write operation is disabled by policy (e.g., P0 readonly mode).
//
// Example:
//
//	return qapi.PolicyDisabled("Write operations are disabled in P0 phase")
//
// @stability: stable
func PolicyDisabled(detail string) *abi.QapiError {
	return NewError(
		abi.ErrorCodePolicyDisabled,
		detail,
		abi.HTTPStatusForbidden,
	)
}

// IdempotencyReplay creates an idempotency conflict error (409).
// Use when detecting a duplicate request with the same idempotency key.
//
// Example:
//
//	return qapi.IdempotencyReplay("Request already processed with this idempotency key")
//
// @stability: stable
func IdempotencyReplay(detail string) *abi.QapiError {
	return NewError(
		abi.ErrorCodeIdempotencyReplay,
		detail,
		abi.HTTPStatusConflict,
	)
}

// BillingHoldFailed creates a budget hold failure error (402).
// Use when unable to freeze credits in the user's wallet.
//
// Example:
//
//	return qapi.BillingHoldFailed("Failed to hold 10.5 credits: wallet service timeout")
//
// @stability: stable
func BillingHoldFailed(detail string) *abi.QapiError {
	return NewError(
		abi.ErrorCodeBillingHoldFailed,
		detail,
		abi.HTTPStatusPaymentRequired,
	)
}

// BillingSettleFailed creates a billing settlement failure error (500).
// Use when unable to settle actual usage charges.
//
// Example:
//
//	return qapi.BillingSettleFailed("Failed to settle 5.75 credits: billing service unavailable")
//
// @stability: stable
func BillingSettleFailed(detail string) *abi.QapiError {
	return NewError(
		abi.ErrorCodeBillingSettleFailed,
		detail,
		abi.HTTPStatusInternalServerError,
	)
}

// WalletInsufficient creates an insufficient funds error (402).
// Use when the user's wallet balance is too low.
//
// Example:
//
//	return qapi.WalletInsufficient("Balance: 2.5 credits, Required: 10.5 credits")
//
// @stability: stable
func WalletInsufficient(detail string) *abi.QapiError {
	return NewError(
		abi.ErrorCodeWalletInsufficient,
		detail,
		abi.HTTPStatusPaymentRequired,
	)
}

// RateLimit creates a rate limiting error (429).
// Use when the request exceeds the allowed rate limit.
//
// Example:
//
//	return qapi.RateLimit("Rate limit exceeded: 100 requests per minute")
//
// @stability: stable
func RateLimit(detail string) *abi.QapiError {
	return NewError(
		abi.ErrorCodeRateLimit,
		detail,
		abi.HTTPStatusTooManyRequests,
	)
}

// Internal creates a generic internal server error (500).
// Use for unexpected errors that don't fit other categories.
//
// Example:
//
//	return qapi.Internal("Unexpected error during request processing")
//
// @stability: stable
func Internal(detail string) *abi.QapiError {
	return NewError(
		abi.ErrorCodeInternal,
		detail,
		abi.HTTPStatusInternalServerError,
	)
}

// AuditWormFailed creates an audit WORM storage failure error (500).
// Use when unable to write audit events to immutable storage.
//
// Example:
//
//	return qapi.AuditWormFailed("Failed to commit audit event to WORM storage")
//
// @stability: stable
func AuditWormFailed(detail string) *abi.QapiError {
	return NewError(
		abi.ErrorCodeAuditWormFailed,
		detail,
		abi.HTTPStatusInternalServerError,
	)
}

// TimebaseUntrusted creates a time synchronization error (503).
// Use when the time service is unavailable and clock is suspect.
//
// Example:
//
//	return qapi.TimebaseUntrusted("NTP service unavailable, using local clock")
//
// @stability: stable
func TimebaseUntrusted(detail string) *abi.QapiError {
	return NewError(
		abi.ErrorCodeTimebaseUntrusted,
		detail,
		abi.HTTPStatusServiceUnavailable,
	)
}
