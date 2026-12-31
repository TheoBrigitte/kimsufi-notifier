package kimsufi

import (
	"net/http"

	"github.com/ovh/go-ovh/ovh"
)

// Option configures a Service or a MultiService.
type Option func(*options)

type options struct {
	httpClient *http.Client
}

// WithHTTPClient sets the HTTP client used to call the OVH API.
// Services created by WithAuth use it too.
// The client is copied. Its Timeout has no effect, because go-ovh sets its own on every request.
// If nil the default HTTP client is used.
func WithHTTPClient(client *http.Client) Option {
	return func(o *options) {
		o.httpClient = client
	}
}

// setHTTPClient gives c its own copy of httpClient.
// go-ovh writes the Timeout of its HTTP client on every request, so OVH clients must not share one.
func setHTTPClient(c *ovh.Client, httpClient *http.Client) {
	if httpClient == nil {
		return
	}

	clone := *httpClient
	c.Client = &clone
}
