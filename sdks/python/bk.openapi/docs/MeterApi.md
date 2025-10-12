# openapi_client.MeterApi

All URIs are relative to *https://api.qos.goqik.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**submit_meter**](MeterApi.md#submit_meter) | **POST** /os/meter/submit | 用量上报（Usage → Billing）


# **submit_meter**
> QapiEnvelope submit_meter(x_qapi_version, x_tenant_id, x_trace_id, x_request_id, idempotency_key, meter_submit_request)

用量上报（Usage → Billing）

Submits usage metering data for billing settlement.

### Example

* OAuth Authentication (oauth2):

```python
import openapi_client
from openapi_client.models.meter_submit_request import MeterSubmitRequest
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
    api_instance = openapi_client.MeterApi(api_client)
    x_qapi_version = '3.3' # str | Q-API Profile version (must be \"3.3\")
    x_tenant_id = 'tenant-001' # str | Tenant identifier for multi-tenancy isolation
    x_trace_id = 'T_ID_A1B2C3D4E5F6G7H8I9J0K1L2M3N4O5P6' # str | End-to-end trace id (supports UUID/ULID)
    x_request_id = 'R_ID_A1B2C3D4E5F6G7H8I9J0K1L2M3N4O5P6' # str | Request unique identifier for idempotency & logging
    idempotency_key = 'a1b2c3d4-e5f6-4a5b-8c9d-1234567890ab' # str | Idempotency key (UUID) to prevent duplicate submissions
    meter_submit_request = openapi_client.MeterSubmitRequest() # MeterSubmitRequest | 

    try:
        # 用量上报（Usage → Billing）
        api_response = api_instance.submit_meter(x_qapi_version, x_tenant_id, x_trace_id, x_request_id, idempotency_key, meter_submit_request)
        print("The response of MeterApi->submit_meter:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling MeterApi->submit_meter: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **x_qapi_version** | **str**| Q-API Profile version (must be \&quot;3.3\&quot;) | 
 **x_tenant_id** | **str**| Tenant identifier for multi-tenancy isolation | 
 **x_trace_id** | **str**| End-to-end trace id (supports UUID/ULID) | 
 **x_request_id** | **str**| Request unique identifier for idempotency &amp; logging | 
 **idempotency_key** | **str**| Idempotency key (UUID) to prevent duplicate submissions | 
 **meter_submit_request** | [**MeterSubmitRequest**](MeterSubmitRequest.md)|  | 

### Return type

[**QapiEnvelope**](QapiEnvelope.md)

### Authorization

[oauth2](../README.md#oauth2)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

### HTTP response details

| Status code | Description | Response headers |
|-------------|-------------|------------------|
**202** | Meter accepted (queued for settlement) |  -  |
**401** |  |  -  |
**403** |  |  -  |
**409** |  |  -  |
**422** |  |  -  |
**429** |  |  -  |
**0** |  |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

