# WebhookStatus200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attempts** | **int32** |  | 
**DeliveredAt** | **NullableString** |  | 
**FailedAt** | **NullableString** |  | 
**NextAttemptAt** | **string** |  | 

## Methods

### NewWebhookStatus200Response

`func NewWebhookStatus200Response(attempts int32, deliveredAt NullableString, failedAt NullableString, nextAttemptAt string, ) *WebhookStatus200Response`

NewWebhookStatus200Response instantiates a new WebhookStatus200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWebhookStatus200ResponseWithDefaults

`func NewWebhookStatus200ResponseWithDefaults() *WebhookStatus200Response`

NewWebhookStatus200ResponseWithDefaults instantiates a new WebhookStatus200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttempts

`func (o *WebhookStatus200Response) GetAttempts() int32`

GetAttempts returns the Attempts field if non-nil, zero value otherwise.

### GetAttemptsOk

`func (o *WebhookStatus200Response) GetAttemptsOk() (*int32, bool)`

GetAttemptsOk returns a tuple with the Attempts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttempts

`func (o *WebhookStatus200Response) SetAttempts(v int32)`

SetAttempts sets Attempts field to given value.


### GetDeliveredAt

`func (o *WebhookStatus200Response) GetDeliveredAt() string`

GetDeliveredAt returns the DeliveredAt field if non-nil, zero value otherwise.

### GetDeliveredAtOk

`func (o *WebhookStatus200Response) GetDeliveredAtOk() (*string, bool)`

GetDeliveredAtOk returns a tuple with the DeliveredAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeliveredAt

`func (o *WebhookStatus200Response) SetDeliveredAt(v string)`

SetDeliveredAt sets DeliveredAt field to given value.


### SetDeliveredAtNil

`func (o *WebhookStatus200Response) SetDeliveredAtNil(b bool)`

 SetDeliveredAtNil sets the value for DeliveredAt to be an explicit nil

### UnsetDeliveredAt
`func (o *WebhookStatus200Response) UnsetDeliveredAt()`

UnsetDeliveredAt ensures that no value is present for DeliveredAt, not even an explicit nil
### GetFailedAt

`func (o *WebhookStatus200Response) GetFailedAt() string`

GetFailedAt returns the FailedAt field if non-nil, zero value otherwise.

### GetFailedAtOk

`func (o *WebhookStatus200Response) GetFailedAtOk() (*string, bool)`

GetFailedAtOk returns a tuple with the FailedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailedAt

`func (o *WebhookStatus200Response) SetFailedAt(v string)`

SetFailedAt sets FailedAt field to given value.


### SetFailedAtNil

`func (o *WebhookStatus200Response) SetFailedAtNil(b bool)`

 SetFailedAtNil sets the value for FailedAt to be an explicit nil

### UnsetFailedAt
`func (o *WebhookStatus200Response) UnsetFailedAt()`

UnsetFailedAt ensures that no value is present for FailedAt, not even an explicit nil
### GetNextAttemptAt

`func (o *WebhookStatus200Response) GetNextAttemptAt() string`

GetNextAttemptAt returns the NextAttemptAt field if non-nil, zero value otherwise.

### GetNextAttemptAtOk

`func (o *WebhookStatus200Response) GetNextAttemptAtOk() (*string, bool)`

GetNextAttemptAtOk returns a tuple with the NextAttemptAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextAttemptAt

`func (o *WebhookStatus200Response) SetNextAttemptAt(v string)`

SetNextAttemptAt sets NextAttemptAt field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


