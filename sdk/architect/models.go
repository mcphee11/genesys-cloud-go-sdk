package architect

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

type ArchitectExportJobStateResponse struct {
	Command     *string                `json:"command,omitempty"`
	DownloadUrl *string                `json:"downloadUrl,omitempty"`
	Id          *string                `json:"id,omitempty"`
	Messages    []*ArchitectJobMessage `json:"messages,omitempty"`
	SelfUri     *string                `json:"selfUri,omitempty"`
	Status      *string                `json:"status,omitempty"`
}

type ArchitectFlowReference struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	Type    *string `json:"type,omitempty"`
	Version *string `json:"version,omitempty"`
}

type ArchitectJobMessage struct {
	DateTime *string                      `json:"dateTime,omitempty"`
	Details  []*ArchitectJobMessageDetail `json:"details,omitempty"`
	Text     *string                      `json:"text,omitempty"`
	Type     *string                      `json:"type,omitempty"`
}

type ArchitectJobMessageDetail struct {
	CorrelationId *string `json:"correlationId,omitempty"`
	ErrorCode     *string `json:"errorCode,omitempty"`
	ErrorMessage  *string `json:"errorMessage,omitempty"`
	Method        *string `json:"method,omitempty"`
	RequestBody   *string `json:"requestBody,omitempty"`
	ResponseBody  *string `json:"responseBody,omitempty"`
	StatusCode    *int    `json:"statusCode,omitempty"`
	StatusMessage *string `json:"statusMessage,omitempty"`
	Type          *string `json:"type,omitempty"`
	Url           *string `json:"url,omitempty"`
}

type ArchitectJobStateResponse struct {
	Command  *string                `json:"command,omitempty"`
	Flow     *AddressableEntityRef  `json:"flow,omitempty"`
	Id       *string                `json:"id,omitempty"`
	Messages []*ArchitectJobMessage `json:"messages,omitempty"`
	SelfUri  *string                `json:"selfUri,omitempty"`
	Status   *string                `json:"status,omitempty"`
}

type ArchitectValidateJobStateResponse struct {
	Command  *string                `json:"command,omitempty"`
	Id       *string                `json:"id,omitempty"`
	Messages []*ArchitectJobMessage `json:"messages,omitempty"`
	SelfUri  *string                `json:"selfUri,omitempty"`
	Status   *string                `json:"status,omitempty"`
}

type AudioFormat struct {
	BitsPerSample *int    `json:"bitsPerSample,omitempty"`
	Channels      *int    `json:"channels,omitempty"`
	Encoding      *string `json:"encoding,omitempty"`
	SampleRate    *int    `json:"sampleRate,omitempty"`
}

type Biography struct {
	Biography *string      `json:"biography,omitempty"`
	Education []*Education `json:"education,omitempty"`
	Hobbies   []string     `json:"hobbies,omitempty"`
	Interests []string     `json:"interests,omitempty"`
	Spouse    *string      `json:"spouse,omitempty"`
}

type Capabilities struct {
	Actions         map[string]*CapabilitiesAction         `json:"actions,omitempty"`
	DataTypes       map[string]*CapabilitiesDataType       `json:"dataTypes,omitempty"`
	DependencyTypes map[string]*CapabilitiesDependencyType `json:"dependencyTypes,omitempty"`
	ETag            *string                                `json:"eTag,omitempty"`
	Expansions      map[string]map[string][]string         `json:"expansions,omitempty"`
	FeatureSupport  *CapabilitiesFeatureSupport            `json:"featureSupport,omitempty"`
	Features        map[string]*CapabilitiesAvailability   `json:"features,omitempty"`
	FlowTypes       map[string]*CapabilitiesFlowType       `json:"flowTypes,omitempty"`
	Functions       map[string]*CapabilitiesFunction       `json:"functions,omitempty"`
	Languages       map[string]*CapabilitiesLanguage       `json:"languages,omitempty"`
	Organization    *CapabilitiesOrganization              `json:"organization,omitempty"`
}

type CapabilitiesAction struct {
	CategoryInfo        *CapabilitiesCategoryInfo            `json:"categoryInfo,omitempty"`
	FlowTypes           map[string]*CapabilitiesAvailability `json:"flowTypes,omitempty"`
	FlowTypesDeprecated map[string]*CapabilitiesAvailability `json:"flowTypesDeprecated,omitempty"`
	Limits              *CapabilitiesActionLimitInfo         `json:"limits,omitempty"`
}

type CapabilitiesActionLimitInfo struct {
	FileAttachmentsPerResponseMax             *CapabilitiesLimitCondition `json:"fileAttachmentsPerResponseMax,omitempty"`
	InvocationsPerFlowMax                     *CapabilitiesLimitCondition `json:"invocationsPerFlowMax,omitempty"`
	LoopCountMax                              *CapabilitiesLimitCondition `json:"loopCountMax,omitempty"`
	NotificationTypeChatInvocationsPerFlowMax *CapabilitiesLimitCondition `json:"notificationTypeChatInvocationsPerFlowMax,omitempty"`
}

type CapabilitiesAvailability struct {
	IsAvailable       *bool                          `json:"isAvailable,omitempty"`
	UnavailableReason *CapabilitiesUnavailableReason `json:"unavailableReason,omitempty"`
}

type CapabilitiesCategoryInfo struct {
	CategoryId   *string `json:"categoryId,omitempty"`
	DisplayIndex *int    `json:"displayIndex,omitempty"`
}

type CapabilitiesCopilot struct {
	Enabled *bool `json:"enabled,omitempty"`
}

type CapabilitiesDataType struct {
	AllowCollection *bool                                     `json:"allowCollection,omitempty"`
	Characteristics *CapabilitiesDataTypeCharacteristicsModel `json:"characteristics,omitempty"`
	Direction       *CapabilitiesDataTypeDirectionByObject    `json:"direction,omitempty"`
	Facets          *CapabilitiesDataTypeFacetsModel          `json:"facets,omitempty"`
	FlowTypes       map[string]*CapabilitiesAvailability      `json:"flowTypes,omitempty"`
	Id              *string                                   `json:"id,omitempty"`
	IsAbstract      *bool                                     `json:"isAbstract,omitempty"`
	IsAnAnyType     *CapabilitiesAvailability                 `json:"isAnAnyType,omitempty"`
	IsComplex       *bool                                     `json:"isComplex,omitempty"`
	IsEnum          *bool                                     `json:"isEnum,omitempty"`
	IsEnumContainer *bool                                     `json:"isEnumContainer,omitempty"`
	Name            *string                                   `json:"name,omitempty"`
	Properties      []*CapabilitiesDataTypeProperty           `json:"properties,omitempty"`
	UserCreatable   *CapabilitiesAvailability                 `json:"userCreatable,omitempty"`
}

type CapabilitiesDataTypeCharacteristicModel struct {
	Passthrough *CapabilitiesFuncOpOverloadIdModel `json:"passthrough,omitempty"`
	Properties  []string                           `json:"properties,omitempty"`
	Property    *string                            `json:"property,omitempty"`
}

type CapabilitiesDataTypeCharacteristicsModel struct {
	Equality        *CapabilitiesDataTypeCharacteristicModel `json:"equality,omitempty"`
	InvariantString *CapabilitiesDataTypeCharacteristicModel `json:"invariantString,omitempty"`
	LocalizedString *CapabilitiesDataTypeCharacteristicModel `json:"localizedString,omitempty"`
}

type CapabilitiesDataTypeDirectionByObject struct {
	Flow *CapabilitiesDataTypeInputOutputInfo `json:"flow,omitempty"`
}

type CapabilitiesDataTypeFacetsLimit struct {
	BooleanValue *bool    `json:"booleanValue,omitempty"`
	DecimalValue *float64 `json:"decimalValue,omitempty"`
	IntegerValue *int64   `json:"integerValue,omitempty"`
	StringValue  *string  `json:"stringValue,omitempty"`
}

type CapabilitiesDataTypeFacetsModel struct {
	MaxItems         *int                             `json:"maxItems,omitempty"`
	MaxLength        *int                             `json:"maxLength,omitempty"`
	Maximum          *CapabilitiesDataTypeFacetsLimit `json:"maximum,omitempty"`
	MaximumExclusive *bool                            `json:"maximumExclusive,omitempty"`
	MinItems         *int                             `json:"minItems,omitempty"`
	MinLength        *int                             `json:"minLength,omitempty"`
	Minimum          *CapabilitiesDataTypeFacetsLimit `json:"minimum,omitempty"`
	MinimumExclusive *bool                            `json:"minimumExclusive,omitempty"`
}

type CapabilitiesDataTypeInputOutputInfo struct {
	InputAny        map[string]*CapabilitiesAvailability `json:"inputAny,omitempty"`
	InputColl       map[string]*CapabilitiesAvailability `json:"inputColl,omitempty"`
	InputOne        map[string]*CapabilitiesAvailability `json:"inputOne,omitempty"`
	InputOutputAny  map[string]*CapabilitiesAvailability `json:"inputOutputAny,omitempty"`
	InputOutputColl map[string]*CapabilitiesAvailability `json:"inputOutputColl,omitempty"`
	InputOutputOne  map[string]*CapabilitiesAvailability `json:"inputOutputOne,omitempty"`
	OutputAny       map[string]*CapabilitiesAvailability `json:"outputAny,omitempty"`
	OutputColl      map[string]*CapabilitiesAvailability `json:"outputColl,omitempty"`
	OutputOne       map[string]*CapabilitiesAvailability `json:"outputOne,omitempty"`
}

type CapabilitiesDataTypeProperty struct {
	Availability *CapabilitiesAvailability        `json:"availability,omitempty"`
	DataTypeId   *string                          `json:"dataTypeId,omitempty"`
	Description  *string                          `json:"description,omitempty"`
	EnumGroup    *string                          `json:"enumGroup,omitempty"`
	Facets       *CapabilitiesDataTypeFacetsModel `json:"facets,omitempty"`
	Id           *string                          `json:"id,omitempty"`
	IsCollection *bool                            `json:"isCollection,omitempty"`
	IsComputed   *bool                            `json:"isComputed,omitempty"`
	Name         *string                          `json:"name,omitempty"`
}

type CapabilitiesDependencyType struct {
	Availability *CapabilitiesAvailability `json:"availability,omitempty"`
	IsVersioned  *bool                     `json:"isVersioned,omitempty"`
}

type CapabilitiesFeatureSupport struct {
	Grammars                     *CapabilitiesGrammarsSupport  `json:"grammars,omitempty"`
	NaturalLanguageUnderstanding *CapabilitiesNluSupport       `json:"naturalLanguageUnderstanding,omitempty"`
	Navigator                    *CapabilitiesNavigatorSupport `json:"navigator,omitempty"`
	SpeechToText                 *CapabilitiesSTTConfiguration `json:"speechToText,omitempty"`
	TextToSpeech                 *CapabilitiesTTSConfiguration `json:"textToSpeech,omitempty"`
	Workitems                    *CapabilitiesWorkitemsSupport `json:"workitems,omitempty"`
}

type CapabilitiesFlowComponent struct {
	CanBeStartupObject *bool                          `json:"canBeStartupObject,omitempty"`
	IsAvailable        *bool                          `json:"isAvailable,omitempty"`
	UnavailableReason  *CapabilitiesUnavailableReason `json:"unavailableReason,omitempty"`
}

type CapabilitiesFlowType struct {
	Components         map[string]*CapabilitiesFlowComponent   `json:"components,omitempty"`
	IsAvailable        *bool                                   `json:"isAvailable,omitempty"`
	IsSecure           *bool                                   `json:"isSecure,omitempty"`
	Limits             *CapabilitiesFlowTypeLimitInfo          `json:"limits,omitempty"`
	MaxSize            *int                                    `json:"maxSize,omitempty"`
	SupportsLanguages  *CapabilitiesFlowTypeLanguageSupport    `json:"supportsLanguages,omitempty"`
	UnavailableReason  *CapabilitiesUnavailableReason          `json:"unavailableReason,omitempty"`
	UserCreatable      *CapabilitiesAvailability               `json:"userCreatable,omitempty"`
	UserVariableLimits *CapabilitiesFlowTypeUserVariableLimits `json:"userVariableLimits,omitempty"`
}

type CapabilitiesFlowTypeLanguageSupport struct {
	IsAvailable         *bool                          `json:"isAvailable,omitempty"`
	MoreThanOneLanguage *bool                          `json:"moreThanOneLanguage,omitempty"`
	UnavailableReason   *CapabilitiesUnavailableReason `json:"unavailableReason,omitempty"`
}

type CapabilitiesFlowTypeLimitInfo struct {
	MaxActionsPerFlow           *CapabilitiesLimitCondition `json:"maxActionsPerFlow,omitempty"`
	MaxRuntimeDurationInSeconds *CapabilitiesLimitCondition `json:"maxRuntimeDurationInSeconds,omitempty"`
}

type CapabilitiesFlowTypeUserVariableLimits struct {
	MaxCount *int64 `json:"maxCount,omitempty"`
	MaxSize  *int64 `json:"maxSize,omitempty"`
}

type CapabilitiesFlowTypesAvailability struct {
	FlowTypes map[string]*CapabilitiesAvailability `json:"flowTypes,omitempty"`
}

type CapabilitiesFuncOpOverloadIdModel struct {
	FuncOp     *string `json:"funcOp,omitempty"`
	OverloadId *string `json:"overloadId,omitempty"`
}

type CapabilitiesFunction struct {
	Overloads map[string]*CapabilitiesFlowTypesAvailability `json:"overloads,omitempty"`
}

type CapabilitiesGrammarsSupport struct {
	Limits map[string]int `json:"limits,omitempty"`
}

type CapabilitiesKnowledgeBase struct {
	Language *string `json:"language,omitempty"`
}

type CapabilitiesLanguage struct {
	Contexts          *CapabilitiesLanguageContextsModel `json:"contexts,omitempty"`
	Fallback          *string                            `json:"fallback,omitempty"`
	Features          *CapabilitiesLanguageFeatures      `json:"features,omitempty"`
	Functions         map[string]*CapabilitiesFunction   `json:"functions,omitempty"`
	IsAvailable       *bool                              `json:"isAvailable,omitempty"`
	IsDefault         *bool                              `json:"isDefault,omitempty"`
	UnavailableReason *CapabilitiesUnavailableReason     `json:"unavailableReason,omitempty"`
}

type CapabilitiesLanguageContextsModel struct {
	Case     []string `json:"case,omitempty"`
	Gender   []string `json:"gender,omitempty"`
	Quantity []string `json:"quantity,omitempty"`
}

type CapabilitiesLanguageFeatures struct {
	CollectInput        *CapabilitiesFlowTypesAvailability            `json:"collectInput,omitempty"`
	Copilot             *CapabilitiesCopilot                          `json:"copilot,omitempty"`
	EstimatedWaitTime   *CapabilitiesFlowTypesAvailability            `json:"estimatedWaitTime,omitempty"`
	KnowledgeBase       *CapabilitiesKnowledgeBase                    `json:"knowledgeBase,omitempty"`
	PositionInQueue     *CapabilitiesFlowTypesAvailability            `json:"positionInQueue,omitempty"`
	RuntimeDataPlayback *CapabilitiesFlowTypesAvailability            `json:"runtimeDataPlayback,omitempty"`
	SpeechRec           *CapabilitiesFlowTypesAvailability            `json:"speechRec,omitempty"`
	TextToSpeech        *CapabilitiesLanguageTTS                      `json:"textToSpeech,omitempty"`
	Transcription       *CapabilitiesFlowTypesAvailability            `json:"transcription,omitempty"`
	Voicemail           map[string]*CapabilitiesFlowTypesAvailability `json:"voicemail,omitempty"`
}

type CapabilitiesLanguageTTS struct {
	Engines map[string]*CapabilitiesLanguageTTSEngine `json:"engines,omitempty"`
}

type CapabilitiesLanguageTTSEngine struct {
	FlowTypes map[string]*CapabilitiesAvailability           `json:"flowTypes,omitempty"`
	Id        *string                                        `json:"id,omitempty"`
	IsDefault *bool                                          `json:"isDefault,omitempty"`
	Voices    map[string]*CapabilitiesLanguageTTSEngineVoice `json:"voices,omitempty"`
}

type CapabilitiesLanguageTTSEngineVoice struct {
	IsDefault *bool `json:"isDefault,omitempty"`
}

type CapabilitiesLimitCondition struct {
	FlowTypes   map[string]*CapabilitiesLimitCondition `json:"flowTypes,omitempty"`
	IsAvailable *bool                                  `json:"isAvailable,omitempty"`
	Value       *CapabilitiesLimitValue                `json:"value,omitempty"`
}

type CapabilitiesLimitValue struct {
	IntegerValue *int    `json:"integerValue,omitempty"`
	StringValue  *string `json:"stringValue,omitempty"`
}

type CapabilitiesNavigatorSupport struct {
	SupportedLanguages map[string]*CapabilitiesNavigatorSupportedLanguage `json:"supportedLanguages,omitempty"`
}

type CapabilitiesNavigatorSupportedLanguage struct {
}

type CapabilitiesNluSettings struct {
	Limits             map[string]int                      `json:"limits,omitempty"`
	SupportedLanguages []*CapabilitiesNluSupportedLanguage `json:"supportedLanguages,omitempty"`
}

type CapabilitiesNluSupport struct {
	FlowTypesToEngines map[string]map[string]string        `json:"flowTypesToEngines,omitempty"`
	Limits             map[string]int                      `json:"limits,omitempty"`
	NluEngines         map[string]*CapabilitiesNluSettings `json:"nluEngines,omitempty"`
	SupportedLanguages []*CapabilitiesNluSupportedLanguage `json:"supportedLanguages,omitempty"`
}

type CapabilitiesNluSupportedLanguage struct {
	IntentClassification *bool    `json:"intentClassification,omitempty"`
	Language             *string  `json:"language,omitempty"`
	SupportedEntityTypes []string `json:"supportedEntityTypes,omitempty"`
}

type CapabilitiesOrganization struct {
	Products []string `json:"products,omitempty"`
}

type CapabilitiesSTTConfiguration struct {
	SttEngines  map[string]*CapabilitiesSTTEngine `json:"sttEngines,omitempty"`
	SttSettings *CapabilitiesSTTSettings          `json:"sttSettings,omitempty"`
}

type CapabilitiesSTTEngine struct {
	IsDefault          *bool    `json:"isDefault,omitempty"`
	IsGrammarBased     *bool    `json:"isGrammarBased,omitempty"`
	Name               *string  `json:"name,omitempty"`
	ReplacedBy         *string  `json:"replacedBy,omitempty"`
	SupportedLanguages []string `json:"supportedLanguages,omitempty"`
}

type CapabilitiesSTTLanguageOverride struct {
	Engine *string `json:"engine,omitempty"`
}

type CapabilitiesSTTSettings struct {
	DefaultEngine     *string                                     `json:"defaultEngine,omitempty"`
	LanguageOverrides map[string]*CapabilitiesSTTLanguageOverride `json:"languageOverrides,omitempty"`
}

type CapabilitiesTTSConfiguration struct {
	Engines map[string]*CapabilitiesTTSEngine `json:"engines,omitempty"`
}

type CapabilitiesTTSEngine struct {
	IsSecure         *bool                            `json:"isSecure,omitempty"`
	MaxRequestLength *int                             `json:"maxRequestLength,omitempty"`
	Name             *string                          `json:"name,omitempty"`
	Voices           map[string]*CapabilitiesTTSVoice `json:"voices,omitempty"`
}

type CapabilitiesTTSVoice struct {
	DisplayName     *string  `json:"displayName,omitempty"`
	Gender          *string  `json:"gender,omitempty"`
	Language        *string  `json:"language,omitempty"`
	Name            *string  `json:"name,omitempty"`
	Provider        *string  `json:"provider,omitempty"`
	SupportedModels []string `json:"supportedModels,omitempty"`
	VoiceType       *string  `json:"voiceType,omitempty"`
}

type CapabilitiesUnavailableReason struct {
	CustomCondition      *string  `json:"customCondition,omitempty"`
	Enabled              *bool    `json:"enabled,omitempty"`
	ExceptionEncountered *bool    `json:"exceptionEncountered,omitempty"`
	Feature              *string  `json:"feature,omitempty"`
	FeaturesAllOf        []string `json:"featuresAllOf,omitempty"`
	FeaturesOneOf        []string `json:"featuresOneOf,omitempty"`
	ProductsAllOf        []string `json:"productsAllOf,omitempty"`
	ProductsOneOf        []string `json:"productsOneOf,omitempty"`
	UnavailableFeature   *string  `json:"unavailableFeature,omitempty"`
	UnavailableProduct   *string  `json:"unavailableProduct,omitempty"`
}

type CapabilitiesWorkitemEvent struct {
	Id *string `json:"id,omitempty"`
}

type CapabilitiesWorkitemsSupport struct {
	Events []*CapabilitiesWorkitemEvent `json:"events,omitempty"`
}

type Chat struct {
	JabberId *string `json:"jabberId,omitempty"`
}

type ConfusionDetails struct {
	Intents []*ConfusionIntentDetails `json:"intents,omitempty"`
}

type ConfusionInfo struct {
	Intents []*ConfusionIntentInfo `json:"intents,omitempty"`
}

type ConfusionIntentDetails struct {
	Id             *string               `json:"id,omitempty"`
	Name           *string               `json:"name,omitempty"`
	SelfUri        *string               `json:"selfUri,omitempty"`
	UtteranceCount *int                  `json:"utteranceCount,omitempty"`
	Utterances     []*ConfusionUtterance `json:"utterances,omitempty"`
}

type ConfusionIntentInfo struct {
	Id             *string `json:"id,omitempty"`
	Name           *string `json:"name,omitempty"`
	UtteranceCount *int    `json:"utteranceCount,omitempty"`
}

type ConfusionUtterance struct {
	Id         *string  `json:"id,omitempty"`
	Similarity *float32 `json:"similarity,omitempty"`
	Text       *string  `json:"text,omitempty"`
}

type ConsumedResourcesEntityListing struct {
	Entities    []*Dependency `json:"entities,omitempty"`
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

type ConsumingResourcesEntityListing struct {
	Entities    []*Dependency `json:"entities,omitempty"`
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

type Contact struct {
	Address     *string `json:"address,omitempty"`
	CountryCode *string `json:"countryCode,omitempty"`
	Display     *string `json:"display,omitempty"`
	Extension   *string `json:"extension,omitempty"`
	Integration *string `json:"integration,omitempty"`
	MediaType   *string `json:"mediaType,omitempty"`
	Type        *string `json:"type,omitempty"`
}

type CriteriaCategoryInfo struct {
	CategoryId   *string `json:"categoryId,omitempty"`
	DisplayOrder *int    `json:"displayOrder,omitempty"`
}

type CriteriaGroup struct {
	And      []*CriteriaItem `json:"and,omitempty"`
	Criteria *CriteriaItem   `json:"criteria,omitempty"`
	Not      []*CriteriaItem `json:"not,omitempty"`
	Or       []*CriteriaItem `json:"or,omitempty"`
}

type CriteriaItem struct {
	Key      *string `json:"key,omitempty"`
	Operator *string `json:"operator,omitempty"`
	Value    *string `json:"value,omitempty"`
}

type CriteriaQuery struct {
	Query []*CriteriaGroup `json:"query"`
}

type DataTable struct {
	Description *string             `json:"description,omitempty"`
	Division    *WritableDivision   `json:"division,omitempty"`
	Id          *string             `json:"id,omitempty"`
	Name        *string             `json:"name,omitempty"`
	Schema      *JsonSchemaDocument `json:"schema,omitempty"`
	SelfUri     *string             `json:"selfUri,omitempty"`
}

type DataTableExportJob struct {
	CountRecordsProcessed *int                  `json:"countRecordsProcessed,omitempty"`
	DateCompleted         *string               `json:"dateCompleted,omitempty"`
	DateCreated           *string               `json:"dateCreated,omitempty"`
	DownloadURI           *string               `json:"downloadURI,omitempty"`
	ErrorInformation      *ErrorBody            `json:"errorInformation,omitempty"`
	Id                    *string               `json:"id,omitempty"`
	Name                  *string               `json:"name,omitempty"`
	Owner                 *AddressableEntityRef `json:"owner,omitempty"`
	SelfUri               *string               `json:"selfUri,omitempty"`
	Status                string                `json:"status"`
}

type DataTableImportEntityListing struct {
	Entities   []*DataTableImportJob `json:"entities,omitempty"`
	PageCount  *int                  `json:"pageCount,omitempty"`
	PageNumber *int                  `json:"pageNumber,omitempty"`
	PageSize   *int                  `json:"pageSize,omitempty"`
	Total      *int64                `json:"total,omitempty"`
}

type DataTableImportJob struct {
	CountRecordsDeleted *int                  `json:"countRecordsDeleted,omitempty"`
	CountRecordsFailed  *int                  `json:"countRecordsFailed,omitempty"`
	CountRecordsUpdated *int                  `json:"countRecordsUpdated,omitempty"`
	DateCompleted       *string               `json:"dateCompleted,omitempty"`
	DateCreated         *string               `json:"dateCreated,omitempty"`
	ErrorInformation    *ErrorBody            `json:"errorInformation,omitempty"`
	Id                  *string               `json:"id,omitempty"`
	ImportMode          *string               `json:"importMode,omitempty"`
	Name                *string               `json:"name,omitempty"`
	Owner               *AddressableEntityRef `json:"owner,omitempty"`
	SelfUri             *string               `json:"selfUri,omitempty"`
	Status              string                `json:"status"`
	UploadHeaders       map[string]string     `json:"uploadHeaders,omitempty"`
	UploadURI           *string               `json:"uploadURI,omitempty"`
}

type DataTableRowEntityListing struct {
	Entities    []map[string]map[string]any `json:"entities,omitempty"`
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

type DataTablesDomainEntityListing struct {
	Entities    []*DataTable `json:"entities,omitempty"`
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

type Dependency struct {
	Deleted      *bool   `json:"deleted,omitempty"`
	Id           *string `json:"id,omitempty"`
	Name         *string `json:"name,omitempty"`
	SelfUri      *string `json:"selfUri,omitempty"`
	StateUnknown *bool   `json:"stateUnknown,omitempty"`
	Type         *string `json:"type,omitempty"`
	Updated      *bool   `json:"updated,omitempty"`
	Version      *string `json:"version,omitempty"`
}

type DependencyObject struct {
	ConsumedResources  []*Dependency `json:"consumedResources,omitempty"`
	ConsumingResources []*Dependency `json:"consumingResources,omitempty"`
	Deleted            *bool         `json:"deleted,omitempty"`
	Id                 *string       `json:"id,omitempty"`
	Name               *string       `json:"name,omitempty"`
	SelfUri            *string       `json:"selfUri,omitempty"`
	StateUnknown       *bool         `json:"stateUnknown,omitempty"`
	Type               *string       `json:"type,omitempty"`
	Updated            *bool         `json:"updated,omitempty"`
	Version            *string       `json:"version,omitempty"`
}

type DependencyObjectEntityListing struct {
	Entities    []*DependencyObject `json:"entities,omitempty"`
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

type DependencyStatus struct {
	BuildId       *string          `json:"buildId,omitempty"`
	Client        *DomainEntityRef `json:"client,omitempty"`
	DateCompleted *string          `json:"dateCompleted,omitempty"`
	DateStarted   *string          `json:"dateStarted,omitempty"`
	FailedObjects []*FailedObject  `json:"failedObjects,omitempty"`
	Id            *string          `json:"id,omitempty"`
	Name          *string          `json:"name,omitempty"`
	SelfUri       *string          `json:"selfUri,omitempty"`
	Status        *string          `json:"status,omitempty"`
	User          *User            `json:"user,omitempty"`
}

type DependencyType struct {
	Id        *string `json:"id,omitempty"`
	Name      *string `json:"name,omitempty"`
	SelfUri   *string `json:"selfUri,omitempty"`
	Versioned *bool   `json:"versioned,omitempty"`
}

type DependencyTypeEntityListing struct {
	Entities    []*DependencyType `json:"entities,omitempty"`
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

type Detail struct {
	EntityId   *string `json:"entityId,omitempty"`
	EntityName *string `json:"entityName,omitempty"`
	ErrorCode  *string `json:"errorCode,omitempty"`
	FieldName  *string `json:"fieldName,omitempty"`
}

type Division struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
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

type EmergencyCallFlow struct {
	EmergencyFlow *DomainEntityRef   `json:"emergencyFlow,omitempty"`
	Ivrs          []*DomainEntityRef `json:"ivrs,omitempty"`
}

type EmergencyGroup struct {
	CreatedBy          *string              `json:"createdBy,omitempty"`
	CreatedByApp       *string              `json:"createdByApp,omitempty"`
	DateCreated        *string              `json:"dateCreated,omitempty"`
	DateModified       *string              `json:"dateModified,omitempty"`
	Description        *string              `json:"description,omitempty"`
	Division           *WritableDivision    `json:"division,omitempty"`
	EmergencyCallFlows []*EmergencyCallFlow `json:"emergencyCallFlows,omitempty"`
	Enabled            *bool                `json:"enabled,omitempty"`
	Id                 *string              `json:"id,omitempty"`
	ModifiedBy         *string              `json:"modifiedBy,omitempty"`
	ModifiedByApp      *string              `json:"modifiedByApp,omitempty"`
	Name               string               `json:"name"`
	SelfUri            *string              `json:"selfUri,omitempty"`
	State              *string              `json:"state,omitempty"`
	Version            *int                 `json:"version,omitempty"`
}

type EmergencyGroupDivisionView struct {
	Division *WritableDivision `json:"division,omitempty"`
	Id       *string           `json:"id,omitempty"`
	Name     string            `json:"name"`
	SelfUri  *string           `json:"selfUri,omitempty"`
}

type EmergencyGroupDivisionViewEntityListing struct {
	Entities              []*EmergencyGroupDivisionView `json:"entities,omitempty"`
	FirstUri              *string                       `json:"firstUri,omitempty"`
	LastUri               *string                       `json:"lastUri,omitempty"`
	NextUri               *string                       `json:"nextUri,omitempty"`
	PageCount             *int                          `json:"pageCount,omitempty"`
	PageNumber            *int                          `json:"pageNumber,omitempty"`
	PageSize              *int                          `json:"pageSize,omitempty"`
	PreviousUri           *string                       `json:"previousUri,omitempty"`
	SelfUri               *string                       `json:"selfUri,omitempty"`
	Total                 *int64                        `json:"total,omitempty"`
	TotalNumberOfEntities *int64                        `json:"totalNumberOfEntities,omitempty"`
}

type EmergencyGroupListing struct {
	Entities    []*EmergencyGroup `json:"entities,omitempty"`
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

type ExecutionDataEntity struct {
	DownloadUri *string `json:"downloadUri,omitempty"`
	Failed      *bool   `json:"failed,omitempty"`
	Id          *string `json:"id,omitempty"`
	StatusCode  *string `json:"statusCode,omitempty"`
}

type ExecutionDataFlowSettingsResponse struct {
	DateModified     *string          `json:"dateModified,omitempty"`
	Enabled          *bool            `json:"enabled,omitempty"`
	Id               *string          `json:"id,omitempty"`
	ModifiedBy       *UserReference   `json:"modifiedBy,omitempty"`
	ModifiedByClient *DomainEntityRef `json:"modifiedByClient,omitempty"`
	Name             *string          `json:"name,omitempty"`
	SelfUri          *string          `json:"selfUri,omitempty"`
}

type ExecutionDataRequest struct {
	Ids []string `json:"ids"`
}

type ExecutionDataSettingsRequest struct {
	Enabled bool `json:"enabled"`
}

type ExportDetails struct {
	ExportType *string                 `json:"exportType,omitempty"`
	FileName   *string                 `json:"fileName,omitempty"`
	Flow       *ArchitectFlowReference `json:"flow"`
}

type FailedObject struct {
	ErrorCode *string `json:"errorCode,omitempty"`
	Id        *string `json:"id,omitempty"`
	Name      *string `json:"name,omitempty"`
	Version   *string `json:"version,omitempty"`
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

type FlowCharacteristics struct {
	Communications        *bool `json:"communications,omitempty"`
	EventError            *bool `json:"eventError,omitempty"`
	EventOther            *bool `json:"eventOther,omitempty"`
	EventWarning          *bool `json:"eventWarning,omitempty"`
	ExecutionInputOutputs *bool `json:"executionInputOutputs,omitempty"`
	ExecutionItems        *bool `json:"executionItems,omitempty"`
	Names                 *bool `json:"names,omitempty"`
	Variables             *bool `json:"variables,omitempty"`
}

type FlowDivisionView struct {
	DebugVersion       *FlowVersion         `json:"debugVersion,omitempty"`
	Description        *string              `json:"description,omitempty"`
	Division           *WritableDivision    `json:"division,omitempty"`
	Id                 *string              `json:"id,omitempty"`
	InputSchema        *JsonSchemaDocument  `json:"inputSchema,omitempty"`
	Name               string               `json:"name"`
	OutputSchema       *JsonSchemaDocument  `json:"outputSchema,omitempty"`
	PublishedVersion   *FlowVersion         `json:"publishedVersion,omitempty"`
	SelfUri            *string              `json:"selfUri,omitempty"`
	SupportedLanguages []*SupportedLanguage `json:"supportedLanguages,omitempty"`
	Type               *string              `json:"type,omitempty"`
}

type FlowDivisionViewEntityListing struct {
	Entities    []*FlowDivisionView `json:"entities,omitempty"`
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

type FlowEntityListing struct {
	Entities    []*Flow `json:"entities,omitempty"`
	FirstUri    *string `json:"firstUri,omitempty"`
	LastUri     *string `json:"lastUri,omitempty"`
	NextUri     *string `json:"nextUri,omitempty"`
	PageCount   *int    `json:"pageCount,omitempty"`
	PageNumber  *int    `json:"pageNumber,omitempty"`
	PageSize    *int    `json:"pageSize,omitempty"`
	PreviousUri *string `json:"previousUri,omitempty"`
	SelfUri     *string `json:"selfUri,omitempty"`
	Total       *int64  `json:"total,omitempty"`
}

type FlowExecutionDataQueryResult struct {
	ConversationId    *string `json:"conversationId,omitempty"`
	EndDateTime       *string `json:"endDateTime,omitempty"`
	FlowErrorReason   *string `json:"flowErrorReason,omitempty"`
	FlowId            *string `json:"flowId,omitempty"`
	FlowName          *string `json:"flowName,omitempty"`
	FlowType          *string `json:"flowType,omitempty"`
	FlowVersion       *string `json:"flowVersion,omitempty"`
	FlowWarningReason *string `json:"flowWarningReason,omitempty"`
	Id                *string `json:"id,omitempty"`
	Name              *string `json:"name,omitempty"`
	SelfUri           *string `json:"selfUri,omitempty"`
	StartDateTime     *string `json:"startDateTime,omitempty"`
	WorkitemId        *string `json:"workitemId,omitempty"`
}

type FlowExecutionLaunchRequest struct {
	FlowId      string                    `json:"flowId"`
	FlowVersion *string                   `json:"flowVersion,omitempty"`
	InputData   map[string]map[string]any `json:"inputData,omitempty"`
	Name        *string                   `json:"name,omitempty"`
}

type FlowExecutionLaunchResponse struct {
	FlowVersion *DomainEntityRef `json:"flowVersion,omitempty"`
	Id          *string          `json:"id,omitempty"`
	Name        *string          `json:"name,omitempty"`
	SelfUri     *string          `json:"selfUri,omitempty"`
}

type FlowHealth struct {
	FlowVersionInfo *FlowHealthVersionInfo  `json:"flowVersionInfo,omitempty"`
	Intents         []*FlowHealthIntentInfo `json:"intents,omitempty"`
	LanguageInfo    map[string]*LocaleInfo  `json:"languageInfo,omitempty"`
	SelfUri         *string                 `json:"selfUri,omitempty"`
}

type FlowHealthErrorInfo struct {
	Code              *string                   `json:"code,omitempty"`
	Message           *string                   `json:"message,omitempty"`
	MessageParams     map[string]map[string]any `json:"messageParams,omitempty"`
	MessageWithParams *string                   `json:"messageWithParams,omitempty"`
}

type FlowHealthIntent struct {
	FlowVersionInfo *FlowHealthIntentVersionInfo `json:"flowVersionInfo,omitempty"`
	Health          *HealthInfo                  `json:"health,omitempty"`
	Id              *string                      `json:"id,omitempty"`
	Language        *string                      `json:"language,omitempty"`
	Name            *string                      `json:"name,omitempty"`
	SelfUri         *string                      `json:"selfUri,omitempty"`
}

type FlowHealthIntentInfo struct {
	Id             *string                  `json:"id,omitempty"`
	LanguageHealth map[string]*LocaleHealth `json:"languageHealth,omitempty"`
	Name           *string                  `json:"name,omitempty"`
	SelfUri        *string                  `json:"selfUri,omitempty"`
}

type FlowHealthIntentUtterance struct {
	ConfusionInfo           *ConfusionInfo `json:"confusionInfo,omitempty"`
	Id                      *string        `json:"id,omitempty"`
	IssueCount              *int64         `json:"issueCount,omitempty"`
	OutlierInfo             *OutlierInfo   `json:"outlierInfo,omitempty"`
	StaticValidationResults []string       `json:"staticValidationResults,omitempty"`
	Text                    *string        `json:"text,omitempty"`
}

type FlowHealthIntentVersionInfo struct {
	FlowVersion *AddressableEntityRef `json:"flowVersion,omitempty"`
	NluDomain   *AddressableEntityRef `json:"nluDomain,omitempty"`
	NluVersion  *AddressableEntityRef `json:"nluVersion,omitempty"`
}

type FlowHealthUtterance struct {
	ConfusionInfo           *ConfusionDetails `json:"confusionInfo,omitempty"`
	Id                      *string           `json:"id,omitempty"`
	IssueCount              *int64            `json:"issueCount,omitempty"`
	Language                *string           `json:"language,omitempty"`
	OutlierInfo             *OutlierInfo      `json:"outlierInfo,omitempty"`
	SelfUri                 *string           `json:"selfUri,omitempty"`
	StaticValidationResults []string          `json:"staticValidationResults,omitempty"`
	Text                    *string           `json:"text,omitempty"`
}

type FlowHealthVersionInfo struct {
	FlowVersion *AddressableEntityRef `json:"flowVersion,omitempty"`
	NluDomain   *AddressableEntityRef `json:"nluDomain,omitempty"`
}

type FlowLogLevel struct {
	Characteristics *FlowCharacteristics `json:"characteristics,omitempty"`
	Level           *string              `json:"level,omitempty"`
}

type FlowLogLevelCharacteristicsDefinition struct {
	DependsOn    *FlowCharacteristics `json:"dependsOn,omitempty"`
	Id           *string              `json:"id,omitempty"`
	MinimumLevel *string              `json:"minimumLevel,omitempty"`
}

type FlowLogLevelCharacteristicsDefinitions struct {
	Characteristics []*FlowLogLevelCharacteristicsDefinition `json:"characteristics,omitempty"`
	LogLevels       []*FlowLogLevel                          `json:"logLevels,omitempty"`
}

type FlowLogLevelRequest struct {
	LogLevelCharacteristics *FlowLogLevel `json:"logLevelCharacteristics"`
}

type FlowMilestone struct {
	Description *string           `json:"description,omitempty"`
	Division    *WritableDivision `json:"division,omitempty"`
	Id          *string           `json:"id,omitempty"`
	Name        string            `json:"name"`
	SelfUri     *string           `json:"selfUri,omitempty"`
}

type FlowMilestoneDivisionView struct {
	Division *WritableDivision `json:"division,omitempty"`
	Id       *string           `json:"id,omitempty"`
	Name     string            `json:"name"`
	SelfUri  *string           `json:"selfUri,omitempty"`
}

type FlowMilestoneDivisionViewEntityListing struct {
	Entities    []*FlowMilestoneDivisionView `json:"entities,omitempty"`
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

type FlowMilestoneListing struct {
	Entities    []*FlowMilestone `json:"entities,omitempty"`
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

type FlowOutcome struct {
	CurrentOperation *Operation        `json:"currentOperation,omitempty"`
	Description      *string           `json:"description,omitempty"`
	Division         *WritableDivision `json:"division,omitempty"`
	Id               *string           `json:"id,omitempty"`
	Name             string            `json:"name"`
	SelfUri          *string           `json:"selfUri,omitempty"`
}

type FlowOutcomeDivisionView struct {
	Division *WritableDivision `json:"division,omitempty"`
	Id       *string           `json:"id,omitempty"`
	Name     string            `json:"name"`
	SelfUri  *string           `json:"selfUri,omitempty"`
}

type FlowOutcomeDivisionViewEntityListing struct {
	Entities    []*FlowOutcomeDivisionView `json:"entities,omitempty"`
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

type FlowOutcomeListing struct {
	Entities    []*FlowOutcome `json:"entities,omitempty"`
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

type FlowResultEntityListing struct {
	Entities    []*FlowExecutionDataQueryResult `json:"entities,omitempty"`
	FirstUri    *string                         `json:"firstUri,omitempty"`
	LastUri     *string                         `json:"lastUri,omitempty"`
	NextUri     *string                         `json:"nextUri,omitempty"`
	PageCount   *int                            `json:"pageCount,omitempty"`
	PageNumber  *int                            `json:"pageNumber,omitempty"`
	PageSize    *int                            `json:"pageSize,omitempty"`
	PreviousUri *string                         `json:"previousUri,omitempty"`
	SelfUri     *string                         `json:"selfUri,omitempty"`
	Total       *int64                          `json:"total,omitempty"`
}

type FlowRuntimeExecution struct {
	CompletionReason *string                   `json:"completionReason,omitempty"`
	Conversation     *DomainEntityRef          `json:"conversation,omitempty"`
	DateCompleted    *string                   `json:"dateCompleted,omitempty"`
	DateLaunched     string                    `json:"dateLaunched"`
	FlowErrorInfo    *ErrorBody                `json:"flowErrorInfo,omitempty"`
	FlowVersion      *FlowVersion              `json:"flowVersion"`
	Id               *string                   `json:"id,omitempty"`
	Name             *string                   `json:"name,omitempty"`
	OutputData       map[string]map[string]any `json:"outputData,omitempty"`
	SelfUri          *string                   `json:"selfUri,omitempty"`
	Status           string                    `json:"status"`
}

type FlowSettingsResponse struct {
	DateModified            *string          `json:"dateModified,omitempty"`
	Id                      *string          `json:"id,omitempty"`
	LogLevelCharacteristics *FlowLogLevel    `json:"logLevelCharacteristics,omitempty"`
	ModifiedBy              *UserReference   `json:"modifiedBy,omitempty"`
	ModifiedByClient        *DomainEntityRef `json:"modifiedByClient,omitempty"`
	Name                    *string          `json:"name,omitempty"`
	SelfUri                 *string          `json:"selfUri,omitempty"`
	Type                    *string          `json:"type,omitempty"`
}

type FlowSettingsResponseEntityListing struct {
	Entities    []*FlowSettingsResponse `json:"entities,omitempty"`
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

type FlowVersionEntityListing struct {
	Entities    []*FlowVersion `json:"entities,omitempty"`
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

type FlowsQueryCriteriaResponse struct {
	ActionTypes  []string         `json:"actionTypes,omitempty"`
	Criteria     []*QueryCriteria `json:"criteria,omitempty"`
	ErrorCodes   []string         `json:"errorCodes,omitempty"`
	FlowTypes    []string         `json:"flowTypes,omitempty"`
	WarningCodes []string         `json:"warningCodes,omitempty"`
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

type GetFlowExecutionDataJobResult struct {
	Entities []*ExecutionDataEntity `json:"entities,omitempty"`
	Id       *string                `json:"id,omitempty"`
	JobState *string                `json:"jobState,omitempty"`
	Name     *string                `json:"name,omitempty"`
	SelfUri  *string                `json:"selfUri,omitempty"`
}

type Grammar struct {
	Description *string            `json:"description,omitempty"`
	Id          *string            `json:"id,omitempty"`
	Languages   []*GrammarLanguage `json:"languages,omitempty"`
	Name        *string            `json:"name,omitempty"`
	SelfUri     *string            `json:"selfUri,omitempty"`
}

type GrammarFileUploadRequest struct {
	FileType *string `json:"fileType,omitempty"`
}

type GrammarLanguage struct {
	DtmfFileMetadata  *GrammarLanguageFileMetadata `json:"dtmfFileMetadata,omitempty"`
	DtmfFileUrl       *string                      `json:"dtmfFileUrl,omitempty"`
	GrammarId         *string                      `json:"grammarId,omitempty"`
	Id                *string                      `json:"id,omitempty"`
	Language          *string                      `json:"language,omitempty"`
	SelfUri           *string                      `json:"selfUri,omitempty"`
	VoiceFileMetadata *GrammarLanguageFileMetadata `json:"voiceFileMetadata,omitempty"`
	VoiceFileUrl      *string                      `json:"voiceFileUrl,omitempty"`
}

type GrammarLanguageFileMetadata struct {
	DateUploaded  *string `json:"dateUploaded,omitempty"`
	FileName      *string `json:"fileName,omitempty"`
	FileSizeBytes *int    `json:"fileSizeBytes,omitempty"`
	FileType      *string `json:"fileType,omitempty"`
}

type GrammarLanguageUpdate struct {
	DtmfFileMetadata  *GrammarLanguageFileMetadata `json:"dtmfFileMetadata,omitempty"`
	VoiceFileMetadata *GrammarLanguageFileMetadata `json:"voiceFileMetadata,omitempty"`
}

type GrammarListing struct {
	Entities    []*Grammar `json:"entities,omitempty"`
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

type HealthInfo struct {
	ErrorInfo               *FlowHealthErrorInfo         `json:"errorInfo,omitempty"`
	IssueCount              *int64                       `json:"issueCount,omitempty"`
	OverallScore            *float32                     `json:"overallScore,omitempty"`
	StaticValidationResults []string                     `json:"staticValidationResults,omitempty"`
	Status                  *string                      `json:"status,omitempty"`
	Utterances              []*FlowHealthIntentUtterance `json:"utterances,omitempty"`
}

type HistoryEntry struct {
	Action                     *string          `json:"action,omitempty"`
	AgenticVirtualAgentEnabled *bool            `json:"agenticVirtualAgentEnabled,omitempty"`
	Client                     *DomainEntityRef `json:"client,omitempty"`
	Resource                   *string          `json:"resource,omitempty"`
	Secure                     *bool            `json:"secure,omitempty"`
	Timestamp                  *string          `json:"timestamp,omitempty"`
	User                       *User            `json:"user,omitempty"`
	Version                    *string          `json:"version,omitempty"`
	VirtualAgentEnabled        *bool            `json:"virtualAgentEnabled,omitempty"`
}

type HistoryListing struct {
	ActionName         *string           `json:"actionName,omitempty"`
	ActionStatus       *string           `json:"actionStatus,omitempty"`
	Client             *DomainEntityRef  `json:"client,omitempty"`
	Complete           *bool             `json:"complete,omitempty"`
	Completed          *string           `json:"completed,omitempty"`
	Description        *string           `json:"description,omitempty"`
	Entities           []*HistoryEntry   `json:"entities,omitempty"`
	ErrorCode          *string           `json:"errorCode,omitempty"`
	ErrorDetails       []*Detail         `json:"errorDetails,omitempty"`
	ErrorMessage       *string           `json:"errorMessage,omitempty"`
	ErrorMessageParams map[string]string `json:"errorMessageParams,omitempty"`
	Id                 *string           `json:"id,omitempty"`
	Name               *string           `json:"name,omitempty"`
	PageCount          *int              `json:"pageCount,omitempty"`
	PageNumber         *int              `json:"pageNumber,omitempty"`
	PageSize           *int              `json:"pageSize,omitempty"`
	Started            *string           `json:"started,omitempty"`
	System             *bool             `json:"system,omitempty"`
	Total              *int64            `json:"total,omitempty"`
	User               *User             `json:"user,omitempty"`
}

type IVR struct {
	ClosedHoursFlow  *DomainEntityRef  `json:"closedHoursFlow,omitempty"`
	CreatedBy        *string           `json:"createdBy,omitempty"`
	CreatedByApp     *string           `json:"createdByApp,omitempty"`
	DateCreated      *string           `json:"dateCreated,omitempty"`
	DateModified     *string           `json:"dateModified,omitempty"`
	Description      *string           `json:"description,omitempty"`
	Division         *WritableDivision `json:"division,omitempty"`
	Dnis             []string          `json:"dnis,omitempty"`
	HolidayHoursFlow *DomainEntityRef  `json:"holidayHoursFlow,omitempty"`
	Id               *string           `json:"id,omitempty"`
	ModifiedBy       *string           `json:"modifiedBy,omitempty"`
	ModifiedByApp    *string           `json:"modifiedByApp,omitempty"`
	Name             string            `json:"name"`
	OpenHoursFlow    *DomainEntityRef  `json:"openHoursFlow,omitempty"`
	ScheduleGroup    *DomainEntityRef  `json:"scheduleGroup,omitempty"`
	SelfUri          *string           `json:"selfUri,omitempty"`
	State            *string           `json:"state,omitempty"`
	Version          *int              `json:"version,omitempty"`
}

type IVRDivisionView struct {
	Division *WritableDivision `json:"division,omitempty"`
	Id       *string           `json:"id,omitempty"`
	Name     string            `json:"name"`
	SelfUri  *string           `json:"selfUri,omitempty"`
}

type IVRDivisionViewEntityListing struct {
	Entities              []*IVRDivisionView `json:"entities,omitempty"`
	FirstUri              *string            `json:"firstUri,omitempty"`
	LastUri               *string            `json:"lastUri,omitempty"`
	NextUri               *string            `json:"nextUri,omitempty"`
	PageCount             *int               `json:"pageCount,omitempty"`
	PageNumber            *int               `json:"pageNumber,omitempty"`
	PageSize              *int               `json:"pageSize,omitempty"`
	PreviousUri           *string            `json:"previousUri,omitempty"`
	SelfUri               *string            `json:"selfUri,omitempty"`
	Total                 *int64             `json:"total,omitempty"`
	TotalNumberOfEntities *int64             `json:"totalNumberOfEntities,omitempty"`
}

type IVREntityListing struct {
	Entities              []*IVR  `json:"entities,omitempty"`
	FirstUri              *string `json:"firstUri,omitempty"`
	LastUri               *string `json:"lastUri,omitempty"`
	NextUri               *string `json:"nextUri,omitempty"`
	PageCount             *int    `json:"pageCount,omitempty"`
	PageNumber            *int    `json:"pageNumber,omitempty"`
	PageSize              *int    `json:"pageSize,omitempty"`
	PreviousUri           *string `json:"previousUri,omitempty"`
	SelfUri               *string `json:"selfUri,omitempty"`
	Total                 *int64  `json:"total,omitempty"`
	TotalNumberOfEntities *int64  `json:"totalNumberOfEntities,omitempty"`
}

type IVRIdentityResolutionConfig struct {
	Division          *WritableStarrableDivision `json:"division,omitempty"`
	ResolveIdentities bool                       `json:"resolveIdentities"`
	SelfUri           *string                    `json:"selfUri,omitempty"`
}

type Image struct {
	ImageUri   *string `json:"imageUri,omitempty"`
	Resolution *string `json:"resolution,omitempty"`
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

type Limit struct {
	Key       *string `json:"key,omitempty"`
	Namespace *string `json:"namespace,omitempty"`
	Value     *int64  `json:"value,omitempty"`
}

type LocaleFlowVersionInfo struct {
	NluVersion *AddressableEntityRef `json:"nluVersion,omitempty"`
}

type LocaleHealth struct {
	IssueCount              *int64   `json:"issueCount,omitempty"`
	OverallScore            *float32 `json:"overallScore,omitempty"`
	StaticValidationResults []string `json:"staticValidationResults,omitempty"`
}

type LocaleInfo struct {
	ErrorInfo       *FlowHealthErrorInfo   `json:"errorInfo,omitempty"`
	FlowVersionInfo *LocaleFlowVersionInfo `json:"flowVersionInfo,omitempty"`
	Status          *string                `json:"status,omitempty"`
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

type MediaSummary struct {
	ContactCenter *MediaSummaryDetail `json:"contactCenter,omitempty"`
	Enterprise    *MediaSummaryDetail `json:"enterprise,omitempty"`
}

type MediaSummaryDetail struct {
	Active *int `json:"active,omitempty"`
	Acw    *int `json:"acw,omitempty"`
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

type OutlierInfo struct {
	Outlier *bool    `json:"outlier,omitempty"`
	Score   *float32 `json:"score,omitempty"`
}

type PresenceDefinition struct {
	Id             *string `json:"id,omitempty"`
	SelfUri        *string `json:"selfUri,omitempty"`
	SystemPresence *string `json:"systemPresence,omitempty"`
}

type Prompt struct {
	CurrentOperation *Operation                 `json:"currentOperation,omitempty"`
	Description      *string                    `json:"description,omitempty"`
	Division         *WritableStarrableDivision `json:"division,omitempty"`
	Id               *string                    `json:"id,omitempty"`
	Name             string                     `json:"name"`
	Resources        []*PromptAsset             `json:"resources,omitempty"`
	SelfUri          *string                    `json:"selfUri,omitempty"`
}

type PromptAsset struct {
	AudioFormat     *AudioFormat        `json:"audioFormat,omitempty"`
	DurationSeconds *float64            `json:"durationSeconds,omitempty"`
	Id              *string             `json:"id,omitempty"`
	Language        *string             `json:"language,omitempty"`
	LanguageDefault *bool               `json:"languageDefault,omitempty"`
	MediaUri        *string             `json:"mediaUri,omitempty"`
	Name            *string             `json:"name,omitempty"`
	PromptId        *string             `json:"promptId,omitempty"`
	SelfUri         *string             `json:"selfUri,omitempty"`
	Tags            map[string][]string `json:"tags,omitempty"`
	Text            *string             `json:"text,omitempty"`
	TtsString       *string             `json:"ttsString,omitempty"`
	UploadStatus    *string             `json:"uploadStatus,omitempty"`
	UploadUri       *string             `json:"uploadUri,omitempty"`
}

type PromptAssetCreate struct {
	AudioFormat     *AudioFormat        `json:"audioFormat,omitempty"`
	DurationSeconds *float64            `json:"durationSeconds,omitempty"`
	Id              *string             `json:"id,omitempty"`
	Language        string              `json:"language"`
	LanguageDefault *bool               `json:"languageDefault,omitempty"`
	MediaUri        *string             `json:"mediaUri,omitempty"`
	Name            *string             `json:"name,omitempty"`
	PromptId        *string             `json:"promptId,omitempty"`
	SelfUri         *string             `json:"selfUri,omitempty"`
	Tags            map[string][]string `json:"tags,omitempty"`
	Text            *string             `json:"text,omitempty"`
	TtsString       *string             `json:"ttsString,omitempty"`
	UploadStatus    *string             `json:"uploadStatus,omitempty"`
	UploadUri       *string             `json:"uploadUri,omitempty"`
}

type PromptAssetEntityListing struct {
	Entities    []*PromptAsset `json:"entities,omitempty"`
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

type PromptEntityListing struct {
	Entities    []*Prompt `json:"entities,omitempty"`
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

type QueryCriteria struct {
	CategoryInfo   *CriteriaCategoryInfo `json:"categoryInfo,omitempty"`
	CriteriaGroups []string              `json:"criteriaGroups,omitempty"`
	CriteriaKey    *string               `json:"criteriaKey,omitempty"`
	DataType       *string               `json:"dataType,omitempty"`
	Description    *string               `json:"description,omitempty"`
	Operators      []string              `json:"operators,omitempty"`
}

type RegisterArchitectExportJob struct {
	Flows []*ExportDetails `json:"flows"`
}

type RegisterArchitectExportJobResponse struct {
	Id         *string `json:"id,omitempty"`
	SelfUri    *string `json:"selfUri,omitempty"`
	Status     *string `json:"status,omitempty"`
	TotalFlows *int    `json:"totalFlows,omitempty"`
}

type RegisterArchitectJobRequest struct {
	CreateStubs *bool `json:"createStubs,omitempty"`
}

type RegisterArchitectJobResponse struct {
	Headers      map[string]string `json:"headers,omitempty"`
	Id           *string           `json:"id,omitempty"`
	PresignedUrl *string           `json:"presignedUrl,omitempty"`
	SelfUri      *string           `json:"selfUri,omitempty"`
}

type RegisterArchitectValidateJob struct {
	Flows []*ValidateDetails `json:"flows"`
}

type RegisterArchitectValidateJobResponse struct {
	Id         *string `json:"id,omitempty"`
	SelfUri    *string `json:"selfUri,omitempty"`
	Status     *string `json:"status,omitempty"`
	TotalFlows *int    `json:"totalFlows,omitempty"`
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

type RoutingStatus struct {
	StartTime *string `json:"startTime,omitempty"`
	Status    *string `json:"status,omitempty"`
	UserId    *string `json:"userId,omitempty"`
}

type Schedule struct {
	CreatedBy     *string           `json:"createdBy,omitempty"`
	CreatedByApp  *string           `json:"createdByApp,omitempty"`
	DateCreated   *string           `json:"dateCreated,omitempty"`
	DateModified  *string           `json:"dateModified,omitempty"`
	Description   *string           `json:"description,omitempty"`
	Division      *WritableDivision `json:"division,omitempty"`
	End           string            `json:"end"`
	Id            *string           `json:"id,omitempty"`
	ModifiedBy    *string           `json:"modifiedBy,omitempty"`
	ModifiedByApp *string           `json:"modifiedByApp,omitempty"`
	Name          string            `json:"name"`
	Rrule         *string           `json:"rrule,omitempty"`
	SelfUri       *string           `json:"selfUri,omitempty"`
	Start         string            `json:"start"`
	State         *string           `json:"state,omitempty"`
	Version       *int              `json:"version,omitempty"`
}

type ScheduleDivisionViewEntityListing struct {
	Entities              []*SchedulesDivisionView `json:"entities,omitempty"`
	FirstUri              *string                  `json:"firstUri,omitempty"`
	LastUri               *string                  `json:"lastUri,omitempty"`
	NextUri               *string                  `json:"nextUri,omitempty"`
	PageCount             *int                     `json:"pageCount,omitempty"`
	PageNumber            *int                     `json:"pageNumber,omitempty"`
	PageSize              *int                     `json:"pageSize,omitempty"`
	PreviousUri           *string                  `json:"previousUri,omitempty"`
	SelfUri               *string                  `json:"selfUri,omitempty"`
	Total                 *int64                   `json:"total,omitempty"`
	TotalNumberOfEntities *int64                   `json:"totalNumberOfEntities,omitempty"`
}

type ScheduleEntityListing struct {
	Entities              []*Schedule `json:"entities,omitempty"`
	FirstUri              *string     `json:"firstUri,omitempty"`
	LastUri               *string     `json:"lastUri,omitempty"`
	NextUri               *string     `json:"nextUri,omitempty"`
	PageCount             *int        `json:"pageCount,omitempty"`
	PageNumber            *int        `json:"pageNumber,omitempty"`
	PageSize              *int        `json:"pageSize,omitempty"`
	PreviousUri           *string     `json:"previousUri,omitempty"`
	SelfUri               *string     `json:"selfUri,omitempty"`
	Total                 *int64      `json:"total,omitempty"`
	TotalNumberOfEntities *int64      `json:"totalNumberOfEntities,omitempty"`
}

type ScheduleGroup struct {
	ClosedSchedules  []*DomainEntityRef `json:"closedSchedules,omitempty"`
	CreatedBy        *string            `json:"createdBy,omitempty"`
	CreatedByApp     *string            `json:"createdByApp,omitempty"`
	DateCreated      *string            `json:"dateCreated,omitempty"`
	DateModified     *string            `json:"dateModified,omitempty"`
	Description      *string            `json:"description,omitempty"`
	Division         *WritableDivision  `json:"division,omitempty"`
	HolidaySchedules []*DomainEntityRef `json:"holidaySchedules,omitempty"`
	Id               *string            `json:"id,omitempty"`
	ModifiedBy       *string            `json:"modifiedBy,omitempty"`
	ModifiedByApp    *string            `json:"modifiedByApp,omitempty"`
	Name             string             `json:"name"`
	OpenSchedules    []*DomainEntityRef `json:"openSchedules,omitempty"`
	SelfUri          *string            `json:"selfUri,omitempty"`
	State            *string            `json:"state,omitempty"`
	TimeZone         *string            `json:"timeZone,omitempty"`
	Version          *int               `json:"version,omitempty"`
}

type ScheduleGroupDivisionView struct {
	Division *WritableDivision `json:"division,omitempty"`
	Id       *string           `json:"id,omitempty"`
	Name     string            `json:"name"`
	SelfUri  *string           `json:"selfUri,omitempty"`
}

type ScheduleGroupDivisionViewEntityListing struct {
	Entities              []*ScheduleGroupDivisionView `json:"entities,omitempty"`
	FirstUri              *string                      `json:"firstUri,omitempty"`
	LastUri               *string                      `json:"lastUri,omitempty"`
	NextUri               *string                      `json:"nextUri,omitempty"`
	PageCount             *int                         `json:"pageCount,omitempty"`
	PageNumber            *int                         `json:"pageNumber,omitempty"`
	PageSize              *int                         `json:"pageSize,omitempty"`
	PreviousUri           *string                      `json:"previousUri,omitempty"`
	SelfUri               *string                      `json:"selfUri,omitempty"`
	Total                 *int64                       `json:"total,omitempty"`
	TotalNumberOfEntities *int64                       `json:"totalNumberOfEntities,omitempty"`
}

type ScheduleGroupEntityListing struct {
	Entities              []*ScheduleGroup `json:"entities,omitempty"`
	FirstUri              *string          `json:"firstUri,omitempty"`
	LastUri               *string          `json:"lastUri,omitempty"`
	NextUri               *string          `json:"nextUri,omitempty"`
	PageCount             *int             `json:"pageCount,omitempty"`
	PageNumber            *int             `json:"pageNumber,omitempty"`
	PageSize              *int             `json:"pageSize,omitempty"`
	PreviousUri           *string          `json:"previousUri,omitempty"`
	SelfUri               *string          `json:"selfUri,omitempty"`
	Total                 *int64           `json:"total,omitempty"`
	TotalNumberOfEntities *int64           `json:"totalNumberOfEntities,omitempty"`
}

type SchedulesDivisionView struct {
	Division *WritableDivision `json:"division,omitempty"`
	Id       *string           `json:"id,omitempty"`
	Name     string            `json:"name"`
	SelfUri  *string           `json:"selfUri,omitempty"`
}

type SupportedLanguage struct {
	IsDefault *bool   `json:"isDefault,omitempty"`
	Language  *string `json:"language,omitempty"`
}

type SystemPrompt struct {
	Description *string              `json:"description,omitempty"`
	Id          *string              `json:"id,omitempty"`
	Name        *string              `json:"name,omitempty"`
	Resources   []*SystemPromptAsset `json:"resources,omitempty"`
	SelfUri     *string              `json:"selfUri,omitempty"`
}

type SystemPromptAsset struct {
	AudioFormat     *AudioFormat        `json:"audioFormat,omitempty"`
	DurationSeconds *float64            `json:"durationSeconds,omitempty"`
	HasDefault      *bool               `json:"hasDefault,omitempty"`
	Id              *string             `json:"id,omitempty"`
	Language        string              `json:"language"`
	LanguageDefault *bool               `json:"languageDefault,omitempty"`
	MediaUri        *string             `json:"mediaUri,omitempty"`
	Name            *string             `json:"name,omitempty"`
	PromptId        *string             `json:"promptId,omitempty"`
	SelfUri         *string             `json:"selfUri,omitempty"`
	Tags            map[string][]string `json:"tags,omitempty"`
	Text            *string             `json:"text,omitempty"`
	TtsString       *string             `json:"ttsString,omitempty"`
	UploadStatus    *string             `json:"uploadStatus,omitempty"`
	UploadUri       *string             `json:"uploadUri,omitempty"`
}

type SystemPromptAssetEntityListing struct {
	Entities    []*SystemPromptAsset `json:"entities,omitempty"`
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

type SystemPromptEntityListing struct {
	Entities    []*SystemPrompt `json:"entities,omitempty"`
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

type UserReference struct {
	Id      *string `json:"id,omitempty"`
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

type ValidateDetails struct {
	Flow *ArchitectFlowReference `json:"flow"`
}

type WorkPlanBidRanks struct {
	BiddingTieBreaker          *string `json:"biddingTieBreaker,omitempty"`
	Id                         *string `json:"id,omitempty"`
	SelfUri                    *string `json:"selfUri,omitempty"`
	WorkPlanBiddingPerformance *int    `json:"workPlanBiddingPerformance,omitempty"`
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
