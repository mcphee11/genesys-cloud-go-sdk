package responsemanagement

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteResponsemanagementLibrary: Delete an existing response library.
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

// DeleteResponsemanagementResponse: Delete an existing response.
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

// DeleteResponsemanagementResponseasset: Delete response asset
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

// GetResponsemanagementLibraries: Gets a list of existing response libraries.
func GetResponsemanagementLibraries(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	messagingTemplateFilter string,
	libraryPrefix string,
) (*LibraryEntityListing, error) {
	path := "/api/v2/responsemanagement/libraries"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if messagingTemplateFilter != "" {
		query.Set("messagingTemplateFilter", messagingTemplateFilter)
	}
	if libraryPrefix != "" {
		query.Set("libraryPrefix", libraryPrefix)
	}
	var out *LibraryEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetResponsemanagementLibrariesDivisionview: Get details about an existing response library.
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

// GetResponsemanagementLibrariesDivisionviews: Gets a list of existing response libraries.
func GetResponsemanagementLibrariesDivisionviews(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	messagingTemplateFilter string,
	libraryPrefix string,
) (*LibraryDivisionViewEntityListing, error) {
	path := "/api/v2/responsemanagement/libraries/divisionviews"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if messagingTemplateFilter != "" {
		query.Set("messagingTemplateFilter", messagingTemplateFilter)
	}
	if libraryPrefix != "" {
		query.Set("libraryPrefix", libraryPrefix)
	}
	var out *LibraryDivisionViewEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetResponsemanagementLibrary: Get details about an existing response library.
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

// GetResponsemanagementResponse: Get details about an existing response.
func GetResponsemanagementResponse(
	ctx context.Context,
	c *client.Client,
	responseId string,
	expand string,
) (*Response, error) {
	path := "/api/v2/responsemanagement/responses/{responseId}"
	path = strings.ReplaceAll(path, "{"+"responseId"+"}", url.PathEscape(fmt.Sprint(responseId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *Response
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetResponsemanagementResponseasset: Get response asset information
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

// GetResponsemanagementResponseassetsStatusStatusId: Get response asset upload status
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

// GetResponsemanagementResponses: Gets a list of existing responses.
func GetResponsemanagementResponses(
	ctx context.Context,
	c *client.Client,
	libraryId string,
	pageNumber int,
	pageSize int,
	expand string,
) (*ResponseEntityListing, error) {
	path := "/api/v2/responsemanagement/responses"

	query := url.Values{}
	if libraryId != "" {
		query.Set("libraryId", libraryId)
	}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *ResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetResponsemanagementResponsesDivisionview: Get details about an existing response.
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

// PostResponsemanagementLibraries: Create a response library.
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

// PostResponsemanagementLibrariesBulk: Get response libraries.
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

// PostResponsemanagementLibrariesQuery: Query libraries using criteria. Users can set DivisionId parameter as '*' to fetch libraries that aren't associated with any divisions.
func PostResponsemanagementLibrariesQuery(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	body *QueryCriteriaQuery,
) (*LibraryEntityListing, error) {
	path := "/api/v2/responsemanagement/libraries/query"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *LibraryEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostResponsemanagementResponseassetsBulk: Get response assets.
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

// PostResponsemanagementResponseassetsSearch: Search response assets
func PostResponsemanagementResponseassetsSearch(
	ctx context.Context,
	c *client.Client,
	expand []string,
	body *ResponseAssetSearchRequest,
) (*ResponseAssetSearchResults, error) {
	path := "/api/v2/responsemanagement/responseassets/search"

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *ResponseAssetSearchResults
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostResponsemanagementResponseassetsUploads: Creates pre-signed url for uploading response asset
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

// PostResponsemanagementResponses: Create a response.
func PostResponsemanagementResponses(
	ctx context.Context,
	c *client.Client,
	expand string,
	body *Response,
) (*Response, error) {
	path := "/api/v2/responsemanagement/responses"

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *Response
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostResponsemanagementResponsesDivisionviewsQuery: Query responses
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

// PostResponsemanagementResponsesQuery: Query responses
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

// PutResponsemanagementLibrary: Update an existing response library.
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

// PutResponsemanagementResponse: Update an existing response.
func PutResponsemanagementResponse(
	ctx context.Context,
	c *client.Client,
	responseId string,
	expand string,
	body *Response,
) (*Response, error) {
	path := "/api/v2/responsemanagement/responses/{responseId}"
	path = strings.ReplaceAll(path, "{"+"responseId"+"}", url.PathEscape(fmt.Sprint(responseId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *Response
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutResponsemanagementResponseasset: Update response asset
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
