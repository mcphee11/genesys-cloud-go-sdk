package responsemanagement

type AddressableEntityRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type AppleInvitation struct {
	BusinessName      string `json:"businessName,omitempty"`
	Locale            string `json:"locale,omitempty"`
	TemplateType      string `json:"templateType,omitempty"`
	TranscriptMessage string `json:"transcriptMessage,omitempty"`
}

type Biography struct {
	Biography string       `json:"biography,omitempty"`
	Education []*Education `json:"education,omitempty"`
	Hobbies   []string     `json:"hobbies,omitempty"`
	Interests []string     `json:"interests,omitempty"`
	Spouse    string       `json:"spouse,omitempty"`
}

type Button struct {
	Content     string `json:"content,omitempty"`
	ContentText string `json:"contentText,omitempty"`
	Payload     string `json:"payload,omitempty"`
	Type        string `json:"type,omitempty"`
}

type CardBodyText struct {
	Content     string `json:"content,omitempty"`
	ContentType string `json:"contentType,omitempty"`
}

type Carousel struct {
	Cards []*CarouselCard `json:"cards,omitempty"`
}

type CarouselCard struct {
	Buttons      []*Button      `json:"buttons,omitempty"`
	CardBodyText *CardBodyText  `json:"cardBodyText,omitempty"`
	Header       *MessageHeader `json:"header,omitempty"`
}

type Chat struct {
	JabberId string `json:"jabberId,omitempty"`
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

type CreateResponseAssetRequest struct {
	ContentMd5 string `json:"contentMd5,omitempty"`
	DivisionId string `json:"divisionId,omitempty"`
	Name       string `json:"name,omitempty"`
}

type CreateResponseAssetResponse struct {
	Headers map[string]any `json:"headers,omitempty"`
	Id      string         `json:"id,omitempty"`
	Url     string         `json:"url,omitempty"`
}

type Division struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type DomainEntityListingResponseDivisionView struct {
	Entities    []*ResponseDivisionView `json:"entities,omitempty"`
	FirstUri    string                  `json:"firstUri,omitempty"`
	LastUri     string                  `json:"lastUri,omitempty"`
	NextUri     string                  `json:"nextUri,omitempty"`
	PageCount   int                     `json:"pageCount,omitempty"`
	PageNumber  int                     `json:"pageNumber,omitempty"`
	PageSize    int                     `json:"pageSize,omitempty"`
	PreviousUri string                  `json:"previousUri,omitempty"`
	SelfUri     string                  `json:"selfUri,omitempty"`
	Total       int64                   `json:"total,omitempty"`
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

type FooterTemplate struct {
	ApplicableResources []string `json:"applicableResources,omitempty"`
	Type                string   `json:"type,omitempty"`
}

type Form struct {
	FormDescription string            `json:"formDescription,omitempty"`
	FormPages       []*FormPage       `json:"formPages,omitempty"`
	Introduction    *FormIntroduction `json:"introduction,omitempty"`
	ReceivedMessage *FormMessage      `json:"receivedMessage,omitempty"`
	ReplyMessage    *FormMessage      `json:"replyMessage,omitempty"`
	ShowSummary     bool              `json:"showSummary,omitempty"`
}

type FormDatePicker struct {
	DateDisplayFormat string `json:"dateDisplayFormat,omitempty"`
	Id                string `json:"id,omitempty"`
	Subtitle          string `json:"subtitle,omitempty"`
	Title             string `json:"title,omitempty"`
}

type FormIntroduction struct {
	ButtonText string `json:"buttonText,omitempty"`
	ImageUrl   string `json:"imageUrl,omitempty"`
	Subtitle   string `json:"subtitle,omitempty"`
	Title      string `json:"title,omitempty"`
}

type FormListPicker struct {
	Id       string                   `json:"id,omitempty"`
	Sections []*FormListPickerSection `json:"sections,omitempty"`
}

type FormListPickerItem struct {
	Id       string `json:"id,omitempty"`
	ImageUrl string `json:"imageUrl,omitempty"`
	Title    string `json:"title,omitempty"`
}

type FormListPickerSection struct {
	Items             []*FormListPickerItem `json:"items,omitempty"`
	MultipleSelection bool                  `json:"multipleSelection,omitempty"`
	Title             string                `json:"title,omitempty"`
}

type FormMessage struct {
	ImageUrl string `json:"imageUrl,omitempty"`
	Subtitle string `json:"subtitle,omitempty"`
	Title    string `json:"title,omitempty"`
}

type FormPage struct {
	PageComponents []*FormPageComponent `json:"pageComponents,omitempty"`
	Subtitle       string               `json:"subtitle,omitempty"`
	Title          string               `json:"title,omitempty"`
}

type FormPageComponent struct {
	DatePicker        *FormDatePicker `json:"datePicker,omitempty"`
	FormComponentType string          `json:"formComponentType,omitempty"`
	Input             *Input          `json:"input,omitempty"`
	ListPicker        *FormListPicker `json:"listPicker,omitempty"`
	WheelPicker       *WheelPicker    `json:"wheelPicker,omitempty"`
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

type Input struct {
	AutoCompleteType string `json:"autoCompleteType,omitempty"`
	Id               string `json:"id,omitempty"`
	IsMultipleLine   bool   `json:"isMultipleLine,omitempty"`
	IsRequired       bool   `json:"isRequired,omitempty"`
	KeyboardType     string `json:"keyboardType,omitempty"`
	PlaceholderText  string `json:"placeholderText,omitempty"`
	Subtitle         string `json:"subtitle,omitempty"`
	Title            string `json:"title,omitempty"`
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

type Library struct {
	CreatedBy    *User             `json:"createdBy,omitempty"`
	DateCreated  string            `json:"dateCreated,omitempty"`
	Division     *WritableDivision `json:"division,omitempty"`
	Id           string            `json:"id,omitempty"`
	Name         string            `json:"name,omitempty"`
	ResponseType string            `json:"responseType,omitempty"`
	SelfUri      string            `json:"selfUri,omitempty"`
	Version      int               `json:"version,omitempty"`
}

type LibraryBatchRequest struct {
	LibraryIds []string `json:"libraryIds,omitempty"`
}

type LibraryDivisionView struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type LibraryDivisionViewEntityListing struct {
	Entities    []*LibraryDivisionView `json:"entities,omitempty"`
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

type LibraryEntityListing struct {
	Entities    []*Library `json:"entities,omitempty"`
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

type MessageFooter struct {
	Content string `json:"content,omitempty"`
	Type    string `json:"type,omitempty"`
}

type MessageHeader struct {
	Content string `json:"content,omitempty"`
	Type    string `json:"type,omitempty"`
}

type MessagingTemplate struct {
	WhatsApp *WhatsAppDefinition `json:"whatsApp,omitempty"`
}

type OAuthLastTokenIssued struct {
	DateIssued string `json:"dateIssued,omitempty"`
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

type QueryCriteriaGroup struct {
	And      []*QueryCriteriaItem `json:"and,omitempty"`
	Criteria *QueryCriteriaItem   `json:"criteria,omitempty"`
	Not      []*QueryCriteriaItem `json:"not,omitempty"`
	Or       []*QueryCriteriaItem `json:"or,omitempty"`
}

type QueryCriteriaItem struct {
	Key      string `json:"key,omitempty"`
	Operator string `json:"operator,omitempty"`
	Value    string `json:"value,omitempty"`
}

type QueryCriteriaQuery struct {
	Query []*QueryCriteriaGroup `json:"query,omitempty"`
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

type Response struct {
	AppleInvitation     *AppleInvitation          `json:"appleInvitation,omitempty"`
	Assets              []*RmsAssetAddressableRef `json:"assets,omitempty"`
	CreatedBy           *User                     `json:"createdBy,omitempty"`
	DateCreated         string                    `json:"dateCreated,omitempty"`
	Footer              *FooterTemplate           `json:"footer,omitempty"`
	Form                *Form                     `json:"form,omitempty"`
	Id                  string                    `json:"id,omitempty"`
	InteractionType     string                    `json:"interactionType,omitempty"`
	Libraries           []*DomainEntityRef        `json:"libraries,omitempty"`
	MessagingTemplate   *MessagingTemplate        `json:"messagingTemplate,omitempty"`
	Name                string                    `json:"name,omitempty"`
	ResponseType        string                    `json:"responseType,omitempty"`
	SelfUri             string                    `json:"selfUri,omitempty"`
	Substitutions       []*ResponseSubstitution   `json:"substitutions,omitempty"`
	SubstitutionsSchema *JsonSchemaDocument       `json:"substitutionsSchema,omitempty"`
	Texts               []*ResponseText           `json:"texts,omitempty"`
	Version             int                       `json:"version,omitempty"`
}

type ResponseAsset struct {
	ContentLength   int64              `json:"contentLength,omitempty"`
	ContentLocation string             `json:"contentLocation,omitempty"`
	ContentType     string             `json:"contentType,omitempty"`
	CreatedBy       *DomainEntityRef   `json:"createdBy,omitempty"`
	DateCreated     string             `json:"dateCreated,omitempty"`
	DateModified    string             `json:"dateModified,omitempty"`
	Division        *Division          `json:"division,omitempty"`
	Id              string             `json:"id,omitempty"`
	ModifiedBy      *DomainEntityRef   `json:"modifiedBy,omitempty"`
	Name            string             `json:"name,omitempty"`
	Responses       []*DomainEntityRef `json:"responses,omitempty"`
	SelfUri         string             `json:"selfUri,omitempty"`
}

type ResponseAssetBulkRequest struct {
	AssetIds  []string `json:"assetIds,omitempty"`
	SortBy    string   `json:"sortBy,omitempty"`
	SortOrder string   `json:"sortOrder,omitempty"`
}

type ResponseAssetEntityListing struct {
	Entities []*ResponseAsset `json:"entities,omitempty"`
	NotFound []string         `json:"notFound,omitempty"`
}

type ResponseAssetFilter struct {
	EndValue   string   `json:"endValue,omitempty"`
	Fields     []string `json:"fields,omitempty"`
	StartValue string   `json:"startValue,omitempty"`
	Type       string   `json:"type,omitempty"`
	Value      string   `json:"value,omitempty"`
	Values     []string `json:"values,omitempty"`
}

type ResponseAssetRequest struct {
	DivisionId string `json:"divisionId,omitempty"`
	Name       string `json:"name,omitempty"`
}

type ResponseAssetSearchRequest struct {
	PageNumber int                    `json:"pageNumber,omitempty"`
	PageSize   int                    `json:"pageSize,omitempty"`
	Query      []*ResponseAssetFilter `json:"query,omitempty"`
	SortBy     string                 `json:"sortBy,omitempty"`
	SortOrder  string                 `json:"sortOrder,omitempty"`
}

type ResponseAssetSearchResults struct {
	PageCount  int              `json:"pageCount,omitempty"`
	PageNumber int              `json:"pageNumber,omitempty"`
	PageSize   int              `json:"pageSize,omitempty"`
	Results    []*ResponseAsset `json:"results,omitempty"`
	Total      int64            `json:"total,omitempty"`
}

type ResponseAssetStatus struct {
	ErrorCode    string `json:"errorCode,omitempty"`
	ErrorMessage string `json:"errorMessage,omitempty"`
	Id           string `json:"id,omitempty"`
	Status       string `json:"status,omitempty"`
}

type ResponseDivisionView struct {
	Form                *Form                   `json:"form,omitempty"`
	Id                  string                  `json:"id,omitempty"`
	Libraries           []*LibraryDivisionView  `json:"libraries,omitempty"`
	MessagingTemplate   *MessagingTemplate      `json:"messagingTemplate,omitempty"`
	Name                string                  `json:"name,omitempty"`
	ResponseType        string                  `json:"responseType,omitempty"`
	SelfUri             string                  `json:"selfUri,omitempty"`
	Substitutions       []*ResponseSubstitution `json:"substitutions,omitempty"`
	SubstitutionsSchema *JsonSchemaDocument     `json:"substitutionsSchema,omitempty"`
}

type ResponseDivisionViewQueryResults struct {
	Results *DomainEntityListingResponseDivisionView `json:"results,omitempty"`
}

type ResponseEntityList struct {
	Entities    []*Response `json:"entities,omitempty"`
	FirstUri    string      `json:"firstUri,omitempty"`
	LastUri     string      `json:"lastUri,omitempty"`
	NextUri     string      `json:"nextUri,omitempty"`
	PageCount   int         `json:"pageCount,omitempty"`
	PageNumber  int         `json:"pageNumber,omitempty"`
	PageSize    int         `json:"pageSize,omitempty"`
	PreviousUri string      `json:"previousUri,omitempty"`
	SelfUri     string      `json:"selfUri,omitempty"`
	Total       int64       `json:"total,omitempty"`
}

type ResponseEntityListing struct {
	Entities    []*Response `json:"entities,omitempty"`
	FirstUri    string      `json:"firstUri,omitempty"`
	LastUri     string      `json:"lastUri,omitempty"`
	NextUri     string      `json:"nextUri,omitempty"`
	PageCount   int         `json:"pageCount,omitempty"`
	PageNumber  int         `json:"pageNumber,omitempty"`
	PageSize    int         `json:"pageSize,omitempty"`
	PreviousUri string      `json:"previousUri,omitempty"`
	SelfUri     string      `json:"selfUri,omitempty"`
	Total       int64       `json:"total,omitempty"`
}

type ResponseFilter struct {
	Name     string   `json:"name,omitempty"`
	Operator string   `json:"operator,omitempty"`
	Values   []string `json:"values,omitempty"`
}

type ResponseQueryRequest struct {
	Filters     []*ResponseFilter `json:"filters,omitempty"`
	PageNumber  int               `json:"pageNumber,omitempty"`
	PageSize    int               `json:"pageSize,omitempty"`
	QueryPhrase string            `json:"queryPhrase,omitempty"`
}

type ResponseQueryResults struct {
	Results *ResponseEntityList `json:"results,omitempty"`
}

type ResponseSubstitution struct {
	DefaultValue string `json:"defaultValue,omitempty"`
	Description  string `json:"description,omitempty"`
	Id           string `json:"id,omitempty"`
}

type ResponseText struct {
	Content     string `json:"content,omitempty"`
	ContentType string `json:"contentType,omitempty"`
	Type        string `json:"type,omitempty"`
}

type RmsAssetAddressableRef struct {
	AssetUsage      string `json:"assetUsage,omitempty"`
	ContentLocation string `json:"contentLocation,omitempty"`
	Id              string `json:"id,omitempty"`
	SelfUri         string `json:"selfUri,omitempty"`
}

type RoutingStatus struct {
	StartTime string `json:"startTime,omitempty"`
	Status    string `json:"status,omitempty"`
	UserId    string `json:"userId,omitempty"`
}

type StatusInfo struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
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

type WhatsAppDefinition struct {
	Buttons        []*Button      `json:"buttons,omitempty"`
	Carousel       *Carousel      `json:"carousel,omitempty"`
	Category       string         `json:"category,omitempty"`
	Header         *MessageHeader `json:"header,omitempty"`
	IntegrationId  string         `json:"integrationId,omitempty"`
	Language       string         `json:"language,omitempty"`
	MessageFooter  *MessageFooter `json:"messageFooter,omitempty"`
	Name           string         `json:"name,omitempty"`
	Namespace      string         `json:"namespace,omitempty"`
	StatusInfo     *StatusInfo    `json:"statusInfo,omitempty"`
	TemplateStatus string         `json:"templateStatus,omitempty"`
}

type WheelPicker struct {
	Id    string             `json:"id,omitempty"`
	Items []*WheelPickerItem `json:"items,omitempty"`
}

type WheelPickerItem struct {
	Id    string `json:"id,omitempty"`
	Title string `json:"title,omitempty"`
	Value string `json:"value,omitempty"`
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
