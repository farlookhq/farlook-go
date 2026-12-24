# ContentsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Ids** | **[]string** |  |
**Text** | Pointer to **bool** |  | [optional] [default to true]
**SnapshotAsOf** | **string** | Latest archived version by YYYY-MM-DD at 00:00 UTC, or an exact UTC cutoff like 2025-01-01T12:00:00.000Z. No live fetch. |
**Summary** | Pointer to **map[string]interface{}** | Request a summary with true or an object. Optional bounded JSON Schema for structured results. | [optional]
**Highlights** | Pointer to **map[string]interface{}** | Request excerpts with true or an object. Set semantic to use AI. | [optional]

## Methods

### NewContentsRequest

`func NewContentsRequest(ids []string, snapshotAsOf string, ) *ContentsRequest`

NewContentsRequest instantiates a new ContentsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContentsRequestWithDefaults

`func NewContentsRequestWithDefaults() *ContentsRequest`

NewContentsRequestWithDefaults instantiates a new ContentsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIds

`func (o *ContentsRequest) GetIds() []string`

GetIds returns the Ids field if non-nil, zero value otherwise.

### GetIdsOk

`func (o *ContentsRequest) GetIdsOk() (*[]string, bool)`

GetIdsOk returns a tuple with the Ids field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIds

`func (o *ContentsRequest) SetIds(v []string)`

SetIds sets Ids field to given value.


### GetText

`func (o *ContentsRequest) GetText() bool`

GetText returns the Text field if non-nil, zero value otherwise.

### GetTextOk

`func (o *ContentsRequest) GetTextOk() (*bool, bool)`

GetTextOk returns a tuple with the Text field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetText

`func (o *ContentsRequest) SetText(v bool)`

SetText sets Text field to given value.

### HasText

`func (o *ContentsRequest) HasText() bool`

HasText returns a boolean if a field has been set.

### GetSnapshotAsOf

`func (o *ContentsRequest) GetSnapshotAsOf() string`

GetSnapshotAsOf returns the SnapshotAsOf field if non-nil, zero value otherwise.

### GetSnapshotAsOfOk

`func (o *ContentsRequest) GetSnapshotAsOfOk() (*string, bool)`

GetSnapshotAsOfOk returns a tuple with the SnapshotAsOf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSnapshotAsOf

`func (o *ContentsRequest) SetSnapshotAsOf(v string)`

SetSnapshotAsOf sets SnapshotAsOf field to given value.


### GetSummary

`func (o *ContentsRequest) GetSummary() map[string]interface{}`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *ContentsRequest) GetSummaryOk() (*map[string]interface{}, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *ContentsRequest) SetSummary(v map[string]interface{})`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *ContentsRequest) HasSummary() bool`

HasSummary returns a boolean if a field has been set.

### GetHighlights

`func (o *ContentsRequest) GetHighlights() map[string]interface{}`

GetHighlights returns the Highlights field if non-nil, zero value otherwise.

### GetHighlightsOk

`func (o *ContentsRequest) GetHighlightsOk() (*map[string]interface{}, bool)`

GetHighlightsOk returns a tuple with the Highlights field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHighlights

`func (o *ContentsRequest) SetHighlights(v map[string]interface{})`

SetHighlights sets Highlights field to given value.

### HasHighlights

`func (o *ContentsRequest) HasHighlights() bool`

HasHighlights returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
