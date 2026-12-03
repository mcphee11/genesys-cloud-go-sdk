package scripts

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// GetScript: Get a script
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

// GetScriptPage: Get a page
func GetScriptPage(
	ctx context.Context,
	c *client.Client,
	scriptId string,
	pageId string,
	scriptDataVersion string,
) (*Page, error) {
	path := "/api/v2/scripts/{scriptId}/pages/{pageId}"
	path = strings.ReplaceAll(path, "{"+"scriptId"+"}", url.PathEscape(fmt.Sprint(scriptId)))
	path = strings.ReplaceAll(path, "{"+"pageId"+"}", url.PathEscape(fmt.Sprint(pageId)))

	query := url.Values{}
	if scriptDataVersion != "" {
		query.Set("scriptDataVersion", scriptDataVersion)
	}
	var out *Page
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScriptPages: Get the list of pages
func GetScriptPages(
	ctx context.Context,
	c *client.Client,
	scriptId string,
	scriptDataVersion string,
) ([]*Page, error) {
	path := "/api/v2/scripts/{scriptId}/pages"
	path = strings.ReplaceAll(path, "{"+"scriptId"+"}", url.PathEscape(fmt.Sprint(scriptId)))

	query := url.Values{}
	if scriptDataVersion != "" {
		query.Set("scriptDataVersion", scriptDataVersion)
	}
	var out []*Page
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScripts: Get the list of scripts
func GetScripts(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	expand string,
	name string,
	feature string,
	flowId string,
	sortBy string,
	sortOrder string,
	scriptDataVersion string,
	divisionIds string,
) (*ScriptEntityListing, error) {
	path := "/api/v2/scripts"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if expand != "" {
		query.Set("expand", expand)
	}
	if name != "" {
		query.Set("name", name)
	}
	if feature != "" {
		query.Set("feature", feature)
	}
	if flowId != "" {
		query.Set("flowId", flowId)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if scriptDataVersion != "" {
		query.Set("scriptDataVersion", scriptDataVersion)
	}
	if divisionIds != "" {
		query.Set("divisionIds", divisionIds)
	}
	var out *ScriptEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScriptsDivisionviews: Get the metadata for a list of scripts
func GetScriptsDivisionviews(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	expand string,
	name string,
	feature string,
	flowId string,
	sortBy string,
	sortOrder string,
	scriptDataVersion string,
	divisionIds string,
) (*ScriptEntityListing, error) {
	path := "/api/v2/scripts/divisionviews"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if expand != "" {
		query.Set("expand", expand)
	}
	if name != "" {
		query.Set("name", name)
	}
	if feature != "" {
		query.Set("feature", feature)
	}
	if flowId != "" {
		query.Set("flowId", flowId)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if scriptDataVersion != "" {
		query.Set("scriptDataVersion", scriptDataVersion)
	}
	if divisionIds != "" {
		query.Set("divisionIds", divisionIds)
	}
	var out *ScriptEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScriptsPublished: Get the published scripts.
func GetScriptsPublished(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	expand string,
	name string,
	feature string,
	flowId string,
	scriptDataVersion string,
	divisionIds string,
) (*ScriptEntityListing, error) {
	path := "/api/v2/scripts/published"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if expand != "" {
		query.Set("expand", expand)
	}
	if name != "" {
		query.Set("name", name)
	}
	if feature != "" {
		query.Set("feature", feature)
	}
	if flowId != "" {
		query.Set("flowId", flowId)
	}
	if scriptDataVersion != "" {
		query.Set("scriptDataVersion", scriptDataVersion)
	}
	if divisionIds != "" {
		query.Set("divisionIds", divisionIds)
	}
	var out *ScriptEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScriptsPublishedDivisionviewVariables: Get the published variables
func GetScriptsPublishedDivisionviewVariables(
	ctx context.Context,
	c *client.Client,
	scriptId string,
	input string,
	output string,
	pType string,
	scriptDataVersion string,
) (map[string]any, error) {
	path := "/api/v2/scripts/published/divisionviews/{scriptId}/variables"
	path = strings.ReplaceAll(path, "{"+"scriptId"+"}", url.PathEscape(fmt.Sprint(scriptId)))

	query := url.Values{}
	if input != "" {
		query.Set("input", input)
	}
	if output != "" {
		query.Set("output", output)
	}
	if pType != "" {
		query.Set("type", pType)
	}
	if scriptDataVersion != "" {
		query.Set("scriptDataVersion", scriptDataVersion)
	}
	var out map[string]any
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScriptsPublishedDivisionviews: Get the published scripts metadata.
func GetScriptsPublishedDivisionviews(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	expand string,
	name string,
	feature string,
	flowId string,
	scriptDataVersion string,
	divisionIds string,
) (*ScriptEntityListing, error) {
	path := "/api/v2/scripts/published/divisionviews"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if expand != "" {
		query.Set("expand", expand)
	}
	if name != "" {
		query.Set("name", name)
	}
	if feature != "" {
		query.Set("feature", feature)
	}
	if flowId != "" {
		query.Set("flowId", flowId)
	}
	if scriptDataVersion != "" {
		query.Set("scriptDataVersion", scriptDataVersion)
	}
	if divisionIds != "" {
		query.Set("divisionIds", divisionIds)
	}
	var out *ScriptEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScriptsPublishedScriptId: Get the published script.
func GetScriptsPublishedScriptId(
	ctx context.Context,
	c *client.Client,
	scriptId string,
	scriptDataVersion string,
) (*Script, error) {
	path := "/api/v2/scripts/published/{scriptId}"
	path = strings.ReplaceAll(path, "{"+"scriptId"+"}", url.PathEscape(fmt.Sprint(scriptId)))

	query := url.Values{}
	if scriptDataVersion != "" {
		query.Set("scriptDataVersion", scriptDataVersion)
	}
	var out *Script
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScriptsPublishedScriptIdPage: Get the published page.
func GetScriptsPublishedScriptIdPage(
	ctx context.Context,
	c *client.Client,
	scriptId string,
	pageId string,
	scriptDataVersion string,
) (*Page, error) {
	path := "/api/v2/scripts/published/{scriptId}/pages/{pageId}"
	path = strings.ReplaceAll(path, "{"+"scriptId"+"}", url.PathEscape(fmt.Sprint(scriptId)))
	path = strings.ReplaceAll(path, "{"+"pageId"+"}", url.PathEscape(fmt.Sprint(pageId)))

	query := url.Values{}
	if scriptDataVersion != "" {
		query.Set("scriptDataVersion", scriptDataVersion)
	}
	var out *Page
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScriptsPublishedScriptIdPages: Get the list of published pages
func GetScriptsPublishedScriptIdPages(
	ctx context.Context,
	c *client.Client,
	scriptId string,
	scriptDataVersion string,
) ([]*Page, error) {
	path := "/api/v2/scripts/published/{scriptId}/pages"
	path = strings.ReplaceAll(path, "{"+"scriptId"+"}", url.PathEscape(fmt.Sprint(scriptId)))

	query := url.Values{}
	if scriptDataVersion != "" {
		query.Set("scriptDataVersion", scriptDataVersion)
	}
	var out []*Page
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScriptsPublishedScriptIdVariables: Get the published variables
func GetScriptsPublishedScriptIdVariables(
	ctx context.Context,
	c *client.Client,
	scriptId string,
	input string,
	output string,
	pType string,
	scriptDataVersion string,
) (map[string]any, error) {
	path := "/api/v2/scripts/published/{scriptId}/variables"
	path = strings.ReplaceAll(path, "{"+"scriptId"+"}", url.PathEscape(fmt.Sprint(scriptId)))

	query := url.Values{}
	if input != "" {
		query.Set("input", input)
	}
	if output != "" {
		query.Set("output", output)
	}
	if pType != "" {
		query.Set("type", pType)
	}
	if scriptDataVersion != "" {
		query.Set("scriptDataVersion", scriptDataVersion)
	}
	var out map[string]any
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScriptsUploadStatus: Get the upload status of an imported script
func GetScriptsUploadStatus(
	ctx context.Context,
	c *client.Client,
	uploadId string,
	longPoll bool,
) (*ImportScriptStatusResponse, error) {
	path := "/api/v2/scripts/uploads/{uploadId}/status"
	path = strings.ReplaceAll(path, "{"+"uploadId"+"}", url.PathEscape(fmt.Sprint(uploadId)))

	query := url.Values{}
	query.Set("longPoll", fmt.Sprint(longPoll))
	var out *ImportScriptStatusResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostScriptExport: Export a script via download service.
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

// PostScriptsPublished: Publish a script.
func PostScriptsPublished(
	ctx context.Context,
	c *client.Client,
	scriptDataVersion string,
	body *PublishScriptRequestData,
) (*Script, error) {
	path := "/api/v2/scripts/published"

	query := url.Values{}
	if scriptDataVersion != "" {
		query.Set("scriptDataVersion", scriptDataVersion)
	}
	var out *Script
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
