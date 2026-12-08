package oauth

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteOauthClient calls the DELETE /api/v2/oauth/clients/{clientId} endpoint.
// Delete OAuth Client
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

type GetOauthAuthorizationOptions struct {
	AcceptLanguage *string
}

// GetOauthAuthorization calls the GET /api/v2/oauth/authorizations/{clientId} endpoint.
// Get a client that is authorized by the resource owner
func GetOauthAuthorization(
	ctx context.Context,
	c *client.Client,
	clientId string,
	opts *GetOauthAuthorizationOptions,
) (*OAuthAuthorization, error) {
	path := "/api/v2/oauth/authorizations/{clientId}"
	path = strings.ReplaceAll(path, "{"+"clientId"+"}", url.PathEscape(fmt.Sprint(clientId)))

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		if opts.AcceptLanguage != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("Accept-Language", *opts.AcceptLanguage)
		}
	}
	var out *OAuthAuthorization
	if err := c.DoJSONWithHeaders(ctx, "GET", path, query, headers, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetOauthAuthorizationsOptions struct {
	AcceptLanguage *string
}

// GetOauthAuthorizations calls the GET /api/v2/oauth/authorizations endpoint.
// List clients that have been authorized, requested, or revoked by the resource owner
func GetOauthAuthorizations(
	ctx context.Context,
	c *client.Client,
	opts *GetOauthAuthorizationsOptions,
) (*OAuthAuthorizationListing, error) {
	path := "/api/v2/oauth/authorizations"

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		if opts.AcceptLanguage != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("Accept-Language", *opts.AcceptLanguage)
		}
	}
	var out *OAuthAuthorizationListing
	if err := c.DoJSONWithHeaders(ctx, "GET", path, query, headers, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOauthClient calls the GET /api/v2/oauth/clients/{clientId} endpoint.
// Get OAuth Client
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

// GetOauthClientUsageQueryResult calls the GET /api/v2/oauth/clients/{clientId}/usage/query/results/{executionId} endpoint.
// Get the results of a usage query
//
// Deprecated - use GET /api/v2/usage/client/{clientId}/aggregates/query/jobs/{jobId} instead.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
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

type GetOauthClientUsageSummaryOptions struct {
	Days *string
}

// GetOauthClientUsageSummary calls the GET /api/v2/oauth/clients/{clientId}/usage/summary endpoint.
// Get a summary of OAuth client API usage
//
// Deprecated - use POST /api/v2/usage/client/{clientId}/aggregates/query/jobs instead. After calling this method, you will then need to poll for the query results based on the returned execution Id
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetOauthClientUsageSummary(
	ctx context.Context,
	c *client.Client,
	clientId string,
	opts *GetOauthClientUsageSummaryOptions,
) (*UsageExecutionResult, error) {
	path := "/api/v2/oauth/clients/{clientId}/usage/summary"
	path = strings.ReplaceAll(path, "{"+"clientId"+"}", url.PathEscape(fmt.Sprint(clientId)))

	query := url.Values{}
	if opts != nil {
		if opts.Days != nil {
			query.Set("days", *opts.Days)
		}
	}
	var out *UsageExecutionResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOauthClients calls the GET /api/v2/oauth/clients endpoint.
// The list of OAuth clients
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

type GetOauthScopeOptions struct {
	AcceptLanguage *string
}

// GetOauthScope calls the GET /api/v2/oauth/scopes/{scopeId} endpoint.
// An OAuth scope
func GetOauthScope(
	ctx context.Context,
	c *client.Client,
	scopeId string,
	opts *GetOauthScopeOptions,
) (*OAuthScope, error) {
	path := "/api/v2/oauth/scopes/{scopeId}"
	path = strings.ReplaceAll(path, "{"+"scopeId"+"}", url.PathEscape(fmt.Sprint(scopeId)))

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		if opts.AcceptLanguage != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("Accept-Language", *opts.AcceptLanguage)
		}
	}
	var out *OAuthScope
	if err := c.DoJSONWithHeaders(ctx, "GET", path, query, headers, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetOauthScopesOptions struct {
	AcceptLanguage *string
}

// GetOauthScopes calls the GET /api/v2/oauth/scopes endpoint.
// The list of OAuth scopes
func GetOauthScopes(
	ctx context.Context,
	c *client.Client,
	opts *GetOauthScopesOptions,
) (*OAuthScopeListing, error) {
	path := "/api/v2/oauth/scopes"

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		if opts.AcceptLanguage != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("Accept-Language", *opts.AcceptLanguage)
		}
	}
	var out *OAuthScopeListing
	if err := c.DoJSONWithHeaders(ctx, "GET", path, query, headers, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOauthClientSecret calls the POST /api/v2/oauth/clients/{clientId}/secret endpoint.
// Regenerate Client Secret
//
// This operation will set the client secret to a randomly generated cryptographically random value. All clients must be updated with the new secret. This operation should be used with caution.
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

// PostOauthClientUsageQuery calls the POST /api/v2/oauth/clients/{clientId}/usage/query endpoint.
// Query for OAuth client API usage
//
// Deprecated - use POST /api/v2/usage/client/{clientId}/aggregates/query/jobs instead. After calling this method, you will then need to poll for the query results based on the returned execution Id
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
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

// PostOauthClients calls the POST /api/v2/oauth/clients endpoint.
// Create OAuth client
//
// The OAuth Grant/Client is required in order to create an authentication token and gain access to PureCloud.
// The preferred authorizedGrantTypes is 'CODE' which requires applications to send a client ID and client secret. This is typically a web server.
// If the client is unable to secure the client secret then the 'TOKEN' grant type aka IMPLICIT should be used. This is would be for browser or mobile apps.
// If a client is to be used outside of the context of a user then the 'CLIENT-CREDENTIALS' grant may be used. In this case the client must be granted roles
// via the 'roleIds' field.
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

// PutOauthClient calls the PUT /api/v2/oauth/clients/{clientId} endpoint.
// Update OAuth Client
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
