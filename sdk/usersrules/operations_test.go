package usersrules_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/usersrules"
)

func TestUsersrulesEndpoints(t *testing.T) {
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

	t.Run("DeleteUsersRule", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/users/rules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := usersrules.DeleteUsersRule(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteUsersRule failed: %v", err)
		}
	})
	t.Run("GetUsersRule", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/rules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := usersrules.GetUsersRule(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetUsersRule failed: %v", err)
		}
	})
	t.Run("GetUsersRuleDependentTypeId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/rules/test-id/dependents/test-id/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := usersrules.GetUsersRuleDependentTypeId(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetUsersRuleDependentTypeId failed: %v", err)
		}
	})
	t.Run("GetUsersRuleDependents", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/rules/test-id/dependents"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := usersrules.GetUsersRuleDependents(ctx, c, "test-id", &usersrules.GetUsersRuleDependentsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetUsersRuleDependents failed: %v", err)
		}
	})
	t.Run("GetUsersRules", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/rules"
		wantQuery = map[string]string{"pageNumber": "1", "types": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := usersrules.GetUsersRules(ctx, c, []string{"val"}, &usersrules.GetUsersRulesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetUsersRules failed: %v", err)
		}
	})
	t.Run("GetUsersRulesSetting", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/rules/settings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := usersrules.GetUsersRulesSetting(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetUsersRulesSetting failed: %v", err)
		}
	})
	t.Run("PatchUsersRule", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/users/rules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := usersrules.PatchUsersRule(ctx, c, "test-id", &usersrules.UsersRulesUpdateRuleRequest{})
		if err != nil {
			t.Fatalf("PatchUsersRule failed: %v", err)
		}
	})
	t.Run("PostUsersRules", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/users/rules"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := usersrules.PostUsersRules(ctx, c, &usersrules.UsersRulesCreateRuleRequest{})
		if err != nil {
			t.Fatalf("PostUsersRules failed: %v", err)
		}
	})
	t.Run("PostUsersRulesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/users/rules/query"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := usersrules.PostUsersRulesQuery(ctx, c, &usersrules.UsersRulesQueryRuleRequest{}, &usersrules.PostUsersRulesQueryOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("PostUsersRulesQuery failed: %v", err)
		}
	})
}
