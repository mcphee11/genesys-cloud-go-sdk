package stations_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/stations"
)

func TestStationsEndpoints(t *testing.T) {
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

	t.Run("DeleteStationAssociateduser", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/stations/test-id/associateduser"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := stations.DeleteStationAssociateduser(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteStationAssociateduser failed: %v", err)
		}
	})
	t.Run("GetStation", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/stations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := stations.GetStation(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetStation failed: %v", err)
		}
	})
	t.Run("GetStations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/stations"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := stations.GetStations(ctx, c, &stations.GetStationsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetStations failed: %v", err)
		}
	})
}
