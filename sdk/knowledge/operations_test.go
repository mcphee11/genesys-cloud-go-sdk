package knowledge_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/knowledge"
)

func TestKnowledgeEndpoints(t *testing.T) {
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

	t.Run("DeleteKnowledgeConnection", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/knowledge/connections/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.DeleteKnowledgeConnection(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteKnowledgeConnection failed: %v", err)
		}
	})
	t.Run("DeleteKnowledgeKnowledgebase", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.DeleteKnowledgeKnowledgebase(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteKnowledgeKnowledgebase failed: %v", err)
		}
	})
	t.Run("DeleteKnowledgeKnowledgebaseCategory", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/categories/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.DeleteKnowledgeKnowledgebaseCategory(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteKnowledgeKnowledgebaseCategory failed: %v", err)
		}
	})
	t.Run("DeleteKnowledgeKnowledgebaseDocument", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.DeleteKnowledgeKnowledgebaseDocument(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteKnowledgeKnowledgebaseDocument failed: %v", err)
		}
	})
	t.Run("DeleteKnowledgeKnowledgebaseDocumentVariation", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/test-id/variations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.DeleteKnowledgeKnowledgebaseDocumentVariation(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteKnowledgeKnowledgebaseDocumentVariation failed: %v", err)
		}
	})
	t.Run("DeleteKnowledgeKnowledgebaseExportJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/export/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.DeleteKnowledgeKnowledgebaseExportJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteKnowledgeKnowledgebaseExportJob failed: %v", err)
		}
	})
	t.Run("DeleteKnowledgeKnowledgebaseImportJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/import/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.DeleteKnowledgeKnowledgebaseImportJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteKnowledgeKnowledgebaseImportJob failed: %v", err)
		}
	})
	t.Run("DeleteKnowledgeKnowledgebaseLabel", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/labels/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.DeleteKnowledgeKnowledgebaseLabel(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteKnowledgeKnowledgebaseLabel failed: %v", err)
		}
	})
	t.Run("DeleteKnowledgeKnowledgebaseSourcesSalesforceSourceId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/sources/salesforce/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.DeleteKnowledgeKnowledgebaseSourcesSalesforceSourceId(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteKnowledgeKnowledgebaseSourcesSalesforceSourceId failed: %v", err)
		}
	})
	t.Run("DeleteKnowledgeKnowledgebaseSourcesServicenowSourceId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/sources/servicenow/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.DeleteKnowledgeKnowledgebaseSourcesServicenowSourceId(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteKnowledgeKnowledgebaseSourcesServicenowSourceId failed: %v", err)
		}
	})
	t.Run("DeleteKnowledgeKnowledgebaseSynchronizeJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/synchronize/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.DeleteKnowledgeKnowledgebaseSynchronizeJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteKnowledgeKnowledgebaseSynchronizeJob failed: %v", err)
		}
	})
	t.Run("DeleteKnowledgeSetting", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/knowledge/settings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.DeleteKnowledgeSetting(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteKnowledgeSetting failed: %v", err)
		}
	})
	t.Run("DeleteKnowledgeSource", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/knowledge/sources/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.DeleteKnowledgeSource(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteKnowledgeSource failed: %v", err)
		}
	})
	t.Run("DeleteKnowledgeSourceSynchronizationDeletion", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/knowledge/sources/test-id/synchronizations/test-id/deletions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.DeleteKnowledgeSourceSynchronizationDeletion(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteKnowledgeSourceSynchronizationDeletion failed: %v", err)
		}
	})
	t.Run("DeleteKnowledgeSourceSynchronizationUpload", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/knowledge/sources/test-id/synchronizations/test-id/uploads/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.DeleteKnowledgeSourceSynchronizationUpload(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteKnowledgeSourceSynchronizationUpload failed: %v", err)
		}
	})
	t.Run("GetKnowledgeConnection", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/connections/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeConnection(ctx, c, "test-id", &knowledge.GetKnowledgeConnectionOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetKnowledgeConnection failed: %v", err)
		}
	})
	t.Run("GetKnowledgeConnectionOptionsOp", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/connections/test-id/options"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeConnectionOptionsOp(ctx, c, "test-id", &knowledge.GetKnowledgeConnectionOptionsOpOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeConnectionOptionsOp failed: %v", err)
		}
	})
	t.Run("GetKnowledgeConnections", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/connections"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeConnections(ctx, c)
		if err != nil {
			t.Fatalf("GetKnowledgeConnections failed: %v", err)
		}
	})
	t.Run("GetKnowledgeGuestSessionCategories", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/guest/sessions/test-id/categories"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeGuestSessionCategories(ctx, c, "test-id", &knowledge.GetKnowledgeGuestSessionCategoriesOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeGuestSessionCategories failed: %v", err)
		}
	})
	t.Run("GetKnowledgeGuestSessionDocument", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/guest/sessions/test-id/documents/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeGuestSessionDocument(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetKnowledgeGuestSessionDocument failed: %v", err)
		}
	})
	t.Run("GetKnowledgeGuestSessionDocuments", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/guest/sessions/test-id/documents"
		wantQuery = map[string]string{"categoryId": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeGuestSessionDocuments(ctx, c, "test-id", &knowledge.GetKnowledgeGuestSessionDocumentsOptions{CategoryId: []string{"val"}})
		if err != nil {
			t.Fatalf("GetKnowledgeGuestSessionDocuments failed: %v", err)
		}
	})
	t.Run("GetKnowledgeIntegrationOptions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/integrations/test-id/options"
		wantQuery = map[string]string{"knowledgeBaseIds": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeIntegrationOptions(ctx, c, "test-id", &knowledge.GetKnowledgeIntegrationOptionsOptions{KnowledgeBaseIds: []string{"val"}})
		if err != nil {
			t.Fatalf("GetKnowledgeIntegrationOptions failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebase", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebase(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebase failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseCategories", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/categories"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseCategories(ctx, c, "test-id", &knowledge.GetKnowledgeKnowledgebaseCategoriesOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseCategories failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseCategory", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/categories/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseCategory(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseCategory failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseDocument", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseDocument(ctx, c, "test-id", "test-id", &knowledge.GetKnowledgeKnowledgebaseDocumentOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseDocument failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseDocumentFeedback", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/test-id/feedback"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseDocumentFeedback(ctx, c, "test-id", "test-id", &knowledge.GetKnowledgeKnowledgebaseDocumentFeedbackOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseDocumentFeedback failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseDocumentFeedbackFeedbackId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/test-id/feedback/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseDocumentFeedbackFeedbackId(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseDocumentFeedbackFeedbackId failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseDocumentVariation", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/test-id/variations/test-id"
		wantQuery = map[string]string{"documentState": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseDocumentVariation(ctx, c, "test-id", "test-id", "test-id", &knowledge.GetKnowledgeKnowledgebaseDocumentVariationOptions{DocumentState: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseDocumentVariation failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseDocumentVariations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/test-id/variations"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseDocumentVariations(ctx, c, "test-id", "test-id", &knowledge.GetKnowledgeKnowledgebaseDocumentVariationsOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseDocumentVariations failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseDocumentVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/test-id/versions/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseDocumentVersion(ctx, c, "test-id", "test-id", "test-id", &knowledge.GetKnowledgeKnowledgebaseDocumentVersionOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseDocumentVersion failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseDocumentVersionVariation", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/test-id/versions/test-id/variations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseDocumentVersionVariation(ctx, c, "test-id", "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseDocumentVersionVariation failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseDocumentVersionVariations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/test-id/versions/test-id/variations"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseDocumentVersionVariations(ctx, c, "test-id", "test-id", "test-id", &knowledge.GetKnowledgeKnowledgebaseDocumentVersionVariationsOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseDocumentVersionVariations failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseDocumentVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/test-id/versions"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseDocumentVersions(ctx, c, "test-id", "test-id", &knowledge.GetKnowledgeKnowledgebaseDocumentVersionsOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseDocumentVersions failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseDocuments", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseDocuments(ctx, c, "test-id", &knowledge.GetKnowledgeKnowledgebaseDocumentsOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseDocuments failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseDocumentsFeedback", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/feedback"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseDocumentsFeedback(ctx, c, "test-id", &knowledge.GetKnowledgeKnowledgebaseDocumentsFeedbackOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseDocumentsFeedback failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseExportJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/export/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseExportJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseExportJob failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseImportJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/import/jobs/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseImportJob(ctx, c, "test-id", "test-id", &knowledge.GetKnowledgeKnowledgebaseImportJobOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseImportJob failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseLabel", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/labels/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseLabel(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseLabel failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseLabels", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/labels"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseLabels(ctx, c, "test-id", &knowledge.GetKnowledgeKnowledgebaseLabelsOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseLabels failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseOperations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/operations"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseOperations(ctx, c, "test-id", &knowledge.GetKnowledgeKnowledgebaseOperationsOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseOperations failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseOperationsUsersQuery", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/operations/users/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseOperationsUsersQuery(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseOperationsUsersQuery failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseParseJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/parse/jobs/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseParseJob(ctx, c, "test-id", "test-id", &knowledge.GetKnowledgeKnowledgebaseParseJobOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseParseJob failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseSources", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/sources"
		wantQuery = map[string]string{"type": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseSources(ctx, c, "test-id", &knowledge.GetKnowledgeKnowledgebaseSourcesOptions{Type: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseSources failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseSourcesSalesforceSourceId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/sources/salesforce/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseSourcesSalesforceSourceId(ctx, c, "test-id", "test-id", &knowledge.GetKnowledgeKnowledgebaseSourcesSalesforceSourceIdOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseSourcesSalesforceSourceId failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseSourcesServicenowSourceId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/sources/servicenow/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseSourcesServicenowSourceId(ctx, c, "test-id", "test-id", &knowledge.GetKnowledgeKnowledgebaseSourcesServicenowSourceIdOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseSourcesServicenowSourceId failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseSynchronizeJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/synchronize/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseSynchronizeJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseSynchronizeJob failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseUnansweredGroup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/unanswered/groups/test-id"
		wantQuery = map[string]string{"app": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseUnansweredGroup(ctx, c, "test-id", "test-id", &knowledge.GetKnowledgeKnowledgebaseUnansweredGroupOptions{App: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseUnansweredGroup failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseUnansweredGroupPhrasegroup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/unanswered/groups/test-id/phrasegroups/test-id"
		wantQuery = map[string]string{"app": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseUnansweredGroupPhrasegroup(ctx, c, "test-id", "test-id", "test-id", &knowledge.GetKnowledgeKnowledgebaseUnansweredGroupPhrasegroupOptions{App: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseUnansweredGroupPhrasegroup failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseUnansweredGroups", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/unanswered/groups"
		wantQuery = map[string]string{"app": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseUnansweredGroups(ctx, c, "test-id", &knowledge.GetKnowledgeKnowledgebaseUnansweredGroupsOptions{App: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseUnansweredGroups failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebaseUploadsUrlsJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/uploads/urls/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebaseUploadsUrlsJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebaseUploadsUrlsJob failed: %v", err)
		}
	})
	t.Run("GetKnowledgeKnowledgebases", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/knowledgebases"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeKnowledgebases(ctx, c, &knowledge.GetKnowledgeKnowledgebasesOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeKnowledgebases failed: %v", err)
		}
	})
	t.Run("GetKnowledgeSetting", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/settings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeSetting(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetKnowledgeSetting failed: %v", err)
		}
	})
	t.Run("GetKnowledgeSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/settings"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeSettings(ctx, c, &knowledge.GetKnowledgeSettingsOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeSettings failed: %v", err)
		}
	})
	t.Run("GetKnowledgeSource", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/sources/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeSource(ctx, c, "test-id", &knowledge.GetKnowledgeSourceOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetKnowledgeSource failed: %v", err)
		}
	})
	t.Run("GetKnowledgeSourceSynchronization", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/sources/test-id/synchronizations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeSourceSynchronization(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetKnowledgeSourceSynchronization failed: %v", err)
		}
	})
	t.Run("GetKnowledgeSourceSynchronizationDeletion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/sources/test-id/synchronizations/test-id/deletions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeSourceSynchronizationDeletion(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetKnowledgeSourceSynchronizationDeletion failed: %v", err)
		}
	})
	t.Run("GetKnowledgeSourceSynchronizationDeletions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/sources/test-id/synchronizations/test-id/deletions"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeSourceSynchronizationDeletions(ctx, c, "test-id", "test-id", &knowledge.GetKnowledgeSourceSynchronizationDeletionsOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeSourceSynchronizationDeletions failed: %v", err)
		}
	})
	t.Run("GetKnowledgeSourceSynchronizationUpload", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/sources/test-id/synchronizations/test-id/uploads/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeSourceSynchronizationUpload(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetKnowledgeSourceSynchronizationUpload failed: %v", err)
		}
	})
	t.Run("GetKnowledgeSourceSynchronizationUploads", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/sources/test-id/synchronizations/test-id/uploads"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeSourceSynchronizationUploads(ctx, c, "test-id", "test-id", &knowledge.GetKnowledgeSourceSynchronizationUploadsOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeSourceSynchronizationUploads failed: %v", err)
		}
	})
	t.Run("GetKnowledgeSourceSynchronizations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/sources/test-id/synchronizations"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeSourceSynchronizations(ctx, c, "test-id", &knowledge.GetKnowledgeSourceSynchronizationsOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeSourceSynchronizations failed: %v", err)
		}
	})
	t.Run("GetKnowledgeSources", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/sources"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeSources(ctx, c, &knowledge.GetKnowledgeSourcesOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetKnowledgeSources failed: %v", err)
		}
	})
	t.Run("GetKnowledgeSourcesSynchronizations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/sources/synchronizations"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeSourcesSynchronizations(ctx, c, &knowledge.GetKnowledgeSourcesSynchronizationsOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetKnowledgeSourcesSynchronizations failed: %v", err)
		}
	})
	t.Run("GetKnowledgeSourcesTags", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/sources/tags"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeSourcesTags(ctx, c, &knowledge.GetKnowledgeSourcesTagsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetKnowledgeSourcesTags failed: %v", err)
		}
	})
	t.Run("GetKnowledgeSourcesTagsGrouped", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/knowledge/sources/tags/grouped"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.GetKnowledgeSourcesTagsGrouped(ctx, c, &knowledge.GetKnowledgeSourcesTagsGroupedOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetKnowledgeSourcesTagsGrouped failed: %v", err)
		}
	})
	t.Run("PatchKnowledgeConnection", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/knowledge/connections/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PatchKnowledgeConnection(ctx, c, "test-id", &knowledge.ConnectionUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchKnowledgeConnection failed: %v", err)
		}
	})
	t.Run("PatchKnowledgeGuestSessionDocumentsSearchSearchId", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/knowledge/guest/sessions/test-id/documents/search/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.PatchKnowledgeGuestSessionDocumentsSearchSearchId(ctx, c, "test-id", "test-id", &knowledge.SearchUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchKnowledgeGuestSessionDocumentsSearchSearchId failed: %v", err)
		}
	})
	t.Run("PatchKnowledgeKnowledgebase", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PatchKnowledgeKnowledgebase(ctx, c, "test-id", &knowledge.KnowledgeBaseUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchKnowledgeKnowledgebase failed: %v", err)
		}
	})
	t.Run("PatchKnowledgeKnowledgebaseCategory", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/categories/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PatchKnowledgeKnowledgebaseCategory(ctx, c, "test-id", "test-id", &knowledge.CategoryUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchKnowledgeKnowledgebaseCategory failed: %v", err)
		}
	})
	t.Run("PatchKnowledgeKnowledgebaseChunksSearchSearchId", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/chunks/search/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.PatchKnowledgeKnowledgebaseChunksSearchSearchId(ctx, c, "test-id", "test-id", &knowledge.ChunkSearchRegisterRequest{})
		if err != nil {
			t.Fatalf("PatchKnowledgeKnowledgebaseChunksSearchSearchId failed: %v", err)
		}
	})
	t.Run("PatchKnowledgeKnowledgebaseDocument", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PatchKnowledgeKnowledgebaseDocument(ctx, c, "test-id", "test-id", &knowledge.KnowledgeDocumentReq{})
		if err != nil {
			t.Fatalf("PatchKnowledgeKnowledgebaseDocument failed: %v", err)
		}
	})
	t.Run("PatchKnowledgeKnowledgebaseDocumentFeedbackFeedbackId", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/test-id/feedback/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PatchKnowledgeKnowledgebaseDocumentFeedbackFeedbackId(ctx, c, "test-id", "test-id", "test-id", &knowledge.KnowledgeDocumentFeedbackUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchKnowledgeKnowledgebaseDocumentFeedbackFeedbackId failed: %v", err)
		}
	})
	t.Run("PatchKnowledgeKnowledgebaseDocumentVariation", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/test-id/variations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PatchKnowledgeKnowledgebaseDocumentVariation(ctx, c, "test-id", "test-id", "test-id", &knowledge.DocumentVariationRequest{})
		if err != nil {
			t.Fatalf("PatchKnowledgeKnowledgebaseDocumentVariation failed: %v", err)
		}
	})
	t.Run("PatchKnowledgeKnowledgebaseDocumentsSearchSearchId", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/search/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.PatchKnowledgeKnowledgebaseDocumentsSearchSearchId(ctx, c, "test-id", "test-id", &knowledge.SearchUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchKnowledgeKnowledgebaseDocumentsSearchSearchId failed: %v", err)
		}
	})
	t.Run("PatchKnowledgeKnowledgebaseImportJob", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/import/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PatchKnowledgeKnowledgebaseImportJob(ctx, c, "test-id", "test-id", &knowledge.ImportStatusRequest{})
		if err != nil {
			t.Fatalf("PatchKnowledgeKnowledgebaseImportJob failed: %v", err)
		}
	})
	t.Run("PatchKnowledgeKnowledgebaseLabel", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/labels/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PatchKnowledgeKnowledgebaseLabel(ctx, c, "test-id", "test-id", &knowledge.LabelUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchKnowledgeKnowledgebaseLabel failed: %v", err)
		}
	})
	t.Run("PatchKnowledgeKnowledgebaseParseJob", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/parse/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.PatchKnowledgeKnowledgebaseParseJob(ctx, c, "test-id", "test-id", &knowledge.KnowledgeParseJobRequestPatch{})
		if err != nil {
			t.Fatalf("PatchKnowledgeKnowledgebaseParseJob failed: %v", err)
		}
	})
	t.Run("PatchKnowledgeKnowledgebaseSynchronizeJob", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/synchronize/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PatchKnowledgeKnowledgebaseSynchronizeJob(ctx, c, "test-id", "test-id", &knowledge.SyncStatusRequest{})
		if err != nil {
			t.Fatalf("PatchKnowledgeKnowledgebaseSynchronizeJob failed: %v", err)
		}
	})
	t.Run("PatchKnowledgeKnowledgebaseUnansweredGroupPhrasegroup", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/unanswered/groups/test-id/phrasegroups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PatchKnowledgeKnowledgebaseUnansweredGroupPhrasegroup(ctx, c, "test-id", "test-id", "test-id", &knowledge.UnansweredPhraseGroupPatchRequestBody{})
		if err != nil {
			t.Fatalf("PatchKnowledgeKnowledgebaseUnansweredGroupPhrasegroup failed: %v", err)
		}
	})
	t.Run("PatchKnowledgeSetting", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/knowledge/settings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PatchKnowledgeSetting(ctx, c, "test-id", &knowledge.KnowledgeSettingsRequest{})
		if err != nil {
			t.Fatalf("PatchKnowledgeSetting failed: %v", err)
		}
	})
	t.Run("PatchKnowledgeSourceSynchronization", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/knowledge/sources/test-id/synchronizations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PatchKnowledgeSourceSynchronization(ctx, c, "test-id", "test-id", &knowledge.V3SynchronizationUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchKnowledgeSourceSynchronization failed: %v", err)
		}
	})
	t.Run("PostKnowledgeConnections", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/connections"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeConnections(ctx, c, &knowledge.ConnectionCreateRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeConnections failed: %v", err)
		}
	})
	t.Run("PostKnowledgeDocumentuploads", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/documentuploads"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeDocumentuploads(ctx, c, &knowledge.UploadUrlRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeDocumentuploads failed: %v", err)
		}
	})
	t.Run("PostKnowledgeGuestSessionDocumentCopies", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/guest/sessions/test-id/documents/test-id/copies"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.PostKnowledgeGuestSessionDocumentCopies(ctx, c, "test-id", "test-id", &knowledge.KnowledgeGuestDocumentCopy{})
		if err != nil {
			t.Fatalf("PostKnowledgeGuestSessionDocumentCopies failed: %v", err)
		}
	})
	t.Run("PostKnowledgeGuestSessionDocumentFeedback", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/guest/sessions/test-id/documents/test-id/feedback"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeGuestSessionDocumentFeedback(ctx, c, "test-id", "test-id", &knowledge.KnowledgeGuestDocumentFeedback{})
		if err != nil {
			t.Fatalf("PostKnowledgeGuestSessionDocumentFeedback failed: %v", err)
		}
	})
	t.Run("PostKnowledgeGuestSessionDocumentViews", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/guest/sessions/test-id/documents/test-id/views"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.PostKnowledgeGuestSessionDocumentViews(ctx, c, "test-id", "test-id", &knowledge.KnowledgeGuestDocumentView{})
		if err != nil {
			t.Fatalf("PostKnowledgeGuestSessionDocumentViews failed: %v", err)
		}
	})
	t.Run("PostKnowledgeGuestSessionDocumentsAnswers", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/guest/sessions/test-id/documents/answers"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeGuestSessionDocumentsAnswers(ctx, c, "test-id", &knowledge.KnowledgeDocumentsAnswerFilter{})
		if err != nil {
			t.Fatalf("PostKnowledgeGuestSessionDocumentsAnswers failed: %v", err)
		}
	})
	t.Run("PostKnowledgeGuestSessionDocumentsPresentations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/guest/sessions/test-id/documents/presentations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.PostKnowledgeGuestSessionDocumentsPresentations(ctx, c, "test-id", &knowledge.KnowledgeGuestDocumentPresentation{})
		if err != nil {
			t.Fatalf("PostKnowledgeGuestSessionDocumentsPresentations failed: %v", err)
		}
	})
	t.Run("PostKnowledgeGuestSessionDocumentsSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/guest/sessions/test-id/documents/search"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeGuestSessionDocumentsSearch(ctx, c, "test-id", &knowledge.KnowledgeDocumentGuestSearchRequest{}, &knowledge.PostKnowledgeGuestSessionDocumentsSearchOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("PostKnowledgeGuestSessionDocumentsSearch failed: %v", err)
		}
	})
	t.Run("PostKnowledgeGuestSessionDocumentsSearchSuggestions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/guest/sessions/test-id/documents/search/suggestions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeGuestSessionDocumentsSearchSuggestions(ctx, c, "test-id", &knowledge.KnowledgeGuestDocumentSuggestionRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeGuestSessionDocumentsSearchSuggestions failed: %v", err)
		}
	})
	t.Run("PostKnowledgeGuestSessions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/guest/sessions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeGuestSessions(ctx, c, &knowledge.KnowledgeGuestSession{})
		if err != nil {
			t.Fatalf("PostKnowledgeGuestSessions failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseCategories", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/categories"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseCategories(ctx, c, "test-id", &knowledge.CategoryCreateRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseCategories failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseChunksSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/chunks/search"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseChunksSearch(ctx, c, "test-id", &knowledge.KnowledgeDocumentChunkRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseChunksSearch failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseDocumentCopies", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/test-id/copies"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.PostKnowledgeKnowledgebaseDocumentCopies(ctx, c, "test-id", "test-id", &knowledge.KnowledgeDocumentCopy{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseDocumentCopies failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseDocumentFeedback", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/test-id/feedback"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseDocumentFeedback(ctx, c, "test-id", "test-id", &knowledge.KnowledgeDocumentFeedback{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseDocumentFeedback failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseDocumentVariations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/test-id/variations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseDocumentVariations(ctx, c, "test-id", "test-id", &knowledge.DocumentVariationRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseDocumentVariations failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseDocumentVersions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/test-id/versions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseDocumentVersions(ctx, c, "test-id", "test-id", &knowledge.KnowledgeDocumentVersion{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseDocumentVersions failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseDocumentViews", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/test-id/views"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.PostKnowledgeKnowledgebaseDocumentViews(ctx, c, "test-id", "test-id", &knowledge.KnowledgeDocumentView{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseDocumentViews failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseDocuments", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseDocuments(ctx, c, "test-id", &knowledge.KnowledgeDocumentReq{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseDocuments failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseDocumentsAnswers", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/answers"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseDocumentsAnswers(ctx, c, "test-id", &knowledge.KnowledgeDocumentsAnswerFilter{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseDocumentsAnswers failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseDocumentsBulkRemove", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/bulk/remove"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseDocumentsBulkRemove(ctx, c, "test-id", &knowledge.KnowledgeDocumentBulkRemoveRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseDocumentsBulkRemove failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseDocumentsBulkUpdate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/bulk/update"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseDocumentsBulkUpdate(ctx, c, "test-id", &knowledge.KnowledgeDocumentBulkUpdateRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseDocumentsBulkUpdate failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseDocumentsPresentations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/presentations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.PostKnowledgeKnowledgebaseDocumentsPresentations(ctx, c, "test-id", &knowledge.KnowledgeDocumentPresentation{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseDocumentsPresentations failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseDocumentsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/query"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseDocumentsQuery(ctx, c, "test-id", &knowledge.KnowledgeDocumentQuery{}, &knowledge.PostKnowledgeKnowledgebaseDocumentsQueryOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseDocumentsQuery failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseDocumentsSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/search"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseDocumentsSearch(ctx, c, "test-id", &knowledge.KnowledgeDocumentSearchRequest{}, &knowledge.PostKnowledgeKnowledgebaseDocumentsSearchOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseDocumentsSearch failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseDocumentsSearchSuggestions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/search/suggestions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseDocumentsSearchSuggestions(ctx, c, "test-id", &knowledge.KnowledgeDocumentSuggestionRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseDocumentsSearchSuggestions failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseDocumentsVersionsBulkAdd", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/documents/versions/bulk/add"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseDocumentsVersionsBulkAdd(ctx, c, "test-id", &knowledge.KnowledgeDocumentBulkVersionAddRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseDocumentsVersionsBulkAdd failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseExportJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/export/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseExportJobs(ctx, c, "test-id", &knowledge.KnowledgeExportJobRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseExportJobs failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseImportJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/import/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseImportJobs(ctx, c, "test-id", &knowledge.KnowledgeImportJobRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseImportJobs failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseLabels", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/labels"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseLabels(ctx, c, "test-id", &knowledge.LabelCreateRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseLabels failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseParseJobImport", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/parse/jobs/test-id/import"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := knowledge.PostKnowledgeKnowledgebaseParseJobImport(ctx, c, "test-id", "test-id", &knowledge.KnowledgeParseJobRequestImport{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseParseJobImport failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseParseJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/parse/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseParseJobs(ctx, c, "test-id", &knowledge.KnowledgeParseJobRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseParseJobs failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseSourcesSalesforce", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/sources/salesforce"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseSourcesSalesforce(ctx, c, "test-id", &knowledge.SalesforceSourceRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseSourcesSalesforce failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseSourcesSalesforceSourceIdSync", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/sources/salesforce/test-id/sync"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseSourcesSalesforceSourceIdSync(ctx, c, "test-id", "test-id", &knowledge.KnowledgeSyncRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseSourcesSalesforceSourceIdSync failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseSourcesServicenow", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/sources/servicenow"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseSourcesServicenow(ctx, c, "test-id", &knowledge.ServiceNowSourceRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseSourcesServicenow failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseSourcesServicenowSourceIdSync", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/sources/servicenow/test-id/sync"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseSourcesServicenowSourceIdSync(ctx, c, "test-id", "test-id", &knowledge.KnowledgeSyncRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseSourcesServicenowSourceIdSync failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseSynchronizeJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/synchronize/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseSynchronizeJobs(ctx, c, "test-id", &knowledge.KnowledgeSyncJobRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseSynchronizeJobs failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebaseUploadsUrlsJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/uploads/urls/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebaseUploadsUrlsJobs(ctx, c, "test-id", &knowledge.CreateUploadSourceUrlJobRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebaseUploadsUrlsJobs failed: %v", err)
		}
	})
	t.Run("PostKnowledgeKnowledgebases", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/knowledgebases"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeKnowledgebases(ctx, c, &knowledge.KnowledgeBaseCreateRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeKnowledgebases failed: %v", err)
		}
	})
	t.Run("PostKnowledgeSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/search"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeSearch(ctx, c, &knowledge.KnowledgeSourcesSearchRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeSearch failed: %v", err)
		}
	})
	t.Run("PostKnowledgeSearchPreview", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/search/preview"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeSearchPreview(ctx, c, &knowledge.KnowledgeSearchPreviewRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeSearchPreview failed: %v", err)
		}
	})
	t.Run("PostKnowledgeSettings", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeSettings(ctx, c, &knowledge.KnowledgeSettingsRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeSettings failed: %v", err)
		}
	})
	t.Run("PostKnowledgeSourceSynchronizationDeletions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/sources/test-id/synchronizations/test-id/deletions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeSourceSynchronizationDeletions(ctx, c, "test-id", "test-id", &knowledge.V3SynchronizationFileDeletionRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeSourceSynchronizationDeletions failed: %v", err)
		}
	})
	t.Run("PostKnowledgeSourceSynchronizationUploads", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/sources/test-id/synchronizations/test-id/uploads"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeSourceSynchronizationUploads(ctx, c, "test-id", "test-id", &knowledge.V3SynchronizationUploadUrlRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeSourceSynchronizationUploads failed: %v", err)
		}
	})
	t.Run("PostKnowledgeSourceSynchronizations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/sources/test-id/synchronizations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeSourceSynchronizations(ctx, c, "test-id", &knowledge.V3StartManualSyncRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeSourceSynchronizations failed: %v", err)
		}
	})
	t.Run("PostKnowledgeSources", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/sources"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeSources(ctx, c, &knowledge.V3SourceCreateRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeSources failed: %v", err)
		}
	})
	t.Run("PostKnowledgeSourcesFilesCounts", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/knowledge/sources/files/counts"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PostKnowledgeSourcesFilesCounts(ctx, c, &knowledge.V3SourceFileCountsRequest{})
		if err != nil {
			t.Fatalf("PostKnowledgeSourcesFilesCounts failed: %v", err)
		}
	})
	t.Run("PutKnowledgeKnowledgebaseSourcesSalesforceSourceId", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/sources/salesforce/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PutKnowledgeKnowledgebaseSourcesSalesforceSourceId(ctx, c, "test-id", "test-id", &knowledge.SalesforceSourceRequest{})
		if err != nil {
			t.Fatalf("PutKnowledgeKnowledgebaseSourcesSalesforceSourceId failed: %v", err)
		}
	})
	t.Run("PutKnowledgeKnowledgebaseSourcesServicenowSourceId", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/knowledge/knowledgebases/test-id/sources/servicenow/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PutKnowledgeKnowledgebaseSourcesServicenowSourceId(ctx, c, "test-id", "test-id", &knowledge.ServiceNowSourceRequest{})
		if err != nil {
			t.Fatalf("PutKnowledgeKnowledgebaseSourcesServicenowSourceId failed: %v", err)
		}
	})
	t.Run("PutKnowledgeSource", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/knowledge/sources/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := knowledge.PutKnowledgeSource(ctx, c, "test-id", &knowledge.V3SourceUpdateRequest{})
		if err != nil {
			t.Fatalf("PutKnowledgeSource failed: %v", err)
		}
	})
}
