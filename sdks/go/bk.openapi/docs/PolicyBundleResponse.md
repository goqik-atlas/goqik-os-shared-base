# PolicyBundleResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PolicyVersion** | **string** |  | 
**Region** | **string** |  | 
**Rules** | **map[string]interface{}** |  | 

## Methods

### NewPolicyBundleResponse

`func NewPolicyBundleResponse(policyVersion string, region string, rules map[string]interface{}, ) *PolicyBundleResponse`

NewPolicyBundleResponse instantiates a new PolicyBundleResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPolicyBundleResponseWithDefaults

`func NewPolicyBundleResponseWithDefaults() *PolicyBundleResponse`

NewPolicyBundleResponseWithDefaults instantiates a new PolicyBundleResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPolicyVersion

`func (o *PolicyBundleResponse) GetPolicyVersion() string`

GetPolicyVersion returns the PolicyVersion field if non-nil, zero value otherwise.

### GetPolicyVersionOk

`func (o *PolicyBundleResponse) GetPolicyVersionOk() (*string, bool)`

GetPolicyVersionOk returns a tuple with the PolicyVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPolicyVersion

`func (o *PolicyBundleResponse) SetPolicyVersion(v string)`

SetPolicyVersion sets PolicyVersion field to given value.


### GetRegion

`func (o *PolicyBundleResponse) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *PolicyBundleResponse) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *PolicyBundleResponse) SetRegion(v string)`

SetRegion sets Region field to given value.


### GetRules

`func (o *PolicyBundleResponse) GetRules() map[string]interface{}`

GetRules returns the Rules field if non-nil, zero value otherwise.

### GetRulesOk

`func (o *PolicyBundleResponse) GetRulesOk() (*map[string]interface{}, bool)`

GetRulesOk returns a tuple with the Rules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRules

`func (o *PolicyBundleResponse) SetRules(v map[string]interface{})`

SetRules sets Rules field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


