package agentcopilot

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// GetAssistantCopilot calls the GET /api/v2/assistants/{assistantId}/copilot endpoint.
// Get copilot configuration of an assistant.
func GetAssistantCopilot(
	ctx context.Context,
	c *client.Client,
	assistantId string,
) (*Copilot, error) {
	path := "/api/v2/assistants/{assistantId}/copilot"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))

	query := url.Values{}
	var out *Copilot
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetAssistantsCopilotFeaturesupportOptions struct {
	Language *string
}

// GetAssistantsCopilotFeaturesupport calls the GET /api/v2/assistants/copilot/featuresupport endpoint.
// Get information about the support of features for all the languages or only for a certain language.
func GetAssistantsCopilotFeaturesupport(
	ctx context.Context,
	c *client.Client,
	opts *GetAssistantsCopilotFeaturesupportOptions,
) (*LanguageSupportResponse, error) {
	path := "/api/v2/assistants/copilot/featuresupport"

	query := url.Values{}
	if opts != nil {
		if opts.Language != nil {
			query.Set("language", *opts.Language)
		}
	}
	var out *LanguageSupportResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutAssistantCopilot calls the PUT /api/v2/assistants/{assistantId}/copilot endpoint.
// Update agent copilot configuration
func PutAssistantCopilot(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	body *Copilot,
) (*Copilot, error) {
	path := "/api/v2/assistants/{assistantId}/copilot"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))

	query := url.Values{}
	var out *Copilot
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
