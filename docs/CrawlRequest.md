# CrawlRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Url** | **string** | Public HTTP(S) page URL. Private/reserved addresses and embedded credentials are rejected. | 
**MaxPages** | Pointer to **int32** |  | [optional] [default to 10]
**Formats** | Pointer to **[]string** | Representations returned under content. HTML is sanitized main-content HTML, not the original page. | [optional] [default to ["markdown"]]
**IncludeRawHtml** | Pointer to **bool** | Also return the fetched, untrusted original HTML under raw_html. Never render it directly. | [optional] [default to false]

## Methods

### NewCrawlRequest

`func NewCrawlRequest(url string, ) *CrawlRequest`

NewCrawlRequest instantiates a new CrawlRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCrawlRequestWithDefaults

`func NewCrawlRequestWithDefaults() *CrawlRequest`

NewCrawlRequestWithDefaults instantiates a new CrawlRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrl

`func (o *CrawlRequest) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *CrawlRequest) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *CrawlRequest) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetMaxPages

`func (o *CrawlRequest) GetMaxPages() int32`

GetMaxPages returns the MaxPages field if non-nil, zero value otherwise.

### GetMaxPagesOk

`func (o *CrawlRequest) GetMaxPagesOk() (*int32, bool)`

GetMaxPagesOk returns a tuple with the MaxPages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxPages

`func (o *CrawlRequest) SetMaxPages(v int32)`

SetMaxPages sets MaxPages field to given value.

### HasMaxPages

`func (o *CrawlRequest) HasMaxPages() bool`

HasMaxPages returns a boolean if a field has been set.

### GetFormats

`func (o *CrawlRequest) GetFormats() []string`

GetFormats returns the Formats field if non-nil, zero value otherwise.

### GetFormatsOk

`func (o *CrawlRequest) GetFormatsOk() (*[]string, bool)`

GetFormatsOk returns a tuple with the Formats field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormats

`func (o *CrawlRequest) SetFormats(v []string)`

SetFormats sets Formats field to given value.

### HasFormats

`func (o *CrawlRequest) HasFormats() bool`

HasFormats returns a boolean if a field has been set.

### GetIncludeRawHtml

`func (o *CrawlRequest) GetIncludeRawHtml() bool`

GetIncludeRawHtml returns the IncludeRawHtml field if non-nil, zero value otherwise.

### GetIncludeRawHtmlOk

`func (o *CrawlRequest) GetIncludeRawHtmlOk() (*bool, bool)`

GetIncludeRawHtmlOk returns a tuple with the IncludeRawHtml field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeRawHtml

`func (o *CrawlRequest) SetIncludeRawHtml(v bool)`

SetIncludeRawHtml sets IncludeRawHtml field to given value.

### HasIncludeRawHtml

`func (o *CrawlRequest) HasIncludeRawHtml() bool`

HasIncludeRawHtml returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


