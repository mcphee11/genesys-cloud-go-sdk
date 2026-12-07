package routing

type Actions struct {
	SkillsToRemove []*SkillsToRemove `json:"skillsToRemove,omitempty"`
}

type AcwSettings struct {
	TimeoutMs    *int    `json:"timeoutMs,omitempty"`
	WrapupPrompt *string `json:"wrapupPrompt,omitempty"`
}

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

type AgentDirectRoutingBackupSettings struct {
	AgentWaitSeconds *int     `json:"agentWaitSeconds,omitempty"`
	BackedUpUsers    []string `json:"backedUpUsers,omitempty"`
	QueueId          *string  `json:"queueId,omitempty"`
	UserId           *string  `json:"userId,omitempty"`
	WaitForAgent     *bool    `json:"waitForAgent,omitempty"`
}

type AgentMaxUtilizationResponse struct {
	LabelUtilizations map[string]*LabelUtilizationResponse `json:"labelUtilizations,omitempty"`
	Level             *string                              `json:"level,omitempty"`
	MaxInboundCalls   *int                                 `json:"maxInboundCalls,omitempty"`
	Utilization       map[string]*MediaUtilization         `json:"utilization,omitempty"`
}

type AgentOwnedRouting struct {
	EnableAgentOwnedCallbacks  *bool `json:"enableAgentOwnedCallbacks,omitempty"`
	MaxOwnedCallbackDelayHours *int  `json:"maxOwnedCallbackDelayHours,omitempty"`
	MaxOwnedCallbackHours      *int  `json:"maxOwnedCallbackHours,omitempty"`
}

type AnswerGenerationConfig struct {
	Enabled bool `json:"enabled"`
}

type AssessmentJobListing struct {
	Entities []*BenefitAssessmentJob `json:"entities,omitempty"`
	SelfUri  *string                 `json:"selfUri,omitempty"`
	Total    *int64                  `json:"total,omitempty"`
}

type AssessmentListing struct {
	Entities    []*BenefitAssessment `json:"entities,omitempty"`
	NextUri     *string              `json:"nextUri,omitempty"`
	PreviousUri *string              `json:"previousUri,omitempty"`
	SelfUri     *string              `json:"selfUri,omitempty"`
}

type Assistant struct {
	Copilot                   *Copilot                   `json:"copilot,omitempty"`
	CreatedBy                 *UserReference             `json:"createdBy,omitempty"`
	DateCreated               *string                    `json:"dateCreated,omitempty"`
	DateModified              *string                    `json:"dateModified,omitempty"`
	GoogleDialogflowConfig    *GoogleDialogflowConfig    `json:"googleDialogflowConfig,omitempty"`
	Id                        *string                    `json:"id,omitempty"`
	KnowledgeSuggestionConfig *KnowledgeSuggestionConfig `json:"knowledgeSuggestionConfig,omitempty"`
	ModifiedBy                *UserReference             `json:"modifiedBy,omitempty"`
	Name                      string                     `json:"name"`
	SelfUri                   *string                    `json:"selfUri,omitempty"`
	State                     *string                    `json:"state,omitempty"`
	TranscriptionConfig       *TranscriptionConfig       `json:"transcriptionConfig"`
	VariationParent           *AddressableEntityRef      `json:"variationParent,omitempty"`
}

type AssistantQueue struct {
	Assistant    *Assistant `json:"assistant,omitempty"`
	DateCreated  *string    `json:"dateCreated,omitempty"`
	DateModified *string    `json:"dateModified,omitempty"`
	Id           string     `json:"id"`
	MediaTypes   []string   `json:"mediaTypes"`
	SelfUri      *string    `json:"selfUri,omitempty"`
}

type AuthorizedDomains struct {
	Outbound []string `json:"outbound,omitempty"`
}

type AutoSearchConfig struct {
	Type *string `json:"type,omitempty"`
}

type AvailableMediaType struct {
	AvailableSubTypes []string `json:"availableSubTypes,omitempty"`
	MediaType         *string  `json:"mediaType,omitempty"`
}

type AvailableMediaTypeEntityListing struct {
	Entities []*AvailableMediaType `json:"entities,omitempty"`
}

type BenefitAssessment struct {
	DateCreated    *string                              `json:"dateCreated,omitempty"`
	DateModified   *string                              `json:"dateModified,omitempty"`
	Id             *string                              `json:"id,omitempty"`
	JobId          *string                              `json:"jobId,omitempty"`
	KpiAssessments []*KeyPerformanceIndicatorAssessment `json:"kpiAssessments,omitempty"`
	Queues         []*AddressableEntityRef              `json:"queues,omitempty"`
	SelfUri        *string                              `json:"selfUri,omitempty"`
	State          *string                              `json:"state,omitempty"`
}

type BenefitAssessmentJob struct {
	DateCreated  *string `json:"dateCreated,omitempty"`
	DateModified *string `json:"dateModified,omitempty"`
	Id           *string `json:"id,omitempty"`
	SelfUri      *string `json:"selfUri,omitempty"`
	State        *string `json:"state,omitempty"`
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

type Check struct {
	Result *string `json:"result,omitempty"`
	Type   *string `json:"type,omitempty"`
}

type ComparisonPeriod struct {
	DateEnded         *string      `json:"dateEnded,omitempty"`
	DateStarted       *string      `json:"dateStarted,omitempty"`
	Id                *string      `json:"id,omitempty"`
	Kpi               *string      `json:"kpi,omitempty"`
	KpiResults        []*KpiResult `json:"kpiResults,omitempty"`
	PercentageBenefit *float64     `json:"percentageBenefit,omitempty"`
	SelfUri           *string      `json:"selfUri,omitempty"`
}

type ComparisonPeriodListing struct {
	Entities []*ComparisonPeriod `json:"entities,omitempty"`
	SelfUri  *string             `json:"selfUri,omitempty"`
	Total    *int64              `json:"total,omitempty"`
}

type Compliance struct {
	HelpSettings  []*HelpSettings  `json:"helpSettings"`
	OptInSettings []*OptInSettings `json:"optInSettings"`
	StopSettings  []*StopSettings  `json:"stopSettings"`
}

type ComplianceResponse struct {
	Message string `json:"message"`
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

type ContactCenterSettings struct {
	RemoveSkillsFromBlindTransfer *bool `json:"removeSkillsFromBlindTransfer,omitempty"`
}

type ConversationProfile struct {
	LanguageCode string `json:"languageCode"`
	Name         string `json:"name"`
}

type Copilot struct {
	AnswerGenerationConfig       *AnswerGenerationConfig       `json:"answerGenerationConfig,omitempty"`
	AutoSearchConfig             *AutoSearchConfig             `json:"autoSearchConfig,omitempty"`
	DefaultLanguage              string                        `json:"defaultLanguage"`
	EmailSummaryGenerationConfig *EmailSummaryGenerationConfig `json:"emailSummaryGenerationConfig,omitempty"`
	Enabled                      *bool                         `json:"enabled,omitempty"`
	KnowledgeAnswerConfig        *KnowledgeAnswerConfig        `json:"knowledgeAnswerConfig,omitempty"`
	LiveOnQueue                  bool                          `json:"liveOnQueue"`
	ManualSearchConfig           *ManualSearchConfig           `json:"manualSearchConfig,omitempty"`
	NluConfig                    *NluConfig                    `json:"nluConfig,omitempty"`
	NluEngineType                *string                       `json:"nluEngineType,omitempty"`
	RuleEngineConfig             *RuleEngineConfig             `json:"ruleEngineConfig,omitempty"`
	SelfUri                      *string                       `json:"selfUri,omitempty"`
	SummaryGenerationConfig      *SummaryGenerationConfig      `json:"summaryGenerationConfig,omitempty"`
	WrapupCodePredictionConfig   *WrapupCodePredictionConfig   `json:"wrapupCodePredictionConfig,omitempty"`
}

type CopilotAction struct {
	ActionType string            `json:"actionType"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

type CopilotCondition struct {
	ConditionType   string   `json:"conditionType"`
	ConditionValues []string `json:"conditionValues"`
}

type CopilotFallbackAction struct {
	ActionType string            `json:"actionType"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

type CopilotNluDomain struct {
	Id               string                   `json:"id"`
	SelfUri          *string                  `json:"selfUri,omitempty"`
	UseLatestVersion bool                     `json:"useLatestVersion"`
	Version          *CopilotNluDomainVersion `json:"version,omitempty"`
}

type CopilotNluDomainVersion struct {
	Id      string  `json:"id"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type CopilotRule struct {
	Actions    []*CopilotAction    `json:"actions"`
	Conditions []*CopilotCondition `json:"conditions"`
}

type CreateBenefitAssessmentJobRequest struct {
	DivisionIds []string `json:"divisionIds,omitempty"`
}

type CreateBenefitAssessmentRequest struct {
	QueueIds []string `json:"queueIds"`
}

type CreateKpiRequest struct {
	Description      *string           `json:"description,omitempty"`
	KpiType          string            `json:"kpiType"`
	Name             string            `json:"name"`
	Source           string            `json:"source"`
	WrapUpCodeConfig *WrapUpCodeConfig `json:"wrapUpCodeConfig,omitempty"`
}

type CreatePredictorRequest struct {
	Kpi                     string                      `json:"kpi"`
	QueueIds                []string                    `json:"queueIds"`
	RoutingTimeoutSeconds   *int                        `json:"routingTimeoutSeconds,omitempty"`
	Schedule                *PredictorSchedule          `json:"schedule,omitempty"`
	WorkloadBalancingConfig *PredictorWorkloadBalancing `json:"workloadBalancingConfig,omitempty"`
}

type CreateQueueRequest struct {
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
	Division                     *WritableDivision           `json:"division,omitempty"`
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
	Name                         string                      `json:"name"`
	OnHoldPrompt                 *DomainEntityRef            `json:"onHoldPrompt,omitempty"`
	OutboundEmailAddress         *QueueEmailAddress          `json:"outboundEmailAddress,omitempty"`
	OutboundMessagingAddresses   *QueueMessagingAddresses    `json:"outboundMessagingAddresses,omitempty"`
	PeerId                       *string                     `json:"peerId,omitempty"`
	QueueFlow                    *DomainEntityRef            `json:"queueFlow,omitempty"`
	RoutingRules                 []*RoutingRule              `json:"routingRules,omitempty"`
	ScoringMethod                *string                     `json:"scoringMethod,omitempty"`
	SelfUri                      *string                     `json:"selfUri,omitempty"`
	SkillEvaluationMethod        *string                     `json:"skillEvaluationMethod,omitempty"`
	SourceQueueId                *string                     `json:"sourceQueueId,omitempty"`
	SuppressInQueueCallRecording *bool                       `json:"suppressInQueueCallRecording,omitempty"`
	UserMemberCount              *int                        `json:"userMemberCount,omitempty"`
	WhisperPrompt                *DomainEntityRef            `json:"whisperPrompt,omitempty"`
}

type CreateRoutingSkill struct {
	DivisionId *string `json:"divisionId,omitempty"`
	Name       string  `json:"name"`
}

type CreateUtilizationLabelRequest struct {
	Name        string                   `json:"name"`
	Utilization *LabelUtilizationRequest `json:"utilization,omitempty"`
}

type CustomSmtpServerRequest struct {
	Id *string `json:"id,omitempty"`
}

type Detail struct {
	EntityId   *string `json:"entityId,omitempty"`
	EntityName *string `json:"entityName,omitempty"`
	ErrorCode  *string `json:"errorCode,omitempty"`
	FieldName  *string `json:"fieldName,omitempty"`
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

type DmarcResult struct {
	DateChecked    string    `json:"dateChecked"`
	DetectedPolicy *string   `json:"detectedPolicy,omitempty"`
	Records        []*Record `json:"records"`
	Status         string    `json:"status"`
}

type DnsRecordEntry struct {
	Host               *string `json:"host,omitempty"`
	RecordContents     *string `json:"recordContents,omitempty"`
	VerificationStatus *string `json:"verificationStatus,omitempty"`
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

type Domains struct {
	AllowExistingEmailParticipants *bool              `json:"allowExistingEmailParticipants,omitempty"`
	AllowOutboundToAnyDomainAcd    *bool              `json:"allowOutboundToAnyDomainAcd,omitempty"`
	AuthorizedDomains              *AuthorizedDomains `json:"authorizedDomains,omitempty"`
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

type EmailErrorInfo struct {
	Code    *string `json:"code,omitempty"`
	Message *string `json:"message,omitempty"`
}

type EmailMediaSettings struct {
	AlertingTimeoutSeconds       *int                 `json:"alertingTimeoutSeconds,omitempty"`
	AllOutboundEmailAddresses    []*QueueEmailAddress `json:"allOutboundEmailAddresses,omitempty"`
	AutoAnswerAlertToneSeconds   *float64             `json:"autoAnswerAlertToneSeconds,omitempty"`
	EnableAutoAnswer             *bool                `json:"enableAutoAnswer,omitempty"`
	ManualAnswerAlertToneSeconds *float64             `json:"manualAnswerAlertToneSeconds,omitempty"`
	ServiceLevel                 *ServiceLevel        `json:"serviceLevel,omitempty"`
}

type EmailOutboundDomainResult struct {
	DmarcVerificationResult *DmarcResult    `json:"dmarcVerificationResult,omitempty"`
	DnsCnameBounceRecord    *DnsRecordEntry `json:"dnsCnameBounceRecord,omitempty"`
	DnsTxtSendingRecord     *DnsRecordEntry `json:"dnsTxtSendingRecord,omitempty"`
	DomainName              *string         `json:"domainName,omitempty"`
	EmailSetting            *EmailSetting   `json:"emailSetting,omitempty"`
	SenderStatus            *string         `json:"senderStatus,omitempty"`
	SenderType              *string         `json:"senderType,omitempty"`
}

type EmailSetting struct {
	Domains *Domains `json:"domains,omitempty"`
	Id      string   `json:"id"`
	Name    string   `json:"name"`
	SelfUri *string  `json:"selfUri,omitempty"`
}

type EmailSettingEntityListing struct {
	Entities    []*EmailSetting `json:"entities,omitempty"`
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

type EmailSettingReference struct {
	Id      string  `json:"id"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type EmailSetup struct {
	RootDomain *string `json:"rootDomain,omitempty"`
}

type EmailSummaryGenerationConfig struct {
	Enabled        bool                        `json:"enabled"`
	SummarySetting *EmailSummarySettingsEntity `json:"summarySetting,omitempty"`
}

type EmailSummarySettingsEntity struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type EmployerInfo struct {
	DateHire     *string `json:"dateHire,omitempty"`
	EmployeeId   *string `json:"employeeId,omitempty"`
	EmployeeType *string `json:"employeeType,omitempty"`
	OfficialName *string `json:"officialName,omitempty"`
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

type EstimatedWaitTimePredictions struct {
	Results []*PredictionResults `json:"results"`
}

type ExpansionCriterium struct {
	Threshold *float64 `json:"threshold,omitempty"`
	Type      *string  `json:"type,omitempty"`
}

type Fallback struct {
	Actions []*CopilotFallbackAction `json:"actions,omitempty"`
	Enabled *bool                    `json:"enabled,omitempty"`
}

type Flow struct {
	Active              *bool                `json:"active,omitempty"`
	CheckedInVersion    *FlowVersion         `json:"checkedInVersion,omitempty"`
	CompatibleFlowTypes []string             `json:"compatibleFlowTypes,omitempty"`
	CurrentOperation    *Operation           `json:"currentOperation,omitempty"`
	DebugVersion        *FlowVersion         `json:"debugVersion,omitempty"`
	Deleted             *bool                `json:"deleted,omitempty"`
	Description         *string              `json:"description,omitempty"`
	Division            *WritableDivision    `json:"division,omitempty"`
	Id                  *string              `json:"id,omitempty"`
	InputSchema         map[string]any       `json:"inputSchema,omitempty"`
	LockedClient        *DomainEntityRef     `json:"lockedClient,omitempty"`
	LockedUser          *User                `json:"lockedUser,omitempty"`
	Name                string               `json:"name"`
	NluInfo             *NluInfo             `json:"nluInfo,omitempty"`
	OutputSchema        map[string]any       `json:"outputSchema,omitempty"`
	PublishedBy         *User                `json:"publishedBy,omitempty"`
	PublishedVersion    *FlowVersion         `json:"publishedVersion,omitempty"`
	SavedVersion        *FlowVersion         `json:"savedVersion,omitempty"`
	SelfUri             *string              `json:"selfUri,omitempty"`
	SupportedLanguages  []*SupportedLanguage `json:"supportedLanguages,omitempty"`
	System              *bool                `json:"system,omitempty"`
	Type                *string              `json:"type,omitempty"`
	VirtualAgentEnabled *bool                `json:"virtualAgentEnabled,omitempty"`
	WorktypeId          *string              `json:"worktypeId,omitempty"`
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

type GoogleDialogflowConfig struct {
	ConversationProfiles []*ConversationProfile `json:"conversationProfiles"`
	IntegrationId        *string                `json:"integrationId,omitempty"`
}

type GraphApiSettings struct {
	ErrorInfo   *EmailErrorInfo  `json:"errorInfo,omitempty"`
	Integration *DomainEntityRef `json:"integration,omitempty"`
	Status      *string          `json:"status,omitempty"`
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

type HelpSettings struct {
	Keyword  []string            `json:"keyword"`
	Response *ComplianceResponse `json:"response"`
}

type IdentityResolutionQueueConfig struct {
	CallOnBehalfOfQueue *OutboundQueueIdentityResolutionConfig `json:"callOnBehalfOfQueue,omitempty"`
}

type Image struct {
	ImageUri   *string `json:"imageUri,omitempty"`
	Resolution *string `json:"resolution,omitempty"`
}

type ImapSettings struct {
	ErrorInfo   *EmailErrorInfo  `json:"errorInfo,omitempty"`
	Integration *DomainEntityRef `json:"integration,omitempty"`
	Status      *string          `json:"status,omitempty"`
}

type InactivityTimeoutSettings struct {
	ActionType     *string          `json:"actionType,omitempty"`
	FlowId         *DomainEntityRef `json:"flowId,omitempty"`
	TimeoutSeconds *int             `json:"timeoutSeconds,omitempty"`
}

type InboundDomain struct {
	CustomSMTPServer        *DomainEntityRef  `json:"customSMTPServer,omitempty"`
	DmarcVerificationResult *DmarcResult      `json:"dmarcVerificationResult,omitempty"`
	EmailSetting            *EmailSetting     `json:"emailSetting,omitempty"`
	GraphApiSettings        *GraphApiSettings `json:"graphApiSettings,omitempty"`
	Id                      *string           `json:"id,omitempty"`
	ImapSettings            *ImapSettings     `json:"imapSettings,omitempty"`
	MailFromSettings        *MailFromResult   `json:"mailFromSettings,omitempty"`
	MxRecordStatus          *string           `json:"mxRecordStatus,omitempty"`
	Name                    *string           `json:"name,omitempty"`
	SelfUri                 *string           `json:"selfUri,omitempty"`
	SubDomain               *bool             `json:"subDomain,omitempty"`
}

type InboundDomainCreateRequest struct {
	CustomSMTPServer *DomainEntityRef       `json:"customSMTPServer,omitempty"`
	EmailSetting     *EmailSettingReference `json:"emailSetting,omitempty"`
	GraphApiSettings *GraphApiSettings      `json:"graphApiSettings,omitempty"`
	Id               string                 `json:"id"`
	ImapSettings     *ImapSettings          `json:"imapSettings,omitempty"`
	MailFromSettings *MailFromResult        `json:"mailFromSettings,omitempty"`
	SubDomain        *bool                  `json:"subDomain,omitempty"`
}

type InboundDomainEntityListing struct {
	Entities    []*InboundDomain `json:"entities,omitempty"`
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

type InboundDomainPatchRequest struct {
	CustomSMTPServer *DomainEntityRef       `json:"customSMTPServer,omitempty"`
	EmailSetting     *EmailSettingReference `json:"emailSetting,omitempty"`
	GraphApiSettings *GraphApiSettings      `json:"graphApiSettings,omitempty"`
	ImapSettings     *ImapSettings          `json:"imapSettings,omitempty"`
	MailFromSettings *MailFromResult        `json:"mailFromSettings,omitempty"`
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

type InboundRouteEntityListing struct {
	Entities    []*InboundRoute `json:"entities,omitempty"`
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

type KeyPerformanceIndicator struct {
	DateCreated      *string           `json:"dateCreated,omitempty"`
	DateModified     *string           `json:"dateModified,omitempty"`
	Description      *string           `json:"description,omitempty"`
	Id               *string           `json:"id,omitempty"`
	KpiGroup         *string           `json:"kpiGroup,omitempty"`
	KpiType          *string           `json:"kpiType,omitempty"`
	Name             *string           `json:"name,omitempty"`
	OptimizationType *string           `json:"optimizationType,omitempty"`
	OutcomeConfig    *OutcomeConfig    `json:"outcomeConfig,omitempty"`
	ProblemType      *string           `json:"problemType,omitempty"`
	Queues           []string          `json:"queues,omitempty"`
	SelfUri          *string           `json:"selfUri,omitempty"`
	Source           *string           `json:"source,omitempty"`
	Status           *string           `json:"status,omitempty"`
	WrapUpCodeConfig *WrapUpCodeConfig `json:"wrapUpCodeConfig,omitempty"`
}

type KeyPerformanceIndicatorAssessment struct {
	AssessmentResult *string  `json:"assessmentResult,omitempty"`
	Checks           []*Check `json:"checks,omitempty"`
	Kpi              *string  `json:"kpi,omitempty"`
}

type KeyPerformanceIndicatorEntityListing struct {
	Entities []*KeyPerformanceIndicator `json:"entities,omitempty"`
}

type KeyPerformanceIndicatorType struct {
	Id      *string  `json:"id,omitempty"`
	Sources []string `json:"sources,omitempty"`
}

type KnowledgeAnswerConfig struct {
	Enabled bool `json:"enabled"`
}

type KnowledgeBaseReference struct {
	ContentSearchEnabled *bool   `json:"contentSearchEnabled,omitempty"`
	Id                   string  `json:"id"`
	LanguageCode         *string `json:"languageCode,omitempty"`
	SelfUri              *string `json:"selfUri,omitempty"`
}

type KnowledgeBaseWithDialectReference struct {
	Id           string  `json:"id"`
	LanguageCode string  `json:"languageCode"`
	SelfUri      *string `json:"selfUri,omitempty"`
}

type KnowledgeSuggestionConfig struct {
	KnowledgeBase            *KnowledgeBaseReference              `json:"knowledgeBase,omitempty"`
	KnowledgeBases           []*KnowledgeBaseWithDialectReference `json:"knowledgeBases,omitempty"`
	ReceiveSegmentedArticles *bool                                `json:"receiveSegmentedArticles,omitempty"`
	VendorName               string                               `json:"vendorName"`
}

type KpiResult struct {
	InteractionCountOff *int64   `json:"interactionCountOff,omitempty"`
	InteractionCountOn  *int64   `json:"interactionCountOn,omitempty"`
	KpiTotalOff         *int64   `json:"kpiTotalOff,omitempty"`
	KpiTotalOn          *int64   `json:"kpiTotalOn,omitempty"`
	MediaType           *string  `json:"mediaType,omitempty"`
	PercentageBenefit   *float64 `json:"percentageBenefit,omitempty"`
}

type LabelUtilizationRequest struct {
	InterruptingLabelIds []string `json:"interruptingLabelIds,omitempty"`
	MaximumCapacity      *int     `json:"maximumCapacity,omitempty"`
}

type LabelUtilizationResponse struct {
	InterruptingLabelIds []string `json:"interruptingLabelIds,omitempty"`
	LabelName            *string  `json:"labelName,omitempty"`
	MaximumCapacity      *int     `json:"maximumCapacity,omitempty"`
}

type Language struct {
	DateModified *string `json:"dateModified,omitempty"`
	Id           *string `json:"id,omitempty"`
	Name         string  `json:"name"`
	SelfUri      *string `json:"selfUri,omitempty"`
	State        *string `json:"state,omitempty"`
	Version      *string `json:"version,omitempty"`
}

type LanguageEntityListing struct {
	Entities    []*Language `json:"entities,omitempty"`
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

type MailFromResult struct {
	MailFromDomain string    `json:"mailFromDomain"`
	Records        []*Record `json:"records,omitempty"`
	Status         *string   `json:"status,omitempty"`
}

type ManualSearchConfig struct {
	AnswerGeneration             *bool `json:"answerGeneration,omitempty"`
	ArticlesWithAnswerHighlights *bool `json:"articlesWithAnswerHighlights,omitempty"`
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

type MediaUtilization struct {
	IncludeNonAcd           *bool    `json:"includeNonAcd,omitempty"`
	InterruptableMediaTypes []string `json:"interruptableMediaTypes,omitempty"`
	MaximumCapacity         *int     `json:"maximumCapacity,omitempty"`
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

type ModelConfig struct {
	UseLatestModel bool `json:"useLatestModel"`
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

type NluConfig struct {
	Domain                    *CopilotNluDomain `json:"domain"`
	IntentConfidenceThreshold float32           `json:"intentConfidenceThreshold"`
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

type OAuthLastTokenIssued struct {
	DateIssued *string `json:"dateIssued,omitempty"`
}

type OnDemandSummaryConfig struct {
	Enabled bool `json:"enabled"`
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

type OptInSettings struct {
	Keyword  []string            `json:"keyword"`
	Response *ComplianceResponse `json:"response"`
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

type OutboundDomain struct {
	CnameVerificationResult *VerificationResult `json:"cnameVerificationResult,omitempty"`
	DkimVerificationResult  *VerificationResult `json:"dkimVerificationResult,omitempty"`
	DmarcVerificationResult *DmarcResult        `json:"dmarcVerificationResult,omitempty"`
	EmailSetting            *EmailSetting       `json:"emailSetting,omitempty"`
	Id                      string              `json:"id"`
	Name                    *string             `json:"name,omitempty"`
	SelfUri                 *string             `json:"selfUri,omitempty"`
	SenderType              *string             `json:"senderType,omitempty"`
}

type OutboundDomainCreateRequest struct {
	EmailSetting *EmailSettingReference `json:"emailSetting,omitempty"`
	Id           string                 `json:"id"`
	Name         string                 `json:"name"`
	SenderType   *string                `json:"senderType,omitempty"`
}

type OutboundDomainEntityListing struct {
	Entities    []*OutboundDomain `json:"entities,omitempty"`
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

type OutboundDomainPatchRequest struct {
	CustomSMTPServer *CustomSmtpServerRequest `json:"customSMTPServer,omitempty"`
	EmailSetting     *EmailSettingReference   `json:"emailSetting,omitempty"`
	SenderType       *string                  `json:"senderType,omitempty"`
}

type OutboundQueueIdentityResolutionConfig struct {
	Division          *WritableStarrableDivision `json:"division,omitempty"`
	ResolveIdentities bool                       `json:"resolveIdentities"`
	SelfUri           *string                    `json:"selfUri,omitempty"`
}

type OutcomeConfig struct {
	Values []string `json:"values,omitempty"`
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

type PatchPredictorRequest struct {
	RoutingTimeoutSeconds   *int                        `json:"routingTimeoutSeconds,omitempty"`
	Schedule                *PredictorSchedule          `json:"schedule,omitempty"`
	WorkloadBalancingConfig *PredictorWorkloadBalancing `json:"workloadBalancingConfig,omitempty"`
}

type PredictionResults struct {
	EstimatedWaitTimeSeconds int                   `json:"estimatedWaitTimeSeconds"`
	Formula                  string                `json:"formula"`
	Intent                   *string               `json:"intent,omitempty"`
	Label                    *AddressableEntityRef `json:"label,omitempty"`
}

type Predictor struct {
	DateCreated             *string                     `json:"dateCreated,omitempty"`
	DateModified            *string                     `json:"dateModified,omitempty"`
	ErrorCode               *string                     `json:"errorCode,omitempty"`
	Id                      *string                     `json:"id,omitempty"`
	Kpi                     string                      `json:"kpi"`
	Models                  []*PredictorModelBrief      `json:"models,omitempty"`
	Queues                  []*AddressableEntityRef     `json:"queues"`
	RoutingTimeoutSeconds   *int                        `json:"routingTimeoutSeconds,omitempty"`
	Schedule                *PredictorSchedule          `json:"schedule,omitempty"`
	SelfUri                 *string                     `json:"selfUri,omitempty"`
	State                   *string                     `json:"state,omitempty"`
	WorkloadBalancingConfig *PredictorWorkloadBalancing `json:"workloadBalancingConfig,omitempty"`
}

type PredictorListing struct {
	Entities    []*Predictor `json:"entities,omitempty"`
	NextUri     *string      `json:"nextUri,omitempty"`
	PreviousUri *string      `json:"previousUri,omitempty"`
	SelfUri     *string      `json:"selfUri,omitempty"`
}

type PredictorModel struct {
	DateCreated *string                  `json:"dateCreated,omitempty"`
	DateTrained *string                  `json:"dateTrained,omitempty"`
	Features    []*PredictorModelFeature `json:"features,omitempty"`
	Id          *string                  `json:"id,omitempty"`
	Kpi         *string                  `json:"kpi,omitempty"`
	MediaType   *string                  `json:"mediaType,omitempty"`
	Queues      []*AddressableEntityRef  `json:"queues,omitempty"`
}

type PredictorModelBrief struct {
	DateModified     *string                          `json:"dateModified,omitempty"`
	MediaType        *string                          `json:"mediaType,omitempty"`
	RetrainingErrors []*PredictorModelRetrainingError `json:"retrainingErrors,omitempty"`
	State            *string                          `json:"state,omitempty"`
}

type PredictorModelFeature struct {
	Id                   *string  `json:"id,omitempty"`
	PercentageImportance *float64 `json:"percentageImportance,omitempty"`
	Type                 *string  `json:"type,omitempty"`
}

type PredictorModelFeatureListing struct {
	Entities []*PredictorModelFeature `json:"entities,omitempty"`
}

type PredictorModelRetrainingError struct {
	DateOfFirstOccurrence string  `json:"dateOfFirstOccurrence"`
	ErrorCode             string  `json:"errorCode"`
	Id                    *string `json:"id,omitempty"`
}

type PredictorModels struct {
	Entities        []*PredictorModel `json:"entities,omitempty"`
	PredictorModels []*PredictorModel `json:"predictorModels,omitempty"`
}

type PredictorSchedule struct {
	DateStarted  *string `json:"dateStarted,omitempty"`
	ScheduleType string  `json:"scheduleType"`
}

type PredictorWorkloadBalancing struct {
	Enabled          bool `json:"enabled"`
	MaximumOccupancy *int `json:"maximumOccupancy,omitempty"`
	MinimumOccupancy *int `json:"minimumOccupancy,omitempty"`
}

type PresenceDefinition struct {
	Id             *string `json:"id,omitempty"`
	SelfUri        *string `json:"selfUri,omitempty"`
	SystemPresence *string `json:"systemPresence,omitempty"`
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

type QueueEntityListing struct {
	Entities    []*Queue `json:"entities,omitempty"`
	FirstUri    *string  `json:"firstUri,omitempty"`
	LastUri     *string  `json:"lastUri,omitempty"`
	NextUri     *string  `json:"nextUri,omitempty"`
	PageCount   *int     `json:"pageCount,omitempty"`
	PageNumber  *int     `json:"pageNumber,omitempty"`
	PageSize    *int     `json:"pageSize,omitempty"`
	PreviousUri *string  `json:"previousUri,omitempty"`
	SelfUri     *string  `json:"selfUri,omitempty"`
	Total       *int64   `json:"total,omitempty"`
}

type QueueMediaSettings struct {
	Call     *MediaSettings         `json:"call,omitempty"`
	Callback *CallbackMediaSettings `json:"callback,omitempty"`
	Chat     *MediaSettings         `json:"chat,omitempty"`
	Email    *EmailMediaSettings    `json:"email,omitempty"`
	Message  *MessageMediaSettings  `json:"message,omitempty"`
}

type QueueMember struct {
	Id            *string        `json:"id,omitempty"`
	Joined        *bool          `json:"joined,omitempty"`
	MemberBy      *string        `json:"memberBy,omitempty"`
	Name          *string        `json:"name,omitempty"`
	RingNumber    *int           `json:"ringNumber,omitempty"`
	RoutingStatus *RoutingStatus `json:"routingStatus,omitempty"`
	SelfUri       *string        `json:"selfUri,omitempty"`
	User          *User          `json:"user,omitempty"`
}

type QueueMemberEntityListing struct {
	Entities    []*QueueMember `json:"entities,omitempty"`
	FirstUri    *string        `json:"firstUri,omitempty"`
	NextUri     *string        `json:"nextUri,omitempty"`
	PageNumber  *int           `json:"pageNumber,omitempty"`
	PageSize    *int           `json:"pageSize,omitempty"`
	PreviousUri *string        `json:"previousUri,omitempty"`
	SelfUri     *string        `json:"selfUri,omitempty"`
}

type QueueMemberEntityListingV1 struct {
	Entities    []*QueueMember `json:"entities,omitempty"`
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

type QueueMessagingAddresses struct {
	OpenMessagingRecipient *DomainEntityRef `json:"openMessagingRecipient,omitempty"`
	SmsAddress             *DomainEntityRef `json:"smsAddress,omitempty"`
	WhatsAppRecipient      *DomainEntityRef `json:"whatsAppRecipient,omitempty"`
}

type QueueRequest struct {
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
	Division                     *WritableDivision           `json:"division,omitempty"`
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
	Name                         string                      `json:"name"`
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

type Recipient struct {
	CreatedBy     *User   `json:"createdBy,omitempty"`
	DateCreated   *string `json:"dateCreated,omitempty"`
	DateModified  *string `json:"dateModified,omitempty"`
	Flow          *Flow   `json:"flow,omitempty"`
	Id            *string `json:"id,omitempty"`
	MessengerType *string `json:"messengerType,omitempty"`
	ModifiedBy    *User   `json:"modifiedBy,omitempty"`
	Name          *string `json:"name,omitempty"`
	SelfUri       *string `json:"selfUri,omitempty"`
}

type RecipientFlow struct {
	Id *string `json:"id,omitempty"`
}

type RecipientListing struct {
	Entities    []*Recipient `json:"entities,omitempty"`
	FirstUri    *string      `json:"firstUri,omitempty"`
	LastUri     *string      `json:"lastUri,omitempty"`
	NextUri     *string      `json:"nextUri,omitempty"`
	PageCount   *int         `json:"pageCount,omitempty"`
	PageNumber  *int         `json:"pageNumber,omitempty"`
	PageSize    *int         `json:"pageSize,omitempty"`
	PreviousUri *string      `json:"previousUri,omitempty"`
	SelfUri     *string      `json:"selfUri,omitempty"`
	Total       *int64       `json:"total,omitempty"`
}

type RecipientRequest struct {
	Flow *RecipientFlow `json:"flow,omitempty"`
}

type Record struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	Value string `json:"value"`
}

type RequestScoredAgent struct {
	Id    *string `json:"id,omitempty"`
	Score *int    `json:"score,omitempty"`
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

type RouteIdentityResolutionConfig struct {
	Division          *WritableStarrableDivision `json:"division,omitempty"`
	ResolveIdentities bool                       `json:"resolveIdentities"`
	SelfUri           *string                    `json:"selfUri,omitempty"`
}

type RoutingConversationAttributesRequest struct {
	LabelId             *string               `json:"labelId,omitempty"`
	LanguageId          *string               `json:"languageId,omitempty"`
	Priority            *int                  `json:"priority,omitempty"`
	RequestScoredAgents []*RequestScoredAgent `json:"requestScoredAgents,omitempty"`
	SkillExpression     *string               `json:"skillExpression,omitempty"`
	SkillIds            []string              `json:"skillIds,omitempty"`
}

type RoutingConversationAttributesResponse struct {
	Label             *UtilizationLabel `json:"label,omitempty"`
	Language          *Language         `json:"language,omitempty"`
	Priority          *int              `json:"priority,omitempty"`
	ScoredAgents      []*ScoredAgent    `json:"scoredAgents,omitempty"`
	SkillExpression   *string           `json:"skillExpression,omitempty"`
	SkillExpressionId *string           `json:"skillExpressionId,omitempty"`
	Skills            []*RoutingSkill   `json:"skills,omitempty"`
}

type RoutingRule struct {
	Operator    *string  `json:"operator,omitempty"`
	Threshold   *int     `json:"threshold,omitempty"`
	WaitSeconds *float64 `json:"waitSeconds,omitempty"`
}

type RoutingSettings struct {
	ResetAgentScoreOnPresenceChange *bool `json:"resetAgentScoreOnPresenceChange,omitempty"`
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

type RuleConfig struct {
	Enabled bool         `json:"enabled"`
	Id      *string      `json:"id,omitempty"`
	Rule    *CopilotRule `json:"rule"`
}

type RuleEngineConfig struct {
	Fallback *Fallback     `json:"fallback,omitempty"`
	Rules    []*RuleConfig `json:"rules"`
}

type SMSAvailablePhoneNumberEntityListing struct {
	Entities []*SmsAvailablePhoneNumber `json:"entities,omitempty"`
}

type ScoredAgent struct {
	Agent *DomainEntityRef `json:"agent,omitempty"`
	Score *int             `json:"score,omitempty"`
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

type SkillEntityListing struct {
	Entities    []*RoutingSkill `json:"entities,omitempty"`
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

type SkillExpression struct {
	Expression *string `json:"expression,omitempty"`
	Id         *string `json:"id,omitempty"`
	Name       *string `json:"name,omitempty"`
	QueueId    *string `json:"queueId,omitempty"`
	SelfUri    *string `json:"selfUri,omitempty"`
}

type SkillExpressionData struct {
	Expression string `json:"expression"`
}

type SkillExpressionEntityListing struct {
	Entities    []*SkillExpression `json:"entities,omitempty"`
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

type SkillExpressionValidationError struct {
	Code     *string `json:"code,omitempty"`
	Message  *string `json:"message,omitempty"`
	Position *int    `json:"position,omitempty"`
}

type SkillExpressionValidationResult struct {
	Errors     []*SkillExpressionValidationError `json:"errors,omitempty"`
	Expression *string                           `json:"expression,omitempty"`
	Hint       *string                           `json:"hint,omitempty"`
	Skills     []*SkillReference                 `json:"skills,omitempty"`
	Valid      *bool                             `json:"valid,omitempty"`
}

type SkillGroup struct {
	DateCreated     *string                `json:"dateCreated,omitempty"`
	DateModified    *string                `json:"dateModified,omitempty"`
	Description     *string                `json:"description,omitempty"`
	Division        *WritableDivision      `json:"division,omitempty"`
	Id              *string                `json:"id,omitempty"`
	MemberCount     *int64                 `json:"memberCount,omitempty"`
	Name            string                 `json:"name"`
	SelfUri         *string                `json:"selfUri,omitempty"`
	SkillConditions []*SkillGroupCondition `json:"skillConditions"`
	Status          *string                `json:"status,omitempty"`
}

type SkillGroupCondition struct {
	LanguageSkillConditions []*SkillGroupLanguageCondition `json:"languageSkillConditions"`
	Operation               string                         `json:"operation"`
	RoutingSkillConditions  []*SkillGroupRoutingCondition  `json:"routingSkillConditions"`
}

type SkillGroupDefinition struct {
	DateCreated  *string           `json:"dateCreated,omitempty"`
	DateModified *string           `json:"dateModified,omitempty"`
	Description  *string           `json:"description,omitempty"`
	Division     *WritableDivision `json:"division,omitempty"`
	Id           *string           `json:"id,omitempty"`
	MemberCount  *int64            `json:"memberCount,omitempty"`
	Name         string            `json:"name"`
	SelfUri      *string           `json:"selfUri,omitempty"`
}

type SkillGroupEntityListing struct {
	Entities    []*SkillGroupDefinition `json:"entities,omitempty"`
	NextUri     *string                 `json:"nextUri,omitempty"`
	PreviousUri *string                 `json:"previousUri,omitempty"`
	SelfUri     *string                 `json:"selfUri,omitempty"`
}

type SkillGroupLanguageCondition struct {
	ChildConditions []*SkillGroupCondition `json:"childConditions,omitempty"`
	Comparator      string                 `json:"comparator"`
	LanguageSkill   string                 `json:"languageSkill"`
	Proficiency     int                    `json:"proficiency"`
}

type SkillGroupMemberDivisionList struct {
	Entities []*Division `json:"entities,omitempty"`
}

type SkillGroupMemberDivisions struct {
	AddDivisionIds    []string `json:"addDivisionIds,omitempty"`
	RemoveDivisionIds []string `json:"removeDivisionIds,omitempty"`
}

type SkillGroupMemberEntityListing struct {
	Entities    []*UserReferenceWithName `json:"entities,omitempty"`
	NextUri     *string                  `json:"nextUri,omitempty"`
	PreviousUri *string                  `json:"previousUri,omitempty"`
	SelfUri     *string                  `json:"selfUri,omitempty"`
}

type SkillGroupRoutingCondition struct {
	ChildConditions []*SkillGroupCondition `json:"childConditions,omitempty"`
	Comparator      string                 `json:"comparator"`
	Proficiency     int                    `json:"proficiency"`
	RoutingSkill    string                 `json:"routingSkill"`
}

type SkillGroupWithMemberDivisions struct {
	DateCreated     *string                `json:"dateCreated,omitempty"`
	DateModified    *string                `json:"dateModified,omitempty"`
	Description     *string                `json:"description,omitempty"`
	Division        *WritableDivision      `json:"division,omitempty"`
	Id              *string                `json:"id,omitempty"`
	MemberCount     *int64                 `json:"memberCount,omitempty"`
	MemberDivisions []string               `json:"memberDivisions,omitempty"`
	Name            string                 `json:"name"`
	SelfUri         *string                `json:"selfUri,omitempty"`
	SkillConditions []*SkillGroupCondition `json:"skillConditions"`
	Status          *string                `json:"status,omitempty"`
}

type SkillReference struct {
	Id              *string `json:"id,omitempty"`
	IsLanguageSkill *bool   `json:"isLanguageSkill,omitempty"`
	Name            *string `json:"name,omitempty"`
}

type SkillsToRemove struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type SmsAddress struct {
	City        *string `json:"city,omitempty"`
	CountryCode *string `json:"countryCode,omitempty"`
	Id          *string `json:"id,omitempty"`
	Name        *string `json:"name,omitempty"`
	PostalCode  *string `json:"postalCode,omitempty"`
	Region      *string `json:"region,omitempty"`
	SelfUri     *string `json:"selfUri,omitempty"`
	Street      *string `json:"street,omitempty"`
	Validated   *bool   `json:"validated,omitempty"`
}

type SmsAddressEntityListing struct {
	Entities    []*SmsAddress `json:"entities,omitempty"`
	FirstUri    *string       `json:"firstUri,omitempty"`
	LastUri     *string       `json:"lastUri,omitempty"`
	NextUri     *string       `json:"nextUri,omitempty"`
	PageCount   *int          `json:"pageCount,omitempty"`
	PageNumber  *int          `json:"pageNumber,omitempty"`
	PageSize    *int          `json:"pageSize,omitempty"`
	PreviousUri *string       `json:"previousUri,omitempty"`
	SelfUri     *string       `json:"selfUri,omitempty"`
	Total       *int64        `json:"total,omitempty"`
}

type SmsAddressProvision struct {
	AutoCorrectAddress *bool   `json:"autoCorrectAddress,omitempty"`
	City               string  `json:"city"`
	CountryCode        string  `json:"countryCode"`
	Id                 *string `json:"id,omitempty"`
	Name               string  `json:"name"`
	PostalCode         string  `json:"postalCode"`
	Region             string  `json:"region"`
	SelfUri            *string `json:"selfUri,omitempty"`
	Street             string  `json:"street"`
}

type SmsAvailablePhoneNumber struct {
	AddressRequirement *string  `json:"addressRequirement,omitempty"`
	Capabilities       []string `json:"capabilities,omitempty"`
	City               *string  `json:"city,omitempty"`
	CountryCode        *string  `json:"countryCode,omitempty"`
	Id                 *string  `json:"id,omitempty"`
	Name               *string  `json:"name,omitempty"`
	PhoneNumber        *string  `json:"phoneNumber,omitempty"`
	PhoneNumberType    *string  `json:"phoneNumberType,omitempty"`
	Region             *string  `json:"region,omitempty"`
	SelfUri            *string  `json:"selfUri,omitempty"`
}

type SmsIdentityResolutionConfig struct {
	Division          *WritableStarrableDivision `json:"division,omitempty"`
	ResolveIdentities bool                       `json:"resolveIdentities"`
	SelfUri           *string                    `json:"selfUri,omitempty"`
}

type SmsPhoneNumber struct {
	AddressId                   *SmsAddress                `json:"addressId,omitempty"`
	AutoRenewable               *string                    `json:"autoRenewable,omitempty"`
	CancellationDate            *string                    `json:"cancellationDate,omitempty"`
	Capabilities                []string                   `json:"capabilities,omitempty"`
	Compliance                  *Compliance                `json:"compliance,omitempty"`
	Country                     *string                    `json:"country,omitempty"`
	CountryCode                 *string                    `json:"countryCode,omitempty"`
	CreatedBy                   *User                      `json:"createdBy,omitempty"`
	DateCreated                 *string                    `json:"dateCreated,omitempty"`
	DateModified                *string                    `json:"dateModified,omitempty"`
	Id                          *string                    `json:"id,omitempty"`
	Integration                 *DomainEntityRef           `json:"integration,omitempty"`
	ModifiedBy                  *User                      `json:"modifiedBy,omitempty"`
	Name                        *string                    `json:"name,omitempty"`
	PhoneNumber                 string                     `json:"phoneNumber"`
	PhoneNumberStatus           *string                    `json:"phoneNumberStatus,omitempty"`
	PhoneNumberType             *string                    `json:"phoneNumberType,omitempty"`
	ProvisionedThroughPureCloud *bool                      `json:"provisionedThroughPureCloud,omitempty"`
	ProvisioningStatus          *SmsProvisioningStatus     `json:"provisioningStatus,omitempty"`
	PurchaseDate                *string                    `json:"purchaseDate,omitempty"`
	RenewalDate                 *string                    `json:"renewalDate,omitempty"`
	SelfUri                     *string                    `json:"selfUri,omitempty"`
	ShortCodeBillingType        *string                    `json:"shortCodeBillingType,omitempty"`
	SupportedContent            *SupportedContentReference `json:"supportedContent,omitempty"`
	SupportsMms                 *bool                      `json:"supportsMms,omitempty"`
	SupportsSms                 *bool                      `json:"supportsSms,omitempty"`
	SupportsVoice               *bool                      `json:"supportsVoice,omitempty"`
	Version                     int                        `json:"version"`
}

type SmsPhoneNumberEntityListing struct {
	Entities    []*SmsPhoneNumber `json:"entities,omitempty"`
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

type SmsPhoneNumberImport struct {
	Compliance       *Compliance                `json:"compliance,omitempty"`
	CountryCode      string                     `json:"countryCode"`
	Id               *string                    `json:"id,omitempty"`
	IntegrationId    string                     `json:"integrationId"`
	PhoneNumber      string                     `json:"phoneNumber"`
	PhoneNumberType  string                     `json:"phoneNumberType"`
	SelfUri          *string                    `json:"selfUri,omitempty"`
	SupportedContent *SupportedContentReference `json:"supportedContent,omitempty"`
}

type SmsPhoneNumberPatchRequest struct {
	Id               *string                    `json:"id,omitempty"`
	SelfUri          *string                    `json:"selfUri,omitempty"`
	SupportedContent *SupportedContentReference `json:"supportedContent,omitempty"`
}

type SmsPhoneNumberProvision struct {
	AddressId        *string                    `json:"addressId,omitempty"`
	CountryCode      string                     `json:"countryCode"`
	Id               *string                    `json:"id,omitempty"`
	Name             *string                    `json:"name,omitempty"`
	PhoneNumber      string                     `json:"phoneNumber"`
	PhoneNumberType  string                     `json:"phoneNumberType"`
	SelfUri          *string                    `json:"selfUri,omitempty"`
	SupportedContent *SupportedContentReference `json:"supportedContent,omitempty"`
}

type SmsProvisioningStatus struct {
	Action  *string    `json:"action,omitempty"`
	Error   *ErrorBody `json:"error,omitempty"`
	State   *string    `json:"state,omitempty"`
	Version *int64     `json:"version,omitempty"`
}

type StarrableDivision struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type StopSettings struct {
	Keyword  []string            `json:"keyword"`
	Response *ComplianceResponse `json:"response"`
}

type SummaryGenerationConfig struct {
	Enabled               bool                   `json:"enabled"`
	ModelConfig           *ModelConfig           `json:"modelConfig,omitempty"`
	OnDemandSummaryConfig *OnDemandSummaryConfig `json:"onDemandSummaryConfig,omitempty"`
	RetentionSeconds      *int                   `json:"retentionSeconds,omitempty"`
	SummarySetting        *SummarySettingEntity  `json:"summarySetting,omitempty"`
}

type SummarySettingEntity struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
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

type TestMessage struct {
	From     *EmailAddress   `json:"from"`
	HtmlBody *string         `json:"htmlBody,omitempty"`
	Id       *string         `json:"id,omitempty"`
	Subject  *string         `json:"subject,omitempty"`
	TextBody string          `json:"textBody"`
	Time     *string         `json:"time,omitempty"`
	To       []*EmailAddress `json:"to"`
}

type TranscriptionConfig struct {
	VendorName string `json:"vendorName"`
}

type TranscriptionSettings struct {
	ContentSearchEnabled             *bool  `json:"contentSearchEnabled,omitempty"`
	LowLatencyTranscriptionEnabled   *bool  `json:"lowLatencyTranscriptionEnabled,omitempty"`
	PciDssRedactionEnabled           *bool  `json:"pciDssRedactionEnabled,omitempty"`
	PiiRedactionEnabled              *bool  `json:"piiRedactionEnabled,omitempty"`
	Transcription                    string `json:"transcription"`
	TranscriptionConfidenceThreshold int    `json:"transcriptionConfidenceThreshold"`
}

type UpdateKpiRequest struct {
	Description *string `json:"description,omitempty"`
	Name        *string `json:"name,omitempty"`
	Status      *string `json:"status,omitempty"`
}

type UpdateSkillDivisionRequest struct {
	DivisionId *string `json:"divisionId,omitempty"`
}

type UpdateUtilizationLabelRequest struct {
	Name string `json:"name"`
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

type UserQueue struct {
	AcwSettings                  *AcwSettings                `json:"acwSettings,omitempty"`
	AgentOwnedRouting            *AgentOwnedRouting          `json:"agentOwnedRouting,omitempty"`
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
	Joined                       *bool                       `json:"joined,omitempty"`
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

type UserQueueEntityListing struct {
	Entities    []*UserQueue `json:"entities,omitempty"`
	FirstUri    *string      `json:"firstUri,omitempty"`
	LastUri     *string      `json:"lastUri,omitempty"`
	NextUri     *string      `json:"nextUri,omitempty"`
	PageCount   *int         `json:"pageCount,omitempty"`
	PageNumber  *int         `json:"pageNumber,omitempty"`
	PageSize    *int         `json:"pageSize,omitempty"`
	PreviousUri *string      `json:"previousUri,omitempty"`
	SelfUri     *string      `json:"selfUri,omitempty"`
	Total       *int64       `json:"total,omitempty"`
}

type UserReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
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

type UserSkillGroupEntityListing struct {
	Entities    []*SkillGroup `json:"entities,omitempty"`
	NextUri     *string       `json:"nextUri,omitempty"`
	PreviousUri *string       `json:"previousUri,omitempty"`
	SelfUri     *string       `json:"selfUri,omitempty"`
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

type UtilizationLabel struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type UtilizationLabelEntityListing struct {
	Entities    []*UtilizationLabel `json:"entities,omitempty"`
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

type UtilizationRequest struct {
	LabelUtilizations map[string]*LabelUtilizationRequest `json:"labelUtilizations,omitempty"`
	MaxInboundCalls   *int                                `json:"maxInboundCalls,omitempty"`
	Utilization       map[string]*MediaUtilization        `json:"utilization,omitempty"`
}

type UtilizationResponse struct {
	LabelUtilizations map[string]*LabelUtilizationResponse `json:"labelUtilizations,omitempty"`
	MaxInboundCalls   *int                                 `json:"maxInboundCalls,omitempty"`
	Utilization       map[string]*MediaUtilization         `json:"utilization,omitempty"`
}

type VerificationResult struct {
	Records []*Record `json:"records,omitempty"`
	Status  *string   `json:"status,omitempty"`
}

type WorkPlanBidRanks struct {
	BiddingTieBreaker          *string `json:"biddingTieBreaker,omitempty"`
	Id                         *string `json:"id,omitempty"`
	SelfUri                    *string `json:"selfUri,omitempty"`
	WorkPlanBiddingPerformance *int    `json:"workPlanBiddingPerformance,omitempty"`
}

type WrapUpCodeConfig struct {
	Values []string `json:"values"`
}

type WrapUpCodeReference struct {
	Id *string `json:"id,omitempty"`
}

type WrapupCode struct {
	CreatedBy    *string            `json:"createdBy,omitempty"`
	DateCreated  *string            `json:"dateCreated,omitempty"`
	DateModified *string            `json:"dateModified,omitempty"`
	Description  *string            `json:"description,omitempty"`
	Division     *StarrableDivision `json:"division,omitempty"`
	Id           *string            `json:"id,omitempty"`
	ModifiedBy   *string            `json:"modifiedBy,omitempty"`
	Name         string             `json:"name"`
	SelfUri      *string            `json:"selfUri,omitempty"`
}

type WrapupCodeEntityListing struct {
	Entities    []*WrapupCode `json:"entities,omitempty"`
	FirstUri    *string       `json:"firstUri,omitempty"`
	LastUri     *string       `json:"lastUri,omitempty"`
	NextUri     *string       `json:"nextUri,omitempty"`
	PageCount   *int          `json:"pageCount,omitempty"`
	PageNumber  *int          `json:"pageNumber,omitempty"`
	PageSize    *int          `json:"pageSize,omitempty"`
	PreviousUri *string       `json:"previousUri,omitempty"`
	SelfUri     *string       `json:"selfUri,omitempty"`
	Total       *int64        `json:"total,omitempty"`
}

type WrapupCodePredictionConfig struct {
	Enabled bool `json:"enabled"`
}

type WrapupCodeRequest struct {
	CreatedBy    *string                    `json:"createdBy,omitempty"`
	DateCreated  *string                    `json:"dateCreated,omitempty"`
	DateModified *string                    `json:"dateModified,omitempty"`
	Description  *string                    `json:"description,omitempty"`
	Division     *WritableStarrableDivision `json:"division,omitempty"`
	Id           *string                    `json:"id,omitempty"`
	ModifiedBy   *string                    `json:"modifiedBy,omitempty"`
	Name         string                     `json:"name"`
	SelfUri      *string                    `json:"selfUri,omitempty"`
}

type WritableDivision struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type WritableEntity struct {
	Id *string `json:"id,omitempty"`
}

type WritableStarrableDivision struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}
