# Search200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RequestId** | **string** |  | 
**Results** | [**[]Search200ResponseResultsInner**](Search200ResponseResultsInner.md) |  | 
**Content** | [**Search200ResponseContent**](Search200ResponseContent.md) |  | 
**Usage** | [**Search200ResponseUsage**](Search200ResponseUsage.md) |  | 

## Methods

### NewSearch200Response

`func NewSearch200Response(requestId string, results []Search200ResponseResultsInner, content Search200ResponseContent, usage Search200ResponseUsage, ) *Search200Response`

NewSearch200Response instantiates a new Search200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearch200ResponseWithDefaults

`func NewSearch200ResponseWithDefaults() *Search200Response`

NewSearch200ResponseWithDefaults instantiates a new Search200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRequestId

`func (o *Search200Response) GetRequestId() string`

GetRequestId returns the RequestId field if non-nil, zero value otherwise.

### GetRequestIdOk

`func (o *Search200Response) GetRequestIdOk() (*string, bool)`

GetRequestIdOk returns a tuple with the RequestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestId

`func (o *Search200Response) SetRequestId(v string)`

SetRequestId sets RequestId field to given value.


### GetResults

`func (o *Search200Response) GetResults() []Search200ResponseResultsInner`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *Search200Response) GetResultsOk() (*[]Search200ResponseResultsInner, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *Search200Response) SetResults(v []Search200ResponseResultsInner)`

SetResults sets Results field to given value.


### GetContent

`func (o *Search200Response) GetContent() Search200ResponseContent`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *Search200Response) GetContentOk() (*Search200ResponseContent, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *Search200Response) SetContent(v Search200ResponseContent)`

SetContent sets Content field to given value.


### GetUsage

`func (o *Search200Response) GetUsage() Search200ResponseUsage`

GetUsage returns the Usage field if non-nil, zero value otherwise.

### GetUsageOk

`func (o *Search200Response) GetUsageOk() (*Search200ResponseUsage, bool)`

GetUsageOk returns a tuple with the Usage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsage

`func (o *Search200Response) SetUsage(v Search200ResponseUsage)`

SetUsage sets Usage field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


