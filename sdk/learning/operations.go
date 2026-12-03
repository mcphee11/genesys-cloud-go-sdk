package learning

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteLearningAssignment: Delete a learning assignment
func DeleteLearningAssignment(
	ctx context.Context,
	c *client.Client,
	assignmentId string,
) error {
	path := "/api/v2/learning/assignments/{assignmentId}"
	path = strings.ReplaceAll(path, "{"+"assignmentId"+"}", url.PathEscape(fmt.Sprint(assignmentId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteLearningModule: Delete a learning module
func DeleteLearningModule(
	ctx context.Context,
	c *client.Client,
	moduleId string,
) error {
	path := "/api/v2/learning/modules/{moduleId}"
	path = strings.ReplaceAll(path, "{"+"moduleId"+"}", url.PathEscape(fmt.Sprint(moduleId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetLearningAssignment: Get Learning Assignment
func GetLearningAssignment(
	ctx context.Context,
	c *client.Client,
	assignmentId string,
	expand []string,
) (*LearningAssignment, error) {
	path := "/api/v2/learning/assignments/{assignmentId}"
	path = strings.ReplaceAll(path, "{"+"assignmentId"+"}", url.PathEscape(fmt.Sprint(assignmentId)))

	query := url.Values{}
	query.Set("expand", fmt.Sprint(expand))
	var out *LearningAssignment
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLearningAssignmentStep: Get Learning Assignment Step
func GetLearningAssignmentStep(
	ctx context.Context,
	c *client.Client,
	assignmentId string,
	stepId string,
	shareableContentObjectId string,
	defaultShareableContentObject string,
	expand []string,
) (*LearningAssignmentStep, error) {
	path := "/api/v2/learning/assignments/{assignmentId}/steps/{stepId}"
	path = strings.ReplaceAll(path, "{"+"assignmentId"+"}", url.PathEscape(fmt.Sprint(assignmentId)))
	path = strings.ReplaceAll(path, "{"+"stepId"+"}", url.PathEscape(fmt.Sprint(stepId)))

	query := url.Values{}
	query.Set("shareableContentObjectId", fmt.Sprint(shareableContentObjectId))
	query.Set("defaultShareableContentObject", fmt.Sprint(defaultShareableContentObject))
	query.Set("expand", fmt.Sprint(expand))
	var out *LearningAssignmentStep
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLearningAssignments: List of Learning module Assignments
func GetLearningAssignments(
	ctx context.Context,
	c *client.Client,
	moduleId string,
	interval string,
	completionInterval string,
	overdue string,
	pageSize int,
	pageNumber int,
	pass string,
	minPercentageScore float32,
	maxPercentageScore float32,
	sortOrder string,
	sortBy string,
	userId []string,
	types []string,
	states []string,
	expand []string,
) (*LearningAssignmentsDomainEntity, error) {
	path := "/api/v2/learning/assignments"

	query := url.Values{}
	query.Set("moduleId", fmt.Sprint(moduleId))
	query.Set("interval", fmt.Sprint(interval))
	query.Set("completionInterval", fmt.Sprint(completionInterval))
	query.Set("overdue", fmt.Sprint(overdue))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pass", fmt.Sprint(pass))
	query.Set("minPercentageScore", fmt.Sprint(minPercentageScore))
	query.Set("maxPercentageScore", fmt.Sprint(maxPercentageScore))
	query.Set("sortOrder", fmt.Sprint(sortOrder))
	query.Set("sortBy", fmt.Sprint(sortBy))
	query.Set("userId", fmt.Sprint(userId))
	query.Set("types", fmt.Sprint(types))
	query.Set("states", fmt.Sprint(states))
	query.Set("expand", fmt.Sprint(expand))
	var out *LearningAssignmentsDomainEntity
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLearningAssignmentsMe: List of Learning Assignments assigned to current user
func GetLearningAssignmentsMe(
	ctx context.Context,
	c *client.Client,
	moduleId string,
	interval string,
	completionInterval string,
	overdue string,
	pageSize int,
	pageNumber int,
	pass string,
	minPercentageScore float32,
	maxPercentageScore float32,
	sortOrder string,
	sortBy string,
	types []string,
	states []string,
	expand []string,
) (*LearningAssignmentsDomainEntity, error) {
	path := "/api/v2/learning/assignments/me"

	query := url.Values{}
	query.Set("moduleId", fmt.Sprint(moduleId))
	query.Set("interval", fmt.Sprint(interval))
	query.Set("completionInterval", fmt.Sprint(completionInterval))
	query.Set("overdue", fmt.Sprint(overdue))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pass", fmt.Sprint(pass))
	query.Set("minPercentageScore", fmt.Sprint(minPercentageScore))
	query.Set("maxPercentageScore", fmt.Sprint(maxPercentageScore))
	query.Set("sortOrder", fmt.Sprint(sortOrder))
	query.Set("sortBy", fmt.Sprint(sortBy))
	query.Set("types", fmt.Sprint(types))
	query.Set("states", fmt.Sprint(states))
	query.Set("expand", fmt.Sprint(expand))
	var out *LearningAssignmentsDomainEntity
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLearningModule: Get a learning module
func GetLearningModule(
	ctx context.Context,
	c *client.Client,
	moduleId string,
	expand []string,
) (*LearningModule, error) {
	path := "/api/v2/learning/modules/{moduleId}"
	path = strings.ReplaceAll(path, "{"+"moduleId"+"}", url.PathEscape(fmt.Sprint(moduleId)))

	query := url.Values{}
	query.Set("expand", fmt.Sprint(expand))
	var out *LearningModule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLearningModuleJob: Get a specific Learning Module job status
func GetLearningModuleJob(
	ctx context.Context,
	c *client.Client,
	moduleId string,
	jobId string,
) (*LearningModuleJobResponse, error) {
	path := "/api/v2/learning/modules/{moduleId}/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"moduleId"+"}", url.PathEscape(fmt.Sprint(moduleId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *LearningModuleJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLearningModulePreview: Get a learning module preview
func GetLearningModulePreview(
	ctx context.Context,
	c *client.Client,
	moduleId string,
) (*LearningModulePreviewGetResponse, error) {
	path := "/api/v2/learning/modules/{moduleId}/preview"
	path = strings.ReplaceAll(path, "{"+"moduleId"+"}", url.PathEscape(fmt.Sprint(moduleId)))

	query := url.Values{}
	var out *LearningModulePreviewGetResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLearningModuleRule: Get a learning module rule
func GetLearningModuleRule(
	ctx context.Context,
	c *client.Client,
	moduleId string,
) (*LearningModuleRule, error) {
	path := "/api/v2/learning/modules/{moduleId}/rule"
	path = strings.ReplaceAll(path, "{"+"moduleId"+"}", url.PathEscape(fmt.Sprint(moduleId)))

	query := url.Values{}
	var out *LearningModuleRule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLearningModuleVersion: Get specific version of a published module
func GetLearningModuleVersion(
	ctx context.Context,
	c *client.Client,
	moduleId string,
	versionId string,
	expand []string,
) (*LearningModule, error) {
	path := "/api/v2/learning/modules/{moduleId}/versions/{versionId}"
	path = strings.ReplaceAll(path, "{"+"moduleId"+"}", url.PathEscape(fmt.Sprint(moduleId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	query.Set("expand", fmt.Sprint(expand))
	var out *LearningModule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLearningModules: Get all learning modules of an organization
func GetLearningModules(
	ctx context.Context,
	c *client.Client,
	types []string,
	pageSize int,
	pageNumber int,
	sortOrder string,
	sortBy string,
	searchTerm string,
	expand []string,
	statuses []string,
	externalIds []string,
) (*LearningModuleList, error) {
	path := "/api/v2/learning/modules"

	query := url.Values{}
	query.Set("types", fmt.Sprint(types))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("sortOrder", fmt.Sprint(sortOrder))
	query.Set("sortBy", fmt.Sprint(sortBy))
	query.Set("searchTerm", fmt.Sprint(searchTerm))
	query.Set("expand", fmt.Sprint(expand))
	query.Set("statuses", fmt.Sprint(statuses))
	query.Set("externalIds", fmt.Sprint(externalIds))
	var out *LearningModuleList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLearningModulesAssignments: Get all learning modules of an organization including assignments for a specific user
func GetLearningModulesAssignments(
	ctx context.Context,
	c *client.Client,
	userIds []string,
	pageSize int,
	pageNumber int,
	searchTerm string,
	overdue string,
	assignmentStates []string,
	expand []string,
) (*AssignedLearningModuleDomainEntityListing, error) {
	path := "/api/v2/learning/modules/assignments"

	query := url.Values{}
	query.Set("userIds", fmt.Sprint(userIds))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("searchTerm", fmt.Sprint(searchTerm))
	query.Set("overdue", fmt.Sprint(overdue))
	query.Set("assignmentStates", fmt.Sprint(assignmentStates))
	query.Set("expand", fmt.Sprint(expand))
	var out *AssignedLearningModuleDomainEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLearningModulesCoverartCoverArtId: Get a specific Learning Module cover art using ID
func GetLearningModulesCoverartCoverArtId(
	ctx context.Context,
	c *client.Client,
	coverArtId string,
) (*LearningModuleCoverArtResponse, error) {
	path := "/api/v2/learning/modules/coverart/{coverArtId}"
	path = strings.ReplaceAll(path, "{"+"coverArtId"+"}", url.PathEscape(fmt.Sprint(coverArtId)))

	query := url.Values{}
	var out *LearningModuleCoverArtResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLearningScheduleslotsJob: Retrieve the status of the job for the slots where a learning activity can be scheduled.
func GetLearningScheduleslotsJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*LearningScheduleSlotsJobResponse, error) {
	path := "/api/v2/learning/scheduleslots/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *LearningScheduleSlotsJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLearningScormScormId: Get Learning SCORM Result
func GetLearningScormScormId(
	ctx context.Context,
	c *client.Client,
	scormId string,
) (*LearningScormResponse, error) {
	path := "/api/v2/learning/scorm/{scormId}"
	path = strings.ReplaceAll(path, "{"+"scormId"+"}", url.PathEscape(fmt.Sprint(scormId)))

	query := url.Values{}
	var out *LearningScormResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchLearningAssignment: Update Learning Assignment
func PatchLearningAssignment(
	ctx context.Context,
	c *client.Client,
	assignmentId string,
	body *LearningAssignmentUpdate,
) (*LearningAssignment, error) {
	path := "/api/v2/learning/assignments/{assignmentId}"
	path = strings.ReplaceAll(path, "{"+"assignmentId"+"}", url.PathEscape(fmt.Sprint(assignmentId)))

	query := url.Values{}
	var out *LearningAssignment
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchLearningAssignmentReschedule: Reschedule Learning Assignment
func PatchLearningAssignmentReschedule(
	ctx context.Context,
	c *client.Client,
	assignmentId string,
	body *LearningAssignmentReschedule,
) (*LearningAssignment, error) {
	path := "/api/v2/learning/assignments/{assignmentId}/reschedule"
	path = strings.ReplaceAll(path, "{"+"assignmentId"+"}", url.PathEscape(fmt.Sprint(assignmentId)))

	query := url.Values{}
	var out *LearningAssignment
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchLearningAssignmentStep: Update Learning Assignment Step
func PatchLearningAssignmentStep(
	ctx context.Context,
	c *client.Client,
	assignmentId string,
	stepId string,
	body *LearningAssignmentStep,
) (*LearningAssignmentStep, error) {
	path := "/api/v2/learning/assignments/{assignmentId}/steps/{stepId}"
	path = strings.ReplaceAll(path, "{"+"assignmentId"+"}", url.PathEscape(fmt.Sprint(assignmentId)))
	path = strings.ReplaceAll(path, "{"+"stepId"+"}", url.PathEscape(fmt.Sprint(stepId)))

	query := url.Values{}
	var out *LearningAssignmentStep
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchLearningModuleUserAssignments: Update an external assignment for a specific user
func PatchLearningModuleUserAssignments(
	ctx context.Context,
	c *client.Client,
	moduleId string,
	userId string,
	body *LearningAssignmentExternalUpdate,
) (*LearningAssignment, error) {
	path := "/api/v2/learning/modules/{moduleId}/users/{userId}/assignments"
	path = strings.ReplaceAll(path, "{"+"moduleId"+"}", url.PathEscape(fmt.Sprint(moduleId)))
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *LearningAssignment
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLearningAssessmentsScoring: Score learning assessment for preview
func PostLearningAssessmentsScoring(
	ctx context.Context,
	c *client.Client,
	body *LearningAssessmentScoringRequest,
) (*AssessmentScoringSet, error) {
	path := "/api/v2/learning/assessments/scoring"

	query := url.Values{}
	var out *AssessmentScoringSet
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLearningAssignmentReassign: Reassign Learning Assignment
func PostLearningAssignmentReassign(
	ctx context.Context,
	c *client.Client,
	assignmentId string,
) (*LearningAssignment, error) {
	path := "/api/v2/learning/assignments/{assignmentId}/reassign"
	path = strings.ReplaceAll(path, "{"+"assignmentId"+"}", url.PathEscape(fmt.Sprint(assignmentId)))

	query := url.Values{}
	var out *LearningAssignment
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLearningAssignmentReset: Reset Learning Assignment
func PostLearningAssignmentReset(
	ctx context.Context,
	c *client.Client,
	assignmentId string,
) (*LearningAssignment, error) {
	path := "/api/v2/learning/assignments/{assignmentId}/reset"
	path = strings.ReplaceAll(path, "{"+"assignmentId"+"}", url.PathEscape(fmt.Sprint(assignmentId)))

	query := url.Values{}
	var out *LearningAssignment
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLearningAssignments: Create Learning Assignment
func PostLearningAssignments(
	ctx context.Context,
	c *client.Client,
	body *LearningAssignmentCreate,
) (*LearningAssignment, error) {
	path := "/api/v2/learning/assignments"

	query := url.Values{}
	var out *LearningAssignment
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLearningAssignmentsAggregatesQuery: Retrieve aggregated assignment data
func PostLearningAssignmentsAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *LearningAssignmentAggregateParam,
) (*LearningAssignmentAggregateResponse, error) {
	path := "/api/v2/learning/assignments/aggregates/query"

	query := url.Values{}
	var out *LearningAssignmentAggregateResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLearningAssignmentsBulkadd: Add multiple learning assignments
func PostLearningAssignmentsBulkadd(
	ctx context.Context,
	c *client.Client,
	body []*LearningAssignmentItem,
) (*LearningAssignmentBulkAddResponse, error) {
	path := "/api/v2/learning/assignments/bulkadd"

	query := url.Values{}
	var out *LearningAssignmentBulkAddResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLearningAssignmentsBulkremove: Remove multiple Learning Assignments
func PostLearningAssignmentsBulkremove(
	ctx context.Context,
	c *client.Client,
	body []string,
) (*LearningAssignmentBulkRemoveResponse, error) {
	path := "/api/v2/learning/assignments/bulkremove"

	query := url.Values{}
	var out *LearningAssignmentBulkRemoveResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLearningModuleJobs: Starts a specified operation on learning module
func PostLearningModuleJobs(
	ctx context.Context,
	c *client.Client,
	moduleId string,
	body *LearningModuleJobRequest,
) error {
	path := "/api/v2/learning/modules/{moduleId}/jobs"
	path = strings.ReplaceAll(path, "{"+"moduleId"+"}", url.PathEscape(fmt.Sprint(moduleId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostLearningModulePublish: Publish a Learning module
func PostLearningModulePublish(
	ctx context.Context,
	c *client.Client,
	moduleId string,
	body *LearningModulePublishRequest,
) (*LearningModulePublishResponse, error) {
	path := "/api/v2/learning/modules/{moduleId}/publish"
	path = strings.ReplaceAll(path, "{"+"moduleId"+"}", url.PathEscape(fmt.Sprint(moduleId)))

	query := url.Values{}
	var out *LearningModulePublishResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLearningModules: Create a new learning module
func PostLearningModules(
	ctx context.Context,
	c *client.Client,
	body *LearningModuleRequest,
) (*LearningModule, error) {
	path := "/api/v2/learning/modules"

	query := url.Values{}
	var out *LearningModule
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLearningRulesQuery: Get users for learning module rule
func PostLearningRulesQuery(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	body *LearningAssignmentUserQuery,
) (*LearningAssignmentUserListing, error) {
	path := "/api/v2/learning/rules/query"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *LearningAssignmentUserListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLearningScheduleslotsJobs: Start job to retrieve slots where a learning activity can be scheduled.
func PostLearningScheduleslotsJobs(
	ctx context.Context,
	c *client.Client,
	body *LearningScheduleSlotsJobRequest,
) error {
	path := "/api/v2/learning/scheduleslots/jobs"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostLearningScheduleslotsQuery: Get list of possible slots where a learning activity can be scheduled.
func PostLearningScheduleslotsQuery(
	ctx context.Context,
	c *client.Client,
	body *LearningScheduleSlotsQueryRequest,
) (*LearningScheduleSlotsQueryResponse, error) {
	path := "/api/v2/learning/scheduleslots/query"

	query := url.Values{}
	var out *LearningScheduleSlotsQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLearningScorm: Create a SCORM package upload request
func PostLearningScorm(
	ctx context.Context,
	c *client.Client,
	body *LearningScormUploadRequest,
) error {
	path := "/api/v2/learning/scorm"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PutLearningModule: Update a learning module
func PutLearningModule(
	ctx context.Context,
	c *client.Client,
	moduleId string,
	body *LearningModuleRequest,
) (*LearningModule, error) {
	path := "/api/v2/learning/modules/{moduleId}"
	path = strings.ReplaceAll(path, "{"+"moduleId"+"}", url.PathEscape(fmt.Sprint(moduleId)))

	query := url.Values{}
	var out *LearningModule
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutLearningModulePreview: Update a learning module preview
func PutLearningModulePreview(
	ctx context.Context,
	c *client.Client,
	moduleId string,
	body *LearningModulePreviewUpdateRequest,
) (*LearningModulePreviewUpdateResponse, error) {
	path := "/api/v2/learning/modules/{moduleId}/preview"
	path = strings.ReplaceAll(path, "{"+"moduleId"+"}", url.PathEscape(fmt.Sprint(moduleId)))

	query := url.Values{}
	var out *LearningModulePreviewUpdateResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutLearningModuleRule: Update a learning module rule
func PutLearningModuleRule(
	ctx context.Context,
	c *client.Client,
	moduleId string,
	assign bool,
	body *LearningModuleRule,
) (*LearningModuleRule, error) {
	path := "/api/v2/learning/modules/{moduleId}/rule"
	path = strings.ReplaceAll(path, "{"+"moduleId"+"}", url.PathEscape(fmt.Sprint(moduleId)))

	query := url.Values{}
	query.Set("assign", fmt.Sprint(assign))
	var out *LearningModuleRule
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
