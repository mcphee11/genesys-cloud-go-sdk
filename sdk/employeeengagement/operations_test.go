package employeeengagement_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/employeeengagement"
)

func TestEmployeeengagementEndpoints(t *testing.T) {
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

	t.Run("DeleteEmployeeengagementCelebration", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/employeeengagement/celebrations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := employeeengagement.DeleteEmployeeengagementCelebration(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteEmployeeengagementCelebration failed: %v", err)
		}
	})
	t.Run("GetEmployeeengagementCelebrations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/employeeengagement/celebrations"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := employeeengagement.GetEmployeeengagementCelebrations(ctx, c, &employeeengagement.GetEmployeeengagementCelebrationsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetEmployeeengagementCelebrations failed: %v", err)
		}
	})
	t.Run("GetEmployeeengagementRecognition", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/employeeengagement/recognitions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := employeeengagement.GetEmployeeengagementRecognition(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetEmployeeengagementRecognition failed: %v", err)
		}
	})
	t.Run("GetEmployeeengagementRecognitions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/employeeengagement/recognitions"
		wantQuery = map[string]string{"direction": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := employeeengagement.GetEmployeeengagementRecognitions(ctx, c, &employeeengagement.GetEmployeeengagementRecognitionsOptions{Direction: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetEmployeeengagementRecognitions failed: %v", err)
		}
	})
	t.Run("PatchEmployeeengagementCelebration", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/employeeengagement/celebrations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := employeeengagement.PatchEmployeeengagementCelebration(ctx, c, "test-id", &employeeengagement.CelebrationStateParam{})
		if err != nil {
			t.Fatalf("PatchEmployeeengagementCelebration failed: %v", err)
		}
	})
	t.Run("PostEmployeeengagementRecognitions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/employeeengagement/recognitions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := employeeengagement.PostEmployeeengagementRecognitions(ctx, c, &employeeengagement.CreateRecognition{})
		if err != nil {
			t.Fatalf("PostEmployeeengagementRecognitions failed: %v", err)
		}
	})
}
