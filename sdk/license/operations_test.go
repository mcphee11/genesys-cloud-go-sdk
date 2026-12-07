package license_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/license"
)

func TestLicenseEndpoints(t *testing.T) {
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

	t.Run("GetLicenseDefinition", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/license/definitions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := license.GetLicenseDefinition(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetLicenseDefinition failed: %v", err)
		}
	})
	t.Run("GetLicenseDefinitions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/license/definitions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := license.GetLicenseDefinitions(ctx, c)
		if err != nil {
			t.Fatalf("GetLicenseDefinitions failed: %v", err)
		}
	})
	t.Run("GetLicenseToggle", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/license/toggles/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := license.GetLicenseToggle(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetLicenseToggle failed: %v", err)
		}
	})
	t.Run("GetLicenseUser", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/license/users/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := license.GetLicenseUser(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetLicenseUser failed: %v", err)
		}
	})
	t.Run("GetLicenseUsers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/license/users"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := license.GetLicenseUsers(ctx, c, &license.GetLicenseUsersOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetLicenseUsers failed: %v", err)
		}
	})
	t.Run("PostLicenseInfer", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/license/infer"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := license.PostLicenseInfer(ctx, c, []string{"test"})
		if err != nil {
			t.Fatalf("PostLicenseInfer failed: %v", err)
		}
	})
	t.Run("PostLicenseOrganization", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/license/organization"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := license.PostLicenseOrganization(ctx, c, &license.LicenseBatchAssignmentRequest{})
		if err != nil {
			t.Fatalf("PostLicenseOrganization failed: %v", err)
		}
	})
	t.Run("PostLicenseToggle", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/license/toggles/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := license.PostLicenseToggle(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostLicenseToggle failed: %v", err)
		}
	})
	t.Run("PostLicenseUsers", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/license/users"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := license.PostLicenseUsers(ctx, c, []string{"test"})
		if err != nil {
			t.Fatalf("PostLicenseUsers failed: %v", err)
		}
	})
}
