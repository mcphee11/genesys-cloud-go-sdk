package locations

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteLocation calls the DELETE /api/v2/locations/{locationId} endpoint.
// Delete a location
func DeleteLocation(
	ctx context.Context,
	c *client.Client,
	locationId string,
) error {
	path := "/api/v2/locations/{locationId}"
	path = strings.ReplaceAll(path, "{"+"locationId"+"}", url.PathEscape(fmt.Sprint(locationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type GetLocationOptions struct {
	Expand []string
}

// GetLocation calls the GET /api/v2/locations/{locationId} endpoint.
// Get Location by ID.
func GetLocation(
	ctx context.Context,
	c *client.Client,
	locationId string,
	opts *GetLocationOptions,
) (*LocationDefinition, error) {
	path := "/api/v2/locations/{locationId}"
	path = strings.ReplaceAll(path, "{"+"locationId"+"}", url.PathEscape(fmt.Sprint(locationId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *LocationDefinition
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLocationSublocations calls the GET /api/v2/locations/{locationId}/sublocations endpoint.
// Get sublocations for location ID.
func GetLocationSublocations(
	ctx context.Context,
	c *client.Client,
	locationId string,
) (*LocationEntityListing, error) {
	path := "/api/v2/locations/{locationId}/sublocations"
	path = strings.ReplaceAll(path, "{"+"locationId"+"}", url.PathEscape(fmt.Sprint(locationId)))

	query := url.Values{}
	var out *LocationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetLocationsOptions struct {
	PageSize   *int
	PageNumber *int
	Id         []string
	SortOrder  *string
}

// GetLocations calls the GET /api/v2/locations endpoint.
// Get a list of all locations.
func GetLocations(
	ctx context.Context,
	c *client.Client,
	opts *GetLocationsOptions,
) (*LocationEntityListing, error) {
	path := "/api/v2/locations"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *LocationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetLocationsSearchOptions struct {
	Expand []string
}

// GetLocationsSearch calls the GET /api/v2/locations/search endpoint.
// Search locations using the q64 value returned from a previous search
func GetLocationsSearch(
	ctx context.Context,
	c *client.Client,
	q64 string,
	opts *GetLocationsSearchOptions,
) (*LocationsSearchResponse, error) {
	path := "/api/v2/locations/search"

	query := url.Values{}
	if q64 != "" {
		query.Set("q64", q64)
	}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *LocationsSearchResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchLocation calls the PATCH /api/v2/locations/{locationId} endpoint.
// Update a location
func PatchLocation(
	ctx context.Context,
	c *client.Client,
	locationId string,
	body *LocationUpdateDefinition,
) (*LocationDefinition, error) {
	path := "/api/v2/locations/{locationId}"
	path = strings.ReplaceAll(path, "{"+"locationId"+"}", url.PathEscape(fmt.Sprint(locationId)))

	query := url.Values{}
	var out *LocationDefinition
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLocations calls the POST /api/v2/locations endpoint.
// Create a location
func PostLocations(
	ctx context.Context,
	c *client.Client,
	body *LocationCreateDefinition,
) (*LocationDefinition, error) {
	path := "/api/v2/locations"

	query := url.Values{}
	var out *LocationDefinition
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLocationsSearch calls the POST /api/v2/locations/search endpoint.
// Search locations
func PostLocationsSearch(
	ctx context.Context,
	c *client.Client,
	body *LocationSearchRequest,
) (*LocationsSearchResponse, error) {
	path := "/api/v2/locations/search"

	query := url.Values{}
	var out *LocationsSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
