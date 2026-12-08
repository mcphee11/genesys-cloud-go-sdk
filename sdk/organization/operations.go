package organization

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// GetOrganizationsAuthenticationSettings: Gets the organization's settings
func GetOrganizationsAuthenticationSettings(
	ctx context.Context,
	c *client.Client,
) (*OrgAuthSettings, error) {
	path := "/api/v2/organizations/authentication/settings"

	query := url.Values{}
	var out *OrgAuthSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrganizationsEmbeddedintegration: Get the list of domains that will be allowed to embed PureCloud applications
//
// This route is deprecated, please use /api/v2/organizations/authentication/settings instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetOrganizationsEmbeddedintegration(
	ctx context.Context,
	c *client.Client,
) (*EmbeddedIntegration, error) {
	path := "/api/v2/organizations/embeddedintegration"

	query := url.Values{}
	var out *EmbeddedIntegration
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrganizationsIpaddressauthentication: Get organization IP address whitelist settings
//
// This route is deprecated, please use /api/v2/organizations/authentication/settings instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetOrganizationsIpaddressauthentication(
	ctx context.Context,
	c *client.Client,
) (*IpAddressAuthentication, error) {
	path := "/api/v2/organizations/ipaddressauthentication"

	query := url.Values{}
	var out *IpAddressAuthentication
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrganizationsLimitsChangerequest: Get a limit change request
func GetOrganizationsLimitsChangerequest(
	ctx context.Context,
	c *client.Client,
	requestId string,
) (*LimitChangeRequestDetails, error) {
	path := "/api/v2/organizations/limits/changerequests/{requestId}"
	path = strings.ReplaceAll(path, "{"+"requestId"+"}", url.PathEscape(fmt.Sprint(requestId)))

	query := url.Values{}
	var out *LimitChangeRequestDetails
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetOrganizationsLimitsChangerequestsOptions struct {
	After    *int64
	Before   *int64
	Status   *string
	PageSize *int
	Expand   []string
}

// GetOrganizationsLimitsChangerequests: Get the available limit change requests
//
// Timestamp interval defaults to the last 365 days if both query parameters are omitted. If only one parameter is omitted, the interval will default to a 180 day range in the specified direction.
func GetOrganizationsLimitsChangerequests(
	ctx context.Context,
	c *client.Client,
	opts *GetOrganizationsLimitsChangerequestsOptions,
) (*LimitChangeRequestsEntityListing, error) {
	path := "/api/v2/organizations/limits/changerequests"

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", fmt.Sprint(*opts.After))
		}
		if opts.Before != nil {
			query.Set("before", fmt.Sprint(*opts.Before))
		}
		if opts.Status != nil {
			query.Set("status", *opts.Status)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *LimitChangeRequestsEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrganizationsLimitsDocs: Get limit documentation
func GetOrganizationsLimitsDocs(
	ctx context.Context,
	c *client.Client,
) (*LimitDocumentation, error) {
	path := "/api/v2/organizations/limits/docs"

	query := url.Values{}
	var out *LimitDocumentation
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrganizationsLimitsDocsFreetrial: Get free trial limit documentation
func GetOrganizationsLimitsDocsFreetrial(
	ctx context.Context,
	c *client.Client,
) (*FreeTrialLimitDocs, error) {
	path := "/api/v2/organizations/limits/docs/freetrial"

	query := url.Values{}
	var out *FreeTrialLimitDocs
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrganizationsLimitsNamespace: Get the effective limits in a namespace for an organization
func GetOrganizationsLimitsNamespace(
	ctx context.Context,
	c *client.Client,
	namespaceName string,
) (*LimitsEntityListing, error) {
	path := "/api/v2/organizations/limits/namespaces/{namespaceName}"
	path = strings.ReplaceAll(path, "{"+"namespaceName"+"}", url.PathEscape(fmt.Sprint(namespaceName)))

	query := url.Values{}
	var out *LimitsEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrganizationsLimitsNamespaceDefaults: Get the default limits in a namespace for an organization
func GetOrganizationsLimitsNamespaceDefaults(
	ctx context.Context,
	c *client.Client,
	namespaceName string,
) (*LimitsEntityListing, error) {
	path := "/api/v2/organizations/limits/namespaces/{namespaceName}/defaults"
	path = strings.ReplaceAll(path, "{"+"namespaceName"+"}", url.PathEscape(fmt.Sprint(namespaceName)))

	query := url.Values{}
	var out *LimitsEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetOrganizationsLimitsNamespacesOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetOrganizationsLimitsNamespaces: Get the available limit namespaces
func GetOrganizationsLimitsNamespaces(
	ctx context.Context,
	c *client.Client,
	opts *GetOrganizationsLimitsNamespacesOptions,
) (*PagedNamespaceListing, error) {
	path := "/api/v2/organizations/limits/namespaces"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *PagedNamespaceListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrganizationsMe: Get organization.
func GetOrganizationsMe(
	ctx context.Context,
	c *client.Client,
) (*Organization, error) {
	path := "/api/v2/organizations/me"

	query := url.Values{}
	var out *Organization
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrganizationsWhitelist: This route is deprecated, please use /api/v2/organizations/authentication/settings instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetOrganizationsWhitelist(
	ctx context.Context,
	c *client.Client,
) (*OrgWhitelistSettings, error) {
	path := "/api/v2/organizations/whitelist"

	query := url.Values{}
	var out *OrgWhitelistSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchOrganizationsAuthenticationSettings: Update the organization's settings
func PatchOrganizationsAuthenticationSettings(
	ctx context.Context,
	c *client.Client,
	body *OrgAuthSettings,
) (*OrgAuthSettings, error) {
	path := "/api/v2/organizations/authentication/settings"

	query := url.Values{}
	var out *OrgAuthSettings
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchOrganizationsFeature: Update organization
func PatchOrganizationsFeature(
	ctx context.Context,
	c *client.Client,
	featureName string,
	body *FeatureState,
) (*OrganizationFeatures, error) {
	path := "/api/v2/organizations/features/{featureName}"
	path = strings.ReplaceAll(path, "{"+"featureName"+"}", url.PathEscape(fmt.Sprint(featureName)))

	query := url.Values{}
	var out *OrganizationFeatures
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOrganizationsEmbeddedintegration: Update the list of domains that will be allowed to embed PureCloud applications
//
// This route is deprecated, please use /api/v2/organizations/authentication/settings instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PutOrganizationsEmbeddedintegration(
	ctx context.Context,
	c *client.Client,
	body *EmbeddedIntegration,
) (*EmbeddedIntegration, error) {
	path := "/api/v2/organizations/embeddedintegration"

	query := url.Values{}
	var out *EmbeddedIntegration
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOrganizationsIpaddressauthentication: Update organization IP address whitelist settings
//
// This route is deprecated, please use /api/v2/organizations/authentication/settings instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PutOrganizationsIpaddressauthentication(
	ctx context.Context,
	c *client.Client,
	body *IpAddressAuthentication,
) (*IpAddressAuthentication, error) {
	path := "/api/v2/organizations/ipaddressauthentication"

	query := url.Values{}
	var out *IpAddressAuthentication
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOrganizationsMe: Update organization.
func PutOrganizationsMe(
	ctx context.Context,
	c *client.Client,
	body *Organization,
) (*Organization, error) {
	path := "/api/v2/organizations/me"

	query := url.Values{}
	var out *Organization
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOrganizationsWhitelist: This route is deprecated, please use /api/v2/organizations/authentication/settings instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PutOrganizationsWhitelist(
	ctx context.Context,
	c *client.Client,
	body *OrgWhitelistSettings,
) (*OrgWhitelistSettings, error) {
	path := "/api/v2/organizations/whitelist"

	query := url.Values{}
	var out *OrgWhitelistSettings
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
