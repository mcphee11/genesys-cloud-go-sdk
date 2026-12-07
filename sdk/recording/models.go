package recording

type AcknowledgeScreenRecordingRequest struct {
	ConversationId *string `json:"conversationId,omitempty"`
	ParticipantJid *string `json:"participantJid,omitempty"`
	RoomId         *string `json:"roomId,omitempty"`
}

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

type AgentOwnedRouting struct {
	EnableAgentOwnedCallbacks  *bool `json:"enableAgentOwnedCallbacks,omitempty"`
	MaxOwnedCallbackDelayHours *int  `json:"maxOwnedCallbackDelayHours,omitempty"`
	MaxOwnedCallbackHours      *int  `json:"maxOwnedCallbackHours,omitempty"`
}

type AiScoringSetting struct {
	Enabled *bool `json:"enabled,omitempty"`
}

type AiScoringSettings struct {
	Id                    *string                  `json:"id,omitempty"`
	QuestionGroupSettings []*QuestionGroupSettings `json:"questionGroupSettings,omitempty"`
	SelfUri               *string                  `json:"selfUri,omitempty"`
}

type Annotation struct {
	AbsoluteDurationMs  *int64        `json:"absoluteDurationMs,omitempty"`
	AbsoluteLocation    *int64        `json:"absoluteLocation,omitempty"`
	Annotations         []*Annotation `json:"annotations,omitempty"`
	Description         *string       `json:"description,omitempty"`
	DurationMs          *int64        `json:"durationMs,omitempty"`
	Id                  *string       `json:"id,omitempty"`
	Location            *int64        `json:"location,omitempty"`
	Name                *string       `json:"name,omitempty"`
	RealtimeLocation    *int64        `json:"realtimeLocation,omitempty"`
	Reason              *string       `json:"reason,omitempty"`
	RecordingDurationMs *int64        `json:"recordingDurationMs,omitempty"`
	RecordingLocation   *int64        `json:"recordingLocation,omitempty"`
	SelfUri             *string       `json:"selfUri,omitempty"`
	Type                *string       `json:"type,omitempty"`
	User                *User         `json:"user,omitempty"`
}

type AnswerOption struct {
	AssistanceConditions []*AssistanceCondition `json:"assistanceConditions,omitempty"`
	BuiltInType          *string                `json:"builtInType,omitempty"`
	ContextId            *string                `json:"contextId,omitempty"`
	Id                   *string                `json:"id,omitempty"`
	Text                 *string                `json:"text,omitempty"`
	Value                *int                   `json:"value,omitempty"`
}

type AppleOpaqueId struct {
	Value *string `json:"value,omitempty"`
}

type ArchiveRetention struct {
	Days          *int    `json:"days,omitempty"`
	StorageMedium *string `json:"storageMedium,omitempty"`
}

type AssistanceCondition struct {
	Operator *string  `json:"operator,omitempty"`
	TopicIds []string `json:"topicIds,omitempty"`
}

type AsyncConversationQuery struct {
	ConversationFilters        []*ConversationDetailQueryFilter `json:"conversationFilters,omitempty"`
	EvaluationFilters          []*EvaluationDetailQueryFilter   `json:"evaluationFilters,omitempty"`
	Interval                   string                           `json:"interval"`
	Limit                      *int                             `json:"limit,omitempty"`
	Order                      *string                          `json:"order,omitempty"`
	OrderBy                    *string                          `json:"orderBy,omitempty"`
	ResolutionFilters          []*ResolutionDetailQueryFilter   `json:"resolutionFilters,omitempty"`
	SegmentFilters             []*SegmentDetailQueryFilter      `json:"segmentFilters,omitempty"`
	StartOfDayIntervalMatching *bool                            `json:"startOfDayIntervalMatching,omitempty"`
	SurveyFilters              []*SurveyDetailQueryFilter       `json:"surveyFilters,omitempty"`
}

type BatchDownloadJobResult struct {
	ContentType    *string `json:"contentType,omitempty"`
	ConversationId *string `json:"conversationId,omitempty"`
	ErrorMsg       *string `json:"errorMsg,omitempty"`
	RecordingId    *string `json:"recordingId,omitempty"`
	ResultUrl      *string `json:"resultUrl,omitempty"`
}

type BatchDownloadJobStatusResult struct {
	ErrorCount          *int                      `json:"errorCount,omitempty"`
	ExpectedResultCount *int                      `json:"expectedResultCount,omitempty"`
	Id                  *string                   `json:"id,omitempty"`
	JobId               *string                   `json:"jobId,omitempty"`
	ResultCount         *int                      `json:"resultCount,omitempty"`
	Results             []*BatchDownloadJobResult `json:"results,omitempty"`
	SelfUri             *string                   `json:"selfUri,omitempty"`
	Status              *string                   `json:"status,omitempty"`
}

type BatchDownloadJobSubmission struct {
	BatchDownloadRequestList []*BatchDownloadRequest `json:"batchDownloadRequestList"`
}

type BatchDownloadJobSubmissionResult struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type BatchDownloadRequest struct {
	ConversationId *string `json:"conversationId,omitempty"`
	RecordingId    *string `json:"recordingId,omitempty"`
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

type ButtonResponse struct {
	MessageType          *string `json:"messageType,omitempty"`
	OriginatingMessageId *string `json:"originatingMessageId,omitempty"`
	Payload              *string `json:"payload,omitempty"`
	Text                 *string `json:"text,omitempty"`
	Type                 *string `json:"type,omitempty"`
}

type CalibrationAssignment struct {
	Calibrator      *User           `json:"calibrator,omitempty"`
	EvaluationForm  *EvaluationForm `json:"evaluationForm,omitempty"`
	Evaluators      []*User         `json:"evaluators,omitempty"`
	ExpertEvaluator *User           `json:"expertEvaluator,omitempty"`
}

type CallMediaPolicy struct {
	Actions    *PolicyActions             `json:"actions,omitempty"`
	Conditions *CallMediaPolicyConditions `json:"conditions,omitempty"`
}

type CallMediaPolicyConditions struct {
	DateRanges  []string           `json:"dateRanges,omitempty"`
	Directions  []string           `json:"directions,omitempty"`
	Duration    *DurationCondition `json:"duration,omitempty"`
	ForQueues   []*Queue           `json:"forQueues,omitempty"`
	ForUsers    []*PolicyUser      `json:"forUsers,omitempty"`
	Languages   []*Language        `json:"languages,omitempty"`
	Teams       []*Team            `json:"teams,omitempty"`
	TimeAllowed *TimeAllowed       `json:"timeAllowed,omitempty"`
	WrapupCodes []*WrapupCode      `json:"wrapupCodes,omitempty"`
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

type Card struct {
	Actions       []*CardAction `json:"actions,omitempty"`
	DefaultAction *CardAction   `json:"defaultAction,omitempty"`
	Description   *string       `json:"description,omitempty"`
	Title         *string       `json:"title,omitempty"`
	Url           *string       `json:"url,omitempty"`
}

type CardAction struct {
	IsSelected *bool   `json:"isSelected,omitempty"`
	Payload    *string `json:"payload,omitempty"`
	Text       *string `json:"text,omitempty"`
	Type       *string `json:"type,omitempty"`
	Url        *string `json:"url,omitempty"`
}

type Chat struct {
	JabberId *string `json:"jabberId,omitempty"`
}

type ChatMediaPolicy struct {
	Actions    *PolicyActions             `json:"actions,omitempty"`
	Conditions *ChatMediaPolicyConditions `json:"conditions,omitempty"`
}

type ChatMediaPolicyConditions struct {
	DateRanges  []string           `json:"dateRanges,omitempty"`
	Duration    *DurationCondition `json:"duration,omitempty"`
	ForQueues   []*Queue           `json:"forQueues,omitempty"`
	ForUsers    []*PolicyUser      `json:"forUsers,omitempty"`
	Languages   []*Language        `json:"languages,omitempty"`
	Teams       []*Team            `json:"teams,omitempty"`
	TimeAllowed *TimeAllowed       `json:"timeAllowed,omitempty"`
	WrapupCodes []*WrapupCode      `json:"wrapupCodes,omitempty"`
}

type ChatMessage struct {
	Body                  *string          `json:"body,omitempty"`
	BodyType              *string          `json:"bodyType,omitempty"`
	Chat                  *string          `json:"chat,omitempty"`
	From                  *string          `json:"from,omitempty"`
	Id                    *string          `json:"id,omitempty"`
	Message               *string          `json:"message,omitempty"`
	ParticipantPurpose    *string          `json:"participantPurpose,omitempty"`
	SenderCommunicationId *string          `json:"senderCommunicationId,omitempty"`
	To                    *string          `json:"to,omitempty"`
	Type                  *string          `json:"type,omitempty"`
	User                  *ChatMessageUser `json:"user,omitempty"`
	Utc                   *string          `json:"utc,omitempty"`
}

type ChatMessageUser struct {
	DisplayName *string  `json:"displayName,omitempty"`
	Id          *string  `json:"id,omitempty"`
	Images      []*Image `json:"images,omitempty"`
	Name        *string  `json:"name,omitempty"`
	Username    *string  `json:"username,omitempty"`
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

type ContactAddress struct {
	Address1    *string `json:"address1,omitempty"`
	Address2    *string `json:"address2,omitempty"`
	City        *string `json:"city,omitempty"`
	CountryCode *string `json:"countryCode,omitempty"`
	PostalCode  *string `json:"postalCode,omitempty"`
	State       *string `json:"state,omitempty"`
}

type ContactAddressableEntityRef struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type ContactIdentifier struct {
	DateCreated    *string                    `json:"dateCreated,omitempty"`
	Division       *WritableStarrableDivision `json:"division,omitempty"`
	ExternalSource *ExternalSource            `json:"externalSource,omitempty"`
	PortfolioId    *string                    `json:"portfolioId,omitempty"`
	Type           string                     `json:"type"`
	Value          string                     `json:"value"`
}

type ConversationContentReceivedReplyMessage struct {
	ButtonLabel *string `json:"buttonLabel,omitempty"`
	Header      *string `json:"header,omitempty"`
	ImageUrl    *string `json:"imageUrl,omitempty"`
	Subtitle    *string `json:"subtitle,omitempty"`
	Title       *string `json:"title,omitempty"`
}

type ConversationDeletionProtectionQuery struct {
	ConversationIds []string `json:"conversationIds"`
}

type ConversationDetailQueryClause struct {
	Predicates []*ConversationDetailQueryPredicate `json:"predicates"`
	Type       string                              `json:"type"`
}

type ConversationDetailQueryFilter struct {
	Clauses    []*ConversationDetailQueryClause    `json:"clauses,omitempty"`
	Predicates []*ConversationDetailQueryPredicate `json:"predicates,omitempty"`
	Type       string                              `json:"type"`
}

type ConversationDetailQueryPredicate struct {
	Dimension *string       `json:"dimension,omitempty"`
	Metric    *string       `json:"metric,omitempty"`
	Operator  *string       `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      *string       `json:"type,omitempty"`
	Value     *string       `json:"value,omitempty"`
}

type ConversationEventCoBrowse struct {
	SessionId        *string `json:"sessionId,omitempty"`
	SessionJoinToken *string `json:"sessionJoinToken,omitempty"`
	Type             string  `json:"type"`
}

type ConversationEventPresence struct {
	ReceivedMessage *ConversationContentReceivedReplyMessage `json:"receivedMessage,omitempty"`
	ReplyMessage    *ConversationContentReceivedReplyMessage `json:"replyMessage,omitempty"`
	Type            string                                   `json:"type"`
}

type ConversationEventTyping struct {
	Duration *int64 `json:"duration,omitempty"`
	Type     string `json:"type"`
}

type ConversationEventVideo struct {
	Jwt        *string `json:"jwt,omitempty"`
	OfferingId *string `json:"offeringId,omitempty"`
	Type       string  `json:"type"`
}

type ConversationMessageEvent struct {
	CoBrowse  *ConversationEventCoBrowse `json:"coBrowse,omitempty"`
	EventType string                     `json:"eventType"`
	Presence  *ConversationEventPresence `json:"presence,omitempty"`
	Typing    *ConversationEventTyping   `json:"typing,omitempty"`
	Video     *ConversationEventVideo    `json:"video,omitempty"`
}

type ConversationReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type CrossPlatformCallMediaPolicy struct {
	Actions    *CrossPlatformPolicyActions `json:"actions,omitempty"`
	Conditions *CallMediaPolicyConditions  `json:"conditions,omitempty"`
}

type CrossPlatformChatMediaPolicy struct {
	Actions    *CrossPlatformPolicyActions `json:"actions,omitempty"`
	Conditions *ChatMediaPolicyConditions  `json:"conditions,omitempty"`
}

type CrossPlatformEmailMediaPolicy struct {
	Actions    *CrossPlatformPolicyActions `json:"actions,omitempty"`
	Conditions *EmailMediaPolicyConditions `json:"conditions,omitempty"`
}

type CrossPlatformMediaPolicies struct {
	CallPolicy    *CrossPlatformCallMediaPolicy    `json:"callPolicy,omitempty"`
	ChatPolicy    *CrossPlatformChatMediaPolicy    `json:"chatPolicy,omitempty"`
	EmailPolicy   *CrossPlatformEmailMediaPolicy   `json:"emailPolicy,omitempty"`
	MessagePolicy *CrossPlatformMessageMediaPolicy `json:"messagePolicy,omitempty"`
}

type CrossPlatformMessageMediaPolicy struct {
	Actions    *CrossPlatformPolicyActions   `json:"actions,omitempty"`
	Conditions *MessageMediaPolicyConditions `json:"conditions,omitempty"`
}

type CrossPlatformPolicy struct {
	Actions       *CrossPlatformPolicyActions `json:"actions,omitempty"`
	Conditions    *PolicyConditions           `json:"conditions,omitempty"`
	CreatedDate   *string                     `json:"createdDate,omitempty"`
	Description   *string                     `json:"description,omitempty"`
	Enabled       *bool                       `json:"enabled,omitempty"`
	Id            *string                     `json:"id,omitempty"`
	MediaPolicies *CrossPlatformMediaPolicies `json:"mediaPolicies,omitempty"`
	ModifiedDate  *string                     `json:"modifiedDate,omitempty"`
	Name          *string                     `json:"name,omitempty"`
	Order         *int                        `json:"order,omitempty"`
	PolicyErrors  *PolicyErrors               `json:"policyErrors,omitempty"`
	SelfUri       *string                     `json:"selfUri,omitempty"`
}

type CrossPlatformPolicyActions struct {
	AlwaysDelete                   *bool                          `json:"alwaysDelete,omitempty"`
	AssignCalibrations             []*CalibrationAssignment       `json:"assignCalibrations,omitempty"`
	AssignEvaluations              []*EvaluationAssignment        `json:"assignEvaluations,omitempty"`
	AssignMeteredAssignmentByAgent []*MeteredAssignmentByAgent    `json:"assignMeteredAssignmentByAgent,omitempty"`
	AssignMeteredEvaluations       []*MeteredEvaluationAssignment `json:"assignMeteredEvaluations,omitempty"`
	DeleteRecording                *bool                          `json:"deleteRecording,omitempty"`
	IntegrationExport              *IntegrationExport             `json:"integrationExport,omitempty"`
	RetainRecording                *bool                          `json:"retainRecording,omitempty"`
	RetentionDuration              *RetentionDuration             `json:"retentionDuration,omitempty"`
}

type CrossPlatformPolicyCreate struct {
	Actions       *CrossPlatformPolicyActions `json:"actions,omitempty"`
	Conditions    *PolicyConditions           `json:"conditions,omitempty"`
	CreatedDate   *string                     `json:"createdDate,omitempty"`
	Description   *string                     `json:"description,omitempty"`
	Enabled       *bool                       `json:"enabled,omitempty"`
	Id            *string                     `json:"id,omitempty"`
	MediaPolicies *CrossPlatformMediaPolicies `json:"mediaPolicies,omitempty"`
	ModifiedDate  *string                     `json:"modifiedDate,omitempty"`
	Name          string                      `json:"name"`
	Order         *int                        `json:"order,omitempty"`
	PolicyErrors  *PolicyErrors               `json:"policyErrors,omitempty"`
	SelfUri       *string                     `json:"selfUri,omitempty"`
}

type CrossPlatformPolicyUpdate struct {
	Enabled *bool `json:"enabled,omitempty"`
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

type DatePicker struct {
	DatePickerAvailableDateTimes []*DatePickerAvailableDateTime `json:"datePickerAvailableDateTimes"`
	DateSelected                 *string                        `json:"dateSelected,omitempty"`
	Id                           *string                        `json:"id,omitempty"`
	Subtitle                     *string                        `json:"subtitle,omitempty"`
	Title                        *string                        `json:"title,omitempty"`
}

type DatePickerAvailableDateTime struct {
	DateTime *string `json:"dateTime,omitempty"`
	Duration *int64  `json:"duration,omitempty"`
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

type DeleteRetention struct {
	Days *int `json:"days,omitempty"`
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

type DurationCondition struct {
	DurationMode     *string `json:"durationMode,omitempty"`
	DurationOperator *string `json:"durationOperator,omitempty"`
	DurationRange    *string `json:"durationRange,omitempty"`
	DurationTarget   *string `json:"durationTarget,omitempty"`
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

type EmailAttachment struct {
	AttachmentId  *string `json:"attachmentId,omitempty"`
	ContentLength *int    `json:"contentLength,omitempty"`
	ContentPath   *string `json:"contentPath,omitempty"`
	ContentType   *string `json:"contentType,omitempty"`
	Name          *string `json:"name,omitempty"`
}

type EmailMediaPolicy struct {
	Actions    *PolicyActions              `json:"actions,omitempty"`
	Conditions *EmailMediaPolicyConditions `json:"conditions,omitempty"`
}

type EmailMediaPolicyConditions struct {
	CustomerParticipation *string       `json:"customerParticipation,omitempty"`
	DateRanges            []string      `json:"dateRanges,omitempty"`
	ForQueues             []*Queue      `json:"forQueues,omitempty"`
	ForUsers              []*PolicyUser `json:"forUsers,omitempty"`
	Languages             []*Language   `json:"languages,omitempty"`
	Teams                 []*Team       `json:"teams,omitempty"`
	TimeAllowed           *TimeAllowed  `json:"timeAllowed,omitempty"`
	WrapupCodes           []*WrapupCode `json:"wrapupCodes,omitempty"`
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

type EncryptionKey struct {
	CreateDate                   *string                       `json:"createDate,omitempty"`
	Id                           *string                       `json:"id,omitempty"`
	KeyConfigurationType         *string                       `json:"keyConfigurationType,omitempty"`
	KeydataSummary               *string                       `json:"keydataSummary,omitempty"`
	KmsKeyArn                    *string                       `json:"kmsKeyArn,omitempty"`
	LocalEncryptionConfiguration *LocalEncryptionConfiguration `json:"localEncryptionConfiguration,omitempty"`
	Name                         *string                       `json:"name,omitempty"`
	SelfUri                      *string                       `json:"selfUri,omitempty"`
	User                         *User                         `json:"user,omitempty"`
}

type EncryptionKeyEntityListing struct {
	Entities    []*EncryptionKey `json:"entities,omitempty"`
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

type Endpoint struct {
	Count         *int                      `json:"count,omitempty"`
	CreatedBy     *string                   `json:"createdBy,omitempty"`
	CreatedByApp  *string                   `json:"createdByApp,omitempty"`
	DateCreated   *string                   `json:"dateCreated,omitempty"`
	DateModified  *string                   `json:"dateModified,omitempty"`
	Description   *string                   `json:"description,omitempty"`
	Dids          []string                  `json:"dids,omitempty"`
	Division      *Division                 `json:"division,omitempty"`
	Enabled       *bool                     `json:"enabled,omitempty"`
	Id            *string                   `json:"id,omitempty"`
	ModifiedBy    *string                   `json:"modifiedBy,omitempty"`
	ModifiedByApp *string                   `json:"modifiedByApp,omitempty"`
	Name          string                    `json:"name"`
	Properties    map[string]map[string]any `json:"properties,omitempty"`
	Schema        *DomainEntityRef          `json:"schema"`
	SelfUri       *string                   `json:"selfUri,omitempty"`
	Site          *DomainEntityRef          `json:"site,omitempty"`
	State         *string                   `json:"state,omitempty"`
	Version       *int                      `json:"version,omitempty"`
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

type EvaluationAssignment struct {
	EvaluationForm *EvaluationForm `json:"evaluationForm,omitempty"`
	User           *User           `json:"user,omitempty"`
}

type EvaluationDetailQueryClause struct {
	Predicates []*EvaluationDetailQueryPredicate `json:"predicates"`
	Type       string                            `json:"type"`
}

type EvaluationDetailQueryFilter struct {
	Clauses    []*EvaluationDetailQueryClause    `json:"clauses,omitempty"`
	Predicates []*EvaluationDetailQueryPredicate `json:"predicates,omitempty"`
	Type       string                            `json:"type"`
}

type EvaluationDetailQueryPredicate struct {
	Dimension *string       `json:"dimension,omitempty"`
	Metric    *string       `json:"metric,omitempty"`
	Operator  *string       `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      *string       `json:"type,omitempty"`
	Value     *string       `json:"value,omitempty"`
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

type ExecuteRecordingJobsQuery struct {
	State string `json:"state"`
}

type ExpansionCriterium struct {
	Threshold *float64 `json:"threshold,omitempty"`
	Type      *string  `json:"type,omitempty"`
}

type ExternalContact struct {
	Address              *ContactAddress                `json:"address,omitempty"`
	AppleOpaqueIds       []*AppleOpaqueId               `json:"appleOpaqueIds,omitempty"`
	CanonicalContact     *ContactAddressableEntityRef   `json:"canonicalContact,omitempty"`
	CellPhone            *PhoneNumber                   `json:"cellPhone,omitempty"`
	CreateDate           *string                        `json:"createDate,omitempty"`
	CustomFields         map[string]map[string]any      `json:"customFields,omitempty"`
	Division             *WritableStarrableDivision     `json:"division,omitempty"`
	ExternalDataSources  []*ExternalDataSource          `json:"externalDataSources,omitempty"`
	ExternalIds          []*ExternalId                  `json:"externalIds,omitempty"`
	ExternalOrganization *ExternalOrganization          `json:"externalOrganization,omitempty"`
	ExternalSystemUrl    *string                        `json:"externalSystemUrl,omitempty"`
	FacebookId           *FacebookId                    `json:"facebookId,omitempty"`
	FirstName            *string                        `json:"firstName,omitempty"`
	HomePhone            *PhoneNumber                   `json:"homePhone,omitempty"`
	Id                   *string                        `json:"id,omitempty"`
	Identifiers          []*ContactIdentifier           `json:"identifiers,omitempty"`
	InstagramId          *InstagramId                   `json:"instagramId,omitempty"`
	LastName             *string                        `json:"lastName,omitempty"`
	LineId               *LineId                        `json:"lineId,omitempty"`
	MergeOperation       *MergeOperation                `json:"mergeOperation,omitempty"`
	MergeSet             []*ContactAddressableEntityRef `json:"mergeSet,omitempty"`
	MergedFrom           []*ContactAddressableEntityRef `json:"mergedFrom,omitempty"`
	MergedTo             *ContactAddressableEntityRef   `json:"mergedTo,omitempty"`
	MiddleName           *string                        `json:"middleName,omitempty"`
	ModifyDate           *string                        `json:"modifyDate,omitempty"`
	OtherEmail           *string                        `json:"otherEmail,omitempty"`
	OtherPhone           *PhoneNumber                   `json:"otherPhone,omitempty"`
	PersonalEmail        *string                        `json:"personalEmail,omitempty"`
	Salutation           *string                        `json:"salutation,omitempty"`
	Schema               *DataSchema                    `json:"schema,omitempty"`
	SelfUri              *string                        `json:"selfUri,omitempty"`
	SurveyOptOut         *bool                          `json:"surveyOptOut,omitempty"`
	Title                *string                        `json:"title,omitempty"`
	TwitterId            *TwitterId                     `json:"twitterId,omitempty"`
	Type                 *string                        `json:"type,omitempty"`
	WhatsAppId           *WhatsAppId                    `json:"whatsAppId,omitempty"`
	WorkEmail            *string                        `json:"workEmail,omitempty"`
	WorkPhone            *PhoneNumber                   `json:"workPhone,omitempty"`
}

type ExternalDataSource struct {
	Platform *string `json:"platform,omitempty"`
	Url      *string `json:"url,omitempty"`
}

type ExternalId struct {
	ExternalSource *ExternalSource `json:"externalSource"`
	Value          string          `json:"value"`
}

type ExternalOrganization struct {
	Address             *ContactAddress                   `json:"address,omitempty"`
	CompanyType         *string                           `json:"companyType,omitempty"`
	CreateDate          *string                           `json:"createDate,omitempty"`
	CustomFields        map[string]map[string]any         `json:"customFields,omitempty"`
	Division            *WritableStarrableDivision        `json:"division,omitempty"`
	EmployeeCount       *int64                            `json:"employeeCount,omitempty"`
	ExternalDataSources []*ExternalDataSource             `json:"externalDataSources,omitempty"`
	ExternalIds         []*ExternalId                     `json:"externalIds,omitempty"`
	ExternalSystemUrl   *string                           `json:"externalSystemUrl,omitempty"`
	FaxNumber           *PhoneNumber                      `json:"faxNumber,omitempty"`
	Id                  *string                           `json:"id,omitempty"`
	Identifiers         []*ExternalOrganizationIdentifier `json:"identifiers,omitempty"`
	Industry            *string                           `json:"industry,omitempty"`
	ModifyDate          *string                           `json:"modifyDate,omitempty"`
	Name                string                            `json:"name"`
	PhoneNumber         *PhoneNumber                      `json:"phoneNumber,omitempty"`
	Revenue             *int64                            `json:"revenue,omitempty"`
	Schema              *DataSchema                       `json:"schema,omitempty"`
	SelfUri             *string                           `json:"selfUri,omitempty"`
	Tags                []string                          `json:"tags,omitempty"`
	Tickers             []*Ticker                         `json:"tickers,omitempty"`
	Trustor             *Trustor                          `json:"trustor,omitempty"`
	TwitterId           *TwitterId                        `json:"twitterId,omitempty"`
	Websites            []string                          `json:"websites,omitempty"`
}

type ExternalOrganizationIdentifier struct {
	DateCreated    *string                    `json:"dateCreated,omitempty"`
	Division       *WritableStarrableDivision `json:"division,omitempty"`
	ExternalSource *ExternalSource            `json:"externalSource,omitempty"`
	Type           string                     `json:"type"`
	Value          string                     `json:"value"`
}

type ExternalSource struct {
	Active            *bool              `json:"active,omitempty"`
	Id                *string            `json:"id,omitempty"`
	LinkConfiguration *LinkConfiguration `json:"linkConfiguration,omitempty"`
	Name              string             `json:"name"`
	SelfUri           *string            `json:"selfUri,omitempty"`
}

type FacebookId struct {
	DisplayName *string             `json:"displayName,omitempty"`
	Ids         []*FacebookScopedId `json:"ids"`
}

type FacebookScopedId struct {
	ScopedId string `json:"scopedId"`
}

type FailedDeleteProtectionUpdate struct {
	Conversation *ConversationReference `json:"conversation,omitempty"`
	ErrorCode    *string                `json:"errorCode,omitempty"`
	ErrorMessage *string                `json:"errorMessage,omitempty"`
}

type FailedRecordingEntityListing struct {
	Entities    []*RecordingJobFailedRecording `json:"entities,omitempty"`
	FirstUri    *string                        `json:"firstUri,omitempty"`
	LastUri     *string                        `json:"lastUri,omitempty"`
	NextUri     *string                        `json:"nextUri,omitempty"`
	PageCount   *int                           `json:"pageCount,omitempty"`
	PageNumber  *int                           `json:"pageNumber,omitempty"`
	PageSize    *int                           `json:"pageSize,omitempty"`
	PreviousUri *string                        `json:"previousUri,omitempty"`
	SelfUri     *string                        `json:"selfUri,omitempty"`
	Total       *int64                         `json:"total,omitempty"`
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

type InitiateScreenRecording struct {
	ArchiveRetention *ArchiveRetention `json:"archiveRetention,omitempty"`
	DeleteRetention  *DeleteRetention  `json:"deleteRetention,omitempty"`
	RecordACW        *bool             `json:"recordACW,omitempty"`
}

type InstagramId struct {
	DisplayName *string              `json:"displayName,omitempty"`
	Handle      *string              `json:"handle,omitempty"`
	Ids         []*InstagramScopedId `json:"ids"`
}

type InstagramScopedId struct {
	ScopedId string `json:"scopedId"`
}

type IntegrationExport struct {
	Integration                  *DomainEntityRef `json:"integration"`
	ShouldExportScreenRecordings *bool            `json:"shouldExportScreenRecordings,omitempty"`
}

type InteractiveApplication struct {
	Name *string `json:"name,omitempty"`
	Url  *string `json:"url,omitempty"`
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

type KeyRotationSchedule struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	Period  string  `json:"period"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type Language struct {
	DateModified *string `json:"dateModified,omitempty"`
	Id           *string `json:"id,omitempty"`
	Name         string  `json:"name"`
	SelfUri      *string `json:"selfUri,omitempty"`
	State        *string `json:"state,omitempty"`
	Version      *string `json:"version,omitempty"`
}

type Limit struct {
	Key       *string `json:"key,omitempty"`
	Namespace *string `json:"namespace,omitempty"`
	Value     *int64  `json:"value,omitempty"`
}

type LineId struct {
	DisplayName *string       `json:"displayName,omitempty"`
	Ids         []*LineUserId `json:"ids"`
}

type LineUserId struct {
	UserId string `json:"userId"`
}

type LinkConfiguration struct {
	UriTemplate string `json:"uriTemplate"`
}

type ListPicker struct {
	Header   *string              `json:"header,omitempty"`
	Id       *string              `json:"id,omitempty"`
	Sections []*ListPickerSection `json:"sections"`
	Subtitle *string              `json:"subtitle,omitempty"`
	Title    *string              `json:"title,omitempty"`
}

type ListPickerItem struct {
	Id       string  `json:"id"`
	Selected bool    `json:"selected"`
	Subtitle *string `json:"subtitle,omitempty"`
	Title    string  `json:"title"`
}

type ListPickerSection struct {
	Items             []*ListPickerItem `json:"items"`
	MultipleSelection bool              `json:"multipleSelection"`
	Title             string            `json:"title"`
}

type LocalEncryptionConfiguration struct {
	ApiId   string  `json:"apiId"`
	ApiKey  string  `json:"apiKey"`
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
	Url     string  `json:"url"`
}

type LocalEncryptionKeyRequest struct {
	ConfigId  string `json:"configId"`
	KeypairId string `json:"keypairId"`
	PublicKey string `json:"publicKey"`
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

type ManageDeleteProtectionResult struct {
	FailedUpdates []*FailedDeleteProtectionUpdate `json:"failedUpdates,omitempty"`
}

type MediaPolicies struct {
	CallPolicy    *CallMediaPolicy    `json:"callPolicy,omitempty"`
	ChatPolicy    *ChatMediaPolicy    `json:"chatPolicy,omitempty"`
	EmailPolicy   *EmailMediaPolicy   `json:"emailPolicy,omitempty"`
	MessagePolicy *MessageMediaPolicy `json:"messagePolicy,omitempty"`
}

type MediaResult struct {
	MediaUri     *string   `json:"mediaUri,omitempty"`
	WaveformData []float32 `json:"waveformData,omitempty"`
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

type MergeOperation struct {
	ResultingContact *AddressableEntityRef `json:"resultingContact,omitempty"`
	SourceContact    *AddressableEntityRef `json:"sourceContact,omitempty"`
	TargetContact    *AddressableEntityRef `json:"targetContact,omitempty"`
}

type MessageMediaAttachment struct {
	ContentLength *int64  `json:"contentLength,omitempty"`
	Id            *string `json:"id,omitempty"`
	MediaType     *string `json:"mediaType,omitempty"`
	Name          *string `json:"name,omitempty"`
	Url           *string `json:"url,omitempty"`
}

type MessageMediaPolicy struct {
	Actions    *PolicyActions                `json:"actions,omitempty"`
	Conditions *MessageMediaPolicyConditions `json:"conditions,omitempty"`
}

type MessageMediaPolicyConditions struct {
	CustomerParticipation *string       `json:"customerParticipation,omitempty"`
	DateRanges            []string      `json:"dateRanges,omitempty"`
	ForQueues             []*Queue      `json:"forQueues,omitempty"`
	ForUsers              []*PolicyUser `json:"forUsers,omitempty"`
	Languages             []*Language   `json:"languages,omitempty"`
	Teams                 []*Team       `json:"teams,omitempty"`
	TimeAllowed           *TimeAllowed  `json:"timeAllowed,omitempty"`
	WrapupCodes           []*WrapupCode `json:"wrapupCodes,omitempty"`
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

type MessageStickerAttachment struct {
	Id  *string `json:"id,omitempty"`
	Url *string `json:"url,omitempty"`
}

type MessageSubtypeSettings struct {
	EnableAutoAnswer        *bool `json:"enableAutoAnswer,omitempty"`
	EnableInactivityTimeout *bool `json:"enableInactivityTimeout,omitempty"`
}

type MeteredAssignmentByAgent struct {
	AgentConnectedTimeCriteria *DurationCondition `json:"agentConnectedTimeCriteria,omitempty"`
	EvaluationContextId        *string            `json:"evaluationContextId,omitempty"`
	EvaluationForm             *EvaluationForm    `json:"evaluationForm,omitempty"`
	Evaluators                 []*User            `json:"evaluators,omitempty"`
	MaxNumberEvaluations       *int               `json:"maxNumberEvaluations,omitempty"`
	Minimum                    *int               `json:"minimum,omitempty"`
	Percentage                 *float32           `json:"percentage,omitempty"`
	TimeInterval               *TimeInterval      `json:"timeInterval,omitempty"`
	TimeZone                   *string            `json:"timeZone,omitempty"`
}

type MeteredEvaluationAssignment struct {
	AssignToActiveUser   *bool           `json:"assignToActiveUser,omitempty"`
	EvaluationContextId  *string         `json:"evaluationContextId,omitempty"`
	EvaluationForm       *EvaluationForm `json:"evaluationForm,omitempty"`
	Evaluators           []*User         `json:"evaluators,omitempty"`
	MaxNumberEvaluations *int            `json:"maxNumberEvaluations,omitempty"`
	TimeInterval         *TimeInterval   `json:"timeInterval,omitempty"`
}

type NumericRange struct {
	Gt  *float64 `json:"gt,omitempty"`
	Gte *float64 `json:"gte,omitempty"`
	Lt  *float64 `json:"lt,omitempty"`
	Lte *float64 `json:"lte,omitempty"`
}

type OAuthLastTokenIssued struct {
	DateIssued *string `json:"dateIssued,omitempty"`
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

type OrphanRecording struct {
	CreatedTime       *string    `json:"createdTime,omitempty"`
	FileState         *string    `json:"fileState,omitempty"`
	Id                *string    `json:"id,omitempty"`
	MediaSizeBytes    *int64     `json:"mediaSizeBytes,omitempty"`
	MediaSubject      *string    `json:"mediaSubject,omitempty"`
	MediaSubtype      *string    `json:"mediaSubtype,omitempty"`
	MediaType         *string    `json:"mediaType,omitempty"`
	Name              *string    `json:"name,omitempty"`
	OrphanStatus      *string    `json:"orphanStatus,omitempty"`
	ProviderEndpoint  *Endpoint  `json:"providerEndpoint,omitempty"`
	ProviderType      *string    `json:"providerType,omitempty"`
	Recording         *Recording `json:"recording,omitempty"`
	RecoveredTime     *string    `json:"recoveredTime,omitempty"`
	Region            *string    `json:"region,omitempty"`
	SelfUri           *string    `json:"selfUri,omitempty"`
	SourceOrphaningId *string    `json:"sourceOrphaningId,omitempty"`
}

type OrphanRecordingListing struct {
	Entities    []*OrphanRecording `json:"entities,omitempty"`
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

type OrphanUpdateRequest struct {
	ArchiveDate    *string `json:"archiveDate,omitempty"`
	ConversationId *string `json:"conversationId,omitempty"`
	DeleteDate     *string `json:"deleteDate,omitempty"`
	ExportDate     *string `json:"exportDate,omitempty"`
	IntegrationId  *string `json:"integrationId,omitempty"`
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

type PaymentLineItem struct {
	Name  *string  `json:"name,omitempty"`
	Price *float64 `json:"price,omitempty"`
}

type PaymentRequest struct {
	CountryCode     *string            `json:"countryCode,omitempty"`
	CurrencyCode    *string            `json:"currencyCode,omitempty"`
	LineItems       []*PaymentLineItem `json:"lineItems,omitempty"`
	OrderTotal      float64            `json:"orderTotal"`
	PaymentPlatform *string            `json:"paymentPlatform,omitempty"`
	ShippingOptions []*PaymentLineItem `json:"shippingOptions,omitempty"`
}

type PaymentResponse struct {
	FailureReason        *string `json:"failureReason,omitempty"`
	OriginatingMessageId *string `json:"originatingMessageId,omitempty"`
	PaymentStatus        *string `json:"paymentStatus,omitempty"`
}

type PhoneNumber struct {
	AcceptsSMS               *bool   `json:"acceptsSMS,omitempty"`
	CountryCode              *string `json:"countryCode,omitempty"`
	Display                  *string `json:"display,omitempty"`
	E164                     *string `json:"e164,omitempty"`
	Extension                *int64  `json:"extension,omitempty"`
	NormalizationCountryCode *string `json:"normalizationCountryCode,omitempty"`
	UserInput                *string `json:"userInput,omitempty"`
}

type Policy struct {
	Actions       *PolicyActions    `json:"actions,omitempty"`
	Conditions    *PolicyConditions `json:"conditions,omitempty"`
	CreatedDate   *string           `json:"createdDate,omitempty"`
	Description   *string           `json:"description,omitempty"`
	Enabled       *bool             `json:"enabled,omitempty"`
	Id            *string           `json:"id,omitempty"`
	MediaPolicies *MediaPolicies    `json:"mediaPolicies,omitempty"`
	ModifiedDate  *string           `json:"modifiedDate,omitempty"`
	Name          *string           `json:"name,omitempty"`
	Order         *int              `json:"order,omitempty"`
	PolicyErrors  *PolicyErrors     `json:"policyErrors,omitempty"`
	SelfUri       *string           `json:"selfUri,omitempty"`
}

type PolicyActions struct {
	AlwaysDelete                   *bool                          `json:"alwaysDelete,omitempty"`
	AssignCalibrations             []*CalibrationAssignment       `json:"assignCalibrations,omitempty"`
	AssignEvaluations              []*EvaluationAssignment        `json:"assignEvaluations,omitempty"`
	AssignMeteredAssignmentByAgent []*MeteredAssignmentByAgent    `json:"assignMeteredAssignmentByAgent,omitempty"`
	AssignMeteredEvaluations       []*MeteredEvaluationAssignment `json:"assignMeteredEvaluations,omitempty"`
	AssignSurveys                  []*SurveyAssignment            `json:"assignSurveys,omitempty"`
	DeleteRecording                *bool                          `json:"deleteRecording,omitempty"`
	InitiateScreenRecording        *InitiateScreenRecording       `json:"initiateScreenRecording,omitempty"`
	IntegrationExport              *IntegrationExport             `json:"integrationExport,omitempty"`
	RetainRecording                *bool                          `json:"retainRecording,omitempty"`
	RetentionDuration              *RetentionDuration             `json:"retentionDuration,omitempty"`
}

type PolicyConditions struct {
	CustomerParticipation *string            `json:"customerParticipation,omitempty"`
	DateRanges            []string           `json:"dateRanges,omitempty"`
	Directions            []string           `json:"directions,omitempty"`
	Duration              *DurationCondition `json:"duration,omitempty"`
	ForQueues             []*Queue           `json:"forQueues,omitempty"`
	ForUsers              []*PolicyUser      `json:"forUsers,omitempty"`
	MediaTypes            []string           `json:"mediaTypes,omitempty"`
	Teams                 []*Team            `json:"teams,omitempty"`
	TimeAllowed           *TimeAllowed       `json:"timeAllowed,omitempty"`
	WrapupCodes           []*WrapupCode      `json:"wrapupCodes,omitempty"`
}

type PolicyCreate struct {
	Actions       *PolicyActions    `json:"actions,omitempty"`
	Conditions    *PolicyConditions `json:"conditions,omitempty"`
	CreatedDate   *string           `json:"createdDate,omitempty"`
	Description   *string           `json:"description,omitempty"`
	Enabled       *bool             `json:"enabled,omitempty"`
	Id            *string           `json:"id,omitempty"`
	MediaPolicies *MediaPolicies    `json:"mediaPolicies,omitempty"`
	ModifiedDate  *string           `json:"modifiedDate,omitempty"`
	Name          string            `json:"name"`
	Order         *int              `json:"order,omitempty"`
	PolicyErrors  *PolicyErrors     `json:"policyErrors,omitempty"`
	SelfUri       *string           `json:"selfUri,omitempty"`
}

type PolicyEntityListing struct {
	Entities    []*Policy `json:"entities,omitempty"`
	FirstUri    *string   `json:"firstUri,omitempty"`
	LastUri     *string   `json:"lastUri,omitempty"`
	NextUri     *string   `json:"nextUri,omitempty"`
	PageCount   *int      `json:"pageCount,omitempty"`
	PageNumber  *int      `json:"pageNumber,omitempty"`
	PageSize    *int      `json:"pageSize,omitempty"`
	PreviousUri *string   `json:"previousUri,omitempty"`
	SelfUri     *string   `json:"selfUri,omitempty"`
	Total       *int64    `json:"total,omitempty"`
}

type PolicyErrorMessage struct {
	CorrelationId     *string        `json:"correlationId,omitempty"`
	ErrorCode         *string        `json:"errorCode,omitempty"`
	InsertDate        *string        `json:"insertDate,omitempty"`
	StatusCode        *int           `json:"statusCode,omitempty"`
	UserMessage       map[string]any `json:"userMessage,omitempty"`
	UserParams        []*UserParam   `json:"userParams,omitempty"`
	UserParamsMessage *string        `json:"userParamsMessage,omitempty"`
}

type PolicyErrors struct {
	PolicyErrorMessages []*PolicyErrorMessage `json:"policyErrorMessages,omitempty"`
}

type PolicyUpdate struct {
	Enabled *bool `json:"enabled,omitempty"`
}

type PolicyUser struct {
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

type PresenceDefinition struct {
	Id             *string `json:"id,omitempty"`
	SelfUri        *string `json:"selfUri,omitempty"`
	SystemPresence *string `json:"systemPresence,omitempty"`
}

type PublishedSurveyFormReference struct {
	ContextId *string `json:"contextId,omitempty"`
	Id        *string `json:"id,omitempty"`
	Name      *string `json:"name,omitempty"`
	SelfUri   *string `json:"selfUri,omitempty"`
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

type QuickReply struct {
	Action     *string `json:"action,omitempty"`
	IsSelected *bool   `json:"isSelected,omitempty"`
	Payload    *string `json:"payload,omitempty"`
	Text       *string `json:"text,omitempty"`
	Url        *string `json:"url,omitempty"`
}

type ReceivedReplyMessage struct {
	Subtitle *string `json:"subtitle,omitempty"`
	Title    *string `json:"title,omitempty"`
}

type Recording struct {
	ActualTranscodeTimeMs              *int64                       `json:"actualTranscodeTimeMs,omitempty"`
	Annotations                        []*Annotation                `json:"annotations,omitempty"`
	ArchiveDate                        *string                      `json:"archiveDate,omitempty"`
	ArchiveMedium                      *string                      `json:"archiveMedium,omitempty"`
	AssociatedConversationIds          []string                     `json:"associatedConversationIds,omitempty"`
	ConversationId                     *string                      `json:"conversationId,omitempty"`
	CreationTime                       *string                      `json:"creationTime,omitempty"`
	DeleteDate                         *string                      `json:"deleteDate,omitempty"`
	EmailTranscript                    []*RecordingEmailMessage     `json:"emailTranscript,omitempty"`
	EndTime                            *string                      `json:"endTime,omitempty"`
	EstimatedTranscodeTimeMs           *int64                       `json:"estimatedTranscodeTimeMs,omitempty"`
	ExportDate                         *string                      `json:"exportDate,omitempty"`
	ExportedDate                       *string                      `json:"exportedDate,omitempty"`
	FileState                          *string                      `json:"fileState,omitempty"`
	Id                                 *string                      `json:"id,omitempty"`
	MaxAllowedRestorationsForOrg       *int                         `json:"maxAllowedRestorationsForOrg,omitempty"`
	Media                              *string                      `json:"media,omitempty"`
	MediaSubject                       *string                      `json:"mediaSubject,omitempty"`
	MediaSubtype                       *string                      `json:"mediaSubtype,omitempty"`
	MediaUris                          map[string]*MediaResult      `json:"mediaUris,omitempty"`
	MessagingTranscript                []*RecordingMessagingMessage `json:"messagingTranscript,omitempty"`
	Name                               *string                      `json:"name,omitempty"`
	OriginalRecordingStartTime         *string                      `json:"originalRecordingStartTime,omitempty"`
	OutputDurationMs                   *int                         `json:"outputDurationMs,omitempty"`
	OutputSizeInBytes                  *int                         `json:"outputSizeInBytes,omitempty"`
	Path                               *string                      `json:"path,omitempty"`
	RecordingErrorStatus               *string                      `json:"recordingErrorStatus,omitempty"`
	RecordingFileRole                  *string                      `json:"recordingFileRole,omitempty"`
	RemainingRestorationsAllowedForOrg *int                         `json:"remainingRestorationsAllowedForOrg,omitempty"`
	RestoreExpirationTime              *string                      `json:"restoreExpirationTime,omitempty"`
	SelfUri                            *string                      `json:"selfUri,omitempty"`
	SessionId                          *string                      `json:"sessionId,omitempty"`
	StartTime                          *string                      `json:"startTime,omitempty"`
	Transcript                         []*ChatMessage               `json:"transcript,omitempty"`
	Users                              []*User                      `json:"users,omitempty"`
}

type RecordingAttachment struct {
	FileName  *string `json:"fileName,omitempty"`
	Id        *string `json:"id,omitempty"`
	MediaType *string `json:"mediaType,omitempty"`
	Mime      *string `json:"mime,omitempty"`
	Text      *string `json:"text,omitempty"`
	Url       *string `json:"url,omitempty"`
}

type RecordingContentStory struct {
	ReplyToId *string `json:"replyToId,omitempty"`
	Type      *string `json:"type,omitempty"`
	Url       *string `json:"url,omitempty"`
}

type RecordingEmailMessage struct {
	Attachments []*EmailAttachment `json:"attachments,omitempty"`
	Bcc         []*EmailAddress    `json:"bcc,omitempty"`
	Cc          []*EmailAddress    `json:"cc,omitempty"`
	From        *EmailAddress      `json:"from,omitempty"`
	HtmlBody    *string            `json:"htmlBody,omitempty"`
	Id          *string            `json:"id,omitempty"`
	ReplyTo     *EmailAddress      `json:"replyTo,omitempty"`
	Subject     *string            `json:"subject,omitempty"`
	TextBody    *string            `json:"textBody,omitempty"`
	Time        *string            `json:"time,omitempty"`
	To          []*EmailAddress    `json:"to,omitempty"`
}

type RecordingEncryptionConfiguration struct {
	ApiId                *string    `json:"apiId,omitempty"`
	ApiKey               *string    `json:"apiKey,omitempty"`
	Id                   *string    `json:"id,omitempty"`
	KeyConfigurationType string     `json:"keyConfigurationType"`
	LastError            *ErrorBody `json:"lastError,omitempty"`
	SelfUri              *string    `json:"selfUri,omitempty"`
	Url                  string     `json:"url"`
}

type RecordingEncryptionConfigurationListing struct {
	Entities []*RecordingEncryptionConfiguration `json:"entities,omitempty"`
	SelfUri  *string                             `json:"selfUri,omitempty"`
	Total    *int64                              `json:"total,omitempty"`
}

type RecordingForm struct {
	CannedResponseId     *string                           `json:"cannedResponseId,omitempty"`
	FormPages            []*RecordingFormPage              `json:"formPages,omitempty"`
	Introduction         *RecordingIntroduction            `json:"introduction,omitempty"`
	OriginatingMessageId *string                           `json:"originatingMessageId,omitempty"`
	ReceivedMessage      *ReceivedReplyMessage             `json:"receivedMessage,omitempty"`
	ReplyMessage         *ReceivedReplyMessage             `json:"replyMessage,omitempty"`
	Response             []*RecordingFormResponseComponent `json:"response,omitempty"`
}

type RecordingFormPage struct {
	PageComponents []*RecordingFormPageComponent `json:"pageComponents,omitempty"`
	Subtitle       *string                       `json:"subtitle,omitempty"`
	Title          *string                       `json:"title,omitempty"`
}

type RecordingFormPageComponent struct {
	DatePicker        *DatePicker           `json:"datePicker,omitempty"`
	FormComponentType *string               `json:"formComponentType,omitempty"`
	Input             *RecordingInput       `json:"input,omitempty"`
	ListPicker        *ListPicker           `json:"listPicker,omitempty"`
	WheelPicker       *RecordingWheelPicker `json:"wheelPicker,omitempty"`
}

type RecordingFormResponseComponent struct {
	Component *RecordingFormResponseContent `json:"component,omitempty"`
	Id        *string                       `json:"id,omitempty"`
}

type RecordingFormResponseContent struct {
	ButtonResponse *ButtonResponse `json:"buttonResponse,omitempty"`
	ContentType    *string         `json:"contentType,omitempty"`
}

type RecordingInput struct {
	Id           *string `json:"id,omitempty"`
	ResponseText *string `json:"responseText,omitempty"`
	Subtitle     *string `json:"subtitle,omitempty"`
	Title        *string `json:"title,omitempty"`
}

type RecordingIntroduction struct {
	Subtitle *string `json:"subtitle,omitempty"`
	Title    *string `json:"title,omitempty"`
}

type RecordingJob struct {
	DateCreated              *string               `json:"dateCreated,omitempty"`
	ErrorMessage             *string               `json:"errorMessage,omitempty"`
	FailedRecordings         *string               `json:"failedRecordings,omitempty"`
	Id                       *string               `json:"id,omitempty"`
	PercentProgress          *int                  `json:"percentProgress,omitempty"`
	RecordingJobsQuery       *RecordingJobsQuery   `json:"recordingJobsQuery,omitempty"`
	SelfUri                  *string               `json:"selfUri,omitempty"`
	State                    string                `json:"state"`
	TotalConversations       *int                  `json:"totalConversations,omitempty"`
	TotalFailedRecordings    *int                  `json:"totalFailedRecordings,omitempty"`
	TotalProcessedRecordings *int                  `json:"totalProcessedRecordings,omitempty"`
	TotalRecordings          *int                  `json:"totalRecordings,omitempty"`
	TotalSkippedRecordings   *int                  `json:"totalSkippedRecordings,omitempty"`
	User                     *AddressableEntityRef `json:"user,omitempty"`
}

type RecordingJobEntityListing struct {
	Entities    []*RecordingJob `json:"entities,omitempty"`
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

type RecordingJobFailedRecording struct {
	Conversation *AddressableEntityRef `json:"conversation,omitempty"`
	Recording    *AddressableEntityRef `json:"recording,omitempty"`
}

type RecordingJobsQuery struct {
	Action                             string                  `json:"action"`
	ActionAge                          *int                    `json:"actionAge,omitempty"`
	ActionDate                         *string                 `json:"actionDate,omitempty"`
	AgedConversationInterval           *string                 `json:"agedConversationInterval,omitempty"`
	ClearExport                        *bool                   `json:"clearExport,omitempty"`
	ConversationQuery                  *AsyncConversationQuery `json:"conversationQuery,omitempty"`
	IncludePolicyBasedRecordings       *bool                   `json:"includePolicyBasedRecordings,omitempty"`
	IncludeRecordingsWithSensitiveData *bool                   `json:"includeRecordingsWithSensitiveData,omitempty"`
	IncludeScreenRecordings            *bool                   `json:"includeScreenRecordings,omitempty"`
	IncludeSnippetRecordings           *bool                   `json:"includeSnippetRecordings,omitempty"`
	IntegrationId                      *string                 `json:"integrationId,omitempty"`
	ScreenRecordingActionAge           *int                    `json:"screenRecordingActionAge,omitempty"`
	ScreenRecordingActionDate          *string                 `json:"screenRecordingActionDate,omitempty"`
}

type RecordingLocation struct {
	Address   *string  `json:"address,omitempty"`
	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`
	Text      *string  `json:"text,omitempty"`
	Url       *string  `json:"url,omitempty"`
}

type RecordingMessageReceipt struct {
	Id          *string                          `json:"id,omitempty"`
	Reasons     []*RecordingMessageReceiptReason `json:"reasons,omitempty"`
	ReceiptTime *string                          `json:"receiptTime,omitempty"`
	Status      *string                          `json:"status,omitempty"`
}

type RecordingMessageReceiptReason struct {
	Code    *string `json:"code,omitempty"`
	Message *string `json:"message,omitempty"`
}

type RecordingMessagingMessage struct {
	ButtonResponse            *ButtonResponse                `json:"buttonResponse,omitempty"`
	ButtonResponses           []*ButtonResponse              `json:"buttonResponses,omitempty"`
	Cards                     []*Card                        `json:"cards,omitempty"`
	ContentType               *string                        `json:"contentType,omitempty"`
	DatePicker                *DatePicker                    `json:"datePicker,omitempty"`
	Events                    []*ConversationMessageEvent    `json:"events,omitempty"`
	Form                      *RecordingForm                 `json:"form,omitempty"`
	From                      *string                        `json:"from,omitempty"`
	FromExternalContact       *ExternalContact               `json:"fromExternalContact,omitempty"`
	FromUser                  *User                          `json:"fromUser,omitempty"`
	Id                        *string                        `json:"id,omitempty"`
	InteractiveApplication    *InteractiveApplication        `json:"interactiveApplication,omitempty"`
	ListPicker                *ListPicker                    `json:"listPicker,omitempty"`
	MessageMediaAttachments   []*MessageMediaAttachment      `json:"messageMediaAttachments,omitempty"`
	MessageReceipts           []*RecordingMessageReceipt     `json:"messageReceipts,omitempty"`
	MessageStickerAttachments []*MessageStickerAttachment    `json:"messageStickerAttachments,omitempty"`
	MessageText               *string                        `json:"messageText,omitempty"`
	NotificationResponse      *RecordingNotificationResponse `json:"notificationResponse,omitempty"`
	NotificationTemplate      *RecordingNotificationTemplate `json:"notificationTemplate,omitempty"`
	ParticipantId             *string                        `json:"participantId,omitempty"`
	PaymentRequest            *PaymentRequest                `json:"paymentRequest,omitempty"`
	PaymentResponse           *PaymentResponse               `json:"paymentResponse,omitempty"`
	Purpose                   *string                        `json:"purpose,omitempty"`
	Queue                     *AddressableEntityRef          `json:"queue,omitempty"`
	QuickReplies              []*QuickReply                  `json:"quickReplies,omitempty"`
	RichLink                  *RichLink                      `json:"richLink,omitempty"`
	RoadsideAssistance        *RecordingRoadsideAssistance   `json:"roadsideAssistance,omitempty"`
	SocialVisibility          *string                        `json:"socialVisibility,omitempty"`
	Status                    *string                        `json:"status,omitempty"`
	Story                     *RecordingContentStory         `json:"story,omitempty"`
	Timestamp                 *string                        `json:"timestamp,omitempty"`
	To                        *string                        `json:"to,omitempty"`
	Workflow                  *AddressableEntityRef          `json:"workflow,omitempty"`
}

type RecordingMetadata struct {
	Annotations                        []*Annotation `json:"annotations,omitempty"`
	ArchiveDate                        *string       `json:"archiveDate,omitempty"`
	ArchiveMedium                      *string       `json:"archiveMedium,omitempty"`
	ConversationId                     *string       `json:"conversationId,omitempty"`
	DeleteDate                         *string       `json:"deleteDate,omitempty"`
	EndTime                            *string       `json:"endTime,omitempty"`
	ExportDate                         *string       `json:"exportDate,omitempty"`
	ExportedDate                       *string       `json:"exportedDate,omitempty"`
	FileState                          *string       `json:"fileState,omitempty"`
	Id                                 *string       `json:"id,omitempty"`
	MaxAllowedRestorationsForOrg       *int          `json:"maxAllowedRestorationsForOrg,omitempty"`
	Media                              *string       `json:"media,omitempty"`
	MediaSubject                       *string       `json:"mediaSubject,omitempty"`
	MediaSubtype                       *string       `json:"mediaSubtype,omitempty"`
	Name                               *string       `json:"name,omitempty"`
	Path                               *string       `json:"path,omitempty"`
	Region                             *string       `json:"region,omitempty"`
	RemainingRestorationsAllowedForOrg *int          `json:"remainingRestorationsAllowedForOrg,omitempty"`
	RestoreExpirationTime              *string       `json:"restoreExpirationTime,omitempty"`
	SelfUri                            *string       `json:"selfUri,omitempty"`
	SessionId                          *string       `json:"sessionId,omitempty"`
	StartTime                          *string       `json:"startTime,omitempty"`
}

type RecordingNotificationResponse struct {
	NotificationStatus   *string `json:"notificationStatus,omitempty"`
	NotificationText     *string `json:"notificationText,omitempty"`
	OriginatingMessageId *string `json:"originatingMessageId,omitempty"`
	ReferenceId          *string `json:"referenceId,omitempty"`
}

type RecordingNotificationTemplate struct {
	Body     *RecordingTemplateBody     `json:"body,omitempty"`
	Buttons  []*RecordingTemplateButton `json:"buttons,omitempty"`
	Carousel *RecordingTemplateCarousel `json:"carousel,omitempty"`
	Footer   *RecordingTemplateFooter   `json:"footer,omitempty"`
	Header   *RecordingTemplateHeader   `json:"header,omitempty"`
	Id       *string                    `json:"id,omitempty"`
	Language *string                    `json:"language,omitempty"`
}

type RecordingRetention struct {
	ArchiveDate    *string `json:"archiveDate,omitempty"`
	ArchiveMedium  *string `json:"archiveMedium,omitempty"`
	ConversationId *string `json:"conversationId,omitempty"`
	CreationTime   *string `json:"creationTime,omitempty"`
	DeleteDate     *string `json:"deleteDate,omitempty"`
	ExportDate     *string `json:"exportDate,omitempty"`
	ExportedDate   *string `json:"exportedDate,omitempty"`
	RecordingId    *string `json:"recordingId,omitempty"`
}

type RecordingRetentionCursorEntityListing struct {
	Entities    []*RecordingRetention `json:"entities,omitempty"`
	NextUri     *string               `json:"nextUri,omitempty"`
	PreviousUri *string               `json:"previousUri,omitempty"`
	SelfUri     *string               `json:"selfUri,omitempty"`
}

type RecordingRoadsideAssistance struct {
	IsDevicePhoneNumber *bool              `json:"isDevicePhoneNumber,omitempty"`
	Location            *RecordingLocation `json:"location,omitempty"`
	MessageNumber       *int64             `json:"messageNumber,omitempty"`
	PhoneNumber         *string            `json:"phoneNumber,omitempty"`
	Text                *string            `json:"text,omitempty"`
}

type RecordingSettings struct {
	HierarchyAccessControlEnabled             *bool `json:"hierarchyAccessControlEnabled,omitempty"`
	MaxConfigurableScreenRecordingStreams     *int  `json:"maxConfigurableScreenRecordingStreams,omitempty"`
	MaxSimultaneousStreams                    *int  `json:"maxSimultaneousStreams,omitempty"`
	RecordingBatchDownloadUrlTtl              *int  `json:"recordingBatchDownloadUrlTtl,omitempty"`
	RecordingPlaybackUrlTtl                   *int  `json:"recordingPlaybackUrlTtl,omitempty"`
	RegionalRecordingStorageEnabled           *bool `json:"regionalRecordingStorageEnabled,omitempty"`
	StopRecordingWhenOnlyExternalParticipants *bool `json:"stopRecordingWhenOnlyExternalParticipants,omitempty"`
}

type RecordingTemplateBody struct {
	Text *string `json:"text,omitempty"`
}

type RecordingTemplateButton struct {
	Index       *int64  `json:"index,omitempty"`
	IsSelected  *bool   `json:"isSelected,omitempty"`
	PhoneNumber *string `json:"phoneNumber,omitempty"`
	Text        *string `json:"text,omitempty"`
	Type        *string `json:"type,omitempty"`
	Url         *string `json:"url,omitempty"`
}

type RecordingTemplateCard struct {
	Body    *RecordingTemplateBody     `json:"body,omitempty"`
	Buttons []*RecordingTemplateButton `json:"buttons,omitempty"`
	Header  *RecordingTemplateHeader   `json:"header,omitempty"`
}

type RecordingTemplateCarousel struct {
	Cards []*RecordingTemplateCard `json:"cards,omitempty"`
}

type RecordingTemplateFooter struct {
	Text *string `json:"text,omitempty"`
}

type RecordingTemplateHeader struct {
	Media *RecordingAttachment `json:"media,omitempty"`
	Text  *string              `json:"text,omitempty"`
	Type  *string              `json:"type,omitempty"`
}

type RecordingUploadReport struct {
	Id        *string `json:"id,omitempty"`
	Name      *string `json:"name,omitempty"`
	SelfUri   *string `json:"selfUri,omitempty"`
	SignedUrl *string `json:"signedUrl,omitempty"`
	State     *string `json:"state,omitempty"`
}

type RecordingUploadReportRequest struct {
	DateSince    string  `json:"dateSince"`
	UploadStatus *string `json:"uploadStatus,omitempty"`
}

type RecordingWheelPicker struct {
	Id    *string                     `json:"id,omitempty"`
	Items []*RecordingWheelPickerItem `json:"items,omitempty"`
}

type RecordingWheelPickerItem struct {
	Id         *string `json:"id,omitempty"`
	IsSelected *bool   `json:"isSelected,omitempty"`
	Title      *string `json:"title,omitempty"`
	Value      *string `json:"value,omitempty"`
}

type ResolutionDetailQueryClause struct {
	Predicates []*ResolutionDetailQueryPredicate `json:"predicates"`
	Type       string                            `json:"type"`
}

type ResolutionDetailQueryFilter struct {
	Clauses    []*ResolutionDetailQueryClause    `json:"clauses,omitempty"`
	Predicates []*ResolutionDetailQueryPredicate `json:"predicates,omitempty"`
	Type       string                            `json:"type"`
}

type ResolutionDetailQueryPredicate struct {
	Metric   *string       `json:"metric,omitempty"`
	Operator *string       `json:"operator,omitempty"`
	Range    *NumericRange `json:"range,omitempty"`
	Type     *string       `json:"type,omitempty"`
	Value    *string       `json:"value,omitempty"`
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

type RetentionDuration struct {
	ArchiveRetention *ArchiveRetention `json:"archiveRetention,omitempty"`
	DeleteRetention  *DeleteRetention  `json:"deleteRetention,omitempty"`
}

type RichLink struct {
	Footer   *string         `json:"footer,omitempty"`
	Header   *RichLinkHeader `json:"header,omitempty"`
	Id       *string         `json:"id,omitempty"`
	Text     *string         `json:"text,omitempty"`
	Url      *string         `json:"url,omitempty"`
	UrlLabel *string         `json:"urlLabel,omitempty"`
}

type RichLinkHeader struct {
	Type  *string `json:"type,omitempty"`
	Url   *string `json:"url,omitempty"`
	Value *string `json:"value,omitempty"`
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

type ScreenRecordingActiveSessions struct {
	Count *int `json:"count,omitempty"`
}

type ScreenRecordingMetaData struct {
	Main     *bool   `json:"main,omitempty"`
	MediaId  *string `json:"mediaId,omitempty"`
	OriginX  *int    `json:"originX,omitempty"`
	OriginY  *int    `json:"originY,omitempty"`
	Primary  *bool   `json:"primary,omitempty"`
	ScreenId *string `json:"screenId,omitempty"`
	TrackId  *string `json:"trackId,omitempty"`
}

type ScreenRecordingMetaDataRequest struct {
	MetaData       []*ScreenRecordingMetaData `json:"metaData,omitempty"`
	ParticipantJid *string                    `json:"participantJid,omitempty"`
	RoomId         *string                    `json:"roomId,omitempty"`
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

type SegmentDetailQueryClause struct {
	Predicates []*SegmentDetailQueryPredicate `json:"predicates"`
	Type       string                         `json:"type"`
}

type SegmentDetailQueryFilter struct {
	Clauses    []*SegmentDetailQueryClause    `json:"clauses,omitempty"`
	Predicates []*SegmentDetailQueryPredicate `json:"predicates,omitempty"`
	Type       string                         `json:"type"`
}

type SegmentDetailQueryPredicate struct {
	Dimension    *string       `json:"dimension,omitempty"`
	Metric       *string       `json:"metric,omitempty"`
	Operator     *string       `json:"operator,omitempty"`
	Property     *string       `json:"property,omitempty"`
	PropertyType *string       `json:"propertyType,omitempty"`
	Range        *NumericRange `json:"range,omitempty"`
	Type         *string       `json:"type,omitempty"`
	Value        *string       `json:"value,omitempty"`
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

type SnippetRecordingSettings struct {
	DaysToArchive     *int             `json:"daysToArchive,omitempty"`
	DaysToDelete      *int             `json:"daysToDelete,omitempty"`
	ExportIntegration *DomainEntityRef `json:"exportIntegration,omitempty"`
}

type StarrableDivision struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type SurveyAssignment struct {
	Flow                            *DomainEntityRef              `json:"flow,omitempty"`
	InviteTimeInterval              *string                       `json:"inviteTimeInterval,omitempty"`
	SendingDomain                   string                        `json:"sendingDomain"`
	SendingUser                     *string                       `json:"sendingUser,omitempty"`
	SurveyForm                      *PublishedSurveyFormReference `json:"surveyForm,omitempty"`
	UseThreadingTimelineForSendTime *bool                         `json:"useThreadingTimelineForSendTime,omitempty"`
}

type SurveyDetailQueryClause struct {
	Predicates []*SurveyDetailQueryPredicate `json:"predicates"`
	Type       string                        `json:"type"`
}

type SurveyDetailQueryFilter struct {
	Clauses    []*SurveyDetailQueryClause    `json:"clauses,omitempty"`
	Predicates []*SurveyDetailQueryPredicate `json:"predicates,omitempty"`
	Type       string                        `json:"type"`
}

type SurveyDetailQueryPredicate struct {
	Dimension *string       `json:"dimension,omitempty"`
	Metric    *string       `json:"metric,omitempty"`
	Operator  *string       `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      *string       `json:"type,omitempty"`
	Value     *string       `json:"value,omitempty"`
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

type Ticker struct {
	Exchange string `json:"exchange"`
	Symbol   string `json:"symbol"`
}

type TimeAllowed struct {
	Empty      *bool       `json:"empty,omitempty"`
	TimeSlots  []*TimeSlot `json:"timeSlots,omitempty"`
	TimeZoneId *string     `json:"timeZoneId,omitempty"`
}

type TimeInterval struct {
	Days   *int `json:"days,omitempty"`
	Hours  *int `json:"hours,omitempty"`
	Months *int `json:"months,omitempty"`
	Weeks  *int `json:"weeks,omitempty"`
}

type TimeSlot struct {
	Day       *int    `json:"day,omitempty"`
	StartTime *string `json:"startTime,omitempty"`
	StopTime  *string `json:"stopTime,omitempty"`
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

type TwitterId struct {
	Id         *string `json:"id,omitempty"`
	Name       *string `json:"name,omitempty"`
	ProfileUrl *string `json:"profileUrl,omitempty"`
	ScreenName *string `json:"screenName,omitempty"`
	Verified   *bool   `json:"verified,omitempty"`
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

type VisibilityCondition struct {
	CombiningOperation *string          `json:"combiningOperation,omitempty"`
	Predicates         []map[string]any `json:"predicates,omitempty"`
}

type WhatsAppBusinessScopedId struct {
	Bsuid       string  `json:"bsuid"`
	Parent      *bool   `json:"parent,omitempty"`
	PortfolioId *string `json:"portfolioId,omitempty"`
}

type WhatsAppId struct {
	DisplayName               *string                     `json:"displayName,omitempty"`
	PhoneNumber               *PhoneNumber                `json:"phoneNumber"`
	Username                  *string                     `json:"username,omitempty"`
	WhatsAppBusinessScopedIds []*WhatsAppBusinessScopedId `json:"whatsAppBusinessScopedIds,omitempty"`
}

type WorkPlanBidRanks struct {
	BiddingTieBreaker          *string `json:"biddingTieBreaker,omitempty"`
	Id                         *string `json:"id,omitempty"`
	SelfUri                    *string `json:"selfUri,omitempty"`
	WorkPlanBiddingPerformance *int    `json:"workPlanBiddingPerformance,omitempty"`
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
