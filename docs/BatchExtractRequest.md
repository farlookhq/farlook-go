# BatchExtractRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Urls** | **[]string** |  | 
**Formats** | Pointer to **[]string** | Representations returned under content. HTML is sanitized main-content HTML, not the original page. | [optional] [default to ["markdown"]]
**IncludeRawHtml** | Pointer to **bool** | Also return the fetched, untrusted original HTML under raw_html. Never render it directly. | [optional] [default to false]

## Methods

### NewBatchExtractRequest

`func NewBatchExtractRequest(urls []string, ) *BatchExtractRequest`

NewBatchExtractRequest instantiates a new BatchExtractRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBatchExtractRequestWithDefaults

`func NewBatchExtractRequestWithDefaults() *BatchExtractRequest`

NewBatchExtractRequestWithDefaults instantiates a new BatchExtractRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrls

`func (o *BatchExtractRequest) GetUrls() []string`

GetUrls returns the Urls field if non-nil, zero value otherwise.

### GetUrlsOk

`func (o *BatchExtractRequest) GetUrlsOk() (*[]string, bool)`

GetUrlsOk returns a tuple with the Urls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrls

`func (o *BatchExtractRequest) SetUrls(v []string)`

SetUrls sets Urls field to given value.


### GetFormats

`func (o *BatchExtractRequest) GetFormats() []string`

GetFormats returns the Formats field if non-nil, zero value otherwise.

### GetFormatsOk

`func (o *BatchExtractRequest) GetFormatsOk() (*[]string, bool)`

GetFormatsOk returns a tuple with the Formats field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormats

`func (o *BatchExtractRequest) SetFormats(v []string)`

SetFormats sets Formats field to given value.

### HasFormats

`func (o *BatchExtractRequest) HasFormats() bool`

HasFormats returns a boolean if a field has been set.

### GetIncludeRawHtml

`func (o *BatchExtractRequest) GetIncludeRawHtml() bool`

GetIncludeRawHtml returns the IncludeRawHtml field if non-nil, zero value otherwise.

### GetIncludeRawHtmlOk

`func (o *BatchExtractRequest) GetIncludeRawHtmlOk() (*bool, bool)`

GetIncludeRawHtmlOk returns a tuple with the IncludeRawHtml field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeRawHtml

`func (o *BatchExtractRequest) SetIncludeRawHtml(v bool)`

SetIncludeRawHtml sets IncludeRawHtml field to given value.

### HasIncludeRawHtml

`func (o *BatchExtractRequest) HasIncludeRawHtml() bool`

HasIncludeRawHtml returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


