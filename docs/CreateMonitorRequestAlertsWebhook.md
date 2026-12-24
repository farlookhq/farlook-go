# CreateMonitorRequestAlertsWebhook

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Url** | **string** | Public HTTPS endpoint. |
**Secret** | **string** | Random signing secret, 32-128 bytes. |

## Methods

### NewCreateMonitorRequestAlertsWebhook

`func NewCreateMonitorRequestAlertsWebhook(url string, secret string, ) *CreateMonitorRequestAlertsWebhook`

NewCreateMonitorRequestAlertsWebhook instantiates a new CreateMonitorRequestAlertsWebhook object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateMonitorRequestAlertsWebhookWithDefaults

`func NewCreateMonitorRequestAlertsWebhookWithDefaults() *CreateMonitorRequestAlertsWebhook`

NewCreateMonitorRequestAlertsWebhookWithDefaults instantiates a new CreateMonitorRequestAlertsWebhook object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrl

`func (o *CreateMonitorRequestAlertsWebhook) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *CreateMonitorRequestAlertsWebhook) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *CreateMonitorRequestAlertsWebhook) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetSecret

`func (o *CreateMonitorRequestAlertsWebhook) GetSecret() string`

GetSecret returns the Secret field if non-nil, zero value otherwise.

### GetSecretOk

`func (o *CreateMonitorRequestAlertsWebhook) GetSecretOk() (*string, bool)`

GetSecretOk returns a tuple with the Secret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecret

`func (o *CreateMonitorRequestAlertsWebhook) SetSecret(v string)`

SetSecret sets Secret field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
