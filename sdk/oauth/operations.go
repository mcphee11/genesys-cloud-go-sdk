package oauth

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteOauthClient: Delete OAuth Client
func DeleteOauthClient(
	ctx context.Context,
	c *client.Client,
	clientId string,
) error {
	path := "/api/v2/oauth/clients/{clientId}"
	path = strings.ReplaceAll(path, "{"+"clientId"+"}", url.PathEscape(fmt.Sprint(clientId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetOauthAuthorization: Get a client that is authorized by the resource owner
func GetOauthAuthorization(
	ctx context.Context,
	c *client.Client,
	clientId string,
) (*OAuthAuthorization, error) {
	path := "/api/v2/oauth/authorizations/{clientId}"
	path = strings.ReplaceAll(path, "{"+"clientId"+"}", url.PathEscape(fmt.Sprint(clientId)))

	query := url.Values{}
	var out *OAuthAuthorization
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOauthAuthorizations: List clients that have been authorized, requested, or revoked by the resource owner
func GetOauthAuthorizations(
	ctx context.Context,
	c *client.Client,
) (*OAuthAuthorizationListing, error) {
	path := "/api/v2/oauth/authorizations"

	query := url.Values{}
	var out *OAuthAuthorizationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOauthClient: Get OAuth Client
func GetOauthClient(
	ctx context.Context,
	c *client.Client,
	clientId string,
) (*OAuthClient, error) {
	path := "/api/v2/oauth/clients/{clientId}"
	path = strings.ReplaceAll(path, "{"+"clientId"+"}", url.PathEscape(fmt.Sprint(clientId)))

	query := url.Values{}
	var out *OAuthClient
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOauthClientUsageQueryResult: Get the results of a usage query
func GetOauthClientUsageQueryResult(
	ctx context.Context,
	c *client.Client,
	executionId string,
	clientId string,
) (*ApiUsageQueryResult, error) {
	path := "/api/v2/oauth/clients/{clientId}/usage/query/results/{executionId}"
	path = strings.ReplaceAll(path, "{"+"executionId"+"}", url.PathEscape(fmt.Sprint(executionId)))
	path = strings.ReplaceAll(path, "{"+"clientId"+"}", url.PathEscape(fmt.Sprint(clientId)))

	query := url.Values{}
	var out *ApiUsageQueryResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOauthClientUsageSummary: Get a summary of OAuth client API usage
func GetOauthClientUsageSummary(
	ctx context.Context,
	c *client.Client,
	clientId string,
	days string,
) (*UsageExecutionResult, error) {
	path := "/api/v2/oauth/clients/{clientId}/usage/summary"
	path = strings.ReplaceAll(path, "{"+"clientId"+"}", url.PathEscape(fmt.Sprint(clientId)))

	query := url.Values{}
	if days != "" {
		query.Set("days", days)
	}
	var out *UsageExecutionResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOauthClients: The list of OAuth clients
func GetOauthClients(
	ctx context.Context,
	c *client.Client,
) (*OAuthClientEntityListing, error) {
	path := "/api/v2/oauth/clients"

	query := url.Values{}
	var out *OAuthClientEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOauthScope: An OAuth scope
func GetOauthScope(
	ctx context.Context,
	c *client.Client,
	scopeId string,
) (*OAuthScope, error) {
	path := "/api/v2/oauth/scopes/{scopeId}"
	path = strings.ReplaceAll(path, "{"+"scopeId"+"}", url.PathEscape(fmt.Sprint(scopeId)))

	query := url.Values{}
	var out *OAuthScope
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOauthScopes: The list of OAuth scopes
func GetOauthScopes(
	ctx context.Context,
	c *client.Client,
) (*OAuthScopeListing, error) {
	path := "/api/v2/oauth/scopes"

	query := url.Values{}
	var out *OAuthScopeListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOauthClientSecret: Regenerate Client Secret
func PostOauthClientSecret(
	ctx context.Context,
	c *client.Client,
	clientId string,
) (*OAuthClient, error) {
	path := "/api/v2/oauth/clients/{clientId}/secret"
	path = strings.ReplaceAll(path, "{"+"clientId"+"}", url.PathEscape(fmt.Sprint(clientId)))

	query := url.Values{}
	var out *OAuthClient
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOauthClientUsageQuery: Query for OAuth client API usage
func PostOauthClientUsageQuery(
	ctx context.Context,
	c *client.Client,
	clientId string,
	body *ApiUsageClientQuery,
) (*UsageExecutionResult, error) {
	path := "/api/v2/oauth/clients/{clientId}/usage/query"
	path = strings.ReplaceAll(path, "{"+"clientId"+"}", url.PathEscape(fmt.Sprint(clientId)))

	query := url.Values{}
	var out *UsageExecutionResult
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOauthClients: Create OAuth client
func PostOauthClients(
	ctx context.Context,
	c *client.Client,
	body *OAuthClientRequest,
) (*OAuthClient, error) {
	path := "/api/v2/oauth/clients"

	query := url.Values{}
	var out *OAuthClient
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOauthClient: Update OAuth Client
func PutOauthClient(
	ctx context.Context,
	c *client.Client,
	clientId string,
	body *OAuthClientRequest,
) (*OAuthClient, error) {
	path := "/api/v2/oauth/clients/{clientId}"
	path = strings.ReplaceAll(path, "{"+"clientId"+"}", url.PathEscape(fmt.Sprint(clientId)))

	query := url.Values{}
	var out *OAuthClient
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
