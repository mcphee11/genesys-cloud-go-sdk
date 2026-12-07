package oauth_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/oauth"
)

func TestOauthEndpoints(t *testing.T) {
	var (
		wantMethod  string
		wantPath    string
		wantQuery   map[string]string
		wantHeaders map[string]string
		wantBody    bool
		respStatus  int
		respBody    any
	)

	srv := testutil.NewMockServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != wantMethod {
			t.Errorf("method = %s, want %s", r.Method, wantMethod)
		}
		if r.URL.Path != wantPath {
			t.Errorf("path = %s, want %s", r.URL.Path, wantPath)
		}
		for k, want := range wantQuery {
			if got := r.URL.Query().Get(k); got != want {
				t.Errorf("query %s = %q, want %q", k, got, want)
			}
		}
		for k, want := range wantHeaders {
			if got := r.Header.Get(k); got != want {
				t.Errorf("header %s = %q, want %q", k, got, want)
			}
		}
		if wantBody {
			b, err := io.ReadAll(r.Body)
			if err != nil || len(b) == 0 {
				t.Errorf("expected non-empty request body, len=%d err=%v", len(b), err)
			}
		}
		if respStatus == http.StatusNoContent {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		testutil.WriteJSON(w, respStatus, respBody)
	}))
	c := srv.NewClient()
	ctx := context.Background()

	t.Run("DeleteOauthClient", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/oauth/clients/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := oauth.DeleteOauthClient(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOauthClient failed: %v", err)
		}
	})
	t.Run("GetOauthAuthorization", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/oauth/authorizations/test-id"
		wantQuery = nil
		wantHeaders = map[string]string{"Accept-Language": "test"}
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := oauth.GetOauthAuthorization(ctx, c, "test-id", &oauth.GetOauthAuthorizationOptions{AcceptLanguage: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetOauthAuthorization failed: %v", err)
		}
	})
	t.Run("GetOauthAuthorizations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/oauth/authorizations"
		wantQuery = nil
		wantHeaders = map[string]string{"Accept-Language": "test"}
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := oauth.GetOauthAuthorizations(ctx, c, &oauth.GetOauthAuthorizationsOptions{AcceptLanguage: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetOauthAuthorizations failed: %v", err)
		}
	})
	t.Run("GetOauthClient", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/oauth/clients/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := oauth.GetOauthClient(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOauthClient failed: %v", err)
		}
	})
	t.Run("GetOauthClientUsageQueryResult", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/oauth/clients/test-id/usage/query/results/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := oauth.GetOauthClientUsageQueryResult(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetOauthClientUsageQueryResult failed: %v", err)
		}
	})
	t.Run("GetOauthClientUsageSummary", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/oauth/clients/test-id/usage/summary"
		wantQuery = map[string]string{"days": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := oauth.GetOauthClientUsageSummary(ctx, c, "test-id", &oauth.GetOauthClientUsageSummaryOptions{Days: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetOauthClientUsageSummary failed: %v", err)
		}
	})
	t.Run("GetOauthClients", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/oauth/clients"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := oauth.GetOauthClients(ctx, c)
		if err != nil {
			t.Fatalf("GetOauthClients failed: %v", err)
		}
	})
	t.Run("GetOauthScope", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/oauth/scopes/test-id"
		wantQuery = nil
		wantHeaders = map[string]string{"Accept-Language": "test"}
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := oauth.GetOauthScope(ctx, c, "test-id", &oauth.GetOauthScopeOptions{AcceptLanguage: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetOauthScope failed: %v", err)
		}
	})
	t.Run("GetOauthScopes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/oauth/scopes"
		wantQuery = nil
		wantHeaders = map[string]string{"Accept-Language": "test"}
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := oauth.GetOauthScopes(ctx, c, &oauth.GetOauthScopesOptions{AcceptLanguage: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetOauthScopes failed: %v", err)
		}
	})
	t.Run("PostOauthClientSecret", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/oauth/clients/test-id/secret"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := oauth.PostOauthClientSecret(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostOauthClientSecret failed: %v", err)
		}
	})
	t.Run("PostOauthClientUsageQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/oauth/clients/test-id/usage/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := oauth.PostOauthClientUsageQuery(ctx, c, "test-id", &oauth.ApiUsageClientQuery{})
		if err != nil {
			t.Fatalf("PostOauthClientUsageQuery failed: %v", err)
		}
	})
	t.Run("PostOauthClients", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/oauth/clients"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := oauth.PostOauthClients(ctx, c, &oauth.OAuthClientRequest{})
		if err != nil {
			t.Fatalf("PostOauthClients failed: %v", err)
		}
	})
	t.Run("PutOauthClient", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/oauth/clients/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := oauth.PutOauthClient(ctx, c, "test-id", &oauth.OAuthClientRequest{})
		if err != nil {
			t.Fatalf("PutOauthClient failed: %v", err)
		}
	})
}
