package scim

type Empty struct {
}

type JsonNode struct {
}

type Manager struct {
	Ref   string `json:"$ref,omitempty"`
	Value string `json:"value,omitempty"`
}

type ScimConfigResourceType struct {
	Description      string                                   `json:"description,omitempty"`
	Endpoint         string                                   `json:"endpoint,omitempty"`
	Id               string                                   `json:"id,omitempty"`
	Meta             *ScimMetadata                            `json:"meta,omitempty"`
	Name             string                                   `json:"name,omitempty"`
	Schema           string                                   `json:"schema,omitempty"`
	SchemaExtensions []*ScimConfigResourceTypeSchemaExtension `json:"schemaExtensions,omitempty"`
	Schemas          []string                                 `json:"schemas,omitempty"`
}

type ScimConfigResourceTypeSchemaExtension struct {
	Required bool   `json:"required,omitempty"`
	Schema   string `json:"schema,omitempty"`
}

type ScimConfigResourceTypesListResponse struct {
	ItemsPerPage int64                     `json:"itemsPerPage,omitempty"`
	Resources    []*ScimConfigResourceType `json:"Resources,omitempty"`
	Schemas      []string                  `json:"schemas,omitempty"`
	StartIndex   int64                     `json:"startIndex,omitempty"`
	TotalResults int64                     `json:"totalResults,omitempty"`
}

type ScimEmail struct {
	Primary bool   `json:"primary,omitempty"`
	Type    string `json:"type,omitempty"`
	Value   string `json:"value,omitempty"`
}

type ScimGenesysUserExternalId struct {
	Authority string `json:"authority,omitempty"`
	Value     string `json:"value,omitempty"`
}

type ScimGroupListResponse struct {
	ItemsPerPage int64          `json:"itemsPerPage,omitempty"`
	Resources    []*ScimV2Group `json:"Resources,omitempty"`
	Schemas      []string       `json:"schemas,omitempty"`
	StartIndex   int64          `json:"startIndex,omitempty"`
	TotalResults int64          `json:"totalResults,omitempty"`
}

type ScimMetadata struct {
	LastModified string `json:"lastModified,omitempty"`
	Location     string `json:"location,omitempty"`
	ResourceType string `json:"resourceType,omitempty"`
	Version      string `json:"version,omitempty"`
}

type ScimPhoneNumber struct {
	Primary bool   `json:"primary,omitempty"`
	Type    string `json:"type,omitempty"`
	Value   string `json:"value,omitempty"`
}

type ScimServiceProviderConfig struct {
	AuthenticationSchemes []*ScimServiceProviderConfigAuthenticationScheme `json:"authenticationSchemes,omitempty"`
	Bulk                  *ScimServiceProviderConfigBulkFeature            `json:"bulk,omitempty"`
	ChangePassword        *ScimServiceProviderConfigSimpleFeature          `json:"changePassword,omitempty"`
	DocumentationUri      string                                           `json:"documentationUri,omitempty"`
	Etag                  *ScimServiceProviderConfigSimpleFeature          `json:"etag,omitempty"`
	Filter                *ScimServiceProviderConfigFilterFeature          `json:"filter,omitempty"`
	Meta                  *ScimMetadata                                    `json:"meta,omitempty"`
	Patch                 *ScimServiceProviderConfigSimpleFeature          `json:"patch,omitempty"`
	Schemas               []string                                         `json:"schemas,omitempty"`
	Sort                  *ScimServiceProviderConfigSimpleFeature          `json:"sort,omitempty"`
}

type ScimServiceProviderConfigAuthenticationScheme struct {
	Description      string `json:"description,omitempty"`
	DocumentationUri string `json:"documentationUri,omitempty"`
	Name             string `json:"name,omitempty"`
	Primary          bool   `json:"primary,omitempty"`
	SpecUri          string `json:"specUri,omitempty"`
	Type             string `json:"type,omitempty"`
}

type ScimServiceProviderConfigBulkFeature struct {
	MaxOperations  int  `json:"maxOperations,omitempty"`
	MaxPayloadSize int  `json:"maxPayloadSize,omitempty"`
	Supported      bool `json:"supported,omitempty"`
}

type ScimServiceProviderConfigFilterFeature struct {
	MaxResults int  `json:"maxResults,omitempty"`
	Supported  bool `json:"supported,omitempty"`
}

type ScimServiceProviderConfigSimpleFeature struct {
	Supported bool `json:"supported,omitempty"`
}

type ScimUserExtensions struct {
	ExternalIds      []*ScimGenesysUserExternalId `json:"externalIds,omitempty"`
	RoutingLanguages []*ScimUserRoutingLanguage   `json:"routingLanguages,omitempty"`
	RoutingSkills    []*ScimUserRoutingSkill      `json:"routingSkills,omitempty"`
}

type ScimUserListResponse struct {
	ItemsPerPage int64         `json:"itemsPerPage,omitempty"`
	Resources    []*ScimV2User `json:"Resources,omitempty"`
	Schemas      []string      `json:"schemas,omitempty"`
	StartIndex   int64         `json:"startIndex,omitempty"`
	TotalResults int64         `json:"totalResults,omitempty"`
}

type ScimUserRole struct {
	Value string `json:"value,omitempty"`
}

type ScimUserRoutingLanguage struct {
	Name        string  `json:"name,omitempty"`
	Proficiency float64 `json:"proficiency,omitempty"`
}

type ScimUserRoutingSkill struct {
	Name        string  `json:"name,omitempty"`
	Proficiency float64 `json:"proficiency,omitempty"`
}

type ScimV2CreateUser struct {
	Active                                                  bool                    `json:"active,omitempty"`
	DisplayName                                             string                  `json:"displayName,omitempty"`
	Emails                                                  []*ScimEmail            `json:"emails,omitempty"`
	ExternalId                                              string                  `json:"externalId,omitempty"`
	Groups                                                  []*ScimV2GroupReference `json:"groups,omitempty"`
	Password                                                string                  `json:"password,omitempty"`
	PhoneNumbers                                            []*ScimPhoneNumber      `json:"phoneNumbers,omitempty"`
	Roles                                                   []*ScimUserRole         `json:"roles,omitempty"`
	Schemas                                                 []string                `json:"schemas,omitempty"`
	Title                                                   string                  `json:"title,omitempty"`
	UrnIetfParamsScimSchemasExtensionEnterprise20User       *ScimV2EnterpriseUser   `json:"urn:ietf:params:scim:schemas:extension:enterprise:2.0:User,omitempty"`
	UrnIetfParamsScimSchemasExtensionGenesysPurecloud20User *ScimUserExtensions     `json:"urn:ietf:params:scim:schemas:extension:genesys:purecloud:2.0:User,omitempty"`
	UserName                                                string                  `json:"userName,omitempty"`
}

type ScimV2EnterpriseUser struct {
	DateHire       string   `json:"dateHire,omitempty"`
	Department     string   `json:"department,omitempty"`
	Division       string   `json:"division,omitempty"`
	EmployeeNumber string   `json:"employeeNumber,omitempty"`
	Manager        *Manager `json:"manager,omitempty"`
}

type ScimV2Group struct {
	DisplayName string                   `json:"displayName,omitempty"`
	ExternalId  string                   `json:"externalId,omitempty"`
	Id          string                   `json:"id,omitempty"`
	Members     []*ScimV2MemberReference `json:"members,omitempty"`
	Meta        *ScimMetadata            `json:"meta,omitempty"`
	Schemas     []string                 `json:"schemas,omitempty"`
}

type ScimV2GroupReference struct {
	Ref   string `json:"$ref,omitempty"`
	Type  string `json:"type,omitempty"`
	Value string `json:"value,omitempty"`
}

type ScimV2MemberReference struct {
	Ref   string `json:"$ref,omitempty"`
	Type  string `json:"type,omitempty"`
	Value string `json:"value,omitempty"`
}

type ScimV2PatchOperation struct {
	Op    string    `json:"op,omitempty"`
	Path  string    `json:"path,omitempty"`
	Value *JsonNode `json:"value,omitempty"`
}

type ScimV2PatchRequest struct {
	Operations []*ScimV2PatchOperation `json:"Operations,omitempty"`
	Schemas    []string                `json:"schemas,omitempty"`
}

type ScimV2SchemaAttribute struct {
	CanonicalValues []string                 `json:"canonicalValues,omitempty"`
	CaseExact       bool                     `json:"caseExact,omitempty"`
	Description     string                   `json:"description,omitempty"`
	MultiValued     bool                     `json:"multiValued,omitempty"`
	Mutability      string                   `json:"mutability,omitempty"`
	Name            string                   `json:"name,omitempty"`
	ReferenceTypes  []string                 `json:"referenceTypes,omitempty"`
	Required        bool                     `json:"required,omitempty"`
	Returned        string                   `json:"returned,omitempty"`
	SubAttributes   []*ScimV2SchemaAttribute `json:"subAttributes,omitempty"`
	Type            string                   `json:"type,omitempty"`
	Uniqueness      string                   `json:"uniqueness,omitempty"`
}

type ScimV2SchemaDefinition struct {
	Attributes  []*ScimV2SchemaAttribute `json:"attributes,omitempty"`
	Description string                   `json:"description,omitempty"`
	Id          string                   `json:"id,omitempty"`
	Meta        *ScimMetadata            `json:"meta,omitempty"`
	Name        string                   `json:"name,omitempty"`
}

type ScimV2SchemaListResponse struct {
	ItemsPerPage int64                     `json:"itemsPerPage,omitempty"`
	Resources    []*ScimV2SchemaDefinition `json:"Resources,omitempty"`
	Schemas      []string                  `json:"schemas,omitempty"`
	StartIndex   int64                     `json:"startIndex,omitempty"`
	TotalResults int64                     `json:"totalResults,omitempty"`
}

type ScimV2User struct {
	Active                                                  bool                    `json:"active,omitempty"`
	DisplayName                                             string                  `json:"displayName,omitempty"`
	Emails                                                  []*ScimEmail            `json:"emails,omitempty"`
	ExternalId                                              string                  `json:"externalId,omitempty"`
	Groups                                                  []*ScimV2GroupReference `json:"groups,omitempty"`
	Id                                                      string                  `json:"id,omitempty"`
	Meta                                                    *ScimMetadata           `json:"meta,omitempty"`
	Password                                                string                  `json:"password,omitempty"`
	PhoneNumbers                                            []*ScimPhoneNumber      `json:"phoneNumbers,omitempty"`
	Roles                                                   []*ScimUserRole         `json:"roles,omitempty"`
	Schemas                                                 []string                `json:"schemas,omitempty"`
	Title                                                   string                  `json:"title,omitempty"`
	UrnIetfParamsScimSchemasExtensionEnterprise20User       *ScimV2EnterpriseUser   `json:"urn:ietf:params:scim:schemas:extension:enterprise:2.0:User,omitempty"`
	UrnIetfParamsScimSchemasExtensionGenesysPurecloud20User *ScimUserExtensions     `json:"urn:ietf:params:scim:schemas:extension:genesys:purecloud:2.0:User,omitempty"`
	UserName                                                string                  `json:"userName,omitempty"`
}
