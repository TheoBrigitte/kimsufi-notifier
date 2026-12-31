package kimsufi

import (
	"net/http"
	"sync"

	"github.com/ovh/go-ovh/ovh"
)

// client is an ovh.Client that is safe for concurrent requests.
//
// ovh.Client.NewRequest writes the Timeout of its HTTP client on every request,
// which is a data race when requests run concurrently.
// client builds requests one at a time, and sends them with a separate HTTP client.
//
// The methods below hide those of ovh.Client. Use only these to send requests.
//
// TODO: remove this type and use ovh.Client directly once this go-ovh fix is released:
// https://github.com/ovh/go-ovh/pull/98
type client struct {
	*ovh.Client

	// mu protects the HTTP client of ovh.Client.
	mu sync.Mutex
	// sender sends the requests. It never changes.
	sender *http.Client
}

// newClient creates a client for the given endpoint URL.
// httpClient is optional and is copied, if nil the default HTTP client is used.
func newClient(endpoint, appKey, appSecret, consumerKey string, httpClient *http.Client) (*client, error) {
	c, err := ovh.NewClient(endpoint, appKey, appSecret, consumerKey)
	if err != nil {
		return nil, err
	}

	if httpClient == nil {
		httpClient = &http.Client{}
	}

	builder, sender := *httpClient, *httpClient
	c.Client = &builder
	sender.Timeout = c.Timeout

	return &client{Client: c, sender: &sender}, nil
}

// CallAPI does the same as ovh.Client.CallAPI.
func (c *client) CallAPI(method, path string, reqBody, resType any, needAuth bool) error {
	req, err := c.newRequest(method, path, reqBody, needAuth)
	if err != nil {
		return err
	}

	if c.Logger != nil {
		c.Logger.LogRequest(req)
	}
	resp, err := c.sender.Do(req)
	if err != nil {
		return err
	}
	if c.Logger != nil {
		c.Logger.LogResponse(resp)
	}

	return c.UnmarshalResponse(resp, resType)
}

// newRequest builds a request. The first signed request also reads the OVH time.
func (c *client) newRequest(method, path string, reqBody any, needAuth bool) (*http.Request, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.NewRequest(method, path, reqBody, needAuth)
}

func (c *client) Get(path string, resType any) error {
	return c.CallAPI(http.MethodGet, path, nil, resType, true)
}

func (c *client) GetUnAuth(path string, resType any) error {
	return c.CallAPI(http.MethodGet, path, nil, resType, false)
}

func (c *client) Post(path string, reqBody, resType any) error {
	return c.CallAPI(http.MethodPost, path, reqBody, resType, true)
}

func (c *client) PostUnAuth(path string, reqBody, resType any) error {
	return c.CallAPI(http.MethodPost, path, reqBody, resType, false)
}

func (c *client) DeleteUnAuth(path string, resType any) error {
	return c.CallAPI(http.MethodDelete, path, nil, resType, false)
}
