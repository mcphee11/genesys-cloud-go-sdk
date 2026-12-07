package outbound_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/outbound"
)

func TestOutboundEndpoints(t *testing.T) {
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

	t.Run("DeleteOutboundAttemptlimit", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/attemptlimits/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundAttemptlimit(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundAttemptlimit failed: %v", err)
		}
	})
	t.Run("DeleteOutboundCallabletimeset", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/callabletimesets/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundCallabletimeset(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundCallabletimeset failed: %v", err)
		}
	})
	t.Run("DeleteOutboundCallanalysisresponseset", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/callanalysisresponsesets/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundCallanalysisresponseset(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundCallanalysisresponseset failed: %v", err)
		}
	})
	t.Run("DeleteOutboundCampaign", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/campaigns/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.DeleteOutboundCampaign(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundCampaign failed: %v", err)
		}
	})
	t.Run("DeleteOutboundCampaignProgress", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/campaigns/test-id/progress"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundCampaignProgress(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundCampaignProgress failed: %v", err)
		}
	})
	t.Run("DeleteOutboundCampaignrule", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/campaignrules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundCampaignrule(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundCampaignrule failed: %v", err)
		}
	})
	t.Run("DeleteOutboundContactlist", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/contactlists/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundContactlist(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundContactlist failed: %v", err)
		}
	})
	t.Run("DeleteOutboundContactlistContact", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/contactlists/test-id/contacts/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundContactlistContact(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundContactlistContact failed: %v", err)
		}
	})
	t.Run("DeleteOutboundContactlistContacts", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/contactlists/test-id/contacts"
		wantQuery = map[string]string{"contactIds": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundContactlistContacts(ctx, c, "test-id", []string{"val"})
		if err != nil {
			t.Fatalf("DeleteOutboundContactlistContacts failed: %v", err)
		}
	})
	t.Run("DeleteOutboundContactlistfilter", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/contactlistfilters/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundContactlistfilter(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundContactlistfilter failed: %v", err)
		}
	})
	t.Run("DeleteOutboundContactlists", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/contactlists"
		wantQuery = map[string]string{"id": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundContactlists(ctx, c, []string{"val"})
		if err != nil {
			t.Fatalf("DeleteOutboundContactlists failed: %v", err)
		}
	})
	t.Run("DeleteOutboundContactlisttemplate", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/contactlisttemplates/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundContactlisttemplate(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundContactlisttemplate failed: %v", err)
		}
	})
	t.Run("DeleteOutboundContactlisttemplates", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/contactlisttemplates"
		wantQuery = map[string]string{"id": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundContactlisttemplates(ctx, c, []string{"val"})
		if err != nil {
			t.Fatalf("DeleteOutboundContactlisttemplates failed: %v", err)
		}
	})
	t.Run("DeleteOutboundDigitalruleset", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/digitalrulesets/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundDigitalruleset(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundDigitalruleset failed: %v", err)
		}
	})
	t.Run("DeleteOutboundDnclist", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/dnclists/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundDnclist(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundDnclist failed: %v", err)
		}
	})
	t.Run("DeleteOutboundDnclistCustomexclusioncolumns", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/dnclists/test-id/customexclusioncolumns"
		wantQuery = map[string]string{"expiredOnly": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundDnclistCustomexclusioncolumns(ctx, c, "test-id", &outbound.DeleteOutboundDnclistCustomexclusioncolumnsOptions{ExpiredOnly: client.Ptr(true)})
		if err != nil {
			t.Fatalf("DeleteOutboundDnclistCustomexclusioncolumns failed: %v", err)
		}
	})
	t.Run("DeleteOutboundDnclistEmailaddresses", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/dnclists/test-id/emailaddresses"
		wantQuery = map[string]string{"expiredOnly": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundDnclistEmailaddresses(ctx, c, "test-id", &outbound.DeleteOutboundDnclistEmailaddressesOptions{ExpiredOnly: client.Ptr(true)})
		if err != nil {
			t.Fatalf("DeleteOutboundDnclistEmailaddresses failed: %v", err)
		}
	})
	t.Run("DeleteOutboundDnclistPhonenumbers", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/dnclists/test-id/phonenumbers"
		wantQuery = map[string]string{"expiredOnly": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundDnclistPhonenumbers(ctx, c, "test-id", &outbound.DeleteOutboundDnclistPhonenumbersOptions{ExpiredOnly: client.Ptr(true)})
		if err != nil {
			t.Fatalf("DeleteOutboundDnclistPhonenumbers failed: %v", err)
		}
	})
	t.Run("DeleteOutboundDnclistWhatsappnumbers", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/dnclists/test-id/whatsappnumbers"
		wantQuery = map[string]string{"expiredOnly": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundDnclistWhatsappnumbers(ctx, c, "test-id", &outbound.DeleteOutboundDnclistWhatsappnumbersOptions{ExpiredOnly: client.Ptr(true)})
		if err != nil {
			t.Fatalf("DeleteOutboundDnclistWhatsappnumbers failed: %v", err)
		}
	})
	t.Run("DeleteOutboundFilespecificationtemplate", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/filespecificationtemplates/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundFilespecificationtemplate(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundFilespecificationtemplate failed: %v", err)
		}
	})
	t.Run("DeleteOutboundFilespecificationtemplatesBulk", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/filespecificationtemplates/bulk"
		wantQuery = map[string]string{"id": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundFilespecificationtemplatesBulk(ctx, c, []string{"val"})
		if err != nil {
			t.Fatalf("DeleteOutboundFilespecificationtemplatesBulk failed: %v", err)
		}
	})
	t.Run("DeleteOutboundImporttemplate", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/importtemplates/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundImporttemplate(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundImporttemplate failed: %v", err)
		}
	})
	t.Run("DeleteOutboundImporttemplates", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/importtemplates"
		wantQuery = map[string]string{"id": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundImporttemplates(ctx, c, []string{"val"})
		if err != nil {
			t.Fatalf("DeleteOutboundImporttemplates failed: %v", err)
		}
	})
	t.Run("DeleteOutboundMessagingcampaign", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/messagingcampaigns/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.DeleteOutboundMessagingcampaign(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundMessagingcampaign failed: %v", err)
		}
	})
	t.Run("DeleteOutboundMessagingcampaignProgress", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/messagingcampaigns/test-id/progress"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundMessagingcampaignProgress(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundMessagingcampaignProgress failed: %v", err)
		}
	})
	t.Run("DeleteOutboundRuleset", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/rulesets/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundRuleset(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundRuleset failed: %v", err)
		}
	})
	t.Run("DeleteOutboundSchedulesCampaign", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/schedules/campaigns/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundSchedulesCampaign(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundSchedulesCampaign failed: %v", err)
		}
	})
	t.Run("DeleteOutboundSchedulesEmailcampaign", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/schedules/emailcampaigns/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundSchedulesEmailcampaign(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundSchedulesEmailcampaign failed: %v", err)
		}
	})
	t.Run("DeleteOutboundSchedulesMessagingcampaign", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/schedules/messagingcampaigns/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundSchedulesMessagingcampaign(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundSchedulesMessagingcampaign failed: %v", err)
		}
	})
	t.Run("DeleteOutboundSchedulesSequence", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/schedules/sequences/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundSchedulesSequence(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundSchedulesSequence failed: %v", err)
		}
	})
	t.Run("DeleteOutboundSchedulesWhatsappcampaign", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/schedules/whatsappcampaigns/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundSchedulesWhatsappcampaign(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundSchedulesWhatsappcampaign failed: %v", err)
		}
	})
	t.Run("DeleteOutboundSequence", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/outbound/sequences/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.DeleteOutboundSequence(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOutboundSequence failed: %v", err)
		}
	})
	t.Run("GetOutboundAttemptlimit", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/attemptlimits/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundAttemptlimit(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundAttemptlimit failed: %v", err)
		}
	})
	t.Run("GetOutboundAttemptlimits", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/attemptlimits"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundAttemptlimits(ctx, c, &outbound.GetOutboundAttemptlimitsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOutboundAttemptlimits failed: %v", err)
		}
	})
	t.Run("GetOutboundCallabletimeset", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/callabletimesets/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundCallabletimeset(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundCallabletimeset failed: %v", err)
		}
	})
	t.Run("GetOutboundCallabletimesets", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/callabletimesets"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundCallabletimesets(ctx, c, &outbound.GetOutboundCallabletimesetsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOutboundCallabletimesets failed: %v", err)
		}
	})
	t.Run("GetOutboundCallanalysisresponseset", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/callanalysisresponsesets/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundCallanalysisresponseset(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundCallanalysisresponseset failed: %v", err)
		}
	})
	t.Run("GetOutboundCallanalysisresponsesets", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/callanalysisresponsesets"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundCallanalysisresponsesets(ctx, c, &outbound.GetOutboundCallanalysisresponsesetsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOutboundCallanalysisresponsesets failed: %v", err)
		}
	})
	t.Run("GetOutboundCampaign", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/campaigns/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundCampaign(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundCampaign failed: %v", err)
		}
	})
	t.Run("GetOutboundCampaignAgentownedmappingpreviewResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/campaigns/test-id/agentownedmappingpreview/results"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundCampaignAgentownedmappingpreviewResults(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundCampaignAgentownedmappingpreviewResults failed: %v", err)
		}
	})
	t.Run("GetOutboundCampaignDiagnostics", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/campaigns/test-id/diagnostics"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundCampaignDiagnostics(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundCampaignDiagnostics failed: %v", err)
		}
	})
	t.Run("GetOutboundCampaignInteractions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/campaigns/test-id/interactions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundCampaignInteractions(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundCampaignInteractions failed: %v", err)
		}
	})
	t.Run("GetOutboundCampaignLinedistribution", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/campaigns/test-id/linedistribution"
		wantQuery = map[string]string{"includeOnlyActiveCampaigns": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundCampaignLinedistribution(ctx, c, "test-id", &outbound.GetOutboundCampaignLinedistributionOptions{IncludeOnlyActiveCampaigns: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetOutboundCampaignLinedistribution failed: %v", err)
		}
	})
	t.Run("GetOutboundCampaignProgress", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/campaigns/test-id/progress"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundCampaignProgress(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundCampaignProgress failed: %v", err)
		}
	})
	t.Run("GetOutboundCampaignSkillcombinations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/campaigns/test-id/skillcombinations"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundCampaignSkillcombinations(ctx, c, "test-id", &outbound.GetOutboundCampaignSkillcombinationsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOutboundCampaignSkillcombinations failed: %v", err)
		}
	})
	t.Run("GetOutboundCampaignStats", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/campaigns/test-id/stats"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundCampaignStats(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundCampaignStats failed: %v", err)
		}
	})
	t.Run("GetOutboundCampaignrule", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/campaignrules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundCampaignrule(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundCampaignrule failed: %v", err)
		}
	})
	t.Run("GetOutboundCampaignrules", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/campaignrules"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundCampaignrules(ctx, c, &outbound.GetOutboundCampaignrulesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOutboundCampaignrules failed: %v", err)
		}
	})
	t.Run("GetOutboundCampaigns", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/campaigns"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundCampaigns(ctx, c, &outbound.GetOutboundCampaignsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOutboundCampaigns failed: %v", err)
		}
	})
	t.Run("GetOutboundCampaignsAll", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/campaigns/all"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundCampaignsAll(ctx, c, &outbound.GetOutboundCampaignsAllOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOutboundCampaignsAll failed: %v", err)
		}
	})
	t.Run("GetOutboundCampaignsAllDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/campaigns/all/divisionviews"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundCampaignsAllDivisionviews(ctx, c, &outbound.GetOutboundCampaignsAllDivisionviewsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOutboundCampaignsAllDivisionviews failed: %v", err)
		}
	})
	t.Run("GetOutboundCampaignsDivisionview", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/campaigns/divisionviews/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundCampaignsDivisionview(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundCampaignsDivisionview failed: %v", err)
		}
	})
	t.Run("GetOutboundCampaignsDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/campaigns/divisionviews"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundCampaignsDivisionviews(ctx, c, &outbound.GetOutboundCampaignsDivisionviewsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOutboundCampaignsDivisionviews failed: %v", err)
		}
	})
	t.Run("GetOutboundContactlist", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/contactlists/test-id"
		wantQuery = map[string]string{"includeImportStatus": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundContactlist(ctx, c, "test-id", &outbound.GetOutboundContactlistOptions{IncludeImportStatus: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetOutboundContactlist failed: %v", err)
		}
	})
	t.Run("GetOutboundContactlistContact", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/contactlists/test-id/contacts/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundContactlistContact(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetOutboundContactlistContact failed: %v", err)
		}
	})
	t.Run("GetOutboundContactlistContactsBulkJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/contactlists/test-id/contacts/bulk/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundContactlistContactsBulkJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetOutboundContactlistContactsBulkJob failed: %v", err)
		}
	})
	t.Run("GetOutboundContactlistContactsBulkJobs", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/contactlists/test-id/contacts/bulk/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundContactlistContactsBulkJobs(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundContactlistContactsBulkJobs failed: %v", err)
		}
	})
	t.Run("GetOutboundContactlistExport", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/contactlists/test-id/export"
		wantQuery = map[string]string{"download": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundContactlistExport(ctx, c, "test-id", &outbound.GetOutboundContactlistExportOptions{Download: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetOutboundContactlistExport failed: %v", err)
		}
	})
	t.Run("GetOutboundContactlistImportstatus", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/contactlists/test-id/importstatus"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundContactlistImportstatus(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundContactlistImportstatus failed: %v", err)
		}
	})
	t.Run("GetOutboundContactlistTimezonemappingpreview", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/contactlists/test-id/timezonemappingpreview"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundContactlistTimezonemappingpreview(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundContactlistTimezonemappingpreview failed: %v", err)
		}
	})
	t.Run("GetOutboundContactlistfilter", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/contactlistfilters/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundContactlistfilter(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundContactlistfilter failed: %v", err)
		}
	})
	t.Run("GetOutboundContactlistfilters", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/contactlistfilters"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundContactlistfilters(ctx, c, &outbound.GetOutboundContactlistfiltersOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOutboundContactlistfilters failed: %v", err)
		}
	})
	t.Run("GetOutboundContactlists", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/contactlists"
		wantQuery = map[string]string{"includeImportStatus": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundContactlists(ctx, c, &outbound.GetOutboundContactlistsOptions{IncludeImportStatus: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetOutboundContactlists failed: %v", err)
		}
	})
	t.Run("GetOutboundContactlistsDivisionview", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/contactlists/divisionviews/test-id"
		wantQuery = map[string]string{"includeImportStatus": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundContactlistsDivisionview(ctx, c, "test-id", &outbound.GetOutboundContactlistsDivisionviewOptions{IncludeImportStatus: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetOutboundContactlistsDivisionview failed: %v", err)
		}
	})
	t.Run("GetOutboundContactlistsDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/contactlists/divisionviews"
		wantQuery = map[string]string{"includeImportStatus": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundContactlistsDivisionviews(ctx, c, &outbound.GetOutboundContactlistsDivisionviewsOptions{IncludeImportStatus: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetOutboundContactlistsDivisionviews failed: %v", err)
		}
	})
	t.Run("GetOutboundContactlisttemplate", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/contactlisttemplates/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundContactlisttemplate(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundContactlisttemplate failed: %v", err)
		}
	})
	t.Run("GetOutboundContactlisttemplates", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/contactlisttemplates"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundContactlisttemplates(ctx, c, &outbound.GetOutboundContactlisttemplatesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOutboundContactlisttemplates failed: %v", err)
		}
	})
	t.Run("GetOutboundDiagnosticsCampaignSummary", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/diagnostics/campaigns/test-id/summary"
		wantQuery = map[string]string{"end": "test", "start": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundDiagnosticsCampaignSummary(ctx, c, "test-id", "test", "test")
		if err != nil {
			t.Fatalf("GetOutboundDiagnosticsCampaignSummary failed: %v", err)
		}
	})
	t.Run("GetOutboundDigitalruleset", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/digitalrulesets/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundDigitalruleset(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundDigitalruleset failed: %v", err)
		}
	})
	t.Run("GetOutboundDigitalrulesets", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/digitalrulesets"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundDigitalrulesets(ctx, c, &outbound.GetOutboundDigitalrulesetsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOutboundDigitalrulesets failed: %v", err)
		}
	})
	t.Run("GetOutboundDnclist", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/dnclists/test-id"
		wantQuery = map[string]string{"includeImportStatus": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundDnclist(ctx, c, "test-id", &outbound.GetOutboundDnclistOptions{IncludeImportStatus: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetOutboundDnclist failed: %v", err)
		}
	})
	t.Run("GetOutboundDnclistExport", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/dnclists/test-id/export"
		wantQuery = map[string]string{"download": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundDnclistExport(ctx, c, "test-id", &outbound.GetOutboundDnclistExportOptions{Download: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetOutboundDnclistExport failed: %v", err)
		}
	})
	t.Run("GetOutboundDnclistImportstatus", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/dnclists/test-id/importstatus"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundDnclistImportstatus(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundDnclistImportstatus failed: %v", err)
		}
	})
	t.Run("GetOutboundDnclists", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/dnclists"
		wantQuery = map[string]string{"includeImportStatus": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundDnclists(ctx, c, &outbound.GetOutboundDnclistsOptions{IncludeImportStatus: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetOutboundDnclists failed: %v", err)
		}
	})
	t.Run("GetOutboundDnclistsDivisionview", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/dnclists/divisionviews/test-id"
		wantQuery = map[string]string{"includeImportStatus": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundDnclistsDivisionview(ctx, c, "test-id", &outbound.GetOutboundDnclistsDivisionviewOptions{IncludeImportStatus: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetOutboundDnclistsDivisionview failed: %v", err)
		}
	})
	t.Run("GetOutboundDnclistsDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/dnclists/divisionviews"
		wantQuery = map[string]string{"includeImportStatus": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundDnclistsDivisionviews(ctx, c, &outbound.GetOutboundDnclistsDivisionviewsOptions{IncludeImportStatus: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetOutboundDnclistsDivisionviews failed: %v", err)
		}
	})
	t.Run("GetOutboundEvent", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/events/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundEvent(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundEvent failed: %v", err)
		}
	})
	t.Run("GetOutboundEvents", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/events"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundEvents(ctx, c, &outbound.GetOutboundEventsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOutboundEvents failed: %v", err)
		}
	})
	t.Run("GetOutboundFilespecificationtemplate", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/filespecificationtemplates/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundFilespecificationtemplate(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundFilespecificationtemplate failed: %v", err)
		}
	})
	t.Run("GetOutboundFilespecificationtemplates", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/filespecificationtemplates"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundFilespecificationtemplates(ctx, c, &outbound.GetOutboundFilespecificationtemplatesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOutboundFilespecificationtemplates failed: %v", err)
		}
	})
	t.Run("GetOutboundImporttemplate", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/importtemplates/test-id"
		wantQuery = map[string]string{"includeImportStatus": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundImporttemplate(ctx, c, "test-id", &outbound.GetOutboundImporttemplateOptions{IncludeImportStatus: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetOutboundImporttemplate failed: %v", err)
		}
	})
	t.Run("GetOutboundImporttemplateImportstatus", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/importtemplates/test-id/importstatus"
		wantQuery = map[string]string{"listNamePrefix": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundImporttemplateImportstatus(ctx, c, "test-id", &outbound.GetOutboundImporttemplateImportstatusOptions{ListNamePrefix: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetOutboundImporttemplateImportstatus failed: %v", err)
		}
	})
	t.Run("GetOutboundImporttemplates", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/importtemplates"
		wantQuery = map[string]string{"includeImportStatus": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundImporttemplates(ctx, c, &outbound.GetOutboundImporttemplatesOptions{IncludeImportStatus: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetOutboundImporttemplates failed: %v", err)
		}
	})
	t.Run("GetOutboundMessagingcampaign", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/messagingcampaigns/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundMessagingcampaign(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundMessagingcampaign failed: %v", err)
		}
	})
	t.Run("GetOutboundMessagingcampaignDiagnostics", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/messagingcampaigns/test-id/diagnostics"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundMessagingcampaignDiagnostics(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundMessagingcampaignDiagnostics failed: %v", err)
		}
	})
	t.Run("GetOutboundMessagingcampaignProgress", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/messagingcampaigns/test-id/progress"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundMessagingcampaignProgress(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundMessagingcampaignProgress failed: %v", err)
		}
	})
	t.Run("GetOutboundMessagingcampaigns", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/messagingcampaigns"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundMessagingcampaigns(ctx, c, &outbound.GetOutboundMessagingcampaignsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOutboundMessagingcampaigns failed: %v", err)
		}
	})
	t.Run("GetOutboundMessagingcampaignsDivisionview", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/messagingcampaigns/divisionviews/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundMessagingcampaignsDivisionview(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundMessagingcampaignsDivisionview failed: %v", err)
		}
	})
	t.Run("GetOutboundMessagingcampaignsDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/messagingcampaigns/divisionviews"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundMessagingcampaignsDivisionviews(ctx, c, &outbound.GetOutboundMessagingcampaignsDivisionviewsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOutboundMessagingcampaignsDivisionviews failed: %v", err)
		}
	})
	t.Run("GetOutboundRuleset", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/rulesets/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundRuleset(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundRuleset failed: %v", err)
		}
	})
	t.Run("GetOutboundRulesets", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/rulesets"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundRulesets(ctx, c, &outbound.GetOutboundRulesetsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOutboundRulesets failed: %v", err)
		}
	})
	t.Run("GetOutboundSchedulesCampaign", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/schedules/campaigns/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundSchedulesCampaign(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundSchedulesCampaign failed: %v", err)
		}
	})
	t.Run("GetOutboundSchedulesCampaigns", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/schedules/campaigns"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := outbound.GetOutboundSchedulesCampaigns(ctx, c)
		if err != nil {
			t.Fatalf("GetOutboundSchedulesCampaigns failed: %v", err)
		}
	})
	t.Run("GetOutboundSchedulesEmailcampaign", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/schedules/emailcampaigns/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundSchedulesEmailcampaign(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundSchedulesEmailcampaign failed: %v", err)
		}
	})
	t.Run("GetOutboundSchedulesEmailcampaigns", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/schedules/emailcampaigns"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundSchedulesEmailcampaigns(ctx, c)
		if err != nil {
			t.Fatalf("GetOutboundSchedulesEmailcampaigns failed: %v", err)
		}
	})
	t.Run("GetOutboundSchedulesMessagingcampaign", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/schedules/messagingcampaigns/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundSchedulesMessagingcampaign(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundSchedulesMessagingcampaign failed: %v", err)
		}
	})
	t.Run("GetOutboundSchedulesMessagingcampaigns", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/schedules/messagingcampaigns"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundSchedulesMessagingcampaigns(ctx, c)
		if err != nil {
			t.Fatalf("GetOutboundSchedulesMessagingcampaigns failed: %v", err)
		}
	})
	t.Run("GetOutboundSchedulesSequence", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/schedules/sequences/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundSchedulesSequence(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundSchedulesSequence failed: %v", err)
		}
	})
	t.Run("GetOutboundSchedulesSequences", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/schedules/sequences"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := outbound.GetOutboundSchedulesSequences(ctx, c)
		if err != nil {
			t.Fatalf("GetOutboundSchedulesSequences failed: %v", err)
		}
	})
	t.Run("GetOutboundSchedulesWhatsappcampaign", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/schedules/whatsappcampaigns/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundSchedulesWhatsappcampaign(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundSchedulesWhatsappcampaign failed: %v", err)
		}
	})
	t.Run("GetOutboundSchedulesWhatsappcampaigns", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/schedules/whatsappcampaigns"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundSchedulesWhatsappcampaigns(ctx, c)
		if err != nil {
			t.Fatalf("GetOutboundSchedulesWhatsappcampaigns failed: %v", err)
		}
	})
	t.Run("GetOutboundSequence", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/sequences/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundSequence(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOutboundSequence failed: %v", err)
		}
	})
	t.Run("GetOutboundSequences", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/sequences"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundSequences(ctx, c, &outbound.GetOutboundSequencesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOutboundSequences failed: %v", err)
		}
	})
	t.Run("GetOutboundSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetOutboundSettings failed: %v", err)
		}
	})
	t.Run("GetOutboundWrapupcodemappings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/outbound/wrapupcodemappings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.GetOutboundWrapupcodemappings(ctx, c)
		if err != nil {
			t.Fatalf("GetOutboundWrapupcodemappings failed: %v", err)
		}
	})
	t.Run("PatchOutboundCampaign", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/outbound/campaigns/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.PatchOutboundCampaign(ctx, c, "test-id", &outbound.CampaignPatchRequest{})
		if err != nil {
			t.Fatalf("PatchOutboundCampaign failed: %v", err)
		}
	})
	t.Run("PatchOutboundDnclistCustomexclusioncolumns", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/outbound/dnclists/test-id/customexclusioncolumns"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.PatchOutboundDnclistCustomexclusioncolumns(ctx, c, "test-id", &outbound.DncPatchCustomExclusionColumnsRequest{})
		if err != nil {
			t.Fatalf("PatchOutboundDnclistCustomexclusioncolumns failed: %v", err)
		}
	})
	t.Run("PatchOutboundDnclistEmailaddresses", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/outbound/dnclists/test-id/emailaddresses"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.PatchOutboundDnclistEmailaddresses(ctx, c, "test-id", &outbound.DncPatchEmailsRequest{})
		if err != nil {
			t.Fatalf("PatchOutboundDnclistEmailaddresses failed: %v", err)
		}
	})
	t.Run("PatchOutboundDnclistPhonenumbers", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/outbound/dnclists/test-id/phonenumbers"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.PatchOutboundDnclistPhonenumbers(ctx, c, "test-id", &outbound.DncPatchPhoneNumbersRequest{})
		if err != nil {
			t.Fatalf("PatchOutboundDnclistPhonenumbers failed: %v", err)
		}
	})
	t.Run("PatchOutboundDnclistWhatsappnumbers", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/outbound/dnclists/test-id/whatsappnumbers"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.PatchOutboundDnclistWhatsappnumbers(ctx, c, "test-id", &outbound.DncPatchWhatsAppNumbersRequest{})
		if err != nil {
			t.Fatalf("PatchOutboundDnclistWhatsappnumbers failed: %v", err)
		}
	})
	t.Run("PatchOutboundSettings", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/outbound/settings"
		wantQuery = map[string]string{"useMaxCallsPerAgentDecimal": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.PatchOutboundSettings(ctx, c, &outbound.OutboundSettings{}, &outbound.PatchOutboundSettingsOptions{UseMaxCallsPerAgentDecimal: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PatchOutboundSettings failed: %v", err)
		}
	})
	t.Run("PostOutboundAttemptlimits", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/attemptlimits"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundAttemptlimits(ctx, c, &outbound.AttemptLimits{})
		if err != nil {
			t.Fatalf("PostOutboundAttemptlimits failed: %v", err)
		}
	})
	t.Run("PostOutboundCallabletimesets", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/callabletimesets"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundCallabletimesets(ctx, c, &outbound.CallableTimeSet{})
		if err != nil {
			t.Fatalf("PostOutboundCallabletimesets failed: %v", err)
		}
	})
	t.Run("PostOutboundCallanalysisresponsesets", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/callanalysisresponsesets"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundCallanalysisresponsesets(ctx, c, &outbound.ResponseSet{})
		if err != nil {
			t.Fatalf("PostOutboundCallanalysisresponsesets failed: %v", err)
		}
	})
	t.Run("PostOutboundCampaignAgentownedmappingpreview", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/campaigns/test-id/agentownedmappingpreview"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundCampaignAgentownedmappingpreview(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostOutboundCampaignAgentownedmappingpreview failed: %v", err)
		}
	})
	t.Run("PostOutboundCampaignCallbackSchedule", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/campaigns/test-id/callback/schedule"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundCampaignCallbackSchedule(ctx, c, "test-id", &outbound.ContactCallbackRequest{})
		if err != nil {
			t.Fatalf("PostOutboundCampaignCallbackSchedule failed: %v", err)
		}
	})
	t.Run("PostOutboundCampaignStart", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/campaigns/test-id/start"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.PostOutboundCampaignStart(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostOutboundCampaignStart failed: %v", err)
		}
	})
	t.Run("PostOutboundCampaignStop", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/campaigns/test-id/stop"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.PostOutboundCampaignStop(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostOutboundCampaignStop failed: %v", err)
		}
	})
	t.Run("PostOutboundCampaignrules", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/campaignrules"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundCampaignrules(ctx, c, &outbound.CampaignRule{})
		if err != nil {
			t.Fatalf("PostOutboundCampaignrules failed: %v", err)
		}
	})
	t.Run("PostOutboundCampaigns", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/campaigns"
		wantQuery = map[string]string{"useMaxCallsPerAgentDecimal": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundCampaigns(ctx, c, &outbound.Campaign{}, &outbound.PostOutboundCampaignsOptions{UseMaxCallsPerAgentDecimal: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostOutboundCampaigns failed: %v", err)
		}
	})
	t.Run("PostOutboundCampaignsPerformanceQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/campaigns/performance/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundCampaignsPerformanceQuery(ctx, c, []string{"test"})
		if err != nil {
			t.Fatalf("PostOutboundCampaignsPerformanceQuery failed: %v", err)
		}
	})
	t.Run("PostOutboundCampaignsProgress", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/campaigns/progress"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := outbound.PostOutboundCampaignsProgress(ctx, c, []string{"test"})
		if err != nil {
			t.Fatalf("PostOutboundCampaignsProgress failed: %v", err)
		}
	})
	t.Run("PostOutboundContactlistClear", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/contactlists/test-id/clear"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.PostOutboundContactlistClear(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostOutboundContactlistClear failed: %v", err)
		}
	})
	t.Run("PostOutboundContactlistContacts", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/contactlists/test-id/contacts"
		wantQuery = map[string]string{"priority": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := outbound.PostOutboundContactlistContacts(ctx, c, "test-id", []*outbound.WritableDialerContact{{}}, &outbound.PostOutboundContactlistContactsOptions{Priority: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostOutboundContactlistContacts failed: %v", err)
		}
	})
	t.Run("PostOutboundContactlistContactsBulk", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/contactlists/test-id/contacts/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := outbound.PostOutboundContactlistContactsBulk(ctx, c, "test-id", []string{"test"})
		if err != nil {
			t.Fatalf("PostOutboundContactlistContactsBulk failed: %v", err)
		}
	})
	t.Run("PostOutboundContactlistContactsBulkRemove", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/contactlists/test-id/contacts/bulk/remove"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundContactlistContactsBulkRemove(ctx, c, "test-id", &outbound.ContactBulkSearchParameters{})
		if err != nil {
			t.Fatalf("PostOutboundContactlistContactsBulkRemove failed: %v", err)
		}
	})
	t.Run("PostOutboundContactlistContactsBulkUpdate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/contactlists/test-id/contacts/bulk/update"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundContactlistContactsBulkUpdate(ctx, c, "test-id", &outbound.ContactBulkEditRequest{})
		if err != nil {
			t.Fatalf("PostOutboundContactlistContactsBulkUpdate failed: %v", err)
		}
	})
	t.Run("PostOutboundContactlistContactsSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/contactlists/test-id/contacts/search"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundContactlistContactsSearch(ctx, c, "test-id", &outbound.ContactListingRequest{})
		if err != nil {
			t.Fatalf("PostOutboundContactlistContactsSearch failed: %v", err)
		}
	})
	t.Run("PostOutboundContactlistExport", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/contactlists/test-id/export"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundContactlistExport(ctx, c, "test-id", &outbound.ContactsExportRequest{})
		if err != nil {
			t.Fatalf("PostOutboundContactlistExport failed: %v", err)
		}
	})
	t.Run("PostOutboundContactlistfilters", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/contactlistfilters"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundContactlistfilters(ctx, c, &outbound.ContactListFilter{})
		if err != nil {
			t.Fatalf("PostOutboundContactlistfilters failed: %v", err)
		}
	})
	t.Run("PostOutboundContactlistfiltersBulkRetrieve", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/contactlistfilters/bulk/retrieve"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundContactlistfiltersBulkRetrieve(ctx, c, &outbound.ContactListFilterBulkRetrieveBody{})
		if err != nil {
			t.Fatalf("PostOutboundContactlistfiltersBulkRetrieve failed: %v", err)
		}
	})
	t.Run("PostOutboundContactlistfiltersPreview", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/contactlistfilters/preview"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundContactlistfiltersPreview(ctx, c, &outbound.ContactListFilter{})
		if err != nil {
			t.Fatalf("PostOutboundContactlistfiltersPreview failed: %v", err)
		}
	})
	t.Run("PostOutboundContactlists", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/contactlists"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundContactlists(ctx, c, &outbound.ContactList{})
		if err != nil {
			t.Fatalf("PostOutboundContactlists failed: %v", err)
		}
	})
	t.Run("PostOutboundContactlistsBulkUpdate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/contactlists/bulk/update"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundContactlistsBulkUpdate(ctx, c, &outbound.ContactListsBulkEditRequest{})
		if err != nil {
			t.Fatalf("PostOutboundContactlistsBulkUpdate failed: %v", err)
		}
	})
	t.Run("PostOutboundContactlistsUploads", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/contactlists/uploads"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundContactlistsUploads(ctx, c, &outbound.ContactListUploadUrlRequest{})
		if err != nil {
			t.Fatalf("PostOutboundContactlistsUploads failed: %v", err)
		}
	})
	t.Run("PostOutboundContactlisttemplates", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/contactlisttemplates"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundContactlisttemplates(ctx, c, &outbound.ContactListTemplate{})
		if err != nil {
			t.Fatalf("PostOutboundContactlisttemplates failed: %v", err)
		}
	})
	t.Run("PostOutboundContactlisttemplatesBulkAdd", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/contactlisttemplates/bulk/add"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundContactlisttemplatesBulkAdd(ctx, c, []*outbound.ContactListTemplate{{}})
		if err != nil {
			t.Fatalf("PostOutboundContactlisttemplatesBulkAdd failed: %v", err)
		}
	})
	t.Run("PostOutboundContactlisttemplatesBulkRetrieve", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/contactlisttemplates/bulk/retrieve"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundContactlisttemplatesBulkRetrieve(ctx, c, &outbound.ContactListTemplateBulkRetrieveBody{})
		if err != nil {
			t.Fatalf("PostOutboundContactlisttemplatesBulkRetrieve failed: %v", err)
		}
	})
	t.Run("PostOutboundConversationDnc", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/conversations/test-id/dnc"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.PostOutboundConversationDnc(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostOutboundConversationDnc failed: %v", err)
		}
	})
	t.Run("PostOutboundDigitalrulesets", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/digitalrulesets"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundDigitalrulesets(ctx, c, &outbound.DigitalRuleSet{})
		if err != nil {
			t.Fatalf("PostOutboundDigitalrulesets failed: %v", err)
		}
	})
	t.Run("PostOutboundDnclistEmailaddresses", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/dnclists/test-id/emailaddresses"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.PostOutboundDnclistEmailaddresses(ctx, c, "test-id", []string{"test"})
		if err != nil {
			t.Fatalf("PostOutboundDnclistEmailaddresses failed: %v", err)
		}
	})
	t.Run("PostOutboundDnclistExport", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/dnclists/test-id/export"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundDnclistExport(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostOutboundDnclistExport failed: %v", err)
		}
	})
	t.Run("PostOutboundDnclistPhonenumbers", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/dnclists/test-id/phonenumbers"
		wantQuery = map[string]string{"expirationDateTime": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.PostOutboundDnclistPhonenumbers(ctx, c, "test-id", []string{"test"}, &outbound.PostOutboundDnclistPhonenumbersOptions{ExpirationDateTime: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostOutboundDnclistPhonenumbers failed: %v", err)
		}
	})
	t.Run("PostOutboundDnclists", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/dnclists"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundDnclists(ctx, c, &outbound.DncListCreate{})
		if err != nil {
			t.Fatalf("PostOutboundDnclists failed: %v", err)
		}
	})
	t.Run("PostOutboundDnclistsUploads", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/dnclists/uploads"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundDnclistsUploads(ctx, c, &outbound.DNCListUploadUrlRequest{})
		if err != nil {
			t.Fatalf("PostOutboundDnclistsUploads failed: %v", err)
		}
	})
	t.Run("PostOutboundFilespecificationtemplates", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/filespecificationtemplates"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundFilespecificationtemplates(ctx, c, &outbound.FileSpecificationTemplate{})
		if err != nil {
			t.Fatalf("PostOutboundFilespecificationtemplates failed: %v", err)
		}
	})
	t.Run("PostOutboundImporttemplates", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/importtemplates"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundImporttemplates(ctx, c, &outbound.ImportTemplate{})
		if err != nil {
			t.Fatalf("PostOutboundImporttemplates failed: %v", err)
		}
	})
	t.Run("PostOutboundImporttemplatesBulkAdd", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/importtemplates/bulk/add"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundImporttemplatesBulkAdd(ctx, c, []*outbound.ImportTemplate{{}})
		if err != nil {
			t.Fatalf("PostOutboundImporttemplatesBulkAdd failed: %v", err)
		}
	})
	t.Run("PostOutboundMessagingcampaignStart", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/messagingcampaigns/test-id/start"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.PostOutboundMessagingcampaignStart(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostOutboundMessagingcampaignStart failed: %v", err)
		}
	})
	t.Run("PostOutboundMessagingcampaignStop", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/messagingcampaigns/test-id/stop"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := outbound.PostOutboundMessagingcampaignStop(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostOutboundMessagingcampaignStop failed: %v", err)
		}
	})
	t.Run("PostOutboundMessagingcampaigns", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/messagingcampaigns"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundMessagingcampaigns(ctx, c, &outbound.MessagingCampaign{})
		if err != nil {
			t.Fatalf("PostOutboundMessagingcampaigns failed: %v", err)
		}
	})
	t.Run("PostOutboundMessagingcampaignsProgress", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/messagingcampaigns/progress"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := outbound.PostOutboundMessagingcampaignsProgress(ctx, c, []string{"test"})
		if err != nil {
			t.Fatalf("PostOutboundMessagingcampaignsProgress failed: %v", err)
		}
	})
	t.Run("PostOutboundRulesets", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/rulesets"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundRulesets(ctx, c, &outbound.RuleSet{})
		if err != nil {
			t.Fatalf("PostOutboundRulesets failed: %v", err)
		}
	})
	t.Run("PostOutboundSequences", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/outbound/sequences"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PostOutboundSequences(ctx, c, &outbound.CampaignSequence{})
		if err != nil {
			t.Fatalf("PostOutboundSequences failed: %v", err)
		}
	})
	t.Run("PutOutboundAttemptlimit", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/attemptlimits/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundAttemptlimit(ctx, c, "test-id", &outbound.AttemptLimits{})
		if err != nil {
			t.Fatalf("PutOutboundAttemptlimit failed: %v", err)
		}
	})
	t.Run("PutOutboundCallabletimeset", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/callabletimesets/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundCallabletimeset(ctx, c, "test-id", &outbound.CallableTimeSet{})
		if err != nil {
			t.Fatalf("PutOutboundCallabletimeset failed: %v", err)
		}
	})
	t.Run("PutOutboundCallanalysisresponseset", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/callanalysisresponsesets/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundCallanalysisresponseset(ctx, c, "test-id", &outbound.ResponseSet{})
		if err != nil {
			t.Fatalf("PutOutboundCallanalysisresponseset failed: %v", err)
		}
	})
	t.Run("PutOutboundCampaign", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/campaigns/test-id"
		wantQuery = map[string]string{"useMaxCallsPerAgentDecimal": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundCampaign(ctx, c, "test-id", &outbound.Campaign{}, &outbound.PutOutboundCampaignOptions{UseMaxCallsPerAgentDecimal: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PutOutboundCampaign failed: %v", err)
		}
	})
	t.Run("PutOutboundCampaignAgent", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/campaigns/test-id/agents/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := outbound.PutOutboundCampaignAgent(ctx, c, "test-id", "test-id", &outbound.Agent{})
		if err != nil {
			t.Fatalf("PutOutboundCampaignAgent failed: %v", err)
		}
	})
	t.Run("PutOutboundCampaignrule", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/campaignrules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundCampaignrule(ctx, c, "test-id", &outbound.CampaignRule{})
		if err != nil {
			t.Fatalf("PutOutboundCampaignrule failed: %v", err)
		}
	})
	t.Run("PutOutboundContactlist", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/contactlists/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundContactlist(ctx, c, "test-id", &outbound.ContactList{})
		if err != nil {
			t.Fatalf("PutOutboundContactlist failed: %v", err)
		}
	})
	t.Run("PutOutboundContactlistContact", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/contactlists/test-id/contacts/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundContactlistContact(ctx, c, "test-id", "test-id", &outbound.DialerContact{})
		if err != nil {
			t.Fatalf("PutOutboundContactlistContact failed: %v", err)
		}
	})
	t.Run("PutOutboundContactlistfilter", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/contactlistfilters/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundContactlistfilter(ctx, c, "test-id", &outbound.ContactListFilter{})
		if err != nil {
			t.Fatalf("PutOutboundContactlistfilter failed: %v", err)
		}
	})
	t.Run("PutOutboundContactlisttemplate", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/contactlisttemplates/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundContactlisttemplate(ctx, c, "test-id", &outbound.ContactListTemplate{})
		if err != nil {
			t.Fatalf("PutOutboundContactlisttemplate failed: %v", err)
		}
	})
	t.Run("PutOutboundDigitalruleset", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/digitalrulesets/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundDigitalruleset(ctx, c, "test-id", &outbound.DigitalRuleSet{})
		if err != nil {
			t.Fatalf("PutOutboundDigitalruleset failed: %v", err)
		}
	})
	t.Run("PutOutboundDnclist", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/dnclists/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundDnclist(ctx, c, "test-id", &outbound.DncList{})
		if err != nil {
			t.Fatalf("PutOutboundDnclist failed: %v", err)
		}
	})
	t.Run("PutOutboundFilespecificationtemplate", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/filespecificationtemplates/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundFilespecificationtemplate(ctx, c, "test-id", &outbound.FileSpecificationTemplate{})
		if err != nil {
			t.Fatalf("PutOutboundFilespecificationtemplate failed: %v", err)
		}
	})
	t.Run("PutOutboundImporttemplate", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/importtemplates/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundImporttemplate(ctx, c, "test-id", &outbound.ImportTemplate{})
		if err != nil {
			t.Fatalf("PutOutboundImporttemplate failed: %v", err)
		}
	})
	t.Run("PutOutboundMessagingcampaign", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/messagingcampaigns/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundMessagingcampaign(ctx, c, "test-id", &outbound.MessagingCampaign{})
		if err != nil {
			t.Fatalf("PutOutboundMessagingcampaign failed: %v", err)
		}
	})
	t.Run("PutOutboundRuleset", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/rulesets/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundRuleset(ctx, c, "test-id", &outbound.RuleSet{})
		if err != nil {
			t.Fatalf("PutOutboundRuleset failed: %v", err)
		}
	})
	t.Run("PutOutboundSchedulesCampaign", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/schedules/campaigns/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundSchedulesCampaign(ctx, c, "test-id", &outbound.CampaignSchedule{})
		if err != nil {
			t.Fatalf("PutOutboundSchedulesCampaign failed: %v", err)
		}
	})
	t.Run("PutOutboundSchedulesEmailcampaign", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/schedules/emailcampaigns/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundSchedulesEmailcampaign(ctx, c, "test-id", &outbound.EmailCampaignSchedule{})
		if err != nil {
			t.Fatalf("PutOutboundSchedulesEmailcampaign failed: %v", err)
		}
	})
	t.Run("PutOutboundSchedulesMessagingcampaign", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/schedules/messagingcampaigns/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundSchedulesMessagingcampaign(ctx, c, "test-id", &outbound.MessagingCampaignSchedule{})
		if err != nil {
			t.Fatalf("PutOutboundSchedulesMessagingcampaign failed: %v", err)
		}
	})
	t.Run("PutOutboundSchedulesSequence", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/schedules/sequences/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundSchedulesSequence(ctx, c, "test-id", &outbound.SequenceSchedule{})
		if err != nil {
			t.Fatalf("PutOutboundSchedulesSequence failed: %v", err)
		}
	})
	t.Run("PutOutboundSchedulesWhatsappcampaign", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/schedules/whatsappcampaigns/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundSchedulesWhatsappcampaign(ctx, c, "test-id", &outbound.WhatsAppCampaignSchedule{})
		if err != nil {
			t.Fatalf("PutOutboundSchedulesWhatsappcampaign failed: %v", err)
		}
	})
	t.Run("PutOutboundSequence", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/sequences/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundSequence(ctx, c, "test-id", &outbound.CampaignSequence{})
		if err != nil {
			t.Fatalf("PutOutboundSequence failed: %v", err)
		}
	})
	t.Run("PutOutboundWrapupcodemappings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/outbound/wrapupcodemappings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := outbound.PutOutboundWrapupcodemappings(ctx, c, &outbound.WrapUpCodeMapping{})
		if err != nil {
			t.Fatalf("PutOutboundWrapupcodemappings failed: %v", err)
		}
	})
}
