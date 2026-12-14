# MapRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Url** | **string** | Public HTTP(S) page URL. Private/reserved addresses and embedded credentials are rejected. | 
**Formats** | Pointer to **[]string** | Representations returned under content. HTML is sanitized main-content HTML, not the original page. | [optional] [default to ["markdown"]]

## Methods

### NewMapRequest

`func NewMapRequest(url string, ) *MapRequest`

NewMapRequest instantiates a new MapRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMapRequestWithDefaults

`func NewMapRequestWithDefaults() *MapRequest`

NewMapRequestWithDefaults instantiates a new MapRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrl

`func (o *MapRequest) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *MapRequest) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *MapRequest) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetFormats

`func (o *MapRequest) GetFormats() []string`

GetFormats returns the Formats field if non-nil, zero value otherwise.

### GetFormatsOk

`func (o *MapRequest) GetFormatsOk() (*[]string, bool)`

GetFormatsOk returns a tuple with the Formats field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormats

`func (o *MapRequest) SetFormats(v []string)`

SetFormats sets Formats field to given value.

### HasFormats

`func (o *MapRequest) HasFormats() bool`

HasFormats returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


