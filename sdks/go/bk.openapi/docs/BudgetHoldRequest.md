# BudgetHoldRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TenantId** | **string** |  | 
**Amount** | **float64** |  | 
**Currency** | **string** |  | 
**TtlSeconds** | **int32** |  | 

## Methods

### NewBudgetHoldRequest

`func NewBudgetHoldRequest(tenantId string, amount float64, currency string, ttlSeconds int32, ) *BudgetHoldRequest`

NewBudgetHoldRequest instantiates a new BudgetHoldRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBudgetHoldRequestWithDefaults

`func NewBudgetHoldRequestWithDefaults() *BudgetHoldRequest`

NewBudgetHoldRequestWithDefaults instantiates a new BudgetHoldRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTenantId

`func (o *BudgetHoldRequest) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *BudgetHoldRequest) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *BudgetHoldRequest) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.


### GetAmount

`func (o *BudgetHoldRequest) GetAmount() float64`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *BudgetHoldRequest) GetAmountOk() (*float64, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *BudgetHoldRequest) SetAmount(v float64)`

SetAmount sets Amount field to given value.


### GetCurrency

`func (o *BudgetHoldRequest) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *BudgetHoldRequest) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *BudgetHoldRequest) SetCurrency(v string)`

SetCurrency sets Currency field to given value.


### GetTtlSeconds

`func (o *BudgetHoldRequest) GetTtlSeconds() int32`

GetTtlSeconds returns the TtlSeconds field if non-nil, zero value otherwise.

### GetTtlSecondsOk

`func (o *BudgetHoldRequest) GetTtlSecondsOk() (*int32, bool)`

GetTtlSecondsOk returns a tuple with the TtlSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTtlSeconds

`func (o *BudgetHoldRequest) SetTtlSeconds(v int32)`

SetTtlSeconds sets TtlSeconds field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


