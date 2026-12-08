package casemanagement

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteCasemanagementCase calls the DELETE /api/v2/casemanagement/cases/{caseId} endpoint.
// Delete a Case.
func DeleteCasemanagementCase(
	ctx context.Context,
	c *client.Client,
	caseId string,
) (*Empty, error) {
	path := "/api/v2/casemanagement/cases/{caseId}"
	path = strings.ReplaceAll(path, "{"+"caseId"+"}", url.PathEscape(fmt.Sprint(caseId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteCasemanagementCaseCommentsMeCommentId calls the DELETE /api/v2/casemanagement/cases/{caseId}/comments/me/{commentId} endpoint.
// Delete my Comment.
func DeleteCasemanagementCaseCommentsMeCommentId(
	ctx context.Context,
	c *client.Client,
	caseId string,
	commentId string,
) (*Empty, error) {
	path := "/api/v2/casemanagement/cases/{caseId}/comments/me/{commentId}"
	path = strings.ReplaceAll(path, "{"+"caseId"+"}", url.PathEscape(fmt.Sprint(caseId)))
	path = strings.ReplaceAll(path, "{"+"commentId"+"}", url.PathEscape(fmt.Sprint(commentId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteCasemanagementCaseplan calls the DELETE /api/v2/casemanagement/caseplans/{caseplanId} endpoint.
// Delete a Caseplan.
func DeleteCasemanagementCaseplan(
	ctx context.Context,
	c *client.Client,
	caseplanId string,
) (*Empty, error) {
	path := "/api/v2/casemanagement/caseplans/{caseplanId}"
	path = strings.ReplaceAll(path, "{"+"caseplanId"+"}", url.PathEscape(fmt.Sprint(caseplanId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteCasemanagementCaseplanDataschema calls the DELETE /api/v2/casemanagement/caseplans/{caseplanId}/dataschemas/{schemaKeyName} endpoint.
// Remove a data schema from a draft Caseplan.
func DeleteCasemanagementCaseplanDataschema(
	ctx context.Context,
	c *client.Client,
	caseplanId string,
	schemaKeyName string,
) (*Empty, error) {
	path := "/api/v2/casemanagement/caseplans/{caseplanId}/dataschemas/{schemaKeyName}"
	path = strings.ReplaceAll(path, "{"+"caseplanId"+"}", url.PathEscape(fmt.Sprint(caseplanId)))
	path = strings.ReplaceAll(path, "{"+"schemaKeyName"+"}", url.PathEscape(fmt.Sprint(schemaKeyName)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteCasemanagementCaseplanStageplan calls the DELETE /api/v2/casemanagement/caseplans/{caseplanId}/stageplans/{stageplanId} endpoint.
// Delete a Stageplan from a draft Caseplan.
func DeleteCasemanagementCaseplanStageplan(
	ctx context.Context,
	c *client.Client,
	caseplanId string,
	stageplanId string,
) (*Empty, error) {
	path := "/api/v2/casemanagement/caseplans/{caseplanId}/stageplans/{stageplanId}"
	path = strings.ReplaceAll(path, "{"+"caseplanId"+"}", url.PathEscape(fmt.Sprint(caseplanId)))
	path = strings.ReplaceAll(path, "{"+"stageplanId"+"}", url.PathEscape(fmt.Sprint(stageplanId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetCasemanagementCaseOptions struct {
	Expands []string
}

// GetCasemanagementCase calls the GET /api/v2/casemanagement/cases/{caseId} endpoint.
// Get a Case.
func GetCasemanagementCase(
	ctx context.Context,
	c *client.Client,
	caseId string,
	opts *GetCasemanagementCaseOptions,
) (*Case, error) {
	path := "/api/v2/casemanagement/cases/{caseId}"
	path = strings.ReplaceAll(path, "{"+"caseId"+"}", url.PathEscape(fmt.Sprint(caseId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expands {
			if v != "" {
				query.Add("expands", v)
			}
		}
	}
	var out *Case
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetCasemanagementCaseAssociation calls the GET /api/v2/casemanagement/cases/{caseId}/associations/{associationId} endpoint.
// Get a Case Association.
func GetCasemanagementCaseAssociation(
	ctx context.Context,
	c *client.Client,
	caseId string,
	associationId string,
) (*CaseAssociation, error) {
	path := "/api/v2/casemanagement/cases/{caseId}/associations/{associationId}"
	path = strings.ReplaceAll(path, "{"+"caseId"+"}", url.PathEscape(fmt.Sprint(caseId)))
	path = strings.ReplaceAll(path, "{"+"associationId"+"}", url.PathEscape(fmt.Sprint(associationId)))

	query := url.Values{}
	var out *CaseAssociation
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetCasemanagementCaseAssociationsOptions struct {
	After    *string
	PageSize *int
}

// GetCasemanagementCaseAssociations calls the GET /api/v2/casemanagement/cases/{caseId}/associations endpoint.
// Get a list of Case associations for the Case.
func GetCasemanagementCaseAssociations(
	ctx context.Context,
	c *client.Client,
	caseId string,
	opts *GetCasemanagementCaseAssociationsOptions,
) (*CaseAssociationListing, error) {
	path := "/api/v2/casemanagement/cases/{caseId}/associations"
	path = strings.ReplaceAll(path, "{"+"caseId"+"}", url.PathEscape(fmt.Sprint(caseId)))

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *CaseAssociationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetCasemanagementCaseComment calls the GET /api/v2/casemanagement/cases/{caseId}/comments/{commentId} endpoint.
// Get a Comment.
func GetCasemanagementCaseComment(
	ctx context.Context,
	c *client.Client,
	caseId string,
	commentId string,
) (*Comment, error) {
	path := "/api/v2/casemanagement/cases/{caseId}/comments/{commentId}"
	path = strings.ReplaceAll(path, "{"+"caseId"+"}", url.PathEscape(fmt.Sprint(caseId)))
	path = strings.ReplaceAll(path, "{"+"commentId"+"}", url.PathEscape(fmt.Sprint(commentId)))

	query := url.Values{}
	var out *Comment
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetCasemanagementCaseCommentsOptions struct {
	After     *string
	PageSize  *int
	SortOrder *string
}

// GetCasemanagementCaseComments calls the GET /api/v2/casemanagement/cases/{caseId}/comments endpoint.
// Get comments for a Case.
func GetCasemanagementCaseComments(
	ctx context.Context,
	c *client.Client,
	caseId string,
	opts *GetCasemanagementCaseCommentsOptions,
) (*CommentListing, error) {
	path := "/api/v2/casemanagement/cases/{caseId}/comments"
	path = strings.ReplaceAll(path, "{"+"caseId"+"}", url.PathEscape(fmt.Sprint(caseId)))

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *CommentListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetCasemanagementCaseStage calls the GET /api/v2/casemanagement/cases/{caseId}/stages/{stageId} endpoint.
// Get a Stage.
func GetCasemanagementCaseStage(
	ctx context.Context,
	c *client.Client,
	caseId string,
	stageId string,
) (*Stage, error) {
	path := "/api/v2/casemanagement/cases/{caseId}/stages/{stageId}"
	path = strings.ReplaceAll(path, "{"+"caseId"+"}", url.PathEscape(fmt.Sprint(caseId)))
	path = strings.ReplaceAll(path, "{"+"stageId"+"}", url.PathEscape(fmt.Sprint(stageId)))

	query := url.Values{}
	var out *Stage
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetCasemanagementCaseStageStep calls the GET /api/v2/casemanagement/cases/{caseId}/stages/{stageId}/steps/{stepId} endpoint.
// Get a Step.
func GetCasemanagementCaseStageStep(
	ctx context.Context,
	c *client.Client,
	caseId string,
	stageId string,
	stepId string,
) (*Step, error) {
	path := "/api/v2/casemanagement/cases/{caseId}/stages/{stageId}/steps/{stepId}"
	path = strings.ReplaceAll(path, "{"+"caseId"+"}", url.PathEscape(fmt.Sprint(caseId)))
	path = strings.ReplaceAll(path, "{"+"stageId"+"}", url.PathEscape(fmt.Sprint(stageId)))
	path = strings.ReplaceAll(path, "{"+"stepId"+"}", url.PathEscape(fmt.Sprint(stepId)))

	query := url.Values{}
	var out *Step
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetCasemanagementCaseStageStepsOptions struct {
	After    *string
	PageSize *int
}

// GetCasemanagementCaseStageSteps calls the GET /api/v2/casemanagement/cases/{caseId}/stages/{stageId}/steps endpoint.
// Get a list of Steps.
func GetCasemanagementCaseStageSteps(
	ctx context.Context,
	c *client.Client,
	caseId string,
	stageId string,
	opts *GetCasemanagementCaseStageStepsOptions,
) (*StepListing, error) {
	path := "/api/v2/casemanagement/cases/{caseId}/stages/{stageId}/steps"
	path = strings.ReplaceAll(path, "{"+"caseId"+"}", url.PathEscape(fmt.Sprint(caseId)))
	path = strings.ReplaceAll(path, "{"+"stageId"+"}", url.PathEscape(fmt.Sprint(stageId)))

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *StepListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetCasemanagementCaseStagesOptions struct {
	After    *string
	PageSize *int
}

// GetCasemanagementCaseStages calls the GET /api/v2/casemanagement/cases/{caseId}/stages endpoint.
// Get a list of Stages.
func GetCasemanagementCaseStages(
	ctx context.Context,
	c *client.Client,
	caseId string,
	opts *GetCasemanagementCaseStagesOptions,
) (*StageListing, error) {
	path := "/api/v2/casemanagement/cases/{caseId}/stages"
	path = strings.ReplaceAll(path, "{"+"caseId"+"}", url.PathEscape(fmt.Sprint(caseId)))

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *StageListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetCasemanagementCaseTerminateJob calls the GET /api/v2/casemanagement/cases/{caseId}/terminate/jobs/{jobId} endpoint.
// Get a Terminate Job for a Case.
func GetCasemanagementCaseTerminateJob(
	ctx context.Context,
	c *client.Client,
	caseId string,
	jobId string,
) (*TerminateJob, error) {
	path := "/api/v2/casemanagement/cases/{caseId}/terminate/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"caseId"+"}", url.PathEscape(fmt.Sprint(caseId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *TerminateJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetCasemanagementCaseplan calls the GET /api/v2/casemanagement/caseplans/{caseplanId} endpoint.
// Get a Caseplan.
func GetCasemanagementCaseplan(
	ctx context.Context,
	c *client.Client,
	caseplanId string,
) (*Caseplan, error) {
	path := "/api/v2/casemanagement/caseplans/{caseplanId}"
	path = strings.ReplaceAll(path, "{"+"caseplanId"+"}", url.PathEscape(fmt.Sprint(caseplanId)))

	query := url.Values{}
	var out *Caseplan
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetCasemanagementCaseplanVersion calls the GET /api/v2/casemanagement/caseplans/{caseplanId}/versions/{versionId} endpoint.
// Get a Caseplan version.
func GetCasemanagementCaseplanVersion(
	ctx context.Context,
	c *client.Client,
	caseplanId string,
	versionId string,
) (*Caseplan, error) {
	path := "/api/v2/casemanagement/caseplans/{caseplanId}/versions/{versionId}"
	path = strings.ReplaceAll(path, "{"+"caseplanId"+"}", url.PathEscape(fmt.Sprint(caseplanId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	var out *Caseplan
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetCasemanagementCaseplanVersionDataschemas calls the GET /api/v2/casemanagement/caseplans/{caseplanId}/versions/{versionId}/dataschemas endpoint.
// Get the data schemas for a Caseplan version.
func GetCasemanagementCaseplanVersionDataschemas(
	ctx context.Context,
	c *client.Client,
	caseplanId string,
	versionId string,
) (*CaseplanDataSchemaListing, error) {
	path := "/api/v2/casemanagement/caseplans/{caseplanId}/versions/{versionId}/dataschemas"
	path = strings.ReplaceAll(path, "{"+"caseplanId"+"}", url.PathEscape(fmt.Sprint(caseplanId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	var out *CaseplanDataSchemaListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetCasemanagementCaseplanVersionIntakesettings calls the GET /api/v2/casemanagement/caseplans/{caseplanId}/versions/{versionId}/intakesettings endpoint.
// Get the intake settings for a Caseplan version.
func GetCasemanagementCaseplanVersionIntakesettings(
	ctx context.Context,
	c *client.Client,
	caseplanId string,
	versionId string,
) (*IntakeSettingsListing, error) {
	path := "/api/v2/casemanagement/caseplans/{caseplanId}/versions/{versionId}/intakesettings"
	path = strings.ReplaceAll(path, "{"+"caseplanId"+"}", url.PathEscape(fmt.Sprint(caseplanId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	var out *IntakeSettingsListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetCasemanagementCaseplanVersionStageplanOptions struct {
	Expands []string
}

// GetCasemanagementCaseplanVersionStageplan calls the GET /api/v2/casemanagement/caseplans/{caseplanId}/versions/{versionId}/stageplans/{stageplanId} endpoint.
// Get a Stageplan.
func GetCasemanagementCaseplanVersionStageplan(
	ctx context.Context,
	c *client.Client,
	caseplanId string,
	versionId string,
	stageplanId string,
	opts *GetCasemanagementCaseplanVersionStageplanOptions,
) (*Stageplan, error) {
	path := "/api/v2/casemanagement/caseplans/{caseplanId}/versions/{versionId}/stageplans/{stageplanId}"
	path = strings.ReplaceAll(path, "{"+"caseplanId"+"}", url.PathEscape(fmt.Sprint(caseplanId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))
	path = strings.ReplaceAll(path, "{"+"stageplanId"+"}", url.PathEscape(fmt.Sprint(stageplanId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expands {
			if v != "" {
				query.Add("expands", v)
			}
		}
	}
	var out *Stageplan
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetCasemanagementCaseplanVersionStageplanStepplanOptions struct {
	Expands []string
}

// GetCasemanagementCaseplanVersionStageplanStepplan calls the GET /api/v2/casemanagement/caseplans/{caseplanId}/versions/{versionId}/stageplans/{stageplanId}/stepplans/{stepplanId} endpoint.
// Get a Stepplan.
func GetCasemanagementCaseplanVersionStageplanStepplan(
	ctx context.Context,
	c *client.Client,
	caseplanId string,
	versionId string,
	stageplanId string,
	stepplanId string,
	opts *GetCasemanagementCaseplanVersionStageplanStepplanOptions,
) (*Stepplan, error) {
	path := "/api/v2/casemanagement/caseplans/{caseplanId}/versions/{versionId}/stageplans/{stageplanId}/stepplans/{stepplanId}"
	path = strings.ReplaceAll(path, "{"+"caseplanId"+"}", url.PathEscape(fmt.Sprint(caseplanId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))
	path = strings.ReplaceAll(path, "{"+"stageplanId"+"}", url.PathEscape(fmt.Sprint(stageplanId)))
	path = strings.ReplaceAll(path, "{"+"stepplanId"+"}", url.PathEscape(fmt.Sprint(stepplanId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expands {
			if v != "" {
				query.Add("expands", v)
			}
		}
	}
	var out *Stepplan
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetCasemanagementCaseplanVersionStageplanStepplansOptions struct {
	After    *string
	PageSize *int
	Expands  []string
}

// GetCasemanagementCaseplanVersionStageplanStepplans calls the GET /api/v2/casemanagement/caseplans/{caseplanId}/versions/{versionId}/stageplans/{stageplanId}/stepplans endpoint.
// Get a list of Stepplans.
func GetCasemanagementCaseplanVersionStageplanStepplans(
	ctx context.Context,
	c *client.Client,
	caseplanId string,
	versionId string,
	stageplanId string,
	opts *GetCasemanagementCaseplanVersionStageplanStepplansOptions,
) (*StepplanListing, error) {
	path := "/api/v2/casemanagement/caseplans/{caseplanId}/versions/{versionId}/stageplans/{stageplanId}/stepplans"
	path = strings.ReplaceAll(path, "{"+"caseplanId"+"}", url.PathEscape(fmt.Sprint(caseplanId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))
	path = strings.ReplaceAll(path, "{"+"stageplanId"+"}", url.PathEscape(fmt.Sprint(stageplanId)))

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		for _, v := range opts.Expands {
			if v != "" {
				query.Add("expands", v)
			}
		}
	}
	var out *StepplanListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetCasemanagementCaseplanVersionStageplansOptions struct {
	After    *string
	PageSize *int
	Expands  []string
}

// GetCasemanagementCaseplanVersionStageplans calls the GET /api/v2/casemanagement/caseplans/{caseplanId}/versions/{versionId}/stageplans endpoint.
// Get a list of Stageplans.
func GetCasemanagementCaseplanVersionStageplans(
	ctx context.Context,
	c *client.Client,
	caseplanId string,
	versionId string,
	opts *GetCasemanagementCaseplanVersionStageplansOptions,
) (*StageplanListing, error) {
	path := "/api/v2/casemanagement/caseplans/{caseplanId}/versions/{versionId}/stageplans"
	path = strings.ReplaceAll(path, "{"+"caseplanId"+"}", url.PathEscape(fmt.Sprint(caseplanId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		for _, v := range opts.Expands {
			if v != "" {
				query.Add("expands", v)
			}
		}
	}
	var out *StageplanListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetCasemanagementCaseplansOptions struct {
	After            *string
	PageSize         *int
	CustomerIntentId *string
	DivisionIds      *string
}

// GetCasemanagementCaseplans calls the GET /api/v2/casemanagement/caseplans endpoint.
// Get a list of Caseplans.
func GetCasemanagementCaseplans(
	ctx context.Context,
	c *client.Client,
	opts *GetCasemanagementCaseplansOptions,
) (*CaseplanListing, error) {
	path := "/api/v2/casemanagement/caseplans"

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.CustomerIntentId != nil {
			query.Set("customerIntentId", *opts.CustomerIntentId)
		}
		if opts.DivisionIds != nil {
			query.Set("divisionIds", *opts.DivisionIds)
		}
	}
	var out *CaseplanListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetCasemanagementCasesExternalcontactOptions struct {
	After       *string
	PageSize    *int
	DivisionIds *string
	Expands     []string
}

// GetCasemanagementCasesExternalcontact calls the GET /api/v2/casemanagement/cases/externalcontacts/{externalContactId} endpoint.
// Get a list of Cases for an External Contact.
func GetCasemanagementCasesExternalcontact(
	ctx context.Context,
	c *client.Client,
	externalContactId string,
	opts *GetCasemanagementCasesExternalcontactOptions,
) (*CaseListing, error) {
	path := "/api/v2/casemanagement/cases/externalcontacts/{externalContactId}"
	path = strings.ReplaceAll(path, "{"+"externalContactId"+"}", url.PathEscape(fmt.Sprint(externalContactId)))

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.DivisionIds != nil {
			query.Set("divisionIds", *opts.DivisionIds)
		}
		for _, v := range opts.Expands {
			if v != "" {
				query.Add("expands", v)
			}
		}
	}
	var out *CaseListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetCasemanagementCasesQueryJob calls the GET /api/v2/casemanagement/cases/query/jobs/{jobId} endpoint.
// Get a case query job by id
func GetCasemanagementCasesQueryJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*CaseQueryJobResponse, error) {
	path := "/api/v2/casemanagement/cases/query/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *CaseQueryJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetCasemanagementCasesQueryJobResults calls the GET /api/v2/casemanagement/cases/query/jobs/{jobId}/results endpoint.
// Get results for a case query job
func GetCasemanagementCasesQueryJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*CaseQueryJobResultsResponse, error) {
	path := "/api/v2/casemanagement/cases/query/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *CaseQueryJobResultsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetCasemanagementCasesReferenceOptions struct {
	Expands []string
}

// GetCasemanagementCasesReference calls the GET /api/v2/casemanagement/cases/references/{referenceId} endpoint.
// Get a Case by reference.
func GetCasemanagementCasesReference(
	ctx context.Context,
	c *client.Client,
	referenceId string,
	opts *GetCasemanagementCasesReferenceOptions,
) (*Case, error) {
	path := "/api/v2/casemanagement/cases/references/{referenceId}"
	path = strings.ReplaceAll(path, "{"+"referenceId"+"}", url.PathEscape(fmt.Sprint(referenceId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expands {
			if v != "" {
				query.Add("expands", v)
			}
		}
	}
	var out *Case
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchCasemanagementCaseDatedue calls the PATCH /api/v2/casemanagement/cases/{caseId}/datedue endpoint.
// Update the due date of a Case.
func PatchCasemanagementCaseDatedue(
	ctx context.Context,
	c *client.Client,
	caseId string,
	body *CaseDateDueUpdate,
) (*Case, error) {
	path := "/api/v2/casemanagement/cases/{caseId}/datedue"
	path = strings.ReplaceAll(path, "{"+"caseId"+"}", url.PathEscape(fmt.Sprint(caseId)))

	query := url.Values{}
	var out *Case
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchCasemanagementCaseOwner calls the PATCH /api/v2/casemanagement/cases/{caseId}/owner endpoint.
// Update the ownerId of a Case
func PatchCasemanagementCaseOwner(
	ctx context.Context,
	c *client.Client,
	caseId string,
	body *CaseOwnerUpdate,
) (*Case, error) {
	path := "/api/v2/casemanagement/cases/{caseId}/owner"
	path = strings.ReplaceAll(path, "{"+"caseId"+"}", url.PathEscape(fmt.Sprint(caseId)))

	query := url.Values{}
	var out *Case
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchCasemanagementCasePriority calls the PATCH /api/v2/casemanagement/cases/{caseId}/priority endpoint.
// Update priority of a Case.
func PatchCasemanagementCasePriority(
	ctx context.Context,
	c *client.Client,
	caseId string,
	body *CasePriorityUpdate,
) (*Case, error) {
	path := "/api/v2/casemanagement/cases/{caseId}/priority"
	path = strings.ReplaceAll(path, "{"+"caseId"+"}", url.PathEscape(fmt.Sprint(caseId)))

	query := url.Values{}
	var out *Case
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchCasemanagementCaseSummary calls the PATCH /api/v2/casemanagement/cases/{caseId}/summary endpoint.
// Update summary of a Case.
func PatchCasemanagementCaseSummary(
	ctx context.Context,
	c *client.Client,
	caseId string,
	body *CaseSummaryUpdate,
) (*Case, error) {
	path := "/api/v2/casemanagement/cases/{caseId}/summary"
	path = strings.ReplaceAll(path, "{"+"caseId"+"}", url.PathEscape(fmt.Sprint(caseId)))

	query := url.Values{}
	var out *Case
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchCasemanagementCaseplan calls the PATCH /api/v2/casemanagement/caseplans/{caseplanId} endpoint.
// Update the attributes of a Caseplan.
func PatchCasemanagementCaseplan(
	ctx context.Context,
	c *client.Client,
	caseplanId string,
	body *CaseplanUpdate,
) (*Caseplan, error) {
	path := "/api/v2/casemanagement/caseplans/{caseplanId}"
	path = strings.ReplaceAll(path, "{"+"caseplanId"+"}", url.PathEscape(fmt.Sprint(caseplanId)))

	query := url.Values{}
	var out *Caseplan
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchCasemanagementCaseplanStageplan calls the PATCH /api/v2/casemanagement/caseplans/{caseplanId}/stageplans/{stageplanId} endpoint.
// Update the attributes of a Stageplan.
func PatchCasemanagementCaseplanStageplan(
	ctx context.Context,
	c *client.Client,
	caseplanId string,
	stageplanId string,
	body *StageplanUpdate,
) (*Stageplan, error) {
	path := "/api/v2/casemanagement/caseplans/{caseplanId}/stageplans/{stageplanId}"
	path = strings.ReplaceAll(path, "{"+"caseplanId"+"}", url.PathEscape(fmt.Sprint(caseplanId)))
	path = strings.ReplaceAll(path, "{"+"stageplanId"+"}", url.PathEscape(fmt.Sprint(stageplanId)))

	query := url.Values{}
	var out *Stageplan
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchCasemanagementCaseplanStageplanStepplan calls the PATCH /api/v2/casemanagement/caseplans/{caseplanId}/stageplans/{stageplanId}/stepplans/{stepplanId} endpoint.
// Update the attributes of a Stepplan.
func PatchCasemanagementCaseplanStageplanStepplan(
	ctx context.Context,
	c *client.Client,
	caseplanId string,
	stageplanId string,
	stepplanId string,
	body *StepplanUpdate,
) (*Stepplan, error) {
	path := "/api/v2/casemanagement/caseplans/{caseplanId}/stageplans/{stageplanId}/stepplans/{stepplanId}"
	path = strings.ReplaceAll(path, "{"+"caseplanId"+"}", url.PathEscape(fmt.Sprint(caseplanId)))
	path = strings.ReplaceAll(path, "{"+"stageplanId"+"}", url.PathEscape(fmt.Sprint(stageplanId)))
	path = strings.ReplaceAll(path, "{"+"stepplanId"+"}", url.PathEscape(fmt.Sprint(stepplanId)))

	query := url.Values{}
	var out *Stepplan
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostCasemanagementCaseAssociations calls the POST /api/v2/casemanagement/cases/{caseId}/associations endpoint.
// Create a Case association.
func PostCasemanagementCaseAssociations(
	ctx context.Context,
	c *client.Client,
	caseId string,
	body *CaseAssociationCreate,
) (*CaseAssociation, error) {
	path := "/api/v2/casemanagement/cases/{caseId}/associations"
	path = strings.ReplaceAll(path, "{"+"caseId"+"}", url.PathEscape(fmt.Sprint(caseId)))

	query := url.Values{}
	var out *CaseAssociation
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostCasemanagementCaseComments calls the POST /api/v2/casemanagement/cases/{caseId}/comments endpoint.
// Add a comment to a Case.
func PostCasemanagementCaseComments(
	ctx context.Context,
	c *client.Client,
	caseId string,
	body *CommentCreate,
) (*Comment, error) {
	path := "/api/v2/casemanagement/cases/{caseId}/comments"
	path = strings.ReplaceAll(path, "{"+"caseId"+"}", url.PathEscape(fmt.Sprint(caseId)))

	query := url.Values{}
	var out *Comment
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostCasemanagementCaseTerminateJobs calls the POST /api/v2/casemanagement/cases/{caseId}/terminate/jobs endpoint.
// Create a Terminate Job for a Case.
func PostCasemanagementCaseTerminateJobs(
	ctx context.Context,
	c *client.Client,
	caseId string,
) (*TerminateJob, error) {
	path := "/api/v2/casemanagement/cases/{caseId}/terminate/jobs"
	path = strings.ReplaceAll(path, "{"+"caseId"+"}", url.PathEscape(fmt.Sprint(caseId)))

	query := url.Values{}
	var out *TerminateJob
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostCasemanagementCaseplanDataschemas calls the POST /api/v2/casemanagement/caseplans/{caseplanId}/dataschemas endpoint.
// Add a data schema to a draft Caseplan.
func PostCasemanagementCaseplanDataschemas(
	ctx context.Context,
	c *client.Client,
	caseplanId string,
	body *CaseplanDataSchemaRequest,
) (*CaseplanDataSchema, error) {
	path := "/api/v2/casemanagement/caseplans/{caseplanId}/dataschemas"
	path = strings.ReplaceAll(path, "{"+"caseplanId"+"}", url.PathEscape(fmt.Sprint(caseplanId)))

	query := url.Values{}
	var out *CaseplanDataSchema
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostCasemanagementCaseplanPublish calls the POST /api/v2/casemanagement/caseplans/{caseplanId}/publish endpoint.
// Publish Caseplan.
func PostCasemanagementCaseplanPublish(
	ctx context.Context,
	c *client.Client,
	caseplanId string,
) (*Caseplan, error) {
	path := "/api/v2/casemanagement/caseplans/{caseplanId}/publish"
	path = strings.ReplaceAll(path, "{"+"caseplanId"+"}", url.PathEscape(fmt.Sprint(caseplanId)))

	query := url.Values{}
	var out *Caseplan
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostCasemanagementCaseplanStageplanReposition calls the POST /api/v2/casemanagement/caseplans/{caseplanId}/stageplans/{stageplanId}/reposition endpoint.
// Reposition a Stageplan within a draft Caseplan.
func PostCasemanagementCaseplanStageplanReposition(
	ctx context.Context,
	c *client.Client,
	caseplanId string,
	stageplanId string,
	body *StageplanReposition,
) (*Empty, error) {
	path := "/api/v2/casemanagement/caseplans/{caseplanId}/stageplans/{stageplanId}/reposition"
	path = strings.ReplaceAll(path, "{"+"caseplanId"+"}", url.PathEscape(fmt.Sprint(caseplanId)))
	path = strings.ReplaceAll(path, "{"+"stageplanId"+"}", url.PathEscape(fmt.Sprint(stageplanId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostCasemanagementCaseplanStageplans calls the POST /api/v2/casemanagement/caseplans/{caseplanId}/stageplans endpoint.
// Create a Stageplan on a draft Caseplan.
func PostCasemanagementCaseplanStageplans(
	ctx context.Context,
	c *client.Client,
	caseplanId string,
	body *StageplanCreate,
) (*Stageplan, error) {
	path := "/api/v2/casemanagement/caseplans/{caseplanId}/stageplans"
	path = strings.ReplaceAll(path, "{"+"caseplanId"+"}", url.PathEscape(fmt.Sprint(caseplanId)))

	query := url.Values{}
	var out *Stageplan
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostCasemanagementCaseplanVersions calls the POST /api/v2/casemanagement/caseplans/{caseplanId}/versions endpoint.
// Create Caseplan version.
func PostCasemanagementCaseplanVersions(
	ctx context.Context,
	c *client.Client,
	caseplanId string,
) (*Caseplan, error) {
	path := "/api/v2/casemanagement/caseplans/{caseplanId}/versions"
	path = strings.ReplaceAll(path, "{"+"caseplanId"+"}", url.PathEscape(fmt.Sprint(caseplanId)))

	query := url.Values{}
	var out *Caseplan
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostCasemanagementCaseplans calls the POST /api/v2/casemanagement/caseplans endpoint.
// Create a Caseplan.
func PostCasemanagementCaseplans(
	ctx context.Context,
	c *client.Client,
	body *CaseplanCreate,
) (*CaseplanCreateResponse, error) {
	path := "/api/v2/casemanagement/caseplans"

	query := url.Values{}
	var out *CaseplanCreateResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostCasemanagementCaseplansQuery calls the POST /api/v2/casemanagement/caseplans/query endpoint.
// Query for Caseplans.
//
// This endpoint supports two filtering modes. The recommended approach uses 'filters' (generic filter model) and 'attributes' (field projection). During the migration period, the legacy fields 'name', 'nameSearchType', and 'divisionIds' remain available as an alternative.
func PostCasemanagementCaseplansQuery(
	ctx context.Context,
	c *client.Client,
	body *CaseplanQueryRequest,
) (*CaseplanQueryEntityListing, error) {
	path := "/api/v2/casemanagement/caseplans/query"

	query := url.Values{}
	var out *CaseplanQueryEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostCasemanagementCases calls the POST /api/v2/casemanagement/cases endpoint.
// Create a Case.
func PostCasemanagementCases(
	ctx context.Context,
	c *client.Client,
	body *CaseCreate,
) (*Case, error) {
	path := "/api/v2/casemanagement/cases"

	query := url.Values{}
	var out *Case
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostCasemanagementCasesAssociationsQuery calls the POST /api/v2/casemanagement/cases/associations/query endpoint.
// Query for Case associations by interaction.
func PostCasemanagementCasesAssociationsQuery(
	ctx context.Context,
	c *client.Client,
	body *CaseAssociationQuery,
) (*CaseAssociationQueryEntityListing, error) {
	path := "/api/v2/casemanagement/cases/associations/query"

	query := url.Values{}
	var out *CaseAssociationQueryEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostCasemanagementCasesQueryJobs calls the POST /api/v2/casemanagement/cases/query/jobs endpoint.
// Create a Case query job.
func PostCasemanagementCasesQueryJobs(
	ctx context.Context,
	c *client.Client,
	body *CaseQueryJobCreate,
) (*CaseQueryJobResponse, error) {
	path := "/api/v2/casemanagement/cases/query/jobs"

	query := url.Values{}
	var out *CaseQueryJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutCasemanagementCaseplanDataschema calls the PUT /api/v2/casemanagement/caseplans/{caseplanId}/dataschemas/{schemaKeyName} endpoint.
// Update a data schema on a draft Caseplan.
func PutCasemanagementCaseplanDataschema(
	ctx context.Context,
	c *client.Client,
	caseplanId string,
	schemaKeyName string,
	body *CaseplanDataSchemaRequest,
) (*CaseplanDataSchema, error) {
	path := "/api/v2/casemanagement/caseplans/{caseplanId}/dataschemas/{schemaKeyName}"
	path = strings.ReplaceAll(path, "{"+"caseplanId"+"}", url.PathEscape(fmt.Sprint(caseplanId)))
	path = strings.ReplaceAll(path, "{"+"schemaKeyName"+"}", url.PathEscape(fmt.Sprint(schemaKeyName)))

	query := url.Values{}
	var out *CaseplanDataSchema
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutCasemanagementCaseplanIntakesettings calls the PUT /api/v2/casemanagement/caseplans/{caseplanId}/intakesettings endpoint.
// Update the intake settings for a Caseplan.
func PutCasemanagementCaseplanIntakesettings(
	ctx context.Context,
	c *client.Client,
	caseplanId string,
	body *IntakeSettingsUpdate,
) (*IntakeSettingsListing, error) {
	path := "/api/v2/casemanagement/caseplans/{caseplanId}/intakesettings"
	path = strings.ReplaceAll(path, "{"+"caseplanId"+"}", url.PathEscape(fmt.Sprint(caseplanId)))

	query := url.Values{}
	var out *IntakeSettingsListing
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
