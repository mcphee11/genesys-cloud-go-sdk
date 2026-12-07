package organization_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/organization"
)

func TestOrganizationEndpoints(t *testing.T) {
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

	t.Run("GetOrganizationsAuthenticationSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/organizations/authentication/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organization.GetOrganizationsAuthenticationSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetOrganizationsAuthenticationSettings failed: %v", err)
		}
	})
	t.Run("GetOrganizationsEmbeddedintegration", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/organizations/embeddedintegration"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organization.GetOrganizationsEmbeddedintegration(ctx, c)
		if err != nil {
			t.Fatalf("GetOrganizationsEmbeddedintegration failed: %v", err)
		}
	})
	t.Run("GetOrganizationsIpaddressauthentication", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/organizations/ipaddressauthentication"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organization.GetOrganizationsIpaddressauthentication(ctx, c)
		if err != nil {
			t.Fatalf("GetOrganizationsIpaddressauthentication failed: %v", err)
		}
	})
	t.Run("GetOrganizationsLimitsChangerequest", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/organizations/limits/changerequests/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organization.GetOrganizationsLimitsChangerequest(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOrganizationsLimitsChangerequest failed: %v", err)
		}
	})
	t.Run("GetOrganizationsLimitsChangerequests", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/organizations/limits/changerequests"
		wantQuery = map[string]string{"after": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organization.GetOrganizationsLimitsChangerequests(ctx, c, &organization.GetOrganizationsLimitsChangerequestsOptions{After: client.Ptr[int64](1)})
		if err != nil {
			t.Fatalf("GetOrganizationsLimitsChangerequests failed: %v", err)
		}
	})
	t.Run("GetOrganizationsLimitsDocs", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/organizations/limits/docs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organization.GetOrganizationsLimitsDocs(ctx, c)
		if err != nil {
			t.Fatalf("GetOrganizationsLimitsDocs failed: %v", err)
		}
	})
	t.Run("GetOrganizationsLimitsDocsFreetrial", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/organizations/limits/docs/freetrial"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organization.GetOrganizationsLimitsDocsFreetrial(ctx, c)
		if err != nil {
			t.Fatalf("GetOrganizationsLimitsDocsFreetrial failed: %v", err)
		}
	})
	t.Run("GetOrganizationsLimitsNamespace", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/organizations/limits/namespaces/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organization.GetOrganizationsLimitsNamespace(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOrganizationsLimitsNamespace failed: %v", err)
		}
	})
	t.Run("GetOrganizationsLimitsNamespaceDefaults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/organizations/limits/namespaces/test-id/defaults"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organization.GetOrganizationsLimitsNamespaceDefaults(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOrganizationsLimitsNamespaceDefaults failed: %v", err)
		}
	})
	t.Run("GetOrganizationsLimitsNamespaces", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/organizations/limits/namespaces"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organization.GetOrganizationsLimitsNamespaces(ctx, c, &organization.GetOrganizationsLimitsNamespacesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOrganizationsLimitsNamespaces failed: %v", err)
		}
	})
	t.Run("GetOrganizationsMe", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/organizations/me"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organization.GetOrganizationsMe(ctx, c)
		if err != nil {
			t.Fatalf("GetOrganizationsMe failed: %v", err)
		}
	})
	t.Run("GetOrganizationsWhitelist", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/organizations/whitelist"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organization.GetOrganizationsWhitelist(ctx, c)
		if err != nil {
			t.Fatalf("GetOrganizationsWhitelist failed: %v", err)
		}
	})
	t.Run("PatchOrganizationsAuthenticationSettings", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/organizations/authentication/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organization.PatchOrganizationsAuthenticationSettings(ctx, c, &organization.OrgAuthSettings{})
		if err != nil {
			t.Fatalf("PatchOrganizationsAuthenticationSettings failed: %v", err)
		}
	})
	t.Run("PatchOrganizationsFeature", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/organizations/features/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organization.PatchOrganizationsFeature(ctx, c, "test-id", &organization.FeatureState{})
		if err != nil {
			t.Fatalf("PatchOrganizationsFeature failed: %v", err)
		}
	})
	t.Run("PutOrganizationsEmbeddedintegration", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/organizations/embeddedintegration"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organization.PutOrganizationsEmbeddedintegration(ctx, c, &organization.EmbeddedIntegration{})
		if err != nil {
			t.Fatalf("PutOrganizationsEmbeddedintegration failed: %v", err)
		}
	})
	t.Run("PutOrganizationsIpaddressauthentication", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/organizations/ipaddressauthentication"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organization.PutOrganizationsIpaddressauthentication(ctx, c, &organization.IpAddressAuthentication{})
		if err != nil {
			t.Fatalf("PutOrganizationsIpaddressauthentication failed: %v", err)
		}
	})
	t.Run("PutOrganizationsMe", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/organizations/me"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organization.PutOrganizationsMe(ctx, c, &organization.Organization{})
		if err != nil {
			t.Fatalf("PutOrganizationsMe failed: %v", err)
		}
	})
	t.Run("PutOrganizationsWhitelist", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/organizations/whitelist"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organization.PutOrganizationsWhitelist(ctx, c, &organization.OrgWhitelistSettings{})
		if err != nil {
			t.Fatalf("PutOrganizationsWhitelist failed: %v", err)
		}
	})
}
