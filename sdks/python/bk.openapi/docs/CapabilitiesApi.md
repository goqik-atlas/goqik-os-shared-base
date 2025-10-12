# openapi_client.CapabilitiesApi

All URIs are relative to *https://api.qos.goqik.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**get_capabilities**](CapabilitiesApi.md#get_capabilities) | **GET** /os/hk/capabilities | 查询能力位图


# **get_capabilities**
> QapiEnvelope get_capabilities(x_qapi_version, x_tenant_id, x_trace_id, x_request_id)

查询能力位图

Retrieves the current feature and infrastructure capability bitmap for the tenant.

### Example

* OAuth Authentication (oauth2):

```python
import openapi_client
from openapi_client.models.qapi_envelope import QapiEnvelope
from openapi_client.rest import ApiException
from pprint import pprint

# Defining the host is optional and defaults to https://api.qos.goqik.com
# See configuration.py for a list of all supported configuration parameters.
configuration = openapi_client.Configuration(
    host = "https://api.qos.goqik.com"
)

# The client must configure the authentication and authorization parameters
# in accordance with the API server security policy.
# Examples for each auth method are provided below, use the example that
# satisfies your auth use case.

configuration.access_token = os.environ["ACCESS_TOKEN"]

# Enter a context with an instance of the API client
with openapi_client.ApiClient(configuration) as api_client:
    # Create an instance of the API class
    api_instance = openapi_client.CapabilitiesApi(api_client)
    x_qapi_version = '3.3' # str | Q-API Profile version (must be \"3.3\")
    x_tenant_id = 'tenant-001' # str | Tenant identifier for multi-tenancy isolation
    x_trace_id = 'T_ID_A1B2C3D4E5F6G7H8I9J0K1L2M3N4O5P6' # str | End-to-end trace id (supports UUID/ULID)
    x_request_id = 'R_ID_A1B2C3D4E5F6G7H8I9J0K1L2M3N4O5P6' # str | Request unique identifier for idempotency & logging

    try:
        # 查询能力位图
        api_response = api_instance.get_capabilities(x_qapi_version, x_tenant_id, x_trace_id, x_request_id)
        print("The response of CapabilitiesApi->get_capabilities:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling CapabilitiesApi->get_capabilities: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **x_qapi_version** | **str**| Q-API Profile version (must be \&quot;3.3\&quot;) | 
 **x_tenant_id** | **str**| Tenant identifier for multi-tenancy isolation | 
 **x_trace_id** | **str**| End-to-end trace id (supports UUID/ULID) | 
 **x_request_id** | **str**| Request unique identifier for idempotency &amp; logging | 

### Return type

[**QapiEnvelope**](QapiEnvelope.md)

### Authorization

[oauth2](../README.md#oauth2)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | OK - Returns capability bitmap |  -  |
**401** |  |  -  |
**403** |  |  -  |
**429** |  |  -  |
**0** |  |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

