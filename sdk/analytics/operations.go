package analytics

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteAnalyticsActionsAggregatesJob calls the DELETE /api/v2/analytics/actions/aggregates/jobs/{jobId} endpoint.
// Delete/cancel an async request for action aggregates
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

// DeleteAnalyticsAgentcopilotsAggregatesJob calls the DELETE /api/v2/analytics/agentcopilots/aggregates/jobs/{jobId} endpoint.
// Delete/cancel an async request for agent copilot aggregates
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

// DeleteAnalyticsAgenticvirtualagentsAggregatesJob calls the DELETE /api/v2/analytics/agenticvirtualagents/aggregates/jobs/{jobId} endpoint.
// Delete/cancel an async request for agentic virtual agent aggregates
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

// DeleteAnalyticsBotsAggregatesJob calls the DELETE /api/v2/analytics/bots/aggregates/jobs/{jobId} endpoint.
// Delete/cancel an async request for bot aggregates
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

// DeleteAnalyticsCasemanagementAggregatesJob calls the DELETE /api/v2/analytics/casemanagement/aggregates/jobs/{jobId} endpoint.
// Delete/cancel an async request for case management aggregates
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

// DeleteAnalyticsConversationsAggregatesJob calls the DELETE /api/v2/analytics/conversations/aggregates/jobs/{jobId} endpoint.
// Delete/cancel an async request for conversation aggregates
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

// DeleteAnalyticsConversationsDetailsJob calls the DELETE /api/v2/analytics/conversations/details/jobs/{jobId} endpoint.
// Delete/cancel an async details job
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

// DeleteAnalyticsCopilotsAggregatesJob calls the DELETE /api/v2/analytics/copilots/aggregates/jobs/{jobId} endpoint.
// Delete/cancel an async request for copilot aggregates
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

// DeleteAnalyticsEvaluationsAggregatesJob calls the DELETE /api/v2/analytics/evaluations/aggregates/jobs/{jobId} endpoint.
// Delete/cancel an async request for evaluation aggregates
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

// DeleteAnalyticsFlowexecutionsAggregatesJob calls the DELETE /api/v2/analytics/flowexecutions/aggregates/jobs/{jobId} endpoint.
// Delete/cancel an async request for flow execution aggregates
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

// DeleteAnalyticsFlowsAggregatesJob calls the DELETE /api/v2/analytics/flows/aggregates/jobs/{jobId} endpoint.
// Delete/cancel an async request for flow aggregates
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

// DeleteAnalyticsJourneysAggregatesJob calls the DELETE /api/v2/analytics/journeys/aggregates/jobs/{jobId} endpoint.
// Delete/cancel an async request for journey aggregates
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

// DeleteAnalyticsKnowledgeAggregatesJob calls the DELETE /api/v2/analytics/knowledge/aggregates/jobs/{jobId} endpoint.
// Delete/cancel an async request for knowledge aggregates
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

// DeleteAnalyticsKpiattributionsAggregatesJob calls the DELETE /api/v2/analytics/kpiattributions/aggregates/jobs/{jobId} endpoint.
// Delete/cancel an async request for KPI attribution aggregates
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

// DeleteAnalyticsResolutionsAggregatesJob calls the DELETE /api/v2/analytics/resolutions/aggregates/jobs/{jobId} endpoint.
// Delete/cancel an async request for resolution aggregates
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

// DeleteAnalyticsSummariesAggregatesJob calls the DELETE /api/v2/analytics/summaries/aggregates/jobs/{jobId} endpoint.
// Delete/cancel an async request for summary aggregates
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

// DeleteAnalyticsSurveysAggregatesJob calls the DELETE /api/v2/analytics/surveys/aggregates/jobs/{jobId} endpoint.
// Delete/cancel an async request for survey aggregates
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

// DeleteAnalyticsTaskmanagementAggregatesJob calls the DELETE /api/v2/analytics/taskmanagement/aggregates/jobs/{jobId} endpoint.
// Delete/cancel an async request for task management aggregates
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

// DeleteAnalyticsTranscriptsAggregatesJob calls the DELETE /api/v2/analytics/transcripts/aggregates/jobs/{jobId} endpoint.
// Delete/cancel an async request for transcript aggregates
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

// DeleteAnalyticsUsersAggregatesJob calls the DELETE /api/v2/analytics/users/aggregates/jobs/{jobId} endpoint.
// Delete/cancel an async request for user aggregates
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

// DeleteAnalyticsUsersDetailsJob calls the DELETE /api/v2/analytics/users/details/jobs/{jobId} endpoint.
// Delete/cancel an async request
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

// GetAnalyticsActionsAggregatesJob calls the GET /api/v2/analytics/actions/aggregates/jobs/{jobId} endpoint.
// Get status for async query for action aggregates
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

type GetAnalyticsActionsAggregatesJobResultsOptions struct {
	Cursor *string
}

// GetAnalyticsActionsAggregatesJobResults calls the GET /api/v2/analytics/actions/aggregates/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async aggregates query
func GetAnalyticsActionsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetAnalyticsActionsAggregatesJobResultsOptions,
) (*ActionAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/actions/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *ActionAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsAgentStatus calls the GET /api/v2/analytics/agents/{userId}/status endpoint.
// Get an agent and their active sessions by user ID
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

// GetAnalyticsAgentcopilotsAggregatesJob calls the GET /api/v2/analytics/agentcopilots/aggregates/jobs/{jobId} endpoint.
// Get status for async query for agent copilot aggregates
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

type GetAnalyticsAgentcopilotsAggregatesJobResultsOptions struct {
	Cursor *string
}

// GetAnalyticsAgentcopilotsAggregatesJobResults calls the GET /api/v2/analytics/agentcopilots/aggregates/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async aggregates query
func GetAnalyticsAgentcopilotsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetAnalyticsAgentcopilotsAggregatesJobResultsOptions,
) (*AgentCopilotAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/agentcopilots/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *AgentCopilotAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsAgenticvirtualagentsAggregatesJob calls the GET /api/v2/analytics/agenticvirtualagents/aggregates/jobs/{jobId} endpoint.
// Get status for async query for agentic virtual agent aggregates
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

type GetAnalyticsAgenticvirtualagentsAggregatesJobResultsOptions struct {
	Cursor *string
}

// GetAnalyticsAgenticvirtualagentsAggregatesJobResults calls the GET /api/v2/analytics/agenticvirtualagents/aggregates/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async agentic virtual agent aggregates query
func GetAnalyticsAgenticvirtualagentsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetAnalyticsAgenticvirtualagentsAggregatesJobResultsOptions,
) (*AgenticVirtualAgentAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/agenticvirtualagents/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *AgenticVirtualAgentAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetAnalyticsBotflowDivisionsReportingturnsOptions struct {
	After            *string
	PageSize         *string
	Interval         *string
	ActionId         *string
	SessionId        *string
	Language         *string
	AskActionResults *string
}

// GetAnalyticsBotflowDivisionsReportingturns calls the GET /api/v2/analytics/botflows/{botFlowId}/divisions/reportingturns endpoint.
// Get Reporting Turns (division aware).
//
// Returns the reporting turns for the specified flow, filtered by the clients divisions and grouped by session, in reverse chronological order from the date the session was created, with the reporting turns from the most recent session appearing at the start of the list. It is expected that the client will URL encode the request URI once only. For pagination, clients should keep sending requests using the value of 'nextUri' in the response, until it's no longer present, only then have all items have been returned. The 'nextUri' value in the response is already URL encoded (so it doesn't need to be encoded again). Note: resources returned by this endpoint are not persisted indefinitely, as they are deleted after approximately, but not before, 10 days.
func GetAnalyticsBotflowDivisionsReportingturns(
	ctx context.Context,
	c *client.Client,
	botFlowId string,
	opts *GetAnalyticsBotflowDivisionsReportingturnsOptions,
) (*ReportingTurnsResponse, error) {
	path := "/api/v2/analytics/botflows/{botFlowId}/divisions/reportingturns"
	path = strings.ReplaceAll(path, "{"+"botFlowId"+"}", url.PathEscape(fmt.Sprint(botFlowId)))

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		if opts.Interval != nil {
			query.Set("interval", *opts.Interval)
		}
		if opts.ActionId != nil {
			query.Set("actionId", *opts.ActionId)
		}
		if opts.SessionId != nil {
			query.Set("sessionId", *opts.SessionId)
		}
		if opts.Language != nil {
			query.Set("language", *opts.Language)
		}
		if opts.AskActionResults != nil {
			query.Set("askActionResults", *opts.AskActionResults)
		}
	}
	var out *ReportingTurnsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetAnalyticsBotflowReportingturnsOptions struct {
	After            *string
	PageSize         *string
	Interval         *string
	ActionId         *string
	SessionId        *string
	Language         *string
	AskActionResults *string
}

// GetAnalyticsBotflowReportingturns calls the GET /api/v2/analytics/botflows/{botFlowId}/reportingturns endpoint.
// Get Reporting Turns.
//
// Deprecated: Please use GET /analytics/botflows/{botFlowId}/divisions/reportingturns instead. Returns the reporting turns grouped by session, in reverse chronological order from the date the session was created, with the reporting turns from the most recent session appearing at the start of the list. It is expected that the client will URL encode the request URI once only. For pagination, clients should keep sending requests using the value of 'nextUri' in the response, until it's no longer present, only then have all items have been returned. The 'nextUri' value in the response is already URL encoded (so it doesn't need to be encoded again). Note: resources returned by this endpoint are not persisted indefinitely, as they are deleted after approximately, but not before, 10 days.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetAnalyticsBotflowReportingturns(
	ctx context.Context,
	c *client.Client,
	botFlowId string,
	opts *GetAnalyticsBotflowReportingturnsOptions,
) (*ReportingTurnsResponse, error) {
	path := "/api/v2/analytics/botflows/{botFlowId}/reportingturns"
	path = strings.ReplaceAll(path, "{"+"botFlowId"+"}", url.PathEscape(fmt.Sprint(botFlowId)))

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		if opts.Interval != nil {
			query.Set("interval", *opts.Interval)
		}
		if opts.ActionId != nil {
			query.Set("actionId", *opts.ActionId)
		}
		if opts.SessionId != nil {
			query.Set("sessionId", *opts.SessionId)
		}
		if opts.Language != nil {
			query.Set("language", *opts.Language)
		}
		if opts.AskActionResults != nil {
			query.Set("askActionResults", *opts.AskActionResults)
		}
	}
	var out *ReportingTurnsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetAnalyticsBotflowSessionsOptions struct {
	After               *string
	PageSize            *string
	Interval            *string
	BotResultCategories *string
	EndLanguage         *string
}

// GetAnalyticsBotflowSessions calls the GET /api/v2/analytics/botflows/{botFlowId}/sessions endpoint.
// Get Bot Flow Sessions.
//
// Returns the bot flow sessions in reverse chronological order from the date they were created. It is expected that the client will URL encode the request URI once only. For pagination, clients should keep sending requests using the value of 'nextUri' in the response, until it's no longer present, only then have all items have been returned. The 'nextUri' value in the response is already URL encoded (so it doesn't need to be encoded again). Note: resources returned by this endpoint are not persisted indefinitely, as they are deleted after approximately, but not before, 10 days.
func GetAnalyticsBotflowSessions(
	ctx context.Context,
	c *client.Client,
	botFlowId string,
	opts *GetAnalyticsBotflowSessionsOptions,
) (*SessionsResponse, error) {
	path := "/api/v2/analytics/botflows/{botFlowId}/sessions"
	path = strings.ReplaceAll(path, "{"+"botFlowId"+"}", url.PathEscape(fmt.Sprint(botFlowId)))

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		if opts.Interval != nil {
			query.Set("interval", *opts.Interval)
		}
		if opts.BotResultCategories != nil {
			query.Set("botResultCategories", *opts.BotResultCategories)
		}
		if opts.EndLanguage != nil {
			query.Set("endLanguage", *opts.EndLanguage)
		}
	}
	var out *SessionsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsBotsAggregatesJob calls the GET /api/v2/analytics/bots/aggregates/jobs/{jobId} endpoint.
// Get status for async query for bot aggregates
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

type GetAnalyticsBotsAggregatesJobResultsOptions struct {
	Cursor *string
}

// GetAnalyticsBotsAggregatesJobResults calls the GET /api/v2/analytics/bots/aggregates/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async aggregates query
func GetAnalyticsBotsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetAnalyticsBotsAggregatesJobResultsOptions,
) (*BotAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/bots/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *BotAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsCasemanagementAggregatesJob calls the GET /api/v2/analytics/casemanagement/aggregates/jobs/{jobId} endpoint.
// Get status for async query for case management aggregates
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

type GetAnalyticsCasemanagementAggregatesJobResultsOptions struct {
	Cursor *string
}

// GetAnalyticsCasemanagementAggregatesJobResults calls the GET /api/v2/analytics/casemanagement/aggregates/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async case management query
func GetAnalyticsCasemanagementAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetAnalyticsCasemanagementAggregatesJobResultsOptions,
) (*CaseManagementAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/casemanagement/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *CaseManagementAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsConversationDetails calls the GET /api/v2/analytics/conversations/{conversationId}/details endpoint.
// Get a conversation by id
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

// GetAnalyticsConversationsAggregatesJob calls the GET /api/v2/analytics/conversations/aggregates/jobs/{jobId} endpoint.
// Get status for async query for conversation aggregates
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

type GetAnalyticsConversationsAggregatesJobResultsOptions struct {
	Cursor *string
}

// GetAnalyticsConversationsAggregatesJobResults calls the GET /api/v2/analytics/conversations/aggregates/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async aggregates query
func GetAnalyticsConversationsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetAnalyticsConversationsAggregatesJobResultsOptions,
) (*ConversationAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/conversations/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *ConversationAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetAnalyticsConversationsDetailsOptions struct {
	Id []string
}

// GetAnalyticsConversationsDetails calls the GET /api/v2/analytics/conversations/details endpoint.
// Gets multiple conversations by id
func GetAnalyticsConversationsDetails(
	ctx context.Context,
	c *client.Client,
	opts *GetAnalyticsConversationsDetailsOptions,
) (*AnalyticsConversationWithoutAttributesMultiGetResponse, error) {
	path := "/api/v2/analytics/conversations/details"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
	}
	var out *AnalyticsConversationWithoutAttributesMultiGetResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsConversationsDetailsJob calls the GET /api/v2/analytics/conversations/details/jobs/{jobId} endpoint.
// Get status for async query for conversation details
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

type GetAnalyticsConversationsDetailsJobResultsOptions struct {
	Cursor   *string
	PageSize *int
}

// GetAnalyticsConversationsDetailsJobResults calls the GET /api/v2/analytics/conversations/details/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async details job
func GetAnalyticsConversationsDetailsJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetAnalyticsConversationsDetailsJobResultsOptions,
) (*AnalyticsConversationAsyncQueryResponse, error) {
	path := "/api/v2/analytics/conversations/details/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *AnalyticsConversationAsyncQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsConversationsDetailsJobsAvailability calls the GET /api/v2/analytics/conversations/details/jobs/availability endpoint.
// Lookup the datalake availability date and time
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

// GetAnalyticsCopilotsAggregatesJob calls the GET /api/v2/analytics/copilots/aggregates/jobs/{jobId} endpoint.
// Get status for async query for copilot aggregates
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

type GetAnalyticsCopilotsAggregatesJobResultsOptions struct {
	Cursor *string
}

// GetAnalyticsCopilotsAggregatesJobResults calls the GET /api/v2/analytics/copilots/aggregates/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async aggregates query
func GetAnalyticsCopilotsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetAnalyticsCopilotsAggregatesJobResultsOptions,
) (*CopilotAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/copilots/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *CopilotAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsDataextractionDownload calls the GET /api/v2/analytics/dataextraction/downloads/{downloadId} endpoint.
// Get analytics data warehouse file download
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

type GetAnalyticsDataextractionDownloadsMetadataOptions struct {
	Before     *string
	After      *string
	PageSize   *string
	DataSchema *string
	DateStart  *string
	DateEnd    *string
}

// GetAnalyticsDataextractionDownloadsMetadata calls the GET /api/v2/analytics/dataextraction/downloads/metadata endpoint.
// Get metadata on files available for extraction
func GetAnalyticsDataextractionDownloadsMetadata(
	ctx context.Context,
	c *client.Client,
	opts *GetAnalyticsDataextractionDownloadsMetadataOptions,
) (*DataExtractionFileSchemaListing, error) {
	path := "/api/v2/analytics/dataextraction/downloads/metadata"

	query := url.Values{}
	if opts != nil {
		if opts.Before != nil {
			query.Set("before", *opts.Before)
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		if opts.DataSchema != nil {
			query.Set("dataSchema", *opts.DataSchema)
		}
		if opts.DateStart != nil {
			query.Set("dateStart", *opts.DateStart)
		}
		if opts.DateEnd != nil {
			query.Set("dateEnd", *opts.DateEnd)
		}
	}
	var out *DataExtractionFileSchemaListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsDataretentionSettings calls the GET /api/v2/analytics/dataretention/settings endpoint.
// Get analytics data retention setting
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

// GetAnalyticsEvaluationsAggregatesJob calls the GET /api/v2/analytics/evaluations/aggregates/jobs/{jobId} endpoint.
// Get status for async query for evaluation aggregates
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

type GetAnalyticsEvaluationsAggregatesJobResultsOptions struct {
	Cursor *string
}

// GetAnalyticsEvaluationsAggregatesJobResults calls the GET /api/v2/analytics/evaluations/aggregates/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async aggregates query
func GetAnalyticsEvaluationsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetAnalyticsEvaluationsAggregatesJobResultsOptions,
) (*EvaluationAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/evaluations/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *EvaluationAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsFlowexecutionsAggregatesJob calls the GET /api/v2/analytics/flowexecutions/aggregates/jobs/{jobId} endpoint.
// Get status for async query for flow execution aggregates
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

type GetAnalyticsFlowexecutionsAggregatesJobResultsOptions struct {
	Cursor *string
}

// GetAnalyticsFlowexecutionsAggregatesJobResults calls the GET /api/v2/analytics/flowexecutions/aggregates/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async aggregates query
func GetAnalyticsFlowexecutionsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetAnalyticsFlowexecutionsAggregatesJobResultsOptions,
) (*FlowExecutionAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/flowexecutions/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *FlowExecutionAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsFlowsAggregatesJob calls the GET /api/v2/analytics/flows/aggregates/jobs/{jobId} endpoint.
// Get status for async query for Flow aggregates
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

type GetAnalyticsFlowsAggregatesJobResultsOptions struct {
	Cursor *string
}

// GetAnalyticsFlowsAggregatesJobResults calls the GET /api/v2/analytics/flows/aggregates/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async aggregates query
func GetAnalyticsFlowsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetAnalyticsFlowsAggregatesJobResultsOptions,
) (*FlowAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/flows/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *FlowAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsJourneysAggregatesJob calls the GET /api/v2/analytics/journeys/aggregates/jobs/{jobId} endpoint.
// Get status for async query for journey aggregates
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

type GetAnalyticsJourneysAggregatesJobResultsOptions struct {
	Cursor *string
}

// GetAnalyticsJourneysAggregatesJobResults calls the GET /api/v2/analytics/journeys/aggregates/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async aggregates query
func GetAnalyticsJourneysAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetAnalyticsJourneysAggregatesJobResultsOptions,
) (*JourneyAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/journeys/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *JourneyAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsKnowledgeAggregatesJob calls the GET /api/v2/analytics/knowledge/aggregates/jobs/{jobId} endpoint.
// Get status for async query for knowledge aggregates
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

type GetAnalyticsKnowledgeAggregatesJobResultsOptions struct {
	Cursor *string
}

// GetAnalyticsKnowledgeAggregatesJobResults calls the GET /api/v2/analytics/knowledge/aggregates/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async aggregates query
func GetAnalyticsKnowledgeAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetAnalyticsKnowledgeAggregatesJobResultsOptions,
) (*KnowledgeAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/knowledge/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *KnowledgeAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsKpiattributionsAggregatesJob calls the GET /api/v2/analytics/kpiattributions/aggregates/jobs/{jobId} endpoint.
// Get status for async query for KPI attribution aggregates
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

type GetAnalyticsKpiattributionsAggregatesJobResultsOptions struct {
	Cursor *string
}

// GetAnalyticsKpiattributionsAggregatesJobResults calls the GET /api/v2/analytics/kpiattributions/aggregates/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async KPI attribution aggregates query
func GetAnalyticsKpiattributionsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetAnalyticsKpiattributionsAggregatesJobResultsOptions,
) (*KpiAttributionAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/kpiattributions/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *KpiAttributionAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsReportingDashboardsUser calls the GET /api/v2/analytics/reporting/dashboards/users/{userId} endpoint.
// Get dashboards summary for a user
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

type GetAnalyticsReportingDashboardsUsersOptions struct {
	SortBy      *string
	PageNumber  *int
	PageSize    *int
	Id          []string
	State       *string
	DeletedOnly *bool
}

// GetAnalyticsReportingDashboardsUsers calls the GET /api/v2/analytics/reporting/dashboards/users endpoint.
// Get dashboards summary for users in a org
func GetAnalyticsReportingDashboardsUsers(
	ctx context.Context,
	c *client.Client,
	opts *GetAnalyticsReportingDashboardsUsersOptions,
) (*DashboardUserListing, error) {
	path := "/api/v2/analytics/reporting/dashboards/users"

	query := url.Values{}
	if opts != nil {
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.State != nil {
			query.Set("state", *opts.State)
		}
		if opts.DeletedOnly != nil {
			query.Set("deletedOnly", fmt.Sprint(*opts.DeletedOnly))
		}
	}
	var out *DashboardUserListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsReportingDashboardsUsersAllPages fetches all pages from GetAnalyticsReportingDashboardsUsers and concatenates Entities into a single *DashboardUserListing.
func GetAnalyticsReportingDashboardsUsersAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetAnalyticsReportingDashboardsUsersOptions,
) (*DashboardUserListing, error) {
	var reqOpts GetAnalyticsReportingDashboardsUsersOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetAnalyticsReportingDashboardsUsers(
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

		nextPage, err := GetAnalyticsReportingDashboardsUsers(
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

type GetAnalyticsReportingExportsOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetAnalyticsReportingExports calls the GET /api/v2/analytics/reporting/exports endpoint.
// Get all view export requests for a user
func GetAnalyticsReportingExports(
	ctx context.Context,
	c *client.Client,
	opts *GetAnalyticsReportingExportsOptions,
) (*ReportingExportJobListing, error) {
	path := "/api/v2/analytics/reporting/exports"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *ReportingExportJobListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsReportingExportsAllPages fetches all pages from GetAnalyticsReportingExports and concatenates Entities into a single *ReportingExportJobListing.
func GetAnalyticsReportingExportsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetAnalyticsReportingExportsOptions,
) (*ReportingExportJobListing, error) {
	var reqOpts GetAnalyticsReportingExportsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetAnalyticsReportingExports(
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

		nextPage, err := GetAnalyticsReportingExports(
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

// GetAnalyticsReportingExportsMetadata calls the GET /api/v2/analytics/reporting/exports/metadata endpoint.
// Get all export metadata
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

// GetAnalyticsReportingSettings calls the GET /api/v2/analytics/reporting/settings endpoint.
// Get AnalyticsReportingSettings for an organization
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

type GetAnalyticsReportingSettingsDashboardsQueryOptions struct {
	Name           *string
	DashboardState *string
	SortBy         *string
	PageNumber     *int
	PageSize       *int
}

// GetAnalyticsReportingSettingsDashboardsQuery calls the GET /api/v2/analytics/reporting/settings/dashboards/query endpoint.
// Get list of dashboard configurations
func GetAnalyticsReportingSettingsDashboardsQuery(
	ctx context.Context,
	c *client.Client,
	dashboardType string,
	dashboardAccessFilter string,
	opts *GetAnalyticsReportingSettingsDashboardsQueryOptions,
) (*DashboardConfigurationListing, error) {
	path := "/api/v2/analytics/reporting/settings/dashboards/query"

	query := url.Values{}
	if dashboardType != "" {
		query.Set("dashboardType", dashboardType)
	}
	if dashboardAccessFilter != "" {
		query.Set("dashboardAccessFilter", dashboardAccessFilter)
	}
	if opts != nil {
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.DashboardState != nil {
			query.Set("dashboardState", *opts.DashboardState)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *DashboardConfigurationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsReportingSettingsDashboardsQueryAllPages fetches all pages from GetAnalyticsReportingSettingsDashboardsQuery and concatenates Entities into a single *DashboardConfigurationListing.
func GetAnalyticsReportingSettingsDashboardsQueryAllPages(
	ctx context.Context,
	c *client.Client,
	dashboardType string,
	dashboardAccessFilter string,
	opts *GetAnalyticsReportingSettingsDashboardsQueryOptions,
) (*DashboardConfigurationListing, error) {
	var reqOpts GetAnalyticsReportingSettingsDashboardsQueryOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetAnalyticsReportingSettingsDashboardsQuery(
		ctx,
		c,
		dashboardType,
		dashboardAccessFilter,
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

		nextPage, err := GetAnalyticsReportingSettingsDashboardsQuery(
			ctx,
			c,
			dashboardType,
			dashboardAccessFilter,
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

type GetAnalyticsReportingSettingsUserDashboardsOptions struct {
	SortBy       *string
	PageNumber   *int
	PageSize     *int
	PublicOnly   *bool
	FavoriteOnly *bool
	DeletedOnly  *bool
	Name         *string
}

// GetAnalyticsReportingSettingsUserDashboards calls the GET /api/v2/analytics/reporting/settings/users/{userId}/dashboards endpoint.
// Get list of dashboards for an user
func GetAnalyticsReportingSettingsUserDashboards(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetAnalyticsReportingSettingsUserDashboardsOptions,
) (*DashboardConfigurationListing, error) {
	path := "/api/v2/analytics/reporting/settings/users/{userId}/dashboards"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if opts != nil {
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PublicOnly != nil {
			query.Set("publicOnly", fmt.Sprint(*opts.PublicOnly))
		}
		if opts.FavoriteOnly != nil {
			query.Set("favoriteOnly", fmt.Sprint(*opts.FavoriteOnly))
		}
		if opts.DeletedOnly != nil {
			query.Set("deletedOnly", fmt.Sprint(*opts.DeletedOnly))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
	}
	var out *DashboardConfigurationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsReportingSettingsUserDashboardsAllPages fetches all pages from GetAnalyticsReportingSettingsUserDashboards and concatenates Entities into a single *DashboardConfigurationListing.
func GetAnalyticsReportingSettingsUserDashboardsAllPages(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetAnalyticsReportingSettingsUserDashboardsOptions,
) (*DashboardConfigurationListing, error) {
	var reqOpts GetAnalyticsReportingSettingsUserDashboardsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetAnalyticsReportingSettingsUserDashboards(
		ctx,
		c,
		userId,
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

		nextPage, err := GetAnalyticsReportingSettingsUserDashboards(
			ctx,
			c,
			userId,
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

// GetAnalyticsResolutionsAggregatesJob calls the GET /api/v2/analytics/resolutions/aggregates/jobs/{jobId} endpoint.
// Get status for async query for resolution aggregates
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

type GetAnalyticsResolutionsAggregatesJobResultsOptions struct {
	Cursor *string
}

// GetAnalyticsResolutionsAggregatesJobResults calls the GET /api/v2/analytics/resolutions/aggregates/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async aggregates query
func GetAnalyticsResolutionsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetAnalyticsResolutionsAggregatesJobResultsOptions,
) (*ResolutionAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/resolutions/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *ResolutionAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsSummariesAggregatesJob calls the GET /api/v2/analytics/summaries/aggregates/jobs/{jobId} endpoint.
// Get status for async query for summary aggregates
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

type GetAnalyticsSummariesAggregatesJobResultsOptions struct {
	Cursor *string
}

// GetAnalyticsSummariesAggregatesJobResults calls the GET /api/v2/analytics/summaries/aggregates/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async aggregates query
func GetAnalyticsSummariesAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetAnalyticsSummariesAggregatesJobResultsOptions,
) (*SummaryAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/summaries/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *SummaryAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsSurveysAggregatesJob calls the GET /api/v2/analytics/surveys/aggregates/jobs/{jobId} endpoint.
// Get status for async query for survey aggregates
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

type GetAnalyticsSurveysAggregatesJobResultsOptions struct {
	Cursor *string
}

// GetAnalyticsSurveysAggregatesJobResults calls the GET /api/v2/analytics/surveys/aggregates/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async aggregates query
func GetAnalyticsSurveysAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetAnalyticsSurveysAggregatesJobResultsOptions,
) (*SurveyAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/surveys/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *SurveyAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsTaskmanagementAggregatesJob calls the GET /api/v2/analytics/taskmanagement/aggregates/jobs/{jobId} endpoint.
// Get status for async query for task management aggregates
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

type GetAnalyticsTaskmanagementAggregatesJobResultsOptions struct {
	Cursor *string
}

// GetAnalyticsTaskmanagementAggregatesJobResults calls the GET /api/v2/analytics/taskmanagement/aggregates/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async task management query
func GetAnalyticsTaskmanagementAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetAnalyticsTaskmanagementAggregatesJobResultsOptions,
) (*TaskManagementAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/taskmanagement/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *TaskManagementAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsTranscriptsAggregatesJob calls the GET /api/v2/analytics/transcripts/aggregates/jobs/{jobId} endpoint.
// Get status for async query for transcript aggregates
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

type GetAnalyticsTranscriptsAggregatesJobResultsOptions struct {
	Cursor *string
}

// GetAnalyticsTranscriptsAggregatesJobResults calls the GET /api/v2/analytics/transcripts/aggregates/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async aggregates query
func GetAnalyticsTranscriptsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetAnalyticsTranscriptsAggregatesJobResultsOptions,
) (*TranscriptAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/transcripts/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *TranscriptAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsUsersAggregatesJob calls the GET /api/v2/analytics/users/aggregates/jobs/{jobId} endpoint.
// Get status for async query for user aggregates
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

type GetAnalyticsUsersAggregatesJobResultsOptions struct {
	Cursor *string
}

// GetAnalyticsUsersAggregatesJobResults calls the GET /api/v2/analytics/users/aggregates/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async aggregates query
func GetAnalyticsUsersAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetAnalyticsUsersAggregatesJobResultsOptions,
) (*UserAsyncAggregateQueryResponse, error) {
	path := "/api/v2/analytics/users/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *UserAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsUsersDetailsJob calls the GET /api/v2/analytics/users/details/jobs/{jobId} endpoint.
// Get status for async query for user details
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

type GetAnalyticsUsersDetailsJobResultsOptions struct {
	Cursor   *string
	PageSize *int
}

// GetAnalyticsUsersDetailsJobResults calls the GET /api/v2/analytics/users/details/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async query
func GetAnalyticsUsersDetailsJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetAnalyticsUsersDetailsJobResultsOptions,
) (*AnalyticsUserDetailsAsyncQueryResponse, error) {
	path := "/api/v2/analytics/users/details/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *AnalyticsUserDetailsAsyncQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAnalyticsUsersDetailsJobsAvailability calls the GET /api/v2/analytics/users/details/jobs/availability endpoint.
// Lookup the datalake availability date and time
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

// PatchAnalyticsReportingSettings calls the PATCH /api/v2/analytics/reporting/settings endpoint.
// Patch AnalyticsReportingSettings values for an organization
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

// PostAnalyticsActionsAggregatesJobs calls the POST /api/v2/analytics/actions/aggregates/jobs endpoint.
// Query for action aggregates asynchronously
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

// PostAnalyticsActionsAggregatesQuery calls the POST /api/v2/analytics/actions/aggregates/query endpoint.
// Query for action aggregates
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

// PostAnalyticsAgentcopilotsAggregatesJobs calls the POST /api/v2/analytics/agentcopilots/aggregates/jobs endpoint.
// Query for agent copilot aggregates asynchronously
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

// PostAnalyticsAgentcopilotsAggregatesQuery calls the POST /api/v2/analytics/agentcopilots/aggregates/query endpoint.
// Query for agent copilot aggregates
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

// PostAnalyticsAgenticvirtualagentsAggregatesJobs calls the POST /api/v2/analytics/agenticvirtualagents/aggregates/jobs endpoint.
// Query for agentic virtual agent aggregates asynchronously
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

// PostAnalyticsAgenticvirtualagentsAggregatesQuery calls the POST /api/v2/analytics/agenticvirtualagents/aggregates/query endpoint.
// Query for agentic virtual agent aggregates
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

type PostAnalyticsAgentsStatusCountsOptions struct {
	GroupBy []string
}

// PostAnalyticsAgentsStatusCounts calls the POST /api/v2/analytics/agents/status/counts endpoint.
// Count agents by different groupings
func PostAnalyticsAgentsStatusCounts(
	ctx context.Context,
	c *client.Client,
	body *AgentStateCountsRequest,
	opts *PostAnalyticsAgentsStatusCountsOptions,
) (*AnalyticsAgentStateCountsResponse, error) {
	path := "/api/v2/analytics/agents/status/counts"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.GroupBy {
			if v != "" {
				query.Add("groupBy", v)
			}
		}
	}
	var out *AnalyticsAgentStateCountsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsAgentsStatusQuery calls the POST /api/v2/analytics/agents/status/query endpoint.
// Retrieve the top 50 agents matching the query filters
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

// PostAnalyticsBotsAggregatesJobs calls the POST /api/v2/analytics/bots/aggregates/jobs endpoint.
// Query for bot aggregates asynchronously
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

// PostAnalyticsBotsAggregatesQuery calls the POST /api/v2/analytics/bots/aggregates/query endpoint.
// Query for bot aggregates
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

// PostAnalyticsCasemanagementAggregatesJobs calls the POST /api/v2/analytics/casemanagement/aggregates/jobs endpoint.
// Query for case management aggregates asynchronously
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

// PostAnalyticsCasemanagementAggregatesQuery calls the POST /api/v2/analytics/casemanagement/aggregates/query endpoint.
// Query for case management aggregates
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

// PostAnalyticsConversationDetailsProperties calls the POST /api/v2/analytics/conversations/{conversationId}/details/properties endpoint.
// Index conversation properties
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

type PostAnalyticsConversationsActivityQueryOptions struct {
	PageSize   *int
	PageNumber *int
}

// PostAnalyticsConversationsActivityQuery calls the POST /api/v2/analytics/conversations/activity/query endpoint.
// Query for conversation activity observations
func PostAnalyticsConversationsActivityQuery(
	ctx context.Context,
	c *client.Client,
	body *ConversationActivityQuery,
	opts *PostAnalyticsConversationsActivityQueryOptions,
) (*ConversationActivityResponse, error) {
	path := "/api/v2/analytics/conversations/activity/query"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *ConversationActivityResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsConversationsAggregatesJobs calls the POST /api/v2/analytics/conversations/aggregates/jobs endpoint.
// Query for conversation aggregates asynchronously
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

// PostAnalyticsConversationsAggregatesQuery calls the POST /api/v2/analytics/conversations/aggregates/query endpoint.
// Query for conversation aggregates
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

// PostAnalyticsConversationsDetailsJobs calls the POST /api/v2/analytics/conversations/details/jobs endpoint.
// Query for conversation details asynchronously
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

// PostAnalyticsConversationsDetailsQuery calls the POST /api/v2/analytics/conversations/details/query endpoint.
// Query for conversation details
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

// PostAnalyticsCopilotsAggregatesJobs calls the POST /api/v2/analytics/copilots/aggregates/jobs endpoint.
// Query for copilot aggregates asynchronously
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

// PostAnalyticsCopilotsAggregatesQuery calls the POST /api/v2/analytics/copilots/aggregates/query endpoint.
// Query for copilot aggregates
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

// PostAnalyticsDataextractionDownloadsBulk calls the POST /api/v2/analytics/dataextraction/downloads/bulk endpoint.
// Get download URLs for analytics data warehouse files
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

// PostAnalyticsEvaluationsAggregatesJobs calls the POST /api/v2/analytics/evaluations/aggregates/jobs endpoint.
// Query for evaluation aggregates asynchronously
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

// PostAnalyticsEvaluationsAggregatesQuery calls the POST /api/v2/analytics/evaluations/aggregates/query endpoint.
// Query for evaluation aggregates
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

// PostAnalyticsFlowexecutionsAggregatesJobs calls the POST /api/v2/analytics/flowexecutions/aggregates/jobs endpoint.
// Query for flow execution aggregates asynchronously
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

// PostAnalyticsFlowexecutionsAggregatesQuery calls the POST /api/v2/analytics/flowexecutions/aggregates/query endpoint.
// Query for flow execution aggregates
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

type PostAnalyticsFlowsActivityQueryOptions struct {
	PageSize   *int
	PageNumber *int
}

// PostAnalyticsFlowsActivityQuery calls the POST /api/v2/analytics/flows/activity/query endpoint.
// Query for flow activity observations
func PostAnalyticsFlowsActivityQuery(
	ctx context.Context,
	c *client.Client,
	body *FlowActivityQuery,
	opts *PostAnalyticsFlowsActivityQueryOptions,
) (*FlowActivityResponse, error) {
	path := "/api/v2/analytics/flows/activity/query"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *FlowActivityResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsFlowsAggregatesJobs calls the POST /api/v2/analytics/flows/aggregates/jobs endpoint.
// Query for flow aggregates asynchronously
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

// PostAnalyticsFlowsAggregatesQuery calls the POST /api/v2/analytics/flows/aggregates/query endpoint.
// Query for flow aggregates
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

// PostAnalyticsFlowsObservationsQuery calls the POST /api/v2/analytics/flows/observations/query endpoint.
// Query for flow observations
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

// PostAnalyticsJourneysAggregatesJobs calls the POST /api/v2/analytics/journeys/aggregates/jobs endpoint.
// Query for journey aggregates asynchronously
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

// PostAnalyticsJourneysAggregatesQuery calls the POST /api/v2/analytics/journeys/aggregates/query endpoint.
// Query for journey aggregates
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

// PostAnalyticsKnowledgeAggregatesJobs calls the POST /api/v2/analytics/knowledge/aggregates/jobs endpoint.
// Query for knowledge aggregates asynchronously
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

// PostAnalyticsKnowledgeAggregatesQuery calls the POST /api/v2/analytics/knowledge/aggregates/query endpoint.
// Query for knowledge aggregates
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

// PostAnalyticsKpiattributionsAggregatesJobs calls the POST /api/v2/analytics/kpiattributions/aggregates/jobs endpoint.
// Query for KPI attribution aggregates asynchronously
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

// PostAnalyticsKpiattributionsAggregatesQuery calls the POST /api/v2/analytics/kpiattributions/aggregates/query endpoint.
// Query for KPI attribution aggregates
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

// PostAnalyticsQueuesObservationsQuery calls the POST /api/v2/analytics/queues/observations/query endpoint.
// Query for queue observations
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

// PostAnalyticsRatelimitsAggregatesQuery calls the POST /api/v2/analytics/ratelimits/aggregates/query endpoint.
// Query for limits rate limit aggregates. Data populated when limits reach 90% of the maximum. Not a source of truth for limits hit but a best effort estimate.
//
// The 'max' property can be used to determine estimated rate limit value hit. See https://developer.genesys.cloud/organization/organization/limits#available-limits for limits that are trackable (Operational Events Enabled).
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

// PostAnalyticsReportingDashboardsUsersBulkRemove calls the POST /api/v2/analytics/reporting/dashboards/users/bulk/remove endpoint.
// Bulk soft delete dashboards owned by other user(s)
func PostAnalyticsReportingDashboardsUsersBulkRemove(
	ctx context.Context,
	c *client.Client,
	body []string,
) error {
	path := "/api/v2/analytics/reporting/dashboards/users/bulk/remove"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostAnalyticsReportingExports calls the POST /api/v2/analytics/reporting/exports endpoint.
// Generate a view export request
//
// This API creates a reporting export but the desired way to export analytics data is to use the analytics query APIs instead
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

// PostAnalyticsReportingSettingsDashboardsBulkRemove calls the POST /api/v2/analytics/reporting/settings/dashboards/bulk/remove endpoint.
// Bulk soft delete dashboard configurations
func PostAnalyticsReportingSettingsDashboardsBulkRemove(
	ctx context.Context,
	c *client.Client,
	body *DashboardConfigurationBulkRequest,
) error {
	path := "/api/v2/analytics/reporting/settings/dashboards/bulk/remove"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostAnalyticsReportingSettingsDashboardsQuery calls the POST /api/v2/analytics/reporting/settings/dashboards/query endpoint.
// Query dashboard configurations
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

// PostAnalyticsResolutionsAggregatesJobs calls the POST /api/v2/analytics/resolutions/aggregates/jobs endpoint.
// Query for resolution aggregates asynchronously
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

// PostAnalyticsResolutionsAggregatesQuery calls the POST /api/v2/analytics/resolutions/aggregates/query endpoint.
// Query for resolution aggregates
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

type PostAnalyticsRoutingActivityQueryOptions struct {
	PageSize   *int
	PageNumber *int
}

// PostAnalyticsRoutingActivityQuery calls the POST /api/v2/analytics/routing/activity/query endpoint.
// Query for user activity observations
func PostAnalyticsRoutingActivityQuery(
	ctx context.Context,
	c *client.Client,
	body *RoutingActivityQuery,
	opts *PostAnalyticsRoutingActivityQueryOptions,
) (*RoutingActivityResponse, error) {
	path := "/api/v2/analytics/routing/activity/query"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *RoutingActivityResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsSummariesAggregatesJobs calls the POST /api/v2/analytics/summaries/aggregates/jobs endpoint.
// Query for summary aggregates asynchronously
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

// PostAnalyticsSummariesAggregatesQuery calls the POST /api/v2/analytics/summaries/aggregates/query endpoint.
// Query for summary aggregates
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

// PostAnalyticsSurveysAggregatesJobs calls the POST /api/v2/analytics/surveys/aggregates/jobs endpoint.
// Query for survey aggregates asynchronously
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

// PostAnalyticsSurveysAggregatesQuery calls the POST /api/v2/analytics/surveys/aggregates/query endpoint.
// Query for survey aggregates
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

// PostAnalyticsTaskmanagementAggregatesJobs calls the POST /api/v2/analytics/taskmanagement/aggregates/jobs endpoint.
// Query for task management aggregates asynchronously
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

// PostAnalyticsTaskmanagementAggregatesQuery calls the POST /api/v2/analytics/taskmanagement/aggregates/query endpoint.
// Query for task management aggregates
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

type PostAnalyticsTaskmanagementMetricsQueryOptions struct {
	After    *string
	PageSize *int
}

// PostAnalyticsTaskmanagementMetricsQuery calls the POST /api/v2/analytics/taskmanagement/metrics/query endpoint.
// Query for task management observations
func PostAnalyticsTaskmanagementMetricsQuery(
	ctx context.Context,
	c *client.Client,
	body *TaskManagementObservationQuery,
	opts *PostAnalyticsTaskmanagementMetricsQueryOptions,
) (*TaskManagementObservationQueryResponse, error) {
	path := "/api/v2/analytics/taskmanagement/metrics/query"

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *TaskManagementObservationQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostAnalyticsTeamsActivityQueryOptions struct {
	PageSize   *int
	PageNumber *int
}

// PostAnalyticsTeamsActivityQuery calls the POST /api/v2/analytics/teams/activity/query endpoint.
// Query for team activity observations
func PostAnalyticsTeamsActivityQuery(
	ctx context.Context,
	c *client.Client,
	body *TeamActivityQuery,
	opts *PostAnalyticsTeamsActivityQueryOptions,
) (*TeamActivityResponse, error) {
	path := "/api/v2/analytics/teams/activity/query"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *TeamActivityResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsTranscriptsAggregatesJobs calls the POST /api/v2/analytics/transcripts/aggregates/jobs endpoint.
// Query for transcript aggregates asynchronously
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

// PostAnalyticsTranscriptsAggregatesQuery calls the POST /api/v2/analytics/transcripts/aggregates/query endpoint.
// Query for transcript aggregates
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

type PostAnalyticsUsersActivityQueryOptions struct {
	PageSize   *int
	PageNumber *int
}

// PostAnalyticsUsersActivityQuery calls the POST /api/v2/analytics/users/activity/query endpoint.
// Query for user activity observations
func PostAnalyticsUsersActivityQuery(
	ctx context.Context,
	c *client.Client,
	body *UserActivityQuery,
	opts *PostAnalyticsUsersActivityQueryOptions,
) (*UserActivityResponse, error) {
	path := "/api/v2/analytics/users/activity/query"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *UserActivityResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAnalyticsUsersAggregatesJobs calls the POST /api/v2/analytics/users/aggregates/jobs endpoint.
// Query for user aggregates asynchronously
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

// PostAnalyticsUsersAggregatesQuery calls the POST /api/v2/analytics/users/aggregates/query endpoint.
// Query for user aggregates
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

// PostAnalyticsUsersDetailsJobs calls the POST /api/v2/analytics/users/details/jobs endpoint.
// Query for user details asynchronously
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

// PostAnalyticsUsersDetailsQuery calls the POST /api/v2/analytics/users/details/query endpoint.
// Query for user details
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

// PostAnalyticsUsersObservationsQuery calls the POST /api/v2/analytics/users/observations/query endpoint.
// Query for user observations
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

// PutAnalyticsDataretentionSettings calls the PUT /api/v2/analytics/dataretention/settings endpoint.
// Update analytics data retention setting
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
