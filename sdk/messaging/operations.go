package messaging

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteMessagingSetting calls the DELETE /api/v2/messaging/settings/{messageSettingId} endpoint.
// Delete a messaging setting
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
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

// DeleteMessagingSettingsDefault calls the DELETE /api/v2/messaging/settings/default endpoint.
// Delete the organization's default setting, a global default will be applied to integrations without settings
//
// When an integration is created a settings ID may be assigned to it. If the settings ID is not supplied, the default settings will be applied to it.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func DeleteMessagingSettingsDefault(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/messaging/settings/default"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteMessagingSupportedcontentSupportedContentId calls the DELETE /api/v2/messaging/supportedcontent/{supportedContentId} endpoint.
// Delete a supported content profile
//
// Deprecated - use DELETE /api/v2/conversations/messaging/supportedcontent/{supportedContentId} as replacement
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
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

// GetMessagingSetting calls the GET /api/v2/messaging/settings/{messageSettingId} endpoint.
// Get a messaging setting
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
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

type GetMessagingSettingsOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetMessagingSettings calls the GET /api/v2/messaging/settings endpoint.
// Get a list of messaging settings
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetMessagingSettings(
	ctx context.Context,
	c *client.Client,
	opts *GetMessagingSettingsOptions,
) (*MessagingConfigListing, error) {
	path := "/api/v2/messaging/settings"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *MessagingConfigListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetMessagingSettingsAllPages fetches all pages from GetMessagingSettings and concatenates Entities into a single *MessagingConfigListing.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetMessagingSettingsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetMessagingSettingsOptions,
) (*MessagingConfigListing, error) {
	var reqOpts GetMessagingSettingsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetMessagingSettings(
		ctx,
		c,
		&reqOpts,
	)
	if err != nil || first == nil {
		return first, err
	}

	pageCount := client.Deref(first.PageCount)
	if pageCount <= 1 || len(first.Entities) == 0 {
		first.PageNumber = client.Ptr(1)
		return first, nil
	}

	for page := 2; page <= pageCount; page++ {
		if err := ctx.Err(); err != nil {
			return first, err
		}
		reqOpts.PageNumber = client.Ptr(page)

		nextPage, err := GetMessagingSettings(
			ctx,
			c,
			&reqOpts,
		)
		if err != nil {
			return first, err
		}
		if nextPage == nil || len(nextPage.Entities) == 0 {
			break
		}
		first.Entities = append(first.Entities, nextPage.Entities...)
	}
	first.PageNumber = client.Ptr(1)
	first.PageCount = client.Ptr(1)
	return first, nil
}

// GetMessagingSettingsDefault calls the GET /api/v2/messaging/settings/default endpoint.
// Get the organization's default settings that will be used as the default when creating an integration.
//
// When an integration is created a settings ID may be assigned to it. If the settings ID is not supplied, the default settings will be applied to it.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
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

type GetMessagingSupportedcontentOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetMessagingSupportedcontent calls the GET /api/v2/messaging/supportedcontent endpoint.
// Get a list of Supported Content profiles
//
// Deprecated - use GET /api/v2/conversations/messaging/supportedcontent as replacement
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetMessagingSupportedcontent(
	ctx context.Context,
	c *client.Client,
	opts *GetMessagingSupportedcontentOptions,
) (*SupportedContentListing, error) {
	path := "/api/v2/messaging/supportedcontent"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *SupportedContentListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetMessagingSupportedcontentAllPages fetches all pages from GetMessagingSupportedcontent and concatenates Entities into a single *SupportedContentListing.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetMessagingSupportedcontentAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetMessagingSupportedcontentOptions,
) (*SupportedContentListing, error) {
	var reqOpts GetMessagingSupportedcontentOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetMessagingSupportedcontent(
		ctx,
		c,
		&reqOpts,
	)
	if err != nil || first == nil {
		return first, err
	}

	pageCount := client.Deref(first.PageCount)
	if pageCount <= 1 || len(first.Entities) == 0 {
		first.PageNumber = client.Ptr(1)
		return first, nil
	}

	for page := 2; page <= pageCount; page++ {
		if err := ctx.Err(); err != nil {
			return first, err
		}
		reqOpts.PageNumber = client.Ptr(page)

		nextPage, err := GetMessagingSupportedcontent(
			ctx,
			c,
			&reqOpts,
		)
		if err != nil {
			return first, err
		}
		if nextPage == nil || len(nextPage.Entities) == 0 {
			break
		}
		first.Entities = append(first.Entities, nextPage.Entities...)
	}
	first.PageNumber = client.Ptr(1)
	first.PageCount = client.Ptr(1)
	return first, nil
}

// GetMessagingSupportedcontentSupportedContentId calls the GET /api/v2/messaging/supportedcontent/{supportedContentId} endpoint.
// Get a supported content profile
//
// Deprecated - use GET /api/v2/conversations/messaging/supportedcontent/{supportedContentId} as replacement
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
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

// PatchMessagingSetting calls the PATCH /api/v2/messaging/settings/{messageSettingId} endpoint.
// Update a messaging setting
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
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

// PatchMessagingSupportedcontentSupportedContentId calls the PATCH /api/v2/messaging/supportedcontent/{supportedContentId} endpoint.
// Update a supported content profile
//
// Deprecated - use PATCH /api/v2/conversations/messaging/supportedcontent/{supportedContentId} as replacement
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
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

// PostMessagingSettings calls the POST /api/v2/messaging/settings endpoint.
// Create a messaging setting
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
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

// PostMessagingSupportedcontent calls the POST /api/v2/messaging/supportedcontent endpoint.
// Create a Supported Content profile
//
// Deprecated - use POST /api/v2/conversations/messaging/supportedcontent as replacement
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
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

// PutMessagingSettingsDefault calls the PUT /api/v2/messaging/settings/default endpoint.
// Set the organization's default settings that may be applied to an integration when it is created.
//
// When an integration is created a settings ID may be assigned to it. If the settings ID is not supplied, the default settings will be applied to it.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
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
