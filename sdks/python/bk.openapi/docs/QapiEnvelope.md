# QapiEnvelope


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**data** | **object** |  | [optional] 
**error** | [**QapiError**](QapiError.md) |  | [optional] 
**meta** | [**QapiEnvelopeMeta**](QapiEnvelopeMeta.md) |  | 

## Example

```python
from openapi_client.models.qapi_envelope import QapiEnvelope

# TODO update the JSON string below
json = "{}"
# create an instance of QapiEnvelope from a JSON string
qapi_envelope_instance = QapiEnvelope.from_json(json)
# print the JSON string representation of the object
print(QapiEnvelope.to_json())

# convert the object into a dict
qapi_envelope_dict = qapi_envelope_instance.to_dict()
# create an instance of QapiEnvelope from a dict
qapi_envelope_from_dict = QapiEnvelope.from_dict(qapi_envelope_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


