// Code generated for Q-OS Layer 1; DO NOT EDIT manually without reviewing ADR-001.
package qapi

import "goqik-os-shared-base/core/abi"

// OK creates a successful response envelope with data payload.
// The error field will be nil and meta will contain minimal metadata (no request ID).
//
// Parameters:
//   - data: The business data payload to return to the client
//
// Returns:
//   - *abi.QapiEnvelope: A success envelope ready for JSON serialization
//
// Example:
//
//	type UserResponse struct {
//	    ID   string `json:"id"`
//	    Name string `json:"name"`
//	}
//	envelope := qapi.OK(UserResponse{ID: "123", Name: "Alice"})
//
// @stability: stable
func OK(data interface{}) *abi.QapiEnvelope {
	return &abi.QapiEnvelope{
		Data:  data,
		Error: nil,
		Meta:  NewMeta(""),
	}
}

// OKWithRequestID creates a successful response envelope with request ID tracking.
// Use this when you have the request ID from the incoming request context.
//
// Parameters:
//   - data: The business data payload to return to the client
//   - requestID: The X-Request-ID from the request (for request/response correlation)
//
// Returns:
//   - *abi.QapiEnvelope: A success envelope with request ID in metadata
//
// Example:
//
//	requestID := middleware.GetRequestID(r.Context())
//	envelope := qapi.OKWithRequestID(myData, requestID)
//
// @stability: stable
func OKWithRequestID(data interface{}, requestID string) *abi.QapiEnvelope {
	return &abi.QapiEnvelope{
		Data:  data,
		Error: nil,
		Meta:  NewMeta(requestID),
	}
}

// Fail creates an error response envelope.
// The data field will be nil and the error field will contain the QapiError.
//
// Parameters:
//   - err: The QapiError to include in the response (created using error factory functions)
//
// Returns:
//   - *abi.QapiEnvelope: An error envelope ready for JSON serialization
//
// Example:
//
//	err := qapi.Unauthorized("Invalid JWT token")
//	envelope := qapi.Fail(err)
//
// @stability: stable
func Fail(err *abi.QapiError) *abi.QapiEnvelope {
	return &abi.QapiEnvelope{
		Data:  nil,
		Error: err,
		Meta:  NewMeta(""),
	}
}

// FailWithRequestID creates an error response envelope with request ID tracking.
// Use this when you have the request ID from the incoming request context.
//
// Parameters:
//   - err: The QapiError to include in the response
//   - requestID: The X-Request-ID from the request (for error correlation)
//
// Returns:
//   - *abi.QapiEnvelope: An error envelope with request ID in metadata
//
// Example:
//
//	requestID := middleware.GetRequestID(r.Context())
//	traceID := middleware.GetTraceID(r.Context())
//	err := qapi.NewErrorWithTrace(abi.ErrorCodeInternal, "Database timeout", traceID, 500)
//	envelope := qapi.FailWithRequestID(err, requestID)
//
// @stability: stable
func FailWithRequestID(err *abi.QapiError, requestID string) *abi.QapiEnvelope {
	return &abi.QapiEnvelope{
		Data:  nil,
		Error: err,
		Meta:  NewMeta(requestID),
	}
}
