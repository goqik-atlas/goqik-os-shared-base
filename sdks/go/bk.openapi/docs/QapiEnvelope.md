# QapiEnvelope

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to **interface{}** |  | [optional] 
**Error** | Pointer to [**QapiError**](QapiError.md) |  | [optional] 
**Meta** | [**QapiEnvelopeMeta**](QapiEnvelopeMeta.md) |  | 

## Methods

### NewQapiEnvelope

`func NewQapiEnvelope(meta QapiEnvelopeMeta, ) *QapiEnvelope`

NewQapiEnvelope instantiates a new QapiEnvelope object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQapiEnvelopeWithDefaults

`func NewQapiEnvelopeWithDefaults() *QapiEnvelope`

NewQapiEnvelopeWithDefaults instantiates a new QapiEnvelope object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *QapiEnvelope) GetData() interface{}`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *QapiEnvelope) GetDataOk() (*interface{}, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *QapiEnvelope) SetData(v interface{})`

SetData sets Data field to given value.

### HasData

`func (o *QapiEnvelope) HasData() bool`

HasData returns a boolean if a field has been set.

### SetDataNil

`func (o *QapiEnvelope) SetDataNil(b bool)`

 SetDataNil sets the value for Data to be an explicit nil

### UnsetData
`func (o *QapiEnvelope) UnsetData()`

UnsetData ensures that no value is present for Data, not even an explicit nil
### GetError

`func (o *QapiEnvelope) GetError() QapiError`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *QapiEnvelope) GetErrorOk() (*QapiError, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *QapiEnvelope) SetError(v QapiError)`

SetError sets Error field to given value.

### HasError

`func (o *QapiEnvelope) HasError() bool`

HasError returns a boolean if a field has been set.

### GetMeta

`func (o *QapiEnvelope) GetMeta() QapiEnvelopeMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *QapiEnvelope) GetMetaOk() (*QapiEnvelopeMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *QapiEnvelope) SetMeta(v QapiEnvelopeMeta)`

SetMeta sets Meta field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


