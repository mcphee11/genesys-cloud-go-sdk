package messaging

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteMessagingSetting: Delete a messaging setting
func DeleteMessagingSetting(
	ctx context.Context,
	c *client.Client,
	messageSettingId string,
) error {
	path := "/api/v2/messaging/settings/{messageSettingId}"
	path = strings.ReplaceAll(path, "{"+"messageSettingId"+"}", url.PathEscape(fmt.Sprint(messageSettingId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteMessagingSettingsDefault: Delete the organization's default setting, a global default will be applied to integrations without settings
func DeleteMessagingSettingsDefault(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/messaging/settings/default"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteMessagingSupportedcontentSupportedContentId: Delete a supported content profile
func DeleteMessagingSupportedcontentSupportedContentId(
	ctx context.Context,
	c *client.Client,
	supportedContentId string,
) error {
	path := "/api/v2/messaging/supportedcontent/{supportedContentId}"
	path = strings.ReplaceAll(path, "{"+"supportedContentId"+"}", url.PathEscape(fmt.Sprint(supportedContentId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetMessagingSetting: Get a messaging setting
func GetMessagingSetting(
	ctx context.Context,
	c *client.Client,
	messageSettingId string,
) (*MessagingSetting, error) {
	path := "/api/v2/messaging/settings/{messageSettingId}"
	path = strings.ReplaceAll(path, "{"+"messageSettingId"+"}", url.PathEscape(fmt.Sprint(messageSettingId)))

	query := url.Values{}
	var out *MessagingSetting
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetMessagingSettings: Get a list of messaging settings
func GetMessagingSettings(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
) (*MessagingConfigListing, error) {
	path := "/api/v2/messaging/settings"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *MessagingConfigListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetMessagingSettingsDefault: Get the organization's default settings that will be used as the default when creating an integration.
func GetMessagingSettingsDefault(
	ctx context.Context,
	c *client.Client,
) (*MessagingSetting, error) {
	path := "/api/v2/messaging/settings/default"

	query := url.Values{}
	var out *MessagingSetting
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetMessagingSupportedcontent: Get a list of Supported Content profiles
func GetMessagingSupportedcontent(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
) (*SupportedContentListing, error) {
	path := "/api/v2/messaging/supportedcontent"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *SupportedContentListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetMessagingSupportedcontentSupportedContentId: Get a supported content profile
func GetMessagingSupportedcontentSupportedContentId(
	ctx context.Context,
	c *client.Client,
	supportedContentId string,
) (*SupportedContent, error) {
	path := "/api/v2/messaging/supportedcontent/{supportedContentId}"
	path = strings.ReplaceAll(path, "{"+"supportedContentId"+"}", url.PathEscape(fmt.Sprint(supportedContentId)))

	query := url.Values{}
	var out *SupportedContent
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchMessagingSetting: Update a messaging setting
func PatchMessagingSetting(
	ctx context.Context,
	c *client.Client,
	messageSettingId string,
	body *MessagingSettingRequest,
) (*MessagingSetting, error) {
	path := "/api/v2/messaging/settings/{messageSettingId}"
	path = strings.ReplaceAll(path, "{"+"messageSettingId"+"}", url.PathEscape(fmt.Sprint(messageSettingId)))

	query := url.Values{}
	var out *MessagingSetting
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchMessagingSupportedcontentSupportedContentId: Update a supported content profile
func PatchMessagingSupportedcontentSupportedContentId(
	ctx context.Context,
	c *client.Client,
	supportedContentId string,
	body *SupportedContent,
) (*SupportedContent, error) {
	path := "/api/v2/messaging/supportedcontent/{supportedContentId}"
	path = strings.ReplaceAll(path, "{"+"supportedContentId"+"}", url.PathEscape(fmt.Sprint(supportedContentId)))

	query := url.Values{}
	var out *SupportedContent
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostMessagingSettings: Create a messaging setting
func PostMessagingSettings(
	ctx context.Context,
	c *client.Client,
	body *MessagingSettingRequest,
) (*MessagingSetting, error) {
	path := "/api/v2/messaging/settings"

	query := url.Values{}
	var out *MessagingSetting
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostMessagingSupportedcontent: Create a Supported Content profile
func PostMessagingSupportedcontent(
	ctx context.Context,
	c *client.Client,
	body *SupportedContent,
) (*SupportedContent, error) {
	path := "/api/v2/messaging/supportedcontent"

	query := url.Values{}
	var out *SupportedContent
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutMessagingSettingsDefault: Set the organization's default settings that may be applied to an integration when it is created.
func PutMessagingSettingsDefault(
	ctx context.Context,
	c *client.Client,
	body *MessagingSettingDefaultRequest,
) (*MessagingSetting, error) {
	path := "/api/v2/messaging/settings/default"

	query := url.Values{}
	var out *MessagingSetting
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
