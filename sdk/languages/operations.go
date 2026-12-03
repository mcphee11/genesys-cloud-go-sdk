package languages

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteLanguage: Delete Language (Deprecated)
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

// GetLanguage: Get Language (Deprecated)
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

// GetLanguages: Get the list of supported languages. (Deprecated)
func GetLanguages(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortOrder string,
	name string,
) (*LanguageEntityListing, error) {
	path := "/api/v2/languages"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if name != "" {
		query.Set("name", name)
	}
	var out *LanguageEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguagesTranslations: Get all available languages for translation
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

// GetLanguagesTranslationsBuiltin: Get the builtin translation for a language
func GetLanguagesTranslationsBuiltin(
	ctx context.Context,
	c *client.Client,
	language string,
) (map[string]any, error) {
	path := "/api/v2/languages/translations/builtin"

	query := url.Values{}
	if language != "" {
		query.Set("language", language)
	}
	var out map[string]any
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguagesTranslationsOrganization: Get effective translation for an organization by language
func GetLanguagesTranslationsOrganization(
	ctx context.Context,
	c *client.Client,
	language string,
) (map[string]any, error) {
	path := "/api/v2/languages/translations/organization"

	query := url.Values{}
	if language != "" {
		query.Set("language", language)
	}
	var out map[string]any
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguagesTranslationsUser: Get effective language translation for a user
func GetLanguagesTranslationsUser(
	ctx context.Context,
	c *client.Client,
	userId string,
) (map[string]any, error) {
	path := "/api/v2/languages/translations/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out map[string]any
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLanguages: Create Language (Deprecated)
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
