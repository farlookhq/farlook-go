# Extract200ResponseDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Url** | **string** | Public HTTP(S) page URL. Private/reserved addresses and embedded credentials are rejected. | 
**Title** | **NullableString** |  | 
**Description** | **NullableString** |  | 
**Links** | [**Extract200ResponseDataInnerLinks**](Extract200ResponseDataInnerLinks.md) |  | 
**Content** | [**Search200ResponseContent**](Search200ResponseContent.md) |  | 
**RawHtml** | Pointer to **string** |  | [optional] 
**Json** | Pointer to **map[string]interface{}** |  | [optional] 
**CapturedAt** | Pointer to **string** |  | [optional]
**Author** | Pointer to **NullableString** |  | [optional]
**PublishedDate** | Pointer to **NullableString** |  | [optional]
**Summary** | Pointer to **interface{}** | Plain text, a validated structured object or null when structured output is unavailable. | [optional]
**SummarySource** | Pointer to **string** |  | [optional]
**Highlights** | Pointer to **[]string** |  | [optional]
**HighlightsSource** | Pointer to **string** |  | [optional]
**Sample** | Pointer to **bool** |  | [optional]

## Methods

### NewExtract200ResponseDataInner

`func NewExtract200ResponseDataInner(url string, title NullableString, description NullableString, links Extract200ResponseDataInnerLinks, content Search200ResponseContent, ) *Extract200ResponseDataInner`

NewExtract200ResponseDataInner instantiates a new Extract200ResponseDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewExtract200ResponseDataInnerWithDefaults

`func NewExtract200ResponseDataInnerWithDefaults() *Extract200ResponseDataInner`

NewExtract200ResponseDataInnerWithDefaults instantiates a new Extract200ResponseDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrl

`func (o *Extract200ResponseDataInner) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *Extract200ResponseDataInner) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *Extract200ResponseDataInner) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetTitle

`func (o *Extract200ResponseDataInner) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *Extract200ResponseDataInner) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *Extract200ResponseDataInner) SetTitle(v string)`

SetTitle sets Title field to given value.


### SetTitleNil

`func (o *Extract200ResponseDataInner) SetTitleNil(b bool)`

 SetTitleNil sets the value for Title to be an explicit nil

### UnsetTitle
`func (o *Extract200ResponseDataInner) UnsetTitle()`

UnsetTitle ensures that no value is present for Title, not even an explicit nil
### GetDescription

`func (o *Extract200ResponseDataInner) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *Extract200ResponseDataInner) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *Extract200ResponseDataInner) SetDescription(v string)`

SetDescription sets Description field to given value.


### SetDescriptionNil

`func (o *Extract200ResponseDataInner) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *Extract200ResponseDataInner) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetLinks

`func (o *Extract200ResponseDataInner) GetLinks() Extract200ResponseDataInnerLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *Extract200ResponseDataInner) GetLinksOk() (*Extract200ResponseDataInnerLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *Extract200ResponseDataInner) SetLinks(v Extract200ResponseDataInnerLinks)`

SetLinks sets Links field to given value.


### GetContent

`func (o *Extract200ResponseDataInner) GetContent() Search200ResponseContent`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *Extract200ResponseDataInner) GetContentOk() (*Search200ResponseContent, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *Extract200ResponseDataInner) SetContent(v Search200ResponseContent)`

SetContent sets Content field to given value.


### GetRawHtml

`func (o *Extract200ResponseDataInner) GetRawHtml() string`

GetRawHtml returns the RawHtml field if non-nil, zero value otherwise.

### GetRawHtmlOk

`func (o *Extract200ResponseDataInner) GetRawHtmlOk() (*string, bool)`

GetRawHtmlOk returns a tuple with the RawHtml field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRawHtml

`func (o *Extract200ResponseDataInner) SetRawHtml(v string)`

SetRawHtml sets RawHtml field to given value.

### HasRawHtml

`func (o *Extract200ResponseDataInner) HasRawHtml() bool`

HasRawHtml returns a boolean if a field has been set.

### GetJson

`func (o *Extract200ResponseDataInner) GetJson() map[string]interface{}`

GetJson returns the Json field if non-nil, zero value otherwise.

### GetJsonOk

`func (o *Extract200ResponseDataInner) GetJsonOk() (*map[string]interface{}, bool)`

GetJsonOk returns a tuple with the Json field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJson

`func (o *Extract200ResponseDataInner) SetJson(v map[string]interface{})`

SetJson sets Json field to given value.

### HasJson

`func (o *Extract200ResponseDataInner) HasJson() bool`

HasJson returns a boolean if a field has been set.

### GetCapturedAt

`func (o *Extract200ResponseDataInner) GetCapturedAt() string`

GetCapturedAt returns the CapturedAt field if non-nil, zero value otherwise.

### GetCapturedAtOk

`func (o *Extract200ResponseDataInner) GetCapturedAtOk() (*string, bool)`

GetCapturedAtOk returns a tuple with the CapturedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCapturedAt

`func (o *Extract200ResponseDataInner) SetCapturedAt(v string)`

SetCapturedAt sets CapturedAt field to given value.

### HasCapturedAt

`func (o *Extract200ResponseDataInner) HasCapturedAt() bool`

HasCapturedAt returns a boolean if a field has been set.

### GetAuthor

`func (o *Extract200ResponseDataInner) GetAuthor() string`

GetAuthor returns the Author field if non-nil, zero value otherwise.

### GetAuthorOk

`func (o *Extract200ResponseDataInner) GetAuthorOk() (*string, bool)`

GetAuthorOk returns a tuple with the Author field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthor

`func (o *Extract200ResponseDataInner) SetAuthor(v string)`

SetAuthor sets Author field to given value.

### HasAuthor

`func (o *Extract200ResponseDataInner) HasAuthor() bool`

HasAuthor returns a boolean if a field has been set.

### SetAuthorNil

`func (o *Extract200ResponseDataInner) SetAuthorNil(b bool)`

 SetAuthorNil sets the value for Author to be an explicit nil

### UnsetAuthor
`func (o *Extract200ResponseDataInner) UnsetAuthor()`

UnsetAuthor ensures that no value is present for Author, not even an explicit nil
### GetPublishedDate

`func (o *Extract200ResponseDataInner) GetPublishedDate() string`

GetPublishedDate returns the PublishedDate field if non-nil, zero value otherwise.

### GetPublishedDateOk

`func (o *Extract200ResponseDataInner) GetPublishedDateOk() (*string, bool)`

GetPublishedDateOk returns a tuple with the PublishedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublishedDate

`func (o *Extract200ResponseDataInner) SetPublishedDate(v string)`

SetPublishedDate sets PublishedDate field to given value.

### HasPublishedDate

`func (o *Extract200ResponseDataInner) HasPublishedDate() bool`

HasPublishedDate returns a boolean if a field has been set.

### SetPublishedDateNil

`func (o *Extract200ResponseDataInner) SetPublishedDateNil(b bool)`

 SetPublishedDateNil sets the value for PublishedDate to be an explicit nil

### UnsetPublishedDate
`func (o *Extract200ResponseDataInner) UnsetPublishedDate()`

UnsetPublishedDate ensures that no value is present for PublishedDate, not even an explicit nil
### GetSummary

`func (o *Extract200ResponseDataInner) GetSummary() interface{}`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *Extract200ResponseDataInner) GetSummaryOk() (*interface{}, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *Extract200ResponseDataInner) SetSummary(v interface{})`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *Extract200ResponseDataInner) HasSummary() bool`

HasSummary returns a boolean if a field has been set.

### SetSummaryNil

`func (o *Extract200ResponseDataInner) SetSummaryNil(b bool)`

 SetSummaryNil sets the value for Summary to be an explicit nil

### UnsetSummary
`func (o *Extract200ResponseDataInner) UnsetSummary()`

UnsetSummary ensures that no value is present for Summary, not even an explicit nil
### GetSummarySource

`func (o *Extract200ResponseDataInner) GetSummarySource() string`

GetSummarySource returns the SummarySource field if non-nil, zero value otherwise.

### GetSummarySourceOk

`func (o *Extract200ResponseDataInner) GetSummarySourceOk() (*string, bool)`

GetSummarySourceOk returns a tuple with the SummarySource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummarySource

`func (o *Extract200ResponseDataInner) SetSummarySource(v string)`

SetSummarySource sets SummarySource field to given value.

### HasSummarySource

`func (o *Extract200ResponseDataInner) HasSummarySource() bool`

HasSummarySource returns a boolean if a field has been set.

### GetHighlights

`func (o *Extract200ResponseDataInner) GetHighlights() []string`

GetHighlights returns the Highlights field if non-nil, zero value otherwise.

### GetHighlightsOk

`func (o *Extract200ResponseDataInner) GetHighlightsOk() (*[]string, bool)`

GetHighlightsOk returns a tuple with the Highlights field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHighlights

`func (o *Extract200ResponseDataInner) SetHighlights(v []string)`

SetHighlights sets Highlights field to given value.

### HasHighlights

`func (o *Extract200ResponseDataInner) HasHighlights() bool`

HasHighlights returns a boolean if a field has been set.

### GetHighlightsSource

`func (o *Extract200ResponseDataInner) GetHighlightsSource() string`

GetHighlightsSource returns the HighlightsSource field if non-nil, zero value otherwise.

### GetHighlightsSourceOk

`func (o *Extract200ResponseDataInner) GetHighlightsSourceOk() (*string, bool)`

GetHighlightsSourceOk returns a tuple with the HighlightsSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHighlightsSource

`func (o *Extract200ResponseDataInner) SetHighlightsSource(v string)`

SetHighlightsSource sets HighlightsSource field to given value.

### HasHighlightsSource

`func (o *Extract200ResponseDataInner) HasHighlightsSource() bool`

HasHighlightsSource returns a boolean if a field has been set.

### GetSample

`func (o *Extract200ResponseDataInner) GetSample() bool`

GetSample returns the Sample field if non-nil, zero value otherwise.

### GetSampleOk

`func (o *Extract200ResponseDataInner) GetSampleOk() (*bool, bool)`

GetSampleOk returns a tuple with the Sample field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSample

`func (o *Extract200ResponseDataInner) SetSample(v bool)`

SetSample sets Sample field to given value.

### HasSample

`func (o *Extract200ResponseDataInner) HasSample() bool`

HasSample returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


