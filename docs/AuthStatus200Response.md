# AuthStatus200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Authenticated** | **string** |  |
**Scopes** | **[]string** |  |
**KeyExpiresAt** | **NullableTime** |  |
**Credits** | **NullableInt32** |  |

## Methods

### NewAuthStatus200Response

`func NewAuthStatus200Response(authenticated string, scopes []string, keyExpiresAt NullableTime, credits NullableInt32, ) *AuthStatus200Response`

NewAuthStatus200Response instantiates a new AuthStatus200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAuthStatus200ResponseWithDefaults

`func NewAuthStatus200ResponseWithDefaults() *AuthStatus200Response`

NewAuthStatus200ResponseWithDefaults instantiates a new AuthStatus200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthenticated

`func (o *AuthStatus200Response) GetAuthenticated() string`

GetAuthenticated returns the Authenticated field if non-nil, zero value otherwise.

### GetAuthenticatedOk

`func (o *AuthStatus200Response) GetAuthenticatedOk() (*string, bool)`

GetAuthenticatedOk returns a tuple with the Authenticated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthenticated

`func (o *AuthStatus200Response) SetAuthenticated(v string)`

SetAuthenticated sets Authenticated field to given value.


### GetScopes

`func (o *AuthStatus200Response) GetScopes() []string`

GetScopes returns the Scopes field if non-nil, zero value otherwise.

### GetScopesOk

`func (o *AuthStatus200Response) GetScopesOk() (*[]string, bool)`

GetScopesOk returns a tuple with the Scopes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopes

`func (o *AuthStatus200Response) SetScopes(v []string)`

SetScopes sets Scopes field to given value.


### GetKeyExpiresAt

`func (o *AuthStatus200Response) GetKeyExpiresAt() time.Time`

GetKeyExpiresAt returns the KeyExpiresAt field if non-nil, zero value otherwise.

### GetKeyExpiresAtOk

`func (o *AuthStatus200Response) GetKeyExpiresAtOk() (*time.Time, bool)`

GetKeyExpiresAtOk returns a tuple with the KeyExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyExpiresAt

`func (o *AuthStatus200Response) SetKeyExpiresAt(v time.Time)`

SetKeyExpiresAt sets KeyExpiresAt field to given value.


### SetKeyExpiresAtNil

`func (o *AuthStatus200Response) SetKeyExpiresAtNil(b bool)`

 SetKeyExpiresAtNil sets the value for KeyExpiresAt to be an explicit nil

### UnsetKeyExpiresAt
`func (o *AuthStatus200Response) UnsetKeyExpiresAt()`

UnsetKeyExpiresAt ensures that no value is present for KeyExpiresAt, not even an explicit nil
### GetCredits

`func (o *AuthStatus200Response) GetCredits() int32`

GetCredits returns the Credits field if non-nil, zero value otherwise.

### GetCreditsOk

`func (o *AuthStatus200Response) GetCreditsOk() (*int32, bool)`

GetCreditsOk returns a tuple with the Credits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredits

`func (o *AuthStatus200Response) SetCredits(v int32)`

SetCredits sets Credits field to given value.


### SetCreditsNil

`func (o *AuthStatus200Response) SetCreditsNil(b bool)`

 SetCreditsNil sets the value for Credits to be an explicit nil

### UnsetCredits
`func (o *AuthStatus200Response) UnsetCredits()`

UnsetCredits ensures that no value is present for Credits, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
