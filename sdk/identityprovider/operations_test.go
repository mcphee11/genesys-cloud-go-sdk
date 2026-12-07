package identityprovider_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/identityprovider"
)

func TestIdentityproviderEndpoints(t *testing.T) {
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

	t.Run("DeleteIdentityprovider", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/identityproviders/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := identityprovider.DeleteIdentityprovider(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteIdentityprovider failed: %v", err)
		}
	})
	t.Run("DeleteIdentityprovidersAdfs", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/identityproviders/adfs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.DeleteIdentityprovidersAdfs(ctx, c)
		if err != nil {
			t.Fatalf("DeleteIdentityprovidersAdfs failed: %v", err)
		}
	})
	t.Run("DeleteIdentityprovidersCic", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/identityproviders/cic"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.DeleteIdentityprovidersCic(ctx, c)
		if err != nil {
			t.Fatalf("DeleteIdentityprovidersCic failed: %v", err)
		}
	})
	t.Run("DeleteIdentityprovidersGeneric", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/identityproviders/generic"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.DeleteIdentityprovidersGeneric(ctx, c)
		if err != nil {
			t.Fatalf("DeleteIdentityprovidersGeneric failed: %v", err)
		}
	})
	t.Run("DeleteIdentityprovidersGsuite", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/identityproviders/gsuite"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.DeleteIdentityprovidersGsuite(ctx, c)
		if err != nil {
			t.Fatalf("DeleteIdentityprovidersGsuite failed: %v", err)
		}
	})
	t.Run("DeleteIdentityprovidersIdentitynow", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/identityproviders/identitynow"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.DeleteIdentityprovidersIdentitynow(ctx, c)
		if err != nil {
			t.Fatalf("DeleteIdentityprovidersIdentitynow failed: %v", err)
		}
	})
	t.Run("DeleteIdentityprovidersOkta", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/identityproviders/okta"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.DeleteIdentityprovidersOkta(ctx, c)
		if err != nil {
			t.Fatalf("DeleteIdentityprovidersOkta failed: %v", err)
		}
	})
	t.Run("DeleteIdentityprovidersOnelogin", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/identityproviders/onelogin"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.DeleteIdentityprovidersOnelogin(ctx, c)
		if err != nil {
			t.Fatalf("DeleteIdentityprovidersOnelogin failed: %v", err)
		}
	})
	t.Run("DeleteIdentityprovidersPing", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/identityproviders/ping"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.DeleteIdentityprovidersPing(ctx, c)
		if err != nil {
			t.Fatalf("DeleteIdentityprovidersPing failed: %v", err)
		}
	})
	t.Run("DeleteIdentityprovidersPurecloud", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/identityproviders/purecloud"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.DeleteIdentityprovidersPurecloud(ctx, c)
		if err != nil {
			t.Fatalf("DeleteIdentityprovidersPurecloud failed: %v", err)
		}
	})
	t.Run("DeleteIdentityprovidersPureengage", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/identityproviders/pureengage"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.DeleteIdentityprovidersPureengage(ctx, c)
		if err != nil {
			t.Fatalf("DeleteIdentityprovidersPureengage failed: %v", err)
		}
	})
	t.Run("DeleteIdentityprovidersSalesforce", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/identityproviders/salesforce"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.DeleteIdentityprovidersSalesforce(ctx, c)
		if err != nil {
			t.Fatalf("DeleteIdentityprovidersSalesforce failed: %v", err)
		}
	})
	t.Run("GetIdentityprovider", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/identityproviders/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.GetIdentityprovider(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetIdentityprovider failed: %v", err)
		}
	})
	t.Run("GetIdentityproviders", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/identityproviders"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.GetIdentityproviders(ctx, c)
		if err != nil {
			t.Fatalf("GetIdentityproviders failed: %v", err)
		}
	})
	t.Run("GetIdentityprovidersAdfs", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/identityproviders/adfs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.GetIdentityprovidersAdfs(ctx, c)
		if err != nil {
			t.Fatalf("GetIdentityprovidersAdfs failed: %v", err)
		}
	})
	t.Run("GetIdentityprovidersCic", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/identityproviders/cic"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.GetIdentityprovidersCic(ctx, c)
		if err != nil {
			t.Fatalf("GetIdentityprovidersCic failed: %v", err)
		}
	})
	t.Run("GetIdentityprovidersGeneric", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/identityproviders/generic"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.GetIdentityprovidersGeneric(ctx, c)
		if err != nil {
			t.Fatalf("GetIdentityprovidersGeneric failed: %v", err)
		}
	})
	t.Run("GetIdentityprovidersGsuite", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/identityproviders/gsuite"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.GetIdentityprovidersGsuite(ctx, c)
		if err != nil {
			t.Fatalf("GetIdentityprovidersGsuite failed: %v", err)
		}
	})
	t.Run("GetIdentityprovidersIdentitynow", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/identityproviders/identitynow"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.GetIdentityprovidersIdentitynow(ctx, c)
		if err != nil {
			t.Fatalf("GetIdentityprovidersIdentitynow failed: %v", err)
		}
	})
	t.Run("GetIdentityprovidersOkta", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/identityproviders/okta"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.GetIdentityprovidersOkta(ctx, c)
		if err != nil {
			t.Fatalf("GetIdentityprovidersOkta failed: %v", err)
		}
	})
	t.Run("GetIdentityprovidersOnelogin", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/identityproviders/onelogin"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.GetIdentityprovidersOnelogin(ctx, c)
		if err != nil {
			t.Fatalf("GetIdentityprovidersOnelogin failed: %v", err)
		}
	})
	t.Run("GetIdentityprovidersPing", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/identityproviders/ping"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.GetIdentityprovidersPing(ctx, c)
		if err != nil {
			t.Fatalf("GetIdentityprovidersPing failed: %v", err)
		}
	})
	t.Run("GetIdentityprovidersPurecloud", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/identityproviders/purecloud"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.GetIdentityprovidersPurecloud(ctx, c)
		if err != nil {
			t.Fatalf("GetIdentityprovidersPurecloud failed: %v", err)
		}
	})
	t.Run("GetIdentityprovidersPureengage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/identityproviders/pureengage"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.GetIdentityprovidersPureengage(ctx, c)
		if err != nil {
			t.Fatalf("GetIdentityprovidersPureengage failed: %v", err)
		}
	})
	t.Run("GetIdentityprovidersSalesforce", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/identityproviders/salesforce"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.GetIdentityprovidersSalesforce(ctx, c)
		if err != nil {
			t.Fatalf("GetIdentityprovidersSalesforce failed: %v", err)
		}
	})
	t.Run("PostIdentityproviders", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/identityproviders"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.PostIdentityproviders(ctx, c, &identityprovider.CustomProvider{})
		if err != nil {
			t.Fatalf("PostIdentityproviders failed: %v", err)
		}
	})
	t.Run("PutIdentityprovider", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/identityproviders/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.PutIdentityprovider(ctx, c, "test-id", &identityprovider.CustomProvider{})
		if err != nil {
			t.Fatalf("PutIdentityprovider failed: %v", err)
		}
	})
	t.Run("PutIdentityprovidersAdfs", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/identityproviders/adfs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.PutIdentityprovidersAdfs(ctx, c, &identityprovider.ADFS{})
		if err != nil {
			t.Fatalf("PutIdentityprovidersAdfs failed: %v", err)
		}
	})
	t.Run("PutIdentityprovidersCic", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/identityproviders/cic"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.PutIdentityprovidersCic(ctx, c, &identityprovider.CustomerInteractionCenter{})
		if err != nil {
			t.Fatalf("PutIdentityprovidersCic failed: %v", err)
		}
	})
	t.Run("PutIdentityprovidersGeneric", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/identityproviders/generic"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.PutIdentityprovidersGeneric(ctx, c, &identityprovider.GenericSAML{})
		if err != nil {
			t.Fatalf("PutIdentityprovidersGeneric failed: %v", err)
		}
	})
	t.Run("PutIdentityprovidersGsuite", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/identityproviders/gsuite"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.PutIdentityprovidersGsuite(ctx, c, &identityprovider.GSuite{})
		if err != nil {
			t.Fatalf("PutIdentityprovidersGsuite failed: %v", err)
		}
	})
	t.Run("PutIdentityprovidersIdentitynow", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/identityproviders/identitynow"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.PutIdentityprovidersIdentitynow(ctx, c, &identityprovider.IdentityNow{})
		if err != nil {
			t.Fatalf("PutIdentityprovidersIdentitynow failed: %v", err)
		}
	})
	t.Run("PutIdentityprovidersOkta", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/identityproviders/okta"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.PutIdentityprovidersOkta(ctx, c, &identityprovider.Okta{})
		if err != nil {
			t.Fatalf("PutIdentityprovidersOkta failed: %v", err)
		}
	})
	t.Run("PutIdentityprovidersOnelogin", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/identityproviders/onelogin"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.PutIdentityprovidersOnelogin(ctx, c, &identityprovider.OneLogin{})
		if err != nil {
			t.Fatalf("PutIdentityprovidersOnelogin failed: %v", err)
		}
	})
	t.Run("PutIdentityprovidersPing", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/identityproviders/ping"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.PutIdentityprovidersPing(ctx, c, &identityprovider.PingIdentity{})
		if err != nil {
			t.Fatalf("PutIdentityprovidersPing failed: %v", err)
		}
	})
	t.Run("PutIdentityprovidersPurecloud", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/identityproviders/purecloud"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.PutIdentityprovidersPurecloud(ctx, c, &identityprovider.PureCloud{})
		if err != nil {
			t.Fatalf("PutIdentityprovidersPurecloud failed: %v", err)
		}
	})
	t.Run("PutIdentityprovidersPureengage", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/identityproviders/pureengage"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.PutIdentityprovidersPureengage(ctx, c, &identityprovider.PureEngage{})
		if err != nil {
			t.Fatalf("PutIdentityprovidersPureengage failed: %v", err)
		}
	})
	t.Run("PutIdentityprovidersSalesforce", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/identityproviders/salesforce"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := identityprovider.PutIdentityprovidersSalesforce(ctx, c, &identityprovider.Salesforce{})
		if err != nil {
			t.Fatalf("PutIdentityprovidersSalesforce failed: %v", err)
		}
	})
}
