# MeterSubmitResponse


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**settlement_id** | **str** |  | [optional] 
**status** | **str** |  | 

## Example

```python
from openapi_client.models.meter_submit_response import MeterSubmitResponse

# TODO update the JSON string below
json = "{}"
# create an instance of MeterSubmitResponse from a JSON string
meter_submit_response_instance = MeterSubmitResponse.from_json(json)
# print the JSON string representation of the object
print(MeterSubmitResponse.to_json())

# convert the object into a dict
meter_submit_response_dict = meter_submit_response_instance.to_dict()
# create an instance of MeterSubmitResponse from a dict
meter_submit_response_from_dict = MeterSubmitResponse.from_dict(meter_submit_response_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


