package infrastructureascode_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/infrastructureascode"
)

func TestInfrastructureascodeEndpoints(t *testing.T) {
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

	t.Run("GetInfrastructureascodeAccelerator", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/infrastructureascode/accelerators/test-id"
		wantQuery = map[string]string{"preferredLanguage": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := infrastructureascode.GetInfrastructureascodeAccelerator(ctx, c, "test-id", &infrastructureascode.GetInfrastructureascodeAcceleratorOptions{PreferredLanguage: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetInfrastructureascodeAccelerator failed: %v", err)
		}
	})
	t.Run("GetInfrastructureascodeAccelerators", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/infrastructureascode/accelerators"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := infrastructureascode.GetInfrastructureascodeAccelerators(ctx, c, &infrastructureascode.GetInfrastructureascodeAcceleratorsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetInfrastructureascodeAccelerators failed: %v", err)
		}
	})
	t.Run("GetInfrastructureascodeJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/infrastructureascode/jobs/test-id"
		wantQuery = map[string]string{"details": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := infrastructureascode.GetInfrastructureascodeJob(ctx, c, "test-id", &infrastructureascode.GetInfrastructureascodeJobOptions{Details: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetInfrastructureascodeJob failed: %v", err)
		}
	})
	t.Run("GetInfrastructureascodeJobs", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/infrastructureascode/jobs"
		wantQuery = map[string]string{"maxResults": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := infrastructureascode.GetInfrastructureascodeJobs(ctx, c, &infrastructureascode.GetInfrastructureascodeJobsOptions{MaxResults: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetInfrastructureascodeJobs failed: %v", err)
		}
	})
	t.Run("PostInfrastructureascodeJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/infrastructureascode/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := infrastructureascode.PostInfrastructureascodeJobs(ctx, c, &infrastructureascode.AcceleratorInput{})
		if err != nil {
			t.Fatalf("PostInfrastructureascodeJobs failed: %v", err)
		}
	})
}
