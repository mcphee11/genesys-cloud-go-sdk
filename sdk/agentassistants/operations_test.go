package agentassistants_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/agentassistants"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

func TestAgentassistantsEndpoints(t *testing.T) {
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

	t.Run("DeleteAssistant", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/assistants/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := agentassistants.DeleteAssistant(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAssistant failed: %v", err)
		}
	})
	t.Run("DeleteAssistantQueue", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/assistants/test-id/queues/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := agentassistants.DeleteAssistantQueue(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteAssistantQueue failed: %v", err)
		}
	})
	t.Run("DeleteAssistantQueues", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/assistants/test-id/queues"
		wantQuery = map[string]string{"queueIds": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := agentassistants.DeleteAssistantQueues(ctx, c, "test-id", &agentassistants.DeleteAssistantQueuesOptions{QueueIds: client.Ptr("test")})
		if err != nil {
			t.Fatalf("DeleteAssistantQueues failed: %v", err)
		}
	})
	t.Run("DeleteAssistantsAgentchecklist", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/assistants/agentchecklists/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := agentassistants.DeleteAssistantsAgentchecklist(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAssistantsAgentchecklist failed: %v", err)
		}
	})
	t.Run("GetAssistant", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/assistants/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentassistants.GetAssistant(ctx, c, "test-id", &agentassistants.GetAssistantOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAssistant failed: %v", err)
		}
	})
	t.Run("GetAssistantQueue", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/assistants/test-id/queues/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentassistants.GetAssistantQueue(ctx, c, "test-id", "test-id", &agentassistants.GetAssistantQueueOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAssistantQueue failed: %v", err)
		}
	})
	t.Run("GetAssistantQueueUsersJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/assistants/test-id/queues/test-id/users/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentassistants.GetAssistantQueueUsersJob(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetAssistantQueueUsersJob failed: %v", err)
		}
	})
	t.Run("GetAssistantQueues", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/assistants/test-id/queues"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentassistants.GetAssistantQueues(ctx, c, "test-id", &agentassistants.GetAssistantQueuesOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAssistantQueues failed: %v", err)
		}
	})
	t.Run("GetAssistants", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/assistants"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentassistants.GetAssistants(ctx, c, &agentassistants.GetAssistantsOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAssistants failed: %v", err)
		}
	})
	t.Run("GetAssistantsAgentchecklist", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/assistants/agentchecklists/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentassistants.GetAssistantsAgentchecklist(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAssistantsAgentchecklist failed: %v", err)
		}
	})
	t.Run("GetAssistantsAgentchecklists", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/assistants/agentchecklists"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentassistants.GetAssistantsAgentchecklists(ctx, c, &agentassistants.GetAssistantsAgentchecklistsOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAssistantsAgentchecklists failed: %v", err)
		}
	})
	t.Run("GetAssistantsAgentchecklistsLanguages", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/assistants/agentchecklists/languages"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentassistants.GetAssistantsAgentchecklistsLanguages(ctx, c)
		if err != nil {
			t.Fatalf("GetAssistantsAgentchecklistsLanguages failed: %v", err)
		}
	})
	t.Run("GetAssistantsQueues", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/assistants/queues"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentassistants.GetAssistantsQueues(ctx, c, &agentassistants.GetAssistantsQueuesOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAssistantsQueues failed: %v", err)
		}
	})
	t.Run("PatchAssistant", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/assistants/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentassistants.PatchAssistant(ctx, c, "test-id", &agentassistants.Assistant{})
		if err != nil {
			t.Fatalf("PatchAssistant failed: %v", err)
		}
	})
	t.Run("PatchAssistantQueues", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/assistants/test-id/queues"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentassistants.PatchAssistantQueues(ctx, c, "test-id", []*agentassistants.AssistantQueue{{}})
		if err != nil {
			t.Fatalf("PatchAssistantQueues failed: %v", err)
		}
	})
	t.Run("PostAssistantQueueUsersBulkAdd", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/assistants/test-id/queues/test-id/users/bulk/add"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentassistants.PostAssistantQueueUsersBulkAdd(ctx, c, "test-id", "test-id", &agentassistants.AssistantQueueUsersBulkAddRequest{})
		if err != nil {
			t.Fatalf("PostAssistantQueueUsersBulkAdd failed: %v", err)
		}
	})
	t.Run("PostAssistantQueueUsersBulkRemove", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/assistants/test-id/queues/test-id/users/bulk/remove"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentassistants.PostAssistantQueueUsersBulkRemove(ctx, c, "test-id", "test-id", &agentassistants.AssistantQueueUsersBulkRemoveRequest{})
		if err != nil {
			t.Fatalf("PostAssistantQueueUsersBulkRemove failed: %v", err)
		}
	})
	t.Run("PostAssistantQueueUsersJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/assistants/test-id/queues/test-id/users/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentassistants.PostAssistantQueueUsersJobs(ctx, c, "test-id", "test-id", &agentassistants.AssistantQueueUsersJobsRequest{})
		if err != nil {
			t.Fatalf("PostAssistantQueueUsersJobs failed: %v", err)
		}
	})
	t.Run("PostAssistantQueueUsersQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/assistants/test-id/queues/test-id/users/query"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentassistants.PostAssistantQueueUsersQuery(ctx, c, "test-id", "test-id", &agentassistants.AssistantQueueUsersQueryRequest{}, &agentassistants.PostAssistantQueueUsersQueryOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("PostAssistantQueueUsersQuery failed: %v", err)
		}
	})
	t.Run("PostAssistants", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/assistants"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentassistants.PostAssistants(ctx, c, &agentassistants.Assistant{})
		if err != nil {
			t.Fatalf("PostAssistants failed: %v", err)
		}
	})
	t.Run("PostAssistantsAgentchecklists", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/assistants/agentchecklists"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentassistants.PostAssistantsAgentchecklists(ctx, c, &agentassistants.AgentChecklist{})
		if err != nil {
			t.Fatalf("PostAssistantsAgentchecklists failed: %v", err)
		}
	})
	t.Run("PutAssistantQueue", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/assistants/test-id/queues/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentassistants.PutAssistantQueue(ctx, c, "test-id", "test-id", &agentassistants.AssistantQueue{})
		if err != nil {
			t.Fatalf("PutAssistantQueue failed: %v", err)
		}
	})
	t.Run("PutAssistantsAgentchecklist", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/assistants/agentchecklists/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := agentassistants.PutAssistantsAgentchecklist(ctx, c, "test-id", &agentassistants.AgentChecklist{})
		if err != nil {
			t.Fatalf("PutAssistantsAgentchecklist failed: %v", err)
		}
	})
}
