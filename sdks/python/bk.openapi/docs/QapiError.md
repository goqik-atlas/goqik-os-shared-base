# QapiError


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**code** | **str** | Error code in format DOMAIN.CATEGORY.SPECIFIC | 
**message** | **str** | Human-readable error message (English) | 
**message_key** | **str** | i18n key for multi-language rendering | 
**http_status** | **int** | HTTP status code for this error | 
**detail** | **Dict[str, object]** | Detailed technical information for debugging | [optional] 
**params** | **Dict[str, object]** | Parameters for i18n message interpolation | [optional] 
**docs** | **str** | Documentation URL for this error | [optional] 
**trace_id** | **str** | Distributed trace identifier | [optional] 

## Example

```python
from openapi_client.models.qapi_error import QapiError

# TODO update the JSON string below
json = "{}"
# create an instance of QapiError from a JSON string
qapi_error_instance = QapiError.from_json(json)
# print the JSON string representation of the object
print(QapiError.to_json())

# convert the object into a dict
qapi_error_dict = qapi_error_instance.to_dict()
# create an instance of QapiError from a dict
qapi_error_from_dict = QapiError.from_dict(qapi_error_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


