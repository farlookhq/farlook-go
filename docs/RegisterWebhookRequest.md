# RegisterWebhookRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Url** | **string** | Public HTTP(S) page URL. Private/reserved addresses and embedded credentials are rejected. | 
**Secret** | **string** |  | 

## Methods

### NewRegisterWebhookRequest

`func NewRegisterWebhookRequest(url string, secret string, ) *RegisterWebhookRequest`

NewRegisterWebhookRequest instantiates a new RegisterWebhookRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRegisterWebhookRequestWithDefaults

`func NewRegisterWebhookRequestWithDefaults() *RegisterWebhookRequest`

NewRegisterWebhookRequestWithDefaults instantiates a new RegisterWebhookRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrl

`func (o *RegisterWebhookRequest) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *RegisterWebhookRequest) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *RegisterWebhookRequest) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetSecret

`func (o *RegisterWebhookRequest) GetSecret() string`

GetSecret returns the Secret field if non-nil, zero value otherwise.

### GetSecretOk

`func (o *RegisterWebhookRequest) GetSecretOk() (*string, bool)`

GetSecretOk returns a tuple with the Secret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecret

`func (o *RegisterWebhookRequest) SetSecret(v string)`

SetSecret sets Secret field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


