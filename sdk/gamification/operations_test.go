package gamification_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/gamification"
)

func TestGamificationEndpoints(t *testing.T) {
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

	t.Run("DeleteEmployeeperformanceExternalmetricsDefinition", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/employeeperformance/externalmetrics/definitions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := gamification.DeleteEmployeeperformanceExternalmetricsDefinition(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteEmployeeperformanceExternalmetricsDefinition failed: %v", err)
		}
	})
	t.Run("DeleteGamificationContest", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/gamification/contests/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := gamification.DeleteGamificationContest(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteGamificationContest failed: %v", err)
		}
	})
	t.Run("GetEmployeeperformanceExternalmetricsDefinition", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/employeeperformance/externalmetrics/definitions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetEmployeeperformanceExternalmetricsDefinition(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetEmployeeperformanceExternalmetricsDefinition failed: %v", err)
		}
	})
	t.Run("GetEmployeeperformanceExternalmetricsDefinitions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/employeeperformance/externalmetrics/definitions"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetEmployeeperformanceExternalmetricsDefinitions(ctx, c, &gamification.GetEmployeeperformanceExternalmetricsDefinitionsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetEmployeeperformanceExternalmetricsDefinitions failed: %v", err)
		}
	})
	t.Run("GetGamificationContest", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/contests/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationContest(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetGamificationContest failed: %v", err)
		}
	})
	t.Run("GetGamificationContestAgentsScores", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/contests/test-id/agents/scores"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationContestAgentsScores(ctx, c, "test-id", &gamification.GetGamificationContestAgentsScoresOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetGamificationContestAgentsScores failed: %v", err)
		}
	})
	t.Run("GetGamificationContestAgentsScoresMe", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/contests/test-id/agents/scores/me"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationContestAgentsScoresMe(ctx, c, "test-id", &gamification.GetGamificationContestAgentsScoresMeOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetGamificationContestAgentsScoresMe failed: %v", err)
		}
	})
	t.Run("GetGamificationContestAgentsScoresTrends", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/contests/test-id/agents/scores/trends"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationContestAgentsScoresTrends(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetGamificationContestAgentsScoresTrends failed: %v", err)
		}
	})
	t.Run("GetGamificationContestAgentsScoresTrendsMe", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/contests/test-id/agents/scores/trends/me"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationContestAgentsScoresTrendsMe(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetGamificationContestAgentsScoresTrendsMe failed: %v", err)
		}
	})
	t.Run("GetGamificationContestPrizeimage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/contests/test-id/prizeimages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationContestPrizeimage(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetGamificationContestPrizeimage failed: %v", err)
		}
	})
	t.Run("GetGamificationContests", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/contests"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationContests(ctx, c, &gamification.GetGamificationContestsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetGamificationContests failed: %v", err)
		}
	})
	t.Run("GetGamificationContestsMe", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/contests/me"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationContestsMe(ctx, c, &gamification.GetGamificationContestsMeOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetGamificationContestsMe failed: %v", err)
		}
	})
	t.Run("GetGamificationInsights", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/insights"
		wantQuery = map[string]string{"comparativePeriodStartWorkday": "test", "filterId": "test", "filterType": "test", "granularity": "test", "pageSize": "1", "primaryPeriodStartWorkday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationInsights(ctx, c, "test", "test", "test", "test", "test", &gamification.GetGamificationInsightsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetGamificationInsights failed: %v", err)
		}
	})
	t.Run("GetGamificationInsightsDetails", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/insights/details"
		wantQuery = map[string]string{"comparativePeriodStartWorkday": "test", "filterId": "test", "filterType": "test", "granularity": "test", "primaryPeriodStartWorkday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationInsightsDetails(ctx, c, "test", "test", "test", "test", "test")
		if err != nil {
			t.Fatalf("GetGamificationInsightsDetails failed: %v", err)
		}
	})
	t.Run("GetGamificationInsightsGroupsTrends", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/insights/groups/trends"
		wantQuery = map[string]string{"comparativePeriodEndWorkday": "test", "comparativePeriodStartWorkday": "test", "filterId": "test", "filterType": "test", "granularity": "test", "primaryPeriodEndWorkday": "test", "primaryPeriodStartWorkday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationInsightsGroupsTrends(ctx, c, "test", "test", "test", "test", "test", "test", "test")
		if err != nil {
			t.Fatalf("GetGamificationInsightsGroupsTrends failed: %v", err)
		}
	})
	t.Run("GetGamificationInsightsGroupsTrendsAll", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/insights/groups/trends/all"
		wantQuery = map[string]string{"comparativePeriodEndWorkday": "test", "comparativePeriodStartWorkday": "test", "filterId": "test", "filterType": "test", "granularity": "test", "primaryPeriodEndWorkday": "test", "primaryPeriodStartWorkday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationInsightsGroupsTrendsAll(ctx, c, "test", "test", "test", "test", "test", "test", "test")
		if err != nil {
			t.Fatalf("GetGamificationInsightsGroupsTrendsAll failed: %v", err)
		}
	})
	t.Run("GetGamificationInsightsManagers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/insights/managers"
		wantQuery = map[string]string{"filterId": "test", "filterType": "test", "granularity": "test", "pageSize": "1", "startWorkday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationInsightsManagers(ctx, c, "test", "test", "test", "test", &gamification.GetGamificationInsightsManagersOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetGamificationInsightsManagers failed: %v", err)
		}
	})
	t.Run("GetGamificationInsightsMembers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/insights/members"
		wantQuery = map[string]string{"filterId": "test", "filterType": "test", "granularity": "test", "reportsTo": "test", "startWorkday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationInsightsMembers(ctx, c, "test", "test", "test", "test", &gamification.GetGamificationInsightsMembersOptions{ReportsTo: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGamificationInsightsMembers failed: %v", err)
		}
	})
	t.Run("GetGamificationInsightsRankings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/insights/rankings"
		wantQuery = map[string]string{"comparativePeriodStartWorkday": "test", "filterId": "test", "filterType": "test", "granularity": "test", "primaryPeriodStartWorkday": "test", "sortKey": "test", "sortMetricId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationInsightsRankings(ctx, c, "test", "test", "test", "test", "test", "test", &gamification.GetGamificationInsightsRankingsOptions{SortMetricId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGamificationInsightsRankings failed: %v", err)
		}
	})
	t.Run("GetGamificationInsightsTrends", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/insights/trends"
		wantQuery = map[string]string{"comparativePeriodEndWorkday": "test", "comparativePeriodStartWorkday": "test", "filterId": "test", "filterType": "test", "granularity": "test", "primaryPeriodEndWorkday": "test", "primaryPeriodStartWorkday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationInsightsTrends(ctx, c, "test", "test", "test", "test", "test", "test", "test")
		if err != nil {
			t.Fatalf("GetGamificationInsightsTrends failed: %v", err)
		}
	})
	t.Run("GetGamificationInsightsUserDetails", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/insights/users/test-id/details"
		wantQuery = map[string]string{"comparativePeriodStartWorkday": "test", "filterId": "test", "filterType": "test", "granularity": "test", "primaryPeriodStartWorkday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationInsightsUserDetails(ctx, c, "test-id", "test", "test", "test", "test", "test")
		if err != nil {
			t.Fatalf("GetGamificationInsightsUserDetails failed: %v", err)
		}
	})
	t.Run("GetGamificationInsightsUserTrends", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/insights/users/test-id/trends"
		wantQuery = map[string]string{"comparativePeriodEndWorkday": "test", "comparativePeriodStartWorkday": "test", "filterId": "test", "filterType": "test", "granularity": "test", "primaryPeriodEndWorkday": "test", "primaryPeriodStartWorkday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationInsightsUserTrends(ctx, c, "test-id", "test", "test", "test", "test", "test", "test", "test")
		if err != nil {
			t.Fatalf("GetGamificationInsightsUserTrends failed: %v", err)
		}
	})
	t.Run("GetGamificationLeaderboard", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/leaderboard"
		wantQuery = map[string]string{"endWorkday": "test", "metricId": "test", "startWorkday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationLeaderboard(ctx, c, "test", "test", &gamification.GetGamificationLeaderboardOptions{MetricId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGamificationLeaderboard failed: %v", err)
		}
	})
	t.Run("GetGamificationLeaderboardAll", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/leaderboard/all"
		wantQuery = map[string]string{"endWorkday": "test", "filterId": "test", "filterType": "test", "metricId": "test", "startWorkday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationLeaderboardAll(ctx, c, "test", "test", "test", "test", &gamification.GetGamificationLeaderboardAllOptions{MetricId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGamificationLeaderboardAll failed: %v", err)
		}
	})
	t.Run("GetGamificationLeaderboardAllBestpoints", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/leaderboard/all/bestpoints"
		wantQuery = map[string]string{"filterId": "test", "filterType": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationLeaderboardAllBestpoints(ctx, c, "test", "test")
		if err != nil {
			t.Fatalf("GetGamificationLeaderboardAllBestpoints failed: %v", err)
		}
	})
	t.Run("GetGamificationLeaderboardBestpoints", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/leaderboard/bestpoints"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationLeaderboardBestpoints(ctx, c)
		if err != nil {
			t.Fatalf("GetGamificationLeaderboardBestpoints failed: %v", err)
		}
	})
	t.Run("GetGamificationMetricdefinition", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/metricdefinitions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationMetricdefinition(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetGamificationMetricdefinition failed: %v", err)
		}
	})
	t.Run("GetGamificationMetricdefinitions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/metricdefinitions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationMetricdefinitions(ctx, c)
		if err != nil {
			t.Fatalf("GetGamificationMetricdefinitions failed: %v", err)
		}
	})
	t.Run("GetGamificationProfile", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/profiles/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationProfile(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetGamificationProfile failed: %v", err)
		}
	})
	t.Run("GetGamificationProfileMembers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/profiles/test-id/members"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationProfileMembers(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetGamificationProfileMembers failed: %v", err)
		}
	})
	t.Run("GetGamificationProfileMetric", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/profiles/test-id/metrics/test-id"
		wantQuery = map[string]string{"workday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationProfileMetric(ctx, c, "test-id", "test-id", &gamification.GetGamificationProfileMetricOptions{Workday: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGamificationProfileMetric failed: %v", err)
		}
	})
	t.Run("GetGamificationProfileMetrics", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/profiles/test-id/metrics"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationProfileMetrics(ctx, c, "test-id", &gamification.GetGamificationProfileMetricsOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetGamificationProfileMetrics failed: %v", err)
		}
	})
	t.Run("GetGamificationProfileMetricsObjectivedetails", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/profiles/test-id/metrics/objectivedetails"
		wantQuery = map[string]string{"workday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationProfileMetricsObjectivedetails(ctx, c, "test-id", &gamification.GetGamificationProfileMetricsObjectivedetailsOptions{Workday: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGamificationProfileMetricsObjectivedetails failed: %v", err)
		}
	})
	t.Run("GetGamificationProfiles", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/profiles"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationProfiles(ctx, c)
		if err != nil {
			t.Fatalf("GetGamificationProfiles failed: %v", err)
		}
	})
	t.Run("GetGamificationProfilesUser", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/profiles/users/test-id"
		wantQuery = map[string]string{"workday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationProfilesUser(ctx, c, "test-id", &gamification.GetGamificationProfilesUserOptions{Workday: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGamificationProfilesUser failed: %v", err)
		}
	})
	t.Run("GetGamificationProfilesUsersMe", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/profiles/users/me"
		wantQuery = map[string]string{"workday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationProfilesUsersMe(ctx, c, &gamification.GetGamificationProfilesUsersMeOptions{Workday: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGamificationProfilesUsersMe failed: %v", err)
		}
	})
	t.Run("GetGamificationScorecards", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/scorecards"
		wantQuery = map[string]string{"expand": "val", "workday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationScorecards(ctx, c, "test", &gamification.GetGamificationScorecardsOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetGamificationScorecards failed: %v", err)
		}
	})
	t.Run("GetGamificationScorecardsAttendance", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/scorecards/attendance"
		wantQuery = map[string]string{"endWorkday": "test", "startWorkday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationScorecardsAttendance(ctx, c, "test", "test")
		if err != nil {
			t.Fatalf("GetGamificationScorecardsAttendance failed: %v", err)
		}
	})
	t.Run("GetGamificationScorecardsBestpoints", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/scorecards/bestpoints"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationScorecardsBestpoints(ctx, c)
		if err != nil {
			t.Fatalf("GetGamificationScorecardsBestpoints failed: %v", err)
		}
	})
	t.Run("GetGamificationScorecardsPointsAlltime", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/scorecards/points/alltime"
		wantQuery = map[string]string{"endWorkday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationScorecardsPointsAlltime(ctx, c, "test")
		if err != nil {
			t.Fatalf("GetGamificationScorecardsPointsAlltime failed: %v", err)
		}
	})
	t.Run("GetGamificationScorecardsPointsAverage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/scorecards/points/average"
		wantQuery = map[string]string{"workday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationScorecardsPointsAverage(ctx, c, "test")
		if err != nil {
			t.Fatalf("GetGamificationScorecardsPointsAverage failed: %v", err)
		}
	})
	t.Run("GetGamificationScorecardsPointsTrends", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/scorecards/points/trends"
		wantQuery = map[string]string{"dayOfWeek": "test", "endWorkday": "test", "startWorkday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationScorecardsPointsTrends(ctx, c, "test", "test", &gamification.GetGamificationScorecardsPointsTrendsOptions{DayOfWeek: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGamificationScorecardsPointsTrends failed: %v", err)
		}
	})
	t.Run("GetGamificationScorecardsProfileMetricUserValuesTrends", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/scorecards/profiles/test-id/metrics/test-id/users/test-id/values/trends"
		wantQuery = map[string]string{"endWorkday": "test", "referenceWorkday": "test", "startWorkday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationScorecardsProfileMetricUserValuesTrends(ctx, c, "test-id", "test-id", "test-id", "test", "test", &gamification.GetGamificationScorecardsProfileMetricUserValuesTrendsOptions{ReferenceWorkday: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGamificationScorecardsProfileMetricUserValuesTrends failed: %v", err)
		}
	})
	t.Run("GetGamificationScorecardsProfileMetricUsersValuesTrends", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/scorecards/profiles/test-id/metrics/test-id/users/values/trends"
		wantQuery = map[string]string{"endWorkday": "test", "filterId": "test", "filterType": "test", "startWorkday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationScorecardsProfileMetricUsersValuesTrends(ctx, c, "test-id", "test-id", "test", "test", "test", &gamification.GetGamificationScorecardsProfileMetricUsersValuesTrendsOptions{FilterId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGamificationScorecardsProfileMetricUsersValuesTrends failed: %v", err)
		}
	})
	t.Run("GetGamificationScorecardsProfileMetricValuesTrends", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/scorecards/profiles/test-id/metrics/test-id/values/trends"
		wantQuery = map[string]string{"endWorkday": "test", "filterType": "test", "startWorkday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationScorecardsProfileMetricValuesTrends(ctx, c, "test-id", "test-id", "test", "test", &gamification.GetGamificationScorecardsProfileMetricValuesTrendsOptions{FilterType: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGamificationScorecardsProfileMetricValuesTrends failed: %v", err)
		}
	})
	t.Run("GetGamificationScorecardsUser", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/scorecards/users/test-id"
		wantQuery = map[string]string{"expand": "val", "workday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationScorecardsUser(ctx, c, "test-id", "test", &gamification.GetGamificationScorecardsUserOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetGamificationScorecardsUser failed: %v", err)
		}
	})
	t.Run("GetGamificationScorecardsUserAttendance", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/scorecards/users/test-id/attendance"
		wantQuery = map[string]string{"endWorkday": "test", "startWorkday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationScorecardsUserAttendance(ctx, c, "test-id", "test", "test")
		if err != nil {
			t.Fatalf("GetGamificationScorecardsUserAttendance failed: %v", err)
		}
	})
	t.Run("GetGamificationScorecardsUserBestpoints", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/scorecards/users/test-id/bestpoints"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationScorecardsUserBestpoints(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetGamificationScorecardsUserBestpoints failed: %v", err)
		}
	})
	t.Run("GetGamificationScorecardsUserPointsAlltime", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/scorecards/users/test-id/points/alltime"
		wantQuery = map[string]string{"endWorkday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationScorecardsUserPointsAlltime(ctx, c, "test-id", "test")
		if err != nil {
			t.Fatalf("GetGamificationScorecardsUserPointsAlltime failed: %v", err)
		}
	})
	t.Run("GetGamificationScorecardsUserPointsTrends", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/scorecards/users/test-id/points/trends"
		wantQuery = map[string]string{"dayOfWeek": "test", "endWorkday": "test", "startWorkday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationScorecardsUserPointsTrends(ctx, c, "test-id", "test", "test", &gamification.GetGamificationScorecardsUserPointsTrendsOptions{DayOfWeek: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGamificationScorecardsUserPointsTrends failed: %v", err)
		}
	})
	t.Run("GetGamificationScorecardsUserValuesTrends", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/scorecards/users/test-id/values/trends"
		wantQuery = map[string]string{"endWorkday": "test", "startWorkday": "test", "timeZone": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationScorecardsUserValuesTrends(ctx, c, "test-id", "test", "test", &gamification.GetGamificationScorecardsUserValuesTrendsOptions{TimeZone: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGamificationScorecardsUserValuesTrends failed: %v", err)
		}
	})
	t.Run("GetGamificationScorecardsUsersPointsAverage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/scorecards/users/points/average"
		wantQuery = map[string]string{"filterId": "test", "filterType": "test", "workday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationScorecardsUsersPointsAverage(ctx, c, "test", "test", "test")
		if err != nil {
			t.Fatalf("GetGamificationScorecardsUsersPointsAverage failed: %v", err)
		}
	})
	t.Run("GetGamificationScorecardsUsersValuesAverage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/scorecards/users/values/average"
		wantQuery = map[string]string{"filterId": "test", "filterType": "test", "timeZone": "test", "workday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationScorecardsUsersValuesAverage(ctx, c, "test", "test", "test", &gamification.GetGamificationScorecardsUsersValuesAverageOptions{TimeZone: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGamificationScorecardsUsersValuesAverage failed: %v", err)
		}
	})
	t.Run("GetGamificationScorecardsUsersValuesTrends", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/scorecards/users/values/trends"
		wantQuery = map[string]string{"endWorkday": "test", "filterId": "test", "filterType": "test", "startWorkday": "test", "timeZone": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationScorecardsUsersValuesTrends(ctx, c, "test", "test", "test", "test", &gamification.GetGamificationScorecardsUsersValuesTrendsOptions{TimeZone: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGamificationScorecardsUsersValuesTrends failed: %v", err)
		}
	})
	t.Run("GetGamificationScorecardsValuesAverage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/scorecards/values/average"
		wantQuery = map[string]string{"timeZone": "test", "workday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationScorecardsValuesAverage(ctx, c, "test", &gamification.GetGamificationScorecardsValuesAverageOptions{TimeZone: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGamificationScorecardsValuesAverage failed: %v", err)
		}
	})
	t.Run("GetGamificationScorecardsValuesTrends", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/scorecards/values/trends"
		wantQuery = map[string]string{"endWorkday": "test", "filterType": "test", "startWorkday": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationScorecardsValuesTrends(ctx, c, "test", "test", &gamification.GetGamificationScorecardsValuesTrendsOptions{FilterType: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGamificationScorecardsValuesTrends failed: %v", err)
		}
	})
	t.Run("GetGamificationStatus", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/status"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationStatus(ctx, c)
		if err != nil {
			t.Fatalf("GetGamificationStatus failed: %v", err)
		}
	})
	t.Run("GetGamificationTemplate", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/templates/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationTemplate(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetGamificationTemplate failed: %v", err)
		}
	})
	t.Run("GetGamificationTemplates", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/gamification/templates"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.GetGamificationTemplates(ctx, c)
		if err != nil {
			t.Fatalf("GetGamificationTemplates failed: %v", err)
		}
	})
	t.Run("PatchEmployeeperformanceExternalmetricsDefinition", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/employeeperformance/externalmetrics/definitions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.PatchEmployeeperformanceExternalmetricsDefinition(ctx, c, "test-id", &gamification.ExternalMetricDefinitionUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchEmployeeperformanceExternalmetricsDefinition failed: %v", err)
		}
	})
	t.Run("PatchGamificationContest", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/gamification/contests/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.PatchGamificationContest(ctx, c, "test-id", &gamification.ContestsFinalizeRequest{})
		if err != nil {
			t.Fatalf("PatchGamificationContest failed: %v", err)
		}
	})
	t.Run("PostEmployeeperformanceExternalmetricsData", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/employeeperformance/externalmetrics/data"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.PostEmployeeperformanceExternalmetricsData(ctx, c, &gamification.ExternalMetricDataWriteRequest{})
		if err != nil {
			t.Fatalf("PostEmployeeperformanceExternalmetricsData failed: %v", err)
		}
	})
	t.Run("PostEmployeeperformanceExternalmetricsDefinitions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/employeeperformance/externalmetrics/definitions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.PostEmployeeperformanceExternalmetricsDefinitions(ctx, c, &gamification.ExternalMetricDefinitionCreateRequest{})
		if err != nil {
			t.Fatalf("PostEmployeeperformanceExternalmetricsDefinitions failed: %v", err)
		}
	})
	t.Run("PostGamificationContests", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/gamification/contests"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.PostGamificationContests(ctx, c, &gamification.ContestsCreateRequest{})
		if err != nil {
			t.Fatalf("PostGamificationContests failed: %v", err)
		}
	})
	t.Run("PostGamificationContestsUploadsPrizeimages", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/gamification/contests/uploads/prizeimages"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.PostGamificationContestsUploadsPrizeimages(ctx, c, &gamification.GamificationContestPrizeImageUploadUrlRequest{})
		if err != nil {
			t.Fatalf("PostGamificationContestsUploadsPrizeimages failed: %v", err)
		}
	})
	t.Run("PostGamificationProfileActivate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/gamification/profiles/test-id/activate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.PostGamificationProfileActivate(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostGamificationProfileActivate failed: %v", err)
		}
	})
	t.Run("PostGamificationProfileDeactivate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/gamification/profiles/test-id/deactivate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.PostGamificationProfileDeactivate(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostGamificationProfileDeactivate failed: %v", err)
		}
	})
	t.Run("PostGamificationProfileMembers", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/gamification/profiles/test-id/members"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.PostGamificationProfileMembers(ctx, c, "test-id", &gamification.AssignUsers{})
		if err != nil {
			t.Fatalf("PostGamificationProfileMembers failed: %v", err)
		}
	})
	t.Run("PostGamificationProfileMembersValidate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/gamification/profiles/test-id/members/validate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.PostGamificationProfileMembersValidate(ctx, c, "test-id", &gamification.ValidateAssignUsers{})
		if err != nil {
			t.Fatalf("PostGamificationProfileMembersValidate failed: %v", err)
		}
	})
	t.Run("PostGamificationProfileMetricLink", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/gamification/profiles/test-id/metrics/test-id/link"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.PostGamificationProfileMetricLink(ctx, c, "test-id", "test-id", &gamification.TargetPerformanceProfile{})
		if err != nil {
			t.Fatalf("PostGamificationProfileMetricLink failed: %v", err)
		}
	})
	t.Run("PostGamificationProfileMetrics", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/gamification/profiles/test-id/metrics"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.PostGamificationProfileMetrics(ctx, c, "test-id", &gamification.CreateMetric{})
		if err != nil {
			t.Fatalf("PostGamificationProfileMetrics failed: %v", err)
		}
	})
	t.Run("PostGamificationProfiles", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/gamification/profiles"
		wantQuery = map[string]string{"copyMetrics": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.PostGamificationProfiles(ctx, c, &gamification.CreatePerformanceProfile{}, &gamification.PostGamificationProfilesOptions{CopyMetrics: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostGamificationProfiles failed: %v", err)
		}
	})
	t.Run("PostGamificationProfilesUserQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/gamification/profiles/users/test-id/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.PostGamificationProfilesUserQuery(ctx, c, "test-id", &gamification.UserProfilesInDateRangeRequest{})
		if err != nil {
			t.Fatalf("PostGamificationProfilesUserQuery failed: %v", err)
		}
	})
	t.Run("PostGamificationProfilesUsersMeQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/gamification/profiles/users/me/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.PostGamificationProfilesUsersMeQuery(ctx, c, &gamification.UserProfilesInDateRangeRequest{})
		if err != nil {
			t.Fatalf("PostGamificationProfilesUsersMeQuery failed: %v", err)
		}
	})
	t.Run("PutGamificationContest", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/gamification/contests/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.PutGamificationContest(ctx, c, "test-id", &gamification.ContestsCreateRequest{})
		if err != nil {
			t.Fatalf("PutGamificationContest failed: %v", err)
		}
	})
	t.Run("PutGamificationProfile", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/gamification/profiles/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.PutGamificationProfile(ctx, c, "test-id", &gamification.PerformanceProfile{})
		if err != nil {
			t.Fatalf("PutGamificationProfile failed: %v", err)
		}
	})
	t.Run("PutGamificationProfileMetric", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/gamification/profiles/test-id/metrics/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.PutGamificationProfileMetric(ctx, c, "test-id", "test-id", &gamification.CreateMetric{})
		if err != nil {
			t.Fatalf("PutGamificationProfileMetric failed: %v", err)
		}
	})
	t.Run("PutGamificationStatus", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/gamification/status"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := gamification.PutGamificationStatus(ctx, c, &gamification.GamificationStatus{})
		if err != nil {
			t.Fatalf("PutGamificationStatus failed: %v", err)
		}
	})
}
