# AuditEventRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**who** | **str** | User or service identifier | 
**what** | **str** | Action performed | 
**when** | **datetime** | Event timestamp (RFC3339) | 
**where** | **str** | Service/domain identifier | 
**why** | **str** | Business reason | 
**trace_id** | **str** |  | 
**payload_hash** | **str** | sha256(base64(request_body)); 不记录原文，遵循最小化与脱敏 | 

## Example

```python
from openapi_client.models.audit_event_request import AuditEventRequest

# TODO update the JSON string below
json = "{}"
# create an instance of AuditEventRequest from a JSON string
audit_event_request_instance = AuditEventRequest.from_json(json)
# print the JSON string representation of the object
print(AuditEventRequest.to_json())

# convert the object into a dict
audit_event_request_dict = audit_event_request_instance.to_dict()
# create an instance of AuditEventRequest from a dict
audit_event_request_from_dict = AuditEventRequest.from_dict(audit_event_request_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


