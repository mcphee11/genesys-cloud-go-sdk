package groups

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteGroup: Delete group
func DeleteGroup(
	ctx context.Context,
	c *client.Client,
	groupId string,
) error {
	path := "/api/v2/groups/{groupId}"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteGroupMembers: Remove members
func DeleteGroupMembers(
	ctx context.Context,
	c *client.Client,
	groupId string,
	ids string,
) (*Empty, error) {
	path := "/api/v2/groups/{groupId}/members"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	if ids != "" {
		query.Set("ids", ids)
	}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGroup: Get group
func GetGroup(
	ctx context.Context,
	c *client.Client,
	groupId string,
) (*Group, error) {
	path := "/api/v2/groups/{groupId}"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	var out *Group
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGroupIndividuals: Get all individuals associated with the group
func GetGroupIndividuals(
	ctx context.Context,
	c *client.Client,
	groupId string,
) (*UserEntityListing, error) {
	path := "/api/v2/groups/{groupId}/individuals"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	var out *UserEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGroupMembers: Get group members, includes individuals, owners, and dynamically included people
func GetGroupMembers(
	ctx context.Context,
	c *client.Client,
	groupId string,
	pageSize int,
	pageNumber int,
	sortOrder string,
	expand []string,
) (*UserEntityListing, error) {
	path := "/api/v2/groups/{groupId}/members"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *UserEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGroupProfile: Get group profile
func GetGroupProfile(
	ctx context.Context,
	c *client.Client,
	groupId string,
	fields string,
) (*GroupProfile, error) {
	path := "/api/v2/groups/{groupId}/profile"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	if fields != "" {
		query.Set("fields", fields)
	}
	var out *GroupProfile
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGroups: Get a group list
func GetGroups(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	id []string,
	jabberId []string,
	sortOrder string,
) (*GroupEntityListing, error) {
	path := "/api/v2/groups"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	for _, v := range jabberId {
		if v != "" {
			query.Add("jabberId", v)
		}
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *GroupEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGroupsSearch: Search groups using the q64 value returned from a previous search
func GetGroupsSearch(
	ctx context.Context,
	c *client.Client,
	q64 string,
	expand []string,
) (*GroupsSearchResponse, error) {
	path := "/api/v2/groups/search"

	query := url.Values{}
	if q64 != "" {
		query.Set("q64", q64)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *GroupsSearchResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetProfilesGroups: Get group profile listing
func GetProfilesGroups(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	id []string,
	jabberId []string,
	sortOrder string,
) (*GroupProfileEntityListing, error) {
	path := "/api/v2/profiles/groups"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	for _, v := range jabberId {
		if v != "" {
			query.Add("jabberId", v)
		}
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *GroupProfileEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGroupMembers: Add members
func PostGroupMembers(
	ctx context.Context,
	c *client.Client,
	groupId string,
	body *GroupMembersUpdate,
) (*Empty, error) {
	path := "/api/v2/groups/{groupId}/members"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGroups: Create a group
func PostGroups(
	ctx context.Context,
	c *client.Client,
	body *GroupCreate,
) (*Group, error) {
	path := "/api/v2/groups"

	query := url.Values{}
	var out *Group
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGroupsSearch: Search groups
func PostGroupsSearch(
	ctx context.Context,
	c *client.Client,
	body *GroupSearchRequest,
) (*GroupsSearchResponse, error) {
	path := "/api/v2/groups/search"

	query := url.Values{}
	var out *GroupsSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutGroup: Update group
func PutGroup(
	ctx context.Context,
	c *client.Client,
	groupId string,
	body *GroupUpdate,
) (*Group, error) {
	path := "/api/v2/groups/{groupId}"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	var out *Group
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
