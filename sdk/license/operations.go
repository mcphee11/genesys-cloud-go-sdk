package license

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// GetLicenseDefinition calls the GET /api/v2/license/definitions/{licenseId} endpoint.
// Get PureCloud license definition.
func GetLicenseDefinition(
	ctx context.Context,
	c *client.Client,
	licenseId string,
) (*LicenseDefinition, error) {
	path := "/api/v2/license/definitions/{licenseId}"
	path = strings.ReplaceAll(path, "{"+"licenseId"+"}", url.PathEscape(fmt.Sprint(licenseId)))

	query := url.Values{}
	var out *LicenseDefinition
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLicenseDefinitions calls the GET /api/v2/license/definitions endpoint.
// Get all PureCloud license definitions available for the organization.
func GetLicenseDefinitions(
	ctx context.Context,
	c *client.Client,
) ([]*LicenseDefinition, error) {
	path := "/api/v2/license/definitions"

	query := url.Values{}
	var out []*LicenseDefinition
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLicenseToggle calls the GET /api/v2/license/toggles/{featureName} endpoint.
// Deprecated - no alternative required. This operation will always return 'true' for requested toggles
func GetLicenseToggle(
	ctx context.Context,
	c *client.Client,
	featureName string,
) (*LicenseOrgToggle, error) {
	path := "/api/v2/license/toggles/{featureName}"
	path = strings.ReplaceAll(path, "{"+"featureName"+"}", url.PathEscape(fmt.Sprint(featureName)))

	query := url.Values{}
	var out *LicenseOrgToggle
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLicenseUser calls the GET /api/v2/license/users/{userId} endpoint.
// Get licenses for specified user.
func GetLicenseUser(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*LicenseUser, error) {
	path := "/api/v2/license/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *LicenseUser
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetLicenseUsersOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetLicenseUsers calls the GET /api/v2/license/users endpoint.
// Get a page of users and their licenses
//
// Retrieve a page of users in an organization along with the licenses they possess.
func GetLicenseUsers(
	ctx context.Context,
	c *client.Client,
	opts *GetLicenseUsersOptions,
) (*UserLicensesEntityListing, error) {
	path := "/api/v2/license/users"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *UserLicensesEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLicenseUsersAllPages fetches all pages from GetLicenseUsers and concatenates Entities into a single *UserLicensesEntityListing.
func GetLicenseUsersAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetLicenseUsersOptions,
) (*UserLicensesEntityListing, error) {
	var reqOpts GetLicenseUsersOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetLicenseUsers(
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

		nextPage, err := GetLicenseUsers(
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

// PostLicenseInfer calls the POST /api/v2/license/infer endpoint.
// Get a list of licenses inferred based on a list of roleIds
func PostLicenseInfer(
	ctx context.Context,
	c *client.Client,
	body []string,
) ([]string, error) {
	path := "/api/v2/license/infer"

	query := url.Values{}
	var out []string
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLicenseOrganization calls the POST /api/v2/license/organization endpoint.
// Update the organization's license assignments in a batch.
func PostLicenseOrganization(
	ctx context.Context,
	c *client.Client,
	body *LicenseBatchAssignmentRequest,
) ([]*LicenseUpdateStatus, error) {
	path := "/api/v2/license/organization"

	query := url.Values{}
	var out []*LicenseUpdateStatus
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLicenseToggle calls the POST /api/v2/license/toggles/{featureName} endpoint.
// Deprecated. No alternative required - this endpoint has no effect
func PostLicenseToggle(
	ctx context.Context,
	c *client.Client,
	featureName string,
) (*LicenseOrgToggle, error) {
	path := "/api/v2/license/toggles/{featureName}"
	path = strings.ReplaceAll(path, "{"+"featureName"+"}", url.PathEscape(fmt.Sprint(featureName)))

	query := url.Values{}
	var out *LicenseOrgToggle
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLicenseUsers calls the POST /api/v2/license/users endpoint.
// Fetch user licenses in a batch.
func PostLicenseUsers(
	ctx context.Context,
	c *client.Client,
	body []string,
) (map[string]map[string]any, error) {
	path := "/api/v2/license/users"

	query := url.Values{}
	var out map[string]map[string]any
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
