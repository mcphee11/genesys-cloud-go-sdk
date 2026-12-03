package casemanagement

type Case struct {
	Caseplan        *CaseplanReference            `json:"caseplan,omitempty"`
	CreationStatus  string                        `json:"creationStatus,omitempty"`
	CustomerIntent  *CustomerIntentReference      `json:"customerIntent,omitempty"`
	DateClosed      string                        `json:"dateClosed,omitempty"`
	DateCreated     string                        `json:"dateCreated,omitempty"`
	DateDue         string                        `json:"dateDue,omitempty"`
	DateModified    string                        `json:"dateModified,omitempty"`
	DateStarted     string                        `json:"dateStarted,omitempty"`
	Description     string                        `json:"description,omitempty"`
	Division        *StarrableDivision            `json:"division,omitempty"`
	ExternalContact *CaseExternalContactReference `json:"externalContact,omitempty"`
	ExternalId      string                        `json:"externalId,omitempty"`
	FailureReason   *FailureReason                `json:"failureReason,omitempty"`
	Id              string                        `json:"id,omitempty"`
	ModifiedBy      *CaseUserReference            `json:"modifiedBy,omitempty"`
	Owner           *CaseUserReference            `json:"owner,omitempty"`
	Priority        string                        `json:"priority,omitempty"`
	Reference       string                        `json:"reference,omitempty"`
	SelfUri         string                        `json:"selfUri,omitempty"`
	Status          string                        `json:"status,omitempty"`
	Summary         string                        `json:"summary,omitempty"`
	TtlSeconds      int                           `json:"ttlSeconds,omitempty"`
	Version         int                           `json:"version,omitempty"`
}

type CaseAssociation struct {
	AssociationType string                 `json:"associationType,omitempty"`
	Case            *CaseReference         `json:"case,omitempty"`
	Conversation    *ConversationReference `json:"conversation,omitempty"`
	DateAssociated  string                 `json:"dateAssociated,omitempty"`
	Id              string                 `json:"id,omitempty"`
	Name            string                 `json:"name,omitempty"`
	SelfUri         string                 `json:"selfUri,omitempty"`
	Stage           *StageReference        `json:"stage,omitempty"`
	Step            *StepReference         `json:"step,omitempty"`
	Workitem        *WorkitemReference     `json:"workitem,omitempty"`
}

type CaseAssociationCreate struct {
	ConversationId string `json:"conversationId,omitempty"`
	WorkitemId     string `json:"workitemId,omitempty"`
}

type CaseAssociationListing struct {
	Entities []*CaseAssociation `json:"entities,omitempty"`
	NextUri  string             `json:"nextUri,omitempty"`
}

type CaseAssociationQuery struct {
	After          string `json:"after,omitempty"`
	ConversationId string `json:"conversationId,omitempty"`
	PageSize       int    `json:"pageSize,omitempty"`
	WorkitemId     string `json:"workitemId,omitempty"`
}

type CaseAssociationQueryEntityListing struct {
	After    string             `json:"after,omitempty"`
	Entities []*CaseAssociation `json:"entities,omitempty"`
}

type CaseCreate struct {
	CaseplanId        string    `json:"caseplanId,omitempty"`
	ConversationId    string    `json:"conversationId,omitempty"`
	Description       string    `json:"description,omitempty"`
	ExternalContactId string    `json:"externalContactId,omitempty"`
	ExternalId        string    `json:"externalId,omitempty"`
	Intake            []*Intake `json:"intake,omitempty"`
	OwnerId           string    `json:"ownerId,omitempty"`
	Summary           string    `json:"summary,omitempty"`
	TtlSeconds        int       `json:"ttlSeconds,omitempty"`
	WorkitemId        string    `json:"workitemId,omitempty"`
}

type CaseDateDueUpdate struct {
	DateDue string `json:"dateDue,omitempty"`
}

type CaseExternalContactReference struct {
	FirstName string `json:"firstName,omitempty"`
	Id        string `json:"id,omitempty"`
	LastName  string `json:"lastName,omitempty"`
	SelfUri   string `json:"selfUri,omitempty"`
}

type CaseListing struct {
	Entities []*Case `json:"entities,omitempty"`
	NextUri  string  `json:"nextUri,omitempty"`
}

type CaseOwnerUpdate struct {
	OwnerId string `json:"ownerId,omitempty"`
}

type CasePriorityUpdate struct {
	Priority string `json:"priority,omitempty"`
}

type CaseQueryJobCreate struct {
	Attributes   []string                   `json:"attributes,omitempty"`
	Expands      []string                   `json:"expands,omitempty"`
	FilterGroups []*CaseQueryJobFilterGroup `json:"filterGroups,omitempty"`
	Filters      []*CaseQueryJobFilter      `json:"filters,omitempty"`
	PageNumber   int                        `json:"pageNumber,omitempty"`
	PageSize     int                        `json:"pageSize,omitempty"`
	Sort         *CaseQueryJobSort          `json:"sort,omitempty"`
}

type CaseQueryJobError struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

type CaseQueryJobFilter struct {
	CaseSensitive bool     `json:"caseSensitive,omitempty"`
	Name          string   `json:"name,omitempty"`
	Operator      string   `json:"operator,omitempty"`
	Values        []string `json:"values,omitempty"`
}

type CaseQueryJobFilterGroup struct {
	Filters  []*CaseQueryJobFilter `json:"filters,omitempty"`
	Operator string                `json:"operator,omitempty"`
}

type CaseQueryJobResponse struct {
	DateFinished string             `json:"dateFinished,omitempty"`
	DateStarted  string             `json:"dateStarted,omitempty"`
	Error        *CaseQueryJobError `json:"error,omitempty"`
	Id           string             `json:"id,omitempty"`
	SelfUri      string             `json:"selfUri,omitempty"`
	State        string             `json:"state,omitempty"`
}

type CaseQueryJobResultsResponse struct {
	Entities   []*Case `json:"entities,omitempty"`
	PageCount  int     `json:"pageCount,omitempty"`
	PageNumber int     `json:"pageNumber,omitempty"`
	PageSize   int     `json:"pageSize,omitempty"`
	Total      int64   `json:"total,omitempty"`
}

type CaseQueryJobSort struct {
	Ascending bool   `json:"ascending,omitempty"`
	Name      string `json:"name,omitempty"`
}

type CaseReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type CaseSummaryUpdate struct {
	Summary string `json:"summary,omitempty"`
}

type CaseUserReference struct {
	Id       string        `json:"id,omitempty"`
	Images   []*Image      `json:"images,omitempty"`
	Name     string        `json:"name,omitempty"`
	Presence *UserPresence `json:"presence,omitempty"`
	SelfUri  string        `json:"selfUri,omitempty"`
}

type Caseplan struct {
	CustomerIntent              *CustomerIntentReference `json:"customerIntent,omitempty"`
	DateCreated                 string                   `json:"dateCreated,omitempty"`
	DateModified                string                   `json:"dateModified,omitempty"`
	DatePublished               string                   `json:"datePublished,omitempty"`
	DefaultCaseOwner            *UserReference           `json:"defaultCaseOwner,omitempty"`
	DefaultDueDurationInSeconds int                      `json:"defaultDueDurationInSeconds,omitempty"`
	DefaultTtlSeconds           int                      `json:"defaultTtlSeconds,omitempty"`
	Description                 string                   `json:"description,omitempty"`
	Division                    *StarrableDivision       `json:"division,omitempty"`
	Id                          string                   `json:"id,omitempty"`
	Latest                      int                      `json:"latest,omitempty"`
	ModifiedBy                  *UserReference           `json:"modifiedBy,omitempty"`
	Name                        string                   `json:"name,omitempty"`
	Published                   int                      `json:"published,omitempty"`
	ReferencePrefix             string                   `json:"referencePrefix,omitempty"`
	SelfUri                     string                   `json:"selfUri,omitempty"`
	VersionState                string                   `json:"versionState,omitempty"`
}

type CaseplanCreate struct {
	CustomerIntentId            string                `json:"customerIntentId,omitempty"`
	DataSchemas                 []*CaseplanDataSchema `json:"dataSchemas,omitempty"`
	DefaultCaseOwnerId          string                `json:"defaultCaseOwnerId,omitempty"`
	DefaultDueDurationInSeconds int                   `json:"defaultDueDurationInSeconds,omitempty"`
	DefaultTtlSeconds           int                   `json:"defaultTtlSeconds,omitempty"`
	Description                 string                `json:"description,omitempty"`
	DivisionId                  string                `json:"divisionId,omitempty"`
	IntakeSettings              []*IntakeSetting      `json:"intakeSettings,omitempty"`
	Name                        string                `json:"name,omitempty"`
	ReferencePrefix             string                `json:"referencePrefix,omitempty"`
}

type CaseplanCreateResponse struct {
	CustomerIntent              *CustomerIntentReference `json:"customerIntent,omitempty"`
	DataSchemas                 []*CaseplanDataSchema    `json:"dataSchemas,omitempty"`
	DateCreated                 string                   `json:"dateCreated,omitempty"`
	DateModified                string                   `json:"dateModified,omitempty"`
	DatePublished               string                   `json:"datePublished,omitempty"`
	DefaultCaseOwner            *UserReference           `json:"defaultCaseOwner,omitempty"`
	DefaultDueDurationInSeconds int                      `json:"defaultDueDurationInSeconds,omitempty"`
	DefaultTtlSeconds           int                      `json:"defaultTtlSeconds,omitempty"`
	Description                 string                   `json:"description,omitempty"`
	Division                    *StarrableDivision       `json:"division,omitempty"`
	Id                          string                   `json:"id,omitempty"`
	IntakeSettings              []*IntakeSetting         `json:"intakeSettings,omitempty"`
	Latest                      int                      `json:"latest,omitempty"`
	ModifiedBy                  *UserReference           `json:"modifiedBy,omitempty"`
	Name                        string                   `json:"name,omitempty"`
	Published                   int                      `json:"published,omitempty"`
	ReferencePrefix             string                   `json:"referencePrefix,omitempty"`
	SelfUri                     string                   `json:"selfUri,omitempty"`
	VersionState                string                   `json:"versionState,omitempty"`
}

type CaseplanDataSchema struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type CaseplanDataSchemaListing struct {
	Entities []*CaseplanDataSchema `json:"entities,omitempty"`
}

type CaseplanDataSchemaRequest struct {
	Id string `json:"id,omitempty"`
}

type CaseplanFilter struct {
	Name     string   `json:"name,omitempty"`
	Operator string   `json:"operator,omitempty"`
	Values   []string `json:"values,omitempty"`
}

type CaseplanListing struct {
	Entities []*Caseplan `json:"entities,omitempty"`
	NextUri  string      `json:"nextUri,omitempty"`
}

type CaseplanQueryEntityListing struct {
	After    string      `json:"after,omitempty"`
	Entities []*Caseplan `json:"entities,omitempty"`
}

type CaseplanQueryRequest struct {
	After          string            `json:"after,omitempty"`
	Attributes     []string          `json:"attributes,omitempty"`
	DivisionIds    []string          `json:"divisionIds,omitempty"`
	Filters        []*CaseplanFilter `json:"filters,omitempty"`
	Name           string            `json:"name,omitempty"`
	NameSearchType string            `json:"nameSearchType,omitempty"`
	PageSize       int               `json:"pageSize,omitempty"`
}

type CaseplanReference struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	Version int    `json:"version,omitempty"`
}

type CaseplanUpdate struct {
	CustomerIntentId            string `json:"customerIntentId,omitempty"`
	DefaultCaseOwnerId          string `json:"defaultCaseOwnerId,omitempty"`
	DefaultDueDurationInSeconds int    `json:"defaultDueDurationInSeconds,omitempty"`
	DefaultTtlSeconds           int    `json:"defaultTtlSeconds,omitempty"`
	Description                 string `json:"description,omitempty"`
	DivisionId                  string `json:"divisionId,omitempty"`
	Name                        string `json:"name,omitempty"`
	ReferencePrefix             string `json:"referencePrefix,omitempty"`
}

type Comment struct {
	Content      string         `json:"content,omitempty"`
	DateCreated  string         `json:"dateCreated,omitempty"`
	DateModified string         `json:"dateModified,omitempty"`
	Id           string         `json:"id,omitempty"`
	ModifiedBy   *UserReference `json:"modifiedBy,omitempty"`
	SelfUri      string         `json:"selfUri,omitempty"`
	User         *UserReference `json:"user,omitempty"`
}

type CommentCreate struct {
	Content string `json:"content,omitempty"`
}

type CommentListing struct {
	Entities []*Comment `json:"entities,omitempty"`
	NextUri  string     `json:"nextUri,omitempty"`
}

type ConversationReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type CustomerIntentReference struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type Empty struct {
}

type FailureReason struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

type Image struct {
	ImageUri   string `json:"imageUri,omitempty"`
	Resolution string `json:"resolution,omitempty"`
}

type Intake struct {
	Data map[string]any `json:"data,omitempty"`
}

type IntakeSetting struct {
	DisplayOrder int    `json:"displayOrder,omitempty"`
	Property     string `json:"property,omitempty"`
	Required     bool   `json:"required,omitempty"`
}

type IntakeSettingsListing struct {
	Entities []*IntakeSetting `json:"entities,omitempty"`
}

type IntakeSettingsUpdate struct {
	IntakeSettings []*IntakeSetting `json:"intakeSettings,omitempty"`
}

type PresenceDefinition struct {
	Id             string `json:"id,omitempty"`
	SelfUri        string `json:"selfUri,omitempty"`
	SystemPresence string `json:"systemPresence,omitempty"`
}

type Stage struct {
	Case          *CaseReference `json:"case,omitempty"`
	DateCompleted string         `json:"dateCompleted,omitempty"`
	DateCreated   string         `json:"dateCreated,omitempty"`
	DateModified  string         `json:"dateModified,omitempty"`
	DateStarted   string         `json:"dateStarted,omitempty"`
	Description   string         `json:"description,omitempty"`
	FailureReason *FailureReason `json:"failureReason,omitempty"`
	Id            string         `json:"id,omitempty"`
	ModifiedBy    *UserReference `json:"modifiedBy,omitempty"`
	Name          string         `json:"name,omitempty"`
	SelfUri       string         `json:"selfUri,omitempty"`
	Status        string         `json:"status,omitempty"`
	Version       int            `json:"version,omitempty"`
}

type StageListing struct {
	Entities []*Stage `json:"entities,omitempty"`
	NextUri  string   `json:"nextUri,omitempty"`
}

type StageReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type Stageplan struct {
	Caseplan     *CaseplanReference `json:"caseplan,omitempty"`
	DateCreated  string             `json:"dateCreated,omitempty"`
	DateModified string             `json:"dateModified,omitempty"`
	Description  string             `json:"description,omitempty"`
	Id           string             `json:"id,omitempty"`
	ModifiedBy   *UserReference     `json:"modifiedBy,omitempty"`
	Name         string             `json:"name,omitempty"`
	SelfUri      string             `json:"selfUri,omitempty"`
}

type StageplanCreate struct {
	After       string `json:"after,omitempty"`
	Description string `json:"description,omitempty"`
	Name        string `json:"name,omitempty"`
}

type StageplanListing struct {
	Entities []*Stageplan `json:"entities,omitempty"`
	NextUri  string       `json:"nextUri,omitempty"`
}

type StageplanReference struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type StageplanReposition struct {
	After string `json:"after,omitempty"`
}

type StageplanUpdate struct {
	Description string `json:"description,omitempty"`
	Name        string `json:"name,omitempty"`
}

type StarrableDivision struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type Step struct {
	Case             *CaseReference             `json:"case,omitempty"`
	DateCompleted    string                     `json:"dateCompleted,omitempty"`
	DateCreated      string                     `json:"dateCreated,omitempty"`
	DateModified     string                     `json:"dateModified,omitempty"`
	DateStarted      string                     `json:"dateStarted,omitempty"`
	Description      string                     `json:"description,omitempty"`
	FailureReason    *FailureReason             `json:"failureReason,omitempty"`
	Id               string                     `json:"id,omitempty"`
	ModifiedBy       *UserReference             `json:"modifiedBy,omitempty"`
	Name             string                     `json:"name,omitempty"`
	SelfUri          string                     `json:"selfUri,omitempty"`
	Stage            *StageReference            `json:"stage,omitempty"`
	Status           string                     `json:"status,omitempty"`
	Version          int                        `json:"version,omitempty"`
	WorkitemActivity *WorkitemActivityReference `json:"workitemActivity,omitempty"`
}

type StepListing struct {
	Entities []*Step `json:"entities,omitempty"`
	NextUri  string  `json:"nextUri,omitempty"`
}

type StepReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type Stepplan struct {
	ActivityType     string                    `json:"activityType,omitempty"`
	Caseplan         *CaseplanReference        `json:"caseplan,omitempty"`
	DateCreated      string                    `json:"dateCreated,omitempty"`
	DateModified     string                    `json:"dateModified,omitempty"`
	Description      string                    `json:"description,omitempty"`
	Id               string                    `json:"id,omitempty"`
	ModifiedBy       *UserReference            `json:"modifiedBy,omitempty"`
	Name             string                    `json:"name,omitempty"`
	SelfUri          string                    `json:"selfUri,omitempty"`
	Stageplan        *StageplanReference       `json:"stageplan,omitempty"`
	WorkitemSettings *WorkitemSettingsResponse `json:"workitemSettings,omitempty"`
}

type StepplanListing struct {
	Entities []*Stepplan `json:"entities,omitempty"`
	NextUri  string      `json:"nextUri,omitempty"`
}

type StepplanUpdate struct {
	ActivityType     string            `json:"activityType,omitempty"`
	Description      string            `json:"description,omitempty"`
	Name             string            `json:"name,omitempty"`
	WorkitemSettings *WorkitemSettings `json:"workitemSettings,omitempty"`
}

type StepplansWorktypeReference struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type TerminateJob struct {
	CreatedBy    *UserReference `json:"createdBy,omitempty"`
	DateCreated  string         `json:"dateCreated,omitempty"`
	DateModified string         `json:"dateModified,omitempty"`
	Id           string         `json:"id,omitempty"`
	JobType      string         `json:"jobType,omitempty"`
	SelfUri      string         `json:"selfUri,omitempty"`
	Status       string         `json:"status,omitempty"`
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

type UserReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WorkitemActivityReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WorkitemReference struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WorkitemSettings struct {
	WorktypeId string `json:"worktypeId,omitempty"`
}

type WorkitemSettingsResponse struct {
	Worktype *StepplansWorktypeReference `json:"worktype,omitempty"`
}
