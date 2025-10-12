# BudgetHoldRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**tenant_id** | **str** |  | 
**amount** | **float** |  | 
**currency** | **str** |  | 
**ttl_seconds** | **int** |  | 

## Example

```python
from openapi_client.models.budget_hold_request import BudgetHoldRequest

# TODO update the JSON string below
json = "{}"
# create an instance of BudgetHoldRequest from a JSON string
budget_hold_request_instance = BudgetHoldRequest.from_json(json)
# print the JSON string representation of the object
print(BudgetHoldRequest.to_json())

# convert the object into a dict
budget_hold_request_dict = budget_hold_request_instance.to_dict()
# create an instance of BudgetHoldRequest from a dict
budget_hold_request_from_dict = BudgetHoldRequest.from_dict(budget_hold_request_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


