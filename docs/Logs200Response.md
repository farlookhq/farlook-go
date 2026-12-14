# Logs200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Logs** | [**[]Logs200ResponseLogsInner**](Logs200ResponseLogsInner.md) |  | 
**NextCursor** | **NullableString** |  | 

## Methods

### NewLogs200Response

`func NewLogs200Response(logs []Logs200ResponseLogsInner, nextCursor NullableString, ) *Logs200Response`

NewLogs200Response instantiates a new Logs200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLogs200ResponseWithDefaults

`func NewLogs200ResponseWithDefaults() *Logs200Response`

NewLogs200ResponseWithDefaults instantiates a new Logs200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLogs

`func (o *Logs200Response) GetLogs() []Logs200ResponseLogsInner`

GetLogs returns the Logs field if non-nil, zero value otherwise.

### GetLogsOk

`func (o *Logs200Response) GetLogsOk() (*[]Logs200ResponseLogsInner, bool)`

GetLogsOk returns a tuple with the Logs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogs

`func (o *Logs200Response) SetLogs(v []Logs200ResponseLogsInner)`

SetLogs sets Logs field to given value.


### GetNextCursor

`func (o *Logs200Response) GetNextCursor() string`

GetNextCursor returns the NextCursor field if non-nil, zero value otherwise.

### GetNextCursorOk

`func (o *Logs200Response) GetNextCursorOk() (*string, bool)`

GetNextCursorOk returns a tuple with the NextCursor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextCursor

`func (o *Logs200Response) SetNextCursor(v string)`

SetNextCursor sets NextCursor field to given value.


### SetNextCursorNil

`func (o *Logs200Response) SetNextCursorNil(b bool)`

 SetNextCursorNil sets the value for NextCursor to be an explicit nil

### UnsetNextCursor
`func (o *Logs200Response) UnsetNextCursor()`

UnsetNextCursor ensures that no value is present for NextCursor, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


