package teams

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteTeam calls the DELETE /api/v2/teams/{teamId} endpoint.
// Delete team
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

// DeleteTeamMembers calls the DELETE /api/v2/teams/{teamId}/members endpoint.
// Delete team members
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

type GetTeamOptions struct {
	Expand *string
}

// GetTeam calls the GET /api/v2/teams/{teamId} endpoint.
// Get team
func GetTeam(
	ctx context.Context,
	c *client.Client,
	teamId string,
	opts *GetTeamOptions,
) (*Team, error) {
	path := "/api/v2/teams/{teamId}"
	path = strings.ReplaceAll(path, "{"+"teamId"+"}", url.PathEscape(fmt.Sprint(teamId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *Team
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTeamMembersOptions struct {
	PageSize *int
	Before   *string
	After    *string
	Expand   *string
}

// GetTeamMembers calls the GET /api/v2/teams/{teamId}/members endpoint.
// Get team membership
func GetTeamMembers(
	ctx context.Context,
	c *client.Client,
	teamId string,
	opts *GetTeamMembersOptions,
) (*TeamMemberEntityListing, error) {
	path := "/api/v2/teams/{teamId}/members"
	path = strings.ReplaceAll(path, "{"+"teamId"+"}", url.PathEscape(fmt.Sprint(teamId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Before != nil {
			query.Set("before", *opts.Before)
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *TeamMemberEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTeamsOptions struct {
	PageSize *int
	Name     *string
	After    *string
	Before   *string
	Expand   *string
}

// GetTeams calls the GET /api/v2/teams endpoint.
// Get Team listing
func GetTeams(
	ctx context.Context,
	c *client.Client,
	opts *GetTeamsOptions,
) (*TeamEntityListing, error) {
	path := "/api/v2/teams"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.Before != nil {
			query.Set("before", *opts.Before)
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *TeamEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchTeam calls the PATCH /api/v2/teams/{teamId} endpoint.
// Update team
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

// PostTeamMembers calls the POST /api/v2/teams/{teamId}/members endpoint.
// Add team members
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

// PostTeams calls the POST /api/v2/teams endpoint.
// Create a team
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

// PostTeamsSearch calls the POST /api/v2/teams/search endpoint.
// Search resources.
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
