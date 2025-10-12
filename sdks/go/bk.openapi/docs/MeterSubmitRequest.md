# MeterSubmitRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**UsageId** | **string** |  | 
**Model** | **string** |  | 
**TokensInput** | **int32** |  | 
**TokensOutput** | **int32** |  | 
**CreditsActual** | **float64** |  | 
**DurationMs** | **int32** |  | 

## Methods

### NewMeterSubmitRequest

`func NewMeterSubmitRequest(usageId string, model string, tokensInput int32, tokensOutput int32, creditsActual float64, durationMs int32, ) *MeterSubmitRequest`

NewMeterSubmitRequest instantiates a new MeterSubmitRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMeterSubmitRequestWithDefaults

`func NewMeterSubmitRequestWithDefaults() *MeterSubmitRequest`

NewMeterSubmitRequestWithDefaults instantiates a new MeterSubmitRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUsageId

`func (o *MeterSubmitRequest) GetUsageId() string`

GetUsageId returns the UsageId field if non-nil, zero value otherwise.

### GetUsageIdOk

`func (o *MeterSubmitRequest) GetUsageIdOk() (*string, bool)`

GetUsageIdOk returns a tuple with the UsageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageId

`func (o *MeterSubmitRequest) SetUsageId(v string)`

SetUsageId sets UsageId field to given value.


### GetModel

`func (o *MeterSubmitRequest) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *MeterSubmitRequest) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *MeterSubmitRequest) SetModel(v string)`

SetModel sets Model field to given value.


### GetTokensInput

`func (o *MeterSubmitRequest) GetTokensInput() int32`

GetTokensInput returns the TokensInput field if non-nil, zero value otherwise.

### GetTokensInputOk

`func (o *MeterSubmitRequest) GetTokensInputOk() (*int32, bool)`

GetTokensInputOk returns a tuple with the TokensInput field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokensInput

`func (o *MeterSubmitRequest) SetTokensInput(v int32)`

SetTokensInput sets TokensInput field to given value.


### GetTokensOutput

`func (o *MeterSubmitRequest) GetTokensOutput() int32`

GetTokensOutput returns the TokensOutput field if non-nil, zero value otherwise.

### GetTokensOutputOk

`func (o *MeterSubmitRequest) GetTokensOutputOk() (*int32, bool)`

GetTokensOutputOk returns a tuple with the TokensOutput field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokensOutput

`func (o *MeterSubmitRequest) SetTokensOutput(v int32)`

SetTokensOutput sets TokensOutput field to given value.


### GetCreditsActual

`func (o *MeterSubmitRequest) GetCreditsActual() float64`

GetCreditsActual returns the CreditsActual field if non-nil, zero value otherwise.

### GetCreditsActualOk

`func (o *MeterSubmitRequest) GetCreditsActualOk() (*float64, bool)`

GetCreditsActualOk returns a tuple with the CreditsActual field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreditsActual

`func (o *MeterSubmitRequest) SetCreditsActual(v float64)`

SetCreditsActual sets CreditsActual field to given value.


### GetDurationMs

`func (o *MeterSubmitRequest) GetDurationMs() int32`

GetDurationMs returns the DurationMs field if non-nil, zero value otherwise.

### GetDurationMsOk

`func (o *MeterSubmitRequest) GetDurationMsOk() (*int32, bool)`

GetDurationMsOk returns a tuple with the DurationMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationMs

`func (o *MeterSubmitRequest) SetDurationMs(v int32)`

SetDurationMs sets DurationMs field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


