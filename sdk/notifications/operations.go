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

type GetNotificationsAvailabletopicsOptions struct {
	Expand         []string
	IncludePreview *bool
}

// GetNotificationsAvailabletopics: Get available notification topics.
func GetNotificationsAvailabletopics(
	ctx context.Context,
	c *client.Client,
	opts *GetNotificationsAvailabletopicsOptions,
) (*AvailableTopicEntityListing, error) {
	path := "/api/v2/notifications/availabletopics"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.IncludePreview != nil {
			query.Set("includePreview", fmt.Sprint(*opts.IncludePreview))
		}
	}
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

type GetNotificationsChannelsOptions struct {
	Includechannels *string
}

// GetNotificationsChannels: The list of existing channels
func GetNotificationsChannels(
	ctx context.Context,
	c *client.Client,
	opts *GetNotificationsChannelsOptions,
) (*ChannelEntityListing, error) {
	path := "/api/v2/notifications/channels"

	query := url.Values{}
	if opts != nil {
		if opts.Includechannels != nil {
			query.Set("includechannels", *opts.Includechannels)
		}
	}
	var out *ChannelEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostNotificationsChannelSubscriptionsOptions struct {
	IgnoreErrors *bool
}

// PostNotificationsChannelSubscriptions: Add a list of subscriptions to the existing list of subscriptions
func PostNotificationsChannelSubscriptions(
	ctx context.Context,
	c *client.Client,
	channelId string,
	body []*ChannelTopic,
	opts *PostNotificationsChannelSubscriptionsOptions,
) (*ChannelTopicEntityListing, error) {
	path := "/api/v2/notifications/channels/{channelId}/subscriptions"
	path = strings.ReplaceAll(path, "{"+"channelId"+"}", url.PathEscape(fmt.Sprint(channelId)))

	query := url.Values{}
	if opts != nil {
		if opts.IgnoreErrors != nil {
			query.Set("ignoreErrors", fmt.Sprint(*opts.IgnoreErrors))
		}
	}
	var out *ChannelTopicEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostNotificationsChannels: Create a new channel
//
// There is a limit of 20 channels per user/app combination. Creating a 21st channel will remove the channel with oldest last used date. Channels without an active connection will be removed first.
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

type PutNotificationsChannelSubscriptionsOptions struct {
	IgnoreErrors *bool
}

// PutNotificationsChannelSubscriptions: Replace the current list of subscriptions with a new list.
func PutNotificationsChannelSubscriptions(
	ctx context.Context,
	c *client.Client,
	channelId string,
	body []*ChannelTopic,
	opts *PutNotificationsChannelSubscriptionsOptions,
) (*ChannelTopicEntityListing, error) {
	path := "/api/v2/notifications/channels/{channelId}/subscriptions"
	path = strings.ReplaceAll(path, "{"+"channelId"+"}", url.PathEscape(fmt.Sprint(channelId)))

	query := url.Values{}
	if opts != nil {
		if opts.IgnoreErrors != nil {
			query.Set("ignoreErrors", fmt.Sprint(*opts.IgnoreErrors))
		}
	}
	var out *ChannelTopicEntityListing
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
