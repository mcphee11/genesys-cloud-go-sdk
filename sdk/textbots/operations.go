package textbots

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

type GetTextbotsBotsSearchOptions struct {
	BotType             []string
	BotName             *string
	BotId               []string
	VirtualAgentEnabled *bool
	PageSize            *int
}

// GetTextbotsBotsSearch calls the GET /api/v2/textbots/bots/search endpoint.
// Find bots using the currently configured friendly name or ID.
//
// The name does allow case-insensitive partial string matches or by IDs (up to 50), but not both at the same time. Optionally you can limit the scope of the search by providing one or more bot types.  You can specify the maximum results to return, up to a limit of 100
func GetTextbotsBotsSearch(
	ctx context.Context,
	c *client.Client,
	opts *GetTextbotsBotsSearchOptions,
) (*BotSearchResponseEntityListing, error) {
	path := "/api/v2/textbots/bots/search"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.BotType {
			if v != "" {
				query.Add("botType", v)
			}
		}
		if opts.BotName != nil {
			query.Set("botName", *opts.BotName)
		}
		for _, v := range opts.BotId {
			if v != "" {
				query.Add("botId", v)
			}
		}
		if opts.VirtualAgentEnabled != nil {
			query.Set("virtualAgentEnabled", fmt.Sprint(*opts.VirtualAgentEnabled))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *BotSearchResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTextbotsBotflowsSessionTurns calls the POST /api/v2/textbots/botflows/sessions/{sessionId}/turns endpoint.
// Issue a bot flow turn event
//
// Send a turn event to an executing bot flow and produce the next action to take.
func PostTextbotsBotflowsSessionTurns(
	ctx context.Context,
	c *client.Client,
	sessionId string,
	body *TextBotFlowTurnRequest,
) (*TextBotFlowTurnResponse, error) {
	path := "/api/v2/textbots/botflows/sessions/{sessionId}/turns"
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))

	query := url.Values{}
	var out *TextBotFlowTurnResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTextbotsBotflowsSessions calls the POST /api/v2/textbots/botflows/sessions endpoint.
// Create an execution instance of a bot flow definition.
//
// The launch is asynchronous; use the returned instance ID to post turns to it using 'POST /api/v2/textbots/botflows/sessions/{sessionId}/turns'.
func PostTextbotsBotflowsSessions(
	ctx context.Context,
	c *client.Client,
	body *TextBotFlowLaunchRequest,
) (*TextBotFlowLaunchResponse, error) {
	path := "/api/v2/textbots/botflows/sessions"

	query := url.Values{}
	var out *TextBotFlowLaunchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTextbotsBotsExecute calls the POST /api/v2/textbots/bots/execute endpoint.
// Send an intent to a bot to start a dialog/interact with it via text
//
// This will either start a bot with the given id or relay a communication to an existing bot session.
func PostTextbotsBotsExecute(
	ctx context.Context,
	c *client.Client,
	body *PostTextRequest,
) (*PostTextResponse, error) {
	path := "/api/v2/textbots/bots/execute"

	query := url.Values{}
	var out *PostTextResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
