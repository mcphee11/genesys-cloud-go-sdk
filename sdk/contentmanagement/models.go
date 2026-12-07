package contentmanagement

type AddressableEntityRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type Attribute struct {
	CreatedBy    *DomainEntityRef `json:"createdBy,omitempty"`
	DateCreated  string           `json:"dateCreated,omitempty"`
	DateModified string           `json:"dateModified,omitempty"`
	Description  string           `json:"description,omitempty"`
	Id           string           `json:"id,omitempty"`
	ModifiedBy   *DomainEntityRef `json:"modifiedBy,omitempty"`
	Name         string           `json:"name,omitempty"`
	SelfUri      string           `json:"selfUri,omitempty"`
	Version      int              `json:"version,omitempty"`
}

type AttributeFilterItem struct {
	Id       string   `json:"id,omitempty"`
	Operator string   `json:"operator,omitempty"`
	Values   []string `json:"values,omitempty"`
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

type CommandStatus struct {
	CommandType string    `json:"commandType,omitempty"`
	Document    *Document `json:"document,omitempty"`
	Expiration  string    `json:"expiration,omitempty"`
	Id          string    `json:"id,omitempty"`
	Name        string    `json:"name,omitempty"`
	SelfUri     string    `json:"selfUri,omitempty"`
	StatusCode  string    `json:"statusCode,omitempty"`
	UserId      string    `json:"userId,omitempty"`
}

type CommandStatusEntityListing struct {
	Entities    []*CommandStatus `json:"entities,omitempty"`
	FirstUri    string           `json:"firstUri,omitempty"`
	LastUri     string           `json:"lastUri,omitempty"`
	NextUri     string           `json:"nextUri,omitempty"`
	PageCount   int              `json:"pageCount,omitempty"`
	PageNumber  int              `json:"pageNumber,omitempty"`
	PageSize    int              `json:"pageSize,omitempty"`
	PreviousUri string           `json:"previousUri,omitempty"`
	SelfUri     string           `json:"selfUri,omitempty"`
	Total       int64            `json:"total,omitempty"`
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

type ContentFilterItem struct {
	Name     string   `json:"name,omitempty"`
	Operator string   `json:"operator,omitempty"`
	Type     string   `json:"type,omitempty"`
	Values   []string `json:"values,omitempty"`
}

type CreateShareRequest struct {
	Member           *SharedEntity               `json:"member,omitempty"`
	MemberType       string                      `json:"memberType,omitempty"`
	Members          []*CreateShareRequestMember `json:"members,omitempty"`
	SharedEntity     *SharedEntity               `json:"sharedEntity,omitempty"`
	SharedEntityType string                      `json:"sharedEntityType,omitempty"`
}

type CreateShareRequestMember struct {
	Member     *MemberEntity `json:"member,omitempty"`
	MemberType string        `json:"memberType,omitempty"`
}

type CreateShareResponse struct {
	Failed           []*Share         `json:"failed,omitempty"`
	Id               string           `json:"id,omitempty"`
	Member           *DomainEntityRef `json:"member,omitempty"`
	MemberType       string           `json:"memberType,omitempty"`
	Name             string           `json:"name,omitempty"`
	SelfUri          string           `json:"selfUri,omitempty"`
	SharedBy         *DomainEntityRef `json:"sharedBy,omitempty"`
	SharedEntity     *DomainEntityRef `json:"sharedEntity,omitempty"`
	SharedEntityType string           `json:"sharedEntityType,omitempty"`
	Succeeded        []*Share         `json:"succeeded,omitempty"`
	Workspace        *DomainEntityRef `json:"workspace,omitempty"`
}

type Division struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type Document struct {
	Acl                  []string             `json:"acl,omitempty"`
	Attributes           []*DocumentAttribute `json:"attributes,omitempty"`
	CallerAddress        string               `json:"callerAddress,omitempty"`
	ChangeNumber         int                  `json:"changeNumber,omitempty"`
	ContentLength        int64                `json:"contentLength,omitempty"`
	ContentType          string               `json:"contentType,omitempty"`
	ContentUri           string               `json:"contentUri,omitempty"`
	CreatedBy            *DomainEntityRef     `json:"createdBy,omitempty"`
	DateCreated          string               `json:"dateCreated,omitempty"`
	DateModified         string               `json:"dateModified,omitempty"`
	DateUploaded         string               `json:"dateUploaded,omitempty"`
	DownloadSharingUri   string               `json:"downloadSharingUri,omitempty"`
	Filename             string               `json:"filename,omitempty"`
	Id                   string               `json:"id,omitempty"`
	LockInfo             *LockInfo            `json:"lockInfo,omitempty"`
	Name                 string               `json:"name,omitempty"`
	PageCount            int64                `json:"pageCount,omitempty"`
	Read                 bool                 `json:"read,omitempty"`
	ReceiverAddress      string               `json:"receiverAddress,omitempty"`
	SelfUri              string               `json:"selfUri,omitempty"`
	SharingStatus        string               `json:"sharingStatus,omitempty"`
	SharingUri           string               `json:"sharingUri,omitempty"`
	SystemType           string               `json:"systemType,omitempty"`
	TagValues            []*TagValue          `json:"tagValues,omitempty"`
	Tags                 []string             `json:"tags,omitempty"`
	Thumbnails           []*DocumentThumbnail `json:"thumbnails,omitempty"`
	UploadDestinationUri string               `json:"uploadDestinationUri,omitempty"`
	UploadMethod         string               `json:"uploadMethod,omitempty"`
	UploadStatus         *DomainEntityRef     `json:"uploadStatus,omitempty"`
	UploadedBy           *DomainEntityRef     `json:"uploadedBy,omitempty"`
	Workspace            *DomainEntityRef     `json:"workspace,omitempty"`
}

type DocumentAttribute struct {
	Attribute *Attribute `json:"attribute,omitempty"`
	Values    []string   `json:"values,omitempty"`
}

type DocumentEntityListing struct {
	Entities    []*Document `json:"entities,omitempty"`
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

type DocumentThumbnail struct {
	Height     int    `json:"height,omitempty"`
	ImageUri   string `json:"imageUri,omitempty"`
	Resolution string `json:"resolution,omitempty"`
	Width      int    `json:"width,omitempty"`
}

type DocumentUpdate struct {
	AddTagIds        []string             `json:"addTagIds,omitempty"`
	AddTags          []string             `json:"addTags,omitempty"`
	ChangeNumber     int                  `json:"changeNumber,omitempty"`
	Name             string               `json:"name,omitempty"`
	Read             bool                 `json:"read,omitempty"`
	RemoveAttributes []string             `json:"removeAttributes,omitempty"`
	RemoveTagIds     []string             `json:"removeTagIds,omitempty"`
	RemoveTags       []string             `json:"removeTags,omitempty"`
	UpdateAttributes []*DocumentAttribute `json:"updateAttributes,omitempty"`
}

type DocumentUpload struct {
	Name      string           `json:"name,omitempty"`
	TagIds    []string         `json:"tagIds,omitempty"`
	Tags      []string         `json:"tags,omitempty"`
	Workspace *DomainEntityRef `json:"workspace,omitempty"`
}

type DomainEntity struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type DomainEntityListingQueryResult struct {
	Entities    []*QueryResult `json:"entities,omitempty"`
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

type DomainEntityRef struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type DomainRole struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

type DownloadResponse struct {
	ContentLocationUri string               `json:"contentLocationUri,omitempty"`
	Id                 string               `json:"id,omitempty"`
	ImageUri           string               `json:"imageUri,omitempty"`
	ResultUri          string               `json:"resultUri,omitempty"`
	SelfUri            string               `json:"selfUri,omitempty"`
	State              string               `json:"state,omitempty"`
	Thumbnails         []*DocumentThumbnail `json:"thumbnails,omitempty"`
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

type FacetEntry struct {
	Attribute  *TermAttribute   `json:"attribute,omitempty"`
	Missing    int64            `json:"missing,omitempty"`
	Other      int64            `json:"other,omitempty"`
	Statistics *FacetStatistics `json:"statistics,omitempty"`
	TermCount  int              `json:"termCount,omitempty"`
	TermType   string           `json:"termType,omitempty"`
	Terms      []*FacetTerm     `json:"terms,omitempty"`
	Total      int64            `json:"total,omitempty"`
}

type FacetKeyAttribute struct {
	Count int    `json:"count,omitempty"`
	Id    string `json:"id,omitempty"`
	Name  string `json:"name,omitempty"`
}

type FacetStatistics struct {
	Count        int64   `json:"count,omitempty"`
	DateMax      string  `json:"dateMax,omitempty"`
	DateMin      string  `json:"dateMin,omitempty"`
	Max          float64 `json:"max,omitempty"`
	Mean         float64 `json:"mean,omitempty"`
	Min          float64 `json:"min,omitempty"`
	StdDeviation float64 `json:"stdDeviation,omitempty"`
}

type FacetTerm struct {
	Count int64  `json:"count,omitempty"`
	Id    string `json:"id,omitempty"`
	Key   int64  `json:"key,omitempty"`
	Name  string `json:"name,omitempty"`
	Term  string `json:"term,omitempty"`
	Time  string `json:"time,omitempty"`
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

type LockInfo struct {
	Action      string           `json:"action,omitempty"`
	DateCreated string           `json:"dateCreated,omitempty"`
	DateExpires string           `json:"dateExpires,omitempty"`
	LockedBy    *DomainEntityRef `json:"lockedBy,omitempty"`
}

type MediaSummary struct {
	ContactCenter *MediaSummaryDetail `json:"contactCenter,omitempty"`
	Enterprise    *MediaSummaryDetail `json:"enterprise,omitempty"`
}

type MediaSummaryDetail struct {
	Active int `json:"active,omitempty"`
	Acw    int `json:"acw,omitempty"`
}

type MemberEntity struct {
	Id string `json:"id,omitempty"`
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

type QueryFacetInfo struct {
	Attributes []*FacetKeyAttribute `json:"attributes,omitempty"`
	Facets     []*FacetEntry        `json:"facets,omitempty"`
}

type QueryRequest struct {
	AttributeFilters  []*AttributeFilterItem `json:"attributeFilters,omitempty"`
	FacetNameRequests []string               `json:"facetNameRequests,omitempty"`
	Filters           []*ContentFilterItem   `json:"filters,omitempty"`
	IncludeShares     bool                   `json:"includeShares,omitempty"`
	PageNumber        int                    `json:"pageNumber,omitempty"`
	PageSize          int                    `json:"pageSize,omitempty"`
	QueryPhrase       string                 `json:"queryPhrase,omitempty"`
	Sort              []*SortItem            `json:"sort,omitempty"`
}

type QueryResult struct {
	Body    *DomainEntity `json:"body,omitempty"`
	Id      string        `json:"id,omitempty"`
	Name    string        `json:"name,omitempty"`
	SelfUri string        `json:"selfUri,omitempty"`
}

type QueryResults struct {
	FacetInfo *QueryFacetInfo                 `json:"facetInfo,omitempty"`
	Results   *DomainEntityListingQueryResult `json:"results,omitempty"`
}

type ReplaceRequest struct {
	AuthToken    string `json:"authToken,omitempty"`
	ChangeNumber int    `json:"changeNumber,omitempty"`
	Name         string `json:"name,omitempty"`
}

type ReplaceResponse struct {
	ChangeNumber         int              `json:"changeNumber,omitempty"`
	Id                   string           `json:"id,omitempty"`
	Name                 string           `json:"name,omitempty"`
	UploadDestinationUri string           `json:"uploadDestinationUri,omitempty"`
	UploadMethod         string           `json:"uploadMethod,omitempty"`
	UploadStatus         *DomainEntityRef `json:"uploadStatus,omitempty"`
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

type RoutingStatus struct {
	StartTime string `json:"startTime,omitempty"`
	Status    string `json:"status,omitempty"`
	UserId    string `json:"userId,omitempty"`
}

type SecurityProfile struct {
	Id          string   `json:"id,omitempty"`
	Name        string   `json:"name,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	SelfUri     string   `json:"selfUri,omitempty"`
}

type SecurityProfileEntityListing struct {
	Entities    []*SecurityProfile `json:"entities,omitempty"`
	FirstUri    string             `json:"firstUri,omitempty"`
	LastUri     string             `json:"lastUri,omitempty"`
	NextUri     string             `json:"nextUri,omitempty"`
	PageCount   int                `json:"pageCount,omitempty"`
	PageNumber  int                `json:"pageNumber,omitempty"`
	PageSize    int                `json:"pageSize,omitempty"`
	PreviousUri string             `json:"previousUri,omitempty"`
	SelfUri     string             `json:"selfUri,omitempty"`
	Total       int64              `json:"total,omitempty"`
}

type Share struct {
	Group            *Group           `json:"group,omitempty"`
	Id               string           `json:"id,omitempty"`
	Member           *DomainEntityRef `json:"member,omitempty"`
	MemberType       string           `json:"memberType,omitempty"`
	Name             string           `json:"name,omitempty"`
	SelfUri          string           `json:"selfUri,omitempty"`
	SharedBy         *DomainEntityRef `json:"sharedBy,omitempty"`
	SharedEntity     *DomainEntityRef `json:"sharedEntity,omitempty"`
	SharedEntityType string           `json:"sharedEntityType,omitempty"`
	User             *User            `json:"user,omitempty"`
	Workspace        *DomainEntityRef `json:"workspace,omitempty"`
}

type ShareEntityListing struct {
	Entities    []*Share `json:"entities,omitempty"`
	FirstUri    string   `json:"firstUri,omitempty"`
	LastUri     string   `json:"lastUri,omitempty"`
	NextUri     string   `json:"nextUri,omitempty"`
	PageCount   int      `json:"pageCount,omitempty"`
	PageNumber  int      `json:"pageNumber,omitempty"`
	PageSize    int      `json:"pageSize,omitempty"`
	PreviousUri string   `json:"previousUri,omitempty"`
	SelfUri     string   `json:"selfUri,omitempty"`
	Total       int64    `json:"total,omitempty"`
}

type SharedEntity struct {
	Id string `json:"id,omitempty"`
}

type SharedResponse struct {
	Document    *Document `json:"document,omitempty"`
	DownloadUri string    `json:"downloadUri,omitempty"`
	Id          string    `json:"id,omitempty"`
	Share       *Share    `json:"share,omitempty"`
	ViewUri     string    `json:"viewUri,omitempty"`
}

type SortItem struct {
	Ascending bool   `json:"ascending,omitempty"`
	Name      string `json:"name,omitempty"`
}

type TagQueryRequest struct {
	PageNumber int    `json:"pageNumber,omitempty"`
	PageSize   int    `json:"pageSize,omitempty"`
	Query      string `json:"query,omitempty"`
}

type TagValue struct {
	Acl     []string `json:"acl,omitempty"`
	Id      string   `json:"id,omitempty"`
	InUse   bool     `json:"inUse,omitempty"`
	Name    string   `json:"name,omitempty"`
	SelfUri string   `json:"selfUri,omitempty"`
}

type TagValueEntityListing struct {
	Entities    []*TagValue `json:"entities,omitempty"`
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

type TermAttribute struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
	Type string `json:"type,omitempty"`
}

type Usage struct {
	Types []*UsageItem `json:"types,omitempty"`
}

type UsageItem struct {
	TotalDocumentByteCount int64  `json:"totalDocumentByteCount,omitempty"`
	TotalDocumentCount     int64  `json:"totalDocumentCount,omitempty"`
	Type                   string `json:"type,omitempty"`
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

type Workspace struct {
	Acl                    []string          `json:"acl,omitempty"`
	Bucket                 string            `json:"bucket,omitempty"`
	DateCreated            string            `json:"dateCreated,omitempty"`
	DateModified           string            `json:"dateModified,omitempty"`
	Description            string            `json:"description,omitempty"`
	Id                     string            `json:"id,omitempty"`
	IsCurrentUserWorkspace bool              `json:"isCurrentUserWorkspace,omitempty"`
	Name                   string            `json:"name,omitempty"`
	SelfUri                string            `json:"selfUri,omitempty"`
	Summary                *WorkspaceSummary `json:"summary,omitempty"`
	Type                   string            `json:"type,omitempty"`
	User                   *DomainEntityRef  `json:"user,omitempty"`
}

type WorkspaceCreate struct {
	Bucket      string `json:"bucket,omitempty"`
	Description string `json:"description,omitempty"`
	Name        string `json:"name,omitempty"`
}

type WorkspaceEntityListing struct {
	Entities    []*Workspace `json:"entities,omitempty"`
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

type WorkspaceMember struct {
	Group           *Group           `json:"group,omitempty"`
	Id              string           `json:"id,omitempty"`
	Member          *DomainEntityRef `json:"member,omitempty"`
	MemberType      string           `json:"memberType,omitempty"`
	Name            string           `json:"name,omitempty"`
	SecurityProfile *SecurityProfile `json:"securityProfile,omitempty"`
	SelfUri         string           `json:"selfUri,omitempty"`
	User            *User            `json:"user,omitempty"`
	Workspace       *DomainEntityRef `json:"workspace,omitempty"`
}

type WorkspaceMemberEntityListing struct {
	Entities    []*WorkspaceMember `json:"entities,omitempty"`
	FirstUri    string             `json:"firstUri,omitempty"`
	LastUri     string             `json:"lastUri,omitempty"`
	NextUri     string             `json:"nextUri,omitempty"`
	PageCount   int                `json:"pageCount,omitempty"`
	PageNumber  int                `json:"pageNumber,omitempty"`
	PageSize    int                `json:"pageSize,omitempty"`
	PreviousUri string             `json:"previousUri,omitempty"`
	SelfUri     string             `json:"selfUri,omitempty"`
	Total       int64              `json:"total,omitempty"`
}

type WorkspaceSummary struct {
	TotalDocumentByteCount int64 `json:"totalDocumentByteCount,omitempty"`
	TotalDocumentCount     int64 `json:"totalDocumentCount,omitempty"`
}

type WritableDivision struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}
