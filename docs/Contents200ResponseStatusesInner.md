# Contents200ResponseStatusesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  |
**Status** | **string** |  |
**Source** | Pointer to **string** |  | [optional]
**Error** | Pointer to [**Contents200ResponseStatusesInnerError**](Contents200ResponseStatusesInnerError.md) |  | [optional]

## Methods

### NewContents200ResponseStatusesInner

`func NewContents200ResponseStatusesInner(id string, status string, ) *Contents200ResponseStatusesInner`

NewContents200ResponseStatusesInner instantiates a new Contents200ResponseStatusesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContents200ResponseStatusesInnerWithDefaults

`func NewContents200ResponseStatusesInnerWithDefaults() *Contents200ResponseStatusesInner`

NewContents200ResponseStatusesInnerWithDefaults instantiates a new Contents200ResponseStatusesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Contents200ResponseStatusesInner) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Contents200ResponseStatusesInner) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Contents200ResponseStatusesInner) SetId(v string)`

SetId sets Id field to given value.


### GetStatus

`func (o *Contents200ResponseStatusesInner) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *Contents200ResponseStatusesInner) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *Contents200ResponseStatusesInner) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetSource

`func (o *Contents200ResponseStatusesInner) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *Contents200ResponseStatusesInner) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *Contents200ResponseStatusesInner) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *Contents200ResponseStatusesInner) HasSource() bool`

HasSource returns a boolean if a field has been set.

### GetError

`func (o *Contents200ResponseStatusesInner) GetError() Contents200ResponseStatusesInnerError`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *Contents200ResponseStatusesInner) GetErrorOk() (*Contents200ResponseStatusesInnerError, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *Contents200ResponseStatusesInner) SetError(v Contents200ResponseStatusesInnerError)`

SetError sets Error field to given value.

### HasError

`func (o *Contents200ResponseStatusesInner) HasError() bool`

HasError returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
