package organizationauthorization

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteOrgauthorizationTrustee calls the DELETE /api/v2/orgauthorization/trustees/{trusteeOrgId} endpoint.
// Delete Org Trust
func DeleteOrgauthorizationTrustee(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
) error {
	path := "/api/v2/orgauthorization/trustees/{trusteeOrgId}"
	path = strings.ReplaceAll(path, "{"+"trusteeOrgId"+"}", url.PathEscape(fmt.Sprint(trusteeOrgId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOrgauthorizationTrusteeCloneduser calls the DELETE /api/v2/orgauthorization/trustees/{trusteeOrgId}/clonedusers/{trusteeUserId} endpoint.
// Deletes cloned user
func DeleteOrgauthorizationTrusteeCloneduser(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
	trusteeUserId string,
) error {
	path := "/api/v2/orgauthorization/trustees/{trusteeOrgId}/clonedusers/{trusteeUserId}"
	path = strings.ReplaceAll(path, "{"+"trusteeOrgId"+"}", url.PathEscape(fmt.Sprint(trusteeOrgId)))
	path = strings.ReplaceAll(path, "{"+"trusteeUserId"+"}", url.PathEscape(fmt.Sprint(trusteeUserId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOrgauthorizationTrusteeGroup calls the DELETE /api/v2/orgauthorization/trustees/{trusteeOrgId}/groups/{trusteeGroupId} endpoint.
// Delete Trustee Group
func DeleteOrgauthorizationTrusteeGroup(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
	trusteeGroupId string,
) error {
	path := "/api/v2/orgauthorization/trustees/{trusteeOrgId}/groups/{trusteeGroupId}"
	path = strings.ReplaceAll(path, "{"+"trusteeOrgId"+"}", url.PathEscape(fmt.Sprint(trusteeOrgId)))
	path = strings.ReplaceAll(path, "{"+"trusteeGroupId"+"}", url.PathEscape(fmt.Sprint(trusteeGroupId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOrgauthorizationTrusteeGroupRoles calls the DELETE /api/v2/orgauthorization/trustees/{trusteeOrgId}/groups/{trusteeGroupId}/roles endpoint.
// Delete Trustee Group Roles
func DeleteOrgauthorizationTrusteeGroupRoles(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
	trusteeGroupId string,
) error {
	path := "/api/v2/orgauthorization/trustees/{trusteeOrgId}/groups/{trusteeGroupId}/roles"
	path = strings.ReplaceAll(path, "{"+"trusteeOrgId"+"}", url.PathEscape(fmt.Sprint(trusteeOrgId)))
	path = strings.ReplaceAll(path, "{"+"trusteeGroupId"+"}", url.PathEscape(fmt.Sprint(trusteeGroupId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOrgauthorizationTrusteeUser calls the DELETE /api/v2/orgauthorization/trustees/{trusteeOrgId}/users/{trusteeUserId} endpoint.
// Delete Trustee User
func DeleteOrgauthorizationTrusteeUser(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
	trusteeUserId string,
) error {
	path := "/api/v2/orgauthorization/trustees/{trusteeOrgId}/users/{trusteeUserId}"
	path = strings.ReplaceAll(path, "{"+"trusteeOrgId"+"}", url.PathEscape(fmt.Sprint(trusteeOrgId)))
	path = strings.ReplaceAll(path, "{"+"trusteeUserId"+"}", url.PathEscape(fmt.Sprint(trusteeUserId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOrgauthorizationTrusteeUserRoles calls the DELETE /api/v2/orgauthorization/trustees/{trusteeOrgId}/users/{trusteeUserId}/roles endpoint.
// Delete Trustee User Roles
func DeleteOrgauthorizationTrusteeUserRoles(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
	trusteeUserId string,
) error {
	path := "/api/v2/orgauthorization/trustees/{trusteeOrgId}/users/{trusteeUserId}/roles"
	path = strings.ReplaceAll(path, "{"+"trusteeOrgId"+"}", url.PathEscape(fmt.Sprint(trusteeOrgId)))
	path = strings.ReplaceAll(path, "{"+"trusteeUserId"+"}", url.PathEscape(fmt.Sprint(trusteeUserId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOrgauthorizationTrustor calls the DELETE /api/v2/orgauthorization/trustors/{trustorOrgId} endpoint.
// Delete Org Trust
func DeleteOrgauthorizationTrustor(
	ctx context.Context,
	c *client.Client,
	trustorOrgId string,
) error {
	path := "/api/v2/orgauthorization/trustors/{trustorOrgId}"
	path = strings.ReplaceAll(path, "{"+"trustorOrgId"+"}", url.PathEscape(fmt.Sprint(trustorOrgId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOrgauthorizationTrustorCloneduser calls the DELETE /api/v2/orgauthorization/trustors/{trustorOrgId}/clonedusers/{trusteeUserId} endpoint.
// Delete Cloned User
func DeleteOrgauthorizationTrustorCloneduser(
	ctx context.Context,
	c *client.Client,
	trustorOrgId string,
	trusteeUserId string,
) error {
	path := "/api/v2/orgauthorization/trustors/{trustorOrgId}/clonedusers/{trusteeUserId}"
	path = strings.ReplaceAll(path, "{"+"trustorOrgId"+"}", url.PathEscape(fmt.Sprint(trustorOrgId)))
	path = strings.ReplaceAll(path, "{"+"trusteeUserId"+"}", url.PathEscape(fmt.Sprint(trusteeUserId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOrgauthorizationTrustorGroup calls the DELETE /api/v2/orgauthorization/trustors/{trustorOrgId}/groups/{trustorGroupId} endpoint.
// Delete Trustee Group
func DeleteOrgauthorizationTrustorGroup(
	ctx context.Context,
	c *client.Client,
	trustorOrgId string,
	trustorGroupId string,
) error {
	path := "/api/v2/orgauthorization/trustors/{trustorOrgId}/groups/{trustorGroupId}"
	path = strings.ReplaceAll(path, "{"+"trustorOrgId"+"}", url.PathEscape(fmt.Sprint(trustorOrgId)))
	path = strings.ReplaceAll(path, "{"+"trustorGroupId"+"}", url.PathEscape(fmt.Sprint(trustorGroupId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOrgauthorizationTrustorUser calls the DELETE /api/v2/orgauthorization/trustors/{trustorOrgId}/users/{trusteeUserId} endpoint.
// Delete Trustee User
func DeleteOrgauthorizationTrustorUser(
	ctx context.Context,
	c *client.Client,
	trustorOrgId string,
	trusteeUserId string,
) error {
	path := "/api/v2/orgauthorization/trustors/{trustorOrgId}/users/{trusteeUserId}"
	path = strings.ReplaceAll(path, "{"+"trustorOrgId"+"}", url.PathEscape(fmt.Sprint(trustorOrgId)))
	path = strings.ReplaceAll(path, "{"+"trusteeUserId"+"}", url.PathEscape(fmt.Sprint(trusteeUserId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetOrgauthorizationPairing calls the GET /api/v2/orgauthorization/pairings/{pairingId} endpoint.
// Get Pairing Info
func GetOrgauthorizationPairing(
	ctx context.Context,
	c *client.Client,
	pairingId string,
) (*TrustRequest, error) {
	path := "/api/v2/orgauthorization/pairings/{pairingId}"
	path = strings.ReplaceAll(path, "{"+"pairingId"+"}", url.PathEscape(fmt.Sprint(pairingId)))

	query := url.Values{}
	var out *TrustRequest
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrgauthorizationTrustee calls the GET /api/v2/orgauthorization/trustees/{trusteeOrgId} endpoint.
// Get Org Trust
func GetOrgauthorizationTrustee(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
) (*Trustee, error) {
	path := "/api/v2/orgauthorization/trustees/{trusteeOrgId}"
	path = strings.ReplaceAll(path, "{"+"trusteeOrgId"+"}", url.PathEscape(fmt.Sprint(trusteeOrgId)))

	query := url.Values{}
	var out *Trustee
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrgauthorizationTrusteeClonedusers calls the GET /api/v2/orgauthorization/trustees/{trusteeOrgId}/clonedusers endpoint.
// The list of cloned users from the trustee organization (i.e. users with a native user record).
//
// There can be no more than 5 cloned users per organization, so results are represented as simple list and not paged
func GetOrgauthorizationTrusteeClonedusers(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
) (*ClonedUserEntityListing, error) {
	path := "/api/v2/orgauthorization/trustees/{trusteeOrgId}/clonedusers"
	path = strings.ReplaceAll(path, "{"+"trusteeOrgId"+"}", url.PathEscape(fmt.Sprint(trusteeOrgId)))

	query := url.Values{}
	var out *ClonedUserEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrgauthorizationTrusteeGroup calls the GET /api/v2/orgauthorization/trustees/{trusteeOrgId}/groups/{trusteeGroupId} endpoint.
// Get Trustee Group
func GetOrgauthorizationTrusteeGroup(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
	trusteeGroupId string,
) (*TrustGroup, error) {
	path := "/api/v2/orgauthorization/trustees/{trusteeOrgId}/groups/{trusteeGroupId}"
	path = strings.ReplaceAll(path, "{"+"trusteeOrgId"+"}", url.PathEscape(fmt.Sprint(trusteeOrgId)))
	path = strings.ReplaceAll(path, "{"+"trusteeGroupId"+"}", url.PathEscape(fmt.Sprint(trusteeGroupId)))

	query := url.Values{}
	var out *TrustGroup
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrgauthorizationTrusteeGroupRoles calls the GET /api/v2/orgauthorization/trustees/{trusteeOrgId}/groups/{trusteeGroupId}/roles endpoint.
// Get Trustee Group Roles
func GetOrgauthorizationTrusteeGroupRoles(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
	trusteeGroupId string,
) (*UserAuthorization, error) {
	path := "/api/v2/orgauthorization/trustees/{trusteeOrgId}/groups/{trusteeGroupId}/roles"
	path = strings.ReplaceAll(path, "{"+"trusteeOrgId"+"}", url.PathEscape(fmt.Sprint(trusteeOrgId)))
	path = strings.ReplaceAll(path, "{"+"trusteeGroupId"+"}", url.PathEscape(fmt.Sprint(trusteeGroupId)))

	query := url.Values{}
	var out *UserAuthorization
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetOrgauthorizationTrusteeGroupsOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetOrgauthorizationTrusteeGroups calls the GET /api/v2/orgauthorization/trustees/{trusteeOrgId}/groups endpoint.
// The list of trustee groups for this organization (i.e. groups granted access to this organization).
func GetOrgauthorizationTrusteeGroups(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
	opts *GetOrgauthorizationTrusteeGroupsOptions,
) (*TrustGroupEntityListing, error) {
	path := "/api/v2/orgauthorization/trustees/{trusteeOrgId}/groups"
	path = strings.ReplaceAll(path, "{"+"trusteeOrgId"+"}", url.PathEscape(fmt.Sprint(trusteeOrgId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *TrustGroupEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrgauthorizationTrusteeGroupsAllPages fetches all pages from GetOrgauthorizationTrusteeGroups and concatenates Entities into a single *TrustGroupEntityListing.
func GetOrgauthorizationTrusteeGroupsAllPages(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
	opts *GetOrgauthorizationTrusteeGroupsOptions,
) (*TrustGroupEntityListing, error) {
	var reqOpts GetOrgauthorizationTrusteeGroupsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOrgauthorizationTrusteeGroups(
		ctx,
		c,
		trusteeOrgId,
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

		nextPage, err := GetOrgauthorizationTrusteeGroups(
			ctx,
			c,
			trusteeOrgId,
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

// GetOrgauthorizationTrusteeUser calls the GET /api/v2/orgauthorization/trustees/{trusteeOrgId}/users/{trusteeUserId} endpoint.
// Get Trustee User
func GetOrgauthorizationTrusteeUser(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
	trusteeUserId string,
) (*TrustUser, error) {
	path := "/api/v2/orgauthorization/trustees/{trusteeOrgId}/users/{trusteeUserId}"
	path = strings.ReplaceAll(path, "{"+"trusteeOrgId"+"}", url.PathEscape(fmt.Sprint(trusteeOrgId)))
	path = strings.ReplaceAll(path, "{"+"trusteeUserId"+"}", url.PathEscape(fmt.Sprint(trusteeUserId)))

	query := url.Values{}
	var out *TrustUser
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrgauthorizationTrusteeUserRoles calls the GET /api/v2/orgauthorization/trustees/{trusteeOrgId}/users/{trusteeUserId}/roles endpoint.
// Get Trustee User Roles
func GetOrgauthorizationTrusteeUserRoles(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
	trusteeUserId string,
) (*UserAuthorization, error) {
	path := "/api/v2/orgauthorization/trustees/{trusteeOrgId}/users/{trusteeUserId}/roles"
	path = strings.ReplaceAll(path, "{"+"trusteeOrgId"+"}", url.PathEscape(fmt.Sprint(trusteeOrgId)))
	path = strings.ReplaceAll(path, "{"+"trusteeUserId"+"}", url.PathEscape(fmt.Sprint(trusteeUserId)))

	query := url.Values{}
	var out *UserAuthorization
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetOrgauthorizationTrusteeUsersOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetOrgauthorizationTrusteeUsers calls the GET /api/v2/orgauthorization/trustees/{trusteeOrgId}/users endpoint.
// The list of trustee users for this organization (i.e. users granted access to this organization).
func GetOrgauthorizationTrusteeUsers(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
	opts *GetOrgauthorizationTrusteeUsersOptions,
) (*TrustUserEntityListing, error) {
	path := "/api/v2/orgauthorization/trustees/{trusteeOrgId}/users"
	path = strings.ReplaceAll(path, "{"+"trusteeOrgId"+"}", url.PathEscape(fmt.Sprint(trusteeOrgId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *TrustUserEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrgauthorizationTrusteeUsersAllPages fetches all pages from GetOrgauthorizationTrusteeUsers and concatenates Entities into a single *TrustUserEntityListing.
func GetOrgauthorizationTrusteeUsersAllPages(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
	opts *GetOrgauthorizationTrusteeUsersOptions,
) (*TrustUserEntityListing, error) {
	var reqOpts GetOrgauthorizationTrusteeUsersOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOrgauthorizationTrusteeUsers(
		ctx,
		c,
		trusteeOrgId,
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

		nextPage, err := GetOrgauthorizationTrusteeUsers(
			ctx,
			c,
			trusteeOrgId,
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

type GetOrgauthorizationTrusteesOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetOrgauthorizationTrustees calls the GET /api/v2/orgauthorization/trustees endpoint.
// The list of trustees for this organization (i.e. organizations granted access to this organization).
func GetOrgauthorizationTrustees(
	ctx context.Context,
	c *client.Client,
	opts *GetOrgauthorizationTrusteesOptions,
) (*TrustEntityListing, error) {
	path := "/api/v2/orgauthorization/trustees"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *TrustEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrgauthorizationTrusteesAllPages fetches all pages from GetOrgauthorizationTrustees and concatenates Entities into a single *TrustEntityListing.
func GetOrgauthorizationTrusteesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOrgauthorizationTrusteesOptions,
) (*TrustEntityListing, error) {
	var reqOpts GetOrgauthorizationTrusteesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOrgauthorizationTrustees(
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

		nextPage, err := GetOrgauthorizationTrustees(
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

// GetOrgauthorizationTrusteesCare calls the GET /api/v2/orgauthorization/trustees/care endpoint.
// Get Customer Care organization ids.
func GetOrgauthorizationTrusteesCare(
	ctx context.Context,
	c *client.Client,
) (*TrusteeReferenceList, error) {
	path := "/api/v2/orgauthorization/trustees/care"

	query := url.Values{}
	var out *TrusteeReferenceList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrgauthorizationTrusteesDefault calls the GET /api/v2/orgauthorization/trustees/default endpoint.
// Get organization authorization trust with Customer Care, if one exists.
func GetOrgauthorizationTrusteesDefault(
	ctx context.Context,
	c *client.Client,
) (*Trustee, error) {
	path := "/api/v2/orgauthorization/trustees/default"

	query := url.Values{}
	var out *Trustee
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrgauthorizationTrustor calls the GET /api/v2/orgauthorization/trustors/{trustorOrgId} endpoint.
// Get Org Trust
func GetOrgauthorizationTrustor(
	ctx context.Context,
	c *client.Client,
	trustorOrgId string,
) (*Trustor, error) {
	path := "/api/v2/orgauthorization/trustors/{trustorOrgId}"
	path = strings.ReplaceAll(path, "{"+"trustorOrgId"+"}", url.PathEscape(fmt.Sprint(trustorOrgId)))

	query := url.Values{}
	var out *Trustor
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrgauthorizationTrustorCloneduser calls the GET /api/v2/orgauthorization/trustors/{trustorOrgId}/clonedusers/{trusteeUserId} endpoint.
// Get Cloned User
func GetOrgauthorizationTrustorCloneduser(
	ctx context.Context,
	c *client.Client,
	trustorOrgId string,
	trusteeUserId string,
) (*ClonedUser, error) {
	path := "/api/v2/orgauthorization/trustors/{trustorOrgId}/clonedusers/{trusteeUserId}"
	path = strings.ReplaceAll(path, "{"+"trustorOrgId"+"}", url.PathEscape(fmt.Sprint(trustorOrgId)))
	path = strings.ReplaceAll(path, "{"+"trusteeUserId"+"}", url.PathEscape(fmt.Sprint(trusteeUserId)))

	query := url.Values{}
	var out *ClonedUser
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrgauthorizationTrustorClonedusers calls the GET /api/v2/orgauthorization/trustors/{trustorOrgId}/clonedusers endpoint.
// The list of cloned users in the trustor organization (i.e. users with a native user record).
func GetOrgauthorizationTrustorClonedusers(
	ctx context.Context,
	c *client.Client,
	trustorOrgId string,
) (*ClonedUserEntityListing, error) {
	path := "/api/v2/orgauthorization/trustors/{trustorOrgId}/clonedusers"
	path = strings.ReplaceAll(path, "{"+"trustorOrgId"+"}", url.PathEscape(fmt.Sprint(trustorOrgId)))

	query := url.Values{}
	var out *ClonedUserEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrgauthorizationTrustorGroup calls the GET /api/v2/orgauthorization/trustors/{trustorOrgId}/groups/{trustorGroupId} endpoint.
// Get Trustee Group
func GetOrgauthorizationTrustorGroup(
	ctx context.Context,
	c *client.Client,
	trustorOrgId string,
	trustorGroupId string,
) (*TrustGroup, error) {
	path := "/api/v2/orgauthorization/trustors/{trustorOrgId}/groups/{trustorGroupId}"
	path = strings.ReplaceAll(path, "{"+"trustorOrgId"+"}", url.PathEscape(fmt.Sprint(trustorOrgId)))
	path = strings.ReplaceAll(path, "{"+"trustorGroupId"+"}", url.PathEscape(fmt.Sprint(trustorGroupId)))

	query := url.Values{}
	var out *TrustGroup
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetOrgauthorizationTrustorGroupsOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetOrgauthorizationTrustorGroups calls the GET /api/v2/orgauthorization/trustors/{trustorOrgId}/groups endpoint.
// The list of groups in the trustor organization (i.e. groups granted access).
func GetOrgauthorizationTrustorGroups(
	ctx context.Context,
	c *client.Client,
	trustorOrgId string,
	opts *GetOrgauthorizationTrustorGroupsOptions,
) (*TrustGroupEntityListing, error) {
	path := "/api/v2/orgauthorization/trustors/{trustorOrgId}/groups"
	path = strings.ReplaceAll(path, "{"+"trustorOrgId"+"}", url.PathEscape(fmt.Sprint(trustorOrgId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *TrustGroupEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrgauthorizationTrustorGroupsAllPages fetches all pages from GetOrgauthorizationTrustorGroups and concatenates Entities into a single *TrustGroupEntityListing.
func GetOrgauthorizationTrustorGroupsAllPages(
	ctx context.Context,
	c *client.Client,
	trustorOrgId string,
	opts *GetOrgauthorizationTrustorGroupsOptions,
) (*TrustGroupEntityListing, error) {
	var reqOpts GetOrgauthorizationTrustorGroupsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOrgauthorizationTrustorGroups(
		ctx,
		c,
		trustorOrgId,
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

		nextPage, err := GetOrgauthorizationTrustorGroups(
			ctx,
			c,
			trustorOrgId,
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

// GetOrgauthorizationTrustorUser calls the GET /api/v2/orgauthorization/trustors/{trustorOrgId}/users/{trusteeUserId} endpoint.
// Get Trustee User
func GetOrgauthorizationTrustorUser(
	ctx context.Context,
	c *client.Client,
	trustorOrgId string,
	trusteeUserId string,
) (*TrustUser, error) {
	path := "/api/v2/orgauthorization/trustors/{trustorOrgId}/users/{trusteeUserId}"
	path = strings.ReplaceAll(path, "{"+"trustorOrgId"+"}", url.PathEscape(fmt.Sprint(trustorOrgId)))
	path = strings.ReplaceAll(path, "{"+"trusteeUserId"+"}", url.PathEscape(fmt.Sprint(trusteeUserId)))

	query := url.Values{}
	var out *TrustUser
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetOrgauthorizationTrustorUsersOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetOrgauthorizationTrustorUsers calls the GET /api/v2/orgauthorization/trustors/{trustorOrgId}/users endpoint.
// The list of users in the trustor organization (i.e. users granted access).
func GetOrgauthorizationTrustorUsers(
	ctx context.Context,
	c *client.Client,
	trustorOrgId string,
	opts *GetOrgauthorizationTrustorUsersOptions,
) (*TrustUserEntityListing, error) {
	path := "/api/v2/orgauthorization/trustors/{trustorOrgId}/users"
	path = strings.ReplaceAll(path, "{"+"trustorOrgId"+"}", url.PathEscape(fmt.Sprint(trustorOrgId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *TrustUserEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrgauthorizationTrustorUsersAllPages fetches all pages from GetOrgauthorizationTrustorUsers and concatenates Entities into a single *TrustUserEntityListing.
func GetOrgauthorizationTrustorUsersAllPages(
	ctx context.Context,
	c *client.Client,
	trustorOrgId string,
	opts *GetOrgauthorizationTrustorUsersOptions,
) (*TrustUserEntityListing, error) {
	var reqOpts GetOrgauthorizationTrustorUsersOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOrgauthorizationTrustorUsers(
		ctx,
		c,
		trustorOrgId,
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

		nextPage, err := GetOrgauthorizationTrustorUsers(
			ctx,
			c,
			trustorOrgId,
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

type GetOrgauthorizationTrustorsOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetOrgauthorizationTrustors calls the GET /api/v2/orgauthorization/trustors endpoint.
// The list of organizations that have authorized/trusted your organization.
func GetOrgauthorizationTrustors(
	ctx context.Context,
	c *client.Client,
	opts *GetOrgauthorizationTrustorsOptions,
) (*TrustorEntityListing, error) {
	path := "/api/v2/orgauthorization/trustors"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *TrustorEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrgauthorizationTrustorsAllPages fetches all pages from GetOrgauthorizationTrustors and concatenates Entities into a single *TrustorEntityListing.
func GetOrgauthorizationTrustorsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOrgauthorizationTrustorsOptions,
) (*TrustorEntityListing, error) {
	var reqOpts GetOrgauthorizationTrustorsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOrgauthorizationTrustors(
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

		nextPage, err := GetOrgauthorizationTrustors(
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

// PostOrgauthorizationPairings calls the POST /api/v2/orgauthorization/pairings endpoint.
// A pairing id is created by the trustee and given to the trustor to create a trust.
func PostOrgauthorizationPairings(
	ctx context.Context,
	c *client.Client,
	body *TrustRequestCreate,
) (*TrustRequest, error) {
	path := "/api/v2/orgauthorization/pairings"

	query := url.Values{}
	var out *TrustRequest
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOrgauthorizationTrusteeGroups calls the POST /api/v2/orgauthorization/trustees/{trusteeOrgId}/groups endpoint.
// Add a group to the trust.
func PostOrgauthorizationTrusteeGroups(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
	body *TrustMemberCreate,
) (*TrustGroup, error) {
	path := "/api/v2/orgauthorization/trustees/{trusteeOrgId}/groups"
	path = strings.ReplaceAll(path, "{"+"trusteeOrgId"+"}", url.PathEscape(fmt.Sprint(trusteeOrgId)))

	query := url.Values{}
	var out *TrustGroup
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOrgauthorizationTrusteeUsers calls the POST /api/v2/orgauthorization/trustees/{trusteeOrgId}/users endpoint.
// Add a user to the trust.
func PostOrgauthorizationTrusteeUsers(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
	body *TrustMemberCreate,
) (*TrustUser, error) {
	path := "/api/v2/orgauthorization/trustees/{trusteeOrgId}/users"
	path = strings.ReplaceAll(path, "{"+"trusteeOrgId"+"}", url.PathEscape(fmt.Sprint(trusteeOrgId)))

	query := url.Values{}
	var out *TrustUser
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOrgauthorizationTrustees calls the POST /api/v2/orgauthorization/trustees endpoint.
// Create a new organization authorization trust. This is required to grant other organizations access to your organization.
func PostOrgauthorizationTrustees(
	ctx context.Context,
	c *client.Client,
	body *TrustCreate,
) (*Trustee, error) {
	path := "/api/v2/orgauthorization/trustees"

	query := url.Values{}
	var out *Trustee
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostOrgauthorizationTrusteesAuditsOptions struct {
	PageSize   *int
	PageNumber *int
	SortBy     *string
	SortOrder  *string
}

// PostOrgauthorizationTrusteesAudits calls the POST /api/v2/orgauthorization/trustees/audits endpoint.
// Get Org Trustee Audits
func PostOrgauthorizationTrusteesAudits(
	ctx context.Context,
	c *client.Client,
	body *TrusteeAuditQueryRequest,
	opts *PostOrgauthorizationTrusteesAuditsOptions,
) (*AuditQueryResponse, error) {
	path := "/api/v2/orgauthorization/trustees/audits"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *AuditQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostOrgauthorizationTrusteesCareOptions struct {
	AssignDefaultRole      *bool
	AutoExpire             *bool
	AssignFullAccess       *bool
	AllowTrustedUserAccess *bool
}

// PostOrgauthorizationTrusteesCare calls the POST /api/v2/orgauthorization/trustees/care endpoint.
// Create a new organization authorization trust with Customer Care. This is required to grant your regional Customer Care organization access to your organization.
func PostOrgauthorizationTrusteesCare(
	ctx context.Context,
	c *client.Client,
	opts *PostOrgauthorizationTrusteesCareOptions,
) (*TrustEntityListing, error) {
	path := "/api/v2/orgauthorization/trustees/care"

	query := url.Values{}
	if opts != nil {
		if opts.AssignDefaultRole != nil {
			query.Set("assignDefaultRole", fmt.Sprint(*opts.AssignDefaultRole))
		}
		if opts.AutoExpire != nil {
			query.Set("autoExpire", fmt.Sprint(*opts.AutoExpire))
		}
		if opts.AssignFullAccess != nil {
			query.Set("assignFullAccess", fmt.Sprint(*opts.AssignFullAccess))
		}
		if opts.AllowTrustedUserAccess != nil {
			query.Set("allowTrustedUserAccess", fmt.Sprint(*opts.AllowTrustedUserAccess))
		}
	}
	var out *TrustEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostOrgauthorizationTrusteesDefaultOptions struct {
	AssignDefaultRole *bool
	AutoExpire        *bool
}

// PostOrgauthorizationTrusteesDefault calls the POST /api/v2/orgauthorization/trustees/default endpoint.
// Create a new organization authorization trust with Customer Care. This is required to grant your regional Customer Care organization access to your organization.
func PostOrgauthorizationTrusteesDefault(
	ctx context.Context,
	c *client.Client,
	opts *PostOrgauthorizationTrusteesDefaultOptions,
) (*Trustee, error) {
	path := "/api/v2/orgauthorization/trustees/default"

	query := url.Values{}
	if opts != nil {
		if opts.AssignDefaultRole != nil {
			query.Set("assignDefaultRole", fmt.Sprint(*opts.AssignDefaultRole))
		}
		if opts.AutoExpire != nil {
			query.Set("autoExpire", fmt.Sprint(*opts.AutoExpire))
		}
	}
	var out *Trustee
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostOrgauthorizationTrustorAuditsOptions struct {
	PageSize   *int
	PageNumber *int
	SortBy     *string
	SortOrder  *string
}

// PostOrgauthorizationTrustorAudits calls the POST /api/v2/orgauthorization/trustor/audits endpoint.
// Get Org Trustor Audits
func PostOrgauthorizationTrustorAudits(
	ctx context.Context,
	c *client.Client,
	body *TrustorAuditQueryRequest,
	opts *PostOrgauthorizationTrustorAuditsOptions,
) (*AuditQueryResponse, error) {
	path := "/api/v2/orgauthorization/trustor/audits"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *AuditQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOrgauthorizationTrustee calls the PUT /api/v2/orgauthorization/trustees/{trusteeOrgId} endpoint.
// Update Org Trust
func PutOrgauthorizationTrustee(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
	body *TrustUpdate,
) (*Trustee, error) {
	path := "/api/v2/orgauthorization/trustees/{trusteeOrgId}"
	path = strings.ReplaceAll(path, "{"+"trusteeOrgId"+"}", url.PathEscape(fmt.Sprint(trusteeOrgId)))

	query := url.Values{}
	var out *Trustee
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOrgauthorizationTrusteeGroupRoledivisions calls the PUT /api/v2/orgauthorization/trustees/{trusteeOrgId}/groups/{trusteeGroupId}/roledivisions endpoint.
// Update Trustee Group Roles
func PutOrgauthorizationTrusteeGroupRoledivisions(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
	trusteeGroupId string,
	body *RoleDivisionGrants,
) (*UserAuthorization, error) {
	path := "/api/v2/orgauthorization/trustees/{trusteeOrgId}/groups/{trusteeGroupId}/roledivisions"
	path = strings.ReplaceAll(path, "{"+"trusteeOrgId"+"}", url.PathEscape(fmt.Sprint(trusteeOrgId)))
	path = strings.ReplaceAll(path, "{"+"trusteeGroupId"+"}", url.PathEscape(fmt.Sprint(trusteeGroupId)))

	query := url.Values{}
	var out *UserAuthorization
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOrgauthorizationTrusteeGroupRoles calls the PUT /api/v2/orgauthorization/trustees/{trusteeOrgId}/groups/{trusteeGroupId}/roles endpoint.
// Update Trustee Group Roles
func PutOrgauthorizationTrusteeGroupRoles(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
	trusteeGroupId string,
	body []string,
) (*UserAuthorization, error) {
	path := "/api/v2/orgauthorization/trustees/{trusteeOrgId}/groups/{trusteeGroupId}/roles"
	path = strings.ReplaceAll(path, "{"+"trusteeOrgId"+"}", url.PathEscape(fmt.Sprint(trusteeOrgId)))
	path = strings.ReplaceAll(path, "{"+"trusteeGroupId"+"}", url.PathEscape(fmt.Sprint(trusteeGroupId)))

	query := url.Values{}
	var out *UserAuthorization
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOrgauthorizationTrusteeUserRoledivisions calls the PUT /api/v2/orgauthorization/trustees/{trusteeOrgId}/users/{trusteeUserId}/roledivisions endpoint.
// Update Trustee User Roles
func PutOrgauthorizationTrusteeUserRoledivisions(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
	trusteeUserId string,
	body *RoleDivisionGrants,
) (*UserAuthorization, error) {
	path := "/api/v2/orgauthorization/trustees/{trusteeOrgId}/users/{trusteeUserId}/roledivisions"
	path = strings.ReplaceAll(path, "{"+"trusteeOrgId"+"}", url.PathEscape(fmt.Sprint(trusteeOrgId)))
	path = strings.ReplaceAll(path, "{"+"trusteeUserId"+"}", url.PathEscape(fmt.Sprint(trusteeUserId)))

	query := url.Values{}
	var out *UserAuthorization
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOrgauthorizationTrusteeUserRoles calls the PUT /api/v2/orgauthorization/trustees/{trusteeOrgId}/users/{trusteeUserId}/roles endpoint.
// Update Trustee User Roles
func PutOrgauthorizationTrusteeUserRoles(
	ctx context.Context,
	c *client.Client,
	trusteeOrgId string,
	trusteeUserId string,
	body []string,
) (*UserAuthorization, error) {
	path := "/api/v2/orgauthorization/trustees/{trusteeOrgId}/users/{trusteeUserId}/roles"
	path = strings.ReplaceAll(path, "{"+"trusteeOrgId"+"}", url.PathEscape(fmt.Sprint(trusteeOrgId)))
	path = strings.ReplaceAll(path, "{"+"trusteeUserId"+"}", url.PathEscape(fmt.Sprint(trusteeUserId)))

	query := url.Values{}
	var out *UserAuthorization
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOrgauthorizationTrustorCloneduser calls the PUT /api/v2/orgauthorization/trustors/{trustorOrgId}/clonedusers/{trusteeUserId} endpoint.
// Creates a clone of the trustee user in the trustor org.
func PutOrgauthorizationTrustorCloneduser(
	ctx context.Context,
	c *client.Client,
	trustorOrgId string,
	trusteeUserId string,
) (*ClonedUser, error) {
	path := "/api/v2/orgauthorization/trustors/{trustorOrgId}/clonedusers/{trusteeUserId}"
	path = strings.ReplaceAll(path, "{"+"trustorOrgId"+"}", url.PathEscape(fmt.Sprint(trustorOrgId)))
	path = strings.ReplaceAll(path, "{"+"trusteeUserId"+"}", url.PathEscape(fmt.Sprint(trusteeUserId)))

	query := url.Values{}
	var out *ClonedUser
	if err := c.DoJSON(ctx, "PUT", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOrgauthorizationTrustorGroup calls the PUT /api/v2/orgauthorization/trustors/{trustorOrgId}/groups/{trustorGroupId} endpoint.
// Add a Trustee Group to the trust.
func PutOrgauthorizationTrustorGroup(
	ctx context.Context,
	c *client.Client,
	trustorOrgId string,
	trustorGroupId string,
) (*TrustGroup, error) {
	path := "/api/v2/orgauthorization/trustors/{trustorOrgId}/groups/{trustorGroupId}"
	path = strings.ReplaceAll(path, "{"+"trustorOrgId"+"}", url.PathEscape(fmt.Sprint(trustorOrgId)))
	path = strings.ReplaceAll(path, "{"+"trustorGroupId"+"}", url.PathEscape(fmt.Sprint(trustorGroupId)))

	query := url.Values{}
	var out *TrustGroup
	if err := c.DoJSON(ctx, "PUT", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOrgauthorizationTrustorUser calls the PUT /api/v2/orgauthorization/trustors/{trustorOrgId}/users/{trusteeUserId} endpoint.
// Add a Trustee user to the trust.
func PutOrgauthorizationTrustorUser(
	ctx context.Context,
	c *client.Client,
	trustorOrgId string,
	trusteeUserId string,
) (*TrustUser, error) {
	path := "/api/v2/orgauthorization/trustors/{trustorOrgId}/users/{trusteeUserId}"
	path = strings.ReplaceAll(path, "{"+"trustorOrgId"+"}", url.PathEscape(fmt.Sprint(trustorOrgId)))
	path = strings.ReplaceAll(path, "{"+"trusteeUserId"+"}", url.PathEscape(fmt.Sprint(trusteeUserId)))

	query := url.Values{}
	var out *TrustUser
	if err := c.DoJSON(ctx, "PUT", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}
