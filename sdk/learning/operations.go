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
//
// This will delete a learning module if it is unpublished or it will delete a published and archived learning module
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

type GetLearningAssignmentOptions struct {
	Expand []string
}

// GetLearningAssignment: Get Learning Assignment
//
// Permission not required if you are the assigned user of the learning assignment
func GetLearningAssignment(
	ctx context.Context,
	c *client.Client,
	assignmentId string,
	opts *GetLearningAssignmentOptions,
) (*LearningAssignment, error) {
	path := "/api/v2/learning/assignments/{assignmentId}"
	path = strings.ReplaceAll(path, "{"+"assignmentId"+"}", url.PathEscape(fmt.Sprint(assignmentId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *LearningAssignment
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetLearningAssignmentStepOptions struct {
	ShareableContentObjectId      *string
	DefaultShareableContentObject *string
	Expand                        []string
}

// GetLearningAssignmentStep: Get Learning Assignment Step
//
// Permission not required if you are the assigned user of the learning assignment
func GetLearningAssignmentStep(
	ctx context.Context,
	c *client.Client,
	assignmentId string,
	stepId string,
	opts *GetLearningAssignmentStepOptions,
) (*LearningAssignmentStep, error) {
	path := "/api/v2/learning/assignments/{assignmentId}/steps/{stepId}"
	path = strings.ReplaceAll(path, "{"+"assignmentId"+"}", url.PathEscape(fmt.Sprint(assignmentId)))
	path = strings.ReplaceAll(path, "{"+"stepId"+"}", url.PathEscape(fmt.Sprint(stepId)))

	query := url.Values{}
	if opts != nil {
		if opts.ShareableContentObjectId != nil {
			query.Set("shareableContentObjectId", *opts.ShareableContentObjectId)
		}
		if opts.DefaultShareableContentObject != nil {
			query.Set("defaultShareableContentObject", *opts.DefaultShareableContentObject)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *LearningAssignmentStep
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetLearningAssignmentsOptions struct {
	ModuleId           *string
	Interval           *string
	CompletionInterval *string
	Overdue            *string
	PageSize           *int
	PageNumber         *int
	Pass               *string
	MinPercentageScore *float32
	MaxPercentageScore *float32
	SortOrder          *string
	SortBy             *string
	UserId             []string
	Types              []string
	States             []string
	Expand             []string
}

// GetLearningAssignments: List of Learning module Assignments
//
// Either moduleId or user value is required
func GetLearningAssignments(
	ctx context.Context,
	c *client.Client,
	opts *GetLearningAssignmentsOptions,
) (*LearningAssignmentsDomainEntity, error) {
	path := "/api/v2/learning/assignments"

	query := url.Values{}
	if opts != nil {
		if opts.ModuleId != nil {
			query.Set("moduleId", *opts.ModuleId)
		}
		if opts.Interval != nil {
			query.Set("interval", *opts.Interval)
		}
		if opts.CompletionInterval != nil {
			query.Set("completionInterval", *opts.CompletionInterval)
		}
		if opts.Overdue != nil {
			query.Set("overdue", *opts.Overdue)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Pass != nil {
			query.Set("pass", *opts.Pass)
		}
		if opts.MinPercentageScore != nil {
			query.Set("minPercentageScore", fmt.Sprint(*opts.MinPercentageScore))
		}
		if opts.MaxPercentageScore != nil {
			query.Set("maxPercentageScore", fmt.Sprint(*opts.MaxPercentageScore))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		for _, v := range opts.UserId {
			if v != "" {
				query.Add("userId", v)
			}
		}
		for _, v := range opts.Types {
			if v != "" {
				query.Add("types", v)
			}
		}
		for _, v := range opts.States {
			if v != "" {
				query.Add("states", v)
			}
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *LearningAssignmentsDomainEntity
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetLearningAssignmentsMeOptions struct {
	ModuleId           *string
	Interval           *string
	CompletionInterval *string
	Overdue            *string
	PageSize           *int
	PageNumber         *int
	Pass               *string
	MinPercentageScore *float32
	MaxPercentageScore *float32
	SortOrder          *string
	SortBy             *string
	Types              []string
	States             []string
	Expand             []string
}

// GetLearningAssignmentsMe: List of Learning Assignments assigned to current user
func GetLearningAssignmentsMe(
	ctx context.Context,
	c *client.Client,
	opts *GetLearningAssignmentsMeOptions,
) (*LearningAssignmentsDomainEntity, error) {
	path := "/api/v2/learning/assignments/me"

	query := url.Values{}
	if opts != nil {
		if opts.ModuleId != nil {
			query.Set("moduleId", *opts.ModuleId)
		}
		if opts.Interval != nil {
			query.Set("interval", *opts.Interval)
		}
		if opts.CompletionInterval != nil {
			query.Set("completionInterval", *opts.CompletionInterval)
		}
		if opts.Overdue != nil {
			query.Set("overdue", *opts.Overdue)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Pass != nil {
			query.Set("pass", *opts.Pass)
		}
		if opts.MinPercentageScore != nil {
			query.Set("minPercentageScore", fmt.Sprint(*opts.MinPercentageScore))
		}
		if opts.MaxPercentageScore != nil {
			query.Set("maxPercentageScore", fmt.Sprint(*opts.MaxPercentageScore))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		for _, v := range opts.Types {
			if v != "" {
				query.Add("types", v)
			}
		}
		for _, v := range opts.States {
			if v != "" {
				query.Add("states", v)
			}
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *LearningAssignmentsDomainEntity
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetLearningModuleOptions struct {
	Expand []string
}

// GetLearningModule: Get a learning module
func GetLearningModule(
	ctx context.Context,
	c *client.Client,
	moduleId string,
	opts *GetLearningModuleOptions,
) (*LearningModule, error) {
	path := "/api/v2/learning/modules/{moduleId}"
	path = strings.ReplaceAll(path, "{"+"moduleId"+"}", url.PathEscape(fmt.Sprint(moduleId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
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

type GetLearningModuleVersionOptions struct {
	Expand []string
}

// GetLearningModuleVersion: Get specific version of a published module
func GetLearningModuleVersion(
	ctx context.Context,
	c *client.Client,
	moduleId string,
	versionId string,
	opts *GetLearningModuleVersionOptions,
) (*LearningModule, error) {
	path := "/api/v2/learning/modules/{moduleId}/versions/{versionId}"
	path = strings.ReplaceAll(path, "{"+"moduleId"+"}", url.PathEscape(fmt.Sprint(moduleId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *LearningModule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetLearningModulesOptions struct {
	Types       []string
	PageSize    *int
	PageNumber  *int
	SortOrder   *string
	SortBy      *string
	SearchTerm  *string
	Expand      []string
	Statuses    []string
	ExternalIds []string
}

// GetLearningModules: Get all learning modules of an organization
func GetLearningModules(
	ctx context.Context,
	c *client.Client,
	opts *GetLearningModulesOptions,
) (*LearningModuleList, error) {
	path := "/api/v2/learning/modules"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Types {
			if v != "" {
				query.Add("types", v)
			}
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SearchTerm != nil {
			query.Set("searchTerm", *opts.SearchTerm)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		for _, v := range opts.Statuses {
			if v != "" {
				query.Add("statuses", v)
			}
		}
		for _, v := range opts.ExternalIds {
			if v != "" {
				query.Add("externalIds", v)
			}
		}
	}
	var out *LearningModuleList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetLearningModulesAssignmentsOptions struct {
	PageSize         *int
	PageNumber       *int
	SearchTerm       *string
	Overdue          *string
	AssignmentStates []string
	Expand           []string
}

// GetLearningModulesAssignments: Get all learning modules of an organization including assignments for a specific user
func GetLearningModulesAssignments(
	ctx context.Context,
	c *client.Client,
	userIds []string,
	opts *GetLearningModulesAssignmentsOptions,
) (*AssignedLearningModuleDomainEntityListing, error) {
	path := "/api/v2/learning/modules/assignments"

	query := url.Values{}
	for _, v := range userIds {
		if v != "" {
			query.Add("userIds", v)
		}
	}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SearchTerm != nil {
			query.Set("searchTerm", *opts.SearchTerm)
		}
		if opts.Overdue != nil {
			query.Set("overdue", *opts.Overdue)
		}
		for _, v := range opts.AssignmentStates {
			if v != "" {
				query.Add("assignmentStates", v)
			}
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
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
//
// Permission not required if you are the assigned user of the learning assignment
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
//
// This will reassign the state of the assignment to 'Assigned' and update the assignment to the latest version of the module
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
//
// This will reset the state of the assignment to 'Assigned' and remove the version of Learning module associated with the assignment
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
//
// This will initiate operation specified in the request body for a learning module
func PostLearningModuleJobs(
	ctx context.Context,
	c *client.Client,
	moduleId string,
	body *LearningModuleJobRequest,
) (*LearningModuleJobResponse, error) {
	path := "/api/v2/learning/modules/{moduleId}/jobs"
	path = strings.ReplaceAll(path, "{"+"moduleId"+"}", url.PathEscape(fmt.Sprint(moduleId)))

	query := url.Values{}
	var out *LearningModuleJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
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
//
// This will create a new unpublished learning module with the specified fields.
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
//
// This will get the users who matches the given rule.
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
) (*LearningScheduleSlotsJobResponse, error) {
	path := "/api/v2/learning/scheduleslots/jobs"

	query := url.Values{}
	var out *LearningScheduleSlotsJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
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
) (*LearningScormUploadResponse, error) {
	path := "/api/v2/learning/scorm"

	query := url.Values{}
	var out *LearningScormUploadResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutLearningModule: Update a learning module
//
// This will update the name, description, completion time in days and inform steps for a learning module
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
//
// This will update a learning module preview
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

type PutLearningModuleRuleOptions struct {
	Assign *bool
}

// PutLearningModuleRule: Update a learning module rule
//
// This will update a learning module rule with the specified fields.
func PutLearningModuleRule(
	ctx context.Context,
	c *client.Client,
	moduleId string,
	body *LearningModuleRule,
	opts *PutLearningModuleRuleOptions,
) (*LearningModuleRule, error) {
	path := "/api/v2/learning/modules/{moduleId}/rule"
	path = strings.ReplaceAll(path, "{"+"moduleId"+"}", url.PathEscape(fmt.Sprint(moduleId)))

	query := url.Values{}
	if opts != nil {
		if opts.Assign != nil {
			query.Set("assign", fmt.Sprint(*opts.Assign))
		}
	}
	var out *LearningModuleRule
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
