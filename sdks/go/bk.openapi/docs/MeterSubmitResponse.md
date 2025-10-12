# MeterSubmitResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SettlementId** | Pointer to **string** |  | [optional] 
**Status** | **string** |  | 

## Methods

### NewMeterSubmitResponse

`func NewMeterSubmitResponse(status string, ) *MeterSubmitResponse`

NewMeterSubmitResponse instantiates a new MeterSubmitResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMeterSubmitResponseWithDefaults

`func NewMeterSubmitResponseWithDefaults() *MeterSubmitResponse`

NewMeterSubmitResponseWithDefaults instantiates a new MeterSubmitResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSettlementId

`func (o *MeterSubmitResponse) GetSettlementId() string`

GetSettlementId returns the SettlementId field if non-nil, zero value otherwise.

### GetSettlementIdOk

`func (o *MeterSubmitResponse) GetSettlementIdOk() (*string, bool)`

GetSettlementIdOk returns a tuple with the SettlementId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSettlementId

`func (o *MeterSubmitResponse) SetSettlementId(v string)`

SetSettlementId sets SettlementId field to given value.

### HasSettlementId

`func (o *MeterSubmitResponse) HasSettlementId() bool`

HasSettlementId returns a boolean if a field has been set.

### GetStatus

`func (o *MeterSubmitResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *MeterSubmitResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *MeterSubmitResponse) SetStatus(v string)`

SetStatus sets Status field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


