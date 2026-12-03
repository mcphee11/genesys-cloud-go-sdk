package notifications

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteNotificationsChannelSubscriptions: Remove all subscriptions
func DeleteNotificationsChannelSubscriptions(
	ctx context.Context,
	c *client.Client,
	channelId string,
) error {
	path := "/api/v2/notifications/channels/{channelId}/subscriptions"
	path = strings.ReplaceAll(path, "{"+"channelId"+"}", url.PathEscape(fmt.Sprint(channelId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetNotificationsAvailabletopics: Get available notification topics.
func GetNotificationsAvailabletopics(
	ctx context.Context,
	c *client.Client,
	expand []string,
	includePreview bool,
) (*AvailableTopicEntityListing, error) {
	path := "/api/v2/notifications/availabletopics"

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	query.Set("includePreview", fmt.Sprint(includePreview))
	var out *AvailableTopicEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetNotificationsChannelSubscriptions: The list of all subscriptions for this channel
func GetNotificationsChannelSubscriptions(
	ctx context.Context,
	c *client.Client,
	channelId string,
) (*ChannelTopicEntityListing, error) {
	path := "/api/v2/notifications/channels/{channelId}/subscriptions"
	path = strings.ReplaceAll(path, "{"+"channelId"+"}", url.PathEscape(fmt.Sprint(channelId)))

	query := url.Values{}
	var out *ChannelTopicEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetNotificationsChannels: The list of existing channels
func GetNotificationsChannels(
	ctx context.Context,
	c *client.Client,
	includechannels string,
) (*ChannelEntityListing, error) {
	path := "/api/v2/notifications/channels"

	query := url.Values{}
	if includechannels != "" {
		query.Set("includechannels", includechannels)
	}
	var out *ChannelEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostNotificationsChannelSubscriptions: Add a list of subscriptions to the existing list of subscriptions
func PostNotificationsChannelSubscriptions(
	ctx context.Context,
	c *client.Client,
	channelId string,
	ignoreErrors bool,
	body []*ChannelTopic,
) (*ChannelTopicEntityListing, error) {
	path := "/api/v2/notifications/channels/{channelId}/subscriptions"
	path = strings.ReplaceAll(path, "{"+"channelId"+"}", url.PathEscape(fmt.Sprint(channelId)))

	query := url.Values{}
	query.Set("ignoreErrors", fmt.Sprint(ignoreErrors))
	var out *ChannelTopicEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostNotificationsChannels: Create a new channel
func PostNotificationsChannels(
	ctx context.Context,
	c *client.Client,
) (*Channel, error) {
	path := "/api/v2/notifications/channels"

	query := url.Values{}
	var out *Channel
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutNotificationsChannelSubscriptions: Replace the current list of subscriptions with a new list.
func PutNotificationsChannelSubscriptions(
	ctx context.Context,
	c *client.Client,
	channelId string,
	ignoreErrors bool,
	body []*ChannelTopic,
) (*ChannelTopicEntityListing, error) {
	path := "/api/v2/notifications/channels/{channelId}/subscriptions"
	path = strings.ReplaceAll(path, "{"+"channelId"+"}", url.PathEscape(fmt.Sprint(channelId)))

	query := url.Values{}
	query.Set("ignoreErrors", fmt.Sprint(ignoreErrors))
	var out *ChannelTopicEntityListing
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
