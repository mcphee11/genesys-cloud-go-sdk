package client

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const DefaultRegion = "mypurecloud.com"

type Config struct {
	Region         string // e.g., "mypurecloud.com", "mypurecloud.com.au", "usw2.pure.cloud"
	BaseURL        string // optional override; defaults to "https://api." + region
	AuthURL        string // optional override; defaults to "https://login." + region + "/oauth/token"
	ClientID       string
	ClientSecret   string
	MaxRetries     int
	MaxConcurrency int
	HTTPClient     *http.Client
}

type Client struct {
	cfg      Config
	http     *http.Client
	authHTTP *http.Client
	mu       sync.RWMutex
	token    string
	expiry   time.Time
	sem      chan struct{}
}

// Ptr returns a pointer to v, useful for setting optional fields.
func Ptr[T any](v T) *T {
	return &v
}

// Deref returns *p when p is non-nil, or the zero value of T otherwise.
func Deref[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("genesys api error: status %d: %s", e.StatusCode, e.Body)
}

func RegionURLs(region string) (baseURL, authURL string) {
	r := strings.TrimSpace(region)
	r = strings.TrimPrefix(r, "https://")
	r = strings.TrimPrefix(r, "http://")
	r = strings.TrimPrefix(r, "api.")
	r = strings.TrimPrefix(r, "login.")
	r = strings.TrimSuffix(r, "/")
	if r == "" {
		r = DefaultRegion
	}
	return "https://api." + r, "https://login." + r + "/oauth/token"
}

func New(cfg Config) *Client {
	region := cfg.Region
	if region == "" {
		region = DefaultRegion
	}
	derivedBase, derivedAuth := RegionURLs(region)

	if cfg.BaseURL == "" {
		cfg.BaseURL = derivedBase
	}
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	if cfg.AuthURL == "" {
		cfg.AuthURL = derivedAuth
	}
	if cfg.MaxRetries <= 0 {
		cfg.MaxRetries = 4
	}
	if cfg.MaxConcurrency <= 0 {
		cfg.MaxConcurrency = 16
	}

	c := &Client{
		cfg: cfg,
		sem: make(chan struct{}, cfg.MaxConcurrency),
	}

	baseTransport := http.DefaultTransport
	timeout := 30 * time.Second
	var jar http.CookieJar
	var checkRedirect func(*http.Request, []*http.Request) error
	if cfg.HTTPClient != nil {
		if cfg.HTTPClient.Transport != nil {
			baseTransport = cfg.HTTPClient.Transport
		}
		if cfg.HTTPClient.Timeout > 0 {
			timeout = cfg.HTTPClient.Timeout
		}
		jar = cfg.HTTPClient.Jar
		checkRedirect = cfg.HTTPClient.CheckRedirect
	}

	c.authHTTP = &http.Client{
		Timeout:       timeout,
		Transport:     baseTransport,
		Jar:           jar,
		CheckRedirect: checkRedirect,
	}
	c.http = &http.Client{
		Timeout:       timeout,
		Transport:     &resilientTransport{client: c, base: baseTransport},
		Jar:           jar,
		CheckRedirect: checkRedirect,
	}
	return c
}

func (c *Client) getToken(ctx context.Context, forceRefresh bool, staleToken string) (string, error) {
	c.mu.RLock()
	if !forceRefresh && c.token != "" && time.Now().Add(30*time.Second).Before(c.expiry) {
		tok := c.token
		c.mu.RUnlock()
		return tok, nil
	}
	c.mu.RUnlock()

	c.mu.Lock()
	defer c.mu.Unlock()

	if !forceRefresh && c.token != "" && time.Now().Add(30*time.Second).Before(c.expiry) {
		return c.token, nil
	}
	if forceRefresh && staleToken != "" && c.token != "" && c.token != staleToken && time.Now().Add(30*time.Second).Before(c.expiry) {
		return c.token, nil
	}

	form := url.Values{}
	form.Set("grant_type", "client_credentials")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.AuthURL, bytes.NewBufferString(form.Encode()))
	if err != nil {
		return "", err
	}
	basic := base64.StdEncoding.EncodeToString([]byte(c.cfg.ClientID + ":" + c.cfg.ClientSecret))
	req.Header.Set("Authorization", "Basic "+basic)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.authHTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", &APIError{StatusCode: resp.StatusCode, Body: string(b)}
	}

	var tokenResp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", err
	}

	c.token = tokenResp.AccessToken
	if tokenResp.ExpiresIn > 0 {
		c.expiry = time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second)
	} else {
		c.expiry = time.Time{}
	}
	return c.token, nil
}

type resilientTransport struct {
	client *Client
	base   http.RoundTripper
}

func (t *resilientTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	select {
	case t.client.sem <- struct{}{}:
		defer func() { <-t.client.sem }()
	case <-req.Context().Done():
		return nil, req.Context().Err()
	}

	forceRefresh := false
	refreshedOn401 := false
	var lastToken string
	var lastResp *http.Response
	for attempt := 0; attempt <= t.client.cfg.MaxRetries; attempt++ {
		token, err := t.client.getToken(req.Context(), forceRefresh, lastToken)
		if err != nil {
			return nil, err
		}
		lastToken = token
		forceRefresh = false

		cloned := req.Clone(req.Context())
		cloned.Header.Set("Authorization", "Bearer "+token)

		if attempt > 0 && req.GetBody != nil {
			body, err := req.GetBody()
			if err != nil {
				return nil, err
			}
			cloned.Body = body
		}

		resp, err := t.base.RoundTrip(cloned)
		if err != nil {
			if attempt == t.client.cfg.MaxRetries {
				return nil, err
			}
			if err := sleepBackoff(req.Context(), attempt, 0); err != nil {
				return nil, err
			}
			continue
		}

		if resp.StatusCode == http.StatusUnauthorized && !refreshedOn401 && attempt < t.client.cfg.MaxRetries {
			_ = resp.Body.Close()
			lastResp = resp
			forceRefresh = true
			refreshedOn401 = true
			continue
		}

		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			if attempt == t.client.cfg.MaxRetries {
				return resp, nil
			}
			retryAfter := parseRetryAfter(resp.Header.Get("Retry-After"))
			_ = resp.Body.Close()
			lastResp = resp
			if err := sleepBackoff(req.Context(), attempt, retryAfter); err != nil {
				return nil, err
			}
			continue
		}

		return resp, nil
	}

	return lastResp, nil
}

func parseRetryAfter(val string) time.Duration {
	val = strings.TrimSpace(val)
	if val == "" {
		return 0
	}
	if secs, err := strconv.Atoi(val); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(val); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}

func sleepBackoff(ctx context.Context, attempt int, retryAfter time.Duration) error {
	delay := retryAfter
	if delay <= 0 {
		const maxBackoff = 30 * time.Second
		shift := min(max(attempt, 0), 10)
		base := min(time.Duration(200*(1<<shift))*time.Millisecond, maxBackoff)
		jitter := time.Duration(rand.IntN(150)) * time.Millisecond
		delay = base + jitter
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (c *Client) DoJSON(ctx context.Context, method, path string, query url.Values, payload any, out any) error {
	return c.DoJSONWithHeaders(ctx, method, path, query, nil, payload, out)
}

func (c *Client) DoJSONWithHeaders(ctx context.Context, method, path string, query url.Values, headers http.Header, payload any, out any) error {
	fullURL := c.cfg.BaseURL + path
	if len(query) > 0 {
		fullURL += "?" + query.Encode()
	}

	var bodyReader io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return err
	}
	for k, vals := range headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
		req.GetBody = func() (io.ReadCloser, error) {
			raw, err := json.Marshal(payload)
			if err != nil {
				return nil, err
			}
			return io.NopCloser(bytes.NewReader(raw)), nil
		}
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
		return &APIError{StatusCode: resp.StatusCode, Body: string(b)}
	}

	if out != nil && resp.StatusCode != http.StatusNoContent {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil && !errors.Is(err, io.EOF) {
			return err
		}
	}
	return nil
}
