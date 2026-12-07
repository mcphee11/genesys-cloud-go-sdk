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

type GetSearchOptions struct {
	Expand  []string
	Profile *bool
}

// GetSearch: Search using the q64 value returned from a previous search.
func GetSearch(
	ctx context.Context,
	c *client.Client,
	q64 string,
	opts *GetSearchOptions,
) (*JsonNodeSearchResponse, error) {
	path := "/api/v2/search"

	query := url.Values{}
	if q64 != "" {
		query.Set("q64", q64)
	}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.Profile != nil {
			query.Set("profile", fmt.Sprint(*opts.Profile))
		}
	}
	var out *JsonNodeSearchResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSearchSuggestOptions struct {
	Expand  []string
	Profile *bool
}

// GetSearchSuggest: Suggest resources using the q64 value returned from a previous suggest query.
func GetSearchSuggest(
	ctx context.Context,
	c *client.Client,
	q64 string,
	opts *GetSearchSuggestOptions,
) (*JsonNodeSearchResponse, error) {
	path := "/api/v2/search/suggest"

	query := url.Values{}
	if q64 != "" {
		query.Set("q64", q64)
	}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.Profile != nil {
			query.Set("profile", fmt.Sprint(*opts.Profile))
		}
	}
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

type PostSearchOptions struct {
	Profile *bool
}

// PostSearch: Search resources.
func PostSearch(
	ctx context.Context,
	c *client.Client,
	body *SearchRequest,
	opts *PostSearchOptions,
) (*JsonNodeSearchResponse, error) {
	path := "/api/v2/search"

	query := url.Values{}
	if opts != nil {
		if opts.Profile != nil {
			query.Set("profile", fmt.Sprint(*opts.Profile))
		}
	}
	var out *JsonNodeSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostSearchSuggestOptions struct {
	Profile *bool
}

// PostSearchSuggest: Suggest resources.
func PostSearchSuggest(
	ctx context.Context,
	c *client.Client,
	body *SuggestSearchRequest,
	opts *PostSearchSuggestOptions,
) (*JsonNodeSearchResponse, error) {
	path := "/api/v2/search/suggest"

	query := url.Values{}
	if opts != nil {
		if opts.Profile != nil {
			query.Set("profile", fmt.Sprint(*opts.Profile))
		}
	}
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
