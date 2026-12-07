package groups_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/groups"
)

func TestGroupsEndpoints(t *testing.T) {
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

	t.Run("DeleteGroup", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/groups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := groups.DeleteGroup(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteGroup failed: %v", err)
		}
	})
	t.Run("DeleteGroupMembers", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/groups/test-id/members"
		wantQuery = map[string]string{"ids": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := groups.DeleteGroupMembers(ctx, c, "test-id", "test")
		if err != nil {
			t.Fatalf("DeleteGroupMembers failed: %v", err)
		}
	})
	t.Run("GetGroup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/groups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := groups.GetGroup(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetGroup failed: %v", err)
		}
	})
	t.Run("GetGroupIndividuals", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/groups/test-id/individuals"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := groups.GetGroupIndividuals(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetGroupIndividuals failed: %v", err)
		}
	})
	t.Run("GetGroupMembers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/groups/test-id/members"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := groups.GetGroupMembers(ctx, c, "test-id", &groups.GetGroupMembersOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetGroupMembers failed: %v", err)
		}
	})
	t.Run("GetGroupProfile", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/groups/test-id/profile"
		wantQuery = map[string]string{"fields": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := groups.GetGroupProfile(ctx, c, "test-id", &groups.GetGroupProfileOptions{Fields: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGroupProfile failed: %v", err)
		}
	})
	t.Run("GetGroups", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/groups"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := groups.GetGroups(ctx, c, &groups.GetGroupsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetGroups failed: %v", err)
		}
	})
	t.Run("GetGroupsSearch", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/groups/search"
		wantQuery = map[string]string{"expand": "val", "q64": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := groups.GetGroupsSearch(ctx, c, "test", &groups.GetGroupsSearchOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetGroupsSearch failed: %v", err)
		}
	})
	t.Run("GetProfilesGroups", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/profiles/groups"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := groups.GetProfilesGroups(ctx, c, &groups.GetProfilesGroupsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetProfilesGroups failed: %v", err)
		}
	})
	t.Run("PostGroupMembers", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/groups/test-id/members"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := groups.PostGroupMembers(ctx, c, "test-id", &groups.GroupMembersUpdate{})
		if err != nil {
			t.Fatalf("PostGroupMembers failed: %v", err)
		}
	})
	t.Run("PostGroups", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/groups"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := groups.PostGroups(ctx, c, &groups.GroupCreate{})
		if err != nil {
			t.Fatalf("PostGroups failed: %v", err)
		}
	})
	t.Run("PostGroupsSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/groups/search"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := groups.PostGroupsSearch(ctx, c, &groups.GroupSearchRequest{})
		if err != nil {
			t.Fatalf("PostGroupsSearch failed: %v", err)
		}
	})
	t.Run("PutGroup", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/groups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := groups.PutGroup(ctx, c, "test-id", &groups.GroupUpdate{})
		if err != nil {
			t.Fatalf("PutGroup failed: %v", err)
		}
	})
}
