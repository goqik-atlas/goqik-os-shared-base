# IdempotencyCheckResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Decision** | **string** |  | 
**ExpiresIn** | Pointer to **int32** | TTL in seconds (only for &#39;accept&#39;) | [optional] 

## Methods

### NewIdempotencyCheckResponse

`func NewIdempotencyCheckResponse(decision string, ) *IdempotencyCheckResponse`

NewIdempotencyCheckResponse instantiates a new IdempotencyCheckResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIdempotencyCheckResponseWithDefaults

`func NewIdempotencyCheckResponseWithDefaults() *IdempotencyCheckResponse`

NewIdempotencyCheckResponseWithDefaults instantiates a new IdempotencyCheckResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDecision

`func (o *IdempotencyCheckResponse) GetDecision() string`

GetDecision returns the Decision field if non-nil, zero value otherwise.

### GetDecisionOk

`func (o *IdempotencyCheckResponse) GetDecisionOk() (*string, bool)`

GetDecisionOk returns a tuple with the Decision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDecision

`func (o *IdempotencyCheckResponse) SetDecision(v string)`

SetDecision sets Decision field to given value.


### GetExpiresIn

`func (o *IdempotencyCheckResponse) GetExpiresIn() int32`

GetExpiresIn returns the ExpiresIn field if non-nil, zero value otherwise.

### GetExpiresInOk

`func (o *IdempotencyCheckResponse) GetExpiresInOk() (*int32, bool)`

GetExpiresInOk returns a tuple with the ExpiresIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresIn

`func (o *IdempotencyCheckResponse) SetExpiresIn(v int32)`

SetExpiresIn sets ExpiresIn field to given value.

### HasExpiresIn

`func (o *IdempotencyCheckResponse) HasExpiresIn() bool`

HasExpiresIn returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


