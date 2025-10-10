// Code generated for Q-OS Layer 1; DO NOT EDIT manually without reviewing ADR-001.
package qapi

// Q-API 3.3 Standard Request Headers
// These constants define the standard HTTP headers required by the Q-API 3.3 protocol.
// All Q-OS services must use these headers for request tracing, versioning, and tenant isolation.

const (
	// HeaderQAPIVersion specifies the Q-API protocol version.
	// Must be set to "3.3" for all requests and responses.
	// @stability: stable
	HeaderQAPIVersion = "X-QAPI-Version"

	// HeaderRequestID is a unique identifier for each API request (UUID format).
	// Used for request correlation, debugging, and log aggregation.
	// If not provided by the client, the middleware will generate one automatically.
	// @stability: stable
	HeaderRequestID = "X-Request-ID"

	// HeaderTraceID is a distributed tracing identifier (UUID format).
	// Links related operations across multiple services in a request chain.
	// If not provided by the client, the middleware will generate one automatically.
	// @stability: stable
	HeaderTraceID = "X-Trace-ID"

	// HeaderTenantID identifies the tenant making the request.
	// Required for multi-tenant isolation and resource accounting.
	// @stability: stable
	HeaderTenantID = "X-Tenant-ID"

	// HeaderIdempotencyKey is an optional idempotency key for write operations (UUID format).
	// When provided, ensures that duplicate requests with the same key are processed only once.
	// Must be unique per logical operation, not per retry attempt.
	// @stability: stable
	HeaderIdempotencyKey = "Idempotency-Key"
)

// QAPIVersion is the Q-API protocol version number.
// This constant must match the version in the X-QAPI-Version header.
// @stability: stable
const QAPIVersion = "3.3"
