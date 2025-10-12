# AuditEventRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Who** | **string** | User or service identifier | 
**What** | **string** | Action performed | 
**When** | **time.Time** | Event timestamp (RFC3339) | 
**Where** | **string** | Service/domain identifier | 
**Why** | **string** | Business reason | 
**TraceId** | **string** |  | 
**PayloadHash** | **string** | sha256(base64(request_body)); 不记录原文，遵循最小化与脱敏 | 

## Methods

### NewAuditEventRequest

`func NewAuditEventRequest(who string, what string, when time.Time, where string, why string, traceId string, payloadHash string, ) *AuditEventRequest`

NewAuditEventRequest instantiates a new AuditEventRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAuditEventRequestWithDefaults

`func NewAuditEventRequestWithDefaults() *AuditEventRequest`

NewAuditEventRequestWithDefaults instantiates a new AuditEventRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetWho

`func (o *AuditEventRequest) GetWho() string`

GetWho returns the Who field if non-nil, zero value otherwise.

### GetWhoOk

`func (o *AuditEventRequest) GetWhoOk() (*string, bool)`

GetWhoOk returns a tuple with the Who field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWho

`func (o *AuditEventRequest) SetWho(v string)`

SetWho sets Who field to given value.


### GetWhat

`func (o *AuditEventRequest) GetWhat() string`

GetWhat returns the What field if non-nil, zero value otherwise.

### GetWhatOk

`func (o *AuditEventRequest) GetWhatOk() (*string, bool)`

GetWhatOk returns a tuple with the What field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWhat

`func (o *AuditEventRequest) SetWhat(v string)`

SetWhat sets What field to given value.


### GetWhen

`func (o *AuditEventRequest) GetWhen() time.Time`

GetWhen returns the When field if non-nil, zero value otherwise.

### GetWhenOk

`func (o *AuditEventRequest) GetWhenOk() (*time.Time, bool)`

GetWhenOk returns a tuple with the When field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWhen

`func (o *AuditEventRequest) SetWhen(v time.Time)`

SetWhen sets When field to given value.


### GetWhere

`func (o *AuditEventRequest) GetWhere() string`

GetWhere returns the Where field if non-nil, zero value otherwise.

### GetWhereOk

`func (o *AuditEventRequest) GetWhereOk() (*string, bool)`

GetWhereOk returns a tuple with the Where field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWhere

`func (o *AuditEventRequest) SetWhere(v string)`

SetWhere sets Where field to given value.


### GetWhy

`func (o *AuditEventRequest) GetWhy() string`

GetWhy returns the Why field if non-nil, zero value otherwise.

### GetWhyOk

`func (o *AuditEventRequest) GetWhyOk() (*string, bool)`

GetWhyOk returns a tuple with the Why field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWhy

`func (o *AuditEventRequest) SetWhy(v string)`

SetWhy sets Why field to given value.


### GetTraceId

`func (o *AuditEventRequest) GetTraceId() string`

GetTraceId returns the TraceId field if non-nil, zero value otherwise.

### GetTraceIdOk

`func (o *AuditEventRequest) GetTraceIdOk() (*string, bool)`

GetTraceIdOk returns a tuple with the TraceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTraceId

`func (o *AuditEventRequest) SetTraceId(v string)`

SetTraceId sets TraceId field to given value.


### GetPayloadHash

`func (o *AuditEventRequest) GetPayloadHash() string`

GetPayloadHash returns the PayloadHash field if non-nil, zero value otherwise.

### GetPayloadHashOk

`func (o *AuditEventRequest) GetPayloadHashOk() (*string, bool)`

GetPayloadHashOk returns a tuple with the PayloadHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPayloadHash

`func (o *AuditEventRequest) SetPayloadHash(v string)`

SetPayloadHash sets PayloadHash field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


