# \CapabilitiesAPI

All URIs are relative to *https://api.qos.goqik.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetCapabilities**](CapabilitiesAPI.md#GetCapabilities) | **Get** /os/hk/capabilities | 查询能力位图



## GetCapabilities

> QapiEnvelope GetCapabilities(ctx).XQAPIVersion(xQAPIVersion).XTenantId(xTenantId).XTraceId(xTraceId).XRequestId(xRequestId).Execute()

查询能力位图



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CapabilitiesAPI.GetCapabilities(context.Background()).XQAPIVersion(xQAPIVersion).XTenantId(xTenantId).XTraceId(xTraceId).XRequestId(xRequestId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CapabilitiesAPI.GetCapabilities``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCapabilities`: QapiEnvelope
	fmt.Fprintf(os.Stdout, "Response from `CapabilitiesAPI.GetCapabilities`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetCapabilitiesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xQAPIVersion** | **string** | Q-API Profile version (must be \&quot;3.3\&quot;) | 
 **xTenantId** | **string** | Tenant identifier for multi-tenancy isolation | 
 **xTraceId** | **string** | End-to-end trace id (supports UUID/ULID) | 
 **xRequestId** | **string** | Request unique identifier for idempotency &amp; logging | 

### Return type

[**QapiEnvelope**](QapiEnvelope.md)

### Authorization

[oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

