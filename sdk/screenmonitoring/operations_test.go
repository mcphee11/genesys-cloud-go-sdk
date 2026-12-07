package screenmonitoring_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/screenmonitoring"
)

func TestScreenmonitoringEndpoints(t *testing.T) {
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

	t.Run("DeleteConversationParticipantScreenmonitorsSession", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/conversations/test-id/participants/test-id/screenmonitors/sessions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := screenmonitoring.DeleteConversationParticipantScreenmonitorsSession(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteConversationParticipantScreenmonitorsSession failed: %v", err)
		}
	})
	t.Run("DeleteUserScreenmonitorsSession", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/users/test-id/screenmonitors/sessions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := screenmonitoring.DeleteUserScreenmonitorsSession(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteUserScreenmonitorsSession failed: %v", err)
		}
	})
	t.Run("GetConversationParticipantScreenmonitorsSession", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/participants/test-id/screenmonitors/sessions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := screenmonitoring.GetConversationParticipantScreenmonitorsSession(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationParticipantScreenmonitorsSession failed: %v", err)
		}
	})
	t.Run("GetScreenmonitorsSessionsDetails", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/screenmonitors/sessions/details"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := screenmonitoring.GetScreenmonitorsSessionsDetails(ctx, c)
		if err != nil {
			t.Fatalf("GetScreenmonitorsSessionsDetails failed: %v", err)
		}
	})
	t.Run("GetScreenmonitorsSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/screenmonitors/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := screenmonitoring.GetScreenmonitorsSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetScreenmonitorsSettings failed: %v", err)
		}
	})
	t.Run("GetScreenmonitorsUserSessions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/screenmonitors/users/test-id/sessions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := screenmonitoring.GetScreenmonitorsUserSessions(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetScreenmonitorsUserSessions failed: %v", err)
		}
	})
	t.Run("GetUserScreenmonitorsSession", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/screenmonitors/sessions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := screenmonitoring.GetUserScreenmonitorsSession(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetUserScreenmonitorsSession failed: %v", err)
		}
	})
	t.Run("PostConversationParticipantScreenmonitorsSessions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/participants/test-id/screenmonitors/sessions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := screenmonitoring.PostConversationParticipantScreenmonitorsSessions(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("PostConversationParticipantScreenmonitorsSessions failed: %v", err)
		}
	})
	t.Run("PostScreenmonitorsSessionsUsersDetails", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/screenmonitors/sessions/users/details"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := screenmonitoring.PostScreenmonitorsSessionsUsersDetails(ctx, c, []string{"test"})
		if err != nil {
			t.Fatalf("PostScreenmonitorsSessionsUsersDetails failed: %v", err)
		}
	})
	t.Run("PostUserScreenmonitorsSessions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/users/test-id/screenmonitors/sessions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := screenmonitoring.PostUserScreenmonitorsSessions(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostUserScreenmonitorsSessions failed: %v", err)
		}
	})
	t.Run("PutScreenmonitorsSettings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/screenmonitors/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := screenmonitoring.PutScreenmonitorsSettings(ctx, c, &screenmonitoring.ScreenMonitorSettings{})
		if err != nil {
			t.Fatalf("PutScreenmonitorsSettings failed: %v", err)
		}
	})
}
