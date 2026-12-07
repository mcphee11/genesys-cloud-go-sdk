package operationalevents

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// GetUsageEventsDefinition: Get an operational event definition by its id
func GetUsageEventsDefinition(
	ctx context.Context,
	c *client.Client,
	eventDefinitionId string,
) (*EventDefinition, error) {
	path := "/api/v2/usage/events/definitions/{eventDefinitionId}"
	path = strings.ReplaceAll(path, "{"+"eventDefinitionId"+"}", url.PathEscape(fmt.Sprint(eventDefinitionId)))

	query := url.Values{}
	var out *EventDefinition
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsageEventsDefinitions: Get all operational event definitions
func GetUsageEventsDefinitions(
	ctx context.Context,
	c *client.Client,
) (*EventDefinitionListing, error) {
	path := "/api/v2/usage/events/definitions"

	query := url.Values{}
	var out *EventDefinitionListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUsageEventsAggregatesQuery: Get aggregates for operational events in a timeframe.
func PostUsageEventsAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *EventAggregatesQueryRequest,
) (*EventAggregatesResponse, error) {
	path := "/api/v2/usage/events/aggregates/query"

	query := url.Values{}
	var out *EventAggregatesResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostUsageEventsQueryOptions struct {
	Before   *string
	After    *string
	PageSize *string
}

// PostUsageEventsQuery: Query operational events in a timeframe.
func PostUsageEventsQuery(
	ctx context.Context,
	c *client.Client,
	body *EventQueryRequest,
	opts *PostUsageEventsQueryOptions,
) (*EventQueryResponse, error) {
	path := "/api/v2/usage/events/query"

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
	var out *EventQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
