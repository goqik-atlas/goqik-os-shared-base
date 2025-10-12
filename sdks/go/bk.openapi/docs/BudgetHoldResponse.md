# BudgetHoldResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**HoldId** | Pointer to **string** |  | [optional] 
**Status** | **string** |  | 

## Methods

### NewBudgetHoldResponse

`func NewBudgetHoldResponse(status string, ) *BudgetHoldResponse`

NewBudgetHoldResponse instantiates a new BudgetHoldResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBudgetHoldResponseWithDefaults

`func NewBudgetHoldResponseWithDefaults() *BudgetHoldResponse`

NewBudgetHoldResponseWithDefaults instantiates a new BudgetHoldResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHoldId

`func (o *BudgetHoldResponse) GetHoldId() string`

GetHoldId returns the HoldId field if non-nil, zero value otherwise.

### GetHoldIdOk

`func (o *BudgetHoldResponse) GetHoldIdOk() (*string, bool)`

GetHoldIdOk returns a tuple with the HoldId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHoldId

`func (o *BudgetHoldResponse) SetHoldId(v string)`

SetHoldId sets HoldId field to given value.

### HasHoldId

`func (o *BudgetHoldResponse) HasHoldId() bool`

HasHoldId returns a boolean if a field has been set.

### GetStatus

`func (o *BudgetHoldResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *BudgetHoldResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *BudgetHoldResponse) SetStatus(v string)`

SetStatus sets Status field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


