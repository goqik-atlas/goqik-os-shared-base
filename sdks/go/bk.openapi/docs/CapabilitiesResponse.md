# CapabilitiesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AbiVersion** | **string** |  | 
**Region** | **string** |  | 
**TenantId** | **string** |  | 
**Features** | [**CapabilitiesResponseFeatures**](CapabilitiesResponseFeatures.md) |  | 

## Methods

### NewCapabilitiesResponse

`func NewCapabilitiesResponse(abiVersion string, region string, tenantId string, features CapabilitiesResponseFeatures, ) *CapabilitiesResponse`

NewCapabilitiesResponse instantiates a new CapabilitiesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCapabilitiesResponseWithDefaults

`func NewCapabilitiesResponseWithDefaults() *CapabilitiesResponse`

NewCapabilitiesResponseWithDefaults instantiates a new CapabilitiesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAbiVersion

`func (o *CapabilitiesResponse) GetAbiVersion() string`

GetAbiVersion returns the AbiVersion field if non-nil, zero value otherwise.

### GetAbiVersionOk

`func (o *CapabilitiesResponse) GetAbiVersionOk() (*string, bool)`

GetAbiVersionOk returns a tuple with the AbiVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAbiVersion

`func (o *CapabilitiesResponse) SetAbiVersion(v string)`

SetAbiVersion sets AbiVersion field to given value.


### GetRegion

`func (o *CapabilitiesResponse) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *CapabilitiesResponse) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *CapabilitiesResponse) SetRegion(v string)`

SetRegion sets Region field to given value.


### GetTenantId

`func (o *CapabilitiesResponse) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *CapabilitiesResponse) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *CapabilitiesResponse) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.


### GetFeatures

`func (o *CapabilitiesResponse) GetFeatures() CapabilitiesResponseFeatures`

GetFeatures returns the Features field if non-nil, zero value otherwise.

### GetFeaturesOk

`func (o *CapabilitiesResponse) GetFeaturesOk() (*CapabilitiesResponseFeatures, bool)`

GetFeaturesOk returns a tuple with the Features field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFeatures

`func (o *CapabilitiesResponse) SetFeatures(v CapabilitiesResponseFeatures)`

SetFeatures sets Features field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


