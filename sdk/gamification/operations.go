package gamification

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteEmployeeperformanceExternalmetricsDefinition: Delete an External Metric Definition
func DeleteEmployeeperformanceExternalmetricsDefinition(
	ctx context.Context,
	c *client.Client,
	metricId string,
) error {
	path := "/api/v2/employeeperformance/externalmetrics/definitions/{metricId}"
	path = strings.ReplaceAll(path, "{"+"metricId"+"}", url.PathEscape(fmt.Sprint(metricId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteGamificationContest: Delete a Contest by Id
func DeleteGamificationContest(
	ctx context.Context,
	c *client.Client,
	contestId string,
) error {
	path := "/api/v2/gamification/contests/{contestId}"
	path = strings.ReplaceAll(path, "{"+"contestId"+"}", url.PathEscape(fmt.Sprint(contestId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetEmployeeperformanceExternalmetricsDefinition: Get an External Metric Definition
func GetEmployeeperformanceExternalmetricsDefinition(
	ctx context.Context,
	c *client.Client,
	metricId string,
) (*ExternalMetricDefinition, error) {
	path := "/api/v2/employeeperformance/externalmetrics/definitions/{metricId}"
	path = strings.ReplaceAll(path, "{"+"metricId"+"}", url.PathEscape(fmt.Sprint(metricId)))

	query := url.Values{}
	var out *ExternalMetricDefinition
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetEmployeeperformanceExternalmetricsDefinitions: Get a list of External Metric Definitions of an organization, sorted by name in ascending order
func GetEmployeeperformanceExternalmetricsDefinitions(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
) (*ExternalMetricDefinitionListing, error) {
	path := "/api/v2/employeeperformance/externalmetrics/definitions"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *ExternalMetricDefinitionListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationContest: Get a Contest by Id
func GetGamificationContest(
	ctx context.Context,
	c *client.Client,
	contestId string,
) (*ContestsResponse, error) {
	path := "/api/v2/gamification/contests/{contestId}"
	path = strings.ReplaceAll(path, "{"+"contestId"+"}", url.PathEscape(fmt.Sprint(contestId)))

	query := url.Values{}
	var out *ContestsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationContestAgentsScores: Get Contest Scores (Admin)
func GetGamificationContestAgentsScores(
	ctx context.Context,
	c *client.Client,
	contestId string,
	pageNumber int,
	pageSize int,
	workday string,
	returnsView string,
) (*ContestScoresAgentsPagedList, error) {
	path := "/api/v2/gamification/contests/{contestId}/agents/scores"
	path = strings.ReplaceAll(path, "{"+"contestId"+"}", url.PathEscape(fmt.Sprint(contestId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if workday != "" {
		query.Set("workday", workday)
	}
	if returnsView != "" {
		query.Set("returnsView", returnsView)
	}
	var out *ContestScoresAgentsPagedList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationContestAgentsScoresMe: Get Contest Scores for the requesting Agent/Supervisor
func GetGamificationContestAgentsScoresMe(
	ctx context.Context,
	c *client.Client,
	contestId string,
	pageNumber int,
	pageSize int,
	workday string,
	returnsView string,
) (*ContestScoresAgentsPagedList, error) {
	path := "/api/v2/gamification/contests/{contestId}/agents/scores/me"
	path = strings.ReplaceAll(path, "{"+"contestId"+"}", url.PathEscape(fmt.Sprint(contestId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if workday != "" {
		query.Set("workday", workday)
	}
	if returnsView != "" {
		query.Set("returnsView", returnsView)
	}
	var out *ContestScoresAgentsPagedList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationContestAgentsScoresTrends: Get a Contest Score Trend (Average Trend)
func GetGamificationContestAgentsScoresTrends(
	ctx context.Context,
	c *client.Client,
	contestId string,
) (*ContestScoresGroupTrendList, error) {
	path := "/api/v2/gamification/contests/{contestId}/agents/scores/trends"
	path = strings.ReplaceAll(path, "{"+"contestId"+"}", url.PathEscape(fmt.Sprint(contestId)))

	query := url.Values{}
	var out *ContestScoresGroupTrendList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationContestAgentsScoresTrendsMe: Get a Contest Score Trend for the requesting Agent
func GetGamificationContestAgentsScoresTrendsMe(
	ctx context.Context,
	c *client.Client,
	contestId string,
) (*ContestScoresAgentTrendList, error) {
	path := "/api/v2/gamification/contests/{contestId}/agents/scores/trends/me"
	path = strings.ReplaceAll(path, "{"+"contestId"+"}", url.PathEscape(fmt.Sprint(contestId)))

	query := url.Values{}
	var out *ContestScoresAgentTrendList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationContestPrizeimage: Get a Contest Prize Image by Id
func GetGamificationContestPrizeimage(
	ctx context.Context,
	c *client.Client,
	contestId string,
	prizeImageId string,
) (*PrizeImages, error) {
	path := "/api/v2/gamification/contests/{contestId}/prizeimages/{prizeImageId}"
	path = strings.ReplaceAll(path, "{"+"contestId"+"}", url.PathEscape(fmt.Sprint(contestId)))
	path = strings.ReplaceAll(path, "{"+"prizeImageId"+"}", url.PathEscape(fmt.Sprint(prizeImageId)))

	query := url.Values{}
	var out *PrizeImages
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationContests: Get a List of Contests (Admin)
func GetGamificationContests(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	dateStart string,
	dateEnd string,
	status []string,
	sortBy string,
	sortOrder string,
) (*GetContestsEssentialsListing, error) {
	path := "/api/v2/gamification/contests"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if dateStart != "" {
		query.Set("dateStart", dateStart)
	}
	if dateEnd != "" {
		query.Set("dateEnd", dateEnd)
	}
	for _, v := range status {
		if v != "" {
			query.Add("status", v)
		}
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *GetContestsEssentialsListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationContestsMe: Get a List of Contests (Agent/Supervisor)
func GetGamificationContestsMe(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	dateStart string,
	dateEnd string,
	status []string,
	sortBy string,
	sortOrder string,
	view string,
) (*GetContestsEssentialsListing, error) {
	path := "/api/v2/gamification/contests/me"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if dateStart != "" {
		query.Set("dateStart", dateStart)
	}
	if dateEnd != "" {
		query.Set("dateEnd", dateEnd)
	}
	for _, v := range status {
		if v != "" {
			query.Add("status", v)
		}
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if view != "" {
		query.Set("view", view)
	}
	var out *GetContestsEssentialsListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationInsights: Get insights summary
func GetGamificationInsights(
	ctx context.Context,
	c *client.Client,
	filterType string,
	filterId string,
	granularity string,
	comparativePeriodStartWorkday string,
	primaryPeriodStartWorkday string,
	pageSize int,
	pageNumber int,
	sortKey string,
	sortMetricId string,
	sortOrder string,
	userIds string,
	reportsTo string,
) (*InsightsSummary, error) {
	path := "/api/v2/gamification/insights"

	query := url.Values{}
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if filterId != "" {
		query.Set("filterId", filterId)
	}
	if granularity != "" {
		query.Set("granularity", granularity)
	}
	if comparativePeriodStartWorkday != "" {
		query.Set("comparativePeriodStartWorkday", comparativePeriodStartWorkday)
	}
	if primaryPeriodStartWorkday != "" {
		query.Set("primaryPeriodStartWorkday", primaryPeriodStartWorkday)
	}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortKey != "" {
		query.Set("sortKey", sortKey)
	}
	if sortMetricId != "" {
		query.Set("sortMetricId", sortMetricId)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if userIds != "" {
		query.Set("userIds", userIds)
	}
	if reportsTo != "" {
		query.Set("reportsTo", reportsTo)
	}
	var out *InsightsSummary
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationInsightsDetails: Get insights details for the current user
func GetGamificationInsightsDetails(
	ctx context.Context,
	c *client.Client,
	filterType string,
	filterId string,
	granularity string,
	comparativePeriodStartWorkday string,
	primaryPeriodStartWorkday string,
) (*InsightsDetails, error) {
	path := "/api/v2/gamification/insights/details"

	query := url.Values{}
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if filterId != "" {
		query.Set("filterId", filterId)
	}
	if granularity != "" {
		query.Set("granularity", granularity)
	}
	if comparativePeriodStartWorkday != "" {
		query.Set("comparativePeriodStartWorkday", comparativePeriodStartWorkday)
	}
	if primaryPeriodStartWorkday != "" {
		query.Set("primaryPeriodStartWorkday", primaryPeriodStartWorkday)
	}
	var out *InsightsDetails
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationInsightsGroupsTrends: Get insights overall trend for the current user
func GetGamificationInsightsGroupsTrends(
	ctx context.Context,
	c *client.Client,
	filterType string,
	filterId string,
	granularity string,
	comparativePeriodStartWorkday string,
	comparativePeriodEndWorkday string,
	primaryPeriodStartWorkday string,
	primaryPeriodEndWorkday string,
) (*InsightsTrend, error) {
	path := "/api/v2/gamification/insights/groups/trends"

	query := url.Values{}
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if filterId != "" {
		query.Set("filterId", filterId)
	}
	if granularity != "" {
		query.Set("granularity", granularity)
	}
	if comparativePeriodStartWorkday != "" {
		query.Set("comparativePeriodStartWorkday", comparativePeriodStartWorkday)
	}
	if comparativePeriodEndWorkday != "" {
		query.Set("comparativePeriodEndWorkday", comparativePeriodEndWorkday)
	}
	if primaryPeriodStartWorkday != "" {
		query.Set("primaryPeriodStartWorkday", primaryPeriodStartWorkday)
	}
	if primaryPeriodEndWorkday != "" {
		query.Set("primaryPeriodEndWorkday", primaryPeriodEndWorkday)
	}
	var out *InsightsTrend
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationInsightsGroupsTrendsAll: Get insights overall trend
func GetGamificationInsightsGroupsTrendsAll(
	ctx context.Context,
	c *client.Client,
	filterType string,
	filterId string,
	granularity string,
	comparativePeriodStartWorkday string,
	comparativePeriodEndWorkday string,
	primaryPeriodStartWorkday string,
	primaryPeriodEndWorkday string,
) (*InsightsTrend, error) {
	path := "/api/v2/gamification/insights/groups/trends/all"

	query := url.Values{}
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if filterId != "" {
		query.Set("filterId", filterId)
	}
	if granularity != "" {
		query.Set("granularity", granularity)
	}
	if comparativePeriodStartWorkday != "" {
		query.Set("comparativePeriodStartWorkday", comparativePeriodStartWorkday)
	}
	if comparativePeriodEndWorkday != "" {
		query.Set("comparativePeriodEndWorkday", comparativePeriodEndWorkday)
	}
	if primaryPeriodStartWorkday != "" {
		query.Set("primaryPeriodStartWorkday", primaryPeriodStartWorkday)
	}
	if primaryPeriodEndWorkday != "" {
		query.Set("primaryPeriodEndWorkday", primaryPeriodEndWorkday)
	}
	var out *InsightsTrend
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationInsightsManagers: Query managers in a profile during a period of time
func GetGamificationInsightsManagers(
	ctx context.Context,
	c *client.Client,
	filterType string,
	filterId string,
	granularity string,
	startWorkday string,
	pageSize int,
	pageNumber int,
) (*InsightsAgents, error) {
	path := "/api/v2/gamification/insights/managers"

	query := url.Values{}
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if filterId != "" {
		query.Set("filterId", filterId)
	}
	if granularity != "" {
		query.Set("granularity", granularity)
	}
	if startWorkday != "" {
		query.Set("startWorkday", startWorkday)
	}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *InsightsAgents
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationInsightsMembers: Query users in a profile during a period of time
func GetGamificationInsightsMembers(
	ctx context.Context,
	c *client.Client,
	filterType string,
	filterId string,
	granularity string,
	startWorkday string,
	reportsTo string,
) (*InsightsAgents, error) {
	path := "/api/v2/gamification/insights/members"

	query := url.Values{}
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if filterId != "" {
		query.Set("filterId", filterId)
	}
	if granularity != "" {
		query.Set("granularity", granularity)
	}
	if startWorkday != "" {
		query.Set("startWorkday", startWorkday)
	}
	if reportsTo != "" {
		query.Set("reportsTo", reportsTo)
	}
	var out *InsightsAgents
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationInsightsRankings: Get insights rankings
func GetGamificationInsightsRankings(
	ctx context.Context,
	c *client.Client,
	filterType string,
	filterId string,
	granularity string,
	comparativePeriodStartWorkday string,
	primaryPeriodStartWorkday string,
	sortKey string,
	sortMetricId string,
	sectionSize int,
	userIds string,
	reportsTo string,
) (*InsightsRankings, error) {
	path := "/api/v2/gamification/insights/rankings"

	query := url.Values{}
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if filterId != "" {
		query.Set("filterId", filterId)
	}
	if granularity != "" {
		query.Set("granularity", granularity)
	}
	if comparativePeriodStartWorkday != "" {
		query.Set("comparativePeriodStartWorkday", comparativePeriodStartWorkday)
	}
	if primaryPeriodStartWorkday != "" {
		query.Set("primaryPeriodStartWorkday", primaryPeriodStartWorkday)
	}
	if sortKey != "" {
		query.Set("sortKey", sortKey)
	}
	if sortMetricId != "" {
		query.Set("sortMetricId", sortMetricId)
	}
	query.Set("sectionSize", fmt.Sprint(sectionSize))
	if userIds != "" {
		query.Set("userIds", userIds)
	}
	if reportsTo != "" {
		query.Set("reportsTo", reportsTo)
	}
	var out *InsightsRankings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationInsightsTrends: Get insights user trend for the current user
func GetGamificationInsightsTrends(
	ctx context.Context,
	c *client.Client,
	filterType string,
	filterId string,
	granularity string,
	comparativePeriodStartWorkday string,
	comparativePeriodEndWorkday string,
	primaryPeriodStartWorkday string,
	primaryPeriodEndWorkday string,
) (*UserInsightsTrend, error) {
	path := "/api/v2/gamification/insights/trends"

	query := url.Values{}
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if filterId != "" {
		query.Set("filterId", filterId)
	}
	if granularity != "" {
		query.Set("granularity", granularity)
	}
	if comparativePeriodStartWorkday != "" {
		query.Set("comparativePeriodStartWorkday", comparativePeriodStartWorkday)
	}
	if comparativePeriodEndWorkday != "" {
		query.Set("comparativePeriodEndWorkday", comparativePeriodEndWorkday)
	}
	if primaryPeriodStartWorkday != "" {
		query.Set("primaryPeriodStartWorkday", primaryPeriodStartWorkday)
	}
	if primaryPeriodEndWorkday != "" {
		query.Set("primaryPeriodEndWorkday", primaryPeriodEndWorkday)
	}
	var out *UserInsightsTrend
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationInsightsUserDetails: Get insights details for the user
func GetGamificationInsightsUserDetails(
	ctx context.Context,
	c *client.Client,
	userId string,
	filterType string,
	filterId string,
	granularity string,
	comparativePeriodStartWorkday string,
	primaryPeriodStartWorkday string,
) (*InsightsDetails, error) {
	path := "/api/v2/gamification/insights/users/{userId}/details"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if filterId != "" {
		query.Set("filterId", filterId)
	}
	if granularity != "" {
		query.Set("granularity", granularity)
	}
	if comparativePeriodStartWorkday != "" {
		query.Set("comparativePeriodStartWorkday", comparativePeriodStartWorkday)
	}
	if primaryPeriodStartWorkday != "" {
		query.Set("primaryPeriodStartWorkday", primaryPeriodStartWorkday)
	}
	var out *InsightsDetails
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationInsightsUserTrends: Get insights user trend for the user
func GetGamificationInsightsUserTrends(
	ctx context.Context,
	c *client.Client,
	userId string,
	filterType string,
	filterId string,
	granularity string,
	comparativePeriodStartWorkday string,
	comparativePeriodEndWorkday string,
	primaryPeriodStartWorkday string,
	primaryPeriodEndWorkday string,
) (*UserInsightsTrend, error) {
	path := "/api/v2/gamification/insights/users/{userId}/trends"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if filterId != "" {
		query.Set("filterId", filterId)
	}
	if granularity != "" {
		query.Set("granularity", granularity)
	}
	if comparativePeriodStartWorkday != "" {
		query.Set("comparativePeriodStartWorkday", comparativePeriodStartWorkday)
	}
	if comparativePeriodEndWorkday != "" {
		query.Set("comparativePeriodEndWorkday", comparativePeriodEndWorkday)
	}
	if primaryPeriodStartWorkday != "" {
		query.Set("primaryPeriodStartWorkday", primaryPeriodStartWorkday)
	}
	if primaryPeriodEndWorkday != "" {
		query.Set("primaryPeriodEndWorkday", primaryPeriodEndWorkday)
	}
	var out *UserInsightsTrend
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationLeaderboard: Leaderboard of the requesting user's division or performance profile
func GetGamificationLeaderboard(
	ctx context.Context,
	c *client.Client,
	startWorkday string,
	endWorkday string,
	metricId string,
) (*Leaderboard, error) {
	path := "/api/v2/gamification/leaderboard"

	query := url.Values{}
	if startWorkday != "" {
		query.Set("startWorkday", startWorkday)
	}
	if endWorkday != "" {
		query.Set("endWorkday", endWorkday)
	}
	if metricId != "" {
		query.Set("metricId", metricId)
	}
	var out *Leaderboard
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationLeaderboardAll: Leaderboard by filter type
func GetGamificationLeaderboardAll(
	ctx context.Context,
	c *client.Client,
	filterType string,
	filterId string,
	startWorkday string,
	endWorkday string,
	metricId string,
) (*Leaderboard, error) {
	path := "/api/v2/gamification/leaderboard/all"

	query := url.Values{}
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if filterId != "" {
		query.Set("filterId", filterId)
	}
	if startWorkday != "" {
		query.Set("startWorkday", startWorkday)
	}
	if endWorkday != "" {
		query.Set("endWorkday", endWorkday)
	}
	if metricId != "" {
		query.Set("metricId", metricId)
	}
	var out *Leaderboard
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationLeaderboardAllBestpoints: Best Points by division or performance profile
func GetGamificationLeaderboardAllBestpoints(
	ctx context.Context,
	c *client.Client,
	filterType string,
	filterId string,
) (*OverallBestPoints, error) {
	path := "/api/v2/gamification/leaderboard/all/bestpoints"

	query := url.Values{}
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if filterId != "" {
		query.Set("filterId", filterId)
	}
	var out *OverallBestPoints
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationLeaderboardBestpoints: Best Points of the requesting user's current performance profile or division
func GetGamificationLeaderboardBestpoints(
	ctx context.Context,
	c *client.Client,
) (*OverallBestPoints, error) {
	path := "/api/v2/gamification/leaderboard/bestpoints"

	query := url.Values{}
	var out *OverallBestPoints
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationMetricdefinition: Metric definition by id
func GetGamificationMetricdefinition(
	ctx context.Context,
	c *client.Client,
	metricDefinitionId string,
) (*MetricDefinition, error) {
	path := "/api/v2/gamification/metricdefinitions/{metricDefinitionId}"
	path = strings.ReplaceAll(path, "{"+"metricDefinitionId"+"}", url.PathEscape(fmt.Sprint(metricDefinitionId)))

	query := url.Values{}
	var out *MetricDefinition
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationMetricdefinitions: All metric definitions
func GetGamificationMetricdefinitions(
	ctx context.Context,
	c *client.Client,
) (*GetMetricDefinitionsResponse, error) {
	path := "/api/v2/gamification/metricdefinitions"

	query := url.Values{}
	var out *GetMetricDefinitionsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationProfile: Performance profile by id
func GetGamificationProfile(
	ctx context.Context,
	c *client.Client,
	profileId string,
) (*PerformanceProfile, error) {
	path := "/api/v2/gamification/profiles/{profileId}"
	path = strings.ReplaceAll(path, "{"+"profileId"+"}", url.PathEscape(fmt.Sprint(profileId)))

	query := url.Values{}
	var out *PerformanceProfile
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationProfileMembers: Members of a given performance profile
func GetGamificationProfileMembers(
	ctx context.Context,
	c *client.Client,
	profileId string,
) (*MemberListing, error) {
	path := "/api/v2/gamification/profiles/{profileId}/members"
	path = strings.ReplaceAll(path, "{"+"profileId"+"}", url.PathEscape(fmt.Sprint(profileId)))

	query := url.Values{}
	var out *MemberListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationProfileMetric: Performance profile gamified metric by id
func GetGamificationProfileMetric(
	ctx context.Context,
	c *client.Client,
	profileId string,
	metricId string,
	workday string,
) (*Metric, error) {
	path := "/api/v2/gamification/profiles/{profileId}/metrics/{metricId}"
	path = strings.ReplaceAll(path, "{"+"profileId"+"}", url.PathEscape(fmt.Sprint(profileId)))
	path = strings.ReplaceAll(path, "{"+"metricId"+"}", url.PathEscape(fmt.Sprint(metricId)))

	query := url.Values{}
	if workday != "" {
		query.Set("workday", workday)
	}
	var out *Metric
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationProfileMetrics: All gamified metrics for a given performance profile
func GetGamificationProfileMetrics(
	ctx context.Context,
	c *client.Client,
	profileId string,
	expand []string,
	workday string,
	metricIds string,
) (*GetMetricResponse, error) {
	path := "/api/v2/gamification/profiles/{profileId}/metrics"
	path = strings.ReplaceAll(path, "{"+"profileId"+"}", url.PathEscape(fmt.Sprint(profileId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if workday != "" {
		query.Set("workday", workday)
	}
	if metricIds != "" {
		query.Set("metricIds", metricIds)
	}
	var out *GetMetricResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationProfileMetricsObjectivedetails: All metrics for a given performance profile with objective details such as order and maxPoints
func GetGamificationProfileMetricsObjectivedetails(
	ctx context.Context,
	c *client.Client,
	profileId string,
	workday string,
) (*GetMetricsResponse, error) {
	path := "/api/v2/gamification/profiles/{profileId}/metrics/objectivedetails"
	path = strings.ReplaceAll(path, "{"+"profileId"+"}", url.PathEscape(fmt.Sprint(profileId)))

	query := url.Values{}
	if workday != "" {
		query.Set("workday", workday)
	}
	var out *GetMetricsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationProfiles: All performance profiles
func GetGamificationProfiles(
	ctx context.Context,
	c *client.Client,
) (*GetProfilesResponse, error) {
	path := "/api/v2/gamification/profiles"

	query := url.Values{}
	var out *GetProfilesResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationProfilesUser: Performance profile of a user
func GetGamificationProfilesUser(
	ctx context.Context,
	c *client.Client,
	userId string,
	workday string,
) (*PerformanceProfile, error) {
	path := "/api/v2/gamification/profiles/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if workday != "" {
		query.Set("workday", workday)
	}
	var out *PerformanceProfile
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationProfilesUsersMe: Performance profile of the requesting user
func GetGamificationProfilesUsersMe(
	ctx context.Context,
	c *client.Client,
	workday string,
) (*PerformanceProfile, error) {
	path := "/api/v2/gamification/profiles/users/me"

	query := url.Values{}
	if workday != "" {
		query.Set("workday", workday)
	}
	var out *PerformanceProfile
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecards: Workday performance metrics of the requesting user
func GetGamificationScorecards(
	ctx context.Context,
	c *client.Client,
	workday string,
	expand []string,
) (*WorkdayMetricListing, error) {
	path := "/api/v2/gamification/scorecards"

	query := url.Values{}
	if workday != "" {
		query.Set("workday", workday)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *WorkdayMetricListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsAttendance: Attendance status metrics of the requesting user
func GetGamificationScorecardsAttendance(
	ctx context.Context,
	c *client.Client,
	startWorkday string,
	endWorkday string,
) (*AttendanceStatusListing, error) {
	path := "/api/v2/gamification/scorecards/attendance"

	query := url.Values{}
	if startWorkday != "" {
		query.Set("startWorkday", startWorkday)
	}
	if endWorkday != "" {
		query.Set("endWorkday", endWorkday)
	}
	var out *AttendanceStatusListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsBestpoints: Best points of the requesting user
func GetGamificationScorecardsBestpoints(
	ctx context.Context,
	c *client.Client,
) (*UserBestPoints, error) {
	path := "/api/v2/gamification/scorecards/bestpoints"

	query := url.Values{}
	var out *UserBestPoints
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsPointsAlltime: All-time points of the requesting user
func GetGamificationScorecardsPointsAlltime(
	ctx context.Context,
	c *client.Client,
	endWorkday string,
) (*AllTimePoints, error) {
	path := "/api/v2/gamification/scorecards/points/alltime"

	query := url.Values{}
	if endWorkday != "" {
		query.Set("endWorkday", endWorkday)
	}
	var out *AllTimePoints
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsPointsAverage: Average points of the requesting user's division or performance profile
func GetGamificationScorecardsPointsAverage(
	ctx context.Context,
	c *client.Client,
	workday string,
) (*SingleWorkdayAveragePoints, error) {
	path := "/api/v2/gamification/scorecards/points/average"

	query := url.Values{}
	if workday != "" {
		query.Set("workday", workday)
	}
	var out *SingleWorkdayAveragePoints
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsPointsTrends: Points trends of the requesting user
func GetGamificationScorecardsPointsTrends(
	ctx context.Context,
	c *client.Client,
	startWorkday string,
	endWorkday string,
	dayOfWeek string,
) (*WorkdayPointsTrend, error) {
	path := "/api/v2/gamification/scorecards/points/trends"

	query := url.Values{}
	if startWorkday != "" {
		query.Set("startWorkday", startWorkday)
	}
	if endWorkday != "" {
		query.Set("endWorkday", endWorkday)
	}
	if dayOfWeek != "" {
		query.Set("dayOfWeek", dayOfWeek)
	}
	var out *WorkdayPointsTrend
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsProfileMetricUserValuesTrends: Average performance values trends by metric of a user
func GetGamificationScorecardsProfileMetricUserValuesTrends(
	ctx context.Context,
	c *client.Client,
	profileId string,
	metricId string,
	userId string,
	startWorkday string,
	endWorkday string,
	referenceWorkday string,
	timeZone string,
) (*MetricValueTrendAverage, error) {
	path := "/api/v2/gamification/scorecards/profiles/{profileId}/metrics/{metricId}/users/{userId}/values/trends"
	path = strings.ReplaceAll(path, "{"+"profileId"+"}", url.PathEscape(fmt.Sprint(profileId)))
	path = strings.ReplaceAll(path, "{"+"metricId"+"}", url.PathEscape(fmt.Sprint(metricId)))
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if startWorkday != "" {
		query.Set("startWorkday", startWorkday)
	}
	if endWorkday != "" {
		query.Set("endWorkday", endWorkday)
	}
	if referenceWorkday != "" {
		query.Set("referenceWorkday", referenceWorkday)
	}
	if timeZone != "" {
		query.Set("timeZone", timeZone)
	}
	var out *MetricValueTrendAverage
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsProfileMetricUsersValuesTrends: Average performance values trends by metric of a division or a performance profile
func GetGamificationScorecardsProfileMetricUsersValuesTrends(
	ctx context.Context,
	c *client.Client,
	profileId string,
	metricId string,
	filterType string,
	filterId string,
	startWorkday string,
	endWorkday string,
	referenceWorkday string,
	timeZone string,
) (*MetricValueTrendAverage, error) {
	path := "/api/v2/gamification/scorecards/profiles/{profileId}/metrics/{metricId}/users/values/trends"
	path = strings.ReplaceAll(path, "{"+"profileId"+"}", url.PathEscape(fmt.Sprint(profileId)))
	path = strings.ReplaceAll(path, "{"+"metricId"+"}", url.PathEscape(fmt.Sprint(metricId)))

	query := url.Values{}
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if filterId != "" {
		query.Set("filterId", filterId)
	}
	if startWorkday != "" {
		query.Set("startWorkday", startWorkday)
	}
	if endWorkday != "" {
		query.Set("endWorkday", endWorkday)
	}
	if referenceWorkday != "" {
		query.Set("referenceWorkday", referenceWorkday)
	}
	if timeZone != "" {
		query.Set("timeZone", timeZone)
	}
	var out *MetricValueTrendAverage
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsProfileMetricValuesTrends: Average performance values trends by metric of the requesting user
func GetGamificationScorecardsProfileMetricValuesTrends(
	ctx context.Context,
	c *client.Client,
	profileId string,
	metricId string,
	filterType string,
	startWorkday string,
	endWorkday string,
	referenceWorkday string,
	timeZone string,
) (*MetricValueTrendAverage, error) {
	path := "/api/v2/gamification/scorecards/profiles/{profileId}/metrics/{metricId}/values/trends"
	path = strings.ReplaceAll(path, "{"+"profileId"+"}", url.PathEscape(fmt.Sprint(profileId)))
	path = strings.ReplaceAll(path, "{"+"metricId"+"}", url.PathEscape(fmt.Sprint(metricId)))

	query := url.Values{}
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if startWorkday != "" {
		query.Set("startWorkday", startWorkday)
	}
	if endWorkday != "" {
		query.Set("endWorkday", endWorkday)
	}
	if referenceWorkday != "" {
		query.Set("referenceWorkday", referenceWorkday)
	}
	if timeZone != "" {
		query.Set("timeZone", timeZone)
	}
	var out *MetricValueTrendAverage
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsUser: Workday performance metrics for a user
func GetGamificationScorecardsUser(
	ctx context.Context,
	c *client.Client,
	userId string,
	workday string,
	expand []string,
) (*WorkdayMetricListing, error) {
	path := "/api/v2/gamification/scorecards/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if workday != "" {
		query.Set("workday", workday)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *WorkdayMetricListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsUserAttendance: Attendance status metrics for a user
func GetGamificationScorecardsUserAttendance(
	ctx context.Context,
	c *client.Client,
	userId string,
	startWorkday string,
	endWorkday string,
) (*AttendanceStatusListing, error) {
	path := "/api/v2/gamification/scorecards/users/{userId}/attendance"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if startWorkday != "" {
		query.Set("startWorkday", startWorkday)
	}
	if endWorkday != "" {
		query.Set("endWorkday", endWorkday)
	}
	var out *AttendanceStatusListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsUserBestpoints: Best points of a user
func GetGamificationScorecardsUserBestpoints(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*UserBestPoints, error) {
	path := "/api/v2/gamification/scorecards/users/{userId}/bestpoints"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *UserBestPoints
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsUserPointsAlltime: All-time points for a user
func GetGamificationScorecardsUserPointsAlltime(
	ctx context.Context,
	c *client.Client,
	userId string,
	endWorkday string,
) (*AllTimePoints, error) {
	path := "/api/v2/gamification/scorecards/users/{userId}/points/alltime"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if endWorkday != "" {
		query.Set("endWorkday", endWorkday)
	}
	var out *AllTimePoints
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsUserPointsTrends: Points trend for a user
func GetGamificationScorecardsUserPointsTrends(
	ctx context.Context,
	c *client.Client,
	userId string,
	startWorkday string,
	endWorkday string,
	dayOfWeek string,
) (*WorkdayPointsTrend, error) {
	path := "/api/v2/gamification/scorecards/users/{userId}/points/trends"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if startWorkday != "" {
		query.Set("startWorkday", startWorkday)
	}
	if endWorkday != "" {
		query.Set("endWorkday", endWorkday)
	}
	if dayOfWeek != "" {
		query.Set("dayOfWeek", dayOfWeek)
	}
	var out *WorkdayPointsTrend
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsUserValuesTrends: Values trends of a user
func GetGamificationScorecardsUserValuesTrends(
	ctx context.Context,
	c *client.Client,
	userId string,
	startWorkday string,
	endWorkday string,
	timeZone string,
) (*WorkdayValuesTrend, error) {
	path := "/api/v2/gamification/scorecards/users/{userId}/values/trends"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if startWorkday != "" {
		query.Set("startWorkday", startWorkday)
	}
	if endWorkday != "" {
		query.Set("endWorkday", endWorkday)
	}
	if timeZone != "" {
		query.Set("timeZone", timeZone)
	}
	var out *WorkdayValuesTrend
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsUsersPointsAverage: Workday average points by target group
func GetGamificationScorecardsUsersPointsAverage(
	ctx context.Context,
	c *client.Client,
	filterType string,
	filterId string,
	workday string,
) (*SingleWorkdayAveragePoints, error) {
	path := "/api/v2/gamification/scorecards/users/points/average"

	query := url.Values{}
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if filterId != "" {
		query.Set("filterId", filterId)
	}
	if workday != "" {
		query.Set("workday", workday)
	}
	var out *SingleWorkdayAveragePoints
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsUsersValuesAverage: Workday average values by target group
func GetGamificationScorecardsUsersValuesAverage(
	ctx context.Context,
	c *client.Client,
	filterType string,
	filterId string,
	workday string,
	timeZone string,
) (*SingleWorkdayAverageValues, error) {
	path := "/api/v2/gamification/scorecards/users/values/average"

	query := url.Values{}
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if filterId != "" {
		query.Set("filterId", filterId)
	}
	if workday != "" {
		query.Set("workday", workday)
	}
	if timeZone != "" {
		query.Set("timeZone", timeZone)
	}
	var out *SingleWorkdayAverageValues
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsUsersValuesTrends: Values trend by target group
func GetGamificationScorecardsUsersValuesTrends(
	ctx context.Context,
	c *client.Client,
	filterType string,
	filterId string,
	startWorkday string,
	endWorkday string,
	timeZone string,
) (*WorkdayValuesTrend, error) {
	path := "/api/v2/gamification/scorecards/users/values/trends"

	query := url.Values{}
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if filterId != "" {
		query.Set("filterId", filterId)
	}
	if startWorkday != "" {
		query.Set("startWorkday", startWorkday)
	}
	if endWorkday != "" {
		query.Set("endWorkday", endWorkday)
	}
	if timeZone != "" {
		query.Set("timeZone", timeZone)
	}
	var out *WorkdayValuesTrend
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsValuesAverage: Average values of the requesting user's division or performance profile
func GetGamificationScorecardsValuesAverage(
	ctx context.Context,
	c *client.Client,
	workday string,
	timeZone string,
) (*SingleWorkdayAverageValues, error) {
	path := "/api/v2/gamification/scorecards/values/average"

	query := url.Values{}
	if workday != "" {
		query.Set("workday", workday)
	}
	if timeZone != "" {
		query.Set("timeZone", timeZone)
	}
	var out *SingleWorkdayAverageValues
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsValuesTrends: Values trends of the requesting user or group
func GetGamificationScorecardsValuesTrends(
	ctx context.Context,
	c *client.Client,
	filterType string,
	referenceWorkday string,
	startWorkday string,
	endWorkday string,
	timeZone string,
) (*WorkdayValuesTrend, error) {
	path := "/api/v2/gamification/scorecards/values/trends"

	query := url.Values{}
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if referenceWorkday != "" {
		query.Set("referenceWorkday", referenceWorkday)
	}
	if startWorkday != "" {
		query.Set("startWorkday", startWorkday)
	}
	if endWorkday != "" {
		query.Set("endWorkday", endWorkday)
	}
	if timeZone != "" {
		query.Set("timeZone", timeZone)
	}
	var out *WorkdayValuesTrend
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationStatus: Gamification activation status
func GetGamificationStatus(
	ctx context.Context,
	c *client.Client,
) (*GamificationStatus, error) {
	path := "/api/v2/gamification/status"

	query := url.Values{}
	var out *GamificationStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationTemplate: Objective template by id
func GetGamificationTemplate(
	ctx context.Context,
	c *client.Client,
	templateId string,
) (*ObjectiveTemplate, error) {
	path := "/api/v2/gamification/templates/{templateId}"
	path = strings.ReplaceAll(path, "{"+"templateId"+"}", url.PathEscape(fmt.Sprint(templateId)))

	query := url.Values{}
	var out *ObjectiveTemplate
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationTemplates: All objective templates
func GetGamificationTemplates(
	ctx context.Context,
	c *client.Client,
) (*GetTemplatesResponse, error) {
	path := "/api/v2/gamification/templates"

	query := url.Values{}
	var out *GetTemplatesResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchEmployeeperformanceExternalmetricsDefinition: Update External Metric Definition
func PatchEmployeeperformanceExternalmetricsDefinition(
	ctx context.Context,
	c *client.Client,
	metricId string,
	body *ExternalMetricDefinitionUpdateRequest,
) (*ExternalMetricDefinition, error) {
	path := "/api/v2/employeeperformance/externalmetrics/definitions/{metricId}"
	path = strings.ReplaceAll(path, "{"+"metricId"+"}", url.PathEscape(fmt.Sprint(metricId)))

	query := url.Values{}
	var out *ExternalMetricDefinition
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchGamificationContest: Finalize a Contest by Id
func PatchGamificationContest(
	ctx context.Context,
	c *client.Client,
	contestId string,
	body *ContestsFinalizeRequest,
) (*ContestsResponse, error) {
	path := "/api/v2/gamification/contests/{contestId}"
	path = strings.ReplaceAll(path, "{"+"contestId"+"}", url.PathEscape(fmt.Sprint(contestId)))

	query := url.Values{}
	var out *ContestsResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostEmployeeperformanceExternalmetricsData: Write External Metric Data
func PostEmployeeperformanceExternalmetricsData(
	ctx context.Context,
	c *client.Client,
	body *ExternalMetricDataWriteRequest,
) (*ExternalMetricDataWriteResponse, error) {
	path := "/api/v2/employeeperformance/externalmetrics/data"

	query := url.Values{}
	var out *ExternalMetricDataWriteResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostEmployeeperformanceExternalmetricsDefinitions: Create External Metric Definition
func PostEmployeeperformanceExternalmetricsDefinitions(
	ctx context.Context,
	c *client.Client,
	body *ExternalMetricDefinitionCreateRequest,
) (*ExternalMetricDefinition, error) {
	path := "/api/v2/employeeperformance/externalmetrics/definitions"

	query := url.Values{}
	var out *ExternalMetricDefinition
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGamificationContests: Creates a Contest
func PostGamificationContests(
	ctx context.Context,
	c *client.Client,
	body *ContestsCreateRequest,
) (*ContestsResponse, error) {
	path := "/api/v2/gamification/contests"

	query := url.Values{}
	var out *ContestsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGamificationContestsUploadsPrizeimages: Generates pre-signed URL to upload a prize image for gamification contests
func PostGamificationContestsUploadsPrizeimages(
	ctx context.Context,
	c *client.Client,
	body *GamificationContestPrizeImageUploadUrlRequest,
) (*UploadUrlResponse, error) {
	path := "/api/v2/gamification/contests/uploads/prizeimages"

	query := url.Values{}
	var out *UploadUrlResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGamificationProfileActivate: Activate a performance profile
func PostGamificationProfileActivate(
	ctx context.Context,
	c *client.Client,
	profileId string,
) (*PerformanceProfile, error) {
	path := "/api/v2/gamification/profiles/{profileId}/activate"
	path = strings.ReplaceAll(path, "{"+"profileId"+"}", url.PathEscape(fmt.Sprint(profileId)))

	query := url.Values{}
	var out *PerformanceProfile
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGamificationProfileDeactivate: Deactivate a performance profile
func PostGamificationProfileDeactivate(
	ctx context.Context,
	c *client.Client,
	profileId string,
) (*PerformanceProfile, error) {
	path := "/api/v2/gamification/profiles/{profileId}/deactivate"
	path = strings.ReplaceAll(path, "{"+"profileId"+"}", url.PathEscape(fmt.Sprint(profileId)))

	query := url.Values{}
	var out *PerformanceProfile
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGamificationProfileMembers: Assign members to a given performance profile
func PostGamificationProfileMembers(
	ctx context.Context,
	c *client.Client,
	profileId string,
	body *AssignUsers,
) (*Assignment, error) {
	path := "/api/v2/gamification/profiles/{profileId}/members"
	path = strings.ReplaceAll(path, "{"+"profileId"+"}", url.PathEscape(fmt.Sprint(profileId)))

	query := url.Values{}
	var out *Assignment
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGamificationProfileMembersValidate: Validate member assignment
func PostGamificationProfileMembersValidate(
	ctx context.Context,
	c *client.Client,
	profileId string,
	body *ValidateAssignUsers,
) (*AssignmentValidation, error) {
	path := "/api/v2/gamification/profiles/{profileId}/members/validate"
	path = strings.ReplaceAll(path, "{"+"profileId"+"}", url.PathEscape(fmt.Sprint(profileId)))

	query := url.Values{}
	var out *AssignmentValidation
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGamificationProfileMetricLink: Creates a linked metric
func PostGamificationProfileMetricLink(
	ctx context.Context,
	c *client.Client,
	sourceProfileId string,
	sourceMetricId string,
	body *TargetPerformanceProfile,
) (*Metric, error) {
	path := "/api/v2/gamification/profiles/{sourceProfileId}/metrics/{sourceMetricId}/link"
	path = strings.ReplaceAll(path, "{"+"sourceProfileId"+"}", url.PathEscape(fmt.Sprint(sourceProfileId)))
	path = strings.ReplaceAll(path, "{"+"sourceMetricId"+"}", url.PathEscape(fmt.Sprint(sourceMetricId)))

	query := url.Values{}
	var out *Metric
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGamificationProfileMetrics: Creates a gamified metric with a given metric definition and metric objective under in a performance profile
func PostGamificationProfileMetrics(
	ctx context.Context,
	c *client.Client,
	profileId string,
	body *CreateMetric,
) (*Metric, error) {
	path := "/api/v2/gamification/profiles/{profileId}/metrics"
	path = strings.ReplaceAll(path, "{"+"profileId"+"}", url.PathEscape(fmt.Sprint(profileId)))

	query := url.Values{}
	var out *Metric
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGamificationProfiles: Create a new custom performance profile
func PostGamificationProfiles(
	ctx context.Context,
	c *client.Client,
	copyMetrics bool,
	body *CreatePerformanceProfile,
) (*PerformanceProfile, error) {
	path := "/api/v2/gamification/profiles"

	query := url.Values{}
	query.Set("copyMetrics", fmt.Sprint(copyMetrics))
	var out *PerformanceProfile
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGamificationProfilesUserQuery: Query performance profiles in date range for a user
func PostGamificationProfilesUserQuery(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *UserProfilesInDateRangeRequest,
) (*UserProfilesInDateRange, error) {
	path := "/api/v2/gamification/profiles/users/{userId}/query"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *UserProfilesInDateRange
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGamificationProfilesUsersMeQuery: Query performance profiles in date range for the current user
func PostGamificationProfilesUsersMeQuery(
	ctx context.Context,
	c *client.Client,
	body *UserProfilesInDateRangeRequest,
) (*UserProfilesInDateRange, error) {
	path := "/api/v2/gamification/profiles/users/me/query"

	query := url.Values{}
	var out *UserProfilesInDateRange
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutGamificationContest: Update a Contest by Id
func PutGamificationContest(
	ctx context.Context,
	c *client.Client,
	contestId string,
	body *ContestsCreateRequest,
) (*ContestsResponse, error) {
	path := "/api/v2/gamification/contests/{contestId}"
	path = strings.ReplaceAll(path, "{"+"contestId"+"}", url.PathEscape(fmt.Sprint(contestId)))

	query := url.Values{}
	var out *ContestsResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutGamificationProfile: Updates a performance profile
func PutGamificationProfile(
	ctx context.Context,
	c *client.Client,
	profileId string,
	body *PerformanceProfile,
) (*PerformanceProfile, error) {
	path := "/api/v2/gamification/profiles/{profileId}"
	path = strings.ReplaceAll(path, "{"+"profileId"+"}", url.PathEscape(fmt.Sprint(profileId)))

	query := url.Values{}
	var out *PerformanceProfile
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutGamificationProfileMetric: Updates a metric in performance profile
func PutGamificationProfileMetric(
	ctx context.Context,
	c *client.Client,
	profileId string,
	metricId string,
	body *CreateMetric,
) (*Metric, error) {
	path := "/api/v2/gamification/profiles/{profileId}/metrics/{metricId}"
	path = strings.ReplaceAll(path, "{"+"profileId"+"}", url.PathEscape(fmt.Sprint(profileId)))
	path = strings.ReplaceAll(path, "{"+"metricId"+"}", url.PathEscape(fmt.Sprint(metricId)))

	query := url.Values{}
	var out *Metric
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutGamificationStatus: Update gamification activation status
func PutGamificationStatus(
	ctx context.Context,
	c *client.Client,
	body *GamificationStatus,
) (*GamificationStatus, error) {
	path := "/api/v2/gamification/status"

	query := url.Values{}
	var out *GamificationStatus
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
