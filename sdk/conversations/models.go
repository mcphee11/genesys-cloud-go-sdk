package conversations

type Actions struct {
	SkillsToRemove []*SkillsToRemove `json:"skillsToRemove,omitempty"`
}

type ActivationTrigger struct {
	IntentId    string `json:"intentId,omitempty"`
	IntentName  string `json:"intentName,omitempty"`
	TriggerDate string `json:"triggerDate,omitempty"`
	TriggerType string `json:"triggerType,omitempty"`
}

type AcwSettings struct {
	TimeoutMs    int    `json:"timeoutMs,omitempty"`
	WrapupPrompt string `json:"wrapupPrompt,omitempty"`
}

type AdditionalMessage struct {
	MediaIds          []string                      `json:"mediaIds,omitempty"`
	MessagingTemplate *SendMessagingTemplateRequest `json:"messagingTemplate,omitempty"`
	TextBody          string                        `json:"textBody,omitempty"`
}

type AdditionalSocialMediaMessage struct {
	InReplyToMessageId string   `json:"inReplyToMessageId,omitempty"`
	MediaIds           []string `json:"mediaIds,omitempty"`
	TextBody           string   `json:"textBody,omitempty"`
}

type Address struct {
	AddressDisplayable string `json:"addressDisplayable,omitempty"`
	AddressNormalized  string `json:"addressNormalized,omitempty"`
	AddressRaw         string `json:"addressRaw,omitempty"`
	Name               string `json:"name,omitempty"`
	NameRaw            string `json:"nameRaw,omitempty"`
}

type AddressableEntityRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type AdjustableLiveSpeakerDetection struct {
	EventName          string `json:"eventName,omitempty"`
	IsPersonLikely     bool   `json:"isPersonLikely,omitempty"`
	LineConnected      bool   `json:"lineConnected,omitempty"`
	Mode               string `json:"mode,omitempty"`
	PreconnectDuration string `json:"preconnectDuration,omitempty"`
	TotalRingbacks     int    `json:"totalRingbacks,omitempty"`
}

type AfterCallWork struct {
	EndTime   string `json:"endTime,omitempty"`
	StartTime string `json:"startTime,omitempty"`
	State     string `json:"state,omitempty"`
}

type AfterCallWorkUpdate struct {
	AfterCallWorkRequired bool `json:"afterCallWorkRequired,omitempty"`
}

type AgentAction struct {
	AgentAction string `json:"agentAction,omitempty"`
	Id          string `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	SelfUri     string `json:"selfUri,omitempty"`
}

type AgentActionPayload struct {
	AfterCallWork  bool           `json:"afterCallWork,omitempty"`
	ChecklistItems []*AgentAction `json:"checklistItems,omitempty"`
}

type AgentChecklistInfo struct {
	ChecklistItems []*ChecklistItem `json:"checklistItems,omitempty"`
	Id             string           `json:"id,omitempty"`
	Name           string           `json:"name,omitempty"`
	SelfUri        string           `json:"selfUri,omitempty"`
}

type AgentChecklistResponse struct {
	ActivationTriggers             []*ActivationTrigger `json:"activationTriggers,omitempty"`
	AgentId                        string               `json:"agentId,omitempty"`
	AssistantId                    string               `json:"assistantId,omitempty"`
	ChecklistItems                 []*ChecklistItem     `json:"checklistItems,omitempty"`
	Direction                      string               `json:"direction,omitempty"`
	ErrorCode                      string               `json:"errorCode,omitempty"`
	ErrorMessage                   string               `json:"errorMessage,omitempty"`
	EvaluationFinalizedDate        string               `json:"evaluationFinalizedDate,omitempty"`
	EvaluationFinalizedWithAcwDate string               `json:"evaluationFinalizedWithAcwDate,omitempty"`
	EvaluationLastModifiedDate     string               `json:"evaluationLastModifiedDate,omitempty"`
	EvaluationStartDate            string               `json:"evaluationStartDate,omitempty"`
	ExitReason                     string               `json:"exitReason,omitempty"`
	Id                             string               `json:"id,omitempty"`
	Language                       string               `json:"language,omitempty"`
	MediaType                      string               `json:"mediaType,omitempty"`
	Name                           string               `json:"name,omitempty"`
	ParticipantId                  string               `json:"participantId,omitempty"`
	Preview                        bool                 `json:"preview,omitempty"`
	QueueId                        string               `json:"queueId,omitempty"`
	SelfUri                        string               `json:"selfUri,omitempty"`
	Status                         string               `json:"status,omitempty"`
	Success                        bool                 `json:"success,omitempty"`
}

type AgentChecklistResponseList struct {
	Entities    []*AgentChecklistResponse `json:"entities,omitempty"`
	NextUri     string                    `json:"nextUri,omitempty"`
	PreviousUri string                    `json:"previousUri,omitempty"`
	SelfUri     string                    `json:"selfUri,omitempty"`
}

type AgentOwnedRouting struct {
	EnableAgentOwnedCallbacks  bool `json:"enableAgentOwnedCallbacks,omitempty"`
	MaxOwnedCallbackDelayHours int  `json:"maxOwnedCallbackDelayHours,omitempty"`
	MaxOwnedCallbackHours      int  `json:"maxOwnedCallbackHours,omitempty"`
}

type AgentlessEmailSendRequestDto struct {
	ConversationId string          `json:"conversationId,omitempty"`
	FromAddress    *EmailAddress   `json:"fromAddress,omitempty"`
	HtmlBody       string          `json:"htmlBody,omitempty"`
	ReplyToAddress *EmailAddress   `json:"replyToAddress,omitempty"`
	SenderType     string          `json:"senderType,omitempty"`
	Subject        string          `json:"subject,omitempty"`
	TextBody       string          `json:"textBody,omitempty"`
	ToAddresses    []*EmailAddress `json:"toAddresses,omitempty"`
}

type AgentlessEmailSendResponseDto struct {
	ConversationId string          `json:"conversationId,omitempty"`
	DateCreated    string          `json:"dateCreated,omitempty"`
	FromAddress    *EmailAddress   `json:"fromAddress,omitempty"`
	Id             string          `json:"id,omitempty"`
	ReplyToAddress *EmailAddress   `json:"replyToAddress,omitempty"`
	SelfUri        string          `json:"selfUri,omitempty"`
	SenderType     string          `json:"senderType,omitempty"`
	Subject        string          `json:"subject,omitempty"`
	ToAddresses    []*EmailAddress `json:"toAddresses,omitempty"`
}

type AiAnswer struct {
	AnswerId            string `json:"answerId,omitempty"`
	Explanation         string `json:"explanation,omitempty"`
	FailureType         string `json:"failureType,omitempty"`
	MarkedNotApplicable bool   `json:"markedNotApplicable,omitempty"`
}

type AiScoring struct {
	DateLastChanged string `json:"dateLastChanged,omitempty"`
	FailureType     string `json:"failureType,omitempty"`
	Pending         bool   `json:"pending,omitempty"`
}

type AiScoringSetting struct {
	Enabled bool `json:"enabled,omitempty"`
}

type AiScoringSettings struct {
	Id                    string                   `json:"id,omitempty"`
	QuestionGroupSettings []*QuestionGroupSettings `json:"questionGroupSettings,omitempty"`
	SelfUri               string                   `json:"selfUri,omitempty"`
}

type AnswerOption struct {
	AssistanceConditions []*AssistanceCondition `json:"assistanceConditions,omitempty"`
	BuiltInType          string                 `json:"builtInType,omitempty"`
	ContextId            string                 `json:"contextId,omitempty"`
	Id                   string                 `json:"id,omitempty"`
	Text                 string                 `json:"text,omitempty"`
	Value                int                    `json:"value,omitempty"`
}

type AppleAuthentication struct {
	OauthClientId     string `json:"oauthClientId,omitempty"`
	OauthClientSecret string `json:"oauthClientSecret,omitempty"`
	OauthScope        string `json:"oauthScope,omitempty"`
	OauthTokenUrl     string `json:"oauthTokenUrl,omitempty"`
}

type AppleIMessageApp struct {
	ApplicationId   string `json:"applicationId,omitempty"`
	ApplicationName string `json:"applicationName,omitempty"`
	BundleId        string `json:"bundleId,omitempty"`
}

type AppleIdentityResolutionConfig struct {
	Division          *WritableStarrableDivision `json:"division,omitempty"`
	ResolveIdentities bool                       `json:"resolveIdentities,omitempty"`
	SelfUri           string                     `json:"selfUri,omitempty"`
}

type AppleIntegration struct {
	AppleAuthentication   *AppleAuthentication           `json:"appleAuthentication,omitempty"`
	AppleIMessageApp      *AppleIMessageApp              `json:"appleIMessageApp,omitempty"`
	ApplePay              *ApplePay                      `json:"applePay,omitempty"`
	BusinessName          string                         `json:"businessName,omitempty"`
	CreateError           *ErrorBody                     `json:"createError,omitempty"`
	CreateStatus          string                         `json:"createStatus,omitempty"`
	CreatedBy             *DomainEntityRef               `json:"createdBy,omitempty"`
	DateCreated           string                         `json:"dateCreated,omitempty"`
	DateModified          string                         `json:"dateModified,omitempty"`
	Id                    string                         `json:"id,omitempty"`
	IdentityResolution    *AppleIdentityResolutionConfig `json:"identityResolution,omitempty"`
	LogoUrl               string                         `json:"logoUrl,omitempty"`
	MessagesForBusinessId string                         `json:"messagesForBusinessId,omitempty"`
	MessagingSetting      *MessagingSettingReference     `json:"messagingSetting,omitempty"`
	ModifiedBy            *DomainEntityRef               `json:"modifiedBy,omitempty"`
	Name                  string                         `json:"name,omitempty"`
	Recipient             *DomainEntityRef               `json:"recipient,omitempty"`
	SelfUri               string                         `json:"selfUri,omitempty"`
	Status                string                         `json:"status,omitempty"`
	SupportedContent      *SupportedContentReference     `json:"supportedContent,omitempty"`
}

type AppleIntegrationEntityListing struct {
	Entities    []*AppleIntegration `json:"entities,omitempty"`
	FirstUri    string              `json:"firstUri,omitempty"`
	LastUri     string              `json:"lastUri,omitempty"`
	NextUri     string              `json:"nextUri,omitempty"`
	PageCount   int                 `json:"pageCount,omitempty"`
	PageNumber  int                 `json:"pageNumber,omitempty"`
	PageSize    int                 `json:"pageSize,omitempty"`
	PreviousUri string              `json:"previousUri,omitempty"`
	SelfUri     string              `json:"selfUri,omitempty"`
	Total       int64               `json:"total,omitempty"`
}

type AppleIntegrationRequest struct {
	AppleAuthentication   *AppleAuthentication              `json:"appleAuthentication,omitempty"`
	AppleIMessageApp      *AppleIMessageApp                 `json:"appleIMessageApp,omitempty"`
	ApplePay              *ApplePay                         `json:"applePay,omitempty"`
	BusinessName          string                            `json:"businessName,omitempty"`
	Id                    string                            `json:"id,omitempty"`
	LogoUrl               string                            `json:"logoUrl,omitempty"`
	MessagesForBusinessId string                            `json:"messagesForBusinessId,omitempty"`
	MessagingSetting      *MessagingSettingRequestReference `json:"messagingSetting,omitempty"`
	Name                  string                            `json:"name,omitempty"`
	SelfUri               string                            `json:"selfUri,omitempty"`
	SupportedContent      *SupportedContentReference        `json:"supportedContent,omitempty"`
}

type AppleIntegrationUpdateRequest struct {
	AppleAuthentication *AppleAuthentication              `json:"appleAuthentication,omitempty"`
	AppleIMessageApp    *AppleIMessageApp                 `json:"appleIMessageApp,omitempty"`
	ApplePay            *ApplePay                         `json:"applePay,omitempty"`
	BusinessName        string                            `json:"businessName,omitempty"`
	Id                  string                            `json:"id,omitempty"`
	LogoUrl             string                            `json:"logoUrl,omitempty"`
	MessagingSetting    *MessagingSettingRequestReference `json:"messagingSetting,omitempty"`
	Name                string                            `json:"name,omitempty"`
	SelfUri             string                            `json:"selfUri,omitempty"`
	SupportedContent    *SupportedContentReference        `json:"supportedContent,omitempty"`
}

type AppleOpaqueId struct {
	Value string `json:"value,omitempty"`
}

type ApplePay struct {
	DomainName                     string   `json:"domainName,omitempty"`
	FallbackUrl                    string   `json:"fallbackUrl,omitempty"`
	MerchantId                     string   `json:"merchantId,omitempty"`
	OrderTrackingUrl               string   `json:"orderTrackingUrl,omitempty"`
	PaymentCapabilities            []string `json:"paymentCapabilities,omitempty"`
	PaymentCertificateCredentialId string   `json:"paymentCertificateCredentialId,omitempty"`
	PaymentGatewayUrl              string   `json:"paymentGatewayUrl,omitempty"`
	PaymentMethodUpdateUrl         string   `json:"paymentMethodUpdateUrl,omitempty"`
	ShippingContactUpdateUrl       string   `json:"shippingContactUpdateUrl,omitempty"`
	ShippingMethodUpdateUrl        string   `json:"shippingMethodUpdateUrl,omitempty"`
	StoreName                      string   `json:"storeName,omitempty"`
	SupportedPaymentNetworks       []string `json:"supportedPaymentNetworks,omitempty"`
}

type ArrayNode struct {
}

type Article struct {
	Confidence float32                 `json:"confidence,omitempty"`
	Metadata   map[string]any          `json:"metadata,omitempty"`
	Snippets   []string                `json:"snippets,omitempty"`
	Title      string                  `json:"title,omitempty"`
	Uri        string                  `json:"uri,omitempty"`
	Variations []*AddressableEntityRef `json:"variations,omitempty"`
	Version    *AddressableEntityRef   `json:"version,omitempty"`
}

type AssignedWrapupCode struct {
	Code            string   `json:"code,omitempty"`
	DurationSeconds int      `json:"durationSeconds,omitempty"`
	EndTime         string   `json:"endTime,omitempty"`
	Notes           string   `json:"notes,omitempty"`
	Tags            []string `json:"tags,omitempty"`
}

type AssistanceCondition struct {
	Operator string   `json:"operator,omitempty"`
	TopicIds []string `json:"topicIds,omitempty"`
}

type Attachment struct {
	AttachmentId  string `json:"attachmentId,omitempty"`
	ContentLength int    `json:"contentLength,omitempty"`
	ContentType   string `json:"contentType,omitempty"`
	ContentUri    string `json:"contentUri,omitempty"`
	InlineImage   bool   `json:"inlineImage,omitempty"`
	Name          string `json:"name,omitempty"`
}

type Biography struct {
	Biography string       `json:"biography,omitempty"`
	Education []*Education `json:"education,omitempty"`
	Hobbies   []string     `json:"hobbies,omitempty"`
	Interests []string     `json:"interests,omitempty"`
	Spouse    string       `json:"spouse,omitempty"`
}

type BulkCallbackDisconnectRequest struct {
	CallbackDisconnectIdentifiers []*CallbackDisconnectIdentifier `json:"callbackDisconnectIdentifiers,omitempty"`
}

type BulkCallbackPatchRequest struct {
	PatchCallbackRequests []*PatchCallbackRequest `json:"patchCallbackRequests,omitempty"`
}

type BulkCallbackPatchResponse struct {
	ErrorCount   int           `json:"errorCount,omitempty"`
	ErrorIndexes []int         `json:"errorIndexes,omitempty"`
	Results      []*BulkResult `json:"results,omitempty"`
}

type BulkError struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

type BulkResult struct {
	Entity map[string]any `json:"entity,omitempty"`
	Error  *BulkError     `json:"error,omitempty"`
}

type Bullseye struct {
	Rings []*Ring `json:"rings,omitempty"`
}

type CachedMediaItem struct {
	ContentLengthBytes int    `json:"contentLengthBytes,omitempty"`
	DateCreated        string `json:"dateCreated,omitempty"`
	DateExpires        string `json:"dateExpires,omitempty"`
	DownloadUrl        string `json:"downloadUrl,omitempty"`
	Id                 string `json:"id,omitempty"`
	MediaType          string `json:"mediaType,omitempty"`
	SelfUri            string `json:"selfUri,omitempty"`
	Url                string `json:"url,omitempty"`
}

type CachedMediaItemEntityListing struct {
	Entities    []*CachedMediaItem `json:"entities,omitempty"`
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

type Calibration struct {
	Agent           *User                  `json:"agent,omitempty"`
	AverageScore    int                    `json:"averageScore,omitempty"`
	Calibrator      *User                  `json:"calibrator,omitempty"`
	ContextId       string                 `json:"contextId,omitempty"`
	Conversation    *ConversationReference `json:"conversation,omitempty"`
	CreatedDate     string                 `json:"createdDate,omitempty"`
	EvaluationForm  *EvaluationForm        `json:"evaluationForm,omitempty"`
	Evaluations     []*Evaluation          `json:"evaluations,omitempty"`
	Evaluators      []*User                `json:"evaluators,omitempty"`
	ExpertEvaluator *User                  `json:"expertEvaluator,omitempty"`
	HighScore       int                    `json:"highScore,omitempty"`
	Id              string                 `json:"id,omitempty"`
	LowScore        int                    `json:"lowScore,omitempty"`
	Name            string                 `json:"name,omitempty"`
	ScoringIndex    *Evaluation            `json:"scoringIndex,omitempty"`
	SelfUri         string                 `json:"selfUri,omitempty"`
}

type Call struct {
	AfterCallWork         *AfterCallWork                  `json:"afterCallWork,omitempty"`
	AfterCallWorkRequired bool                            `json:"afterCallWorkRequired,omitempty"`
	AgentAssistantId      string                          `json:"agentAssistantId,omitempty"`
	ClientIpAddress       string                          `json:"clientIpAddress,omitempty"`
	Confined              bool                            `json:"confined,omitempty"`
	ConnectedTime         string                          `json:"connectedTime,omitempty"`
	Direction             string                          `json:"direction,omitempty"`
	DisconnectReasons     []*DisconnectReason             `json:"disconnectReasons,omitempty"`
	DisconnectType        string                          `json:"disconnectType,omitempty"`
	DisconnectedTime      string                          `json:"disconnectedTime,omitempty"`
	Disposition           *Disposition                    `json:"disposition,omitempty"`
	DocumentId            string                          `json:"documentId,omitempty"`
	ErrorInfo             *ErrorInfo                      `json:"errorInfo,omitempty"`
	FaxStatus             *FaxStatus                      `json:"faxStatus,omitempty"`
	Held                  bool                            `json:"held,omitempty"`
	Id                    string                          `json:"id,omitempty"`
	InitialState          string                          `json:"initialState,omitempty"`
	Muted                 bool                            `json:"muted,omitempty"`
	Other                 *Address                        `json:"other,omitempty"`
	PeerId                string                          `json:"peerId,omitempty"`
	Provider              string                          `json:"provider,omitempty"`
	QueueMediaSettings    *ConversationQueueMediaSettings `json:"queueMediaSettings,omitempty"`
	RecordersState        *RecordersState                 `json:"recordersState,omitempty"`
	Recording             bool                            `json:"recording,omitempty"`
	RecordingId           string                          `json:"recordingId,omitempty"`
	RecordingState        string                          `json:"recordingState,omitempty"`
	ScriptId              string                          `json:"scriptId,omitempty"`
	SecurePause           bool                            `json:"securePause,omitempty"`
	Segments              []*Segment                      `json:"segments,omitempty"`
	Self                  *Address                        `json:"self,omitempty"`
	StartAlertingTime     string                          `json:"startAlertingTime,omitempty"`
	StartHoldTime         string                          `json:"startHoldTime,omitempty"`
	State                 string                          `json:"state,omitempty"`
	TransferSource        string                          `json:"transferSource,omitempty"`
	UuiData               string                          `json:"uuiData,omitempty"`
	Wrapup                *Wrapup                         `json:"wrapup,omitempty"`
}

type CallCommand struct {
	CallNumber  string `json:"callNumber,omitempty"`
	PhoneColumn string `json:"phoneColumn,omitempty"`
}

type CallConversation struct {
	Divisions          []*ConversationDivisionMembership `json:"divisions,omitempty"`
	Id                 string                            `json:"id,omitempty"`
	InactivityTimeout  string                            `json:"inactivityTimeout,omitempty"`
	MaxParticipants    int                               `json:"maxParticipants,omitempty"`
	Name               string                            `json:"name,omitempty"`
	OtherMediaUris     []string                          `json:"otherMediaUris,omitempty"`
	Participants       []*CallMediaParticipant           `json:"participants,omitempty"`
	RecentTransfers    []*TransferResponse               `json:"recentTransfers,omitempty"`
	RecordingState     string                            `json:"recordingState,omitempty"`
	SecurePause        bool                              `json:"securePause,omitempty"`
	SelfUri            string                            `json:"selfUri,omitempty"`
	UtilizationLabelId string                            `json:"utilizationLabelId,omitempty"`
}

type CallConversationEntityListing struct {
	Entities    []*CallConversation `json:"entities,omitempty"`
	FirstUri    string              `json:"firstUri,omitempty"`
	LastUri     string              `json:"lastUri,omitempty"`
	NextUri     string              `json:"nextUri,omitempty"`
	PageCount   int                 `json:"pageCount,omitempty"`
	PageNumber  int                 `json:"pageNumber,omitempty"`
	PageSize    int                 `json:"pageSize,omitempty"`
	PreviousUri string              `json:"previousUri,omitempty"`
	SelfUri     string              `json:"selfUri,omitempty"`
	Total       int64               `json:"total,omitempty"`
}

type CallHistoryConversation struct {
	Direction           string                    `json:"direction,omitempty"`
	HadCobrowse         bool                      `json:"hadCobrowse,omitempty"`
	HadScreenShare      bool                      `json:"hadScreenShare,omitempty"`
	Id                  string                    `json:"id,omitempty"`
	MissedCall          bool                      `json:"missedCall,omitempty"`
	Name                string                    `json:"name,omitempty"`
	Participants        []*CallHistoryParticipant `json:"participants,omitempty"`
	SelfUri             string                    `json:"selfUri,omitempty"`
	StartTime           string                    `json:"startTime,omitempty"`
	WasCallback         bool                      `json:"wasCallback,omitempty"`
	WasConference       bool                      `json:"wasConference,omitempty"`
	WasOutboundCampaign bool                      `json:"wasOutboundCampaign,omitempty"`
	WentToVoicemail     bool                      `json:"wentToVoicemail,omitempty"`
}

type CallHistoryConversationEntityListing struct {
	Entities    []*CallHistoryConversation `json:"entities,omitempty"`
	FirstUri    string                     `json:"firstUri,omitempty"`
	LastUri     string                     `json:"lastUri,omitempty"`
	NextUri     string                     `json:"nextUri,omitempty"`
	PageCount   int                        `json:"pageCount,omitempty"`
	PageNumber  int                        `json:"pageNumber,omitempty"`
	PageSize    int                        `json:"pageSize,omitempty"`
	PreviousUri string                     `json:"previousUri,omitempty"`
	SelfUri     string                     `json:"selfUri,omitempty"`
	Total       int64                      `json:"total,omitempty"`
}

type CallHistoryParticipant struct {
	Address              string                `json:"address,omitempty"`
	Ani                  string                `json:"ani,omitempty"`
	DidInteract          bool                  `json:"didInteract,omitempty"`
	Direction            string                `json:"direction,omitempty"`
	DisconnectType       string                `json:"disconnectType,omitempty"`
	Dnis                 string                `json:"dnis,omitempty"`
	EndTime              string                `json:"endTime,omitempty"`
	ExternalContact      *ExternalContact      `json:"externalContact,omitempty"`
	ExternalOrganization *ExternalOrganization `json:"externalOrganization,omitempty"`
	FlaggedReason        string                `json:"flaggedReason,omitempty"`
	Group                *Group                `json:"group,omitempty"`
	Id                   string                `json:"id,omitempty"`
	Name                 string                `json:"name,omitempty"`
	OutboundCampaign     *Campaign             `json:"outboundCampaign,omitempty"`
	Purpose              string                `json:"purpose,omitempty"`
	Queue                *Queue                `json:"queue,omitempty"`
	SipResponseCodes     []int64               `json:"sipResponseCodes,omitempty"`
	StartTime            string                `json:"startTime,omitempty"`
	User                 *User                 `json:"user,omitempty"`
}

type CallMediaParticipant struct {
	Address                          string                   `json:"address,omitempty"`
	AlertingTimeoutMs                int                      `json:"alertingTimeoutMs,omitempty"`
	Ani                              string                   `json:"ani,omitempty"`
	Attributes                       map[string]any           `json:"attributes,omitempty"`
	BargedParticipantId              string                   `json:"bargedParticipantId,omitempty"`
	BargedTime                       string                   `json:"bargedTime,omitempty"`
	ClientIpAddress                  string                   `json:"clientIpAddress,omitempty"`
	CoachedParticipantId             string                   `json:"coachedParticipantId,omitempty"`
	Confined                         bool                     `json:"confined,omitempty"`
	ConnectedTime                    string                   `json:"connectedTime,omitempty"`
	ConsultParticipantId             string                   `json:"consultParticipantId,omitempty"`
	ConversationRoutingData          *ConversationRoutingData `json:"conversationRoutingData,omitempty"`
	Direction                        string                   `json:"direction,omitempty"`
	DisconnectType                   string                   `json:"disconnectType,omitempty"`
	Disposition                      *Disposition             `json:"disposition,omitempty"`
	Dnis                             string                   `json:"dnis,omitempty"`
	DocumentId                       string                   `json:"documentId,omitempty"`
	EndAcwTime                       string                   `json:"endAcwTime,omitempty"`
	EndTime                          string                   `json:"endTime,omitempty"`
	ErrorInfo                        *ErrorInfo               `json:"errorInfo,omitempty"`
	ExternalContact                  *DomainEntityRef         `json:"externalContact,omitempty"`
	ExternalContactInitialDivisionId string                   `json:"externalContactInitialDivisionId,omitempty"`
	ExternalOrganization             *DomainEntityRef         `json:"externalOrganization,omitempty"`
	FaxStatus                        *FaxStatus               `json:"faxStatus,omitempty"`
	FlaggedReason                    string                   `json:"flaggedReason,omitempty"`
	Group                            *DomainEntityRef         `json:"group,omitempty"`
	Held                             bool                     `json:"held,omitempty"`
	Id                               string                   `json:"id,omitempty"`
	JourneyContext                   *JourneyContext          `json:"journeyContext,omitempty"`
	MediaRoles                       []string                 `json:"mediaRoles,omitempty"`
	MonitoredParticipantId           string                   `json:"monitoredParticipantId,omitempty"`
	Muted                            bool                     `json:"muted,omitempty"`
	Name                             string                   `json:"name,omitempty"`
	ParkTime                         string                   `json:"parkTime,omitempty"`
	Peer                             string                   `json:"peer,omitempty"`
	Provider                         string                   `json:"provider,omitempty"`
	Purpose                          string                   `json:"purpose,omitempty"`
	Queue                            *DomainEntityRef         `json:"queue,omitempty"`
	RecordersState                   *RecordersState          `json:"recordersState,omitempty"`
	Recording                        bool                     `json:"recording,omitempty"`
	RecordingState                   string                   `json:"recordingState,omitempty"`
	ResumeTime                       string                   `json:"resumeTime,omitempty"`
	Script                           *DomainEntityRef         `json:"script,omitempty"`
	SecurePause                      bool                     `json:"securePause,omitempty"`
	StartAcwTime                     string                   `json:"startAcwTime,omitempty"`
	StartAlertingTime                string                   `json:"startAlertingTime,omitempty"`
	StartHoldTime                    string                   `json:"startHoldTime,omitempty"`
	StartTime                        string                   `json:"startTime,omitempty"`
	State                            string                   `json:"state,omitempty"`
	Team                             *DomainEntityRef         `json:"team,omitempty"`
	TransferSource                   string                   `json:"transferSource,omitempty"`
	User                             *DomainEntityRef         `json:"user,omitempty"`
	UuiData                          string                   `json:"uuiData,omitempty"`
	Wrapup                           *Wrapup                  `json:"wrapup,omitempty"`
	WrapupPrompt                     string                   `json:"wrapupPrompt,omitempty"`
	WrapupRequired                   bool                     `json:"wrapupRequired,omitempty"`
	WrapupSkipped                    bool                     `json:"wrapupSkipped,omitempty"`
	WrapupTimeoutMs                  int                      `json:"wrapupTimeoutMs,omitempty"`
}

type Callback struct {
	AfterCallWork             *AfterCallWork                  `json:"afterCallWork,omitempty"`
	AfterCallWorkRequired     bool                            `json:"afterCallWorkRequired,omitempty"`
	AutomatedCallbackConfigId string                          `json:"automatedCallbackConfigId,omitempty"`
	CallbackNumbers           []string                        `json:"callbackNumbers,omitempty"`
	CallbackScheduledTime     string                          `json:"callbackScheduledTime,omitempty"`
	CallbackUserName          string                          `json:"callbackUserName,omitempty"`
	CallerId                  string                          `json:"callerId,omitempty"`
	CallerIdName              string                          `json:"callerIdName,omitempty"`
	ClientIpAddress           string                          `json:"clientIpAddress,omitempty"`
	ConnectedTime             string                          `json:"connectedTime,omitempty"`
	DialerPreview             *DialerPreview                  `json:"dialerPreview,omitempty"`
	Direction                 string                          `json:"direction,omitempty"`
	DisconnectType            string                          `json:"disconnectType,omitempty"`
	DisconnectedTime          string                          `json:"disconnectedTime,omitempty"`
	ExternalCampaign          bool                            `json:"externalCampaign,omitempty"`
	Held                      bool                            `json:"held,omitempty"`
	Id                        string                          `json:"id,omitempty"`
	InitialState              string                          `json:"initialState,omitempty"`
	PeerId                    string                          `json:"peerId,omitempty"`
	Provider                  string                          `json:"provider,omitempty"`
	QueueMediaSettings        *ConversationQueueMediaSettings `json:"queueMediaSettings,omitempty"`
	ScriptId                  string                          `json:"scriptId,omitempty"`
	Segments                  []*Segment                      `json:"segments,omitempty"`
	SkipEnabled               bool                            `json:"skipEnabled,omitempty"`
	StartAlertingTime         string                          `json:"startAlertingTime,omitempty"`
	StartHoldTime             string                          `json:"startHoldTime,omitempty"`
	State                     string                          `json:"state,omitempty"`
	TimeoutSeconds            int                             `json:"timeoutSeconds,omitempty"`
	Voicemail                 *Voicemail                      `json:"voicemail,omitempty"`
	Wrapup                    *Wrapup                         `json:"wrapup,omitempty"`
}

type CallbackConversation struct {
	Divisions          []*ConversationDivisionMembership `json:"divisions,omitempty"`
	Id                 string                            `json:"id,omitempty"`
	InactivityTimeout  string                            `json:"inactivityTimeout,omitempty"`
	Name               string                            `json:"name,omitempty"`
	OtherMediaUris     []string                          `json:"otherMediaUris,omitempty"`
	Participants       []*CallbackMediaParticipant       `json:"participants,omitempty"`
	RecentTransfers    []*TransferResponse               `json:"recentTransfers,omitempty"`
	SelfUri            string                            `json:"selfUri,omitempty"`
	UtilizationLabelId string                            `json:"utilizationLabelId,omitempty"`
}

type CallbackConversationEntityListing struct {
	Entities    []*CallbackConversation `json:"entities,omitempty"`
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

type CallbackDisconnectIdentifier struct {
	CallbackId     string `json:"callbackId,omitempty"`
	ConversationId string `json:"conversationId,omitempty"`
}

type CallbackIdentifier struct {
	Id   string `json:"id,omitempty"`
	Type string `json:"type,omitempty"`
}

type CallbackMediaParticipant struct {
	Address                          string                   `json:"address,omitempty"`
	AlertingTimeoutMs                int                      `json:"alertingTimeoutMs,omitempty"`
	Attributes                       map[string]any           `json:"attributes,omitempty"`
	AutomatedCallbackConfigId        string                   `json:"automatedCallbackConfigId,omitempty"`
	CallbackNumbers                  []string                 `json:"callbackNumbers,omitempty"`
	CallbackScheduledTime            string                   `json:"callbackScheduledTime,omitempty"`
	CallbackUserName                 string                   `json:"callbackUserName,omitempty"`
	ClientIpAddress                  string                   `json:"clientIpAddress,omitempty"`
	ConnectedTime                    string                   `json:"connectedTime,omitempty"`
	ConversationRoutingData          *ConversationRoutingData `json:"conversationRoutingData,omitempty"`
	Direction                        string                   `json:"direction,omitempty"`
	DisconnectType                   string                   `json:"disconnectType,omitempty"`
	EndAcwTime                       string                   `json:"endAcwTime,omitempty"`
	EndTime                          string                   `json:"endTime,omitempty"`
	ErrorInfo                        *ErrorInfo               `json:"errorInfo,omitempty"`
	ExternalCampaign                 bool                     `json:"externalCampaign,omitempty"`
	ExternalContact                  *DomainEntityRef         `json:"externalContact,omitempty"`
	ExternalContactInitialDivisionId string                   `json:"externalContactInitialDivisionId,omitempty"`
	ExternalOrganization             *DomainEntityRef         `json:"externalOrganization,omitempty"`
	FlaggedReason                    string                   `json:"flaggedReason,omitempty"`
	Held                             bool                     `json:"held,omitempty"`
	Id                               string                   `json:"id,omitempty"`
	JourneyContext                   *JourneyContext          `json:"journeyContext,omitempty"`
	MediaRoles                       []string                 `json:"mediaRoles,omitempty"`
	Name                             string                   `json:"name,omitempty"`
	OutboundPreview                  *DialerPreview           `json:"outboundPreview,omitempty"`
	ParkTime                         string                   `json:"parkTime,omitempty"`
	Peer                             string                   `json:"peer,omitempty"`
	Provider                         string                   `json:"provider,omitempty"`
	Purpose                          string                   `json:"purpose,omitempty"`
	Queue                            *DomainEntityRef         `json:"queue,omitempty"`
	ResumeTime                       string                   `json:"resumeTime,omitempty"`
	Script                           *DomainEntityRef         `json:"script,omitempty"`
	SkipEnabled                      bool                     `json:"skipEnabled,omitempty"`
	StartAcwTime                     string                   `json:"startAcwTime,omitempty"`
	StartAlertingTime                string                   `json:"startAlertingTime,omitempty"`
	StartHoldTime                    string                   `json:"startHoldTime,omitempty"`
	StartTime                        string                   `json:"startTime,omitempty"`
	State                            string                   `json:"state,omitempty"`
	Team                             *DomainEntityRef         `json:"team,omitempty"`
	TimeoutSeconds                   int                      `json:"timeoutSeconds,omitempty"`
	User                             *DomainEntityRef         `json:"user,omitempty"`
	Voicemail                        *Voicemail               `json:"voicemail,omitempty"`
	Wrapup                           *Wrapup                  `json:"wrapup,omitempty"`
	WrapupPrompt                     string                   `json:"wrapupPrompt,omitempty"`
	WrapupRequired                   bool                     `json:"wrapupRequired,omitempty"`
	WrapupSkipped                    bool                     `json:"wrapupSkipped,omitempty"`
	WrapupTimeoutMs                  int                      `json:"wrapupTimeoutMs,omitempty"`
}

type CallbackMediaSettings struct {
	AlertingTimeoutSeconds       int              `json:"alertingTimeoutSeconds,omitempty"`
	AnsweringMachineFlow         *DomainEntityRef `json:"answeringMachineFlow,omitempty"`
	AnsweringMachineReactionType string           `json:"answeringMachineReactionType,omitempty"`
	AutoAnswerAlertToneSeconds   float64          `json:"autoAnswerAlertToneSeconds,omitempty"`
	AutoDialDelaySeconds         int              `json:"autoDialDelaySeconds,omitempty"`
	AutoEndDelaySeconds          int              `json:"autoEndDelaySeconds,omitempty"`
	EdgeGroup                    *DomainEntityRef `json:"edgeGroup,omitempty"`
	EnableAgentReservation       bool             `json:"enableAgentReservation,omitempty"`
	EnableAutoAnswer             bool             `json:"enableAutoAnswer,omitempty"`
	EnableAutoDialAndEnd         bool             `json:"enableAutoDialAndEnd,omitempty"`
	LiveVoiceFlow                *DomainEntityRef `json:"liveVoiceFlow,omitempty"`
	LiveVoiceReactionType        string           `json:"liveVoiceReactionType,omitempty"`
	ManualAnswerAlertToneSeconds float64          `json:"manualAnswerAlertToneSeconds,omitempty"`
	MaxCallbackDelayHours        int              `json:"maxCallbackDelayHours,omitempty"`
	MaxRetryCount                int              `json:"maxRetryCount,omitempty"`
	Mode                         string           `json:"mode,omitempty"`
	PacingModifier               float64          `json:"pacingModifier,omitempty"`
	RetryDelaySeconds            int              `json:"retryDelaySeconds,omitempty"`
	ServiceLevel                 *ServiceLevel    `json:"serviceLevel,omitempty"`
	Site                         *DomainEntityRef `json:"site,omitempty"`
}

type Campaign struct {
	AbandonRate                    float64                         `json:"abandonRate,omitempty"`
	AgentOwnedColumn               string                          `json:"agentOwnedColumn,omitempty"`
	AlwaysRunning                  bool                            `json:"alwaysRunning,omitempty"`
	CallAnalysisLanguage           string                          `json:"callAnalysisLanguage,omitempty"`
	CallAnalysisResponseSet        *DomainEntityRef                `json:"callAnalysisResponseSet,omitempty"`
	CallableTimeSet                *DomainEntityRef                `json:"callableTimeSet,omitempty"`
	CallbackAutoAnswer             bool                            `json:"callbackAutoAnswer,omitempty"`
	CallerAddress                  string                          `json:"callerAddress,omitempty"`
	CallerName                     string                          `json:"callerName,omitempty"`
	CampaignStatus                 string                          `json:"campaignStatus,omitempty"`
	ContactList                    *DomainEntityRef                `json:"contactList,omitempty"`
	ContactListFilters             []*DomainEntityRef              `json:"contactListFilters,omitempty"`
	ContactSort                    *ContactSort                    `json:"contactSort,omitempty"`
	ContactSorts                   []*ContactSort                  `json:"contactSorts,omitempty"`
	DateCreated                    string                          `json:"dateCreated,omitempty"`
	DateModified                   string                          `json:"dateModified,omitempty"`
	DiagnosticsSettings            *DiagnosticsSettings            `json:"diagnosticsSettings,omitempty"`
	DialingMode                    string                          `json:"dialingMode,omitempty"`
	Division                       *DomainEntityRef                `json:"division,omitempty"`
	DncLists                       []*DomainEntityRef              `json:"dncLists,omitempty"`
	DynamicContactQueueingSettings *DynamicContactQueueingSettings `json:"dynamicContactQueueingSettings,omitempty"`
	DynamicLineBalancingSettings   *DynamicLineBalancingSettings   `json:"dynamicLineBalancingSettings,omitempty"`
	EdgeGroup                      *DomainEntityRef                `json:"edgeGroup,omitempty"`
	Errors                         []*RestErrorDetail              `json:"errors,omitempty"`
	Id                             string                          `json:"id,omitempty"`
	MaxCallsPerAgent               int                             `json:"maxCallsPerAgent,omitempty"`
	MaxCallsPerAgentDecimal        float64                         `json:"maxCallsPerAgentDecimal,omitempty"`
	Name                           string                          `json:"name,omitempty"`
	NoAnswerTimeout                int                             `json:"noAnswerTimeout,omitempty"`
	OutboundLineCount              int                             `json:"outboundLineCount,omitempty"`
	PhoneColumns                   []*PhoneColumn                  `json:"phoneColumns,omitempty"`
	PreciseDialingEnabled          bool                            `json:"preciseDialingEnabled,omitempty"`
	PreviewAutoEnd                 bool                            `json:"previewAutoEnd,omitempty"`
	PreviewTimeOutSeconds          int64                           `json:"previewTimeOutSeconds,omitempty"`
	Priority                       int                             `json:"priority,omitempty"`
	Queue                          *DomainEntityRef                `json:"queue,omitempty"`
	RuleSets                       []*DomainEntityRef              `json:"ruleSets,omitempty"`
	Script                         *DomainEntityRef                `json:"script,omitempty"`
	SelfUri                        string                          `json:"selfUri,omitempty"`
	Site                           *DomainEntityRef                `json:"site,omitempty"`
	SkillColumns                   []string                        `json:"skillColumns,omitempty"`
	SkipPreviewDisabled            bool                            `json:"skipPreviewDisabled,omitempty"`
	Version                        int                             `json:"version,omitempty"`
}

type CannedResponseLibraries struct {
	LibraryIds []string `json:"libraryIds,omitempty"`
	Mode       string   `json:"mode,omitempty"`
}

type CardParameters struct {
	BodyParameters      []*TemplateParameter `json:"bodyParameters,omitempty"`
	ButtonUrlParameters []*TemplateParameter `json:"buttonUrlParameters,omitempty"`
	Index               int                  `json:"index,omitempty"`
}

type CarouselParameters struct {
	CardParameters []*CardParameters `json:"cardParameters,omitempty"`
}

type Chat struct {
	JabberId string `json:"jabberId,omitempty"`
}

type ChecklistActivationPayload struct {
	ActivationTriggerType string `json:"activationTriggerType,omitempty"`
	AgentId               string `json:"agentId,omitempty"`
	AssistantId           string `json:"assistantId,omitempty"`
	Direction             string `json:"direction,omitempty"`
	IntentId              string `json:"intentId,omitempty"`
	IntentName            string `json:"intentName,omitempty"`
	Language              string `json:"language,omitempty"`
	MediaType             string `json:"mediaType,omitempty"`
	ParticipantId         string `json:"participantId,omitempty"`
	Preview               bool   `json:"preview,omitempty"`
	QueueId               string `json:"queueId,omitempty"`
}

type ChecklistFinalizePayload struct {
	ExitReason string `json:"exitReason,omitempty"`
	Preview    bool   `json:"preview,omitempty"`
}

type ChecklistInferenceJobCreationResponse struct {
	JobId   string `json:"jobId,omitempty"`
	Message string `json:"message,omitempty"`
}

type ChecklistInferenceJobPayload struct {
	ConversationContext []*ConversationContext `json:"conversationContext,omitempty"`
	Preview             bool                   `json:"preview,omitempty"`
}

type ChecklistInferenceJobResponse struct {
	AgentChecklistInfo *AgentChecklistInfo `json:"agentChecklistInfo,omitempty"`
	AgentId            string              `json:"agentId,omitempty"`
	AssistantId        string              `json:"assistantId,omitempty"`
	Direction          string              `json:"direction,omitempty"`
	Error              *ErrorInfo          `json:"error,omitempty"`
	Id                 string              `json:"id,omitempty"`
	JobEndTime         string              `json:"jobEndTime,omitempty"`
	JobStartTime       string              `json:"jobStartTime,omitempty"`
	Language           string              `json:"language,omitempty"`
	MediaType          string              `json:"mediaType,omitempty"`
	ParticipantId      string              `json:"participantId,omitempty"`
	Preview            bool                `json:"preview,omitempty"`
	QueueId            string              `json:"queueId,omitempty"`
	SelfUri            string              `json:"selfUri,omitempty"`
	Status             string              `json:"status,omitempty"`
}

type ChecklistItem struct {
	AutomatedCheckEnabled   bool   `json:"automatedCheckEnabled,omitempty"`
	DateLastModifiedByAgent string `json:"dateLastModifiedByAgent,omitempty"`
	DateLastModifiedByModel string `json:"dateLastModifiedByModel,omitempty"`
	Description             string `json:"description,omitempty"`
	ExactPhraseMatch        bool   `json:"exactPhraseMatch,omitempty"`
	Id                      string `json:"id,omitempty"`
	Important               bool   `json:"important,omitempty"`
	LastModifiedInAcw       bool   `json:"lastModifiedInAcw,omitempty"`
	Name                    string `json:"name,omitempty"`
	SelfUri                 string `json:"selfUri,omitempty"`
	StateFromAgent          string `json:"stateFromAgent,omitempty"`
	StateFromModel          string `json:"stateFromModel,omitempty"`
}

type CobrowseConversation struct {
	Divisions          []*ConversationDivisionMembership `json:"divisions,omitempty"`
	Id                 string                            `json:"id,omitempty"`
	InactivityTimeout  string                            `json:"inactivityTimeout,omitempty"`
	Name               string                            `json:"name,omitempty"`
	OtherMediaUris     []string                          `json:"otherMediaUris,omitempty"`
	Participants       []*CobrowseMediaParticipant       `json:"participants,omitempty"`
	RecentTransfers    []*TransferResponse               `json:"recentTransfers,omitempty"`
	SelfUri            string                            `json:"selfUri,omitempty"`
	UtilizationLabelId string                            `json:"utilizationLabelId,omitempty"`
}

type CobrowseConversationEntityListing struct {
	Entities    []*CobrowseConversation `json:"entities,omitempty"`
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

type CobrowseMediaParticipant struct {
	Address                          string                   `json:"address,omitempty"`
	AlertingTimeoutMs                int                      `json:"alertingTimeoutMs,omitempty"`
	Attributes                       map[string]any           `json:"attributes,omitempty"`
	CobrowseRole                     string                   `json:"cobrowseRole,omitempty"`
	CobrowseSessionId                string                   `json:"cobrowseSessionId,omitempty"`
	ConnectedTime                    string                   `json:"connectedTime,omitempty"`
	Controlling                      []string                 `json:"controlling,omitempty"`
	ConversationRoutingData          *ConversationRoutingData `json:"conversationRoutingData,omitempty"`
	Direction                        string                   `json:"direction,omitempty"`
	DisconnectType                   string                   `json:"disconnectType,omitempty"`
	EndAcwTime                       string                   `json:"endAcwTime,omitempty"`
	EndTime                          string                   `json:"endTime,omitempty"`
	ErrorInfo                        *ErrorInfo               `json:"errorInfo,omitempty"`
	ExternalContact                  *DomainEntityRef         `json:"externalContact,omitempty"`
	ExternalContactInitialDivisionId string                   `json:"externalContactInitialDivisionId,omitempty"`
	ExternalOrganization             *DomainEntityRef         `json:"externalOrganization,omitempty"`
	FlaggedReason                    string                   `json:"flaggedReason,omitempty"`
	Held                             bool                     `json:"held,omitempty"`
	Id                               string                   `json:"id,omitempty"`
	JourneyContext                   *JourneyContext          `json:"journeyContext,omitempty"`
	MediaRoles                       []string                 `json:"mediaRoles,omitempty"`
	Name                             string                   `json:"name,omitempty"`
	ParkTime                         string                   `json:"parkTime,omitempty"`
	Peer                             string                   `json:"peer,omitempty"`
	Provider                         string                   `json:"provider,omitempty"`
	ProviderEventTime                string                   `json:"providerEventTime,omitempty"`
	Purpose                          string                   `json:"purpose,omitempty"`
	Queue                            *DomainEntityRef         `json:"queue,omitempty"`
	ResumeTime                       string                   `json:"resumeTime,omitempty"`
	Script                           *DomainEntityRef         `json:"script,omitempty"`
	StartAcwTime                     string                   `json:"startAcwTime,omitempty"`
	StartAlertingTime                string                   `json:"startAlertingTime,omitempty"`
	StartHoldTime                    string                   `json:"startHoldTime,omitempty"`
	StartTime                        string                   `json:"startTime,omitempty"`
	State                            string                   `json:"state,omitempty"`
	Team                             *DomainEntityRef         `json:"team,omitempty"`
	User                             *DomainEntityRef         `json:"user,omitempty"`
	ViewerUrl                        string                   `json:"viewerUrl,omitempty"`
	Wrapup                           *Wrapup                  `json:"wrapup,omitempty"`
	WrapupPrompt                     string                   `json:"wrapupPrompt,omitempty"`
	WrapupRequired                   bool                     `json:"wrapupRequired,omitempty"`
	WrapupSkipped                    bool                     `json:"wrapupSkipped,omitempty"`
	WrapupTimeoutMs                  int                      `json:"wrapupTimeoutMs,omitempty"`
}

type CobrowseWebMessagingSession struct {
	CommunicationType string `json:"communicationType,omitempty"`
	DateOfferEnds     string `json:"dateOfferEnds,omitempty"`
	Id                string `json:"id,omitempty"`
	JoinCode          string `json:"joinCode,omitempty"`
	Name              string `json:"name,omitempty"`
	SelfUri           string `json:"selfUri,omitempty"`
	WebsocketUrl      string `json:"websocketUrl,omitempty"`
}

type Cobrowsesession struct {
	AfterCallWork         *AfterCallWork `json:"afterCallWork,omitempty"`
	AfterCallWorkRequired bool           `json:"afterCallWorkRequired,omitempty"`
	CobrowseRole          string         `json:"cobrowseRole,omitempty"`
	CobrowseSessionId     string         `json:"cobrowseSessionId,omitempty"`
	ConnectedTime         string         `json:"connectedTime,omitempty"`
	Controlling           []string       `json:"controlling,omitempty"`
	DisconnectType        string         `json:"disconnectType,omitempty"`
	DisconnectedTime      string         `json:"disconnectedTime,omitempty"`
	Id                    string         `json:"id,omitempty"`
	InitialState          string         `json:"initialState,omitempty"`
	PeerId                string         `json:"peerId,omitempty"`
	Provider              string         `json:"provider,omitempty"`
	ProviderEventTime     string         `json:"providerEventTime,omitempty"`
	Segments              []*Segment     `json:"segments,omitempty"`
	Self                  *Address       `json:"self,omitempty"`
	StartAlertingTime     string         `json:"startAlertingTime,omitempty"`
	State                 string         `json:"state,omitempty"`
	ViewerUrl             string         `json:"viewerUrl,omitempty"`
	Wrapup                *Wrapup        `json:"wrapup,omitempty"`
}

type ConditionalGroupActivation struct {
	PilotRule *ConditionalGroupActivationPilotRule `json:"pilotRule,omitempty"`
	Rules     []*ConditionalGroupActivationRule    `json:"rules,omitempty"`
}

type ConditionalGroupActivationCondition struct {
	Operator     string                                  `json:"operator,omitempty"`
	SimpleMetric *ConditionalGroupActivationSimpleMetric `json:"simpleMetric,omitempty"`
	Value        float64                                 `json:"value,omitempty"`
}

type ConditionalGroupActivationPilotRule struct {
	ConditionExpression string                                 `json:"conditionExpression,omitempty"`
	Conditions          []*ConditionalGroupActivationCondition `json:"conditions,omitempty"`
}

type ConditionalGroupActivationRule struct {
	ConditionExpression string                                 `json:"conditionExpression,omitempty"`
	Conditions          []*ConditionalGroupActivationCondition `json:"conditions,omitempty"`
	Groups              []*MemberGroup                         `json:"groups,omitempty"`
}

type ConditionalGroupActivationSimpleMetric struct {
	Metric string           `json:"metric,omitempty"`
	Queue  *DomainEntityRef `json:"queue,omitempty"`
}

type ConditionalGroupRouting struct {
	Rules []*ConditionalGroupRoutingRule `json:"rules,omitempty"`
}

type ConditionalGroupRoutingRule struct {
	ConditionValue float64          `json:"conditionValue,omitempty"`
	Groups         []*MemberGroup   `json:"groups,omitempty"`
	Metric         string           `json:"metric,omitempty"`
	Operator       string           `json:"operator,omitempty"`
	Queue          *DomainEntityRef `json:"queue,omitempty"`
	WaitSeconds    int              `json:"waitSeconds,omitempty"`
}

type ConsultTransfer struct {
	AgentIndicatedAddress string       `json:"agentIndicatedAddress,omitempty"`
	ConsultingUserId      string       `json:"consultingUserId,omitempty"`
	Destination           *Destination `json:"destination,omitempty"`
	SpeakTo               string       `json:"speakTo,omitempty"`
}

type ConsultTransferResponse struct {
	DestinationParticipantId string `json:"destinationParticipantId,omitempty"`
}

type ConsultTransferToAddress struct {
	Address               string `json:"address,omitempty"`
	AgentIndicatedAddress string `json:"agentIndicatedAddress,omitempty"`
	ConsultingUserId      string `json:"consultingUserId,omitempty"`
	SpeakTo               string `json:"speakTo,omitempty"`
}

type ConsultTransferToAgent struct {
	AgentIndicatedAddress string `json:"agentIndicatedAddress,omitempty"`
	ConsultingUserId      string `json:"consultingUserId,omitempty"`
	SpeakTo               string `json:"speakTo,omitempty"`
	UserDisplayName       string `json:"userDisplayName,omitempty"`
	UserId                string `json:"userId,omitempty"`
}

type ConsultTransferToExternal struct {
	Address               string `json:"address,omitempty"`
	AgentIndicatedAddress string `json:"agentIndicatedAddress,omitempty"`
	ConsultingUserId      string `json:"consultingUserId,omitempty"`
	SpeakTo               string `json:"speakTo,omitempty"`
}

type ConsultTransferToExternalContact struct {
	AgentIndicatedAddress string `json:"agentIndicatedAddress,omitempty"`
	ConsultingUserId      string `json:"consultingUserId,omitempty"`
	ContactId             string `json:"contactId,omitempty"`
	PhoneType             string `json:"phoneType,omitempty"`
	SpeakTo               string `json:"speakTo,omitempty"`
}

type ConsultTransferToQueue struct {
	ConsultingUserId string `json:"consultingUserId,omitempty"`
	QueueId          string `json:"queueId,omitempty"`
	QueueName        string `json:"queueName,omitempty"`
	SpeakTo          string `json:"speakTo,omitempty"`
}

type ConsultTransferUpdate struct {
	ConsultingUserId string `json:"consultingUserId,omitempty"`
	SpeakTo          string `json:"speakTo,omitempty"`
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

type ContactAddress struct {
	Address1    string `json:"address1,omitempty"`
	Address2    string `json:"address2,omitempty"`
	City        string `json:"city,omitempty"`
	CountryCode string `json:"countryCode,omitempty"`
	PostalCode  string `json:"postalCode,omitempty"`
	State       string `json:"state,omitempty"`
}

type ContactAddressableEntityRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ContactIdentifier struct {
	DateCreated    string                     `json:"dateCreated,omitempty"`
	Division       *WritableStarrableDivision `json:"division,omitempty"`
	ExternalSource *ExternalSource            `json:"externalSource,omitempty"`
	PortfolioId    string                     `json:"portfolioId,omitempty"`
	Type           string                     `json:"type,omitempty"`
	Value          string                     `json:"value,omitempty"`
}

type ContactSort struct {
	Direction string `json:"direction,omitempty"`
	FieldName string `json:"fieldName,omitempty"`
	Numeric   bool   `json:"numeric,omitempty"`
}

type ContentButtonResponse struct {
	Id      string `json:"id,omitempty"`
	Payload string `json:"payload,omitempty"`
	Text    string `json:"text,omitempty"`
	Type    string `json:"type,omitempty"`
}

type ContentSetting struct {
	Story *StorySetting `json:"story,omitempty"`
}

type Conversation struct {
	Address            string                            `json:"address,omitempty"`
	ConversationIds    []string                          `json:"conversationIds,omitempty"`
	Divisions          []*ConversationDivisionMembership `json:"divisions,omitempty"`
	EndTime            string                            `json:"endTime,omitempty"`
	ExternalTag        string                            `json:"externalTag,omitempty"`
	Id                 string                            `json:"id,omitempty"`
	InactivityTimeout  string                            `json:"inactivityTimeout,omitempty"`
	MaxParticipants    int                               `json:"maxParticipants,omitempty"`
	Name               string                            `json:"name,omitempty"`
	Participants       []*Participant                    `json:"participants,omitempty"`
	RecentTransfers    []*TransferResponse               `json:"recentTransfers,omitempty"`
	RecordingState     string                            `json:"recordingState,omitempty"`
	SecurePause        bool                              `json:"securePause,omitempty"`
	SelfUri            string                            `json:"selfUri,omitempty"`
	StartTime          string                            `json:"startTime,omitempty"`
	State              string                            `json:"state,omitempty"`
	UtilizationLabelId string                            `json:"utilizationLabelId,omitempty"`
}

type ConversationAccessAttributesResponse struct {
	AccessAttributes []string `json:"accessAttributes,omitempty"`
}

type ConversationAccessAttributesUpdate struct {
	AccessAttributes []string `json:"accessAttributes,omitempty"`
}

type ConversationChannelMetadata struct {
	SubType string `json:"subType,omitempty"`
}

type ConversationChat struct {
	AfterCallWork         *AfterCallWork                  `json:"afterCallWork,omitempty"`
	AfterCallWorkRequired bool                            `json:"afterCallWorkRequired,omitempty"`
	AvatarImageUrl        string                          `json:"avatarImageUrl,omitempty"`
	ConnectedTime         string                          `json:"connectedTime,omitempty"`
	Direction             string                          `json:"direction,omitempty"`
	DisconnectType        string                          `json:"disconnectType,omitempty"`
	DisconnectedTime      string                          `json:"disconnectedTime,omitempty"`
	Held                  bool                            `json:"held,omitempty"`
	Id                    string                          `json:"id,omitempty"`
	InitialState          string                          `json:"initialState,omitempty"`
	JourneyContext        *JourneyContext                 `json:"journeyContext,omitempty"`
	PeerId                string                          `json:"peerId,omitempty"`
	Provider              string                          `json:"provider,omitempty"`
	QueueMediaSettings    *ConversationQueueMediaSettings `json:"queueMediaSettings,omitempty"`
	RecordingId           string                          `json:"recordingId,omitempty"`
	RoomId                string                          `json:"roomId,omitempty"`
	ScriptId              string                          `json:"scriptId,omitempty"`
	Segments              []*Segment                      `json:"segments,omitempty"`
	StartAlertingTime     string                          `json:"startAlertingTime,omitempty"`
	StartHoldTime         string                          `json:"startHoldTime,omitempty"`
	State                 string                          `json:"state,omitempty"`
	Wrapup                *Wrapup                         `json:"wrapup,omitempty"`
}

type ConversationContentAttachment struct {
	ContentSizeBytes int64  `json:"contentSizeBytes,omitempty"`
	Filename         string `json:"filename,omitempty"`
	Id               string `json:"id,omitempty"`
	MediaType        string `json:"mediaType,omitempty"`
	Mime             string `json:"mime,omitempty"`
	Sha256           string `json:"sha256,omitempty"`
	Text             string `json:"text,omitempty"`
	Url              string `json:"url,omitempty"`
}

type ConversationContentButtonResponse struct {
	OriginatingMessageId string `json:"originatingMessageId,omitempty"`
	Payload              string `json:"payload,omitempty"`
	Text                 string `json:"text,omitempty"`
	Type                 string `json:"type,omitempty"`
}

type ConversationContentCard struct {
	Actions       []*ConversationContentCardAction `json:"actions,omitempty"`
	DefaultAction *ConversationContentCardAction   `json:"defaultAction,omitempty"`
	Description   string                           `json:"description,omitempty"`
	Image         string                           `json:"image,omitempty"`
	Title         string                           `json:"title,omitempty"`
	Video         string                           `json:"video,omitempty"`
}

type ConversationContentCardAction struct {
	Payload string `json:"payload,omitempty"`
	Text    string `json:"text,omitempty"`
	Type    string `json:"type,omitempty"`
	Url     string `json:"url,omitempty"`
}

type ConversationContentCarousel struct {
	Cards []*ConversationContentCard `json:"cards,omitempty"`
}

type ConversationContentDatePicker struct {
	AvailableTimes    []*ConversationContentDatePickerAvailableTime `json:"availableTimes,omitempty"`
	DateDisplayFormat string                                        `json:"dateDisplayFormat,omitempty"`
	DateMaximum       string                                        `json:"dateMaximum,omitempty"`
	DateMinimum       string                                        `json:"dateMinimum,omitempty"`
	Id                string                                        `json:"id,omitempty"`
	ImageUrl          string                                        `json:"imageUrl,omitempty"`
	Location          *ConversationContentLocation                  `json:"location,omitempty"`
	Subtitle          string                                        `json:"subtitle,omitempty"`
	Title             string                                        `json:"title,omitempty"`
}

type ConversationContentDatePickerAvailableTime struct {
	DateTime string `json:"dateTime,omitempty"`
	Duration int64  `json:"duration,omitempty"`
}

type ConversationContentForm struct {
	CannedResponseId     string                                   `json:"cannedResponseId,omitempty"`
	FormPages            []*ConversationFormPage                  `json:"formPages,omitempty"`
	Introduction         *ConversationContentIntroduction         `json:"introduction,omitempty"`
	OriginatingMessageId string                                   `json:"originatingMessageId,omitempty"`
	ReceivedMessage      *ConversationContentReceivedReplyMessage `json:"receivedMessage,omitempty"`
	ReplyMessage         *ConversationContentReceivedReplyMessage `json:"replyMessage,omitempty"`
	Response             []*ConversationFormResponseComponent     `json:"response,omitempty"`
	ShowSummary          bool                                     `json:"showSummary,omitempty"`
}

type ConversationContentInput struct {
	AutoCompleteType string `json:"autoCompleteType,omitempty"`
	Id               string `json:"id,omitempty"`
	IsMultipleLine   bool   `json:"isMultipleLine,omitempty"`
	IsRequired       bool   `json:"isRequired,omitempty"`
	KeyboardType     string `json:"keyboardType,omitempty"`
	PlaceholderText  string `json:"placeholderText,omitempty"`
	Subtitle         string `json:"subtitle,omitempty"`
	Title            string `json:"title,omitempty"`
}

type ConversationContentInteractiveApplication struct {
	Name            string                                   `json:"name,omitempty"`
	ReceivedMessage *ConversationContentReceivedReplyMessage `json:"receivedMessage,omitempty"`
	ReplyMessage    *ConversationContentReceivedReplyMessage `json:"replyMessage,omitempty"`
	Url             string                                   `json:"url,omitempty"`
}

type ConversationContentIntroduction struct {
	ButtonText string `json:"buttonText,omitempty"`
	ImageUrl   string `json:"imageUrl,omitempty"`
	Subtitle   string `json:"subtitle,omitempty"`
	Title      string `json:"title,omitempty"`
}

type ConversationContentLineItem struct {
	Description string  `json:"description,omitempty"`
	Identifier  string  `json:"identifier,omitempty"`
	Name        string  `json:"name,omitempty"`
	Price       float64 `json:"price,omitempty"`
}

type ConversationContentListPicker struct {
	Id              string                                   `json:"id,omitempty"`
	ReceivedMessage *ConversationContentReceivedReplyMessage `json:"receivedMessage,omitempty"`
	ReplyMessage    *ConversationContentReceivedReplyMessage `json:"replyMessage,omitempty"`
	Sections        []*ConversationContentListPickerSection  `json:"sections,omitempty"`
}

type ConversationContentListPickerItem struct {
	Id       string `json:"id,omitempty"`
	ImageUrl string `json:"imageUrl,omitempty"`
	Subtitle string `json:"subtitle,omitempty"`
	Title    string `json:"title,omitempty"`
}

type ConversationContentListPickerSection struct {
	Items             []*ConversationContentListPickerItem `json:"items,omitempty"`
	MultipleSelection bool                                 `json:"multipleSelection,omitempty"`
	Title             string                               `json:"title,omitempty"`
}

type ConversationContentLocation struct {
	Address   string  `json:"address,omitempty"`
	Latitude  float64 `json:"latitude,omitempty"`
	Longitude float64 `json:"longitude,omitempty"`
	Text      string  `json:"text,omitempty"`
	Url       string  `json:"url,omitempty"`
}

type ConversationContentNotificationResponse struct {
	NotificationStatus   string `json:"notificationStatus,omitempty"`
	NotificationText     string `json:"notificationText,omitempty"`
	OriginatingMessageId string `json:"originatingMessageId,omitempty"`
	ReferenceId          string `json:"referenceId,omitempty"`
}

type ConversationContentNotificationTemplate struct {
	Body     *ConversationNotificationTemplateBody     `json:"body,omitempty"`
	Buttons  []*ConversationNotificationTemplateButton `json:"buttons,omitempty"`
	Footer   *ConversationNotificationTemplateFooter   `json:"footer,omitempty"`
	Header   *ConversationNotificationTemplateHeader   `json:"header,omitempty"`
	Id       string                                    `json:"id,omitempty"`
	Language string                                    `json:"language,omitempty"`
}

type ConversationContentPaymentRequest struct {
	CountryCode           string                                     `json:"countryCode,omitempty"`
	CurrencyCode          string                                     `json:"currencyCode,omitempty"`
	LineItems             []*ConversationContentLineItem             `json:"lineItems,omitempty"`
	OrderTotal            float64                                    `json:"orderTotal,omitempty"`
	PaymentPlatform       string                                     `json:"paymentPlatform,omitempty"`
	ReceivedMessage       *ConversationContentReceivedReplyMessage   `json:"receivedMessage,omitempty"`
	ReplyMessage          *ConversationContentReceivedReplyMessage   `json:"replyMessage,omitempty"`
	RequiredContactFields []*ConversationContentRequiredContactField `json:"requiredContactFields,omitempty"`
	ShippingOptions       []*ConversationContentLineItem             `json:"shippingOptions,omitempty"`
}

type ConversationContentPaymentResponse struct {
	FailureReason        string `json:"failureReason,omitempty"`
	OriginatingMessageId string `json:"originatingMessageId,omitempty"`
	PaymentStatus        string `json:"paymentStatus,omitempty"`
}

type ConversationContentPush struct {
	DeviceToken             string                                     `json:"deviceToken,omitempty"`
	DeviceTokenId           string                                     `json:"deviceTokenId,omitempty"`
	DeviceType              string                                     `json:"deviceType,omitempty"`
	Expiration              int64                                      `json:"expiration,omitempty"`
	FailedMessages          []*ConversationPushFailedMessageReferences `json:"failedMessages,omitempty"`
	NotificationMessage     *ConversationPushNotificationMessageLabel  `json:"notificationMessage,omitempty"`
	PushProviderIntegration *ConversationPushProviderIntegration       `json:"pushProviderIntegration,omitempty"`
}

type ConversationContentQuickReply struct {
	Action      string `json:"action,omitempty"`
	Image       string `json:"image,omitempty"`
	Payload     string `json:"payload,omitempty"`
	SummaryText string `json:"summaryText,omitempty"`
	Text        string `json:"text,omitempty"`
}

type ConversationContentQuickReplyV2 struct {
	Actions []*ConversationContentQuickReply `json:"actions,omitempty"`
	Title   string                           `json:"title,omitempty"`
}

type ConversationContentReaction struct {
	Count        int    `json:"count,omitempty"`
	ReactionType string `json:"reactionType,omitempty"`
}

type ConversationContentReceivedReplyMessage struct {
	ButtonLabel string `json:"buttonLabel,omitempty"`
	Header      string `json:"header,omitempty"`
	ImageUrl    string `json:"imageUrl,omitempty"`
	Subtitle    string `json:"subtitle,omitempty"`
	Title       string `json:"title,omitempty"`
}

type ConversationContentRequiredContactField struct {
	ContactField string `json:"contactField,omitempty"`
}

type ConversationContentStory struct {
	ReplyToId string `json:"replyToId,omitempty"`
	Type      string `json:"type,omitempty"`
	Url       string `json:"url,omitempty"`
}

type ConversationContentText struct {
	Body string `json:"body,omitempty"`
	Type string `json:"type,omitempty"`
}

type ConversationContentWheelPicker struct {
	Id    string                                `json:"id,omitempty"`
	Items []*ConversationContentWheelPickerItem `json:"items,omitempty"`
}

type ConversationContentWheelPickerItem struct {
	Id    string `json:"id,omitempty"`
	Title string `json:"title,omitempty"`
	Value string `json:"value,omitempty"`
}

type ConversationContext struct {
	Id          string `json:"id,omitempty"`
	Participant string `json:"participant,omitempty"`
	Text        string `json:"text,omitempty"`
}

type ConversationCustomAttributesSearchCriteria struct {
	DateFormat string                                        `json:"dateFormat,omitempty"`
	EndValue   string                                        `json:"endValue,omitempty"`
	Fields     []string                                      `json:"fields,omitempty"`
	Group      []*ConversationCustomAttributesSearchCriteria `json:"group,omitempty"`
	Operator   string                                        `json:"operator,omitempty"`
	StartValue string                                        `json:"startValue,omitempty"`
	Type       string                                        `json:"type,omitempty"`
	Value      string                                        `json:"value,omitempty"`
	Values     []string                                      `json:"values,omitempty"`
}

type ConversationCustomAttributesSearchRequest struct {
	Expand                []string                                      `json:"expand,omitempty"`
	PageNumber            int                                           `json:"pageNumber,omitempty"`
	PageSize              int                                           `json:"pageSize,omitempty"`
	QueryCustomAttributes []*ConversationCustomAttributesSearchCriteria `json:"queryCustomAttributes,omitempty"`
	QueryReservedFields   []*ConversationCustomAttributesSearchCriteria `json:"queryReservedFields,omitempty"`
	Sort                  []*SearchSort                                 `json:"sort,omitempty"`
	SortBy                string                                        `json:"sortBy,omitempty"`
	SortOrder             string                                        `json:"sortOrder,omitempty"`
}

type ConversationDataSchema struct {
	CreatedBy   *DomainEntityRef                `json:"createdBy,omitempty"`
	DateCreated string                          `json:"dateCreated,omitempty"`
	Enabled     bool                            `json:"enabled,omitempty"`
	Id          string                          `json:"id,omitempty"`
	JsonSchema  *ConversationJsonSchemaDocument `json:"jsonSchema,omitempty"`
	SelfUri     string                          `json:"selfUri,omitempty"`
	Version     int                             `json:"version,omitempty"`
}

type ConversationDataSchemaListing struct {
	Entities []*ConversationDataSchema `json:"entities,omitempty"`
	SelfUri  string                    `json:"selfUri,omitempty"`
	Total    int64                     `json:"total,omitempty"`
}

type ConversationDivisionMembership struct {
	Division *DomainEntityRef     `json:"division,omitempty"`
	Entities []*DivisionEntityRef `json:"entities,omitempty"`
}

type ConversationEditedInput struct {
	DateModified string `json:"dateModified,omitempty"`
	Text         string `json:"text,omitempty"`
}

type ConversationEncryptionConfiguration struct {
	Id                   string     `json:"id,omitempty"`
	KeyConfigurationType string     `json:"keyConfigurationType,omitempty"`
	LastError            *ErrorBody `json:"lastError,omitempty"`
	SelfUri              string     `json:"selfUri,omitempty"`
	Url                  string     `json:"url,omitempty"`
}

type ConversationEncryptionConfigurationListing struct {
	Entities []*ConversationEncryptionConfiguration `json:"entities,omitempty"`
	SelfUri  string                                 `json:"selfUri,omitempty"`
	Total    int64                                  `json:"total,omitempty"`
}

type ConversationEnrichment struct {
	Language    *ConversationEnrichmentLanguage    `json:"language,omitempty"`
	SentimentV2 *ConversationEnrichmentSentimentV2 `json:"sentimentV2,omitempty"`
}

type ConversationEnrichmentLanguage struct {
	Language string `json:"language,omitempty"`
}

type ConversationEnrichmentSentimentV2 struct {
	Tag string `json:"tag,omitempty"`
}

type ConversationEntityListing struct {
	Entities    []*Conversation `json:"entities,omitempty"`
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

type ConversationEventCoBrowse struct {
	SessionId        string `json:"sessionId,omitempty"`
	SessionJoinToken string `json:"sessionJoinToken,omitempty"`
	Type             string `json:"type,omitempty"`
}

type ConversationEventPresence struct {
	ReceivedMessage *ConversationContentReceivedReplyMessage `json:"receivedMessage,omitempty"`
	ReplyMessage    *ConversationContentReceivedReplyMessage `json:"replyMessage,omitempty"`
	Type            string                                   `json:"type,omitempty"`
}

type ConversationEventTyping struct {
	Duration int64  `json:"duration,omitempty"`
	Type     string `json:"type,omitempty"`
}

type ConversationEventVideo struct {
	Jwt        string `json:"jwt,omitempty"`
	OfferingId string `json:"offeringId,omitempty"`
	Type       string `json:"type,omitempty"`
}

type ConversationFormPage struct {
	PageComponents []*ConversationFormPageComponent `json:"pageComponents,omitempty"`
	Subtitle       string                           `json:"subtitle,omitempty"`
	Title          string                           `json:"title,omitempty"`
}

type ConversationFormPageComponent struct {
	DatePicker        *ConversationContentDatePicker  `json:"datePicker,omitempty"`
	FormComponentType string                          `json:"formComponentType,omitempty"`
	Input             *ConversationContentInput       `json:"input,omitempty"`
	ListPicker        *ConversationContentListPicker  `json:"listPicker,omitempty"`
	WheelPicker       *ConversationContentWheelPicker `json:"wheelPicker,omitempty"`
}

type ConversationFormResponseComponent struct {
	Component *ConversationFormResponseContent `json:"component,omitempty"`
	Id        string                           `json:"id,omitempty"`
}

type ConversationFormResponseContent struct {
	ButtonResponse *ConversationContentButtonResponse `json:"buttonResponse,omitempty"`
	ContentType    string                             `json:"contentType,omitempty"`
}

type ConversationJsonSchemaDocument struct {
	Description string         `json:"description,omitempty"`
	Properties  map[string]any `json:"properties,omitempty"`
	Required    []string       `json:"required,omitempty"`
	Schema      string         `json:"$schema,omitempty"`
	Title       string         `json:"title,omitempty"`
}

type ConversationJsonSchemaRequest struct {
	Description string         `json:"description,omitempty"`
	Properties  map[string]any `json:"properties,omitempty"`
	Required    []string       `json:"required,omitempty"`
	Schema      string         `json:"$schema,omitempty"`
	Title       string         `json:"title,omitempty"`
}

type ConversationMessageContent struct {
	Attachment             *ConversationContentAttachment             `json:"attachment,omitempty"`
	ButtonResponse         *ConversationContentButtonResponse         `json:"buttonResponse,omitempty"`
	Card                   *ConversationContentCard                   `json:"card,omitempty"`
	Carousel               *ConversationContentCarousel               `json:"carousel,omitempty"`
	ContentType            string                                     `json:"contentType,omitempty"`
	DatePicker             *ConversationContentDatePicker             `json:"datePicker,omitempty"`
	Form                   *ConversationContentForm                   `json:"form,omitempty"`
	InteractiveApplication *ConversationContentInteractiveApplication `json:"interactiveApplication,omitempty"`
	ListPicker             *ConversationContentListPicker             `json:"listPicker,omitempty"`
	Location               *ConversationContentLocation               `json:"location,omitempty"`
	NotificationResponse   *ConversationContentNotificationResponse   `json:"notificationResponse,omitempty"`
	PaymentRequest         *ConversationContentPaymentRequest         `json:"paymentRequest,omitempty"`
	PaymentResponse        *ConversationContentPaymentResponse        `json:"paymentResponse,omitempty"`
	Push                   *ConversationContentPush                   `json:"push,omitempty"`
	QuickReply             *ConversationContentQuickReply             `json:"quickReply,omitempty"`
	QuickReplyV2           *ConversationContentQuickReplyV2           `json:"quickReplyV2,omitempty"`
	Reactions              []*ConversationContentReaction             `json:"reactions,omitempty"`
	Story                  *ConversationContentStory                  `json:"story,omitempty"`
	Template               *ConversationContentNotificationTemplate   `json:"template,omitempty"`
	Text                   *ConversationContentText                   `json:"text,omitempty"`
}

type ConversationMessageEvent struct {
	CoBrowse  *ConversationEventCoBrowse `json:"coBrowse,omitempty"`
	EventType string                     `json:"eventType,omitempty"`
	Presence  *ConversationEventPresence `json:"presence,omitempty"`
	Typing    *ConversationEventTyping   `json:"typing,omitempty"`
	Video     *ConversationEventVideo    `json:"video,omitempty"`
}

type ConversationMessageMetadata struct {
	Content []*ConversationMessageMetadataContent `json:"content,omitempty"`
	Events  []*ConversationMessageMetadataEvent   `json:"events,omitempty"`
	Type    string                                `json:"type,omitempty"`
}

type ConversationMessageMetadataContent struct {
	ContentType string `json:"contentType,omitempty"`
	SubType     string `json:"subType,omitempty"`
}

type ConversationMessageMetadataEvent struct {
	EventType string `json:"eventType,omitempty"`
	SubType   string `json:"subType,omitempty"`
}

type ConversationMessagingChannel struct {
	DateDeleted    string                              `json:"dateDeleted,omitempty"`
	DateModified   string                              `json:"dateModified,omitempty"`
	From           *ConversationMessagingFromRecipient `json:"from,omitempty"`
	Id             string                              `json:"id,omitempty"`
	MessageId      string                              `json:"messageId,omitempty"`
	Platform       string                              `json:"platform,omitempty"`
	PublicMetadata *ConversationPublicMetadata         `json:"publicMetadata,omitempty"`
	Time           string                              `json:"time,omitempty"`
	To             *ConversationMessagingToRecipient   `json:"to,omitempty"`
	Type           string                              `json:"type,omitempty"`
}

type ConversationMessagingFromRecipient struct {
	AdditionalIds             []*ConversationRecipientAdditionalIdentifier `json:"additionalIds,omitempty"`
	Email                     string                                       `json:"email,omitempty"`
	ExternalContactDivisionId string                                       `json:"externalContactDivisionId,omitempty"`
	ExternalContactId         string                                       `json:"externalContactId,omitempty"`
	FirstName                 string                                       `json:"firstName,omitempty"`
	Id                        string                                       `json:"id,omitempty"`
	IdType                    string                                       `json:"idType,omitempty"`
	Image                     string                                       `json:"image,omitempty"`
	LastName                  string                                       `json:"lastName,omitempty"`
	Nickname                  string                                       `json:"nickname,omitempty"`
}

type ConversationMessagingToRecipient struct {
	AdditionalIds             []*ConversationRecipientAdditionalIdentifier `json:"additionalIds,omitempty"`
	Email                     string                                       `json:"email,omitempty"`
	ExternalContactDivisionId string                                       `json:"externalContactDivisionId,omitempty"`
	ExternalContactId         string                                       `json:"externalContactId,omitempty"`
	FirstName                 string                                       `json:"firstName,omitempty"`
	Id                        string                                       `json:"id,omitempty"`
	IdType                    string                                       `json:"idType,omitempty"`
	Image                     string                                       `json:"image,omitempty"`
	LastName                  string                                       `json:"lastName,omitempty"`
	Nickname                  string                                       `json:"nickname,omitempty"`
}

type ConversationNormalizedMessage struct {
	ByoSmsIntegrationId string                           `json:"byoSmsIntegrationId,omitempty"`
	Channel             *ConversationMessagingChannel    `json:"channel,omitempty"`
	Content             []*ConversationMessageContent    `json:"content,omitempty"`
	Direction           string                           `json:"direction,omitempty"`
	Enrichment          *ConversationEnrichment          `json:"enrichment,omitempty"`
	Events              []*ConversationMessageEvent      `json:"events,omitempty"`
	Id                  string                           `json:"id,omitempty"`
	IsFinalReceipt      bool                             `json:"isFinalReceipt,omitempty"`
	Metadata            map[string]any                   `json:"metadata,omitempty"`
	OriginatingEntity   string                           `json:"originatingEntity,omitempty"`
	Reasons             []*ConversationReason            `json:"reasons,omitempty"`
	RelatedMessages     []*ConversationNormalizedMessage `json:"relatedMessages,omitempty"`
	Status              string                           `json:"status,omitempty"`
	Text                string                           `json:"text,omitempty"`
	Type                string                           `json:"type,omitempty"`
}

type ConversationNotificationTemplateBody struct {
	Parameters []*ConversationNotificationTemplateParameter `json:"parameters,omitempty"`
	Text       string                                       `json:"text,omitempty"`
}

type ConversationNotificationTemplateButton struct {
	Index       int64                                        `json:"index,omitempty"`
	Parameters  []*ConversationNotificationTemplateParameter `json:"parameters,omitempty"`
	Payload     string                                       `json:"payload,omitempty"`
	PhoneNumber string                                       `json:"phoneNumber,omitempty"`
	Text        string                                       `json:"text,omitempty"`
	Type        string                                       `json:"type,omitempty"`
	Url         string                                       `json:"url,omitempty"`
}

type ConversationNotificationTemplateFooter struct {
	Text string `json:"text,omitempty"`
}

type ConversationNotificationTemplateHeader struct {
	Media      *ConversationContentAttachment               `json:"media,omitempty"`
	Parameters []*ConversationNotificationTemplateParameter `json:"parameters,omitempty"`
	Text       string                                       `json:"text,omitempty"`
	Type       string                                       `json:"type,omitempty"`
}

type ConversationNotificationTemplateParameter struct {
	Name string `json:"name,omitempty"`
	Text string `json:"text,omitempty"`
}

type ConversationParticipantSearchCriteria struct {
	DateFormat string                                   `json:"dateFormat,omitempty"`
	EndValue   string                                   `json:"endValue,omitempty"`
	Fields     []string                                 `json:"fields,omitempty"`
	Group      []*ConversationParticipantSearchCriteria `json:"group,omitempty"`
	Operator   string                                   `json:"operator,omitempty"`
	StartValue string                                   `json:"startValue,omitempty"`
	Type       string                                   `json:"type,omitempty"`
	Value      string                                   `json:"value,omitempty"`
	Values     []string                                 `json:"values,omitempty"`
}

type ConversationParticipantSearchRequest struct {
	Cursor       string                                   `json:"cursor,omitempty"`
	Query        []*ConversationParticipantSearchCriteria `json:"query,omitempty"`
	ReturnFields []string                                 `json:"returnFields,omitempty"`
	Sort         []*SearchSort                            `json:"sort,omitempty"`
	SortBy       string                                   `json:"sortBy,omitempty"`
	SortOrder    string                                   `json:"sortOrder,omitempty"`
}

type ConversationPublicMetadata struct {
	ReplyToId string `json:"replyToId,omitempty"`
	RootId    string `json:"rootId,omitempty"`
	Url       string `json:"url,omitempty"`
}

type ConversationPushFailedMessageReferences struct {
	Id string `json:"id,omitempty"`
}

type ConversationPushNotificationMessageLabel struct {
	Body  string `json:"body,omitempty"`
	Title string `json:"title,omitempty"`
}

type ConversationPushProviderIntegration struct {
	Id       string `json:"id,omitempty"`
	Provider string `json:"provider,omitempty"`
}

type ConversationQueueMediaSettings struct {
	AlertingTimeoutSeconds       int     `json:"alertingTimeoutSeconds,omitempty"`
	AutoAnswerAlertToneSeconds   float64 `json:"autoAnswerAlertToneSeconds,omitempty"`
	EnableAutoAnswer             bool    `json:"enableAutoAnswer,omitempty"`
	ManualAnswerAlertToneSeconds float64 `json:"manualAnswerAlertToneSeconds,omitempty"`
}

type ConversationReason struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

type ConversationRecipientAdditionalIdentifier struct {
	Type  string `json:"type,omitempty"`
	Value string `json:"value,omitempty"`
}

type ConversationReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ConversationRoutingData struct {
	Label             string                  `json:"label,omitempty"`
	Language          *AddressableEntityRef   `json:"language,omitempty"`
	Priority          int                     `json:"priority,omitempty"`
	Queue             *AddressableEntityRef   `json:"queue,omitempty"`
	ScoredAgents      []*ScoredAgent          `json:"scoredAgents,omitempty"`
	SkillExpression   string                  `json:"skillExpression,omitempty"`
	SkillExpressionId string                  `json:"skillExpressionId,omitempty"`
	Skills            []*AddressableEntityRef `json:"skills,omitempty"`
}

type ConversationSchemaUpdateRequest struct {
	Enabled    bool                           `json:"enabled,omitempty"`
	JsonSchema *ConversationJsonSchemaRequest `json:"jsonSchema,omitempty"`
	Version    int                            `json:"version,omitempty"`
}

type ConversationSecureAttributes struct {
	Attributes map[string]any `json:"attributes,omitempty"`
	Version    int            `json:"version,omitempty"`
}

type ConversationSessionSummary struct {
	Communication        *Entity                           `json:"communication,omitempty"`
	Confidence           float32                           `json:"confidence,omitempty"`
	DateCreated          string                            `json:"dateCreated,omitempty"`
	EditedSummary        *ConversationEditedInput          `json:"editedSummary,omitempty"`
	Followup             *ConversationSummaryFollowup      `json:"followup,omitempty"`
	Id                   string                            `json:"id,omitempty"`
	Labels               []*ConversationSummaryLabel       `json:"labels,omitempty"`
	Language             string                            `json:"language,omitempty"`
	LastEditedBy         *ConversationSummaryEditedBy      `json:"lastEditedBy,omitempty"`
	LatestCommunication  *Entity                           `json:"latestCommunication,omitempty"`
	MediaType            string                            `json:"mediaType,omitempty"`
	Participants         []*AddressableEntityRef           `json:"participants,omitempty"`
	PredictedWrapupCodes []*ConversationSummaryWrapupCode  `json:"predictedWrapupCodes,omitempty"`
	Queue                *AddressableEntityRef             `json:"queue,omitempty"`
	Reason               *ConversationSummaryReason        `json:"reason,omitempty"`
	Resolution           *ConversationSummaryResolution    `json:"resolution,omitempty"`
	Status               string                            `json:"status,omitempty"`
	SummarySourceType    string                            `json:"summarySourceType,omitempty"`
	Text                 string                            `json:"text,omitempty"`
	TriggerSource        *ConversationSummaryTriggerSource `json:"triggerSource,omitempty"`
	TriggerType          string                            `json:"triggerType,omitempty"`
}

type ConversationSummariesGetResponse struct {
	Conversation     *AddressableEntityRef         `json:"conversation,omitempty"`
	SessionSummaries []*ConversationSessionSummary `json:"sessionSummaries,omitempty"`
	Summary          *ConversationSummary          `json:"summary,omitempty"`
}

type ConversationSummary struct {
	Confidence           float32                           `json:"confidence,omitempty"`
	DateCreated          string                            `json:"dateCreated,omitempty"`
	EditedSummary        *ConversationEditedInput          `json:"editedSummary,omitempty"`
	Followup             *ConversationSummaryFollowup      `json:"followup,omitempty"`
	Id                   string                            `json:"id,omitempty"`
	Labels               []*ConversationSummaryLabel       `json:"labels,omitempty"`
	Language             string                            `json:"language,omitempty"`
	LastEditedBy         *ConversationSummaryEditedBy      `json:"lastEditedBy,omitempty"`
	LatestCommunication  *Entity                           `json:"latestCommunication,omitempty"`
	MediaType            string                            `json:"mediaType,omitempty"`
	Participants         []*AddressableEntityRef           `json:"participants,omitempty"`
	PredictedWrapupCodes []*ConversationSummaryWrapupCode  `json:"predictedWrapupCodes,omitempty"`
	Queue                *AddressableEntityRef             `json:"queue,omitempty"`
	Reason               *ConversationSummaryReason        `json:"reason,omitempty"`
	Resolution           *ConversationSummaryResolution    `json:"resolution,omitempty"`
	Status               string                            `json:"status,omitempty"`
	SummarySourceType    string                            `json:"summarySourceType,omitempty"`
	Text                 string                            `json:"text,omitempty"`
	TriggerSource        *ConversationSummaryTriggerSource `json:"triggerSource,omitempty"`
	TriggerType          string                            `json:"triggerType,omitempty"`
}

type ConversationSummaryEditedBy struct {
	Purpose string                `json:"purpose,omitempty"`
	User    *AddressableEntityRef `json:"user,omitempty"`
}

type ConversationSummaryFollowup struct {
	Confidence  float32 `json:"confidence,omitempty"`
	Description string  `json:"description,omitempty"`
	Text        string  `json:"text,omitempty"`
}

type ConversationSummaryLabel struct {
	Description string `json:"description,omitempty"`
	Name        string `json:"name,omitempty"`
	Type        string `json:"type,omitempty"`
}

type ConversationSummaryReason struct {
	Confidence  float32 `json:"confidence,omitempty"`
	Description string  `json:"description,omitempty"`
	Text        string  `json:"text,omitempty"`
}

type ConversationSummaryResolution struct {
	Confidence  float32 `json:"confidence,omitempty"`
	Description string  `json:"description,omitempty"`
	Outcome     string  `json:"outcome,omitempty"`
	Text        string  `json:"text,omitempty"`
}

type ConversationSummaryTriggerSource struct {
	SourceId      string `json:"sourceId,omitempty"`
	SourceOutcome string `json:"sourceOutcome,omitempty"`
	SourceType    string `json:"sourceType,omitempty"`
}

type ConversationSummaryWrapupCode struct {
	Confidence  float32 `json:"confidence,omitempty"`
	Description string  `json:"description,omitempty"`
	Id          string  `json:"id,omitempty"`
	Name        string  `json:"name,omitempty"`
	SelfUri     string  `json:"selfUri,omitempty"`
}

type ConversationTagsUpdate struct {
	ExternalTag string `json:"externalTag,omitempty"`
}

type ConversationThreadingWindow struct {
	DefaultTimeoutMinutes int64                                 `json:"defaultTimeoutMinutes,omitempty"`
	Id                    string                                `json:"id,omitempty"`
	Settings              []*ConversationThreadingWindowSetting `json:"settings,omitempty"`
}

type ConversationThreadingWindowSetting struct {
	MessengerType    string `json:"messengerType,omitempty"`
	TimeoutInMinutes int64  `json:"timeoutInMinutes,omitempty"`
}

type ConversationUser struct {
	Id string `json:"id,omitempty"`
}

type ConversationUtilizationLabelUpdate struct {
	UtilizationLabelId string `json:"utilizationLabelId,omitempty"`
}

type CopyAttachmentsRequest struct {
	Attachments   []*Attachment    `json:"attachments,omitempty"`
	SourceMessage *DomainEntityRef `json:"sourceMessage,omitempty"`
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

type CoverSheet struct {
	Locale string `json:"locale,omitempty"`
	Notes  string `json:"notes,omitempty"`
}

type CreateCallRequest struct {
	AgentIndicatedAddress  string         `json:"agentIndicatedAddress,omitempty"`
	Attributes             map[string]any `json:"attributes,omitempty"`
	CallFromQueueId        string         `json:"callFromQueueId,omitempty"`
	CallQueueId            string         `json:"callQueueId,omitempty"`
	CallUserId             string         `json:"callUserId,omitempty"`
	CallerId               string         `json:"callerId,omitempty"`
	CallerIdName           string         `json:"callerIdName,omitempty"`
	ConversationIds        []string       `json:"conversationIds,omitempty"`
	ExternalContactId      string         `json:"externalContactId,omitempty"`
	Label                  string         `json:"label,omitempty"`
	LanguageId             string         `json:"languageId,omitempty"`
	Participants           []*Destination `json:"participants,omitempty"`
	PhoneNumber            string         `json:"phoneNumber,omitempty"`
	Priority               int            `json:"priority,omitempty"`
	RoutingSkillExpression string         `json:"routingSkillExpression,omitempty"`
	RoutingSkillsIds       []string       `json:"routingSkillsIds,omitempty"`
	UuiData                string         `json:"uuiData,omitempty"`
}

type CreateCallResponse struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type CreateCallbackCommand struct {
	CallbackNumbers                   []string       `json:"callbackNumbers,omitempty"`
	CallbackScheduledTime             string         `json:"callbackScheduledTime,omitempty"`
	CallbackUserName                  string         `json:"callbackUserName,omitempty"`
	CallerId                          string         `json:"callerId,omitempty"`
	CallerIdName                      string         `json:"callerIdName,omitempty"`
	CountryCode                       string         `json:"countryCode,omitempty"`
	CustomerFirstCallbackDeliveryMode string         `json:"customerFirstCallbackDeliveryMode,omitempty"`
	Data                              map[string]any `json:"data,omitempty"`
	QueueId                           string         `json:"queueId,omitempty"`
	RoutingData                       *RoutingData   `json:"routingData,omitempty"`
	ScriptId                          string         `json:"scriptId,omitempty"`
	ValidateCallbackNumbers           bool           `json:"validateCallbackNumbers,omitempty"`
}

type CreateCallbackOnConversationCommand struct {
	CallbackNumbers                   []string       `json:"callbackNumbers,omitempty"`
	CallbackScheduledTime             string         `json:"callbackScheduledTime,omitempty"`
	CallbackUserName                  string         `json:"callbackUserName,omitempty"`
	CallerId                          string         `json:"callerId,omitempty"`
	CallerIdName                      string         `json:"callerIdName,omitempty"`
	CountryCode                       string         `json:"countryCode,omitempty"`
	CustomerFirstCallbackDeliveryMode string         `json:"customerFirstCallbackDeliveryMode,omitempty"`
	Data                              map[string]any `json:"data,omitempty"`
	QueueId                           string         `json:"queueId,omitempty"`
	RoutingData                       *RoutingData   `json:"routingData,omitempty"`
	ScriptId                          string         `json:"scriptId,omitempty"`
	ValidateCallbackNumbers           bool           `json:"validateCallbackNumbers,omitempty"`
}

type CreateCallbackResponse struct {
	CallbackIdentifiers      []*CallbackIdentifier `json:"callbackIdentifiers,omitempty"`
	Conversation             *DomainEntityRef      `json:"conversation,omitempty"`
	ScheduleEvaluationResult string                `json:"scheduleEvaluationResult,omitempty"`
}

type CreateDraftRequest struct {
	DraftType   string                     `json:"draftType,omitempty"`
	Translation *HistoryHeadersTranslation `json:"translation,omitempty"`
}

type CreateEmailRequest struct {
	Attributes        map[string]any `json:"attributes,omitempty"`
	Direction         string         `json:"direction,omitempty"`
	ExternalContactId string         `json:"externalContactId,omitempty"`
	FlowId            string         `json:"flowId,omitempty"`
	FromAddress       string         `json:"fromAddress,omitempty"`
	FromName          string         `json:"fromName,omitempty"`
	HtmlBody          string         `json:"htmlBody,omitempty"`
	LanguageId        string         `json:"languageId,omitempty"`
	Priority          int64          `json:"priority,omitempty"`
	Provider          string         `json:"provider,omitempty"`
	QueueId           string         `json:"queueId,omitempty"`
	SkillExpression   string         `json:"skillExpression,omitempty"`
	SkillIds          []string       `json:"skillIds,omitempty"`
	Subject           string         `json:"subject,omitempty"`
	TextBody          string         `json:"textBody,omitempty"`
	ToAddress         string         `json:"toAddress,omitempty"`
	ToName            string         `json:"toName,omitempty"`
	UtilizationLabel  string         `json:"utilizationLabel,omitempty"`
}

type CreateOutboundMessagingConversationRequest struct {
	ExternalContactId       string `json:"externalContactId,omitempty"`
	QueueId                 string `json:"queueId,omitempty"`
	ToAddress               string `json:"toAddress,omitempty"`
	ToAddressMessengerType  string `json:"toAddressMessengerType,omitempty"`
	UseExistingConversation bool   `json:"useExistingConversation,omitempty"`
	UseUserFromAddress      bool   `json:"useUserFromAddress,omitempty"`
}

type CreateOutboundMessagingConversationResponse struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type CreateSecureSession struct {
	Disconnect          bool   `json:"disconnect,omitempty"`
	FlowId              string `json:"flowId,omitempty"`
	SourceParticipantId string `json:"sourceParticipantId,omitempty"`
	UserData            string `json:"userData,omitempty"`
}

type CustomAttributes struct {
	ConversationId             string                  `json:"conversationId,omitempty"`
	CustomAttributes           map[string]any          `json:"customAttributes,omitempty"`
	CustomAttributesTimestamps map[string]any          `json:"customAttributesTimestamps,omitempty"`
	DateCreated                string                  `json:"dateCreated,omitempty"`
	DateModified               string                  `json:"dateModified,omitempty"`
	Divisions                  []string                `json:"divisions,omitempty"`
	Id                         string                  `json:"id,omitempty"`
	Name                       string                  `json:"name,omitempty"`
	Schema                     *ConversationDataSchema `json:"schema,omitempty"`
	SelfUri                    string                  `json:"selfUri,omitempty"`
	Version                    int                     `json:"version,omitempty"`
}

type CustomAttributesBulkUpdateResponseMap struct {
	Results map[string]any `json:"results,omitempty"`
}

type CustomAttributesIdResponse struct {
	Id string `json:"id,omitempty"`
}

type CustomAttributesListing struct {
	Results []*CustomAttributes `json:"results,omitempty"`
}

type CustomAttributesPatchRequest struct {
	CustomAttributes map[string]any `json:"customAttributes,omitempty"`
	Divisions        []string       `json:"divisions,omitempty"`
	Id               string         `json:"id,omitempty"`
	Version          int            `json:"version,omitempty"`
}

type CustomAttributesUpdateRequest struct {
	CustomAttributes map[string]any `json:"customAttributes,omitempty"`
	Divisions        []string       `json:"divisions,omitempty"`
	Id               string         `json:"id,omitempty"`
	SchemaId         string         `json:"schemaId,omitempty"`
	Version          int            `json:"version,omitempty"`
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

type DefaultAnswer struct {
	Id            string `json:"id,omitempty"`
	NotApplicable bool   `json:"notApplicable,omitempty"`
}

type DefaultAnswersTo struct {
	HighestScore  bool `json:"highestScore,omitempty"`
	LowestScore   bool `json:"lowestScore,omitempty"`
	NotApplicable bool `json:"notApplicable,omitempty"`
	UserDefined   bool `json:"userDefined,omitempty"`
}

type Destination struct {
	Address string `json:"address,omitempty"`
	Name    string `json:"name,omitempty"`
	QueueId string `json:"queueId,omitempty"`
	UserId  string `json:"userId,omitempty"`
}

type Detail struct {
	EntityId   string `json:"entityId,omitempty"`
	EntityName string `json:"entityName,omitempty"`
	ErrorCode  string `json:"errorCode,omitempty"`
	FieldName  string `json:"fieldName,omitempty"`
}

type DiagnosticsSettings struct {
	ReportLowMaxCallsPerAgentAlert bool `json:"reportLowMaxCallsPerAgentAlert,omitempty"`
}

type DialerPreview struct {
	CallbackAutoAnswer bool                 `json:"callbackAutoAnswer,omitempty"`
	CampaignId         string               `json:"campaignId,omitempty"`
	ContactId          string               `json:"contactId,omitempty"`
	ContactListId      string               `json:"contactListId,omitempty"`
	Id                 string               `json:"id,omitempty"`
	PhoneNumberColumns []*PhoneNumberColumn `json:"phoneNumberColumns,omitempty"`
}

type Digits struct {
	Digits string `json:"digits,omitempty"`
}

type DirectRouting struct {
	AgentWaitSeconds     int                         `json:"agentWaitSeconds,omitempty"`
	BackupQueueId        string                      `json:"backupQueueId,omitempty"`
	CallMediaSettings    *DirectRoutingMediaSettings `json:"callMediaSettings,omitempty"`
	EmailMediaSettings   *DirectRoutingMediaSettings `json:"emailMediaSettings,omitempty"`
	MessageMediaSettings *DirectRoutingMediaSettings `json:"messageMediaSettings,omitempty"`
	WaitForAgent         bool                        `json:"waitForAgent,omitempty"`
}

type DirectRoutingMediaSettings struct {
	UseAgentAddressOutbound bool `json:"useAgentAddressOutbound,omitempty"`
}

type DisconnectReason struct {
	Code   int    `json:"code,omitempty"`
	Phrase string `json:"phrase,omitempty"`
	Reason string `json:"reason,omitempty"`
	Type   string `json:"type,omitempty"`
}

type Disposition struct {
	AmdTimeout            *DispositionAmdTimeout        `json:"amdTimeout,omitempty"`
	Analyzer              string                        `json:"analyzer,omitempty"`
	DetectedSpeechEnd     string                        `json:"detectedSpeechEnd,omitempty"`
	DetectedSpeechStart   string                        `json:"detectedSpeechStart,omitempty"`
	DispositionParameters *DispositionParameters        `json:"dispositionParameters,omitempty"`
	Name                  string                        `json:"name,omitempty"`
	SilentCallTimeout     *DispositionSilentCallTimeout `json:"silentCallTimeout,omitempty"`
}

type DispositionAmdTimeout struct {
	TimeoutMs       int    `json:"timeoutMs,omitempty"`
	TimerEndTime    string `json:"timerEndTime,omitempty"`
	TimerStartEvent string `json:"timerStartEvent,omitempty"`
	TimerStartTime  string `json:"timerStartTime,omitempty"`
}

type DispositionParameters struct {
	AdjustableLiveSpeakerDetection *AdjustableLiveSpeakerDetection `json:"adjustableLiveSpeakerDetection,omitempty"`
}

type DispositionSilentCallTimeout struct {
	TimeoutMs      int    `json:"timeoutMs,omitempty"`
	TimerEndTime   string `json:"timerEndTime,omitempty"`
	TimerStartTime string `json:"timerStartTime,omitempty"`
}

type Division struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type DivisionEntityRef struct {
	DateDivisionUpdated string `json:"dateDivisionUpdated,omitempty"`
	Id                  string `json:"id,omitempty"`
	Name                string `json:"name,omitempty"`
	SelfUri             string `json:"selfUri,omitempty"`
}

type DomainEntityListingEvaluationForm struct {
	Entities    []*EvaluationForm `json:"entities,omitempty"`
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

type DomainEntityRef struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type DomainRole struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

type DraftManipulationRequest struct {
	DraftType string                     `json:"draftType,omitempty"`
	Translate *HistoryHeadersTranslation `json:"translate,omitempty"`
}

type DynamicContactQueueingSettings struct {
	Filter bool `json:"filter,omitempty"`
	Sort   bool `json:"sort,omitempty"`
}

type DynamicLineBalancingSettings struct {
	Enabled        bool `json:"enabled,omitempty"`
	RelativeWeight int  `json:"relativeWeight,omitempty"`
}

type Education struct {
	DateEnd      string `json:"dateEnd,omitempty"`
	DateStart    string `json:"dateStart,omitempty"`
	FieldOfStudy string `json:"fieldOfStudy,omitempty"`
	Notes        string `json:"notes,omitempty"`
	School       string `json:"school,omitempty"`
}

type Email struct {
	AfterCallWork         *AfterCallWork                  `json:"afterCallWork,omitempty"`
	AfterCallWorkRequired bool                            `json:"afterCallWorkRequired,omitempty"`
	AutoGenerated         bool                            `json:"autoGenerated,omitempty"`
	ConnectedTime         string                          `json:"connectedTime,omitempty"`
	Direction             string                          `json:"direction,omitempty"`
	DisconnectType        string                          `json:"disconnectType,omitempty"`
	DisconnectedTime      string                          `json:"disconnectedTime,omitempty"`
	DraftAttachments      []*Attachment                   `json:"draftAttachments,omitempty"`
	ErrorInfo             *ErrorBody                      `json:"errorInfo,omitempty"`
	Held                  bool                            `json:"held,omitempty"`
	Id                    string                          `json:"id,omitempty"`
	InitialState          string                          `json:"initialState,omitempty"`
	MessageId             string                          `json:"messageId,omitempty"`
	MessagesSent          int                             `json:"messagesSent,omitempty"`
	ParkTime              string                          `json:"parkTime,omitempty"`
	PeerId                string                          `json:"peerId,omitempty"`
	Provider              string                          `json:"provider,omitempty"`
	QueueMediaSettings    *ConversationQueueMediaSettings `json:"queueMediaSettings,omitempty"`
	RecordingId           string                          `json:"recordingId,omitempty"`
	ScriptId              string                          `json:"scriptId,omitempty"`
	Segments              []*Segment                      `json:"segments,omitempty"`
	Spam                  bool                            `json:"spam,omitempty"`
	StartAlertingTime     string                          `json:"startAlertingTime,omitempty"`
	StartHoldTime         string                          `json:"startHoldTime,omitempty"`
	State                 string                          `json:"state,omitempty"`
	Subject               string                          `json:"subject,omitempty"`
	Wrapup                *Wrapup                         `json:"wrapup,omitempty"`
}

type EmailAddress struct {
	Email string `json:"email,omitempty"`
	Name  string `json:"name,omitempty"`
}

type EmailConversation struct {
	Divisions          []*ConversationDivisionMembership `json:"divisions,omitempty"`
	Id                 string                            `json:"id,omitempty"`
	InactivityTimeout  string                            `json:"inactivityTimeout,omitempty"`
	Name               string                            `json:"name,omitempty"`
	OtherMediaUris     []string                          `json:"otherMediaUris,omitempty"`
	Participants       []*EmailMediaParticipant          `json:"participants,omitempty"`
	RecentTransfers    []*TransferResponse               `json:"recentTransfers,omitempty"`
	SelfUri            string                            `json:"selfUri,omitempty"`
	UtilizationLabelId string                            `json:"utilizationLabelId,omitempty"`
}

type EmailConversationEntityListing struct {
	Entities    []*EmailConversation `json:"entities,omitempty"`
	FirstUri    string               `json:"firstUri,omitempty"`
	LastUri     string               `json:"lastUri,omitempty"`
	NextUri     string               `json:"nextUri,omitempty"`
	PageCount   int                  `json:"pageCount,omitempty"`
	PageNumber  int                  `json:"pageNumber,omitempty"`
	PageSize    int                  `json:"pageSize,omitempty"`
	PreviousUri string               `json:"previousUri,omitempty"`
	SelfUri     string               `json:"selfUri,omitempty"`
	Total       int64                `json:"total,omitempty"`
}

type EmailMediaParticipant struct {
	Address                          string                   `json:"address,omitempty"`
	AlertingTimeoutMs                int                      `json:"alertingTimeoutMs,omitempty"`
	Attributes                       map[string]any           `json:"attributes,omitempty"`
	AutoGenerated                    bool                     `json:"autoGenerated,omitempty"`
	ConnectedTime                    string                   `json:"connectedTime,omitempty"`
	ConversationRoutingData          *ConversationRoutingData `json:"conversationRoutingData,omitempty"`
	Direction                        string                   `json:"direction,omitempty"`
	DisconnectType                   string                   `json:"disconnectType,omitempty"`
	DraftAttachments                 []*Attachment            `json:"draftAttachments,omitempty"`
	EndAcwTime                       string                   `json:"endAcwTime,omitempty"`
	EndTime                          string                   `json:"endTime,omitempty"`
	ErrorInfo                        *ErrorInfo               `json:"errorInfo,omitempty"`
	ExternalContact                  *DomainEntityRef         `json:"externalContact,omitempty"`
	ExternalContactInitialDivisionId string                   `json:"externalContactInitialDivisionId,omitempty"`
	ExternalOrganization             *DomainEntityRef         `json:"externalOrganization,omitempty"`
	FlaggedReason                    string                   `json:"flaggedReason,omitempty"`
	Held                             bool                     `json:"held,omitempty"`
	Id                               string                   `json:"id,omitempty"`
	JourneyContext                   *JourneyContext          `json:"journeyContext,omitempty"`
	MediaRoles                       []string                 `json:"mediaRoles,omitempty"`
	MessageId                        string                   `json:"messageId,omitempty"`
	MessagesSent                     int                      `json:"messagesSent,omitempty"`
	Name                             string                   `json:"name,omitempty"`
	ParkTime                         string                   `json:"parkTime,omitempty"`
	Peer                             string                   `json:"peer,omitempty"`
	Provider                         string                   `json:"provider,omitempty"`
	Purpose                          string                   `json:"purpose,omitempty"`
	Queue                            *DomainEntityRef         `json:"queue,omitempty"`
	ResumeTime                       string                   `json:"resumeTime,omitempty"`
	Script                           *DomainEntityRef         `json:"script,omitempty"`
	Spam                             bool                     `json:"spam,omitempty"`
	StartAcwTime                     string                   `json:"startAcwTime,omitempty"`
	StartAlertingTime                string                   `json:"startAlertingTime,omitempty"`
	StartHoldTime                    string                   `json:"startHoldTime,omitempty"`
	StartTime                        string                   `json:"startTime,omitempty"`
	State                            string                   `json:"state,omitempty"`
	Subject                          string                   `json:"subject,omitempty"`
	Team                             *DomainEntityRef         `json:"team,omitempty"`
	User                             *DomainEntityRef         `json:"user,omitempty"`
	Wrapup                           *Wrapup                  `json:"wrapup,omitempty"`
	WrapupPrompt                     string                   `json:"wrapupPrompt,omitempty"`
	WrapupRequired                   bool                     `json:"wrapupRequired,omitempty"`
	WrapupSkipped                    bool                     `json:"wrapupSkipped,omitempty"`
	WrapupTimeoutMs                  int                      `json:"wrapupTimeoutMs,omitempty"`
}

type EmailMediaSettings struct {
	AlertingTimeoutSeconds       int                  `json:"alertingTimeoutSeconds,omitempty"`
	AllOutboundEmailAddresses    []*QueueEmailAddress `json:"allOutboundEmailAddresses,omitempty"`
	AutoAnswerAlertToneSeconds   float64              `json:"autoAnswerAlertToneSeconds,omitempty"`
	EnableAutoAnswer             bool                 `json:"enableAutoAnswer,omitempty"`
	ManualAnswerAlertToneSeconds float64              `json:"manualAnswerAlertToneSeconds,omitempty"`
	ServiceLevel                 *ServiceLevel        `json:"serviceLevel,omitempty"`
}

type EmailMessage struct {
	Attachments       []*Attachment       `json:"attachments,omitempty"`
	Bcc               []*EmailAddress     `json:"bcc,omitempty"`
	Cc                []*EmailAddress     `json:"cc,omitempty"`
	DraftType         string              `json:"draftType,omitempty"`
	EmailSizeBytes    int                 `json:"emailSizeBytes,omitempty"`
	From              *EmailAddress       `json:"from,omitempty"`
	HistoryIncluded   bool                `json:"historyIncluded,omitempty"`
	HtmlBody          string              `json:"htmlBody,omitempty"`
	Id                string              `json:"id,omitempty"`
	MaxEmailSizeBytes int                 `json:"maxEmailSizeBytes,omitempty"`
	Name              string              `json:"name,omitempty"`
	OverrideHeaders   []*HeaderEntry      `json:"overrideHeaders,omitempty"`
	RecipientWarnings []*RecipientWarning `json:"recipientWarnings,omitempty"`
	ReplyTo           *EmailAddress       `json:"replyTo,omitempty"`
	SelfUri           string              `json:"selfUri,omitempty"`
	State             string              `json:"state,omitempty"`
	Subject           string              `json:"subject,omitempty"`
	TextBody          string              `json:"textBody,omitempty"`
	Time              string              `json:"time,omitempty"`
	To                []*EmailAddress     `json:"to,omitempty"`
}

type EmailMessagePreview struct {
	Attachments       []*Attachment       `json:"attachments,omitempty"`
	Bcc               []*EmailAddress     `json:"bcc,omitempty"`
	Cc                []*EmailAddress     `json:"cc,omitempty"`
	DraftType         string              `json:"draftType,omitempty"`
	EmailSizeBytes    int                 `json:"emailSizeBytes,omitempty"`
	From              *EmailAddress       `json:"from,omitempty"`
	HistoryIncluded   bool                `json:"historyIncluded,omitempty"`
	Id                string              `json:"id,omitempty"`
	MaxEmailSizeBytes int                 `json:"maxEmailSizeBytes,omitempty"`
	Name              string              `json:"name,omitempty"`
	RecipientWarnings []*RecipientWarning `json:"recipientWarnings,omitempty"`
	ReplyTo           *EmailAddress       `json:"replyTo,omitempty"`
	SelfUri           string              `json:"selfUri,omitempty"`
	State             string              `json:"state,omitempty"`
	Subject           string              `json:"subject,omitempty"`
	TextBodyPreview   string              `json:"textBodyPreview,omitempty"`
	Time              string              `json:"time,omitempty"`
	To                []*EmailAddress     `json:"to,omitempty"`
}

type EmailMessagePreviewListing struct {
	Entities    []*EmailMessagePreview `json:"entities,omitempty"`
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

type EmailMessageReply struct {
	Attachments       []*Attachment       `json:"attachments,omitempty"`
	Bcc               []*EmailAddress     `json:"bcc,omitempty"`
	Cc                []*EmailAddress     `json:"cc,omitempty"`
	EmailSizeBytes    int                 `json:"emailSizeBytes,omitempty"`
	From              *EmailAddress       `json:"from,omitempty"`
	HistoryIncluded   bool                `json:"historyIncluded,omitempty"`
	HtmlBody          string              `json:"htmlBody,omitempty"`
	MaxEmailSizeBytes int                 `json:"maxEmailSizeBytes,omitempty"`
	RecipientWarnings []*RecipientWarning `json:"recipientWarnings,omitempty"`
	ReplyTo           *EmailAddress       `json:"replyTo,omitempty"`
	Subject           string              `json:"subject,omitempty"`
	TextBody          string              `json:"textBody,omitempty"`
	Time              string              `json:"time,omitempty"`
	To                []*EmailAddress     `json:"to,omitempty"`
}

type EmailsSettings struct {
	SendingSizeLimit int `json:"sendingSizeLimit,omitempty"`
}

type EmployerInfo struct {
	DateHire     string `json:"dateHire,omitempty"`
	EmployeeId   string `json:"employeeId,omitempty"`
	EmployeeType string `json:"employeeType,omitempty"`
	OfficialName string `json:"officialName,omitempty"`
}

type Empty struct {
}

type EngagementRequest struct {
	Status     string `json:"status,omitempty"`
	Visibility string `json:"visibility,omitempty"`
}

type Entity struct {
	Id string `json:"id,omitempty"`
}

type ErrorBody struct {
	Code              string         `json:"code,omitempty"`
	ContextId         string         `json:"contextId,omitempty"`
	Details           []*Detail      `json:"details,omitempty"`
	EntityId          string         `json:"entityId,omitempty"`
	EntityName        string         `json:"entityName,omitempty"`
	Errors            []*ErrorBody   `json:"errors,omitempty"`
	Limit             *Limit         `json:"limit,omitempty"`
	Message           string         `json:"message,omitempty"`
	MessageParams     map[string]any `json:"messageParams,omitempty"`
	MessageWithParams string         `json:"messageWithParams,omitempty"`
	Status            int            `json:"status,omitempty"`
}

type ErrorInfo struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

type Evaluation struct {
	Agent               *User                                         `json:"agent,omitempty"`
	AgentHasRead        bool                                          `json:"agentHasRead,omitempty"`
	AgentTeam           *Team                                         `json:"agentTeam,omitempty"`
	AiScoring           *AiScoring                                    `json:"aiScoring,omitempty"`
	Answers             *EvaluationScoringSet                         `json:"answers,omitempty"`
	Assigned            bool                                          `json:"assigned,omitempty"`
	AssignedDate        string                                        `json:"assignedDate,omitempty"`
	Assignee            *User                                         `json:"assignee,omitempty"`
	AssigneeApplicable  bool                                          `json:"assigneeApplicable,omitempty"`
	AuthorizedActions   []string                                      `json:"authorizedActions,omitempty"`
	Calibration         *Calibration                                  `json:"calibration,omitempty"`
	ChangedDate         string                                        `json:"changedDate,omitempty"`
	Conversation        *ConversationReference                        `json:"conversation,omitempty"`
	ConversationDate    string                                        `json:"conversationDate,omitempty"`
	ConversationEndDate string                                        `json:"conversationEndDate,omitempty"`
	CreatedDate         string                                        `json:"createdDate,omitempty"`
	DateAssigneeChanged string                                        `json:"dateAssigneeChanged,omitempty"`
	DeclinedReview      bool                                          `json:"declinedReview,omitempty"`
	DisputeCount        int                                           `json:"disputeCount,omitempty"`
	DivisionIds         []string                                      `json:"divisionIds,omitempty"`
	EvaluationContextId string                                        `json:"evaluationContextId,omitempty"`
	EvaluationForm      *EvaluationForm                               `json:"evaluationForm,omitempty"`
	EvaluationSource    *EvaluationSource                             `json:"evaluationSource,omitempty"`
	Evaluator           *User                                         `json:"evaluator,omitempty"`
	HasAssistanceFailed bool                                          `json:"hasAssistanceFailed,omitempty"`
	Id                  string                                        `json:"id,omitempty"`
	IsScoringIndex      bool                                          `json:"isScoringIndex,omitempty"`
	MediaType           []string                                      `json:"mediaType,omitempty"`
	Name                string                                        `json:"name,omitempty"`
	NeverRelease        bool                                          `json:"neverRelease,omitempty"`
	Queue               *Queue                                        `json:"queue,omitempty"`
	Redacted            bool                                          `json:"redacted,omitempty"`
	ReleaseDate         string                                        `json:"releaseDate,omitempty"`
	Rescore             bool                                          `json:"rescore,omitempty"`
	ResourceId          string                                        `json:"resourceId,omitempty"`
	ResourceType        string                                        `json:"resourceType,omitempty"`
	RetractedEvaluation *EvaluationReference                          `json:"retractedEvaluation,omitempty"`
	RevisionCreatedDate string                                        `json:"revisionCreatedDate,omitempty"`
	SelfUri             string                                        `json:"selfUri,omitempty"`
	Status              string                                        `json:"status,omitempty"`
	SubmittedDate       string                                        `json:"submittedDate,omitempty"`
	Version             int                                           `json:"version,omitempty"`
	VersionHistory      *PagelessDomainEntityListingEvaluationVersion `json:"versionHistory,omitempty"`
}

type EvaluationForm struct {
	AiScoring             *AiScoringSettings                 `json:"aiScoring,omitempty"`
	ContextId             string                             `json:"contextId,omitempty"`
	Dialect               string                             `json:"dialect,omitempty"`
	Division              *WritableStarrableDivision         `json:"division,omitempty"`
	EvaluationSettings    *EvaluationSettings                `json:"evaluationSettings,omitempty"`
	Id                    string                             `json:"id,omitempty"`
	LatestVersionFormName string                             `json:"latestVersionFormName,omitempty"`
	ModifiedDate          string                             `json:"modifiedDate,omitempty"`
	Name                  string                             `json:"name,omitempty"`
	Published             bool                               `json:"published,omitempty"`
	PublishedVersions     *DomainEntityListingEvaluationForm `json:"publishedVersions,omitempty"`
	QuestionGroups        []*EvaluationQuestionGroup         `json:"questionGroups,omitempty"`
	Redacted              bool                               `json:"redacted,omitempty"`
	SelfUri               string                             `json:"selfUri,omitempty"`
}

type EvaluationQuestion struct {
	AnswerOptions                 []*AnswerOption       `json:"answerOptions,omitempty"`
	AutomatedScoringFocus         string                `json:"automatedScoringFocus,omitempty"`
	CommentsRequired              bool                  `json:"commentsRequired,omitempty"`
	ContextId                     string                `json:"contextId,omitempty"`
	DefaultAnswer                 *DefaultAnswer        `json:"defaultAnswer,omitempty"`
	HelpText                      string                `json:"helpText,omitempty"`
	Id                            string                `json:"id,omitempty"`
	IsCritical                    bool                  `json:"isCritical,omitempty"`
	IsKill                        bool                  `json:"isKill,omitempty"`
	MultipleSelectOptionQuestions []*EvaluationQuestion `json:"multipleSelectOptionQuestions,omitempty"`
	NaEnabled                     bool                  `json:"naEnabled,omitempty"`
	Text                          string                `json:"text,omitempty"`
	Type                          string                `json:"type,omitempty"`
	VisibilityCondition           *VisibilityCondition  `json:"visibilityCondition,omitempty"`
}

type EvaluationQuestionGroup struct {
	ContextId               string                `json:"contextId,omitempty"`
	DefaultAnswersTo        *DefaultAnswersTo     `json:"defaultAnswersTo,omitempty"`
	DefaultAnswersToHighest bool                  `json:"defaultAnswersToHighest,omitempty"`
	DefaultAnswersToNA      bool                  `json:"defaultAnswersToNA,omitempty"`
	Id                      string                `json:"id,omitempty"`
	ManualWeight            bool                  `json:"manualWeight,omitempty"`
	NaEnabled               bool                  `json:"naEnabled,omitempty"`
	Name                    string                `json:"name,omitempty"`
	Questions               []*EvaluationQuestion `json:"questions,omitempty"`
	Type                    string                `json:"type,omitempty"`
	VisibilityCondition     *VisibilityCondition  `json:"visibilityCondition,omitempty"`
	Weight                  float32               `json:"weight,omitempty"`
}

type EvaluationQuestionGroupScore struct {
	MarkedNA                           bool                       `json:"markedNA,omitempty"`
	MaxTotalCriticalScore              float32                    `json:"maxTotalCriticalScore,omitempty"`
	MaxTotalCriticalScoreUnweighted    float32                    `json:"maxTotalCriticalScoreUnweighted,omitempty"`
	MaxTotalNonCriticalScore           float32                    `json:"maxTotalNonCriticalScore,omitempty"`
	MaxTotalNonCriticalScoreUnweighted float32                    `json:"maxTotalNonCriticalScoreUnweighted,omitempty"`
	MaxTotalScore                      float32                    `json:"maxTotalScore,omitempty"`
	MaxTotalScoreUnweighted            float32                    `json:"maxTotalScoreUnweighted,omitempty"`
	QuestionGroupId                    string                     `json:"questionGroupId,omitempty"`
	QuestionScores                     []*EvaluationQuestionScore `json:"questionScores,omitempty"`
	SystemMarkedNA                     bool                       `json:"systemMarkedNA,omitempty"`
	TotalCriticalScore                 float32                    `json:"totalCriticalScore,omitempty"`
	TotalCriticalScoreUnweighted       float32                    `json:"totalCriticalScoreUnweighted,omitempty"`
	TotalNonCriticalScore              float32                    `json:"totalNonCriticalScore,omitempty"`
	TotalNonCriticalScoreUnweighted    float32                    `json:"totalNonCriticalScoreUnweighted,omitempty"`
	TotalScore                         float32                    `json:"totalScore,omitempty"`
	TotalScoreUnweighted               float32                    `json:"totalScoreUnweighted,omitempty"`
}

type EvaluationQuestionScore struct {
	AiAnswer                           *AiAnswer                  `json:"aiAnswer,omitempty"`
	AnswerId                           string                     `json:"answerId,omitempty"`
	AssistedAnswerId                   string                     `json:"assistedAnswerId,omitempty"`
	Comments                           string                     `json:"comments,omitempty"`
	FailedKillQuestion                 bool                       `json:"failedKillQuestion,omitempty"`
	MarkedNA                           bool                       `json:"markedNA,omitempty"`
	MultipleSelectQuestionOptionScores []*EvaluationQuestionScore `json:"multipleSelectQuestionOptionScores,omitempty"`
	QuestionId                         string                     `json:"questionId,omitempty"`
	Score                              int                        `json:"score,omitempty"`
	SystemMarkedNA                     bool                       `json:"systemMarkedNA,omitempty"`
}

type EvaluationReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type EvaluationScoringSet struct {
	AgentComments            string                          `json:"agentComments,omitempty"`
	AnyFailedKillQuestions   bool                            `json:"anyFailedKillQuestions,omitempty"`
	Comments                 string                          `json:"comments,omitempty"`
	MaxTotalRawCriticalScore float32                         `json:"maxTotalRawCriticalScore,omitempty"`
	MaxTotalRawScore         float32                         `json:"maxTotalRawScore,omitempty"`
	PrivateComments          string                          `json:"privateComments,omitempty"`
	QuestionGroupScores      []*EvaluationQuestionGroupScore `json:"questionGroupScores,omitempty"`
	TotalCriticalScore       float32                         `json:"totalCriticalScore,omitempty"`
	TotalNonCriticalScore    float32                         `json:"totalNonCriticalScore,omitempty"`
	TotalScore               float32                         `json:"totalScore,omitempty"`
	TranscriptTopics         []*TranscriptTopic              `json:"transcriptTopics,omitempty"`
}

type EvaluationSettings struct {
	DisputesAllowedPerEvaluation int                           `json:"disputesAllowedPerEvaluation,omitempty"`
	DisputesAssignees            []*EvaluationSettingsAssignee `json:"disputesAssignees,omitempty"`
	DisputesEnabled              bool                          `json:"disputesEnabled,omitempty"`
	RevisionsEnabled             bool                          `json:"revisionsEnabled,omitempty"`
}

type EvaluationSettingsAssignee struct {
	Type string                 `json:"type,omitempty"`
	User *UserReferenceWithName `json:"user,omitempty"`
}

type EvaluationSource struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	Type    string `json:"type,omitempty"`
}

type EvaluationVersion struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type EventSetting struct {
	Typing *TypingSetting `json:"typing,omitempty"`
}

type ExpansionCriterium struct {
	Threshold float64 `json:"threshold,omitempty"`
	Type      string  `json:"type,omitempty"`
}

type ExternalContact struct {
	Address              *ContactAddress                `json:"address,omitempty"`
	AppleOpaqueIds       []*AppleOpaqueId               `json:"appleOpaqueIds,omitempty"`
	CanonicalContact     *ContactAddressableEntityRef   `json:"canonicalContact,omitempty"`
	CellPhone            *PhoneNumber                   `json:"cellPhone,omitempty"`
	CreateDate           string                         `json:"createDate,omitempty"`
	CustomFields         map[string]any                 `json:"customFields,omitempty"`
	Division             *WritableStarrableDivision     `json:"division,omitempty"`
	ExternalDataSources  []*ExternalDataSource          `json:"externalDataSources,omitempty"`
	ExternalIds          []*ExternalId                  `json:"externalIds,omitempty"`
	ExternalOrganization *ExternalOrganization          `json:"externalOrganization,omitempty"`
	ExternalSystemUrl    string                         `json:"externalSystemUrl,omitempty"`
	FacebookId           *FacebookId                    `json:"facebookId,omitempty"`
	FirstName            string                         `json:"firstName,omitempty"`
	HomePhone            *PhoneNumber                   `json:"homePhone,omitempty"`
	Id                   string                         `json:"id,omitempty"`
	Identifiers          []*ContactIdentifier           `json:"identifiers,omitempty"`
	InstagramId          *InstagramId                   `json:"instagramId,omitempty"`
	LastName             string                         `json:"lastName,omitempty"`
	LineId               *LineId                        `json:"lineId,omitempty"`
	MergeOperation       *MergeOperation                `json:"mergeOperation,omitempty"`
	MergeSet             []*ContactAddressableEntityRef `json:"mergeSet,omitempty"`
	MergedFrom           []*ContactAddressableEntityRef `json:"mergedFrom,omitempty"`
	MergedTo             *ContactAddressableEntityRef   `json:"mergedTo,omitempty"`
	MiddleName           string                         `json:"middleName,omitempty"`
	ModifyDate           string                         `json:"modifyDate,omitempty"`
	OtherEmail           string                         `json:"otherEmail,omitempty"`
	OtherPhone           *PhoneNumber                   `json:"otherPhone,omitempty"`
	PersonalEmail        string                         `json:"personalEmail,omitempty"`
	Salutation           string                         `json:"salutation,omitempty"`
	Schema               *DataSchema                    `json:"schema,omitempty"`
	SelfUri              string                         `json:"selfUri,omitempty"`
	SurveyOptOut         bool                           `json:"surveyOptOut,omitempty"`
	Title                string                         `json:"title,omitempty"`
	TwitterId            *TwitterId                     `json:"twitterId,omitempty"`
	Type                 string                         `json:"type,omitempty"`
	WhatsAppId           *WhatsAppId                    `json:"whatsAppId,omitempty"`
	WorkEmail            string                         `json:"workEmail,omitempty"`
	WorkPhone            *PhoneNumber                   `json:"workPhone,omitempty"`
}

type ExternalDataSource struct {
	Platform string `json:"platform,omitempty"`
	Url      string `json:"url,omitempty"`
}

type ExternalId struct {
	ExternalSource *ExternalSource `json:"externalSource,omitempty"`
	Value          string          `json:"value,omitempty"`
}

type ExternalOrganization struct {
	Address             *ContactAddress                   `json:"address,omitempty"`
	CompanyType         string                            `json:"companyType,omitempty"`
	CreateDate          string                            `json:"createDate,omitempty"`
	CustomFields        map[string]any                    `json:"customFields,omitempty"`
	Division            *WritableStarrableDivision        `json:"division,omitempty"`
	EmployeeCount       int64                             `json:"employeeCount,omitempty"`
	ExternalDataSources []*ExternalDataSource             `json:"externalDataSources,omitempty"`
	ExternalIds         []*ExternalId                     `json:"externalIds,omitempty"`
	ExternalSystemUrl   string                            `json:"externalSystemUrl,omitempty"`
	FaxNumber           *PhoneNumber                      `json:"faxNumber,omitempty"`
	Id                  string                            `json:"id,omitempty"`
	Identifiers         []*ExternalOrganizationIdentifier `json:"identifiers,omitempty"`
	Industry            string                            `json:"industry,omitempty"`
	ModifyDate          string                            `json:"modifyDate,omitempty"`
	Name                string                            `json:"name,omitempty"`
	PhoneNumber         *PhoneNumber                      `json:"phoneNumber,omitempty"`
	Revenue             int64                             `json:"revenue,omitempty"`
	Schema              *DataSchema                       `json:"schema,omitempty"`
	SelfUri             string                            `json:"selfUri,omitempty"`
	Tags                []string                          `json:"tags,omitempty"`
	Tickers             []*Ticker                         `json:"tickers,omitempty"`
	Trustor             *Trustor                          `json:"trustor,omitempty"`
	TwitterId           *TwitterId                        `json:"twitterId,omitempty"`
	Websites            []string                          `json:"websites,omitempty"`
}

type ExternalOrganizationIdentifier struct {
	DateCreated    string                     `json:"dateCreated,omitempty"`
	Division       *WritableStarrableDivision `json:"division,omitempty"`
	ExternalSource *ExternalSource            `json:"externalSource,omitempty"`
	Type           string                     `json:"type,omitempty"`
	Value          string                     `json:"value,omitempty"`
}

type ExternalSource struct {
	Active            bool               `json:"active,omitempty"`
	Id                string             `json:"id,omitempty"`
	LinkConfiguration *LinkConfiguration `json:"linkConfiguration,omitempty"`
	Name              string             `json:"name,omitempty"`
	SelfUri           string             `json:"selfUri,omitempty"`
}

type FacebookAppCredentials struct {
	ConfigurationId string `json:"configurationId,omitempty"`
	Id              string `json:"id,omitempty"`
}

type FacebookId struct {
	DisplayName string              `json:"displayName,omitempty"`
	Ids         []*FacebookScopedId `json:"ids,omitempty"`
}

type FacebookIdentityResolutionConfig struct {
	Division          *WritableStarrableDivision `json:"division,omitempty"`
	ResolveIdentities bool                       `json:"resolveIdentities,omitempty"`
	SelfUri           string                     `json:"selfUri,omitempty"`
}

type FacebookIntegration struct {
	AppId               string                     `json:"appId,omitempty"`
	CreateError         *ErrorBody                 `json:"createError,omitempty"`
	CreateStatus        string                     `json:"createStatus,omitempty"`
	CreatedBy           *DomainEntityRef           `json:"createdBy,omitempty"`
	DateCreated         string                     `json:"dateCreated,omitempty"`
	DateModified        string                     `json:"dateModified,omitempty"`
	Id                  string                     `json:"id,omitempty"`
	MessagingSetting    *MessagingSettingReference `json:"messagingSetting,omitempty"`
	ModifiedBy          *DomainEntityRef           `json:"modifiedBy,omitempty"`
	Name                string                     `json:"name,omitempty"`
	PageId              string                     `json:"pageId,omitempty"`
	PageName            string                     `json:"pageName,omitempty"`
	PageProfileImageUrl string                     `json:"pageProfileImageUrl,omitempty"`
	Recipient           *DomainEntityRef           `json:"recipient,omitempty"`
	SelfUri             string                     `json:"selfUri,omitempty"`
	Status              string                     `json:"status,omitempty"`
	SupportedContent    *SupportedContentReference `json:"supportedContent,omitempty"`
	Version             int                        `json:"version,omitempty"`
}

type FacebookIntegrationEntityListing struct {
	Entities    []*FacebookIntegration `json:"entities,omitempty"`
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

type FacebookIntegrationRequest struct {
	AppId            string                            `json:"appId,omitempty"`
	AppSecret        string                            `json:"appSecret,omitempty"`
	Id               string                            `json:"id,omitempty"`
	MessagingSetting *MessagingSettingRequestReference `json:"messagingSetting,omitempty"`
	Name             string                            `json:"name,omitempty"`
	PageAccessToken  string                            `json:"pageAccessToken,omitempty"`
	PageId           string                            `json:"pageId,omitempty"`
	SelfUri          string                            `json:"selfUri,omitempty"`
	SupportedContent *SupportedContentReference        `json:"supportedContent,omitempty"`
	UserAccessToken  string                            `json:"userAccessToken,omitempty"`
}

type FacebookIntegrationUpdateRequest struct {
	Id               string                            `json:"id,omitempty"`
	MessagingSetting *MessagingSettingRequestReference `json:"messagingSetting,omitempty"`
	Name             string                            `json:"name,omitempty"`
	PageAccessToken  string                            `json:"pageAccessToken,omitempty"`
	SelfUri          string                            `json:"selfUri,omitempty"`
	SupportedContent *SupportedContentReference        `json:"supportedContent,omitempty"`
	UserAccessToken  string                            `json:"userAccessToken,omitempty"`
}

type FacebookPermission struct {
	Name string `json:"name,omitempty"`
	Type string `json:"type,omitempty"`
}

type FacebookPermissionEntityListing struct {
	Entities []*FacebookPermission `json:"entities,omitempty"`
}

type FacebookScopedId struct {
	ScopedId string `json:"scopedId,omitempty"`
}

type Faq struct {
	Answer              string  `json:"answer,omitempty"`
	Confidence          float32 `json:"confidence,omitempty"`
	DocumentDisplayName string  `json:"documentDisplayName,omitempty"`
	DocumentUrl         string  `json:"documentUrl,omitempty"`
	Question            string  `json:"question,omitempty"`
	SourceUri           string  `json:"sourceUri,omitempty"`
}

type FaxSendRequest struct {
	Addresses             []string    `json:"addresses,omitempty"`
	ContentType           string      `json:"contentType,omitempty"`
	CoverSheet            *CoverSheet `json:"coverSheet,omitempty"`
	DocumentId            string      `json:"documentId,omitempty"`
	Id                    string      `json:"id,omitempty"`
	Name                  string      `json:"name,omitempty"`
	SelfUri               string      `json:"selfUri,omitempty"`
	TimeZoneOffsetMinutes int         `json:"timeZoneOffsetMinutes,omitempty"`
	Workspace             *Workspace  `json:"workspace,omitempty"`
}

type FaxSendResponse struct {
	Headers              map[string]any `json:"headers,omitempty"`
	Id                   string         `json:"id,omitempty"`
	Name                 string         `json:"name,omitempty"`
	SelfUri              string         `json:"selfUri,omitempty"`
	UploadDestinationUri string         `json:"uploadDestinationUri,omitempty"`
	UploadMethodType     string         `json:"uploadMethodType,omitempty"`
}

type FaxStatus struct {
	ActivePage       int64  `json:"activePage,omitempty"`
	BaudRate         int64  `json:"baudRate,omitempty"`
	BytesTransmitted int64  `json:"bytesTransmitted,omitempty"`
	Direction        string `json:"direction,omitempty"`
	ExpectedPages    int64  `json:"expectedPages,omitempty"`
	LineErrors       int64  `json:"lineErrors,omitempty"`
	LinesTransmitted int64  `json:"linesTransmitted,omitempty"`
	PageErrors       int64  `json:"pageErrors,omitempty"`
}

type Feedback struct {
	Relevance    string `json:"relevance,omitempty"`
	SuggestionId string `json:"suggestionId,omitempty"`
	UserProvided bool   `json:"userProvided,omitempty"`
}

type FeedbackAddRequest struct {
	Rating  string `json:"rating,omitempty"`
	Summary string `json:"summary,omitempty"`
}

type FeedbackUpdateRequest struct {
	Rating  string `json:"rating,omitempty"`
	Summary string `json:"summary,omitempty"`
}

type GenerateMeetingIdRequest struct {
	ConferenceId   string `json:"conferenceId,omitempty"`
	Ephemeral      bool   `json:"ephemeral,omitempty"`
	ExpireTimeDays int    `json:"expireTimeDays,omitempty"`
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

type HeaderEntry struct {
	Key   string `json:"key,omitempty"`
	Value string `json:"value,omitempty"`
}

type HistoryHeadersTranslation struct {
	Cc            string `json:"cc,omitempty"`
	ForwardPrefix string `json:"forwardPrefix,omitempty"`
	From          string `json:"from,omitempty"`
	Language      string `json:"language,omitempty"`
	ReplyPrefix   string `json:"replyPrefix,omitempty"`
	Sent          string `json:"sent,omitempty"`
	Subject       string `json:"subject,omitempty"`
	TimeZone      string `json:"timeZone,omitempty"`
	To            string `json:"to,omitempty"`
}

type IdentityResolutionExternalSource struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type Image struct {
	ImageUri   string `json:"imageUri,omitempty"`
	Resolution string `json:"resolution,omitempty"`
}

type InactivityTimeoutSettings struct {
	ActionType     string           `json:"actionType,omitempty"`
	FlowId         *DomainEntityRef `json:"flowId,omitempty"`
	TimeoutSeconds int              `json:"timeoutSeconds,omitempty"`
}

type InboundMessageRequest struct {
	Attributes  map[string]any `json:"attributes,omitempty"`
	FlowId      string         `json:"flowId,omitempty"`
	FromAddress string         `json:"fromAddress,omitempty"`
	FromName    string         `json:"fromName,omitempty"`
	LanguageId  string         `json:"languageId,omitempty"`
	Priority    int            `json:"priority,omitempty"`
	Provider    string         `json:"provider,omitempty"`
	QueueId     string         `json:"queueId,omitempty"`
	SkillIds    []string       `json:"skillIds,omitempty"`
	Subject     string         `json:"subject,omitempty"`
	ToAddress   string         `json:"toAddress,omitempty"`
	ToName      string         `json:"toName,omitempty"`
}

type InboundOnlySetting struct {
	Inbound string `json:"inbound,omitempty"`
}

type InboundRoute struct {
	AllowMultipleActions bool               `json:"allowMultipleActions,omitempty"`
	AutoBcc              []*EmailAddress    `json:"autoBcc,omitempty"`
	Flow                 *DomainEntityRef   `json:"flow,omitempty"`
	FromEmail            string             `json:"fromEmail,omitempty"`
	FromName             string             `json:"fromName,omitempty"`
	HistoryInclusion     string             `json:"historyInclusion,omitempty"`
	Id                   string             `json:"id,omitempty"`
	Language             *DomainEntityRef   `json:"language,omitempty"`
	MailboxFolders       []string           `json:"mailboxFolders,omitempty"`
	Name                 string             `json:"name,omitempty"`
	Pattern              string             `json:"pattern,omitempty"`
	Priority             int                `json:"priority,omitempty"`
	Queue                *DomainEntityRef   `json:"queue,omitempty"`
	ReplyEmailAddress    *QueueEmailAddress `json:"replyEmailAddress,omitempty"`
	SelfUri              string             `json:"selfUri,omitempty"`
	Signature            *Signature         `json:"signature,omitempty"`
	Skills               []*DomainEntityRef `json:"skills,omitempty"`
	SpamFlow             *DomainEntityRef   `json:"spamFlow,omitempty"`
	Status               string             `json:"status,omitempty"`
}

type InstagramId struct {
	DisplayName string               `json:"displayName,omitempty"`
	Handle      string               `json:"handle,omitempty"`
	Ids         []*InstagramScopedId `json:"ids,omitempty"`
}

type InstagramIdentityResolutionConfig struct {
	Division          *WritableStarrableDivision `json:"division,omitempty"`
	ResolveIdentities bool                       `json:"resolveIdentities,omitempty"`
	SelfUri           string                     `json:"selfUri,omitempty"`
}

type InstagramIntegration struct {
	AppId                    string                     `json:"appId,omitempty"`
	CreateError              *ErrorBody                 `json:"createError,omitempty"`
	CreateStatus             string                     `json:"createStatus,omitempty"`
	CreatedBy                *DomainEntityRef           `json:"createdBy,omitempty"`
	DateCreated              string                     `json:"dateCreated,omitempty"`
	DateModified             string                     `json:"dateModified,omitempty"`
	Id                       string                     `json:"id,omitempty"`
	InstagramId              string                     `json:"instagramId,omitempty"`
	InstagramName            string                     `json:"instagramName,omitempty"`
	InstagramProfileImageUrl string                     `json:"instagramProfileImageUrl,omitempty"`
	InstagramUsername        string                     `json:"instagramUsername,omitempty"`
	MessagingSetting         *MessagingSettingReference `json:"messagingSetting,omitempty"`
	ModifiedBy               *DomainEntityRef           `json:"modifiedBy,omitempty"`
	Name                     string                     `json:"name,omitempty"`
	PageId                   string                     `json:"pageId,omitempty"`
	Recipient                *DomainEntityRef           `json:"recipient,omitempty"`
	SelfUri                  string                     `json:"selfUri,omitempty"`
	Status                   string                     `json:"status,omitempty"`
	SupportedContent         *SupportedContentReference `json:"supportedContent,omitempty"`
	Version                  int                        `json:"version,omitempty"`
}

type InstagramIntegrationEntityListing struct {
	Entities    []*InstagramIntegration `json:"entities,omitempty"`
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

type InstagramIntegrationRequest struct {
	AppId            string                            `json:"appId,omitempty"`
	AppSecret        string                            `json:"appSecret,omitempty"`
	Id               string                            `json:"id,omitempty"`
	MessagingSetting *MessagingSettingRequestReference `json:"messagingSetting,omitempty"`
	Name             string                            `json:"name,omitempty"`
	PageAccessToken  string                            `json:"pageAccessToken,omitempty"`
	PageId           string                            `json:"pageId,omitempty"`
	SelfUri          string                            `json:"selfUri,omitempty"`
	SupportedContent *SupportedContentReference        `json:"supportedContent,omitempty"`
	UserAccessToken  string                            `json:"userAccessToken,omitempty"`
}

type InstagramIntegrationUpdateRequest struct {
	Id               string                            `json:"id,omitempty"`
	MessagingSetting *MessagingSettingRequestReference `json:"messagingSetting,omitempty"`
	Name             string                            `json:"name,omitempty"`
	PageAccessToken  string                            `json:"pageAccessToken,omitempty"`
	SelfUri          string                            `json:"selfUri,omitempty"`
	SupportedContent *SupportedContentReference        `json:"supportedContent,omitempty"`
	UserAccessToken  string                            `json:"userAccessToken,omitempty"`
}

type InstagramScopedId struct {
	ScopedId string `json:"scopedId,omitempty"`
}

type InternalMessage struct {
	ConnectedTime     string                    `json:"connectedTime,omitempty"`
	DisconnectType    string                    `json:"disconnectType,omitempty"`
	DisconnectedTime  string                    `json:"disconnectedTime,omitempty"`
	FromAddress       *Address                  `json:"fromAddress,omitempty"`
	Id                string                    `json:"id,omitempty"`
	InitialState      string                    `json:"initialState,omitempty"`
	Messages          []*InternalMessageDetails `json:"messages,omitempty"`
	PeerId            string                    `json:"peerId,omitempty"`
	Provider          string                    `json:"provider,omitempty"`
	Segments          []*Segment                `json:"segments,omitempty"`
	SourceUserId      string                    `json:"sourceUserId,omitempty"`
	StartAlertingTime string                    `json:"startAlertingTime,omitempty"`
	State             string                    `json:"state,omitempty"`
	TargetUserId      string                    `json:"targetUserId,omitempty"`
	ToAddress         *Address                  `json:"toAddress,omitempty"`
}

type InternalMessageConversation struct {
	Divisions          []*ConversationDivisionMembership  `json:"divisions,omitempty"`
	Id                 string                             `json:"id,omitempty"`
	InactivityTimeout  string                             `json:"inactivityTimeout,omitempty"`
	Name               string                             `json:"name,omitempty"`
	OtherMediaUris     []string                           `json:"otherMediaUris,omitempty"`
	Participants       []*InternalMessageMediaParticipant `json:"participants,omitempty"`
	RecentTransfers    []*TransferResponse                `json:"recentTransfers,omitempty"`
	SelfUri            string                             `json:"selfUri,omitempty"`
	UtilizationLabelId string                             `json:"utilizationLabelId,omitempty"`
}

type InternalMessageConversationEntityListing struct {
	Entities    []*InternalMessageConversation `json:"entities,omitempty"`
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

type InternalMessageData struct {
	CommunicationId   string                         `json:"communicationId,omitempty"`
	Conversation      *AddressableEntityRef          `json:"conversation,omitempty"`
	Id                string                         `json:"id,omitempty"`
	Name              string                         `json:"name,omitempty"`
	NormalizedMessage *ConversationNormalizedMessage `json:"normalizedMessage,omitempty"`
	Recipient         *UserReference                 `json:"recipient,omitempty"`
	SelfUri           string                         `json:"selfUri,omitempty"`
	Sender            *UserReference                 `json:"sender,omitempty"`
	Timestamp         string                         `json:"timestamp,omitempty"`
}

type InternalMessageDataEntityListing struct {
	Entities    []*InternalMessageData `json:"entities,omitempty"`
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

type InternalMessageDetails struct {
	MessageId   string `json:"messageId,omitempty"`
	MessageTime string `json:"messageTime,omitempty"`
}

type InternalMessageMediaParticipant struct {
	Address                          string                    `json:"address,omitempty"`
	AlertingTimeoutMs                int                       `json:"alertingTimeoutMs,omitempty"`
	Attributes                       map[string]any            `json:"attributes,omitempty"`
	ConnectedTime                    string                    `json:"connectedTime,omitempty"`
	ConversationRoutingData          *ConversationRoutingData  `json:"conversationRoutingData,omitempty"`
	Direction                        string                    `json:"direction,omitempty"`
	DisconnectType                   string                    `json:"disconnectType,omitempty"`
	EndAcwTime                       string                    `json:"endAcwTime,omitempty"`
	EndTime                          string                    `json:"endTime,omitempty"`
	ErrorInfo                        *ErrorInfo                `json:"errorInfo,omitempty"`
	ExternalContact                  *DomainEntityRef          `json:"externalContact,omitempty"`
	ExternalContactInitialDivisionId string                    `json:"externalContactInitialDivisionId,omitempty"`
	ExternalOrganization             *DomainEntityRef          `json:"externalOrganization,omitempty"`
	FlaggedReason                    string                    `json:"flaggedReason,omitempty"`
	FromAddress                      *Address                  `json:"fromAddress,omitempty"`
	Held                             bool                      `json:"held,omitempty"`
	Id                               string                    `json:"id,omitempty"`
	InternalMessageId                string                    `json:"internalMessageId,omitempty"`
	JourneyContext                   *JourneyContext           `json:"journeyContext,omitempty"`
	MediaRoles                       []string                  `json:"mediaRoles,omitempty"`
	Messages                         []*InternalMessageDetails `json:"messages,omitempty"`
	Name                             string                    `json:"name,omitempty"`
	ParkTime                         string                    `json:"parkTime,omitempty"`
	Peer                             string                    `json:"peer,omitempty"`
	Provider                         string                    `json:"provider,omitempty"`
	Purpose                          string                    `json:"purpose,omitempty"`
	Queue                            *DomainEntityRef          `json:"queue,omitempty"`
	ResumeTime                       string                    `json:"resumeTime,omitempty"`
	Script                           *DomainEntityRef          `json:"script,omitempty"`
	SourceUser                       *AddressableEntityRef     `json:"sourceUser,omitempty"`
	StartAcwTime                     string                    `json:"startAcwTime,omitempty"`
	StartAlertingTime                string                    `json:"startAlertingTime,omitempty"`
	StartHoldTime                    string                    `json:"startHoldTime,omitempty"`
	StartTime                        string                    `json:"startTime,omitempty"`
	State                            string                    `json:"state,omitempty"`
	TargetUser                       *AddressableEntityRef     `json:"targetUser,omitempty"`
	Team                             *DomainEntityRef          `json:"team,omitempty"`
	ToAddress                        *Address                  `json:"toAddress,omitempty"`
	User                             *DomainEntityRef          `json:"user,omitempty"`
	Wrapup                           *Wrapup                   `json:"wrapup,omitempty"`
	WrapupPrompt                     string                    `json:"wrapupPrompt,omitempty"`
	WrapupRequired                   bool                      `json:"wrapupRequired,omitempty"`
	WrapupSkipped                    bool                      `json:"wrapupSkipped,omitempty"`
	WrapupTimeoutMs                  int                       `json:"wrapupTimeoutMs,omitempty"`
}

type InternalMessageRequest struct {
	Text string `json:"text,omitempty"`
}

type ItemValidationLimits struct {
	MaxLength *MaxLength `json:"maxLength,omitempty"`
	MinLength *MinLength `json:"minLength,omitempty"`
}

type Items struct {
	Pattern string `json:"pattern,omitempty"`
	Type    string `json:"type,omitempty"`
}

type JourneyAction struct {
	ActionMap *JourneyActionMap `json:"actionMap,omitempty"`
	Id        string            `json:"id,omitempty"`
}

type JourneyActionMap struct {
	Id      string `json:"id,omitempty"`
	Version int    `json:"version,omitempty"`
}

type JourneyContext struct {
	Customer         *JourneyCustomer        `json:"customer,omitempty"`
	CustomerSession  *JourneyCustomerSession `json:"customerSession,omitempty"`
	TriggeringAction *JourneyAction          `json:"triggeringAction,omitempty"`
}

type JourneyCustomer struct {
	Id     string `json:"id,omitempty"`
	IdType string `json:"idType,omitempty"`
}

type JourneyCustomerSession struct {
	Id   string `json:"id,omitempty"`
	Type string `json:"type,omitempty"`
}

type JsonCursorSearchResponse struct {
	Aggregations *ArrayNode `json:"aggregations,omitempty"`
	Cursor       string     `json:"cursor,omitempty"`
	Results      *ArrayNode `json:"results,omitempty"`
	Types        []string   `json:"types,omitempty"`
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

type JsonSearchResponse struct {
	Aggregations *ArrayNode `json:"aggregations,omitempty"`
	PageCount    int        `json:"pageCount,omitempty"`
	PageNumber   int        `json:"pageNumber,omitempty"`
	PageSize     int        `json:"pageSize,omitempty"`
	Results      *ArrayNode `json:"results,omitempty"`
	Total        int64      `json:"total,omitempty"`
	Types        []string   `json:"types,omitempty"`
}

type Limit struct {
	Key       string `json:"key,omitempty"`
	Namespace string `json:"namespace,omitempty"`
	Value     int64  `json:"value,omitempty"`
}

type LineId struct {
	DisplayName string        `json:"displayName,omitempty"`
	Ids         []*LineUserId `json:"ids,omitempty"`
}

type LineUserId struct {
	UserId string `json:"userId,omitempty"`
}

type LinkConfiguration struct {
	UriTemplate string `json:"uriTemplate,omitempty"`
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

type MandatoryPostCallActionInput struct {
	Destination    string `json:"destination,omitempty"`
	InvocationData string `json:"invocationData,omitempty"`
}

type MaxLength struct {
	Max int64 `json:"max,omitempty"`
	Min int64 `json:"min,omitempty"`
}

type MaxParticipants struct {
	MaxParticipants int `json:"maxParticipants,omitempty"`
}

type MediaParticipantRequest struct {
	Confined      bool         `json:"confined,omitempty"`
	Held          bool         `json:"held,omitempty"`
	Muted         bool         `json:"muted,omitempty"`
	Recording     bool         `json:"recording,omitempty"`
	ResumeTime    string       `json:"resumeTime,omitempty"`
	State         string       `json:"state,omitempty"`
	Wrapup        *WrapupInput `json:"wrapup,omitempty"`
	WrapupSkipped bool         `json:"wrapupSkipped,omitempty"`
}

type MediaSettings struct {
	AlertingTimeoutSeconds       int           `json:"alertingTimeoutSeconds,omitempty"`
	AutoAnswerAlertToneSeconds   float64       `json:"autoAnswerAlertToneSeconds,omitempty"`
	EnableAutoAnswer             bool          `json:"enableAutoAnswer,omitempty"`
	ManualAnswerAlertToneSeconds float64       `json:"manualAnswerAlertToneSeconds,omitempty"`
	ServiceLevel                 *ServiceLevel `json:"serviceLevel,omitempty"`
}

type MediaSummary struct {
	ContactCenter *MediaSummaryDetail `json:"contactCenter,omitempty"`
	Enterprise    *MediaSummaryDetail `json:"enterprise,omitempty"`
}

type MediaSummaryDetail struct {
	Active int `json:"active,omitempty"`
	Acw    int `json:"acw,omitempty"`
}

type MediaType struct {
	Type string `json:"type,omitempty"`
}

type MediaTypeAccess struct {
	Inbound  []*MediaType `json:"inbound,omitempty"`
	Outbound []*MediaType `json:"outbound,omitempty"`
}

type MediaTypes struct {
	Allow *MediaTypeAccess `json:"allow,omitempty"`
}

type MeetingIdRecord struct {
	ConferenceId string `json:"conferenceId,omitempty"`
	DateExpired  string `json:"dateExpired,omitempty"`
	Ephemeral    bool   `json:"ephemeral,omitempty"`
	Id           string `json:"id,omitempty"`
	SelfUri      string `json:"selfUri,omitempty"`
}

type MemberGroup struct {
	Division    *WritableDivision `json:"division,omitempty"`
	Id          string            `json:"id,omitempty"`
	MemberCount int               `json:"memberCount,omitempty"`
	Name        string            `json:"name,omitempty"`
	SelfUri     string            `json:"selfUri,omitempty"`
	Type        string            `json:"type,omitempty"`
}

type MergeOperation struct {
	ResultingContact *AddressableEntityRef `json:"resultingContact,omitempty"`
	SourceContact    *AddressableEntityRef `json:"sourceContact,omitempty"`
	TargetContact    *AddressableEntityRef `json:"targetContact,omitempty"`
}

type Message struct {
	AfterCallWork         *AfterCallWork                  `json:"afterCallWork,omitempty"`
	AfterCallWorkRequired bool                            `json:"afterCallWorkRequired,omitempty"`
	AgentAssistantId      string                          `json:"agentAssistantId,omitempty"`
	Authenticated         bool                            `json:"authenticated,omitempty"`
	ByoSmsIntegrationId   string                          `json:"byoSmsIntegrationId,omitempty"`
	ConnectedTime         string                          `json:"connectedTime,omitempty"`
	Direction             string                          `json:"direction,omitempty"`
	DisconnectType        string                          `json:"disconnectType,omitempty"`
	DisconnectedTime      string                          `json:"disconnectedTime,omitempty"`
	EngagementSource      string                          `json:"engagementSource,omitempty"`
	ErrorInfo             *ErrorBody                      `json:"errorInfo,omitempty"`
	FromAddress           *Address                        `json:"fromAddress,omitempty"`
	Held                  bool                            `json:"held,omitempty"`
	Id                    string                          `json:"id,omitempty"`
	InitialState          string                          `json:"initialState,omitempty"`
	JourneyContext        *JourneyContext                 `json:"journeyContext,omitempty"`
	Messages              []*MessageDetails               `json:"messages,omitempty"`
	ParkTime              string                          `json:"parkTime,omitempty"`
	PeerId                string                          `json:"peerId,omitempty"`
	Provider              string                          `json:"provider,omitempty"`
	QueueMediaSettings    *ConversationQueueMediaSettings `json:"queueMediaSettings,omitempty"`
	RecipientCountry      string                          `json:"recipientCountry,omitempty"`
	RecipientType         string                          `json:"recipientType,omitempty"`
	RecordingId           string                          `json:"recordingId,omitempty"`
	ResumeTime            string                          `json:"resumeTime,omitempty"`
	ScriptId              string                          `json:"scriptId,omitempty"`
	Segments              []*Segment                      `json:"segments,omitempty"`
	StartAlertingTime     string                          `json:"startAlertingTime,omitempty"`
	StartHoldTime         string                          `json:"startHoldTime,omitempty"`
	State                 string                          `json:"state,omitempty"`
	ToAddress             *Address                        `json:"toAddress,omitempty"`
	Type                  string                          `json:"type,omitempty"`
	Wrapup                *Wrapup                         `json:"wrapup,omitempty"`
}

type MessageConversation struct {
	Divisions          []*ConversationDivisionMembership `json:"divisions,omitempty"`
	Id                 string                            `json:"id,omitempty"`
	InactivityTimeout  string                            `json:"inactivityTimeout,omitempty"`
	Name               string                            `json:"name,omitempty"`
	OtherMediaUris     []string                          `json:"otherMediaUris,omitempty"`
	Participants       []*MessageMediaParticipant        `json:"participants,omitempty"`
	RecentTransfers    []*TransferResponse               `json:"recentTransfers,omitempty"`
	SelfUri            string                            `json:"selfUri,omitempty"`
	UtilizationLabelId string                            `json:"utilizationLabelId,omitempty"`
}

type MessageConversationEntityListing struct {
	Entities    []*MessageConversation `json:"entities,omitempty"`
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

type MessageData struct {
	ConversationId     string                           `json:"conversationId,omitempty"`
	CreatedBy          *User                            `json:"createdBy,omitempty"`
	Direction          string                           `json:"direction,omitempty"`
	FromAddress        string                           `json:"fromAddress,omitempty"`
	Id                 string                           `json:"id,omitempty"`
	MessengerType      string                           `json:"messengerType,omitempty"`
	Name               string                           `json:"name,omitempty"`
	NormalizedMessage  *ConversationNormalizedMessage   `json:"normalizedMessage,omitempty"`
	NormalizedReceipts []*ConversationNormalizedMessage `json:"normalizedReceipts,omitempty"`
	ProviderMessageId  string                           `json:"providerMessageId,omitempty"`
	SelfUri            string                           `json:"selfUri,omitempty"`
	Status             string                           `json:"status,omitempty"`
	Timestamp          string                           `json:"timestamp,omitempty"`
	ToAddress          string                           `json:"toAddress,omitempty"`
}

type MessageDetails struct {
	ErrorInfo           *ErrorBody                   `json:"errorInfo,omitempty"`
	Media               []*MessageMedia              `json:"media,omitempty"`
	MessageId           string                       `json:"messageId,omitempty"`
	MessageMetadata     *ConversationMessageMetadata `json:"messageMetadata,omitempty"`
	MessageSegmentCount int                          `json:"messageSegmentCount,omitempty"`
	MessageStatus       string                       `json:"messageStatus,omitempty"`
	MessageTime         string                       `json:"messageTime,omitempty"`
	MessageURI          string                       `json:"messageURI,omitempty"`
	SocialVisibility    string                       `json:"socialVisibility,omitempty"`
	Stickers            []*MessageSticker            `json:"stickers,omitempty"`
}

type MessageMedia struct {
	ContentLengthBytes int    `json:"contentLengthBytes,omitempty"`
	Id                 string `json:"id,omitempty"`
	MediaType          string `json:"mediaType,omitempty"`
	Name               string `json:"name,omitempty"`
	Url                string `json:"url,omitempty"`
}

type MessageMediaData struct {
	CommunicationId    string `json:"communicationId,omitempty"`
	ContentLengthBytes int    `json:"contentLengthBytes,omitempty"`
	ConversationId     string `json:"conversationId,omitempty"`
	Id                 string `json:"id,omitempty"`
	MediaType          string `json:"mediaType,omitempty"`
	Name               string `json:"name,omitempty"`
	SelfUri            string `json:"selfUri,omitempty"`
	Status             string `json:"status,omitempty"`
	UploadUrl          string `json:"uploadUrl,omitempty"`
	Url                string `json:"url,omitempty"`
}

type MessageMediaListing struct {
	Entities    []*MessageMediaData `json:"entities,omitempty"`
	FirstUri    string              `json:"firstUri,omitempty"`
	LastUri     string              `json:"lastUri,omitempty"`
	NextUri     string              `json:"nextUri,omitempty"`
	PageCount   int                 `json:"pageCount,omitempty"`
	PageNumber  int                 `json:"pageNumber,omitempty"`
	PageSize    int                 `json:"pageSize,omitempty"`
	PreviousUri string              `json:"previousUri,omitempty"`
	SelfUri     string              `json:"selfUri,omitempty"`
	Total       int64               `json:"total,omitempty"`
}

type MessageMediaParticipant struct {
	Address                          string                   `json:"address,omitempty"`
	AlertingTimeoutMs                int                      `json:"alertingTimeoutMs,omitempty"`
	Attributes                       map[string]any           `json:"attributes,omitempty"`
	Authenticated                    bool                     `json:"authenticated,omitempty"`
	ConnectedTime                    string                   `json:"connectedTime,omitempty"`
	ConversationRoutingData          *ConversationRoutingData `json:"conversationRoutingData,omitempty"`
	Direction                        string                   `json:"direction,omitempty"`
	DisconnectType                   string                   `json:"disconnectType,omitempty"`
	EndAcwTime                       string                   `json:"endAcwTime,omitempty"`
	EndTime                          string                   `json:"endTime,omitempty"`
	ErrorInfo                        *ErrorInfo               `json:"errorInfo,omitempty"`
	ExternalContact                  *DomainEntityRef         `json:"externalContact,omitempty"`
	ExternalContactInitialDivisionId string                   `json:"externalContactInitialDivisionId,omitempty"`
	ExternalOrganization             *DomainEntityRef         `json:"externalOrganization,omitempty"`
	FlaggedReason                    string                   `json:"flaggedReason,omitempty"`
	FromAddress                      *Address                 `json:"fromAddress,omitempty"`
	Held                             bool                     `json:"held,omitempty"`
	Id                               string                   `json:"id,omitempty"`
	JourneyContext                   *JourneyContext          `json:"journeyContext,omitempty"`
	MediaRoles                       []string                 `json:"mediaRoles,omitempty"`
	Messages                         []*MessageDetails        `json:"messages,omitempty"`
	MonitoredParticipant             *AddressableEntityRef    `json:"monitoredParticipant,omitempty"`
	MonitoredParticipantId           string                   `json:"monitoredParticipantId,omitempty"`
	Name                             string                   `json:"name,omitempty"`
	ParkTime                         string                   `json:"parkTime,omitempty"`
	Peer                             string                   `json:"peer,omitempty"`
	Provider                         string                   `json:"provider,omitempty"`
	Purpose                          string                   `json:"purpose,omitempty"`
	Queue                            *DomainEntityRef         `json:"queue,omitempty"`
	RecipientCountry                 string                   `json:"recipientCountry,omitempty"`
	RecipientType                    string                   `json:"recipientType,omitempty"`
	ResumeTime                       string                   `json:"resumeTime,omitempty"`
	Script                           *DomainEntityRef         `json:"script,omitempty"`
	StartAcwTime                     string                   `json:"startAcwTime,omitempty"`
	StartAlertingTime                string                   `json:"startAlertingTime,omitempty"`
	StartHoldTime                    string                   `json:"startHoldTime,omitempty"`
	StartTime                        string                   `json:"startTime,omitempty"`
	State                            string                   `json:"state,omitempty"`
	Team                             *DomainEntityRef         `json:"team,omitempty"`
	ToAddress                        *Address                 `json:"toAddress,omitempty"`
	Type                             string                   `json:"type,omitempty"`
	User                             *DomainEntityRef         `json:"user,omitempty"`
	Wrapup                           *Wrapup                  `json:"wrapup,omitempty"`
	WrapupPrompt                     string                   `json:"wrapupPrompt,omitempty"`
	WrapupRequired                   bool                     `json:"wrapupRequired,omitempty"`
	WrapupSkipped                    bool                     `json:"wrapupSkipped,omitempty"`
	WrapupTimeoutMs                  int                      `json:"wrapupTimeoutMs,omitempty"`
}

type MessageMediaSettings struct {
	AlertingTimeoutSeconds       int                        `json:"alertingTimeoutSeconds,omitempty"`
	AutoAnswerAlertToneSeconds   float64                    `json:"autoAnswerAlertToneSeconds,omitempty"`
	EnableAutoAnswer             bool                       `json:"enableAutoAnswer,omitempty"`
	EnableInactivityTimeout      bool                       `json:"enableInactivityTimeout,omitempty"`
	InactivityTimeoutSettings    *InactivityTimeoutSettings `json:"inactivityTimeoutSettings,omitempty"`
	ManualAnswerAlertToneSeconds float64                    `json:"manualAnswerAlertToneSeconds,omitempty"`
	ServiceLevel                 *ServiceLevel              `json:"serviceLevel,omitempty"`
	SubTypeSettings              map[string]any             `json:"subTypeSettings,omitempty"`
}

type MessageMediaUploadData struct {
	Id            string         `json:"id,omitempty"`
	Name          string         `json:"name,omitempty"`
	SelfUri       string         `json:"selfUri,omitempty"`
	UploadHeaders map[string]any `json:"uploadHeaders,omitempty"`
	UploadUrl     string         `json:"uploadUrl,omitempty"`
}

type MessageSticker struct {
	Id  string `json:"id,omitempty"`
	Url string `json:"url,omitempty"`
}

type MessageTypingEventRequest struct {
	DateSent string                   `json:"dateSent,omitempty"`
	Typing   *ConversationEventTyping `json:"typing,omitempty"`
}

type MessagingConferResponse struct {
	CommandId           string                `json:"commandId,omitempty"`
	CommunicationId     string                `json:"communicationId,omitempty"`
	Conversation        *AddressableEntityRef `json:"conversation,omitempty"`
	PeerCommunicationId string                `json:"peerCommunicationId,omitempty"`
}

type MessagingConferWithUserRequest struct {
	TargetUserId string `json:"targetUserId,omitempty"`
}

type MessagingConfigListing struct {
	Entities    []*MessagingSetting `json:"entities,omitempty"`
	FirstUri    string              `json:"firstUri,omitempty"`
	LastUri     string              `json:"lastUri,omitempty"`
	NextUri     string              `json:"nextUri,omitempty"`
	PageCount   int                 `json:"pageCount,omitempty"`
	PageNumber  int                 `json:"pageNumber,omitempty"`
	PageSize    int                 `json:"pageSize,omitempty"`
	PreviousUri string              `json:"previousUri,omitempty"`
	SelfUri     string              `json:"selfUri,omitempty"`
	Total       int64               `json:"total,omitempty"`
}

type MessagingIntegration struct {
	CreatedBy         *DomainEntityRef           `json:"createdBy,omitempty"`
	DateCreated       string                     `json:"dateCreated,omitempty"`
	DateModified      string                     `json:"dateModified,omitempty"`
	Id                string                     `json:"id,omitempty"`
	MessagingSetting  *MessagingSettingReference `json:"messagingSetting,omitempty"`
	MessengerType     string                     `json:"messengerType,omitempty"`
	ModifiedBy        *DomainEntityRef           `json:"modifiedBy,omitempty"`
	Name              string                     `json:"name,omitempty"`
	OpenExtensionType string                     `json:"openExtensionType,omitempty"`
	Recipient         *DomainEntityRef           `json:"recipient,omitempty"`
	SelfUri           string                     `json:"selfUri,omitempty"`
	Status            string                     `json:"status,omitempty"`
	SupportedContent  *SupportedContentReference `json:"supportedContent,omitempty"`
	Version           int                        `json:"version,omitempty"`
}

type MessagingIntegrationEntityListing struct {
	Entities    []*MessagingIntegration `json:"entities,omitempty"`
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

type MessagingSetting struct {
	Content      *ContentSetting  `json:"content,omitempty"`
	CreatedBy    *DomainEntityRef `json:"createdBy,omitempty"`
	DateCreated  string           `json:"dateCreated,omitempty"`
	DateModified string           `json:"dateModified,omitempty"`
	Event        *EventSetting    `json:"event,omitempty"`
	Id           string           `json:"id,omitempty"`
	Name         string           `json:"name,omitempty"`
	SelfUri      string           `json:"selfUri,omitempty"`
	UpdatedBy    *DomainEntityRef `json:"updatedBy,omitempty"`
	Version      string           `json:"version,omitempty"`
}

type MessagingSettingDefaultRequest struct {
	SettingId string `json:"settingId,omitempty"`
}

type MessagingSettingPatchRequest struct {
	Content *ContentSetting `json:"content,omitempty"`
	Event   *EventSetting   `json:"event,omitempty"`
	Id      string          `json:"id,omitempty"`
	Name    string          `json:"name,omitempty"`
	SelfUri string          `json:"selfUri,omitempty"`
}

type MessagingSettingReference struct {
	Content      *ContentSetting  `json:"content,omitempty"`
	CreatedBy    *DomainEntityRef `json:"createdBy,omitempty"`
	DateCreated  string           `json:"dateCreated,omitempty"`
	DateModified string           `json:"dateModified,omitempty"`
	Event        *EventSetting    `json:"event,omitempty"`
	Id           string           `json:"id,omitempty"`
	Name         string           `json:"name,omitempty"`
	SelfUri      string           `json:"selfUri,omitempty"`
	UpdatedBy    *DomainEntityRef `json:"updatedBy,omitempty"`
	Version      string           `json:"version,omitempty"`
}

type MessagingSettingRequest struct {
	Content *ContentSetting `json:"content,omitempty"`
	Event   *EventSetting   `json:"event,omitempty"`
	Id      string          `json:"id,omitempty"`
	Name    string          `json:"name,omitempty"`
	SelfUri string          `json:"selfUri,omitempty"`
}

type MessagingSettingRequestReference struct {
	Id string `json:"id,omitempty"`
}

type MinLength struct {
	Max int64 `json:"max,omitempty"`
	Min int64 `json:"min,omitempty"`
}

type OAuthAppleAuthorizationResponse struct {
	Error       *OAuthAppleAuthorizationResponseError `json:"error,omitempty"`
	RedirectUrl string                                `json:"redirectUrl,omitempty"`
}

type OAuthAppleAuthorizationResponseError struct {
	Code    string         `json:"code,omitempty"`
	Details map[string]any `json:"details,omitempty"`
	Message string         `json:"message,omitempty"`
}

type OAuthLastTokenIssued struct {
	DateIssued string `json:"dateIssued,omitempty"`
}

type OnDemandConversationSummaryRequest struct {
	Locale string `json:"locale,omitempty"`
}

type OnDemandSummaryAcceptedResponse struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	Status  string `json:"status,omitempty"`
}

type OpenContentAttachment struct {
	Filename  string                `json:"filename,omitempty"`
	Id        string                `json:"id,omitempty"`
	MediaType string                `json:"mediaType,omitempty"`
	Mime      string                `json:"mime,omitempty"`
	Sha256    string                `json:"sha256,omitempty"`
	Text      string                `json:"text,omitempty"`
	Thumbnail *OpenContentThumbnail `json:"thumbnail,omitempty"`
	Url       string                `json:"url,omitempty"`
}

type OpenContentThumbnail struct {
	ContentSizeBytes int64  `json:"contentSizeBytes,omitempty"`
	Mime             string `json:"mime,omitempty"`
	Sha256           string `json:"sha256,omitempty"`
	Url              string `json:"url,omitempty"`
}

type OpenEvent struct {
	EventType string `json:"eventType,omitempty"`
}

type OpenEventNormalizedMessage struct {
	Channel *OpenMessagingChannel `json:"channel,omitempty"`
	Events  []*OpenMessageEvent   `json:"events,omitempty"`
	Id      string                `json:"id,omitempty"`
	Type    string                `json:"type,omitempty"`
}

type OpenInboundMessageContent struct {
	Attachment *OpenContentAttachment `json:"attachment,omitempty"`
}

type OpenInboundMessageMessagingChannel struct {
	From      *OpenMessagingFromRecipient  `json:"from,omitempty"`
	MessageId string                       `json:"messageId,omitempty"`
	Metadata  *ConversationChannelMetadata `json:"metadata,omitempty"`
	Time      string                       `json:"time,omitempty"`
}

type OpenInboundMessagingChannel struct {
	From *OpenMessagingFromRecipient `json:"from,omitempty"`
	Time string                      `json:"time,omitempty"`
}

type OpenInboundMessagingReceiptChannel struct {
	Time string                    `json:"time,omitempty"`
	To   *OpenMessagingToRecipient `json:"to,omitempty"`
}

type OpenInboundNormalizedEvent struct {
	Channel *OpenInboundMessagingChannel `json:"channel,omitempty"`
	Events  []*OpenEvent                 `json:"events,omitempty"`
}

type OpenInboundNormalizedMessage struct {
	Channel  *OpenInboundMessageMessagingChannel `json:"channel,omitempty"`
	Content  []*OpenInboundMessageContent        `json:"content,omitempty"`
	Metadata map[string]any                      `json:"metadata,omitempty"`
	Text     string                              `json:"text,omitempty"`
}

type OpenInboundNormalizedReceipt struct {
	Channel        *OpenInboundMessagingReceiptChannel `json:"channel,omitempty"`
	Id             string                              `json:"id,omitempty"`
	IsFinalReceipt bool                                `json:"isFinalReceipt,omitempty"`
	Reasons        []*ConversationReason               `json:"reasons,omitempty"`
	Status         string                              `json:"status,omitempty"`
}

type OpenInboundStructuredResponseMessage struct {
	ButtonResponse       *ContentButtonResponse              `json:"buttonResponse,omitempty"`
	Channel              *OpenInboundMessageMessagingChannel `json:"channel,omitempty"`
	OriginatingMessageId string                              `json:"originatingMessageId,omitempty"`
}

type OpenInboundStructuredResponseNormalizedMessageContent struct {
	ButtonResponse *ContentButtonResponse `json:"buttonResponse,omitempty"`
	ContentType    string                 `json:"contentType,omitempty"`
}

type OpenIntegration struct {
	CreateError                                     *ErrorBody                 `json:"createError,omitempty"`
	CreateStatus                                    string                     `json:"createStatus,omitempty"`
	CreatedBy                                       *DomainEntityRef           `json:"createdBy,omitempty"`
	DateCreated                                     string                     `json:"dateCreated,omitempty"`
	DateModified                                    string                     `json:"dateModified,omitempty"`
	Id                                              string                     `json:"id,omitempty"`
	MessagingSetting                                *MessagingSettingReference `json:"messagingSetting,omitempty"`
	ModifiedBy                                      *DomainEntityRef           `json:"modifiedBy,omitempty"`
	Name                                            string                     `json:"name,omitempty"`
	OutboundNotificationWebhookSignatureSecretToken string                     `json:"outboundNotificationWebhookSignatureSecretToken,omitempty"`
	OutboundNotificationWebhookUrl                  string                     `json:"outboundNotificationWebhookUrl,omitempty"`
	Recipient                                       *DomainEntityRef           `json:"recipient,omitempty"`
	SelfUri                                         string                     `json:"selfUri,omitempty"`
	Status                                          string                     `json:"status,omitempty"`
	SupportedContent                                *SupportedContentReference `json:"supportedContent,omitempty"`
	WebhookHeaders                                  map[string]any             `json:"webhookHeaders,omitempty"`
}

type OpenIntegrationEntityListing struct {
	Entities    []*OpenIntegration `json:"entities,omitempty"`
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

type OpenIntegrationRequest struct {
	Id                                              string                            `json:"id,omitempty"`
	MessagingSetting                                *MessagingSettingRequestReference `json:"messagingSetting,omitempty"`
	Name                                            string                            `json:"name,omitempty"`
	OutboundNotificationWebhookSignatureSecretToken string                            `json:"outboundNotificationWebhookSignatureSecretToken,omitempty"`
	OutboundNotificationWebhookUrl                  string                            `json:"outboundNotificationWebhookUrl,omitempty"`
	SelfUri                                         string                            `json:"selfUri,omitempty"`
	SupportedContent                                *SupportedContentReference        `json:"supportedContent,omitempty"`
	WebhookHeaders                                  map[string]any                    `json:"webhookHeaders,omitempty"`
}

type OpenIntegrationUpdateRequest struct {
	Id                                              string                            `json:"id,omitempty"`
	MessagingSetting                                *MessagingSettingRequestReference `json:"messagingSetting,omitempty"`
	Name                                            string                            `json:"name,omitempty"`
	OutboundNotificationWebhookSignatureSecretToken string                            `json:"outboundNotificationWebhookSignatureSecretToken,omitempty"`
	OutboundNotificationWebhookUrl                  string                            `json:"outboundNotificationWebhookUrl,omitempty"`
	SelfUri                                         string                            `json:"selfUri,omitempty"`
	SupportedContent                                *SupportedContentReference        `json:"supportedContent,omitempty"`
	WebhookHeaders                                  map[string]any                    `json:"webhookHeaders,omitempty"`
}

type OpenMessageContent struct {
	Attachment  *ConversationContentAttachment `json:"attachment,omitempty"`
	ContentType string                         `json:"contentType,omitempty"`
}

type OpenMessageEvent struct {
	EventType string                   `json:"eventType,omitempty"`
	Typing    *ConversationEventTyping `json:"typing,omitempty"`
}

type OpenMessageNormalizedMessage struct {
	Channel        *OpenMessagingChannel `json:"channel,omitempty"`
	Content        []*OpenMessageContent `json:"content,omitempty"`
	ConversationId string                `json:"conversationId,omitempty"`
	Id             string                `json:"id,omitempty"`
	Metadata       map[string]any        `json:"metadata,omitempty"`
	Text           string                `json:"text,omitempty"`
	Type           string                `json:"type,omitempty"`
}

type OpenMessagingChannel struct {
	From      *OpenMessagingFromRecipient  `json:"from,omitempty"`
	Id        string                       `json:"id,omitempty"`
	MessageId string                       `json:"messageId,omitempty"`
	Metadata  *ConversationChannelMetadata `json:"metadata,omitempty"`
	Platform  string                       `json:"platform,omitempty"`
	Time      string                       `json:"time,omitempty"`
	To        *OpenMessagingToRecipient    `json:"to,omitempty"`
	Type      string                       `json:"type,omitempty"`
}

type OpenMessagingFromRecipient struct {
	Email     string `json:"email,omitempty"`
	FirstName string `json:"firstName,omitempty"`
	Id        string `json:"id,omitempty"`
	IdType    string `json:"idType,omitempty"`
	Image     string `json:"image,omitempty"`
	LastName  string `json:"lastName,omitempty"`
	Nickname  string `json:"nickname,omitempty"`
}

type OpenMessagingIdentityResolutionConfig struct {
	Division          *WritableStarrableDivision        `json:"division,omitempty"`
	ExternalSource    *IdentityResolutionExternalSource `json:"externalSource,omitempty"`
	ResolveIdentities bool                              `json:"resolveIdentities,omitempty"`
	SelfUri           string                            `json:"selfUri,omitempty"`
}

type OpenMessagingToRecipient struct {
	Email     string `json:"email,omitempty"`
	FirstName string `json:"firstName,omitempty"`
	Id        string `json:"id,omitempty"`
	IdType    string `json:"idType,omitempty"`
	Image     string `json:"image,omitempty"`
	LastName  string `json:"lastName,omitempty"`
	Nickname  string `json:"nickname,omitempty"`
}

type OpenNormalizedMessage struct {
	Channel        *OpenMessagingChannel `json:"channel,omitempty"`
	Content        []*OpenMessageContent `json:"content,omitempty"`
	Direction      string                `json:"direction,omitempty"`
	Id             string                `json:"id,omitempty"`
	IsFinalReceipt bool                  `json:"isFinalReceipt,omitempty"`
	Metadata       map[string]any        `json:"metadata,omitempty"`
	Reasons        []*ConversationReason `json:"reasons,omitempty"`
	Status         string                `json:"status,omitempty"`
	Text           string                `json:"text,omitempty"`
	Type           string                `json:"type,omitempty"`
}

type OpenReceiptNormalizedMessage struct {
	Channel        *OpenMessagingChannel `json:"channel,omitempty"`
	Direction      string                `json:"direction,omitempty"`
	Id             string                `json:"id,omitempty"`
	IsFinalReceipt bool                  `json:"isFinalReceipt,omitempty"`
	Reasons        []*ConversationReason `json:"reasons,omitempty"`
	Status         string                `json:"status,omitempty"`
	Type           string                `json:"type,omitempty"`
}

type OpenStructuredResponseNormalizedMessage struct {
	Channel   *OpenMessagingChannel                                    `json:"channel,omitempty"`
	Content   []*OpenInboundStructuredResponseNormalizedMessageContent `json:"content,omitempty"`
	Direction string                                                   `json:"direction,omitempty"`
	Id        string                                                   `json:"id,omitempty"`
	Metadata  map[string]any                                           `json:"metadata,omitempty"`
	Type      string                                                   `json:"type,omitempty"`
}

type OrgUser struct {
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
	Organization        *Organization            `json:"organization,omitempty"`
	OutOfOffice         *OutOfOffice             `json:"outOfOffice,omitempty"`
	PreferredName       string                   `json:"preferredName,omitempty"`
	Presence            *UserPresence            `json:"presence,omitempty"`
	PrimaryContactInfo  []*Contact               `json:"primaryContactInfo,omitempty"`
	ProfileSkills       []string                 `json:"profileSkills,omitempty"`
	RoutingStatus       *RoutingStatus           `json:"routingStatus,omitempty"`
	Skills              []*UserRoutingSkill      `json:"skills,omitempty"`
	State               string                   `json:"state,omitempty"`
	Station             *UserStations            `json:"station,omitempty"`
	Team                *Team                    `json:"team,omitempty"`
	Title               string                   `json:"title,omitempty"`
	Username            string                   `json:"username,omitempty"`
	Version             int                      `json:"version,omitempty"`
	WorkPlanBidRanks    *WorkPlanBidRanks        `json:"workPlanBidRanks,omitempty"`
}

type Organization struct {
	DefaultCountryCode string         `json:"defaultCountryCode,omitempty"`
	DefaultLanguage    string         `json:"defaultLanguage,omitempty"`
	DefaultSiteId      string         `json:"defaultSiteId,omitempty"`
	Domain             string         `json:"domain,omitempty"`
	Features           map[string]any `json:"features,omitempty"`
	Id                 string         `json:"id,omitempty"`
	Name               string         `json:"name,omitempty"`
	ProductPlatform    string         `json:"productPlatform,omitempty"`
	SelfUri            string         `json:"selfUri,omitempty"`
	State              string         `json:"state,omitempty"`
	SupportURI         string         `json:"supportURI,omitempty"`
	ThirdPartyOrgName  string         `json:"thirdPartyOrgName,omitempty"`
	ThirdPartyURI      string         `json:"thirdPartyURI,omitempty"`
	Version            int            `json:"version,omitempty"`
	VoicemailEnabled   bool           `json:"voicemailEnabled,omitempty"`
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

type PagelessDomainEntityListingEvaluationVersion struct {
	Entities []*EvaluationVersion `json:"entities,omitempty"`
	SelfUri  string               `json:"selfUri,omitempty"`
	Total    int64                `json:"total,omitempty"`
}

type ParkingStateRequest struct {
	ResumeTime string `json:"resumeTime,omitempty"`
	State      string `json:"state,omitempty"`
}

type Participant struct {
	Address                          string                   `json:"address,omitempty"`
	AlertingTimeoutMs                int                      `json:"alertingTimeoutMs,omitempty"`
	Ani                              string                   `json:"ani,omitempty"`
	AniName                          string                   `json:"aniName,omitempty"`
	Attributes                       map[string]any           `json:"attributes,omitempty"`
	BargedParticipantId              string                   `json:"bargedParticipantId,omitempty"`
	Callbacks                        []*Callback              `json:"callbacks,omitempty"`
	Calls                            []*Call                  `json:"calls,omitempty"`
	Chats                            []*ConversationChat      `json:"chats,omitempty"`
	CoachedParticipantId             string                   `json:"coachedParticipantId,omitempty"`
	Cobrowsesessions                 []*Cobrowsesession       `json:"cobrowsesessions,omitempty"`
	ConnectedTime                    string                   `json:"connectedTime,omitempty"`
	ConsultParticipantId             string                   `json:"consultParticipantId,omitempty"`
	ConversationRoutingData          *ConversationRoutingData `json:"conversationRoutingData,omitempty"`
	Dnis                             string                   `json:"dnis,omitempty"`
	Emails                           []*Email                 `json:"emails,omitempty"`
	EndAcwTime                       string                   `json:"endAcwTime,omitempty"`
	EndTime                          string                   `json:"endTime,omitempty"`
	Evaluations                      []*Evaluation            `json:"evaluations,omitempty"`
	ExternalContactId                string                   `json:"externalContactId,omitempty"`
	ExternalContactInitialDivisionId string                   `json:"externalContactInitialDivisionId,omitempty"`
	ExternalOrganizationId           string                   `json:"externalOrganizationId,omitempty"`
	FlaggedReason                    string                   `json:"flaggedReason,omitempty"`
	GroupId                          string                   `json:"groupId,omitempty"`
	Id                               string                   `json:"id,omitempty"`
	InternalMessages                 []*InternalMessage       `json:"internalMessages,omitempty"`
	Locale                           string                   `json:"locale,omitempty"`
	MediaRoles                       []string                 `json:"mediaRoles,omitempty"`
	Messages                         []*Message               `json:"messages,omitempty"`
	MonitoredParticipantId           string                   `json:"monitoredParticipantId,omitempty"`
	Name                             string                   `json:"name,omitempty"`
	ParticipantType                  string                   `json:"participantType,omitempty"`
	Purpose                          string                   `json:"purpose,omitempty"`
	QueueId                          string                   `json:"queueId,omitempty"`
	QueueName                        string                   `json:"queueName,omitempty"`
	ScreenMonitorings                []*ScreenMonitoring      `json:"screenMonitorings,omitempty"`
	ScreenRecordingState             string                   `json:"screenRecordingState,omitempty"`
	Screenshares                     []*Screenshare           `json:"screenshares,omitempty"`
	SocialExpressions                []*SocialExpression      `json:"socialExpressions,omitempty"`
	StartAcwTime                     string                   `json:"startAcwTime,omitempty"`
	StartTime                        string                   `json:"startTime,omitempty"`
	TeamId                           string                   `json:"teamId,omitempty"`
	UserId                           string                   `json:"userId,omitempty"`
	UserUri                          string                   `json:"userUri,omitempty"`
	Videos                           []*Video                 `json:"videos,omitempty"`
	Wrapup                           *Wrapup                  `json:"wrapup,omitempty"`
	WrapupPrompt                     string                   `json:"wrapupPrompt,omitempty"`
	WrapupRequired                   bool                     `json:"wrapupRequired,omitempty"`
	WrapupSkipped                    bool                     `json:"wrapupSkipped,omitempty"`
	WrapupTimeoutMs                  int                      `json:"wrapupTimeoutMs,omitempty"`
}

type ParticipantAttributes struct {
	Attributes map[string]any `json:"attributes,omitempty"`
}

type PatchCallbackRequest struct {
	AgentId                           string   `json:"agentId,omitempty"`
	CallbackNumbers                   []string `json:"callbackNumbers,omitempty"`
	CallbackScheduledTime             string   `json:"callbackScheduledTime,omitempty"`
	ConversationId                    string   `json:"conversationId,omitempty"`
	CountryCode                       string   `json:"countryCode,omitempty"`
	CustomerFirstCallbackDeliveryMode string   `json:"customerFirstCallbackDeliveryMode,omitempty"`
	QueueId                           string   `json:"queueId,omitempty"`
	ValidateCallbackNumbers           bool     `json:"validateCallbackNumbers,omitempty"`
}

type PatchCallbackResponse struct {
	CallbackIdentifiers      []*CallbackIdentifier `json:"callbackIdentifiers,omitempty"`
	Conversation             *DomainEntityRef      `json:"conversation,omitempty"`
	ScheduleEvaluationResult string                `json:"scheduleEvaluationResult,omitempty"`
}

type PatchDraftRequest struct {
	Bcc             []*EmailAddress            `json:"bcc,omitempty"`
	Cc              []*EmailAddress            `json:"cc,omitempty"`
	HistoryIncluded bool                       `json:"historyIncluded,omitempty"`
	OverrideHeaders []*HeaderEntry             `json:"overrideHeaders,omitempty"`
	Subject         string                     `json:"subject,omitempty"`
	To              []*EmailAddress            `json:"to,omitempty"`
	Translation     *HistoryHeadersTranslation `json:"translation,omitempty"`
}

type PhoneColumn struct {
	ColumnName string `json:"columnName,omitempty"`
	Type       string `json:"type,omitempty"`
}

type PhoneNumber struct {
	AcceptsSMS               bool   `json:"acceptsSMS,omitempty"`
	CountryCode              string `json:"countryCode,omitempty"`
	Display                  string `json:"display,omitempty"`
	E164                     string `json:"e164,omitempty"`
	Extension                int64  `json:"extension,omitempty"`
	NormalizationCountryCode string `json:"normalizationCountryCode,omitempty"`
	UserInput                string `json:"userInput,omitempty"`
}

type PhoneNumberColumn struct {
	CallableTimeColumnName string `json:"callableTimeColumnName,omitempty"`
	ColumnName             string `json:"columnName,omitempty"`
	Type                   string `json:"type,omitempty"`
}

type PresenceDefinition struct {
	Id             string `json:"id,omitempty"`
	SelfUri        string `json:"selfUri,omitempty"`
	SystemPresence string `json:"systemPresence,omitempty"`
}

type QuestionGroupSettings struct {
	QuestionGroupContextId string              `json:"questionGroupContextId,omitempty"`
	QuestionSettings       []*QuestionSettings `json:"questionSettings,omitempty"`
}

type QuestionSettings struct {
	QuestionContextId string            `json:"questionContextId,omitempty"`
	Settings          *AiScoringSetting `json:"settings,omitempty"`
}

type Queue struct {
	AcwSettings                  *AcwSettings                `json:"acwSettings,omitempty"`
	AgentOwnedRouting            *AgentOwnedRouting          `json:"agentOwnedRouting,omitempty"`
	AutoAnswerOnly               bool                        `json:"autoAnswerOnly,omitempty"`
	Bullseye                     *Bullseye                   `json:"bullseye,omitempty"`
	CallingPartyName             string                      `json:"callingPartyName,omitempty"`
	CallingPartyNumber           string                      `json:"callingPartyNumber,omitempty"`
	CannedResponseLibraries      *CannedResponseLibraries    `json:"cannedResponseLibraries,omitempty"`
	ConditionalGroupActivation   *ConditionalGroupActivation `json:"conditionalGroupActivation,omitempty"`
	ConditionalGroupRouting      *ConditionalGroupRouting    `json:"conditionalGroupRouting,omitempty"`
	CreatedBy                    string                      `json:"createdBy,omitempty"`
	DateCreated                  string                      `json:"dateCreated,omitempty"`
	DateModified                 string                      `json:"dateModified,omitempty"`
	DefaultMediaLanguage         string                      `json:"defaultMediaLanguage,omitempty"`
	DefaultScripts               map[string]any              `json:"defaultScripts,omitempty"`
	Description                  string                      `json:"description,omitempty"`
	DirectRouting                *DirectRouting              `json:"directRouting,omitempty"`
	Division                     *Division                   `json:"division,omitempty"`
	EmailInQueueFlow             *DomainEntityRef            `json:"emailInQueueFlow,omitempty"`
	EnableAudioMonitoring        bool                        `json:"enableAudioMonitoring,omitempty"`
	EnableManualAssignment       bool                        `json:"enableManualAssignment,omitempty"`
	EnableTranscription          bool                        `json:"enableTranscription,omitempty"`
	Id                           string                      `json:"id,omitempty"`
	JoinedMemberCount            int                         `json:"joinedMemberCount,omitempty"`
	LastAgentRoutingMode         string                      `json:"lastAgentRoutingMode,omitempty"`
	MediaSettings                *QueueMediaSettings         `json:"mediaSettings,omitempty"`
	MemberCount                  int                         `json:"memberCount,omitempty"`
	MemberGroups                 []*MemberGroup              `json:"memberGroups,omitempty"`
	MessageInQueueFlow           *DomainEntityRef            `json:"messageInQueueFlow,omitempty"`
	ModifiedBy                   string                      `json:"modifiedBy,omitempty"`
	Name                         string                      `json:"name,omitempty"`
	OnHoldPrompt                 *DomainEntityRef            `json:"onHoldPrompt,omitempty"`
	OutboundEmailAddress         *QueueEmailAddress          `json:"outboundEmailAddress,omitempty"`
	OutboundMessagingAddresses   *QueueMessagingAddresses    `json:"outboundMessagingAddresses,omitempty"`
	PeerId                       string                      `json:"peerId,omitempty"`
	QueueFlow                    *DomainEntityRef            `json:"queueFlow,omitempty"`
	RoutingRules                 []*RoutingRule              `json:"routingRules,omitempty"`
	ScoringMethod                string                      `json:"scoringMethod,omitempty"`
	SelfUri                      string                      `json:"selfUri,omitempty"`
	SkillEvaluationMethod        string                      `json:"skillEvaluationMethod,omitempty"`
	SuppressInQueueCallRecording bool                        `json:"suppressInQueueCallRecording,omitempty"`
	UserMemberCount              int                         `json:"userMemberCount,omitempty"`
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

type RecipientWarning struct {
	Email     string `json:"email,omitempty"`
	FieldName string `json:"fieldName,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

type RecordersState struct {
	AdhocState              string `json:"adhocState,omitempty"`
	AgentExperienceState    string `json:"agentExperienceState,omitempty"`
	CustomerExperienceState string `json:"customerExperienceState,omitempty"`
	SnippetState            string `json:"snippetState,omitempty"`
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

type RestErrorDetail struct {
	Details    string       `json:"details,omitempty"`
	Error      string       `json:"error,omitempty"`
	UserParams []*UserParam `json:"userParams,omitempty"`
}

type Ring struct {
	Actions           *Actions              `json:"actions,omitempty"`
	ExpansionCriteria []*ExpansionCriterium `json:"expansionCriteria,omitempty"`
	MemberGroups      []*MemberGroup        `json:"memberGroups,omitempty"`
}

type RoutingData struct {
	Label             string         `json:"label,omitempty"`
	LanguageId        string         `json:"languageId,omitempty"`
	PreferredAgentIds []string       `json:"preferredAgentIds,omitempty"`
	Priority          int            `json:"priority,omitempty"`
	QueueId           string         `json:"queueId,omitempty"`
	RoutingFlags      []string       `json:"routingFlags,omitempty"`
	ScoredAgents      []*ScoredAgent `json:"scoredAgents,omitempty"`
	SkillExpression   string         `json:"skillExpression,omitempty"`
	SkillIds          []string       `json:"skillIds,omitempty"`
}

type RoutingRule struct {
	Operator    string  `json:"operator,omitempty"`
	Threshold   int     `json:"threshold,omitempty"`
	WaitSeconds float64 `json:"waitSeconds,omitempty"`
}

type RoutingStatus struct {
	StartTime string `json:"startTime,omitempty"`
	Status    string `json:"status,omitempty"`
	UserId    string `json:"userId,omitempty"`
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

type ScoredAgent struct {
	Agent *DomainEntityRef `json:"agent,omitempty"`
	Score int              `json:"score,omitempty"`
}

type ScreenMonitoring struct {
	ConnectedTime    string                `json:"connectedTime,omitempty"`
	Count            int64                 `json:"count,omitempty"`
	DisconnectType   string                `json:"disconnectType,omitempty"`
	DisconnectedTime string                `json:"disconnectedTime,omitempty"`
	Id               string                `json:"id,omitempty"`
	InitialState     string                `json:"initialState,omitempty"`
	MonitoringType   string                `json:"monitoringType,omitempty"`
	Provider         string                `json:"provider,omitempty"`
	ScreenMonitoring *AddressableEntityRef `json:"screenMonitoring,omitempty"`
	Segments         []*Segment            `json:"segments,omitempty"`
	State            string                `json:"state,omitempty"`
	TargetUser       *AddressableEntityRef `json:"targetUser,omitempty"`
}

type ScreenMonitoringConversation struct {
	Divisions          []*ConversationDivisionMembership `json:"divisions,omitempty"`
	Id                 string                            `json:"id,omitempty"`
	InactivityTimeout  string                            `json:"inactivityTimeout,omitempty"`
	Name               string                            `json:"name,omitempty"`
	OtherMediaUris     []string                          `json:"otherMediaUris,omitempty"`
	Participants       []*ScreenMonitoringParticipant    `json:"participants,omitempty"`
	RecentTransfers    []*TransferResponse               `json:"recentTransfers,omitempty"`
	SelfUri            string                            `json:"selfUri,omitempty"`
	UtilizationLabelId string                            `json:"utilizationLabelId,omitempty"`
}

type ScreenMonitoringConversationEntityListing struct {
	Entities    []*ScreenMonitoringConversation `json:"entities,omitempty"`
	FirstUri    string                          `json:"firstUri,omitempty"`
	LastUri     string                          `json:"lastUri,omitempty"`
	NextUri     string                          `json:"nextUri,omitempty"`
	PageCount   int                             `json:"pageCount,omitempty"`
	PageNumber  int                             `json:"pageNumber,omitempty"`
	PageSize    int                             `json:"pageSize,omitempty"`
	PreviousUri string                          `json:"previousUri,omitempty"`
	SelfUri     string                          `json:"selfUri,omitempty"`
	Total       int64                           `json:"total,omitempty"`
}

type ScreenMonitoringParticipant struct {
	Address                          string                   `json:"address,omitempty"`
	AlertingTimeoutMs                int                      `json:"alertingTimeoutMs,omitempty"`
	Attributes                       map[string]any           `json:"attributes,omitempty"`
	ConnectedTime                    string                   `json:"connectedTime,omitempty"`
	ConversationRoutingData          *ConversationRoutingData `json:"conversationRoutingData,omitempty"`
	Count                            int64                    `json:"count,omitempty"`
	Direction                        string                   `json:"direction,omitempty"`
	DisconnectType                   string                   `json:"disconnectType,omitempty"`
	EndAcwTime                       string                   `json:"endAcwTime,omitempty"`
	EndTime                          string                   `json:"endTime,omitempty"`
	ErrorInfo                        *ErrorInfo               `json:"errorInfo,omitempty"`
	ExternalContact                  *DomainEntityRef         `json:"externalContact,omitempty"`
	ExternalContactInitialDivisionId string                   `json:"externalContactInitialDivisionId,omitempty"`
	ExternalOrganization             *DomainEntityRef         `json:"externalOrganization,omitempty"`
	FlaggedReason                    string                   `json:"flaggedReason,omitempty"`
	Held                             bool                     `json:"held,omitempty"`
	Id                               string                   `json:"id,omitempty"`
	JourneyContext                   *JourneyContext          `json:"journeyContext,omitempty"`
	MediaRoles                       []string                 `json:"mediaRoles,omitempty"`
	MonitoringType                   string                   `json:"monitoringType,omitempty"`
	Name                             string                   `json:"name,omitempty"`
	ParkTime                         string                   `json:"parkTime,omitempty"`
	Peer                             string                   `json:"peer,omitempty"`
	Provider                         string                   `json:"provider,omitempty"`
	Purpose                          string                   `json:"purpose,omitempty"`
	Queue                            *DomainEntityRef         `json:"queue,omitempty"`
	ResumeTime                       string                   `json:"resumeTime,omitempty"`
	ScreenMonitoring                 *AddressableEntityRef    `json:"screenMonitoring,omitempty"`
	ScreenMonitoringCommunicationId  string                   `json:"screenMonitoringCommunicationId,omitempty"`
	Script                           *DomainEntityRef         `json:"script,omitempty"`
	StartAcwTime                     string                   `json:"startAcwTime,omitempty"`
	StartAlertingTime                string                   `json:"startAlertingTime,omitempty"`
	StartHoldTime                    string                   `json:"startHoldTime,omitempty"`
	StartTime                        string                   `json:"startTime,omitempty"`
	State                            string                   `json:"state,omitempty"`
	TargetUser                       *AddressableEntityRef    `json:"targetUser,omitempty"`
	Team                             *DomainEntityRef         `json:"team,omitempty"`
	User                             *DomainEntityRef         `json:"user,omitempty"`
	Wrapup                           *Wrapup                  `json:"wrapup,omitempty"`
	WrapupPrompt                     string                   `json:"wrapupPrompt,omitempty"`
	WrapupRequired                   bool                     `json:"wrapupRequired,omitempty"`
	WrapupSkipped                    bool                     `json:"wrapupSkipped,omitempty"`
	WrapupTimeoutMs                  int                      `json:"wrapupTimeoutMs,omitempty"`
}

type Screenshare struct {
	AfterCallWork         *AfterCallWork `json:"afterCallWork,omitempty"`
	AfterCallWorkRequired bool           `json:"afterCallWorkRequired,omitempty"`
	ConnectedTime         string         `json:"connectedTime,omitempty"`
	Context               string         `json:"context,omitempty"`
	DisconnectType        string         `json:"disconnectType,omitempty"`
	DisconnectedTime      string         `json:"disconnectedTime,omitempty"`
	Id                    string         `json:"id,omitempty"`
	InitialState          string         `json:"initialState,omitempty"`
	PeerCount             int            `json:"peerCount,omitempty"`
	PeerId                string         `json:"peerId,omitempty"`
	Provider              string         `json:"provider,omitempty"`
	Segments              []*Segment     `json:"segments,omitempty"`
	Sharing               bool           `json:"sharing,omitempty"`
	StartAlertingTime     string         `json:"startAlertingTime,omitempty"`
	State                 string         `json:"state,omitempty"`
	Wrapup                *Wrapup        `json:"wrapup,omitempty"`
}

type SearchSort struct {
	SortBy    string `json:"sortBy,omitempty"`
	SortOrder string `json:"sortOrder,omitempty"`
}

type SecureSession struct {
	Disconnect          bool             `json:"disconnect,omitempty"`
	Flow                *DomainEntityRef `json:"flow,omitempty"`
	Id                  string           `json:"id,omitempty"`
	SelfUri             string           `json:"selfUri,omitempty"`
	SourceParticipantId string           `json:"sourceParticipantId,omitempty"`
	State               string           `json:"state,omitempty"`
	UserData            string           `json:"userData,omitempty"`
}

type SecureSessionEntityListing struct {
	Entities []*SecureSession `json:"entities,omitempty"`
}

type Segment struct {
	DisconnectType string `json:"disconnectType,omitempty"`
	EndTime        string `json:"endTime,omitempty"`
	HowEnded       string `json:"howEnded,omitempty"`
	StartTime      string `json:"startTime,omitempty"`
	Type           string `json:"type,omitempty"`
}

type SendAgentlessOutboundMessageRequest struct {
	ExternalContactId             string                        `json:"externalContactId,omitempty"`
	FromAddress                   string                        `json:"fromAddress,omitempty"`
	MessagingTemplate             *SendMessagingTemplateRequest `json:"messagingTemplate,omitempty"`
	TextBody                      string                        `json:"textBody,omitempty"`
	ToAddress                     string                        `json:"toAddress,omitempty"`
	ToAddressMessengerType        string                        `json:"toAddressMessengerType,omitempty"`
	UseExistingActiveConversation bool                          `json:"useExistingActiveConversation,omitempty"`
}

type SendAgentlessOutboundMessageResponse struct {
	ConversationId                string                `json:"conversationId,omitempty"`
	FromAddress                   string                `json:"fromAddress,omitempty"`
	Id                            string                `json:"id,omitempty"`
	Message                       *MessageData          `json:"message,omitempty"`
	MessengerType                 string                `json:"messengerType,omitempty"`
	SelfUri                       string                `json:"selfUri,omitempty"`
	Timestamp                     string                `json:"timestamp,omitempty"`
	ToAddress                     string                `json:"toAddress,omitempty"`
	UseExistingActiveConversation bool                  `json:"useExistingActiveConversation,omitempty"`
	User                          *AddressableEntityRef `json:"user,omitempty"`
}

type SendMessagingTemplateRequest struct {
	BodyParameters      []*TemplateParameter `json:"bodyParameters,omitempty"`
	ButtonUrlParameters []*TemplateParameter `json:"buttonUrlParameters,omitempty"`
	CarouselParameters  *CarouselParameters  `json:"carouselParameters,omitempty"`
	HeaderParameters    []*TemplateParameter `json:"headerParameters,omitempty"`
	Parameters          []*TemplateParameter `json:"parameters,omitempty"`
	ResponseId          string               `json:"responseId,omitempty"`
}

type ServiceLevel struct {
	DurationMs int64   `json:"durationMs,omitempty"`
	Percentage float64 `json:"percentage,omitempty"`
}

type SetRecordingState struct {
	RecordingState string `json:"recordingState,omitempty"`
}

type SetUuiDataRequest struct {
	UuiData string `json:"uuiData,omitempty"`
}

type SettingDirection struct {
	Inbound  string `json:"inbound,omitempty"`
	Outbound string `json:"outbound,omitempty"`
}

type Settings struct {
	AllowCallbackQueueSelection            bool `json:"allowCallbackQueueSelection,omitempty"`
	CallbacksInheritRoutingFromInboundCall bool `json:"callbacksInheritRoutingFromInboundCall,omitempty"`
	CommunicationBasedACW                  bool `json:"communicationBasedACW,omitempty"`
	CompleteAcwWhenAgentTransitionsOffline bool `json:"completeAcwWhenAgentTransitionsOffline,omitempty"`
	IncludeNonAgentConversationSummary     bool `json:"includeNonAgentConversationSummary,omitempty"`
	TotalActiveCallback                    bool `json:"totalActiveCallback,omitempty"`
}

type Signature struct {
	AlwaysIncluded   bool   `json:"alwaysIncluded,omitempty"`
	CannedResponseId string `json:"cannedResponseId,omitempty"`
	Enabled          bool   `json:"enabled,omitempty"`
	InclusionType    string `json:"inclusionType,omitempty"`
}

type SkillsToRemove struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type SnippetRecordingRequest struct {
	Record bool   `json:"record,omitempty"`
	Type   string `json:"type,omitempty"`
}

type SocialExpression struct {
	AfterCallWork         *AfterCallWork `json:"afterCallWork,omitempty"`
	AfterCallWorkRequired bool           `json:"afterCallWorkRequired,omitempty"`
	ConnectedTime         string         `json:"connectedTime,omitempty"`
	DisconnectType        string         `json:"disconnectType,omitempty"`
	DisconnectedTime      string         `json:"disconnectedTime,omitempty"`
	Held                  bool           `json:"held,omitempty"`
	Id                    string         `json:"id,omitempty"`
	PeerId                string         `json:"peerId,omitempty"`
	PreviewText           string         `json:"previewText,omitempty"`
	Provider              string         `json:"provider,omitempty"`
	RecordingId           string         `json:"recordingId,omitempty"`
	ScriptId              string         `json:"scriptId,omitempty"`
	Segments              []*Segment     `json:"segments,omitempty"`
	SocialMediaHub        string         `json:"socialMediaHub,omitempty"`
	SocialMediaId         string         `json:"socialMediaId,omitempty"`
	SocialUserName        string         `json:"socialUserName,omitempty"`
	StartAlertingTime     string         `json:"startAlertingTime,omitempty"`
	StartHoldTime         string         `json:"startHoldTime,omitempty"`
	State                 string         `json:"state,omitempty"`
	Wrapup                *Wrapup        `json:"wrapup,omitempty"`
}

type SocialMediaMessageData struct {
	ConversationId     string                           `json:"conversationId,omitempty"`
	CreatedBy          *User                            `json:"createdBy,omitempty"`
	Direction          string                           `json:"direction,omitempty"`
	FromAddress        string                           `json:"fromAddress,omitempty"`
	Id                 string                           `json:"id,omitempty"`
	MessengerType      string                           `json:"messengerType,omitempty"`
	Name               string                           `json:"name,omitempty"`
	NormalizedMessage  *ConversationNormalizedMessage   `json:"normalizedMessage,omitempty"`
	NormalizedReceipts []*ConversationNormalizedMessage `json:"normalizedReceipts,omitempty"`
	ProviderMessageId  string                           `json:"providerMessageId,omitempty"`
	SelfUri            string                           `json:"selfUri,omitempty"`
	Status             string                           `json:"status,omitempty"`
	Timestamp          string                           `json:"timestamp,omitempty"`
	ToAddress          string                           `json:"toAddress,omitempty"`
}

type StarrableDivision struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type StorySetting struct {
	Mention *InboundOnlySetting `json:"mention,omitempty"`
	Reply   *InboundOnlySetting `json:"reply,omitempty"`
}

type SuggestedSearchChunk struct {
	ChunkId    string                `json:"chunkId,omitempty"`
	Confidence float32               `json:"confidence,omitempty"`
	Document   *AddressableEntityRef `json:"document,omitempty"`
	Text       string                `json:"text,omitempty"`
	Title      string                `json:"title,omitempty"`
	Uri        string                `json:"uri,omitempty"`
}

type Suggestion struct {
	AnswerRecordId           string                              `json:"answerRecordId,omitempty"`
	Article                  *Article                            `json:"article,omitempty"`
	Assistant                *AddressableEntityRef               `json:"assistant,omitempty"`
	CannedResponse           *SuggestionCannedResponse           `json:"cannedResponse,omitempty"`
	Context                  *SuggestionContext                  `json:"context,omitempty"`
	Conversation             *AddressableEntityRef               `json:"conversation,omitempty"`
	DateCreated              string                              `json:"dateCreated,omitempty"`
	Faq                      *Faq                                `json:"faq,omitempty"`
	Id                       string                              `json:"id,omitempty"`
	KnowledgeArticle         *SuggestionKnowledgeArticle         `json:"knowledgeArticle,omitempty"`
	KnowledgeSearch          *SuggestionKnowledgeSearch          `json:"knowledgeSearch,omitempty"`
	Script                   *SuggestionScript                   `json:"script,omitempty"`
	SelfUri                  string                              `json:"selfUri,omitempty"`
	State                    string                              `json:"state,omitempty"`
	SuggestedKnowledgeAnswer *SuggestionGeneratedKnowledgeAnswer `json:"suggestedKnowledgeAnswer,omitempty"`
	ThirdPartySuggestion     *ThirdPartySuggestion               `json:"thirdPartySuggestion,omitempty"`
	TriggerType              string                              `json:"triggerType,omitempty"`
	Type                     string                              `json:"type,omitempty"`
}

type SuggestionCannedResponse struct {
	Library  *AddressableEntityRef `json:"library,omitempty"`
	Response *AddressableEntityRef `json:"response,omitempty"`
}

type SuggestionContext struct {
	ExternalContact *AddressableEntityRef `json:"externalContact,omitempty"`
	Language        string                `json:"language,omitempty"`
	MediaType       string                `json:"mediaType,omitempty"`
	Message         *AddressableEntityRef `json:"message,omitempty"`
	ParticipantType string                `json:"participantType,omitempty"`
	QueryStatement  string                `json:"queryStatement,omitempty"`
	Queue           *AddressableEntityRef `json:"queue,omitempty"`
	User            *UserReference        `json:"user,omitempty"`
	Utterance       *Entity               `json:"utterance,omitempty"`
}

type SuggestionEngagement struct {
	EngagementType string              `json:"engagementType,omitempty"`
	Feedback       *SuggestionFeedback `json:"feedback,omitempty"`
}

type SuggestionFeedback struct {
	Rating string `json:"rating,omitempty"`
}

type SuggestionGeneratedKnowledgeAnswer struct {
	KnowledgeAnswerGenerated string                  `json:"knowledgeAnswerGenerated,omitempty"`
	SearchId                 string                  `json:"searchId,omitempty"`
	SuggestedSearchChunks    []*SuggestedSearchChunk `json:"suggestedSearchChunks,omitempty"`
}

type SuggestionKnowledgeAnswer struct {
	Answer     string `json:"answer,omitempty"`
	EndIndex   int    `json:"endIndex,omitempty"`
	StartIndex int    `json:"startIndex,omitempty"`
}

type SuggestionKnowledgeArticle struct {
	Document        *AddressableEntityRef      `json:"document,omitempty"`
	KnowledgeAnswer *SuggestionKnowledgeAnswer `json:"knowledgeAnswer,omitempty"`
	Snippets        []string                   `json:"snippets,omitempty"`
	Title           string                     `json:"title,omitempty"`
	Variations      []*AddressableEntityRef    `json:"variations,omitempty"`
	Version         *AddressableEntityRef      `json:"version,omitempty"`
}

type SuggestionKnowledgeSearch struct {
	Confidence      float32                    `json:"confidence,omitempty"`
	Document        *AddressableEntityRef      `json:"document,omitempty"`
	KnowledgeAnswer *SuggestionKnowledgeAnswer `json:"knowledgeAnswer,omitempty"`
	SearchId        string                     `json:"searchId,omitempty"`
	Snippets        []string                   `json:"snippets,omitempty"`
	Title           string                     `json:"title,omitempty"`
	Variations      []*AddressableEntityRef    `json:"variations,omitempty"`
	Version         *AddressableEntityRef      `json:"version,omitempty"`
}

type SuggestionListing struct {
	Entities    []*Suggestion `json:"entities,omitempty"`
	NextUri     string        `json:"nextUri,omitempty"`
	PreviousUri string        `json:"previousUri,omitempty"`
	SelfUri     string        `json:"selfUri,omitempty"`
}

type SuggestionPatchRequest struct {
	ThirdPartySuggestion *ThirdPartySuggestion `json:"thirdPartySuggestion,omitempty"`
}

type SuggestionScript struct {
	Data   map[string]any        `json:"data,omitempty"`
	Page   *AddressableEntityRef `json:"page,omitempty"`
	Script *AddressableEntityRef `json:"script,omitempty"`
}

type SupportedContent struct {
	CreatedBy    *DomainEntityRef `json:"createdBy,omitempty"`
	DateCreated  string           `json:"dateCreated,omitempty"`
	DateModified string           `json:"dateModified,omitempty"`
	Id           string           `json:"id,omitempty"`
	MediaTypes   *MediaTypes      `json:"mediaTypes,omitempty"`
	ModifiedBy   *DomainEntityRef `json:"modifiedBy,omitempty"`
	Name         string           `json:"name,omitempty"`
	SelfUri      string           `json:"selfUri,omitempty"`
	Version      int              `json:"version,omitempty"`
}

type SupportedContentListing struct {
	Entities    []*SupportedContent `json:"entities,omitempty"`
	FirstUri    string              `json:"firstUri,omitempty"`
	LastUri     string              `json:"lastUri,omitempty"`
	NextUri     string              `json:"nextUri,omitempty"`
	PageCount   int                 `json:"pageCount,omitempty"`
	PageNumber  int                 `json:"pageNumber,omitempty"`
	PageSize    int                 `json:"pageSize,omitempty"`
	PreviousUri string              `json:"previousUri,omitempty"`
	SelfUri     string              `json:"selfUri,omitempty"`
	Total       int64               `json:"total,omitempty"`
}

type SupportedContentReference struct {
	Id         string      `json:"id,omitempty"`
	MediaTypes *MediaTypes `json:"mediaTypes,omitempty"`
	Name       string      `json:"name,omitempty"`
	SelfUri    string      `json:"selfUri,omitempty"`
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

type TemplateParameter struct {
	Id    string `json:"id,omitempty"`
	Value string `json:"value,omitempty"`
}

type TextMessageListing struct {
	Entities []*MessageData `json:"entities,omitempty"`
}

type ThirdPartySuggestion struct {
	Sources []*ThirdPartySuggestionSource `json:"sources,omitempty"`
	Text    string                        `json:"text,omitempty"`
	Title   string                        `json:"title,omitempty"`
}

type ThirdPartySuggestionSource struct {
	Name string `json:"name,omitempty"`
	Url  string `json:"url,omitempty"`
}

type Ticker struct {
	Exchange string `json:"exchange,omitempty"`
	Symbol   string `json:"symbol,omitempty"`
}

type TopicDuration struct {
	TotalMilliseconds int64 `json:"totalMilliseconds,omitempty"`
}

type TopicOffset struct {
	CharacterCount int64 `json:"characterCount,omitempty"`
	WordCount      int64 `json:"wordCount,omitempty"`
}

type TranscriptTopic struct {
	Confidence            int            `json:"confidence,omitempty"`
	Duration              *TopicDuration `json:"duration,omitempty"`
	Id                    string         `json:"id,omitempty"`
	Name                  string         `json:"name,omitempty"`
	Offset                *TopicOffset   `json:"offset,omitempty"`
	RecordingLocation     int64          `json:"recordingLocation,omitempty"`
	StartTimeMilliseconds int64          `json:"startTimeMilliseconds,omitempty"`
	TopicPhrase           string         `json:"topicPhrase,omitempty"`
	TranscriptPhrase      string         `json:"transcriptPhrase,omitempty"`
}

type TransferDestination struct {
	Address string `json:"address,omitempty"`
	UserId  string `json:"userId,omitempty"`
}

type TransferInitiator struct {
	UserId string `json:"userId,omitempty"`
}

type TransferRequest struct {
	Address                  string `json:"address,omitempty"`
	AgentIndicatedAddress    string `json:"agentIndicatedAddress,omitempty"`
	KeepInternalMessageAlive bool   `json:"keepInternalMessageAlive,omitempty"`
	QueueId                  string `json:"queueId,omitempty"`
	TransferType             string `json:"transferType,omitempty"`
	UserId                   string `json:"userId,omitempty"`
	UserName                 string `json:"userName,omitempty"`
	Voicemail                bool   `json:"voicemail,omitempty"`
}

type TransferResponse struct {
	DateIssued   string                      `json:"dateIssued,omitempty"`
	Destination  *TransferDestination        `json:"destination,omitempty"`
	Id           string                      `json:"id,omitempty"`
	Initiator    *TransferInitiator          `json:"initiator,omitempty"`
	ModifiedBy   *TransferResponseModifiedBy `json:"modifiedBy,omitempty"`
	State        string                      `json:"state,omitempty"`
	TransferType string                      `json:"transferType,omitempty"`
}

type TransferResponseModifiedBy struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type TransferToAddressRequest struct {
	Address                  string `json:"address,omitempty"`
	AgentIndicatedAddress    string `json:"agentIndicatedAddress,omitempty"`
	KeepInternalMessageAlive bool   `json:"keepInternalMessageAlive,omitempty"`
	TransferType             string `json:"transferType,omitempty"`
}

type TransferToAgentRequest struct {
	AgentIndicatedAddress    string `json:"agentIndicatedAddress,omitempty"`
	KeepInternalMessageAlive bool   `json:"keepInternalMessageAlive,omitempty"`
	TransferType             string `json:"transferType,omitempty"`
	UserDisplayName          string `json:"userDisplayName,omitempty"`
	UserId                   string `json:"userId,omitempty"`
	UserName                 string `json:"userName,omitempty"`
	Voicemail                bool   `json:"voicemail,omitempty"`
}

type TransferToExternalContactRequest struct {
	AgentIndicatedAddress    string `json:"agentIndicatedAddress,omitempty"`
	ContactId                string `json:"contactId,omitempty"`
	KeepInternalMessageAlive bool   `json:"keepInternalMessageAlive,omitempty"`
	PhoneType                string `json:"phoneType,omitempty"`
	TransferType             string `json:"transferType,omitempty"`
}

type TransferToExternalRequest struct {
	Address                  string `json:"address,omitempty"`
	AgentIndicatedAddress    string `json:"agentIndicatedAddress,omitempty"`
	KeepInternalMessageAlive bool   `json:"keepInternalMessageAlive,omitempty"`
	TransferType             string `json:"transferType,omitempty"`
}

type TransferToQueueRequest struct {
	KeepInternalMessageAlive bool   `json:"keepInternalMessageAlive,omitempty"`
	QueueId                  string `json:"queueId,omitempty"`
	QueueName                string `json:"queueName,omitempty"`
	TransferType             string `json:"transferType,omitempty"`
}

type TrusteeAuthorization struct {
	Permissions []string `json:"permissions,omitempty"`
}

type Trustor struct {
	Authorization *TrusteeAuthorization `json:"authorization,omitempty"`
	CreatedBy     *OrgUser              `json:"createdBy,omitempty"`
	DateCreated   string                `json:"dateCreated,omitempty"`
	Enabled       bool                  `json:"enabled,omitempty"`
	Id            string                `json:"id,omitempty"`
	Organization  *Organization         `json:"organization,omitempty"`
	SelfUri       string                `json:"selfUri,omitempty"`
}

type TwitterId struct {
	Id         string `json:"id,omitempty"`
	Name       string `json:"name,omitempty"`
	ProfileUrl string `json:"profileUrl,omitempty"`
	ScreenName string `json:"screenName,omitempty"`
	Verified   bool   `json:"verified,omitempty"`
}

type TwitterIdentityResolutionConfig struct {
	Division          *WritableStarrableDivision `json:"division,omitempty"`
	ResolveIdentities bool                       `json:"resolveIdentities,omitempty"`
	SelfUri           string                     `json:"selfUri,omitempty"`
}

type TwitterIntegration struct {
	CreateError      *ErrorBody                 `json:"createError,omitempty"`
	CreateStatus     string                     `json:"createStatus,omitempty"`
	CreatedBy        *DomainEntityRef           `json:"createdBy,omitempty"`
	DateCreated      string                     `json:"dateCreated,omitempty"`
	DateModified     string                     `json:"dateModified,omitempty"`
	Id               string                     `json:"id,omitempty"`
	MessagingSetting *MessagingSettingReference `json:"messagingSetting,omitempty"`
	ModifiedBy       *DomainEntityRef           `json:"modifiedBy,omitempty"`
	Name             string                     `json:"name,omitempty"`
	Recipient        *DomainEntityRef           `json:"recipient,omitempty"`
	SelfUri          string                     `json:"selfUri,omitempty"`
	Status           string                     `json:"status,omitempty"`
	SupportedContent *SupportedContentReference `json:"supportedContent,omitempty"`
	Version          int                        `json:"version,omitempty"`
}

type TwitterIntegrationEntityListing struct {
	Entities    []*TwitterIntegration `json:"entities,omitempty"`
	FirstUri    string                `json:"firstUri,omitempty"`
	LastUri     string                `json:"lastUri,omitempty"`
	NextUri     string                `json:"nextUri,omitempty"`
	PageCount   int                   `json:"pageCount,omitempty"`
	PageNumber  int                   `json:"pageNumber,omitempty"`
	PageSize    int                   `json:"pageSize,omitempty"`
	PreviousUri string                `json:"previousUri,omitempty"`
	SelfUri     string                `json:"selfUri,omitempty"`
	Total       int64                 `json:"total,omitempty"`
}

type TwitterIntegrationRequest struct {
	AppId            string                            `json:"appId,omitempty"`
	CodeChallenge    string                            `json:"codeChallenge,omitempty"`
	Id               string                            `json:"id,omitempty"`
	MessagingSetting *MessagingSettingRequestReference `json:"messagingSetting,omitempty"`
	Name             string                            `json:"name,omitempty"`
	RedirectUri      string                            `json:"redirectUri,omitempty"`
	SelfUri          string                            `json:"selfUri,omitempty"`
	SignupCode       string                            `json:"signupCode,omitempty"`
	SupportedContent *SupportedContentReference        `json:"supportedContent,omitempty"`
}

type TwitterIntegrationUpdateRequest struct {
	CodeChallenge    string                            `json:"codeChallenge,omitempty"`
	Id               string                            `json:"id,omitempty"`
	MessagingSetting *MessagingSettingRequestReference `json:"messagingSetting,omitempty"`
	Name             string                            `json:"name,omitempty"`
	RedirectUri      string                            `json:"redirectUri,omitempty"`
	SelfUri          string                            `json:"selfUri,omitempty"`
	SignupCode       string                            `json:"signupCode,omitempty"`
	SupportedContent *SupportedContentReference        `json:"supportedContent,omitempty"`
}

type TwitterOAuthSettings struct {
	ClientId string   `json:"clientId,omitempty"`
	Scopes   []string `json:"scopes,omitempty"`
}

type TwitterSignupOAuthSettings struct {
	AppId    string   `json:"appId,omitempty"`
	ClientId string   `json:"clientId,omitempty"`
	Scopes   []string `json:"scopes,omitempty"`
}

type TypingSetting struct {
	On *SettingDirection `json:"on,omitempty"`
}

type UpdateConferenceRequest struct {
	ConversationIds []string `json:"conversationIds,omitempty"`
}

type UploadAttachmentRequest struct {
	ContentLengthBytes int    `json:"contentLengthBytes,omitempty"`
	ContentMd5         string `json:"contentMd5,omitempty"`
	InlineImage        bool   `json:"inlineImage,omitempty"`
	Name               string `json:"name,omitempty"`
}

type UploadAttachmentResponse struct {
	AttachmentId   string         `json:"attachmentId,omitempty"`
	ConversationId string         `json:"conversationId,omitempty"`
	Headers        map[string]any `json:"headers,omitempty"`
	Name           string         `json:"name,omitempty"`
	Url            string         `json:"url,omitempty"`
}

type UploadMediaRequest struct {
	ContentLengthBytes int    `json:"contentLengthBytes,omitempty"`
	ContentMd5         string `json:"contentMd5,omitempty"`
	FileName           string `json:"fileName,omitempty"`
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

type UserParam struct {
	Key   string `json:"key,omitempty"`
	Value string `json:"value,omitempty"`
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

type UserReferenceWithName struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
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

type ValidationLimits struct {
	MaxItems  *MaxLength `json:"maxItems,omitempty"`
	MaxLength *MaxLength `json:"maxLength,omitempty"`
	Maximum   *MaxLength `json:"maximum,omitempty"`
	MinItems  *MinLength `json:"minItems,omitempty"`
	MinLength *MinLength `json:"minLength,omitempty"`
	Minimum   *MinLength `json:"minimum,omitempty"`
}

type Video struct {
	AfterCallWork         *AfterCallWork `json:"afterCallWork,omitempty"`
	AfterCallWorkRequired bool           `json:"afterCallWorkRequired,omitempty"`
	AudioMuted            bool           `json:"audioMuted,omitempty"`
	ConnectedTime         string         `json:"connectedTime,omitempty"`
	Context               string         `json:"context,omitempty"`
	DisconnectType        string         `json:"disconnectType,omitempty"`
	DisconnectedTime      string         `json:"disconnectedTime,omitempty"`
	Id                    string         `json:"id,omitempty"`
	InitialState          string         `json:"initialState,omitempty"`
	Msids                 []string       `json:"msids,omitempty"`
	PeerCount             int            `json:"peerCount,omitempty"`
	PeerId                string         `json:"peerId,omitempty"`
	Provider              string         `json:"provider,omitempty"`
	Self                  *Address       `json:"self,omitempty"`
	SharingScreen         bool           `json:"sharingScreen,omitempty"`
	StartAlertingTime     string         `json:"startAlertingTime,omitempty"`
	State                 string         `json:"state,omitempty"`
	VideoMuted            bool           `json:"videoMuted,omitempty"`
	Wrapup                *Wrapup        `json:"wrapup,omitempty"`
}

type VisibilityCondition struct {
	CombiningOperation string           `json:"combiningOperation,omitempty"`
	Predicates         []map[string]any `json:"predicates,omitempty"`
}

type Voicemail struct {
	Id           string `json:"id,omitempty"`
	UploadStatus string `json:"uploadStatus,omitempty"`
}

type WhatsAppAvailablePhoneNumberDetails struct {
	Name        string `json:"name,omitempty"`
	PhoneNumber string `json:"phoneNumber,omitempty"`
	Status      string `json:"status,omitempty"`
}

type WhatsAppAvailablePhoneNumberDetailsListing struct {
	Entities []*WhatsAppAvailablePhoneNumberDetails `json:"entities,omitempty"`
}

type WhatsAppBusinessScopedId struct {
	Bsuid       string `json:"bsuid,omitempty"`
	Parent      bool   `json:"parent,omitempty"`
	PortfolioId string `json:"portfolioId,omitempty"`
}

type WhatsAppEmbeddedSignupIntegrationActivationRequest struct {
	Id          string `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	PhoneNumber string `json:"phoneNumber,omitempty"`
	Pin         string `json:"pin,omitempty"`
	SelfUri     string `json:"selfUri,omitempty"`
}

type WhatsAppEmbeddedSignupIntegrationRequest struct {
	BusinessPortfolioId       string                            `json:"businessPortfolioId,omitempty"`
	EmbeddedSignupAccessToken string                            `json:"embeddedSignupAccessToken,omitempty"`
	EmbeddedSignupTokenCode   string                            `json:"embeddedSignupTokenCode,omitempty"`
	Id                        string                            `json:"id,omitempty"`
	MessagingSetting          *MessagingSettingRequestReference `json:"messagingSetting,omitempty"`
	Name                      string                            `json:"name,omitempty"`
	PhoneNumberId             string                            `json:"phoneNumberId,omitempty"`
	SelfUri                   string                            `json:"selfUri,omitempty"`
	SupportedContent          *SupportedContentReference        `json:"supportedContent,omitempty"`
	WhatsAppBusinessAccountId string                            `json:"whatsAppBusinessAccountId,omitempty"`
}

type WhatsAppId struct {
	DisplayName               string                      `json:"displayName,omitempty"`
	PhoneNumber               *PhoneNumber                `json:"phoneNumber,omitempty"`
	Username                  string                      `json:"username,omitempty"`
	WhatsAppBusinessScopedIds []*WhatsAppBusinessScopedId `json:"whatsAppBusinessScopedIds,omitempty"`
}

type WhatsAppIdentityResolutionConfig struct {
	Division          *WritableStarrableDivision `json:"division,omitempty"`
	ResolveIdentities bool                       `json:"resolveIdentities,omitempty"`
	SelfUri           string                     `json:"selfUri,omitempty"`
}

type WhatsAppIntegration struct {
	ActivationErrorInfo       *ErrorBody                                  `json:"activationErrorInfo,omitempty"`
	ActivationStatusCode      string                                      `json:"activationStatusCode,omitempty"`
	AvailablePhoneNumbers     *WhatsAppAvailablePhoneNumberDetailsListing `json:"availablePhoneNumbers,omitempty"`
	BusinessPortfolioId       string                                      `json:"businessPortfolioId,omitempty"`
	CreateError               *ErrorBody                                  `json:"createError,omitempty"`
	CreateStatus              string                                      `json:"createStatus,omitempty"`
	CreatedBy                 *DomainEntityRef                            `json:"createdBy,omitempty"`
	DateCreated               string                                      `json:"dateCreated,omitempty"`
	DateModified              string                                      `json:"dateModified,omitempty"`
	Id                        string                                      `json:"id,omitempty"`
	MessagingSetting          *MessagingSettingReference                  `json:"messagingSetting,omitempty"`
	ModifiedBy                *DomainEntityRef                            `json:"modifiedBy,omitempty"`
	Name                      string                                      `json:"name,omitempty"`
	PhoneNumber               string                                      `json:"phoneNumber,omitempty"`
	PhoneNumberId             string                                      `json:"phoneNumberId,omitempty"`
	Recipient                 *DomainEntityRef                            `json:"recipient,omitempty"`
	SelfUri                   string                                      `json:"selfUri,omitempty"`
	Status                    string                                      `json:"status,omitempty"`
	SupportedContent          *SupportedContentReference                  `json:"supportedContent,omitempty"`
	Version                   int                                         `json:"version,omitempty"`
	WhatsAppBusinessAccountId string                                      `json:"whatsAppBusinessAccountId,omitempty"`
}

type WhatsAppIntegrationEntityListing struct {
	Entities    []*WhatsAppIntegration `json:"entities,omitempty"`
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

type WhatsAppIntegrationRequest struct {
	Id               string                            `json:"id,omitempty"`
	MessagingSetting *MessagingSettingRequestReference `json:"messagingSetting,omitempty"`
	Name             string                            `json:"name,omitempty"`
	PhoneNumber      string                            `json:"phoneNumber,omitempty"`
	SelfUri          string                            `json:"selfUri,omitempty"`
	SupportedContent *SupportedContentReference        `json:"supportedContent,omitempty"`
	WabaCertificate  string                            `json:"wabaCertificate,omitempty"`
}

type WhatsAppIntegrationUpdateRequest struct {
	Id               string                            `json:"id,omitempty"`
	MessagingSetting *MessagingSettingRequestReference `json:"messagingSetting,omitempty"`
	Name             string                            `json:"name,omitempty"`
	SelfUri          string                            `json:"selfUri,omitempty"`
	SupportedContent *SupportedContentReference        `json:"supportedContent,omitempty"`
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

type WorkspaceSummary struct {
	TotalDocumentByteCount int64 `json:"totalDocumentByteCount,omitempty"`
	TotalDocumentCount     int64 `json:"totalDocumentCount,omitempty"`
}

type Wrapup struct {
	Code            string   `json:"code,omitempty"`
	DurationSeconds int      `json:"durationSeconds,omitempty"`
	EndTime         string   `json:"endTime,omitempty"`
	Name            string   `json:"name,omitempty"`
	Notes           string   `json:"notes,omitempty"`
	Provisional     bool     `json:"provisional,omitempty"`
	Tags            []string `json:"tags,omitempty"`
}

type WrapupCode struct {
	CreatedBy    string             `json:"createdBy,omitempty"`
	DateCreated  string             `json:"dateCreated,omitempty"`
	DateModified string             `json:"dateModified,omitempty"`
	Description  string             `json:"description,omitempty"`
	Division     *StarrableDivision `json:"division,omitempty"`
	Id           string             `json:"id,omitempty"`
	ModifiedBy   string             `json:"modifiedBy,omitempty"`
	Name         string             `json:"name,omitempty"`
	SelfUri      string             `json:"selfUri,omitempty"`
}

type WrapupInput struct {
	Code                  string   `json:"code,omitempty"`
	DisableEndTimeUpdates bool     `json:"disableEndTimeUpdates,omitempty"`
	DurationSeconds       int      `json:"durationSeconds,omitempty"`
	EndTime               string   `json:"endTime,omitempty"`
	Name                  string   `json:"name,omitempty"`
	Notes                 string   `json:"notes,omitempty"`
	Provisional           bool     `json:"provisional,omitempty"`
	Tags                  []string `json:"tags,omitempty"`
}

type WritableDivision struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WritableStarrableDivision struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}
