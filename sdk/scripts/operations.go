package scripts

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// GetScript calls the GET /api/v2/scripts/{scriptId} endpoint.
// Get a script
func GetScript(
	ctx context.Context,
	c *client.Client,
	scriptId string,
) (*Script, error) {
	path := "/api/v2/scripts/{scriptId}"
	path = strings.ReplaceAll(path, "{"+"scriptId"+"}", url.PathEscape(fmt.Sprint(scriptId)))

	query := url.Values{}
	var out *Script
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetScriptPageOptions struct {
	ScriptDataVersion *string
}

// GetScriptPage calls the GET /api/v2/scripts/{scriptId}/pages/{pageId} endpoint.
// Get a page
func GetScriptPage(
	ctx context.Context,
	c *client.Client,
	scriptId string,
	pageId string,
	opts *GetScriptPageOptions,
) (*Page, error) {
	path := "/api/v2/scripts/{scriptId}/pages/{pageId}"
	path = strings.ReplaceAll(path, "{"+"scriptId"+"}", url.PathEscape(fmt.Sprint(scriptId)))
	path = strings.ReplaceAll(path, "{"+"pageId"+"}", url.PathEscape(fmt.Sprint(pageId)))

	query := url.Values{}
	if opts != nil {
		if opts.ScriptDataVersion != nil {
			query.Set("scriptDataVersion", *opts.ScriptDataVersion)
		}
	}
	var out *Page
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetScriptPagesOptions struct {
	ScriptDataVersion *string
}

// GetScriptPages calls the GET /api/v2/scripts/{scriptId}/pages endpoint.
// Get the list of pages
func GetScriptPages(
	ctx context.Context,
	c *client.Client,
	scriptId string,
	opts *GetScriptPagesOptions,
) ([]*Page, error) {
	path := "/api/v2/scripts/{scriptId}/pages"
	path = strings.ReplaceAll(path, "{"+"scriptId"+"}", url.PathEscape(fmt.Sprint(scriptId)))

	query := url.Values{}
	if opts != nil {
		if opts.ScriptDataVersion != nil {
			query.Set("scriptDataVersion", *opts.ScriptDataVersion)
		}
	}
	var out []*Page
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetScriptsOptions struct {
	PageSize          *int
	PageNumber        *int
	Expand            *string
	Name              *string
	Feature           *string
	FlowId            *string
	SortBy            *string
	SortOrder         *string
	ScriptDataVersion *string
	DivisionIds       *string
}

// GetScripts calls the GET /api/v2/scripts endpoint.
// Get the list of scripts
func GetScripts(
	ctx context.Context,
	c *client.Client,
	opts *GetScriptsOptions,
) (*ScriptEntityListing, error) {
	path := "/api/v2/scripts"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.Feature != nil {
			query.Set("feature", *opts.Feature)
		}
		if opts.FlowId != nil {
			query.Set("flowId", *opts.FlowId)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.ScriptDataVersion != nil {
			query.Set("scriptDataVersion", *opts.ScriptDataVersion)
		}
		if opts.DivisionIds != nil {
			query.Set("divisionIds", *opts.DivisionIds)
		}
	}
	var out *ScriptEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScriptsAllPages fetches all pages from GetScripts and concatenates Entities into a single *ScriptEntityListing.
func GetScriptsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetScriptsOptions,
) (*ScriptEntityListing, error) {
	var reqOpts GetScriptsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetScripts(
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

		nextPage, err := GetScripts(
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

type GetScriptsDivisionviewsOptions struct {
	PageSize          *int
	PageNumber        *int
	Expand            *string
	Name              *string
	Feature           *string
	FlowId            *string
	SortBy            *string
	SortOrder         *string
	ScriptDataVersion *string
	DivisionIds       *string
}

// GetScriptsDivisionviews calls the GET /api/v2/scripts/divisionviews endpoint.
// Get the metadata for a list of scripts
func GetScriptsDivisionviews(
	ctx context.Context,
	c *client.Client,
	opts *GetScriptsDivisionviewsOptions,
) (*ScriptEntityListing, error) {
	path := "/api/v2/scripts/divisionviews"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.Feature != nil {
			query.Set("feature", *opts.Feature)
		}
		if opts.FlowId != nil {
			query.Set("flowId", *opts.FlowId)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.ScriptDataVersion != nil {
			query.Set("scriptDataVersion", *opts.ScriptDataVersion)
		}
		if opts.DivisionIds != nil {
			query.Set("divisionIds", *opts.DivisionIds)
		}
	}
	var out *ScriptEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScriptsDivisionviewsAllPages fetches all pages from GetScriptsDivisionviews and concatenates Entities into a single *ScriptEntityListing.
func GetScriptsDivisionviewsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetScriptsDivisionviewsOptions,
) (*ScriptEntityListing, error) {
	var reqOpts GetScriptsDivisionviewsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetScriptsDivisionviews(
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

		nextPage, err := GetScriptsDivisionviews(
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

type GetScriptsPublishedOptions struct {
	PageSize          *int
	PageNumber        *int
	Expand            *string
	Name              *string
	Feature           *string
	FlowId            *string
	ScriptDataVersion *string
	DivisionIds       *string
}

// GetScriptsPublished calls the GET /api/v2/scripts/published endpoint.
// Get the published scripts.
func GetScriptsPublished(
	ctx context.Context,
	c *client.Client,
	opts *GetScriptsPublishedOptions,
) (*ScriptEntityListing, error) {
	path := "/api/v2/scripts/published"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.Feature != nil {
			query.Set("feature", *opts.Feature)
		}
		if opts.FlowId != nil {
			query.Set("flowId", *opts.FlowId)
		}
		if opts.ScriptDataVersion != nil {
			query.Set("scriptDataVersion", *opts.ScriptDataVersion)
		}
		if opts.DivisionIds != nil {
			query.Set("divisionIds", *opts.DivisionIds)
		}
	}
	var out *ScriptEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScriptsPublishedAllPages fetches all pages from GetScriptsPublished and concatenates Entities into a single *ScriptEntityListing.
func GetScriptsPublishedAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetScriptsPublishedOptions,
) (*ScriptEntityListing, error) {
	var reqOpts GetScriptsPublishedOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetScriptsPublished(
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

		nextPage, err := GetScriptsPublished(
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

type GetScriptsPublishedDivisionviewVariablesOptions struct {
	Input             *string
	Output            *string
	Type              *string
	ScriptDataVersion *string
}

// GetScriptsPublishedDivisionviewVariables calls the GET /api/v2/scripts/published/divisionviews/{scriptId}/variables endpoint.
// Get the published variables
func GetScriptsPublishedDivisionviewVariables(
	ctx context.Context,
	c *client.Client,
	scriptId string,
	opts *GetScriptsPublishedDivisionviewVariablesOptions,
) (map[string]any, error) {
	path := "/api/v2/scripts/published/divisionviews/{scriptId}/variables"
	path = strings.ReplaceAll(path, "{"+"scriptId"+"}", url.PathEscape(fmt.Sprint(scriptId)))

	query := url.Values{}
	if opts != nil {
		if opts.Input != nil {
			query.Set("input", *opts.Input)
		}
		if opts.Output != nil {
			query.Set("output", *opts.Output)
		}
		if opts.Type != nil {
			query.Set("type", *opts.Type)
		}
		if opts.ScriptDataVersion != nil {
			query.Set("scriptDataVersion", *opts.ScriptDataVersion)
		}
	}
	var out map[string]any
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetScriptsPublishedDivisionviewsOptions struct {
	PageSize          *int
	PageNumber        *int
	Expand            *string
	Name              *string
	Feature           *string
	FlowId            *string
	ScriptDataVersion *string
	DivisionIds       *string
}

// GetScriptsPublishedDivisionviews calls the GET /api/v2/scripts/published/divisionviews endpoint.
// Get the published scripts metadata.
func GetScriptsPublishedDivisionviews(
	ctx context.Context,
	c *client.Client,
	opts *GetScriptsPublishedDivisionviewsOptions,
) (*ScriptEntityListing, error) {
	path := "/api/v2/scripts/published/divisionviews"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.Feature != nil {
			query.Set("feature", *opts.Feature)
		}
		if opts.FlowId != nil {
			query.Set("flowId", *opts.FlowId)
		}
		if opts.ScriptDataVersion != nil {
			query.Set("scriptDataVersion", *opts.ScriptDataVersion)
		}
		if opts.DivisionIds != nil {
			query.Set("divisionIds", *opts.DivisionIds)
		}
	}
	var out *ScriptEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScriptsPublishedDivisionviewsAllPages fetches all pages from GetScriptsPublishedDivisionviews and concatenates Entities into a single *ScriptEntityListing.
func GetScriptsPublishedDivisionviewsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetScriptsPublishedDivisionviewsOptions,
) (*ScriptEntityListing, error) {
	var reqOpts GetScriptsPublishedDivisionviewsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetScriptsPublishedDivisionviews(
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

		nextPage, err := GetScriptsPublishedDivisionviews(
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

type GetScriptsPublishedScriptIdOptions struct {
	ScriptDataVersion *string
}

// GetScriptsPublishedScriptId calls the GET /api/v2/scripts/published/{scriptId} endpoint.
// Get the published script.
func GetScriptsPublishedScriptId(
	ctx context.Context,
	c *client.Client,
	scriptId string,
	opts *GetScriptsPublishedScriptIdOptions,
) (*Script, error) {
	path := "/api/v2/scripts/published/{scriptId}"
	path = strings.ReplaceAll(path, "{"+"scriptId"+"}", url.PathEscape(fmt.Sprint(scriptId)))

	query := url.Values{}
	if opts != nil {
		if opts.ScriptDataVersion != nil {
			query.Set("scriptDataVersion", *opts.ScriptDataVersion)
		}
	}
	var out *Script
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetScriptsPublishedScriptIdPageOptions struct {
	ScriptDataVersion *string
}

// GetScriptsPublishedScriptIdPage calls the GET /api/v2/scripts/published/{scriptId}/pages/{pageId} endpoint.
// Get the published page.
func GetScriptsPublishedScriptIdPage(
	ctx context.Context,
	c *client.Client,
	scriptId string,
	pageId string,
	opts *GetScriptsPublishedScriptIdPageOptions,
) (*Page, error) {
	path := "/api/v2/scripts/published/{scriptId}/pages/{pageId}"
	path = strings.ReplaceAll(path, "{"+"scriptId"+"}", url.PathEscape(fmt.Sprint(scriptId)))
	path = strings.ReplaceAll(path, "{"+"pageId"+"}", url.PathEscape(fmt.Sprint(pageId)))

	query := url.Values{}
	if opts != nil {
		if opts.ScriptDataVersion != nil {
			query.Set("scriptDataVersion", *opts.ScriptDataVersion)
		}
	}
	var out *Page
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetScriptsPublishedScriptIdPagesOptions struct {
	ScriptDataVersion *string
}

// GetScriptsPublishedScriptIdPages calls the GET /api/v2/scripts/published/{scriptId}/pages endpoint.
// Get the list of published pages
func GetScriptsPublishedScriptIdPages(
	ctx context.Context,
	c *client.Client,
	scriptId string,
	opts *GetScriptsPublishedScriptIdPagesOptions,
) ([]*Page, error) {
	path := "/api/v2/scripts/published/{scriptId}/pages"
	path = strings.ReplaceAll(path, "{"+"scriptId"+"}", url.PathEscape(fmt.Sprint(scriptId)))

	query := url.Values{}
	if opts != nil {
		if opts.ScriptDataVersion != nil {
			query.Set("scriptDataVersion", *opts.ScriptDataVersion)
		}
	}
	var out []*Page
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetScriptsPublishedScriptIdVariablesOptions struct {
	Input             *string
	Output            *string
	Type              *string
	ScriptDataVersion *string
}

// GetScriptsPublishedScriptIdVariables calls the GET /api/v2/scripts/published/{scriptId}/variables endpoint.
// Get the published variables
func GetScriptsPublishedScriptIdVariables(
	ctx context.Context,
	c *client.Client,
	scriptId string,
	opts *GetScriptsPublishedScriptIdVariablesOptions,
) (map[string]any, error) {
	path := "/api/v2/scripts/published/{scriptId}/variables"
	path = strings.ReplaceAll(path, "{"+"scriptId"+"}", url.PathEscape(fmt.Sprint(scriptId)))

	query := url.Values{}
	if opts != nil {
		if opts.Input != nil {
			query.Set("input", *opts.Input)
		}
		if opts.Output != nil {
			query.Set("output", *opts.Output)
		}
		if opts.Type != nil {
			query.Set("type", *opts.Type)
		}
		if opts.ScriptDataVersion != nil {
			query.Set("scriptDataVersion", *opts.ScriptDataVersion)
		}
	}
	var out map[string]any
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetScriptsUploadStatusOptions struct {
	LongPoll *bool
}

// GetScriptsUploadStatus calls the GET /api/v2/scripts/uploads/{uploadId}/status endpoint.
// Get the upload status of an imported script
func GetScriptsUploadStatus(
	ctx context.Context,
	c *client.Client,
	uploadId string,
	opts *GetScriptsUploadStatusOptions,
) (*ImportScriptStatusResponse, error) {
	path := "/api/v2/scripts/uploads/{uploadId}/status"
	path = strings.ReplaceAll(path, "{"+"uploadId"+"}", url.PathEscape(fmt.Sprint(uploadId)))

	query := url.Values{}
	if opts != nil {
		if opts.LongPoll != nil {
			query.Set("longPoll", fmt.Sprint(*opts.LongPoll))
		}
	}
	var out *ImportScriptStatusResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostScriptExport calls the POST /api/v2/scripts/{scriptId}/export endpoint.
// Export a script via download service.
func PostScriptExport(
	ctx context.Context,
	c *client.Client,
	scriptId string,
	body *ExportScriptRequest,
) (*ExportScriptResponse, error) {
	path := "/api/v2/scripts/{scriptId}/export"
	path = strings.ReplaceAll(path, "{"+"scriptId"+"}", url.PathEscape(fmt.Sprint(scriptId)))

	query := url.Values{}
	var out *ExportScriptResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostScriptsPublishedOptions struct {
	ScriptDataVersion *string
}

// PostScriptsPublished calls the POST /api/v2/scripts/published endpoint.
// Publish a script.
func PostScriptsPublished(
	ctx context.Context,
	c *client.Client,
	body *PublishScriptRequestData,
	opts *PostScriptsPublishedOptions,
) (*Script, error) {
	path := "/api/v2/scripts/published"

	query := url.Values{}
	if opts != nil {
		if opts.ScriptDataVersion != nil {
			query.Set("scriptDataVersion", *opts.ScriptDataVersion)
		}
	}
	var out *Script
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
