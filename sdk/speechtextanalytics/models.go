package speechtextanalytics

type AddressableEntityRef struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type BaseProgramEntity struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type BaseTopicEntitiy struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type CategoriesEntityListing struct {
	Entities    []*StaCategory `json:"entities,omitempty"`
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

type CategoryRequest struct {
	Criteria        *Operand `json:"criteria"`
	Description     *string  `json:"description,omitempty"`
	InteractionType string   `json:"interactionType"`
	Name            string   `json:"name"`
}

type CommunicationTranslation struct {
	CommunicationId string                   `json:"communicationId"`
	Transcripts     []*TranscriptTranslation `json:"transcripts"`
}

type CommunicationTranslationList struct {
	Entities []*CommunicationTranslation `json:"entities,omitempty"`
}

type ConversationCategoriesEntityListing struct {
	Entities    []*ConversationCategory `json:"entities,omitempty"`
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

type ConversationCategory struct {
	Criteria        *Operand `json:"criteria,omitempty"`
	Description     *string  `json:"description,omitempty"`
	Id              *string  `json:"id,omitempty"`
	InteractionType *string  `json:"interactionType,omitempty"`
	Name            *string  `json:"name,omitempty"`
}

type ConversationInsight struct {
	Description *string `json:"description,omitempty"`
	Outcome     *string `json:"outcome,omitempty"`
	Title       *string `json:"title,omitempty"`
	Type        *string `json:"type,omitempty"`
}

type ConversationMetrics struct {
	Conversation        *AddressableEntityRef `json:"conversation,omitempty"`
	EmpathyScores       []*EmpathyScore       `json:"empathyScores,omitempty"`
	ParticipantMetrics  *ParticipantMetrics   `json:"participantMetrics,omitempty"`
	SentimentScore      *float64              `json:"sentimentScore,omitempty"`
	SentimentTrend      *float64              `json:"sentimentTrend,omitempty"`
	SentimentTrendClass *string               `json:"sentimentTrendClass,omitempty"`
}

type CreateReprocessJobRequest struct {
	DateEnd     string   `json:"dateEnd"`
	DateStart   string   `json:"dateStart"`
	Description *string  `json:"description,omitempty"`
	Dialects    []string `json:"dialects,omitempty"`
	MediaTypes  []string `json:"mediaTypes"`
	Name        string   `json:"name"`
	Programs    []string `json:"programs"`
}

type DeleteProgramResponse struct {
	Id            *string               `json:"id,omitempty"`
	SelfUri       *string               `json:"selfUri,omitempty"`
	TopicLinksJob *AddressableEntityRef `json:"topicLinksJob,omitempty"`
}

type DictionaryFeedback struct {
	BoostValue          *float32                           `json:"boostValue,omitempty"`
	CreatedBy           *UserReference                     `json:"createdBy,omitempty"`
	DateCreated         *string                            `json:"dateCreated,omitempty"`
	DateModified        *string                            `json:"dateModified,omitempty"`
	Dialect             string                             `json:"dialect"`
	DisplayAs           *string                            `json:"displayAs,omitempty"`
	ExamplePhrases      []*DictionaryFeedbackExamplePhrase `json:"examplePhrases,omitempty"`
	Id                  *string                            `json:"id,omitempty"`
	InvalidReason       *string                            `json:"invalidReason,omitempty"`
	ModifiedBy          *UserReference                     `json:"modifiedBy,omitempty"`
	SelfUri             *string                            `json:"selfUri,omitempty"`
	SoundsLike          []string                           `json:"soundsLike,omitempty"`
	Source              *string                            `json:"source,omitempty"`
	Status              *string                            `json:"status,omitempty"`
	Term                string                             `json:"term"`
	TranscriptionEngine *string                            `json:"transcriptionEngine,omitempty"`
}

type DictionaryFeedbackEntityListing struct {
	Entities  []*ListedDictionaryFeedback `json:"entities,omitempty"`
	NextUri   *string                     `json:"nextUri,omitempty"`
	PageCount *int                        `json:"pageCount,omitempty"`
	PageSize  *int                        `json:"pageSize,omitempty"`
	SelfUri   *string                     `json:"selfUri,omitempty"`
	Total     *int                        `json:"total,omitempty"`
}

type DictionaryFeedbackExamplePhrase struct {
	Phrase string  `json:"phrase"`
	Source *string `json:"source,omitempty"`
}

type EmpathyScore struct {
	Score  *float64 `json:"score,omitempty"`
	UserId *string  `json:"userId,omitempty"`
}

type EngineIntegration struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type EntityListing struct {
	Entities []map[string]any `json:"entities,omitempty"`
}

type GenAIPhrasesJob struct {
	AiGeneratedPhrases []string              `json:"aiGeneratedPhrases,omitempty"`
	CreatedBy          *AddressableEntityRef `json:"createdBy,omitempty"`
	DateCreated        *string               `json:"dateCreated,omitempty"`
	DateModified       *string               `json:"dateModified,omitempty"`
	Id                 *string               `json:"id,omitempty"`
	SelfUri            *string               `json:"selfUri,omitempty"`
	State              *string               `json:"state,omitempty"`
}

type GenAIPhrasesJobRequest struct {
	Topic *GenAIPhrasesJobTopic `json:"topic"`
}

type GenAIPhrasesJobTopic struct {
	Description *string  `json:"description,omitempty"`
	Dialect     string   `json:"dialect"`
	Name        string   `json:"name"`
	Phrases     []string `json:"phrases,omitempty"`
}

type GenAIPhrasesJobs struct {
	Action       *string               `json:"action,omitempty"`
	CreatedBy    *AddressableEntityRef `json:"createdBy,omitempty"`
	DateCreated  *string               `json:"dateCreated,omitempty"`
	DateModified *string               `json:"dateModified,omitempty"`
	EntityType   *string               `json:"entityType,omitempty"`
	Id           *string               `json:"id,omitempty"`
	SelfUri      *string               `json:"selfUri,omitempty"`
	State        *string               `json:"state,omitempty"`
}

type GeneralProgramJob struct {
	CreatedBy    *AddressableEntityRef `json:"createdBy,omitempty"`
	DateCreated  *string               `json:"dateCreated,omitempty"`
	DateModified *string               `json:"dateModified,omitempty"`
	Id           *string               `json:"id,omitempty"`
	SelfUri      *string               `json:"selfUri,omitempty"`
	State        *string               `json:"state,omitempty"`
}

type GeneralProgramJobRequest struct {
	Dialect string  `json:"dialect"`
	Mode    *string `json:"mode,omitempty"`
}

type GeneralTopic struct {
	Name *string `json:"name,omitempty"`
}

type GeneralTopicsEntityListing struct {
	Entities []*GeneralTopic `json:"entities,omitempty"`
}

type InfixOperator struct {
	OperatorPosition *OperatorPosition `json:"operatorPosition,omitempty"`
	OperatorType     string            `json:"operatorType"`
}

type InsightsSettingsRequest struct {
	Enabled bool `json:"enabled"`
}

type ListedDictionaryFeedback struct {
	BoostValue          *float32       `json:"boostValue,omitempty"`
	CreatedBy           *UserReference `json:"createdBy,omitempty"`
	DateCreated         *string        `json:"dateCreated,omitempty"`
	DateModified        *string        `json:"dateModified,omitempty"`
	Dialect             string         `json:"dialect"`
	DisplayAs           *string        `json:"displayAs,omitempty"`
	Id                  *string        `json:"id,omitempty"`
	InvalidReason       *string        `json:"invalidReason,omitempty"`
	ModifiedBy          *UserReference `json:"modifiedBy,omitempty"`
	SelfUri             *string        `json:"selfUri,omitempty"`
	Source              *string        `json:"source,omitempty"`
	Status              *string        `json:"status,omitempty"`
	Term                string         `json:"term"`
	TranscriptionEngine *string        `json:"transcriptionEngine,omitempty"`
}

type ListedProgram struct {
	DateModified *string               `json:"dateModified,omitempty"`
	Description  *string               `json:"description,omitempty"`
	Id           *string               `json:"id,omitempty"`
	ModifiedBy   *AddressableEntityRef `json:"modifiedBy,omitempty"`
	Name         *string               `json:"name,omitempty"`
	Published    *bool                 `json:"published,omitempty"`
	SelfUri      *string               `json:"selfUri,omitempty"`
	Tags         []string              `json:"tags,omitempty"`
	TopicsCount  *int                  `json:"topicsCount,omitempty"`
}

type ListedTopic struct {
	DateModified  *string               `json:"dateModified,omitempty"`
	Description   *string               `json:"description,omitempty"`
	Dialect       *string               `json:"dialect,omitempty"`
	Id            *string               `json:"id,omitempty"`
	MatchingType  *string               `json:"matchingType,omitempty"`
	ModifiedBy    *AddressableEntityRef `json:"modifiedBy,omitempty"`
	Name          *string               `json:"name,omitempty"`
	Participants  *string               `json:"participants,omitempty"`
	PhrasesCount  *int                  `json:"phrasesCount,omitempty"`
	ProgramsCount *int                  `json:"programsCount,omitempty"`
	Published     *bool                 `json:"published,omitempty"`
	SelfUri       *string               `json:"selfUri,omitempty"`
	Strictness    *int                  `json:"strictness,omitempty"`
	Tags          []string              `json:"tags,omitempty"`
}

type Operand struct {
	DigitalWordsPosition *OperandPosition `json:"digitalWordsPosition,omitempty"`
	InfixOperator        *InfixOperator   `json:"infixOperator,omitempty"`
	Inverted             *bool            `json:"inverted,omitempty"`
	Occurrence           *int             `json:"occurrence,omitempty"`
	Operands             []*Operand       `json:"operands,omitempty"`
	Term                 *Term            `json:"term,omitempty"`
	TopicId              *string          `json:"topicId,omitempty"`
	Type                 string           `json:"type"`
	VoiceSecondsPosition *OperandPosition `json:"voiceSecondsPosition,omitempty"`
}

type OperandPosition struct {
	EndingPositionDirection   *string `json:"endingPositionDirection,omitempty"`
	EndingPositionValue       *int    `json:"endingPositionValue,omitempty"`
	StartingPositionDirection *string `json:"startingPositionDirection,omitempty"`
	StartingPositionValue     *int    `json:"startingPositionValue,omitempty"`
}

type OperatorPosition struct {
	DigitalWordsPosition *int `json:"digitalWordsPosition,omitempty"`
	VoiceSecondsPosition *int `json:"voiceSecondsPosition,omitempty"`
}

type ParticipantMetrics struct {
	AcdDurationPercentage      *float64 `json:"acdDurationPercentage,omitempty"`
	AgentDurationPercentage    *float64 `json:"agentDurationPercentage,omitempty"`
	CustomerDurationPercentage *float64 `json:"customerDurationPercentage,omitempty"`
	IvrDurationPercentage      *float64 `json:"ivrDurationPercentage,omitempty"`
	OtherDurationPercentage    *float64 `json:"otherDurationPercentage,omitempty"`
	OvertalkCount              *int     `json:"overtalkCount,omitempty"`
	OvertalkDurationPercentage *float64 `json:"overtalkDurationPercentage,omitempty"`
	SilenceDurationPercentage  *float64 `json:"silenceDurationPercentage,omitempty"`
}

type Phrase struct {
	IsAIGenerated *bool   `json:"isAIGenerated,omitempty"`
	Sentiment     *string `json:"sentiment,omitempty"`
	Strictness    *int    `json:"strictness,omitempty"`
	Text          string  `json:"text"`
}

type PhraseTranslation struct {
	ParticipantPurpose string `json:"participantPurpose"`
	StartTimeMs        int64  `json:"startTimeMs"`
	TranslatedText     string `json:"translatedText"`
}

type ProcessingSettingsRequest struct {
	AgentEmpathyAnalysisEnabled *bool `json:"agentEmpathyAnalysisEnabled,omitempty"`
	SentimentAnalysisEnabled    *bool `json:"sentimentAnalysisEnabled,omitempty"`
}

type Program struct {
	DateModified  *string               `json:"dateModified,omitempty"`
	DatePublished *string               `json:"datePublished,omitempty"`
	Description   *string               `json:"description,omitempty"`
	Id            *string               `json:"id,omitempty"`
	ModifiedBy    *AddressableEntityRef `json:"modifiedBy,omitempty"`
	Name          *string               `json:"name,omitempty"`
	Published     *bool                 `json:"published,omitempty"`
	PublishedBy   *AddressableEntityRef `json:"publishedBy,omitempty"`
	SelfUri       *string               `json:"selfUri,omitempty"`
	Tags          []string              `json:"tags,omitempty"`
	TopicLinksJob *AddressableEntityRef `json:"topicLinksJob,omitempty"`
	Topics        []*BaseTopicEntitiy   `json:"topics,omitempty"`
}

type ProgramInsightsSettings struct {
	Enabled *bool              `json:"enabled,omitempty"`
	Program *BaseProgramEntity `json:"program,omitempty"`
}

type ProgramInsightsSettingsEntityListing struct {
	Entities    []*ProgramInsightsSettings `json:"entities,omitempty"`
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

type ProgramJob struct {
	CreatedBy    *AddressableEntityRef `json:"createdBy,omitempty"`
	DateCreated  *string               `json:"dateCreated,omitempty"`
	DateModified *string               `json:"dateModified,omitempty"`
	Id           *string               `json:"id,omitempty"`
	Programs     []*BaseProgramEntity  `json:"programs,omitempty"`
	SelfUri      *string               `json:"selfUri,omitempty"`
	State        *string               `json:"state,omitempty"`
}

type ProgramJobRequest struct {
	ProgramIds []string `json:"programIds"`
}

type ProgramMappingsRequest struct {
	FlowIds  []string `json:"flowIds"`
	QueueIds []string `json:"queueIds"`
}

type ProgramProcessingSettings struct {
	AgentEmpathyAnalysisEnabled *bool              `json:"agentEmpathyAnalysisEnabled,omitempty"`
	Program                     *BaseProgramEntity `json:"program,omitempty"`
	SentimentAnalysisEnabled    *bool              `json:"sentimentAnalysisEnabled,omitempty"`
}

type ProgramProcessingSettingsEntityListing struct {
	Entities    []*ProgramProcessingSettings `json:"entities,omitempty"`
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

type ProgramProcessingSettingsPatchResponse struct {
	AgentEmpathyAnalysisEnabled *bool              `json:"agentEmpathyAnalysisEnabled,omitempty"`
	Program                     *BaseProgramEntity `json:"program,omitempty"`
	SentimentAnalysisEnabled    *bool              `json:"sentimentAnalysisEnabled,omitempty"`
}

type ProgramRequest struct {
	Description *string  `json:"description,omitempty"`
	Name        string   `json:"name"`
	Tags        []string `json:"tags,omitempty"`
	TopicIds    []string `json:"topicIds,omitempty"`
}

type ProgramTopicLinksJob struct {
	CreatedBy    *AddressableEntityRef `json:"createdBy,omitempty"`
	DateCreated  *string               `json:"dateCreated,omitempty"`
	DateModified *string               `json:"dateModified,omitempty"`
	Id           *string               `json:"id,omitempty"`
	ProgramId    *string               `json:"programId,omitempty"`
	SelfUri      *string               `json:"selfUri,omitempty"`
	State        *string               `json:"state,omitempty"`
}

type ProgramTranscriptionEngine struct {
	Dialects          []string           `json:"dialects,omitempty"`
	Engine            *string            `json:"engine,omitempty"`
	EngineIntegration *EngineIntegration `json:"engineIntegration,omitempty"`
}

type ProgramTranscriptionEngines struct {
	DateModified         *string                       `json:"dateModified,omitempty"`
	Id                   *string                       `json:"id,omitempty"`
	ModifiedBy           *AddressableEntityRef         `json:"modifiedBy,omitempty"`
	Program              *BaseProgramEntity            `json:"program,omitempty"`
	SelfUri              *string                       `json:"selfUri,omitempty"`
	TranscriptionEngines []*ProgramTranscriptionEngine `json:"transcriptionEngines,omitempty"`
}

type ProgramsEntityListing struct {
	Entities  []*ListedProgram `json:"entities,omitempty"`
	NextUri   *string          `json:"nextUri,omitempty"`
	PageCount *int             `json:"pageCount,omitempty"`
	PageSize  *int             `json:"pageSize,omitempty"`
	SelfUri   *string          `json:"selfUri,omitempty"`
	Total     *int             `json:"total,omitempty"`
}

type ReprocessInteractionsByJobIdResponse struct {
	Url *string `json:"url,omitempty"`
}

type ReprocessJobEntityListingResponse struct {
	Entities    []*ReprocessJobResponse `json:"entities,omitempty"`
	FirstUri    *string                 `json:"firstUri,omitempty"`
	LastUri     *string                 `json:"lastUri,omitempty"`
	NextUri     *string                 `json:"nextUri,omitempty"`
	PageCount   *int                    `json:"pageCount,omitempty"`
	PageNumber  *int                    `json:"pageNumber,omitempty"`
	PageSize    *int                    `json:"pageSize,omitempty"`
	PreviousUri *string                 `json:"previousUri,omitempty"`
	QueueTotal  int                     `json:"queueTotal"`
	SelfUri     *string                 `json:"selfUri,omitempty"`
	Total       *int64                  `json:"total,omitempty"`
}

type ReprocessJobResponse struct {
	CreatedBy                  *AddressableEntityRef `json:"createdBy"`
	DateCreated                string                `json:"dateCreated"`
	DateEnd                    string                `json:"dateEnd"`
	DateStart                  string                `json:"dateStart"`
	Description                *string               `json:"description,omitempty"`
	Dialects                   []string              `json:"dialects,omitempty"`
	FailedInteractionsCount    int                   `json:"failedInteractionsCount"`
	Id                         *string               `json:"id,omitempty"`
	JobStatus                  string                `json:"jobStatus"`
	MediaTypes                 []string              `json:"mediaTypes"`
	Name                       *string               `json:"name,omitempty"`
	ProcessedInteractionsCount int                   `json:"processedInteractionsCount"`
	Programs                   []string              `json:"programs"`
	QueueOrder                 *int                  `json:"queueOrder,omitempty"`
	SelfUri                    *string               `json:"selfUri,omitempty"`
	TotalInteractionsCount     *int                  `json:"totalInteractionsCount,omitempty"`
}

type SegmentUrl struct {
	Recording *AddressableEntityRef `json:"recording,omitempty"`
	Url       *string               `json:"url,omitempty"`
}

type SentimentData struct {
	Insights   *SentimentInsights `json:"insights,omitempty"`
	MediaType  *string            `json:"mediaType,omitempty"`
	Score      *float64           `json:"score,omitempty"`
	Sentiments []*SentimentItem   `json:"sentiments,omitempty"`
	Trend      *float64           `json:"trend,omitempty"`
	TrendClass *string            `json:"trendClass,omitempty"`
}

type SentimentFeedback struct {
	CreatedBy     *AddressableEntityRef `json:"createdBy,omitempty"`
	DateCreated   *string               `json:"dateCreated,omitempty"`
	Dialect       string                `json:"dialect"`
	FeedbackValue string                `json:"feedbackValue"`
	Id            *string               `json:"id,omitempty"`
	Phrase        string                `json:"phrase"`
}

type SentimentFeedbackEntityListing struct {
	Entities []*SentimentFeedback `json:"entities,omitempty"`
}

type SentimentInsightEntry struct {
	Description string `json:"description"`
	Title       string `json:"title"`
}

type SentimentInsights struct {
	NegativeSentimentReasons []*SentimentInsightEntry `json:"negativeSentimentReasons,omitempty"`
	PositiveSentimentReasons []*SentimentInsightEntry `json:"positiveSentimentReasons,omitempty"`
}

type SentimentItem struct {
	Duration     *SentimentItemDuration `json:"duration,omitempty"`
	Offset       *SentimentItemOffset   `json:"offset,omitempty"`
	Phrase       *string                `json:"phrase,omitempty"`
	Score        *float64               `json:"score,omitempty"`
	StartTimeMs  *int64                 `json:"startTimeMs,omitempty"`
	TranscriptId *string                `json:"transcriptId,omitempty"`
	Type         *string                `json:"type,omitempty"`
}

type SentimentItemDuration struct {
	CharacterCount *int `json:"characterCount,omitempty"`
	Milliseconds   *int `json:"milliseconds,omitempty"`
	WordCount      *int `json:"wordCount,omitempty"`
}

type SentimentItemOffset struct {
	CharacterCount *int `json:"characterCount,omitempty"`
	WordCount      *int `json:"wordCount,omitempty"`
}

type SpeechTextAnalyticsConversationSummary struct {
	AgentId         *string                            `json:"agentId,omitempty"`
	CommunicationId *string                            `json:"communicationId,omitempty"`
	DateCreated     *string                            `json:"dateCreated,omitempty"`
	Generated       *bool                              `json:"generated,omitempty"`
	Insights        []*ConversationInsight             `json:"insights,omitempty"`
	Labels          []*SpeechTextAnalyticsSummaryLabel `json:"labels,omitempty"`
	Language        *string                            `json:"language,omitempty"`
	MediaType       *string                            `json:"mediaType,omitempty"`
	SourceId        *string                            `json:"sourceId,omitempty"`
	Summary         *string                            `json:"summary,omitempty"`
	SummaryId       *string                            `json:"summaryId,omitempty"`
	SummaryType     *string                            `json:"summaryType,omitempty"`
}

type SpeechTextAnalyticsConversationSummaryListing struct {
	Entities []*SpeechTextAnalyticsConversationSummary `json:"entities,omitempty"`
}

type SpeechTextAnalyticsSettingsRequest struct {
	AgentEmpathyEnabled  *bool    `json:"agentEmpathyEnabled,omitempty"`
	DefaultProgramId     *string  `json:"defaultProgramId,omitempty"`
	ExpectedDialects     []string `json:"expectedDialects,omitempty"`
	TextAnalyticsEnabled *bool    `json:"textAnalyticsEnabled,omitempty"`
}

type SpeechTextAnalyticsSettingsResponse struct {
	AgentEmpathyEnabled  *bool                 `json:"agentEmpathyEnabled,omitempty"`
	DefaultProgram       *AddressableEntityRef `json:"defaultProgram,omitempty"`
	ExpectedDialects     []string              `json:"expectedDialects,omitempty"`
	TextAnalyticsEnabled *bool                 `json:"textAnalyticsEnabled,omitempty"`
}

type SpeechTextAnalyticsSummaryLabel struct {
	Description *string `json:"description,omitempty"`
	Name        *string `json:"name,omitempty"`
	Type        *string `json:"type,omitempty"`
}

type StaCategory struct {
	CreatedBy       *AddressableEntityRef `json:"createdBy,omitempty"`
	Criteria        *Operand              `json:"criteria"`
	DateCreated     *string               `json:"dateCreated,omitempty"`
	DateModified    *string               `json:"dateModified,omitempty"`
	Description     *string               `json:"description,omitempty"`
	Id              *string               `json:"id,omitempty"`
	InteractionType string                `json:"interactionType"`
	ModifiedBy      *AddressableEntityRef `json:"modifiedBy,omitempty"`
	Name            *string               `json:"name,omitempty"`
	SelfUri         *string               `json:"selfUri,omitempty"`
}

type SupportedDialectsEntityListing struct {
	Entities []*SupportedDialectsTranscriptionEngine `json:"entities,omitempty"`
}

type SupportedDialectsTranscriptionEngine struct {
	Dialects          []string           `json:"dialects,omitempty"`
	Engine            *string            `json:"engine,omitempty"`
	EngineIntegration *EngineIntegration `json:"engineIntegration,omitempty"`
}

type Term struct {
	ParticipantType string `json:"participantType"`
	Word            string `json:"word"`
}

type TestTopicPhraseJob struct {
	CreatedBy                 *AddressableEntityRef `json:"createdBy,omitempty"`
	DateCreated               *string               `json:"dateCreated,omitempty"`
	DateModified              *string               `json:"dateModified,omitempty"`
	Id                        *string               `json:"id,omitempty"`
	MatchedTranscriptsCount   *int                  `json:"matchedTranscriptsCount,omitempty"`
	ProcessedTranscriptsCount *int                  `json:"processedTranscriptsCount,omitempty"`
	SelfUri                   *string               `json:"selfUri,omitempty"`
	State                     *string               `json:"state,omitempty"`
}

type TestTopicPhraseJobRequest struct {
	Topic              *TestTopicPhraseTopic `json:"topic"`
	TranscriptsFilters *TranscriptsFilters   `json:"transcriptsFilters,omitempty"`
}

type TestTopicPhraseJobs struct {
	Action                    *string               `json:"action,omitempty"`
	CreatedBy                 *AddressableEntityRef `json:"createdBy,omitempty"`
	DateCreated               *string               `json:"dateCreated,omitempty"`
	DateModified              *string               `json:"dateModified,omitempty"`
	EntityType                *string               `json:"entityType,omitempty"`
	Id                        *string               `json:"id,omitempty"`
	MatchedTranscriptsCount   *int                  `json:"matchedTranscriptsCount,omitempty"`
	ProcessedTranscriptsCount *int                  `json:"processedTranscriptsCount,omitempty"`
	SelfUri                   *string               `json:"selfUri,omitempty"`
	State                     *string               `json:"state,omitempty"`
}

type TestTopicPhrasePhrase struct {
	Strictness *int   `json:"strictness,omitempty"`
	Text       string `json:"text"`
}

type TestTopicPhraseTopic struct {
	Dialect      string                 `json:"dialect"`
	MatchingType *string                `json:"matchingType,omitempty"`
	Participants *string                `json:"participants,omitempty"`
	Phrase       *TestTopicPhrasePhrase `json:"phrase"`
	Strictness   *int                   `json:"strictness,omitempty"`
}

type Topic struct {
	DateModified  *string               `json:"dateModified,omitempty"`
	DatePublished *string               `json:"datePublished,omitempty"`
	Description   *string               `json:"description,omitempty"`
	Dialect       *string               `json:"dialect,omitempty"`
	Id            *string               `json:"id,omitempty"`
	MatchingType  *string               `json:"matchingType,omitempty"`
	ModifiedBy    *AddressableEntityRef `json:"modifiedBy,omitempty"`
	Name          *string               `json:"name,omitempty"`
	Participants  *string               `json:"participants,omitempty"`
	Phrases       []*Phrase             `json:"phrases,omitempty"`
	Programs      []*BaseProgramEntity  `json:"programs,omitempty"`
	Published     *bool                 `json:"published,omitempty"`
	PublishedBy   *AddressableEntityRef `json:"publishedBy,omitempty"`
	SelfUri       *string               `json:"selfUri,omitempty"`
	Strictness    *int                  `json:"strictness,omitempty"`
	Tags          []string              `json:"tags,omitempty"`
}

type TopicJob struct {
	CreatedBy    *AddressableEntityRef `json:"createdBy,omitempty"`
	DateCreated  *string               `json:"dateCreated,omitempty"`
	DateModified *string               `json:"dateModified,omitempty"`
	Id           *string               `json:"id,omitempty"`
	SelfUri      *string               `json:"selfUri,omitempty"`
	State        *string               `json:"state,omitempty"`
	Topics       []*BaseTopicEntitiy   `json:"topics,omitempty"`
}

type TopicJobRequest struct {
	TopicIds []string `json:"topicIds"`
}

type TopicRequest struct {
	Description  *string   `json:"description,omitempty"`
	Dialect      string    `json:"dialect"`
	MatchingType *string   `json:"matchingType,omitempty"`
	Name         string    `json:"name"`
	Participants *string   `json:"participants,omitempty"`
	Phrases      []*Phrase `json:"phrases,omitempty"`
	ProgramIds   []string  `json:"programIds,omitempty"`
	Strictness   *int      `json:"strictness,omitempty"`
	Tags         []string  `json:"tags,omitempty"`
}

type TopicsDefinitionsProgramMappings struct {
	DateModified *string                 `json:"dateModified,omitempty"`
	Flows        []*AddressableEntityRef `json:"flows,omitempty"`
	ModifiedBy   *AddressableEntityRef   `json:"modifiedBy,omitempty"`
	Program      *BaseProgramEntity      `json:"program,omitempty"`
	Queues       []*AddressableEntityRef `json:"queues,omitempty"`
}

type TopicsDefinitionsProgramsMappingsEntityListing struct {
	Entities  []*TopicsDefinitionsProgramMappings `json:"entities,omitempty"`
	NextUri   *string                             `json:"nextUri,omitempty"`
	PageCount *int                                `json:"pageCount,omitempty"`
	PageSize  *int                                `json:"pageSize,omitempty"`
	SelfUri   *string                             `json:"selfUri,omitempty"`
	Total     *int                                `json:"total,omitempty"`
}

type TopicsEntityListing struct {
	Entities  []*ListedTopic `json:"entities,omitempty"`
	NextUri   *string        `json:"nextUri,omitempty"`
	PageCount *int           `json:"pageCount,omitempty"`
	PageSize  *int           `json:"pageSize,omitempty"`
	SelfUri   *string        `json:"selfUri,omitempty"`
	Total     *int           `json:"total,omitempty"`
}

type TranscriptOutlineResponse struct {
	Segments []*TranscriptOutlineSegment `json:"segments"`
}

type TranscriptOutlineSegment struct {
	Description            string `json:"description"`
	FirstPhraseStartTimeMs int64  `json:"firstPhraseStartTimeMs"`
	Header                 string `json:"header"`
	LastPhraseStartTimeMs  int64  `json:"lastPhraseStartTimeMs"`
}

type TranscriptTranslation struct {
	Id             string               `json:"id"`
	Phrases        []*PhraseTranslation `json:"phrases,omitempty"`
	TranslateError *string              `json:"translateError,omitempty"`
}

type TranscriptUrl struct {
	Url *string `json:"url,omitempty"`
}

type TranscriptUrls struct {
	CommunicationId *string               `json:"communicationId,omitempty"`
	Conversation    *AddressableEntityRef `json:"conversation,omitempty"`
	Urls            []*SegmentUrl         `json:"urls,omitempty"`
}

type TranscriptionEnginesRequest struct {
	TranscriptionEngines []*ProgramTranscriptionEngine `json:"transcriptionEngines"`
}

type TranscriptsFilters struct {
	EndTimeMs   *int64   `json:"endTimeMs,omitempty"`
	Flows       []string `json:"flows,omitempty"`
	MediaType   *string  `json:"mediaType,omitempty"`
	Programs    []string `json:"programs,omitempty"`
	Queues      []string `json:"queues,omitempty"`
	StartTimeMs *int64   `json:"startTimeMs,omitempty"`
}

type TranslateSupportedLanguage struct {
	LanguageCode string `json:"languageCode"`
	LanguageName string `json:"languageName"`
}

type TranslateSupportedLanguageList struct {
	Entities []*TranslateSupportedLanguage `json:"entities,omitempty"`
}

type UnifiedGeneralTopic struct {
	Name   *string `json:"name,omitempty"`
	Status *string `json:"status,omitempty"`
}

type UnifiedGeneralTopicEntityListing struct {
	Entities []*UnifiedGeneralTopic `json:"entities,omitempty"`
}

type UnpublishedProgramsEntityListing struct {
	Entities  []*Program `json:"entities,omitempty"`
	NextUri   *string    `json:"nextUri,omitempty"`
	PageCount *int       `json:"pageCount,omitempty"`
	PageSize  *int       `json:"pageSize,omitempty"`
	SelfUri   *string    `json:"selfUri,omitempty"`
	Total     *int       `json:"total,omitempty"`
}

type UserReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}
