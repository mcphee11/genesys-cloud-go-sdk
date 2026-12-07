package uploads_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/uploads"
)

func TestUploadsEndpoints(t *testing.T) {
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

	t.Run("PostIntegrationsActionDraftFunctionUpload", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/integrations/actions/test-id/draft/function/upload"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := uploads.PostIntegrationsActionDraftFunctionUpload(ctx, c, "test-id", &uploads.FunctionUploadRequest{})
		if err != nil {
			t.Fatalf("PostIntegrationsActionDraftFunctionUpload failed: %v", err)
		}
	})
	t.Run("PostLanguageunderstandingMinerUploads", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/languageunderstanding/miners/test-id/uploads"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := uploads.PostLanguageunderstandingMinerUploads(ctx, c, "test-id", &uploads.Empty{})
		if err != nil {
			t.Fatalf("PostLanguageunderstandingMinerUploads failed: %v", err)
		}
	})
	t.Run("PostUploadsLearningCoverart", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/uploads/learning/coverart"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := uploads.PostUploadsLearningCoverart(ctx, c, &uploads.LearningCoverArtUploadUrlRequest{})
		if err != nil {
			t.Fatalf("PostUploadsLearningCoverart failed: %v", err)
		}
	})
	t.Run("PostUploadsPublicassetsImages", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/uploads/publicassets/images"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := uploads.PostUploadsPublicassetsImages(ctx, c, &uploads.UploadUrlRequest{})
		if err != nil {
			t.Fatalf("PostUploadsPublicassetsImages failed: %v", err)
		}
	})
	t.Run("PostUploadsRecordings", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/uploads/recordings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := uploads.PostUploadsRecordings(ctx, c, &uploads.UploadUrlRequest{})
		if err != nil {
			t.Fatalf("PostUploadsRecordings failed: %v", err)
		}
	})
	t.Run("PostUploadsWorkforcemanagementHistoricaldataCsv", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/uploads/workforcemanagement/historicaldata/csv"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := uploads.PostUploadsWorkforcemanagementHistoricaldataCsv(ctx, c, &uploads.UploadUrlRequest{})
		if err != nil {
			t.Fatalf("PostUploadsWorkforcemanagementHistoricaldataCsv failed: %v", err)
		}
	})
}
