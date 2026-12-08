package voicemail

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteVoicemailMessage: Delete a voicemail message.
//
// A user voicemail can only be deleted by its associated user. A group voicemail can only be deleted by a user that is a member of the group. A queue voicemail can only be deleted by a user with the acd voicemail delete permission.
func DeleteVoicemailMessage(
	ctx context.Context,
	c *client.Client,
	messageId string,
) error {
	path := "/api/v2/voicemail/messages/{messageId}"
	path = strings.ReplaceAll(path, "{"+"messageId"+"}", url.PathEscape(fmt.Sprint(messageId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteVoicemailMessages: Delete all voicemail messages
func DeleteVoicemailMessages(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/voicemail/messages"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetVoicemailGroupMailbox: Get the group's mailbox information
func GetVoicemailGroupMailbox(
	ctx context.Context,
	c *client.Client,
	groupId string,
) (*VoicemailMailboxInfo, error) {
	path := "/api/v2/voicemail/groups/{groupId}/mailbox"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	var out *VoicemailMailboxInfo
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetVoicemailGroupMessagesOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetVoicemailGroupMessages: List voicemail messages
func GetVoicemailGroupMessages(
	ctx context.Context,
	c *client.Client,
	groupId string,
	opts *GetVoicemailGroupMessagesOptions,
) (*VoicemailMessageEntityListing, error) {
	path := "/api/v2/voicemail/groups/{groupId}/messages"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *VoicemailMessageEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetVoicemailGroupPolicy: Get a group's voicemail policy
func GetVoicemailGroupPolicy(
	ctx context.Context,
	c *client.Client,
	groupId string,
) (*VoicemailGroupPolicy, error) {
	path := "/api/v2/voicemail/groups/{groupId}/policy"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	var out *VoicemailGroupPolicy
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetVoicemailMailbox: Get the current user's mailbox information
func GetVoicemailMailbox(
	ctx context.Context,
	c *client.Client,
) (*VoicemailMailboxInfo, error) {
	path := "/api/v2/voicemail/mailbox"

	query := url.Values{}
	var out *VoicemailMailboxInfo
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetVoicemailMeMailbox: Get the current user's mailbox information
func GetVoicemailMeMailbox(
	ctx context.Context,
	c *client.Client,
) (*VoicemailMailboxInfo, error) {
	path := "/api/v2/voicemail/me/mailbox"

	query := url.Values{}
	var out *VoicemailMailboxInfo
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetVoicemailMeMessagesOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetVoicemailMeMessages: List voicemail messages
func GetVoicemailMeMessages(
	ctx context.Context,
	c *client.Client,
	opts *GetVoicemailMeMessagesOptions,
) (*VoicemailMessageEntityListing, error) {
	path := "/api/v2/voicemail/me/messages"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *VoicemailMessageEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetVoicemailMePolicy: Get the current user's voicemail policy
func GetVoicemailMePolicy(
	ctx context.Context,
	c *client.Client,
) (*VoicemailUserPolicy, error) {
	path := "/api/v2/voicemail/me/policy"

	query := url.Values{}
	var out *VoicemailUserPolicy
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetVoicemailMessageOptions struct {
	Expand []string
}

// GetVoicemailMessage: Get a voicemail message
func GetVoicemailMessage(
	ctx context.Context,
	c *client.Client,
	messageId string,
	opts *GetVoicemailMessageOptions,
) (*VoicemailMessage, error) {
	path := "/api/v2/voicemail/messages/{messageId}"
	path = strings.ReplaceAll(path, "{"+"messageId"+"}", url.PathEscape(fmt.Sprint(messageId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *VoicemailMessage
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetVoicemailMessageMediaOptions struct {
	FormatId *string
}

// GetVoicemailMessageMedia: Get media playback URI for this voicemail message
//
// API should migrate to use GET api/v2/voicemail/messages/{messageId}/downloads
func GetVoicemailMessageMedia(
	ctx context.Context,
	c *client.Client,
	messageId string,
	opts *GetVoicemailMessageMediaOptions,
) (*VoicemailMediaInfo, error) {
	path := "/api/v2/voicemail/messages/{messageId}/media"
	path = strings.ReplaceAll(path, "{"+"messageId"+"}", url.PathEscape(fmt.Sprint(messageId)))

	query := url.Values{}
	if opts != nil {
		if opts.FormatId != nil {
			query.Set("formatId", *opts.FormatId)
		}
	}
	var out *VoicemailMediaInfo
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetVoicemailMessagesOptions struct {
	Ids    *string
	Expand []string
}

// GetVoicemailMessages: List voicemail messages
func GetVoicemailMessages(
	ctx context.Context,
	c *client.Client,
	opts *GetVoicemailMessagesOptions,
) (*VoicemailMessageEntityListing, error) {
	path := "/api/v2/voicemail/messages"

	query := url.Values{}
	if opts != nil {
		if opts.Ids != nil {
			query.Set("ids", *opts.Ids)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *VoicemailMessageEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetVoicemailPolicy: Get a policy
func GetVoicemailPolicy(
	ctx context.Context,
	c *client.Client,
) (*VoicemailOrganizationPolicy, error) {
	path := "/api/v2/voicemail/policy"

	query := url.Values{}
	var out *VoicemailOrganizationPolicy
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetVoicemailQueueMessagesOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetVoicemailQueueMessages: List voicemail messages
func GetVoicemailQueueMessages(
	ctx context.Context,
	c *client.Client,
	queueId string,
	opts *GetVoicemailQueueMessagesOptions,
) (*VoicemailMessageEntityListing, error) {
	path := "/api/v2/voicemail/queues/{queueId}/messages"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *VoicemailMessageEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetVoicemailSearchOptions struct {
	Expand []string
}

// GetVoicemailSearch: Search voicemails using the q64 value returned from a previous search
func GetVoicemailSearch(
	ctx context.Context,
	c *client.Client,
	q64 string,
	opts *GetVoicemailSearchOptions,
) (*VoicemailsSearchResponse, error) {
	path := "/api/v2/voicemail/search"

	query := url.Values{}
	if q64 != "" {
		query.Set("q64", q64)
	}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *VoicemailsSearchResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetVoicemailUserMailbox: Get a user's mailbox information
func GetVoicemailUserMailbox(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*VoicemailMailboxInfo, error) {
	path := "/api/v2/voicemail/users/{userId}/mailbox"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *VoicemailMailboxInfo
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetVoicemailUserMessagesOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetVoicemailUserMessages: List voicemail messages
func GetVoicemailUserMessages(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetVoicemailUserMessagesOptions,
) (*VoicemailMessageEntityListing, error) {
	path := "/api/v2/voicemail/users/{userId}/messages"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *VoicemailMessageEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetVoicemailUserpolicy: Get a user's voicemail policy
func GetVoicemailUserpolicy(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*VoicemailUserPolicy, error) {
	path := "/api/v2/voicemail/userpolicies/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *VoicemailUserPolicy
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchVoicemailGroupPolicy: Update a group's voicemail policy
func PatchVoicemailGroupPolicy(
	ctx context.Context,
	c *client.Client,
	groupId string,
	body *VoicemailGroupPolicy,
) (*VoicemailGroupPolicy, error) {
	path := "/api/v2/voicemail/groups/{groupId}/policy"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	var out *VoicemailGroupPolicy
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchVoicemailMePolicy: Update the current user's voicemail policy
func PatchVoicemailMePolicy(
	ctx context.Context,
	c *client.Client,
	body *VoicemailUserPolicy,
) (*VoicemailUserPolicy, error) {
	path := "/api/v2/voicemail/me/policy"

	query := url.Values{}
	var out *VoicemailUserPolicy
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchVoicemailMessage: Update a voicemail message
//
// A user voicemail can only be modified by its associated user. A group voicemail can only be modified by a user that is a member of the group. A queue voicemail can only be modified by a participant of the conversation the voicemail is associated with.
func PatchVoicemailMessage(
	ctx context.Context,
	c *client.Client,
	messageId string,
	body *VoicemailMessage,
) (*VoicemailMessage, error) {
	path := "/api/v2/voicemail/messages/{messageId}"
	path = strings.ReplaceAll(path, "{"+"messageId"+"}", url.PathEscape(fmt.Sprint(messageId)))

	query := url.Values{}
	var out *VoicemailMessage
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchVoicemailUserpolicy: Update a user's voicemail policy
func PatchVoicemailUserpolicy(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *VoicemailUserPolicy,
) (*VoicemailUserPolicy, error) {
	path := "/api/v2/voicemail/userpolicies/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *VoicemailUserPolicy
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostVoicemailMessages: Copy a voicemail message to a user or group
func PostVoicemailMessages(
	ctx context.Context,
	c *client.Client,
	body *CopyVoicemailMessage,
) (*VoicemailMessage, error) {
	path := "/api/v2/voicemail/messages"

	query := url.Values{}
	var out *VoicemailMessage
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostVoicemailSearch: Search voicemails
func PostVoicemailSearch(
	ctx context.Context,
	c *client.Client,
	body *VoicemailSearchRequest,
) (*VoicemailsSearchResponse, error) {
	path := "/api/v2/voicemail/search"

	query := url.Values{}
	var out *VoicemailsSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutVoicemailMessage: Update a voicemail message
//
// A user voicemail can only be modified by its associated user. A group voicemail can only be modified by a user that is a member of the group. A queue voicemail can only be modified by a participant of the conversation the voicemail is associated with.
func PutVoicemailMessage(
	ctx context.Context,
	c *client.Client,
	messageId string,
	body *VoicemailMessage,
) (*VoicemailMessage, error) {
	path := "/api/v2/voicemail/messages/{messageId}"
	path = strings.ReplaceAll(path, "{"+"messageId"+"}", url.PathEscape(fmt.Sprint(messageId)))

	query := url.Values{}
	var out *VoicemailMessage
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutVoicemailPolicy: Update a policy
func PutVoicemailPolicy(
	ctx context.Context,
	c *client.Client,
	body *VoicemailOrganizationPolicy,
) (*VoicemailOrganizationPolicy, error) {
	path := "/api/v2/voicemail/policy"

	query := url.Values{}
	var out *VoicemailOrganizationPolicy
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutVoicemailUserpolicy: Update a user's voicemail policy
func PutVoicemailUserpolicy(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *VoicemailUserPolicy,
) (*VoicemailUserPolicy, error) {
	path := "/api/v2/voicemail/userpolicies/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *VoicemailUserPolicy
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
