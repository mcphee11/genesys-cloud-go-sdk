package fax_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/fax"
)

func TestFaxEndpoints(t *testing.T) {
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

	t.Run("DeleteFaxDocument", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/fax/documents/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := fax.DeleteFaxDocument(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteFaxDocument failed: %v", err)
		}
	})
	t.Run("GetFaxDocument", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/fax/documents/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := fax.GetFaxDocument(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetFaxDocument failed: %v", err)
		}
	})
	t.Run("GetFaxDocumentContent", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/fax/documents/test-id/content"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := fax.GetFaxDocumentContent(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetFaxDocumentContent failed: %v", err)
		}
	})
	t.Run("GetFaxDocuments", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/fax/documents"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := fax.GetFaxDocuments(ctx, c, &fax.GetFaxDocumentsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetFaxDocuments failed: %v", err)
		}
	})
	t.Run("GetFaxFaxIdStatus", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/fax/test-id/status"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := fax.GetFaxFaxIdStatus(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetFaxFaxIdStatus failed: %v", err)
		}
	})
	t.Run("GetFaxSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/fax/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := fax.GetFaxSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetFaxSettings failed: %v", err)
		}
	})
	t.Run("GetFaxSummary", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/fax/summary"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := fax.GetFaxSummary(ctx, c)
		if err != nil {
			t.Fatalf("GetFaxSummary failed: %v", err)
		}
	})
	t.Run("PutFaxDocument", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/fax/documents/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := fax.PutFaxDocument(ctx, c, "test-id", &fax.FaxDocument{})
		if err != nil {
			t.Fatalf("PutFaxDocument failed: %v", err)
		}
	})
	t.Run("PutFaxSettings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/fax/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := fax.PutFaxSettings(ctx, c, &fax.FaxConfig{})
		if err != nil {
			t.Fatalf("PutFaxSettings failed: %v", err)
		}
	})
}
