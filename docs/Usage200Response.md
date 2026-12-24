# Usage200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credits** | **int32** |  | 
**Currency** | **string** |  | 
**UsdBalanceCents** | **int32** |  | 
**Plan** | **string** |  | 
**KeyExpiresAt** | **NullableTime** |  |
**KeyCreditLimit** | **NullableInt32** | Lifetime credit limit, or null for unlimited keys. |
**KeyCreditsUsed** | **NullableInt32** | Includes pending reservations. Null for unlimited keys. |

## Methods

### NewUsage200Response

`func NewUsage200Response(credits int32, currency string, usdBalanceCents int32, plan string, keyExpiresAt NullableTime, keyCreditLimit NullableInt32, keyCreditsUsed NullableInt32, ) *Usage200Response`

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


### GetKeyExpiresAt

`func (o *Usage200Response) GetKeyExpiresAt() time.Time`

GetKeyExpiresAt returns the KeyExpiresAt field if non-nil, zero value otherwise.

### GetKeyExpiresAtOk

`func (o *Usage200Response) GetKeyExpiresAtOk() (*time.Time, bool)`

GetKeyExpiresAtOk returns a tuple with the KeyExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyExpiresAt

`func (o *Usage200Response) SetKeyExpiresAt(v time.Time)`

SetKeyExpiresAt sets KeyExpiresAt field to given value.


### SetKeyExpiresAtNil

`func (o *Usage200Response) SetKeyExpiresAtNil(b bool)`

 SetKeyExpiresAtNil sets the value for KeyExpiresAt to be an explicit nil

### UnsetKeyExpiresAt
`func (o *Usage200Response) UnsetKeyExpiresAt()`

UnsetKeyExpiresAt ensures that no value is present for KeyExpiresAt, not even an explicit nil
### GetKeyCreditLimit

`func (o *Usage200Response) GetKeyCreditLimit() int32`

GetKeyCreditLimit returns the KeyCreditLimit field if non-nil, zero value otherwise.

### GetKeyCreditLimitOk

`func (o *Usage200Response) GetKeyCreditLimitOk() (*int32, bool)`

GetKeyCreditLimitOk returns a tuple with the KeyCreditLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyCreditLimit

`func (o *Usage200Response) SetKeyCreditLimit(v int32)`

SetKeyCreditLimit sets KeyCreditLimit field to given value.


### SetKeyCreditLimitNil

`func (o *Usage200Response) SetKeyCreditLimitNil(b bool)`

 SetKeyCreditLimitNil sets the value for KeyCreditLimit to be an explicit nil

### UnsetKeyCreditLimit
`func (o *Usage200Response) UnsetKeyCreditLimit()`

UnsetKeyCreditLimit ensures that no value is present for KeyCreditLimit, not even an explicit nil
### GetKeyCreditsUsed

`func (o *Usage200Response) GetKeyCreditsUsed() int32`

GetKeyCreditsUsed returns the KeyCreditsUsed field if non-nil, zero value otherwise.

### GetKeyCreditsUsedOk

`func (o *Usage200Response) GetKeyCreditsUsedOk() (*int32, bool)`

GetKeyCreditsUsedOk returns a tuple with the KeyCreditsUsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyCreditsUsed

`func (o *Usage200Response) SetKeyCreditsUsed(v int32)`

SetKeyCreditsUsed sets KeyCreditsUsed field to given value.


### SetKeyCreditsUsedNil

`func (o *Usage200Response) SetKeyCreditsUsedNil(b bool)`

 SetKeyCreditsUsedNil sets the value for KeyCreditsUsed to be an explicit nil

### UnsetKeyCreditsUsed
`func (o *Usage200Response) UnsetKeyCreditsUsed()`

UnsetKeyCreditsUsed ensures that no value is present for KeyCreditsUsed, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


