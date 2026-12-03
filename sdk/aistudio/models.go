package aistudio

type AddressableEntityRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type AgenticVersionAddressableEntity struct {
	SelfUri string `json:"selfUri,omitempty"`
	Version string `json:"version,omitempty"`
}

type AgenticVirtualAgent struct {
	DateCreated                  string                           `json:"dateCreated,omitempty"`
	DateModified                 string                           `json:"dateModified,omitempty"`
	Id                           string                           `json:"id,omitempty"`
	ImageUri                     string                           `json:"imageUri,omitempty"`
	LatestProductionReadyVersion *AgenticVersionAddressableEntity `json:"latestProductionReadyVersion,omitempty"`
	LatestSavedVersion           *AgenticVersionAddressableEntity `json:"latestSavedVersion,omitempty"`
	Name                         string                           `json:"name,omitempty"`
	SelfUri                      string                           `json:"selfUri,omitempty"`
	Status                       string                           `json:"status,omitempty"`
}

type AgenticVirtualAgentComfortStatementSettings struct {
	Enabled bool `json:"enabled,omitempty"`
}

type AgenticVirtualAgentEntityListing struct {
	Entities   []*AgenticVirtualAgent `json:"entities,omitempty"`
	PageCount  int                    `json:"pageCount,omitempty"`
	PageNumber int                    `json:"pageNumber,omitempty"`
	PageSize   int                    `json:"pageSize,omitempty"`
	Total      int64                  `json:"total,omitempty"`
}

type AgenticVirtualAgentEventSettings struct {
	Message string `json:"message,omitempty"`
	Type    string `json:"type,omitempty"`
}

type AgenticVirtualAgentGuardrailInstruction struct {
	Enabled     bool   `json:"enabled,omitempty"`
	Instruction string `json:"instruction,omitempty"`
}

type AgenticVirtualAgentGuardrails struct {
	Custom []*AgenticVirtualAgentGuardrailInstruction `json:"custom,omitempty"`
}

type AgenticVirtualAgentJob struct {
	Errors  []*ErrorBody `json:"errors,omitempty"`
	Id      string       `json:"id,omitempty"`
	SelfUri string       `json:"selfUri,omitempty"`
	Status  string       `json:"status,omitempty"`
}

type AgenticVirtualAgentPropertyDefinition struct {
	Description string           `json:"description,omitempty"`
	Items       string           `json:"items,omitempty"`
	Mapping     []map[string]any `json:"mapping,omitempty"`
	Name        string           `json:"name,omitempty"`
	Required    bool             `json:"required,omitempty"`
	Type        string           `json:"type,omitempty"`
}

type AgenticVirtualAgentTool struct {
	Description        string                                      `json:"description,omitempty"`
	InputInstructions  []string                                    `json:"inputInstructions,omitempty"`
	Name               string                                      `json:"name,omitempty"`
	OutputInstructions []*AgenticVirtualAgentToolOutputInstruction `json:"outputInstructions,omitempty"`
	Target             *DomainEntityRef                            `json:"target,omitempty"`
	Type               string                                      `json:"type,omitempty"`
}

type AgenticVirtualAgentToolOutputInstruction struct {
	Then string `json:"then,omitempty"`
	Type string `json:"type,omitempty"`
}

type AgenticVirtualAgentTypeDefinition struct {
	DefaultInstruction     string                                   `json:"defaultInstruction,omitempty"`
	Description            string                                   `json:"description,omitempty"`
	Direction              string                                   `json:"direction,omitempty"`
	Enum                   []string                                 `json:"enum,omitempty"`
	Items                  string                                   `json:"items,omitempty"`
	Name                   string                                   `json:"name,omitempty"`
	Properties             []*AgenticVirtualAgentPropertyDefinition `json:"properties,omitempty"`
	StatusCodes            []int                                    `json:"statusCodes,omitempty"`
	Type                   string                                   `json:"type,omitempty"`
	Undisclosed            bool                                     `json:"undisclosed,omitempty"`
	UserUtteranceSubstring bool                                     `json:"userUtteranceSubstring,omitempty"`
}

type AgenticVirtualAgentVersion struct {
	DateCreated  string                                `json:"dateCreated,omitempty"`
	DateModified string                                `json:"dateModified,omitempty"`
	Definition   *AgenticVirtualAgentVersionDefinition `json:"definition,omitempty"`
	SelfUri      string                                `json:"selfUri,omitempty"`
	Status       string                                `json:"status,omitempty"`
	Version      string                                `json:"version,omitempty"`
	VirtualAgent *AddressableEntityRef                 `json:"virtualAgent,omitempty"`
}

type AgenticVirtualAgentVersionDefinition struct {
	Events       []*AgenticVirtualAgentEventSettings  `json:"events,omitempty"`
	Guardrails   *AgenticVirtualAgentGuardrails       `json:"guardrails,omitempty"`
	Instructions []string                             `json:"instructions,omitempty"`
	Model        string                               `json:"model,omitempty"`
	Role         string                               `json:"role,omitempty"`
	Settings     *AgenticVirtualAgentVersionSettings  `json:"settings,omitempty"`
	Tools        []*AgenticVirtualAgentTool           `json:"tools,omitempty"`
	Types        []*AgenticVirtualAgentTypeDefinition `json:"types,omitempty"`
}

type AgenticVirtualAgentVersionJob struct {
	Errors              []*ErrorBody                `json:"errors,omitempty"`
	Id                  string                      `json:"id,omitempty"`
	SelfUri             string                      `json:"selfUri,omitempty"`
	Status              string                      `json:"status,omitempty"`
	TokenCount          int                         `json:"tokenCount,omitempty"`
	VirtualAgentVersion *AgenticVirtualAgentVersion `json:"virtualAgentVersion,omitempty"`
}

type AgenticVirtualAgentVersionPublish struct {
	Status string `json:"status,omitempty"`
}

type AgenticVirtualAgentVersionPublishJob struct {
	Errors  []*ErrorBody `json:"errors,omitempty"`
	Id      string       `json:"id,omitempty"`
	SelfUri string       `json:"selfUri,omitempty"`
	Status  string       `json:"status,omitempty"`
}

type AgenticVirtualAgentVersionPublishJobRequest struct {
	VirtualAgentVersion *AgenticVirtualAgentVersionPublish `json:"virtualAgentVersion,omitempty"`
}

type AgenticVirtualAgentVersionSettings struct {
	ComfortStatement *AgenticVirtualAgentComfortStatementSettings `json:"comfortStatement,omitempty"`
}

type AuthoringKnowledgeSettings struct {
	Description         string `json:"description,omitempty"`
	InheritFromExternal bool   `json:"inheritFromExternal,omitempty"`
	KnowledgeId         string `json:"knowledgeId,omitempty"`
	KnowledgeType       string `json:"knowledgeType,omitempty"`
}

type ConversationAttribute struct {
	AttributeName string                       `json:"attributeName,omitempty"`
	Schema        *ConversationAttributeSchema `json:"schema,omitempty"`
}

type ConversationAttributeSchema struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type CreateAgenticVirtualAgent struct {
	ImageUri string `json:"imageUri,omitempty"`
	Name     string `json:"name,omitempty"`
}

type CreateAgenticVirtualAgentVersion struct {
	Definition *AgenticVirtualAgentVersionDefinition `json:"definition,omitempty"`
}

type CreateGuide struct {
	Name   string `json:"name,omitempty"`
	Source string `json:"source,omitempty"`
}

type CreateGuideVersion struct {
	Instruction       string                      `json:"instruction,omitempty"`
	KnowledgeSettings *AuthoringKnowledgeSettings `json:"knowledgeSettings,omitempty"`
	Resources         *GuideVersionResources      `json:"resources,omitempty"`
	Variables         []*Variable                 `json:"variables,omitempty"`
}

type CustomConversationAttributeInput struct {
	DivisionIds []string `json:"divisionIds,omitempty"`
	RecordIds   []string `json:"recordIds,omitempty"`
	SchemaId    string   `json:"schemaId,omitempty"`
}

type CustomConversationAttributeOutput struct {
	RecordId string                               `json:"recordId,omitempty"`
	Schema   *ConversationAttributeSchema         `json:"schema,omitempty"`
	Updates  []*CustomConversationAttributeUpdate `json:"updates,omitempty"`
}

type CustomConversationAttributeUpdate struct {
	DateModified string         `json:"dateModified,omitempty"`
	Name         string         `json:"name,omitempty"`
	Value        map[string]any `json:"value,omitempty"`
}

type DataAction struct {
	Description string `json:"description,omitempty"`
	Id          string `json:"id,omitempty"`
	Label       string `json:"label,omitempty"`
	SelfUri     string `json:"selfUri,omitempty"`
}

type Detail struct {
	EntityId   string `json:"entityId,omitempty"`
	EntityName string `json:"entityName,omitempty"`
	ErrorCode  string `json:"errorCode,omitempty"`
	FieldName  string `json:"fieldName,omitempty"`
}

type DiscoveryRequest struct {
	DateEnd    string   `json:"dateEnd,omitempty"`
	DateStart  string   `json:"dateStart,omitempty"`
	Language   string   `json:"language,omitempty"`
	MediaTypes []string `json:"mediaTypes,omitempty"`
	QueueId    string   `json:"queueId,omitempty"`
}

type DiscoveryResponse struct {
	SnapshotId string `json:"snapshotId,omitempty"`
}

type DomainEntityRef struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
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

type GenerateEntryRequest struct {
	RfcName string `json:"rfcName,omitempty"`
}

type GenerateEntryResponse struct {
	RfcName    string `json:"rfcName,omitempty"`
	SnapshotId string `json:"snapshotId,omitempty"`
}

type GenerateGuideContentRequest struct {
	Description string `json:"description,omitempty"`
	Url         string `json:"url,omitempty"`
}

type GeneratedGuideContent struct {
	Instruction string                 `json:"instruction,omitempty"`
	Resources   *GuideVersionResources `json:"resources,omitempty"`
	Variables   []*Variable            `json:"variables,omitempty"`
}

type GetDiscoveryResponse struct {
	ErrorCode      string         `json:"errorCode,omitempty"`
	Items          []*RfcMetadata `json:"items,omitempty"`
	SnapshotId     string         `json:"snapshotId,omitempty"`
	SnapshotStatus string         `json:"snapshotStatus,omitempty"`
}

type GetGenerationResponse struct {
	ErrorCode        string `json:"errorCode,omitempty"`
	GenerationStatus string `json:"generationStatus,omitempty"`
	GuideDraft       string `json:"guideDraft,omitempty"`
	RfcName          string `json:"rfcName,omitempty"`
	SnapshotId       string `json:"snapshotId,omitempty"`
}

type Guide struct {
	DateCreated                  string           `json:"dateCreated,omitempty"`
	DateModified                 string           `json:"dateModified,omitempty"`
	Id                           string           `json:"id,omitempty"`
	LatestProductionReadyVersion *GuideVersionRef `json:"latestProductionReadyVersion,omitempty"`
	LatestSavedVersion           *GuideVersionRef `json:"latestSavedVersion,omitempty"`
	Name                         string           `json:"name,omitempty"`
	SelfUri                      string           `json:"selfUri,omitempty"`
	Source                       string           `json:"source,omitempty"`
	Status                       string           `json:"status,omitempty"`
}

type GuideContentGenerationJob struct {
	Errors       []*ErrorBody           `json:"errors,omitempty"`
	Guide        *AddressableEntityRef  `json:"guide,omitempty"`
	GuideContent *GeneratedGuideContent `json:"guideContent,omitempty"`
	Id           string                 `json:"id,omitempty"`
	SelfUri      string                 `json:"selfUri,omitempty"`
	Status       string                 `json:"status,omitempty"`
}

type GuideEntityListing struct {
	Entities    []*Guide `json:"entities,omitempty"`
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

type GuideJob struct {
	Errors  []*ErrorBody          `json:"errors,omitempty"`
	Guide   *AddressableEntityRef `json:"guide,omitempty"`
	Id      string                `json:"id,omitempty"`
	SelfUri string                `json:"selfUri,omitempty"`
	Status  string                `json:"status,omitempty"`
}

type GuideSessionInputEvent struct {
	InvocationId string                            `json:"invocationId,omitempty"`
	Invocations  []*GuideSessionTurnInvocationData `json:"invocations,omitempty"`
	Mode         string                            `json:"mode,omitempty"`
	Text         string                            `json:"text,omitempty"`
	Type         string                            `json:"type,omitempty"`
}

type GuideSessionMessage struct {
	Content string `json:"content,omitempty"`
	Role    string `json:"role,omitempty"`
}

type GuideSessionTurnInvocationData struct {
	ActionName string `json:"actionName,omitempty"`
	Group      string `json:"group,omitempty"`
	Output     string `json:"output,omitempty"`
}

type GuideSessionTurnInvocationParameters struct {
	Name  string `json:"name,omitempty"`
	Type  string `json:"type,omitempty"`
	Value string `json:"value,omitempty"`
}

type GuideSessionTurnInvocationResponse struct {
	ActionName string                                  `json:"actionName,omitempty"`
	Group      string                                  `json:"group,omitempty"`
	Id         string                                  `json:"id,omitempty"`
	Parameters []*GuideSessionTurnInvocationParameters `json:"parameters,omitempty"`
}

type GuideSessionTurnRequest struct {
	Context           *GuideSessionTurnRequestContext `json:"context,omitempty"`
	ConversationId    string                          `json:"conversationId,omitempty"`
	InputEvent        *GuideSessionInputEvent         `json:"inputEvent,omitempty"`
	InputVariables    []*GuideSessionVariable         `json:"inputVariables,omitempty"`
	KnowledgeSettings *KnowledgeSettings              `json:"knowledgeSettings,omitempty"`
	LanguageCode      string                          `json:"languageCode,omitempty"`
	Version           string                          `json:"version,omitempty"`
}

type GuideSessionTurnRequestContext struct {
	CustomConversationAttributes []*CustomConversationAttributeInput `json:"customConversationAttributes,omitempty"`
	KnowledgeQueryDetected       bool                                `json:"knowledgeQueryDetected,omitempty"`
	Messages                     []*GuideSessionMessage              `json:"messages,omitempty"`
}

type GuideSessionTurnResponse struct {
	Context         *GuideSessionTurnResponseContext      `json:"context,omitempty"`
	InvocationId    string                                `json:"invocationId,omitempty"`
	Invocations     []*GuideSessionTurnInvocationResponse `json:"invocations,omitempty"`
	OutputVariables []*GuideSessionVariable               `json:"outputVariables,omitempty"`
	Response        *GuideSessionTurnResponseData         `json:"response,omitempty"`
	Result          string                                `json:"result,omitempty"`
	Status          string                                `json:"status,omitempty"`
}

type GuideSessionTurnResponseContext struct {
	CustomConversationAttributes []*CustomConversationAttributeOutput `json:"customConversationAttributes,omitempty"`
}

type GuideSessionTurnResponseData struct {
	Text string `json:"text,omitempty"`
}

type GuideSessionVariable struct {
	Name  string `json:"name,omitempty"`
	Value string `json:"value,omitempty"`
}

type GuideVersion struct {
	DateCreated       string                      `json:"dateCreated,omitempty"`
	DateModified      string                      `json:"dateModified,omitempty"`
	Guide             *AddressableEntityRef       `json:"guide,omitempty"`
	Instruction       string                      `json:"instruction,omitempty"`
	KnowledgeSettings *AuthoringKnowledgeSettings `json:"knowledgeSettings,omitempty"`
	Resources         *GuideVersionResources      `json:"resources,omitempty"`
	SelfUri           string                      `json:"selfUri,omitempty"`
	State             string                      `json:"state,omitempty"`
	Variables         []*Variable                 `json:"variables,omitempty"`
	Version           string                      `json:"version,omitempty"`
}

type GuideVersionPublish struct {
	State string `json:"state,omitempty"`
}

type GuideVersionPublishJob struct {
	Errors       []*ErrorBody          `json:"errors,omitempty"`
	Guide        *AddressableEntityRef `json:"guide,omitempty"`
	GuideVersion *GuideVersion         `json:"guideVersion,omitempty"`
	Id           string                `json:"id,omitempty"`
	SelfUri      string                `json:"selfUri,omitempty"`
	Status       string                `json:"status,omitempty"`
}

type GuideVersionPublishJobRequest struct {
	GuideVersion *GuideVersionPublish `json:"guideVersion,omitempty"`
}

type GuideVersionRef struct {
	SelfUri string `json:"selfUri,omitempty"`
	Version string `json:"version,omitempty"`
}

type GuideVersionResources struct {
	DataActions []*DataAction `json:"dataActions,omitempty"`
}

type KnowledgeSettings struct {
	Description   string `json:"description,omitempty"`
	KnowledgeId   string `json:"knowledgeId,omitempty"`
	KnowledgeType string `json:"knowledgeType,omitempty"`
}

type Limit struct {
	Key       string `json:"key,omitempty"`
	Namespace string `json:"namespace,omitempty"`
	Value     int64  `json:"value,omitempty"`
}

type ListValues struct {
}

type RfcMetadata struct {
	ConversationCount int    `json:"conversationCount,omitempty"`
	RfcName           string `json:"rfcName,omitempty"`
}

type SummarySetting struct {
	CustomEntities     []*SummarySettingCustomEntity    `json:"customEntities,omitempty"`
	DateCreated        string                           `json:"dateCreated,omitempty"`
	DateModified       string                           `json:"dateModified,omitempty"`
	Format             string                           `json:"format,omitempty"`
	Id                 string                           `json:"id,omitempty"`
	IntegrationId      string                           `json:"integrationId,omitempty"`
	InteractionType    string                           `json:"interactionType,omitempty"`
	Language           string                           `json:"language,omitempty"`
	MaskPII            *SummarySettingPII               `json:"maskPII,omitempty"`
	Name               string                           `json:"name,omitempty"`
	ParticipantLabels  *SummarySettingParticipantLabels `json:"participantLabels,omitempty"`
	PredefinedInsights []string                         `json:"predefinedInsights,omitempty"`
	Prompt             string                           `json:"prompt,omitempty"`
	SelfUri            string                           `json:"selfUri,omitempty"`
	ServiceType        string                           `json:"serviceType,omitempty"`
	SettingType        string                           `json:"settingType,omitempty"`
	SummaryType        string                           `json:"summaryType,omitempty"`
	TimeoutDuration    int                              `json:"timeoutDuration,omitempty"`
}

type SummarySettingCustomEntity struct {
	Description string `json:"description,omitempty"`
	Label       string `json:"label,omitempty"`
}

type SummarySettingEntityListing struct {
	Entities    []*SummarySetting `json:"entities,omitempty"`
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

type SummarySettingPII struct {
	All bool `json:"all,omitempty"`
}

type SummarySettingParticipantLabels struct {
	External     string `json:"external,omitempty"`
	Internal     string `json:"internal,omitempty"`
	VirtualAgent string `json:"virtualAgent,omitempty"`
}

type SummarySettingWithTranscript struct {
	SummaryPreviewSessionId string          `json:"summaryPreviewSessionId,omitempty"`
	SummarySetting          *SummarySetting `json:"summarySetting,omitempty"`
	Transcript              string          `json:"transcript,omitempty"`
}

type UpdateAgenticVirtualAgent struct {
	ImageUri string `json:"imageUri,omitempty"`
	Name     string `json:"name,omitempty"`
}

type UpdateAgenticVirtualAgentVersion struct {
	Definition *AgenticVirtualAgentVersionDefinition `json:"definition,omitempty"`
}

type UpdateGuide struct {
	Name string `json:"name,omitempty"`
}

type UpdateGuideVersion struct {
	Instruction       string                      `json:"instruction,omitempty"`
	KnowledgeSettings *AuthoringKnowledgeSettings `json:"knowledgeSettings,omitempty"`
	Resources         *GuideVersionResources      `json:"resources,omitempty"`
	Variables         []*Variable                 `json:"variables,omitempty"`
}

type UploadUrlRequest struct {
	ContentMd5              string `json:"contentMd5,omitempty"`
	ContentType             string `json:"contentType,omitempty"`
	FileName                string `json:"fileName,omitempty"`
	ServerSideEncryption    string `json:"serverSideEncryption,omitempty"`
	SignedUrlTimeoutSeconds int    `json:"signedUrlTimeoutSeconds,omitempty"`
}

type UploadUrlResponse struct {
	Headers   map[string]any `json:"headers,omitempty"`
	UploadKey string         `json:"uploadKey,omitempty"`
	Url       string         `json:"url,omitempty"`
}

type Variable struct {
	CustomConversationAttributes []*ConversationAttribute `json:"customConversationAttributes,omitempty"`
	Description                  string                   `json:"description,omitempty"`
	ListValues                   *ListValues              `json:"listValues,omitempty"`
	ListVariables                []*Variable              `json:"listVariables,omitempty"`
	Name                         string                   `json:"name,omitempty"`
	Scope                        string                   `json:"scope,omitempty"`
	Type                         string                   `json:"type,omitempty"`
	Validation                   *VariableValidation      `json:"validation,omitempty"`
}

type VariableValidation struct {
}
