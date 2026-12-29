# \FarlookAPI

All URIs are relative to *https://farlook.invalid*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AuthStatus**](FarlookAPI.md#AuthStatus) | **Get** /v1/auth/status | Check your API key
[**BatchExtract**](FarlookAPI.md#BatchExtract) | **Post** /v1/batch-extract | Extract a list of public pages
[**CallMap**](FarlookAPI.md#CallMap) | **Post** /v1/map | Discover page and sitemap URLs
[**CancelJob**](FarlookAPI.md#CancelJob) | **Post** /v1/jobs/{id}/cancel | Cancel a job
[**Contents**](FarlookAPI.md#Contents) | **Post** /v1/contents | Read archived pages
[**Crawl**](FarlookAPI.md#Crawl) | **Post** /v1/crawl | Read a bounded set of site pages
[**CreateMonitor**](FarlookAPI.md#CreateMonitor) | **Post** /v1/monitors | Schedule page or site checks
[**DataCall**](FarlookAPI.md#DataCall) | **Post** /v1/data/{platform}/{method} | Call a Farlook Data method
[**DataCategories**](FarlookAPI.md#DataCategories) | **Get** /v1/data/categories | Read Data categories
[**DataMethod**](FarlookAPI.md#DataMethod) | **Get** /v1/data/methods/{platform}/{method} | Read Data method
[**DataMethods**](FarlookAPI.md#DataMethods) | **Get** /v1/data/methods | Read Data methods
[**DataPlatform**](FarlookAPI.md#DataPlatform) | **Get** /v1/data/platforms/{platform} | Read Data platform
[**DataPlatforms**](FarlookAPI.md#DataPlatforms) | **Get** /v1/data/platforms | Read Data platforms
[**Extract**](FarlookAPI.md#Extract) | **Post** /v1/extract | Turn a page into readable content
[**GetMonitor**](FarlookAPI.md#GetMonitor) | **Get** /v1/monitors/{id} | Inspect a monitor and its pages
[**Job**](FarlookAPI.md#Job) | **Get** /v1/jobs/{id} | Get a job and its result
[**Jobs**](FarlookAPI.md#Jobs) | **Get** /v1/jobs | List background jobs
[**Logs**](FarlookAPI.md#Logs) | **Get** /v1/logs | List request logs
[**MonitorHistory**](FarlookAPI.md#MonitorHistory) | **Get** /v1/monitors/{id}/history | Read change history and alert status
[**Monitors**](FarlookAPI.md#Monitors) | **Get** /v1/monitors | List workspace monitors
[**RegisterWebhook**](FarlookAPI.md#RegisterWebhook) | **Post** /v1/jobs/{id}/webhook | Register a completion webhook
[**Research**](FarlookAPI.md#Research) | **Post** /v1/research | Generate a source-linked report
[**Rewind**](FarlookAPI.md#Rewind) | **Post** /v1/rewind | Inspect page history
[**Search**](FarlookAPI.md#Search) | **Post** /v1/search | Find pages across the web
[**StopMonitor**](FarlookAPI.md#StopMonitor) | **Delete** /v1/monitors/{id} | Stop a monitor and delete its history
[**Usage**](FarlookAPI.md#Usage) | **Get** /v1/usage | Read your workspace balance
[**WebhookStatus**](FarlookAPI.md#WebhookStatus) | **Get** /v1/jobs/{id}/webhook | Read webhook delivery status



## AuthStatus

> AuthStatus200Response AuthStatus(ctx).Execute()

Check your API key



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.AuthStatus(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.AuthStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AuthStatus`: AuthStatus200Response
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.AuthStatus`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiAuthStatusRequest struct via the builder pattern


### Return type

[**AuthStatus200Response**](AuthStatus200Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## BatchExtract

> Map202Response BatchExtract(ctx).BatchExtractRequest(batchExtractRequest).IdempotencyKey(idempotencyKey).Execute()

Extract a list of public pages



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	batchExtractRequest := *openapiclient.NewBatchExtractRequest([]string{"Urls_example"}) // BatchExtractRequest | 
	idempotencyKey := "idempotencyKey_example" // string | Use a unique key per logical operation and reuse it for retries with identical input. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.BatchExtract(context.Background()).BatchExtractRequest(batchExtractRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.BatchExtract``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BatchExtract`: Map202Response
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.BatchExtract`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiBatchExtractRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **batchExtractRequest** | [**BatchExtractRequest**](BatchExtractRequest.md) |  | 
 **idempotencyKey** | **string** | Use a unique key per logical operation and reuse it for retries with identical input. | 

### Return type

[**Map202Response**](Map202Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CallMap

> Map202Response CallMap(ctx).MapRequest(mapRequest).IdempotencyKey(idempotencyKey).Execute()

Discover page and sitemap URLs



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	mapRequest := *openapiclient.NewMapRequest("Url_example") // MapRequest | 
	idempotencyKey := "idempotencyKey_example" // string | Use a unique key per logical operation and reuse it for retries with identical input. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.CallMap(context.Background()).MapRequest(mapRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.CallMap``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CallMap`: Map202Response
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.CallMap`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCallMapRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **mapRequest** | [**MapRequest**](MapRequest.md) |  | 
 **idempotencyKey** | **string** | Use a unique key per logical operation and reuse it for retries with identical input. | 

### Return type

[**Map202Response**](Map202Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CancelJob

> CancelJob200Response CancelJob(ctx, id).Execute()

Cancel a job



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	id := "id_example" // string | Job ID returned by map, crawl, batch extract or research.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.CancelJob(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.CancelJob``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CancelJob`: CancelJob200Response
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.CancelJob`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | Job ID returned by map, crawl, batch extract or research. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCancelJobRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**CancelJob200Response**](CancelJob200Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## Contents

> Contents200Response Contents(ctx).ContentsRequest(contentsRequest).IdempotencyKey(idempotencyKey).Execute()

Read archived pages



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	contentsRequest := *openapiclient.NewContentsRequest([]string{"Ids_example"}, "SnapshotAsOf_example") // ContentsRequest |
	idempotencyKey := "idempotencyKey_example" // string | Use a unique key per logical operation and reuse it for retries with identical input. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.Contents(context.Background()).ContentsRequest(contentsRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.Contents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `Contents`: Contents200Response
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.Contents`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiContentsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **contentsRequest** | [**ContentsRequest**](ContentsRequest.md) |  |
 **idempotencyKey** | **string** | Use a unique key per logical operation and reuse it for retries with identical input. |

### Return type

[**Contents200Response**](Contents200Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## Crawl

> Map202Response Crawl(ctx).CrawlRequest(crawlRequest).IdempotencyKey(idempotencyKey).Execute()

Read a bounded set of site pages



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	crawlRequest := *openapiclient.NewCrawlRequest("Url_example") // CrawlRequest | 
	idempotencyKey := "idempotencyKey_example" // string | Use a unique key per logical operation and reuse it for retries with identical input. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.Crawl(context.Background()).CrawlRequest(crawlRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.Crawl``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `Crawl`: Map202Response
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.Crawl`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCrawlRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **crawlRequest** | [**CrawlRequest**](CrawlRequest.md) |  | 
 **idempotencyKey** | **string** | Use a unique key per logical operation and reuse it for retries with identical input. | 

### Return type

[**Map202Response**](Map202Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateMonitor

> CreateMonitor201Response CreateMonitor(ctx).CreateMonitorRequest(createMonitorRequest).Execute()

Schedule page or site checks



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	createMonitorRequest := *openapiclient.NewCreateMonitorRequest("Url_example") // CreateMonitorRequest |

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.CreateMonitor(context.Background()).CreateMonitorRequest(createMonitorRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.CreateMonitor``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateMonitor`: CreateMonitor201Response
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.CreateMonitor`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateMonitorRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createMonitorRequest** | [**CreateMonitorRequest**](CreateMonitorRequest.md) |  |

### Return type

[**CreateMonitor201Response**](CreateMonitor201Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DataCall

> map[string]interface{} DataCall(ctx, platform, method).RequestBody(requestBody).IdempotencyKey(idempotencyKey).Execute()

Call a Farlook Data method



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	platform := "platform_example" // string | Platform identifier, e.g. twitter.
	method := "method_example" // string | Method identifier, e.g. profile.
	requestBody := map[string]interface{}{"key": interface{}(123)} // map[string]interface{} |
	idempotencyKey := "idempotencyKey_example" // string | Use a unique key per logical operation and reuse it for retries with identical input. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.DataCall(context.Background(), platform, method).RequestBody(requestBody).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.DataCall``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DataCall`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.DataCall`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**platform** | **string** | Platform identifier, e.g. twitter. |
**method** | **string** | Method identifier, e.g. profile. |

### Other Parameters

Other parameters are passed through a pointer to a apiDataCallRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **requestBody** | **map[string]interface{}** |  |
 **idempotencyKey** | **string** | Use a unique key per logical operation and reuse it for retries with identical input. |

### Return type

**map[string]interface{}**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DataCategories

> map[string]interface{} DataCategories(ctx).Category(category).Platform(platform).Q(q).Limit(limit).Cursor(cursor).Execute()

Read Data categories



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	category := "category_example" // string | Catalog category. (optional)
	platform := "platform_example" // string | Catalog platform. (optional)
	q := "q_example" // string | Catalog q. (optional)
	limit := int32(56) // int32 | Catalog limit. (optional)
	cursor := "cursor_example" // string | Catalog cursor. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.DataCategories(context.Background()).Category(category).Platform(platform).Q(q).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.DataCategories``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DataCategories`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.DataCategories`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDataCategoriesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **category** | **string** | Catalog category. |
 **platform** | **string** | Catalog platform. |
 **q** | **string** | Catalog q. |
 **limit** | **int32** | Catalog limit. |
 **cursor** | **string** | Catalog cursor. |

### Return type

**map[string]interface{}**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DataMethod

> map[string]interface{} DataMethod(ctx, platform, method).Execute()

Read Data method



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	platform := "platform_example" // string | Platform identifier.
	method := "method_example" // string | Method identifier.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.DataMethod(context.Background(), platform, method).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.DataMethod``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DataMethod`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.DataMethod`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**platform** | **string** | Platform identifier. |
**method** | **string** | Method identifier. |

### Other Parameters

Other parameters are passed through a pointer to a apiDataMethodRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

**map[string]interface{}**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DataMethods

> map[string]interface{} DataMethods(ctx).Category(category).Platform(platform).Q(q).Limit(limit).Cursor(cursor).Execute()

Read Data methods



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	category := "category_example" // string | Catalog category. (optional)
	platform := "platform_example" // string | Catalog platform. (optional)
	q := "q_example" // string | Catalog q. (optional)
	limit := int32(56) // int32 | Catalog limit. (optional)
	cursor := "cursor_example" // string | Catalog cursor. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.DataMethods(context.Background()).Category(category).Platform(platform).Q(q).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.DataMethods``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DataMethods`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.DataMethods`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDataMethodsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **category** | **string** | Catalog category. |
 **platform** | **string** | Catalog platform. |
 **q** | **string** | Catalog q. |
 **limit** | **int32** | Catalog limit. |
 **cursor** | **string** | Catalog cursor. |

### Return type

**map[string]interface{}**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DataPlatform

> map[string]interface{} DataPlatform(ctx, platform).Execute()

Read Data platform



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	platform := "platform_example" // string | Platform identifier.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.DataPlatform(context.Background(), platform).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.DataPlatform``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DataPlatform`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.DataPlatform`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**platform** | **string** | Platform identifier. |

### Other Parameters

Other parameters are passed through a pointer to a apiDataPlatformRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

**map[string]interface{}**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DataPlatforms

> map[string]interface{} DataPlatforms(ctx).Category(category).Platform(platform).Q(q).Limit(limit).Cursor(cursor).Execute()

Read Data platforms



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	category := "category_example" // string | Catalog category. (optional)
	platform := "platform_example" // string | Catalog platform. (optional)
	q := "q_example" // string | Catalog q. (optional)
	limit := int32(56) // int32 | Catalog limit. (optional)
	cursor := "cursor_example" // string | Catalog cursor. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.DataPlatforms(context.Background()).Category(category).Platform(platform).Q(q).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.DataPlatforms``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DataPlatforms`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.DataPlatforms`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDataPlatformsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **category** | **string** | Catalog category. |
 **platform** | **string** | Catalog platform. |
 **q** | **string** | Catalog q. |
 **limit** | **int32** | Catalog limit. |
 **cursor** | **string** | Catalog cursor. |

### Return type

**map[string]interface{}**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## Extract

> Extract200Response Extract(ctx).ExtractRequest(extractRequest).IdempotencyKey(idempotencyKey).Execute()

Turn a page into readable content



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	extractRequest := *openapiclient.NewExtractRequest("Url_example") // ExtractRequest | 
	idempotencyKey := "idempotencyKey_example" // string | Use a unique key per logical operation and reuse it for retries with identical input. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.Extract(context.Background()).ExtractRequest(extractRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.Extract``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `Extract`: Extract200Response
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.Extract`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiExtractRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **extractRequest** | [**ExtractRequest**](ExtractRequest.md) |  | 
 **idempotencyKey** | **string** | Use a unique key per logical operation and reuse it for retries with identical input. | 

### Return type

[**Extract200Response**](Extract200Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMonitor

> GetMonitor200Response GetMonitor(ctx, id).Execute()

Inspect a monitor and its pages



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	id := "id_example" // string | Monitor ID returned by creation or listing.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.GetMonitor(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.GetMonitor``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMonitor`: GetMonitor200Response
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.GetMonitor`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | Monitor ID returned by creation or listing. |

### Other Parameters

Other parameters are passed through a pointer to a apiGetMonitorRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**GetMonitor200Response**](GetMonitor200Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## Job

> Map202Response Job(ctx, id).Execute()

Get a job and its result



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	id := "id_example" // string | Job ID returned by map, crawl, batch extract or research.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.Job(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.Job``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `Job`: Map202Response
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.Job`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | Job ID returned by map, crawl, batch extract or research. | 

### Other Parameters

Other parameters are passed through a pointer to a apiJobRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**Map202Response**](Map202Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## Jobs

> Jobs200Response Jobs(ctx).Limit(limit).Cursor(cursor).Type_(type_).Status(status).Execute()

List background jobs



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	limit := int32(56) // int32 | Page size. (optional) (default to 50)
	cursor := "cursor_example" // string | Use next_cursor from the previous response. Newest records first. (optional)
	type_ := "type__example" // string | Filter by operation. (optional)
	status := "status_example" // string | Filter by job status. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.Jobs(context.Background()).Limit(limit).Cursor(cursor).Type_(type_).Status(status).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.Jobs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `Jobs`: Jobs200Response
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.Jobs`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiJobsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** | Page size. | [default to 50]
 **cursor** | **string** | Use next_cursor from the previous response. Newest records first. | 
 **type_** | **string** | Filter by operation. | 
 **status** | **string** | Filter by job status. | 

### Return type

[**Jobs200Response**](Jobs200Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## Logs

> Logs200Response Logs(ctx).Limit(limit).Cursor(cursor).Operation(operation).StatusCode(statusCode).Execute()

List request logs



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	limit := int32(56) // int32 | Page size. (optional) (default to 50)
	cursor := "cursor_example" // string | Use next_cursor from the previous response. Newest records first. (optional)
	operation := "operation_example" // string | Filter by billed operation. (optional)
	statusCode := int32(56) // int32 | Filter by HTTP status. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.Logs(context.Background()).Limit(limit).Cursor(cursor).Operation(operation).StatusCode(statusCode).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.Logs``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `Logs`: Logs200Response
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.Logs`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiLogsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** | Page size. | [default to 50]
 **cursor** | **string** | Use next_cursor from the previous response. Newest records first. | 
 **operation** | **string** | Filter by billed operation. | 
 **statusCode** | **int32** | Filter by HTTP status. | 

### Return type

[**Logs200Response**](Logs200Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorHistory

> MonitorHistory200Response MonitorHistory(ctx, id).Before(before).Execute()

Read change history and alert status



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	id := "id_example" // string | Monitor ID returned by creation or listing.
	before := int32(56) // int32 | Exclusive cursor from next_before. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.MonitorHistory(context.Background(), id).Before(before).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.MonitorHistory``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorHistory`: MonitorHistory200Response
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.MonitorHistory`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | Monitor ID returned by creation or listing. |

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorHistoryRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **before** | **int32** | Exclusive cursor from next_before. |

### Return type

[**MonitorHistory200Response**](MonitorHistory200Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## Monitors

> Monitors200Response Monitors(ctx).Execute()

List workspace monitors



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.Monitors(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.Monitors``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `Monitors`: Monitors200Response
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.Monitors`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorsRequest struct via the builder pattern


### Return type

[**Monitors200Response**](Monitors200Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RegisterWebhook

> WebhookStatus200Response RegisterWebhook(ctx, id).RegisterWebhookRequest(registerWebhookRequest).IdempotencyKey(idempotencyKey).Execute()

Register a completion webhook



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	id := "id_example" // string | Job ID returned by map, crawl, batch extract or research.
	registerWebhookRequest := *openapiclient.NewRegisterWebhookRequest("Url_example", "Secret_example") // RegisterWebhookRequest | 
	idempotencyKey := "idempotencyKey_example" // string | Use a unique key per logical operation and reuse it for retries with identical input. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.RegisterWebhook(context.Background(), id).RegisterWebhookRequest(registerWebhookRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.RegisterWebhook``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RegisterWebhook`: WebhookStatus200Response
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.RegisterWebhook`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | Job ID returned by map, crawl, batch extract or research. | 

### Other Parameters

Other parameters are passed through a pointer to a apiRegisterWebhookRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **registerWebhookRequest** | [**RegisterWebhookRequest**](RegisterWebhookRequest.md) |  | 
 **idempotencyKey** | **string** | Use a unique key per logical operation and reuse it for retries with identical input. | 

### Return type

[**WebhookStatus200Response**](WebhookStatus200Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## Research

> Map202Response Research(ctx).ResearchRequest(researchRequest).IdempotencyKey(idempotencyKey).Execute()

Generate a source-linked report



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	researchRequest := *openapiclient.NewResearchRequest("Query_example") // ResearchRequest | 
	idempotencyKey := "idempotencyKey_example" // string | Use a unique key per logical operation and reuse it for retries with identical input. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.Research(context.Background()).ResearchRequest(researchRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.Research``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `Research`: Map202Response
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.Research`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiResearchRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **researchRequest** | [**ResearchRequest**](ResearchRequest.md) |  | 
 **idempotencyKey** | **string** | Use a unique key per logical operation and reuse it for retries with identical input. | 

### Return type

[**Map202Response**](Map202Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## Rewind

> Rewind200Response Rewind(ctx).RewindRequest(rewindRequest).IdempotencyKey(idempotencyKey).Execute()

Inspect page history



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	rewindRequest := *openapiclient.NewRewindRequest("Url_example") // RewindRequest |
	idempotencyKey := "idempotencyKey_example" // string | Use a unique key per logical operation and reuse it for retries with identical input. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.Rewind(context.Background()).RewindRequest(rewindRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.Rewind``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `Rewind`: Rewind200Response
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.Rewind`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiRewindRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **rewindRequest** | [**RewindRequest**](RewindRequest.md) |  |
 **idempotencyKey** | **string** | Use a unique key per logical operation and reuse it for retries with identical input. |

### Return type

[**Rewind200Response**](Rewind200Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## Search

> Search200Response Search(ctx).SearchRequest(searchRequest).IdempotencyKey(idempotencyKey).Execute()

Find pages across the web



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	searchRequest := *openapiclient.NewSearchRequest("Query_example") // SearchRequest | 
	idempotencyKey := "idempotencyKey_example" // string | Use a unique key per logical operation and reuse it for retries with identical input. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.Search(context.Background()).SearchRequest(searchRequest).IdempotencyKey(idempotencyKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.Search``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `Search`: Search200Response
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.Search`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchRequest** | [**SearchRequest**](SearchRequest.md) |  | 
 **idempotencyKey** | **string** | Use a unique key per logical operation and reuse it for retries with identical input. | 

### Return type

[**Search200Response**](Search200Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## StopMonitor

> StopMonitor200Response StopMonitor(ctx, id).Execute()

Stop a monitor and delete its history



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	id := "id_example" // string | Monitor ID returned by creation or listing.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.StopMonitor(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.StopMonitor``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `StopMonitor`: StopMonitor200Response
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.StopMonitor`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | Monitor ID returned by creation or listing. |

### Other Parameters

Other parameters are passed through a pointer to a apiStopMonitorRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**StopMonitor200Response**](StopMonitor200Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## Usage

> Usage200Response Usage(ctx).Execute()

Read your workspace balance



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.Usage(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.Usage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `Usage`: Usage200Response
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.Usage`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiUsageRequest struct via the builder pattern


### Return type

[**Usage200Response**](Usage200Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## WebhookStatus

> WebhookStatus200Response WebhookStatus(ctx, id).Execute()

Read webhook delivery status



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/farlookhq/farlook-go"
)

func main() {
	id := "id_example" // string | Job ID returned by map, crawl, batch extract or research.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.FarlookAPI.WebhookStatus(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `FarlookAPI.WebhookStatus``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `WebhookStatus`: WebhookStatus200Response
	fmt.Fprintf(os.Stdout, "Response from `FarlookAPI.WebhookStatus`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **string** | Job ID returned by map, crawl, batch extract or research. | 

### Other Parameters

Other parameters are passed through a pointer to a apiWebhookStatusRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**WebhookStatus200Response**](WebhookStatus200Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

