# IdempotencyCheckRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Key** | **string** |  | 
**TenantId** | **string** |  | 

## Methods

### NewIdempotencyCheckRequest

`func NewIdempotencyCheckRequest(key string, tenantId string, ) *IdempotencyCheckRequest`

NewIdempotencyCheckRequest instantiates a new IdempotencyCheckRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIdempotencyCheckRequestWithDefaults

`func NewIdempotencyCheckRequestWithDefaults() *IdempotencyCheckRequest`

NewIdempotencyCheckRequestWithDefaults instantiates a new IdempotencyCheckRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKey

`func (o *IdempotencyCheckRequest) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *IdempotencyCheckRequest) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *IdempotencyCheckRequest) SetKey(v string)`

SetKey sets Key field to given value.


### GetTenantId

`func (o *IdempotencyCheckRequest) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *IdempotencyCheckRequest) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *IdempotencyCheckRequest) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


