package taskmanagement_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/taskmanagement"
)

func TestTaskmanagementEndpoints(t *testing.T) {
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

	t.Run("DeleteTaskmanagementWorkbin", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/taskmanagement/workbins/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := taskmanagement.DeleteTaskmanagementWorkbin(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteTaskmanagementWorkbin failed: %v", err)
		}
	})
	t.Run("DeleteTaskmanagementWorkitem", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/taskmanagement/workitems/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := taskmanagement.DeleteTaskmanagementWorkitem(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteTaskmanagementWorkitem failed: %v", err)
		}
	})
	t.Run("DeleteTaskmanagementWorkitemsBulkAddJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/taskmanagement/workitems/bulk/add/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := taskmanagement.DeleteTaskmanagementWorkitemsBulkAddJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteTaskmanagementWorkitemsBulkAddJob failed: %v", err)
		}
	})
	t.Run("DeleteTaskmanagementWorkitemsBulkTerminateJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/taskmanagement/workitems/bulk/terminate/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := taskmanagement.DeleteTaskmanagementWorkitemsBulkTerminateJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteTaskmanagementWorkitemsBulkTerminateJob failed: %v", err)
		}
	})
	t.Run("DeleteTaskmanagementWorkitemsSchema", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/taskmanagement/workitems/schemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := taskmanagement.DeleteTaskmanagementWorkitemsSchema(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteTaskmanagementWorkitemsSchema failed: %v", err)
		}
	})
	t.Run("DeleteTaskmanagementWorktype", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := taskmanagement.DeleteTaskmanagementWorktype(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteTaskmanagementWorktype failed: %v", err)
		}
	})
	t.Run("DeleteTaskmanagementWorktypeFlowsDatebasedRule", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/flows/datebased/rules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := taskmanagement.DeleteTaskmanagementWorktypeFlowsDatebasedRule(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteTaskmanagementWorktypeFlowsDatebasedRule failed: %v", err)
		}
	})
	t.Run("DeleteTaskmanagementWorktypeFlowsOnattributechangeRule", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/flows/onattributechange/rules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := taskmanagement.DeleteTaskmanagementWorktypeFlowsOnattributechangeRule(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteTaskmanagementWorktypeFlowsOnattributechangeRule failed: %v", err)
		}
	})
	t.Run("DeleteTaskmanagementWorktypeFlowsOncreateRule", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/flows/oncreate/rules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := taskmanagement.DeleteTaskmanagementWorktypeFlowsOncreateRule(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteTaskmanagementWorktypeFlowsOncreateRule failed: %v", err)
		}
	})
	t.Run("DeleteTaskmanagementWorktypeStatus", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/statuses/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := taskmanagement.DeleteTaskmanagementWorktypeStatus(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteTaskmanagementWorktypeStatus failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkbin", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workbins/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkbin(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkbin failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkbinHistory", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workbins/test-id/history"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkbinHistory(ctx, c, "test-id", &taskmanagement.GetTaskmanagementWorkbinHistoryOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkbinHistory failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkbinVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workbins/test-id/versions/1"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkbinVersion(ctx, c, "test-id", 1)
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkbinVersion failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkbinVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workbins/test-id/versions"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkbinVersions(ctx, c, "test-id", &taskmanagement.GetTaskmanagementWorkbinVersionsOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkbinVersions failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkitem", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workitems/test-id"
		wantQuery = map[string]string{"expands": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkitem(ctx, c, "test-id", &taskmanagement.GetTaskmanagementWorkitemOptions{Expands: []string{"val"}})
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkitem failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkitemHistory", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workitems/test-id/history"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkitemHistory(ctx, c, "test-id", &taskmanagement.GetTaskmanagementWorkitemHistoryOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkitemHistory failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkitemUserWrapups", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workitems/test-id/users/test-id/wrapups"
		wantQuery = map[string]string{"expands": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkitemUserWrapups(ctx, c, "test-id", "test-id", &taskmanagement.GetTaskmanagementWorkitemUserWrapupsOptions{Expands: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkitemUserWrapups failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkitemVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workitems/test-id/versions/1"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkitemVersion(ctx, c, "test-id", 1)
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkitemVersion failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkitemVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workitems/test-id/versions"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkitemVersions(ctx, c, "test-id", &taskmanagement.GetTaskmanagementWorkitemVersionsOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkitemVersions failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkitemWrapups", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workitems/test-id/wrapups"
		wantQuery = map[string]string{"expands": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkitemWrapups(ctx, c, "test-id", &taskmanagement.GetTaskmanagementWorkitemWrapupsOptions{Expands: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkitemWrapups failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkitemsBulkAddJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workitems/bulk/add/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkitemsBulkAddJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkitemsBulkAddJob failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkitemsBulkAddJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workitems/bulk/add/jobs/test-id/results"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkitemsBulkAddJobResults(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkitemsBulkAddJobResults failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkitemsBulkJobsUsersMe", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workitems/bulk/jobs/users/me"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkitemsBulkJobsUsersMe(ctx, c, &taskmanagement.GetTaskmanagementWorkitemsBulkJobsUsersMeOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkitemsBulkJobsUsersMe failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkitemsBulkTerminateJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workitems/bulk/terminate/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkitemsBulkTerminateJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkitemsBulkTerminateJob failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkitemsBulkTerminateJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workitems/bulk/terminate/jobs/test-id/results"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkitemsBulkTerminateJobResults(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkitemsBulkTerminateJobResults failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkitemsQueryJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workitems/query/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkitemsQueryJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkitemsQueryJob failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkitemsQueryJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workitems/query/jobs/test-id/results"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkitemsQueryJobResults(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkitemsQueryJobResults failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkitemsSchema", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workitems/schemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkitemsSchema(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkitemsSchema failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkitemsSchemaVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workitems/schemas/test-id/versions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkitemsSchemaVersion(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkitemsSchemaVersion failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkitemsSchemaVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workitems/schemas/test-id/versions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkitemsSchemaVersions(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkitemsSchemaVersions failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkitemsSchemas", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workitems/schemas"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkitemsSchemas(ctx, c)
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkitemsSchemas failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkitemsSchemasCoretype", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workitems/schemas/coretypes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkitemsSchemasCoretype(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkitemsSchemasCoretype failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkitemsSchemasCoretypes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workitems/schemas/coretypes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkitemsSchemasCoretypes(ctx, c)
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkitemsSchemasCoretypes failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorkitemsSchemasLimits", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/workitems/schemas/limits"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorkitemsSchemasLimits(ctx, c)
		if err != nil {
			t.Fatalf("GetTaskmanagementWorkitemsSchemasLimits failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorktype", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id"
		wantQuery = map[string]string{"expands": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorktype(ctx, c, "test-id", &taskmanagement.GetTaskmanagementWorktypeOptions{Expands: []string{"val"}})
		if err != nil {
			t.Fatalf("GetTaskmanagementWorktype failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorktypeFlowsDatebasedRule", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/flows/datebased/rules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorktypeFlowsDatebasedRule(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetTaskmanagementWorktypeFlowsDatebasedRule failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorktypeFlowsDatebasedRules", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/flows/datebased/rules"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorktypeFlowsDatebasedRules(ctx, c, "test-id", &taskmanagement.GetTaskmanagementWorktypeFlowsDatebasedRulesOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetTaskmanagementWorktypeFlowsDatebasedRules failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorktypeFlowsOnattributechangeRule", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/flows/onattributechange/rules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorktypeFlowsOnattributechangeRule(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetTaskmanagementWorktypeFlowsOnattributechangeRule failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorktypeFlowsOnattributechangeRules", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/flows/onattributechange/rules"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorktypeFlowsOnattributechangeRules(ctx, c, "test-id", &taskmanagement.GetTaskmanagementWorktypeFlowsOnattributechangeRulesOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetTaskmanagementWorktypeFlowsOnattributechangeRules failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorktypeFlowsOncreateRule", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/flows/oncreate/rules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorktypeFlowsOncreateRule(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetTaskmanagementWorktypeFlowsOncreateRule failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorktypeFlowsOncreateRules", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/flows/oncreate/rules"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorktypeFlowsOncreateRules(ctx, c, "test-id", &taskmanagement.GetTaskmanagementWorktypeFlowsOncreateRulesOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetTaskmanagementWorktypeFlowsOncreateRules failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorktypeHistory", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/history"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorktypeHistory(ctx, c, "test-id", &taskmanagement.GetTaskmanagementWorktypeHistoryOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetTaskmanagementWorktypeHistory failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorktypeStatus", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/statuses/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorktypeStatus(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetTaskmanagementWorktypeStatus failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorktypeStatuses", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/statuses"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorktypeStatuses(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTaskmanagementWorktypeStatuses failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorktypeVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/versions/1"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorktypeVersion(ctx, c, "test-id", 1)
		if err != nil {
			t.Fatalf("GetTaskmanagementWorktypeVersion failed: %v", err)
		}
	})
	t.Run("GetTaskmanagementWorktypeVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/versions"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.GetTaskmanagementWorktypeVersions(ctx, c, "test-id", &taskmanagement.GetTaskmanagementWorktypeVersionsOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetTaskmanagementWorktypeVersions failed: %v", err)
		}
	})
	t.Run("PatchTaskmanagementWorkbin", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/taskmanagement/workbins/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PatchTaskmanagementWorkbin(ctx, c, "test-id", &taskmanagement.WorkbinUpdate{})
		if err != nil {
			t.Fatalf("PatchTaskmanagementWorkbin failed: %v", err)
		}
	})
	t.Run("PatchTaskmanagementWorkitem", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/taskmanagement/workitems/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PatchTaskmanagementWorkitem(ctx, c, "test-id", &taskmanagement.WorkitemUpdate{})
		if err != nil {
			t.Fatalf("PatchTaskmanagementWorkitem failed: %v", err)
		}
	})
	t.Run("PatchTaskmanagementWorkitemAssignment", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/taskmanagement/workitems/test-id/assignment"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := taskmanagement.PatchTaskmanagementWorkitemAssignment(ctx, c, "test-id", &taskmanagement.WorkitemManualAssign{})
		if err != nil {
			t.Fatalf("PatchTaskmanagementWorkitemAssignment failed: %v", err)
		}
	})
	t.Run("PatchTaskmanagementWorkitemUserWrapups", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/taskmanagement/workitems/test-id/users/test-id/wrapups"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := taskmanagement.PatchTaskmanagementWorkitemUserWrapups(ctx, c, "test-id", "test-id", &taskmanagement.WorkitemWrapupUpdate{})
		if err != nil {
			t.Fatalf("PatchTaskmanagementWorkitemUserWrapups failed: %v", err)
		}
	})
	t.Run("PatchTaskmanagementWorkitemUsersMeWrapups", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/taskmanagement/workitems/test-id/users/me/wrapups"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := taskmanagement.PatchTaskmanagementWorkitemUsersMeWrapups(ctx, c, "test-id", &taskmanagement.WorkitemWrapupUpdate{})
		if err != nil {
			t.Fatalf("PatchTaskmanagementWorkitemUsersMeWrapups failed: %v", err)
		}
	})
	t.Run("PatchTaskmanagementWorkitemsBulkAddJob", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/taskmanagement/workitems/bulk/add/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PatchTaskmanagementWorkitemsBulkAddJob(ctx, c, "test-id", &taskmanagement.BulkJobUpdate{})
		if err != nil {
			t.Fatalf("PatchTaskmanagementWorkitemsBulkAddJob failed: %v", err)
		}
	})
	t.Run("PatchTaskmanagementWorkitemsBulkTerminateJob", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/taskmanagement/workitems/bulk/terminate/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PatchTaskmanagementWorkitemsBulkTerminateJob(ctx, c, "test-id", &taskmanagement.BulkJobUpdate{})
		if err != nil {
			t.Fatalf("PatchTaskmanagementWorkitemsBulkTerminateJob failed: %v", err)
		}
	})
	t.Run("PatchTaskmanagementWorktype", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PatchTaskmanagementWorktype(ctx, c, "test-id", &taskmanagement.WorktypeUpdate{})
		if err != nil {
			t.Fatalf("PatchTaskmanagementWorktype failed: %v", err)
		}
	})
	t.Run("PatchTaskmanagementWorktypeFlowsDatebasedRule", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/flows/datebased/rules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PatchTaskmanagementWorktypeFlowsDatebasedRule(ctx, c, "test-id", "test-id", &taskmanagement.WorkitemDateBasedRuleUpdate{})
		if err != nil {
			t.Fatalf("PatchTaskmanagementWorktypeFlowsDatebasedRule failed: %v", err)
		}
	})
	t.Run("PatchTaskmanagementWorktypeFlowsOnattributechangeRule", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/flows/onattributechange/rules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PatchTaskmanagementWorktypeFlowsOnattributechangeRule(ctx, c, "test-id", "test-id", &taskmanagement.WorkitemOnAttributeChangeRuleUpdate{})
		if err != nil {
			t.Fatalf("PatchTaskmanagementWorktypeFlowsOnattributechangeRule failed: %v", err)
		}
	})
	t.Run("PatchTaskmanagementWorktypeFlowsOncreateRule", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/flows/oncreate/rules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PatchTaskmanagementWorktypeFlowsOncreateRule(ctx, c, "test-id", "test-id", &taskmanagement.WorkitemOnCreateRuleUpdate{})
		if err != nil {
			t.Fatalf("PatchTaskmanagementWorktypeFlowsOncreateRule failed: %v", err)
		}
	})
	t.Run("PatchTaskmanagementWorktypeStatus", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/statuses/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PatchTaskmanagementWorktypeStatus(ctx, c, "test-id", "test-id", &taskmanagement.WorkitemStatusUpdate{})
		if err != nil {
			t.Fatalf("PatchTaskmanagementWorktypeStatus failed: %v", err)
		}
	})
	t.Run("PostTaskmanagementWorkbins", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/taskmanagement/workbins"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PostTaskmanagementWorkbins(ctx, c, &taskmanagement.WorkbinCreate{})
		if err != nil {
			t.Fatalf("PostTaskmanagementWorkbins failed: %v", err)
		}
	})
	t.Run("PostTaskmanagementWorkbinsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/taskmanagement/workbins/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PostTaskmanagementWorkbinsQuery(ctx, c, &taskmanagement.WorkbinQueryRequest{})
		if err != nil {
			t.Fatalf("PostTaskmanagementWorkbinsQuery failed: %v", err)
		}
	})
	t.Run("PostTaskmanagementWorkitemAcdCancel", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/taskmanagement/workitems/test-id/acd/cancel"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PostTaskmanagementWorkitemAcdCancel(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostTaskmanagementWorkitemAcdCancel failed: %v", err)
		}
	})
	t.Run("PostTaskmanagementWorkitemDisconnect", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/taskmanagement/workitems/test-id/disconnect"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PostTaskmanagementWorkitemDisconnect(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostTaskmanagementWorkitemDisconnect failed: %v", err)
		}
	})
	t.Run("PostTaskmanagementWorkitemTerminate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/taskmanagement/workitems/test-id/terminate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PostTaskmanagementWorkitemTerminate(ctx, c, "test-id", &taskmanagement.WorkitemTerminate{})
		if err != nil {
			t.Fatalf("PostTaskmanagementWorkitemTerminate failed: %v", err)
		}
	})
	t.Run("PostTaskmanagementWorkitems", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/taskmanagement/workitems"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PostTaskmanagementWorkitems(ctx, c, &taskmanagement.WorkitemCreate{})
		if err != nil {
			t.Fatalf("PostTaskmanagementWorkitems failed: %v", err)
		}
	})
	t.Run("PostTaskmanagementWorkitemsBulkAddJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/taskmanagement/workitems/bulk/add/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PostTaskmanagementWorkitemsBulkAddJobs(ctx, c, &taskmanagement.BulkJobAddRequest{})
		if err != nil {
			t.Fatalf("PostTaskmanagementWorkitemsBulkAddJobs failed: %v", err)
		}
	})
	t.Run("PostTaskmanagementWorkitemsBulkTerminateJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/taskmanagement/workitems/bulk/terminate/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PostTaskmanagementWorkitemsBulkTerminateJobs(ctx, c, &taskmanagement.BulkJobTerminateRequest{})
		if err != nil {
			t.Fatalf("PostTaskmanagementWorkitemsBulkTerminateJobs failed: %v", err)
		}
	})
	t.Run("PostTaskmanagementWorkitemsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/taskmanagement/workitems/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PostTaskmanagementWorkitemsQuery(ctx, c, &taskmanagement.WorkitemQueryPostRequest{})
		if err != nil {
			t.Fatalf("PostTaskmanagementWorkitemsQuery failed: %v", err)
		}
	})
	t.Run("PostTaskmanagementWorkitemsQueryJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/taskmanagement/workitems/query/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PostTaskmanagementWorkitemsQueryJobs(ctx, c, &taskmanagement.WorkitemQueryJobCreate{})
		if err != nil {
			t.Fatalf("PostTaskmanagementWorkitemsQueryJobs failed: %v", err)
		}
	})
	t.Run("PostTaskmanagementWorkitemsSchemas", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/taskmanagement/workitems/schemas"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PostTaskmanagementWorkitemsSchemas(ctx, c, &taskmanagement.DataSchema{})
		if err != nil {
			t.Fatalf("PostTaskmanagementWorkitemsSchemas failed: %v", err)
		}
	})
	t.Run("PostTaskmanagementWorktypeFlowsDatebasedRules", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/flows/datebased/rules"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PostTaskmanagementWorktypeFlowsDatebasedRules(ctx, c, "test-id", &taskmanagement.WorkitemDateBasedRuleCreate{})
		if err != nil {
			t.Fatalf("PostTaskmanagementWorktypeFlowsDatebasedRules failed: %v", err)
		}
	})
	t.Run("PostTaskmanagementWorktypeFlowsOnattributechangeRules", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/flows/onattributechange/rules"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PostTaskmanagementWorktypeFlowsOnattributechangeRules(ctx, c, "test-id", &taskmanagement.WorkitemOnAttributeChangeRuleCreate{})
		if err != nil {
			t.Fatalf("PostTaskmanagementWorktypeFlowsOnattributechangeRules failed: %v", err)
		}
	})
	t.Run("PostTaskmanagementWorktypeFlowsOncreateRules", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/flows/oncreate/rules"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PostTaskmanagementWorktypeFlowsOncreateRules(ctx, c, "test-id", &taskmanagement.WorkitemOnCreateRuleCreate{})
		if err != nil {
			t.Fatalf("PostTaskmanagementWorktypeFlowsOncreateRules failed: %v", err)
		}
	})
	t.Run("PostTaskmanagementWorktypeStatuses", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/taskmanagement/worktypes/test-id/statuses"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PostTaskmanagementWorktypeStatuses(ctx, c, "test-id", &taskmanagement.WorkitemStatusCreate{})
		if err != nil {
			t.Fatalf("PostTaskmanagementWorktypeStatuses failed: %v", err)
		}
	})
	t.Run("PostTaskmanagementWorktypes", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/taskmanagement/worktypes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PostTaskmanagementWorktypes(ctx, c, &taskmanagement.WorktypeCreate{})
		if err != nil {
			t.Fatalf("PostTaskmanagementWorktypes failed: %v", err)
		}
	})
	t.Run("PostTaskmanagementWorktypesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/taskmanagement/worktypes/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PostTaskmanagementWorktypesQuery(ctx, c, &taskmanagement.WorktypeQueryRequest{})
		if err != nil {
			t.Fatalf("PostTaskmanagementWorktypesQuery failed: %v", err)
		}
	})
	t.Run("PutTaskmanagementWorkitemsSchema", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/taskmanagement/workitems/schemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := taskmanagement.PutTaskmanagementWorkitemsSchema(ctx, c, "test-id", &taskmanagement.DataSchema{})
		if err != nil {
			t.Fatalf("PutTaskmanagementWorkitemsSchema failed: %v", err)
		}
	})
}
