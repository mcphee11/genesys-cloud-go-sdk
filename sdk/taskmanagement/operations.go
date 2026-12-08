package taskmanagement

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteTaskmanagementWorkbin calls the DELETE /api/v2/taskmanagement/workbins/{workbinId} endpoint.
// Delete a workbin
func DeleteTaskmanagementWorkbin(
	ctx context.Context,
	c *client.Client,
	workbinId string,
) error {
	path := "/api/v2/taskmanagement/workbins/{workbinId}"
	path = strings.ReplaceAll(path, "{"+"workbinId"+"}", url.PathEscape(fmt.Sprint(workbinId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTaskmanagementWorkitem calls the DELETE /api/v2/taskmanagement/workitems/{workitemId} endpoint.
// Delete a workitem
func DeleteTaskmanagementWorkitem(
	ctx context.Context,
	c *client.Client,
	workitemId string,
) error {
	path := "/api/v2/taskmanagement/workitems/{workitemId}"
	path = strings.ReplaceAll(path, "{"+"workitemId"+"}", url.PathEscape(fmt.Sprint(workitemId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTaskmanagementWorkitemsBulkAddJob calls the DELETE /api/v2/taskmanagement/workitems/bulk/add/jobs/{bulkJobId} endpoint.
// Delete a bulk add job
func DeleteTaskmanagementWorkitemsBulkAddJob(
	ctx context.Context,
	c *client.Client,
	bulkJobId string,
) error {
	path := "/api/v2/taskmanagement/workitems/bulk/add/jobs/{bulkJobId}"
	path = strings.ReplaceAll(path, "{"+"bulkJobId"+"}", url.PathEscape(fmt.Sprint(bulkJobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTaskmanagementWorkitemsBulkTerminateJob calls the DELETE /api/v2/taskmanagement/workitems/bulk/terminate/jobs/{bulkJobId} endpoint.
// Delete a Bulk job
func DeleteTaskmanagementWorkitemsBulkTerminateJob(
	ctx context.Context,
	c *client.Client,
	bulkJobId string,
) error {
	path := "/api/v2/taskmanagement/workitems/bulk/terminate/jobs/{bulkJobId}"
	path = strings.ReplaceAll(path, "{"+"bulkJobId"+"}", url.PathEscape(fmt.Sprint(bulkJobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTaskmanagementWorkitemsSchema calls the DELETE /api/v2/taskmanagement/workitems/schemas/{schemaId} endpoint.
// Delete a schema
func DeleteTaskmanagementWorkitemsSchema(
	ctx context.Context,
	c *client.Client,
	schemaId string,
) error {
	path := "/api/v2/taskmanagement/workitems/schemas/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTaskmanagementWorktype calls the DELETE /api/v2/taskmanagement/worktypes/{worktypeId} endpoint.
// Delete a worktype
func DeleteTaskmanagementWorktype(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
) error {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTaskmanagementWorktypeFlowsDatebasedRule calls the DELETE /api/v2/taskmanagement/worktypes/{worktypeId}/flows/datebased/rules/{ruleId} endpoint.
// Delete a date based rule
func DeleteTaskmanagementWorktypeFlowsDatebasedRule(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	ruleId string,
) error {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/flows/datebased/rules/{ruleId}"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTaskmanagementWorktypeFlowsOnattributechangeRule calls the DELETE /api/v2/taskmanagement/worktypes/{worktypeId}/flows/onattributechange/rules/{ruleId} endpoint.
// Delete a rule
func DeleteTaskmanagementWorktypeFlowsOnattributechangeRule(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	ruleId string,
) error {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/flows/onattributechange/rules/{ruleId}"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTaskmanagementWorktypeFlowsOncreateRule calls the DELETE /api/v2/taskmanagement/worktypes/{worktypeId}/flows/oncreate/rules/{ruleId} endpoint.
// Delete a rule
func DeleteTaskmanagementWorktypeFlowsOncreateRule(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	ruleId string,
) error {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/flows/oncreate/rules/{ruleId}"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTaskmanagementWorktypeStatus calls the DELETE /api/v2/taskmanagement/worktypes/{worktypeId}/statuses/{statusId} endpoint.
// Delete a status
func DeleteTaskmanagementWorktypeStatus(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	statusId string,
) error {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/statuses/{statusId}"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))
	path = strings.ReplaceAll(path, "{"+"statusId"+"}", url.PathEscape(fmt.Sprint(statusId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetTaskmanagementWorkbin calls the GET /api/v2/taskmanagement/workbins/{workbinId} endpoint.
// Get a workbin
func GetTaskmanagementWorkbin(
	ctx context.Context,
	c *client.Client,
	workbinId string,
) (*Workbin, error) {
	path := "/api/v2/taskmanagement/workbins/{workbinId}"
	path = strings.ReplaceAll(path, "{"+"workbinId"+"}", url.PathEscape(fmt.Sprint(workbinId)))

	query := url.Values{}
	var out *Workbin
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTaskmanagementWorkbinHistoryOptions struct {
	After     *string
	PageSize  *int
	SortOrder *string
}

// GetTaskmanagementWorkbinHistory calls the GET /api/v2/taskmanagement/workbins/{workbinId}/history endpoint.
// Get a listing of a workbin's attribute change history
func GetTaskmanagementWorkbinHistory(
	ctx context.Context,
	c *client.Client,
	workbinId string,
	opts *GetTaskmanagementWorkbinHistoryOptions,
) (*WorkbinChangeListing, error) {
	path := "/api/v2/taskmanagement/workbins/{workbinId}/history"
	path = strings.ReplaceAll(path, "{"+"workbinId"+"}", url.PathEscape(fmt.Sprint(workbinId)))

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
	var out *WorkbinChangeListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTaskmanagementWorkbinVersion calls the GET /api/v2/taskmanagement/workbins/{workbinId}/versions/{entityVersion} endpoint.
// Get a version of a workbin
func GetTaskmanagementWorkbinVersion(
	ctx context.Context,
	c *client.Client,
	workbinId string,
	entityVersion int,
) (*WorkbinVersion, error) {
	path := "/api/v2/taskmanagement/workbins/{workbinId}/versions/{entityVersion}"
	path = strings.ReplaceAll(path, "{"+"workbinId"+"}", url.PathEscape(fmt.Sprint(workbinId)))
	path = strings.ReplaceAll(path, "{"+"entityVersion"+"}", url.PathEscape(fmt.Sprint(entityVersion)))

	query := url.Values{}
	var out *WorkbinVersion
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTaskmanagementWorkbinVersionsOptions struct {
	After     *string
	PageSize  *int
	SortOrder *string
}

// GetTaskmanagementWorkbinVersions calls the GET /api/v2/taskmanagement/workbins/{workbinId}/versions endpoint.
// Get all versions of a workbin
func GetTaskmanagementWorkbinVersions(
	ctx context.Context,
	c *client.Client,
	workbinId string,
	opts *GetTaskmanagementWorkbinVersionsOptions,
) (*WorkbinVersionListing, error) {
	path := "/api/v2/taskmanagement/workbins/{workbinId}/versions"
	path = strings.ReplaceAll(path, "{"+"workbinId"+"}", url.PathEscape(fmt.Sprint(workbinId)))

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
	var out *WorkbinVersionListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTaskmanagementWorkitemOptions struct {
	Expands []string
}

// GetTaskmanagementWorkitem calls the GET /api/v2/taskmanagement/workitems/{workitemId} endpoint.
// Get a workitem
func GetTaskmanagementWorkitem(
	ctx context.Context,
	c *client.Client,
	workitemId string,
	opts *GetTaskmanagementWorkitemOptions,
) (*Workitem, error) {
	path := "/api/v2/taskmanagement/workitems/{workitemId}"
	path = strings.ReplaceAll(path, "{"+"workitemId"+"}", url.PathEscape(fmt.Sprint(workitemId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expands {
			if v != "" {
				query.Add("expands", v)
			}
		}
	}
	var out *Workitem
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTaskmanagementWorkitemHistoryOptions struct {
	After     *string
	PageSize  *int
	SortOrder *string
}

// GetTaskmanagementWorkitemHistory calls the GET /api/v2/taskmanagement/workitems/{workitemId}/history endpoint.
// Get a listing of a workitem's attribute change history
func GetTaskmanagementWorkitemHistory(
	ctx context.Context,
	c *client.Client,
	workitemId string,
	opts *GetTaskmanagementWorkitemHistoryOptions,
) (*WorkitemChangeListing, error) {
	path := "/api/v2/taskmanagement/workitems/{workitemId}/history"
	path = strings.ReplaceAll(path, "{"+"workitemId"+"}", url.PathEscape(fmt.Sprint(workitemId)))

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
	var out *WorkitemChangeListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTaskmanagementWorkitemUserWrapupsOptions struct {
	Expands   *string
	After     *string
	PageSize  *int
	SortOrder *string
}

// GetTaskmanagementWorkitemUserWrapups calls the GET /api/v2/taskmanagement/workitems/{workitemId}/users/{userId}/wrapups endpoint.
// Get all wrapup codes added for the given user for a workitem.
func GetTaskmanagementWorkitemUserWrapups(
	ctx context.Context,
	c *client.Client,
	workitemId string,
	userId string,
	opts *GetTaskmanagementWorkitemUserWrapupsOptions,
) (*WorkitemWrapupEntityListing, error) {
	path := "/api/v2/taskmanagement/workitems/{workitemId}/users/{userId}/wrapups"
	path = strings.ReplaceAll(path, "{"+"workitemId"+"}", url.PathEscape(fmt.Sprint(workitemId)))
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expands != nil {
			query.Set("expands", *opts.Expands)
		}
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
	var out *WorkitemWrapupEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTaskmanagementWorkitemVersion calls the GET /api/v2/taskmanagement/workitems/{workitemId}/versions/{entityVersion} endpoint.
// Get a version of a workitem
func GetTaskmanagementWorkitemVersion(
	ctx context.Context,
	c *client.Client,
	workitemId string,
	entityVersion int,
) (*WorkitemVersion, error) {
	path := "/api/v2/taskmanagement/workitems/{workitemId}/versions/{entityVersion}"
	path = strings.ReplaceAll(path, "{"+"workitemId"+"}", url.PathEscape(fmt.Sprint(workitemId)))
	path = strings.ReplaceAll(path, "{"+"entityVersion"+"}", url.PathEscape(fmt.Sprint(entityVersion)))

	query := url.Values{}
	var out *WorkitemVersion
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTaskmanagementWorkitemVersionsOptions struct {
	After     *string
	PageSize  *int
	SortOrder *string
}

// GetTaskmanagementWorkitemVersions calls the GET /api/v2/taskmanagement/workitems/{workitemId}/versions endpoint.
// Get all versions of a workitem
func GetTaskmanagementWorkitemVersions(
	ctx context.Context,
	c *client.Client,
	workitemId string,
	opts *GetTaskmanagementWorkitemVersionsOptions,
) (*WorkitemVersionListing, error) {
	path := "/api/v2/taskmanagement/workitems/{workitemId}/versions"
	path = strings.ReplaceAll(path, "{"+"workitemId"+"}", url.PathEscape(fmt.Sprint(workitemId)))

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
	var out *WorkitemVersionListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTaskmanagementWorkitemWrapupsOptions struct {
	Expands   *string
	After     *string
	PageSize  *int
	SortOrder *string
}

// GetTaskmanagementWorkitemWrapups calls the GET /api/v2/taskmanagement/workitems/{workitemId}/wrapups endpoint.
// Get all wrapup codes added for all users for a workitem.
func GetTaskmanagementWorkitemWrapups(
	ctx context.Context,
	c *client.Client,
	workitemId string,
	opts *GetTaskmanagementWorkitemWrapupsOptions,
) (*WorkitemWrapupEntityListing, error) {
	path := "/api/v2/taskmanagement/workitems/{workitemId}/wrapups"
	path = strings.ReplaceAll(path, "{"+"workitemId"+"}", url.PathEscape(fmt.Sprint(workitemId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expands != nil {
			query.Set("expands", *opts.Expands)
		}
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
	var out *WorkitemWrapupEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTaskmanagementWorkitemsBulkAddJob calls the GET /api/v2/taskmanagement/workitems/bulk/add/jobs/{bulkJobId} endpoint.
// Get the bulk add job associated with the job id.
func GetTaskmanagementWorkitemsBulkAddJob(
	ctx context.Context,
	c *client.Client,
	bulkJobId string,
) (*BulkJob, error) {
	path := "/api/v2/taskmanagement/workitems/bulk/add/jobs/{bulkJobId}"
	path = strings.ReplaceAll(path, "{"+"bulkJobId"+"}", url.PathEscape(fmt.Sprint(bulkJobId)))

	query := url.Values{}
	var out *BulkJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTaskmanagementWorkitemsBulkAddJobResults calls the GET /api/v2/taskmanagement/workitems/bulk/add/jobs/{bulkJobId}/results endpoint.
// Get bulk add job results.
func GetTaskmanagementWorkitemsBulkAddJobResults(
	ctx context.Context,
	c *client.Client,
	bulkJobId string,
) (*BulkJobAddResponse, error) {
	path := "/api/v2/taskmanagement/workitems/bulk/add/jobs/{bulkJobId}/results"
	path = strings.ReplaceAll(path, "{"+"bulkJobId"+"}", url.PathEscape(fmt.Sprint(bulkJobId)))

	query := url.Values{}
	var out *BulkJobAddResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTaskmanagementWorkitemsBulkJobsUsersMeOptions struct {
	After     *string
	PageSize  *int
	SortOrder *string
	Action    *string
}

// GetTaskmanagementWorkitemsBulkJobsUsersMe calls the GET /api/v2/taskmanagement/workitems/bulk/jobs/users/me endpoint.
// Get bulk jobs created by the currently logged in user.
func GetTaskmanagementWorkitemsBulkJobsUsersMe(
	ctx context.Context,
	c *client.Client,
	opts *GetTaskmanagementWorkitemsBulkJobsUsersMeOptions,
) (*BulkJobsListing, error) {
	path := "/api/v2/taskmanagement/workitems/bulk/jobs/users/me"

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
		if opts.Action != nil {
			query.Set("action", *opts.Action)
		}
	}
	var out *BulkJobsListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTaskmanagementWorkitemsBulkTerminateJob calls the GET /api/v2/taskmanagement/workitems/bulk/terminate/jobs/{bulkJobId} endpoint.
// Get the bulk job associated with the job id.
func GetTaskmanagementWorkitemsBulkTerminateJob(
	ctx context.Context,
	c *client.Client,
	bulkJobId string,
) (*BulkJob, error) {
	path := "/api/v2/taskmanagement/workitems/bulk/terminate/jobs/{bulkJobId}"
	path = strings.ReplaceAll(path, "{"+"bulkJobId"+"}", url.PathEscape(fmt.Sprint(bulkJobId)))

	query := url.Values{}
	var out *BulkJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTaskmanagementWorkitemsBulkTerminateJobResults calls the GET /api/v2/taskmanagement/workitems/bulk/terminate/jobs/{bulkJobId}/results endpoint.
// Get bulk terminate job results.
func GetTaskmanagementWorkitemsBulkTerminateJobResults(
	ctx context.Context,
	c *client.Client,
	bulkJobId string,
) (*BulkJobTerminateResultsResponse, error) {
	path := "/api/v2/taskmanagement/workitems/bulk/terminate/jobs/{bulkJobId}/results"
	path = strings.ReplaceAll(path, "{"+"bulkJobId"+"}", url.PathEscape(fmt.Sprint(bulkJobId)))

	query := url.Values{}
	var out *BulkJobTerminateResultsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTaskmanagementWorkitemsQueryJob calls the GET /api/v2/taskmanagement/workitems/query/jobs/{jobId} endpoint.
// Get the workitem query job associated with the job id.
func GetTaskmanagementWorkitemsQueryJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*WorkitemQueryJobResponse, error) {
	path := "/api/v2/taskmanagement/workitems/query/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *WorkitemQueryJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTaskmanagementWorkitemsQueryJobResults calls the GET /api/v2/taskmanagement/workitems/query/jobs/{jobId}/results endpoint.
// Get results from for workitem query job
func GetTaskmanagementWorkitemsQueryJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*WorkitemPagedEntityListing, error) {
	path := "/api/v2/taskmanagement/workitems/query/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *WorkitemPagedEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTaskmanagementWorkitemsSchema calls the GET /api/v2/taskmanagement/workitems/schemas/{schemaId} endpoint.
// Get a schema
func GetTaskmanagementWorkitemsSchema(
	ctx context.Context,
	c *client.Client,
	schemaId string,
) (*DataSchema, error) {
	path := "/api/v2/taskmanagement/workitems/schemas/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *DataSchema
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTaskmanagementWorkitemsSchemaVersion calls the GET /api/v2/taskmanagement/workitems/schemas/{schemaId}/versions/{versionId} endpoint.
// Get a specific version of a schema
func GetTaskmanagementWorkitemsSchemaVersion(
	ctx context.Context,
	c *client.Client,
	schemaId string,
	versionId string,
) (*DataSchema, error) {
	path := "/api/v2/taskmanagement/workitems/schemas/{schemaId}/versions/{versionId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	var out *DataSchema
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTaskmanagementWorkitemsSchemaVersions calls the GET /api/v2/taskmanagement/workitems/schemas/{schemaId}/versions endpoint.
// Get all versions of a schema
func GetTaskmanagementWorkitemsSchemaVersions(
	ctx context.Context,
	c *client.Client,
	schemaId string,
) (*DataSchemaListing, error) {
	path := "/api/v2/taskmanagement/workitems/schemas/{schemaId}/versions"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *DataSchemaListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTaskmanagementWorkitemsSchemas calls the GET /api/v2/taskmanagement/workitems/schemas endpoint.
// Get a list of schemas.
func GetTaskmanagementWorkitemsSchemas(
	ctx context.Context,
	c *client.Client,
) (*DataSchemaListing, error) {
	path := "/api/v2/taskmanagement/workitems/schemas"

	query := url.Values{}
	var out *DataSchemaListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTaskmanagementWorkitemsSchemasCoretype calls the GET /api/v2/taskmanagement/workitems/schemas/coretypes/{coreTypeName} endpoint.
// Get a specific named core type.
func GetTaskmanagementWorkitemsSchemasCoretype(
	ctx context.Context,
	c *client.Client,
	coreTypeName string,
) (*Coretype, error) {
	path := "/api/v2/taskmanagement/workitems/schemas/coretypes/{coreTypeName}"
	path = strings.ReplaceAll(path, "{"+"coreTypeName"+"}", url.PathEscape(fmt.Sprint(coreTypeName)))

	query := url.Values{}
	var out *Coretype
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTaskmanagementWorkitemsSchemasCoretypes calls the GET /api/v2/taskmanagement/workitems/schemas/coretypes endpoint.
// Get the core types from which all schemas are built.
func GetTaskmanagementWorkitemsSchemasCoretypes(
	ctx context.Context,
	c *client.Client,
) (*CoretypeListing, error) {
	path := "/api/v2/taskmanagement/workitems/schemas/coretypes"

	query := url.Values{}
	var out *CoretypeListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTaskmanagementWorkitemsSchemasLimits calls the GET /api/v2/taskmanagement/workitems/schemas/limits endpoint.
// Get quantitative limits on schemas
func GetTaskmanagementWorkitemsSchemasLimits(
	ctx context.Context,
	c *client.Client,
) (*SchemaQuantityLimits, error) {
	path := "/api/v2/taskmanagement/workitems/schemas/limits"

	query := url.Values{}
	var out *SchemaQuantityLimits
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTaskmanagementWorktypeOptions struct {
	Expands []string
}

// GetTaskmanagementWorktype calls the GET /api/v2/taskmanagement/worktypes/{worktypeId} endpoint.
// Get a worktype
func GetTaskmanagementWorktype(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	opts *GetTaskmanagementWorktypeOptions,
) (*Worktype, error) {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expands {
			if v != "" {
				query.Add("expands", v)
			}
		}
	}
	var out *Worktype
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTaskmanagementWorktypeFlowsDatebasedRule calls the GET /api/v2/taskmanagement/worktypes/{worktypeId}/flows/datebased/rules/{ruleId} endpoint.
// Get a date based rule
func GetTaskmanagementWorktypeFlowsDatebasedRule(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	ruleId string,
) (*WorkitemDateBasedRule, error) {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/flows/datebased/rules/{ruleId}"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	var out *WorkitemDateBasedRule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTaskmanagementWorktypeFlowsDatebasedRulesOptions struct {
	After    *string
	PageSize *int
}

// GetTaskmanagementWorktypeFlowsDatebasedRules calls the GET /api/v2/taskmanagement/worktypes/{worktypeId}/flows/datebased/rules endpoint.
// Get all date based rules for a worktype
func GetTaskmanagementWorktypeFlowsDatebasedRules(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	opts *GetTaskmanagementWorktypeFlowsDatebasedRulesOptions,
) (*WorkitemDateBasedRuleListing, error) {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/flows/datebased/rules"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *WorkitemDateBasedRuleListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTaskmanagementWorktypeFlowsOnattributechangeRule calls the GET /api/v2/taskmanagement/worktypes/{worktypeId}/flows/onattributechange/rules/{ruleId} endpoint.
// Get an attribute change rule
func GetTaskmanagementWorktypeFlowsOnattributechangeRule(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	ruleId string,
) (*WorkitemOnAttributeChangeRule, error) {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/flows/onattributechange/rules/{ruleId}"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	var out *WorkitemOnAttributeChangeRule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTaskmanagementWorktypeFlowsOnattributechangeRulesOptions struct {
	After    *string
	PageSize *int
}

// GetTaskmanagementWorktypeFlowsOnattributechangeRules calls the GET /api/v2/taskmanagement/worktypes/{worktypeId}/flows/onattributechange/rules endpoint.
// Get all attribute-change rules for a worktype
func GetTaskmanagementWorktypeFlowsOnattributechangeRules(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	opts *GetTaskmanagementWorktypeFlowsOnattributechangeRulesOptions,
) (*WorkitemOnAttributeChangeRuleListing, error) {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/flows/onattributechange/rules"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *WorkitemOnAttributeChangeRuleListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTaskmanagementWorktypeFlowsOncreateRule calls the GET /api/v2/taskmanagement/worktypes/{worktypeId}/flows/oncreate/rules/{ruleId} endpoint.
// Get an on-create rule
func GetTaskmanagementWorktypeFlowsOncreateRule(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	ruleId string,
) (*WorkitemOnCreateRule, error) {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/flows/oncreate/rules/{ruleId}"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	var out *WorkitemOnCreateRule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTaskmanagementWorktypeFlowsOncreateRulesOptions struct {
	After    *string
	PageSize *int
}

// GetTaskmanagementWorktypeFlowsOncreateRules calls the GET /api/v2/taskmanagement/worktypes/{worktypeId}/flows/oncreate/rules endpoint.
// Get all on-create rules for a worktype
func GetTaskmanagementWorktypeFlowsOncreateRules(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	opts *GetTaskmanagementWorktypeFlowsOncreateRulesOptions,
) (*WorkitemOnCreateRuleListing, error) {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/flows/oncreate/rules"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *WorkitemOnCreateRuleListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTaskmanagementWorktypeHistoryOptions struct {
	After     *string
	PageSize  *int
	SortOrder *string
	Fields    []string
}

// GetTaskmanagementWorktypeHistory calls the GET /api/v2/taskmanagement/worktypes/{worktypeId}/history endpoint.
// Get a listing of a worktype's attribute change history
func GetTaskmanagementWorktypeHistory(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	opts *GetTaskmanagementWorktypeHistoryOptions,
) (*WorktypeChangeListing, error) {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/history"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))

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
		for _, v := range opts.Fields {
			if v != "" {
				query.Add("fields", v)
			}
		}
	}
	var out *WorktypeChangeListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTaskmanagementWorktypeStatus calls the GET /api/v2/taskmanagement/worktypes/{worktypeId}/statuses/{statusId} endpoint.
// Get a status
func GetTaskmanagementWorktypeStatus(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	statusId string,
) (*WorkitemStatus, error) {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/statuses/{statusId}"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))
	path = strings.ReplaceAll(path, "{"+"statusId"+"}", url.PathEscape(fmt.Sprint(statusId)))

	query := url.Values{}
	var out *WorkitemStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTaskmanagementWorktypeStatuses calls the GET /api/v2/taskmanagement/worktypes/{worktypeId}/statuses endpoint.
// Get list of statuses for this worktype.
func GetTaskmanagementWorktypeStatuses(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
) (*WorkitemStatusListing, error) {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/statuses"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))

	query := url.Values{}
	var out *WorkitemStatusListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTaskmanagementWorktypeVersion calls the GET /api/v2/taskmanagement/worktypes/{worktypeId}/versions/{entityVersion} endpoint.
// Get a version of a worktype
func GetTaskmanagementWorktypeVersion(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	entityVersion int,
) (*WorktypeVersion, error) {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/versions/{entityVersion}"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))
	path = strings.ReplaceAll(path, "{"+"entityVersion"+"}", url.PathEscape(fmt.Sprint(entityVersion)))

	query := url.Values{}
	var out *WorktypeVersion
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTaskmanagementWorktypeVersionsOptions struct {
	After     *string
	PageSize  *int
	SortOrder *string
}

// GetTaskmanagementWorktypeVersions calls the GET /api/v2/taskmanagement/worktypes/{worktypeId}/versions endpoint.
// Get all versions of a worktype
func GetTaskmanagementWorktypeVersions(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	opts *GetTaskmanagementWorktypeVersionsOptions,
) (*WorktypeVersionListing, error) {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/versions"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))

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
	var out *WorktypeVersionListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchTaskmanagementWorkbin calls the PATCH /api/v2/taskmanagement/workbins/{workbinId} endpoint.
// Update the attributes of a workbin
func PatchTaskmanagementWorkbin(
	ctx context.Context,
	c *client.Client,
	workbinId string,
	body *WorkbinUpdate,
) (*Workbin, error) {
	path := "/api/v2/taskmanagement/workbins/{workbinId}"
	path = strings.ReplaceAll(path, "{"+"workbinId"+"}", url.PathEscape(fmt.Sprint(workbinId)))

	query := url.Values{}
	var out *Workbin
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchTaskmanagementWorkitem calls the PATCH /api/v2/taskmanagement/workitems/{workitemId} endpoint.
// Update the attributes of a workitem
func PatchTaskmanagementWorkitem(
	ctx context.Context,
	c *client.Client,
	workitemId string,
	body *WorkitemUpdate,
) (*Workitem, error) {
	path := "/api/v2/taskmanagement/workitems/{workitemId}"
	path = strings.ReplaceAll(path, "{"+"workitemId"+"}", url.PathEscape(fmt.Sprint(workitemId)))

	query := url.Values{}
	var out *Workitem
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchTaskmanagementWorkitemAssignment calls the PATCH /api/v2/taskmanagement/workitems/{workitemId}/assignment endpoint.
// Attempts to manually assign a specified workitem to a specified user.  Ignores bullseye ring, PAR score, skills, and languages.
func PatchTaskmanagementWorkitemAssignment(
	ctx context.Context,
	c *client.Client,
	workitemId string,
	body *WorkitemManualAssign,
) error {
	path := "/api/v2/taskmanagement/workitems/{workitemId}/assignment"
	path = strings.ReplaceAll(path, "{"+"workitemId"+"}", url.PathEscape(fmt.Sprint(workitemId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchTaskmanagementWorkitemUserWrapups calls the PATCH /api/v2/taskmanagement/workitems/{workitemId}/users/{userId}/wrapups endpoint.
// Add/Remove a wrapup code for a given user in a workitem.
func PatchTaskmanagementWorkitemUserWrapups(
	ctx context.Context,
	c *client.Client,
	workitemId string,
	userId string,
	body *WorkitemWrapupUpdate,
) error {
	path := "/api/v2/taskmanagement/workitems/{workitemId}/users/{userId}/wrapups"
	path = strings.ReplaceAll(path, "{"+"workitemId"+"}", url.PathEscape(fmt.Sprint(workitemId)))
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchTaskmanagementWorkitemUsersMeWrapups calls the PATCH /api/v2/taskmanagement/workitems/{workitemId}/users/me/wrapups endpoint.
// Add/Remove a wrapup code for the current user in a workitem.
func PatchTaskmanagementWorkitemUsersMeWrapups(
	ctx context.Context,
	c *client.Client,
	workitemId string,
	body *WorkitemWrapupUpdate,
) error {
	path := "/api/v2/taskmanagement/workitems/{workitemId}/users/me/wrapups"
	path = strings.ReplaceAll(path, "{"+"workitemId"+"}", url.PathEscape(fmt.Sprint(workitemId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchTaskmanagementWorkitemsBulkAddJob calls the PATCH /api/v2/taskmanagement/workitems/bulk/add/jobs/{bulkJobId} endpoint.
// Update workitem bulk add job.
func PatchTaskmanagementWorkitemsBulkAddJob(
	ctx context.Context,
	c *client.Client,
	bulkJobId string,
	body *BulkJobUpdate,
) (*BulkJob, error) {
	path := "/api/v2/taskmanagement/workitems/bulk/add/jobs/{bulkJobId}"
	path = strings.ReplaceAll(path, "{"+"bulkJobId"+"}", url.PathEscape(fmt.Sprint(bulkJobId)))

	query := url.Values{}
	var out *BulkJob
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchTaskmanagementWorkitemsBulkTerminateJob calls the PATCH /api/v2/taskmanagement/workitems/bulk/terminate/jobs/{bulkJobId} endpoint.
// Update workitem bulk terminate job.
func PatchTaskmanagementWorkitemsBulkTerminateJob(
	ctx context.Context,
	c *client.Client,
	bulkJobId string,
	body *BulkJobUpdate,
) (*BulkJob, error) {
	path := "/api/v2/taskmanagement/workitems/bulk/terminate/jobs/{bulkJobId}"
	path = strings.ReplaceAll(path, "{"+"bulkJobId"+"}", url.PathEscape(fmt.Sprint(bulkJobId)))

	query := url.Values{}
	var out *BulkJob
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchTaskmanagementWorktype calls the PATCH /api/v2/taskmanagement/worktypes/{worktypeId} endpoint.
// Update the attributes of a worktype
func PatchTaskmanagementWorktype(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	body *WorktypeUpdate,
) (*Worktype, error) {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))

	query := url.Values{}
	var out *Worktype
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchTaskmanagementWorktypeFlowsDatebasedRule calls the PATCH /api/v2/taskmanagement/worktypes/{worktypeId}/flows/datebased/rules/{ruleId} endpoint.
// Update the attributes of a date based rule
func PatchTaskmanagementWorktypeFlowsDatebasedRule(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	ruleId string,
	body *WorkitemDateBasedRuleUpdate,
) (*WorkitemDateBasedRule, error) {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/flows/datebased/rules/{ruleId}"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	var out *WorkitemDateBasedRule
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchTaskmanagementWorktypeFlowsOnattributechangeRule calls the PATCH /api/v2/taskmanagement/worktypes/{worktypeId}/flows/onattributechange/rules/{ruleId} endpoint.
// Update the attributes of a rule
func PatchTaskmanagementWorktypeFlowsOnattributechangeRule(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	ruleId string,
	body *WorkitemOnAttributeChangeRuleUpdate,
) (*WorkitemOnAttributeChangeRule, error) {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/flows/onattributechange/rules/{ruleId}"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	var out *WorkitemOnAttributeChangeRule
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchTaskmanagementWorktypeFlowsOncreateRule calls the PATCH /api/v2/taskmanagement/worktypes/{worktypeId}/flows/oncreate/rules/{ruleId} endpoint.
// Update the attributes of a rule
func PatchTaskmanagementWorktypeFlowsOncreateRule(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	ruleId string,
	body *WorkitemOnCreateRuleUpdate,
) (*WorkitemOnCreateRule, error) {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/flows/oncreate/rules/{ruleId}"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	var out *WorkitemOnCreateRule
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchTaskmanagementWorktypeStatus calls the PATCH /api/v2/taskmanagement/worktypes/{worktypeId}/statuses/{statusId} endpoint.
// Update the attributes of a status
func PatchTaskmanagementWorktypeStatus(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	statusId string,
	body *WorkitemStatusUpdate,
) (*WorkitemStatus, error) {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/statuses/{statusId}"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))
	path = strings.ReplaceAll(path, "{"+"statusId"+"}", url.PathEscape(fmt.Sprint(statusId)))

	query := url.Values{}
	var out *WorkitemStatus
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTaskmanagementWorkbins calls the POST /api/v2/taskmanagement/workbins endpoint.
// Create a workbin
func PostTaskmanagementWorkbins(
	ctx context.Context,
	c *client.Client,
	body *WorkbinCreate,
) (*Workbin, error) {
	path := "/api/v2/taskmanagement/workbins"

	query := url.Values{}
	var out *Workbin
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTaskmanagementWorkbinsQuery calls the POST /api/v2/taskmanagement/workbins/query endpoint.
// Query for workbins
func PostTaskmanagementWorkbinsQuery(
	ctx context.Context,
	c *client.Client,
	body *WorkbinQueryRequest,
) (*WorkbinQueryEntityListing, error) {
	path := "/api/v2/taskmanagement/workbins/query"

	query := url.Values{}
	var out *WorkbinQueryEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTaskmanagementWorkitemAcdCancel calls the POST /api/v2/taskmanagement/workitems/{workitemId}/acd/cancel endpoint.
// Cancel the assignment process for a workitem that is currently queued for assignment through ACD.
func PostTaskmanagementWorkitemAcdCancel(
	ctx context.Context,
	c *client.Client,
	workitemId string,
) (*Workitem, error) {
	path := "/api/v2/taskmanagement/workitems/{workitemId}/acd/cancel"
	path = strings.ReplaceAll(path, "{"+"workitemId"+"}", url.PathEscape(fmt.Sprint(workitemId)))

	query := url.Values{}
	var out *Workitem
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTaskmanagementWorkitemDisconnect calls the POST /api/v2/taskmanagement/workitems/{workitemId}/disconnect endpoint.
// Disconnect the assignee of the workitem
func PostTaskmanagementWorkitemDisconnect(
	ctx context.Context,
	c *client.Client,
	workitemId string,
) (*Workitem, error) {
	path := "/api/v2/taskmanagement/workitems/{workitemId}/disconnect"
	path = strings.ReplaceAll(path, "{"+"workitemId"+"}", url.PathEscape(fmt.Sprint(workitemId)))

	query := url.Values{}
	var out *Workitem
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTaskmanagementWorkitemTerminate calls the POST /api/v2/taskmanagement/workitems/{workitemId}/terminate endpoint.
// Terminate a workitem
func PostTaskmanagementWorkitemTerminate(
	ctx context.Context,
	c *client.Client,
	workitemId string,
	body *WorkitemTerminate,
) (*Workitem, error) {
	path := "/api/v2/taskmanagement/workitems/{workitemId}/terminate"
	path = strings.ReplaceAll(path, "{"+"workitemId"+"}", url.PathEscape(fmt.Sprint(workitemId)))

	query := url.Values{}
	var out *Workitem
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTaskmanagementWorkitems calls the POST /api/v2/taskmanagement/workitems endpoint.
// Create a workitem
func PostTaskmanagementWorkitems(
	ctx context.Context,
	c *client.Client,
	body *WorkitemCreate,
) (*Workitem, error) {
	path := "/api/v2/taskmanagement/workitems"

	query := url.Values{}
	var out *Workitem
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTaskmanagementWorkitemsBulkAddJobs calls the POST /api/v2/taskmanagement/workitems/bulk/add/jobs endpoint.
// Create a workitem bulk add job.
func PostTaskmanagementWorkitemsBulkAddJobs(
	ctx context.Context,
	c *client.Client,
	body *BulkJobAddRequest,
) (*BulkJob, error) {
	path := "/api/v2/taskmanagement/workitems/bulk/add/jobs"

	query := url.Values{}
	var out *BulkJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTaskmanagementWorkitemsBulkTerminateJobs calls the POST /api/v2/taskmanagement/workitems/bulk/terminate/jobs endpoint.
// Create a workitem bulk terminate job.
func PostTaskmanagementWorkitemsBulkTerminateJobs(
	ctx context.Context,
	c *client.Client,
	body *BulkJobTerminateRequest,
) (*BulkJob, error) {
	path := "/api/v2/taskmanagement/workitems/bulk/terminate/jobs"

	query := url.Values{}
	var out *BulkJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTaskmanagementWorkitemsQuery calls the POST /api/v2/taskmanagement/workitems/query endpoint.
// Query for workitems
//
// This query requires at least one EQ filter on the workbinId, assigneeId, queueId or typeId attributes. A maximum of three filters are allowed.
func PostTaskmanagementWorkitemsQuery(
	ctx context.Context,
	c *client.Client,
	body *WorkitemQueryPostRequest,
) (*WorkitemPostQueryEntityListing, error) {
	path := "/api/v2/taskmanagement/workitems/query"

	query := url.Values{}
	var out *WorkitemPostQueryEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTaskmanagementWorkitemsQueryJobs calls the POST /api/v2/taskmanagement/workitems/query/jobs endpoint.
// Create a workitem query job
func PostTaskmanagementWorkitemsQueryJobs(
	ctx context.Context,
	c *client.Client,
	body *WorkitemQueryJobCreate,
) (*WorkitemQueryJobResponse, error) {
	path := "/api/v2/taskmanagement/workitems/query/jobs"

	query := url.Values{}
	var out *WorkitemQueryJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTaskmanagementWorkitemsSchemas calls the POST /api/v2/taskmanagement/workitems/schemas endpoint.
// Create a schema
func PostTaskmanagementWorkitemsSchemas(
	ctx context.Context,
	c *client.Client,
	body *DataSchema,
) (*DataSchema, error) {
	path := "/api/v2/taskmanagement/workitems/schemas"

	query := url.Values{}
	var out *DataSchema
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTaskmanagementWorktypeFlowsDatebasedRules calls the POST /api/v2/taskmanagement/worktypes/{worktypeId}/flows/datebased/rules endpoint.
// Add a date based rule to a worktype
func PostTaskmanagementWorktypeFlowsDatebasedRules(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	body *WorkitemDateBasedRuleCreate,
) (*WorkitemDateBasedRule, error) {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/flows/datebased/rules"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))

	query := url.Values{}
	var out *WorkitemDateBasedRule
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTaskmanagementWorktypeFlowsOnattributechangeRules calls the POST /api/v2/taskmanagement/worktypes/{worktypeId}/flows/onattributechange/rules endpoint.
// Add an attribute-change rule to a worktype
func PostTaskmanagementWorktypeFlowsOnattributechangeRules(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	body *WorkitemOnAttributeChangeRuleCreate,
) (*WorkitemOnAttributeChangeRule, error) {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/flows/onattributechange/rules"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))

	query := url.Values{}
	var out *WorkitemOnAttributeChangeRule
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTaskmanagementWorktypeFlowsOncreateRules calls the POST /api/v2/taskmanagement/worktypes/{worktypeId}/flows/oncreate/rules endpoint.
// Add an on-create rule to a worktype
func PostTaskmanagementWorktypeFlowsOncreateRules(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	body *WorkitemOnCreateRuleCreate,
) (*WorkitemOnCreateRule, error) {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/flows/oncreate/rules"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))

	query := url.Values{}
	var out *WorkitemOnCreateRule
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTaskmanagementWorktypeStatuses calls the POST /api/v2/taskmanagement/worktypes/{worktypeId}/statuses endpoint.
// Add a status to a worktype
func PostTaskmanagementWorktypeStatuses(
	ctx context.Context,
	c *client.Client,
	worktypeId string,
	body *WorkitemStatusCreate,
) (*WorkitemStatus, error) {
	path := "/api/v2/taskmanagement/worktypes/{worktypeId}/statuses"
	path = strings.ReplaceAll(path, "{"+"worktypeId"+"}", url.PathEscape(fmt.Sprint(worktypeId)))

	query := url.Values{}
	var out *WorkitemStatus
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTaskmanagementWorktypes calls the POST /api/v2/taskmanagement/worktypes endpoint.
// Create a worktype
func PostTaskmanagementWorktypes(
	ctx context.Context,
	c *client.Client,
	body *WorktypeCreate,
) (*Worktype, error) {
	path := "/api/v2/taskmanagement/worktypes"

	query := url.Values{}
	var out *Worktype
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTaskmanagementWorktypesQuery calls the POST /api/v2/taskmanagement/worktypes/query endpoint.
// Query for worktypes
//
// Optional request field 'expands' may include 'schema' to populate the name on each worktype's schema reference.
func PostTaskmanagementWorktypesQuery(
	ctx context.Context,
	c *client.Client,
	body *WorktypeQueryRequest,
) (*WorktypeQueryEntityListing, error) {
	path := "/api/v2/taskmanagement/worktypes/query"

	query := url.Values{}
	var out *WorktypeQueryEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutTaskmanagementWorkitemsSchema calls the PUT /api/v2/taskmanagement/workitems/schemas/{schemaId} endpoint.
// Update a schema
func PutTaskmanagementWorkitemsSchema(
	ctx context.Context,
	c *client.Client,
	schemaId string,
	body *DataSchema,
) (*DataSchema, error) {
	path := "/api/v2/taskmanagement/workitems/schemas/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *DataSchema
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
