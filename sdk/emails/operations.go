package emails

import (
	"context"
	"net/url"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteEmailsSettingsThreading calls the DELETE /api/v2/emails/settings/threading endpoint.
// Reset email threading settings to default
func DeleteEmailsSettingsThreading(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/emails/settings/threading"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetEmailsSettings calls the GET /api/v2/emails/settings endpoint.
// Get email Contact Center settings
func GetEmailsSettings(
	ctx context.Context,
	c *client.Client,
) (*EmailSettings, error) {
	path := "/api/v2/emails/settings"

	query := url.Values{}
	var out *EmailSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetEmailsSettingsThreading calls the GET /api/v2/emails/settings/threading endpoint.
// Get email threading settings
func GetEmailsSettingsThreading(
	ctx context.Context,
	c *client.Client,
) (*EmailThreadingSettings, error) {
	path := "/api/v2/emails/settings/threading"

	query := url.Values{}
	var out *EmailThreadingSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchEmailsSettings calls the PATCH /api/v2/emails/settings endpoint.
// Patch email Contact Center settings
func PatchEmailsSettings(
	ctx context.Context,
	c *client.Client,
	body *EmailSettings,
) (*EmailSettings, error) {
	path := "/api/v2/emails/settings"

	query := url.Values{}
	var out *EmailSettings
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchEmailsSettingsThreading calls the PATCH /api/v2/emails/settings/threading endpoint.
// Patch email threading settings
func PatchEmailsSettingsThreading(
	ctx context.Context,
	c *client.Client,
	body *EmailThreadingSettings,
) (*EmailThreadingSettings, error) {
	path := "/api/v2/emails/settings/threading"

	query := url.Values{}
	var out *EmailThreadingSettings
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
