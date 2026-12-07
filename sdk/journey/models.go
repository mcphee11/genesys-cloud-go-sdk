package journey

type AchievedOutcome struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ActionEventActionMap struct {
	DisplayName string `json:"displayName,omitempty"`
	Id          string `json:"id,omitempty"`
	SelfUri     string `json:"selfUri,omitempty"`
	Version     int    `json:"version,omitempty"`
}

type ActionEventRequest struct {
	ActionId     string `json:"actionId,omitempty"`
	ActionState  string `json:"actionState,omitempty"`
	ErrorCode    string `json:"errorCode,omitempty"`
	ErrorMessage string `json:"errorMessage,omitempty"`
	Id           string `json:"id,omitempty"`
	SelfUri      string `json:"selfUri,omitempty"`
	SessionId    string `json:"sessionId,omitempty"`
}

type ActionMap struct {
	Action                                  *ActionMapAction               `json:"action,omitempty"`
	ActionMapScheduleGroups                 *ActionMapScheduleGroups       `json:"actionMapScheduleGroups,omitempty"`
	Activation                              *Activation                    `json:"activation,omitempty"`
	CreatedDate                             string                         `json:"createdDate,omitempty"`
	DisplayName                             string                         `json:"displayName,omitempty"`
	EndDate                                 string                         `json:"endDate,omitempty"`
	Id                                      string                         `json:"id,omitempty"`
	IgnoreFrequencyCap                      bool                           `json:"ignoreFrequencyCap,omitempty"`
	IsActive                                bool                           `json:"isActive,omitempty"`
	ModifiedDate                            string                         `json:"modifiedDate,omitempty"`
	PageUrlConditions                       []*UrlCondition                `json:"pageUrlConditions,omitempty"`
	SelfUri                                 string                         `json:"selfUri,omitempty"`
	StartDate                               string                         `json:"startDate,omitempty"`
	TriggerWithEventConditions              []*EventCondition              `json:"triggerWithEventConditions,omitempty"`
	TriggerWithOutcomePercentileConditions  []*OutcomePercentileCondition  `json:"triggerWithOutcomePercentileConditions,omitempty"`
	TriggerWithOutcomeProbabilityConditions []*OutcomeProbabilityCondition `json:"triggerWithOutcomeProbabilityConditions,omitempty"`
	TriggerWithOutcomeQuantileConditions    []*OutcomeQuantileCondition    `json:"triggerWithOutcomeQuantileConditions,omitempty"`
	TriggerWithSegments                     []string                       `json:"triggerWithSegments,omitempty"`
	Version                                 int                            `json:"version,omitempty"`
	Weight                                  int                            `json:"weight,omitempty"`
}

type ActionMapAction struct {
	ActionTemplate          *ActionMapActionTemplate `json:"actionTemplate,omitempty"`
	ArchitectFlowFields     *ArchitectFlowFields     `json:"architectFlowFields,omitempty"`
	MediaType               string                   `json:"mediaType,omitempty"`
	OpenActionFields        *OpenActionFields        `json:"openActionFields,omitempty"`
	WebMessagingOfferFields *WebMessagingOfferFields `json:"webMessagingOfferFields,omitempty"`
}

type ActionMapActionTemplate struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ActionMapEstimateOutcomeCriteria struct {
	MaxProbability float32 `json:"maxProbability,omitempty"`
	MaxQuantile    float32 `json:"maxQuantile,omitempty"`
	OutcomeId      string  `json:"outcomeId,omitempty"`
	Probability    float32 `json:"probability,omitempty"`
	Quantile       float32 `json:"quantile,omitempty"`
}

type ActionMapEstimateRequest struct {
	OutcomeCriteria *ActionMapEstimateOutcomeCriteria `json:"outcomeCriteria,omitempty"`
	SegmentIds      []string                          `json:"segmentIds,omitempty"`
}

type ActionMapEstimateResult struct {
	OutcomesScoresCount   int                     `json:"outcomesScoresCount,omitempty"`
	PerSegmentCounts      []*SegmentEstimateCount `json:"perSegmentCounts,omitempty"`
	QualifiedSessionCount int                     `json:"qualifiedSessionCount,omitempty"`
	TotalSessionCount     int                     `json:"totalSessionCount,omitempty"`
}

type ActionMapListing struct {
	Entities    []*ActionMap `json:"entities,omitempty"`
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

type ActionMapScheduleGroup struct {
	Id string `json:"id,omitempty"`
}

type ActionMapScheduleGroups struct {
	ActionMapScheduleGroup          *ActionMapScheduleGroup `json:"actionMapScheduleGroup,omitempty"`
	EmergencyActionMapScheduleGroup *ActionMapScheduleGroup `json:"emergencyActionMapScheduleGroup,omitempty"`
}

type ActionTarget struct {
	CreatedDate           string        `json:"createdDate,omitempty"`
	Description           string        `json:"description,omitempty"`
	Id                    string        `json:"id,omitempty"`
	ModifiedDate          string        `json:"modifiedDate,omitempty"`
	Name                  string        `json:"name,omitempty"`
	SelfUri               string        `json:"selfUri,omitempty"`
	ServiceLevel          *ServiceLevel `json:"serviceLevel,omitempty"`
	ShortAbandonThreshold int           `json:"shortAbandonThreshold,omitempty"`
	State                 string        `json:"state,omitempty"`
	SupportedMediaTypes   []string      `json:"supportedMediaTypes,omitempty"`
	UserData              []*KeyValue   `json:"userData,omitempty"`
}

type ActionTargetListing struct {
	Entities    []*ActionTarget `json:"entities,omitempty"`
	FirstUri    string          `json:"firstUri,omitempty"`
	LastUri     string          `json:"lastUri,omitempty"`
	NextUri     string          `json:"nextUri,omitempty"`
	PageCount   int             `json:"pageCount,omitempty"`
	PageNumber  int             `json:"pageNumber,omitempty"`
	PageSize    int             `json:"pageSize,omitempty"`
	PreviousUri string          `json:"previousUri,omitempty"`
	SelfUri     string          `json:"selfUri,omitempty"`
	Total       int64           `json:"total,omitempty"`
}

type ActionTemplate struct {
	ContentOffer *ContentOffer `json:"contentOffer,omitempty"`
	CreatedDate  string        `json:"createdDate,omitempty"`
	Description  string        `json:"description,omitempty"`
	Id           string        `json:"id,omitempty"`
	MediaType    string        `json:"mediaType,omitempty"`
	ModifiedDate string        `json:"modifiedDate,omitempty"`
	Name         string        `json:"name,omitempty"`
	SelfUri      string        `json:"selfUri,omitempty"`
	State        string        `json:"state,omitempty"`
	Version      int           `json:"version,omitempty"`
}

type ActionTemplateListing struct {
	Entities    []*ActionTemplate `json:"entities,omitempty"`
	FirstUri    string            `json:"firstUri,omitempty"`
	LastUri     string            `json:"lastUri,omitempty"`
	NextUri     string            `json:"nextUri,omitempty"`
	PageCount   int               `json:"pageCount,omitempty"`
	PageNumber  int               `json:"pageNumber,omitempty"`
	PageSize    int               `json:"pageSize,omitempty"`
	PreviousUri string            `json:"previousUri,omitempty"`
	SelfUri     string            `json:"selfUri,omitempty"`
	Total       int64             `json:"total,omitempty"`
}

type ActivateExternalEventRequest struct {
	DisplayName string `json:"displayName,omitempty"`
	Rank        int    `json:"rank,omitempty"`
}

type ActivateExternalEventResponse struct {
	ActivationStatus string `json:"activationStatus,omitempty"`
	DisplayName      string `json:"displayName,omitempty"`
	EventName        string `json:"eventName,omitempty"`
	Rank             int    `json:"rank,omitempty"`
	SchemaId         string `json:"schemaId,omitempty"`
}

type Activation struct {
	DelayInSeconds int    `json:"delayInSeconds,omitempty"`
	Type           string `json:"type,omitempty"`
}

type AddressableEntityRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type AppEvent struct {
	App                 *JourneyApp          `json:"app,omitempty"`
	Attributes          map[string]any       `json:"attributes,omitempty"`
	Device              *Device              `json:"device,omitempty"`
	EventName           string               `json:"eventName,omitempty"`
	Geolocation         *JourneyGeolocation  `json:"geolocation,omitempty"`
	IpAddress           string               `json:"ipAddress,omitempty"`
	IpOrganization      string               `json:"ipOrganization,omitempty"`
	MktCampaign         *JourneyCampaign     `json:"mktCampaign,omitempty"`
	NetworkConnectivity *NetworkConnectivity `json:"networkConnectivity,omitempty"`
	ScreenName          string               `json:"screenName,omitempty"`
	SdkLibrary          *SdkLibrary          `json:"sdkLibrary,omitempty"`
	SearchQuery         string               `json:"searchQuery,omitempty"`
	Traits              map[string]any       `json:"traits,omitempty"`
}

type AppEventRequest struct {
	App                 *JourneyApp          `json:"app,omitempty"`
	Attributes          map[string]any       `json:"attributes,omitempty"`
	CreatedDate         string               `json:"createdDate,omitempty"`
	CustomerCookieId    string               `json:"customerCookieId,omitempty"`
	Device              *RequestDevice       `json:"device,omitempty"`
	EventName           string               `json:"eventName,omitempty"`
	ExternalId          string               `json:"externalId,omitempty"`
	NetworkConnectivity *NetworkConnectivity `json:"networkConnectivity,omitempty"`
	ReferrerUrl         string               `json:"referrerUrl,omitempty"`
	ScreenName          string               `json:"screenName,omitempty"`
	SdkLibrary          *SdkLibrary          `json:"sdkLibrary,omitempty"`
	SearchQuery         string               `json:"searchQuery,omitempty"`
	Traits              map[string]any       `json:"traits,omitempty"`
}

type AppEventResponse struct {
	App                 *JourneyApp              `json:"app,omitempty"`
	Attributes          map[string]any           `json:"attributes,omitempty"`
	CreatedDate         string                   `json:"createdDate,omitempty"`
	CustomerId          string                   `json:"customerId,omitempty"`
	CustomerIdType      string                   `json:"customerIdType,omitempty"`
	Device              *Device                  `json:"device,omitempty"`
	EventName           string                   `json:"eventName,omitempty"`
	ExternalId          string                   `json:"externalId,omitempty"`
	Geolocation         *JourneyGeolocation      `json:"geolocation,omitempty"`
	Id                  string                   `json:"id,omitempty"`
	IpOrganization      string                   `json:"ipOrganization,omitempty"`
	MktCampaign         *JourneyCampaign         `json:"mktCampaign,omitempty"`
	NetworkConnectivity *NetworkConnectivity     `json:"networkConnectivity,omitempty"`
	ScreenName          string                   `json:"screenName,omitempty"`
	SdkLibrary          *SdkLibrary              `json:"sdkLibrary,omitempty"`
	SearchQuery         string                   `json:"searchQuery,omitempty"`
	Session             *AppEventResponseSession `json:"session,omitempty"`
	Traits              map[string]any           `json:"traits,omitempty"`
}

type AppEventResponseSession struct {
	CreatedDate       string    `json:"createdDate,omitempty"`
	DurationInSeconds int       `json:"durationInSeconds,omitempty"`
	EventCount        int       `json:"eventCount,omitempty"`
	Id                string    `json:"id,omitempty"`
	Referrer          *Referrer `json:"referrer,omitempty"`
	ScreenviewCount   int       `json:"screenviewCount,omitempty"`
	SelfUri           string    `json:"selfUri,omitempty"`
}

type ArchitectFlowFields struct {
	ArchitectFlow       *AddressableEntityRef `json:"architectFlow,omitempty"`
	FlowRequestMappings []*RequestMapping     `json:"flowRequestMappings,omitempty"`
}

type AssignedSegment struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type AssociatedValueField struct {
	DataType string `json:"dataType,omitempty"`
	Name     string `json:"name,omitempty"`
}

type Browser struct {
	Family         string `json:"family,omitempty"`
	FeaturesFlash  bool   `json:"featuresFlash,omitempty"`
	FeaturesJava   bool   `json:"featuresJava,omitempty"`
	FeaturesPdf    bool   `json:"featuresPdf,omitempty"`
	FeaturesWebrtc bool   `json:"featuresWebrtc,omitempty"`
	Fingerprint    string `json:"fingerprint,omitempty"`
	IsMobile       bool   `json:"isMobile,omitempty"`
	Lang           string `json:"lang,omitempty"`
	Version        string `json:"version,omitempty"`
	ViewHeight     int    `json:"viewHeight,omitempty"`
	ViewWidth      int    `json:"viewWidth,omitempty"`
}

type CallToAction struct {
	Target string `json:"target,omitempty"`
	Text   string `json:"text,omitempty"`
	Url    string `json:"url,omitempty"`
}

type CloseButtonStyleProperties struct {
	Color   string  `json:"color,omitempty"`
	Opacity float32 `json:"opacity,omitempty"`
}

type ConnectedQueue struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ConnectedUser struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ContentOffer struct {
	Body         string                            `json:"body,omitempty"`
	CallToAction *CallToAction                     `json:"callToAction,omitempty"`
	DisplayMode  string                            `json:"displayMode,omitempty"`
	Headline     string                            `json:"headline,omitempty"`
	ImageAltText string                            `json:"imageAltText,omitempty"`
	ImageUrl     string                            `json:"imageUrl,omitempty"`
	LayoutMode   string                            `json:"layoutMode,omitempty"`
	Style        *ContentOfferStylingConfiguration `json:"style,omitempty"`
	Title        string                            `json:"title,omitempty"`
}

type ContentOfferStyleProperties struct {
	BackgroundColor string `json:"backgroundColor,omitempty"`
	Color           string `json:"color,omitempty"`
	Padding         string `json:"padding,omitempty"`
}

type ContentOfferStylingConfiguration struct {
	Body        *TextStyleProperties         `json:"body,omitempty"`
	CloseButton *CloseButtonStyleProperties  `json:"closeButton,omitempty"`
	CtaButton   *CtaButtonStyleProperties    `json:"ctaButton,omitempty"`
	Headline    *TextStyleProperties         `json:"headline,omitempty"`
	Offer       *ContentOfferStyleProperties `json:"offer,omitempty"`
	Position    *ContentPositionProperties   `json:"position,omitempty"`
	Title       *TextStyleProperties         `json:"title,omitempty"`
}

type ContentPositionProperties struct {
	Bottom string `json:"bottom,omitempty"`
	Left   string `json:"left,omitempty"`
	Right  string `json:"right,omitempty"`
	Top    string `json:"top,omitempty"`
}

type Context struct {
	Patterns []*ContextPattern `json:"patterns,omitempty"`
}

type ContextPattern struct {
	Criteria []*EntityTypeCriteria `json:"criteria,omitempty"`
}

type ConversationChannel struct {
	MessageType string `json:"messageType,omitempty"`
	Platform    string `json:"platform,omitempty"`
	Type        string `json:"type,omitempty"`
}

type ConversationUserDisposition struct {
	Code  string                `json:"code,omitempty"`
	Notes string                `json:"notes,omitempty"`
	User  *AddressableEntityRef `json:"user,omitempty"`
}

type Coretype struct {
	Current              bool                  `json:"current,omitempty"`
	DateCreated          string                `json:"dateCreated,omitempty"`
	Id                   string                `json:"id,omitempty"`
	ItemValidationFields []string              `json:"itemValidationFields,omitempty"`
	ItemValidationLimits *ItemValidationLimits `json:"itemValidationLimits,omitempty"`
	Name                 string                `json:"name,omitempty"`
	Schema               *Schema               `json:"schema,omitempty"`
	SelfUri              string                `json:"selfUri,omitempty"`
	ValidationFields     []string              `json:"validationFields,omitempty"`
	ValidationLimits     *ValidationLimits     `json:"validationLimits,omitempty"`
	Version              int                   `json:"version,omitempty"`
}

type CoretypeListing struct {
	Entities []*Coretype `json:"entities,omitempty"`
	SelfUri  string      `json:"selfUri,omitempty"`
	Total    int64       `json:"total,omitempty"`
}

type CreateExternalEventsConfigurationRequest struct {
	Description string `json:"description,omitempty"`
	DivisionId  string `json:"divisionId,omitempty"`
	Name        string `json:"name,omitempty"`
	SchemaId    string `json:"schemaId,omitempty"`
	Source      string `json:"source,omitempty"`
}

type Criteria struct {
	Key              string   `json:"key,omitempty"`
	Operator         string   `json:"operator,omitempty"`
	ShouldIgnoreCase bool     `json:"shouldIgnoreCase,omitempty"`
	Values           []string `json:"values,omitempty"`
}

type CtaButtonStyleProperties struct {
	BackgroundColor string `json:"backgroundColor,omitempty"`
	Color           string `json:"color,omitempty"`
	Font            string `json:"font,omitempty"`
	FontSize        string `json:"fontSize,omitempty"`
	TextAlign       string `json:"textAlign,omitempty"`
}

type DataRange struct {
	DateMax string `json:"dateMax,omitempty"`
	DateMin string `json:"dateMin,omitempty"`
}

type DeploymentPing struct {
	Actions                  []*DeploymentWebAction `json:"actions,omitempty"`
	PollIntervalMilliseconds int                    `json:"pollIntervalMilliseconds,omitempty"`
}

type DeploymentWebAction struct {
	ActionMapId                 string                       `json:"actionMapId,omitempty"`
	ActionMapVersion            int                          `json:"actionMapVersion,omitempty"`
	ContentOfferProperties      *ContentOffer                `json:"contentOfferProperties,omitempty"`
	CustomerId                  string                       `json:"customerId,omitempty"`
	CustomerIdType              string                       `json:"customerIdType,omitempty"`
	Id                          string                       `json:"id,omitempty"`
	MediaType                   string                       `json:"mediaType,omitempty"`
	OpenActionProperties        *OpenActionProperties        `json:"openActionProperties,omitempty"`
	SessionId                   string                       `json:"sessionId,omitempty"`
	WebMessagingOfferProperties *WebMessagingOfferProperties `json:"webMessagingOfferProperties,omitempty"`
}

type Device struct {
	Category      string `json:"category,omitempty"`
	Fingerprint   string `json:"fingerprint,omitempty"`
	IsMobile      bool   `json:"isMobile,omitempty"`
	Manufacturer  string `json:"manufacturer,omitempty"`
	OsFamily      string `json:"osFamily,omitempty"`
	OsVersion     string `json:"osVersion,omitempty"`
	ScreenDensity int    `json:"screenDensity,omitempty"`
	ScreenHeight  int    `json:"screenHeight,omitempty"`
	ScreenWidth   int    `json:"screenWidth,omitempty"`
	Type          string `json:"type,omitempty"`
}

type DomainEntityRef struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type EntityListing struct {
	Entities []map[string]any `json:"entities,omitempty"`
}

type EntityTypeCriteria struct {
	EntityType       string   `json:"entityType,omitempty"`
	Key              string   `json:"key,omitempty"`
	Operator         string   `json:"operator,omitempty"`
	ShouldIgnoreCase bool     `json:"shouldIgnoreCase,omitempty"`
	Values           []string `json:"values,omitempty"`
}

type EstimateJobAsyncResponse struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type Event struct {
	AppEvent               *AppEvent               `json:"appEvent,omitempty"`
	CorrelationId          string                  `json:"correlationId,omitempty"`
	CreatedDate            string                  `json:"createdDate,omitempty"`
	CustomerId             string                  `json:"customerId,omitempty"`
	CustomerIdType         string                  `json:"customerIdType,omitempty"`
	EventType              string                  `json:"eventType,omitempty"`
	Id                     string                  `json:"id,omitempty"`
	OutcomeAchievedEvent   *OutcomeAchievedEvent   `json:"outcomeAchievedEvent,omitempty"`
	SegmentAssignmentEvent *SegmentAssignmentEvent `json:"segmentAssignmentEvent,omitempty"`
	Session                *EventSession           `json:"session,omitempty"`
	WebActionEvent         *WebActionEvent         `json:"webActionEvent,omitempty"`
	WebEvent               *WebEvent               `json:"webEvent,omitempty"`
}

type EventAction struct {
	CreatedDate string `json:"createdDate,omitempty"`
	Id          string `json:"id,omitempty"`
	MediaType   string `json:"mediaType,omitempty"`
	Prompt      string `json:"prompt,omitempty"`
	State       string `json:"state,omitempty"`
}

type EventCondition struct {
	EventName   string   `json:"eventName,omitempty"`
	Key         string   `json:"key,omitempty"`
	Operator    string   `json:"operator,omitempty"`
	SessionType string   `json:"sessionType,omitempty"`
	StreamType  string   `json:"streamType,omitempty"`
	Values      []string `json:"values,omitempty"`
}

type EventListing struct {
	Entities    []*Event `json:"entities,omitempty"`
	NextUri     string   `json:"nextUri,omitempty"`
	PreviousUri string   `json:"previousUri,omitempty"`
	SelfUri     string   `json:"selfUri,omitempty"`
}

type EventSession struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	Type    string `json:"type,omitempty"`
}

type ExternalEvent struct {
	Attributes  map[string]any            `json:"attributes,omitempty"`
	DateCreated string                    `json:"dateCreated,omitempty"`
	Id          string                    `json:"id,omitempty"`
	Identifiers *ExternalEventIdentifiers `json:"identifiers,omitempty"`
}

type ExternalEventChange struct {
	ChangeCategory   string `json:"changeCategory,omitempty"`
	DateDetected     string `json:"dateDetected,omitempty"`
	ErrorCode        string `json:"errorCode,omitempty"`
	ErrorDescription string `json:"errorDescription,omitempty"`
	EventName        string `json:"eventName,omitempty"`
	SchemaId         string `json:"schemaId,omitempty"`
	SystemStatus     string `json:"systemStatus,omitempty"`
}

type ExternalEventChangesResponse struct {
	Changes []*ExternalEventChange `json:"changes,omitempty"`
}

type ExternalEventExternalId struct {
	ExternalSourceId string `json:"externalSourceId,omitempty"`
	Value            string `json:"value,omitempty"`
}

type ExternalEventIdentifiers struct {
	ExternalIds []*ExternalEventExternalId `json:"externalIds,omitempty"`
}

type ExternalEventSummary struct {
	ActivationStatus   string `json:"activationStatus,omitempty"`
	DateCreated        string `json:"dateCreated,omitempty"`
	DateFirstActivated string `json:"dateFirstActivated,omitempty"`
	DateModified       string `json:"dateModified,omitempty"`
	DisplayName        string `json:"displayName,omitempty"`
	EventName          string `json:"eventName,omitempty"`
	Rank               int    `json:"rank,omitempty"`
	SchemaId           string `json:"schemaId,omitempty"`
	SystemStatus       string `json:"systemStatus,omitempty"`
}

type ExternalEventsConfiguration struct {
	DateLastModified string `json:"dateLastModified,omitempty"`
	Description      string `json:"description,omitempty"`
	DivisionId       string `json:"divisionId,omitempty"`
	DivisionIdActive bool   `json:"divisionIdActive,omitempty"`
	Id               string `json:"id,omitempty"`
	Name             string `json:"name,omitempty"`
	SchemaActive     bool   `json:"schemaActive,omitempty"`
	SchemaId         string `json:"schemaId,omitempty"`
	SelfUri          string `json:"selfUri,omitempty"`
	Source           string `json:"source,omitempty"`
}

type ExternalEventsConfigurationListing struct {
	Entities    []*ExternalEventsConfiguration `json:"entities,omitempty"`
	FirstUri    string                         `json:"firstUri,omitempty"`
	LastUri     string                         `json:"lastUri,omitempty"`
	NextUri     string                         `json:"nextUri,omitempty"`
	PageCount   int                            `json:"pageCount,omitempty"`
	PageNumber  int                            `json:"pageNumber,omitempty"`
	PageSize    int                            `json:"pageSize,omitempty"`
	PreviousUri string                         `json:"previousUri,omitempty"`
	SelfUri     string                         `json:"selfUri,omitempty"`
	Total       int64                          `json:"total,omitempty"`
}

type ExternalEventsRequest struct {
	Entities []*ExternalEvent `json:"entities,omitempty"`
}

type ExternalEventsResponse struct {
	UnprocessedEntities []*UnprocessedExternalEvent `json:"unprocessedEntities,omitempty"`
}

type ExternalSegment struct {
	Id     string `json:"id,omitempty"`
	Name   string `json:"name,omitempty"`
	Source string `json:"source,omitempty"`
}

type FlowPaths struct {
	Category  string         `json:"category,omitempty"`
	DateEnd   string         `json:"dateEnd,omitempty"`
	DateStart string         `json:"dateStart,omitempty"`
	Elements  map[string]any `json:"elements,omitempty"`
}

type FlowPathsFlowFilter struct {
	Id string `json:"id,omitempty"`
}

type FlowPathsQuery struct {
	Category string                 `json:"category,omitempty"`
	Flows    []*FlowPathsFlowFilter `json:"flows,omitempty"`
}

type GetExternalEventsResponse struct {
	Entities []*ExternalEventSummary `json:"entities,omitempty"`
}

type GroupByAttribute struct {
	Attribute string `json:"attribute,omitempty"`
	Value     string `json:"value,omitempty"`
}

type ItemValidationLimits struct {
	MaxLength *MaxLength `json:"maxLength,omitempty"`
	MinLength *MinLength `json:"minLength,omitempty"`
}

type Items struct {
	Pattern string `json:"pattern,omitempty"`
	Type    string `json:"type,omitempty"`
}

type Journey struct {
	Patterns []*JourneyPattern `json:"patterns,omitempty"`
}

type JourneyApp struct {
	BuildNumber string `json:"buildNumber,omitempty"`
	Name        string `json:"name,omitempty"`
	Namespace   string `json:"namespace,omitempty"`
	Version     string `json:"version,omitempty"`
}

type JourneyCampaign struct {
	ClickId string `json:"clickId,omitempty"`
	Content string `json:"content,omitempty"`
	Medium  string `json:"medium,omitempty"`
	Name    string `json:"name,omitempty"`
	Network string `json:"network,omitempty"`
	Source  string `json:"source,omitempty"`
	Term    string `json:"term,omitempty"`
}

type JourneyCaseAssociation struct {
	AssociatedCase *AddressableEntityRef `json:"associatedCase,omitempty"`
	CaseReference  string                `json:"caseReference,omitempty"`
	DateAssociated string                `json:"dateAssociated,omitempty"`
	Id             string                `json:"id,omitempty"`
	SelfUri        string                `json:"selfUri,omitempty"`
}

type JourneyEventDefinition struct {
	Description string              `json:"description,omitempty"`
	DisplayName string              `json:"displayName,omitempty"`
	Id          string              `json:"id,omitempty"`
	JsonSchema  *JsonSchemaDocument `json:"jsonSchema,omitempty"`
	Name        string              `json:"name,omitempty"`
	Rank        int                 `json:"rank,omitempty"`
	SelfUri     string              `json:"selfUri,omitempty"`
	Source      string              `json:"source,omitempty"`
}

type JourneyEventDefinitionListing struct {
	Entities []*JourneyEventDefinition `json:"entities,omitempty"`
	SelfUri  string                    `json:"selfUri,omitempty"`
	Total    int64                     `json:"total,omitempty"`
}

type JourneyExternalEventsSchema struct {
	CreatedBy   *DomainEntityRef           `json:"createdBy,omitempty"`
	DateCreated string                     `json:"dateCreated,omitempty"`
	Enabled     bool                       `json:"enabled,omitempty"`
	Id          string                     `json:"id,omitempty"`
	JsonSchema  *JourneyJsonSchemaDocument `json:"jsonSchema,omitempty"`
	SelfUri     string                     `json:"selfUri,omitempty"`
	Version     int                        `json:"version,omitempty"`
}

type JourneyExternalEventsSchemaListing struct {
	Entities []*JourneyExternalEventsSchema `json:"entities,omitempty"`
	SelfUri  string                         `json:"selfUri,omitempty"`
	Total    int64                          `json:"total,omitempty"`
}

type JourneyGeolocation struct {
	Country     string  `json:"country,omitempty"`
	CountryName string  `json:"countryName,omitempty"`
	Latitude    float64 `json:"latitude,omitempty"`
	Locality    string  `json:"locality,omitempty"`
	Longitude   float64 `json:"longitude,omitempty"`
	PostalCode  string  `json:"postalCode,omitempty"`
	Region      string  `json:"region,omitempty"`
	RegionName  string  `json:"regionName,omitempty"`
	Source      string  `json:"source,omitempty"`
	Timezone    string  `json:"timezone,omitempty"`
}

type JourneyJsonSchemaDocument struct {
	Description string         `json:"description,omitempty"`
	Properties  map[string]any `json:"properties,omitempty"`
	Required    []string       `json:"required,omitempty"`
	Schema      string         `json:"$schema,omitempty"`
	Title       string         `json:"title,omitempty"`
}

type JourneyJsonSchemaRequest struct {
	Description string         `json:"description,omitempty"`
	Properties  map[string]any `json:"properties,omitempty"`
	Required    []string       `json:"required,omitempty"`
	Schema      string         `json:"$schema,omitempty"`
	Title       string         `json:"title,omitempty"`
}

type JourneyPage struct {
	Breadcrumb  []string `json:"breadcrumb,omitempty"`
	Domain      string   `json:"domain,omitempty"`
	Fragment    string   `json:"fragment,omitempty"`
	Hostname    string   `json:"hostname,omitempty"`
	Keywords    string   `json:"keywords,omitempty"`
	Lang        string   `json:"lang,omitempty"`
	Pathname    string   `json:"pathname,omitempty"`
	QueryString string   `json:"queryString,omitempty"`
	Title       string   `json:"title,omitempty"`
	Url         string   `json:"url,omitempty"`
}

type JourneyPattern struct {
	Count       int         `json:"count,omitempty"`
	Criteria    []*Criteria `json:"criteria,omitempty"`
	EventName   string      `json:"eventName,omitempty"`
	SessionType string      `json:"sessionType,omitempty"`
	StreamType  string      `json:"streamType,omitempty"`
}

type JourneySchemaUpdateRequest struct {
	Enabled    bool                      `json:"enabled,omitempty"`
	JsonSchema *JourneyJsonSchemaRequest `json:"jsonSchema,omitempty"`
	Version    int                       `json:"version,omitempty"`
}

type JourneySegment struct {
	AssignmentExpirationDays int              `json:"assignmentExpirationDays,omitempty"`
	Color                    string           `json:"color,omitempty"`
	Context                  *Context         `json:"context,omitempty"`
	CreatedDate              string           `json:"createdDate,omitempty"`
	Description              string           `json:"description,omitempty"`
	DisplayName              string           `json:"displayName,omitempty"`
	ExternalSegment          *ExternalSegment `json:"externalSegment,omitempty"`
	Id                       string           `json:"id,omitempty"`
	IsActive                 bool             `json:"isActive,omitempty"`
	Journey                  *Journey         `json:"journey,omitempty"`
	ModifiedDate             string           `json:"modifiedDate,omitempty"`
	Scope                    string           `json:"scope,omitempty"`
	SelfUri                  string           `json:"selfUri,omitempty"`
	ShouldDisplayToAgent     bool             `json:"shouldDisplayToAgent,omitempty"`
	Version                  int              `json:"version,omitempty"`
}

type JourneySegmentRequest struct {
	AssignmentExpirationDays int                     `json:"assignmentExpirationDays,omitempty"`
	Color                    string                  `json:"color,omitempty"`
	Context                  *RequestContext         `json:"context,omitempty"`
	Description              string                  `json:"description,omitempty"`
	DisplayName              string                  `json:"displayName,omitempty"`
	ExternalSegment          *RequestExternalSegment `json:"externalSegment,omitempty"`
	IsActive                 bool                    `json:"isActive,omitempty"`
	Journey                  *RequestJourney         `json:"journey,omitempty"`
	ShouldDisplayToAgent     bool                    `json:"shouldDisplayToAgent,omitempty"`
	Version                  int                     `json:"version,omitempty"`
}

type JourneyView struct {
	Charts       []*JourneyViewChart   `json:"charts,omitempty"`
	CreatedBy    *JourneyViewUser      `json:"createdBy,omitempty"`
	DateCreated  string                `json:"dateCreated,omitempty"`
	DateModified string                `json:"dateModified,omitempty"`
	Description  string                `json:"description,omitempty"`
	Duration     string                `json:"duration,omitempty"`
	Elements     []*JourneyViewElement `json:"elements,omitempty"`
	Id           string                `json:"id,omitempty"`
	Interval     string                `json:"interval,omitempty"`
	ModifiedBy   *JourneyViewUser      `json:"modifiedBy,omitempty"`
	Name         string                `json:"name,omitempty"`
	SelfUri      string                `json:"selfUri,omitempty"`
	Version      int                   `json:"version,omitempty"`
}

type JourneyViewChart struct {
	DisplayAttributes *JourneyViewChartDisplayAttributes  `json:"displayAttributes,omitempty"`
	GroupByAttributes []*JourneyViewChartGroupByAttribute `json:"groupByAttributes,omitempty"`
	GroupByMax        int64                               `json:"groupByMax,omitempty"`
	GroupByTime       string                              `json:"groupByTime,omitempty"`
	Id                string                              `json:"id,omitempty"`
	Metrics           []*JourneyViewChartMetric           `json:"metrics,omitempty"`
	Name              string                              `json:"name,omitempty"`
	Rank              int                                 `json:"rank,omitempty"`
	SelfUri           string                              `json:"selfUri,omitempty"`
	Version           int                                 `json:"version,omitempty"`
}

type JourneyViewChartDisplayAttributes struct {
	GroupByTitle          string `json:"groupByTitle,omitempty"`
	MetricsTitle          string `json:"metricsTitle,omitempty"`
	SecondaryMetricsTitle string `json:"secondaryMetricsTitle,omitempty"`
	ShowLegend            bool   `json:"showLegend,omitempty"`
	Type                  string `json:"type,omitempty"`
}

type JourneyViewChartGroupByAttribute struct {
	Attribute string `json:"attribute,omitempty"`
	ElementId string `json:"elementId,omitempty"`
}

type JourneyViewChartMetric struct {
	Aggregate    string `json:"aggregate,omitempty"`
	Attribute    string `json:"attribute,omitempty"`
	DisplayLabel string `json:"displayLabel,omitempty"`
	ElementId    string `json:"elementId,omitempty"`
	Id           string `json:"id,omitempty"`
}

type JourneyViewChartMetricResult struct {
	Id     string                               `json:"id,omitempty"`
	Values []*JourneyViewChartMetricResultValue `json:"values,omitempty"`
}

type JourneyViewChartMetricResultValue struct {
	GroupByAttributes []*GroupByAttribute `json:"groupByAttributes,omitempty"`
	Value             *Number             `json:"value,omitempty"`
}

type JourneyViewChartResult struct {
	Id      string                          `json:"id,omitempty"`
	Metrics []*JourneyViewChartMetricResult `json:"metrics,omitempty"`
	SelfUri string                          `json:"selfUri,omitempty"`
	Version int                             `json:"version,omitempty"`
}

type JourneyViewElement struct {
	Attributes        *JourneyViewElementAttributes        `json:"attributes,omitempty"`
	DisplayAttributes *JourneyViewElementDisplayAttributes `json:"displayAttributes,omitempty"`
	Filter            *JourneyViewElementFilter            `json:"filter,omitempty"`
	FollowedBy        []*JourneyViewLink                   `json:"followedBy,omitempty"`
	Id                string                               `json:"id,omitempty"`
	Name              string                               `json:"name,omitempty"`
}

type JourneyViewElementAttributes struct {
	Id     string `json:"id,omitempty"`
	Source string `json:"source,omitempty"`
	Type   string `json:"type,omitempty"`
}

type JourneyViewElementDisplayAttributes struct {
	Col int `json:"col,omitempty"`
	X   int `json:"x,omitempty"`
	Y   int `json:"y,omitempty"`
}

type JourneyViewElementFilter struct {
	NumberPredicates []*JourneyViewElementFilterNumberPredicate `json:"numberPredicates,omitempty"`
	Predicates       []*JourneyViewElementFilterPredicate       `json:"predicates,omitempty"`
	Type             string                                     `json:"type,omitempty"`
}

type JourneyViewElementFilterNumberPredicate struct {
	Dimension string                         `json:"dimension,omitempty"`
	NoValue   bool                           `json:"noValue,omitempty"`
	Operator  string                         `json:"operator,omitempty"`
	Range     *JourneyViewElementFilterRange `json:"range,omitempty"`
}

type JourneyViewElementFilterPredicate struct {
	ArrayOperator string   `json:"arrayOperator,omitempty"`
	Dimension     string   `json:"dimension,omitempty"`
	NoValue       bool     `json:"noValue,omitempty"`
	Operator      string   `json:"operator,omitempty"`
	Values        []string `json:"values,omitempty"`
}

type JourneyViewElementFilterRange struct {
	Eq  *JourneyViewElementFilterRangeData `json:"eq,omitempty"`
	Gt  *JourneyViewElementFilterRangeData `json:"gt,omitempty"`
	Gte *JourneyViewElementFilterRangeData `json:"gte,omitempty"`
	Lt  *JourneyViewElementFilterRangeData `json:"lt,omitempty"`
	Lte *JourneyViewElementFilterRangeData `json:"lte,omitempty"`
	Neq *JourneyViewElementFilterRangeData `json:"neq,omitempty"`
}

type JourneyViewElementFilterRangeData struct {
	Duration string  `json:"duration,omitempty"`
	Number   float64 `json:"number,omitempty"`
}

type JourneyViewJob struct {
	DateCompleted             string       `json:"dateCompleted,omitempty"`
	DateCompletionEstimated   string       `json:"dateCompletionEstimated,omitempty"`
	DateCreated               string       `json:"dateCreated,omitempty"`
	EstimatedCompletionMargin int64        `json:"estimatedCompletionMargin,omitempty"`
	Id                        string       `json:"id,omitempty"`
	JourneyView               *JourneyView `json:"journeyView,omitempty"`
	SelfUri                   string       `json:"selfUri,omitempty"`
	Status                    string       `json:"status,omitempty"`
	UserId                    string       `json:"userId,omitempty"`
}

type JourneyViewJobListing struct {
	Entities    []*JourneyViewJob `json:"entities,omitempty"`
	FirstUri    string            `json:"firstUri,omitempty"`
	LastUri     string            `json:"lastUri,omitempty"`
	NextUri     string            `json:"nextUri,omitempty"`
	PageCount   int               `json:"pageCount,omitempty"`
	PageNumber  int               `json:"pageNumber,omitempty"`
	PageSize    int               `json:"pageSize,omitempty"`
	PreviousUri string            `json:"previousUri,omitempty"`
	SelfUri     string            `json:"selfUri,omitempty"`
	Total       int64             `json:"total,omitempty"`
}

type JourneyViewLink struct {
	ConstraintAfter  *JourneyViewLinkTimeConstraint `json:"constraintAfter,omitempty"`
	ConstraintWithin *JourneyViewLinkTimeConstraint `json:"constraintWithin,omitempty"`
	EventCountType   string                         `json:"eventCountType,omitempty"`
	Id               string                         `json:"id,omitempty"`
	JoinAttributes   []string                       `json:"joinAttributes,omitempty"`
}

type JourneyViewLinkTimeConstraint struct {
	Unit  string `json:"unit,omitempty"`
	Value int    `json:"value,omitempty"`
}

type JourneyViewListing struct {
	Entities    []*JourneyView `json:"entities,omitempty"`
	FirstUri    string         `json:"firstUri,omitempty"`
	LastUri     string         `json:"lastUri,omitempty"`
	NextUri     string         `json:"nextUri,omitempty"`
	PageCount   int            `json:"pageCount,omitempty"`
	PageNumber  int            `json:"pageNumber,omitempty"`
	PageSize    int            `json:"pageSize,omitempty"`
	PreviousUri string         `json:"previousUri,omitempty"`
	SelfUri     string         `json:"selfUri,omitempty"`
	Total       int64          `json:"total,omitempty"`
}

type JourneyViewResult struct {
	Charts   []*JourneyViewChartResult   `json:"charts,omitempty"`
	Elements []*JourneyViewResultElement `json:"elements,omitempty"`
}

type JourneyViewResultElement struct {
	FollowedBy []*JourneyViewResultLink  `json:"followedBy,omitempty"`
	Id         string                    `json:"id,omitempty"`
	Metrics    *JourneyViewResultMetrics `json:"metrics,omitempty"`
	SelfUri    string                    `json:"selfUri,omitempty"`
}

type JourneyViewResultLink struct {
	ConnectionCount int64  `json:"connectionCount,omitempty"`
	Id              string `json:"id,omitempty"`
	SelfUri         string `json:"selfUri,omitempty"`
}

type JourneyViewResultMetrics struct {
	ActiveCount      int64 `json:"activeCount,omitempty"`
	CompletedCount   int64 `json:"completedCount,omitempty"`
	DropoutCount     int64 `json:"dropoutCount,omitempty"`
	FlowCount        int64 `json:"flowCount,omitempty"`
	ParticipantCount int64 `json:"participantCount,omitempty"`
}

type JourneyViewSchedule struct {
	DateModified string                `json:"dateModified,omitempty"`
	Frequency    string                `json:"frequency,omitempty"`
	Id           string                `json:"id,omitempty"`
	SelfUri      string                `json:"selfUri,omitempty"`
	User         *AddressableEntityRef `json:"user,omitempty"`
}

type JourneyViewScheduleListing struct {
	Entities    []*JourneyViewSchedule `json:"entities,omitempty"`
	FirstUri    string                 `json:"firstUri,omitempty"`
	LastUri     string                 `json:"lastUri,omitempty"`
	NextUri     string                 `json:"nextUri,omitempty"`
	PageCount   int                    `json:"pageCount,omitempty"`
	PageNumber  int                    `json:"pageNumber,omitempty"`
	PageSize    int                    `json:"pageSize,omitempty"`
	PreviousUri string                 `json:"previousUri,omitempty"`
	SelfUri     string                 `json:"selfUri,omitempty"`
	Total       int64                  `json:"total,omitempty"`
}

type JourneyViewUser struct {
	EmailAddress string `json:"emailAddress,omitempty"`
	Id           string `json:"id,omitempty"`
	SelfUri      string `json:"selfUri,omitempty"`
}

type JsonSchemaDocument struct {
	AdditionalProperties map[string]any `json:"additionalProperties,omitempty"`
	Description          string         `json:"description,omitempty"`
	Id                   string         `json:"id,omitempty"`
	Properties           map[string]any `json:"properties,omitempty"`
	Required             []string       `json:"required,omitempty"`
	Schema               string         `json:"$schema,omitempty"`
	Title                string         `json:"title,omitempty"`
	Type                 string         `json:"type,omitempty"`
}

type KeyValue struct {
	Key   string `json:"key,omitempty"`
	Value string `json:"value,omitempty"`
}

type Label struct {
	Encoded bool   `json:"encoded,omitempty"`
	Name    string `json:"name,omitempty"`
	Value   string `json:"value,omitempty"`
}

type MaxLength struct {
	Max int64 `json:"max,omitempty"`
	Min int64 `json:"min,omitempty"`
}

type MinLength struct {
	Max int64 `json:"max,omitempty"`
	Min int64 `json:"min,omitempty"`
}

type NetworkConnectivity struct {
	BluetoothEnabled bool   `json:"bluetoothEnabled,omitempty"`
	Carrier          string `json:"carrier,omitempty"`
	CellularEnabled  bool   `json:"cellularEnabled,omitempty"`
	WifiEnabled      bool   `json:"wifiEnabled,omitempty"`
}

type Number struct {
	End   string `json:"end,omitempty"`
	Start string `json:"start,omitempty"`
}

type OpenActionFields struct {
	ConfigurationFields map[string]any   `json:"configurationFields,omitempty"`
	OpenAction          *DomainEntityRef `json:"openAction,omitempty"`
}

type OpenActionProperties struct {
	ConfigurationFields map[string]any `json:"configurationFields,omitempty"`
	OpenActionName      string         `json:"openActionName,omitempty"`
}

type Outcome struct {
	AssociatedValueField *AssociatedValueField `json:"associatedValueField,omitempty"`
	Context              *Context              `json:"context,omitempty"`
	CreatedDate          string                `json:"createdDate,omitempty"`
	Description          string                `json:"description,omitempty"`
	DisplayName          string                `json:"displayName,omitempty"`
	Id                   string                `json:"id,omitempty"`
	IsActive             bool                  `json:"isActive,omitempty"`
	IsPositive           bool                  `json:"isPositive,omitempty"`
	Journey              *Journey              `json:"journey,omitempty"`
	ModifiedDate         string                `json:"modifiedDate,omitempty"`
	SelfUri              string                `json:"selfUri,omitempty"`
	Version              int                   `json:"version,omitempty"`
}

type OutcomeAchievedEvent struct {
	Browser          *Browser                     `json:"browser,omitempty"`
	Device           *Device                      `json:"device,omitempty"`
	Geolocation      *JourneyGeolocation          `json:"geolocation,omitempty"`
	IpAddress        string                       `json:"ipAddress,omitempty"`
	IpOrganization   string                       `json:"ipOrganization,omitempty"`
	MktCampaign      *JourneyCampaign             `json:"mktCampaign,omitempty"`
	Outcome          *OutcomeAchievedEventOutcome `json:"outcome,omitempty"`
	UserAgentString  string                       `json:"userAgentString,omitempty"`
	VisitCreatedDate string                       `json:"visitCreatedDate,omitempty"`
	VisitReferrer    *Referrer                    `json:"visitReferrer,omitempty"`
}

type OutcomeAchievedEventOutcome struct {
	DisplayName string `json:"displayName,omitempty"`
	Id          string `json:"id,omitempty"`
	SelfUri     string `json:"selfUri,omitempty"`
	Version     int    `json:"version,omitempty"`
}

type OutcomeAchievement struct {
	AchievedDate string           `json:"achievedDate,omitempty"`
	Outcome      *AchievedOutcome `json:"outcome,omitempty"`
}

type OutcomeListing struct {
	Entities    []*Outcome `json:"entities,omitempty"`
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

type OutcomePercentileCondition struct {
	FallbackPercentile float32 `json:"fallbackPercentile,omitempty"`
	MaximumPercentile  float32 `json:"maximumPercentile,omitempty"`
	OutcomeId          string  `json:"outcomeId,omitempty"`
}

type OutcomePredictor struct {
	Id      string      `json:"id,omitempty"`
	Outcome *OutcomeRef `json:"outcome,omitempty"`
	SelfUri string      `json:"selfUri,omitempty"`
}

type OutcomePredictorListing struct {
	Entities []*OutcomePredictor `json:"entities,omitempty"`
}

type OutcomePredictorRequest struct {
	Outcome *OutcomeRefRequest `json:"outcome,omitempty"`
}

type OutcomeProbabilityCondition struct {
	MaximumProbability float32 `json:"maximumProbability,omitempty"`
	OutcomeId          string  `json:"outcomeId,omitempty"`
	Probability        float32 `json:"probability,omitempty"`
}

type OutcomeQuantileCondition struct {
	FallbackQuantileThreshold float32 `json:"fallbackQuantileThreshold,omitempty"`
	MaxQuantileThreshold      float32 `json:"maxQuantileThreshold,omitempty"`
	OutcomeId                 string  `json:"outcomeId,omitempty"`
}

type OutcomeRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type OutcomeRefRequest struct {
	Id string `json:"id,omitempty"`
}

type OutcomeRequest struct {
	AssociatedValueField *AssociatedValueField `json:"associatedValueField,omitempty"`
	Context              *RequestContext       `json:"context,omitempty"`
	Description          string                `json:"description,omitempty"`
	DisplayName          string                `json:"displayName,omitempty"`
	IsActive             bool                  `json:"isActive,omitempty"`
	IsPositive           bool                  `json:"isPositive,omitempty"`
	Journey              *RequestJourney       `json:"journey,omitempty"`
	Version              int                   `json:"version,omitempty"`
}

type OutcomeScore struct {
	Outcome               *AddressableEntityRef `json:"outcome,omitempty"`
	Percentile            int                   `json:"percentile,omitempty"`
	Probability           float32               `json:"probability,omitempty"`
	Quantile              float32               `json:"quantile,omitempty"`
	SessionMaxPercentile  int                   `json:"sessionMaxPercentile,omitempty"`
	SessionMaxProbability float32               `json:"sessionMaxProbability,omitempty"`
	SessionMaxQuantile    float32               `json:"sessionMaxQuantile,omitempty"`
}

type OutcomeScoresResult struct {
	ModifiedDate  string          `json:"modifiedDate,omitempty"`
	OutcomeScores []*OutcomeScore `json:"outcomeScores,omitempty"`
}

type PatchAction struct {
	ActionTemplate          *ActionMapActionTemplate      `json:"actionTemplate,omitempty"`
	ArchitectFlowFields     *ArchitectFlowFields          `json:"architectFlowFields,omitempty"`
	MediaType               string                        `json:"mediaType,omitempty"`
	OpenActionFields        *OpenActionFields             `json:"openActionFields,omitempty"`
	WebMessagingOfferFields *PatchWebMessagingOfferFields `json:"webMessagingOfferFields,omitempty"`
}

type PatchActionMap struct {
	Action                                  *PatchAction                   `json:"action,omitempty"`
	ActionMapScheduleGroups                 *PatchActionMapScheduleGroups  `json:"actionMapScheduleGroups,omitempty"`
	Activation                              *Activation                    `json:"activation,omitempty"`
	CreatedDate                             string                         `json:"createdDate,omitempty"`
	DisplayName                             string                         `json:"displayName,omitempty"`
	EndDate                                 string                         `json:"endDate,omitempty"`
	Id                                      string                         `json:"id,omitempty"`
	IgnoreFrequencyCap                      bool                           `json:"ignoreFrequencyCap,omitempty"`
	IsActive                                bool                           `json:"isActive,omitempty"`
	ModifiedDate                            string                         `json:"modifiedDate,omitempty"`
	PageUrlConditions                       []*UrlCondition                `json:"pageUrlConditions,omitempty"`
	SelfUri                                 string                         `json:"selfUri,omitempty"`
	StartDate                               string                         `json:"startDate,omitempty"`
	TriggerWithEventConditions              []*EventCondition              `json:"triggerWithEventConditions,omitempty"`
	TriggerWithOutcomePercentileConditions  []*OutcomePercentileCondition  `json:"triggerWithOutcomePercentileConditions,omitempty"`
	TriggerWithOutcomeProbabilityConditions []*OutcomeProbabilityCondition `json:"triggerWithOutcomeProbabilityConditions,omitempty"`
	TriggerWithOutcomeQuantileConditions    []*OutcomeQuantileCondition    `json:"triggerWithOutcomeQuantileConditions,omitempty"`
	TriggerWithSegments                     []string                       `json:"triggerWithSegments,omitempty"`
	Version                                 int                            `json:"version,omitempty"`
	Weight                                  int                            `json:"weight,omitempty"`
}

type PatchActionMapScheduleGroups struct {
	ActionMapScheduleGroup          *ActionMapScheduleGroup `json:"actionMapScheduleGroup,omitempty"`
	EmergencyActionMapScheduleGroup *ActionMapScheduleGroup `json:"emergencyActionMapScheduleGroup,omitempty"`
}

type PatchActionTemplate struct {
	ContentOffer *PatchContentOffer `json:"contentOffer,omitempty"`
	Description  string             `json:"description,omitempty"`
	MediaType    string             `json:"mediaType,omitempty"`
	Name         string             `json:"name,omitempty"`
	State        string             `json:"state,omitempty"`
	Version      int                `json:"version,omitempty"`
}

type PatchAssociatedValueField struct {
	DataType string `json:"dataType,omitempty"`
	Name     string `json:"name,omitempty"`
}

type PatchCallToAction struct {
	Target string `json:"target,omitempty"`
	Text   string `json:"text,omitempty"`
	Url    string `json:"url,omitempty"`
}

type PatchCloseButtonStyleProperties struct {
	Color   string  `json:"color,omitempty"`
	Opacity float32 `json:"opacity,omitempty"`
}

type PatchContentOffer struct {
	Body         string                                 `json:"body,omitempty"`
	CallToAction *PatchCallToAction                     `json:"callToAction,omitempty"`
	DisplayMode  string                                 `json:"displayMode,omitempty"`
	Headline     string                                 `json:"headline,omitempty"`
	ImageAltText string                                 `json:"imageAltText,omitempty"`
	ImageUrl     string                                 `json:"imageUrl,omitempty"`
	LayoutMode   string                                 `json:"layoutMode,omitempty"`
	Style        *PatchContentOfferStylingConfiguration `json:"style,omitempty"`
	Title        string                                 `json:"title,omitempty"`
}

type PatchContentOfferStyleProperties struct {
	BackgroundColor string `json:"backgroundColor,omitempty"`
	Color           string `json:"color,omitempty"`
	Padding         string `json:"padding,omitempty"`
}

type PatchContentOfferStylingConfiguration struct {
	Body        *PatchTextStyleProperties         `json:"body,omitempty"`
	CloseButton *PatchCloseButtonStyleProperties  `json:"closeButton,omitempty"`
	CtaButton   *PatchCtaButtonStyleProperties    `json:"ctaButton,omitempty"`
	Headline    *PatchTextStyleProperties         `json:"headline,omitempty"`
	Offer       *PatchContentOfferStyleProperties `json:"offer,omitempty"`
	Position    *PatchContentPositionProperties   `json:"position,omitempty"`
	Title       *PatchTextStyleProperties         `json:"title,omitempty"`
}

type PatchContentPositionProperties struct {
	Bottom string `json:"bottom,omitempty"`
	Left   string `json:"left,omitempty"`
	Right  string `json:"right,omitempty"`
	Top    string `json:"top,omitempty"`
}

type PatchContext struct {
	Patterns []*PatchContextPattern `json:"patterns,omitempty"`
}

type PatchContextPattern struct {
	Criteria []*PatchEntityTypeCriteria `json:"criteria,omitempty"`
}

type PatchCriteria struct {
	Key              string   `json:"key,omitempty"`
	Operator         string   `json:"operator,omitempty"`
	ShouldIgnoreCase bool     `json:"shouldIgnoreCase,omitempty"`
	Values           []string `json:"values,omitempty"`
}

type PatchCtaButtonStyleProperties struct {
	BackgroundColor string `json:"backgroundColor,omitempty"`
	Color           string `json:"color,omitempty"`
	Font            string `json:"font,omitempty"`
	FontSize        string `json:"fontSize,omitempty"`
	TextAlign       string `json:"textAlign,omitempty"`
}

type PatchEntityTypeCriteria struct {
	EntityType       string   `json:"entityType,omitempty"`
	Key              string   `json:"key,omitempty"`
	Operator         string   `json:"operator,omitempty"`
	ShouldIgnoreCase bool     `json:"shouldIgnoreCase,omitempty"`
	Values           []string `json:"values,omitempty"`
}

type PatchExternalSegment struct {
	Name string `json:"name,omitempty"`
}

type PatchJourney struct {
	Patterns []*PatchJourneyPattern `json:"patterns,omitempty"`
}

type PatchJourneyPattern struct {
	Count       int              `json:"count,omitempty"`
	Criteria    []*PatchCriteria `json:"criteria,omitempty"`
	EventName   string           `json:"eventName,omitempty"`
	SessionType string           `json:"sessionType,omitempty"`
	StreamType  string           `json:"streamType,omitempty"`
}

type PatchOutcome struct {
	AssociatedValueField *PatchAssociatedValueField `json:"associatedValueField,omitempty"`
	Context              *PatchContext              `json:"context,omitempty"`
	Description          string                     `json:"description,omitempty"`
	DisplayName          string                     `json:"displayName,omitempty"`
	IsActive             bool                       `json:"isActive,omitempty"`
	IsPositive           bool                       `json:"isPositive,omitempty"`
	Journey              *PatchJourney              `json:"journey,omitempty"`
	Version              int                        `json:"version,omitempty"`
}

type PatchSegment struct {
	AssignmentExpirationDays int                   `json:"assignmentExpirationDays,omitempty"`
	Color                    string                `json:"color,omitempty"`
	Context                  *PatchContext         `json:"context,omitempty"`
	Description              string                `json:"description,omitempty"`
	DisplayName              string                `json:"displayName,omitempty"`
	ExternalSegment          *PatchExternalSegment `json:"externalSegment,omitempty"`
	IsActive                 bool                  `json:"isActive,omitempty"`
	Journey                  *PatchJourney         `json:"journey,omitempty"`
	ShouldDisplayToAgent     bool                  `json:"shouldDisplayToAgent,omitempty"`
	Version                  int                   `json:"version,omitempty"`
}

type PatchTextStyleProperties struct {
	Color     string `json:"color,omitempty"`
	Font      string `json:"font,omitempty"`
	FontSize  string `json:"fontSize,omitempty"`
	TextAlign string `json:"textAlign,omitempty"`
}

type PatchWebMessagingOfferFields struct {
	ArchitectFlow *AddressableEntityRef `json:"architectFlow,omitempty"`
	OfferText     string                `json:"offerText,omitempty"`
}

type Referrer struct {
	Domain      string `json:"domain,omitempty"`
	Fragment    string `json:"fragment,omitempty"`
	Hostname    string `json:"hostname,omitempty"`
	Keywords    string `json:"keywords,omitempty"`
	Medium      string `json:"medium,omitempty"`
	Name        string `json:"name,omitempty"`
	Pathname    string `json:"pathname,omitempty"`
	QueryString string `json:"queryString,omitempty"`
	Url         string `json:"url,omitempty"`
}

type RequestContext struct {
	Patterns []*RequestContextPattern `json:"patterns,omitempty"`
}

type RequestContextPattern struct {
	Criteria []*RequestEntityTypeCriteria `json:"criteria,omitempty"`
}

type RequestCriteria struct {
	Key              string   `json:"key,omitempty"`
	Operator         string   `json:"operator,omitempty"`
	ShouldIgnoreCase bool     `json:"shouldIgnoreCase,omitempty"`
	Values           []string `json:"values,omitempty"`
}

type RequestDevice struct {
	Category      string `json:"category,omitempty"`
	Fingerprint   string `json:"fingerprint,omitempty"`
	IsMobile      bool   `json:"isMobile,omitempty"`
	Manufacturer  string `json:"manufacturer,omitempty"`
	OsFamily      string `json:"osFamily,omitempty"`
	OsVersion     string `json:"osVersion,omitempty"`
	ScreenDensity int    `json:"screenDensity,omitempty"`
	ScreenHeight  int    `json:"screenHeight,omitempty"`
	ScreenWidth   int    `json:"screenWidth,omitempty"`
	Type          string `json:"type,omitempty"`
}

type RequestEntityTypeCriteria struct {
	EntityType       string   `json:"entityType,omitempty"`
	Key              string   `json:"key,omitempty"`
	Operator         string   `json:"operator,omitempty"`
	ShouldIgnoreCase bool     `json:"shouldIgnoreCase,omitempty"`
	Values           []string `json:"values,omitempty"`
}

type RequestExternalSegment struct {
	Id     string `json:"id,omitempty"`
	Name   string `json:"name,omitempty"`
	Source string `json:"source,omitempty"`
}

type RequestJourney struct {
	Patterns []*RequestJourneyPattern `json:"patterns,omitempty"`
}

type RequestJourneyPattern struct {
	Count       int                `json:"count,omitempty"`
	Criteria    []*RequestCriteria `json:"criteria,omitempty"`
	EventName   string             `json:"eventName,omitempty"`
	SessionType string             `json:"sessionType,omitempty"`
	StreamType  string             `json:"streamType,omitempty"`
}

type RequestMapping struct {
	AttributeType string `json:"attributeType,omitempty"`
	MappingType   string `json:"mappingType,omitempty"`
	Name          string `json:"name,omitempty"`
	Value         string `json:"value,omitempty"`
}

type RequestPage struct {
	Keywords string `json:"keywords,omitempty"`
	Lang     string `json:"lang,omitempty"`
	Title    string `json:"title,omitempty"`
	Url      string `json:"url,omitempty"`
}

type ResponsePage struct {
	Domain      string `json:"domain,omitempty"`
	Fragment    string `json:"fragment,omitempty"`
	Hostname    string `json:"hostname,omitempty"`
	Keywords    string `json:"keywords,omitempty"`
	Lang        string `json:"lang,omitempty"`
	Pathname    string `json:"pathname,omitempty"`
	QueryString string `json:"queryString,omitempty"`
	Title       string `json:"title,omitempty"`
	Url         string `json:"url,omitempty"`
}

type Schema struct {
	Description string   `json:"description,omitempty"`
	Items       *Items   `json:"items,omitempty"`
	Pattern     string   `json:"pattern,omitempty"`
	Title       string   `json:"title,omitempty"`
	Type        []string `json:"type,omitempty"`
}

type SchemaQuantityLimits struct {
	Id                             string `json:"id,omitempty"`
	MaxFieldDescriptionCharacters  int    `json:"maxFieldDescriptionCharacters,omitempty"`
	MaxFieldNameCharacters         int    `json:"maxFieldNameCharacters,omitempty"`
	MaxFieldTitleCharacters        int    `json:"maxFieldTitleCharacters,omitempty"`
	MaxNumberOfFieldsPerOrg        int    `json:"maxNumberOfFieldsPerOrg,omitempty"`
	MaxNumberOfFieldsPerSchema     int    `json:"maxNumberOfFieldsPerSchema,omitempty"`
	MaxNumberOfSchemasPerOrg       int    `json:"maxNumberOfSchemasPerOrg,omitempty"`
	MaxSchemaDescriptionCharacters int    `json:"maxSchemaDescriptionCharacters,omitempty"`
	MaxSchemaNameCharacters        int    `json:"maxSchemaNameCharacters,omitempty"`
	MinFieldDescriptionCharacters  int    `json:"minFieldDescriptionCharacters,omitempty"`
	MinFieldNameCharacters         int    `json:"minFieldNameCharacters,omitempty"`
	MinFieldTitleCharacters        int    `json:"minFieldTitleCharacters,omitempty"`
	MinSchemaDescriptionCharacters int    `json:"minSchemaDescriptionCharacters,omitempty"`
	MinSchemaNameCharacters        int    `json:"minSchemaNameCharacters,omitempty"`
	Name                           string `json:"name,omitempty"`
	SelfUri                        string `json:"selfUri,omitempty"`
}

type SdkLibrary struct {
	Name    string `json:"name,omitempty"`
	Version string `json:"version,omitempty"`
}

type SegmentAssignmentEvent struct {
	Segment *AddressableEntityRef `json:"segment,omitempty"`
}

type SegmentEstimateCount struct {
	Count     int    `json:"count,omitempty"`
	SegmentId string `json:"segmentId,omitempty"`
}

type SegmentListing struct {
	Entities    []*JourneySegment `json:"entities,omitempty"`
	FirstUri    string            `json:"firstUri,omitempty"`
	LastUri     string            `json:"lastUri,omitempty"`
	NextUri     string            `json:"nextUri,omitempty"`
	PageCount   int               `json:"pageCount,omitempty"`
	PageNumber  int               `json:"pageNumber,omitempty"`
	PageSize    int               `json:"pageSize,omitempty"`
	PreviousUri string            `json:"previousUri,omitempty"`
	SelfUri     string            `json:"selfUri,omitempty"`
	Total       int64             `json:"total,omitempty"`
}

type ServiceLevel struct {
	DurationMs int64   `json:"durationMs,omitempty"`
	Percentage float64 `json:"percentage,omitempty"`
}

type Session struct {
	App                    *JourneyApp                  `json:"app,omitempty"`
	AttributeLists         map[string]any               `json:"attributeLists,omitempty"`
	Attributes             map[string]any               `json:"attributes,omitempty"`
	Authenticated          bool                         `json:"authenticated,omitempty"`
	AwayDate               string                       `json:"awayDate,omitempty"`
	Browser                *Browser                     `json:"browser,omitempty"`
	CaseAssociations       []*JourneyCaseAssociation    `json:"caseAssociations,omitempty"`
	CaseEntity             *AddressableEntityRef        `json:"caseEntity,omitempty"`
	CaseReference          string                       `json:"caseReference,omitempty"`
	CaseStatus             string                       `json:"caseStatus,omitempty"`
	Conversation           *AddressableEntityRef        `json:"conversation,omitempty"`
	ConversationChannels   []*ConversationChannel       `json:"conversationChannels,omitempty"`
	ConversationSubject    string                       `json:"conversationSubject,omitempty"`
	CreatedDate            string                       `json:"createdDate,omitempty"`
	CustomerId             string                       `json:"customerId,omitempty"`
	CustomerIdType         string                       `json:"customerIdType,omitempty"`
	Device                 *Device                      `json:"device,omitempty"`
	DivisionIds            []string                     `json:"divisionIds,omitempty"`
	DurationInSeconds      int                          `json:"durationInSeconds,omitempty"`
	EndedDate              string                       `json:"endedDate,omitempty"`
	EventCount             int                          `json:"eventCount,omitempty"`
	ExternalContact        *AddressableEntityRef        `json:"externalContact,omitempty"`
	ExternalId             string                       `json:"externalId,omitempty"`
	ExternalUrl            string                       `json:"externalUrl,omitempty"`
	Geolocation            *JourneyGeolocation          `json:"geolocation,omitempty"`
	Id                     string                       `json:"id,omitempty"`
	IdleDate               string                       `json:"idleDate,omitempty"`
	IpAddress              string                       `json:"ipAddress,omitempty"`
	IpOrganization         string                       `json:"ipOrganization,omitempty"`
	LastAcdOutcome         string                       `json:"lastAcdOutcome,omitempty"`
	LastConnectedQueue     *ConnectedQueue              `json:"lastConnectedQueue,omitempty"`
	LastConnectedUser      *ConnectedUser               `json:"lastConnectedUser,omitempty"`
	LastEvent              *SessionLastEvent            `json:"lastEvent,omitempty"`
	LastPage               *JourneyPage                 `json:"lastPage,omitempty"`
	LastScreen             string                       `json:"lastScreen,omitempty"`
	LastUserDisconnectType string                       `json:"lastUserDisconnectType,omitempty"`
	LastUserDisposition    *ConversationUserDisposition `json:"lastUserDisposition,omitempty"`
	MktCampaign            *JourneyCampaign             `json:"mktCampaign,omitempty"`
	NetworkConnectivity    *NetworkConnectivity         `json:"networkConnectivity,omitempty"`
	OriginatingDirection   string                       `json:"originatingDirection,omitempty"`
	OutcomeAchievements    []*OutcomeAchievement        `json:"outcomeAchievements,omitempty"`
	PageviewCount          int                          `json:"pageviewCount,omitempty"`
	Referrer               *Referrer                    `json:"referrer,omitempty"`
	ScreenviewCount        int                          `json:"screenviewCount,omitempty"`
	SdkLibrary             *SdkLibrary                  `json:"sdkLibrary,omitempty"`
	SearchTerms            []string                     `json:"searchTerms,omitempty"`
	SegmentAssignments     []*SessionSegmentAssignment  `json:"segmentAssignments,omitempty"`
	SelfUri                string                       `json:"selfUri,omitempty"`
	ShortId                string                       `json:"shortId,omitempty"`
	Type                   string                       `json:"type,omitempty"`
	UserAgentString        string                       `json:"userAgentString,omitempty"`
}

type SessionLastEvent struct {
	CreatedDate string `json:"createdDate,omitempty"`
	EventName   string `json:"eventName,omitempty"`
	Id          string `json:"id,omitempty"`
}

type SessionSegmentAssignment struct {
	AssignedDate string           `json:"assignedDate,omitempty"`
	Segment      *AssignedSegment `json:"segment,omitempty"`
}

type TextStyleProperties struct {
	Color     string `json:"color,omitempty"`
	Font      string `json:"font,omitempty"`
	FontSize  string `json:"fontSize,omitempty"`
	TextAlign string `json:"textAlign,omitempty"`
}

type UnprocessedExternalEvent struct {
	ErrorMessage         string         `json:"errorMessage,omitempty"`
	Event                *ExternalEvent `json:"event,omitempty"`
	IsRetryable          bool           `json:"isRetryable,omitempty"`
	OriginalRequestIndex int            `json:"originalRequestIndex,omitempty"`
	StatusCode           int            `json:"statusCode,omitempty"`
}

type UpdateExternalEventRequest struct {
	DisplayName string `json:"displayName,omitempty"`
	Rank        int    `json:"rank,omitempty"`
}

type UpdateExternalEventResponse struct {
	ActivationStatus string `json:"activationStatus,omitempty"`
	DisplayName      string `json:"displayName,omitempty"`
	EventName        string `json:"eventName,omitempty"`
	Rank             int    `json:"rank,omitempty"`
	SchemaId         string `json:"schemaId,omitempty"`
}

type UpdateExternalEventsConfigurationRequest struct {
	Description string `json:"description,omitempty"`
	Name        string `json:"name,omitempty"`
}

type UrlCondition struct {
	Operator string   `json:"operator,omitempty"`
	Values   []string `json:"values,omitempty"`
}

type ValidationLimits struct {
	MaxItems  *MaxLength `json:"maxItems,omitempty"`
	MaxLength *MaxLength `json:"maxLength,omitempty"`
	Maximum   *MaxLength `json:"maximum,omitempty"`
	MinItems  *MinLength `json:"minItems,omitempty"`
	MinLength *MinLength `json:"minLength,omitempty"`
	Minimum   *MinLength `json:"minimum,omitempty"`
}

type WebActionEvent struct {
	Action            *EventAction          `json:"action,omitempty"`
	ActionMap         *ActionEventActionMap `json:"actionMap,omitempty"`
	Browser           *Browser              `json:"browser,omitempty"`
	Device            *Device               `json:"device,omitempty"`
	ErrorCode         string                `json:"errorCode,omitempty"`
	ErrorMessage      string                `json:"errorMessage,omitempty"`
	Geolocation       *JourneyGeolocation   `json:"geolocation,omitempty"`
	IpAddress         string                `json:"ipAddress,omitempty"`
	IpOrganization    string                `json:"ipOrganization,omitempty"`
	MktCampaign       *JourneyCampaign      `json:"mktCampaign,omitempty"`
	TimeToDisposition int64                 `json:"timeToDisposition,omitempty"`
	UserAgentString   string                `json:"userAgentString,omitempty"`
	VisitReferrer     *Referrer             `json:"visitReferrer,omitempty"`
}

type WebEvent struct {
	Attributes         map[string]any      `json:"attributes,omitempty"`
	Authenticated      bool                `json:"authenticated,omitempty"`
	Browser            *Browser            `json:"browser,omitempty"`
	Device             *Device             `json:"device,omitempty"`
	EventName          string              `json:"eventName,omitempty"`
	Geolocation        *JourneyGeolocation `json:"geolocation,omitempty"`
	IpAddress          string              `json:"ipAddress,omitempty"`
	IpOrganization     string              `json:"ipOrganization,omitempty"`
	MktCampaign        *JourneyCampaign    `json:"mktCampaign,omitempty"`
	Page               *JourneyPage        `json:"page,omitempty"`
	Referrer           *Referrer           `json:"referrer,omitempty"`
	SearchQuery        string              `json:"searchQuery,omitempty"`
	TotalEventCount    int                 `json:"totalEventCount,omitempty"`
	TotalPageviewCount int                 `json:"totalPageviewCount,omitempty"`
	Traits             map[string]any      `json:"traits,omitempty"`
	UserAgentString    string              `json:"userAgentString,omitempty"`
}

type WebEventBrowser struct {
	Family  string `json:"family,omitempty"`
	Lang    string `json:"lang,omitempty"`
	Version string `json:"version,omitempty"`
}

type WebEventDevice struct {
	Category      string `json:"category,omitempty"`
	IsMobile      bool   `json:"isMobile,omitempty"`
	Manufacturer  string `json:"manufacturer,omitempty"`
	OsFamily      string `json:"osFamily,omitempty"`
	OsVersion     string `json:"osVersion,omitempty"`
	ScreenDensity int    `json:"screenDensity,omitempty"`
	ScreenHeight  int    `json:"screenHeight,omitempty"`
	ScreenWidth   int    `json:"screenWidth,omitempty"`
	Type          string `json:"type,omitempty"`
}

type WebEventRequest struct {
	Attributes       map[string]any   `json:"attributes,omitempty"`
	Browser          *WebEventBrowser `json:"browser,omitempty"`
	CreatedDate      string           `json:"createdDate,omitempty"`
	CustomerCookieId string           `json:"customerCookieId,omitempty"`
	Device           *WebEventDevice  `json:"device,omitempty"`
	EventName        string           `json:"eventName,omitempty"`
	ExternalId       string           `json:"externalId,omitempty"`
	IpAddress        string           `json:"ipAddress,omitempty"`
	Page             *RequestPage     `json:"page,omitempty"`
	ReferrerUrl      string           `json:"referrerUrl,omitempty"`
	SearchQuery      string           `json:"searchQuery,omitempty"`
	Traits           map[string]any   `json:"traits,omitempty"`
	UserAgentString  string           `json:"userAgentString,omitempty"`
}

type WebEventResponse struct {
	Attributes      map[string]any           `json:"attributes,omitempty"`
	Authenticated   bool                     `json:"authenticated,omitempty"`
	Browser         *WebEventBrowser         `json:"browser,omitempty"`
	CreatedDate     string                   `json:"createdDate,omitempty"`
	CustomerId      string                   `json:"customerId,omitempty"`
	CustomerIdType  string                   `json:"customerIdType,omitempty"`
	Device          *WebEventDevice          `json:"device,omitempty"`
	EventName       string                   `json:"eventName,omitempty"`
	ExternalId      string                   `json:"externalId,omitempty"`
	Geolocation     *JourneyGeolocation      `json:"geolocation,omitempty"`
	IpOrganization  string                   `json:"ipOrganization,omitempty"`
	MktCampaign     *JourneyCampaign         `json:"mktCampaign,omitempty"`
	Page            *ResponsePage            `json:"page,omitempty"`
	Referrer        *Referrer                `json:"referrer,omitempty"`
	SearchQuery     string                   `json:"searchQuery,omitempty"`
	Session         *WebEventResponseSession `json:"session,omitempty"`
	Traits          map[string]any           `json:"traits,omitempty"`
	UserAgentString string                   `json:"userAgentString,omitempty"`
}

type WebEventResponseSession struct {
	CreatedDate       string    `json:"createdDate,omitempty"`
	DurationInSeconds int       `json:"durationInSeconds,omitempty"`
	EventCount        int       `json:"eventCount,omitempty"`
	Id                string    `json:"id,omitempty"`
	PageviewCount     int       `json:"pageviewCount,omitempty"`
	Referrer          *Referrer `json:"referrer,omitempty"`
	SelfUri           string    `json:"selfUri,omitempty"`
}

type WebMessagingOfferFields struct {
	ArchitectFlow *AddressableEntityRef `json:"architectFlow,omitempty"`
	OfferText     string                `json:"offerText,omitempty"`
}

type WebMessagingOfferProperties struct {
	OfferText string `json:"offerText,omitempty"`
}
