package webdeployments

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteWebdeploymentsConfiguration calls the DELETE /api/v2/webdeployments/configurations/{configurationId} endpoint.
// Delete all versions of a configuration
func DeleteWebdeploymentsConfiguration(
	ctx context.Context,
	c *client.Client,
	configurationId string,
) error {
	path := "/api/v2/webdeployments/configurations/{configurationId}"
	path = strings.ReplaceAll(path, "{"+"configurationId"+"}", url.PathEscape(fmt.Sprint(configurationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWebdeploymentsDeployment calls the DELETE /api/v2/webdeployments/deployments/{deploymentId} endpoint.
// Delete a deployment
func DeleteWebdeploymentsDeployment(
	ctx context.Context,
	c *client.Client,
	deploymentId string,
) error {
	path := "/api/v2/webdeployments/deployments/{deploymentId}"
	path = strings.ReplaceAll(path, "{"+"deploymentId"+"}", url.PathEscape(fmt.Sprint(deploymentId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWebdeploymentsDeploymentCobrowseSessionId calls the DELETE /api/v2/webdeployments/deployments/{deploymentId}/cobrowse/{sessionId} endpoint.
// Deletes a cobrowse session
func DeleteWebdeploymentsDeploymentCobrowseSessionId(
	ctx context.Context,
	c *client.Client,
	deploymentId string,
	sessionId string,
) (*Empty, error) {
	path := "/api/v2/webdeployments/deployments/{deploymentId}/cobrowse/{sessionId}"
	path = strings.ReplaceAll(path, "{"+"deploymentId"+"}", url.PathEscape(fmt.Sprint(deploymentId)))
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type DeleteWebdeploymentsTokenRevokeOptions struct {
	XJourneySessionId   *string
	XJourneySessionType *string
}

// DeleteWebdeploymentsTokenRevoke calls the DELETE /api/v2/webdeployments/token/revoke endpoint.
// Invalidate JWT
func DeleteWebdeploymentsTokenRevoke(
	ctx context.Context,
	c *client.Client,
	opts *DeleteWebdeploymentsTokenRevokeOptions,
) error {
	path := "/api/v2/webdeployments/token/revoke"

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		if opts.XJourneySessionId != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("X-Journey-Session-Id", *opts.XJourneySessionId)
		}
		if opts.XJourneySessionType != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("X-Journey-Session-Type", *opts.XJourneySessionType)
		}
	}
	return c.DoJSONWithHeaders(ctx, "DELETE", path, query, headers, nil, nil)
}

// GetWebdeploymentsConfigurationVersion calls the GET /api/v2/webdeployments/configurations/{configurationId}/versions/{versionId} endpoint.
// Get a configuration version
func GetWebdeploymentsConfigurationVersion(
	ctx context.Context,
	c *client.Client,
	configurationId string,
	versionId string,
) (*WebDeploymentConfigurationVersion, error) {
	path := "/api/v2/webdeployments/configurations/{configurationId}/versions/{versionId}"
	path = strings.ReplaceAll(path, "{"+"configurationId"+"}", url.PathEscape(fmt.Sprint(configurationId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	var out *WebDeploymentConfigurationVersion
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWebdeploymentsConfigurationVersionsOptions struct {
	PageSize *string
	Before   *string
	After    *string
}

// GetWebdeploymentsConfigurationVersions calls the GET /api/v2/webdeployments/configurations/{configurationId}/versions endpoint.
// Get the versions of a configuration
func GetWebdeploymentsConfigurationVersions(
	ctx context.Context,
	c *client.Client,
	configurationId string,
	opts *GetWebdeploymentsConfigurationVersionsOptions,
) (*WebDeploymentConfigurationVersionEntityListing, error) {
	path := "/api/v2/webdeployments/configurations/{configurationId}/versions"
	path = strings.ReplaceAll(path, "{"+"configurationId"+"}", url.PathEscape(fmt.Sprint(configurationId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		if opts.Before != nil {
			query.Set("before", *opts.Before)
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
	}
	var out *WebDeploymentConfigurationVersionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWebdeploymentsConfigurationVersionsDraft calls the GET /api/v2/webdeployments/configurations/{configurationId}/versions/draft endpoint.
// Get the configuration draft
func GetWebdeploymentsConfigurationVersionsDraft(
	ctx context.Context,
	c *client.Client,
	configurationId string,
) (*WebDeploymentConfigurationVersion, error) {
	path := "/api/v2/webdeployments/configurations/{configurationId}/versions/draft"
	path = strings.ReplaceAll(path, "{"+"configurationId"+"}", url.PathEscape(fmt.Sprint(configurationId)))

	query := url.Values{}
	var out *WebDeploymentConfigurationVersion
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWebdeploymentsConfigurationsOptions struct {
	PageSize          *string
	Before            *string
	After             *string
	ShowOnlyPublished *bool
}

// GetWebdeploymentsConfigurations calls the GET /api/v2/webdeployments/configurations endpoint.
// View configuration drafts
func GetWebdeploymentsConfigurations(
	ctx context.Context,
	c *client.Client,
	opts *GetWebdeploymentsConfigurationsOptions,
) (*WebDeploymentConfigurationVersionEntityListing, error) {
	path := "/api/v2/webdeployments/configurations"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		if opts.Before != nil {
			query.Set("before", *opts.Before)
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.ShowOnlyPublished != nil {
			query.Set("showOnlyPublished", fmt.Sprint(*opts.ShowOnlyPublished))
		}
	}
	var out *WebDeploymentConfigurationVersionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWebdeploymentsDeploymentOptions struct {
	Expand []string
}

// GetWebdeploymentsDeployment calls the GET /api/v2/webdeployments/deployments/{deploymentId} endpoint.
// Get a deployment
func GetWebdeploymentsDeployment(
	ctx context.Context,
	c *client.Client,
	deploymentId string,
	opts *GetWebdeploymentsDeploymentOptions,
) (*WebDeployment, error) {
	path := "/api/v2/webdeployments/deployments/{deploymentId}"
	path = strings.ReplaceAll(path, "{"+"deploymentId"+"}", url.PathEscape(fmt.Sprint(deploymentId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *WebDeployment
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWebdeploymentsDeploymentCobrowseSessionId calls the GET /api/v2/webdeployments/deployments/{deploymentId}/cobrowse/{sessionId} endpoint.
// Retrieves a cobrowse session
func GetWebdeploymentsDeploymentCobrowseSessionId(
	ctx context.Context,
	c *client.Client,
	deploymentId string,
	sessionId string,
) (*CobrowseWebMessagingSession, error) {
	path := "/api/v2/webdeployments/deployments/{deploymentId}/cobrowse/{sessionId}"
	path = strings.ReplaceAll(path, "{"+"deploymentId"+"}", url.PathEscape(fmt.Sprint(deploymentId)))
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))

	query := url.Values{}
	var out *CobrowseWebMessagingSession
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWebdeploymentsDeploymentConfigurationsOptions struct {
	Type   *string
	Expand []string
}

// GetWebdeploymentsDeploymentConfigurations calls the GET /api/v2/webdeployments/deployments/{deploymentId}/configurations endpoint.
// Get active configuration for a given deployment
func GetWebdeploymentsDeploymentConfigurations(
	ctx context.Context,
	c *client.Client,
	deploymentId string,
	opts *GetWebdeploymentsDeploymentConfigurationsOptions,
) (*WebDeploymentActiveConfigurationOnDeployment, error) {
	path := "/api/v2/webdeployments/deployments/{deploymentId}/configurations"
	path = strings.ReplaceAll(path, "{"+"deploymentId"+"}", url.PathEscape(fmt.Sprint(deploymentId)))

	query := url.Values{}
	if opts != nil {
		if opts.Type != nil {
			query.Set("type", *opts.Type)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *WebDeploymentActiveConfigurationOnDeployment
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWebdeploymentsDeploymentIdentityresolution calls the GET /api/v2/webdeployments/deployments/{deploymentId}/identityresolution endpoint.
// Get a deployment identity resolution setting.
func GetWebdeploymentsDeploymentIdentityresolution(
	ctx context.Context,
	c *client.Client,
	deploymentId string,
) (*DeploymentIdentityResolutionConfig, error) {
	path := "/api/v2/webdeployments/deployments/{deploymentId}/identityresolution"
	path = strings.ReplaceAll(path, "{"+"deploymentId"+"}", url.PathEscape(fmt.Sprint(deploymentId)))

	query := url.Values{}
	var out *DeploymentIdentityResolutionConfig
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWebdeploymentsDeploymentsOptions struct {
	PageSize *string
	Before   *string
	After    *string
	Expand   []string
}

// GetWebdeploymentsDeployments calls the GET /api/v2/webdeployments/deployments endpoint.
// Get deployments
func GetWebdeploymentsDeployments(
	ctx context.Context,
	c *client.Client,
	opts *GetWebdeploymentsDeploymentsOptions,
) (*ExpandableWebDeploymentEntityListing, error) {
	path := "/api/v2/webdeployments/deployments"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		if opts.Before != nil {
			query.Set("before", *opts.Before)
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *ExpandableWebDeploymentEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWebdeploymentsConfigurationVersionsDraftPublish calls the POST /api/v2/webdeployments/configurations/{configurationId}/versions/draft/publish endpoint.
// Publish the configuration draft and create a new version
func PostWebdeploymentsConfigurationVersionsDraftPublish(
	ctx context.Context,
	c *client.Client,
	configurationId string,
) (*WebDeploymentConfigurationVersion, error) {
	path := "/api/v2/webdeployments/configurations/{configurationId}/versions/draft/publish"
	path = strings.ReplaceAll(path, "{"+"configurationId"+"}", url.PathEscape(fmt.Sprint(configurationId)))

	query := url.Values{}
	var out *WebDeploymentConfigurationVersion
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWebdeploymentsConfigurations calls the POST /api/v2/webdeployments/configurations endpoint.
// Create a configuration draft
func PostWebdeploymentsConfigurations(
	ctx context.Context,
	c *client.Client,
	body *WebDeploymentConfigurationVersion,
) (*WebDeploymentConfigurationVersion, error) {
	path := "/api/v2/webdeployments/configurations"

	query := url.Values{}
	var out *WebDeploymentConfigurationVersion
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWebdeploymentsDeployments calls the POST /api/v2/webdeployments/deployments endpoint.
// Create a deployment
func PostWebdeploymentsDeployments(
	ctx context.Context,
	c *client.Client,
	body *WebDeployment,
) (*WebDeployment, error) {
	path := "/api/v2/webdeployments/deployments"

	query := url.Values{}
	var out *WebDeployment
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWebdeploymentsTokenOauthcodegrantjwtexchange calls the POST /api/v2/webdeployments/token/oauthcodegrantjwtexchange endpoint.
// Exchange an oAuth code (obtained using the Authorization Code Flow or Implicit flow) for a JWT that can be used by webdeployments.
func PostWebdeploymentsTokenOauthcodegrantjwtexchange(
	ctx context.Context,
	c *client.Client,
	body *WebDeploymentsOAuthExchangeRequest,
) (*WebDeploymentsAuthorizationResponse, error) {
	path := "/api/v2/webdeployments/token/oauthcodegrantjwtexchange"

	query := url.Values{}
	var out *WebDeploymentsAuthorizationResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWebdeploymentsTokenRefresh calls the POST /api/v2/webdeployments/token/refresh endpoint.
// Refresh a JWT.
func PostWebdeploymentsTokenRefresh(
	ctx context.Context,
	c *client.Client,
	body *WebDeploymentsRefreshJWTRequest,
) (*SignedData, error) {
	path := "/api/v2/webdeployments/token/refresh"

	query := url.Values{}
	var out *SignedData
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutWebdeploymentsConfigurationVersionsDraft calls the PUT /api/v2/webdeployments/configurations/{configurationId}/versions/draft endpoint.
// Update the configuration draft
func PutWebdeploymentsConfigurationVersionsDraft(
	ctx context.Context,
	c *client.Client,
	configurationId string,
	body *WebDeploymentConfigurationVersion,
) (*WebDeploymentConfigurationVersion, error) {
	path := "/api/v2/webdeployments/configurations/{configurationId}/versions/draft"
	path = strings.ReplaceAll(path, "{"+"configurationId"+"}", url.PathEscape(fmt.Sprint(configurationId)))

	query := url.Values{}
	var out *WebDeploymentConfigurationVersion
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutWebdeploymentsDeployment calls the PUT /api/v2/webdeployments/deployments/{deploymentId} endpoint.
// Update a deployment
func PutWebdeploymentsDeployment(
	ctx context.Context,
	c *client.Client,
	deploymentId string,
	body *WebDeployment,
) (*WebDeployment, error) {
	path := "/api/v2/webdeployments/deployments/{deploymentId}"
	path = strings.ReplaceAll(path, "{"+"deploymentId"+"}", url.PathEscape(fmt.Sprint(deploymentId)))

	query := url.Values{}
	var out *WebDeployment
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutWebdeploymentsDeploymentIdentityresolution calls the PUT /api/v2/webdeployments/deployments/{deploymentId}/identityresolution endpoint.
// Update identity resolution settings for a deployment.
func PutWebdeploymentsDeploymentIdentityresolution(
	ctx context.Context,
	c *client.Client,
	deploymentId string,
	body *DeploymentIdentityResolutionConfig,
) (*DeploymentIdentityResolutionConfig, error) {
	path := "/api/v2/webdeployments/deployments/{deploymentId}/identityresolution"
	path = strings.ReplaceAll(path, "{"+"deploymentId"+"}", url.PathEscape(fmt.Sprint(deploymentId)))

	query := url.Values{}
	var out *DeploymentIdentityResolutionConfig
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
