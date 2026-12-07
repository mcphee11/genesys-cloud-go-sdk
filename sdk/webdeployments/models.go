package webdeployments

type AdditionalLanguagesIntent struct {
	Id         *string         `json:"id,omitempty"`
	Utterances []*NluUtterance `json:"utterances,omitempty"`
}

type AdditionalLanguagesSynonyms struct {
	Synonyms []string `json:"synonyms,omitempty"`
}

type AddressableEntityRef struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type AgentVideoSettings struct {
	AllowCamera      *bool                    `json:"allowCamera,omitempty"`
	AllowMicrophone  *bool                    `json:"allowMicrophone,omitempty"`
	AllowScreenShare *bool                    `json:"allowScreenShare,omitempty"`
	Background       *string                  `json:"background,omitempty"`
	BackgroundImage  *BackgroundImageSettings `json:"backgroundImage,omitempty"`
}

type AuthenticationSettings struct {
	AllowSessionUpgrade *bool  `json:"allowSessionUpgrade,omitempty"`
	Enabled             bool   `json:"enabled"`
	IntegrationId       string `json:"integrationId"`
}

type AutoStart struct {
	Enabled *bool `json:"enabled,omitempty"`
}

type BackgroundImageSettings struct {
	Url *string `json:"url,omitempty"`
}

type Biography struct {
	Biography *string      `json:"biography,omitempty"`
	Education []*Education `json:"education,omitempty"`
	Hobbies   []string     `json:"hobbies,omitempty"`
	Interests []string     `json:"interests,omitempty"`
	Spouse    *string      `json:"spouse,omitempty"`
}

type BotMessengerProfile struct {
	AvatarUrl *string `json:"avatarUrl,omitempty"`
	Name      *string `json:"name,omitempty"`
}

type Chat struct {
	JabberId *string `json:"jabberId,omitempty"`
}

type CobrowseSettings struct {
	AllowAgentControl    *bool            `json:"allowAgentControl,omitempty"`
	AllowAgentNavigation *bool            `json:"allowAgentNavigation,omitempty"`
	AllowDraw            *bool            `json:"allowDraw,omitempty"`
	Channels             []string         `json:"channels,omitempty"`
	Enabled              *bool            `json:"enabled,omitempty"`
	MaskSelectors        []string         `json:"maskSelectors,omitempty"`
	PauseCriteria        []*PauseCriteria `json:"pauseCriteria,omitempty"`
	ReadonlySelectors    []string         `json:"readonlySelectors,omitempty"`
}

type CobrowseWebMessagingSession struct {
	CommunicationType *string `json:"communicationType,omitempty"`
	DateOfferEnds     *string `json:"dateOfferEnds,omitempty"`
	Id                *string `json:"id,omitempty"`
	JoinCode          *string `json:"joinCode,omitempty"`
	Name              *string `json:"name,omitempty"`
	SelfUri           *string `json:"selfUri,omitempty"`
	WebsocketUrl      *string `json:"websocketUrl,omitempty"`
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

type ConversationAppSettings struct {
	AutoStart                *AutoStart                      `json:"autoStart,omitempty"`
	ConversationClear        *ConversationClearSettings      `json:"conversationClear,omitempty"`
	ConversationDisconnect   *ConversationDisconnectSettings `json:"conversationDisconnect,omitempty"`
	Enabled                  *bool                           `json:"enabled,omitempty"`
	Humanize                 *Humanize                       `json:"humanize,omitempty"`
	Markdown                 *Markdown                       `json:"markdown,omitempty"`
	Notifications            *NotificationsSettings          `json:"notifications,omitempty"`
	SessionDurationSeconds   *int                            `json:"sessionDurationSeconds,omitempty"`
	ShowAgentTypingIndicator *bool                           `json:"showAgentTypingIndicator,omitempty"`
	ShowUserTypingIndicator  *bool                           `json:"showUserTypingIndicator,omitempty"`
}

type ConversationClearSettings struct {
	Enabled *bool `json:"enabled,omitempty"`
}

type ConversationDisconnectSettings struct {
	Enabled *bool   `json:"enabled,omitempty"`
	Type    *string `json:"type,omitempty"`
}

type CustomI18nLabels struct {
	Language        *string            `json:"language,omitempty"`
	LocalizedLabels []*LocalizedLabels `json:"localizedLabels,omitempty"`
}

type DeploymentIdentityResolutionConfig struct {
	Automerge         *IdentityResolutionAutomergeConfig `json:"automerge,omitempty"`
	Division          *WritableStarrableDivision         `json:"division,omitempty"`
	ExternalSource    *IdentityResolutionExternalSource  `json:"externalSource,omitempty"`
	ResolveIdentities bool                               `json:"resolveIdentities"`
	SelfUri           *string                            `json:"selfUri,omitempty"`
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

type EmployerInfo struct {
	DateHire     *string `json:"dateHire,omitempty"`
	EmployeeId   *string `json:"employeeId,omitempty"`
	EmployeeType *string `json:"employeeType,omitempty"`
	OfficialName *string `json:"officialName,omitempty"`
}

type Empty struct {
}

type ExpandableWebDeployment struct {
	AllowAllDomains  *bool                                      `json:"allowAllDomains,omitempty"`
	AllowedDomains   []string                                   `json:"allowedDomains,omitempty"`
	Configuration    *WebDeploymentConfigurationVersionResponse `json:"configuration"`
	DateCreated      *string                                    `json:"dateCreated,omitempty"`
	DateModified     *string                                    `json:"dateModified,omitempty"`
	Description      *string                                    `json:"description,omitempty"`
	Flow             *WebDeploymentFlowEntityRef                `json:"flow,omitempty"`
	Id               *string                                    `json:"id,omitempty"`
	LastModifiedUser *AddressableEntityRef                      `json:"lastModifiedUser,omitempty"`
	Name             string                                     `json:"name"`
	PushIntegrations []*PushIntegration                         `json:"pushIntegrations,omitempty"`
	SelfUri          *string                                    `json:"selfUri,omitempty"`
	Snippet          *string                                    `json:"snippet,omitempty"`
	Status           *string                                    `json:"status,omitempty"`
	SupportedContent *SupportedContentReference                 `json:"supportedContent,omitempty"`
}

type ExpandableWebDeploymentEntityListing struct {
	Entities    []*ExpandableWebDeployment `json:"entities,omitempty"`
	NextUri     *string                    `json:"nextUri,omitempty"`
	PreviousUri *string                    `json:"previousUri,omitempty"`
	SelfUri     *string                    `json:"selfUri,omitempty"`
	Total       *int64                     `json:"total,omitempty"`
}

type FileUploadMode struct {
	FileTypes     []string `json:"fileTypes,omitempty"`
	MaxFileSizeKB *int64   `json:"maxFileSizeKB,omitempty"`
}

type FileUploadSettings struct {
	EnableAttachments *bool             `json:"enableAttachments,omitempty"`
	Modes             []*FileUploadMode `json:"modes,omitempty"`
}

type FlowVersion struct {
	CommitVersion        *string              `json:"commitVersion,omitempty"`
	CompatibleFlowTypes  []string             `json:"compatibleFlowTypes,omitempty"`
	ConfigurationUri     *string              `json:"configurationUri,omitempty"`
	ConfigurationVersion *string              `json:"configurationVersion,omitempty"`
	CreatedBy            *User                `json:"createdBy,omitempty"`
	CreatedByClient      *DomainEntityRef     `json:"createdByClient,omitempty"`
	DateCheckedIn        *int64               `json:"dateCheckedIn,omitempty"`
	DateCreated          *int64               `json:"dateCreated,omitempty"`
	DatePublished        *string              `json:"datePublished,omitempty"`
	DatePublishedEnd     *string              `json:"datePublishedEnd,omitempty"`
	DateSaved            *int64               `json:"dateSaved,omitempty"`
	Debug                *bool                `json:"debug,omitempty"`
	GenerationId         *string              `json:"generationId,omitempty"`
	Id                   *string              `json:"id,omitempty"`
	InputSchema          *JsonSchemaDocument  `json:"inputSchema,omitempty"`
	Name                 *string              `json:"name,omitempty"`
	NluInfo              *NluInfo             `json:"nluInfo,omitempty"`
	OutputSchema         *JsonSchemaDocument  `json:"outputSchema,omitempty"`
	PublishResultUri     *string              `json:"publishResultUri,omitempty"`
	Secure               *bool                `json:"secure,omitempty"`
	SelfUri              *string              `json:"selfUri,omitempty"`
	SupportedLanguages   []*SupportedLanguage `json:"supportedLanguages,omitempty"`
	Type                 *string              `json:"type,omitempty"`
	VirtualAgentEnabled  *bool                `json:"virtualAgentEnabled,omitempty"`
}

type FormsTrackTrigger struct {
	CaptureDataOnFormAbandon bool   `json:"captureDataOnFormAbandon"`
	CaptureDataOnFormSubmit  bool   `json:"captureDataOnFormSubmit"`
	FormName                 string `json:"formName"`
	Selector                 string `json:"selector"`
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

type Humanize struct {
	Bot     *BotMessengerProfile `json:"bot,omitempty"`
	Enabled *bool                `json:"enabled,omitempty"`
}

type Icon struct {
	Url *string `json:"url,omitempty"`
}

type IdentityResolutionAutomergeConfig struct {
	AuthenticatedWebMessaging *bool `json:"authenticatedWebMessaging,omitempty"`
	WebTracking               *bool `json:"webTracking,omitempty"`
}

type IdentityResolutionExternalSource struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type IdleEventTrigger struct {
	EventName        string `json:"eventName"`
	IdleAfterSeconds *int64 `json:"idleAfterSeconds,omitempty"`
}

type Image struct {
	ImageUri   *string `json:"imageUri,omitempty"`
	Resolution *string `json:"resolution,omitempty"`
}

type Intent struct {
	Description *string `json:"description,omitempty"`
	Name        *string `json:"name,omitempty"`
}

type IntentDefinition struct {
	AdditionalLanguages  map[string]*AdditionalLanguagesIntent `json:"additionalLanguages,omitempty"`
	Description          *string                               `json:"description,omitempty"`
	EntityNameReferences []string                              `json:"entityNameReferences,omitempty"`
	EntityTypeBindings   []*NamedEntityTypeBinding             `json:"entityTypeBindings,omitempty"`
	Id                   *string                               `json:"id,omitempty"`
	Name                 string                                `json:"name"`
	Utterances           []*NluUtterance                       `json:"utterances"`
}

type IntentReference struct {
	Id   *string `json:"id,omitempty"`
	Name string  `json:"name"`
}

type IpFilter struct {
	IpAddress *string `json:"ipAddress,omitempty"`
	Name      *string `json:"name,omitempty"`
}

type JourneyAction struct {
	ActionMap *JourneyActionMap `json:"actionMap"`
	Id        string            `json:"id"`
}

type JourneyActionMap struct {
	Id      string `json:"id"`
	Version int    `json:"version"`
}

type JourneyCustomer struct {
	Id     string `json:"id"`
	IdType string `json:"idType"`
}

type JourneyCustomerSession struct {
	Id   string `json:"id"`
	Type string `json:"type"`
}

type JourneyEventsSettings struct {
	ClickEvents             []*SelectorEventTrigger         `json:"clickEvents,omitempty"`
	Enabled                 *bool                           `json:"enabled,omitempty"`
	ExcludedQueryParameters []string                        `json:"excludedQueryParameters,omitempty"`
	FormsTrackEvents        []*FormsTrackTrigger            `json:"formsTrackEvents,omitempty"`
	IdleEvents              []*IdleEventTrigger             `json:"idleEvents,omitempty"`
	InViewportEvents        []*SelectorEventTrigger         `json:"inViewportEvents,omitempty"`
	PageviewConfig          *string                         `json:"pageviewConfig,omitempty"`
	ScrollDepthEvents       []*ScrollPercentageEventTrigger `json:"scrollDepthEvents,omitempty"`
	SearchQueryParameters   []string                        `json:"searchQueryParameters,omitempty"`
	ShouldKeepUrlFragment   *bool                           `json:"shouldKeepUrlFragment,omitempty"`
	TrackingSettings        *TrackingSettings               `json:"trackingSettings,omitempty"`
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

type Knowledge struct {
	Enabled       *bool                 `json:"enabled,omitempty"`
	KnowledgeBase *AddressableEntityRef `json:"knowledgeBase,omitempty"`
}

type LauncherButtonSettings struct {
	DisplayType *string `json:"displayType,omitempty"`
	Icon        *Icon   `json:"icon,omitempty"`
	Visibility  *string `json:"visibility,omitempty"`
}

type LocalizedLabels struct {
	Key   *string `json:"key,omitempty"`
	Value *string `json:"value,omitempty"`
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

type Markdown struct {
	Enabled *bool `json:"enabled,omitempty"`
}

type MediaSummary struct {
	ContactCenter *MediaSummaryDetail `json:"contactCenter,omitempty"`
	Enterprise    *MediaSummaryDetail `json:"enterprise,omitempty"`
}

type MediaSummaryDetail struct {
	Active *int `json:"active,omitempty"`
	Acw    *int `json:"acw,omitempty"`
}

type MediaType struct {
	Type *string `json:"type,omitempty"`
}

type MediaTypeAccess struct {
	Inbound  []*MediaType `json:"inbound,omitempty"`
	Outbound []*MediaType `json:"outbound,omitempty"`
}

type MediaTypes struct {
	Allow *MediaTypeAccess `json:"allow,omitempty"`
}

type MessengerApps struct {
	Conversations *ConversationAppSettings `json:"conversations,omitempty"`
	Knowledge     *Knowledge               `json:"knowledge,omitempty"`
}

type MessengerHomeScreen struct {
	Enabled *bool   `json:"enabled,omitempty"`
	LogoUrl *string `json:"logoUrl,omitempty"`
}

type MessengerSettings struct {
	Apps                   *MessengerApps          `json:"apps,omitempty"`
	Enabled                *bool                   `json:"enabled,omitempty"`
	FileUpload             *FileUploadSettings     `json:"fileUpload,omitempty"`
	HomeScreen             *MessengerHomeScreen    `json:"homeScreen,omitempty"`
	LauncherButton         *LauncherButtonSettings `json:"launcherButton,omitempty"`
	RichSurveyEnabled      *bool                   `json:"richSurveyEnabled,omitempty"`
	SessionPersistenceType *string                 `json:"sessionPersistenceType,omitempty"`
	Styles                 *MessengerStyles        `json:"styles,omitempty"`
}

type MessengerStyles struct {
	PrimaryColor *string `json:"primaryColor,omitempty"`
}

type NamedEntityAnnotation struct {
	Name string `json:"name"`
}

type NamedEntityDefinition struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type NamedEntityTypeBinding struct {
	EntityName string `json:"entityName"`
	EntityType string `json:"entityType"`
}

type NamedEntityTypeDefinition struct {
	Description *string                   `json:"description,omitempty"`
	Mechanism   *NamedEntityTypeMechanism `json:"mechanism"`
	Name        string                    `json:"name"`
}

type NamedEntityTypeItem struct {
	AdditionalLanguages map[string]*AdditionalLanguagesSynonyms `json:"additionalLanguages,omitempty"`
	Synonyms            []string                                `json:"synonyms,omitempty"`
	Value               string                                  `json:"value"`
}

type NamedEntityTypeMechanism struct {
	AllowSpecialChars *bool                              `json:"allowSpecialChars,omitempty"`
	Examples          []*NamedEntityTypeMechanismExample `json:"examples,omitempty"`
	Items             []*NamedEntityTypeItem             `json:"items"`
	MaxLength         *int                               `json:"maxLength,omitempty"`
	MinLength         *int                               `json:"minLength,omitempty"`
	Restricted        *bool                              `json:"restricted,omitempty"`
	SubType           *string                            `json:"subType,omitempty"`
	Type              string                             `json:"type"`
}

type NamedEntityTypeMechanismExample struct {
	ResolvedValue string `json:"resolvedValue"`
	Text          string `json:"text"`
}

type NluDomain struct {
	DateCreated          *string                    `json:"dateCreated,omitempty"`
	DateModified         *string                    `json:"dateModified,omitempty"`
	DraftVersion         *NluDomainVersionReference `json:"draftVersion,omitempty"`
	EngineVersion        *string                    `json:"engineVersion,omitempty"`
	Id                   *string                    `json:"id,omitempty"`
	Language             *string                    `json:"language,omitempty"`
	LastPublishedVersion *NluDomainVersionReference `json:"lastPublishedVersion,omitempty"`
	Name                 string                     `json:"name"`
	SelfUri              *string                    `json:"selfUri,omitempty"`
}

type NluDomainVersion struct {
	DateCreated      *string                      `json:"dateCreated,omitempty"`
	DateModified     *string                      `json:"dateModified,omitempty"`
	DatePublished    *string                      `json:"datePublished,omitempty"`
	DateTrained      *string                      `json:"dateTrained,omitempty"`
	Description      *string                      `json:"description,omitempty"`
	Domain           *NluDomain                   `json:"domain,omitempty"`
	Entities         []*NamedEntityDefinition     `json:"entities,omitempty"`
	EntityTypes      []*NamedEntityTypeDefinition `json:"entityTypes,omitempty"`
	EvaluationStatus *string                      `json:"evaluationStatus,omitempty"`
	Id               *string                      `json:"id,omitempty"`
	Intents          []*IntentDefinition          `json:"intents,omitempty"`
	Language         string                       `json:"language"`
	LanguageVersions map[string]string            `json:"languageVersions,omitempty"`
	Published        *bool                        `json:"published,omitempty"`
	SelfUri          *string                      `json:"selfUri,omitempty"`
	TrainingStatus   *string                      `json:"trainingStatus,omitempty"`
}

type NluDomainVersionReference struct {
	Domain  *NluDomain         `json:"domain,omitempty"`
	Id      *string            `json:"id,omitempty"`
	Intents []*IntentReference `json:"intents,omitempty"`
	SelfUri *string            `json:"selfUri,omitempty"`
}

type NluInfo struct {
	Domain        *AddressableEntityRef `json:"domain,omitempty"`
	EngineVersion *string               `json:"engineVersion,omitempty"`
	Intents       []*Intent             `json:"intents,omitempty"`
	NluData       *NluDomainVersion     `json:"nluData,omitempty"`
	Version       *NluDomainVersion     `json:"version,omitempty"`
}

type NluUtterance struct {
	Id       *string                `json:"id,omitempty"`
	Segments []*NluUtteranceSegment `json:"segments"`
	Source   *string                `json:"source,omitempty"`
}

type NluUtteranceSegment struct {
	Entity *NamedEntityAnnotation `json:"entity,omitempty"`
	Text   string                 `json:"text"`
}

type NotificationsSettings struct {
	Enabled                 *bool   `json:"enabled,omitempty"`
	Icon                    *Icon   `json:"icon,omitempty"`
	NotificationContentType *string `json:"notificationContentType,omitempty"`
}

type OAuthLastTokenIssued struct {
	DateIssued *string `json:"dateIssued,omitempty"`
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

type PauseCriteria struct {
	Condition   *string `json:"condition,omitempty"`
	UrlFragment *string `json:"urlFragment,omitempty"`
}

type PositionSettings struct {
	Alignment   *string `json:"alignment,omitempty"`
	BottomSpace *int    `json:"bottomSpace,omitempty"`
	SideSpace   *int    `json:"sideSpace,omitempty"`
}

type PresenceDefinition struct {
	Id             *string `json:"id,omitempty"`
	SelfUri        *string `json:"selfUri,omitempty"`
	SystemPresence *string `json:"systemPresence,omitempty"`
}

type PushIntegration struct {
	Id       *string `json:"id,omitempty"`
	Provider *string `json:"provider,omitempty"`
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

type RoutingStatus struct {
	StartTime *string `json:"startTime,omitempty"`
	Status    *string `json:"status,omitempty"`
	UserId    *string `json:"userId,omitempty"`
}

type ScrollPercentageEventTrigger struct {
	EventName  string `json:"eventName"`
	Percentage int    `json:"percentage"`
}

type SelectorEventTrigger struct {
	EventName string `json:"eventName"`
	Selector  string `json:"selector"`
}

type SignedData struct {
	Jwt *string `json:"jwt,omitempty"`
}

type SupportCenterCategory struct {
	Id      *string             `json:"id,omitempty"`
	Image   *SupportCenterImage `json:"image,omitempty"`
	SelfUri *string             `json:"selfUri,omitempty"`
}

type SupportCenterCompactCategoryModuleTemplate struct {
	Active *bool `json:"active,omitempty"`
}

type SupportCenterCustomMessage struct {
	DefaultValue *string `json:"defaultValue,omitempty"`
	Type         *string `json:"type,omitempty"`
}

type SupportCenterDetailedCategoryModuleSidebar struct {
	Enabled *bool `json:"enabled,omitempty"`
}

type SupportCenterDetailedCategoryModuleTemplate struct {
	Active  *bool                                       `json:"active,omitempty"`
	Sidebar *SupportCenterDetailedCategoryModuleSidebar `json:"sidebar,omitempty"`
}

type SupportCenterFeedbackSettings struct {
	Enabled *bool `json:"enabled,omitempty"`
}

type SupportCenterGlobalStyle struct {
	BackgroundColor   *string `json:"backgroundColor,omitempty"`
	FontFamily        *string `json:"fontFamily,omitempty"`
	PrimaryColor      *string `json:"primaryColor,omitempty"`
	PrimaryColorDark  *string `json:"primaryColorDark,omitempty"`
	PrimaryColorLight *string `json:"primaryColorLight,omitempty"`
	TextColor         *string `json:"textColor,omitempty"`
}

type SupportCenterHeroStyle struct {
	BackgroundColor *string             `json:"backgroundColor,omitempty"`
	Image           *SupportCenterImage `json:"image,omitempty"`
	TextColor       *string             `json:"textColor,omitempty"`
}

type SupportCenterImage struct {
	Source *SupportCenterImageSource `json:"source,omitempty"`
}

type SupportCenterImageSource struct {
	DefaultUrl *string `json:"defaultUrl,omitempty"`
}

type SupportCenterLabelFilter struct {
	Labels []*AddressableEntityRef `json:"labels,omitempty"`
}

type SupportCenterModuleSetting struct {
	CompactCategoryModuleTemplate  *SupportCenterCompactCategoryModuleTemplate  `json:"compactCategoryModuleTemplate,omitempty"`
	DetailedCategoryModuleTemplate *SupportCenterDetailedCategoryModuleTemplate `json:"detailedCategoryModuleTemplate,omitempty"`
	Enabled                        *bool                                        `json:"enabled,omitempty"`
	Type                           *string                                      `json:"type,omitempty"`
}

type SupportCenterScreen struct {
	ModuleSettings []*SupportCenterModuleSetting `json:"moduleSettings,omitempty"`
	Type           *string                       `json:"type,omitempty"`
}

type SupportCenterSettings struct {
	CustomMessages    []*SupportCenterCustomMessage  `json:"customMessages,omitempty"`
	Enabled           *bool                          `json:"enabled,omitempty"`
	EnabledCategories []*SupportCenterCategory       `json:"enabledCategories,omitempty"`
	Feedback          *SupportCenterFeedbackSettings `json:"feedback,omitempty"`
	KnowledgeBase     *AddressableEntityRef          `json:"knowledgeBase,omitempty"`
	LabelFilter       *SupportCenterLabelFilter      `json:"labelFilter,omitempty"`
	RouterType        *string                        `json:"routerType,omitempty"`
	Screens           []*SupportCenterScreen         `json:"screens,omitempty"`
	StyleSetting      *SupportCenterStyleSetting     `json:"styleSetting,omitempty"`
}

type SupportCenterStyleSetting struct {
	GlobalStyle *SupportCenterGlobalStyle `json:"globalStyle,omitempty"`
	HeroStyle   *SupportCenterHeroStyle   `json:"heroStyle,omitempty"`
}

type SupportedContentReference struct {
	Id         string      `json:"id"`
	MediaTypes *MediaTypes `json:"mediaTypes,omitempty"`
	Name       *string     `json:"name,omitempty"`
	SelfUri    *string     `json:"selfUri,omitempty"`
}

type SupportedLanguage struct {
	IsDefault *bool   `json:"isDefault,omitempty"`
	Language  *string `json:"language,omitempty"`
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

type TrackingSettings struct {
	ExcludedQueryParameters []string    `json:"excludedQueryParameters,omitempty"`
	IpFilters               []*IpFilter `json:"ipFilters,omitempty"`
	SearchQueryParameters   []string    `json:"searchQueryParameters,omitempty"`
	ShouldKeepUrlFragment   *bool       `json:"shouldKeepUrlFragment,omitempty"`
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

type UserVideoSettings struct {
	AllowCamera      *bool `json:"allowCamera,omitempty"`
	AllowMicrophone  *bool `json:"allowMicrophone,omitempty"`
	AllowScreenShare *bool `json:"allowScreenShare,omitempty"`
}

type VideoRecordingSettings struct {
	Allowed     *bool   `json:"allowed,omitempty"`
	ConsentMode *string `json:"consentMode,omitempty"`
}

type VideoSettings struct {
	Agent     *AgentVideoSettings     `json:"agent,omitempty"`
	Channels  []string                `json:"channels,omitempty"`
	Enabled   *bool                   `json:"enabled,omitempty"`
	Recording *VideoRecordingSettings `json:"recording,omitempty"`
	User      *UserVideoSettings      `json:"user,omitempty"`
}

type WebDeployment struct {
	AllowAllDomains  *bool                                       `json:"allowAllDomains,omitempty"`
	AllowedDomains   []string                                    `json:"allowedDomains,omitempty"`
	Configuration    *WebDeploymentConfigurationVersionEntityRef `json:"configuration"`
	DateCreated      *string                                     `json:"dateCreated,omitempty"`
	DateModified     *string                                     `json:"dateModified,omitempty"`
	Description      *string                                     `json:"description,omitempty"`
	Flow             *WebDeploymentFlowEntityRef                 `json:"flow,omitempty"`
	Id               *string                                     `json:"id,omitempty"`
	LastModifiedUser *AddressableEntityRef                       `json:"lastModifiedUser,omitempty"`
	Name             string                                      `json:"name"`
	PushIntegrations []*PushIntegration                          `json:"pushIntegrations,omitempty"`
	SelfUri          *string                                     `json:"selfUri,omitempty"`
	Snippet          *string                                     `json:"snippet,omitempty"`
	Status           *string                                     `json:"status,omitempty"`
	SupportedContent *SupportedContentReference                  `json:"supportedContent,omitempty"`
}

type WebDeploymentActiveConfigurationOnDeployment struct {
	ConfigurationVersion *WebDeploymentConfigurationVersion `json:"configurationVersion,omitempty"`
	Deployment           *WebDeployment                     `json:"deployment,omitempty"`
}

type WebDeploymentConfigurationVersion struct {
	AuthenticationSettings *AuthenticationSettings    `json:"authenticationSettings,omitempty"`
	Cobrowse               *CobrowseSettings          `json:"cobrowse,omitempty"`
	CreatedUser            *AddressableEntityRef      `json:"createdUser,omitempty"`
	CustomI18nLabels       []*CustomI18nLabels        `json:"customI18nLabels,omitempty"`
	DateCreated            *string                    `json:"dateCreated,omitempty"`
	DateModified           *string                    `json:"dateModified,omitempty"`
	DatePublished          *string                    `json:"datePublished,omitempty"`
	DefaultLanguage        *string                    `json:"defaultLanguage,omitempty"`
	Description            *string                    `json:"description,omitempty"`
	HeadlessMode           *WebDeploymentHeadlessMode `json:"headlessMode,omitempty"`
	Id                     *string                    `json:"id,omitempty"`
	JourneyEvents          *JourneyEventsSettings     `json:"journeyEvents,omitempty"`
	Languages              []string                   `json:"languages,omitempty"`
	LastModifiedUser       *AddressableEntityRef      `json:"lastModifiedUser,omitempty"`
	Messenger              *MessengerSettings         `json:"messenger,omitempty"`
	Name                   string                     `json:"name"`
	Position               *PositionSettings          `json:"position,omitempty"`
	PublishedUser          *AddressableEntityRef      `json:"publishedUser,omitempty"`
	SelfUri                *string                    `json:"selfUri,omitempty"`
	Status                 *string                    `json:"status,omitempty"`
	SupportCenter          *SupportCenterSettings     `json:"supportCenter,omitempty"`
	Version                *string                    `json:"version,omitempty"`
	Video                  *VideoSettings             `json:"video,omitempty"`
}

type WebDeploymentConfigurationVersionEntityListing struct {
	Entities    []*WebDeploymentConfigurationVersion `json:"entities,omitempty"`
	NextUri     *string                              `json:"nextUri,omitempty"`
	PreviousUri *string                              `json:"previousUri,omitempty"`
	SelfUri     *string                              `json:"selfUri,omitempty"`
	Total       *int64                               `json:"total,omitempty"`
}

type WebDeploymentConfigurationVersionEntityRef struct {
	Id      string  `json:"id"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
	Version string  `json:"version"`
}

type WebDeploymentConfigurationVersionResponse struct {
	AuthenticationSettings *AuthenticationSettings    `json:"authenticationSettings,omitempty"`
	Cobrowse               *CobrowseSettings          `json:"cobrowse,omitempty"`
	CreatedUser            *AddressableEntityRef      `json:"createdUser,omitempty"`
	CustomI18nLabels       []*CustomI18nLabels        `json:"customI18nLabels,omitempty"`
	DateCreated            *string                    `json:"dateCreated,omitempty"`
	DateModified           *string                    `json:"dateModified,omitempty"`
	DatePublished          *string                    `json:"datePublished,omitempty"`
	DefaultLanguage        *string                    `json:"defaultLanguage,omitempty"`
	Description            *string                    `json:"description,omitempty"`
	HeadlessMode           *WebDeploymentHeadlessMode `json:"headlessMode,omitempty"`
	Id                     *string                    `json:"id,omitempty"`
	JourneyEvents          *JourneyEventsSettings     `json:"journeyEvents,omitempty"`
	Languages              []string                   `json:"languages,omitempty"`
	LastModifiedUser       *AddressableEntityRef      `json:"lastModifiedUser,omitempty"`
	Messenger              *MessengerSettings         `json:"messenger,omitempty"`
	Name                   string                     `json:"name"`
	Position               *PositionSettings          `json:"position,omitempty"`
	PublishedUser          *AddressableEntityRef      `json:"publishedUser,omitempty"`
	SelfUri                *string                    `json:"selfUri,omitempty"`
	Status                 *string                    `json:"status,omitempty"`
	SupportCenter          *SupportCenterSettings     `json:"supportCenter,omitempty"`
	Version                *string                    `json:"version,omitempty"`
	Video                  *VideoSettings             `json:"video,omitempty"`
}

type WebDeploymentFlowEntityRef struct {
	FlowDescription *string      `json:"flowDescription,omitempty"`
	Id              string       `json:"id"`
	Name            *string      `json:"name,omitempty"`
	PublishVersion  *FlowVersion `json:"publishVersion,omitempty"`
	SelfUri         *string      `json:"selfUri,omitempty"`
}

type WebDeploymentHeadlessMode struct {
	Enabled *bool `json:"enabled,omitempty"`
}

type WebDeploymentsAuthorizationResponse struct {
	Jwt          *string `json:"jwt,omitempty"`
	RefreshToken *string `json:"refreshToken,omitempty"`
}

type WebDeploymentsJourneyContext struct {
	Customer        *JourneyCustomer        `json:"customer,omitempty"`
	CustomerSession *JourneyCustomerSession `json:"customerSession,omitempty"`
	JourneyAction   *JourneyAction          `json:"journeyAction,omitempty"`
}

type WebDeploymentsOAuthExchangeRequest struct {
	DeploymentId   string                                `json:"deploymentId"`
	JourneyContext *WebDeploymentsJourneyContext         `json:"journeyContext,omitempty"`
	Oauth          *WebDeploymentsOAuthRequestParameters `json:"oauth,omitempty"`
}

type WebDeploymentsOAuthRequestParameters struct {
	Code         *string `json:"code,omitempty"`
	CodeVerifier *string `json:"codeVerifier,omitempty"`
	IdToken      *string `json:"idToken,omitempty"`
	Iss          *string `json:"iss,omitempty"`
	MaxAge       *int    `json:"maxAge,omitempty"`
	Nonce        *string `json:"nonce,omitempty"`
	RedirectUri  string  `json:"redirectUri"`
}

type WebDeploymentsRefreshJWTRequest struct {
	DeploymentId string `json:"deploymentId"`
	RefreshToken string `json:"refreshToken"`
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

type WritableStarrableDivision struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}
