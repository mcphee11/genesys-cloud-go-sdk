package analytics_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/analytics"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

func TestAnalyticsEndpoints(t *testing.T) {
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

	t.Run("DeleteAnalyticsActionsAggregatesJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/analytics/actions/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.DeleteAnalyticsActionsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAnalyticsActionsAggregatesJob failed: %v", err)
		}
	})
	t.Run("DeleteAnalyticsAgentcopilotsAggregatesJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/analytics/agentcopilots/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.DeleteAnalyticsAgentcopilotsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAnalyticsAgentcopilotsAggregatesJob failed: %v", err)
		}
	})
	t.Run("DeleteAnalyticsAgenticvirtualagentsAggregatesJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/analytics/agenticvirtualagents/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.DeleteAnalyticsAgenticvirtualagentsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAnalyticsAgenticvirtualagentsAggregatesJob failed: %v", err)
		}
	})
	t.Run("DeleteAnalyticsBotsAggregatesJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/analytics/bots/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.DeleteAnalyticsBotsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAnalyticsBotsAggregatesJob failed: %v", err)
		}
	})
	t.Run("DeleteAnalyticsCasemanagementAggregatesJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/analytics/casemanagement/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.DeleteAnalyticsCasemanagementAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAnalyticsCasemanagementAggregatesJob failed: %v", err)
		}
	})
	t.Run("DeleteAnalyticsConversationsAggregatesJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/analytics/conversations/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.DeleteAnalyticsConversationsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAnalyticsConversationsAggregatesJob failed: %v", err)
		}
	})
	t.Run("DeleteAnalyticsConversationsDetailsJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/analytics/conversations/details/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.DeleteAnalyticsConversationsDetailsJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAnalyticsConversationsDetailsJob failed: %v", err)
		}
	})
	t.Run("DeleteAnalyticsCopilotsAggregatesJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/analytics/copilots/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.DeleteAnalyticsCopilotsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAnalyticsCopilotsAggregatesJob failed: %v", err)
		}
	})
	t.Run("DeleteAnalyticsEvaluationsAggregatesJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/analytics/evaluations/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.DeleteAnalyticsEvaluationsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAnalyticsEvaluationsAggregatesJob failed: %v", err)
		}
	})
	t.Run("DeleteAnalyticsFlowexecutionsAggregatesJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/analytics/flowexecutions/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.DeleteAnalyticsFlowexecutionsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAnalyticsFlowexecutionsAggregatesJob failed: %v", err)
		}
	})
	t.Run("DeleteAnalyticsFlowsAggregatesJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/analytics/flows/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.DeleteAnalyticsFlowsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAnalyticsFlowsAggregatesJob failed: %v", err)
		}
	})
	t.Run("DeleteAnalyticsJourneysAggregatesJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/analytics/journeys/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.DeleteAnalyticsJourneysAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAnalyticsJourneysAggregatesJob failed: %v", err)
		}
	})
	t.Run("DeleteAnalyticsKnowledgeAggregatesJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/analytics/knowledge/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.DeleteAnalyticsKnowledgeAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAnalyticsKnowledgeAggregatesJob failed: %v", err)
		}
	})
	t.Run("DeleteAnalyticsKpiattributionsAggregatesJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/analytics/kpiattributions/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.DeleteAnalyticsKpiattributionsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAnalyticsKpiattributionsAggregatesJob failed: %v", err)
		}
	})
	t.Run("DeleteAnalyticsResolutionsAggregatesJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/analytics/resolutions/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.DeleteAnalyticsResolutionsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAnalyticsResolutionsAggregatesJob failed: %v", err)
		}
	})
	t.Run("DeleteAnalyticsSummariesAggregatesJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/analytics/summaries/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.DeleteAnalyticsSummariesAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAnalyticsSummariesAggregatesJob failed: %v", err)
		}
	})
	t.Run("DeleteAnalyticsSurveysAggregatesJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/analytics/surveys/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.DeleteAnalyticsSurveysAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAnalyticsSurveysAggregatesJob failed: %v", err)
		}
	})
	t.Run("DeleteAnalyticsTaskmanagementAggregatesJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/analytics/taskmanagement/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.DeleteAnalyticsTaskmanagementAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAnalyticsTaskmanagementAggregatesJob failed: %v", err)
		}
	})
	t.Run("DeleteAnalyticsTranscriptsAggregatesJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/analytics/transcripts/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.DeleteAnalyticsTranscriptsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAnalyticsTranscriptsAggregatesJob failed: %v", err)
		}
	})
	t.Run("DeleteAnalyticsUsersAggregatesJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/analytics/users/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.DeleteAnalyticsUsersAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAnalyticsUsersAggregatesJob failed: %v", err)
		}
	})
	t.Run("DeleteAnalyticsUsersDetailsJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/analytics/users/details/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.DeleteAnalyticsUsersDetailsJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAnalyticsUsersDetailsJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsActionsAggregatesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/actions/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsActionsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsActionsAggregatesJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsActionsAggregatesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/actions/aggregates/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsActionsAggregatesJobResults(ctx, c, "test-id", &analytics.GetAnalyticsActionsAggregatesJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsActionsAggregatesJobResults failed: %v", err)
		}
	})
	t.Run("GetAnalyticsAgentStatus", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/agents/test-id/status"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsAgentStatus(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsAgentStatus failed: %v", err)
		}
	})
	t.Run("GetAnalyticsAgentcopilotsAggregatesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/agentcopilots/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsAgentcopilotsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsAgentcopilotsAggregatesJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsAgentcopilotsAggregatesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/agentcopilots/aggregates/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsAgentcopilotsAggregatesJobResults(ctx, c, "test-id", &analytics.GetAnalyticsAgentcopilotsAggregatesJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsAgentcopilotsAggregatesJobResults failed: %v", err)
		}
	})
	t.Run("GetAnalyticsAgenticvirtualagentsAggregatesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/agenticvirtualagents/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsAgenticvirtualagentsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsAgenticvirtualagentsAggregatesJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsAgenticvirtualagentsAggregatesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/agenticvirtualagents/aggregates/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsAgenticvirtualagentsAggregatesJobResults(ctx, c, "test-id", &analytics.GetAnalyticsAgenticvirtualagentsAggregatesJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsAgenticvirtualagentsAggregatesJobResults failed: %v", err)
		}
	})
	t.Run("GetAnalyticsBotflowDivisionsReportingturns", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/botflows/test-id/divisions/reportingturns"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsBotflowDivisionsReportingturns(ctx, c, "test-id", &analytics.GetAnalyticsBotflowDivisionsReportingturnsOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsBotflowDivisionsReportingturns failed: %v", err)
		}
	})
	t.Run("GetAnalyticsBotflowReportingturns", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/botflows/test-id/reportingturns"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsBotflowReportingturns(ctx, c, "test-id", &analytics.GetAnalyticsBotflowReportingturnsOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsBotflowReportingturns failed: %v", err)
		}
	})
	t.Run("GetAnalyticsBotflowSessions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/botflows/test-id/sessions"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsBotflowSessions(ctx, c, "test-id", &analytics.GetAnalyticsBotflowSessionsOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsBotflowSessions failed: %v", err)
		}
	})
	t.Run("GetAnalyticsBotsAggregatesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/bots/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsBotsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsBotsAggregatesJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsBotsAggregatesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/bots/aggregates/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsBotsAggregatesJobResults(ctx, c, "test-id", &analytics.GetAnalyticsBotsAggregatesJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsBotsAggregatesJobResults failed: %v", err)
		}
	})
	t.Run("GetAnalyticsCasemanagementAggregatesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/casemanagement/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsCasemanagementAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsCasemanagementAggregatesJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsCasemanagementAggregatesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/casemanagement/aggregates/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsCasemanagementAggregatesJobResults(ctx, c, "test-id", &analytics.GetAnalyticsCasemanagementAggregatesJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsCasemanagementAggregatesJobResults failed: %v", err)
		}
	})
	t.Run("GetAnalyticsConversationDetails", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/conversations/test-id/details"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsConversationDetails(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsConversationDetails failed: %v", err)
		}
	})
	t.Run("GetAnalyticsConversationsAggregatesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/conversations/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsConversationsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsConversationsAggregatesJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsConversationsAggregatesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/conversations/aggregates/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsConversationsAggregatesJobResults(ctx, c, "test-id", &analytics.GetAnalyticsConversationsAggregatesJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsConversationsAggregatesJobResults failed: %v", err)
		}
	})
	t.Run("GetAnalyticsConversationsDetails", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/conversations/details"
		wantQuery = map[string]string{"id": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsConversationsDetails(ctx, c, &analytics.GetAnalyticsConversationsDetailsOptions{Id: []string{"val"}})
		if err != nil {
			t.Fatalf("GetAnalyticsConversationsDetails failed: %v", err)
		}
	})
	t.Run("GetAnalyticsConversationsDetailsJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/conversations/details/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsConversationsDetailsJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsConversationsDetailsJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsConversationsDetailsJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/conversations/details/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsConversationsDetailsJobResults(ctx, c, "test-id", &analytics.GetAnalyticsConversationsDetailsJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsConversationsDetailsJobResults failed: %v", err)
		}
	})
	t.Run("GetAnalyticsConversationsDetailsJobsAvailability", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/conversations/details/jobs/availability"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsConversationsDetailsJobsAvailability(ctx, c)
		if err != nil {
			t.Fatalf("GetAnalyticsConversationsDetailsJobsAvailability failed: %v", err)
		}
	})
	t.Run("GetAnalyticsCopilotsAggregatesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/copilots/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsCopilotsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsCopilotsAggregatesJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsCopilotsAggregatesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/copilots/aggregates/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsCopilotsAggregatesJobResults(ctx, c, "test-id", &analytics.GetAnalyticsCopilotsAggregatesJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsCopilotsAggregatesJobResults failed: %v", err)
		}
	})
	t.Run("GetAnalyticsDataextractionDownload", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/dataextraction/downloads/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.GetAnalyticsDataextractionDownload(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsDataextractionDownload failed: %v", err)
		}
	})
	t.Run("GetAnalyticsDataextractionDownloadsMetadata", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/dataextraction/downloads/metadata"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsDataextractionDownloadsMetadata(ctx, c, &analytics.GetAnalyticsDataextractionDownloadsMetadataOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsDataextractionDownloadsMetadata failed: %v", err)
		}
	})
	t.Run("GetAnalyticsDataretentionSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/dataretention/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsDataretentionSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetAnalyticsDataretentionSettings failed: %v", err)
		}
	})
	t.Run("GetAnalyticsEvaluationsAggregatesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/evaluations/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsEvaluationsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsEvaluationsAggregatesJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsEvaluationsAggregatesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/evaluations/aggregates/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsEvaluationsAggregatesJobResults(ctx, c, "test-id", &analytics.GetAnalyticsEvaluationsAggregatesJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsEvaluationsAggregatesJobResults failed: %v", err)
		}
	})
	t.Run("GetAnalyticsFlowexecutionsAggregatesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/flowexecutions/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsFlowexecutionsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsFlowexecutionsAggregatesJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsFlowexecutionsAggregatesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/flowexecutions/aggregates/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsFlowexecutionsAggregatesJobResults(ctx, c, "test-id", &analytics.GetAnalyticsFlowexecutionsAggregatesJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsFlowexecutionsAggregatesJobResults failed: %v", err)
		}
	})
	t.Run("GetAnalyticsFlowsAggregatesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/flows/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsFlowsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsFlowsAggregatesJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsFlowsAggregatesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/flows/aggregates/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsFlowsAggregatesJobResults(ctx, c, "test-id", &analytics.GetAnalyticsFlowsAggregatesJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsFlowsAggregatesJobResults failed: %v", err)
		}
	})
	t.Run("GetAnalyticsJourneysAggregatesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/journeys/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsJourneysAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsJourneysAggregatesJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsJourneysAggregatesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/journeys/aggregates/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsJourneysAggregatesJobResults(ctx, c, "test-id", &analytics.GetAnalyticsJourneysAggregatesJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsJourneysAggregatesJobResults failed: %v", err)
		}
	})
	t.Run("GetAnalyticsKnowledgeAggregatesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/knowledge/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsKnowledgeAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsKnowledgeAggregatesJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsKnowledgeAggregatesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/knowledge/aggregates/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsKnowledgeAggregatesJobResults(ctx, c, "test-id", &analytics.GetAnalyticsKnowledgeAggregatesJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsKnowledgeAggregatesJobResults failed: %v", err)
		}
	})
	t.Run("GetAnalyticsKpiattributionsAggregatesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/kpiattributions/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsKpiattributionsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsKpiattributionsAggregatesJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsKpiattributionsAggregatesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/kpiattributions/aggregates/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsKpiattributionsAggregatesJobResults(ctx, c, "test-id", &analytics.GetAnalyticsKpiattributionsAggregatesJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsKpiattributionsAggregatesJobResults failed: %v", err)
		}
	})
	t.Run("GetAnalyticsReportingDashboardsUser", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/reporting/dashboards/users/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsReportingDashboardsUser(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsReportingDashboardsUser failed: %v", err)
		}
	})
	t.Run("GetAnalyticsReportingDashboardsUsers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/reporting/dashboards/users"
		wantQuery = map[string]string{"sortBy": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsReportingDashboardsUsers(ctx, c, &analytics.GetAnalyticsReportingDashboardsUsersOptions{SortBy: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsReportingDashboardsUsers failed: %v", err)
		}
	})
	t.Run("GetAnalyticsReportingExports", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/reporting/exports"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsReportingExports(ctx, c, &analytics.GetAnalyticsReportingExportsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetAnalyticsReportingExports failed: %v", err)
		}
	})
	t.Run("GetAnalyticsReportingExportsMetadata", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/reporting/exports/metadata"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsReportingExportsMetadata(ctx, c)
		if err != nil {
			t.Fatalf("GetAnalyticsReportingExportsMetadata failed: %v", err)
		}
	})
	t.Run("GetAnalyticsReportingSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/reporting/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsReportingSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetAnalyticsReportingSettings failed: %v", err)
		}
	})
	t.Run("GetAnalyticsReportingSettingsDashboardsQuery", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/reporting/settings/dashboards/query"
		wantQuery = map[string]string{"dashboardAccessFilter": "test", "dashboardType": "test", "name": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsReportingSettingsDashboardsQuery(ctx, c, "test", "test", &analytics.GetAnalyticsReportingSettingsDashboardsQueryOptions{Name: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsReportingSettingsDashboardsQuery failed: %v", err)
		}
	})
	t.Run("GetAnalyticsReportingSettingsUserDashboards", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/reporting/settings/users/test-id/dashboards"
		wantQuery = map[string]string{"sortBy": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsReportingSettingsUserDashboards(ctx, c, "test-id", &analytics.GetAnalyticsReportingSettingsUserDashboardsOptions{SortBy: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsReportingSettingsUserDashboards failed: %v", err)
		}
	})
	t.Run("GetAnalyticsResolutionsAggregatesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/resolutions/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsResolutionsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsResolutionsAggregatesJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsResolutionsAggregatesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/resolutions/aggregates/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsResolutionsAggregatesJobResults(ctx, c, "test-id", &analytics.GetAnalyticsResolutionsAggregatesJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsResolutionsAggregatesJobResults failed: %v", err)
		}
	})
	t.Run("GetAnalyticsSummariesAggregatesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/summaries/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsSummariesAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsSummariesAggregatesJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsSummariesAggregatesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/summaries/aggregates/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsSummariesAggregatesJobResults(ctx, c, "test-id", &analytics.GetAnalyticsSummariesAggregatesJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsSummariesAggregatesJobResults failed: %v", err)
		}
	})
	t.Run("GetAnalyticsSurveysAggregatesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/surveys/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsSurveysAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsSurveysAggregatesJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsSurveysAggregatesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/surveys/aggregates/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsSurveysAggregatesJobResults(ctx, c, "test-id", &analytics.GetAnalyticsSurveysAggregatesJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsSurveysAggregatesJobResults failed: %v", err)
		}
	})
	t.Run("GetAnalyticsTaskmanagementAggregatesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/taskmanagement/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsTaskmanagementAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsTaskmanagementAggregatesJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsTaskmanagementAggregatesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/taskmanagement/aggregates/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsTaskmanagementAggregatesJobResults(ctx, c, "test-id", &analytics.GetAnalyticsTaskmanagementAggregatesJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsTaskmanagementAggregatesJobResults failed: %v", err)
		}
	})
	t.Run("GetAnalyticsTranscriptsAggregatesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/transcripts/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsTranscriptsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsTranscriptsAggregatesJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsTranscriptsAggregatesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/transcripts/aggregates/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsTranscriptsAggregatesJobResults(ctx, c, "test-id", &analytics.GetAnalyticsTranscriptsAggregatesJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsTranscriptsAggregatesJobResults failed: %v", err)
		}
	})
	t.Run("GetAnalyticsUsersAggregatesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/users/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsUsersAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsUsersAggregatesJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsUsersAggregatesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/users/aggregates/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsUsersAggregatesJobResults(ctx, c, "test-id", &analytics.GetAnalyticsUsersAggregatesJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsUsersAggregatesJobResults failed: %v", err)
		}
	})
	t.Run("GetAnalyticsUsersDetailsJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/users/details/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsUsersDetailsJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAnalyticsUsersDetailsJob failed: %v", err)
		}
	})
	t.Run("GetAnalyticsUsersDetailsJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/users/details/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsUsersDetailsJobResults(ctx, c, "test-id", &analytics.GetAnalyticsUsersDetailsJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAnalyticsUsersDetailsJobResults failed: %v", err)
		}
	})
	t.Run("GetAnalyticsUsersDetailsJobsAvailability", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/analytics/users/details/jobs/availability"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.GetAnalyticsUsersDetailsJobsAvailability(ctx, c)
		if err != nil {
			t.Fatalf("GetAnalyticsUsersDetailsJobsAvailability failed: %v", err)
		}
	})
	t.Run("PatchAnalyticsReportingSettings", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/analytics/reporting/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PatchAnalyticsReportingSettings(ctx, c, &analytics.AnalyticsReportingSettings{})
		if err != nil {
			t.Fatalf("PatchAnalyticsReportingSettings failed: %v", err)
		}
	})
	t.Run("PostAnalyticsActionsAggregatesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/actions/aggregates/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsActionsAggregatesJobs(ctx, c, &analytics.ActionAsyncAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsActionsAggregatesJobs failed: %v", err)
		}
	})
	t.Run("PostAnalyticsActionsAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/actions/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsActionsAggregatesQuery(ctx, c, &analytics.ActionAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsActionsAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsAgentcopilotsAggregatesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/agentcopilots/aggregates/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsAgentcopilotsAggregatesJobs(ctx, c, &analytics.AgentCopilotAsyncAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsAgentcopilotsAggregatesJobs failed: %v", err)
		}
	})
	t.Run("PostAnalyticsAgentcopilotsAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/agentcopilots/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsAgentcopilotsAggregatesQuery(ctx, c, &analytics.AgentCopilotAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsAgentcopilotsAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsAgenticvirtualagentsAggregatesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/agenticvirtualagents/aggregates/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsAgenticvirtualagentsAggregatesJobs(ctx, c, &analytics.AgenticVirtualAgentAsyncAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsAgenticvirtualagentsAggregatesJobs failed: %v", err)
		}
	})
	t.Run("PostAnalyticsAgenticvirtualagentsAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/agenticvirtualagents/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsAgenticvirtualagentsAggregatesQuery(ctx, c, &analytics.AgenticVirtualAgentAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsAgenticvirtualagentsAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsAgentsStatusCounts", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/agents/status/counts"
		wantQuery = map[string]string{"groupBy": "val"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsAgentsStatusCounts(ctx, c, &analytics.AgentStateCountsRequest{}, &analytics.PostAnalyticsAgentsStatusCountsOptions{GroupBy: []string{"val"}})
		if err != nil {
			t.Fatalf("PostAnalyticsAgentsStatusCounts failed: %v", err)
		}
	})
	t.Run("PostAnalyticsAgentsStatusQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/agents/status/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsAgentsStatusQuery(ctx, c, &analytics.AgentStateQueryRequest{})
		if err != nil {
			t.Fatalf("PostAnalyticsAgentsStatusQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsBotsAggregatesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/bots/aggregates/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsBotsAggregatesJobs(ctx, c, &analytics.BotAsyncAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsBotsAggregatesJobs failed: %v", err)
		}
	})
	t.Run("PostAnalyticsBotsAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/bots/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsBotsAggregatesQuery(ctx, c, &analytics.BotAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsBotsAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsCasemanagementAggregatesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/casemanagement/aggregates/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsCasemanagementAggregatesJobs(ctx, c, &analytics.CaseManagementAsyncAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsCasemanagementAggregatesJobs failed: %v", err)
		}
	})
	t.Run("PostAnalyticsCasemanagementAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/casemanagement/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsCasemanagementAggregatesQuery(ctx, c, &analytics.CaseManagementAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsCasemanagementAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsConversationDetailsProperties", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/conversations/test-id/details/properties"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsConversationDetailsProperties(ctx, c, "test-id", &analytics.PropertyIndexRequest{})
		if err != nil {
			t.Fatalf("PostAnalyticsConversationDetailsProperties failed: %v", err)
		}
	})
	t.Run("PostAnalyticsConversationsActivityQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/conversations/activity/query"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsConversationsActivityQuery(ctx, c, &analytics.ConversationActivityQuery{}, &analytics.PostAnalyticsConversationsActivityQueryOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("PostAnalyticsConversationsActivityQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsConversationsAggregatesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/conversations/aggregates/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsConversationsAggregatesJobs(ctx, c, &analytics.ConversationAsyncAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsConversationsAggregatesJobs failed: %v", err)
		}
	})
	t.Run("PostAnalyticsConversationsAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/conversations/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsConversationsAggregatesQuery(ctx, c, &analytics.ConversationAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsConversationsAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsConversationsDetailsJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/conversations/details/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsConversationsDetailsJobs(ctx, c, &analytics.AsyncConversationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsConversationsDetailsJobs failed: %v", err)
		}
	})
	t.Run("PostAnalyticsConversationsDetailsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/conversations/details/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsConversationsDetailsQuery(ctx, c, &analytics.ConversationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsConversationsDetailsQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsCopilotsAggregatesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/copilots/aggregates/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsCopilotsAggregatesJobs(ctx, c, &analytics.CopilotAsyncAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsCopilotsAggregatesJobs failed: %v", err)
		}
	})
	t.Run("PostAnalyticsCopilotsAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/copilots/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsCopilotsAggregatesQuery(ctx, c, &analytics.CopilotAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsCopilotsAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsDataextractionDownloadsBulk", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/dataextraction/downloads/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsDataextractionDownloadsBulk(ctx, c, &analytics.DownloadServiceRequest{})
		if err != nil {
			t.Fatalf("PostAnalyticsDataextractionDownloadsBulk failed: %v", err)
		}
	})
	t.Run("PostAnalyticsEvaluationsAggregatesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/evaluations/aggregates/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsEvaluationsAggregatesJobs(ctx, c, &analytics.EvaluationAsyncAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsEvaluationsAggregatesJobs failed: %v", err)
		}
	})
	t.Run("PostAnalyticsEvaluationsAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/evaluations/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsEvaluationsAggregatesQuery(ctx, c, &analytics.EvaluationAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsEvaluationsAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsFlowexecutionsAggregatesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/flowexecutions/aggregates/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsFlowexecutionsAggregatesJobs(ctx, c, &analytics.FlowExecutionAsyncAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsFlowexecutionsAggregatesJobs failed: %v", err)
		}
	})
	t.Run("PostAnalyticsFlowexecutionsAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/flowexecutions/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsFlowexecutionsAggregatesQuery(ctx, c, &analytics.FlowExecutionAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsFlowexecutionsAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsFlowsActivityQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/flows/activity/query"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsFlowsActivityQuery(ctx, c, &analytics.FlowActivityQuery{}, &analytics.PostAnalyticsFlowsActivityQueryOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("PostAnalyticsFlowsActivityQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsFlowsAggregatesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/flows/aggregates/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsFlowsAggregatesJobs(ctx, c, &analytics.FlowAsyncAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsFlowsAggregatesJobs failed: %v", err)
		}
	})
	t.Run("PostAnalyticsFlowsAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/flows/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsFlowsAggregatesQuery(ctx, c, &analytics.FlowAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsFlowsAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsFlowsObservationsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/flows/observations/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsFlowsObservationsQuery(ctx, c, &analytics.FlowObservationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsFlowsObservationsQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsJourneysAggregatesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/journeys/aggregates/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsJourneysAggregatesJobs(ctx, c, &analytics.JourneyAsyncAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsJourneysAggregatesJobs failed: %v", err)
		}
	})
	t.Run("PostAnalyticsJourneysAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/journeys/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsJourneysAggregatesQuery(ctx, c, &analytics.JourneyAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsJourneysAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsKnowledgeAggregatesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/knowledge/aggregates/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsKnowledgeAggregatesJobs(ctx, c, &analytics.KnowledgeAsyncAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsKnowledgeAggregatesJobs failed: %v", err)
		}
	})
	t.Run("PostAnalyticsKnowledgeAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/knowledge/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsKnowledgeAggregatesQuery(ctx, c, &analytics.KnowledgeAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsKnowledgeAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsKpiattributionsAggregatesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/kpiattributions/aggregates/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsKpiattributionsAggregatesJobs(ctx, c, &analytics.KpiAttributionAsyncAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsKpiattributionsAggregatesJobs failed: %v", err)
		}
	})
	t.Run("PostAnalyticsKpiattributionsAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/kpiattributions/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsKpiattributionsAggregatesQuery(ctx, c, &analytics.KpiAttributionAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsKpiattributionsAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsQueuesObservationsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/queues/observations/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsQueuesObservationsQuery(ctx, c, &analytics.QueueObservationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsQueuesObservationsQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsRatelimitsAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/ratelimits/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsRatelimitsAggregatesQuery(ctx, c, &analytics.RateLimitAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsRatelimitsAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsReportingDashboardsUsersBulkRemove", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/reporting/dashboards/users/bulk/remove"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.PostAnalyticsReportingDashboardsUsersBulkRemove(ctx, c, []string{"test"})
		if err != nil {
			t.Fatalf("PostAnalyticsReportingDashboardsUsersBulkRemove failed: %v", err)
		}
	})
	t.Run("PostAnalyticsReportingExports", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/reporting/exports"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsReportingExports(ctx, c, &analytics.ReportingExportJobRequest{})
		if err != nil {
			t.Fatalf("PostAnalyticsReportingExports failed: %v", err)
		}
	})
	t.Run("PostAnalyticsReportingSettingsDashboardsBulkRemove", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/reporting/settings/dashboards/bulk/remove"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := analytics.PostAnalyticsReportingSettingsDashboardsBulkRemove(ctx, c, &analytics.DashboardConfigurationBulkRequest{})
		if err != nil {
			t.Fatalf("PostAnalyticsReportingSettingsDashboardsBulkRemove failed: %v", err)
		}
	})
	t.Run("PostAnalyticsReportingSettingsDashboardsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/reporting/settings/dashboards/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsReportingSettingsDashboardsQuery(ctx, c, &analytics.DashboardConfigurationQueryRequest{})
		if err != nil {
			t.Fatalf("PostAnalyticsReportingSettingsDashboardsQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsResolutionsAggregatesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/resolutions/aggregates/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsResolutionsAggregatesJobs(ctx, c, &analytics.ResolutionAsyncAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsResolutionsAggregatesJobs failed: %v", err)
		}
	})
	t.Run("PostAnalyticsResolutionsAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/resolutions/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsResolutionsAggregatesQuery(ctx, c, &analytics.ResolutionAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsResolutionsAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsRoutingActivityQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/routing/activity/query"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsRoutingActivityQuery(ctx, c, &analytics.RoutingActivityQuery{}, &analytics.PostAnalyticsRoutingActivityQueryOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("PostAnalyticsRoutingActivityQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsSummariesAggregatesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/summaries/aggregates/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsSummariesAggregatesJobs(ctx, c, &analytics.SummaryAsyncAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsSummariesAggregatesJobs failed: %v", err)
		}
	})
	t.Run("PostAnalyticsSummariesAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/summaries/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsSummariesAggregatesQuery(ctx, c, &analytics.SummaryAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsSummariesAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsSurveysAggregatesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/surveys/aggregates/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsSurveysAggregatesJobs(ctx, c, &analytics.SurveyAsyncAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsSurveysAggregatesJobs failed: %v", err)
		}
	})
	t.Run("PostAnalyticsSurveysAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/surveys/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsSurveysAggregatesQuery(ctx, c, &analytics.SurveyAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsSurveysAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsTaskmanagementAggregatesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/taskmanagement/aggregates/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsTaskmanagementAggregatesJobs(ctx, c, &analytics.TaskManagementAsyncAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsTaskmanagementAggregatesJobs failed: %v", err)
		}
	})
	t.Run("PostAnalyticsTaskmanagementAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/taskmanagement/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsTaskmanagementAggregatesQuery(ctx, c, &analytics.TaskManagementAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsTaskmanagementAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsTaskmanagementMetricsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/taskmanagement/metrics/query"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsTaskmanagementMetricsQuery(ctx, c, &analytics.TaskManagementObservationQuery{}, &analytics.PostAnalyticsTaskmanagementMetricsQueryOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostAnalyticsTaskmanagementMetricsQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsTeamsActivityQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/teams/activity/query"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsTeamsActivityQuery(ctx, c, &analytics.TeamActivityQuery{}, &analytics.PostAnalyticsTeamsActivityQueryOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("PostAnalyticsTeamsActivityQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsTranscriptsAggregatesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/transcripts/aggregates/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsTranscriptsAggregatesJobs(ctx, c, &analytics.TranscriptAsyncAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsTranscriptsAggregatesJobs failed: %v", err)
		}
	})
	t.Run("PostAnalyticsTranscriptsAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/transcripts/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsTranscriptsAggregatesQuery(ctx, c, &analytics.TranscriptAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsTranscriptsAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsUsersActivityQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/users/activity/query"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsUsersActivityQuery(ctx, c, &analytics.UserActivityQuery{}, &analytics.PostAnalyticsUsersActivityQueryOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("PostAnalyticsUsersActivityQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsUsersAggregatesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/users/aggregates/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsUsersAggregatesJobs(ctx, c, &analytics.UserAsyncAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsUsersAggregatesJobs failed: %v", err)
		}
	})
	t.Run("PostAnalyticsUsersAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/users/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsUsersAggregatesQuery(ctx, c, &analytics.UserAggregationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsUsersAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsUsersDetailsJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/users/details/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsUsersDetailsJobs(ctx, c, &analytics.AsyncUserDetailsQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsUsersDetailsJobs failed: %v", err)
		}
	})
	t.Run("PostAnalyticsUsersDetailsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/users/details/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsUsersDetailsQuery(ctx, c, &analytics.UserDetailsQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsUsersDetailsQuery failed: %v", err)
		}
	})
	t.Run("PostAnalyticsUsersObservationsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/analytics/users/observations/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PostAnalyticsUsersObservationsQuery(ctx, c, &analytics.UserObservationQuery{})
		if err != nil {
			t.Fatalf("PostAnalyticsUsersObservationsQuery failed: %v", err)
		}
	})
	t.Run("PutAnalyticsDataretentionSettings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/analytics/dataretention/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := analytics.PutAnalyticsDataretentionSettings(ctx, c, &analytics.UpdateAnalyticsDataRetentionRequest{})
		if err != nil {
			t.Fatalf("PutAnalyticsDataretentionSettings failed: %v", err)
		}
	})
}
