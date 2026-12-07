package organizationauthorization_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/organizationauthorization"
)

func TestOrganizationauthorizationEndpoints(t *testing.T) {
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

	t.Run("DeleteOrgauthorizationTrustee", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/orgauthorization/trustees/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := organizationauthorization.DeleteOrgauthorizationTrustee(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOrgauthorizationTrustee failed: %v", err)
		}
	})
	t.Run("DeleteOrgauthorizationTrusteeCloneduser", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/orgauthorization/trustees/test-id/clonedusers/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := organizationauthorization.DeleteOrgauthorizationTrusteeCloneduser(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteOrgauthorizationTrusteeCloneduser failed: %v", err)
		}
	})
	t.Run("DeleteOrgauthorizationTrusteeGroup", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/orgauthorization/trustees/test-id/groups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := organizationauthorization.DeleteOrgauthorizationTrusteeGroup(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteOrgauthorizationTrusteeGroup failed: %v", err)
		}
	})
	t.Run("DeleteOrgauthorizationTrusteeGroupRoles", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/orgauthorization/trustees/test-id/groups/test-id/roles"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := organizationauthorization.DeleteOrgauthorizationTrusteeGroupRoles(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteOrgauthorizationTrusteeGroupRoles failed: %v", err)
		}
	})
	t.Run("DeleteOrgauthorizationTrusteeUser", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/orgauthorization/trustees/test-id/users/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := organizationauthorization.DeleteOrgauthorizationTrusteeUser(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteOrgauthorizationTrusteeUser failed: %v", err)
		}
	})
	t.Run("DeleteOrgauthorizationTrusteeUserRoles", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/orgauthorization/trustees/test-id/users/test-id/roles"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := organizationauthorization.DeleteOrgauthorizationTrusteeUserRoles(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteOrgauthorizationTrusteeUserRoles failed: %v", err)
		}
	})
	t.Run("DeleteOrgauthorizationTrustor", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/orgauthorization/trustors/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := organizationauthorization.DeleteOrgauthorizationTrustor(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOrgauthorizationTrustor failed: %v", err)
		}
	})
	t.Run("DeleteOrgauthorizationTrustorCloneduser", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/orgauthorization/trustors/test-id/clonedusers/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := organizationauthorization.DeleteOrgauthorizationTrustorCloneduser(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteOrgauthorizationTrustorCloneduser failed: %v", err)
		}
	})
	t.Run("DeleteOrgauthorizationTrustorGroup", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/orgauthorization/trustors/test-id/groups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := organizationauthorization.DeleteOrgauthorizationTrustorGroup(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteOrgauthorizationTrustorGroup failed: %v", err)
		}
	})
	t.Run("DeleteOrgauthorizationTrustorUser", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/orgauthorization/trustors/test-id/users/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := organizationauthorization.DeleteOrgauthorizationTrustorUser(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteOrgauthorizationTrustorUser failed: %v", err)
		}
	})
	t.Run("GetOrgauthorizationPairing", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orgauthorization/pairings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.GetOrgauthorizationPairing(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOrgauthorizationPairing failed: %v", err)
		}
	})
	t.Run("GetOrgauthorizationTrustee", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orgauthorization/trustees/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.GetOrgauthorizationTrustee(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOrgauthorizationTrustee failed: %v", err)
		}
	})
	t.Run("GetOrgauthorizationTrusteeClonedusers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orgauthorization/trustees/test-id/clonedusers"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.GetOrgauthorizationTrusteeClonedusers(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOrgauthorizationTrusteeClonedusers failed: %v", err)
		}
	})
	t.Run("GetOrgauthorizationTrusteeGroup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orgauthorization/trustees/test-id/groups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.GetOrgauthorizationTrusteeGroup(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetOrgauthorizationTrusteeGroup failed: %v", err)
		}
	})
	t.Run("GetOrgauthorizationTrusteeGroupRoles", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orgauthorization/trustees/test-id/groups/test-id/roles"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.GetOrgauthorizationTrusteeGroupRoles(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetOrgauthorizationTrusteeGroupRoles failed: %v", err)
		}
	})
	t.Run("GetOrgauthorizationTrusteeGroups", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orgauthorization/trustees/test-id/groups"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.GetOrgauthorizationTrusteeGroups(ctx, c, "test-id", &organizationauthorization.GetOrgauthorizationTrusteeGroupsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOrgauthorizationTrusteeGroups failed: %v", err)
		}
	})
	t.Run("GetOrgauthorizationTrusteeUser", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orgauthorization/trustees/test-id/users/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.GetOrgauthorizationTrusteeUser(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetOrgauthorizationTrusteeUser failed: %v", err)
		}
	})
	t.Run("GetOrgauthorizationTrusteeUserRoles", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orgauthorization/trustees/test-id/users/test-id/roles"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.GetOrgauthorizationTrusteeUserRoles(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetOrgauthorizationTrusteeUserRoles failed: %v", err)
		}
	})
	t.Run("GetOrgauthorizationTrusteeUsers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orgauthorization/trustees/test-id/users"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.GetOrgauthorizationTrusteeUsers(ctx, c, "test-id", &organizationauthorization.GetOrgauthorizationTrusteeUsersOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOrgauthorizationTrusteeUsers failed: %v", err)
		}
	})
	t.Run("GetOrgauthorizationTrustees", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orgauthorization/trustees"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.GetOrgauthorizationTrustees(ctx, c, &organizationauthorization.GetOrgauthorizationTrusteesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOrgauthorizationTrustees failed: %v", err)
		}
	})
	t.Run("GetOrgauthorizationTrusteesCare", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orgauthorization/trustees/care"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.GetOrgauthorizationTrusteesCare(ctx, c)
		if err != nil {
			t.Fatalf("GetOrgauthorizationTrusteesCare failed: %v", err)
		}
	})
	t.Run("GetOrgauthorizationTrusteesDefault", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orgauthorization/trustees/default"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.GetOrgauthorizationTrusteesDefault(ctx, c)
		if err != nil {
			t.Fatalf("GetOrgauthorizationTrusteesDefault failed: %v", err)
		}
	})
	t.Run("GetOrgauthorizationTrustor", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orgauthorization/trustors/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.GetOrgauthorizationTrustor(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOrgauthorizationTrustor failed: %v", err)
		}
	})
	t.Run("GetOrgauthorizationTrustorCloneduser", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orgauthorization/trustors/test-id/clonedusers/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.GetOrgauthorizationTrustorCloneduser(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetOrgauthorizationTrustorCloneduser failed: %v", err)
		}
	})
	t.Run("GetOrgauthorizationTrustorClonedusers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orgauthorization/trustors/test-id/clonedusers"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.GetOrgauthorizationTrustorClonedusers(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOrgauthorizationTrustorClonedusers failed: %v", err)
		}
	})
	t.Run("GetOrgauthorizationTrustorGroup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orgauthorization/trustors/test-id/groups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.GetOrgauthorizationTrustorGroup(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetOrgauthorizationTrustorGroup failed: %v", err)
		}
	})
	t.Run("GetOrgauthorizationTrustorGroups", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orgauthorization/trustors/test-id/groups"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.GetOrgauthorizationTrustorGroups(ctx, c, "test-id", &organizationauthorization.GetOrgauthorizationTrustorGroupsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOrgauthorizationTrustorGroups failed: %v", err)
		}
	})
	t.Run("GetOrgauthorizationTrustorUser", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orgauthorization/trustors/test-id/users/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.GetOrgauthorizationTrustorUser(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetOrgauthorizationTrustorUser failed: %v", err)
		}
	})
	t.Run("GetOrgauthorizationTrustorUsers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orgauthorization/trustors/test-id/users"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.GetOrgauthorizationTrustorUsers(ctx, c, "test-id", &organizationauthorization.GetOrgauthorizationTrustorUsersOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOrgauthorizationTrustorUsers failed: %v", err)
		}
	})
	t.Run("GetOrgauthorizationTrustors", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orgauthorization/trustors"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.GetOrgauthorizationTrustors(ctx, c, &organizationauthorization.GetOrgauthorizationTrustorsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOrgauthorizationTrustors failed: %v", err)
		}
	})
	t.Run("PostOrgauthorizationPairings", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/orgauthorization/pairings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.PostOrgauthorizationPairings(ctx, c, &organizationauthorization.TrustRequestCreate{})
		if err != nil {
			t.Fatalf("PostOrgauthorizationPairings failed: %v", err)
		}
	})
	t.Run("PostOrgauthorizationTrusteeGroups", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/orgauthorization/trustees/test-id/groups"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.PostOrgauthorizationTrusteeGroups(ctx, c, "test-id", &organizationauthorization.TrustMemberCreate{})
		if err != nil {
			t.Fatalf("PostOrgauthorizationTrusteeGroups failed: %v", err)
		}
	})
	t.Run("PostOrgauthorizationTrusteeUsers", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/orgauthorization/trustees/test-id/users"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.PostOrgauthorizationTrusteeUsers(ctx, c, "test-id", &organizationauthorization.TrustMemberCreate{})
		if err != nil {
			t.Fatalf("PostOrgauthorizationTrusteeUsers failed: %v", err)
		}
	})
	t.Run("PostOrgauthorizationTrustees", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/orgauthorization/trustees"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.PostOrgauthorizationTrustees(ctx, c, &organizationauthorization.TrustCreate{})
		if err != nil {
			t.Fatalf("PostOrgauthorizationTrustees failed: %v", err)
		}
	})
	t.Run("PostOrgauthorizationTrusteesAudits", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/orgauthorization/trustees/audits"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.PostOrgauthorizationTrusteesAudits(ctx, c, &organizationauthorization.TrusteeAuditQueryRequest{}, &organizationauthorization.PostOrgauthorizationTrusteesAuditsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("PostOrgauthorizationTrusteesAudits failed: %v", err)
		}
	})
	t.Run("PostOrgauthorizationTrusteesCare", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/orgauthorization/trustees/care"
		wantQuery = map[string]string{"assignDefaultRole": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.PostOrgauthorizationTrusteesCare(ctx, c, &organizationauthorization.PostOrgauthorizationTrusteesCareOptions{AssignDefaultRole: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostOrgauthorizationTrusteesCare failed: %v", err)
		}
	})
	t.Run("PostOrgauthorizationTrusteesDefault", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/orgauthorization/trustees/default"
		wantQuery = map[string]string{"assignDefaultRole": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.PostOrgauthorizationTrusteesDefault(ctx, c, &organizationauthorization.PostOrgauthorizationTrusteesDefaultOptions{AssignDefaultRole: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostOrgauthorizationTrusteesDefault failed: %v", err)
		}
	})
	t.Run("PostOrgauthorizationTrustorAudits", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/orgauthorization/trustor/audits"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.PostOrgauthorizationTrustorAudits(ctx, c, &organizationauthorization.TrustorAuditQueryRequest{}, &organizationauthorization.PostOrgauthorizationTrustorAuditsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("PostOrgauthorizationTrustorAudits failed: %v", err)
		}
	})
	t.Run("PutOrgauthorizationTrustee", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/orgauthorization/trustees/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.PutOrgauthorizationTrustee(ctx, c, "test-id", &organizationauthorization.TrustUpdate{})
		if err != nil {
			t.Fatalf("PutOrgauthorizationTrustee failed: %v", err)
		}
	})
	t.Run("PutOrgauthorizationTrusteeGroupRoledivisions", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/orgauthorization/trustees/test-id/groups/test-id/roledivisions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.PutOrgauthorizationTrusteeGroupRoledivisions(ctx, c, "test-id", "test-id", &organizationauthorization.RoleDivisionGrants{})
		if err != nil {
			t.Fatalf("PutOrgauthorizationTrusteeGroupRoledivisions failed: %v", err)
		}
	})
	t.Run("PutOrgauthorizationTrusteeGroupRoles", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/orgauthorization/trustees/test-id/groups/test-id/roles"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.PutOrgauthorizationTrusteeGroupRoles(ctx, c, "test-id", "test-id", []string{"test"})
		if err != nil {
			t.Fatalf("PutOrgauthorizationTrusteeGroupRoles failed: %v", err)
		}
	})
	t.Run("PutOrgauthorizationTrusteeUserRoledivisions", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/orgauthorization/trustees/test-id/users/test-id/roledivisions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.PutOrgauthorizationTrusteeUserRoledivisions(ctx, c, "test-id", "test-id", &organizationauthorization.RoleDivisionGrants{})
		if err != nil {
			t.Fatalf("PutOrgauthorizationTrusteeUserRoledivisions failed: %v", err)
		}
	})
	t.Run("PutOrgauthorizationTrusteeUserRoles", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/orgauthorization/trustees/test-id/users/test-id/roles"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.PutOrgauthorizationTrusteeUserRoles(ctx, c, "test-id", "test-id", []string{"test"})
		if err != nil {
			t.Fatalf("PutOrgauthorizationTrusteeUserRoles failed: %v", err)
		}
	})
	t.Run("PutOrgauthorizationTrustorCloneduser", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/orgauthorization/trustors/test-id/clonedusers/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.PutOrgauthorizationTrustorCloneduser(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("PutOrgauthorizationTrustorCloneduser failed: %v", err)
		}
	})
	t.Run("PutOrgauthorizationTrustorGroup", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/orgauthorization/trustors/test-id/groups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.PutOrgauthorizationTrustorGroup(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("PutOrgauthorizationTrustorGroup failed: %v", err)
		}
	})
	t.Run("PutOrgauthorizationTrustorUser", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/orgauthorization/trustors/test-id/users/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := organizationauthorization.PutOrgauthorizationTrustorUser(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("PutOrgauthorizationTrustorUser failed: %v", err)
		}
	})
}
