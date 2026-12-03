package organizationauthorization

type AddressableEntityRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type AuditQueryResponse struct {
}

type Biography struct {
	Biography string       `json:"biography,omitempty"`
	Education []*Education `json:"education,omitempty"`
	Hobbies   []string     `json:"hobbies,omitempty"`
	Interests []string     `json:"interests,omitempty"`
	Spouse    string       `json:"spouse,omitempty"`
}

type Chat struct {
	JabberId string `json:"jabberId,omitempty"`
}

type ClonedUser struct {
	Id      string           `json:"id,omitempty"`
	Name    string           `json:"name,omitempty"`
	SelfUri string           `json:"selfUri,omitempty"`
	Trustor *DomainEntityRef `json:"trustor,omitempty"`
}

type ClonedUserEntityListing struct {
	Entities []*ClonedUser `json:"entities,omitempty"`
	SelfUri  string        `json:"selfUri,omitempty"`
	Total    int64         `json:"total,omitempty"`
}

type Contact struct {
	Address     string `json:"address,omitempty"`
	CountryCode string `json:"countryCode,omitempty"`
	Display     string `json:"display,omitempty"`
	Extension   string `json:"extension,omitempty"`
	Integration string `json:"integration,omitempty"`
	MediaType   string `json:"mediaType,omitempty"`
	Type        string `json:"type,omitempty"`
}

type Division struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type DomainEntityRef struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type DomainRole struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

type Education struct {
	DateEnd      string `json:"dateEnd,omitempty"`
	DateStart    string `json:"dateStart,omitempty"`
	FieldOfStudy string `json:"fieldOfStudy,omitempty"`
	Notes        string `json:"notes,omitempty"`
	School       string `json:"school,omitempty"`
}

type EmployerInfo struct {
	DateHire     string `json:"dateHire,omitempty"`
	EmployeeId   string `json:"employeeId,omitempty"`
	EmployeeType string `json:"employeeType,omitempty"`
	OfficialName string `json:"officialName,omitempty"`
}

type Facet struct {
	Name string `json:"name,omitempty"`
	Type string `json:"type,omitempty"`
}

type Filter struct {
	Name     string   `json:"name,omitempty"`
	Operator string   `json:"operator,omitempty"`
	Type     string   `json:"type,omitempty"`
	Values   []string `json:"values,omitempty"`
}

type Geolocation struct {
	City      string                `json:"city,omitempty"`
	Country   string                `json:"country,omitempty"`
	Id        string                `json:"id,omitempty"`
	Latitude  float64               `json:"latitude,omitempty"`
	Locations []*LocationDefinition `json:"locations,omitempty"`
	Longitude float64               `json:"longitude,omitempty"`
	Name      string                `json:"name,omitempty"`
	Primary   bool                  `json:"primary,omitempty"`
	Region    string                `json:"region,omitempty"`
	SelfUri   string                `json:"selfUri,omitempty"`
	Type      string                `json:"type,omitempty"`
}

type Group struct {
	Addresses     []*GroupContact `json:"addresses,omitempty"`
	CallsEnabled  bool            `json:"callsEnabled,omitempty"`
	DateModified  string          `json:"dateModified,omitempty"`
	Description   string          `json:"description,omitempty"`
	Email         string          `json:"email,omitempty"`
	Id            string          `json:"id,omitempty"`
	Images        []*Image        `json:"images,omitempty"`
	IncludeOwners bool            `json:"includeOwners,omitempty"`
	MemberCount   int64           `json:"memberCount,omitempty"`
	Name          string          `json:"name,omitempty"`
	Owners        []*User         `json:"owners,omitempty"`
	RolesEnabled  bool            `json:"rolesEnabled,omitempty"`
	RulesVisible  bool            `json:"rulesVisible,omitempty"`
	SelfUri       string          `json:"selfUri,omitempty"`
	State         string          `json:"state,omitempty"`
	Type          string          `json:"type,omitempty"`
	Version       int             `json:"version,omitempty"`
	Visibility    string          `json:"visibility,omitempty"`
}

type GroupContact struct {
	Address   string `json:"address,omitempty"`
	Display   string `json:"display,omitempty"`
	Extension string `json:"extension,omitempty"`
	MediaType string `json:"mediaType,omitempty"`
	Type      string `json:"type,omitempty"`
}

type Image struct {
	ImageUri   string `json:"imageUri,omitempty"`
	Resolution string `json:"resolution,omitempty"`
}

type Location struct {
	Coordinates        map[string]any      `json:"coordinates,omitempty"`
	FloorplanId        string              `json:"floorplanId,omitempty"`
	Id                 string              `json:"id,omitempty"`
	LocationDefinition *LocationDefinition `json:"locationDefinition,omitempty"`
	Notes              string              `json:"notes,omitempty"`
}

type LocationAddress struct {
	City        string `json:"city,omitempty"`
	Country     string `json:"country,omitempty"`
	CountryName string `json:"countryName,omitempty"`
	State       string `json:"state,omitempty"`
	Street1     string `json:"street1,omitempty"`
	Street2     string `json:"street2,omitempty"`
	Zipcode     string `json:"zipcode,omitempty"`
}

type LocationAddressVerificationDetails struct {
	DateFinished string `json:"dateFinished,omitempty"`
	DateStarted  string `json:"dateStarted,omitempty"`
	Service      string `json:"service,omitempty"`
	Status       string `json:"status,omitempty"`
}

type LocationDefinition struct {
	Address                    *LocationAddress                    `json:"address,omitempty"`
	AddressStored              bool                                `json:"addressStored,omitempty"`
	AddressVerificationDetails *LocationAddressVerificationDetails `json:"addressVerificationDetails,omitempty"`
	AddressVerified            bool                                `json:"addressVerified,omitempty"`
	ContactUser                *AddressableEntityRef               `json:"contactUser,omitempty"`
	EmergencyNumber            *LocationEmergencyNumber            `json:"emergencyNumber,omitempty"`
	FloorplanImage             []*LocationImage                    `json:"floorplanImage,omitempty"`
	Id                         string                              `json:"id,omitempty"`
	Images                     string                              `json:"images,omitempty"`
	Name                       string                              `json:"name,omitempty"`
	Notes                      string                              `json:"notes,omitempty"`
	Path                       []string                            `json:"path,omitempty"`
	ProfileImage               []*LocationImage                    `json:"profileImage,omitempty"`
	SelfUri                    string                              `json:"selfUri,omitempty"`
	State                      string                              `json:"state,omitempty"`
	Version                    int                                 `json:"version,omitempty"`
}

type LocationEmergencyNumber struct {
	E164   string `json:"e164,omitempty"`
	Number string `json:"number,omitempty"`
	Type   string `json:"type,omitempty"`
}

type LocationImage struct {
	ImageUri   string `json:"imageUri,omitempty"`
	Resolution string `json:"resolution,omitempty"`
}

type MediaSummary struct {
	ContactCenter *MediaSummaryDetail `json:"contactCenter,omitempty"`
	Enterprise    *MediaSummaryDetail `json:"enterprise,omitempty"`
}

type MediaSummaryDetail struct {
	Active int `json:"active,omitempty"`
	Acw    int `json:"acw,omitempty"`
}

type OAuthLastTokenIssued struct {
	DateIssued string `json:"dateIssued,omitempty"`
}

type OrgUser struct {
	AcdAutoAnswer       bool                     `json:"acdAutoAnswer,omitempty"`
	Addresses           []*Contact               `json:"addresses,omitempty"`
	Authorization       *UserAuthorization       `json:"authorization,omitempty"`
	Biography           *Biography               `json:"biography,omitempty"`
	Certifications      []string                 `json:"certifications,omitempty"`
	Chat                *Chat                    `json:"chat,omitempty"`
	ConversationSummary *UserConversationSummary `json:"conversationSummary,omitempty"`
	DateLastLogin       string                   `json:"dateLastLogin,omitempty"`
	DateWelcomeSent     string                   `json:"dateWelcomeSent,omitempty"`
	Department          string                   `json:"department,omitempty"`
	Division            *Division                `json:"division,omitempty"`
	Email               string                   `json:"email,omitempty"`
	EmployerInfo        *EmployerInfo            `json:"employerInfo,omitempty"`
	Geolocation         *Geolocation             `json:"geolocation,omitempty"`
	Groups              []*Group                 `json:"groups,omitempty"`
	Id                  string                   `json:"id,omitempty"`
	Images              []*Image                 `json:"images,omitempty"`
	IntegrationPresence *UserPresence            `json:"integrationPresence,omitempty"`
	LanguagePreference  string                   `json:"languagePreference,omitempty"`
	Languages           []*UserRoutingLanguage   `json:"languages,omitempty"`
	LastTokenIssued     *OAuthLastTokenIssued    `json:"lastTokenIssued,omitempty"`
	Locations           []*Location              `json:"locations,omitempty"`
	Manager             *User                    `json:"manager,omitempty"`
	Name                string                   `json:"name,omitempty"`
	Organization        *Organization            `json:"organization,omitempty"`
	OutOfOffice         *OutOfOffice             `json:"outOfOffice,omitempty"`
	PreferredName       string                   `json:"preferredName,omitempty"`
	Presence            *UserPresence            `json:"presence,omitempty"`
	PrimaryContactInfo  []*Contact               `json:"primaryContactInfo,omitempty"`
	ProfileSkills       []string                 `json:"profileSkills,omitempty"`
	RoutingStatus       *RoutingStatus           `json:"routingStatus,omitempty"`
	Skills              []*UserRoutingSkill      `json:"skills,omitempty"`
	State               string                   `json:"state,omitempty"`
	Station             *UserStations            `json:"station,omitempty"`
	Team                *Team                    `json:"team,omitempty"`
	Title               string                   `json:"title,omitempty"`
	Username            string                   `json:"username,omitempty"`
	Version             int                      `json:"version,omitempty"`
	WorkPlanBidRanks    *WorkPlanBidRanks        `json:"workPlanBidRanks,omitempty"`
}

type Organization struct {
	DefaultCountryCode string         `json:"defaultCountryCode,omitempty"`
	DefaultLanguage    string         `json:"defaultLanguage,omitempty"`
	DefaultSiteId      string         `json:"defaultSiteId,omitempty"`
	Domain             string         `json:"domain,omitempty"`
	Features           map[string]any `json:"features,omitempty"`
	Id                 string         `json:"id,omitempty"`
	Name               string         `json:"name,omitempty"`
	ProductPlatform    string         `json:"productPlatform,omitempty"`
	SelfUri            string         `json:"selfUri,omitempty"`
	State              string         `json:"state,omitempty"`
	SupportURI         string         `json:"supportURI,omitempty"`
	ThirdPartyOrgName  string         `json:"thirdPartyOrgName,omitempty"`
	ThirdPartyURI      string         `json:"thirdPartyURI,omitempty"`
	Version            int            `json:"version,omitempty"`
	VoicemailEnabled   bool           `json:"voicemailEnabled,omitempty"`
}

type OutOfOffice struct {
	Active     bool   `json:"active,omitempty"`
	EndDate    string `json:"endDate,omitempty"`
	Id         string `json:"id,omitempty"`
	Indefinite bool   `json:"indefinite,omitempty"`
	Name       string `json:"name,omitempty"`
	SelfUri    string `json:"selfUri,omitempty"`
	StartDate  string `json:"startDate,omitempty"`
	User       *User  `json:"user,omitempty"`
}

type PresenceDefinition struct {
	Id             string `json:"id,omitempty"`
	SelfUri        string `json:"selfUri,omitempty"`
	SystemPresence string `json:"systemPresence,omitempty"`
}

type ResourceConditionNode struct {
	Conjunction  string                    `json:"conjunction,omitempty"`
	Operands     []*ResourceConditionValue `json:"operands,omitempty"`
	Operator     string                    `json:"operator,omitempty"`
	Terms        []*ResourceConditionNode  `json:"terms,omitempty"`
	VariableName string                    `json:"variableName,omitempty"`
}

type ResourceConditionValue struct {
	Type  string `json:"type,omitempty"`
	Value string `json:"value,omitempty"`
}

type ResourcePermissionPolicy struct {
	ActionSet             []string               `json:"actionSet,omitempty"`
	ActionSetKey          string                 `json:"actionSetKey,omitempty"`
	AllowConditions       bool                   `json:"allowConditions,omitempty"`
	Domain                string                 `json:"domain,omitempty"`
	EntityName            string                 `json:"entityName,omitempty"`
	Id                    string                 `json:"id,omitempty"`
	NamedResources        []string               `json:"namedResources,omitempty"`
	PolicyDescription     string                 `json:"policyDescription,omitempty"`
	PolicyName            string                 `json:"policyName,omitempty"`
	ResourceCondition     string                 `json:"resourceCondition,omitempty"`
	ResourceConditionNode *ResourceConditionNode `json:"resourceConditionNode,omitempty"`
}

type RoleDivisionGrants struct {
	Grants []*RoleDivisionPair `json:"grants,omitempty"`
}

type RoleDivisionPair struct {
	DivisionId string `json:"divisionId,omitempty"`
	RoleId     string `json:"roleId,omitempty"`
}

type RoutingStatus struct {
	StartTime string `json:"startTime,omitempty"`
	Status    string `json:"status,omitempty"`
	UserId    string `json:"userId,omitempty"`
}

type Team struct {
	DateCreated  string            `json:"dateCreated,omitempty"`
	DateModified string            `json:"dateModified,omitempty"`
	Description  string            `json:"description,omitempty"`
	Division     *WritableDivision `json:"division,omitempty"`
	Id           string            `json:"id,omitempty"`
	MemberCount  int64             `json:"memberCount,omitempty"`
	Name         string            `json:"name,omitempty"`
	SelfUri      string            `json:"selfUri,omitempty"`
}

type TrustCreate struct {
	DateExpired string               `json:"dateExpired,omitempty"`
	Enabled     bool                 `json:"enabled,omitempty"`
	Groups      []*TrustMemberCreate `json:"groups,omitempty"`
	PairingId   string               `json:"pairingId,omitempty"`
	Users       []*TrustMemberCreate `json:"users,omitempty"`
}

type TrustEntityListing struct {
	Entities    []*Trustee `json:"entities,omitempty"`
	FirstUri    string     `json:"firstUri,omitempty"`
	LastUri     string     `json:"lastUri,omitempty"`
	NextUri     string     `json:"nextUri,omitempty"`
	PageCount   int        `json:"pageCount,omitempty"`
	PageNumber  int        `json:"pageNumber,omitempty"`
	PageSize    int        `json:"pageSize,omitempty"`
	PreviousUri string     `json:"previousUri,omitempty"`
	SelfUri     string     `json:"selfUri,omitempty"`
	Total       int64      `json:"total,omitempty"`
}

type TrustGroup struct {
	Addresses     []*GroupContact `json:"addresses,omitempty"`
	CallsEnabled  bool            `json:"callsEnabled,omitempty"`
	CreatedBy     *OrgUser        `json:"createdBy,omitempty"`
	DateCreated   string          `json:"dateCreated,omitempty"`
	DateModified  string          `json:"dateModified,omitempty"`
	Description   string          `json:"description,omitempty"`
	Email         string          `json:"email,omitempty"`
	Id            string          `json:"id,omitempty"`
	Images        []*Image        `json:"images,omitempty"`
	IncludeOwners bool            `json:"includeOwners,omitempty"`
	MemberCount   int64           `json:"memberCount,omitempty"`
	Name          string          `json:"name,omitempty"`
	Owners        []*User         `json:"owners,omitempty"`
	RolesEnabled  bool            `json:"rolesEnabled,omitempty"`
	RulesVisible  bool            `json:"rulesVisible,omitempty"`
	State         string          `json:"state,omitempty"`
	Type          string          `json:"type,omitempty"`
	Version       int             `json:"version,omitempty"`
	Visibility    string          `json:"visibility,omitempty"`
}

type TrustGroupEntityListing struct {
	Entities    []*TrustGroup `json:"entities,omitempty"`
	FirstUri    string        `json:"firstUri,omitempty"`
	LastUri     string        `json:"lastUri,omitempty"`
	NextUri     string        `json:"nextUri,omitempty"`
	PageCount   int           `json:"pageCount,omitempty"`
	PageNumber  int           `json:"pageNumber,omitempty"`
	PageSize    int           `json:"pageSize,omitempty"`
	PreviousUri string        `json:"previousUri,omitempty"`
	SelfUri     string        `json:"selfUri,omitempty"`
	Total       int64         `json:"total,omitempty"`
}

type TrustMemberCreate struct {
	Id            string              `json:"id,omitempty"`
	RoleDivisions *RoleDivisionGrants `json:"roleDivisions,omitempty"`
	RoleIds       []string            `json:"roleIds,omitempty"`
}

type TrustRequest struct {
	CreatedBy   *OrgUser      `json:"createdBy,omitempty"`
	DateCreated string        `json:"dateCreated,omitempty"`
	Groups      []*TrustGroup `json:"groups,omitempty"`
	Id          string        `json:"id,omitempty"`
	SelfUri     string        `json:"selfUri,omitempty"`
	Trustee     *Organization `json:"trustee,omitempty"`
	Users       []*OrgUser    `json:"users,omitempty"`
}

type TrustRequestCreate struct {
	GroupIds []string `json:"groupIds,omitempty"`
	UserIds  []string `json:"userIds,omitempty"`
}

type TrustUpdate struct {
	DateExpired string `json:"dateExpired,omitempty"`
	Enabled     bool   `json:"enabled,omitempty"`
}

type TrustUser struct {
	AcdAutoAnswer       bool                     `json:"acdAutoAnswer,omitempty"`
	Addresses           []*Contact               `json:"addresses,omitempty"`
	Authorization       *UserAuthorization       `json:"authorization,omitempty"`
	Biography           *Biography               `json:"biography,omitempty"`
	Certifications      []string                 `json:"certifications,omitempty"`
	Chat                *Chat                    `json:"chat,omitempty"`
	ConversationSummary *UserConversationSummary `json:"conversationSummary,omitempty"`
	DateLastLogin       string                   `json:"dateLastLogin,omitempty"`
	DateWelcomeSent     string                   `json:"dateWelcomeSent,omitempty"`
	Department          string                   `json:"department,omitempty"`
	Division            *Division                `json:"division,omitempty"`
	Email               string                   `json:"email,omitempty"`
	EmployerInfo        *EmployerInfo            `json:"employerInfo,omitempty"`
	Geolocation         *Geolocation             `json:"geolocation,omitempty"`
	Groups              []*Group                 `json:"groups,omitempty"`
	Id                  string                   `json:"id,omitempty"`
	Images              []*Image                 `json:"images,omitempty"`
	IntegrationPresence *UserPresence            `json:"integrationPresence,omitempty"`
	LanguagePreference  string                   `json:"languagePreference,omitempty"`
	Languages           []*UserRoutingLanguage   `json:"languages,omitempty"`
	LastTokenIssued     *OAuthLastTokenIssued    `json:"lastTokenIssued,omitempty"`
	Locations           []*Location              `json:"locations,omitempty"`
	Manager             *User                    `json:"manager,omitempty"`
	Name                string                   `json:"name,omitempty"`
	OutOfOffice         *OutOfOffice             `json:"outOfOffice,omitempty"`
	PreferredName       string                   `json:"preferredName,omitempty"`
	Presence            *UserPresence            `json:"presence,omitempty"`
	PrimaryContactInfo  []*Contact               `json:"primaryContactInfo,omitempty"`
	ProfileSkills       []string                 `json:"profileSkills,omitempty"`
	RoutingStatus       *RoutingStatus           `json:"routingStatus,omitempty"`
	Skills              []*UserRoutingSkill      `json:"skills,omitempty"`
	State               string                   `json:"state,omitempty"`
	Station             *UserStations            `json:"station,omitempty"`
	Team                *Team                    `json:"team,omitempty"`
	Title               string                   `json:"title,omitempty"`
	TrustUserDetails    *TrustUserDetails        `json:"trustUserDetails,omitempty"`
	Username            string                   `json:"username,omitempty"`
	Version             int                      `json:"version,omitempty"`
	WorkPlanBidRanks    *WorkPlanBidRanks        `json:"workPlanBidRanks,omitempty"`
}

type TrustUserDetails struct {
	CreatedBy   *OrgUser `json:"createdBy,omitempty"`
	DateCreated string   `json:"dateCreated,omitempty"`
}

type TrustUserEntityListing struct {
	Entities    []*TrustUser `json:"entities,omitempty"`
	FirstUri    string       `json:"firstUri,omitempty"`
	LastUri     string       `json:"lastUri,omitempty"`
	NextUri     string       `json:"nextUri,omitempty"`
	PageCount   int          `json:"pageCount,omitempty"`
	PageNumber  int          `json:"pageNumber,omitempty"`
	PageSize    int          `json:"pageSize,omitempty"`
	PreviousUri string       `json:"previousUri,omitempty"`
	SelfUri     string       `json:"selfUri,omitempty"`
	Total       int64        `json:"total,omitempty"`
}

type Trustee struct {
	CreatedBy       *OrgUser      `json:"createdBy,omitempty"`
	DateCreated     string        `json:"dateCreated,omitempty"`
	DateExpired     string        `json:"dateExpired,omitempty"`
	Enabled         bool          `json:"enabled,omitempty"`
	HasFullAccess   bool          `json:"hasFullAccess,omitempty"`
	Id              string        `json:"id,omitempty"`
	IsTrustedUser   bool          `json:"isTrustedUser,omitempty"`
	Organization    *Organization `json:"organization,omitempty"`
	SelfUri         string        `json:"selfUri,omitempty"`
	UsesDefaultRole bool          `json:"usesDefaultRole,omitempty"`
}

type TrusteeAuditQueryRequest struct {
	EndDate                string    `json:"endDate,omitempty"`
	Facets                 []*Facet  `json:"facets,omitempty"`
	Filters                []*Filter `json:"filters,omitempty"`
	QueryPhrase            string    `json:"queryPhrase,omitempty"`
	StartDate              string    `json:"startDate,omitempty"`
	TrusteeOrganizationIds []string  `json:"trusteeOrganizationIds,omitempty"`
	TrusteeUserIds         []string  `json:"trusteeUserIds,omitempty"`
}

type TrusteeAuthorization struct {
	Permissions []string `json:"permissions,omitempty"`
}

type TrusteeReferenceList struct {
	Entities []*AddressableEntityRef `json:"entities,omitempty"`
}

type Trustor struct {
	Authorization *TrusteeAuthorization `json:"authorization,omitempty"`
	CreatedBy     *OrgUser              `json:"createdBy,omitempty"`
	DateCreated   string                `json:"dateCreated,omitempty"`
	Enabled       bool                  `json:"enabled,omitempty"`
	Id            string                `json:"id,omitempty"`
	Organization  *Organization         `json:"organization,omitempty"`
	SelfUri       string                `json:"selfUri,omitempty"`
}

type TrustorAuditQueryRequest struct {
	EndDate               string    `json:"endDate,omitempty"`
	Facets                []*Facet  `json:"facets,omitempty"`
	Filters               []*Filter `json:"filters,omitempty"`
	QueryPhrase           string    `json:"queryPhrase,omitempty"`
	StartDate             string    `json:"startDate,omitempty"`
	TrusteeUserIds        []string  `json:"trusteeUserIds,omitempty"`
	TrustorOrganizationId string    `json:"trustorOrganizationId,omitempty"`
}

type TrustorEntityListing struct {
	Entities    []*Trustor `json:"entities,omitempty"`
	FirstUri    string     `json:"firstUri,omitempty"`
	LastUri     string     `json:"lastUri,omitempty"`
	NextUri     string     `json:"nextUri,omitempty"`
	PageCount   int        `json:"pageCount,omitempty"`
	PageNumber  int        `json:"pageNumber,omitempty"`
	PageSize    int        `json:"pageSize,omitempty"`
	PreviousUri string     `json:"previousUri,omitempty"`
	SelfUri     string     `json:"selfUri,omitempty"`
	Total       int64      `json:"total,omitempty"`
}

type User struct {
	AcdAutoAnswer       bool                     `json:"acdAutoAnswer,omitempty"`
	Addresses           []*Contact               `json:"addresses,omitempty"`
	Authorization       *UserAuthorization       `json:"authorization,omitempty"`
	Biography           *Biography               `json:"biography,omitempty"`
	Certifications      []string                 `json:"certifications,omitempty"`
	Chat                *Chat                    `json:"chat,omitempty"`
	ConversationSummary *UserConversationSummary `json:"conversationSummary,omitempty"`
	DateLastLogin       string                   `json:"dateLastLogin,omitempty"`
	DateWelcomeSent     string                   `json:"dateWelcomeSent,omitempty"`
	Department          string                   `json:"department,omitempty"`
	Division            *Division                `json:"division,omitempty"`
	Email               string                   `json:"email,omitempty"`
	EmployerInfo        *EmployerInfo            `json:"employerInfo,omitempty"`
	Geolocation         *Geolocation             `json:"geolocation,omitempty"`
	Groups              []*Group                 `json:"groups,omitempty"`
	Id                  string                   `json:"id,omitempty"`
	Images              []*Image                 `json:"images,omitempty"`
	IntegrationPresence *UserPresence            `json:"integrationPresence,omitempty"`
	LanguagePreference  string                   `json:"languagePreference,omitempty"`
	Languages           []*UserRoutingLanguage   `json:"languages,omitempty"`
	LastTokenIssued     *OAuthLastTokenIssued    `json:"lastTokenIssued,omitempty"`
	Locations           []*Location              `json:"locations,omitempty"`
	Manager             *User                    `json:"manager,omitempty"`
	Name                string                   `json:"name,omitempty"`
	OutOfOffice         *OutOfOffice             `json:"outOfOffice,omitempty"`
	PreferredName       string                   `json:"preferredName,omitempty"`
	Presence            *UserPresence            `json:"presence,omitempty"`
	PrimaryContactInfo  []*Contact               `json:"primaryContactInfo,omitempty"`
	ProfileSkills       []string                 `json:"profileSkills,omitempty"`
	RoutingStatus       *RoutingStatus           `json:"routingStatus,omitempty"`
	SelfUri             string                   `json:"selfUri,omitempty"`
	Skills              []*UserRoutingSkill      `json:"skills,omitempty"`
	State               string                   `json:"state,omitempty"`
	Station             *UserStations            `json:"station,omitempty"`
	Team                *Team                    `json:"team,omitempty"`
	Title               string                   `json:"title,omitempty"`
	Username            string                   `json:"username,omitempty"`
	Version             int                      `json:"version,omitempty"`
	WorkPlanBidRanks    *WorkPlanBidRanks        `json:"workPlanBidRanks,omitempty"`
}

type UserAuthorization struct {
	PermissionPolicies []*ResourcePermissionPolicy `json:"permissionPolicies,omitempty"`
	Permissions        []string                    `json:"permissions,omitempty"`
	Roles              []*DomainRole               `json:"roles,omitempty"`
	UnusedRoles        []*DomainRole               `json:"unusedRoles,omitempty"`
}

type UserConversationSummary struct {
	Call             *MediaSummary `json:"call,omitempty"`
	Callback         *MediaSummary `json:"callback,omitempty"`
	Chat             *MediaSummary `json:"chat,omitempty"`
	Email            *MediaSummary `json:"email,omitempty"`
	Message          *MediaSummary `json:"message,omitempty"`
	SocialExpression *MediaSummary `json:"socialExpression,omitempty"`
	UserId           string        `json:"userId,omitempty"`
	Video            *MediaSummary `json:"video,omitempty"`
}

type UserPresence struct {
	FuturePresenceDefinition *PresenceDefinition `json:"futurePresenceDefinition,omitempty"`
	Id                       string              `json:"id,omitempty"`
	Message                  string              `json:"message,omitempty"`
	ModifiedDate             string              `json:"modifiedDate,omitempty"`
	Name                     string              `json:"name,omitempty"`
	PresenceDefinition       *PresenceDefinition `json:"presenceDefinition,omitempty"`
	Primary                  bool                `json:"primary,omitempty"`
	SelfUri                  string              `json:"selfUri,omitempty"`
	Source                   string              `json:"source,omitempty"`
	SourceId                 string              `json:"sourceId,omitempty"`
}

type UserRoutingLanguage struct {
	Id          string  `json:"id,omitempty"`
	LanguageUri string  `json:"languageUri,omitempty"`
	Name        string  `json:"name,omitempty"`
	Proficiency float64 `json:"proficiency,omitempty"`
	SelfUri     string  `json:"selfUri,omitempty"`
	State       string  `json:"state,omitempty"`
}

type UserRoutingSkill struct {
	Id          string  `json:"id,omitempty"`
	Name        string  `json:"name,omitempty"`
	Proficiency float64 `json:"proficiency,omitempty"`
	SelfUri     string  `json:"selfUri,omitempty"`
	SkillUri    string  `json:"skillUri,omitempty"`
	State       string  `json:"state,omitempty"`
}

type UserStation struct {
	AssociatedDate        string         `json:"associatedDate,omitempty"`
	AssociatedUser        *User          `json:"associatedUser,omitempty"`
	DefaultUser           *User          `json:"defaultUser,omitempty"`
	Id                    string         `json:"id,omitempty"`
	Name                  string         `json:"name,omitempty"`
	ProviderInfo          map[string]any `json:"providerInfo,omitempty"`
	Type                  string         `json:"type,omitempty"`
	WebRtcCallAppearances int            `json:"webRtcCallAppearances,omitempty"`
}

type UserStations struct {
	AssociatedStation     *UserStation `json:"associatedStation,omitempty"`
	DefaultStation        *UserStation `json:"defaultStation,omitempty"`
	EffectiveStation      *UserStation `json:"effectiveStation,omitempty"`
	LastAssociatedStation *UserStation `json:"lastAssociatedStation,omitempty"`
}

type WorkPlanBidRanks struct {
	BiddingTieBreaker          string `json:"biddingTieBreaker,omitempty"`
	Id                         string `json:"id,omitempty"`
	SelfUri                    string `json:"selfUri,omitempty"`
	WorkPlanBiddingPerformance int    `json:"workPlanBiddingPerformance,omitempty"`
}

type WritableDivision struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}
