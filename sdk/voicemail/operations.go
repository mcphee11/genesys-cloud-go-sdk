package voicemail

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteVoicemailMessage: Delete a voicemail message.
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

// GetVoicemailGroupMessages: List voicemail messages
func GetVoicemailGroupMessages(
	ctx context.Context,
	c *client.Client,
	groupId string,
	pageSize int,
	pageNumber int,
) (*VoicemailMessageEntityListing, error) {
	path := "/api/v2/voicemail/groups/{groupId}/messages"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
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

// GetVoicemailMeMessages: List voicemail messages
func GetVoicemailMeMessages(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
) (*VoicemailMessageEntityListing, error) {
	path := "/api/v2/voicemail/me/messages"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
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

// GetVoicemailMessage: Get a voicemail message
func GetVoicemailMessage(
	ctx context.Context,
	c *client.Client,
	messageId string,
	expand []string,
) (*VoicemailMessage, error) {
	path := "/api/v2/voicemail/messages/{messageId}"
	path = strings.ReplaceAll(path, "{"+"messageId"+"}", url.PathEscape(fmt.Sprint(messageId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *VoicemailMessage
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetVoicemailMessageMedia: Get media playback URI for this voicemail message
func GetVoicemailMessageMedia(
	ctx context.Context,
	c *client.Client,
	messageId string,
	formatId string,
) (*VoicemailMediaInfo, error) {
	path := "/api/v2/voicemail/messages/{messageId}/media"
	path = strings.ReplaceAll(path, "{"+"messageId"+"}", url.PathEscape(fmt.Sprint(messageId)))

	query := url.Values{}
	if formatId != "" {
		query.Set("formatId", formatId)
	}
	var out *VoicemailMediaInfo
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetVoicemailMessages: List voicemail messages
func GetVoicemailMessages(
	ctx context.Context,
	c *client.Client,
	ids string,
	expand []string,
) (*VoicemailMessageEntityListing, error) {
	path := "/api/v2/voicemail/messages"

	query := url.Values{}
	if ids != "" {
		query.Set("ids", ids)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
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

// GetVoicemailQueueMessages: List voicemail messages
func GetVoicemailQueueMessages(
	ctx context.Context,
	c *client.Client,
	queueId string,
	pageSize int,
	pageNumber int,
) (*VoicemailMessageEntityListing, error) {
	path := "/api/v2/voicemail/queues/{queueId}/messages"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *VoicemailMessageEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetVoicemailSearch: Search voicemails using the q64 value returned from a previous search
func GetVoicemailSearch(
	ctx context.Context,
	c *client.Client,
	q64 string,
	expand []string,
) (*VoicemailsSearchResponse, error) {
	path := "/api/v2/voicemail/search"

	query := url.Values{}
	if q64 != "" {
		query.Set("q64", q64)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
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

// GetVoicemailUserMessages: List voicemail messages
func GetVoicemailUserMessages(
	ctx context.Context,
	c *client.Client,
	userId string,
	pageSize int,
	pageNumber int,
) (*VoicemailMessageEntityListing, error) {
	path := "/api/v2/voicemail/users/{userId}/messages"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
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
