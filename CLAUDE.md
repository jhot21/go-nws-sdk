# [ServiceName] API Client

Go API client for [ServiceName]. Built on [`github.com/jhot21/go-sdk-base`](https://github.com/jhot21/go-sdk-base).

Module path: `[module-path]`

## Structure

```
[service-name]/
├── client.go        # Client struct, New(), constructor
├── structs.go       # Request/response types
├── api.go           # API methods (or split by resource)
└── api_test.go      # Tests using testutil.NewTestServer
```

## Client Pattern

```go
import (
    "github.com/jhot21/go-sdk-base/httpclient"
    "github.com/jhot21/go-sdk-base/env"
)

type Client struct {
    client *httpclient.Client
}

func New(baseURL string) *Client {
    return &Client{
        client: httpclient.New(baseURL,
            httpclient.WithBearerToken(env.MustGet("SERVICE_TOKEN")),
        ),
    }
}
```

## API Method Pattern

```go
func (c *Client) GetThing(id string) (Thing, error) {
    var result Thing
    return result, c.client.Get("things/"+id, &result)
}

func (c *Client) CreateThing(req CreateThingRequest) (Thing, error) {
    var result Thing
    return result, c.client.Post("things", req, &result)
}

func (c *Client) DeleteThing(id string) error {
    return c.client.Delete("things/"+id, nil)
}
```

## RequestOption Pattern

Define API-specific options using `httpclient.RequestOption`:

```go
import "github.com/go-resty/resty/v2"

func WithFilter(key, value string) httpclient.RequestOption {
    return func(r *resty.Request) {
        r.SetQueryParam(key, value)
    }
}
```

## Error Handling

All methods return `*apierror.APIError` for non-2xx responses:

```go
import (
    "errors"
    "github.com/jhot21/go-sdk-base/apierror"
)

var apiErr *apierror.APIError
if errors.As(err, &apiErr) {
    if apiErr.IsUnauthorized() { /* re-auth */ }
    if apiErr.IsNotFound()     { /* handle missing resource */ }
    if apiErr.IsServerError()  { /* server-side failure */ }
}
```

## Testing Pattern

```go
import (
    "net/http"
    "testing"
    "github.com/jhot21/go-sdk-base/testutil"
)

func TestGetThing(t *testing.T) {
    base := testutil.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.Write([]byte(`{"id":"1","name":"widget"}`))
    }))
    c := &Client{client: base}

    thing, err := c.GetThing("1")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    // assert thing fields...
}
```

## Auth

Choose one `ClientOption` in `New()`:

| Auth type | Option |
|-----------|--------|
| Bearer token | `httpclient.WithBearerToken(token)` |
| API key header | `httpclient.WithAPIKey("X-API-Key", key)` |
| Basic auth | `httpclient.WithBasicAuth(user, pass)` |
| Custom header | `httpclient.WithHeader("X-Custom", val)` |
| Cookie/OAuth/other | Call `client.Resty()` directly |

## Escape Hatch

For anything not covered by `httpclient` methods (cookies, TLS, retry, middleware):

```go
c.client.Resty().SetRetryCount(3)
```

## Checklist: Before Implementing Any Helper

- [ ] Does `httpclient` already have an option for this? (`WithBearerToken`, `WithAPIKey`, etc.)
- [ ] Does `apierror` already have a status helper? (`IsNotFound`, `IsUnauthorized`, `IsServerError`)
- [ ] Does `env` already cover this? (`GetWithDefault`, `MustGet`)
- [ ] Does `testutil.NewTestServer` cover the test setup?

Only add helpers that are truly specific to this API.

## Running Tests

```bash
go test ./...
```
