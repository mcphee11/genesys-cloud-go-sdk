package agentui_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/agentui"
)

func TestAgentuiEndpoints(t *testing.T) {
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

	t.Run("DeleteUsersAgentuiAgentsAutoanswerAgentIdSettings", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/users/agentui/agents/autoanswer/test-id/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := agentui.DeleteUsersAgentuiAgentsAutoanswerAgentIdSettings(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteUsersAgentuiAgentsAutoanswerAgentIdSettings failed: %v", err)
		}
	})
	t.Run("GetUsersAgentuiAgentsAutoanswerAgentIdSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/agentui/agents/autoanswer/test-id/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentui.GetUsersAgentuiAgentsAutoanswerAgentIdSettings(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetUsersAgentuiAgentsAutoanswerAgentIdSettings failed: %v", err)
		}
	})
	t.Run("PatchUsersAgentuiAgentsAutoanswerAgentIdSettings", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/users/agentui/agents/autoanswer/test-id/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentui.PatchUsersAgentuiAgentsAutoanswerAgentIdSettings(ctx, c, "test-id", &agentui.AutoAnswerSettings{})
		if err != nil {
			t.Fatalf("PatchUsersAgentuiAgentsAutoanswerAgentIdSettings failed: %v", err)
		}
	})
	t.Run("PutUsersAgentuiAgentsAutoanswerAgentIdSettings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/users/agentui/agents/autoanswer/test-id/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentui.PutUsersAgentuiAgentsAutoanswerAgentIdSettings(ctx, c, "test-id", &agentui.AutoAnswerSettings{})
		if err != nil {
			t.Fatalf("PutUsersAgentuiAgentsAutoanswerAgentIdSettings failed: %v", err)
		}
	})
}
