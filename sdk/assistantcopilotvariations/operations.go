package assistantcopilotvariations

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteAssistantVariation: Delete assistant copilot variation by id
func DeleteAssistantVariation(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	variationId string,
) error {
	path := "/api/v2/assistants/{assistantId}/variations/{variationId}"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))
	path = strings.ReplaceAll(path, "{"+"variationId"+"}", url.PathEscape(fmt.Sprint(variationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetAssistantVariation: Get assistant copilot variation by id
func GetAssistantVariation(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	variationId string,
) (*AssistantCopilotVariation, error) {
	path := "/api/v2/assistants/{assistantId}/variations/{variationId}"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))
	path = strings.ReplaceAll(path, "{"+"variationId"+"}", url.PathEscape(fmt.Sprint(variationId)))

	query := url.Values{}
	var out *AssistantCopilotVariation
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAssistantVariations: Get variations of an assistant copilot
func GetAssistantVariations(
	ctx context.Context,
	c *client.Client,
	assistantId string,
) (*AssistantCopilotVariationListing, error) {
	path := "/api/v2/assistants/{assistantId}/variations"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))

	query := url.Values{}
	var out *AssistantCopilotVariationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAssistantVariations: Create assistant copilot variation
func PostAssistantVariations(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	body *AssistantCopilotVariation,
) (*AssistantCopilotVariation, error) {
	path := "/api/v2/assistants/{assistantId}/variations"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))

	query := url.Values{}
	var out *AssistantCopilotVariation
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutAssistantVariation: Update assistant copilot variation by id
func PutAssistantVariation(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	variationId string,
	body *AssistantCopilotVariation,
) (*AssistantCopilotVariation, error) {
	path := "/api/v2/assistants/{assistantId}/variations/{variationId}"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))
	path = strings.ReplaceAll(path, "{"+"variationId"+"}", url.PathEscape(fmt.Sprint(variationId)))

	query := url.Values{}
	var out *AssistantCopilotVariation
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
