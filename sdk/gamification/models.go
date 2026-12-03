package gamification

type AddressableEntityRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type AllTimePoints struct {
	AllTimePoints  int64          `json:"allTimePoints,omitempty"`
	DateEndWorkday string         `json:"dateEndWorkday,omitempty"`
	User           *UserReference `json:"user,omitempty"`
}

type AssignUsers struct {
	MembersToAssign []string `json:"membersToAssign,omitempty"`
	MembersToRemove []string `json:"membersToRemove,omitempty"`
}

type Assignment struct {
	AssignedMembers  []*UserReference   `json:"assignedMembers,omitempty"`
	AssignmentErrors []*AssignmentError `json:"assignmentErrors,omitempty"`
	RemovedMembers   []*UserReference   `json:"removedMembers,omitempty"`
}

type AssignmentError struct {
	Message string         `json:"message,omitempty"`
	User    *UserReference `json:"user,omitempty"`
}

type AssignmentValidation struct {
	InvalidMemberAssignments      []*InvalidAssignment      `json:"invalidMemberAssignments,omitempty"`
	MembersAlreadyAssigned        []*UserReference          `json:"membersAlreadyAssigned,omitempty"`
	MembersAlreadyAssignedToOther []*OtherProfileAssignment `json:"membersAlreadyAssignedToOther,omitempty"`
	MembersNotAssigned            []*UserReference          `json:"membersNotAssigned,omitempty"`
}

type AttendanceStatus struct {
	AttendanceStatusType string `json:"attendanceStatusType,omitempty"`
	DateWorkday          string `json:"dateWorkday,omitempty"`
	HasEvaluation        string `json:"hasEvaluation,omitempty"`
}

type AttendanceStatusListing struct {
	Entities []*AttendanceStatus `json:"entities,omitempty"`
}

type ContestDisqualifiedAgents struct {
	Id      string `json:"id,omitempty"`
	Note    string `json:"note,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ContestMetricScore struct {
	Metric        *AddressableEntityRef `json:"metric,omitempty"`
	PercentOfGoal float64               `json:"percentOfGoal,omitempty"`
	Score         float64               `json:"score,omitempty"`
	TotalPoints   float64               `json:"totalPoints,omitempty"`
}

type ContestMetricScoreRanked struct {
	Metric        *AddressableEntityRef `json:"metric,omitempty"`
	PercentOfGoal float64               `json:"percentOfGoal,omitempty"`
	Rank          int                   `json:"rank,omitempty"`
	Score         float64               `json:"score,omitempty"`
	TotalPoints   float64               `json:"totalPoints,omitempty"`
}

type ContestMetrics struct {
	Id               string `json:"id,omitempty"`
	MinimumQualifier int    `json:"minimumQualifier,omitempty"`
	Name             string `json:"name,omitempty"`
	SelfUri          string `json:"selfUri,omitempty"`
	Weight           int    `json:"weight,omitempty"`
}

type ContestPrizes struct {
	Description  string `json:"description,omitempty"`
	ImageId      string `json:"imageId,omitempty"`
	ImageUrl     string `json:"imageUrl,omitempty"`
	Name         string `json:"name,omitempty"`
	Tier         int    `json:"tier,omitempty"`
	WinnersCount int    `json:"winnersCount,omitempty"`
}

type ContestProfile struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ContestRequesingParticipantDailyInfo struct {
	ContestScore *ContestScoreRanked `json:"contestScore,omitempty"`
	DateWorkday  string              `json:"dateWorkday,omitempty"`
}

type ContestScore struct {
	PercentOfGoal float64 `json:"percentOfGoal,omitempty"`
	Score         float64 `json:"score,omitempty"`
	TotalPoints   float64 `json:"totalPoints,omitempty"`
}

type ContestScoreRanked struct {
	PercentOfGoal float64 `json:"percentOfGoal,omitempty"`
	Rank          int     `json:"rank,omitempty"`
	Score         float64 `json:"score,omitempty"`
	Tier          int     `json:"tier,omitempty"`
	TotalPoints   float64 `json:"totalPoints,omitempty"`
}

type ContestScoresAgentTrend struct {
	ContestScore *ContestScoreRanked         `json:"contestScore,omitempty"`
	DateWorkday  string                      `json:"dateWorkday,omitempty"`
	Disqualified bool                        `json:"disqualified,omitempty"`
	MetricScores []*ContestMetricScoreRanked `json:"metricScores,omitempty"`
}

type ContestScoresAgentTrendList struct {
	Entities []*ContestScoresAgentTrend `json:"entities,omitempty"`
	User     *UserReference             `json:"user,omitempty"`
}

type ContestScoresAgents struct {
	ContestScore *ContestScoreRanked         `json:"contestScore,omitempty"`
	Disqualified bool                        `json:"disqualified,omitempty"`
	MetricScores []*ContestMetricScoreRanked `json:"metricScores,omitempty"`
	User         *UserReference              `json:"user,omitempty"`
}

type ContestScoresAgentsPagedList struct {
	DateWorkday string                 `json:"dateWorkday,omitempty"`
	Entities    []*ContestScoresAgents `json:"entities,omitempty"`
	PageCount   int                    `json:"pageCount,omitempty"`
	PageNumber  int                    `json:"pageNumber,omitempty"`
	PageSize    int                    `json:"pageSize,omitempty"`
	Total       int64                  `json:"total,omitempty"`
}

type ContestScoresGroupTrend struct {
	ContestScore *ContestScore         `json:"contestScore,omitempty"`
	DateWorkday  string                `json:"dateWorkday,omitempty"`
	MetricScores []*ContestMetricScore `json:"metricScores,omitempty"`
}

type ContestScoresGroupTrendList struct {
	Entities []*ContestScoresGroupTrend `json:"entities,omitempty"`
}

type ContestUserRank struct {
	Id      string  `json:"id,omitempty"`
	Rank    int     `json:"rank,omitempty"`
	Score   float64 `json:"score,omitempty"`
	SelfUri string  `json:"selfUri,omitempty"`
}

type ContestWinners struct {
	Tier         int                `json:"tier,omitempty"`
	Users        []*ContestUserRank `json:"users,omitempty"`
	WinnersCount int                `json:"winnersCount,omitempty"`
}

type ContestWinnersRequest struct {
	Tier    int      `json:"tier,omitempty"`
	UserIds []string `json:"userIds,omitempty"`
}

type ContestsCreateRequest struct {
	AnnouncementTimezone string            `json:"announcementTimezone,omitempty"`
	Anonymization        string            `json:"anonymization,omitempty"`
	DateAnnounced        string            `json:"dateAnnounced,omitempty"`
	DateEnd              string            `json:"dateEnd,omitempty"`
	DateStart            string            `json:"dateStart,omitempty"`
	Description          string            `json:"description,omitempty"`
	Division             *WritableDivision `json:"division,omitempty"`
	Id                   string            `json:"id,omitempty"`
	Metrics              []*ContestMetrics `json:"metrics,omitempty"`
	ParticipantIds       []string          `json:"participantIds,omitempty"`
	Prizes               []*ContestPrizes  `json:"prizes,omitempty"`
	ProfileId            string            `json:"profileId,omitempty"`
	SelfUri              string            `json:"selfUri,omitempty"`
	Title                string            `json:"title,omitempty"`
	WinningCriteria      string            `json:"winningCriteria,omitempty"`
}

type ContestsEssentials struct {
	DateAnnounced                    string                                `json:"dateAnnounced,omitempty"`
	DateCancelled                    string                                `json:"dateCancelled,omitempty"`
	DateEnd                          string                                `json:"dateEnd,omitempty"`
	DateFinalized                    string                                `json:"dateFinalized,omitempty"`
	DateModified                     string                                `json:"dateModified,omitempty"`
	DateScoresModified               string                                `json:"dateScoresModified,omitempty"`
	DateStart                        string                                `json:"dateStart,omitempty"`
	Id                               string                                `json:"id,omitempty"`
	Metrics                          []*ContestMetrics                     `json:"metrics,omitempty"`
	ParticipantCount                 int                                   `json:"participantCount,omitempty"`
	Profile                          *ContestProfile                       `json:"profile,omitempty"`
	RequestingParticipantContestInfo *ContestRequesingParticipantDailyInfo `json:"requestingParticipantContestInfo,omitempty"`
	SelfUri                          string                                `json:"selfUri,omitempty"`
	Status                           string                                `json:"status,omitempty"`
	Title                            string                                `json:"title,omitempty"`
}

type ContestsFinalizeRequest struct {
	DisqualifiedAgents []*ContestDisqualifiedAgents `json:"disqualifiedAgents,omitempty"`
	Status             string                       `json:"status,omitempty"`
	Winners            []*ContestWinnersRequest     `json:"winners,omitempty"`
}

type ContestsResponse struct {
	AnnouncementTimezone string                       `json:"announcementTimezone,omitempty"`
	Anonymization        string                       `json:"anonymization,omitempty"`
	CreatedBy            *UserReference               `json:"createdBy,omitempty"`
	DateAnnounced        string                       `json:"dateAnnounced,omitempty"`
	DateCancelled        string                       `json:"dateCancelled,omitempty"`
	DateEnd              string                       `json:"dateEnd,omitempty"`
	DateFinalized        string                       `json:"dateFinalized,omitempty"`
	DateModified         string                       `json:"dateModified,omitempty"`
	DateScoresModified   string                       `json:"dateScoresModified,omitempty"`
	DateStart            string                       `json:"dateStart,omitempty"`
	Description          string                       `json:"description,omitempty"`
	DisqualifiedAgents   []*ContestDisqualifiedAgents `json:"disqualifiedAgents,omitempty"`
	Division             *WritableDivision            `json:"division,omitempty"`
	Id                   string                       `json:"id,omitempty"`
	Metrics              []*ContestMetrics            `json:"metrics,omitempty"`
	ParticipantCount     int                          `json:"participantCount,omitempty"`
	Participants         []*UserReference             `json:"participants,omitempty"`
	Prizes               []*ContestPrizes             `json:"prizes,omitempty"`
	Profile              *ContestProfile              `json:"profile,omitempty"`
	SelfUri              string                       `json:"selfUri,omitempty"`
	Status               string                       `json:"status,omitempty"`
	Title                string                       `json:"title,omitempty"`
	Version              int                          `json:"version,omitempty"`
	Winners              []*ContestWinners            `json:"winners,omitempty"`
	WinningCriteria      string                       `json:"winningCriteria,omitempty"`
}

type CreateMetric struct {
	ExternalMetricDefinitionId string           `json:"externalMetricDefinitionId,omitempty"`
	MetricDefinitionId         string           `json:"metricDefinitionId,omitempty"`
	Name                       string           `json:"name,omitempty"`
	Objective                  *CreateObjective `json:"objective,omitempty"`
	PerformanceProfileId       string           `json:"performanceProfileId,omitempty"`
	Precision                  int              `json:"precision,omitempty"`
	TimeDisplayUnit            string           `json:"timeDisplayUnit,omitempty"`
}

type CreateObjective struct {
	DateStart                string           `json:"dateStart,omitempty"`
	Enabled                  bool             `json:"enabled,omitempty"`
	EvaluationFormContextIds []string         `json:"evaluationFormContextIds,omitempty"`
	Id                       string           `json:"id,omitempty"`
	InitialDirection         string           `json:"initialDirection,omitempty"`
	MediaTypes               []string         `json:"mediaTypes,omitempty"`
	QueueIds                 []string         `json:"queueIds,omitempty"`
	TemplateId               string           `json:"templateId,omitempty"`
	TopicIds                 []string         `json:"topicIds,omitempty"`
	TopicIdsFilterType       string           `json:"topicIdsFilterType,omitempty"`
	Zones                    []*ObjectiveZone `json:"zones,omitempty"`
}

type CreatePerformanceProfile struct {
	Active                 bool                 `json:"active,omitempty"`
	DateCreated            string               `json:"dateCreated,omitempty"`
	Description            string               `json:"description,omitempty"`
	Division               *WritableDivision    `json:"division,omitempty"`
	Id                     string               `json:"id,omitempty"`
	MaxLeaderboardRankSize int                  `json:"maxLeaderboardRankSize,omitempty"`
	MemberCount            int                  `json:"memberCount,omitempty"`
	MetricOrders           []string             `json:"metricOrders,omitempty"`
	Name                   string               `json:"name,omitempty"`
	ReportingIntervals     []*ReportingInterval `json:"reportingIntervals,omitempty"`
	SelfUri                string               `json:"selfUri,omitempty"`
}

type DefaultObjective struct {
	Enabled                  bool                    `json:"enabled,omitempty"`
	EvaluationFormContextIds []string                `json:"evaluationFormContextIds,omitempty"`
	Id                       string                  `json:"id,omitempty"`
	InitialDirection         string                  `json:"initialDirection,omitempty"`
	MediaTypes               []string                `json:"mediaTypes,omitempty"`
	Queues                   []*AddressableEntityRef `json:"queues,omitempty"`
	TemplateId               string                  `json:"templateId,omitempty"`
	TopicIdsFilterType       string                  `json:"topicIdsFilterType,omitempty"`
	Topics                   []*AddressableEntityRef `json:"topics,omitempty"`
	Zones                    []*ObjectiveZone        `json:"zones,omitempty"`
}

type Division struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type DivisionReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type DomainEntityRef struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ExternalMetricDataItem struct {
	Count        int     `json:"count,omitempty"`
	DateOccurred string  `json:"dateOccurred,omitempty"`
	MetricId     string  `json:"metricId,omitempty"`
	Type         string  `json:"type,omitempty"`
	UserEmail    string  `json:"userEmail,omitempty"`
	UserId       string  `json:"userId,omitempty"`
	Value        float64 `json:"value,omitempty"`
}

type ExternalMetricDataProcessedItem struct {
	Count        int     `json:"count,omitempty"`
	DateOccurred string  `json:"dateOccurred,omitempty"`
	MetricId     string  `json:"metricId,omitempty"`
	TotalCount   int     `json:"totalCount,omitempty"`
	TotalValue   float64 `json:"totalValue,omitempty"`
	Type         string  `json:"type,omitempty"`
	UserEmail    string  `json:"userEmail,omitempty"`
	UserId       string  `json:"userId,omitempty"`
	Value        float64 `json:"value,omitempty"`
}

type ExternalMetricDataUnprocessedItem struct {
	Code         string  `json:"code,omitempty"`
	Count        int     `json:"count,omitempty"`
	DateOccurred string  `json:"dateOccurred,omitempty"`
	Message      string  `json:"message,omitempty"`
	MetricId     string  `json:"metricId,omitempty"`
	Type         string  `json:"type,omitempty"`
	UserEmail    string  `json:"userEmail,omitempty"`
	UserId       string  `json:"userId,omitempty"`
	Value        float64 `json:"value,omitempty"`
}

type ExternalMetricDataWriteRequest struct {
	Items []*ExternalMetricDataItem `json:"items,omitempty"`
}

type ExternalMetricDataWriteResponse struct {
	ProcessedEntities   []*ExternalMetricDataProcessedItem   `json:"processedEntities,omitempty"`
	UnprocessedEntities []*ExternalMetricDataUnprocessedItem `json:"unprocessedEntities,omitempty"`
}

type ExternalMetricDefinition struct {
	DateLastRefreshed    string `json:"dateLastRefreshed,omitempty"`
	DefaultObjectiveType string `json:"defaultObjectiveType,omitempty"`
	Enabled              bool   `json:"enabled,omitempty"`
	Id                   string `json:"id,omitempty"`
	InUse                bool   `json:"inUse,omitempty"`
	Name                 string `json:"name,omitempty"`
	Precision            int    `json:"precision,omitempty"`
	RetentionMonths      int    `json:"retentionMonths,omitempty"`
	SelfUri              string `json:"selfUri,omitempty"`
	Unit                 string `json:"unit,omitempty"`
	UnitDefinition       string `json:"unitDefinition,omitempty"`
}

type ExternalMetricDefinitionCreateRequest struct {
	DefaultObjectiveType string `json:"defaultObjectiveType,omitempty"`
	Enabled              bool   `json:"enabled,omitempty"`
	Name                 string `json:"name,omitempty"`
	Precision            int    `json:"precision,omitempty"`
	Unit                 string `json:"unit,omitempty"`
	UnitDefinition       string `json:"unitDefinition,omitempty"`
}

type ExternalMetricDefinitionListing struct {
	Entities    []*ExternalMetricDefinition `json:"entities,omitempty"`
	FirstUri    string                      `json:"firstUri,omitempty"`
	LastUri     string                      `json:"lastUri,omitempty"`
	NextUri     string                      `json:"nextUri,omitempty"`
	PageCount   int                         `json:"pageCount,omitempty"`
	PageNumber  int                         `json:"pageNumber,omitempty"`
	PageSize    int                         `json:"pageSize,omitempty"`
	PreviousUri string                      `json:"previousUri,omitempty"`
	SelfUri     string                      `json:"selfUri,omitempty"`
	Total       int64                       `json:"total,omitempty"`
}

type ExternalMetricDefinitionUpdateRequest struct {
	DefaultObjectiveType string `json:"defaultObjectiveType,omitempty"`
	Enabled              bool   `json:"enabled,omitempty"`
	Name                 string `json:"name,omitempty"`
	Precision            int    `json:"precision,omitempty"`
}

type GamificationContestPrizeImageUploadUrlRequest struct {
	ContentLength           int64  `json:"contentLength,omitempty"`
	ContentMd5              string `json:"contentMd5,omitempty"`
	ContentType             string `json:"contentType,omitempty"`
	FileName                string `json:"fileName,omitempty"`
	ServerSideEncryption    string `json:"serverSideEncryption,omitempty"`
	SignedUrlTimeoutSeconds int    `json:"signedUrlTimeoutSeconds,omitempty"`
}

type GamificationStatus struct {
	AutomaticUserAssignment bool   `json:"automaticUserAssignment,omitempty"`
	DateStart               string `json:"dateStart,omitempty"`
	DateStartPersonalBest   string `json:"dateStartPersonalBest,omitempty"`
	IsActive                bool   `json:"isActive,omitempty"`
}

type GetContestsEssentialsListing struct {
	Entities    []*ContestsEssentials `json:"entities,omitempty"`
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

type GetMetricDefinitionsResponse struct {
	Entities []*MetricDefinition `json:"entities,omitempty"`
	SelfUri  string              `json:"selfUri,omitempty"`
	Total    int64               `json:"total,omitempty"`
}

type GetMetricResponse struct {
	Entities []*Metric `json:"entities,omitempty"`
	SelfUri  string    `json:"selfUri,omitempty"`
	Total    int64     `json:"total,omitempty"`
}

type GetMetricsResponse struct {
	Entities []*Metrics `json:"entities,omitempty"`
	SelfUri  string     `json:"selfUri,omitempty"`
	Total    int64      `json:"total,omitempty"`
}

type GetProfilesResponse struct {
	Entities []*PerformanceProfile `json:"entities,omitempty"`
	SelfUri  string                `json:"selfUri,omitempty"`
	Total    int64                 `json:"total,omitempty"`
}

type GetTemplatesResponse struct {
	Entities []*ObjectiveTemplate `json:"entities,omitempty"`
	SelfUri  string               `json:"selfUri,omitempty"`
	Total    int64                `json:"total,omitempty"`
}

type InsightsAgentItem struct {
	Id      string           `json:"id,omitempty"`
	Manager *DomainEntityRef `json:"manager,omitempty"`
	Name    string           `json:"name,omitempty"`
	SelfUri string           `json:"selfUri,omitempty"`
}

type InsightsAgents struct {
	DateEndWorkday     string                `json:"dateEndWorkday,omitempty"`
	DateStartWorkday   string                `json:"dateStartWorkday,omitempty"`
	Division           *DivisionReference    `json:"division,omitempty"`
	Entities           []*InsightsAgentItem  `json:"entities,omitempty"`
	Granularity        string                `json:"granularity,omitempty"`
	PerformanceProfile *AddressableEntityRef `json:"performanceProfile,omitempty"`
}

type InsightsDetails struct {
	ComparativePeriod  *WorkdayPeriod               `json:"comparativePeriod,omitempty"`
	Division           *DivisionReference           `json:"division,omitempty"`
	Granularity        string                       `json:"granularity,omitempty"`
	MetricData         []*InsightsDetailsMetricItem `json:"metricData,omitempty"`
	OverallData        *InsightsDetailsOverallItem  `json:"overallData,omitempty"`
	PerformanceProfile *AddressableEntityRef        `json:"performanceProfile,omitempty"`
	PrimaryPeriod      *WorkdayPeriod               `json:"primaryPeriod,omitempty"`
	User               *UserReference               `json:"user,omitempty"`
}

type InsightsDetailsMetricItem struct {
	ComparativePeriod   *InsightsDetailsMetricPeriodPoints `json:"comparativePeriod,omitempty"`
	Metric              *AddressableEntityRef              `json:"metric,omitempty"`
	PercentOfGoalChange float64                            `json:"percentOfGoalChange,omitempty"`
	PrimaryPeriod       *InsightsDetailsMetricPeriodPoints `json:"primaryPeriod,omitempty"`
	ValueChange         float64                            `json:"valueChange,omitempty"`
}

type InsightsDetailsMetricPeriodPoints struct {
	DataPointCount       int     `json:"dataPointCount,omitempty"`
	MaxPoints            int     `json:"maxPoints,omitempty"`
	PercentOfGoal        float64 `json:"percentOfGoal,omitempty"`
	Points               int     `json:"points,omitempty"`
	RankPercentagePoints int     `json:"rankPercentagePoints,omitempty"`
	RankTotalPoints      int     `json:"rankTotalPoints,omitempty"`
	Value                float64 `json:"value,omitempty"`
}

type InsightsDetailsOverallItem struct {
	ComparativePeriod   *InsightsDetailsOverallPeriodPoints `json:"comparativePeriod,omitempty"`
	PercentOfGoalChange float64                             `json:"percentOfGoalChange,omitempty"`
	PrimaryPeriod       *InsightsDetailsOverallPeriodPoints `json:"primaryPeriod,omitempty"`
}

type InsightsDetailsOverallPeriodPoints struct {
	DataPointCount       int     `json:"dataPointCount,omitempty"`
	MaxPoints            int     `json:"maxPoints,omitempty"`
	PercentOfGoal        float64 `json:"percentOfGoal,omitempty"`
	Points               int     `json:"points,omitempty"`
	RankPercentagePoints int     `json:"rankPercentagePoints,omitempty"`
	RankTotalPoints      int     `json:"rankTotalPoints,omitempty"`
}

type InsightsRankings struct {
	ComparativePeriod  *WorkdayPeriod             `json:"comparativePeriod,omitempty"`
	Division           *DivisionReference         `json:"division,omitempty"`
	Granularity        string                     `json:"granularity,omitempty"`
	Leaders            []*InsightsSummaryUserItem `json:"leaders,omitempty"`
	PerformanceProfile *AddressableEntityRef      `json:"performanceProfile,omitempty"`
	PrimaryPeriod      *WorkdayPeriod             `json:"primaryPeriod,omitempty"`
	Trailers           []*InsightsSummaryUserItem `json:"trailers,omitempty"`
}

type InsightsSummary struct {
	ComparativePeriod  *WorkdayPeriod             `json:"comparativePeriod,omitempty"`
	Division           *DivisionReference         `json:"division,omitempty"`
	Entities           []*InsightsSummaryUserItem `json:"entities,omitempty"`
	Granularity        string                     `json:"granularity,omitempty"`
	PageCount          int                        `json:"pageCount,omitempty"`
	PageNumber         int                        `json:"pageNumber,omitempty"`
	PageSize           int                        `json:"pageSize,omitempty"`
	PerformanceProfile *AddressableEntityRef      `json:"performanceProfile,omitempty"`
	PrimaryPeriod      *WorkdayPeriod             `json:"primaryPeriod,omitempty"`
	Total              int64                      `json:"total,omitempty"`
}

type InsightsSummaryMetricItem struct {
	ComparativePeriod   *InsightsSummaryMetricPeriodPoints `json:"comparativePeriod,omitempty"`
	Metric              *AddressableEntityRef              `json:"metric,omitempty"`
	PercentOfGoalChange float64                            `json:"percentOfGoalChange,omitempty"`
	PrimaryPeriod       *InsightsSummaryMetricPeriodPoints `json:"primaryPeriod,omitempty"`
	ValueChange         float64                            `json:"valueChange,omitempty"`
}

type InsightsSummaryMetricPeriodPoints struct {
	DataPointCount int     `json:"dataPointCount,omitempty"`
	MaxPoints      int     `json:"maxPoints,omitempty"`
	PercentOfGoal  float64 `json:"percentOfGoal,omitempty"`
	Points         int     `json:"points,omitempty"`
	Value          float64 `json:"value,omitempty"`
}

type InsightsSummaryOverallItem struct {
	ComparativePeriod   *InsightsSummaryOverallPeriodPoints `json:"comparativePeriod,omitempty"`
	PercentOfGoalChange float64                             `json:"percentOfGoalChange,omitempty"`
	PrimaryPeriod       *InsightsSummaryOverallPeriodPoints `json:"primaryPeriod,omitempty"`
}

type InsightsSummaryOverallPeriodPoints struct {
	DataPointCount int     `json:"dataPointCount,omitempty"`
	MaxPoints      int     `json:"maxPoints,omitempty"`
	PercentOfGoal  float64 `json:"percentOfGoal,omitempty"`
	Points         int     `json:"points,omitempty"`
}

type InsightsSummaryUserItem struct {
	MetricData  []*InsightsSummaryMetricItem `json:"metricData,omitempty"`
	OverallData *InsightsSummaryOverallItem  `json:"overallData,omitempty"`
	Ranking     int                          `json:"ranking,omitempty"`
	User        *UserReference               `json:"user,omitempty"`
}

type InsightsTrend struct {
	ComparativePeriod  *WorkdayPeriod             `json:"comparativePeriod,omitempty"`
	Division           *DivisionReference         `json:"division,omitempty"`
	Entities           []*InsightsTrendMetricItem `json:"entities,omitempty"`
	Granularity        string                     `json:"granularity,omitempty"`
	PerformanceProfile *AddressableEntityRef      `json:"performanceProfile,omitempty"`
	PrimaryPeriod      *WorkdayPeriod             `json:"primaryPeriod,omitempty"`
	Total              *InsightsTrendTotalItem    `json:"total,omitempty"`
}

type InsightsTrendMetricItem struct {
	Metric *AddressableEntityRef `json:"metric,omitempty"`
	Trends *InsightsTrends       `json:"trends,omitempty"`
}

type InsightsTrendTotalItem struct {
	Trends *InsightsTrends `json:"trends,omitempty"`
}

type InsightsTrends struct {
	ComparativePeriod []*TrendData `json:"comparativePeriod,omitempty"`
	PrimaryPeriod     []*TrendData `json:"primaryPeriod,omitempty"`
}

type InvalidAssignment struct {
	Message string         `json:"message,omitempty"`
	User    *UserReference `json:"user,omitempty"`
}

type Leaderboard struct {
	DateEndWorkday     string                `json:"dateEndWorkday,omitempty"`
	DateStartWorkday   string                `json:"dateStartWorkday,omitempty"`
	Division           *Division             `json:"division,omitempty"`
	Leaders            []*LeaderboardItem    `json:"leaders,omitempty"`
	Metric             *AddressableEntityRef `json:"metric,omitempty"`
	PerformanceProfile *AddressableEntityRef `json:"performanceProfile,omitempty"`
	UserRank           *LeaderboardItem      `json:"userRank,omitempty"`
}

type LeaderboardItem struct {
	Points int64          `json:"points,omitempty"`
	Rank   int            `json:"rank,omitempty"`
	User   *UserReference `json:"user,omitempty"`
}

type Member struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type MemberListing struct {
	Entities []*Member `json:"entities,omitempty"`
}

type Metric struct {
	DateCreated                string                `json:"dateCreated,omitempty"`
	DateUnlinked               string                `json:"dateUnlinked,omitempty"`
	ExternalMetricDefinitionId string                `json:"externalMetricDefinitionId,omitempty"`
	Id                         string                `json:"id,omitempty"`
	LinkedMetric               *AddressableEntityRef `json:"linkedMetric,omitempty"`
	MetricDefinitionId         string                `json:"metricDefinitionId,omitempty"`
	Name                       string                `json:"name,omitempty"`
	Objective                  *Objective            `json:"objective,omitempty"`
	PerformanceProfileId       string                `json:"performanceProfileId,omitempty"`
	Precision                  int                   `json:"precision,omitempty"`
	SelfUri                    string                `json:"selfUri,omitempty"`
	SourcePerformanceProfile   *PerformanceProfile   `json:"sourcePerformanceProfile,omitempty"`
	TimeDisplayUnit            string                `json:"timeDisplayUnit,omitempty"`
}

type MetricDefinition struct {
	DefaultObjective                 *DefaultObjective `json:"defaultObjective,omitempty"`
	DividendMetrics                  []string          `json:"dividendMetrics,omitempty"`
	DivisorMetrics                   []string          `json:"divisorMetrics,omitempty"`
	Id                               string            `json:"id,omitempty"`
	InitialDirectionFilteringAllowed bool              `json:"initialDirectionFilteringAllowed,omitempty"`
	LockTemplateId                   string            `json:"lockTemplateId,omitempty"`
	MediaTypeFilteringAllowed        bool              `json:"mediaTypeFilteringAllowed,omitempty"`
	Name                             string            `json:"name,omitempty"`
	QueueFilteringAllowed            bool              `json:"queueFilteringAllowed,omitempty"`
	SelfUri                          string            `json:"selfUri,omitempty"`
	ShortName                        string            `json:"shortName,omitempty"`
	UnitType                         string            `json:"unitType,omitempty"`
}

type MetricValueTrendAverage struct {
	DateEndWorkday       string                   `json:"dateEndWorkday,omitempty"`
	DateReferenceWorkday string                   `json:"dateReferenceWorkday,omitempty"`
	DateStartWorkday     string                   `json:"dateStartWorkday,omitempty"`
	Division             *Division                `json:"division,omitempty"`
	Metric               *AddressableEntityRef    `json:"metric,omitempty"`
	PerformanceProfile   *AddressableEntityRef    `json:"performanceProfile,omitempty"`
	Result               *WorkdayValuesMetricItem `json:"result,omitempty"`
	Timezone             string                   `json:"timezone,omitempty"`
	User                 *UserReference           `json:"user,omitempty"`
}

type Metrics struct {
	DateCreated                string                `json:"dateCreated,omitempty"`
	DateUnlinked               string                `json:"dateUnlinked,omitempty"`
	Enabled                    bool                  `json:"enabled,omitempty"`
	ExternalMetricDefinitionId string                `json:"externalMetricDefinitionId,omitempty"`
	Id                         string                `json:"id,omitempty"`
	LinkedMetric               *AddressableEntityRef `json:"linkedMetric,omitempty"`
	MaxPoints                  int                   `json:"maxPoints,omitempty"`
	MetricDefinitionId         string                `json:"metricDefinitionId,omitempty"`
	MetricDefinitionName       string                `json:"metricDefinitionName,omitempty"`
	Name                       string                `json:"name,omitempty"`
	Order                      int                   `json:"order,omitempty"`
	PerformanceProfileId       string                `json:"performanceProfileId,omitempty"`
	Precision                  int                   `json:"precision,omitempty"`
	SelfUri                    string                `json:"selfUri,omitempty"`
	SourcePerformanceProfile   *PerformanceProfile   `json:"sourcePerformanceProfile,omitempty"`
	TemplateName               string                `json:"templateName,omitempty"`
	TimeDisplayUnit            string                `json:"timeDisplayUnit,omitempty"`
	UnitDefinition             string                `json:"unitDefinition,omitempty"`
	UnitType                   string                `json:"unitType,omitempty"`
}

type Objective struct {
	DateStart                string                  `json:"dateStart,omitempty"`
	Enabled                  bool                    `json:"enabled,omitempty"`
	EvaluationFormContextIds []string                `json:"evaluationFormContextIds,omitempty"`
	Id                       string                  `json:"id,omitempty"`
	InitialDirection         string                  `json:"initialDirection,omitempty"`
	MediaTypes               []string                `json:"mediaTypes,omitempty"`
	Queues                   []*AddressableEntityRef `json:"queues,omitempty"`
	TemplateId               string                  `json:"templateId,omitempty"`
	TopicIdsFilterType       string                  `json:"topicIdsFilterType,omitempty"`
	Topics                   []*AddressableEntityRef `json:"topics,omitempty"`
	Zones                    []*ObjectiveZone        `json:"zones,omitempty"`
}

type ObjectiveTemplate struct {
	Id      string           `json:"id,omitempty"`
	Name    string           `json:"name,omitempty"`
	SelfUri string           `json:"selfUri,omitempty"`
	Zones   []*ObjectiveZone `json:"zones,omitempty"`
}

type ObjectiveZone struct {
	DirectionType    string `json:"directionType,omitempty"`
	Label            string `json:"label,omitempty"`
	LowerLimitPoints int    `json:"lowerLimitPoints,omitempty"`
	LowerLimitValue  int    `json:"lowerLimitValue,omitempty"`
	UpperLimitPoints int    `json:"upperLimitPoints,omitempty"`
	UpperLimitValue  int    `json:"upperLimitValue,omitempty"`
	ZoneType         string `json:"zoneType,omitempty"`
}

type OtherProfileAssignment struct {
	CurrentProfile *DomainEntityRef `json:"currentProfile,omitempty"`
	Id             string           `json:"id,omitempty"`
	SelfUri        string           `json:"selfUri,omitempty"`
}

type OverallBestPoints struct {
	BestPoints         []*OverallBestPointsItem `json:"bestPoints,omitempty"`
	Division           *Division                `json:"division,omitempty"`
	PerformanceProfile *AddressableEntityRef    `json:"performanceProfile,omitempty"`
}

type OverallBestPointsItem struct {
	Count            int              `json:"count,omitempty"`
	DateEndWorkday   string           `json:"dateEndWorkday,omitempty"`
	DateStartWorkday string           `json:"dateStartWorkday,omitempty"`
	GranularityType  string           `json:"granularityType,omitempty"`
	Points           int              `json:"points,omitempty"`
	Users            []*UserReference `json:"users,omitempty"`
}

type PerformanceProfile struct {
	Active                 bool                 `json:"active,omitempty"`
	DateCreated            string               `json:"dateCreated,omitempty"`
	Description            string               `json:"description,omitempty"`
	Division               *Division            `json:"division,omitempty"`
	Id                     string               `json:"id,omitempty"`
	MaxLeaderboardRankSize int                  `json:"maxLeaderboardRankSize,omitempty"`
	MemberCount            int                  `json:"memberCount,omitempty"`
	MetricOrders           []string             `json:"metricOrders,omitempty"`
	Name                   string               `json:"name,omitempty"`
	ReportingIntervals     []*ReportingInterval `json:"reportingIntervals,omitempty"`
	SelfUri                string               `json:"selfUri,omitempty"`
}

type PrizeImages struct {
	ImageUrl string `json:"imageUrl,omitempty"`
}

type ProfileWithDateRange struct {
	DateEndWorkday   string    `json:"dateEndWorkday,omitempty"`
	DateStartWorkday string    `json:"dateStartWorkday,omitempty"`
	Division         *Division `json:"division,omitempty"`
	Id               string    `json:"id,omitempty"`
	Name             string    `json:"name,omitempty"`
	SelfUri          string    `json:"selfUri,omitempty"`
}

type PunctualityEvent struct {
	ActivityCode      string  `json:"activityCode,omitempty"`
	ActivityCodeId    string  `json:"activityCodeId,omitempty"`
	ActivityColor     string  `json:"activityColor,omitempty"`
	ActivityName      string  `json:"activityName,omitempty"`
	Bullseye          bool    `json:"bullseye,omitempty"`
	Category          string  `json:"category,omitempty"`
	DateScheduleStart string  `json:"dateScheduleStart,omitempty"`
	DateStart         string  `json:"dateStart,omitempty"`
	Delta             float64 `json:"delta,omitempty"`
	Description       string  `json:"description,omitempty"`
	LengthMinutes     int     `json:"lengthMinutes,omitempty"`
	Points            int     `json:"points,omitempty"`
}

type QualityEvaluationScoreItem struct {
	ConversationDate    string   `json:"conversationDate,omitempty"`
	ConversationEndDate string   `json:"conversationEndDate,omitempty"`
	ConversationId      string   `json:"conversationId,omitempty"`
	EvaluationId        string   `json:"evaluationId,omitempty"`
	EvaluationScore     float64  `json:"evaluationScore,omitempty"`
	FormName            string   `json:"formName,omitempty"`
	MaxPoints           int      `json:"maxPoints,omitempty"`
	MediaTypes          []string `json:"mediaTypes,omitempty"`
	Points              int      `json:"points,omitempty"`
}

type ReportingInterval struct {
	IntervalType  string `json:"intervalType,omitempty"`
	IntervalValue int    `json:"intervalValue,omitempty"`
}

type SingleWorkdayAveragePoints struct {
	AveragePoints      float64               `json:"averagePoints,omitempty"`
	DateWorkday        string                `json:"dateWorkday,omitempty"`
	Division           *Division             `json:"division,omitempty"`
	PerformanceProfile *AddressableEntityRef `json:"performanceProfile,omitempty"`
}

type SingleWorkdayAverageValues struct {
	DateWorkday        string                     `json:"dateWorkday,omitempty"`
	Division           *Division                  `json:"division,omitempty"`
	PerformanceProfile *AddressableEntityRef      `json:"performanceProfile,omitempty"`
	Results            []*WorkdayValuesMetricItem `json:"results,omitempty"`
	Timezone           string                     `json:"timezone,omitempty"`
	User               *UserReference             `json:"user,omitempty"`
}

type TargetPerformanceProfile struct {
	TargetPerformanceProfileId string `json:"targetPerformanceProfileId,omitempty"`
}

type TrendData struct {
	AverageValue     float64 `json:"averageValue,omitempty"`
	DateEndWorkday   string  `json:"dateEndWorkday,omitempty"`
	DateStartWorkday string  `json:"dateStartWorkday,omitempty"`
	PercentOfGoal    float64 `json:"percentOfGoal,omitempty"`
}

type UploadUrlResponse struct {
	Headers   map[string]any `json:"headers,omitempty"`
	UploadKey string         `json:"uploadKey,omitempty"`
	Url       string         `json:"url,omitempty"`
}

type UserBestPoints struct {
	BestPoints []*UserBestPointsItem `json:"bestPoints,omitempty"`
	User       *UserReference        `json:"user,omitempty"`
}

type UserBestPointsItem struct {
	DateEndWorkday   string `json:"dateEndWorkday,omitempty"`
	DateStartWorkday string `json:"dateStartWorkday,omitempty"`
	GranularityType  string `json:"granularityType,omitempty"`
	Points           int    `json:"points,omitempty"`
	Rank             int    `json:"rank,omitempty"`
}

type UserInsightsTrend struct {
	ComparativePeriod  *WorkdayPeriod                 `json:"comparativePeriod,omitempty"`
	Division           *DivisionReference             `json:"division,omitempty"`
	Entities           []*UserInsightsTrendMetricItem `json:"entities,omitempty"`
	Granularity        string                         `json:"granularity,omitempty"`
	PerformanceProfile *AddressableEntityRef          `json:"performanceProfile,omitempty"`
	PrimaryPeriod      *WorkdayPeriod                 `json:"primaryPeriod,omitempty"`
	Total              *UserInsightsTrendTotalItem    `json:"total,omitempty"`
	User               *UserReference                 `json:"user,omitempty"`
}

type UserInsightsTrendMetricItem struct {
	Metric *AddressableEntityRef `json:"metric,omitempty"`
	Trends *UserInsightsTrends   `json:"trends,omitempty"`
}

type UserInsightsTrendTotalItem struct {
	Trends *UserInsightsTrends `json:"trends,omitempty"`
}

type UserInsightsTrends struct {
	ComparativePeriod []*UserTrendData `json:"comparativePeriod,omitempty"`
	PrimaryPeriod     []*UserTrendData `json:"primaryPeriod,omitempty"`
}

type UserProfilesInDateRange struct {
	DateEndWorkday   string                  `json:"dateEndWorkday,omitempty"`
	DateStartWorkday string                  `json:"dateStartWorkday,omitempty"`
	Profiles         []*ProfileWithDateRange `json:"profiles,omitempty"`
	User             *UserReference          `json:"user,omitempty"`
}

type UserProfilesInDateRangeRequest struct {
	EndWorkday   string `json:"endWorkday,omitempty"`
	StartWorkday string `json:"startWorkday,omitempty"`
}

type UserReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type UserTrendData struct {
	AverageValue         float64 `json:"averageValue,omitempty"`
	DateEndWorkday       string  `json:"dateEndWorkday,omitempty"`
	DateStartWorkday     string  `json:"dateStartWorkday,omitempty"`
	PercentOfGoal        float64 `json:"percentOfGoal,omitempty"`
	RankPercentagePoints int     `json:"rankPercentagePoints,omitempty"`
	RankTotalPoints      int     `json:"rankTotalPoints,omitempty"`
}

type ValidateAssignUsers struct {
	MembersToAssign []string `json:"membersToAssign,omitempty"`
}

type WorkdayMetric struct {
	BusinessUnitId    string                        `json:"businessUnitId,omitempty"`
	EvaluationDetails []*QualityEvaluationScoreItem `json:"evaluationDetails,omitempty"`
	MaxPoints         int                           `json:"maxPoints,omitempty"`
	Metric            *Metric                       `json:"metric,omitempty"`
	Objective         *Objective                    `json:"objective,omitempty"`
	Points            int                           `json:"points,omitempty"`
	PunctualityEvents []*PunctualityEvent           `json:"punctualityEvents,omitempty"`
	Value             float64                       `json:"value,omitempty"`
}

type WorkdayMetricListing struct {
	Entities []*WorkdayMetric `json:"entities,omitempty"`
}

type WorkdayPeriod struct {
	DateEndWorkday   string `json:"dateEndWorkday,omitempty"`
	DateStartWorkday string `json:"dateStartWorkday,omitempty"`
}

type WorkdayPointsTrend struct {
	AveragePoints    float64                   `json:"averagePoints,omitempty"`
	DateEndWorkday   string                    `json:"dateEndWorkday,omitempty"`
	DateStartWorkday string                    `json:"dateStartWorkday,omitempty"`
	DayOfWeek        string                    `json:"dayOfWeek,omitempty"`
	Trend            []*WorkdayPointsTrendItem `json:"trend,omitempty"`
	User             *UserReference            `json:"user,omitempty"`
}

type WorkdayPointsTrendItem struct {
	DateWorkday string  `json:"dateWorkday,omitempty"`
	Points      float64 `json:"points,omitempty"`
}

type WorkdayValuesMetricItem struct {
	Average          float64                   `json:"average,omitempty"`
	Metric           *AddressableEntityRef     `json:"metric,omitempty"`
	MetricDefinition *DomainEntityRef          `json:"metricDefinition,omitempty"`
	Trend            []*WorkdayValuesTrendItem `json:"trend,omitempty"`
	UnitType         string                    `json:"unitType,omitempty"`
}

type WorkdayValuesTrend struct {
	DateEndWorkday       string                     `json:"dateEndWorkday,omitempty"`
	DateReferenceWorkday string                     `json:"dateReferenceWorkday,omitempty"`
	DateStartWorkday     string                     `json:"dateStartWorkday,omitempty"`
	Division             *Division                  `json:"division,omitempty"`
	Metric               *AddressableEntityRef      `json:"metric,omitempty"`
	PerformanceProfile   *AddressableEntityRef      `json:"performanceProfile,omitempty"`
	Results              []*WorkdayValuesMetricItem `json:"results,omitempty"`
	Timezone             string                     `json:"timezone,omitempty"`
	User                 *UserReference             `json:"user,omitempty"`
}

type WorkdayValuesTrendItem struct {
	DateWorkday string  `json:"dateWorkday,omitempty"`
	Value       float64 `json:"value,omitempty"`
}

type WritableDivision struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}
