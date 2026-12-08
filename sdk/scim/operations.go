package scim

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

type DeleteScimUserOptions struct {
	IfMatch *string
}

// DeleteScimUser calls the DELETE /api/v2/scim/users/{userId} endpoint.
// Delete a user
func DeleteScimUser(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *DeleteScimUserOptions,
) (*Empty, error) {
	path := "/api/v2/scim/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		if opts.IfMatch != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("If-Match", *opts.IfMatch)
		}
	}
	var out *Empty
	if err := c.DoJSONWithHeaders(ctx, "DELETE", path, query, headers, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type DeleteScimV2UserOptions struct {
	IfMatch *string
}

// DeleteScimV2User calls the DELETE /api/v2/scim/v2/users/{userId} endpoint.
// Delete a user
func DeleteScimV2User(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *DeleteScimV2UserOptions,
) (*Empty, error) {
	path := "/api/v2/scim/v2/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		if opts.IfMatch != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("If-Match", *opts.IfMatch)
		}
	}
	var out *Empty
	if err := c.DoJSONWithHeaders(ctx, "DELETE", path, query, headers, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetScimGroupOptions struct {
	Attributes         []string
	ExcludedAttributes []string
	IfNoneMatch        *string
}

// GetScimGroup calls the GET /api/v2/scim/groups/{groupId} endpoint.
// Get a group
func GetScimGroup(
	ctx context.Context,
	c *client.Client,
	groupId string,
	opts *GetScimGroupOptions,
) (*ScimV2Group, error) {
	path := "/api/v2/scim/groups/{groupId}"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		for _, v := range opts.Attributes {
			if v != "" {
				query.Add("attributes", v)
			}
		}
		for _, v := range opts.ExcludedAttributes {
			if v != "" {
				query.Add("excludedAttributes", v)
			}
		}
		if opts.IfNoneMatch != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("If-None-Match", *opts.IfNoneMatch)
		}
	}
	var out *ScimV2Group
	if err := c.DoJSONWithHeaders(ctx, "GET", path, query, headers, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetScimGroupsOptions struct {
	StartIndex         *int
	Count              *int
	Attributes         []string
	ExcludedAttributes []string
	Filter             *string
}

// GetScimGroups calls the GET /api/v2/scim/groups endpoint.
// Get a list of groups
func GetScimGroups(
	ctx context.Context,
	c *client.Client,
	opts *GetScimGroupsOptions,
) (*ScimGroupListResponse, error) {
	path := "/api/v2/scim/groups"

	query := url.Values{}
	if opts != nil {
		if opts.StartIndex != nil {
			query.Set("startIndex", fmt.Sprint(*opts.StartIndex))
		}
		if opts.Count != nil {
			query.Set("count", fmt.Sprint(*opts.Count))
		}
		for _, v := range opts.Attributes {
			if v != "" {
				query.Add("attributes", v)
			}
		}
		for _, v := range opts.ExcludedAttributes {
			if v != "" {
				query.Add("excludedAttributes", v)
			}
		}
		if opts.Filter != nil {
			query.Set("filter", *opts.Filter)
		}
	}
	var out *ScimGroupListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScimResourcetype calls the GET /api/v2/scim/resourcetypes/{resourceType} endpoint.
// Get a resource type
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

// GetScimResourcetypes calls the GET /api/v2/scim/resourcetypes endpoint.
// Get a list of resource types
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

// GetScimSchema calls the GET /api/v2/scim/schemas/{schemaId} endpoint.
// Get a SCIM schema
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

type GetScimSchemasOptions struct {
	Filter *string
}

// GetScimSchemas calls the GET /api/v2/scim/schemas endpoint.
// Get a list of SCIM schemas
func GetScimSchemas(
	ctx context.Context,
	c *client.Client,
	opts *GetScimSchemasOptions,
) (*ScimV2SchemaListResponse, error) {
	path := "/api/v2/scim/schemas"

	query := url.Values{}
	if opts != nil {
		if opts.Filter != nil {
			query.Set("filter", *opts.Filter)
		}
	}
	var out *ScimV2SchemaListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetScimServiceproviderconfigOptions struct {
	IfNoneMatch *string
}

// GetScimServiceproviderconfig calls the GET /api/v2/scim/serviceproviderconfig endpoint.
// Get a service provider's configuration
func GetScimServiceproviderconfig(
	ctx context.Context,
	c *client.Client,
	opts *GetScimServiceproviderconfigOptions,
) (*ScimServiceProviderConfig, error) {
	path := "/api/v2/scim/serviceproviderconfig"

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		if opts.IfNoneMatch != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("If-None-Match", *opts.IfNoneMatch)
		}
	}
	var out *ScimServiceProviderConfig
	if err := c.DoJSONWithHeaders(ctx, "GET", path, query, headers, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetScimUserOptions struct {
	Attributes         []string
	ExcludedAttributes []string
	IfNoneMatch        *string
}

// GetScimUser calls the GET /api/v2/scim/users/{userId} endpoint.
// Get a user
func GetScimUser(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetScimUserOptions,
) (*ScimV2User, error) {
	path := "/api/v2/scim/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		for _, v := range opts.Attributes {
			if v != "" {
				query.Add("attributes", v)
			}
		}
		for _, v := range opts.ExcludedAttributes {
			if v != "" {
				query.Add("excludedAttributes", v)
			}
		}
		if opts.IfNoneMatch != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("If-None-Match", *opts.IfNoneMatch)
		}
	}
	var out *ScimV2User
	if err := c.DoJSONWithHeaders(ctx, "GET", path, query, headers, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetScimUsersOptions struct {
	StartIndex         *int
	Count              *int
	Attributes         []string
	ExcludedAttributes []string
	Filter             *string
}

// GetScimUsers calls the GET /api/v2/scim/users endpoint.
// Get a list of users
//
// To return all active users, do not use the filter parameter. To return inactive users, set the filter parameter to "active eq false". By default, returns SCIM attributes "externalId", "enterprise-user:manager", and "roles". To exclude these attributes, set the attributes parameter to "id,active" or the excludeAttributes parameter to "externalId,roles,urn:ietf:params:scim:schemas:extension:enterprise:2.0:User:division".
func GetScimUsers(
	ctx context.Context,
	c *client.Client,
	opts *GetScimUsersOptions,
) (*ScimUserListResponse, error) {
	path := "/api/v2/scim/users"

	query := url.Values{}
	if opts != nil {
		if opts.StartIndex != nil {
			query.Set("startIndex", fmt.Sprint(*opts.StartIndex))
		}
		if opts.Count != nil {
			query.Set("count", fmt.Sprint(*opts.Count))
		}
		for _, v := range opts.Attributes {
			if v != "" {
				query.Add("attributes", v)
			}
		}
		for _, v := range opts.ExcludedAttributes {
			if v != "" {
				query.Add("excludedAttributes", v)
			}
		}
		if opts.Filter != nil {
			query.Set("filter", *opts.Filter)
		}
	}
	var out *ScimUserListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetScimV2GroupOptions struct {
	Attributes         []string
	ExcludedAttributes []string
	IfNoneMatch        *string
}

// GetScimV2Group calls the GET /api/v2/scim/v2/groups/{groupId} endpoint.
// Get a group
func GetScimV2Group(
	ctx context.Context,
	c *client.Client,
	groupId string,
	opts *GetScimV2GroupOptions,
) (*ScimV2Group, error) {
	path := "/api/v2/scim/v2/groups/{groupId}"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		for _, v := range opts.Attributes {
			if v != "" {
				query.Add("attributes", v)
			}
		}
		for _, v := range opts.ExcludedAttributes {
			if v != "" {
				query.Add("excludedAttributes", v)
			}
		}
		if opts.IfNoneMatch != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("If-None-Match", *opts.IfNoneMatch)
		}
	}
	var out *ScimV2Group
	if err := c.DoJSONWithHeaders(ctx, "GET", path, query, headers, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetScimV2GroupsOptions struct {
	StartIndex         *int
	Count              *int
	Attributes         []string
	ExcludedAttributes []string
}

// GetScimV2Groups calls the GET /api/v2/scim/v2/groups endpoint.
// Get a list of groups
func GetScimV2Groups(
	ctx context.Context,
	c *client.Client,
	filter string,
	opts *GetScimV2GroupsOptions,
) (*ScimGroupListResponse, error) {
	path := "/api/v2/scim/v2/groups"

	query := url.Values{}
	if filter != "" {
		query.Set("filter", filter)
	}
	if opts != nil {
		if opts.StartIndex != nil {
			query.Set("startIndex", fmt.Sprint(*opts.StartIndex))
		}
		if opts.Count != nil {
			query.Set("count", fmt.Sprint(*opts.Count))
		}
		for _, v := range opts.Attributes {
			if v != "" {
				query.Add("attributes", v)
			}
		}
		for _, v := range opts.ExcludedAttributes {
			if v != "" {
				query.Add("excludedAttributes", v)
			}
		}
	}
	var out *ScimGroupListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScimV2Resourcetype calls the GET /api/v2/scim/v2/resourcetypes/{resourceType} endpoint.
// Get a resource type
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

// GetScimV2Resourcetypes calls the GET /api/v2/scim/v2/resourcetypes endpoint.
// Get a list of resource types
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

// GetScimV2Schema calls the GET /api/v2/scim/v2/schemas/{schemaId} endpoint.
// Get a SCIM schema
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

type GetScimV2SchemasOptions struct {
	Filter *string
}

// GetScimV2Schemas calls the GET /api/v2/scim/v2/schemas endpoint.
// Get a list of SCIM schemas
func GetScimV2Schemas(
	ctx context.Context,
	c *client.Client,
	opts *GetScimV2SchemasOptions,
) (*ScimV2SchemaListResponse, error) {
	path := "/api/v2/scim/v2/schemas"

	query := url.Values{}
	if opts != nil {
		if opts.Filter != nil {
			query.Set("filter", *opts.Filter)
		}
	}
	var out *ScimV2SchemaListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetScimV2ServiceproviderconfigOptions struct {
	IfNoneMatch *string
}

// GetScimV2Serviceproviderconfig calls the GET /api/v2/scim/v2/serviceproviderconfig endpoint.
// Get a service provider's configuration
func GetScimV2Serviceproviderconfig(
	ctx context.Context,
	c *client.Client,
	opts *GetScimV2ServiceproviderconfigOptions,
) (*ScimServiceProviderConfig, error) {
	path := "/api/v2/scim/v2/serviceproviderconfig"

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		if opts.IfNoneMatch != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("If-None-Match", *opts.IfNoneMatch)
		}
	}
	var out *ScimServiceProviderConfig
	if err := c.DoJSONWithHeaders(ctx, "GET", path, query, headers, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetScimV2UserOptions struct {
	Attributes         []string
	ExcludedAttributes []string
	IfNoneMatch        *string
}

// GetScimV2User calls the GET /api/v2/scim/v2/users/{userId} endpoint.
// Get a user
func GetScimV2User(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetScimV2UserOptions,
) (*ScimV2User, error) {
	path := "/api/v2/scim/v2/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		for _, v := range opts.Attributes {
			if v != "" {
				query.Add("attributes", v)
			}
		}
		for _, v := range opts.ExcludedAttributes {
			if v != "" {
				query.Add("excludedAttributes", v)
			}
		}
		if opts.IfNoneMatch != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("If-None-Match", *opts.IfNoneMatch)
		}
	}
	var out *ScimV2User
	if err := c.DoJSONWithHeaders(ctx, "GET", path, query, headers, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetScimV2UsersOptions struct {
	StartIndex         *int
	Count              *int
	Attributes         []string
	ExcludedAttributes []string
	Filter             *string
}

// GetScimV2Users calls the GET /api/v2/scim/v2/users endpoint.
// Get a list of users
//
// To return all active users, do not use the filter parameter. To return inactive users, set the filter parameter to "active eq false". By default, returns SCIM attributes "externalId", "enterprise-user:manager", and "roles". To exclude these attributes, set the attributes parameter to "id,active" or the excludeAttributes parameter to "externalId,roles,urn:ietf:params:scim:schemas:extension:enterprise:2.0:User:division".
func GetScimV2Users(
	ctx context.Context,
	c *client.Client,
	opts *GetScimV2UsersOptions,
) (*ScimUserListResponse, error) {
	path := "/api/v2/scim/v2/users"

	query := url.Values{}
	if opts != nil {
		if opts.StartIndex != nil {
			query.Set("startIndex", fmt.Sprint(*opts.StartIndex))
		}
		if opts.Count != nil {
			query.Set("count", fmt.Sprint(*opts.Count))
		}
		for _, v := range opts.Attributes {
			if v != "" {
				query.Add("attributes", v)
			}
		}
		for _, v := range opts.ExcludedAttributes {
			if v != "" {
				query.Add("excludedAttributes", v)
			}
		}
		if opts.Filter != nil {
			query.Set("filter", *opts.Filter)
		}
	}
	var out *ScimUserListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PatchScimGroupOptions struct {
	IfMatch            *string
	Attributes         []string
	ExcludedAttributes []string
}

// PatchScimGroup calls the PATCH /api/v2/scim/groups/{groupId} endpoint.
// Modify a group
func PatchScimGroup(
	ctx context.Context,
	c *client.Client,
	groupId string,
	body *ScimV2PatchRequest,
	opts *PatchScimGroupOptions,
) (*ScimV2Group, error) {
	path := "/api/v2/scim/groups/{groupId}"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		if opts.IfMatch != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("If-Match", *opts.IfMatch)
		}
		for _, v := range opts.Attributes {
			if v != "" {
				query.Add("attributes", v)
			}
		}
		for _, v := range opts.ExcludedAttributes {
			if v != "" {
				query.Add("excludedAttributes", v)
			}
		}
	}
	var out *ScimV2Group
	if err := c.DoJSONWithHeaders(ctx, "PATCH", path, query, headers, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PatchScimUserOptions struct {
	IfMatch *string
}

// PatchScimUser calls the PATCH /api/v2/scim/users/{userId} endpoint.
// Modify a user
func PatchScimUser(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *ScimV2PatchRequest,
	opts *PatchScimUserOptions,
) (*ScimV2User, error) {
	path := "/api/v2/scim/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		if opts.IfMatch != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("If-Match", *opts.IfMatch)
		}
	}
	var out *ScimV2User
	if err := c.DoJSONWithHeaders(ctx, "PATCH", path, query, headers, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PatchScimV2GroupOptions struct {
	IfMatch            *string
	Attributes         []string
	ExcludedAttributes []string
}

// PatchScimV2Group calls the PATCH /api/v2/scim/v2/groups/{groupId} endpoint.
// Modify a group
func PatchScimV2Group(
	ctx context.Context,
	c *client.Client,
	groupId string,
	body *ScimV2PatchRequest,
	opts *PatchScimV2GroupOptions,
) (*ScimV2Group, error) {
	path := "/api/v2/scim/v2/groups/{groupId}"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		if opts.IfMatch != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("If-Match", *opts.IfMatch)
		}
		for _, v := range opts.Attributes {
			if v != "" {
				query.Add("attributes", v)
			}
		}
		for _, v := range opts.ExcludedAttributes {
			if v != "" {
				query.Add("excludedAttributes", v)
			}
		}
	}
	var out *ScimV2Group
	if err := c.DoJSONWithHeaders(ctx, "PATCH", path, query, headers, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PatchScimV2UserOptions struct {
	IfMatch *string
}

// PatchScimV2User calls the PATCH /api/v2/scim/v2/users/{userId} endpoint.
// Modify a user
func PatchScimV2User(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *ScimV2PatchRequest,
	opts *PatchScimV2UserOptions,
) (*ScimV2User, error) {
	path := "/api/v2/scim/v2/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		if opts.IfMatch != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("If-Match", *opts.IfMatch)
		}
	}
	var out *ScimV2User
	if err := c.DoJSONWithHeaders(ctx, "PATCH", path, query, headers, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostScimUsers calls the POST /api/v2/scim/users endpoint.
// Create a user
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

// PostScimV2Users calls the POST /api/v2/scim/v2/users endpoint.
// Create a user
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

type PutScimGroupOptions struct {
	IfMatch *string
}

// PutScimGroup calls the PUT /api/v2/scim/groups/{groupId} endpoint.
// Replace a group
func PutScimGroup(
	ctx context.Context,
	c *client.Client,
	groupId string,
	body *ScimV2Group,
	opts *PutScimGroupOptions,
) (*ScimV2Group, error) {
	path := "/api/v2/scim/groups/{groupId}"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		if opts.IfMatch != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("If-Match", *opts.IfMatch)
		}
	}
	var out *ScimV2Group
	if err := c.DoJSONWithHeaders(ctx, "PUT", path, query, headers, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PutScimUserOptions struct {
	IfMatch *string
}

// PutScimUser calls the PUT /api/v2/scim/users/{userId} endpoint.
// Replace a user
func PutScimUser(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *ScimV2User,
	opts *PutScimUserOptions,
) (*ScimV2User, error) {
	path := "/api/v2/scim/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		if opts.IfMatch != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("If-Match", *opts.IfMatch)
		}
	}
	var out *ScimV2User
	if err := c.DoJSONWithHeaders(ctx, "PUT", path, query, headers, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PutScimV2GroupOptions struct {
	IfMatch *string
}

// PutScimV2Group calls the PUT /api/v2/scim/v2/groups/{groupId} endpoint.
// Replace a group
func PutScimV2Group(
	ctx context.Context,
	c *client.Client,
	groupId string,
	body *ScimV2Group,
	opts *PutScimV2GroupOptions,
) (*ScimV2Group, error) {
	path := "/api/v2/scim/v2/groups/{groupId}"
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		if opts.IfMatch != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("If-Match", *opts.IfMatch)
		}
	}
	var out *ScimV2Group
	if err := c.DoJSONWithHeaders(ctx, "PUT", path, query, headers, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PutScimV2UserOptions struct {
	IfMatch *string
}

// PutScimV2User calls the PUT /api/v2/scim/v2/users/{userId} endpoint.
// Replace a user
func PutScimV2User(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *ScimV2User,
	opts *PutScimV2UserOptions,
) (*ScimV2User, error) {
	path := "/api/v2/scim/v2/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var headers http.Header
	if opts != nil {
		if opts.IfMatch != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("If-Match", *opts.IfMatch)
		}
	}
	var out *ScimV2User
	if err := c.DoJSONWithHeaders(ctx, "PUT", path, query, headers, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
