package greetings

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteGreeting calls the DELETE /api/v2/greetings/{greetingId} endpoint.
// Deletes a Greeting with the given GreetingId
func DeleteGreeting(
	ctx context.Context,
	c *client.Client,
	greetingId string,
) error {
	path := "/api/v2/greetings/{greetingId}"
	path = strings.ReplaceAll(path, "{"+"greetingId"+"}", url.PathEscape(fmt.Sprint(greetingId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetGreeting calls the GET /api/v2/greetings/{greetingId} endpoint.
// Get a Greeting with the given GreetingId
func GetGreeting(
	ctx context.Context,
	c *client.Client,
	greetingId string,
) (*Greeting, error) {
	path := "/api/v2/greetings/{greetingId}"
	path = strings.ReplaceAll(path, "{"+"greetingId"+"}", url.PathEscape(fmt.Sprint(greetingId)))

	query := url.Values{}
	var out *Greeting
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGreetingDownloadsOptions struct {
	FormatId *string
}

// GetGreetingDownloads calls the GET /api/v2/greetings/{greetingId}/downloads endpoint.
// Download a organization greeting recording
func GetGreetingDownloads(
	ctx context.Context,
	c *client.Client,
	greetingId string,
	opts *GetGreetingDownloadsOptions,
) (*GreetingMediaInfo, error) {
	path := "/api/v2/greetings/{greetingId}/downloads"
	path = strings.ReplaceAll(path, "{"+"greetingId"+"}", url.PathEscape(fmt.Sprint(greetingId)))

	query := url.Values{}
	if opts != nil {
		if opts.FormatId != nil {
			query.Set("formatId", *opts.FormatId)
		}
	}
	var out *GreetingMediaInfo
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGreetingGroupsDownloadsOptions struct {
	FormatId *string
}

// GetGreetingGroupsDownloads calls the GET /api/v2/greetings/{greetingId}/groups/downloads endpoint.
// Download a group greeting recording
func GetGreetingGroupsDownloads(
	ctx context.Context,
	c *client.Client,
	greetingId string,
	opts *GetGreetingGroupsDownloadsOptions,
) (*GreetingMediaInfo, error) {
	path := "/api/v2/greetings/{greetingId}/groups/downloads"
	path = strings.ReplaceAll(path, "{"+"greetingId"+"}", url.PathEscape(fmt.Sprint(greetingId)))

	query := url.Values{}
	if opts != nil {
		if opts.FormatId != nil {
			query.Set("formatId", *opts.FormatId)
		}
	}
	var out *GreetingMediaInfo
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGreetingMediaOptions struct {
	FormatId *string
}

// GetGreetingMedia calls the GET /api/v2/greetings/{greetingId}/media endpoint.
// Get media playback URI for this greeting
//
// API should migrate to use GET api/v2/greetings/{greetingId}/downloads
func GetGreetingMedia(
	ctx context.Context,
	c *client.Client,
	greetingId string,
	opts *GetGreetingMediaOptions,
) (*GreetingMediaInfo, error) {
	path := "/api/v2/greetings/{greetingId}/media"
	path = strings.ReplaceAll(path, "{"+"greetingId"+"}", url.PathEscape(fmt.Sprint(greetingId)))

	query := url.Values{}
	if opts != nil {
		if opts.FormatId != nil {
			query.Set("formatId", *opts.FormatId)
		}
	}
	var out *GreetingMediaInfo
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGreetingUsersDownloadsOptions struct {
	FormatId *string
}

// GetGreetingUsersDownloads calls the GET /api/v2/greetings/{greetingId}/users/downloads endpoint.
// Download a user greeting recording
func GetGreetingUsersDownloads(
	ctx context.Context,
	c *client.Client,
	greetingId string,
	opts *GetGreetingUsersDownloadsOptions,
) (*GreetingMediaInfo, error) {
	path := "/api/v2/greetings/{greetingId}/users/downloads"
	path = strings.ReplaceAll(path, "{"+"greetingId"+"}", url.PathEscape(fmt.Sprint(greetingId)))

	query := url.Values{}
	if opts != nil {
		if opts.FormatId != nil {
			query.Set("formatId", *opts.FormatId)
		}
	}
	var out *GreetingMediaInfo
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGreetingsOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetGreetings calls the GET /api/v2/greetings endpoint.
// Gets an Organization's Greetings
func GetGreetings(
	ctx context.Context,
	c *client.Client,
	opts *GetGreetingsOptions,
) (*DomainEntityListing, error) {
	path := "/api/v2/greetings"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *DomainEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGreetingsDefaults calls the GET /api/v2/greetings/defaults endpoint.
// Get an Organization's DefaultGreetingList
func GetGreetingsDefaults(
	ctx context.Context,
	c *client.Client,
) (*DefaultGreetingList, error) {
	path := "/api/v2/greetings/defaults"

	query := url.Values{}
	var out *DefaultGreetingList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGroupGreetingsOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetGroupGreetings calls the GET /api/v2/groups/{groupId}/greetings endpoint.
// Get a list of the Group's Greetings
func GetGroupGreetings(
	ctx context.Context,
	c *client.Client,
	groupId string,
	opts *GetGroupGreetingsOptions,
) (*GreetingListing, error) {
	path := "/api/v2/groups/{groupId}/greetings"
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
	var out *GreetingListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGroupGreetingsDefaults calls the GET /api/v2/groups/{groupId}/greetings/defaults endpoint.
// Grabs the list of Default Greetings given a Group's ID
func GetGroupGreetingsDefaults(
	ctx context.Context,
	c *client.Client,
	groupId string,
) (*DefaultGreetingList, error) {
	path := "/api/v2/groups/{groupId}/greetings/defaults"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	var out *DefaultGreetingList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetUserGreetingsOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetUserGreetings calls the GET /api/v2/users/{userId}/greetings endpoint.
// Get a list of the User's Greetings
func GetUserGreetings(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetUserGreetingsOptions,
) (*DomainEntityListing, error) {
	path := "/api/v2/users/{userId}/greetings"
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
	var out *DomainEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserGreetingsDefaults calls the GET /api/v2/users/{userId}/greetings/defaults endpoint.
// Grabs the list of Default Greetings given a User's ID
func GetUserGreetingsDefaults(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*DefaultGreetingList, error) {
	path := "/api/v2/users/{userId}/greetings/defaults"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *DefaultGreetingList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGreetings calls the POST /api/v2/greetings endpoint.
// Create a Greeting for an Organization
func PostGreetings(
	ctx context.Context,
	c *client.Client,
	body *Greeting,
) (*Greeting, error) {
	path := "/api/v2/greetings"

	query := url.Values{}
	var out *Greeting
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGroupGreetings calls the POST /api/v2/groups/{groupId}/greetings endpoint.
// Creates a Greeting for a Group
func PostGroupGreetings(
	ctx context.Context,
	c *client.Client,
	groupId string,
	body *Greeting,
) (*Greeting, error) {
	path := "/api/v2/groups/{groupId}/greetings"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	var out *Greeting
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUserGreetings calls the POST /api/v2/users/{userId}/greetings endpoint.
// Creates a Greeting for a User
func PostUserGreetings(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *Greeting,
) (*Greeting, error) {
	path := "/api/v2/users/{userId}/greetings"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *Greeting
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutGreeting calls the PUT /api/v2/greetings/{greetingId} endpoint.
// Updates the Greeting with the given GreetingId
func PutGreeting(
	ctx context.Context,
	c *client.Client,
	greetingId string,
	body *Greeting,
) (*Greeting, error) {
	path := "/api/v2/greetings/{greetingId}"
	path = strings.ReplaceAll(path, "{"+"greetingId"+"}", url.PathEscape(fmt.Sprint(greetingId)))

	query := url.Values{}
	var out *Greeting
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutGreetingsDefaults calls the PUT /api/v2/greetings/defaults endpoint.
// Update an Organization's DefaultGreetingList
func PutGreetingsDefaults(
	ctx context.Context,
	c *client.Client,
	body *DefaultGreetingList,
) (*DefaultGreetingList, error) {
	path := "/api/v2/greetings/defaults"

	query := url.Values{}
	var out *DefaultGreetingList
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutGroupGreetingsDefaults calls the PUT /api/v2/groups/{groupId}/greetings/defaults endpoint.
// Updates the DefaultGreetingList of the specified Group
func PutGroupGreetingsDefaults(
	ctx context.Context,
	c *client.Client,
	groupId string,
	body *DefaultGreetingList,
) (*DefaultGreetingList, error) {
	path := "/api/v2/groups/{groupId}/greetings/defaults"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	var out *DefaultGreetingList
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutUserGreetingsDefaults calls the PUT /api/v2/users/{userId}/greetings/defaults endpoint.
// Updates the DefaultGreetingList of the specified User
func PutUserGreetingsDefaults(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *DefaultGreetingList,
) (*DefaultGreetingList, error) {
	path := "/api/v2/users/{userId}/greetings/defaults"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *DefaultGreetingList
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
