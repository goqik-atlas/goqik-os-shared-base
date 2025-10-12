# IdempotencyCheckResponse


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**decision** | **str** |  | 
**expires_in** | **int** | TTL in seconds (only for &#39;accept&#39;) | [optional] 

## Example

```python
from openapi_client.models.idempotency_check_response import IdempotencyCheckResponse

# TODO update the JSON string below
json = "{}"
# create an instance of IdempotencyCheckResponse from a JSON string
idempotency_check_response_instance = IdempotencyCheckResponse.from_json(json)
# print the JSON string representation of the object
print(IdempotencyCheckResponse.to_json())

# convert the object into a dict
idempotency_check_response_dict = idempotency_check_response_instance.to_dict()
# create an instance of IdempotencyCheckResponse from a dict
idempotency_check_response_from_dict = IdempotencyCheckResponse.from_dict(idempotency_check_response_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


