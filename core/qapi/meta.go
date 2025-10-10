// Code generated for Q-OS Layer 1; DO NOT EDIT manually without reviewing ADR-001.
package qapi

import (
	"time"

	"goqik-os-shared-base/core/abi"
)

// NewMeta creates a new QapiMeta instance for response metadata.
// The metadata includes the Q-API protocol version, current timestamp, and optional request ID.
//
// Parameters:
//   - requestID: The X-Request-ID from the incoming request. Use empty string if not available.
//
// Returns:
//   - abi.QapiMeta: Metadata structure ready to be included in a QapiEnvelope
//
// Example:
//
//	meta := qapi.NewMeta("550e8400-e29b-41d4-a716-446655440000")
//	// meta.Version = "3.3"
//	// meta.Timestamp = current UTC time
//	// meta.RequestID = "550e8400-e29b-41d4-a716-446655440000"
//
// @stability: stable
func NewMeta(requestID string) abi.QapiMeta {
	var reqIDPtr *string
	if requestID != "" {
		reqIDPtr = &requestID
	}

	return abi.QapiMeta{
		Version:   QAPIVersion,
		Timestamp: time.Now().UTC(),
		RequestID: reqIDPtr,
	}
}
