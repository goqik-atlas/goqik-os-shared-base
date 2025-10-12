# QapiError

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Code** | **string** | Error code in format DOMAIN.CATEGORY.SPECIFIC | 
**Message** | **string** | Human-readable error message (English) | 
**MessageKey** | **string** | i18n key for multi-language rendering | 
**HttpStatus** | **int32** | HTTP status code for this error | 
**Detail** | Pointer to **map[string]interface{}** | Detailed technical information for debugging | [optional] 
**Params** | Pointer to **map[string]interface{}** | Parameters for i18n message interpolation | [optional] 
**Docs** | Pointer to **string** | Documentation URL for this error | [optional] 
**TraceId** | Pointer to **string** | Distributed trace identifier | [optional] 

## Methods

### NewQapiError

`func NewQapiError(code string, message string, messageKey string, httpStatus int32, ) *QapiError`

NewQapiError instantiates a new QapiError object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQapiErrorWithDefaults

`func NewQapiErrorWithDefaults() *QapiError`

NewQapiErrorWithDefaults instantiates a new QapiError object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCode

`func (o *QapiError) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *QapiError) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *QapiError) SetCode(v string)`

SetCode sets Code field to given value.


### GetMessage

`func (o *QapiError) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *QapiError) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *QapiError) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetMessageKey

`func (o *QapiError) GetMessageKey() string`

GetMessageKey returns the MessageKey field if non-nil, zero value otherwise.

### GetMessageKeyOk

`func (o *QapiError) GetMessageKeyOk() (*string, bool)`

GetMessageKeyOk returns a tuple with the MessageKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessageKey

`func (o *QapiError) SetMessageKey(v string)`

SetMessageKey sets MessageKey field to given value.


### GetHttpStatus

`func (o *QapiError) GetHttpStatus() int32`

GetHttpStatus returns the HttpStatus field if non-nil, zero value otherwise.

### GetHttpStatusOk

`func (o *QapiError) GetHttpStatusOk() (*int32, bool)`

GetHttpStatusOk returns a tuple with the HttpStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHttpStatus

`func (o *QapiError) SetHttpStatus(v int32)`

SetHttpStatus sets HttpStatus field to given value.


### GetDetail

`func (o *QapiError) GetDetail() map[string]interface{}`

GetDetail returns the Detail field if non-nil, zero value otherwise.

### GetDetailOk

`func (o *QapiError) GetDetailOk() (*map[string]interface{}, bool)`

GetDetailOk returns a tuple with the Detail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDetail

`func (o *QapiError) SetDetail(v map[string]interface{})`

SetDetail sets Detail field to given value.

### HasDetail

`func (o *QapiError) HasDetail() bool`

HasDetail returns a boolean if a field has been set.

### GetParams

`func (o *QapiError) GetParams() map[string]interface{}`

GetParams returns the Params field if non-nil, zero value otherwise.

### GetParamsOk

`func (o *QapiError) GetParamsOk() (*map[string]interface{}, bool)`

GetParamsOk returns a tuple with the Params field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParams

`func (o *QapiError) SetParams(v map[string]interface{})`

SetParams sets Params field to given value.

### HasParams

`func (o *QapiError) HasParams() bool`

HasParams returns a boolean if a field has been set.

### GetDocs

`func (o *QapiError) GetDocs() string`

GetDocs returns the Docs field if non-nil, zero value otherwise.

### GetDocsOk

`func (o *QapiError) GetDocsOk() (*string, bool)`

GetDocsOk returns a tuple with the Docs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDocs

`func (o *QapiError) SetDocs(v string)`

SetDocs sets Docs field to given value.

### HasDocs

`func (o *QapiError) HasDocs() bool`

HasDocs returns a boolean if a field has been set.

### GetTraceId

`func (o *QapiError) GetTraceId() string`

GetTraceId returns the TraceId field if non-nil, zero value otherwise.

### GetTraceIdOk

`func (o *QapiError) GetTraceIdOk() (*string, bool)`

GetTraceIdOk returns a tuple with the TraceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTraceId

`func (o *QapiError) SetTraceId(v string)`

SetTraceId sets TraceId field to given value.

### HasTraceId

`func (o *QapiError) HasTraceId() bool`

HasTraceId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


