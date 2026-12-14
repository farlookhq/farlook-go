# SearchRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Query** | **string** | Nonempty search query. | 
**SearchDepth** | Pointer to **string** |  | [optional] [default to "basic"]
**MaxResults** | Pointer to **int32** | Maximum number of results. | [optional] [default to 10]
**Formats** | Pointer to **[]string** | Representations returned under content. HTML is sanitized main-content HTML, not the original page. | [optional] [default to ["markdown"]]

## Methods

### NewSearchRequest

`func NewSearchRequest(query string, ) *SearchRequest`

NewSearchRequest instantiates a new SearchRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchRequestWithDefaults

`func NewSearchRequestWithDefaults() *SearchRequest`

NewSearchRequestWithDefaults instantiates a new SearchRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetQuery

`func (o *SearchRequest) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *SearchRequest) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *SearchRequest) SetQuery(v string)`

SetQuery sets Query field to given value.


### GetSearchDepth

`func (o *SearchRequest) GetSearchDepth() string`

GetSearchDepth returns the SearchDepth field if non-nil, zero value otherwise.

### GetSearchDepthOk

`func (o *SearchRequest) GetSearchDepthOk() (*string, bool)`

GetSearchDepthOk returns a tuple with the SearchDepth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchDepth

`func (o *SearchRequest) SetSearchDepth(v string)`

SetSearchDepth sets SearchDepth field to given value.

### HasSearchDepth

`func (o *SearchRequest) HasSearchDepth() bool`

HasSearchDepth returns a boolean if a field has been set.

### GetMaxResults

`func (o *SearchRequest) GetMaxResults() int32`

GetMaxResults returns the MaxResults field if non-nil, zero value otherwise.

### GetMaxResultsOk

`func (o *SearchRequest) GetMaxResultsOk() (*int32, bool)`

GetMaxResultsOk returns a tuple with the MaxResults field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxResults

`func (o *SearchRequest) SetMaxResults(v int32)`

SetMaxResults sets MaxResults field to given value.

### HasMaxResults

`func (o *SearchRequest) HasMaxResults() bool`

HasMaxResults returns a boolean if a field has been set.

### GetFormats

`func (o *SearchRequest) GetFormats() []string`

GetFormats returns the Formats field if non-nil, zero value otherwise.

### GetFormatsOk

`func (o *SearchRequest) GetFormatsOk() (*[]string, bool)`

GetFormatsOk returns a tuple with the Formats field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormats

`func (o *SearchRequest) SetFormats(v []string)`

SetFormats sets Formats field to given value.

### HasFormats

`func (o *SearchRequest) HasFormats() bool`

HasFormats returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


