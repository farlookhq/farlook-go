# Map202ResponseJob

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Type** | **string** |  | 
**Status** | **string** |  | 
**CreditsReserved** | **int32** |  | 
**CreditsCharged** | **int32** |  | 
**CreatedAt** | **time.Time** |  | 
**UpdatedAt** | **time.Time** |  | 
**Result** | Pointer to **map[string]interface{}** | Present after success. The result shape depends on job type. | [optional] 
**Error** | Pointer to **string** | Present when the job has an error. | [optional] 

## Methods

### NewMap202ResponseJob

`func NewMap202ResponseJob(id string, type_ string, status string, creditsReserved int32, creditsCharged int32, createdAt time.Time, updatedAt time.Time, ) *Map202ResponseJob`

NewMap202ResponseJob instantiates a new Map202ResponseJob object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMap202ResponseJobWithDefaults

`func NewMap202ResponseJobWithDefaults() *Map202ResponseJob`

NewMap202ResponseJobWithDefaults instantiates a new Map202ResponseJob object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Map202ResponseJob) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Map202ResponseJob) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Map202ResponseJob) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *Map202ResponseJob) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Map202ResponseJob) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Map202ResponseJob) SetType(v string)`

SetType sets Type field to given value.


### GetStatus

`func (o *Map202ResponseJob) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *Map202ResponseJob) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *Map202ResponseJob) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetCreditsReserved

`func (o *Map202ResponseJob) GetCreditsReserved() int32`

GetCreditsReserved returns the CreditsReserved field if non-nil, zero value otherwise.

### GetCreditsReservedOk

`func (o *Map202ResponseJob) GetCreditsReservedOk() (*int32, bool)`

GetCreditsReservedOk returns a tuple with the CreditsReserved field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreditsReserved

`func (o *Map202ResponseJob) SetCreditsReserved(v int32)`

SetCreditsReserved sets CreditsReserved field to given value.


### GetCreditsCharged

`func (o *Map202ResponseJob) GetCreditsCharged() int32`

GetCreditsCharged returns the CreditsCharged field if non-nil, zero value otherwise.

### GetCreditsChargedOk

`func (o *Map202ResponseJob) GetCreditsChargedOk() (*int32, bool)`

GetCreditsChargedOk returns a tuple with the CreditsCharged field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreditsCharged

`func (o *Map202ResponseJob) SetCreditsCharged(v int32)`

SetCreditsCharged sets CreditsCharged field to given value.


### GetCreatedAt

`func (o *Map202ResponseJob) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *Map202ResponseJob) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *Map202ResponseJob) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.


### GetUpdatedAt

`func (o *Map202ResponseJob) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *Map202ResponseJob) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *Map202ResponseJob) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.


### GetResult

`func (o *Map202ResponseJob) GetResult() map[string]interface{}`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *Map202ResponseJob) GetResultOk() (*map[string]interface{}, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *Map202ResponseJob) SetResult(v map[string]interface{})`

SetResult sets Result field to given value.

### HasResult

`func (o *Map202ResponseJob) HasResult() bool`

HasResult returns a boolean if a field has been set.

### GetError

`func (o *Map202ResponseJob) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *Map202ResponseJob) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *Map202ResponseJob) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *Map202ResponseJob) HasError() bool`

HasError returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


