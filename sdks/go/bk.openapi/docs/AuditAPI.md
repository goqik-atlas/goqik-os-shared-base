# \AuditAPI

All URIs are relative to *https://api.qos.goqik.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**SubmitAuditEvent**](AuditAPI.md#SubmitAuditEvent) | **Post** /os/audit/events | 写入审计事件（WORM）



## SubmitAuditEvent

> QapiEnvelope SubmitAuditEvent(ctx).XQAPIVersion(xQAPIVersion).XTenantId(xTenantId).XTraceId(xTraceId).XRequestId(xRequestId).IdempotencyKey(idempotencyKey).AuditEventRequest(auditEventRequest).Execute()

写入审计事件（WORM）



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	xQAPIVersion := "3.3" // string | Q-API Profile version (must be \"3.3\")
	xTenantId := "tenant-001" // string | Tenant identifier for multi-tenancy isolation
	xTraceId := "T_ID_A1B2C3D4E5F6G7H8I9J0K1L2M3N4O5P6" // string | End-to-end trace id (supports UUID/ULID)
	xRequestId := "R_ID_A1B2C3D4E5F6G7H8I9J0K1L2M3N4O5P6" // string | Request unique identifier for idempotency & logging
	idempotencyKey := "a1b2c3d4-e5f6-4a5b-8c9d-1234567890ab" // string | Idempotency key (UUID) to prevent duplicate submissions
	auditEventRequest := *openapiclient.NewAuditEventRequest("Who_example", "What_example", time.Now(), "Where_example", "Why_example", "TraceId_example", "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef") // AuditEventRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AuditAPI.SubmitAuditEvent(context.Background()).XQAPIVersion(xQAPIVersion).XTenantId(xTenantId).XTraceId(xTraceId).XRequestId(xRequestId).IdempotencyKey(idempotencyKey).AuditEventRequest(auditEventRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AuditAPI.SubmitAuditEvent``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SubmitAuditEvent`: QapiEnvelope
	fmt.Fprintf(os.Stdout, "Response from `AuditAPI.SubmitAuditEvent`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSubmitAuditEventRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xQAPIVersion** | **string** | Q-API Profile version (must be \&quot;3.3\&quot;) | 
 **xTenantId** | **string** | Tenant identifier for multi-tenancy isolation | 
 **xTraceId** | **string** | End-to-end trace id (supports UUID/ULID) | 
 **xRequestId** | **string** | Request unique identifier for idempotency &amp; logging | 
 **idempotencyKey** | **string** | Idempotency key (UUID) to prevent duplicate submissions | 
 **auditEventRequest** | [**AuditEventRequest**](AuditEventRequest.md) |  | 

### Return type

[**QapiEnvelope**](QapiEnvelope.md)

### Authorization

[oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

