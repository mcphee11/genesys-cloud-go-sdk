package generaldataprotectionregulation

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// GetGdprRequest: Get an existing GDPR request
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

// GetGdprRequests: Get all GDPR requests
func GetGdprRequests(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
) (*GDPRRequestEntityListing, error) {
	path := "/api/v2/gdpr/requests"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *GDPRRequestEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGdprSubjects: Get GDPR subjects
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

// PostGdprRequests: Submit a new GDPR request
func PostGdprRequests(
	ctx context.Context,
	c *client.Client,
	deleteConfirmed bool,
	body *GDPRRequest,
) (*GDPRRequest, error) {
	path := "/api/v2/gdpr/requests"

	query := url.Values{}
	query.Set("deleteConfirmed", fmt.Sprint(deleteConfirmed))
	var out *GDPRRequest
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
