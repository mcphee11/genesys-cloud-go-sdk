package generaldataprotectionregulation

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// GetGdprRequest calls the GET /api/v2/gdpr/requests/{requestId} endpoint.
// Get an existing GDPR request
func GetGdprRequest(
	ctx context.Context,
	c *client.Client,
	requestId string,
) (*GDPRRequest, error) {
	path := "/api/v2/gdpr/requests/{requestId}"
	path = strings.ReplaceAll(path, "{"+"requestId"+"}", url.PathEscape(fmt.Sprint(requestId)))

	query := url.Values{}
	var out *GDPRRequest
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGdprRequestsOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetGdprRequests calls the GET /api/v2/gdpr/requests endpoint.
// Get all GDPR requests
func GetGdprRequests(
	ctx context.Context,
	c *client.Client,
	opts *GetGdprRequestsOptions,
) (*GDPRRequestEntityListing, error) {
	path := "/api/v2/gdpr/requests"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *GDPRRequestEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGdprRequestsAllPages fetches all pages from GetGdprRequests and concatenates Entities into a single *GDPRRequestEntityListing.
func GetGdprRequestsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetGdprRequestsOptions,
) (*GDPRRequestEntityListing, error) {
	var reqOpts GetGdprRequestsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetGdprRequests(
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

		nextPage, err := GetGdprRequests(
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

// GetGdprSubjects calls the GET /api/v2/gdpr/subjects endpoint.
// Get GDPR subjects
func GetGdprSubjects(
	ctx context.Context,
	c *client.Client,
	searchType string,
	searchValue string,
) (*GDPRSubjectEntityListing, error) {
	path := "/api/v2/gdpr/subjects"

	query := url.Values{}
	if searchType != "" {
		query.Set("searchType", searchType)
	}
	if searchValue != "" {
		query.Set("searchValue", searchValue)
	}
	var out *GDPRSubjectEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostGdprRequestsOptions struct {
	DeleteConfirmed *bool
}

// PostGdprRequests calls the POST /api/v2/gdpr/requests endpoint.
// Submit a new GDPR request
func PostGdprRequests(
	ctx context.Context,
	c *client.Client,
	body *GDPRRequest,
	opts *PostGdprRequestsOptions,
) (*GDPRRequest, error) {
	path := "/api/v2/gdpr/requests"

	query := url.Values{}
	if opts != nil {
		if opts.DeleteConfirmed != nil {
			query.Set("deleteConfirmed", fmt.Sprint(*opts.DeleteConfirmed))
		}
	}
	var out *GDPRRequest
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
