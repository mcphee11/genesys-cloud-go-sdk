package oauth

import (
	"context"
	"fmt"
	"net/http"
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

type GetOauthAuthorizationOptions struct {
	AcceptLanguage *string
}

// GetOauthAuthorization: Get a client that is authorized by the resource owner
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

// GetOauthAuthorizations: List clients that have been authorized, requested, or revoked by the resource owner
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

// GetOauthClientUsageSummary: Get a summary of OAuth client API usage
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

type GetOauthScopeOptions struct {
	AcceptLanguage *string
}

// GetOauthScope: An OAuth scope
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

// GetOauthScopes: The list of OAuth scopes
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
