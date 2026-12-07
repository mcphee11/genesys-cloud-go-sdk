package carrierservices_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/carrierservices"
)

func TestCarrierservicesEndpoints(t *testing.T) {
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

	t.Run("GetCarrierservicesIntegrationsEmergencylocationsMe", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/carrierservices/integrations/emergencylocations/me"
		wantQuery = map[string]string{"phoneNumber": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := carrierservices.GetCarrierservicesIntegrationsEmergencylocationsMe(ctx, c, "test")
		if err != nil {
			t.Fatalf("GetCarrierservicesIntegrationsEmergencylocationsMe failed: %v", err)
		}
	})
	t.Run("PostCarrierservicesIntegrationsEmergencylocationsMe", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/carrierservices/integrations/emergencylocations/me"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := carrierservices.PostCarrierservicesIntegrationsEmergencylocationsMe(ctx, c, &carrierservices.EmergencyLocation{})
		if err != nil {
			t.Fatalf("PostCarrierservicesIntegrationsEmergencylocationsMe failed: %v", err)
		}
	})
}
