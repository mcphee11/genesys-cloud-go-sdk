package audit

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// GetAuditsQueryRealtimeServicemapping calls the GET /api/v2/audits/query/realtime/servicemapping endpoint.
// Get service mapping information used in realtime audits.
func GetAuditsQueryRealtimeServicemapping(
	ctx context.Context,
	c *client.Client,
) (*AuditQueryServiceMapping, error) {
	path := "/api/v2/audits/query/realtime/servicemapping"

	query := url.Values{}
	var out *AuditQueryServiceMapping
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuditsQueryServicemapping calls the GET /api/v2/audits/query/servicemapping endpoint.
// Get service mapping information used in audits.
func GetAuditsQueryServicemapping(
	ctx context.Context,
	c *client.Client,
) (*AuditQueryServiceMapping, error) {
	path := "/api/v2/audits/query/servicemapping"

	query := url.Values{}
	var out *AuditQueryServiceMapping
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuditsQueryTransactionId calls the GET /api/v2/audits/query/{transactionId} endpoint.
// Get status of audit query execution
func GetAuditsQueryTransactionId(
	ctx context.Context,
	c *client.Client,
	transactionId string,
) (*AuditQueryExecutionStatusResponse, error) {
	path := "/api/v2/audits/query/{transactionId}"
	path = strings.ReplaceAll(path, "{"+"transactionId"+"}", url.PathEscape(fmt.Sprint(transactionId)))

	query := url.Values{}
	var out *AuditQueryExecutionStatusResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetAuditsQueryTransactionIdResultsOptions struct {
	Cursor        *string
	PageSize      *int
	Expand        []string
	AllowRedirect *bool
}

// GetAuditsQueryTransactionIdResults calls the GET /api/v2/audits/query/{transactionId}/results endpoint.
// Get results of audit query
func GetAuditsQueryTransactionIdResults(
	ctx context.Context,
	c *client.Client,
	transactionId string,
	opts *GetAuditsQueryTransactionIdResultsOptions,
) (*AuditQueryExecutionResultsResponse, error) {
	path := "/api/v2/audits/query/{transactionId}/results"
	path = strings.ReplaceAll(path, "{"+"transactionId"+"}", url.PathEscape(fmt.Sprint(transactionId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.AllowRedirect != nil {
			query.Set("allowRedirect", fmt.Sprint(*opts.AllowRedirect))
		}
	}
	var out *AuditQueryExecutionResultsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAuditsQuery calls the POST /api/v2/audits/query endpoint.
// Create audit query execution
//
// Use /api/v2/audits/query/servicemapping endpoint for a list of valid values
func PostAuditsQuery(
	ctx context.Context,
	c *client.Client,
	body *AuditQueryRequest,
) (*AuditQueryExecutionStatusResponse, error) {
	path := "/api/v2/audits/query"

	query := url.Values{}
	var out *AuditQueryExecutionStatusResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostAuditsQueryRealtimeOptions struct {
	Expand []string
}

// PostAuditsQueryRealtime calls the POST /api/v2/audits/query/realtime endpoint.
// This endpoint will only retrieve 14 days worth of audits for certain services. Please use /query to get a full list and older audits.
//
// Use /api/v2/audits/query/realtime/servicemapping endpoint for a list of valid values
func PostAuditsQueryRealtime(
	ctx context.Context,
	c *client.Client,
	body *AuditRealtimeQueryRequest,
	opts *PostAuditsQueryRealtimeOptions,
) (*AuditRealtimeQueryResultsResponse, error) {
	path := "/api/v2/audits/query/realtime"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *AuditRealtimeQueryResultsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostAuditsQueryRealtimeRelatedOptions struct {
	Expand []string
}

// PostAuditsQueryRealtimeRelated calls the POST /api/v2/audits/query/realtime/related endpoint.
// Often a single action results in multiple audits. The endpoint retrieves all audits created by the same action as the given audit id.
func PostAuditsQueryRealtimeRelated(
	ctx context.Context,
	c *client.Client,
	body *AuditRealtimeRelatedRequest,
	opts *PostAuditsQueryRealtimeRelatedOptions,
) (*AuditRealtimeRelatedResultsResponse, error) {
	path := "/api/v2/audits/query/realtime/related"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *AuditRealtimeRelatedResultsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
