package kimsufi

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// recorder is an HTTP transport that answers every request without network access.
type recorder struct {
	mu       sync.Mutex
	requests []*http.Request
}

func (r *recorder) RoundTrip(req *http.Request) (*http.Response, error) {
	r.mu.Lock()
	r.requests = append(r.requests, req)
	r.mu.Unlock()

	body := "{}"
	if strings.HasSuffix(req.URL.Path, "/auth/time") {
		body = "946684800"
	}

	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    req,
	}, nil
}

func (r *recorder) hosts() []string {
	var hosts []string
	for _, req := range r.requests {
		hosts = append(hosts, req.URL.Host)
	}
	return hosts
}

func TestWithHTTPClientMultiService(t *testing.T) {
	transport := &recorder{}
	client := &http.Client{Transport: transport, Timeout: time.Second}

	m, err := NewMultiService(nil, nil, WithHTTPClient(client))
	if err != nil {
		t.Fatalf("NewMultiService failed: %v", err)
	}

	for _, endpoint := range []string{"ovh-eu", "ovh-ca", "ovh-us"} {
		if _, err := m.Endpoint(endpoint).ListServers("FR"); err != nil {
			t.Fatalf("ListServers failed for %s: %v", endpoint, err)
		}
	}

	expected := []string{"eu.api.ovh.com", "ca.api.ovh.com", "api.us.ovhcloud.com"}
	if hosts := transport.hosts(); !slices.Equal(hosts, expected) {
		t.Errorf("expected requests to %v, got %v", expected, hosts)
	}
	if client.Timeout != time.Second {
		t.Errorf("expected the given client to stay unchanged, got timeout %s", client.Timeout)
	}
}

func TestWithHTTPClientWithAuth(t *testing.T) {
	transport := &recorder{}

	s, err := NewService("ovh-eu", nil, nil, WithHTTPClient(&http.Client{Transport: transport}))
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}

	auth, err := s.WithAuth("key", "secret", "consumer")
	if err != nil {
		t.Fatalf("WithAuth failed: %v", err)
	}
	if auth.client.Client == s.client.Client {
		t.Error("expected the authenticated service to have its own copy of the HTTP client")
	}

	if _, err := auth.GetCurrentCredential(); err != nil {
		t.Fatalf("GetCurrentCredential failed: %v", err)
	}

	if len(transport.requests) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(transport.requests))
	}
	if signature := transport.requests[1].Header.Get("X-Ovh-Signature"); signature == "" {
		t.Error("expected the request to be signed")
	}
}

func TestWithHTTPClientNil(t *testing.T) {
	s, err := NewService("ovh-eu", nil, nil, WithHTTPClient(nil))
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}

	if s.client.Client == nil {
		t.Error("expected the default HTTP client")
	}
}
