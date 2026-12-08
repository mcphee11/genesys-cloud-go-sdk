package gamification

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteEmployeeperformanceExternalmetricsDefinition calls the DELETE /api/v2/employeeperformance/externalmetrics/definitions/{metricId} endpoint.
// Delete an External Metric Definition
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

// DeleteGamificationContest calls the DELETE /api/v2/gamification/contests/{contestId} endpoint.
// Delete a Contest by Id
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

// GetEmployeeperformanceExternalmetricsDefinition calls the GET /api/v2/employeeperformance/externalmetrics/definitions/{metricId} endpoint.
// Get an External Metric Definition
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

type GetEmployeeperformanceExternalmetricsDefinitionsOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetEmployeeperformanceExternalmetricsDefinitions calls the GET /api/v2/employeeperformance/externalmetrics/definitions endpoint.
// Get a list of External Metric Definitions of an organization, sorted by name in ascending order
func GetEmployeeperformanceExternalmetricsDefinitions(
	ctx context.Context,
	c *client.Client,
	opts *GetEmployeeperformanceExternalmetricsDefinitionsOptions,
) (*ExternalMetricDefinitionListing, error) {
	path := "/api/v2/employeeperformance/externalmetrics/definitions"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *ExternalMetricDefinitionListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetEmployeeperformanceExternalmetricsDefinitionsAllPages fetches all pages from GetEmployeeperformanceExternalmetricsDefinitions and concatenates Entities into a single *ExternalMetricDefinitionListing.
func GetEmployeeperformanceExternalmetricsDefinitionsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetEmployeeperformanceExternalmetricsDefinitionsOptions,
) (*ExternalMetricDefinitionListing, error) {
	var reqOpts GetEmployeeperformanceExternalmetricsDefinitionsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetEmployeeperformanceExternalmetricsDefinitions(
		ctx,
		c,
		&reqOpts,
	)
	if err != nil || first == nil {
		return first, err
	}

	pageCount := client.Deref(first.PageCount)
	if pageCount <= 1 || len(first.Entities) == 0 {
		first.PageNumber = client.Ptr(1)
		return first, nil
	}

	for page := 2; page <= pageCount; page++ {
		if err := ctx.Err(); err != nil {
			return first, err
		}
		reqOpts.PageNumber = client.Ptr(page)

		nextPage, err := GetEmployeeperformanceExternalmetricsDefinitions(
			ctx,
			c,
			&reqOpts,
		)
		if err != nil {
			return first, err
		}
		if nextPage == nil || len(nextPage.Entities) == 0 {
			break
		}
		first.Entities = append(first.Entities, nextPage.Entities...)
	}
	first.PageNumber = client.Ptr(1)
	first.PageCount = client.Ptr(1)
	return first, nil
}

// GetGamificationContest calls the GET /api/v2/gamification/contests/{contestId} endpoint.
// Get a Contest by Id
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

type GetGamificationContestAgentsScoresOptions struct {
	PageNumber  *int
	PageSize    *int
	Workday     *string
	ReturnsView *string
}

// GetGamificationContestAgentsScores calls the GET /api/v2/gamification/contests/{contestId}/agents/scores endpoint.
// Get Contest Scores (Admin)
func GetGamificationContestAgentsScores(
	ctx context.Context,
	c *client.Client,
	contestId string,
	opts *GetGamificationContestAgentsScoresOptions,
) (*ContestScoresAgentsPagedList, error) {
	path := "/api/v2/gamification/contests/{contestId}/agents/scores"
	path = strings.ReplaceAll(path, "{"+"contestId"+"}", url.PathEscape(fmt.Sprint(contestId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Workday != nil {
			query.Set("workday", *opts.Workday)
		}
		if opts.ReturnsView != nil {
			query.Set("returnsView", *opts.ReturnsView)
		}
	}
	var out *ContestScoresAgentsPagedList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationContestAgentsScoresAllPages fetches all pages from GetGamificationContestAgentsScores and concatenates Entities into a single *ContestScoresAgentsPagedList.
func GetGamificationContestAgentsScoresAllPages(
	ctx context.Context,
	c *client.Client,
	contestId string,
	opts *GetGamificationContestAgentsScoresOptions,
) (*ContestScoresAgentsPagedList, error) {
	var reqOpts GetGamificationContestAgentsScoresOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetGamificationContestAgentsScores(
		ctx,
		c,
		contestId,
		&reqOpts,
	)
	if err != nil || first == nil {
		return first, err
	}

	pageCount := client.Deref(first.PageCount)
	if pageCount <= 1 || len(first.Entities) == 0 {
		first.PageNumber = client.Ptr(1)
		return first, nil
	}

	for page := 2; page <= pageCount; page++ {
		if err := ctx.Err(); err != nil {
			return first, err
		}
		reqOpts.PageNumber = client.Ptr(page)

		nextPage, err := GetGamificationContestAgentsScores(
			ctx,
			c,
			contestId,
			&reqOpts,
		)
		if err != nil {
			return first, err
		}
		if nextPage == nil || len(nextPage.Entities) == 0 {
			break
		}
		first.Entities = append(first.Entities, nextPage.Entities...)
	}
	first.PageNumber = client.Ptr(1)
	first.PageCount = client.Ptr(1)
	return first, nil
}

type GetGamificationContestAgentsScoresMeOptions struct {
	PageNumber  *int
	PageSize    *int
	Workday     *string
	ReturnsView *string
}

// GetGamificationContestAgentsScoresMe calls the GET /api/v2/gamification/contests/{contestId}/agents/scores/me endpoint.
// Get Contest Scores for the requesting Agent/Supervisor
func GetGamificationContestAgentsScoresMe(
	ctx context.Context,
	c *client.Client,
	contestId string,
	opts *GetGamificationContestAgentsScoresMeOptions,
) (*ContestScoresAgentsPagedList, error) {
	path := "/api/v2/gamification/contests/{contestId}/agents/scores/me"
	path = strings.ReplaceAll(path, "{"+"contestId"+"}", url.PathEscape(fmt.Sprint(contestId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Workday != nil {
			query.Set("workday", *opts.Workday)
		}
		if opts.ReturnsView != nil {
			query.Set("returnsView", *opts.ReturnsView)
		}
	}
	var out *ContestScoresAgentsPagedList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationContestAgentsScoresMeAllPages fetches all pages from GetGamificationContestAgentsScoresMe and concatenates Entities into a single *ContestScoresAgentsPagedList.
func GetGamificationContestAgentsScoresMeAllPages(
	ctx context.Context,
	c *client.Client,
	contestId string,
	opts *GetGamificationContestAgentsScoresMeOptions,
) (*ContestScoresAgentsPagedList, error) {
	var reqOpts GetGamificationContestAgentsScoresMeOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetGamificationContestAgentsScoresMe(
		ctx,
		c,
		contestId,
		&reqOpts,
	)
	if err != nil || first == nil {
		return first, err
	}

	pageCount := client.Deref(first.PageCount)
	if pageCount <= 1 || len(first.Entities) == 0 {
		first.PageNumber = client.Ptr(1)
		return first, nil
	}

	for page := 2; page <= pageCount; page++ {
		if err := ctx.Err(); err != nil {
			return first, err
		}
		reqOpts.PageNumber = client.Ptr(page)

		nextPage, err := GetGamificationContestAgentsScoresMe(
			ctx,
			c,
			contestId,
			&reqOpts,
		)
		if err != nil {
			return first, err
		}
		if nextPage == nil || len(nextPage.Entities) == 0 {
			break
		}
		first.Entities = append(first.Entities, nextPage.Entities...)
	}
	first.PageNumber = client.Ptr(1)
	first.PageCount = client.Ptr(1)
	return first, nil
}

// GetGamificationContestAgentsScoresTrends calls the GET /api/v2/gamification/contests/{contestId}/agents/scores/trends endpoint.
// Get a Contest Score Trend (Average Trend)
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

// GetGamificationContestAgentsScoresTrendsMe calls the GET /api/v2/gamification/contests/{contestId}/agents/scores/trends/me endpoint.
// Get a Contest Score Trend for the requesting Agent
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

// GetGamificationContestPrizeimage calls the GET /api/v2/gamification/contests/{contestId}/prizeimages/{prizeImageId} endpoint.
// Get a Contest Prize Image by Id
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

type GetGamificationContestsOptions struct {
	PageNumber *int
	PageSize   *int
	DateStart  *string
	DateEnd    *string
	Status     []string
	SortBy     *string
	SortOrder  *string
}

// GetGamificationContests calls the GET /api/v2/gamification/contests endpoint.
// Get a List of Contests (Admin)
func GetGamificationContests(
	ctx context.Context,
	c *client.Client,
	opts *GetGamificationContestsOptions,
) (*GetContestsEssentialsListing, error) {
	path := "/api/v2/gamification/contests"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.DateStart != nil {
			query.Set("dateStart", *opts.DateStart)
		}
		if opts.DateEnd != nil {
			query.Set("dateEnd", *opts.DateEnd)
		}
		for _, v := range opts.Status {
			if v != "" {
				query.Add("status", v)
			}
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *GetContestsEssentialsListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationContestsAllPages fetches all pages from GetGamificationContests and concatenates Entities into a single *GetContestsEssentialsListing.
func GetGamificationContestsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetGamificationContestsOptions,
) (*GetContestsEssentialsListing, error) {
	var reqOpts GetGamificationContestsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetGamificationContests(
		ctx,
		c,
		&reqOpts,
	)
	if err != nil || first == nil {
		return first, err
	}

	pageCount := client.Deref(first.PageCount)
	if pageCount <= 1 || len(first.Entities) == 0 {
		first.PageNumber = client.Ptr(1)
		return first, nil
	}

	for page := 2; page <= pageCount; page++ {
		if err := ctx.Err(); err != nil {
			return first, err
		}
		reqOpts.PageNumber = client.Ptr(page)

		nextPage, err := GetGamificationContests(
			ctx,
			c,
			&reqOpts,
		)
		if err != nil {
			return first, err
		}
		if nextPage == nil || len(nextPage.Entities) == 0 {
			break
		}
		first.Entities = append(first.Entities, nextPage.Entities...)
	}
	first.PageNumber = client.Ptr(1)
	first.PageCount = client.Ptr(1)
	return first, nil
}

type GetGamificationContestsMeOptions struct {
	PageNumber *int
	PageSize   *int
	DateStart  *string
	DateEnd    *string
	Status     []string
	SortBy     *string
	SortOrder  *string
	View       *string
}

// GetGamificationContestsMe calls the GET /api/v2/gamification/contests/me endpoint.
// Get a List of Contests (Agent/Supervisor)
func GetGamificationContestsMe(
	ctx context.Context,
	c *client.Client,
	opts *GetGamificationContestsMeOptions,
) (*GetContestsEssentialsListing, error) {
	path := "/api/v2/gamification/contests/me"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.DateStart != nil {
			query.Set("dateStart", *opts.DateStart)
		}
		if opts.DateEnd != nil {
			query.Set("dateEnd", *opts.DateEnd)
		}
		for _, v := range opts.Status {
			if v != "" {
				query.Add("status", v)
			}
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.View != nil {
			query.Set("view", *opts.View)
		}
	}
	var out *GetContestsEssentialsListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationContestsMeAllPages fetches all pages from GetGamificationContestsMe and concatenates Entities into a single *GetContestsEssentialsListing.
func GetGamificationContestsMeAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetGamificationContestsMeOptions,
) (*GetContestsEssentialsListing, error) {
	var reqOpts GetGamificationContestsMeOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetGamificationContestsMe(
		ctx,
		c,
		&reqOpts,
	)
	if err != nil || first == nil {
		return first, err
	}

	pageCount := client.Deref(first.PageCount)
	if pageCount <= 1 || len(first.Entities) == 0 {
		first.PageNumber = client.Ptr(1)
		return first, nil
	}

	for page := 2; page <= pageCount; page++ {
		if err := ctx.Err(); err != nil {
			return first, err
		}
		reqOpts.PageNumber = client.Ptr(page)

		nextPage, err := GetGamificationContestsMe(
			ctx,
			c,
			&reqOpts,
		)
		if err != nil {
			return first, err
		}
		if nextPage == nil || len(nextPage.Entities) == 0 {
			break
		}
		first.Entities = append(first.Entities, nextPage.Entities...)
	}
	first.PageNumber = client.Ptr(1)
	first.PageCount = client.Ptr(1)
	return first, nil
}

type GetGamificationInsightsOptions struct {
	PageSize     *int
	PageNumber   *int
	SortKey      *string
	SortMetricId *string
	SortOrder    *string
	UserIds      *string
	ReportsTo    *string
}

// GetGamificationInsights calls the GET /api/v2/gamification/insights endpoint.
// Get insights summary
func GetGamificationInsights(
	ctx context.Context,
	c *client.Client,
	filterType string,
	filterId string,
	granularity string,
	comparativePeriodStartWorkday string,
	primaryPeriodStartWorkday string,
	opts *GetGamificationInsightsOptions,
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
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortKey != nil {
			query.Set("sortKey", *opts.SortKey)
		}
		if opts.SortMetricId != nil {
			query.Set("sortMetricId", *opts.SortMetricId)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.UserIds != nil {
			query.Set("userIds", *opts.UserIds)
		}
		if opts.ReportsTo != nil {
			query.Set("reportsTo", *opts.ReportsTo)
		}
	}
	var out *InsightsSummary
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationInsightsAllPages fetches all pages from GetGamificationInsights and concatenates Entities into a single *InsightsSummary.
func GetGamificationInsightsAllPages(
	ctx context.Context,
	c *client.Client,
	filterType string,
	filterId string,
	granularity string,
	comparativePeriodStartWorkday string,
	primaryPeriodStartWorkday string,
	opts *GetGamificationInsightsOptions,
) (*InsightsSummary, error) {
	var reqOpts GetGamificationInsightsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetGamificationInsights(
		ctx,
		c,
		filterType,
		filterId,
		granularity,
		comparativePeriodStartWorkday,
		primaryPeriodStartWorkday,
		&reqOpts,
	)
	if err != nil || first == nil {
		return first, err
	}

	pageCount := client.Deref(first.PageCount)
	if pageCount <= 1 || len(first.Entities) == 0 {
		first.PageNumber = client.Ptr(1)
		return first, nil
	}

	for page := 2; page <= pageCount; page++ {
		if err := ctx.Err(); err != nil {
			return first, err
		}
		reqOpts.PageNumber = client.Ptr(page)

		nextPage, err := GetGamificationInsights(
			ctx,
			c,
			filterType,
			filterId,
			granularity,
			comparativePeriodStartWorkday,
			primaryPeriodStartWorkday,
			&reqOpts,
		)
		if err != nil {
			return first, err
		}
		if nextPage == nil || len(nextPage.Entities) == 0 {
			break
		}
		first.Entities = append(first.Entities, nextPage.Entities...)
	}
	first.PageNumber = client.Ptr(1)
	first.PageCount = client.Ptr(1)
	return first, nil
}

// GetGamificationInsightsDetails calls the GET /api/v2/gamification/insights/details endpoint.
// Get insights details for the current user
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

// GetGamificationInsightsGroupsTrends calls the GET /api/v2/gamification/insights/groups/trends endpoint.
// Get insights overall trend for the current user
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

// GetGamificationInsightsGroupsTrendsAll calls the GET /api/v2/gamification/insights/groups/trends/all endpoint.
// Get insights overall trend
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

type GetGamificationInsightsManagersOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetGamificationInsightsManagers calls the GET /api/v2/gamification/insights/managers endpoint.
// Query managers in a profile during a period of time
func GetGamificationInsightsManagers(
	ctx context.Context,
	c *client.Client,
	filterType string,
	filterId string,
	granularity string,
	startWorkday string,
	opts *GetGamificationInsightsManagersOptions,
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
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *InsightsAgents
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGamificationInsightsMembersOptions struct {
	ReportsTo *string
}

// GetGamificationInsightsMembers calls the GET /api/v2/gamification/insights/members endpoint.
// Query users in a profile during a period of time
func GetGamificationInsightsMembers(
	ctx context.Context,
	c *client.Client,
	filterType string,
	filterId string,
	granularity string,
	startWorkday string,
	opts *GetGamificationInsightsMembersOptions,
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
	if opts != nil {
		if opts.ReportsTo != nil {
			query.Set("reportsTo", *opts.ReportsTo)
		}
	}
	var out *InsightsAgents
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGamificationInsightsRankingsOptions struct {
	SortMetricId *string
	SectionSize  *int
	UserIds      *string
	ReportsTo    *string
}

// GetGamificationInsightsRankings calls the GET /api/v2/gamification/insights/rankings endpoint.
// Get insights rankings
func GetGamificationInsightsRankings(
	ctx context.Context,
	c *client.Client,
	filterType string,
	filterId string,
	granularity string,
	comparativePeriodStartWorkday string,
	primaryPeriodStartWorkday string,
	sortKey string,
	opts *GetGamificationInsightsRankingsOptions,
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
	if opts != nil {
		if opts.SortMetricId != nil {
			query.Set("sortMetricId", *opts.SortMetricId)
		}
		if opts.SectionSize != nil {
			query.Set("sectionSize", fmt.Sprint(*opts.SectionSize))
		}
		if opts.UserIds != nil {
			query.Set("userIds", *opts.UserIds)
		}
		if opts.ReportsTo != nil {
			query.Set("reportsTo", *opts.ReportsTo)
		}
	}
	var out *InsightsRankings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationInsightsTrends calls the GET /api/v2/gamification/insights/trends endpoint.
// Get insights user trend for the current user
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

// GetGamificationInsightsUserDetails calls the GET /api/v2/gamification/insights/users/{userId}/details endpoint.
// Get insights details for the user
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

// GetGamificationInsightsUserTrends calls the GET /api/v2/gamification/insights/users/{userId}/trends endpoint.
// Get insights user trend for the user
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

type GetGamificationLeaderboardOptions struct {
	MetricId *string
}

// GetGamificationLeaderboard calls the GET /api/v2/gamification/leaderboard endpoint.
// Leaderboard of the requesting user's division or performance profile
func GetGamificationLeaderboard(
	ctx context.Context,
	c *client.Client,
	startWorkday string,
	endWorkday string,
	opts *GetGamificationLeaderboardOptions,
) (*Leaderboard, error) {
	path := "/api/v2/gamification/leaderboard"

	query := url.Values{}
	if startWorkday != "" {
		query.Set("startWorkday", startWorkday)
	}
	if endWorkday != "" {
		query.Set("endWorkday", endWorkday)
	}
	if opts != nil {
		if opts.MetricId != nil {
			query.Set("metricId", *opts.MetricId)
		}
	}
	var out *Leaderboard
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGamificationLeaderboardAllOptions struct {
	MetricId *string
}

// GetGamificationLeaderboardAll calls the GET /api/v2/gamification/leaderboard/all endpoint.
// Leaderboard by filter type
func GetGamificationLeaderboardAll(
	ctx context.Context,
	c *client.Client,
	filterType string,
	filterId string,
	startWorkday string,
	endWorkday string,
	opts *GetGamificationLeaderboardAllOptions,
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
	if opts != nil {
		if opts.MetricId != nil {
			query.Set("metricId", *opts.MetricId)
		}
	}
	var out *Leaderboard
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationLeaderboardAllBestpoints calls the GET /api/v2/gamification/leaderboard/all/bestpoints endpoint.
// Best Points by division or performance profile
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

// GetGamificationLeaderboardBestpoints calls the GET /api/v2/gamification/leaderboard/bestpoints endpoint.
// Best Points of the requesting user's current performance profile or division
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

// GetGamificationMetricdefinition calls the GET /api/v2/gamification/metricdefinitions/{metricDefinitionId} endpoint.
// Metric definition by id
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

// GetGamificationMetricdefinitions calls the GET /api/v2/gamification/metricdefinitions endpoint.
// All metric definitions
//
// Retrieves the metric definitions and their corresponding default objectives used to create a gamified metric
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

// GetGamificationProfile calls the GET /api/v2/gamification/profiles/{profileId} endpoint.
// Performance profile by id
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

// GetGamificationProfileMembers calls the GET /api/v2/gamification/profiles/{profileId}/members endpoint.
// Members of a given performance profile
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

type GetGamificationProfileMetricOptions struct {
	Workday *string
}

// GetGamificationProfileMetric calls the GET /api/v2/gamification/profiles/{profileId}/metrics/{metricId} endpoint.
// Performance profile gamified metric by id
func GetGamificationProfileMetric(
	ctx context.Context,
	c *client.Client,
	profileId string,
	metricId string,
	opts *GetGamificationProfileMetricOptions,
) (*Metric, error) {
	path := "/api/v2/gamification/profiles/{profileId}/metrics/{metricId}"
	path = strings.ReplaceAll(path, "{"+"profileId"+"}", url.PathEscape(fmt.Sprint(profileId)))
	path = strings.ReplaceAll(path, "{"+"metricId"+"}", url.PathEscape(fmt.Sprint(metricId)))

	query := url.Values{}
	if opts != nil {
		if opts.Workday != nil {
			query.Set("workday", *opts.Workday)
		}
	}
	var out *Metric
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGamificationProfileMetricsOptions struct {
	Expand    []string
	Workday   *string
	MetricIds *string
}

// GetGamificationProfileMetrics calls the GET /api/v2/gamification/profiles/{profileId}/metrics endpoint.
// All gamified metrics for a given performance profile
func GetGamificationProfileMetrics(
	ctx context.Context,
	c *client.Client,
	profileId string,
	opts *GetGamificationProfileMetricsOptions,
) (*GetMetricResponse, error) {
	path := "/api/v2/gamification/profiles/{profileId}/metrics"
	path = strings.ReplaceAll(path, "{"+"profileId"+"}", url.PathEscape(fmt.Sprint(profileId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.Workday != nil {
			query.Set("workday", *opts.Workday)
		}
		if opts.MetricIds != nil {
			query.Set("metricIds", *opts.MetricIds)
		}
	}
	var out *GetMetricResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGamificationProfileMetricsObjectivedetailsOptions struct {
	Workday *string
}

// GetGamificationProfileMetricsObjectivedetails calls the GET /api/v2/gamification/profiles/{profileId}/metrics/objectivedetails endpoint.
// All metrics for a given performance profile with objective details such as order and maxPoints
func GetGamificationProfileMetricsObjectivedetails(
	ctx context.Context,
	c *client.Client,
	profileId string,
	opts *GetGamificationProfileMetricsObjectivedetailsOptions,
) (*GetMetricsResponse, error) {
	path := "/api/v2/gamification/profiles/{profileId}/metrics/objectivedetails"
	path = strings.ReplaceAll(path, "{"+"profileId"+"}", url.PathEscape(fmt.Sprint(profileId)))

	query := url.Values{}
	if opts != nil {
		if opts.Workday != nil {
			query.Set("workday", *opts.Workday)
		}
	}
	var out *GetMetricsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationProfiles calls the GET /api/v2/gamification/profiles endpoint.
// All performance profiles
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

type GetGamificationProfilesUserOptions struct {
	Workday *string
}

// GetGamificationProfilesUser calls the GET /api/v2/gamification/profiles/users/{userId} endpoint.
// Performance profile of a user
func GetGamificationProfilesUser(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetGamificationProfilesUserOptions,
) (*PerformanceProfile, error) {
	path := "/api/v2/gamification/profiles/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if opts != nil {
		if opts.Workday != nil {
			query.Set("workday", *opts.Workday)
		}
	}
	var out *PerformanceProfile
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGamificationProfilesUsersMeOptions struct {
	Workday *string
}

// GetGamificationProfilesUsersMe calls the GET /api/v2/gamification/profiles/users/me endpoint.
// Performance profile of the requesting user
func GetGamificationProfilesUsersMe(
	ctx context.Context,
	c *client.Client,
	opts *GetGamificationProfilesUsersMeOptions,
) (*PerformanceProfile, error) {
	path := "/api/v2/gamification/profiles/users/me"

	query := url.Values{}
	if opts != nil {
		if opts.Workday != nil {
			query.Set("workday", *opts.Workday)
		}
	}
	var out *PerformanceProfile
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGamificationScorecardsOptions struct {
	Expand []string
}

// GetGamificationScorecards calls the GET /api/v2/gamification/scorecards endpoint.
// Workday performance metrics of the requesting user
func GetGamificationScorecards(
	ctx context.Context,
	c *client.Client,
	workday string,
	opts *GetGamificationScorecardsOptions,
) (*WorkdayMetricListing, error) {
	path := "/api/v2/gamification/scorecards"

	query := url.Values{}
	if workday != "" {
		query.Set("workday", workday)
	}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *WorkdayMetricListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsAttendance calls the GET /api/v2/gamification/scorecards/attendance endpoint.
// Attendance status metrics of the requesting user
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

// GetGamificationScorecardsBestpoints calls the GET /api/v2/gamification/scorecards/bestpoints endpoint.
// Best points of the requesting user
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

// GetGamificationScorecardsPointsAlltime calls the GET /api/v2/gamification/scorecards/points/alltime endpoint.
// All-time points of the requesting user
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

// GetGamificationScorecardsPointsAverage calls the GET /api/v2/gamification/scorecards/points/average endpoint.
// Average points of the requesting user's division or performance profile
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

type GetGamificationScorecardsPointsTrendsOptions struct {
	DayOfWeek *string
}

// GetGamificationScorecardsPointsTrends calls the GET /api/v2/gamification/scorecards/points/trends endpoint.
// Points trends of the requesting user
func GetGamificationScorecardsPointsTrends(
	ctx context.Context,
	c *client.Client,
	startWorkday string,
	endWorkday string,
	opts *GetGamificationScorecardsPointsTrendsOptions,
) (*WorkdayPointsTrend, error) {
	path := "/api/v2/gamification/scorecards/points/trends"

	query := url.Values{}
	if startWorkday != "" {
		query.Set("startWorkday", startWorkday)
	}
	if endWorkday != "" {
		query.Set("endWorkday", endWorkday)
	}
	if opts != nil {
		if opts.DayOfWeek != nil {
			query.Set("dayOfWeek", *opts.DayOfWeek)
		}
	}
	var out *WorkdayPointsTrend
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGamificationScorecardsProfileMetricUserValuesTrendsOptions struct {
	ReferenceWorkday *string
	TimeZone         *string
}

// GetGamificationScorecardsProfileMetricUserValuesTrends calls the GET /api/v2/gamification/scorecards/profiles/{profileId}/metrics/{metricId}/users/{userId}/values/trends endpoint.
// Average performance values trends by metric of a user
func GetGamificationScorecardsProfileMetricUserValuesTrends(
	ctx context.Context,
	c *client.Client,
	profileId string,
	metricId string,
	userId string,
	startWorkday string,
	endWorkday string,
	opts *GetGamificationScorecardsProfileMetricUserValuesTrendsOptions,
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
	if opts != nil {
		if opts.ReferenceWorkday != nil {
			query.Set("referenceWorkday", *opts.ReferenceWorkday)
		}
		if opts.TimeZone != nil {
			query.Set("timeZone", *opts.TimeZone)
		}
	}
	var out *MetricValueTrendAverage
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGamificationScorecardsProfileMetricUsersValuesTrendsOptions struct {
	FilterId         *string
	ReferenceWorkday *string
	TimeZone         *string
}

// GetGamificationScorecardsProfileMetricUsersValuesTrends calls the GET /api/v2/gamification/scorecards/profiles/{profileId}/metrics/{metricId}/users/values/trends endpoint.
// Average performance values trends by metric of a division or a performance profile
func GetGamificationScorecardsProfileMetricUsersValuesTrends(
	ctx context.Context,
	c *client.Client,
	profileId string,
	metricId string,
	filterType string,
	startWorkday string,
	endWorkday string,
	opts *GetGamificationScorecardsProfileMetricUsersValuesTrendsOptions,
) (*MetricValueTrendAverage, error) {
	path := "/api/v2/gamification/scorecards/profiles/{profileId}/metrics/{metricId}/users/values/trends"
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
	if opts != nil {
		if opts.FilterId != nil {
			query.Set("filterId", *opts.FilterId)
		}
		if opts.ReferenceWorkday != nil {
			query.Set("referenceWorkday", *opts.ReferenceWorkday)
		}
		if opts.TimeZone != nil {
			query.Set("timeZone", *opts.TimeZone)
		}
	}
	var out *MetricValueTrendAverage
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGamificationScorecardsProfileMetricValuesTrendsOptions struct {
	FilterType       *string
	ReferenceWorkday *string
	TimeZone         *string
}

// GetGamificationScorecardsProfileMetricValuesTrends calls the GET /api/v2/gamification/scorecards/profiles/{profileId}/metrics/{metricId}/values/trends endpoint.
// Average performance values trends by metric of the requesting user
func GetGamificationScorecardsProfileMetricValuesTrends(
	ctx context.Context,
	c *client.Client,
	profileId string,
	metricId string,
	startWorkday string,
	endWorkday string,
	opts *GetGamificationScorecardsProfileMetricValuesTrendsOptions,
) (*MetricValueTrendAverage, error) {
	path := "/api/v2/gamification/scorecards/profiles/{profileId}/metrics/{metricId}/values/trends"
	path = strings.ReplaceAll(path, "{"+"profileId"+"}", url.PathEscape(fmt.Sprint(profileId)))
	path = strings.ReplaceAll(path, "{"+"metricId"+"}", url.PathEscape(fmt.Sprint(metricId)))

	query := url.Values{}
	if startWorkday != "" {
		query.Set("startWorkday", startWorkday)
	}
	if endWorkday != "" {
		query.Set("endWorkday", endWorkday)
	}
	if opts != nil {
		if opts.FilterType != nil {
			query.Set("filterType", *opts.FilterType)
		}
		if opts.ReferenceWorkday != nil {
			query.Set("referenceWorkday", *opts.ReferenceWorkday)
		}
		if opts.TimeZone != nil {
			query.Set("timeZone", *opts.TimeZone)
		}
	}
	var out *MetricValueTrendAverage
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGamificationScorecardsUserOptions struct {
	Expand []string
}

// GetGamificationScorecardsUser calls the GET /api/v2/gamification/scorecards/users/{userId} endpoint.
// Workday performance metrics for a user
func GetGamificationScorecardsUser(
	ctx context.Context,
	c *client.Client,
	userId string,
	workday string,
	opts *GetGamificationScorecardsUserOptions,
) (*WorkdayMetricListing, error) {
	path := "/api/v2/gamification/scorecards/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if workday != "" {
		query.Set("workday", workday)
	}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *WorkdayMetricListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsUserAttendance calls the GET /api/v2/gamification/scorecards/users/{userId}/attendance endpoint.
// Attendance status metrics for a user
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

// GetGamificationScorecardsUserBestpoints calls the GET /api/v2/gamification/scorecards/users/{userId}/bestpoints endpoint.
// Best points of a user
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

// GetGamificationScorecardsUserPointsAlltime calls the GET /api/v2/gamification/scorecards/users/{userId}/points/alltime endpoint.
// All-time points for a user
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

type GetGamificationScorecardsUserPointsTrendsOptions struct {
	DayOfWeek *string
}

// GetGamificationScorecardsUserPointsTrends calls the GET /api/v2/gamification/scorecards/users/{userId}/points/trends endpoint.
// Points trend for a user
func GetGamificationScorecardsUserPointsTrends(
	ctx context.Context,
	c *client.Client,
	userId string,
	startWorkday string,
	endWorkday string,
	opts *GetGamificationScorecardsUserPointsTrendsOptions,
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
	if opts != nil {
		if opts.DayOfWeek != nil {
			query.Set("dayOfWeek", *opts.DayOfWeek)
		}
	}
	var out *WorkdayPointsTrend
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGamificationScorecardsUserValuesTrendsOptions struct {
	TimeZone *string
}

// GetGamificationScorecardsUserValuesTrends calls the GET /api/v2/gamification/scorecards/users/{userId}/values/trends endpoint.
// Values trends of a user
func GetGamificationScorecardsUserValuesTrends(
	ctx context.Context,
	c *client.Client,
	userId string,
	startWorkday string,
	endWorkday string,
	opts *GetGamificationScorecardsUserValuesTrendsOptions,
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
	if opts != nil {
		if opts.TimeZone != nil {
			query.Set("timeZone", *opts.TimeZone)
		}
	}
	var out *WorkdayValuesTrend
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationScorecardsUsersPointsAverage calls the GET /api/v2/gamification/scorecards/users/points/average endpoint.
// Workday average points by target group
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

type GetGamificationScorecardsUsersValuesAverageOptions struct {
	TimeZone *string
}

// GetGamificationScorecardsUsersValuesAverage calls the GET /api/v2/gamification/scorecards/users/values/average endpoint.
// Workday average values by target group
func GetGamificationScorecardsUsersValuesAverage(
	ctx context.Context,
	c *client.Client,
	filterType string,
	filterId string,
	workday string,
	opts *GetGamificationScorecardsUsersValuesAverageOptions,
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
	if opts != nil {
		if opts.TimeZone != nil {
			query.Set("timeZone", *opts.TimeZone)
		}
	}
	var out *SingleWorkdayAverageValues
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGamificationScorecardsUsersValuesTrendsOptions struct {
	TimeZone *string
}

// GetGamificationScorecardsUsersValuesTrends calls the GET /api/v2/gamification/scorecards/users/values/trends endpoint.
// Values trend by target group
func GetGamificationScorecardsUsersValuesTrends(
	ctx context.Context,
	c *client.Client,
	filterType string,
	filterId string,
	startWorkday string,
	endWorkday string,
	opts *GetGamificationScorecardsUsersValuesTrendsOptions,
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
	if opts != nil {
		if opts.TimeZone != nil {
			query.Set("timeZone", *opts.TimeZone)
		}
	}
	var out *WorkdayValuesTrend
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGamificationScorecardsValuesAverageOptions struct {
	TimeZone *string
}

// GetGamificationScorecardsValuesAverage calls the GET /api/v2/gamification/scorecards/values/average endpoint.
// Average values of the requesting user's division or performance profile
func GetGamificationScorecardsValuesAverage(
	ctx context.Context,
	c *client.Client,
	workday string,
	opts *GetGamificationScorecardsValuesAverageOptions,
) (*SingleWorkdayAverageValues, error) {
	path := "/api/v2/gamification/scorecards/values/average"

	query := url.Values{}
	if workday != "" {
		query.Set("workday", workday)
	}
	if opts != nil {
		if opts.TimeZone != nil {
			query.Set("timeZone", *opts.TimeZone)
		}
	}
	var out *SingleWorkdayAverageValues
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGamificationScorecardsValuesTrendsOptions struct {
	FilterType       *string
	ReferenceWorkday *string
	TimeZone         *string
}

// GetGamificationScorecardsValuesTrends calls the GET /api/v2/gamification/scorecards/values/trends endpoint.
// Values trends of the requesting user or group
func GetGamificationScorecardsValuesTrends(
	ctx context.Context,
	c *client.Client,
	startWorkday string,
	endWorkday string,
	opts *GetGamificationScorecardsValuesTrendsOptions,
) (*WorkdayValuesTrend, error) {
	path := "/api/v2/gamification/scorecards/values/trends"

	query := url.Values{}
	if startWorkday != "" {
		query.Set("startWorkday", startWorkday)
	}
	if endWorkday != "" {
		query.Set("endWorkday", endWorkday)
	}
	if opts != nil {
		if opts.FilterType != nil {
			query.Set("filterType", *opts.FilterType)
		}
		if opts.ReferenceWorkday != nil {
			query.Set("referenceWorkday", *opts.ReferenceWorkday)
		}
		if opts.TimeZone != nil {
			query.Set("timeZone", *opts.TimeZone)
		}
	}
	var out *WorkdayValuesTrend
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGamificationStatus calls the GET /api/v2/gamification/status endpoint.
// Gamification activation status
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

// GetGamificationTemplate calls the GET /api/v2/gamification/templates/{templateId} endpoint.
// Objective template by id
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

// GetGamificationTemplates calls the GET /api/v2/gamification/templates endpoint.
// All objective templates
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

// PatchEmployeeperformanceExternalmetricsDefinition calls the PATCH /api/v2/employeeperformance/externalmetrics/definitions/{metricId} endpoint.
// Update External Metric Definition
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

// PatchGamificationContest calls the PATCH /api/v2/gamification/contests/{contestId} endpoint.
// Finalize a Contest by Id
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

// PostEmployeeperformanceExternalmetricsData calls the POST /api/v2/employeeperformance/externalmetrics/data endpoint.
// Write External Metric Data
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

// PostEmployeeperformanceExternalmetricsDefinitions calls the POST /api/v2/employeeperformance/externalmetrics/definitions endpoint.
// Create External Metric Definition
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

// PostGamificationContests calls the POST /api/v2/gamification/contests endpoint.
// Creates a Contest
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

// PostGamificationContestsUploadsPrizeimages calls the POST /api/v2/gamification/contests/uploads/prizeimages endpoint.
// Generates pre-signed URL to upload a prize image for gamification contests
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

// PostGamificationProfileActivate calls the POST /api/v2/gamification/profiles/{profileId}/activate endpoint.
// Activate a performance profile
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

// PostGamificationProfileDeactivate calls the POST /api/v2/gamification/profiles/{profileId}/deactivate endpoint.
// Deactivate a performance profile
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

// PostGamificationProfileMembers calls the POST /api/v2/gamification/profiles/{profileId}/members endpoint.
// Assign members to a given performance profile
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

// PostGamificationProfileMembersValidate calls the POST /api/v2/gamification/profiles/{profileId}/members/validate endpoint.
// Validate member assignment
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

// PostGamificationProfileMetricLink calls the POST /api/v2/gamification/profiles/{sourceProfileId}/metrics/{sourceMetricId}/link endpoint.
// Creates a linked metric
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

// PostGamificationProfileMetrics calls the POST /api/v2/gamification/profiles/{profileId}/metrics endpoint.
// Creates a gamified metric with a given metric definition and metric objective under in a performance profile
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

type PostGamificationProfilesOptions struct {
	CopyMetrics *bool
}

// PostGamificationProfiles calls the POST /api/v2/gamification/profiles endpoint.
// Create a new custom performance profile
func PostGamificationProfiles(
	ctx context.Context,
	c *client.Client,
	body *CreatePerformanceProfile,
	opts *PostGamificationProfilesOptions,
) (*PerformanceProfile, error) {
	path := "/api/v2/gamification/profiles"

	query := url.Values{}
	if opts != nil {
		if opts.CopyMetrics != nil {
			query.Set("copyMetrics", fmt.Sprint(*opts.CopyMetrics))
		}
	}
	var out *PerformanceProfile
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGamificationProfilesUserQuery calls the POST /api/v2/gamification/profiles/users/{userId}/query endpoint.
// Query performance profiles in date range for a user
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

// PostGamificationProfilesUsersMeQuery calls the POST /api/v2/gamification/profiles/users/me/query endpoint.
// Query performance profiles in date range for the current user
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

// PutGamificationContest calls the PUT /api/v2/gamification/contests/{contestId} endpoint.
// Update a Contest by Id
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

// PutGamificationProfile calls the PUT /api/v2/gamification/profiles/{profileId} endpoint.
// Updates a performance profile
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

// PutGamificationProfileMetric calls the PUT /api/v2/gamification/profiles/{profileId}/metrics/{metricId} endpoint.
// Updates a metric in performance profile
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

// PutGamificationStatus calls the PUT /api/v2/gamification/status endpoint.
// Update gamification activation status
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
