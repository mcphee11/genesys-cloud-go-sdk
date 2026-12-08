package geolocation

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// GetGeolocationsSettings: Get a organization's GeolocationSettings
func GetGeolocationsSettings(
	ctx context.Context,
	c *client.Client,
) (*GeolocationSettings, error) {
	path := "/api/v2/geolocations/settings"

	query := url.Values{}
	var out *GeolocationSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserGeolocation: Get a user's Geolocation
func GetUserGeolocation(
	ctx context.Context,
	c *client.Client,
	userId string,
	clientId string,
) (*Geolocation, error) {
	path := "/api/v2/users/{userId}/geolocations/{clientId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"clientId"+"}", url.PathEscape(fmt.Sprint(clientId)))

	query := url.Values{}
	var out *Geolocation
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchGeolocationsSettings: Patch a organization's GeolocationSettings
func PatchGeolocationsSettings(
	ctx context.Context,
	c *client.Client,
	body *GeolocationSettings,
) (*GeolocationSettings, error) {
	path := "/api/v2/geolocations/settings"

	query := url.Values{}
	var out *GeolocationSettings
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchUserGeolocation: Patch a user's Geolocation
//
// The geolocation object can be patched one of three ways. Option 1: Set the 'primary' property to true. This will set the client as the user's primary geolocation source.  Option 2: Provide the 'latitude' and 'longitude' values.  This will enqueue an asynchronous update of the 'city', 'region', and 'country', generating a notification. A subsequent GET operation will include the new values for 'city', 'region' and 'country'.  Option 3:  Provide the 'city', 'region', 'country' values.  Option 1 can be combined with Option 2 or Option 3.  For example, update the client as primary and provide latitude and longitude values.
func PatchUserGeolocation(
	ctx context.Context,
	c *client.Client,
	userId string,
	clientId string,
	body *Geolocation,
) (*Geolocation, error) {
	path := "/api/v2/users/{userId}/geolocations/{clientId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"clientId"+"}", url.PathEscape(fmt.Sprint(clientId)))

	query := url.Values{}
	var out *Geolocation
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
