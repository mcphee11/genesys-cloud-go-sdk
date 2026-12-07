package learning

type AnswerOption struct {
	AssistanceConditions []*AssistanceCondition `json:"assistanceConditions,omitempty"`
	BuiltInType          string                 `json:"builtInType,omitempty"`
	ContextId            string                 `json:"contextId,omitempty"`
	Id                   string                 `json:"id,omitempty"`
	Text                 string                 `json:"text,omitempty"`
	Value                int                    `json:"value,omitempty"`
}

type AssessmentForm struct {
	ContextId      string                         `json:"contextId,omitempty"`
	DateModified   string                         `json:"dateModified,omitempty"`
	Id             string                         `json:"id,omitempty"`
	PassPercent    int                            `json:"passPercent,omitempty"`
	Published      bool                           `json:"published,omitempty"`
	QuestionGroups []*AssessmentFormQuestionGroup `json:"questionGroups,omitempty"`
	SelfUri        string                         `json:"selfUri,omitempty"`
}

type AssessmentFormQuestion struct {
	AnswerOptions         []*AnswerOption      `json:"answerOptions,omitempty"`
	CommentsRequired      bool                 `json:"commentsRequired,omitempty"`
	ContextId             string               `json:"contextId,omitempty"`
	HelpText              string               `json:"helpText,omitempty"`
	Id                    string               `json:"id,omitempty"`
	IsCritical            bool                 `json:"isCritical,omitempty"`
	IsKill                bool                 `json:"isKill,omitempty"`
	MaxResponseCharacters int                  `json:"maxResponseCharacters,omitempty"`
	NaEnabled             bool                 `json:"naEnabled,omitempty"`
	Text                  string               `json:"text,omitempty"`
	Type                  string               `json:"type,omitempty"`
	VisibilityCondition   *VisibilityCondition `json:"visibilityCondition,omitempty"`
}

type AssessmentFormQuestionGroup struct {
	ContextId               string                    `json:"contextId,omitempty"`
	DefaultAnswersToHighest bool                      `json:"defaultAnswersToHighest,omitempty"`
	DefaultAnswersToNA      bool                      `json:"defaultAnswersToNA,omitempty"`
	Id                      string                    `json:"id,omitempty"`
	ManualWeight            bool                      `json:"manualWeight,omitempty"`
	NaEnabled               bool                      `json:"naEnabled,omitempty"`
	Name                    string                    `json:"name,omitempty"`
	Questions               []*AssessmentFormQuestion `json:"questions,omitempty"`
	SelfUri                 string                    `json:"selfUri,omitempty"`
	Type                    string                    `json:"type,omitempty"`
	VisibilityCondition     *VisibilityCondition      `json:"visibilityCondition,omitempty"`
	Weight                  float32                   `json:"weight,omitempty"`
}

type AssessmentQuestionGroupScore struct {
	MarkedNA                           bool                       `json:"markedNA,omitempty"`
	MaxTotalCriticalScore              float32                    `json:"maxTotalCriticalScore,omitempty"`
	MaxTotalCriticalScoreUnweighted    float32                    `json:"maxTotalCriticalScoreUnweighted,omitempty"`
	MaxTotalNonCriticalScore           float32                    `json:"maxTotalNonCriticalScore,omitempty"`
	MaxTotalNonCriticalScoreUnweighted float32                    `json:"maxTotalNonCriticalScoreUnweighted,omitempty"`
	MaxTotalScore                      float32                    `json:"maxTotalScore,omitempty"`
	MaxTotalScoreUnweighted            float32                    `json:"maxTotalScoreUnweighted,omitempty"`
	QuestionGroupId                    string                     `json:"questionGroupId,omitempty"`
	QuestionScores                     []*AssessmentQuestionScore `json:"questionScores,omitempty"`
	SystemMarkedNA                     bool                       `json:"systemMarkedNA,omitempty"`
	TotalCriticalScore                 float32                    `json:"totalCriticalScore,omitempty"`
	TotalCriticalScoreUnweighted       float32                    `json:"totalCriticalScoreUnweighted,omitempty"`
	TotalNonCriticalScore              float32                    `json:"totalNonCriticalScore,omitempty"`
	TotalNonCriticalScoreUnweighted    float32                    `json:"totalNonCriticalScoreUnweighted,omitempty"`
	TotalScore                         float32                    `json:"totalScore,omitempty"`
	TotalScoreUnweighted               float32                    `json:"totalScoreUnweighted,omitempty"`
}

type AssessmentQuestionScore struct {
	AnswerId           string `json:"answerId,omitempty"`
	Comments           string `json:"comments,omitempty"`
	FailedKillQuestion bool   `json:"failedKillQuestion,omitempty"`
	FreeTextAnswer     string `json:"freeTextAnswer,omitempty"`
	MarkedNA           bool   `json:"markedNA,omitempty"`
	QuestionId         string `json:"questionId,omitempty"`
	Score              int    `json:"score,omitempty"`
	SystemMarkedNA     bool   `json:"systemMarkedNA,omitempty"`
}

type AssessmentScoringSet struct {
	AgentComments         string                          `json:"agentComments,omitempty"`
	Comments              string                          `json:"comments,omitempty"`
	FailureReasons        []string                        `json:"failureReasons,omitempty"`
	IsPassed              bool                            `json:"isPassed,omitempty"`
	QuestionGroupScores   []*AssessmentQuestionGroupScore `json:"questionGroupScores,omitempty"`
	TotalCriticalScore    float32                         `json:"totalCriticalScore,omitempty"`
	TotalNonCriticalScore float32                         `json:"totalNonCriticalScore,omitempty"`
	TotalScore            float32                         `json:"totalScore,omitempty"`
}

type AssignedLearningModule struct {
	ArchivalMode            string                            `json:"archivalMode,omitempty"`
	AssessmentForm          *AssessmentForm                   `json:"assessmentForm,omitempty"`
	AutoAssign              *LearningModuleAutoAssignResponse `json:"autoAssign,omitempty"`
	CompletionTimeInDays    int                               `json:"completionTimeInDays,omitempty"`
	CoverArt                *LearningModuleCoverArtResponse   `json:"coverArt,omitempty"`
	CreatedBy               *UserReference                    `json:"createdBy,omitempty"`
	CurrentAssignments      []*LearningAssignment             `json:"currentAssignments,omitempty"`
	DateCreated             string                            `json:"dateCreated,omitempty"`
	DateModified            string                            `json:"dateModified,omitempty"`
	Description             string                            `json:"description,omitempty"`
	EnforceContentOrder     bool                              `json:"enforceContentOrder,omitempty"`
	ExcludedFromCatalog     bool                              `json:"excludedFromCatalog,omitempty"`
	ExternalId              string                            `json:"externalId,omitempty"`
	Id                      string                            `json:"id,omitempty"`
	InformSteps             []*LearningModuleInformStep       `json:"informSteps,omitempty"`
	IsArchived              bool                              `json:"isArchived,omitempty"`
	IsPublished             bool                              `json:"isPublished,omitempty"`
	LengthInMinutes         int                               `json:"lengthInMinutes,omitempty"`
	ModifiedBy              *UserReference                    `json:"modifiedBy,omitempty"`
	Name                    string                            `json:"name,omitempty"`
	ReassignSummaryData     *LearningModuleReassignSummary    `json:"reassignSummaryData,omitempty"`
	ReviewAssessmentResults *ReviewAssessmentResults          `json:"reviewAssessmentResults,omitempty"`
	Rule                    *LearningModuleRule               `json:"rule,omitempty"`
	SelfUri                 string                            `json:"selfUri,omitempty"`
	Source                  string                            `json:"source,omitempty"`
	SummaryData             *LearningModuleSummary            `json:"summaryData,omitempty"`
	Type                    string                            `json:"type,omitempty"`
	Version                 int                               `json:"version,omitempty"`
}

type AssignedLearningModuleDomainEntityListing struct {
	Entities    []*AssignedLearningModule `json:"entities,omitempty"`
	FirstUri    string                    `json:"firstUri,omitempty"`
	LastUri     string                    `json:"lastUri,omitempty"`
	NextUri     string                    `json:"nextUri,omitempty"`
	PageCount   int                       `json:"pageCount,omitempty"`
	PageNumber  int                       `json:"pageNumber,omitempty"`
	PageSize    int                       `json:"pageSize,omitempty"`
	PreviousUri string                    `json:"previousUri,omitempty"`
	SelfUri     string                    `json:"selfUri,omitempty"`
	Total       int64                     `json:"total,omitempty"`
}

type AssistanceCondition struct {
	Operator string   `json:"operator,omitempty"`
	TopicIds []string `json:"topicIds,omitempty"`
}

type DisallowedEntityLearningAssignmentItem struct {
	Entity    *LearningAssignmentItem `json:"entity,omitempty"`
	ErrorCode string                  `json:"errorCode,omitempty"`
}

type DisallowedEntityLearningAssignmentReference struct {
	Entity    *LearningAssignmentReference `json:"entity,omitempty"`
	ErrorCode string                       `json:"errorCode,omitempty"`
}

type LearningAssessment struct {
	Answers          *AssessmentScoringSet `json:"answers,omitempty"`
	AssessmentFormId string                `json:"assessmentFormId,omitempty"`
	AssessmentId     string                `json:"assessmentId,omitempty"`
	ContextId        string                `json:"contextId,omitempty"`
	DateCreated      string                `json:"dateCreated,omitempty"`
	DateModified     string                `json:"dateModified,omitempty"`
	DateSubmitted    string                `json:"dateSubmitted,omitempty"`
	Status           string                `json:"status,omitempty"`
}

type LearningAssessmentScoringRequest struct {
	Answers        *AssessmentScoringSet `json:"answers,omitempty"`
	AssessmentForm *AssessmentForm       `json:"assessmentForm,omitempty"`
}

type LearningAssignment struct {
	Assessment                     *LearningAssessment       `json:"assessment,omitempty"`
	AssessmentCompletionPercentage float32                   `json:"assessmentCompletionPercentage,omitempty"`
	AssessmentForm                 *AssessmentForm           `json:"assessmentForm,omitempty"`
	AssessmentPercentageScore      float32                   `json:"assessmentPercentageScore,omitempty"`
	CompletionPercentage           float32                   `json:"completionPercentage,omitempty"`
	CreatedBy                      *UserReference            `json:"createdBy,omitempty"`
	DateCompleted                  string                    `json:"dateCompleted,omitempty"`
	DateCreated                    string                    `json:"dateCreated,omitempty"`
	DateModified                   string                    `json:"dateModified,omitempty"`
	DateRecommendedForCompletion   string                    `json:"dateRecommendedForCompletion,omitempty"`
	Id                             string                    `json:"id,omitempty"`
	IsLatest                       bool                      `json:"isLatest,omitempty"`
	IsManual                       bool                      `json:"isManual,omitempty"`
	IsOverdue                      bool                      `json:"isOverdue,omitempty"`
	IsPassed                       bool                      `json:"isPassed,omitempty"`
	IsRule                         bool                      `json:"isRule,omitempty"`
	LengthInMinutes                int                       `json:"lengthInMinutes,omitempty"`
	ModifiedBy                     *UserReference            `json:"modifiedBy,omitempty"`
	Module                         *LearningModule           `json:"module,omitempty"`
	NextStep                       *LearningAssignmentStep   `json:"nextStep,omitempty"`
	PercentageScore                float32                   `json:"percentageScore,omitempty"`
	SelfUri                        string                    `json:"selfUri,omitempty"`
	State                          string                    `json:"state,omitempty"`
	Steps                          []*LearningAssignmentStep `json:"steps,omitempty"`
	User                           *UserReference            `json:"user,omitempty"`
	Version                        int                       `json:"version,omitempty"`
}

type LearningAssignmentAggregateParam struct {
	Filter   *LearningAssignmentAggregateQueryRequestFilter `json:"filter,omitempty"`
	GroupBy  []string                                       `json:"groupBy,omitempty"`
	Interval string                                         `json:"interval,omitempty"`
	Metrics  []string                                       `json:"metrics,omitempty"`
}

type LearningAssignmentAggregateQueryRequestClause struct {
	Predicates []*LearningAssignmentAggregateQueryRequestPredicate `json:"predicates,omitempty"`
	Type       string                                              `json:"type,omitempty"`
}

type LearningAssignmentAggregateQueryRequestFilter struct {
	Clauses []*LearningAssignmentAggregateQueryRequestClause `json:"clauses,omitempty"`
	Type    string                                           `json:"type,omitempty"`
}

type LearningAssignmentAggregateQueryRequestPredicate struct {
	Dimension string `json:"dimension,omitempty"`
	Value     string `json:"value,omitempty"`
}

type LearningAssignmentAggregateQueryResponseData struct {
	Interval string                                            `json:"interval,omitempty"`
	Metrics  []*LearningAssignmentAggregateQueryResponseMetric `json:"metrics,omitempty"`
}

type LearningAssignmentAggregateQueryResponseGroupedData struct {
	Data  []*LearningAssignmentAggregateQueryResponseData `json:"data,omitempty"`
	Group map[string]any                                  `json:"group,omitempty"`
}

type LearningAssignmentAggregateQueryResponseMetric struct {
	Metric string                                         `json:"metric,omitempty"`
	Stats  *LearningAssignmentAggregateQueryResponseStats `json:"stats,omitempty"`
}

type LearningAssignmentAggregateQueryResponseStats struct {
	Count int     `json:"count,omitempty"`
	Max   float64 `json:"max,omitempty"`
	Min   float64 `json:"min,omitempty"`
	Sum   float64 `json:"sum,omitempty"`
}

type LearningAssignmentAggregateResponse struct {
	Results []*LearningAssignmentAggregateQueryResponseGroupedData `json:"results,omitempty"`
}

type LearningAssignmentBulkAddResponse struct {
	DisallowedEntities []*DisallowedEntityLearningAssignmentItem `json:"disallowedEntities,omitempty"`
	Entities           []*LearningAssignment                     `json:"entities,omitempty"`
}

type LearningAssignmentBulkRemoveResponse struct {
	DisallowedEntities []*DisallowedEntityLearningAssignmentReference `json:"disallowedEntities,omitempty"`
	Entities           []*LearningAssignmentEntity                    `json:"entities,omitempty"`
}

type LearningAssignmentCreate struct {
	AddToSchedule             bool   `json:"addToSchedule,omitempty"`
	LengthInMinutes           int    `json:"lengthInMinutes,omitempty"`
	ModuleId                  string `json:"moduleId,omitempty"`
	RecommendedCompletionDate string `json:"recommendedCompletionDate,omitempty"`
	UserId                    string `json:"userId,omitempty"`
}

type LearningAssignmentEntity struct {
	AssignmentId string `json:"assignmentId,omitempty"`
}

type LearningAssignmentExternalUpdate struct {
	IsPassed        bool    `json:"isPassed,omitempty"`
	PercentageScore float32 `json:"percentageScore,omitempty"`
	State           string  `json:"state,omitempty"`
}

type LearningAssignmentItem struct {
	ModuleId string `json:"moduleId,omitempty"`
	UserId   string `json:"userId,omitempty"`
}

type LearningAssignmentReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type LearningAssignmentReschedule struct {
	AddToSchedule                bool   `json:"addToSchedule,omitempty"`
	DateRecommendedForCompletion string `json:"dateRecommendedForCompletion,omitempty"`
	LengthInMinutes              int    `json:"lengthInMinutes,omitempty"`
}

type LearningAssignmentStep struct {
	CompletionPercentage   float32                               `json:"completionPercentage,omitempty"`
	CompletionStatus       string                                `json:"completionStatus,omitempty"`
	Id                     string                                `json:"id,omitempty"`
	ModuleStep             *LearningModuleInformStep             `json:"moduleStep,omitempty"`
	PercentageScore        float32                               `json:"percentageScore,omitempty"`
	SelfUri                string                                `json:"selfUri,omitempty"`
	ShareableContentObject *LearningShareableContentObject       `json:"shareableContentObject,omitempty"`
	SignedCookie           *LearningAssignmentStepSignedCookie   `json:"signedCookie,omitempty"`
	Structure              []*LearningAssignmentStepScoStructure `json:"structure,omitempty"`
	SuccessStatus          string                                `json:"successStatus,omitempty"`
}

type LearningAssignmentStepScoStructure struct {
	Children         []*LearningAssignmentStepScoStructure `json:"children,omitempty"`
	CompletionStatus string                                `json:"completionStatus,omitempty"`
	Id               string                                `json:"id,omitempty"`
	Name             string                                `json:"name,omitempty"`
	SuccessStatus    string                                `json:"successStatus,omitempty"`
}

type LearningAssignmentStepSignedCookie struct {
	CookieValues map[string]any `json:"cookieValues,omitempty"`
	Url          string         `json:"url,omitempty"`
}

type LearningAssignmentUpdate struct {
	Assessment *LearningAssessment `json:"assessment,omitempty"`
	State      string              `json:"state,omitempty"`
}

type LearningAssignmentUser struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type LearningAssignmentUserListing struct {
	Entities        []*LearningAssignmentUser `json:"entities,omitempty"`
	FirstUri        string                    `json:"firstUri,omitempty"`
	LastUri         string                    `json:"lastUri,omitempty"`
	NextUri         string                    `json:"nextUri,omitempty"`
	PageCount       int                       `json:"pageCount,omitempty"`
	PageNumber      int                       `json:"pageNumber,omitempty"`
	PageSize        int                       `json:"pageSize,omitempty"`
	PreviousUri     string                    `json:"previousUri,omitempty"`
	SelfUri         string                    `json:"selfUri,omitempty"`
	Total           int64                     `json:"total,omitempty"`
	UnfilteredTotal int                       `json:"unfilteredTotal,omitempty"`
}

type LearningAssignmentUserQuery struct {
	Rule       *LearningModuleRule `json:"rule,omitempty"`
	SearchTerm string              `json:"searchTerm,omitempty"`
}

type LearningAssignmentsDomainEntity struct {
	Entities    []*LearningAssignment `json:"entities,omitempty"`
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

type LearningCoverArtThumbnail struct {
	Resolution string `json:"resolution,omitempty"`
	Url        string `json:"url,omitempty"`
}

type LearningModule struct {
	ArchivalMode            string                            `json:"archivalMode,omitempty"`
	AssessmentForm          *AssessmentForm                   `json:"assessmentForm,omitempty"`
	AutoAssign              *LearningModuleAutoAssignResponse `json:"autoAssign,omitempty"`
	CompletionTimeInDays    int                               `json:"completionTimeInDays,omitempty"`
	CoverArt                *LearningModuleCoverArtResponse   `json:"coverArt,omitempty"`
	CreatedBy               *UserReference                    `json:"createdBy,omitempty"`
	DateCreated             string                            `json:"dateCreated,omitempty"`
	DateModified            string                            `json:"dateModified,omitempty"`
	Description             string                            `json:"description,omitempty"`
	EnforceContentOrder     bool                              `json:"enforceContentOrder,omitempty"`
	ExcludedFromCatalog     bool                              `json:"excludedFromCatalog,omitempty"`
	ExternalId              string                            `json:"externalId,omitempty"`
	Id                      string                            `json:"id,omitempty"`
	InformSteps             []*LearningModuleInformStep       `json:"informSteps,omitempty"`
	IsArchived              bool                              `json:"isArchived,omitempty"`
	IsPublished             bool                              `json:"isPublished,omitempty"`
	LengthInMinutes         int                               `json:"lengthInMinutes,omitempty"`
	ModifiedBy              *UserReference                    `json:"modifiedBy,omitempty"`
	Name                    string                            `json:"name,omitempty"`
	ReassignSummaryData     *LearningModuleReassignSummary    `json:"reassignSummaryData,omitempty"`
	ReviewAssessmentResults *ReviewAssessmentResults          `json:"reviewAssessmentResults,omitempty"`
	Rule                    *LearningModuleRule               `json:"rule,omitempty"`
	SelfUri                 string                            `json:"selfUri,omitempty"`
	Source                  string                            `json:"source,omitempty"`
	SummaryData             *LearningModuleSummary            `json:"summaryData,omitempty"`
	Type                    string                            `json:"type,omitempty"`
	Version                 int                               `json:"version,omitempty"`
}

type LearningModuleAutoAssignRequest struct {
	Enabled bool   `json:"enabled,omitempty"`
	RuleId  string `json:"ruleId,omitempty"`
}

type LearningModuleAutoAssignResponse struct {
	Enabled bool                     `json:"enabled,omitempty"`
	Rule    *UsersRulesRuleReference `json:"rule,omitempty"`
}

type LearningModuleCoverArtRequest struct {
	Id string `json:"id,omitempty"`
}

type LearningModuleCoverArtResponse struct {
	Id         string                       `json:"id,omitempty"`
	SelfUri    string                       `json:"selfUri,omitempty"`
	Thumbnails []*LearningCoverArtThumbnail `json:"thumbnails,omitempty"`
	Url        string                       `json:"url,omitempty"`
}

type LearningModuleInformStep struct {
	ContentType string `json:"contentType,omitempty"`
	Description string `json:"description,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
	Name        string `json:"name,omitempty"`
	Order       int    `json:"order,omitempty"`
	SharingUri  string `json:"sharingUri,omitempty"`
	Type        string `json:"type,omitempty"`
	Value       string `json:"value,omitempty"`
}

type LearningModuleInformStepRequest struct {
	ContentType string `json:"contentType,omitempty"`
	Description string `json:"description,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
	Name        string `json:"name,omitempty"`
	Order       int    `json:"order,omitempty"`
	SharingUri  string `json:"sharingUri,omitempty"`
	Type        string `json:"type,omitempty"`
	Value       string `json:"value,omitempty"`
}

type LearningModuleJobRequest struct {
	Action string `json:"action,omitempty"`
}

type LearningModuleJobResponse struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	Status  string `json:"status,omitempty"`
}

type LearningModuleList struct {
	Entities         []*LearningModule `json:"entities,omitempty"`
	FirstUri         string            `json:"firstUri,omitempty"`
	LastUri          string            `json:"lastUri,omitempty"`
	NextUri          string            `json:"nextUri,omitempty"`
	PageCount        int               `json:"pageCount,omitempty"`
	PageNumber       int               `json:"pageNumber,omitempty"`
	PageSize         int               `json:"pageSize,omitempty"`
	PreviousUri      string            `json:"previousUri,omitempty"`
	SelfUri          string            `json:"selfUri,omitempty"`
	Total            int64             `json:"total,omitempty"`
	TotalLegacyRules int64             `json:"totalLegacyRules,omitempty"`
}

type LearningModulePreviewGetResponse struct {
	AssessmentForm          *AssessmentForm                             `json:"assessmentForm,omitempty"`
	Assignment              *LearningModulePreviewGetResponseAssignment `json:"assignment,omitempty"`
	CoverArt                *LearningModuleCoverArtResponse             `json:"coverArt,omitempty"`
	Description             string                                      `json:"description,omitempty"`
	EnforceContentOrder     bool                                        `json:"enforceContentOrder,omitempty"`
	Id                      string                                      `json:"id,omitempty"`
	Name                    string                                      `json:"name,omitempty"`
	ReviewAssessmentResults *ReviewAssessmentResults                    `json:"reviewAssessmentResults,omitempty"`
	SelfUri                 string                                      `json:"selfUri,omitempty"`
}

type LearningModulePreviewGetResponseAssignment struct {
	AssessmentCompletionPercentage float32                                 `json:"assessmentCompletionPercentage,omitempty"`
	AssessmentPercentageScore      float32                                 `json:"assessmentPercentageScore,omitempty"`
	CompletionPercentage           float32                                 `json:"completionPercentage,omitempty"`
	IsPassed                       bool                                    `json:"isPassed,omitempty"`
	PercentageScore                float32                                 `json:"percentageScore,omitempty"`
	State                          string                                  `json:"state,omitempty"`
	Steps                          []*LearningModulePreviewGetResponseStep `json:"steps,omitempty"`
}

type LearningModulePreviewGetResponseStep struct {
	CompletionPercentage float32                                 `json:"completionPercentage,omitempty"`
	CompletionStatus     string                                  `json:"completionStatus,omitempty"`
	Id                   string                                  `json:"id,omitempty"`
	ModuleStep           *LearningModuleInformStep               `json:"moduleStep,omitempty"`
	PercentageScore      float32                                 `json:"percentageScore,omitempty"`
	SignedCookie         *LearningAssignmentStepSignedCookie     `json:"signedCookie,omitempty"`
	Structure            []*LearningModulePreviewGetScoStructure `json:"structure,omitempty"`
	SuccessStatus        string                                  `json:"successStatus,omitempty"`
}

type LearningModulePreviewGetScoStructure struct {
	Children               []*LearningModulePreviewGetScoStructure `json:"children,omitempty"`
	CompletionStatus       string                                  `json:"completionStatus,omitempty"`
	Id                     string                                  `json:"id,omitempty"`
	Name                   string                                  `json:"name,omitempty"`
	PercentageScore        float32                                 `json:"percentageScore,omitempty"`
	ShareableContentObject *LearningShareableContentObject         `json:"shareableContentObject,omitempty"`
	SuccessStatus          string                                  `json:"successStatus,omitempty"`
}

type LearningModulePreviewUpdateRequest struct {
	Assessment     *LearningAssessment                            `json:"assessment,omitempty"`
	AssessmentForm *AssessmentForm                                `json:"assessmentForm,omitempty"`
	CurrentStep    *LearningModulePreviewUpdateRequestCurrentStep `json:"currentStep,omitempty"`
	State          string                                         `json:"state,omitempty"`
	Steps          []*LearningModulePreviewUpdateStep             `json:"steps,omitempty"`
}

type LearningModulePreviewUpdateRequestCurrentStep struct {
	CompletionPercentage   float32                         `json:"completionPercentage,omitempty"`
	Id                     string                          `json:"id,omitempty"`
	ShareableContentObject *LearningShareableContentObject `json:"shareableContentObject,omitempty"`
}

type LearningModulePreviewUpdateResponse struct {
	Assignment *LearningModulePreviewUpdateResponseAssignment `json:"assignment,omitempty"`
	Id         string                                         `json:"id,omitempty"`
}

type LearningModulePreviewUpdateResponseAssignment struct {
	AssessmentCompletionPercentage float32                                         `json:"assessmentCompletionPercentage,omitempty"`
	AssessmentPercentageScore      float32                                         `json:"assessmentPercentageScore,omitempty"`
	CompletionPercentage           float32                                         `json:"completionPercentage,omitempty"`
	CurrentStep                    *LearningModulePreviewUpdateResponseCurrentStep `json:"currentStep,omitempty"`
	IsPassed                       bool                                            `json:"isPassed,omitempty"`
	PercentageScore                float32                                         `json:"percentageScore,omitempty"`
	State                          string                                          `json:"state,omitempty"`
	Steps                          []*LearningModulePreviewUpdateStep              `json:"steps,omitempty"`
}

type LearningModulePreviewUpdateResponseCurrentStep struct {
	ShareableContentObject *LearningShareableContentObject `json:"shareableContentObject,omitempty"`
}

type LearningModulePreviewUpdateScoStructure struct {
	Children         []*LearningModulePreviewUpdateScoStructure `json:"children,omitempty"`
	CompletionStatus string                                     `json:"completionStatus,omitempty"`
	Id               string                                     `json:"id,omitempty"`
	Name             string                                     `json:"name,omitempty"`
	PercentageScore  float32                                    `json:"percentageScore,omitempty"`
	SuccessStatus    string                                     `json:"successStatus,omitempty"`
}

type LearningModulePreviewUpdateStep struct {
	CompletionPercentage float32                                    `json:"completionPercentage,omitempty"`
	CompletionStatus     string                                     `json:"completionStatus,omitempty"`
	Id                   string                                     `json:"id,omitempty"`
	PercentageScore      float32                                    `json:"percentageScore,omitempty"`
	Structure            []*LearningModulePreviewUpdateScoStructure `json:"structure,omitempty"`
	SuccessStatus        string                                     `json:"successStatus,omitempty"`
}

type LearningModulePublishRequest struct {
	TermsAndConditionsAccepted bool `json:"termsAndConditionsAccepted,omitempty"`
}

type LearningModulePublishResponse struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	Version int    `json:"version,omitempty"`
}

type LearningModuleReassignSummary struct {
	AssignedCount     int `json:"assignedCount,omitempty"`
	CompletedCount    int `json:"completedCount,omitempty"`
	InProgressCount   int `json:"inProgressCount,omitempty"`
	NotCompletedCount int `json:"notCompletedCount,omitempty"`
	TotalReassigned   int `json:"totalReassigned,omitempty"`
}

type LearningModuleRequest struct {
	AssessmentForm          *AssessmentForm                    `json:"assessmentForm,omitempty"`
	AutoAssign              *LearningModuleAutoAssignRequest   `json:"autoAssign,omitempty"`
	CompletionTimeInDays    int                                `json:"completionTimeInDays,omitempty"`
	CoverArt                *LearningModuleCoverArtRequest     `json:"coverArt,omitempty"`
	Description             string                             `json:"description,omitempty"`
	EnforceContentOrder     bool                               `json:"enforceContentOrder,omitempty"`
	ExcludedFromCatalog     bool                               `json:"excludedFromCatalog,omitempty"`
	ExternalId              string                             `json:"externalId,omitempty"`
	InformSteps             []*LearningModuleInformStepRequest `json:"informSteps,omitempty"`
	LengthInMinutes         int                                `json:"lengthInMinutes,omitempty"`
	Name                    string                             `json:"name,omitempty"`
	ReviewAssessmentResults *ReviewAssessmentResults           `json:"reviewAssessmentResults,omitempty"`
	Type                    string                             `json:"type,omitempty"`
}

type LearningModuleRule struct {
	Id       string                     `json:"id,omitempty"`
	IsActive bool                       `json:"isActive,omitempty"`
	Parts    []*LearningModuleRuleParts `json:"parts,omitempty"`
	SelfUri  string                     `json:"selfUri,omitempty"`
}

type LearningModuleRuleParts struct {
	Operation string   `json:"operation,omitempty"`
	Order     int      `json:"order,omitempty"`
	Selector  string   `json:"selector,omitempty"`
	Value     []string `json:"value,omitempty"`
}

type LearningModuleSummary struct {
	AssignedCount  int     `json:"assignedCount,omitempty"`
	CompletedCount int     `json:"completedCount,omitempty"`
	CompletedSum   float32 `json:"completedSum,omitempty"`
	PassedCount    int     `json:"passedCount,omitempty"`
}

type LearningScheduleSlotsJobRequest struct {
	ActivityCodeId  string   `json:"activityCodeId,omitempty"`
	Intervals       []string `json:"intervals,omitempty"`
	LengthInMinutes int      `json:"lengthInMinutes,omitempty"`
	SlotsType       string   `json:"slotsType,omitempty"`
	UserIds         []string `json:"userIds,omitempty"`
}

type LearningScheduleSlotsJobResponse struct {
	ActivityCodeId  string                            `json:"activityCodeId,omitempty"`
	BusinessUnitId  string                            `json:"businessUnitId,omitempty"`
	Id              string                            `json:"id,omitempty"`
	LengthInMinutes int                               `json:"lengthInMinutes,omitempty"`
	Results         []*LearningScheduleSlotsJobResult `json:"results,omitempty"`
	SelfUri         string                            `json:"selfUri,omitempty"`
	SlotsType       string                            `json:"slotsType,omitempty"`
	UserIds         []string                          `json:"userIds,omitempty"`
}

type LearningScheduleSlotsJobResult struct {
	Interval string                        `json:"interval,omitempty"`
	Slot     *LearningScheduleSlotsJobSlot `json:"slot,omitempty"`
	Status   string                        `json:"status,omitempty"`
}

type LearningScheduleSlotsJobSchedule struct {
	Id        string `json:"id,omitempty"`
	SelfUri   string `json:"selfUri,omitempty"`
	WeekCount int    `json:"weekCount,omitempty"`
	WeekDate  string `json:"weekDate,omitempty"`
}

type LearningScheduleSlotsJobSlot struct {
	DateStart string                            `json:"dateStart,omitempty"`
	Schedule  *LearningScheduleSlotsJobSchedule `json:"schedule,omitempty"`
}

type LearningScheduleSlotsQueryRequest struct {
	InterruptibleAssignmentId string   `json:"interruptibleAssignmentId,omitempty"`
	Interval                  string   `json:"interval,omitempty"`
	LengthInMinutes           int      `json:"lengthInMinutes,omitempty"`
	UserIds                   []string `json:"userIds,omitempty"`
}

type LearningScheduleSlotsQueryResponse struct {
	SuggestedSlots        []*LearningSlot                    `json:"suggestedSlots,omitempty"`
	WfmScheduleActivities []*LearningSlotWfmScheduleActivity `json:"wfmScheduleActivities,omitempty"`
}

type LearningScormResponse struct {
	ErrorCode          string  `json:"errorCode,omitempty"`
	ErrorMessage       string  `json:"errorMessage,omitempty"`
	Id                 string  `json:"id,omitempty"`
	PercentageUnpacked float32 `json:"percentageUnpacked,omitempty"`
	SelfUri            string  `json:"selfUri,omitempty"`
	Status             string  `json:"status,omitempty"`
}

type LearningScormUploadRequest struct {
	ContentMd5 string `json:"contentMd5,omitempty"`
}

type LearningScormUploadResponse struct {
	Headers   map[string]any `json:"headers,omitempty"`
	Id        string         `json:"id,omitempty"`
	SelfUri   string         `json:"selfUri,omitempty"`
	Status    string         `json:"status,omitempty"`
	UploadUrl string         `json:"uploadUrl,omitempty"`
}

type LearningShareableContentObject struct {
	Credit       string  `json:"credit,omitempty"`
	Entry        string  `json:"entry,omitempty"`
	Exit         string  `json:"exit,omitempty"`
	Href         string  `json:"href,omitempty"`
	Id           string  `json:"id,omitempty"`
	LaunchData   string  `json:"launchData,omitempty"`
	LessonStatus string  `json:"lessonStatus,omitempty"`
	Location     string  `json:"location,omitempty"`
	Mode         string  `json:"mode,omitempty"`
	Parameters   string  `json:"parameters,omitempty"`
	ScoreMax     float32 `json:"scoreMax,omitempty"`
	ScoreMin     float32 `json:"scoreMin,omitempty"`
	ScoreRaw     float32 `json:"scoreRaw,omitempty"`
	SessionTime  string  `json:"sessionTime,omitempty"`
	SuspendData  string  `json:"suspendData,omitempty"`
	TotalTime    string  `json:"totalTime,omitempty"`
}

type LearningSlot struct {
	DateStart          string  `json:"dateStart,omitempty"`
	DifferenceRating   string  `json:"differenceRating,omitempty"`
	LengthInMinutes    int     `json:"lengthInMinutes,omitempty"`
	StaffingDifference float64 `json:"staffingDifference,omitempty"`
}

type LearningSlotFullDayTimeOffMarker struct {
	ActivityCodeId   string `json:"activityCodeId,omitempty"`
	BusinessUnitDate string `json:"businessUnitDate,omitempty"`
	Description      string `json:"description,omitempty"`
	LengthMinutes    int    `json:"lengthMinutes,omitempty"`
	Paid             bool   `json:"paid,omitempty"`
	TimeOffRequestId string `json:"timeOffRequestId,omitempty"`
}

type LearningSlotScheduleActivity struct {
	ActivityCodeId       string `json:"activityCodeId,omitempty"`
	DateStart            string `json:"dateStart,omitempty"`
	Description          string `json:"description,omitempty"`
	ExternalActivityId   string `json:"externalActivityId,omitempty"`
	ExternalActivityType string `json:"externalActivityType,omitempty"`
	LengthMinutes        int    `json:"lengthMinutes,omitempty"`
	Paid                 bool   `json:"paid,omitempty"`
	TimeOffRequestId     string `json:"timeOffRequestId,omitempty"`
}

type LearningSlotWfmScheduleActivity struct {
	Activities            []*LearningSlotScheduleActivity     `json:"activities,omitempty"`
	FullDayTimeOffMarkers []*LearningSlotFullDayTimeOffMarker `json:"fullDayTimeOffMarkers,omitempty"`
	User                  *UserReference                      `json:"user,omitempty"`
}

type ReviewAssessmentResults struct {
	ByAssignees bool `json:"byAssignees,omitempty"`
	ByViewers   bool `json:"byViewers,omitempty"`
}

type UserReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type UsersRulesRuleReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type VisibilityCondition struct {
	CombiningOperation string           `json:"combiningOperation,omitempty"`
	Predicates         []map[string]any `json:"predicates,omitempty"`
}
