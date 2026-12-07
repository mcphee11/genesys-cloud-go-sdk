package teams_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/teams"
)

func TestTeamsEndpoints(t *testing.T) {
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

	t.Run("DeleteTeam", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/teams/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := teams.DeleteTeam(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteTeam failed: %v", err)
		}
	})
	t.Run("DeleteTeamMembers", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/teams/test-id/members"
		wantQuery = map[string]string{"id": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := teams.DeleteTeamMembers(ctx, c, "test-id", "test")
		if err != nil {
			t.Fatalf("DeleteTeamMembers failed: %v", err)
		}
	})
	t.Run("GetTeam", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/teams/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := teams.GetTeam(ctx, c, "test-id", &teams.GetTeamOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetTeam failed: %v", err)
		}
	})
	t.Run("GetTeamMembers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/teams/test-id/members"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := teams.GetTeamMembers(ctx, c, "test-id", &teams.GetTeamMembersOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTeamMembers failed: %v", err)
		}
	})
	t.Run("GetTeams", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/teams"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := teams.GetTeams(ctx, c, &teams.GetTeamsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTeams failed: %v", err)
		}
	})
	t.Run("PatchTeam", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/teams/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := teams.PatchTeam(ctx, c, "test-id", &teams.Team{})
		if err != nil {
			t.Fatalf("PatchTeam failed: %v", err)
		}
	})
	t.Run("PostTeamMembers", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/teams/test-id/members"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := teams.PostTeamMembers(ctx, c, "test-id", &teams.TeamMembers{})
		if err != nil {
			t.Fatalf("PostTeamMembers failed: %v", err)
		}
	})
	t.Run("PostTeams", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/teams"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := teams.PostTeams(ctx, c, &teams.Team{})
		if err != nil {
			t.Fatalf("PostTeams failed: %v", err)
		}
	})
	t.Run("PostTeamsSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/teams/search"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := teams.PostTeamsSearch(ctx, c, &teams.TeamSearchRequest{})
		if err != nil {
			t.Fatalf("PostTeamsSearch failed: %v", err)
		}
	})
}
