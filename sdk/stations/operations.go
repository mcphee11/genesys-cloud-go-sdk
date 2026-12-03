package stations

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteStationAssociateduser: Unassigns the user assigned to this station
func DeleteStationAssociateduser(
	ctx context.Context,
	c *client.Client,
	stationId string,
) error {
	path := "/api/v2/stations/{stationId}/associateduser"
	path = strings.ReplaceAll(path, "{"+"stationId"+"}", url.PathEscape(fmt.Sprint(stationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetStation: Get station.
func GetStation(
	ctx context.Context,
	c *client.Client,
	stationId string,
) (*Station, error) {
	path := "/api/v2/stations/{stationId}"
	path = strings.ReplaceAll(path, "{"+"stationId"+"}", url.PathEscape(fmt.Sprint(stationId)))

	query := url.Values{}
	var out *Station
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetStations: Get the list of available stations.
func GetStations(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	name string,
	userSelectable string,
	webRtcUserId string,
	id string,
	lineAppearanceId string,
) (*StationEntityListing, error) {
	path := "/api/v2/stations"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if name != "" {
		query.Set("name", name)
	}
	if userSelectable != "" {
		query.Set("userSelectable", userSelectable)
	}
	if webRtcUserId != "" {
		query.Set("webRtcUserId", webRtcUserId)
	}
	if id != "" {
		query.Set("id", id)
	}
	if lineAppearanceId != "" {
		query.Set("lineAppearanceId", lineAppearanceId)
	}
	var out *StationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}
