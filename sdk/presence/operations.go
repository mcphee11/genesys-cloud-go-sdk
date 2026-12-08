package presence

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeletePresenceDefinition calls the DELETE /api/v2/presence/definitions/{definitionId} endpoint.
// Delete a Presence Definition
func DeletePresenceDefinition(
	ctx context.Context,
	c *client.Client,
	definitionId string,
) error {
	path := "/api/v2/presence/definitions/{definitionId}"
	path = strings.ReplaceAll(path, "{"+"definitionId"+"}", url.PathEscape(fmt.Sprint(definitionId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeletePresenceSource calls the DELETE /api/v2/presence/sources/{sourceId} endpoint.
// Delete a Presence Source
func DeletePresenceSource(
	ctx context.Context,
	c *client.Client,
	sourceId string,
) error {
	path := "/api/v2/presence/sources/{sourceId}"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeletePresencedefinition calls the DELETE /api/v2/presencedefinitions/{presenceId} endpoint.
// Delete a Presence Definition. Apps should migrate to use DELETE /api/v2/presence/definitions/{definitionId} instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func DeletePresencedefinition(
	ctx context.Context,
	c *client.Client,
	presenceId string,
) error {
	path := "/api/v2/presencedefinitions/{presenceId}"
	path = strings.ReplaceAll(path, "{"+"presenceId"+"}", url.PathEscape(fmt.Sprint(presenceId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type GetPresenceDefinitionOptions struct {
	LocaleCode *string
}

// GetPresenceDefinition calls the GET /api/v2/presence/definitions/{definitionId} endpoint.
// Get a Presence Definition
func GetPresenceDefinition(
	ctx context.Context,
	c *client.Client,
	definitionId string,
	opts *GetPresenceDefinitionOptions,
) (*OrganizationPresenceDefinition, error) {
	path := "/api/v2/presence/definitions/{definitionId}"
	path = strings.ReplaceAll(path, "{"+"definitionId"+"}", url.PathEscape(fmt.Sprint(definitionId)))

	query := url.Values{}
	if opts != nil {
		if opts.LocaleCode != nil {
			query.Set("localeCode", *opts.LocaleCode)
		}
	}
	var out *OrganizationPresenceDefinition
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetPresenceDefinitionsOptions struct {
	Deactivated *string
	DivisionId  []string
	LocaleCode  *string
}

// GetPresenceDefinitions calls the GET /api/v2/presence/definitions endpoint.
// Get a list of Presence Definitions. View permission enforcement only applies to presence definitions assigned to a division
func GetPresenceDefinitions(
	ctx context.Context,
	c *client.Client,
	opts *GetPresenceDefinitionsOptions,
) (*OrganizationPresenceDefinitionEntityListing, error) {
	path := "/api/v2/presence/definitions"

	query := url.Values{}
	if opts != nil {
		if opts.Deactivated != nil {
			query.Set("deactivated", *opts.Deactivated)
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
		if opts.LocaleCode != nil {
			query.Set("localeCode", *opts.LocaleCode)
		}
	}
	var out *OrganizationPresenceDefinitionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetPresenceSettings calls the GET /api/v2/presence/settings endpoint.
// Get the presence settings
func GetPresenceSettings(
	ctx context.Context,
	c *client.Client,
) (*PresenceSettings, error) {
	path := "/api/v2/presence/settings"

	query := url.Values{}
	var out *PresenceSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetPresenceSource calls the GET /api/v2/presence/sources/{sourceId} endpoint.
// Get a Presence Source
func GetPresenceSource(
	ctx context.Context,
	c *client.Client,
	sourceId string,
) (*Source, error) {
	path := "/api/v2/presence/sources/{sourceId}"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	var out *Source
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetPresenceSourcesOptions struct {
	Deactivated *string
}

// GetPresenceSources calls the GET /api/v2/presence/sources endpoint.
// Get a list of Presence Sources
func GetPresenceSources(
	ctx context.Context,
	c *client.Client,
	opts *GetPresenceSourcesOptions,
) (*SourceEntityListing, error) {
	path := "/api/v2/presence/sources"

	query := url.Values{}
	if opts != nil {
		if opts.Deactivated != nil {
			query.Set("deactivated", *opts.Deactivated)
		}
	}
	var out *SourceEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetPresenceUserPrimarysource calls the GET /api/v2/presence/users/{userId}/primarysource endpoint.
// Get a user's Primary Presence Source
func GetPresenceUserPrimarysource(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*UserPrimarySource, error) {
	path := "/api/v2/presence/users/{userId}/primarysource"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *UserPrimarySource
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetPresencedefinitionOptions struct {
	LocaleCode *string
}

// GetPresencedefinition calls the GET /api/v2/presencedefinitions/{presenceId} endpoint.
// Get a Presence Definition. Apps should migrate to use GET /api/v2/presence/definitions/{definitionId} instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetPresencedefinition(
	ctx context.Context,
	c *client.Client,
	presenceId string,
	opts *GetPresencedefinitionOptions,
) (*OrganizationPresence, error) {
	path := "/api/v2/presencedefinitions/{presenceId}"
	path = strings.ReplaceAll(path, "{"+"presenceId"+"}", url.PathEscape(fmt.Sprint(presenceId)))

	query := url.Values{}
	if opts != nil {
		if opts.LocaleCode != nil {
			query.Set("localeCode", *opts.LocaleCode)
		}
	}
	var out *OrganizationPresence
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetPresencedefinitionsOptions struct {
	PageNumber *int
	PageSize   *int
	Deleted    *string
	LocaleCode *string
}

// GetPresencedefinitions calls the GET /api/v2/presencedefinitions endpoint.
// Get an Organization's list of Presence Definitions. Apps should migrate to use GET /api/v2/presence/definitions instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetPresencedefinitions(
	ctx context.Context,
	c *client.Client,
	opts *GetPresencedefinitionsOptions,
) (*OrganizationPresenceEntityListing, error) {
	path := "/api/v2/presencedefinitions"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Deleted != nil {
			query.Set("deleted", *opts.Deleted)
		}
		if opts.LocaleCode != nil {
			query.Set("localeCode", *opts.LocaleCode)
		}
	}
	var out *OrganizationPresenceEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetPresencedefinitionsAllPages fetches all pages from GetPresencedefinitions and concatenates Entities into a single *OrganizationPresenceEntityListing.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetPresencedefinitionsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetPresencedefinitionsOptions,
) (*OrganizationPresenceEntityListing, error) {
	var reqOpts GetPresencedefinitionsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetPresencedefinitions(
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

		nextPage, err := GetPresencedefinitions(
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

// GetSystempresences calls the GET /api/v2/systempresences endpoint.
// Get the list of SystemPresences
func GetSystempresences(
	ctx context.Context,
	c *client.Client,
) ([]*SystemPresence, error) {
	path := "/api/v2/systempresences"

	query := url.Values{}
	var out []*SystemPresence
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserPresence calls the GET /api/v2/users/{userId}/presences/{sourceId} endpoint.
// Get a user's Presence
//
// Get a user's presence for the specified source that is not specifically listed.  Used to support custom presence sources. This endpoint does not support registered presence sources.
func GetUserPresence(
	ctx context.Context,
	c *client.Client,
	userId string,
	sourceId string,
) (*UserPresence, error) {
	path := "/api/v2/users/{userId}/presences/{sourceId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	var out *UserPresence
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserPresencesPurecloud calls the GET /api/v2/users/{userId}/presences/purecloud endpoint.
// Get a user's Genesys Cloud presence.
//
// Get the default Genesys Cloud user presence source PURECLOUD
func GetUserPresencesPurecloud(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*UserPresence, error) {
	path := "/api/v2/users/{userId}/presences/purecloud"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *UserPresence
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetUsersPresenceBulkOptions struct {
	Id []string
}

// GetUsersPresenceBulk calls the GET /api/v2/users/presences/{sourceId}/bulk endpoint.
// Get bulk user presences for a single presence source
func GetUsersPresenceBulk(
	ctx context.Context,
	c *client.Client,
	sourceId string,
	opts *GetUsersPresenceBulkOptions,
) ([]*UcUserPresence, error) {
	path := "/api/v2/users/presences/{sourceId}/bulk"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
	}
	var out []*UcUserPresence
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetUsersPresencesPurecloudBulkOptions struct {
	Id []string
}

// GetUsersPresencesPurecloudBulk calls the GET /api/v2/users/presences/purecloud/bulk endpoint.
// Get bulk user presences for a Genesys Cloud (PURECLOUD) presence source
func GetUsersPresencesPurecloudBulk(
	ctx context.Context,
	c *client.Client,
	opts *GetUsersPresencesPurecloudBulkOptions,
) ([]*UcUserPresence, error) {
	path := "/api/v2/users/presences/purecloud/bulk"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
	}
	var out []*UcUserPresence
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchUserPresence calls the PATCH /api/v2/users/{userId}/presences/{sourceId} endpoint.
// Patch a user's Presence
//
// Patch a user's presence for the specified source that is not specifically listed. This endpoint does not support registered presence sources. The presence object can be patched one of three ways. Option 1: Set the 'primary' property to true. This will set the 'source' defined in the path as the user's primary presence source. Option 2: Provide the presenceDefinition value. The 'id' is the only value required within the presenceDefinition. Option 3: Provide the message value. Option 1 can be combined with Option 2 and/or Option 3.
func PatchUserPresence(
	ctx context.Context,
	c *client.Client,
	userId string,
	sourceId string,
	body *UserPresence,
) (*UserPresence, error) {
	path := "/api/v2/users/{userId}/presences/{sourceId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	var out *UserPresence
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchUserPresencesPurecloud calls the PATCH /api/v2/users/{userId}/presences/purecloud endpoint.
// Patch a Genesys Cloud user's presence
//
// The presence object can be patched one of three ways. Option 1: Set the 'primary' property to true. This will set the PURECLOUD source as the user's primary presence source. Option 2: Provide the presenceDefinition value. The 'id' is the only value required within the presenceDefinition. Option 3: Provide the message value. Option 1 can be combined with Option 2 and/or Option 3.
func PatchUserPresencesPurecloud(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *UserPresence,
) (*UserPresence, error) {
	path := "/api/v2/users/{userId}/presences/purecloud"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *UserPresence
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostPresenceDefinitions calls the POST /api/v2/presence/definitions endpoint.
// Create a Presence Definition
func PostPresenceDefinitions(
	ctx context.Context,
	c *client.Client,
	body *OrganizationPresenceDefinition,
) (*OrganizationPresenceDefinition, error) {
	path := "/api/v2/presence/definitions"

	query := url.Values{}
	var out *OrganizationPresenceDefinition
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostPresenceSources calls the POST /api/v2/presence/sources endpoint.
// Create a Presence Source
func PostPresenceSources(
	ctx context.Context,
	c *client.Client,
	body *Source,
) (*Source, error) {
	path := "/api/v2/presence/sources"

	query := url.Values{}
	var out *Source
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostPresencedefinitions calls the POST /api/v2/presencedefinitions endpoint.
// Create a Presence Definition. Apps should migrate to use POST /api/v2/presence/definitions instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostPresencedefinitions(
	ctx context.Context,
	c *client.Client,
	body *OrganizationPresence,
) (*OrganizationPresence, error) {
	path := "/api/v2/presencedefinitions"

	query := url.Values{}
	var out *OrganizationPresence
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutPresenceDefinition calls the PUT /api/v2/presence/definitions/{definitionId} endpoint.
// Update a Presence Definition
func PutPresenceDefinition(
	ctx context.Context,
	c *client.Client,
	definitionId string,
	body *OrganizationPresenceDefinition,
) (*OrganizationPresenceDefinition, error) {
	path := "/api/v2/presence/definitions/{definitionId}"
	path = strings.ReplaceAll(path, "{"+"definitionId"+"}", url.PathEscape(fmt.Sprint(definitionId)))

	query := url.Values{}
	var out *OrganizationPresenceDefinition
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutPresenceSettings calls the PUT /api/v2/presence/settings endpoint.
// Update the presence settings
func PutPresenceSettings(
	ctx context.Context,
	c *client.Client,
	body *PresenceSettings,
) (*PresenceSettings, error) {
	path := "/api/v2/presence/settings"

	query := url.Values{}
	var out *PresenceSettings
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutPresenceSource calls the PUT /api/v2/presence/sources/{sourceId} endpoint.
// Update a Presence Source
func PutPresenceSource(
	ctx context.Context,
	c *client.Client,
	sourceId string,
	body *Source,
) (*Source, error) {
	path := "/api/v2/presence/sources/{sourceId}"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	var out *Source
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutPresenceUserPrimarysource calls the PUT /api/v2/presence/users/{userId}/primarysource endpoint.
// Update a user's Primary Presence Source
func PutPresenceUserPrimarysource(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *UserPrimarySource,
) (*UserPrimarySource, error) {
	path := "/api/v2/presence/users/{userId}/primarysource"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *UserPrimarySource
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutPresencedefinition calls the PUT /api/v2/presencedefinitions/{presenceId} endpoint.
// Update a Presence Definition. Apps should migrate to use PUT /api/v2/presence/definitions/{definitionId} instead)
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PutPresencedefinition(
	ctx context.Context,
	c *client.Client,
	presenceId string,
	body *OrganizationPresence,
) (*OrganizationPresence, error) {
	path := "/api/v2/presencedefinitions/{presenceId}"
	path = strings.ReplaceAll(path, "{"+"presenceId"+"}", url.PathEscape(fmt.Sprint(presenceId)))

	query := url.Values{}
	var out *OrganizationPresence
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutUsersPresencesBulk calls the PUT /api/v2/users/presences/bulk endpoint.
// Update bulk user Presences
func PutUsersPresencesBulk(
	ctx context.Context,
	c *client.Client,
	body []*MutableUserPresence,
) ([]*UserPresence, error) {
	path := "/api/v2/users/presences/bulk"

	query := url.Values{}
	var out []*UserPresence
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
