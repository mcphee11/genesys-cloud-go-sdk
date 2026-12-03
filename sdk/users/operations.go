package users

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteUser: Delete user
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

// DeleteUserCustomattribute: Delete a custom attributes record.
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

// DeleteUserExternalidAuthorityNameExternalKey: Delete the external identifier for user.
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

// DeleteUserRoutinglanguage: Remove a routing language from a user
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

// DeleteUserRoutingskill: Remove a routing skill from a user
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

// DeleteUserStationAssociatedstation: Clear associated station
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

// DeleteUserStationDefaultstation: Clear default station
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

// DeleteUserVerifier: Delete a verifier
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

// DeleteUsersCustomattributesSchema: Delete a schema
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

// DeleteUsersMeVerifier: Delete a verifier
func DeleteUsersMeVerifier(
	ctx context.Context,
	c *client.Client,
	verifierId string,
	replacementDefaultVerifierId string,
) (*DeleteVerifierResponse, error) {
	path := "/api/v2/users/me/verifiers/{verifierId}"
	path = strings.ReplaceAll(path, "{"+"verifierId"+"}", url.PathEscape(fmt.Sprint(verifierId)))

	query := url.Values{}
	if replacementDefaultVerifierId != "" {
		query.Set("replacementDefaultVerifierId", replacementDefaultVerifierId)
	}
	var out *DeleteVerifierResponse
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteUsersStationsMeAssociatedstation: Clear self associated station
func DeleteUsersStationsMeAssociatedstation(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/users/stations/me/associatedstation"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetFieldconfig: Fetch field config for an entity type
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

// GetProfilesUsers: Get a user profile listing
func GetProfilesUsers(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	id []string,
	jid []string,
	sortOrder string,
	expand []string,
	integrationPresenceSource string,
) (*UserProfileEntityListing, error) {
	path := "/api/v2/profiles/users"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	for _, v := range jid {
		if v != "" {
			query.Add("jid", v)
		}
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if integrationPresenceSource != "" {
		query.Set("integrationPresenceSource", integrationPresenceSource)
	}
	var out *UserProfileEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUser: Get user.
func GetUser(
	ctx context.Context,
	c *client.Client,
	userId string,
	expand []string,
	integrationPresenceSource string,
	userCustomAttributeSchemaIds []string,
	state string,
) (*User, error) {
	path := "/api/v2/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if integrationPresenceSource != "" {
		query.Set("integrationPresenceSource", integrationPresenceSource)
	}
	for _, v := range userCustomAttributeSchemaIds {
		if v != "" {
			query.Add("userCustomAttributeSchemaIds", v)
		}
	}
	if state != "" {
		query.Set("state", state)
	}
	var out *User
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserAdjacents: Get adjacents
func GetUserAdjacents(
	ctx context.Context,
	c *client.Client,
	userId string,
	expand []string,
) (*Adjacents, error) {
	path := "/api/v2/users/{userId}/adjacents"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *Adjacents
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserCallforwarding: Get a user's CallForwarding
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

// GetUserCustomattribute: Get custom attributes by schema id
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

// GetUserCustomattributesBulk: Get multiple custom attributes records by schema ids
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

// GetUserDirectreports: Get direct reports
func GetUserDirectreports(
	ctx context.Context,
	c *client.Client,
	userId string,
	expand []string,
) ([]*User, error) {
	path := "/api/v2/users/{userId}/directreports"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out []*User
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserExternalid: Get the external identifiers for a user.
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

// GetUserExternalidAuthorityName: Get the external identifier of user for an authority.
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

// GetUserFavorites: Deprecated; will be revived with new contract
func GetUserFavorites(
	ctx context.Context,
	c *client.Client,
	userId string,
	pageSize int,
	pageNumber int,
	sortOrder string,
	expand []string,
) (*UserEntityListing, error) {
	path := "/api/v2/users/{userId}/favorites"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *UserEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserOutofoffice: Get a OutOfOffice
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

// GetUserProfile: Get user profile
func GetUserProfile(
	ctx context.Context,
	c *client.Client,
	userId string,
	expand []string,
	integrationPresenceSource string,
) (*UserProfile, error) {
	path := "/api/v2/users/{userId}/profile"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if integrationPresenceSource != "" {
		query.Set("integrationPresenceSource", integrationPresenceSource)
	}
	var out *UserProfile
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserProfileskills: List profile skills for a user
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

// GetUserRoutinglanguages: List routing languages assigned to a user
func GetUserRoutinglanguages(
	ctx context.Context,
	c *client.Client,
	userId string,
	pageSize int,
	pageNumber int,
	sortOrder string,
) (*UserLanguageEntityListing, error) {
	path := "/api/v2/users/{userId}/routinglanguages"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *UserLanguageEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserRoutingskills: List routing skills assigned to a user
func GetUserRoutingskills(
	ctx context.Context,
	c *client.Client,
	userId string,
	pageSize int,
	pageNumber int,
	sortOrder string,
) (*UserSkillEntityListing, error) {
	path := "/api/v2/users/{userId}/routingskills"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *UserSkillEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserRoutingstatus: Fetch the routing status of a user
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

// GetUserState: Get user state information.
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

// GetUserStation: Get station information for user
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

// GetUserSuperiors: Get superiors
func GetUserSuperiors(
	ctx context.Context,
	c *client.Client,
	userId string,
	expand []string,
) ([]*User, error) {
	path := "/api/v2/users/{userId}/superiors"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out []*User
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserTrustors: List the organizations that have authorized/trusted the user.
func GetUserTrustors(
	ctx context.Context,
	c *client.Client,
	userId string,
	pageSize int,
	pageNumber int,
) (*TrustorEntityListing, error) {
	path := "/api/v2/users/{userId}/trustors"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *TrustorEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserVerifier: Get a verifier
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

// GetUserVerifiers: Get a list of verifiers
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

// GetUsers: Get the list of available users.
func GetUsers(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	id []string,
	jabberId []string,
	sortOrder string,
	expand []string,
	integrationPresenceSource string,
	userCustomAttributeSchemaIds []string,
	state string,
) (*UserEntityListing, error) {
	path := "/api/v2/users"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	for _, v := range jabberId {
		if v != "" {
			query.Add("jabberId", v)
		}
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if integrationPresenceSource != "" {
		query.Set("integrationPresenceSource", integrationPresenceSource)
	}
	for _, v := range userCustomAttributeSchemaIds {
		if v != "" {
			query.Add("userCustomAttributeSchemaIds", v)
		}
	}
	if state != "" {
		query.Set("state", state)
	}
	var out *UserEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersChatsMe: Get chats for a user
func GetUsersChatsMe(
	ctx context.Context,
	c *client.Client,
	excludeClosed bool,
	includePresence bool,
	includeRoomOwners bool,
	after string,
) (*ChatItemCursorListing, error) {
	path := "/api/v2/users/chats/me"

	query := url.Values{}
	query.Set("excludeClosed", fmt.Sprint(excludeClosed))
	query.Set("includePresence", fmt.Sprint(includePresence))
	query.Set("includeRoomOwners", fmt.Sprint(includeRoomOwners))
	if after != "" {
		query.Set("after", after)
	}
	var out *ChatItemCursorListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersCustomattributesSchema: Get a schema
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

// GetUsersCustomattributesSchemaVersion: Get a specific version of a schema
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

// GetUsersCustomattributesSchemaVersions: Get all versions of a user schema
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

// GetUsersCustomattributesSchemas: Get a list of schemas.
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

// GetUsersCustomattributesSchemasCoretype: Get the core types from which all schemas are built.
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

// GetUsersCustomattributesSchemasCoretypes: Get the list of core types enabled for a specific namespace.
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

// GetUsersCustomattributesSchemasLimits: Get quantitative limits on schemas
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

// GetUsersDevelopmentActivities: Get list of Development Activities
func GetUsersDevelopmentActivities(
	ctx context.Context,
	c *client.Client,
	userId []string,
	moduleId string,
	interval string,
	completionInterval string,
	overdue string,
	pass string,
	pageSize int,
	pageNumber int,
	sortOrder string,
	types []string,
	statuses []string,
	relationship []string,
) (*DevelopmentActivityListing, error) {
	path := "/api/v2/users/development/activities"

	query := url.Values{}
	for _, v := range userId {
		if v != "" {
			query.Add("userId", v)
		}
	}
	if moduleId != "" {
		query.Set("moduleId", moduleId)
	}
	if interval != "" {
		query.Set("interval", interval)
	}
	if completionInterval != "" {
		query.Set("completionInterval", completionInterval)
	}
	if overdue != "" {
		query.Set("overdue", overdue)
	}
	if pass != "" {
		query.Set("pass", pass)
	}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range types {
		if v != "" {
			query.Add("types", v)
		}
	}
	for _, v := range statuses {
		if v != "" {
			query.Add("statuses", v)
		}
	}
	for _, v := range relationship {
		if v != "" {
			query.Add("relationship", v)
		}
	}
	var out *DevelopmentActivityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersDevelopmentActivitiesMe: Get list of Development Activities for current user
func GetUsersDevelopmentActivitiesMe(
	ctx context.Context,
	c *client.Client,
	moduleId string,
	interval string,
	completionInterval string,
	overdue string,
	pass string,
	pageSize int,
	pageNumber int,
	sortOrder string,
	types []string,
	statuses []string,
	relationship []string,
) (*DevelopmentActivityListing, error) {
	path := "/api/v2/users/development/activities/me"

	query := url.Values{}
	if moduleId != "" {
		query.Set("moduleId", moduleId)
	}
	if interval != "" {
		query.Set("interval", interval)
	}
	if completionInterval != "" {
		query.Set("completionInterval", completionInterval)
	}
	if overdue != "" {
		query.Set("overdue", overdue)
	}
	if pass != "" {
		query.Set("pass", pass)
	}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range types {
		if v != "" {
			query.Add("types", v)
		}
	}
	for _, v := range statuses {
		if v != "" {
			query.Add("statuses", v)
		}
	}
	for _, v := range relationship {
		if v != "" {
			query.Add("relationship", v)
		}
	}
	var out *DevelopmentActivityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersDevelopmentActivity: Get a Development Activity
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

// GetUsersExternalidAuthorityNameExternalKey: Get the user associated with external identifier.
func GetUsersExternalidAuthorityNameExternalKey(
	ctx context.Context,
	c *client.Client,
	authorityName string,
	externalKey string,
	expand []string,
) (*User, error) {
	path := "/api/v2/users/externalid/{authorityName}/{externalKey}"
	path = strings.ReplaceAll(path, "{"+"authorityName"+"}", url.PathEscape(fmt.Sprint(authorityName)))
	path = strings.ReplaceAll(path, "{"+"externalKey"+"}", url.PathEscape(fmt.Sprint(externalKey)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *User
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersMe: Get current user details.
func GetUsersMe(
	ctx context.Context,
	c *client.Client,
	expand []string,
	integrationPresenceSource string,
	userCustomAttributeSchemaIds []string,
) (*UserMe, error) {
	path := "/api/v2/users/me"

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if integrationPresenceSource != "" {
		query.Set("integrationPresenceSource", integrationPresenceSource)
	}
	for _, v := range userCustomAttributeSchemaIds {
		if v != "" {
			query.Add("userCustomAttributeSchemaIds", v)
		}
	}
	var out *UserMe
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersMeVerifiers: Get a list of my verifiers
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

// GetUsersQuery: Get list of available users, paged by cursor token, No division filtering available so directory:user:view permission for all divisions is required
func GetUsersQuery(
	ctx context.Context,
	c *client.Client,
	cursor string,
	pageSize int,
	sortOrder string,
	expand []string,
	integrationPresenceSource string,
	userCustomAttributeSchemaIds []string,
	state string,
) (*UserCursorEntityListing, error) {
	path := "/api/v2/users/query"

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if integrationPresenceSource != "" {
		query.Set("integrationPresenceSource", integrationPresenceSource)
	}
	for _, v := range userCustomAttributeSchemaIds {
		if v != "" {
			query.Add("userCustomAttributeSchemaIds", v)
		}
	}
	if state != "" {
		query.Set("state", state)
	}
	var out *UserCursorEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersSearch: Search users using the q64 value returned from a previous search
func GetUsersSearch(
	ctx context.Context,
	c *client.Client,
	q64 string,
	expand []string,
	integrationPresenceSource string,
) (*UsersSearchResponse, error) {
	path := "/api/v2/users/search"

	query := url.Values{}
	if q64 != "" {
		query.Set("q64", q64)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if integrationPresenceSource != "" {
		query.Set("integrationPresenceSource", integrationPresenceSource)
	}
	var out *UsersSearchResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersStationsMe: Get station information for self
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

// PatchUserCallforwarding: Patch a user's CallForwarding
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

// PatchUserCustomattributes: Update a single custom attributes record by amending the data with only the provided fields.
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

// PatchUserCustomattributesBulk: Update multiple custom attributes records by amending the data with only the provided fields.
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

// PatchUserOp: Update user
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

// PatchUserRoutinglanguage: Update an assigned routing language's proficiency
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

// PatchUserRoutinglanguagesBulk: Assign multiple routing languages to a user. Max 50 routing languages in request body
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

// PatchUserRoutingskillsBulk: Assign multiple routing skills to a user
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

// PatchUsersBulk: Update bulk acd autoanswer on users. Max 50 users can be updated at a time.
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

// PostUserExternalid: Create mapping between external identifier and user. Limit 100 per entity.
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

// PostUserInvite: Send an activation email to the user
func PostUserInvite(
	ctx context.Context,
	c *client.Client,
	userId string,
	force bool,
) error {
	path := "/api/v2/users/{userId}/invite"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	query.Set("force", fmt.Sprint(force))
	return c.DoJSON(ctx, "POST", path, query, nil, nil)
}

// PostUserPassword: Change a users password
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

// PostUserRoutinglanguages: Assign a routing language to a user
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

// PostUserRoutingskills: Assign a routing skill to a user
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

// PostUsers: Create user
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

// PostUsersCustomattributesSchemas: Create a schema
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

// PostUsersDevelopmentActivitiesAggregatesQuery: Retrieve aggregated development activity data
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

// PostUsersMePassword: Change your password
func PostUsersMePassword(
	ctx context.Context,
	c *client.Client,
	body *ChangeMyPasswordRequest,
) error {
	path := "/api/v2/users/me/password"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostUsersMeVerifiersTotp: Add a new TOTP verifier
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

// PostUsersMeVerifiersTotpVerifierId: Validate a TOTP verifier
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

// PostUsersMeVerifiersWebauthnRegister: Finish WebAuthn verifier registration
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

// PostUsersMeVerifiersWebauthnRegisterOptions: Begin WebAuthn verifier registration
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

// PostUsersSearch: Search users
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

// PostUsersSearchTeamsAssign: Search users assigned to teams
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

// PutUserCallforwarding: Update a user's CallForwarding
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

// PutUserCustomattributes: Create or update a single custom attributes record. Updating replaces all data with the provided fields.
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

// PutUserOutofoffice: Update an OutOfOffice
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

// PutUserProfileskills: Update profile skills for a user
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

// PutUserRoutingskill: Update an assigned routing skill's proficiency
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

// PutUserRoutingskillsBulk: Assign multiple routing skills to a user, replacing any current assignments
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

// PutUserRoutingstatus: Update the routing status of a user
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

// PutUserState: Update user state information.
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

// PutUserStationAssociatedstationStationId: Set associated station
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

// PutUserStationDefaultstationStationId: Set default station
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

// PutUserVerifier: Update a verifier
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

// PutUsersCustomattributesSchema: Update a schema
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

// PutUsersMeVerifier: Update a verifier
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

// PutUsersStationsMeAssociatedstationStationId: Set self associated station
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
