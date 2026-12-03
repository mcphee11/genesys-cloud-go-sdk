package webdeployments

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteWebdeploymentsConfiguration: Delete all versions of a configuration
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

// DeleteWebdeploymentsDeployment: Delete a deployment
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

// DeleteWebdeploymentsDeploymentCobrowseSessionId: Deletes a cobrowse session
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

// DeleteWebdeploymentsTokenRevoke: Invalidate JWT
func DeleteWebdeploymentsTokenRevoke(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/webdeployments/token/revoke"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetWebdeploymentsConfigurationVersion: Get a configuration version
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

// GetWebdeploymentsConfigurationVersions: Get the versions of a configuration
func GetWebdeploymentsConfigurationVersions(
	ctx context.Context,
	c *client.Client,
	configurationId string,
	pageSize string,
	before string,
	after string,
) (*WebDeploymentConfigurationVersionEntityListing, error) {
	path := "/api/v2/webdeployments/configurations/{configurationId}/versions"
	path = strings.ReplaceAll(path, "{"+"configurationId"+"}", url.PathEscape(fmt.Sprint(configurationId)))

	query := url.Values{}
	if pageSize != "" {
		query.Set("pageSize", pageSize)
	}
	if before != "" {
		query.Set("before", before)
	}
	if after != "" {
		query.Set("after", after)
	}
	var out *WebDeploymentConfigurationVersionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWebdeploymentsConfigurationVersionsDraft: Get the configuration draft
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

// GetWebdeploymentsConfigurations: View configuration drafts
func GetWebdeploymentsConfigurations(
	ctx context.Context,
	c *client.Client,
	pageSize string,
	before string,
	after string,
	showOnlyPublished bool,
) (*WebDeploymentConfigurationVersionEntityListing, error) {
	path := "/api/v2/webdeployments/configurations"

	query := url.Values{}
	if pageSize != "" {
		query.Set("pageSize", pageSize)
	}
	if before != "" {
		query.Set("before", before)
	}
	if after != "" {
		query.Set("after", after)
	}
	query.Set("showOnlyPublished", fmt.Sprint(showOnlyPublished))
	var out *WebDeploymentConfigurationVersionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWebdeploymentsDeployment: Get a deployment
func GetWebdeploymentsDeployment(
	ctx context.Context,
	c *client.Client,
	deploymentId string,
	expand []string,
) (*WebDeployment, error) {
	path := "/api/v2/webdeployments/deployments/{deploymentId}"
	path = strings.ReplaceAll(path, "{"+"deploymentId"+"}", url.PathEscape(fmt.Sprint(deploymentId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *WebDeployment
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWebdeploymentsDeploymentCobrowseSessionId: Retrieves a cobrowse session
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

// GetWebdeploymentsDeploymentConfigurations: Get active configuration for a given deployment
func GetWebdeploymentsDeploymentConfigurations(
	ctx context.Context,
	c *client.Client,
	deploymentId string,
	pType string,
	expand []string,
) (*WebDeploymentActiveConfigurationOnDeployment, error) {
	path := "/api/v2/webdeployments/deployments/{deploymentId}/configurations"
	path = strings.ReplaceAll(path, "{"+"deploymentId"+"}", url.PathEscape(fmt.Sprint(deploymentId)))

	query := url.Values{}
	if pType != "" {
		query.Set("type", pType)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *WebDeploymentActiveConfigurationOnDeployment
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWebdeploymentsDeploymentIdentityresolution: Get a deployment identity resolution setting.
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

// GetWebdeploymentsDeployments: Get deployments
func GetWebdeploymentsDeployments(
	ctx context.Context,
	c *client.Client,
	pageSize string,
	before string,
	after string,
	expand []string,
) (*ExpandableWebDeploymentEntityListing, error) {
	path := "/api/v2/webdeployments/deployments"

	query := url.Values{}
	if pageSize != "" {
		query.Set("pageSize", pageSize)
	}
	if before != "" {
		query.Set("before", before)
	}
	if after != "" {
		query.Set("after", after)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *ExpandableWebDeploymentEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWebdeploymentsConfigurationVersionsDraftPublish: Publish the configuration draft and create a new version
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

// PostWebdeploymentsConfigurations: Create a configuration draft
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

// PostWebdeploymentsDeployments: Create a deployment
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

// PostWebdeploymentsTokenOauthcodegrantjwtexchange: Exchange an oAuth code (obtained using the Authorization Code Flow or Implicit flow) for a JWT that can be used by webdeployments.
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

// PostWebdeploymentsTokenRefresh: Refresh a JWT.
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

// PutWebdeploymentsConfigurationVersionsDraft: Update the configuration draft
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

// PutWebdeploymentsDeployment: Update a deployment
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

// PutWebdeploymentsDeploymentIdentityresolution: Update identity resolution settings for a deployment.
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
