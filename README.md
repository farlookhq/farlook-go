![Farlook](https://raw.githubusercontent.com/farlookhq/farlook-go/main/banner.png)

# Farlook for Go

Search the web, turn pages into Markdown, and build reports with source links from Go.

**Go 1.23+** · [API reference](https://farlook.dev/docs/search) · [Client methods](docs/FarlookAPI.md) · [Releases](https://github.com/farlookhq/farlook-go/releases) · [Other SDKs](https://farlook.dev/docs/sdks)

## Connect your workspace

Create a [workspace key](https://farlook.dev/dashboard/keys) with the `usage` scope.
The first example reads your remaining credits without spending any.

```bash
export FARLOOK_BASE_URL="https://farlook.dev"
export FARLOOK_API_KEY="your-workspace-key"
```

Keep the key on your server. The client adds `/v1` to the base URL.

## Install

```bash
go get github.com/farlookhq/farlook-go@v0.1.0
```

## Read your balance

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    farlook "github.com/farlookhq/farlook-go"
)

func main() {
    cfg := farlook.NewConfiguration()
    cfg.Servers[0].URL = os.Getenv("FARLOOK_BASE_URL")
    ctx := context.WithValue(context.Background(), farlook.ContextAccessToken, os.Getenv("FARLOOK_API_KEY"))
    usage, _, err := farlook.NewAPIClient(cfg).FarlookAPI.Usage(ctx).Execute()
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(usage.Credits)
}
```

## What you can build

| Task | Go methods | Returns |
| :--- | :--- | :--- |
| [Find relevant pages](https://farlook.dev/docs/search) | `Search` | Ranked results and excerpts |
| [Read one page](https://farlook.dev/docs/extract) | `Extract` | Markdown, text, HTML or structured JSON |
| [Discover URLs](https://farlook.dev/docs/map) | `CallMap` | Background job |
| [Read multiple pages](https://farlook.dev/docs/crawl) | `Crawl` · `BatchExtract` | Background job |
| [Write a sourced report](https://farlook.dev/docs/research) | `Research` | Background job |
| [Manage jobs](https://farlook.dev/docs/async-jobs) | `Jobs` · `Job` · `CancelJob` | Status, results or cancellation |
| [Track delivery](https://farlook.dev/docs/register-webhook) | `RegisterWebhook` · `WebhookStatus` | Webhook delivery status |
| [Check usage](https://farlook.dev/docs/usage) | `Usage` · `Logs` | Balance and request history |

## Working with jobs

Save `job.id` from the submission. Poll `Job` with that ID and a delay between requests,
or register a webhook. Read `job.result` on `succeeded`. Stop polling on `failed` or `cancelled`.
The key needs the `jobs` scope to read a job.

## Troubleshooting

| HTTP | What to check |
| --- | --- |
| `401` / `403` | Verify the key is active and has the [required scope](https://farlook.dev/docs/authentication). |
| `402` | Check the workspace balance and [credit costs](https://farlook.dev/docs/credits). |
| `429` | Wait for `Retry-After` before retrying. |

For retries of the same submission, reuse its `Idempotency-Key` and keep the payload identical.
Use a fresh key for a new submission. [Error reference](https://farlook.dev/docs/errors)
