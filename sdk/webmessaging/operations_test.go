package webmessaging_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/webmessaging"
)

func TestWebmessagingEndpoints(t *testing.T) {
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

	t.Run("DeleteWebmessagingDeploymentPushdevice", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/webmessaging/deployments/test-id/pushdevices/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := webmessaging.DeleteWebmessagingDeploymentPushdevice(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteWebmessagingDeploymentPushdevice failed: %v", err)
		}
	})
	t.Run("GetWebmessagingMessages", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/webmessaging/messages"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := webmessaging.GetWebmessagingMessages(ctx, c, &webmessaging.GetWebmessagingMessagesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetWebmessagingMessages failed: %v", err)
		}
	})
	t.Run("PatchWebmessagingDeploymentPushdevice", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/webmessaging/deployments/test-id/pushdevices/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := webmessaging.PatchWebmessagingDeploymentPushdevice(ctx, c, "test-id", "test-id", &webmessaging.PushDeviceUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchWebmessagingDeploymentPushdevice failed: %v", err)
		}
	})
	t.Run("PostWebmessagingDeploymentPushdevice", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/webmessaging/deployments/test-id/pushdevices/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := webmessaging.PostWebmessagingDeploymentPushdevice(ctx, c, "test-id", "test-id", &webmessaging.PushDeviceInsertRequest{})
		if err != nil {
			t.Fatalf("PostWebmessagingDeploymentPushdevice failed: %v", err)
		}
	})
}
