package teams

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteTeam: Delete team
func DeleteTeam(
	ctx context.Context,
	c *client.Client,
	teamId string,
) error {
	path := "/api/v2/teams/{teamId}"
	path = strings.ReplaceAll(path, "{"+"teamId"+"}", url.PathEscape(fmt.Sprint(teamId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTeamMembers: Delete team members
func DeleteTeamMembers(
	ctx context.Context,
	c *client.Client,
	teamId string,
	id string,
) error {
	path := "/api/v2/teams/{teamId}/members"
	path = strings.ReplaceAll(path, "{"+"teamId"+"}", url.PathEscape(fmt.Sprint(teamId)))

	query := url.Values{}
	if id != "" {
		query.Set("id", id)
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetTeam: Get team
func GetTeam(
	ctx context.Context,
	c *client.Client,
	teamId string,
	expand string,
) (*Team, error) {
	path := "/api/v2/teams/{teamId}"
	path = strings.ReplaceAll(path, "{"+"teamId"+"}", url.PathEscape(fmt.Sprint(teamId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *Team
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTeamMembers: Get team membership
func GetTeamMembers(
	ctx context.Context,
	c *client.Client,
	teamId string,
	pageSize int,
	before string,
	after string,
	expand string,
) (*TeamMemberEntityListing, error) {
	path := "/api/v2/teams/{teamId}/members"
	path = strings.ReplaceAll(path, "{"+"teamId"+"}", url.PathEscape(fmt.Sprint(teamId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	if before != "" {
		query.Set("before", before)
	}
	if after != "" {
		query.Set("after", after)
	}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *TeamMemberEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTeams: Get Team listing
func GetTeams(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	name string,
	after string,
	before string,
	expand string,
) (*TeamEntityListing, error) {
	path := "/api/v2/teams"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	if name != "" {
		query.Set("name", name)
	}
	if after != "" {
		query.Set("after", after)
	}
	if before != "" {
		query.Set("before", before)
	}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *TeamEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchTeam: Update team
func PatchTeam(
	ctx context.Context,
	c *client.Client,
	teamId string,
	body *Team,
) (*Team, error) {
	path := "/api/v2/teams/{teamId}"
	path = strings.ReplaceAll(path, "{"+"teamId"+"}", url.PathEscape(fmt.Sprint(teamId)))

	query := url.Values{}
	var out *Team
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTeamMembers: Add team members
func PostTeamMembers(
	ctx context.Context,
	c *client.Client,
	teamId string,
	body *TeamMembers,
) (*TeamMemberAddListingResponse, error) {
	path := "/api/v2/teams/{teamId}/members"
	path = strings.ReplaceAll(path, "{"+"teamId"+"}", url.PathEscape(fmt.Sprint(teamId)))

	query := url.Values{}
	var out *TeamMemberAddListingResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTeams: Create a team
func PostTeams(
	ctx context.Context,
	c *client.Client,
	body *Team,
) (*Team, error) {
	path := "/api/v2/teams"

	query := url.Values{}
	var out *Team
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTeamsSearch: Search resources.
func PostTeamsSearch(
	ctx context.Context,
	c *client.Client,
	body *TeamSearchRequest,
) (*TeamsSearchResponse, error) {
	path := "/api/v2/teams/search"

	query := url.Values{}
	var out *TeamsSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
