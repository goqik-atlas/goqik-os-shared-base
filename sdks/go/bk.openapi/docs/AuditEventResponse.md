# AuditEventResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Ack** | **bool** |  | 
**SnapshotId** | Pointer to **string** | WORM storage snapshot identifier | [optional] 

## Methods

### NewAuditEventResponse

`func NewAuditEventResponse(ack bool, ) *AuditEventResponse`

NewAuditEventResponse instantiates a new AuditEventResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAuditEventResponseWithDefaults

`func NewAuditEventResponseWithDefaults() *AuditEventResponse`

NewAuditEventResponseWithDefaults instantiates a new AuditEventResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAck

`func (o *AuditEventResponse) GetAck() bool`

GetAck returns the Ack field if non-nil, zero value otherwise.

### GetAckOk

`func (o *AuditEventResponse) GetAckOk() (*bool, bool)`

GetAckOk returns a tuple with the Ack field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAck

`func (o *AuditEventResponse) SetAck(v bool)`

SetAck sets Ack field to given value.


### GetSnapshotId

`func (o *AuditEventResponse) GetSnapshotId() string`

GetSnapshotId returns the SnapshotId field if non-nil, zero value otherwise.

### GetSnapshotIdOk

`func (o *AuditEventResponse) GetSnapshotIdOk() (*string, bool)`

GetSnapshotIdOk returns a tuple with the SnapshotId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSnapshotId

`func (o *AuditEventResponse) SetSnapshotId(v string)`

SetSnapshotId sets SnapshotId field to given value.

### HasSnapshotId

`func (o *AuditEventResponse) HasSnapshotId() bool`

HasSnapshotId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


