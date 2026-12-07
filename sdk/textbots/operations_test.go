package textbots_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/textbots"
)

func TestTextbotsEndpoints(t *testing.T) {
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

	t.Run("GetTextbotsBotsSearch", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/textbots/bots/search"
		wantQuery = map[string]string{"botType": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := textbots.GetTextbotsBotsSearch(ctx, c, &textbots.GetTextbotsBotsSearchOptions{BotType: []string{"val"}})
		if err != nil {
			t.Fatalf("GetTextbotsBotsSearch failed: %v", err)
		}
	})
	t.Run("PostTextbotsBotflowsSessionTurns", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/textbots/botflows/sessions/test-id/turns"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := textbots.PostTextbotsBotflowsSessionTurns(ctx, c, "test-id", &textbots.TextBotFlowTurnRequest{})
		if err != nil {
			t.Fatalf("PostTextbotsBotflowsSessionTurns failed: %v", err)
		}
	})
	t.Run("PostTextbotsBotflowsSessions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/textbots/botflows/sessions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := textbots.PostTextbotsBotflowsSessions(ctx, c, &textbots.TextBotFlowLaunchRequest{})
		if err != nil {
			t.Fatalf("PostTextbotsBotflowsSessions failed: %v", err)
		}
	})
	t.Run("PostTextbotsBotsExecute", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/textbots/bots/execute"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := textbots.PostTextbotsBotsExecute(ctx, c, &textbots.PostTextRequest{})
		if err != nil {
			t.Fatalf("PostTextbotsBotsExecute failed: %v", err)
		}
	})
}
