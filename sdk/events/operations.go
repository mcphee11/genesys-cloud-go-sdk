package events

import (
	"context"
	"net/url"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// PostEventsConversations calls the POST /api/v2/events/conversations endpoint.
// Publish Conversation Batch Events
func PostEventsConversations(
	ctx context.Context,
	c *client.Client,
	body *BatchConversationEventRequest,
) (*BatchEventResponse, error) {
	path := "/api/v2/events/conversations"

	query := url.Values{}
	var out *BatchEventResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostEventsRoutingCustomkpiattributions calls the POST /api/v2/events/routing/customkpiattributions endpoint.
// Publish Predictive Routing Custom Kpi Attribution Batch Events
func PostEventsRoutingCustomkpiattributions(
	ctx context.Context,
	c *client.Client,
	body *BatchPredictiveRoutingCustomKpiAttributionEventRequest,
) (*BatchEventResponse, error) {
	path := "/api/v2/events/routing/customkpiattributions"

	query := url.Values{}
	var out *BatchEventResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostEventsUsersPresence calls the POST /api/v2/events/users/presence endpoint.
// Publish User Presence Status Batch Events
func PostEventsUsersPresence(
	ctx context.Context,
	c *client.Client,
	body *BatchUserPresenceEventRequest,
) (*BatchEventResponse, error) {
	path := "/api/v2/events/users/presence"

	query := url.Values{}
	var out *BatchEventResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostEventsUsersRoutingstatus calls the POST /api/v2/events/users/routingstatus endpoint.
// Publish Agent Routing Status Batch Events
func PostEventsUsersRoutingstatus(
	ctx context.Context,
	c *client.Client,
	body *BatchUserRoutingStatusEventRequest,
) (*BatchEventResponse, error) {
	path := "/api/v2/events/users/routingstatus"

	query := url.Values{}
	var out *BatchEventResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
