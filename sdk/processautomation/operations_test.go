package processautomation_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/processautomation"
)

func TestProcessautomationEndpoints(t *testing.T) {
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

	t.Run("DeleteProcessautomationScheduledtrigger", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/processautomation/scheduledtriggers/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := processautomation.DeleteProcessautomationScheduledtrigger(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteProcessautomationScheduledtrigger failed: %v", err)
		}
	})
	t.Run("DeleteProcessautomationTrigger", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/processautomation/triggers/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := processautomation.DeleteProcessautomationTrigger(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteProcessautomationTrigger failed: %v", err)
		}
	})
	t.Run("GetProcessautomationScheduledtrigger", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/processautomation/scheduledtriggers/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := processautomation.GetProcessautomationScheduledtrigger(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetProcessautomationScheduledtrigger failed: %v", err)
		}
	})
	t.Run("GetProcessautomationScheduledtriggers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/processautomation/scheduledtriggers"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := processautomation.GetProcessautomationScheduledtriggers(ctx, c, &processautomation.GetProcessautomationScheduledtriggersOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetProcessautomationScheduledtriggers failed: %v", err)
		}
	})
	t.Run("GetProcessautomationTrigger", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/processautomation/triggers/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := processautomation.GetProcessautomationTrigger(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetProcessautomationTrigger failed: %v", err)
		}
	})
	t.Run("GetProcessautomationTriggers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/processautomation/triggers"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := processautomation.GetProcessautomationTriggers(ctx, c, &processautomation.GetProcessautomationTriggersOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetProcessautomationTriggers failed: %v", err)
		}
	})
	t.Run("GetProcessautomationTriggersTopics", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/processautomation/triggers/topics"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := processautomation.GetProcessautomationTriggersTopics(ctx, c, &processautomation.GetProcessautomationTriggersTopicsOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetProcessautomationTriggersTopics failed: %v", err)
		}
	})
	t.Run("PostProcessautomationScheduledtriggers", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/processautomation/scheduledtriggers"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := processautomation.PostProcessautomationScheduledtriggers(ctx, c, &processautomation.CreateScheduledTriggerRequest{})
		if err != nil {
			t.Fatalf("PostProcessautomationScheduledtriggers failed: %v", err)
		}
	})
	t.Run("PostProcessautomationTriggerTest", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/processautomation/triggers/test-id/test"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := processautomation.PostProcessautomationTriggerTest(ctx, c, "test-id", "test")
		if err != nil {
			t.Fatalf("PostProcessautomationTriggerTest failed: %v", err)
		}
	})
	t.Run("PostProcessautomationTriggers", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/processautomation/triggers"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := processautomation.PostProcessautomationTriggers(ctx, c, &processautomation.CreateTriggerRequest{})
		if err != nil {
			t.Fatalf("PostProcessautomationTriggers failed: %v", err)
		}
	})
	t.Run("PostProcessautomationTriggersTopicTest", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/processautomation/triggers/topics/test-id/test"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := processautomation.PostProcessautomationTriggersTopicTest(ctx, c, "test-id", "test")
		if err != nil {
			t.Fatalf("PostProcessautomationTriggersTopicTest failed: %v", err)
		}
	})
	t.Run("PutProcessautomationScheduledtrigger", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/processautomation/scheduledtriggers/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := processautomation.PutProcessautomationScheduledtrigger(ctx, c, "test-id", &processautomation.UpdateScheduledTriggerRequest{})
		if err != nil {
			t.Fatalf("PutProcessautomationScheduledtrigger failed: %v", err)
		}
	})
	t.Run("PutProcessautomationTrigger", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/processautomation/triggers/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := processautomation.PutProcessautomationTrigger(ctx, c, "test-id", &processautomation.UpdateTriggerRequest{})
		if err != nil {
			t.Fatalf("PutProcessautomationTrigger failed: %v", err)
		}
	})
}
