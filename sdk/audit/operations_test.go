package audit_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/audit"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

func TestAuditEndpoints(t *testing.T) {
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

	t.Run("GetAuditsQueryRealtimeServicemapping", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/audits/query/realtime/servicemapping"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := audit.GetAuditsQueryRealtimeServicemapping(ctx, c)
		if err != nil {
			t.Fatalf("GetAuditsQueryRealtimeServicemapping failed: %v", err)
		}
	})
	t.Run("GetAuditsQueryServicemapping", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/audits/query/servicemapping"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := audit.GetAuditsQueryServicemapping(ctx, c)
		if err != nil {
			t.Fatalf("GetAuditsQueryServicemapping failed: %v", err)
		}
	})
	t.Run("GetAuditsQueryTransactionId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/audits/query/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := audit.GetAuditsQueryTransactionId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAuditsQueryTransactionId failed: %v", err)
		}
	})
	t.Run("GetAuditsQueryTransactionIdResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/audits/query/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := audit.GetAuditsQueryTransactionIdResults(ctx, c, "test-id", &audit.GetAuditsQueryTransactionIdResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAuditsQueryTransactionIdResults failed: %v", err)
		}
	})
	t.Run("PostAuditsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/audits/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := audit.PostAuditsQuery(ctx, c, &audit.AuditQueryRequest{})
		if err != nil {
			t.Fatalf("PostAuditsQuery failed: %v", err)
		}
	})
	t.Run("PostAuditsQueryRealtime", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/audits/query/realtime"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := audit.PostAuditsQueryRealtime(ctx, c, &audit.AuditRealtimeQueryRequest{}, &audit.PostAuditsQueryRealtimeOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("PostAuditsQueryRealtime failed: %v", err)
		}
	})
	t.Run("PostAuditsQueryRealtimeRelated", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/audits/query/realtime/related"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := audit.PostAuditsQueryRealtimeRelated(ctx, c, &audit.AuditRealtimeRelatedRequest{}, &audit.PostAuditsQueryRealtimeRelatedOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("PostAuditsQueryRealtimeRelated failed: %v", err)
		}
	})
}
