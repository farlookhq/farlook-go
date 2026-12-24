# CreateMonitorRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Url** | **string** | Public HTTP(S) page URL. Private/reserved addresses and embedded credentials are rejected. |
**IntervalSeconds** | Pointer to **int32** |  | [optional] [default to 3600]
**MaxPages** | Pointer to **int32** | Include the starting URL. Set above 1 to discover same-origin links. | [optional] [default to 1]
**Alerts** | Pointer to [**CreateMonitorRequestAlerts**](CreateMonitorRequestAlerts.md) |  | [optional]

## Methods

### NewCreateMonitorRequest

`func NewCreateMonitorRequest(url string, ) *CreateMonitorRequest`

NewCreateMonitorRequest instantiates a new CreateMonitorRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateMonitorRequestWithDefaults

`func NewCreateMonitorRequestWithDefaults() *CreateMonitorRequest`

NewCreateMonitorRequestWithDefaults instantiates a new CreateMonitorRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrl

`func (o *CreateMonitorRequest) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *CreateMonitorRequest) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *CreateMonitorRequest) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetIntervalSeconds

`func (o *CreateMonitorRequest) GetIntervalSeconds() int32`

GetIntervalSeconds returns the IntervalSeconds field if non-nil, zero value otherwise.

### GetIntervalSecondsOk

`func (o *CreateMonitorRequest) GetIntervalSecondsOk() (*int32, bool)`

GetIntervalSecondsOk returns a tuple with the IntervalSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntervalSeconds

`func (o *CreateMonitorRequest) SetIntervalSeconds(v int32)`

SetIntervalSeconds sets IntervalSeconds field to given value.

### HasIntervalSeconds

`func (o *CreateMonitorRequest) HasIntervalSeconds() bool`

HasIntervalSeconds returns a boolean if a field has been set.

### GetMaxPages

`func (o *CreateMonitorRequest) GetMaxPages() int32`

GetMaxPages returns the MaxPages field if non-nil, zero value otherwise.

### GetMaxPagesOk

`func (o *CreateMonitorRequest) GetMaxPagesOk() (*int32, bool)`

GetMaxPagesOk returns a tuple with the MaxPages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxPages

`func (o *CreateMonitorRequest) SetMaxPages(v int32)`

SetMaxPages sets MaxPages field to given value.

### HasMaxPages

`func (o *CreateMonitorRequest) HasMaxPages() bool`

HasMaxPages returns a boolean if a field has been set.

### GetAlerts

`func (o *CreateMonitorRequest) GetAlerts() CreateMonitorRequestAlerts`

GetAlerts returns the Alerts field if non-nil, zero value otherwise.

### GetAlertsOk

`func (o *CreateMonitorRequest) GetAlertsOk() (*CreateMonitorRequestAlerts, bool)`

GetAlertsOk returns a tuple with the Alerts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlerts

`func (o *CreateMonitorRequest) SetAlerts(v CreateMonitorRequestAlerts)`

SetAlerts sets Alerts field to given value.

### HasAlerts

`func (o *CreateMonitorRequest) HasAlerts() bool`

HasAlerts returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
