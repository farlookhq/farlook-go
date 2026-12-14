# Jobs200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Jobs** | [**[]Map202ResponseJob**](Map202ResponseJob.md) |  | 
**NextCursor** | **NullableString** |  | 

## Methods

### NewJobs200Response

`func NewJobs200Response(jobs []Map202ResponseJob, nextCursor NullableString, ) *Jobs200Response`

NewJobs200Response instantiates a new Jobs200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewJobs200ResponseWithDefaults

`func NewJobs200ResponseWithDefaults() *Jobs200Response`

NewJobs200ResponseWithDefaults instantiates a new Jobs200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetJobs

`func (o *Jobs200Response) GetJobs() []Map202ResponseJob`

GetJobs returns the Jobs field if non-nil, zero value otherwise.

### GetJobsOk

`func (o *Jobs200Response) GetJobsOk() (*[]Map202ResponseJob, bool)`

GetJobsOk returns a tuple with the Jobs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJobs

`func (o *Jobs200Response) SetJobs(v []Map202ResponseJob)`

SetJobs sets Jobs field to given value.


### GetNextCursor

`func (o *Jobs200Response) GetNextCursor() string`

GetNextCursor returns the NextCursor field if non-nil, zero value otherwise.

### GetNextCursorOk

`func (o *Jobs200Response) GetNextCursorOk() (*string, bool)`

GetNextCursorOk returns a tuple with the NextCursor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextCursor

`func (o *Jobs200Response) SetNextCursor(v string)`

SetNextCursor sets NextCursor field to given value.


### SetNextCursorNil

`func (o *Jobs200Response) SetNextCursorNil(b bool)`

 SetNextCursorNil sets the value for NextCursor to be an explicit nil

### UnsetNextCursor
`func (o *Jobs200Response) UnsetNextCursor()`

UnsetNextCursor ensures that no value is present for NextCursor, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


