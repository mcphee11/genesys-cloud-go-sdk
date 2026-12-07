package alerting_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/alerting"
)

func TestAlertingEndpoints(t *testing.T) {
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

	t.Run("DeleteAlertingAlert", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/alerting/alerts/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := alerting.DeleteAlertingAlert(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAlertingAlert failed: %v", err)
		}
	})
	t.Run("DeleteAlertingAlertsAll", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/alerting/alerts/all"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := alerting.DeleteAlertingAlertsAll(ctx, c)
		if err != nil {
			t.Fatalf("DeleteAlertingAlertsAll failed: %v", err)
		}
	})
	t.Run("DeleteAlertingRule", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/alerting/rules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := alerting.DeleteAlertingRule(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAlertingRule failed: %v", err)
		}
	})
	t.Run("GetAlertingAlert", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/alerting/alerts/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := alerting.GetAlertingAlert(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAlertingAlert failed: %v", err)
		}
	})
	t.Run("GetAlertingRule", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/alerting/rules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := alerting.GetAlertingRule(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAlertingRule failed: %v", err)
		}
	})
	t.Run("PatchAlertingAlert", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/alerting/alerts/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := alerting.PatchAlertingAlert(ctx, c, "test-id", &alerting.AlertRequest{})
		if err != nil {
			t.Fatalf("PatchAlertingAlert failed: %v", err)
		}
	})
	t.Run("PatchAlertingAlertsAll", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/alerting/alerts/all"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := alerting.PatchAlertingAlertsAll(ctx, c, &alerting.CommonAllAlertUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchAlertingAlertsAll failed: %v", err)
		}
	})
	t.Run("PatchAlertingAlertsBulk", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/alerting/alerts/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := alerting.PatchAlertingAlertsBulk(ctx, c, &alerting.CommonAlertBulkUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchAlertingAlertsBulk failed: %v", err)
		}
	})
	t.Run("PatchAlertingRulesBulk", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/alerting/rules/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := alerting.PatchAlertingRulesBulk(ctx, c, &alerting.CommonRuleBulkUpdateNotificationsRequest{})
		if err != nil {
			t.Fatalf("PatchAlertingRulesBulk failed: %v", err)
		}
	})
	t.Run("PostAlertingAlertsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/alerting/alerts/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := alerting.PostAlertingAlertsQuery(ctx, c, &alerting.GetAlertQuery{})
		if err != nil {
			t.Fatalf("PostAlertingAlertsQuery failed: %v", err)
		}
	})
	t.Run("PostAlertingRules", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/alerting/rules"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := alerting.PostAlertingRules(ctx, c, &alerting.CommonRule{})
		if err != nil {
			t.Fatalf("PostAlertingRules failed: %v", err)
		}
	})
	t.Run("PostAlertingRulesBulkRemove", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/alerting/rules/bulk/remove"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := alerting.PostAlertingRulesBulkRemove(ctx, c, &alerting.CommonRuleBulkDeleteRequest{})
		if err != nil {
			t.Fatalf("PostAlertingRulesBulkRemove failed: %v", err)
		}
	})
	t.Run("PostAlertingRulesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/alerting/rules/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := alerting.PostAlertingRulesQuery(ctx, c, &alerting.GetRulesQuery{})
		if err != nil {
			t.Fatalf("PostAlertingRulesQuery failed: %v", err)
		}
	})
	t.Run("PutAlertingAlert", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/alerting/alerts/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := alerting.PutAlertingAlert(ctx, c, "test-id", &alerting.AlertingUnreadStatus{})
		if err != nil {
			t.Fatalf("PutAlertingAlert failed: %v", err)
		}
	})
	t.Run("PutAlertingRule", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/alerting/rules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := alerting.PutAlertingRule(ctx, c, "test-id", &alerting.ModifiableRuleProperties{})
		if err != nil {
			t.Fatalf("PutAlertingRule failed: %v", err)
		}
	})
}
