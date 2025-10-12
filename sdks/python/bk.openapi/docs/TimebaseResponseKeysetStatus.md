# TimebaseResponseKeysetStatus


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**version** | **str** |  | 
**rollover_state** | **str** |  | 

## Example

```python
from openapi_client.models.timebase_response_keyset_status import TimebaseResponseKeysetStatus

# TODO update the JSON string below
json = "{}"
# create an instance of TimebaseResponseKeysetStatus from a JSON string
timebase_response_keyset_status_instance = TimebaseResponseKeysetStatus.from_json(json)
# print the JSON string representation of the object
print(TimebaseResponseKeysetStatus.to_json())

# convert the object into a dict
timebase_response_keyset_status_dict = timebase_response_keyset_status_instance.to_dict()
# create an instance of TimebaseResponseKeysetStatus from a dict
timebase_response_keyset_status_from_dict = TimebaseResponseKeysetStatus.from_dict(timebase_response_keyset_status_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


