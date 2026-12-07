package contentmanagement_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/contentmanagement"
)

func TestContentmanagementEndpoints(t *testing.T) {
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

	t.Run("DeleteContentmanagementDocument", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/contentmanagement/documents/test-id"
		wantQuery = map[string]string{"override": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := contentmanagement.DeleteContentmanagementDocument(ctx, c, "test-id", &contentmanagement.DeleteContentmanagementDocumentOptions{Override: client.Ptr(true)})
		if err != nil {
			t.Fatalf("DeleteContentmanagementDocument failed: %v", err)
		}
	})
	t.Run("DeleteContentmanagementShare", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/contentmanagement/shares/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := contentmanagement.DeleteContentmanagementShare(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteContentmanagementShare failed: %v", err)
		}
	})
	t.Run("DeleteContentmanagementStatusStatusId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/contentmanagement/status/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := contentmanagement.DeleteContentmanagementStatusStatusId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteContentmanagementStatusStatusId failed: %v", err)
		}
	})
	t.Run("DeleteContentmanagementWorkspace", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/contentmanagement/workspaces/test-id"
		wantQuery = map[string]string{"moveChildrenToWorkspaceId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := contentmanagement.DeleteContentmanagementWorkspace(ctx, c, "test-id", &contentmanagement.DeleteContentmanagementWorkspaceOptions{MoveChildrenToWorkspaceId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("DeleteContentmanagementWorkspace failed: %v", err)
		}
	})
	t.Run("DeleteContentmanagementWorkspaceMember", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/contentmanagement/workspaces/test-id/members/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := contentmanagement.DeleteContentmanagementWorkspaceMember(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteContentmanagementWorkspaceMember failed: %v", err)
		}
	})
	t.Run("DeleteContentmanagementWorkspaceTagvalue", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/contentmanagement/workspaces/test-id/tagvalues/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := contentmanagement.DeleteContentmanagementWorkspaceTagvalue(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteContentmanagementWorkspaceTagvalue failed: %v", err)
		}
	})
	t.Run("GetContentmanagementDocument", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/contentmanagement/documents/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.GetContentmanagementDocument(ctx, c, "test-id", &contentmanagement.GetContentmanagementDocumentOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetContentmanagementDocument failed: %v", err)
		}
	})
	t.Run("GetContentmanagementDocumentContent", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/contentmanagement/documents/test-id/content"
		wantQuery = map[string]string{"disposition": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.GetContentmanagementDocumentContent(ctx, c, "test-id", &contentmanagement.GetContentmanagementDocumentContentOptions{Disposition: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetContentmanagementDocumentContent failed: %v", err)
		}
	})
	t.Run("GetContentmanagementDocuments", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/contentmanagement/documents"
		wantQuery = map[string]string{"name": "test", "workspaceId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.GetContentmanagementDocuments(ctx, c, "test", &contentmanagement.GetContentmanagementDocumentsOptions{Name: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetContentmanagementDocuments failed: %v", err)
		}
	})
	t.Run("GetContentmanagementQuery", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/contentmanagement/query"
		wantQuery = map[string]string{"pageSize": "1", "queryPhrase": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.GetContentmanagementQuery(ctx, c, "test", &contentmanagement.GetContentmanagementQueryOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetContentmanagementQuery failed: %v", err)
		}
	})
	t.Run("GetContentmanagementSecurityprofile", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/contentmanagement/securityprofiles/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.GetContentmanagementSecurityprofile(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetContentmanagementSecurityprofile failed: %v", err)
		}
	})
	t.Run("GetContentmanagementSecurityprofiles", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/contentmanagement/securityprofiles"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.GetContentmanagementSecurityprofiles(ctx, c)
		if err != nil {
			t.Fatalf("GetContentmanagementSecurityprofiles failed: %v", err)
		}
	})
	t.Run("GetContentmanagementShare", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/contentmanagement/shares/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.GetContentmanagementShare(ctx, c, "test-id", &contentmanagement.GetContentmanagementShareOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetContentmanagementShare failed: %v", err)
		}
	})
	t.Run("GetContentmanagementSharedSharedId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/contentmanagement/shared/test-id"
		wantQuery = map[string]string{"disposition": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.GetContentmanagementSharedSharedId(ctx, c, "test-id", &contentmanagement.GetContentmanagementSharedSharedIdOptions{Disposition: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetContentmanagementSharedSharedId failed: %v", err)
		}
	})
	t.Run("GetContentmanagementShares", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/contentmanagement/shares"
		wantQuery = map[string]string{"entityId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.GetContentmanagementShares(ctx, c, &contentmanagement.GetContentmanagementSharesOptions{EntityId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetContentmanagementShares failed: %v", err)
		}
	})
	t.Run("GetContentmanagementStatus", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/contentmanagement/status"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.GetContentmanagementStatus(ctx, c, &contentmanagement.GetContentmanagementStatusOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetContentmanagementStatus failed: %v", err)
		}
	})
	t.Run("GetContentmanagementStatusStatusId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/contentmanagement/status/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.GetContentmanagementStatusStatusId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetContentmanagementStatusStatusId failed: %v", err)
		}
	})
	t.Run("GetContentmanagementUsage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/contentmanagement/usage"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.GetContentmanagementUsage(ctx, c)
		if err != nil {
			t.Fatalf("GetContentmanagementUsage failed: %v", err)
		}
	})
	t.Run("GetContentmanagementWorkspace", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/contentmanagement/workspaces/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.GetContentmanagementWorkspace(ctx, c, "test-id", &contentmanagement.GetContentmanagementWorkspaceOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetContentmanagementWorkspace failed: %v", err)
		}
	})
	t.Run("GetContentmanagementWorkspaceDocuments", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/contentmanagement/workspaces/test-id/documents"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.GetContentmanagementWorkspaceDocuments(ctx, c, "test-id", &contentmanagement.GetContentmanagementWorkspaceDocumentsOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetContentmanagementWorkspaceDocuments failed: %v", err)
		}
	})
	t.Run("GetContentmanagementWorkspaceMember", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/contentmanagement/workspaces/test-id/members/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.GetContentmanagementWorkspaceMember(ctx, c, "test-id", "test-id", &contentmanagement.GetContentmanagementWorkspaceMemberOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetContentmanagementWorkspaceMember failed: %v", err)
		}
	})
	t.Run("GetContentmanagementWorkspaceMembers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/contentmanagement/workspaces/test-id/members"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.GetContentmanagementWorkspaceMembers(ctx, c, "test-id", &contentmanagement.GetContentmanagementWorkspaceMembersOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetContentmanagementWorkspaceMembers failed: %v", err)
		}
	})
	t.Run("GetContentmanagementWorkspaceTagvalue", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/contentmanagement/workspaces/test-id/tagvalues/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.GetContentmanagementWorkspaceTagvalue(ctx, c, "test-id", "test-id", &contentmanagement.GetContentmanagementWorkspaceTagvalueOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetContentmanagementWorkspaceTagvalue failed: %v", err)
		}
	})
	t.Run("GetContentmanagementWorkspaceTagvalues", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/contentmanagement/workspaces/test-id/tagvalues"
		wantQuery = map[string]string{"value": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.GetContentmanagementWorkspaceTagvalues(ctx, c, "test-id", &contentmanagement.GetContentmanagementWorkspaceTagvaluesOptions{Value: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetContentmanagementWorkspaceTagvalues failed: %v", err)
		}
	})
	t.Run("GetContentmanagementWorkspaces", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/contentmanagement/workspaces"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.GetContentmanagementWorkspaces(ctx, c, &contentmanagement.GetContentmanagementWorkspacesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetContentmanagementWorkspaces failed: %v", err)
		}
	})
	t.Run("PostContentmanagementDocument", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/contentmanagement/documents/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.PostContentmanagementDocument(ctx, c, "test-id", &contentmanagement.DocumentUpdate{}, &contentmanagement.PostContentmanagementDocumentOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostContentmanagementDocument failed: %v", err)
		}
	})
	t.Run("PostContentmanagementDocumentContent", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/contentmanagement/documents/test-id/content"
		wantQuery = map[string]string{"override": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.PostContentmanagementDocumentContent(ctx, c, "test-id", &contentmanagement.ReplaceRequest{}, &contentmanagement.PostContentmanagementDocumentContentOptions{Override: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostContentmanagementDocumentContent failed: %v", err)
		}
	})
	t.Run("PostContentmanagementDocuments", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/contentmanagement/documents"
		wantQuery = map[string]string{"copySource": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.PostContentmanagementDocuments(ctx, c, &contentmanagement.DocumentUpload{}, &contentmanagement.PostContentmanagementDocumentsOptions{CopySource: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostContentmanagementDocuments failed: %v", err)
		}
	})
	t.Run("PostContentmanagementQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/contentmanagement/query"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.PostContentmanagementQuery(ctx, c, &contentmanagement.QueryRequest{}, &contentmanagement.PostContentmanagementQueryOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostContentmanagementQuery failed: %v", err)
		}
	})
	t.Run("PostContentmanagementShares", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/contentmanagement/shares"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.PostContentmanagementShares(ctx, c, &contentmanagement.CreateShareRequest{})
		if err != nil {
			t.Fatalf("PostContentmanagementShares failed: %v", err)
		}
	})
	t.Run("PostContentmanagementWorkspaceTagvalues", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/contentmanagement/workspaces/test-id/tagvalues"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.PostContentmanagementWorkspaceTagvalues(ctx, c, "test-id", &contentmanagement.TagValue{})
		if err != nil {
			t.Fatalf("PostContentmanagementWorkspaceTagvalues failed: %v", err)
		}
	})
	t.Run("PostContentmanagementWorkspaceTagvaluesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/contentmanagement/workspaces/test-id/tagvalues/query"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.PostContentmanagementWorkspaceTagvaluesQuery(ctx, c, "test-id", &contentmanagement.TagQueryRequest{}, &contentmanagement.PostContentmanagementWorkspaceTagvaluesQueryOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("PostContentmanagementWorkspaceTagvaluesQuery failed: %v", err)
		}
	})
	t.Run("PostContentmanagementWorkspaces", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/contentmanagement/workspaces"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.PostContentmanagementWorkspaces(ctx, c, &contentmanagement.WorkspaceCreate{})
		if err != nil {
			t.Fatalf("PostContentmanagementWorkspaces failed: %v", err)
		}
	})
	t.Run("PutContentmanagementWorkspace", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/contentmanagement/workspaces/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.PutContentmanagementWorkspace(ctx, c, "test-id", &contentmanagement.Workspace{})
		if err != nil {
			t.Fatalf("PutContentmanagementWorkspace failed: %v", err)
		}
	})
	t.Run("PutContentmanagementWorkspaceMember", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/contentmanagement/workspaces/test-id/members/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.PutContentmanagementWorkspaceMember(ctx, c, "test-id", "test-id", &contentmanagement.WorkspaceMember{})
		if err != nil {
			t.Fatalf("PutContentmanagementWorkspaceMember failed: %v", err)
		}
	})
	t.Run("PutContentmanagementWorkspaceTagvalue", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/contentmanagement/workspaces/test-id/tagvalues/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := contentmanagement.PutContentmanagementWorkspaceTagvalue(ctx, c, "test-id", "test-id", &contentmanagement.TagValue{})
		if err != nil {
			t.Fatalf("PutContentmanagementWorkspaceTagvalue failed: %v", err)
		}
	})
}
