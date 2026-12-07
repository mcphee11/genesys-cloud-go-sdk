package messaging_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/messaging"
)

func TestMessagingEndpoints(t *testing.T) {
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

	t.Run("DeleteMessagingSetting", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/messaging/settings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := messaging.DeleteMessagingSetting(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteMessagingSetting failed: %v", err)
		}
	})
	t.Run("DeleteMessagingSettingsDefault", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/messaging/settings/default"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := messaging.DeleteMessagingSettingsDefault(ctx, c)
		if err != nil {
			t.Fatalf("DeleteMessagingSettingsDefault failed: %v", err)
		}
	})
	t.Run("DeleteMessagingSupportedcontentSupportedContentId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/messaging/supportedcontent/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := messaging.DeleteMessagingSupportedcontentSupportedContentId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteMessagingSupportedcontentSupportedContentId failed: %v", err)
		}
	})
	t.Run("GetMessagingSetting", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/messaging/settings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := messaging.GetMessagingSetting(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetMessagingSetting failed: %v", err)
		}
	})
	t.Run("GetMessagingSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/messaging/settings"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := messaging.GetMessagingSettings(ctx, c, &messaging.GetMessagingSettingsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetMessagingSettings failed: %v", err)
		}
	})
	t.Run("GetMessagingSettingsDefault", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/messaging/settings/default"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := messaging.GetMessagingSettingsDefault(ctx, c)
		if err != nil {
			t.Fatalf("GetMessagingSettingsDefault failed: %v", err)
		}
	})
	t.Run("GetMessagingSupportedcontent", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/messaging/supportedcontent"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := messaging.GetMessagingSupportedcontent(ctx, c, &messaging.GetMessagingSupportedcontentOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetMessagingSupportedcontent failed: %v", err)
		}
	})
	t.Run("GetMessagingSupportedcontentSupportedContentId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/messaging/supportedcontent/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := messaging.GetMessagingSupportedcontentSupportedContentId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetMessagingSupportedcontentSupportedContentId failed: %v", err)
		}
	})
	t.Run("PatchMessagingSetting", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/messaging/settings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := messaging.PatchMessagingSetting(ctx, c, "test-id", &messaging.MessagingSettingRequest{})
		if err != nil {
			t.Fatalf("PatchMessagingSetting failed: %v", err)
		}
	})
	t.Run("PatchMessagingSupportedcontentSupportedContentId", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/messaging/supportedcontent/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := messaging.PatchMessagingSupportedcontentSupportedContentId(ctx, c, "test-id", &messaging.SupportedContent{})
		if err != nil {
			t.Fatalf("PatchMessagingSupportedcontentSupportedContentId failed: %v", err)
		}
	})
	t.Run("PostMessagingSettings", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/messaging/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := messaging.PostMessagingSettings(ctx, c, &messaging.MessagingSettingRequest{})
		if err != nil {
			t.Fatalf("PostMessagingSettings failed: %v", err)
		}
	})
	t.Run("PostMessagingSupportedcontent", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/messaging/supportedcontent"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := messaging.PostMessagingSupportedcontent(ctx, c, &messaging.SupportedContent{})
		if err != nil {
			t.Fatalf("PostMessagingSupportedcontent failed: %v", err)
		}
	})
	t.Run("PutMessagingSettingsDefault", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/messaging/settings/default"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := messaging.PutMessagingSettingsDefault(ctx, c, &messaging.MessagingSettingDefaultRequest{})
		if err != nil {
			t.Fatalf("PutMessagingSettingsDefault failed: %v", err)
		}
	})
}
