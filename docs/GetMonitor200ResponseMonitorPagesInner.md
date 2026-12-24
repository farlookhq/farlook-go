# GetMonitor200ResponseMonitorPagesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Url** | **string** | Public HTTP(S) page URL. Private/reserved addresses and embedded credentials are rejected. |
**CheckedAt** | **NullableString** |  |
**DueAt** | **string** |  |
**Failures** | **int32** |  |

## Methods

### NewGetMonitor200ResponseMonitorPagesInner

`func NewGetMonitor200ResponseMonitorPagesInner(url string, checkedAt NullableString, dueAt string, failures int32, ) *GetMonitor200ResponseMonitorPagesInner`

NewGetMonitor200ResponseMonitorPagesInner instantiates a new GetMonitor200ResponseMonitorPagesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetMonitor200ResponseMonitorPagesInnerWithDefaults

`func NewGetMonitor200ResponseMonitorPagesInnerWithDefaults() *GetMonitor200ResponseMonitorPagesInner`

NewGetMonitor200ResponseMonitorPagesInnerWithDefaults instantiates a new GetMonitor200ResponseMonitorPagesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrl

`func (o *GetMonitor200ResponseMonitorPagesInner) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *GetMonitor200ResponseMonitorPagesInner) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *GetMonitor200ResponseMonitorPagesInner) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetCheckedAt

`func (o *GetMonitor200ResponseMonitorPagesInner) GetCheckedAt() string`

GetCheckedAt returns the CheckedAt field if non-nil, zero value otherwise.

### GetCheckedAtOk

`func (o *GetMonitor200ResponseMonitorPagesInner) GetCheckedAtOk() (*string, bool)`

GetCheckedAtOk returns a tuple with the CheckedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckedAt

`func (o *GetMonitor200ResponseMonitorPagesInner) SetCheckedAt(v string)`

SetCheckedAt sets CheckedAt field to given value.


### SetCheckedAtNil

`func (o *GetMonitor200ResponseMonitorPagesInner) SetCheckedAtNil(b bool)`

 SetCheckedAtNil sets the value for CheckedAt to be an explicit nil

### UnsetCheckedAt
`func (o *GetMonitor200ResponseMonitorPagesInner) UnsetCheckedAt()`

UnsetCheckedAt ensures that no value is present for CheckedAt, not even an explicit nil
### GetDueAt

`func (o *GetMonitor200ResponseMonitorPagesInner) GetDueAt() string`

GetDueAt returns the DueAt field if non-nil, zero value otherwise.

### GetDueAtOk

`func (o *GetMonitor200ResponseMonitorPagesInner) GetDueAtOk() (*string, bool)`

GetDueAtOk returns a tuple with the DueAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDueAt

`func (o *GetMonitor200ResponseMonitorPagesInner) SetDueAt(v string)`

SetDueAt sets DueAt field to given value.


### GetFailures

`func (o *GetMonitor200ResponseMonitorPagesInner) GetFailures() int32`

GetFailures returns the Failures field if non-nil, zero value otherwise.

### GetFailuresOk

`func (o *GetMonitor200ResponseMonitorPagesInner) GetFailuresOk() (*int32, bool)`

GetFailuresOk returns a tuple with the Failures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailures

`func (o *GetMonitor200ResponseMonitorPagesInner) SetFailures(v int32)`

SetFailures sets Failures field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
