package responsemanagement

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteResponsemanagementLibrary calls the DELETE /api/v2/responsemanagement/libraries/{libraryId} endpoint.
// Delete an existing response library.
//
// This will remove any responses associated with the library.
func DeleteResponsemanagementLibrary(
	ctx context.Context,
	c *client.Client,
	libraryId string,
) error {
	path := "/api/v2/responsemanagement/libraries/{libraryId}"
	path = strings.ReplaceAll(path, "{"+"libraryId"+"}", url.PathEscape(fmt.Sprint(libraryId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteResponsemanagementResponse calls the DELETE /api/v2/responsemanagement/responses/{responseId} endpoint.
// Delete an existing response.
//
// This will remove the response from any libraries associated with it.
func DeleteResponsemanagementResponse(
	ctx context.Context,
	c *client.Client,
	responseId string,
) error {
	path := "/api/v2/responsemanagement/responses/{responseId}"
	path = strings.ReplaceAll(path, "{"+"responseId"+"}", url.PathEscape(fmt.Sprint(responseId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteResponsemanagementResponseasset calls the DELETE /api/v2/responsemanagement/responseassets/{responseAssetId} endpoint.
// Delete response asset
func DeleteResponsemanagementResponseasset(
	ctx context.Context,
	c *client.Client,
	responseAssetId string,
) error {
	path := "/api/v2/responsemanagement/responseassets/{responseAssetId}"
	path = strings.ReplaceAll(path, "{"+"responseAssetId"+"}", url.PathEscape(fmt.Sprint(responseAssetId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type GetResponsemanagementLibrariesOptions struct {
	PageNumber              *int
	PageSize                *int
	MessagingTemplateFilter *string
	LibraryPrefix           *string
}

// GetResponsemanagementLibraries calls the GET /api/v2/responsemanagement/libraries endpoint.
// Gets a list of existing response libraries.
func GetResponsemanagementLibraries(
	ctx context.Context,
	c *client.Client,
	opts *GetResponsemanagementLibrariesOptions,
) (*LibraryEntityListing, error) {
	path := "/api/v2/responsemanagement/libraries"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.MessagingTemplateFilter != nil {
			query.Set("messagingTemplateFilter", *opts.MessagingTemplateFilter)
		}
		if opts.LibraryPrefix != nil {
			query.Set("libraryPrefix", *opts.LibraryPrefix)
		}
	}
	var out *LibraryEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetResponsemanagementLibrariesAllPages fetches all pages from GetResponsemanagementLibraries and concatenates Entities into a single *LibraryEntityListing.
func GetResponsemanagementLibrariesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetResponsemanagementLibrariesOptions,
) (*LibraryEntityListing, error) {
	var reqOpts GetResponsemanagementLibrariesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetResponsemanagementLibraries(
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

		nextPage, err := GetResponsemanagementLibraries(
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

// GetResponsemanagementLibrariesDivisionview calls the GET /api/v2/responsemanagement/libraries/divisionviews/{libraryId} endpoint.
// Get details about an existing response library.
func GetResponsemanagementLibrariesDivisionview(
	ctx context.Context,
	c *client.Client,
	libraryId string,
) (*LibraryDivisionView, error) {
	path := "/api/v2/responsemanagement/libraries/divisionviews/{libraryId}"
	path = strings.ReplaceAll(path, "{"+"libraryId"+"}", url.PathEscape(fmt.Sprint(libraryId)))

	query := url.Values{}
	var out *LibraryDivisionView
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetResponsemanagementLibrariesDivisionviewsOptions struct {
	PageNumber              *int
	PageSize                *int
	MessagingTemplateFilter *string
	LibraryPrefix           *string
}

// GetResponsemanagementLibrariesDivisionviews calls the GET /api/v2/responsemanagement/libraries/divisionviews endpoint.
// Gets a list of existing response libraries.
func GetResponsemanagementLibrariesDivisionviews(
	ctx context.Context,
	c *client.Client,
	opts *GetResponsemanagementLibrariesDivisionviewsOptions,
) (*LibraryDivisionViewEntityListing, error) {
	path := "/api/v2/responsemanagement/libraries/divisionviews"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.MessagingTemplateFilter != nil {
			query.Set("messagingTemplateFilter", *opts.MessagingTemplateFilter)
		}
		if opts.LibraryPrefix != nil {
			query.Set("libraryPrefix", *opts.LibraryPrefix)
		}
	}
	var out *LibraryDivisionViewEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetResponsemanagementLibrariesDivisionviewsAllPages fetches all pages from GetResponsemanagementLibrariesDivisionviews and concatenates Entities into a single *LibraryDivisionViewEntityListing.
func GetResponsemanagementLibrariesDivisionviewsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetResponsemanagementLibrariesDivisionviewsOptions,
) (*LibraryDivisionViewEntityListing, error) {
	var reqOpts GetResponsemanagementLibrariesDivisionviewsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetResponsemanagementLibrariesDivisionviews(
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

		nextPage, err := GetResponsemanagementLibrariesDivisionviews(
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

// GetResponsemanagementLibrary calls the GET /api/v2/responsemanagement/libraries/{libraryId} endpoint.
// Get details about an existing response library.
func GetResponsemanagementLibrary(
	ctx context.Context,
	c *client.Client,
	libraryId string,
) (*Library, error) {
	path := "/api/v2/responsemanagement/libraries/{libraryId}"
	path = strings.ReplaceAll(path, "{"+"libraryId"+"}", url.PathEscape(fmt.Sprint(libraryId)))

	query := url.Values{}
	var out *Library
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetResponsemanagementResponseOptions struct {
	Expand *string
}

// GetResponsemanagementResponse calls the GET /api/v2/responsemanagement/responses/{responseId} endpoint.
// Get details about an existing response.
func GetResponsemanagementResponse(
	ctx context.Context,
	c *client.Client,
	responseId string,
	opts *GetResponsemanagementResponseOptions,
) (*Response, error) {
	path := "/api/v2/responsemanagement/responses/{responseId}"
	path = strings.ReplaceAll(path, "{"+"responseId"+"}", url.PathEscape(fmt.Sprint(responseId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *Response
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetResponsemanagementResponseasset calls the GET /api/v2/responsemanagement/responseassets/{responseAssetId} endpoint.
// Get response asset information
func GetResponsemanagementResponseasset(
	ctx context.Context,
	c *client.Client,
	responseAssetId string,
) (*ResponseAsset, error) {
	path := "/api/v2/responsemanagement/responseassets/{responseAssetId}"
	path = strings.ReplaceAll(path, "{"+"responseAssetId"+"}", url.PathEscape(fmt.Sprint(responseAssetId)))

	query := url.Values{}
	var out *ResponseAsset
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetResponsemanagementResponseassetsStatusStatusId calls the GET /api/v2/responsemanagement/responseassets/status/{statusId} endpoint.
// Get response asset upload status
func GetResponsemanagementResponseassetsStatusStatusId(
	ctx context.Context,
	c *client.Client,
	statusId string,
) (*ResponseAssetStatus, error) {
	path := "/api/v2/responsemanagement/responseassets/status/{statusId}"
	path = strings.ReplaceAll(path, "{"+"statusId"+"}", url.PathEscape(fmt.Sprint(statusId)))

	query := url.Values{}
	var out *ResponseAssetStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetResponsemanagementResponsesOptions struct {
	PageNumber *int
	PageSize   *int
	Expand     *string
}

// GetResponsemanagementResponses calls the GET /api/v2/responsemanagement/responses endpoint.
// Gets a list of existing responses.
func GetResponsemanagementResponses(
	ctx context.Context,
	c *client.Client,
	libraryId string,
	opts *GetResponsemanagementResponsesOptions,
) (*ResponseEntityListing, error) {
	path := "/api/v2/responsemanagement/responses"

	query := url.Values{}
	if libraryId != "" {
		query.Set("libraryId", libraryId)
	}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *ResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetResponsemanagementResponsesAllPages fetches all pages from GetResponsemanagementResponses and concatenates Entities into a single *ResponseEntityListing.
func GetResponsemanagementResponsesAllPages(
	ctx context.Context,
	c *client.Client,
	libraryId string,
	opts *GetResponsemanagementResponsesOptions,
) (*ResponseEntityListing, error) {
	var reqOpts GetResponsemanagementResponsesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetResponsemanagementResponses(
		ctx,
		c,
		libraryId,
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

		nextPage, err := GetResponsemanagementResponses(
			ctx,
			c,
			libraryId,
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

// GetResponsemanagementResponsesDivisionview calls the GET /api/v2/responsemanagement/responses/divisionviews/{responseId} endpoint.
// Get details about an existing response.
func GetResponsemanagementResponsesDivisionview(
	ctx context.Context,
	c *client.Client,
	responseId string,
) (*ResponseDivisionView, error) {
	path := "/api/v2/responsemanagement/responses/divisionviews/{responseId}"
	path = strings.ReplaceAll(path, "{"+"responseId"+"}", url.PathEscape(fmt.Sprint(responseId)))

	query := url.Values{}
	var out *ResponseDivisionView
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostResponsemanagementLibraries calls the POST /api/v2/responsemanagement/libraries endpoint.
// Create a response library.
func PostResponsemanagementLibraries(
	ctx context.Context,
	c *client.Client,
	body *Library,
) (*Library, error) {
	path := "/api/v2/responsemanagement/libraries"

	query := url.Values{}
	var out *Library
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostResponsemanagementLibrariesBulk calls the POST /api/v2/responsemanagement/libraries/bulk endpoint.
// Get response libraries.
func PostResponsemanagementLibrariesBulk(
	ctx context.Context,
	c *client.Client,
	body *LibraryBatchRequest,
) (*LibraryEntityListing, error) {
	path := "/api/v2/responsemanagement/libraries/bulk"

	query := url.Values{}
	var out *LibraryEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostResponsemanagementLibrariesDivisionviewsQueryOptions struct {
	PageNumber *int
	PageSize   *int
}

// PostResponsemanagementLibrariesDivisionviewsQuery calls the POST /api/v2/responsemanagement/libraries/divisionviews/query endpoint.
// Query libraries using criteria.
func PostResponsemanagementLibrariesDivisionviewsQuery(
	ctx context.Context,
	c *client.Client,
	body *QueryCriteriaQuery,
	opts *PostResponsemanagementLibrariesDivisionviewsQueryOptions,
) (*LibraryDivisionViewEntityListing, error) {
	path := "/api/v2/responsemanagement/libraries/divisionviews/query"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *LibraryDivisionViewEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostResponsemanagementLibrariesQueryOptions struct {
	PageNumber *int
	PageSize   *int
}

// PostResponsemanagementLibrariesQuery calls the POST /api/v2/responsemanagement/libraries/query endpoint.
// Query libraries using criteria. Users can set DivisionId parameter as '*' to fetch libraries that aren't associated with any divisions.
func PostResponsemanagementLibrariesQuery(
	ctx context.Context,
	c *client.Client,
	body *QueryCriteriaQuery,
	opts *PostResponsemanagementLibrariesQueryOptions,
) (*LibraryEntityListing, error) {
	path := "/api/v2/responsemanagement/libraries/query"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *LibraryEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostResponsemanagementResponseassetsBulk calls the POST /api/v2/responsemanagement/responseassets/bulk endpoint.
// Get response assets.
func PostResponsemanagementResponseassetsBulk(
	ctx context.Context,
	c *client.Client,
	body *ResponseAssetBulkRequest,
) (*ResponseAssetEntityListing, error) {
	path := "/api/v2/responsemanagement/responseassets/bulk"

	query := url.Values{}
	var out *ResponseAssetEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostResponsemanagementResponseassetsSearchOptions struct {
	Expand []string
}

// PostResponsemanagementResponseassetsSearch calls the POST /api/v2/responsemanagement/responseassets/search endpoint.
// Search response assets
func PostResponsemanagementResponseassetsSearch(
	ctx context.Context,
	c *client.Client,
	body *ResponseAssetSearchRequest,
	opts *PostResponsemanagementResponseassetsSearchOptions,
) (*ResponseAssetSearchResults, error) {
	path := "/api/v2/responsemanagement/responseassets/search"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *ResponseAssetSearchResults
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostResponsemanagementResponseassetsUploads calls the POST /api/v2/responsemanagement/responseassets/uploads endpoint.
// Creates pre-signed url for uploading response asset
func PostResponsemanagementResponseassetsUploads(
	ctx context.Context,
	c *client.Client,
	body *CreateResponseAssetRequest,
) (*CreateResponseAssetResponse, error) {
	path := "/api/v2/responsemanagement/responseassets/uploads"

	query := url.Values{}
	var out *CreateResponseAssetResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostResponsemanagementResponsesOptions struct {
	Expand *string
}

// PostResponsemanagementResponses calls the POST /api/v2/responsemanagement/responses endpoint.
// Create a response.
func PostResponsemanagementResponses(
	ctx context.Context,
	c *client.Client,
	body *Response,
	opts *PostResponsemanagementResponsesOptions,
) (*Response, error) {
	path := "/api/v2/responsemanagement/responses"

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *Response
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostResponsemanagementResponsesDivisionviewsQuery calls the POST /api/v2/responsemanagement/responses/divisionviews/query endpoint.
// Query responses
func PostResponsemanagementResponsesDivisionviewsQuery(
	ctx context.Context,
	c *client.Client,
	body *ResponseQueryRequest,
) (*ResponseDivisionViewQueryResults, error) {
	path := "/api/v2/responsemanagement/responses/divisionviews/query"

	query := url.Values{}
	var out *ResponseDivisionViewQueryResults
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostResponsemanagementResponsesQuery calls the POST /api/v2/responsemanagement/responses/query endpoint.
// Query responses
func PostResponsemanagementResponsesQuery(
	ctx context.Context,
	c *client.Client,
	body *ResponseQueryRequest,
) (*ResponseQueryResults, error) {
	path := "/api/v2/responsemanagement/responses/query"

	query := url.Values{}
	var out *ResponseQueryResults
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutResponsemanagementLibrary calls the PUT /api/v2/responsemanagement/libraries/{libraryId} endpoint.
// Update an existing response library.
//
// Fields that can be updated: name. The most recent version is required for updates.
func PutResponsemanagementLibrary(
	ctx context.Context,
	c *client.Client,
	libraryId string,
	body *Library,
) (*Library, error) {
	path := "/api/v2/responsemanagement/libraries/{libraryId}"
	path = strings.ReplaceAll(path, "{"+"libraryId"+"}", url.PathEscape(fmt.Sprint(libraryId)))

	query := url.Values{}
	var out *Library
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PutResponsemanagementResponseOptions struct {
	Expand *string
}

// PutResponsemanagementResponse calls the PUT /api/v2/responsemanagement/responses/{responseId} endpoint.
// Update an existing response.
//
// Fields that can be updated: name, libraries, and texts. The most recent version is required for updates.
func PutResponsemanagementResponse(
	ctx context.Context,
	c *client.Client,
	responseId string,
	body *Response,
	opts *PutResponsemanagementResponseOptions,
) (*Response, error) {
	path := "/api/v2/responsemanagement/responses/{responseId}"
	path = strings.ReplaceAll(path, "{"+"responseId"+"}", url.PathEscape(fmt.Sprint(responseId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *Response
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutResponsemanagementResponseasset calls the PUT /api/v2/responsemanagement/responseassets/{responseAssetId} endpoint.
// Update response asset
func PutResponsemanagementResponseasset(
	ctx context.Context,
	c *client.Client,
	responseAssetId string,
	body *ResponseAssetRequest,
) (*ResponseAsset, error) {
	path := "/api/v2/responsemanagement/responseassets/{responseAssetId}"
	path = strings.ReplaceAll(path, "{"+"responseAssetId"+"}", url.PathEscape(fmt.Sprint(responseAssetId)))

	query := url.Values{}
	var out *ResponseAsset
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
