# Monitors200ResponseMonitorsInner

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

## Methods

### NewMonitors200ResponseMonitorsInner

`func NewMonitors200ResponseMonitorsInner(id string, url string, intervalSeconds int32, maxPages int32, channels []string, status string, checkedAt NullableString, nextCheckAt string, failures int32, lastChange map[string]interface{}, ) *Monitors200ResponseMonitorsInner`

NewMonitors200ResponseMonitorsInner instantiates a new Monitors200ResponseMonitorsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitors200ResponseMonitorsInnerWithDefaults

`func NewMonitors200ResponseMonitorsInnerWithDefaults() *Monitors200ResponseMonitorsInner`

NewMonitors200ResponseMonitorsInnerWithDefaults instantiates a new Monitors200ResponseMonitorsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Monitors200ResponseMonitorsInner) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Monitors200ResponseMonitorsInner) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Monitors200ResponseMonitorsInner) SetId(v string)`

SetId sets Id field to given value.


### GetUrl

`func (o *Monitors200ResponseMonitorsInner) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *Monitors200ResponseMonitorsInner) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *Monitors200ResponseMonitorsInner) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetIntervalSeconds

`func (o *Monitors200ResponseMonitorsInner) GetIntervalSeconds() int32`

GetIntervalSeconds returns the IntervalSeconds field if non-nil, zero value otherwise.

### GetIntervalSecondsOk

`func (o *Monitors200ResponseMonitorsInner) GetIntervalSecondsOk() (*int32, bool)`

GetIntervalSecondsOk returns a tuple with the IntervalSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntervalSeconds

`func (o *Monitors200ResponseMonitorsInner) SetIntervalSeconds(v int32)`

SetIntervalSeconds sets IntervalSeconds field to given value.


### GetMaxPages

`func (o *Monitors200ResponseMonitorsInner) GetMaxPages() int32`

GetMaxPages returns the MaxPages field if non-nil, zero value otherwise.

### GetMaxPagesOk

`func (o *Monitors200ResponseMonitorsInner) GetMaxPagesOk() (*int32, bool)`

GetMaxPagesOk returns a tuple with the MaxPages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxPages

`func (o *Monitors200ResponseMonitorsInner) SetMaxPages(v int32)`

SetMaxPages sets MaxPages field to given value.


### GetChannels

`func (o *Monitors200ResponseMonitorsInner) GetChannels() []string`

GetChannels returns the Channels field if non-nil, zero value otherwise.

### GetChannelsOk

`func (o *Monitors200ResponseMonitorsInner) GetChannelsOk() (*[]string, bool)`

GetChannelsOk returns a tuple with the Channels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannels

`func (o *Monitors200ResponseMonitorsInner) SetChannels(v []string)`

SetChannels sets Channels field to given value.


### GetStatus

`func (o *Monitors200ResponseMonitorsInner) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *Monitors200ResponseMonitorsInner) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *Monitors200ResponseMonitorsInner) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetCheckedAt

`func (o *Monitors200ResponseMonitorsInner) GetCheckedAt() string`

GetCheckedAt returns the CheckedAt field if non-nil, zero value otherwise.

### GetCheckedAtOk

`func (o *Monitors200ResponseMonitorsInner) GetCheckedAtOk() (*string, bool)`

GetCheckedAtOk returns a tuple with the CheckedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckedAt

`func (o *Monitors200ResponseMonitorsInner) SetCheckedAt(v string)`

SetCheckedAt sets CheckedAt field to given value.


### SetCheckedAtNil

`func (o *Monitors200ResponseMonitorsInner) SetCheckedAtNil(b bool)`

 SetCheckedAtNil sets the value for CheckedAt to be an explicit nil

### UnsetCheckedAt
`func (o *Monitors200ResponseMonitorsInner) UnsetCheckedAt()`

UnsetCheckedAt ensures that no value is present for CheckedAt, not even an explicit nil
### GetNextCheckAt

`func (o *Monitors200ResponseMonitorsInner) GetNextCheckAt() string`

GetNextCheckAt returns the NextCheckAt field if non-nil, zero value otherwise.

### GetNextCheckAtOk

`func (o *Monitors200ResponseMonitorsInner) GetNextCheckAtOk() (*string, bool)`

GetNextCheckAtOk returns a tuple with the NextCheckAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextCheckAt

`func (o *Monitors200ResponseMonitorsInner) SetNextCheckAt(v string)`

SetNextCheckAt sets NextCheckAt field to given value.


### GetFailures

`func (o *Monitors200ResponseMonitorsInner) GetFailures() int32`

GetFailures returns the Failures field if non-nil, zero value otherwise.

### GetFailuresOk

`func (o *Monitors200ResponseMonitorsInner) GetFailuresOk() (*int32, bool)`

GetFailuresOk returns a tuple with the Failures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailures

`func (o *Monitors200ResponseMonitorsInner) SetFailures(v int32)`

SetFailures sets Failures field to given value.


### GetLastChange

`func (o *Monitors200ResponseMonitorsInner) GetLastChange() map[string]interface{}`

GetLastChange returns the LastChange field if non-nil, zero value otherwise.

### GetLastChangeOk

`func (o *Monitors200ResponseMonitorsInner) GetLastChangeOk() (*map[string]interface{}, bool)`

GetLastChangeOk returns a tuple with the LastChange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastChange

`func (o *Monitors200ResponseMonitorsInner) SetLastChange(v map[string]interface{})`

SetLastChange sets LastChange field to given value.


### SetLastChangeNil

`func (o *Monitors200ResponseMonitorsInner) SetLastChangeNil(b bool)`

 SetLastChangeNil sets the value for LastChange to be an explicit nil

### UnsetLastChange
`func (o *Monitors200ResponseMonitorsInner) UnsetLastChange()`

UnsetLastChange ensures that no value is present for LastChange, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
