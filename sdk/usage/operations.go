package usage

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

type GetUsageAggregatesQueryJobOptions struct {
	PageSize *int
	After    *string
}

// GetUsageAggregatesQueryJob calls the GET /api/v2/usage/aggregates/query/jobs/{jobId} endpoint.
// Get the status and results of the usage query
func GetUsageAggregatesQueryJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetUsageAggregatesQueryJobOptions,
) (*OrganizationPublicApiUsageResultsResponse, error) {
	path := "/api/v2/usage/aggregates/query/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
	}
	var out *OrganizationPublicApiUsageResultsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetUsageClientClientIdAggregatesQueryJobOptions struct {
	PageSize *int
	After    *string
}

// GetUsageClientClientIdAggregatesQueryJob calls the GET /api/v2/usage/client/{clientId}/aggregates/query/jobs/{jobId} endpoint.
// Get the status and results of the usage query
func GetUsageClientClientIdAggregatesQueryJob(
	ctx context.Context,
	c *client.Client,
	clientId string,
	jobId string,
	opts *GetUsageClientClientIdAggregatesQueryJobOptions,
) (*ClientPublicApiUsageResultsResponse, error) {
	path := "/api/v2/usage/client/{clientId}/aggregates/query/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"clientId"+"}", url.PathEscape(fmt.Sprint(clientId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
	}
	var out *ClientPublicApiUsageResultsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsageQueryExecutionIdResults calls the GET /api/v2/usage/query/{executionId}/results endpoint.
// Get the results of a usage query
//
// Deprecated - use GET /api/v2/usage/aggregates/query/jobs/{jobId} instead.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetUsageQueryExecutionIdResults(
	ctx context.Context,
	c *client.Client,
	executionId string,
) (*ApiUsageQueryResult, error) {
	path := "/api/v2/usage/query/{executionId}/results"
	path = strings.ReplaceAll(path, "{"+"executionId"+"}", url.PathEscape(fmt.Sprint(executionId)))

	query := url.Values{}
	var out *ApiUsageQueryResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetUsageSimplesearchExecutionIdResultsOptions struct {
	After    *string
	PageSize *int
}

// GetUsageSimplesearchExecutionIdResults calls the GET /api/v2/usage/simplesearch/{executionId}/results endpoint.
// Get the results of a usage search. Number of records to be returned is limited to 20,000 results.
//
// Deprecated - use GET /api/v2/usage/aggregates/query/jobs/{jobId} instead.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetUsageSimplesearchExecutionIdResults(
	ctx context.Context,
	c *client.Client,
	executionId string,
	opts *GetUsageSimplesearchExecutionIdResultsOptions,
) (*ApiUsageQueryResult, error) {
	path := "/api/v2/usage/simplesearch/{executionId}/results"
	path = strings.ReplaceAll(path, "{"+"executionId"+"}", url.PathEscape(fmt.Sprint(executionId)))

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *ApiUsageQueryResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUsageAggregatesQueryJobs calls the POST /api/v2/usage/aggregates/query/jobs endpoint.
// Query your organization's public api usage.
//
// After calling this method, you will need to save the queryExecutionId from the response and use it in a call to the results endpoint to get the results
func PostUsageAggregatesQueryJobs(
	ctx context.Context,
	c *client.Client,
	body *OrganizationPublicApiUsageQueryRequest,
) (*OrganizationUsageQueryResponse, error) {
	path := "/api/v2/usage/aggregates/query/jobs"

	query := url.Values{}
	var out *OrganizationUsageQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUsageClientClientIdAggregatesQueryJobs calls the POST /api/v2/usage/client/{clientId}/aggregates/query/jobs endpoint.
// Query your client's public api usage.
//
// After calling this method, you will need to save the queryExecutionId from the response and use it in a call to the results endpoint to get the results
func PostUsageClientClientIdAggregatesQueryJobs(
	ctx context.Context,
	c *client.Client,
	clientId string,
	body *ClientPublicApiUsageQueryRequest,
) (*ClientUsageQueryResponse, error) {
	path := "/api/v2/usage/client/{clientId}/aggregates/query/jobs"
	path = strings.ReplaceAll(path, "{"+"clientId"+"}", url.PathEscape(fmt.Sprint(clientId)))

	query := url.Values{}
	var out *ClientUsageQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUsageQuery calls the POST /api/v2/usage/query endpoint.
// Query organization API Usage -
//
// Deprecated - use POST /api/v2/usage/aggregates/query/jobs instead. After calling this method, you will then need to poll for the query results based on the returned execution Id
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostUsageQuery(
	ctx context.Context,
	c *client.Client,
	body *ApiUsageOrganizationQuery,
) (*UsageExecutionResult, error) {
	path := "/api/v2/usage/query"

	query := url.Values{}
	var out *UsageExecutionResult
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUsageSimplesearch calls the POST /api/v2/usage/simplesearch endpoint.
// Search organization API Usage
//
// Deprecated - use POST /api/v2/usage/aggregates/query/jobs instead. After calling this method, you will then need to poll for the query results based on the returned execution Id. The number of records is limited to 20,000 results
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostUsageSimplesearch(
	ctx context.Context,
	c *client.Client,
	body *ApiUsageSimpleSearch,
) (*UsageExecutionResult, error) {
	path := "/api/v2/usage/simplesearch"

	query := url.Values{}
	var out *UsageExecutionResult
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
