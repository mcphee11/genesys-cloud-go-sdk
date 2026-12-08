package telephony

type AddressableEntityRef struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type AgentGreeting struct {
	Id                            *string `json:"id,omitempty"`
	InboundPrompt                 *Prompt `json:"inboundPrompt,omitempty"`
	InboundPromptDefaultLanguage  *string `json:"inboundPromptDefaultLanguage,omitempty"`
	OutboundPrompt                *Prompt `json:"outboundPrompt,omitempty"`
	OutboundPromptDefaultLanguage *string `json:"outboundPromptDefaultLanguage,omitempty"`
	SelfUri                       *string `json:"selfUri,omitempty"`
}

type AudioFormat struct {
	BitsPerSample *int    `json:"bitsPerSample,omitempty"`
	Channels      *int    `json:"channels,omitempty"`
	Encoding      *string `json:"encoding,omitempty"`
	SampleRate    *int    `json:"sampleRate,omitempty"`
}

type Biography struct {
	Biography *string      `json:"biography,omitempty"`
	Education []*Education `json:"education,omitempty"`
	Hobbies   []string     `json:"hobbies,omitempty"`
	Interests []string     `json:"interests,omitempty"`
	Spouse    *string      `json:"spouse,omitempty"`
}

type BulkEntityErrorPrefix struct {
	Code      *string            `json:"code,omitempty"`
	Details   []*BulkErrorDetail `json:"details,omitempty"`
	Entity    *Prefix            `json:"entity,omitempty"`
	Message   *string            `json:"message,omitempty"`
	Retryable *bool              `json:"retryable,omitempty"`
	Status    *int               `json:"status,omitempty"`
}

type BulkErrorDetail struct {
	FieldName *string `json:"fieldName,omitempty"`
	Message   *string `json:"message,omitempty"`
	Value     *string `json:"value,omitempty"`
}

type BulkPrefixesRequest struct {
	Entities []*Prefix `json:"entities"`
}

type BulkPrefixesResponse struct {
	ErrorCount   *int                                                   `json:"errorCount,omitempty"`
	ErrorIndexes []int                                                  `json:"errorIndexes,omitempty"`
	Results      []*BulkResponseResultPrefixPrefixBulkEntityErrorPrefix `json:"results,omitempty"`
}

type BulkResponseResultPrefixPrefixBulkEntityErrorPrefix struct {
	Entity  *Prefix                `json:"entity,omitempty"`
	Error   *BulkEntityErrorPrefix `json:"error,omitempty"`
	Id      *string                `json:"id,omitempty"`
	Status  *int                   `json:"status,omitempty"`
	Success *bool                  `json:"success,omitempty"`
}

type CallSimulationResult struct {
	Allowed       bool    `json:"allowed"`
	Level         *string `json:"level,omitempty"`
	MatchedPrefix *string `json:"matchedPrefix,omitempty"`
}

type CallerId struct {
	CustomNumber string `json:"customNumber"`
}

type CallerIdGroup struct {
	CallerIds       []*CallerId        `json:"callerIds,omitempty"`
	CreatedBy       *string            `json:"createdBy,omitempty"`
	CreatedByApp    *string            `json:"createdByApp,omitempty"`
	DateCreated     *string            `json:"dateCreated,omitempty"`
	DateModified    *string            `json:"dateModified,omitempty"`
	Description     *string            `json:"description,omitempty"`
	DirectoryGroups []*DomainEntityRef `json:"directoryGroups,omitempty"`
	Division        *Division          `json:"division,omitempty"`
	Id              *string            `json:"id,omitempty"`
	ModifiedBy      *string            `json:"modifiedBy,omitempty"`
	ModifiedByApp   *string            `json:"modifiedByApp,omitempty"`
	Name            string             `json:"name"`
	SelfUri         *string            `json:"selfUri,omitempty"`
	Users           []*DomainEntityRef `json:"users,omitempty"`
	Version         *int               `json:"version,omitempty"`
}

type CallerIdGroupEntityListing struct {
	Entities              []*CallerIdGroup `json:"entities,omitempty"`
	FirstUri              *string          `json:"firstUri,omitempty"`
	LastUri               *string          `json:"lastUri,omitempty"`
	NextUri               *string          `json:"nextUri,omitempty"`
	PageCount             *int             `json:"pageCount,omitempty"`
	PageNumber            *int             `json:"pageNumber,omitempty"`
	PageSize              *int             `json:"pageSize,omitempty"`
	PreviousUri           *string          `json:"previousUri,omitempty"`
	SelfUri               *string          `json:"selfUri,omitempty"`
	Total                 *int64           `json:"total,omitempty"`
	TotalNumberOfEntities *int64           `json:"totalNumberOfEntities,omitempty"`
}

type CallerIdGroupSearchCriteria struct {
	DateFormat *string                        `json:"dateFormat,omitempty"`
	EndValue   *string                        `json:"endValue,omitempty"`
	Fields     []string                       `json:"fields,omitempty"`
	Group      []*CallerIdGroupSearchCriteria `json:"group,omitempty"`
	Operator   *string                        `json:"operator,omitempty"`
	StartValue *string                        `json:"startValue,omitempty"`
	Type       string                         `json:"type"`
	Value      *string                        `json:"value,omitempty"`
	Values     []string                       `json:"values,omitempty"`
}

type CallerIdGroupSearchRequest struct {
	PageNumber *int                           `json:"pageNumber,omitempty"`
	PageSize   *int                           `json:"pageSize,omitempty"`
	Query      []*CallerIdGroupSearchCriteria `json:"query"`
	Sort       []*SearchSort                  `json:"sort,omitempty"`
	SortBy     *string                        `json:"sortBy,omitempty"`
	SortOrder  *string                        `json:"sortOrder,omitempty"`
}

type CallerIdGroupsSearchResponse struct {
	CurrentPage  *string          `json:"currentPage,omitempty"`
	NextPage     *string          `json:"nextPage,omitempty"`
	PageCount    int              `json:"pageCount"`
	PageNumber   int              `json:"pageNumber"`
	PageSize     int              `json:"pageSize"`
	PreviousPage *string          `json:"previousPage,omitempty"`
	Results      []*CallerIdGroup `json:"results"`
	Total        int64            `json:"total"`
	Types        []string         `json:"types"`
}

type CallerIdOwnerDomainEntityRef struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
	Type    string  `json:"type"`
}

type Callheader struct {
	Headers map[string][]string `json:"headers,omitempty"`
	Id      *string             `json:"id,omitempty"`
	Name    *string             `json:"name,omitempty"`
	SelfUri *string             `json:"selfUri,omitempty"`
}

type Callmessage struct {
	Id      *string `json:"id,omitempty"`
	Message *string `json:"message,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type Chat struct {
	JabberId *string `json:"jabberId,omitempty"`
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

type CreateOrganizationLink struct {
	TargetOrganizationId string `json:"targetOrganizationId"`
	TargetRegion         string `json:"targetRegion"`
}

type Detail struct {
	EntityId   *string `json:"entityId,omitempty"`
	EntityName *string `json:"entityName,omitempty"`
	ErrorCode  *string `json:"errorCode,omitempty"`
	FieldName  *string `json:"fieldName,omitempty"`
}

type DisasterRecoveryAllRoutingRequest struct {
	SourceOrganizationId string `json:"sourceOrganizationId"`
	SwitchOrganizationId string `json:"switchOrganizationId"`
	TargetRegion         string `json:"targetRegion"`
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

type HomerRecord struct {
	Auth             *string `json:"auth,omitempty"`
	AuthUser         *string `json:"authUser,omitempty"`
	Callid           *string `json:"callid,omitempty"`
	CallidAleg       *string `json:"callidAleg,omitempty"`
	ContactIp        *string `json:"contactIp,omitempty"`
	ContactPort      *string `json:"contactPort,omitempty"`
	ContactUser      *string `json:"contactUser,omitempty"`
	ContentType      *string `json:"contentType,omitempty"`
	ConversationId   *string `json:"conversationId,omitempty"`
	CorrelationId    *string `json:"correlationId,omitempty"`
	Cseq             *string `json:"cseq,omitempty"`
	Date             *string `json:"date,omitempty"`
	Dbnode           *string `json:"dbnode,omitempty"`
	DestinationAlias *string `json:"destinationAlias,omitempty"`
	DestinationIp    *string `json:"destinationIp,omitempty"`
	DestinationPort  *string `json:"destinationPort,omitempty"`
	Diversion        *string `json:"diversion,omitempty"`
	Family           *string `json:"family,omitempty"`
	FromDomain       *string `json:"fromDomain,omitempty"`
	FromTag          *string `json:"fromTag,omitempty"`
	FromUser         *string `json:"fromUser,omitempty"`
	Id               *string `json:"id,omitempty"`
	Method           *string `json:"method,omitempty"`
	MicroTs          *string `json:"microTs,omitempty"`
	MilliTs          *string `json:"milliTs,omitempty"`
	Msg              *string `json:"msg,omitempty"`
	Name             *string `json:"name,omitempty"`
	Node             *string `json:"node,omitempty"`
	OriginatorIp     *string `json:"originatorIp,omitempty"`
	OriginatorPort   *string `json:"originatorPort,omitempty"`
	ParticipantId    *string `json:"participantId,omitempty"`
	PidUser          *string `json:"pidUser,omitempty"`
	Proto            *string `json:"proto,omitempty"`
	Reason           *string `json:"reason,omitempty"`
	ReplyReason      *string `json:"replyReason,omitempty"`
	RtpStat          *string `json:"rtpStat,omitempty"`
	Ruri             *string `json:"ruri,omitempty"`
	RuriDomain       *string `json:"ruriDomain,omitempty"`
	RuriUser         *string `json:"ruriUser,omitempty"`
	SelfUri          *string `json:"selfUri,omitempty"`
	SourceAlias      *string `json:"sourceAlias,omitempty"`
	SourceIp         *string `json:"sourceIp,omitempty"`
	SourcePort       *string `json:"sourcePort,omitempty"`
	ToDomain         *string `json:"toDomain,omitempty"`
	ToTag            *string `json:"toTag,omitempty"`
	ToUser           *string `json:"toUser,omitempty"`
	Trans            *string `json:"trans,omitempty"`
	Type             *string `json:"type,omitempty"`
	UserAgent        *string `json:"userAgent,omitempty"`
	Via1             *string `json:"via1,omitempty"`
	Via1Branch       *string `json:"via1Branch,omitempty"`
}

type Image struct {
	ImageUri   *string `json:"imageUri,omitempty"`
	Resolution *string `json:"resolution,omitempty"`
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

type MediaRegions struct {
	AwsCoreRegions      []string `json:"awsCoreRegions,omitempty"`
	AwsHomeRegion       *string  `json:"awsHomeRegion,omitempty"`
	AwsSatelliteRegions []string `json:"awsSatelliteRegions,omitempty"`
}

type MediaSummary struct {
	ContactCenter *MediaSummaryDetail `json:"contactCenter,omitempty"`
	Enterprise    *MediaSummaryDetail `json:"enterprise,omitempty"`
}

type MediaSummaryDetail struct {
	Active *int `json:"active,omitempty"`
	Acw    *int `json:"acw,omitempty"`
}

type NumberRouting struct {
	ActiveOrganizationId  *string  `json:"activeOrganizationId,omitempty"`
	CarrierCode           *string  `json:"carrierCode,omitempty"`
	LinkedOrganizationIds []string `json:"linkedOrganizationIds,omitempty"`
	NumberId              *string  `json:"numberId,omitempty"`
	OwnerOrganizationId   *string  `json:"ownerOrganizationId,omitempty"`
	PendingOrganizationId *string  `json:"pendingOrganizationId,omitempty"`
	Region                *string  `json:"region,omitempty"`
	Status                *string  `json:"status,omitempty"`
}

type NumberRoutingListing struct {
	Entities    []*NumberRouting `json:"entities,omitempty"`
	NextUri     *string          `json:"nextUri,omitempty"`
	PreviousUri *string          `json:"previousUri,omitempty"`
	SelfUri     *string          `json:"selfUri,omitempty"`
}

type NumberRoutingRequest struct {
	NumberId       *string `json:"numberId,omitempty"`
	OrganizationId *string `json:"organizationId,omitempty"`
	TargetRegion   *string `json:"targetRegion,omitempty"`
}

type NumberRoutingResetOrganizationRequest struct {
	ResetOrganizationId string `json:"resetOrganizationId"`
}

type OAuthLastTokenIssued struct {
	DateIssued *string `json:"dateIssued,omitempty"`
}

type Operation struct {
	ActionName         *string           `json:"actionName,omitempty"`
	ActionStatus       *string           `json:"actionStatus,omitempty"`
	Client             *DomainEntityRef  `json:"client,omitempty"`
	Complete           *bool             `json:"complete,omitempty"`
	ErrorCode          *string           `json:"errorCode,omitempty"`
	ErrorDetails       []*Detail         `json:"errorDetails,omitempty"`
	ErrorMessage       *string           `json:"errorMessage,omitempty"`
	ErrorMessageParams map[string]string `json:"errorMessageParams,omitempty"`
	Id                 *string           `json:"id,omitempty"`
	User               *User             `json:"user,omitempty"`
}

type OrganizationCallMetrics struct {
	AutoScaleInProgress          string  `json:"autoScaleInProgress"`
	AutoScalingTriggerPercentage float64 `json:"autoScalingTriggerPercentage"`
	ConcurrentCallCount          int     `json:"concurrentCallCount"`
	ConcurrentCallSessionCount   int     `json:"concurrentCallSessionCount"`
	CpuIntensity                 string  `json:"cpuIntensity"`
	MaxCallCapacity              int     `json:"maxCallCapacity"`
	MaxCallSessionCapacity       int     `json:"maxCallSessionCapacity"`
	MemoryIntensity              string  `json:"memoryIntensity"`
	Usage                        float64 `json:"usage"`
}

type OrganizationLink struct {
	SourceOrganizationId string  `json:"sourceOrganizationId"`
	SourceRegion         string  `json:"sourceRegion"`
	Status               *string `json:"status,omitempty"`
	TargetOrganizationId string  `json:"targetOrganizationId"`
	TargetRegion         string  `json:"targetRegion"`
}

type OrganizationLinkApprovalRequest struct {
	Approval bool `json:"approval"`
}

type OrganizationLinkResponse struct {
	SourceOrganizationId *string `json:"sourceOrganizationId,omitempty"`
	SourceRegion         *string `json:"sourceRegion,omitempty"`
	Status               *string `json:"status,omitempty"`
	TargetName           *string `json:"targetName,omitempty"`
	TargetOrganizationId *string `json:"targetOrganizationId,omitempty"`
	TargetRegion         *string `json:"targetRegion,omitempty"`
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

type OwnedCallerId struct {
	CustomNumber string                        `json:"customNumber"`
	Owner        *CallerIdOwnerDomainEntityRef `json:"owner"`
}

type OwnedCallerIdPagedEntityListing struct {
	Entities   []*OwnedCallerId `json:"entities,omitempty"`
	PageCount  *int             `json:"pageCount,omitempty"`
	PageNumber *int             `json:"pageNumber,omitempty"`
	PageSize   *int             `json:"pageSize,omitempty"`
	Total      *int64           `json:"total,omitempty"`
}

type Prefix struct {
	Action      *string `json:"action,omitempty"`
	CountryCode string  `json:"countryCode"`
	Number      *string `json:"number,omitempty"`
	Type        *string `json:"type,omitempty"`
}

type PrefixListing struct {
	Entities    []*PrefixListingItem `json:"entities,omitempty"`
	NextUri     *string              `json:"nextUri,omitempty"`
	PreviousUri *string              `json:"previousUri,omitempty"`
	SelfUri     *string              `json:"selfUri,omitempty"`
}

type PrefixListingItem struct {
	CountryCode *string `json:"countryCode,omitempty"`
	Number      *string `json:"number,omitempty"`
	Type        *string `json:"type,omitempty"`
}

type PresenceDefinition struct {
	Id             *string `json:"id,omitempty"`
	SelfUri        *string `json:"selfUri,omitempty"`
	SystemPresence *string `json:"systemPresence,omitempty"`
}

type Prompt struct {
	CurrentOperation *Operation                 `json:"currentOperation,omitempty"`
	Description      *string                    `json:"description,omitempty"`
	Division         *WritableStarrableDivision `json:"division,omitempty"`
	Id               *string                    `json:"id,omitempty"`
	Name             string                     `json:"name"`
	Resources        []*PromptAsset             `json:"resources,omitempty"`
	SelfUri          *string                    `json:"selfUri,omitempty"`
}

type PromptAsset struct {
	AudioFormat     *AudioFormat        `json:"audioFormat,omitempty"`
	DurationSeconds *float64            `json:"durationSeconds,omitempty"`
	Id              *string             `json:"id,omitempty"`
	Language        *string             `json:"language,omitempty"`
	LanguageDefault *bool               `json:"languageDefault,omitempty"`
	MediaUri        *string             `json:"mediaUri,omitempty"`
	Name            *string             `json:"name,omitempty"`
	PromptId        *string             `json:"promptId,omitempty"`
	SelfUri         *string             `json:"selfUri,omitempty"`
	Tags            map[string][]string `json:"tags,omitempty"`
	Text            *string             `json:"text,omitempty"`
	TtsString       *string             `json:"ttsString,omitempty"`
	UploadStatus    *string             `json:"uploadStatus,omitempty"`
	UploadUri       *string             `json:"uploadUri,omitempty"`
}

type RegionResponse struct {
	RegionName *string `json:"regionName,omitempty"`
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

type SIPSearchPublicRequest struct {
	CallId         *string `json:"callId,omitempty"`
	ConversationId *string `json:"conversationId,omitempty"`
	DateEnd        string  `json:"dateEnd"`
	DateStart      string  `json:"dateStart"`
	FromUser       *string `json:"fromUser,omitempty"`
	Id             *string `json:"id,omitempty"`
	Name           *string `json:"name,omitempty"`
	ParticipantId  *string `json:"participantId,omitempty"`
	SelfUri        *string `json:"selfUri,omitempty"`
	ToUser         *string `json:"toUser,omitempty"`
}

type SearchSort struct {
	SortBy    *string `json:"sortBy,omitempty"`
	SortOrder *string `json:"sortOrder,omitempty"`
}

type SelfAgentGreeting struct {
	Id                            *string `json:"id,omitempty"`
	InboundPrompt                 *Prompt `json:"inboundPrompt,omitempty"`
	InboundPromptDefaultLanguage  *string `json:"inboundPromptDefaultLanguage,omitempty"`
	OutboundPrompt                *Prompt `json:"outboundPrompt,omitempty"`
	OutboundPromptDefaultLanguage *string `json:"outboundPromptDefaultLanguage,omitempty"`
	SelfUri                       *string `json:"selfUri,omitempty"`
}

type SignedUrlResponse struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
	Url     *string `json:"url,omitempty"`
}

type SipDownloadResponse struct {
	DocumentId *string `json:"documentId,omitempty"`
	DownloadId *string `json:"downloadId,omitempty"`
}

type SipSearchResult struct {
	Auth    *string        `json:"auth,omitempty"`
	Count   *int           `json:"count,omitempty"`
	Data    []*HomerRecord `json:"data,omitempty"`
	Id      *string        `json:"id,omitempty"`
	Message *string        `json:"message,omitempty"`
	SelfUri *string        `json:"selfUri,omitempty"`
	Sid     *string        `json:"sid,omitempty"`
	Status  *int           `json:"status,omitempty"`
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

type TelephonySettings struct {
	BlockCallerIdAccessCode      *string `json:"blockCallerIdAccessCode,omitempty"`
	PersistentConnectionRequired *bool   `json:"persistentConnectionRequired,omitempty"`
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
