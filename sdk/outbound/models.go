package outbound

type Actions struct {
	SkillsToRemove []*SkillsToRemove `json:"skillsToRemove,omitempty"`
}

type AcwSettings struct {
	TimeoutMs    *int    `json:"timeoutMs,omitempty"`
	WrapupPrompt *string `json:"wrapupPrompt,omitempty"`
}

type Address struct {
	AddressDisplayable *string `json:"addressDisplayable,omitempty"`
	AddressNormalized  *string `json:"addressNormalized,omitempty"`
	AddressRaw         *string `json:"addressRaw,omitempty"`
	Name               *string `json:"name,omitempty"`
	NameRaw            *string `json:"nameRaw,omitempty"`
}

type AddressableEntityRef struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type AdjustableLiveSpeakerDetection struct {
	EventName          *string `json:"eventName,omitempty"`
	IsPersonLikely     *bool   `json:"isPersonLikely,omitempty"`
	LineConnected      *bool   `json:"lineConnected,omitempty"`
	Mode               *string `json:"mode,omitempty"`
	PreconnectDuration *string `json:"preconnectDuration,omitempty"`
	TotalRingbacks     *int    `json:"totalRingbacks,omitempty"`
}

type AfterCallWork struct {
	EndTime   *string `json:"endTime,omitempty"`
	StartTime *string `json:"startTime,omitempty"`
	State     *string `json:"state,omitempty"`
}

type Agent struct {
	Stage *string `json:"stage,omitempty"`
}

type AgentOwnedMappingPreview struct {
	AgentOwnedColumn *string `json:"agentOwnedColumn,omitempty"`
	Email            *string `json:"email,omitempty"`
	Exists           *bool   `json:"exists,omitempty"`
	IsQueueMember    *bool   `json:"isQueueMember,omitempty"`
	RecordCount      *int    `json:"recordCount,omitempty"`
	UserId           *string `json:"userId,omitempty"`
}

type AgentOwnedMappingPreviewListing struct {
	Entities []*AgentOwnedMappingPreview `json:"entities,omitempty"`
}

type AgentOwnedRouting struct {
	EnableAgentOwnedCallbacks  *bool `json:"enableAgentOwnedCallbacks,omitempty"`
	MaxOwnedCallbackDelayHours *int  `json:"maxOwnedCallbackDelayHours,omitempty"`
	MaxOwnedCallbackHours      *int  `json:"maxOwnedCallbackHours,omitempty"`
}

type AiAnswer struct {
	AnswerId            *string `json:"answerId,omitempty"`
	Explanation         *string `json:"explanation,omitempty"`
	FailureType         *string `json:"failureType,omitempty"`
	MarkedNotApplicable *bool   `json:"markedNotApplicable,omitempty"`
}

type AiScoring struct {
	DateLastChanged *string `json:"dateLastChanged,omitempty"`
	FailureType     *string `json:"failureType,omitempty"`
	Pending         *bool   `json:"pending,omitempty"`
}

type AiScoringSetting struct {
	Enabled *bool `json:"enabled,omitempty"`
}

type AiScoringSettings struct {
	Id                    *string                  `json:"id,omitempty"`
	QuestionGroupSettings []*QuestionGroupSettings `json:"questionGroupSettings,omitempty"`
	SelfUri               *string                  `json:"selfUri,omitempty"`
}

type Alteration struct {
	End   *string `json:"end,omitempty"`
	Start *string `json:"start,omitempty"`
	Type  *string `json:"type,omitempty"`
}

type AnswerOption struct {
	AssistanceConditions []*AssistanceCondition `json:"assistanceConditions,omitempty"`
	BuiltInType          *string                `json:"builtInType,omitempty"`
	ContextId            *string                `json:"contextId,omitempty"`
	Id                   *string                `json:"id,omitempty"`
	Text                 *string                `json:"text,omitempty"`
	Value                *int                   `json:"value,omitempty"`
}

type AppendToDncActionSettings struct {
	ExpirationDuration *string `json:"expirationDuration,omitempty"`
	Expire             bool    `json:"expire"`
	ListType           *string `json:"listType,omitempty"`
}

type AssistanceCondition struct {
	Operator *string  `json:"operator,omitempty"`
	TopicIds []string `json:"topicIds,omitempty"`
}

type Attachment struct {
	AttachmentId  *string `json:"attachmentId,omitempty"`
	ContentLength *int    `json:"contentLength,omitempty"`
	ContentType   *string `json:"contentType,omitempty"`
	ContentUri    *string `json:"contentUri,omitempty"`
	InlineImage   *bool   `json:"inlineImage,omitempty"`
	Name          *string `json:"name,omitempty"`
}

type AttemptLimits struct {
	DateCreated            *string                            `json:"dateCreated,omitempty"`
	DateModified           *string                            `json:"dateModified,omitempty"`
	Id                     *string                            `json:"id,omitempty"`
	MaxAttemptsPerContact  *int                               `json:"maxAttemptsPerContact,omitempty"`
	MaxAttemptsPerNumber   *int                               `json:"maxAttemptsPerNumber,omitempty"`
	Name                   *string                            `json:"name,omitempty"`
	PhoneTypeRecallEntries map[string]map[string]*RecallEntry `json:"phoneTypeRecallEntries,omitempty"`
	RecallEntries          map[string]*RecallEntry            `json:"recallEntries,omitempty"`
	ResetPeriod            *string                            `json:"resetPeriod,omitempty"`
	SelfUri                *string                            `json:"selfUri,omitempty"`
	TimeZoneId             *string                            `json:"timeZoneId,omitempty"`
	Version                *int                               `json:"version,omitempty"`
}

type AttemptLimitsEntityListing struct {
	Entities    []*AttemptLimits `json:"entities,omitempty"`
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

type AtzmTimeSlot struct {
	EarliestCallableTime *string `json:"earliestCallableTime,omitempty"`
	LatestCallableTime   *string `json:"latestCallableTime,omitempty"`
}

type AtzmTimeSlotWithTimeZone struct {
	EarliestCallableTime *string `json:"earliestCallableTime,omitempty"`
	LatestCallableTime   *string `json:"latestCallableTime,omitempty"`
	TimeZoneId           *string `json:"timeZoneId,omitempty"`
}

type AutomatedAnswer struct {
	AnswerId *string `json:"answerId,omitempty"`
	Type     *string `json:"type,omitempty"`
}

type AutomaticTimeZoneMappingSettings struct {
	CallableWindows    []*CallableWindow `json:"callableWindows,omitempty"`
	SupportedCountries []string          `json:"supportedCountries,omitempty"`
}

type Biography struct {
	Biography *string      `json:"biography,omitempty"`
	Education []*Education `json:"education,omitempty"`
	Hobbies   []string     `json:"hobbies,omitempty"`
	Interests []string     `json:"interests,omitempty"`
	Spouse    *string      `json:"spouse,omitempty"`
}

type BulkEntityErrorContactList struct {
	Code      *string            `json:"code,omitempty"`
	Details   []*BulkErrorDetail `json:"details,omitempty"`
	Entity    *ContactList       `json:"entity,omitempty"`
	Message   *string            `json:"message,omitempty"`
	Retryable *bool              `json:"retryable,omitempty"`
	Status    *int               `json:"status,omitempty"`
}

type BulkErrorDetail struct {
	FieldName *string `json:"fieldName,omitempty"`
	Message   *string `json:"message,omitempty"`
	Value     *string `json:"value,omitempty"`
}

type BulkResponseResultContactListContactListBulkEntityErrorContactList struct {
	Entity  *ContactList                `json:"entity,omitempty"`
	Error   *BulkEntityErrorContactList `json:"error,omitempty"`
	Id      *string                     `json:"id,omitempty"`
	Status  *int                        `json:"status,omitempty"`
	Success *bool                       `json:"success,omitempty"`
}

type Bullseye struct {
	Rings []*Ring `json:"rings,omitempty"`
}

type Calibration struct {
	Agent           *User                  `json:"agent,omitempty"`
	AverageScore    *int                   `json:"averageScore,omitempty"`
	Calibrator      *User                  `json:"calibrator,omitempty"`
	ContextId       *string                `json:"contextId,omitempty"`
	Conversation    *ConversationReference `json:"conversation,omitempty"`
	CreatedDate     *string                `json:"createdDate,omitempty"`
	EvaluationForm  *EvaluationForm        `json:"evaluationForm,omitempty"`
	Evaluations     []*Evaluation          `json:"evaluations,omitempty"`
	Evaluators      []*User                `json:"evaluators,omitempty"`
	ExpertEvaluator *User                  `json:"expertEvaluator,omitempty"`
	HighScore       *int                   `json:"highScore,omitempty"`
	Id              *string                `json:"id,omitempty"`
	LowScore        *int                   `json:"lowScore,omitempty"`
	Name            *string                `json:"name,omitempty"`
	ScoringIndex    *Evaluation            `json:"scoringIndex,omitempty"`
	SelfUri         *string                `json:"selfUri,omitempty"`
}

type CallBasic struct {
	AfterCallWork         *AfterCallWork                  `json:"afterCallWork,omitempty"`
	AfterCallWorkRequired *bool                           `json:"afterCallWorkRequired,omitempty"`
	AgentAssistantId      *string                         `json:"agentAssistantId,omitempty"`
	ClientIpAddress       *string                         `json:"clientIpAddress,omitempty"`
	Confined              *bool                           `json:"confined,omitempty"`
	ConnectedTime         *string                         `json:"connectedTime,omitempty"`
	Direction             *string                         `json:"direction,omitempty"`
	DisconnectReasons     []*DisconnectReason             `json:"disconnectReasons,omitempty"`
	DisconnectType        *string                         `json:"disconnectType,omitempty"`
	DisconnectedTime      *string                         `json:"disconnectedTime,omitempty"`
	Disposition           *Disposition                    `json:"disposition,omitempty"`
	DocumentId            *string                         `json:"documentId,omitempty"`
	ErrorInfo             *ErrorInfo                      `json:"errorInfo,omitempty"`
	FaxStatus             *FaxStatus                      `json:"faxStatus,omitempty"`
	Held                  *bool                           `json:"held,omitempty"`
	Id                    *string                         `json:"id,omitempty"`
	InitialState          *string                         `json:"initialState,omitempty"`
	Muted                 *bool                           `json:"muted,omitempty"`
	Other                 *Address                        `json:"other,omitempty"`
	PeerId                *string                         `json:"peerId,omitempty"`
	Provider              *string                         `json:"provider,omitempty"`
	QueueMediaSettings    *ConversationQueueMediaSettings `json:"queueMediaSettings,omitempty"`
	RecordersState        *RecordersState                 `json:"recordersState,omitempty"`
	Recording             *bool                           `json:"recording,omitempty"`
	RecordingId           *string                         `json:"recordingId,omitempty"`
	RecordingState        *string                         `json:"recordingState,omitempty"`
	ScriptId              *string                         `json:"scriptId,omitempty"`
	SecurePause           *bool                           `json:"securePause,omitempty"`
	Segments              []*Segment                      `json:"segments,omitempty"`
	Self                  *Address                        `json:"self,omitempty"`
	StartAlertingTime     *string                         `json:"startAlertingTime,omitempty"`
	StartHoldTime         *string                         `json:"startHoldTime,omitempty"`
	State                 *string                         `json:"state,omitempty"`
	TransferSource        *string                         `json:"transferSource,omitempty"`
	UuiData               *string                         `json:"uuiData,omitempty"`
	Wrapup                *Wrapup                         `json:"wrapup,omitempty"`
}

type CallRecord struct {
	LastAttempt *string `json:"lastAttempt,omitempty"`
	LastResult  *string `json:"lastResult,omitempty"`
}

type CallableContactsDiagnostic struct {
	AttemptLimits   *DomainEntityRef   `json:"attemptLimits,omitempty"`
	CallableTimeSet *DomainEntityRef   `json:"callableTimeSet,omitempty"`
	DncLists        []*DomainEntityRef `json:"dncLists,omitempty"`
	RuleSets        []*DomainEntityRef `json:"ruleSets,omitempty"`
}

type CallableTime struct {
	Name       *string             `json:"name,omitempty"`
	TimeSlots  []*CampaignTimeSlot `json:"timeSlots"`
	TimeZoneId string              `json:"timeZoneId"`
}

type CallableTimeSet struct {
	CallableTimes []*CallableTime `json:"callableTimes"`
	DateCreated   *string         `json:"dateCreated,omitempty"`
	DateModified  *string         `json:"dateModified,omitempty"`
	Id            *string         `json:"id,omitempty"`
	Name          string          `json:"name"`
	SelfUri       *string         `json:"selfUri,omitempty"`
	Version       *int            `json:"version,omitempty"`
}

type CallableTimeSetEntityListing struct {
	Entities    []*CallableTimeSet `json:"entities,omitempty"`
	FirstUri    *string            `json:"firstUri,omitempty"`
	LastUri     *string            `json:"lastUri,omitempty"`
	NextUri     *string            `json:"nextUri,omitempty"`
	PageCount   *int               `json:"pageCount,omitempty"`
	PageNumber  *int               `json:"pageNumber,omitempty"`
	PageSize    *int               `json:"pageSize,omitempty"`
	PreviousUri *string            `json:"previousUri,omitempty"`
	SelfUri     *string            `json:"selfUri,omitempty"`
	Total       *int64             `json:"total,omitempty"`
}

type CallableWindow struct {
	Mapped   *AtzmTimeSlot             `json:"mapped,omitempty"`
	Unmapped *AtzmTimeSlotWithTimeZone `json:"unmapped,omitempty"`
}

type CallbackBasic struct {
	AfterCallWork             *AfterCallWork                  `json:"afterCallWork,omitempty"`
	AfterCallWorkRequired     *bool                           `json:"afterCallWorkRequired,omitempty"`
	AutomatedCallbackConfigId *string                         `json:"automatedCallbackConfigId,omitempty"`
	CallbackNumbers           []string                        `json:"callbackNumbers,omitempty"`
	CallbackScheduledTime     *string                         `json:"callbackScheduledTime,omitempty"`
	CallbackUserName          *string                         `json:"callbackUserName,omitempty"`
	CallerId                  *string                         `json:"callerId,omitempty"`
	CallerIdName              *string                         `json:"callerIdName,omitempty"`
	ClientIpAddress           *string                         `json:"clientIpAddress,omitempty"`
	ConnectedTime             *string                         `json:"connectedTime,omitempty"`
	DialerPreview             *DialerPreview                  `json:"dialerPreview,omitempty"`
	Direction                 *string                         `json:"direction,omitempty"`
	DisconnectType            *string                         `json:"disconnectType,omitempty"`
	DisconnectedTime          *string                         `json:"disconnectedTime,omitempty"`
	ExternalCampaign          *bool                           `json:"externalCampaign,omitempty"`
	Held                      *bool                           `json:"held,omitempty"`
	Id                        *string                         `json:"id,omitempty"`
	InitialState              *string                         `json:"initialState,omitempty"`
	PeerId                    *string                         `json:"peerId,omitempty"`
	Provider                  *string                         `json:"provider,omitempty"`
	QueueMediaSettings        *ConversationQueueMediaSettings `json:"queueMediaSettings,omitempty"`
	ScriptId                  *string                         `json:"scriptId,omitempty"`
	Segments                  []*Segment                      `json:"segments,omitempty"`
	SkipEnabled               *bool                           `json:"skipEnabled,omitempty"`
	StartAlertingTime         *string                         `json:"startAlertingTime,omitempty"`
	StartHoldTime             *string                         `json:"startHoldTime,omitempty"`
	State                     *string                         `json:"state,omitempty"`
	TimeoutSeconds            *int                            `json:"timeoutSeconds,omitempty"`
	Voicemail                 *Voicemail                      `json:"voicemail,omitempty"`
	Wrapup                    *Wrapup                         `json:"wrapup,omitempty"`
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

type Campaign struct {
	AbandonRate                    *float64                        `json:"abandonRate,omitempty"`
	AgentOwnedColumn               *string                         `json:"agentOwnedColumn,omitempty"`
	AlwaysRunning                  *bool                           `json:"alwaysRunning,omitempty"`
	CallAnalysisLanguage           *string                         `json:"callAnalysisLanguage,omitempty"`
	CallAnalysisResponseSet        *DomainEntityRef                `json:"callAnalysisResponseSet,omitempty"`
	CallableTimeSet                *DomainEntityRef                `json:"callableTimeSet,omitempty"`
	CallbackAutoAnswer             *bool                           `json:"callbackAutoAnswer,omitempty"`
	CallerAddress                  string                          `json:"callerAddress"`
	CallerName                     string                          `json:"callerName"`
	CampaignStatus                 *string                         `json:"campaignStatus,omitempty"`
	ContactList                    *DomainEntityRef                `json:"contactList"`
	ContactListFilters             []*DomainEntityRef              `json:"contactListFilters,omitempty"`
	ContactSort                    *ContactSort                    `json:"contactSort,omitempty"`
	ContactSorts                   []*ContactSort                  `json:"contactSorts,omitempty"`
	DateCreated                    *string                         `json:"dateCreated,omitempty"`
	DateModified                   *string                         `json:"dateModified,omitempty"`
	DiagnosticsSettings            *DiagnosticsSettings            `json:"diagnosticsSettings,omitempty"`
	DialingMode                    string                          `json:"dialingMode"`
	Division                       *DomainEntityRef                `json:"division,omitempty"`
	DncLists                       []*DomainEntityRef              `json:"dncLists,omitempty"`
	DynamicContactQueueingSettings *DynamicContactQueueingSettings `json:"dynamicContactQueueingSettings,omitempty"`
	DynamicLineBalancingSettings   *DynamicLineBalancingSettings   `json:"dynamicLineBalancingSettings,omitempty"`
	EdgeGroup                      *DomainEntityRef                `json:"edgeGroup,omitempty"`
	Errors                         []*RestErrorDetail              `json:"errors,omitempty"`
	Id                             *string                         `json:"id,omitempty"`
	MaxCallsPerAgent               *int                            `json:"maxCallsPerAgent,omitempty"`
	MaxCallsPerAgentDecimal        *float64                        `json:"maxCallsPerAgentDecimal,omitempty"`
	Name                           string                          `json:"name"`
	NoAnswerTimeout                *int                            `json:"noAnswerTimeout,omitempty"`
	OutboundLineCount              *int                            `json:"outboundLineCount,omitempty"`
	PhoneColumns                   []*PhoneColumn                  `json:"phoneColumns"`
	PreciseDialingEnabled          *bool                           `json:"preciseDialingEnabled,omitempty"`
	PreviewAutoEnd                 *bool                           `json:"previewAutoEnd,omitempty"`
	PreviewTimeOutSeconds          *int64                          `json:"previewTimeOutSeconds,omitempty"`
	Priority                       *int                            `json:"priority,omitempty"`
	Queue                          *DomainEntityRef                `json:"queue,omitempty"`
	RuleSets                       []*DomainEntityRef              `json:"ruleSets,omitempty"`
	Script                         *DomainEntityRef                `json:"script,omitempty"`
	SelfUri                        *string                         `json:"selfUri,omitempty"`
	Site                           *DomainEntityRef                `json:"site,omitempty"`
	SkillColumns                   []string                        `json:"skillColumns,omitempty"`
	SkipPreviewDisabled            *bool                           `json:"skipPreviewDisabled,omitempty"`
	Version                        *int                            `json:"version,omitempty"`
}

type CampaignBusinessCategoryMetrics struct {
	FailureCount *int `json:"failureCount,omitempty"`
	NeutralCount *int `json:"neutralCount,omitempty"`
	SuccessCount *int `json:"successCount,omitempty"`
}

type CampaignDiagnosticCampaignHealthState struct {
	DateEnd   *string `json:"dateEnd,omitempty"`
	DateStart *string `json:"dateStart,omitempty"`
	State     *string `json:"state,omitempty"`
}

type CampaignDiagnosticCampaignState struct {
	DateEnd     *string `json:"dateEnd,omitempty"`
	DateStart   *string `json:"dateStart,omitempty"`
	DialingMode *string `json:"dialingMode,omitempty"`
	State       *string `json:"state,omitempty"`
}

type CampaignDiagnosticConfigChange struct {
	Action *string `json:"action,omitempty"`
	Date   *string `json:"date,omitempty"`
	Field  *string `json:"field,omitempty"`
	Value  *string `json:"value,omitempty"`
}

type CampaignDiagnosticCurrentState struct {
	AlwaysRunning             *bool                               `json:"alwaysRunning,omitempty"`
	Campaign                  *AddressableEntityRef               `json:"campaign,omitempty"`
	CampaignStatus            *string                             `json:"campaignStatus,omitempty"`
	ConfigurationAlert        *bool                               `json:"configurationAlert,omitempty"`
	ConfiguredAbandonRate     *float64                            `json:"configuredAbandonRate,omitempty"`
	ConfiguredCallsPerAgent   *float64                            `json:"configuredCallsPerAgent,omitempty"`
	Date                      *string                             `json:"date,omitempty"`
	DialingMode               *string                             `json:"dialingMode,omitempty"`
	Division                  *AddressableEntityRef               `json:"division,omitempty"`
	InSchedule                *bool                               `json:"inSchedule,omitempty"`
	InSequence                *bool                               `json:"inSequence,omitempty"`
	OperationalAlert          *bool                               `json:"operationalAlert,omitempty"`
	OutboundLineCount         *int                                `json:"outboundLineCount,omitempty"`
	RelativeWeight            *int                                `json:"relativeWeight,omitempty"`
	SharedList                *bool                               `json:"sharedList,omitempty"`
	ValidationReport          *CampaignDiagnosticValidationReport `json:"validationReport,omitempty"`
	WaitingForAgents          *bool                               `json:"waitingForAgents,omitempty"`
	WaitingForContacts        *bool                               `json:"waitingForContacts,omitempty"`
	WaitingForLines           *bool                               `json:"waitingForLines,omitempty"`
	WarnMaxCallsPerAgentAlarm *bool                               `json:"warnMaxCallsPerAgentAlarm,omitempty"`
	WarnThresholdCPS          *bool                               `json:"warnThresholdCPS,omitempty"`
}

type CampaignDiagnosticCurrentStateBulkRetrieveBody struct {
	CampaignIds []string `json:"campaignIds"`
	DivisionIds []string `json:"divisionIds,omitempty"`
}

type CampaignDiagnosticCurrentStateEntityListing struct {
	Entities []*CampaignDiagnosticCurrentState `json:"entities,omitempty"`
	Total    *int64                            `json:"total,omitempty"`
}

type CampaignDiagnosticSummary struct {
	CampaignHealthStates []*CampaignDiagnosticCampaignHealthState `json:"campaignHealthStates,omitempty"`
	CampaignId           *string                                  `json:"campaignId,omitempty"`
	CampaignInfo         []*CampaignDiagnosticWindow              `json:"campaignInfo,omitempty"`
	CampaignStates       []*CampaignDiagnosticCampaignState       `json:"campaignStates,omitempty"`
	ConfigChanges        []*CampaignDiagnosticConfigChange        `json:"configChanges,omitempty"`
	DateEnd              *string                                  `json:"dateEnd,omitempty"`
	DateStart            *string                                  `json:"dateStart,omitempty"`
}

type CampaignDiagnosticUserParam struct {
	Key   *string `json:"key,omitempty"`
	Value *string `json:"value,omitempty"`
}

type CampaignDiagnosticValidationReport struct {
	ConfigurationAlertItems []*CampaignDiagnosticValidationReportItem `json:"configurationAlertItems,omitempty"`
	InfoMessageItems        []*CampaignDiagnosticValidationReportItem `json:"infoMessageItems,omitempty"`
	OperationalAlertItems   []*CampaignDiagnosticValidationReportItem `json:"operationalAlertItems,omitempty"`
}

type CampaignDiagnosticValidationReportItem struct {
	ErrorCode  *string                        `json:"errorCode,omitempty"`
	UserParams []*CampaignDiagnosticUserParam `json:"userParams,omitempty"`
}

type CampaignDiagnosticWindow struct {
	DateEnd   *string `json:"dateEnd,omitempty"`
	DateStart *string `json:"dateStart,omitempty"`
	State     *string `json:"state,omitempty"`
}

type CampaignDiagnostics struct {
	CallableContacts              *CallableContactsDiagnostic `json:"callableContacts,omitempty"`
	CampaignErrors                []*RestErrorDetail          `json:"campaignErrors,omitempty"`
	CampaignSkillStatistics       *CampaignSkillStatistics    `json:"campaignSkillStatistics,omitempty"`
	EffectiveIdleAgents           *float64                    `json:"effectiveIdleAgents,omitempty"`
	FilteredOutContactsCount      *int                        `json:"filteredOutContactsCount,omitempty"`
	IdleAgents                    *int                        `json:"idleAgents,omitempty"`
	LinesUtilization              *CampaignLinesUtilization   `json:"linesUtilization,omitempty"`
	NumberOfContactsCalled        *int64                      `json:"numberOfContactsCalled,omitempty"`
	OutstandingInteractionsCount  *int                        `json:"outstandingInteractionsCount,omitempty"`
	QueueUtilizationDiagnostic    *QueueUtilizationDiagnostic `json:"queueUtilizationDiagnostic,omitempty"`
	RuleSetDiagnostics            []*RuleSetDiagnostic        `json:"ruleSetDiagnostics,omitempty"`
	ScheduledInteractionsCount    *int                        `json:"scheduledInteractionsCount,omitempty"`
	TimeZoneRescheduledCallsCount *int                        `json:"timeZoneRescheduledCallsCount,omitempty"`
	TotalNumberOfContacts         *int64                      `json:"totalNumberOfContacts,omitempty"`
}

type CampaignDivisionView struct {
	Division *Division `json:"division,omitempty"`
	Id       *string   `json:"id,omitempty"`
	Name     *string   `json:"name,omitempty"`
	SelfUri  *string   `json:"selfUri,omitempty"`
}

type CampaignDivisionViewListing struct {
	Entities    []*CampaignDivisionView `json:"entities,omitempty"`
	FirstUri    *string                 `json:"firstUri,omitempty"`
	LastUri     *string                 `json:"lastUri,omitempty"`
	NextUri     *string                 `json:"nextUri,omitempty"`
	PageCount   *int                    `json:"pageCount,omitempty"`
	PageNumber  *int                    `json:"pageNumber,omitempty"`
	PageSize    *int                    `json:"pageSize,omitempty"`
	PreviousUri *string                 `json:"previousUri,omitempty"`
	SelfUri     *string                 `json:"selfUri,omitempty"`
	Total       *int64                  `json:"total,omitempty"`
}

type CampaignEntityListing struct {
	Entities    []*Campaign `json:"entities,omitempty"`
	FirstUri    *string     `json:"firstUri,omitempty"`
	LastUri     *string     `json:"lastUri,omitempty"`
	NextUri     *string     `json:"nextUri,omitempty"`
	PageCount   *int        `json:"pageCount,omitempty"`
	PageNumber  *int        `json:"pageNumber,omitempty"`
	PageSize    *int        `json:"pageSize,omitempty"`
	PreviousUri *string     `json:"previousUri,omitempty"`
	SelfUri     *string     `json:"selfUri,omitempty"`
	Total       *int64      `json:"total,omitempty"`
}

type CampaignInteraction struct {
	ActivePreviewCall           *bool              `json:"activePreviewCall,omitempty"`
	Agent                       *DomainEntityRef   `json:"agent,omitempty"`
	CallPlacedTime              *string            `json:"callPlacedTime,omitempty"`
	CallRoutedTime              *string            `json:"callRoutedTime,omitempty"`
	CallerAddress               *string            `json:"callerAddress,omitempty"`
	CallerName                  *string            `json:"callerName,omitempty"`
	Campaign                    *DomainEntityRef   `json:"campaign,omitempty"`
	Contact                     *DomainEntityRef   `json:"contact,omitempty"`
	Conversation                *ConversationBasic `json:"conversation,omitempty"`
	CreationTime                *string            `json:"creationTime,omitempty"`
	DestinationAddress          *string            `json:"destinationAddress,omitempty"`
	DialerSystemParticipantId   *string            `json:"dialerSystemParticipantId,omitempty"`
	DialingMode                 *string            `json:"dialingMode,omitempty"`
	Disposition                 *string            `json:"disposition,omitempty"`
	Id                          *string            `json:"id,omitempty"`
	LastActivePreviewWrapupTime *string            `json:"lastActivePreviewWrapupTime,omitempty"`
	PreviewConnectedTime        *string            `json:"previewConnectedTime,omitempty"`
	PreviewPopDeliveredTime     *string            `json:"previewPopDeliveredTime,omitempty"`
	Queue                       *DomainEntityRef   `json:"queue,omitempty"`
	Script                      *DomainEntityRef   `json:"script,omitempty"`
	Skills                      []*DomainEntityRef `json:"skills,omitempty"`
}

type CampaignInteractions struct {
	Campaign                *DomainEntityRef       `json:"campaign,omitempty"`
	InteractingInteractions []*CampaignInteraction `json:"interactingInteractions,omitempty"`
	PendingInteractions     []*CampaignInteraction `json:"pendingInteractions,omitempty"`
	PreviewingInteractions  []*CampaignInteraction `json:"previewingInteractions,omitempty"`
	ProceedingInteractions  []*CampaignInteraction `json:"proceedingInteractions,omitempty"`
	ScheduledInteractions   []*CampaignInteraction `json:"scheduledInteractions,omitempty"`
}

type CampaignLinesUtilization struct {
	AssignedOutboundLines       *int `json:"assignedOutboundLines,omitempty"`
	TotalAvailableOutboundLines *int `json:"totalAvailableOutboundLines,omitempty"`
}

type CampaignOutboundLinesAllocation struct {
	Campaign       *DomainEntityRef `json:"campaign,omitempty"`
	CampaignWeight *int             `json:"campaignWeight,omitempty"`
	LegacyWeight   *bool            `json:"legacyWeight,omitempty"`
	LinesAssigned  *int             `json:"linesAssigned,omitempty"`
}

type CampaignOutboundLinesDistribution struct {
	AvailableOutboundLines                 *int                                `json:"availableOutboundLines,omitempty"`
	Campaign                               *AddressableEntityRef               `json:"campaign,omitempty"`
	CampaignsWithDynamicallyAllocatedLines []*CampaignOutboundLinesAllocation  `json:"campaignsWithDynamicallyAllocatedLines,omitempty"`
	CampaignsWithReservedLines             []*CampaignOutboundLinesReservation `json:"campaignsWithReservedLines,omitempty"`
	MaxLineUtilization                     *float64                            `json:"maxLineUtilization,omitempty"`
	MaxOutboundLineCount                   *int                                `json:"maxOutboundLineCount,omitempty"`
	ReservedLines                          *int                                `json:"reservedLines,omitempty"`
}

type CampaignOutboundLinesReservation struct {
	Campaign      *DomainEntityRef `json:"campaign,omitempty"`
	LinesReserved *int             `json:"linesReserved,omitempty"`
}

type CampaignPatchRequest struct {
	AbandonRate                  *float64                                  `json:"abandonRate,omitempty"`
	DynamicLineBalancingSettings *DynamicLineBalancingSettingsPatchRequest `json:"dynamicLineBalancingSettings,omitempty"`
	MaxCallsPerAgent             *float64                                  `json:"maxCallsPerAgent,omitempty"`
	OutboundLineCount            *int                                      `json:"outboundLineCount,omitempty"`
	Queue                        *AddressableEntityRef                     `json:"queue,omitempty"`
}

type CampaignPerformanceData struct {
	AdjustedCallsPerAgent   *float64                            `json:"adjustedCallsPerAgent,omitempty"`
	BusinessCategoryMetrics *CampaignBusinessCategoryMetrics    `json:"businessCategoryMetrics,omitempty"`
	Campaign                *DomainEntityRef                    `json:"campaign"`
	CampaignStatus          *string                             `json:"campaignStatus,omitempty"`
	ContactRate             *CampaignPerformanceDataContactRate `json:"contactRate,omitempty"`
	DialingMode             *string                             `json:"dialingMode,omitempty"`
	Division                *AddressableEntityRef               `json:"division,omitempty"`
	EffectiveIdleAgents     *float64                            `json:"effectiveIdleAgents,omitempty"`
	IdleAgents              *int                                `json:"idleAgents,omitempty"`
	LinesUtilization        *CampaignLinesUtilization           `json:"linesUtilization,omitempty"`
	OutstandingCalls        *int                                `json:"outstandingCalls,omitempty"`
	Progress                *CampaignPerformanceDataProgress    `json:"progress,omitempty"`
	RightPartyContactsCount *int                                `json:"rightPartyContactsCount,omitempty"`
	ScheduledCalls          *int                                `json:"scheduledCalls,omitempty"`
}

type CampaignPerformanceDataContactRate struct {
	ConnectRatio *float64 `json:"connectRatio,omitempty"`
}

type CampaignPerformanceDataListing struct {
	Entities []*CampaignPerformanceData `json:"entities,omitempty"`
}

type CampaignPerformanceDataProgress struct {
	Percentage *float64 `json:"percentage,omitempty"`
}

type CampaignProgress struct {
	Campaign                 *DomainEntityRef `json:"campaign"`
	ContactList              *DomainEntityRef `json:"contactList"`
	NumberOfContactsCalled   *int64           `json:"numberOfContactsCalled,omitempty"`
	NumberOfContactsMessaged *int64           `json:"numberOfContactsMessaged,omitempty"`
	NumberOfContactsSkipped  map[string]int   `json:"numberOfContactsSkipped,omitempty"`
	Percentage               *int64           `json:"percentage,omitempty"`
	TotalNumberOfContacts    *int64           `json:"totalNumberOfContacts,omitempty"`
}

type CampaignRule struct {
	CampaignRuleActions    []*CampaignRuleAction          `json:"campaignRuleActions"`
	CampaignRuleConditions []*CampaignRuleCondition       `json:"campaignRuleConditions"`
	CampaignRuleEntities   *CampaignRuleEntities          `json:"campaignRuleEntities"`
	CampaignRuleProcessing *string                        `json:"campaignRuleProcessing,omitempty"`
	ConditionGroups        []*CampaignRuleConditionGroup  `json:"conditionGroups,omitempty"`
	DateCreated            *string                        `json:"dateCreated,omitempty"`
	DateModified           *string                        `json:"dateModified,omitempty"`
	Enabled                *bool                          `json:"enabled,omitempty"`
	ExecutionSettings      *CampaignRuleExecutionSettings `json:"executionSettings,omitempty"`
	Id                     *string                        `json:"id,omitempty"`
	MatchAnyConditions     *bool                          `json:"matchAnyConditions,omitempty"`
	Name                   string                         `json:"name"`
	SelfUri                *string                        `json:"selfUri,omitempty"`
	TimeZoneId             *string                        `json:"timeZoneId,omitempty"`
	Version                *int                           `json:"version,omitempty"`
	Warnings               []*CampaignRuleWarning         `json:"warnings,omitempty"`
}

type CampaignRuleAction struct {
	ActionType                 string                      `json:"actionType"`
	CampaignRuleActionEntities *CampaignRuleActionEntities `json:"campaignRuleActionEntities"`
	Id                         *string                     `json:"id,omitempty"`
	Parameters                 *CampaignRuleParameters     `json:"parameters,omitempty"`
}

type CampaignRuleActionEntities struct {
	Campaigns           []*DomainEntityRef `json:"campaigns,omitempty"`
	EmailCampaigns      []*DomainEntityRef `json:"emailCampaigns,omitempty"`
	Sequences           []*DomainEntityRef `json:"sequences,omitempty"`
	SmsCampaigns        []*DomainEntityRef `json:"smsCampaigns,omitempty"`
	UseTriggeringEntity *bool              `json:"useTriggeringEntity,omitempty"`
}

type CampaignRuleCampaignRunTimeSettings struct {
	IncludeWaitingTime *bool `json:"includeWaitingTime,omitempty"`
}

type CampaignRuleCampaignWaitTimeSettings struct {
	WaitType string `json:"waitType"`
}

type CampaignRuleCondition struct {
	CampaignRunTimeSettings  *CampaignRuleCampaignRunTimeSettings     `json:"campaignRunTimeSettings,omitempty"`
	CampaignWaitTimeSettings *CampaignRuleCampaignWaitTimeSettings    `json:"campaignWaitTimeSettings,omitempty"`
	ConditionType            string                                   `json:"conditionType"`
	DateTimeParameters       *CampaignRuleDateTimeConditionParameters `json:"dateTimeParameters,omitempty"`
	Id                       *string                                  `json:"id,omitempty"`
	Parameters               *CampaignRuleParameters                  `json:"parameters"`
}

type CampaignRuleConditionGroup struct {
	Conditions         []*CampaignRuleCondition `json:"conditions"`
	MatchAnyConditions bool                     `json:"matchAnyConditions"`
}

type CampaignRuleDateTimeConditionParameters struct {
	DayOfMonth     *CampaignRuleDayOfMonthParameters     `json:"dayOfMonth,omitempty"`
	DayOfWeek      *CampaignRuleDayOfWeekParameters      `json:"dayOfWeek,omitempty"`
	Inverted       *bool                                 `json:"inverted,omitempty"`
	SpecificDate   *CampaignRuleSpecificDateParameters   `json:"specificDate,omitempty"`
	TimeOfDay      *CampaignRuleTimeOfDayParameters      `json:"timeOfDay,omitempty"`
	WeekDayOfMonth *CampaignRuleWeekDayOfMonthParameters `json:"weekDayOfMonth,omitempty"`
}

type CampaignRuleDayOfMonthInterval struct {
	Max *string `json:"max,omitempty"`
	Min *string `json:"min,omitempty"`
}

type CampaignRuleDayOfMonthParameters struct {
	InSet          []string                        `json:"inSet,omitempty"`
	Interval       *CampaignRuleDayOfMonthInterval `json:"interval,omitempty"`
	ThresholdValue *string                         `json:"thresholdValue,omitempty"`
}

type CampaignRuleDayOfWeekInterval struct {
	Max *int `json:"max,omitempty"`
	Min *int `json:"min,omitempty"`
}

type CampaignRuleDayOfWeekParameters struct {
	InSet    []int                          `json:"inSet,omitempty"`
	Interval *CampaignRuleDayOfWeekInterval `json:"interval,omitempty"`
}

type CampaignRuleEntities struct {
	Campaigns      []*DomainEntityRef `json:"campaigns,omitempty"`
	EmailCampaigns []*DomainEntityRef `json:"emailCampaigns,omitempty"`
	Sequences      []*DomainEntityRef `json:"sequences,omitempty"`
	SmsCampaigns   []*DomainEntityRef `json:"smsCampaigns,omitempty"`
}

type CampaignRuleEntityListing struct {
	Entities    []*CampaignRule `json:"entities,omitempty"`
	FirstUri    *string         `json:"firstUri,omitempty"`
	LastUri     *string         `json:"lastUri,omitempty"`
	NextUri     *string         `json:"nextUri,omitempty"`
	PageCount   *int            `json:"pageCount,omitempty"`
	PageNumber  *int            `json:"pageNumber,omitempty"`
	PageSize    *int            `json:"pageSize,omitempty"`
	PreviousUri *string         `json:"previousUri,omitempty"`
	SelfUri     *string         `json:"selfUri,omitempty"`
	Total       *int64          `json:"total,omitempty"`
}

type CampaignRuleExecutionSettings struct {
	Frequency  string  `json:"frequency"`
	TimeZoneId *string `json:"timeZoneId,omitempty"`
}

type CampaignRuleParameters struct {
	AbandonRate            *float64         `json:"abandonRate,omitempty"`
	DialingMode            *string          `json:"dialingMode,omitempty"`
	EmailContentTemplate   *DomainEntityRef `json:"emailContentTemplate,omitempty"`
	EmailMessagesPerMinute *int             `json:"emailMessagesPerMinute,omitempty"`
	ForDuration            *Duration        `json:"forDuration,omitempty"`
	MaxCallsPerAgent       *float64         `json:"maxCallsPerAgent,omitempty"`
	MessagesPerMinute      *int             `json:"messagesPerMinute,omitempty"`
	Operator               *string          `json:"operator,omitempty"`
	OutboundLineCount      *int             `json:"outboundLineCount,omitempty"`
	Priority               *string          `json:"priority,omitempty"`
	Queue                  *DomainEntityRef `json:"queue,omitempty"`
	RelativeWeight         *int             `json:"relativeWeight,omitempty"`
	SmsContentTemplate     *DomainEntityRef `json:"smsContentTemplate,omitempty"`
	SmsMessagesPerMinute   *int             `json:"smsMessagesPerMinute,omitempty"`
	Value                  *string          `json:"value,omitempty"`
}

type CampaignRuleSpecificDateInterval struct {
	Max *string `json:"max,omitempty"`
	Min *string `json:"min,omitempty"`
}

type CampaignRuleSpecificDateParameters struct {
	IncludeYear    *bool                             `json:"includeYear,omitempty"`
	Interval       *CampaignRuleSpecificDateInterval `json:"interval,omitempty"`
	ThresholdValue *string                           `json:"thresholdValue,omitempty"`
}

type CampaignRuleTimeOfDayInterval struct {
	Max *string `json:"max,omitempty"`
	Min *string `json:"min,omitempty"`
}

type CampaignRuleTimeOfDayParameters struct {
	Interval       *CampaignRuleTimeOfDayInterval `json:"interval,omitempty"`
	ThresholdValue *string                        `json:"thresholdValue,omitempty"`
}

type CampaignRuleWarning struct {
	Code    string                         `json:"code"`
	Message string                         `json:"message"`
	Params  *CampaignRuleWarningParameters `json:"params,omitempty"`
}

type CampaignRuleWarningParameters struct {
	ActionId      *string `json:"actionId,omitempty"`
	ActionType    *string `json:"actionType,omitempty"`
	ConditionId   *string `json:"conditionId,omitempty"`
	ConditionType *string `json:"conditionType,omitempty"`
}

type CampaignRuleWeekDayOfMonth struct {
	DayOfWeek  int  `json:"dayOfWeek"`
	Month      *int `json:"month,omitempty"`
	Occurrence *int `json:"occurrence,omitempty"`
}

type CampaignRuleWeekDayOfMonthInterval struct {
	Max *CampaignRuleWeekDayOfMonth `json:"max"`
	Min *CampaignRuleWeekDayOfMonth `json:"min"`
}

type CampaignRuleWeekDayOfMonthParameters struct {
	Interval       *CampaignRuleWeekDayOfMonthInterval `json:"interval,omitempty"`
	ThresholdValue *CampaignRuleWeekDayOfMonth         `json:"thresholdValue,omitempty"`
}

type CampaignSchedule struct {
	Campaign     *DivisionedDomainEntityRef `json:"campaign"`
	DateCreated  *string                    `json:"dateCreated,omitempty"`
	DateModified *string                    `json:"dateModified,omitempty"`
	Id           *string                    `json:"id,omitempty"`
	Intervals    []*ScheduleInterval        `json:"intervals"`
	Name         *string                    `json:"name,omitempty"`
	Recurrences  []*Reoccurrence            `json:"recurrences,omitempty"`
	SelfUri      *string                    `json:"selfUri,omitempty"`
	TimeZone     *string                    `json:"timeZone,omitempty"`
	Version      *int                       `json:"version,omitempty"`
}

type CampaignSequence struct {
	Campaigns       []*DomainEntityRef `json:"campaigns"`
	CurrentCampaign int                `json:"currentCampaign"`
	DateCreated     *string            `json:"dateCreated,omitempty"`
	DateModified    *string            `json:"dateModified,omitempty"`
	Id              *string            `json:"id,omitempty"`
	Name            *string            `json:"name,omitempty"`
	Repeat          *bool              `json:"repeat,omitempty"`
	SelfUri         *string            `json:"selfUri,omitempty"`
	Status          string             `json:"status"`
	StopMessage     *string            `json:"stopMessage,omitempty"`
	Version         *int               `json:"version,omitempty"`
}

type CampaignSequenceEntityListing struct {
	Entities    []*CampaignSequence `json:"entities,omitempty"`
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

type CampaignSkillStatistics struct {
	EligibleSkilledAgents *int `json:"eligibleSkilledAgents,omitempty"`
	SkillCombinations     *int `json:"skillCombinations,omitempty"`
}

type CampaignStats struct {
	AdjustedCallsPerAgent    *float64                         `json:"adjustedCallsPerAgent,omitempty"`
	BusinessCategoryMetrics  *CampaignBusinessCategoryMetrics `json:"businessCategoryMetrics,omitempty"`
	ContactRate              *ConnectRate                     `json:"contactRate,omitempty"`
	EffectiveIdleAgents      *float64                         `json:"effectiveIdleAgents,omitempty"`
	FilteredOutContactsCount *int                             `json:"filteredOutContactsCount,omitempty"`
	IdleAgents               *int                             `json:"idleAgents,omitempty"`
	LinesUtilization         *CampaignLinesUtilization        `json:"linesUtilization,omitempty"`
	OutstandingCalls         *int                             `json:"outstandingCalls,omitempty"`
	RightPartyContactsCount  *int                             `json:"rightPartyContactsCount,omitempty"`
	ScheduledCalls           *int                             `json:"scheduledCalls,omitempty"`
	TimeZoneRescheduledCalls *int                             `json:"timeZoneRescheduledCalls,omitempty"`
	ValidAttempts            *int                             `json:"validAttempts,omitempty"`
}

type CampaignTimeSlot struct {
	Day       int    `json:"day"`
	StartTime string `json:"startTime"`
	StopTime  string `json:"stopTime"`
}

type CannedResponseLibraries struct {
	LibraryIds []string `json:"libraryIds,omitempty"`
	Mode       *string  `json:"mode,omitempty"`
}

type Chat struct {
	JabberId *string `json:"jabberId,omitempty"`
}

type Cobrowsesession struct {
	AfterCallWork         *AfterCallWork `json:"afterCallWork,omitempty"`
	AfterCallWorkRequired *bool          `json:"afterCallWorkRequired,omitempty"`
	CobrowseRole          *string        `json:"cobrowseRole,omitempty"`
	CobrowseSessionId     *string        `json:"cobrowseSessionId,omitempty"`
	ConnectedTime         *string        `json:"connectedTime,omitempty"`
	Controlling           []string       `json:"controlling,omitempty"`
	DisconnectType        *string        `json:"disconnectType,omitempty"`
	DisconnectedTime      *string        `json:"disconnectedTime,omitempty"`
	Id                    *string        `json:"id,omitempty"`
	InitialState          *string        `json:"initialState,omitempty"`
	PeerId                *string        `json:"peerId,omitempty"`
	Provider              *string        `json:"provider,omitempty"`
	ProviderEventTime     *string        `json:"providerEventTime,omitempty"`
	Segments              []*Segment     `json:"segments,omitempty"`
	Self                  *Address       `json:"self,omitempty"`
	StartAlertingTime     *string        `json:"startAlertingTime,omitempty"`
	State                 *string        `json:"state,omitempty"`
	ViewerUrl             *string        `json:"viewerUrl,omitempty"`
	Wrapup                *Wrapup        `json:"wrapup,omitempty"`
}

type Column struct {
	ColumnName    *string `json:"columnName,omitempty"`
	ColumnNumber  *int    `json:"columnNumber,omitempty"`
	Length        *int    `json:"length,omitempty"`
	StartPosition *int    `json:"startPosition,omitempty"`
}

type ColumnDataTypeSpecification struct {
	ColumnDataType *string `json:"columnDataType,omitempty"`
	ColumnName     *string `json:"columnName,omitempty"`
	Max            *int    `json:"max,omitempty"`
	MaxLength      *int    `json:"maxLength,omitempty"`
	Min            *int    `json:"min,omitempty"`
}

type ColumnStatus struct {
	Contactable *bool `json:"contactable,omitempty"`
}

type CommonCampaign struct {
	Division  *Division `json:"division,omitempty"`
	Id        *string   `json:"id,omitempty"`
	MediaType *string   `json:"mediaType,omitempty"`
	Name      *string   `json:"name,omitempty"`
	SelfUri   *string   `json:"selfUri,omitempty"`
}

type CommonCampaignDivisionView struct {
	Division  *Division `json:"division,omitempty"`
	Id        *string   `json:"id,omitempty"`
	MediaType *string   `json:"mediaType,omitempty"`
	Name      *string   `json:"name,omitempty"`
	SelfUri   *string   `json:"selfUri,omitempty"`
}

type CommonCampaignDivisionViewEntityListing struct {
	Entities    []*CommonCampaignDivisionView `json:"entities,omitempty"`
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

type CommonCampaignEntityListing struct {
	Entities    []*CommonCampaign `json:"entities,omitempty"`
	FirstUri    *string           `json:"firstUri,omitempty"`
	LastUri     *string           `json:"lastUri,omitempty"`
	NextUri     *string           `json:"nextUri,omitempty"`
	PageCount   *int              `json:"pageCount,omitempty"`
	PageNumber  *int              `json:"pageNumber,omitempty"`
	PageSize    *int              `json:"pageSize,omitempty"`
	PreviousUri *string           `json:"previousUri,omitempty"`
	SelfUri     *string           `json:"selfUri,omitempty"`
	Total       *int64            `json:"total,omitempty"`
}

type Condition struct {
	AgentWrapupField                       *string                                  `json:"agentWrapupField,omitempty"`
	AttributeName                          *string                                  `json:"attributeName,omitempty"`
	CallAnalysisResultField                *string                                  `json:"callAnalysisResultField,omitempty"`
	Codes                                  []string                                 `json:"codes,omitempty"`
	ContactColumnToDataActionFieldMappings []*ContactColumnToDataActionFieldMapping `json:"contactColumnToDataActionFieldMappings,omitempty"`
	ContactIdField                         *string                                  `json:"contactIdField,omitempty"`
	DataAction                             *DomainEntityRef                         `json:"dataAction,omitempty"`
	DataNotFoundResolution                 *bool                                    `json:"dataNotFoundResolution,omitempty"`
	Inverted                               *bool                                    `json:"inverted,omitempty"`
	MatchAnyConditions                     *bool                                    `json:"matchAnyConditions,omitempty"`
	Operator                               *string                                  `json:"operator,omitempty"`
	Predicates                             []*DataActionConditionPredicate          `json:"predicates,omitempty"`
	Property                               *string                                  `json:"property,omitempty"`
	PropertyType                           *string                                  `json:"propertyType,omitempty"`
	SubConditions                          []*TimeAndDateSubCondition               `json:"subConditions,omitempty"`
	TimeZoneId                             *string                                  `json:"timeZoneId,omitempty"`
	Type                                   *string                                  `json:"type,omitempty"`
	Value                                  *string                                  `json:"value,omitempty"`
	ValueType                              *string                                  `json:"valueType,omitempty"`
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

type ConfigurationOverrides struct {
	Priority *bool `json:"priority,omitempty"`
}

type ConnectRate struct {
	Attempts     *int64   `json:"attempts,omitempty"`
	ConnectRatio *float64 `json:"connectRatio,omitempty"`
	Connects     *int64   `json:"connects,omitempty"`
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

type ContactAddressConditionSettings struct {
	Operator string `json:"operator"`
	Value    string `json:"value"`
}

type ContactAddressTypeConditionSettings struct {
	Operator string `json:"operator"`
	Value    string `json:"value"`
}

type ContactBulkEditRequest struct {
	Contact             *DialerContact             `json:"contact,omitempty"`
	ContactIds          []string                   `json:"contactIds,omitempty"`
	ContactListFilterId *string                    `json:"contactListFilterId,omitempty"`
	Criteria            *ContactBulkSearchCriteria `json:"criteria,omitempty"`
	GenerateDownloadURI *bool                      `json:"generateDownloadURI,omitempty"`
}

type ContactBulkSearchCriteria struct {
	Clauses    []*ContactListFilterClause `json:"clauses,omitempty"`
	FilterType *string                    `json:"filterType,omitempty"`
}

type ContactBulkSearchParameters struct {
	ContactListFilterId *string                    `json:"contactListFilterId,omitempty"`
	Criteria            *ContactBulkSearchCriteria `json:"criteria,omitempty"`
	GenerateDownloadURI *bool                      `json:"generateDownloadURI,omitempty"`
}

type ContactCallbackRequest struct {
	CampaignId    string `json:"campaignId"`
	ContactId     string `json:"contactId"`
	ContactListId string `json:"contactListId"`
	PhoneColumn   string `json:"phoneColumn"`
	Schedule      string `json:"schedule"`
}

type ContactColumnConditionSettings struct {
	ColumnName string `json:"columnName"`
	Operator   string `json:"operator"`
	Value      string `json:"value"`
	ValueType  string `json:"valueType"`
}

type ContactColumnTimeZone struct {
	ColumnType *string `json:"columnType,omitempty"`
	TimeZone   *string `json:"timeZone,omitempty"`
}

type ContactColumnToDataActionFieldMapping struct {
	ContactColumnName string `json:"contactColumnName"`
	DataActionField   string `json:"dataActionField"`
}

type ContactList struct {
	AttemptLimits                *DomainEntityRef               `json:"attemptLimits,omitempty"`
	AutomaticTimeZoneMapping     *bool                          `json:"automaticTimeZoneMapping,omitempty"`
	ColumnDataTypeSpecifications []*ColumnDataTypeSpecification `json:"columnDataTypeSpecifications,omitempty"`
	ColumnNames                  []string                       `json:"columnNames"`
	DateCreated                  *string                        `json:"dateCreated,omitempty"`
	DateExpiration               *string                        `json:"dateExpiration,omitempty"`
	DateModified                 *string                        `json:"dateModified,omitempty"`
	Division                     *DomainEntityRef               `json:"division,omitempty"`
	EmailColumns                 []*EmailColumn                 `json:"emailColumns,omitempty"`
	Id                           *string                        `json:"id,omitempty"`
	ImportStatus                 *ImportStatus                  `json:"importStatus,omitempty"`
	Name                         *string                        `json:"name,omitempty"`
	PhoneColumns                 []*ContactPhoneNumberColumn    `json:"phoneColumns,omitempty"`
	PreviewModeAcceptedValues    []string                       `json:"previewModeAcceptedValues,omitempty"`
	PreviewModeColumnName        *string                        `json:"previewModeColumnName,omitempty"`
	RetentionDays                *int                           `json:"retentionDays,omitempty"`
	RetentionType                *string                        `json:"retentionType,omitempty"`
	SelfUri                      *string                        `json:"selfUri,omitempty"`
	Size                         *int64                         `json:"size,omitempty"`
	TimeZone                     *string                        `json:"timeZone,omitempty"`
	TrimWhitespace               *bool                          `json:"trimWhitespace,omitempty"`
	Version                      *int                           `json:"version,omitempty"`
	WhatsAppColumns              []*WhatsAppColumn              `json:"whatsAppColumns,omitempty"`
	ZipCodeColumnName            *string                        `json:"zipCodeColumnName,omitempty"`
}

type ContactListDivisionView struct {
	ColumnNames     []string                    `json:"columnNames"`
	Division        *Division                   `json:"division,omitempty"`
	EmailColumns    []*EmailColumn              `json:"emailColumns,omitempty"`
	Id              *string                     `json:"id,omitempty"`
	ImportStatus    *ImportStatus               `json:"importStatus,omitempty"`
	Name            *string                     `json:"name,omitempty"`
	PhoneColumns    []*ContactPhoneNumberColumn `json:"phoneColumns,omitempty"`
	SelfUri         *string                     `json:"selfUri,omitempty"`
	Size            *int64                      `json:"size,omitempty"`
	WhatsAppColumns []*WhatsAppColumn           `json:"whatsAppColumns,omitempty"`
}

type ContactListDivisionViewListing struct {
	Entities    []*ContactListDivisionView `json:"entities,omitempty"`
	FirstUri    *string                    `json:"firstUri,omitempty"`
	LastUri     *string                    `json:"lastUri,omitempty"`
	NextUri     *string                    `json:"nextUri,omitempty"`
	PageCount   *int                       `json:"pageCount,omitempty"`
	PageNumber  *int                       `json:"pageNumber,omitempty"`
	PageSize    *int                       `json:"pageSize,omitempty"`
	PreviousUri *string                    `json:"previousUri,omitempty"`
	SelfUri     *string                    `json:"selfUri,omitempty"`
	Total       *int64                     `json:"total,omitempty"`
}

type ContactListEntityListing struct {
	Entities    []*ContactList `json:"entities,omitempty"`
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

type ContactListFilter struct {
	Clauses             []*ContactListFilterClause `json:"clauses,omitempty"`
	ContactList         *DomainEntityRef           `json:"contactList,omitempty"`
	ContactListTemplate *DomainEntityRef           `json:"contactListTemplate,omitempty"`
	DateCreated         *string                    `json:"dateCreated,omitempty"`
	DateModified        *string                    `json:"dateModified,omitempty"`
	FilterType          *string                    `json:"filterType,omitempty"`
	Id                  *string                    `json:"id,omitempty"`
	Name                string                     `json:"name"`
	SelfUri             *string                    `json:"selfUri,omitempty"`
	SourceType          *string                    `json:"sourceType,omitempty"`
	Version             *int                       `json:"version,omitempty"`
}

type ContactListFilterBulkRetrieveBody struct {
	Ids []string `json:"ids"`
}

type ContactListFilterClause struct {
	FilterType *string                       `json:"filterType,omitempty"`
	Predicates []*ContactListFilterPredicate `json:"predicates,omitempty"`
}

type ContactListFilterEntityListing struct {
	Entities    []*ContactListFilter `json:"entities,omitempty"`
	FirstUri    *string              `json:"firstUri,omitempty"`
	LastUri     *string              `json:"lastUri,omitempty"`
	NextUri     *string              `json:"nextUri,omitempty"`
	PageCount   *int                 `json:"pageCount,omitempty"`
	PageNumber  *int                 `json:"pageNumber,omitempty"`
	PageSize    *int                 `json:"pageSize,omitempty"`
	PreviousUri *string              `json:"previousUri,omitempty"`
	SelfUri     *string              `json:"selfUri,omitempty"`
	Total       *int64               `json:"total,omitempty"`
}

type ContactListFilterPredicate struct {
	Column     *string                 `json:"column,omitempty"`
	ColumnType *string                 `json:"columnType,omitempty"`
	Inverted   *bool                   `json:"inverted,omitempty"`
	Operator   *string                 `json:"operator,omitempty"`
	Range      *ContactListFilterRange `json:"range,omitempty"`
	Value      *string                 `json:"value,omitempty"`
}

type ContactListFilterRange struct {
	InSet        []string `json:"inSet,omitempty"`
	Max          *string  `json:"max,omitempty"`
	MaxInclusive *bool    `json:"maxInclusive,omitempty"`
	Min          *string  `json:"min,omitempty"`
	MinInclusive *bool    `json:"minInclusive,omitempty"`
}

type ContactListTemplate struct {
	AttemptLimits                *DomainEntityRef               `json:"attemptLimits,omitempty"`
	AutomaticTimeZoneMapping     *bool                          `json:"automaticTimeZoneMapping,omitempty"`
	ColumnDataTypeSpecifications []*ColumnDataTypeSpecification `json:"columnDataTypeSpecifications,omitempty"`
	ColumnNames                  []string                       `json:"columnNames"`
	DateCreated                  *string                        `json:"dateCreated,omitempty"`
	DateModified                 *string                        `json:"dateModified,omitempty"`
	EmailColumns                 []*EmailColumn                 `json:"emailColumns,omitempty"`
	Id                           *string                        `json:"id,omitempty"`
	Name                         *string                        `json:"name,omitempty"`
	PhoneColumns                 []*ContactPhoneNumberColumn    `json:"phoneColumns,omitempty"`
	PreviewModeAcceptedValues    []string                       `json:"previewModeAcceptedValues,omitempty"`
	PreviewModeColumnName        *string                        `json:"previewModeColumnName,omitempty"`
	RetentionDays                *int                           `json:"retentionDays,omitempty"`
	RetentionType                *string                        `json:"retentionType,omitempty"`
	SelfUri                      *string                        `json:"selfUri,omitempty"`
	TimeZone                     *string                        `json:"timeZone,omitempty"`
	TrimWhitespace               *bool                          `json:"trimWhitespace,omitempty"`
	Version                      *int                           `json:"version,omitempty"`
	WhatsAppColumns              []*WhatsAppColumn              `json:"whatsAppColumns,omitempty"`
	ZipCodeColumnName            *string                        `json:"zipCodeColumnName,omitempty"`
}

type ContactListTemplateBulkRetrieveBody struct {
	Ids []string `json:"ids"`
}

type ContactListTemplateEntityListing struct {
	Entities    []*ContactListTemplate `json:"entities,omitempty"`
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

type ContactListUploadUrlRequest struct {
	ClearSystemData                 *bool   `json:"clearSystemData,omitempty"`
	ContactIdName                   *string `json:"contactIdName,omitempty"`
	ContentType                     string  `json:"contentType"`
	DivisionIdForTargetContactLists *string `json:"divisionIdForTargetContactLists,omitempty"`
	FileSpecificationTemplateId     *string `json:"fileSpecificationTemplateId,omitempty"`
	Id                              *string `json:"id,omitempty"`
	ImportTemplateId                *string `json:"importTemplateId,omitempty"`
	ListNamePrefix                  *string `json:"listNamePrefix,omitempty"`
	RetentionDateExpirationColumn   *string `json:"retentionDateExpirationColumn,omitempty"`
	RetentionDaysColumn             *string `json:"retentionDaysColumn,omitempty"`
	RetentionTypeColumn             *string `json:"retentionTypeColumn,omitempty"`
	SignedUrlTimeoutSeconds         *int    `json:"signedUrlTimeoutSeconds,omitempty"`
}

type ContactListingRequest struct {
	ContactListFilterId *string                    `json:"contactListFilterId,omitempty"`
	ContactSorts        []*ContactSort             `json:"contactSorts,omitempty"`
	Criteria            *ContactBulkSearchCriteria `json:"criteria,omitempty"`
	PageNumber          int                        `json:"pageNumber"`
	PageSize            int                        `json:"pageSize"`
}

type ContactListingResponse struct {
	ContactsCount *int64           `json:"contactsCount,omitempty"`
	Entities      []*DialerContact `json:"entities,omitempty"`
	FirstUri      *string          `json:"firstUri,omitempty"`
	LastUri       *string          `json:"lastUri,omitempty"`
	NextUri       *string          `json:"nextUri,omitempty"`
	PageCount     *int             `json:"pageCount,omitempty"`
	PageNumber    *int             `json:"pageNumber,omitempty"`
	PageSize      *int             `json:"pageSize,omitempty"`
	PreviousUri   *string          `json:"previousUri,omitempty"`
	SelfUri       *string          `json:"selfUri,omitempty"`
	Total         *int64           `json:"total,omitempty"`
}

type ContactListsBulkEditRequest struct {
	ContactList    *ContactList `json:"contactList,omitempty"`
	ContactListIds []string     `json:"contactListIds,omitempty"`
}

type ContactListsBulkEditResponse struct {
	ErrorCount   *int                                                                  `json:"errorCount,omitempty"`
	ErrorIndexes []int                                                                 `json:"errorIndexes,omitempty"`
	Results      []*BulkResponseResultContactListContactListBulkEntityErrorContactList `json:"results,omitempty"`
}

type ContactPhoneNumberColumn struct {
	CallableTimeColumn     *string `json:"callableTimeColumn,omitempty"`
	CallableTimeColumnName *string `json:"callableTimeColumnName,omitempty"`
	ColumnName             string  `json:"columnName"`
	Type                   string  `json:"type"`
}

type ContactSearchCountRequest struct {
	ContactListFilterId *string                    `json:"contactListFilterId,omitempty"`
	Criteria            *ContactBulkSearchCriteria `json:"criteria,omitempty"`
}

type ContactSearchCountResponse struct {
	FilteredContacts *int64 `json:"filteredContacts,omitempty"`
}

type ContactSort struct {
	Direction *string `json:"direction,omitempty"`
	FieldName *string `json:"fieldName,omitempty"`
	Numeric   *bool   `json:"numeric,omitempty"`
}

type ContactableStatus struct {
	ColumnStatus map[string]*ColumnStatus `json:"columnStatus,omitempty"`
	Contactable  *bool                    `json:"contactable,omitempty"`
}

type ContactsBulkOperationJob struct {
	CompletedRecords *int64     `json:"completedRecords,omitempty"`
	DownloadURI      *string    `json:"downloadURI,omitempty"`
	FailureReason    *ErrorInfo `json:"failureReason,omitempty"`
	Id               *string    `json:"id,omitempty"`
	PercentComplete  *int       `json:"percentComplete,omitempty"`
	SelfUri          *string    `json:"selfUri,omitempty"`
	State            *string    `json:"state,omitempty"`
	TotalRecords     *int64     `json:"totalRecords,omitempty"`
	Type             *string    `json:"type,omitempty"`
}

type ContactsBulkOperationJobListing struct {
	Entities []*ContactsBulkOperationJob `json:"entities,omitempty"`
	SelfUri  *string                     `json:"selfUri,omitempty"`
	Total    *int64                      `json:"total,omitempty"`
}

type ContactsExportRequest struct {
	ContactIds          []string                   `json:"contactIds,omitempty"`
	ContactListFilterId *string                    `json:"contactListFilterId,omitempty"`
	Criteria            *ContactBulkSearchCriteria `json:"criteria,omitempty"`
}

type ConversationBasic struct {
	Divisions          []*ConversationDivisionMembership `json:"divisions,omitempty"`
	EndTime            *string                           `json:"endTime,omitempty"`
	ExternalTag        *string                           `json:"externalTag,omitempty"`
	Id                 *string                           `json:"id,omitempty"`
	InactivityTimeout  *string                           `json:"inactivityTimeout,omitempty"`
	Name               *string                           `json:"name,omitempty"`
	Participants       []*ParticipantBasic               `json:"participants,omitempty"`
	SecurePause        *bool                             `json:"securePause,omitempty"`
	SelfUri            *string                           `json:"selfUri,omitempty"`
	StartTime          string                            `json:"startTime"`
	UtilizationLabelId *string                           `json:"utilizationLabelId,omitempty"`
}

type ConversationChat struct {
	AfterCallWork         *AfterCallWork                  `json:"afterCallWork,omitempty"`
	AfterCallWorkRequired *bool                           `json:"afterCallWorkRequired,omitempty"`
	AvatarImageUrl        *string                         `json:"avatarImageUrl,omitempty"`
	ConnectedTime         *string                         `json:"connectedTime,omitempty"`
	Direction             *string                         `json:"direction,omitempty"`
	DisconnectType        *string                         `json:"disconnectType,omitempty"`
	DisconnectedTime      *string                         `json:"disconnectedTime,omitempty"`
	Held                  *bool                           `json:"held,omitempty"`
	Id                    *string                         `json:"id,omitempty"`
	InitialState          *string                         `json:"initialState,omitempty"`
	JourneyContext        *JourneyContext                 `json:"journeyContext,omitempty"`
	PeerId                *string                         `json:"peerId,omitempty"`
	Provider              *string                         `json:"provider,omitempty"`
	QueueMediaSettings    *ConversationQueueMediaSettings `json:"queueMediaSettings,omitempty"`
	RecordingId           *string                         `json:"recordingId,omitempty"`
	RoomId                *string                         `json:"roomId,omitempty"`
	ScriptId              *string                         `json:"scriptId,omitempty"`
	Segments              []*Segment                      `json:"segments,omitempty"`
	StartAlertingTime     *string                         `json:"startAlertingTime,omitempty"`
	StartHoldTime         *string                         `json:"startHoldTime,omitempty"`
	State                 *string                         `json:"state,omitempty"`
	Wrapup                *Wrapup                         `json:"wrapup,omitempty"`
}

type ConversationDivisionMembership struct {
	Division *DomainEntityRef     `json:"division,omitempty"`
	Entities []*DivisionEntityRef `json:"entities,omitempty"`
}

type ConversationMessageMetadata struct {
	Content []*ConversationMessageMetadataContent `json:"content,omitempty"`
	Events  []*ConversationMessageMetadataEvent   `json:"events,omitempty"`
	Type    *string                               `json:"type,omitempty"`
}

type ConversationMessageMetadataContent struct {
	ContentType *string `json:"contentType,omitempty"`
	SubType     *string `json:"subType,omitempty"`
}

type ConversationMessageMetadataEvent struct {
	EventType *string `json:"eventType,omitempty"`
	SubType   *string `json:"subType,omitempty"`
}

type ConversationQueueMediaSettings struct {
	AlertingTimeoutSeconds       *int     `json:"alertingTimeoutSeconds,omitempty"`
	AutoAnswerAlertToneSeconds   *float64 `json:"autoAnswerAlertToneSeconds,omitempty"`
	EnableAutoAnswer             *bool    `json:"enableAutoAnswer,omitempty"`
	ManualAnswerAlertToneSeconds *float64 `json:"manualAnswerAlertToneSeconds,omitempty"`
}

type ConversationReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type ConversationRoutingData struct {
	Label             *string                 `json:"label,omitempty"`
	Language          *AddressableEntityRef   `json:"language,omitempty"`
	Priority          *int                    `json:"priority,omitempty"`
	Queue             *AddressableEntityRef   `json:"queue,omitempty"`
	ScoredAgents      []*ScoredAgent          `json:"scoredAgents,omitempty"`
	SkillExpression   *string                 `json:"skillExpression,omitempty"`
	SkillExpressionId *string                 `json:"skillExpressionId,omitempty"`
	Skills            []*AddressableEntityRef `json:"skills,omitempty"`
}

type DNCListUploadUrlRequest struct {
	ContentType              string  `json:"contentType"`
	CustomExclusionColumns   *string `json:"customExclusionColumns,omitempty"`
	EmailColumns             *string `json:"emailColumns,omitempty"`
	ExpirationDateTimeColumn *string `json:"expirationDateTimeColumn,omitempty"`
	Id                       string  `json:"id"`
	PhoneColumns             *string `json:"phoneColumns,omitempty"`
	SignedUrlTimeoutSeconds  *int    `json:"signedUrlTimeoutSeconds,omitempty"`
	WhatsAppColumns          *string `json:"whatsAppColumns,omitempty"`
}

type DataActionConditionPredicate struct {
	ComparisonValue              string `json:"comparisonValue"`
	Inverted                     bool   `json:"inverted"`
	OutputField                  string `json:"outputField"`
	OutputFieldMissingResolution bool   `json:"outputFieldMissingResolution"`
	OutputOperator               string `json:"outputOperator"`
}

type DataActionConditionSettings struct {
	ContactColumnToDataActionFieldMappings []*DataActionContactColumnFieldMapping `json:"contactColumnToDataActionFieldMappings,omitempty"`
	ContactIdField                         *string                                `json:"contactIdField,omitempty"`
	DataActionId                           string                                 `json:"dataActionId"`
	DataNotFoundResolution                 bool                                   `json:"dataNotFoundResolution"`
	Predicates                             []*DigitalDataActionConditionPredicate `json:"predicates,omitempty"`
}

type DataActionContactColumnFieldMapping struct {
	ContactColumnName string `json:"contactColumnName"`
	DataActionField   string `json:"dataActionField"`
}

type DefaultAnswer struct {
	Id            *string `json:"id,omitempty"`
	NotApplicable *bool   `json:"notApplicable,omitempty"`
}

type DefaultAnswersTo struct {
	HighestScore  *bool `json:"highestScore,omitempty"`
	LowestScore   *bool `json:"lowestScore,omitempty"`
	NotApplicable *bool `json:"notApplicable,omitempty"`
	UserDefined   *bool `json:"userDefined,omitempty"`
}

type Detail struct {
	EntityId   *string `json:"entityId,omitempty"`
	EntityName *string `json:"entityName,omitempty"`
	ErrorCode  *string `json:"errorCode,omitempty"`
	FieldName  *string `json:"fieldName,omitempty"`
}

type DiagnosticsSettings struct {
	ReportLowMaxCallsPerAgentAlert *bool `json:"reportLowMaxCallsPerAgentAlert,omitempty"`
}

type DialerAction struct {
	ActionTypeName                         string                                   `json:"actionTypeName"`
	AgentWrapupField                       *string                                  `json:"agentWrapupField,omitempty"`
	CallAnalysisResultField                *string                                  `json:"callAnalysisResultField,omitempty"`
	ContactColumnToDataActionFieldMappings []*ContactColumnToDataActionFieldMapping `json:"contactColumnToDataActionFieldMappings,omitempty"`
	ContactIdField                         *string                                  `json:"contactIdField,omitempty"`
	DataAction                             *DomainEntityRef                         `json:"dataAction,omitempty"`
	Properties                             map[string]string                        `json:"properties,omitempty"`
	Type                                   string                                   `json:"type"`
	UpdateOption                           *string                                  `json:"updateOption,omitempty"`
}

type DialerContact struct {
	CallRecords               map[string]*CallRecord            `json:"callRecords,omitempty"`
	Callable                  *bool                             `json:"callable,omitempty"`
	ConfigurationOverrides    *ConfigurationOverrides           `json:"configurationOverrides,omitempty"`
	ContactColumnTimeZones    map[string]*ContactColumnTimeZone `json:"contactColumnTimeZones,omitempty"`
	ContactListId             string                            `json:"contactListId"`
	ContactableStatus         map[string]*ContactableStatus     `json:"contactableStatus,omitempty"`
	Data                      map[string]string                 `json:"data"`
	DateCreated               *string                           `json:"dateCreated,omitempty"`
	DateExpiration            *string                           `json:"dateExpiration,omitempty"`
	Id                        *string                           `json:"id,omitempty"`
	LatestEmailEvaluations    map[string]*MessageEvaluation     `json:"latestEmailEvaluations,omitempty"`
	LatestSmsEvaluations      map[string]*MessageEvaluation     `json:"latestSmsEvaluations,omitempty"`
	LatestWhatsAppEvaluations map[string]*MessageEvaluation     `json:"latestWhatsAppEvaluations,omitempty"`
	Name                      *string                           `json:"name,omitempty"`
	PhoneNumberStatus         map[string]*PhoneNumberStatus     `json:"phoneNumberStatus,omitempty"`
	RetentionDays             *int                              `json:"retentionDays,omitempty"`
	RetentionType             *string                           `json:"retentionType,omitempty"`
	SelfUri                   *string                           `json:"selfUri,omitempty"`
}

type DialerEventEntityListing struct {
	Entities    []*EventLog `json:"entities,omitempty"`
	FirstUri    *string     `json:"firstUri,omitempty"`
	LastUri     *string     `json:"lastUri,omitempty"`
	NextUri     *string     `json:"nextUri,omitempty"`
	PageCount   *int        `json:"pageCount,omitempty"`
	PageNumber  *int        `json:"pageNumber,omitempty"`
	PageSize    *int        `json:"pageSize,omitempty"`
	PreviousUri *string     `json:"previousUri,omitempty"`
	SelfUri     *string     `json:"selfUri,omitempty"`
	Total       *int64      `json:"total,omitempty"`
}

type DialerPreview struct {
	CallbackAutoAnswer *bool                `json:"callbackAutoAnswer,omitempty"`
	CampaignId         *string              `json:"campaignId,omitempty"`
	ContactId          *string              `json:"contactId,omitempty"`
	ContactListId      *string              `json:"contactListId,omitempty"`
	Id                 *string              `json:"id,omitempty"`
	PhoneNumberColumns []*PhoneNumberColumn `json:"phoneNumberColumns,omitempty"`
}

type DialerRule struct {
	Actions    []*DialerAction `json:"actions,omitempty"`
	Category   string          `json:"category"`
	Conditions []*Condition    `json:"conditions"`
	Id         *string         `json:"id,omitempty"`
	Name       string          `json:"name"`
	Order      *int            `json:"order,omitempty"`
}

type DigitalAction struct {
	AppendToDncActionSettings                     *AppendToDncActionSettings                     `json:"appendToDncActionSettings,omitempty"`
	DoNotSendActionSettings                       *DoNotSendActionSettings                       `json:"doNotSendActionSettings,omitempty"`
	MarkContactAddressUncontactableActionSettings *MarkContactAddressUncontactableActionSettings `json:"markContactAddressUncontactableActionSettings,omitempty"`
	MarkContactUncontactableActionSettings        *MarkContactUncontactableActionSettings        `json:"markContactUncontactableActionSettings,omitempty"`
	SetContentTemplateActionSettings              *SetContentTemplateActionSettings              `json:"setContentTemplateActionSettings,omitempty"`
	SetSmsPhoneNumberActionSettings               *SetSmsPhoneNumberActionSettings               `json:"setSmsPhoneNumberActionSettings,omitempty"`
	SetWhatsAppIntegrationActionSettings          *SetWhatsAppIntegrationActionSettings          `json:"setWhatsAppIntegrationActionSettings,omitempty"`
	UpdateContactColumnActionSettings             *UpdateContactColumnActionSettings             `json:"updateContactColumnActionSettings,omitempty"`
}

type DigitalCondition struct {
	ContactAddressConditionSettings      *ContactAddressConditionSettings      `json:"contactAddressConditionSettings,omitempty"`
	ContactAddressTypeConditionSettings  *ContactAddressTypeConditionSettings  `json:"contactAddressTypeConditionSettings,omitempty"`
	ContactColumnConditionSettings       *ContactColumnConditionSettings       `json:"contactColumnConditionSettings,omitempty"`
	DataActionConditionSettings          *DataActionConditionSettings          `json:"dataActionConditionSettings,omitempty"`
	Inverted                             *bool                                 `json:"inverted,omitempty"`
	LastAttemptByColumnConditionSettings *LastAttemptByColumnConditionSettings `json:"lastAttemptByColumnConditionSettings,omitempty"`
	LastAttemptOverallConditionSettings  *LastAttemptOverallConditionSettings  `json:"lastAttemptOverallConditionSettings,omitempty"`
	LastResultByColumnConditionSettings  *LastResultByColumnConditionSettings  `json:"lastResultByColumnConditionSettings,omitempty"`
	LastResultOverallConditionSettings   *LastResultOverallConditionSettings   `json:"lastResultOverallConditionSettings,omitempty"`
}

type DigitalDataActionConditionPredicate struct {
	ComparisonValue              string `json:"comparisonValue"`
	Inverted                     bool   `json:"inverted"`
	OutputField                  string `json:"outputField"`
	OutputFieldMissingResolution bool   `json:"outputFieldMissingResolution"`
	OutputOperator               string `json:"outputOperator"`
}

type DigitalRule struct {
	Actions    []*DigitalAction    `json:"actions"`
	Category   string              `json:"category"`
	Conditions []*DigitalCondition `json:"conditions"`
	Id         *string             `json:"id,omitempty"`
	Name       string              `json:"name"`
	Order      int                 `json:"order"`
}

type DigitalRuleSet struct {
	ContactList  *DomainEntityRef `json:"contactList,omitempty"`
	DateCreated  *string          `json:"dateCreated,omitempty"`
	DateModified *string          `json:"dateModified,omitempty"`
	Id           *string          `json:"id,omitempty"`
	Name         *string          `json:"name,omitempty"`
	Rules        []*DigitalRule   `json:"rules"`
	SelfUri      *string          `json:"selfUri,omitempty"`
	Version      *int             `json:"version,omitempty"`
}

type DigitalRuleSetEntityListing struct {
	Entities    []*DigitalRuleSet `json:"entities,omitempty"`
	FirstUri    *string           `json:"firstUri,omitempty"`
	LastUri     *string           `json:"lastUri,omitempty"`
	NextUri     *string           `json:"nextUri,omitempty"`
	PageCount   *int              `json:"pageCount,omitempty"`
	PageNumber  *int              `json:"pageNumber,omitempty"`
	PageSize    *int              `json:"pageSize,omitempty"`
	PreviousUri *string           `json:"previousUri,omitempty"`
	SelfUri     *string           `json:"selfUri,omitempty"`
	Total       *int64            `json:"total,omitempty"`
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

type DisconnectReason struct {
	Code   *int    `json:"code,omitempty"`
	Phrase *string `json:"phrase,omitempty"`
	Reason *string `json:"reason,omitempty"`
	Type   *string `json:"type,omitempty"`
}

type Disposition struct {
	AmdTimeout            *DispositionAmdTimeout        `json:"amdTimeout,omitempty"`
	Analyzer              *string                       `json:"analyzer,omitempty"`
	DetectedSpeechEnd     *string                       `json:"detectedSpeechEnd,omitempty"`
	DetectedSpeechStart   *string                       `json:"detectedSpeechStart,omitempty"`
	DispositionParameters *DispositionParameters        `json:"dispositionParameters,omitempty"`
	Name                  string                        `json:"name"`
	SilentCallTimeout     *DispositionSilentCallTimeout `json:"silentCallTimeout,omitempty"`
}

type DispositionAmdTimeout struct {
	TimeoutMs       *int    `json:"timeoutMs,omitempty"`
	TimerEndTime    *string `json:"timerEndTime,omitempty"`
	TimerStartEvent *string `json:"timerStartEvent,omitempty"`
	TimerStartTime  *string `json:"timerStartTime,omitempty"`
}

type DispositionParameters struct {
	AdjustableLiveSpeakerDetection *AdjustableLiveSpeakerDetection `json:"adjustableLiveSpeakerDetection,omitempty"`
}

type DispositionSilentCallTimeout struct {
	TimeoutMs      *int    `json:"timeoutMs,omitempty"`
	TimerEndTime   *string `json:"timerEndTime,omitempty"`
	TimerStartTime *string `json:"timerStartTime,omitempty"`
}

type Division struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type DivisionEntityRef struct {
	DateDivisionUpdated *string `json:"dateDivisionUpdated,omitempty"`
	Id                  *string `json:"id,omitempty"`
	Name                *string `json:"name,omitempty"`
	SelfUri             *string `json:"selfUri,omitempty"`
}

type DivisionReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type DivisionedDomainEntityRef struct {
	Division *DivisionReference `json:"division,omitempty"`
	Id       *string            `json:"id,omitempty"`
	Name     *string            `json:"name,omitempty"`
	SelfUri  *string            `json:"selfUri,omitempty"`
}

type DncList struct {
	CampaignId            *string          `json:"campaignId,omitempty"`
	ContactMethod         *string          `json:"contactMethod,omitempty"`
	CustomExclusionColumn *string          `json:"customExclusionColumn,omitempty"`
	DateCreated           *string          `json:"dateCreated,omitempty"`
	DateModified          *string          `json:"dateModified,omitempty"`
	Division              *DomainEntityRef `json:"division,omitempty"`
	DncCodes              []string         `json:"dncCodes,omitempty"`
	DncSourceType         string           `json:"dncSourceType"`
	Id                    *string          `json:"id,omitempty"`
	ImportStatus          *ImportStatus    `json:"importStatus,omitempty"`
	LicenseId             *string          `json:"licenseId,omitempty"`
	LoginId               *string          `json:"loginId,omitempty"`
	Name                  string           `json:"name"`
	SelfUri               *string          `json:"selfUri,omitempty"`
	Size                  *int64           `json:"size,omitempty"`
	Version               *int             `json:"version,omitempty"`
}

type DncListCreate struct {
	CampaignId            *string          `json:"campaignId,omitempty"`
	ContactMethod         *string          `json:"contactMethod,omitempty"`
	CustomExclusionColumn *string          `json:"customExclusionColumn,omitempty"`
	DateCreated           *string          `json:"dateCreated,omitempty"`
	DateModified          *string          `json:"dateModified,omitempty"`
	Division              *DomainEntityRef `json:"division,omitempty"`
	DncCodes              []string         `json:"dncCodes,omitempty"`
	DncSourceType         string           `json:"dncSourceType"`
	Id                    *string          `json:"id,omitempty"`
	ImportStatus          *ImportStatus    `json:"importStatus,omitempty"`
	LicenseId             *string          `json:"licenseId,omitempty"`
	LoginId               *string          `json:"loginId,omitempty"`
	Name                  string           `json:"name"`
	SelfUri               *string          `json:"selfUri,omitempty"`
	Size                  *int64           `json:"size,omitempty"`
	Version               *int             `json:"version,omitempty"`
}

type DncListDivisionView struct {
	ContactMethod *string       `json:"contactMethod,omitempty"`
	Division      *Division     `json:"division,omitempty"`
	DncSourceType *string       `json:"dncSourceType,omitempty"`
	Id            *string       `json:"id,omitempty"`
	ImportStatus  *ImportStatus `json:"importStatus,omitempty"`
	Name          *string       `json:"name,omitempty"`
	SelfUri       *string       `json:"selfUri,omitempty"`
	Size          *int64        `json:"size,omitempty"`
}

type DncListDivisionViewListing struct {
	Entities    []*DncListDivisionView `json:"entities,omitempty"`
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

type DncListEntityListing struct {
	Entities    []*DncList `json:"entities,omitempty"`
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

type DncPatchCustomExclusionColumnsRequest struct {
	Action                       *string  `json:"action,omitempty"`
	CustomExclusionColumnEntries []string `json:"customExclusionColumnEntries,omitempty"`
	ExpirationDateTime           *string  `json:"expirationDateTime,omitempty"`
}

type DncPatchEmailsRequest struct {
	Action             *string  `json:"action,omitempty"`
	EmailAddresses     []string `json:"emailAddresses,omitempty"`
	ExpirationDateTime *string  `json:"expirationDateTime,omitempty"`
}

type DncPatchPhoneNumbersRequest struct {
	Action             *string  `json:"action,omitempty"`
	ExpirationDateTime *string  `json:"expirationDateTime,omitempty"`
	PhoneNumbers       []string `json:"phoneNumbers,omitempty"`
}

type DncPatchWhatsAppNumbersRequest struct {
	Action             *string  `json:"action,omitempty"`
	ExpirationDateTime *string  `json:"expirationDateTime,omitempty"`
	WhatsAppNumbers    []string `json:"whatsAppNumbers,omitempty"`
}

type DoNotSendActionSettings struct {
}

type DomainEntityListingEvaluationForm struct {
	Entities    []*EvaluationForm `json:"entities,omitempty"`
	FirstUri    *string           `json:"firstUri,omitempty"`
	LastUri     *string           `json:"lastUri,omitempty"`
	NextUri     *string           `json:"nextUri,omitempty"`
	PageCount   *int              `json:"pageCount,omitempty"`
	PageNumber  *int              `json:"pageNumber,omitempty"`
	PageSize    *int              `json:"pageSize,omitempty"`
	PreviousUri *string           `json:"previousUri,omitempty"`
	SelfUri     *string           `json:"selfUri,omitempty"`
	Total       *int64            `json:"total,omitempty"`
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

type Duration struct {
	Nano     *int            `json:"nano,omitempty"`
	Negative *bool           `json:"negative,omitempty"`
	Positive *bool           `json:"positive,omitempty"`
	Seconds  *int64          `json:"seconds,omitempty"`
	Units    []*TemporalUnit `json:"units,omitempty"`
	Zero     *bool           `json:"zero,omitempty"`
}

type DynamicContactQueueingSettings struct {
	Filter *bool `json:"filter,omitempty"`
	Sort   *bool `json:"sort,omitempty"`
}

type DynamicLineBalancingSettings struct {
	Enabled        *bool `json:"enabled,omitempty"`
	RelativeWeight *int  `json:"relativeWeight,omitempty"`
}

type DynamicLineBalancingSettingsPatchRequest struct {
	Enabled        *bool `json:"enabled,omitempty"`
	RelativeWeight *int  `json:"relativeWeight,omitempty"`
}

type Education struct {
	DateEnd      *string `json:"dateEnd,omitempty"`
	DateStart    *string `json:"dateStart,omitempty"`
	FieldOfStudy *string `json:"fieldOfStudy,omitempty"`
	Notes        *string `json:"notes,omitempty"`
	School       *string `json:"school,omitempty"`
}

type Email struct {
	AfterCallWork         *AfterCallWork                  `json:"afterCallWork,omitempty"`
	AfterCallWorkRequired *bool                           `json:"afterCallWorkRequired,omitempty"`
	AutoGenerated         *bool                           `json:"autoGenerated,omitempty"`
	ConnectedTime         *string                         `json:"connectedTime,omitempty"`
	Direction             *string                         `json:"direction,omitempty"`
	DisconnectType        *string                         `json:"disconnectType,omitempty"`
	DisconnectedTime      *string                         `json:"disconnectedTime,omitempty"`
	DraftAttachments      []*Attachment                   `json:"draftAttachments,omitempty"`
	ErrorInfo             *ErrorBody                      `json:"errorInfo,omitempty"`
	Held                  *bool                           `json:"held,omitempty"`
	Id                    *string                         `json:"id,omitempty"`
	InitialState          *string                         `json:"initialState,omitempty"`
	MessageId             *string                         `json:"messageId,omitempty"`
	MessagesSent          *int                            `json:"messagesSent,omitempty"`
	ParkTime              *string                         `json:"parkTime,omitempty"`
	PeerId                *string                         `json:"peerId,omitempty"`
	Provider              *string                         `json:"provider,omitempty"`
	QueueMediaSettings    *ConversationQueueMediaSettings `json:"queueMediaSettings,omitempty"`
	RecordingId           *string                         `json:"recordingId,omitempty"`
	ScriptId              *string                         `json:"scriptId,omitempty"`
	Segments              []*Segment                      `json:"segments,omitempty"`
	Spam                  *bool                           `json:"spam,omitempty"`
	StartAlertingTime     *string                         `json:"startAlertingTime,omitempty"`
	StartHoldTime         *string                         `json:"startHoldTime,omitempty"`
	State                 *string                         `json:"state,omitempty"`
	Subject               *string                         `json:"subject,omitempty"`
	Wrapup                *Wrapup                         `json:"wrapup,omitempty"`
}

type EmailAddress struct {
	Email *string `json:"email,omitempty"`
	Name  *string `json:"name,omitempty"`
}

type EmailCampaignSchedule struct {
	DateCreated   *string                    `json:"dateCreated,omitempty"`
	DateModified  *string                    `json:"dateModified,omitempty"`
	EmailCampaign *DivisionedDomainEntityRef `json:"emailCampaign"`
	Id            *string                    `json:"id,omitempty"`
	Intervals     []*ScheduleInterval        `json:"intervals"`
	Name          *string                    `json:"name,omitempty"`
	Recurrences   []*Reoccurrence            `json:"recurrences,omitempty"`
	SelfUri       *string                    `json:"selfUri,omitempty"`
	TimeZone      *string                    `json:"timeZone,omitempty"`
	Version       *int                       `json:"version,omitempty"`
}

type EmailCampaignScheduleEntityListing struct {
	Entities    []*EmailCampaignSchedule `json:"entities,omitempty"`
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

type EmailColumn struct {
	ColumnName                string  `json:"columnName"`
	ContactableTimeColumn     *string `json:"contactableTimeColumn,omitempty"`
	ContactableTimeColumnName *string `json:"contactableTimeColumnName,omitempty"`
	Type                      string  `json:"type"`
}

type EmailConfig struct {
	ContentTemplate *DomainEntityRef     `json:"contentTemplate,omitempty"`
	EmailColumns    []string             `json:"emailColumns"`
	FromAddress     *FromEmailAddress    `json:"fromAddress"`
	ReplyToAddress  *ReplyToEmailAddress `json:"replyToAddress,omitempty"`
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

type ErrorBody struct {
	Code              *string           `json:"code,omitempty"`
	ContextId         *string           `json:"contextId,omitempty"`
	Details           []*Detail         `json:"details,omitempty"`
	EntityId          *string           `json:"entityId,omitempty"`
	EntityName        *string           `json:"entityName,omitempty"`
	Errors            []*ErrorBody      `json:"errors,omitempty"`
	Limit             *Limit            `json:"limit,omitempty"`
	Message           *string           `json:"message,omitempty"`
	MessageParams     map[string]string `json:"messageParams,omitempty"`
	MessageWithParams *string           `json:"messageWithParams,omitempty"`
	Status            *int              `json:"status,omitempty"`
}

type ErrorInfo struct {
	Code    *string `json:"code,omitempty"`
	Message *string `json:"message,omitempty"`
}

type Evaluation struct {
	Agent               *User                                         `json:"agent,omitempty"`
	AgentHasRead        *bool                                         `json:"agentHasRead,omitempty"`
	AgentTeam           *Team                                         `json:"agentTeam,omitempty"`
	AiScoring           *AiScoring                                    `json:"aiScoring,omitempty"`
	Answers             *EvaluationScoringSet                         `json:"answers,omitempty"`
	Assigned            *bool                                         `json:"assigned,omitempty"`
	AssignedDate        *string                                       `json:"assignedDate,omitempty"`
	Assignee            *User                                         `json:"assignee,omitempty"`
	AssigneeApplicable  *bool                                         `json:"assigneeApplicable,omitempty"`
	AuthorizedActions   []string                                      `json:"authorizedActions,omitempty"`
	Calibration         *Calibration                                  `json:"calibration,omitempty"`
	ChangedDate         *string                                       `json:"changedDate,omitempty"`
	Conversation        *ConversationReference                        `json:"conversation,omitempty"`
	ConversationDate    *string                                       `json:"conversationDate,omitempty"`
	ConversationEndDate *string                                       `json:"conversationEndDate,omitempty"`
	CreatedDate         *string                                       `json:"createdDate,omitempty"`
	DateAssigneeChanged *string                                       `json:"dateAssigneeChanged,omitempty"`
	DeclinedReview      *bool                                         `json:"declinedReview,omitempty"`
	DisputeCount        *int                                          `json:"disputeCount,omitempty"`
	DivisionIds         []string                                      `json:"divisionIds,omitempty"`
	EvaluationContextId *string                                       `json:"evaluationContextId,omitempty"`
	EvaluationForm      *EvaluationForm                               `json:"evaluationForm,omitempty"`
	EvaluationSource    *EvaluationSource                             `json:"evaluationSource,omitempty"`
	Evaluator           *User                                         `json:"evaluator,omitempty"`
	HasAssistanceFailed *bool                                         `json:"hasAssistanceFailed,omitempty"`
	Id                  *string                                       `json:"id,omitempty"`
	IsScoringIndex      *bool                                         `json:"isScoringIndex,omitempty"`
	MediaType           []string                                      `json:"mediaType,omitempty"`
	Name                *string                                       `json:"name,omitempty"`
	NeverRelease        *bool                                         `json:"neverRelease,omitempty"`
	Queue               *Queue                                        `json:"queue,omitempty"`
	Redacted            *bool                                         `json:"redacted,omitempty"`
	ReleaseDate         *string                                       `json:"releaseDate,omitempty"`
	Rescore             *bool                                         `json:"rescore,omitempty"`
	ResourceId          *string                                       `json:"resourceId,omitempty"`
	ResourceType        *string                                       `json:"resourceType,omitempty"`
	RetractedEvaluation *EvaluationReference                          `json:"retractedEvaluation,omitempty"`
	RevisionCreatedDate *string                                       `json:"revisionCreatedDate,omitempty"`
	SelfUri             *string                                       `json:"selfUri,omitempty"`
	Status              *string                                       `json:"status,omitempty"`
	SubmittedDate       *string                                       `json:"submittedDate,omitempty"`
	SystemSubmitted     *bool                                         `json:"systemSubmitted,omitempty"`
	Version             *int                                          `json:"version,omitempty"`
	VersionHistory      *PagelessDomainEntityListingEvaluationVersion `json:"versionHistory,omitempty"`
}

type EvaluationForm struct {
	AiScoring             *AiScoringSettings                 `json:"aiScoring,omitempty"`
	ContextId             *string                            `json:"contextId,omitempty"`
	Dialect               *string                            `json:"dialect,omitempty"`
	Division              *WritableStarrableDivision         `json:"division,omitempty"`
	EvaluationFormType    *string                            `json:"evaluationFormType,omitempty"`
	EvaluationSettings    *EvaluationSettings                `json:"evaluationSettings,omitempty"`
	Id                    *string                            `json:"id,omitempty"`
	LatestVersionFormName *string                            `json:"latestVersionFormName,omitempty"`
	ModifiedDate          *string                            `json:"modifiedDate,omitempty"`
	Name                  string                             `json:"name"`
	Published             *bool                              `json:"published,omitempty"`
	PublishedVersions     *DomainEntityListingEvaluationForm `json:"publishedVersions,omitempty"`
	QuestionGroups        []*EvaluationQuestionGroup         `json:"questionGroups"`
	Redacted              *bool                              `json:"redacted,omitempty"`
	SelfUri               *string                            `json:"selfUri,omitempty"`
}

type EvaluationQuestion struct {
	AnswerOptions                 []*AnswerOption       `json:"answerOptions,omitempty"`
	AutomatedScoringFocus         *string               `json:"automatedScoringFocus,omitempty"`
	CommentsRequired              *bool                 `json:"commentsRequired,omitempty"`
	ContextId                     *string               `json:"contextId,omitempty"`
	DefaultAnswer                 *DefaultAnswer        `json:"defaultAnswer,omitempty"`
	HelpText                      *string               `json:"helpText,omitempty"`
	Id                            *string               `json:"id,omitempty"`
	IsCritical                    *bool                 `json:"isCritical,omitempty"`
	IsKill                        *bool                 `json:"isKill,omitempty"`
	MultipleSelectOptionQuestions []*EvaluationQuestion `json:"multipleSelectOptionQuestions,omitempty"`
	NaEnabled                     *bool                 `json:"naEnabled,omitempty"`
	Text                          *string               `json:"text,omitempty"`
	Type                          *string               `json:"type,omitempty"`
	VisibilityCondition           *VisibilityCondition  `json:"visibilityCondition,omitempty"`
}

type EvaluationQuestionGroup struct {
	ContextId               *string               `json:"contextId,omitempty"`
	DefaultAnswersTo        *DefaultAnswersTo     `json:"defaultAnswersTo,omitempty"`
	DefaultAnswersToHighest *bool                 `json:"defaultAnswersToHighest,omitempty"`
	DefaultAnswersToNA      *bool                 `json:"defaultAnswersToNA,omitempty"`
	Id                      *string               `json:"id,omitempty"`
	ManualWeight            *bool                 `json:"manualWeight,omitempty"`
	NaEnabled               *bool                 `json:"naEnabled,omitempty"`
	Name                    *string               `json:"name,omitempty"`
	Questions               []*EvaluationQuestion `json:"questions,omitempty"`
	Type                    *string               `json:"type,omitempty"`
	VisibilityCondition     *VisibilityCondition  `json:"visibilityCondition,omitempty"`
	Weight                  *float32              `json:"weight,omitempty"`
}

type EvaluationQuestionGroupScore struct {
	MarkedNA                           *bool                      `json:"markedNA,omitempty"`
	MaxTotalCriticalScore              *float32                   `json:"maxTotalCriticalScore,omitempty"`
	MaxTotalCriticalScoreUnweighted    *float32                   `json:"maxTotalCriticalScoreUnweighted,omitempty"`
	MaxTotalNonCriticalScore           *float32                   `json:"maxTotalNonCriticalScore,omitempty"`
	MaxTotalNonCriticalScoreUnweighted *float32                   `json:"maxTotalNonCriticalScoreUnweighted,omitempty"`
	MaxTotalScore                      *float32                   `json:"maxTotalScore,omitempty"`
	MaxTotalScoreUnweighted            *float32                   `json:"maxTotalScoreUnweighted,omitempty"`
	QuestionGroupId                    *string                    `json:"questionGroupId,omitempty"`
	QuestionScores                     []*EvaluationQuestionScore `json:"questionScores,omitempty"`
	SystemMarkedNA                     *bool                      `json:"systemMarkedNA,omitempty"`
	TotalCriticalScore                 *float32                   `json:"totalCriticalScore,omitempty"`
	TotalCriticalScoreUnweighted       *float32                   `json:"totalCriticalScoreUnweighted,omitempty"`
	TotalNonCriticalScore              *float32                   `json:"totalNonCriticalScore,omitempty"`
	TotalNonCriticalScoreUnweighted    *float32                   `json:"totalNonCriticalScoreUnweighted,omitempty"`
	TotalScore                         *float32                   `json:"totalScore,omitempty"`
	TotalScoreUnweighted               *float32                   `json:"totalScoreUnweighted,omitempty"`
}

type EvaluationQuestionScore struct {
	AiAnswer                           *AiAnswer                  `json:"aiAnswer,omitempty"`
	AnswerId                           *string                    `json:"answerId,omitempty"`
	AssistedAnswerId                   *string                    `json:"assistedAnswerId,omitempty"`
	AutomatedAnswer                    *AutomatedAnswer           `json:"automatedAnswer,omitempty"`
	Comments                           *string                    `json:"comments,omitempty"`
	FailedKillQuestion                 *bool                      `json:"failedKillQuestion,omitempty"`
	MarkedNA                           *bool                      `json:"markedNA,omitempty"`
	MultipleSelectQuestionOptionScores []*EvaluationQuestionScore `json:"multipleSelectQuestionOptionScores,omitempty"`
	QuestionId                         *string                    `json:"questionId,omitempty"`
	Score                              *int                       `json:"score,omitempty"`
	SystemMarkedNA                     *bool                      `json:"systemMarkedNA,omitempty"`
}

type EvaluationReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type EvaluationScoringSet struct {
	AgentComments            *string                         `json:"agentComments,omitempty"`
	AnyFailedKillQuestions   *bool                           `json:"anyFailedKillQuestions,omitempty"`
	Comments                 *string                         `json:"comments,omitempty"`
	MaxTotalRawCriticalScore *float32                        `json:"maxTotalRawCriticalScore,omitempty"`
	MaxTotalRawScore         *float32                        `json:"maxTotalRawScore,omitempty"`
	PrivateComments          *string                         `json:"privateComments,omitempty"`
	QuestionGroupScores      []*EvaluationQuestionGroupScore `json:"questionGroupScores,omitempty"`
	TotalCriticalScore       *float32                        `json:"totalCriticalScore,omitempty"`
	TotalNonCriticalScore    *float32                        `json:"totalNonCriticalScore,omitempty"`
	TotalScore               *float32                        `json:"totalScore,omitempty"`
	TranscriptTopics         []*TranscriptTopic              `json:"transcriptTopics,omitempty"`
}

type EvaluationSettings struct {
	DisputesAllowedPerEvaluation *int                          `json:"disputesAllowedPerEvaluation,omitempty"`
	DisputesAssignees            []*EvaluationSettingsAssignee `json:"disputesAssignees,omitempty"`
	DisputesEnabled              *bool                         `json:"disputesEnabled,omitempty"`
	RevisionsEnabled             *bool                         `json:"revisionsEnabled,omitempty"`
}

type EvaluationSettingsAssignee struct {
	Type *string                `json:"type,omitempty"`
	User *UserReferenceWithName `json:"user,omitempty"`
}

type EvaluationSource struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
	Type    *string `json:"type,omitempty"`
}

type EvaluationVersion struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type EventLog struct {
	Category      *string          `json:"category,omitempty"`
	CorrelationId *string          `json:"correlationId,omitempty"`
	ErrorEntity   *DomainEntityRef `json:"errorEntity,omitempty"`
	EventMessage  *EventMessage    `json:"eventMessage,omitempty"`
	Id            *string          `json:"id,omitempty"`
	Level         *string          `json:"level,omitempty"`
	Name          *string          `json:"name,omitempty"`
	RelatedEntity *DomainEntityRef `json:"relatedEntity,omitempty"`
	SelfUri       *string          `json:"selfUri,omitempty"`
	Timestamp     *string          `json:"timestamp,omitempty"`
}

type EventMessage struct {
	Code              *string                   `json:"code,omitempty"`
	DocumentationUri  *string                   `json:"documentationUri,omitempty"`
	Message           *string                   `json:"message,omitempty"`
	MessageParams     map[string]map[string]any `json:"messageParams,omitempty"`
	MessageWithParams *string                   `json:"messageWithParams,omitempty"`
	ResourceURIs      []string                  `json:"resourceURIs,omitempty"`
}

type ExpansionCriterium struct {
	Threshold *float64 `json:"threshold,omitempty"`
	Type      *string  `json:"type,omitempty"`
}

type ExportUri struct {
	ExportTimestamp *string `json:"exportTimestamp,omitempty"`
	Uri             *string `json:"uri,omitempty"`
}

type FaxStatus struct {
	ActivePage       *int64  `json:"activePage,omitempty"`
	BaudRate         *int64  `json:"baudRate,omitempty"`
	BytesTransmitted *int64  `json:"bytesTransmitted,omitempty"`
	Direction        *string `json:"direction,omitempty"`
	ExpectedPages    *int64  `json:"expectedPages,omitempty"`
	LineErrors       *int64  `json:"lineErrors,omitempty"`
	LinesTransmitted *int64  `json:"linesTransmitted,omitempty"`
	PageErrors       *int64  `json:"pageErrors,omitempty"`
}

type FileSpecificationTemplate struct {
	ColumnInformation            []*Column            `json:"columnInformation,omitempty"`
	DateCreated                  *string              `json:"dateCreated,omitempty"`
	DateModified                 *string              `json:"dateModified,omitempty"`
	Delimiter                    *string              `json:"delimiter,omitempty"`
	DelimiterValue               *string              `json:"delimiterValue,omitempty"`
	Description                  *string              `json:"description,omitempty"`
	Format                       string               `json:"format"`
	Header                       *bool                `json:"header,omitempty"`
	Id                           *string              `json:"id,omitempty"`
	Name                         string               `json:"name"`
	NumberOfHeadingLinesSkipped  *int                 `json:"numberOfHeadingLinesSkipped,omitempty"`
	NumberOfTrailingLinesSkipped *int                 `json:"numberOfTrailingLinesSkipped,omitempty"`
	PreprocessingRules           []*PreprocessingRule `json:"preprocessingRules,omitempty"`
	SelfUri                      *string              `json:"selfUri,omitempty"`
	Version                      *int                 `json:"version,omitempty"`
}

type FileSpecificationTemplateEntityListing struct {
	Entities    []*FileSpecificationTemplate `json:"entities,omitempty"`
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

type FilterPreviewResponse struct {
	FilteredContacts *int64           `json:"filteredContacts,omitempty"`
	Preview          []*DialerContact `json:"preview,omitempty"`
	TotalContacts    *int64           `json:"totalContacts,omitempty"`
}

type FromEmailAddress struct {
	Domain       *DomainEntityRef `json:"domain"`
	FriendlyName *string          `json:"friendlyName,omitempty"`
	LocalPart    *string          `json:"localPart,omitempty"`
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

type ImportStatus struct {
	CompletedRecords     int64    `json:"completedRecords"`
	FailureReason        *string  `json:"failureReason,omitempty"`
	ListNamePrefix       *string  `json:"listNamePrefix,omitempty"`
	PercentComplete      int      `json:"percentComplete"`
	State                string   `json:"state"`
	TargetContactListIds []string `json:"targetContactListIds,omitempty"`
	TotalRecords         int64    `json:"totalRecords"`
}

type ImportTemplate struct {
	ContactListFilter         *DomainEntityRef      `json:"contactListFilter,omitempty"`
	ContactListTemplate       *DomainEntityRef      `json:"contactListTemplate"`
	CustomListNameFormatValue *string               `json:"customListNameFormatValue,omitempty"`
	DateCreated               *string               `json:"dateCreated,omitempty"`
	DateModified              *string               `json:"dateModified,omitempty"`
	Id                        *string               `json:"id,omitempty"`
	ImportStatus              *ImportStatus         `json:"importStatus,omitempty"`
	ListNameFormat            *string               `json:"listNameFormat,omitempty"`
	Name                      *string               `json:"name,omitempty"`
	SelfUri                   *string               `json:"selfUri,omitempty"`
	SplittingInformation      *SplittingInformation `json:"splittingInformation,omitempty"`
	UseSplittingCriteria      *bool                 `json:"useSplittingCriteria,omitempty"`
	Version                   *int                  `json:"version,omitempty"`
}

type ImportTemplateEntityListing struct {
	Entities    []*ImportTemplate `json:"entities,omitempty"`
	FirstUri    *string           `json:"firstUri,omitempty"`
	LastUri     *string           `json:"lastUri,omitempty"`
	NextUri     *string           `json:"nextUri,omitempty"`
	PageCount   *int              `json:"pageCount,omitempty"`
	PageNumber  *int              `json:"pageNumber,omitempty"`
	PageSize    *int              `json:"pageSize,omitempty"`
	PreviousUri *string           `json:"previousUri,omitempty"`
	SelfUri     *string           `json:"selfUri,omitempty"`
	Total       *int64            `json:"total,omitempty"`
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

type InternalMessage struct {
	ConnectedTime     *string                   `json:"connectedTime,omitempty"`
	DisconnectType    *string                   `json:"disconnectType,omitempty"`
	DisconnectedTime  *string                   `json:"disconnectedTime,omitempty"`
	FromAddress       *Address                  `json:"fromAddress,omitempty"`
	Id                *string                   `json:"id,omitempty"`
	InitialState      *string                   `json:"initialState,omitempty"`
	Messages          []*InternalMessageDetails `json:"messages,omitempty"`
	PeerId            *string                   `json:"peerId,omitempty"`
	Provider          *string                   `json:"provider,omitempty"`
	Segments          []*Segment                `json:"segments,omitempty"`
	SourceUserId      *string                   `json:"sourceUserId,omitempty"`
	StartAlertingTime *string                   `json:"startAlertingTime,omitempty"`
	State             *string                   `json:"state,omitempty"`
	TargetUserId      *string                   `json:"targetUserId,omitempty"`
	ToAddress         *Address                  `json:"toAddress,omitempty"`
}

type InternalMessageDetails struct {
	MessageId   *string `json:"messageId,omitempty"`
	MessageTime *string `json:"messageTime,omitempty"`
}

type JourneyAction struct {
	ActionMap *JourneyActionMap `json:"actionMap"`
	Id        string            `json:"id"`
}

type JourneyActionMap struct {
	Id      string `json:"id"`
	Version int    `json:"version"`
}

type JourneyContext struct {
	Customer         *JourneyCustomer        `json:"customer"`
	CustomerSession  *JourneyCustomerSession `json:"customerSession,omitempty"`
	TriggeringAction *JourneyAction          `json:"triggeringAction,omitempty"`
}

type JourneyCustomer struct {
	Id     string `json:"id"`
	IdType string `json:"idType"`
}

type JourneyCustomerSession struct {
	Id   string `json:"id"`
	Type string `json:"type"`
}

type LastAttemptByColumnConditionSettings struct {
	EmailColumnName    *string `json:"emailColumnName,omitempty"`
	Operator           string  `json:"operator"`
	SmsColumnName      *string `json:"smsColumnName,omitempty"`
	Value              string  `json:"value"`
	WhatsAppColumnName *string `json:"whatsAppColumnName,omitempty"`
}

type LastAttemptOverallConditionSettings struct {
	MediaTypes []string `json:"mediaTypes"`
	Operator   string   `json:"operator"`
	Value      string   `json:"value"`
}

type LastResultByColumnConditionSettings struct {
	EmailColumnName     *string  `json:"emailColumnName,omitempty"`
	EmailWrapupCodes    []string `json:"emailWrapupCodes,omitempty"`
	SmsColumnName       *string  `json:"smsColumnName,omitempty"`
	SmsWrapupCodes      []string `json:"smsWrapupCodes,omitempty"`
	WhatsAppColumnName  *string  `json:"whatsAppColumnName,omitempty"`
	WhatsAppWrapupCodes []string `json:"whatsAppWrapupCodes,omitempty"`
}

type LastResultOverallConditionSettings struct {
	EmailWrapupCodes    []string `json:"emailWrapupCodes,omitempty"`
	SmsWrapupCodes      []string `json:"smsWrapupCodes,omitempty"`
	WhatsAppWrapupCodes []string `json:"whatsAppWrapupCodes,omitempty"`
}

type Limit struct {
	Key       *string `json:"key,omitempty"`
	Namespace *string `json:"namespace,omitempty"`
	Value     *int64  `json:"value,omitempty"`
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

type MarkContactAddressUncontactableActionSettings struct {
}

type MarkContactUncontactableActionSettings struct {
	MediaTypes []string `json:"mediaTypes"`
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

type Message struct {
	AfterCallWork         *AfterCallWork                  `json:"afterCallWork,omitempty"`
	AfterCallWorkRequired *bool                           `json:"afterCallWorkRequired,omitempty"`
	AgentAssistantId      *string                         `json:"agentAssistantId,omitempty"`
	Authenticated         *bool                           `json:"authenticated,omitempty"`
	ByoSmsIntegrationId   *string                         `json:"byoSmsIntegrationId,omitempty"`
	ConnectedTime         *string                         `json:"connectedTime,omitempty"`
	Direction             *string                         `json:"direction,omitempty"`
	DisconnectType        *string                         `json:"disconnectType,omitempty"`
	DisconnectedTime      *string                         `json:"disconnectedTime,omitempty"`
	EngagementSource      *string                         `json:"engagementSource,omitempty"`
	ErrorInfo             *ErrorBody                      `json:"errorInfo,omitempty"`
	FromAddress           *Address                        `json:"fromAddress,omitempty"`
	Held                  *bool                           `json:"held,omitempty"`
	Id                    *string                         `json:"id,omitempty"`
	InitialState          *string                         `json:"initialState,omitempty"`
	JourneyContext        *JourneyContext                 `json:"journeyContext,omitempty"`
	Messages              []*MessageDetails               `json:"messages,omitempty"`
	ParkTime              *string                         `json:"parkTime,omitempty"`
	PeerId                *string                         `json:"peerId,omitempty"`
	Provider              *string                         `json:"provider,omitempty"`
	QueueMediaSettings    *ConversationQueueMediaSettings `json:"queueMediaSettings,omitempty"`
	RecipientCountry      *string                         `json:"recipientCountry,omitempty"`
	RecipientType         *string                         `json:"recipientType,omitempty"`
	RecordingId           *string                         `json:"recordingId,omitempty"`
	ResumeTime            *string                         `json:"resumeTime,omitempty"`
	ScriptId              *string                         `json:"scriptId,omitempty"`
	Segments              []*Segment                      `json:"segments,omitempty"`
	StartAlertingTime     *string                         `json:"startAlertingTime,omitempty"`
	StartHoldTime         *string                         `json:"startHoldTime,omitempty"`
	State                 *string                         `json:"state,omitempty"`
	ToAddress             *Address                        `json:"toAddress,omitempty"`
	Type                  *string                         `json:"type,omitempty"`
	Wrapup                *Wrapup                         `json:"wrapup,omitempty"`
}

type MessageDetails struct {
	ErrorInfo           *ErrorBody                   `json:"errorInfo,omitempty"`
	Media               []*MessageMedia              `json:"media,omitempty"`
	MessageId           *string                      `json:"messageId,omitempty"`
	MessageMetadata     *ConversationMessageMetadata `json:"messageMetadata,omitempty"`
	MessageSegmentCount *int                         `json:"messageSegmentCount,omitempty"`
	MessageStatus       *string                      `json:"messageStatus,omitempty"`
	MessageTime         *string                      `json:"messageTime,omitempty"`
	MessageURI          *string                      `json:"messageURI,omitempty"`
	SocialVisibility    *string                      `json:"socialVisibility,omitempty"`
	Stickers            []*MessageSticker            `json:"stickers,omitempty"`
}

type MessageEvaluation struct {
	ContactAddress *string `json:"contactAddress,omitempty"`
	ContactColumn  *string `json:"contactColumn,omitempty"`
	MessageType    *string `json:"messageType,omitempty"`
	Timestamp      *string `json:"timestamp,omitempty"`
	WrapupCodeId   *string `json:"wrapupCodeId,omitempty"`
}

type MessageMedia struct {
	ContentLengthBytes *int    `json:"contentLengthBytes,omitempty"`
	Id                 *string `json:"id,omitempty"`
	MediaType          *string `json:"mediaType,omitempty"`
	Name               *string `json:"name,omitempty"`
	Url                *string `json:"url,omitempty"`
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

type MessageSticker struct {
	Id  *string `json:"id,omitempty"`
	Url *string `json:"url,omitempty"`
}

type MessageSubtypeSettings struct {
	EnableAutoAnswer        *bool `json:"enableAutoAnswer,omitempty"`
	EnableInactivityTimeout *bool `json:"enableInactivityTimeout,omitempty"`
}

type MessagingCampaign struct {
	AlwaysRunning                  *bool                           `json:"alwaysRunning,omitempty"`
	CallableTimeSet                *DomainEntityRef                `json:"callableTimeSet,omitempty"`
	CampaignStatus                 *string                         `json:"campaignStatus,omitempty"`
	ContactList                    *DomainEntityRef                `json:"contactList"`
	ContactListFilters             []*DomainEntityRef              `json:"contactListFilters,omitempty"`
	ContactSorts                   []*ContactSort                  `json:"contactSorts,omitempty"`
	DateCreated                    *string                         `json:"dateCreated,omitempty"`
	DateModified                   *string                         `json:"dateModified,omitempty"`
	Division                       *DomainEntityRef                `json:"division,omitempty"`
	DncLists                       []*DomainEntityRef              `json:"dncLists,omitempty"`
	DynamicContactQueueingSettings *DynamicContactQueueingSettings `json:"dynamicContactQueueingSettings,omitempty"`
	EmailConfig                    *EmailConfig                    `json:"emailConfig,omitempty"`
	Errors                         []*RestErrorDetail              `json:"errors,omitempty"`
	Id                             *string                         `json:"id,omitempty"`
	MessagesPerMinute              int                             `json:"messagesPerMinute"`
	Name                           *string                         `json:"name,omitempty"`
	RuleSets                       []*DomainEntityRef              `json:"ruleSets,omitempty"`
	SelfUri                        *string                         `json:"selfUri,omitempty"`
	SmsConfig                      *SmsConfig                      `json:"smsConfig,omitempty"`
	Version                        *int                            `json:"version,omitempty"`
	WhatsAppConfig                 *WhatsAppConfig                 `json:"whatsAppConfig,omitempty"`
}

type MessagingCampaignDiagnostics struct {
	FilteredOutContactsCount         *int `json:"filteredOutContactsCount,omitempty"`
	TimeZoneRescheduledContactsCount *int `json:"timeZoneRescheduledContactsCount,omitempty"`
}

type MessagingCampaignDivisionView struct {
	Division *Division `json:"division,omitempty"`
	Id       *string   `json:"id,omitempty"`
	Name     *string   `json:"name,omitempty"`
	SelfUri  *string   `json:"selfUri,omitempty"`
}

type MessagingCampaignDivisionViewEntityListing struct {
	Entities    []*MessagingCampaignDivisionView `json:"entities,omitempty"`
	FirstUri    *string                          `json:"firstUri,omitempty"`
	LastUri     *string                          `json:"lastUri,omitempty"`
	NextUri     *string                          `json:"nextUri,omitempty"`
	PageCount   *int                             `json:"pageCount,omitempty"`
	PageNumber  *int                             `json:"pageNumber,omitempty"`
	PageSize    *int                             `json:"pageSize,omitempty"`
	PreviousUri *string                          `json:"previousUri,omitempty"`
	SelfUri     *string                          `json:"selfUri,omitempty"`
	Total       *int64                           `json:"total,omitempty"`
}

type MessagingCampaignEntityListing struct {
	Entities    []*MessagingCampaign `json:"entities,omitempty"`
	FirstUri    *string              `json:"firstUri,omitempty"`
	LastUri     *string              `json:"lastUri,omitempty"`
	NextUri     *string              `json:"nextUri,omitempty"`
	PageCount   *int                 `json:"pageCount,omitempty"`
	PageNumber  *int                 `json:"pageNumber,omitempty"`
	PageSize    *int                 `json:"pageSize,omitempty"`
	PreviousUri *string              `json:"previousUri,omitempty"`
	SelfUri     *string              `json:"selfUri,omitempty"`
	Total       *int64               `json:"total,omitempty"`
}

type MessagingCampaignSchedule struct {
	DateCreated       *string                    `json:"dateCreated,omitempty"`
	DateModified      *string                    `json:"dateModified,omitempty"`
	Id                *string                    `json:"id,omitempty"`
	Intervals         []*ScheduleInterval        `json:"intervals"`
	MessagingCampaign *DivisionedDomainEntityRef `json:"messagingCampaign"`
	Name              *string                    `json:"name,omitempty"`
	Recurrences       []*Reoccurrence            `json:"recurrences,omitempty"`
	SelfUri           *string                    `json:"selfUri,omitempty"`
	TimeZone          *string                    `json:"timeZone,omitempty"`
	Version           *int                       `json:"version,omitempty"`
}

type MessagingCampaignScheduleEntityListing struct {
	Entities    []*MessagingCampaignSchedule `json:"entities,omitempty"`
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

type NextOccurrenceDetails struct {
	EndOccurrenceDetails   *OccurrenceDetails `json:"endOccurrenceDetails,omitempty"`
	StartOccurrenceDetails *OccurrenceDetails `json:"startOccurrenceDetails,omitempty"`
}

type OAuthLastTokenIssued struct {
	DateIssued *string `json:"dateIssued,omitempty"`
}

type OccurrenceDetails struct {
	DateOfNextOccurrence *string `json:"dateOfNextOccurrence,omitempty"`
	NumberOfOccurrences  *int    `json:"numberOfOccurrences,omitempty"`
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

type OutboundSettings struct {
	AbandonSeconds                    *float64                          `json:"abandonSeconds,omitempty"`
	AutomaticTimeZoneMapping          *AutomaticTimeZoneMappingSettings `json:"automaticTimeZoneMapping,omitempty"`
	ComplianceAbandonRateDenominator  *string                           `json:"complianceAbandonRateDenominator,omitempty"`
	ContactListDefaultRetentionDays   *int                              `json:"contactListDefaultRetentionDays,omitempty"`
	ContactListDefaultRetentionType   *string                           `json:"contactListDefaultRetentionType,omitempty"`
	DateCreated                       *string                           `json:"dateCreated,omitempty"`
	DateModified                      *string                           `json:"dateModified,omitempty"`
	Id                                *string                           `json:"id,omitempty"`
	MaxCallsPerAgent                  *int                              `json:"maxCallsPerAgent,omitempty"`
	MaxCallsPerAgentDecimal           *float64                          `json:"maxCallsPerAgentDecimal,omitempty"`
	MaxConfigurableCallsPerAgent      *int                              `json:"maxConfigurableCallsPerAgent,omitempty"`
	MaxLineUtilization                *float64                          `json:"maxLineUtilization,omitempty"`
	Name                              *string                           `json:"name,omitempty"`
	RescheduleTimeZoneSkippedContacts *bool                             `json:"rescheduleTimeZoneSkippedContacts,omitempty"`
	SelfUri                           *string                           `json:"selfUri,omitempty"`
	TimeZone                          *string                           `json:"timeZone,omitempty"`
	Version                           *int                              `json:"version,omitempty"`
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

type PagedSkillCombinationListing struct {
	Entities   []*SkillCombinationInfo `json:"entities,omitempty"`
	PageCount  *int                    `json:"pageCount,omitempty"`
	PageNumber *int                    `json:"pageNumber,omitempty"`
	PageSize   *int                    `json:"pageSize,omitempty"`
	Total      *int64                  `json:"total,omitempty"`
}

type PagelessDomainEntityListingEvaluationVersion struct {
	Entities []*EvaluationVersion `json:"entities,omitempty"`
	SelfUri  *string              `json:"selfUri,omitempty"`
	Total    *int64               `json:"total,omitempty"`
}

type ParticipantBasic struct {
	Address                          *string                  `json:"address,omitempty"`
	AlertingTimeoutMs                *int                     `json:"alertingTimeoutMs,omitempty"`
	Ani                              *string                  `json:"ani,omitempty"`
	AniName                          *string                  `json:"aniName,omitempty"`
	Attributes                       map[string]string        `json:"attributes,omitempty"`
	BargedParticipantId              *string                  `json:"bargedParticipantId,omitempty"`
	Callbacks                        []*CallbackBasic         `json:"callbacks,omitempty"`
	Calls                            []*CallBasic             `json:"calls,omitempty"`
	Chats                            []*ConversationChat      `json:"chats,omitempty"`
	CoachedParticipantId             *string                  `json:"coachedParticipantId,omitempty"`
	Cobrowsesessions                 []*Cobrowsesession       `json:"cobrowsesessions,omitempty"`
	ConnectedTime                    *string                  `json:"connectedTime,omitempty"`
	ConsultParticipantId             *string                  `json:"consultParticipantId,omitempty"`
	ConversationRoutingData          *ConversationRoutingData `json:"conversationRoutingData,omitempty"`
	Dnis                             *string                  `json:"dnis,omitempty"`
	Emails                           []*Email                 `json:"emails,omitempty"`
	EndAcwTime                       *string                  `json:"endAcwTime,omitempty"`
	EndTime                          *string                  `json:"endTime,omitempty"`
	Evaluations                      []*Evaluation            `json:"evaluations,omitempty"`
	ExternalContactId                *string                  `json:"externalContactId,omitempty"`
	ExternalContactInitialDivisionId *string                  `json:"externalContactInitialDivisionId,omitempty"`
	ExternalOrganizationId           *string                  `json:"externalOrganizationId,omitempty"`
	FlaggedReason                    *string                  `json:"flaggedReason,omitempty"`
	GroupId                          *string                  `json:"groupId,omitempty"`
	Id                               *string                  `json:"id,omitempty"`
	InternalMessages                 []*InternalMessage       `json:"internalMessages,omitempty"`
	Locale                           *string                  `json:"locale,omitempty"`
	MediaRoles                       []string                 `json:"mediaRoles,omitempty"`
	Messages                         []*Message               `json:"messages,omitempty"`
	MonitoredParticipantId           *string                  `json:"monitoredParticipantId,omitempty"`
	Name                             *string                  `json:"name,omitempty"`
	ParticipantType                  *string                  `json:"participantType,omitempty"`
	Purpose                          *string                  `json:"purpose,omitempty"`
	QueueId                          *string                  `json:"queueId,omitempty"`
	QueueName                        *string                  `json:"queueName,omitempty"`
	ScreenMonitorings                []*ScreenMonitoring      `json:"screenMonitorings,omitempty"`
	ScreenRecordingState             *string                  `json:"screenRecordingState,omitempty"`
	Screenshares                     []*Screenshare           `json:"screenshares,omitempty"`
	SocialExpressions                []*SocialExpression      `json:"socialExpressions,omitempty"`
	StartAcwTime                     *string                  `json:"startAcwTime,omitempty"`
	StartTime                        *string                  `json:"startTime,omitempty"`
	TeamId                           *string                  `json:"teamId,omitempty"`
	UserId                           *string                  `json:"userId,omitempty"`
	UserUri                          *string                  `json:"userUri,omitempty"`
	Videos                           []*Video                 `json:"videos,omitempty"`
	Wrapup                           *Wrapup                  `json:"wrapup,omitempty"`
	WrapupPrompt                     *string                  `json:"wrapupPrompt,omitempty"`
	WrapupRequired                   *bool                    `json:"wrapupRequired,omitempty"`
	WrapupSkipped                    *bool                    `json:"wrapupSkipped,omitempty"`
	WrapupTimeoutMs                  *int                     `json:"wrapupTimeoutMs,omitempty"`
}

type Pattern struct {
	DaysOfWeek []string `json:"daysOfWeek,omitempty"`
	Interval   int      `json:"interval"`
	Type       string   `json:"type"`
}

type PhoneColumn struct {
	ColumnName string `json:"columnName"`
	Type       string `json:"type"`
}

type PhoneNumberColumn struct {
	CallableTimeColumnName *string `json:"callableTimeColumnName,omitempty"`
	ColumnName             *string `json:"columnName,omitempty"`
	Type                   *string `json:"type,omitempty"`
}

type PhoneNumberStatus struct {
	Callable *bool `json:"callable,omitempty"`
}

type PreprocessingRule struct {
	Find        *string `json:"find,omitempty"`
	Global      *bool   `json:"global,omitempty"`
	IgnoreCase  *bool   `json:"ignoreCase,omitempty"`
	ReplaceWith *string `json:"replaceWith,omitempty"`
}

type PresenceDefinition struct {
	Id             *string `json:"id,omitempty"`
	SelfUri        *string `json:"selfUri,omitempty"`
	SystemPresence *string `json:"systemPresence,omitempty"`
}

type QuestionGroupSettings struct {
	QuestionGroupContextId *string             `json:"questionGroupContextId,omitempty"`
	QuestionSettings       []*QuestionSettings `json:"questionSettings,omitempty"`
}

type QuestionSettings struct {
	QuestionContextId *string           `json:"questionContextId,omitempty"`
	Settings          *AiScoringSetting `json:"settings,omitempty"`
}

type Queue struct {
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

type QueueEmailAddress struct {
	Domain *DomainEntityRef `json:"domain,omitempty"`
	Route  *InboundRoute    `json:"route,omitempty"`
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

type QueueUtilizationDiagnostic struct {
	ActiveUsersInQueue        *int             `json:"activeUsersInQueue,omitempty"`
	Queue                     *DomainEntityRef `json:"queue,omitempty"`
	UsersInQueue              *int             `json:"usersInQueue,omitempty"`
	UsersNotUtilized          *int             `json:"usersNotUtilized,omitempty"`
	UsersOnACampaignCall      *int             `json:"usersOnACampaignCall,omitempty"`
	UsersOnANonCampaignCall   *int             `json:"usersOnANonCampaignCall,omitempty"`
	UsersOnDifferentEdgeGroup *int             `json:"usersOnDifferentEdgeGroup,omitempty"`
	UsersOnQueue              *int             `json:"usersOnQueue,omitempty"`
	UsersOnQueueWithStation   *int             `json:"usersOnQueueWithStation,omitempty"`
}

type Range struct {
	End                 *string `json:"end,omitempty"`
	NumberOfOccurrences *int    `json:"numberOfOccurrences,omitempty"`
	Type                string  `json:"type"`
}

type Reaction struct {
	Data         *string `json:"data,omitempty"`
	Name         *string `json:"name,omitempty"`
	ReactionType string  `json:"reactionType"`
}

type RecallEntry struct {
	MinutesBetweenAttempts *int `json:"minutesBetweenAttempts,omitempty"`
	NbrAttempts            *int `json:"nbrAttempts,omitempty"`
}

type RecordersState struct {
	AdhocState              *string `json:"adhocState,omitempty"`
	AgentExperienceState    *string `json:"agentExperienceState,omitempty"`
	CustomerExperienceState *string `json:"customerExperienceState,omitempty"`
	SnippetState            *string `json:"snippetState,omitempty"`
}

type Reoccurrence struct {
	Alterations           []*Alteration          `json:"alterations,omitempty"`
	End                   string                 `json:"end"`
	Id                    *string                `json:"id,omitempty"`
	NextOccurrenceDetails *NextOccurrenceDetails `json:"nextOccurrenceDetails,omitempty"`
	Pattern               *Pattern               `json:"pattern"`
	Range                 *Range                 `json:"range"`
	Start                 string                 `json:"start"`
	TimeZone              *string                `json:"timeZone,omitempty"`
}

type ReplyToEmailAddress struct {
	Domain *DomainEntityRef `json:"domain"`
	Route  *DomainEntityRef `json:"route"`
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

type ResponseSet struct {
	AmdSpeechDistinguishEnabled *bool                `json:"amdSpeechDistinguishEnabled,omitempty"`
	BeepDetectionEnabled        *bool                `json:"beepDetectionEnabled,omitempty"`
	DateCreated                 *string              `json:"dateCreated,omitempty"`
	DateModified                *string              `json:"dateModified,omitempty"`
	Id                          *string              `json:"id,omitempty"`
	LiveSpeakerDetectionMode    *string              `json:"liveSpeakerDetectionMode,omitempty"`
	Name                        string               `json:"name"`
	Responses                   map[string]*Reaction `json:"responses"`
	SelfUri                     *string              `json:"selfUri,omitempty"`
	Version                     *int                 `json:"version,omitempty"`
}

type ResponseSetEntityListing struct {
	Entities    []*ResponseSet `json:"entities,omitempty"`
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

type RestErrorDetail struct {
	Details    *string      `json:"details,omitempty"`
	Error      string       `json:"error"`
	UserParams []*UserParam `json:"userParams,omitempty"`
}

type Ring struct {
	Actions           *Actions              `json:"actions,omitempty"`
	ExpansionCriteria []*ExpansionCriterium `json:"expansionCriteria,omitempty"`
	MemberGroups      []*MemberGroup        `json:"memberGroups,omitempty"`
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

type RuleSet struct {
	ContactList  *DomainEntityRef `json:"contactList,omitempty"`
	DateCreated  *string          `json:"dateCreated,omitempty"`
	DateModified *string          `json:"dateModified,omitempty"`
	Id           *string          `json:"id,omitempty"`
	Name         string           `json:"name"`
	Queue        *DomainEntityRef `json:"queue,omitempty"`
	Rules        []*DialerRule    `json:"rules"`
	SelfUri      *string          `json:"selfUri,omitempty"`
	Version      *int             `json:"version,omitempty"`
}

type RuleSetDiagnostic struct {
	RuleSet  *DomainEntityRef `json:"ruleSet,omitempty"`
	Warnings []string         `json:"warnings,omitempty"`
}

type RuleSetEntityListing struct {
	Entities    []*RuleSet `json:"entities,omitempty"`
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

type ScheduleInterval struct {
	End   string `json:"end"`
	Start string `json:"start"`
}

type ScoredAgent struct {
	Agent *DomainEntityRef `json:"agent,omitempty"`
	Score *int             `json:"score,omitempty"`
}

type ScreenMonitoring struct {
	ConnectedTime    *string               `json:"connectedTime,omitempty"`
	Count            *int64                `json:"count,omitempty"`
	DisconnectType   *string               `json:"disconnectType,omitempty"`
	DisconnectedTime *string               `json:"disconnectedTime,omitempty"`
	Id               *string               `json:"id,omitempty"`
	InitialState     *string               `json:"initialState,omitempty"`
	MonitoringType   *string               `json:"monitoringType,omitempty"`
	Provider         *string               `json:"provider,omitempty"`
	ScreenMonitoring *AddressableEntityRef `json:"screenMonitoring,omitempty"`
	Segments         []*Segment            `json:"segments,omitempty"`
	State            *string               `json:"state,omitempty"`
	TargetUser       *AddressableEntityRef `json:"targetUser,omitempty"`
}

type Screenshare struct {
	AfterCallWork         *AfterCallWork `json:"afterCallWork,omitempty"`
	AfterCallWorkRequired *bool          `json:"afterCallWorkRequired,omitempty"`
	ConnectedTime         *string        `json:"connectedTime,omitempty"`
	Context               *string        `json:"context,omitempty"`
	DisconnectType        *string        `json:"disconnectType,omitempty"`
	DisconnectedTime      *string        `json:"disconnectedTime,omitempty"`
	Id                    *string        `json:"id,omitempty"`
	InitialState          *string        `json:"initialState,omitempty"`
	PeerCount             *int           `json:"peerCount,omitempty"`
	PeerId                *string        `json:"peerId,omitempty"`
	Provider              *string        `json:"provider,omitempty"`
	Segments              []*Segment     `json:"segments,omitempty"`
	Sharing               *bool          `json:"sharing,omitempty"`
	StartAlertingTime     *string        `json:"startAlertingTime,omitempty"`
	State                 *string        `json:"state,omitempty"`
	Wrapup                *Wrapup        `json:"wrapup,omitempty"`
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

type Segment struct {
	DisconnectType *string `json:"disconnectType,omitempty"`
	EndTime        string  `json:"endTime"`
	HowEnded       *string `json:"howEnded,omitempty"`
	StartTime      string  `json:"startTime"`
	Type           *string `json:"type,omitempty"`
}

type SequenceSchedule struct {
	DateCreated  *string             `json:"dateCreated,omitempty"`
	DateModified *string             `json:"dateModified,omitempty"`
	Id           *string             `json:"id,omitempty"`
	Intervals    []*ScheduleInterval `json:"intervals"`
	Name         *string             `json:"name,omitempty"`
	Recurrences  []*Reoccurrence     `json:"recurrences,omitempty"`
	SelfUri      *string             `json:"selfUri,omitempty"`
	Sequence     *DomainEntityRef    `json:"sequence"`
	TimeZone     *string             `json:"timeZone,omitempty"`
	Version      *int                `json:"version,omitempty"`
}

type ServiceLevel struct {
	DurationMs *int64   `json:"durationMs,omitempty"`
	Percentage *float64 `json:"percentage,omitempty"`
}

type SetContentTemplateActionSettings struct {
	EmailContentTemplateId    string `json:"emailContentTemplateId"`
	SmsContentTemplateId      string `json:"smsContentTemplateId"`
	WhatsAppContentTemplateId string `json:"whatsAppContentTemplateId"`
}

type SetSmsPhoneNumberActionSettings struct {
	SenderSmsPhoneNumber string `json:"senderSmsPhoneNumber"`
}

type SetWhatsAppIntegrationActionSettings struct {
	WhatsAppIntegrationId string `json:"whatsAppIntegrationId"`
}

type Signature struct {
	AlwaysIncluded   *bool   `json:"alwaysIncluded,omitempty"`
	CannedResponseId *string `json:"cannedResponseId,omitempty"`
	Enabled          *bool   `json:"enabled,omitempty"`
	InclusionType    *string `json:"inclusionType,omitempty"`
}

type SkillCombinationInfo struct {
	RemainingCount   *int64   `json:"remainingCount,omitempty"`
	SkillCombination []string `json:"skillCombination,omitempty"`
	TotalCount       *int64   `json:"totalCount,omitempty"`
}

type SkillsToRemove struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type SmsConfig struct {
	ContentTemplate      *DomainEntityRef   `json:"contentTemplate,omitempty"`
	MessageColumn        string             `json:"messageColumn"`
	PhoneColumn          string             `json:"phoneColumn"`
	SenderSmsPhoneNumber *SmsPhoneNumberRef `json:"senderSmsPhoneNumber"`
}

type SmsPhoneNumberRef struct {
	PhoneNumber string  `json:"phoneNumber"`
	SelfUri     *string `json:"selfUri,omitempty"`
}

type SocialExpression struct {
	AfterCallWork         *AfterCallWork `json:"afterCallWork,omitempty"`
	AfterCallWorkRequired *bool          `json:"afterCallWorkRequired,omitempty"`
	ConnectedTime         *string        `json:"connectedTime,omitempty"`
	DisconnectType        *string        `json:"disconnectType,omitempty"`
	DisconnectedTime      *string        `json:"disconnectedTime,omitempty"`
	Held                  *bool          `json:"held,omitempty"`
	Id                    *string        `json:"id,omitempty"`
	PeerId                *string        `json:"peerId,omitempty"`
	PreviewText           *string        `json:"previewText,omitempty"`
	Provider              *string        `json:"provider,omitempty"`
	RecordingId           *string        `json:"recordingId,omitempty"`
	ScriptId              *string        `json:"scriptId,omitempty"`
	Segments              []*Segment     `json:"segments,omitempty"`
	SocialMediaHub        *string        `json:"socialMediaHub,omitempty"`
	SocialMediaId         *string        `json:"socialMediaId,omitempty"`
	SocialUserName        *string        `json:"socialUserName,omitempty"`
	StartAlertingTime     *string        `json:"startAlertingTime,omitempty"`
	StartHoldTime         *string        `json:"startHoldTime,omitempty"`
	State                 *string        `json:"state,omitempty"`
	Wrapup                *Wrapup        `json:"wrapup,omitempty"`
}

type SplittingInformation struct {
	CreateRemainderContactList *bool   `json:"createRemainderContactList,omitempty"`
	Criteria                   *string `json:"criteria,omitempty"`
	CriteriaValue              *string `json:"criteriaValue,omitempty"`
	UseWaterfallRule           *bool   `json:"useWaterfallRule,omitempty"`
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

type TemporalUnit struct {
	DateBased         *bool     `json:"dateBased,omitempty"`
	Duration          *Duration `json:"duration,omitempty"`
	DurationEstimated *bool     `json:"durationEstimated,omitempty"`
	TimeBased         *bool     `json:"timeBased,omitempty"`
}

type TimeAndDateSubCondition struct {
	IncludeYear    *bool                         `json:"includeYear,omitempty"`
	Inverted       *bool                         `json:"inverted,omitempty"`
	Operator       *string                       `json:"operator,omitempty"`
	Range          *TimeAndDateSubConditionRange `json:"range,omitempty"`
	ThresholdValue *string                       `json:"thresholdValue,omitempty"`
	Type           *string                       `json:"type,omitempty"`
}

type TimeAndDateSubConditionRange struct {
	InSet []string `json:"inSet,omitempty"`
	Max   *string  `json:"max,omitempty"`
	Min   *string  `json:"min,omitempty"`
}

type TimeZoneMappingPreview struct {
	ContactList                               *DomainEntityRef `json:"contactList,omitempty"`
	ContactListSize                           *int64           `json:"contactListSize,omitempty"`
	ContactsInDefaultWindow                   *int64           `json:"contactsInDefaultWindow,omitempty"`
	ContactsMappedToASingleZone               *int64           `json:"contactsMappedToASingleZone,omitempty"`
	ContactsMappedToASingleZoneUsingZipCode   *int64           `json:"contactsMappedToASingleZoneUsingZipCode,omitempty"`
	ContactsMappedToMultipleZones             *int64           `json:"contactsMappedToMultipleZones,omitempty"`
	ContactsMappedToMultipleZonesUsingZipCode *int64           `json:"contactsMappedToMultipleZonesUsingZipCode,omitempty"`
	ContactsMappedUsingZipCode                map[string]int64 `json:"contactsMappedUsingZipCode,omitempty"`
	ContactsPerTimeZone                       map[string]int64 `json:"contactsPerTimeZone,omitempty"`
}

type TopicDuration struct {
	TotalMilliseconds *int64 `json:"totalMilliseconds,omitempty"`
}

type TopicOffset struct {
	CharacterCount *int64 `json:"characterCount,omitempty"`
	WordCount      *int64 `json:"wordCount,omitempty"`
}

type TranscriptTopic struct {
	Confidence            *int           `json:"confidence,omitempty"`
	Duration              *TopicDuration `json:"duration,omitempty"`
	Id                    *string        `json:"id,omitempty"`
	Name                  *string        `json:"name,omitempty"`
	Offset                *TopicOffset   `json:"offset,omitempty"`
	RecordingLocation     *int64         `json:"recordingLocation,omitempty"`
	StartTimeMilliseconds *int64         `json:"startTimeMilliseconds,omitempty"`
	TopicPhrase           *string        `json:"topicPhrase,omitempty"`
	TranscriptPhrase      *string        `json:"transcriptPhrase,omitempty"`
}

type UpdateContactColumnActionSettings struct {
	Properties   map[string]string `json:"properties"`
	UpdateOption string            `json:"updateOption"`
}

type UploadUrlResponse struct {
	Headers   map[string]string `json:"headers,omitempty"`
	UploadKey *string           `json:"uploadKey,omitempty"`
	Url       *string           `json:"url,omitempty"`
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

type UserParam struct {
	Key   *string `json:"key,omitempty"`
	Value *string `json:"value,omitempty"`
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

type UserReferenceWithName struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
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

type Video struct {
	AfterCallWork         *AfterCallWork `json:"afterCallWork,omitempty"`
	AfterCallWorkRequired *bool          `json:"afterCallWorkRequired,omitempty"`
	AudioMuted            *bool          `json:"audioMuted,omitempty"`
	ConnectedTime         *string        `json:"connectedTime,omitempty"`
	Context               *string        `json:"context,omitempty"`
	DisconnectType        *string        `json:"disconnectType,omitempty"`
	DisconnectedTime      *string        `json:"disconnectedTime,omitempty"`
	Id                    *string        `json:"id,omitempty"`
	InitialState          *string        `json:"initialState,omitempty"`
	Msids                 []string       `json:"msids,omitempty"`
	PeerCount             *int           `json:"peerCount,omitempty"`
	PeerId                *string        `json:"peerId,omitempty"`
	Provider              *string        `json:"provider,omitempty"`
	Self                  *Address       `json:"self,omitempty"`
	SharingScreen         *bool          `json:"sharingScreen,omitempty"`
	StartAlertingTime     *string        `json:"startAlertingTime,omitempty"`
	State                 *string        `json:"state,omitempty"`
	VideoMuted            *bool          `json:"videoMuted,omitempty"`
	Wrapup                *Wrapup        `json:"wrapup,omitempty"`
}

type VisibilityCondition struct {
	CombiningOperation *string          `json:"combiningOperation,omitempty"`
	Predicates         []map[string]any `json:"predicates,omitempty"`
}

type Voicemail struct {
	Id           *string `json:"id,omitempty"`
	UploadStatus *string `json:"uploadStatus,omitempty"`
}

type WhatsAppCampaignSchedule struct {
	DateCreated      *string                    `json:"dateCreated,omitempty"`
	DateModified     *string                    `json:"dateModified,omitempty"`
	Id               *string                    `json:"id,omitempty"`
	Intervals        []*ScheduleInterval        `json:"intervals"`
	Name             *string                    `json:"name,omitempty"`
	Recurrences      []*Reoccurrence            `json:"recurrences,omitempty"`
	SelfUri          *string                    `json:"selfUri,omitempty"`
	TimeZone         *string                    `json:"timeZone,omitempty"`
	Version          *int                       `json:"version,omitempty"`
	WhatsAppCampaign *DivisionedDomainEntityRef `json:"whatsAppCampaign"`
}

type WhatsAppCampaignScheduleEntityListing struct {
	Entities    []*WhatsAppCampaignSchedule `json:"entities,omitempty"`
	FirstUri    *string                     `json:"firstUri,omitempty"`
	LastUri     *string                     `json:"lastUri,omitempty"`
	NextUri     *string                     `json:"nextUri,omitempty"`
	PageCount   *int                        `json:"pageCount,omitempty"`
	PageNumber  *int                        `json:"pageNumber,omitempty"`
	PageSize    *int                        `json:"pageSize,omitempty"`
	PreviousUri *string                     `json:"previousUri,omitempty"`
	SelfUri     *string                     `json:"selfUri,omitempty"`
	Total       *int64                      `json:"total,omitempty"`
}

type WhatsAppColumn struct {
	ColumnName                string  `json:"columnName"`
	ContactableTimeColumn     *string `json:"contactableTimeColumn,omitempty"`
	ContactableTimeColumnName *string `json:"contactableTimeColumnName,omitempty"`
	Type                      string  `json:"type"`
}

type WhatsAppConfig struct {
	ContentTemplate     *DomainEntityRef      `json:"contentTemplate"`
	WhatsAppColumns     []string              `json:"whatsAppColumns"`
	WhatsAppIntegration *AddressableEntityRef `json:"whatsAppIntegration"`
}

type WorkPlanBidRanks struct {
	BiddingTieBreaker          *string `json:"biddingTieBreaker,omitempty"`
	Id                         *string `json:"id,omitempty"`
	SelfUri                    *string `json:"selfUri,omitempty"`
	WorkPlanBiddingPerformance *int    `json:"workPlanBiddingPerformance,omitempty"`
}

type WrapUpCodeMapping struct {
	DateCreated  *string             `json:"dateCreated,omitempty"`
	DateModified *string             `json:"dateModified,omitempty"`
	DefaultSet   []string            `json:"defaultSet,omitempty"`
	Id           *string             `json:"id,omitempty"`
	Mapping      map[string][]string `json:"mapping,omitempty"`
	Name         *string             `json:"name,omitempty"`
	SelfUri      *string             `json:"selfUri,omitempty"`
	Version      *int                `json:"version,omitempty"`
}

type Wrapup struct {
	Code            *string  `json:"code,omitempty"`
	DurationSeconds *int     `json:"durationSeconds,omitempty"`
	EndTime         *string  `json:"endTime,omitempty"`
	Name            *string  `json:"name,omitempty"`
	Notes           *string  `json:"notes,omitempty"`
	Provisional     *bool    `json:"provisional,omitempty"`
	Tags            []string `json:"tags,omitempty"`
}

type WritableDialerContact struct {
	Callable                  *bool                         `json:"callable,omitempty"`
	ContactListId             string                        `json:"contactListId"`
	ContactableStatus         map[string]*ContactableStatus `json:"contactableStatus,omitempty"`
	Data                      map[string]string             `json:"data"`
	DateCreated               *string                       `json:"dateCreated,omitempty"`
	DateExpiration            *string                       `json:"dateExpiration,omitempty"`
	Id                        *string                       `json:"id,omitempty"`
	LatestEmailEvaluations    map[string]*MessageEvaluation `json:"latestEmailEvaluations,omitempty"`
	LatestSmsEvaluations      map[string]*MessageEvaluation `json:"latestSmsEvaluations,omitempty"`
	LatestWhatsAppEvaluations map[string]*MessageEvaluation `json:"latestWhatsAppEvaluations,omitempty"`
	PhoneNumberStatus         map[string]*PhoneNumberStatus `json:"phoneNumberStatus,omitempty"`
	RetentionDays             *int                          `json:"retentionDays,omitempty"`
	RetentionType             *string                       `json:"retentionType,omitempty"`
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
