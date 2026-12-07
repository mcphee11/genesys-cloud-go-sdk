package tokens_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/tokens"
)

func TestTokensEndpoints(t *testing.T) {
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

	t.Run("DeleteToken", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/tokens/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := tokens.DeleteToken(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteToken failed: %v", err)
		}
	})
	t.Run("DeleteTokensMe", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/tokens/me"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := tokens.DeleteTokensMe(ctx, c)
		if err != nil {
			t.Fatalf("DeleteTokensMe failed: %v", err)
		}
	})
	t.Run("GetTokensMe", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/tokens/me"
		wantQuery = map[string]string{"preserveIdleTTL": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := tokens.GetTokensMe(ctx, c, &tokens.GetTokensMeOptions{PreserveIdleTTL: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetTokensMe failed: %v", err)
		}
	})
	t.Run("GetTokensTimeout", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/tokens/timeout"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := tokens.GetTokensTimeout(ctx, c)
		if err != nil {
			t.Fatalf("GetTokensTimeout failed: %v", err)
		}
	})
	t.Run("PutTokensTimeout", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/tokens/timeout"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := tokens.PutTokensTimeout(ctx, c, &tokens.IdleTokenTimeout{})
		if err != nil {
			t.Fatalf("PutTokensTimeout failed: %v", err)
		}
	})
}
