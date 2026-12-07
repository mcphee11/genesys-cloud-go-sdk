package analytics

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteAnalyticsActionsAggregatesJob: Delete/cancel an async request for action aggregates
func DeleteAnalyticsActionsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/analytics/actions/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAnalyticsAgentcopilotsAggregatesJob: Delete/cancel an async request for agent copilot aggregates
func DeleteAnalyticsAgentcopilotsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/analytics/agentcopilots/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAnalyticsAgenticvirtualagentsAggregatesJob: Delete/cancel an async request for agentic virtual agent aggregates
func DeleteAnalyticsAgenticvirtualagentsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/analytics/agenticvirtualagents/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAnalyticsBotsAggregatesJob: Delete/cancel an async request for bot aggregates
func DeleteAnalyticsBotsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/analytics/bots/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAnalyticsCasemanagementAggregatesJob: Delete/cancel an async request for case management aggregates
func DeleteAnalyticsCasemanagementAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/analytics/casemanagement/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAnalyticsConversationsAggregatesJob: Delete/cancel an async request for conversation aggregates
func DeleteAnalyticsConversationsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/analytics/conversations/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAnalyticsConversationsDetailsJob: Delete/cancel an async details job
func DeleteAnalyticsConversationsDetailsJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/analytics/conversations/details/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAnalyticsCopilotsAggregatesJob: Delete/cancel an async request for copilot aggregates
func DeleteAnalyticsCopilotsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/analytics/copilots/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAnalyticsEvaluationsAggregatesJob: Delete/cancel an async request for evaluation aggregates
func DeleteAnalyticsEvaluationsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/analytics/evaluations/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAnalyticsFlowexecutionsAggregatesJob: Delete/cancel an async request for flow execution aggregates
func DeleteAnalyticsFlowexecutionsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/analytics/flowexecutions/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAnalyticsFlowsAggregatesJob: Delete/cancel an async request for flow aggregates
func DeleteAnalyticsFlowsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/analytics/flows/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAnalyticsJourneysAggregatesJob: Delete/cancel an async request for journey aggregates
func DeleteAnalyticsJourneysAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/analytics/journeys/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAnalyticsKnowledgeAggregatesJob: Delete/cancel an async request for knowledge aggregates
func DeleteAnalyticsKnowledgeAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/analytics/knowledge/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAnalyticsKpiattributionsAggregatesJob: Delete/cancel an async request for KPI attribution aggregates
func DeleteAnalyticsKpiattributionsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/analytics/kpiattributions/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAnalyticsResolutionsAggregatesJob: Delete/cancel an async request for resolution aggregates
func DeleteAnalyticsResolutionsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/analytics/resolutions/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAnalyticsSummariesAggregatesJob: Delete/cancel an async request for summary aggregates
func DeleteAnalyticsSummariesAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/analytics/summaries/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAnalyticsSurveysAggregatesJob: Delete/cancel an async request for survey aggregates
func DeleteAnalyticsSurveysAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/analytics/surveys/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAnalyticsTaskmanagementAggregatesJob: Delete/cancel an async request for task management aggregates
func DeleteAnalyticsTaskmanagementAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/analytics/taskmanagement/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAnalyticsTranscriptsAggregatesJob: Delete/cancel an async request for transcript aggregates
func DeleteAnalyticsTranscriptsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/analytics/transcripts/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAnalyticsUsersAggregatesJob: Delete/cancel an async request for user aggregates
func DeleteAnalyticsUsersAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/analytics/users/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAnalyticsUsersDetailsJob: Delete/cancel an async request
func DeleteAnalyticsUsersDetailsJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/analytics/users/details/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetAnalyticsActionsAggregatesJob: Get status for async query for action aggregates
func GetAnalyticsActionsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/analytics/actions/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsActionsAggregatesJobResults: Fetch a page of results for an async aggregates query
func GetAnalyticsActionsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
) (*ActionAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/actions/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *ActionAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsAgentStatus: Get an agent and their active sessions by user ID
func GetAnalyticsAgentStatus(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*AnalyticsAgentStateAgentResponse, error) {
	path := "/api/v2/analytics/agents/{userId}/status"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *AnalyticsAgentStateAgentResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsAgentcopilotsAggregatesJob: Get status for async query for agent copilot aggregates
func GetAnalyticsAgentcopilotsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/analytics/agentcopilots/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsAgentcopilotsAggregatesJobResults: Fetch a page of results for an async aggregates query
func GetAnalyticsAgentcopilotsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
) (*AgentCopilotAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/agentcopilots/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *AgentCopilotAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsAgenticvirtualagentsAggregatesJob: Get status for async query for agentic virtual agent aggregates
func GetAnalyticsAgenticvirtualagentsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/analytics/agenticvirtualagents/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsAgenticvirtualagentsAggregatesJobResults: Fetch a page of results for an async agentic virtual agent aggregates query
func GetAnalyticsAgenticvirtualagentsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
) (*AgenticVirtualAgentAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/agenticvirtualagents/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *AgenticVirtualAgentAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsBotflowDivisionsReportingturns: Get Reporting Turns (division aware).
func GetAnalyticsBotflowDivisionsReportingturns(
	ctx context.Context,
	c *client.Client,
	botFlowId string,
	after string,
	pageSize string,
	interval string,
	actionId string,
	sessionId string,
	language string,
	askActionResults string,
) (*ReportingTurnsResponse, error) {
	path := "/api/v2/analytics/botflows/{botFlowId}/divisions/reportingturns"
	path = strings.ReplaceAll(path, "{"+"botFlowId"+"}", url.PathEscape(fmt.Sprint(botFlowId)))

	query := url.Values{}
	if after != "" {
		query.Set("after", after)
	}
	if pageSize != "" {
		query.Set("pageSize", pageSize)
	}
	if interval != "" {
		query.Set("interval", interval)
	}
	if actionId != "" {
		query.Set("actionId", actionId)
	}
	if sessionId != "" {
		query.Set("sessionId", sessionId)
	}
	if language != "" {
		query.Set("language", language)
	}
	if askActionResults != "" {
		query.Set("askActionResults", askActionResults)
	}
	var out *ReportingTurnsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsBotflowReportingturns: Get Reporting Turns.
func GetAnalyticsBotflowReportingturns(
	ctx context.Context,
	c *client.Client,
	botFlowId string,
	after string,
	pageSize string,
	interval string,
	actionId string,
	sessionId string,
	language string,
	askActionResults string,
) (*ReportingTurnsResponse, error) {
	path := "/api/v2/analytics/botflows/{botFlowId}/reportingturns"
	path = strings.ReplaceAll(path, "{"+"botFlowId"+"}", url.PathEscape(fmt.Sprint(botFlowId)))

	query := url.Values{}
	if after != "" {
		query.Set("after", after)
	}
	if pageSize != "" {
		query.Set("pageSize", pageSize)
	}
	if interval != "" {
		query.Set("interval", interval)
	}
	if actionId != "" {
		query.Set("actionId", actionId)
	}
	if sessionId != "" {
		query.Set("sessionId", sessionId)
	}
	if language != "" {
		query.Set("language", language)
	}
	if askActionResults != "" {
		query.Set("askActionResults", askActionResults)
	}
	var out *ReportingTurnsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsBotflowSessions: Get Bot Flow Sessions.
func GetAnalyticsBotflowSessions(
	ctx context.Context,
	c *client.Client,
	botFlowId string,
	after string,
	pageSize string,
	interval string,
	botResultCategories string,
	endLanguage string,
) (*SessionsResponse, error) {
	path := "/api/v2/analytics/botflows/{botFlowId}/sessions"
	path = strings.ReplaceAll(path, "{"+"botFlowId"+"}", url.PathEscape(fmt.Sprint(botFlowId)))

	query := url.Values{}
	if after != "" {
		query.Set("after", after)
	}
	if pageSize != "" {
		query.Set("pageSize", pageSize)
	}
	if interval != "" {
		query.Set("interval", interval)
	}
	if botResultCategories != "" {
		query.Set("botResultCategories", botResultCategories)
	}
	if endLanguage != "" {
		query.Set("endLanguage", endLanguage)
	}
	var out *SessionsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsBotsAggregatesJob: Get status for async query for bot aggregates
func GetAnalyticsBotsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/analytics/bots/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsBotsAggregatesJobResults: Fetch a page of results for an async aggregates query
func GetAnalyticsBotsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
) (*BotAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/bots/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *BotAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsCasemanagementAggregatesJob: Get status for async query for case management aggregates
func GetAnalyticsCasemanagementAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/analytics/casemanagement/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsCasemanagementAggregatesJobResults: Fetch a page of results for an async case management query
func GetAnalyticsCasemanagementAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
) (*CaseManagementAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/casemanagement/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *CaseManagementAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsConversationDetails: Get a conversation by id
func GetAnalyticsConversationDetails(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) (*AnalyticsConversationWithoutAttributes, error) {
	path := "/api/v2/analytics/conversations/{conversationId}/details"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *AnalyticsConversationWithoutAttributes
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsConversationsAggregatesJob: Get status for async query for conversation aggregates
func GetAnalyticsConversationsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/analytics/conversations/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsConversationsAggregatesJobResults: Fetch a page of results for an async aggregates query
func GetAnalyticsConversationsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
) (*ConversationAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/conversations/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *ConversationAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsConversationsDetails: Gets multiple conversations by id
func GetAnalyticsConversationsDetails(
	ctx context.Context,
	c *client.Client,
	id []string,
) (*AnalyticsConversationWithoutAttributesMultiGetResponse, error) {
	path := "/api/v2/analytics/conversations/details"

	query := url.Values{}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	var out *AnalyticsConversationWithoutAttributesMultiGetResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsConversationsDetailsJob: Get status for async query for conversation details
func GetAnalyticsConversationsDetailsJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/analytics/conversations/details/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsConversationsDetailsJobResults: Fetch a page of results for an async details job
func GetAnalyticsConversationsDetailsJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
	pageSize int,
) (*AnalyticsConversationAsyncQueryResponse, error) {
	path := "/api/v2/analytics/conversations/details/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *AnalyticsConversationAsyncQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsConversationsDetailsJobsAvailability: Lookup the datalake availability date and time
func GetAnalyticsConversationsDetailsJobsAvailability(
	ctx context.Context,
	c *client.Client,
) (*DataAvailabilityResponse, error) {
	path := "/api/v2/analytics/conversations/details/jobs/availability"

	query := url.Values{}
	var out *DataAvailabilityResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsCopilotsAggregatesJob: Get status for async query for copilot aggregates
func GetAnalyticsCopilotsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/analytics/copilots/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsCopilotsAggregatesJobResults: Fetch a page of results for an async aggregates query
func GetAnalyticsCopilotsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
) (*CopilotAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/copilots/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *CopilotAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsDataextractionDownload: Get analytics data warehouse file download
func GetAnalyticsDataextractionDownload(
	ctx context.Context,
	c *client.Client,
	downloadId string,
) error {
	path := "/api/v2/analytics/dataextraction/downloads/{downloadId}"
	path = strings.ReplaceAll(path, "{"+"downloadId"+"}", url.PathEscape(fmt.Sprint(downloadId)))

	query := url.Values{}
	return c.DoJSON(ctx, "GET", path, query, nil, nil)
}

// GetAnalyticsDataextractionDownloadsMetadata: Get metadata on files available for extraction
func GetAnalyticsDataextractionDownloadsMetadata(
	ctx context.Context,
	c *client.Client,
	before string,
	after string,
	pageSize string,
	dataSchema string,
	dateStart string,
	dateEnd string,
) (*DataExtractionFileSchemaListing, error) {
	path := "/api/v2/analytics/dataextraction/downloads/metadata"

	query := url.Values{}
	if before != "" {
		query.Set("before", before)
	}
	if after != "" {
		query.Set("after", after)
	}
	if pageSize != "" {
		query.Set("pageSize", pageSize)
	}
	if dataSchema != "" {
		query.Set("dataSchema", dataSchema)
	}
	if dateStart != "" {
		query.Set("dateStart", dateStart)
	}
	if dateEnd != "" {
		query.Set("dateEnd", dateEnd)
	}
	var out *DataExtractionFileSchemaListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsDataretentionSettings: Get analytics data retention setting
func GetAnalyticsDataretentionSettings(
	ctx context.Context,
	c *client.Client,
) (*AnalyticsDataRetentionResponse, error) {
	path := "/api/v2/analytics/dataretention/settings"

	query := url.Values{}
	var out *AnalyticsDataRetentionResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsEvaluationsAggregatesJob: Get status for async query for evaluation aggregates
func GetAnalyticsEvaluationsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/analytics/evaluations/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsEvaluationsAggregatesJobResults: Fetch a page of results for an async aggregates query
func GetAnalyticsEvaluationsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
) (*EvaluationAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/evaluations/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *EvaluationAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsFlowexecutionsAggregatesJob: Get status for async query for flow execution aggregates
func GetAnalyticsFlowexecutionsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/analytics/flowexecutions/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsFlowexecutionsAggregatesJobResults: Fetch a page of results for an async aggregates query
func GetAnalyticsFlowexecutionsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
) (*FlowExecutionAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/flowexecutions/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *FlowExecutionAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsFlowsAggregatesJob: Get status for async query for Flow aggregates
func GetAnalyticsFlowsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/analytics/flows/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsFlowsAggregatesJobResults: Fetch a page of results for an async aggregates query
func GetAnalyticsFlowsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
) (*FlowAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/flows/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *FlowAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsJourneysAggregatesJob: Get status for async query for journey aggregates
func GetAnalyticsJourneysAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/analytics/journeys/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsJourneysAggregatesJobResults: Fetch a page of results for an async aggregates query
func GetAnalyticsJourneysAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
) (*JourneyAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/journeys/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *JourneyAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsKnowledgeAggregatesJob: Get status for async query for knowledge aggregates
func GetAnalyticsKnowledgeAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/analytics/knowledge/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsKnowledgeAggregatesJobResults: Fetch a page of results for an async aggregates query
func GetAnalyticsKnowledgeAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
) (*KnowledgeAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/knowledge/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *KnowledgeAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsKpiattributionsAggregatesJob: Get status for async query for KPI attribution aggregates
func GetAnalyticsKpiattributionsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/analytics/kpiattributions/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsKpiattributionsAggregatesJobResults: Fetch a page of results for an async KPI attribution aggregates query
func GetAnalyticsKpiattributionsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
) (*KpiAttributionAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/kpiattributions/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *KpiAttributionAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsReportingDashboardsUser: Get dashboards summary for a user
func GetAnalyticsReportingDashboardsUser(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*DashboardUser, error) {
	path := "/api/v2/analytics/reporting/dashboards/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *DashboardUser
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsReportingDashboardsUsers: Get dashboards summary for users in a org
func GetAnalyticsReportingDashboardsUsers(
	ctx context.Context,
	c *client.Client,
	sortBy string,
	pageNumber int,
	pageSize int,
	id []string,
	state string,
	deletedOnly bool,
) (*DashboardUserListing, error) {
	path := "/api/v2/analytics/reporting/dashboards/users"

	query := url.Values{}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if state != "" {
		query.Set("state", state)
	}
	query.Set("deletedOnly", fmt.Sprint(deletedOnly))
	var out *DashboardUserListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsReportingExports: Get all view export requests for a user
func GetAnalyticsReportingExports(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
) (*ReportingExportJobListing, error) {
	path := "/api/v2/analytics/reporting/exports"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *ReportingExportJobListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsReportingExportsMetadata: Get all export metadata
func GetAnalyticsReportingExportsMetadata(
	ctx context.Context,
	c *client.Client,
) (*ReportingExportMetadataJobListing, error) {
	path := "/api/v2/analytics/reporting/exports/metadata"

	query := url.Values{}
	var out *ReportingExportMetadataJobListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsReportingSettings: Get AnalyticsReportingSettings for an organization
func GetAnalyticsReportingSettings(
	ctx context.Context,
	c *client.Client,
) (*AnalyticsReportingSettings, error) {
	path := "/api/v2/analytics/reporting/settings"

	query := url.Values{}
	var out *AnalyticsReportingSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsReportingSettingsDashboardsQuery: Get list of dashboard configurations
func GetAnalyticsReportingSettingsDashboardsQuery(
	ctx context.Context,
	c *client.Client,
	name string,
	dashboardType string,
	dashboardState string,
	dashboardAccessFilter string,
	sortBy string,
	pageNumber int,
	pageSize int,
) (*DashboardConfigurationListing, error) {
	path := "/api/v2/analytics/reporting/settings/dashboards/query"

	query := url.Values{}
	if name != "" {
		query.Set("name", name)
	}
	if dashboardType != "" {
		query.Set("dashboardType", dashboardType)
	}
	if dashboardState != "" {
		query.Set("dashboardState", dashboardState)
	}
	if dashboardAccessFilter != "" {
		query.Set("dashboardAccessFilter", dashboardAccessFilter)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *DashboardConfigurationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsReportingSettingsUserDashboards: Get list of dashboards for an user
func GetAnalyticsReportingSettingsUserDashboards(
	ctx context.Context,
	c *client.Client,
	userId string,
	sortBy string,
	pageNumber int,
	pageSize int,
	publicOnly bool,
	favoriteOnly bool,
	deletedOnly bool,
	name string,
) (*DashboardConfigurationListing, error) {
	path := "/api/v2/analytics/reporting/settings/users/{userId}/dashboards"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("publicOnly", fmt.Sprint(publicOnly))
	query.Set("favoriteOnly", fmt.Sprint(favoriteOnly))
	query.Set("deletedOnly", fmt.Sprint(deletedOnly))
	if name != "" {
		query.Set("name", name)
	}
	var out *DashboardConfigurationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsResolutionsAggregatesJob: Get status for async query for resolution aggregates
func GetAnalyticsResolutionsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/analytics/resolutions/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsResolutionsAggregatesJobResults: Fetch a page of results for an async aggregates query
func GetAnalyticsResolutionsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
) (*ResolutionAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/resolutions/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *ResolutionAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsSummariesAggregatesJob: Get status for async query for summary aggregates
func GetAnalyticsSummariesAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/analytics/summaries/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsSummariesAggregatesJobResults: Fetch a page of results for an async aggregates query
func GetAnalyticsSummariesAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
) (*SummaryAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/summaries/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *SummaryAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsSurveysAggregatesJob: Get status for async query for survey aggregates
func GetAnalyticsSurveysAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/analytics/surveys/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsSurveysAggregatesJobResults: Fetch a page of results for an async aggregates query
func GetAnalyticsSurveysAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
) (*SurveyAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/surveys/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *SurveyAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsTaskmanagementAggregatesJob: Get status for async query for task management aggregates
func GetAnalyticsTaskmanagementAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/analytics/taskmanagement/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsTaskmanagementAggregatesJobResults: Fetch a page of results for an async task management query
func GetAnalyticsTaskmanagementAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
) (*TaskManagementAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/taskmanagement/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *TaskManagementAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsTranscriptsAggregatesJob: Get status for async query for transcript aggregates
func GetAnalyticsTranscriptsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/analytics/transcripts/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsTranscriptsAggregatesJobResults: Fetch a page of results for an async aggregates query
func GetAnalyticsTranscriptsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
) (*TranscriptAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/transcripts/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *TranscriptAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsUsersAggregatesJob: Get status for async query for user aggregates
func GetAnalyticsUsersAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/analytics/users/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsUsersAggregatesJobResults: Fetch a page of results for an async aggregates query
func GetAnalyticsUsersAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
) (*UserAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/users/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *UserAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsUsersDetailsJob: Get status for async query for user details
func GetAnalyticsUsersDetailsJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/analytics/users/details/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsUsersDetailsJobResults: Fetch a page of results for an async query
func GetAnalyticsUsersDetailsJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
	pageSize int,
) (*AnalyticsUserDetailsAsyncQueryResponse, error) {
	path := "/api/v2/analytics/users/details/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *AnalyticsUserDetailsAsyncQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsUsersDetailsJobsAvailability: Lookup the datalake availability date and time
func GetAnalyticsUsersDetailsJobsAvailability(
	ctx context.Context,
	c *client.Client,
) (*DataAvailabilityResponse, error) {
	path := "/api/v2/analytics/users/details/jobs/availability"

	query := url.Values{}
	var out *DataAvailabilityResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchAnalyticsReportingSettings: Patch AnalyticsReportingSettings values for an organization
func PatchAnalyticsReportingSettings(
	ctx context.Context,
	c *client.Client,
	body *AnalyticsReportingSettings,
) (*AnalyticsReportingSettings, error) {
	path := "/api/v2/analytics/reporting/settings"

	query := url.Values{}
	var out *AnalyticsReportingSettings
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsActionsAggregatesJobs: Query for action aggregates asynchronously
func PostAnalyticsActionsAggregatesJobs(
	ctx context.Context,
	c *client.Client,
	body *ActionAsyncAggregationQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/analytics/actions/aggregates/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsActionsAggregatesQuery: Query for action aggregates
func PostAnalyticsActionsAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *ActionAggregationQuery,
) (*ActionAggregateQueryResponse, error) {
	path := "/api/v2/analytics/actions/aggregates/query"

	query := url.Values{}
	var out *ActionAggregateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsAgentcopilotsAggregatesJobs: Query for agent copilot aggregates asynchronously
func PostAnalyticsAgentcopilotsAggregatesJobs(
	ctx context.Context,
	c *client.Client,
	body *AgentCopilotAsyncAggregationQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/analytics/agentcopilots/aggregates/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsAgentcopilotsAggregatesQuery: Query for agent copilot aggregates
func PostAnalyticsAgentcopilotsAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *AgentCopilotAggregationQuery,
) (*AgentCopilotAggregateQueryResponse, error) {
	path := "/api/v2/analytics/agentcopilots/aggregates/query"

	query := url.Values{}
	var out *AgentCopilotAggregateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsAgenticvirtualagentsAggregatesJobs: Query for agentic virtual agent aggregates asynchronously
func PostAnalyticsAgenticvirtualagentsAggregatesJobs(
	ctx context.Context,
	c *client.Client,
	body *AgenticVirtualAgentAsyncAggregationQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/analytics/agenticvirtualagents/aggregates/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsAgenticvirtualagentsAggregatesQuery: Query for agentic virtual agent aggregates
func PostAnalyticsAgenticvirtualagentsAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *AgenticVirtualAgentAggregationQuery,
) (*AgenticVirtualAgentAggregateQueryResponse, error) {
	path := "/api/v2/analytics/agenticvirtualagents/aggregates/query"

	query := url.Values{}
	var out *AgenticVirtualAgentAggregateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsAgentsStatusCounts: Count agents by different groupings
func PostAnalyticsAgentsStatusCounts(
	ctx context.Context,
	c *client.Client,
	groupBy []string,
	body *AgentStateCountsRequest,
) (*AnalyticsAgentStateCountsResponse, error) {
	path := "/api/v2/analytics/agents/status/counts"

	query := url.Values{}
	for _, v := range groupBy {
		if v != "" {
			query.Add("groupBy", v)
		}
	}
	var out *AnalyticsAgentStateCountsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsAgentsStatusQuery: Retrieve the top 50 agents matching the query filters
func PostAnalyticsAgentsStatusQuery(
	ctx context.Context,
	c *client.Client,
	body *AgentStateQueryRequest,
) (*AnalyticsAgentStateQueryResponse, error) {
	path := "/api/v2/analytics/agents/status/query"

	query := url.Values{}
	var out *AnalyticsAgentStateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsBotsAggregatesJobs: Query for bot aggregates asynchronously
func PostAnalyticsBotsAggregatesJobs(
	ctx context.Context,
	c *client.Client,
	body *BotAsyncAggregationQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/analytics/bots/aggregates/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsBotsAggregatesQuery: Query for bot aggregates
func PostAnalyticsBotsAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *BotAggregationQuery,
) (*BotAggregateQueryResponse, error) {
	path := "/api/v2/analytics/bots/aggregates/query"

	query := url.Values{}
	var out *BotAggregateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsCasemanagementAggregatesJobs: Query for case management aggregates asynchronously
func PostAnalyticsCasemanagementAggregatesJobs(
	ctx context.Context,
	c *client.Client,
	body *CaseManagementAsyncAggregationQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/analytics/casemanagement/aggregates/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsCasemanagementAggregatesQuery: Query for case management aggregates
func PostAnalyticsCasemanagementAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *CaseManagementAggregationQuery,
) (*CaseManagementAggregateQueryResponse, error) {
	path := "/api/v2/analytics/casemanagement/aggregates/query"

	query := url.Values{}
	var out *CaseManagementAggregateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsConversationDetailsProperties: Index conversation properties
func PostAnalyticsConversationDetailsProperties(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *PropertyIndexRequest,
) (*PropertyIndexRequest, error) {
	path := "/api/v2/analytics/conversations/{conversationId}/details/properties"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *PropertyIndexRequest
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsConversationsActivityQuery: Query for conversation activity observations
func PostAnalyticsConversationsActivityQuery(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	body *ConversationActivityQuery,
) (*ConversationActivityResponse, error) {
	path := "/api/v2/analytics/conversations/activity/query"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *ConversationActivityResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsConversationsAggregatesJobs: Query for conversation aggregates asynchronously
func PostAnalyticsConversationsAggregatesJobs(
	ctx context.Context,
	c *client.Client,
	body *ConversationAsyncAggregationQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/analytics/conversations/aggregates/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsConversationsAggregatesQuery: Query for conversation aggregates
func PostAnalyticsConversationsAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *ConversationAggregationQuery,
) (*ConversationAggregateQueryResponse, error) {
	path := "/api/v2/analytics/conversations/aggregates/query"

	query := url.Values{}
	var out *ConversationAggregateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsConversationsDetailsJobs: Query for conversation details asynchronously
func PostAnalyticsConversationsDetailsJobs(
	ctx context.Context,
	c *client.Client,
	body *AsyncConversationQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/analytics/conversations/details/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsConversationsDetailsQuery: Query for conversation details
func PostAnalyticsConversationsDetailsQuery(
	ctx context.Context,
	c *client.Client,
	body *ConversationQuery,
) (*AnalyticsConversationQueryResponse, error) {
	path := "/api/v2/analytics/conversations/details/query"

	query := url.Values{}
	var out *AnalyticsConversationQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsCopilotsAggregatesJobs: Query for copilot aggregates asynchronously
func PostAnalyticsCopilotsAggregatesJobs(
	ctx context.Context,
	c *client.Client,
	body *CopilotAsyncAggregationQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/analytics/copilots/aggregates/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsCopilotsAggregatesQuery: Query for copilot aggregates
func PostAnalyticsCopilotsAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *CopilotAggregationQuery,
) (*CopilotAggregateQueryResponse, error) {
	path := "/api/v2/analytics/copilots/aggregates/query"

	query := url.Values{}
	var out *CopilotAggregateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsDataextractionDownloadsBulk: Get download URLs for analytics data warehouse files
func PostAnalyticsDataextractionDownloadsBulk(
	ctx context.Context,
	c *client.Client,
	body *DownloadServiceRequest,
) (*DataExtractionFileUrlListing, error) {
	path := "/api/v2/analytics/dataextraction/downloads/bulk"

	query := url.Values{}
	var out *DataExtractionFileUrlListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsEvaluationsAggregatesJobs: Query for evaluation aggregates asynchronously
func PostAnalyticsEvaluationsAggregatesJobs(
	ctx context.Context,
	c *client.Client,
	body *EvaluationAsyncAggregationQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/analytics/evaluations/aggregates/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsEvaluationsAggregatesQuery: Query for evaluation aggregates
func PostAnalyticsEvaluationsAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *EvaluationAggregationQuery,
) (*EvaluationAggregateQueryResponse, error) {
	path := "/api/v2/analytics/evaluations/aggregates/query"

	query := url.Values{}
	var out *EvaluationAggregateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsFlowexecutionsAggregatesJobs: Query for flow execution aggregates asynchronously
func PostAnalyticsFlowexecutionsAggregatesJobs(
	ctx context.Context,
	c *client.Client,
	body *FlowExecutionAsyncAggregationQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/analytics/flowexecutions/aggregates/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsFlowexecutionsAggregatesQuery: Query for flow execution aggregates
func PostAnalyticsFlowexecutionsAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *FlowExecutionAggregationQuery,
) (*FlowExecutionAggregateQueryResponse, error) {
	path := "/api/v2/analytics/flowexecutions/aggregates/query"

	query := url.Values{}
	var out *FlowExecutionAggregateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsFlowsActivityQuery: Query for flow activity observations
func PostAnalyticsFlowsActivityQuery(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	body *FlowActivityQuery,
) (*FlowActivityResponse, error) {
	path := "/api/v2/analytics/flows/activity/query"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *FlowActivityResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsFlowsAggregatesJobs: Query for flow aggregates asynchronously
func PostAnalyticsFlowsAggregatesJobs(
	ctx context.Context,
	c *client.Client,
	body *FlowAsyncAggregationQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/analytics/flows/aggregates/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsFlowsAggregatesQuery: Query for flow aggregates
func PostAnalyticsFlowsAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *FlowAggregationQuery,
) (*FlowAggregateQueryResponse, error) {
	path := "/api/v2/analytics/flows/aggregates/query"

	query := url.Values{}
	var out *FlowAggregateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsFlowsObservationsQuery: Query for flow observations
func PostAnalyticsFlowsObservationsQuery(
	ctx context.Context,
	c *client.Client,
	body *FlowObservationQuery,
) (*FlowObservationQueryResponse, error) {
	path := "/api/v2/analytics/flows/observations/query"

	query := url.Values{}
	var out *FlowObservationQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsJourneysAggregatesJobs: Query for journey aggregates asynchronously
func PostAnalyticsJourneysAggregatesJobs(
	ctx context.Context,
	c *client.Client,
	body *JourneyAsyncAggregationQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/analytics/journeys/aggregates/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsJourneysAggregatesQuery: Query for journey aggregates
func PostAnalyticsJourneysAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *JourneyAggregationQuery,
) (*JourneyAggregateQueryResponse, error) {
	path := "/api/v2/analytics/journeys/aggregates/query"

	query := url.Values{}
	var out *JourneyAggregateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsKnowledgeAggregatesJobs: Query for knowledge aggregates asynchronously
func PostAnalyticsKnowledgeAggregatesJobs(
	ctx context.Context,
	c *client.Client,
	body *KnowledgeAsyncAggregationQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/analytics/knowledge/aggregates/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsKnowledgeAggregatesQuery: Query for knowledge aggregates
func PostAnalyticsKnowledgeAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *KnowledgeAggregationQuery,
) (*KnowledgeAggregateQueryResponse, error) {
	path := "/api/v2/analytics/knowledge/aggregates/query"

	query := url.Values{}
	var out *KnowledgeAggregateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsKpiattributionsAggregatesJobs: Query for KPI attribution aggregates asynchronously
func PostAnalyticsKpiattributionsAggregatesJobs(
	ctx context.Context,
	c *client.Client,
	body *KpiAttributionAsyncAggregationQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/analytics/kpiattributions/aggregates/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsKpiattributionsAggregatesQuery: Query for KPI attribution aggregates
func PostAnalyticsKpiattributionsAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *KpiAttributionAggregationQuery,
) (*KpiAttributionAggregateQueryResponse, error) {
	path := "/api/v2/analytics/kpiattributions/aggregates/query"

	query := url.Values{}
	var out *KpiAttributionAggregateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsQueuesObservationsQuery: Query for queue observations
func PostAnalyticsQueuesObservationsQuery(
	ctx context.Context,
	c *client.Client,
	body *QueueObservationQuery,
) (*QueueObservationQueryResponse, error) {
	path := "/api/v2/analytics/queues/observations/query"

	query := url.Values{}
	var out *QueueObservationQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsRatelimitsAggregatesQuery: Query for limits rate limit aggregates. Data populated when limits reach 90% of the maximum. Not a source of truth for limits hit but a best effort estimate.
func PostAnalyticsRatelimitsAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *RateLimitAggregationQuery,
) (*RateLimitAggregateQueryResponse, error) {
	path := "/api/v2/analytics/ratelimits/aggregates/query"

	query := url.Values{}
	var out *RateLimitAggregateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsReportingDashboardsUsersBulkRemove: Bulk soft delete dashboards owned by other user(s)
func PostAnalyticsReportingDashboardsUsersBulkRemove(
	ctx context.Context,
	c *client.Client,
	body []string,
) error {
	path := "/api/v2/analytics/reporting/dashboards/users/bulk/remove"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostAnalyticsReportingExports: Generate a view export request
func PostAnalyticsReportingExports(
	ctx context.Context,
	c *client.Client,
	body *ReportingExportJobRequest,
) (*ReportingExportJobResponse, error) {
	path := "/api/v2/analytics/reporting/exports"

	query := url.Values{}
	var out *ReportingExportJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsReportingSettingsDashboardsBulkRemove: Bulk soft delete dashboard configurations
func PostAnalyticsReportingSettingsDashboardsBulkRemove(
	ctx context.Context,
	c *client.Client,
	body *DashboardConfigurationBulkRequest,
) error {
	path := "/api/v2/analytics/reporting/settings/dashboards/bulk/remove"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostAnalyticsReportingSettingsDashboardsQuery: Query dashboard configurations
func PostAnalyticsReportingSettingsDashboardsQuery(
	ctx context.Context,
	c *client.Client,
	body *DashboardConfigurationQueryRequest,
) (*DashboardConfigurationListing, error) {
	path := "/api/v2/analytics/reporting/settings/dashboards/query"

	query := url.Values{}
	var out *DashboardConfigurationListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsResolutionsAggregatesJobs: Query for resolution aggregates asynchronously
func PostAnalyticsResolutionsAggregatesJobs(
	ctx context.Context,
	c *client.Client,
	body *ResolutionAsyncAggregationQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/analytics/resolutions/aggregates/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsResolutionsAggregatesQuery: Query for resolution aggregates
func PostAnalyticsResolutionsAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *ResolutionAggregationQuery,
) (*ResolutionAggregateQueryResponse, error) {
	path := "/api/v2/analytics/resolutions/aggregates/query"

	query := url.Values{}
	var out *ResolutionAggregateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsRoutingActivityQuery: Query for user activity observations
func PostAnalyticsRoutingActivityQuery(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	body *RoutingActivityQuery,
) (*RoutingActivityResponse, error) {
	path := "/api/v2/analytics/routing/activity/query"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *RoutingActivityResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsSummariesAggregatesJobs: Query for summary aggregates asynchronously
func PostAnalyticsSummariesAggregatesJobs(
	ctx context.Context,
	c *client.Client,
	body *SummaryAsyncAggregationQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/analytics/summaries/aggregates/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsSummariesAggregatesQuery: Query for summary aggregates
func PostAnalyticsSummariesAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *SummaryAggregationQuery,
) (*SummaryAggregateQueryResponse, error) {
	path := "/api/v2/analytics/summaries/aggregates/query"

	query := url.Values{}
	var out *SummaryAggregateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsSurveysAggregatesJobs: Query for survey aggregates asynchronously
func PostAnalyticsSurveysAggregatesJobs(
	ctx context.Context,
	c *client.Client,
	body *SurveyAsyncAggregationQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/analytics/surveys/aggregates/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsSurveysAggregatesQuery: Query for survey aggregates
func PostAnalyticsSurveysAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *SurveyAggregationQuery,
) (*SurveyAggregateQueryResponse, error) {
	path := "/api/v2/analytics/surveys/aggregates/query"

	query := url.Values{}
	var out *SurveyAggregateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsTaskmanagementAggregatesJobs: Query for task management aggregates asynchronously
func PostAnalyticsTaskmanagementAggregatesJobs(
	ctx context.Context,
	c *client.Client,
	body *TaskManagementAsyncAggregationQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/analytics/taskmanagement/aggregates/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsTaskmanagementAggregatesQuery: Query for task management aggregates
func PostAnalyticsTaskmanagementAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *TaskManagementAggregationQuery,
) (*TaskManagementAggregateQueryResponse, error) {
	path := "/api/v2/analytics/taskmanagement/aggregates/query"

	query := url.Values{}
	var out *TaskManagementAggregateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsTaskmanagementMetricsQuery: Query for task management observations
func PostAnalyticsTaskmanagementMetricsQuery(
	ctx context.Context,
	c *client.Client,
	after string,
	pageSize int,
	body *TaskManagementObservationQuery,
) (*TaskManagementObservationQueryResponse, error) {
	path := "/api/v2/analytics/taskmanagement/metrics/query"

	query := url.Values{}
	if after != "" {
		query.Set("after", after)
	}
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *TaskManagementObservationQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsTeamsActivityQuery: Query for team activity observations
func PostAnalyticsTeamsActivityQuery(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	body *TeamActivityQuery,
) (*TeamActivityResponse, error) {
	path := "/api/v2/analytics/teams/activity/query"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *TeamActivityResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsTranscriptsAggregatesJobs: Query for transcript aggregates asynchronously
func PostAnalyticsTranscriptsAggregatesJobs(
	ctx context.Context,
	c *client.Client,
	body *TranscriptAsyncAggregationQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/analytics/transcripts/aggregates/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsTranscriptsAggregatesQuery: Query for transcript aggregates
func PostAnalyticsTranscriptsAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *TranscriptAggregationQuery,
) (*TranscriptAggregateQueryResponse, error) {
	path := "/api/v2/analytics/transcripts/aggregates/query"

	query := url.Values{}
	var out *TranscriptAggregateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsUsersActivityQuery: Query for user activity observations
func PostAnalyticsUsersActivityQuery(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	body *UserActivityQuery,
) (*UserActivityResponse, error) {
	path := "/api/v2/analytics/users/activity/query"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *UserActivityResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsUsersAggregatesJobs: Query for user aggregates asynchronously
func PostAnalyticsUsersAggregatesJobs(
	ctx context.Context,
	c *client.Client,
	body *UserAsyncAggregationQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/analytics/users/aggregates/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsUsersAggregatesQuery: Query for user aggregates
func PostAnalyticsUsersAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *UserAggregationQuery,
) (*UserAggregateQueryResponse, error) {
	path := "/api/v2/analytics/users/aggregates/query"

	query := url.Values{}
	var out *UserAggregateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsUsersDetailsJobs: Query for user details asynchronously
func PostAnalyticsUsersDetailsJobs(
	ctx context.Context,
	c *client.Client,
	body *AsyncUserDetailsQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/analytics/users/details/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsUsersDetailsQuery: Query for user details
func PostAnalyticsUsersDetailsQuery(
	ctx context.Context,
	c *client.Client,
	body *UserDetailsQuery,
) (*AnalyticsUserDetailsQueryResponse, error) {
	path := "/api/v2/analytics/users/details/query"

	query := url.Values{}
	var out *AnalyticsUserDetailsQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsUsersObservationsQuery: Query for user observations
func PostAnalyticsUsersObservationsQuery(
	ctx context.Context,
	c *client.Client,
	body *UserObservationQuery,
) (*UserObservationQueryResponse, error) {
	path := "/api/v2/analytics/users/observations/query"

	query := url.Values{}
	var out *UserObservationQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutAnalyticsDataretentionSettings: Update analytics data retention setting
func PutAnalyticsDataretentionSettings(
	ctx context.Context,
	c *client.Client,
	body *UpdateAnalyticsDataRetentionRequest,
) (*AnalyticsDataRetentionResponse, error) {
	path := "/api/v2/analytics/dataretention/settings"

	query := url.Values{}
	var out *AnalyticsDataRetentionResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
