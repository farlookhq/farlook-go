# ExtractRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Url** | **string** | Public HTTP(S) page URL. Private/reserved addresses and embedded credentials are rejected. | 
**Formats** | Pointer to **[]string** | Representations returned under content. HTML is sanitized main-content HTML, not the original page. | [optional] [default to ["markdown"]]
**IncludeRawHtml** | Pointer to **bool** | Also return the fetched, untrusted original HTML under raw_html. Never render it directly. | [optional] [default to false]
**Schema** | Pointer to **map[string]interface{}** | Optional bounded JSON Schema (object, arrays and primitive types; no external references). | [optional] 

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


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


