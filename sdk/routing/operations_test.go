package routing_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/routing"
)

func TestRoutingEndpoints(t *testing.T) {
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

	t.Run("DeleteRoutingAssessment", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/assessments/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingAssessment(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteRoutingAssessment failed: %v", err)
		}
	})
	t.Run("DeleteRoutingDirectroutingbackupSettingsMe", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/directroutingbackup/settings/me"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingDirectroutingbackupSettingsMe(ctx, c)
		if err != nil {
			t.Fatalf("DeleteRoutingDirectroutingbackupSettingsMe failed: %v", err)
		}
	})
	t.Run("DeleteRoutingEmailDomain", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/email/domains/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingEmailDomain(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteRoutingEmailDomain failed: %v", err)
		}
	})
	t.Run("DeleteRoutingEmailDomainRoute", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/email/domains/test-id/routes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.DeleteRoutingEmailDomainRoute(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteRoutingEmailDomainRoute failed: %v", err)
		}
	})
	t.Run("DeleteRoutingEmailOutboundDomain", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/email/outbound/domains/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingEmailOutboundDomain(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteRoutingEmailOutboundDomain failed: %v", err)
		}
	})
	t.Run("DeleteRoutingEmailSettingEmailSettingId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/email/setting/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingEmailSettingEmailSettingId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteRoutingEmailSettingEmailSettingId failed: %v", err)
		}
	})
	t.Run("DeleteRoutingLanguage", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/languages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingLanguage(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteRoutingLanguage failed: %v", err)
		}
	})
	t.Run("DeleteRoutingPredictor", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/predictors/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingPredictor(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteRoutingPredictor failed: %v", err)
		}
	})
	t.Run("DeleteRoutingPredictorsKeyperformanceindicator", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/predictors/keyperformanceindicators/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingPredictorsKeyperformanceindicator(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteRoutingPredictorsKeyperformanceindicator failed: %v", err)
		}
	})
	t.Run("DeleteRoutingQueue", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/queues/test-id"
		wantQuery = map[string]string{"forceDelete": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingQueue(ctx, c, "test-id", &routing.DeleteRoutingQueueOptions{ForceDelete: client.Ptr(true)})
		if err != nil {
			t.Fatalf("DeleteRoutingQueue failed: %v", err)
		}
	})
	t.Run("DeleteRoutingQueueMember", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/queues/test-id/members/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingQueueMember(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteRoutingQueueMember failed: %v", err)
		}
	})
	t.Run("DeleteRoutingQueueUser", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/queues/test-id/users/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingQueueUser(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteRoutingQueueUser failed: %v", err)
		}
	})
	t.Run("DeleteRoutingQueueWrapupcode", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/queues/test-id/wrapupcodes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingQueueWrapupcode(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteRoutingQueueWrapupcode failed: %v", err)
		}
	})
	t.Run("DeleteRoutingSettings", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingSettings(ctx, c)
		if err != nil {
			t.Fatalf("DeleteRoutingSettings failed: %v", err)
		}
	})
	t.Run("DeleteRoutingSkill", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/skills/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingSkill(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteRoutingSkill failed: %v", err)
		}
	})
	t.Run("DeleteRoutingSkillexpression", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/skillexpressions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingSkillexpression(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteRoutingSkillexpression failed: %v", err)
		}
	})
	t.Run("DeleteRoutingSkillexpressions", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/skillexpressions"
		wantQuery = map[string]string{"id": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingSkillexpressions(ctx, c, &routing.DeleteRoutingSkillexpressionsOptions{Id: []string{"val"}})
		if err != nil {
			t.Fatalf("DeleteRoutingSkillexpressions failed: %v", err)
		}
	})
	t.Run("DeleteRoutingSkillgroup", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/skillgroups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingSkillgroup(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteRoutingSkillgroup failed: %v", err)
		}
	})
	t.Run("DeleteRoutingSmsAddress", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/sms/addresses/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingSmsAddress(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteRoutingSmsAddress failed: %v", err)
		}
	})
	t.Run("DeleteRoutingSmsPhonenumber", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/sms/phonenumbers/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingSmsPhonenumber(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteRoutingSmsPhonenumber failed: %v", err)
		}
	})
	t.Run("DeleteRoutingUserDirectroutingbackupSettings", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/users/test-id/directroutingbackup/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingUserDirectroutingbackupSettings(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteRoutingUserDirectroutingbackupSettings failed: %v", err)
		}
	})
	t.Run("DeleteRoutingUserUtilization", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/users/test-id/utilization"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingUserUtilization(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteRoutingUserUtilization failed: %v", err)
		}
	})
	t.Run("DeleteRoutingUtilization", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/utilization"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingUtilization(ctx, c)
		if err != nil {
			t.Fatalf("DeleteRoutingUtilization failed: %v", err)
		}
	})
	t.Run("DeleteRoutingUtilizationLabel", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/utilization/labels/test-id"
		wantQuery = map[string]string{"forceDelete": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingUtilizationLabel(ctx, c, "test-id", &routing.DeleteRoutingUtilizationLabelOptions{ForceDelete: client.Ptr(true)})
		if err != nil {
			t.Fatalf("DeleteRoutingUtilizationLabel failed: %v", err)
		}
	})
	t.Run("DeleteRoutingWrapupcode", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/routing/wrapupcodes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.DeleteRoutingWrapupcode(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteRoutingWrapupcode failed: %v", err)
		}
	})
	t.Run("GetRoutingAssessment", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/assessments/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingAssessment(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingAssessment failed: %v", err)
		}
	})
	t.Run("GetRoutingAssessments", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/assessments"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingAssessments(ctx, c, &routing.GetRoutingAssessmentsOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetRoutingAssessments failed: %v", err)
		}
	})
	t.Run("GetRoutingAssessmentsJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/assessments/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingAssessmentsJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingAssessmentsJob failed: %v", err)
		}
	})
	t.Run("GetRoutingAssessmentsJobs", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/assessments/jobs"
		wantQuery = map[string]string{"divisionId": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingAssessmentsJobs(ctx, c, &routing.GetRoutingAssessmentsJobsOptions{DivisionId: []string{"val"}})
		if err != nil {
			t.Fatalf("GetRoutingAssessmentsJobs failed: %v", err)
		}
	})
	t.Run("GetRoutingAvailablemediatypes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/availablemediatypes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingAvailablemediatypes(ctx, c)
		if err != nil {
			t.Fatalf("GetRoutingAvailablemediatypes failed: %v", err)
		}
	})
	t.Run("GetRoutingDirectroutingbackupSettingsMe", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/directroutingbackup/settings/me"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingDirectroutingbackupSettingsMe(ctx, c)
		if err != nil {
			t.Fatalf("GetRoutingDirectroutingbackupSettingsMe failed: %v", err)
		}
	})
	t.Run("GetRoutingEmailDomain", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/email/domains/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingEmailDomain(ctx, c, "test-id", &routing.GetRoutingEmailDomainOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetRoutingEmailDomain failed: %v", err)
		}
	})
	t.Run("GetRoutingEmailDomainDkim", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/email/domains/test-id/dkim"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingEmailDomainDkim(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingEmailDomainDkim failed: %v", err)
		}
	})
	t.Run("GetRoutingEmailDomainMailfrom", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/email/domains/test-id/mailfrom"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingEmailDomainMailfrom(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingEmailDomainMailfrom failed: %v", err)
		}
	})
	t.Run("GetRoutingEmailDomainRoute", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/email/domains/test-id/routes/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingEmailDomainRoute(ctx, c, "test-id", "test-id", &routing.GetRoutingEmailDomainRouteOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetRoutingEmailDomainRoute failed: %v", err)
		}
	})
	t.Run("GetRoutingEmailDomainRouteIdentityresolution", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/email/domains/test-id/routes/test-id/identityresolution"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingEmailDomainRouteIdentityresolution(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetRoutingEmailDomainRouteIdentityresolution failed: %v", err)
		}
	})
	t.Run("GetRoutingEmailDomainRoutes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/email/domains/test-id/routes"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingEmailDomainRoutes(ctx, c, "test-id", &routing.GetRoutingEmailDomainRoutesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRoutingEmailDomainRoutes failed: %v", err)
		}
	})
	t.Run("GetRoutingEmailDomainVerification", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/email/domains/test-id/verification"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingEmailDomainVerification(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingEmailDomainVerification failed: %v", err)
		}
	})
	t.Run("GetRoutingEmailDomains", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/email/domains"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingEmailDomains(ctx, c, &routing.GetRoutingEmailDomainsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRoutingEmailDomains failed: %v", err)
		}
	})
	t.Run("GetRoutingEmailOutboundDomain", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/email/outbound/domains/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingEmailOutboundDomain(ctx, c, "test-id", &routing.GetRoutingEmailOutboundDomainOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetRoutingEmailOutboundDomain failed: %v", err)
		}
	})
	t.Run("GetRoutingEmailOutboundDomainActivation", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/email/outbound/domains/test-id/activation"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingEmailOutboundDomainActivation(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingEmailOutboundDomainActivation failed: %v", err)
		}
	})
	t.Run("GetRoutingEmailOutboundDomains", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/email/outbound/domains"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingEmailOutboundDomains(ctx, c, &routing.GetRoutingEmailOutboundDomainsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRoutingEmailOutboundDomains failed: %v", err)
		}
	})
	t.Run("GetRoutingEmailSetting", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/email/setting"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingEmailSetting(ctx, c, &routing.GetRoutingEmailSettingOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRoutingEmailSetting failed: %v", err)
		}
	})
	t.Run("GetRoutingEmailSettingEmailSettingId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/email/setting/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingEmailSettingEmailSettingId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingEmailSettingEmailSettingId failed: %v", err)
		}
	})
	t.Run("GetRoutingEmailSetup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/email/setup"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingEmailSetup(ctx, c)
		if err != nil {
			t.Fatalf("GetRoutingEmailSetup failed: %v", err)
		}
	})
	t.Run("GetRoutingLanguage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/languages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingLanguage(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingLanguage failed: %v", err)
		}
	})
	t.Run("GetRoutingLanguages", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/languages"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingLanguages(ctx, c, &routing.GetRoutingLanguagesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRoutingLanguages failed: %v", err)
		}
	})
	t.Run("GetRoutingMessageRecipient", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/message/recipients/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingMessageRecipient(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingMessageRecipient failed: %v", err)
		}
	})
	t.Run("GetRoutingMessageRecipients", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/message/recipients"
		wantQuery = map[string]string{"messengerType": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingMessageRecipients(ctx, c, &routing.GetRoutingMessageRecipientsOptions{MessengerType: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetRoutingMessageRecipients failed: %v", err)
		}
	})
	t.Run("GetRoutingPredictor", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/predictors/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingPredictor(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingPredictor failed: %v", err)
		}
	})
	t.Run("GetRoutingPredictorModelFeatures", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/predictors/test-id/models/test-id/features"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingPredictorModelFeatures(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetRoutingPredictorModelFeatures failed: %v", err)
		}
	})
	t.Run("GetRoutingPredictorModels", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/predictors/test-id/models"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingPredictorModels(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingPredictorModels failed: %v", err)
		}
	})
	t.Run("GetRoutingPredictors", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/predictors"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingPredictors(ctx, c, &routing.GetRoutingPredictorsOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetRoutingPredictors failed: %v", err)
		}
	})
	t.Run("GetRoutingPredictorsKeyperformanceindicator", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/predictors/keyperformanceindicators/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingPredictorsKeyperformanceindicator(ctx, c, "test-id", &routing.GetRoutingPredictorsKeyperformanceindicatorOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetRoutingPredictorsKeyperformanceindicator failed: %v", err)
		}
	})
	t.Run("GetRoutingPredictorsKeyperformanceindicators", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/predictors/keyperformanceindicators"
		wantQuery = map[string]string{"kpiGroup": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingPredictorsKeyperformanceindicators(ctx, c, &routing.GetRoutingPredictorsKeyperformanceindicatorsOptions{KpiGroup: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetRoutingPredictorsKeyperformanceindicators failed: %v", err)
		}
	})
	t.Run("GetRoutingPredictorsKeyperformanceindicatortypes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/predictors/keyperformanceindicatortypes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := routing.GetRoutingPredictorsKeyperformanceindicatortypes(ctx, c)
		if err != nil {
			t.Fatalf("GetRoutingPredictorsKeyperformanceindicatortypes failed: %v", err)
		}
	})
	t.Run("GetRoutingQueue", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/queues/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingQueue(ctx, c, "test-id", &routing.GetRoutingQueueOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetRoutingQueue failed: %v", err)
		}
	})
	t.Run("GetRoutingQueueAssistant", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/queues/test-id/assistant"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingQueueAssistant(ctx, c, "test-id", &routing.GetRoutingQueueAssistantOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetRoutingQueueAssistant failed: %v", err)
		}
	})
	t.Run("GetRoutingQueueComparisonperiod", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/queues/test-id/comparisonperiods/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingQueueComparisonperiod(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetRoutingQueueComparisonperiod failed: %v", err)
		}
	})
	t.Run("GetRoutingQueueComparisonperiods", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/queues/test-id/comparisonperiods"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingQueueComparisonperiods(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingQueueComparisonperiods failed: %v", err)
		}
	})
	t.Run("GetRoutingQueueEstimatedwaittime", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/queues/test-id/estimatedwaittime"
		wantQuery = map[string]string{"conversationId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingQueueEstimatedwaittime(ctx, c, "test-id", &routing.GetRoutingQueueEstimatedwaittimeOptions{ConversationId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetRoutingQueueEstimatedwaittime failed: %v", err)
		}
	})
	t.Run("GetRoutingQueueIdentityresolution", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/queues/test-id/identityresolution"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingQueueIdentityresolution(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingQueueIdentityresolution failed: %v", err)
		}
	})
	t.Run("GetRoutingQueueMediatypeEstimatedwaittime", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/queues/test-id/mediatypes/test-id/estimatedwaittime"
		wantQuery = map[string]string{"labelId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingQueueMediatypeEstimatedwaittime(ctx, c, "test-id", "test-id", &routing.GetRoutingQueueMediatypeEstimatedwaittimeOptions{LabelId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetRoutingQueueMediatypeEstimatedwaittime failed: %v", err)
		}
	})
	t.Run("GetRoutingQueueMembers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/queues/test-id/members"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingQueueMembers(ctx, c, "test-id", &routing.GetRoutingQueueMembersOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRoutingQueueMembers failed: %v", err)
		}
	})
	t.Run("GetRoutingQueueUsers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/queues/test-id/users"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingQueueUsers(ctx, c, "test-id", &routing.GetRoutingQueueUsersOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRoutingQueueUsers failed: %v", err)
		}
	})
	t.Run("GetRoutingQueueWrapupcodes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/queues/test-id/wrapupcodes"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingQueueWrapupcodes(ctx, c, "test-id", &routing.GetRoutingQueueWrapupcodesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRoutingQueueWrapupcodes failed: %v", err)
		}
	})
	t.Run("GetRoutingQueues", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/queues"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingQueues(ctx, c, &routing.GetRoutingQueuesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRoutingQueues failed: %v", err)
		}
	})
	t.Run("GetRoutingQueuesDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/queues/divisionviews"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingQueuesDivisionviews(ctx, c, &routing.GetRoutingQueuesDivisionviewsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRoutingQueuesDivisionviews failed: %v", err)
		}
	})
	t.Run("GetRoutingQueuesDivisionviewsAll", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/queues/divisionviews/all"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingQueuesDivisionviewsAll(ctx, c, &routing.GetRoutingQueuesDivisionviewsAllOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRoutingQueuesDivisionviewsAll failed: %v", err)
		}
	})
	t.Run("GetRoutingQueuesMe", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/queues/me"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingQueuesMe(ctx, c, &routing.GetRoutingQueuesMeOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRoutingQueuesMe failed: %v", err)
		}
	})
	t.Run("GetRoutingSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetRoutingSettings failed: %v", err)
		}
	})
	t.Run("GetRoutingSettingsContactcenter", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/settings/contactcenter"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingSettingsContactcenter(ctx, c)
		if err != nil {
			t.Fatalf("GetRoutingSettingsContactcenter failed: %v", err)
		}
	})
	t.Run("GetRoutingSettingsTranscription", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/settings/transcription"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingSettingsTranscription(ctx, c)
		if err != nil {
			t.Fatalf("GetRoutingSettingsTranscription failed: %v", err)
		}
	})
	t.Run("GetRoutingSkill", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/skills/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingSkill(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingSkill failed: %v", err)
		}
	})
	t.Run("GetRoutingSkillexpression", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/skillexpressions/test-id"
		wantQuery = map[string]string{"includeArchived": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingSkillexpression(ctx, c, "test-id", &routing.GetRoutingSkillexpressionOptions{IncludeArchived: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetRoutingSkillexpression failed: %v", err)
		}
	})
	t.Run("GetRoutingSkillexpressions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/skillexpressions"
		wantQuery = map[string]string{"format": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingSkillexpressions(ctx, c, &routing.GetRoutingSkillexpressionsOptions{Format: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetRoutingSkillexpressions failed: %v", err)
		}
	})
	t.Run("GetRoutingSkillexpressionsQueueQueueId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/skillexpressions/queue/test-id"
		wantQuery = map[string]string{"format": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingSkillexpressionsQueueQueueId(ctx, c, "test-id", &routing.GetRoutingSkillexpressionsQueueQueueIdOptions{Format: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetRoutingSkillexpressionsQueueQueueId failed: %v", err)
		}
	})
	t.Run("GetRoutingSkillgroup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/skillgroups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingSkillgroup(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingSkillgroup failed: %v", err)
		}
	})
	t.Run("GetRoutingSkillgroupMembers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/skillgroups/test-id/members"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingSkillgroupMembers(ctx, c, "test-id", &routing.GetRoutingSkillgroupMembersOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRoutingSkillgroupMembers failed: %v", err)
		}
	})
	t.Run("GetRoutingSkillgroupMembersDivisions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/skillgroups/test-id/members/divisions"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingSkillgroupMembersDivisions(ctx, c, "test-id", &routing.GetRoutingSkillgroupMembersDivisionsOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetRoutingSkillgroupMembersDivisions failed: %v", err)
		}
	})
	t.Run("GetRoutingSkillgroups", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/skillgroups"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingSkillgroups(ctx, c, &routing.GetRoutingSkillgroupsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRoutingSkillgroups failed: %v", err)
		}
	})
	t.Run("GetRoutingSkills", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/skills"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingSkills(ctx, c, &routing.GetRoutingSkillsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRoutingSkills failed: %v", err)
		}
	})
	t.Run("GetRoutingSmsAddress", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/sms/addresses/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingSmsAddress(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingSmsAddress failed: %v", err)
		}
	})
	t.Run("GetRoutingSmsAddresses", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/sms/addresses"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingSmsAddresses(ctx, c, &routing.GetRoutingSmsAddressesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRoutingSmsAddresses failed: %v", err)
		}
	})
	t.Run("GetRoutingSmsAvailablephonenumbers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/sms/availablephonenumbers"
		wantQuery = map[string]string{"countryCode": "test", "phoneNumberType": "test", "region": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingSmsAvailablephonenumbers(ctx, c, "test", "test", &routing.GetRoutingSmsAvailablephonenumbersOptions{Region: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetRoutingSmsAvailablephonenumbers failed: %v", err)
		}
	})
	t.Run("GetRoutingSmsIdentityresolutionPhonenumber", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/sms/identityresolution/phonenumbers/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingSmsIdentityresolutionPhonenumber(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingSmsIdentityresolutionPhonenumber failed: %v", err)
		}
	})
	t.Run("GetRoutingSmsPhonenumber", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/sms/phonenumbers/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingSmsPhonenumber(ctx, c, "test-id", &routing.GetRoutingSmsPhonenumberOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetRoutingSmsPhonenumber failed: %v", err)
		}
	})
	t.Run("GetRoutingSmsPhonenumbers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/sms/phonenumbers"
		wantQuery = map[string]string{"phoneNumber": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingSmsPhonenumbers(ctx, c, &routing.GetRoutingSmsPhonenumbersOptions{PhoneNumber: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetRoutingSmsPhonenumbers failed: %v", err)
		}
	})
	t.Run("GetRoutingUserDirectroutingbackupSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/users/test-id/directroutingbackup/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingUserDirectroutingbackupSettings(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingUserDirectroutingbackupSettings failed: %v", err)
		}
	})
	t.Run("GetRoutingUserUtilization", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/users/test-id/utilization"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingUserUtilization(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingUserUtilization failed: %v", err)
		}
	})
	t.Run("GetRoutingUtilization", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/utilization"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingUtilization(ctx, c)
		if err != nil {
			t.Fatalf("GetRoutingUtilization failed: %v", err)
		}
	})
	t.Run("GetRoutingUtilizationLabel", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/utilization/labels/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingUtilizationLabel(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingUtilizationLabel failed: %v", err)
		}
	})
	t.Run("GetRoutingUtilizationLabelAgents", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/utilization/labels/test-id/agents"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := routing.GetRoutingUtilizationLabelAgents(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingUtilizationLabelAgents failed: %v", err)
		}
	})
	t.Run("GetRoutingUtilizationLabels", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/utilization/labels"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingUtilizationLabels(ctx, c, &routing.GetRoutingUtilizationLabelsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRoutingUtilizationLabels failed: %v", err)
		}
	})
	t.Run("GetRoutingWrapupcode", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/wrapupcodes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingWrapupcode(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingWrapupcode failed: %v", err)
		}
	})
	t.Run("GetRoutingWrapupcodes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/wrapupcodes"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingWrapupcodes(ctx, c, &routing.GetRoutingWrapupcodesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRoutingWrapupcodes failed: %v", err)
		}
	})
	t.Run("GetRoutingWrapupcodesDivisionview", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/wrapupcodes/divisionviews/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingWrapupcodesDivisionview(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRoutingWrapupcodesDivisionview failed: %v", err)
		}
	})
	t.Run("GetRoutingWrapupcodesDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/routing/wrapupcodes/divisionviews"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetRoutingWrapupcodesDivisionviews(ctx, c, &routing.GetRoutingWrapupcodesDivisionviewsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRoutingWrapupcodesDivisionviews failed: %v", err)
		}
	})
	t.Run("GetUserQueues", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/queues"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetUserQueues(ctx, c, "test-id", &routing.GetUserQueuesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetUserQueues failed: %v", err)
		}
	})
	t.Run("GetUserSkillgroups", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/skillgroups"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.GetUserSkillgroups(ctx, c, "test-id", &routing.GetUserSkillgroupsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetUserSkillgroups failed: %v", err)
		}
	})
	t.Run("PatchRoutingConversation", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/routing/conversations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PatchRoutingConversation(ctx, c, "test-id", &routing.RoutingConversationAttributesRequest{})
		if err != nil {
			t.Fatalf("PatchRoutingConversation failed: %v", err)
		}
	})
	t.Run("PatchRoutingEmailDomain", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/routing/email/domains/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PatchRoutingEmailDomain(ctx, c, "test-id", &routing.InboundDomainPatchRequest{})
		if err != nil {
			t.Fatalf("PatchRoutingEmailDomain failed: %v", err)
		}
	})
	t.Run("PatchRoutingEmailDomainValidate", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/routing/email/domains/test-id/validate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PatchRoutingEmailDomainValidate(ctx, c, "test-id", &routing.InboundDomainPatchRequest{})
		if err != nil {
			t.Fatalf("PatchRoutingEmailDomainValidate failed: %v", err)
		}
	})
	t.Run("PatchRoutingEmailOutboundDomain", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/routing/email/outbound/domains/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PatchRoutingEmailOutboundDomain(ctx, c, "test-id", &routing.OutboundDomainPatchRequest{})
		if err != nil {
			t.Fatalf("PatchRoutingEmailOutboundDomain failed: %v", err)
		}
	})
	t.Run("PatchRoutingEmailSettingEmailSettingId", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/routing/email/setting/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PatchRoutingEmailSettingEmailSettingId(ctx, c, "test-id", &routing.EmailSetting{})
		if err != nil {
			t.Fatalf("PatchRoutingEmailSettingEmailSettingId failed: %v", err)
		}
	})
	t.Run("PatchRoutingPredictor", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/routing/predictors/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PatchRoutingPredictor(ctx, c, "test-id", &routing.PatchPredictorRequest{})
		if err != nil {
			t.Fatalf("PatchRoutingPredictor failed: %v", err)
		}
	})
	t.Run("PatchRoutingPredictorsKeyperformanceindicator", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/routing/predictors/keyperformanceindicators/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PatchRoutingPredictorsKeyperformanceindicator(ctx, c, "test-id", &routing.UpdateKpiRequest{})
		if err != nil {
			t.Fatalf("PatchRoutingPredictorsKeyperformanceindicator failed: %v", err)
		}
	})
	t.Run("PatchRoutingQueueMember", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/routing/queues/test-id/members/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.PatchRoutingQueueMember(ctx, c, "test-id", "test-id", &routing.QueueMember{})
		if err != nil {
			t.Fatalf("PatchRoutingQueueMember failed: %v", err)
		}
	})
	t.Run("PatchRoutingQueueMembers", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/routing/queues/test-id/members"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PatchRoutingQueueMembers(ctx, c, "test-id", []*routing.QueueMember{{}})
		if err != nil {
			t.Fatalf("PatchRoutingQueueMembers failed: %v", err)
		}
	})
	t.Run("PatchRoutingQueueUser", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/routing/queues/test-id/users/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.PatchRoutingQueueUser(ctx, c, "test-id", "test-id", &routing.QueueMember{})
		if err != nil {
			t.Fatalf("PatchRoutingQueueUser failed: %v", err)
		}
	})
	t.Run("PatchRoutingQueueUsers", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/routing/queues/test-id/users"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PatchRoutingQueueUsers(ctx, c, "test-id", []*routing.QueueMember{{}})
		if err != nil {
			t.Fatalf("PatchRoutingQueueUsers failed: %v", err)
		}
	})
	t.Run("PatchRoutingSettingsContactcenter", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/routing/settings/contactcenter"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.PatchRoutingSettingsContactcenter(ctx, c, &routing.ContactCenterSettings{})
		if err != nil {
			t.Fatalf("PatchRoutingSettingsContactcenter failed: %v", err)
		}
	})
	t.Run("PatchRoutingSettingsTranscription", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/routing/settings/transcription"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PatchRoutingSettingsTranscription(ctx, c, &routing.TranscriptionSettings{})
		if err != nil {
			t.Fatalf("PatchRoutingSettingsTranscription failed: %v", err)
		}
	})
	t.Run("PatchRoutingSkill", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/routing/skills/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PatchRoutingSkill(ctx, c, "test-id", &routing.UpdateSkillDivisionRequest{})
		if err != nil {
			t.Fatalf("PatchRoutingSkill failed: %v", err)
		}
	})
	t.Run("PatchRoutingSkillgroup", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/routing/skillgroups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PatchRoutingSkillgroup(ctx, c, "test-id", &routing.SkillGroup{})
		if err != nil {
			t.Fatalf("PatchRoutingSkillgroup failed: %v", err)
		}
	})
	t.Run("PatchRoutingSmsPhonenumber", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/routing/sms/phonenumbers/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PatchRoutingSmsPhonenumber(ctx, c, "test-id", &routing.SmsPhoneNumberPatchRequest{})
		if err != nil {
			t.Fatalf("PatchRoutingSmsPhonenumber failed: %v", err)
		}
	})
	t.Run("PatchUserQueue", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/users/test-id/queues/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PatchUserQueue(ctx, c, "test-id", "test-id", &routing.UserQueue{})
		if err != nil {
			t.Fatalf("PatchUserQueue failed: %v", err)
		}
	})
	t.Run("PatchUserQueues", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/users/test-id/queues"
		wantQuery = map[string]string{"divisionId": "val"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PatchUserQueues(ctx, c, "test-id", []*routing.UserQueue{{}}, &routing.PatchUserQueuesOptions{DivisionId: []string{"val"}})
		if err != nil {
			t.Fatalf("PatchUserQueues failed: %v", err)
		}
	})
	t.Run("PostRoutingAssessments", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/assessments"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingAssessments(ctx, c, &routing.CreateBenefitAssessmentRequest{})
		if err != nil {
			t.Fatalf("PostRoutingAssessments failed: %v", err)
		}
	})
	t.Run("PostRoutingAssessmentsJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/assessments/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingAssessmentsJobs(ctx, c, &routing.CreateBenefitAssessmentJobRequest{})
		if err != nil {
			t.Fatalf("PostRoutingAssessmentsJobs failed: %v", err)
		}
	})
	t.Run("PostRoutingEmailDomainDkim", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/email/domains/test-id/dkim"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingEmailDomainDkim(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostRoutingEmailDomainDkim failed: %v", err)
		}
	})
	t.Run("PostRoutingEmailDomainMailfrom", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/email/domains/test-id/mailfrom"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingEmailDomainMailfrom(ctx, c, "test-id", &routing.MailFromResult{})
		if err != nil {
			t.Fatalf("PostRoutingEmailDomainMailfrom failed: %v", err)
		}
	})
	t.Run("PostRoutingEmailDomainRoutes", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/email/domains/test-id/routes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingEmailDomainRoutes(ctx, c, "test-id", &routing.InboundRoute{})
		if err != nil {
			t.Fatalf("PostRoutingEmailDomainRoutes failed: %v", err)
		}
	})
	t.Run("PostRoutingEmailDomainTestconnection", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/email/domains/test-id/testconnection"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingEmailDomainTestconnection(ctx, c, "test-id", &routing.TestMessage{})
		if err != nil {
			t.Fatalf("PostRoutingEmailDomainTestconnection failed: %v", err)
		}
	})
	t.Run("PostRoutingEmailDomainVerification", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/email/domains/test-id/verification"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingEmailDomainVerification(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostRoutingEmailDomainVerification failed: %v", err)
		}
	})
	t.Run("PostRoutingEmailDomains", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/email/domains"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingEmailDomains(ctx, c, &routing.InboundDomainCreateRequest{})
		if err != nil {
			t.Fatalf("PostRoutingEmailDomains failed: %v", err)
		}
	})
	t.Run("PostRoutingEmailOutboundDomainTestconnection", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/email/outbound/domains/test-id/testconnection"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingEmailOutboundDomainTestconnection(ctx, c, "test-id", &routing.TestMessage{})
		if err != nil {
			t.Fatalf("PostRoutingEmailOutboundDomainTestconnection failed: %v", err)
		}
	})
	t.Run("PostRoutingEmailOutboundDomains", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/email/outbound/domains"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingEmailOutboundDomains(ctx, c, &routing.OutboundDomainCreateRequest{})
		if err != nil {
			t.Fatalf("PostRoutingEmailOutboundDomains failed: %v", err)
		}
	})
	t.Run("PostRoutingEmailOutboundDomainsSimulated", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/email/outbound/domains/simulated"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingEmailOutboundDomainsSimulated(ctx, c, &routing.OutboundDomainCreateRequest{})
		if err != nil {
			t.Fatalf("PostRoutingEmailOutboundDomainsSimulated failed: %v", err)
		}
	})
	t.Run("PostRoutingEmailSetting", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/email/setting"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingEmailSetting(ctx, c, &routing.EmailSetting{})
		if err != nil {
			t.Fatalf("PostRoutingEmailSetting failed: %v", err)
		}
	})
	t.Run("PostRoutingLanguages", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/languages"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingLanguages(ctx, c, &routing.Language{})
		if err != nil {
			t.Fatalf("PostRoutingLanguages failed: %v", err)
		}
	})
	t.Run("PostRoutingPredictors", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/predictors"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingPredictors(ctx, c, &routing.CreatePredictorRequest{})
		if err != nil {
			t.Fatalf("PostRoutingPredictors failed: %v", err)
		}
	})
	t.Run("PostRoutingPredictorsKeyperformanceindicators", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/predictors/keyperformanceindicators"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingPredictorsKeyperformanceindicators(ctx, c, &routing.CreateKpiRequest{})
		if err != nil {
			t.Fatalf("PostRoutingPredictorsKeyperformanceindicators failed: %v", err)
		}
	})
	t.Run("PostRoutingQueueMembers", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/queues/test-id/members"
		wantQuery = map[string]string{"delete": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.PostRoutingQueueMembers(ctx, c, "test-id", []*routing.WritableEntity{{}}, &routing.PostRoutingQueueMembersOptions{Delete: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostRoutingQueueMembers failed: %v", err)
		}
	})
	t.Run("PostRoutingQueueUsers", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/queues/test-id/users"
		wantQuery = map[string]string{"delete": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.PostRoutingQueueUsers(ctx, c, "test-id", []*routing.WritableEntity{{}}, &routing.PostRoutingQueueUsersOptions{Delete: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostRoutingQueueUsers failed: %v", err)
		}
	})
	t.Run("PostRoutingQueueWrapupcodes", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/queues/test-id/wrapupcodes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := routing.PostRoutingQueueWrapupcodes(ctx, c, "test-id", []*routing.WrapUpCodeReference{{}})
		if err != nil {
			t.Fatalf("PostRoutingQueueWrapupcodes failed: %v", err)
		}
	})
	t.Run("PostRoutingQueues", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/queues"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingQueues(ctx, c, &routing.CreateQueueRequest{})
		if err != nil {
			t.Fatalf("PostRoutingQueues failed: %v", err)
		}
	})
	t.Run("PostRoutingSkillexpressionsValidate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/skillexpressions/validate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingSkillexpressionsValidate(ctx, c, &routing.SkillExpressionData{})
		if err != nil {
			t.Fatalf("PostRoutingSkillexpressionsValidate failed: %v", err)
		}
	})
	t.Run("PostRoutingSkillgroupMembersDivisions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/skillgroups/test-id/members/divisions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := routing.PostRoutingSkillgroupMembersDivisions(ctx, c, "test-id", &routing.SkillGroupMemberDivisions{})
		if err != nil {
			t.Fatalf("PostRoutingSkillgroupMembersDivisions failed: %v", err)
		}
	})
	t.Run("PostRoutingSkillgroups", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/skillgroups"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingSkillgroups(ctx, c, &routing.SkillGroupWithMemberDivisions{})
		if err != nil {
			t.Fatalf("PostRoutingSkillgroups failed: %v", err)
		}
	})
	t.Run("PostRoutingSkills", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/skills"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingSkills(ctx, c, &routing.CreateRoutingSkill{})
		if err != nil {
			t.Fatalf("PostRoutingSkills failed: %v", err)
		}
	})
	t.Run("PostRoutingSmsAddresses", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/sms/addresses"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingSmsAddresses(ctx, c, &routing.SmsAddressProvision{})
		if err != nil {
			t.Fatalf("PostRoutingSmsAddresses failed: %v", err)
		}
	})
	t.Run("PostRoutingSmsPhonenumbers", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/sms/phonenumbers"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingSmsPhonenumbers(ctx, c, &routing.SmsPhoneNumberProvision{})
		if err != nil {
			t.Fatalf("PostRoutingSmsPhonenumbers failed: %v", err)
		}
	})
	t.Run("PostRoutingSmsPhonenumbersImport", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/sms/phonenumbers/import"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingSmsPhonenumbersImport(ctx, c, &routing.SmsPhoneNumberImport{})
		if err != nil {
			t.Fatalf("PostRoutingSmsPhonenumbersImport failed: %v", err)
		}
	})
	t.Run("PostRoutingUtilizationLabels", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/utilization/labels"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingUtilizationLabels(ctx, c, &routing.CreateUtilizationLabelRequest{})
		if err != nil {
			t.Fatalf("PostRoutingUtilizationLabels failed: %v", err)
		}
	})
	t.Run("PostRoutingWrapupcodes", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/routing/wrapupcodes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PostRoutingWrapupcodes(ctx, c, &routing.WrapupCodeRequest{})
		if err != nil {
			t.Fatalf("PostRoutingWrapupcodes failed: %v", err)
		}
	})
	t.Run("PutRoutingDirectroutingbackupSettingsMe", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/routing/directroutingbackup/settings/me"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PutRoutingDirectroutingbackupSettingsMe(ctx, c, &routing.AgentDirectRoutingBackupSettings{})
		if err != nil {
			t.Fatalf("PutRoutingDirectroutingbackupSettingsMe failed: %v", err)
		}
	})
	t.Run("PutRoutingEmailDomainRoute", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/routing/email/domains/test-id/routes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PutRoutingEmailDomainRoute(ctx, c, "test-id", "test-id", &routing.InboundRoute{})
		if err != nil {
			t.Fatalf("PutRoutingEmailDomainRoute failed: %v", err)
		}
	})
	t.Run("PutRoutingEmailDomainRouteIdentityresolution", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/routing/email/domains/test-id/routes/test-id/identityresolution"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PutRoutingEmailDomainRouteIdentityresolution(ctx, c, "test-id", "test-id", &routing.RouteIdentityResolutionConfig{})
		if err != nil {
			t.Fatalf("PutRoutingEmailDomainRouteIdentityresolution failed: %v", err)
		}
	})
	t.Run("PutRoutingEmailOutboundDomainActivation", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/routing/email/outbound/domains/test-id/activation"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PutRoutingEmailOutboundDomainActivation(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PutRoutingEmailOutboundDomainActivation failed: %v", err)
		}
	})
	t.Run("PutRoutingMessageRecipient", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/routing/message/recipients/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PutRoutingMessageRecipient(ctx, c, "test-id", &routing.RecipientRequest{})
		if err != nil {
			t.Fatalf("PutRoutingMessageRecipient failed: %v", err)
		}
	})
	t.Run("PutRoutingQueue", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/routing/queues/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PutRoutingQueue(ctx, c, "test-id", &routing.QueueRequest{})
		if err != nil {
			t.Fatalf("PutRoutingQueue failed: %v", err)
		}
	})
	t.Run("PutRoutingQueueIdentityresolution", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/routing/queues/test-id/identityresolution"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PutRoutingQueueIdentityresolution(ctx, c, "test-id", &routing.IdentityResolutionQueueConfig{})
		if err != nil {
			t.Fatalf("PutRoutingQueueIdentityresolution failed: %v", err)
		}
	})
	t.Run("PutRoutingSettings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/routing/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PutRoutingSettings(ctx, c, &routing.RoutingSettings{})
		if err != nil {
			t.Fatalf("PutRoutingSettings failed: %v", err)
		}
	})
	t.Run("PutRoutingSettingsTranscription", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/routing/settings/transcription"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PutRoutingSettingsTranscription(ctx, c, &routing.TranscriptionSettings{})
		if err != nil {
			t.Fatalf("PutRoutingSettingsTranscription failed: %v", err)
		}
	})
	t.Run("PutRoutingSmsIdentityresolutionPhonenumber", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/routing/sms/identityresolution/phonenumbers/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PutRoutingSmsIdentityresolutionPhonenumber(ctx, c, "test-id", &routing.SmsIdentityResolutionConfig{})
		if err != nil {
			t.Fatalf("PutRoutingSmsIdentityresolutionPhonenumber failed: %v", err)
		}
	})
	t.Run("PutRoutingUserDirectroutingbackupSettings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/routing/users/test-id/directroutingbackup/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PutRoutingUserDirectroutingbackupSettings(ctx, c, "test-id", &routing.AgentDirectRoutingBackupSettings{})
		if err != nil {
			t.Fatalf("PutRoutingUserDirectroutingbackupSettings failed: %v", err)
		}
	})
	t.Run("PutRoutingUserUtilization", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/routing/users/test-id/utilization"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PutRoutingUserUtilization(ctx, c, "test-id", &routing.UtilizationRequest{})
		if err != nil {
			t.Fatalf("PutRoutingUserUtilization failed: %v", err)
		}
	})
	t.Run("PutRoutingUtilization", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/routing/utilization"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PutRoutingUtilization(ctx, c, &routing.UtilizationRequest{})
		if err != nil {
			t.Fatalf("PutRoutingUtilization failed: %v", err)
		}
	})
	t.Run("PutRoutingUtilizationLabel", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/routing/utilization/labels/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PutRoutingUtilizationLabel(ctx, c, "test-id", &routing.UpdateUtilizationLabelRequest{})
		if err != nil {
			t.Fatalf("PutRoutingUtilizationLabel failed: %v", err)
		}
	})
	t.Run("PutRoutingWrapupcode", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/routing/wrapupcodes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := routing.PutRoutingWrapupcode(ctx, c, "test-id", &routing.WrapupCodeRequest{})
		if err != nil {
			t.Fatalf("PutRoutingWrapupcode failed: %v", err)
		}
	})
}
