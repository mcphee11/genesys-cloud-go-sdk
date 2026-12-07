package intents_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/intents"
)

func TestIntentsEndpoints(t *testing.T) {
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

	t.Run("DeleteIntentsCategory", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/intents/categories/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := intents.DeleteIntentsCategory(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteIntentsCategory failed: %v", err)
		}
	})
	t.Run("DeleteIntentsCustomerintent", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/intents/customerintents/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := intents.DeleteIntentsCustomerintent(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteIntentsCustomerintent failed: %v", err)
		}
	})
	t.Run("GetIntentsAssignmentsExternalcontact", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/intents/assignments/externalcontacts/test-id"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := intents.GetIntentsAssignmentsExternalcontact(ctx, c, "test-id", &intents.GetIntentsAssignmentsExternalcontactOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntentsAssignmentsExternalcontact failed: %v", err)
		}
	})
	t.Run("GetIntentsCategories", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/intents/categories"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := intents.GetIntentsCategories(ctx, c, &intents.GetIntentsCategoriesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntentsCategories failed: %v", err)
		}
	})
	t.Run("GetIntentsCategory", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/intents/categories/test-id"
		wantQuery = map[string]string{"includeUsage": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := intents.GetIntentsCategory(ctx, c, "test-id", &intents.GetIntentsCategoryOptions{IncludeUsage: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetIntentsCategory failed: %v", err)
		}
	})
	t.Run("GetIntentsCustomerintent", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/intents/customerintents/test-id"
		wantQuery = map[string]string{"includeUsage": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := intents.GetIntentsCustomerintent(ctx, c, "test-id", &intents.GetIntentsCustomerintentOptions{IncludeUsage: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetIntentsCustomerintent failed: %v", err)
		}
	})
	t.Run("GetIntentsCustomerintentSourceintents", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/intents/customerintents/test-id/sourceintents"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := intents.GetIntentsCustomerintentSourceintents(ctx, c, "test-id", &intents.GetIntentsCustomerintentSourceintentsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntentsCustomerintentSourceintents failed: %v", err)
		}
	})
	t.Run("GetIntentsCustomerintents", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/intents/customerintents"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := intents.GetIntentsCustomerintents(ctx, c, &intents.GetIntentsCustomerintentsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntentsCustomerintents failed: %v", err)
		}
	})
	t.Run("GetIntentsSourceintents", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/intents/sourceintents"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := intents.GetIntentsSourceintents(ctx, c, &intents.GetIntentsSourceintentsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntentsSourceintents failed: %v", err)
		}
	})
	t.Run("PatchIntentsCategory", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/intents/categories/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := intents.PatchIntentsCategory(ctx, c, "test-id", &intents.IntentsCategoryPatch{})
		if err != nil {
			t.Fatalf("PatchIntentsCategory failed: %v", err)
		}
	})
	t.Run("PatchIntentsCustomerintent", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/intents/customerintents/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := intents.PatchIntentsCustomerintent(ctx, c, "test-id", &intents.CustomerIntentPatch{})
		if err != nil {
			t.Fatalf("PatchIntentsCustomerintent failed: %v", err)
		}
	})
	t.Run("PostIntentsAssignmentsExternalcontactCustomerintentAssignment", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/intents/assignments/externalcontacts/test-id/customerintents/test-id/assignment"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := intents.PostIntentsAssignmentsExternalcontactCustomerintentAssignment(ctx, c, "test-id", "test-id", &intents.CustomerIntentAssignmentRequest{})
		if err != nil {
			t.Fatalf("PostIntentsAssignmentsExternalcontactCustomerintentAssignment failed: %v", err)
		}
	})
	t.Run("PostIntentsCategories", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/intents/categories"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := intents.PostIntentsCategories(ctx, c, &intents.IntentsCategory{})
		if err != nil {
			t.Fatalf("PostIntentsCategories failed: %v", err)
		}
	})
	t.Run("PostIntentsCustomerintentSourceintentsBulkAdd", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/intents/customerintents/test-id/sourceintents/bulk/add"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := intents.PostIntentsCustomerintentSourceintentsBulkAdd(ctx, c, "test-id", &intents.BulkAddSourceIntentsRequest{})
		if err != nil {
			t.Fatalf("PostIntentsCustomerintentSourceintentsBulkAdd failed: %v", err)
		}
	})
	t.Run("PostIntentsCustomerintentSourceintentsBulkRemove", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/intents/customerintents/test-id/sourceintents/bulk/remove"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := intents.PostIntentsCustomerintentSourceintentsBulkRemove(ctx, c, "test-id", &intents.BulkRemoveSourceIntentsRequest{})
		if err != nil {
			t.Fatalf("PostIntentsCustomerintentSourceintentsBulkRemove failed: %v", err)
		}
	})
	t.Run("PostIntentsCustomerintents", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/intents/customerintents"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := intents.PostIntentsCustomerintents(ctx, c, &intents.CustomerIntent{})
		if err != nil {
			t.Fatalf("PostIntentsCustomerintents failed: %v", err)
		}
	})
	t.Run("PostIntentsCustomerintentsBulkRetrieve", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/intents/customerintents/bulk/retrieve"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := intents.PostIntentsCustomerintentsBulkRetrieve(ctx, c, &intents.BatchGetCustomerIntentsRequest{})
		if err != nil {
			t.Fatalf("PostIntentsCustomerintentsBulkRetrieve failed: %v", err)
		}
	})
}
