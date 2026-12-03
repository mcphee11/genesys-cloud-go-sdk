package tokens

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteToken: Delete all auth tokens for the specified user.
func DeleteToken(
	ctx context.Context,
	c *client.Client,
	userId string,
) error {
	path := "/api/v2/tokens/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTokensMe: Delete auth token used to make the request.
func DeleteTokensMe(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/tokens/me"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetTokensMe: Fetch information about the current token
func GetTokensMe(
	ctx context.Context,
	c *client.Client,
	preserveIdleTTL bool,
) (*TokenInfo, error) {
	path := "/api/v2/tokens/me"

	query := url.Values{}
	query.Set("preserveIdleTTL", fmt.Sprint(preserveIdleTTL))
	var out *TokenInfo
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTokensTimeout: Get the current Idle Token Timeout Value
func GetTokensTimeout(
	ctx context.Context,
	c *client.Client,
) (*IdleTokenTimeout, error) {
	path := "/api/v2/tokens/timeout"

	query := url.Values{}
	var out *IdleTokenTimeout
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutTokensTimeout: Update or Enable/Disable the Idle Token Timeout
func PutTokensTimeout(
	ctx context.Context,
	c *client.Client,
	body *IdleTokenTimeout,
) (*IdleTokenTimeout, error) {
	path := "/api/v2/tokens/timeout"

	query := url.Values{}
	var out *IdleTokenTimeout
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
