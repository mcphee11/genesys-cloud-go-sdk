package assistantcopilotvariations

type AddressableEntityRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type AnswerGenerationConfig struct {
	Enabled bool `json:"enabled,omitempty"`
}

type AssistantCopilotVariation struct {
	Copilot                   *Copilot                   `json:"copilot,omitempty"`
	CreatedBy                 *UserReference             `json:"createdBy,omitempty"`
	DateCreated               string                     `json:"dateCreated,omitempty"`
	DateModified              string                     `json:"dateModified,omitempty"`
	GoogleDialogflowConfig    *GoogleDialogflowConfig    `json:"googleDialogflowConfig,omitempty"`
	Id                        string                     `json:"id,omitempty"`
	KnowledgeSuggestionConfig *KnowledgeSuggestionConfig `json:"knowledgeSuggestionConfig,omitempty"`
	ModifiedBy                *UserReference             `json:"modifiedBy,omitempty"`
	Name                      string                     `json:"name,omitempty"`
	SelfUri                   string                     `json:"selfUri,omitempty"`
	State                     string                     `json:"state,omitempty"`
	TranscriptionConfig       *TranscriptionConfig       `json:"transcriptionConfig,omitempty"`
	VariationParent           *AddressableEntityRef      `json:"variationParent,omitempty"`
}

type AssistantCopilotVariationListing struct {
	Entities    []*AssistantCopilotVariation `json:"entities,omitempty"`
	NextUri     string                       `json:"nextUri,omitempty"`
	PreviousUri string                       `json:"previousUri,omitempty"`
	SelfUri     string                       `json:"selfUri,omitempty"`
}

type AutoSearchConfig struct {
	Type string `json:"type,omitempty"`
}

type ConversationProfile struct {
	LanguageCode string `json:"languageCode,omitempty"`
	Name         string `json:"name,omitempty"`
}

type Copilot struct {
	AnswerGenerationConfig       *AnswerGenerationConfig       `json:"answerGenerationConfig,omitempty"`
	AutoSearchConfig             *AutoSearchConfig             `json:"autoSearchConfig,omitempty"`
	DefaultLanguage              string                        `json:"defaultLanguage,omitempty"`
	EmailSummaryGenerationConfig *EmailSummaryGenerationConfig `json:"emailSummaryGenerationConfig,omitempty"`
	Enabled                      bool                          `json:"enabled,omitempty"`
	KnowledgeAnswerConfig        *KnowledgeAnswerConfig        `json:"knowledgeAnswerConfig,omitempty"`
	LiveOnQueue                  bool                          `json:"liveOnQueue,omitempty"`
	ManualSearchConfig           *ManualSearchConfig           `json:"manualSearchConfig,omitempty"`
	NluConfig                    *NluConfig                    `json:"nluConfig,omitempty"`
	NluEngineType                string                        `json:"nluEngineType,omitempty"`
	RuleEngineConfig             *RuleEngineConfig             `json:"ruleEngineConfig,omitempty"`
	SelfUri                      string                        `json:"selfUri,omitempty"`
	SummaryGenerationConfig      *SummaryGenerationConfig      `json:"summaryGenerationConfig,omitempty"`
	WrapupCodePredictionConfig   *WrapupCodePredictionConfig   `json:"wrapupCodePredictionConfig,omitempty"`
}

type CopilotAction struct {
	ActionType string         `json:"actionType,omitempty"`
	Attributes map[string]any `json:"attributes,omitempty"`
}

type CopilotCondition struct {
	ConditionType   string   `json:"conditionType,omitempty"`
	ConditionValues []string `json:"conditionValues,omitempty"`
}

type CopilotFallbackAction struct {
	ActionType string         `json:"actionType,omitempty"`
	Attributes map[string]any `json:"attributes,omitempty"`
}

type CopilotNluDomain struct {
	Id               string                   `json:"id,omitempty"`
	SelfUri          string                   `json:"selfUri,omitempty"`
	UseLatestVersion bool                     `json:"useLatestVersion,omitempty"`
	Version          *CopilotNluDomainVersion `json:"version,omitempty"`
}

type CopilotNluDomainVersion struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type CopilotRule struct {
	Actions    []*CopilotAction    `json:"actions,omitempty"`
	Conditions []*CopilotCondition `json:"conditions,omitempty"`
}

type EmailSummaryGenerationConfig struct {
	Enabled        bool                        `json:"enabled,omitempty"`
	SummarySetting *EmailSummarySettingsEntity `json:"summarySetting,omitempty"`
}

type EmailSummarySettingsEntity struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type Fallback struct {
	Actions []*CopilotFallbackAction `json:"actions,omitempty"`
	Enabled bool                     `json:"enabled,omitempty"`
}

type GoogleDialogflowConfig struct {
	ConversationProfiles []*ConversationProfile `json:"conversationProfiles,omitempty"`
	IntegrationId        string                 `json:"integrationId,omitempty"`
}

type KnowledgeAnswerConfig struct {
	Enabled bool `json:"enabled,omitempty"`
}

type KnowledgeBaseReference struct {
	ContentSearchEnabled bool   `json:"contentSearchEnabled,omitempty"`
	Id                   string `json:"id,omitempty"`
	LanguageCode         string `json:"languageCode,omitempty"`
	SelfUri              string `json:"selfUri,omitempty"`
}

type KnowledgeBaseWithDialectReference struct {
	Id           string `json:"id,omitempty"`
	LanguageCode string `json:"languageCode,omitempty"`
	SelfUri      string `json:"selfUri,omitempty"`
}

type KnowledgeSuggestionConfig struct {
	KnowledgeBase            *KnowledgeBaseReference              `json:"knowledgeBase,omitempty"`
	KnowledgeBases           []*KnowledgeBaseWithDialectReference `json:"knowledgeBases,omitempty"`
	ReceiveSegmentedArticles bool                                 `json:"receiveSegmentedArticles,omitempty"`
	VendorName               string                               `json:"vendorName,omitempty"`
}

type ManualSearchConfig struct {
	AnswerGeneration             bool `json:"answerGeneration,omitempty"`
	ArticlesWithAnswerHighlights bool `json:"articlesWithAnswerHighlights,omitempty"`
}

type ModelConfig struct {
	UseLatestModel bool `json:"useLatestModel,omitempty"`
}

type NluConfig struct {
	Domain                    *CopilotNluDomain `json:"domain,omitempty"`
	IntentConfidenceThreshold float32           `json:"intentConfidenceThreshold,omitempty"`
}

type OnDemandSummaryConfig struct {
	Enabled bool `json:"enabled,omitempty"`
}

type RuleConfig struct {
	Enabled bool         `json:"enabled,omitempty"`
	Id      string       `json:"id,omitempty"`
	Rule    *CopilotRule `json:"rule,omitempty"`
}

type RuleEngineConfig struct {
	Fallback *Fallback     `json:"fallback,omitempty"`
	Rules    []*RuleConfig `json:"rules,omitempty"`
}

type SummaryGenerationConfig struct {
	Enabled               bool                   `json:"enabled,omitempty"`
	ModelConfig           *ModelConfig           `json:"modelConfig,omitempty"`
	OnDemandSummaryConfig *OnDemandSummaryConfig `json:"onDemandSummaryConfig,omitempty"`
	RetentionSeconds      int                    `json:"retentionSeconds,omitempty"`
	SummarySetting        *SummarySettingEntity  `json:"summarySetting,omitempty"`
}

type SummarySettingEntity struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type TranscriptionConfig struct {
	VendorName string `json:"vendorName,omitempty"`
}

type UserReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WrapupCodePredictionConfig struct {
	Enabled bool `json:"enabled,omitempty"`
}
