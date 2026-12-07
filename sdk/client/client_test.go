package client_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

func TestRegionURLs(t *testing.T) {
	tests := []struct {
		region   string
		wantBase string
		wantAuth string
	}{
		{"", "https://api.mypurecloud.com", "https://login.mypurecloud.com/oauth/token"},
		{"mypurecloud.com.au", "https://api.mypurecloud.com.au", "https://login.mypurecloud.com.au/oauth/token"},
		{"https://api.usw2.pure.cloud/", "https://api.usw2.pure.cloud", "https://login.usw2.pure.cloud/oauth/token"},
		{"http://login.mypurecloud.ie/", "https://api.mypurecloud.ie", "https://login.mypurecloud.ie/oauth/token"},
	}

	for _, tc := range tests {
		base, auth := client.RegionURLs(tc.region)
		if base != tc.wantBase || auth != tc.wantAuth {
			t.Errorf("RegionURLs(%q) = (%q, %q), want (%q, %q)", tc.region, base, auth, tc.wantBase, tc.wantAuth)
		}
	}
}

func TestClient_TokenCachingAndQuery(t *testing.T) {
	var gotQuery string
	srv := testutil.NewMockServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/users" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		gotQuery = r.URL.RawQuery
		testutil.WriteJSON(w, http.StatusOK, map[string]any{"total": 42})
	}))

	c := srv.NewClient()
	q := url.Values{}
	q.Set("pageSize", "25")

	var out1, out2 struct {
		Total int `json:"total"`
	}
	if err := c.DoJSON(context.Background(), http.MethodGet, "/api/v2/users", q, nil, &out1); err != nil {
		t.Fatalf("first call failed: %v", err)
	}
	if err := c.DoJSON(context.Background(), http.MethodGet, "/api/v2/users", q, nil, &out2); err != nil {
		t.Fatalf("second call failed: %v", err)
	}

	if out1.Total != 42 || out2.Total != 42 {
		t.Fatalf("unexpected totals: %+v, %+v", out1, out2)
	}
	if gotQuery != "pageSize=25" {
		t.Fatalf("got query %q, want pageSize=25", gotQuery)
	}
	if got := srv.AuthCalls.Load(); got != 1 {
		t.Fatalf("expected 1 cached auth call, got %d", got)
	}
}

func TestClient_RefreshOn401(t *testing.T) {
	var attempt atomic.Int32
	var srv *testutil.MockServer
	srv = testutil.NewMockServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := attempt.Add(1)
		if n == 1 {
			testutil.WriteJSON(w, http.StatusUnauthorized, map[string]string{"message": "expired"})
			return
		}
		testutil.WriteJSON(w, http.StatusOK, map[string]string{"ok": "yes"})
	}))

	c := srv.NewClient()
	var out map[string]string
	if err := c.DoJSON(context.Background(), http.MethodGet, "/api/v2/test", nil, nil, &out); err != nil {
		t.Fatalf("expected retry after 401 to succeed, got: %v", err)
	}
	if out["ok"] != "yes" {
		t.Fatalf("unexpected response: %+v", out)
	}
	if got := srv.AuthCalls.Load(); got != 2 {
		t.Fatalf("expected 2 auth calls (initial + refresh), got %d", got)
	}
}

func TestClient_RetryOn429WithRetryAfter(t *testing.T) {
	var attempt atomic.Int32
	srv := testutil.NewMockServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if attempt.Add(1) == 1 {
			w.Header().Set("Retry-After", "1")
			testutil.WriteJSON(w, http.StatusTooManyRequests, map[string]string{"message": "rate limited"})
			return
		}
		testutil.WriteJSON(w, http.StatusOK, map[string]string{"status": "recovered"})
	}))

	c := srv.NewClient(func(cfg *client.Config) {
		cfg.MaxRetries = 2
	})

	var out map[string]string
	if err := c.DoJSON(context.Background(), http.MethodGet, "/api/v2/ratelimit", nil, nil, &out); err != nil {
		t.Fatalf("expected 429 retry to succeed, got: %v", err)
	}
	if attempt.Load() != 2 {
		t.Fatalf("expected 2 attempts, got %d", attempt.Load())
	}
}

func TestClient_RetryReplaysBodyAndReturnsAPIErrorOnExhaustion(t *testing.T) {
	type reqBody struct {
		Name string `json:"name"`
	}
	var bodies []string

	srv := testutil.NewMockServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := testutil.ReadJSON[reqBody](t, r)
		bodies = append(bodies, b.Name)
		testutil.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unavailable"})
	}))

	c := srv.NewClient(func(cfg *client.Config) {
		cfg.MaxRetries = 2 // 1 initial + 2 retries = 3 attempts
	})

	err := c.DoJSON(context.Background(), http.MethodPost, "/api/v2/items", nil, reqBody{Name: "alpha"}, nil)
	var apiErr *client.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *client.APIError, got %T (%v)", err, err)
	}
	if apiErr.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("got status %d, want 503", apiErr.StatusCode)
	}
	if len(bodies) != 3 {
		t.Fatalf("expected 3 attempts with replayed body, got %d (%v)", len(bodies), bodies)
	}
	for i, name := range bodies {
		if name != "alpha" {
			t.Fatalf("attempt %d sent body %q, want alpha", i, name)
		}
	}
}

func TestClient_NoContent204(t *testing.T) {
	srv := testutil.NewMockServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	c := srv.NewClient()
	if err := c.DoJSON(context.Background(), http.MethodDelete, "/api/v2/item/1", nil, nil, nil); err != nil {
		t.Fatalf("204 with nil out failed: %v", err)
	}

	var out map[string]any
	if err := c.DoJSON(context.Background(), http.MethodDelete, "/api/v2/item/1", nil, nil, &out); err != nil {
		t.Fatalf("204 with non-nil out failed: %v", err)
	}
}

func TestClient_ContextCancelledDuringBackoff(t *testing.T) {
	srv := testutil.NewMockServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusTooManyRequests)
	}))

	c := srv.NewClient()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	start := time.Now()
	err := c.DoJSON(ctx, http.MethodGet, "/api/v2/slow", nil, nil, nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("context cancellation took too long: %v", elapsed)
	}
}

func TestClient_MaxConcurrency(t *testing.T) {
	var inFlight atomic.Int32
	var maxSeen atomic.Int32

	srv := testutil.NewMockServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cur := inFlight.Add(1)
		for {
			prev := maxSeen.Load()
			if cur <= prev || maxSeen.CompareAndSwap(prev, cur) {
				break
			}
		}
		time.Sleep(30 * time.Millisecond)
		inFlight.Add(-1)
		w.WriteHeader(http.StatusNoContent)
	}))

	c := srv.NewClient(func(cfg *client.Config) {
		cfg.MaxConcurrency = 2
	})

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := c.DoJSON(context.Background(), http.MethodGet, "/api/v2/work", nil, nil, nil); err != nil {
				t.Errorf("request failed: %v", err)
			}
		}()
	}
	wg.Wait()

	if maxSeen.Load() > 2 {
		t.Fatalf("max in-flight requests = %d, want <= 2", maxSeen.Load())
	}
}

func TestClient_PtrAndDeref(t *testing.T) {
	p := client.Ptr("hello")
	if p == nil || *p != "hello" {
		t.Fatalf("Ptr = %v", p)
	}
	if got := client.Deref(p); got != "hello" {
		t.Fatalf("Deref(non-nil) = %q, want hello", got)
	}
	var nilPtr *int
	if got := client.Deref(nilPtr); got != 0 {
		t.Fatalf("Deref(nil) = %d, want 0", got)
	}
}

func TestClient_DoJSONWithHeadersAndBaseURLSlash(t *testing.T) {
	var gotKey string
	var gotPath string
	srv := testutil.NewMockServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("Idempotency-Key")
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusAccepted) // 202 with empty body
	}))

	c := srv.NewClient(func(cfg *client.Config) {
		cfg.BaseURL = srv.Server.URL + "/"
	})

	headers := make(http.Header)
	headers.Set("Idempotency-Key", "req-123")
	var out map[string]any
	if err := c.DoJSONWithHeaders(context.Background(), http.MethodPost, "/api/v2/jobs", nil, headers, map[string]string{"a": "b"}, &out); err != nil {
		t.Fatalf("DoJSONWithHeaders failed: %v", err)
	}
	if gotKey != "req-123" {
		t.Fatalf("Idempotency-Key = %q, want req-123", gotKey)
	}
	if gotPath != "/api/v2/jobs" {
		t.Fatalf("path = %q, want /api/v2/jobs", gotPath)
	}
}

func TestClient_401RefreshCappedOncePerRequest(t *testing.T) {
	srv := testutil.NewMockServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		testutil.WriteJSON(w, http.StatusUnauthorized, map[string]string{"message": "still unauthorized"})
	}))

	c := srv.NewClient(func(cfg *client.Config) {
		cfg.MaxRetries = 3
	})

	err := c.DoJSON(context.Background(), http.MethodGet, "/api/v2/forbidden", nil, nil, nil)
	var apiErr *client.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 APIError, got %v", err)
	}
	if got := srv.AuthCalls.Load(); got != 2 {
		t.Fatalf("expected 2 auth calls (initial + 1 refresh cap), got %d", got)
	}
}
