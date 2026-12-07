package analytics

type ActionAggregateDataContainer struct {
	Data  []*StatisticalResponse `json:"data,omitempty"`
	Group map[string]any         `json:"group,omitempty"`
}

type ActionAggregateQueryClause struct {
	Predicates []*ActionAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                           `json:"type,omitempty"`
}

type ActionAggregateQueryFilter struct {
	Clauses    []*ActionAggregateQueryClause    `json:"clauses,omitempty"`
	Predicates []*ActionAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                           `json:"type,omitempty"`
}

type ActionAggregateQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type ActionAggregateQueryResponse struct {
	Results []*ActionAggregateDataContainer `json:"results,omitempty"`
}

type ActionAggregationQuery struct {
	AlternateTimeDimension       string                      `json:"alternateTimeDimension,omitempty"`
	Filter                       *ActionAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                        `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                      `json:"granularity,omitempty"`
	GroupBy                      []string                    `json:"groupBy,omitempty"`
	Interval                     string                      `json:"interval,omitempty"`
	Metrics                      []string                    `json:"metrics,omitempty"`
	TimeZone                     string                      `json:"timeZone,omitempty"`
	Views                        []*ActionAggregationView    `json:"views,omitempty"`
}

type ActionAggregationView struct {
	Function string            `json:"function,omitempty"`
	Name     string            `json:"name,omitempty"`
	Range    *AggregationRange `json:"range,omitempty"`
	Target   string            `json:"target,omitempty"`
}

type ActionAsyncAggregateQueryResponse struct {
	Cursor  string                          `json:"cursor,omitempty"`
	Results []*ActionAggregateDataContainer `json:"results,omitempty"`
}

type ActionAsyncAggregationQuery struct {
	AlternateTimeDimension       string                      `json:"alternateTimeDimension,omitempty"`
	Filter                       *ActionAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                        `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                      `json:"granularity,omitempty"`
	GroupBy                      []string                    `json:"groupBy,omitempty"`
	Interval                     string                      `json:"interval,omitempty"`
	Metrics                      []string                    `json:"metrics,omitempty"`
	PageSize                     int                         `json:"pageSize,omitempty"`
	TimeZone                     string                      `json:"timeZone,omitempty"`
	Views                        []*ActionAggregationView    `json:"views,omitempty"`
}

type AddressableEntityRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type AgentCopilotAggregateDataContainer struct {
	Data  []*StatisticalResponse `json:"data,omitempty"`
	Group map[string]any         `json:"group,omitempty"`
}

type AgentCopilotAggregateQueryClause struct {
	Predicates []*AgentCopilotAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                                 `json:"type,omitempty"`
}

type AgentCopilotAggregateQueryFilter struct {
	Clauses    []*AgentCopilotAggregateQueryClause    `json:"clauses,omitempty"`
	Predicates []*AgentCopilotAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                                 `json:"type,omitempty"`
}

type AgentCopilotAggregateQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type AgentCopilotAggregateQueryResponse struct {
	Results []*AgentCopilotAggregateDataContainer `json:"results,omitempty"`
}

type AgentCopilotAggregationQuery struct {
	AlternateTimeDimension       string                            `json:"alternateTimeDimension,omitempty"`
	Filter                       *AgentCopilotAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                              `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                            `json:"granularity,omitempty"`
	GroupBy                      []string                          `json:"groupBy,omitempty"`
	Interval                     string                            `json:"interval,omitempty"`
	Limit                        int                               `json:"limit,omitempty"`
	Metrics                      []string                          `json:"metrics,omitempty"`
	QueryType                    string                            `json:"queryType,omitempty"`
	SortMetric                   *AgentCopilotAggregationSort      `json:"sortMetric,omitempty"`
	TimeZone                     string                            `json:"timeZone,omitempty"`
	Views                        []*AgentCopilotAggregationView    `json:"views,omitempty"`
}

type AgentCopilotAggregationSort struct {
	Function string `json:"function,omitempty"`
	Name     string `json:"name,omitempty"`
}

type AgentCopilotAggregationView struct {
	Function string            `json:"function,omitempty"`
	Name     string            `json:"name,omitempty"`
	Range    *AggregationRange `json:"range,omitempty"`
	Target   string            `json:"target,omitempty"`
}

type AgentCopilotAsyncAggregateQueryResponse struct {
	Cursor  string                                `json:"cursor,omitempty"`
	Results []*AgentCopilotAggregateDataContainer `json:"results,omitempty"`
}

type AgentCopilotAsyncAggregationQuery struct {
	AlternateTimeDimension       string                            `json:"alternateTimeDimension,omitempty"`
	Filter                       *AgentCopilotAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                              `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                            `json:"granularity,omitempty"`
	GroupBy                      []string                          `json:"groupBy,omitempty"`
	Interval                     string                            `json:"interval,omitempty"`
	Limit                        int                               `json:"limit,omitempty"`
	Metrics                      []string                          `json:"metrics,omitempty"`
	PageSize                     int                               `json:"pageSize,omitempty"`
	QueryType                    string                            `json:"queryType,omitempty"`
	SortMetric                   *AgentCopilotAggregationSort      `json:"sortMetric,omitempty"`
	TimeZone                     string                            `json:"timeZone,omitempty"`
	Views                        []*AgentCopilotAggregationView    `json:"views,omitempty"`
}

type AgentStateActivityCategoryCount struct {
	ActivityCategory string `json:"activityCategory,omitempty"`
	Count            int    `json:"count,omitempty"`
}

type AgentStateAdherenceStateCount struct {
	AdherenceState string `json:"adherenceState,omitempty"`
	Count          int    `json:"count,omitempty"`
}

type AgentStateAgentQueryClause struct {
	Predicates []*AgentStateAgentQueryPredicate `json:"predicates,omitempty"`
	Type       string                           `json:"type,omitempty"`
}

type AgentStateAgentQueryPredicate struct {
	Dimension string `json:"dimension,omitempty"`
	Value     string `json:"value,omitempty"`
}

type AgentStateCountsRequest struct {
	SessionFilter *AgentStateSessionFilter `json:"sessionFilter,omitempty"`
	UserFilter    *AgentStateUserFilter    `json:"userFilter,omitempty"`
}

type AgentStateIsOutOfOfficeCount struct {
	Count         int  `json:"count,omitempty"`
	IsOutOfOffice bool `json:"isOutOfOffice,omitempty"`
}

type AgentStatePresenceCount struct {
	Count                  int    `json:"count,omitempty"`
	OrganizationPresenceId string `json:"organizationPresenceId,omitempty"`
	SystemPresence         string `json:"systemPresence,omitempty"`
}

type AgentStateQueryRequest struct {
	SessionFilter  *AgentStateSessionFilter `json:"sessionFilter,omitempty"`
	SessionOrder   string                   `json:"sessionOrder,omitempty"`
	SessionOrderBy string                   `json:"sessionOrderBy,omitempty"`
	UserFilter     *AgentStateUserFilter    `json:"userFilter,omitempty"`
	UserOrder      string                   `json:"userOrder,omitempty"`
	UserOrderBy    string                   `json:"userOrderBy,omitempty"`
}

type AgentStateRoutingStatusCount struct {
	Count         int    `json:"count,omitempty"`
	RoutingStatus string `json:"routingStatus,omitempty"`
}

type AgentStateSegmentTypeCount struct {
	Count       int    `json:"count,omitempty"`
	SegmentType string `json:"segmentType,omitempty"`
}

type AgentStateSessionFilter struct {
	Clauses    []*AgentStateSessionQueryClause    `json:"clauses,omitempty"`
	Predicates []*AgentStateSessionQueryPredicate `json:"predicates,omitempty"`
	Type       string                             `json:"type,omitempty"`
}

type AgentStateSessionQueryClause struct {
	Predicates []*AgentStateSessionQueryPredicate `json:"predicates,omitempty"`
	Type       string                             `json:"type,omitempty"`
}

type AgentStateSessionQueryPredicate struct {
	Dimension string `json:"dimension,omitempty"`
	Value     string `json:"value,omitempty"`
}

type AgentStateUserFilter struct {
	Clauses    []*AgentStateAgentQueryClause    `json:"clauses,omitempty"`
	Predicates []*AgentStateAgentQueryPredicate `json:"predicates,omitempty"`
	Type       string                           `json:"type,omitempty"`
}

type AgenticVirtualAgentAggregateDataContainer struct {
	Data  []*StatisticalResponse `json:"data,omitempty"`
	Group map[string]any         `json:"group,omitempty"`
}

type AgenticVirtualAgentAggregateQueryClause struct {
	Predicates []*AgenticVirtualAgentAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                                        `json:"type,omitempty"`
}

type AgenticVirtualAgentAggregateQueryFilter struct {
	Clauses    []*AgenticVirtualAgentAggregateQueryClause    `json:"clauses,omitempty"`
	Predicates []*AgenticVirtualAgentAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                                        `json:"type,omitempty"`
}

type AgenticVirtualAgentAggregateQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type AgenticVirtualAgentAggregateQueryResponse struct {
	Results []*AgenticVirtualAgentAggregateDataContainer `json:"results,omitempty"`
}

type AgenticVirtualAgentAggregationQuery struct {
	AlternateTimeDimension       string                                   `json:"alternateTimeDimension,omitempty"`
	Filter                       *AgenticVirtualAgentAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                                     `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                                   `json:"granularity,omitempty"`
	GroupBy                      []string                                 `json:"groupBy,omitempty"`
	Interval                     string                                   `json:"interval,omitempty"`
	Metrics                      []string                                 `json:"metrics,omitempty"`
	TimeZone                     string                                   `json:"timeZone,omitempty"`
	Views                        []*AgenticVirtualAgentAggregationView    `json:"views,omitempty"`
}

type AgenticVirtualAgentAggregationView struct {
	Function string            `json:"function,omitempty"`
	Name     string            `json:"name,omitempty"`
	Range    *AggregationRange `json:"range,omitempty"`
	Target   string            `json:"target,omitempty"`
}

type AgenticVirtualAgentAsyncAggregateQueryResponse struct {
	Cursor  string                                       `json:"cursor,omitempty"`
	Results []*AgenticVirtualAgentAggregateDataContainer `json:"results,omitempty"`
}

type AgenticVirtualAgentAsyncAggregationQuery struct {
	AlternateTimeDimension       string                                   `json:"alternateTimeDimension,omitempty"`
	Filter                       *AgenticVirtualAgentAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                                     `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                                   `json:"granularity,omitempty"`
	GroupBy                      []string                                 `json:"groupBy,omitempty"`
	Interval                     string                                   `json:"interval,omitempty"`
	Metrics                      []string                                 `json:"metrics,omitempty"`
	PageSize                     int                                      `json:"pageSize,omitempty"`
	TimeZone                     string                                   `json:"timeZone,omitempty"`
	Views                        []*AgenticVirtualAgentAggregationView    `json:"views,omitempty"`
}

type AggregateMetricData struct {
	Metric    string              `json:"metric,omitempty"`
	Qualifier string              `json:"qualifier,omitempty"`
	Stats     *StatisticalSummary `json:"stats,omitempty"`
}

type AggregateViewData struct {
	Name  string              `json:"name,omitempty"`
	Stats *StatisticalSummary `json:"stats,omitempty"`
}

type AggregationRange struct {
	Gte float64 `json:"gte,omitempty"`
	Lt  float64 `json:"lt,omitempty"`
}

type AggregationResult struct {
	Count     int64                     `json:"count,omitempty"`
	Dimension string                    `json:"dimension,omitempty"`
	Metric    string                    `json:"metric,omitempty"`
	Results   []*AggregationResultEntry `json:"results,omitempty"`
	Type      string                    `json:"type,omitempty"`
}

type AggregationResultEntry struct {
	Count int64   `json:"count,omitempty"`
	Gte   float64 `json:"gte,omitempty"`
	Lt    float64 `json:"lt,omitempty"`
	Value string  `json:"value,omitempty"`
}

type AnalyticsAgentGroup struct {
	AgentGroupId   string `json:"agentGroupId,omitempty"`
	AgentGroupType string `json:"agentGroupType,omitempty"`
}

type AnalyticsAgentStateAgentResponse struct {
	ActualActivityCategory    string                                   `json:"actualActivityCategory,omitempty"`
	AdherenceDate             string                                   `json:"adherenceDate,omitempty"`
	AdherenceImpact           string                                   `json:"adherenceImpact,omitempty"`
	AdherenceState            string                                   `json:"adherenceState,omitempty"`
	BusinessUnitId            string                                   `json:"businessUnitId,omitempty"`
	DivisionId                string                                   `json:"divisionId,omitempty"`
	IsOutOfOffice             bool                                     `json:"isOutOfOffice,omitempty"`
	ManagementUnitId          string                                   `json:"managementUnitId,omitempty"`
	ManagerId                 string                                   `json:"managerId,omitempty"`
	OrganizationPresenceId    string                                   `json:"organizationPresenceId,omitempty"`
	PresenceDate              string                                   `json:"presenceDate,omitempty"`
	RoutingStatus             string                                   `json:"routingStatus,omitempty"`
	RoutingStatusDate         string                                   `json:"routingStatusDate,omitempty"`
	ScheduledActivityCategory string                                   `json:"scheduledActivityCategory,omitempty"`
	ScheduledActivityCodeId   string                                   `json:"scheduledActivityCodeId,omitempty"`
	SessionCount              int                                      `json:"sessionCount,omitempty"`
	Sessions                  []*AnalyticsAgentStateAgentSessionResult `json:"sessions,omitempty"`
	SystemPresence            string                                   `json:"systemPresence,omitempty"`
	UserId                    string                                   `json:"userId,omitempty"`
	UserName                  string                                   `json:"userName,omitempty"`
}

type AnalyticsAgentStateAgentSessionResult struct {
	ConversationId           string   `json:"conversationId,omitempty"`
	MediaType                string   `json:"mediaType,omitempty"`
	OriginatingDirection     string   `json:"originatingDirection,omitempty"`
	RequestedLanguageId      string   `json:"requestedLanguageId,omitempty"`
	RequestedRoutingSkillIds []string `json:"requestedRoutingSkillIds,omitempty"`
	RoutedQueueId            string   `json:"routedQueueId,omitempty"`
	SegmentStart             string   `json:"segmentStart,omitempty"`
	SegmentType              string   `json:"segmentType,omitempty"`
	SessionId                string   `json:"sessionId,omitempty"`
	SessionStart             string   `json:"sessionStart,omitempty"`
}

type AnalyticsAgentStateCountsResponse struct {
	ActualActivityCategoryCounts    []*AgentStateActivityCategoryCount `json:"actualActivityCategoryCounts,omitempty"`
	AdherenceStateCounts            []*AgentStateAdherenceStateCount   `json:"adherenceStateCounts,omitempty"`
	IsOutOfOfficeCounts             []*AgentStateIsOutOfOfficeCount    `json:"isOutOfOfficeCounts,omitempty"`
	PresenceCounts                  []*AgentStatePresenceCount         `json:"presenceCounts,omitempty"`
	RoutingStatusCounts             []*AgentStateRoutingStatusCount    `json:"routingStatusCounts,omitempty"`
	ScheduledActivityCategoryCounts []*AgentStateActivityCategoryCount `json:"scheduledActivityCategoryCounts,omitempty"`
	SegmentCounts                   []*AgentStateSegmentTypeCount      `json:"segmentCounts,omitempty"`
}

type AnalyticsAgentStateQueryResponse struct {
	Entities []*AnalyticsAgentStateAgentResponse `json:"entities,omitempty"`
}

type AnalyticsConversation struct {
	AccessAttributes                 []string                `json:"accessAttributes,omitempty"`
	AssociatedConversationId         string                  `json:"associatedConversationId,omitempty"`
	ConferenceStart                  string                  `json:"conferenceStart,omitempty"`
	ConsultationConversationIds      []string                `json:"consultationConversationIds,omitempty"`
	ConversationEnd                  string                  `json:"conversationEnd,omitempty"`
	ConversationId                   string                  `json:"conversationId,omitempty"`
	ConversationInitiator            string                  `json:"conversationInitiator,omitempty"`
	ConversationStart                string                  `json:"conversationStart,omitempty"`
	CustomerParticipation            bool                    `json:"customerParticipation,omitempty"`
	DivisionIds                      []string                `json:"divisionIds,omitempty"`
	Evaluations                      []*AnalyticsEvaluation  `json:"evaluations,omitempty"`
	ExternalTag                      string                  `json:"externalTag,omitempty"`
	InactivityTimeout                string                  `json:"inactivityTimeout,omitempty"`
	KnowledgeBaseIds                 []string                `json:"knowledgeBaseIds,omitempty"`
	MediaStatsMinConversationMos     float64                 `json:"mediaStatsMinConversationMos,omitempty"`
	MediaStatsMinConversationRFactor float64                 `json:"mediaStatsMinConversationRFactor,omitempty"`
	OriginatingDirection             string                  `json:"originatingDirection,omitempty"`
	OriginatingSocialMediaPublic     bool                    `json:"originatingSocialMediaPublic,omitempty"`
	Participants                     []*AnalyticsParticipant `json:"participants,omitempty"`
	Resolutions                      []*AnalyticsResolution  `json:"resolutions,omitempty"`
	SelfServed                       bool                    `json:"selfServed,omitempty"`
	Surveys                          []*AnalyticsSurvey      `json:"surveys,omitempty"`
}

type AnalyticsConversationAsyncQueryResponse struct {
	Conversations        []*AnalyticsConversation `json:"conversations,omitempty"`
	Cursor               string                   `json:"cursor,omitempty"`
	DataAvailabilityDate string                   `json:"dataAvailabilityDate,omitempty"`
}

type AnalyticsConversationQueryResponse struct {
	Aggregations  []*AggregationResult                      `json:"aggregations,omitempty"`
	Conversations []*AnalyticsConversationWithoutAttributes `json:"conversations,omitempty"`
	TotalHits     int                                       `json:"totalHits,omitempty"`
}

type AnalyticsConversationSegment struct {
	AudioMuted                bool                    `json:"audioMuted,omitempty"`
	Conference                bool                    `json:"conference,omitempty"`
	DestinationConversationId string                  `json:"destinationConversationId,omitempty"`
	DestinationSessionId      string                  `json:"destinationSessionId,omitempty"`
	DisconnectType            string                  `json:"disconnectType,omitempty"`
	ErrorCode                 string                  `json:"errorCode,omitempty"`
	GroupId                   string                  `json:"groupId,omitempty"`
	Properties                []*AnalyticsProperty    `json:"properties,omitempty"`
	Q850ResponseCodes         []int64                 `json:"q850ResponseCodes,omitempty"`
	QueueId                   string                  `json:"queueId,omitempty"`
	RequestedLanguageId       string                  `json:"requestedLanguageId,omitempty"`
	RequestedRoutingSkillIds  []string                `json:"requestedRoutingSkillIds,omitempty"`
	RequestedRoutingUserIds   []string                `json:"requestedRoutingUserIds,omitempty"`
	ScoredAgents              []*AnalyticsScoredAgent `json:"scoredAgents,omitempty"`
	SegmentEnd                string                  `json:"segmentEnd,omitempty"`
	SegmentStart              string                  `json:"segmentStart,omitempty"`
	SegmentType               string                  `json:"segmentType,omitempty"`
	SipResponseCodes          []int64                 `json:"sipResponseCodes,omitempty"`
	SourceConversationId      string                  `json:"sourceConversationId,omitempty"`
	SourceSessionId           string                  `json:"sourceSessionId,omitempty"`
	Subject                   string                  `json:"subject,omitempty"`
	VideoMuted                bool                    `json:"videoMuted,omitempty"`
	WrapUpCode                string                  `json:"wrapUpCode,omitempty"`
	WrapUpNote                string                  `json:"wrapUpNote,omitempty"`
	WrapUpTags                []string                `json:"wrapUpTags,omitempty"`
}

type AnalyticsConversationWithoutAttributes struct {
	AccessAttributes                 []string                                 `json:"accessAttributes,omitempty"`
	AssociatedConversationId         string                                   `json:"associatedConversationId,omitempty"`
	ConferenceStart                  string                                   `json:"conferenceStart,omitempty"`
	ConsultationConversationIds      []string                                 `json:"consultationConversationIds,omitempty"`
	ConversationEnd                  string                                   `json:"conversationEnd,omitempty"`
	ConversationId                   string                                   `json:"conversationId,omitempty"`
	ConversationInitiator            string                                   `json:"conversationInitiator,omitempty"`
	ConversationStart                string                                   `json:"conversationStart,omitempty"`
	CustomerParticipation            bool                                     `json:"customerParticipation,omitempty"`
	DivisionIds                      []string                                 `json:"divisionIds,omitempty"`
	Evaluations                      []*AnalyticsEvaluation                   `json:"evaluations,omitempty"`
	ExternalTag                      string                                   `json:"externalTag,omitempty"`
	InactivityTimeout                string                                   `json:"inactivityTimeout,omitempty"`
	KnowledgeBaseIds                 []string                                 `json:"knowledgeBaseIds,omitempty"`
	MediaStatsMinConversationMos     float64                                  `json:"mediaStatsMinConversationMos,omitempty"`
	MediaStatsMinConversationRFactor float64                                  `json:"mediaStatsMinConversationRFactor,omitempty"`
	OriginatingDirection             string                                   `json:"originatingDirection,omitempty"`
	OriginatingSocialMediaPublic     bool                                     `json:"originatingSocialMediaPublic,omitempty"`
	Participants                     []*AnalyticsParticipantWithoutAttributes `json:"participants,omitempty"`
	Resolutions                      []*AnalyticsResolution                   `json:"resolutions,omitempty"`
	SelfServed                       bool                                     `json:"selfServed,omitempty"`
	Surveys                          []*AnalyticsSurvey                       `json:"surveys,omitempty"`
}

type AnalyticsConversationWithoutAttributesMultiGetResponse struct {
	Conversations []*AnalyticsConversationWithoutAttributes `json:"conversations,omitempty"`
}

type AnalyticsDataRetentionResponse struct {
	DateCreated   string `json:"dateCreated,omitempty"`
	DateModified  string `json:"dateModified,omitempty"`
	RetentionDays int    `json:"retentionDays,omitempty"`
}

type AnalyticsEvaluation struct {
	AssigneeApplicable  bool   `json:"assigneeApplicable,omitempty"`
	AssigneeId          string `json:"assigneeId,omitempty"`
	CalibrationId       string `json:"calibrationId,omitempty"`
	ContextId           string `json:"contextId,omitempty"`
	Deleted             bool   `json:"deleted,omitempty"`
	EvaluationId        string `json:"evaluationId,omitempty"`
	EvaluationStatus    string `json:"evaluationStatus,omitempty"`
	EvaluatorId         string `json:"evaluatorId,omitempty"`
	EventTime           string `json:"eventTime,omitempty"`
	FormId              string `json:"formId,omitempty"`
	FormName            string `json:"formName,omitempty"`
	OTotalCriticalScore int64  `json:"oTotalCriticalScore,omitempty"`
	OTotalScore         int64  `json:"oTotalScore,omitempty"`
	QueueId             string `json:"queueId,omitempty"`
	Released            bool   `json:"released,omitempty"`
	Rescored            bool   `json:"rescored,omitempty"`
	SystemSubmitted     bool   `json:"systemSubmitted,omitempty"`
	UserId              string `json:"userId,omitempty"`
}

type AnalyticsFlow struct {
	EndingLanguage           string                  `json:"endingLanguage,omitempty"`
	EntryReason              string                  `json:"entryReason,omitempty"`
	EntryType                string                  `json:"entryType,omitempty"`
	ExitReason               string                  `json:"exitReason,omitempty"`
	FlowId                   string                  `json:"flowId,omitempty"`
	FlowName                 string                  `json:"flowName,omitempty"`
	FlowType                 string                  `json:"flowType,omitempty"`
	FlowVersion              string                  `json:"flowVersion,omitempty"`
	IssuedCallback           bool                    `json:"issuedCallback,omitempty"`
	Outcomes                 []*AnalyticsFlowOutcome `json:"outcomes,omitempty"`
	RecognitionFailureReason string                  `json:"recognitionFailureReason,omitempty"`
	StartingLanguage         string                  `json:"startingLanguage,omitempty"`
	TransferTargetAddress    string                  `json:"transferTargetAddress,omitempty"`
	TransferTargetName       string                  `json:"transferTargetName,omitempty"`
	TransferType             string                  `json:"transferType,omitempty"`
}

type AnalyticsFlowOutcome struct {
	FlowOutcome               string `json:"flowOutcome,omitempty"`
	FlowOutcomeEndTimestamp   string `json:"flowOutcomeEndTimestamp,omitempty"`
	FlowOutcomeId             string `json:"flowOutcomeId,omitempty"`
	FlowOutcomeStartTimestamp string `json:"flowOutcomeStartTimestamp,omitempty"`
	FlowOutcomeValue          string `json:"flowOutcomeValue,omitempty"`
}

type AnalyticsMediaEndpointStat struct {
	Codecs           []string `json:"codecs,omitempty"`
	DiscardedPackets int64    `json:"discardedPackets,omitempty"`
	DuplicatePackets int64    `json:"duplicatePackets,omitempty"`
	EventTime        string   `json:"eventTime,omitempty"`
	InvalidPackets   int64    `json:"invalidPackets,omitempty"`
	MaxLatencyMs     int64    `json:"maxLatencyMs,omitempty"`
	MinMos           float64  `json:"minMos,omitempty"`
	MinRFactor       float64  `json:"minRFactor,omitempty"`
	OverrunPackets   int64    `json:"overrunPackets,omitempty"`
	ReceivedPackets  int64    `json:"receivedPackets,omitempty"`
	UnderrunPackets  int64    `json:"underrunPackets,omitempty"`
}

type AnalyticsParticipant struct {
	Attributes             map[string]any      `json:"attributes,omitempty"`
	ExternalContactId      string              `json:"externalContactId,omitempty"`
	ExternalOrganizationId string              `json:"externalOrganizationId,omitempty"`
	FlaggedReason          string              `json:"flaggedReason,omitempty"`
	ParticipantId          string              `json:"participantId,omitempty"`
	ParticipantName        string              `json:"participantName,omitempty"`
	Purpose                string              `json:"purpose,omitempty"`
	ScreenRecording        bool                `json:"screenRecording,omitempty"`
	Sessions               []*AnalyticsSession `json:"sessions,omitempty"`
	TeamId                 string              `json:"teamId,omitempty"`
	UserId                 string              `json:"userId,omitempty"`
}

type AnalyticsParticipantWithoutAttributes struct {
	ExternalContactId      string              `json:"externalContactId,omitempty"`
	ExternalOrganizationId string              `json:"externalOrganizationId,omitempty"`
	FlaggedReason          string              `json:"flaggedReason,omitempty"`
	ParticipantId          string              `json:"participantId,omitempty"`
	ParticipantName        string              `json:"participantName,omitempty"`
	Purpose                string              `json:"purpose,omitempty"`
	ScreenRecording        bool                `json:"screenRecording,omitempty"`
	Sessions               []*AnalyticsSession `json:"sessions,omitempty"`
	TeamId                 string              `json:"teamId,omitempty"`
	UserId                 string              `json:"userId,omitempty"`
}

type AnalyticsProperty struct {
	Property     string `json:"property,omitempty"`
	PropertyType string `json:"propertyType,omitempty"`
	Value        string `json:"value,omitempty"`
}

type AnalyticsProposedAgent struct {
	AgentRank       int    `json:"agentRank,omitempty"`
	ProposedAgentId string `json:"proposedAgentId,omitempty"`
}

type AnalyticsQueryAggregation struct {
	Dimension string              `json:"dimension,omitempty"`
	Metric    string              `json:"metric,omitempty"`
	Ranges    []*AggregationRange `json:"ranges,omitempty"`
	Size      int                 `json:"size,omitempty"`
	Type      string              `json:"type,omitempty"`
}

type AnalyticsReportingSettings struct {
	MyInteractionsPiiMaskingEnabled bool `json:"myInteractionsPiiMaskingEnabled,omitempty"`
	PiiMaskingEnabled               bool `json:"piiMaskingEnabled,omitempty"`
	QueueAgentAccessObfuscation     bool `json:"queueAgentAccessObfuscation,omitempty"`
}

type AnalyticsResolution struct {
	EventTime           string `json:"eventTime,omitempty"`
	NNextContactAvoided int64  `json:"nNextContactAvoided,omitempty"`
	QueueId             string `json:"queueId,omitempty"`
	UserId              string `json:"userId,omitempty"`
}

type AnalyticsRoutingStatusRecord struct {
	EndTime       string `json:"endTime,omitempty"`
	RoutingStatus string `json:"routingStatus,omitempty"`
	StartTime     string `json:"startTime,omitempty"`
}

type AnalyticsScoredAgent struct {
	AgentScore    int    `json:"agentScore,omitempty"`
	ScoredAgentId string `json:"scoredAgentId,omitempty"`
}

type AnalyticsSession struct {
	ActiveSkillIds               []string                        `json:"activeSkillIds,omitempty"`
	AcwSkipped                   bool                            `json:"acwSkipped,omitempty"`
	AddressFrom                  string                          `json:"addressFrom,omitempty"`
	AddressOther                 string                          `json:"addressOther,omitempty"`
	AddressSelf                  string                          `json:"addressSelf,omitempty"`
	AddressTo                    string                          `json:"addressTo,omitempty"`
	AgentAssistantId             string                          `json:"agentAssistantId,omitempty"`
	AgentBullseyeRing            int                             `json:"agentBullseyeRing,omitempty"`
	AgentGroups                  []*AnalyticsAgentGroup          `json:"agentGroups,omitempty"`
	AgentOwned                   bool                            `json:"agentOwned,omitempty"`
	Ani                          string                          `json:"ani,omitempty"`
	AssignerId                   string                          `json:"assignerId,omitempty"`
	Authenticated                bool                            `json:"authenticated,omitempty"`
	BargedParticipantId          string                          `json:"bargedParticipantId,omitempty"`
	Bcc                          []string                        `json:"bcc,omitempty"`
	CallbackNumbers              []string                        `json:"callbackNumbers,omitempty"`
	CallbackScheduledTime        string                          `json:"callbackScheduledTime,omitempty"`
	CallbackUserName             string                          `json:"callbackUserName,omitempty"`
	Cc                           []string                        `json:"cc,omitempty"`
	Cleared                      bool                            `json:"cleared,omitempty"`
	CoachedParticipantId         string                          `json:"coachedParticipantId,omitempty"`
	CobrowseRole                 string                          `json:"cobrowseRole,omitempty"`
	CobrowseRoomId               string                          `json:"cobrowseRoomId,omitempty"`
	DeliveryPushed               bool                            `json:"deliveryPushed,omitempty"`
	DeliveryStatus               string                          `json:"deliveryStatus,omitempty"`
	DeliveryStatusChangeDate     string                          `json:"deliveryStatusChangeDate,omitempty"`
	DestinationAddresses         []string                        `json:"destinationAddresses,omitempty"`
	DetectedSpeechEnd            string                          `json:"detectedSpeechEnd,omitempty"`
	DetectedSpeechStart          string                          `json:"detectedSpeechStart,omitempty"`
	Direction                    string                          `json:"direction,omitempty"`
	DispositionAnalyzer          string                          `json:"dispositionAnalyzer,omitempty"`
	DispositionName              string                          `json:"dispositionName,omitempty"`
	Dnis                         string                          `json:"dnis,omitempty"`
	EdgeId                       string                          `json:"edgeId,omitempty"`
	EligibleAgentCounts          []int                           `json:"eligibleAgentCounts,omitempty"`
	EngagementSource             string                          `json:"engagementSource,omitempty"`
	ErrorCodeDescription         string                          `json:"errorCodeDescription,omitempty"`
	ExtendedDeliveryStatus       string                          `json:"extendedDeliveryStatus,omitempty"`
	Flow                         *AnalyticsFlow                  `json:"flow,omitempty"`
	FlowInType                   string                          `json:"flowInType,omitempty"`
	FlowOutType                  string                          `json:"flowOutType,omitempty"`
	JourneyActionId              string                          `json:"journeyActionId,omitempty"`
	JourneyActionMapId           string                          `json:"journeyActionMapId,omitempty"`
	JourneyActionMapVersion      int                             `json:"journeyActionMapVersion,omitempty"`
	JourneyCustomerId            string                          `json:"journeyCustomerId,omitempty"`
	JourneyCustomerIdType        string                          `json:"journeyCustomerIdType,omitempty"`
	JourneyCustomerSessionId     string                          `json:"journeyCustomerSessionId,omitempty"`
	JourneyCustomerSessionIdType string                          `json:"journeyCustomerSessionIdType,omitempty"`
	MediaBridgeId                string                          `json:"mediaBridgeId,omitempty"`
	MediaCount                   int                             `json:"mediaCount,omitempty"`
	MediaEndpointStats           []*AnalyticsMediaEndpointStat   `json:"mediaEndpointStats,omitempty"`
	MediaType                    string                          `json:"mediaType,omitempty"`
	MessageType                  string                          `json:"messageType,omitempty"`
	Metrics                      []*AnalyticsSessionMetric       `json:"metrics,omitempty"`
	MonitoredParticipantId       string                          `json:"monitoredParticipantId,omitempty"`
	OutboundCampaignId           string                          `json:"outboundCampaignId,omitempty"`
	OutboundContactId            string                          `json:"outboundContactId,omitempty"`
	OutboundContactListId        string                          `json:"outboundContactListId,omitempty"`
	PeerId                       string                          `json:"peerId,omitempty"`
	ProposedAgents               []*AnalyticsProposedAgent       `json:"proposedAgents,omitempty"`
	ProtocolCallId               string                          `json:"protocolCallId,omitempty"`
	Provider                     string                          `json:"provider,omitempty"`
	Recording                    bool                            `json:"recording,omitempty"`
	Remote                       string                          `json:"remote,omitempty"`
	RemoteNameDisplayable        string                          `json:"remoteNameDisplayable,omitempty"`
	RemovedSkillIds              []string                        `json:"removedSkillIds,omitempty"`
	RequestedRoutings            []string                        `json:"requestedRoutings,omitempty"`
	RoomId                       string                          `json:"roomId,omitempty"`
	RoutingRing                  int                             `json:"routingRing,omitempty"`
	RoutingRule                  string                          `json:"routingRule,omitempty"`
	RoutingRuleType              string                          `json:"routingRuleType,omitempty"`
	ScreenMonitoredUserId        string                          `json:"screenMonitoredUserId,omitempty"`
	ScreenShareAddressSelf       string                          `json:"screenShareAddressSelf,omitempty"`
	ScreenShareRoomId            string                          `json:"screenShareRoomId,omitempty"`
	ScriptId                     string                          `json:"scriptId,omitempty"`
	Segments                     []*AnalyticsConversationSegment `json:"segments,omitempty"`
	SelectedAgentId              string                          `json:"selectedAgentId,omitempty"`
	SelectedAgentRank            int                             `json:"selectedAgentRank,omitempty"`
	SessionDnis                  string                          `json:"sessionDnis,omitempty"`
	SessionId                    string                          `json:"sessionId,omitempty"`
	SharingScreen                bool                            `json:"sharingScreen,omitempty"`
	SkillExpressionId            string                          `json:"skillExpressionId,omitempty"`
	SkipEnabled                  bool                            `json:"skipEnabled,omitempty"`
	SnippetRecording             bool                            `json:"snippetRecording,omitempty"`
	TimeoutSeconds               int                             `json:"timeoutSeconds,omitempty"`
	UsedRouting                  string                          `json:"usedRouting,omitempty"`
	VideoAddressSelf             string                          `json:"videoAddressSelf,omitempty"`
	VideoRoomId                  string                          `json:"videoRoomId,omitempty"`
	WaitingInteractionCounts     []int                           `json:"waitingInteractionCounts,omitempty"`
}

type AnalyticsSessionMetric struct {
	EmitDate string `json:"emitDate,omitempty"`
	Name     string `json:"name,omitempty"`
	Value    int64  `json:"value,omitempty"`
}

type AnalyticsSurvey struct {
	EventTime             string `json:"eventTime,omitempty"`
	OSurveyTotalScore     int64  `json:"oSurveyTotalScore,omitempty"`
	QueueId               string `json:"queueId,omitempty"`
	SurveyCompletedDate   string `json:"surveyCompletedDate,omitempty"`
	SurveyFormContextId   string `json:"surveyFormContextId,omitempty"`
	SurveyFormId          string `json:"surveyFormId,omitempty"`
	SurveyFormName        string `json:"surveyFormName,omitempty"`
	SurveyId              string `json:"surveyId,omitempty"`
	SurveyPartialResponse bool   `json:"surveyPartialResponse,omitempty"`
	SurveyPromoterScore   int    `json:"surveyPromoterScore,omitempty"`
	SurveyStatus          string `json:"surveyStatus,omitempty"`
	SurveyType            string `json:"surveyType,omitempty"`
	UserId                string `json:"userId,omitempty"`
}

type AnalyticsUserDetail struct {
	PrimaryPresence []*AnalyticsUserPresenceRecord  `json:"primaryPresence,omitempty"`
	RoutingStatus   []*AnalyticsRoutingStatusRecord `json:"routingStatus,omitempty"`
	UserId          string                          `json:"userId,omitempty"`
}

type AnalyticsUserDetailsAsyncQueryResponse struct {
	Cursor               string                 `json:"cursor,omitempty"`
	DataAvailabilityDate string                 `json:"dataAvailabilityDate,omitempty"`
	UserDetails          []*AnalyticsUserDetail `json:"userDetails,omitempty"`
}

type AnalyticsUserDetailsQueryResponse struct {
	Aggregations []*AggregationResult   `json:"aggregations,omitempty"`
	TotalHits    int                    `json:"totalHits,omitempty"`
	UserDetails  []*AnalyticsUserDetail `json:"userDetails,omitempty"`
}

type AnalyticsUserPresenceRecord struct {
	EndTime                string `json:"endTime,omitempty"`
	OrganizationPresenceId string `json:"organizationPresenceId,omitempty"`
	StartTime              string `json:"startTime,omitempty"`
	SystemPresence         string `json:"systemPresence,omitempty"`
}

type AsyncConversationQuery struct {
	ConversationFilters        []*ConversationDetailQueryFilter `json:"conversationFilters,omitempty"`
	EvaluationFilters          []*EvaluationDetailQueryFilter   `json:"evaluationFilters,omitempty"`
	Interval                   string                           `json:"interval,omitempty"`
	Limit                      int                              `json:"limit,omitempty"`
	Order                      string                           `json:"order,omitempty"`
	OrderBy                    string                           `json:"orderBy,omitempty"`
	ResolutionFilters          []*ResolutionDetailQueryFilter   `json:"resolutionFilters,omitempty"`
	SegmentFilters             []*SegmentDetailQueryFilter      `json:"segmentFilters,omitempty"`
	StartOfDayIntervalMatching bool                             `json:"startOfDayIntervalMatching,omitempty"`
	SurveyFilters              []*SurveyDetailQueryFilter       `json:"surveyFilters,omitempty"`
}

type AsyncQueryResponse struct {
	JobId string `json:"jobId,omitempty"`
}

type AsyncQueryStatus struct {
	CompletionDate string `json:"completionDate,omitempty"`
	ErrorMessage   string `json:"errorMessage,omitempty"`
	ExpirationDate string `json:"expirationDate,omitempty"`
	State          string `json:"state,omitempty"`
	SubmissionDate string `json:"submissionDate,omitempty"`
}

type AsyncUserDetailsQuery struct {
	Interval             string                            `json:"interval,omitempty"`
	Limit                int                               `json:"limit,omitempty"`
	Order                string                            `json:"order,omitempty"`
	PresenceFilters      []*PresenceDetailQueryFilter      `json:"presenceFilters,omitempty"`
	RoutingStatusFilters []*RoutingStatusDetailQueryFilter `json:"routingStatusFilters,omitempty"`
	UserFilters          []*UserDetailQueryFilter          `json:"userFilters,omitempty"`
}

type BotAggregateDataContainer struct {
	Data  []*StatisticalResponse `json:"data,omitempty"`
	Group map[string]any         `json:"group,omitempty"`
}

type BotAggregateQueryClause struct {
	Predicates []*BotAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                        `json:"type,omitempty"`
}

type BotAggregateQueryFilter struct {
	Clauses    []*BotAggregateQueryClause    `json:"clauses,omitempty"`
	Predicates []*BotAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                        `json:"type,omitempty"`
}

type BotAggregateQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type BotAggregateQueryResponse struct {
	Results []*BotAggregateDataContainer `json:"results,omitempty"`
}

type BotAggregationQuery struct {
	AlternateTimeDimension       string                   `json:"alternateTimeDimension,omitempty"`
	Filter                       *BotAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                     `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                   `json:"granularity,omitempty"`
	GroupBy                      []string                 `json:"groupBy,omitempty"`
	Interval                     string                   `json:"interval,omitempty"`
	Limit                        int                      `json:"limit,omitempty"`
	Metrics                      []string                 `json:"metrics,omitempty"`
	QueryType                    string                   `json:"queryType,omitempty"`
	SortMetric                   *BotAggregationSort      `json:"sortMetric,omitempty"`
	TimeZone                     string                   `json:"timeZone,omitempty"`
	Views                        []*BotAggregationView    `json:"views,omitempty"`
}

type BotAggregationSort struct {
	Function string `json:"function,omitempty"`
	Name     string `json:"name,omitempty"`
}

type BotAggregationView struct {
	Function string            `json:"function,omitempty"`
	Name     string            `json:"name,omitempty"`
	Range    *AggregationRange `json:"range,omitempty"`
	Target   string            `json:"target,omitempty"`
}

type BotAsyncAggregateQueryResponse struct {
	Cursor  string                       `json:"cursor,omitempty"`
	Results []*BotAggregateDataContainer `json:"results,omitempty"`
}

type BotAsyncAggregationQuery struct {
	AlternateTimeDimension       string                   `json:"alternateTimeDimension,omitempty"`
	Filter                       *BotAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                     `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                   `json:"granularity,omitempty"`
	GroupBy                      []string                 `json:"groupBy,omitempty"`
	Interval                     string                   `json:"interval,omitempty"`
	Limit                        int                      `json:"limit,omitempty"`
	Metrics                      []string                 `json:"metrics,omitempty"`
	PageSize                     int                      `json:"pageSize,omitempty"`
	QueryType                    string                   `json:"queryType,omitempty"`
	SortMetric                   *BotAggregationSort      `json:"sortMetric,omitempty"`
	TimeZone                     string                   `json:"timeZone,omitempty"`
	Views                        []*BotAggregationView    `json:"views,omitempty"`
}

type BotChannel struct {
	InputModes  []string          `json:"inputModes,omitempty"`
	Name        string            `json:"name,omitempty"`
	OutputModes []string          `json:"outputModes,omitempty"`
	UserAgent   *TextBotUserAgent `json:"userAgent,omitempty"`
}

type BotFlowSession struct {
	BotResult         string                `json:"botResult,omitempty"`
	BotResultCategory string                `json:"botResultCategory,omitempty"`
	Channel           *BotChannel           `json:"channel,omitempty"`
	Conversation      *AddressableEntityRef `json:"conversation,omitempty"`
	DateCompleted     string                `json:"dateCompleted,omitempty"`
	DateCreated       string                `json:"dateCreated,omitempty"`
	EndLanguage       string                `json:"endLanguage,omitempty"`
	Flow              *Entity               `json:"flow,omitempty"`
	Id                string                `json:"id,omitempty"`
	Language          string                `json:"language,omitempty"`
}

type CaseManagementAggregateDataContainer struct {
	Data  []*StatisticalResponse `json:"data,omitempty"`
	Group map[string]any         `json:"group,omitempty"`
}

type CaseManagementAggregateQueryClause struct {
	Predicates []*CaseManagementAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                                   `json:"type,omitempty"`
}

type CaseManagementAggregateQueryFilter struct {
	Clauses    []*CaseManagementAggregateQueryClause    `json:"clauses,omitempty"`
	Predicates []*CaseManagementAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                                   `json:"type,omitempty"`
}

type CaseManagementAggregateQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type CaseManagementAggregateQueryResponse struct {
	Results []*CaseManagementAggregateDataContainer `json:"results,omitempty"`
}

type CaseManagementAggregationQuery struct {
	AlternateTimeDimension       string                              `json:"alternateTimeDimension,omitempty"`
	Filter                       *CaseManagementAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                                `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                              `json:"granularity,omitempty"`
	GroupBy                      []string                            `json:"groupBy,omitempty"`
	Interval                     string                              `json:"interval,omitempty"`
	Metrics                      []string                            `json:"metrics,omitempty"`
	TimeZone                     string                              `json:"timeZone,omitempty"`
	Views                        []*CaseManagementAggregationView    `json:"views,omitempty"`
}

type CaseManagementAggregationView struct {
	Function string            `json:"function,omitempty"`
	Name     string            `json:"name,omitempty"`
	Range    *AggregationRange `json:"range,omitempty"`
	Target   string            `json:"target,omitempty"`
}

type CaseManagementAsyncAggregateQueryResponse struct {
	Cursor  string                                  `json:"cursor,omitempty"`
	Results []*CaseManagementAggregateDataContainer `json:"results,omitempty"`
}

type CaseManagementAsyncAggregationQuery struct {
	AlternateTimeDimension       string                              `json:"alternateTimeDimension,omitempty"`
	Filter                       *CaseManagementAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                                `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                              `json:"granularity,omitempty"`
	GroupBy                      []string                            `json:"groupBy,omitempty"`
	Interval                     string                              `json:"interval,omitempty"`
	Metrics                      []string                            `json:"metrics,omitempty"`
	PageSize                     int                                 `json:"pageSize,omitempty"`
	TimeZone                     string                              `json:"timeZone,omitempty"`
	Views                        []*CaseManagementAggregationView    `json:"views,omitempty"`
}

type ChartColumn struct {
	ColumnType string `json:"columnType,omitempty"`
	Id         string `json:"id,omitempty"`
}

type ConversationActivityData struct {
	Data      []*ConversationActivityMetricValue `json:"data,omitempty"`
	Entities  []*ConversationActivityEntityData  `json:"entities,omitempty"`
	Group     map[string]any                     `json:"group,omitempty"`
	Truncated bool                               `json:"truncated,omitempty"`
}

type ConversationActivityEntityData struct {
	ActiveRouting            string                             `json:"activeRouting,omitempty"`
	ActivityDate             string                             `json:"activityDate,omitempty"`
	AddressFrom              string                             `json:"addressFrom,omitempty"`
	AddressTo                string                             `json:"addressTo,omitempty"`
	Ani                      string                             `json:"ani,omitempty"`
	ConversationId           string                             `json:"conversationId,omitempty"`
	ConvertedFrom            string                             `json:"convertedFrom,omitempty"`
	ConvertedTo              string                             `json:"convertedTo,omitempty"`
	Direction                string                             `json:"direction,omitempty"`
	Dnis                     string                             `json:"dnis,omitempty"`
	MediaType                string                             `json:"mediaType,omitempty"`
	Metric                   string                             `json:"metric,omitempty"`
	ParticipantName          string                             `json:"participantName,omitempty"`
	QueueId                  string                             `json:"queueId,omitempty"`
	RequestedLanguageId      string                             `json:"requestedLanguageId,omitempty"`
	RequestedRoutingSkillIds []string                           `json:"requestedRoutingSkillIds,omitempty"`
	RequestedRoutings        []string                           `json:"requestedRoutings,omitempty"`
	RoutingPriority          int64                              `json:"routingPriority,omitempty"`
	ScoredAgents             []*ConversationActivityScoredAgent `json:"scoredAgents,omitempty"`
	SessionId                string                             `json:"sessionId,omitempty"`
	TeamId                   string                             `json:"teamId,omitempty"`
	UsedRouting              string                             `json:"usedRouting,omitempty"`
	UserId                   string                             `json:"userId,omitempty"`
}

type ConversationActivityMetricValue struct {
	CalculatedMetricValue int64    `json:"calculatedMetricValue,omitempty"`
	Count                 int      `json:"count,omitempty"`
	EntityIds             []string `json:"entityIds,omitempty"`
	Metric                string   `json:"metric,omitempty"`
	Qualifier             string   `json:"qualifier,omitempty"`
}

type ConversationActivityQuery struct {
	Filter  *ConversationActivityQueryFilter   `json:"filter,omitempty"`
	GroupBy []string                           `json:"groupBy,omitempty"`
	Metrics []*ConversationActivityQueryMetric `json:"metrics,omitempty"`
	Order   string                             `json:"order,omitempty"`
}

type ConversationActivityQueryClause struct {
	Predicates []*ConversationActivityQueryPredicate `json:"predicates,omitempty"`
	Type       string                                `json:"type,omitempty"`
}

type ConversationActivityQueryFilter struct {
	Clauses    []*ConversationActivityQueryClause    `json:"clauses,omitempty"`
	Predicates []*ConversationActivityQueryPredicate `json:"predicates,omitempty"`
	Type       string                                `json:"type,omitempty"`
}

type ConversationActivityQueryMetric struct {
	Details bool   `json:"details,omitempty"`
	Metric  string `json:"metric,omitempty"`
}

type ConversationActivityQueryPredicate struct {
	Dimension string `json:"dimension,omitempty"`
	Operator  string `json:"operator,omitempty"`
	Type      string `json:"type,omitempty"`
	Value     string `json:"value,omitempty"`
}

type ConversationActivityResponse struct {
	EntityIdDimension string                      `json:"entityIdDimension,omitempty"`
	Results           []*ConversationActivityData `json:"results,omitempty"`
}

type ConversationActivityScoredAgent struct {
	AgentScore    int    `json:"agentScore,omitempty"`
	ScoredAgentId string `json:"scoredAgentId,omitempty"`
}

type ConversationAggregateDataContainer struct {
	Data  []*StatisticalResponse `json:"data,omitempty"`
	Group map[string]any         `json:"group,omitempty"`
}

type ConversationAggregateQueryClause struct {
	Predicates []*ConversationAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                                 `json:"type,omitempty"`
}

type ConversationAggregateQueryFilter struct {
	Clauses    []*ConversationAggregateQueryClause    `json:"clauses,omitempty"`
	Predicates []*ConversationAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                                 `json:"type,omitempty"`
}

type ConversationAggregateQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type ConversationAggregateQueryResponse struct {
	Results []*ConversationAggregateDataContainer `json:"results,omitempty"`
}

type ConversationAggregationQuery struct {
	AlternateTimeDimension       string                            `json:"alternateTimeDimension,omitempty"`
	Filter                       *ConversationAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                              `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                            `json:"granularity,omitempty"`
	GroupBy                      []string                          `json:"groupBy,omitempty"`
	Interval                     string                            `json:"interval,omitempty"`
	Limit                        int                               `json:"limit,omitempty"`
	Metrics                      []string                          `json:"metrics,omitempty"`
	QueryType                    string                            `json:"queryType,omitempty"`
	SortMetric                   *ConversationAggregationSort      `json:"sortMetric,omitempty"`
	TimeZone                     string                            `json:"timeZone,omitempty"`
	Views                        []*ConversationAggregationView    `json:"views,omitempty"`
}

type ConversationAggregationSort struct {
	Function string `json:"function,omitempty"`
	Name     string `json:"name,omitempty"`
}

type ConversationAggregationView struct {
	Function string            `json:"function,omitempty"`
	Name     string            `json:"name,omitempty"`
	Range    *AggregationRange `json:"range,omitempty"`
	Target   string            `json:"target,omitempty"`
}

type ConversationAsyncAggregateQueryResponse struct {
	Cursor  string                                `json:"cursor,omitempty"`
	Results []*ConversationAggregateDataContainer `json:"results,omitempty"`
}

type ConversationAsyncAggregationQuery struct {
	AlternateTimeDimension       string                            `json:"alternateTimeDimension,omitempty"`
	Filter                       *ConversationAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                              `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                            `json:"granularity,omitempty"`
	GroupBy                      []string                          `json:"groupBy,omitempty"`
	Interval                     string                            `json:"interval,omitempty"`
	Limit                        int                               `json:"limit,omitempty"`
	Metrics                      []string                          `json:"metrics,omitempty"`
	PageSize                     int                               `json:"pageSize,omitempty"`
	QueryType                    string                            `json:"queryType,omitempty"`
	SortMetric                   *ConversationAggregationSort      `json:"sortMetric,omitempty"`
	TimeZone                     string                            `json:"timeZone,omitempty"`
	Views                        []*ConversationAggregationView    `json:"views,omitempty"`
}

type ConversationDetailQueryClause struct {
	Predicates []*ConversationDetailQueryPredicate `json:"predicates,omitempty"`
	Type       string                              `json:"type,omitempty"`
}

type ConversationDetailQueryFilter struct {
	Clauses    []*ConversationDetailQueryClause    `json:"clauses,omitempty"`
	Predicates []*ConversationDetailQueryPredicate `json:"predicates,omitempty"`
	Type       string                              `json:"type,omitempty"`
}

type ConversationDetailQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Metric    string        `json:"metric,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type ConversationProperties struct {
	FilterWrapUpNotes bool `json:"filterWrapUpNotes,omitempty"`
	IsAcd             bool `json:"isAcd,omitempty"`
	IsActive          bool `json:"isActive,omitempty"`
	IsCobrowse        bool `json:"isCobrowse,omitempty"`
	IsFlagged         bool `json:"isFlagged,omitempty"`
	IsMonitored       bool `json:"isMonitored,omitempty"`
	IsPreferred       bool `json:"isPreferred,omitempty"`
	IsScreenMonitored bool `json:"isScreenMonitored,omitempty"`
	IsScreenshare     bool `json:"isScreenshare,omitempty"`
	IsVoicemail       bool `json:"isVoicemail,omitempty"`
	IsWaiting         bool `json:"isWaiting,omitempty"`
	MatchAll          bool `json:"matchAll,omitempty"`
}

type ConversationQuery struct {
	Aggregations        []*AnalyticsQueryAggregation     `json:"aggregations,omitempty"`
	ConversationFilters []*ConversationDetailQueryFilter `json:"conversationFilters,omitempty"`
	EvaluationFilters   []*EvaluationDetailQueryFilter   `json:"evaluationFilters,omitempty"`
	Interval            string                           `json:"interval,omitempty"`
	Order               string                           `json:"order,omitempty"`
	OrderBy             string                           `json:"orderBy,omitempty"`
	Paging              *PagingSpec                      `json:"paging,omitempty"`
	ResolutionFilters   []*ResolutionDetailQueryFilter   `json:"resolutionFilters,omitempty"`
	SegmentFilters      []*SegmentDetailQueryFilter      `json:"segmentFilters,omitempty"`
	SurveyFilters       []*SurveyDetailQueryFilter       `json:"surveyFilters,omitempty"`
}

type CopilotAggregateDataContainer struct {
	Data  []*StatisticalResponse `json:"data,omitempty"`
	Group map[string]any         `json:"group,omitempty"`
}

type CopilotAggregateQueryClause struct {
	Predicates []*CopilotAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                            `json:"type,omitempty"`
}

type CopilotAggregateQueryFilter struct {
	Clauses    []*CopilotAggregateQueryClause    `json:"clauses,omitempty"`
	Predicates []*CopilotAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                            `json:"type,omitempty"`
}

type CopilotAggregateQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type CopilotAggregateQueryResponse struct {
	Results []*CopilotAggregateDataContainer `json:"results,omitempty"`
}

type CopilotAggregationQuery struct {
	AlternateTimeDimension       string                       `json:"alternateTimeDimension,omitempty"`
	Filter                       *CopilotAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                         `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                       `json:"granularity,omitempty"`
	GroupBy                      []string                     `json:"groupBy,omitempty"`
	Interval                     string                       `json:"interval,omitempty"`
	Metrics                      []string                     `json:"metrics,omitempty"`
	TimeZone                     string                       `json:"timeZone,omitempty"`
	Views                        []*CopilotAggregationView    `json:"views,omitempty"`
}

type CopilotAggregationView struct {
	Function string            `json:"function,omitempty"`
	Name     string            `json:"name,omitempty"`
	Range    *AggregationRange `json:"range,omitempty"`
	Target   string            `json:"target,omitempty"`
}

type CopilotAsyncAggregateQueryResponse struct {
	Cursor  string                           `json:"cursor,omitempty"`
	Results []*CopilotAggregateDataContainer `json:"results,omitempty"`
}

type CopilotAsyncAggregationQuery struct {
	AlternateTimeDimension       string                       `json:"alternateTimeDimension,omitempty"`
	Filter                       *CopilotAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                         `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                       `json:"granularity,omitempty"`
	GroupBy                      []string                     `json:"groupBy,omitempty"`
	Interval                     string                       `json:"interval,omitempty"`
	Metrics                      []string                     `json:"metrics,omitempty"`
	PageSize                     int                          `json:"pageSize,omitempty"`
	TimeZone                     string                       `json:"timeZone,omitempty"`
	Views                        []*CopilotAggregationView    `json:"views,omitempty"`
}

type Cursors struct {
	After  string `json:"after,omitempty"`
	Before string `json:"before,omitempty"`
}

type DashboardConfiguration struct {
	Columns              int                   `json:"columns,omitempty"`
	CreatedBy            *AddressableEntityRef `json:"createdBy,omitempty"`
	DashboardsSharedWith *DashboardsSharedWith `json:"dashboardsSharedWith,omitempty"`
	DateCreated          string                `json:"dateCreated,omitempty"`
	DateDeleted          string                `json:"dateDeleted,omitempty"`
	DateModified         string                `json:"dateModified,omitempty"`
	Favorite             bool                  `json:"favorite,omitempty"`
	Id                   string                `json:"id,omitempty"`
	LayoutType           string                `json:"layoutType,omitempty"`
	Name                 string                `json:"name,omitempty"`
	PublicDashboard      bool                  `json:"publicDashboard,omitempty"`
	Restricted           bool                  `json:"restricted,omitempty"`
	Rows                 int                   `json:"rows,omitempty"`
	SelfUri              string                `json:"selfUri,omitempty"`
	Shared               bool                  `json:"shared,omitempty"`
	Widgets              []*Widget             `json:"widgets,omitempty"`
}

type DashboardConfigurationBulkRequest struct {
	DashboardConfigurationIds []string `json:"dashboardConfigurationIds,omitempty"`
}

type DashboardConfigurationListing struct {
	Entities    []*DashboardConfiguration `json:"entities,omitempty"`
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

type DashboardConfigurationQueryRequest struct {
	DashboardConfigurationIds []string `json:"dashboardConfigurationIds,omitempty"`
	PageNumber                int      `json:"pageNumber,omitempty"`
	PageSize                  int      `json:"pageSize,omitempty"`
	SortBy                    string   `json:"sortBy,omitempty"`
}

type DashboardUser struct {
	DashboardCount       int    `json:"dashboardCount,omitempty"`
	Id                   string `json:"id,omitempty"`
	Name                 string `json:"name,omitempty"`
	PublicDashboardCount int    `json:"publicDashboardCount,omitempty"`
	SelfUri              string `json:"selfUri,omitempty"`
	State                string `json:"state,omitempty"`
}

type DashboardUserListing struct {
	Entities    []*DashboardUser `json:"entities,omitempty"`
	FirstUri    string           `json:"firstUri,omitempty"`
	LastUri     string           `json:"lastUri,omitempty"`
	NextUri     string           `json:"nextUri,omitempty"`
	PageCount   int              `json:"pageCount,omitempty"`
	PageNumber  int              `json:"pageNumber,omitempty"`
	PageSize    int              `json:"pageSize,omitempty"`
	PreviousUri string           `json:"previousUri,omitempty"`
	SelfUri     string           `json:"selfUri,omitempty"`
	Total       int64            `json:"total,omitempty"`
}

type DashboardsSharedWith struct {
	TeamIds []string `json:"teamIds,omitempty"`
	UserIds []string `json:"userIds,omitempty"`
}

type DataAvailabilityResponse struct {
	DataAvailabilityDate string `json:"dataAvailabilityDate,omitempty"`
}

type DataExtractionFileSchema struct {
	DataSchema  string `json:"dataSchema,omitempty"`
	DateCreated string `json:"dateCreated,omitempty"`
	DateExpires string `json:"dateExpires,omitempty"`
	Id          string `json:"id,omitempty"`
}

type DataExtractionFileSchemaListing struct {
	EnabledDataSchemas []string                    `json:"enabledDataSchemas,omitempty"`
	Entities           []*DataExtractionFileSchema `json:"entities,omitempty"`
	Errors             *ErrorBody                  `json:"errors,omitempty"`
	NextUri            string                      `json:"nextUri,omitempty"`
	PreviousUri        string                      `json:"previousUri,omitempty"`
	SelfUri            string                      `json:"selfUri,omitempty"`
}

type DataExtractionFileUrl struct {
	Id        string `json:"id,omitempty"`
	SignedUrl string `json:"signedUrl,omitempty"`
}

type DataExtractionFileUrlListing struct {
	Entities []*DataExtractionFileUrl `json:"entities,omitempty"`
}

type Detail struct {
	EntityId   string `json:"entityId,omitempty"`
	EntityName string `json:"entityName,omitempty"`
	ErrorCode  string `json:"errorCode,omitempty"`
	FieldName  string `json:"fieldName,omitempty"`
}

type DownloadServiceRequest struct {
	Files []string `json:"files,omitempty"`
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

type EvaluationAggregateDataContainer struct {
	Data  []*StatisticalResponse `json:"data,omitempty"`
	Group map[string]any         `json:"group,omitempty"`
}

type EvaluationAggregateQueryClause struct {
	Predicates []*EvaluationAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                               `json:"type,omitempty"`
}

type EvaluationAggregateQueryFilter struct {
	Clauses    []*EvaluationAggregateQueryClause    `json:"clauses,omitempty"`
	Predicates []*EvaluationAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                               `json:"type,omitempty"`
}

type EvaluationAggregateQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type EvaluationAggregateQueryResponse struct {
	Results []*EvaluationAggregateDataContainer `json:"results,omitempty"`
}

type EvaluationAggregationQuery struct {
	AlternateTimeDimension       string                          `json:"alternateTimeDimension,omitempty"`
	Filter                       *EvaluationAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                            `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                          `json:"granularity,omitempty"`
	GroupBy                      []string                        `json:"groupBy,omitempty"`
	Interval                     string                          `json:"interval,omitempty"`
	Metrics                      []string                        `json:"metrics,omitempty"`
	TimeZone                     string                          `json:"timeZone,omitempty"`
	Views                        []*EvaluationAggregationView    `json:"views,omitempty"`
}

type EvaluationAggregationView struct {
	Function string            `json:"function,omitempty"`
	Name     string            `json:"name,omitempty"`
	Range    *AggregationRange `json:"range,omitempty"`
	Target   string            `json:"target,omitempty"`
}

type EvaluationAsyncAggregateQueryResponse struct {
	Cursor  string                              `json:"cursor,omitempty"`
	Results []*EvaluationAggregateDataContainer `json:"results,omitempty"`
}

type EvaluationAsyncAggregationQuery struct {
	AlternateTimeDimension       string                          `json:"alternateTimeDimension,omitempty"`
	Filter                       *EvaluationAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                            `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                          `json:"granularity,omitempty"`
	GroupBy                      []string                        `json:"groupBy,omitempty"`
	Interval                     string                          `json:"interval,omitempty"`
	Metrics                      []string                        `json:"metrics,omitempty"`
	PageSize                     int                             `json:"pageSize,omitempty"`
	TimeZone                     string                          `json:"timeZone,omitempty"`
	Views                        []*EvaluationAggregationView    `json:"views,omitempty"`
}

type EvaluationDetailQueryClause struct {
	Predicates []*EvaluationDetailQueryPredicate `json:"predicates,omitempty"`
	Type       string                            `json:"type,omitempty"`
}

type EvaluationDetailQueryFilter struct {
	Clauses    []*EvaluationDetailQueryClause    `json:"clauses,omitempty"`
	Predicates []*EvaluationDetailQueryPredicate `json:"predicates,omitempty"`
	Type       string                            `json:"type,omitempty"`
}

type EvaluationDetailQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Metric    string        `json:"metric,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type FlowActivityData struct {
	Data      []*FlowActivityMetricValue `json:"data,omitempty"`
	Entities  []*FlowActivityEntityData  `json:"entities,omitempty"`
	Group     map[string]any             `json:"group,omitempty"`
	Truncated bool                       `json:"truncated,omitempty"`
}

type FlowActivityEntityData struct {
	ActiveRouting            string                     `json:"activeRouting,omitempty"`
	ActivityDate             string                     `json:"activityDate,omitempty"`
	AddressFrom              string                     `json:"addressFrom,omitempty"`
	AddressTo                string                     `json:"addressTo,omitempty"`
	Ani                      string                     `json:"ani,omitempty"`
	ConversationId           string                     `json:"conversationId,omitempty"`
	ConvertedFrom            string                     `json:"convertedFrom,omitempty"`
	ConvertedTo              string                     `json:"convertedTo,omitempty"`
	Direction                string                     `json:"direction,omitempty"`
	Dnis                     string                     `json:"dnis,omitempty"`
	FlowId                   string                     `json:"flowId,omitempty"`
	FlowType                 string                     `json:"flowType,omitempty"`
	MediaType                string                     `json:"mediaType,omitempty"`
	Metric                   string                     `json:"metric,omitempty"`
	ParticipantName          string                     `json:"participantName,omitempty"`
	QueueId                  string                     `json:"queueId,omitempty"`
	RequestedLanguageId      string                     `json:"requestedLanguageId,omitempty"`
	RequestedRoutingSkillIds []string                   `json:"requestedRoutingSkillIds,omitempty"`
	RequestedRoutings        []string                   `json:"requestedRoutings,omitempty"`
	RoutingPriority          int64                      `json:"routingPriority,omitempty"`
	ScoredAgents             []*FlowActivityScoredAgent `json:"scoredAgents,omitempty"`
	SessionId                string                     `json:"sessionId,omitempty"`
	TeamId                   string                     `json:"teamId,omitempty"`
	UsedRouting              string                     `json:"usedRouting,omitempty"`
	UserId                   string                     `json:"userId,omitempty"`
}

type FlowActivityMetricValue struct {
	Count     int      `json:"count,omitempty"`
	EntityIds []string `json:"entityIds,omitempty"`
	Metric    string   `json:"metric,omitempty"`
	Qualifier string   `json:"qualifier,omitempty"`
}

type FlowActivityQuery struct {
	Filter  *FlowActivityQueryFilter   `json:"filter,omitempty"`
	GroupBy []string                   `json:"groupBy,omitempty"`
	Metrics []*FlowActivityQueryMetric `json:"metrics,omitempty"`
	Order   string                     `json:"order,omitempty"`
}

type FlowActivityQueryClause struct {
	Predicates []*FlowActivityQueryPredicate `json:"predicates,omitempty"`
	Type       string                        `json:"type,omitempty"`
}

type FlowActivityQueryFilter struct {
	Clauses    []*FlowActivityQueryClause    `json:"clauses,omitempty"`
	Predicates []*FlowActivityQueryPredicate `json:"predicates,omitempty"`
	Type       string                        `json:"type,omitempty"`
}

type FlowActivityQueryMetric struct {
	Details bool   `json:"details,omitempty"`
	Metric  string `json:"metric,omitempty"`
}

type FlowActivityQueryPredicate struct {
	Dimension string `json:"dimension,omitempty"`
	Operator  string `json:"operator,omitempty"`
	Type      string `json:"type,omitempty"`
	Value     string `json:"value,omitempty"`
}

type FlowActivityResponse struct {
	EntityIdDimension string              `json:"entityIdDimension,omitempty"`
	Results           []*FlowActivityData `json:"results,omitempty"`
}

type FlowActivityScoredAgent struct {
	AgentScore    int    `json:"agentScore,omitempty"`
	ScoredAgentId string `json:"scoredAgentId,omitempty"`
}

type FlowAggregateDataContainer struct {
	Data  []*StatisticalResponse `json:"data,omitempty"`
	Group map[string]any         `json:"group,omitempty"`
}

type FlowAggregateQueryClause struct {
	Predicates []*FlowAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                         `json:"type,omitempty"`
}

type FlowAggregateQueryFilter struct {
	Clauses    []*FlowAggregateQueryClause    `json:"clauses,omitempty"`
	Predicates []*FlowAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                         `json:"type,omitempty"`
}

type FlowAggregateQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type FlowAggregateQueryResponse struct {
	Results []*FlowAggregateDataContainer `json:"results,omitempty"`
}

type FlowAggregationQuery struct {
	AlternateTimeDimension       string                    `json:"alternateTimeDimension,omitempty"`
	Filter                       *FlowAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                      `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                    `json:"granularity,omitempty"`
	GroupBy                      []string                  `json:"groupBy,omitempty"`
	Interval                     string                    `json:"interval,omitempty"`
	Metrics                      []string                  `json:"metrics,omitempty"`
	TimeZone                     string                    `json:"timeZone,omitempty"`
	Views                        []*FlowAggregationView    `json:"views,omitempty"`
}

type FlowAggregationView struct {
	Function string            `json:"function,omitempty"`
	Name     string            `json:"name,omitempty"`
	Range    *AggregationRange `json:"range,omitempty"`
	Target   string            `json:"target,omitempty"`
}

type FlowAsyncAggregateQueryResponse struct {
	Cursor  string                        `json:"cursor,omitempty"`
	Results []*FlowAggregateDataContainer `json:"results,omitempty"`
}

type FlowAsyncAggregationQuery struct {
	AlternateTimeDimension       string                    `json:"alternateTimeDimension,omitempty"`
	Filter                       *FlowAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                      `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                    `json:"granularity,omitempty"`
	GroupBy                      []string                  `json:"groupBy,omitempty"`
	Interval                     string                    `json:"interval,omitempty"`
	Metrics                      []string                  `json:"metrics,omitempty"`
	PageSize                     int                       `json:"pageSize,omitempty"`
	TimeZone                     string                    `json:"timeZone,omitempty"`
	Views                        []*FlowAggregationView    `json:"views,omitempty"`
}

type FlowExecutionAggregateDataContainer struct {
	Data  []*StatisticalResponse `json:"data,omitempty"`
	Group map[string]any         `json:"group,omitempty"`
}

type FlowExecutionAggregateQueryClause struct {
	Predicates []*FlowExecutionAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                                  `json:"type,omitempty"`
}

type FlowExecutionAggregateQueryFilter struct {
	Clauses    []*FlowExecutionAggregateQueryClause    `json:"clauses,omitempty"`
	Predicates []*FlowExecutionAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                                  `json:"type,omitempty"`
}

type FlowExecutionAggregateQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type FlowExecutionAggregateQueryResponse struct {
	Results []*FlowExecutionAggregateDataContainer `json:"results,omitempty"`
}

type FlowExecutionAggregationQuery struct {
	AlternateTimeDimension       string                             `json:"alternateTimeDimension,omitempty"`
	Filter                       *FlowExecutionAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                               `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                             `json:"granularity,omitempty"`
	GroupBy                      []string                           `json:"groupBy,omitempty"`
	Interval                     string                             `json:"interval,omitempty"`
	Metrics                      []string                           `json:"metrics,omitempty"`
	TimeZone                     string                             `json:"timeZone,omitempty"`
	Views                        []*FlowExecutionAggregationView    `json:"views,omitempty"`
}

type FlowExecutionAggregationView struct {
	Function string            `json:"function,omitempty"`
	Name     string            `json:"name,omitempty"`
	Range    *AggregationRange `json:"range,omitempty"`
	Target   string            `json:"target,omitempty"`
}

type FlowExecutionAsyncAggregateQueryResponse struct {
	Cursor  string                                 `json:"cursor,omitempty"`
	Results []*FlowExecutionAggregateDataContainer `json:"results,omitempty"`
}

type FlowExecutionAsyncAggregationQuery struct {
	AlternateTimeDimension       string                             `json:"alternateTimeDimension,omitempty"`
	Filter                       *FlowExecutionAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                               `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                             `json:"granularity,omitempty"`
	GroupBy                      []string                           `json:"groupBy,omitempty"`
	Interval                     string                             `json:"interval,omitempty"`
	Metrics                      []string                           `json:"metrics,omitempty"`
	PageSize                     int                                `json:"pageSize,omitempty"`
	TimeZone                     string                             `json:"timeZone,omitempty"`
	Views                        []*FlowExecutionAggregationView    `json:"views,omitempty"`
}

type FlowObservationDataContainer struct {
	Data  []*ObservationMetricData `json:"data,omitempty"`
	Group map[string]any           `json:"group,omitempty"`
}

type FlowObservationQuery struct {
	DetailMetrics []string                    `json:"detailMetrics,omitempty"`
	Filter        *FlowObservationQueryFilter `json:"filter,omitempty"`
	Metrics       []string                    `json:"metrics,omitempty"`
}

type FlowObservationQueryClause struct {
	Predicates []*FlowObservationQueryPredicate `json:"predicates,omitempty"`
	Type       string                           `json:"type,omitempty"`
}

type FlowObservationQueryFilter struct {
	Clauses    []*FlowObservationQueryClause    `json:"clauses,omitempty"`
	Predicates []*FlowObservationQueryPredicate `json:"predicates,omitempty"`
	Type       string                           `json:"type,omitempty"`
}

type FlowObservationQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type FlowObservationQueryResponse struct {
	Results []*FlowObservationDataContainer `json:"results,omitempty"`
}

type JourneyAggregateDataContainer struct {
	Data  []*StatisticalResponse `json:"data,omitempty"`
	Group map[string]any         `json:"group,omitempty"`
}

type JourneyAggregateQueryClause struct {
	Predicates []*JourneyAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                            `json:"type,omitempty"`
}

type JourneyAggregateQueryFilter struct {
	Clauses    []*JourneyAggregateQueryClause    `json:"clauses,omitempty"`
	Predicates []*JourneyAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                            `json:"type,omitempty"`
}

type JourneyAggregateQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type JourneyAggregateQueryResponse struct {
	Results []*JourneyAggregateDataContainer `json:"results,omitempty"`
}

type JourneyAggregationQuery struct {
	AlternateTimeDimension       string                       `json:"alternateTimeDimension,omitempty"`
	Filter                       *JourneyAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                         `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                       `json:"granularity,omitempty"`
	GroupBy                      []string                     `json:"groupBy,omitempty"`
	Interval                     string                       `json:"interval,omitempty"`
	Metrics                      []string                     `json:"metrics,omitempty"`
	TimeZone                     string                       `json:"timeZone,omitempty"`
	Views                        []*JourneyAggregationView    `json:"views,omitempty"`
}

type JourneyAggregationView struct {
	Function string            `json:"function,omitempty"`
	Name     string            `json:"name,omitempty"`
	Range    *AggregationRange `json:"range,omitempty"`
	Target   string            `json:"target,omitempty"`
}

type JourneyAsyncAggregateQueryResponse struct {
	Cursor  string                           `json:"cursor,omitempty"`
	Results []*JourneyAggregateDataContainer `json:"results,omitempty"`
}

type JourneyAsyncAggregationQuery struct {
	AlternateTimeDimension       string                       `json:"alternateTimeDimension,omitempty"`
	Filter                       *JourneyAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                         `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                       `json:"granularity,omitempty"`
	GroupBy                      []string                     `json:"groupBy,omitempty"`
	Interval                     string                       `json:"interval,omitempty"`
	Metrics                      []string                     `json:"metrics,omitempty"`
	PageSize                     int                          `json:"pageSize,omitempty"`
	TimeZone                     string                       `json:"timeZone,omitempty"`
	Views                        []*JourneyAggregationView    `json:"views,omitempty"`
}

type KnowledgeAggregateDataContainer struct {
	Data  []*StatisticalResponse `json:"data,omitempty"`
	Group map[string]any         `json:"group,omitempty"`
}

type KnowledgeAggregateQueryClause struct {
	Predicates []*KnowledgeAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                              `json:"type,omitempty"`
}

type KnowledgeAggregateQueryFilter struct {
	Clauses    []*KnowledgeAggregateQueryClause    `json:"clauses,omitempty"`
	Predicates []*KnowledgeAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                              `json:"type,omitempty"`
}

type KnowledgeAggregateQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type KnowledgeAggregateQueryResponse struct {
	Results []*KnowledgeAggregateDataContainer `json:"results,omitempty"`
}

type KnowledgeAggregationQuery struct {
	AlternateTimeDimension       string                         `json:"alternateTimeDimension,omitempty"`
	Filter                       *KnowledgeAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                           `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                         `json:"granularity,omitempty"`
	GroupBy                      []string                       `json:"groupBy,omitempty"`
	Interval                     string                         `json:"interval,omitempty"`
	Limit                        int                            `json:"limit,omitempty"`
	Metrics                      []string                       `json:"metrics,omitempty"`
	QueryType                    string                         `json:"queryType,omitempty"`
	SortMetric                   *KnowledgeAggregationSort      `json:"sortMetric,omitempty"`
	TimeZone                     string                         `json:"timeZone,omitempty"`
	Views                        []*KnowledgeAggregationView    `json:"views,omitempty"`
}

type KnowledgeAggregationSort struct {
	Function string `json:"function,omitempty"`
	Name     string `json:"name,omitempty"`
}

type KnowledgeAggregationView struct {
	Function string            `json:"function,omitempty"`
	Name     string            `json:"name,omitempty"`
	Range    *AggregationRange `json:"range,omitempty"`
	Target   string            `json:"target,omitempty"`
}

type KnowledgeAsyncAggregateQueryResponse struct {
	Cursor  string                             `json:"cursor,omitempty"`
	Results []*KnowledgeAggregateDataContainer `json:"results,omitempty"`
}

type KnowledgeAsyncAggregationQuery struct {
	AlternateTimeDimension       string                         `json:"alternateTimeDimension,omitempty"`
	Filter                       *KnowledgeAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                           `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                         `json:"granularity,omitempty"`
	GroupBy                      []string                       `json:"groupBy,omitempty"`
	Interval                     string                         `json:"interval,omitempty"`
	Limit                        int                            `json:"limit,omitempty"`
	Metrics                      []string                       `json:"metrics,omitempty"`
	PageSize                     int                            `json:"pageSize,omitempty"`
	QueryType                    string                         `json:"queryType,omitempty"`
	SortMetric                   *KnowledgeAggregationSort      `json:"sortMetric,omitempty"`
	TimeZone                     string                         `json:"timeZone,omitempty"`
	Views                        []*KnowledgeAggregationView    `json:"views,omitempty"`
}

type KnowledgeSource struct {
	Confidence float64 `json:"confidence,omitempty"`
	SourceName string  `json:"sourceName,omitempty"`
	Text       string  `json:"text,omitempty"`
	Url        string  `json:"url,omitempty"`
}

type KpiAttributionAggregateDataContainer struct {
	Data  []*StatisticalResponse `json:"data,omitempty"`
	Group map[string]any         `json:"group,omitempty"`
}

type KpiAttributionAggregateQueryClause struct {
	Predicates []*KpiAttributionAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                                   `json:"type,omitempty"`
}

type KpiAttributionAggregateQueryFilter struct {
	Clauses    []*KpiAttributionAggregateQueryClause    `json:"clauses,omitempty"`
	Predicates []*KpiAttributionAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                                   `json:"type,omitempty"`
}

type KpiAttributionAggregateQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type KpiAttributionAggregateQueryResponse struct {
	Results []*KpiAttributionAggregateDataContainer `json:"results,omitempty"`
}

type KpiAttributionAggregationQuery struct {
	AlternateTimeDimension       string                              `json:"alternateTimeDimension,omitempty"`
	Filter                       *KpiAttributionAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                                `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                              `json:"granularity,omitempty"`
	GroupBy                      []string                            `json:"groupBy,omitempty"`
	Interval                     string                              `json:"interval,omitempty"`
	Metrics                      []string                            `json:"metrics,omitempty"`
	TimeZone                     string                              `json:"timeZone,omitempty"`
	Views                        []*KpiAttributionAggregationView    `json:"views,omitempty"`
}

type KpiAttributionAggregationView struct {
	Function string            `json:"function,omitempty"`
	Name     string            `json:"name,omitempty"`
	Range    *AggregationRange `json:"range,omitempty"`
	Target   string            `json:"target,omitempty"`
}

type KpiAttributionAsyncAggregateQueryResponse struct {
	Cursor  string                                  `json:"cursor,omitempty"`
	Results []*KpiAttributionAggregateDataContainer `json:"results,omitempty"`
}

type KpiAttributionAsyncAggregationQuery struct {
	AlternateTimeDimension       string                              `json:"alternateTimeDimension,omitempty"`
	Filter                       *KpiAttributionAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                                `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                              `json:"granularity,omitempty"`
	GroupBy                      []string                            `json:"groupBy,omitempty"`
	Interval                     string                              `json:"interval,omitempty"`
	Metrics                      []string                            `json:"metrics,omitempty"`
	PageSize                     int                                 `json:"pageSize,omitempty"`
	TimeZone                     string                              `json:"timeZone,omitempty"`
	Views                        []*KpiAttributionAggregationView    `json:"views,omitempty"`
}

type Limit struct {
	Key       string `json:"key,omitempty"`
	Namespace string `json:"namespace,omitempty"`
	Value     int64  `json:"value,omitempty"`
}

type NumericRange struct {
	Gt  float64 `json:"gt,omitempty"`
	Gte float64 `json:"gte,omitempty"`
	Lt  float64 `json:"lt,omitempty"`
	Lte float64 `json:"lte,omitempty"`
}

type ObservationMetricData struct {
	Metric       string              `json:"metric,omitempty"`
	Observations []*ObservationValue `json:"observations,omitempty"`
	Qualifier    string              `json:"qualifier,omitempty"`
	Stats        *StatisticalSummary `json:"stats,omitempty"`
	Truncated    bool                `json:"truncated,omitempty"`
}

type ObservationValue struct {
	AddressFrom              string                  `json:"addressFrom,omitempty"`
	AddressTo                string                  `json:"addressTo,omitempty"`
	Ani                      string                  `json:"ani,omitempty"`
	ConversationId           string                  `json:"conversationId,omitempty"`
	ConvertedFrom            string                  `json:"convertedFrom,omitempty"`
	ConvertedTo              string                  `json:"convertedTo,omitempty"`
	Direction                string                  `json:"direction,omitempty"`
	Dnis                     string                  `json:"dnis,omitempty"`
	ObservationDate          string                  `json:"observationDate,omitempty"`
	ParticipantName          string                  `json:"participantName,omitempty"`
	RequestedLanguageId      string                  `json:"requestedLanguageId,omitempty"`
	RequestedRoutingSkillIds []string                `json:"requestedRoutingSkillIds,omitempty"`
	RequestedRoutings        []string                `json:"requestedRoutings,omitempty"`
	RoutingPriority          int64                   `json:"routingPriority,omitempty"`
	ScoredAgents             []*AnalyticsScoredAgent `json:"scoredAgents,omitempty"`
	SessionId                string                  `json:"sessionId,omitempty"`
	TeamId                   string                  `json:"teamId,omitempty"`
	UsedRouting              string                  `json:"usedRouting,omitempty"`
	UserId                   string                  `json:"userId,omitempty"`
}

type PagingSpec struct {
	PageNumber int `json:"pageNumber,omitempty"`
	PageSize   int `json:"pageSize,omitempty"`
}

type PresenceDetailQueryClause struct {
	Predicates []*PresenceDetailQueryPredicate `json:"predicates,omitempty"`
	Type       string                          `json:"type,omitempty"`
}

type PresenceDetailQueryFilter struct {
	Clauses    []*PresenceDetailQueryClause    `json:"clauses,omitempty"`
	Predicates []*PresenceDetailQueryPredicate `json:"predicates,omitempty"`
	Type       string                          `json:"type,omitempty"`
}

type PresenceDetailQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type PropertyIndexRequest struct {
	Properties []*AnalyticsProperty `json:"properties,omitempty"`
	SessionId  string               `json:"sessionId,omitempty"`
	TargetDate string               `json:"targetDate,omitempty"`
}

type QueueObservationDataContainer struct {
	Data  []*ObservationMetricData `json:"data,omitempty"`
	Group map[string]any           `json:"group,omitempty"`
}

type QueueObservationQuery struct {
	DetailMetrics []string                     `json:"detailMetrics,omitempty"`
	Filter        *QueueObservationQueryFilter `json:"filter,omitempty"`
	Metrics       []string                     `json:"metrics,omitempty"`
}

type QueueObservationQueryClause struct {
	Predicates []*QueueObservationQueryPredicate `json:"predicates,omitempty"`
	Type       string                            `json:"type,omitempty"`
}

type QueueObservationQueryFilter struct {
	Clauses    []*QueueObservationQueryClause    `json:"clauses,omitempty"`
	Predicates []*QueueObservationQueryPredicate `json:"predicates,omitempty"`
	Type       string                            `json:"type,omitempty"`
}

type QueueObservationQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type QueueObservationQueryResponse struct {
	Results                      []*QueueObservationDataContainer `json:"results,omitempty"`
	SystemToOrganizationMappings map[string]any                   `json:"systemToOrganizationMappings,omitempty"`
}

type RateLimitAggregateDataContainer struct {
	Data  []*StatisticalResponse `json:"data,omitempty"`
	Group map[string]any         `json:"group,omitempty"`
}

type RateLimitAggregateQueryClause struct {
	Predicates []*RateLimitAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                              `json:"type,omitempty"`
}

type RateLimitAggregateQueryFilter struct {
	Clauses    []*RateLimitAggregateQueryClause    `json:"clauses,omitempty"`
	Predicates []*RateLimitAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                              `json:"type,omitempty"`
}

type RateLimitAggregateQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type RateLimitAggregateQueryResponse struct {
	Results []*RateLimitAggregateDataContainer `json:"results,omitempty"`
}

type RateLimitAggregationQuery struct {
	AlternateTimeDimension       string                         `json:"alternateTimeDimension,omitempty"`
	Filter                       *RateLimitAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                           `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                         `json:"granularity,omitempty"`
	GroupBy                      []string                       `json:"groupBy,omitempty"`
	Interval                     string                         `json:"interval,omitempty"`
	Metrics                      []string                       `json:"metrics,omitempty"`
	TimeZone                     string                         `json:"timeZone,omitempty"`
	Views                        []*RateLimitAggregationView    `json:"views,omitempty"`
}

type RateLimitAggregationView struct {
	Function string            `json:"function,omitempty"`
	Name     string            `json:"name,omitempty"`
	Range    *AggregationRange `json:"range,omitempty"`
	Target   string            `json:"target,omitempty"`
}

type ReportingExportJobListing struct {
	Entities    []*ReportingExportJobResponse `json:"entities,omitempty"`
	FirstUri    string                        `json:"firstUri,omitempty"`
	LastUri     string                        `json:"lastUri,omitempty"`
	NextUri     string                        `json:"nextUri,omitempty"`
	PageCount   int                           `json:"pageCount,omitempty"`
	PageNumber  int                           `json:"pageNumber,omitempty"`
	PageSize    int                           `json:"pageSize,omitempty"`
	PreviousUri string                        `json:"previousUri,omitempty"`
	SelfUri     string                        `json:"selfUri,omitempty"`
	Total       int64                         `json:"total,omitempty"`
}

type ReportingExportJobRequest struct {
	ChartColumns                   []*ChartColumn     `json:"chartColumns,omitempty"`
	CsvDelimiter                   string             `json:"csvDelimiter,omitempty"`
	DurationFormat                 string             `json:"durationFormat,omitempty"`
	ExcludeEmptyRows               bool               `json:"excludeEmptyRows,omitempty"`
	ExportFormat                   string             `json:"exportFormat,omitempty"`
	Filter                         *ViewFilter        `json:"filter,omitempty"`
	HasCustomParticipantAttributes bool               `json:"hasCustomParticipantAttributes,omitempty"`
	HasFormatDurations             bool               `json:"hasFormatDurations,omitempty"`
	HasSplitByMedia                bool               `json:"hasSplitByMedia,omitempty"`
	HasSplitFilters                bool               `json:"hasSplitFilters,omitempty"`
	HasSummaryRow                  bool               `json:"hasSummaryRow,omitempty"`
	IncludeDurationFormatInHeader  bool               `json:"includeDurationFormatInHeader,omitempty"`
	Interval                       string             `json:"interval,omitempty"`
	Locale                         string             `json:"locale,omitempty"`
	Name                           string             `json:"name,omitempty"`
	Period                         string             `json:"period,omitempty"`
	Read                           bool               `json:"read,omitempty"`
	RecipientEmails                []string           `json:"recipientEmails,omitempty"`
	SelectedColumns                []*SelectedColumns `json:"selectedColumns,omitempty"`
	TimeZone                       string             `json:"timeZone,omitempty"`
	ViewType                       string             `json:"viewType,omitempty"`
}

type ReportingExportJobResponse struct {
	ChartColumns                   []*ChartColumn     `json:"chartColumns,omitempty"`
	CreatedDateTime                string             `json:"createdDateTime,omitempty"`
	CsvDelimiter                   string             `json:"csvDelimiter,omitempty"`
	DownloadUrl                    string             `json:"downloadUrl,omitempty"`
	DurationFormat                 string             `json:"durationFormat,omitempty"`
	EmailErrorDescription          string             `json:"emailErrorDescription,omitempty"`
	EmailStatuses                  map[string]any     `json:"emailStatuses,omitempty"`
	Enabled                        bool               `json:"enabled,omitempty"`
	ExcludeEmptyRows               bool               `json:"excludeEmptyRows,omitempty"`
	ExportAllowedToRerun           bool               `json:"exportAllowedToRerun,omitempty"`
	ExportErrorMessagesType        string             `json:"exportErrorMessagesType,omitempty"`
	ExportFormat                   string             `json:"exportFormat,omitempty"`
	Filter                         *ViewFilter        `json:"filter,omitempty"`
	HasCustomParticipantAttributes bool               `json:"hasCustomParticipantAttributes,omitempty"`
	HasFormatDurations             bool               `json:"hasFormatDurations,omitempty"`
	HasSplitByMedia                bool               `json:"hasSplitByMedia,omitempty"`
	HasSplitFilters                bool               `json:"hasSplitFilters,omitempty"`
	HasSummaryRow                  bool               `json:"hasSummaryRow,omitempty"`
	Id                             string             `json:"id,omitempty"`
	IncludeDurationFormatInHeader  bool               `json:"includeDurationFormatInHeader,omitempty"`
	Interval                       string             `json:"interval,omitempty"`
	Locale                         string             `json:"locale,omitempty"`
	ModifiedDateTime               string             `json:"modifiedDateTime,omitempty"`
	Name                           string             `json:"name,omitempty"`
	PercentageComplete             float64            `json:"percentageComplete,omitempty"`
	Period                         string             `json:"period,omitempty"`
	Read                           bool               `json:"read,omitempty"`
	RecipientEmails                []string           `json:"recipientEmails,omitempty"`
	RunId                          string             `json:"runId,omitempty"`
	SelectedColumns                []*SelectedColumns `json:"selectedColumns,omitempty"`
	SelfUri                        string             `json:"selfUri,omitempty"`
	Status                         string             `json:"status,omitempty"`
	TimeZone                       string             `json:"timeZone,omitempty"`
	ViewType                       string             `json:"viewType,omitempty"`
}

type ReportingExportMetadataJobListing struct {
	Entities    []*ReportingExportMetadataJobResponse `json:"entities,omitempty"`
	FirstUri    string                                `json:"firstUri,omitempty"`
	LastUri     string                                `json:"lastUri,omitempty"`
	NextUri     string                                `json:"nextUri,omitempty"`
	PageCount   int                                   `json:"pageCount,omitempty"`
	PageNumber  int                                   `json:"pageNumber,omitempty"`
	PageSize    int                                   `json:"pageSize,omitempty"`
	PreviousUri string                                `json:"previousUri,omitempty"`
	SelfUri     string                                `json:"selfUri,omitempty"`
	Total       int64                                 `json:"total,omitempty"`
}

type ReportingExportMetadataJobResponse struct {
	AvailableColumnIds []string       `json:"availableColumnIds,omitempty"`
	DateLimitations    string         `json:"dateLimitations,omitempty"`
	DependentColumnIds map[string]any `json:"dependentColumnIds,omitempty"`
	Id                 string         `json:"id,omitempty"`
	Name               string         `json:"name,omitempty"`
	RequiredColumnIds  []string       `json:"requiredColumnIds,omitempty"`
	RequiredFilters    []string       `json:"requiredFilters,omitempty"`
	SelfUri            string         `json:"selfUri,omitempty"`
	SupportedFilters   []string       `json:"supportedFilters,omitempty"`
	ViewType           string         `json:"viewType,omitempty"`
}

type ReportingTurn struct {
	AskAction               *ReportingTurnAction                   `json:"askAction,omitempty"`
	AskActionResult         string                                 `json:"askActionResult,omitempty"`
	BotFlowInvocationEvents []*ReportingTurnBotFlowInvocationEvent `json:"botFlowInvocationEvents,omitempty"`
	BotPrompts              []string                               `json:"botPrompts,omitempty"`
	Conversation            *AddressableEntityRef                  `json:"conversation,omitempty"`
	DateCompleted           string                                 `json:"dateCompleted,omitempty"`
	DateCreated             string                                 `json:"dateCreated,omitempty"`
	DateInputStarted        string                                 `json:"dateInputStarted,omitempty"`
	ExecutionFrameId        string                                 `json:"executionFrameId,omitempty"`
	GuardrailEvents         []*ReportingTurnGuardrailEvent         `json:"guardrailEvents,omitempty"`
	Intent                  *ReportingTurnIntent                   `json:"intent,omitempty"`
	Knowledge               *ReportingTurnKnowledge                `json:"knowledge,omitempty"`
	KnowledgeBaseEvents     *ReportingTurnKnowledgeEvents          `json:"knowledgeBaseEvents,omitempty"`
	SessionEndDetails       *SessionEndDetails                     `json:"sessionEndDetails,omitempty"`
	SessionId               string                                 `json:"sessionId,omitempty"`
	ToolCalls               []*ReportingTurnToolCall               `json:"toolCalls,omitempty"`
	UserInput               string                                 `json:"userInput,omitempty"`
}

type ReportingTurnAction struct {
	ActionId     string `json:"actionId,omitempty"`
	ActionName   string `json:"actionName,omitempty"`
	ActionNumber int    `json:"actionNumber,omitempty"`
	ActionType   string `json:"actionType,omitempty"`
}

type ReportingTurnBotFlowInvocationEvent struct {
	Action *ReportingTurnAction `json:"action,omitempty"`
	Flow   *ReportingTurnFlow   `json:"flow,omitempty"`
	Type   string               `json:"type,omitempty"`
}

type ReportingTurnFlow struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	Type    string `json:"type,omitempty"`
}

type ReportingTurnGuardrailEvent struct {
	Instruction         string `json:"instruction,omitempty"`
	Type                string `json:"type,omitempty"`
	ViolationsThreshold int    `json:"violationsThreshold,omitempty"`
	ViolationsTriggered int    `json:"violationsTriggered,omitempty"`
}

type ReportingTurnIntent struct {
	Confidence float64                    `json:"confidence,omitempty"`
	Id         string                     `json:"id,omitempty"`
	Name       string                     `json:"name,omitempty"`
	Slots      []*ReportingTurnIntentSlot `json:"slots,omitempty"`
}

type ReportingTurnIntentSlot struct {
	Confidence float64 `json:"confidence,omitempty"`
	Name       string  `json:"name,omitempty"`
	Type       string  `json:"type,omitempty"`
	Value      string  `json:"value,omitempty"`
}

type ReportingTurnKnowledge struct {
	Feedback        *ReportingTurnKnowledgeFeedback `json:"feedback,omitempty"`
	KnowledgeBaseId string                          `json:"knowledgeBaseId,omitempty"`
	Search          *ReportingTurnKnowledgeSearch   `json:"search,omitempty"`
}

type ReportingTurnKnowledgeDocument struct {
	Answer     string  `json:"answer,omitempty"`
	Confidence float64 `json:"confidence,omitempty"`
	Id         string  `json:"id,omitempty"`
	Question   string  `json:"question,omitempty"`
}

type ReportingTurnKnowledgeEvents struct {
	Feedback []*ReportingTurnKnowledgeFeedbackEvent `json:"feedback,omitempty"`
	Search   []*ReportingTurnKnowledgeSearchEvent   `json:"search,omitempty"`
}

type ReportingTurnKnowledgeFeedback struct {
	Documents []*ReportingTurnKnowledgeDocument `json:"documents,omitempty"`
	Rating    int                               `json:"rating,omitempty"`
	SearchId  string                            `json:"searchId,omitempty"`
}

type ReportingTurnKnowledgeFeedbackEvent struct {
	DocumentVariationId string                            `json:"documentVariationId,omitempty"`
	DocumentVersionId   string                            `json:"documentVersionId,omitempty"`
	Documents           []*ReportingTurnKnowledgeDocument `json:"documents,omitempty"`
	FeedbackRating      int                               `json:"feedbackRating,omitempty"`
	KnowledgeBaseId     string                            `json:"knowledgeBaseId,omitempty"`
	SearchId            string                            `json:"searchId,omitempty"`
}

type ReportingTurnKnowledgeMetadata struct {
	AnswerGenerationStatus string             `json:"answerGenerationStatus,omitempty"`
	FailureReason          string             `json:"failureReason,omitempty"`
	GeneratedAnswer        string             `json:"generatedAnswer,omitempty"`
	KnowledgeId            string             `json:"knowledgeId,omitempty"`
	KnowledgeName          string             `json:"knowledgeName,omitempty"`
	Query                  string             `json:"query,omitempty"`
	RetrievalStatus        string             `json:"retrievalStatus,omitempty"`
	RetrievedSources       []*KnowledgeSource `json:"retrievedSources,omitempty"`
	SearchId               string             `json:"searchId,omitempty"`
	TopConfidence          float64            `json:"topConfidence,omitempty"`
}

type ReportingTurnKnowledgeSearch struct {
	Documents []*ReportingTurnKnowledgeDocument `json:"documents,omitempty"`
	Query     string                            `json:"query,omitempty"`
	SearchId  string                            `json:"searchId,omitempty"`
}

type ReportingTurnKnowledgeSearchEvent struct {
	AnswerDocumentId string                            `json:"answerDocumentId,omitempty"`
	Documents        []*ReportingTurnKnowledgeDocument `json:"documents,omitempty"`
	KnowledgeBaseId  string                            `json:"knowledgeBaseId,omitempty"`
	SearchId         string                            `json:"searchId,omitempty"`
	SearchQuery      string                            `json:"searchQuery,omitempty"`
}

type ReportingTurnToolCall struct {
	DateInvoked       string                          `json:"dateInvoked,omitempty"`
	ErrorText         string                          `json:"errorText,omitempty"`
	KnowledgeMetadata *ReportingTurnKnowledgeMetadata `json:"knowledgeMetadata,omitempty"`
	LatencyMs         int                             `json:"latencyMs,omitempty"`
	Origin            string                          `json:"origin,omitempty"`
	Status            string                          `json:"status,omitempty"`
	TargetId          string                          `json:"targetId,omitempty"`
	ToolId            string                          `json:"toolId,omitempty"`
	ToolName          string                          `json:"toolName,omitempty"`
	ToolType          string                          `json:"toolType,omitempty"`
}

type ReportingTurnsResponse struct {
	Entities    []*ReportingTurn `json:"entities,omitempty"`
	NextUri     string           `json:"nextUri,omitempty"`
	PreviousUri string           `json:"previousUri,omitempty"`
	SelfUri     string           `json:"selfUri,omitempty"`
}

type ResolutionAggregateDataContainer struct {
	Data  []*StatisticalResponse `json:"data,omitempty"`
	Group map[string]any         `json:"group,omitempty"`
}

type ResolutionAggregateQueryClause struct {
	Predicates []*ResolutionAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                               `json:"type,omitempty"`
}

type ResolutionAggregateQueryFilter struct {
	Clauses    []*ResolutionAggregateQueryClause    `json:"clauses,omitempty"`
	Predicates []*ResolutionAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                               `json:"type,omitempty"`
}

type ResolutionAggregateQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type ResolutionAggregateQueryResponse struct {
	Results []*ResolutionAggregateDataContainer `json:"results,omitempty"`
}

type ResolutionAggregationQuery struct {
	AlternateTimeDimension       string                          `json:"alternateTimeDimension,omitempty"`
	Filter                       *ResolutionAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                            `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                          `json:"granularity,omitempty"`
	GroupBy                      []string                        `json:"groupBy,omitempty"`
	Interval                     string                          `json:"interval,omitempty"`
	Metrics                      []string                        `json:"metrics,omitempty"`
	TimeZone                     string                          `json:"timeZone,omitempty"`
	Views                        []*ResolutionAggregationView    `json:"views,omitempty"`
}

type ResolutionAggregationView struct {
	Function string            `json:"function,omitempty"`
	Name     string            `json:"name,omitempty"`
	Range    *AggregationRange `json:"range,omitempty"`
	Target   string            `json:"target,omitempty"`
}

type ResolutionAsyncAggregateQueryResponse struct {
	Cursor  string                              `json:"cursor,omitempty"`
	Results []*ResolutionAggregateDataContainer `json:"results,omitempty"`
}

type ResolutionAsyncAggregationQuery struct {
	AlternateTimeDimension       string                          `json:"alternateTimeDimension,omitempty"`
	Filter                       *ResolutionAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                            `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                          `json:"granularity,omitempty"`
	GroupBy                      []string                        `json:"groupBy,omitempty"`
	Interval                     string                          `json:"interval,omitempty"`
	Metrics                      []string                        `json:"metrics,omitempty"`
	PageSize                     int                             `json:"pageSize,omitempty"`
	TimeZone                     string                          `json:"timeZone,omitempty"`
	Views                        []*ResolutionAggregationView    `json:"views,omitempty"`
}

type ResolutionDetailQueryClause struct {
	Predicates []*ResolutionDetailQueryPredicate `json:"predicates,omitempty"`
	Type       string                            `json:"type,omitempty"`
}

type ResolutionDetailQueryFilter struct {
	Clauses    []*ResolutionDetailQueryClause    `json:"clauses,omitempty"`
	Predicates []*ResolutionDetailQueryPredicate `json:"predicates,omitempty"`
	Type       string                            `json:"type,omitempty"`
}

type ResolutionDetailQueryPredicate struct {
	Metric   string        `json:"metric,omitempty"`
	Operator string        `json:"operator,omitempty"`
	Range    *NumericRange `json:"range,omitempty"`
	Type     string        `json:"type,omitempty"`
	Value    string        `json:"value,omitempty"`
}

type RoutingActivityData struct {
	Data      []*RoutingActivityMetricValue `json:"data,omitempty"`
	Entities  []*RoutingActivityEntityData  `json:"entities,omitempty"`
	Group     map[string]any                `json:"group,omitempty"`
	Truncated bool                          `json:"truncated,omitempty"`
}

type RoutingActivityEntityData struct {
	ActivityDate           string `json:"activityDate,omitempty"`
	OrganizationPresenceId string `json:"organizationPresenceId,omitempty"`
	PresenceDate           string `json:"presenceDate,omitempty"`
	QueueId                string `json:"queueId,omitempty"`
	QueueMembershipStatus  string `json:"queueMembershipStatus,omitempty"`
	RoutingStatus          string `json:"routingStatus,omitempty"`
	RoutingStatusDate      string `json:"routingStatusDate,omitempty"`
	SystemPresence         string `json:"systemPresence,omitempty"`
	TeamId                 string `json:"teamId,omitempty"`
	UserId                 string `json:"userId,omitempty"`
}

type RoutingActivityMetricValue struct {
	Count              int      `json:"count,omitempty"`
	EntityIds          []string `json:"entityIds,omitempty"`
	Metric             string   `json:"metric,omitempty"`
	Qualifier          string   `json:"qualifier,omitempty"`
	SecondaryQualifier string   `json:"secondaryQualifier,omitempty"`
}

type RoutingActivityQuery struct {
	Filter  *RoutingActivityQueryFilter   `json:"filter,omitempty"`
	GroupBy []string                      `json:"groupBy,omitempty"`
	Metrics []*RoutingActivityQueryMetric `json:"metrics,omitempty"`
	Order   string                        `json:"order,omitempty"`
}

type RoutingActivityQueryClause struct {
	Predicates []*RoutingActivityQueryPredicate `json:"predicates,omitempty"`
	Type       string                           `json:"type,omitempty"`
}

type RoutingActivityQueryFilter struct {
	Clauses    []*RoutingActivityQueryClause    `json:"clauses,omitempty"`
	Predicates []*RoutingActivityQueryPredicate `json:"predicates,omitempty"`
	Type       string                           `json:"type,omitempty"`
}

type RoutingActivityQueryMetric struct {
	Details bool   `json:"details,omitempty"`
	Metric  string `json:"metric,omitempty"`
}

type RoutingActivityQueryPredicate struct {
	Dimension string `json:"dimension,omitempty"`
	Operator  string `json:"operator,omitempty"`
	Type      string `json:"type,omitempty"`
	Value     string `json:"value,omitempty"`
}

type RoutingActivityResponse struct {
	EntityIdDimension string                 `json:"entityIdDimension,omitempty"`
	Results           []*RoutingActivityData `json:"results,omitempty"`
}

type RoutingStatusDetailQueryClause struct {
	Predicates []*RoutingStatusDetailQueryPredicate `json:"predicates,omitempty"`
	Type       string                               `json:"type,omitempty"`
}

type RoutingStatusDetailQueryFilter struct {
	Clauses    []*RoutingStatusDetailQueryClause    `json:"clauses,omitempty"`
	Predicates []*RoutingStatusDetailQueryPredicate `json:"predicates,omitempty"`
	Type       string                               `json:"type,omitempty"`
}

type RoutingStatusDetailQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type SegmentDetailQueryClause struct {
	Predicates []*SegmentDetailQueryPredicate `json:"predicates,omitempty"`
	Type       string                         `json:"type,omitempty"`
}

type SegmentDetailQueryFilter struct {
	Clauses    []*SegmentDetailQueryClause    `json:"clauses,omitempty"`
	Predicates []*SegmentDetailQueryPredicate `json:"predicates,omitempty"`
	Type       string                         `json:"type,omitempty"`
}

type SegmentDetailQueryPredicate struct {
	Dimension    string        `json:"dimension,omitempty"`
	Metric       string        `json:"metric,omitempty"`
	Operator     string        `json:"operator,omitempty"`
	Property     string        `json:"property,omitempty"`
	PropertyType string        `json:"propertyType,omitempty"`
	Range        *NumericRange `json:"range,omitempty"`
	Type         string        `json:"type,omitempty"`
	Value        string        `json:"value,omitempty"`
}

type SelectedColumns struct {
	ColumnName  string `json:"columnName,omitempty"`
	ColumnOrder int    `json:"columnOrder,omitempty"`
}

type SessionEndDetails struct {
	Reason string `json:"reason,omitempty"`
	Type   string `json:"type,omitempty"`
}

type SessionsResponse struct {
	Entities    []*BotFlowSession `json:"entities,omitempty"`
	NextUri     string            `json:"nextUri,omitempty"`
	PreviousUri string            `json:"previousUri,omitempty"`
	SelfUri     string            `json:"selfUri,omitempty"`
}

type SocialKeyword struct {
	Excludes []string `json:"excludes,omitempty"`
	Includes []string `json:"includes,omitempty"`
}

type SocialNumericRange struct {
	Eq  float64 `json:"eq,omitempty"`
	Gt  float64 `json:"gt,omitempty"`
	Gte float64 `json:"gte,omitempty"`
	Lt  float64 `json:"lt,omitempty"`
	Lte float64 `json:"lte,omitempty"`
}

type StatisticalResponse struct {
	Interval string                 `json:"interval,omitempty"`
	Metrics  []*AggregateMetricData `json:"metrics,omitempty"`
	Views    []*AggregateViewData   `json:"views,omitempty"`
}

type StatisticalSummary struct {
	CalculatedMetricValue int64   `json:"calculatedMetricValue,omitempty"`
	Count                 int64   `json:"count,omitempty"`
	CountNegative         int64   `json:"countNegative,omitempty"`
	CountPositive         int64   `json:"countPositive,omitempty"`
	Current               float64 `json:"current,omitempty"`
	Denominator           float64 `json:"denominator,omitempty"`
	Max                   float64 `json:"max,omitempty"`
	Min                   float64 `json:"min,omitempty"`
	Numerator             float64 `json:"numerator,omitempty"`
	P95                   int64   `json:"p95,omitempty"`
	P99                   int64   `json:"p99,omitempty"`
	Ratio                 float64 `json:"ratio,omitempty"`
	Sum                   float64 `json:"sum,omitempty"`
	Target                float64 `json:"target,omitempty"`
}

type SummaryAggregateDataContainer struct {
	Data  []*StatisticalResponse `json:"data,omitempty"`
	Group map[string]any         `json:"group,omitempty"`
}

type SummaryAggregateQueryClause struct {
	Predicates []*SummaryAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                            `json:"type,omitempty"`
}

type SummaryAggregateQueryFilter struct {
	Clauses    []*SummaryAggregateQueryClause    `json:"clauses,omitempty"`
	Predicates []*SummaryAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                            `json:"type,omitempty"`
}

type SummaryAggregateQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type SummaryAggregateQueryResponse struct {
	Results []*SummaryAggregateDataContainer `json:"results,omitempty"`
}

type SummaryAggregationQuery struct {
	AlternateTimeDimension       string                       `json:"alternateTimeDimension,omitempty"`
	Filter                       *SummaryAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                         `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                       `json:"granularity,omitempty"`
	GroupBy                      []string                     `json:"groupBy,omitempty"`
	Interval                     string                       `json:"interval,omitempty"`
	Limit                        int                          `json:"limit,omitempty"`
	Metrics                      []string                     `json:"metrics,omitempty"`
	QueryType                    string                       `json:"queryType,omitempty"`
	SortMetric                   *SummaryAggregationSort      `json:"sortMetric,omitempty"`
	TimeZone                     string                       `json:"timeZone,omitempty"`
	Views                        []*SummaryAggregationView    `json:"views,omitempty"`
}

type SummaryAggregationSort struct {
	Function string `json:"function,omitempty"`
	Name     string `json:"name,omitempty"`
}

type SummaryAggregationView struct {
	Function string            `json:"function,omitempty"`
	Name     string            `json:"name,omitempty"`
	Range    *AggregationRange `json:"range,omitempty"`
	Target   string            `json:"target,omitempty"`
}

type SummaryAsyncAggregateQueryResponse struct {
	Cursor  string                           `json:"cursor,omitempty"`
	Results []*SummaryAggregateDataContainer `json:"results,omitempty"`
}

type SummaryAsyncAggregationQuery struct {
	AlternateTimeDimension       string                       `json:"alternateTimeDimension,omitempty"`
	Filter                       *SummaryAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                         `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                       `json:"granularity,omitempty"`
	GroupBy                      []string                     `json:"groupBy,omitempty"`
	Interval                     string                       `json:"interval,omitempty"`
	Limit                        int                          `json:"limit,omitempty"`
	Metrics                      []string                     `json:"metrics,omitempty"`
	PageSize                     int                          `json:"pageSize,omitempty"`
	QueryType                    string                       `json:"queryType,omitempty"`
	SortMetric                   *SummaryAggregationSort      `json:"sortMetric,omitempty"`
	TimeZone                     string                       `json:"timeZone,omitempty"`
	Views                        []*SummaryAggregationView    `json:"views,omitempty"`
}

type SurveyAggregateDataContainer struct {
	Data  []*StatisticalResponse `json:"data,omitempty"`
	Group map[string]any         `json:"group,omitempty"`
}

type SurveyAggregateQueryClause struct {
	Predicates []*SurveyAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                           `json:"type,omitempty"`
}

type SurveyAggregateQueryFilter struct {
	Clauses    []*SurveyAggregateQueryClause    `json:"clauses,omitempty"`
	Predicates []*SurveyAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                           `json:"type,omitempty"`
}

type SurveyAggregateQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type SurveyAggregateQueryResponse struct {
	Results []*SurveyAggregateDataContainer `json:"results,omitempty"`
}

type SurveyAggregationQuery struct {
	AlternateTimeDimension       string                      `json:"alternateTimeDimension,omitempty"`
	Filter                       *SurveyAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                        `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                      `json:"granularity,omitempty"`
	GroupBy                      []string                    `json:"groupBy,omitempty"`
	Interval                     string                      `json:"interval,omitempty"`
	Metrics                      []string                    `json:"metrics,omitempty"`
	TimeZone                     string                      `json:"timeZone,omitempty"`
	Views                        []*SurveyAggregationView    `json:"views,omitempty"`
}

type SurveyAggregationView struct {
	Function string            `json:"function,omitempty"`
	Name     string            `json:"name,omitempty"`
	Range    *AggregationRange `json:"range,omitempty"`
	Target   string            `json:"target,omitempty"`
}

type SurveyAsyncAggregateQueryResponse struct {
	Cursor  string                          `json:"cursor,omitempty"`
	Results []*SurveyAggregateDataContainer `json:"results,omitempty"`
}

type SurveyAsyncAggregationQuery struct {
	AlternateTimeDimension       string                      `json:"alternateTimeDimension,omitempty"`
	Filter                       *SurveyAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                        `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                      `json:"granularity,omitempty"`
	GroupBy                      []string                    `json:"groupBy,omitempty"`
	Interval                     string                      `json:"interval,omitempty"`
	Metrics                      []string                    `json:"metrics,omitempty"`
	PageSize                     int                         `json:"pageSize,omitempty"`
	TimeZone                     string                      `json:"timeZone,omitempty"`
	Views                        []*SurveyAggregationView    `json:"views,omitempty"`
}

type SurveyDetailQueryClause struct {
	Predicates []*SurveyDetailQueryPredicate `json:"predicates,omitempty"`
	Type       string                        `json:"type,omitempty"`
}

type SurveyDetailQueryFilter struct {
	Clauses    []*SurveyDetailQueryClause    `json:"clauses,omitempty"`
	Predicates []*SurveyDetailQueryPredicate `json:"predicates,omitempty"`
	Type       string                        `json:"type,omitempty"`
}

type SurveyDetailQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Metric    string        `json:"metric,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type TaskManagementAggregateDataContainer struct {
	Data  []*StatisticalResponse `json:"data,omitempty"`
	Group map[string]any         `json:"group,omitempty"`
}

type TaskManagementAggregateQueryClause struct {
	Predicates []*TaskManagementAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                                   `json:"type,omitempty"`
}

type TaskManagementAggregateQueryFilter struct {
	Clauses    []*TaskManagementAggregateQueryClause    `json:"clauses,omitempty"`
	Predicates []*TaskManagementAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                                   `json:"type,omitempty"`
}

type TaskManagementAggregateQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type TaskManagementAggregateQueryResponse struct {
	Results []*TaskManagementAggregateDataContainer `json:"results,omitempty"`
}

type TaskManagementAggregationQuery struct {
	AlternateTimeDimension       string                              `json:"alternateTimeDimension,omitempty"`
	Filter                       *TaskManagementAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                                `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                              `json:"granularity,omitempty"`
	GroupBy                      []string                            `json:"groupBy,omitempty"`
	Interval                     string                              `json:"interval,omitempty"`
	Metrics                      []string                            `json:"metrics,omitempty"`
	TimeZone                     string                              `json:"timeZone,omitempty"`
	Views                        []*TaskManagementAggregationView    `json:"views,omitempty"`
}

type TaskManagementAggregationView struct {
	Function string            `json:"function,omitempty"`
	Name     string            `json:"name,omitempty"`
	Range    *AggregationRange `json:"range,omitempty"`
	Target   string            `json:"target,omitempty"`
}

type TaskManagementAsyncAggregateQueryResponse struct {
	Cursor  string                                  `json:"cursor,omitempty"`
	Results []*TaskManagementAggregateDataContainer `json:"results,omitempty"`
}

type TaskManagementAsyncAggregationQuery struct {
	AlternateTimeDimension       string                              `json:"alternateTimeDimension,omitempty"`
	Filter                       *TaskManagementAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                                `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                              `json:"granularity,omitempty"`
	GroupBy                      []string                            `json:"groupBy,omitempty"`
	Interval                     string                              `json:"interval,omitempty"`
	Metrics                      []string                            `json:"metrics,omitempty"`
	PageSize                     int                                 `json:"pageSize,omitempty"`
	TimeZone                     string                              `json:"timeZone,omitempty"`
	Views                        []*TaskManagementAggregationView    `json:"views,omitempty"`
}

type TaskManagementObservationDataContainer struct {
	Metric    string                                `json:"metric,omitempty"`
	Qualifier string                                `json:"qualifier,omitempty"`
	Stats     *TaskManagementObservationMetricStats `json:"stats,omitempty"`
}

type TaskManagementObservationDetailContainer struct {
	AssigneeDetails []*UserReferenceWithName `json:"assigneeDetails,omitempty"`
	TypeDetails     []*WorktypeReference     `json:"typeDetails,omitempty"`
}

type TaskManagementObservationGroupResult struct {
	AssigneeId     string `json:"assigneeId,omitempty"`
	QueueId        string `json:"queueId,omitempty"`
	StatusCategory string `json:"statusCategory,omitempty"`
	TypeId         string `json:"typeId,omitempty"`
}

type TaskManagementObservationMetricStats struct {
	Count int   `json:"count,omitempty"`
	Max   int64 `json:"max,omitempty"`
}

type TaskManagementObservationPredicate struct {
	Dimension string `json:"dimension,omitempty"`
	Value     string `json:"value,omitempty"`
}

type TaskManagementObservationQuery struct {
	Expands []string                              `json:"expands,omitempty"`
	Filter  *TaskManagementObservationQueryFilter `json:"filter,omitempty"`
	GroupBy []string                              `json:"groupBy,omitempty"`
	Metrics []*TaskManagementQueryMetric          `json:"metrics,omitempty"`
}

type TaskManagementObservationQueryFilter struct {
	Predicates []*TaskManagementObservationPredicate `json:"predicates,omitempty"`
}

type TaskManagementObservationQueryResponse struct {
	Cursors *Cursors                                  `json:"cursors,omitempty"`
	Details *TaskManagementObservationDetailContainer `json:"details,omitempty"`
	NextUri string                                    `json:"nextUri,omitempty"`
	Results []*TaskManagementObservationResult        `json:"results,omitempty"`
}

type TaskManagementObservationResult struct {
	Data  []*TaskManagementObservationDataContainer `json:"data,omitempty"`
	Group *TaskManagementObservationGroupResult     `json:"group,omitempty"`
}

type TaskManagementQueryMetric struct {
	Name      string `json:"name,omitempty"`
	Qualifier string `json:"qualifier,omitempty"`
}

type TeamActivityData struct {
	Data      []*TeamActivityMetricValue `json:"data,omitempty"`
	Entities  []*TeamActivityEntityData  `json:"entities,omitempty"`
	Group     map[string]any             `json:"group,omitempty"`
	Truncated bool                       `json:"truncated,omitempty"`
}

type TeamActivityEntityData struct {
	ActivityDate           string `json:"activityDate,omitempty"`
	OrganizationPresenceId string `json:"organizationPresenceId,omitempty"`
	PresenceDate           string `json:"presenceDate,omitempty"`
	QueueId                string `json:"queueId,omitempty"`
	QueueMembershipStatus  string `json:"queueMembershipStatus,omitempty"`
	RoutingStatus          string `json:"routingStatus,omitempty"`
	RoutingStatusDate      string `json:"routingStatusDate,omitempty"`
	SystemPresence         string `json:"systemPresence,omitempty"`
	TeamId                 string `json:"teamId,omitempty"`
	UserId                 string `json:"userId,omitempty"`
}

type TeamActivityMetricValue struct {
	Count              int      `json:"count,omitempty"`
	EntityIds          []string `json:"entityIds,omitempty"`
	Metric             string   `json:"metric,omitempty"`
	Qualifier          string   `json:"qualifier,omitempty"`
	SecondaryQualifier string   `json:"secondaryQualifier,omitempty"`
}

type TeamActivityQuery struct {
	Filter  *TeamActivityQueryFilter   `json:"filter,omitempty"`
	GroupBy []string                   `json:"groupBy,omitempty"`
	Metrics []*TeamActivityQueryMetric `json:"metrics,omitempty"`
	Order   string                     `json:"order,omitempty"`
}

type TeamActivityQueryClause struct {
	Predicates []*TeamActivityQueryPredicate `json:"predicates,omitempty"`
	Type       string                        `json:"type,omitempty"`
}

type TeamActivityQueryFilter struct {
	Clauses    []*TeamActivityQueryClause    `json:"clauses,omitempty"`
	Predicates []*TeamActivityQueryPredicate `json:"predicates,omitempty"`
	Type       string                        `json:"type,omitempty"`
}

type TeamActivityQueryMetric struct {
	Details bool   `json:"details,omitempty"`
	Metric  string `json:"metric,omitempty"`
}

type TeamActivityQueryPredicate struct {
	Dimension string `json:"dimension,omitempty"`
	Operator  string `json:"operator,omitempty"`
	Type      string `json:"type,omitempty"`
	Value     string `json:"value,omitempty"`
}

type TeamActivityResponse struct {
	EntityIdDimension string              `json:"entityIdDimension,omitempty"`
	Results           []*TeamActivityData `json:"results,omitempty"`
}

type TextBotUserAgent struct {
	Name string `json:"name,omitempty"`
}

type TranscriptAggregateDataContainer struct {
	Data  []*StatisticalResponse `json:"data,omitempty"`
	Group map[string]any         `json:"group,omitempty"`
}

type TranscriptAggregateQueryClause struct {
	Predicates []*TranscriptAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                               `json:"type,omitempty"`
}

type TranscriptAggregateQueryFilter struct {
	Clauses    []*TranscriptAggregateQueryClause    `json:"clauses,omitempty"`
	Predicates []*TranscriptAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                               `json:"type,omitempty"`
}

type TranscriptAggregateQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type TranscriptAggregateQueryResponse struct {
	Results []*TranscriptAggregateDataContainer `json:"results,omitempty"`
}

type TranscriptAggregationQuery struct {
	AlternateTimeDimension       string                          `json:"alternateTimeDimension,omitempty"`
	Filter                       *TranscriptAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                            `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                          `json:"granularity,omitempty"`
	GroupBy                      []string                        `json:"groupBy,omitempty"`
	Interval                     string                          `json:"interval,omitempty"`
	Limit                        int                             `json:"limit,omitempty"`
	Metrics                      []string                        `json:"metrics,omitempty"`
	QueryType                    string                          `json:"queryType,omitempty"`
	SortMetric                   *TranscriptAggregationSort      `json:"sortMetric,omitempty"`
	TimeZone                     string                          `json:"timeZone,omitempty"`
	Views                        []*TranscriptAggregationView    `json:"views,omitempty"`
}

type TranscriptAggregationSort struct {
	Function string `json:"function,omitempty"`
	Name     string `json:"name,omitempty"`
}

type TranscriptAggregationView struct {
	Function string            `json:"function,omitempty"`
	Name     string            `json:"name,omitempty"`
	Range    *AggregationRange `json:"range,omitempty"`
	Target   string            `json:"target,omitempty"`
}

type TranscriptAsyncAggregateQueryResponse struct {
	Cursor  string                              `json:"cursor,omitempty"`
	Results []*TranscriptAggregateDataContainer `json:"results,omitempty"`
}

type TranscriptAsyncAggregationQuery struct {
	AlternateTimeDimension       string                          `json:"alternateTimeDimension,omitempty"`
	Filter                       *TranscriptAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                            `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                          `json:"granularity,omitempty"`
	GroupBy                      []string                        `json:"groupBy,omitempty"`
	Interval                     string                          `json:"interval,omitempty"`
	Limit                        int                             `json:"limit,omitempty"`
	Metrics                      []string                        `json:"metrics,omitempty"`
	PageSize                     int                             `json:"pageSize,omitempty"`
	QueryType                    string                          `json:"queryType,omitempty"`
	SortMetric                   *TranscriptAggregationSort      `json:"sortMetric,omitempty"`
	TimeZone                     string                          `json:"timeZone,omitempty"`
	Views                        []*TranscriptAggregationView    `json:"views,omitempty"`
}

type TranscriptTopics struct {
	Excludes []string `json:"excludes,omitempty"`
	Includes []string `json:"includes,omitempty"`
}

type Transcripts struct {
	Contains       []string `json:"contains,omitempty"`
	DoesNotContain []string `json:"doesNotContain,omitempty"`
	ExactMatch     []string `json:"exactMatch,omitempty"`
	NotSimilarTo   []string `json:"notSimilarTo,omitempty"`
}

type UpdateAnalyticsDataRetentionRequest struct {
	RetentionDays int `json:"retentionDays,omitempty"`
}

type UserActivityData struct {
	Data      []*UserActivityMetricValue `json:"data,omitempty"`
	Entities  []*UserActivityEntityData  `json:"entities,omitempty"`
	Group     map[string]any             `json:"group,omitempty"`
	Truncated bool                       `json:"truncated,omitempty"`
}

type UserActivityEntityData struct {
	ActivityDate           string `json:"activityDate,omitempty"`
	OrganizationPresenceId string `json:"organizationPresenceId,omitempty"`
	PresenceDate           string `json:"presenceDate,omitempty"`
	QueueId                string `json:"queueId,omitempty"`
	QueueMembershipStatus  string `json:"queueMembershipStatus,omitempty"`
	RoutingStatus          string `json:"routingStatus,omitempty"`
	RoutingStatusDate      string `json:"routingStatusDate,omitempty"`
	SystemPresence         string `json:"systemPresence,omitempty"`
	TeamId                 string `json:"teamId,omitempty"`
	UserId                 string `json:"userId,omitempty"`
}

type UserActivityMetricValue struct {
	Count     int      `json:"count,omitempty"`
	EntityIds []string `json:"entityIds,omitempty"`
	Metric    string   `json:"metric,omitempty"`
	Qualifier string   `json:"qualifier,omitempty"`
}

type UserActivityQuery struct {
	Filter  *UserActivityQueryFilter   `json:"filter,omitempty"`
	GroupBy []string                   `json:"groupBy,omitempty"`
	Metrics []*UserActivityQueryMetric `json:"metrics,omitempty"`
	Order   string                     `json:"order,omitempty"`
}

type UserActivityQueryClause struct {
	Predicates []*UserActivityQueryPredicate `json:"predicates,omitempty"`
	Type       string                        `json:"type,omitempty"`
}

type UserActivityQueryFilter struct {
	Clauses    []*UserActivityQueryClause    `json:"clauses,omitempty"`
	Predicates []*UserActivityQueryPredicate `json:"predicates,omitempty"`
	Type       string                        `json:"type,omitempty"`
}

type UserActivityQueryMetric struct {
	Details bool   `json:"details,omitempty"`
	Metric  string `json:"metric,omitempty"`
}

type UserActivityQueryPredicate struct {
	Dimension string `json:"dimension,omitempty"`
	Operator  string `json:"operator,omitempty"`
	Type      string `json:"type,omitempty"`
	Value     string `json:"value,omitempty"`
}

type UserActivityResponse struct {
	EntityIdDimension string              `json:"entityIdDimension,omitempty"`
	Results           []*UserActivityData `json:"results,omitempty"`
}

type UserAggregateDataContainer struct {
	Data  []*StatisticalResponse `json:"data,omitempty"`
	Group map[string]any         `json:"group,omitempty"`
}

type UserAggregateQueryClause struct {
	Predicates []*UserAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                         `json:"type,omitempty"`
}

type UserAggregateQueryFilter struct {
	Clauses    []*UserAggregateQueryClause    `json:"clauses,omitempty"`
	Predicates []*UserAggregateQueryPredicate `json:"predicates,omitempty"`
	Type       string                         `json:"type,omitempty"`
}

type UserAggregateQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type UserAggregateQueryResponse struct {
	Results                      []*UserAggregateDataContainer `json:"results,omitempty"`
	SystemToOrganizationMappings map[string]any                `json:"systemToOrganizationMappings,omitempty"`
}

type UserAggregationQuery struct {
	AlternateTimeDimension       string                    `json:"alternateTimeDimension,omitempty"`
	Filter                       *UserAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                      `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                    `json:"granularity,omitempty"`
	GroupBy                      []string                  `json:"groupBy,omitempty"`
	Interval                     string                    `json:"interval,omitempty"`
	Metrics                      []string                  `json:"metrics,omitempty"`
	TimeZone                     string                    `json:"timeZone,omitempty"`
	Views                        []*UserAggregationView    `json:"views,omitempty"`
}

type UserAggregationView struct {
	Function string            `json:"function,omitempty"`
	Name     string            `json:"name,omitempty"`
	Range    *AggregationRange `json:"range,omitempty"`
	Target   string            `json:"target,omitempty"`
}

type UserAsyncAggregateQueryResponse struct {
	Cursor                       string                        `json:"cursor,omitempty"`
	Results                      []*UserAggregateDataContainer `json:"results,omitempty"`
	SystemToOrganizationMappings map[string]any                `json:"systemToOrganizationMappings,omitempty"`
}

type UserAsyncAggregationQuery struct {
	AlternateTimeDimension       string                    `json:"alternateTimeDimension,omitempty"`
	Filter                       *UserAggregateQueryFilter `json:"filter,omitempty"`
	FlattenMultivaluedDimensions bool                      `json:"flattenMultivaluedDimensions,omitempty"`
	Granularity                  string                    `json:"granularity,omitempty"`
	GroupBy                      []string                  `json:"groupBy,omitempty"`
	Interval                     string                    `json:"interval,omitempty"`
	Metrics                      []string                  `json:"metrics,omitempty"`
	PageSize                     int                       `json:"pageSize,omitempty"`
	TimeZone                     string                    `json:"timeZone,omitempty"`
	Views                        []*UserAggregationView    `json:"views,omitempty"`
}

type UserDetailQueryClause struct {
	Predicates []*UserDetailQueryPredicate `json:"predicates,omitempty"`
	Type       string                      `json:"type,omitempty"`
}

type UserDetailQueryFilter struct {
	Clauses    []*UserDetailQueryClause    `json:"clauses,omitempty"`
	Predicates []*UserDetailQueryPredicate `json:"predicates,omitempty"`
	Type       string                      `json:"type,omitempty"`
}

type UserDetailQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type UserDetailsQuery struct {
	Interval                  string                            `json:"interval,omitempty"`
	Order                     string                            `json:"order,omitempty"`
	Paging                    *PagingSpec                       `json:"paging,omitempty"`
	PresenceAggregations      []*AnalyticsQueryAggregation      `json:"presenceAggregations,omitempty"`
	PresenceFilters           []*PresenceDetailQueryFilter      `json:"presenceFilters,omitempty"`
	RoutingStatusAggregations []*AnalyticsQueryAggregation      `json:"routingStatusAggregations,omitempty"`
	RoutingStatusFilters      []*RoutingStatusDetailQueryFilter `json:"routingStatusFilters,omitempty"`
	UserFilters               []*UserDetailQueryFilter          `json:"userFilters,omitempty"`
}

type UserObservationDataContainer struct {
	Data  []*ObservationMetricData `json:"data,omitempty"`
	Group map[string]any           `json:"group,omitempty"`
}

type UserObservationQuery struct {
	DetailMetrics []string                    `json:"detailMetrics,omitempty"`
	Filter        *UserObservationQueryFilter `json:"filter,omitempty"`
	Metrics       []string                    `json:"metrics,omitempty"`
}

type UserObservationQueryClause struct {
	Predicates []*UserObservationQueryPredicate `json:"predicates,omitempty"`
	Type       string                           `json:"type,omitempty"`
}

type UserObservationQueryFilter struct {
	Clauses    []*UserObservationQueryClause    `json:"clauses,omitempty"`
	Predicates []*UserObservationQueryPredicate `json:"predicates,omitempty"`
	Type       string                           `json:"type,omitempty"`
}

type UserObservationQueryPredicate struct {
	Dimension string        `json:"dimension,omitempty"`
	Operator  string        `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      string        `json:"type,omitempty"`
	Value     string        `json:"value,omitempty"`
}

type UserObservationQueryResponse struct {
	Results []*UserObservationDataContainer `json:"results,omitempty"`
}

type UserReferenceWithName struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ViewFilter struct {
	AbandonDurationsMilliseconds             []*NumericRange         `json:"abandonDurationsMilliseconds,omitempty"`
	Abandoned                                bool                    `json:"abandoned,omitempty"`
	AcdDurationMilliseconds                  []*NumericRange         `json:"acdDurationMilliseconds,omitempty"`
	AcdDurationsMilliseconds                 []*NumericRange         `json:"acdDurationsMilliseconds,omitempty"`
	AcdPercentage                            *NumericRange           `json:"acdPercentage,omitempty"`
	ActionCategoryName                       string                  `json:"actionCategoryName,omitempty"`
	Acw                                      bool                    `json:"acw,omitempty"`
	AcwDurationsMilliseconds                 []*NumericRange         `json:"acwDurationsMilliseconds,omitempty"`
	AddressFroms                             []string                `json:"addressFroms,omitempty"`
	AddressTos                               []string                `json:"addressTos,omitempty"`
	AgentCallbackOwnerIds                    []string                `json:"agentCallbackOwnerIds,omitempty"`
	AgentEmpathyScore                        *NumericRange           `json:"agentEmpathyScore,omitempty"`
	AgentTalkDurationMilliseconds            []*NumericRange         `json:"agentTalkDurationMilliseconds,omitempty"`
	AgentTalkPercentage                      *NumericRange           `json:"agentTalkPercentage,omitempty"`
	AlertRuleIds                             []string                `json:"alertRuleIds,omitempty"`
	AniList                                  []string                `json:"aniList,omitempty"`
	Answered                                 bool                    `json:"answered,omitempty"`
	AssignedLanguageIds                      []string                `json:"assignedLanguageIds,omitempty"`
	AssignedSkillIds                         []string                `json:"assignedSkillIds,omitempty"`
	AssistantIds                             []string                `json:"assistantIds,omitempty"`
	AvailableDashboard                       string                  `json:"availableDashboard,omitempty"`
	BlockedReasons                           []string                `json:"blockedReasons,omitempty"`
	BotFinalIntentList                       []string                `json:"botFinalIntentList,omitempty"`
	BotFlowTypes                             []string                `json:"botFlowTypes,omitempty"`
	BotIds                                   []string                `json:"botIds,omitempty"`
	BotIntentList                            []string                `json:"botIntentList,omitempty"`
	BotMessageTypes                          []string                `json:"botMessageTypes,omitempty"`
	BotProductList                           []string                `json:"botProductList,omitempty"`
	BotProviderList                          []string                `json:"botProviderList,omitempty"`
	BotRecognitionFailureReasonList          []string                `json:"botRecognitionFailureReasonList,omitempty"`
	BotResultList                            []string                `json:"botResultList,omitempty"`
	BotSlotList                              []string                `json:"botSlotList,omitempty"`
	BotVersions                              []string                `json:"botVersions,omitempty"`
	CallbackInterval                         string                  `json:"callbackInterval,omitempty"`
	CallbackNumberList                       []string                `json:"callbackNumberList,omitempty"`
	CanonicalContactIds                      []string                `json:"canonicalContactIds,omitempty"`
	CategoryIds                              []string                `json:"categoryIds,omitempty"`
	ComparisonQueueIds                       []string                `json:"comparisonQueueIds,omitempty"`
	Conferenced                              bool                    `json:"conferenced,omitempty"`
	ContactIds                               []string                `json:"contactIds,omitempty"`
	ContentModerationFlags                   []string                `json:"contentModerationFlags,omitempty"`
	ConversationIds                          []string                `json:"conversationIds,omitempty"`
	ConversationInitiators                   []string                `json:"conversationInitiators,omitempty"`
	ConversationProperties                   *ConversationProperties `json:"conversationProperties,omitempty"`
	CustomerSentimentScore                   *NumericRange           `json:"customerSentimentScore,omitempty"`
	CustomerSentimentTrend                   *NumericRange           `json:"customerSentimentTrend,omitempty"`
	CustomerTalkDurationMilliseconds         []*NumericRange         `json:"customerTalkDurationMilliseconds,omitempty"`
	CustomerTalkPercentage                   *NumericRange           `json:"customerTalkPercentage,omitempty"`
	DashboardAccessFilter                    string                  `json:"dashboardAccessFilter,omitempty"`
	DashboardState                           string                  `json:"dashboardState,omitempty"`
	DashboardType                            string                  `json:"dashboardType,omitempty"`
	DataActionIds                            []string                `json:"dataActionIds,omitempty"`
	DeliveryPushed                           bool                    `json:"deliveryPushed,omitempty"`
	DevelopmentActivityOverdue               bool                    `json:"developmentActivityOverdue,omitempty"`
	DevelopmentModuleIds                     []string                `json:"developmentModuleIds,omitempty"`
	DevelopmentName                          string                  `json:"developmentName,omitempty"`
	DevelopmentRoleList                      []string                `json:"developmentRoleList,omitempty"`
	DevelopmentStatusList                    []string                `json:"developmentStatusList,omitempty"`
	DevelopmentTypeList                      []string                `json:"developmentTypeList,omitempty"`
	Directions                               []string                `json:"directions,omitempty"`
	DivisionIds                              []string                `json:"divisionIds,omitempty"`
	DnisList                                 []string                `json:"dnisList,omitempty"`
	DurationsMilliseconds                    []*NumericRange         `json:"durationsMilliseconds,omitempty"`
	EmailDeliveryStatusList                  []string                `json:"emailDeliveryStatusList,omitempty"`
	EmpathyScoreCategories                   []string                `json:"empathyScoreCategories,omitempty"`
	EngagementSources                        []string                `json:"engagementSources,omitempty"`
	EvaluatedAgentIds                        []string                `json:"evaluatedAgentIds,omitempty"`
	EvaluationAssigned                       bool                    `json:"evaluationAssigned,omitempty"`
	EvaluationAssigneeIds                    []string                `json:"evaluationAssigneeIds,omitempty"`
	EvaluationCriticalScore                  *NumericRange           `json:"evaluationCriticalScore,omitempty"`
	EvaluationFormContextIds                 []string                `json:"evaluationFormContextIds,omitempty"`
	EvaluationFormIds                        []string                `json:"evaluationFormIds,omitempty"`
	EvaluationRole                           string                  `json:"evaluationRole,omitempty"`
	EvaluationScore                          *NumericRange           `json:"evaluationScore,omitempty"`
	EvaluationStatuses                       []string                `json:"evaluationStatuses,omitempty"`
	EvaluatorIds                             []string                `json:"evaluatorIds,omitempty"`
	ExternalContactIds                       []string                `json:"externalContactIds,omitempty"`
	ExternalOrgIds                           []string                `json:"externalOrgIds,omitempty"`
	ExternalTags                             []string                `json:"externalTags,omitempty"`
	FavouriteDashboard                       bool                    `json:"favouriteDashboard,omitempty"`
	FilterQueuesByUserIds                    []string                `json:"filterQueuesByUserIds,omitempty"`
	FilterUsersByManagerIds                  []string                `json:"filterUsersByManagerIds,omitempty"`
	FilterUsersByQueueIds                    []string                `json:"filterUsersByQueueIds,omitempty"`
	FilterUsersByTeamIds                     []string                `json:"filterUsersByTeamIds,omitempty"`
	FlowDestinationTypes                     []string                `json:"flowDestinationTypes,omitempty"`
	FlowDisconnectReasons                    []string                `json:"flowDisconnectReasons,omitempty"`
	FlowEntryReasons                         []string                `json:"flowEntryReasons,omitempty"`
	FlowEntryTypes                           []string                `json:"flowEntryTypes,omitempty"`
	FlowIds                                  []string                `json:"flowIds,omitempty"`
	FlowMilestoneIds                         []string                `json:"flowMilestoneIds,omitempty"`
	FlowOutTypes                             []string                `json:"flowOutTypes,omitempty"`
	FlowOutcomeIds                           []string                `json:"flowOutcomeIds,omitempty"`
	FlowOutcomeValues                        []string                `json:"flowOutcomeValues,omitempty"`
	FlowTransferTargets                      []string                `json:"flowTransferTargets,omitempty"`
	FlowTypes                                []string                `json:"flowTypes,omitempty"`
	FlowVersions                             []string                `json:"flowVersions,omitempty"`
	GroupIds                                 []string                `json:"groupIds,omitempty"`
	HandleDurationsMilliseconds              []*NumericRange         `json:"handleDurationsMilliseconds,omitempty"`
	HasAgentAssistId                         bool                    `json:"hasAgentAssistId,omitempty"`
	HasCustomerParticipated                  bool                    `json:"hasCustomerParticipated,omitempty"`
	HasEvaluation                            bool                    `json:"hasEvaluation,omitempty"`
	HasFax                                   bool                    `json:"hasFax,omitempty"`
	HasJourneyActionMapId                    bool                    `json:"hasJourneyActionMapId,omitempty"`
	HasJourneyCustomerId                     bool                    `json:"hasJourneyCustomerId,omitempty"`
	HasJourneyVisitId                        bool                    `json:"hasJourneyVisitId,omitempty"`
	HasMedia                                 bool                    `json:"hasMedia,omitempty"`
	HasPciData                               bool                    `json:"hasPciData,omitempty"`
	HasPiiData                               bool                    `json:"hasPiiData,omitempty"`
	HasScoredEvaluation                      bool                    `json:"hasScoredEvaluation,omitempty"`
	HasSensitiveData                         bool                    `json:"hasSensitiveData,omitempty"`
	HoldDurationsMilliseconds                []*NumericRange         `json:"holdDurationsMilliseconds,omitempty"`
	IntegrationIds                           []string                `json:"integrationIds,omitempty"`
	IsAcdInteraction                         bool                    `json:"isAcdInteraction,omitempty"`
	IsAgentOwnedCallback                     bool                    `json:"isAgentOwnedCallback,omitempty"`
	IsAnalyzedForSensitiveData               bool                    `json:"isAnalyzedForSensitiveData,omitempty"`
	IsAssessmentPassed                       bool                    `json:"isAssessmentPassed,omitempty"`
	IsAuthenticated                          bool                    `json:"isAuthenticated,omitempty"`
	IsBlindTransferred                       bool                    `json:"isBlindTransferred,omitempty"`
	IsCampaign                               bool                    `json:"isCampaign,omitempty"`
	IsClearedByCustomer                      bool                    `json:"isClearedByCustomer,omitempty"`
	IsConsultTransferred                     bool                    `json:"isConsultTransferred,omitempty"`
	IsConsulted                              bool                    `json:"isConsulted,omitempty"`
	IsEnded                                  bool                    `json:"isEnded,omitempty"`
	IsNotResponding                          bool                    `json:"isNotResponding,omitempty"`
	IsParked                                 bool                    `json:"isParked,omitempty"`
	IsRecorded                               bool                    `json:"isRecorded,omitempty"`
	IsScreenRecorded                         bool                    `json:"isScreenRecorded,omitempty"`
	IsSnippetRecorded                        bool                    `json:"isSnippetRecorded,omitempty"`
	IsSurveyed                               bool                    `json:"isSurveyed,omitempty"`
	IvrDurationMilliseconds                  []*NumericRange         `json:"ivrDurationMilliseconds,omitempty"`
	IvrPercentage                            *NumericRange           `json:"ivrPercentage,omitempty"`
	JourneyActionMapIds                      []string                `json:"journeyActionMapIds,omitempty"`
	JourneyActionMapTypes                    []string                `json:"journeyActionMapTypes,omitempty"`
	JourneyActionTargetIds                   []string                `json:"journeyActionTargetIds,omitempty"`
	JourneyBlockingActionMapIds              []string                `json:"journeyBlockingActionMapIds,omitempty"`
	JourneyBlockingEmergencyScheduleGroupIds []string                `json:"journeyBlockingEmergencyScheduleGroupIds,omitempty"`
	JourneyBlockingScheduleGroupIds          []string                `json:"journeyBlockingScheduleGroupIds,omitempty"`
	JourneyFrequencyCapReasons               []string                `json:"journeyFrequencyCapReasons,omitempty"`
	JourneyOutcomeIds                        []string                `json:"journeyOutcomeIds,omitempty"`
	JourneySegmentIds                        []string                `json:"journeySegmentIds,omitempty"`
	JourneyUrlContainsAllConditions          []string                `json:"journeyUrlContainsAllConditions,omitempty"`
	JourneyUrlContainsAnyConditions          []string                `json:"journeyUrlContainsAnyConditions,omitempty"`
	JourneyUrlEndsWithConditions             []string                `json:"journeyUrlEndsWithConditions,omitempty"`
	JourneyUrlEqualConditions                []string                `json:"journeyUrlEqualConditions,omitempty"`
	JourneyUrlNotContainsAllConditions       []string                `json:"journeyUrlNotContainsAllConditions,omitempty"`
	JourneyUrlNotContainsAnyConditions       []string                `json:"journeyUrlNotContainsAnyConditions,omitempty"`
	JourneyUrlNotEqualConditions             []string                `json:"journeyUrlNotEqualConditions,omitempty"`
	JourneyUrlStartsWithConditions           []string                `json:"journeyUrlStartsWithConditions,omitempty"`
	KnowledgeBaseIds                         []string                `json:"knowledgeBaseIds,omitempty"`
	LanguageGroups                           []string                `json:"languageGroups,omitempty"`
	LanguageIds                              []string                `json:"languageIds,omitempty"`
	LinkedInteraction                        bool                    `json:"linkedInteraction,omitempty"`
	LocationIds                              []string                `json:"locationIds,omitempty"`
	ManagementUnitIds                        []string                `json:"managementUnitIds,omitempty"`
	MediaTypes                               []string                `json:"mediaTypes,omitempty"`
	MessageTypes                             []string                `json:"messageTypes,omitempty"`
	Mos                                      *NumericRange           `json:"mos,omitempty"`
	MyDashboard                              bool                    `json:"myDashboard,omitempty"`
	OriginatingDirections                    []string                `json:"originatingDirections,omitempty"`
	OtherDurationMilliseconds                []*NumericRange         `json:"otherDurationMilliseconds,omitempty"`
	OtherPercentage                          *NumericRange           `json:"otherPercentage,omitempty"`
	OutboundCampaignIds                      []string                `json:"outboundCampaignIds,omitempty"`
	OutboundContactListIds                   []string                `json:"outboundContactListIds,omitempty"`
	OvertalkDurationMilliseconds             []*NumericRange         `json:"overtalkDurationMilliseconds,omitempty"`
	OvertalkInstances                        *NumericRange           `json:"overtalkInstances,omitempty"`
	OvertalkPercentage                       *NumericRange           `json:"overtalkPercentage,omitempty"`
	ParticipantPurposes                      []string                `json:"participantPurposes,omitempty"`
	ProgramIds                               []string                `json:"programIds,omitempty"`
	PromoterScores                           []*NumericRange         `json:"promoterScores,omitempty"`
	ProviderList                             []string                `json:"providerList,omitempty"`
	QueueIds                                 []string                `json:"queueIds,omitempty"`
	RecommendationSources                    []string                `json:"recommendationSources,omitempty"`
	RemoteParticipants                       []string                `json:"remoteParticipants,omitempty"`
	ReportsTos                               []string                `json:"reportsTos,omitempty"`
	RequestedRoutingTypes                    []string                `json:"requestedRoutingTypes,omitempty"`
	ResponseStatuses                         []string                `json:"responseStatuses,omitempty"`
	RoleIds                                  []string                `json:"roleIds,omitempty"`
	ScreenMonitorUserIds                     []string                `json:"screenMonitorUserIds,omitempty"`
	ScreenMonitored                          bool                    `json:"screenMonitored,omitempty"`
	SegmentTypes                             []string                `json:"segmentTypes,omitempty"`
	SentimentScoreCategories                 []string                `json:"sentimentScoreCategories,omitempty"`
	SentimentTrendCategories                 []string                `json:"sentimentTrendCategories,omitempty"`
	SessionDnisList                          []string                `json:"sessionDnisList,omitempty"`
	SessionExpired                           bool                    `json:"sessionExpired,omitempty"`
	ShowFirstQueue                           bool                    `json:"showFirstQueue,omitempty"`
	SilenceDurationMilliseconds              []*NumericRange         `json:"silenceDurationMilliseconds,omitempty"`
	SilencePercentage                        *NumericRange           `json:"silencePercentage,omitempty"`
	SipCallIds                               []string                `json:"sipCallIds,omitempty"`
	SkillGroups                              []string                `json:"skillGroups,omitempty"`
	SkillIds                                 []string                `json:"skillIds,omitempty"`
	SlideshowIds                             []string                `json:"slideshowIds,omitempty"`
	SocialChannels                           []string                `json:"socialChannels,omitempty"`
	SocialClassifications                    []string                `json:"socialClassifications,omitempty"`
	SocialContentType                        []string                `json:"socialContentType,omitempty"`
	SocialConversationCreated                bool                    `json:"socialConversationCreated,omitempty"`
	SocialCountries                          []string                `json:"socialCountries,omitempty"`
	SocialEngagementComments                 *NumericRange           `json:"socialEngagementComments,omitempty"`
	SocialEngagementLikes                    *NumericRange           `json:"socialEngagementLikes,omitempty"`
	SocialEngagementReposts                  *NumericRange           `json:"socialEngagementReposts,omitempty"`
	SocialEngagementSaves                    *NumericRange           `json:"socialEngagementSaves,omitempty"`
	SocialEngagementShares                   *NumericRange           `json:"socialEngagementShares,omitempty"`
	SocialEngagementViews                    *NumericRange           `json:"socialEngagementViews,omitempty"`
	SocialFollowerRange                      *SocialNumericRange     `json:"socialFollowerRange,omitempty"`
	SocialIngestionRuleIds                   []string                `json:"socialIngestionRuleIds,omitempty"`
	SocialKeywords                           []*SocialKeyword        `json:"socialKeywords,omitempty"`
	SocialLanguages                          []string                `json:"socialLanguages,omitempty"`
	SocialPostEscalated                      bool                    `json:"socialPostEscalated,omitempty"`
	SocialPostTypes                          []string                `json:"socialPostTypes,omitempty"`
	SocialRatings                            []float32               `json:"socialRatings,omitempty"`
	SocialSentimentCategory                  []string                `json:"socialSentimentCategory,omitempty"`
	SocialSourceTypes                        []string                `json:"socialSourceTypes,omitempty"`
	SocialTopicIds                           []string                `json:"socialTopicIds,omitempty"`
	SocialVerificationStatus                 bool                    `json:"socialVerificationStatus,omitempty"`
	StationErrors                            []string                `json:"stationErrors,omitempty"`
	SubPath                                  string                  `json:"subPath,omitempty"`
	SurveyFormContextIds                     []string                `json:"surveyFormContextIds,omitempty"`
	SurveyFormIds                            []string                `json:"surveyFormIds,omitempty"`
	SurveyNpsScore                           *NumericRange           `json:"surveyNpsScore,omitempty"`
	SurveyPromoterScore                      *NumericRange           `json:"surveyPromoterScore,omitempty"`
	SurveyQuestionGroupScore                 *NumericRange           `json:"surveyQuestionGroupScore,omitempty"`
	SurveyResponseStatuses                   []string                `json:"surveyResponseStatuses,omitempty"`
	SurveyScores                             []*NumericRange         `json:"surveyScores,omitempty"`
	SurveyStatuses                           []string                `json:"surveyStatuses,omitempty"`
	SurveyTotalScore                         *NumericRange           `json:"surveyTotalScore,omitempty"`
	SurveyTypes                              []string                `json:"surveyTypes,omitempty"`
	Takeover                                 bool                    `json:"takeover,omitempty"`
	TalkDurationsMilliseconds                []*NumericRange         `json:"talkDurationsMilliseconds,omitempty"`
	TeamIds                                  []string                `json:"teamIds,omitempty"`
	TimelineCategories                       []string                `json:"timelineCategories,omitempty"`
	TopicIds                                 []string                `json:"topicIds,omitempty"`
	TranscriptDurationMilliseconds           []*NumericRange         `json:"transcriptDurationMilliseconds,omitempty"`
	TranscriptLanguages                      []string                `json:"transcriptLanguages,omitempty"`
	TranscriptTopics                         []*TranscriptTopics     `json:"transcriptTopics,omitempty"`
	Transcripts                              []*Transcripts          `json:"transcripts,omitempty"`
	Transferred                              bool                    `json:"transferred,omitempty"`
	UsedRoutingTypes                         []string                `json:"usedRoutingTypes,omitempty"`
	UserIds                                  []string                `json:"userIds,omitempty"`
	UserState                                string                  `json:"userState,omitempty"`
	Video                                    bool                    `json:"video,omitempty"`
	ViewMetrics                              []string                `json:"viewMetrics,omitempty"`
	VirtualAgentIds                          []string                `json:"virtualAgentIds,omitempty"`
	WorkbinIds                               []string                `json:"workbinIds,omitempty"`
	WorkitemAssigneeIds                      []string                `json:"workitemAssigneeIds,omitempty"`
	WorkitemIds                              []string                `json:"workitemIds,omitempty"`
	WorkitemStatuses                         []string                `json:"workitemStatuses,omitempty"`
	WorkitemsStatuses                        []*WorkitemStatusFilter `json:"workitemsStatuses,omitempty"`
	WorktypeIds                              []string                `json:"worktypeIds,omitempty"`
	WrapUpCodes                              []string                `json:"wrapUpCodes,omitempty"`
}

type Warning struct {
	Color     string `json:"color,omitempty"`
	RangeType string `json:"rangeType,omitempty"`
	Value     int    `json:"value,omitempty"`
}

type Widget struct {
	AgentInteractionSortOrder string      `json:"agentInteractionSortOrder,omitempty"`
	Column                    int         `json:"column,omitempty"`
	DisplayAggregates         bool        `json:"displayAggregates,omitempty"`
	DisplayAsTable            bool        `json:"displayAsTable,omitempty"`
	DisplayText               string      `json:"displayText,omitempty"`
	DisplayTextColor          string      `json:"displayTextColor,omitempty"`
	EntityLimit               int         `json:"entityLimit,omitempty"`
	Filter                    *ViewFilter `json:"filter,omitempty"`
	IsFullWidth               bool        `json:"isFullWidth,omitempty"`
	MediaTypes                []string    `json:"mediaTypes,omitempty"`
	Metrics                   []string    `json:"metrics,omitempty"`
	Periods                   []string    `json:"periods,omitempty"`
	Row                       int         `json:"row,omitempty"`
	SelectedSegmentTypes      []string    `json:"selectedSegmentTypes,omitempty"`
	SelectedStatuses          []string    `json:"selectedStatuses,omitempty"`
	ShowDuration              bool        `json:"showDuration,omitempty"`
	ShowLongest               bool        `json:"showLongest,omitempty"`
	ShowOfflineAgents         bool        `json:"showOfflineAgents,omitempty"`
	ShowPercentageChange      bool        `json:"showPercentageChange,omitempty"`
	ShowProfilePicture        bool        `json:"showProfilePicture,omitempty"`
	ShowTimeInStatus          bool        `json:"showTimeInStatus,omitempty"`
	SortKey                   string      `json:"sortKey,omitempty"`
	SortOrder                 string      `json:"sortOrder,omitempty"`
	SplitByMediaType          bool        `json:"splitByMediaType,omitempty"`
	SplitFilters              bool        `json:"splitFilters,omitempty"`
	Title                     string      `json:"title,omitempty"`
	Type                      string      `json:"type,omitempty"`
	Warnings                  []*Warning  `json:"warnings,omitempty"`
	WebContentUrl             string      `json:"webContentUrl,omitempty"`
}

type WorkitemStatusFilter struct {
	WorkitemStatusId string `json:"workitemStatusId,omitempty"`
	WorktypeId       string `json:"worktypeId,omitempty"`
}

type WorktypeReference struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}
