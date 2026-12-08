package agentui

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteUsersAgentuiAgentsAutoanswerAgentIdSettings calls the DELETE /api/v2/users/agentui/agents/autoanswer/{agentId}/settings endpoint.
// Delete agent auto answer settings
func DeleteUsersAgentuiAgentsAutoanswerAgentIdSettings(
	ctx context.Context,
	c *client.Client,
	agentId string,
) error {
	path := "/api/v2/users/agentui/agents/autoanswer/{agentId}/settings"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetUsersAgentuiAgentsAutoanswerAgentIdSettings calls the GET /api/v2/users/agentui/agents/autoanswer/{agentId}/settings endpoint.
// Get agent auto answer settings
func GetUsersAgentuiAgentsAutoanswerAgentIdSettings(
	ctx context.Context,
	c *client.Client,
	agentId string,
) (*AutoAnswerSettings, error) {
	path := "/api/v2/users/agentui/agents/autoanswer/{agentId}/settings"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))

	query := url.Values{}
	var out *AutoAnswerSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchUsersAgentuiAgentsAutoanswerAgentIdSettings calls the PATCH /api/v2/users/agentui/agents/autoanswer/{agentId}/settings endpoint.
// Update agent auto answer settings
func PatchUsersAgentuiAgentsAutoanswerAgentIdSettings(
	ctx context.Context,
	c *client.Client,
	agentId string,
	body *AutoAnswerSettings,
) (*AutoAnswerSettings, error) {
	path := "/api/v2/users/agentui/agents/autoanswer/{agentId}/settings"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))

	query := url.Values{}
	var out *AutoAnswerSettings
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutUsersAgentuiAgentsAutoanswerAgentIdSettings calls the PUT /api/v2/users/agentui/agents/autoanswer/{agentId}/settings endpoint.
// Set agent auto answer settings
func PutUsersAgentuiAgentsAutoanswerAgentIdSettings(
	ctx context.Context,
	c *client.Client,
	agentId string,
	body *AutoAnswerSettings,
) (*AutoAnswerSettings, error) {
	path := "/api/v2/users/agentui/agents/autoanswer/{agentId}/settings"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))

	query := url.Values{}
	var out *AutoAnswerSettings
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
