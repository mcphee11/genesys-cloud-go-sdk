package users

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteUser calls the DELETE /api/v2/users/{userId} endpoint.
// Delete user
func DeleteUser(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*Empty, error) {
	path := "/api/v2/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteUserCustomattribute calls the DELETE /api/v2/users/{userId}/customattributes/{schemaId} endpoint.
// Delete a custom attributes record.
func DeleteUserCustomattribute(
	ctx context.Context,
	c *client.Client,
	userId string,
	schemaId string,
) error {
	path := "/api/v2/users/{userId}/customattributes/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteUserExternalidAuthorityNameExternalKey calls the DELETE /api/v2/users/{userId}/externalid/{authorityName}/{externalKey} endpoint.
// Delete the external identifier for user.
func DeleteUserExternalidAuthorityNameExternalKey(
	ctx context.Context,
	c *client.Client,
	userId string,
	authorityName string,
	externalKey string,
) error {
	path := "/api/v2/users/{userId}/externalid/{authorityName}/{externalKey}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"authorityName"+"}", url.PathEscape(fmt.Sprint(authorityName)))
	path = strings.ReplaceAll(path, "{"+"externalKey"+"}", url.PathEscape(fmt.Sprint(externalKey)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteUserRoutinglanguage calls the DELETE /api/v2/users/{userId}/routinglanguages/{languageId} endpoint.
// Remove a routing language from a user
func DeleteUserRoutinglanguage(
	ctx context.Context,
	c *client.Client,
	userId string,
	languageId string,
) error {
	path := "/api/v2/users/{userId}/routinglanguages/{languageId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"languageId"+"}", url.PathEscape(fmt.Sprint(languageId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteUserRoutingskill calls the DELETE /api/v2/users/{userId}/routingskills/{skillId} endpoint.
// Remove a routing skill from a user
func DeleteUserRoutingskill(
	ctx context.Context,
	c *client.Client,
	userId string,
	skillId string,
) error {
	path := "/api/v2/users/{userId}/routingskills/{skillId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"skillId"+"}", url.PathEscape(fmt.Sprint(skillId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteUserStationAssociatedstation calls the DELETE /api/v2/users/{userId}/station/associatedstation endpoint.
// Clear associated station
func DeleteUserStationAssociatedstation(
	ctx context.Context,
	c *client.Client,
	userId string,
) error {
	path := "/api/v2/users/{userId}/station/associatedstation"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteUserStationDefaultstation calls the DELETE /api/v2/users/{userId}/station/defaultstation endpoint.
// Clear default station
func DeleteUserStationDefaultstation(
	ctx context.Context,
	c *client.Client,
	userId string,
) error {
	path := "/api/v2/users/{userId}/station/defaultstation"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteUserVerifier calls the DELETE /api/v2/users/{userId}/verifiers/{verifierId} endpoint.
// Delete a verifier
func DeleteUserVerifier(
	ctx context.Context,
	c *client.Client,
	userId string,
	verifierId string,
) error {
	path := "/api/v2/users/{userId}/verifiers/{verifierId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"verifierId"+"}", url.PathEscape(fmt.Sprint(verifierId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteUsersCustomattributesSchema calls the DELETE /api/v2/users/customattributes/schemas/{schemaId} endpoint.
// Delete a schema
func DeleteUsersCustomattributesSchema(
	ctx context.Context,
	c *client.Client,
	schemaId string,
) error {
	path := "/api/v2/users/customattributes/schemas/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type DeleteUsersMeVerifierOptions struct {
	ReplacementDefaultVerifierId *string
}

// DeleteUsersMeVerifier calls the DELETE /api/v2/users/me/verifiers/{verifierId} endpoint.
// Delete a verifier
func DeleteUsersMeVerifier(
	ctx context.Context,
	c *client.Client,
	verifierId string,
	opts *DeleteUsersMeVerifierOptions,
) (*DeleteVerifierResponse, error) {
	path := "/api/v2/users/me/verifiers/{verifierId}"
	path = strings.ReplaceAll(path, "{"+"verifierId"+"}", url.PathEscape(fmt.Sprint(verifierId)))

	query := url.Values{}
	if opts != nil {
		if opts.ReplacementDefaultVerifierId != nil {
			query.Set("replacementDefaultVerifierId", *opts.ReplacementDefaultVerifierId)
		}
	}
	var out *DeleteVerifierResponse
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteUsersStationsMeAssociatedstation calls the DELETE /api/v2/users/stations/me/associatedstation endpoint.
// Clear self associated station
func DeleteUsersStationsMeAssociatedstation(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/users/stations/me/associatedstation"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetFieldconfig calls the GET /api/v2/fieldconfig endpoint.
// Fetch field config for an entity type
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetFieldconfig(
	ctx context.Context,
	c *client.Client,
	pType string,
) (*FieldConfig, error) {
	path := "/api/v2/fieldconfig"

	query := url.Values{}
	if pType != "" {
		query.Set("type", pType)
	}
	var out *FieldConfig
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetProfilesUsersOptions struct {
	PageSize                  *int
	PageNumber                *int
	Id                        []string
	Jid                       []string
	SortOrder                 *string
	Expand                    []string
	IntegrationPresenceSource *string
}

// GetProfilesUsers calls the GET /api/v2/profiles/users endpoint.
// Get a user profile listing
//
// This api is deprecated. User /api/v2/users
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetProfilesUsers(
	ctx context.Context,
	c *client.Client,
	opts *GetProfilesUsersOptions,
) (*UserProfileEntityListing, error) {
	path := "/api/v2/profiles/users"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		for _, v := range opts.Jid {
			if v != "" {
				query.Add("jid", v)
			}
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.IntegrationPresenceSource != nil {
			query.Set("integrationPresenceSource", *opts.IntegrationPresenceSource)
		}
	}
	var out *UserProfileEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetProfilesUsersAllPages fetches all pages from GetProfilesUsers and concatenates Entities into a single *UserProfileEntityListing.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetProfilesUsersAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetProfilesUsersOptions,
) (*UserProfileEntityListing, error) {
	var reqOpts GetProfilesUsersOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetProfilesUsers(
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

		nextPage, err := GetProfilesUsers(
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

type GetUserOptions struct {
	Expand                       []string
	IntegrationPresenceSource    *string
	UserCustomAttributeSchemaIds []string
	State                        *string
}

// GetUser calls the GET /api/v2/users/{userId} endpoint.
// Get user.
func GetUser(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetUserOptions,
) (*User, error) {
	path := "/api/v2/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.IntegrationPresenceSource != nil {
			query.Set("integrationPresenceSource", *opts.IntegrationPresenceSource)
		}
		for _, v := range opts.UserCustomAttributeSchemaIds {
			if v != "" {
				query.Add("userCustomAttributeSchemaIds", v)
			}
		}
		if opts.State != nil {
			query.Set("state", *opts.State)
		}
	}
	var out *User
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetUserAdjacentsOptions struct {
	Expand []string
}

// GetUserAdjacents calls the GET /api/v2/users/{userId}/adjacents endpoint.
// Get adjacents
func GetUserAdjacents(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetUserAdjacentsOptions,
) (*Adjacents, error) {
	path := "/api/v2/users/{userId}/adjacents"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *Adjacents
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserCallforwarding calls the GET /api/v2/users/{userId}/callforwarding endpoint.
// Get a user's CallForwarding
func GetUserCallforwarding(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*CallForwarding, error) {
	path := "/api/v2/users/{userId}/callforwarding"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *CallForwarding
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserCustomattribute calls the GET /api/v2/users/{userId}/customattributes/{schemaId} endpoint.
// Get custom attributes by schema id
func GetUserCustomattribute(
	ctx context.Context,
	c *client.Client,
	userId string,
	schemaId string,
) (*UserCustomAttributes, error) {
	path := "/api/v2/users/{userId}/customattributes/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *UserCustomAttributes
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserCustomattributesBulk calls the GET /api/v2/users/{userId}/customattributes/bulk endpoint.
// Get multiple custom attributes records by schema ids
func GetUserCustomattributesBulk(
	ctx context.Context,
	c *client.Client,
	userId string,
	schemaIds []string,
) ([]map[string]any, error) {
	path := "/api/v2/users/{userId}/customattributes/bulk"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	for _, v := range schemaIds {
		if v != "" {
			query.Add("schemaIds", v)
		}
	}
	var out []map[string]any
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetUserDirectreportsOptions struct {
	Expand []string
}

// GetUserDirectreports calls the GET /api/v2/users/{userId}/directreports endpoint.
// Get direct reports
func GetUserDirectreports(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetUserDirectreportsOptions,
) ([]*User, error) {
	path := "/api/v2/users/{userId}/directreports"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out []*User
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserExternalid calls the GET /api/v2/users/{userId}/externalid endpoint.
// Get the external identifiers for a user.
func GetUserExternalid(
	ctx context.Context,
	c *client.Client,
	userId string,
) ([]*UserExternalIdentifier, error) {
	path := "/api/v2/users/{userId}/externalid"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out []*UserExternalIdentifier
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserExternalidAuthorityName calls the GET /api/v2/users/{userId}/externalid/{authorityName} endpoint.
// Get the external identifier of user for an authority.
//
// Authority name and external key are case sensitive.
func GetUserExternalidAuthorityName(
	ctx context.Context,
	c *client.Client,
	userId string,
	authorityName string,
) (*UserExternalIdentifier, error) {
	path := "/api/v2/users/{userId}/externalid/{authorityName}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"authorityName"+"}", url.PathEscape(fmt.Sprint(authorityName)))

	query := url.Values{}
	var out *UserExternalIdentifier
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetUserFavoritesOptions struct {
	PageSize   *int
	PageNumber *int
	SortOrder  *string
	Expand     []string
}

// GetUserFavorites calls the GET /api/v2/users/{userId}/favorites endpoint.
// Deprecated; will be revived with new contract
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetUserFavorites(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetUserFavoritesOptions,
) (*UserEntityListing, error) {
	path := "/api/v2/users/{userId}/favorites"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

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
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *UserEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserFavoritesAllPages fetches all pages from GetUserFavorites and concatenates Entities into a single *UserEntityListing.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetUserFavoritesAllPages(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetUserFavoritesOptions,
) (*UserEntityListing, error) {
	var reqOpts GetUserFavoritesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetUserFavorites(
		ctx,
		c,
		userId,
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

		nextPage, err := GetUserFavorites(
			ctx,
			c,
			userId,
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

// GetUserOutofoffice calls the GET /api/v2/users/{userId}/outofoffice endpoint.
// Get a OutOfOffice
func GetUserOutofoffice(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*OutOfOffice, error) {
	path := "/api/v2/users/{userId}/outofoffice"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *OutOfOffice
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetUserProfileOptions struct {
	Expand                    []string
	IntegrationPresenceSource *string
}

// GetUserProfile calls the GET /api/v2/users/{userId}/profile endpoint.
// Get user profile
//
// This api has been deprecated. Use api/v2/users instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetUserProfile(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetUserProfileOptions,
) (*UserProfile, error) {
	path := "/api/v2/users/{userId}/profile"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.IntegrationPresenceSource != nil {
			query.Set("integrationPresenceSource", *opts.IntegrationPresenceSource)
		}
	}
	var out *UserProfile
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserProfileskills calls the GET /api/v2/users/{userId}/profileskills endpoint.
// List profile skills for a user
func GetUserProfileskills(
	ctx context.Context,
	c *client.Client,
	userId string,
) ([]string, error) {
	path := "/api/v2/users/{userId}/profileskills"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out []string
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetUserRoutinglanguagesOptions struct {
	PageSize   *int
	PageNumber *int
	SortOrder  *string
}

// GetUserRoutinglanguages calls the GET /api/v2/users/{userId}/routinglanguages endpoint.
// List routing languages assigned to a user
func GetUserRoutinglanguages(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetUserRoutinglanguagesOptions,
) (*UserLanguageEntityListing, error) {
	path := "/api/v2/users/{userId}/routinglanguages"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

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
	}
	var out *UserLanguageEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserRoutinglanguagesAllPages fetches all pages from GetUserRoutinglanguages and concatenates Entities into a single *UserLanguageEntityListing.
func GetUserRoutinglanguagesAllPages(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetUserRoutinglanguagesOptions,
) (*UserLanguageEntityListing, error) {
	var reqOpts GetUserRoutinglanguagesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetUserRoutinglanguages(
		ctx,
		c,
		userId,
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

		nextPage, err := GetUserRoutinglanguages(
			ctx,
			c,
			userId,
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

type GetUserRoutingskillsOptions struct {
	PageSize   *int
	PageNumber *int
	SortOrder  *string
}

// GetUserRoutingskills calls the GET /api/v2/users/{userId}/routingskills endpoint.
// List routing skills assigned to a user
func GetUserRoutingskills(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetUserRoutingskillsOptions,
) (*UserSkillEntityListing, error) {
	path := "/api/v2/users/{userId}/routingskills"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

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
	}
	var out *UserSkillEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserRoutingskillsAllPages fetches all pages from GetUserRoutingskills and concatenates Entities into a single *UserSkillEntityListing.
func GetUserRoutingskillsAllPages(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetUserRoutingskillsOptions,
) (*UserSkillEntityListing, error) {
	var reqOpts GetUserRoutingskillsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetUserRoutingskills(
		ctx,
		c,
		userId,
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

		nextPage, err := GetUserRoutingskills(
			ctx,
			c,
			userId,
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

// GetUserRoutingstatus calls the GET /api/v2/users/{userId}/routingstatus endpoint.
// Fetch the routing status of a user
func GetUserRoutingstatus(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*RoutingStatus, error) {
	path := "/api/v2/users/{userId}/routingstatus"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *RoutingStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserState calls the GET /api/v2/users/{userId}/state endpoint.
// Get user state information.
func GetUserState(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*UserState, error) {
	path := "/api/v2/users/{userId}/state"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *UserState
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserStation calls the GET /api/v2/users/{userId}/station endpoint.
// Get station information for user
func GetUserStation(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*UserStations, error) {
	path := "/api/v2/users/{userId}/station"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *UserStations
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetUserSuperiorsOptions struct {
	Expand []string
}

// GetUserSuperiors calls the GET /api/v2/users/{userId}/superiors endpoint.
// Get superiors
func GetUserSuperiors(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetUserSuperiorsOptions,
) ([]*User, error) {
	path := "/api/v2/users/{userId}/superiors"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out []*User
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetUserTrustorsOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetUserTrustors calls the GET /api/v2/users/{userId}/trustors endpoint.
// List the organizations that have authorized/trusted the user.
func GetUserTrustors(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetUserTrustorsOptions,
) (*TrustorEntityListing, error) {
	path := "/api/v2/users/{userId}/trustors"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *TrustorEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserTrustorsAllPages fetches all pages from GetUserTrustors and concatenates Entities into a single *TrustorEntityListing.
func GetUserTrustorsAllPages(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetUserTrustorsOptions,
) (*TrustorEntityListing, error) {
	var reqOpts GetUserTrustorsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetUserTrustors(
		ctx,
		c,
		userId,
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

		nextPage, err := GetUserTrustors(
			ctx,
			c,
			userId,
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

// GetUserVerifier calls the GET /api/v2/users/{userId}/verifiers/{verifierId} endpoint.
// Get a verifier
func GetUserVerifier(
	ctx context.Context,
	c *client.Client,
	userId string,
	verifierId string,
) (*Verifier, error) {
	path := "/api/v2/users/{userId}/verifiers/{verifierId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"verifierId"+"}", url.PathEscape(fmt.Sprint(verifierId)))

	query := url.Values{}
	var out *Verifier
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserVerifiers calls the GET /api/v2/users/{userId}/verifiers endpoint.
// Get a list of verifiers
func GetUserVerifiers(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*VerifierEntityListing, error) {
	path := "/api/v2/users/{userId}/verifiers"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *VerifierEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetUsersOptions struct {
	PageSize                     *int
	PageNumber                   *int
	Id                           []string
	JabberId                     []string
	SortOrder                    *string
	Expand                       []string
	IntegrationPresenceSource    *string
	UserCustomAttributeSchemaIds []string
	State                        *string
}

// GetUsers calls the GET /api/v2/users endpoint.
// Get the list of available users.
func GetUsers(
	ctx context.Context,
	c *client.Client,
	opts *GetUsersOptions,
) (*UserEntityListing, error) {
	path := "/api/v2/users"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		for _, v := range opts.JabberId {
			if v != "" {
				query.Add("jabberId", v)
			}
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.IntegrationPresenceSource != nil {
			query.Set("integrationPresenceSource", *opts.IntegrationPresenceSource)
		}
		for _, v := range opts.UserCustomAttributeSchemaIds {
			if v != "" {
				query.Add("userCustomAttributeSchemaIds", v)
			}
		}
		if opts.State != nil {
			query.Set("state", *opts.State)
		}
	}
	var out *UserEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersAllPages fetches all pages from GetUsers and concatenates Entities into a single *UserEntityListing.
func GetUsersAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetUsersOptions,
) (*UserEntityListing, error) {
	var reqOpts GetUsersOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetUsers(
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

		nextPage, err := GetUsers(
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

type GetUsersChatsMeOptions struct {
	ExcludeClosed     *bool
	IncludePresence   *bool
	IncludeRoomOwners *bool
	After             *string
}

// GetUsersChatsMe calls the GET /api/v2/users/chats/me endpoint.
// Get chats for a user
func GetUsersChatsMe(
	ctx context.Context,
	c *client.Client,
	opts *GetUsersChatsMeOptions,
) (*ChatItemCursorListing, error) {
	path := "/api/v2/users/chats/me"

	query := url.Values{}
	if opts != nil {
		if opts.ExcludeClosed != nil {
			query.Set("excludeClosed", fmt.Sprint(*opts.ExcludeClosed))
		}
		if opts.IncludePresence != nil {
			query.Set("includePresence", fmt.Sprint(*opts.IncludePresence))
		}
		if opts.IncludeRoomOwners != nil {
			query.Set("includeRoomOwners", fmt.Sprint(*opts.IncludeRoomOwners))
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
	}
	var out *ChatItemCursorListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersCustomattributesSchema calls the GET /api/v2/users/customattributes/schemas/{schemaId} endpoint.
// Get a schema
func GetUsersCustomattributesSchema(
	ctx context.Context,
	c *client.Client,
	schemaId string,
) (*DataSchema, error) {
	path := "/api/v2/users/customattributes/schemas/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *DataSchema
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersCustomattributesSchemaVersion calls the GET /api/v2/users/customattributes/schemas/{schemaId}/versions/{versionId} endpoint.
// Get a specific version of a schema
func GetUsersCustomattributesSchemaVersion(
	ctx context.Context,
	c *client.Client,
	schemaId string,
	versionId string,
) (*DataSchema, error) {
	path := "/api/v2/users/customattributes/schemas/{schemaId}/versions/{versionId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	var out *DataSchema
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersCustomattributesSchemaVersions calls the GET /api/v2/users/customattributes/schemas/{schemaId}/versions endpoint.
// Get all versions of a user schema
func GetUsersCustomattributesSchemaVersions(
	ctx context.Context,
	c *client.Client,
	schemaId string,
) (*DataSchemaListing, error) {
	path := "/api/v2/users/customattributes/schemas/{schemaId}/versions"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *DataSchemaListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersCustomattributesSchemas calls the GET /api/v2/users/customattributes/schemas endpoint.
// Get a list of schemas.
func GetUsersCustomattributesSchemas(
	ctx context.Context,
	c *client.Client,
) (*DataSchemaListing, error) {
	path := "/api/v2/users/customattributes/schemas"

	query := url.Values{}
	var out *DataSchemaListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersCustomattributesSchemasCoretype calls the GET /api/v2/users/customattributes/schemas/coretypes/{coreTypeName} endpoint.
// Get the core types from which all schemas are built.
func GetUsersCustomattributesSchemasCoretype(
	ctx context.Context,
	c *client.Client,
	coreTypeName string,
) (*Coretype, error) {
	path := "/api/v2/users/customattributes/schemas/coretypes/{coreTypeName}"
	path = strings.ReplaceAll(path, "{"+"coreTypeName"+"}", url.PathEscape(fmt.Sprint(coreTypeName)))

	query := url.Values{}
	var out *Coretype
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersCustomattributesSchemasCoretypes calls the GET /api/v2/users/customattributes/schemas/coretypes endpoint.
// Get the list of core types enabled for a specific namespace.
func GetUsersCustomattributesSchemasCoretypes(
	ctx context.Context,
	c *client.Client,
) (*CoretypeListing, error) {
	path := "/api/v2/users/customattributes/schemas/coretypes"

	query := url.Values{}
	var out *CoretypeListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersCustomattributesSchemasLimits calls the GET /api/v2/users/customattributes/schemas/limits endpoint.
// Get quantitative limits on schemas
func GetUsersCustomattributesSchemasLimits(
	ctx context.Context,
	c *client.Client,
) (*SchemaQuantityLimits, error) {
	path := "/api/v2/users/customattributes/schemas/limits"

	query := url.Values{}
	var out *SchemaQuantityLimits
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetUsersDevelopmentActivitiesOptions struct {
	UserId             []string
	ModuleId           *string
	Interval           *string
	CompletionInterval *string
	Overdue            *string
	Pass               *string
	PageSize           *int
	PageNumber         *int
	SortOrder          *string
	Types              []string
	Statuses           []string
	Relationship       []string
}

// GetUsersDevelopmentActivities calls the GET /api/v2/users/development/activities endpoint.
// Get list of Development Activities
//
// Either moduleId or userId is required. Results are filtered based on the applicable permissions.
func GetUsersDevelopmentActivities(
	ctx context.Context,
	c *client.Client,
	opts *GetUsersDevelopmentActivitiesOptions,
) (*DevelopmentActivityListing, error) {
	path := "/api/v2/users/development/activities"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.UserId {
			if v != "" {
				query.Add("userId", v)
			}
		}
		if opts.ModuleId != nil {
			query.Set("moduleId", *opts.ModuleId)
		}
		if opts.Interval != nil {
			query.Set("interval", *opts.Interval)
		}
		if opts.CompletionInterval != nil {
			query.Set("completionInterval", *opts.CompletionInterval)
		}
		if opts.Overdue != nil {
			query.Set("overdue", *opts.Overdue)
		}
		if opts.Pass != nil {
			query.Set("pass", *opts.Pass)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Types {
			if v != "" {
				query.Add("types", v)
			}
		}
		for _, v := range opts.Statuses {
			if v != "" {
				query.Add("statuses", v)
			}
		}
		for _, v := range opts.Relationship {
			if v != "" {
				query.Add("relationship", v)
			}
		}
	}
	var out *DevelopmentActivityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersDevelopmentActivitiesAllPages fetches all pages from GetUsersDevelopmentActivities and concatenates Entities into a single *DevelopmentActivityListing.
func GetUsersDevelopmentActivitiesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetUsersDevelopmentActivitiesOptions,
) (*DevelopmentActivityListing, error) {
	var reqOpts GetUsersDevelopmentActivitiesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetUsersDevelopmentActivities(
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

		nextPage, err := GetUsersDevelopmentActivities(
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

type GetUsersDevelopmentActivitiesMeOptions struct {
	ModuleId           *string
	Interval           *string
	CompletionInterval *string
	Overdue            *string
	Pass               *string
	PageSize           *int
	PageNumber         *int
	SortOrder          *string
	Types              []string
	Statuses           []string
	Relationship       []string
}

// GetUsersDevelopmentActivitiesMe calls the GET /api/v2/users/development/activities/me endpoint.
// Get list of Development Activities for current user
//
// Results are filtered based on the applicable permissions.
func GetUsersDevelopmentActivitiesMe(
	ctx context.Context,
	c *client.Client,
	opts *GetUsersDevelopmentActivitiesMeOptions,
) (*DevelopmentActivityListing, error) {
	path := "/api/v2/users/development/activities/me"

	query := url.Values{}
	if opts != nil {
		if opts.ModuleId != nil {
			query.Set("moduleId", *opts.ModuleId)
		}
		if opts.Interval != nil {
			query.Set("interval", *opts.Interval)
		}
		if opts.CompletionInterval != nil {
			query.Set("completionInterval", *opts.CompletionInterval)
		}
		if opts.Overdue != nil {
			query.Set("overdue", *opts.Overdue)
		}
		if opts.Pass != nil {
			query.Set("pass", *opts.Pass)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Types {
			if v != "" {
				query.Add("types", v)
			}
		}
		for _, v := range opts.Statuses {
			if v != "" {
				query.Add("statuses", v)
			}
		}
		for _, v := range opts.Relationship {
			if v != "" {
				query.Add("relationship", v)
			}
		}
	}
	var out *DevelopmentActivityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersDevelopmentActivitiesMeAllPages fetches all pages from GetUsersDevelopmentActivitiesMe and concatenates Entities into a single *DevelopmentActivityListing.
func GetUsersDevelopmentActivitiesMeAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetUsersDevelopmentActivitiesMeOptions,
) (*DevelopmentActivityListing, error) {
	var reqOpts GetUsersDevelopmentActivitiesMeOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetUsersDevelopmentActivitiesMe(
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

		nextPage, err := GetUsersDevelopmentActivitiesMe(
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

// GetUsersDevelopmentActivity calls the GET /api/v2/users/development/activities/{activityId} endpoint.
// Get a Development Activity
//
// Permission not required if you are the attendee, creator or facilitator of the coaching appointment or you are the assigned user of the learning assignment.
func GetUsersDevelopmentActivity(
	ctx context.Context,
	c *client.Client,
	activityId string,
	pType string,
) (*DevelopmentActivity, error) {
	path := "/api/v2/users/development/activities/{activityId}"
	path = strings.ReplaceAll(path, "{"+"activityId"+"}", url.PathEscape(fmt.Sprint(activityId)))

	query := url.Values{}
	if pType != "" {
		query.Set("type", pType)
	}
	var out *DevelopmentActivity
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetUsersExternalidAuthorityNameExternalKeyOptions struct {
	Expand []string
}

// GetUsersExternalidAuthorityNameExternalKey calls the GET /api/v2/users/externalid/{authorityName}/{externalKey} endpoint.
// Get the user associated with external identifier.
//
// Authority name and external key are case sensitive.
func GetUsersExternalidAuthorityNameExternalKey(
	ctx context.Context,
	c *client.Client,
	authorityName string,
	externalKey string,
	opts *GetUsersExternalidAuthorityNameExternalKeyOptions,
) (*User, error) {
	path := "/api/v2/users/externalid/{authorityName}/{externalKey}"
	path = strings.ReplaceAll(path, "{"+"authorityName"+"}", url.PathEscape(fmt.Sprint(authorityName)))
	path = strings.ReplaceAll(path, "{"+"externalKey"+"}", url.PathEscape(fmt.Sprint(externalKey)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *User
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetUsersMeOptions struct {
	Expand                       []string
	IntegrationPresenceSource    *string
	UserCustomAttributeSchemaIds []string
}

// GetUsersMe calls the GET /api/v2/users/me endpoint.
// Get current user details.
//
// This request is not valid when using the Client Credentials OAuth grant.
func GetUsersMe(
	ctx context.Context,
	c *client.Client,
	opts *GetUsersMeOptions,
) (*UserMe, error) {
	path := "/api/v2/users/me"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.IntegrationPresenceSource != nil {
			query.Set("integrationPresenceSource", *opts.IntegrationPresenceSource)
		}
		for _, v := range opts.UserCustomAttributeSchemaIds {
			if v != "" {
				query.Add("userCustomAttributeSchemaIds", v)
			}
		}
	}
	var out *UserMe
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersMeVerifiers calls the GET /api/v2/users/me/verifiers endpoint.
// Get a list of my verifiers
func GetUsersMeVerifiers(
	ctx context.Context,
	c *client.Client,
) (*VerifierEntityListing, error) {
	path := "/api/v2/users/me/verifiers"

	query := url.Values{}
	var out *VerifierEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetUsersQueryOptions struct {
	Cursor                       *string
	PageSize                     *int
	SortOrder                    *string
	Expand                       []string
	IntegrationPresenceSource    *string
	UserCustomAttributeSchemaIds []string
	State                        *string
}

// GetUsersQuery calls the GET /api/v2/users/query endpoint.
// Get list of available users, paged by cursor token, No division filtering available so directory:user:view permission for all divisions is required
func GetUsersQuery(
	ctx context.Context,
	c *client.Client,
	opts *GetUsersQueryOptions,
) (*UserCursorEntityListing, error) {
	path := "/api/v2/users/query"

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.IntegrationPresenceSource != nil {
			query.Set("integrationPresenceSource", *opts.IntegrationPresenceSource)
		}
		for _, v := range opts.UserCustomAttributeSchemaIds {
			if v != "" {
				query.Add("userCustomAttributeSchemaIds", v)
			}
		}
		if opts.State != nil {
			query.Set("state", *opts.State)
		}
	}
	var out *UserCursorEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetUsersSearchOptions struct {
	Expand                    []string
	IntegrationPresenceSource *string
}

// GetUsersSearch calls the GET /api/v2/users/search endpoint.
// Search users using the q64 value returned from a previous search
func GetUsersSearch(
	ctx context.Context,
	c *client.Client,
	q64 string,
	opts *GetUsersSearchOptions,
) (*UsersSearchResponse, error) {
	path := "/api/v2/users/search"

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
		if opts.IntegrationPresenceSource != nil {
			query.Set("integrationPresenceSource", *opts.IntegrationPresenceSource)
		}
	}
	var out *UsersSearchResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersStationsMe calls the GET /api/v2/users/stations/me endpoint.
// Get station information for self
func GetUsersStationsMe(
	ctx context.Context,
	c *client.Client,
) (*UserStations, error) {
	path := "/api/v2/users/stations/me"

	query := url.Values{}
	var out *UserStations
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchUserCallforwarding calls the PATCH /api/v2/users/{userId}/callforwarding endpoint.
// Patch a user's CallForwarding
func PatchUserCallforwarding(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *CallForwarding,
) (*CallForwarding, error) {
	path := "/api/v2/users/{userId}/callforwarding"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *CallForwarding
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchUserCustomattributes calls the PATCH /api/v2/users/{userId}/customattributes endpoint.
// Update a single custom attributes record by amending the data with only the provided fields.
func PatchUserCustomattributes(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *UserCustomAttributesUpdateRequest,
) (*UserCustomAttributes, error) {
	path := "/api/v2/users/{userId}/customattributes"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *UserCustomAttributes
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchUserCustomattributesBulk calls the PATCH /api/v2/users/{userId}/customattributes/bulk endpoint.
// Update multiple custom attributes records by amending the data with only the provided fields.
func PatchUserCustomattributesBulk(
	ctx context.Context,
	c *client.Client,
	userId string,
	body []*UserCustomAttributesUpdateRequest,
) (*UserCustomAttributes, error) {
	path := "/api/v2/users/{userId}/customattributes/bulk"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *UserCustomAttributes
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchUserOp calls the PATCH /api/v2/users/{userId} endpoint.
// Update user
//
// Updating some fields, like a user's extension, requires the telephony:extension:assign permission for the relevant division. Without it, the request will return 403 Forbidden.
func PatchUserOp(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *UpdateUser,
) (*User, error) {
	path := "/api/v2/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *User
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchUserRoutinglanguage calls the PATCH /api/v2/users/{userId}/routinglanguages/{languageId} endpoint.
// Update an assigned routing language's proficiency
func PatchUserRoutinglanguage(
	ctx context.Context,
	c *client.Client,
	userId string,
	languageId string,
	body *UserRoutingLanguage,
) (*UserRoutingLanguage, error) {
	path := "/api/v2/users/{userId}/routinglanguages/{languageId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"languageId"+"}", url.PathEscape(fmt.Sprint(languageId)))

	query := url.Values{}
	var out *UserRoutingLanguage
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchUserRoutinglanguagesBulk calls the PATCH /api/v2/users/{userId}/routinglanguages/bulk endpoint.
// Assign multiple routing languages to a user. Max 50 routing languages in request body
func PatchUserRoutinglanguagesBulk(
	ctx context.Context,
	c *client.Client,
	userId string,
	body []*UserRoutingLanguagePost,
) (*UserLanguageEntityListing, error) {
	path := "/api/v2/users/{userId}/routinglanguages/bulk"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *UserLanguageEntityListing
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchUserRoutingskillsBulk calls the PATCH /api/v2/users/{userId}/routingskills/bulk endpoint.
// Assign multiple routing skills to a user
func PatchUserRoutingskillsBulk(
	ctx context.Context,
	c *client.Client,
	userId string,
	body []*UserRoutingSkillPost,
) (*UserSkillEntityListing, error) {
	path := "/api/v2/users/{userId}/routingskills/bulk"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *UserSkillEntityListing
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchUsersBulk calls the PATCH /api/v2/users/bulk endpoint.
// Update bulk acd autoanswer on users. Max 50 users can be updated at a time.
func PatchUsersBulk(
	ctx context.Context,
	c *client.Client,
	body []*PatchUser,
) (*UserEntityListing, error) {
	path := "/api/v2/users/bulk"

	query := url.Values{}
	var out *UserEntityListing
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUserExternalid calls the POST /api/v2/users/{userId}/externalid endpoint.
// Create mapping between external identifier and user. Limit 100 per entity.
//
// Authority Name and External key are case sensitive.
func PostUserExternalid(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *UserExternalIdentifier,
) ([]*UserExternalIdentifier, error) {
	path := "/api/v2/users/{userId}/externalid"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out []*UserExternalIdentifier
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostUserInviteOptions struct {
	Force *bool
}

// PostUserInvite calls the POST /api/v2/users/{userId}/invite endpoint.
// Send an activation email to the user
func PostUserInvite(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *PostUserInviteOptions,
) error {
	path := "/api/v2/users/{userId}/invite"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if opts != nil {
		if opts.Force != nil {
			query.Set("force", fmt.Sprint(*opts.Force))
		}
	}
	return c.DoJSON(ctx, "POST", path, query, nil, nil)
}

// PostUserPassword calls the POST /api/v2/users/{userId}/password endpoint.
// Change a users password
func PostUserPassword(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *ChangePasswordRequest,
) error {
	path := "/api/v2/users/{userId}/password"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostUserRoutinglanguages calls the POST /api/v2/users/{userId}/routinglanguages endpoint.
// Assign a routing language to a user
func PostUserRoutinglanguages(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *UserRoutingLanguagePost,
) (*UserRoutingLanguage, error) {
	path := "/api/v2/users/{userId}/routinglanguages"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *UserRoutingLanguage
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUserRoutingskills calls the POST /api/v2/users/{userId}/routingskills endpoint.
// Assign a routing skill to a user
func PostUserRoutingskills(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *UserRoutingSkillPost,
) (*UserRoutingSkill, error) {
	path := "/api/v2/users/{userId}/routingskills"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *UserRoutingSkill
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUsers calls the POST /api/v2/users endpoint.
// Create user
//
// If user creation is successful but the provided password is invalid or configuration fails, POST api/v2/users/{userId}/password can be used to re-attempt password configuration.
func PostUsers(
	ctx context.Context,
	c *client.Client,
	body *CreateUser,
) (*User, error) {
	path := "/api/v2/users"

	query := url.Values{}
	var out *User
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUsersCustomattributesSchemas calls the POST /api/v2/users/customattributes/schemas endpoint.
// Create a schema
func PostUsersCustomattributesSchemas(
	ctx context.Context,
	c *client.Client,
	body *DataSchema,
) (*DataSchema, error) {
	path := "/api/v2/users/customattributes/schemas"

	query := url.Values{}
	var out *DataSchema
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUsersDevelopmentActivitiesAggregatesQuery calls the POST /api/v2/users/development/activities/aggregates/query endpoint.
// Retrieve aggregated development activity data
//
// Results are filtered based on the applicable permissions.
func PostUsersDevelopmentActivitiesAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *DevelopmentActivityAggregateParam,
) (*DevelopmentActivityAggregateResponse, error) {
	path := "/api/v2/users/development/activities/aggregates/query"

	query := url.Values{}
	var out *DevelopmentActivityAggregateResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUsersMePassword calls the POST /api/v2/users/me/password endpoint.
// Change your password
func PostUsersMePassword(
	ctx context.Context,
	c *client.Client,
	body *ChangeMyPasswordRequest,
) error {
	path := "/api/v2/users/me/password"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostUsersMeVerifiersTotp calls the POST /api/v2/users/me/verifiers/totp endpoint.
// Add a new TOTP verifier
func PostUsersMeVerifiersTotp(
	ctx context.Context,
	c *client.Client,
	body *CreateVerifierRequest,
) (*CreateVerifierResponse, error) {
	path := "/api/v2/users/me/verifiers/totp"

	query := url.Values{}
	var out *CreateVerifierResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUsersMeVerifiersTotpVerifierId calls the POST /api/v2/users/me/verifiers/totp/{verifierId} endpoint.
// Validate a TOTP verifier
func PostUsersMeVerifiersTotpVerifierId(
	ctx context.Context,
	c *client.Client,
	verifierId string,
	body *ValidateVerifierRequest,
) error {
	path := "/api/v2/users/me/verifiers/totp/{verifierId}"
	path = strings.ReplaceAll(path, "{"+"verifierId"+"}", url.PathEscape(fmt.Sprint(verifierId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostUsersMeVerifiersWebauthnRegister calls the POST /api/v2/users/me/verifiers/webauthn/register endpoint.
// Finish WebAuthn verifier registration
//
// Completes registration of a new WebAuthn authenticator by submitting the credential creation response produced by navigator.credentials.create().
func PostUsersMeVerifiersWebauthnRegister(
	ctx context.Context,
	c *client.Client,
	body *FinishWebAuthnRegistrationRequest,
) (*Verifier, error) {
	path := "/api/v2/users/me/verifiers/webauthn/register"

	query := url.Values{}
	var out *Verifier
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUsersMeVerifiersWebauthnRegisterOptions calls the POST /api/v2/users/me/verifiers/webauthn/register/options endpoint.
// Begin WebAuthn verifier registration
//
// Returns the public key credential creation options the client passes to navigator.credentials.create() to start registering a new WebAuthn authenticator.
func PostUsersMeVerifiersWebauthnRegisterOptions(
	ctx context.Context,
	c *client.Client,
) (*BeginWebAuthnRegistrationResponse, error) {
	path := "/api/v2/users/me/verifiers/webauthn/register/options"

	query := url.Values{}
	var out *BeginWebAuthnRegistrationResponse
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUsersSearch calls the POST /api/v2/users/search endpoint.
// Search users
func PostUsersSearch(
	ctx context.Context,
	c *client.Client,
	body *UserSearchRequest,
) (*UsersSearchResponse, error) {
	path := "/api/v2/users/search"

	query := url.Values{}
	var out *UsersSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUsersSearchTeamsAssign calls the POST /api/v2/users/search/teams/assign endpoint.
// Search users assigned to teams
func PostUsersSearchTeamsAssign(
	ctx context.Context,
	c *client.Client,
	body *UserSearchRequest,
) (*UsersSearchResponse, error) {
	path := "/api/v2/users/search/teams/assign"

	query := url.Values{}
	var out *UsersSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutUserCallforwarding calls the PUT /api/v2/users/{userId}/callforwarding endpoint.
// Update a user's CallForwarding
func PutUserCallforwarding(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *CallForwarding,
) (*CallForwarding, error) {
	path := "/api/v2/users/{userId}/callforwarding"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *CallForwarding
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutUserCustomattributes calls the PUT /api/v2/users/{userId}/customattributes endpoint.
// Create or update a single custom attributes record. Updating replaces all data with the provided fields.
func PutUserCustomattributes(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *UserCustomAttributesUpdateRequest,
) (*UserCustomAttributes, error) {
	path := "/api/v2/users/{userId}/customattributes"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *UserCustomAttributes
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutUserOutofoffice calls the PUT /api/v2/users/{userId}/outofoffice endpoint.
// Update an OutOfOffice
func PutUserOutofoffice(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *OutOfOffice,
) (*OutOfOffice, error) {
	path := "/api/v2/users/{userId}/outofoffice"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *OutOfOffice
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutUserProfileskills calls the PUT /api/v2/users/{userId}/profileskills endpoint.
// Update profile skills for a user
func PutUserProfileskills(
	ctx context.Context,
	c *client.Client,
	userId string,
	body []string,
) ([]string, error) {
	path := "/api/v2/users/{userId}/profileskills"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out []string
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutUserRoutingskill calls the PUT /api/v2/users/{userId}/routingskills/{skillId} endpoint.
// Update an assigned routing skill's proficiency
func PutUserRoutingskill(
	ctx context.Context,
	c *client.Client,
	userId string,
	skillId string,
	body *UserRoutingSkill,
) (*UserRoutingSkill, error) {
	path := "/api/v2/users/{userId}/routingskills/{skillId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"skillId"+"}", url.PathEscape(fmt.Sprint(skillId)))

	query := url.Values{}
	var out *UserRoutingSkill
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutUserRoutingskillsBulk calls the PUT /api/v2/users/{userId}/routingskills/bulk endpoint.
// Assign multiple routing skills to a user, replacing any current assignments
func PutUserRoutingskillsBulk(
	ctx context.Context,
	c *client.Client,
	userId string,
	body []*UserRoutingSkillPost,
) (*UserSkillEntityListing, error) {
	path := "/api/v2/users/{userId}/routingskills/bulk"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *UserSkillEntityListing
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutUserRoutingstatus calls the PUT /api/v2/users/{userId}/routingstatus endpoint.
// Update the routing status of a user
func PutUserRoutingstatus(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *RoutingStatus,
) (*RoutingStatus, error) {
	path := "/api/v2/users/{userId}/routingstatus"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *RoutingStatus
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutUserState calls the PUT /api/v2/users/{userId}/state endpoint.
// Update user state information.
func PutUserState(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *UserState,
) (*UserState, error) {
	path := "/api/v2/users/{userId}/state"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *UserState
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutUserStationAssociatedstationStationId calls the PUT /api/v2/users/{userId}/station/associatedstation/{stationId} endpoint.
// Set associated station
func PutUserStationAssociatedstationStationId(
	ctx context.Context,
	c *client.Client,
	userId string,
	stationId string,
) error {
	path := "/api/v2/users/{userId}/station/associatedstation/{stationId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"stationId"+"}", url.PathEscape(fmt.Sprint(stationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PUT", path, query, nil, nil)
}

// PutUserStationDefaultstationStationId calls the PUT /api/v2/users/{userId}/station/defaultstation/{stationId} endpoint.
// Set default station
func PutUserStationDefaultstationStationId(
	ctx context.Context,
	c *client.Client,
	userId string,
	stationId string,
) error {
	path := "/api/v2/users/{userId}/station/defaultstation/{stationId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"stationId"+"}", url.PathEscape(fmt.Sprint(stationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PUT", path, query, nil, nil)
}

// PutUserVerifier calls the PUT /api/v2/users/{userId}/verifiers/{verifierId} endpoint.
// Update a verifier
func PutUserVerifier(
	ctx context.Context,
	c *client.Client,
	userId string,
	verifierId string,
	body *UpdateVerifierRequest,
) (*Verifier, error) {
	path := "/api/v2/users/{userId}/verifiers/{verifierId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"verifierId"+"}", url.PathEscape(fmt.Sprint(verifierId)))

	query := url.Values{}
	var out *Verifier
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutUsersCustomattributesSchema calls the PUT /api/v2/users/customattributes/schemas/{schemaId} endpoint.
// Update a schema
func PutUsersCustomattributesSchema(
	ctx context.Context,
	c *client.Client,
	schemaId string,
	body *DataSchema,
) (*DataSchema, error) {
	path := "/api/v2/users/customattributes/schemas/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *DataSchema
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutUsersMeVerifier calls the PUT /api/v2/users/me/verifiers/{verifierId} endpoint.
// Update a verifier
func PutUsersMeVerifier(
	ctx context.Context,
	c *client.Client,
	verifierId string,
	body *UpdateVerifierRequest,
) (*Verifier, error) {
	path := "/api/v2/users/me/verifiers/{verifierId}"
	path = strings.ReplaceAll(path, "{"+"verifierId"+"}", url.PathEscape(fmt.Sprint(verifierId)))

	query := url.Values{}
	var out *Verifier
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutUsersStationsMeAssociatedstationStationId calls the PUT /api/v2/users/stations/me/associatedstation/{stationId} endpoint.
// Set self associated station
func PutUsersStationsMeAssociatedstationStationId(
	ctx context.Context,
	c *client.Client,
	stationId string,
) error {
	path := "/api/v2/users/stations/me/associatedstation/{stationId}"
	path = strings.ReplaceAll(path, "{"+"stationId"+"}", url.PathEscape(fmt.Sprint(stationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PUT", path, query, nil, nil)
}
