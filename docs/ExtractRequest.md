# ExtractRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Url** | **string** | Public HTTP(S) page URL. Private/reserved addresses and embedded credentials are rejected. | 
**Formats** | Pointer to **[]string** | Representations returned under content. HTML is sanitized main-content HTML, not the original page. | [optional] [default to ["markdown"]]
**IncludeRawHtml** | Pointer to **bool** | Also return the fetched, untrusted original HTML under raw_html. Never render it directly. | [optional] [default to false]
**Schema** | Pointer to **map[string]interface{}** | Optional bounded JSON Schema (object, arrays and primitive types; no external references). | [optional] 
**SnapshotAsOf** | Pointer to **string** | Latest archived version by YYYY-MM-DD at 00:00 UTC, or an exact UTC cutoff like 2025-01-01T12:00:00.000Z. No live fetch. | [optional]
**Summary** | Pointer to **map[string]interface{}** | Request a summary with true or an object. Optional bounded JSON Schema for structured results. | [optional]
**Highlights** | Pointer to **map[string]interface{}** | Request excerpts with true or an object. Set semantic to use AI. | [optional]

## Methods

### NewExtractRequest

`func NewExtractRequest(url string, ) *ExtractRequest`

NewExtractRequest instantiates a new ExtractRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewExtractRequestWithDefaults

`func NewExtractRequestWithDefaults() *ExtractRequest`

NewExtractRequestWithDefaults instantiates a new ExtractRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrl

`func (o *ExtractRequest) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *ExtractRequest) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *ExtractRequest) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetFormats

`func (o *ExtractRequest) GetFormats() []string`

GetFormats returns the Formats field if non-nil, zero value otherwise.

### GetFormatsOk

`func (o *ExtractRequest) GetFormatsOk() (*[]string, bool)`

GetFormatsOk returns a tuple with the Formats field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormats

`func (o *ExtractRequest) SetFormats(v []string)`

SetFormats sets Formats field to given value.

### HasFormats

`func (o *ExtractRequest) HasFormats() bool`

HasFormats returns a boolean if a field has been set.

### GetIncludeRawHtml

`func (o *ExtractRequest) GetIncludeRawHtml() bool`

GetIncludeRawHtml returns the IncludeRawHtml field if non-nil, zero value otherwise.

### GetIncludeRawHtmlOk

`func (o *ExtractRequest) GetIncludeRawHtmlOk() (*bool, bool)`

GetIncludeRawHtmlOk returns a tuple with the IncludeRawHtml field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeRawHtml

`func (o *ExtractRequest) SetIncludeRawHtml(v bool)`

SetIncludeRawHtml sets IncludeRawHtml field to given value.

### HasIncludeRawHtml

`func (o *ExtractRequest) HasIncludeRawHtml() bool`

HasIncludeRawHtml returns a boolean if a field has been set.

### GetSchema

`func (o *ExtractRequest) GetSchema() map[string]interface{}`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *ExtractRequest) GetSchemaOk() (*map[string]interface{}, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *ExtractRequest) SetSchema(v map[string]interface{})`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *ExtractRequest) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetSnapshotAsOf

`func (o *ExtractRequest) GetSnapshotAsOf() string`

GetSnapshotAsOf returns the SnapshotAsOf field if non-nil, zero value otherwise.

### GetSnapshotAsOfOk

`func (o *ExtractRequest) GetSnapshotAsOfOk() (*string, bool)`

GetSnapshotAsOfOk returns a tuple with the SnapshotAsOf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSnapshotAsOf

`func (o *ExtractRequest) SetSnapshotAsOf(v string)`

SetSnapshotAsOf sets SnapshotAsOf field to given value.

### HasSnapshotAsOf

`func (o *ExtractRequest) HasSnapshotAsOf() bool`

HasSnapshotAsOf returns a boolean if a field has been set.

### GetSummary

`func (o *ExtractRequest) GetSummary() map[string]interface{}`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *ExtractRequest) GetSummaryOk() (*map[string]interface{}, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *ExtractRequest) SetSummary(v map[string]interface{})`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *ExtractRequest) HasSummary() bool`

HasSummary returns a boolean if a field has been set.

### GetHighlights

`func (o *ExtractRequest) GetHighlights() map[string]interface{}`

GetHighlights returns the Highlights field if non-nil, zero value otherwise.

### GetHighlightsOk

`func (o *ExtractRequest) GetHighlightsOk() (*map[string]interface{}, bool)`

GetHighlightsOk returns a tuple with the Highlights field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHighlights

`func (o *ExtractRequest) SetHighlights(v map[string]interface{})`

SetHighlights sets Highlights field to given value.

### HasHighlights

`func (o *ExtractRequest) HasHighlights() bool`

HasHighlights returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


