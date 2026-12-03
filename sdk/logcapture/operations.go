package logcapture

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteDiagnosticsLogcaptureBrowserUser: Disable browser log capture for the user
func DeleteDiagnosticsLogcaptureBrowserUser(
	ctx context.Context,
	c *client.Client,
	userId string,
) error {
	path := "/api/v2/diagnostics/logcapture/browser/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetDiagnosticsLogcaptureBrowserEntriesDownloadJob: Gets status of async download execution
func GetDiagnosticsLogcaptureBrowserEntriesDownloadJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*LogCaptureDownloadExecutionResponse, error) {
	path := "/api/v2/diagnostics/logcapture/browser/entries/download/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *LogCaptureDownloadExecutionResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetDiagnosticsLogcaptureBrowserUser: Get log capture configuration for the user
func GetDiagnosticsLogcaptureBrowserUser(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*LogCaptureUserConfigurationResponse, error) {
	path := "/api/v2/diagnostics/logcapture/browser/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *LogCaptureUserConfigurationResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetDiagnosticsLogcaptureBrowserUsers: Get all log capture enabled users for an org
func GetDiagnosticsLogcaptureBrowserUsers(
	ctx context.Context,
	c *client.Client,
	includeExpired bool,
) (*LogCaptureUserConfigurationListing, error) {
	path := "/api/v2/diagnostics/logcapture/browser/users"

	query := url.Values{}
	query.Set("includeExpired", fmt.Sprint(includeExpired))
	var out *LogCaptureUserConfigurationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostDiagnosticsLogcaptureBrowserEntriesDownloadJobs: Creates an async download execution
func PostDiagnosticsLogcaptureBrowserEntriesDownloadJobs(
	ctx context.Context,
	c *client.Client,
	body *LogCaptureQueryRequest,
) (*LogCaptureDownloadExecutionResponse, error) {
	path := "/api/v2/diagnostics/logcapture/browser/entries/download/jobs"

	query := url.Values{}
	var out *LogCaptureDownloadExecutionResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostDiagnosticsLogcaptureBrowserEntriesQuery: Query collected log entries. It returns a limited amount of records, to get all records use download endpoint.
func PostDiagnosticsLogcaptureBrowserEntriesQuery(
	ctx context.Context,
	c *client.Client,
	after string,
	pageSize string,
	body *LogCaptureQueryRequest,
) (*LogCaptureQueryResponse, error) {
	path := "/api/v2/diagnostics/logcapture/browser/entries/query"

	query := url.Values{}
	if after != "" {
		query.Set("after", after)
	}
	if pageSize != "" {
		query.Set("pageSize", pageSize)
	}
	var out *LogCaptureQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostDiagnosticsLogcaptureBrowserUser: Enable log capture for a user or update expiration
func PostDiagnosticsLogcaptureBrowserUser(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *LogCaptureUserConfiguration,
) (*LogCaptureUserConfiguration, error) {
	path := "/api/v2/diagnostics/logcapture/browser/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *LogCaptureUserConfiguration
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
