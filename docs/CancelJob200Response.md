# CancelJob200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Job** | [**Map202ResponseJob**](Map202ResponseJob.md) |  | 
**Cancelled** | **bool** |  | 

## Methods

### NewCancelJob200Response

`func NewCancelJob200Response(job Map202ResponseJob, cancelled bool, ) *CancelJob200Response`

NewCancelJob200Response instantiates a new CancelJob200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCancelJob200ResponseWithDefaults

`func NewCancelJob200ResponseWithDefaults() *CancelJob200Response`

NewCancelJob200ResponseWithDefaults instantiates a new CancelJob200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetJob

`func (o *CancelJob200Response) GetJob() Map202ResponseJob`

GetJob returns the Job field if non-nil, zero value otherwise.

### GetJobOk

`func (o *CancelJob200Response) GetJobOk() (*Map202ResponseJob, bool)`

GetJobOk returns a tuple with the Job field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJob

`func (o *CancelJob200Response) SetJob(v Map202ResponseJob)`

SetJob sets Job field to given value.


### GetCancelled

`func (o *CancelJob200Response) GetCancelled() bool`

GetCancelled returns the Cancelled field if non-nil, zero value otherwise.

### GetCancelledOk

`func (o *CancelJob200Response) GetCancelledOk() (*bool, bool)`

GetCancelledOk returns a tuple with the Cancelled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCancelled

`func (o *CancelJob200Response) SetCancelled(v bool)`

SetCancelled sets Cancelled field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


