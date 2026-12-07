package quality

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

type AgentActivity struct {
	Agent                               *User                     `json:"agent,omitempty"`
	AgentEvaluatorActivityList          []*AgentEvaluatorActivity `json:"agentEvaluatorActivityList,omitempty"`
	AverageCriticalScore                *float32                  `json:"averageCriticalScore,omitempty"`
	AverageEvaluationScore              *int                      `json:"averageEvaluationScore,omitempty"`
	HighestCriticalScore                *float32                  `json:"highestCriticalScore,omitempty"`
	HighestEvaluationScore              *float32                  `json:"highestEvaluationScore,omitempty"`
	Id                                  *string                   `json:"id,omitempty"`
	LowestCriticalScore                 *float32                  `json:"lowestCriticalScore,omitempty"`
	LowestEvaluationScore               *float32                  `json:"lowestEvaluationScore,omitempty"`
	Name                                *string                   `json:"name,omitempty"`
	NumCriticalEvaluations              *int                      `json:"numCriticalEvaluations,omitempty"`
	NumEvaluations                      *int                      `json:"numEvaluations,omitempty"`
	NumEvaluationsWithoutViewPermission *int                      `json:"numEvaluationsWithoutViewPermission,omitempty"`
	SelfUri                             *string                   `json:"selfUri,omitempty"`
}

type AgentActivityEntityListing struct {
	Entities    []*AgentActivity `json:"entities,omitempty"`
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

type AgentEvaluatorActivity struct {
	Agent                               *User   `json:"agent,omitempty"`
	AverageEvaluationScore              *int    `json:"averageEvaluationScore,omitempty"`
	Evaluator                           *User   `json:"evaluator,omitempty"`
	Id                                  *string `json:"id,omitempty"`
	Name                                *string `json:"name,omitempty"`
	NumEvaluations                      *int    `json:"numEvaluations,omitempty"`
	NumEvaluationsWithoutViewPermission *int    `json:"numEvaluationsWithoutViewPermission,omitempty"`
	SelfUri                             *string `json:"selfUri,omitempty"`
}

type AgentOwnedRouting struct {
	EnableAgentOwnedCallbacks  *bool `json:"enableAgentOwnedCallbacks,omitempty"`
	MaxOwnedCallbackDelayHours *int  `json:"maxOwnedCallbackDelayHours,omitempty"`
	MaxOwnedCallbackHours      *int  `json:"maxOwnedCallbackHours,omitempty"`
}

type AgentScoringRule struct {
	AgentToScore            *string               `json:"agentToScore,omitempty"`
	DateCreated             *string               `json:"dateCreated,omitempty"`
	DateModified            *string               `json:"dateModified,omitempty"`
	Enabled                 bool                  `json:"enabled"`
	EvaluationFormContextId string                `json:"evaluationFormContextId"`
	Evaluator               *AddressableEntityRef `json:"evaluator,omitempty"`
	Id                      *string               `json:"id,omitempty"`
	ProgramId               *string               `json:"programId,omitempty"`
	Published               *bool                 `json:"published,omitempty"`
	SamplingPercentage      *float64              `json:"samplingPercentage,omitempty"`
	SamplingType            string                `json:"samplingType"`
	SelfUri                 *string               `json:"selfUri,omitempty"`
	SubmissionType          string                `json:"submissionType"`
}

type AgentScoringRuleEntityListing struct {
	Entities    []*AgentScoringRule `json:"entities,omitempty"`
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

type AggregateMetricData struct {
	Metric    *string             `json:"metric,omitempty"`
	Qualifier *string             `json:"qualifier,omitempty"`
	Stats     *StatisticalSummary `json:"stats,omitempty"`
}

type AggregateViewData struct {
	Name  *string             `json:"name,omitempty"`
	Stats *StatisticalSummary `json:"stats,omitempty"`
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

type AuditQuerySort struct {
	Name      string `json:"name"`
	SortOrder string `json:"sortOrder"`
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

type CalibrationCreate struct {
	Agent           *User                  `json:"agent,omitempty"`
	AverageScore    *int                   `json:"averageScore,omitempty"`
	Calibrator      *User                  `json:"calibrator,omitempty"`
	ContextId       *string                `json:"contextId,omitempty"`
	Conversation    *ConversationReference `json:"conversation"`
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

type CalibrationEntityListing struct {
	Entities    []*Calibration `json:"entities,omitempty"`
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

type ConversationReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type CreateSurveyRequest struct {
	AgentId             *string `json:"agentId,omitempty"`
	ConversationId      string  `json:"conversationId"`
	QueueId             *string `json:"queueId,omitempty"`
	SurveyFormContextId string  `json:"surveyFormContextId"`
}

type CreateSurveyResponse struct {
	Agent                 *DomainEntityRef       `json:"agent,omitempty"`
	AgentTeam             *Team                  `json:"agentTeam,omitempty"`
	Answers               *SurveyScoringSet      `json:"answers,omitempty"`
	CompletedDate         *string                `json:"completedDate,omitempty"`
	Conversation          *ConversationReference `json:"conversation,omitempty"`
	CustomerSurveyUrl     *string                `json:"customerSurveyUrl,omitempty"`
	Flow                  *AddressableEntityRef  `json:"flow,omitempty"`
	Id                    *string                `json:"id,omitempty"`
	MissingRequiredAnswer *bool                  `json:"missingRequiredAnswer,omitempty"`
	Name                  *string                `json:"name,omitempty"`
	Queue                 *QueueReference        `json:"queue,omitempty"`
	SelfUri               *string                `json:"selfUri,omitempty"`
	Status                *string                `json:"status,omitempty"`
	SurveyErrorDetails    *SurveyErrorDetails    `json:"surveyErrorDetails,omitempty"`
	SurveyForm            *SurveyForm            `json:"surveyForm,omitempty"`
	SurveyType            *string                `json:"surveyType,omitempty"`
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

type DomainEntityListingSurveyForm struct {
	Entities    []*SurveyForm `json:"entities,omitempty"`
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

type EvaluationAggregateDataContainer struct {
	Data  []*StatisticalResponse `json:"data,omitempty"`
	Group map[string]string      `json:"group,omitempty"`
}

type EvaluationAggregateQueryResponse struct {
	Results []*EvaluationAggregateDataContainer `json:"results,omitempty"`
}

type EvaluationAggregationQueryMe struct {
	AlternateTimeDimension *string  `json:"alternateTimeDimension,omitempty"`
	ContextId              *string  `json:"contextId,omitempty"`
	GroupBy                []string `json:"groupBy,omitempty"`
	Interval               string   `json:"interval"`
	Metrics                []string `json:"metrics"`
	TimeZone               *string  `json:"timeZone,omitempty"`
}

type EvaluationCreateBody struct {
	Agent               *EvaluationCreateUser         `json:"agent,omitempty"`
	AgentHasRead        *bool                         `json:"agentHasRead,omitempty"`
	Answers             *EvaluationScoringSet         `json:"answers,omitempty"`
	Assignee            *EvaluationCreateUser         `json:"assignee,omitempty"`
	Calibration         *EvaluationCreateCalibration  `json:"calibration,omitempty"`
	Conversation        *EvaluationCreateConversation `json:"conversation,omitempty"`
	DateAssigneeChanged *string                       `json:"dateAssigneeChanged,omitempty"`
	EvaluationContextId *string                       `json:"evaluationContextId,omitempty"`
	EvaluationForm      *EvaluationCreateEvalForm     `json:"evaluationForm,omitempty"`
	EvaluationSource    *EvaluationSource             `json:"evaluationSource,omitempty"`
	Evaluator           *EvaluationCreateUser         `json:"evaluator,omitempty"`
	Id                  *string                       `json:"id,omitempty"`
	NeverRelease        *bool                         `json:"neverRelease,omitempty"`
	Queue               *EvaluationCreateQueue        `json:"queue,omitempty"`
	ReleaseDate         *string                       `json:"releaseDate,omitempty"`
	Rescore             *bool                         `json:"rescore,omitempty"`
	ResourceType        *string                       `json:"resourceType,omitempty"`
	SelfUri             *string                       `json:"selfUri,omitempty"`
	Status              *string                       `json:"status,omitempty"`
}

type EvaluationCreateCalibration struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type EvaluationCreateConversation struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type EvaluationCreateEvalForm struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type EvaluationCreateQueue struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type EvaluationCreateUser struct {
	Id      string  `json:"id"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type EvaluationEntityListing struct {
	Entities    []*Evaluation `json:"entities,omitempty"`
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

type EvaluationFormAndScoringSet struct {
	Answers        *EvaluationScoringSet `json:"answers,omitempty"`
	EvaluationForm *EvaluationForm       `json:"evaluationForm,omitempty"`
}

type EvaluationFormDivisionView struct {
	ContextId    string                     `json:"contextId"`
	Dialect      *string                    `json:"dialect,omitempty"`
	Division     *WritableStarrableDivision `json:"division,omitempty"`
	Id           *string                    `json:"id,omitempty"`
	ModifiedDate *string                    `json:"modifiedDate,omitempty"`
	Name         *string                    `json:"name,omitempty"`
	SelfUri      *string                    `json:"selfUri,omitempty"`
}

type EvaluationFormDivisionViewListing struct {
	Entities    []*EvaluationFormDivisionView `json:"entities,omitempty"`
	FirstUri    *string                       `json:"firstUri,omitempty"`
	LastUri     *string                       `json:"lastUri,omitempty"`
	NextUri     *string                       `json:"nextUri,omitempty"`
	PageCount   *int                          `json:"pageCount,omitempty"`
	PageNumber  *int                          `json:"pageNumber,omitempty"`
	PageSize    *int                          `json:"pageSize,omitempty"`
	PreviousUri *string                       `json:"previousUri,omitempty"`
	SelfUri     *string                       `json:"selfUri,omitempty"`
	Total       *int64                        `json:"total,omitempty"`
}

type EvaluationFormResponse struct {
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
	QuestionGroups        []*EvaluationQuestionGroup         `json:"questionGroups,omitempty"`
	SelfUri               *string                            `json:"selfUri,omitempty"`
	WeightMode            *string                            `json:"weightMode,omitempty"`
}

type EvaluationFormResponseEntityListing struct {
	Entities    []*EvaluationFormResponse `json:"entities,omitempty"`
	FirstUri    *string                   `json:"firstUri,omitempty"`
	LastUri     *string                   `json:"lastUri,omitempty"`
	NextUri     *string                   `json:"nextUri,omitempty"`
	PageCount   *int                      `json:"pageCount,omitempty"`
	PageNumber  *int                      `json:"pageNumber,omitempty"`
	PageSize    *int                      `json:"pageSize,omitempty"`
	PreviousUri *string                   `json:"previousUri,omitempty"`
	SelfUri     *string                   `json:"selfUri,omitempty"`
	Total       *int64                    `json:"total,omitempty"`
}

type EvaluationFormSearchResponse struct {
	AiScoring             *AiScoringSettings                 `json:"aiScoring,omitempty"`
	ContextId             *string                            `json:"contextId,omitempty"`
	Dialect               *string                            `json:"dialect,omitempty"`
	Division              *WritableStarrableDivision         `json:"division,omitempty"`
	EvaluationFormType    *string                            `json:"evaluationFormType,omitempty"`
	EvaluationSettings    *EvaluationSettings                `json:"evaluationSettings,omitempty"`
	Id                    *string                            `json:"id,omitempty"`
	LatestVersionFormName *string                            `json:"latestVersionFormName,omitempty"`
	ModifiedDate          *string                            `json:"modifiedDate,omitempty"`
	Published             *bool                              `json:"published,omitempty"`
	PublishedVersions     *DomainEntityListingEvaluationForm `json:"publishedVersions,omitempty"`
	QuestionGroups        []*EvaluationQuestionGroup         `json:"questionGroups,omitempty"`
	SelfUri               *string                            `json:"selfUri,omitempty"`
	WeightMode            *string                            `json:"weightMode,omitempty"`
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

type EvaluationResponse struct {
	Agent               *User                                         `json:"agent,omitempty"`
	AgentHasRead        *bool                                         `json:"agentHasRead,omitempty"`
	AiScoring           *AiScoring                                    `json:"aiScoring,omitempty"`
	Answers             *EvaluationScoringSet                         `json:"answers,omitempty"`
	Assigned            *bool                                         `json:"assigned,omitempty"`
	AssignedDate        *string                                       `json:"assignedDate,omitempty"`
	Assignee            *User                                         `json:"assignee,omitempty"`
	AssigneeApplicable  *bool                                         `json:"assigneeApplicable,omitempty"`
	AuthorizedActions   []string                                      `json:"authorizedActions,omitempty"`
	Calibration         *AddressableEntityRef                         `json:"calibration,omitempty"`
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
	EvaluationForm      *EvaluationFormResponse                       `json:"evaluationForm,omitempty"`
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

type EvaluationSearchAggregationBucket struct {
	Average         *float64                                        `json:"average,omitempty"`
	Count           *int64                                          `json:"count,omitempty"`
	DocumentCount   *int64                                          `json:"documentCount,omitempty"`
	From            *float64                                        `json:"from,omitempty"`
	Key             *string                                         `json:"key,omitempty"`
	KeyAsString     *string                                         `json:"keyAsString,omitempty"`
	KeyValue        *int64                                          `json:"keyValue,omitempty"`
	Maximum         *float64                                        `json:"maximum,omitempty"`
	Minimum         *float64                                        `json:"minimum,omitempty"`
	SubAggregations map[string]*EvaluationSearchAggregationResponse `json:"subAggregations,omitempty"`
	Sum             *float64                                        `json:"sum,omitempty"`
	To              *float64                                        `json:"to,omitempty"`
	Value           *float64                                        `json:"value,omitempty"`
}

type EvaluationSearchAggregationDTO struct {
	CalendarInterval *string                              `json:"calendarInterval,omitempty"`
	Field            string                               `json:"field"`
	Format           *string                              `json:"format,omitempty"`
	Name             string                               `json:"name"`
	Ranges           []*QueryApiSearchAggregationRange    `json:"ranges,omitempty"`
	Size             *int                                 `json:"size,omitempty"`
	SubAggregations  []*EvaluationSearchSubAggregationDTO `json:"subAggregations,omitempty"`
	Type             string                               `json:"type"`
}

type EvaluationSearchAggregationResponse struct {
	Average                      *float64                             `json:"average,omitempty"`
	Buckets                      []*EvaluationSearchAggregationBucket `json:"buckets,omitempty"`
	Count                        *int64                               `json:"count,omitempty"`
	DocumentCountErrorUpperBound *int64                               `json:"documentCountErrorUpperBound,omitempty"`
	Maximum                      *float64                             `json:"maximum,omitempty"`
	Minimum                      *float64                             `json:"minimum,omitempty"`
	Sum                          *float64                             `json:"sum,omitempty"`
	SumOtherDocumentCount        *int64                               `json:"sumOtherDocumentCount,omitempty"`
	Value                        *float64                             `json:"value,omitempty"`
}

type EvaluationSearchCriteriaDTO struct {
	EndValue   *string  `json:"endValue,omitempty"`
	Field      string   `json:"field"`
	Operator   *string  `json:"operator,omitempty"`
	StartValue *string  `json:"startValue,omitempty"`
	Type       string   `json:"type"`
	Value      *string  `json:"value,omitempty"`
	Values     []string `json:"values,omitempty"`
}

type EvaluationSearchItemResponse struct {
	Agent               *User                                         `json:"agent,omitempty"`
	AgentHasRead        *bool                                         `json:"agentHasRead,omitempty"`
	AiScoring           *AiScoring                                    `json:"aiScoring,omitempty"`
	Answers             *EvaluationScoringSet                         `json:"answers,omitempty"`
	Assigned            *bool                                         `json:"assigned,omitempty"`
	AssignedDate        *string                                       `json:"assignedDate,omitempty"`
	Assignee            *User                                         `json:"assignee,omitempty"`
	AssigneeApplicable  *bool                                         `json:"assigneeApplicable,omitempty"`
	AuthorizedActions   []string                                      `json:"authorizedActions,omitempty"`
	Calibration         *AddressableEntityRef                         `json:"calibration,omitempty"`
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
	EvaluationForm      *EvaluationFormSearchResponse                 `json:"evaluationForm,omitempty"`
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

type EvaluationSearchRequestDTO struct {
	Aggregations    []*EvaluationSearchAggregationDTO `json:"aggregations,omitempty"`
	PageNumber      int                               `json:"pageNumber"`
	PageSize        *int                              `json:"pageSize,omitempty"`
	Query           []*EvaluationSearchCriteriaDTO    `json:"query"`
	SortBy          *string                           `json:"sortBy,omitempty"`
	SortOrder       *string                           `json:"sortOrder,omitempty"`
	SystemSubmitted *bool                             `json:"systemSubmitted,omitempty"`
}

type EvaluationSearchResponse struct {
	Aggregations map[string]*EvaluationSearchAggregationResponse `json:"aggregations,omitempty"`
	PageNumber   *int                                            `json:"pageNumber,omitempty"`
	PageSize     *int                                            `json:"pageSize,omitempty"`
	Results      []*EvaluationSearchItemResponse                 `json:"results,omitempty"`
}

type EvaluationSearchSubAggregationDTO struct {
	CalendarInterval *string                              `json:"calendarInterval,omitempty"`
	Field            string                               `json:"field"`
	Format           *string                              `json:"format,omitempty"`
	Name             string                               `json:"name"`
	Ranges           []*QueryApiSearchAggregationRange    `json:"ranges,omitempty"`
	Size             *int                                 `json:"size,omitempty"`
	SubAggregations  []*EvaluationSearchSubAggregationDTO `json:"subAggregations,omitempty"`
	Type             string                               `json:"type"`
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

type EvaluatorActivity struct {
	Evaluator                           *User   `json:"evaluator,omitempty"`
	Id                                  *string `json:"id,omitempty"`
	Name                                *string `json:"name,omitempty"`
	NumCalibrationsAssigned             *int    `json:"numCalibrationsAssigned,omitempty"`
	NumCalibrationsCompleted            *int    `json:"numCalibrationsCompleted,omitempty"`
	NumCalibrationsStarted              *int    `json:"numCalibrationsStarted,omitempty"`
	NumEvaluationsAssigned              *int    `json:"numEvaluationsAssigned,omitempty"`
	NumEvaluationsCompleted             *int    `json:"numEvaluationsCompleted,omitempty"`
	NumEvaluationsStarted               *int    `json:"numEvaluationsStarted,omitempty"`
	NumEvaluationsWithoutViewPermission *int    `json:"numEvaluationsWithoutViewPermission,omitempty"`
	SelfUri                             *string `json:"selfUri,omitempty"`
}

type EvaluatorActivityEntityListing struct {
	Entities    []*EvaluatorActivity `json:"entities,omitempty"`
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

type ExpansionCriterium struct {
	Threshold *float64 `json:"threshold,omitempty"`
	Type      *string  `json:"type,omitempty"`
}

type FlowDiagnosticInfo struct {
	LastActionId *int `json:"lastActionId,omitempty"`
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

type MessageInfo struct {
	LocalizableMessageCode *string           `json:"localizableMessageCode,omitempty"`
	Message                *string           `json:"message,omitempty"`
	MessageParams          map[string]string `json:"messageParams,omitempty"`
	MessageWithParams      *string           `json:"messageWithParams,omitempty"`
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

type PresenceDefinition struct {
	Id             *string `json:"id,omitempty"`
	SelfUri        *string `json:"selfUri,omitempty"`
	SystemPresence *string `json:"systemPresence,omitempty"`
}

type PropertyChange struct {
	NewValues []string `json:"newValues,omitempty"`
	OldValues []string `json:"oldValues,omitempty"`
	Property  *string  `json:"property,omitempty"`
}

type PublishForm struct {
	Id        string `json:"id"`
	Published bool   `json:"published"`
}

type QMAuditQueryRequest struct {
	Filters  []*QualityAuditQueryFilter `json:"filters"`
	Interval string                     `json:"interval"`
	Sort     []*AuditQuerySort          `json:"sort,omitempty"`
}

type QualityAuditLogMessage struct {
	Action           *string               `json:"action,omitempty"`
	Client           *AddressableEntityRef `json:"client,omitempty"`
	Context          map[string]string     `json:"context,omitempty"`
	Entity           *DomainEntityRef      `json:"entity,omitempty"`
	EntityType       *string               `json:"entityType,omitempty"`
	EventDate        *string               `json:"eventDate,omitempty"`
	Id               *string               `json:"id,omitempty"`
	Level            *string               `json:"level,omitempty"`
	MessageInfo      *MessageInfo          `json:"messageInfo,omitempty"`
	PropertyChanges  []*PropertyChange     `json:"propertyChanges,omitempty"`
	RemoteIps        []string              `json:"remoteIps,omitempty"`
	ServiceName      *string               `json:"serviceName,omitempty"`
	Status           *string               `json:"status,omitempty"`
	User             *DomainEntityRef      `json:"user,omitempty"`
	UserHomeOrgId    *string               `json:"userHomeOrgId,omitempty"`
	UserTrusteeOrgId *string               `json:"userTrusteeOrgId,omitempty"`
}

type QualityAuditQueryExecutionResultsResponse struct {
	Cursor   *string                   `json:"cursor,omitempty"`
	Entities []*QualityAuditLogMessage `json:"entities,omitempty"`
	Id       *string                   `json:"id,omitempty"`
	PageSize *int                      `json:"pageSize,omitempty"`
}

type QualityAuditQueryExecutionStatusResponse struct {
	DateStart *string                    `json:"dateStart,omitempty"`
	Filters   []*QualityAuditQueryFilter `json:"filters,omitempty"`
	Id        *string                    `json:"id,omitempty"`
	Interval  *string                    `json:"interval,omitempty"`
	Sort      []*AuditQuerySort          `json:"sort,omitempty"`
	State     *string                    `json:"state,omitempty"`
}

type QualityAuditQueryFilter struct {
	Property string `json:"property"`
	Value    string `json:"value"`
}

type QueryApiSearchAggregationRange struct {
	From *float64 `json:"from,omitempty"`
	To   *float64 `json:"to,omitempty"`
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

type QueueReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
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

type ScorableSurvey struct {
	Answers    *SurveyScoringSet `json:"answers,omitempty"`
	Id         *string           `json:"id,omitempty"`
	Name       *string           `json:"name,omitempty"`
	SelfUri    *string           `json:"selfUri,omitempty"`
	Status     *string           `json:"status,omitempty"`
	SurveyForm *SurveyForm       `json:"surveyForm,omitempty"`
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

type SkillsToRemove struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type StatisticalResponse struct {
	Interval *string                `json:"interval,omitempty"`
	Metrics  []*AggregateMetricData `json:"metrics,omitempty"`
	Views    []*AggregateViewData   `json:"views,omitempty"`
}

type StatisticalSummary struct {
	CalculatedMetricValue *int64   `json:"calculatedMetricValue,omitempty"`
	Count                 *int64   `json:"count,omitempty"`
	CountNegative         *int64   `json:"countNegative,omitempty"`
	CountPositive         *int64   `json:"countPositive,omitempty"`
	Current               *float64 `json:"current,omitempty"`
	Denominator           *float64 `json:"denominator,omitempty"`
	Max                   *float64 `json:"max,omitempty"`
	Min                   *float64 `json:"min,omitempty"`
	Numerator             *float64 `json:"numerator,omitempty"`
	P95                   *int64   `json:"p95,omitempty"`
	P99                   *int64   `json:"p99,omitempty"`
	Ratio                 *float64 `json:"ratio,omitempty"`
	Sum                   *float64 `json:"sum,omitempty"`
	Target                *float64 `json:"target,omitempty"`
}

type Survey struct {
	Agent                 *DomainEntityRef       `json:"agent,omitempty"`
	AgentTeam             *Team                  `json:"agentTeam,omitempty"`
	Answers               *SurveyScoringSet      `json:"answers,omitempty"`
	CompletedDate         *string                `json:"completedDate,omitempty"`
	Conversation          *ConversationReference `json:"conversation,omitempty"`
	Flow                  *AddressableEntityRef  `json:"flow,omitempty"`
	Id                    *string                `json:"id,omitempty"`
	MissingRequiredAnswer *bool                  `json:"missingRequiredAnswer,omitempty"`
	Name                  *string                `json:"name,omitempty"`
	Queue                 *QueueReference        `json:"queue,omitempty"`
	SelfUri               *string                `json:"selfUri,omitempty"`
	Status                *string                `json:"status,omitempty"`
	SurveyErrorDetails    *SurveyErrorDetails    `json:"surveyErrorDetails,omitempty"`
	SurveyForm            *SurveyForm            `json:"surveyForm,omitempty"`
	SurveyType            *string                `json:"surveyType,omitempty"`
}

type SurveyErrorDetails struct {
	FlowDiagnosticInfo *FlowDiagnosticInfo `json:"flowDiagnosticInfo,omitempty"`
	SurveyErrorReason  *string             `json:"surveyErrorReason,omitempty"`
}

type SurveyForm struct {
	ContextId         string                         `json:"contextId"`
	Disabled          *bool                          `json:"disabled,omitempty"`
	Division          *WritableStarrableDivision     `json:"division,omitempty"`
	Footer            *string                        `json:"footer,omitempty"`
	Header            *string                        `json:"header,omitempty"`
	Id                *string                        `json:"id,omitempty"`
	Language          string                         `json:"language"`
	ModifiedDate      *string                        `json:"modifiedDate,omitempty"`
	Name              string                         `json:"name"`
	Published         *bool                          `json:"published,omitempty"`
	PublishedVersions *DomainEntityListingSurveyForm `json:"publishedVersions,omitempty"`
	QuestionGroups    []*SurveyQuestionGroup         `json:"questionGroups,omitempty"`
	Redacted          *bool                          `json:"redacted,omitempty"`
	SelfUri           *string                        `json:"selfUri,omitempty"`
}

type SurveyFormAndScoringSet struct {
	Answers    *SurveyScoringSet `json:"answers,omitempty"`
	SurveyForm *SurveyForm       `json:"surveyForm,omitempty"`
}

type SurveyFormDivisionView struct {
	ContextId    string                     `json:"contextId"`
	Division     *WritableStarrableDivision `json:"division,omitempty"`
	Id           *string                    `json:"id,omitempty"`
	Language     string                     `json:"language"`
	ModifiedDate *string                    `json:"modifiedDate,omitempty"`
	Name         *string                    `json:"name,omitempty"`
	SelfUri      *string                    `json:"selfUri,omitempty"`
}

type SurveyFormDivisionViewListing struct {
	Entities    []*SurveyFormDivisionView `json:"entities,omitempty"`
	FirstUri    *string                   `json:"firstUri,omitempty"`
	LastUri     *string                   `json:"lastUri,omitempty"`
	NextUri     *string                   `json:"nextUri,omitempty"`
	PageCount   *int                      `json:"pageCount,omitempty"`
	PageNumber  *int                      `json:"pageNumber,omitempty"`
	PageSize    *int                      `json:"pageSize,omitempty"`
	PreviousUri *string                   `json:"previousUri,omitempty"`
	SelfUri     *string                   `json:"selfUri,omitempty"`
	Total       *int64                    `json:"total,omitempty"`
}

type SurveyFormEntityListing struct {
	Entities    []*SurveyForm `json:"entities,omitempty"`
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

type SurveyQuestion struct {
	AnswerOptions         []*AnswerOption      `json:"answerOptions,omitempty"`
	ContextId             *string              `json:"contextId,omitempty"`
	ExplanationPrompt     *string              `json:"explanationPrompt,omitempty"`
	HelpText              *string              `json:"helpText,omitempty"`
	Id                    *string              `json:"id,omitempty"`
	MaxResponseCharacters *int                 `json:"maxResponseCharacters,omitempty"`
	NaEnabled             *bool                `json:"naEnabled,omitempty"`
	Text                  *string              `json:"text,omitempty"`
	Type                  *string              `json:"type,omitempty"`
	VisibilityCondition   *VisibilityCondition `json:"visibilityCondition,omitempty"`
}

type SurveyQuestionGroup struct {
	ContextId           *string              `json:"contextId,omitempty"`
	Id                  *string              `json:"id,omitempty"`
	NaEnabled           *bool                `json:"naEnabled,omitempty"`
	Name                *string              `json:"name,omitempty"`
	Questions           []*SurveyQuestion    `json:"questions,omitempty"`
	Type                *string              `json:"type,omitempty"`
	VisibilityCondition *VisibilityCondition `json:"visibilityCondition,omitempty"`
}

type SurveyQuestionGroupScore struct {
	MarkedNA        *bool                  `json:"markedNA,omitempty"`
	MaxTotalScore   *float32               `json:"maxTotalScore,omitempty"`
	QuestionGroupId *string                `json:"questionGroupId,omitempty"`
	QuestionScores  []*SurveyQuestionScore `json:"questionScores,omitempty"`
	SystemMarkedNA  *bool                  `json:"systemMarkedNA,omitempty"`
	TotalScore      *float32               `json:"totalScore,omitempty"`
}

type SurveyQuestionScore struct {
	AnswerId         *string `json:"answerId,omitempty"`
	AssistedAnswerId *string `json:"assistedAnswerId,omitempty"`
	FreeTextAnswer   *string `json:"freeTextAnswer,omitempty"`
	MarkedNA         *bool   `json:"markedNA,omitempty"`
	NpsScore         *int    `json:"npsScore,omitempty"`
	NpsTextAnswer    *string `json:"npsTextAnswer,omitempty"`
	QuestionId       *string `json:"questionId,omitempty"`
	Score            *int    `json:"score,omitempty"`
	SystemMarkedNA   *bool   `json:"systemMarkedNA,omitempty"`
}

type SurveyScoringSet struct {
	NpsScore            *int                        `json:"npsScore,omitempty"`
	QuestionGroupScores []*SurveyQuestionGroupScore `json:"questionGroupScores,omitempty"`
	TotalScore          *float32                    `json:"totalScore,omitempty"`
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

type VisibilityCondition struct {
	CombiningOperation *string          `json:"combiningOperation,omitempty"`
	Predicates         []map[string]any `json:"predicates,omitempty"`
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
