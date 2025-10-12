# \IdempotencyAPI

All URIs are relative to *https://api.qos.goqik.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CheckIdempotency**](IdempotencyAPI.md#CheckIdempotency) | **Post** /os/idempotency/check | 幂等检查



## CheckIdempotency

> QapiEnvelope CheckIdempotency(ctx).XQAPIVersion(xQAPIVersion).XTenantId(xTenantId).XTraceId(xTraceId).XRequestId(xRequestId).IdempotencyKey(idempotencyKey).IdempotencyCheckRequest(idempotencyCheckRequest).Execute()

幂等检查



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	xQAPIVersion := "3.3" // string | Q-API Profile version (must be \"3.3\")
	xTenantId := "tenant-001" // string | Tenant identifier for multi-tenancy isolation
	xTraceId := "T_ID_A1B2C3D4E5F6G7H8I9J0K1L2M3N4O5P6" // string | End-to-end trace id (supports UUID/ULID)
	xRequestId := "R_ID_A1B2C3D4E5F6G7H8I9J0K1L2M3N4O5P6" // string | Request unique identifier for idempotency & logging
	idempotencyKey := "a1b2c3d4-e5f6-4a5b-8c9d-1234567890ab" // string | Idempotency key (UUID) to prevent duplicate submissions
	idempotencyCheckRequest := *openapiclient.NewIdempotencyCheckRequest("Key_example", "TenantId_example") // IdempotencyCheckRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.IdempotencyAPI.CheckIdempotency(context.Background()).XQAPIVersion(xQAPIVersion).XTenantId(xTenantId).XTraceId(xTraceId).XRequestId(xRequestId).IdempotencyKey(idempotencyKey).IdempotencyCheckRequest(idempotencyCheckRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `IdempotencyAPI.CheckIdempotency``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CheckIdempotency`: QapiEnvelope
	fmt.Fprintf(os.Stdout, "Response from `IdempotencyAPI.CheckIdempotency`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCheckIdempotencyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xQAPIVersion** | **string** | Q-API Profile version (must be \&quot;3.3\&quot;) | 
 **xTenantId** | **string** | Tenant identifier for multi-tenancy isolation | 
 **xTraceId** | **string** | End-to-end trace id (supports UUID/ULID) | 
 **xRequestId** | **string** | Request unique identifier for idempotency &amp; logging | 
 **idempotencyKey** | **string** | Idempotency key (UUID) to prevent duplicate submissions | 
 **idempotencyCheckRequest** | [**IdempotencyCheckRequest**](IdempotencyCheckRequest.md) |  | 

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

