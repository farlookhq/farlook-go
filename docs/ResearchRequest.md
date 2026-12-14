# ResearchRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Query** | **string** | Nonempty search query. | 
**Mode** | Pointer to **string** |  | [optional] [default to "mini"]
**Formats** | Pointer to **[]string** | Representations returned under content. HTML is sanitized main-content HTML, not the original page. | [optional] [default to ["markdown"]]

## Methods

### NewResearchRequest

`func NewResearchRequest(query string, ) *ResearchRequest`

NewResearchRequest instantiates a new ResearchRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResearchRequestWithDefaults

`func NewResearchRequestWithDefaults() *ResearchRequest`

NewResearchRequestWithDefaults instantiates a new ResearchRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetQuery

`func (o *ResearchRequest) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *ResearchRequest) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *ResearchRequest) SetQuery(v string)`

SetQuery sets Query field to given value.


### GetMode

`func (o *ResearchRequest) GetMode() string`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *ResearchRequest) GetModeOk() (*string, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *ResearchRequest) SetMode(v string)`

SetMode sets Mode field to given value.

### HasMode

`func (o *ResearchRequest) HasMode() bool`

HasMode returns a boolean if a field has been set.

### GetFormats

`func (o *ResearchRequest) GetFormats() []string`

GetFormats returns the Formats field if non-nil, zero value otherwise.

### GetFormatsOk

`func (o *ResearchRequest) GetFormatsOk() (*[]string, bool)`

GetFormatsOk returns a tuple with the Formats field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormats

`func (o *ResearchRequest) SetFormats(v []string)`

SetFormats sets Formats field to given value.

### HasFormats

`func (o *ResearchRequest) HasFormats() bool`

HasFormats returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


