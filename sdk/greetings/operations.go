package greetings

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteGreeting: Deletes a Greeting with the given GreetingId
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

// GetGreeting: Get a Greeting with the given GreetingId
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

// GetGreetingDownloads: Download a organization greeting recording
func GetGreetingDownloads(
	ctx context.Context,
	c *client.Client,
	greetingId string,
	formatId string,
) (*GreetingMediaInfo, error) {
	path := "/api/v2/greetings/{greetingId}/downloads"
	path = strings.ReplaceAll(path, "{"+"greetingId"+"}", url.PathEscape(fmt.Sprint(greetingId)))

	query := url.Values{}
	if formatId != "" {
		query.Set("formatId", formatId)
	}
	var out *GreetingMediaInfo
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGreetingGroupsDownloads: Download a group greeting recording
func GetGreetingGroupsDownloads(
	ctx context.Context,
	c *client.Client,
	greetingId string,
	formatId string,
) (*GreetingMediaInfo, error) {
	path := "/api/v2/greetings/{greetingId}/groups/downloads"
	path = strings.ReplaceAll(path, "{"+"greetingId"+"}", url.PathEscape(fmt.Sprint(greetingId)))

	query := url.Values{}
	if formatId != "" {
		query.Set("formatId", formatId)
	}
	var out *GreetingMediaInfo
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGreetingMedia: Get media playback URI for this greeting
func GetGreetingMedia(
	ctx context.Context,
	c *client.Client,
	greetingId string,
	formatId string,
) (*GreetingMediaInfo, error) {
	path := "/api/v2/greetings/{greetingId}/media"
	path = strings.ReplaceAll(path, "{"+"greetingId"+"}", url.PathEscape(fmt.Sprint(greetingId)))

	query := url.Values{}
	if formatId != "" {
		query.Set("formatId", formatId)
	}
	var out *GreetingMediaInfo
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGreetingUsersDownloads: Download a user greeting recording
func GetGreetingUsersDownloads(
	ctx context.Context,
	c *client.Client,
	greetingId string,
	formatId string,
) (*GreetingMediaInfo, error) {
	path := "/api/v2/greetings/{greetingId}/users/downloads"
	path = strings.ReplaceAll(path, "{"+"greetingId"+"}", url.PathEscape(fmt.Sprint(greetingId)))

	query := url.Values{}
	if formatId != "" {
		query.Set("formatId", formatId)
	}
	var out *GreetingMediaInfo
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGreetings: Gets an Organization's Greetings
func GetGreetings(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
) (*DomainEntityListing, error) {
	path := "/api/v2/greetings"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *DomainEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGreetingsDefaults: Get an Organization's DefaultGreetingList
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

// GetGroupGreetings: Get a list of the Group's Greetings
func GetGroupGreetings(
	ctx context.Context,
	c *client.Client,
	groupId string,
	pageSize int,
	pageNumber int,
) (*GreetingListing, error) {
	path := "/api/v2/groups/{groupId}/greetings"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *GreetingListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGroupGreetingsDefaults: Grabs the list of Default Greetings given a Group's ID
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

// GetUserGreetings: Get a list of the User's Greetings
func GetUserGreetings(
	ctx context.Context,
	c *client.Client,
	userId string,
	pageSize int,
	pageNumber int,
) (*DomainEntityListing, error) {
	path := "/api/v2/users/{userId}/greetings"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *DomainEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserGreetingsDefaults: Grabs the list of Default Greetings given a User's ID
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

// PostGreetings: Create a Greeting for an Organization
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

// PostGroupGreetings: Creates a Greeting for a Group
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

// PostUserGreetings: Creates a Greeting for a User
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

// PutGreeting: Updates the Greeting with the given GreetingId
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

// PutGreetingsDefaults: Update an Organization's DefaultGreetingList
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

// PutGroupGreetingsDefaults: Updates the DefaultGreetingList of the specified Group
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

// PutUserGreetingsDefaults: Updates the DefaultGreetingList of the specified User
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
