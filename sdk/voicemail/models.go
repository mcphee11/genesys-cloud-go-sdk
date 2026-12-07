package voicemail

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

type AnswerOption struct {
	AssistanceConditions []*AssistanceCondition `json:"assistanceConditions,omitempty"`
	BuiltInType          *string                `json:"builtInType,omitempty"`
	ContextId            *string                `json:"contextId,omitempty"`
	Id                   *string                `json:"id,omitempty"`
	Text                 *string                `json:"text,omitempty"`
	Value                *int                   `json:"value,omitempty"`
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

type AutomatedAnswer struct {
	AnswerId *string `json:"answerId,omitempty"`
	Type     *string `json:"type,omitempty"`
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

type Call struct {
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

type Callback struct {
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

type Conversation struct {
	Address            *string                           `json:"address,omitempty"`
	ConversationIds    []string                          `json:"conversationIds,omitempty"`
	Divisions          []*ConversationDivisionMembership `json:"divisions,omitempty"`
	EndTime            *string                           `json:"endTime,omitempty"`
	ExternalTag        *string                           `json:"externalTag,omitempty"`
	Id                 *string                           `json:"id,omitempty"`
	InactivityTimeout  *string                           `json:"inactivityTimeout,omitempty"`
	MaxParticipants    *int                              `json:"maxParticipants,omitempty"`
	Name               *string                           `json:"name,omitempty"`
	Participants       []*Participant                    `json:"participants"`
	RecentTransfers    []*TransferResponse               `json:"recentTransfers,omitempty"`
	RecordingState     *string                           `json:"recordingState,omitempty"`
	SecurePause        *bool                             `json:"securePause,omitempty"`
	SelfUri            *string                           `json:"selfUri,omitempty"`
	StartTime          string                            `json:"startTime"`
	State              *string                           `json:"state,omitempty"`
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

type CopyVoicemailMessage struct {
	GroupId            *string `json:"groupId,omitempty"`
	UserId             *string `json:"userId,omitempty"`
	VoicemailMessageId string  `json:"voicemailMessageId"`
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

type DialerPreview struct {
	CallbackAutoAnswer *bool                `json:"callbackAutoAnswer,omitempty"`
	CampaignId         *string              `json:"campaignId,omitempty"`
	ContactId          *string              `json:"contactId,omitempty"`
	ContactListId      *string              `json:"contactListId,omitempty"`
	Id                 *string              `json:"id,omitempty"`
	PhoneNumberColumns []*PhoneNumberColumn `json:"phoneNumberColumns,omitempty"`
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

type ExpansionCriterium struct {
	Threshold *float64 `json:"threshold,omitempty"`
	Type      *string  `json:"type,omitempty"`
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

type GroupEmailPolicy struct {
	EmailGroup   *bool `json:"emailGroup,omitempty"`
	EmailMembers *bool `json:"emailMembers,omitempty"`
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

type PINConfiguration struct {
	MaximumLength *int `json:"maximumLength,omitempty"`
	MinimumLength *int `json:"minimumLength,omitempty"`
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

type PagelessDomainEntityListingEvaluationVersion struct {
	Entities []*EvaluationVersion `json:"entities,omitempty"`
	SelfUri  *string              `json:"selfUri,omitempty"`
	Total    *int64               `json:"total,omitempty"`
}

type Participant struct {
	Address                          *string                  `json:"address,omitempty"`
	AlertingTimeoutMs                *int                     `json:"alertingTimeoutMs,omitempty"`
	Ani                              *string                  `json:"ani,omitempty"`
	AniName                          *string                  `json:"aniName,omitempty"`
	Attributes                       map[string]string        `json:"attributes,omitempty"`
	BargedParticipantId              *string                  `json:"bargedParticipantId,omitempty"`
	Callbacks                        []*Callback              `json:"callbacks,omitempty"`
	Calls                            []*Call                  `json:"calls,omitempty"`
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

type PhoneNumberColumn struct {
	CallableTimeColumnName *string `json:"callableTimeColumnName,omitempty"`
	ColumnName             *string `json:"columnName,omitempty"`
	Type                   *string `json:"type,omitempty"`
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

type RecordersState struct {
	AdhocState              *string `json:"adhocState,omitempty"`
	AgentExperienceState    *string `json:"agentExperienceState,omitempty"`
	CustomerExperienceState *string `json:"customerExperienceState,omitempty"`
	SnippetState            *string `json:"snippetState,omitempty"`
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

type SearchSort struct {
	SortBy    *string `json:"sortBy,omitempty"`
	SortOrder *string `json:"sortOrder,omitempty"`
}

type Segment struct {
	DisconnectType *string `json:"disconnectType,omitempty"`
	EndTime        string  `json:"endTime"`
	HowEnded       *string `json:"howEnded,omitempty"`
	StartTime      string  `json:"startTime"`
	Type           *string `json:"type,omitempty"`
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

type TransferDestination struct {
	Address *string `json:"address,omitempty"`
	UserId  *string `json:"userId,omitempty"`
}

type TransferInitiator struct {
	UserId *string `json:"userId,omitempty"`
}

type TransferResponse struct {
	DateIssued   *string                     `json:"dateIssued,omitempty"`
	Destination  *TransferDestination        `json:"destination,omitempty"`
	Id           *string                     `json:"id,omitempty"`
	Initiator    *TransferInitiator          `json:"initiator,omitempty"`
	ModifiedBy   *TransferResponseModifiedBy `json:"modifiedBy,omitempty"`
	State        *string                     `json:"state,omitempty"`
	TransferType *string                     `json:"transferType,omitempty"`
}

type TransferResponseModifiedBy struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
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

type VoicemailCopyRecord struct {
	Date  *string `json:"date,omitempty"`
	Group *Group  `json:"group,omitempty"`
	User  *User   `json:"user,omitempty"`
}

type VoicemailGroupPolicy struct {
	DisableEmailPii                       *bool             `json:"disableEmailPii,omitempty"`
	EmailPolicy                           *GroupEmailPolicy `json:"emailPolicy,omitempty"`
	Enabled                               *bool             `json:"enabled,omitempty"`
	Group                                 *Group            `json:"group,omitempty"`
	GroupAlertType                        *string           `json:"groupAlertType,omitempty"`
	IncludeEmailTranscriptions            *bool             `json:"includeEmailTranscriptions,omitempty"`
	IncludeGroupNumberInUserCallerIdLists *bool             `json:"includeGroupNumberInUserCallerIdLists,omitempty"`
	InteractiveResponsePromptId           *string           `json:"interactiveResponsePromptId,omitempty"`
	InteractiveResponseRequired           *bool             `json:"interactiveResponseRequired,omitempty"`
	LanguagePreference                    *string           `json:"languagePreference,omitempty"`
	Name                                  *string           `json:"name,omitempty"`
	OverflowGroupId                       *string           `json:"overflowGroupId,omitempty"`
	RotateCallsSecs                       *int              `json:"rotateCallsSecs,omitempty"`
	SendEmailNotifications                *bool             `json:"sendEmailNotifications,omitempty"`
	StopRingingAfterRotations             *int              `json:"stopRingingAfterRotations,omitempty"`
}

type VoicemailMailboxInfo struct {
	CreatedDate      *string `json:"createdDate,omitempty"`
	DeletedCount     *int    `json:"deletedCount,omitempty"`
	Id               *string `json:"id,omitempty"`
	ModifiedDate     *string `json:"modifiedDate,omitempty"`
	NewestReadDate   *string `json:"newestReadDate,omitempty"`
	NewestUnreadDate *string `json:"newestUnreadDate,omitempty"`
	OldestReadDate   *string `json:"oldestReadDate,omitempty"`
	OldestUnreadDate *string `json:"oldestUnreadDate,omitempty"`
	OwnerType        *string `json:"ownerType,omitempty"`
	SelfUri          *string `json:"selfUri,omitempty"`
	TotalCount       *int    `json:"totalCount,omitempty"`
	UnreadCount      *int    `json:"unreadCount,omitempty"`
	UsageSizeBytes   *int64  `json:"usageSizeBytes,omitempty"`
}

type VoicemailMediaInfo struct {
	Id            *string   `json:"id,omitempty"`
	MediaFileUri  *string   `json:"mediaFileUri,omitempty"`
	MediaImageUri *string   `json:"mediaImageUri,omitempty"`
	WaveformData  []float32 `json:"waveformData,omitempty"`
}

type VoicemailMessage struct {
	AudioRecordingDurationSeconds *int                      `json:"audioRecordingDurationSeconds,omitempty"`
	AudioRecordingSizeBytes       *int64                    `json:"audioRecordingSizeBytes,omitempty"`
	CallerAddress                 *string                   `json:"callerAddress,omitempty"`
	CallerName                    *string                   `json:"callerName,omitempty"`
	CallerUser                    *User                     `json:"callerUser,omitempty"`
	Conversation                  *Conversation             `json:"conversation,omitempty"`
	CopiedFrom                    *VoicemailCopyRecord      `json:"copiedFrom,omitempty"`
	CopiedTo                      []*VoicemailCopyRecord    `json:"copiedTo,omitempty"`
	CreatedDate                   *string                   `json:"createdDate,omitempty"`
	DeleteRetentionPolicy         *VoicemailRetentionPolicy `json:"deleteRetentionPolicy,omitempty"`
	Deleted                       *bool                     `json:"deleted,omitempty"`
	DeletedDate                   *string                   `json:"deletedDate,omitempty"`
	Group                         *Group                    `json:"group,omitempty"`
	Id                            *string                   `json:"id,omitempty"`
	ModifiedDate                  *string                   `json:"modifiedDate,omitempty"`
	Note                          *string                   `json:"note,omitempty"`
	Queue                         *Queue                    `json:"queue,omitempty"`
	Read                          *bool                     `json:"read,omitempty"`
	SelfUri                       *string                   `json:"selfUri,omitempty"`
	Transcription                 *string                   `json:"transcription,omitempty"`
	User                          *User                     `json:"user,omitempty"`
}

type VoicemailMessageEntityListing struct {
	Entities    []*VoicemailMessage `json:"entities,omitempty"`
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

type VoicemailOrganizationPolicy struct {
	AlertTimeoutSeconds         *int              `json:"alertTimeoutSeconds,omitempty"`
	DisableEmailPii             *bool             `json:"disableEmailPii,omitempty"`
	Enabled                     *bool             `json:"enabled,omitempty"`
	IncludeEmailTranscriptions  *bool             `json:"includeEmailTranscriptions,omitempty"`
	InteractiveResponseRequired *bool             `json:"interactiveResponseRequired,omitempty"`
	MaximumRecordingTimeSeconds *int              `json:"maximumRecordingTimeSeconds,omitempty"`
	ModifiedDate                *string           `json:"modifiedDate,omitempty"`
	PinConfiguration            *PINConfiguration `json:"pinConfiguration,omitempty"`
	PinRequired                 *bool             `json:"pinRequired,omitempty"`
	SendEmailNotifications      *bool             `json:"sendEmailNotifications,omitempty"`
	VoicemailExtension          *string           `json:"voicemailExtension,omitempty"`
}

type VoicemailRetentionPolicy struct {
	NumberOfDays                 *int    `json:"numberOfDays,omitempty"`
	VoicemailRetentionPolicyType *string `json:"voicemailRetentionPolicyType,omitempty"`
}

type VoicemailSearchCriteria struct {
	DateFormat *string                    `json:"dateFormat,omitempty"`
	EndValue   *string                    `json:"endValue,omitempty"`
	Fields     []string                   `json:"fields,omitempty"`
	Group      []*VoicemailSearchCriteria `json:"group,omitempty"`
	Operator   *string                    `json:"operator,omitempty"`
	StartValue *string                    `json:"startValue,omitempty"`
	Type       string                     `json:"type"`
	Value      *string                    `json:"value,omitempty"`
	Values     []string                   `json:"values,omitempty"`
}

type VoicemailSearchRequest struct {
	Expand     []string                   `json:"expand,omitempty"`
	PageNumber *int                       `json:"pageNumber,omitempty"`
	PageSize   *int                       `json:"pageSize,omitempty"`
	Query      []*VoicemailSearchCriteria `json:"query,omitempty"`
	Sort       []*SearchSort              `json:"sort,omitempty"`
	SortBy     *string                    `json:"sortBy,omitempty"`
	SortOrder  *string                    `json:"sortOrder,omitempty"`
}

type VoicemailUserPolicy struct {
	AlertTimeoutSeconds    *int    `json:"alertTimeoutSeconds,omitempty"`
	Enabled                *bool   `json:"enabled,omitempty"`
	ModifiedDate           *string `json:"modifiedDate,omitempty"`
	Pin                    *string `json:"pin,omitempty"`
	SendEmailNotifications *bool   `json:"sendEmailNotifications,omitempty"`
}

type VoicemailsSearchResponse struct {
	CurrentPage  *string             `json:"currentPage,omitempty"`
	NextPage     *string             `json:"nextPage,omitempty"`
	PageCount    int                 `json:"pageCount"`
	PageNumber   int                 `json:"pageNumber"`
	PageSize     int                 `json:"pageSize"`
	PreviousPage *string             `json:"previousPage,omitempty"`
	Results      []*VoicemailMessage `json:"results"`
	Total        int64               `json:"total"`
	Types        []string            `json:"types"`
}

type WorkPlanBidRanks struct {
	BiddingTieBreaker          *string `json:"biddingTieBreaker,omitempty"`
	Id                         *string `json:"id,omitempty"`
	SelfUri                    *string `json:"selfUri,omitempty"`
	WorkPlanBiddingPerformance *int    `json:"workPlanBiddingPerformance,omitempty"`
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
