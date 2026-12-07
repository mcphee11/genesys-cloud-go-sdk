package usage_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/usage"
)

func TestUsageEndpoints(t *testing.T) {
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

	t.Run("GetUsageAggregatesQueryJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/usage/aggregates/query/jobs/test-id"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := usage.GetUsageAggregatesQueryJob(ctx, c, "test-id", &usage.GetUsageAggregatesQueryJobOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetUsageAggregatesQueryJob failed: %v", err)
		}
	})
	t.Run("GetUsageClientClientIdAggregatesQueryJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/usage/client/test-id/aggregates/query/jobs/test-id"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := usage.GetUsageClientClientIdAggregatesQueryJob(ctx, c, "test-id", "test-id", &usage.GetUsageClientClientIdAggregatesQueryJobOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetUsageClientClientIdAggregatesQueryJob failed: %v", err)
		}
	})
	t.Run("GetUsageQueryExecutionIdResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/usage/query/test-id/results"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := usage.GetUsageQueryExecutionIdResults(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetUsageQueryExecutionIdResults failed: %v", err)
		}
	})
	t.Run("GetUsageSimplesearchExecutionIdResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/usage/simplesearch/test-id/results"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := usage.GetUsageSimplesearchExecutionIdResults(ctx, c, "test-id", &usage.GetUsageSimplesearchExecutionIdResultsOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetUsageSimplesearchExecutionIdResults failed: %v", err)
		}
	})
	t.Run("PostUsageAggregatesQueryJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/usage/aggregates/query/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := usage.PostUsageAggregatesQueryJobs(ctx, c, &usage.OrganizationPublicApiUsageQueryRequest{})
		if err != nil {
			t.Fatalf("PostUsageAggregatesQueryJobs failed: %v", err)
		}
	})
	t.Run("PostUsageClientClientIdAggregatesQueryJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/usage/client/test-id/aggregates/query/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := usage.PostUsageClientClientIdAggregatesQueryJobs(ctx, c, "test-id", &usage.ClientPublicApiUsageQueryRequest{})
		if err != nil {
			t.Fatalf("PostUsageClientClientIdAggregatesQueryJobs failed: %v", err)
		}
	})
	t.Run("PostUsageQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/usage/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := usage.PostUsageQuery(ctx, c, &usage.ApiUsageOrganizationQuery{})
		if err != nil {
			t.Fatalf("PostUsageQuery failed: %v", err)
		}
	})
	t.Run("PostUsageSimplesearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/usage/simplesearch"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := usage.PostUsageSimplesearch(ctx, c, &usage.ApiUsageSimpleSearch{})
		if err != nil {
			t.Fatalf("PostUsageSimplesearch failed: %v", err)
		}
	})
}
