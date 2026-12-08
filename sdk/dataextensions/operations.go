package dataextensions

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// GetDataextensionsCoretype calls the GET /api/v2/dataextensions/coretypes/{coretypeName} endpoint.
// Get a specific named core type.
func GetDataextensionsCoretype(
	ctx context.Context,
	c *client.Client,
	coretypeName string,
) (*Coretype, error) {
	path := "/api/v2/dataextensions/coretypes/{coretypeName}"
	path = strings.ReplaceAll(path, "{"+"coretypeName"+"}", url.PathEscape(fmt.Sprint(coretypeName)))

	query := url.Values{}
	var out *Coretype
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetDataextensionsCoretypes calls the GET /api/v2/dataextensions/coretypes endpoint.
// Get the core types from which all schemas are built.
func GetDataextensionsCoretypes(
	ctx context.Context,
	c *client.Client,
) (*CoretypeListing, error) {
	path := "/api/v2/dataextensions/coretypes"

	query := url.Values{}
	var out *CoretypeListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetDataextensionsLimits calls the GET /api/v2/dataextensions/limits endpoint.
// Get quantitative limits on schemas
func GetDataextensionsLimits(
	ctx context.Context,
	c *client.Client,
) (*SchemaQuantityLimits, error) {
	path := "/api/v2/dataextensions/limits"

	query := url.Values{}
	var out *SchemaQuantityLimits
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}
