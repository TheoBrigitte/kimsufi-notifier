package kimsufi

import (
	"net/http"
	"sync"
	"testing"
	"time"
)

// TestConcurrentRequests fails with the race detector when requests share an HTTP client that changes.
func TestConcurrentRequests(t *testing.T) {
	s, err := NewService("ovh-eu", nil, nil, WithHTTPClient(&http.Client{Transport: &recorder{}}))
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}
	auth, err := s.WithAuth("key", "secret", "consumer")
	if err != nil {
		t.Fatalf("WithAuth failed: %v", err)
	}

	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if _, err := s.ListServers("FR"); err != nil {
				t.Errorf("ListServers failed: %v", err)
			}
		})
		wg.Go(func() {
			if _, err := auth.GetCurrentCredential(); err != nil {
				t.Errorf("GetCurrentCredential failed: %v", err)
			}
		})
		wg.Go(func() {
			if _, err := s.WithAuth("key", "secret", "consumer"); err != nil {
				t.Errorf("WithAuth failed: %v", err)
			}
		})
	}
	wg.Wait()
}

func TestRequestTimeout(t *testing.T) {
	s, err := NewService("ovh-eu", nil, nil, WithHTTPClient(&http.Client{Timeout: time.Second}))
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}

	if s.client.sender.Timeout != s.client.Timeout {
		t.Errorf("expected the go-ovh timeout %s, got %s", s.client.Timeout, s.client.sender.Timeout)
	}
}
