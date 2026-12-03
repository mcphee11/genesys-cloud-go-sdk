package utilities

import (
	"context"
	"fmt"
	"net/url"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// GetDate: Get the current system date/time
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

// GetIpranges: Get public ip address ranges for Genesys Cloud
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

// GetTimezones: Get time zones list
func GetTimezones(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
) (*TimeZoneEntityListing, error) {
	path := "/api/v2/timezones"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *TimeZoneEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostCertificateDetails: Returns the information about an X509 PEM encoded certificate or certificate chain.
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
