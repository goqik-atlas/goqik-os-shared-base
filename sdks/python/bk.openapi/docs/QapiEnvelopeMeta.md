# QapiEnvelopeMeta


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**trace_id** | **str** |  | 
**request_id** | **str** |  | 
**version** | **str** |  | 
**timestamp** | **datetime** |  | 
**tenant_id** | **str** |  | [optional] 

## Example

```python
from openapi_client.models.qapi_envelope_meta import QapiEnvelopeMeta

# TODO update the JSON string below
json = "{}"
# create an instance of QapiEnvelopeMeta from a JSON string
qapi_envelope_meta_instance = QapiEnvelopeMeta.from_json(json)
# print the JSON string representation of the object
print(QapiEnvelopeMeta.to_json())

# convert the object into a dict
qapi_envelope_meta_dict = qapi_envelope_meta_instance.to_dict()
# create an instance of QapiEnvelopeMeta from a dict
qapi_envelope_meta_from_dict = QapiEnvelopeMeta.from_dict(qapi_envelope_meta_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


