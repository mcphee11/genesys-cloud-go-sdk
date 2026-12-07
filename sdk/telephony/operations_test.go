package telephony_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/telephony"
)

func TestTelephonyEndpoints(t *testing.T) {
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

	t.Run("DeleteTelephonyOrganizationLinkTargetOrganizationId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/telephony/organization/link/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephony.DeleteTelephonyOrganizationLinkTargetOrganizationId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteTelephonyOrganizationLinkTargetOrganizationId failed: %v", err)
		}
	})
	t.Run("GetTelephonyAgentGreetings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/agents/test-id/greetings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephony.GetTelephonyAgentGreetings(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyAgentGreetings failed: %v", err)
		}
	})
	t.Run("GetTelephonyAgentsGreetingsMe", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/agents/greetings/me"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephony.GetTelephonyAgentsGreetingsMe(ctx, c)
		if err != nil {
			t.Fatalf("GetTelephonyAgentsGreetingsMe failed: %v", err)
		}
	})
	t.Run("GetTelephonyCallsMetrics", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/calls/metrics"
		wantQuery = map[string]string{"metricType": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephony.GetTelephonyCallsMetrics(ctx, c, &telephony.GetTelephonyCallsMetricsOptions{MetricType: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetTelephonyCallsMetrics failed: %v", err)
		}
	})
	t.Run("GetTelephonyMediaregions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/mediaregions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephony.GetTelephonyMediaregions(ctx, c)
		if err != nil {
			t.Fatalf("GetTelephonyMediaregions failed: %v", err)
		}
	})
	t.Run("GetTelephonyNumbersRouting", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/numbers/routing"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephony.GetTelephonyNumbersRouting(ctx, c, &telephony.GetTelephonyNumbersRoutingOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetTelephonyNumbersRouting failed: %v", err)
		}
	})
	t.Run("GetTelephonyOrganizationLink", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/organization/link"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := telephony.GetTelephonyOrganizationLink(ctx, c)
		if err != nil {
			t.Fatalf("GetTelephonyOrganizationLink failed: %v", err)
		}
	})
	t.Run("GetTelephonyOrganizationLinkRegions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/organization/link/regions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := telephony.GetTelephonyOrganizationLinkRegions(ctx, c)
		if err != nil {
			t.Fatalf("GetTelephonyOrganizationLinkRegions failed: %v", err)
		}
	})
	t.Run("GetTelephonyPrefixes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/prefixes"
		wantQuery = map[string]string{"before": "test", "type": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephony.GetTelephonyPrefixes(ctx, c, "test", &telephony.GetTelephonyPrefixesOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetTelephonyPrefixes failed: %v", err)
		}
	})
	t.Run("GetTelephonyPrefixesSimulateCall", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/prefixes/simulate/call"
		wantQuery = map[string]string{"number": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephony.GetTelephonyPrefixesSimulateCall(ctx, c, "test")
		if err != nil {
			t.Fatalf("GetTelephonyPrefixesSimulateCall failed: %v", err)
		}
	})
	t.Run("GetTelephonySettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephony.GetTelephonySettings(ctx, c)
		if err != nil {
			t.Fatalf("GetTelephonySettings failed: %v", err)
		}
	})
	t.Run("GetTelephonySipmessagesConversation", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/sipmessages/conversations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephony.GetTelephonySipmessagesConversation(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonySipmessagesConversation failed: %v", err)
		}
	})
	t.Run("GetTelephonySipmessagesConversationHeaders", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/sipmessages/conversations/test-id/headers"
		wantQuery = map[string]string{"keys": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephony.GetTelephonySipmessagesConversationHeaders(ctx, c, "test-id", &telephony.GetTelephonySipmessagesConversationHeadersOptions{Keys: []string{"val"}})
		if err != nil {
			t.Fatalf("GetTelephonySipmessagesConversationHeaders failed: %v", err)
		}
	})
	t.Run("GetTelephonySiptraces", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/siptraces"
		wantQuery = map[string]string{"callId": "test", "dateEnd": "test", "dateStart": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephony.GetTelephonySiptraces(ctx, c, "test", "test", &telephony.GetTelephonySiptracesOptions{CallId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetTelephonySiptraces failed: %v", err)
		}
	})
	t.Run("GetTelephonySiptracesDownloadDownloadId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/siptraces/download/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephony.GetTelephonySiptracesDownloadDownloadId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonySiptracesDownloadDownloadId failed: %v", err)
		}
	})
	t.Run("PatchTelephonyOrganizationLinkApproveRequestingOrganizationId", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/telephony/organization/link/approve/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephony.PatchTelephonyOrganizationLinkApproveRequestingOrganizationId(ctx, c, "test-id", &telephony.OrganizationLinkApprovalRequest{})
		if err != nil {
			t.Fatalf("PatchTelephonyOrganizationLinkApproveRequestingOrganizationId failed: %v", err)
		}
	})
	t.Run("PostTelephonyNumbersRouting", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/numbers/routing"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephony.PostTelephonyNumbersRouting(ctx, c, []*telephony.NumberRoutingRequest{{}})
		if err != nil {
			t.Fatalf("PostTelephonyNumbersRouting failed: %v", err)
		}
	})
	t.Run("PostTelephonyNumbersRoutingAll", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/numbers/routing/all"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephony.PostTelephonyNumbersRoutingAll(ctx, c, &telephony.DisasterRecoveryAllRoutingRequest{})
		if err != nil {
			t.Fatalf("PostTelephonyNumbersRoutingAll failed: %v", err)
		}
	})
	t.Run("PostTelephonyNumbersRoutingReset", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/numbers/routing/reset"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephony.PostTelephonyNumbersRoutingReset(ctx, c, &telephony.NumberRoutingResetOrganizationRequest{})
		if err != nil {
			t.Fatalf("PostTelephonyNumbersRoutingReset failed: %v", err)
		}
	})
	t.Run("PostTelephonyOrganizationLink", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/organization/link"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephony.PostTelephonyOrganizationLink(ctx, c, &telephony.CreateOrganizationLink{})
		if err != nil {
			t.Fatalf("PostTelephonyOrganizationLink failed: %v", err)
		}
	})
	t.Run("PostTelephonyPrefixesBulk", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/prefixes/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephony.PostTelephonyPrefixesBulk(ctx, c, &telephony.BulkPrefixesRequest{})
		if err != nil {
			t.Fatalf("PostTelephonyPrefixesBulk failed: %v", err)
		}
	})
	t.Run("PostTelephonySiptracesDownload", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/siptraces/download"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephony.PostTelephonySiptracesDownload(ctx, c, &telephony.SIPSearchPublicRequest{})
		if err != nil {
			t.Fatalf("PostTelephonySiptracesDownload failed: %v", err)
		}
	})
	t.Run("PutTelephonyAgentGreetings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/telephony/agents/test-id/greetings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephony.PutTelephonyAgentGreetings(ctx, c, "test-id", &telephony.AgentGreeting{})
		if err != nil {
			t.Fatalf("PutTelephonyAgentGreetings failed: %v", err)
		}
	})
	t.Run("PutTelephonyAgentsGreetingsMe", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/telephony/agents/greetings/me"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephony.PutTelephonyAgentsGreetingsMe(ctx, c, &telephony.SelfAgentGreeting{})
		if err != nil {
			t.Fatalf("PutTelephonyAgentsGreetingsMe failed: %v", err)
		}
	})
	t.Run("PutTelephonySettings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/telephony/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephony.PutTelephonySettings(ctx, c, &telephony.TelephonySettings{})
		if err != nil {
			t.Fatalf("PutTelephonySettings failed: %v", err)
		}
	})
}
