// client.go
package nws

import (
	"strconv"

	"codeberg.org/jhot/go-sdk-base/httpclient"
	"github.com/go-resty/resty/v2"
)

// Client is an NWS API client.
type Client struct {
	client *httpclient.Client
}

// New creates an NWS API client.
// userAgent is required by NWS policy: https://www.weather.gov/documentation/services-web-api
// Format: "(app-name, contact@email.com)"
func New(userAgent string) *Client {
	return &Client{
		client: httpclient.New("https://api.weather.gov",
			httpclient.WithHeader("User-Agent", userAgent),
			httpclient.WithHeader("Accept", "application/geo+json, application/ld+json"),
		),
	}
}

// Limit returns a RequestOption that sets the ?limit= query parameter.
func Limit(n int) httpclient.RequestOption {
	return func(r *resty.Request) {
		r.SetQueryParam("limit", strconv.Itoa(n))
	}
}
