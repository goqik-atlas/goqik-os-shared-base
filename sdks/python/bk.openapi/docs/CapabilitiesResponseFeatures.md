# CapabilitiesResponseFeatures


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**capabilities** | [**FeatureFlag**](FeatureFlag.md) |  | [optional] 
**idempotency** | [**FeatureFlag**](FeatureFlag.md) |  | [optional] 
**audit** | [**FeatureFlag**](FeatureFlag.md) |  | [optional] 
**budget** | [**FeatureFlag**](FeatureFlag.md) |  | [optional] 
**meter** | [**FeatureFlag**](FeatureFlag.md) |  | [optional] 
**policy** | [**FeatureFlag**](FeatureFlag.md) |  | [optional] 
**timebase** | [**FeatureFlag**](FeatureFlag.md) |  | [optional] 

## Example

```python
from openapi_client.models.capabilities_response_features import CapabilitiesResponseFeatures

# TODO update the JSON string below
json = "{}"
# create an instance of CapabilitiesResponseFeatures from a JSON string
capabilities_response_features_instance = CapabilitiesResponseFeatures.from_json(json)
# print the JSON string representation of the object
print(CapabilitiesResponseFeatures.to_json())

# convert the object into a dict
capabilities_response_features_dict = capabilities_response_features_instance.to_dict()
# create an instance of CapabilitiesResponseFeatures from a dict
capabilities_response_features_from_dict = CapabilitiesResponseFeatures.from_dict(capabilities_response_features_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


