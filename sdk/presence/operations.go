package presence

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeletePresenceDefinition: Delete a Presence Definition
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

// DeletePresenceSource: Delete a Presence Source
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

// DeletePresencedefinition: Delete a Presence Definition. Apps should migrate to use DELETE /api/v2/presence/definitions/{definitionId} instead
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

// GetPresenceDefinition: Get a Presence Definition
func GetPresenceDefinition(
	ctx context.Context,
	c *client.Client,
	definitionId string,
	localeCode string,
) (*OrganizationPresenceDefinition, error) {
	path := "/api/v2/presence/definitions/{definitionId}"
	path = strings.ReplaceAll(path, "{"+"definitionId"+"}", url.PathEscape(fmt.Sprint(definitionId)))

	query := url.Values{}
	if localeCode != "" {
		query.Set("localeCode", localeCode)
	}
	var out *OrganizationPresenceDefinition
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetPresenceDefinitions: Get a list of Presence Definitions. View permission enforcement only applies to presence definitions assigned to a division
func GetPresenceDefinitions(
	ctx context.Context,
	c *client.Client,
	deactivated string,
	divisionId []string,
	localeCode string,
) (*OrganizationPresenceDefinitionEntityListing, error) {
	path := "/api/v2/presence/definitions"

	query := url.Values{}
	if deactivated != "" {
		query.Set("deactivated", deactivated)
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	if localeCode != "" {
		query.Set("localeCode", localeCode)
	}
	var out *OrganizationPresenceDefinitionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetPresenceSettings: Get the presence settings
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

// GetPresenceSource: Get a Presence Source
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

// GetPresenceSources: Get a list of Presence Sources
func GetPresenceSources(
	ctx context.Context,
	c *client.Client,
	deactivated string,
) (*SourceEntityListing, error) {
	path := "/api/v2/presence/sources"

	query := url.Values{}
	if deactivated != "" {
		query.Set("deactivated", deactivated)
	}
	var out *SourceEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetPresenceUserPrimarysource: Get a user's Primary Presence Source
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

// GetPresencedefinition: Get a Presence Definition. Apps should migrate to use GET /api/v2/presence/definitions/{definitionId} instead
func GetPresencedefinition(
	ctx context.Context,
	c *client.Client,
	presenceId string,
	localeCode string,
) (*OrganizationPresence, error) {
	path := "/api/v2/presencedefinitions/{presenceId}"
	path = strings.ReplaceAll(path, "{"+"presenceId"+"}", url.PathEscape(fmt.Sprint(presenceId)))

	query := url.Values{}
	if localeCode != "" {
		query.Set("localeCode", localeCode)
	}
	var out *OrganizationPresence
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetPresencedefinitions: Get an Organization's list of Presence Definitions. Apps should migrate to use GET /api/v2/presence/definitions instead
func GetPresencedefinitions(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	deleted string,
	localeCode string,
) (*OrganizationPresenceEntityListing, error) {
	path := "/api/v2/presencedefinitions"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if deleted != "" {
		query.Set("deleted", deleted)
	}
	if localeCode != "" {
		query.Set("localeCode", localeCode)
	}
	var out *OrganizationPresenceEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSystempresences: Get the list of SystemPresences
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

// GetUserPresence: Get a user's Presence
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

// GetUserPresencesPurecloud: Get a user's Genesys Cloud presence.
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

// GetUsersPresenceBulk: Get bulk user presences for a single presence source
func GetUsersPresenceBulk(
	ctx context.Context,
	c *client.Client,
	sourceId string,
	id []string,
) ([]*UcUserPresence, error) {
	path := "/api/v2/users/presences/{sourceId}/bulk"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	var out []*UcUserPresence
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersPresencesPurecloudBulk: Get bulk user presences for a Genesys Cloud (PURECLOUD) presence source
func GetUsersPresencesPurecloudBulk(
	ctx context.Context,
	c *client.Client,
	id []string,
) ([]*UcUserPresence, error) {
	path := "/api/v2/users/presences/purecloud/bulk"

	query := url.Values{}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	var out []*UcUserPresence
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchUserPresence: Patch a user's Presence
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

// PatchUserPresencesPurecloud: Patch a Genesys Cloud user's presence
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

// PostPresenceDefinitions: Create a Presence Definition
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

// PostPresenceSources: Create a Presence Source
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

// PostPresencedefinitions: Create a Presence Definition. Apps should migrate to use POST /api/v2/presence/definitions instead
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

// PutPresenceDefinition: Update a Presence Definition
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

// PutPresenceSettings: Update the presence settings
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

// PutPresenceSource: Update a Presence Source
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

// PutPresenceUserPrimarysource: Update a user's Primary Presence Source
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

// PutPresencedefinition: Update a Presence Definition. Apps should migrate to use PUT /api/v2/presence/definitions/{definitionId} instead)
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

// PutUsersPresencesBulk: Update bulk user Presences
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
