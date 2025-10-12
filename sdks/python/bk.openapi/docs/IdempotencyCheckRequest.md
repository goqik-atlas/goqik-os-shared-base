# IdempotencyCheckRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**key** | **str** |  | 
**tenant_id** | **str** |  | 

## Example

```python
from openapi_client.models.idempotency_check_request import IdempotencyCheckRequest

# TODO update the JSON string below
json = "{}"
# create an instance of IdempotencyCheckRequest from a JSON string
idempotency_check_request_instance = IdempotencyCheckRequest.from_json(json)
# print the JSON string representation of the object
print(IdempotencyCheckRequest.to_json())

# convert the object into a dict
idempotency_check_request_dict = idempotency_check_request_instance.to_dict()
# create an instance of IdempotencyCheckRequest from a dict
idempotency_check_request_from_dict = IdempotencyCheckRequest.from_dict(idempotency_check_request_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


