package stations

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteStationAssociateduser calls the DELETE /api/v2/stations/{stationId}/associateduser endpoint.
// Unassigns the user assigned to this station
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

// GetStation calls the GET /api/v2/stations/{stationId} endpoint.
// Get station.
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

type GetStationsOptions struct {
	PageSize         *int
	PageNumber       *int
	SortBy           *string
	Name             *string
	UserSelectable   *string
	WebRtcUserId     *string
	Id               *string
	LineAppearanceId *string
}

// GetStations calls the GET /api/v2/stations endpoint.
// Get the list of available stations.
func GetStations(
	ctx context.Context,
	c *client.Client,
	opts *GetStationsOptions,
) (*StationEntityListing, error) {
	path := "/api/v2/stations"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.UserSelectable != nil {
			query.Set("userSelectable", *opts.UserSelectable)
		}
		if opts.WebRtcUserId != nil {
			query.Set("webRtcUserId", *opts.WebRtcUserId)
		}
		if opts.Id != nil {
			query.Set("id", *opts.Id)
		}
		if opts.LineAppearanceId != nil {
			query.Set("lineAppearanceId", *opts.LineAppearanceId)
		}
	}
	var out *StationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}
