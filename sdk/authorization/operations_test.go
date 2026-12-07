package authorization_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/authorization"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

func TestAuthorizationEndpoints(t *testing.T) {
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

	t.Run("DeleteAuthorizationCustomattributesItemtype", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/authorization/customattributes/itemtypes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := authorization.DeleteAuthorizationCustomattributesItemtype(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAuthorizationCustomattributesItemtype failed: %v", err)
		}
	})
	t.Run("DeleteAuthorizationDivision", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/authorization/divisions/test-id"
		wantQuery = map[string]string{"force": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := authorization.DeleteAuthorizationDivision(ctx, c, "test-id", &authorization.DeleteAuthorizationDivisionOptions{Force: client.Ptr(true)})
		if err != nil {
			t.Fatalf("DeleteAuthorizationDivision failed: %v", err)
		}
	})
	t.Run("DeleteAuthorizationPoliciesTargetSubjectSubjectId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/authorization/policies/targets/test-id/subject/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := authorization.DeleteAuthorizationPoliciesTargetSubjectSubjectId(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteAuthorizationPoliciesTargetSubjectSubjectId failed: %v", err)
		}
	})
	t.Run("DeleteAuthorizationRole", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/authorization/roles/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := authorization.DeleteAuthorizationRole(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAuthorizationRole failed: %v", err)
		}
	})
	t.Run("DeleteAuthorizationSubjectDivisionRole", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/authorization/subjects/test-id/divisions/test-id/roles/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := authorization.DeleteAuthorizationSubjectDivisionRole(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteAuthorizationSubjectDivisionRole failed: %v", err)
		}
	})
	t.Run("GetAuthorizationCustomattributesItemtype", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/customattributes/itemtypes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationCustomattributesItemtype(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAuthorizationCustomattributesItemtype failed: %v", err)
		}
	})
	t.Run("GetAuthorizationDivision", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/divisions/test-id"
		wantQuery = map[string]string{"objectCount": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationDivision(ctx, c, "test-id", &authorization.GetAuthorizationDivisionOptions{ObjectCount: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetAuthorizationDivision failed: %v", err)
		}
	})
	t.Run("GetAuthorizationDivisionGrants", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/divisions/test-id/grants"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationDivisionGrants(ctx, c, "test-id", &authorization.GetAuthorizationDivisionGrantsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetAuthorizationDivisionGrants failed: %v", err)
		}
	})
	t.Run("GetAuthorizationDivisions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/divisions"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationDivisions(ctx, c, &authorization.GetAuthorizationDivisionsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetAuthorizationDivisions failed: %v", err)
		}
	})
	t.Run("GetAuthorizationDivisionsDeleted", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/divisions/deleted"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationDivisionsDeleted(ctx, c, &authorization.GetAuthorizationDivisionsDeletedOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetAuthorizationDivisionsDeleted failed: %v", err)
		}
	})
	t.Run("GetAuthorizationDivisionsHome", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/divisions/home"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationDivisionsHome(ctx, c)
		if err != nil {
			t.Fatalf("GetAuthorizationDivisionsHome failed: %v", err)
		}
	})
	t.Run("GetAuthorizationDivisionsLimit", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/divisions/limit"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = 1
		_, err := authorization.GetAuthorizationDivisionsLimit(ctx, c)
		if err != nil {
			t.Fatalf("GetAuthorizationDivisionsLimit failed: %v", err)
		}
	})
	t.Run("GetAuthorizationDivisionsQuery", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/divisions/query"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationDivisionsQuery(ctx, c, &authorization.GetAuthorizationDivisionsQueryOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAuthorizationDivisionsQuery failed: %v", err)
		}
	})
	t.Run("GetAuthorizationDivisionspermittedMe", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/divisionspermitted/me"
		wantQuery = map[string]string{"name": "test", "permission": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := authorization.GetAuthorizationDivisionspermittedMe(ctx, c, "test", &authorization.GetAuthorizationDivisionspermittedMeOptions{Name: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAuthorizationDivisionspermittedMe failed: %v", err)
		}
	})
	t.Run("GetAuthorizationDivisionspermittedPagedMe", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/divisionspermitted/paged/me"
		wantQuery = map[string]string{"pageNumber": "1", "permission": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationDivisionspermittedPagedMe(ctx, c, "test", &authorization.GetAuthorizationDivisionspermittedPagedMeOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetAuthorizationDivisionspermittedPagedMe failed: %v", err)
		}
	})
	t.Run("GetAuthorizationDivisionspermittedPagedSubjectId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/divisionspermitted/paged/test-id"
		wantQuery = map[string]string{"pageNumber": "1", "permission": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationDivisionspermittedPagedSubjectId(ctx, c, "test-id", "test", &authorization.GetAuthorizationDivisionspermittedPagedSubjectIdOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetAuthorizationDivisionspermittedPagedSubjectId failed: %v", err)
		}
	})
	t.Run("GetAuthorizationPermissions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/permissions"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationPermissions(ctx, c, &authorization.GetAuthorizationPermissionsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetAuthorizationPermissions failed: %v", err)
		}
	})
	t.Run("GetAuthorizationPolicies", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/policies"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationPolicies(ctx, c, &authorization.GetAuthorizationPoliciesOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAuthorizationPolicies failed: %v", err)
		}
	})
	t.Run("GetAuthorizationPoliciesSubjectSubjectId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/policies/subject/test-id"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationPoliciesSubjectSubjectId(ctx, c, "test-id", &authorization.GetAuthorizationPoliciesSubjectSubjectIdOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAuthorizationPoliciesSubjectSubjectId failed: %v", err)
		}
	})
	t.Run("GetAuthorizationPoliciesTarget", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/policies/targets/test-id"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationPoliciesTarget(ctx, c, "test-id", &authorization.GetAuthorizationPoliciesTargetOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAuthorizationPoliciesTarget failed: %v", err)
		}
	})
	t.Run("GetAuthorizationPoliciesTargetSubjectSubjectId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/policies/targets/test-id/subject/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationPoliciesTargetSubjectSubjectId(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetAuthorizationPoliciesTargetSubjectSubjectId failed: %v", err)
		}
	})
	t.Run("GetAuthorizationPoliciesTargets", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/policies/targets"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationPoliciesTargets(ctx, c)
		if err != nil {
			t.Fatalf("GetAuthorizationPoliciesTargets failed: %v", err)
		}
	})
	t.Run("GetAuthorizationPolicy", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/policies/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationPolicy(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAuthorizationPolicy failed: %v", err)
		}
	})
	t.Run("GetAuthorizationPolicyAttributes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/policies/test-id/attributes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationPolicyAttributes(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAuthorizationPolicyAttributes failed: %v", err)
		}
	})
	t.Run("GetAuthorizationProducts", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/products"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationProducts(ctx, c)
		if err != nil {
			t.Fatalf("GetAuthorizationProducts failed: %v", err)
		}
	})
	t.Run("GetAuthorizationRole", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/roles/test-id"
		wantQuery = map[string]string{"userCount": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationRole(ctx, c, "test-id", &authorization.GetAuthorizationRoleOptions{UserCount: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetAuthorizationRole failed: %v", err)
		}
	})
	t.Run("GetAuthorizationRoleComparedefaultRightRoleId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/roles/test-id/comparedefault/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationRoleComparedefaultRightRoleId(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetAuthorizationRoleComparedefaultRightRoleId failed: %v", err)
		}
	})
	t.Run("GetAuthorizationRoleSubjectgrants", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/roles/test-id/subjectgrants"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationRoleSubjectgrants(ctx, c, "test-id", &authorization.GetAuthorizationRoleSubjectgrantsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetAuthorizationRoleSubjectgrants failed: %v", err)
		}
	})
	t.Run("GetAuthorizationRoleUsers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/roles/test-id/users"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationRoleUsers(ctx, c, "test-id", &authorization.GetAuthorizationRoleUsersOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetAuthorizationRoleUsers failed: %v", err)
		}
	})
	t.Run("GetAuthorizationRoles", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/roles"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationRoles(ctx, c, &authorization.GetAuthorizationRolesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetAuthorizationRoles failed: %v", err)
		}
	})
	t.Run("GetAuthorizationRolesSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/roles/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationRolesSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetAuthorizationRolesSettings failed: %v", err)
		}
	})
	t.Run("GetAuthorizationSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetAuthorizationSettings failed: %v", err)
		}
	})
	t.Run("GetAuthorizationSubject", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/subjects/test-id"
		wantQuery = map[string]string{"includeDuplicates": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationSubject(ctx, c, "test-id", &authorization.GetAuthorizationSubjectOptions{IncludeDuplicates: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetAuthorizationSubject failed: %v", err)
		}
	})
	t.Run("GetAuthorizationSubjectsMe", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/subjects/me"
		wantQuery = map[string]string{"includeDuplicates": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationSubjectsMe(ctx, c, &authorization.GetAuthorizationSubjectsMeOptions{IncludeDuplicates: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetAuthorizationSubjectsMe failed: %v", err)
		}
	})
	t.Run("GetAuthorizationSubjectsRolecounts", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/authorization/subjects/rolecounts"
		wantQuery = map[string]string{"id": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetAuthorizationSubjectsRolecounts(ctx, c, &authorization.GetAuthorizationSubjectsRolecountsOptions{Id: []string{"val"}})
		if err != nil {
			t.Fatalf("GetAuthorizationSubjectsRolecounts failed: %v", err)
		}
	})
	t.Run("GetUserRoles", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/roles"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.GetUserRoles(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetUserRoles failed: %v", err)
		}
	})
	t.Run("PatchAuthorizationRole", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/authorization/roles/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.PatchAuthorizationRole(ctx, c, "test-id", &authorization.DomainOrganizationRole{})
		if err != nil {
			t.Fatalf("PatchAuthorizationRole failed: %v", err)
		}
	})
	t.Run("PatchAuthorizationSettings", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/authorization/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.PatchAuthorizationSettings(ctx, c, &authorization.AuthorizationSettings{})
		if err != nil {
			t.Fatalf("PatchAuthorizationSettings failed: %v", err)
		}
	})
	t.Run("PostAuthorizationCustomattributesItemtype", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/authorization/customattributes/itemtypes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.PostAuthorizationCustomattributesItemtype(ctx, c, "test-id", &authorization.AuthzDefaultSearchRequest{})
		if err != nil {
			t.Fatalf("PostAuthorizationCustomattributesItemtype failed: %v", err)
		}
	})
	t.Run("PostAuthorizationDivisionObject", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/authorization/divisions/test-id/objects/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := authorization.PostAuthorizationDivisionObject(ctx, c, "test-id", "test-id", []string{"test"})
		if err != nil {
			t.Fatalf("PostAuthorizationDivisionObject failed: %v", err)
		}
	})
	t.Run("PostAuthorizationDivisionRestore", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/authorization/divisions/test-id/restore"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.PostAuthorizationDivisionRestore(ctx, c, "test-id", &authorization.AuthzDivision{})
		if err != nil {
			t.Fatalf("PostAuthorizationDivisionRestore failed: %v", err)
		}
	})
	t.Run("PostAuthorizationDivisions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/authorization/divisions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.PostAuthorizationDivisions(ctx, c, &authorization.AuthzDivision{})
		if err != nil {
			t.Fatalf("PostAuthorizationDivisions failed: %v", err)
		}
	})
	t.Run("PostAuthorizationPoliciesTarget", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/authorization/policies/targets/test-id"
		wantQuery = map[string]string{"skipLockoutCheck": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.PostAuthorizationPoliciesTarget(ctx, c, "test-id", &authorization.AuthorizationPolicy{}, &authorization.PostAuthorizationPoliciesTargetOptions{SkipLockoutCheck: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostAuthorizationPoliciesTarget failed: %v", err)
		}
	})
	t.Run("PostAuthorizationPoliciesTargetValidate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/authorization/policies/targets/test-id/validate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.PostAuthorizationPoliciesTargetValidate(ctx, c, "test-id", &authorization.AuthorizationPolicy{})
		if err != nil {
			t.Fatalf("PostAuthorizationPoliciesTargetValidate failed: %v", err)
		}
	})
	t.Run("PostAuthorizationPolicySimulate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/authorization/policies/test-id/simulate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.PostAuthorizationPolicySimulate(ctx, c, "test-id", &authorization.PolicyTestPayload{})
		if err != nil {
			t.Fatalf("PostAuthorizationPolicySimulate failed: %v", err)
		}
	})
	t.Run("PostAuthorizationRole", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/authorization/roles/test-id"
		wantQuery = map[string]string{"subjectType": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := authorization.PostAuthorizationRole(ctx, c, "test-id", &authorization.SubjectDivisions{}, &authorization.PostAuthorizationRoleOptions{SubjectType: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostAuthorizationRole failed: %v", err)
		}
	})
	t.Run("PostAuthorizationRoleComparedefaultRightRoleId", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/authorization/roles/test-id/comparedefault/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.PostAuthorizationRoleComparedefaultRightRoleId(ctx, c, "test-id", "test-id", &authorization.DomainOrganizationRole{})
		if err != nil {
			t.Fatalf("PostAuthorizationRoleComparedefaultRightRoleId failed: %v", err)
		}
	})
	t.Run("PostAuthorizationRoles", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/authorization/roles"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.PostAuthorizationRoles(ctx, c, &authorization.DomainOrganizationRoleCreate{})
		if err != nil {
			t.Fatalf("PostAuthorizationRoles failed: %v", err)
		}
	})
	t.Run("PostAuthorizationRolesDefault", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/authorization/roles/default"
		wantQuery = map[string]string{"force": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.PostAuthorizationRolesDefault(ctx, c, &authorization.PostAuthorizationRolesDefaultOptions{Force: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostAuthorizationRolesDefault failed: %v", err)
		}
	})
	t.Run("PostAuthorizationSubjectBulkadd", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/authorization/subjects/test-id/bulkadd"
		wantQuery = map[string]string{"subjectType": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := authorization.PostAuthorizationSubjectBulkadd(ctx, c, "test-id", &authorization.RoleDivisionGrants{}, &authorization.PostAuthorizationSubjectBulkaddOptions{SubjectType: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostAuthorizationSubjectBulkadd failed: %v", err)
		}
	})
	t.Run("PostAuthorizationSubjectBulkremove", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/authorization/subjects/test-id/bulkremove"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := authorization.PostAuthorizationSubjectBulkremove(ctx, c, "test-id", &authorization.RoleDivisionGrants{})
		if err != nil {
			t.Fatalf("PostAuthorizationSubjectBulkremove failed: %v", err)
		}
	})
	t.Run("PostAuthorizationSubjectBulkreplace", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/authorization/subjects/test-id/bulkreplace"
		wantQuery = map[string]string{"subjectType": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := authorization.PostAuthorizationSubjectBulkreplace(ctx, c, "test-id", &authorization.RoleDivisionGrants{}, &authorization.PostAuthorizationSubjectBulkreplaceOptions{SubjectType: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostAuthorizationSubjectBulkreplace failed: %v", err)
		}
	})
	t.Run("PostAuthorizationSubjectDivisionRole", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/authorization/subjects/test-id/divisions/test-id/roles/test-id"
		wantQuery = map[string]string{"subjectType": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := authorization.PostAuthorizationSubjectDivisionRole(ctx, c, "test-id", "test-id", "test-id", &authorization.PostAuthorizationSubjectDivisionRoleOptions{SubjectType: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostAuthorizationSubjectDivisionRole failed: %v", err)
		}
	})
	t.Run("PostAuthorizationSubjectDivisionsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/authorization/subjects/test-id/divisions/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.PostAuthorizationSubjectDivisionsQuery(ctx, c, "test-id", []string{"test"})
		if err != nil {
			t.Fatalf("PostAuthorizationSubjectDivisionsQuery failed: %v", err)
		}
	})
	t.Run("PutAuthorizationDivision", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/authorization/divisions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.PutAuthorizationDivision(ctx, c, "test-id", &authorization.AuthzDivision{})
		if err != nil {
			t.Fatalf("PutAuthorizationDivision failed: %v", err)
		}
	})
	t.Run("PutAuthorizationPoliciesTarget", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/authorization/policies/targets/test-id"
		wantQuery = map[string]string{"skipLockoutCheck": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.PutAuthorizationPoliciesTarget(ctx, c, "test-id", &authorization.AuthorizationPolicy{}, &authorization.PutAuthorizationPoliciesTargetOptions{SkipLockoutCheck: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PutAuthorizationPoliciesTarget failed: %v", err)
		}
	})
	t.Run("PutAuthorizationPolicy", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/authorization/policies/test-id"
		wantQuery = map[string]string{"skipLockoutCheck": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.PutAuthorizationPolicy(ctx, c, "test-id", &authorization.AuthorizationPolicy{}, &authorization.PutAuthorizationPolicyOptions{SkipLockoutCheck: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PutAuthorizationPolicy failed: %v", err)
		}
	})
	t.Run("PutAuthorizationRole", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/authorization/roles/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.PutAuthorizationRole(ctx, c, "test-id", &authorization.DomainOrganizationRoleUpdate{})
		if err != nil {
			t.Fatalf("PutAuthorizationRole failed: %v", err)
		}
	})
	t.Run("PutAuthorizationRoleUsersAdd", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/authorization/roles/test-id/users/add"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := authorization.PutAuthorizationRoleUsersAdd(ctx, c, "test-id", []string{"test"})
		if err != nil {
			t.Fatalf("PutAuthorizationRoleUsersAdd failed: %v", err)
		}
	})
	t.Run("PutAuthorizationRoleUsersRemove", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/authorization/roles/test-id/users/remove"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := authorization.PutAuthorizationRoleUsersRemove(ctx, c, "test-id", []string{"test"})
		if err != nil {
			t.Fatalf("PutAuthorizationRoleUsersRemove failed: %v", err)
		}
	})
	t.Run("PutAuthorizationRolesDefault", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/authorization/roles/default"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.PutAuthorizationRolesDefault(ctx, c, []*authorization.DomainOrganizationRole{{}})
		if err != nil {
			t.Fatalf("PutAuthorizationRolesDefault failed: %v", err)
		}
	})
	t.Run("PutAuthorizationRolesSettings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/authorization/roles/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.PutAuthorizationRolesSettings(ctx, c, &authorization.RoleSettings{})
		if err != nil {
			t.Fatalf("PutAuthorizationRolesSettings failed: %v", err)
		}
	})
	t.Run("PutUserRoles", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/users/test-id/roles"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := authorization.PutUserRoles(ctx, c, "test-id", []string{"test"})
		if err != nil {
			t.Fatalf("PutUserRoles failed: %v", err)
		}
	})
}
