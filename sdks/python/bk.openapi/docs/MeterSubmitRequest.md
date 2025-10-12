# MeterSubmitRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**usage_id** | **str** |  | 
**model** | **str** |  | 
**tokens_input** | **int** |  | 
**tokens_output** | **int** |  | 
**credits_actual** | **float** |  | 
**duration_ms** | **int** |  | 

## Example

```python
from openapi_client.models.meter_submit_request import MeterSubmitRequest

# TODO update the JSON string below
json = "{}"
# create an instance of MeterSubmitRequest from a JSON string
meter_submit_request_instance = MeterSubmitRequest.from_json(json)
# print the JSON string representation of the object
print(MeterSubmitRequest.to_json())

# convert the object into a dict
meter_submit_request_dict = meter_submit_request_instance.to_dict()
# create an instance of MeterSubmitRequest from a dict
meter_submit_request_from_dict = MeterSubmitRequest.from_dict(meter_submit_request_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


