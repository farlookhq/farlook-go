# GetMonitor200ResponseMonitor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  |
**Url** | **string** | Public HTTP(S) page URL. Private/reserved addresses and embedded credentials are rejected. |
**IntervalSeconds** | **int32** |  | [default to 3600]
**MaxPages** | **int32** | Include the starting URL. Set above 1 to discover same-origin links. | [default to 1]
**Channels** | **[]string** |  |
**Status** | **string** |  |
**CheckedAt** | **NullableString** |  |
**NextCheckAt** | **string** |  |
**Failures** | **int32** |  |
**LastChange** | **map[string]interface{}** |  |
**Pages** | Pointer to [**[]GetMonitor200ResponseMonitorPagesInner**](GetMonitor200ResponseMonitorPagesInner.md) | Included for site monitors. | [optional]

## Methods

### NewGetMonitor200ResponseMonitor

`func NewGetMonitor200ResponseMonitor(id string, url string, intervalSeconds int32, maxPages int32, channels []string, status string, checkedAt NullableString, nextCheckAt string, failures int32, lastChange map[string]interface{}, ) *GetMonitor200ResponseMonitor`

NewGetMonitor200ResponseMonitor instantiates a new GetMonitor200ResponseMonitor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetMonitor200ResponseMonitorWithDefaults

`func NewGetMonitor200ResponseMonitorWithDefaults() *GetMonitor200ResponseMonitor`

NewGetMonitor200ResponseMonitorWithDefaults instantiates a new GetMonitor200ResponseMonitor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *GetMonitor200ResponseMonitor) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *GetMonitor200ResponseMonitor) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *GetMonitor200ResponseMonitor) SetId(v string)`

SetId sets Id field to given value.


### GetUrl

`func (o *GetMonitor200ResponseMonitor) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *GetMonitor200ResponseMonitor) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *GetMonitor200ResponseMonitor) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetIntervalSeconds

`func (o *GetMonitor200ResponseMonitor) GetIntervalSeconds() int32`

GetIntervalSeconds returns the IntervalSeconds field if non-nil, zero value otherwise.

### GetIntervalSecondsOk

`func (o *GetMonitor200ResponseMonitor) GetIntervalSecondsOk() (*int32, bool)`

GetIntervalSecondsOk returns a tuple with the IntervalSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntervalSeconds

`func (o *GetMonitor200ResponseMonitor) SetIntervalSeconds(v int32)`

SetIntervalSeconds sets IntervalSeconds field to given value.


### GetMaxPages

`func (o *GetMonitor200ResponseMonitor) GetMaxPages() int32`

GetMaxPages returns the MaxPages field if non-nil, zero value otherwise.

### GetMaxPagesOk

`func (o *GetMonitor200ResponseMonitor) GetMaxPagesOk() (*int32, bool)`

GetMaxPagesOk returns a tuple with the MaxPages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxPages

`func (o *GetMonitor200ResponseMonitor) SetMaxPages(v int32)`

SetMaxPages sets MaxPages field to given value.


### GetChannels

`func (o *GetMonitor200ResponseMonitor) GetChannels() []string`

GetChannels returns the Channels field if non-nil, zero value otherwise.

### GetChannelsOk

`func (o *GetMonitor200ResponseMonitor) GetChannelsOk() (*[]string, bool)`

GetChannelsOk returns a tuple with the Channels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannels

`func (o *GetMonitor200ResponseMonitor) SetChannels(v []string)`

SetChannels sets Channels field to given value.


### GetStatus

`func (o *GetMonitor200ResponseMonitor) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GetMonitor200ResponseMonitor) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GetMonitor200ResponseMonitor) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetCheckedAt

`func (o *GetMonitor200ResponseMonitor) GetCheckedAt() string`

GetCheckedAt returns the CheckedAt field if non-nil, zero value otherwise.

### GetCheckedAtOk

`func (o *GetMonitor200ResponseMonitor) GetCheckedAtOk() (*string, bool)`

GetCheckedAtOk returns a tuple with the CheckedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckedAt

`func (o *GetMonitor200ResponseMonitor) SetCheckedAt(v string)`

SetCheckedAt sets CheckedAt field to given value.


### SetCheckedAtNil

`func (o *GetMonitor200ResponseMonitor) SetCheckedAtNil(b bool)`

 SetCheckedAtNil sets the value for CheckedAt to be an explicit nil

### UnsetCheckedAt
`func (o *GetMonitor200ResponseMonitor) UnsetCheckedAt()`

UnsetCheckedAt ensures that no value is present for CheckedAt, not even an explicit nil
### GetNextCheckAt

`func (o *GetMonitor200ResponseMonitor) GetNextCheckAt() string`

GetNextCheckAt returns the NextCheckAt field if non-nil, zero value otherwise.

### GetNextCheckAtOk

`func (o *GetMonitor200ResponseMonitor) GetNextCheckAtOk() (*string, bool)`

GetNextCheckAtOk returns a tuple with the NextCheckAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextCheckAt

`func (o *GetMonitor200ResponseMonitor) SetNextCheckAt(v string)`

SetNextCheckAt sets NextCheckAt field to given value.


### GetFailures

`func (o *GetMonitor200ResponseMonitor) GetFailures() int32`

GetFailures returns the Failures field if non-nil, zero value otherwise.

### GetFailuresOk

`func (o *GetMonitor200ResponseMonitor) GetFailuresOk() (*int32, bool)`

GetFailuresOk returns a tuple with the Failures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailures

`func (o *GetMonitor200ResponseMonitor) SetFailures(v int32)`

SetFailures sets Failures field to given value.


### GetLastChange

`func (o *GetMonitor200ResponseMonitor) GetLastChange() map[string]interface{}`

GetLastChange returns the LastChange field if non-nil, zero value otherwise.

### GetLastChangeOk

`func (o *GetMonitor200ResponseMonitor) GetLastChangeOk() (*map[string]interface{}, bool)`

GetLastChangeOk returns a tuple with the LastChange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastChange

`func (o *GetMonitor200ResponseMonitor) SetLastChange(v map[string]interface{})`

SetLastChange sets LastChange field to given value.


### SetLastChangeNil

`func (o *GetMonitor200ResponseMonitor) SetLastChangeNil(b bool)`

 SetLastChangeNil sets the value for LastChange to be an explicit nil

### UnsetLastChange
`func (o *GetMonitor200ResponseMonitor) UnsetLastChange()`

UnsetLastChange ensures that no value is present for LastChange, not even an explicit nil
### GetPages

`func (o *GetMonitor200ResponseMonitor) GetPages() []GetMonitor200ResponseMonitorPagesInner`

GetPages returns the Pages field if non-nil, zero value otherwise.

### GetPagesOk

`func (o *GetMonitor200ResponseMonitor) GetPagesOk() (*[]GetMonitor200ResponseMonitorPagesInner, bool)`

GetPagesOk returns a tuple with the Pages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPages

`func (o *GetMonitor200ResponseMonitor) SetPages(v []GetMonitor200ResponseMonitorPagesInner)`

SetPages sets Pages field to given value.

### HasPages

`func (o *GetMonitor200ResponseMonitor) HasPages() bool`

HasPages returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
