# \BudgetAPI

All URIs are relative to *https://api.qos.goqik.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**HoldBudget**](BudgetAPI.md#HoldBudget) | **Post** /os/budget/hold | 预算冻结（Wallet Hold）



## HoldBudget

> QapiEnvelope HoldBudget(ctx).XQAPIVersion(xQAPIVersion).XTenantId(xTenantId).XTraceId(xTraceId).XRequestId(xRequestId).IdempotencyKey(idempotencyKey).BudgetHoldRequest(budgetHoldRequest).Execute()

预算冻结（Wallet Hold）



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
	budgetHoldRequest := *openapiclient.NewBudgetHoldRequest("TenantId_example", float64(123), "USD", int32(123)) // BudgetHoldRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BudgetAPI.HoldBudget(context.Background()).XQAPIVersion(xQAPIVersion).XTenantId(xTenantId).XTraceId(xTraceId).XRequestId(xRequestId).IdempotencyKey(idempotencyKey).BudgetHoldRequest(budgetHoldRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BudgetAPI.HoldBudget``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HoldBudget`: QapiEnvelope
	fmt.Fprintf(os.Stdout, "Response from `BudgetAPI.HoldBudget`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHoldBudgetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xQAPIVersion** | **string** | Q-API Profile version (must be \&quot;3.3\&quot;) | 
 **xTenantId** | **string** | Tenant identifier for multi-tenancy isolation | 
 **xTraceId** | **string** | End-to-end trace id (supports UUID/ULID) | 
 **xRequestId** | **string** | Request unique identifier for idempotency &amp; logging | 
 **idempotencyKey** | **string** | Idempotency key (UUID) to prevent duplicate submissions | 
 **budgetHoldRequest** | [**BudgetHoldRequest**](BudgetHoldRequest.md) |  | 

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

