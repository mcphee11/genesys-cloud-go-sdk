package search

import (
	"context"
	"fmt"
	"net/url"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// GetDocumentationGknSearch: Search gkn documentation using the q64 value returned from a previous search
func GetDocumentationGknSearch(
	ctx context.Context,
	c *client.Client,
	q64 string,
) (*GKNDocumentationSearchResponse, error) {
	path := "/api/v2/documentation/gkn/search"

	query := url.Values{}
	if q64 != "" {
		query.Set("q64", q64)
	}
	var out *GKNDocumentationSearchResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetDocumentationSearch: Search documentation using the q64 value returned from a previous search
func GetDocumentationSearch(
	ctx context.Context,
	c *client.Client,
	q64 string,
) (*DocumentationSearchResponse, error) {
	path := "/api/v2/documentation/search"

	query := url.Values{}
	if q64 != "" {
		query.Set("q64", q64)
	}
	var out *DocumentationSearchResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSearch: Search using the q64 value returned from a previous search.
func GetSearch(
	ctx context.Context,
	c *client.Client,
	q64 string,
	expand []string,
	profile bool,
) (*JsonNodeSearchResponse, error) {
	path := "/api/v2/search"

	query := url.Values{}
	if q64 != "" {
		query.Set("q64", q64)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	query.Set("profile", fmt.Sprint(profile))
	var out *JsonNodeSearchResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSearchSuggest: Suggest resources using the q64 value returned from a previous suggest query.
func GetSearchSuggest(
	ctx context.Context,
	c *client.Client,
	q64 string,
	expand []string,
	profile bool,
) (*JsonNodeSearchResponse, error) {
	path := "/api/v2/search/suggest"

	query := url.Values{}
	if q64 != "" {
		query.Set("q64", q64)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	query.Set("profile", fmt.Sprint(profile))
	var out *JsonNodeSearchResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostDocumentationGknSearch: Search gkn documentation
func PostDocumentationGknSearch(
	ctx context.Context,
	c *client.Client,
	body *GKNDocumentationSearchRequest,
) (*GKNDocumentationSearchResponse, error) {
	path := "/api/v2/documentation/gkn/search"

	query := url.Values{}
	var out *GKNDocumentationSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostDocumentationSearch: Search documentation
func PostDocumentationSearch(
	ctx context.Context,
	c *client.Client,
	body *DocumentationSearchRequest,
) (*DocumentationSearchResponse, error) {
	path := "/api/v2/documentation/search"

	query := url.Values{}
	var out *DocumentationSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSearch: Search resources.
func PostSearch(
	ctx context.Context,
	c *client.Client,
	profile bool,
	body *SearchRequest,
) (*JsonNodeSearchResponse, error) {
	path := "/api/v2/search"

	query := url.Values{}
	query.Set("profile", fmt.Sprint(profile))
	var out *JsonNodeSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSearchSuggest: Suggest resources.
func PostSearchSuggest(
	ctx context.Context,
	c *client.Client,
	profile bool,
	body *SuggestSearchRequest,
) (*JsonNodeSearchResponse, error) {
	path := "/api/v2/search/suggest"

	query := url.Values{}
	query.Set("profile", fmt.Sprint(profile))
	var out *JsonNodeSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSpeechandtextanalyticsTranscriptsSearch: Search resources.
func PostSpeechandtextanalyticsTranscriptsSearch(
	ctx context.Context,
	c *client.Client,
	body *TranscriptSearchRequest,
) (*JsonSearchResponse, error) {
	path := "/api/v2/speechandtextanalytics/transcripts/search"

	query := url.Values{}
	var out *JsonSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
