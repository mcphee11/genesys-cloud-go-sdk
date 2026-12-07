package workforcemanagement_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/workforcemanagement"
)

func TestWorkforcemanagementEndpoints(t *testing.T) {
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

	t.Run("DeleteWorkforcemanagementAdherenceAdjustment", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/adherence/adjustments/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementAdherenceAdjustment(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementAdherenceAdjustment failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementBusinessunit", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementBusinessunit(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementBusinessunit failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementBusinessunitActivitycode", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activitycodes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementBusinessunitActivitycode(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementBusinessunitActivitycode failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncode", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/adherence/adjustments/reasoncodes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncode(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncode failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodesBulk", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/adherence/adjustments/reasoncodes/bulk"
		wantQuery = map[string]string{"ids": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodesBulk(ctx, c, "test-id", []string{"val"})
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodesBulk failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocationshistory", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/capacityplans/test-id/staffinggroupallocationshistory"
		wantQuery = map[string]string{"beforeDateId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocationshistory(ctx, c, "test-id", "test-id", &workforcemanagement.DeleteWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocationshistoryOptions{BeforeDateId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocationshistory failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementBusinessunitPlanninggroup", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/planninggroups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementBusinessunitPlanninggroup(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementBusinessunitPlanninggroup failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementBusinessunitSchedulebid", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/schedulebids/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementBusinessunitSchedulebid(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementBusinessunitSchedulebid failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementBusinessunitSchedulebidGroup", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/schedulebids/test-id/groups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementBusinessunitSchedulebidGroup(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementBusinessunitSchedulebidGroup failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementBusinessunitSchedulingRun", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/scheduling/runs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementBusinessunitSchedulingRun(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementBusinessunitSchedulingRun failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementBusinessunitServicegoaltemplate", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/servicegoaltemplates/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementBusinessunitServicegoaltemplate(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementBusinessunitServicegoaltemplate failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementBusinessunitStaffinggroup", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/staffinggroups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementBusinessunitStaffinggroup(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementBusinessunitStaffinggroup failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementBusinessunitTimeofflimit", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/timeofflimits/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementBusinessunitTimeofflimit(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementBusinessunitTimeofflimit failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementBusinessunitTimeoffplan", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/timeoffplans/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementBusinessunitTimeoffplan(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementBusinessunitTimeoffplan failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementBusinessunitWeekSchedule", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/schedules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.DeleteWorkforcemanagementBusinessunitWeekSchedule(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementBusinessunitWeekSchedule failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementBusinessunitWeekShorttermforecast", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/shorttermforecasts/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementBusinessunitWeekShorttermforecast(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementBusinessunitWeekShorttermforecast failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementBusinessunitWorkplanbid", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/workplanbids/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementBusinessunitWorkplanbid(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementBusinessunitWorkplanbid failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementBusinessunitWorkplanbidGroup", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/workplanbids/test-id/groups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementBusinessunitWorkplanbidGroup(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementBusinessunitWorkplanbidGroup failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementCalendarUrlIcs", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/calendar/url/ics"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementCalendarUrlIcs(ctx, c)
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementCalendarUrlIcs failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementManagementunit", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementManagementunit(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementManagementunit failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementManagementunitTimeofflimit", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/timeofflimits/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementManagementunitTimeofflimit(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementManagementunitTimeofflimit failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementManagementunitTimeoffplan", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/timeoffplans/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementManagementunitTimeoffplan(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementManagementunitTimeoffplan failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementManagementunitWorkplan", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/workplans/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementManagementunitWorkplan(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementManagementunitWorkplan failed: %v", err)
		}
	})
	t.Run("DeleteWorkforcemanagementManagementunitWorkplanrotation", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/workplanrotations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.DeleteWorkforcemanagementManagementunitWorkplanrotation(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteWorkforcemanagementManagementunitWorkplanrotation failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementAdherence", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/adherence"
		wantQuery = map[string]string{"userId": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := workforcemanagement.GetWorkforcemanagementAdherence(ctx, c, []string{"val"})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementAdherence failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementAdherenceAdjustment", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/adherence/adjustments/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementAdherenceAdjustment(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementAdherenceAdjustment failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementAdherenceExplanation", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/adherence/explanations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementAdherenceExplanation(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementAdherenceExplanation failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementAdherenceExplanationsJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/adherence/explanations/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementAdherenceExplanationsJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementAdherenceExplanationsJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementAdherenceHistoricalBulkJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/adherence/historical/bulk/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementAdherenceHistoricalBulkJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementAdherenceHistoricalBulkJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementAdherenceHistoricalJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/adherence/historical/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementAdherenceHistoricalJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementAdherenceHistoricalJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementAgentAdherenceAdjustment", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/agents/test-id/adherence/adjustments/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementAgentAdherenceAdjustment(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementAgentAdherenceAdjustment failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementAgentAdherenceExplanation", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/agents/test-id/adherence/explanations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementAgentAdherenceExplanation(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementAgentAdherenceExplanation failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementAgentManagementunit", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/agents/test-id/managementunit"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementAgentManagementunit(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementAgentManagementunit failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementAgentsMeAdherenceHistoricalJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/agents/me/adherence/historical/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementAgentsMeAdherenceHistoricalJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementAgentsMeAdherenceHistoricalJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementAgentsMeManagementunit", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/agents/me/managementunit"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementAgentsMeManagementunit(ctx, c)
		if err != nil {
			t.Fatalf("GetWorkforcemanagementAgentsMeManagementunit failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementAlternativeshiftsOffersJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/alternativeshifts/offers/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementAlternativeshiftsOffersJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementAlternativeshiftsOffersJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementAlternativeshiftsOffersSearchJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/alternativeshifts/offers/search/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementAlternativeshiftsOffersSearchJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementAlternativeshiftsOffersSearchJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementAlternativeshiftsSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/alternativeshifts/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementAlternativeshiftsSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetWorkforcemanagementAlternativeshiftsSettings failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementAlternativeshiftsTrade", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/alternativeshifts/trades/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementAlternativeshiftsTrade(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementAlternativeshiftsTrade failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementAlternativeshiftsTrades", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/alternativeshifts/trades"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementAlternativeshiftsTrades(ctx, c, &workforcemanagement.GetWorkforcemanagementAlternativeshiftsTradesOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementAlternativeshiftsTrades failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementAlternativeshiftsTradesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/alternativeshifts/trades/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementAlternativeshiftsTradesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementAlternativeshiftsTradesJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementAlternativeshiftsTradesStateJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/alternativeshifts/trades/state/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementAlternativeshiftsTradesStateJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementAlternativeshiftsTradesStateJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunit", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunit(ctx, c, "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunit failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitActivitycode", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activitycodes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitActivitycode(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitActivitycode failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitActivitycodes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activitycodes"
		wantQuery = map[string]string{"forceDownloadService": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitActivitycodes(ctx, c, "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitActivitycodesOptions{ForceDownloadService: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitActivitycodes failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitActivityplan", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activityplans/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitActivityplan(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitActivityplan failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitActivityplanDeletionsJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activityplans/test-id/deletions/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitActivityplanDeletionsJob(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitActivityplanDeletionsJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitActivityplanJobs", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activityplans/test-id/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitActivityplanJobs(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitActivityplanJobs failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitActivityplanOccurrence", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activityplans/test-id/occurrences/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitActivityplanOccurrence(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitActivityplanOccurrence failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitActivityplanOccurrenceDeletionsJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activityplans/test-id/occurrences/test-id/deletions/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitActivityplanOccurrenceDeletionsJob(ctx, c, "test-id", "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitActivityplanOccurrenceDeletionsJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitActivityplanOccurrenceSessionUsersDeletionsJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activityplans/test-id/occurrences/test-id/sessions/test-id/users/deletions/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitActivityplanOccurrenceSessionUsersDeletionsJob(ctx, c, "test-id", "test-id", "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitActivityplanOccurrenceSessionUsersDeletionsJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitActivityplanOccurrenceSessionsDeletionsJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activityplans/test-id/occurrences/test-id/sessions/deletions/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitActivityplanOccurrenceSessionsDeletionsJob(ctx, c, "test-id", "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitActivityplanOccurrenceSessionsDeletionsJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitActivityplanOccurrences", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activityplans/test-id/occurrences"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitActivityplanOccurrences(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitActivityplanOccurrences failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitActivityplanOccurrencesDeletionsJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activityplans/test-id/occurrences/deletions/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitActivityplanOccurrencesDeletionsJob(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitActivityplanOccurrencesDeletionsJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitActivityplanRunsJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activityplans/test-id/runs/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitActivityplanRunsJob(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitActivityplanRunsJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitActivityplans", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activityplans"
		wantQuery = map[string]string{"state": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitActivityplans(ctx, c, "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitActivityplansOptions{State: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitActivityplans failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitActivityplansJobs", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activityplans/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitActivityplansJobs(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitActivityplansJobs failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitAdherenceAdjustmentsBulk", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/adherence/adjustments/bulk"
		wantQuery = map[string]string{"adjustmentIds": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitAdherenceAdjustmentsBulk(ctx, c, "test-id", []string{"val"})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitAdherenceAdjustmentsBulk failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitAdherenceAdjustmentsQueryJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/adherence/adjustments/query/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitAdherenceAdjustmentsQueryJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitAdherenceAdjustmentsQueryJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitAdherenceAdjustmentsQueryJobs", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/adherence/adjustments/query/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitAdherenceAdjustmentsQueryJobs(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitAdherenceAdjustmentsQueryJobs failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncode", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/adherence/adjustments/reasoncodes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncode(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncode failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/adherence/adjustments/reasoncodes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodes(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodes failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodesBulk", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/adherence/adjustments/reasoncodes/bulk"
		wantQuery = map[string]string{"ids": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodesBulk(ctx, c, "test-id", []string{"val"})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodesBulk failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitAdherenceAdjustmentsSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/adherence/adjustments/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitAdherenceAdjustmentsSettings(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitAdherenceAdjustmentsSettings failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitAlternativeshiftsSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/alternativeshifts/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitAlternativeshiftsSettings(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitAlternativeshiftsSettings failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitAlternativeshiftsTrade", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/alternativeshifts/trades/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitAlternativeshiftsTrade(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitAlternativeshiftsTrade failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitAlternativeshiftsTradesSearchJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/alternativeshifts/trades/search/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitAlternativeshiftsTradesSearchJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitAlternativeshiftsTradesSearchJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitCapacityplan", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/capacityplans/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitCapacityplan(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitCapacityplan failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitCapacityplanForecast", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/capacityplans/test-id/forecast"
		wantQuery = map[string]string{"granularity": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitCapacityplanForecast(ctx, c, "test-id", "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitCapacityplanForecastOptions{Granularity: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitCapacityplanForecast failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/capacityplans/test-id/staffinggroupallocations"
		wantQuery = map[string]string{"granularity": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocations(ctx, c, "test-id", "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocationsOptions{Granularity: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocations failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitCapacityplanStaffingrequirements", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/capacityplans/test-id/staffingrequirements"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitCapacityplanStaffingrequirements(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitCapacityplanStaffingrequirements failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitCapacityplanningLongtermrequirementsAutomaticbestmethodWeekForecast", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/capacityplanning/longtermrequirements/automaticbestmethod/weeks/test-id/forecasts/test-id"
		wantQuery = map[string]string{"granularity": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitCapacityplanningLongtermrequirementsAutomaticbestmethodWeekForecast(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitCapacityplanningLongtermrequirementsAutomaticbestmethodWeekForecastOptions{Granularity: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitCapacityplanningLongtermrequirementsAutomaticbestmethodWeekForecast failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitCapacityplans", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/capacityplans"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitCapacityplans(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitCapacityplans failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitDecisionmetricsJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/decisionmetrics/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitDecisionmetricsJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitDecisionmetricsJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitIntradayPlanninggroups", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/intraday/planninggroups"
		wantQuery = map[string]string{"date": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitIntradayPlanninggroups(ctx, c, "test-id", "test")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitIntradayPlanninggroups failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportForecastJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/mainforecast/continuousforecast/session/export/forecast/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportForecastJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportForecastJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportHistoricalJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/mainforecast/continuousforecast/session/export/historical/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportHistoricalJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportHistoricalJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportSnapshotJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/mainforecast/continuousforecast/session/export/snapshot/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportSnapshotJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportSnapshotJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitManagementunits", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/managementunits"
		wantQuery = map[string]string{"feature": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitManagementunits(ctx, c, "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitManagementunitsOptions{Feature: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitManagementunits failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitMinimumstaffingSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/minimumstaffing/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitMinimumstaffingSettings(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitMinimumstaffingSettings failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitOpportunity", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/opportunities/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitOpportunity(ctx, c, "test-id", "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitOpportunityOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitOpportunity failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitPlanninggroup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/planninggroups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitPlanninggroup(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitPlanninggroup failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitPlanninggroups", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/planninggroups"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitPlanninggroups(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitPlanninggroups failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitSchedulebid", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/schedulebids/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitSchedulebid(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitSchedulebid failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitSchedulebidGroup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/schedulebids/test-id/groups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitSchedulebidGroup(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitSchedulebidGroup failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitSchedulebidGroupPreferences", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/schedulebids/test-id/groups/test-id/preferences"
		wantQuery = map[string]string{"forceDownloadService": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitSchedulebidGroupPreferences(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitSchedulebidGroupPreferencesOptions{ForceDownloadService: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitSchedulebidGroupPreferences failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitSchedulebidGroupsSummary", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/schedulebids/test-id/groups/summary"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitSchedulebidGroupsSummary(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitSchedulebidGroupsSummary failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitSchedulebids", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/schedulebids"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitSchedulebids(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitSchedulebids failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitSchedulerSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/scheduler/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitSchedulerSettings(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitSchedulerSettings failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitSchedulingRun", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/scheduling/runs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitSchedulingRun(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitSchedulingRun failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitSchedulingRunResult", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/scheduling/runs/test-id/result"
		wantQuery = map[string]string{"expand": "val", "managementUnitIds": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitSchedulingRunResult(ctx, c, "test-id", "test-id", []string{"val"}, []string{"val"})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitSchedulingRunResult failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitSchedulingRuns", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/scheduling/runs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitSchedulingRuns(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitSchedulingRuns failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitServicegoaltemplate", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/servicegoaltemplates/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitServicegoaltemplate(ctx, c, "test-id", "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitServicegoaltemplateOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitServicegoaltemplate failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitServicegoaltemplates", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/servicegoaltemplates"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitServicegoaltemplates(ctx, c, "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitServicegoaltemplatesOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitServicegoaltemplates failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitShifttradingTradesEvaluateJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/shifttrading/trades/evaluate/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitShifttradingTradesEvaluateJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitShifttradingTradesEvaluateJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitShifttradingTradesQueryJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/shifttrading/trades/query/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitShifttradingTradesQueryJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitShifttradingTradesQueryJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitShifttradingTradesStateBulkJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/shifttrading/trades/state/bulk/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitShifttradingTradesStateBulkJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitShifttradingTradesStateBulkJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitShifttradingUnmatchedSearchJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/shifttrading/unmatched/search/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitShifttradingUnmatchedSearchJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitShifttradingUnmatchedSearchJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitShifttradingWeeksSummaryJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/shifttrading/weeks/summary/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitShifttradingWeeksSummaryJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitShifttradingWeeksSummaryJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitStaffinggroup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/staffinggroups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitStaffinggroup(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitStaffinggroup failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitStaffinggroups", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/staffinggroups"
		wantQuery = map[string]string{"managementUnitId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitStaffinggroups(ctx, c, "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitStaffinggroupsOptions{ManagementUnitId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitStaffinggroups failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitTimeofflimit", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/timeofflimits/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitTimeofflimit(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitTimeofflimit failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitTimeofflimitGranularityconversionJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/timeofflimits/test-id/granularityconversion/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitTimeofflimitGranularityconversionJob(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitTimeofflimitGranularityconversionJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitTimeofflimitGranularityconversionJobs", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/timeofflimits/test-id/granularityconversion/jobs"
		wantQuery = map[string]string{"statuses": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitTimeofflimitGranularityconversionJobs(ctx, c, "test-id", "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitTimeofflimitGranularityconversionJobsOptions{Statuses: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitTimeofflimitGranularityconversionJobs failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitTimeofflimits", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/timeofflimits"
		wantQuery = map[string]string{"managementUnitId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitTimeofflimits(ctx, c, "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitTimeofflimitsOptions{ManagementUnitId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitTimeofflimits failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitTimeoffplan", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/timeoffplans/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitTimeoffplan(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitTimeoffplan failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitTimeoffplans", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/timeoffplans"
		wantQuery = map[string]string{"managementUnitId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitTimeoffplans(ctx, c, "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitTimeoffplansOptions{ManagementUnitId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitTimeoffplans failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitUsers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/users"
		wantQuery = map[string]string{"managementUnitIds": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitUsers(ctx, c, "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitUsersOptions{ManagementUnitIds: []string{"val"}})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitUsers failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitWeekSchedule", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/schedules/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitWeekSchedule(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitWeekScheduleOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitWeekSchedule failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitWeekScheduleGenerationresults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/schedules/test-id/generationresults"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitWeekScheduleGenerationresults(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitWeekScheduleGenerationresults failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitWeekScheduleHeadcountforecast", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/schedules/test-id/headcountforecast"
		wantQuery = map[string]string{"forceDownload": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitWeekScheduleHeadcountforecast(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitWeekScheduleHeadcountforecastOptions{ForceDownload: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitWeekScheduleHeadcountforecast failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitWeekScheduleHistoryAgent", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/schedules/test-id/history/agents/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitWeekScheduleHistoryAgent(ctx, c, "test-id", "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitWeekScheduleHistoryAgent failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitWeekSchedulePerformancepredictions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/schedules/test-id/performancepredictions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitWeekSchedulePerformancepredictions(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitWeekSchedulePerformancepredictions failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitWeekSchedulePerformancepredictionsRecalculation", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/schedules/test-id/performancepredictions/recalculations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitWeekSchedulePerformancepredictionsRecalculation(ctx, c, "test-id", "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitWeekSchedulePerformancepredictionsRecalculation failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitWeekSchedules", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/schedules"
		wantQuery = map[string]string{"earliestWeekDate": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitWeekSchedules(ctx, c, "test-id", "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitWeekSchedulesOptions{EarliestWeekDate: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitWeekSchedules failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitWeekShorttermforecast", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/shorttermforecasts/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitWeekShorttermforecast(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitWeekShorttermforecastOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitWeekShorttermforecast failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitWeekShorttermforecastData", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/shorttermforecasts/test-id/data"
		wantQuery = map[string]string{"weekNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitWeekShorttermforecastData(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitWeekShorttermforecastDataOptions{WeekNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitWeekShorttermforecastData failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitWeekShorttermforecastGenerationresults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/shorttermforecasts/test-id/generationresults"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitWeekShorttermforecastGenerationresults(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitWeekShorttermforecastGenerationresults failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitWeekShorttermforecastLongtermforecastdata", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/shorttermforecasts/test-id/longtermforecastdata"
		wantQuery = map[string]string{"forceDownloadService": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitWeekShorttermforecastLongtermforecastdata(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitWeekShorttermforecastLongtermforecastdataOptions{ForceDownloadService: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitWeekShorttermforecastLongtermforecastdata failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitWeekShorttermforecastPlanninggroups", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/shorttermforecasts/test-id/planninggroups"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitWeekShorttermforecastPlanninggroups(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitWeekShorttermforecastPlanninggroups failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitWeekShorttermforecastStaffingrequirement", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/shorttermforecasts/test-id/staffingrequirement"
		wantQuery = map[string]string{"weekNumbers": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitWeekShorttermforecastStaffingrequirement(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.GetWorkforcemanagementBusinessunitWeekShorttermforecastStaffingrequirementOptions{WeekNumbers: []string{"val"}})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitWeekShorttermforecastStaffingrequirement failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitWeekShorttermforecasts", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/shorttermforecasts"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitWeekShorttermforecasts(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitWeekShorttermforecasts failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitWorkplanbid", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/workplanbids/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitWorkplanbid(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitWorkplanbid failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitWorkplanbidGroup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/workplanbids/test-id/groups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitWorkplanbidGroup(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitWorkplanbidGroup failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitWorkplanbidGroupPreferences", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/workplanbids/test-id/groups/test-id/preferences"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitWorkplanbidGroupPreferences(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitWorkplanbidGroupPreferences failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitWorkplanbidGroupsSummary", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/workplanbids/test-id/groups/summary"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitWorkplanbidGroupsSummary(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitWorkplanbidGroupsSummary failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitWorkplanbids", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/workplanbids"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitWorkplanbids(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitWorkplanbids failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunits", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits"
		wantQuery = map[string]string{"feature": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunits(ctx, c, &workforcemanagement.GetWorkforcemanagementBusinessunitsOptions{Feature: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunits failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementBusinessunitsDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/businessunits/divisionviews"
		wantQuery = map[string]string{"divisionId": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementBusinessunitsDivisionviews(ctx, c, &workforcemanagement.GetWorkforcemanagementBusinessunitsDivisionviewsOptions{DivisionId: []string{"val"}})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementBusinessunitsDivisionviews failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementCalendarDataIcs", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/calendar/data/ics"
		wantQuery = map[string]string{"calendarId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := workforcemanagement.GetWorkforcemanagementCalendarDataIcs(ctx, c, "test")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementCalendarDataIcs failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementCalendarUrlIcs", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/calendar/url/ics"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementCalendarUrlIcs(ctx, c)
		if err != nil {
			t.Fatalf("GetWorkforcemanagementCalendarUrlIcs failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementHistoricaldataBulkRemoveJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/historicaldata/bulk/remove/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementHistoricaldataBulkRemoveJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementHistoricaldataBulkRemoveJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementHistoricaldataBulkRemoveJobs", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/historicaldata/bulk/remove/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementHistoricaldataBulkRemoveJobs(ctx, c)
		if err != nil {
			t.Fatalf("GetWorkforcemanagementHistoricaldataBulkRemoveJobs failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementHistoricaldataImportstatus", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/historicaldata/importstatus"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementHistoricaldataImportstatus(ctx, c)
		if err != nil {
			t.Fatalf("GetWorkforcemanagementHistoricaldataImportstatus failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementHistoricaldataImportstatusJobId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/historicaldata/importstatus/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementHistoricaldataImportstatusJobId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementHistoricaldataImportstatusJobId failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementIntegrationsHris", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/integrations/hris"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementIntegrationsHris(ctx, c)
		if err != nil {
			t.Fatalf("GetWorkforcemanagementIntegrationsHris failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementIntegrationsHrisTimeofftypesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/integrations/hris/timeofftypes/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementIntegrationsHrisTimeofftypesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementIntegrationsHrisTimeofftypesJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunit", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunit(ctx, c, "test-id", &workforcemanagement.GetWorkforcemanagementManagementunitOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunit failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitActivitycodes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/activitycodes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitActivitycodes(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitActivitycodes failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitAdherence", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/adherence"
		wantQuery = map[string]string{"forceDownloadService": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitAdherence(ctx, c, "test-id", &workforcemanagement.GetWorkforcemanagementManagementunitAdherenceOptions{ForceDownloadService: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitAdherence failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitAgent", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/agents/test-id"
		wantQuery = map[string]string{"excludeCapabilities": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitAgent(ctx, c, "test-id", "test-id", &workforcemanagement.GetWorkforcemanagementManagementunitAgentOptions{ExcludeCapabilities: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitAgent failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitAgentShifttrades", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/agents/test-id/shifttrades"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitAgentShifttrades(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitAgentShifttrades failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitDecisionmetrics", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/decisionmetrics"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitDecisionmetrics(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitDecisionmetrics failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitSelfscheduleSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/selfschedule/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitSelfscheduleSettings(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitSelfscheduleSettings failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitShifttradesMatched", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/shifttrades/matched"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitShifttradesMatched(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitShifttradesMatched failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitShifttradesUsers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/shifttrades/users"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitShifttradesUsers(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitShifttradesUsers failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitTimeofflimit", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/timeofflimits/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitTimeofflimit(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitTimeofflimit failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitTimeofflimits", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/timeofflimits"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitTimeofflimits(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitTimeofflimits failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitTimeoffplan", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/timeoffplans/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitTimeoffplan(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitTimeoffplan failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitTimeoffplans", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/timeoffplans"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitTimeoffplans(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitTimeoffplans failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitUserTimeoffrequest", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/users/test-id/timeoffrequests/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitUserTimeoffrequest(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitUserTimeoffrequest failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitUserTimeoffrequestTimeofflimits", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/users/test-id/timeoffrequests/test-id/timeofflimits"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitUserTimeoffrequestTimeofflimits(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitUserTimeoffrequestTimeofflimits failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitUserTimeoffrequests", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/users/test-id/timeoffrequests"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitUserTimeoffrequests(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitUserTimeoffrequests failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitUsers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/users"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitUsers(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitUsers failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitWeekSchedule", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/weeks/test-id/schedules/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitWeekSchedule(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.GetWorkforcemanagementManagementunitWeekScheduleOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitWeekSchedule failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitWeekSchedules", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/weeks/test-id/schedules"
		wantQuery = map[string]string{"includeOnlyPublished": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitWeekSchedules(ctx, c, "test-id", "test-id", &workforcemanagement.GetWorkforcemanagementManagementunitWeekSchedulesOptions{IncludeOnlyPublished: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitWeekSchedules failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitWeekShifttrades", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/weeks/test-id/shifttrades"
		wantQuery = map[string]string{"evaluateMatches": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitWeekShifttrades(ctx, c, "test-id", "test-id", &workforcemanagement.GetWorkforcemanagementManagementunitWeekShifttradesOptions{EvaluateMatches: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitWeekShifttrades failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitWorkplan", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/workplans/test-id"
		wantQuery = map[string]string{"includeOnly": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitWorkplan(ctx, c, "test-id", "test-id", &workforcemanagement.GetWorkforcemanagementManagementunitWorkplanOptions{IncludeOnly: []string{"val"}})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitWorkplan failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitWorkplanrotation", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/workplanrotations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitWorkplanrotation(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitWorkplanrotation failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitWorkplanrotations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/workplanrotations"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitWorkplanrotations(ctx, c, "test-id", &workforcemanagement.GetWorkforcemanagementManagementunitWorkplanrotationsOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitWorkplanrotations failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitWorkplans", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/workplans"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitWorkplans(ctx, c, "test-id", &workforcemanagement.GetWorkforcemanagementManagementunitWorkplansOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitWorkplans failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunits", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunits(ctx, c, &workforcemanagement.GetWorkforcemanagementManagementunitsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunits failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementManagementunitsDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/managementunits/divisionviews"
		wantQuery = map[string]string{"divisionId": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementManagementunitsDivisionviews(ctx, c, &workforcemanagement.GetWorkforcemanagementManagementunitsDivisionviewsOptions{DivisionId: []string{"val"}})
		if err != nil {
			t.Fatalf("GetWorkforcemanagementManagementunitsDivisionviews failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementNotifications", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/notifications"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementNotifications(ctx, c)
		if err != nil {
			t.Fatalf("GetWorkforcemanagementNotifications failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementSchedulebidPreference", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/schedulebids/test-id/preference"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementSchedulebidPreference(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementSchedulebidPreference failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementSchedulebidSchedulesets", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/schedulebids/test-id/schedulesets"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementSchedulebidSchedulesets(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementSchedulebidSchedulesets failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementSchedulebids", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/schedulebids"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementSchedulebids(ctx, c)
		if err != nil {
			t.Fatalf("GetWorkforcemanagementSchedulebids failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementSchedulingjob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/schedulingjobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementSchedulingjob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementSchedulingjob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementSelfscheduleActivitymove", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/selfschedule/activitymoves/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementSelfscheduleActivitymove(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementSelfscheduleActivitymove failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementSelfscheduleJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/selfschedule/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementSelfscheduleJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementSelfscheduleJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementSelfscheduleOffersJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/selfschedule/offers/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementSelfscheduleOffersJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementSelfscheduleOffersJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementSelfscheduleQuery", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/selfschedule/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementSelfscheduleQuery(ctx, c)
		if err != nil {
			t.Fatalf("GetWorkforcemanagementSelfscheduleQuery failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementSelfscheduleSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/selfschedule/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementSelfscheduleSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetWorkforcemanagementSelfscheduleSettings failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementShifttrades", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/shifttrades"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementShifttrades(ctx, c)
		if err != nil {
			t.Fatalf("GetWorkforcemanagementShifttrades failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementShifttradingTradeJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/shifttrading/trades/test-id/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementShifttradingTradeJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementShifttradingTradeJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementShifttradingTradeMatchJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/shifttrading/trades/test-id/match/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementShifttradingTradeMatchJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementShifttradingTradeMatchJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementShifttradingTradeStateJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/shifttrading/trades/test-id/state/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementShifttradingTradeStateJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementShifttradingTradeStateJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementShifttradingTradesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/shifttrading/trades/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementShifttradingTradesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementShifttradingTradesJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementShifttradingTradesMineQueryJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/shifttrading/trades/mine/query/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementShifttradingTradesMineQueryJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementShifttradingTradesMineQueryJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementShrinkageJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/shrinkage/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementShrinkageJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementShrinkageJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementTeamAdherence", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/teams/test-id/adherence"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementTeamAdherence(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementTeamAdherence failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementTimeoffbalanceJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/timeoffbalance/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementTimeoffbalanceJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementTimeoffbalanceJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementTimeoffrequest", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/timeoffrequests/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementTimeoffrequest(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementTimeoffrequest failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementTimeoffrequestWaitlistpositions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/timeoffrequests/test-id/waitlistpositions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementTimeoffrequestWaitlistpositions(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementTimeoffrequestWaitlistpositions failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementTimeoffrequests", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/timeoffrequests"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementTimeoffrequests(ctx, c)
		if err != nil {
			t.Fatalf("GetWorkforcemanagementTimeoffrequests failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementTimeoffrequestsEvaluateJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/timeoffrequests/evaluate/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementTimeoffrequestsEvaluateJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementTimeoffrequestsEvaluateJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementUnavailabletimesSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/unavailabletimes/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementUnavailabletimesSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetWorkforcemanagementUnavailabletimesSettings failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementUnavailabletimesValidationJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/unavailabletimes/validation/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementUnavailabletimesValidationJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementUnavailabletimesValidationJob failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementUserWorkplanbidranks", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/users/test-id/workplanbidranks"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementUserWorkplanbidranks(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementUserWorkplanbidranks failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementWorkplanbidPreferences", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/workplanbids/test-id/preferences"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementWorkplanbidPreferences(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementWorkplanbidPreferences failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementWorkplanbidWorkplans", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/workplanbids/test-id/workplans"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementWorkplanbidWorkplans(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetWorkforcemanagementWorkplanbidWorkplans failed: %v", err)
		}
	})
	t.Run("GetWorkforcemanagementWorkplanbids", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/workforcemanagement/workplanbids"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.GetWorkforcemanagementWorkplanbids(ctx, c)
		if err != nil {
			t.Fatalf("GetWorkforcemanagementWorkplanbids failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementAdherenceAdjustment", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/adherence/adjustments/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementAdherenceAdjustment(ctx, c, "test-id", &workforcemanagement.UpdateAdherenceAdjustmentAgentRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementAdherenceAdjustment failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementAgentAdherenceAdjustment", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/agents/test-id/adherence/adjustments/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementAgentAdherenceAdjustment(ctx, c, "test-id", "test-id", &workforcemanagement.UpdateAdherenceAdjustmentAdminRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementAgentAdherenceAdjustment failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementAgentAdherenceExplanation", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/agents/test-id/adherence/explanations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementAgentAdherenceExplanation(ctx, c, "test-id", "test-id", &workforcemanagement.UpdateAdherenceExplanationStatusRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementAgentAdherenceExplanation failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementAgentUnavailabletimes", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/agents/test-id/unavailabletimes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementAgentUnavailabletimes(ctx, c, "test-id", &workforcemanagement.UpdateUnavailableTimesRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementAgentUnavailabletimes failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementAlternativeshiftsTrade", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/alternativeshifts/trades/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementAlternativeshiftsTrade(ctx, c, "test-id", &workforcemanagement.AgentUpdateAlternativeShiftTradeRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementAlternativeshiftsTrade failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementAlternativeshiftsTradesStateJobs", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/alternativeshifts/trades/state/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementAlternativeshiftsTradesStateJobs(ctx, c, &workforcemanagement.AdminBulkUpdateAlternativeShiftTradeStateRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementAlternativeshiftsTradesStateJobs failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunit", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id"
		wantQuery = map[string]string{"includeSchedulingDefaultMessageSeverities": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunit(ctx, c, "test-id", &workforcemanagement.UpdateBusinessUnitRequest{}, &workforcemanagement.PatchWorkforcemanagementBusinessunitOptions{IncludeSchedulingDefaultMessageSeverities: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunit failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitActivitycode", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activitycodes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitActivitycode(ctx, c, "test-id", "test-id", &workforcemanagement.UpdateActivityCodeRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitActivitycode failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitActivitycodesBulk", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activitycodes/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitActivitycodesBulk(ctx, c, "test-id", &workforcemanagement.BulkUpdateActivityCodeRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitActivitycodesBulk failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitActivityplan", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activityplans/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitActivityplan(ctx, c, "test-id", "test-id", &workforcemanagement.UpdateActivityPlanRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitActivityplan failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitAdherenceAdjustmentsBulk", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/adherence/adjustments/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitAdherenceAdjustmentsBulk(ctx, c, "test-id", &workforcemanagement.UpdateAdherenceAdjustmentsBulkRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitAdherenceAdjustmentsBulk failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncode", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/adherence/adjustments/reasoncodes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncode(ctx, c, "test-id", "test-id", &workforcemanagement.UpdateAdherenceAdjustmentsReasonCodeRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncode failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodesBulk", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/adherence/adjustments/reasoncodes/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodesBulk(ctx, c, "test-id", &workforcemanagement.UpdateAdherenceAdjustmentsReasonCodesBulkRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodesBulk failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitAdherenceAdjustmentsSettings", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/adherence/adjustments/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitAdherenceAdjustmentsSettings(ctx, c, "test-id", &workforcemanagement.UpdateBuAdherenceAdjustmentsSettingsRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitAdherenceAdjustmentsSettings failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitAlternativeshiftsSettings", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/alternativeshifts/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitAlternativeshiftsSettings(ctx, c, "test-id", &workforcemanagement.UpdateAlternativeShiftBuSettingsRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitAlternativeshiftsSettings failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitCapacityplan", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/capacityplans/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitCapacityplan(ctx, c, "test-id", "test-id", &workforcemanagement.UpdateCapacityPlanRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitCapacityplan failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitMinimumstaffingSettings", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/minimumstaffing/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitMinimumstaffingSettings(ctx, c, "test-id", &workforcemanagement.MinimumStaffingRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitMinimumstaffingSettings failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitOpportunity", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/opportunities/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitOpportunity(ctx, c, "test-id", "test-id", &workforcemanagement.PatchOpportunityRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitOpportunity failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitPlanninggroup", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/planninggroups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitPlanninggroup(ctx, c, "test-id", "test-id", &workforcemanagement.UpdatePlanningGroupRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitPlanninggroup failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitSchedulebid", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/schedulebids/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitSchedulebid(ctx, c, "test-id", "test-id", &workforcemanagement.UpdateScheduleBid{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitSchedulebid failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitSchedulebidGroup", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/schedulebids/test-id/groups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitSchedulebidGroup(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.ScheduleBidGroupUpdate{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitSchedulebidGroup failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitSchedulebidGroupPreferences", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/schedulebids/test-id/groups/test-id/preferences"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitSchedulebidGroupPreferences(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.AgentsBidAssignedScheduleSetOverrideRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitSchedulebidGroupPreferences failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitSchedulerSettings", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/scheduler/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitSchedulerSettings(ctx, c, "test-id", &workforcemanagement.BuSchedulerSettingsRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitSchedulerSettings failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitSchedulingRun", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/scheduling/runs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.PatchWorkforcemanagementBusinessunitSchedulingRun(ctx, c, "test-id", "test-id", &workforcemanagement.PatchBuScheduleRunRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitSchedulingRun failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitServicegoaltemplate", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/servicegoaltemplates/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitServicegoaltemplate(ctx, c, "test-id", "test-id", &workforcemanagement.UpdateServiceGoalTemplate{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitServicegoaltemplate failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitStaffinggroup", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/staffinggroups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitStaffinggroup(ctx, c, "test-id", "test-id", &workforcemanagement.UpdateStaffingGroupRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitStaffinggroup failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitTimeoffplan", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/timeoffplans/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitTimeoffplan(ctx, c, "test-id", "test-id", &workforcemanagement.BuUpdateTimeOffPlanRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitTimeoffplan failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitWorkplanbid", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/workplanbids/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitWorkplanbid(ctx, c, "test-id", "test-id", &workforcemanagement.UpdateWorkPlanBid{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitWorkplanbid failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitWorkplanbidGroup", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/workplanbids/test-id/groups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitWorkplanbidGroup(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.WorkPlanBidGroupUpdate{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitWorkplanbidGroup failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementBusinessunitWorkplanbidGroupPreferences", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/workplanbids/test-id/groups/test-id/preferences"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementBusinessunitWorkplanbidGroupPreferences(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.AgentsBidAssignedWorkPlanOverrideRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementBusinessunitWorkplanbidGroupPreferences failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementManagementunit", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementManagementunit(ctx, c, "test-id", &workforcemanagement.UpdateManagementUnitRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementManagementunit failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementManagementunitAgents", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/agents"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.PatchWorkforcemanagementManagementunitAgents(ctx, c, "test-id", &workforcemanagement.UpdateMuAgentsRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementManagementunitAgents failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementManagementunitAgentsWorkplansBulk", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/agents/workplans/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementManagementunitAgentsWorkplansBulk(ctx, c, "test-id", &workforcemanagement.UpdateMuAgentWorkPlansBatchRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementManagementunitAgentsWorkplansBulk failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementManagementunitSelfscheduleSettings", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/selfschedule/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementManagementunitSelfscheduleSettings(ctx, c, "test-id", &workforcemanagement.SelfScheduleManagementUnitSettingsRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementManagementunitSelfscheduleSettings failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementManagementunitTimeofflimit", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/timeofflimits/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementManagementunitTimeofflimit(ctx, c, "test-id", "test-id", &workforcemanagement.UpdateTimeOffLimitRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementManagementunitTimeofflimit failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementManagementunitTimeoffplan", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/timeoffplans/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementManagementunitTimeoffplan(ctx, c, "test-id", "test-id", &workforcemanagement.UpdateTimeOffPlanRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementManagementunitTimeoffplan failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementManagementunitTimeoffrequestUserIntegrationstatus", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/timeoffrequests/test-id/users/test-id/integrationstatus"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementManagementunitTimeoffrequestUserIntegrationstatus(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.SetTimeOffIntegrationStatusRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementManagementunitTimeoffrequestUserIntegrationstatus failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementManagementunitUnavailabletimesSettings", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/unavailabletimes/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementManagementunitUnavailabletimesSettings(ctx, c, "test-id", &workforcemanagement.UpdateManagementUnitsSettingsRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementManagementunitUnavailabletimesSettings failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementManagementunitUserTimeoffrequest", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/users/test-id/timeoffrequests/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementManagementunitUserTimeoffrequest(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.AdminTimeOffRequestPatch{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementManagementunitUserTimeoffrequest failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementManagementunitWeekShifttrade", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/weeks/test-id/shifttrades/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementManagementunitWeekShifttrade(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.PatchShiftTradeRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementManagementunitWeekShifttrade failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementManagementunitWorkplan", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/workplans/test-id"
		wantQuery = map[string]string{"validationMode": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementManagementunitWorkplan(ctx, c, "test-id", "test-id", &workforcemanagement.WorkPlan{}, &workforcemanagement.PatchWorkforcemanagementManagementunitWorkplanOptions{ValidationMode: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementManagementunitWorkplan failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementManagementunitWorkplanrotation", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/workplanrotations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementManagementunitWorkplanrotation(ctx, c, "test-id", "test-id", &workforcemanagement.UpdateWorkPlanRotationRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementManagementunitWorkplanrotation failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementTimeoffrequest", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/timeoffrequests/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementTimeoffrequest(ctx, c, "test-id", &workforcemanagement.AgentTimeOffRequestPatch{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementTimeoffrequest failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementTimeoffrequestsEvaluateJobStatus", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/timeoffrequests/evaluate/jobs/test-id/status"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementTimeoffrequestsEvaluateJobStatus(ctx, c, "test-id", &workforcemanagement.UpdateEvaluateTimeOffJobStatus{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementTimeoffrequestsEvaluateJobStatus failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementUnavailabletimes", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/unavailabletimes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementUnavailabletimes(ctx, c, &workforcemanagement.UpdateUnavailableTimesRequest{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementUnavailabletimes failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementUserWorkplanbidranks", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/users/test-id/workplanbidranks"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementUserWorkplanbidranks(ctx, c, "test-id", &workforcemanagement.WorkPlanBidRanks{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementUserWorkplanbidranks failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementUsersWorkplanbidranksBulk", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/users/workplanbidranks/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementUsersWorkplanbidranksBulk(ctx, c, []*workforcemanagement.WorkPlanBidRanks{{}})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementUsersWorkplanbidranksBulk failed: %v", err)
		}
	})
	t.Run("PatchWorkforcemanagementWorkplanbidPreferences", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/workforcemanagement/workplanbids/test-id/preferences"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PatchWorkforcemanagementWorkplanbidPreferences(ctx, c, "test-id", &workforcemanagement.UpdateAgentWorkPlanBiddingPreference{})
		if err != nil {
			t.Fatalf("PatchWorkforcemanagementWorkplanbidPreferences failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementAdherenceAdjustments", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/adherence/adjustments"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementAdherenceAdjustments(ctx, c, &workforcemanagement.AddAdherenceAdjustmentAgentRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementAdherenceAdjustments failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementAdherenceAdjustmentsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/adherence/adjustments/query"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementAdherenceAdjustmentsQuery(ctx, c, &workforcemanagement.AgentQueryAdherenceAdjustmentsRequest{}, &workforcemanagement.PostWorkforcemanagementAdherenceAdjustmentsQueryOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementAdherenceAdjustmentsQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementAdherenceExplanations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/adherence/explanations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementAdherenceExplanations(ctx, c, &workforcemanagement.AddAdherenceExplanationAgentRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementAdherenceExplanations failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementAdherenceExplanationsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/adherence/explanations/query"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementAdherenceExplanationsQuery(ctx, c, &workforcemanagement.AgentQueryAdherenceExplanationsRequest{}, &workforcemanagement.PostWorkforcemanagementAdherenceExplanationsQueryOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementAdherenceExplanationsQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementAdherenceHistoricalBulk", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/adherence/historical/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementAdherenceHistoricalBulk(ctx, c, &workforcemanagement.WfmHistoricalAdherenceBulkQuery{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementAdherenceHistoricalBulk failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementAgentAdherenceAdjustmentsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/agents/test-id/adherence/adjustments/query"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementAgentAdherenceAdjustmentsQuery(ctx, c, "test-id", &workforcemanagement.AgentQueryAdherenceAdjustmentsRequest{}, &workforcemanagement.PostWorkforcemanagementAgentAdherenceAdjustmentsQueryOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementAgentAdherenceAdjustmentsQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementAgentAdherenceExplanations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/agents/test-id/adherence/explanations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementAgentAdherenceExplanations(ctx, c, "test-id", &workforcemanagement.AddAdherenceExplanationAdminRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementAgentAdherenceExplanations failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementAgentAdherenceExplanationsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/agents/test-id/adherence/explanations/query"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementAgentAdherenceExplanationsQuery(ctx, c, "test-id", &workforcemanagement.AgentQueryAdherenceExplanationsRequest{}, &workforcemanagement.PostWorkforcemanagementAgentAdherenceExplanationsQueryOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementAgentAdherenceExplanationsQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementAgentUnavailabletimesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/agents/test-id/unavailabletimes/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementAgentUnavailabletimesQuery(ctx, c, "test-id", &workforcemanagement.QueryAgentUnavailableTimesRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementAgentUnavailabletimesQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementAgents", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/agents"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementAgents(ctx, c, &workforcemanagement.MoveAgentsRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementAgents failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementAgentsIntegrationsHrisQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/agents/integrations/hris/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementAgentsIntegrationsHrisQuery(ctx, c, &workforcemanagement.QueryAgentsIntegrationsRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementAgentsIntegrationsHrisQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementAgentsMeAdherenceHistoricalJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/agents/me/adherence/historical/jobs"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementAgentsMeAdherenceHistoricalJobs(ctx, c, &workforcemanagement.WfmHistoricalAdherenceQueryForAgent{}, &workforcemanagement.PostWorkforcemanagementAgentsMeAdherenceHistoricalJobsOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementAgentsMeAdherenceHistoricalJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementAgentsMePossibleworkshifts", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/agents/me/possibleworkshifts"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementAgentsMePossibleworkshifts(ctx, c, &workforcemanagement.AgentPossibleWorkShiftsRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementAgentsMePossibleworkshifts failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementAgentsOpportunitiesEnrollmentsBulkAdd", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/agents/opportunities/enrollments/bulk/add"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementAgentsOpportunitiesEnrollmentsBulkAdd(ctx, c, &workforcemanagement.AgentBulkAddOpportunityEnrollmentsRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementAgentsOpportunitiesEnrollmentsBulkAdd failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementAgentsOpportunitiesEnrollmentsBulkStatusesUpdate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/agents/opportunities/enrollments/bulk/statuses/update"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementAgentsOpportunitiesEnrollmentsBulkStatusesUpdate(ctx, c, &workforcemanagement.AgentBulkStatusUpdateOpportunityEnrollmentsRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementAgentsOpportunitiesEnrollmentsBulkStatusesUpdate failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementAgentsOpportunitiesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/agents/opportunities/query"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementAgentsOpportunitiesQuery(ctx, c, &workforcemanagement.QueryOpportunitiesRequest{}, &workforcemanagement.PostWorkforcemanagementAgentsOpportunitiesQueryOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementAgentsOpportunitiesQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementAgentschedulesManagementunitsMine", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/agentschedules/managementunits/mine"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementAgentschedulesManagementunitsMine(ctx, c, &workforcemanagement.AgentMuScheduleQuery{}, &workforcemanagement.PostWorkforcemanagementAgentschedulesManagementunitsMineOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementAgentschedulesManagementunitsMine failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementAgentschedulesMine", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/agentschedules/mine"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementAgentschedulesMine(ctx, c, &workforcemanagement.BuGetCurrentAgentScheduleRequest{}, &workforcemanagement.PostWorkforcemanagementAgentschedulesMineOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementAgentschedulesMine failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementAlternativeshiftsOffersJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/alternativeshifts/offers/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementAlternativeshiftsOffersJobs(ctx, c, &workforcemanagement.AlternativeShiftOffersRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementAlternativeshiftsOffersJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementAlternativeshiftsOffersSearchJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/alternativeshifts/offers/search/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementAlternativeshiftsOffersSearchJobs(ctx, c, &workforcemanagement.AlternativeShiftSearchOffersRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementAlternativeshiftsOffersSearchJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementAlternativeshiftsTrades", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/alternativeshifts/trades"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementAlternativeshiftsTrades(ctx, c, &workforcemanagement.CreateAlternativeShiftTradeRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementAlternativeshiftsTrades failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitActivitycodes", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activitycodes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitActivitycodes(ctx, c, "test-id", &workforcemanagement.CreateActivityCodeRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitActivitycodes failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitActivityplanDeletionsJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activityplans/test-id/deletions/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitActivityplanDeletionsJobs(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitActivityplanDeletionsJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitActivityplanOccurrenceDeletionsJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activityplans/test-id/occurrences/test-id/deletions/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitActivityplanOccurrenceDeletionsJobs(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitActivityplanOccurrenceDeletionsJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitActivityplanOccurrenceSessionUsersDeletionsJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activityplans/test-id/occurrences/test-id/sessions/test-id/users/deletions/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitActivityplanOccurrenceSessionUsersDeletionsJobs(ctx, c, "test-id", "test-id", "test-id", "test-id", &workforcemanagement.ActivityPlanDeletionSessionUserIds{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitActivityplanOccurrenceSessionUsersDeletionsJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitActivityplanOccurrenceSessionsDeletionsJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activityplans/test-id/occurrences/test-id/sessions/deletions/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitActivityplanOccurrenceSessionsDeletionsJobs(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.ActivityPlanDeletionSessionIds{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitActivityplanOccurrenceSessionsDeletionsJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitActivityplanOccurrencesDeletionsJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activityplans/test-id/occurrences/deletions/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitActivityplanOccurrencesDeletionsJobs(ctx, c, "test-id", "test-id", &workforcemanagement.ActivityPlanDeletionOccurrenceIds{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitActivityplanOccurrencesDeletionsJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitActivityplanRunsJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activityplans/test-id/runs/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitActivityplanRunsJobs(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitActivityplanRunsJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitActivityplans", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/activityplans"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitActivityplans(ctx, c, "test-id", &workforcemanagement.CreateActivityPlanRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitActivityplans failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitAdherenceAdjustmentsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/adherence/adjustments/query"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitAdherenceAdjustmentsQuery(ctx, c, "test-id", &workforcemanagement.BuQueryAdherenceAdjustmentsRequest{}, &workforcemanagement.PostWorkforcemanagementBusinessunitAdherenceAdjustmentsQueryOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitAdherenceAdjustmentsQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitAdherenceAdjustmentsQueryJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/adherence/adjustments/query/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitAdherenceAdjustmentsQueryJobs(ctx, c, "test-id", &workforcemanagement.BuQueryAdherenceAdjustmentsRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitAdherenceAdjustmentsQueryJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodes", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/adherence/adjustments/reasoncodes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodes(ctx, c, "test-id", &workforcemanagement.CreateAdherenceAdjustmentsReasonCodeRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodes failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodesBulk", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/adherence/adjustments/reasoncodes/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodesBulk(ctx, c, "test-id", &workforcemanagement.CreateAdherenceAdjustmentsReasonCodesBulkRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodesBulk failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitAdherenceExplanationsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/adherence/explanations/query"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitAdherenceExplanationsQuery(ctx, c, "test-id", &workforcemanagement.BuQueryAdherenceExplanationsRequest{}, &workforcemanagement.PostWorkforcemanagementBusinessunitAdherenceExplanationsQueryOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitAdherenceExplanationsQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitAgentschedulesSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/agentschedules/search"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitAgentschedulesSearch(ctx, c, "test-id", &workforcemanagement.BuSearchAgentSchedulesRequest{}, &workforcemanagement.PostWorkforcemanagementBusinessunitAgentschedulesSearchOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitAgentschedulesSearch failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitAlternativeshiftsTradesSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/alternativeshifts/trades/search"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitAlternativeshiftsTradesSearch(ctx, c, "test-id", &workforcemanagement.SearchAlternativeShiftTradesRequest{}, &workforcemanagement.PostWorkforcemanagementBusinessunitAlternativeshiftsTradesSearchOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitAlternativeshiftsTradesSearch failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitCapacityplanCopy", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/capacityplans/test-id/copy"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitCapacityplanCopy(ctx, c, "test-id", "test-id", &workforcemanagement.CopyCapacityPlanRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitCapacityplanCopy failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitCapacityplanRequirementGenerate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/capacityplans/test-id/requirement/generate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitCapacityplanRequirementGenerate(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitCapacityplanRequirementGenerate failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/capacityplans/test-id/staffinggroupallocations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocations(ctx, c, "test-id", "test-id", &workforcemanagement.CreateCapacityPlanStaffingGroupMetricChangeRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocations failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocationshistoryQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/capacityplans/test-id/staffinggroupallocationshistory/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocationshistoryQuery(ctx, c, "test-id", "test-id", &workforcemanagement.QueryCapacityPlanStaffingGroupMetricChangeHistory{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocationshistoryQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitCapacityplanningLongtermrequirementsAutomaticbestmethodWeekForecastForceregenerate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/capacityplanning/longtermrequirements/automaticbestmethod/weeks/test-id/forecasts/test-id/forceregenerate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitCapacityplanningLongtermrequirementsAutomaticbestmethodWeekForecastForceregenerate(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitCapacityplanningLongtermrequirementsAutomaticbestmethodWeekForecastForceregenerate failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitCapacityplans", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/capacityplans"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitCapacityplans(ctx, c, "test-id", &workforcemanagement.CapacityPlanRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitCapacityplans failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitCapacityplansBulkRemove", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/capacityplans/bulk/remove"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := workforcemanagement.PostWorkforcemanagementBusinessunitCapacityplansBulkRemove(ctx, c, "test-id", &workforcemanagement.CapacityPlanDeleteRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitCapacityplansBulkRemove failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitCapacityplansForecastUploadurls", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/capacityplans/forecast/uploadurls"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitCapacityplansForecastUploadurls(ctx, c, "test-id", &workforcemanagement.CapacityPlanForecastImportUploadRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitCapacityplansForecastUploadurls failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitDecisionmetricsUpdate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/decisionmetrics/update"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitDecisionmetricsUpdate(ctx, c, "test-id", &workforcemanagement.DecisionMetricsUpdateJobRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitDecisionmetricsUpdate failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitDecisionmetricsUpdateUploadurl", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/decisionmetrics/update/uploadurl"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitDecisionmetricsUpdateUploadurl(ctx, c, "test-id", &workforcemanagement.UploadUrlRequestBody{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitDecisionmetricsUpdateUploadurl failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitIntraday", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/intraday"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitIntraday(ctx, c, "test-id", &workforcemanagement.IntradayPlanningGroupRequest{}, &workforcemanagement.PostWorkforcemanagementBusinessunitIntradayOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitIntraday failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportForecastJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/mainforecast/continuousforecast/session/export/forecast/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportForecastJobs(ctx, c, "test-id", &workforcemanagement.AggregatedExportJobRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportForecastJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportHistoricalJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/mainforecast/continuousforecast/session/export/historical/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportHistoricalJobs(ctx, c, "test-id", &workforcemanagement.AggregatedExportJobRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportHistoricalJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportSnapshotJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/mainforecast/continuousforecast/session/export/snapshot/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportSnapshotJobs(ctx, c, "test-id", &workforcemanagement.AggregatedExportSnapshotJobRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportSnapshotJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitOpportunitiesBulkAdd", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/opportunities/bulk/add"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitOpportunitiesBulkAdd(ctx, c, "test-id", &workforcemanagement.BulkAddOpportunitiesRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitOpportunitiesBulkAdd failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitOpportunitiesBulkPublish", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/opportunities/bulk/publish"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitOpportunitiesBulkPublish(ctx, c, "test-id", &workforcemanagement.BulkOpportunitiesRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitOpportunitiesBulkPublish failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitOpportunitiesBulkRemove", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/opportunities/bulk/remove"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitOpportunitiesBulkRemove(ctx, c, "test-id", &workforcemanagement.BulkOpportunitiesRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitOpportunitiesBulkRemove failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitOpportunitiesBulkStatusesUpdate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/opportunities/bulk/statuses/update"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitOpportunitiesBulkStatusesUpdate(ctx, c, "test-id", &workforcemanagement.BulkOpportunitiesStatusUpdateRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitOpportunitiesBulkStatusesUpdate failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitOpportunitiesEnrollmentsBulkStatusesUpdate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/opportunities/enrollments/bulk/statuses/update"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitOpportunitiesEnrollmentsBulkStatusesUpdate(ctx, c, "test-id", &workforcemanagement.BulkOpportunityEnrollmentsStatusUpdateRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitOpportunitiesEnrollmentsBulkStatusesUpdate failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitOpportunitiesEnrollmentsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/opportunities/enrollments/query"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitOpportunitiesEnrollmentsQuery(ctx, c, "test-id", &workforcemanagement.QueryOpportunityEnrollmentsRequest{}, &workforcemanagement.PostWorkforcemanagementBusinessunitOpportunitiesEnrollmentsQueryOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitOpportunitiesEnrollmentsQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitOpportunitiesExternalactivitiesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/opportunities/externalactivities/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitOpportunitiesExternalactivitiesQuery(ctx, c, "test-id", &workforcemanagement.BulkOpportunitiesExternalActivitiesRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitOpportunitiesExternalactivitiesQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitOpportunitiesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/opportunities/query"
		wantQuery = map[string]string{"forceDownloadService": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitOpportunitiesQuery(ctx, c, "test-id", &workforcemanagement.QueryOpportunitiesRequest{}, &workforcemanagement.PostWorkforcemanagementBusinessunitOpportunitiesQueryOptions{ForceDownloadService: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitOpportunitiesQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitPlanninggroups", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/planninggroups"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitPlanninggroups(ctx, c, "test-id", &workforcemanagement.CreatePlanningGroupRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitPlanninggroups failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitSchedulebidCopy", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/schedulebids/test-id/copy"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitSchedulebidCopy(ctx, c, "test-id", "test-id", &workforcemanagement.CopyScheduleBid{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitSchedulebidCopy failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitSchedulebidGroups", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/schedulebids/test-id/groups"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitSchedulebidGroups(ctx, c, "test-id", "test-id", &workforcemanagement.ScheduleBidGroupCreate{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitSchedulebidGroups failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitSchedulebids", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/schedulebids"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitSchedulebids(ctx, c, "test-id", &workforcemanagement.CreateScheduleBid{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitSchedulebids failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitSchedulebidsEffectiveschedulesets", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/schedulebids/effectiveschedulesets"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitSchedulebidsEffectiveschedulesets(ctx, c, "test-id", &workforcemanagement.QueryEffectiveScheduleSetsRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitSchedulebidsEffectiveschedulesets failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitServicegoaltemplates", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/servicegoaltemplates"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitServicegoaltemplates(ctx, c, "test-id", &workforcemanagement.CreateServiceGoalTemplate{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitServicegoaltemplates failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitShifttradingTradesEvaluateJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/shifttrading/trades/evaluate/jobs"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitShifttradingTradesEvaluateJobs(ctx, c, "test-id", &workforcemanagement.EvaluateShiftTradeListJobRequest{}, &workforcemanagement.PostWorkforcemanagementBusinessunitShifttradingTradesEvaluateJobsOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitShifttradingTradesEvaluateJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitShifttradingTradesQueryJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/shifttrading/trades/query/jobs"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitShifttradingTradesQueryJobs(ctx, c, "test-id", &workforcemanagement.QueryShiftTradeListJobRequest{}, &workforcemanagement.PostWorkforcemanagementBusinessunitShifttradingTradesQueryJobsOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitShifttradingTradesQueryJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitShifttradingTradesStateBulkJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/shifttrading/trades/state/bulk/jobs"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitShifttradingTradesStateBulkJobs(ctx, c, "test-id", &workforcemanagement.BulkUpdateShiftTradeListJobRequest{}, &workforcemanagement.PostWorkforcemanagementBusinessunitShifttradingTradesStateBulkJobsOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitShifttradingTradesStateBulkJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitShifttradingUnmatchedSearchJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/shifttrading/unmatched/search/jobs"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitShifttradingUnmatchedSearchJobs(ctx, c, "test-id", &workforcemanagement.SearchUnmatchedShiftTradeListJobRequest{}, &workforcemanagement.PostWorkforcemanagementBusinessunitShifttradingUnmatchedSearchJobsOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitShifttradingUnmatchedSearchJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitShifttradingWeeksSummaryJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/shifttrading/weeks/summary/jobs"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitShifttradingWeeksSummaryJobs(ctx, c, "test-id", &workforcemanagement.QueryWeekSummaryListJobRequest{}, &workforcemanagement.PostWorkforcemanagementBusinessunitShifttradingWeeksSummaryJobsOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitShifttradingWeeksSummaryJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitStaffinggroups", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/staffinggroups"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitStaffinggroups(ctx, c, "test-id", &workforcemanagement.CreateStaffingGroupRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitStaffinggroups failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitStaffinggroupsPlanninggroupsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/staffinggroups/planninggroups/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitStaffinggroupsPlanninggroupsQuery(ctx, c, "test-id", &workforcemanagement.QueryPlanningGroupToStaffingGroupsRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitStaffinggroupsPlanninggroupsQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitStaffinggroupsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/staffinggroups/query"
		wantQuery = map[string]string{"forceDownloadService": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitStaffinggroupsQuery(ctx, c, "test-id", &workforcemanagement.QueryUserStaffingGroupListRequest{}, &workforcemanagement.PostWorkforcemanagementBusinessunitStaffinggroupsQueryOptions{ForceDownloadService: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitStaffinggroupsQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitTimeofflimitGranularityconversion", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/timeofflimits/test-id/granularityconversion"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitTimeofflimitGranularityconversion(ctx, c, "test-id", "test-id", &workforcemanagement.BuConvertTimeOffLimitGranularityJobRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitTimeofflimitGranularityconversion failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitTimeofflimitValuesImport", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/timeofflimits/test-id/values/import"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitTimeofflimitValuesImport(ctx, c, "test-id", "test-id", &workforcemanagement.BuImportTimeOffLimitValuesRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitTimeofflimitValuesImport failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitTimeofflimitValuesImportUploadurl", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/timeofflimits/test-id/values/import/uploadurl"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitTimeofflimitValuesImportUploadurl(ctx, c, "test-id", "test-id", &workforcemanagement.BuTimeOffLimitValuesImportUploadUrlRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitTimeofflimitValuesImportUploadurl failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitTimeofflimitValuesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/timeofflimits/test-id/values/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitTimeofflimitValuesQuery(ctx, c, "test-id", "test-id", &workforcemanagement.QueryTimeOffLimitValuesForGranularityRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitTimeofflimitValuesQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitTimeofflimits", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/timeofflimits"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitTimeofflimits(ctx, c, "test-id", &workforcemanagement.BuCreateTimeOffLimitRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitTimeofflimits failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitTimeofflimitsValuesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/timeofflimits/values/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitTimeofflimitsValuesQuery(ctx, c, "test-id", &workforcemanagement.QueryTimeOffLimitValuesRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitTimeofflimitsValuesQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitTimeoffplans", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/timeoffplans"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitTimeoffplans(ctx, c, "test-id", &workforcemanagement.BuCreateTimeOffPlanRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitTimeoffplans failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitUnavailabletimesSchedulesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/unavailabletimes/schedules/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitUnavailabletimesSchedulesQuery(ctx, c, "test-id", &workforcemanagement.QueryAgentScheduleUnavailableTimesRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitUnavailabletimesSchedulesQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitUnavailabletimesSettingsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/unavailabletimes/settings/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitUnavailabletimesSettingsQuery(ctx, c, "test-id", &workforcemanagement.QueryAvailabilityManagementUnitsSettingsRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitUnavailabletimesSettingsQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitWeekScheduleAgentschedulesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/schedules/test-id/agentschedules/query"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitWeekScheduleAgentschedulesQuery(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.BuQueryAgentSchedulesRequest{}, &workforcemanagement.PostWorkforcemanagementBusinessunitWeekScheduleAgentschedulesQueryOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitWeekScheduleAgentschedulesQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitWeekScheduleCopy", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/schedules/test-id/copy"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitWeekScheduleCopy(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.BuCopyScheduleRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitWeekScheduleCopy failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitWeekSchedulePerformancepredictionsRecalculations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/schedules/test-id/performancepredictions/recalculations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitWeekSchedulePerformancepredictionsRecalculations(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.WfmProcessUploadRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitWeekSchedulePerformancepredictionsRecalculations failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitWeekSchedulePerformancepredictionsRecalculationsUploadurl", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/schedules/test-id/performancepredictions/recalculations/uploadurl"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitWeekSchedulePerformancepredictionsRecalculationsUploadurl(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.UploadUrlRequestBody{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitWeekSchedulePerformancepredictionsRecalculationsUploadurl failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitWeekScheduleReschedule", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/schedules/test-id/reschedule"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitWeekScheduleReschedule(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.BuRescheduleRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitWeekScheduleReschedule failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitWeekScheduleUpdate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/schedules/test-id/update"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitWeekScheduleUpdate(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.ProcessScheduleUpdateUploadRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitWeekScheduleUpdate failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitWeekScheduleUpdateUploadurl", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/schedules/test-id/update/uploadurl"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitWeekScheduleUpdateUploadurl(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.UploadUrlRequestBody{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitWeekScheduleUpdateUploadurl failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitWeekSchedules", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/schedules"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitWeekSchedules(ctx, c, "test-id", "test-id", &workforcemanagement.BuCreateBlankScheduleRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitWeekSchedules failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitWeekSchedulesGenerate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/schedules/generate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitWeekSchedulesGenerate(ctx, c, "test-id", "test-id", &workforcemanagement.BuGenerateScheduleRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitWeekSchedulesGenerate failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitWeekSchedulesImport", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/schedules/import"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitWeekSchedulesImport(ctx, c, "test-id", "test-id", &workforcemanagement.WfmProcessUploadRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitWeekSchedulesImport failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitWeekSchedulesImportUploadurl", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/schedules/import/uploadurl"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitWeekSchedulesImportUploadurl(ctx, c, "test-id", "test-id", &workforcemanagement.UploadUrlRequestBody{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitWeekSchedulesImportUploadurl failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitWeekShorttermforecastCopy", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/shorttermforecasts/test-id/copy"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitWeekShorttermforecastCopy(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.CopyBuForecastRequest{}, &workforcemanagement.PostWorkforcemanagementBusinessunitWeekShorttermforecastCopyOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitWeekShorttermforecastCopy failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitWeekShorttermforecastsGenerate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/shorttermforecasts/generate"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitWeekShorttermforecastsGenerate(ctx, c, "test-id", "test-id", &workforcemanagement.GenerateBuForecastRequest{}, &workforcemanagement.PostWorkforcemanagementBusinessunitWeekShorttermforecastsGenerateOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitWeekShorttermforecastsGenerate failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitWeekShorttermforecastsImport", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/shorttermforecasts/import"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitWeekShorttermforecastsImport(ctx, c, "test-id", "test-id", &workforcemanagement.WfmProcessUploadRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitWeekShorttermforecastsImport failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitWeekShorttermforecastsImportUploadurl", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/weeks/test-id/shorttermforecasts/import/uploadurl"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitWeekShorttermforecastsImportUploadurl(ctx, c, "test-id", "test-id", &workforcemanagement.UploadUrlRequestBody{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitWeekShorttermforecastsImportUploadurl failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitWorkplanbidCopy", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/workplanbids/test-id/copy"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitWorkplanbidCopy(ctx, c, "test-id", "test-id", &workforcemanagement.CopyWorkPlanBid{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitWorkplanbidCopy failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitWorkplanbidGroups", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/workplanbids/test-id/groups"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitWorkplanbidGroups(ctx, c, "test-id", "test-id", &workforcemanagement.WorkPlanBidGroupCreate{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitWorkplanbidGroups failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunitWorkplanbids", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/workplanbids"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunitWorkplanbids(ctx, c, "test-id", &workforcemanagement.CreateWorkPlanBid{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunitWorkplanbids failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementBusinessunits", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/businessunits"
		wantQuery = map[string]string{"includeSchedulingDefaultMessageSeverities": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementBusinessunits(ctx, c, &workforcemanagement.CreateBusinessUnitRequest{}, &workforcemanagement.PostWorkforcemanagementBusinessunitsOptions{IncludeSchedulingDefaultMessageSeverities: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementBusinessunits failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementCalendarUrlIcs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/calendar/url/ics"
		wantQuery = map[string]string{"language": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementCalendarUrlIcs(ctx, c, &workforcemanagement.PostWorkforcemanagementCalendarUrlIcsOptions{Language: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementCalendarUrlIcs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementHistoricaldataBulkRemoveJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/historicaldata/bulk/remove/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementHistoricaldataBulkRemoveJobs(ctx, c, &workforcemanagement.HistoricalImportDeleteFilesJobRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementHistoricaldataBulkRemoveJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementHistoricaldataValidate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/historicaldata/validate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementHistoricaldataValidate(ctx, c, &workforcemanagement.ValidationServiceRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementHistoricaldataValidate failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementIntegrationsHriTimeofftypesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/integrations/hris/test-id/timeofftypes/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementIntegrationsHriTimeofftypesJobs(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostWorkforcemanagementIntegrationsHriTimeofftypesJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitAgentsWorkplansQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/agents/workplans/query"
		wantQuery = map[string]string{"forceDownloadService": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitAgentsWorkplansQuery(ctx, c, "test-id", &workforcemanagement.GetAgentsWorkPlansRequest{}, &workforcemanagement.PostWorkforcemanagementManagementunitAgentsWorkplansQueryOptions{ForceDownloadService: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitAgentsWorkplansQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitAgentschedulesSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/agentschedules/search"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitAgentschedulesSearch(ctx, c, "test-id", &workforcemanagement.BuSearchAgentSchedulesRequest{}, &workforcemanagement.PostWorkforcemanagementManagementunitAgentschedulesSearchOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitAgentschedulesSearch failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitHistoricaladherencequery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/historicaladherencequery"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitHistoricaladherencequery(ctx, c, "test-id", &workforcemanagement.WfmHistoricalAdherenceQuery{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitHistoricaladherencequery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitMove", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/move"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitMove(ctx, c, "test-id", &workforcemanagement.MoveManagementUnitRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitMove failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitSchedulesSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/schedules/search"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitSchedulesSearch(ctx, c, "test-id", &workforcemanagement.UserListScheduleRequestBody{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitSchedulesSearch failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitShrinkageJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/shrinkage/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitShrinkageJobs(ctx, c, "test-id", &workforcemanagement.WfmHistoricalShrinkageRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitShrinkageJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitTimeofflimits", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/timeofflimits"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitTimeofflimits(ctx, c, "test-id", &workforcemanagement.CreateTimeOffLimitRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitTimeofflimits failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitTimeofflimitsValuesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/timeofflimits/values/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitTimeofflimitsValuesQuery(ctx, c, "test-id", &workforcemanagement.QueryTimeOffLimitValuesRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitTimeofflimitsValuesQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitTimeoffplans", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/timeoffplans"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitTimeoffplans(ctx, c, "test-id", &workforcemanagement.CreateTimeOffPlanRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitTimeoffplans failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitTimeoffrequests", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/timeoffrequests"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitTimeoffrequests(ctx, c, "test-id", &workforcemanagement.CreateAdminTimeOffRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitTimeoffrequests failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitTimeoffrequestsEvaluateJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/timeoffrequests/evaluate/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitTimeoffrequestsEvaluateJobs(ctx, c, "test-id", &workforcemanagement.EvaluateTimeOffRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitTimeoffrequestsEvaluateJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitTimeoffrequestsIntegrationstatusQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/timeoffrequests/integrationstatus/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitTimeoffrequestsIntegrationstatusQuery(ctx, c, "test-id", &workforcemanagement.QueryTimeOffIntegrationStatusRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitTimeoffrequestsIntegrationstatusQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitTimeoffrequestsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/timeoffrequests/query"
		wantQuery = map[string]string{"forceDownloadService": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitTimeoffrequestsQuery(ctx, c, "test-id", &workforcemanagement.TimeOffRequestQueryBody{}, &workforcemanagement.PostWorkforcemanagementManagementunitTimeoffrequestsQueryOptions{ForceDownloadService: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitTimeoffrequestsQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitTimeoffrequestsWaitlistpositionsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/timeoffrequests/waitlistpositions/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitTimeoffrequestsWaitlistpositionsQuery(ctx, c, "test-id", &workforcemanagement.QueryWaitlistPositionsRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitTimeoffrequestsWaitlistpositionsQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitUserTimeoffbalanceJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/users/test-id/timeoffbalance/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitUserTimeoffbalanceJobs(ctx, c, "test-id", "test-id", &workforcemanagement.TimeOffBalanceRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitUserTimeoffbalanceJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitUserTimeoffrequestTimeoffbalanceJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/users/test-id/timeoffrequests/test-id/timeoffbalance/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitUserTimeoffrequestTimeoffbalanceJobs(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitUserTimeoffrequestTimeoffbalanceJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitUserTimeoffrequestsEstimate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/users/test-id/timeoffrequests/estimate"
		wantQuery = map[string]string{"includeOnly": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitUserTimeoffrequestsEstimate(ctx, c, "test-id", "test-id", &workforcemanagement.EstimateAvailableTimeOffRequest{}, &workforcemanagement.PostWorkforcemanagementManagementunitUserTimeoffrequestsEstimateOptions{IncludeOnly: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitUserTimeoffrequestsEstimate failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitWeekShifttradeMatch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/weeks/test-id/shifttrades/test-id/match"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitWeekShifttradeMatch(ctx, c, "test-id", "test-id", "test-id", &workforcemanagement.MatchShiftTradeRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitWeekShifttradeMatch failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitWeekShifttrades", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/weeks/test-id/shifttrades"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitWeekShifttrades(ctx, c, "test-id", "test-id", &workforcemanagement.AddShiftTradeRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitWeekShifttrades failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitWeekShifttradesSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/weeks/test-id/shifttrades/search"
		wantQuery = map[string]string{"forceDownloadService": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitWeekShifttradesSearch(ctx, c, "test-id", "test-id", &workforcemanagement.SearchShiftTradesRequest{}, &workforcemanagement.PostWorkforcemanagementManagementunitWeekShifttradesSearchOptions{ForceDownloadService: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitWeekShifttradesSearch failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitWeekShifttradesStateBulk", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/weeks/test-id/shifttrades/state/bulk"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitWeekShifttradesStateBulk(ctx, c, "test-id", "test-id", &workforcemanagement.BulkShiftTradeStateUpdateRequest{}, &workforcemanagement.PostWorkforcemanagementManagementunitWeekShifttradesStateBulkOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitWeekShifttradesStateBulk failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitWorkplanCopy", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/workplans/test-id/copy"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitWorkplanCopy(ctx, c, "test-id", "test-id", &workforcemanagement.CopyWorkPlan{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitWorkplanCopy failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitWorkplanValidate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/workplans/test-id/validate"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitWorkplanValidate(ctx, c, "test-id", "test-id", &workforcemanagement.WorkPlanValidationRequest{}, &workforcemanagement.PostWorkforcemanagementManagementunitWorkplanValidateOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitWorkplanValidate failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitWorkplanrotationCopy", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/workplanrotations/test-id/copy"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitWorkplanrotationCopy(ctx, c, "test-id", "test-id", &workforcemanagement.CopyWorkPlanRotationRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitWorkplanrotationCopy failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitWorkplanrotations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/workplanrotations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitWorkplanrotations(ctx, c, "test-id", &workforcemanagement.AddWorkPlanRotationRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitWorkplanrotations failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunitWorkplans", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/workplans"
		wantQuery = map[string]string{"validationMode": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunitWorkplans(ctx, c, "test-id", &workforcemanagement.CreateWorkPlan{}, &workforcemanagement.PostWorkforcemanagementManagementunitWorkplansOptions{ValidationMode: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunitWorkplans failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementManagementunits", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/managementunits"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementManagementunits(ctx, c, &workforcemanagement.CreateManagementUnitApiRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementManagementunits failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementNotificationsUpdate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/notifications/update"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementNotificationsUpdate(ctx, c, &workforcemanagement.UpdateNotificationsRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementNotificationsUpdate failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementSchedules", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/schedules"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementSchedules(ctx, c, &workforcemanagement.CurrentUserScheduleRequestBody{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementSchedules failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementSelfscheduleJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/selfschedule/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementSelfscheduleJobs(ctx, c, &workforcemanagement.SelfScheduleJobRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementSelfscheduleJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementSelfscheduleOffersJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/selfschedule/offers/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementSelfscheduleOffersJobs(ctx, c, &workforcemanagement.SelfScheduleOffersJobRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementSelfscheduleOffersJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementShifttradingTradeJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/shifttrading/trades/test-id/jobs"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementShifttradingTradeJobs(ctx, c, "test-id", &workforcemanagement.UpdateShiftTradeJobRequest{}, &workforcemanagement.PostWorkforcemanagementShifttradingTradeJobsOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementShifttradingTradeJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementShifttradingTradeMatchJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/shifttrading/trades/test-id/match/jobs"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementShifttradingTradeMatchJobs(ctx, c, "test-id", &workforcemanagement.MatchShiftTradeJobRequest{}, &workforcemanagement.PostWorkforcemanagementShifttradingTradeMatchJobsOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementShifttradingTradeMatchJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementShifttradingTradeStateJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/shifttrading/trades/test-id/state/jobs"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementShifttradingTradeStateJobs(ctx, c, "test-id", &workforcemanagement.UpdateShiftTradeStateJobRequest{}, &workforcemanagement.PostWorkforcemanagementShifttradingTradeStateJobsOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementShifttradingTradeStateJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementShifttradingTradesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/shifttrading/trades/jobs"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementShifttradingTradesJobs(ctx, c, &workforcemanagement.AddShiftTradeJobRequest{}, &workforcemanagement.PostWorkforcemanagementShifttradingTradesJobsOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementShifttradingTradesJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementShifttradingTradesMineQueryJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/shifttrading/trades/mine/query/jobs"
		wantQuery = map[string]string{"forceAsync": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementShifttradingTradesMineQueryJobs(ctx, c, &workforcemanagement.QueryAgentShiftTradeListJobRequest{}, &workforcemanagement.PostWorkforcemanagementShifttradingTradesMineQueryJobsOptions{ForceAsync: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementShifttradingTradesMineQueryJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementTeamAdherenceHistorical", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/teams/test-id/adherence/historical"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementTeamAdherenceHistorical(ctx, c, "test-id", &workforcemanagement.WfmHistoricalAdherenceQueryForTeams{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementTeamAdherenceHistorical failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementTeamShrinkageJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/teams/test-id/shrinkage/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementTeamShrinkageJobs(ctx, c, "test-id", &workforcemanagement.WfmHistoricalShrinkageTeamsRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementTeamShrinkageJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementTimeoffbalanceJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/timeoffbalance/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementTimeoffbalanceJobs(ctx, c, &workforcemanagement.TimeOffBalanceRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementTimeoffbalanceJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementTimeofflimitsAvailableQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/timeofflimits/available/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementTimeofflimitsAvailableQuery(ctx, c, &workforcemanagement.AvailableTimeOffRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementTimeofflimitsAvailableQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementTimeoffrequests", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/timeoffrequests"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementTimeoffrequests(ctx, c, &workforcemanagement.CreateAgentTimeOffRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementTimeoffrequests failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementTimeoffrequestsEstimate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/timeoffrequests/estimate"
		wantQuery = map[string]string{"includeOnly": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementTimeoffrequestsEstimate(ctx, c, &workforcemanagement.EstimateAvailableTimeOffRequest{}, &workforcemanagement.PostWorkforcemanagementTimeoffrequestsEstimateOptions{IncludeOnly: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementTimeoffrequestsEstimate failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementTimeoffrequestsIntegrationstatusQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/timeoffrequests/integrationstatus/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementTimeoffrequestsIntegrationstatusQuery(ctx, c, &workforcemanagement.CurrentUserTimeOffIntegrationStatusRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementTimeoffrequestsIntegrationstatusQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementUnavailabletimesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/unavailabletimes/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementUnavailabletimesQuery(ctx, c, &workforcemanagement.QueryAgentUnavailableTimesRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementUnavailabletimesQuery failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementUnavailabletimesValidationJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/unavailabletimes/validation/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementUnavailabletimesValidationJobs(ctx, c, &workforcemanagement.ValidateAgentUnavailableTimesRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementUnavailabletimesValidationJobs failed: %v", err)
		}
	})
	t.Run("PostWorkforcemanagementUsersActivity", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/workforcemanagement/users/activity"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PostWorkforcemanagementUsersActivity(ctx, c, &workforcemanagement.UsersActivityRequest{})
		if err != nil {
			t.Fatalf("PostWorkforcemanagementUsersActivity failed: %v", err)
		}
	})
	t.Run("PutWorkforcemanagementAgentIntegrationsHris", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/workforcemanagement/agents/test-id/integrations/hris"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PutWorkforcemanagementAgentIntegrationsHris(ctx, c, "test-id", &workforcemanagement.AgentIntegrationsRequest{})
		if err != nil {
			t.Fatalf("PutWorkforcemanagementAgentIntegrationsHris failed: %v", err)
		}
	})
	t.Run("PutWorkforcemanagementBusinessunitTimeofflimitValues", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/workforcemanagement/businessunits/test-id/timeofflimits/test-id/values"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PutWorkforcemanagementBusinessunitTimeofflimitValues(ctx, c, "test-id", "test-id", &workforcemanagement.BuSetTimeOffLimitValuesRequest{})
		if err != nil {
			t.Fatalf("PutWorkforcemanagementBusinessunitTimeofflimitValues failed: %v", err)
		}
	})
	t.Run("PutWorkforcemanagementManagementunitTimeofflimitValues", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/workforcemanagement/managementunits/test-id/timeofflimits/test-id/values"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PutWorkforcemanagementManagementunitTimeofflimitValues(ctx, c, "test-id", "test-id", &workforcemanagement.SetTimeOffLimitValuesRequest{})
		if err != nil {
			t.Fatalf("PutWorkforcemanagementManagementunitTimeofflimitValues failed: %v", err)
		}
	})
	t.Run("PutWorkforcemanagementSchedulebidPreference", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/workforcemanagement/schedulebids/test-id/preference"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := workforcemanagement.PutWorkforcemanagementSchedulebidPreference(ctx, c, "test-id", &workforcemanagement.UpdateAgentScheduleBiddingPreference{})
		if err != nil {
			t.Fatalf("PutWorkforcemanagementSchedulebidPreference failed: %v", err)
		}
	})
}
