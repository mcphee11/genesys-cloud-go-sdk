package agentcopilot

type AnswerGenerationConfig struct {
	Enabled bool `json:"enabled"`
}

type AutoSearchConfig struct {
	Type *string `json:"type,omitempty"`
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

type EmailSummaryGenerationConfig struct {
	Enabled        bool                        `json:"enabled"`
	SummarySetting *EmailSummarySettingsEntity `json:"summarySetting,omitempty"`
}

type EmailSummarySettingsEntity struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type Fallback struct {
	Actions []*CopilotFallbackAction `json:"actions,omitempty"`
	Enabled *bool                    `json:"enabled,omitempty"`
}

type FeatureSupport struct {
	Details      *string `json:"details,omitempty"`
	Feature      *string `json:"feature,omitempty"`
	SupportLevel *string `json:"supportLevel,omitempty"`
}

type KnowledgeAnswerConfig struct {
	Enabled bool `json:"enabled"`
}

type LanguageSupportInfoRecord struct {
	FeatureSupport []*FeatureSupport `json:"featureSupport,omitempty"`
	Language       *string           `json:"language,omitempty"`
}

type LanguageSupportResponse struct {
	Languages []*LanguageSupportInfoRecord `json:"languages,omitempty"`
}

type ManualSearchConfig struct {
	AnswerGeneration             *bool `json:"answerGeneration,omitempty"`
	ArticlesWithAnswerHighlights *bool `json:"articlesWithAnswerHighlights,omitempty"`
}

type ModelConfig struct {
	UseLatestModel bool `json:"useLatestModel"`
}

type NluConfig struct {
	Domain                    *CopilotNluDomain `json:"domain"`
	IntentConfidenceThreshold float32           `json:"intentConfidenceThreshold"`
}

type OnDemandSummaryConfig struct {
	Enabled bool `json:"enabled"`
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

type WrapupCodePredictionConfig struct {
	Enabled bool `json:"enabled"`
}
