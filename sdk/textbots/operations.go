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

// GetTextbotsBotsSearch: Find bots using the currently configured friendly name or ID.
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

// PostTextbotsBotflowsSessionTurns: Issue a bot flow turn event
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

// PostTextbotsBotflowsSessions: Create an execution instance of a bot flow definition.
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

// PostTextbotsBotsExecute: Send an intent to a bot to start a dialog/interact with it via text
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
