# RewindRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Url** | **string** | Public HTTP(S) page URL. Private/reserved addresses and embedded credentials are rejected. |
**CompareAsOf** | Pointer to **string** | Latest archived version by YYYY-MM-DD at 00:00 UTC, or an exact UTC cutoff like 2025-01-01T12:00:00.000Z. No live fetch. | [optional]
**Formats** | Pointer to **[]string** |  | [optional]
**SnapshotAsOf** | Pointer to **string** | Latest archived version by YYYY-MM-DD at 00:00 UTC, or an exact UTC cutoff like 2025-01-01T12:00:00.000Z. No live fetch. | [optional]
**Summary** | Pointer to **map[string]interface{}** | Request a summary with true or an object. Optional bounded JSON Schema for structured results. | [optional]
**Highlights** | Pointer to **map[string]interface{}** | Request excerpts with true or an object. Set semantic to use AI. | [optional]

## Methods

### NewRewindRequest

`func NewRewindRequest(url string, ) *RewindRequest`

NewRewindRequest instantiates a new RewindRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRewindRequestWithDefaults

`func NewRewindRequestWithDefaults() *RewindRequest`

NewRewindRequestWithDefaults instantiates a new RewindRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrl

`func (o *RewindRequest) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *RewindRequest) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *RewindRequest) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetCompareAsOf

`func (o *RewindRequest) GetCompareAsOf() string`

GetCompareAsOf returns the CompareAsOf field if non-nil, zero value otherwise.

### GetCompareAsOfOk

`func (o *RewindRequest) GetCompareAsOfOk() (*string, bool)`

GetCompareAsOfOk returns a tuple with the CompareAsOf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompareAsOf

`func (o *RewindRequest) SetCompareAsOf(v string)`

SetCompareAsOf sets CompareAsOf field to given value.

### HasCompareAsOf

`func (o *RewindRequest) HasCompareAsOf() bool`

HasCompareAsOf returns a boolean if a field has been set.

### GetFormats

`func (o *RewindRequest) GetFormats() []string`

GetFormats returns the Formats field if non-nil, zero value otherwise.

### GetFormatsOk

`func (o *RewindRequest) GetFormatsOk() (*[]string, bool)`

GetFormatsOk returns a tuple with the Formats field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormats

`func (o *RewindRequest) SetFormats(v []string)`

SetFormats sets Formats field to given value.

### HasFormats

`func (o *RewindRequest) HasFormats() bool`

HasFormats returns a boolean if a field has been set.

### GetSnapshotAsOf

`func (o *RewindRequest) GetSnapshotAsOf() string`

GetSnapshotAsOf returns the SnapshotAsOf field if non-nil, zero value otherwise.

### GetSnapshotAsOfOk

`func (o *RewindRequest) GetSnapshotAsOfOk() (*string, bool)`

GetSnapshotAsOfOk returns a tuple with the SnapshotAsOf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSnapshotAsOf

`func (o *RewindRequest) SetSnapshotAsOf(v string)`

SetSnapshotAsOf sets SnapshotAsOf field to given value.

### HasSnapshotAsOf

`func (o *RewindRequest) HasSnapshotAsOf() bool`

HasSnapshotAsOf returns a boolean if a field has been set.

### GetSummary

`func (o *RewindRequest) GetSummary() map[string]interface{}`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *RewindRequest) GetSummaryOk() (*map[string]interface{}, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *RewindRequest) SetSummary(v map[string]interface{})`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *RewindRequest) HasSummary() bool`

HasSummary returns a boolean if a field has been set.

### GetHighlights

`func (o *RewindRequest) GetHighlights() map[string]interface{}`

GetHighlights returns the Highlights field if non-nil, zero value otherwise.

### GetHighlightsOk

`func (o *RewindRequest) GetHighlightsOk() (*map[string]interface{}, bool)`

GetHighlightsOk returns a tuple with the Highlights field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHighlights

`func (o *RewindRequest) SetHighlights(v map[string]interface{})`

SetHighlights sets Highlights field to given value.

### HasHighlights

`func (o *RewindRequest) HasHighlights() bool`

HasHighlights returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
