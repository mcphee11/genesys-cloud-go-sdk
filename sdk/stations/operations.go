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

// GetStationsAllPages fetches all pages from GetStations and concatenates Entities into a single *StationEntityListing.
func GetStationsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetStationsOptions,
) (*StationEntityListing, error) {
	var reqOpts GetStationsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetStations(
		ctx,
		c,
		&reqOpts,
	)
	if err != nil || first == nil {
		return first, err
	}

	pageCount := client.Deref(first.PageCount)
	if pageCount <= 1 || len(first.Entities) == 0 {
		first.PageNumber = client.Ptr(1)
		return first, nil
	}

	for page := 2; page <= pageCount; page++ {
		if err := ctx.Err(); err != nil {
			return first, err
		}
		reqOpts.PageNumber = client.Ptr(page)

		nextPage, err := GetStations(
			ctx,
			c,
			&reqOpts,
		)
		if err != nil {
			return first, err
		}
		if nextPage == nil || len(nextPage.Entities) == 0 {
			break
		}
		first.Entities = append(first.Entities, nextPage.Entities...)
	}
	first.PageNumber = client.Ptr(1)
	first.PageCount = client.Ptr(1)
	return first, nil
}
