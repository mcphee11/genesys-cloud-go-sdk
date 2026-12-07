package notifications_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/notifications"
)

func TestNotificationsEndpoints(t *testing.T) {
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

	t.Run("DeleteNotificationsChannelSubscriptions", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/notifications/channels/test-id/subscriptions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := notifications.DeleteNotificationsChannelSubscriptions(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteNotificationsChannelSubscriptions failed: %v", err)
		}
	})
	t.Run("GetNotificationsAvailabletopics", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/notifications/availabletopics"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := notifications.GetNotificationsAvailabletopics(ctx, c, &notifications.GetNotificationsAvailabletopicsOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetNotificationsAvailabletopics failed: %v", err)
		}
	})
	t.Run("GetNotificationsChannelSubscriptions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/notifications/channels/test-id/subscriptions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := notifications.GetNotificationsChannelSubscriptions(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetNotificationsChannelSubscriptions failed: %v", err)
		}
	})
	t.Run("GetNotificationsChannels", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/notifications/channels"
		wantQuery = map[string]string{"includechannels": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := notifications.GetNotificationsChannels(ctx, c, &notifications.GetNotificationsChannelsOptions{Includechannels: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetNotificationsChannels failed: %v", err)
		}
	})
	t.Run("PostNotificationsChannelSubscriptions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/notifications/channels/test-id/subscriptions"
		wantQuery = map[string]string{"ignoreErrors": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := notifications.PostNotificationsChannelSubscriptions(ctx, c, "test-id", []*notifications.ChannelTopic{{}}, &notifications.PostNotificationsChannelSubscriptionsOptions{IgnoreErrors: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostNotificationsChannelSubscriptions failed: %v", err)
		}
	})
	t.Run("PostNotificationsChannels", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/notifications/channels"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := notifications.PostNotificationsChannels(ctx, c)
		if err != nil {
			t.Fatalf("PostNotificationsChannels failed: %v", err)
		}
	})
	t.Run("PutNotificationsChannelSubscriptions", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/notifications/channels/test-id/subscriptions"
		wantQuery = map[string]string{"ignoreErrors": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := notifications.PutNotificationsChannelSubscriptions(ctx, c, "test-id", []*notifications.ChannelTopic{{}}, &notifications.PutNotificationsChannelSubscriptionsOptions{IgnoreErrors: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PutNotificationsChannelSubscriptions failed: %v", err)
		}
	})
}
