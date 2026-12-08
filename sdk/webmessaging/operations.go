package webmessaging

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteWebmessagingDeploymentPushdevice calls the DELETE /api/v2/webmessaging/deployments/{deploymentId}/pushdevices/{tokenId} endpoint.
// Delete device information
func DeleteWebmessagingDeploymentPushdevice(
	ctx context.Context,
	c *client.Client,
	deploymentId string,
	tokenId string,
) error {
	path := "/api/v2/webmessaging/deployments/{deploymentId}/pushdevices/{tokenId}"
	path = strings.ReplaceAll(path, "{"+"deploymentId"+"}", url.PathEscape(fmt.Sprint(deploymentId)))
	path = strings.ReplaceAll(path, "{"+"tokenId"+"}", url.PathEscape(fmt.Sprint(tokenId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type GetWebmessagingMessagesOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetWebmessagingMessages calls the GET /api/v2/webmessaging/messages endpoint.
// Get the messages for a web messaging session.
func GetWebmessagingMessages(
	ctx context.Context,
	c *client.Client,
	opts *GetWebmessagingMessagesOptions,
) (*WebMessagingMessageEntityList, error) {
	path := "/api/v2/webmessaging/messages"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *WebMessagingMessageEntityList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWebmessagingMessagesAllPages fetches all pages from GetWebmessagingMessages and concatenates Entities into a single *WebMessagingMessageEntityList.
func GetWebmessagingMessagesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetWebmessagingMessagesOptions,
) (*WebMessagingMessageEntityList, error) {
	var reqOpts GetWebmessagingMessagesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetWebmessagingMessages(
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

		nextPage, err := GetWebmessagingMessages(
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

// PatchWebmessagingDeploymentPushdevice calls the PATCH /api/v2/webmessaging/deployments/{deploymentId}/pushdevices/{tokenId} endpoint.
// Edit device information
func PatchWebmessagingDeploymentPushdevice(
	ctx context.Context,
	c *client.Client,
	deploymentId string,
	tokenId string,
	body *PushDeviceUpdateRequest,
) error {
	path := "/api/v2/webmessaging/deployments/{deploymentId}/pushdevices/{tokenId}"
	path = strings.ReplaceAll(path, "{"+"deploymentId"+"}", url.PathEscape(fmt.Sprint(deploymentId)))
	path = strings.ReplaceAll(path, "{"+"tokenId"+"}", url.PathEscape(fmt.Sprint(tokenId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PostWebmessagingDeploymentPushdevice calls the POST /api/v2/webmessaging/deployments/{deploymentId}/pushdevices/{tokenId} endpoint.
// Add a new device information
func PostWebmessagingDeploymentPushdevice(
	ctx context.Context,
	c *client.Client,
	deploymentId string,
	tokenId string,
	body *PushDeviceInsertRequest,
) error {
	path := "/api/v2/webmessaging/deployments/{deploymentId}/pushdevices/{tokenId}"
	path = strings.ReplaceAll(path, "{"+"deploymentId"+"}", url.PathEscape(fmt.Sprint(deploymentId)))
	path = strings.ReplaceAll(path, "{"+"tokenId"+"}", url.PathEscape(fmt.Sprint(tokenId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}
