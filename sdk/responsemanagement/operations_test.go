package responsemanagement_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/responsemanagement"
)

func TestResponsemanagementEndpoints(t *testing.T) {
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

	t.Run("DeleteResponsemanagementLibrary", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/responsemanagement/libraries/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := responsemanagement.DeleteResponsemanagementLibrary(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteResponsemanagementLibrary failed: %v", err)
		}
	})
	t.Run("DeleteResponsemanagementResponse", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/responsemanagement/responses/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := responsemanagement.DeleteResponsemanagementResponse(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteResponsemanagementResponse failed: %v", err)
		}
	})
	t.Run("DeleteResponsemanagementResponseasset", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/responsemanagement/responseassets/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := responsemanagement.DeleteResponsemanagementResponseasset(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteResponsemanagementResponseasset failed: %v", err)
		}
	})
	t.Run("GetResponsemanagementLibraries", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/responsemanagement/libraries"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := responsemanagement.GetResponsemanagementLibraries(ctx, c, &responsemanagement.GetResponsemanagementLibrariesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetResponsemanagementLibraries failed: %v", err)
		}
	})
	t.Run("GetResponsemanagementLibrariesDivisionview", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/responsemanagement/libraries/divisionviews/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := responsemanagement.GetResponsemanagementLibrariesDivisionview(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetResponsemanagementLibrariesDivisionview failed: %v", err)
		}
	})
	t.Run("GetResponsemanagementLibrariesDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/responsemanagement/libraries/divisionviews"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := responsemanagement.GetResponsemanagementLibrariesDivisionviews(ctx, c, &responsemanagement.GetResponsemanagementLibrariesDivisionviewsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetResponsemanagementLibrariesDivisionviews failed: %v", err)
		}
	})
	t.Run("GetResponsemanagementLibrary", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/responsemanagement/libraries/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := responsemanagement.GetResponsemanagementLibrary(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetResponsemanagementLibrary failed: %v", err)
		}
	})
	t.Run("GetResponsemanagementResponse", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/responsemanagement/responses/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := responsemanagement.GetResponsemanagementResponse(ctx, c, "test-id", &responsemanagement.GetResponsemanagementResponseOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetResponsemanagementResponse failed: %v", err)
		}
	})
	t.Run("GetResponsemanagementResponseasset", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/responsemanagement/responseassets/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := responsemanagement.GetResponsemanagementResponseasset(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetResponsemanagementResponseasset failed: %v", err)
		}
	})
	t.Run("GetResponsemanagementResponseassetsStatusStatusId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/responsemanagement/responseassets/status/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := responsemanagement.GetResponsemanagementResponseassetsStatusStatusId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetResponsemanagementResponseassetsStatusStatusId failed: %v", err)
		}
	})
	t.Run("GetResponsemanagementResponses", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/responsemanagement/responses"
		wantQuery = map[string]string{"libraryId": "test", "pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := responsemanagement.GetResponsemanagementResponses(ctx, c, "test", &responsemanagement.GetResponsemanagementResponsesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetResponsemanagementResponses failed: %v", err)
		}
	})
	t.Run("GetResponsemanagementResponsesDivisionview", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/responsemanagement/responses/divisionviews/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := responsemanagement.GetResponsemanagementResponsesDivisionview(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetResponsemanagementResponsesDivisionview failed: %v", err)
		}
	})
	t.Run("PostResponsemanagementLibraries", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/responsemanagement/libraries"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := responsemanagement.PostResponsemanagementLibraries(ctx, c, &responsemanagement.Library{})
		if err != nil {
			t.Fatalf("PostResponsemanagementLibraries failed: %v", err)
		}
	})
	t.Run("PostResponsemanagementLibrariesBulk", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/responsemanagement/libraries/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := responsemanagement.PostResponsemanagementLibrariesBulk(ctx, c, &responsemanagement.LibraryBatchRequest{})
		if err != nil {
			t.Fatalf("PostResponsemanagementLibrariesBulk failed: %v", err)
		}
	})
	t.Run("PostResponsemanagementLibrariesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/responsemanagement/libraries/query"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := responsemanagement.PostResponsemanagementLibrariesQuery(ctx, c, &responsemanagement.QueryCriteriaQuery{}, &responsemanagement.PostResponsemanagementLibrariesQueryOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("PostResponsemanagementLibrariesQuery failed: %v", err)
		}
	})
	t.Run("PostResponsemanagementResponseassetsBulk", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/responsemanagement/responseassets/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := responsemanagement.PostResponsemanagementResponseassetsBulk(ctx, c, &responsemanagement.ResponseAssetBulkRequest{})
		if err != nil {
			t.Fatalf("PostResponsemanagementResponseassetsBulk failed: %v", err)
		}
	})
	t.Run("PostResponsemanagementResponseassetsSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/responsemanagement/responseassets/search"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := responsemanagement.PostResponsemanagementResponseassetsSearch(ctx, c, &responsemanagement.ResponseAssetSearchRequest{}, &responsemanagement.PostResponsemanagementResponseassetsSearchOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("PostResponsemanagementResponseassetsSearch failed: %v", err)
		}
	})
	t.Run("PostResponsemanagementResponseassetsUploads", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/responsemanagement/responseassets/uploads"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := responsemanagement.PostResponsemanagementResponseassetsUploads(ctx, c, &responsemanagement.CreateResponseAssetRequest{})
		if err != nil {
			t.Fatalf("PostResponsemanagementResponseassetsUploads failed: %v", err)
		}
	})
	t.Run("PostResponsemanagementResponses", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/responsemanagement/responses"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := responsemanagement.PostResponsemanagementResponses(ctx, c, &responsemanagement.Response{}, &responsemanagement.PostResponsemanagementResponsesOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostResponsemanagementResponses failed: %v", err)
		}
	})
	t.Run("PostResponsemanagementResponsesDivisionviewsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/responsemanagement/responses/divisionviews/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := responsemanagement.PostResponsemanagementResponsesDivisionviewsQuery(ctx, c, &responsemanagement.ResponseQueryRequest{})
		if err != nil {
			t.Fatalf("PostResponsemanagementResponsesDivisionviewsQuery failed: %v", err)
		}
	})
	t.Run("PostResponsemanagementResponsesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/responsemanagement/responses/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := responsemanagement.PostResponsemanagementResponsesQuery(ctx, c, &responsemanagement.ResponseQueryRequest{})
		if err != nil {
			t.Fatalf("PostResponsemanagementResponsesQuery failed: %v", err)
		}
	})
	t.Run("PutResponsemanagementLibrary", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/responsemanagement/libraries/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := responsemanagement.PutResponsemanagementLibrary(ctx, c, "test-id", &responsemanagement.Library{})
		if err != nil {
			t.Fatalf("PutResponsemanagementLibrary failed: %v", err)
		}
	})
	t.Run("PutResponsemanagementResponse", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/responsemanagement/responses/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := responsemanagement.PutResponsemanagementResponse(ctx, c, "test-id", &responsemanagement.Response{}, &responsemanagement.PutResponsemanagementResponseOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PutResponsemanagementResponse failed: %v", err)
		}
	})
	t.Run("PutResponsemanagementResponseasset", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/responsemanagement/responseassets/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := responsemanagement.PutResponsemanagementResponseasset(ctx, c, "test-id", &responsemanagement.ResponseAssetRequest{})
		if err != nil {
			t.Fatalf("PutResponsemanagementResponseasset failed: %v", err)
		}
	})
}
