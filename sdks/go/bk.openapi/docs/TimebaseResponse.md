# TimebaseResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Timestamp** | **time.Time** |  | 
**TrustedSource** | **bool** |  | 
**KeysetStatus** | [**TimebaseResponseKeysetStatus**](TimebaseResponseKeysetStatus.md) |  | 

## Methods

### NewTimebaseResponse

`func NewTimebaseResponse(timestamp time.Time, trustedSource bool, keysetStatus TimebaseResponseKeysetStatus, ) *TimebaseResponse`

NewTimebaseResponse instantiates a new TimebaseResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTimebaseResponseWithDefaults

`func NewTimebaseResponseWithDefaults() *TimebaseResponse`

NewTimebaseResponseWithDefaults instantiates a new TimebaseResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTimestamp

`func (o *TimebaseResponse) GetTimestamp() time.Time`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *TimebaseResponse) GetTimestampOk() (*time.Time, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *TimebaseResponse) SetTimestamp(v time.Time)`

SetTimestamp sets Timestamp field to given value.


### GetTrustedSource

`func (o *TimebaseResponse) GetTrustedSource() bool`

GetTrustedSource returns the TrustedSource field if non-nil, zero value otherwise.

### GetTrustedSourceOk

`func (o *TimebaseResponse) GetTrustedSourceOk() (*bool, bool)`

GetTrustedSourceOk returns a tuple with the TrustedSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrustedSource

`func (o *TimebaseResponse) SetTrustedSource(v bool)`

SetTrustedSource sets TrustedSource field to given value.


### GetKeysetStatus

`func (o *TimebaseResponse) GetKeysetStatus() TimebaseResponseKeysetStatus`

GetKeysetStatus returns the KeysetStatus field if non-nil, zero value otherwise.

### GetKeysetStatusOk

`func (o *TimebaseResponse) GetKeysetStatusOk() (*TimebaseResponseKeysetStatus, bool)`

GetKeysetStatusOk returns a tuple with the KeysetStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeysetStatus

`func (o *TimebaseResponse) SetKeysetStatus(v TimebaseResponseKeysetStatus)`

SetKeysetStatus sets KeysetStatus field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


