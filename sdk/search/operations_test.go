package search_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/search"
)

func TestSearchEndpoints(t *testing.T) {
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

	t.Run("GetDocumentationGknSearch", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/documentation/gkn/search"
		wantQuery = map[string]string{"q64": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := search.GetDocumentationGknSearch(ctx, c, "test")
		if err != nil {
			t.Fatalf("GetDocumentationGknSearch failed: %v", err)
		}
	})
	t.Run("GetDocumentationSearch", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/documentation/search"
		wantQuery = map[string]string{"q64": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := search.GetDocumentationSearch(ctx, c, "test")
		if err != nil {
			t.Fatalf("GetDocumentationSearch failed: %v", err)
		}
	})
	t.Run("GetSearch", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/search"
		wantQuery = map[string]string{"expand": "val", "q64": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := search.GetSearch(ctx, c, "test", &search.GetSearchOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetSearch failed: %v", err)
		}
	})
	t.Run("GetSearchSuggest", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/search/suggest"
		wantQuery = map[string]string{"expand": "val", "q64": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := search.GetSearchSuggest(ctx, c, "test", &search.GetSearchSuggestOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetSearchSuggest failed: %v", err)
		}
	})
	t.Run("PostDocumentationGknSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/documentation/gkn/search"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := search.PostDocumentationGknSearch(ctx, c, &search.GKNDocumentationSearchRequest{})
		if err != nil {
			t.Fatalf("PostDocumentationGknSearch failed: %v", err)
		}
	})
	t.Run("PostDocumentationSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/documentation/search"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := search.PostDocumentationSearch(ctx, c, &search.DocumentationSearchRequest{})
		if err != nil {
			t.Fatalf("PostDocumentationSearch failed: %v", err)
		}
	})
	t.Run("PostSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/search"
		wantQuery = map[string]string{"profile": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := search.PostSearch(ctx, c, &search.SearchRequest{}, &search.PostSearchOptions{Profile: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostSearch failed: %v", err)
		}
	})
	t.Run("PostSearchSuggest", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/search/suggest"
		wantQuery = map[string]string{"profile": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := search.PostSearchSuggest(ctx, c, &search.SuggestSearchRequest{}, &search.PostSearchSuggestOptions{Profile: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostSearchSuggest failed: %v", err)
		}
	})
	t.Run("PostSpeechandtextanalyticsTranscriptsSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/speechandtextanalytics/transcripts/search"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := search.PostSpeechandtextanalyticsTranscriptsSearch(ctx, c, &search.TranscriptSearchRequest{})
		if err != nil {
			t.Fatalf("PostSpeechandtextanalyticsTranscriptsSearch failed: %v", err)
		}
	})
}
