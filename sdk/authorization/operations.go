package authorization

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteAuthorizationCustomattributesItemtype calls the DELETE /api/v2/authorization/customattributes/itemtypes/{itemType} endpoint.
// Delete the default search criteria for an itemType.
func DeleteAuthorizationCustomattributesItemtype(
	ctx context.Context,
	c *client.Client,
	itemType string,
) error {
	path := "/api/v2/authorization/customattributes/itemtypes/{itemType}"
	path = strings.ReplaceAll(path, "{"+"itemType"+"}", url.PathEscape(fmt.Sprint(itemType)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type DeleteAuthorizationDivisionOptions struct {
	Force *bool
}

// DeleteAuthorizationDivision calls the DELETE /api/v2/authorization/divisions/{divisionId} endpoint.
// Delete a division.
func DeleteAuthorizationDivision(
	ctx context.Context,
	c *client.Client,
	divisionId string,
	opts *DeleteAuthorizationDivisionOptions,
) error {
	path := "/api/v2/authorization/divisions/{divisionId}"
	path = strings.ReplaceAll(path, "{"+"divisionId"+"}", url.PathEscape(fmt.Sprint(divisionId)))

	query := url.Values{}
	if opts != nil {
		if opts.Force != nil {
			query.Set("force", fmt.Sprint(*opts.Force))
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAuthorizationPoliciesTargetSubjectSubjectId calls the DELETE /api/v2/authorization/policies/targets/{targetName}/subject/{subjectId} endpoint.
// Delete an access control policy
func DeleteAuthorizationPoliciesTargetSubjectSubjectId(
	ctx context.Context,
	c *client.Client,
	targetName string,
	subjectId string,
) error {
	path := "/api/v2/authorization/policies/targets/{targetName}/subject/{subjectId}"
	path = strings.ReplaceAll(path, "{"+"targetName"+"}", url.PathEscape(fmt.Sprint(targetName)))
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAuthorizationRole calls the DELETE /api/v2/authorization/roles/{roleId} endpoint.
// Delete an organization role.
func DeleteAuthorizationRole(
	ctx context.Context,
	c *client.Client,
	roleId string,
) error {
	path := "/api/v2/authorization/roles/{roleId}"
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAuthorizationSubjectDivisionRole calls the DELETE /api/v2/authorization/subjects/{subjectId}/divisions/{divisionId}/roles/{roleId} endpoint.
// Delete a grant of a role in a division
func DeleteAuthorizationSubjectDivisionRole(
	ctx context.Context,
	c *client.Client,
	subjectId string,
	divisionId string,
	roleId string,
) error {
	path := "/api/v2/authorization/subjects/{subjectId}/divisions/{divisionId}/roles/{roleId}"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))
	path = strings.ReplaceAll(path, "{"+"divisionId"+"}", url.PathEscape(fmt.Sprint(divisionId)))
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetAuthorizationCustomattributesItemtype calls the GET /api/v2/authorization/customattributes/itemtypes/{itemType} endpoint.
// Get the default search criteria for an itemType.
func GetAuthorizationCustomattributesItemtype(
	ctx context.Context,
	c *client.Client,
	itemType string,
) (*AuthzDefaultSearchResponse, error) {
	path := "/api/v2/authorization/customattributes/itemtypes/{itemType}"
	path = strings.ReplaceAll(path, "{"+"itemType"+"}", url.PathEscape(fmt.Sprint(itemType)))

	query := url.Values{}
	var out *AuthzDefaultSearchResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetAuthorizationDivisionOptions struct {
	ObjectCount *bool
}

// GetAuthorizationDivision calls the GET /api/v2/authorization/divisions/{divisionId} endpoint.
// Returns an authorization division.
func GetAuthorizationDivision(
	ctx context.Context,
	c *client.Client,
	divisionId string,
	opts *GetAuthorizationDivisionOptions,
) (*AuthzDivision, error) {
	path := "/api/v2/authorization/divisions/{divisionId}"
	path = strings.ReplaceAll(path, "{"+"divisionId"+"}", url.PathEscape(fmt.Sprint(divisionId)))

	query := url.Values{}
	if opts != nil {
		if opts.ObjectCount != nil {
			query.Set("objectCount", fmt.Sprint(*opts.ObjectCount))
		}
	}
	var out *AuthzDivision
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetAuthorizationDivisionGrantsOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetAuthorizationDivisionGrants calls the GET /api/v2/authorization/divisions/{divisionId}/grants endpoint.
// Gets all grants for a given division.
//
// Returns all grants assigned to a given division. Maximum page size is 500.
func GetAuthorizationDivisionGrants(
	ctx context.Context,
	c *client.Client,
	divisionId string,
	opts *GetAuthorizationDivisionGrantsOptions,
) (*AuthzDivisionGrantEntityListing, error) {
	path := "/api/v2/authorization/divisions/{divisionId}/grants"
	path = strings.ReplaceAll(path, "{"+"divisionId"+"}", url.PathEscape(fmt.Sprint(divisionId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *AuthzDivisionGrantEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationDivisionGrantsAllPages fetches all pages from GetAuthorizationDivisionGrants and concatenates Entities into a single *AuthzDivisionGrantEntityListing.
func GetAuthorizationDivisionGrantsAllPages(
	ctx context.Context,
	c *client.Client,
	divisionId string,
	opts *GetAuthorizationDivisionGrantsOptions,
) (*AuthzDivisionGrantEntityListing, error) {
	var reqOpts GetAuthorizationDivisionGrantsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetAuthorizationDivisionGrants(
		ctx,
		c,
		divisionId,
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

		nextPage, err := GetAuthorizationDivisionGrants(
			ctx,
			c,
			divisionId,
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

type GetAuthorizationDivisionsOptions struct {
	PageSize     *int
	PageNumber   *int
	SortBy       *string
	Expand       []string
	NextPage     *string
	PreviousPage *string
	ObjectCount  *bool
	Id           []string
	Name         *string
}

// GetAuthorizationDivisions calls the GET /api/v2/authorization/divisions endpoint.
// Retrieve a list of all divisions defined for the organization
//
// Request specific divisions by id using a query param "id", e.g.
// ?id=5f777167-63be-4c24-ad41-374155d9e28b&id=72e9fb25-c484-488d-9312-7acba82435b3
func GetAuthorizationDivisions(
	ctx context.Context,
	c *client.Client,
	opts *GetAuthorizationDivisionsOptions,
) (*AuthzDivisionEntityListing, error) {
	path := "/api/v2/authorization/divisions"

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
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
		if opts.ObjectCount != nil {
			query.Set("objectCount", fmt.Sprint(*opts.ObjectCount))
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
	}
	var out *AuthzDivisionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationDivisionsAllPages fetches all pages from GetAuthorizationDivisions and concatenates Entities into a single *AuthzDivisionEntityListing.
func GetAuthorizationDivisionsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetAuthorizationDivisionsOptions,
) (*AuthzDivisionEntityListing, error) {
	var reqOpts GetAuthorizationDivisionsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetAuthorizationDivisions(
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

		nextPage, err := GetAuthorizationDivisions(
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

type GetAuthorizationDivisionsDeletedOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetAuthorizationDivisionsDeleted calls the GET /api/v2/authorization/divisions/deleted endpoint.
// Get a list of soft deleted divisions for the org
func GetAuthorizationDivisionsDeleted(
	ctx context.Context,
	c *client.Client,
	opts *GetAuthorizationDivisionsDeletedOptions,
) (*AuthzDivisionEntityListing, error) {
	path := "/api/v2/authorization/divisions/deleted"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *AuthzDivisionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationDivisionsDeletedAllPages fetches all pages from GetAuthorizationDivisionsDeleted and concatenates Entities into a single *AuthzDivisionEntityListing.
func GetAuthorizationDivisionsDeletedAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetAuthorizationDivisionsDeletedOptions,
) (*AuthzDivisionEntityListing, error) {
	var reqOpts GetAuthorizationDivisionsDeletedOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetAuthorizationDivisionsDeleted(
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

		nextPage, err := GetAuthorizationDivisionsDeleted(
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

// GetAuthorizationDivisionsHome calls the GET /api/v2/authorization/divisions/home endpoint.
// Retrieve the home division for the organization.
//
// Will not include object counts.
func GetAuthorizationDivisionsHome(
	ctx context.Context,
	c *client.Client,
) (*AuthzDivision, error) {
	path := "/api/v2/authorization/divisions/home"

	query := url.Values{}
	var out *AuthzDivision
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationDivisionsLimit calls the GET /api/v2/authorization/divisions/limit endpoint.
// Returns the maximum allowed number of divisions.
func GetAuthorizationDivisionsLimit(
	ctx context.Context,
	c *client.Client,
) (int, error) {
	path := "/api/v2/authorization/divisions/limit"

	query := url.Values{}
	var out int
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetAuthorizationDivisionsQueryOptions struct {
	Before   *string
	After    *string
	PageSize *string
	Id       []string
	Name     *string
}

// GetAuthorizationDivisionsQuery calls the GET /api/v2/authorization/divisions/query endpoint.
// Retrieve a list of all divisions defined for the organization with cursor
//
// Use "after" and "before" param to fetch next/previous page}
func GetAuthorizationDivisionsQuery(
	ctx context.Context,
	c *client.Client,
	opts *GetAuthorizationDivisionsQueryOptions,
) (*AuthzDivisionCursorListing, error) {
	path := "/api/v2/authorization/divisions/query"

	query := url.Values{}
	if opts != nil {
		if opts.Before != nil {
			query.Set("before", *opts.Before)
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
	}
	var out *AuthzDivisionCursorListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetAuthorizationDivisionspermittedMeOptions struct {
	Name *string
}

// GetAuthorizationDivisionspermittedMe calls the GET /api/v2/authorization/divisionspermitted/me endpoint.
// Returns which divisions the current user has the given permission in.
//
// This route is deprecated, use authorization/divisionspermitted/paged/me instead.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetAuthorizationDivisionspermittedMe(
	ctx context.Context,
	c *client.Client,
	permission string,
	opts *GetAuthorizationDivisionspermittedMeOptions,
) ([]*AuthzDivision, error) {
	path := "/api/v2/authorization/divisionspermitted/me"

	query := url.Values{}
	if permission != "" {
		query.Set("permission", permission)
	}
	if opts != nil {
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
	}
	var out []*AuthzDivision
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetAuthorizationDivisionspermittedPagedMeOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetAuthorizationDivisionspermittedPagedMe calls the GET /api/v2/authorization/divisionspermitted/paged/me endpoint.
// Returns which divisions the current user has the given permission in.
func GetAuthorizationDivisionspermittedPagedMe(
	ctx context.Context,
	c *client.Client,
	permission string,
	opts *GetAuthorizationDivisionspermittedPagedMeOptions,
) (*DivsPermittedEntityListing, error) {
	path := "/api/v2/authorization/divisionspermitted/paged/me"

	query := url.Values{}
	if permission != "" {
		query.Set("permission", permission)
	}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *DivsPermittedEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationDivisionspermittedPagedMeAllPages fetches all pages from GetAuthorizationDivisionspermittedPagedMe and concatenates Entities into a single *DivsPermittedEntityListing.
func GetAuthorizationDivisionspermittedPagedMeAllPages(
	ctx context.Context,
	c *client.Client,
	permission string,
	opts *GetAuthorizationDivisionspermittedPagedMeOptions,
) (*DivsPermittedEntityListing, error) {
	var reqOpts GetAuthorizationDivisionspermittedPagedMeOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetAuthorizationDivisionspermittedPagedMe(
		ctx,
		c,
		permission,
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

		nextPage, err := GetAuthorizationDivisionspermittedPagedMe(
			ctx,
			c,
			permission,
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

type GetAuthorizationDivisionspermittedPagedSubjectIdOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetAuthorizationDivisionspermittedPagedSubjectId calls the GET /api/v2/authorization/divisionspermitted/paged/{subjectId} endpoint.
// Returns which divisions the specified user has the given permission in.
//
// This route is deprecated, use authorization/divisionspermitted/paged/me instead.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetAuthorizationDivisionspermittedPagedSubjectId(
	ctx context.Context,
	c *client.Client,
	subjectId string,
	permission string,
	opts *GetAuthorizationDivisionspermittedPagedSubjectIdOptions,
) (*DivsPermittedEntityListing, error) {
	path := "/api/v2/authorization/divisionspermitted/paged/{subjectId}"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	if permission != "" {
		query.Set("permission", permission)
	}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *DivsPermittedEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationDivisionspermittedPagedSubjectIdAllPages fetches all pages from GetAuthorizationDivisionspermittedPagedSubjectId and concatenates Entities into a single *DivsPermittedEntityListing.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetAuthorizationDivisionspermittedPagedSubjectIdAllPages(
	ctx context.Context,
	c *client.Client,
	subjectId string,
	permission string,
	opts *GetAuthorizationDivisionspermittedPagedSubjectIdOptions,
) (*DivsPermittedEntityListing, error) {
	var reqOpts GetAuthorizationDivisionspermittedPagedSubjectIdOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetAuthorizationDivisionspermittedPagedSubjectId(
		ctx,
		c,
		subjectId,
		permission,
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

		nextPage, err := GetAuthorizationDivisionspermittedPagedSubjectId(
			ctx,
			c,
			subjectId,
			permission,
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

type GetAuthorizationPermissionsOptions struct {
	PageSize   *int
	PageNumber *int
	QueryType  *string
	Query      *string
}

// GetAuthorizationPermissions calls the GET /api/v2/authorization/permissions endpoint.
// Get all permissions.
//
// Retrieve a list of all permission defined in the system.
func GetAuthorizationPermissions(
	ctx context.Context,
	c *client.Client,
	opts *GetAuthorizationPermissionsOptions,
) (*PermissionCollectionEntityListing, error) {
	path := "/api/v2/authorization/permissions"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.QueryType != nil {
			query.Set("queryType", *opts.QueryType)
		}
		if opts.Query != nil {
			query.Set("query", *opts.Query)
		}
	}
	var out *PermissionCollectionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationPermissionsAllPages fetches all pages from GetAuthorizationPermissions and concatenates Entities into a single *PermissionCollectionEntityListing.
func GetAuthorizationPermissionsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetAuthorizationPermissionsOptions,
) (*PermissionCollectionEntityListing, error) {
	var reqOpts GetAuthorizationPermissionsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetAuthorizationPermissions(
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

		nextPage, err := GetAuthorizationPermissions(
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

type GetAuthorizationPoliciesOptions struct {
	After    *string
	PageSize *int
}

// GetAuthorizationPolicies calls the GET /api/v2/authorization/policies endpoint.
// Get a page of access policies for an organization
func GetAuthorizationPolicies(
	ctx context.Context,
	c *client.Client,
	opts *GetAuthorizationPoliciesOptions,
) (*AuthorizationPolicyEntityListing, error) {
	path := "/api/v2/authorization/policies"

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *AuthorizationPolicyEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetAuthorizationPoliciesSubjectSubjectIdOptions struct {
	After    *string
	PageSize *int
}

// GetAuthorizationPoliciesSubjectSubjectId calls the GET /api/v2/authorization/policies/subject/{subjectId} endpoint.
// Get a page of access policies for a given subject
func GetAuthorizationPoliciesSubjectSubjectId(
	ctx context.Context,
	c *client.Client,
	subjectId string,
	opts *GetAuthorizationPoliciesSubjectSubjectIdOptions,
) (*AuthorizationPolicyEntityListing, error) {
	path := "/api/v2/authorization/policies/subject/{subjectId}"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *AuthorizationPolicyEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetAuthorizationPoliciesTargetOptions struct {
	After    *string
	PageSize *int
}

// GetAuthorizationPoliciesTarget calls the GET /api/v2/authorization/policies/targets/{targetName} endpoint.
// Get a page of access policies for a given policy target
func GetAuthorizationPoliciesTarget(
	ctx context.Context,
	c *client.Client,
	targetName string,
	opts *GetAuthorizationPoliciesTargetOptions,
) (*AuthorizationPolicyEntityListing, error) {
	path := "/api/v2/authorization/policies/targets/{targetName}"
	path = strings.ReplaceAll(path, "{"+"targetName"+"}", url.PathEscape(fmt.Sprint(targetName)))

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *AuthorizationPolicyEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationPoliciesTargetSubjectSubjectId calls the GET /api/v2/authorization/policies/targets/{targetName}/subject/{subjectId} endpoint.
// Get an access control policy for a specified resource target and subject
func GetAuthorizationPoliciesTargetSubjectSubjectId(
	ctx context.Context,
	c *client.Client,
	targetName string,
	subjectId string,
) (*AuthorizationPolicy, error) {
	path := "/api/v2/authorization/policies/targets/{targetName}/subject/{subjectId}"
	path = strings.ReplaceAll(path, "{"+"targetName"+"}", url.PathEscape(fmt.Sprint(targetName)))
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	var out *AuthorizationPolicy
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationPoliciesTargets calls the GET /api/v2/authorization/policies/targets endpoint.
// Get a map of policy targets to valid attributes for those targets
func GetAuthorizationPoliciesTargets(
	ctx context.Context,
	c *client.Client,
) (*TargetAttributes, error) {
	path := "/api/v2/authorization/policies/targets"

	query := url.Values{}
	var out *TargetAttributes
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationPolicy calls the GET /api/v2/authorization/policies/{policyId} endpoint.
// Get an access control policy with the specified policy ID
func GetAuthorizationPolicy(
	ctx context.Context,
	c *client.Client,
	policyId string,
) (*AuthorizationPolicy, error) {
	path := "/api/v2/authorization/policies/{policyId}"
	path = strings.ReplaceAll(path, "{"+"policyId"+"}", url.PathEscape(fmt.Sprint(policyId)))

	query := url.Values{}
	var out *AuthorizationPolicy
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationPolicyAttributes calls the GET /api/v2/authorization/policies/{policyId}/attributes endpoint.
// Get the list of attributes used to evaluate an access control policy with the specified policy ID
func GetAuthorizationPolicyAttributes(
	ctx context.Context,
	c *client.Client,
	policyId string,
) (*PolicyAttributeSet, error) {
	path := "/api/v2/authorization/policies/{policyId}/attributes"
	path = strings.ReplaceAll(path, "{"+"policyId"+"}", url.PathEscape(fmt.Sprint(policyId)))

	query := url.Values{}
	var out *PolicyAttributeSet
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationProducts calls the GET /api/v2/authorization/products endpoint.
// Get the list of enabled products
//
// Gets the list of enabled products. Some example product names are: collaborateFree, collaboratePro, communicate, and engage.
func GetAuthorizationProducts(
	ctx context.Context,
	c *client.Client,
) (*OrganizationProductEntityListing, error) {
	path := "/api/v2/authorization/products"

	query := url.Values{}
	var out *OrganizationProductEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetAuthorizationRoleOptions struct {
	UserCount *bool
	Expand    []string
}

// GetAuthorizationRole calls the GET /api/v2/authorization/roles/{roleId} endpoint.
// Get a single organization role.
//
// Get the organization role specified by its ID.
func GetAuthorizationRole(
	ctx context.Context,
	c *client.Client,
	roleId string,
	opts *GetAuthorizationRoleOptions,
) (*DomainOrganizationRole, error) {
	path := "/api/v2/authorization/roles/{roleId}"
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

	query := url.Values{}
	if opts != nil {
		if opts.UserCount != nil {
			query.Set("userCount", fmt.Sprint(*opts.UserCount))
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *DomainOrganizationRole
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationRoleComparedefaultRightRoleId calls the GET /api/v2/authorization/roles/{leftRoleId}/comparedefault/{rightRoleId} endpoint.
// Get an org role to default role comparison
//
// Compares any organization role to a default role id and show differences
func GetAuthorizationRoleComparedefaultRightRoleId(
	ctx context.Context,
	c *client.Client,
	leftRoleId string,
	rightRoleId string,
) (*DomainOrgRoleDifference, error) {
	path := "/api/v2/authorization/roles/{leftRoleId}/comparedefault/{rightRoleId}"
	path = strings.ReplaceAll(path, "{"+"leftRoleId"+"}", url.PathEscape(fmt.Sprint(leftRoleId)))
	path = strings.ReplaceAll(path, "{"+"rightRoleId"+"}", url.PathEscape(fmt.Sprint(rightRoleId)))

	query := url.Values{}
	var out *DomainOrgRoleDifference
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetAuthorizationRoleSubjectgrantsOptions struct {
	PageSize     *int
	PageNumber   *int
	SortBy       *string
	Expand       []string
	NextPage     *string
	PreviousPage *string
}

// GetAuthorizationRoleSubjectgrants calls the GET /api/v2/authorization/roles/{roleId}/subjectgrants endpoint.
// Get the subjects' granted divisions in the specified role.
//
// Includes the divisions for which the subject has a grant.
func GetAuthorizationRoleSubjectgrants(
	ctx context.Context,
	c *client.Client,
	roleId string,
	opts *GetAuthorizationRoleSubjectgrantsOptions,
) (*SubjectDivisionGrantsEntityListing, error) {
	path := "/api/v2/authorization/roles/{roleId}/subjectgrants"
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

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
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
	}
	var out *SubjectDivisionGrantsEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationRoleSubjectgrantsAllPages fetches all pages from GetAuthorizationRoleSubjectgrants and concatenates Entities into a single *SubjectDivisionGrantsEntityListing.
func GetAuthorizationRoleSubjectgrantsAllPages(
	ctx context.Context,
	c *client.Client,
	roleId string,
	opts *GetAuthorizationRoleSubjectgrantsOptions,
) (*SubjectDivisionGrantsEntityListing, error) {
	var reqOpts GetAuthorizationRoleSubjectgrantsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetAuthorizationRoleSubjectgrants(
		ctx,
		c,
		roleId,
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

		nextPage, err := GetAuthorizationRoleSubjectgrants(
			ctx,
			c,
			roleId,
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

type GetAuthorizationRoleUsersOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetAuthorizationRoleUsers calls the GET /api/v2/authorization/roles/{roleId}/users endpoint.
// Get a list of the users in a specified role.
//
// Get an array of the UUIDs of the users in the specified role.
func GetAuthorizationRoleUsers(
	ctx context.Context,
	c *client.Client,
	roleId string,
	opts *GetAuthorizationRoleUsersOptions,
) (*UserReferenceEntityListing, error) {
	path := "/api/v2/authorization/roles/{roleId}/users"
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *UserReferenceEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationRoleUsersAllPages fetches all pages from GetAuthorizationRoleUsers and concatenates Entities into a single *UserReferenceEntityListing.
func GetAuthorizationRoleUsersAllPages(
	ctx context.Context,
	c *client.Client,
	roleId string,
	opts *GetAuthorizationRoleUsersOptions,
) (*UserReferenceEntityListing, error) {
	var reqOpts GetAuthorizationRoleUsersOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetAuthorizationRoleUsers(
		ctx,
		c,
		roleId,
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

		nextPage, err := GetAuthorizationRoleUsers(
			ctx,
			c,
			roleId,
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

type GetAuthorizationRolesOptions struct {
	PageSize      *int
	PageNumber    *int
	SortBy        *string
	Expand        []string
	NextPage      *string
	PreviousPage  *string
	Name          *string
	Permission    []string
	DefaultRoleId []string
	UserCount     *bool
	Id            []string
}

// GetAuthorizationRoles calls the GET /api/v2/authorization/roles endpoint.
// Retrieve a list of all roles defined for the organization
func GetAuthorizationRoles(
	ctx context.Context,
	c *client.Client,
	opts *GetAuthorizationRolesOptions,
) (*OrganizationRoleEntityListing, error) {
	path := "/api/v2/authorization/roles"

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
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.Permission {
			if v != "" {
				query.Add("permission", v)
			}
		}
		for _, v := range opts.DefaultRoleId {
			if v != "" {
				query.Add("defaultRoleId", v)
			}
		}
		if opts.UserCount != nil {
			query.Set("userCount", fmt.Sprint(*opts.UserCount))
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
	}
	var out *OrganizationRoleEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationRolesAllPages fetches all pages from GetAuthorizationRoles and concatenates Entities into a single *OrganizationRoleEntityListing.
func GetAuthorizationRolesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetAuthorizationRolesOptions,
) (*OrganizationRoleEntityListing, error) {
	var reqOpts GetAuthorizationRolesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetAuthorizationRoles(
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

		nextPage, err := GetAuthorizationRoles(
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

// GetAuthorizationRolesSettings calls the GET /api/v2/authorization/roles/settings endpoint.
// Get authorization role settings
func GetAuthorizationRolesSettings(
	ctx context.Context,
	c *client.Client,
) (*RoleSettings, error) {
	path := "/api/v2/authorization/roles/settings"

	query := url.Values{}
	var out *RoleSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationSettings calls the GET /api/v2/authorization/settings endpoint.
// Get authorization settings
func GetAuthorizationSettings(
	ctx context.Context,
	c *client.Client,
) (*AuthorizationSettings, error) {
	path := "/api/v2/authorization/settings"

	query := url.Values{}
	var out *AuthorizationSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetAuthorizationSubjectOptions struct {
	IncludeDuplicates *bool
	IncludeFullRoles  *bool
}

// GetAuthorizationSubject calls the GET /api/v2/authorization/subjects/{subjectId} endpoint.
// Returns a listing of roles and permissions for a user.
func GetAuthorizationSubject(
	ctx context.Context,
	c *client.Client,
	subjectId string,
	opts *GetAuthorizationSubjectOptions,
) (*AuthzSubject, error) {
	path := "/api/v2/authorization/subjects/{subjectId}"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeDuplicates != nil {
			query.Set("includeDuplicates", fmt.Sprint(*opts.IncludeDuplicates))
		}
		if opts.IncludeFullRoles != nil {
			query.Set("includeFullRoles", fmt.Sprint(*opts.IncludeFullRoles))
		}
	}
	var out *AuthzSubject
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetAuthorizationSubjectsMeOptions struct {
	IncludeDuplicates *bool
	IncludeFullRoles  *bool
}

// GetAuthorizationSubjectsMe calls the GET /api/v2/authorization/subjects/me endpoint.
// Returns a listing of roles and permissions for the currently authenticated user.
func GetAuthorizationSubjectsMe(
	ctx context.Context,
	c *client.Client,
	opts *GetAuthorizationSubjectsMeOptions,
) (*AuthzSubject, error) {
	path := "/api/v2/authorization/subjects/me"

	query := url.Values{}
	if opts != nil {
		if opts.IncludeDuplicates != nil {
			query.Set("includeDuplicates", fmt.Sprint(*opts.IncludeDuplicates))
		}
		if opts.IncludeFullRoles != nil {
			query.Set("includeFullRoles", fmt.Sprint(*opts.IncludeFullRoles))
		}
	}
	var out *AuthzSubject
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetAuthorizationSubjectsRolecountsOptions struct {
	Id []string
}

// GetAuthorizationSubjectsRolecounts calls the GET /api/v2/authorization/subjects/rolecounts endpoint.
// Get the count of roles granted to a list of subjects
func GetAuthorizationSubjectsRolecounts(
	ctx context.Context,
	c *client.Client,
	opts *GetAuthorizationSubjectsRolecountsOptions,
) (map[string]map[string]any, error) {
	path := "/api/v2/authorization/subjects/rolecounts"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
	}
	var out map[string]map[string]any
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserRoles calls the GET /api/v2/users/{subjectId}/roles endpoint.
// Returns a listing of roles and permissions for a user.
func GetUserRoles(
	ctx context.Context,
	c *client.Client,
	subjectId string,
) (*UserAuthorization, error) {
	path := "/api/v2/users/{subjectId}/roles"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	var out *UserAuthorization
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchAuthorizationRole calls the PATCH /api/v2/authorization/roles/{roleId} endpoint.
// Patch Organization Role for needsUpdate Field
func PatchAuthorizationRole(
	ctx context.Context,
	c *client.Client,
	roleId string,
	body *DomainOrganizationRole,
) (*DomainOrganizationRole, error) {
	path := "/api/v2/authorization/roles/{roleId}"
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

	query := url.Values{}
	var out *DomainOrganizationRole
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchAuthorizationSettings calls the PATCH /api/v2/authorization/settings endpoint.
// Change authorization settings
func PatchAuthorizationSettings(
	ctx context.Context,
	c *client.Client,
	body *AuthorizationSettings,
) (*AuthorizationSettings, error) {
	path := "/api/v2/authorization/settings"

	query := url.Values{}
	var out *AuthorizationSettings
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAuthorizationCustomattributesItemtype calls the POST /api/v2/authorization/customattributes/itemtypes/{itemType} endpoint.
// Add a new default search criteria for an itemType.
func PostAuthorizationCustomattributesItemtype(
	ctx context.Context,
	c *client.Client,
	itemType string,
	body *AuthzDefaultSearchRequest,
) (*AuthzDefaultSearchResponse, error) {
	path := "/api/v2/authorization/customattributes/itemtypes/{itemType}"
	path = strings.ReplaceAll(path, "{"+"itemType"+"}", url.PathEscape(fmt.Sprint(itemType)))

	query := url.Values{}
	var out *AuthzDefaultSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAuthorizationDivisionObject calls the POST /api/v2/authorization/divisions/{divisionId}/objects/{objectType} endpoint.
// Assign a list of objects to a division
//
// Set the division of a specified list of objects. The objects must all be of the same type, one of:
// CAMPAIGN, MANAGEMENTUNIT, FLOW, QUEUE, DATATABLES or USER.
// The body of the request is a list of object IDs, which are expected to be
// GUIDs, e.g. ["206ce31f-61ec-40ed-a8b1-be6f06303998","250a754e-f5e4-4f51-800f-a92f09d3bf8c"]
func PostAuthorizationDivisionObject(
	ctx context.Context,
	c *client.Client,
	divisionId string,
	objectType string,
	body []string,
) error {
	path := "/api/v2/authorization/divisions/{divisionId}/objects/{objectType}"
	path = strings.ReplaceAll(path, "{"+"divisionId"+"}", url.PathEscape(fmt.Sprint(divisionId)))
	path = strings.ReplaceAll(path, "{"+"objectType"+"}", url.PathEscape(fmt.Sprint(objectType)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostAuthorizationDivisionRestore calls the POST /api/v2/authorization/divisions/{divisionId}/restore endpoint.
// Recreate a previously deleted division.
func PostAuthorizationDivisionRestore(
	ctx context.Context,
	c *client.Client,
	divisionId string,
	body *AuthzDivision,
) (*AuthzDivision, error) {
	path := "/api/v2/authorization/divisions/{divisionId}/restore"
	path = strings.ReplaceAll(path, "{"+"divisionId"+"}", url.PathEscape(fmt.Sprint(divisionId)))

	query := url.Values{}
	var out *AuthzDivision
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAuthorizationDivisions calls the POST /api/v2/authorization/divisions endpoint.
// Create a division.
func PostAuthorizationDivisions(
	ctx context.Context,
	c *client.Client,
	body *AuthzDivision,
) (*AuthzDivision, error) {
	path := "/api/v2/authorization/divisions"

	query := url.Values{}
	var out *AuthzDivision
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostAuthorizationPoliciesTargetOptions struct {
	SkipLockoutCheck *bool
}

// PostAuthorizationPoliciesTarget calls the POST /api/v2/authorization/policies/targets/{targetName} endpoint.
// Add an access control policy for a specified resource target and subject
func PostAuthorizationPoliciesTarget(
	ctx context.Context,
	c *client.Client,
	targetName string,
	body *AuthorizationPolicy,
	opts *PostAuthorizationPoliciesTargetOptions,
) (*AuthorizationPolicy, error) {
	path := "/api/v2/authorization/policies/targets/{targetName}"
	path = strings.ReplaceAll(path, "{"+"targetName"+"}", url.PathEscape(fmt.Sprint(targetName)))

	query := url.Values{}
	if opts != nil {
		if opts.SkipLockoutCheck != nil {
			query.Set("skipLockoutCheck", fmt.Sprint(*opts.SkipLockoutCheck))
		}
	}
	var out *AuthorizationPolicy
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAuthorizationPoliciesTargetValidate calls the POST /api/v2/authorization/policies/targets/{targetName}/validate endpoint.
// Validate the conditions and attributes of an access control policy for a specified resource target
func PostAuthorizationPoliciesTargetValidate(
	ctx context.Context,
	c *client.Client,
	targetName string,
	body *AuthorizationPolicy,
) (*ValidationErrorListing, error) {
	path := "/api/v2/authorization/policies/targets/{targetName}/validate"
	path = strings.ReplaceAll(path, "{"+"targetName"+"}", url.PathEscape(fmt.Sprint(targetName)))

	query := url.Values{}
	var out *ValidationErrorListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAuthorizationPolicySimulate calls the POST /api/v2/authorization/policies/{policyId}/simulate endpoint.
// Simulate a request and evaluate the specified policy ID against the provided values
func PostAuthorizationPolicySimulate(
	ctx context.Context,
	c *client.Client,
	policyId string,
	body *PolicyTestPayload,
) (*PolicyTestResult, error) {
	path := "/api/v2/authorization/policies/{policyId}/simulate"
	path = strings.ReplaceAll(path, "{"+"policyId"+"}", url.PathEscape(fmt.Sprint(policyId)))

	query := url.Values{}
	var out *PolicyTestResult
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostAuthorizationRoleOptions struct {
	SubjectType *string
}

// PostAuthorizationRole calls the POST /api/v2/authorization/roles/{roleId} endpoint.
// Bulk-grant subjects and divisions with an organization role.
func PostAuthorizationRole(
	ctx context.Context,
	c *client.Client,
	roleId string,
	body *SubjectDivisions,
	opts *PostAuthorizationRoleOptions,
) error {
	path := "/api/v2/authorization/roles/{roleId}"
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

	query := url.Values{}
	if opts != nil {
		if opts.SubjectType != nil {
			query.Set("subjectType", *opts.SubjectType)
		}
	}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostAuthorizationRoleComparedefaultRightRoleId calls the POST /api/v2/authorization/roles/{leftRoleId}/comparedefault/{rightRoleId} endpoint.
// Get an unsaved org role to default role comparison
//
// Allows users to compare their existing roles in an unsaved state to its default role
func PostAuthorizationRoleComparedefaultRightRoleId(
	ctx context.Context,
	c *client.Client,
	leftRoleId string,
	rightRoleId string,
	body *DomainOrganizationRole,
) (*DomainOrgRoleDifference, error) {
	path := "/api/v2/authorization/roles/{leftRoleId}/comparedefault/{rightRoleId}"
	path = strings.ReplaceAll(path, "{"+"leftRoleId"+"}", url.PathEscape(fmt.Sprint(leftRoleId)))
	path = strings.ReplaceAll(path, "{"+"rightRoleId"+"}", url.PathEscape(fmt.Sprint(rightRoleId)))

	query := url.Values{}
	var out *DomainOrgRoleDifference
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAuthorizationRoles calls the POST /api/v2/authorization/roles endpoint.
// Create an organization role.
func PostAuthorizationRoles(
	ctx context.Context,
	c *client.Client,
	body *DomainOrganizationRoleCreate,
) (*DomainOrganizationRole, error) {
	path := "/api/v2/authorization/roles"

	query := url.Values{}
	var out *DomainOrganizationRole
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostAuthorizationRolesDefaultOptions struct {
	Force *bool
}

// PostAuthorizationRolesDefault calls the POST /api/v2/authorization/roles/default endpoint.
// Restores all default roles
//
// This endpoint serves several purposes. 1. It provides the org with default roles. This is important for default roles that will be added after go-live (they can retroactively add the new default-role). Note: When not using a query param of force=true, it only adds the default roles not configured for the org; it does not overwrite roles. 2. Using the query param force=true, you can restore all default roles. Note: This does not have an effect on custom roles.
func PostAuthorizationRolesDefault(
	ctx context.Context,
	c *client.Client,
	opts *PostAuthorizationRolesDefaultOptions,
) (*OrganizationRoleEntityListing, error) {
	path := "/api/v2/authorization/roles/default"

	query := url.Values{}
	if opts != nil {
		if opts.Force != nil {
			query.Set("force", fmt.Sprint(*opts.Force))
		}
	}
	var out *OrganizationRoleEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostAuthorizationSubjectBulkaddOptions struct {
	SubjectType *string
}

// PostAuthorizationSubjectBulkadd calls the POST /api/v2/authorization/subjects/{subjectId}/bulkadd endpoint.
// Bulk-grant roles and divisions to a subject.
func PostAuthorizationSubjectBulkadd(
	ctx context.Context,
	c *client.Client,
	subjectId string,
	body *RoleDivisionGrants,
	opts *PostAuthorizationSubjectBulkaddOptions,
) error {
	path := "/api/v2/authorization/subjects/{subjectId}/bulkadd"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	if opts != nil {
		if opts.SubjectType != nil {
			query.Set("subjectType", *opts.SubjectType)
		}
	}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostAuthorizationSubjectBulkremove calls the POST /api/v2/authorization/subjects/{subjectId}/bulkremove endpoint.
// Bulk-remove grants from a subject.
func PostAuthorizationSubjectBulkremove(
	ctx context.Context,
	c *client.Client,
	subjectId string,
	body *RoleDivisionGrants,
) error {
	path := "/api/v2/authorization/subjects/{subjectId}/bulkremove"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

type PostAuthorizationSubjectBulkreplaceOptions struct {
	SubjectType *string
}

// PostAuthorizationSubjectBulkreplace calls the POST /api/v2/authorization/subjects/{subjectId}/bulkreplace endpoint.
// Replace subject's roles and divisions with the exact list supplied in the request.
//
// This operation will not remove grants that are inherited from group membership. It will only set the grants directly applied to the subject.
func PostAuthorizationSubjectBulkreplace(
	ctx context.Context,
	c *client.Client,
	subjectId string,
	body *RoleDivisionGrants,
	opts *PostAuthorizationSubjectBulkreplaceOptions,
) error {
	path := "/api/v2/authorization/subjects/{subjectId}/bulkreplace"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	if opts != nil {
		if opts.SubjectType != nil {
			query.Set("subjectType", *opts.SubjectType)
		}
	}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

type PostAuthorizationSubjectDivisionRoleOptions struct {
	SubjectType *string
}

// PostAuthorizationSubjectDivisionRole calls the POST /api/v2/authorization/subjects/{subjectId}/divisions/{divisionId}/roles/{roleId} endpoint.
// Make a grant of a role in a division
func PostAuthorizationSubjectDivisionRole(
	ctx context.Context,
	c *client.Client,
	subjectId string,
	divisionId string,
	roleId string,
	opts *PostAuthorizationSubjectDivisionRoleOptions,
) error {
	path := "/api/v2/authorization/subjects/{subjectId}/divisions/{divisionId}/roles/{roleId}"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))
	path = strings.ReplaceAll(path, "{"+"divisionId"+"}", url.PathEscape(fmt.Sprint(divisionId)))
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

	query := url.Values{}
	if opts != nil {
		if opts.SubjectType != nil {
			query.Set("subjectType", *opts.SubjectType)
		}
	}
	return c.DoJSON(ctx, "POST", path, query, nil, nil)
}

// PostAuthorizationSubjectDivisionsQuery calls the POST /api/v2/authorization/subjects/{subjectId}/divisions/query endpoint.
// Gets all divisions for a particular user in an org.
func PostAuthorizationSubjectDivisionsQuery(
	ctx context.Context,
	c *client.Client,
	subjectId string,
	body []string,
) (*DomainUserDivisionsResultListing, error) {
	path := "/api/v2/authorization/subjects/{subjectId}/divisions/query"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	var out *DomainUserDivisionsResultListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutAuthorizationDivision calls the PUT /api/v2/authorization/divisions/{divisionId} endpoint.
// Update a division.
func PutAuthorizationDivision(
	ctx context.Context,
	c *client.Client,
	divisionId string,
	body *AuthzDivision,
) (*AuthzDivision, error) {
	path := "/api/v2/authorization/divisions/{divisionId}"
	path = strings.ReplaceAll(path, "{"+"divisionId"+"}", url.PathEscape(fmt.Sprint(divisionId)))

	query := url.Values{}
	var out *AuthzDivision
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PutAuthorizationPoliciesTargetOptions struct {
	SkipLockoutCheck *bool
}

// PutAuthorizationPoliciesTarget calls the PUT /api/v2/authorization/policies/targets/{targetName} endpoint.
// Add an access control policy for a specified resource target and subject, overwriting any existing policy
func PutAuthorizationPoliciesTarget(
	ctx context.Context,
	c *client.Client,
	targetName string,
	body *AuthorizationPolicy,
	opts *PutAuthorizationPoliciesTargetOptions,
) (*AuthorizationPolicy, error) {
	path := "/api/v2/authorization/policies/targets/{targetName}"
	path = strings.ReplaceAll(path, "{"+"targetName"+"}", url.PathEscape(fmt.Sprint(targetName)))

	query := url.Values{}
	if opts != nil {
		if opts.SkipLockoutCheck != nil {
			query.Set("skipLockoutCheck", fmt.Sprint(*opts.SkipLockoutCheck))
		}
	}
	var out *AuthorizationPolicy
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PutAuthorizationPolicyOptions struct {
	SkipLockoutCheck *bool
}

// PutAuthorizationPolicy calls the PUT /api/v2/authorization/policies/{policyId} endpoint.
// Update an access control policy with a given ID
func PutAuthorizationPolicy(
	ctx context.Context,
	c *client.Client,
	policyId string,
	body *AuthorizationPolicy,
	opts *PutAuthorizationPolicyOptions,
) (*AuthorizationPolicy, error) {
	path := "/api/v2/authorization/policies/{policyId}"
	path = strings.ReplaceAll(path, "{"+"policyId"+"}", url.PathEscape(fmt.Sprint(policyId)))

	query := url.Values{}
	if opts != nil {
		if opts.SkipLockoutCheck != nil {
			query.Set("skipLockoutCheck", fmt.Sprint(*opts.SkipLockoutCheck))
		}
	}
	var out *AuthorizationPolicy
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutAuthorizationRole calls the PUT /api/v2/authorization/roles/{roleId} endpoint.
// Update an organization role.
//
// Update
func PutAuthorizationRole(
	ctx context.Context,
	c *client.Client,
	roleId string,
	body *DomainOrganizationRoleUpdate,
) (*DomainOrganizationRole, error) {
	path := "/api/v2/authorization/roles/{roleId}"
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

	query := url.Values{}
	var out *DomainOrganizationRole
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutAuthorizationRoleUsersAdd calls the PUT /api/v2/authorization/roles/{roleId}/users/add endpoint.
// Sets the users for the role
func PutAuthorizationRoleUsersAdd(
	ctx context.Context,
	c *client.Client,
	roleId string,
	body []string,
) ([]string, error) {
	path := "/api/v2/authorization/roles/{roleId}/users/add"
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

	query := url.Values{}
	var out []string
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutAuthorizationRoleUsersRemove calls the PUT /api/v2/authorization/roles/{roleId}/users/remove endpoint.
// Removes the users from the role
func PutAuthorizationRoleUsersRemove(
	ctx context.Context,
	c *client.Client,
	roleId string,
	body []string,
) ([]string, error) {
	path := "/api/v2/authorization/roles/{roleId}/users/remove"
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

	query := url.Values{}
	var out []string
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutAuthorizationRolesDefault calls the PUT /api/v2/authorization/roles/default endpoint.
// Restore specified default roles
func PutAuthorizationRolesDefault(
	ctx context.Context,
	c *client.Client,
	body []*DomainOrganizationRole,
) (*OrganizationRoleEntityListing, error) {
	path := "/api/v2/authorization/roles/default"

	query := url.Values{}
	var out *OrganizationRoleEntityListing
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutAuthorizationRolesSettings calls the PUT /api/v2/authorization/roles/settings endpoint.
// Change authorization role settings
//
// Change role settings
func PutAuthorizationRolesSettings(
	ctx context.Context,
	c *client.Client,
	body *RoleSettings,
) (*RoleSettings, error) {
	path := "/api/v2/authorization/roles/settings"

	query := url.Values{}
	var out *RoleSettings
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutUserRoles calls the PUT /api/v2/users/{subjectId}/roles endpoint.
// Sets the user's roles
func PutUserRoles(
	ctx context.Context,
	c *client.Client,
	subjectId string,
	body []string,
) (*UserAuthorization, error) {
	path := "/api/v2/users/{subjectId}/roles"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	var out *UserAuthorization
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
