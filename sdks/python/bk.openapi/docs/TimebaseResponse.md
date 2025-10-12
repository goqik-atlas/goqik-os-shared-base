# TimebaseResponse


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**timestamp** | **datetime** |  | 
**trusted_source** | **bool** |  | 
**keyset_status** | [**TimebaseResponseKeysetStatus**](TimebaseResponseKeysetStatus.md) |  | 

## Example

```python
from openapi_client.models.timebase_response import TimebaseResponse

# TODO update the JSON string below
json = "{}"
# create an instance of TimebaseResponse from a JSON string
timebase_response_instance = TimebaseResponse.from_json(json)
# print the JSON string representation of the object
print(TimebaseResponse.to_json())

# convert the object into a dict
timebase_response_dict = timebase_response_instance.to_dict()
# create an instance of TimebaseResponse from a dict
timebase_response_from_dict = TimebaseResponse.from_dict(timebase_response_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


