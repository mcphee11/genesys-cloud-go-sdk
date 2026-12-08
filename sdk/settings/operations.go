package settings

import (
	"context"
	"net/url"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteExternalcontactsSettings calls the DELETE /api/v2/externalcontacts/settings endpoint.
// Delete settings
func DeleteExternalcontactsSettings(
	ctx context.Context,
	c *client.Client,
) (*UpdatedSettingsResponse, error) {
	path := "/api/v2/externalcontacts/settings"

	query := url.Values{}
	var out *UpdatedSettingsResponse
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsSettings calls the GET /api/v2/externalcontacts/settings endpoint.
// Get settings
func GetExternalcontactsSettings(
	ctx context.Context,
	c *client.Client,
) (*ExternalContactsSettings, error) {
	path := "/api/v2/externalcontacts/settings"

	query := url.Values{}
	var out *ExternalContactsSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSettingsExecutiondata calls the GET /api/v2/settings/executiondata endpoint.
// Get the execution history enabled setting.
func GetSettingsExecutiondata(
	ctx context.Context,
	c *client.Client,
) (*ExecutionDataGlobalSettingsResponse, error) {
	path := "/api/v2/settings/executiondata"

	query := url.Values{}
	var out *ExecutionDataGlobalSettingsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchSettingsExecutiondata calls the PATCH /api/v2/settings/executiondata endpoint.
// Edit the execution history on off setting.
func PatchSettingsExecutiondata(
	ctx context.Context,
	c *client.Client,
	body *ExecutionDataSettingsRequest,
) (*ExecutionDataGlobalSettingsResponse, error) {
	path := "/api/v2/settings/executiondata"

	query := url.Values{}
	var out *ExecutionDataGlobalSettingsResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutExternalcontactsSettings calls the PUT /api/v2/externalcontacts/settings endpoint.
// Set settings
func PutExternalcontactsSettings(
	ctx context.Context,
	c *client.Client,
	body *ExternalContactsSettings,
) (*UpdatedSettingsResponse, error) {
	path := "/api/v2/externalcontacts/settings"

	query := url.Values{}
	var out *UpdatedSettingsResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
