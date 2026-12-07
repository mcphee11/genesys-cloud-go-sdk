package events_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/events"
)

func TestEventsEndpoints(t *testing.T) {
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

	t.Run("PostEventsConversations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/events/conversations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := events.PostEventsConversations(ctx, c, &events.BatchConversationEventRequest{})
		if err != nil {
			t.Fatalf("PostEventsConversations failed: %v", err)
		}
	})
	t.Run("PostEventsRoutingCustomkpiattributions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/events/routing/customkpiattributions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := events.PostEventsRoutingCustomkpiattributions(ctx, c, &events.BatchPredictiveRoutingCustomKpiAttributionEventRequest{})
		if err != nil {
			t.Fatalf("PostEventsRoutingCustomkpiattributions failed: %v", err)
		}
	})
	t.Run("PostEventsUsersPresence", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/events/users/presence"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := events.PostEventsUsersPresence(ctx, c, &events.BatchUserPresenceEventRequest{})
		if err != nil {
			t.Fatalf("PostEventsUsersPresence failed: %v", err)
		}
	})
	t.Run("PostEventsUsersRoutingstatus", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/events/users/routingstatus"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := events.PostEventsUsersRoutingstatus(ctx, c, &events.BatchUserRoutingStatusEventRequest{})
		if err != nil {
			t.Fatalf("PostEventsUsersRoutingstatus failed: %v", err)
		}
	})
}
