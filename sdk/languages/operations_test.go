package languages_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/languages"
)

func TestLanguagesEndpoints(t *testing.T) {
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

	t.Run("DeleteLanguage", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/languages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := languages.DeleteLanguage(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteLanguage failed: %v", err)
		}
	})
	t.Run("GetLanguage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languages.GetLanguage(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetLanguage failed: %v", err)
		}
	})
	t.Run("GetLanguages", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languages"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languages.GetLanguages(ctx, c, &languages.GetLanguagesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetLanguages failed: %v", err)
		}
	})
	t.Run("GetLanguagesTranslations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languages/translations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languages.GetLanguagesTranslations(ctx, c)
		if err != nil {
			t.Fatalf("GetLanguagesTranslations failed: %v", err)
		}
	})
	t.Run("GetLanguagesTranslationsBuiltin", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languages/translations/builtin"
		wantQuery = map[string]string{"language": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languages.GetLanguagesTranslationsBuiltin(ctx, c, "test")
		if err != nil {
			t.Fatalf("GetLanguagesTranslationsBuiltin failed: %v", err)
		}
	})
	t.Run("GetLanguagesTranslationsOrganization", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languages/translations/organization"
		wantQuery = map[string]string{"language": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languages.GetLanguagesTranslationsOrganization(ctx, c, "test")
		if err != nil {
			t.Fatalf("GetLanguagesTranslationsOrganization failed: %v", err)
		}
	})
	t.Run("GetLanguagesTranslationsUser", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languages/translations/users/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languages.GetLanguagesTranslationsUser(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetLanguagesTranslationsUser failed: %v", err)
		}
	})
	t.Run("PostLanguages", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/languages"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languages.PostLanguages(ctx, c, &languages.Language{})
		if err != nil {
			t.Fatalf("PostLanguages failed: %v", err)
		}
	})
}
