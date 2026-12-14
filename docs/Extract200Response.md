# Extract200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RequestId** | **string** |  | 
**Data** | [**[]Extract200ResponseDataInner**](Extract200ResponseDataInner.md) |  | 
**Usage** | [**Search200ResponseUsage**](Search200ResponseUsage.md) |  | 

## Methods

### NewExtract200Response

`func NewExtract200Response(requestId string, data []Extract200ResponseDataInner, usage Search200ResponseUsage, ) *Extract200Response`

NewExtract200Response instantiates a new Extract200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewExtract200ResponseWithDefaults

`func NewExtract200ResponseWithDefaults() *Extract200Response`

NewExtract200ResponseWithDefaults instantiates a new Extract200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRequestId

`func (o *Extract200Response) GetRequestId() string`

GetRequestId returns the RequestId field if non-nil, zero value otherwise.

### GetRequestIdOk

`func (o *Extract200Response) GetRequestIdOk() (*string, bool)`

GetRequestIdOk returns a tuple with the RequestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestId

`func (o *Extract200Response) SetRequestId(v string)`

SetRequestId sets RequestId field to given value.


### GetData

`func (o *Extract200Response) GetData() []Extract200ResponseDataInner`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *Extract200Response) GetDataOk() (*[]Extract200ResponseDataInner, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *Extract200Response) SetData(v []Extract200ResponseDataInner)`

SetData sets Data field to given value.


### GetUsage

`func (o *Extract200Response) GetUsage() Search200ResponseUsage`

GetUsage returns the Usage field if non-nil, zero value otherwise.

### GetUsageOk

`func (o *Extract200Response) GetUsageOk() (*Search200ResponseUsage, bool)`

GetUsageOk returns a tuple with the Usage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsage

`func (o *Extract200Response) SetUsage(v Search200ResponseUsage)`

SetUsage sets Usage field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


