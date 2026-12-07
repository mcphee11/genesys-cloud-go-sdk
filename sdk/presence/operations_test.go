package presence_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/presence"
)

func TestPresenceEndpoints(t *testing.T) {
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

	t.Run("DeletePresenceDefinition", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/presence/definitions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := presence.DeletePresenceDefinition(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeletePresenceDefinition failed: %v", err)
		}
	})
	t.Run("DeletePresenceSource", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/presence/sources/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := presence.DeletePresenceSource(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeletePresenceSource failed: %v", err)
		}
	})
	t.Run("DeletePresencedefinition", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/presencedefinitions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := presence.DeletePresencedefinition(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeletePresencedefinition failed: %v", err)
		}
	})
	t.Run("GetPresenceDefinition", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/presence/definitions/test-id"
		wantQuery = map[string]string{"localeCode": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := presence.GetPresenceDefinition(ctx, c, "test-id", &presence.GetPresenceDefinitionOptions{LocaleCode: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetPresenceDefinition failed: %v", err)
		}
	})
	t.Run("GetPresenceDefinitions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/presence/definitions"
		wantQuery = map[string]string{"deactivated": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := presence.GetPresenceDefinitions(ctx, c, &presence.GetPresenceDefinitionsOptions{Deactivated: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetPresenceDefinitions failed: %v", err)
		}
	})
	t.Run("GetPresenceSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/presence/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := presence.GetPresenceSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetPresenceSettings failed: %v", err)
		}
	})
	t.Run("GetPresenceSource", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/presence/sources/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := presence.GetPresenceSource(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetPresenceSource failed: %v", err)
		}
	})
	t.Run("GetPresenceSources", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/presence/sources"
		wantQuery = map[string]string{"deactivated": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := presence.GetPresenceSources(ctx, c, &presence.GetPresenceSourcesOptions{Deactivated: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetPresenceSources failed: %v", err)
		}
	})
	t.Run("GetPresenceUserPrimarysource", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/presence/users/test-id/primarysource"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := presence.GetPresenceUserPrimarysource(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetPresenceUserPrimarysource failed: %v", err)
		}
	})
	t.Run("GetPresencedefinition", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/presencedefinitions/test-id"
		wantQuery = map[string]string{"localeCode": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := presence.GetPresencedefinition(ctx, c, "test-id", &presence.GetPresencedefinitionOptions{LocaleCode: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetPresencedefinition failed: %v", err)
		}
	})
	t.Run("GetPresencedefinitions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/presencedefinitions"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := presence.GetPresencedefinitions(ctx, c, &presence.GetPresencedefinitionsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetPresencedefinitions failed: %v", err)
		}
	})
	t.Run("GetSystempresences", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/systempresences"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := presence.GetSystempresences(ctx, c)
		if err != nil {
			t.Fatalf("GetSystempresences failed: %v", err)
		}
	})
	t.Run("GetUserPresence", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/presences/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := presence.GetUserPresence(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetUserPresence failed: %v", err)
		}
	})
	t.Run("GetUserPresencesPurecloud", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/presences/purecloud"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := presence.GetUserPresencesPurecloud(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetUserPresencesPurecloud failed: %v", err)
		}
	})
	t.Run("GetUsersPresenceBulk", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/presences/test-id/bulk"
		wantQuery = map[string]string{"id": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := presence.GetUsersPresenceBulk(ctx, c, "test-id", &presence.GetUsersPresenceBulkOptions{Id: []string{"val"}})
		if err != nil {
			t.Fatalf("GetUsersPresenceBulk failed: %v", err)
		}
	})
	t.Run("GetUsersPresencesPurecloudBulk", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/presences/purecloud/bulk"
		wantQuery = map[string]string{"id": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := presence.GetUsersPresencesPurecloudBulk(ctx, c, &presence.GetUsersPresencesPurecloudBulkOptions{Id: []string{"val"}})
		if err != nil {
			t.Fatalf("GetUsersPresencesPurecloudBulk failed: %v", err)
		}
	})
	t.Run("PatchUserPresence", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/users/test-id/presences/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := presence.PatchUserPresence(ctx, c, "test-id", "test-id", &presence.UserPresence{})
		if err != nil {
			t.Fatalf("PatchUserPresence failed: %v", err)
		}
	})
	t.Run("PatchUserPresencesPurecloud", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/users/test-id/presences/purecloud"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := presence.PatchUserPresencesPurecloud(ctx, c, "test-id", &presence.UserPresence{})
		if err != nil {
			t.Fatalf("PatchUserPresencesPurecloud failed: %v", err)
		}
	})
	t.Run("PostPresenceDefinitions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/presence/definitions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := presence.PostPresenceDefinitions(ctx, c, &presence.OrganizationPresenceDefinition{})
		if err != nil {
			t.Fatalf("PostPresenceDefinitions failed: %v", err)
		}
	})
	t.Run("PostPresenceSources", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/presence/sources"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := presence.PostPresenceSources(ctx, c, &presence.Source{})
		if err != nil {
			t.Fatalf("PostPresenceSources failed: %v", err)
		}
	})
	t.Run("PostPresencedefinitions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/presencedefinitions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := presence.PostPresencedefinitions(ctx, c, &presence.OrganizationPresence{})
		if err != nil {
			t.Fatalf("PostPresencedefinitions failed: %v", err)
		}
	})
	t.Run("PutPresenceDefinition", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/presence/definitions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := presence.PutPresenceDefinition(ctx, c, "test-id", &presence.OrganizationPresenceDefinition{})
		if err != nil {
			t.Fatalf("PutPresenceDefinition failed: %v", err)
		}
	})
	t.Run("PutPresenceSettings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/presence/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := presence.PutPresenceSettings(ctx, c, &presence.PresenceSettings{})
		if err != nil {
			t.Fatalf("PutPresenceSettings failed: %v", err)
		}
	})
	t.Run("PutPresenceSource", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/presence/sources/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := presence.PutPresenceSource(ctx, c, "test-id", &presence.Source{})
		if err != nil {
			t.Fatalf("PutPresenceSource failed: %v", err)
		}
	})
	t.Run("PutPresenceUserPrimarysource", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/presence/users/test-id/primarysource"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := presence.PutPresenceUserPrimarysource(ctx, c, "test-id", &presence.UserPrimarySource{})
		if err != nil {
			t.Fatalf("PutPresenceUserPrimarysource failed: %v", err)
		}
	})
	t.Run("PutPresencedefinition", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/presencedefinitions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := presence.PutPresencedefinition(ctx, c, "test-id", &presence.OrganizationPresence{})
		if err != nil {
			t.Fatalf("PutPresencedefinition failed: %v", err)
		}
	})
	t.Run("PutUsersPresencesBulk", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/users/presences/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := presence.PutUsersPresencesBulk(ctx, c, []*presence.MutableUserPresence{{}})
		if err != nil {
			t.Fatalf("PutUsersPresencesBulk failed: %v", err)
		}
	})
}
