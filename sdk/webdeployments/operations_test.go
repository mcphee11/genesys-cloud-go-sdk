package webdeployments_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/webdeployments"
)

func TestWebdeploymentsEndpoints(t *testing.T) {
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

	t.Run("DeleteWebdeploymentsConfiguration", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/webdeployments/configurations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := webdeployments.DeleteWebdeploymentsConfiguration(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteWebdeploymentsConfiguration failed: %v", err)
		}
	})
	t.Run("DeleteWebdeploymentsDeployment", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/webdeployments/deployments/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := webdeployments.DeleteWebdeploymentsDeployment(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteWebdeploymentsDeployment failed: %v", err)
		}
	})
	t.Run("DeleteWebdeploymentsDeploymentCobrowseSessionId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/webdeployments/deployments/test-id/cobrowse/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := webdeployments.DeleteWebdeploymentsDeploymentCobrowseSessionId(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteWebdeploymentsDeploymentCobrowseSessionId failed: %v", err)
		}
	})
	t.Run("DeleteWebdeploymentsTokenRevoke", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/webdeployments/token/revoke"
		wantQuery = nil
		wantHeaders = map[string]string{"X-Journey-Session-Id": "test"}
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := webdeployments.DeleteWebdeploymentsTokenRevoke(ctx, c, &webdeployments.DeleteWebdeploymentsTokenRevokeOptions{XJourneySessionId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("DeleteWebdeploymentsTokenRevoke failed: %v", err)
		}
	})
	t.Run("GetWebdeploymentsConfigurationVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/webdeployments/configurations/test-id/versions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := webdeployments.GetWebdeploymentsConfigurationVersion(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWebdeploymentsConfigurationVersion failed: %v", err)
		}
	})
	t.Run("GetWebdeploymentsConfigurationVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/webdeployments/configurations/test-id/versions"
		wantQuery = map[string]string{"pageSize": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := webdeployments.GetWebdeploymentsConfigurationVersions(ctx, c, "test-id", &webdeployments.GetWebdeploymentsConfigurationVersionsOptions{PageSize: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetWebdeploymentsConfigurationVersions failed: %v", err)
		}
	})
	t.Run("GetWebdeploymentsConfigurationVersionsDraft", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/webdeployments/configurations/test-id/versions/draft"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := webdeployments.GetWebdeploymentsConfigurationVersionsDraft(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWebdeploymentsConfigurationVersionsDraft failed: %v", err)
		}
	})
	t.Run("GetWebdeploymentsConfigurations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/webdeployments/configurations"
		wantQuery = map[string]string{"pageSize": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := webdeployments.GetWebdeploymentsConfigurations(ctx, c, &webdeployments.GetWebdeploymentsConfigurationsOptions{PageSize: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetWebdeploymentsConfigurations failed: %v", err)
		}
	})
	t.Run("GetWebdeploymentsDeployment", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/webdeployments/deployments/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := webdeployments.GetWebdeploymentsDeployment(ctx, c, "test-id", &webdeployments.GetWebdeploymentsDeploymentOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetWebdeploymentsDeployment failed: %v", err)
		}
	})
	t.Run("GetWebdeploymentsDeploymentCobrowseSessionId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/webdeployments/deployments/test-id/cobrowse/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := webdeployments.GetWebdeploymentsDeploymentCobrowseSessionId(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWebdeploymentsDeploymentCobrowseSessionId failed: %v", err)
		}
	})
	t.Run("GetWebdeploymentsDeploymentConfigurations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/webdeployments/deployments/test-id/configurations"
		wantQuery = map[string]string{"type": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := webdeployments.GetWebdeploymentsDeploymentConfigurations(ctx, c, "test-id", &webdeployments.GetWebdeploymentsDeploymentConfigurationsOptions{Type: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetWebdeploymentsDeploymentConfigurations failed: %v", err)
		}
	})
	t.Run("GetWebdeploymentsDeploymentIdentityresolution", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/webdeployments/deployments/test-id/identityresolution"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := webdeployments.GetWebdeploymentsDeploymentIdentityresolution(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWebdeploymentsDeploymentIdentityresolution failed: %v", err)
		}
	})
	t.Run("GetWebdeploymentsDeployments", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/webdeployments/deployments"
		wantQuery = map[string]string{"pageSize": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := webdeployments.GetWebdeploymentsDeployments(ctx, c, &webdeployments.GetWebdeploymentsDeploymentsOptions{PageSize: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetWebdeploymentsDeployments failed: %v", err)
		}
	})
	t.Run("PostWebdeploymentsConfigurationVersionsDraftPublish", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/webdeployments/configurations/test-id/versions/draft/publish"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := webdeployments.PostWebdeploymentsConfigurationVersionsDraftPublish(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostWebdeploymentsConfigurationVersionsDraftPublish failed: %v", err)
		}
	})
	t.Run("PostWebdeploymentsConfigurations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/webdeployments/configurations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := webdeployments.PostWebdeploymentsConfigurations(ctx, c, &webdeployments.WebDeploymentConfigurationVersion{})
		if err != nil {
			t.Fatalf("PostWebdeploymentsConfigurations failed: %v", err)
		}
	})
	t.Run("PostWebdeploymentsDeployments", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/webdeployments/deployments"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := webdeployments.PostWebdeploymentsDeployments(ctx, c, &webdeployments.WebDeployment{})
		if err != nil {
			t.Fatalf("PostWebdeploymentsDeployments failed: %v", err)
		}
	})
	t.Run("PostWebdeploymentsTokenOauthcodegrantjwtexchange", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/webdeployments/token/oauthcodegrantjwtexchange"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := webdeployments.PostWebdeploymentsTokenOauthcodegrantjwtexchange(ctx, c, &webdeployments.WebDeploymentsOAuthExchangeRequest{})
		if err != nil {
			t.Fatalf("PostWebdeploymentsTokenOauthcodegrantjwtexchange failed: %v", err)
		}
	})
	t.Run("PostWebdeploymentsTokenRefresh", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/webdeployments/token/refresh"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := webdeployments.PostWebdeploymentsTokenRefresh(ctx, c, &webdeployments.WebDeploymentsRefreshJWTRequest{})
		if err != nil {
			t.Fatalf("PostWebdeploymentsTokenRefresh failed: %v", err)
		}
	})
	t.Run("PutWebdeploymentsConfigurationVersionsDraft", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/webdeployments/configurations/test-id/versions/draft"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := webdeployments.PutWebdeploymentsConfigurationVersionsDraft(ctx, c, "test-id", &webdeployments.WebDeploymentConfigurationVersion{})
		if err != nil {
			t.Fatalf("PutWebdeploymentsConfigurationVersionsDraft failed: %v", err)
		}
	})
	t.Run("PutWebdeploymentsDeployment", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/webdeployments/deployments/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := webdeployments.PutWebdeploymentsDeployment(ctx, c, "test-id", &webdeployments.WebDeployment{})
		if err != nil {
			t.Fatalf("PutWebdeploymentsDeployment failed: %v", err)
		}
	})
	t.Run("PutWebdeploymentsDeploymentIdentityresolution", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/webdeployments/deployments/test-id/identityresolution"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := webdeployments.PutWebdeploymentsDeploymentIdentityresolution(ctx, c, "test-id", &webdeployments.DeploymentIdentityResolutionConfig{})
		if err != nil {
			t.Fatalf("PutWebdeploymentsDeploymentIdentityresolution failed: %v", err)
		}
	})
}
