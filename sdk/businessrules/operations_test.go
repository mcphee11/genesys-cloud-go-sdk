package businessrules_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/businessrules"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

func TestBusinessrulesEndpoints(t *testing.T) {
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

	t.Run("DeleteBusinessrulesDecisiontable", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/businessrules/decisiontables/test-id"
		wantQuery = map[string]string{"forceDelete": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := businessrules.DeleteBusinessrulesDecisiontable(ctx, c, "test-id", &businessrules.DeleteBusinessrulesDecisiontableOptions{ForceDelete: client.Ptr(true)})
		if err != nil {
			t.Fatalf("DeleteBusinessrulesDecisiontable failed: %v", err)
		}
	})
	t.Run("DeleteBusinessrulesDecisiontableExport", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/exports/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := businessrules.DeleteBusinessrulesDecisiontableExport(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteBusinessrulesDecisiontableExport failed: %v", err)
		}
	})
	t.Run("DeleteBusinessrulesDecisiontableImport", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/imports/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := businessrules.DeleteBusinessrulesDecisiontableImport(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteBusinessrulesDecisiontableImport failed: %v", err)
		}
	})
	t.Run("DeleteBusinessrulesDecisiontableVersion", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/versions/1"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := businessrules.DeleteBusinessrulesDecisiontableVersion(ctx, c, "test-id", 1)
		if err != nil {
			t.Fatalf("DeleteBusinessrulesDecisiontableVersion failed: %v", err)
		}
	})
	t.Run("DeleteBusinessrulesDecisiontableVersionRow", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/versions/1/rows/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := businessrules.DeleteBusinessrulesDecisiontableVersionRow(ctx, c, "test-id", 1, "test-id")
		if err != nil {
			t.Fatalf("DeleteBusinessrulesDecisiontableVersionRow failed: %v", err)
		}
	})
	t.Run("DeleteBusinessrulesDecisiontableVersionSnapshot", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/versions/1/snapshot"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := businessrules.DeleteBusinessrulesDecisiontableVersionSnapshot(ctx, c, "test-id", 1)
		if err != nil {
			t.Fatalf("DeleteBusinessrulesDecisiontableVersionSnapshot failed: %v", err)
		}
	})
	t.Run("DeleteBusinessrulesSchema", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/businessrules/schemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := businessrules.DeleteBusinessrulesSchema(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteBusinessrulesSchema failed: %v", err)
		}
	})
	t.Run("GetBusinessrulesDecisiontable", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/businessrules/decisiontables/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.GetBusinessrulesDecisiontable(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetBusinessrulesDecisiontable failed: %v", err)
		}
	})
	t.Run("GetBusinessrulesDecisiontableExport", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/exports/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.GetBusinessrulesDecisiontableExport(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetBusinessrulesDecisiontableExport failed: %v", err)
		}
	})
	t.Run("GetBusinessrulesDecisiontableExports", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/exports"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.GetBusinessrulesDecisiontableExports(ctx, c, "test-id", &businessrules.GetBusinessrulesDecisiontableExportsOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetBusinessrulesDecisiontableExports failed: %v", err)
		}
	})
	t.Run("GetBusinessrulesDecisiontableImport", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/imports/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.GetBusinessrulesDecisiontableImport(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetBusinessrulesDecisiontableImport failed: %v", err)
		}
	})
	t.Run("GetBusinessrulesDecisiontableImports", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/imports"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.GetBusinessrulesDecisiontableImports(ctx, c, "test-id", &businessrules.GetBusinessrulesDecisiontableImportsOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetBusinessrulesDecisiontableImports failed: %v", err)
		}
	})
	t.Run("GetBusinessrulesDecisiontableVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/versions/1"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.GetBusinessrulesDecisiontableVersion(ctx, c, "test-id", 1)
		if err != nil {
			t.Fatalf("GetBusinessrulesDecisiontableVersion failed: %v", err)
		}
	})
	t.Run("GetBusinessrulesDecisiontableVersionRow", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/versions/1/rows/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.GetBusinessrulesDecisiontableVersionRow(ctx, c, "test-id", 1, "test-id")
		if err != nil {
			t.Fatalf("GetBusinessrulesDecisiontableVersionRow failed: %v", err)
		}
	})
	t.Run("GetBusinessrulesDecisiontableVersionRows", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/versions/1/rows"
		wantQuery = map[string]string{"pageNumber": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.GetBusinessrulesDecisiontableVersionRows(ctx, c, "test-id", 1, &businessrules.GetBusinessrulesDecisiontableVersionRowsOptions{PageNumber: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetBusinessrulesDecisiontableVersionRows failed: %v", err)
		}
	})
	t.Run("GetBusinessrulesDecisiontableVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/versions"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.GetBusinessrulesDecisiontableVersions(ctx, c, "test-id", &businessrules.GetBusinessrulesDecisiontableVersionsOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetBusinessrulesDecisiontableVersions failed: %v", err)
		}
	})
	t.Run("GetBusinessrulesDecisiontables", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/businessrules/decisiontables"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.GetBusinessrulesDecisiontables(ctx, c, &businessrules.GetBusinessrulesDecisiontablesOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetBusinessrulesDecisiontables failed: %v", err)
		}
	})
	t.Run("GetBusinessrulesDecisiontablesSearch", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/businessrules/decisiontables/search"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.GetBusinessrulesDecisiontablesSearch(ctx, c, &businessrules.GetBusinessrulesDecisiontablesSearchOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetBusinessrulesDecisiontablesSearch failed: %v", err)
		}
	})
	t.Run("GetBusinessrulesSchema", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/businessrules/schemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.GetBusinessrulesSchema(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetBusinessrulesSchema failed: %v", err)
		}
	})
	t.Run("GetBusinessrulesSchemaVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/businessrules/schemas/test-id/versions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.GetBusinessrulesSchemaVersion(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetBusinessrulesSchemaVersion failed: %v", err)
		}
	})
	t.Run("GetBusinessrulesSchemaVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/businessrules/schemas/test-id/versions"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.GetBusinessrulesSchemaVersions(ctx, c, "test-id", &businessrules.GetBusinessrulesSchemaVersionsOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetBusinessrulesSchemaVersions failed: %v", err)
		}
	})
	t.Run("GetBusinessrulesSchemas", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/businessrules/schemas"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.GetBusinessrulesSchemas(ctx, c)
		if err != nil {
			t.Fatalf("GetBusinessrulesSchemas failed: %v", err)
		}
	})
	t.Run("GetBusinessrulesSchemasCoretype", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/businessrules/schemas/coretypes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.GetBusinessrulesSchemasCoretype(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetBusinessrulesSchemasCoretype failed: %v", err)
		}
	})
	t.Run("GetBusinessrulesSchemasCoretypes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/businessrules/schemas/coretypes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.GetBusinessrulesSchemasCoretypes(ctx, c)
		if err != nil {
			t.Fatalf("GetBusinessrulesSchemasCoretypes failed: %v", err)
		}
	})
	t.Run("PatchBusinessrulesDecisiontable", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/businessrules/decisiontables/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.PatchBusinessrulesDecisiontable(ctx, c, "test-id", &businessrules.UpdateDecisionTableRequest{})
		if err != nil {
			t.Fatalf("PatchBusinessrulesDecisiontable failed: %v", err)
		}
	})
	t.Run("PatchBusinessrulesDecisiontableImport", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/imports/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.PatchBusinessrulesDecisiontableImport(ctx, c, "test-id", "test-id", &businessrules.UpdateDecisionTableImportJobRequest{})
		if err != nil {
			t.Fatalf("PatchBusinessrulesDecisiontableImport failed: %v", err)
		}
	})
	t.Run("PatchBusinessrulesDecisiontableVersion", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/versions/1"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.PatchBusinessrulesDecisiontableVersion(ctx, c, "test-id", 1, &businessrules.UpdateDecisionTableVersionRequest{})
		if err != nil {
			t.Fatalf("PatchBusinessrulesDecisiontableVersion failed: %v", err)
		}
	})
	t.Run("PostBusinessrulesDecisiontableExecute", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/execute"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.PostBusinessrulesDecisiontableExecute(ctx, c, "test-id", &businessrules.DecisionTableExecutionRequest{})
		if err != nil {
			t.Fatalf("PostBusinessrulesDecisiontableExecute failed: %v", err)
		}
	})
	t.Run("PostBusinessrulesDecisiontableExports", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/exports"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.PostBusinessrulesDecisiontableExports(ctx, c, "test-id", &businessrules.DecisionTableExportJobRequest{})
		if err != nil {
			t.Fatalf("PostBusinessrulesDecisiontableExports failed: %v", err)
		}
	})
	t.Run("PostBusinessrulesDecisiontableImports", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/imports"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.PostBusinessrulesDecisiontableImports(ctx, c, "test-id", &businessrules.CreateDecisionTableImportJobRequest{})
		if err != nil {
			t.Fatalf("PostBusinessrulesDecisiontableImports failed: %v", err)
		}
	})
	t.Run("PostBusinessrulesDecisiontableVersionCopy", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/versions/1/copy"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.PostBusinessrulesDecisiontableVersionCopy(ctx, c, "test-id", 1, &businessrules.CopyDecisionTableRequest{})
		if err != nil {
			t.Fatalf("PostBusinessrulesDecisiontableVersionCopy failed: %v", err)
		}
	})
	t.Run("PostBusinessrulesDecisiontableVersionExecute", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/versions/1/execute"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.PostBusinessrulesDecisiontableVersionExecute(ctx, c, "test-id", 1, &businessrules.DecisionTableExecutionRequest{})
		if err != nil {
			t.Fatalf("PostBusinessrulesDecisiontableVersionExecute failed: %v", err)
		}
	})
	t.Run("PostBusinessrulesDecisiontableVersionRollback", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/versions/1/rollback"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.PostBusinessrulesDecisiontableVersionRollback(ctx, c, "test-id", 1, &businessrules.RollbackDecisionTableVersionRequest{})
		if err != nil {
			t.Fatalf("PostBusinessrulesDecisiontableVersionRollback failed: %v", err)
		}
	})
	t.Run("PostBusinessrulesDecisiontableVersionRows", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/versions/1/rows"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.PostBusinessrulesDecisiontableVersionRows(ctx, c, "test-id", 1, &businessrules.CreateDecisionTableRowRequest{})
		if err != nil {
			t.Fatalf("PostBusinessrulesDecisiontableVersionRows failed: %v", err)
		}
	})
	t.Run("PostBusinessrulesDecisiontableVersionRowsBulkAdd", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/versions/1/rows/bulk/add"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.PostBusinessrulesDecisiontableVersionRowsBulkAdd(ctx, c, "test-id", 1, &businessrules.BulkAddDecisionTableRowsRequest{})
		if err != nil {
			t.Fatalf("PostBusinessrulesDecisiontableVersionRowsBulkAdd failed: %v", err)
		}
	})
	t.Run("PostBusinessrulesDecisiontableVersionRowsBulkRemove", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/versions/1/rows/bulk/remove"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := businessrules.PostBusinessrulesDecisiontableVersionRowsBulkRemove(ctx, c, "test-id", 1, &businessrules.BulkDeleteDecisionTableRowsRequest{})
		if err != nil {
			t.Fatalf("PostBusinessrulesDecisiontableVersionRowsBulkRemove failed: %v", err)
		}
	})
	t.Run("PostBusinessrulesDecisiontableVersionRowsBulkUpdate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/versions/1/rows/bulk/update"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.PostBusinessrulesDecisiontableVersionRowsBulkUpdate(ctx, c, "test-id", 1, &businessrules.BulkUpdateDecisionTableRowsRequest{})
		if err != nil {
			t.Fatalf("PostBusinessrulesDecisiontableVersionRowsBulkUpdate failed: %v", err)
		}
	})
	t.Run("PostBusinessrulesDecisiontableVersionRowsSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/versions/1/rows/search"
		wantQuery = map[string]string{"pageNumber": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.PostBusinessrulesDecisiontableVersionRowsSearch(ctx, c, "test-id", 1, &businessrules.SearchDecisionTableRowsRequest{}, &businessrules.PostBusinessrulesDecisiontableVersionRowsSearchOptions{PageNumber: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostBusinessrulesDecisiontableVersionRowsSearch failed: %v", err)
		}
	})
	t.Run("PostBusinessrulesDecisiontableVersionSnapshot", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/versions/1/snapshot"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.PostBusinessrulesDecisiontableVersionSnapshot(ctx, c, "test-id", 1, &businessrules.CreateDecisionTableSnapshotRequest{})
		if err != nil {
			t.Fatalf("PostBusinessrulesDecisiontableVersionSnapshot failed: %v", err)
		}
	})
	t.Run("PostBusinessrulesDecisiontableVersionSync", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/versions/1/sync"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.PostBusinessrulesDecisiontableVersionSync(ctx, c, "test-id", 1)
		if err != nil {
			t.Fatalf("PostBusinessrulesDecisiontableVersionSync failed: %v", err)
		}
	})
	t.Run("PostBusinessrulesDecisiontableVersions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/versions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.PostBusinessrulesDecisiontableVersions(ctx, c, "test-id", &businessrules.CreateDecisionTableVersionRequest{})
		if err != nil {
			t.Fatalf("PostBusinessrulesDecisiontableVersions failed: %v", err)
		}
	})
	t.Run("PostBusinessrulesDecisiontables", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/businessrules/decisiontables"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.PostBusinessrulesDecisiontables(ctx, c, &businessrules.CreateDecisionTableRequest{})
		if err != nil {
			t.Fatalf("PostBusinessrulesDecisiontables failed: %v", err)
		}
	})
	t.Run("PostBusinessrulesSchemas", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/businessrules/schemas"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.PostBusinessrulesSchemas(ctx, c, &businessrules.BusinessRulesSchemaCreateRequest{})
		if err != nil {
			t.Fatalf("PostBusinessrulesSchemas failed: %v", err)
		}
	})
	t.Run("PutBusinessrulesDecisiontableVersionPublish", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/versions/1/publish"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.PutBusinessrulesDecisiontableVersionPublish(ctx, c, "test-id", 1)
		if err != nil {
			t.Fatalf("PutBusinessrulesDecisiontableVersionPublish failed: %v", err)
		}
	})
	t.Run("PutBusinessrulesDecisiontableVersionRow", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/businessrules/decisiontables/test-id/versions/1/rows/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.PutBusinessrulesDecisiontableVersionRow(ctx, c, "test-id", 1, "test-id", &businessrules.PutDecisionTableRowRequest{})
		if err != nil {
			t.Fatalf("PutBusinessrulesDecisiontableVersionRow failed: %v", err)
		}
	})
	t.Run("PutBusinessrulesSchema", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/businessrules/schemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := businessrules.PutBusinessrulesSchema(ctx, c, "test-id", &businessrules.BusinessRulesSchemaUpdateRequest{})
		if err != nil {
			t.Fatalf("PutBusinessrulesSchema failed: %v", err)
		}
	})
}
