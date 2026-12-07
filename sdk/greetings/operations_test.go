package greetings_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/greetings"
)

func TestGreetingsEndpoints(t *testing.T) {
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

	t.Run("DeleteGreeting", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/greetings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := greetings.DeleteGreeting(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteGreeting failed: %v", err)
		}
	})
	t.Run("GetGreeting", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/greetings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := greetings.GetGreeting(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetGreeting failed: %v", err)
		}
	})
	t.Run("GetGreetingDownloads", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/greetings/test-id/downloads"
		wantQuery = map[string]string{"formatId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := greetings.GetGreetingDownloads(ctx, c, "test-id", &greetings.GetGreetingDownloadsOptions{FormatId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGreetingDownloads failed: %v", err)
		}
	})
	t.Run("GetGreetingGroupsDownloads", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/greetings/test-id/groups/downloads"
		wantQuery = map[string]string{"formatId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := greetings.GetGreetingGroupsDownloads(ctx, c, "test-id", &greetings.GetGreetingGroupsDownloadsOptions{FormatId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGreetingGroupsDownloads failed: %v", err)
		}
	})
	t.Run("GetGreetingMedia", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/greetings/test-id/media"
		wantQuery = map[string]string{"formatId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := greetings.GetGreetingMedia(ctx, c, "test-id", &greetings.GetGreetingMediaOptions{FormatId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGreetingMedia failed: %v", err)
		}
	})
	t.Run("GetGreetingUsersDownloads", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/greetings/test-id/users/downloads"
		wantQuery = map[string]string{"formatId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := greetings.GetGreetingUsersDownloads(ctx, c, "test-id", &greetings.GetGreetingUsersDownloadsOptions{FormatId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGreetingUsersDownloads failed: %v", err)
		}
	})
	t.Run("GetGreetings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/greetings"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := greetings.GetGreetings(ctx, c, &greetings.GetGreetingsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetGreetings failed: %v", err)
		}
	})
	t.Run("GetGreetingsDefaults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/greetings/defaults"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := greetings.GetGreetingsDefaults(ctx, c)
		if err != nil {
			t.Fatalf("GetGreetingsDefaults failed: %v", err)
		}
	})
	t.Run("GetGroupGreetings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/groups/test-id/greetings"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := greetings.GetGroupGreetings(ctx, c, "test-id", &greetings.GetGroupGreetingsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetGroupGreetings failed: %v", err)
		}
	})
	t.Run("GetGroupGreetingsDefaults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/groups/test-id/greetings/defaults"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := greetings.GetGroupGreetingsDefaults(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetGroupGreetingsDefaults failed: %v", err)
		}
	})
	t.Run("GetUserGreetings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/greetings"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := greetings.GetUserGreetings(ctx, c, "test-id", &greetings.GetUserGreetingsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetUserGreetings failed: %v", err)
		}
	})
	t.Run("GetUserGreetingsDefaults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/greetings/defaults"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := greetings.GetUserGreetingsDefaults(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetUserGreetingsDefaults failed: %v", err)
		}
	})
	t.Run("PostGreetings", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/greetings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := greetings.PostGreetings(ctx, c, &greetings.Greeting{})
		if err != nil {
			t.Fatalf("PostGreetings failed: %v", err)
		}
	})
	t.Run("PostGroupGreetings", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/groups/test-id/greetings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := greetings.PostGroupGreetings(ctx, c, "test-id", &greetings.Greeting{})
		if err != nil {
			t.Fatalf("PostGroupGreetings failed: %v", err)
		}
	})
	t.Run("PostUserGreetings", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/users/test-id/greetings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := greetings.PostUserGreetings(ctx, c, "test-id", &greetings.Greeting{})
		if err != nil {
			t.Fatalf("PostUserGreetings failed: %v", err)
		}
	})
	t.Run("PutGreeting", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/greetings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := greetings.PutGreeting(ctx, c, "test-id", &greetings.Greeting{})
		if err != nil {
			t.Fatalf("PutGreeting failed: %v", err)
		}
	})
	t.Run("PutGreetingsDefaults", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/greetings/defaults"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := greetings.PutGreetingsDefaults(ctx, c, &greetings.DefaultGreetingList{})
		if err != nil {
			t.Fatalf("PutGreetingsDefaults failed: %v", err)
		}
	})
	t.Run("PutGroupGreetingsDefaults", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/groups/test-id/greetings/defaults"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := greetings.PutGroupGreetingsDefaults(ctx, c, "test-id", &greetings.DefaultGreetingList{})
		if err != nil {
			t.Fatalf("PutGroupGreetingsDefaults failed: %v", err)
		}
	})
	t.Run("PutUserGreetingsDefaults", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/users/test-id/greetings/defaults"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := greetings.PutUserGreetingsDefaults(ctx, c, "test-id", &greetings.DefaultGreetingList{})
		if err != nil {
			t.Fatalf("PutUserGreetingsDefaults failed: %v", err)
		}
	})
}
