package locations

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteLocation: Delete a location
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

// GetLocation: Get Location by ID.
func GetLocation(
	ctx context.Context,
	c *client.Client,
	locationId string,
	expand []string,
) (*LocationDefinition, error) {
	path := "/api/v2/locations/{locationId}"
	path = strings.ReplaceAll(path, "{"+"locationId"+"}", url.PathEscape(fmt.Sprint(locationId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *LocationDefinition
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLocationSublocations: Get sublocations for location ID.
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

// GetLocations: Get a list of all locations.
func GetLocations(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	id []string,
	sortOrder string,
) (*LocationEntityListing, error) {
	path := "/api/v2/locations"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *LocationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLocationsSearch: Search locations using the q64 value returned from a previous search
func GetLocationsSearch(
	ctx context.Context,
	c *client.Client,
	q64 string,
	expand []string,
) (*LocationsSearchResponse, error) {
	path := "/api/v2/locations/search"

	query := url.Values{}
	if q64 != "" {
		query.Set("q64", q64)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *LocationsSearchResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchLocation: Update a location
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

// PostLocations: Create a location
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

// PostLocationsSearch: Search locations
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
