# Usage200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credits** | **int32** |  | 
**Currency** | **string** |  | 
**UsdBalanceCents** | **int32** |  | 
**Plan** | **string** |  | 

## Methods

### NewUsage200Response

`func NewUsage200Response(credits int32, currency string, usdBalanceCents int32, plan string, ) *Usage200Response`

NewUsage200Response instantiates a new Usage200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUsage200ResponseWithDefaults

`func NewUsage200ResponseWithDefaults() *Usage200Response`

NewUsage200ResponseWithDefaults instantiates a new Usage200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredits

`func (o *Usage200Response) GetCredits() int32`

GetCredits returns the Credits field if non-nil, zero value otherwise.

### GetCreditsOk

`func (o *Usage200Response) GetCreditsOk() (*int32, bool)`

GetCreditsOk returns a tuple with the Credits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredits

`func (o *Usage200Response) SetCredits(v int32)`

SetCredits sets Credits field to given value.


### GetCurrency

`func (o *Usage200Response) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *Usage200Response) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *Usage200Response) SetCurrency(v string)`

SetCurrency sets Currency field to given value.


### GetUsdBalanceCents

`func (o *Usage200Response) GetUsdBalanceCents() int32`

GetUsdBalanceCents returns the UsdBalanceCents field if non-nil, zero value otherwise.

### GetUsdBalanceCentsOk

`func (o *Usage200Response) GetUsdBalanceCentsOk() (*int32, bool)`

GetUsdBalanceCentsOk returns a tuple with the UsdBalanceCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsdBalanceCents

`func (o *Usage200Response) SetUsdBalanceCents(v int32)`

SetUsdBalanceCents sets UsdBalanceCents field to given value.


### GetPlan

`func (o *Usage200Response) GetPlan() string`

GetPlan returns the Plan field if non-nil, zero value otherwise.

### GetPlanOk

`func (o *Usage200Response) GetPlanOk() (*string, bool)`

GetPlanOk returns a tuple with the Plan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlan

`func (o *Usage200Response) SetPlan(v string)`

SetPlan sets Plan field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


