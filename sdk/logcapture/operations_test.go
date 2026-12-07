package logcapture_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/logcapture"
)

func TestLogcaptureEndpoints(t *testing.T) {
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

	t.Run("DeleteDiagnosticsLogcaptureBrowserUser", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/diagnostics/logcapture/browser/users/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := logcapture.DeleteDiagnosticsLogcaptureBrowserUser(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteDiagnosticsLogcaptureBrowserUser failed: %v", err)
		}
	})
	t.Run("GetDiagnosticsLogcaptureBrowserEntriesDownloadJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/diagnostics/logcapture/browser/entries/download/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := logcapture.GetDiagnosticsLogcaptureBrowserEntriesDownloadJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetDiagnosticsLogcaptureBrowserEntriesDownloadJob failed: %v", err)
		}
	})
	t.Run("GetDiagnosticsLogcaptureBrowserUser", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/diagnostics/logcapture/browser/users/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := logcapture.GetDiagnosticsLogcaptureBrowserUser(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetDiagnosticsLogcaptureBrowserUser failed: %v", err)
		}
	})
	t.Run("GetDiagnosticsLogcaptureBrowserUsers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/diagnostics/logcapture/browser/users"
		wantQuery = map[string]string{"includeExpired": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := logcapture.GetDiagnosticsLogcaptureBrowserUsers(ctx, c, &logcapture.GetDiagnosticsLogcaptureBrowserUsersOptions{IncludeExpired: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetDiagnosticsLogcaptureBrowserUsers failed: %v", err)
		}
	})
	t.Run("PostDiagnosticsLogcaptureBrowserEntriesDownloadJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/diagnostics/logcapture/browser/entries/download/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := logcapture.PostDiagnosticsLogcaptureBrowserEntriesDownloadJobs(ctx, c, &logcapture.LogCaptureQueryRequest{})
		if err != nil {
			t.Fatalf("PostDiagnosticsLogcaptureBrowserEntriesDownloadJobs failed: %v", err)
		}
	})
	t.Run("PostDiagnosticsLogcaptureBrowserEntriesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/diagnostics/logcapture/browser/entries/query"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := logcapture.PostDiagnosticsLogcaptureBrowserEntriesQuery(ctx, c, &logcapture.LogCaptureQueryRequest{}, &logcapture.PostDiagnosticsLogcaptureBrowserEntriesQueryOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostDiagnosticsLogcaptureBrowserEntriesQuery failed: %v", err)
		}
	})
	t.Run("PostDiagnosticsLogcaptureBrowserUser", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/diagnostics/logcapture/browser/users/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := logcapture.PostDiagnosticsLogcaptureBrowserUser(ctx, c, "test-id", &logcapture.LogCaptureUserConfiguration{})
		if err != nil {
			t.Fatalf("PostDiagnosticsLogcaptureBrowserUser failed: %v", err)
		}
	})
}
