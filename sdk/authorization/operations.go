package authorization

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteAuthorizationCustomattributesItemtype: Delete the default search criteria for an itemType.
func DeleteAuthorizationCustomattributesItemtype(
	ctx context.Context,
	c *client.Client,
	itemType string,
) error {
	path := "/api/v2/authorization/customattributes/itemtypes/{itemType}"
	path = strings.ReplaceAll(path, "{"+"itemType"+"}", url.PathEscape(fmt.Sprint(itemType)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAuthorizationDivision: Delete a division.
func DeleteAuthorizationDivision(
	ctx context.Context,
	c *client.Client,
	divisionId string,
	force bool,
) error {
	path := "/api/v2/authorization/divisions/{divisionId}"
	path = strings.ReplaceAll(path, "{"+"divisionId"+"}", url.PathEscape(fmt.Sprint(divisionId)))

	query := url.Values{}
	query.Set("force", fmt.Sprint(force))
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAuthorizationPoliciesTargetSubjectSubjectId: Delete an access control policy
func DeleteAuthorizationPoliciesTargetSubjectSubjectId(
	ctx context.Context,
	c *client.Client,
	targetName string,
	subjectId string,
) error {
	path := "/api/v2/authorization/policies/targets/{targetName}/subject/{subjectId}"
	path = strings.ReplaceAll(path, "{"+"targetName"+"}", url.PathEscape(fmt.Sprint(targetName)))
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAuthorizationRole: Delete an organization role.
func DeleteAuthorizationRole(
	ctx context.Context,
	c *client.Client,
	roleId string,
) error {
	path := "/api/v2/authorization/roles/{roleId}"
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAuthorizationSubjectDivisionRole: Delete a grant of a role in a division
func DeleteAuthorizationSubjectDivisionRole(
	ctx context.Context,
	c *client.Client,
	subjectId string,
	divisionId string,
	roleId string,
) error {
	path := "/api/v2/authorization/subjects/{subjectId}/divisions/{divisionId}/roles/{roleId}"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))
	path = strings.ReplaceAll(path, "{"+"divisionId"+"}", url.PathEscape(fmt.Sprint(divisionId)))
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetAuthorizationCustomattributesItemtype: Get the default search criteria for an itemType.
func GetAuthorizationCustomattributesItemtype(
	ctx context.Context,
	c *client.Client,
	itemType string,
) (*AuthzDefaultSearchResponse, error) {
	path := "/api/v2/authorization/customattributes/itemtypes/{itemType}"
	path = strings.ReplaceAll(path, "{"+"itemType"+"}", url.PathEscape(fmt.Sprint(itemType)))

	query := url.Values{}
	var out *AuthzDefaultSearchResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationDivision: Returns an authorization division.
func GetAuthorizationDivision(
	ctx context.Context,
	c *client.Client,
	divisionId string,
	objectCount bool,
) (*AuthzDivision, error) {
	path := "/api/v2/authorization/divisions/{divisionId}"
	path = strings.ReplaceAll(path, "{"+"divisionId"+"}", url.PathEscape(fmt.Sprint(divisionId)))

	query := url.Values{}
	query.Set("objectCount", fmt.Sprint(objectCount))
	var out *AuthzDivision
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationDivisionGrants: Gets all grants for a given division.
func GetAuthorizationDivisionGrants(
	ctx context.Context,
	c *client.Client,
	divisionId string,
	pageNumber int,
	pageSize int,
) (*AuthzDivisionGrantEntityListing, error) {
	path := "/api/v2/authorization/divisions/{divisionId}/grants"
	path = strings.ReplaceAll(path, "{"+"divisionId"+"}", url.PathEscape(fmt.Sprint(divisionId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *AuthzDivisionGrantEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationDivisions: Retrieve a list of all divisions defined for the organization
func GetAuthorizationDivisions(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	expand []string,
	nextPage string,
	previousPage string,
	objectCount bool,
	id []string,
	name string,
) (*AuthzDivisionEntityListing, error) {
	path := "/api/v2/authorization/divisions"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	query.Set("objectCount", fmt.Sprint(objectCount))
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if name != "" {
		query.Set("name", name)
	}
	var out *AuthzDivisionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationDivisionsDeleted: Get a list of soft deleted divisions for the org
func GetAuthorizationDivisionsDeleted(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
) (*AuthzDivisionEntityListing, error) {
	path := "/api/v2/authorization/divisions/deleted"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *AuthzDivisionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationDivisionsHome: Retrieve the home division for the organization.
func GetAuthorizationDivisionsHome(
	ctx context.Context,
	c *client.Client,
) (*AuthzDivision, error) {
	path := "/api/v2/authorization/divisions/home"

	query := url.Values{}
	var out *AuthzDivision
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationDivisionsLimit: Returns the maximum allowed number of divisions.
func GetAuthorizationDivisionsLimit(
	ctx context.Context,
	c *client.Client,
) (int, error) {
	path := "/api/v2/authorization/divisions/limit"

	query := url.Values{}
	var out int
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationDivisionsQuery: Retrieve a list of all divisions defined for the organization with cursor
func GetAuthorizationDivisionsQuery(
	ctx context.Context,
	c *client.Client,
	before string,
	after string,
	pageSize string,
	id []string,
	name string,
) (*AuthzDivisionCursorListing, error) {
	path := "/api/v2/authorization/divisions/query"

	query := url.Values{}
	if before != "" {
		query.Set("before", before)
	}
	if after != "" {
		query.Set("after", after)
	}
	if pageSize != "" {
		query.Set("pageSize", pageSize)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if name != "" {
		query.Set("name", name)
	}
	var out *AuthzDivisionCursorListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationDivisionspermittedMe: Returns which divisions the current user has the given permission in.
func GetAuthorizationDivisionspermittedMe(
	ctx context.Context,
	c *client.Client,
	name string,
	permission string,
) ([]*AuthzDivision, error) {
	path := "/api/v2/authorization/divisionspermitted/me"

	query := url.Values{}
	if name != "" {
		query.Set("name", name)
	}
	if permission != "" {
		query.Set("permission", permission)
	}
	var out []*AuthzDivision
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationDivisionspermittedPagedMe: Returns which divisions the current user has the given permission in.
func GetAuthorizationDivisionspermittedPagedMe(
	ctx context.Context,
	c *client.Client,
	permission string,
	pageNumber int,
	pageSize int,
) (*DivsPermittedEntityListing, error) {
	path := "/api/v2/authorization/divisionspermitted/paged/me"

	query := url.Values{}
	if permission != "" {
		query.Set("permission", permission)
	}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *DivsPermittedEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationDivisionspermittedPagedSubjectId: Returns which divisions the specified user has the given permission in.
func GetAuthorizationDivisionspermittedPagedSubjectId(
	ctx context.Context,
	c *client.Client,
	subjectId string,
	permission string,
	pageNumber int,
	pageSize int,
) (*DivsPermittedEntityListing, error) {
	path := "/api/v2/authorization/divisionspermitted/paged/{subjectId}"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	if permission != "" {
		query.Set("permission", permission)
	}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *DivsPermittedEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationPermissions: Get all permissions.
func GetAuthorizationPermissions(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	queryType string,
	pQuery string,
) (*PermissionCollectionEntityListing, error) {
	path := "/api/v2/authorization/permissions"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if queryType != "" {
		query.Set("queryType", queryType)
	}
	if pQuery != "" {
		query.Set("query", pQuery)
	}
	var out *PermissionCollectionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationPolicies: Get a page of access policies for an organization
func GetAuthorizationPolicies(
	ctx context.Context,
	c *client.Client,
	after string,
	pageSize int,
) (*AuthorizationPolicyEntityListing, error) {
	path := "/api/v2/authorization/policies"

	query := url.Values{}
	if after != "" {
		query.Set("after", after)
	}
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *AuthorizationPolicyEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationPoliciesSubjectSubjectId: Get a page of access policies for a given subject
func GetAuthorizationPoliciesSubjectSubjectId(
	ctx context.Context,
	c *client.Client,
	subjectId string,
	after string,
	pageSize int,
) (*AuthorizationPolicyEntityListing, error) {
	path := "/api/v2/authorization/policies/subject/{subjectId}"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	if after != "" {
		query.Set("after", after)
	}
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *AuthorizationPolicyEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationPoliciesTarget: Get a page of access policies for a given policy target
func GetAuthorizationPoliciesTarget(
	ctx context.Context,
	c *client.Client,
	targetName string,
	after string,
	pageSize int,
) (*AuthorizationPolicyEntityListing, error) {
	path := "/api/v2/authorization/policies/targets/{targetName}"
	path = strings.ReplaceAll(path, "{"+"targetName"+"}", url.PathEscape(fmt.Sprint(targetName)))

	query := url.Values{}
	if after != "" {
		query.Set("after", after)
	}
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *AuthorizationPolicyEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationPoliciesTargetSubjectSubjectId: Get an access control policy for a specified resource target and subject
func GetAuthorizationPoliciesTargetSubjectSubjectId(
	ctx context.Context,
	c *client.Client,
	targetName string,
	subjectId string,
) (*AuthorizationPolicy, error) {
	path := "/api/v2/authorization/policies/targets/{targetName}/subject/{subjectId}"
	path = strings.ReplaceAll(path, "{"+"targetName"+"}", url.PathEscape(fmt.Sprint(targetName)))
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	var out *AuthorizationPolicy
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationPoliciesTargets: Get a map of policy targets to valid attributes for those targets
func GetAuthorizationPoliciesTargets(
	ctx context.Context,
	c *client.Client,
) (*TargetAttributes, error) {
	path := "/api/v2/authorization/policies/targets"

	query := url.Values{}
	var out *TargetAttributes
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationPolicy: Get an access control policy with the specified policy ID
func GetAuthorizationPolicy(
	ctx context.Context,
	c *client.Client,
	policyId string,
) (*AuthorizationPolicy, error) {
	path := "/api/v2/authorization/policies/{policyId}"
	path = strings.ReplaceAll(path, "{"+"policyId"+"}", url.PathEscape(fmt.Sprint(policyId)))

	query := url.Values{}
	var out *AuthorizationPolicy
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationPolicyAttributes: Get the list of attributes used to evaluate an access control policy with the specified policy ID
func GetAuthorizationPolicyAttributes(
	ctx context.Context,
	c *client.Client,
	policyId string,
) (*PolicyAttributeSet, error) {
	path := "/api/v2/authorization/policies/{policyId}/attributes"
	path = strings.ReplaceAll(path, "{"+"policyId"+"}", url.PathEscape(fmt.Sprint(policyId)))

	query := url.Values{}
	var out *PolicyAttributeSet
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationProducts: Get the list of enabled products
func GetAuthorizationProducts(
	ctx context.Context,
	c *client.Client,
) (*OrganizationProductEntityListing, error) {
	path := "/api/v2/authorization/products"

	query := url.Values{}
	var out *OrganizationProductEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationRole: Get a single organization role.
func GetAuthorizationRole(
	ctx context.Context,
	c *client.Client,
	roleId string,
	userCount bool,
	expand []string,
) (*DomainOrganizationRole, error) {
	path := "/api/v2/authorization/roles/{roleId}"
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

	query := url.Values{}
	query.Set("userCount", fmt.Sprint(userCount))
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *DomainOrganizationRole
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationRoleComparedefaultRightRoleId: Get an org role to default role comparison
func GetAuthorizationRoleComparedefaultRightRoleId(
	ctx context.Context,
	c *client.Client,
	leftRoleId string,
	rightRoleId string,
) (*DomainOrgRoleDifference, error) {
	path := "/api/v2/authorization/roles/{leftRoleId}/comparedefault/{rightRoleId}"
	path = strings.ReplaceAll(path, "{"+"leftRoleId"+"}", url.PathEscape(fmt.Sprint(leftRoleId)))
	path = strings.ReplaceAll(path, "{"+"rightRoleId"+"}", url.PathEscape(fmt.Sprint(rightRoleId)))

	query := url.Values{}
	var out *DomainOrgRoleDifference
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationRoleSubjectgrants: Get the subjects' granted divisions in the specified role.
func GetAuthorizationRoleSubjectgrants(
	ctx context.Context,
	c *client.Client,
	roleId string,
	pageSize int,
	pageNumber int,
	sortBy string,
	expand []string,
	nextPage string,
	previousPage string,
) (*SubjectDivisionGrantsEntityListing, error) {
	path := "/api/v2/authorization/roles/{roleId}/subjectgrants"
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	var out *SubjectDivisionGrantsEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationRoleUsers: Get a list of the users in a specified role.
func GetAuthorizationRoleUsers(
	ctx context.Context,
	c *client.Client,
	roleId string,
	pageSize int,
	pageNumber int,
) (*UserReferenceEntityListing, error) {
	path := "/api/v2/authorization/roles/{roleId}/users"
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *UserReferenceEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationRoles: Retrieve a list of all roles defined for the organization
func GetAuthorizationRoles(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	expand []string,
	nextPage string,
	previousPage string,
	name string,
	permission []string,
	defaultRoleId []string,
	userCount bool,
	id []string,
) (*OrganizationRoleEntityListing, error) {
	path := "/api/v2/authorization/roles"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range permission {
		if v != "" {
			query.Add("permission", v)
		}
	}
	for _, v := range defaultRoleId {
		if v != "" {
			query.Add("defaultRoleId", v)
		}
	}
	query.Set("userCount", fmt.Sprint(userCount))
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	var out *OrganizationRoleEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationRolesSettings: Get authorization role settings
func GetAuthorizationRolesSettings(
	ctx context.Context,
	c *client.Client,
) (*RoleSettings, error) {
	path := "/api/v2/authorization/roles/settings"

	query := url.Values{}
	var out *RoleSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationSettings: Get authorization settings
func GetAuthorizationSettings(
	ctx context.Context,
	c *client.Client,
) (*AuthorizationSettings, error) {
	path := "/api/v2/authorization/settings"

	query := url.Values{}
	var out *AuthorizationSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationSubject: Returns a listing of roles and permissions for a user.
func GetAuthorizationSubject(
	ctx context.Context,
	c *client.Client,
	subjectId string,
	includeDuplicates bool,
	includeFullRoles bool,
) (*AuthzSubject, error) {
	path := "/api/v2/authorization/subjects/{subjectId}"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	query.Set("includeDuplicates", fmt.Sprint(includeDuplicates))
	query.Set("includeFullRoles", fmt.Sprint(includeFullRoles))
	var out *AuthzSubject
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationSubjectsMe: Returns a listing of roles and permissions for the currently authenticated user.
func GetAuthorizationSubjectsMe(
	ctx context.Context,
	c *client.Client,
	includeDuplicates bool,
	includeFullRoles bool,
) (*AuthzSubject, error) {
	path := "/api/v2/authorization/subjects/me"

	query := url.Values{}
	query.Set("includeDuplicates", fmt.Sprint(includeDuplicates))
	query.Set("includeFullRoles", fmt.Sprint(includeFullRoles))
	var out *AuthzSubject
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAuthorizationSubjectsRolecounts: Get the count of roles granted to a list of subjects
func GetAuthorizationSubjectsRolecounts(
	ctx context.Context,
	c *client.Client,
	id []string,
) (map[string]any, error) {
	path := "/api/v2/authorization/subjects/rolecounts"

	query := url.Values{}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	var out map[string]any
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserRoles: Returns a listing of roles and permissions for a user.
func GetUserRoles(
	ctx context.Context,
	c *client.Client,
	subjectId string,
) (*UserAuthorization, error) {
	path := "/api/v2/users/{subjectId}/roles"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	var out *UserAuthorization
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchAuthorizationRole: Patch Organization Role for needsUpdate Field
func PatchAuthorizationRole(
	ctx context.Context,
	c *client.Client,
	roleId string,
	body *DomainOrganizationRole,
) (*DomainOrganizationRole, error) {
	path := "/api/v2/authorization/roles/{roleId}"
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

	query := url.Values{}
	var out *DomainOrganizationRole
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchAuthorizationSettings: Change authorization settings
func PatchAuthorizationSettings(
	ctx context.Context,
	c *client.Client,
	body *AuthorizationSettings,
) (*AuthorizationSettings, error) {
	path := "/api/v2/authorization/settings"

	query := url.Values{}
	var out *AuthorizationSettings
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAuthorizationCustomattributesItemtype: Add a new default search criteria for an itemType.
func PostAuthorizationCustomattributesItemtype(
	ctx context.Context,
	c *client.Client,
	itemType string,
	body *AuthzDefaultSearchRequest,
) (*AuthzDefaultSearchResponse, error) {
	path := "/api/v2/authorization/customattributes/itemtypes/{itemType}"
	path = strings.ReplaceAll(path, "{"+"itemType"+"}", url.PathEscape(fmt.Sprint(itemType)))

	query := url.Values{}
	var out *AuthzDefaultSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAuthorizationDivisionObject: Assign a list of objects to a division
func PostAuthorizationDivisionObject(
	ctx context.Context,
	c *client.Client,
	divisionId string,
	objectType string,
	body []string,
) error {
	path := "/api/v2/authorization/divisions/{divisionId}/objects/{objectType}"
	path = strings.ReplaceAll(path, "{"+"divisionId"+"}", url.PathEscape(fmt.Sprint(divisionId)))
	path = strings.ReplaceAll(path, "{"+"objectType"+"}", url.PathEscape(fmt.Sprint(objectType)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostAuthorizationDivisionRestore: Recreate a previously deleted division.
func PostAuthorizationDivisionRestore(
	ctx context.Context,
	c *client.Client,
	divisionId string,
	body *AuthzDivision,
) (*AuthzDivision, error) {
	path := "/api/v2/authorization/divisions/{divisionId}/restore"
	path = strings.ReplaceAll(path, "{"+"divisionId"+"}", url.PathEscape(fmt.Sprint(divisionId)))

	query := url.Values{}
	var out *AuthzDivision
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAuthorizationDivisions: Create a division.
func PostAuthorizationDivisions(
	ctx context.Context,
	c *client.Client,
	body *AuthzDivision,
) (*AuthzDivision, error) {
	path := "/api/v2/authorization/divisions"

	query := url.Values{}
	var out *AuthzDivision
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAuthorizationPoliciesTarget: Add an access control policy for a specified resource target and subject
func PostAuthorizationPoliciesTarget(
	ctx context.Context,
	c *client.Client,
	targetName string,
	skipLockoutCheck bool,
	body *AuthorizationPolicy,
) (*AuthorizationPolicy, error) {
	path := "/api/v2/authorization/policies/targets/{targetName}"
	path = strings.ReplaceAll(path, "{"+"targetName"+"}", url.PathEscape(fmt.Sprint(targetName)))

	query := url.Values{}
	query.Set("skipLockoutCheck", fmt.Sprint(skipLockoutCheck))
	var out *AuthorizationPolicy
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAuthorizationPoliciesTargetValidate: Validate the conditions and attributes of an access control policy for a specified resource target
func PostAuthorizationPoliciesTargetValidate(
	ctx context.Context,
	c *client.Client,
	targetName string,
	body *AuthorizationPolicy,
) (*ValidationErrorListing, error) {
	path := "/api/v2/authorization/policies/targets/{targetName}/validate"
	path = strings.ReplaceAll(path, "{"+"targetName"+"}", url.PathEscape(fmt.Sprint(targetName)))

	query := url.Values{}
	var out *ValidationErrorListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAuthorizationPolicySimulate: Simulate a request and evaluate the specified policy ID against the provided values
func PostAuthorizationPolicySimulate(
	ctx context.Context,
	c *client.Client,
	policyId string,
	body *PolicyTestPayload,
) (*PolicyTestResult, error) {
	path := "/api/v2/authorization/policies/{policyId}/simulate"
	path = strings.ReplaceAll(path, "{"+"policyId"+"}", url.PathEscape(fmt.Sprint(policyId)))

	query := url.Values{}
	var out *PolicyTestResult
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAuthorizationRole: Bulk-grant subjects and divisions with an organization role.
func PostAuthorizationRole(
	ctx context.Context,
	c *client.Client,
	roleId string,
	subjectType string,
	body *SubjectDivisions,
) error {
	path := "/api/v2/authorization/roles/{roleId}"
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

	query := url.Values{}
	if subjectType != "" {
		query.Set("subjectType", subjectType)
	}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostAuthorizationRoleComparedefaultRightRoleId: Get an unsaved org role to default role comparison
func PostAuthorizationRoleComparedefaultRightRoleId(
	ctx context.Context,
	c *client.Client,
	leftRoleId string,
	rightRoleId string,
	body *DomainOrganizationRole,
) (*DomainOrgRoleDifference, error) {
	path := "/api/v2/authorization/roles/{leftRoleId}/comparedefault/{rightRoleId}"
	path = strings.ReplaceAll(path, "{"+"leftRoleId"+"}", url.PathEscape(fmt.Sprint(leftRoleId)))
	path = strings.ReplaceAll(path, "{"+"rightRoleId"+"}", url.PathEscape(fmt.Sprint(rightRoleId)))

	query := url.Values{}
	var out *DomainOrgRoleDifference
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAuthorizationRoles: Create an organization role.
func PostAuthorizationRoles(
	ctx context.Context,
	c *client.Client,
	body *DomainOrganizationRoleCreate,
) (*DomainOrganizationRole, error) {
	path := "/api/v2/authorization/roles"

	query := url.Values{}
	var out *DomainOrganizationRole
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAuthorizationRolesDefault: Restores all default roles
func PostAuthorizationRolesDefault(
	ctx context.Context,
	c *client.Client,
	force bool,
) (*OrganizationRoleEntityListing, error) {
	path := "/api/v2/authorization/roles/default"

	query := url.Values{}
	query.Set("force", fmt.Sprint(force))
	var out *OrganizationRoleEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAuthorizationSubjectBulkadd: Bulk-grant roles and divisions to a subject.
func PostAuthorizationSubjectBulkadd(
	ctx context.Context,
	c *client.Client,
	subjectId string,
	subjectType string,
	body *RoleDivisionGrants,
) error {
	path := "/api/v2/authorization/subjects/{subjectId}/bulkadd"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	if subjectType != "" {
		query.Set("subjectType", subjectType)
	}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostAuthorizationSubjectBulkremove: Bulk-remove grants from a subject.
func PostAuthorizationSubjectBulkremove(
	ctx context.Context,
	c *client.Client,
	subjectId string,
	body *RoleDivisionGrants,
) error {
	path := "/api/v2/authorization/subjects/{subjectId}/bulkremove"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostAuthorizationSubjectBulkreplace: Replace subject's roles and divisions with the exact list supplied in the request.
func PostAuthorizationSubjectBulkreplace(
	ctx context.Context,
	c *client.Client,
	subjectId string,
	subjectType string,
	body *RoleDivisionGrants,
) error {
	path := "/api/v2/authorization/subjects/{subjectId}/bulkreplace"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	if subjectType != "" {
		query.Set("subjectType", subjectType)
	}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostAuthorizationSubjectDivisionRole: Make a grant of a role in a division
func PostAuthorizationSubjectDivisionRole(
	ctx context.Context,
	c *client.Client,
	subjectId string,
	divisionId string,
	roleId string,
	subjectType string,
) error {
	path := "/api/v2/authorization/subjects/{subjectId}/divisions/{divisionId}/roles/{roleId}"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))
	path = strings.ReplaceAll(path, "{"+"divisionId"+"}", url.PathEscape(fmt.Sprint(divisionId)))
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

	query := url.Values{}
	if subjectType != "" {
		query.Set("subjectType", subjectType)
	}
	return c.DoJSON(ctx, "POST", path, query, nil, nil)
}

// PostAuthorizationSubjectDivisionsQuery: Gets all divisions for a particular user in an org.
func PostAuthorizationSubjectDivisionsQuery(
	ctx context.Context,
	c *client.Client,
	subjectId string,
	body []string,
) (*DomainUserDivisionsResultListing, error) {
	path := "/api/v2/authorization/subjects/{subjectId}/divisions/query"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	var out *DomainUserDivisionsResultListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutAuthorizationDivision: Update a division.
func PutAuthorizationDivision(
	ctx context.Context,
	c *client.Client,
	divisionId string,
	body *AuthzDivision,
) (*AuthzDivision, error) {
	path := "/api/v2/authorization/divisions/{divisionId}"
	path = strings.ReplaceAll(path, "{"+"divisionId"+"}", url.PathEscape(fmt.Sprint(divisionId)))

	query := url.Values{}
	var out *AuthzDivision
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutAuthorizationPoliciesTarget: Add an access control policy for a specified resource target and subject, overwriting any existing policy
func PutAuthorizationPoliciesTarget(
	ctx context.Context,
	c *client.Client,
	targetName string,
	skipLockoutCheck bool,
	body *AuthorizationPolicy,
) (*AuthorizationPolicy, error) {
	path := "/api/v2/authorization/policies/targets/{targetName}"
	path = strings.ReplaceAll(path, "{"+"targetName"+"}", url.PathEscape(fmt.Sprint(targetName)))

	query := url.Values{}
	query.Set("skipLockoutCheck", fmt.Sprint(skipLockoutCheck))
	var out *AuthorizationPolicy
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutAuthorizationPolicy: Update an access control policy with a given ID
func PutAuthorizationPolicy(
	ctx context.Context,
	c *client.Client,
	policyId string,
	skipLockoutCheck bool,
	body *AuthorizationPolicy,
) (*AuthorizationPolicy, error) {
	path := "/api/v2/authorization/policies/{policyId}"
	path = strings.ReplaceAll(path, "{"+"policyId"+"}", url.PathEscape(fmt.Sprint(policyId)))

	query := url.Values{}
	query.Set("skipLockoutCheck", fmt.Sprint(skipLockoutCheck))
	var out *AuthorizationPolicy
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutAuthorizationRole: Update an organization role.
func PutAuthorizationRole(
	ctx context.Context,
	c *client.Client,
	roleId string,
	body *DomainOrganizationRoleUpdate,
) (*DomainOrganizationRole, error) {
	path := "/api/v2/authorization/roles/{roleId}"
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

	query := url.Values{}
	var out *DomainOrganizationRole
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutAuthorizationRoleUsersAdd: Sets the users for the role
func PutAuthorizationRoleUsersAdd(
	ctx context.Context,
	c *client.Client,
	roleId string,
	body []string,
) ([]string, error) {
	path := "/api/v2/authorization/roles/{roleId}/users/add"
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

	query := url.Values{}
	var out []string
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutAuthorizationRoleUsersRemove: Removes the users from the role
func PutAuthorizationRoleUsersRemove(
	ctx context.Context,
	c *client.Client,
	roleId string,
	body []string,
) ([]string, error) {
	path := "/api/v2/authorization/roles/{roleId}/users/remove"
	path = strings.ReplaceAll(path, "{"+"roleId"+"}", url.PathEscape(fmt.Sprint(roleId)))

	query := url.Values{}
	var out []string
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutAuthorizationRolesDefault: Restore specified default roles
func PutAuthorizationRolesDefault(
	ctx context.Context,
	c *client.Client,
	body []*DomainOrganizationRole,
) (*OrganizationRoleEntityListing, error) {
	path := "/api/v2/authorization/roles/default"

	query := url.Values{}
	var out *OrganizationRoleEntityListing
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutAuthorizationRolesSettings: Change authorization role settings
func PutAuthorizationRolesSettings(
	ctx context.Context,
	c *client.Client,
	body *RoleSettings,
) (*RoleSettings, error) {
	path := "/api/v2/authorization/roles/settings"

	query := url.Values{}
	var out *RoleSettings
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutUserRoles: Sets the user's roles
func PutUserRoles(
	ctx context.Context,
	c *client.Client,
	subjectId string,
	body []string,
) (*UserAuthorization, error) {
	path := "/api/v2/users/{subjectId}/roles"
	path = strings.ReplaceAll(path, "{"+"subjectId"+"}", url.PathEscape(fmt.Sprint(subjectId)))

	query := url.Values{}
	var out *UserAuthorization
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
