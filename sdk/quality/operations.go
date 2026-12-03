package quality

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteQualityCalibration: Delete a calibration by id.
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

// DeleteQualityConversationEvaluation: Delete an evaluation
func DeleteQualityConversationEvaluation(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	evaluationId string,
	expand string,
) (*EvaluationResponse, error) {
	path := "/api/v2/quality/conversations/{conversationId}/evaluations/{evaluationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"evaluationId"+"}", url.PathEscape(fmt.Sprint(evaluationId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *EvaluationResponse
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteQualityForm: Delete an evaluation form.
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

// DeleteQualityFormsEvaluation: Delete an evaluation form.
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

// DeleteQualityFormsSurvey: Delete a survey form.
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

// DeleteQualityProgramAgentscoringrule: Delete an Agent Scoring Rule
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

// GetQualityAgentsActivity: Gets a list of Agent Activities
func GetQualityAgentsActivity(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	expand []string,
	nextPage string,
	previousPage string,
	startTime string,
	endTime string,
	agentUserId []string,
	evaluatorUserId string,
	name string,
	group string,
	agentTeamId string,
	formContextId string,
	userState string,
) (*AgentActivityEntityListing, error) {
	path := "/api/v2/quality/agents/activity"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	if startTime != "" {
		query.Set("startTime", startTime)
	}
	if endTime != "" {
		query.Set("endTime", endTime)
	}
	for _, v := range agentUserId {
		if v != "" {
			query.Add("agentUserId", v)
		}
	}
	if evaluatorUserId != "" {
		query.Set("evaluatorUserId", evaluatorUserId)
	}
	if name != "" {
		query.Set("name", name)
	}
	if group != "" {
		query.Set("group", group)
	}
	if agentTeamId != "" {
		query.Set("agentTeamId", agentTeamId)
	}
	if formContextId != "" {
		query.Set("formContextId", formContextId)
	}
	if userState != "" {
		query.Set("userState", userState)
	}
	var out *AgentActivityEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityCalibration: Get a calibration by id.  Requires either calibrator id or conversation id
func GetQualityCalibration(
	ctx context.Context,
	c *client.Client,
	calibrationId string,
	calibratorId string,
	conversationId string,
) (*Calibration, error) {
	path := "/api/v2/quality/calibrations/{calibrationId}"
	path = strings.ReplaceAll(path, "{"+"calibrationId"+"}", url.PathEscape(fmt.Sprint(calibrationId)))

	query := url.Values{}
	if calibratorId != "" {
		query.Set("calibratorId", calibratorId)
	}
	if conversationId != "" {
		query.Set("conversationId", conversationId)
	}
	var out *Calibration
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityCalibrations: Get the list of calibrations
func GetQualityCalibrations(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	expand []string,
	nextPage string,
	previousPage string,
	conversationId string,
	startTime string,
	endTime string,
	calibratorId string,
) (*CalibrationEntityListing, error) {
	path := "/api/v2/quality/calibrations"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	if conversationId != "" {
		query.Set("conversationId", conversationId)
	}
	if startTime != "" {
		query.Set("startTime", startTime)
	}
	if endTime != "" {
		query.Set("endTime", endTime)
	}
	if calibratorId != "" {
		query.Set("calibratorId", calibratorId)
	}
	var out *CalibrationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityConversationEvaluation: Get an evaluation
func GetQualityConversationEvaluation(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	evaluationId string,
	expand string,
) (*EvaluationResponse, error) {
	path := "/api/v2/quality/conversations/{conversationId}/evaluations/{evaluationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"evaluationId"+"}", url.PathEscape(fmt.Sprint(evaluationId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *EvaluationResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityConversationSurveys: Get the surveys for a conversation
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

// GetQualityConversationsAuditsQueryTransactionId: Get status of audit query execution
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

// GetQualityConversationsAuditsQueryTransactionIdResults: Get results of audit query
func GetQualityConversationsAuditsQueryTransactionIdResults(
	ctx context.Context,
	c *client.Client,
	transactionId string,
	cursor string,
	pageSize int,
	expand []string,
) (*QualityAuditQueryExecutionResultsResponse, error) {
	path := "/api/v2/quality/conversations/audits/query/{transactionId}/results"
	path = strings.ReplaceAll(path, "{"+"transactionId"+"}", url.PathEscape(fmt.Sprint(transactionId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	query.Set("pageSize", fmt.Sprint(pageSize))
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *QualityAuditQueryExecutionResultsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityEvaluationsQuery: Queries Evaluations and returns a paged list
func GetQualityEvaluationsQuery(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	expand []string,
	previousPage string,
	conversationId string,
	agentUserId string,
	agentTeamId string,
	evaluatorUserId string,
	assigneeUserId string,
	queueId string,
	startTime string,
	endTime string,
	formContextId string,
	evaluationState []string,
	isReleased bool,
	agentHasRead bool,
	expandAnswerTotalScores bool,
	maximum int,
	sortOrder string,
	includeDeletedUsers bool,
) (*EvaluationEntityListing, error) {
	path := "/api/v2/quality/evaluations/query"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	if conversationId != "" {
		query.Set("conversationId", conversationId)
	}
	if agentUserId != "" {
		query.Set("agentUserId", agentUserId)
	}
	if agentTeamId != "" {
		query.Set("agentTeamId", agentTeamId)
	}
	if evaluatorUserId != "" {
		query.Set("evaluatorUserId", evaluatorUserId)
	}
	if assigneeUserId != "" {
		query.Set("assigneeUserId", assigneeUserId)
	}
	if queueId != "" {
		query.Set("queueId", queueId)
	}
	if startTime != "" {
		query.Set("startTime", startTime)
	}
	if endTime != "" {
		query.Set("endTime", endTime)
	}
	if formContextId != "" {
		query.Set("formContextId", formContextId)
	}
	for _, v := range evaluationState {
		if v != "" {
			query.Add("evaluationState", v)
		}
	}
	query.Set("isReleased", fmt.Sprint(isReleased))
	query.Set("agentHasRead", fmt.Sprint(agentHasRead))
	query.Set("expandAnswerTotalScores", fmt.Sprint(expandAnswerTotalScores))
	query.Set("maximum", fmt.Sprint(maximum))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	query.Set("includeDeletedUsers", fmt.Sprint(includeDeletedUsers))
	var out *EvaluationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityEvaluatorsActivity: Get an evaluator activity. To ensure optimal performance and prevent timeouts when processing large datasets, startTime and endTime fields are highly recommended for all requests.
func GetQualityEvaluatorsActivity(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	expand []string,
	nextPage string,
	previousPage string,
	startTime string,
	endTime string,
	name string,
	permission []string,
	group string,
	agentTeamId string,
) (*EvaluatorActivityEntityListing, error) {
	path := "/api/v2/quality/evaluators/activity"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	if startTime != "" {
		query.Set("startTime", startTime)
	}
	if endTime != "" {
		query.Set("endTime", endTime)
	}
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range permission {
		if v != "" {
			query.Add("permission", v)
		}
	}
	if group != "" {
		query.Set("group", group)
	}
	if agentTeamId != "" {
		query.Set("agentTeamId", agentTeamId)
	}
	var out *EvaluatorActivityEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityForm: Get an evaluation form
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

// GetQualityFormVersions: Gets all the revisions for a specific evaluation.
func GetQualityFormVersions(
	ctx context.Context,
	c *client.Client,
	formId string,
	pageSize int,
	pageNumber int,
	sortOrder string,
) (*EvaluationFormResponseEntityListing, error) {
	path := "/api/v2/quality/forms/{formId}/versions"
	path = strings.ReplaceAll(path, "{"+"formId"+"}", url.PathEscape(fmt.Sprint(formId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *EvaluationFormResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityForms: Get the list of evaluation forms. If you set "expand=publishHistory", then you will be able to get published versions for each corresponding evaluation form.
func GetQualityForms(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	nextPage string,
	previousPage string,
	expand string,
	name string,
	sortOrder string,
) (*EvaluationFormResponseEntityListing, error) {
	path := "/api/v2/quality/forms"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	if expand != "" {
		query.Set("expand", expand)
	}
	if name != "" {
		query.Set("name", name)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *EvaluationFormResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityFormsEvaluation: Get an evaluation form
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

// GetQualityFormsEvaluationVersions: Gets all the revisions for a specific evaluation.
func GetQualityFormsEvaluationVersions(
	ctx context.Context,
	c *client.Client,
	formId string,
	pageSize int,
	pageNumber int,
	sortOrder string,
) (*EvaluationFormResponseEntityListing, error) {
	path := "/api/v2/quality/forms/evaluations/{formId}/versions"
	path = strings.ReplaceAll(path, "{"+"formId"+"}", url.PathEscape(fmt.Sprint(formId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *EvaluationFormResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityFormsEvaluations: Get the list of evaluation forms
func GetQualityFormsEvaluations(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	nextPage string,
	previousPage string,
	expand string,
	name string,
	sortOrder string,
) (*EvaluationFormResponseEntityListing, error) {
	path := "/api/v2/quality/forms/evaluations"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	if expand != "" {
		query.Set("expand", expand)
	}
	if name != "" {
		query.Set("name", name)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *EvaluationFormResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityFormsEvaluationsBulk: Retrieve a list of evaluation forms by their ids
func GetQualityFormsEvaluationsBulk(
	ctx context.Context,
	c *client.Client,
	id []string,
	includeLatestVersionFormName bool,
) (*EvaluationFormResponseEntityListing, error) {
	path := "/api/v2/quality/forms/evaluations/bulk"

	query := url.Values{}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	query.Set("includeLatestVersionFormName", fmt.Sprint(includeLatestVersionFormName))
	var out *EvaluationFormResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityFormsEvaluationsBulkContexts: Retrieve a list of the latest published evaluation form versions by context ids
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

// GetQualityFormsSurvey: Get a survey form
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

// GetQualityFormsSurveyVersions: Gets all the revisions for a specific survey.
func GetQualityFormsSurveyVersions(
	ctx context.Context,
	c *client.Client,
	formId string,
	pageSize int,
	pageNumber int,
) (*SurveyFormEntityListing, error) {
	path := "/api/v2/quality/forms/surveys/{formId}/versions"
	path = strings.ReplaceAll(path, "{"+"formId"+"}", url.PathEscape(fmt.Sprint(formId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *SurveyFormEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityFormsSurveys: Get the list of survey forms. If you set "expand=publishHistory", then you will be able to get published versions for each corresponding survey form.
func GetQualityFormsSurveys(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	nextPage string,
	previousPage string,
	expand string,
	name string,
	sortOrder string,
) (*SurveyFormEntityListing, error) {
	path := "/api/v2/quality/forms/surveys"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	if expand != "" {
		query.Set("expand", expand)
	}
	if name != "" {
		query.Set("name", name)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *SurveyFormEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityFormsSurveysBulk: Retrieve a list of survey forms by their ids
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

// GetQualityFormsSurveysBulkContexts: Retrieve a list of the latest form versions by context ids
func GetQualityFormsSurveysBulkContexts(
	ctx context.Context,
	c *client.Client,
	contextId []string,
	published bool,
) ([]*SurveyForm, error) {
	path := "/api/v2/quality/forms/surveys/bulk/contexts"

	query := url.Values{}
	for _, v := range contextId {
		if v != "" {
			query.Add("contextId", v)
		}
	}
	query.Set("published", fmt.Sprint(published))
	var out []*SurveyForm
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityProgramAgentscoringrule: Get an Agent Scoring Rule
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

// GetQualityProgramAgentscoringrules: Get Agent Scoring Rules for a program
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

// GetQualityPublishedform: Get the published evaluation forms.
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

// GetQualityPublishedforms: Get the published evaluation forms.
func GetQualityPublishedforms(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	name string,
	onlyLatestPerContext bool,
) (*EvaluationFormResponseEntityListing, error) {
	path := "/api/v2/quality/publishedforms"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if name != "" {
		query.Set("name", name)
	}
	query.Set("onlyLatestPerContext", fmt.Sprint(onlyLatestPerContext))
	var out *EvaluationFormResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityPublishedformsEvaluation: Get the most recent published version of an evaluation form.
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

// GetQualityPublishedformsEvaluations: Get the published evaluation forms.
func GetQualityPublishedformsEvaluations(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	name string,
	onlyLatestPerContext bool,
) (*EvaluationFormResponseEntityListing, error) {
	path := "/api/v2/quality/publishedforms/evaluations"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if name != "" {
		query.Set("name", name)
	}
	query.Set("onlyLatestPerContext", fmt.Sprint(onlyLatestPerContext))
	var out *EvaluationFormResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityPublishedformsEvaluationsDivisionview: Get the most recent published version of an evaluation form across any division.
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

// GetQualityPublishedformsEvaluationsDivisionviews: Get the published evaluation forms across any division.
func GetQualityPublishedformsEvaluationsDivisionviews(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	name string,
	divisionId string,
	id []string,
) (*EvaluationFormDivisionViewListing, error) {
	path := "/api/v2/quality/publishedforms/evaluations/divisionviews"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if name != "" {
		query.Set("name", name)
	}
	if divisionId != "" {
		query.Set("divisionId", divisionId)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	var out *EvaluationFormDivisionViewListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityPublishedformsSurvey: Get the most recent published version of a survey form.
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

// GetQualityPublishedformsSurveys: Get the published survey forms.
func GetQualityPublishedformsSurveys(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	name string,
	onlyLatestEnabledPerContext bool,
) (*SurveyFormEntityListing, error) {
	path := "/api/v2/quality/publishedforms/surveys"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if name != "" {
		query.Set("name", name)
	}
	query.Set("onlyLatestEnabledPerContext", fmt.Sprint(onlyLatestEnabledPerContext))
	var out *SurveyFormEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualityPublishedformsSurveysDivisionview: Get the most recent published version of an enabled survey form across any division.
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

// GetQualityPublishedformsSurveysDivisionviews: Get the published and enabled survey forms across any division.
func GetQualityPublishedformsSurveysDivisionviews(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	name string,
	divisionId string,
	id []string,
) (*SurveyFormDivisionViewListing, error) {
	path := "/api/v2/quality/publishedforms/surveys/divisionviews"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if name != "" {
		query.Set("name", name)
	}
	if divisionId != "" {
		query.Set("divisionId", divisionId)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	var out *SurveyFormDivisionViewListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetQualitySurvey: Get a survey for a conversation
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

// GetQualitySurveysScorable: Get a survey as an end-customer, for the purposes of scoring it.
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

// PatchQualityFormsSurvey: Disable a particular version of a survey form and invalidates any invitations that have already been sent to customers using this version of the form.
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

// PostQualityCalibrations: Create a calibration
func PostQualityCalibrations(
	ctx context.Context,
	c *client.Client,
	expand string,
	body *CalibrationCreate,
) (*Calibration, error) {
	path := "/api/v2/quality/calibrations"

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *Calibration
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostQualityConversationEvaluations: Create an evaluation
func PostQualityConversationEvaluations(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	expand string,
	body *EvaluationCreateBody,
) (*Evaluation, error) {
	path := "/api/v2/quality/conversations/{conversationId}/evaluations"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *Evaluation
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostQualityConversationsAuditsQuery: Create audit query execution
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

// PostQualityEvaluationsAggregatesQueryMe: Query for evaluation aggregates for the current user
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

// PostQualityEvaluationsScoring: Score evaluation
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

// PostQualityEvaluationsSearch: Search evaluations based along specified criteria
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

// PostQualityForms: Create an evaluation form.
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

// PostQualityFormsEvaluations: Create an evaluation form.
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

// PostQualityFormsSurveys: Create a survey form.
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

// PostQualityProgramAgentscoringrules: Create an Agent Scoring Rule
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

// PostQualityPublishedforms: Publish an evaluation form.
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

// PostQualityPublishedformsEvaluations: Publish an evaluation form.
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

// PostQualityPublishedformsSurveys: Publish a survey form.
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

// PostQualitySurveys: Create a survey for a conversation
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

// PostQualitySurveysScoring: Score survey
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

// PutQualityCalibration: Update a calibration to the specified calibration via PUT.  Editable fields include: evaluators, expertEvaluator, and scoringIndex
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

// PutQualityConversationEvaluation: Update an evaluation
func PutQualityConversationEvaluation(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	evaluationId string,
	expand string,
	body *Evaluation,
) (*EvaluationResponse, error) {
	path := "/api/v2/quality/conversations/{conversationId}/evaluations/{evaluationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"evaluationId"+"}", url.PathEscape(fmt.Sprint(evaluationId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *EvaluationResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutQualityForm: Update an evaluation form.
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

// PutQualityFormsEvaluation: Update an evaluation form.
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

// PutQualityFormsEvaluationAiscoringSettings: Update the AI Scoring settings of an evaluation form.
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

// PutQualityFormsSurvey: Update a survey form.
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

// PutQualityProgramAgentscoringrule: Update an Agent Scoring Rule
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

// PutQualitySurveysScorable: Update a survey as an end-customer, for the purposes of scoring it.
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
