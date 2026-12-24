# Contents200ResponseResultsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Url** | **string** | Public HTTP(S) page URL. Private/reserved addresses and embedded credentials are rejected. |
**Title** | Pointer to **NullableString** |  | [optional]
**Author** | Pointer to **NullableString** |  | [optional]
**PublishedDate** | Pointer to **NullableString** |  | [optional]
**Summary** | Pointer to **interface{}** | Plain text, a validated structured object or null when structured output is unavailable. | [optional]
**SummarySource** | Pointer to **string** |  | [optional]
**Highlights** | Pointer to **[]string** |  | [optional]
**HighlightsSource** | Pointer to **string** |  | [optional]
**Sample** | Pointer to **bool** |  | [optional]
**Id** | **string** |  |
**Text** | Pointer to **string** |  | [optional]
**CapturedAt** | **string** |  |

## Methods

### NewContents200ResponseResultsInner

`func NewContents200ResponseResultsInner(url string, id string, capturedAt string, ) *Contents200ResponseResultsInner`

NewContents200ResponseResultsInner instantiates a new Contents200ResponseResultsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContents200ResponseResultsInnerWithDefaults

`func NewContents200ResponseResultsInnerWithDefaults() *Contents200ResponseResultsInner`

NewContents200ResponseResultsInnerWithDefaults instantiates a new Contents200ResponseResultsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrl

`func (o *Contents200ResponseResultsInner) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *Contents200ResponseResultsInner) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *Contents200ResponseResultsInner) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetTitle

`func (o *Contents200ResponseResultsInner) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *Contents200ResponseResultsInner) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *Contents200ResponseResultsInner) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *Contents200ResponseResultsInner) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### SetTitleNil

`func (o *Contents200ResponseResultsInner) SetTitleNil(b bool)`

 SetTitleNil sets the value for Title to be an explicit nil

### UnsetTitle
`func (o *Contents200ResponseResultsInner) UnsetTitle()`

UnsetTitle ensures that no value is present for Title, not even an explicit nil
### GetAuthor

`func (o *Contents200ResponseResultsInner) GetAuthor() string`

GetAuthor returns the Author field if non-nil, zero value otherwise.

### GetAuthorOk

`func (o *Contents200ResponseResultsInner) GetAuthorOk() (*string, bool)`

GetAuthorOk returns a tuple with the Author field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthor

`func (o *Contents200ResponseResultsInner) SetAuthor(v string)`

SetAuthor sets Author field to given value.

### HasAuthor

`func (o *Contents200ResponseResultsInner) HasAuthor() bool`

HasAuthor returns a boolean if a field has been set.

### SetAuthorNil

`func (o *Contents200ResponseResultsInner) SetAuthorNil(b bool)`

 SetAuthorNil sets the value for Author to be an explicit nil

### UnsetAuthor
`func (o *Contents200ResponseResultsInner) UnsetAuthor()`

UnsetAuthor ensures that no value is present for Author, not even an explicit nil
### GetPublishedDate

`func (o *Contents200ResponseResultsInner) GetPublishedDate() string`

GetPublishedDate returns the PublishedDate field if non-nil, zero value otherwise.

### GetPublishedDateOk

`func (o *Contents200ResponseResultsInner) GetPublishedDateOk() (*string, bool)`

GetPublishedDateOk returns a tuple with the PublishedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublishedDate

`func (o *Contents200ResponseResultsInner) SetPublishedDate(v string)`

SetPublishedDate sets PublishedDate field to given value.

### HasPublishedDate

`func (o *Contents200ResponseResultsInner) HasPublishedDate() bool`

HasPublishedDate returns a boolean if a field has been set.

### SetPublishedDateNil

`func (o *Contents200ResponseResultsInner) SetPublishedDateNil(b bool)`

 SetPublishedDateNil sets the value for PublishedDate to be an explicit nil

### UnsetPublishedDate
`func (o *Contents200ResponseResultsInner) UnsetPublishedDate()`

UnsetPublishedDate ensures that no value is present for PublishedDate, not even an explicit nil
### GetSummary

`func (o *Contents200ResponseResultsInner) GetSummary() interface{}`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *Contents200ResponseResultsInner) GetSummaryOk() (*interface{}, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *Contents200ResponseResultsInner) SetSummary(v interface{})`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *Contents200ResponseResultsInner) HasSummary() bool`

HasSummary returns a boolean if a field has been set.

### SetSummaryNil

`func (o *Contents200ResponseResultsInner) SetSummaryNil(b bool)`

 SetSummaryNil sets the value for Summary to be an explicit nil

### UnsetSummary
`func (o *Contents200ResponseResultsInner) UnsetSummary()`

UnsetSummary ensures that no value is present for Summary, not even an explicit nil
### GetSummarySource

`func (o *Contents200ResponseResultsInner) GetSummarySource() string`

GetSummarySource returns the SummarySource field if non-nil, zero value otherwise.

### GetSummarySourceOk

`func (o *Contents200ResponseResultsInner) GetSummarySourceOk() (*string, bool)`

GetSummarySourceOk returns a tuple with the SummarySource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummarySource

`func (o *Contents200ResponseResultsInner) SetSummarySource(v string)`

SetSummarySource sets SummarySource field to given value.

### HasSummarySource

`func (o *Contents200ResponseResultsInner) HasSummarySource() bool`

HasSummarySource returns a boolean if a field has been set.

### GetHighlights

`func (o *Contents200ResponseResultsInner) GetHighlights() []string`

GetHighlights returns the Highlights field if non-nil, zero value otherwise.

### GetHighlightsOk

`func (o *Contents200ResponseResultsInner) GetHighlightsOk() (*[]string, bool)`

GetHighlightsOk returns a tuple with the Highlights field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHighlights

`func (o *Contents200ResponseResultsInner) SetHighlights(v []string)`

SetHighlights sets Highlights field to given value.

### HasHighlights

`func (o *Contents200ResponseResultsInner) HasHighlights() bool`

HasHighlights returns a boolean if a field has been set.

### GetHighlightsSource

`func (o *Contents200ResponseResultsInner) GetHighlightsSource() string`

GetHighlightsSource returns the HighlightsSource field if non-nil, zero value otherwise.

### GetHighlightsSourceOk

`func (o *Contents200ResponseResultsInner) GetHighlightsSourceOk() (*string, bool)`

GetHighlightsSourceOk returns a tuple with the HighlightsSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHighlightsSource

`func (o *Contents200ResponseResultsInner) SetHighlightsSource(v string)`

SetHighlightsSource sets HighlightsSource field to given value.

### HasHighlightsSource

`func (o *Contents200ResponseResultsInner) HasHighlightsSource() bool`

HasHighlightsSource returns a boolean if a field has been set.

### GetSample

`func (o *Contents200ResponseResultsInner) GetSample() bool`

GetSample returns the Sample field if non-nil, zero value otherwise.

### GetSampleOk

`func (o *Contents200ResponseResultsInner) GetSampleOk() (*bool, bool)`

GetSampleOk returns a tuple with the Sample field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSample

`func (o *Contents200ResponseResultsInner) SetSample(v bool)`

SetSample sets Sample field to given value.

### HasSample

`func (o *Contents200ResponseResultsInner) HasSample() bool`

HasSample returns a boolean if a field has been set.

### GetId

`func (o *Contents200ResponseResultsInner) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Contents200ResponseResultsInner) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Contents200ResponseResultsInner) SetId(v string)`

SetId sets Id field to given value.


### GetText

`func (o *Contents200ResponseResultsInner) GetText() string`

GetText returns the Text field if non-nil, zero value otherwise.

### GetTextOk

`func (o *Contents200ResponseResultsInner) GetTextOk() (*string, bool)`

GetTextOk returns a tuple with the Text field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetText

`func (o *Contents200ResponseResultsInner) SetText(v string)`

SetText sets Text field to given value.

### HasText

`func (o *Contents200ResponseResultsInner) HasText() bool`

HasText returns a boolean if a field has been set.

### GetCapturedAt

`func (o *Contents200ResponseResultsInner) GetCapturedAt() string`

GetCapturedAt returns the CapturedAt field if non-nil, zero value otherwise.

### GetCapturedAtOk

`func (o *Contents200ResponseResultsInner) GetCapturedAtOk() (*string, bool)`

GetCapturedAtOk returns a tuple with the CapturedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCapturedAt

`func (o *Contents200ResponseResultsInner) SetCapturedAt(v string)`

SetCapturedAt sets CapturedAt field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
