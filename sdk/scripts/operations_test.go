package scripts_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/scripts"
)

func TestScriptsEndpoints(t *testing.T) {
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

	t.Run("GetScript", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scripts/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scripts.GetScript(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetScript failed: %v", err)
		}
	})
	t.Run("GetScriptPage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scripts/test-id/pages/test-id"
		wantQuery = map[string]string{"scriptDataVersion": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scripts.GetScriptPage(ctx, c, "test-id", "test-id", &scripts.GetScriptPageOptions{ScriptDataVersion: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetScriptPage failed: %v", err)
		}
	})
	t.Run("GetScriptPages", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scripts/test-id/pages"
		wantQuery = map[string]string{"scriptDataVersion": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := scripts.GetScriptPages(ctx, c, "test-id", &scripts.GetScriptPagesOptions{ScriptDataVersion: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetScriptPages failed: %v", err)
		}
	})
	t.Run("GetScripts", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scripts"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scripts.GetScripts(ctx, c, &scripts.GetScriptsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetScripts failed: %v", err)
		}
	})
	t.Run("GetScriptsDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scripts/divisionviews"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scripts.GetScriptsDivisionviews(ctx, c, &scripts.GetScriptsDivisionviewsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetScriptsDivisionviews failed: %v", err)
		}
	})
	t.Run("GetScriptsPublished", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scripts/published"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scripts.GetScriptsPublished(ctx, c, &scripts.GetScriptsPublishedOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetScriptsPublished failed: %v", err)
		}
	})
	t.Run("GetScriptsPublishedDivisionviewVariables", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scripts/published/divisionviews/test-id/variables"
		wantQuery = map[string]string{"input": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scripts.GetScriptsPublishedDivisionviewVariables(ctx, c, "test-id", &scripts.GetScriptsPublishedDivisionviewVariablesOptions{Input: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetScriptsPublishedDivisionviewVariables failed: %v", err)
		}
	})
	t.Run("GetScriptsPublishedDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scripts/published/divisionviews"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scripts.GetScriptsPublishedDivisionviews(ctx, c, &scripts.GetScriptsPublishedDivisionviewsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetScriptsPublishedDivisionviews failed: %v", err)
		}
	})
	t.Run("GetScriptsPublishedScriptId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scripts/published/test-id"
		wantQuery = map[string]string{"scriptDataVersion": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scripts.GetScriptsPublishedScriptId(ctx, c, "test-id", &scripts.GetScriptsPublishedScriptIdOptions{ScriptDataVersion: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetScriptsPublishedScriptId failed: %v", err)
		}
	})
	t.Run("GetScriptsPublishedScriptIdPage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scripts/published/test-id/pages/test-id"
		wantQuery = map[string]string{"scriptDataVersion": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scripts.GetScriptsPublishedScriptIdPage(ctx, c, "test-id", "test-id", &scripts.GetScriptsPublishedScriptIdPageOptions{ScriptDataVersion: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetScriptsPublishedScriptIdPage failed: %v", err)
		}
	})
	t.Run("GetScriptsPublishedScriptIdPages", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scripts/published/test-id/pages"
		wantQuery = map[string]string{"scriptDataVersion": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := scripts.GetScriptsPublishedScriptIdPages(ctx, c, "test-id", &scripts.GetScriptsPublishedScriptIdPagesOptions{ScriptDataVersion: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetScriptsPublishedScriptIdPages failed: %v", err)
		}
	})
	t.Run("GetScriptsPublishedScriptIdVariables", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scripts/published/test-id/variables"
		wantQuery = map[string]string{"input": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scripts.GetScriptsPublishedScriptIdVariables(ctx, c, "test-id", &scripts.GetScriptsPublishedScriptIdVariablesOptions{Input: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetScriptsPublishedScriptIdVariables failed: %v", err)
		}
	})
	t.Run("GetScriptsUploadStatus", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/scripts/uploads/test-id/status"
		wantQuery = map[string]string{"longPoll": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scripts.GetScriptsUploadStatus(ctx, c, "test-id", &scripts.GetScriptsUploadStatusOptions{LongPoll: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetScriptsUploadStatus failed: %v", err)
		}
	})
	t.Run("PostScriptExport", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/scripts/test-id/export"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scripts.PostScriptExport(ctx, c, "test-id", &scripts.ExportScriptRequest{})
		if err != nil {
			t.Fatalf("PostScriptExport failed: %v", err)
		}
	})
	t.Run("PostScriptsPublished", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/scripts/published"
		wantQuery = map[string]string{"scriptDataVersion": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := scripts.PostScriptsPublished(ctx, c, &scripts.PublishScriptRequestData{}, &scripts.PostScriptsPublishedOptions{ScriptDataVersion: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostScriptsPublished failed: %v", err)
		}
	})
}
