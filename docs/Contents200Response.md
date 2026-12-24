# Contents200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RequestId** | **string** |  |
**Usage** | [**Search200ResponseUsage**](Search200ResponseUsage.md) |  |
**Results** | [**[]Contents200ResponseResultsInner**](Contents200ResponseResultsInner.md) |  |
**Statuses** | [**[]Contents200ResponseStatusesInner**](Contents200ResponseStatusesInner.md) |  |

## Methods

### NewContents200Response

`func NewContents200Response(requestId string, usage Search200ResponseUsage, results []Contents200ResponseResultsInner, statuses []Contents200ResponseStatusesInner, ) *Contents200Response`

NewContents200Response instantiates a new Contents200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContents200ResponseWithDefaults

`func NewContents200ResponseWithDefaults() *Contents200Response`

NewContents200ResponseWithDefaults instantiates a new Contents200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRequestId

`func (o *Contents200Response) GetRequestId() string`

GetRequestId returns the RequestId field if non-nil, zero value otherwise.

### GetRequestIdOk

`func (o *Contents200Response) GetRequestIdOk() (*string, bool)`

GetRequestIdOk returns a tuple with the RequestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestId

`func (o *Contents200Response) SetRequestId(v string)`

SetRequestId sets RequestId field to given value.


### GetUsage

`func (o *Contents200Response) GetUsage() Search200ResponseUsage`

GetUsage returns the Usage field if non-nil, zero value otherwise.

### GetUsageOk

`func (o *Contents200Response) GetUsageOk() (*Search200ResponseUsage, bool)`

GetUsageOk returns a tuple with the Usage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsage

`func (o *Contents200Response) SetUsage(v Search200ResponseUsage)`

SetUsage sets Usage field to given value.


### GetResults

`func (o *Contents200Response) GetResults() []Contents200ResponseResultsInner`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *Contents200Response) GetResultsOk() (*[]Contents200ResponseResultsInner, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *Contents200Response) SetResults(v []Contents200ResponseResultsInner)`

SetResults sets Results field to given value.


### GetStatuses

`func (o *Contents200Response) GetStatuses() []Contents200ResponseStatusesInner`

GetStatuses returns the Statuses field if non-nil, zero value otherwise.

### GetStatusesOk

`func (o *Contents200Response) GetStatusesOk() (*[]Contents200ResponseStatusesInner, bool)`

GetStatusesOk returns a tuple with the Statuses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatuses

`func (o *Contents200Response) SetStatuses(v []Contents200ResponseStatusesInner)`

SetStatuses sets Statuses field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
