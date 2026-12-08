package groups

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteGroup calls the DELETE /api/v2/groups/{groupId} endpoint.
// Delete group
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

// DeleteGroupMembers calls the DELETE /api/v2/groups/{groupId}/members endpoint.
// Remove members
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

// GetGroup calls the GET /api/v2/groups/{groupId} endpoint.
// Get group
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

// GetGroupIndividuals calls the GET /api/v2/groups/{groupId}/individuals endpoint.
// Get all individuals associated with the group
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

type GetGroupMembersOptions struct {
	PageSize   *int
	PageNumber *int
	SortOrder  *string
	Expand     []string
}

// GetGroupMembers calls the GET /api/v2/groups/{groupId}/members endpoint.
// Get group members, includes individuals, owners, and dynamically included people
func GetGroupMembers(
	ctx context.Context,
	c *client.Client,
	groupId string,
	opts *GetGroupMembersOptions,
) (*UserEntityListing, error) {
	path := "/api/v2/groups/{groupId}/members"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *UserEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGroupProfileOptions struct {
	Fields *string
}

// GetGroupProfile calls the GET /api/v2/groups/{groupId}/profile endpoint.
// Get group profile
//
// This api is deprecated. Use /api/v2/groups instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetGroupProfile(
	ctx context.Context,
	c *client.Client,
	groupId string,
	opts *GetGroupProfileOptions,
) (*GroupProfile, error) {
	path := "/api/v2/groups/{groupId}/profile"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	if opts != nil {
		if opts.Fields != nil {
			query.Set("fields", *opts.Fields)
		}
	}
	var out *GroupProfile
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGroupsOptions struct {
	PageSize   *int
	PageNumber *int
	Id         []string
	JabberId   []string
	SortOrder  *string
}

// GetGroups calls the GET /api/v2/groups endpoint.
// Get a group list
func GetGroups(
	ctx context.Context,
	c *client.Client,
	opts *GetGroupsOptions,
) (*GroupEntityListing, error) {
	path := "/api/v2/groups"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		for _, v := range opts.JabberId {
			if v != "" {
				query.Add("jabberId", v)
			}
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *GroupEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGroupsSearchOptions struct {
	Expand []string
}

// GetGroupsSearch calls the GET /api/v2/groups/search endpoint.
// Search groups using the q64 value returned from a previous search
func GetGroupsSearch(
	ctx context.Context,
	c *client.Client,
	q64 string,
	opts *GetGroupsSearchOptions,
) (*GroupsSearchResponse, error) {
	path := "/api/v2/groups/search"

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
	var out *GroupsSearchResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetProfilesGroupsOptions struct {
	PageSize   *int
	PageNumber *int
	Id         []string
	JabberId   []string
	SortOrder  *string
}

// GetProfilesGroups calls the GET /api/v2/profiles/groups endpoint.
// Get group profile listing
//
// This api is deprecated. Use /api/v2/groups instead.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetProfilesGroups(
	ctx context.Context,
	c *client.Client,
	opts *GetProfilesGroupsOptions,
) (*GroupProfileEntityListing, error) {
	path := "/api/v2/profiles/groups"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		for _, v := range opts.JabberId {
			if v != "" {
				query.Add("jabberId", v)
			}
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *GroupProfileEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGroupMembers calls the POST /api/v2/groups/{groupId}/members endpoint.
// Add members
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

// PostGroups calls the POST /api/v2/groups endpoint.
// Create a group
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

// PostGroupsSearch calls the POST /api/v2/groups/search endpoint.
// Search groups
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

// PutGroup calls the PUT /api/v2/groups/{groupId} endpoint.
// Update group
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
