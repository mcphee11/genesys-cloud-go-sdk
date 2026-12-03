package languageunderstanding

type ContextEntity struct {
	Name string `json:"name,omitempty"`
}

type ContextIntent struct {
	Name string `json:"name,omitempty"`
}

type DetectedDialogAct struct {
	Name        string  `json:"name,omitempty"`
	Probability float64 `json:"probability,omitempty"`
}

type DetectedIntent struct {
	Entities    []*DetectedNamedEntity `json:"entities,omitempty"`
	Name        string                 `json:"name,omitempty"`
	Probability float64                `json:"probability,omitempty"`
}

type DetectedNamedEntity struct {
	EntityType  string                    `json:"entityType,omitempty"`
	Name        string                    `json:"name,omitempty"`
	Probability float64                   `json:"probability,omitempty"`
	Value       *DetectedNamedEntityValue `json:"value,omitempty"`
}

type DetectedNamedEntityValue struct {
	Raw      string `json:"raw,omitempty"`
	Resolved string `json:"resolved,omitempty"`
	Unit     string `json:"unit,omitempty"`
}

type Draft struct {
	DateCreated  string          `json:"dateCreated,omitempty"`
	DateModified string          `json:"dateModified,omitempty"`
	Id           string          `json:"id,omitempty"`
	Intents      []*DraftIntents `json:"intents,omitempty"`
	Miner        *Miner          `json:"miner,omitempty"`
	Name         string          `json:"name,omitempty"`
	SelfUri      string          `json:"selfUri,omitempty"`
	Topics       []*DraftTopics  `json:"topics,omitempty"`
}

type DraftIntents struct {
	Id         string   `json:"id,omitempty"`
	Name       string   `json:"name,omitempty"`
	SelfUri    string   `json:"selfUri,omitempty"`
	Utterances []string `json:"utterances,omitempty"`
}

type DraftListing struct {
	Entities    []*Draft `json:"entities,omitempty"`
	NextUri     string   `json:"nextUri,omitempty"`
	PreviousUri string   `json:"previousUri,omitempty"`
	SelfUri     string   `json:"selfUri,omitempty"`
}

type DraftRequest struct {
	Intents []*DraftIntents      `json:"intents,omitempty"`
	Topics  []*DraftTopicRequest `json:"topics,omitempty"`
}

type DraftTopicRequest struct {
	Id      string   `json:"id,omitempty"`
	Name    string   `json:"name,omitempty"`
	Phrases []string `json:"phrases,omitempty"`
	SelfUri string   `json:"selfUri,omitempty"`
}

type DraftTopics struct {
	ConversationCount   int      `json:"conversationCount,omitempty"`
	ConversationPercent float32  `json:"conversationPercent,omitempty"`
	Id                  string   `json:"id,omitempty"`
	Miner               *Miner   `json:"miner,omitempty"`
	Name                string   `json:"name,omitempty"`
	PhraseCount         int      `json:"phraseCount,omitempty"`
	Phrases             []string `json:"phrases,omitempty"`
	SelfUri             string   `json:"selfUri,omitempty"`
	UtteranceCount      int      `json:"utteranceCount,omitempty"`
}

type IgnorePhrase struct {
	MediaType   string `json:"mediaType,omitempty"`
	Participant string `json:"participant,omitempty"`
	Text        string `json:"text,omitempty"`
}

type IgnorePhrasesRequest struct {
	Phrases []*IgnorePhrase `json:"phrases,omitempty"`
}

type IgnorePhrasesResponse struct {
	AddedPhrases   int `json:"addedPhrases,omitempty"`
	TotalPhrases   int `json:"totalPhrases,omitempty"`
	UpdatedPhrases int `json:"updatedPhrases,omitempty"`
}

type IgnoreTopic struct {
	MediaType   string `json:"mediaType,omitempty"`
	Participant string `json:"participant,omitempty"`
	Text        string `json:"text,omitempty"`
}

type IgnoreTopicsRequest struct {
	Topics []*IgnoreTopic `json:"topics,omitempty"`
}

type IgnoreTopicsResponse struct {
	AddedTopics   int `json:"addedTopics,omitempty"`
	TotalTopics   int `json:"totalTopics,omitempty"`
	UpdatedTopics int `json:"updatedTopics,omitempty"`
}

type IgnoredMinedEntity struct {
	DateCreated  string `json:"dateCreated,omitempty"`
	DateModified string `json:"dateModified,omitempty"`
	Id           string `json:"id,omitempty"`
	MediaType    string `json:"mediaType,omitempty"`
	Participant  string `json:"participant,omitempty"`
	Text         string `json:"text,omitempty"`
}

type IgnoredMinedPhraseListing struct {
	Entities    []*IgnoredMinedEntity `json:"entities,omitempty"`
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

type IgnoredMinedTopicListing struct {
	Entities    []*IgnoredMinedEntity `json:"entities,omitempty"`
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

type IntentDefinition struct {
	AdditionalLanguages  map[string]any            `json:"additionalLanguages,omitempty"`
	Description          string                    `json:"description,omitempty"`
	EntityNameReferences []string                  `json:"entityNameReferences,omitempty"`
	EntityTypeBindings   []*NamedEntityTypeBinding `json:"entityTypeBindings,omitempty"`
	Id                   string                    `json:"id,omitempty"`
	Name                 string                    `json:"name,omitempty"`
	Utterances           []*NluUtterance           `json:"utterances,omitempty"`
}

type IntentFeedback struct {
	Assessment  string                 `json:"assessment,omitempty"`
	Entities    []*DetectedNamedEntity `json:"entities,omitempty"`
	Name        string                 `json:"name,omitempty"`
	Probability float64                `json:"probability,omitempty"`
}

type IntentReference struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

type MinedIntentsListing struct {
	Entities    []*MinerIntent `json:"entities,omitempty"`
	NextUri     string         `json:"nextUri,omitempty"`
	PreviousUri string         `json:"previousUri,omitempty"`
	SelfUri     string         `json:"selfUri,omitempty"`
}

type Miner struct {
	ConversationDataUploaded    bool            `json:"conversationDataUploaded,omitempty"`
	ConversationsDateRangeEnd   string          `json:"conversationsDateRangeEnd,omitempty"`
	ConversationsDateRangeStart string          `json:"conversationsDateRangeStart,omitempty"`
	ConversationsFetchedCount   int             `json:"conversationsFetchedCount,omitempty"`
	ConversationsValidCount     int             `json:"conversationsValidCount,omitempty"`
	DateCompleted               string          `json:"dateCompleted,omitempty"`
	DateCreated                 string          `json:"dateCreated,omitempty"`
	DateModified                string          `json:"dateModified,omitempty"`
	DateTriggered               string          `json:"dateTriggered,omitempty"`
	ErrorInfo                   *MinerErrorInfo `json:"errorInfo,omitempty"`
	GetminedItemCount           int             `json:"getminedItemCount,omitempty"`
	Id                          string          `json:"id,omitempty"`
	Language                    string          `json:"language,omitempty"`
	LatestDraftVersion          *Draft          `json:"latestDraftVersion,omitempty"`
	MediaType                   string          `json:"mediaType,omitempty"`
	Message                     string          `json:"message,omitempty"`
	MinerType                   string          `json:"minerType,omitempty"`
	Name                        string          `json:"name,omitempty"`
	ParticipantType             string          `json:"participantType,omitempty"`
	QueueIds                    []string        `json:"queueIds,omitempty"`
	Seeding                     bool            `json:"seeding,omitempty"`
	SelfUri                     string          `json:"selfUri,omitempty"`
	Status                      string          `json:"status,omitempty"`
	WarningInfo                 *MinerErrorInfo `json:"warningInfo,omitempty"`
}

type MinerErrorInfo struct {
	Code              string         `json:"code,omitempty"`
	Message           string         `json:"message,omitempty"`
	MessageParams     map[string]any `json:"messageParams,omitempty"`
	MessageWithParams string         `json:"messageWithParams,omitempty"`
}

type MinerExecuteRequest struct {
	DateEnd         string   `json:"dateEnd,omitempty"`
	DateStart       string   `json:"dateStart,omitempty"`
	MediaType       string   `json:"mediaType,omitempty"`
	ParticipantType string   `json:"participantType,omitempty"`
	QueueIds        []string `json:"queueIds,omitempty"`
	UploadKey       string   `json:"uploadKey,omitempty"`
}

type MinerIntent struct {
	AnalyticVolumePercent float64      `json:"analyticVolumePercent,omitempty"`
	Id                    string       `json:"id,omitempty"`
	Miner                 *Miner       `json:"miner,omitempty"`
	Name                  string       `json:"name,omitempty"`
	SelfUri               string       `json:"selfUri,omitempty"`
	Utterances            []*Utterance `json:"utterances,omitempty"`
}

type MinerListing struct {
	Entities    []*Miner `json:"entities,omitempty"`
	NextUri     string   `json:"nextUri,omitempty"`
	PreviousUri string   `json:"previousUri,omitempty"`
	SelfUri     string   `json:"selfUri,omitempty"`
}

type MinerTopic struct {
	ConversationCount   int            `json:"conversationCount,omitempty"`
	ConversationPercent float32        `json:"conversationPercent,omitempty"`
	Id                  string         `json:"id,omitempty"`
	Miner               *Miner         `json:"miner,omitempty"`
	Name                string         `json:"name,omitempty"`
	PhraseCount         int            `json:"phraseCount,omitempty"`
	Phrases             []*TopicPhrase `json:"phrases,omitempty"`
	SelfUri             string         `json:"selfUri,omitempty"`
	UtteranceCount      int            `json:"utteranceCount,omitempty"`
}

type MinerTopicPhrase struct {
	Id             string       `json:"id,omitempty"`
	Name           string       `json:"name,omitempty"`
	SelfUri        string       `json:"selfUri,omitempty"`
	Topic          *MinerTopic  `json:"topic,omitempty"`
	UtteranceCount int          `json:"utteranceCount,omitempty"`
	Utterances     []*Utterance `json:"utterances,omitempty"`
}

type MinerTopicsListing struct {
	Entities    []*MinerTopic `json:"entities,omitempty"`
	NextUri     string        `json:"nextUri,omitempty"`
	PreviousUri string        `json:"previousUri,omitempty"`
	SelfUri     string        `json:"selfUri,omitempty"`
}

type NamedEntityAnnotation struct {
	Name string `json:"name,omitempty"`
}

type NamedEntityDefinition struct {
	Name string `json:"name,omitempty"`
	Type string `json:"type,omitempty"`
}

type NamedEntityTypeBinding struct {
	EntityName string `json:"entityName,omitempty"`
	EntityType string `json:"entityType,omitempty"`
}

type NamedEntityTypeDefinition struct {
	Description string                    `json:"description,omitempty"`
	Mechanism   *NamedEntityTypeMechanism `json:"mechanism,omitempty"`
	Name        string                    `json:"name,omitempty"`
}

type NamedEntityTypeItem struct {
	AdditionalLanguages map[string]any `json:"additionalLanguages,omitempty"`
	Synonyms            []string       `json:"synonyms,omitempty"`
	Value               string         `json:"value,omitempty"`
}

type NamedEntityTypeMechanism struct {
	AllowSpecialChars bool                               `json:"allowSpecialChars,omitempty"`
	Examples          []*NamedEntityTypeMechanismExample `json:"examples,omitempty"`
	Items             []*NamedEntityTypeItem             `json:"items,omitempty"`
	MaxLength         int                                `json:"maxLength,omitempty"`
	MinLength         int                                `json:"minLength,omitempty"`
	Restricted        bool                               `json:"restricted,omitempty"`
	SubType           string                             `json:"subType,omitempty"`
	Type              string                             `json:"type,omitempty"`
}

type NamedEntityTypeMechanismExample struct {
	ResolvedValue string `json:"resolvedValue,omitempty"`
	Text          string `json:"text,omitempty"`
}

type NluConfusionMatrixColumn struct {
	Name  string  `json:"name,omitempty"`
	Value float32 `json:"value,omitempty"`
}

type NluConfusionMatrixRow struct {
	Columns []*NluConfusionMatrixColumn `json:"columns,omitempty"`
	Name    string                      `json:"name,omitempty"`
}

type NluDetectionContext struct {
	Entity *ContextEntity `json:"entity,omitempty"`
	Intent *ContextIntent `json:"intent,omitempty"`
}

type NluDetectionInput struct {
	Language string `json:"language,omitempty"`
	Text     string `json:"text,omitempty"`
}

type NluDetectionOutput struct {
	DialogActs []*DetectedDialogAct `json:"dialogActs,omitempty"`
	Intents    []*DetectedIntent    `json:"intents,omitempty"`
}

type NluDetectionRequest struct {
	Context *NluDetectionContext `json:"context,omitempty"`
	Input   *NluDetectionInput   `json:"input,omitempty"`
}

type NluDetectionResponse struct {
	Input   *NluDetectionInput  `json:"input,omitempty"`
	Output  *NluDetectionOutput `json:"output,omitempty"`
	Version *NluDomainVersion   `json:"version,omitempty"`
}

type NluDomain struct {
	DateCreated          string                     `json:"dateCreated,omitempty"`
	DateModified         string                     `json:"dateModified,omitempty"`
	DraftVersion         *NluDomainVersionReference `json:"draftVersion,omitempty"`
	EngineVersion        string                     `json:"engineVersion,omitempty"`
	Id                   string                     `json:"id,omitempty"`
	Language             string                     `json:"language,omitempty"`
	LastPublishedVersion *NluDomainVersionReference `json:"lastPublishedVersion,omitempty"`
	Name                 string                     `json:"name,omitempty"`
	SelfUri              string                     `json:"selfUri,omitempty"`
}

type NluDomainListing struct {
	Entities    []*NluDomain `json:"entities,omitempty"`
	FirstUri    string       `json:"firstUri,omitempty"`
	LastUri     string       `json:"lastUri,omitempty"`
	NextUri     string       `json:"nextUri,omitempty"`
	PageCount   int          `json:"pageCount,omitempty"`
	PageNumber  int          `json:"pageNumber,omitempty"`
	PageSize    int          `json:"pageSize,omitempty"`
	PreviousUri string       `json:"previousUri,omitempty"`
	SelfUri     string       `json:"selfUri,omitempty"`
	Total       int64        `json:"total,omitempty"`
}

type NluDomainVersion struct {
	DateCreated      string                       `json:"dateCreated,omitempty"`
	DateModified     string                       `json:"dateModified,omitempty"`
	DatePublished    string                       `json:"datePublished,omitempty"`
	DateTrained      string                       `json:"dateTrained,omitempty"`
	Description      string                       `json:"description,omitempty"`
	Domain           *NluDomain                   `json:"domain,omitempty"`
	Entities         []*NamedEntityDefinition     `json:"entities,omitempty"`
	EntityTypes      []*NamedEntityTypeDefinition `json:"entityTypes,omitempty"`
	EvaluationStatus string                       `json:"evaluationStatus,omitempty"`
	Id               string                       `json:"id,omitempty"`
	Intents          []*IntentDefinition          `json:"intents,omitempty"`
	Language         string                       `json:"language,omitempty"`
	LanguageVersions map[string]any               `json:"languageVersions,omitempty"`
	Published        bool                         `json:"published,omitempty"`
	SelfUri          string                       `json:"selfUri,omitempty"`
	TrainingStatus   string                       `json:"trainingStatus,omitempty"`
}

type NluDomainVersionListing struct {
	Entities    []*NluDomainVersion `json:"entities,omitempty"`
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

type NluDomainVersionQualityReport struct {
	ConfusionMatrix []*NluConfusionMatrixRow `json:"confusionMatrix,omitempty"`
	Summary         *NluQualityReportSummary `json:"summary,omitempty"`
	Version         *NluDomainVersion        `json:"version,omitempty"`
}

type NluDomainVersionReference struct {
	Domain  *NluDomain         `json:"domain,omitempty"`
	Id      string             `json:"id,omitempty"`
	Intents []*IntentReference `json:"intents,omitempty"`
	SelfUri string             `json:"selfUri,omitempty"`
}

type NluDomainVersionTrainingResponse struct {
	Message string            `json:"message,omitempty"`
	Version *NluDomainVersion `json:"version,omitempty"`
}

type NluFeedbackListing struct {
	Entities    []*NluFeedbackResponse `json:"entities,omitempty"`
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

type NluFeedbackRequest struct {
	Intents   []*IntentFeedback `json:"intents,omitempty"`
	Language  string            `json:"language,omitempty"`
	Text      string            `json:"text,omitempty"`
	VersionId string            `json:"versionId,omitempty"`
}

type NluFeedbackResponse struct {
	DateCreated string            `json:"dateCreated,omitempty"`
	Id          string            `json:"id,omitempty"`
	Intents     []*IntentFeedback `json:"intents,omitempty"`
	Language    string            `json:"language,omitempty"`
	SelfUri     string            `json:"selfUri,omitempty"`
	Text        string            `json:"text,omitempty"`
	Version     *NluDomainVersion `json:"version,omitempty"`
}

type NluOrganization struct {
	Limits                 map[string]any                      `json:"limits,omitempty"`
	SupportedLanguagesInfo []*SupportedLanguagesInfoDefinition `json:"supportedLanguagesInfo,omitempty"`
}

type NluQualityReportSummary struct {
	Metrics []*NluQualityReportSummaryMetric `json:"metrics,omitempty"`
}

type NluQualityReportSummaryMetric struct {
	Name  string  `json:"name,omitempty"`
	Value float32 `json:"value,omitempty"`
}

type NluUtterance struct {
	Id       string                 `json:"id,omitempty"`
	Segments []*NluUtteranceSegment `json:"segments,omitempty"`
	Source   string                 `json:"source,omitempty"`
}

type NluUtteranceSegment struct {
	Entity *NamedEntityAnnotation `json:"entity,omitempty"`
	Text   string                 `json:"text,omitempty"`
}

type RemoveEntitiesRequest struct {
	Entities []*RemoveEntity `json:"entities,omitempty"`
}

type RemoveEntity struct {
	Id string `json:"id,omitempty"`
}

type SupportedEntityTypeStatus struct {
	ListSlotType string `json:"listSlotType,omitempty"`
}

type SupportedLanguagesInfoDefinition struct {
	IntentClassification             bool                       `json:"intentClassification,omitempty"`
	Language                         string                     `json:"language,omitempty"`
	Status                           string                     `json:"status,omitempty"`
	SupportedEntityTypeConfiguration *SupportedEntityTypeStatus `json:"supportedEntityTypeConfiguration,omitempty"`
	SupportedEntityTypes             []string                   `json:"supportedEntityTypes,omitempty"`
}

type TopicPhrase struct {
	Id             string `json:"id,omitempty"`
	Text           string `json:"text,omitempty"`
	UtteranceCount int    `json:"utteranceCount,omitempty"`
}

type Utterance struct {
	UtteranceText string `json:"utteranceText,omitempty"`
}
