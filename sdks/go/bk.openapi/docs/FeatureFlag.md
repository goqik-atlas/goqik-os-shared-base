# FeatureFlag

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enabled** | **bool** |  | 
**Stability** | **string** |  | 
**Version** | **string** |  | 

## Methods

### NewFeatureFlag

`func NewFeatureFlag(enabled bool, stability string, version string, ) *FeatureFlag`

NewFeatureFlag instantiates a new FeatureFlag object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFeatureFlagWithDefaults

`func NewFeatureFlagWithDefaults() *FeatureFlag`

NewFeatureFlagWithDefaults instantiates a new FeatureFlag object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnabled

`func (o *FeatureFlag) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *FeatureFlag) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *FeatureFlag) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.


### GetStability

`func (o *FeatureFlag) GetStability() string`

GetStability returns the Stability field if non-nil, zero value otherwise.

### GetStabilityOk

`func (o *FeatureFlag) GetStabilityOk() (*string, bool)`

GetStabilityOk returns a tuple with the Stability field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStability

`func (o *FeatureFlag) SetStability(v string)`

SetStability sets Stability field to given value.


### GetVersion

`func (o *FeatureFlag) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *FeatureFlag) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *FeatureFlag) SetVersion(v string)`

SetVersion sets Version field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


