package locations_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/locations"
)

func TestLocationsEndpoints(t *testing.T) {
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

	t.Run("DeleteLocation", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/locations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := locations.DeleteLocation(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteLocation failed: %v", err)
		}
	})
	t.Run("GetLocation", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/locations/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := locations.GetLocation(ctx, c, "test-id", &locations.GetLocationOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetLocation failed: %v", err)
		}
	})
	t.Run("GetLocationSublocations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/locations/test-id/sublocations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := locations.GetLocationSublocations(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetLocationSublocations failed: %v", err)
		}
	})
	t.Run("GetLocations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/locations"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := locations.GetLocations(ctx, c, &locations.GetLocationsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetLocations failed: %v", err)
		}
	})
	t.Run("GetLocationsSearch", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/locations/search"
		wantQuery = map[string]string{"expand": "val", "q64": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := locations.GetLocationsSearch(ctx, c, "test", &locations.GetLocationsSearchOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetLocationsSearch failed: %v", err)
		}
	})
	t.Run("PatchLocation", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/locations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := locations.PatchLocation(ctx, c, "test-id", &locations.LocationUpdateDefinition{})
		if err != nil {
			t.Fatalf("PatchLocation failed: %v", err)
		}
	})
	t.Run("PostLocations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/locations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := locations.PostLocations(ctx, c, &locations.LocationCreateDefinition{})
		if err != nil {
			t.Fatalf("PostLocations failed: %v", err)
		}
	})
	t.Run("PostLocationsSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/locations/search"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := locations.PostLocationsSearch(ctx, c, &locations.LocationSearchRequest{})
		if err != nil {
			t.Fatalf("PostLocationsSearch failed: %v", err)
		}
	})
}
