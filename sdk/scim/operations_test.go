package scim_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/scim"
)

func TestScimEndpoints(t *testing.T) {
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

	t.Run("DeleteScimUser", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/scim/users/test-id"
		wantQuery = nil
		wantHeaders = map[string]string{"If-Match": "test"}
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.DeleteScimUser(ctx, c, "test-id", &scim.DeleteScimUserOptions{IfMatch: client.Ptr("test")})
		if err != nil {
			t.Fatalf("DeleteScimUser failed: %v", err)
		}
	})
	t.Run("DeleteScimV2User", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/scim/v2/users/test-id"
		wantQuery = nil
		wantHeaders = map[string]string{"If-Match": "test"}
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.DeleteScimV2User(ctx, c, "test-id", &scim.DeleteScimV2UserOptions{IfMatch: client.Ptr("test")})
		if err != nil {
			t.Fatalf("DeleteScimV2User failed: %v", err)
		}
	})
	t.Run("GetScimGroup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scim/groups/test-id"
		wantQuery = map[string]string{"attributes": "val"}
		wantHeaders = map[string]string{"If-None-Match": "test"}
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.GetScimGroup(ctx, c, "test-id", &scim.GetScimGroupOptions{Attributes: []string{"val"}, IfNoneMatch: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetScimGroup failed: %v", err)
		}
	})
	t.Run("GetScimGroups", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scim/groups"
		wantQuery = map[string]string{"startIndex": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.GetScimGroups(ctx, c, &scim.GetScimGroupsOptions{StartIndex: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetScimGroups failed: %v", err)
		}
	})
	t.Run("GetScimResourcetype", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scim/resourcetypes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.GetScimResourcetype(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetScimResourcetype failed: %v", err)
		}
	})
	t.Run("GetScimResourcetypes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scim/resourcetypes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.GetScimResourcetypes(ctx, c)
		if err != nil {
			t.Fatalf("GetScimResourcetypes failed: %v", err)
		}
	})
	t.Run("GetScimSchema", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scim/schemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.GetScimSchema(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetScimSchema failed: %v", err)
		}
	})
	t.Run("GetScimSchemas", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scim/schemas"
		wantQuery = map[string]string{"filter": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.GetScimSchemas(ctx, c, &scim.GetScimSchemasOptions{Filter: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetScimSchemas failed: %v", err)
		}
	})
	t.Run("GetScimServiceproviderconfig", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scim/serviceproviderconfig"
		wantQuery = nil
		wantHeaders = map[string]string{"If-None-Match": "test"}
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.GetScimServiceproviderconfig(ctx, c, &scim.GetScimServiceproviderconfigOptions{IfNoneMatch: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetScimServiceproviderconfig failed: %v", err)
		}
	})
	t.Run("GetScimUser", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scim/users/test-id"
		wantQuery = map[string]string{"attributes": "val"}
		wantHeaders = map[string]string{"If-None-Match": "test"}
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.GetScimUser(ctx, c, "test-id", &scim.GetScimUserOptions{Attributes: []string{"val"}, IfNoneMatch: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetScimUser failed: %v", err)
		}
	})
	t.Run("GetScimUsers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scim/users"
		wantQuery = map[string]string{"startIndex": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.GetScimUsers(ctx, c, &scim.GetScimUsersOptions{StartIndex: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetScimUsers failed: %v", err)
		}
	})
	t.Run("GetScimV2Group", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scim/v2/groups/test-id"
		wantQuery = map[string]string{"attributes": "val"}
		wantHeaders = map[string]string{"If-None-Match": "test"}
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.GetScimV2Group(ctx, c, "test-id", &scim.GetScimV2GroupOptions{Attributes: []string{"val"}, IfNoneMatch: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetScimV2Group failed: %v", err)
		}
	})
	t.Run("GetScimV2Groups", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scim/v2/groups"
		wantQuery = map[string]string{"filter": "test", "startIndex": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.GetScimV2Groups(ctx, c, "test", &scim.GetScimV2GroupsOptions{StartIndex: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetScimV2Groups failed: %v", err)
		}
	})
	t.Run("GetScimV2Resourcetype", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scim/v2/resourcetypes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.GetScimV2Resourcetype(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetScimV2Resourcetype failed: %v", err)
		}
	})
	t.Run("GetScimV2Resourcetypes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scim/v2/resourcetypes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.GetScimV2Resourcetypes(ctx, c)
		if err != nil {
			t.Fatalf("GetScimV2Resourcetypes failed: %v", err)
		}
	})
	t.Run("GetScimV2Schema", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scim/v2/schemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.GetScimV2Schema(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetScimV2Schema failed: %v", err)
		}
	})
	t.Run("GetScimV2Schemas", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scim/v2/schemas"
		wantQuery = map[string]string{"filter": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.GetScimV2Schemas(ctx, c, &scim.GetScimV2SchemasOptions{Filter: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetScimV2Schemas failed: %v", err)
		}
	})
	t.Run("GetScimV2Serviceproviderconfig", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scim/v2/serviceproviderconfig"
		wantQuery = nil
		wantHeaders = map[string]string{"If-None-Match": "test"}
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.GetScimV2Serviceproviderconfig(ctx, c, &scim.GetScimV2ServiceproviderconfigOptions{IfNoneMatch: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetScimV2Serviceproviderconfig failed: %v", err)
		}
	})
	t.Run("GetScimV2User", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scim/v2/users/test-id"
		wantQuery = map[string]string{"attributes": "val"}
		wantHeaders = map[string]string{"If-None-Match": "test"}
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.GetScimV2User(ctx, c, "test-id", &scim.GetScimV2UserOptions{Attributes: []string{"val"}, IfNoneMatch: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetScimV2User failed: %v", err)
		}
	})
	t.Run("GetScimV2Users", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scim/v2/users"
		wantQuery = map[string]string{"startIndex": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.GetScimV2Users(ctx, c, &scim.GetScimV2UsersOptions{StartIndex: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetScimV2Users failed: %v", err)
		}
	})
	t.Run("PatchScimGroup", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/scim/groups/test-id"
		wantQuery = map[string]string{"attributes": "val"}
		wantHeaders = map[string]string{"If-Match": "test"}
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.PatchScimGroup(ctx, c, "test-id", &scim.ScimV2PatchRequest{}, &scim.PatchScimGroupOptions{IfMatch: client.Ptr("test"), Attributes: []string{"val"}})
		if err != nil {
			t.Fatalf("PatchScimGroup failed: %v", err)
		}
	})
	t.Run("PatchScimUser", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/scim/users/test-id"
		wantQuery = nil
		wantHeaders = map[string]string{"If-Match": "test"}
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.PatchScimUser(ctx, c, "test-id", &scim.ScimV2PatchRequest{}, &scim.PatchScimUserOptions{IfMatch: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PatchScimUser failed: %v", err)
		}
	})
	t.Run("PatchScimV2Group", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/scim/v2/groups/test-id"
		wantQuery = map[string]string{"attributes": "val"}
		wantHeaders = map[string]string{"If-Match": "test"}
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.PatchScimV2Group(ctx, c, "test-id", &scim.ScimV2PatchRequest{}, &scim.PatchScimV2GroupOptions{IfMatch: client.Ptr("test"), Attributes: []string{"val"}})
		if err != nil {
			t.Fatalf("PatchScimV2Group failed: %v", err)
		}
	})
	t.Run("PatchScimV2User", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/scim/v2/users/test-id"
		wantQuery = nil
		wantHeaders = map[string]string{"If-Match": "test"}
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.PatchScimV2User(ctx, c, "test-id", &scim.ScimV2PatchRequest{}, &scim.PatchScimV2UserOptions{IfMatch: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PatchScimV2User failed: %v", err)
		}
	})
	t.Run("PostScimUsers", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/scim/users"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.PostScimUsers(ctx, c, &scim.ScimV2CreateUser{})
		if err != nil {
			t.Fatalf("PostScimUsers failed: %v", err)
		}
	})
	t.Run("PostScimV2Users", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/scim/v2/users"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.PostScimV2Users(ctx, c, &scim.ScimV2CreateUser{})
		if err != nil {
			t.Fatalf("PostScimV2Users failed: %v", err)
		}
	})
	t.Run("PutScimGroup", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/scim/groups/test-id"
		wantQuery = nil
		wantHeaders = map[string]string{"If-Match": "test"}
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.PutScimGroup(ctx, c, "test-id", &scim.ScimV2Group{}, &scim.PutScimGroupOptions{IfMatch: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PutScimGroup failed: %v", err)
		}
	})
	t.Run("PutScimUser", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/scim/users/test-id"
		wantQuery = nil
		wantHeaders = map[string]string{"If-Match": "test"}
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.PutScimUser(ctx, c, "test-id", &scim.ScimV2User{}, &scim.PutScimUserOptions{IfMatch: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PutScimUser failed: %v", err)
		}
	})
	t.Run("PutScimV2Group", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/scim/v2/groups/test-id"
		wantQuery = nil
		wantHeaders = map[string]string{"If-Match": "test"}
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.PutScimV2Group(ctx, c, "test-id", &scim.ScimV2Group{}, &scim.PutScimV2GroupOptions{IfMatch: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PutScimV2Group failed: %v", err)
		}
	})
	t.Run("PutScimV2User", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/scim/v2/users/test-id"
		wantQuery = nil
		wantHeaders = map[string]string{"If-Match": "test"}
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scim.PutScimV2User(ctx, c, "test-id", &scim.ScimV2User{}, &scim.PutScimV2UserOptions{IfMatch: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PutScimV2User failed: %v", err)
		}
	})
}
