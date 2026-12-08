package businessrules

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

type DeleteBusinessrulesDecisiontableOptions struct {
	ForceDelete *bool
}

// DeleteBusinessrulesDecisiontable: Delete a decision table
func DeleteBusinessrulesDecisiontable(
	ctx context.Context,
	c *client.Client,
	tableId string,
	opts *DeleteBusinessrulesDecisiontableOptions,
) error {
	path := "/api/v2/businessrules/decisiontables/{tableId}"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceDelete != nil {
			query.Set("forceDelete", fmt.Sprint(*opts.ForceDelete))
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteBusinessrulesDecisiontableExport: Delete an export job for a decision table
func DeleteBusinessrulesDecisiontableExport(
	ctx context.Context,
	c *client.Client,
	tableId string,
	exportJobId string,
) error {
	path := "/api/v2/businessrules/decisiontables/{tableId}/exports/{exportJobId}"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"exportJobId"+"}", url.PathEscape(fmt.Sprint(exportJobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteBusinessrulesDecisiontableImport: Delete decision table row import job
func DeleteBusinessrulesDecisiontableImport(
	ctx context.Context,
	c *client.Client,
	tableId string,
	importJobId string,
) error {
	path := "/api/v2/businessrules/decisiontables/{tableId}/imports/{importJobId}"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"importJobId"+"}", url.PathEscape(fmt.Sprint(importJobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteBusinessrulesDecisiontableVersion: Delete a decision table version
func DeleteBusinessrulesDecisiontableVersion(
	ctx context.Context,
	c *client.Client,
	tableId string,
	tableVersion int,
) error {
	path := "/api/v2/businessrules/decisiontables/{tableId}/versions/{tableVersion}"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"tableVersion"+"}", url.PathEscape(fmt.Sprint(tableVersion)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteBusinessrulesDecisiontableVersionRow: Delete a decision table row
//
// Required permissions depend on table content: if the table or row contains queue references, routing:queue:view is required in each queue's division. Future platform objects will require their associated permissions in the relevant divisions when the table or row contains references to them.
func DeleteBusinessrulesDecisiontableVersionRow(
	ctx context.Context,
	c *client.Client,
	tableId string,
	tableVersion int,
	rowId string,
) error {
	path := "/api/v2/businessrules/decisiontables/{tableId}/versions/{tableVersion}/rows/{rowId}"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"tableVersion"+"}", url.PathEscape(fmt.Sprint(tableVersion)))
	path = strings.ReplaceAll(path, "{"+"rowId"+"}", url.PathEscape(fmt.Sprint(rowId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteBusinessrulesDecisiontableVersionSnapshot: Deletes a decision table version snapshot
func DeleteBusinessrulesDecisiontableVersionSnapshot(
	ctx context.Context,
	c *client.Client,
	tableId string,
	tableVersion int,
) error {
	path := "/api/v2/businessrules/decisiontables/{tableId}/versions/{tableVersion}/snapshot"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"tableVersion"+"}", url.PathEscape(fmt.Sprint(tableVersion)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteBusinessrulesSchema: Delete a schema
func DeleteBusinessrulesSchema(
	ctx context.Context,
	c *client.Client,
	schemaId string,
) error {
	path := "/api/v2/businessrules/schemas/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetBusinessrulesDecisiontable: Get a decision table
func GetBusinessrulesDecisiontable(
	ctx context.Context,
	c *client.Client,
	tableId string,
) (*DecisionTable, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))

	query := url.Values{}
	var out *DecisionTable
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetBusinessrulesDecisiontableExport: Get an export job for a decision table
func GetBusinessrulesDecisiontableExport(
	ctx context.Context,
	c *client.Client,
	tableId string,
	exportJobId string,
) (*DecisionTableExportJob, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/exports/{exportJobId}"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"exportJobId"+"}", url.PathEscape(fmt.Sprint(exportJobId)))

	query := url.Values{}
	var out *DecisionTableExportJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetBusinessrulesDecisiontableExportsOptions struct {
	After    *string
	PageSize *string
}

// GetBusinessrulesDecisiontableExports: List export jobs for a decision table
func GetBusinessrulesDecisiontableExports(
	ctx context.Context,
	c *client.Client,
	tableId string,
	opts *GetBusinessrulesDecisiontableExportsOptions,
) (*DecisionTableExportJobListing, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/exports"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
	}
	var out *DecisionTableExportJobListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetBusinessrulesDecisiontableImport: Get decision table row import job
func GetBusinessrulesDecisiontableImport(
	ctx context.Context,
	c *client.Client,
	tableId string,
	importJobId string,
) (*DecisionTableImportJob, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/imports/{importJobId}"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"importJobId"+"}", url.PathEscape(fmt.Sprint(importJobId)))

	query := url.Values{}
	var out *DecisionTableImportJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetBusinessrulesDecisiontableImportsOptions struct {
	After    *string
	PageSize *string
}

// GetBusinessrulesDecisiontableImports: List decision table row import jobs
func GetBusinessrulesDecisiontableImports(
	ctx context.Context,
	c *client.Client,
	tableId string,
	opts *GetBusinessrulesDecisiontableImportsOptions,
) (*DecisionTableImportJobListing, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/imports"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
	}
	var out *DecisionTableImportJobListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetBusinessrulesDecisiontableVersion: Get a decision table version
func GetBusinessrulesDecisiontableVersion(
	ctx context.Context,
	c *client.Client,
	tableId string,
	tableVersion int,
) (*DecisionTableVersion, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/versions/{tableVersion}"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"tableVersion"+"}", url.PathEscape(fmt.Sprint(tableVersion)))

	query := url.Values{}
	var out *DecisionTableVersion
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetBusinessrulesDecisiontableVersionRow: Get a decision table row
func GetBusinessrulesDecisiontableVersionRow(
	ctx context.Context,
	c *client.Client,
	tableId string,
	tableVersion int,
	rowId string,
) (*DecisionTableRow, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/versions/{tableVersion}/rows/{rowId}"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"tableVersion"+"}", url.PathEscape(fmt.Sprint(tableVersion)))
	path = strings.ReplaceAll(path, "{"+"rowId"+"}", url.PathEscape(fmt.Sprint(rowId)))

	query := url.Values{}
	var out *DecisionTableRow
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetBusinessrulesDecisiontableVersionRowsOptions struct {
	PageNumber *string
	PageSize   *string
}

// GetBusinessrulesDecisiontableVersionRows: Get a list of decision table rows.
func GetBusinessrulesDecisiontableVersionRows(
	ctx context.Context,
	c *client.Client,
	tableId string,
	tableVersion int,
	opts *GetBusinessrulesDecisiontableVersionRowsOptions,
) (*DecisionTableRowListing, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/versions/{tableVersion}/rows"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"tableVersion"+"}", url.PathEscape(fmt.Sprint(tableVersion)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", *opts.PageNumber)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
	}
	var out *DecisionTableRowListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetBusinessrulesDecisiontableVersionsOptions struct {
	After       *string
	PageSize    *string
	Status      []string
	HasSnapshot *bool
}

// GetBusinessrulesDecisiontableVersions: Get a list of decision table versions
func GetBusinessrulesDecisiontableVersions(
	ctx context.Context,
	c *client.Client,
	tableId string,
	opts *GetBusinessrulesDecisiontableVersionsOptions,
) (*DecisionTableVersionListing, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/versions"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		for _, v := range opts.Status {
			if v != "" {
				query.Add("status", v)
			}
		}
		if opts.HasSnapshot != nil {
			query.Set("hasSnapshot", fmt.Sprint(*opts.HasSnapshot))
		}
	}
	var out *DecisionTableVersionListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetBusinessrulesDecisiontablesOptions struct {
	After       *string
	PageSize    *string
	DivisionIds []string
	Name        *string
}

// GetBusinessrulesDecisiontables: Get a list of decision tables.
func GetBusinessrulesDecisiontables(
	ctx context.Context,
	c *client.Client,
	opts *GetBusinessrulesDecisiontablesOptions,
) (*DecisionTableListing, error) {
	path := "/api/v2/businessrules/decisiontables"

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		for _, v := range opts.DivisionIds {
			if v != "" {
				query.Add("divisionIds", v)
			}
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
	}
	var out *DecisionTableListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetBusinessrulesDecisiontablesSearchOptions struct {
	After                *string
	PageSize             *string
	SchemaId             *string
	Name                 *string
	WithPublishedVersion *bool
	Expand               []string
	Ids                  []string
}

// GetBusinessrulesDecisiontablesSearch: Search for decision tables.
func GetBusinessrulesDecisiontablesSearch(
	ctx context.Context,
	c *client.Client,
	opts *GetBusinessrulesDecisiontablesSearchOptions,
) (*DecisionTableListing, error) {
	path := "/api/v2/businessrules/decisiontables/search"

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		if opts.SchemaId != nil {
			query.Set("schemaId", *opts.SchemaId)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.WithPublishedVersion != nil {
			query.Set("withPublishedVersion", fmt.Sprint(*opts.WithPublishedVersion))
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		for _, v := range opts.Ids {
			if v != "" {
				query.Add("ids", v)
			}
		}
	}
	var out *DecisionTableListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetBusinessrulesSchema: Get a schema
func GetBusinessrulesSchema(
	ctx context.Context,
	c *client.Client,
	schemaId string,
) (*BusinessRulesDataSchema, error) {
	path := "/api/v2/businessrules/schemas/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *BusinessRulesDataSchema
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetBusinessrulesSchemaVersion: Get a schema version
func GetBusinessrulesSchemaVersion(
	ctx context.Context,
	c *client.Client,
	schemaId string,
	schemaVersion string,
) (*BusinessRulesDataSchema, error) {
	path := "/api/v2/businessrules/schemas/{schemaId}/versions/{schemaVersion}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))
	path = strings.ReplaceAll(path, "{"+"schemaVersion"+"}", url.PathEscape(fmt.Sprint(schemaVersion)))

	query := url.Values{}
	var out *BusinessRulesDataSchema
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetBusinessrulesSchemaVersionsOptions struct {
	Before   *string
	After    *string
	PageSize *string
}

// GetBusinessrulesSchemaVersions: List schema versions
func GetBusinessrulesSchemaVersions(
	ctx context.Context,
	c *client.Client,
	schemaId string,
	opts *GetBusinessrulesSchemaVersionsOptions,
) (*BusinessRulesDataSchemaListing, error) {
	path := "/api/v2/businessrules/schemas/{schemaId}/versions"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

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
	}
	var out *BusinessRulesDataSchemaListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetBusinessrulesSchemas: Get a list of schemas.
func GetBusinessrulesSchemas(
	ctx context.Context,
	c *client.Client,
) (*BusinessRulesDataSchemaListing, error) {
	path := "/api/v2/businessrules/schemas"

	query := url.Values{}
	var out *BusinessRulesDataSchemaListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetBusinessrulesSchemasCoretype: Get a specific named core type.
func GetBusinessrulesSchemasCoretype(
	ctx context.Context,
	c *client.Client,
	coreTypeName string,
) (*Coretype, error) {
	path := "/api/v2/businessrules/schemas/coretypes/{coreTypeName}"
	path = strings.ReplaceAll(path, "{"+"coreTypeName"+"}", url.PathEscape(fmt.Sprint(coreTypeName)))

	query := url.Values{}
	var out *Coretype
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetBusinessrulesSchemasCoretypes: Get the core types from which all schemas are built.
func GetBusinessrulesSchemasCoretypes(
	ctx context.Context,
	c *client.Client,
) (*CoretypeListing, error) {
	path := "/api/v2/businessrules/schemas/coretypes"

	query := url.Values{}
	var out *CoretypeListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchBusinessrulesDecisiontable: Update a decision table
//
// Required permissions depend on table content: if the table or row contains queue references, routing:queue:view is required in each queue's division. Future platform objects will require their associated permissions in the relevant divisions when the table or row contains references to them.
func PatchBusinessrulesDecisiontable(
	ctx context.Context,
	c *client.Client,
	tableId string,
	body *UpdateDecisionTableRequest,
) (*DecisionTable, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))

	query := url.Values{}
	var out *DecisionTable
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchBusinessrulesDecisiontableImport: Update decision table row import job
//
// Cancels an in-progress import job by supplying a status of Cancelled. Cancellation is idempotent: cancelling a job that is already Cancelled returns 200 with the cancelled job. Cancelling a job that is still Uploading or Processing returns 200. A job that has already finished (Complete or Failed) can no longer be cancelled.
func PatchBusinessrulesDecisiontableImport(
	ctx context.Context,
	c *client.Client,
	tableId string,
	importJobId string,
	body *UpdateDecisionTableImportJobRequest,
) (*DecisionTableImportJob, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/imports/{importJobId}"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"importJobId"+"}", url.PathEscape(fmt.Sprint(importJobId)))

	query := url.Values{}
	var out *DecisionTableImportJob
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchBusinessrulesDecisiontableVersion: Update a decision table version
func PatchBusinessrulesDecisiontableVersion(
	ctx context.Context,
	c *client.Client,
	tableId string,
	tableVersion int,
	body *UpdateDecisionTableVersionRequest,
) (*DecisionTableVersion, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/versions/{tableVersion}"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"tableVersion"+"}", url.PathEscape(fmt.Sprint(tableVersion)))

	query := url.Values{}
	var out *DecisionTableVersion
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostBusinessrulesDecisiontableExecute: Execute a published decision table
//
// Example request payload: {"inputs":{"schemaPropertykey1":"inputValue1","schemaPropertykey2":"inputValue2"}}
func PostBusinessrulesDecisiontableExecute(
	ctx context.Context,
	c *client.Client,
	tableId string,
	body *DecisionTableExecutionRequest,
) (*DecisionTableExecutionResponse, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/execute"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))

	query := url.Values{}
	var out *DecisionTableExecutionResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostBusinessrulesDecisiontableExports: Create an export job for a decision table version
func PostBusinessrulesDecisiontableExports(
	ctx context.Context,
	c *client.Client,
	tableId string,
	body *DecisionTableExportJobRequest,
) (*DecisionTableExportJob, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/exports"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))

	query := url.Values{}
	var out *DecisionTableExportJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostBusinessrulesDecisiontableImports: Create a decision table row import job
func PostBusinessrulesDecisiontableImports(
	ctx context.Context,
	c *client.Client,
	tableId string,
	body *CreateDecisionTableImportJobRequest,
) (*DecisionTableImportJob, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/imports"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))

	query := url.Values{}
	var out *DecisionTableImportJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostBusinessrulesDecisiontableVersionCopy: Copy a decision table version
func PostBusinessrulesDecisiontableVersionCopy(
	ctx context.Context,
	c *client.Client,
	tableId string,
	tableVersion int,
	body *CopyDecisionTableRequest,
) (*DecisionTableVersion, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/versions/{tableVersion}/copy"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"tableVersion"+"}", url.PathEscape(fmt.Sprint(tableVersion)))

	query := url.Values{}
	var out *DecisionTableVersion
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostBusinessrulesDecisiontableVersionExecute: Execute a decision table version
//
// Example request payload: {"inputs":{"schemaPropertykey1":"inputValue1","schemaPropertykey2":"inputValue2"}}
func PostBusinessrulesDecisiontableVersionExecute(
	ctx context.Context,
	c *client.Client,
	tableId string,
	tableVersion int,
	body *DecisionTableExecutionRequest,
) (*DecisionTableExecutionResponse, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/versions/{tableVersion}/execute"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"tableVersion"+"}", url.PathEscape(fmt.Sprint(tableVersion)))

	query := url.Values{}
	var out *DecisionTableExecutionResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostBusinessrulesDecisiontableVersionRollback: Re-publish a superseded decision table version as the current published version
func PostBusinessrulesDecisiontableVersionRollback(
	ctx context.Context,
	c *client.Client,
	tableId string,
	tableVersion int,
	body *RollbackDecisionTableVersionRequest,
) (*DecisionTableVersion, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/versions/{tableVersion}/rollback"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"tableVersion"+"}", url.PathEscape(fmt.Sprint(tableVersion)))

	query := url.Values{}
	var out *DecisionTableVersion
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostBusinessrulesDecisiontableVersionRows: Create a decision table row
//
// Required permissions depend on table content: if the table or row contains queue references, routing:queue:view is required in each queue's division. Future platform objects will require their associated permissions in the relevant divisions when the table or row contains references to them.
func PostBusinessrulesDecisiontableVersionRows(
	ctx context.Context,
	c *client.Client,
	tableId string,
	tableVersion int,
	body *CreateDecisionTableRowRequest,
) (*DecisionTableRow, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/versions/{tableVersion}/rows"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"tableVersion"+"}", url.PathEscape(fmt.Sprint(tableVersion)))

	query := url.Values{}
	var out *DecisionTableRow
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostBusinessrulesDecisiontableVersionRowsBulkAdd: Bulk add decision table rows
//
// Required permissions depend on table content: if the table or row contains queue references, routing:queue:view is required in each queue's division. Future platform objects will require their associated permissions in the relevant divisions when the table or row contains references to them.
func PostBusinessrulesDecisiontableVersionRowsBulkAdd(
	ctx context.Context,
	c *client.Client,
	tableId string,
	tableVersion int,
	body *BulkAddDecisionTableRowsRequest,
) (*BulkAddDecisionTableRowsResponse, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/versions/{tableVersion}/rows/bulk/add"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"tableVersion"+"}", url.PathEscape(fmt.Sprint(tableVersion)))

	query := url.Values{}
	var out *BulkAddDecisionTableRowsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostBusinessrulesDecisiontableVersionRowsBulkRemove: Bulk delete decision table rows
//
// Required permissions depend on table content: if the table or row contains queue references, routing:queue:view is required in each queue's division. Future platform objects will require their associated permissions in the relevant divisions when the table or row contains references to them.
func PostBusinessrulesDecisiontableVersionRowsBulkRemove(
	ctx context.Context,
	c *client.Client,
	tableId string,
	tableVersion int,
	body *BulkDeleteDecisionTableRowsRequest,
) error {
	path := "/api/v2/businessrules/decisiontables/{tableId}/versions/{tableVersion}/rows/bulk/remove"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"tableVersion"+"}", url.PathEscape(fmt.Sprint(tableVersion)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostBusinessrulesDecisiontableVersionRowsBulkUpdate: Bulk update decision table rows
//
// Required permissions depend on table content: if the table or row contains queue references, routing:queue:view is required in each queue's division. Future platform objects will require their associated permissions in the relevant divisions when the table or row contains references to them.
func PostBusinessrulesDecisiontableVersionRowsBulkUpdate(
	ctx context.Context,
	c *client.Client,
	tableId string,
	tableVersion int,
	body *BulkUpdateDecisionTableRowsRequest,
) (*BulkUpdateDecisionTableRowsResponse, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/versions/{tableVersion}/rows/bulk/update"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"tableVersion"+"}", url.PathEscape(fmt.Sprint(tableVersion)))

	query := url.Values{}
	var out *BulkUpdateDecisionTableRowsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostBusinessrulesDecisiontableVersionRowsSearchOptions struct {
	PageNumber *string
	PageSize   *string
}

// PostBusinessrulesDecisiontableVersionRowsSearch: Search for decision table rows
func PostBusinessrulesDecisiontableVersionRowsSearch(
	ctx context.Context,
	c *client.Client,
	tableId string,
	tableVersion int,
	body *SearchDecisionTableRowsRequest,
	opts *PostBusinessrulesDecisiontableVersionRowsSearchOptions,
) (*DecisionTableRowListing, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/versions/{tableVersion}/rows/search"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"tableVersion"+"}", url.PathEscape(fmt.Sprint(tableVersion)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", *opts.PageNumber)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
	}
	var out *DecisionTableRowListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostBusinessrulesDecisiontableVersionSnapshot: Creates a decision table version snapshot
func PostBusinessrulesDecisiontableVersionSnapshot(
	ctx context.Context,
	c *client.Client,
	tableId string,
	tableVersion int,
	body *CreateDecisionTableSnapshotRequest,
) (*DecisionTableVersion, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/versions/{tableVersion}/snapshot"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"tableVersion"+"}", url.PathEscape(fmt.Sprint(tableVersion)))

	query := url.Values{}
	var out *DecisionTableVersion
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostBusinessrulesDecisiontableVersionSync: Update the Business Rules Schema to the latest version for a given decision table version
func PostBusinessrulesDecisiontableVersionSync(
	ctx context.Context,
	c *client.Client,
	tableId string,
	tableVersion int,
) (*DecisionTableVersion, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/versions/{tableVersion}/sync"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"tableVersion"+"}", url.PathEscape(fmt.Sprint(tableVersion)))

	query := url.Values{}
	var out *DecisionTableVersion
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostBusinessrulesDecisiontableVersions: Create a new decision table version. When sourceVersion is not provided, the draft is created from the published version.
func PostBusinessrulesDecisiontableVersions(
	ctx context.Context,
	c *client.Client,
	tableId string,
	body *CreateDecisionTableVersionRequest,
) (*DecisionTableVersion, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/versions"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))

	query := url.Values{}
	var out *DecisionTableVersion
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostBusinessrulesDecisiontables: Create a decision table
//
// Required permissions depend on table content: if the table or row contains queue references, routing:queue:view is required in each queue's division. Future platform objects will require their associated permissions in the relevant divisions when the table or row contains references to them.
func PostBusinessrulesDecisiontables(
	ctx context.Context,
	c *client.Client,
	body *CreateDecisionTableRequest,
) (*DecisionTableVersion, error) {
	path := "/api/v2/businessrules/decisiontables"

	query := url.Values{}
	var out *DecisionTableVersion
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostBusinessrulesSchemas: Create a schema
func PostBusinessrulesSchemas(
	ctx context.Context,
	c *client.Client,
	body *BusinessRulesSchemaCreateRequest,
) (*BusinessRulesDataSchema, error) {
	path := "/api/v2/businessrules/schemas"

	query := url.Values{}
	var out *BusinessRulesDataSchema
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutBusinessrulesDecisiontableVersionPublish: Publish a decision table version
func PutBusinessrulesDecisiontableVersionPublish(
	ctx context.Context,
	c *client.Client,
	tableId string,
	tableVersion int,
) (*DecisionTableVersion, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/versions/{tableVersion}/publish"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"tableVersion"+"}", url.PathEscape(fmt.Sprint(tableVersion)))

	query := url.Values{}
	var out *DecisionTableVersion
	if err := c.DoJSON(ctx, "PUT", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutBusinessrulesDecisiontableVersionRow: Full update a decision table row
//
// Required permissions depend on table content: if the table or row contains queue references, routing:queue:view is required in each queue's division. Future platform objects will require their associated permissions in the relevant divisions when the table or row contains references to them.
func PutBusinessrulesDecisiontableVersionRow(
	ctx context.Context,
	c *client.Client,
	tableId string,
	tableVersion int,
	rowId string,
	body *PutDecisionTableRowRequest,
) (*DecisionTableRow, error) {
	path := "/api/v2/businessrules/decisiontables/{tableId}/versions/{tableVersion}/rows/{rowId}"
	path = strings.ReplaceAll(path, "{"+"tableId"+"}", url.PathEscape(fmt.Sprint(tableId)))
	path = strings.ReplaceAll(path, "{"+"tableVersion"+"}", url.PathEscape(fmt.Sprint(tableVersion)))
	path = strings.ReplaceAll(path, "{"+"rowId"+"}", url.PathEscape(fmt.Sprint(rowId)))

	query := url.Values{}
	var out *DecisionTableRow
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutBusinessrulesSchema: Update a schema
func PutBusinessrulesSchema(
	ctx context.Context,
	c *client.Client,
	schemaId string,
	body *BusinessRulesSchemaUpdateRequest,
) (*BusinessRulesDataSchema, error) {
	path := "/api/v2/businessrules/schemas/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *BusinessRulesDataSchema
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
