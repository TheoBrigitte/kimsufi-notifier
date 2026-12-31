package kimsufi

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/ovh/go-ovh/ovh"
	"github.com/patrickmn/go-cache"
	log "github.com/sirupsen/logrus"

	kimsufiauthentication "github.com/TheoBrigitte/kimsufi-notifier/pkg/kimsufi/authentication"
	kimsufiavailability "github.com/TheoBrigitte/kimsufi-notifier/pkg/kimsufi/availability"
	kimsuficatalog "github.com/TheoBrigitte/kimsufi-notifier/pkg/kimsufi/catalog"
)

// MultiService is a map of OVH endpoints to Services.
type MultiService map[string]Service

// Service is a wrapper around ovh.Client
// with optional caching and logging.
type Service struct {
	cache  *cache.Cache
	client *ovh.Client
	logger *Logger

	// httpClient is the HTTP client given by WithHTTPClient, or nil.
	// It is never used for requests, only copied into OVH clients.
	httpClient *http.Client
}

// NewMultiService creates a new MultiService
// with a Service for each OVH endpoint.
// opts apply to every Service.
func NewMultiService(l *log.Logger, c *cache.Cache, opts ...Option) (MultiService, error) {
	m := make(MultiService, 0)

	for _, endpoint := range GetOVHEndpoints() {
		s, err := NewService(endpoint, l, c, opts...)
		if err != nil {
			log.Errorf("failed to create OVH client for %s: %v", endpoint, err)
			return nil, err
		}

		m[endpoint] = *s
	}

	return m, nil
}

// Endpoint returns the Service for the given endpoint.
func (m MultiService) Endpoint(endpoint string) *Service {
	s, found := m[endpoint]
	if !found {
		return nil
	}

	return &s
}

// NewService creates a new Service for the given endpoint.
// logger is optional, if nil a no-op logger will be used.
// c is optional, if nil no caching will be used.
func NewService(endpoint string, logger *log.Logger, c *cache.Cache, opts ...Option) (*Service, error) {
	e, found := ovh.Endpoints[endpoint]
	if !found {
		return nil, fmt.Errorf("invalid endpoint %s", endpoint)
	}

	client, err := ovh.NewClient(e, "none", "none", "none")
	if err != nil {
		return nil, err
	}

	var o options
	for _, opt := range opts {
		opt(&o)
	}
	setHTTPClient(client, o.httpClient)

	s := &Service{
		cache:  c,
		client: client,
		logger: NewRequestLogger(logger),

		httpClient: o.httpClient,
	}

	client.Logger = s.logger

	return s, nil
}

// GetOVHEndpoints returns a list of OVH endpoints.
// It keeps only the ones starting with "ovh-".
func GetOVHEndpoints() []string {
	endpoints := slices.Sorted(maps.Keys(ovh.Endpoints))
	endpoints = slices.DeleteFunc(endpoints, func(s string) bool {
		return !strings.HasPrefix(s, "ovh-")
	})

	return endpoints
}

// GetAvailabilities returns servers availabilities.
// datacenters is a list of datacenters to filter on.
// planCode is the plan code to filter on.
// options is a map of additional query parameters.
// see https://eu.api.ovh.com/console/?section=%2Fdedicated%2Fserver&branch=v1#get-/dedicated/server/datacenter/availabilities
func (s *Service) GetAvailabilities(datacenters []string, planCode string, options map[string]string) (*kimsufiavailability.Availabilities, error) {
	path := "/dedicated/server/datacenter/availabilities"

	queryArgs := make(map[string]string)
	if len(datacenters) > 0 {
		queryArgs["datacenters"] = strings.Join(datacenters, ",")
	}
	if planCode != "" {
		queryArgs["planCode"] = planCode
	}
	maps.Copy(queryArgs, options)

	var availabilities *kimsufiavailability.Availabilities
	err := s.request(http.MethodGet, path, queryArgs, nil, &availabilities, false)
	if err != nil {
		return nil, err
	}

	return availabilities, nil
}

// ListServers returns the catalog for the given OVH subsidiary.
// ovhSubsidiary is the country code to filter on, given in a two-letter format.
// see https://eu.api.ovh.com/console/?section=%2Forder&branch=v1#get-/order/catalog/public/eco
func (s *Service) ListServers(ovhSubsidiary string) (*kimsuficatalog.Catalog, error) {
	path := "/order/catalog/public/eco"

	queryArgs := map[string]string{
		"ovhSubsidiary": ovhSubsidiary,
	}

	var catalog *kimsuficatalog.Catalog
	err := s.request(http.MethodGet, path, queryArgs, nil, &catalog, false)
	if err != nil {
		return nil, err
	}

	return catalog, nil
}

// GetAuthDetails performs a test API request to check if the client is authenticated.
func (s *Service) GetAuthDetails() error {
	path := "/auth/details"

	err := s.client.Get(path, nil)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) GetCurrentCredential() (*kimsufiauthentication.CurrentCredentialResponse, error) {
	path := "/auth/currentCredential"

	var resp kimsufiauthentication.CurrentCredentialResponse
	err := s.client.Get(path, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// WithAuth returns a new authenticated Service with the given credentials.
// It uses the HTTP client given by WithHTTPClient, if any.
func (s *Service) WithAuth(appKey, appSecret, consumerKey string) (*Service, error) {
	authClient, err := ovh.NewClient(s.client.Endpoint(), appKey, appSecret, consumerKey)
	if err != nil {
		return nil, err
	}

	setHTTPClient(authClient, s.httpClient)

	newService := &Service{
		cache:  s.cache,
		logger: s.logger,
		client: authClient,

		httpClient: s.httpClient,
	}

	return newService, nil
}

// request performs an API request.
// this is a wrapper around ovh.Client.CallAPI, it allows for caching when set on the Service.
// path and queryArgs are combined to form the request URL.
// method, body, response, and needAuth are passed as is.
// response must be a pointer.
func (s *Service) request[T any](method, path string, queryArgs map[string]string, body any, response *T, needAuth bool) error {
	if response == nil {
		return fmt.Errorf("response must not be nil")
	}

	u, err := url.Parse(path)
	if err != nil {
		return err
	}
	q := u.Query()
	for key, value := range queryArgs {
		q.Set(key, value)
	}
	u.RawQuery = q.Encode()

	// Only idempotent, side-effect-free methods are safe to cache.
	cacheable := s.cache != nil && (method == http.MethodGet || method == http.MethodHead)

	var cacheKey string
	if cacheable {
		var bodyHash string
		if body != nil {
			bodyBytes, err := json.Marshal(body)
			if err != nil {
				return fmt.Errorf("encoding body for cache key: %w", err)
			}
			sum := sha256.Sum256(bodyBytes)
			bodyHash = hex.EncodeToString(sum[:])
		}
		cacheKey = fmt.Sprintf("%s|%s|%s|auth=%t|body=%s", method, s.client.Endpoint(), u.String(), needAuth, bodyHash)
	}

	if cacheable {
		if cacheEntry, found := s.cache.Get(cacheKey); found {
			s.logger.Tracef("cache hit: %s", cacheKey)
			data, ok := cacheEntry.([]byte)
			if !ok {
				return fmt.Errorf("unexpected cache entry type %T", cacheEntry)
			}
			if err := json.Unmarshal(data, response); err != nil {
				return fmt.Errorf("decoding cached response: %w", err)
			}
			return nil
		}
		s.logger.Tracef("cache miss: %s", cacheKey)
	}

	if err := s.client.CallAPI(method, u.String(), body, response, needAuth); err != nil {
		return err
	}

	if cacheable {
		data, err := json.Marshal(response)
		if err != nil {
			return fmt.Errorf("encoding response for cache: %w", err)
		}
		s.cache.Set(cacheKey, data, cache.DefaultExpiration)
	}

	return nil
}
