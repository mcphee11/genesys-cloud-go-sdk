package utilities

import (
	"context"
	"fmt"
	"net/url"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// GetDate calls the GET /api/v2/date endpoint.
// Get the current system date/time
func GetDate(
	ctx context.Context,
	c *client.Client,
) (*ServerDate, error) {
	path := "/api/v2/date"

	query := url.Values{}
	var out *ServerDate
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIpranges calls the GET /api/v2/ipranges endpoint.
// Get public ip address ranges for Genesys Cloud
func GetIpranges(
	ctx context.Context,
	c *client.Client,
) (*IpAddressRangeListing, error) {
	path := "/api/v2/ipranges"

	query := url.Values{}
	var out *IpAddressRangeListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTimezonesOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetTimezones calls the GET /api/v2/timezones endpoint.
// Get time zones list
func GetTimezones(
	ctx context.Context,
	c *client.Client,
	opts *GetTimezonesOptions,
) (*TimeZoneEntityListing, error) {
	path := "/api/v2/timezones"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *TimeZoneEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTimezonesAllPages fetches all pages from GetTimezones and concatenates Entities into a single *TimeZoneEntityListing.
func GetTimezonesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetTimezonesOptions,
) (*TimeZoneEntityListing, error) {
	var reqOpts GetTimezonesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTimezones(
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

		nextPage, err := GetTimezones(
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

// PostCertificateDetails calls the POST /api/v2/certificate/details endpoint.
// Returns the information about an X509 PEM encoded certificate or certificate chain.
func PostCertificateDetails(
	ctx context.Context,
	c *client.Client,
	body *Certificate,
) (*ParsedCertificate, error) {
	path := "/api/v2/certificate/details"

	query := url.Values{}
	var out *ParsedCertificate
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
