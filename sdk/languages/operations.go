package languages

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteLanguage calls the DELETE /api/v2/languages/{languageId} endpoint.
// Delete Language (Deprecated)
//
// This endpoint is deprecated. Please see the Routing API (DELETE /api/v2/routing/languages/{languageId})
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func DeleteLanguage(
	ctx context.Context,
	c *client.Client,
	languageId string,
) error {
	path := "/api/v2/languages/{languageId}"
	path = strings.ReplaceAll(path, "{"+"languageId"+"}", url.PathEscape(fmt.Sprint(languageId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetLanguage calls the GET /api/v2/languages/{languageId} endpoint.
// Get Language (Deprecated)
//
// This endpoint is deprecated. Please see the Routing API (GET /api/v2/routing/languages/{languageId})
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetLanguage(
	ctx context.Context,
	c *client.Client,
	languageId string,
) (*Language, error) {
	path := "/api/v2/languages/{languageId}"
	path = strings.ReplaceAll(path, "{"+"languageId"+"}", url.PathEscape(fmt.Sprint(languageId)))

	query := url.Values{}
	var out *Language
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetLanguagesOptions struct {
	PageSize   *int
	PageNumber *int
	SortOrder  *string
	Name       *string
}

// GetLanguages calls the GET /api/v2/languages endpoint.
// Get the list of supported languages. (Deprecated)
//
// This endpoint is deprecated. Please see the Routing API (GET /api/v2/routing/languages)
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetLanguages(
	ctx context.Context,
	c *client.Client,
	opts *GetLanguagesOptions,
) (*LanguageEntityListing, error) {
	path := "/api/v2/languages"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
	}
	var out *LanguageEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguagesAllPages fetches all pages from GetLanguages and concatenates Entities into a single *LanguageEntityListing.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetLanguagesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetLanguagesOptions,
) (*LanguageEntityListing, error) {
	var reqOpts GetLanguagesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetLanguages(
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

		nextPage, err := GetLanguages(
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

// GetLanguagesTranslations calls the GET /api/v2/languages/translations endpoint.
// Get all available languages for translation
func GetLanguagesTranslations(
	ctx context.Context,
	c *client.Client,
) (*AvailableTranslations, error) {
	path := "/api/v2/languages/translations"

	query := url.Values{}
	var out *AvailableTranslations
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguagesTranslationsBuiltin calls the GET /api/v2/languages/translations/builtin endpoint.
// Get the builtin translation for a language
func GetLanguagesTranslationsBuiltin(
	ctx context.Context,
	c *client.Client,
	language string,
) (map[string]map[string]any, error) {
	path := "/api/v2/languages/translations/builtin"

	query := url.Values{}
	if language != "" {
		query.Set("language", language)
	}
	var out map[string]map[string]any
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguagesTranslationsOrganization calls the GET /api/v2/languages/translations/organization endpoint.
// Get effective translation for an organization by language
func GetLanguagesTranslationsOrganization(
	ctx context.Context,
	c *client.Client,
	language string,
) (map[string]map[string]any, error) {
	path := "/api/v2/languages/translations/organization"

	query := url.Values{}
	if language != "" {
		query.Set("language", language)
	}
	var out map[string]map[string]any
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguagesTranslationsUser calls the GET /api/v2/languages/translations/users/{userId} endpoint.
// Get effective language translation for a user
func GetLanguagesTranslationsUser(
	ctx context.Context,
	c *client.Client,
	userId string,
) (map[string]map[string]any, error) {
	path := "/api/v2/languages/translations/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out map[string]map[string]any
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLanguages calls the POST /api/v2/languages endpoint.
// Create Language (Deprecated)
//
// This endpoint is deprecated. Please see the Routing API. (POST /api/v2/routing/languages
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostLanguages(
	ctx context.Context,
	c *client.Client,
	body *Language,
) (*Language, error) {
	path := "/api/v2/languages"

	query := url.Values{}
	var out *Language
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
