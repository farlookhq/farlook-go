# MonitorHistory200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Changes** | [**[]MonitorHistory200ResponseChangesInner**](MonitorHistory200ResponseChangesInner.md) |  |
**NextBefore** | **NullableInt32** |  |

## Methods

### NewMonitorHistory200Response

`func NewMonitorHistory200Response(changes []MonitorHistory200ResponseChangesInner, nextBefore NullableInt32, ) *MonitorHistory200Response`

NewMonitorHistory200Response instantiates a new MonitorHistory200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorHistory200ResponseWithDefaults

`func NewMonitorHistory200ResponseWithDefaults() *MonitorHistory200Response`

NewMonitorHistory200ResponseWithDefaults instantiates a new MonitorHistory200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChanges

`func (o *MonitorHistory200Response) GetChanges() []MonitorHistory200ResponseChangesInner`

GetChanges returns the Changes field if non-nil, zero value otherwise.

### GetChangesOk

`func (o *MonitorHistory200Response) GetChangesOk() (*[]MonitorHistory200ResponseChangesInner, bool)`

GetChangesOk returns a tuple with the Changes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChanges

`func (o *MonitorHistory200Response) SetChanges(v []MonitorHistory200ResponseChangesInner)`

SetChanges sets Changes field to given value.


### GetNextBefore

`func (o *MonitorHistory200Response) GetNextBefore() int32`

GetNextBefore returns the NextBefore field if non-nil, zero value otherwise.

### GetNextBeforeOk

`func (o *MonitorHistory200Response) GetNextBeforeOk() (*int32, bool)`

GetNextBeforeOk returns a tuple with the NextBefore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextBefore

`func (o *MonitorHistory200Response) SetNextBefore(v int32)`

SetNextBefore sets NextBefore field to given value.


### SetNextBeforeNil

`func (o *MonitorHistory200Response) SetNextBeforeNil(b bool)`

 SetNextBeforeNil sets the value for NextBefore to be an explicit nil

### UnsetNextBefore
`func (o *MonitorHistory200Response) UnsetNextBefore()`

UnsetNextBefore ensures that no value is present for NextBefore, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
