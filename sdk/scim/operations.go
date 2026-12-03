package scim

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteScimUser: Delete a user
func DeleteScimUser(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*Empty, error) {
	path := "/api/v2/scim/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteScimV2User: Delete a user
func DeleteScimV2User(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*Empty, error) {
	path := "/api/v2/scim/v2/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScimGroup: Get a group
func GetScimGroup(
	ctx context.Context,
	c *client.Client,
	groupId string,
	attributes []string,
	excludedAttributes []string,
) (*ScimV2Group, error) {
	path := "/api/v2/scim/groups/{groupId}"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	for _, v := range attributes {
		if v != "" {
			query.Add("attributes", v)
		}
	}
	for _, v := range excludedAttributes {
		if v != "" {
			query.Add("excludedAttributes", v)
		}
	}
	var out *ScimV2Group
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScimGroups: Get a list of groups
func GetScimGroups(
	ctx context.Context,
	c *client.Client,
	startIndex int,
	count int,
	attributes []string,
	excludedAttributes []string,
	filter string,
) (*ScimGroupListResponse, error) {
	path := "/api/v2/scim/groups"

	query := url.Values{}
	query.Set("startIndex", fmt.Sprint(startIndex))
	query.Set("count", fmt.Sprint(count))
	for _, v := range attributes {
		if v != "" {
			query.Add("attributes", v)
		}
	}
	for _, v := range excludedAttributes {
		if v != "" {
			query.Add("excludedAttributes", v)
		}
	}
	if filter != "" {
		query.Set("filter", filter)
	}
	var out *ScimGroupListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScimResourcetype: Get a resource type
func GetScimResourcetype(
	ctx context.Context,
	c *client.Client,
	resourceType string,
) (*ScimConfigResourceType, error) {
	path := "/api/v2/scim/resourcetypes/{resourceType}"
	path = strings.ReplaceAll(path, "{"+"resourceType"+"}", url.PathEscape(fmt.Sprint(resourceType)))

	query := url.Values{}
	var out *ScimConfigResourceType
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScimResourcetypes: Get a list of resource types
func GetScimResourcetypes(
	ctx context.Context,
	c *client.Client,
) (*ScimConfigResourceTypesListResponse, error) {
	path := "/api/v2/scim/resourcetypes"

	query := url.Values{}
	var out *ScimConfigResourceTypesListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScimSchema: Get a SCIM schema
func GetScimSchema(
	ctx context.Context,
	c *client.Client,
	schemaId string,
) (*ScimV2SchemaDefinition, error) {
	path := "/api/v2/scim/schemas/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *ScimV2SchemaDefinition
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScimSchemas: Get a list of SCIM schemas
func GetScimSchemas(
	ctx context.Context,
	c *client.Client,
	filter string,
) (*ScimV2SchemaListResponse, error) {
	path := "/api/v2/scim/schemas"

	query := url.Values{}
	if filter != "" {
		query.Set("filter", filter)
	}
	var out *ScimV2SchemaListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScimServiceproviderconfig: Get a service provider's configuration
func GetScimServiceproviderconfig(
	ctx context.Context,
	c *client.Client,
) (*ScimServiceProviderConfig, error) {
	path := "/api/v2/scim/serviceproviderconfig"

	query := url.Values{}
	var out *ScimServiceProviderConfig
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScimUser: Get a user
func GetScimUser(
	ctx context.Context,
	c *client.Client,
	userId string,
	attributes []string,
	excludedAttributes []string,
) (*ScimV2User, error) {
	path := "/api/v2/scim/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	for _, v := range attributes {
		if v != "" {
			query.Add("attributes", v)
		}
	}
	for _, v := range excludedAttributes {
		if v != "" {
			query.Add("excludedAttributes", v)
		}
	}
	var out *ScimV2User
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScimUsers: Get a list of users
func GetScimUsers(
	ctx context.Context,
	c *client.Client,
	startIndex int,
	count int,
	attributes []string,
	excludedAttributes []string,
	filter string,
) (*ScimUserListResponse, error) {
	path := "/api/v2/scim/users"

	query := url.Values{}
	query.Set("startIndex", fmt.Sprint(startIndex))
	query.Set("count", fmt.Sprint(count))
	for _, v := range attributes {
		if v != "" {
			query.Add("attributes", v)
		}
	}
	for _, v := range excludedAttributes {
		if v != "" {
			query.Add("excludedAttributes", v)
		}
	}
	if filter != "" {
		query.Set("filter", filter)
	}
	var out *ScimUserListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScimV2Group: Get a group
func GetScimV2Group(
	ctx context.Context,
	c *client.Client,
	groupId string,
	attributes []string,
	excludedAttributes []string,
) (*ScimV2Group, error) {
	path := "/api/v2/scim/v2/groups/{groupId}"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	for _, v := range attributes {
		if v != "" {
			query.Add("attributes", v)
		}
	}
	for _, v := range excludedAttributes {
		if v != "" {
			query.Add("excludedAttributes", v)
		}
	}
	var out *ScimV2Group
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScimV2Groups: Get a list of groups
func GetScimV2Groups(
	ctx context.Context,
	c *client.Client,
	startIndex int,
	count int,
	attributes []string,
	excludedAttributes []string,
	filter string,
) (*ScimGroupListResponse, error) {
	path := "/api/v2/scim/v2/groups"

	query := url.Values{}
	query.Set("startIndex", fmt.Sprint(startIndex))
	query.Set("count", fmt.Sprint(count))
	for _, v := range attributes {
		if v != "" {
			query.Add("attributes", v)
		}
	}
	for _, v := range excludedAttributes {
		if v != "" {
			query.Add("excludedAttributes", v)
		}
	}
	if filter != "" {
		query.Set("filter", filter)
	}
	var out *ScimGroupListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScimV2Resourcetype: Get a resource type
func GetScimV2Resourcetype(
	ctx context.Context,
	c *client.Client,
	resourceType string,
) (*ScimConfigResourceType, error) {
	path := "/api/v2/scim/v2/resourcetypes/{resourceType}"
	path = strings.ReplaceAll(path, "{"+"resourceType"+"}", url.PathEscape(fmt.Sprint(resourceType)))

	query := url.Values{}
	var out *ScimConfigResourceType
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScimV2Resourcetypes: Get a list of resource types
func GetScimV2Resourcetypes(
	ctx context.Context,
	c *client.Client,
) (*ScimConfigResourceTypesListResponse, error) {
	path := "/api/v2/scim/v2/resourcetypes"

	query := url.Values{}
	var out *ScimConfigResourceTypesListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScimV2Schema: Get a SCIM schema
func GetScimV2Schema(
	ctx context.Context,
	c *client.Client,
	schemaId string,
) (*ScimV2SchemaDefinition, error) {
	path := "/api/v2/scim/v2/schemas/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *ScimV2SchemaDefinition
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScimV2Schemas: Get a list of SCIM schemas
func GetScimV2Schemas(
	ctx context.Context,
	c *client.Client,
	filter string,
) (*ScimV2SchemaListResponse, error) {
	path := "/api/v2/scim/v2/schemas"

	query := url.Values{}
	if filter != "" {
		query.Set("filter", filter)
	}
	var out *ScimV2SchemaListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScimV2Serviceproviderconfig: Get a service provider's configuration
func GetScimV2Serviceproviderconfig(
	ctx context.Context,
	c *client.Client,
) (*ScimServiceProviderConfig, error) {
	path := "/api/v2/scim/v2/serviceproviderconfig"

	query := url.Values{}
	var out *ScimServiceProviderConfig
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScimV2User: Get a user
func GetScimV2User(
	ctx context.Context,
	c *client.Client,
	userId string,
	attributes []string,
	excludedAttributes []string,
) (*ScimV2User, error) {
	path := "/api/v2/scim/v2/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	for _, v := range attributes {
		if v != "" {
			query.Add("attributes", v)
		}
	}
	for _, v := range excludedAttributes {
		if v != "" {
			query.Add("excludedAttributes", v)
		}
	}
	var out *ScimV2User
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScimV2Users: Get a list of users
func GetScimV2Users(
	ctx context.Context,
	c *client.Client,
	startIndex int,
	count int,
	attributes []string,
	excludedAttributes []string,
	filter string,
) (*ScimUserListResponse, error) {
	path := "/api/v2/scim/v2/users"

	query := url.Values{}
	query.Set("startIndex", fmt.Sprint(startIndex))
	query.Set("count", fmt.Sprint(count))
	for _, v := range attributes {
		if v != "" {
			query.Add("attributes", v)
		}
	}
	for _, v := range excludedAttributes {
		if v != "" {
			query.Add("excludedAttributes", v)
		}
	}
	if filter != "" {
		query.Set("filter", filter)
	}
	var out *ScimUserListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchScimGroup: Modify a group
func PatchScimGroup(
	ctx context.Context,
	c *client.Client,
	groupId string,
	attributes []string,
	excludedAttributes []string,
	body *ScimV2PatchRequest,
) (*ScimV2Group, error) {
	path := "/api/v2/scim/groups/{groupId}"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	for _, v := range attributes {
		if v != "" {
			query.Add("attributes", v)
		}
	}
	for _, v := range excludedAttributes {
		if v != "" {
			query.Add("excludedAttributes", v)
		}
	}
	var out *ScimV2Group
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchScimUser: Modify a user
func PatchScimUser(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *ScimV2PatchRequest,
) (*ScimV2User, error) {
	path := "/api/v2/scim/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *ScimV2User
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchScimV2Group: Modify a group
func PatchScimV2Group(
	ctx context.Context,
	c *client.Client,
	groupId string,
	attributes []string,
	excludedAttributes []string,
	body *ScimV2PatchRequest,
) (*ScimV2Group, error) {
	path := "/api/v2/scim/v2/groups/{groupId}"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	for _, v := range attributes {
		if v != "" {
			query.Add("attributes", v)
		}
	}
	for _, v := range excludedAttributes {
		if v != "" {
			query.Add("excludedAttributes", v)
		}
	}
	var out *ScimV2Group
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchScimV2User: Modify a user
func PatchScimV2User(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *ScimV2PatchRequest,
) (*ScimV2User, error) {
	path := "/api/v2/scim/v2/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *ScimV2User
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostScimUsers: Create a user
func PostScimUsers(
	ctx context.Context,
	c *client.Client,
	body *ScimV2CreateUser,
) (*ScimV2User, error) {
	path := "/api/v2/scim/users"

	query := url.Values{}
	var out *ScimV2User
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostScimV2Users: Create a user
func PostScimV2Users(
	ctx context.Context,
	c *client.Client,
	body *ScimV2CreateUser,
) (*ScimV2User, error) {
	path := "/api/v2/scim/v2/users"

	query := url.Values{}
	var out *ScimV2User
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutScimGroup: Replace a group
func PutScimGroup(
	ctx context.Context,
	c *client.Client,
	groupId string,
	body *ScimV2Group,
) (*ScimV2Group, error) {
	path := "/api/v2/scim/groups/{groupId}"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	var out *ScimV2Group
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutScimUser: Replace a user
func PutScimUser(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *ScimV2User,
) (*ScimV2User, error) {
	path := "/api/v2/scim/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *ScimV2User
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutScimV2Group: Replace a group
func PutScimV2Group(
	ctx context.Context,
	c *client.Client,
	groupId string,
	body *ScimV2Group,
) (*ScimV2Group, error) {
	path := "/api/v2/scim/v2/groups/{groupId}"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	var out *ScimV2Group
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutScimV2User: Replace a user
func PutScimV2User(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *ScimV2User,
) (*ScimV2User, error) {
	path := "/api/v2/scim/v2/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *ScimV2User
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
