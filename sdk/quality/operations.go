package quality

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteQualityCalibration calls the DELETE /api/v2/quality/calibrations/{calibrationId} endpoint.
// Delete a calibration by id.
func DeleteQualityCalibration(
	ctx context.Context,
	c *client.Client,
	calibrationId string,
	calibratorId string,
) (*Calibration, error) {
	path := "/api/v2/quality/calibrations/{calibrationId}"
	path = strings.ReplaceAll(path, "{"+"calibrationId"+"}", url.PathEscape(fmt.Sprint(calibrationId)))

	query := url.Values{}
	if calibratorId != "" {
		query.Set("calibratorId", calibratorId)
	}
	var out *Calibration
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type DeleteQualityConversationEvaluationOptions struct {
	Expand *string
}

// DeleteQualityConversationEvaluation calls the DELETE /api/v2/quality/conversations/{conversationId}/evaluations/{evaluationId} endpoint.
// Delete an evaluation
func DeleteQualityConversationEvaluation(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	evaluationId string,
	opts *DeleteQualityConversationEvaluationOptions,
) (*EvaluationResponse, error) {
	path := "/api/v2/quality/conversations/{conversationId}/evaluations/{evaluationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"evaluationId"+"}", url.PathEscape(fmt.Sprint(evaluationId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *EvaluationResponse
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteQualityForm calls the DELETE /api/v2/quality/forms/{formId} endpoint.
// Delete an evaluation form.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func DeleteQualityForm(
	ctx context.Context,
	c *client.Client,
	formId string,
) error {
	path := "/api/v2/quality/forms/{formId}"
	path = strings.ReplaceAll(path, "{"+"formId"+"}", url.PathEscape(fmt.Sprint(formId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteQualityFormsEvaluation calls the DELETE /api/v2/quality/forms/evaluations/{formId} endpoint.
// Delete an evaluation form.
func DeleteQualityFormsEvaluation(
	ctx context.Context,
	c *client.Client,
	formId string,
) error {
	path := "/api/v2/quality/forms/evaluations/{formId}"
	path = strings.ReplaceAll(path, "{"+"formId"+"}", url.PathEscape(fmt.Sprint(formId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteQualityFormsSurvey calls the DELETE /api/v2/quality/forms/surveys/{formId} endpoint.
// Delete a survey form.
func DeleteQualityFormsSurvey(
	ctx context.Context,
	c *client.Client,
	formId string,
) error {
	path := "/api/v2/quality/forms/surveys/{formId}"
	path = strings.ReplaceAll(path, "{"+"formId"+"}", url.PathEscape(fmt.Sprint(formId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteQualityProgramAgentscoringrule calls the DELETE /api/v2/quality/programs/{programId}/agentscoringrules/{ruleId} endpoint.
// Delete an Agent Scoring Rule
func DeleteQualityProgramAgentscoringrule(
	ctx context.Context,
	c *client.Client,
	programId string,
	ruleId string,
) error {
	path := "/api/v2/quality/programs/{programId}/agentscoringrules/{ruleId}"
	path = strings.ReplaceAll(path, "{"+"programId"+"}", url.PathEscape(fmt.Sprint(programId)))
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type GetQualityAgentsActivityOptions struct {
	PageSize        *int
	PageNumber      *int
	SortBy          *string
	Expand          []string
	NextPage        *string
	PreviousPage    *string
	StartTime       *string
	EndTime         *string
	AgentUserId     []string
	EvaluatorUserId *string
	Name            *string
	Group           *string
	AgentTeamId     *string
	FormContextId   *string
	UserState       *string
}

// GetQualityAgentsActivity calls the GET /api/v2/quality/agents/activity endpoint.
// Gets a list of Agent Activities
//
// Each item on the list shows one agent's evaluation activity comprised of the number of evaluations and the highest, average, and lowest standard and critical scores, as well as a sub list showing the number and average score of evaluations for each evaluator for that agent.  evaluatorUserId, startTime, and endTime are all filtering criteria. If specified, the only evaluations used to compile the agent activity response will be ones that match the filtering criteria. agentUserId, name, group, and agentTeamId are all agent selection criteria. criteria.  If one or more agent selection criteria are specified, then the returned activity will include users that match the criteria even if those users did not have any agent activity or evaluations that do not match any filtering criteria.  If no agent selection criteria are specified but an evaluatorUserId is, then the returned activity will be only for those agents that had evaluations where the evaluator is the evaluatorUserId.  If no agent selection criteria are specified and no evaluatorUserId is specified, then the returned activity will be for all users
func GetQualityAgentsActivity(
	ctx context.Context,
	c *client.Client,
	opts *GetQualityAgentsActivityOptions,
) (*AgentActivityEntityListing, error) {
	path := "/api/v2/quality/agents/activity"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
		if opts.StartTime != nil {
			query.Set("startTime", *opts.StartTime)
		}
		if opts.EndTime != nil {
			query.Set("endTime", *opts.EndTime)
		}
		for _, v := range opts.AgentUserId {
			if v != "" {
				query.Add("agentUserId", v)
			}
		}
		if opts.EvaluatorUserId != nil {
			query.Set("evaluatorUserId", *opts.EvaluatorUserId)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.Group != nil {
			query.Set("group", *opts.Group)
		}
		if opts.AgentTeamId != nil {
			query.Set("agentTeamId", *opts.AgentTeamId)
		}
		if opts.FormContextId != nil {
			query.Set("formContextId", *opts.FormContextId)
		}
		if opts.UserState != nil {
			query.Set("userState", *opts.UserState)
		}
	}
	var out *AgentActivityEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetQualityCalibrationOptions struct {
	CalibratorId   *string
	ConversationId *string
}

// GetQualityCalibration calls the GET /api/v2/quality/calibrations/{calibrationId} endpoint.
// Get a calibration by id.  Requires either calibrator id or conversation id
func GetQualityCalibration(
	ctx context.Context,
	c *client.Client,
	calibrationId string,
	opts *GetQualityCalibrationOptions,
) (*Calibration, error) {
	path := "/api/v2/quality/calibrations/{calibrationId}"
	path = strings.ReplaceAll(path, "{"+"calibrationId"+"}", url.PathEscape(fmt.Sprint(calibrationId)))

	query := url.Values{}
	if opts != nil {
		if opts.CalibratorId != nil {
			query.Set("calibratorId", *opts.CalibratorId)
		}
		if opts.ConversationId != nil {
			query.Set("conversationId", *opts.ConversationId)
		}
	}
	var out *Calibration
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetQualityCalibrationsOptions struct {
	PageSize       *int
	PageNumber     *int
	SortBy         *string
	Expand         []string
	NextPage       *string
	PreviousPage   *string
	ConversationId *string
	StartTime      *string
	EndTime        *string
}

// GetQualityCalibrations calls the GET /api/v2/quality/calibrations endpoint.
// Get the list of calibrations
//
// NOTE: The count for total and pageCount might not be accurate when querying for a large number of calibrations. nextUri, if present, will indicate that there are more calibrations to fetch.
func GetQualityCalibrations(
	ctx context.Context,
	c *client.Client,
	calibratorId string,
	opts *GetQualityCalibrationsOptions,
) (*CalibrationEntityListing, error) {
	path := "/api/v2/quality/calibrations"

	query := url.Values{}
	if calibratorId != "" {
		query.Set("calibratorId", calibratorId)
	}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
		if opts.ConversationId != nil {
			query.Set("conversationId", *opts.ConversationId)
		}
		if opts.StartTime != nil {
			query.Set("startTime", *opts.StartTime)
		}
		if opts.EndTime != nil {
			query.Set("endTime", *opts.EndTime)
		}
	}
	var out *CalibrationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetQualityConversationEvaluationOptions struct {
	Expand *string
}

// GetQualityConversationEvaluation calls the GET /api/v2/quality/conversations/{conversationId}/evaluations/{evaluationId} endpoint.
// Get an evaluation
func GetQualityConversationEvaluation(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	evaluationId string,
	opts *GetQualityConversationEvaluationOptions,
) (*EvaluationResponse, error) {
	path := "/api/v2/quality/conversations/{conversationId}/evaluations/{evaluationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"evaluationId"+"}", url.PathEscape(fmt.Sprint(evaluationId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *EvaluationResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityConversationSurveys calls the GET /api/v2/quality/conversations/{conversationId}/surveys endpoint.
// Get the surveys for a conversation
func GetQualityConversationSurveys(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) ([]*Survey, error) {
	path := "/api/v2/quality/conversations/{conversationId}/surveys"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out []*Survey
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityConversationsAuditsQueryTransactionId calls the GET /api/v2/quality/conversations/audits/query/{transactionId} endpoint.
// Get status of audit query execution
func GetQualityConversationsAuditsQueryTransactionId(
	ctx context.Context,
	c *client.Client,
	transactionId string,
) (*QualityAuditQueryExecutionStatusResponse, error) {
	path := "/api/v2/quality/conversations/audits/query/{transactionId}"
	path = strings.ReplaceAll(path, "{"+"transactionId"+"}", url.PathEscape(fmt.Sprint(transactionId)))

	query := url.Values{}
	var out *QualityAuditQueryExecutionStatusResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetQualityConversationsAuditsQueryTransactionIdResultsOptions struct {
	Cursor   *string
	PageSize *int
	Expand   []string
}

// GetQualityConversationsAuditsQueryTransactionIdResults calls the GET /api/v2/quality/conversations/audits/query/{transactionId}/results endpoint.
// Get results of audit query
func GetQualityConversationsAuditsQueryTransactionIdResults(
	ctx context.Context,
	c *client.Client,
	transactionId string,
	opts *GetQualityConversationsAuditsQueryTransactionIdResultsOptions,
) (*QualityAuditQueryExecutionResultsResponse, error) {
	path := "/api/v2/quality/conversations/audits/query/{transactionId}/results"
	path = strings.ReplaceAll(path, "{"+"transactionId"+"}", url.PathEscape(fmt.Sprint(transactionId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *QualityAuditQueryExecutionResultsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetQualityEvaluationsQueryOptions struct {
	PageSize                *int
	PageNumber              *int
	Expand                  []string
	PreviousPage            *string
	ConversationId          *string
	AgentUserId             *string
	AgentTeamId             *string
	EvaluatorUserId         *string
	AssigneeUserId          *string
	QueueId                 *string
	StartTime               *string
	EndTime                 *string
	FormContextId           *string
	EvaluationState         []string
	IsReleased              *bool
	AgentHasRead            *bool
	ExpandAnswerTotalScores *bool
	Maximum                 *int
	SortOrder               *string
	IncludeDeletedUsers     *bool
}

// GetQualityEvaluationsQuery calls the GET /api/v2/quality/evaluations/query endpoint.
// Queries Evaluations and returns a paged list
//
// Query params must include one of conversationId, evaluatorUserId, agentUserId or assigneeUserId. When querying by agentUserId (and not conversationId or evaluatorUserId), the results are sorted by release date. Evaluations set to 'Never Release' are omitted in this case. When querying by evaluatorUserId or conversationId (including when combined with agentUserId), the results are sorted by assigned date. NOTE: The count for total and pageCount might not be accurate when querying for a large number of evaluations. nextUri, if present, will indicate that there are more evaluations to fetch. The evaluation entities contained in the response might only contain a subset of all the properties listed below. It is often because a given property's value has not yet been populated or is not applicable in the current state of the evaluation. It might also be because the missing property in the response was not requested by the user.
func GetQualityEvaluationsQuery(
	ctx context.Context,
	c *client.Client,
	opts *GetQualityEvaluationsQueryOptions,
) (*EvaluationEntityListing, error) {
	path := "/api/v2/quality/evaluations/query"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
		if opts.ConversationId != nil {
			query.Set("conversationId", *opts.ConversationId)
		}
		if opts.AgentUserId != nil {
			query.Set("agentUserId", *opts.AgentUserId)
		}
		if opts.AgentTeamId != nil {
			query.Set("agentTeamId", *opts.AgentTeamId)
		}
		if opts.EvaluatorUserId != nil {
			query.Set("evaluatorUserId", *opts.EvaluatorUserId)
		}
		if opts.AssigneeUserId != nil {
			query.Set("assigneeUserId", *opts.AssigneeUserId)
		}
		if opts.QueueId != nil {
			query.Set("queueId", *opts.QueueId)
		}
		if opts.StartTime != nil {
			query.Set("startTime", *opts.StartTime)
		}
		if opts.EndTime != nil {
			query.Set("endTime", *opts.EndTime)
		}
		if opts.FormContextId != nil {
			query.Set("formContextId", *opts.FormContextId)
		}
		for _, v := range opts.EvaluationState {
			if v != "" {
				query.Add("evaluationState", v)
			}
		}
		if opts.IsReleased != nil {
			query.Set("isReleased", fmt.Sprint(*opts.IsReleased))
		}
		if opts.AgentHasRead != nil {
			query.Set("agentHasRead", fmt.Sprint(*opts.AgentHasRead))
		}
		if opts.ExpandAnswerTotalScores != nil {
			query.Set("expandAnswerTotalScores", fmt.Sprint(*opts.ExpandAnswerTotalScores))
		}
		if opts.Maximum != nil {
			query.Set("maximum", fmt.Sprint(*opts.Maximum))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.IncludeDeletedUsers != nil {
			query.Set("includeDeletedUsers", fmt.Sprint(*opts.IncludeDeletedUsers))
		}
	}
	var out *EvaluationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetQualityEvaluatorsActivityOptions struct {
	PageSize     *int
	PageNumber   *int
	SortBy       *string
	Expand       []string
	NextPage     *string
	PreviousPage *string
	StartTime    *string
	EndTime      *string
	Name         *string
	Permission   []string
	Group        *string
	AgentTeamId  *string
}

// GetQualityEvaluatorsActivity calls the GET /api/v2/quality/evaluators/activity endpoint.
// Get an evaluator activity. To ensure optimal performance and prevent timeouts when processing large datasets, startTime and endTime fields are highly recommended for all requests.
func GetQualityEvaluatorsActivity(
	ctx context.Context,
	c *client.Client,
	opts *GetQualityEvaluatorsActivityOptions,
) (*EvaluatorActivityEntityListing, error) {
	path := "/api/v2/quality/evaluators/activity"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
		if opts.StartTime != nil {
			query.Set("startTime", *opts.StartTime)
		}
		if opts.EndTime != nil {
			query.Set("endTime", *opts.EndTime)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.Permission {
			if v != "" {
				query.Add("permission", v)
			}
		}
		if opts.Group != nil {
			query.Set("group", *opts.Group)
		}
		if opts.AgentTeamId != nil {
			query.Set("agentTeamId", *opts.AgentTeamId)
		}
	}
	var out *EvaluatorActivityEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityForm calls the GET /api/v2/quality/forms/{formId} endpoint.
// Get an evaluation form
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetQualityForm(
	ctx context.Context,
	c *client.Client,
	formId string,
) (*EvaluationFormResponse, error) {
	path := "/api/v2/quality/forms/{formId}"
	path = strings.ReplaceAll(path, "{"+"formId"+"}", url.PathEscape(fmt.Sprint(formId)))

	query := url.Values{}
	var out *EvaluationFormResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetQualityFormVersionsOptions struct {
	PageSize   *int
	PageNumber *int
	SortOrder  *string
}

// GetQualityFormVersions calls the GET /api/v2/quality/forms/{formId}/versions endpoint.
// Gets all the revisions for a specific evaluation.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetQualityFormVersions(
	ctx context.Context,
	c *client.Client,
	formId string,
	opts *GetQualityFormVersionsOptions,
) (*EvaluationFormResponseEntityListing, error) {
	path := "/api/v2/quality/forms/{formId}/versions"
	path = strings.ReplaceAll(path, "{"+"formId"+"}", url.PathEscape(fmt.Sprint(formId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *EvaluationFormResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetQualityFormsOptions struct {
	PageSize           *int
	PageNumber         *int
	SortBy             *string
	NextPage           *string
	PreviousPage       *string
	Expand             *string
	Name               *string
	SortOrder          *string
	EvaluationFormType *string
}

// GetQualityForms calls the GET /api/v2/quality/forms endpoint.
// Get the list of evaluation forms. If you set "expand=publishHistory", then you will be able to get published versions for each corresponding evaluation form.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetQualityForms(
	ctx context.Context,
	c *client.Client,
	opts *GetQualityFormsOptions,
) (*EvaluationFormResponseEntityListing, error) {
	path := "/api/v2/quality/forms"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.EvaluationFormType != nil {
			query.Set("evaluationFormType", *opts.EvaluationFormType)
		}
	}
	var out *EvaluationFormResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityFormsEvaluation calls the GET /api/v2/quality/forms/evaluations/{formId} endpoint.
// Get an evaluation form
func GetQualityFormsEvaluation(
	ctx context.Context,
	c *client.Client,
	formId string,
) (*EvaluationFormResponse, error) {
	path := "/api/v2/quality/forms/evaluations/{formId}"
	path = strings.ReplaceAll(path, "{"+"formId"+"}", url.PathEscape(fmt.Sprint(formId)))

	query := url.Values{}
	var out *EvaluationFormResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetQualityFormsEvaluationVersionsOptions struct {
	PageSize   *int
	PageNumber *int
	SortOrder  *string
}

// GetQualityFormsEvaluationVersions calls the GET /api/v2/quality/forms/evaluations/{formId}/versions endpoint.
// Gets all the revisions for a specific evaluation.
func GetQualityFormsEvaluationVersions(
	ctx context.Context,
	c *client.Client,
	formId string,
	opts *GetQualityFormsEvaluationVersionsOptions,
) (*EvaluationFormResponseEntityListing, error) {
	path := "/api/v2/quality/forms/evaluations/{formId}/versions"
	path = strings.ReplaceAll(path, "{"+"formId"+"}", url.PathEscape(fmt.Sprint(formId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *EvaluationFormResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetQualityFormsEvaluationsOptions struct {
	PageSize           *int
	PageNumber         *int
	SortBy             *string
	NextPage           *string
	PreviousPage       *string
	Expand             *string
	Name               *string
	SortOrder          *string
	EvaluationFormType *string
}

// GetQualityFormsEvaluations calls the GET /api/v2/quality/forms/evaluations endpoint.
// Get the list of evaluation forms
//
// By default, "published" field is always returned as false for all evaluation forms. If you set "expand=publishHistory", then you will be able to get published versions for each corresponding evaluation form.
// In addition, "questionGroups", the detailed information about evaluation form, is not returned. We will enhance this field in a future release.
func GetQualityFormsEvaluations(
	ctx context.Context,
	c *client.Client,
	opts *GetQualityFormsEvaluationsOptions,
) (*EvaluationFormResponseEntityListing, error) {
	path := "/api/v2/quality/forms/evaluations"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.EvaluationFormType != nil {
			query.Set("evaluationFormType", *opts.EvaluationFormType)
		}
	}
	var out *EvaluationFormResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetQualityFormsEvaluationsBulkOptions struct {
	IncludeLatestVersionFormName *bool
}

// GetQualityFormsEvaluationsBulk calls the GET /api/v2/quality/forms/evaluations/bulk endpoint.
// Retrieve a list of evaluation forms by their ids
func GetQualityFormsEvaluationsBulk(
	ctx context.Context,
	c *client.Client,
	id []string,
	opts *GetQualityFormsEvaluationsBulkOptions,
) (*EvaluationFormResponseEntityListing, error) {
	path := "/api/v2/quality/forms/evaluations/bulk"

	query := url.Values{}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if opts != nil {
		if opts.IncludeLatestVersionFormName != nil {
			query.Set("includeLatestVersionFormName", fmt.Sprint(*opts.IncludeLatestVersionFormName))
		}
	}
	var out *EvaluationFormResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityFormsEvaluationsBulkContexts calls the GET /api/v2/quality/forms/evaluations/bulk/contexts endpoint.
// Retrieve a list of the latest published evaluation form versions by context ids
func GetQualityFormsEvaluationsBulkContexts(
	ctx context.Context,
	c *client.Client,
	contextId []string,
) ([]*EvaluationFormResponse, error) {
	path := "/api/v2/quality/forms/evaluations/bulk/contexts"

	query := url.Values{}
	for _, v := range contextId {
		if v != "" {
			query.Add("contextId", v)
		}
	}
	var out []*EvaluationFormResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityFormsSurvey calls the GET /api/v2/quality/forms/surveys/{formId} endpoint.
// Get a survey form
func GetQualityFormsSurvey(
	ctx context.Context,
	c *client.Client,
	formId string,
) (*SurveyForm, error) {
	path := "/api/v2/quality/forms/surveys/{formId}"
	path = strings.ReplaceAll(path, "{"+"formId"+"}", url.PathEscape(fmt.Sprint(formId)))

	query := url.Values{}
	var out *SurveyForm
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetQualityFormsSurveyVersionsOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetQualityFormsSurveyVersions calls the GET /api/v2/quality/forms/surveys/{formId}/versions endpoint.
// Gets all the revisions for a specific survey.
func GetQualityFormsSurveyVersions(
	ctx context.Context,
	c *client.Client,
	formId string,
	opts *GetQualityFormsSurveyVersionsOptions,
) (*SurveyFormEntityListing, error) {
	path := "/api/v2/quality/forms/surveys/{formId}/versions"
	path = strings.ReplaceAll(path, "{"+"formId"+"}", url.PathEscape(fmt.Sprint(formId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *SurveyFormEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetQualityFormsSurveysOptions struct {
	PageSize     *int
	PageNumber   *int
	SortBy       *string
	NextPage     *string
	PreviousPage *string
	Expand       *string
	Name         *string
	SortOrder    *string
}

// GetQualityFormsSurveys calls the GET /api/v2/quality/forms/surveys endpoint.
// Get the list of survey forms. If you set "expand=publishHistory", then you will be able to get published versions for each corresponding survey form.
func GetQualityFormsSurveys(
	ctx context.Context,
	c *client.Client,
	opts *GetQualityFormsSurveysOptions,
) (*SurveyFormEntityListing, error) {
	path := "/api/v2/quality/forms/surveys"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *SurveyFormEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityFormsSurveysBulk calls the GET /api/v2/quality/forms/surveys/bulk endpoint.
// Retrieve a list of survey forms by their ids
func GetQualityFormsSurveysBulk(
	ctx context.Context,
	c *client.Client,
	id []string,
) (*SurveyFormEntityListing, error) {
	path := "/api/v2/quality/forms/surveys/bulk"

	query := url.Values{}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	var out *SurveyFormEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetQualityFormsSurveysBulkContextsOptions struct {
	Published *bool
}

// GetQualityFormsSurveysBulkContexts calls the GET /api/v2/quality/forms/surveys/bulk/contexts endpoint.
// Retrieve a list of the latest form versions by context ids
func GetQualityFormsSurveysBulkContexts(
	ctx context.Context,
	c *client.Client,
	contextId []string,
	opts *GetQualityFormsSurveysBulkContextsOptions,
) ([]*SurveyForm, error) {
	path := "/api/v2/quality/forms/surveys/bulk/contexts"

	query := url.Values{}
	for _, v := range contextId {
		if v != "" {
			query.Add("contextId", v)
		}
	}
	if opts != nil {
		if opts.Published != nil {
			query.Set("published", fmt.Sprint(*opts.Published))
		}
	}
	var out []*SurveyForm
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityProgramAgentscoringrule calls the GET /api/v2/quality/programs/{programId}/agentscoringrules/{ruleId} endpoint.
// Get an Agent Scoring Rule
func GetQualityProgramAgentscoringrule(
	ctx context.Context,
	c *client.Client,
	programId string,
	ruleId string,
) (*AgentScoringRule, error) {
	path := "/api/v2/quality/programs/{programId}/agentscoringrules/{ruleId}"
	path = strings.ReplaceAll(path, "{"+"programId"+"}", url.PathEscape(fmt.Sprint(programId)))
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	var out *AgentScoringRule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityProgramAgentscoringrules calls the GET /api/v2/quality/programs/{programId}/agentscoringrules endpoint.
// Get Agent Scoring Rules for a program
func GetQualityProgramAgentscoringrules(
	ctx context.Context,
	c *client.Client,
	programId string,
) (*AgentScoringRuleEntityListing, error) {
	path := "/api/v2/quality/programs/{programId}/agentscoringrules"
	path = strings.ReplaceAll(path, "{"+"programId"+"}", url.PathEscape(fmt.Sprint(programId)))

	query := url.Values{}
	var out *AgentScoringRuleEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityPublishedform calls the GET /api/v2/quality/publishedforms/{formId} endpoint.
// Get the published evaluation forms.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetQualityPublishedform(
	ctx context.Context,
	c *client.Client,
	formId string,
) (*EvaluationFormResponse, error) {
	path := "/api/v2/quality/publishedforms/{formId}"
	path = strings.ReplaceAll(path, "{"+"formId"+"}", url.PathEscape(fmt.Sprint(formId)))

	query := url.Values{}
	var out *EvaluationFormResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetQualityPublishedformsOptions struct {
	PageSize             *int
	PageNumber           *int
	Name                 *string
	OnlyLatestPerContext *bool
	EvaluationFormType   *string
}

// GetQualityPublishedforms calls the GET /api/v2/quality/publishedforms endpoint.
// Get the published evaluation forms.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetQualityPublishedforms(
	ctx context.Context,
	c *client.Client,
	opts *GetQualityPublishedformsOptions,
) (*EvaluationFormResponseEntityListing, error) {
	path := "/api/v2/quality/publishedforms"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.OnlyLatestPerContext != nil {
			query.Set("onlyLatestPerContext", fmt.Sprint(*opts.OnlyLatestPerContext))
		}
		if opts.EvaluationFormType != nil {
			query.Set("evaluationFormType", *opts.EvaluationFormType)
		}
	}
	var out *EvaluationFormResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityPublishedformsEvaluation calls the GET /api/v2/quality/publishedforms/evaluations/{formId} endpoint.
// Get the most recent published version of an evaluation form.
func GetQualityPublishedformsEvaluation(
	ctx context.Context,
	c *client.Client,
	formId string,
) (*EvaluationFormResponse, error) {
	path := "/api/v2/quality/publishedforms/evaluations/{formId}"
	path = strings.ReplaceAll(path, "{"+"formId"+"}", url.PathEscape(fmt.Sprint(formId)))

	query := url.Values{}
	var out *EvaluationFormResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetQualityPublishedformsEvaluationsOptions struct {
	PageSize             *int
	PageNumber           *int
	Name                 *string
	OnlyLatestPerContext *bool
	EvaluationFormType   *string
}

// GetQualityPublishedformsEvaluations calls the GET /api/v2/quality/publishedforms/evaluations endpoint.
// Get the published evaluation forms.
func GetQualityPublishedformsEvaluations(
	ctx context.Context,
	c *client.Client,
	opts *GetQualityPublishedformsEvaluationsOptions,
) (*EvaluationFormResponseEntityListing, error) {
	path := "/api/v2/quality/publishedforms/evaluations"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.OnlyLatestPerContext != nil {
			query.Set("onlyLatestPerContext", fmt.Sprint(*opts.OnlyLatestPerContext))
		}
		if opts.EvaluationFormType != nil {
			query.Set("evaluationFormType", *opts.EvaluationFormType)
		}
	}
	var out *EvaluationFormResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityPublishedformsEvaluationsDivisionview calls the GET /api/v2/quality/publishedforms/evaluations/divisionviews/{evaluationFormId} endpoint.
// Get the most recent published version of an evaluation form across any division.
func GetQualityPublishedformsEvaluationsDivisionview(
	ctx context.Context,
	c *client.Client,
	evaluationFormId string,
) (*EvaluationFormDivisionView, error) {
	path := "/api/v2/quality/publishedforms/evaluations/divisionviews/{evaluationFormId}"
	path = strings.ReplaceAll(path, "{"+"evaluationFormId"+"}", url.PathEscape(fmt.Sprint(evaluationFormId)))

	query := url.Values{}
	var out *EvaluationFormDivisionView
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetQualityPublishedformsEvaluationsDivisionviewsOptions struct {
	PageSize           *int
	PageNumber         *int
	Name               *string
	EvaluationFormType *string
	DivisionId         *string
}

// GetQualityPublishedformsEvaluationsDivisionviews calls the GET /api/v2/quality/publishedforms/evaluations/divisionviews endpoint.
// Get the published evaluation forms across any division.
func GetQualityPublishedformsEvaluationsDivisionviews(
	ctx context.Context,
	c *client.Client,
	id []string,
	opts *GetQualityPublishedformsEvaluationsDivisionviewsOptions,
) (*EvaluationFormDivisionViewListing, error) {
	path := "/api/v2/quality/publishedforms/evaluations/divisionviews"

	query := url.Values{}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.EvaluationFormType != nil {
			query.Set("evaluationFormType", *opts.EvaluationFormType)
		}
		if opts.DivisionId != nil {
			query.Set("divisionId", *opts.DivisionId)
		}
	}
	var out *EvaluationFormDivisionViewListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityPublishedformsSurvey calls the GET /api/v2/quality/publishedforms/surveys/{formId} endpoint.
// Get the most recent published version of a survey form.
func GetQualityPublishedformsSurvey(
	ctx context.Context,
	c *client.Client,
	formId string,
) (*SurveyForm, error) {
	path := "/api/v2/quality/publishedforms/surveys/{formId}"
	path = strings.ReplaceAll(path, "{"+"formId"+"}", url.PathEscape(fmt.Sprint(formId)))

	query := url.Values{}
	var out *SurveyForm
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetQualityPublishedformsSurveysOptions struct {
	PageSize                    *int
	PageNumber                  *int
	Name                        *string
	OnlyLatestEnabledPerContext *bool
}

// GetQualityPublishedformsSurveys calls the GET /api/v2/quality/publishedforms/surveys endpoint.
// Get the published survey forms.
func GetQualityPublishedformsSurveys(
	ctx context.Context,
	c *client.Client,
	opts *GetQualityPublishedformsSurveysOptions,
) (*SurveyFormEntityListing, error) {
	path := "/api/v2/quality/publishedforms/surveys"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.OnlyLatestEnabledPerContext != nil {
			query.Set("onlyLatestEnabledPerContext", fmt.Sprint(*opts.OnlyLatestEnabledPerContext))
		}
	}
	var out *SurveyFormEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityPublishedformsSurveysDivisionview calls the GET /api/v2/quality/publishedforms/surveys/divisionviews/{surveyFormId} endpoint.
// Get the most recent published version of an enabled survey form across any division.
func GetQualityPublishedformsSurveysDivisionview(
	ctx context.Context,
	c *client.Client,
	surveyFormId string,
) (*SurveyFormDivisionView, error) {
	path := "/api/v2/quality/publishedforms/surveys/divisionviews/{surveyFormId}"
	path = strings.ReplaceAll(path, "{"+"surveyFormId"+"}", url.PathEscape(fmt.Sprint(surveyFormId)))

	query := url.Values{}
	var out *SurveyFormDivisionView
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetQualityPublishedformsSurveysDivisionviewsOptions struct {
	PageSize   *int
	PageNumber *int
	Name       *string
	DivisionId *string
}

// GetQualityPublishedformsSurveysDivisionviews calls the GET /api/v2/quality/publishedforms/surveys/divisionviews endpoint.
// Get the published and enabled survey forms across any division.
func GetQualityPublishedformsSurveysDivisionviews(
	ctx context.Context,
	c *client.Client,
	id []string,
	opts *GetQualityPublishedformsSurveysDivisionviewsOptions,
) (*SurveyFormDivisionViewListing, error) {
	path := "/api/v2/quality/publishedforms/surveys/divisionviews"

	query := url.Values{}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.DivisionId != nil {
			query.Set("divisionId", *opts.DivisionId)
		}
	}
	var out *SurveyFormDivisionViewListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualitySurvey calls the GET /api/v2/quality/surveys/{surveyId} endpoint.
// Get a survey for a conversation
func GetQualitySurvey(
	ctx context.Context,
	c *client.Client,
	surveyId string,
) (*Survey, error) {
	path := "/api/v2/quality/surveys/{surveyId}"
	path = strings.ReplaceAll(path, "{"+"surveyId"+"}", url.PathEscape(fmt.Sprint(surveyId)))

	query := url.Values{}
	var out *Survey
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualitySurveysScorable calls the GET /api/v2/quality/surveys/scorable endpoint.
// Get a survey as an end-customer, for the purposes of scoring it.
func GetQualitySurveysScorable(
	ctx context.Context,
	c *client.Client,
	customerSurveyUrl string,
) (*ScorableSurvey, error) {
	path := "/api/v2/quality/surveys/scorable"

	query := url.Values{}
	if customerSurveyUrl != "" {
		query.Set("customerSurveyUrl", customerSurveyUrl)
	}
	var out *ScorableSurvey
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchQualityFormsSurvey calls the PATCH /api/v2/quality/forms/surveys/{formId} endpoint.
// Disable a particular version of a survey form and invalidates any invitations that have already been sent to customers using this version of the form.
func PatchQualityFormsSurvey(
	ctx context.Context,
	c *client.Client,
	formId string,
	body *SurveyForm,
) (*SurveyForm, error) {
	path := "/api/v2/quality/forms/surveys/{formId}"
	path = strings.ReplaceAll(path, "{"+"formId"+"}", url.PathEscape(fmt.Sprint(formId)))

	query := url.Values{}
	var out *SurveyForm
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostQualityCalibrationsOptions struct {
	Expand *string
}

// PostQualityCalibrations calls the POST /api/v2/quality/calibrations endpoint.
// Create a calibration
func PostQualityCalibrations(
	ctx context.Context,
	c *client.Client,
	body *CalibrationCreate,
	opts *PostQualityCalibrationsOptions,
) (*Calibration, error) {
	path := "/api/v2/quality/calibrations"

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *Calibration
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostQualityConversationEvaluationsOptions struct {
	IdempotencyKey *string
	Expand         *string
}

// PostQualityConversationEvaluations calls the POST /api/v2/quality/conversations/{conversationId}/evaluations endpoint.
// Create an evaluation
func PostQualityConversationEvaluations(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *EvaluationCreateBody,
	opts *PostQualityConversationEvaluationsOptions,
) (*Evaluation, error) {
	path := "/api/v2/quality/conversations/{conversationId}/evaluations"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		if opts.IdempotencyKey != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("Idempotency-Key", *opts.IdempotencyKey)
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *Evaluation
	if err := c.DoJSONWithHeaders(ctx, "POST", path, query, headers, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostQualityConversationsAuditsQuery calls the POST /api/v2/quality/conversations/audits/query endpoint.
// Create audit query execution
func PostQualityConversationsAuditsQuery(
	ctx context.Context,
	c *client.Client,
	body *QMAuditQueryRequest,
) (*QualityAuditQueryExecutionStatusResponse, error) {
	path := "/api/v2/quality/conversations/audits/query"

	query := url.Values{}
	var out *QualityAuditQueryExecutionStatusResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostQualityEvaluationsAggregatesQueryMe calls the POST /api/v2/quality/evaluations/aggregates/query/me endpoint.
// Query for evaluation aggregates for the current user
func PostQualityEvaluationsAggregatesQueryMe(
	ctx context.Context,
	c *client.Client,
	body *EvaluationAggregationQueryMe,
) (*EvaluationAggregateQueryResponse, error) {
	path := "/api/v2/quality/evaluations/aggregates/query/me"

	query := url.Values{}
	var out *EvaluationAggregateQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostQualityEvaluationsScoring calls the POST /api/v2/quality/evaluations/scoring endpoint.
// Score evaluation
func PostQualityEvaluationsScoring(
	ctx context.Context,
	c *client.Client,
	body *EvaluationFormAndScoringSet,
) (*EvaluationScoringSet, error) {
	path := "/api/v2/quality/evaluations/scoring"

	query := url.Values{}
	var out *EvaluationScoringSet
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostQualityEvaluationsSearch calls the POST /api/v2/quality/evaluations/search endpoint.
// Search evaluations based along specified criteria
//
// Search Rules:
// 1. Time Range
// - Time Range: Max 3 months (required)
// 2. Question Group Level Query: Use at least one field containing 'questionGroup' in name + exactly one questionGroupId
// 3. Question Level Query: Use at least one field containing 'question' in name + exactly one questionId
// 4. Mixed Queries: questionId alone is sufficient
// 5. Search Logic:
// - Multiple criteria: AND operation
// - Multiple values per criterion: OR operation
// EXAMPLE: (agentId₁ OR agentId₂) AND (evaluatorId₁ OR evaluatorId₂)
// 5. Aggregations:
// - Omit or set pageSize = 0
// - Choose: multiple aggregations OR single aggregation with multiple sub-aggregations
// - To aggregate against question fields, one must query by either a questionId OR a single top level TERM questionId aggregation AND query by a single formID or questionGroupId, or list of questionIds
// - To aggregate against question group fields, one must query either a questionId/questionGroupId OR a single top level TERM questionGroupId aggregation AND query by a single formID or list of questionGroupIds
func PostQualityEvaluationsSearch(
	ctx context.Context,
	c *client.Client,
	body *EvaluationSearchRequestDTO,
) (*EvaluationSearchResponse, error) {
	path := "/api/v2/quality/evaluations/search"

	query := url.Values{}
	var out *EvaluationSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostQualityForms calls the POST /api/v2/quality/forms endpoint.
// Create an evaluation form.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostQualityForms(
	ctx context.Context,
	c *client.Client,
	body *EvaluationForm,
) (*EvaluationFormResponse, error) {
	path := "/api/v2/quality/forms"

	query := url.Values{}
	var out *EvaluationFormResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostQualityFormsEvaluations calls the POST /api/v2/quality/forms/evaluations endpoint.
// Create an evaluation form.
func PostQualityFormsEvaluations(
	ctx context.Context,
	c *client.Client,
	body *EvaluationForm,
) (*EvaluationFormResponse, error) {
	path := "/api/v2/quality/forms/evaluations"

	query := url.Values{}
	var out *EvaluationFormResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostQualityFormsSurveys calls the POST /api/v2/quality/forms/surveys endpoint.
// Create a survey form.
func PostQualityFormsSurveys(
	ctx context.Context,
	c *client.Client,
	body *SurveyForm,
) (*SurveyForm, error) {
	path := "/api/v2/quality/forms/surveys"

	query := url.Values{}
	var out *SurveyForm
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostQualityProgramAgentscoringrules calls the POST /api/v2/quality/programs/{programId}/agentscoringrules endpoint.
// Create an Agent Scoring Rule
//
// Creates a new Agent Scoring Rule for AI-powered automated evaluation of agent interactions. The rule defines how interactions should be selected and evaluated using the specified evaluation form.
func PostQualityProgramAgentscoringrules(
	ctx context.Context,
	c *client.Client,
	programId string,
	body *AgentScoringRule,
) (*AgentScoringRule, error) {
	path := "/api/v2/quality/programs/{programId}/agentscoringrules"
	path = strings.ReplaceAll(path, "{"+"programId"+"}", url.PathEscape(fmt.Sprint(programId)))

	query := url.Values{}
	var out *AgentScoringRule
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostQualityPublishedforms calls the POST /api/v2/quality/publishedforms endpoint.
// Publish an evaluation form.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostQualityPublishedforms(
	ctx context.Context,
	c *client.Client,
	body *PublishForm,
) (*EvaluationFormResponse, error) {
	path := "/api/v2/quality/publishedforms"

	query := url.Values{}
	var out *EvaluationFormResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostQualityPublishedformsEvaluations calls the POST /api/v2/quality/publishedforms/evaluations endpoint.
// Publish an evaluation form.
func PostQualityPublishedformsEvaluations(
	ctx context.Context,
	c *client.Client,
	body *PublishForm,
) (*EvaluationFormResponse, error) {
	path := "/api/v2/quality/publishedforms/evaluations"

	query := url.Values{}
	var out *EvaluationFormResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostQualityPublishedformsSurveys calls the POST /api/v2/quality/publishedforms/surveys endpoint.
// Publish a survey form.
func PostQualityPublishedformsSurveys(
	ctx context.Context,
	c *client.Client,
	body *PublishForm,
) (*SurveyForm, error) {
	path := "/api/v2/quality/publishedforms/surveys"

	query := url.Values{}
	var out *SurveyForm
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostQualitySurveys calls the POST /api/v2/quality/surveys endpoint.
// Create a survey for a conversation
func PostQualitySurveys(
	ctx context.Context,
	c *client.Client,
	body *CreateSurveyRequest,
) (*CreateSurveyResponse, error) {
	path := "/api/v2/quality/surveys"

	query := url.Values{}
	var out *CreateSurveyResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostQualitySurveysScoring calls the POST /api/v2/quality/surveys/scoring endpoint.
// Score survey
func PostQualitySurveysScoring(
	ctx context.Context,
	c *client.Client,
	body *SurveyFormAndScoringSet,
) (*SurveyScoringSet, error) {
	path := "/api/v2/quality/surveys/scoring"

	query := url.Values{}
	var out *SurveyScoringSet
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutQualityCalibration calls the PUT /api/v2/quality/calibrations/{calibrationId} endpoint.
// Update a calibration to the specified calibration via PUT.  Editable fields include: evaluators, expertEvaluator, and scoringIndex
func PutQualityCalibration(
	ctx context.Context,
	c *client.Client,
	calibrationId string,
	body *Calibration,
) (*Calibration, error) {
	path := "/api/v2/quality/calibrations/{calibrationId}"
	path = strings.ReplaceAll(path, "{"+"calibrationId"+"}", url.PathEscape(fmt.Sprint(calibrationId)))

	query := url.Values{}
	var out *Calibration
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PutQualityConversationEvaluationOptions struct {
	Expand *string
}

// PutQualityConversationEvaluation calls the PUT /api/v2/quality/conversations/{conversationId}/evaluations/{evaluationId} endpoint.
// Update an evaluation
//
// The quality:evaluation:edit permission allows modification of most fields, while the quality:evaluation:editScore permission allows an evaluator to change just the question scores, and the quality:evaluation:editAgentSignoff permission allows an agent to change the agent comments and sign off on the evaluation. authorizedActions is not returned for this PUT request, and is only returned for GET requests to this endpoint.
func PutQualityConversationEvaluation(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	evaluationId string,
	body *Evaluation,
	opts *PutQualityConversationEvaluationOptions,
) (*EvaluationResponse, error) {
	path := "/api/v2/quality/conversations/{conversationId}/evaluations/{evaluationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"evaluationId"+"}", url.PathEscape(fmt.Sprint(evaluationId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *EvaluationResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutQualityForm calls the PUT /api/v2/quality/forms/{formId} endpoint.
// Update an evaluation form.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PutQualityForm(
	ctx context.Context,
	c *client.Client,
	formId string,
	body *EvaluationForm,
) (*EvaluationFormResponse, error) {
	path := "/api/v2/quality/forms/{formId}"
	path = strings.ReplaceAll(path, "{"+"formId"+"}", url.PathEscape(fmt.Sprint(formId)))

	query := url.Values{}
	var out *EvaluationFormResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutQualityFormsEvaluation calls the PUT /api/v2/quality/forms/evaluations/{formId} endpoint.
// Update an evaluation form.
func PutQualityFormsEvaluation(
	ctx context.Context,
	c *client.Client,
	formId string,
	body *EvaluationForm,
) (*EvaluationFormResponse, error) {
	path := "/api/v2/quality/forms/evaluations/{formId}"
	path = strings.ReplaceAll(path, "{"+"formId"+"}", url.PathEscape(fmt.Sprint(formId)))

	query := url.Values{}
	var out *EvaluationFormResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutQualityFormsEvaluationAiscoringSettings calls the PUT /api/v2/quality/forms/evaluations/{formId}/aiscoring/settings endpoint.
// Update the AI Scoring settings of an evaluation form.
func PutQualityFormsEvaluationAiscoringSettings(
	ctx context.Context,
	c *client.Client,
	formId string,
	body *AiScoringSettings,
) (*AiScoringSettings, error) {
	path := "/api/v2/quality/forms/evaluations/{formId}/aiscoring/settings"
	path = strings.ReplaceAll(path, "{"+"formId"+"}", url.PathEscape(fmt.Sprint(formId)))

	query := url.Values{}
	var out *AiScoringSettings
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutQualityFormsSurvey calls the PUT /api/v2/quality/forms/surveys/{formId} endpoint.
// Update a survey form.
func PutQualityFormsSurvey(
	ctx context.Context,
	c *client.Client,
	formId string,
	body *SurveyForm,
) (*SurveyForm, error) {
	path := "/api/v2/quality/forms/surveys/{formId}"
	path = strings.ReplaceAll(path, "{"+"formId"+"}", url.PathEscape(fmt.Sprint(formId)))

	query := url.Values{}
	var out *SurveyForm
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutQualityProgramAgentscoringrule calls the PUT /api/v2/quality/programs/{programId}/agentscoringrules/{ruleId} endpoint.
// Update an Agent Scoring Rule
func PutQualityProgramAgentscoringrule(
	ctx context.Context,
	c *client.Client,
	programId string,
	ruleId string,
	body *AgentScoringRule,
) (*AgentScoringRule, error) {
	path := "/api/v2/quality/programs/{programId}/agentscoringrules/{ruleId}"
	path = strings.ReplaceAll(path, "{"+"programId"+"}", url.PathEscape(fmt.Sprint(programId)))
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	var out *AgentScoringRule
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutQualitySurveysScorable calls the PUT /api/v2/quality/surveys/scorable endpoint.
// Update a survey as an end-customer, for the purposes of scoring it.
func PutQualitySurveysScorable(
	ctx context.Context,
	c *client.Client,
	customerSurveyUrl string,
	body *ScorableSurvey,
) (*ScorableSurvey, error) {
	path := "/api/v2/quality/surveys/scorable"

	query := url.Values{}
	if customerSurveyUrl != "" {
		query.Set("customerSurveyUrl", customerSurveyUrl)
	}
	var out *ScorableSurvey
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
