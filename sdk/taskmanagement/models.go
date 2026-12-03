package taskmanagement

type AutoStatusTransitionDetail struct {
	DateOfTransition string                      `json:"dateOfTransition,omitempty"`
	ErrorDetails     *TaskManagementErrorDetails `json:"errorDetails,omitempty"`
	NextStatus       *WorkitemStatusReference    `json:"nextStatus,omitempty"`
}

type BulkJob struct {
	Action          string `json:"action,omitempty"`
	DateFinished    string `json:"dateFinished,omitempty"`
	DateModified    string `json:"dateModified,omitempty"`
	DateStarted     string `json:"dateStarted,omitempty"`
	FailedCount     int    `json:"failedCount,omitempty"`
	Id              string `json:"id,omitempty"`
	SelfUri         string `json:"selfUri,omitempty"`
	State           string `json:"state,omitempty"`
	SuccessfulCount int    `json:"successfulCount,omitempty"`
	TotalCount      int    `json:"totalCount,omitempty"`
}

type BulkJobAddRequest struct {
	Entities []*WorkitemCommonCreate `json:"entities,omitempty"`
}

type BulkJobAddResponse struct {
	ErrorCount   int                 `json:"errorCount,omitempty"`
	ErrorIndexes []int               `json:"errorIndexes,omitempty"`
	Results      []*BulkJobAddResult `json:"results,omitempty"`
}

type BulkJobAddResult struct {
	Entity *BulkJobAddWorkitemSummary `json:"entity,omitempty"`
	Error  *BulkJobError              `json:"error,omitempty"`
}

type BulkJobAddWorkitemSummary struct {
	Id      string             `json:"id,omitempty"`
	Name    string             `json:"name,omitempty"`
	SelfUri string             `json:"selfUri,omitempty"`
	Type    *WorktypeReference `json:"type,omitempty"`
	Workbin *WorkbinReference  `json:"workbin,omitempty"`
}

type BulkJobEntity struct {
	Id string `json:"id,omitempty"`
}

type BulkJobError struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

type BulkJobTerminateRequest struct {
	Entities []*BulkJobEntity `json:"entities,omitempty"`
}

type BulkJobTerminateResult struct {
	Entity *BulkJobTerminateResultEntity `json:"entity,omitempty"`
	Error  *BulkJobError                 `json:"error,omitempty"`
}

type BulkJobTerminateResultEntity struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type BulkJobTerminateResultsResponse struct {
	ErrorCount   int                       `json:"errorCount,omitempty"`
	ErrorIndexes []int                     `json:"errorIndexes,omitempty"`
	Results      []*BulkJobTerminateResult `json:"results,omitempty"`
}

type BulkJobUpdate struct {
	State string `json:"state,omitempty"`
}

type BulkJobsListing struct {
	After       string     `json:"after,omitempty"`
	Entities    []*BulkJob `json:"entities,omitempty"`
	NextUri     string     `json:"nextUri,omitempty"`
	PreviousUri string     `json:"previousUri,omitempty"`
	SelfUri     string     `json:"selfUri,omitempty"`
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

type DataSchema struct {
	AppliesTo   []string            `json:"appliesTo,omitempty"`
	CreatedBy   *DomainEntityRef    `json:"createdBy,omitempty"`
	DateCreated string              `json:"dateCreated,omitempty"`
	Enabled     bool                `json:"enabled,omitempty"`
	Id          string              `json:"id,omitempty"`
	JsonSchema  *JsonSchemaDocument `json:"jsonSchema,omitempty"`
	Name        string              `json:"name,omitempty"`
	SelfUri     string              `json:"selfUri,omitempty"`
	Version     int                 `json:"version,omitempty"`
}

type DataSchemaListing struct {
	Entities []*DataSchema `json:"entities,omitempty"`
	SelfUri  string        `json:"selfUri,omitempty"`
	Total    int64         `json:"total,omitempty"`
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

type ExternalContactReference struct {
	FirstName string `json:"firstName,omitempty"`
	Id        string `json:"id,omitempty"`
	LastName  string `json:"lastName,omitempty"`
	SelfUri   string `json:"selfUri,omitempty"`
}

type ItemValidationLimits struct {
	MaxLength *MaxLength `json:"maxLength,omitempty"`
	MinLength *MinLength `json:"minLength,omitempty"`
}

type Items struct {
	Pattern string `json:"pattern,omitempty"`
	Type    string `json:"type,omitempty"`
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

type MaxLength struct {
	Max int64 `json:"max,omitempty"`
	Min int64 `json:"min,omitempty"`
}

type MinLength struct {
	Max int64 `json:"max,omitempty"`
	Min int64 `json:"min,omitempty"`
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

type TaskManagementErrorDetails struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

type UserReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type UserReferenceWithName struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ValidationLimits struct {
	MaxItems  *MaxLength `json:"maxItems,omitempty"`
	MaxLength *MaxLength `json:"maxLength,omitempty"`
	Maximum   *MaxLength `json:"maximum,omitempty"`
	MinItems  *MinLength `json:"minItems,omitempty"`
	MinLength *MinLength `json:"minLength,omitempty"`
	Minimum   *MinLength `json:"minimum,omitempty"`
}

type Workbin struct {
	DateCreated  string         `json:"dateCreated,omitempty"`
	DateModified string         `json:"dateModified,omitempty"`
	Description  string         `json:"description,omitempty"`
	Division     *Division      `json:"division,omitempty"`
	Id           string         `json:"id,omitempty"`
	ModifiedBy   *UserReference `json:"modifiedBy,omitempty"`
	Name         string         `json:"name,omitempty"`
	SelfUri      string         `json:"selfUri,omitempty"`
}

type WorkbinChangeListing struct {
	After       string                         `json:"after,omitempty"`
	Entities    []*WorkitemsChangeWorkbinDelta `json:"entities,omitempty"`
	NextUri     string                         `json:"nextUri,omitempty"`
	PreviousUri string                         `json:"previousUri,omitempty"`
	SelfUri     string                         `json:"selfUri,omitempty"`
}

type WorkbinCreate struct {
	Description string `json:"description,omitempty"`
	DivisionId  string `json:"divisionId,omitempty"`
	Name        string `json:"name,omitempty"`
}

type WorkbinDelta struct {
	DateModified *WorkitemsAttributeChangeInstant `json:"dateModified,omitempty"`
	Description  *WorkitemsAttributeChangeString  `json:"description,omitempty"`
	ModifiedBy   *WorkitemsAttributeChangeString  `json:"modifiedBy,omitempty"`
	Name         *WorkitemsAttributeChangeString  `json:"name,omitempty"`
}

type WorkbinQueryEntityListing struct {
	After       string     `json:"after,omitempty"`
	Count       int        `json:"count,omitempty"`
	Entities    []*Workbin `json:"entities,omitempty"`
	NextUri     string     `json:"nextUri,omitempty"`
	PreviousUri string     `json:"previousUri,omitempty"`
	SelfUri     string     `json:"selfUri,omitempty"`
}

type WorkbinQueryRequest struct {
	After      string            `json:"after,omitempty"`
	Attributes []string          `json:"attributes,omitempty"`
	Filters    []*WorkitemFilter `json:"filters,omitempty"`
	PageSize   int               `json:"pageSize,omitempty"`
	Select     string            `json:"select,omitempty"`
	Sort       *WorkbinQuerySort `json:"sort,omitempty"`
}

type WorkbinQuerySort struct {
	Ascending bool   `json:"ascending,omitempty"`
	Name      string `json:"name,omitempty"`
}

type WorkbinReference struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WorkbinUpdate struct {
	Description string `json:"description,omitempty"`
	Name        string `json:"name,omitempty"`
}

type WorkbinVersion struct {
	DateCreated  string         `json:"dateCreated,omitempty"`
	DateModified string         `json:"dateModified,omitempty"`
	Description  string         `json:"description,omitempty"`
	Division     *Division      `json:"division,omitempty"`
	Id           string         `json:"id,omitempty"`
	ModifiedBy   *UserReference `json:"modifiedBy,omitempty"`
	Name         string         `json:"name,omitempty"`
	SelfUri      string         `json:"selfUri,omitempty"`
	Version      int            `json:"version,omitempty"`
}

type WorkbinVersionListing struct {
	After       string            `json:"after,omitempty"`
	Entities    []*WorkbinVersion `json:"entities,omitempty"`
	NextUri     string            `json:"nextUri,omitempty"`
	PreviousUri string            `json:"previousUri,omitempty"`
	SelfUri     string            `json:"selfUri,omitempty"`
}

type Workitem struct {
	AlertTimeoutSeconds        int                                `json:"alertTimeoutSeconds,omitempty"`
	Assignee                   *UserReferenceWithName             `json:"assignee,omitempty"`
	AssignmentState            string                             `json:"assignmentState,omitempty"`
	AutoStatusTransition       bool                               `json:"autoStatusTransition,omitempty"`
	AutoStatusTransitionDetail *AutoStatusTransitionDetail        `json:"autoStatusTransitionDetail,omitempty"`
	CustomFields               map[string]any                     `json:"customFields,omitempty"`
	DateAssignmentStateChanged string                             `json:"dateAssignmentStateChanged,omitempty"`
	DateClosed                 string                             `json:"dateClosed,omitempty"`
	DateCreated                string                             `json:"dateCreated,omitempty"`
	DateDue                    string                             `json:"dateDue,omitempty"`
	DateExpires                string                             `json:"dateExpires,omitempty"`
	DateModified               string                             `json:"dateModified,omitempty"`
	DateStatusChanged          string                             `json:"dateStatusChanged,omitempty"`
	Description                string                             `json:"description,omitempty"`
	Division                   *Division                          `json:"division,omitempty"`
	DurationSeconds            int                                `json:"durationSeconds,omitempty"`
	ExternalContact            *ExternalContactReference          `json:"externalContact,omitempty"`
	ExternalTag                string                             `json:"externalTag,omitempty"`
	Id                         string                             `json:"id,omitempty"`
	Language                   *WorkitemLanguageReference         `json:"language,omitempty"`
	ModifiedBy                 *UserReference                     `json:"modifiedBy,omitempty"`
	Name                       string                             `json:"name,omitempty"`
	PreferredAgents            []*UserReference                   `json:"preferredAgents,omitempty"`
	Priority                   int                                `json:"priority,omitempty"`
	Queue                      *WorkitemQueueReference            `json:"queue,omitempty"`
	Reporter                   *UserReferenceWithName             `json:"reporter,omitempty"`
	Schema                     *WorkitemSchema                    `json:"schema,omitempty"`
	ScoredAgents               []*WorkitemScoredAgent             `json:"scoredAgents,omitempty"`
	Script                     *WorkitemScriptReference           `json:"script,omitempty"`
	SelfUri                    string                             `json:"selfUri,omitempty"`
	Skills                     []*WorkitemRoutingSkillReference   `json:"skills,omitempty"`
	Status                     *WorkitemStatusReference           `json:"status,omitempty"`
	StatusCategory             string                             `json:"statusCategory,omitempty"`
	Ttl                        int                                `json:"ttl,omitempty"`
	Type                       *WorktypeReference                 `json:"type,omitempty"`
	UtilizationLabel           *WorkitemUtilizationLabelReference `json:"utilizationLabel,omitempty"`
	Workbin                    *WorkbinReference                  `json:"workbin,omitempty"`
}

type WorkitemChangeListing struct {
	After       string                          `json:"after,omitempty"`
	Entities    []*WorkitemsChangeWorkitemDelta `json:"entities,omitempty"`
	NextUri     string                          `json:"nextUri,omitempty"`
	PreviousUri string                          `json:"previousUri,omitempty"`
	SelfUri     string                          `json:"selfUri,omitempty"`
}

type WorkitemCommonCreate struct {
	AssigneeId           string         `json:"assigneeId,omitempty"`
	AutoStatusTransition bool           `json:"autoStatusTransition,omitempty"`
	CustomFields         map[string]any `json:"customFields,omitempty"`
	DateDue              string         `json:"dateDue,omitempty"`
	DateExpires          string         `json:"dateExpires,omitempty"`
	Description          string         `json:"description,omitempty"`
	DurationSeconds      int            `json:"durationSeconds,omitempty"`
	ExternalContactId    string         `json:"externalContactId,omitempty"`
	ExternalTag          string         `json:"externalTag,omitempty"`
	LanguageId           string         `json:"languageId,omitempty"`
	Name                 string         `json:"name,omitempty"`
	Priority             int            `json:"priority,omitempty"`
	QueueId              string         `json:"queueId,omitempty"`
	ScriptId             string         `json:"scriptId,omitempty"`
	SkillIds             []string       `json:"skillIds,omitempty"`
	StatusId             string         `json:"statusId,omitempty"`
	Ttl                  int            `json:"ttl,omitempty"`
	TypeId               string         `json:"typeId,omitempty"`
	WorkbinId            string         `json:"workbinId,omitempty"`
}

type WorkitemCreate struct {
	AssigneeId           string                        `json:"assigneeId,omitempty"`
	AutoStatusTransition bool                          `json:"autoStatusTransition,omitempty"`
	CustomFields         map[string]any                `json:"customFields,omitempty"`
	DateDue              string                        `json:"dateDue,omitempty"`
	DateExpires          string                        `json:"dateExpires,omitempty"`
	Description          string                        `json:"description,omitempty"`
	DurationSeconds      int                           `json:"durationSeconds,omitempty"`
	ExternalContactId    string                        `json:"externalContactId,omitempty"`
	ExternalTag          string                        `json:"externalTag,omitempty"`
	LanguageId           string                        `json:"languageId,omitempty"`
	Name                 string                        `json:"name,omitempty"`
	PreferredAgentIds    []string                      `json:"preferredAgentIds,omitempty"`
	Priority             int                           `json:"priority,omitempty"`
	QueueId              string                        `json:"queueId,omitempty"`
	ScoredAgents         []*WorkitemScoredAgentRequest `json:"scoredAgents,omitempty"`
	ScriptId             string                        `json:"scriptId,omitempty"`
	SkillIds             []string                      `json:"skillIds,omitempty"`
	StatusId             string                        `json:"statusId,omitempty"`
	Ttl                  int                           `json:"ttl,omitempty"`
	TypeId               string                        `json:"typeId,omitempty"`
	UtilizationLabelId   string                        `json:"utilizationLabelId,omitempty"`
	WorkbinId            string                        `json:"workbinId,omitempty"`
	WrapupCode           string                        `json:"wrapupCode,omitempty"`
}

type WorkitemDateBasedCondition struct {
	Attribute                   string `json:"attribute,omitempty"`
	RelativeMinutesToInvocation int    `json:"relativeMinutesToInvocation,omitempty"`
}

type WorkitemDateBasedConditionUpdate struct {
	Attribute                   string `json:"attribute,omitempty"`
	RelativeMinutesToInvocation int    `json:"relativeMinutesToInvocation,omitempty"`
}

type WorkitemDateBasedRule struct {
	Action    *WorkitemRuleAction         `json:"action,omitempty"`
	Condition *WorkitemDateBasedCondition `json:"condition,omitempty"`
	Id        string                      `json:"id,omitempty"`
	Name      string                      `json:"name,omitempty"`
	SelfUri   string                      `json:"selfUri,omitempty"`
	Type      string                      `json:"type,omitempty"`
	Worktype  *WorktypeReference          `json:"worktype,omitempty"`
}

type WorkitemDateBasedRuleCreate struct {
	Condition *WorkitemDateBasedCondition `json:"condition,omitempty"`
	Name      string                      `json:"name,omitempty"`
}

type WorkitemDateBasedRuleListing struct {
	After       string                   `json:"after,omitempty"`
	Entities    []*WorkitemDateBasedRule `json:"entities,omitempty"`
	NextUri     string                   `json:"nextUri,omitempty"`
	PreviousUri string                   `json:"previousUri,omitempty"`
	SelfUri     string                   `json:"selfUri,omitempty"`
}

type WorkitemDateBasedRuleUpdate struct {
	Condition *WorkitemDateBasedConditionUpdate `json:"condition,omitempty"`
	Name      string                            `json:"name,omitempty"`
}

type WorkitemDelta struct {
	AlertTimeoutSeconds        *WorkitemsAttributeChangeInteger                      `json:"alertTimeoutSeconds,omitempty"`
	AssigneeId                 *WorkitemsAttributeChangeString                       `json:"assigneeId,omitempty"`
	AssignmentState            *WorkitemsAttributeChangeString                       `json:"assignmentState,omitempty"`
	AutoStatusTransition       *WorkitemsAttributeChangeBoolean                      `json:"autoStatusTransition,omitempty"`
	CustomFields               *WorkitemsAttributeChangeMap                          `json:"customFields,omitempty"`
	DateAssignmentStateChanged *WorkitemsAttributeChangeInstant                      `json:"dateAssignmentStateChanged,omitempty"`
	DateClosed                 *WorkitemsAttributeChangeInstant                      `json:"dateClosed,omitempty"`
	DateDue                    *WorkitemsAttributeChangeInstant                      `json:"dateDue,omitempty"`
	DateExpires                *WorkitemsAttributeChangeInstant                      `json:"dateExpires,omitempty"`
	DateModified               *WorkitemsAttributeChangeInstant                      `json:"dateModified,omitempty"`
	Description                *WorkitemsAttributeChangeString                       `json:"description,omitempty"`
	DurationSeconds            *WorkitemsAttributeChangeInteger                      `json:"durationSeconds,omitempty"`
	ExternalContactId          *WorkitemsAttributeChangeString                       `json:"externalContactId,omitempty"`
	ExternalTag                *WorkitemsAttributeChangeString                       `json:"externalTag,omitempty"`
	LanguageId                 *WorkitemsAttributeChangeString                       `json:"languageId,omitempty"`
	ModifiedBy                 *WorkitemsAttributeChangeString                       `json:"modifiedBy,omitempty"`
	Name                       *WorkitemsAttributeChangeString                       `json:"name,omitempty"`
	PreferredAgentIds          *WorkitemsAttributeChangeList                         `json:"preferredAgentIds,omitempty"`
	Priority                   *WorkitemsAttributeChangeInteger                      `json:"priority,omitempty"`
	QueueId                    *WorkitemsAttributeChangeString                       `json:"queueId,omitempty"`
	ReporterId                 *WorkitemsAttributeChangeString                       `json:"reporterId,omitempty"`
	ScoredAgents               *WorkitemsAttributeChangeListWorkitemScoredAgentDelta `json:"scoredAgents,omitempty"`
	ScriptId                   *WorkitemsAttributeChangeString                       `json:"scriptId,omitempty"`
	SkillIds                   *WorkitemsAttributeChangeList                         `json:"skillIds,omitempty"`
	StatusCategory             *WorkitemsAttributeChangeWorkitemStatusCategory       `json:"statusCategory,omitempty"`
	StatusId                   *WorkitemsAttributeChangeString                       `json:"statusId,omitempty"`
	Ttl                        *WorkitemsAttributeChangeInteger                      `json:"ttl,omitempty"`
	UtilizationLabelId         *WorkitemsAttributeChangeString                       `json:"utilizationLabelId,omitempty"`
	WorkbinId                  *WorkitemsAttributeChangeString                       `json:"workbinId,omitempty"`
	Wrapup                     *WorkitemsAttributeChangeWrapupDelta                  `json:"wrapup,omitempty"`
	WrapupId                   *WorkitemsAttributeChangeString                       `json:"wrapupId,omitempty"`
}

type WorkitemFilter struct {
	Name     string   `json:"name,omitempty"`
	Operator string   `json:"operator,omitempty"`
	Type     string   `json:"type,omitempty"`
	Values   []string `json:"values,omitempty"`
}

type WorkitemFlowReference struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WorkitemLanguageReference struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WorkitemManualAssign struct {
	Id string `json:"id,omitempty"`
}

type WorkitemOnAttributeChangeCondition struct {
	Attribute string `json:"attribute,omitempty"`
	NewValue  string `json:"newValue,omitempty"`
	OldValue  string `json:"oldValue,omitempty"`
	Operator  string `json:"operator,omitempty"`
}

type WorkitemOnAttributeChangeConditionGroup struct {
	Conditions []*WorkitemOnAttributeChangeCondition `json:"conditions,omitempty"`
	Operator   string                                `json:"operator,omitempty"`
}

type WorkitemOnAttributeChangeConditionUpdate struct {
	Attribute string `json:"attribute,omitempty"`
	NewValue  string `json:"newValue,omitempty"`
	OldValue  string `json:"oldValue,omitempty"`
	Operator  string `json:"operator,omitempty"`
}

type WorkitemOnAttributeChangeMatch struct {
	Groups   []*WorkitemOnAttributeChangeConditionGroup `json:"groups,omitempty"`
	Operator string                                     `json:"operator,omitempty"`
}

type WorkitemOnAttributeChangeRule struct {
	Action    *WorkitemRuleAction                 `json:"action,omitempty"`
	Condition *WorkitemOnAttributeChangeCondition `json:"condition,omitempty"`
	Id        string                              `json:"id,omitempty"`
	Match     *WorkitemOnAttributeChangeMatch     `json:"match,omitempty"`
	Name      string                              `json:"name,omitempty"`
	SelfUri   string                              `json:"selfUri,omitempty"`
	Type      string                              `json:"type,omitempty"`
	Worktype  *WorktypeReference                  `json:"worktype,omitempty"`
}

type WorkitemOnAttributeChangeRuleCreate struct {
	Condition *WorkitemOnAttributeChangeCondition `json:"condition,omitempty"`
	Match     *WorkitemOnAttributeChangeMatch     `json:"match,omitempty"`
	Name      string                              `json:"name,omitempty"`
}

type WorkitemOnAttributeChangeRuleListing struct {
	After       string                           `json:"after,omitempty"`
	Entities    []*WorkitemOnAttributeChangeRule `json:"entities,omitempty"`
	NextUri     string                           `json:"nextUri,omitempty"`
	PreviousUri string                           `json:"previousUri,omitempty"`
	SelfUri     string                           `json:"selfUri,omitempty"`
}

type WorkitemOnAttributeChangeRuleUpdate struct {
	Condition *WorkitemOnAttributeChangeConditionUpdate `json:"condition,omitempty"`
	Match     *WorkitemOnAttributeChangeMatch           `json:"match,omitempty"`
	Name      string                                    `json:"name,omitempty"`
}

type WorkitemOnCreateRule struct {
	Action   *WorkitemRuleAction `json:"action,omitempty"`
	Id       string              `json:"id,omitempty"`
	Name     string              `json:"name,omitempty"`
	SelfUri  string              `json:"selfUri,omitempty"`
	Type     string              `json:"type,omitempty"`
	Worktype *WorktypeReference  `json:"worktype,omitempty"`
}

type WorkitemOnCreateRuleCreate struct {
	Name string `json:"name,omitempty"`
}

type WorkitemOnCreateRuleListing struct {
	After       string                  `json:"after,omitempty"`
	Entities    []*WorkitemOnCreateRule `json:"entities,omitempty"`
	NextUri     string                  `json:"nextUri,omitempty"`
	PreviousUri string                  `json:"previousUri,omitempty"`
	SelfUri     string                  `json:"selfUri,omitempty"`
}

type WorkitemOnCreateRuleUpdate struct {
	Name string `json:"name,omitempty"`
}

type WorkitemPagedEntityListing struct {
	Entities   []*Workitem `json:"entities,omitempty"`
	PageCount  int         `json:"pageCount,omitempty"`
	PageNumber int         `json:"pageNumber,omitempty"`
	PageSize   int         `json:"pageSize,omitempty"`
	Total      int64       `json:"total,omitempty"`
}

type WorkitemPostQueryEntityListing struct {
	After       string      `json:"after,omitempty"`
	Count       int         `json:"count,omitempty"`
	Entities    []*Workitem `json:"entities,omitempty"`
	NextUri     string      `json:"nextUri,omitempty"`
	PreviousUri string      `json:"previousUri,omitempty"`
	SelfUri     string      `json:"selfUri,omitempty"`
}

type WorkitemQueryJobCreate struct {
	Attributes        []string                        `json:"attributes,omitempty"`
	DateIntervalEnd   string                          `json:"dateIntervalEnd,omitempty"`
	DateIntervalStart string                          `json:"dateIntervalStart,omitempty"`
	Expands           []string                        `json:"expands,omitempty"`
	Filters           []*WorkitemQueryJobFilter       `json:"filters,omitempty"`
	PageNumber        int                             `json:"pageNumber,omitempty"`
	PageSize          int                             `json:"pageSize,omitempty"`
	QueryFilters      []*WorkitemQueryJobQueryFilters `json:"queryFilters,omitempty"`
	Sort              *WorkitemQueryJobSort           `json:"sort,omitempty"`
}

type WorkitemQueryJobError struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

type WorkitemQueryJobFilter struct {
	Name     string   `json:"name,omitempty"`
	Operator string   `json:"operator,omitempty"`
	Values   []string `json:"values,omitempty"`
}

type WorkitemQueryJobQueryFilters struct {
	Criteria []*WorkitemQueryJobQueryFiltersCriteria `json:"criteria,omitempty"`
	Name     string                                  `json:"name,omitempty"`
	Operator string                                  `json:"operator,omitempty"`
}

type WorkitemQueryJobQueryFiltersCriteria struct {
	Operator   string                                   `json:"operator,omitempty"`
	Predicates []*WorkitemQueryJobQueryFiltersPredicate `json:"predicates,omitempty"`
}

type WorkitemQueryJobQueryFiltersPredicate struct {
	Name     string           `json:"name,omitempty"`
	Operator string           `json:"operator,omitempty"`
	Values   []map[string]any `json:"values,omitempty"`
}

type WorkitemQueryJobResponse struct {
	DateFinished string                 `json:"dateFinished,omitempty"`
	DateStarted  string                 `json:"dateStarted,omitempty"`
	Error        *WorkitemQueryJobError `json:"error,omitempty"`
	Id           string                 `json:"id,omitempty"`
	SelfUri      string                 `json:"selfUri,omitempty"`
	State        string                 `json:"state,omitempty"`
}

type WorkitemQueryJobSort struct {
	Ascending   bool   `json:"ascending,omitempty"`
	CustomField string `json:"customField,omitempty"`
	Name        string `json:"name,omitempty"`
}

type WorkitemQueryPostRequest struct {
	After      string             `json:"after,omitempty"`
	Attributes []string           `json:"attributes,omitempty"`
	Expands    []string           `json:"expands,omitempty"`
	Filters    []*WorkitemFilter  `json:"filters,omitempty"`
	PageSize   int                `json:"pageSize,omitempty"`
	Select     string             `json:"select,omitempty"`
	Sort       *WorkitemQuerySort `json:"sort,omitempty"`
}

type WorkitemQuerySort struct {
	Ascending bool   `json:"ascending,omitempty"`
	Name      string `json:"name,omitempty"`
}

type WorkitemQueueReference struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WorkitemReference struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WorkitemRoutingSkillReference struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WorkitemRuleAction struct {
	Type string `json:"type,omitempty"`
}

type WorkitemRuleSettings struct {
	FlowRulesEnabled bool `json:"flowRulesEnabled,omitempty"`
}

type WorkitemSchema struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	Version int    `json:"version,omitempty"`
}

type WorkitemScoredAgent struct {
	Agent *UserReference `json:"agent,omitempty"`
	Score int            `json:"score,omitempty"`
}

type WorkitemScoredAgentDelta struct {
	Id    string `json:"id,omitempty"`
	Score int    `json:"score,omitempty"`
}

type WorkitemScoredAgentRequest struct {
	Id    string `json:"id,omitempty"`
	Score int    `json:"score,omitempty"`
}

type WorkitemScriptReference struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WorkitemStatus struct {
	AutoTerminateWorkitem        bool                       `json:"autoTerminateWorkitem,omitempty"`
	Category                     string                     `json:"category,omitempty"`
	DefaultDestinationStatus     *WorkitemStatusReference   `json:"defaultDestinationStatus,omitempty"`
	Description                  string                     `json:"description,omitempty"`
	DestinationStatuses          []*WorkitemStatusReference `json:"destinationStatuses,omitempty"`
	Id                           string                     `json:"id,omitempty"`
	Name                         string                     `json:"name,omitempty"`
	SelfUri                      string                     `json:"selfUri,omitempty"`
	StatusTransitionDelaySeconds int                        `json:"statusTransitionDelaySeconds,omitempty"`
	StatusTransitionTime         string                     `json:"statusTransitionTime,omitempty"`
	Worktype                     *WorktypeReference         `json:"worktype,omitempty"`
}

type WorkitemStatusCreate struct {
	AutoTerminateWorkitem        bool     `json:"autoTerminateWorkitem,omitempty"`
	Category                     string   `json:"category,omitempty"`
	DefaultDestinationStatusId   string   `json:"defaultDestinationStatusId,omitempty"`
	Description                  string   `json:"description,omitempty"`
	DestinationStatusIds         []string `json:"destinationStatusIds,omitempty"`
	Name                         string   `json:"name,omitempty"`
	StatusTransitionDelaySeconds int      `json:"statusTransitionDelaySeconds,omitempty"`
	StatusTransitionTime         string   `json:"statusTransitionTime,omitempty"`
}

type WorkitemStatusListing struct {
	Entities []*WorkitemStatus `json:"entities,omitempty"`
	SelfUri  string            `json:"selfUri,omitempty"`
	Total    int64             `json:"total,omitempty"`
}

type WorkitemStatusReference struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WorkitemStatusUpdate struct {
	AutoTerminateWorkitem        bool     `json:"autoTerminateWorkitem,omitempty"`
	DefaultDestinationStatusId   string   `json:"defaultDestinationStatusId,omitempty"`
	Description                  string   `json:"description,omitempty"`
	DestinationStatusIds         []string `json:"destinationStatusIds,omitempty"`
	Name                         string   `json:"name,omitempty"`
	StatusTransitionDelaySeconds int      `json:"statusTransitionDelaySeconds,omitempty"`
	StatusTransitionTime         string   `json:"statusTransitionTime,omitempty"`
}

type WorkitemTerminate struct {
	StatusId string `json:"statusId,omitempty"`
}

type WorkitemUpdate struct {
	AssigneeId           string                        `json:"assigneeId,omitempty"`
	AssignmentOperation  string                        `json:"assignmentOperation,omitempty"`
	AssignmentState      string                        `json:"assignmentState,omitempty"`
	AutoStatusTransition bool                          `json:"autoStatusTransition,omitempty"`
	CustomFields         map[string]any                `json:"customFields,omitempty"`
	DateClosed           string                        `json:"dateClosed,omitempty"`
	DateDue              string                        `json:"dateDue,omitempty"`
	DateExpires          string                        `json:"dateExpires,omitempty"`
	Description          string                        `json:"description,omitempty"`
	DurationSeconds      int                           `json:"durationSeconds,omitempty"`
	ExternalContactId    string                        `json:"externalContactId,omitempty"`
	ExternalTag          string                        `json:"externalTag,omitempty"`
	LanguageId           string                        `json:"languageId,omitempty"`
	Name                 string                        `json:"name,omitempty"`
	PreferredAgentIds    []string                      `json:"preferredAgentIds,omitempty"`
	Priority             int                           `json:"priority,omitempty"`
	QueueId              string                        `json:"queueId,omitempty"`
	ScoredAgents         []*WorkitemScoredAgentRequest `json:"scoredAgents,omitempty"`
	ScriptId             string                        `json:"scriptId,omitempty"`
	SkillIds             []string                      `json:"skillIds,omitempty"`
	StatusId             string                        `json:"statusId,omitempty"`
	Ttl                  int                           `json:"ttl,omitempty"`
	UtilizationLabelId   string                        `json:"utilizationLabelId,omitempty"`
	WorkbinId            string                        `json:"workbinId,omitempty"`
}

type WorkitemUtilizationLabelReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WorkitemVersion struct {
	AlertTimeoutSeconds        int                                `json:"alertTimeoutSeconds,omitempty"`
	Assignee                   *UserReferenceWithName             `json:"assignee,omitempty"`
	AssignmentState            string                             `json:"assignmentState,omitempty"`
	AutoStatusTransition       bool                               `json:"autoStatusTransition,omitempty"`
	AutoStatusTransitionDetail *AutoStatusTransitionDetail        `json:"autoStatusTransitionDetail,omitempty"`
	CustomFields               map[string]any                     `json:"customFields,omitempty"`
	DateAssignmentStateChanged string                             `json:"dateAssignmentStateChanged,omitempty"`
	DateClosed                 string                             `json:"dateClosed,omitempty"`
	DateCreated                string                             `json:"dateCreated,omitempty"`
	DateDue                    string                             `json:"dateDue,omitempty"`
	DateExpires                string                             `json:"dateExpires,omitempty"`
	DateModified               string                             `json:"dateModified,omitempty"`
	DateStatusChanged          string                             `json:"dateStatusChanged,omitempty"`
	Description                string                             `json:"description,omitempty"`
	Division                   *Division                          `json:"division,omitempty"`
	DurationSeconds            int                                `json:"durationSeconds,omitempty"`
	ExternalContact            *ExternalContactReference          `json:"externalContact,omitempty"`
	ExternalTag                string                             `json:"externalTag,omitempty"`
	Id                         string                             `json:"id,omitempty"`
	Language                   *WorkitemLanguageReference         `json:"language,omitempty"`
	ModifiedBy                 *UserReference                     `json:"modifiedBy,omitempty"`
	Name                       string                             `json:"name,omitempty"`
	PreferredAgents            []*UserReference                   `json:"preferredAgents,omitempty"`
	Priority                   int                                `json:"priority,omitempty"`
	Queue                      *WorkitemQueueReference            `json:"queue,omitempty"`
	Reporter                   *UserReferenceWithName             `json:"reporter,omitempty"`
	Schema                     *WorkitemSchema                    `json:"schema,omitempty"`
	ScoredAgents               []*WorkitemScoredAgent             `json:"scoredAgents,omitempty"`
	Script                     *WorkitemScriptReference           `json:"script,omitempty"`
	SelfUri                    string                             `json:"selfUri,omitempty"`
	Skills                     []*WorkitemRoutingSkillReference   `json:"skills,omitempty"`
	Status                     *WorkitemStatusReference           `json:"status,omitempty"`
	StatusCategory             string                             `json:"statusCategory,omitempty"`
	Ttl                        int                                `json:"ttl,omitempty"`
	Type                       *WorktypeReference                 `json:"type,omitempty"`
	UtilizationLabel           *WorkitemUtilizationLabelReference `json:"utilizationLabel,omitempty"`
	Version                    int                                `json:"version,omitempty"`
	Workbin                    *WorkbinReference                  `json:"workbin,omitempty"`
}

type WorkitemVersionListing struct {
	After       string             `json:"after,omitempty"`
	Entities    []*WorkitemVersion `json:"entities,omitempty"`
	NextUri     string             `json:"nextUri,omitempty"`
	PreviousUri string             `json:"previousUri,omitempty"`
	SelfUri     string             `json:"selfUri,omitempty"`
}

type WorkitemWrapup struct {
	DateModified string             `json:"dateModified,omitempty"`
	ModifiedBy   *UserReference     `json:"modifiedBy,omitempty"`
	User         *UserReference     `json:"user,omitempty"`
	Workitem     *WorkitemReference `json:"workitem,omitempty"`
	WrapupCode   *WrapupIdReference `json:"wrapupCode,omitempty"`
}

type WorkitemWrapupEntityListing struct {
	Entities    []*WorkitemWrapup `json:"entities,omitempty"`
	NextUri     string            `json:"nextUri,omitempty"`
	PreviousUri string            `json:"previousUri,omitempty"`
	SelfUri     string            `json:"selfUri,omitempty"`
}

type WorkitemWrapupUpdate struct {
	Action     string `json:"action,omitempty"`
	WrapupCode string `json:"wrapupCode,omitempty"`
}

type WorkitemsAttributeChangeBoolean struct {
	NewValue bool `json:"newValue,omitempty"`
	OldValue bool `json:"oldValue,omitempty"`
}

type WorkitemsAttributeChangeInstant struct {
	NewValue string `json:"newValue,omitempty"`
	OldValue string `json:"oldValue,omitempty"`
}

type WorkitemsAttributeChangeInteger struct {
	NewValue int `json:"newValue,omitempty"`
	OldValue int `json:"oldValue,omitempty"`
}

type WorkitemsAttributeChangeList struct {
	NewValue []map[string]any `json:"newValue,omitempty"`
	OldValue []map[string]any `json:"oldValue,omitempty"`
}

type WorkitemsAttributeChangeListWorkitemScoredAgentDelta struct {
	NewValue []*WorkitemScoredAgentDelta `json:"newValue,omitempty"`
	OldValue []*WorkitemScoredAgentDelta `json:"oldValue,omitempty"`
}

type WorkitemsAttributeChangeMap struct {
	NewValue map[string]any `json:"newValue,omitempty"`
	OldValue map[string]any `json:"oldValue,omitempty"`
}

type WorkitemsAttributeChangeString struct {
	NewValue string `json:"newValue,omitempty"`
	OldValue string `json:"oldValue,omitempty"`
}

type WorkitemsAttributeChangeWorkitemRuleSettings struct {
	NewValue *WorkitemRuleSettings `json:"newValue,omitempty"`
	OldValue *WorkitemRuleSettings `json:"oldValue,omitempty"`
}

type WorkitemsAttributeChangeWorkitemStatusCategory struct {
	NewValue string `json:"newValue,omitempty"`
	OldValue string `json:"oldValue,omitempty"`
}

type WorkitemsAttributeChangeWrapupDelta struct {
	NewValue *WrapupDelta `json:"newValue,omitempty"`
	OldValue *WrapupDelta `json:"oldValue,omitempty"`
}

type WorkitemsChangeWorkbinDelta struct {
	Delta      *WorkbinDelta  `json:"delta,omitempty"`
	ModifiedBy *UserReference `json:"modifiedBy,omitempty"`
	Version    int            `json:"version,omitempty"`
}

type WorkitemsChangeWorkitemDelta struct {
	Delta      *WorkitemDelta `json:"delta,omitempty"`
	ModifiedBy *UserReference `json:"modifiedBy,omitempty"`
	Version    int            `json:"version,omitempty"`
}

type WorkitemsChangeWorktypeDelta struct {
	Delta      *WorktypeDelta `json:"delta,omitempty"`
	ModifiedBy *UserReference `json:"modifiedBy,omitempty"`
	Version    int            `json:"version,omitempty"`
}

type Worktype struct {
	AssignmentEnabled                 bool                             `json:"assignmentEnabled,omitempty"`
	DateCreated                       string                           `json:"dateCreated,omitempty"`
	DateModified                      string                           `json:"dateModified,omitempty"`
	DefaultDueDurationSeconds         int                              `json:"defaultDueDurationSeconds,omitempty"`
	DefaultDurationSeconds            int                              `json:"defaultDurationSeconds,omitempty"`
	DefaultExpirationSeconds          int                              `json:"defaultExpirationSeconds,omitempty"`
	DefaultLanguage                   *WorkitemLanguageReference       `json:"defaultLanguage,omitempty"`
	DefaultPriority                   int                              `json:"defaultPriority,omitempty"`
	DefaultQueue                      *WorkitemQueueReference          `json:"defaultQueue,omitempty"`
	DefaultScript                     *WorkitemScriptReference         `json:"defaultScript,omitempty"`
	DefaultSkills                     []*WorkitemRoutingSkillReference `json:"defaultSkills,omitempty"`
	DefaultStatus                     *WorkitemStatusReference         `json:"defaultStatus,omitempty"`
	DefaultTtlSeconds                 int                              `json:"defaultTtlSeconds,omitempty"`
	DefaultWorkbin                    *WorkbinReference                `json:"defaultWorkbin,omitempty"`
	Description                       string                           `json:"description,omitempty"`
	Division                          *Division                        `json:"division,omitempty"`
	Flow                              *WorkitemFlowReference           `json:"flow,omitempty"`
	Id                                string                           `json:"id,omitempty"`
	ModifiedBy                        *UserReference                   `json:"modifiedBy,omitempty"`
	Name                              string                           `json:"name,omitempty"`
	RuleSettings                      *WorkitemRuleSettings            `json:"ruleSettings,omitempty"`
	Schema                            *WorkitemSchema                  `json:"schema,omitempty"`
	SelfUri                           string                           `json:"selfUri,omitempty"`
	ServiceLevelTarget                int                              `json:"serviceLevelTarget,omitempty"`
	Statuses                          []*WorkitemStatus                `json:"statuses,omitempty"`
	UnassignedDivisionContactsEnabled bool                             `json:"unassignedDivisionContactsEnabled,omitempty"`
}

type WorktypeChangeListing struct {
	After       string                          `json:"after,omitempty"`
	Entities    []*WorkitemsChangeWorktypeDelta `json:"entities,omitempty"`
	NextUri     string                          `json:"nextUri,omitempty"`
	PreviousUri string                          `json:"previousUri,omitempty"`
	SelfUri     string                          `json:"selfUri,omitempty"`
}

type WorktypeCreate struct {
	AssignmentEnabled                 bool                  `json:"assignmentEnabled,omitempty"`
	DefaultDueDurationSeconds         int                   `json:"defaultDueDurationSeconds,omitempty"`
	DefaultDurationSeconds            int                   `json:"defaultDurationSeconds,omitempty"`
	DefaultExpirationSeconds          int                   `json:"defaultExpirationSeconds,omitempty"`
	DefaultLanguageId                 string                `json:"defaultLanguageId,omitempty"`
	DefaultPriority                   int                   `json:"defaultPriority,omitempty"`
	DefaultQueueId                    string                `json:"defaultQueueId,omitempty"`
	DefaultScriptId                   string                `json:"defaultScriptId,omitempty"`
	DefaultSkillIds                   []string              `json:"defaultSkillIds,omitempty"`
	DefaultTtlSeconds                 int                   `json:"defaultTtlSeconds,omitempty"`
	DefaultWorkbinId                  string                `json:"defaultWorkbinId,omitempty"`
	Description                       string                `json:"description,omitempty"`
	DisableDefaultStatusCreation      bool                  `json:"disableDefaultStatusCreation,omitempty"`
	DivisionId                        string                `json:"divisionId,omitempty"`
	Name                              string                `json:"name,omitempty"`
	RuleSettings                      *WorkitemRuleSettings `json:"ruleSettings,omitempty"`
	SchemaId                          string                `json:"schemaId,omitempty"`
	SchemaVersion                     int                   `json:"schemaVersion,omitempty"`
	ServiceLevelTarget                int                   `json:"serviceLevelTarget,omitempty"`
	UnassignedDivisionContactsEnabled bool                  `json:"unassignedDivisionContactsEnabled,omitempty"`
}

type WorktypeDelta struct {
	AssignmentEnabled                 *WorkitemsAttributeChangeBoolean              `json:"assignmentEnabled,omitempty"`
	DateModified                      *WorkitemsAttributeChangeInstant              `json:"dateModified,omitempty"`
	DefaultDueDurationSeconds         *WorkitemsAttributeChangeInteger              `json:"defaultDueDurationSeconds,omitempty"`
	DefaultDurationSeconds            *WorkitemsAttributeChangeInteger              `json:"defaultDurationSeconds,omitempty"`
	DefaultExpirationSeconds          *WorkitemsAttributeChangeInteger              `json:"defaultExpirationSeconds,omitempty"`
	DefaultLanguageId                 *WorkitemsAttributeChangeString               `json:"defaultLanguageId,omitempty"`
	DefaultPriority                   *WorkitemsAttributeChangeInteger              `json:"defaultPriority,omitempty"`
	DefaultQueueId                    *WorkitemsAttributeChangeString               `json:"defaultQueueId,omitempty"`
	DefaultScriptId                   *WorkitemsAttributeChangeString               `json:"defaultScriptId,omitempty"`
	DefaultSkillIds                   *WorkitemsAttributeChangeList                 `json:"defaultSkillIds,omitempty"`
	DefaultStatusId                   *WorkitemsAttributeChangeString               `json:"defaultStatusId,omitempty"`
	DefaultTtlSeconds                 *WorkitemsAttributeChangeInteger              `json:"defaultTtlSeconds,omitempty"`
	DefaultWorkbinId                  *WorkitemsAttributeChangeString               `json:"defaultWorkbinId,omitempty"`
	Description                       *WorkitemsAttributeChangeString               `json:"description,omitempty"`
	FlowId                            *WorkitemsAttributeChangeString               `json:"flowId,omitempty"`
	ModifiedBy                        *WorkitemsAttributeChangeString               `json:"modifiedBy,omitempty"`
	Name                              *WorkitemsAttributeChangeString               `json:"name,omitempty"`
	RuleSettings                      *WorkitemsAttributeChangeWorkitemRuleSettings `json:"ruleSettings,omitempty"`
	SchemaId                          *WorkitemsAttributeChangeString               `json:"schemaId,omitempty"`
	SchemaVersion                     *WorkitemsAttributeChangeString               `json:"schemaVersion,omitempty"`
	ServiceLevelTarget                *WorkitemsAttributeChangeInteger              `json:"serviceLevelTarget,omitempty"`
	Statuses                          *WorkitemsAttributeChangeList                 `json:"statuses,omitempty"`
	UnassignedDivisionContactsEnabled *WorkitemsAttributeChangeBoolean              `json:"unassignedDivisionContactsEnabled,omitempty"`
}

type WorktypeQueryEntityListing struct {
	After       string      `json:"after,omitempty"`
	Count       int         `json:"count,omitempty"`
	Entities    []*Worktype `json:"entities,omitempty"`
	NextUri     string      `json:"nextUri,omitempty"`
	PreviousUri string      `json:"previousUri,omitempty"`
	SelfUri     string      `json:"selfUri,omitempty"`
}

type WorktypeQueryRequest struct {
	After      string             `json:"after,omitempty"`
	Attributes []string           `json:"attributes,omitempty"`
	Expands    string             `json:"expands,omitempty"`
	Filters    []*WorkitemFilter  `json:"filters,omitempty"`
	PageSize   int                `json:"pageSize,omitempty"`
	Select     string             `json:"select,omitempty"`
	Sort       *WorktypeQuerySort `json:"sort,omitempty"`
}

type WorktypeQuerySort struct {
	Ascending bool   `json:"ascending,omitempty"`
	Name      string `json:"name,omitempty"`
}

type WorktypeReference struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WorktypeUpdate struct {
	AssignmentEnabled                 bool                  `json:"assignmentEnabled,omitempty"`
	DefaultDueDurationSeconds         int                   `json:"defaultDueDurationSeconds,omitempty"`
	DefaultDurationSeconds            int                   `json:"defaultDurationSeconds,omitempty"`
	DefaultExpirationSeconds          int                   `json:"defaultExpirationSeconds,omitempty"`
	DefaultLanguageId                 string                `json:"defaultLanguageId,omitempty"`
	DefaultPriority                   int                   `json:"defaultPriority,omitempty"`
	DefaultQueueId                    string                `json:"defaultQueueId,omitempty"`
	DefaultScriptId                   string                `json:"defaultScriptId,omitempty"`
	DefaultSkillIds                   []string              `json:"defaultSkillIds,omitempty"`
	DefaultStatusId                   string                `json:"defaultStatusId,omitempty"`
	DefaultTtlSeconds                 int                   `json:"defaultTtlSeconds,omitempty"`
	DefaultWorkbinId                  string                `json:"defaultWorkbinId,omitempty"`
	Description                       string                `json:"description,omitempty"`
	Name                              string                `json:"name,omitempty"`
	RuleSettings                      *WorkitemRuleSettings `json:"ruleSettings,omitempty"`
	SchemaId                          string                `json:"schemaId,omitempty"`
	SchemaVersion                     int                   `json:"schemaVersion,omitempty"`
	ServiceLevelTarget                int                   `json:"serviceLevelTarget,omitempty"`
	UnassignedDivisionContactsEnabled bool                  `json:"unassignedDivisionContactsEnabled,omitempty"`
}

type WorktypeVersion struct {
	AssignmentEnabled                 bool                             `json:"assignmentEnabled,omitempty"`
	DateCreated                       string                           `json:"dateCreated,omitempty"`
	DateModified                      string                           `json:"dateModified,omitempty"`
	DefaultDueDurationSeconds         int                              `json:"defaultDueDurationSeconds,omitempty"`
	DefaultDurationSeconds            int                              `json:"defaultDurationSeconds,omitempty"`
	DefaultExpirationSeconds          int                              `json:"defaultExpirationSeconds,omitempty"`
	DefaultLanguage                   *WorkitemLanguageReference       `json:"defaultLanguage,omitempty"`
	DefaultPriority                   int                              `json:"defaultPriority,omitempty"`
	DefaultQueue                      *WorkitemQueueReference          `json:"defaultQueue,omitempty"`
	DefaultScript                     *WorkitemScriptReference         `json:"defaultScript,omitempty"`
	DefaultSkills                     []*WorkitemRoutingSkillReference `json:"defaultSkills,omitempty"`
	DefaultStatus                     *WorkitemStatusReference         `json:"defaultStatus,omitempty"`
	DefaultTtlSeconds                 int                              `json:"defaultTtlSeconds,omitempty"`
	DefaultWorkbin                    *WorkbinReference                `json:"defaultWorkbin,omitempty"`
	Description                       string                           `json:"description,omitempty"`
	Division                          *Division                        `json:"division,omitempty"`
	Flow                              *WorkitemFlowReference           `json:"flow,omitempty"`
	Id                                string                           `json:"id,omitempty"`
	ModifiedBy                        *UserReference                   `json:"modifiedBy,omitempty"`
	Name                              string                           `json:"name,omitempty"`
	RuleSettings                      *WorkitemRuleSettings            `json:"ruleSettings,omitempty"`
	Schema                            *WorkitemSchema                  `json:"schema,omitempty"`
	SelfUri                           string                           `json:"selfUri,omitempty"`
	ServiceLevelTarget                int                              `json:"serviceLevelTarget,omitempty"`
	Statuses                          []*WorkitemStatus                `json:"statuses,omitempty"`
	UnassignedDivisionContactsEnabled bool                             `json:"unassignedDivisionContactsEnabled,omitempty"`
	Version                           int                              `json:"version,omitempty"`
}

type WorktypeVersionListing struct {
	After       string             `json:"after,omitempty"`
	Entities    []*WorktypeVersion `json:"entities,omitempty"`
	NextUri     string             `json:"nextUri,omitempty"`
	PreviousUri string             `json:"previousUri,omitempty"`
	SelfUri     string             `json:"selfUri,omitempty"`
}

type WrapupDelta struct {
	Action string `json:"action,omitempty"`
	Code   string `json:"code,omitempty"`
	UserId string `json:"userId,omitempty"`
}

type WrapupIdReference struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}
