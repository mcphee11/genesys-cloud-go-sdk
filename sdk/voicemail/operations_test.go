package voicemail_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/voicemail"
)

func TestVoicemailEndpoints(t *testing.T) {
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

	t.Run("DeleteVoicemailMessage", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/voicemail/messages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := voicemail.DeleteVoicemailMessage(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteVoicemailMessage failed: %v", err)
		}
	})
	t.Run("DeleteVoicemailMessages", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/voicemail/messages"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := voicemail.DeleteVoicemailMessages(ctx, c)
		if err != nil {
			t.Fatalf("DeleteVoicemailMessages failed: %v", err)
		}
	})
	t.Run("GetVoicemailGroupMailbox", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/voicemail/groups/test-id/mailbox"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.GetVoicemailGroupMailbox(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetVoicemailGroupMailbox failed: %v", err)
		}
	})
	t.Run("GetVoicemailGroupMessages", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/voicemail/groups/test-id/messages"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.GetVoicemailGroupMessages(ctx, c, "test-id", &voicemail.GetVoicemailGroupMessagesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetVoicemailGroupMessages failed: %v", err)
		}
	})
	t.Run("GetVoicemailGroupPolicy", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/voicemail/groups/test-id/policy"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.GetVoicemailGroupPolicy(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetVoicemailGroupPolicy failed: %v", err)
		}
	})
	t.Run("GetVoicemailMailbox", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/voicemail/mailbox"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.GetVoicemailMailbox(ctx, c)
		if err != nil {
			t.Fatalf("GetVoicemailMailbox failed: %v", err)
		}
	})
	t.Run("GetVoicemailMeMailbox", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/voicemail/me/mailbox"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.GetVoicemailMeMailbox(ctx, c)
		if err != nil {
			t.Fatalf("GetVoicemailMeMailbox failed: %v", err)
		}
	})
	t.Run("GetVoicemailMeMessages", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/voicemail/me/messages"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.GetVoicemailMeMessages(ctx, c, &voicemail.GetVoicemailMeMessagesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetVoicemailMeMessages failed: %v", err)
		}
	})
	t.Run("GetVoicemailMePolicy", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/voicemail/me/policy"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.GetVoicemailMePolicy(ctx, c)
		if err != nil {
			t.Fatalf("GetVoicemailMePolicy failed: %v", err)
		}
	})
	t.Run("GetVoicemailMessage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/voicemail/messages/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.GetVoicemailMessage(ctx, c, "test-id", &voicemail.GetVoicemailMessageOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetVoicemailMessage failed: %v", err)
		}
	})
	t.Run("GetVoicemailMessageMedia", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/voicemail/messages/test-id/media"
		wantQuery = map[string]string{"formatId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.GetVoicemailMessageMedia(ctx, c, "test-id", &voicemail.GetVoicemailMessageMediaOptions{FormatId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetVoicemailMessageMedia failed: %v", err)
		}
	})
	t.Run("GetVoicemailMessages", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/voicemail/messages"
		wantQuery = map[string]string{"ids": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.GetVoicemailMessages(ctx, c, &voicemail.GetVoicemailMessagesOptions{Ids: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetVoicemailMessages failed: %v", err)
		}
	})
	t.Run("GetVoicemailPolicy", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/voicemail/policy"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.GetVoicemailPolicy(ctx, c)
		if err != nil {
			t.Fatalf("GetVoicemailPolicy failed: %v", err)
		}
	})
	t.Run("GetVoicemailQueueMessages", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/voicemail/queues/test-id/messages"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.GetVoicemailQueueMessages(ctx, c, "test-id", &voicemail.GetVoicemailQueueMessagesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetVoicemailQueueMessages failed: %v", err)
		}
	})
	t.Run("GetVoicemailSearch", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/voicemail/search"
		wantQuery = map[string]string{"expand": "val", "q64": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.GetVoicemailSearch(ctx, c, "test", &voicemail.GetVoicemailSearchOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetVoicemailSearch failed: %v", err)
		}
	})
	t.Run("GetVoicemailUserMailbox", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/voicemail/users/test-id/mailbox"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.GetVoicemailUserMailbox(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetVoicemailUserMailbox failed: %v", err)
		}
	})
	t.Run("GetVoicemailUserMessages", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/voicemail/users/test-id/messages"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.GetVoicemailUserMessages(ctx, c, "test-id", &voicemail.GetVoicemailUserMessagesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetVoicemailUserMessages failed: %v", err)
		}
	})
	t.Run("GetVoicemailUserpolicy", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/voicemail/userpolicies/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.GetVoicemailUserpolicy(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetVoicemailUserpolicy failed: %v", err)
		}
	})
	t.Run("PatchVoicemailGroupPolicy", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/voicemail/groups/test-id/policy"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.PatchVoicemailGroupPolicy(ctx, c, "test-id", &voicemail.VoicemailGroupPolicy{})
		if err != nil {
			t.Fatalf("PatchVoicemailGroupPolicy failed: %v", err)
		}
	})
	t.Run("PatchVoicemailMePolicy", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/voicemail/me/policy"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.PatchVoicemailMePolicy(ctx, c, &voicemail.VoicemailUserPolicy{})
		if err != nil {
			t.Fatalf("PatchVoicemailMePolicy failed: %v", err)
		}
	})
	t.Run("PatchVoicemailMessage", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/voicemail/messages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.PatchVoicemailMessage(ctx, c, "test-id", &voicemail.VoicemailMessage{})
		if err != nil {
			t.Fatalf("PatchVoicemailMessage failed: %v", err)
		}
	})
	t.Run("PatchVoicemailUserpolicy", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/voicemail/userpolicies/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.PatchVoicemailUserpolicy(ctx, c, "test-id", &voicemail.VoicemailUserPolicy{})
		if err != nil {
			t.Fatalf("PatchVoicemailUserpolicy failed: %v", err)
		}
	})
	t.Run("PostVoicemailMessages", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/voicemail/messages"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.PostVoicemailMessages(ctx, c, &voicemail.CopyVoicemailMessage{})
		if err != nil {
			t.Fatalf("PostVoicemailMessages failed: %v", err)
		}
	})
	t.Run("PostVoicemailSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/voicemail/search"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.PostVoicemailSearch(ctx, c, &voicemail.VoicemailSearchRequest{})
		if err != nil {
			t.Fatalf("PostVoicemailSearch failed: %v", err)
		}
	})
	t.Run("PutVoicemailMessage", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/voicemail/messages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.PutVoicemailMessage(ctx, c, "test-id", &voicemail.VoicemailMessage{})
		if err != nil {
			t.Fatalf("PutVoicemailMessage failed: %v", err)
		}
	})
	t.Run("PutVoicemailPolicy", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/voicemail/policy"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.PutVoicemailPolicy(ctx, c, &voicemail.VoicemailOrganizationPolicy{})
		if err != nil {
			t.Fatalf("PutVoicemailPolicy failed: %v", err)
		}
	})
	t.Run("PutVoicemailUserpolicy", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/voicemail/userpolicies/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := voicemail.PutVoicemailUserpolicy(ctx, c, "test-id", &voicemail.VoicemailUserPolicy{})
		if err != nil {
			t.Fatalf("PutVoicemailUserpolicy failed: %v", err)
		}
	})
}
