// Code generated from abi-v1.yaml; DO NOT EDIT.
package abi

import "time"

// QapiEnvelope represents the standard Q-API 3.3 response envelope.
// All HTTP responses must be wrapped in this structure.
type QapiEnvelope struct {
	Data  interface{} `json:"data"`
	Error *QapiError  `json:"error,omitempty"`
	Meta  QapiMeta    `json:"meta"`
}

// QapiError represents the standard Q-API 3.3 error structure.
type QapiError struct {
	Code       string    `json:"code"`
	MessageKey string    `json:"message_key"`
	HTTPStatus int       `json:"http_status"`
	Detail     string    `json:"detail,omitempty"`
	Timestamp  time.Time `json:"timestamp"`
	TraceID    string    `json:"trace_id,omitempty"`
}

// QapiMeta represents metadata included in every Q-API response.
type QapiMeta struct {
	Version   string  `json:"version"`
	Timestamp time.Time `json:"timestamp"`
	RequestID *string `json:"request_id,omitempty"`
}

// Error code constants - all error codes from error-codes.yaml
const (
	// Authentication errors
	ErrorCodeUnauthorized = "OS.AUTH.UNAUTHORIZED"
	ErrorCodeForbidden    = "OS.AUTH.FORBIDDEN"

	// Policy errors
	ErrorCodePolicyDisabled = "OS.POLICY.DISABLED"

	// Idempotency errors
	ErrorCodeIdempotencyReplay = "OS.IDEMPOTENCY.REPLAY"

	// Billing errors
	ErrorCodeBillingHoldFailed   = "OS.BILLING.HOLD_FAILED"
	ErrorCodeBillingSettleFailed = "OS.BILLING.SETTLE_FAILED"

	// Wallet errors
	ErrorCodeWalletInsufficient = "OS.WALLET.INSUFFICIENT"

	// Rate limiting errors
	ErrorCodeRateLimit = "OS.RATE_LIMIT"

	// Internal errors
	ErrorCodeInternal = "OS.INTERNAL"

	// Audit errors
	ErrorCodeAuditWormFailed = "OS.AUDIT.WORM_FAILED"

	// Timebase errors
	ErrorCodeTimebaseUntrusted = "OS.TIMEBASE.UNTRUSTED"
)

// Message key constants for i18n lookup
const (
	MessageKeyUnauthorized = "os.auth.unauthorized"
	MessageKeyForbidden    = "os.auth.forbidden"
	MessageKeyPolicyDisabled = "os.policy.disabled"
	MessageKeyIdempotencyReplay = "os.idempotency.replay"
	MessageKeyBillingHoldFailed = "os.billing.hold_failed"
	MessageKeyBillingSettleFailed = "os.billing.settle_failed"
	MessageKeyWalletInsufficient = "os.wallet.insufficient"
	MessageKeyRateLimit = "os.rate_limit"
	MessageKeyInternal = "os.internal"
	MessageKeyAuditWormFailed = "os.audit.worm_failed"
	MessageKeyTimebaseUntrusted = "os.timebase.untrusted"
)

// HTTP status code mappings
const (
	HTTPStatusUnauthorized = 401
	HTTPStatusForbidden    = 403
	HTTPStatusConflict     = 409
	HTTPStatusPaymentRequired = 402
	HTTPStatusTooManyRequests = 429
	HTTPStatusInternalServerError = 500
	HTTPStatusServiceUnavailable = 503
)