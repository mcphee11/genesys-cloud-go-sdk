package voicemail

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteVoicemailMessage calls the DELETE /api/v2/voicemail/messages/{messageId} endpoint.
// Delete a voicemail message.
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

// DeleteVoicemailMessages calls the DELETE /api/v2/voicemail/messages endpoint.
// Delete all voicemail messages
func DeleteVoicemailMessages(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/voicemail/messages"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetVoicemailGroupMailbox calls the GET /api/v2/voicemail/groups/{groupId}/mailbox endpoint.
// Get the group's mailbox information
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

// GetVoicemailGroupMessages calls the GET /api/v2/voicemail/groups/{groupId}/messages endpoint.
// List voicemail messages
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

// GetVoicemailGroupMessagesAllPages fetches all pages from GetVoicemailGroupMessages and concatenates Entities into a single *VoicemailMessageEntityListing.
func GetVoicemailGroupMessagesAllPages(
	ctx context.Context,
	c *client.Client,
	groupId string,
	opts *GetVoicemailGroupMessagesOptions,
) (*VoicemailMessageEntityListing, error) {
	var reqOpts GetVoicemailGroupMessagesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetVoicemailGroupMessages(
		ctx,
		c,
		groupId,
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

		nextPage, err := GetVoicemailGroupMessages(
			ctx,
			c,
			groupId,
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

// GetVoicemailGroupPolicy calls the GET /api/v2/voicemail/groups/{groupId}/policy endpoint.
// Get a group's voicemail policy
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

// GetVoicemailMailbox calls the GET /api/v2/voicemail/mailbox endpoint.
// Get the current user's mailbox information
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

// GetVoicemailMeMailbox calls the GET /api/v2/voicemail/me/mailbox endpoint.
// Get the current user's mailbox information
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

// GetVoicemailMeMessages calls the GET /api/v2/voicemail/me/messages endpoint.
// List voicemail messages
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

// GetVoicemailMeMessagesAllPages fetches all pages from GetVoicemailMeMessages and concatenates Entities into a single *VoicemailMessageEntityListing.
func GetVoicemailMeMessagesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetVoicemailMeMessagesOptions,
) (*VoicemailMessageEntityListing, error) {
	var reqOpts GetVoicemailMeMessagesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetVoicemailMeMessages(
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

		nextPage, err := GetVoicemailMeMessages(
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

// GetVoicemailMePolicy calls the GET /api/v2/voicemail/me/policy endpoint.
// Get the current user's voicemail policy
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

// GetVoicemailMessage calls the GET /api/v2/voicemail/messages/{messageId} endpoint.
// Get a voicemail message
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

// GetVoicemailMessageMedia calls the GET /api/v2/voicemail/messages/{messageId}/media endpoint.
// Get media playback URI for this voicemail message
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

// GetVoicemailMessages calls the GET /api/v2/voicemail/messages endpoint.
// List voicemail messages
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

// GetVoicemailPolicy calls the GET /api/v2/voicemail/policy endpoint.
// Get a policy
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

// GetVoicemailQueueMessages calls the GET /api/v2/voicemail/queues/{queueId}/messages endpoint.
// List voicemail messages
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

// GetVoicemailQueueMessagesAllPages fetches all pages from GetVoicemailQueueMessages and concatenates Entities into a single *VoicemailMessageEntityListing.
func GetVoicemailQueueMessagesAllPages(
	ctx context.Context,
	c *client.Client,
	queueId string,
	opts *GetVoicemailQueueMessagesOptions,
) (*VoicemailMessageEntityListing, error) {
	var reqOpts GetVoicemailQueueMessagesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetVoicemailQueueMessages(
		ctx,
		c,
		queueId,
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

		nextPage, err := GetVoicemailQueueMessages(
			ctx,
			c,
			queueId,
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

type GetVoicemailSearchOptions struct {
	Expand []string
}

// GetVoicemailSearch calls the GET /api/v2/voicemail/search endpoint.
// Search voicemails using the q64 value returned from a previous search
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

// GetVoicemailUserMailbox calls the GET /api/v2/voicemail/users/{userId}/mailbox endpoint.
// Get a user's mailbox information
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

// GetVoicemailUserMessages calls the GET /api/v2/voicemail/users/{userId}/messages endpoint.
// List voicemail messages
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

// GetVoicemailUserMessagesAllPages fetches all pages from GetVoicemailUserMessages and concatenates Entities into a single *VoicemailMessageEntityListing.
func GetVoicemailUserMessagesAllPages(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetVoicemailUserMessagesOptions,
) (*VoicemailMessageEntityListing, error) {
	var reqOpts GetVoicemailUserMessagesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetVoicemailUserMessages(
		ctx,
		c,
		userId,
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

		nextPage, err := GetVoicemailUserMessages(
			ctx,
			c,
			userId,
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

// GetVoicemailUserpolicy calls the GET /api/v2/voicemail/userpolicies/{userId} endpoint.
// Get a user's voicemail policy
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

// PatchVoicemailGroupPolicy calls the PATCH /api/v2/voicemail/groups/{groupId}/policy endpoint.
// Update a group's voicemail policy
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

// PatchVoicemailMePolicy calls the PATCH /api/v2/voicemail/me/policy endpoint.
// Update the current user's voicemail policy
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

// PatchVoicemailMessage calls the PATCH /api/v2/voicemail/messages/{messageId} endpoint.
// Update a voicemail message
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

// PatchVoicemailUserpolicy calls the PATCH /api/v2/voicemail/userpolicies/{userId} endpoint.
// Update a user's voicemail policy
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

// PostVoicemailMessages calls the POST /api/v2/voicemail/messages endpoint.
// Copy a voicemail message to a user or group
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

// PostVoicemailSearch calls the POST /api/v2/voicemail/search endpoint.
// Search voicemails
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

// PutVoicemailMessage calls the PUT /api/v2/voicemail/messages/{messageId} endpoint.
// Update a voicemail message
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

// PutVoicemailPolicy calls the PUT /api/v2/voicemail/policy endpoint.
// Update a policy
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

// PutVoicemailUserpolicy calls the PUT /api/v2/voicemail/userpolicies/{userId} endpoint.
// Update a user's voicemail policy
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
