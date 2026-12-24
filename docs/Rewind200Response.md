# Rewind200Response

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
**RequestId** | **string** |  |
**Usage** | [**Search200ResponseUsage**](Search200ResponseUsage.md) |  |
**Markdown** | Pointer to **string** |  | [optional]
**Html** | Pointer to **string** |  | [optional]
**CapturedAt** | Pointer to **string** |  | [optional]
**Diff** | Pointer to **string** |  | [optional]
**From** | Pointer to **string** |  | [optional]
**To** | Pointer to **string** |  | [optional]
**Timeline** | Pointer to **[]string** |  | [optional]

## Methods

### NewRewind200Response

`func NewRewind200Response(url string, requestId string, usage Search200ResponseUsage, ) *Rewind200Response`

NewRewind200Response instantiates a new Rewind200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRewind200ResponseWithDefaults

`func NewRewind200ResponseWithDefaults() *Rewind200Response`

NewRewind200ResponseWithDefaults instantiates a new Rewind200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUrl

`func (o *Rewind200Response) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *Rewind200Response) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *Rewind200Response) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetTitle

`func (o *Rewind200Response) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *Rewind200Response) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *Rewind200Response) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *Rewind200Response) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### SetTitleNil

`func (o *Rewind200Response) SetTitleNil(b bool)`

 SetTitleNil sets the value for Title to be an explicit nil

### UnsetTitle
`func (o *Rewind200Response) UnsetTitle()`

UnsetTitle ensures that no value is present for Title, not even an explicit nil
### GetAuthor

`func (o *Rewind200Response) GetAuthor() string`

GetAuthor returns the Author field if non-nil, zero value otherwise.

### GetAuthorOk

`func (o *Rewind200Response) GetAuthorOk() (*string, bool)`

GetAuthorOk returns a tuple with the Author field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthor

`func (o *Rewind200Response) SetAuthor(v string)`

SetAuthor sets Author field to given value.

### HasAuthor

`func (o *Rewind200Response) HasAuthor() bool`

HasAuthor returns a boolean if a field has been set.

### SetAuthorNil

`func (o *Rewind200Response) SetAuthorNil(b bool)`

 SetAuthorNil sets the value for Author to be an explicit nil

### UnsetAuthor
`func (o *Rewind200Response) UnsetAuthor()`

UnsetAuthor ensures that no value is present for Author, not even an explicit nil
### GetPublishedDate

`func (o *Rewind200Response) GetPublishedDate() string`

GetPublishedDate returns the PublishedDate field if non-nil, zero value otherwise.

### GetPublishedDateOk

`func (o *Rewind200Response) GetPublishedDateOk() (*string, bool)`

GetPublishedDateOk returns a tuple with the PublishedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublishedDate

`func (o *Rewind200Response) SetPublishedDate(v string)`

SetPublishedDate sets PublishedDate field to given value.

### HasPublishedDate

`func (o *Rewind200Response) HasPublishedDate() bool`

HasPublishedDate returns a boolean if a field has been set.

### SetPublishedDateNil

`func (o *Rewind200Response) SetPublishedDateNil(b bool)`

 SetPublishedDateNil sets the value for PublishedDate to be an explicit nil

### UnsetPublishedDate
`func (o *Rewind200Response) UnsetPublishedDate()`

UnsetPublishedDate ensures that no value is present for PublishedDate, not even an explicit nil
### GetSummary

`func (o *Rewind200Response) GetSummary() interface{}`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *Rewind200Response) GetSummaryOk() (*interface{}, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *Rewind200Response) SetSummary(v interface{})`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *Rewind200Response) HasSummary() bool`

HasSummary returns a boolean if a field has been set.

### SetSummaryNil

`func (o *Rewind200Response) SetSummaryNil(b bool)`

 SetSummaryNil sets the value for Summary to be an explicit nil

### UnsetSummary
`func (o *Rewind200Response) UnsetSummary()`

UnsetSummary ensures that no value is present for Summary, not even an explicit nil
### GetSummarySource

`func (o *Rewind200Response) GetSummarySource() string`

GetSummarySource returns the SummarySource field if non-nil, zero value otherwise.

### GetSummarySourceOk

`func (o *Rewind200Response) GetSummarySourceOk() (*string, bool)`

GetSummarySourceOk returns a tuple with the SummarySource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummarySource

`func (o *Rewind200Response) SetSummarySource(v string)`

SetSummarySource sets SummarySource field to given value.

### HasSummarySource

`func (o *Rewind200Response) HasSummarySource() bool`

HasSummarySource returns a boolean if a field has been set.

### GetHighlights

`func (o *Rewind200Response) GetHighlights() []string`

GetHighlights returns the Highlights field if non-nil, zero value otherwise.

### GetHighlightsOk

`func (o *Rewind200Response) GetHighlightsOk() (*[]string, bool)`

GetHighlightsOk returns a tuple with the Highlights field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHighlights

`func (o *Rewind200Response) SetHighlights(v []string)`

SetHighlights sets Highlights field to given value.

### HasHighlights

`func (o *Rewind200Response) HasHighlights() bool`

HasHighlights returns a boolean if a field has been set.

### GetHighlightsSource

`func (o *Rewind200Response) GetHighlightsSource() string`

GetHighlightsSource returns the HighlightsSource field if non-nil, zero value otherwise.

### GetHighlightsSourceOk

`func (o *Rewind200Response) GetHighlightsSourceOk() (*string, bool)`

GetHighlightsSourceOk returns a tuple with the HighlightsSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHighlightsSource

`func (o *Rewind200Response) SetHighlightsSource(v string)`

SetHighlightsSource sets HighlightsSource field to given value.

### HasHighlightsSource

`func (o *Rewind200Response) HasHighlightsSource() bool`

HasHighlightsSource returns a boolean if a field has been set.

### GetSample

`func (o *Rewind200Response) GetSample() bool`

GetSample returns the Sample field if non-nil, zero value otherwise.

### GetSampleOk

`func (o *Rewind200Response) GetSampleOk() (*bool, bool)`

GetSampleOk returns a tuple with the Sample field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSample

`func (o *Rewind200Response) SetSample(v bool)`

SetSample sets Sample field to given value.

### HasSample

`func (o *Rewind200Response) HasSample() bool`

HasSample returns a boolean if a field has been set.

### GetRequestId

`func (o *Rewind200Response) GetRequestId() string`

GetRequestId returns the RequestId field if non-nil, zero value otherwise.

### GetRequestIdOk

`func (o *Rewind200Response) GetRequestIdOk() (*string, bool)`

GetRequestIdOk returns a tuple with the RequestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestId

`func (o *Rewind200Response) SetRequestId(v string)`

SetRequestId sets RequestId field to given value.


### GetUsage

`func (o *Rewind200Response) GetUsage() Search200ResponseUsage`

GetUsage returns the Usage field if non-nil, zero value otherwise.

### GetUsageOk

`func (o *Rewind200Response) GetUsageOk() (*Search200ResponseUsage, bool)`

GetUsageOk returns a tuple with the Usage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsage

`func (o *Rewind200Response) SetUsage(v Search200ResponseUsage)`

SetUsage sets Usage field to given value.


### GetMarkdown

`func (o *Rewind200Response) GetMarkdown() string`

GetMarkdown returns the Markdown field if non-nil, zero value otherwise.

### GetMarkdownOk

`func (o *Rewind200Response) GetMarkdownOk() (*string, bool)`

GetMarkdownOk returns a tuple with the Markdown field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMarkdown

`func (o *Rewind200Response) SetMarkdown(v string)`

SetMarkdown sets Markdown field to given value.

### HasMarkdown

`func (o *Rewind200Response) HasMarkdown() bool`

HasMarkdown returns a boolean if a field has been set.

### GetHtml

`func (o *Rewind200Response) GetHtml() string`

GetHtml returns the Html field if non-nil, zero value otherwise.

### GetHtmlOk

`func (o *Rewind200Response) GetHtmlOk() (*string, bool)`

GetHtmlOk returns a tuple with the Html field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHtml

`func (o *Rewind200Response) SetHtml(v string)`

SetHtml sets Html field to given value.

### HasHtml

`func (o *Rewind200Response) HasHtml() bool`

HasHtml returns a boolean if a field has been set.

### GetCapturedAt

`func (o *Rewind200Response) GetCapturedAt() string`

GetCapturedAt returns the CapturedAt field if non-nil, zero value otherwise.

### GetCapturedAtOk

`func (o *Rewind200Response) GetCapturedAtOk() (*string, bool)`

GetCapturedAtOk returns a tuple with the CapturedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCapturedAt

`func (o *Rewind200Response) SetCapturedAt(v string)`

SetCapturedAt sets CapturedAt field to given value.

### HasCapturedAt

`func (o *Rewind200Response) HasCapturedAt() bool`

HasCapturedAt returns a boolean if a field has been set.

### GetDiff

`func (o *Rewind200Response) GetDiff() string`

GetDiff returns the Diff field if non-nil, zero value otherwise.

### GetDiffOk

`func (o *Rewind200Response) GetDiffOk() (*string, bool)`

GetDiffOk returns a tuple with the Diff field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiff

`func (o *Rewind200Response) SetDiff(v string)`

SetDiff sets Diff field to given value.

### HasDiff

`func (o *Rewind200Response) HasDiff() bool`

HasDiff returns a boolean if a field has been set.

### GetFrom

`func (o *Rewind200Response) GetFrom() string`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *Rewind200Response) GetFromOk() (*string, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *Rewind200Response) SetFrom(v string)`

SetFrom sets From field to given value.

### HasFrom

`func (o *Rewind200Response) HasFrom() bool`

HasFrom returns a boolean if a field has been set.

### GetTo

`func (o *Rewind200Response) GetTo() string`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *Rewind200Response) GetToOk() (*string, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *Rewind200Response) SetTo(v string)`

SetTo sets To field to given value.

### HasTo

`func (o *Rewind200Response) HasTo() bool`

HasTo returns a boolean if a field has been set.

### GetTimeline

`func (o *Rewind200Response) GetTimeline() []string`

GetTimeline returns the Timeline field if non-nil, zero value otherwise.

### GetTimelineOk

`func (o *Rewind200Response) GetTimelineOk() (*[]string, bool)`

GetTimelineOk returns a tuple with the Timeline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeline

`func (o *Rewind200Response) SetTimeline(v []string)`

SetTimeline sets Timeline field to given value.

### HasTimeline

`func (o *Rewind200Response) HasTimeline() bool`

HasTimeline returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
