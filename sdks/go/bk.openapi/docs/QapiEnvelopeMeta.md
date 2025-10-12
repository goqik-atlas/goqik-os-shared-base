# QapiEnvelopeMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TraceId** | **string** |  | 
**RequestId** | **string** |  | 
**Version** | **string** |  | 
**Timestamp** | **time.Time** |  | 
**TenantId** | Pointer to **string** |  | [optional] 

## Methods

### NewQapiEnvelopeMeta

`func NewQapiEnvelopeMeta(traceId string, requestId string, version string, timestamp time.Time, ) *QapiEnvelopeMeta`

NewQapiEnvelopeMeta instantiates a new QapiEnvelopeMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQapiEnvelopeMetaWithDefaults

`func NewQapiEnvelopeMetaWithDefaults() *QapiEnvelopeMeta`

NewQapiEnvelopeMetaWithDefaults instantiates a new QapiEnvelopeMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTraceId

`func (o *QapiEnvelopeMeta) GetTraceId() string`

GetTraceId returns the TraceId field if non-nil, zero value otherwise.

### GetTraceIdOk

`func (o *QapiEnvelopeMeta) GetTraceIdOk() (*string, bool)`

GetTraceIdOk returns a tuple with the TraceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTraceId

`func (o *QapiEnvelopeMeta) SetTraceId(v string)`

SetTraceId sets TraceId field to given value.


### GetRequestId

`func (o *QapiEnvelopeMeta) GetRequestId() string`

GetRequestId returns the RequestId field if non-nil, zero value otherwise.

### GetRequestIdOk

`func (o *QapiEnvelopeMeta) GetRequestIdOk() (*string, bool)`

GetRequestIdOk returns a tuple with the RequestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestId

`func (o *QapiEnvelopeMeta) SetRequestId(v string)`

SetRequestId sets RequestId field to given value.


### GetVersion

`func (o *QapiEnvelopeMeta) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *QapiEnvelopeMeta) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *QapiEnvelopeMeta) SetVersion(v string)`

SetVersion sets Version field to given value.


### GetTimestamp

`func (o *QapiEnvelopeMeta) GetTimestamp() time.Time`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *QapiEnvelopeMeta) GetTimestampOk() (*time.Time, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *QapiEnvelopeMeta) SetTimestamp(v time.Time)`

SetTimestamp sets Timestamp field to given value.


### GetTenantId

`func (o *QapiEnvelopeMeta) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *QapiEnvelopeMeta) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *QapiEnvelopeMeta) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.

### HasTenantId

`func (o *QapiEnvelopeMeta) HasTenantId() bool`

HasTenantId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


