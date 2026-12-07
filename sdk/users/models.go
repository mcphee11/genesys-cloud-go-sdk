package users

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

type Adjacents struct {
	DirectReports []*User `json:"directReports,omitempty"`
	Siblings      []*User `json:"siblings,omitempty"`
	Superiors     []*User `json:"superiors,omitempty"`
}

type AgentOwnedRouting struct {
	EnableAgentOwnedCallbacks  *bool `json:"enableAgentOwnedCallbacks,omitempty"`
	MaxOwnedCallbackDelayHours *int  `json:"maxOwnedCallbackDelayHours,omitempty"`
	MaxOwnedCallbackHours      *int  `json:"maxOwnedCallbackHours,omitempty"`
}

type AuthenticationExtensionsLargeBlobOutputs struct {
	Blob      *bool `json:"blob,omitempty"`
	Supported *bool `json:"supported,omitempty"`
}

type AuthenticationExtensionsPRFOutputs struct {
	Enabled *bool             `json:"enabled,omitempty"`
	Results map[string]string `json:"results,omitempty"`
}

type AuthenticatorAttestationResponse struct {
	AttestationObject string   `json:"attestationObject"`
	ClientDataJSON    string   `json:"clientDataJSON"`
	Transports        []string `json:"transports,omitempty"`
}

type AuthenticatorSelection struct {
	AuthenticatorAttachment *string `json:"authenticatorAttachment,omitempty"`
	RequireResidentKey      *bool   `json:"requireResidentKey,omitempty"`
	ResidentKey             *string `json:"residentKey,omitempty"`
	UserVerification        *string `json:"userVerification,omitempty"`
}

type AutoAnswerSetting struct {
	Enabled bool `json:"enabled"`
}

type AutoAnswerSettings struct {
	Settings map[string]*AutoAnswerSetting `json:"settings"`
}

type BeginWebAuthnRegistrationResponse struct {
	PublicKey *PublicKeyCredentialCreationOptions `json:"publicKey"`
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

type CallForwarding struct {
	Calls        []*CallRoute `json:"calls,omitempty"`
	Enabled      *bool        `json:"enabled,omitempty"`
	Id           *string      `json:"id,omitempty"`
	ModifiedDate *string      `json:"modifiedDate,omitempty"`
	Name         *string      `json:"name,omitempty"`
	PhoneNumber  *string      `json:"phoneNumber,omitempty"`
	SelfUri      *string      `json:"selfUri,omitempty"`
	User         *User        `json:"user,omitempty"`
	Voicemail    *string      `json:"voicemail,omitempty"`
}

type CallRoute struct {
	Targets []*CallTarget `json:"targets,omitempty"`
}

type CallTarget struct {
	Type  *string `json:"type,omitempty"`
	Value *string `json:"value,omitempty"`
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

type ChangeMyPasswordRequest struct {
	NewPassword string `json:"newPassword"`
	OldPassword string `json:"oldPassword"`
}

type ChangePasswordRequest struct {
	NewPassword string `json:"newPassword"`
}

type Chat struct {
	JabberId *string `json:"jabberId,omitempty"`
}

type ChatFavorite struct {
	ExternalId string `json:"externalId"`
	Id         string `json:"id"`
}

type ChatItem struct {
	ChatType        string        `json:"chatType"`
	DateClosed      *string       `json:"dateClosed,omitempty"`
	DateLastMessage *string       `json:"dateLastMessage,omitempty"`
	Favorite        *ChatFavorite `json:"favorite,omitempty"`
	Id              *string       `json:"id,omitempty"`
	Images          []*Image      `json:"images,omitempty"`
	Name            *string       `json:"name,omitempty"`
	Open            bool          `json:"open"`
	Room            *Room         `json:"room,omitempty"`
	SelfUri         *string       `json:"selfUri,omitempty"`
	User            *ChatUserRef  `json:"user,omitempty"`
}

type ChatItemCursorListing struct {
	Entities    []*ChatItem `json:"entities,omitempty"`
	NextUri     *string     `json:"nextUri,omitempty"`
	PreviousUri *string     `json:"previousUri,omitempty"`
	SelfUri     *string     `json:"selfUri,omitempty"`
}

type ChatPresence struct {
	DateModified         *string               `json:"dateModified,omitempty"`
	Message              *string               `json:"message,omitempty"`
	OrganizationPresence *OrganizationPresence `json:"organizationPresence,omitempty"`
	OutOfOffice          *OutOfOffice          `json:"outOfOffice,omitempty"`
	Source               *string               `json:"source,omitempty"`
	SystemPresence       *string               `json:"systemPresence,omitempty"`
}

type ChatUserRef struct {
	Id           *string       `json:"id,omitempty"`
	Inactive     *bool         `json:"inactive,omitempty"`
	Integrations []*Contact    `json:"integrations,omitempty"`
	Jid          *string       `json:"jid,omitempty"`
	Name         *string       `json:"name,omitempty"`
	Presence     *ChatPresence `json:"presence,omitempty"`
	SelfUri      *string       `json:"selfUri,omitempty"`
}

type ClientExtensionResults struct {
	Appid            *bool                                     `json:"appid,omitempty"`
	CredProps        *CredentialPropertiesOutput               `json:"credProps,omitempty"`
	HmacCreateSecret *bool                                     `json:"hmacCreateSecret,omitempty"`
	LargeBlob        *AuthenticationExtensionsLargeBlobOutputs `json:"largeBlob,omitempty"`
	Prf              *AuthenticationExtensionsPRFOutputs       `json:"prf,omitempty"`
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

type Coretype struct {
	Current              *bool                 `json:"current,omitempty"`
	DateCreated          *string               `json:"dateCreated,omitempty"`
	Id                   *string               `json:"id,omitempty"`
	ItemValidationFields []string              `json:"itemValidationFields,omitempty"`
	ItemValidationLimits *ItemValidationLimits `json:"itemValidationLimits,omitempty"`
	Name                 *string               `json:"name,omitempty"`
	Schema               *Schema               `json:"schema,omitempty"`
	SelfUri              *string               `json:"selfUri,omitempty"`
	ValidationFields     []string              `json:"validationFields,omitempty"`
	ValidationLimits     *ValidationLimits     `json:"validationLimits,omitempty"`
	Version              *int                  `json:"version,omitempty"`
}

type CoretypeListing struct {
	Entities []*Coretype `json:"entities,omitempty"`
	SelfUri  *string     `json:"selfUri,omitempty"`
	Total    *int64      `json:"total,omitempty"`
}

type CreateUser struct {
	Addresses  []*Contact `json:"addresses,omitempty"`
	Department *string    `json:"department,omitempty"`
	DivisionId string     `json:"divisionId"`
	Email      string     `json:"email"`
	Name       string     `json:"name"`
	Password   *string    `json:"password,omitempty"`
	State      *string    `json:"state,omitempty"`
	Title      *string    `json:"title,omitempty"`
}

type CreateVerifierRequest struct {
	Algorithm  *string `json:"algorithm,omitempty"`
	Default    *bool   `json:"default,omitempty"`
	Digits     *int    `json:"digits,omitempty"`
	Enabled    *bool   `json:"enabled,omitempty"`
	Name       string  `json:"name"`
	Period     *int    `json:"period,omitempty"`
	SecretSize *int    `json:"secretSize,omitempty"`
}

type CreateVerifierResponse struct {
	Default                  *bool   `json:"default,omitempty"`
	Enabled                  *bool   `json:"enabled,omitempty"`
	EncodedQuickResponseCode *string `json:"encodedQuickResponseCode,omitempty"`
	Id                       *string `json:"id,omitempty"`
	KeyUri                   *string `json:"keyUri,omitempty"`
	Name                     *string `json:"name,omitempty"`
	Type                     *string `json:"type,omitempty"`
}

type Credential struct {
	CredentialFields map[string]string `json:"credentialFields,omitempty"`
	Id               *string           `json:"id,omitempty"`
	Name             *string           `json:"name,omitempty"`
	SelfUri          *string           `json:"selfUri,omitempty"`
	Type             *CredentialType   `json:"type"`
}

type CredentialDescriptor struct {
	Id         string   `json:"id"`
	Transports []string `json:"transports,omitempty"`
	Type       string   `json:"type"`
}

type CredentialParameter struct {
	Alg  int    `json:"alg"`
	Type string `json:"type"`
}

type CredentialPropertiesOutput struct {
	Rk *bool `json:"rk,omitempty"`
}

type CredentialType struct {
	DisplayOrder []string       `json:"displayOrder,omitempty"`
	Id           *string        `json:"id,omitempty"`
	Name         *string        `json:"name,omitempty"`
	Properties   map[string]any `json:"properties,omitempty"`
	Required     []string       `json:"required,omitempty"`
}

type DataSchema struct {
	AppliesTo   []string            `json:"appliesTo,omitempty"`
	CreatedBy   *DomainEntityRef    `json:"createdBy,omitempty"`
	DateCreated *string             `json:"dateCreated,omitempty"`
	Enabled     *bool               `json:"enabled,omitempty"`
	Id          *string             `json:"id,omitempty"`
	JsonSchema  *JsonSchemaDocument `json:"jsonSchema"`
	Name        *string             `json:"name,omitempty"`
	SelfUri     *string             `json:"selfUri,omitempty"`
	Version     int                 `json:"version"`
}

type DataSchemaListing struct {
	Entities []*DataSchema `json:"entities,omitempty"`
	SelfUri  *string       `json:"selfUri,omitempty"`
	Total    *int64        `json:"total,omitempty"`
}

type DeleteVerifierResponse struct {
	DefaultVerifier *Verifier `json:"defaultVerifier,omitempty"`
}

type DevelopmentActivity struct {
	ArchivalMode     *string          `json:"archivalMode,omitempty"`
	Attendees        []*UserReference `json:"attendees,omitempty"`
	CreatedBy        *UserReference   `json:"createdBy,omitempty"`
	DateCompleted    *string          `json:"dateCompleted,omitempty"`
	DateCreated      *string          `json:"dateCreated,omitempty"`
	DateDue          *string          `json:"dateDue,omitempty"`
	Facilitator      *UserReference   `json:"facilitator,omitempty"`
	Id               *string          `json:"id,omitempty"`
	IsLatest         *bool            `json:"isLatest,omitempty"`
	IsModuleArchived *bool            `json:"isModuleArchived,omitempty"`
	IsOverdue        *bool            `json:"isOverdue,omitempty"`
	IsPassed         *bool            `json:"isPassed,omitempty"`
	Name             *string          `json:"name,omitempty"`
	PercentageScore  *float32         `json:"percentageScore,omitempty"`
	SelfUri          *string          `json:"selfUri,omitempty"`
	Status           *string          `json:"status,omitempty"`
	Type             *string          `json:"type,omitempty"`
}

type DevelopmentActivityAggregateParam struct {
	Filter   *DevelopmentActivityAggregateQueryRequestFilter `json:"filter"`
	GroupBy  []string                                        `json:"groupBy,omitempty"`
	Interval string                                          `json:"interval"`
	Metrics  []string                                        `json:"metrics,omitempty"`
}

type DevelopmentActivityAggregateQueryRequestClause struct {
	Predicates []*DevelopmentActivityAggregateQueryRequestPredicate `json:"predicates"`
	Type       string                                               `json:"type"`
}

type DevelopmentActivityAggregateQueryRequestFilter struct {
	Clauses []*DevelopmentActivityAggregateQueryRequestClause `json:"clauses"`
	Type    string                                            `json:"type"`
}

type DevelopmentActivityAggregateQueryRequestPredicate struct {
	Dimension string `json:"dimension"`
	Value     string `json:"value"`
}

type DevelopmentActivityAggregateQueryResponseData struct {
	Interval *string                                            `json:"interval,omitempty"`
	Metrics  []*DevelopmentActivityAggregateQueryResponseMetric `json:"metrics,omitempty"`
}

type DevelopmentActivityAggregateQueryResponseGroupedData struct {
	Data  []*DevelopmentActivityAggregateQueryResponseData `json:"data,omitempty"`
	Group map[string]string                                `json:"group,omitempty"`
}

type DevelopmentActivityAggregateQueryResponseMetric struct {
	Metric *string                                              `json:"metric,omitempty"`
	Stats  *DevelopmentActivityAggregateQueryResponseStatistics `json:"stats,omitempty"`
}

type DevelopmentActivityAggregateQueryResponseStatistics struct {
	Count *int     `json:"count,omitempty"`
	Max   *float64 `json:"max,omitempty"`
	Min   *float64 `json:"min,omitempty"`
	Sum   *float64 `json:"sum,omitempty"`
}

type DevelopmentActivityAggregateResponse struct {
	Results []*DevelopmentActivityAggregateQueryResponseGroupedData `json:"results,omitempty"`
}

type DevelopmentActivityListing struct {
	Entities    []*DevelopmentActivity `json:"entities,omitempty"`
	FirstUri    *string                `json:"firstUri,omitempty"`
	LastUri     *string                `json:"lastUri,omitempty"`
	NextUri     *string                `json:"nextUri,omitempty"`
	PageCount   *int                   `json:"pageCount,omitempty"`
	PageNumber  *int                   `json:"pageNumber,omitempty"`
	PageSize    *int                   `json:"pageSize,omitempty"`
	PreviousUri *string                `json:"previousUri,omitempty"`
	SelfUri     *string                `json:"selfUri,omitempty"`
	Total       *int64                 `json:"total,omitempty"`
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

type DomainEntityRef struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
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

type Empty struct {
}

type Entity struct {
	Id *string `json:"id,omitempty"`
}

type ExpansionCriterium struct {
	Threshold *float64 `json:"threshold,omitempty"`
	Type      *string  `json:"type,omitempty"`
}

type FieldConfig struct {
	EntityType    *string    `json:"entityType,omitempty"`
	Id            *string    `json:"id,omitempty"`
	Name          *string    `json:"name,omitempty"`
	SchemaVersion *string    `json:"schemaVersion,omitempty"`
	Sections      []*Section `json:"sections,omitempty"`
	SelfUri       *string    `json:"selfUri,omitempty"`
	State         *string    `json:"state,omitempty"`
	Version       *string    `json:"version,omitempty"`
}

type FieldConfigs struct {
	Group  *FieldConfig `json:"group,omitempty"`
	Org    *FieldConfig `json:"org,omitempty"`
	Person *FieldConfig `json:"person,omitempty"`
}

type FieldList struct {
	CustomLabels    *bool                     `json:"customLabels,omitempty"`
	Gdpr            *bool                     `json:"gdpr,omitempty"`
	InstructionText *string                   `json:"instructionText,omitempty"`
	Key             *string                   `json:"key,omitempty"`
	LabelKeys       []string                  `json:"labelKeys,omitempty"`
	Params          map[string]map[string]any `json:"params,omitempty"`
	Repeatable      *bool                     `json:"repeatable,omitempty"`
	Required        *bool                     `json:"required,omitempty"`
	State           *string                   `json:"state,omitempty"`
	Type            *string                   `json:"type,omitempty"`
}

type FinishWebAuthnRegistrationRequest struct {
	Credential *PublicKeyCredentialCreationResponse `json:"credential"`
	Default    *bool                                `json:"default,omitempty"`
	Name       string                               `json:"name"`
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

type GeolocationSettings struct {
	Enabled   *bool   `json:"enabled,omitempty"`
	Id        *string `json:"id,omitempty"`
	MapboxKey *string `json:"mapboxKey,omitempty"`
	Name      *string `json:"name,omitempty"`
	SelfUri   *string `json:"selfUri,omitempty"`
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

type ItemValidationLimits struct {
	MaxLength *MaxLength `json:"maxLength"`
	MinLength *MinLength `json:"minLength"`
}

type Items struct {
	Pattern *string `json:"pattern,omitempty"`
	Type    *string `json:"type,omitempty"`
}

type JsonSchemaDocument struct {
	AdditionalProperties map[string]any            `json:"additionalProperties,omitempty"`
	Description          *string                   `json:"description,omitempty"`
	Id                   *string                   `json:"id,omitempty"`
	Properties           map[string]map[string]any `json:"properties,omitempty"`
	Required             []string                  `json:"required,omitempty"`
	Schema               *string                   `json:"$schema,omitempty"`
	Title                *string                   `json:"title,omitempty"`
	Type                 *string                   `json:"type,omitempty"`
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

type MaxLength struct {
	Max int64 `json:"max"`
	Min int64 `json:"min"`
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

type MinLength struct {
	Max int64 `json:"max"`
	Min int64 `json:"min"`
}

type NamedEntity struct {
	Id   *string `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
}

type OAuthLastTokenIssued struct {
	DateIssued *string `json:"dateIssued,omitempty"`
}

type OrgOAuthClient struct {
	AuthorizedGrantType string           `json:"authorizedGrantType"`
	CreatedBy           *DomainEntityRef `json:"createdBy,omitempty"`
	DateCreated         *string          `json:"dateCreated,omitempty"`
	DateModified        *string          `json:"dateModified,omitempty"`
	DateToDelete        *string          `json:"dateToDelete,omitempty"`
	Id                  *string          `json:"id,omitempty"`
	ModifiedBy          *DomainEntityRef `json:"modifiedBy,omitempty"`
	Name                string           `json:"name"`
	Organization        *NamedEntity     `json:"organization,omitempty"`
	RoleDivisions       []*RoleDivision  `json:"roleDivisions,omitempty"`
	Scope               []string         `json:"scope,omitempty"`
	State               *string          `json:"state,omitempty"`
}

type OrgUser struct {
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
	Organization        *Organization            `json:"organization,omitempty"`
	OutOfOffice         *OutOfOffice             `json:"outOfOffice,omitempty"`
	PreferredName       *string                  `json:"preferredName,omitempty"`
	Presence            *UserPresence            `json:"presence,omitempty"`
	PrimaryContactInfo  []*Contact               `json:"primaryContactInfo,omitempty"`
	ProfileSkills       []string                 `json:"profileSkills,omitempty"`
	RoutingStatus       *RoutingStatus           `json:"routingStatus,omitempty"`
	Skills              []*UserRoutingSkill      `json:"skills,omitempty"`
	State               *string                  `json:"state,omitempty"`
	Station             *UserStations            `json:"station,omitempty"`
	Team                *Team                    `json:"team,omitempty"`
	Title               *string                  `json:"title,omitempty"`
	Username            *string                  `json:"username,omitempty"`
	Version             int                      `json:"version"`
	WorkPlanBidRanks    *WorkPlanBidRanks        `json:"workPlanBidRanks,omitempty"`
}

type Organization struct {
	DefaultCountryCode *string         `json:"defaultCountryCode,omitempty"`
	DefaultLanguage    *string         `json:"defaultLanguage,omitempty"`
	DefaultSiteId      *string         `json:"defaultSiteId,omitempty"`
	Domain             *string         `json:"domain,omitempty"`
	Features           map[string]bool `json:"features,omitempty"`
	Id                 *string         `json:"id,omitempty"`
	Name               *string         `json:"name,omitempty"`
	ProductPlatform    *string         `json:"productPlatform,omitempty"`
	SelfUri            *string         `json:"selfUri,omitempty"`
	State              *string         `json:"state,omitempty"`
	SupportURI         *string         `json:"supportURI,omitempty"`
	ThirdPartyOrgName  *string         `json:"thirdPartyOrgName,omitempty"`
	ThirdPartyURI      *string         `json:"thirdPartyURI,omitempty"`
	Version            int             `json:"version"`
	VoicemailEnabled   *bool           `json:"voicemailEnabled,omitempty"`
}

type OrganizationPresence struct {
	CreatedBy      *User             `json:"createdBy,omitempty"`
	CreatedDate    *string           `json:"createdDate,omitempty"`
	Deactivated    *bool             `json:"deactivated,omitempty"`
	Id             *string           `json:"id,omitempty"`
	LanguageLabels map[string]string `json:"languageLabels"`
	ModifiedBy     *User             `json:"modifiedBy,omitempty"`
	ModifiedDate   *string           `json:"modifiedDate,omitempty"`
	Name           *string           `json:"name,omitempty"`
	Primary        *bool             `json:"primary,omitempty"`
	SelfUri        *string           `json:"selfUri,omitempty"`
	SystemPresence *string           `json:"systemPresence,omitempty"`
}

type OrganizationPresenceDefinition struct {
	Deactivated    *bool             `json:"deactivated,omitempty"`
	DivisionId     *string           `json:"divisionId,omitempty"`
	Id             *string           `json:"id,omitempty"`
	LanguageLabels map[string]string `json:"languageLabels"`
	Name           *string           `json:"name,omitempty"`
	SelfUri        *string           `json:"selfUri,omitempty"`
	SystemPresence *string           `json:"systemPresence,omitempty"`
	Type           *string           `json:"type,omitempty"`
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

type PatchUser struct {
	AcdAutoAnswer *bool   `json:"acdAutoAnswer,omitempty"`
	Id            *string `json:"id,omitempty"`
}

type PresenceDefinition struct {
	Id             *string `json:"id,omitempty"`
	SelfUri        *string `json:"selfUri,omitempty"`
	SystemPresence *string `json:"systemPresence,omitempty"`
}

type PublicKeyCredentialCreationOptions struct {
	Attestation            *string                   `json:"attestation,omitempty"`
	AttestationFormats     []string                  `json:"attestationFormats,omitempty"`
	AuthenticatorSelection *AuthenticatorSelection   `json:"authenticatorSelection,omitempty"`
	Challenge              string                    `json:"challenge"`
	ExcludeCredentials     []*CredentialDescriptor   `json:"excludeCredentials,omitempty"`
	Extensions             map[string]map[string]any `json:"extensions,omitempty"`
	Hints                  []string                  `json:"hints,omitempty"`
	PubKeyCredParams       []*CredentialParameter    `json:"pubKeyCredParams"`
	Rp                     *RelyingPartyEntity       `json:"rp"`
	Timeout                *int                      `json:"timeout,omitempty"`
	User                   *UserEntity               `json:"user"`
}

type PublicKeyCredentialCreationResponse struct {
	AuthenticatorAttachment *string                           `json:"authenticatorAttachment,omitempty"`
	ClientExtensionResults  *ClientExtensionResults           `json:"clientExtensionResults,omitempty"`
	Id                      string                            `json:"id"`
	RawId                   string                            `json:"rawId"`
	Response                *AuthenticatorAttestationResponse `json:"response"`
	Type                    string                            `json:"type"`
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

type RelyingPartyEntity struct {
	Id   string `json:"id"`
	Name string `json:"name"`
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

type RoleDivision struct {
	DivisionId string `json:"divisionId"`
	RoleId     string `json:"roleId"`
}

type Room struct {
	DateCreated      *string                 `json:"dateCreated,omitempty"`
	Description      *string                 `json:"description,omitempty"`
	Id               *string                 `json:"id,omitempty"`
	Jid              *string                 `json:"jid,omitempty"`
	Name             *string                 `json:"name,omitempty"`
	Owners           []*UserReference        `json:"owners,omitempty"`
	ParticipantLimit *int                    `json:"participantLimit,omitempty"`
	PinnedMessages   []*AddressableEntityRef `json:"pinnedMessages,omitempty"`
	RoomType         *string                 `json:"roomType,omitempty"`
	SelfUri          *string                 `json:"selfUri,omitempty"`
	Subject          *string                 `json:"subject,omitempty"`
}

type RoutingRule struct {
	Operator    *string  `json:"operator,omitempty"`
	Threshold   *int     `json:"threshold,omitempty"`
	WaitSeconds *float64 `json:"waitSeconds,omitempty"`
}

type RoutingSkill struct {
	DateModified *string   `json:"dateModified,omitempty"`
	Division     *Division `json:"division,omitempty"`
	Id           *string   `json:"id,omitempty"`
	Name         string    `json:"name"`
	SelfUri      *string   `json:"selfUri,omitempty"`
	State        *string   `json:"state,omitempty"`
	Version      *string   `json:"version,omitempty"`
}

type RoutingStatus struct {
	StartTime *string `json:"startTime,omitempty"`
	Status    *string `json:"status,omitempty"`
	UserId    *string `json:"userId,omitempty"`
}

type Schema struct {
	Description *string  `json:"description,omitempty"`
	Items       *Items   `json:"items,omitempty"`
	Pattern     *string  `json:"pattern,omitempty"`
	Title       *string  `json:"title,omitempty"`
	Type        []string `json:"type,omitempty"`
}

type SchemaQuantityLimits struct {
	Id                             *string `json:"id,omitempty"`
	MaxFieldDescriptionCharacters  *int    `json:"maxFieldDescriptionCharacters,omitempty"`
	MaxFieldNameCharacters         *int    `json:"maxFieldNameCharacters,omitempty"`
	MaxFieldTitleCharacters        *int    `json:"maxFieldTitleCharacters,omitempty"`
	MaxNumberOfFieldsPerOrg        *int    `json:"maxNumberOfFieldsPerOrg,omitempty"`
	MaxNumberOfFieldsPerSchema     *int    `json:"maxNumberOfFieldsPerSchema,omitempty"`
	MaxNumberOfSchemasPerOrg       *int    `json:"maxNumberOfSchemasPerOrg,omitempty"`
	MaxSchemaDescriptionCharacters *int    `json:"maxSchemaDescriptionCharacters,omitempty"`
	MaxSchemaNameCharacters        *int    `json:"maxSchemaNameCharacters,omitempty"`
	MinFieldDescriptionCharacters  *int    `json:"minFieldDescriptionCharacters,omitempty"`
	MinFieldNameCharacters         *int    `json:"minFieldNameCharacters,omitempty"`
	MinFieldTitleCharacters        *int    `json:"minFieldTitleCharacters,omitempty"`
	MinSchemaDescriptionCharacters *int    `json:"minSchemaDescriptionCharacters,omitempty"`
	MinSchemaNameCharacters        *int    `json:"minSchemaNameCharacters,omitempty"`
	Name                           *string `json:"name,omitempty"`
	SelfUri                        *string `json:"selfUri,omitempty"`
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

type SearchSort struct {
	SortBy    *string `json:"sortBy,omitempty"`
	SortOrder *string `json:"sortOrder,omitempty"`
}

type Section struct {
	FieldList       []*FieldList `json:"fieldList,omitempty"`
	InstructionText *string      `json:"instructionText,omitempty"`
	Key             *string      `json:"key,omitempty"`
	State           *string      `json:"state,omitempty"`
}

type ServerDate struct {
	CurrentDate *string `json:"currentDate,omitempty"`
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

type TokenInfo struct {
	Amr              []string             `json:"amr,omitempty"`
	AuthorizedScope  []string             `json:"authorizedScope,omitempty"`
	ClonedUser       *TokenInfoClonedUser `json:"clonedUser,omitempty"`
	DateTokenIdles   *string              `json:"dateTokenIdles,omitempty"`
	HomeOrganization *NamedEntity         `json:"homeOrganization,omitempty"`
	OAuthClient      *OrgOAuthClient      `json:"OAuthClient,omitempty"`
	Organization     *NamedEntity         `json:"organization,omitempty"`
}

type TokenInfoClonedUser struct {
	Id           *string `json:"id,omitempty"`
	Organization *Entity `json:"organization,omitempty"`
}

type TrusteeAuthorization struct {
	Permissions []string `json:"permissions,omitempty"`
}

type Trustor struct {
	Authorization *TrusteeAuthorization `json:"authorization,omitempty"`
	CreatedBy     *OrgUser              `json:"createdBy,omitempty"`
	DateCreated   *string               `json:"dateCreated,omitempty"`
	Enabled       bool                  `json:"enabled"`
	Id            *string               `json:"id,omitempty"`
	Organization  *Organization         `json:"organization,omitempty"`
	SelfUri       *string               `json:"selfUri,omitempty"`
}

type TrustorEntityListing struct {
	Entities    []*Trustor `json:"entities,omitempty"`
	FirstUri    *string    `json:"firstUri,omitempty"`
	LastUri     *string    `json:"lastUri,omitempty"`
	NextUri     *string    `json:"nextUri,omitempty"`
	PageCount   *int       `json:"pageCount,omitempty"`
	PageNumber  *int       `json:"pageNumber,omitempty"`
	PageSize    *int       `json:"pageSize,omitempty"`
	PreviousUri *string    `json:"previousUri,omitempty"`
	SelfUri     *string    `json:"selfUri,omitempty"`
	Total       *int64     `json:"total,omitempty"`
}

type UpdateUser struct {
	AcdAutoAnswer      *bool         `json:"acdAutoAnswer,omitempty"`
	Addresses          []*Contact    `json:"addresses,omitempty"`
	Biography          *Biography    `json:"biography,omitempty"`
	Certifications     []string      `json:"certifications,omitempty"`
	Chat               *Chat         `json:"chat,omitempty"`
	Department         *string       `json:"department,omitempty"`
	Email              *string       `json:"email,omitempty"`
	EmployerInfo       *EmployerInfo `json:"employerInfo,omitempty"`
	Groups             []*Group      `json:"groups,omitempty"`
	Id                 *string       `json:"id,omitempty"`
	Images             []*Image      `json:"images,omitempty"`
	Locations          []*Location   `json:"locations,omitempty"`
	Manager            *string       `json:"manager,omitempty"`
	Name               *string       `json:"name,omitempty"`
	PreferredName      *string       `json:"preferredName,omitempty"`
	PrimaryContactInfo []*Contact    `json:"primaryContactInfo,omitempty"`
	ProfileSkills      []string      `json:"profileSkills,omitempty"`
	SelfUri            *string       `json:"selfUri,omitempty"`
	State              *string       `json:"state,omitempty"`
	Title              *string       `json:"title,omitempty"`
	Username           *string       `json:"username,omitempty"`
	Version            int           `json:"version"`
}

type UpdateVerifierRequest struct {
	Credential *Credential `json:"credential,omitempty"`
	Default    *bool       `json:"default,omitempty"`
	Enabled    *bool       `json:"enabled,omitempty"`
	Name       string      `json:"name"`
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

type UserCursorEntityListing struct {
	Cursor   *string `json:"cursor,omitempty"`
	Entities []*User `json:"entities,omitempty"`
	NextUri  *string `json:"nextUri,omitempty"`
	Results  *int    `json:"results,omitempty"`
	SelfUri  *string `json:"selfUri,omitempty"`
}

type UserCustomAttributes struct {
	Attributes map[string]map[string]any `json:"attributes"`
	Id         *string                   `json:"id,omitempty"`
	Name       *string                   `json:"name,omitempty"`
	Schema     *DataSchema               `json:"schema,omitempty"`
	SelfUri    *string                   `json:"selfUri,omitempty"`
	UserId     *string                   `json:"userId,omitempty"`
}

type UserCustomAttributesUpdateRequest struct {
	Attributes    map[string]map[string]any `json:"attributes"`
	SchemaId      *string                   `json:"schemaId,omitempty"`
	SchemaVersion *int                      `json:"schemaVersion,omitempty"`
}

type UserEntity struct {
	DisplayName string `json:"displayName"`
	Id          string `json:"id"`
	Name        string `json:"name"`
}

type UserEntityListing struct {
	Entities    []*User `json:"entities,omitempty"`
	FirstUri    *string `json:"firstUri,omitempty"`
	LastUri     *string `json:"lastUri,omitempty"`
	NextUri     *string `json:"nextUri,omitempty"`
	PageCount   *int    `json:"pageCount,omitempty"`
	PageNumber  *int    `json:"pageNumber,omitempty"`
	PageSize    *int    `json:"pageSize,omitempty"`
	PreviousUri *string `json:"previousUri,omitempty"`
	SelfUri     *string `json:"selfUri,omitempty"`
	Total       *int64  `json:"total,omitempty"`
}

type UserExpands struct {
	Authorization       *UserAuthorization       `json:"authorization,omitempty"`
	ConversationSummary *UserConversationSummary `json:"conversationSummary,omitempty"`
	Geolocation         *Geolocation             `json:"geolocation,omitempty"`
	IntegrationPresence *UserPresence            `json:"integrationPresence,omitempty"`
	OutOfOffice         *OutOfOffice             `json:"outOfOffice,omitempty"`
	Presence            *UserPresence            `json:"presence,omitempty"`
	RoutingStatus       *RoutingStatus           `json:"routingStatus,omitempty"`
	Station             *UserStations            `json:"station,omitempty"`
}

type UserExternalIdentifier struct {
	AuthorityName string  `json:"authorityName"`
	ExternalKey   string  `json:"externalKey"`
	SelfUri       *string `json:"selfUri,omitempty"`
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

type UserLanguageEntityListing struct {
	Entities    []*UserRoutingLanguage `json:"entities,omitempty"`
	FirstUri    *string                `json:"firstUri,omitempty"`
	LastUri     *string                `json:"lastUri,omitempty"`
	NextUri     *string                `json:"nextUri,omitempty"`
	PageCount   *int                   `json:"pageCount,omitempty"`
	PageNumber  *int                   `json:"pageNumber,omitempty"`
	PageSize    *int                   `json:"pageSize,omitempty"`
	PreviousUri *string                `json:"previousUri,omitempty"`
	SelfUri     *string                `json:"selfUri,omitempty"`
	Total       *int64                 `json:"total,omitempty"`
}

type UserMe struct {
	AcdAutoAnswer                 *bool                             `json:"acdAutoAnswer,omitempty"`
	Addresses                     []*Contact                        `json:"addresses,omitempty"`
	Adjacents                     *Adjacents                        `json:"adjacents,omitempty"`
	Authorization                 *UserAuthorization                `json:"authorization,omitempty"`
	AutoAnswerSettings            *AutoAnswerSettings               `json:"autoAnswerSettings,omitempty"`
	Biography                     *Biography                        `json:"biography,omitempty"`
	Certifications                []string                          `json:"certifications,omitempty"`
	Chat                          *Chat                             `json:"chat,omitempty"`
	ConversationSummary           *UserConversationSummary          `json:"conversationSummary,omitempty"`
	Date                          *ServerDate                       `json:"date,omitempty"`
	DateLastLogin                 *string                           `json:"dateLastLogin,omitempty"`
	DateWelcomeSent               *string                           `json:"dateWelcomeSent,omitempty"`
	Department                    *string                           `json:"department,omitempty"`
	DirectReports                 []*User                           `json:"directReports,omitempty"`
	Division                      *Division                         `json:"division,omitempty"`
	DivisionedPresenceDefinitions []*OrganizationPresenceDefinition `json:"divisionedPresenceDefinitions,omitempty"`
	Email                         *string                           `json:"email,omitempty"`
	EmployerInfo                  *EmployerInfo                     `json:"employerInfo,omitempty"`
	Favorites                     []*User                           `json:"favorites,omitempty"`
	FieldConfigs                  *FieldConfigs                     `json:"fieldConfigs,omitempty"`
	Geolocation                   *Geolocation                      `json:"geolocation,omitempty"`
	GeolocationSettings           *GeolocationSettings              `json:"geolocationSettings,omitempty"`
	Groups                        []*Group                          `json:"groups,omitempty"`
	Id                            *string                           `json:"id,omitempty"`
	Images                        []*Image                          `json:"images,omitempty"`
	IntegrationPresence           *UserPresence                     `json:"integrationPresence,omitempty"`
	LanguagePreference            *string                           `json:"languagePreference,omitempty"`
	Languages                     []*UserRoutingLanguage            `json:"languages,omitempty"`
	LastTokenIssued               *OAuthLastTokenIssued             `json:"lastTokenIssued,omitempty"`
	LocationDefinitions           []*LocationDefinition             `json:"locationDefinitions,omitempty"`
	Locations                     []*Location                       `json:"locations,omitempty"`
	Manager                       *User                             `json:"manager,omitempty"`
	Name                          *string                           `json:"name,omitempty"`
	OrgAuthorization              []*DomainOrganizationRole         `json:"orgAuthorization,omitempty"`
	OrgProducts                   []*DomainOrganizationProduct      `json:"orgProducts,omitempty"`
	Organization                  *Organization                     `json:"organization,omitempty"`
	OutOfOffice                   *OutOfOffice                      `json:"outOfOffice,omitempty"`
	PreferredName                 *string                           `json:"preferredName,omitempty"`
	Presence                      *UserPresence                     `json:"presence,omitempty"`
	PresenceDefinitions           []*OrganizationPresence           `json:"presenceDefinitions,omitempty"`
	PrimaryContactInfo            []*Contact                        `json:"primaryContactInfo,omitempty"`
	ProfileSkills                 []string                          `json:"profileSkills,omitempty"`
	RoutingSkills                 []*RoutingSkill                   `json:"routingSkills,omitempty"`
	RoutingStatus                 *RoutingStatus                    `json:"routingStatus,omitempty"`
	SelfUri                       *string                           `json:"selfUri,omitempty"`
	Skills                        []*UserRoutingSkill               `json:"skills,omitempty"`
	State                         *string                           `json:"state,omitempty"`
	Station                       *UserStations                     `json:"station,omitempty"`
	Superiors                     []*User                           `json:"superiors,omitempty"`
	Team                          *Team                             `json:"team,omitempty"`
	Title                         *string                           `json:"title,omitempty"`
	Token                         *TokenInfo                        `json:"token,omitempty"`
	Trustors                      []*Trustor                        `json:"trustors,omitempty"`
	Username                      *string                           `json:"username,omitempty"`
	Version                       int                               `json:"version"`
	WorkPlanBidRanks              *WorkPlanBidRanks                 `json:"workPlanBidRanks,omitempty"`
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

type UserProfile struct {
	DateModified *string      `json:"dateModified,omitempty"`
	Expands      *UserExpands `json:"expands,omitempty"`
	Id           *string      `json:"id,omitempty"`
	Name         *string      `json:"name,omitempty"`
	SelfUri      *string      `json:"selfUri,omitempty"`
	State        *string      `json:"state,omitempty"`
	Version      int64        `json:"version"`
}

type UserProfileEntityListing struct {
	Entities    []*UserProfile `json:"entities,omitempty"`
	FirstUri    *string        `json:"firstUri,omitempty"`
	LastUri     *string        `json:"lastUri,omitempty"`
	NextUri     *string        `json:"nextUri,omitempty"`
	PageCount   *int           `json:"pageCount,omitempty"`
	PageNumber  *int           `json:"pageNumber,omitempty"`
	PageSize    *int           `json:"pageSize,omitempty"`
	PreviousUri *string        `json:"previousUri,omitempty"`
	SelfUri     *string        `json:"selfUri,omitempty"`
	Total       *int64         `json:"total,omitempty"`
}

type UserReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type UserRoutingLanguage struct {
	Id          *string  `json:"id,omitempty"`
	LanguageUri *string  `json:"languageUri,omitempty"`
	Name        *string  `json:"name,omitempty"`
	Proficiency *float64 `json:"proficiency,omitempty"`
	SelfUri     *string  `json:"selfUri,omitempty"`
	State       *string  `json:"state,omitempty"`
}

type UserRoutingLanguagePost struct {
	Id          string  `json:"id"`
	LanguageUri *string `json:"languageUri,omitempty"`
	Proficiency float64 `json:"proficiency"`
	SelfUri     *string `json:"selfUri,omitempty"`
}

type UserRoutingSkill struct {
	Id          *string  `json:"id,omitempty"`
	Name        *string  `json:"name,omitempty"`
	Proficiency *float64 `json:"proficiency,omitempty"`
	SelfUri     *string  `json:"selfUri,omitempty"`
	SkillUri    *string  `json:"skillUri,omitempty"`
	State       *string  `json:"state,omitempty"`
}

type UserRoutingSkillPost struct {
	Id          string  `json:"id"`
	Proficiency float64 `json:"proficiency"`
	SelfUri     *string `json:"selfUri,omitempty"`
	SkillUri    *string `json:"skillUri,omitempty"`
}

type UserSearchCriteria struct {
	DateFormat *string               `json:"dateFormat,omitempty"`
	EndValue   *string               `json:"endValue,omitempty"`
	Fields     []string              `json:"fields,omitempty"`
	Group      []*UserSearchCriteria `json:"group,omitempty"`
	Operator   *string               `json:"operator,omitempty"`
	StartValue *string               `json:"startValue,omitempty"`
	Type       string                `json:"type"`
	Value      *string               `json:"value,omitempty"`
	Values     []string              `json:"values,omitempty"`
}

type UserSearchRequest struct {
	EnforcePermissions        *bool                 `json:"enforcePermissions,omitempty"`
	Expand                    []string              `json:"expand,omitempty"`
	IntegrationPresenceSource *string               `json:"integrationPresenceSource,omitempty"`
	PageNumber                *int                  `json:"pageNumber,omitempty"`
	PageSize                  *int                  `json:"pageSize,omitempty"`
	Query                     []*UserSearchCriteria `json:"query,omitempty"`
	Sort                      []*SearchSort         `json:"sort,omitempty"`
	SortBy                    *string               `json:"sortBy,omitempty"`
	SortOrder                 *string               `json:"sortOrder,omitempty"`
}

type UserSkillEntityListing struct {
	Entities    []*UserRoutingSkill `json:"entities,omitempty"`
	FirstUri    *string             `json:"firstUri,omitempty"`
	LastUri     *string             `json:"lastUri,omitempty"`
	NextUri     *string             `json:"nextUri,omitempty"`
	PageCount   *int                `json:"pageCount,omitempty"`
	PageNumber  *int                `json:"pageNumber,omitempty"`
	PageSize    *int                `json:"pageSize,omitempty"`
	PreviousUri *string             `json:"previousUri,omitempty"`
	SelfUri     *string             `json:"selfUri,omitempty"`
	Total       *int64              `json:"total,omitempty"`
}

type UserState struct {
	State             *string `json:"state,omitempty"`
	StateChangeDate   *string `json:"stateChangeDate,omitempty"`
	StateChangeReason *string `json:"stateChangeReason,omitempty"`
	Version           *int    `json:"version,omitempty"`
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

type UsersSearchResponse struct {
	CurrentPage  *string  `json:"currentPage,omitempty"`
	NextPage     *string  `json:"nextPage,omitempty"`
	PageCount    int      `json:"pageCount"`
	PageNumber   int      `json:"pageNumber"`
	PageSize     int      `json:"pageSize"`
	PreviousPage *string  `json:"previousPage,omitempty"`
	Results      []*User  `json:"results"`
	Total        int64    `json:"total"`
	Types        []string `json:"types"`
}

type ValidateVerifierRequest struct {
	Enable *bool  `json:"enable,omitempty"`
	Token  string `json:"token"`
}

type ValidationLimits struct {
	MaxItems  *MaxLength `json:"maxItems,omitempty"`
	MaxLength *MaxLength `json:"maxLength,omitempty"`
	Maximum   *MaxLength `json:"maximum,omitempty"`
	MinItems  *MinLength `json:"minItems,omitempty"`
	MinLength *MinLength `json:"minLength,omitempty"`
	Minimum   *MinLength `json:"minimum,omitempty"`
}

type Verifier struct {
	Credential *Credential `json:"credential,omitempty"`
	Default    *bool       `json:"default,omitempty"`
	Enabled    *bool       `json:"enabled,omitempty"`
	Id         *string     `json:"id,omitempty"`
	Name       *string     `json:"name,omitempty"`
	SelfUri    *string     `json:"selfUri,omitempty"`
	Type       *string     `json:"type,omitempty"`
}

type VerifierEntityListing struct {
	Entities []*Verifier `json:"entities,omitempty"`
	SelfUri  *string     `json:"selfUri,omitempty"`
	Total    *int64      `json:"total,omitempty"`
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
