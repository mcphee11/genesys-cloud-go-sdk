package authorization

type Actions struct {
	SkillsToRemove []*SkillsToRemove `json:"skillsToRemove,omitempty"`
}

type AcwSettings struct {
	TimeoutMs    *int    `json:"timeoutMs,omitempty"`
	WrapupPrompt *string `json:"wrapupPrompt,omitempty"`
}

type AddressableEntityRef struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type AgentOwnedRouting struct {
	EnableAgentOwnedCallbacks  *bool `json:"enableAgentOwnedCallbacks,omitempty"`
	MaxOwnedCallbackDelayHours *int  `json:"maxOwnedCallbackDelayHours,omitempty"`
	MaxOwnedCallbackHours      *int  `json:"maxOwnedCallbackHours,omitempty"`
}

type AuthorizationPolicy struct {
	Active           *bool                      `json:"active,omitempty"`
	ApplyToClients   *bool                      `json:"applyToClients,omitempty"`
	Condition        *PolicyCondition           `json:"condition,omitempty"`
	DateModified     *string                    `json:"dateModified,omitempty"`
	Description      *string                    `json:"description,omitempty"`
	Effect           string                     `json:"effect"`
	Id               *string                    `json:"id,omitempty"`
	Name             *string                    `json:"name,omitempty"`
	PresetAttributes map[string]*TypedAttribute `json:"presetAttributes,omitempty"`
	SelfUri          *string                    `json:"selfUri,omitempty"`
	Subject          *Subject                   `json:"subject"`
	TargetResource   *string                    `json:"targetResource,omitempty"`
}

type AuthorizationPolicyEntityListing struct {
	Entities    []*AuthorizationPolicy `json:"entities,omitempty"`
	NextUri     *string                `json:"nextUri,omitempty"`
	PreviousUri *string                `json:"previousUri,omitempty"`
	SelfUri     *string                `json:"selfUri,omitempty"`
}

type AuthorizationSettings struct {
	AnalysisDays       *int    `json:"analysisDays,omitempty"`
	AnalysisEnabled    *bool   `json:"analysisEnabled,omitempty"`
	DateLastActive     *string `json:"dateLastActive,omitempty"`
	DateLastCalculated *string `json:"dateLastCalculated,omitempty"`
	Id                 *string `json:"id,omitempty"`
	SelfUri            *string `json:"selfUri,omitempty"`
}

type AuthzDefaultSearchRequest struct {
	AttributeName string `json:"attributeName"`
	SchemaName    string `json:"schemaName"`
}

type AuthzDefaultSearchResponse struct {
	AttributeName *string          `json:"attributeName,omitempty"`
	ItemType      *string          `json:"itemType,omitempty"`
	Schema        *DomainEntityRef `json:"schema,omitempty"`
}

type AuthzDivision struct {
	Description  string           `json:"description"`
	HomeDivision *bool            `json:"homeDivision,omitempty"`
	Id           *string          `json:"id,omitempty"`
	Name         *string          `json:"name,omitempty"`
	ObjectCounts map[string]int64 `json:"objectCounts,omitempty"`
	SelfUri      *string          `json:"selfUri,omitempty"`
}

type AuthzDivisionCursorListing struct {
	Entities    []*AuthzDivision `json:"entities,omitempty"`
	NextUri     *string          `json:"nextUri,omitempty"`
	PreviousUri *string          `json:"previousUri,omitempty"`
	SelfUri     *string          `json:"selfUri,omitempty"`
}

type AuthzDivisionEntityListing struct {
	Entities    []*AuthzDivision `json:"entities,omitempty"`
	FirstUri    *string          `json:"firstUri,omitempty"`
	LastUri     *string          `json:"lastUri,omitempty"`
	NextUri     *string          `json:"nextUri,omitempty"`
	PageCount   *int             `json:"pageCount,omitempty"`
	PageNumber  *int             `json:"pageNumber,omitempty"`
	PageSize    *int             `json:"pageSize,omitempty"`
	PreviousUri *string          `json:"previousUri,omitempty"`
	SelfUri     *string          `json:"selfUri,omitempty"`
	Total       *int64           `json:"total,omitempty"`
}

type AuthzDivisionGrantEntityListing struct {
	Entities   []*AuthzGrant `json:"entities,omitempty"`
	PageCount  *int          `json:"pageCount,omitempty"`
	PageNumber *int          `json:"pageNumber,omitempty"`
	PageSize   *int          `json:"pageSize,omitempty"`
	Total      *int64        `json:"total,omitempty"`
}

type AuthzGrant struct {
	Division    *AuthzDivision  `json:"division,omitempty"`
	GrantMadeAt *string         `json:"grantMadeAt,omitempty"`
	Role        *AuthzGrantRole `json:"role,omitempty"`
	SubjectId   *string         `json:"subjectId,omitempty"`
}

type AuthzGrantPolicy struct {
	Actions    []string `json:"actions,omitempty"`
	Condition  *string  `json:"condition,omitempty"`
	Domain     *string  `json:"domain,omitempty"`
	EntityName *string  `json:"entityName,omitempty"`
}

type AuthzGrantRole struct {
	Default     *bool               `json:"default,omitempty"`
	Description *string             `json:"description,omitempty"`
	Id          *string             `json:"id,omitempty"`
	Name        *string             `json:"name,omitempty"`
	Policies    []*AuthzGrantPolicy `json:"policies,omitempty"`
	SelfUri     *string             `json:"selfUri,omitempty"`
}

type AuthzSubject struct {
	Grants  []*AuthzGrant `json:"grants,omitempty"`
	Id      *string       `json:"id,omitempty"`
	Name    *string       `json:"name,omitempty"`
	SelfUri *string       `json:"selfUri,omitempty"`
	Version *int          `json:"version,omitempty"`
}

type Biography struct {
	Biography *string      `json:"biography,omitempty"`
	Education []*Education `json:"education,omitempty"`
	Hobbies   []string     `json:"hobbies,omitempty"`
	Interests []string     `json:"interests,omitempty"`
	Spouse    *string      `json:"spouse,omitempty"`
}

type Bullseye struct {
	Rings []*Ring `json:"rings,omitempty"`
}

type CallbackMediaSettings struct {
	AlertingTimeoutSeconds       *int             `json:"alertingTimeoutSeconds,omitempty"`
	AnsweringMachineFlow         *DomainEntityRef `json:"answeringMachineFlow,omitempty"`
	AnsweringMachineReactionType *string          `json:"answeringMachineReactionType,omitempty"`
	AutoAnswerAlertToneSeconds   *float64         `json:"autoAnswerAlertToneSeconds,omitempty"`
	AutoDialDelaySeconds         *int             `json:"autoDialDelaySeconds,omitempty"`
	AutoEndDelaySeconds          *int             `json:"autoEndDelaySeconds,omitempty"`
	EdgeGroup                    *DomainEntityRef `json:"edgeGroup,omitempty"`
	EnableAgentReservation       *bool            `json:"enableAgentReservation,omitempty"`
	EnableAutoAnswer             *bool            `json:"enableAutoAnswer,omitempty"`
	EnableAutoDialAndEnd         *bool            `json:"enableAutoDialAndEnd,omitempty"`
	LiveVoiceFlow                *DomainEntityRef `json:"liveVoiceFlow,omitempty"`
	LiveVoiceReactionType        *string          `json:"liveVoiceReactionType,omitempty"`
	ManualAnswerAlertToneSeconds *float64         `json:"manualAnswerAlertToneSeconds,omitempty"`
	MaxCallbackDelayHours        *int             `json:"maxCallbackDelayHours,omitempty"`
	MaxRetryCount                *int             `json:"maxRetryCount,omitempty"`
	Mode                         *string          `json:"mode,omitempty"`
	PacingModifier               *float64         `json:"pacingModifier,omitempty"`
	RetryDelaySeconds            *int             `json:"retryDelaySeconds,omitempty"`
	ServiceLevel                 *ServiceLevel    `json:"serviceLevel,omitempty"`
	Site                         *DomainEntityRef `json:"site,omitempty"`
}

type CannedResponseLibraries struct {
	LibraryIds []string `json:"libraryIds,omitempty"`
	Mode       *string  `json:"mode,omitempty"`
}

type Chat struct {
	JabberId *string `json:"jabberId,omitempty"`
}

type ConditionalGroupActivation struct {
	PilotRule *ConditionalGroupActivationPilotRule `json:"pilotRule,omitempty"`
	Rules     []*ConditionalGroupActivationRule    `json:"rules,omitempty"`
}

type ConditionalGroupActivationCondition struct {
	Operator     *string                                 `json:"operator,omitempty"`
	SimpleMetric *ConditionalGroupActivationSimpleMetric `json:"simpleMetric,omitempty"`
	Value        *float64                                `json:"value,omitempty"`
}

type ConditionalGroupActivationPilotRule struct {
	ConditionExpression *string                                `json:"conditionExpression,omitempty"`
	Conditions          []*ConditionalGroupActivationCondition `json:"conditions,omitempty"`
}

type ConditionalGroupActivationRule struct {
	ConditionExpression *string                                `json:"conditionExpression,omitempty"`
	Conditions          []*ConditionalGroupActivationCondition `json:"conditions,omitempty"`
	Groups              []*MemberGroup                         `json:"groups,omitempty"`
}

type ConditionalGroupActivationSimpleMetric struct {
	Metric *string          `json:"metric,omitempty"`
	Queue  *DomainEntityRef `json:"queue,omitempty"`
}

type ConditionalGroupRouting struct {
	Rules []*ConditionalGroupRoutingRule `json:"rules,omitempty"`
}

type ConditionalGroupRoutingRule struct {
	ConditionValue *float64         `json:"conditionValue,omitempty"`
	Groups         []*MemberGroup   `json:"groups,omitempty"`
	Metric         *string          `json:"metric,omitempty"`
	Operator       *string          `json:"operator,omitempty"`
	Queue          *DomainEntityRef `json:"queue,omitempty"`
	WaitSeconds    *int             `json:"waitSeconds,omitempty"`
}

type Contact struct {
	Address     *string `json:"address,omitempty"`
	CountryCode *string `json:"countryCode,omitempty"`
	Display     *string `json:"display,omitempty"`
	Extension   *string `json:"extension,omitempty"`
	Integration *string `json:"integration,omitempty"`
	MediaType   *string `json:"mediaType,omitempty"`
	Type        *string `json:"type,omitempty"`
}

type DirectRouting struct {
	AgentWaitSeconds     *int                        `json:"agentWaitSeconds,omitempty"`
	BackupQueueId        *string                     `json:"backupQueueId,omitempty"`
	CallMediaSettings    *DirectRoutingMediaSettings `json:"callMediaSettings,omitempty"`
	EmailMediaSettings   *DirectRoutingMediaSettings `json:"emailMediaSettings,omitempty"`
	MessageMediaSettings *DirectRoutingMediaSettings `json:"messageMediaSettings,omitempty"`
	WaitForAgent         *bool                       `json:"waitForAgent,omitempty"`
}

type DirectRoutingMediaSettings struct {
	UseAgentAddressOutbound *bool `json:"useAgentAddressOutbound,omitempty"`
}

type Division struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type DivsPermittedEntityListing struct {
	AllDivsPermitted *bool            `json:"allDivsPermitted,omitempty"`
	Entities         []*AuthzDivision `json:"entities,omitempty"`
	FirstUri         *string          `json:"firstUri,omitempty"`
	LastUri          *string          `json:"lastUri,omitempty"`
	NextUri          *string          `json:"nextUri,omitempty"`
	PageCount        *int             `json:"pageCount,omitempty"`
	PageNumber       *int             `json:"pageNumber,omitempty"`
	PageSize         *int             `json:"pageSize,omitempty"`
	PreviousUri      *string          `json:"previousUri,omitempty"`
	SelfUri          *string          `json:"selfUri,omitempty"`
	Total            *int64           `json:"total,omitempty"`
}

type DomainEntityRef struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type DomainOrgRoleDifference struct {
	AddedPermissionPolicies   []*DomainPermissionPolicy `json:"addedPermissionPolicies,omitempty"`
	RemovedPermissionPolicies []*DomainPermissionPolicy `json:"removedPermissionPolicies,omitempty"`
	RoleFromDefault           *DomainOrganizationRole   `json:"roleFromDefault,omitempty"`
	SamePermissionPolicies    []*DomainPermissionPolicy `json:"samePermissionPolicies,omitempty"`
	UserOrgRole               *DomainOrganizationRole   `json:"userOrgRole,omitempty"`
}

type DomainOrganizationProduct struct {
	Id *string `json:"id,omitempty"`
}

type DomainOrganizationRole struct {
	AddonLicenses          []string                  `json:"addonLicenses,omitempty"`
	Base                   *bool                     `json:"base,omitempty"`
	BaseLicense            *string                   `json:"baseLicense,omitempty"`
	DateLicenseLastUpdated *string                   `json:"dateLicenseLastUpdated,omitempty"`
	Default                *bool                     `json:"default,omitempty"`
	DefaultRoleId          *string                   `json:"defaultRoleId,omitempty"`
	Description            *string                   `json:"description,omitempty"`
	Id                     *string                   `json:"id,omitempty"`
	Name                   *string                   `json:"name,omitempty"`
	PermissionPolicies     []*DomainPermissionPolicy `json:"permissionPolicies,omitempty"`
	Permissions            []string                  `json:"permissions,omitempty"`
	RoleNeedsUpdate        *bool                     `json:"roleNeedsUpdate,omitempty"`
	SelfUri                *string                   `json:"selfUri,omitempty"`
	UnusedPermissions      []string                  `json:"unusedPermissions,omitempty"`
	UserCount              *int                      `json:"userCount,omitempty"`
}

type DomainOrganizationRoleCreate struct {
	AddonLicenses          []string                  `json:"addonLicenses,omitempty"`
	Base                   *bool                     `json:"base,omitempty"`
	BaseLicense            *string                   `json:"baseLicense,omitempty"`
	DateLicenseLastUpdated *string                   `json:"dateLicenseLastUpdated,omitempty"`
	Default                *bool                     `json:"default,omitempty"`
	DefaultRoleId          *string                   `json:"defaultRoleId,omitempty"`
	Description            *string                   `json:"description,omitempty"`
	Id                     *string                   `json:"id,omitempty"`
	Name                   string                    `json:"name"`
	PermissionPolicies     []*DomainPermissionPolicy `json:"permissionPolicies,omitempty"`
	Permissions            []string                  `json:"permissions,omitempty"`
	RoleNeedsUpdate        *bool                     `json:"roleNeedsUpdate,omitempty"`
	SelfUri                *string                   `json:"selfUri,omitempty"`
	UnusedPermissions      []string                  `json:"unusedPermissions,omitempty"`
	UserCount              *int                      `json:"userCount,omitempty"`
}

type DomainOrganizationRoleUpdate struct {
	Description        *string                   `json:"description,omitempty"`
	Id                 *string                   `json:"id,omitempty"`
	Name               string                    `json:"name"`
	PermissionPolicies []*DomainPermissionPolicy `json:"permissionPolicies,omitempty"`
	Permissions        []string                  `json:"permissions,omitempty"`
	SelfUri            *string                   `json:"selfUri,omitempty"`
}

type DomainPermission struct {
	Action           *string `json:"action,omitempty"`
	AllowsConditions *bool   `json:"allowsConditions,omitempty"`
	DivisionAware    *bool   `json:"divisionAware,omitempty"`
	Domain           *string `json:"domain,omitempty"`
	EntityType       *string `json:"entityType,omitempty"`
	Label            *string `json:"label,omitempty"`
}

type DomainPermissionCollection struct {
	Domain        *string                        `json:"domain,omitempty"`
	Id            *string                        `json:"id,omitempty"`
	Name          *string                        `json:"name,omitempty"`
	PermissionMap map[string][]*DomainPermission `json:"permissionMap,omitempty"`
	SelfUri       *string                        `json:"selfUri,omitempty"`
}

type DomainPermissionPolicy struct {
	ActionSet             []string                     `json:"actionSet,omitempty"`
	AllowConditions       *bool                        `json:"allowConditions,omitempty"`
	Domain                *string                      `json:"domain,omitempty"`
	EntityName            *string                      `json:"entityName,omitempty"`
	NamedResources        []string                     `json:"namedResources,omitempty"`
	PolicyDescription     *string                      `json:"policyDescription,omitempty"`
	PolicyName            *string                      `json:"policyName,omitempty"`
	ResourceConditionNode *DomainResourceConditionNode `json:"resourceConditionNode,omitempty"`
}

type DomainResourceConditionNode struct {
	Conjunction  *string                         `json:"conjunction,omitempty"`
	Operands     []*DomainResourceConditionValue `json:"operands,omitempty"`
	Operator     *string                         `json:"operator,omitempty"`
	Terms        []*DomainResourceConditionNode  `json:"terms,omitempty"`
	VariableName *string                         `json:"variableName,omitempty"`
}

type DomainResourceConditionValue struct {
	Queue *QueueFullReference `json:"queue,omitempty"`
	Team  *TeamFullReference  `json:"team,omitempty"`
	Type  *string             `json:"type,omitempty"`
	User  *UserFullReference  `json:"user,omitempty"`
	Value *string             `json:"value,omitempty"`
}

type DomainRole struct {
	Id   *string `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
}

type DomainUserDivisionsResult struct {
	Divisions  []string `json:"divisions,omitempty"`
	Id         *string  `json:"id,omitempty"`
	Name       *string  `json:"name,omitempty"`
	Permission *string  `json:"permission,omitempty"`
	SelfUri    *string  `json:"selfUri,omitempty"`
}

type DomainUserDivisionsResultListing struct {
	Entities    []*DomainUserDivisionsResult `json:"entities,omitempty"`
	FirstUri    *string                      `json:"firstUri,omitempty"`
	LastUri     *string                      `json:"lastUri,omitempty"`
	NextUri     *string                      `json:"nextUri,omitempty"`
	PageCount   *int                         `json:"pageCount,omitempty"`
	PageNumber  *int                         `json:"pageNumber,omitempty"`
	PageSize    *int                         `json:"pageSize,omitempty"`
	PreviousUri *string                      `json:"previousUri,omitempty"`
	SelfUri     *string                      `json:"selfUri,omitempty"`
	Total       *int64                       `json:"total,omitempty"`
}

type Education struct {
	DateEnd      *string `json:"dateEnd,omitempty"`
	DateStart    *string `json:"dateStart,omitempty"`
	FieldOfStudy *string `json:"fieldOfStudy,omitempty"`
	Notes        *string `json:"notes,omitempty"`
	School       *string `json:"school,omitempty"`
}

type EmailAddress struct {
	Email *string `json:"email,omitempty"`
	Name  *string `json:"name,omitempty"`
}

type EmailMediaSettings struct {
	AlertingTimeoutSeconds       *int                 `json:"alertingTimeoutSeconds,omitempty"`
	AllOutboundEmailAddresses    []*QueueEmailAddress `json:"allOutboundEmailAddresses,omitempty"`
	AutoAnswerAlertToneSeconds   *float64             `json:"autoAnswerAlertToneSeconds,omitempty"`
	EnableAutoAnswer             *bool                `json:"enableAutoAnswer,omitempty"`
	ManualAnswerAlertToneSeconds *float64             `json:"manualAnswerAlertToneSeconds,omitempty"`
	ServiceLevel                 *ServiceLevel        `json:"serviceLevel,omitempty"`
}

type EmployerInfo struct {
	DateHire     *string `json:"dateHire,omitempty"`
	EmployeeId   *string `json:"employeeId,omitempty"`
	EmployeeType *string `json:"employeeType,omitempty"`
	OfficialName *string `json:"officialName,omitempty"`
}

type ExpansionCriterium struct {
	Threshold *float64 `json:"threshold,omitempty"`
	Type      *string  `json:"type,omitempty"`
}

type Geolocation struct {
	City      *string               `json:"city,omitempty"`
	Country   *string               `json:"country,omitempty"`
	Id        *string               `json:"id,omitempty"`
	Latitude  *float64              `json:"latitude,omitempty"`
	Locations []*LocationDefinition `json:"locations,omitempty"`
	Longitude *float64              `json:"longitude,omitempty"`
	Name      *string               `json:"name,omitempty"`
	Primary   *bool                 `json:"primary,omitempty"`
	Region    *string               `json:"region,omitempty"`
	SelfUri   *string               `json:"selfUri,omitempty"`
	Type      *string               `json:"type,omitempty"`
}

type Group struct {
	Addresses     []*GroupContact `json:"addresses,omitempty"`
	CallsEnabled  *bool           `json:"callsEnabled,omitempty"`
	DateModified  *string         `json:"dateModified,omitempty"`
	Description   *string         `json:"description,omitempty"`
	Email         *string         `json:"email,omitempty"`
	Id            *string         `json:"id,omitempty"`
	Images        []*Image        `json:"images,omitempty"`
	IncludeOwners *bool           `json:"includeOwners,omitempty"`
	MemberCount   *int64          `json:"memberCount,omitempty"`
	Name          string          `json:"name"`
	Owners        []*User         `json:"owners,omitempty"`
	RolesEnabled  *bool           `json:"rolesEnabled,omitempty"`
	RulesVisible  bool            `json:"rulesVisible"`
	SelfUri       *string         `json:"selfUri,omitempty"`
	State         *string         `json:"state,omitempty"`
	Type          string          `json:"type"`
	Version       *int            `json:"version,omitempty"`
	Visibility    string          `json:"visibility"`
}

type GroupContact struct {
	Address   string  `json:"address"`
	Display   *string `json:"display,omitempty"`
	Extension *string `json:"extension,omitempty"`
	MediaType string  `json:"mediaType"`
	Type      string  `json:"type"`
}

type Image struct {
	ImageUri   *string `json:"imageUri,omitempty"`
	Resolution *string `json:"resolution,omitempty"`
}

type InactivityTimeoutSettings struct {
	ActionType     *string          `json:"actionType,omitempty"`
	FlowId         *DomainEntityRef `json:"flowId,omitempty"`
	TimeoutSeconds *int             `json:"timeoutSeconds,omitempty"`
}

type InboundRoute struct {
	AllowMultipleActions *bool              `json:"allowMultipleActions,omitempty"`
	AutoBcc              []*EmailAddress    `json:"autoBcc,omitempty"`
	Flow                 *DomainEntityRef   `json:"flow,omitempty"`
	FromEmail            *string            `json:"fromEmail,omitempty"`
	FromName             string             `json:"fromName"`
	HistoryInclusion     *string            `json:"historyInclusion,omitempty"`
	Id                   *string            `json:"id,omitempty"`
	Language             *DomainEntityRef   `json:"language,omitempty"`
	MailboxFolders       []string           `json:"mailboxFolders,omitempty"`
	Name                 *string            `json:"name,omitempty"`
	Pattern              string             `json:"pattern"`
	Priority             *int               `json:"priority,omitempty"`
	Queue                *DomainEntityRef   `json:"queue,omitempty"`
	ReplyEmailAddress    *QueueEmailAddress `json:"replyEmailAddress,omitempty"`
	SelfUri              *string            `json:"selfUri,omitempty"`
	Signature            *Signature         `json:"signature,omitempty"`
	Skills               []*DomainEntityRef `json:"skills,omitempty"`
	SpamFlow             *DomainEntityRef   `json:"spamFlow,omitempty"`
	Status               *string            `json:"status,omitempty"`
}

type Location struct {
	Coordinates        map[string]float64  `json:"coordinates,omitempty"`
	FloorplanId        *string             `json:"floorplanId,omitempty"`
	Id                 *string             `json:"id,omitempty"`
	LocationDefinition *LocationDefinition `json:"locationDefinition,omitempty"`
	Notes              *string             `json:"notes,omitempty"`
}

type LocationAddress struct {
	City        *string `json:"city,omitempty"`
	Country     *string `json:"country,omitempty"`
	CountryName *string `json:"countryName,omitempty"`
	State       *string `json:"state,omitempty"`
	Street1     *string `json:"street1,omitempty"`
	Street2     *string `json:"street2,omitempty"`
	Zipcode     *string `json:"zipcode,omitempty"`
}

type LocationAddressVerificationDetails struct {
	DateFinished *string `json:"dateFinished,omitempty"`
	DateStarted  *string `json:"dateStarted,omitempty"`
	Service      *string `json:"service,omitempty"`
	Status       *string `json:"status,omitempty"`
}

type LocationDefinition struct {
	Address                    *LocationAddress                    `json:"address,omitempty"`
	AddressStored              *bool                               `json:"addressStored,omitempty"`
	AddressVerificationDetails *LocationAddressVerificationDetails `json:"addressVerificationDetails,omitempty"`
	AddressVerified            *bool                               `json:"addressVerified,omitempty"`
	ContactUser                *AddressableEntityRef               `json:"contactUser,omitempty"`
	EmergencyNumber            *LocationEmergencyNumber            `json:"emergencyNumber,omitempty"`
	FloorplanImage             []*LocationImage                    `json:"floorplanImage,omitempty"`
	Id                         *string                             `json:"id,omitempty"`
	Images                     *string                             `json:"images,omitempty"`
	Name                       *string                             `json:"name,omitempty"`
	Notes                      *string                             `json:"notes,omitempty"`
	Path                       []string                            `json:"path,omitempty"`
	ProfileImage               []*LocationImage                    `json:"profileImage,omitempty"`
	SelfUri                    *string                             `json:"selfUri,omitempty"`
	State                      *string                             `json:"state,omitempty"`
	Version                    *int                                `json:"version,omitempty"`
}

type LocationEmergencyNumber struct {
	E164   *string `json:"e164,omitempty"`
	Number *string `json:"number,omitempty"`
	Type   *string `json:"type,omitempty"`
}

type LocationImage struct {
	ImageUri   *string `json:"imageUri,omitempty"`
	Resolution *string `json:"resolution,omitempty"`
}

type MediaSettings struct {
	AlertingTimeoutSeconds       *int          `json:"alertingTimeoutSeconds,omitempty"`
	AutoAnswerAlertToneSeconds   *float64      `json:"autoAnswerAlertToneSeconds,omitempty"`
	EnableAutoAnswer             *bool         `json:"enableAutoAnswer,omitempty"`
	ManualAnswerAlertToneSeconds *float64      `json:"manualAnswerAlertToneSeconds,omitempty"`
	ServiceLevel                 *ServiceLevel `json:"serviceLevel,omitempty"`
}

type MediaSummary struct {
	ContactCenter *MediaSummaryDetail `json:"contactCenter,omitempty"`
	Enterprise    *MediaSummaryDetail `json:"enterprise,omitempty"`
}

type MediaSummaryDetail struct {
	Active *int `json:"active,omitempty"`
	Acw    *int `json:"acw,omitempty"`
}

type MemberGroup struct {
	Division    *WritableDivision `json:"division,omitempty"`
	Id          *string           `json:"id,omitempty"`
	MemberCount *int              `json:"memberCount,omitempty"`
	Name        *string           `json:"name,omitempty"`
	SelfUri     *string           `json:"selfUri,omitempty"`
	Type        *string           `json:"type,omitempty"`
}

type MessageMediaSettings struct {
	AlertingTimeoutSeconds       *int                               `json:"alertingTimeoutSeconds,omitempty"`
	AutoAnswerAlertToneSeconds   *float64                           `json:"autoAnswerAlertToneSeconds,omitempty"`
	EnableAutoAnswer             *bool                              `json:"enableAutoAnswer,omitempty"`
	EnableInactivityTimeout      *bool                              `json:"enableInactivityTimeout,omitempty"`
	InactivityTimeoutSettings    *InactivityTimeoutSettings         `json:"inactivityTimeoutSettings,omitempty"`
	ManualAnswerAlertToneSeconds *float64                           `json:"manualAnswerAlertToneSeconds,omitempty"`
	ServiceLevel                 *ServiceLevel                      `json:"serviceLevel,omitempty"`
	SubTypeSettings              map[string]*MessageSubtypeSettings `json:"subTypeSettings,omitempty"`
}

type MessageSubtypeSettings struct {
	EnableAutoAnswer        *bool `json:"enableAutoAnswer,omitempty"`
	EnableInactivityTimeout *bool `json:"enableInactivityTimeout,omitempty"`
}

type OAuthLastTokenIssued struct {
	DateIssued *string `json:"dateIssued,omitempty"`
}

type OrganizationProductEntityListing struct {
	Entities   []*DomainOrganizationProduct `json:"entities,omitempty"`
	PageCount  *int                         `json:"pageCount,omitempty"`
	PageNumber *int                         `json:"pageNumber,omitempty"`
	PageSize   *int                         `json:"pageSize,omitempty"`
	Total      *int64                       `json:"total,omitempty"`
}

type OrganizationRoleEntityListing struct {
	Entities    []*DomainOrganizationRole `json:"entities,omitempty"`
	FirstUri    *string                   `json:"firstUri,omitempty"`
	LastUri     *string                   `json:"lastUri,omitempty"`
	NextUri     *string                   `json:"nextUri,omitempty"`
	PageCount   *int                      `json:"pageCount,omitempty"`
	PageNumber  *int                      `json:"pageNumber,omitempty"`
	PageSize    *int                      `json:"pageSize,omitempty"`
	PreviousUri *string                   `json:"previousUri,omitempty"`
	SelfUri     *string                   `json:"selfUri,omitempty"`
	Total       *int64                    `json:"total,omitempty"`
}

type OutOfOffice struct {
	Active     *bool   `json:"active,omitempty"`
	EndDate    *string `json:"endDate,omitempty"`
	Id         *string `json:"id,omitempty"`
	Indefinite *bool   `json:"indefinite,omitempty"`
	Name       *string `json:"name,omitempty"`
	SelfUri    *string `json:"selfUri,omitempty"`
	StartDate  *string `json:"startDate,omitempty"`
	User       *User   `json:"user,omitempty"`
}

type Page struct {
	CreatedDate   *string                   `json:"createdDate,omitempty"`
	Id            *string                   `json:"id,omitempty"`
	ModifiedDate  *string                   `json:"modifiedDate,omitempty"`
	Name          *string                   `json:"name,omitempty"`
	Properties    map[string]map[string]any `json:"properties,omitempty"`
	RootContainer map[string]map[string]any `json:"rootContainer,omitempty"`
	SelfUri       *string                   `json:"selfUri,omitempty"`
	VersionId     *string                   `json:"versionId,omitempty"`
}

type PermissionCollectionEntityListing struct {
	Entities    []*DomainPermissionCollection `json:"entities,omitempty"`
	FirstUri    *string                       `json:"firstUri,omitempty"`
	LastUri     *string                       `json:"lastUri,omitempty"`
	NextUri     *string                       `json:"nextUri,omitempty"`
	PageCount   *int                          `json:"pageCount,omitempty"`
	PageNumber  *int                          `json:"pageNumber,omitempty"`
	PageSize    *int                          `json:"pageSize,omitempty"`
	PreviousUri *string                       `json:"previousUri,omitempty"`
	SelfUri     *string                       `json:"selfUri,omitempty"`
	Total       *int64                        `json:"total,omitempty"`
}

type PolicyAttribute struct {
	Description   *string `json:"description,omitempty"`
	FeatureToggle *string `json:"featureToggle,omitempty"`
	Name          *string `json:"name,omitempty"`
	Type          *string `json:"type,omitempty"`
}

type PolicyAttributeSet struct {
	Id               *string                    `json:"id,omitempty"`
	Name             *string                    `json:"name,omitempty"`
	PolicyAttributes []*PolicyAttribute         `json:"policyAttributes,omitempty"`
	PresetAttributes map[string]*TypedAttribute `json:"presetAttributes,omitempty"`
	SelfUri          *string                    `json:"selfUri,omitempty"`
}

type PolicyCondition struct {
}

type PolicyConditionResult struct {
	Name   *string `json:"name,omitempty"`
	Result *bool   `json:"result,omitempty"`
}

type PolicyTestPayload struct {
	AttributeData map[string]*TypedAttribute `json:"attributeData"`
}

type PolicyTestResult struct {
	Id                     *string                  `json:"id,omitempty"`
	Name                   *string                  `json:"name,omitempty"`
	PolicyConditionResults []*PolicyConditionResult `json:"policyConditionResults,omitempty"`
	Result                 *string                  `json:"result,omitempty"`
}

type PresenceDefinition struct {
	Id             *string `json:"id,omitempty"`
	SelfUri        *string `json:"selfUri,omitempty"`
	SystemPresence *string `json:"systemPresence,omitempty"`
}

type QueueEmailAddress struct {
	Domain *DomainEntityRef `json:"domain,omitempty"`
	Route  *InboundRoute    `json:"route,omitempty"`
}

type QueueFullReference struct {
	AcwSettings                  *AcwSettings                `json:"acwSettings,omitempty"`
	AgentOwnedRouting            *AgentOwnedRouting          `json:"agentOwnedRouting,omitempty"`
	AutoAnswerOnly               *bool                       `json:"autoAnswerOnly,omitempty"`
	Bullseye                     *Bullseye                   `json:"bullseye,omitempty"`
	CallingPartyName             *string                     `json:"callingPartyName,omitempty"`
	CallingPartyNumber           *string                     `json:"callingPartyNumber,omitempty"`
	CannedResponseLibraries      *CannedResponseLibraries    `json:"cannedResponseLibraries,omitempty"`
	ConditionalGroupActivation   *ConditionalGroupActivation `json:"conditionalGroupActivation,omitempty"`
	ConditionalGroupRouting      *ConditionalGroupRouting    `json:"conditionalGroupRouting,omitempty"`
	CreatedBy                    *string                     `json:"createdBy,omitempty"`
	DateCreated                  *string                     `json:"dateCreated,omitempty"`
	DateModified                 *string                     `json:"dateModified,omitempty"`
	DefaultMediaLanguage         *string                     `json:"defaultMediaLanguage,omitempty"`
	DefaultScripts               map[string]*Script          `json:"defaultScripts,omitempty"`
	Description                  *string                     `json:"description,omitempty"`
	DirectRouting                *DirectRouting              `json:"directRouting,omitempty"`
	Division                     *Division                   `json:"division,omitempty"`
	EmailInQueueFlow             *DomainEntityRef            `json:"emailInQueueFlow,omitempty"`
	EnableAudioMonitoring        *bool                       `json:"enableAudioMonitoring,omitempty"`
	EnableManualAssignment       *bool                       `json:"enableManualAssignment,omitempty"`
	EnableTranscription          *bool                       `json:"enableTranscription,omitempty"`
	Id                           *string                     `json:"id,omitempty"`
	JoinedMemberCount            *int                        `json:"joinedMemberCount,omitempty"`
	LastAgentRoutingMode         *string                     `json:"lastAgentRoutingMode,omitempty"`
	MediaSettings                *QueueMediaSettings         `json:"mediaSettings,omitempty"`
	MemberCount                  *int                        `json:"memberCount,omitempty"`
	MemberGroups                 []*MemberGroup              `json:"memberGroups,omitempty"`
	MessageInQueueFlow           *DomainEntityRef            `json:"messageInQueueFlow,omitempty"`
	ModifiedBy                   *string                     `json:"modifiedBy,omitempty"`
	Name                         *string                     `json:"name,omitempty"`
	OnHoldPrompt                 *DomainEntityRef            `json:"onHoldPrompt,omitempty"`
	OutboundEmailAddress         *QueueEmailAddress          `json:"outboundEmailAddress,omitempty"`
	OutboundMessagingAddresses   *QueueMessagingAddresses    `json:"outboundMessagingAddresses,omitempty"`
	PeerId                       *string                     `json:"peerId,omitempty"`
	QueueFlow                    *DomainEntityRef            `json:"queueFlow,omitempty"`
	RoutingRules                 []*RoutingRule              `json:"routingRules,omitempty"`
	ScoringMethod                *string                     `json:"scoringMethod,omitempty"`
	SelfUri                      *string                     `json:"selfUri,omitempty"`
	SkillEvaluationMethod        *string                     `json:"skillEvaluationMethod,omitempty"`
	SuppressInQueueCallRecording *bool                       `json:"suppressInQueueCallRecording,omitempty"`
	UserMemberCount              *int                        `json:"userMemberCount,omitempty"`
	WhisperPrompt                *DomainEntityRef            `json:"whisperPrompt,omitempty"`
}

type QueueMediaSettings struct {
	Call     *MediaSettings         `json:"call,omitempty"`
	Callback *CallbackMediaSettings `json:"callback,omitempty"`
	Chat     *MediaSettings         `json:"chat,omitempty"`
	Email    *EmailMediaSettings    `json:"email,omitempty"`
	Message  *MessageMediaSettings  `json:"message,omitempty"`
}

type QueueMessagingAddresses struct {
	OpenMessagingRecipient *DomainEntityRef `json:"openMessagingRecipient,omitempty"`
	SmsAddress             *DomainEntityRef `json:"smsAddress,omitempty"`
	WhatsAppRecipient      *DomainEntityRef `json:"whatsAppRecipient,omitempty"`
}

type ResourceConditionNode struct {
	Conjunction  *string                   `json:"conjunction,omitempty"`
	Operands     []*ResourceConditionValue `json:"operands,omitempty"`
	Operator     *string                   `json:"operator,omitempty"`
	Terms        []*ResourceConditionNode  `json:"terms,omitempty"`
	VariableName *string                   `json:"variableName,omitempty"`
}

type ResourceConditionValue struct {
	Type  *string `json:"type,omitempty"`
	Value *string `json:"value,omitempty"`
}

type ResourcePermissionPolicy struct {
	ActionSet             []string               `json:"actionSet,omitempty"`
	ActionSetKey          *string                `json:"actionSetKey,omitempty"`
	AllowConditions       *bool                  `json:"allowConditions,omitempty"`
	Domain                *string                `json:"domain,omitempty"`
	EntityName            *string                `json:"entityName,omitempty"`
	Id                    *string                `json:"id,omitempty"`
	NamedResources        []string               `json:"namedResources,omitempty"`
	PolicyDescription     *string                `json:"policyDescription,omitempty"`
	PolicyName            *string                `json:"policyName,omitempty"`
	ResourceCondition     *string                `json:"resourceCondition,omitempty"`
	ResourceConditionNode *ResourceConditionNode `json:"resourceConditionNode,omitempty"`
}

type Ring struct {
	Actions           *Actions              `json:"actions,omitempty"`
	ExpansionCriteria []*ExpansionCriterium `json:"expansionCriteria,omitempty"`
	MemberGroups      []*MemberGroup        `json:"memberGroups,omitempty"`
}

type RoleDivisionGrants struct {
	Grants []*RoleDivisionPair `json:"grants"`
}

type RoleDivisionPair struct {
	DivisionId string `json:"divisionId"`
	RoleId     string `json:"roleId"`
}

type RoleSettings struct {
	AuthorizationGrantDivisionAware *bool   `json:"authorizationGrantDivisionAware,omitempty"`
	BackfillEnabled                 *bool   `json:"backfillEnabled,omitempty"`
	GenesysOrgPolicyBypass          *bool   `json:"genesysOrgPolicyBypass,omitempty"`
	Id                              *string `json:"id,omitempty"`
	SelfUri                         *string `json:"selfUri,omitempty"`
}

type RoutingRule struct {
	Operator    *string  `json:"operator,omitempty"`
	Threshold   *int     `json:"threshold,omitempty"`
	WaitSeconds *float64 `json:"waitSeconds,omitempty"`
}

type RoutingStatus struct {
	StartTime *string `json:"startTime,omitempty"`
	Status    *string `json:"status,omitempty"`
	UserId    *string `json:"userId,omitempty"`
}

type Script struct {
	CreatedDate   *string        `json:"createdDate,omitempty"`
	CustomActions map[string]any `json:"customActions,omitempty"`
	Division      *Division      `json:"division,omitempty"`
	Features      map[string]any `json:"features,omitempty"`
	Id            *string        `json:"id,omitempty"`
	ModifiedDate  *string        `json:"modifiedDate,omitempty"`
	Name          *string        `json:"name,omitempty"`
	Pages         []*Page        `json:"pages,omitempty"`
	PublishedDate *string        `json:"publishedDate,omitempty"`
	SelfUri       *string        `json:"selfUri,omitempty"`
	StartPageId   *string        `json:"startPageId,omitempty"`
	StartPageName *string        `json:"startPageName,omitempty"`
	Variables     map[string]any `json:"variables,omitempty"`
	VersionDate   *string        `json:"versionDate,omitempty"`
	VersionId     *string        `json:"versionId,omitempty"`
}

type ServiceLevel struct {
	DurationMs *int64   `json:"durationMs,omitempty"`
	Percentage *float64 `json:"percentage,omitempty"`
}

type Signature struct {
	AlwaysIncluded   *bool   `json:"alwaysIncluded,omitempty"`
	CannedResponseId *string `json:"cannedResponseId,omitempty"`
	Enabled          *bool   `json:"enabled,omitempty"`
	InclusionType    *string `json:"inclusionType,omitempty"`
}

type SkillsToRemove struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type Subject struct {
	Id   *string `json:"id,omitempty"`
	Type *string `json:"type,omitempty"`
}

type SubjectDivisionGrants struct {
	Divisions []*Division `json:"divisions,omitempty"`
	Id        *string     `json:"id,omitempty"`
	Name      *string     `json:"name,omitempty"`
	SelfUri   *string     `json:"selfUri,omitempty"`
	Type      *string     `json:"type,omitempty"`
}

type SubjectDivisionGrantsEntityListing struct {
	Entities    []*SubjectDivisionGrants `json:"entities,omitempty"`
	FirstUri    *string                  `json:"firstUri,omitempty"`
	LastUri     *string                  `json:"lastUri,omitempty"`
	NextUri     *string                  `json:"nextUri,omitempty"`
	PageCount   *int                     `json:"pageCount,omitempty"`
	PageNumber  *int                     `json:"pageNumber,omitempty"`
	PageSize    *int                     `json:"pageSize,omitempty"`
	PreviousUri *string                  `json:"previousUri,omitempty"`
	SelfUri     *string                  `json:"selfUri,omitempty"`
	Total       *int64                   `json:"total,omitempty"`
}

type SubjectDivisions struct {
	DivisionIds []string `json:"divisionIds"`
	SubjectIds  []string `json:"subjectIds"`
}

type TargetAttributeValue struct {
	Description      *string            `json:"description,omitempty"`
	PolicyAttributes []*PolicyAttribute `json:"policyAttributes,omitempty"`
}

type TargetAttributes struct {
	BaseAttributes   []*PolicyAttribute               `json:"baseAttributes,omitempty"`
	TargetAttributes map[string]*TargetAttributeValue `json:"targetAttributes,omitempty"`
}

type Team struct {
	DateCreated  *string           `json:"dateCreated,omitempty"`
	DateModified *string           `json:"dateModified,omitempty"`
	Description  *string           `json:"description,omitempty"`
	Division     *WritableDivision `json:"division,omitempty"`
	Id           *string           `json:"id,omitempty"`
	MemberCount  *int64            `json:"memberCount,omitempty"`
	Name         string            `json:"name"`
	SelfUri      *string           `json:"selfUri,omitempty"`
}

type TeamFullReference struct {
	DateCreated  *string           `json:"dateCreated,omitempty"`
	DateModified *string           `json:"dateModified,omitempty"`
	Description  *string           `json:"description,omitempty"`
	Division     *WritableDivision `json:"division,omitempty"`
	Id           *string           `json:"id,omitempty"`
	MemberCount  *int64            `json:"memberCount,omitempty"`
	Name         string            `json:"name"`
	SelfUri      *string           `json:"selfUri,omitempty"`
}

type TypedAttribute struct {
	Type  *string `json:"type,omitempty"`
	Value *string `json:"value,omitempty"`
}

type User struct {
	AcdAutoAnswer       *bool                    `json:"acdAutoAnswer,omitempty"`
	Addresses           []*Contact               `json:"addresses,omitempty"`
	Authorization       *UserAuthorization       `json:"authorization,omitempty"`
	Biography           *Biography               `json:"biography,omitempty"`
	Certifications      []string                 `json:"certifications,omitempty"`
	Chat                *Chat                    `json:"chat,omitempty"`
	ConversationSummary *UserConversationSummary `json:"conversationSummary,omitempty"`
	DateLastLogin       *string                  `json:"dateLastLogin,omitempty"`
	DateWelcomeSent     *string                  `json:"dateWelcomeSent,omitempty"`
	Department          *string                  `json:"department,omitempty"`
	Division            *Division                `json:"division,omitempty"`
	Email               *string                  `json:"email,omitempty"`
	EmployerInfo        *EmployerInfo            `json:"employerInfo,omitempty"`
	Geolocation         *Geolocation             `json:"geolocation,omitempty"`
	Groups              []*Group                 `json:"groups,omitempty"`
	Id                  *string                  `json:"id,omitempty"`
	Images              []*Image                 `json:"images,omitempty"`
	IntegrationPresence *UserPresence            `json:"integrationPresence,omitempty"`
	LanguagePreference  *string                  `json:"languagePreference,omitempty"`
	Languages           []*UserRoutingLanguage   `json:"languages,omitempty"`
	LastTokenIssued     *OAuthLastTokenIssued    `json:"lastTokenIssued,omitempty"`
	Locations           []*Location              `json:"locations,omitempty"`
	Manager             *User                    `json:"manager,omitempty"`
	Name                *string                  `json:"name,omitempty"`
	OutOfOffice         *OutOfOffice             `json:"outOfOffice,omitempty"`
	PreferredName       *string                  `json:"preferredName,omitempty"`
	Presence            *UserPresence            `json:"presence,omitempty"`
	PrimaryContactInfo  []*Contact               `json:"primaryContactInfo,omitempty"`
	ProfileSkills       []string                 `json:"profileSkills,omitempty"`
	RoutingStatus       *RoutingStatus           `json:"routingStatus,omitempty"`
	SelfUri             *string                  `json:"selfUri,omitempty"`
	Skills              []*UserRoutingSkill      `json:"skills,omitempty"`
	State               *string                  `json:"state,omitempty"`
	Station             *UserStations            `json:"station,omitempty"`
	Team                *Team                    `json:"team,omitempty"`
	Title               *string                  `json:"title,omitempty"`
	Username            *string                  `json:"username,omitempty"`
	Version             int                      `json:"version"`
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
	UserId           *string       `json:"userId,omitempty"`
	Video            *MediaSummary `json:"video,omitempty"`
}

type UserFullReference struct {
	AcdAutoAnswer       *bool                    `json:"acdAutoAnswer,omitempty"`
	Addresses           []*Contact               `json:"addresses,omitempty"`
	Authorization       *UserAuthorization       `json:"authorization,omitempty"`
	Biography           *Biography               `json:"biography,omitempty"`
	Certifications      []string                 `json:"certifications,omitempty"`
	Chat                *Chat                    `json:"chat,omitempty"`
	ConversationSummary *UserConversationSummary `json:"conversationSummary,omitempty"`
	DateLastLogin       *string                  `json:"dateLastLogin,omitempty"`
	DateWelcomeSent     *string                  `json:"dateWelcomeSent,omitempty"`
	Department          *string                  `json:"department,omitempty"`
	Division            *Division                `json:"division,omitempty"`
	Email               *string                  `json:"email,omitempty"`
	EmployerInfo        *EmployerInfo            `json:"employerInfo,omitempty"`
	Geolocation         *Geolocation             `json:"geolocation,omitempty"`
	Groups              []*Group                 `json:"groups,omitempty"`
	Id                  *string                  `json:"id,omitempty"`
	Images              []*Image                 `json:"images,omitempty"`
	IntegrationPresence *UserPresence            `json:"integrationPresence,omitempty"`
	LanguagePreference  *string                  `json:"languagePreference,omitempty"`
	Languages           []*UserRoutingLanguage   `json:"languages,omitempty"`
	LastTokenIssued     *OAuthLastTokenIssued    `json:"lastTokenIssued,omitempty"`
	Locations           []*Location              `json:"locations,omitempty"`
	Manager             *User                    `json:"manager,omitempty"`
	Name                *string                  `json:"name,omitempty"`
	OutOfOffice         *OutOfOffice             `json:"outOfOffice,omitempty"`
	PreferredName       *string                  `json:"preferredName,omitempty"`
	Presence            *UserPresence            `json:"presence,omitempty"`
	PrimaryContactInfo  []*Contact               `json:"primaryContactInfo,omitempty"`
	ProfileSkills       []string                 `json:"profileSkills,omitempty"`
	RoutingStatus       *RoutingStatus           `json:"routingStatus,omitempty"`
	SelfUri             *string                  `json:"selfUri,omitempty"`
	Skills              []*UserRoutingSkill      `json:"skills,omitempty"`
	State               *string                  `json:"state,omitempty"`
	Station             *UserStations            `json:"station,omitempty"`
	Team                *Team                    `json:"team,omitempty"`
	Title               *string                  `json:"title,omitempty"`
	Username            *string                  `json:"username,omitempty"`
	Version             int                      `json:"version"`
	WorkPlanBidRanks    *WorkPlanBidRanks        `json:"workPlanBidRanks,omitempty"`
}

type UserPresence struct {
	FuturePresenceDefinition *PresenceDefinition `json:"futurePresenceDefinition,omitempty"`
	Id                       *string             `json:"id,omitempty"`
	Message                  *string             `json:"message,omitempty"`
	ModifiedDate             *string             `json:"modifiedDate,omitempty"`
	Name                     *string             `json:"name,omitempty"`
	PresenceDefinition       *PresenceDefinition `json:"presenceDefinition,omitempty"`
	Primary                  *bool               `json:"primary,omitempty"`
	SelfUri                  *string             `json:"selfUri,omitempty"`
	Source                   *string             `json:"source,omitempty"`
	SourceId                 *string             `json:"sourceId,omitempty"`
}

type UserReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type UserReferenceEntityListing struct {
	Entities   []*UserReference `json:"entities,omitempty"`
	PageCount  *int             `json:"pageCount,omitempty"`
	PageNumber *int             `json:"pageNumber,omitempty"`
	PageSize   *int             `json:"pageSize,omitempty"`
	Total      *int64           `json:"total,omitempty"`
}

type UserRoutingLanguage struct {
	Id          *string  `json:"id,omitempty"`
	LanguageUri *string  `json:"languageUri,omitempty"`
	Name        *string  `json:"name,omitempty"`
	Proficiency *float64 `json:"proficiency,omitempty"`
	SelfUri     *string  `json:"selfUri,omitempty"`
	State       *string  `json:"state,omitempty"`
}

type UserRoutingSkill struct {
	Id          *string  `json:"id,omitempty"`
	Name        *string  `json:"name,omitempty"`
	Proficiency *float64 `json:"proficiency,omitempty"`
	SelfUri     *string  `json:"selfUri,omitempty"`
	SkillUri    *string  `json:"skillUri,omitempty"`
	State       *string  `json:"state,omitempty"`
}

type UserStation struct {
	AssociatedDate        *string           `json:"associatedDate,omitempty"`
	AssociatedUser        *User             `json:"associatedUser,omitempty"`
	DefaultUser           *User             `json:"defaultUser,omitempty"`
	Id                    *string           `json:"id,omitempty"`
	Name                  *string           `json:"name,omitempty"`
	ProviderInfo          map[string]string `json:"providerInfo,omitempty"`
	Type                  *string           `json:"type,omitempty"`
	WebRtcCallAppearances *int              `json:"webRtcCallAppearances,omitempty"`
}

type UserStations struct {
	AssociatedStation     *UserStation `json:"associatedStation,omitempty"`
	DefaultStation        *UserStation `json:"defaultStation,omitempty"`
	EffectiveStation      *UserStation `json:"effectiveStation,omitempty"`
	LastAssociatedStation *UserStation `json:"lastAssociatedStation,omitempty"`
}

type ValidationErrorListing struct {
	Entities []*ValidationErrorResponse `json:"entities,omitempty"`
}

type ValidationErrorResponse struct {
	Arguments map[string]string `json:"arguments,omitempty"`
	ErrorType *string           `json:"errorType,omitempty"`
	Message   *string           `json:"message,omitempty"`
}

type WorkPlanBidRanks struct {
	BiddingTieBreaker          *string `json:"biddingTieBreaker,omitempty"`
	Id                         *string `json:"id,omitempty"`
	SelfUri                    *string `json:"selfUri,omitempty"`
	WorkPlanBiddingPerformance *int    `json:"workPlanBiddingPerformance,omitempty"`
}

type WritableDivision struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}
