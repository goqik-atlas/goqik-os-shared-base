# BudgetHoldResponse


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**hold_id** | **str** |  | [optional] 
**status** | **str** |  | 

## Example

```python
from openapi_client.models.budget_hold_response import BudgetHoldResponse

# TODO update the JSON string below
json = "{}"
# create an instance of BudgetHoldResponse from a JSON string
budget_hold_response_instance = BudgetHoldResponse.from_json(json)
# print the JSON string representation of the object
print(BudgetHoldResponse.to_json())

# convert the object into a dict
budget_hold_response_dict = budget_hold_response_instance.to_dict()
# create an instance of BudgetHoldResponse from a dict
budget_hold_response_from_dict = BudgetHoldResponse.from_dict(budget_hold_response_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


