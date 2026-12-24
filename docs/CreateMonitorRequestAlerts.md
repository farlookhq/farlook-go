# CreateMonitorRequestAlerts

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Email** | Pointer to **string** | Verified workspace member address. | [optional]
**Slack** | Pointer to **string** | Slack incoming webhook URL. | [optional]
**Webhook** | Pointer to [**CreateMonitorRequestAlertsWebhook**](CreateMonitorRequestAlertsWebhook.md) |  | [optional]

## Methods

### NewCreateMonitorRequestAlerts

`func NewCreateMonitorRequestAlerts() *CreateMonitorRequestAlerts`

NewCreateMonitorRequestAlerts instantiates a new CreateMonitorRequestAlerts object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateMonitorRequestAlertsWithDefaults

`func NewCreateMonitorRequestAlertsWithDefaults() *CreateMonitorRequestAlerts`

NewCreateMonitorRequestAlertsWithDefaults instantiates a new CreateMonitorRequestAlerts object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmail

`func (o *CreateMonitorRequestAlerts) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *CreateMonitorRequestAlerts) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *CreateMonitorRequestAlerts) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *CreateMonitorRequestAlerts) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetSlack

`func (o *CreateMonitorRequestAlerts) GetSlack() string`

GetSlack returns the Slack field if non-nil, zero value otherwise.

### GetSlackOk

`func (o *CreateMonitorRequestAlerts) GetSlackOk() (*string, bool)`

GetSlackOk returns a tuple with the Slack field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlack

`func (o *CreateMonitorRequestAlerts) SetSlack(v string)`

SetSlack sets Slack field to given value.

### HasSlack

`func (o *CreateMonitorRequestAlerts) HasSlack() bool`

HasSlack returns a boolean if a field has been set.

### GetWebhook

`func (o *CreateMonitorRequestAlerts) GetWebhook() CreateMonitorRequestAlertsWebhook`

GetWebhook returns the Webhook field if non-nil, zero value otherwise.

### GetWebhookOk

`func (o *CreateMonitorRequestAlerts) GetWebhookOk() (*CreateMonitorRequestAlertsWebhook, bool)`

GetWebhookOk returns a tuple with the Webhook field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhook

`func (o *CreateMonitorRequestAlerts) SetWebhook(v CreateMonitorRequestAlertsWebhook)`

SetWebhook sets Webhook field to given value.

### HasWebhook

`func (o *CreateMonitorRequestAlerts) HasWebhook() bool`

HasWebhook returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
