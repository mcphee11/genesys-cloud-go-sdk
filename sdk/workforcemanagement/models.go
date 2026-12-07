package workforcemanagement

type ActivityCodeContainer struct {
	ActivityCodes map[string]any              `json:"activityCodes,omitempty"`
	Metadata      *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
}

type ActivityCodeReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ActivityCodeStyle struct {
	BackgroundColor string `json:"backgroundColor,omitempty"`
	TextColorTheme  string `json:"textColorTheme,omitempty"`
}

type ActivityCodeSummary struct {
	Id                 string               `json:"id,omitempty"`
	Name               string               `json:"name,omitempty"`
	SecondaryPresences []*SecondaryPresence `json:"secondaryPresences,omitempty"`
	SelfUri            string               `json:"selfUri,omitempty"`
}

type ActivityCodesReference struct {
	Ids     []string `json:"ids,omitempty"`
	SelfUri string   `json:"selfUri,omitempty"`
}

type ActivityPlanAbandonRateImpactOverride struct {
	IncreaseByPercent float64 `json:"increaseByPercent,omitempty"`
}

type ActivityPlanAsaImpactOverride struct {
	IncreaseByPercent float64 `json:"increaseByPercent,omitempty"`
}

type ActivityPlanDeletionOccurrenceIds struct {
	Ids []string `json:"ids,omitempty"`
}

type ActivityPlanDeletionSessionIds struct {
	Ids []string `json:"ids,omitempty"`
}

type ActivityPlanDeletionSessionUserIds struct {
	Ids []string `json:"ids,omitempty"`
}

type ActivityPlanJobException struct {
	ExceptionType string                             `json:"exceptionType,omitempty"`
	Occurrences   []*ActivityPlanOccurrenceReference `json:"occurrences,omitempty"`
}

type ActivityPlanJobListing struct {
	Entities []*ActivityPlanJobResponse `json:"entities,omitempty"`
}

type ActivityPlanJobResponse struct {
	ActivityPlan *ActivityPlanStructureWithOccurrenceSessionsUsersReference `json:"activityPlan,omitempty"`
	Error        *ErrorBody                                                 `json:"error,omitempty"`
	Exceptions   []*ActivityPlanJobException                                `json:"exceptions,omitempty"`
	Id           string                                                     `json:"id,omitempty"`
	Occurrence   *ActivityPlanOccurrenceReference                           `json:"occurrence,omitempty"`
	SelfUri      string                                                     `json:"selfUri,omitempty"`
	Status       string                                                     `json:"status,omitempty"`
	Type         string                                                     `json:"type,omitempty"`
}

type ActivityPlanListItem struct {
	ActivityCode          *ActivityCodeReference     `json:"activityCode,omitempty"`
	CreatedBy             *UserReference             `json:"createdBy,omitempty"`
	CreatedDate           string                     `json:"createdDate,omitempty"`
	Description           string                     `json:"description,omitempty"`
	Id                    string                     `json:"id,omitempty"`
	InitialSchedulePeriod *SchedulingPeriodBase      `json:"initialSchedulePeriod,omitempty"`
	LastRunBy             *UserReference             `json:"lastRunBy,omitempty"`
	LastRunDate           string                     `json:"lastRunDate,omitempty"`
	ManagementUnits       []*ManagementUnitReference `json:"managementUnits,omitempty"`
	ModifiedBy            *UserReference             `json:"modifiedBy,omitempty"`
	ModifiedDate          string                     `json:"modifiedDate,omitempty"`
	Name                  string                     `json:"name,omitempty"`
	OptimizationObjective string                     `json:"optimizationObjective,omitempty"`
	RecurrenceSettings    *RecurrenceSettings        `json:"recurrenceSettings,omitempty"`
	SelfUri               string                     `json:"selfUri,omitempty"`
	State                 string                     `json:"state,omitempty"`
	Type                  string                     `json:"type,omitempty"`
}

type ActivityPlanListing struct {
	Entities []*ActivityPlanListItem `json:"entities,omitempty"`
}

type ActivityPlanOccurrenceListItem struct {
	AffectedScheduleIndexes   []int              `json:"affectedScheduleIndexes,omitempty"`
	CreatedBy                 *UserReference     `json:"createdBy,omitempty"`
	Edited                    bool               `json:"edited,omitempty"`
	Facilitated               bool               `json:"facilitated,omitempty"`
	Id                        string             `json:"id,omitempty"`
	RunDate                   string             `json:"runDate,omitempty"`
	ScheduledAttendeesCount   int                `json:"scheduledAttendeesCount,omitempty"`
	SelfUri                   string             `json:"selfUri,omitempty"`
	SessionCount              int                `json:"sessionCount,omitempty"`
	SessionDateRange          *RequiredDateRange `json:"sessionDateRange,omitempty"`
	UnscheduledAttendeesCount int                `json:"unscheduledAttendeesCount,omitempty"`
	ViolationCount            int                `json:"violationCount,omitempty"`
}

type ActivityPlanOccurrenceListing struct {
	Entities  []*ActivityPlanOccurrenceListItem `json:"entities,omitempty"`
	Schedules []*BuScheduleSummary              `json:"schedules,omitempty"`
}

type ActivityPlanOccurrenceReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ActivityPlanOccurrenceResponse struct {
	AffectedSchedules    []*BuScheduleSummary                          `json:"affectedSchedules,omitempty"`
	CreatedBy            *UserReference                                `json:"createdBy,omitempty"`
	Edited               bool                                          `json:"edited,omitempty"`
	Facilitated          bool                                          `json:"facilitated,omitempty"`
	Id                   string                                        `json:"id,omitempty"`
	RunDate              string                                        `json:"runDate,omitempty"`
	SelfUri              string                                        `json:"selfUri,omitempty"`
	SessionDateRange     *RequiredDateRange                            `json:"sessionDateRange,omitempty"`
	Sessions             []*ActivityPlanOccurrenceSessionWithAttendees `json:"sessions,omitempty"`
	UnscheduledAttendees []*ActivityPlanUnscheduledAttendee            `json:"unscheduledAttendees,omitempty"`
	Violations           []*ActivityPlanOccurrenceViolation            `json:"violations,omitempty"`
}

type ActivityPlanOccurrenceSessionWithAttendees struct {
	Attendees  []*UserReference                `json:"attendees,omitempty"`
	Edited     bool                            `json:"edited,omitempty"`
	Id         string                          `json:"id,omitempty"`
	SelfUri    string                          `json:"selfUri,omitempty"`
	Violations []*ActivityPlanSessionViolation `json:"violations,omitempty"`
}

type ActivityPlanOccurrenceSessionsUsersStructureReference struct {
	Id       string                                   `json:"id,omitempty"`
	SelfUri  string                                   `json:"selfUri,omitempty"`
	Sessions []*ActivityPlanSessionStructureReference `json:"sessions,omitempty"`
}

type ActivityPlanOccurrenceViolation struct {
	Details *ActivityPlanViolationDetails `json:"details,omitempty"`
	Type    string                        `json:"type,omitempty"`
}

type ActivityPlanOccurrencesDeletionJobResponse struct {
	ActivityPlan *ActivityPlanStructureWithOccurrencesReference `json:"activityPlan,omitempty"`
	Error        *ErrorBody                                     `json:"error,omitempty"`
	Exceptions   []*ActivityPlanJobException                    `json:"exceptions,omitempty"`
	Id           string                                         `json:"id,omitempty"`
	SelfUri      string                                         `json:"selfUri,omitempty"`
	Status       string                                         `json:"status,omitempty"`
}

type ActivityPlanReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ActivityPlanResponse struct {
	ActivityCode               *ActivityCodeReference                  `json:"activityCode,omitempty"`
	AttendeesSearchRule        *UserSearchRule                         `json:"attendeesSearchRule,omitempty"`
	CountsAsPaidTime           bool                                    `json:"countsAsPaidTime,omitempty"`
	CreatedBy                  *UserReference                          `json:"createdBy,omitempty"`
	CreatedDate                string                                  `json:"createdDate,omitempty"`
	Description                string                                  `json:"description,omitempty"`
	Facilitated                bool                                    `json:"facilitated,omitempty"`
	FacilitatorsSearchRule     *UserSearchRule                         `json:"facilitatorsSearchRule,omitempty"`
	FixedAvailability          []*FixedAvailability                    `json:"fixedAvailability,omitempty"`
	GroupSettings              *GroupSettings                          `json:"groupSettings,omitempty"`
	Id                         string                                  `json:"id,omitempty"`
	InitialSchedulePeriod      *SchedulingPeriod                       `json:"initialSchedulePeriod,omitempty"`
	LastRunBy                  *UserReference                          `json:"lastRunBy,omitempty"`
	LastRunDate                string                                  `json:"lastRunDate,omitempty"`
	LengthMinutes              int                                     `json:"lengthMinutes,omitempty"`
	ManagementUnits            []*ManagementUnitReference              `json:"managementUnits,omitempty"`
	ModifiedBy                 *UserReference                          `json:"modifiedBy,omitempty"`
	ModifiedDate               string                                  `json:"modifiedDate,omitempty"`
	Name                       string                                  `json:"name,omitempty"`
	OptimizationObjective      string                                  `json:"optimizationObjective,omitempty"`
	RecurrenceSettings         *RecurrenceSettings                     `json:"recurrenceSettings,omitempty"`
	SelfUri                    string                                  `json:"selfUri,omitempty"`
	ServiceGoalImpactOverrides *ActivityPlanServiceGoalImpactOverrides `json:"serviceGoalImpactOverrides,omitempty"`
	StartTimeIncrementMinutes  int                                     `json:"startTimeIncrementMinutes,omitempty"`
	State                      string                                  `json:"state,omitempty"`
	TransitionTimeMinutes      int                                     `json:"transitionTimeMinutes,omitempty"`
	Type                       string                                  `json:"type,omitempty"`
}

type ActivityPlanRunJobResponse struct {
	ActivityPlan *ActivityPlanReference      `json:"activityPlan,omitempty"`
	Error        *ErrorBody                  `json:"error,omitempty"`
	Exceptions   []*ActivityPlanJobException `json:"exceptions,omitempty"`
	Id           string                      `json:"id,omitempty"`
	SelfUri      string                      `json:"selfUri,omitempty"`
	Status       string                      `json:"status,omitempty"`
}

type ActivityPlanServiceGoalImpactOverrides struct {
	AbandonRate          *ActivityPlanAbandonRateImpactOverride  `json:"abandonRate,omitempty"`
	AverageSpeedOfAnswer *ActivityPlanAsaImpactOverride          `json:"averageSpeedOfAnswer,omitempty"`
	ServiceLevel         *ActivityPlanServiceLevelImpactOverride `json:"serviceLevel,omitempty"`
}

type ActivityPlanServiceLevelImpactOverride struct {
	DecreaseByPercent float64 `json:"decreaseByPercent,omitempty"`
}

type ActivityPlanSessionStructureReference struct {
	Id      string           `json:"id,omitempty"`
	SelfUri string           `json:"selfUri,omitempty"`
	Users   []*UserReference `json:"users,omitempty"`
}

type ActivityPlanSessionViolation struct {
	Details *ActivityPlanViolationDetails `json:"details,omitempty"`
	Type    string                        `json:"type,omitempty"`
}

type ActivityPlanStructureWithOccurrenceSessionsUsersReference struct {
	Id          string                                                   `json:"id,omitempty"`
	Occurrences []*ActivityPlanOccurrenceSessionsUsersStructureReference `json:"occurrences,omitempty"`
	SelfUri     string                                                   `json:"selfUri,omitempty"`
}

type ActivityPlanStructureWithOccurrencesReference struct {
	Id          string                             `json:"id,omitempty"`
	Occurrences []*ActivityPlanOccurrenceReference `json:"occurrences,omitempty"`
	SelfUri     string                             `json:"selfUri,omitempty"`
}

type ActivityPlanUnscheduledAttendee struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ActivityPlanViolationDetails struct {
	Actual   string `json:"actual,omitempty"`
	Expected string `json:"expected,omitempty"`
}

type AddAdherenceAdjustmentAgentRequest struct {
	LengthMinutes  int    `json:"lengthMinutes,omitempty"`
	ReasonCodeId   string `json:"reasonCodeId,omitempty"`
	StartDate      string `json:"startDate,omitempty"`
	SubmitterNotes string `json:"submitterNotes,omitempty"`
}

type AddAdherenceExplanationAdminRequest struct {
	LengthMinutes int    `json:"lengthMinutes,omitempty"`
	Notes         string `json:"notes,omitempty"`
	StartDate     string `json:"startDate,omitempty"`
	Status        string `json:"status,omitempty"`
	Type          string `json:"type,omitempty"`
}

type AddAdherenceExplanationAgentRequest struct {
	LengthMinutes int    `json:"lengthMinutes,omitempty"`
	Notes         string `json:"notes,omitempty"`
	StartDate     string `json:"startDate,omitempty"`
	Type          string `json:"type,omitempty"`
}

type AddOpportunityBody struct {
	ActivityCodeId string `json:"activityCodeId,omitempty"`
	ApprovalType   string `json:"approvalType,omitempty"`
	Capacity       int    `json:"capacity,omitempty"`
	DeadlineDate   string `json:"deadlineDate,omitempty"`
	Description    string `json:"description,omitempty"`
	EndDate        string `json:"endDate,omitempty"`
	Name           string `json:"name,omitempty"`
	OpenDate       string `json:"openDate,omitempty"`
	StartDate      string `json:"startDate,omitempty"`
}

type AddShiftTradeJobRequest struct {
	AcceptableIntervals []*RequiredDateRange         `json:"acceptableIntervals,omitempty"`
	ExpirationDate      string                       `json:"expirationDate,omitempty"`
	InitiatingShift     *InitiatingShiftRequestItem  `json:"initiatingShift,omitempty"`
	ReviewNote          string                       `json:"reviewNote,omitempty"`
	Target              *ShiftTradeTargetRequestItem `json:"target,omitempty"`
}

type AddShiftTradeRequest struct {
	AcceptableIntervals []string `json:"acceptableIntervals,omitempty"`
	Expiration          string   `json:"expiration,omitempty"`
	InitiatingShiftId   string   `json:"initiatingShiftId,omitempty"`
	ReceivingUserId     string   `json:"receivingUserId,omitempty"`
	ScheduleId          string   `json:"scheduleId,omitempty"`
}

type AddWorkPlanRotationAgentRequest struct {
	DateRange *DateRangeWithOptionalEnd `json:"dateRange,omitempty"`
	Position  int                       `json:"position,omitempty"`
	UserId    string                    `json:"userId,omitempty"`
}

type AddWorkPlanRotationRequest struct {
	Agents    []*AddWorkPlanRotationAgentRequest `json:"agents,omitempty"`
	DateRange *DateRangeWithOptionalEnd          `json:"dateRange,omitempty"`
	Name      string                             `json:"name,omitempty"`
	Pattern   *WorkPlanPatternRequest            `json:"pattern,omitempty"`
}

type AdherenceAdjustment struct {
	Agent          *UserReference                           `json:"agent,omitempty"`
	BusinessUnit   *BusinessUnitReference                   `json:"businessUnit,omitempty"`
	Expired        bool                                     `json:"expired,omitempty"`
	Id             string                                   `json:"id,omitempty"`
	LengthMinutes  int                                      `json:"lengthMinutes,omitempty"`
	ManagementUnit *ManagementUnitReference                 `json:"managementUnit,omitempty"`
	Metadata       *WfmVersionedEntityMetadata              `json:"metadata,omitempty"`
	ReasonCode     *AdherenceAdjustmentsReasonCodeReference `json:"reasonCode,omitempty"`
	ReviewedBy     *UserReference                           `json:"reviewedBy,omitempty"`
	ReviewedDate   string                                   `json:"reviewedDate,omitempty"`
	ReviewerNotes  string                                   `json:"reviewerNotes,omitempty"`
	SelfUri        string                                   `json:"selfUri,omitempty"`
	StartDate      string                                   `json:"startDate,omitempty"`
	Status         string                                   `json:"status,omitempty"`
	SubmitterNotes string                                   `json:"submitterNotes,omitempty"`
}

type AdherenceAdjustmentsListing struct {
	Entities []*AdherenceAdjustment `json:"entities,omitempty"`
}

type AdherenceAdjustmentsReasonCode struct {
	Id       string                      `json:"id,omitempty"`
	Metadata *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	Name     string                      `json:"name,omitempty"`
	SelfUri  string                      `json:"selfUri,omitempty"`
	State    string                      `json:"state,omitempty"`
}

type AdherenceAdjustmentsReasonCodeReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type AdherenceAdjustmentsReasonCodesListing struct {
	Entities []*AdherenceAdjustmentsReasonCode `json:"entities,omitempty"`
}

type AdherenceExplanationAsyncResponse struct {
	Job *AdherenceExplanationJobReference `json:"job,omitempty"`
}

type AdherenceExplanationJob struct {
	AdherenceExplanation       *AdherenceExplanationResponse                  `json:"adherenceExplanation,omitempty"`
	AgentQueryResponseTemplate *AdherenceExplanationListingAgentQueryResponse `json:"agentQueryResponseTemplate,omitempty"`
	BuQueryResponseTemplate    *AdherenceExplanationListingBuQueryResponse    `json:"buQueryResponseTemplate,omitempty"`
	DownloadUrl                string                                         `json:"downloadUrl,omitempty"`
	Error                      *ErrorBody                                     `json:"error,omitempty"`
	Id                         string                                         `json:"id,omitempty"`
	SelfUri                    string                                         `json:"selfUri,omitempty"`
	Status                     string                                         `json:"status,omitempty"`
	Type                       string                                         `json:"type,omitempty"`
}

type AdherenceExplanationJobReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	Status  string `json:"status,omitempty"`
	Type    string `json:"type,omitempty"`
}

type AdherenceExplanationListing struct {
	Entities []*AdherenceExplanationResponse `json:"entities,omitempty"`
}

type AdherenceExplanationListingAgentQueryResponse struct {
	Entities []*AdherenceExplanationResponse `json:"entities,omitempty"`
}

type AdherenceExplanationListingBuQueryResponse struct {
	Entities []*AdherenceExplanationResponse `json:"entities,omitempty"`
}

type AdherenceExplanationNotification struct {
	Agent          *UserReference           `json:"agent,omitempty"`
	BusinessUnit   *BusinessUnitReference   `json:"businessUnit,omitempty"`
	Id             string                   `json:"id,omitempty"`
	LengthMinutes  int                      `json:"lengthMinutes,omitempty"`
	ManagementUnit *ManagementUnitReference `json:"managementUnit,omitempty"`
	Notes          string                   `json:"notes,omitempty"`
	SelfUri        string                   `json:"selfUri,omitempty"`
	StartDate      string                   `json:"startDate,omitempty"`
	Status         string                   `json:"status,omitempty"`
	Type           string                   `json:"type,omitempty"`
}

type AdherenceExplanationResponse struct {
	Agent          *UserReference           `json:"agent,omitempty"`
	BusinessUnit   *BusinessUnitReference   `json:"businessUnit,omitempty"`
	Id             string                   `json:"id,omitempty"`
	LengthMinutes  int                      `json:"lengthMinutes,omitempty"`
	ManagementUnit *ManagementUnitReference `json:"managementUnit,omitempty"`
	Notes          string                   `json:"notes,omitempty"`
	ReviewedBy     *UserReference           `json:"reviewedBy,omitempty"`
	ReviewedDate   string                   `json:"reviewedDate,omitempty"`
	SelfUri        string                   `json:"selfUri,omitempty"`
	StartDate      string                   `json:"startDate,omitempty"`
	Status         string                   `json:"status,omitempty"`
	Type           string                   `json:"type,omitempty"`
}

type AdherenceSettings struct {
	AdherenceExceptionThresholdSeconds int                        `json:"adherenceExceptionThresholdSeconds,omitempty"`
	AdherenceTargetPercent             int                        `json:"adherenceTargetPercent,omitempty"`
	IgnoredActivityCategories          *IgnoredActivityCategories `json:"ignoredActivityCategories,omitempty"`
	IgnoredActivityCodeIds             *IgnoredActivityCodeIds    `json:"ignoredActivityCodeIds,omitempty"`
	NonOnQueueActivitiesEquivalent     bool                       `json:"nonOnQueueActivitiesEquivalent,omitempty"`
	SevereAlertThresholdMinutes        int                        `json:"severeAlertThresholdMinutes,omitempty"`
	TrackOnQueueActivity               bool                       `json:"trackOnQueueActivity,omitempty"`
}

type AdminAgentScheduleBidBiddingPreference struct {
	Agent                                *UserReference                            `json:"agent,omitempty"`
	AgentScheduleBidPreferencePriorities []*AgentScheduleBiddingPreferencePriority `json:"agentScheduleBidPreferencePriorities,omitempty"`
	AssignedScheduleSetId                string                                    `json:"assignedScheduleSetId,omitempty"`
	EndDate                              string                                    `json:"endDate,omitempty"`
	OverriddenScheduleSetId              string                                    `json:"overriddenScheduleSetId,omitempty"`
	OverrideReason                       string                                    `json:"overrideReason,omitempty"`
	Submitted                            bool                                      `json:"submitted,omitempty"`
}

type AdminAgentScheduleBidPreferenceResponse struct {
	DownloadUrl string                            `json:"downloadUrl,omitempty"`
	Result      *AdminAgentScheduleSetPreferences `json:"result,omitempty"`
}

type AdminAgentScheduleSetPreferences struct {
	AgentsScheduleBidPreferences []*AdminAgentScheduleBidBiddingPreference `json:"agentsScheduleBidPreferences,omitempty"`
	Bid                          *ScheduleBidReference                     `json:"bid,omitempty"`
	BidGroup                     *ScheduleBidGroupReference                `json:"bidGroup,omitempty"`
	Id                           string                                    `json:"id,omitempty"`
	SelfUri                      string                                    `json:"selfUri,omitempty"`
}

type AdminAgentWorkPlanBiddingPreference struct {
	Agent              *UserReference     `json:"agent,omitempty"`
	AssignedWorkPlan   *WorkPlanReference `json:"assignedWorkPlan,omitempty"`
	OverriddenWorkPlan *WorkPlanReference `json:"overriddenWorkPlan,omitempty"`
	OverrideReason     string             `json:"overrideReason,omitempty"`
	Priorities         []int              `json:"priorities,omitempty"`
	Submitted          bool               `json:"submitted,omitempty"`
}

type AdminAgentWorkPlanPreferenceResponse struct {
	AgentWorkPlanBidPreferences []*AdminAgentWorkPlanBiddingPreference `json:"agentWorkPlanBidPreferences,omitempty"`
	Id                          string                                 `json:"id,omitempty"`
	SelfUri                     string                                 `json:"selfUri,omitempty"`
	WorkPlans                   []*WorkPlanReference                   `json:"workPlans,omitempty"`
}

type AdminBulkUpdateAlternativeShiftTradeState struct {
	Metadata *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	State    string                      `json:"state,omitempty"`
	TradeId  string                      `json:"tradeId,omitempty"`
}

type AdminBulkUpdateAlternativeShiftTradeStateRequest struct {
	Entities         []*AdminBulkUpdateAlternativeShiftTradeState `json:"entities,omitempty"`
	ManagementUnitId string                                       `json:"managementUnitId,omitempty"`
}

type AdminTimeOffRequestPatch struct {
	ActivityCodeId                    string                      `json:"activityCodeId,omitempty"`
	DailyDurationMinutes              int                         `json:"dailyDurationMinutes,omitempty"`
	DurationMinutes                   []int                       `json:"durationMinutes,omitempty"`
	FullDayEarliestStartOffsetMinutes *ListWrapperInteger         `json:"fullDayEarliestStartOffsetMinutes,omitempty"`
	FullDayLatestEndOffsetMinutes     *ListWrapperInteger         `json:"fullDayLatestEndOffsetMinutes,omitempty"`
	FullDayManagementUnitDates        []string                    `json:"fullDayManagementUnitDates,omitempty"`
	Metadata                          *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	Notes                             string                      `json:"notes,omitempty"`
	Paid                              bool                        `json:"paid,omitempty"`
	PartialDayStartDateTimes          []string                    `json:"partialDayStartDateTimes,omitempty"`
	PayableMinutes                    []int                       `json:"payableMinutes,omitempty"`
	Status                            string                      `json:"status,omitempty"`
}

type AgentAddOpportunityEnrollment struct {
	OpportunityId string `json:"opportunityId,omitempty"`
}

type AgentAdherenceDayMetrics struct {
	ActualLengthSeconds        int     `json:"actualLengthSeconds,omitempty"`
	AdherencePercentage        float64 `json:"adherencePercentage,omitempty"`
	AdherenceScheduleSeconds   int     `json:"adherenceScheduleSeconds,omitempty"`
	ConformanceActualSeconds   int     `json:"conformanceActualSeconds,omitempty"`
	ConformancePercentage      float64 `json:"conformancePercentage,omitempty"`
	ConformanceScheduleSeconds int     `json:"conformanceScheduleSeconds,omitempty"`
	DayStartOffsetSeconds      int     `json:"dayStartOffsetSeconds,omitempty"`
	ExceptionCount             int     `json:"exceptionCount,omitempty"`
	ExceptionDurationSeconds   int     `json:"exceptionDurationSeconds,omitempty"`
	ImpactSeconds              int     `json:"impactSeconds,omitempty"`
	ScheduleLengthSeconds      int     `json:"scheduleLengthSeconds,omitempty"`
}

type AgentAdherenceScheduledActivity struct {
	ActivityCodeId     string `json:"activityCodeId,omitempty"`
	EndOffsetSeconds   int    `json:"endOffsetSeconds,omitempty"`
	StartOffsetSeconds int    `json:"startOffsetSeconds,omitempty"`
}

type AgentAssignedScheduleSetList struct {
	AgentAssignedShiftSets []*AgentAssignedShiftSet `json:"agentAssignedShiftSets,omitempty"`
}

type AgentAssignedShiftSet struct {
	Agents            []*AssignedAgentDetails      `json:"agents,omitempty"`
	EffectiveWorkPlan *ShiftSetEffectiveWorkPlan   `json:"effectiveWorkPlan,omitempty"`
	Id                string                       `json:"id,omitempty"`
	Shifts            []*ScheduleBidScheduledShift `json:"shifts,omitempty"`
}

type AgentBidScheduleSetOverrideRequest struct {
	AgentId               string `json:"agentId,omitempty"`
	OverrideReason        string `json:"overrideReason,omitempty"`
	OverrideScheduleSetId string `json:"overrideScheduleSetId,omitempty"`
}

type AgentBidWorkPlanOverrideRequest struct {
	AgentId            string `json:"agentId,omitempty"`
	OverrideReason     string `json:"overrideReason,omitempty"`
	OverrideWorkPlanId string `json:"overrideWorkPlanId,omitempty"`
}

type AgentBulkAddOpportunityEnrollment struct {
	Id            string `json:"id,omitempty"`
	OpportunityId string `json:"opportunityId,omitempty"`
}

type AgentBulkAddOpportunityEnrollmentResult struct {
	Enrollment *AgentBulkAddOpportunityEnrollment `json:"enrollment,omitempty"`
	Error      *BulkOpportunitiesError            `json:"error,omitempty"`
	Status     string                             `json:"status,omitempty"`
}

type AgentBulkAddOpportunityEnrollmentsRequest struct {
	Enrollments []*AgentAddOpportunityEnrollment `json:"enrollments,omitempty"`
}

type AgentBulkAddOpportunityEnrollmentsResponse struct {
	ErrorCount int                                        `json:"errorCount,omitempty"`
	Results    []*AgentBulkAddOpportunityEnrollmentResult `json:"results,omitempty"`
}

type AgentBulkStatusUpdateOpportunityEnrollmentsRequest struct {
	EnrollmentIds []string `json:"enrollmentIds,omitempty"`
	Status        string   `json:"status,omitempty"`
}

type AgentBulkStatusUpdateOpportunityEnrollmentsResponse struct {
	ErrorCount int                                  `json:"errorCount,omitempty"`
	Results    []*BulkOpportunitiesEnrollmentResult `json:"results,omitempty"`
}

type AgentBusinessUnitOpportunities struct {
	Id            string                         `json:"id,omitempty"`
	Opportunities []*AgentQueryOpportunityResult `json:"opportunities,omitempty"`
	SelfUri       string                         `json:"selfUri,omitempty"`
}

type AgentCountRange struct {
	Maximum int `json:"maximum,omitempty"`
	Minimum int `json:"minimum,omitempty"`
}

type AgentEffectiveBid struct {
	DownloadTemplate *AgentAssignedScheduleSetList `json:"downloadTemplate,omitempty"`
	DownloadUrl      string                        `json:"downloadUrl,omitempty"`
	EffectiveDate    string                        `json:"effectiveDate,omitempty"`
	EndDate          string                        `json:"endDate,omitempty"`
	Id               string                        `json:"id,omitempty"`
	Name             string                        `json:"name,omitempty"`
	SelfUri          string                        `json:"selfUri,omitempty"`
}

type AgentIntegrationAssociationRequest struct {
	AgentExternalId string `json:"agentExternalId,omitempty"`
	IntegrationId   string `json:"integrationId,omitempty"`
	Locked          bool   `json:"locked,omitempty"`
}

type AgentIntegrationAssociationResponse struct {
	AgentExternalId string                   `json:"agentExternalId,omitempty"`
	Integration     *WfmIntegrationReference `json:"integration,omitempty"`
	Locked          bool                     `json:"locked,omitempty"`
}

type AgentIntegrationsRequest struct {
	AssociatedIntegrations []*AgentIntegrationAssociationRequest `json:"associatedIntegrations,omitempty"`
	SelectedIntegrationId  string                                `json:"selectedIntegrationId,omitempty"`
}

type AgentIntegrationsResponse struct {
	Agent                  *UserReference                         `json:"agent,omitempty"`
	AssociatedIntegrations []*AgentIntegrationAssociationResponse `json:"associatedIntegrations,omitempty"`
	SelectedIntegration    *WfmIntegrationReference               `json:"selectedIntegration,omitempty"`
	UserSelected           bool                                   `json:"userSelected,omitempty"`
}

type AgentManagementUnitReference struct {
	BusinessUnit   *BusinessUnitReference   `json:"businessUnit,omitempty"`
	ManagementUnit *ManagementUnitReference `json:"managementUnit,omitempty"`
	User           *UserReference           `json:"user,omitempty"`
}

type AgentMuQueryResponse struct {
	DownloadUrl string                 `json:"downloadUrl,omitempty"`
	Error       *ErrorBody             `json:"error,omitempty"`
	OperationId string                 `json:"operationId,omitempty"`
	Result      *AgentMuScheduleResult `json:"result,omitempty"`
	Status      string                 `json:"status,omitempty"`
}

type AgentMuScheduleItem struct {
	Agent                     *UserReference          `json:"agent,omitempty"`
	FullDayTimeOffMarkerDates []string                `json:"fullDayTimeOffMarkerDates,omitempty"`
	Shifts                    []*AgentMuScheduleShift `json:"shifts,omitempty"`
}

type AgentMuScheduleQuery struct {
	EndDate   string `json:"endDate,omitempty"`
	StartDate string `json:"startDate,omitempty"`
}

type AgentMuScheduleResult struct {
	AgentSchedules     []*AgentMuScheduleItem   `json:"agentSchedules,omitempty"`
	ReferenceStartDate string                   `json:"referenceStartDate,omitempty"`
	VisibilityRange    *ScheduleVisibilityRange `json:"visibilityRange,omitempty"`
}

type AgentMuScheduleShift struct {
	Activities         []*AgentScheduleShiftActivity `json:"activities,omitempty"`
	LengthMinutes      int                           `json:"lengthMinutes,omitempty"`
	StartOffsetMinutes int                           `json:"startOffsetMinutes,omitempty"`
}

type AgentOpportunityEnrollmentResult struct {
	DenialCode        string                      `json:"denialCode,omitempty"`
	Id                string                      `json:"id,omitempty"`
	Metadata          *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	ReviewNote        string                      `json:"reviewNote,omitempty"`
	Schedule          *BuScheduleReference        `json:"schedule,omitempty"`
	Status            string                      `json:"status,omitempty"`
	SystemMessageCode string                      `json:"systemMessageCode,omitempty"`
}

type AgentPossibleWorkShiftsRequest struct {
	WeekCount     int    `json:"weekCount,omitempty"`
	WeekStartDate string `json:"weekStartDate,omitempty"`
}

type AgentPossibleWorkShiftsResponse struct {
	Pattern                        []int                        `json:"pattern,omitempty"`
	SchedulerIntervalLengthMinutes int                          `json:"schedulerIntervalLengthMinutes,omitempty"`
	TimeZone                       string                       `json:"timeZone,omitempty"`
	WeekStartDate                  string                       `json:"weekStartDate,omitempty"`
	WeeklyPossibleWorkShifts       []*PossibleWorkShiftsForWeek `json:"weeklyPossibleWorkShifts,omitempty"`
}

type AgentQueryAdherenceAdjustmentsRequest struct {
	EndDate       string   `json:"endDate,omitempty"`
	ReasonCodeIds []string `json:"reasonCodeIds,omitempty"`
	StartDate     string   `json:"startDate,omitempty"`
	Statuses      []string `json:"statuses,omitempty"`
}

type AgentQueryAdherenceExplanationsRequest struct {
	EndDate   string `json:"endDate,omitempty"`
	StartDate string `json:"startDate,omitempty"`
}

type AgentQueryAdherenceExplanationsResponse struct {
	DownloadUrl string                                         `json:"downloadUrl,omitempty"`
	Job         *AdherenceExplanationJobReference              `json:"job,omitempty"`
	Result      *AdherenceExplanationListingAgentQueryResponse `json:"result,omitempty"`
}

type AgentQueryOpportunities struct {
	BusinessUnits []*AgentBusinessUnitOpportunities `json:"businessUnits,omitempty"`
	NextStartDate string                            `json:"nextStartDate,omitempty"`
}

type AgentQueryOpportunitiesResponse struct {
	DownloadUrl string                   `json:"downloadUrl,omitempty"`
	Result      *AgentQueryOpportunities `json:"result,omitempty"`
}

type AgentQueryOpportunityResult struct {
	ActivityCodeId   string                                         `json:"activityCodeId,omitempty"`
	Capacity         int                                            `json:"capacity,omitempty"`
	DeadlineDate     string                                         `json:"deadlineDate,omitempty"`
	Description      string                                         `json:"description,omitempty"`
	EndDate          string                                         `json:"endDate,omitempty"`
	Enrollment       *AgentOpportunityEnrollmentResult              `json:"enrollment,omitempty"`
	EnrollmentCounts *PendingAndApprovedOpportunityEnrollmentCounts `json:"enrollmentCounts,omitempty"`
	Id               string                                         `json:"id,omitempty"`
	Metadata         *WfmVersionedEntityMetadata                    `json:"metadata,omitempty"`
	Name             string                                         `json:"name,omitempty"`
	StartDate        string                                         `json:"startDate,omitempty"`
	Status           string                                         `json:"status,omitempty"`
}

type AgentQueueTimeRequest struct {
	AgentId                         string   `json:"agentId,omitempty"`
	OnQueueActivityCodeIds          []string `json:"onQueueActivityCodeIds,omitempty"`
	OnQueueLengthMinutesPerInterval []int    `json:"onQueueLengthMinutesPerInterval,omitempty"`
	StartOffsetMinutes              []int    `json:"startOffsetMinutes,omitempty"`
}

type AgentScheduleBid struct {
	BidType            string `json:"bidType,omitempty"`
	BidWindowEndDate   string `json:"bidWindowEndDate,omitempty"`
	BidWindowStartDate string `json:"bidWindowStartDate,omitempty"`
	EffectiveDate      string `json:"effectiveDate,omitempty"`
	Id                 string `json:"id,omitempty"`
	Name               string `json:"name,omitempty"`
	SelfUri            string `json:"selfUri,omitempty"`
	Status             string `json:"status,omitempty"`
}

type AgentScheduleBidScheduleSetResponse struct {
	DownloadTemplate *BidGroupScheduleSet `json:"downloadTemplate,omitempty"`
	DownloadUrl      string               `json:"downloadUrl,omitempty"`
}

type AgentScheduleBiddingPreferencePriority struct {
	Priority      int    `json:"priority,omitempty"`
	ScheduleSetId string `json:"scheduleSetId,omitempty"`
}

type AgentScheduleBiddingPreferenceResponse struct {
	AgentScheduleBidPreferences []*AgentScheduleBiddingPreferencePriority `json:"agentScheduleBidPreferences,omitempty"`
	AssignedScheduleSetId       string                                    `json:"assignedScheduleSetId,omitempty"`
	Id                          string                                    `json:"id,omitempty"`
	OverriddenScheduleSetId     string                                    `json:"overriddenScheduleSetId,omitempty"`
	OverrideReason              string                                    `json:"overrideReason,omitempty"`
	SelfUri                     string                                    `json:"selfUri,omitempty"`
	Submitted                   bool                                      `json:"submitted,omitempty"`
}

type AgentScheduleBids struct {
	AgentScheduleBids []*AgentScheduleBid    `json:"agentScheduleBids,omitempty"`
	BusinessUnit      *BusinessUnitReference `json:"businessUnit,omitempty"`
	Id                string                 `json:"id,omitempty"`
	SelfUri           string                 `json:"selfUri,omitempty"`
}

type AgentScheduleShiftActivity struct {
	ActivityCategory   string `json:"activityCategory,omitempty"`
	LengthMinutes      int    `json:"lengthMinutes,omitempty"`
	StartOffsetMinutes int    `json:"startOffsetMinutes,omitempty"`
}

type AgentScheduleUnavailableTime struct {
	Notes    string       `json:"notes,omitempty"`
	TimeSpan *WfmTimeSpan `json:"timeSpan,omitempty"`
}

type AgentTimeOffRequestPatch struct {
	FullDayEarliestStartOffsetMinutes *ListWrapperInteger `json:"fullDayEarliestStartOffsetMinutes,omitempty"`
	FullDayLatestEndOffsetMinutes     *ListWrapperInteger `json:"fullDayLatestEndOffsetMinutes,omitempty"`
	MarkedAsRead                      bool                `json:"markedAsRead,omitempty"`
	Notes                             string              `json:"notes,omitempty"`
	Status                            string              `json:"status,omitempty"`
}

type AgentUpdateAlternativeShiftTradeRequest struct {
	Metadata   *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	ReviewNote string                      `json:"reviewNote,omitempty"`
	State      string                      `json:"state,omitempty"`
}

type AgentWorkPlan struct {
	ConstrainWeeklyPaidTime  bool                  `json:"constrainWeeklyPaidTime,omitempty"`
	FlexibleWeeklyPaidTime   bool                  `json:"flexibleWeeklyPaidTime,omitempty"`
	Id                       string                `json:"id,omitempty"`
	Name                     string                `json:"name,omitempty"`
	OptionalDays             *SetWrapperDayOfWeek  `json:"optionalDays,omitempty"`
	SelfUri                  string                `json:"selfUri,omitempty"`
	Shifts                   []*AgentWorkPlanShift `json:"shifts,omitempty"`
	WeeklyExactPaidMinutes   int                   `json:"weeklyExactPaidMinutes,omitempty"`
	WeeklyMaximumPaidMinutes int                   `json:"weeklyMaximumPaidMinutes,omitempty"`
	WeeklyMinimumPaidMinutes int                   `json:"weeklyMinimumPaidMinutes,omitempty"`
}

type AgentWorkPlanActivity struct {
	CountsAsPaidTime bool `json:"countsAsPaidTime,omitempty"`
	LengthMinutes    int  `json:"lengthMinutes,omitempty"`
}

type AgentWorkPlanBid struct {
	BidType                       string   `json:"bidType,omitempty"`
	BidWindowEndDate              string   `json:"bidWindowEndDate,omitempty"`
	BidWindowStartDate            string   `json:"bidWindowStartDate,omitempty"`
	EffectiveDate                 string   `json:"effectiveDate,omitempty"`
	Id                            string   `json:"id,omitempty"`
	Name                          string   `json:"name,omitempty"`
	SelfUri                       string   `json:"selfUri,omitempty"`
	Status                        string   `json:"status,omitempty"`
	WorkPlanFieldsVisibleToAgents []string `json:"workPlanFieldsVisibleToAgents,omitempty"`
}

type AgentWorkPlanBiddingPreference struct {
	Priority int                `json:"priority,omitempty"`
	WorkPlan *WorkPlanReference `json:"workPlan,omitempty"`
}

type AgentWorkPlanBiddingPreferenceRequest struct {
	Priority   int    `json:"priority,omitempty"`
	WorkPlanId string `json:"workPlanId,omitempty"`
}

type AgentWorkPlanBiddingPreferenceResponse struct {
	AgentWorkPlanBidPreferences []*AgentWorkPlanBiddingPreference `json:"agentWorkPlanBidPreferences,omitempty"`
	AssignedWorkPlan            *WorkPlanReference                `json:"assignedWorkPlan,omitempty"`
	Id                          string                            `json:"id,omitempty"`
	OverriddenWorkPlan          *WorkPlanReference                `json:"overriddenWorkPlan,omitempty"`
	OverrideReason              string                            `json:"overrideReason,omitempty"`
	SelfUri                     string                            `json:"selfUri,omitempty"`
	Submitted                   bool                              `json:"submitted,omitempty"`
}

type AgentWorkPlanBids struct {
	AgentWorkPlanBids []*AgentWorkPlanBid    `json:"agentWorkPlanBids,omitempty"`
	BusinessUnit      *BusinessUnitReference `json:"businessUnit,omitempty"`
	Id                string                 `json:"id,omitempty"`
	SelfUri           string                 `json:"selfUri,omitempty"`
}

type AgentWorkPlanListResponse struct {
	Entities       []*AgentWorkPlan         `json:"entities,omitempty"`
	ManagementUnit *ManagementUnitReference `json:"managementUnit,omitempty"`
}

type AgentWorkPlanShift struct {
	Activities                           []*AgentWorkPlanActivity `json:"activities,omitempty"`
	ConstrainLatestStopTime              bool                     `json:"constrainLatestStopTime,omitempty"`
	Days                                 *SetWrapperDayOfWeek     `json:"days,omitempty"`
	EarliestStartTimeMinutesFromMidnight int                      `json:"earliestStartTimeMinutesFromMidnight,omitempty"`
	EarliestStopTimeMinutesFromMidnight  int                      `json:"earliestStopTimeMinutesFromMidnight,omitempty"`
	ExactPaidTimeMinutes                 int                      `json:"exactPaidTimeMinutes,omitempty"`
	ExactStartTimeMinutesFromMidnight    int                      `json:"exactStartTimeMinutesFromMidnight,omitempty"`
	FlexiblePaidTime                     bool                     `json:"flexiblePaidTime,omitempty"`
	FlexibleStartTime                    bool                     `json:"flexibleStartTime,omitempty"`
	LatestStartTimeMinutesFromMidnight   int                      `json:"latestStartTimeMinutesFromMidnight,omitempty"`
	LatestStopTimeMinutesFromMidnight    int                      `json:"latestStopTimeMinutesFromMidnight,omitempty"`
	MaximumPaidTimeMinutes               int                      `json:"maximumPaidTimeMinutes,omitempty"`
	MinimumPaidTimeMinutes               int                      `json:"minimumPaidTimeMinutes,omitempty"`
}

type AgentWorkPlans struct {
	User                      *UserReference `json:"user,omitempty"`
	WorkPlanLookupKeysPerWeek []int          `json:"workPlanLookupKeysPerWeek,omitempty"`
}

type AgentsBidAssignedScheduleSetOverrideRequest struct {
	AgentScheduleSetOverrides []*AgentBidScheduleSetOverrideRequest `json:"agentScheduleSetOverrides,omitempty"`
}

type AgentsBidAssignedWorkPlanOverrideRequest struct {
	AgentWorkPlanOverrides []*AgentBidWorkPlanOverrideRequest `json:"agentWorkPlanOverrides,omitempty"`
}

type AgentsEffectiveScheduleSetResponse struct {
	EffectiveBids []*AgentEffectiveBid `json:"effectiveBids,omitempty"`
}

type AgentsIntegrationsListing struct {
	Entities []*AgentIntegrationsResponse `json:"entities,omitempty"`
}

type AgentsWorkPlansResponse struct {
	DownloadUrl string                   `json:"downloadUrl,omitempty"`
	Result      *MuAgentsWorkPlansResult `json:"result,omitempty"`
}

type AggregatedExportJobRequest struct {
	DateEnd          string   `json:"dateEnd,omitempty"`
	DateStart        string   `json:"dateStart,omitempty"`
	Delimiter        string   `json:"delimiter,omitempty"`
	Granularity      string   `json:"granularity,omitempty"`
	PlanningGroupIds []string `json:"planningGroupIds,omitempty"`
	TimeZone         string   `json:"timeZone,omitempty"`
}

type AggregatedExportSnapshotJobRequest struct {
	DateEnd          string   `json:"dateEnd,omitempty"`
	DateStart        string   `json:"dateStart,omitempty"`
	Delimiter        string   `json:"delimiter,omitempty"`
	Granularity      string   `json:"granularity,omitempty"`
	PlanningGroupIds []string `json:"planningGroupIds,omitempty"`
	SnapshotId       string   `json:"snapshotId,omitempty"`
	TimeZone         string   `json:"timeZone,omitempty"`
}

type AggregatedHistoricalExportJobResponse struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type AggregatedHistoricalExportJobStatus struct {
	DownloadUrl string                 `json:"downloadUrl,omitempty"`
	Error       *CsvExportErrorDetails `json:"error,omitempty"`
	Id          string                 `json:"id,omitempty"`
	SelfUri     string                 `json:"selfUri,omitempty"`
	Status      string                 `json:"status,omitempty"`
}

type AggregatedSessionExportJobResponse struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type AggregatedSessionExportJobStatus struct {
	DownloadUrl string                 `json:"downloadUrl,omitempty"`
	Error       *CsvExportErrorDetails `json:"error,omitempty"`
	Id          string                 `json:"id,omitempty"`
	SelfUri     string                 `json:"selfUri,omitempty"`
	Status      string                 `json:"status,omitempty"`
}

type AggregatedSnapshotExportJobResponse struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type AggregatedSnapshotExportJobStatus struct {
	DownloadUrl string                 `json:"downloadUrl,omitempty"`
	Error       *CsvExportErrorDetails `json:"error,omitempty"`
	Id          string                 `json:"id,omitempty"`
	SelfUri     string                 `json:"selfUri,omitempty"`
	Status      string                 `json:"status,omitempty"`
}

type AlternativeShiftAgentScheduledShift struct {
	Activities    []*BuAgentScheduleActivity `json:"activities,omitempty"`
	DayIndex      int                        `json:"dayIndex,omitempty"`
	LengthMinutes int                        `json:"lengthMinutes,omitempty"`
	ReferenceKey  string                     `json:"referenceKey,omitempty"`
	StartDate     string                     `json:"startDate,omitempty"`
}

type AlternativeShiftAsyncResponse struct {
	Job *AlternativeShiftJobReference `json:"job,omitempty"`
}

type AlternativeShiftBuSettingsResponse struct {
	EnabledGranularities       []string                    `json:"enabledGranularities,omitempty"`
	Metadata                   *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	MinMinutesBeforeStartTime  int                         `json:"minMinutesBeforeStartTime,omitempty"`
	RetainedActivityCategories []string                    `json:"retainedActivityCategories,omitempty"`
}

type AlternativeShiftBulkUpdateTradesResponseTemplate struct {
	Entities []*AlternativeShiftTradeBulkUpdateTemplateItem `json:"entities,omitempty"`
}

type AlternativeShiftJobReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	Status  string `json:"status,omitempty"`
	Type    string `json:"type,omitempty"`
}

type AlternativeShiftJobResponse struct {
	BulkUpdateTradesResults *AlternativeShiftBulkUpdateTradesResponseTemplate `json:"bulkUpdateTradesResults,omitempty"`
	DownloadUrl             string                                            `json:"downloadUrl,omitempty"`
	Error                   *ErrorBody                                        `json:"error,omitempty"`
	Id                      string                                            `json:"id,omitempty"`
	SelfUri                 string                                            `json:"selfUri,omitempty"`
	Status                  string                                            `json:"status,omitempty"`
	Type                    string                                            `json:"type,omitempty"`
	ViewOffersResults       *AlternativeShiftOffersViewResponseTemplate       `json:"viewOffersResults,omitempty"`
	ViewTradesResults       *AlternativeShiftTradesViewResponseTemplate       `json:"viewTradesResults,omitempty"`
}

type AlternativeShiftNotification struct {
	Granularity         string         `json:"granularity,omitempty"`
	Id                  string         `json:"id,omitempty"`
	InitiatingShiftDate string         `json:"initiatingShiftDate,omitempty"`
	InitiatingUser      *UserReference `json:"initiatingUser,omitempty"`
	NewState            string         `json:"newState,omitempty"`
	ReceivingShiftDate  string         `json:"receivingShiftDate,omitempty"`
	ReceivingUser       *UserReference `json:"receivingUser,omitempty"`
	SelfUri             string         `json:"selfUri,omitempty"`
	WeekDate            string         `json:"weekDate,omitempty"`
}

type AlternativeShiftOffersRequest struct {
	QueryWeekDate string                          `json:"queryWeekDate,omitempty"`
	Schedule      *AlternativeShiftScheduleLookup `json:"schedule,omitempty"`
}

type AlternativeShiftOffersViewResponseTemplate struct {
	AgentId          string                                 `json:"agentId,omitempty"`
	AlternativeDays  []*AlternativeShiftAgentScheduledShift `json:"alternativeDays,omitempty"`
	BusinessUnitId   string                                 `json:"businessUnitId,omitempty"`
	JobId            string                                 `json:"jobId,omitempty"`
	ManagementUnitId string                                 `json:"managementUnitId,omitempty"`
	OfferWeekDate    string                                 `json:"offerWeekDate,omitempty"`
	Schedule         *AlternativeShiftScheduleLookup        `json:"schedule,omitempty"`
	Shifts           []*AlternativeShiftAgentScheduledShift `json:"shifts,omitempty"`
}

type AlternativeShiftScheduleLookup struct {
	Id       string `json:"id,omitempty"`
	WeekDate string `json:"weekDate,omitempty"`
}

type AlternativeShiftSearchOffersRequest struct {
	AcceptableIntervals []string                        `json:"acceptableIntervals,omitempty"`
	InitiatingShift     *InitiatingAlternativeShift     `json:"initiatingShift,omitempty"`
	QueryWeekDate       string                          `json:"queryWeekDate,omitempty"`
	Schedule            *AlternativeShiftScheduleLookup `json:"schedule,omitempty"`
}

type AlternativeShiftTradeBulkUpdateTemplateItem struct {
	AdminDateReviewed string                      `json:"adminDateReviewed,omitempty"`
	AdminReviewedBy   *UserReference              `json:"adminReviewedBy,omitempty"`
	FailureReason     string                      `json:"failureReason,omitempty"`
	Metadata          *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	State             string                      `json:"state,omitempty"`
	TradeId           string                      `json:"tradeId,omitempty"`
}

type AlternativeShiftTradeListing struct {
	Entities []*AlternativeShiftTradeResponse `json:"entities,omitempty"`
}

type AlternativeShiftTradeResponse struct {
	AdminDateReviewed  string                                 `json:"adminDateReviewed,omitempty"`
	AdminReviewedBy    *UserReference                         `json:"adminReviewedBy,omitempty"`
	ExistingShifts     []*AlternativeShiftAgentScheduledShift `json:"existingShifts,omitempty"`
	ExpirationDate     string                                 `json:"expirationDate,omitempty"`
	Id                 string                                 `json:"id,omitempty"`
	ManagementUnit     *ManagementUnitReference               `json:"managementUnit,omitempty"`
	Metadata           *WfmVersionedEntityMetadata            `json:"metadata,omitempty"`
	OfferedShifts      []*AlternativeShiftAgentScheduledShift `json:"offeredShifts,omitempty"`
	ProcessingStatus   string                                 `json:"processingStatus,omitempty"`
	ReviewNote         string                                 `json:"reviewNote,omitempty"`
	Schedule           *AlternativeShiftScheduleLookup        `json:"schedule,omitempty"`
	SelfUri            string                                 `json:"selfUri,omitempty"`
	ShiftOfferJobId    string                                 `json:"shiftOfferJobId,omitempty"`
	State              string                                 `json:"state,omitempty"`
	SystemDateReviewed string                                 `json:"systemDateReviewed,omitempty"`
	User               *UserReference                         `json:"user,omitempty"`
	Violations         []string                               `json:"violations,omitempty"`
	WeekDate           string                                 `json:"weekDate,omitempty"`
}

type AlternativeShiftTradesViewResponseTemplate struct {
	Entities []*AlternativeShiftTradeResponse `json:"entities,omitempty"`
}

type AssignedAgentDetails struct {
	EndDate string `json:"endDate,omitempty"`
	Id      string `json:"id,omitempty"`
}

type AsyncForecastOperationResult struct {
	OperationId string               `json:"operationId,omitempty"`
	Progress    int                  `json:"progress,omitempty"`
	Result      *BuShortTermForecast `json:"result,omitempty"`
	Status      string               `json:"status,omitempty"`
}

type AsyncIntradayResponse struct {
	OperationId string              `json:"operationId,omitempty"`
	Result      *BuIntradayResponse `json:"result,omitempty"`
	Status      string              `json:"status,omitempty"`
}

type AvailabilityRange struct {
	EarliestStartMinutesFromMidnight int `json:"earliestStartMinutesFromMidnight,omitempty"`
	LatestEndMinutesFromMidnight     int `json:"latestEndMinutesFromMidnight,omitempty"`
}

type AvailableTimeOffRange struct {
	AvailableMinutesPerInterval   []int                  `json:"availableMinutesPerInterval,omitempty"`
	Granularity                   string                 `json:"granularity,omitempty"`
	StartDate                     string                 `json:"startDate,omitempty"`
	TimeOffLimit                  *TimeOffLimitReference `json:"timeOffLimit,omitempty"`
	WaitlistEnabled               bool                   `json:"waitlistEnabled,omitempty"`
	WaitlistedRequestsPerInterval []int                  `json:"waitlistedRequestsPerInterval,omitempty"`
}

type AvailableTimeOffRequest struct {
	ActivityCodeId         string            `json:"activityCodeId,omitempty"`
	DateRanges             []*LocalDateRange `json:"dateRanges,omitempty"`
	SupportedGranularities []string          `json:"supportedGranularities,omitempty"`
}

type AvailableTimeOffResponse struct {
	Values []*AvailableTimeOffRange `json:"values,omitempty"`
}

type BidGroupScheduleSet struct {
	ShiftSets []*ShiftSet `json:"shiftSets,omitempty"`
}

type BidGroupWorkPlanRequest struct {
	AgentCountRange     *AgentCountRange `json:"agentCountRange,omitempty"`
	OverrideAgentCount  int              `json:"overrideAgentCount,omitempty"`
	SuggestedAgentCount int              `json:"suggestedAgentCount,omitempty"`
	WorkPlanId          string           `json:"workPlanId,omitempty"`
}

type BidGroupWorkPlanResponse struct {
	AgentCountRange     *AgentCountRange         `json:"agentCountRange,omitempty"`
	Id                  string                   `json:"id,omitempty"`
	ManagementUnit      *ManagementUnitReference `json:"managementUnit,omitempty"`
	OverrideAgentCount  int                      `json:"overrideAgentCount,omitempty"`
	SelfUri             string                   `json:"selfUri,omitempty"`
	SuggestedAgentCount int                      `json:"suggestedAgentCount,omitempty"`
}

type BidGroupWorkPlanRotationRequest struct {
	AgentCount         int    `json:"agentCount,omitempty"`
	WorkPlanRotationId string `json:"workPlanRotationId,omitempty"`
}

type BidGroupWorkPlanRotationResponse struct {
	AgentCount     int                      `json:"agentCount,omitempty"`
	Id             string                   `json:"id,omitempty"`
	ManagementUnit *ManagementUnitReference `json:"managementUnit,omitempty"`
	SelfUri        string                   `json:"selfUri,omitempty"`
}

type BuAbandonRate struct {
	Include bool `json:"include,omitempty"`
	Percent int  `json:"percent,omitempty"`
}

type BuActivitySettingsRequest struct {
	DefaultActivityCodeId string `json:"defaultActivityCodeId,omitempty"`
}

type BuActivitySettingsResponse struct {
	DefaultActivityCode *ActivityCodeReference `json:"defaultActivityCode,omitempty"`
}

type BuAdherenceAdjustmentsQueryJob struct {
	DownloadUrl string                       `json:"downloadUrl,omitempty"`
	Error       *ErrorBody                   `json:"error,omitempty"`
	Id          string                       `json:"id,omitempty"`
	Result      *AdherenceAdjustmentsListing `json:"result,omitempty"`
	SelfUri     string                       `json:"selfUri,omitempty"`
	Status      string                       `json:"status,omitempty"`
}

type BuAdherenceAdjustmentsQueryJobsReference struct {
	CreatedDate string `json:"createdDate,omitempty"`
	Id          string `json:"id,omitempty"`
	SelfUri     string `json:"selfUri,omitempty"`
	Status      string `json:"status,omitempty"`
}

type BuAdherenceAdjustmentsQueryJobsReferenceListing struct {
	Entities []*BuAdherenceAdjustmentsQueryJobsReference `json:"entities,omitempty"`
}

type BuAdherenceAdjustmentsSettings struct {
	Metadata                      *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	SubmissionRangeConstraintDays int                         `json:"submissionRangeConstraintDays,omitempty"`
}

type BuAgentScheduleActivity struct {
	ActivityCodeId            string `json:"activityCodeId,omitempty"`
	Description               string `json:"description,omitempty"`
	ExternalActivityId        string `json:"externalActivityId,omitempty"`
	ExternalActivityType      string `json:"externalActivityType,omitempty"`
	LengthMinutes             int    `json:"lengthMinutes,omitempty"`
	Paid                      bool   `json:"paid,omitempty"`
	PayableMinutes            int    `json:"payableMinutes,omitempty"`
	StartDate                 string `json:"startDate,omitempty"`
	TimeOffRequestId          string `json:"timeOffRequestId,omitempty"`
	TimeOffRequestSyncVersion int    `json:"timeOffRequestSyncVersion,omitempty"`
}

type BuAgentScheduleHistoryChange struct {
	Deletes               *BuAgentScheduleHistoryDeletedChange  `json:"deletes,omitempty"`
	FullDayTimeOffMarkers []*BuFullDayTimeOffMarker             `json:"fullDayTimeOffMarkers,omitempty"`
	Metadata              *BuAgentScheduleHistoryChangeMetadata `json:"metadata,omitempty"`
	Shifts                []*BuAgentScheduleShift               `json:"shifts,omitempty"`
}

type BuAgentScheduleHistoryChangeMetadata struct {
	DateModified string         `json:"dateModified,omitempty"`
	ModifiedBy   *UserReference `json:"modifiedBy,omitempty"`
}

type BuAgentScheduleHistoryDeletedChange struct {
	AgentSchedule             bool     `json:"agentSchedule,omitempty"`
	FullDayTimeOffMarkerDates []string `json:"fullDayTimeOffMarkerDates,omitempty"`
	ShiftIds                  []string `json:"shiftIds,omitempty"`
}

type BuAgentScheduleHistoryDroppedChange struct {
	Deletes                   *BuAgentScheduleHistoryDeletedChange  `json:"deletes,omitempty"`
	FullDayTimeOffMarkerDates []string                              `json:"fullDayTimeOffMarkerDates,omitempty"`
	Metadata                  *BuAgentScheduleHistoryChangeMetadata `json:"metadata,omitempty"`
	ShiftIds                  []string                              `json:"shiftIds,omitempty"`
}

type BuAgentScheduleHistoryResponse struct {
	BasePublishedSchedule   *BuAgentScheduleHistoryChange          `json:"basePublishedSchedule,omitempty"`
	Changes                 []*BuAgentScheduleHistoryChange        `json:"changes,omitempty"`
	DroppedChanges          []*BuAgentScheduleHistoryDroppedChange `json:"droppedChanges,omitempty"`
	PriorPublishedSchedules []*BuScheduleReference                 `json:"priorPublishedSchedules,omitempty"`
}

type BuAgentSchedulePublishedScheduleReference struct {
	Id        string `json:"id,omitempty"`
	SelfUri   string `json:"selfUri,omitempty"`
	WeekCount int    `json:"weekCount,omitempty"`
	WeekDate  string `json:"weekDate,omitempty"`
}

type BuAgentScheduleQueryResponse struct {
	FullDayTimeOffMarkers []*BuFullDayTimeOffMarker   `json:"fullDayTimeOffMarkers,omitempty"`
	Metadata              *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	Shifts                []*BuAgentScheduleShift     `json:"shifts,omitempty"`
	User                  *UserReference              `json:"user,omitempty"`
	WorkPlan              *WorkPlanReference          `json:"workPlan,omitempty"`
	WorkPlansPerWeek      []*WorkPlanReference        `json:"workPlansPerWeek,omitempty"`
}

type BuAgentScheduleRescheduleResponse struct {
	FullDayTimeOffMarkers []*BuFullDayTimeOffMarker `json:"fullDayTimeOffMarkers,omitempty"`
	Shifts                []*BuAgentScheduleShift   `json:"shifts,omitempty"`
	User                  *UserReference            `json:"user,omitempty"`
	WorkPlan              *WorkPlanReference        `json:"workPlan,omitempty"`
	WorkPlansPerWeek      []*WorkPlanReference      `json:"workPlansPerWeek,omitempty"`
}

type BuAgentScheduleSearchResponse struct {
	FullDayTimeOffMarkers []*BuFullDayTimeOffMarker `json:"fullDayTimeOffMarkers,omitempty"`
	Shifts                []*BuAgentScheduleShift   `json:"shifts,omitempty"`
	User                  *UserReference            `json:"user,omitempty"`
	WorkPlansPerWeek      []*WorkPlanReference      `json:"workPlansPerWeek,omitempty"`
}

type BuAgentScheduleShift struct {
	Activities      []*BuAgentScheduleActivity `json:"activities,omitempty"`
	Id              string                     `json:"id,omitempty"`
	LengthMinutes   int                        `json:"lengthMinutes,omitempty"`
	ManuallyEdited  bool                       `json:"manuallyEdited,omitempty"`
	Schedule        *BuScheduleReference       `json:"schedule,omitempty"`
	StartDate       string                     `json:"startDate,omitempty"`
	WorkPlanId      string                     `json:"workPlanId,omitempty"`
	WorkPlanShiftId string                     `json:"workPlanShiftId,omitempty"`
}

type BuAgentScheduleShiftRequest struct {
	Activities      []*BuAgentScheduleActivity `json:"activities,omitempty"`
	Id              string                     `json:"id,omitempty"`
	LengthMinutes   int                        `json:"lengthMinutes,omitempty"`
	ManuallyEdited  bool                       `json:"manuallyEdited,omitempty"`
	Schedule        *BuScheduleReference       `json:"schedule,omitempty"`
	StartDate       string                     `json:"startDate,omitempty"`
	WorkPlanId      *ValueWrapperString        `json:"workPlanId,omitempty"`
	WorkPlanShiftId *ValueWrapperString        `json:"workPlanShiftId,omitempty"`
}

type BuAgentScheduleUpdate struct {
	ShiftStartDates []string `json:"shiftStartDates,omitempty"`
	Type            string   `json:"type,omitempty"`
}

type BuAgentSchedulesQueryResponse struct {
	AgentSchedules       []*BuAgentScheduleQueryResponse `json:"agentSchedules,omitempty"`
	BusinessUnitTimeZone string                          `json:"businessUnitTimeZone,omitempty"`
}

type BuAgentSchedulesSearchResponseBuAgentScheduleSearchResponse struct {
	AgentSchedules       []*BuAgentScheduleSearchResponse             `json:"agentSchedules,omitempty"`
	BusinessUnitTimeZone string                                       `json:"businessUnitTimeZone,omitempty"`
	PublishedSchedules   []*BuAgentSchedulePublishedScheduleReference `json:"publishedSchedules,omitempty"`
}

type BuAlternativeShiftJobResponse struct {
	BulkUpdateTradesResults *AlternativeShiftBulkUpdateTradesResponseTemplate `json:"bulkUpdateTradesResults,omitempty"`
	DownloadUrl             string                                            `json:"downloadUrl,omitempty"`
	Error                   *ErrorBody                                        `json:"error,omitempty"`
	Id                      string                                            `json:"id,omitempty"`
	SelfUri                 string                                            `json:"selfUri,omitempty"`
	Status                  string                                            `json:"status,omitempty"`
	Type                    string                                            `json:"type,omitempty"`
	ViewOffersResults       *AlternativeShiftOffersViewResponseTemplate       `json:"viewOffersResults,omitempty"`
	ViewTradesResults       *AlternativeShiftTradesViewResponseTemplate       `json:"viewTradesResults,omitempty"`
}

type BuAsyncAgentSchedulesQueryResponse struct {
	DownloadUrl string                         `json:"downloadUrl,omitempty"`
	OperationId string                         `json:"operationId,omitempty"`
	Progress    int                            `json:"progress,omitempty"`
	Result      *BuAgentSchedulesQueryResponse `json:"result,omitempty"`
	Status      string                         `json:"status,omitempty"`
}

type BuAsyncAgentSchedulesSearchResponse struct {
	DownloadUrl string                                                       `json:"downloadUrl,omitempty"`
	OperationId string                                                       `json:"operationId,omitempty"`
	Progress    int                                                          `json:"progress,omitempty"`
	Result      *BuAgentSchedulesSearchResponseBuAgentScheduleSearchResponse `json:"result,omitempty"`
	Status      string                                                       `json:"status,omitempty"`
}

type BuAsyncScheduleResponse struct {
	OperationId string              `json:"operationId,omitempty"`
	Result      *BuScheduleMetadata `json:"result,omitempty"`
	Status      string              `json:"status,omitempty"`
}

type BuAsyncScheduleRunResponse struct {
	OperationId string         `json:"operationId,omitempty"`
	Result      *BuScheduleRun `json:"result,omitempty"`
	Status      string         `json:"status,omitempty"`
}

type BuAverageSpeedOfAnswer struct {
	Include bool `json:"include,omitempty"`
	Seconds int  `json:"seconds,omitempty"`
}

type BuConvertTimeOffGranularityLimitJobListing struct {
	Entities []*BuConvertTimeOffLimitGranularityJobResponse `json:"entities,omitempty"`
}

type BuConvertTimeOffLimitGranularityJobProgress struct {
	DateEarliestComplete string `json:"dateEarliestComplete,omitempty"`
	DateLatestComplete   string `json:"dateLatestComplete,omitempty"`
	NumberOfDaysComplete int    `json:"numberOfDaysComplete,omitempty"`
	PercentageComplete   int    `json:"percentageComplete,omitempty"`
}

type BuConvertTimeOffLimitGranularityJobRequest struct {
	FullDayTimeOffStartTime string `json:"fullDayTimeOffStartTime,omitempty"`
	Granularity             string `json:"granularity,omitempty"`
}

type BuConvertTimeOffLimitGranularityJobResponse struct {
	Error        *ErrorBody                                   `json:"error,omitempty"`
	Id           string                                       `json:"id,omitempty"`
	Progress     *BuConvertTimeOffLimitGranularityJobProgress `json:"progress,omitempty"`
	SelfUri      string                                       `json:"selfUri,omitempty"`
	Status       string                                       `json:"status,omitempty"`
	TimeOffLimit *BuTimeOffLimitReference                     `json:"timeOffLimit,omitempty"`
}

type BuCopyScheduleRequest struct {
	Description     string `json:"description,omitempty"`
	IncludeForecast bool   `json:"includeForecast,omitempty"`
	WeekDate        string `json:"weekDate,omitempty"`
}

type BuCreateBlankScheduleRequest struct {
	Description       string                        `json:"description,omitempty"`
	ShortTermForecast *BuShortTermForecastReference `json:"shortTermForecast,omitempty"`
	WeekCount         int                           `json:"weekCount,omitempty"`
}

type BuCreateTimeOffLimitRequest struct {
	FullDayTimeOffStartTime string `json:"fullDayTimeOffStartTime,omitempty"`
	Granularity             string `json:"granularity,omitempty"`
	ManagementUnitId        string `json:"managementUnitId,omitempty"`
	StaffingGroupId         string `json:"staffingGroupId,omitempty"`
}

type BuCreateTimeOffPlanRequest struct {
	ActivityCodeIds                     []string                                    `json:"activityCodeIds,omitempty"`
	AutoApprovalRule                    string                                      `json:"autoApprovalRule,omitempty"`
	AutoPublishApprovedTimeOffRequests  bool                                        `json:"autoPublishApprovedTimeOffRequests,omitempty"`
	BusinessUnitAssociation             *CreateTimeOffPlanBusinessUnitAssociation   `json:"businessUnitAssociation,omitempty"`
	CountAgainstTimeOffLimits           bool                                        `json:"countAgainstTimeOffLimits,omitempty"`
	DaysBeforeStartToExpireFromWaitlist int                                         `json:"daysBeforeStartToExpireFromWaitlist,omitempty"`
	Enabled                             bool                                        `json:"enabled,omitempty"`
	HrisTimeOffType                     *HrisTimeOffType                            `json:"hrisTimeOffType,omitempty"`
	ManagementUnitAssociation           *CreateTimeOffPlanManagementUnitAssociation `json:"managementUnitAssociation,omitempty"`
	Name                                string                                      `json:"name,omitempty"`
	OverrideDates                       []*OverrideDate                             `json:"overrideDates,omitempty"`
	RestrictedActivityCodeIds           []string                                    `json:"restrictedActivityCodeIds,omitempty"`
}

type BuCurrentAgentScheduleSearchResponse struct {
	AgentSchedules       []*BuScheduleSearchAgentScheduleResponse     `json:"agentSchedules,omitempty"`
	BusinessUnitTimeZone string                                       `json:"businessUnitTimeZone,omitempty"`
	EndDate              string                                       `json:"endDate,omitempty"`
	PublishedSchedules   []*BuAgentSchedulePublishedScheduleReference `json:"publishedSchedules,omitempty"`
	StartDate            string                                       `json:"startDate,omitempty"`
	Updates              []*BuAgentScheduleUpdate                     `json:"updates,omitempty"`
	VisibilityRange      *ScheduleVisibilityRange                     `json:"visibilityRange,omitempty"`
}

type BuForecastGenerationPlanningGroupResult struct {
	MetricResults   []*BuForecastTimeSeriesResult `json:"metricResults,omitempty"`
	PlanningGroupId string                        `json:"planningGroupId,omitempty"`
}

type BuForecastGenerationResult struct {
	PlanningGroupResults []*BuForecastGenerationPlanningGroupResult `json:"planningGroupResults,omitempty"`
}

type BuForecastModificationResponse struct {
	DisplayGranularity   string                                        `json:"displayGranularity,omitempty"`
	Enabled              bool                                          `json:"enabled,omitempty"`
	EndIntervalIndex     int                                           `json:"endIntervalIndex,omitempty"`
	Granularity          string                                        `json:"granularity,omitempty"`
	LegacyMetric         string                                        `json:"legacyMetric,omitempty"`
	Metric               string                                        `json:"metric,omitempty"`
	PlanningGroupIds     []string                                      `json:"planningGroupIds,omitempty"`
	SecondaryGranularity string                                        `json:"secondaryGranularity,omitempty"`
	SecondaryValues      []*WfmForecastModificationIntervalOffsetValue `json:"secondaryValues,omitempty"`
	StartIntervalIndex   int                                           `json:"startIntervalIndex,omitempty"`
	Type                 string                                        `json:"type,omitempty"`
	Value                float64                                       `json:"value,omitempty"`
	Values               []*WfmForecastModificationIntervalOffsetValue `json:"values,omitempty"`
}

type BuForecastResult struct {
	PlanningGroups     []*ForecastPlanningGroupData `json:"planningGroups,omitempty"`
	ReferenceStartDate string                       `json:"referenceStartDate,omitempty"`
	WeekCount          int                          `json:"weekCount,omitempty"`
	WeekNumber         int                          `json:"weekNumber,omitempty"`
}

type BuForecastResultResponse struct {
	DownloadUrl string            `json:"downloadUrl,omitempty"`
	Result      *BuForecastResult `json:"result,omitempty"`
}

type BuForecastStaffingRequirementsResult struct {
	DownloadUrl                       string                                   `json:"downloadUrl,omitempty"`
	DownloadUrlExpirationDate         string                                   `json:"downloadUrlExpirationDate,omitempty"`
	PlanningGroupStaffingRequirements []*StaffingRequirementsPlanningGroupData `json:"planningGroupStaffingRequirements,omitempty"`
	WeekNumber                        int                                      `json:"weekNumber,omitempty"`
}

type BuForecastStaffingRequirementsResultResponse struct {
	BusinessUnitId        string                                  `json:"businessUnitId,omitempty"`
	Forecast              *BuShortTermForecastReference           `json:"forecast,omitempty"`
	IntervalLengthMinutes int                                     `json:"intervalLengthMinutes,omitempty"`
	ReferenceStartDate    string                                  `json:"referenceStartDate,omitempty"`
	Results               []*BuForecastStaffingRequirementsResult `json:"results,omitempty"`
	State                 string                                  `json:"state,omitempty"`
	WeekCount             int                                     `json:"weekCount,omitempty"`
}

type BuForecastTimeSeriesResult struct {
	ForecastType      string `json:"forecastType,omitempty"`
	ForecastingMethod string `json:"forecastingMethod,omitempty"`
	Metric            string `json:"metric,omitempty"`
}

type BuFullDayTimeOffMarker struct {
	ActivityCodeId            string `json:"activityCodeId,omitempty"`
	BusinessUnitDate          string `json:"businessUnitDate,omitempty"`
	Delete                    bool   `json:"delete,omitempty"`
	Description               string `json:"description,omitempty"`
	EndOffsetMinutes          int    `json:"endOffsetMinutes,omitempty"`
	LengthMinutes             int    `json:"lengthMinutes,omitempty"`
	Paid                      bool   `json:"paid,omitempty"`
	PayableMinutes            int    `json:"payableMinutes,omitempty"`
	StartOffsetMinutes        int    `json:"startOffsetMinutes,omitempty"`
	TimeOffRequestId          string `json:"timeOffRequestId,omitempty"`
	TimeOffRequestSyncVersion int    `json:"timeOffRequestSyncVersion,omitempty"`
}

type BuGenerateScheduleRequest struct {
	Description       string                        `json:"description,omitempty"`
	Options           *SchedulingOptionsRequest     `json:"options,omitempty"`
	ShortTermForecast *BuShortTermForecastReference `json:"shortTermForecast,omitempty"`
	WeekCount         int                           `json:"weekCount,omitempty"`
}

type BuGetCurrentAgentScheduleRequest struct {
	EndDate   string `json:"endDate,omitempty"`
	StartDate string `json:"startDate,omitempty"`
}

type BuHeadcountForecastBuPlanningGroupHeadcountForecastResult struct {
	Entities           []*BuPlanningGroupHeadcountForecastResult `json:"entities,omitempty"`
	ReferenceStartDate string                                    `json:"referenceStartDate,omitempty"`
}

type BuHeadcountForecastBuPlanningGroupHeadcountForecastUploadSchema struct {
	Entities           []*BuPlanningGroupHeadcountForecastUploadSchema `json:"entities,omitempty"`
	ReferenceStartDate string                                          `json:"referenceStartDate,omitempty"`
}

type BuHeadcountForecastResponse struct {
	DownloadUrl string                                                     `json:"downloadUrl,omitempty"`
	Result      *BuHeadcountForecastBuPlanningGroupHeadcountForecastResult `json:"result,omitempty"`
}

type BuImportAgentScheduleUploadSchema struct {
	FullDayTimeOffMarkers []*BuFullDayTimeOffMarker      `json:"fullDayTimeOffMarkers,omitempty"`
	Shifts                []*BuAgentScheduleShiftRequest `json:"shifts,omitempty"`
	UserId                string                         `json:"userId,omitempty"`
	WorkPlanId            *ValueWrapperString            `json:"workPlanId,omitempty"`
	WorkPlanIdsPerWeek    *ListWrapperString             `json:"workPlanIdsPerWeek,omitempty"`
}

type BuImportShortTermForecastSchema struct {
	CanUseForScheduling    bool                                 `json:"canUseForScheduling,omitempty"`
	Description            string                               `json:"description,omitempty"`
	LongTermPlanningGroups []*LongTermForecastPlanningGroupData `json:"longTermPlanningGroups,omitempty"`
	PlanningGroups         []*ForecastPlanningGroupData         `json:"planningGroups,omitempty"`
	WeekCount              int                                  `json:"weekCount,omitempty"`
}

type BuImportTimeOffLimitValue struct {
	ImportDateTime string `json:"importDateTime,omitempty"`
	ImportMinutes  int    `json:"importMinutes,omitempty"`
}

type BuImportTimeOffLimitValuesRequest struct {
	UploadKey string `json:"uploadKey,omitempty"`
}

type BuImportTimeOffLimitValuesSchema struct {
	LimitValues []*BuImportTimeOffLimitValue `json:"limitValues,omitempty"`
	Metadata    *WfmVersionedEntityMetadata  `json:"metadata,omitempty"`
}

type BuImportTimeOffLimitValuesUploadResponse struct {
	Headers          map[string]any                    `json:"headers,omitempty"`
	UploadBodySchema *BuImportTimeOffLimitValuesSchema `json:"uploadBodySchema,omitempty"`
	UploadKey        string                            `json:"uploadKey,omitempty"`
	Url              string                            `json:"url,omitempty"`
}

type BuIntradayDataGroup struct {
	ForecastDataPerInterval              []*BuIntradayForecastData            `json:"forecastDataPerInterval,omitempty"`
	ForecastDataSummary                  *BuIntradayForecastData              `json:"forecastDataSummary,omitempty"`
	MediaType                            string                               `json:"mediaType,omitempty"`
	PerformancePredictionDataPerInterval []*IntradayPerformancePredictionData `json:"performancePredictionDataPerInterval,omitempty"`
	PerformancePredictionDataSummary     *IntradayPerformancePredictionData   `json:"performancePredictionDataSummary,omitempty"`
	ScheduleDataPerInterval              []*BuIntradayScheduleData            `json:"scheduleDataPerInterval,omitempty"`
	ScheduleDataSummary                  *BuIntradayScheduleData              `json:"scheduleDataSummary,omitempty"`
}

type BuIntradayForecastData struct {
	AverageHandleTimeSeconds float64 `json:"averageHandleTimeSeconds,omitempty"`
	Offered                  float64 `json:"offered,omitempty"`
}

type BuIntradayResponse struct {
	Categories            []string                      `json:"categories,omitempty"`
	EndDate               string                        `json:"endDate,omitempty"`
	IntervalLengthMinutes int                           `json:"intervalLengthMinutes,omitempty"`
	IntradayDataGroupings []*BuIntradayDataGroup        `json:"intradayDataGroupings,omitempty"`
	NoDataReason          string                        `json:"noDataReason,omitempty"`
	Schedule              *BuScheduleReference          `json:"schedule,omitempty"`
	ShortTermForecast     *BuShortTermForecastReference `json:"shortTermForecast,omitempty"`
	StartDate             string                        `json:"startDate,omitempty"`
}

type BuIntradayScheduleData struct {
	OnQueueTimeSeconds int64 `json:"onQueueTimeSeconds,omitempty"`
}

type BuListAlternativeShiftTradesResponse struct {
	Job    *BuAlternativeShiftJobResponse `json:"job,omitempty"`
	Result *AlternativeShiftTradeListing  `json:"result,omitempty"`
}

type BuManagementUnitScheduleSummary struct {
	AgentCount     int                      `json:"agentCount,omitempty"`
	Agents         []*UserReference         `json:"agents,omitempty"`
	EndDate        string                   `json:"endDate,omitempty"`
	ManagementUnit *ManagementUnitReference `json:"managementUnit,omitempty"`
	StartDate      string                   `json:"startDate,omitempty"`
}

type BuNotificationSettingsRequest struct {
	Scheduling *BuScheduleNotificationsSettingsRequest `json:"scheduling,omitempty"`
}

type BuNotificationSettingsResponse struct {
	Scheduling *BuScheduleNotificationsSettingsResponse `json:"scheduling,omitempty"`
}

type BuPlanningGroupHeadcountForecastResult struct {
	PlanningGroup                       *PlanningGroupReference `json:"planningGroup,omitempty"`
	RequiredPerInterval                 []float64               `json:"requiredPerInterval,omitempty"`
	RequiredWithoutShrinkagePerInterval []float64               `json:"requiredWithoutShrinkagePerInterval,omitempty"`
}

type BuPlanningGroupHeadcountForecastUploadSchema struct {
	PlanningGroupId                     string    `json:"planningGroupId,omitempty"`
	RequiredPerInterval                 []float64 `json:"requiredPerInterval,omitempty"`
	RequiredWithoutShrinkagePerInterval []float64 `json:"requiredWithoutShrinkagePerInterval,omitempty"`
}

type BuQueryAdherenceAdjustmentsRequest struct {
	EndDate           string   `json:"endDate,omitempty"`
	ManagementUnitIds []string `json:"managementUnitIds,omitempty"`
	ReasonCodeIds     []string `json:"reasonCodeIds,omitempty"`
	StartDate         string   `json:"startDate,omitempty"`
	Statuses          []string `json:"statuses,omitempty"`
	UserIds           []string `json:"userIds,omitempty"`
}

type BuQueryAdherenceExplanationsRequest struct {
	AgentIds          []string `json:"agentIds,omitempty"`
	EndDate           string   `json:"endDate,omitempty"`
	ManagementUnitIds []string `json:"managementUnitIds,omitempty"`
	StartDate         string   `json:"startDate,omitempty"`
}

type BuQueryAdherenceExplanationsResponse struct {
	DownloadUrl string                                      `json:"downloadUrl,omitempty"`
	Job         *AdherenceExplanationJobReference           `json:"job,omitempty"`
	Result      *AdherenceExplanationListingBuQueryResponse `json:"result,omitempty"`
}

type BuQueryAgentSchedulesRequest struct {
	ManagementUnitId string   `json:"managementUnitId,omitempty"`
	TeamIds          []string `json:"teamIds,omitempty"`
	UserIds          []string `json:"userIds,omitempty"`
}

type BuRescheduleAgentScheduleResult struct {
	DownloadResult *MuRescheduleResultWrapper `json:"downloadResult,omitempty"`
	DownloadUrl    string                     `json:"downloadUrl,omitempty"`
	ManagementUnit *ManagementUnitReference   `json:"managementUnit,omitempty"`
}

type BuRescheduleRequest struct {
	ActivityCodeIds                 []string `json:"activityCodeIds,omitempty"`
	ActivitySmoothingType           string   `json:"activitySmoothingType,omitempty"`
	AgentIds                        []string `json:"agentIds,omitempty"`
	DoNotChangeDailyPaidTime        bool     `json:"doNotChangeDailyPaidTime,omitempty"`
	DoNotChangeManuallyEditedShifts bool     `json:"doNotChangeManuallyEditedShifts,omitempty"`
	DoNotChangeShiftStartTimes      bool     `json:"doNotChangeShiftStartTimes,omitempty"`
	DoNotChangeWeeklyPaidTime       bool     `json:"doNotChangeWeeklyPaidTime,omitempty"`
	EndDate                         string   `json:"endDate,omitempty"`
	InduceScheduleVariability       bool     `json:"induceScheduleVariability,omitempty"`
	ManagementUnitIds               []string `json:"managementUnitIds,omitempty"`
	StartDate                       string   `json:"startDate,omitempty"`
	UseUnavailableTimesSnapshot     bool     `json:"useUnavailableTimesSnapshot,omitempty"`
}

type BuRescheduleResult struct {
	AgentSchedules               []*BuRescheduleAgentScheduleResult                         `json:"agentSchedules,omitempty"`
	GenerationResults            *ScheduleGenerationResult                                  `json:"generationResults,omitempty"`
	GenerationResultsDownloadUrl string                                                     `json:"generationResultsDownloadUrl,omitempty"`
	HeadcountForecast            *BuHeadcountForecastBuPlanningGroupHeadcountForecastResult `json:"headcountForecast,omitempty"`
	HeadcountForecastDownloadUrl string                                                     `json:"headcountForecastDownloadUrl,omitempty"`
}

type BuScheduleListItem struct {
	Description       string                           `json:"description,omitempty"`
	GenerationResults *ScheduleGenerationResultSummary `json:"generationResults,omitempty"`
	Id                string                           `json:"id,omitempty"`
	Metadata          *WfmVersionedEntityMetadata      `json:"metadata,omitempty"`
	Published         bool                             `json:"published,omitempty"`
	SelfUri           string                           `json:"selfUri,omitempty"`
	ShortTermForecast *BuShortTermForecastReference    `json:"shortTermForecast,omitempty"`
	WeekCount         int                              `json:"weekCount,omitempty"`
	WeekDate          string                           `json:"weekDate,omitempty"`
}

type BuScheduleListing struct {
	Entities []*BuScheduleListItem `json:"entities,omitempty"`
}

type BuScheduleMetadata struct {
	Description       string                             `json:"description,omitempty"`
	GenerationResults *ScheduleGenerationResultSummary   `json:"generationResults,omitempty"`
	Id                string                             `json:"id,omitempty"`
	ManagementUnits   []*BuManagementUnitScheduleSummary `json:"managementUnits,omitempty"`
	Metadata          *WfmVersionedEntityMetadata        `json:"metadata,omitempty"`
	Published         bool                               `json:"published,omitempty"`
	SelfUri           string                             `json:"selfUri,omitempty"`
	ShortTermForecast *BuShortTermForecastReference      `json:"shortTermForecast,omitempty"`
	WeekCount         int                                `json:"weekCount,omitempty"`
	WeekDate          string                             `json:"weekDate,omitempty"`
}

type BuScheduleNotificationsCategorySettings struct {
	ActivityCategory      string `json:"activityCategory,omitempty"`
	EarlyReminderEnabled  bool   `json:"earlyReminderEnabled,omitempty"`
	OnTimeReminderEnabled bool   `json:"onTimeReminderEnabled,omitempty"`
}

type BuScheduleNotificationsSettingsRequest struct {
	ActivityCategorySettings []*BuScheduleNotificationsCategorySettings `json:"activityCategorySettings,omitempty"`
	EarlyReminderMinutes     int                                        `json:"earlyReminderMinutes,omitempty"`
}

type BuScheduleNotificationsSettingsResponse struct {
	ActivityCategorySettings []*BuScheduleNotificationsCategorySettings `json:"activityCategorySettings,omitempty"`
	EarlyReminderMinutes     int                                        `json:"earlyReminderMinutes,omitempty"`
}

type BuScheduleReference struct {
	Id       string `json:"id,omitempty"`
	SelfUri  string `json:"selfUri,omitempty"`
	WeekDate string `json:"weekDate,omitempty"`
}

type BuScheduleReferenceForMuRoute struct {
	BusinessUnit *BusinessUnitReference `json:"businessUnit,omitempty"`
	Id           string                 `json:"id,omitempty"`
	SelfUri      string                 `json:"selfUri,omitempty"`
	WeekDate     string                 `json:"weekDate,omitempty"`
}

type BuScheduleRun struct {
	Id                           string                           `json:"id,omitempty"`
	IntradayRescheduling         bool                             `json:"intradayRescheduling,omitempty"`
	MessageCount                 int                              `json:"messageCount,omitempty"`
	MessageSeverityCounts        []*SchedulerMessageSeverityCount `json:"messageSeverityCounts,omitempty"`
	PercentComplete              float64                          `json:"percentComplete,omitempty"`
	ReschedulingOptions          *ReschedulingOptionsRunResponse  `json:"reschedulingOptions,omitempty"`
	ReschedulingResultExpiration string                           `json:"reschedulingResultExpiration,omitempty"`
	Schedule                     *BuScheduleReference             `json:"schedule,omitempty"`
	ScheduleDescription          string                           `json:"scheduleDescription,omitempty"`
	SchedulerRunId               string                           `json:"schedulerRunId,omitempty"`
	SchedulingCanceledBy         *UserReference                   `json:"schedulingCanceledBy,omitempty"`
	SchedulingCompletedTime      string                           `json:"schedulingCompletedTime,omitempty"`
	SchedulingStartTime          string                           `json:"schedulingStartTime,omitempty"`
	SchedulingStartedBy          *UserReference                   `json:"schedulingStartedBy,omitempty"`
	SelfUri                      string                           `json:"selfUri,omitempty"`
	State                        string                           `json:"state,omitempty"`
	TargetWeek                   string                           `json:"targetWeek,omitempty"`
	WeekCount                    int                              `json:"weekCount,omitempty"`
}

type BuScheduleRunListing struct {
	Entities []*BuScheduleRun `json:"entities,omitempty"`
}

type BuScheduleSearchAgentScheduleResponse struct {
	FullDayTimeOffMarkers []*BuFullDayTimeOffMarker `json:"fullDayTimeOffMarkers,omitempty"`
	Shifts                []*BuAgentScheduleShift   `json:"shifts,omitempty"`
	User                  *UserReference            `json:"user,omitempty"`
	WorkPlansPerWeek      []*WorkPlanReference      `json:"workPlansPerWeek,omitempty"`
}

type BuScheduleSummary struct {
	Id        string `json:"id,omitempty"`
	Published bool   `json:"published,omitempty"`
	SelfUri   string `json:"selfUri,omitempty"`
	WeekCount int    `json:"weekCount,omitempty"`
	WeekDate  string `json:"weekDate,omitempty"`
}

type BuSchedulerSettingsRequest struct {
	ConsistentServiceLevelSmoothing bool                        `json:"consistentServiceLevelSmoothing,omitempty"`
	Metadata                        *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
}

type BuSchedulerSettingsResponse struct {
	ConsistentServiceLevelSmoothing bool                        `json:"consistentServiceLevelSmoothing,omitempty"`
	Metadata                        *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
}

type BuSchedulingSettingsRequest struct {
	ActivitySmoothingType             string                          `json:"activitySmoothingType,omitempty"`
	AllowWorkPlanPerMinuteGranularity bool                            `json:"allowWorkPlanPerMinuteGranularity,omitempty"`
	EnableTimeOffFullDayEstimation    bool                            `json:"enableTimeOffFullDayEstimation,omitempty"`
	InduceScheduleVariability         bool                            `json:"induceScheduleVariability,omitempty"`
	MessageSeverities                 []*SchedulerMessageTypeSeverity `json:"messageSeverities,omitempty"`
	ServiceGoalImpact                 *WfmServiceGoalImpactSettings   `json:"serviceGoalImpact,omitempty"`
	SyncTimeOffProperties             *SetWrapperSyncTimeOffProperty  `json:"syncTimeOffProperties,omitempty"`
}

type BuSchedulingSettingsResponse struct {
	ActivitySmoothingType             string                          `json:"activitySmoothingType,omitempty"`
	AllowWorkPlanPerMinuteGranularity bool                            `json:"allowWorkPlanPerMinuteGranularity,omitempty"`
	EnableTimeOffFullDayEstimation    bool                            `json:"enableTimeOffFullDayEstimation,omitempty"`
	InduceScheduleVariability         bool                            `json:"induceScheduleVariability,omitempty"`
	MessageSeverities                 []*SchedulerMessageTypeSeverity `json:"messageSeverities,omitempty"`
	ServiceGoalImpact                 *WfmServiceGoalImpactSettings   `json:"serviceGoalImpact,omitempty"`
	SyncTimeOffProperties             []string                        `json:"syncTimeOffProperties,omitempty"`
}

type BuSearchAgentSchedulesRequest struct {
	EndDate   string   `json:"endDate,omitempty"`
	StartDate string   `json:"startDate,omitempty"`
	UserIds   []string `json:"userIds,omitempty"`
}

type BuServiceLevel struct {
	Include bool `json:"include,omitempty"`
	Percent int  `json:"percent,omitempty"`
	Seconds int  `json:"seconds,omitempty"`
}

type BuSetTimeOffLimitValuesRequest struct {
	Metadata *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	Values   []*BuTimeOffLimitRange      `json:"values,omitempty"`
}

type BuShortTermForecast struct {
	CanUseForScheduling   bool                              `json:"canUseForScheduling,omitempty"`
	CreationMethod        string                            `json:"creationMethod,omitempty"`
	Description           string                            `json:"description,omitempty"`
	GenerationResults     *BuForecastGenerationResult       `json:"generationResults,omitempty"`
	Id                    string                            `json:"id,omitempty"`
	Legacy                bool                              `json:"legacy,omitempty"`
	Metadata              *WfmVersionedEntityMetadata       `json:"metadata,omitempty"`
	Modifications         []*BuForecastModificationResponse `json:"modifications,omitempty"`
	PlanningGroups        *ForecastPlanningGroupsResponse   `json:"planningGroups,omitempty"`
	PlanningGroupsVersion int                               `json:"planningGroupsVersion,omitempty"`
	ReferenceStartDate    string                            `json:"referenceStartDate,omitempty"`
	SelfUri               string                            `json:"selfUri,omitempty"`
	SourceDays            []*ForecastSourceDayPointer       `json:"sourceDays,omitempty"`
	TimeZone              string                            `json:"timeZone,omitempty"`
	WeekCount             int                               `json:"weekCount,omitempty"`
	WeekDate              string                            `json:"weekDate,omitempty"`
}

type BuShortTermForecastListItem struct {
	CanUseForScheduling bool                        `json:"canUseForScheduling,omitempty"`
	CreationMethod      string                      `json:"creationMethod,omitempty"`
	Description         string                      `json:"description,omitempty"`
	Id                  string                      `json:"id,omitempty"`
	Legacy              bool                        `json:"legacy,omitempty"`
	Metadata            *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	SelfUri             string                      `json:"selfUri,omitempty"`
	WeekCount           int                         `json:"weekCount,omitempty"`
	WeekDate            string                      `json:"weekDate,omitempty"`
}

type BuShortTermForecastListing struct {
	Entities []*BuShortTermForecastListItem `json:"entities,omitempty"`
}

type BuShortTermForecastReference struct {
	Description string `json:"description,omitempty"`
	Id          string `json:"id,omitempty"`
	SelfUri     string `json:"selfUri,omitempty"`
	WeekDate    string `json:"weekDate,omitempty"`
}

type BuShortTermForecastWeekReference struct {
	Description string `json:"description,omitempty"`
	Id          string `json:"id,omitempty"`
	SelfUri     string `json:"selfUri,omitempty"`
	WeekDate    string `json:"weekDate,omitempty"`
	WeekNumber  int    `json:"weekNumber,omitempty"`
}

type BuShortTermForecastingSettings struct {
	DefaultHistoryWeeks int `json:"defaultHistoryWeeks,omitempty"`
}

type BuTimeOffLimitListing struct {
	Entities []*BuTimeOffLimitResponse `json:"entities,omitempty"`
}

type BuTimeOffLimitRange struct {
	LimitMinutesPerDay            []int  `json:"limitMinutesPerDay,omitempty"`
	LimitMinutesPerFifteenMinutes []int  `json:"limitMinutesPerFifteenMinutes,omitempty"`
	StartDate                     string `json:"startDate,omitempty"`
}

type BuTimeOffLimitReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type BuTimeOffLimitResponse struct {
	FullDayTimeOffStartTime string                      `json:"fullDayTimeOffStartTime,omitempty"`
	Granularity             string                      `json:"granularity,omitempty"`
	Id                      string                      `json:"id,omitempty"`
	ManagementUnit          *ManagementUnitReference    `json:"managementUnit,omitempty"`
	Metadata                *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	SelfUri                 string                      `json:"selfUri,omitempty"`
	StaffingGroup           *StaffingGroupReference     `json:"staffingGroup,omitempty"`
}

type BuTimeOffLimitValueRange struct {
	AllocatedMinutesPerInterval   []int                       `json:"allocatedMinutesPerInterval,omitempty"`
	Granularity                   string                      `json:"granularity,omitempty"`
	Id                            string                      `json:"id,omitempty"`
	LimitMinutesPerInterval       []int                       `json:"limitMinutesPerInterval,omitempty"`
	Metadata                      *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	SelfUri                       string                      `json:"selfUri,omitempty"`
	StartDate                     string                      `json:"startDate,omitempty"`
	TimeOffLimit                  *BuTimeOffLimitReference    `json:"timeOffLimit,omitempty"`
	WaitlistedMinutesPerInterval  []int                       `json:"waitlistedMinutesPerInterval,omitempty"`
	WaitlistedRequestsPerInterval []int                       `json:"waitlistedRequestsPerInterval,omitempty"`
}

type BuTimeOffLimitValues struct {
	StartDate               string              `json:"startDate,omitempty"`
	ValuesPerDay            *TimeOffLimitValues `json:"valuesPerDay,omitempty"`
	ValuesPerFifteenMinutes *TimeOffLimitValues `json:"valuesPerFifteenMinutes,omitempty"`
}

type BuTimeOffLimitValuesForGranularityResponse struct {
	Granularity  string                      `json:"granularity,omitempty"`
	LimitValues  []*BuTimeOffLimitValues     `json:"limitValues,omitempty"`
	Metadata     *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	TimeOffLimit *BuTimeOffLimitReference    `json:"timeOffLimit,omitempty"`
}

type BuTimeOffLimitValuesImportUploadUrlRequest struct {
	ContentLengthBytes int64 `json:"contentLengthBytes,omitempty"`
}

type BuTimeOffLimitValuesResponse struct {
	Values []*BuTimeOffLimitValueRange `json:"values,omitempty"`
}

type BuTimeOffPlanListing struct {
	DownloadUrl string                   `json:"downloadUrl,omitempty"`
	Entities    []*BuTimeOffPlanResponse `json:"entities,omitempty"`
}

type BuTimeOffPlanResponse struct {
	ActivityCodeIds                     []string                              `json:"activityCodeIds,omitempty"`
	AutoApprovalRule                    string                                `json:"autoApprovalRule,omitempty"`
	AutoPublishApprovedTimeOffRequests  bool                                  `json:"autoPublishApprovedTimeOffRequests,omitempty"`
	BusinessUnitAssociation             *TimeOffPlanBusinessUnitAssociation   `json:"businessUnitAssociation,omitempty"`
	CountAgainstTimeOffLimits           bool                                  `json:"countAgainstTimeOffLimits,omitempty"`
	DaysBeforeStartToExpireFromWaitlist int                                   `json:"daysBeforeStartToExpireFromWaitlist,omitempty"`
	Enabled                             bool                                  `json:"enabled,omitempty"`
	HrisTimeOffType                     *HrisTimeOffType                      `json:"hrisTimeOffType,omitempty"`
	Id                                  string                                `json:"id,omitempty"`
	ManagementUnitAssociation           *TimeOffPlanManagementUnitAssociation `json:"managementUnitAssociation,omitempty"`
	Metadata                            *WfmVersionedEntityMetadata           `json:"metadata,omitempty"`
	Name                                string                                `json:"name,omitempty"`
	OverrideDates                       []*OverrideDate                       `json:"overrideDates,omitempty"`
	RestrictedActivityCodes             *ActivityCodesReference               `json:"restrictedActivityCodes,omitempty"`
	SelfUri                             string                                `json:"selfUri,omitempty"`
	TimeOffLimits                       []*BuTimeOffLimitReference            `json:"timeOffLimits,omitempty"`
}

type BuUpdateAgentScheduleShift struct {
	Activities      []*BuAgentScheduleActivity `json:"activities,omitempty"`
	Delete          bool                       `json:"delete,omitempty"`
	Id              string                     `json:"id,omitempty"`
	LengthMinutes   int                        `json:"lengthMinutes,omitempty"`
	ManuallyEdited  bool                       `json:"manuallyEdited,omitempty"`
	Schedule        *BuScheduleReference       `json:"schedule,omitempty"`
	StartDate       string                     `json:"startDate,omitempty"`
	WorkPlanId      *ValueWrapperString        `json:"workPlanId,omitempty"`
	WorkPlanShiftId *ValueWrapperString        `json:"workPlanShiftId,omitempty"`
}

type BuUpdateAgentScheduleUploadSchema struct {
	Delete                bool                          `json:"delete,omitempty"`
	FullDayTimeOffMarkers []*BuFullDayTimeOffMarker     `json:"fullDayTimeOffMarkers,omitempty"`
	Metadata              *WfmVersionedEntityMetadata   `json:"metadata,omitempty"`
	Shifts                []*BuUpdateAgentScheduleShift `json:"shifts,omitempty"`
	UserId                string                        `json:"userId,omitempty"`
	WorkPlanId            *ValueWrapperString           `json:"workPlanId,omitempty"`
	WorkPlanIdsPerWeek    *ListWrapperString            `json:"workPlanIdsPerWeek,omitempty"`
}

type BuUpdateTimeOffPlanRequest struct {
	ActivityCodeIds                     *SetWrapperString                           `json:"activityCodeIds,omitempty"`
	AutoApprovalRule                    string                                      `json:"autoApprovalRule,omitempty"`
	AutoPublishApprovedTimeOffRequests  bool                                        `json:"autoPublishApprovedTimeOffRequests,omitempty"`
	BusinessUnitAssociation             *UpdateTimeOffPlanBusinessUnitAssociation   `json:"businessUnitAssociation,omitempty"`
	CountAgainstTimeOffLimits           bool                                        `json:"countAgainstTimeOffLimits,omitempty"`
	DaysBeforeStartToExpireFromWaitlist int                                         `json:"daysBeforeStartToExpireFromWaitlist,omitempty"`
	Enabled                             bool                                        `json:"enabled,omitempty"`
	HrisTimeOffType                     *ValueWrapperHrisTimeOffType                `json:"hrisTimeOffType,omitempty"`
	ManagementUnitAssociation           *UpdateTimeOffPlanManagementUnitAssociation `json:"managementUnitAssociation,omitempty"`
	Metadata                            *WfmVersionedEntityMetadata                 `json:"metadata,omitempty"`
	Name                                string                                      `json:"name,omitempty"`
	OverrideDates                       *ListWrapperOverrideDate                    `json:"overrideDates,omitempty"`
	RestrictedActivityCodeIds           *SetWrapperString                           `json:"restrictedActivityCodeIds,omitempty"`
}

type BuUserListing struct {
	ManagementUnits []*ManagementUnitUserListing `json:"managementUnits,omitempty"`
}

type BulkAddOpportunitiesRequest struct {
	AgentIds      []string              `json:"agentIds,omitempty"`
	Opportunities []*AddOpportunityBody `json:"opportunities,omitempty"`
}

type BulkAddOpportunitiesResponse struct {
	Opportunities []*OpportunityResult `json:"opportunities,omitempty"`
}

type BulkOpportunitiesEnrollmentResult struct {
	Enrollment *OpportunityEnrollment  `json:"enrollment,omitempty"`
	Error      *BulkOpportunitiesError `json:"error,omitempty"`
	Status     string                  `json:"status,omitempty"`
}

type BulkOpportunitiesError struct {
	ErrorCode string `json:"errorCode,omitempty"`
}

type BulkOpportunitiesExternalActivitiesRequest struct {
	Ids []string `json:"ids,omitempty"`
}

type BulkOpportunitiesReferenceResult struct {
	Error       *BulkOpportunitiesError `json:"error,omitempty"`
	Opportunity *OpportunityReference   `json:"opportunity,omitempty"`
	Status      string                  `json:"status,omitempty"`
}

type BulkOpportunitiesRequest struct {
	Ids []string `json:"ids,omitempty"`
}

type BulkOpportunitiesStatusUpdateRequest struct {
	OpportunityIds []string `json:"opportunityIds,omitempty"`
	Status         string   `json:"status,omitempty"`
}

type BulkOpportunitiesStatusUpdateResponse struct {
	ErrorCount int                                 `json:"errorCount,omitempty"`
	Results    []*BulkOpportunitiesReferenceResult `json:"results,omitempty"`
}

type BulkOpportunityEnrollmentsStatusUpdateRequest struct {
	EnrollmentIds []string `json:"enrollmentIds,omitempty"`
	ReviewNote    string   `json:"reviewNote,omitempty"`
	Status        string   `json:"status,omitempty"`
}

type BulkPublishOpportunitiesResponse struct {
	ErrorCount int                                 `json:"errorCount,omitempty"`
	Results    []*BulkOpportunitiesReferenceResult `json:"results,omitempty"`
}

type BulkRemoveOpportunitiesResponse struct {
	ErrorCount int                              `json:"errorCount,omitempty"`
	Results    []*BulkRemoveOpportunitiesResult `json:"results,omitempty"`
}

type BulkRemoveOpportunitiesResult struct {
	Error         *BulkOpportunitiesError `json:"error,omitempty"`
	OpportunityId string                  `json:"opportunityId,omitempty"`
	Status        string                  `json:"status,omitempty"`
}

type BulkShiftTradeStateUpdateRequest struct {
	Entities []*BulkUpdateShiftTradeStateRequestItem `json:"entities,omitempty"`
}

type BulkUpdateActivityCodeRequest struct {
	Entities []*BulkUpdateActivityCodeRequestItem `json:"entities,omitempty"`
}

type BulkUpdateActivityCodeRequestItem struct {
	AgentTimeOffSelectable bool                           `json:"agentTimeOffSelectable,omitempty"`
	Category               string                         `json:"category,omitempty"`
	CountsAsPaidTime       bool                           `json:"countsAsPaidTime,omitempty"`
	CountsAsWorkTime       bool                           `json:"countsAsWorkTime,omitempty"`
	CountsTowardShrinkage  bool                           `json:"countsTowardShrinkage,omitempty"`
	Id                     string                         `json:"id,omitempty"`
	Interruptible          bool                           `json:"interruptible,omitempty"`
	LengthInMinutes        int                            `json:"lengthInMinutes,omitempty"`
	Metadata               *WfmVersionedEntityMetadata    `json:"metadata,omitempty"`
	Name                   string                         `json:"name,omitempty"`
	PlannedShrinkage       bool                           `json:"plannedShrinkage,omitempty"`
	PlanningGroupIds       *ListWrapperString             `json:"planningGroupIds,omitempty"`
	Style                  *ValueWrapperActivityCodeStyle `json:"style,omitempty"`
}

type BulkUpdateActivityCodeResponse struct {
	Entities []*BusinessUnitActivityCode `json:"entities,omitempty"`
}

type BulkUpdateAgentUnavailableTimesResponse struct {
	Error   *ErrorBody                                   `json:"error,omitempty"`
	Results []*BulkUpdateAgentUnavailableTimesResultItem `json:"results,omitempty"`
}

type BulkUpdateAgentUnavailableTimesResultItem struct {
	Status          string                 `json:"status,omitempty"`
	UnavailableTime *TargetUnavailableTime `json:"unavailableTime,omitempty"`
}

type BulkUpdateOpportunityEnrollmentsStatusResponse struct {
	ErrorCount int                                  `json:"errorCount,omitempty"`
	Results    []*BulkOpportunitiesEnrollmentResult `json:"results,omitempty"`
}

type BulkUpdateShiftTradeListJobRequest struct {
	Entities          []*BulkUpdateShiftTradeStateRequestItem `json:"entities,omitempty"`
	ManagementUnitIds []string                                `json:"managementUnitIds,omitempty"`
	WeekDates         []string                                `json:"weekDates,omitempty"`
}

type BulkUpdateShiftTradeStateRequestItem struct {
	Id       string                      `json:"id,omitempty"`
	Metadata *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	State    string                      `json:"state,omitempty"`
}

type BulkUpdateShiftTradeStateResponse struct {
	OperationId string                           `json:"operationId,omitempty"`
	Result      *BulkUpdateShiftTradeStateResult `json:"result,omitempty"`
	Status      string                           `json:"status,omitempty"`
}

type BulkUpdateShiftTradeStateResult struct {
	Entities []*BulkUpdateShiftTradeStateResultItem `json:"entities,omitempty"`
}

type BulkUpdateShiftTradeStateResultItem struct {
	FailureReason string                      `json:"failureReason,omitempty"`
	Id            string                      `json:"id,omitempty"`
	Metadata      *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	ReviewedBy    *UserReference              `json:"reviewedBy,omitempty"`
	ReviewedDate  string                      `json:"reviewedDate,omitempty"`
	State         string                      `json:"state,omitempty"`
}

type BusinessUnitActivityCode struct {
	Active                 bool                        `json:"active,omitempty"`
	AgentTimeOffSelectable bool                        `json:"agentTimeOffSelectable,omitempty"`
	Category               string                      `json:"category,omitempty"`
	CountsAsPaidTime       bool                        `json:"countsAsPaidTime,omitempty"`
	CountsAsWorkTime       bool                        `json:"countsAsWorkTime,omitempty"`
	CountsTowardShrinkage  bool                        `json:"countsTowardShrinkage,omitempty"`
	DefaultCode            bool                        `json:"defaultCode,omitempty"`
	Id                     string                      `json:"id,omitempty"`
	Interruptible          bool                        `json:"interruptible,omitempty"`
	LengthInMinutes        int                         `json:"lengthInMinutes,omitempty"`
	Metadata               *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	Name                   string                      `json:"name,omitempty"`
	PlannedShrinkage       bool                        `json:"plannedShrinkage,omitempty"`
	PlanningGroups         []*PlanningGroupReference   `json:"planningGroups,omitempty"`
	SecondaryPresences     []*SecondaryPresence        `json:"secondaryPresences,omitempty"`
	SelfUri                string                      `json:"selfUri,omitempty"`
	Style                  *ActivityCodeStyle          `json:"style,omitempty"`
}

type BusinessUnitActivityCodeListing struct {
	DownloadUrl string                      `json:"downloadUrl,omitempty"`
	Entities    []*BusinessUnitActivityCode `json:"entities,omitempty"`
}

type BusinessUnitListItem struct {
	Authorized bool               `json:"authorized,omitempty"`
	Division   *DivisionReference `json:"division,omitempty"`
	Id         string             `json:"id,omitempty"`
	Name       string             `json:"name,omitempty"`
	SelfUri    string             `json:"selfUri,omitempty"`
}

type BusinessUnitListing struct {
	Entities []*BusinessUnitListItem `json:"entities,omitempty"`
}

type BusinessUnitReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type BusinessUnitResponse struct {
	Division *DivisionReference            `json:"division,omitempty"`
	Id       string                        `json:"id,omitempty"`
	Name     string                        `json:"name,omitempty"`
	SelfUri  string                        `json:"selfUri,omitempty"`
	Settings *BusinessUnitSettingsResponse `json:"settings,omitempty"`
}

type BusinessUnitSettingsResponse struct {
	Coaching             *BuActivitySettingsResponse     `json:"coaching,omitempty"`
	Learning             *BuActivitySettingsResponse     `json:"learning,omitempty"`
	Metadata             *WfmVersionedEntityMetadata     `json:"metadata,omitempty"`
	Notifications        *BuNotificationSettingsResponse `json:"notifications,omitempty"`
	Scheduling           *BuSchedulingSettingsResponse   `json:"scheduling,omitempty"`
	ShortTermForecasting *BuShortTermForecastingSettings `json:"shortTermForecasting,omitempty"`
	StartDayOfWeek       string                          `json:"startDayOfWeek,omitempty"`
	TimeZone             string                          `json:"timeZone,omitempty"`
}

type CalendarUrlResponse struct {
	CalendarUrl string `json:"calendarUrl,omitempty"`
	SelfUri     string `json:"selfUri,omitempty"`
}

type CapacityPlanDeleteRequest struct {
	CapacityPlanIds []string `json:"capacityPlanIds,omitempty"`
}

type CapacityPlanForecastActualValues struct {
	AverageHandleTimeSecondsPerInterval []float64 `json:"averageHandleTimeSecondsPerInterval,omitempty"`
	OfferedPerInterval                  []float64 `json:"offeredPerInterval,omitempty"`
}

type CapacityPlanForecastDistribution struct {
	DayOfWeek               string    `json:"dayOfWeek,omitempty"`
	DistributionPerInterval []float64 `json:"distributionPerInterval,omitempty"`
}

type CapacityPlanForecastDistributionValues struct {
	AverageHandleTimeDistributions []*CapacityPlanForecastDistribution `json:"averageHandleTimeDistributions,omitempty"`
	OfferedDistributions           []*CapacityPlanForecastDistribution `json:"offeredDistributions,omitempty"`
}

type CapacityPlanForecastImportSchema struct {
	BusinessUnitStartDate string                               `json:"businessUnitStartDate,omitempty"`
	Granularity           string                               `json:"granularity,omitempty"`
	PlanningGroups        []*CapacityPlanForecastPlanningGroup `json:"planningGroups,omitempty"`
}

type CapacityPlanForecastImportUpload struct {
	Headers          map[string]any                    `json:"headers,omitempty"`
	UploadBodySchema *CapacityPlanForecastImportSchema `json:"uploadBodySchema,omitempty"`
	UploadKey        string                            `json:"uploadKey,omitempty"`
	Url              string                            `json:"url,omitempty"`
}

type CapacityPlanForecastImportUploadRequest struct {
	DailyForecast  *UploadUrlRequestBody `json:"dailyForecast,omitempty"`
	HourlyForecast *UploadUrlRequestBody `json:"hourlyForecast,omitempty"`
}

type CapacityPlanForecastImportUploadResponse struct {
	DailyForecast  *CapacityPlanForecastImportUpload `json:"dailyForecast,omitempty"`
	HourlyForecast *CapacityPlanForecastImportUpload `json:"hourlyForecast,omitempty"`
}

type CapacityPlanForecastInputsResponse struct {
	BusinessUnit     *BusinessUnitReference              `json:"businessUnit,omitempty"`
	CapacityPlan     *CapacityPlanReference              `json:"capacityPlan,omitempty"`
	DownloadTemplate *CapacityPlanForecastInputsTemplate `json:"downloadTemplate,omitempty"`
	DownloadUrl      string                              `json:"downloadUrl,omitempty"`
}

type CapacityPlanForecastInputsTemplate struct {
	CapacityPlanForecastSummary *CapacityPlanForecastMetrics      `json:"capacityPlanForecastSummary,omitempty"`
	Granularity                 string                            `json:"granularity,omitempty"`
	Months                      []string                          `json:"months,omitempty"`
	PlanningGroupsForecastData  []*ForecastInputPlanningGroupData `json:"planningGroupsForecastData,omitempty"`
	ReferenceBusinessUnitDate   string                            `json:"referenceBusinessUnitDate,omitempty"`
}

type CapacityPlanForecastMetrics struct {
	AverageHandleTime []float64 `json:"averageHandleTime,omitempty"`
	Volume            []float64 `json:"volume,omitempty"`
}

type CapacityPlanForecastPlanningGroup struct {
	Actual          *CapacityPlanForecastActualValues       `json:"actual,omitempty"`
	Distribution    *CapacityPlanForecastDistributionValues `json:"distribution,omitempty"`
	PlanningGroupId string                                  `json:"planningGroupId,omitempty"`
}

type CapacityPlanImportedForecast struct {
	WeekCount int    `json:"weekCount,omitempty"`
	WeekDate  string `json:"weekDate,omitempty"`
}

type CapacityPlanImportedForecastRequest struct {
	DailyForecastUploadKey  string `json:"dailyForecastUploadKey,omitempty"`
	HourlyForecastUploadKey string `json:"hourlyForecastUploadKey,omitempty"`
}

type CapacityPlanListItem struct {
	EndBusinessUnitDate   string                `json:"endBusinessUnitDate,omitempty"`
	Id                    string                `json:"id,omitempty"`
	Metadata              *CapacityPlanMetadata `json:"metadata,omitempty"`
	Name                  string                `json:"name,omitempty"`
	SelfUri               string                `json:"selfUri,omitempty"`
	StartBusinessUnitDate string                `json:"startBusinessUnitDate,omitempty"`
}

type CapacityPlanMetadata struct {
	CreatedBy    *UserReference `json:"createdBy,omitempty"`
	CreatedDate  string         `json:"createdDate,omitempty"`
	ModifiedBy   *UserReference `json:"modifiedBy,omitempty"`
	ModifiedDate string         `json:"modifiedDate,omitempty"`
	Version      int            `json:"version,omitempty"`
}

type CapacityPlanMetricsSummary struct {
	AttritionFullTimeEquivalentCount          []float64 `json:"attritionFullTimeEquivalentCount,omitempty"`
	AttritionPercentage                       []float64 `json:"attritionPercentage,omitempty"`
	EndOfMonthPlannedFullTimeEquivalentCount  []float64 `json:"endOfMonthPlannedFullTimeEquivalentCount,omitempty"`
	ExtraTimeUnderTimeFullTimeEquivalentCount []float64 `json:"extraTimeUnderTimeFullTimeEquivalentCount,omitempty"`
	NetFullTimeEquivalentCount                []float64 `json:"netFullTimeEquivalentCount,omitempty"`
	NewHireFullTimeEquivalentCount            []float64 `json:"newHireFullTimeEquivalentCount,omitempty"`
	PlannedFullTimeEquivalentCount            []float64 `json:"plannedFullTimeEquivalentCount,omitempty"`
	RequiredStaffFullTimeEquivalentCount      []float64 `json:"requiredStaffFullTimeEquivalentCount,omitempty"`
	ShrinkageFullTimeEquivalentCount          []float64 `json:"shrinkageFullTimeEquivalentCount,omitempty"`
	ShrinkagePercentage                       []float64 `json:"shrinkagePercentage,omitempty"`
	StaffingOverUnderFullTimeEquivalentCount  []float64 `json:"staffingOverUnderFullTimeEquivalentCount,omitempty"`
	StartingFullTimeEquivalentCount           []float64 `json:"startingFullTimeEquivalentCount,omitempty"`
	TransfersFullTimeEquivalentCount          []float64 `json:"transfersFullTimeEquivalentCount,omitempty"`
}

type CapacityPlanReference struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type CapacityPlanRequest struct {
	Description                   string                               `json:"description,omitempty"`
	EndBusinessUnitDate           string                               `json:"endBusinessUnitDate,omitempty"`
	Forecast                      *BuShortTermForecastReference        `json:"forecast,omitempty"`
	FullTimeEquivalentWeeklyHours float64                              `json:"fullTimeEquivalentWeeklyHours,omitempty"`
	ImportedForecast              *CapacityPlanImportedForecastRequest `json:"importedForecast,omitempty"`
	Name                          string                               `json:"name,omitempty"`
	StaffingGroupAllocations      []*CreateStaffingGroupAllocation     `json:"staffingGroupAllocations,omitempty"`
	StartBusinessUnitDate         string                               `json:"startBusinessUnitDate,omitempty"`
}

type CapacityPlanResponse struct {
	Description                   string                        `json:"description,omitempty"`
	EndBusinessUnitDate           string                        `json:"endBusinessUnitDate,omitempty"`
	Forecast                      *BuShortTermForecastReference `json:"forecast,omitempty"`
	FullTimeEquivalentWeeklyHours float64                       `json:"fullTimeEquivalentWeeklyHours,omitempty"`
	Id                            string                        `json:"id,omitempty"`
	ImportedForecast              *CapacityPlanImportedForecast `json:"importedForecast,omitempty"`
	Metadata                      *CapacityPlanMetadata         `json:"metadata,omitempty"`
	Name                          string                        `json:"name,omitempty"`
	SelfUri                       string                        `json:"selfUri,omitempty"`
	StartBusinessUnitDate         string                        `json:"startBusinessUnitDate,omitempty"`
}

type CapacityPlanStaffingGroupAllocationsResponse struct {
	CapacityPlan                  *CapacityPlanReference                    `json:"capacityPlan,omitempty"`
	DownloadTemplate              *StaffingGroupAllocationsResponseTemplate `json:"downloadTemplate,omitempty"`
	DownloadUrl                   string                                    `json:"downloadUrl,omitempty"`
	FullTimeEquivalentWeeklyHours float64                                   `json:"fullTimeEquivalentWeeklyHours,omitempty"`
}

type CapacityPlanStaffingGroupMetricChangeHistoryListResponse struct {
	Entities []*StaffingGroupMetricChangeResponse `json:"entities,omitempty"`
}

type CapacityPlanStaffingGroupMetricChangeResponse struct {
	CreatedBy                   *UserReference               `json:"createdBy,omitempty"`
	CreatedDate                 string                       `json:"createdDate,omitempty"`
	Metric                      string                       `json:"metric,omitempty"`
	Notes                       string                       `json:"notes,omitempty"`
	NumberOfWeeks               int                          `json:"numberOfWeeks,omitempty"`
	StaffingGroups              []*StaffingGroupReference    `json:"staffingGroups,omitempty"`
	TransfersFullTimeEquivalent *TransfersFullTimeEquivalent `json:"transfersFullTimeEquivalent,omitempty"`
	Value                       float64                      `json:"value,omitempty"`
	Version                     int                          `json:"version,omitempty"`
	WeekStartNumber             int                          `json:"weekStartNumber,omitempty"`
}

type CapacityPlanStaffingRequirementResult struct {
	BusinessUnit              *BusinessUnitReference                     `json:"businessUnit,omitempty"`
	CapacityPlan              *CapacityPlanReference                     `json:"capacityPlan,omitempty"`
	DownloadTemplate          *StaffingRequirementResultResponseTemplate `json:"downloadTemplate,omitempty"`
	DownloadUrl               string                                     `json:"downloadUrl,omitempty"`
	ErrorCode                 string                                     `json:"errorCode,omitempty"`
	Granularity               string                                     `json:"granularity,omitempty"`
	ReferenceBusinessUnitDate string                                     `json:"referenceBusinessUnitDate,omitempty"`
	Status                    string                                     `json:"status,omitempty"`
}

type CapacityPlanningPlanningGroupAllocation struct {
	OverUnderFullTimeEquivalentCount             []float64                                      `json:"overUnderFullTimeEquivalentCount,omitempty"`
	PlanningGroupId                              string                                         `json:"planningGroupId,omitempty"`
	RequiredStaffFullTimeEquivalentCount         []float64                                      `json:"requiredStaffFullTimeEquivalentCount,omitempty"`
	StaffingGroupFullTimeEquivalentContributions []*StaffingGroupFullTimeEquivalentContribution `json:"staffingGroupFullTimeEquivalentContributions,omitempty"`
	TotalPlannedFullTimeEquivalentCount          []float64                                      `json:"totalPlannedFullTimeEquivalentCount,omitempty"`
}

type CapacityPlansListResponse struct {
	Entities []*CapacityPlanListItem `json:"entities,omitempty"`
}

type ConstraintConflictMessage struct {
	ConflictedConstraintMessages []*WorkPlanConstraintMessage       `json:"conflictedConstraintMessages,omitempty"`
	Message                      *WorkPlanConstraintConflictMessage `json:"message,omitempty"`
}

type CopyBuForecastRequest struct {
	Description string `json:"description,omitempty"`
	WeekDate    string `json:"weekDate,omitempty"`
}

type CopyCapacityPlanRequest struct {
	Description           string                                           `json:"description,omitempty"`
	EndBusinessUnitDate   string                                           `json:"endBusinessUnitDate,omitempty"`
	Forecast              *ValueWrapperBuShortTermForecastReference        `json:"forecast,omitempty"`
	ImportedForecast      *ValueWrapperCapacityPlanImportedForecastRequest `json:"importedForecast,omitempty"`
	Name                  string                                           `json:"name,omitempty"`
	StartBusinessUnitDate string                                           `json:"startBusinessUnitDate,omitempty"`
}

type CopyScheduleBid struct {
	Name string `json:"name,omitempty"`
}

type CopyWorkPlan struct {
	Name string `json:"name,omitempty"`
}

type CopyWorkPlanBid struct {
	Name string `json:"name,omitempty"`
}

type CopyWorkPlanRotationRequest struct {
	Name string `json:"name,omitempty"`
}

type CreateActivityCodeRequest struct {
	AgentTimeOffSelectable bool                 `json:"agentTimeOffSelectable,omitempty"`
	Category               string               `json:"category,omitempty"`
	CountsAsPaidTime       bool                 `json:"countsAsPaidTime,omitempty"`
	CountsAsWorkTime       bool                 `json:"countsAsWorkTime,omitempty"`
	CountsTowardShrinkage  bool                 `json:"countsTowardShrinkage,omitempty"`
	Interruptible          bool                 `json:"interruptible,omitempty"`
	LengthInMinutes        int                  `json:"lengthInMinutes,omitempty"`
	Name                   string               `json:"name,omitempty"`
	PlannedShrinkage       bool                 `json:"plannedShrinkage,omitempty"`
	PlanningGroupIds       []string             `json:"planningGroupIds,omitempty"`
	SecondaryPresences     []*SecondaryPresence `json:"secondaryPresences,omitempty"`
	Style                  *ActivityCodeStyle   `json:"style,omitempty"`
}

type CreateActivityPlanRequest struct {
	ActivityCodeId             string                                  `json:"activityCodeId,omitempty"`
	AttendeesSearchRule        *UserSearchRule                         `json:"attendeesSearchRule,omitempty"`
	CountsAsPaidTime           bool                                    `json:"countsAsPaidTime,omitempty"`
	Description                string                                  `json:"description,omitempty"`
	Facilitated                bool                                    `json:"facilitated,omitempty"`
	FacilitatorsSearchRule     *UserSearchRule                         `json:"facilitatorsSearchRule,omitempty"`
	FixedAvailability          []*FixedAvailability                    `json:"fixedAvailability,omitempty"`
	GroupSettings              *GroupSettings                          `json:"groupSettings,omitempty"`
	InitialSchedulePeriod      *SchedulingPeriod                       `json:"initialSchedulePeriod,omitempty"`
	LengthMinutes              int                                     `json:"lengthMinutes,omitempty"`
	ManagementUnitIds          []string                                `json:"managementUnitIds,omitempty"`
	Name                       string                                  `json:"name,omitempty"`
	OptimizationObjective      string                                  `json:"optimizationObjective,omitempty"`
	RecurrenceSettings         *RecurrenceSettings                     `json:"recurrenceSettings,omitempty"`
	ServiceGoalImpactOverrides *ActivityPlanServiceGoalImpactOverrides `json:"serviceGoalImpactOverrides,omitempty"`
	StartTimeIncrementMinutes  int                                     `json:"startTimeIncrementMinutes,omitempty"`
	State                      string                                  `json:"state,omitempty"`
	TransitionTimeMinutes      int                                     `json:"transitionTimeMinutes,omitempty"`
	Type                       string                                  `json:"type,omitempty"`
}

type CreateAdherenceAdjustmentsReasonCodeRequest struct {
	Name  string `json:"name,omitempty"`
	State string `json:"state,omitempty"`
}

type CreateAdherenceAdjustmentsReasonCodesBulkRequest struct {
	ReasonCodes []*CreateAdherenceAdjustmentsReasonCodeRequest `json:"reasonCodes,omitempty"`
}

type CreateAdminTimeOffRequest struct {
	ActivityCodeId                    string           `json:"activityCodeId,omitempty"`
	DailyDurationMinutes              int              `json:"dailyDurationMinutes,omitempty"`
	DurationMinutes                   []int            `json:"durationMinutes,omitempty"`
	FullDayEarliestStartOffsetMinutes []int            `json:"fullDayEarliestStartOffsetMinutes,omitempty"`
	FullDayLatestEndOffsetMinutes     []int            `json:"fullDayLatestEndOffsetMinutes,omitempty"`
	FullDayManagementUnitDates        []string         `json:"fullDayManagementUnitDates,omitempty"`
	Notes                             string           `json:"notes,omitempty"`
	Paid                              bool             `json:"paid,omitempty"`
	PartialDayStartDateTimes          []string         `json:"partialDayStartDateTimes,omitempty"`
	PayableMinutes                    []int            `json:"payableMinutes,omitempty"`
	Status                            string           `json:"status,omitempty"`
	Users                             []*UserReference `json:"users,omitempty"`
}

type CreateAgentTimeOffRequest struct {
	ActivityCodeId                    string   `json:"activityCodeId,omitempty"`
	DailyDurationMinutes              int      `json:"dailyDurationMinutes,omitempty"`
	DurationMinutes                   []int    `json:"durationMinutes,omitempty"`
	FullDayEarliestStartOffsetMinutes []int    `json:"fullDayEarliestStartOffsetMinutes,omitempty"`
	FullDayLatestEndOffsetMinutes     []int    `json:"fullDayLatestEndOffsetMinutes,omitempty"`
	FullDayManagementUnitDates        []string `json:"fullDayManagementUnitDates,omitempty"`
	Notes                             string   `json:"notes,omitempty"`
	PartialDayStartDateTimes          []string `json:"partialDayStartDateTimes,omitempty"`
	PayableMinutes                    []int    `json:"payableMinutes,omitempty"`
}

type CreateAlternativeShiftTradeRequest struct {
	AlternativeShiftTradeGranularity string   `json:"alternativeShiftTradeGranularity,omitempty"`
	DropShiftReferenceKeys           []string `json:"dropShiftReferenceKeys,omitempty"`
	ExpirationDate                   string   `json:"expirationDate,omitempty"`
	JobId                            string   `json:"jobId,omitempty"`
	PickupShiftReferenceKeys         []string `json:"pickupShiftReferenceKeys,omitempty"`
	ReviewNote                       string   `json:"reviewNote,omitempty"`
}

type CreateBusinessUnitRequest struct {
	DivisionId string                             `json:"divisionId,omitempty"`
	Name       string                             `json:"name,omitempty"`
	Settings   *CreateBusinessUnitSettingsRequest `json:"settings,omitempty"`
}

type CreateBusinessUnitSettingsRequest struct {
	Coaching             *BuActivitySettingsRequest      `json:"coaching,omitempty"`
	Learning             *BuActivitySettingsRequest      `json:"learning,omitempty"`
	Notifications        *BuNotificationSettingsRequest  `json:"notifications,omitempty"`
	Scheduling           *BuSchedulingSettingsRequest    `json:"scheduling,omitempty"`
	ShortTermForecasting *BuShortTermForecastingSettings `json:"shortTermForecasting,omitempty"`
	StartDayOfWeek       string                          `json:"startDayOfWeek,omitempty"`
	TimeZone             string                          `json:"timeZone,omitempty"`
}

type CreateCapacityPlanStaffingGroupMetricChangeRequest struct {
	Metric                      string                       `json:"metric,omitempty"`
	Notes                       string                       `json:"notes,omitempty"`
	NumberOfWeeks               int                          `json:"numberOfWeeks,omitempty"`
	StaffingGroupIds            []string                     `json:"staffingGroupIds,omitempty"`
	TransfersFullTimeEquivalent *TransfersFullTimeEquivalent `json:"transfersFullTimeEquivalent,omitempty"`
	Value                       float64                      `json:"value,omitempty"`
	Version                     int                          `json:"version,omitempty"`
	WeekStartNumber             int                          `json:"weekStartNumber,omitempty"`
}

type CreateManagementUnitApiRequest struct {
	BusinessUnitId string                               `json:"businessUnitId,omitempty"`
	DivisionId     string                               `json:"divisionId,omitempty"`
	Name           string                               `json:"name,omitempty"`
	Settings       *CreateManagementUnitSettingsRequest `json:"settings,omitempty"`
	StartDayOfWeek string                               `json:"startDayOfWeek,omitempty"`
	TimeZone       string                               `json:"timeZone,omitempty"`
}

type CreateManagementUnitSettingsRequest struct {
	Adherence            *AdherenceSettings            `json:"adherence,omitempty"`
	Scheduling           *SchedulingSettingsRequest    `json:"scheduling,omitempty"`
	ShiftTrading         *ShiftTradeSettings           `json:"shiftTrading,omitempty"`
	ShortTermForecasting *ShortTermForecastingSettings `json:"shortTermForecasting,omitempty"`
	TimeOff              *TimeOffSettingsRequest       `json:"timeOff,omitempty"`
}

type CreatePlanningGroupRequest struct {
	Name                  string              `json:"name,omitempty"`
	RoutePaths            []*RoutePathRequest `json:"routePaths,omitempty"`
	ServiceGoalTemplateId string              `json:"serviceGoalTemplateId,omitempty"`
}

type CreateScheduleBid struct {
	AgentRankingType         string                            `json:"agentRankingType,omitempty"`
	BidWindowEndDate         string                            `json:"bidWindowEndDate,omitempty"`
	BidWindowStartDate       string                            `json:"bidWindowStartDate,omitempty"`
	EffectiveDate            string                            `json:"effectiveDate,omitempty"`
	EndOverridesAndRotations bool                              `json:"endOverridesAndRotations,omitempty"`
	Forecast                 *BuShortTermForecastWeekReference `json:"forecast,omitempty"`
	Name                     string                            `json:"name,omitempty"`
	RankingTiebreakerType    string                            `json:"rankingTiebreakerType,omitempty"`
	WeeksToSchedule          int                               `json:"weeksToSchedule,omitempty"`
}

type CreateServiceGoalTemplate struct {
	AbandonRate          *BuAbandonRate                     `json:"abandonRate,omitempty"`
	AverageSpeedOfAnswer *BuAverageSpeedOfAnswer            `json:"averageSpeedOfAnswer,omitempty"`
	ImpactOverride       *ServiceGoalTemplateImpactOverride `json:"impactOverride,omitempty"`
	Name                 string                             `json:"name,omitempty"`
	ServiceLevel         *BuServiceLevel                    `json:"serviceLevel,omitempty"`
}

type CreateStaffingGroupAllocation struct {
	InitialAttritionPercentage            float64 `json:"initialAttritionPercentage,omitempty"`
	InitialShrinkagePercentage            float64 `json:"initialShrinkagePercentage,omitempty"`
	StaffingGroupId                       string  `json:"staffingGroupId,omitempty"`
	StartingWeeklyFullTimeEquivalentCount float64 `json:"startingWeeklyFullTimeEquivalentCount,omitempty"`
}

type CreateStaffingGroupRequest struct {
	ManagementUnitId string   `json:"managementUnitId,omitempty"`
	Name             string   `json:"name,omitempty"`
	PlanningGroupIds []string `json:"planningGroupIds,omitempty"`
	UserIds          []string `json:"userIds,omitempty"`
}

type CreateTimeOffLimitRequest struct {
	DefaultLimitMinutes int    `json:"defaultLimitMinutes,omitempty"`
	Granularity         string `json:"granularity,omitempty"`
}

type CreateTimeOffPlanBusinessUnitAssociation struct {
	ManagementUnitIds []string `json:"managementUnitIds,omitempty"`
	StaffingGroupIds  []string `json:"staffingGroupIds,omitempty"`
}

type CreateTimeOffPlanManagementUnitAssociation struct {
	ManagementUnitId string   `json:"managementUnitId,omitempty"`
	StaffingGroupIds []string `json:"staffingGroupIds,omitempty"`
}

type CreateTimeOffPlanRequest struct {
	Active                              bool             `json:"active,omitempty"`
	ActivityCodeIds                     []string         `json:"activityCodeIds,omitempty"`
	AutoApprovalRule                    string           `json:"autoApprovalRule,omitempty"`
	DaysBeforeStartToExpireFromWaitlist int              `json:"daysBeforeStartToExpireFromWaitlist,omitempty"`
	HrisTimeOffType                     *HrisTimeOffType `json:"hrisTimeOffType,omitempty"`
	Name                                string           `json:"name,omitempty"`
	TimeOffLimitIds                     []string         `json:"timeOffLimitIds,omitempty"`
}

type CreateWorkPlan struct {
	Agents                                           []*UserReference               `json:"agents,omitempty"`
	ConstrainMaximumConsecutiveWorkingDays           bool                           `json:"constrainMaximumConsecutiveWorkingDays,omitempty"`
	ConstrainMaximumConsecutiveWorkingWeekends       bool                           `json:"constrainMaximumConsecutiveWorkingWeekends,omitempty"`
	ConstrainMaximumWorkingWeekendsPerPlanningPeriod bool                           `json:"constrainMaximumWorkingWeekendsPerPlanningPeriod,omitempty"`
	ConstrainMinimumTimeBetweenShifts                bool                           `json:"constrainMinimumTimeBetweenShifts,omitempty"`
	ConstrainPaidTimeGranularity                     bool                           `json:"constrainPaidTimeGranularity,omitempty"`
	ConstrainWeeklyPaidTime                          bool                           `json:"constrainWeeklyPaidTime,omitempty"`
	Enabled                                          bool                           `json:"enabled,omitempty"`
	FlexibleWeeklyPaidTime                           bool                           `json:"flexibleWeeklyPaidTime,omitempty"`
	MaximumConsecutiveWorkingDays                    int                            `json:"maximumConsecutiveWorkingDays,omitempty"`
	MaximumConsecutiveWorkingWeekends                int                            `json:"maximumConsecutiveWorkingWeekends,omitempty"`
	MaximumDays                                      int                            `json:"maximumDays,omitempty"`
	MaximumDaysOffPerPlanningPeriod                  int                            `json:"maximumDaysOffPerPlanningPeriod,omitempty"`
	MaximumPaidMinutesPerPlanningPeriod              int                            `json:"maximumPaidMinutesPerPlanningPeriod,omitempty"`
	MaximumWorkingWeekendsPerPlanningPeriod          int                            `json:"maximumWorkingWeekendsPerPlanningPeriod,omitempty"`
	MinimumConsecutiveNonWorkingMinutesPerWeek       int                            `json:"minimumConsecutiveNonWorkingMinutesPerWeek,omitempty"`
	MinimumDaysOffPerPlanningPeriod                  int                            `json:"minimumDaysOffPerPlanningPeriod,omitempty"`
	MinimumPaidMinutesPerPlanningPeriod              int                            `json:"minimumPaidMinutesPerPlanningPeriod,omitempty"`
	MinimumShiftStartDistanceMinutes                 int                            `json:"minimumShiftStartDistanceMinutes,omitempty"`
	MinimumTimeBetweenShiftsMinutes                  int                            `json:"minimumTimeBetweenShiftsMinutes,omitempty"`
	MinimumWorkingDaysPerWeek                        int                            `json:"minimumWorkingDaysPerWeek,omitempty"`
	Name                                             string                         `json:"name,omitempty"`
	OptionalDays                                     *SetWrapperDayOfWeek           `json:"optionalDays,omitempty"`
	PaidTimeGranularityMinutes                       int                            `json:"paidTimeGranularityMinutes,omitempty"`
	ShiftStartVariancePeriod                         string                         `json:"shiftStartVariancePeriod,omitempty"`
	ShiftStartVarianceType                           string                         `json:"shiftStartVarianceType,omitempty"`
	ShiftStartVariances                              *ListWrapperShiftStartVariance `json:"shiftStartVariances,omitempty"`
	Shifts                                           []*CreateWorkPlanShift         `json:"shifts,omitempty"`
	WeeklyExactPaidMinutes                           int                            `json:"weeklyExactPaidMinutes,omitempty"`
	WeeklyMaximumPaidMinutes                         int                            `json:"weeklyMaximumPaidMinutes,omitempty"`
	WeeklyMinimumPaidMinutes                         int                            `json:"weeklyMinimumPaidMinutes,omitempty"`
}

type CreateWorkPlanActivity struct {
	ActivityCodeId                     string `json:"activityCodeId,omitempty"`
	CountsAsContiguousWorkTime         bool   `json:"countsAsContiguousWorkTime,omitempty"`
	CountsAsPaidTime                   bool   `json:"countsAsPaidTime,omitempty"`
	Description                        string `json:"description,omitempty"`
	EarliestStartTimeMinutes           int    `json:"earliestStartTimeMinutes,omitempty"`
	ExactStartTimeMinutes              int    `json:"exactStartTimeMinutes,omitempty"`
	FlexibleStartTime                  bool   `json:"flexibleStartTime,omitempty"`
	LatestStartTimeMinutes             int    `json:"latestStartTimeMinutes,omitempty"`
	LengthMinutes                      int    `json:"lengthMinutes,omitempty"`
	MaximumLengthFromShiftEndMinutes   int    `json:"maximumLengthFromShiftEndMinutes,omitempty"`
	MinimumLengthFromShiftEndMinutes   int    `json:"minimumLengthFromShiftEndMinutes,omitempty"`
	MinimumLengthFromShiftStartMinutes int    `json:"minimumLengthFromShiftStartMinutes,omitempty"`
	StartTimeIncrementMinutes          int    `json:"startTimeIncrementMinutes,omitempty"`
	StartTimeIsRelativeToShiftStart    bool   `json:"startTimeIsRelativeToShiftStart,omitempty"`
}

type CreateWorkPlanBid struct {
	AgentRankingType              string                            `json:"agentRankingType,omitempty"`
	BidWindowEndDate              string                            `json:"bidWindowEndDate,omitempty"`
	BidWindowStartDate            string                            `json:"bidWindowStartDate,omitempty"`
	EffectiveDate                 string                            `json:"effectiveDate,omitempty"`
	EndOverridesAndRotations      bool                              `json:"endOverridesAndRotations,omitempty"`
	Forecast                      *BuShortTermForecastWeekReference `json:"forecast,omitempty"`
	Name                          string                            `json:"name,omitempty"`
	RankingTiebreakerType         string                            `json:"rankingTiebreakerType,omitempty"`
	WorkPlanFieldsVisibleToAgents []string                          `json:"workPlanFieldsVisibleToAgents,omitempty"`
}

type CreateWorkPlanShift struct {
	Activities                           []*CreateWorkPlanActivity       `json:"activities,omitempty"`
	ConstrainContiguousWorkTime          bool                            `json:"constrainContiguousWorkTime,omitempty"`
	ConstrainDayOff                      bool                            `json:"constrainDayOff,omitempty"`
	ConstrainEarliestStopTime            bool                            `json:"constrainEarliestStopTime,omitempty"`
	ConstrainLatestStopTime              bool                            `json:"constrainLatestStopTime,omitempty"`
	ConstrainStopTime                    bool                            `json:"constrainStopTime,omitempty"`
	DayOffRule                           string                          `json:"dayOffRule,omitempty"`
	Days                                 *SetWrapperDayOfWeek            `json:"days,omitempty"`
	EarliestStartTimeMinutesFromMidnight int                             `json:"earliestStartTimeMinutesFromMidnight,omitempty"`
	EarliestStopTimeMinutesFromMidnight  int                             `json:"earliestStopTimeMinutesFromMidnight,omitempty"`
	ExactPaidTimeMinutes                 int                             `json:"exactPaidTimeMinutes,omitempty"`
	ExactStartTimeMinutesFromMidnight    int                             `json:"exactStartTimeMinutesFromMidnight,omitempty"`
	FlexiblePaidTime                     bool                            `json:"flexiblePaidTime,omitempty"`
	FlexibleStartTime                    bool                            `json:"flexibleStartTime,omitempty"`
	LatestStartTimeMinutesFromMidnight   int                             `json:"latestStartTimeMinutesFromMidnight,omitempty"`
	LatestStopTimeMinutesFromMidnight    int                             `json:"latestStopTimeMinutesFromMidnight,omitempty"`
	MaximumContiguousWorkTimeMinutes     int                             `json:"maximumContiguousWorkTimeMinutes,omitempty"`
	MaximumPaidTimeMinutes               int                             `json:"maximumPaidTimeMinutes,omitempty"`
	MinimumContiguousWorkTimeMinutes     int                             `json:"minimumContiguousWorkTimeMinutes,omitempty"`
	MinimumPaidTimeMinutes               int                             `json:"minimumPaidTimeMinutes,omitempty"`
	Name                                 string                          `json:"name,omitempty"`
	PlanningPeriodConstraints            *PlanningPeriodShiftConstraints `json:"planningPeriodConstraints,omitempty"`
	StartIncrementMinutes                int                             `json:"startIncrementMinutes,omitempty"`
}

type CsvExportErrorDetails struct {
	ErrorCode    string `json:"errorCode,omitempty"`
	ErrorMessage string `json:"errorMessage,omitempty"`
}

type CurrentAgentAdherenceAdjustment struct {
	Agent          *UserReference                           `json:"agent,omitempty"`
	BusinessUnit   *BusinessUnitReference                   `json:"businessUnit,omitempty"`
	Expired        bool                                     `json:"expired,omitempty"`
	Id             string                                   `json:"id,omitempty"`
	LengthMinutes  int                                      `json:"lengthMinutes,omitempty"`
	ManagementUnit *ManagementUnitReference                 `json:"managementUnit,omitempty"`
	Metadata       *WfmVersionedEntityMetadata              `json:"metadata,omitempty"`
	ReasonCode     *AdherenceAdjustmentsReasonCodeReference `json:"reasonCode,omitempty"`
	ReviewedBy     *UserReference                           `json:"reviewedBy,omitempty"`
	ReviewedDate   string                                   `json:"reviewedDate,omitempty"`
	ReviewerNotes  string                                   `json:"reviewerNotes,omitempty"`
	SelfUri        string                                   `json:"selfUri,omitempty"`
	StartDate      string                                   `json:"startDate,omitempty"`
	Status         string                                   `json:"status,omitempty"`
	SubmitterNotes string                                   `json:"submitterNotes,omitempty"`
}

type CurrentAgentCursorAdherenceAdjustmentsListing struct {
	Entities    []*CurrentAgentAdherenceAdjustment `json:"entities,omitempty"`
	NextUri     string                             `json:"nextUri,omitempty"`
	PreviousUri string                             `json:"previousUri,omitempty"`
	SelfUri     string                             `json:"selfUri,omitempty"`
}

type CurrentUserScheduleRequestBody struct {
	EndDate       string `json:"endDate,omitempty"`
	LoadFullWeeks bool   `json:"loadFullWeeks,omitempty"`
	StartDate     string `json:"startDate,omitempty"`
}

type CurrentUserTimeOffIntegrationStatusRequest struct {
	TimeOffRequestIds []string `json:"timeOffRequestIds,omitempty"`
}

type CursorAdherenceAdjustmentsListing struct {
	Entities    []*AdherenceAdjustment `json:"entities,omitempty"`
	NextUri     string                 `json:"nextUri,omitempty"`
	PreviousUri string                 `json:"previousUri,omitempty"`
	SelfUri     string                 `json:"selfUri,omitempty"`
}

type DailyPossibleShift struct {
	DayOfWeek                             string `json:"dayOfWeek,omitempty"`
	EarliestShiftStartMinutesFromMidnight int    `json:"earliestShiftStartMinutesFromMidnight,omitempty"`
	IntervalScheduleProbabilities         []int  `json:"intervalScheduleProbabilities,omitempty"`
	MaximumPaidTimeMinutes                int    `json:"maximumPaidTimeMinutes,omitempty"`
	MinimumPaidTimeMinutes                int    `json:"minimumPaidTimeMinutes,omitempty"`
	Required                              bool   `json:"required,omitempty"`
}

type DateRange struct {
	EndDate   string `json:"endDate,omitempty"`
	StartDate string `json:"startDate,omitempty"`
}

type DateRangeWithOptionalEnd struct {
	EndBusinessUnitDate   string `json:"endBusinessUnitDate,omitempty"`
	StartBusinessUnitDate string `json:"startBusinessUnitDate,omitempty"`
}

type DayOfWeekMinimums struct {
	DaysOfWeek   []string `json:"daysOfWeek,omitempty"`
	MinimumValue float64  `json:"minimumValue,omitempty"`
}

type DecisionMetricsData struct {
	Metadata        *WfmEntityMetadata `json:"metadata,omitempty"`
	PerformanceRank int                `json:"performanceRank,omitempty"`
	TieBreakerValue int                `json:"tieBreakerValue,omitempty"`
	User            *UserReference     `json:"user,omitempty"`
}

type DecisionMetricsJobReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type DecisionMetricsResponse struct {
	Entities []*DecisionMetricsData `json:"entities,omitempty"`
}

type DecisionMetricsUpdateError struct {
	Errors []string       `json:"errors,omitempty"`
	User   *UserReference `json:"user,omitempty"`
}

type DecisionMetricsUpdateJobRequest struct {
	UploadKey string `json:"uploadKey,omitempty"`
}

type DecisionMetricsUpdateJobResponse struct {
	Job          *DecisionMetricsJobReference  `json:"job,omitempty"`
	Metadata     *WfmEntityMetadata            `json:"metadata,omitempty"`
	Status       string                        `json:"status,omitempty"`
	UpdateErrors []*DecisionMetricsUpdateError `json:"updateErrors,omitempty"`
	UploadKey    string                        `json:"uploadKey,omitempty"`
}

type DecisionMetricsUploadData struct {
	PerformanceRank *ValueWrapperInteger `json:"performanceRank,omitempty"`
	TieBreakerValue *ValueWrapperInteger `json:"tieBreakerValue,omitempty"`
	UserId          string               `json:"userId,omitempty"`
}

type DecisionMetricsUploadResponse struct {
	Headers          map[string]any               `json:"headers,omitempty"`
	UploadBodySchema *DecisionMetricsUploadSchema `json:"uploadBodySchema,omitempty"`
	UploadKey        string                       `json:"uploadKey,omitempty"`
	Url              string                       `json:"url,omitempty"`
}

type DecisionMetricsUploadSchema struct {
	UserMetrics []*DecisionMetricsUploadData `json:"userMetrics,omitempty"`
}

type DeletableUserReference struct {
	Delete  bool   `json:"delete,omitempty"`
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type Detail struct {
	EntityId   string `json:"entityId,omitempty"`
	EntityName string `json:"entityName,omitempty"`
	ErrorCode  string `json:"errorCode,omitempty"`
	FieldName  string `json:"fieldName,omitempty"`
}

type DivisionReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type EntityListing struct {
	Entities []map[string]any `json:"entities,omitempty"`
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

type EstimateAvailableFullDayTimeOffRequest struct {
	Date                     string `json:"date,omitempty"`
	RequestedDurationMinutes int    `json:"requestedDurationMinutes,omitempty"`
}

type EstimateAvailableFullDayTimeOffResponse struct {
	Date                       string `json:"date,omitempty"`
	DurationMinutes            int    `json:"durationMinutes,omitempty"`
	EarliestStartOffsetMinutes int    `json:"earliestStartOffsetMinutes,omitempty"`
	Flexible                   bool   `json:"flexible,omitempty"`
	LatestEndOffsetMinutes     int    `json:"latestEndOffsetMinutes,omitempty"`
	OverrideDateType           string `json:"overrideDateType,omitempty"`
	PayableMinutes             int    `json:"payableMinutes,omitempty"`
}

type EstimateAvailablePartialDayTimeOffRequest struct {
	Date                     string `json:"date,omitempty"`
	RequestedDurationMinutes int    `json:"requestedDurationMinutes,omitempty"`
}

type EstimateAvailablePartialDayTimeOffResponse struct {
	Date             string `json:"date,omitempty"`
	DurationMinutes  int    `json:"durationMinutes,omitempty"`
	Flexible         bool   `json:"flexible,omitempty"`
	OverrideDateType string `json:"overrideDateType,omitempty"`
	PayableMinutes   int    `json:"payableMinutes,omitempty"`
}

type EstimateAvailableTimeOffRequest struct {
	ActivityCodeId  string                                       `json:"activityCodeId,omitempty"`
	FullDayDates    []*EstimateAvailableFullDayTimeOffRequest    `json:"fullDayDates,omitempty"`
	Paid            bool                                         `json:"paid,omitempty"`
	PartialDayDates []*EstimateAvailablePartialDayTimeOffRequest `json:"partialDayDates,omitempty"`
}

type EstimateAvailableTimeOffResponse struct {
	ActivityCodeId  string                                        `json:"activityCodeId,omitempty"`
	FullDayDates    []*EstimateAvailableFullDayTimeOffResponse    `json:"fullDayDates,omitempty"`
	Paid            bool                                          `json:"paid,omitempty"`
	PartialDayDates []*EstimateAvailablePartialDayTimeOffResponse `json:"partialDayDates,omitempty"`
	User            *UserReference                                `json:"user,omitempty"`
}

type EvaluateShiftTradeListJobRequest struct {
	ManagementUnitIds []string `json:"managementUnitIds,omitempty"`
	WeekDates         []string `json:"weekDates,omitempty"`
}

type EvaluateShiftTradeListJobResponseItem struct {
	Entities []*EvaluatedShiftTradeResponseItem `json:"entities,omitempty"`
}

type EvaluateTimeOffAutoApproval struct {
	Metadata         *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	TimeOffRequestId string                      `json:"timeOffRequestId,omitempty"`
	UserId           string                      `json:"userId,omitempty"`
}

type EvaluateTimeOffJobReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	Status  string `json:"status,omitempty"`
}

type EvaluateTimeOffJobResponse struct {
	Job *EvaluateTimeOffJobReference `json:"job,omitempty"`
}

type EvaluateTimeOffRequest struct {
	Entities []*EvaluateTimeOffAutoApproval `json:"entities,omitempty"`
}

type EvaluateTimeOffResponse struct {
	Error   *ErrorBody                        `json:"error,omitempty"`
	Id      string                            `json:"id,omitempty"`
	Result  *TimeOffRequestBulkEvaluateResult `json:"result,omitempty"`
	SelfUri string                            `json:"selfUri,omitempty"`
	Status  string                            `json:"status,omitempty"`
}

type EvaluatedShiftTradeResponseItem struct {
	MatchReview *ShiftTradeMatchReviewResponse `json:"matchReview,omitempty"`
	Trade       *ShiftTradeResponseItem        `json:"trade,omitempty"`
}

type FixedAvailability struct {
	AvailabilityRange *AvailabilityRange      `json:"availabilityRange,omitempty"`
	DateRange         *RequiredLocalDateRange `json:"dateRange,omitempty"`
	DaysOfWeek        []string                `json:"daysOfWeek,omitempty"`
}

type ForecastAbandonRateResponse struct {
	Percent int `json:"percent,omitempty"`
}

type ForecastAverageSpeedOfAnswerResponse struct {
	Seconds int `json:"seconds,omitempty"`
}

type ForecastInputPlanningGroupData struct {
	CapacityPlanForecastMetrics *CapacityPlanForecastMetrics `json:"capacityPlanForecastMetrics,omitempty"`
	PlanningGroupId             string                       `json:"planningGroupId,omitempty"`
}

type ForecastMetadata struct {
	DateCreated             string `json:"dateCreated,omitempty"`
	DateStart               string `json:"dateStart,omitempty"`
	ForecastId              string `json:"forecastId,omitempty"`
	IntervalLengthInMinutes string `json:"intervalLengthInMinutes,omitempty"`
	Source                  string `json:"source,omitempty"`
	TimeZone                string `json:"timeZone,omitempty"`
}

type ForecastPlanningGroupData struct {
	AverageHandleTimeSecondsPerInterval []float64 `json:"averageHandleTimeSecondsPerInterval,omitempty"`
	OfferedPerInterval                  []float64 `json:"offeredPerInterval,omitempty"`
	PlanningGroupId                     string    `json:"planningGroupId,omitempty"`
}

type ForecastPlanningGroupResponse struct {
	Id                  string                               `json:"id,omitempty"`
	Name                string                               `json:"name,omitempty"`
	RoutePaths          []*RoutePathResponse                 `json:"routePaths,omitempty"`
	ServiceGoalTemplate *ForecastServiceGoalTemplateResponse `json:"serviceGoalTemplate,omitempty"`
}

type ForecastPlanningGroupsResponse struct {
	BusinessUnitServiceGoalImpact *WfmServiceGoalImpactSettings    `json:"businessUnitServiceGoalImpact,omitempty"`
	Entities                      []*ForecastPlanningGroupResponse `json:"entities,omitempty"`
}

type ForecastServiceGoalTemplateImpactOverrideResponse struct {
	AbandonRate          *WfmServiceGoalImpact `json:"abandonRate,omitempty"`
	AverageSpeedOfAnswer *WfmServiceGoalImpact `json:"averageSpeedOfAnswer,omitempty"`
	ServiceLevel         *WfmServiceGoalImpact `json:"serviceLevel,omitempty"`
}

type ForecastServiceGoalTemplateResponse struct {
	AbandonRate          *ForecastAbandonRateResponse                       `json:"abandonRate,omitempty"`
	AverageSpeedOfAnswer *ForecastAverageSpeedOfAnswerResponse              `json:"averageSpeedOfAnswer,omitempty"`
	ImpactOverride       *ForecastServiceGoalTemplateImpactOverrideResponse `json:"impactOverride,omitempty"`
	ServiceLevel         *ForecastServiceLevelResponse                      `json:"serviceLevel,omitempty"`
}

type ForecastServiceLevelResponse struct {
	Percent int `json:"percent,omitempty"`
	Seconds int `json:"seconds,omitempty"`
}

type ForecastSourceDayPointer struct {
	DataKey   string `json:"dataKey,omitempty"`
	Date      string `json:"date,omitempty"`
	DayOfWeek string `json:"dayOfWeek,omitempty"`
	FileName  string `json:"fileName,omitempty"`
	Weight    int    `json:"weight,omitempty"`
}

type GenerateBuForecastRequest struct {
	CanUseForScheduling bool   `json:"canUseForScheduling,omitempty"`
	Description         string `json:"description,omitempty"`
	WeekCount           int    `json:"weekCount,omitempty"`
}

type GetAgentsWorkPlansRequest struct {
	AgentIds  []string `json:"agentIds,omitempty"`
	StartDate string   `json:"startDate,omitempty"`
	WeekCount int      `json:"weekCount,omitempty"`
}

type GroupSettings struct {
	MaximumConcurrentSessions int `json:"maximumConcurrentSessions,omitempty"`
	MaximumGroupSize          int `json:"maximumGroupSize,omitempty"`
	MaximumTotalSessions      int `json:"maximumTotalSessions,omitempty"`
	MinimumGroupSize          int `json:"minimumGroupSize,omitempty"`
}

type HeadcountForecast struct {
	Required                 []*HeadcountInterval `json:"required,omitempty"`
	RequiredWithoutShrinkage []*HeadcountInterval `json:"requiredWithoutShrinkage,omitempty"`
}

type HeadcountInterval struct {
	Interval string  `json:"interval,omitempty"`
	Value    float64 `json:"value,omitempty"`
}

type HistoricalAdherenceActuals struct {
	ActualActivityCategory          string `json:"actualActivityCategory,omitempty"`
	ActualSecondaryPresenceLookupId string `json:"actualSecondaryPresenceLookupId,omitempty"`
	EndOffsetSeconds                int    `json:"endOffsetSeconds,omitempty"`
	StartOffsetSeconds              int    `json:"startOffsetSeconds,omitempty"`
}

type HistoricalAdherenceDayMetrics struct {
	ActualLengthSecs        int     `json:"actualLengthSecs,omitempty"`
	AdherencePercentage     float64 `json:"adherencePercentage,omitempty"`
	AdherenceScheduleSecs   int     `json:"adherenceScheduleSecs,omitempty"`
	ConformanceActualSecs   int     `json:"conformanceActualSecs,omitempty"`
	ConformancePercentage   float64 `json:"conformancePercentage,omitempty"`
	ConformanceScheduleSecs int     `json:"conformanceScheduleSecs,omitempty"`
	DayStartOffsetSecs      int     `json:"dayStartOffsetSecs,omitempty"`
	ExceptionCount          int     `json:"exceptionCount,omitempty"`
	ExceptionDurationSecs   int     `json:"exceptionDurationSecs,omitempty"`
	ImpactSeconds           int     `json:"impactSeconds,omitempty"`
	ScheduleLengthSecs      int     `json:"scheduleLengthSecs,omitempty"`
}

type HistoricalAdherenceExceptionInfo struct {
	ActualActivityCategory              string   `json:"actualActivityCategory,omitempty"`
	ActualActivityCodeId                string   `json:"actualActivityCodeId,omitempty"`
	EndOffsetSeconds                    int      `json:"endOffsetSeconds,omitempty"`
	Impact                              string   `json:"impact,omitempty"`
	RoutingStatus                       string   `json:"routingStatus,omitempty"`
	ScheduledActivityCategory           string   `json:"scheduledActivityCategory,omitempty"`
	ScheduledActivityCodeId             string   `json:"scheduledActivityCodeId,omitempty"`
	ScheduledSecondaryPresenceLookupIds []string `json:"scheduledSecondaryPresenceLookupIds,omitempty"`
	SecondaryPresenceLookupId           string   `json:"secondaryPresenceLookupId,omitempty"`
	StartOffsetSeconds                  int      `json:"startOffsetSeconds,omitempty"`
	SystemPresence                      string   `json:"systemPresence,omitempty"`
}

type HistoricalAdherenceQueryResult struct {
	Actuals               []*HistoricalAdherenceActuals       `json:"actuals,omitempty"`
	ActualsEndDate        string                              `json:"actualsEndDate,omitempty"`
	AdherencePercentage   float64                             `json:"adherencePercentage,omitempty"`
	ConformancePercentage float64                             `json:"conformancePercentage,omitempty"`
	DayMetrics            []*HistoricalAdherenceDayMetrics    `json:"dayMetrics,omitempty"`
	EndDate               string                              `json:"endDate,omitempty"`
	ExceptionInfo         []*HistoricalAdherenceExceptionInfo `json:"exceptionInfo,omitempty"`
	Impact                string                              `json:"impact,omitempty"`
	ManagementUnitId      string                              `json:"managementUnitId,omitempty"`
	StartDate             string                              `json:"startDate,omitempty"`
	UserId                string                              `json:"userId,omitempty"`
}

type HistoricalDataDeleteEntity struct {
	RequestId string `json:"requestId,omitempty"`
	Status    string `json:"status,omitempty"`
}

type HistoricalDataDisallowedDeleteEntity struct {
	Reason    string `json:"reason,omitempty"`
	RequestId string `json:"requestId,omitempty"`
}

type HistoricalDataJobEntityStatus struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	State   string `json:"state,omitempty"`
}

type HistoricalImportDeleteFilesJobRequest struct {
	RequestIds []string `json:"requestIds,omitempty"`
}

type HistoricalImportDeleteFilesJobResponse struct {
	DisallowedEntities []*HistoricalDataDisallowedDeleteEntity `json:"disallowedEntities,omitempty"`
	Entities           []*HistoricalDataDeleteEntity           `json:"entities,omitempty"`
	Id                 string                                  `json:"id,omitempty"`
	SelfUri            string                                  `json:"selfUri,omitempty"`
	State              string                                  `json:"state,omitempty"`
}

type HistoricalImportOverallDeleteStatusResponse struct {
	Entities []*HistoricalDataJobEntityStatus `json:"entities,omitempty"`
	Status   string                           `json:"status,omitempty"`
}

type HistoricalImportStatus struct {
	Active            bool   `json:"active,omitempty"`
	DateCreated       string `json:"dateCreated,omitempty"`
	DateImportEnded   string `json:"dateImportEnded,omitempty"`
	DateImportStarted string `json:"dateImportStarted,omitempty"`
	DateModified      string `json:"dateModified,omitempty"`
	Error             string `json:"error,omitempty"`
	FileName          string `json:"fileName,omitempty"`
	FileSize          int64  `json:"fileSize,omitempty"`
	RequestId         string `json:"requestId,omitempty"`
	Status            string `json:"status,omitempty"`
	Type              string `json:"type,omitempty"`
}

type HistoricalImportStatusJobResponse struct {
	Id                 string                  `json:"id,omitempty"`
	ImportStatusResult *HistoricalImportStatus `json:"importStatusResult,omitempty"`
	SelfUri            string                  `json:"selfUri,omitempty"`
}

type HistoricalImportStatusListing struct {
	DownloadUrl string                    `json:"downloadUrl,omitempty"`
	Entities    []*HistoricalImportStatus `json:"entities,omitempty"`
}

type HistoricalShrinkageActivityCategoryResponse struct {
	ActivityCategory             string                                     `json:"activityCategory,omitempty"`
	ShrinkageForActivityCategory *HistoricalShrinkageAggregateResponse      `json:"shrinkageForActivityCategory,omitempty"`
	ShrinkageForActivityCodes    []*HistoricalShrinkageActivityCodeResponse `json:"shrinkageForActivityCodes,omitempty"`
}

type HistoricalShrinkageActivityCodeResponse struct {
	ActivityCodeId           string                                `json:"activityCodeId,omitempty"`
	ShrinkageForActivityCode *HistoricalShrinkageAggregateResponse `json:"shrinkageForActivityCode,omitempty"`
}

type HistoricalShrinkageAggregateResponse struct {
	ActualShrinkagePercent    float64 `json:"actualShrinkagePercent,omitempty"`
	ActualShrinkageSeconds    int     `json:"actualShrinkageSeconds,omitempty"`
	PaidShrinkageSeconds      int     `json:"paidShrinkageSeconds,omitempty"`
	PlannedShrinkageSeconds   int     `json:"plannedShrinkageSeconds,omitempty"`
	ScheduledShrinkagePercent float64 `json:"scheduledShrinkagePercent,omitempty"`
	ScheduledShrinkageSeconds int     `json:"scheduledShrinkageSeconds,omitempty"`
	UnpaidShrinkageSeconds    int     `json:"unpaidShrinkageSeconds,omitempty"`
	UnplannedShrinkageSeconds int     `json:"unplannedShrinkageSeconds,omitempty"`
}

type HistoricalShrinkageResult struct {
	AggregatedShrinkage            *HistoricalShrinkageAggregateResponse          `json:"aggregatedShrinkage,omitempty"`
	BusinessUnitIds                []string                                       `json:"businessUnitIds,omitempty"`
	EndDate                        string                                         `json:"endDate,omitempty"`
	ShrinkageForActivityCategories []*HistoricalShrinkageActivityCategoryResponse `json:"shrinkageForActivityCategories,omitempty"`
	StartDate                      string                                         `json:"startDate,omitempty"`
	TotalLoggedInDurationSeconds   int                                            `json:"totalLoggedInDurationSeconds,omitempty"`
	TotalScheduledDurationSeconds  int                                            `json:"totalScheduledDurationSeconds,omitempty"`
}

type HistoricalShrinkageResultListing struct {
	Entities []*HistoricalShrinkageResult `json:"entities,omitempty"`
}

type HrisTimeOffType struct {
	HrisIntegrationId string `json:"hrisIntegrationId,omitempty"`
	Id                string `json:"id,omitempty"`
	Name              string `json:"name,omitempty"`
	SecondaryId       string `json:"secondaryId,omitempty"`
}

type HrisTimeOffTypeResponse struct {
	Id          string `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	SecondaryId string `json:"secondaryId,omitempty"`
}

type HrisTimeOffTypesJobReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	Status  string `json:"status,omitempty"`
}

type HrisTimeOffTypesJobResponse struct {
	Entities []*HrisTimeOffTypeResponse `json:"entities,omitempty"`
	Status   string                     `json:"status,omitempty"`
}

type HrisTimeOffTypesResponse struct {
	Entities []*HrisTimeOffTypeResponse    `json:"entities,omitempty"`
	Job      *HrisTimeOffTypesJobReference `json:"job,omitempty"`
}

type IgnoredActivityCategories struct {
	Values []string `json:"values,omitempty"`
}

type IgnoredActivityCodeIds struct {
	Values []string `json:"values,omitempty"`
}

type ImportForecastResponse struct {
	OperationId string               `json:"operationId,omitempty"`
	Result      *BuShortTermForecast `json:"result,omitempty"`
	Status      string               `json:"status,omitempty"`
}

type ImportForecastUploadResponse struct {
	Headers          map[string]any                   `json:"headers,omitempty"`
	UploadBodySchema *BuImportShortTermForecastSchema `json:"uploadBodySchema,omitempty"`
	UploadKey        string                           `json:"uploadKey,omitempty"`
	Url              string                           `json:"url,omitempty"`
}

type ImportScheduleUploadResponse struct {
	Headers          map[string]any              `json:"headers,omitempty"`
	UploadBodySchema *ImportScheduleUploadSchema `json:"uploadBodySchema,omitempty"`
	UploadKey        string                      `json:"uploadKey,omitempty"`
	Url              string                      `json:"url,omitempty"`
}

type ImportScheduleUploadSchema struct {
	AgentSchedules    []*BuImportAgentScheduleUploadSchema                             `json:"agentSchedules,omitempty"`
	Description       string                                                           `json:"description,omitempty"`
	HeadcountForecast *BuHeadcountForecastBuPlanningGroupHeadcountForecastUploadSchema `json:"headcountForecast,omitempty"`
	Published         bool                                                             `json:"published,omitempty"`
	ShortTermForecast *BuShortTermForecastReference                                    `json:"shortTermForecast,omitempty"`
	WeekCount         int                                                              `json:"weekCount,omitempty"`
}

type InitiatingAlternativeShift struct {
	Id        string `json:"id,omitempty"`
	StartDate string `json:"startDate,omitempty"`
}

type InitiatingShiftRequestItem struct {
	Id       string               `json:"id,omitempty"`
	Schedule *BuScheduleReference `json:"schedule,omitempty"`
	WeekDate string               `json:"weekDate,omitempty"`
}

type IntradayPerformancePredictionData struct {
	AverageSpeedOfAnswerSeconds float64 `json:"averageSpeedOfAnswerSeconds,omitempty"`
	OccupancyPercent            float64 `json:"occupancyPercent,omitempty"`
	ServiceLevelPercent         float64 `json:"serviceLevelPercent,omitempty"`
}

type IntradayPlanningGroupRequest struct {
	BusinessUnitDate      string   `json:"businessUnitDate,omitempty"`
	Categories            []string `json:"categories,omitempty"`
	IntervalLengthMinutes int      `json:"intervalLengthMinutes,omitempty"`
	PlanningGroupIds      []string `json:"planningGroupIds,omitempty"`
}

type LanguageReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type Limit struct {
	Key       string `json:"key,omitempty"`
	Namespace string `json:"namespace,omitempty"`
	Value     int64  `json:"value,omitempty"`
}

type ListAlternativeShiftTradesResponse struct {
	Job    *AlternativeShiftJobResponse  `json:"job,omitempty"`
	Result *AlternativeShiftTradeListing `json:"result,omitempty"`
}

type ListWrapperAgentWorkPlanField struct {
	Values []string `json:"values,omitempty"`
}

type ListWrapperAlternativeShiftBuSettingsActivityCategory struct {
	Values []string `json:"values,omitempty"`
}

type ListWrapperAlternativeShiftBuSettingsGranularity struct {
	Values []string `json:"values,omitempty"`
}

type ListWrapperBidGroupWorkPlanRequest struct {
	Values []*BidGroupWorkPlanRequest `json:"values,omitempty"`
}

type ListWrapperBidGroupWorkPlanRotationRequest struct {
	Values []*BidGroupWorkPlanRotationRequest `json:"values,omitempty"`
}

type ListWrapperFixedAvailability struct {
	Values []*FixedAvailability `json:"values,omitempty"`
}

type ListWrapperInteger struct {
	Values []int `json:"values,omitempty"`
}

type ListWrapperInterval struct {
	Values []string `json:"values,omitempty"`
}

type ListWrapperOverrideDate struct {
	Values []*OverrideDate `json:"values,omitempty"`
}

type ListWrapperPlanningGroupMinimumsRequest struct {
	Values []*PlanningGroupMinimumsRequest `json:"values,omitempty"`
}

type ListWrapperRequiredDateRange struct {
	Values []*RequiredDateRange `json:"values,omitempty"`
}

type ListWrapperScheduleSetRequest struct {
	Values []*ScheduleSetRequest `json:"values,omitempty"`
}

type ListWrapperSecondaryPresence struct {
	Values []*SecondaryPresence `json:"values,omitempty"`
}

type ListWrapperShiftStartVariance struct {
	Values []*ShiftStartVariance `json:"values,omitempty"`
}

type ListWrapperString struct {
	Values []string `json:"values,omitempty"`
}

type LocalDateRange struct {
	EndDate   string `json:"endDate,omitempty"`
	StartDate string `json:"startDate,omitempty"`
}

type LongTermForecastPlanningGroupData struct {
	AverageHandleTimeSecondsPerDay []float64 `json:"averageHandleTimeSecondsPerDay,omitempty"`
	OfferedPerDay                  []float64 `json:"offeredPerDay,omitempty"`
	PlanningGroupId                string    `json:"planningGroupId,omitempty"`
}

type LongTermForecastResult struct {
	PlanningGroups     []*LongTermForecastPlanningGroupData `json:"planningGroups,omitempty"`
	ReferenceStartDate string                               `json:"referenceStartDate,omitempty"`
	WeekCount          int                                  `json:"weekCount,omitempty"`
}

type LongTermForecastResultResponse struct {
	DownloadUrl string                  `json:"downloadUrl,omitempty"`
	Result      *LongTermForecastResult `json:"result,omitempty"`
}

type LongTermRequirements struct {
	DateGenerationStarted string                            `json:"dateGenerationStarted,omitempty"`
	ForecastMetadata      *ForecastMetadata                 `json:"forecastMetadata,omitempty"`
	Months                []string                          `json:"months,omitempty"`
	RequirementResults    []*PlanningGroupRequirementOutput `json:"requirementResults,omitempty"`
}

type LongTermRequirementsErrorDetail struct {
	Description       string `json:"description,omitempty"`
	InternalErrorCode string `json:"internalErrorCode,omitempty"`
}

type LongTermRequirementsResponse struct {
	DownloadUrl          string                `json:"downloadUrl,omitempty"`
	ErrorCode            string                `json:"errorCode,omitempty"`
	LongTermRequirements *LongTermRequirements `json:"longTermRequirements,omitempty"`
	Status               string                `json:"status,omitempty"`
}

type LongTermRequirementsServiceGoal struct {
	AbandonRateGoalPercent       float64 `json:"abandonRateGoalPercent,omitempty"`
	ServiceLevelGoalPercent      float64 `json:"serviceLevelGoalPercent,omitempty"`
	ServiceLevelObjectiveSeconds float64 `json:"serviceLevelObjectiveSeconds,omitempty"`
	TargetAsaSec                 float64 `json:"targetAsaSec,omitempty"`
	UseAbandonRateGoal           bool    `json:"useAbandonRateGoal,omitempty"`
	UseAsaTarget                 bool    `json:"useAsaTarget,omitempty"`
	UseServiceLevelTarget        bool    `json:"useServiceLevelTarget,omitempty"`
}

type LongTermRequirementsServiceGoalDetail struct {
	Id           string                           `json:"id,omitempty"`
	ServiceGoals *LongTermRequirementsServiceGoal `json:"serviceGoals,omitempty"`
}

type ManagementUnit struct {
	BusinessUnit   *BusinessUnitReference          `json:"businessUnit,omitempty"`
	DateModified   string                          `json:"dateModified,omitempty"`
	Division       *DivisionReference              `json:"division,omitempty"`
	Id             string                          `json:"id,omitempty"`
	Metadata       *WfmVersionedEntityMetadata     `json:"metadata,omitempty"`
	ModifiedBy     *UserReference                  `json:"modifiedBy,omitempty"`
	Name           string                          `json:"name,omitempty"`
	SelfUri        string                          `json:"selfUri,omitempty"`
	Settings       *ManagementUnitSettingsResponse `json:"settings,omitempty"`
	StartDayOfWeek string                          `json:"startDayOfWeek,omitempty"`
	TimeZone       string                          `json:"timeZone,omitempty"`
	Version        int                             `json:"version,omitempty"`
}

type ManagementUnitAvailabilitySettingsResponse struct {
	Enabled bool `json:"enabled,omitempty"`
}

type ManagementUnitListing struct {
	Entities    []*ManagementUnit `json:"entities,omitempty"`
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

type ManagementUnitReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ManagementUnitSettingsRequest struct {
	Adherence            *AdherenceSettings            `json:"adherence,omitempty"`
	Metadata             *WfmVersionedEntityMetadata   `json:"metadata,omitempty"`
	Scheduling           *SchedulingSettingsRequest    `json:"scheduling,omitempty"`
	ShiftTrading         *ShiftTradeSettings           `json:"shiftTrading,omitempty"`
	ShortTermForecasting *ShortTermForecastingSettings `json:"shortTermForecasting,omitempty"`
	TimeOff              *TimeOffSettingsRequest       `json:"timeOff,omitempty"`
}

type ManagementUnitSettingsResponse struct {
	Adherence            *AdherenceSettings            `json:"adherence,omitempty"`
	Metadata             *WfmVersionedEntityMetadata   `json:"metadata,omitempty"`
	Scheduling           *SchedulingSettingsResponse   `json:"scheduling,omitempty"`
	ShiftTrading         *ShiftTradeSettings           `json:"shiftTrading,omitempty"`
	ShortTermForecasting *ShortTermForecastingSettings `json:"shortTermForecasting,omitempty"`
	TimeOff              *TimeOffSettingsResponse      `json:"timeOff,omitempty"`
}

type ManagementUnitUserListing struct {
	ManagementUnit *ManagementUnitReference `json:"managementUnit,omitempty"`
	Users          []*UserReference         `json:"users,omitempty"`
}

type MatchShiftTradeJobRequest struct {
	Metadata          *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	ReceivingSchedule *ReceivingScheduleLookup    `json:"receivingSchedule,omitempty"`
	ReceivingShiftId  string                      `json:"receivingShiftId,omitempty"`
	WeekDate          string                      `json:"weekDate,omitempty"`
}

type MatchShiftTradeRequest struct {
	Metadata            *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	ReceivingScheduleId string                      `json:"receivingScheduleId,omitempty"`
	ReceivingShiftId    string                      `json:"receivingShiftId,omitempty"`
}

type MatchShiftTradeResponse struct {
	AdminReviewViolations []*ShiftTradeMatchViolation `json:"adminReviewViolations,omitempty"`
	Trade                 *ShiftTradeResponse         `json:"trade,omitempty"`
	UnevaluatedRules      []string                    `json:"unevaluatedRules,omitempty"`
	Violations            []*ShiftTradeMatchViolation `json:"violations,omitempty"`
}

type MinimumStaffingRequest struct {
	ApplicableIntervals    string                                   `json:"applicableIntervals,omitempty"`
	Enabled                bool                                     `json:"enabled,omitempty"`
	MinimumValue           float64                                  `json:"minimumValue,omitempty"`
	PlanningGroupOverrides *ListWrapperPlanningGroupMinimumsRequest `json:"planningGroupOverrides,omitempty"`
}

type MinimumStaffingResponse struct {
	ApplicableIntervals    string                           `json:"applicableIntervals,omitempty"`
	Enabled                bool                             `json:"enabled,omitempty"`
	Metadata               *WfmVersionedEntityMetadata      `json:"metadata,omitempty"`
	MinimumValue           float64                          `json:"minimumValue,omitempty"`
	PlanningGroupOverrides []*PlanningGroupMinimumsResponse `json:"planningGroupOverrides,omitempty"`
}

type MonthlyPlanningPeriodSettings struct {
	StartDate string `json:"startDate,omitempty"`
}

type MoveAgentResponse struct {
	Result string         `json:"result,omitempty"`
	User   *UserReference `json:"user,omitempty"`
}

type MoveAgentsRequest struct {
	DestinationManagementUnitId string   `json:"destinationManagementUnitId,omitempty"`
	UserIds                     []string `json:"userIds,omitempty"`
}

type MoveAgentsResponse struct {
	DestinationManagementUnit *ManagementUnitReference `json:"destinationManagementUnit,omitempty"`
	RequestingUser            *UserReference           `json:"requestingUser,omitempty"`
	Results                   []*MoveAgentResponse     `json:"results,omitempty"`
}

type MoveManagementUnitRequest struct {
	BusinessUnitId string `json:"businessUnitId,omitempty"`
}

type MoveManagementUnitResponse struct {
	BusinessUnit *BusinessUnitReference `json:"businessUnit,omitempty"`
	Status       string                 `json:"status,omitempty"`
}

type MuAgentQueueTimeRequest struct {
	AgentOnQueueTimes []*AgentQueueTimeRequest `json:"agentOnQueueTimes,omitempty"`
	ManagementUnitId  string                   `json:"managementUnitId,omitempty"`
}

type MuAgentsWorkPlansResult struct {
	Entities               []*AgentWorkPlans `json:"entities,omitempty"`
	ReferenceStartWeekDate string            `json:"referenceStartWeekDate,omitempty"`
	WorkPlanLookup         map[string]any    `json:"workPlanLookup,omitempty"`
}

type MuRescheduleResultWrapper struct {
	AgentSchedules []*BuAgentScheduleRescheduleResponse `json:"agentSchedules,omitempty"`
}

type NotificationsResponse struct {
	Entities []*WfmUserNotification `json:"entities,omitempty"`
}

type OpportunitiesResultWithPagination struct {
	NextStartDate string               `json:"nextStartDate,omitempty"`
	Opportunities []*OpportunityResult `json:"opportunities,omitempty"`
}

type OpportunityEnrollment struct {
	Id string `json:"id,omitempty"`
}

type OpportunityEnrollmentCounts struct {
	Approved  int `json:"approved,omitempty"`
	Denied    int `json:"denied,omitempty"`
	Pending   int `json:"pending,omitempty"`
	Withdrawn int `json:"withdrawn,omitempty"`
}

type OpportunityReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type OpportunityResult struct {
	ActivityCodeId            string                       `json:"activityCodeId,omitempty"`
	AgentCount                int                          `json:"agentCount,omitempty"`
	ApprovalType              string                       `json:"approvalType,omitempty"`
	Capacity                  int                          `json:"capacity,omitempty"`
	ClosedDate                string                       `json:"closedDate,omitempty"`
	DeadlineDate              string                       `json:"deadlineDate,omitempty"`
	Description               string                       `json:"description,omitempty"`
	EndDate                   string                       `json:"endDate,omitempty"`
	EnrollmentCounts          *OpportunityEnrollmentCounts `json:"enrollmentCounts,omitempty"`
	EnrollmentProcessingCount int                          `json:"enrollmentProcessingCount,omitempty"`
	Id                        string                       `json:"id,omitempty"`
	Metadata                  *WfmVersionedEntityMetadata  `json:"metadata,omitempty"`
	Name                      string                       `json:"name,omitempty"`
	OpenDate                  string                       `json:"openDate,omitempty"`
	PublishedDate             string                       `json:"publishedDate,omitempty"`
	SelfUri                   string                       `json:"selfUri,omitempty"`
	StartDate                 string                       `json:"startDate,omitempty"`
	Status                    string                       `json:"status,omitempty"`
	SystemMessageCode         string                       `json:"systemMessageCode,omitempty"`
}

type OpportunityResultWithAgentIds struct {
	ActivityCodeId            string                       `json:"activityCodeId,omitempty"`
	AgentCount                int                          `json:"agentCount,omitempty"`
	AgentIds                  []string                     `json:"agentIds,omitempty"`
	ApprovalType              string                       `json:"approvalType,omitempty"`
	Capacity                  int                          `json:"capacity,omitempty"`
	ClosedDate                string                       `json:"closedDate,omitempty"`
	DeadlineDate              string                       `json:"deadlineDate,omitempty"`
	Description               string                       `json:"description,omitempty"`
	EndDate                   string                       `json:"endDate,omitempty"`
	EnrollmentCounts          *OpportunityEnrollmentCounts `json:"enrollmentCounts,omitempty"`
	EnrollmentProcessingCount int                          `json:"enrollmentProcessingCount,omitempty"`
	Id                        string                       `json:"id,omitempty"`
	Metadata                  *WfmVersionedEntityMetadata  `json:"metadata,omitempty"`
	Name                      string                       `json:"name,omitempty"`
	OpenDate                  string                       `json:"openDate,omitempty"`
	PublishedDate             string                       `json:"publishedDate,omitempty"`
	SelfUri                   string                       `json:"selfUri,omitempty"`
	StartDate                 string                       `json:"startDate,omitempty"`
	Status                    string                       `json:"status,omitempty"`
	SystemMessageCode         string                       `json:"systemMessageCode,omitempty"`
}

type OverrideDate struct {
	Date string `json:"date,omitempty"`
	Type string `json:"type,omitempty"`
}

type PatchBuReschedulingOptionsManagementUnitRequest struct {
	Applied          bool   `json:"applied,omitempty"`
	ManagementUnitId string `json:"managementUnitId,omitempty"`
}

type PatchBuReschedulingOptionsRequest struct {
	ManagementUnits []*PatchBuReschedulingOptionsManagementUnitRequest `json:"managementUnits,omitempty"`
}

type PatchBuScheduleRunRequest struct {
	ReschedulingOptions *PatchBuReschedulingOptionsRequest `json:"reschedulingOptions,omitempty"`
}

type PatchOpportunityRequest struct {
	ActivityCodeId string                      `json:"activityCodeId,omitempty"`
	AgentIds       *ListWrapperString          `json:"agentIds,omitempty"`
	ApprovalType   string                      `json:"approvalType,omitempty"`
	Capacity       int                         `json:"capacity,omitempty"`
	DeadlineDate   string                      `json:"deadlineDate,omitempty"`
	Description    *ValueWrapperString         `json:"description,omitempty"`
	EndDate        string                      `json:"endDate,omitempty"`
	Metadata       *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	Name           string                      `json:"name,omitempty"`
	OpenDate       *ValueWrapperInstant        `json:"openDate,omitempty"`
	StartDate      string                      `json:"startDate,omitempty"`
}

type PatchShiftTradeRequest struct {
	AcceptableIntervals *ListWrapperInterval        `json:"acceptableIntervals,omitempty"`
	Expiration          *ValueWrapperDate           `json:"expiration,omitempty"`
	Metadata            *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	ReceivingUserId     *ValueWrapperString         `json:"receivingUserId,omitempty"`
}

type PendingAndApprovedOpportunityEnrollmentCounts struct {
	Approved int `json:"approved,omitempty"`
	Pending  int `json:"pending,omitempty"`
}

type PerformancePredictionOutputs struct {
	CalculationIntervalLengthMinutes int                     `json:"calculationIntervalLengthMinutes,omitempty"`
	CalculationStartDate             string                  `json:"calculationStartDate,omitempty"`
	PlanningGroupResults             []*PlanningGroupOutputs `json:"planningGroupResults,omitempty"`
}

type PerformancePredictionRecalculationResponse struct {
	DownloadResult *PerformancePredictionOutputs `json:"downloadResult,omitempty"`
	DownloadUrl    string                        `json:"downloadUrl,omitempty"`
	OperationId    string                        `json:"operationId,omitempty"`
	State          string                        `json:"state,omitempty"`
}

type PerformancePredictionRecalculationUploadResponse struct {
	Headers          map[string]any                     `json:"headers,omitempty"`
	UploadBodySchema *PerformancePredictionUploadSchema `json:"uploadBodySchema,omitempty"`
	UploadKey        string                             `json:"uploadKey,omitempty"`
	Url              string                             `json:"url,omitempty"`
}

type PerformancePredictionResponse struct {
	DownloadResult *PerformancePredictionOutputs `json:"downloadResult,omitempty"`
	DownloadUrl    string                        `json:"downloadUrl,omitempty"`
	Id             string                        `json:"id,omitempty"`
	ScheduleId     string                        `json:"scheduleId,omitempty"`
	SelfUri        string                        `json:"selfUri,omitempty"`
	State          string                        `json:"state,omitempty"`
	WeekDate       string                        `json:"weekDate,omitempty"`
}

type PerformancePredictionUploadSchema struct {
	CalculationStartDate string                     `json:"calculationStartDate,omitempty"`
	OnQueueTimes         []*MuAgentQueueTimeRequest `json:"onQueueTimes,omitempty"`
}

type PlanningGroup struct {
	Id                  string                        `json:"id,omitempty"`
	Metadata            *WfmVersionedEntityMetadata   `json:"metadata,omitempty"`
	Name                string                        `json:"name,omitempty"`
	RoutePaths          []*RoutePathResponse          `json:"routePaths,omitempty"`
	SelfUri             string                        `json:"selfUri,omitempty"`
	ServiceGoalTemplate *ServiceGoalTemplateReference `json:"serviceGoalTemplate,omitempty"`
}

type PlanningGroupList struct {
	Entities []*PlanningGroup            `json:"entities,omitempty"`
	Metadata *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
}

type PlanningGroupMinimumsRequest struct {
	DayOfWeekMinimums []*DayOfWeekMinimums `json:"dayOfWeekMinimums,omitempty"`
	PlanningGroupId   string               `json:"planningGroupId,omitempty"`
}

type PlanningGroupMinimumsResponse struct {
	DayOfWeekMinimums []*DayOfWeekMinimums    `json:"dayOfWeekMinimums,omitempty"`
	PlanningGroup     *PlanningGroupReference `json:"planningGroup,omitempty"`
}

type PlanningGroupOutputs struct {
	AbandonRatePerInterval                 []float64 `json:"abandonRatePerInterval,omitempty"`
	AverageSpeedOfAnswerSecondsPerInterval []float64 `json:"averageSpeedOfAnswerSecondsPerInterval,omitempty"`
	OccupancyPerInterval                   []float64 `json:"occupancyPerInterval,omitempty"`
	PlanningGroupId                        string    `json:"planningGroupId,omitempty"`
	ServiceLevelPerInterval                []float64 `json:"serviceLevelPerInterval,omitempty"`
}

type PlanningGroupReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type PlanningGroupRequirementOutput struct {
	ErrorDetails       []*LongTermRequirementsErrorDetail     `json:"errorDetails,omitempty"`
	Id                 string                                 `json:"id,omitempty"`
	Intervals          []int                                  `json:"intervals,omitempty"`
	ServiceGoalDetails *LongTermRequirementsServiceGoalDetail `json:"serviceGoalDetails,omitempty"`
}

type PlanningGroupToStaffingGroupsListing struct {
	Entities []*PlanningGroupToStaffingGroupsResponse `json:"entities,omitempty"`
}

type PlanningGroupToStaffingGroupsResponse struct {
	PlanningGroup  *PlanningGroupReference   `json:"planningGroup,omitempty"`
	StaffingGroups []*StaffingGroupReference `json:"staffingGroups,omitempty"`
}

type PlanningPeriodSettings struct {
	StartDate string `json:"startDate,omitempty"`
	WeekCount int    `json:"weekCount,omitempty"`
}

type PlanningPeriodShiftConstraints struct {
	Enabled      bool `json:"enabled,omitempty"`
	MaximumCount int  `json:"maximumCount,omitempty"`
	MinimumCount int  `json:"minimumCount,omitempty"`
}

type PossibleWorkShiftsForWeek struct {
	DailyPossibleShifts []*DailyPossibleShift `json:"dailyPossibleShifts,omitempty"`
	Id                  int                   `json:"id,omitempty"`
}

type ProcessScheduleUpdateUploadRequest struct {
	ManagementUnitIdsForAddedTeamUsers []string `json:"managementUnitIdsForAddedTeamUsers,omitempty"`
	TeamIds                            []string `json:"teamIds,omitempty"`
	UploadKey                          string   `json:"uploadKey,omitempty"`
}

type QueryAdherenceExplanationsResponse struct {
	DownloadUrl string                            `json:"downloadUrl,omitempty"`
	Job         *AdherenceExplanationJobReference `json:"job,omitempty"`
	Result      *AdherenceExplanationListing      `json:"result,omitempty"`
}

type QueryAgentScheduleUnavailableTimesRequest struct {
	AgentId  string               `json:"agentId,omitempty"`
	Schedule *BuScheduleReference `json:"schedule,omitempty"`
}

type QueryAgentScheduleUnavailableTimesResponse struct {
	ConsideredInScheduleGeneration     bool                            `json:"consideredInScheduleGeneration,omitempty"`
	ScheduleGenerationUnavailableTimes []*AgentScheduleUnavailableTime `json:"scheduleGenerationUnavailableTimes,omitempty"`
}

type QueryAgentShiftTradeListJobRequest struct {
	WeekDates []string `json:"weekDates,omitempty"`
}

type QueryAgentUnavailableTimesRequest struct {
	EndDate   string `json:"endDate,omitempty"`
	StartDate string `json:"startDate,omitempty"`
}

type QueryAgentUnavailableTimesValidationJobResponse struct {
	Agent   *UserReference                    `json:"agent,omitempty"`
	Error   *ErrorBody                        `json:"error,omitempty"`
	Id      string                            `json:"id,omitempty"`
	Result  *UnavailableTimesValidationResult `json:"result,omitempty"`
	SelfUri string                            `json:"selfUri,omitempty"`
	Status  string                            `json:"status,omitempty"`
}

type QueryAgentsIntegrationsRequest struct {
	AgentIds []string `json:"agentIds,omitempty"`
}

type QueryAvailabilityManagementUnitsSettingsRequest struct {
	ManagementUnitIds []string `json:"managementUnitIds,omitempty"`
}

type QueryAvailabilityManagementUnitsSettingsResponse struct {
	ManagementUnits []*UnavailableTimesManagementUnitSettings `json:"managementUnits,omitempty"`
}

type QueryCapacityPlanStaffingGroupMetricChangeHistory struct {
	QueryEndDate     string   `json:"queryEndDate,omitempty"`
	StaffingGroupIds []string `json:"staffingGroupIds,omitempty"`
}

type QueryEffectiveScheduleSetsRequest struct {
	StartDate string `json:"startDate,omitempty"`
	WeekCount int    `json:"weekCount,omitempty"`
}

type QueryEnrollmentOpportunityResult struct {
	ActivityCodeId   string                                         `json:"activityCodeId,omitempty"`
	Capacity         int                                            `json:"capacity,omitempty"`
	DeadlineDate     string                                         `json:"deadlineDate,omitempty"`
	EndDate          string                                         `json:"endDate,omitempty"`
	EnrollmentCounts *PendingAndApprovedOpportunityEnrollmentCounts `json:"enrollmentCounts,omitempty"`
	Id               string                                         `json:"id,omitempty"`
	Name             string                                         `json:"name,omitempty"`
	StartDate        string                                         `json:"startDate,omitempty"`
	Status           string                                         `json:"status,omitempty"`
}

type QueryExternalActivityOpportunitiesResponse struct {
	ExternalActivities []*QueryExternalActivityOpportunityResult `json:"externalActivities,omitempty"`
}

type QueryExternalActivityOpportunityResult struct {
	Id              string `json:"id,omitempty"`
	OpportunityName string `json:"opportunityName,omitempty"`
}

type QueryOpportunitiesRequest struct {
	Range *RequiredDateRange `json:"range,omitempty"`
}

type QueryOpportunitiesResponse struct {
	DownloadUrl string                             `json:"downloadUrl,omitempty"`
	Result      *OpportunitiesResultWithPagination `json:"result,omitempty"`
}

type QueryOpportunityEnrollmentMetadata struct {
	CreatedBy    *UserReference `json:"createdBy,omitempty"`
	DateCreated  string         `json:"dateCreated,omitempty"`
	DateModified string         `json:"dateModified,omitempty"`
	DateReviewed string         `json:"dateReviewed,omitempty"`
	ModifiedBy   *UserReference `json:"modifiedBy,omitempty"`
	ReviewedBy   *UserReference `json:"reviewedBy,omitempty"`
	Version      int            `json:"version,omitempty"`
}

type QueryOpportunityEnrollmentResult struct {
	Agent             *UserReference                      `json:"agent,omitempty"`
	DenialCode        string                              `json:"denialCode,omitempty"`
	Id                string                              `json:"id,omitempty"`
	Metadata          *QueryOpportunityEnrollmentMetadata `json:"metadata,omitempty"`
	OpportunityId     string                              `json:"opportunityId,omitempty"`
	ReviewNote        string                              `json:"reviewNote,omitempty"`
	Schedule          *BuScheduleReference                `json:"schedule,omitempty"`
	Status            string                              `json:"status,omitempty"`
	SystemMessageCode string                              `json:"systemMessageCode,omitempty"`
}

type QueryOpportunityEnrollmentsRequest struct {
	OpportunityId string             `json:"opportunityId,omitempty"`
	Range         *RequiredDateRange `json:"range,omitempty"`
}

type QueryOpportunityEnrollmentsResponse struct {
	DownloadUrl string                             `json:"downloadUrl,omitempty"`
	Result      *QueryOpportunityEnrollmentsResult `json:"result,omitempty"`
}

type QueryOpportunityEnrollmentsResult struct {
	Enrollments   []*QueryOpportunityEnrollmentResult `json:"enrollments,omitempty"`
	NextStartDate string                              `json:"nextStartDate,omitempty"`
	Opportunities []*QueryEnrollmentOpportunityResult `json:"opportunities,omitempty"`
}

type QueryPlanningGroupToStaffingGroupsRequest struct {
	PlanningGroupIds []string `json:"planningGroupIds,omitempty"`
	StaffingGroupIds []string `json:"staffingGroupIds,omitempty"`
}

type QueryShiftTradeListJobRequest struct {
	ManagementUnitIds []string `json:"managementUnitIds,omitempty"`
	UserIds           []string `json:"userIds,omitempty"`
	WeekDates         []string `json:"weekDates,omitempty"`
}

type QueryTimeOffIntegrationStatusRequest struct {
	TimeOffRequestLookups []*TimeOffRequestLookup `json:"timeOffRequestLookups,omitempty"`
}

type QueryTimeOffLimitValuesForGranularityRequest struct {
	DateRanges []*LocalDateRange `json:"dateRanges,omitempty"`
}

type QueryTimeOffLimitValuesRequest struct {
	ActivityCodeId string            `json:"activityCodeId,omitempty"`
	DateRanges     []*LocalDateRange `json:"dateRanges,omitempty"`
	TimeOffLimitId string            `json:"timeOffLimitId,omitempty"`
}

type QueryTimeOffLimitValuesResponse struct {
	Values []*TimeOffLimitValueRange `json:"values,omitempty"`
}

type QueryUserStaffingGroupListRequest struct {
	UserIds []string `json:"userIds,omitempty"`
}

type QueryWaitlistPositionsRequest struct {
	TimeOffRequests []*UserTimeOffRequestReference `json:"timeOffRequests,omitempty"`
}

type QueryWeekSummaryListJobRequest struct {
	ManagementUnitIds []string `json:"managementUnitIds,omitempty"`
	WeekDates         []string `json:"weekDates,omitempty"`
}

type QueryWeekSummaryListJobResponseItem struct {
	Weeks []*ShiftTradeWeekSummaryResponseItem `json:"weeks,omitempty"`
}

type QueueReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type RealTimeAdherenceExplanation struct {
	Id            string `json:"id,omitempty"`
	LengthMinutes int    `json:"lengthMinutes,omitempty"`
	SelfUri       string `json:"selfUri,omitempty"`
	StartDate     string `json:"startDate,omitempty"`
	Status        string `json:"status,omitempty"`
}

type ReceivingScheduleLookup struct {
	Id string `json:"id,omitempty"`
}

type RecurrenceEndSettings struct {
	LastDate  string `json:"lastDate,omitempty"`
	NoEndDate bool   `json:"noEndDate,omitempty"`
}

type RecurrencePeriod struct {
	Granularity string `json:"granularity,omitempty"`
	Magnitude   int    `json:"magnitude,omitempty"`
}

type RecurrenceSettings struct {
	EndAfter                      *RecurrenceEndSettings `json:"endAfter,omitempty"`
	MinimumTimeBetweenOccurrences *RecurrencePeriod      `json:"minimumTimeBetweenOccurrences,omitempty"`
	RecurrencePeriod              *RecurrencePeriod      `json:"recurrencePeriod,omitempty"`
}

type RecurrenceSettingsBase struct {
	EndAfter *RecurrenceEndSettings `json:"endAfter,omitempty"`
}

type RequiredDateRange struct {
	EndDate   string `json:"endDate,omitempty"`
	StartDate string `json:"startDate,omitempty"`
}

type RequiredLocalDateRange struct {
	EndDate   string `json:"endDate,omitempty"`
	StartDate string `json:"startDate,omitempty"`
}

type ReschedulingManagementUnitResponse struct {
	Applied        bool                     `json:"applied,omitempty"`
	ManagementUnit *ManagementUnitReference `json:"managementUnit,omitempty"`
}

type ReschedulingOptionsRunResponse struct {
	ActivityCodeIds                 []string                              `json:"activityCodeIds,omitempty"`
	ActivitySmoothingType           string                                `json:"activitySmoothingType,omitempty"`
	AgentCount                      int                                   `json:"agentCount,omitempty"`
	DoNotChangeDailyPaidTime        bool                                  `json:"doNotChangeDailyPaidTime,omitempty"`
	DoNotChangeManuallyEditedShifts bool                                  `json:"doNotChangeManuallyEditedShifts,omitempty"`
	DoNotChangeShiftStartTimes      bool                                  `json:"doNotChangeShiftStartTimes,omitempty"`
	DoNotChangeWeeklyPaidTime       bool                                  `json:"doNotChangeWeeklyPaidTime,omitempty"`
	EndDate                         string                                `json:"endDate,omitempty"`
	ExistingSchedule                *BuScheduleReference                  `json:"existingSchedule,omitempty"`
	InduceScheduleVariability       bool                                  `json:"induceScheduleVariability,omitempty"`
	ManagementUnits                 []*ReschedulingManagementUnitResponse `json:"managementUnits,omitempty"`
	StartDate                       string                                `json:"startDate,omitempty"`
	UseUnavailableTimesSnapshot     bool                                  `json:"useUnavailableTimesSnapshot,omitempty"`
}

type RoutePathRequest struct {
	LanguageId          string                      `json:"languageId,omitempty"`
	MediaType           string                      `json:"mediaType,omitempty"`
	QueueId             string                      `json:"queueId,omitempty"`
	SkillIds            []string                    `json:"skillIds,omitempty"`
	SourcePlanningGroup *SourcePlanningGroupRequest `json:"sourcePlanningGroup,omitempty"`
}

type RoutePathResponse struct {
	Language  *LanguageReference       `json:"language,omitempty"`
	MediaType string                   `json:"mediaType,omitempty"`
	Queue     *QueueReference          `json:"queue,omitempty"`
	Skills    []*RoutingSkillReference `json:"skills,omitempty"`
}

type RoutingSkillReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ScheduleBid struct {
	AgentRankingType         string                            `json:"agentRankingType,omitempty"`
	BidType                  string                            `json:"bidType,omitempty"`
	BidWindowEndDate         string                            `json:"bidWindowEndDate,omitempty"`
	BidWindowStartDate       string                            `json:"bidWindowStartDate,omitempty"`
	EffectiveDate            string                            `json:"effectiveDate,omitempty"`
	EndDate                  string                            `json:"endDate,omitempty"`
	EndOverridesAndRotations bool                              `json:"endOverridesAndRotations,omitempty"`
	Forecast                 *BuShortTermForecastWeekReference `json:"forecast,omitempty"`
	Id                       string                            `json:"id,omitempty"`
	Metadata                 *WorkPlanBidMetadata              `json:"metadata,omitempty"`
	Name                     string                            `json:"name,omitempty"`
	PublishedDate            string                            `json:"publishedDate,omitempty"`
	RankingTiebreakerType    string                            `json:"rankingTiebreakerType,omitempty"`
	SelfUri                  string                            `json:"selfUri,omitempty"`
	Status                   string                            `json:"status,omitempty"`
	WeeksToSchedule          int                               `json:"weeksToSchedule,omitempty"`
}

type ScheduleBidGroup struct {
	Agents            []*UserReference                    `json:"agents,omitempty"`
	DownloadTemplate  *BidGroupScheduleSet                `json:"downloadTemplate,omitempty"`
	DownloadUrl       string                              `json:"downloadUrl,omitempty"`
	ManagementUnit    *ManagementUnitReference            `json:"managementUnit,omitempty"`
	Name              string                              `json:"name,omitempty"`
	PlanningGroups    []*PlanningGroupReference           `json:"planningGroups,omitempty"`
	WorkPlanRotations []*BidGroupWorkPlanRotationResponse `json:"workPlanRotations,omitempty"`
	WorkPlans         []*WorkPlanReference                `json:"workPlans,omitempty"`
}

type ScheduleBidGroupCreate struct {
	AgentIds          []string                           `json:"agentIds,omitempty"`
	ManagementUnitId  string                             `json:"managementUnitId,omitempty"`
	Name              string                             `json:"name,omitempty"`
	PlanningGroupIds  []string                           `json:"planningGroupIds,omitempty"`
	WorkPlanIds       []string                           `json:"workPlanIds,omitempty"`
	WorkPlanRotations []*BidGroupWorkPlanRotationRequest `json:"workPlanRotations,omitempty"`
}

type ScheduleBidGroupReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ScheduleBidGroupResponse struct {
	Id               string               `json:"id,omitempty"`
	Metadata         *WorkPlanBidMetadata `json:"metadata,omitempty"`
	ScheduleBidGroup *ScheduleBidGroup    `json:"scheduleBidGroup,omitempty"`
	SelfUri          string               `json:"selfUri,omitempty"`
}

type ScheduleBidGroupSummary struct {
	AgentCount            int                      `json:"agentCount,omitempty"`
	Id                    string                   `json:"id,omitempty"`
	ManagementUnit        *ManagementUnitReference `json:"managementUnit,omitempty"`
	Name                  string                   `json:"name,omitempty"`
	PlanningGroupCount    int                      `json:"planningGroupCount,omitempty"`
	ScheduleSetError      *ScheduleSetError        `json:"scheduleSetError,omitempty"`
	SelfUri               string                   `json:"selfUri,omitempty"`
	WorkPlanCount         int                      `json:"workPlanCount,omitempty"`
	WorkPlanRotationCount int                      `json:"workPlanRotationCount,omitempty"`
}

type ScheduleBidGroupSummaryList struct {
	ScheduleBidGroupSummaries []*ScheduleBidGroupSummary `json:"scheduleBidGroupSummaries,omitempty"`
}

type ScheduleBidGroupUpdate struct {
	AgentIds          *SetWrapperString                           `json:"agentIds,omitempty"`
	ManagementUnitId  string                                      `json:"managementUnitId,omitempty"`
	Name              string                                      `json:"name,omitempty"`
	PlanningGroupIds  *SetWrapperString                           `json:"planningGroupIds,omitempty"`
	ScheduleSets      *ListWrapperScheduleSetRequest              `json:"scheduleSets,omitempty"`
	WorkPlanIds       *SetWrapperString                           `json:"workPlanIds,omitempty"`
	WorkPlanRotations *ListWrapperBidGroupWorkPlanRotationRequest `json:"workPlanRotations,omitempty"`
}

type ScheduleBidListResponse struct {
	Entities []*ScheduleBid `json:"entities,omitempty"`
}

type ScheduleBidReference struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ScheduleBidScheduledActivity struct {
	ActivityCategory string `json:"activityCategory,omitempty"`
	ActivityCodeId   string `json:"activityCodeId,omitempty"`
	Description      string `json:"description,omitempty"`
	LengthMinutes    int    `json:"lengthMinutes,omitempty"`
	Paid             bool   `json:"paid,omitempty"`
	StartDate        string `json:"startDate,omitempty"`
}

type ScheduleBidScheduledShift struct {
	Activities      []*ScheduleBidScheduledActivity `json:"activities,omitempty"`
	LengthMinutes   int                             `json:"lengthMinutes,omitempty"`
	StartDate       string                          `json:"startDate,omitempty"`
	WorkPlanId      string                          `json:"workPlanId,omitempty"`
	WorkPlanShiftId string                          `json:"workPlanShiftId,omitempty"`
}

type ScheduleGenerationMessage struct {
	Arguments []*SchedulerMessageArgument `json:"arguments,omitempty"`
	Type      string                      `json:"type,omitempty"`
}

type ScheduleGenerationResult struct {
	Failed            bool                            `json:"failed,omitempty"`
	MessageCount      int                             `json:"messageCount,omitempty"`
	MessageSeverities []*SchedulerMessageTypeSeverity `json:"messageSeverities,omitempty"`
	Messages          []*ScheduleGenerationMessage    `json:"messages,omitempty"`
	RunId             string                          `json:"runId,omitempty"`
}

type ScheduleGenerationResultSummary struct {
	Failed                bool                             `json:"failed,omitempty"`
	MessageCount          int                              `json:"messageCount,omitempty"`
	MessageSeverityCounts []*SchedulerMessageSeverityCount `json:"messageSeverityCounts,omitempty"`
	RunId                 string                           `json:"runId,omitempty"`
}

type ScheduleGenerationWarning struct {
	NoNeedDays                    []string `json:"noNeedDays,omitempty"`
	ShiftsTooCloseTogether        bool     `json:"shiftsTooCloseTogether,omitempty"`
	UnableToMeetMaxDays           bool     `json:"unableToMeetMaxDays,omitempty"`
	UnableToMeetMaxPaidForTheWeek bool     `json:"unableToMeetMaxPaidForTheWeek,omitempty"`
	UnableToMeetMinPaidForTheWeek bool     `json:"unableToMeetMinPaidForTheWeek,omitempty"`
	UnableToScheduleRequiredDays  []string `json:"unableToScheduleRequiredDays,omitempty"`
	UserId                        string   `json:"userId,omitempty"`
	UserNotLicensed               bool     `json:"userNotLicensed,omitempty"`
}

type ScheduleReferenceWithBusinessUnit struct {
	BusinessUnit *BusinessUnitReference `json:"businessUnit,omitempty"`
	Id           string                 `json:"id,omitempty"`
	SelfUri      string                 `json:"selfUri,omitempty"`
	WeekDate     string                 `json:"weekDate,omitempty"`
}

type ScheduleSetError struct {
	ErrorCode         string                       `json:"errorCode,omitempty"`
	WorkPlanRotations []*WorkPlanRotationReference `json:"workPlanRotations,omitempty"`
	WorkPlans         []*WorkPlanReference         `json:"workPlans,omitempty"`
}

type ScheduleSetRequest struct {
	OverrideAgentCount int    `json:"overrideAgentCount,omitempty"`
	ScheduleSetId      string `json:"scheduleSetId,omitempty"`
}

type ScheduleUploadProcessingResponse struct {
	OperationId string              `json:"operationId,omitempty"`
	Result      *BuScheduleMetadata `json:"result,omitempty"`
	Status      string              `json:"status,omitempty"`
}

type ScheduleVisibilityRange struct {
	EndBusinessUnitDate string `json:"endBusinessUnitDate,omitempty"`
	EndDate             string `json:"endDate,omitempty"`
}

type ScheduleVisibilitySettingsRequest struct {
	Enabled     bool `json:"enabled,omitempty"`
	FutureWeeks int  `json:"futureWeeks,omitempty"`
}

type ScheduleVisibilitySettingsResponse struct {
	Enabled     bool `json:"enabled,omitempty"`
	FutureWeeks int  `json:"futureWeeks,omitempty"`
}

type SchedulerMessageArgument struct {
	Type  string `json:"type,omitempty"`
	Value string `json:"value,omitempty"`
}

type SchedulerMessageSeverityCount struct {
	Count    int    `json:"count,omitempty"`
	Severity string `json:"severity,omitempty"`
}

type SchedulerMessageTypeSeverity struct {
	Severity string `json:"severity,omitempty"`
	Type     string `json:"type,omitempty"`
}

type SchedulingNoForecastOptionsRequest struct {
	ShiftLength string `json:"shiftLength,omitempty"`
	ShiftStart  string `json:"shiftStart,omitempty"`
}

type SchedulingOptionsRequest struct {
	ActivitySmoothingType     string                              `json:"activitySmoothingType,omitempty"`
	InduceScheduleVariability bool                                `json:"induceScheduleVariability,omitempty"`
	NoForecastOptions         *SchedulingNoForecastOptionsRequest `json:"noForecastOptions,omitempty"`
}

type SchedulingPeriod struct {
	EarliestStartDate string `json:"earliestStartDate,omitempty"`
	LatestEndDate     string `json:"latestEndDate,omitempty"`
}

type SchedulingPeriodBase struct {
	LatestEndDate string `json:"latestEndDate,omitempty"`
}

type SchedulingProcessingError struct {
	Description       string `json:"description,omitempty"`
	InternalErrorCode string `json:"internalErrorCode,omitempty"`
}

type SchedulingSettingsRequest struct {
	DefaultShrinkagePercent            float64                                    `json:"defaultShrinkagePercent,omitempty"`
	MaxOccupancyPercentForDeferredWork int                                        `json:"maxOccupancyPercentForDeferredWork,omitempty"`
	MonthlyPlanningPeriod              *ValueWrapperMonthlyPlanningPeriodSettings `json:"monthlyPlanningPeriod,omitempty"`
	PlanningPeriod                     *ValueWrapperPlanningPeriodSettings        `json:"planningPeriod,omitempty"`
	ScheduleVisibility                 *ScheduleVisibilitySettingsRequest         `json:"scheduleVisibility,omitempty"`
	ShrinkageOverrides                 *ShrinkageOverrides                        `json:"shrinkageOverrides,omitempty"`
	StartDayOfWeekend                  string                                     `json:"startDayOfWeekend,omitempty"`
}

type SchedulingSettingsResponse struct {
	DefaultShrinkagePercent            float64                             `json:"defaultShrinkagePercent,omitempty"`
	MaxOccupancyPercentForDeferredWork int                                 `json:"maxOccupancyPercentForDeferredWork,omitempty"`
	MonthlyPlanningPeriod              *MonthlyPlanningPeriodSettings      `json:"monthlyPlanningPeriod,omitempty"`
	PlanningPeriod                     *PlanningPeriodSettings             `json:"planningPeriod,omitempty"`
	ScheduleVisibility                 *ScheduleVisibilitySettingsResponse `json:"scheduleVisibility,omitempty"`
	ShrinkageOverrides                 *ShrinkageOverrides                 `json:"shrinkageOverrides,omitempty"`
	StartDayOfWeekend                  string                              `json:"startDayOfWeekend,omitempty"`
}

type SchedulingStatusResponse struct {
	ErrorDetails        []*SchedulingProcessingError `json:"errorDetails,omitempty"`
	Id                  string                       `json:"id,omitempty"`
	PercentComplete     int                          `json:"percentComplete,omitempty"`
	SchedulingResultUri string                       `json:"schedulingResultUri,omitempty"`
	Status              string                       `json:"status,omitempty"`
}

type SearchAlternativeShiftTradesRequest struct {
	AgentIds          []string `json:"agentIds,omitempty"`
	ManagementUnitIds []string `json:"managementUnitIds,omitempty"`
}

type SearchShiftTradeResponse struct {
	MatchingReceivingShiftIds []string                   `json:"matchingReceivingShiftIds,omitempty"`
	Preview                   *ShiftTradePreviewResponse `json:"preview,omitempty"`
	Trade                     *ShiftTradeResponse        `json:"trade,omitempty"`
}

type SearchShiftTradesRequest struct {
	ReceivingScheduleId string   `json:"receivingScheduleId,omitempty"`
	ReceivingShiftIds   []string `json:"receivingShiftIds,omitempty"`
}

type SearchShiftTradesResponse struct {
	DownloadUrl string                      `json:"downloadUrl,omitempty"`
	Trades      []*SearchShiftTradeResponse `json:"trades,omitempty"`
}

type SearchUnmatchedShiftTradeListJobRequest struct {
	ManagementUnitIds []string                 `json:"managementUnitIds,omitempty"`
	ReceivingSchedule *ReceivingScheduleLookup `json:"receivingSchedule,omitempty"`
	ReceivingShiftIds []string                 `json:"receivingShiftIds,omitempty"`
	WeekDates         []string                 `json:"weekDates,omitempty"`
}

type SearchUnmatchedShiftTradeListJobResponseItem struct {
	Trades []*SearchUnmatchedShiftTradeResponseItem `json:"trades,omitempty"`
}

type SearchUnmatchedShiftTradeResponseItem struct {
	ReceivingShiftMatches []*ShiftTradeMatchResponseItem `json:"receivingShiftMatches,omitempty"`
	Trade                 *ShiftTradeResponseItem        `json:"trade,omitempty"`
}

type SecondaryPresence struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type SecondaryPresenceLookupItem struct {
	LookupId          string             `json:"lookupId,omitempty"`
	SecondaryPresence *SecondaryPresence `json:"secondaryPresence,omitempty"`
}

type SelfScheduleActivityMoveListItem struct {
	ActivityCode   *ActivityCodeReference `json:"activityCode,omitempty"`
	Id             string                 `json:"id,omitempty"`
	LengthMinutes  int                    `json:"lengthMinutes,omitempty"`
	NewDate        string                 `json:"newDate,omitempty"`
	Schedule       *BuScheduleReference   `json:"schedule,omitempty"`
	SelfUri        string                 `json:"selfUri,omitempty"`
	ShiftId        string                 `json:"shiftId,omitempty"`
	StartDate      string                 `json:"startDate,omitempty"`
	State          string                 `json:"state,omitempty"`
	WorkflowStatus string                 `json:"workflowStatus,omitempty"`
}

type SelfScheduleActivityMoveRequestItem struct {
	NewDate      string `json:"newDate,omitempty"`
	OfferJobId   string `json:"offerJobId,omitempty"`
	ReferenceKey string `json:"referenceKey,omitempty"`
}

type SelfScheduleAgentManagementUnitSettings struct {
	Enabled                                    bool     `json:"enabled,omitempty"`
	MinimumMinutesBeforeEarliestScheduleChange int      `json:"minimumMinutesBeforeEarliestScheduleChange,omitempty"`
	MovableActivityCategories                  []string `json:"movableActivityCategories,omitempty"`
	MovableActivityCodeIds                     []string `json:"movableActivityCodeIds,omitempty"`
}

type SelfScheduleJob struct {
	ActivityMoves []*SelfScheduleActivityMoveListItem `json:"activityMoves,omitempty"`
	Error         *ErrorBody                          `json:"error,omitempty"`
	Id            string                              `json:"id,omitempty"`
	SelfUri       string                              `json:"selfUri,omitempty"`
	Status        string                              `json:"status,omitempty"`
}

type SelfScheduleJobRequest struct {
	ActivityMoves []*SelfScheduleActivityMoveRequestItem `json:"activityMoves,omitempty"`
}

type SelfScheduleManagementUnitSettings struct {
	CheckWorkPlanConstraints                   bool                        `json:"checkWorkPlanConstraints,omitempty"`
	Enabled                                    bool                        `json:"enabled,omitempty"`
	Metadata                                   *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	MinimumMinutesBeforeEarliestScheduleChange int                         `json:"minimumMinutesBeforeEarliestScheduleChange,omitempty"`
	MovableActivityCategories                  []string                    `json:"movableActivityCategories,omitempty"`
	MovableActivityCodeIds                     []string                    `json:"movableActivityCodeIds,omitempty"`
}

type SelfScheduleManagementUnitSettingsRequest struct {
	CheckWorkPlanConstraints                   bool                        `json:"checkWorkPlanConstraints,omitempty"`
	Enabled                                    bool                        `json:"enabled,omitempty"`
	Metadata                                   *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	MinimumMinutesBeforeEarliestScheduleChange int                         `json:"minimumMinutesBeforeEarliestScheduleChange,omitempty"`
	MovableActivityCategories                  *SetWrapperActivityCategory `json:"movableActivityCategories,omitempty"`
	MovableActivityCodeIds                     *SetWrapperString           `json:"movableActivityCodeIds,omitempty"`
}

type SelfScheduleOffersActivityMoveTemplate struct {
	ActivityCode        *ActivityCodeReference `json:"activityCode,omitempty"`
	AlternateStartDates []string               `json:"alternateStartDates,omitempty"`
	LengthMinutes       int                    `json:"lengthMinutes,omitempty"`
	ReferenceKey        string                 `json:"referenceKey,omitempty"`
	Schedule            *BuScheduleReference   `json:"schedule,omitempty"`
	ShiftId             string                 `json:"shiftId,omitempty"`
	StartDate           string                 `json:"startDate,omitempty"`
}

type SelfScheduleOffersJob struct {
	DownloadResultTemplate *SelfScheduleOffersResultTemplate `json:"downloadResultTemplate,omitempty"`
	DownloadUrl            string                            `json:"downloadUrl,omitempty"`
	Error                  *ErrorBody                        `json:"error,omitempty"`
	Id                     string                            `json:"id,omitempty"`
	SelfUri                string                            `json:"selfUri,omitempty"`
	Status                 string                            `json:"status,omitempty"`
}

type SelfScheduleOffersJobRequest struct {
	Schedule *BuScheduleReference `json:"schedule,omitempty"`
	ShiftId  string               `json:"shiftId,omitempty"`
}

type SelfScheduleOffersResultTemplate struct {
	ActivityMoves []*SelfScheduleOffersActivityMoveTemplate `json:"activityMoves,omitempty"`
}

type SelfScheduleQuery struct {
	ActivityMoves []*SelfScheduleActivityMoveListItem `json:"activityMoves,omitempty"`
}

type ServiceGoalTemplate struct {
	AbandonRate          *BuAbandonRate                     `json:"abandonRate,omitempty"`
	AverageSpeedOfAnswer *BuAverageSpeedOfAnswer            `json:"averageSpeedOfAnswer,omitempty"`
	Id                   string                             `json:"id,omitempty"`
	ImpactOverride       *ServiceGoalTemplateImpactOverride `json:"impactOverride,omitempty"`
	Metadata             *WfmVersionedEntityMetadata        `json:"metadata,omitempty"`
	Name                 string                             `json:"name,omitempty"`
	SelfUri              string                             `json:"selfUri,omitempty"`
	ServiceLevel         *BuServiceLevel                    `json:"serviceLevel,omitempty"`
}

type ServiceGoalTemplateImpactOverride struct {
	Enabled bool                          `json:"enabled,omitempty"`
	Impact  *WfmServiceGoalImpactSettings `json:"impact,omitempty"`
}

type ServiceGoalTemplateList struct {
	Entities []*ServiceGoalTemplate      `json:"entities,omitempty"`
	Metadata *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
}

type ServiceGoalTemplateReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type SetTimeOffIntegrationStatusRequest struct {
	IntegrationStatus string `json:"integrationStatus,omitempty"`
}

type SetTimeOffLimitValuesRequest struct {
	Metadata *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	Values   []*TimeOffLimitRange        `json:"values,omitempty"`
}

type SetWrapperActivityCategory struct {
	Values []string `json:"values,omitempty"`
}

type SetWrapperDayOfWeek struct {
	Values []string `json:"values,omitempty"`
}

type SetWrapperRoutePathRequest struct {
	Values []*RoutePathRequest `json:"values,omitempty"`
}

type SetWrapperString struct {
	Values []string `json:"values,omitempty"`
}

type SetWrapperSyncTimeOffProperty struct {
	Values []string `json:"values,omitempty"`
}

type ShiftSet struct {
	EffectiveWorkPlan   *ShiftSetEffectiveWorkPlan   `json:"effectiveWorkPlan,omitempty"`
	Id                  string                       `json:"id,omitempty"`
	Name                string                       `json:"name,omitempty"`
	OverrideAgentCount  int                          `json:"overrideAgentCount,omitempty"`
	Shifts              []*ScheduleBidScheduledShift `json:"shifts,omitempty"`
	SuggestedAgentCount int                          `json:"suggestedAgentCount,omitempty"`
}

type ShiftSetEffectiveWorkPlan struct {
	PositionInRotation int    `json:"positionInRotation,omitempty"`
	WorkPlanId         string `json:"workPlanId,omitempty"`
	WorkPlanRotationId string `json:"workPlanRotationId,omitempty"`
}

type ShiftStartVariance struct {
	ApplicableDays               []string `json:"applicableDays,omitempty"`
	MaxShiftStartVarianceMinutes int      `json:"maxShiftStartVarianceMinutes,omitempty"`
}

type ShiftTradeActivityPreviewResponse struct {
	ActivityCodeId       string `json:"activityCodeId,omitempty"`
	CountsAsPaidTime     bool   `json:"countsAsPaidTime,omitempty"`
	ExternalActivityId   string `json:"externalActivityId,omitempty"`
	ExternalActivityType string `json:"externalActivityType,omitempty"`
	LengthMinutes        int    `json:"lengthMinutes,omitempty"`
	PayableMinutes       int    `json:"payableMinutes,omitempty"`
	StartDate            string `json:"startDate,omitempty"`
}

type ShiftTradeActivityRule struct {
	Action                    string `json:"action,omitempty"`
	ActivityCategory          string `json:"activityCategory,omitempty"`
	ActivityCodeIdReplacement string `json:"activityCodeIdReplacement,omitempty"`
}

type ShiftTradeAddTradeJobResponse struct {
	AddTradeResult *ShiftTradeResponseItem `json:"addTradeResult,omitempty"`
	DownloadUrl    string                  `json:"downloadUrl,omitempty"`
	Error          *ErrorBody              `json:"error,omitempty"`
	Id             string                  `json:"id,omitempty"`
	SelfUri        string                  `json:"selfUri,omitempty"`
	Status         string                  `json:"status,omitempty"`
	Type           string                  `json:"type,omitempty"`
}

type ShiftTradeBulkUpdateTradeStateBuJobResponse struct {
	BulkUpdateTradeStatesResult *BulkUpdateShiftTradeStateResult `json:"bulkUpdateTradeStatesResult,omitempty"`
	DownloadUrl                 string                           `json:"downloadUrl,omitempty"`
	Error                       *ErrorBody                       `json:"error,omitempty"`
	Id                          string                           `json:"id,omitempty"`
	SelfUri                     string                           `json:"selfUri,omitempty"`
	Status                      string                           `json:"status,omitempty"`
	Type                        string                           `json:"type,omitempty"`
}

type ShiftTradeEvaluateTradesBuJobResponse struct {
	DownloadUrl          string                                 `json:"downloadUrl,omitempty"`
	Error                *ErrorBody                             `json:"error,omitempty"`
	EvaluateTradesResult *EvaluateShiftTradeListJobResponseItem `json:"evaluateTradesResult,omitempty"`
	Id                   string                                 `json:"id,omitempty"`
	SelfUri              string                                 `json:"selfUri,omitempty"`
	Status               string                                 `json:"status,omitempty"`
	Type                 string                                 `json:"type,omitempty"`
}

type ShiftTradeExternalActivityRule struct {
	Action                    string `json:"action,omitempty"`
	ActivityCodeIdReplacement string `json:"activityCodeIdReplacement,omitempty"`
	ExternalActivityType      string `json:"externalActivityType,omitempty"`
}

type ShiftTradeInitiatingSideResponseItem struct {
	ManagementUnit *ManagementUnitReference           `json:"managementUnit,omitempty"`
	ReviewNote     string                             `json:"reviewNote,omitempty"`
	Schedule       *ScheduleReferenceWithBusinessUnit `json:"schedule,omitempty"`
	Shift          *ShiftTradeShiftResponseItem       `json:"shift,omitempty"`
	User           *UserReference                     `json:"user,omitempty"`
}

type ShiftTradeListJobResponse struct {
	Entities []*ShiftTradeResponseItem `json:"entities,omitempty"`
}

type ShiftTradeListResponse struct {
	Entities []*ShiftTradeResponse `json:"entities,omitempty"`
}

type ShiftTradeMatchResponseItem struct {
	Preview  *ShiftTradePreviewResponse `json:"preview,omitempty"`
	ShiftIds []string                   `json:"shiftIds,omitempty"`
}

type ShiftTradeMatchReviewResponse struct {
	AdminReviewViolations []*ShiftTradeMatchViolation        `json:"adminReviewViolations,omitempty"`
	InitiatingUser        *ShiftTradeMatchReviewUserResponse `json:"initiatingUser,omitempty"`
	ReceivingUser         *ShiftTradeMatchReviewUserResponse `json:"receivingUser,omitempty"`
	UnevaluatedRules      []string                           `json:"unevaluatedRules,omitempty"`
	Violations            []*ShiftTradeMatchViolation        `json:"violations,omitempty"`
}

type ShiftTradeMatchReviewUserResponse struct {
	PostTradeNewShift            *ShiftTradePreviewResponse `json:"postTradeNewShift,omitempty"`
	PostTradeSchedulePaidMinutes int                        `json:"postTradeSchedulePaidMinutes,omitempty"`
	PreTradeSchedulePaidMinutes  int                        `json:"preTradeSchedulePaidMinutes,omitempty"`
	WeeklyMaximumPaidMinutes     int                        `json:"weeklyMaximumPaidMinutes,omitempty"`
	WeeklyMinimumPaidMinutes     int                        `json:"weeklyMinimumPaidMinutes,omitempty"`
}

type ShiftTradeMatchTradeJobResponse struct {
	DownloadUrl      string                           `json:"downloadUrl,omitempty"`
	Error            *ErrorBody                       `json:"error,omitempty"`
	Id               string                           `json:"id,omitempty"`
	MatchTradeResult *EvaluatedShiftTradeResponseItem `json:"matchTradeResult,omitempty"`
	SelfUri          string                           `json:"selfUri,omitempty"`
	Status           string                           `json:"status,omitempty"`
	Type             string                           `json:"type,omitempty"`
}

type ShiftTradeMatchViolation struct {
	Params map[string]any `json:"params,omitempty"`
	Type   string         `json:"type,omitempty"`
}

type ShiftTradeMatchesSummaryResponse struct {
	Entities []*WeekShiftTradeMatchesSummaryResponse `json:"entities,omitempty"`
}

type ShiftTradeNotification struct {
	InitiatingShiftDate string         `json:"initiatingShiftDate,omitempty"`
	InitiatingUser      *UserReference `json:"initiatingUser,omitempty"`
	NewState            string         `json:"newState,omitempty"`
	OneSided            bool           `json:"oneSided,omitempty"`
	ReceivingShiftDate  string         `json:"receivingShiftDate,omitempty"`
	ReceivingUser       *UserReference `json:"receivingUser,omitempty"`
	TradeId             string         `json:"tradeId,omitempty"`
	WeekDate            string         `json:"weekDate,omitempty"`
}

type ShiftTradePreviewResponse struct {
	Activities []*ShiftTradeActivityPreviewResponse `json:"activities,omitempty"`
}

type ShiftTradeQueryAgentTradesJobResponse struct {
	DownloadUrl            string                     `json:"downloadUrl,omitempty"`
	Error                  *ErrorBody                 `json:"error,omitempty"`
	Id                     string                     `json:"id,omitempty"`
	QueryAgentTradesResult *ShiftTradeListJobResponse `json:"queryAgentTradesResult,omitempty"`
	SelfUri                string                     `json:"selfUri,omitempty"`
	Status                 string                     `json:"status,omitempty"`
	Type                   string                     `json:"type,omitempty"`
}

type ShiftTradeQueryTradesBuJobResponse struct {
	DownloadUrl       string                     `json:"downloadUrl,omitempty"`
	Error             *ErrorBody                 `json:"error,omitempty"`
	Id                string                     `json:"id,omitempty"`
	QueryTradesResult *ShiftTradeListJobResponse `json:"queryTradesResult,omitempty"`
	SelfUri           string                     `json:"selfUri,omitempty"`
	Status            string                     `json:"status,omitempty"`
	Type              string                     `json:"type,omitempty"`
}

type ShiftTradeQueryWeekSummariesBuJobResponse struct {
	DownloadUrl              string                               `json:"downloadUrl,omitempty"`
	Error                    *ErrorBody                           `json:"error,omitempty"`
	Id                       string                               `json:"id,omitempty"`
	QueryWeekSummariesResult *QueryWeekSummaryListJobResponseItem `json:"queryWeekSummariesResult,omitempty"`
	SelfUri                  string                               `json:"selfUri,omitempty"`
	Status                   string                               `json:"status,omitempty"`
	Type                     string                               `json:"type,omitempty"`
}

type ShiftTradeReceivingSideResponseItem struct {
	Shift *ShiftTradeShiftResponseItem `json:"shift,omitempty"`
	User  *UserReference               `json:"user,omitempty"`
}

type ShiftTradeResponse struct {
	AcceptableIntervals  []string                       `json:"acceptableIntervals,omitempty"`
	Expiration           string                         `json:"expiration,omitempty"`
	Id                   string                         `json:"id,omitempty"`
	InitiatingShiftEnd   string                         `json:"initiatingShiftEnd,omitempty"`
	InitiatingShiftId    string                         `json:"initiatingShiftId,omitempty"`
	InitiatingShiftStart string                         `json:"initiatingShiftStart,omitempty"`
	InitiatingUser       *UserReference                 `json:"initiatingUser,omitempty"`
	Metadata             *WfmVersionedEntityMetadata    `json:"metadata,omitempty"`
	OneSided             bool                           `json:"oneSided,omitempty"`
	ReceivingShiftEnd    string                         `json:"receivingShiftEnd,omitempty"`
	ReceivingShiftId     string                         `json:"receivingShiftId,omitempty"`
	ReceivingShiftStart  string                         `json:"receivingShiftStart,omitempty"`
	ReceivingUser        *UserReference                 `json:"receivingUser,omitempty"`
	ReceivingWeekDate    string                         `json:"receivingWeekDate,omitempty"`
	ReviewedBy           *UserReference                 `json:"reviewedBy,omitempty"`
	ReviewedDate         string                         `json:"reviewedDate,omitempty"`
	Schedule             *BuScheduleReferenceForMuRoute `json:"schedule,omitempty"`
	State                string                         `json:"state,omitempty"`
	WeekDate             string                         `json:"weekDate,omitempty"`
}

type ShiftTradeResponseItem struct {
	AcceptableIntervals []*RequiredDateRange                  `json:"acceptableIntervals,omitempty"`
	ExpirationDate      string                                `json:"expirationDate,omitempty"`
	Id                  string                                `json:"id,omitempty"`
	Initiating          *ShiftTradeInitiatingSideResponseItem `json:"initiating,omitempty"`
	Metadata            *WfmVersionedEntityMetadata           `json:"metadata,omitempty"`
	OneSided            bool                                  `json:"oneSided,omitempty"`
	Receiving           *ShiftTradeReceivingSideResponseItem  `json:"receiving,omitempty"`
	ReviewedBy          *UserReference                        `json:"reviewedBy,omitempty"`
	ReviewedDate        string                                `json:"reviewedDate,omitempty"`
	State               string                                `json:"state,omitempty"`
	Target              *ShiftTradeTargetResponseItem         `json:"target,omitempty"`
}

type ShiftTradeSearchUnmatchedTradesBuJobResponse struct {
	DownloadUrl                 string                                        `json:"downloadUrl,omitempty"`
	Error                       *ErrorBody                                    `json:"error,omitempty"`
	Id                          string                                        `json:"id,omitempty"`
	SearchUnmatchedTradesResult *SearchUnmatchedShiftTradeListJobResponseItem `json:"searchUnmatchedTradesResult,omitempty"`
	SelfUri                     string                                        `json:"selfUri,omitempty"`
	Status                      string                                        `json:"status,omitempty"`
	Type                        string                                        `json:"type,omitempty"`
}

type ShiftTradeSettings struct {
	ActivityCategoryRules                           []*ShiftTradeActivityRule         `json:"activityCategoryRules,omitempty"`
	AllowDirectTrades                               bool                              `json:"allowDirectTrades,omitempty"`
	AutoReview                                      bool                              `json:"autoReview,omitempty"`
	Enabled                                         bool                              `json:"enabled,omitempty"`
	ExternalActivityRuleIgnoresActivityCategoryRule bool                              `json:"externalActivityRuleIgnoresActivityCategoryRule,omitempty"`
	ExternalActivityRules                           []*ShiftTradeExternalActivityRule `json:"externalActivityRules,omitempty"`
	MaxTradeSpanWeeks                               int                               `json:"maxTradeSpanWeeks,omitempty"`
	MaxTradesPerAgentPerWeek                        int                               `json:"maxTradesPerAgentPerWeek,omitempty"`
	MinHoursInFuture                                int                               `json:"minHoursInFuture,omitempty"`
	MinMinutesBetweenShifts                         int                               `json:"minMinutesBetweenShifts,omitempty"`
	MinMinutesBetweenShiftsViolations               string                            `json:"minMinutesBetweenShiftsViolations,omitempty"`
	OneSided                                        string                            `json:"oneSided,omitempty"`
	PlanningPeriodMaxPaidViolations                 string                            `json:"planningPeriodMaxPaidViolations,omitempty"`
	PlanningPeriodMinPaidViolations                 string                            `json:"planningPeriodMinPaidViolations,omitempty"`
	RequiresMatchingLanguages                       bool                              `json:"requiresMatchingLanguages,omitempty"`
	RequiresMatchingPlanningGroups                  bool                              `json:"requiresMatchingPlanningGroups,omitempty"`
	RequiresMatchingQueues                          bool                              `json:"requiresMatchingQueues,omitempty"`
	RequiresMatchingSkills                          bool                              `json:"requiresMatchingSkills,omitempty"`
	UnequalPaid                                     string                            `json:"unequalPaid,omitempty"`
	WeeklyMaxPaidViolations                         string                            `json:"weeklyMaxPaidViolations,omitempty"`
	WeeklyMinPaidViolations                         string                            `json:"weeklyMinPaidViolations,omitempty"`
}

type ShiftTradeShiftResponseItem struct {
	EndDate   string `json:"endDate,omitempty"`
	Id        string `json:"id,omitempty"`
	StartDate string `json:"startDate,omitempty"`
	WeekDate  string `json:"weekDate,omitempty"`
}

type ShiftTradeTargetRequestItem struct {
	UserId string `json:"userId,omitempty"`
}

type ShiftTradeTargetResponseItem struct {
	User *UserReference `json:"user,omitempty"`
}

type ShiftTradeUpdateTradeJobResponse struct {
	DownloadUrl       string                  `json:"downloadUrl,omitempty"`
	Error             *ErrorBody              `json:"error,omitempty"`
	Id                string                  `json:"id,omitempty"`
	SelfUri           string                  `json:"selfUri,omitempty"`
	Status            string                  `json:"status,omitempty"`
	Type              string                  `json:"type,omitempty"`
	UpdateTradeResult *ShiftTradeResponseItem `json:"updateTradeResult,omitempty"`
}

type ShiftTradeUpdateTradeStateJobResponse struct {
	DownloadUrl            string                               `json:"downloadUrl,omitempty"`
	Error                  *ErrorBody                           `json:"error,omitempty"`
	Id                     string                               `json:"id,omitempty"`
	SelfUri                string                               `json:"selfUri,omitempty"`
	Status                 string                               `json:"status,omitempty"`
	Type                   string                               `json:"type,omitempty"`
	UpdateTradeStateResult *BulkUpdateShiftTradeStateResultItem `json:"updateTradeStateResult,omitempty"`
}

type ShiftTradeWeekSummaryResponseItem struct {
	CrossWeekReceivingMatchedCount int    `json:"crossWeekReceivingMatchedCount,omitempty"`
	InitiatingMatchedCount         int    `json:"initiatingMatchedCount,omitempty"`
	WeekDate                       string `json:"weekDate,omitempty"`
}

type ShortTermForecastReference struct {
	Description string `json:"description,omitempty"`
	Id          string `json:"id,omitempty"`
	SelfUri     string `json:"selfUri,omitempty"`
	WeekDate    string `json:"weekDate,omitempty"`
}

type ShortTermForecastingSettings struct {
	DefaultHistoryWeeks int `json:"defaultHistoryWeeks,omitempty"`
}

type ShrinkageOverride struct {
	IntervalIndex    int     `json:"intervalIndex,omitempty"`
	ShrinkagePercent float64 `json:"shrinkagePercent,omitempty"`
}

type ShrinkageOverrides struct {
	Clear  bool                 `json:"clear,omitempty"`
	Values []*ShrinkageOverride `json:"values,omitempty"`
}

type SourcePlanningGroupRequest struct {
	Id       string                      `json:"id,omitempty"`
	Metadata *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
}

type StaffingGroupAllocation struct {
	AttritionFullTimeEquivalentCount            []float64 `json:"attritionFullTimeEquivalentCount,omitempty"`
	AttritionPercentages                        []float64 `json:"attritionPercentages,omitempty"`
	BaseStartingFullTimeEquivalentCount         []float64 `json:"baseStartingFullTimeEquivalentCount,omitempty"`
	EndOfMonthPlannedFullTimeEquivalentCount    []float64 `json:"endOfMonthPlannedFullTimeEquivalentCount,omitempty"`
	ExtraTimeUnderTimeFullTimeEquivalentCount   []float64 `json:"extraTimeUnderTimeFullTimeEquivalentCount,omitempty"`
	NetFullTimeEquivalentCount                  []float64 `json:"netFullTimeEquivalentCount,omitempty"`
	NewHiresFullTimeEquivalentCount             []float64 `json:"newHiresFullTimeEquivalentCount,omitempty"`
	PlanningGroupIds                            []string  `json:"planningGroupIds,omitempty"`
	ShrinkageFullTimeEquivalentCount            []float64 `json:"shrinkageFullTimeEquivalentCount,omitempty"`
	ShrinkagePercentages                        []float64 `json:"shrinkagePercentages,omitempty"`
	StaffingGroupId                             string    `json:"staffingGroupId,omitempty"`
	StaffingGroupPlannedFullTimeEquivalentCount []float64 `json:"staffingGroupPlannedFullTimeEquivalentCount,omitempty"`
	StartingWeeklyFullTimeEquivalentCount       float64   `json:"startingWeeklyFullTimeEquivalentCount,omitempty"`
	TransfersFullTimeEquivalentCount            []float64 `json:"transfersFullTimeEquivalentCount,omitempty"`
}

type StaffingGroupAllocationsResponseTemplate struct {
	CapacityPlanMetricsSummary *CapacityPlanMetricsSummary                `json:"capacityPlanMetricsSummary,omitempty"`
	Months                     []string                                   `json:"months,omitempty"`
	PlanningGroupAllocations   []*CapacityPlanningPlanningGroupAllocation `json:"planningGroupAllocations,omitempty"`
	StaffingGroupAllocations   []*StaffingGroupAllocation                 `json:"staffingGroupAllocations,omitempty"`
}

type StaffingGroupFullTimeEquivalentContribution struct {
	PlannedFullTimeEquivalentContribution []float64 `json:"plannedFullTimeEquivalentContribution,omitempty"`
	StaffingGroupId                       string    `json:"staffingGroupId,omitempty"`
}

type StaffingGroupListing struct {
	DownloadUrl string                   `json:"downloadUrl,omitempty"`
	Entities    []*StaffingGroupResponse `json:"entities,omitempty"`
}

type StaffingGroupMetricChangeResponse struct {
	CreatedBy                   *UserReference               `json:"createdBy,omitempty"`
	CreatedDate                 string                       `json:"createdDate,omitempty"`
	Metric                      string                       `json:"metric,omitempty"`
	Notes                       string                       `json:"notes,omitempty"`
	NumberOfWeeks               int                          `json:"numberOfWeeks,omitempty"`
	StaffingGroups              []*StaffingGroupReference    `json:"staffingGroups,omitempty"`
	TransfersFullTimeEquivalent *TransfersFullTimeEquivalent `json:"transfersFullTimeEquivalent,omitempty"`
	Value                       float64                      `json:"value,omitempty"`
	WeekStartNumber             int                          `json:"weekStartNumber,omitempty"`
}

type StaffingGroupReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type StaffingGroupResponse struct {
	Id             string                      `json:"id,omitempty"`
	ManagementUnit *ManagementUnitReference    `json:"managementUnit,omitempty"`
	Metadata       *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	Name           string                      `json:"name,omitempty"`
	PlanningGroups []*PlanningGroupReference   `json:"planningGroups,omitempty"`
	SelfUri        string                      `json:"selfUri,omitempty"`
	Users          []*UserReference            `json:"users,omitempty"`
}

type StaffingRequirementResultResponseTemplate struct {
	RequirementResults []*PlanningGroupRequirementOutput `json:"requirementResults,omitempty"`
}

type StaffingRequirementsPlanningGroupData struct {
	EffectiveStaffPerInterval       []float64 `json:"effectiveStaffPerInterval,omitempty"`
	MinimumStaffPerInterval         []float64 `json:"minimumStaffPerInterval,omitempty"`
	PlanningGroupId                 string    `json:"planningGroupId,omitempty"`
	StaffingRequirementsPerInterval []float64 `json:"staffingRequirementsPerInterval,omitempty"`
}

type TargetUnavailableTime struct {
	Id string `json:"id,omitempty"`
}

type TeamReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type TimeOffBalanceJobReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	Status  string `json:"status,omitempty"`
}

type TimeOffBalanceJobResponse struct {
	Entities []*TimeOffBalanceResponse `json:"entities,omitempty"`
	Status   string                    `json:"status,omitempty"`
}

type TimeOffBalanceRequest struct {
	ActivityCodeIds []string          `json:"activityCodeIds,omitempty"`
	DateRanges      []*LocalDateRange `json:"dateRanges,omitempty"`
}

type TimeOffBalanceResponse struct {
	ActivityCodeId             string `json:"activityCodeId,omitempty"`
	BalanceMinutesPerDay       []int  `json:"balanceMinutesPerDay,omitempty"`
	HrisTimeOffTypeId          string `json:"hrisTimeOffTypeId,omitempty"`
	HrisTimeOffTypeSecondaryId string `json:"hrisTimeOffTypeSecondaryId,omitempty"`
	StartDate                  string `json:"startDate,omitempty"`
}

type TimeOffBalancesResponse struct {
	Entities []*TimeOffBalanceResponse   `json:"entities,omitempty"`
	Job      *TimeOffBalanceJobReference `json:"job,omitempty"`
}

type TimeOffIntegrationStatusResponse struct {
	IntegrationStatus string                   `json:"integrationStatus,omitempty"`
	TimeOffRequest    *TimeOffRequestReference `json:"timeOffRequest,omitempty"`
}

type TimeOffIntegrationStatusResponseListing struct {
	Entities []*TimeOffIntegrationStatusResponse `json:"entities,omitempty"`
}

type TimeOffLimit struct {
	DefaultLimitMinutes int                         `json:"defaultLimitMinutes,omitempty"`
	Granularity         string                      `json:"granularity,omitempty"`
	Id                  string                      `json:"id,omitempty"`
	Metadata            *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	SelfUri             string                      `json:"selfUri,omitempty"`
}

type TimeOffLimitListing struct {
	Entities []*TimeOffLimit `json:"entities,omitempty"`
}

type TimeOffLimitRange struct {
	Granularity             string `json:"granularity,omitempty"`
	LimitMinutesPerInterval []int  `json:"limitMinutesPerInterval,omitempty"`
	StartDate               string `json:"startDate,omitempty"`
}

type TimeOffLimitReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type TimeOffLimitValueRange struct {
	AllocatedMinutesPerInterval   []int                       `json:"allocatedMinutesPerInterval,omitempty"`
	Granularity                   string                      `json:"granularity,omitempty"`
	LimitMinutesPerInterval       []int                       `json:"limitMinutesPerInterval,omitempty"`
	Metadata                      *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	StartDate                     string                      `json:"startDate,omitempty"`
	TimeOffLimit                  *TimeOffLimitReference      `json:"timeOffLimit,omitempty"`
	WaitlistedMinutesPerInterval  []int                       `json:"waitlistedMinutesPerInterval,omitempty"`
	WaitlistedRequestsPerInterval []int                       `json:"waitlistedRequestsPerInterval,omitempty"`
}

type TimeOffLimitValues struct {
	AllocatedMinutes   []int `json:"allocatedMinutes,omitempty"`
	LimitMinutes       []int `json:"limitMinutes,omitempty"`
	WaitlistedMinutes  []int `json:"waitlistedMinutes,omitempty"`
	WaitlistedRequests []int `json:"waitlistedRequests,omitempty"`
}

type TimeOffPlan struct {
	Active                              bool                        `json:"active,omitempty"`
	ActivityCodeIds                     []string                    `json:"activityCodeIds,omitempty"`
	AutoApprovalRule                    string                      `json:"autoApprovalRule,omitempty"`
	DaysBeforeStartToExpireFromWaitlist int                         `json:"daysBeforeStartToExpireFromWaitlist,omitempty"`
	HrisTimeOffType                     *HrisTimeOffType            `json:"hrisTimeOffType,omitempty"`
	Id                                  string                      `json:"id,omitempty"`
	Metadata                            *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	Name                                string                      `json:"name,omitempty"`
	SelfUri                             string                      `json:"selfUri,omitempty"`
	TimeOffLimits                       []*TimeOffLimitReference    `json:"timeOffLimits,omitempty"`
}

type TimeOffPlanBusinessUnitAssociation struct {
	ManagementUnits []*ManagementUnitReference `json:"managementUnits,omitempty"`
	StaffingGroups  []*StaffingGroupReference  `json:"staffingGroups,omitempty"`
}

type TimeOffPlanListing struct {
	Entities []*TimeOffPlan `json:"entities,omitempty"`
}

type TimeOffPlanManagementUnitAssociation struct {
	ManagementUnit *ManagementUnitReference  `json:"managementUnit,omitempty"`
	StaffingGroups []*StaffingGroupReference `json:"staffingGroups,omitempty"`
}

type TimeOffRequestBulkEvaluateResult struct {
	Entities       []*TimeOffRequestBulkEvaluateTemplateItem `json:"entities,omitempty"`
	ManagementUnit *ManagementUnitReference                  `json:"managementUnit,omitempty"`
}

type TimeOffRequestBulkEvaluateTemplateItem struct {
	Id               string                      `json:"id,omitempty"`
	Metadata         *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	ProcessingStatus string                      `json:"processingStatus,omitempty"`
	SelfUri          string                      `json:"selfUri,omitempty"`
	Status           string                      `json:"status,omitempty"`
	Substatus        string                      `json:"substatus,omitempty"`
	User             *UserReference              `json:"user,omitempty"`
}

type TimeOffRequestList struct {
	Id              string                    `json:"id,omitempty"`
	Name            string                    `json:"name,omitempty"`
	SelfUri         string                    `json:"selfUri,omitempty"`
	TimeOffRequests []*TimeOffRequestResponse `json:"timeOffRequests,omitempty"`
}

type TimeOffRequestListItem struct {
	ActivityCodeId                    string                      `json:"activityCodeId,omitempty"`
	DailyDurationMinutes              int                         `json:"dailyDurationMinutes,omitempty"`
	DurationMinutes                   []int                       `json:"durationMinutes,omitempty"`
	FullDayEarliestStartOffsetMinutes []int                       `json:"fullDayEarliestStartOffsetMinutes,omitempty"`
	FullDayLatestEndOffsetMinutes     []int                       `json:"fullDayLatestEndOffsetMinutes,omitempty"`
	FullDayManagementUnitDates        []string                    `json:"fullDayManagementUnitDates,omitempty"`
	Id                                string                      `json:"id,omitempty"`
	IsFullDayRequest                  bool                        `json:"isFullDayRequest,omitempty"`
	MarkedAsRead                      bool                        `json:"markedAsRead,omitempty"`
	Metadata                          *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	Notes                             string                      `json:"notes,omitempty"`
	Paid                              bool                        `json:"paid,omitempty"`
	PartialDayStartDateTimes          []string                    `json:"partialDayStartDateTimes,omitempty"`
	PayableMinutes                    []int                       `json:"payableMinutes,omitempty"`
	ReviewedBy                        *UserReference              `json:"reviewedBy,omitempty"`
	ReviewedDate                      string                      `json:"reviewedDate,omitempty"`
	SelfUri                           string                      `json:"selfUri,omitempty"`
	Status                            string                      `json:"status,omitempty"`
	SubmittedBy                       *UserReference              `json:"submittedBy,omitempty"`
	SubmittedDate                     string                      `json:"submittedDate,omitempty"`
	Substatus                         string                      `json:"substatus,omitempty"`
	SyncVersion                       int                         `json:"syncVersion,omitempty"`
	User                              *UserReference              `json:"user,omitempty"`
}

type TimeOffRequestListing struct {
	DownloadUrl string                    `json:"downloadUrl,omitempty"`
	Entities    []*TimeOffRequestListItem `json:"entities,omitempty"`
}

type TimeOffRequestLookup struct {
	TimeOffRequestId string `json:"timeOffRequestId,omitempty"`
	UserId           string `json:"userId,omitempty"`
}

type TimeOffRequestNotification struct {
	FullDayManagementUnitDates []string       `json:"fullDayManagementUnitDates,omitempty"`
	IsFullDayRequest           bool           `json:"isFullDayRequest,omitempty"`
	PartialDayStartDateTimes   []string       `json:"partialDayStartDateTimes,omitempty"`
	Status                     string         `json:"status,omitempty"`
	TimeOffRequestId           string         `json:"timeOffRequestId,omitempty"`
	User                       *UserReference `json:"user,omitempty"`
}

type TimeOffRequestQueryBody struct {
	DateRange   *DateRange `json:"dateRange,omitempty"`
	Ids         []string   `json:"ids,omitempty"`
	Statuses    []string   `json:"statuses,omitempty"`
	Substatuses []string   `json:"substatuses,omitempty"`
	TeamIds     []string   `json:"teamIds,omitempty"`
	UserIds     []string   `json:"userIds,omitempty"`
}

type TimeOffRequestReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type TimeOffRequestResponse struct {
	ActivityCodeId                    string                      `json:"activityCodeId,omitempty"`
	DailyDurationMinutes              int                         `json:"dailyDurationMinutes,omitempty"`
	DurationMinutes                   []int                       `json:"durationMinutes,omitempty"`
	FullDayEarliestStartOffsetMinutes []int                       `json:"fullDayEarliestStartOffsetMinutes,omitempty"`
	FullDayLatestEndOffsetMinutes     []int                       `json:"fullDayLatestEndOffsetMinutes,omitempty"`
	FullDayManagementUnitDates        []string                    `json:"fullDayManagementUnitDates,omitempty"`
	Id                                string                      `json:"id,omitempty"`
	IsFullDayRequest                  bool                        `json:"isFullDayRequest,omitempty"`
	MarkedAsRead                      bool                        `json:"markedAsRead,omitempty"`
	Metadata                          *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	ModifiedBy                        *UserReference              `json:"modifiedBy,omitempty"`
	ModifiedDate                      string                      `json:"modifiedDate,omitempty"`
	Notes                             string                      `json:"notes,omitempty"`
	Paid                              bool                        `json:"paid,omitempty"`
	PartialDayStartDateTimes          []string                    `json:"partialDayStartDateTimes,omitempty"`
	PayableMinutes                    []int                       `json:"payableMinutes,omitempty"`
	ReviewedBy                        *UserReference              `json:"reviewedBy,omitempty"`
	ReviewedDate                      string                      `json:"reviewedDate,omitempty"`
	SelfUri                           string                      `json:"selfUri,omitempty"`
	Status                            string                      `json:"status,omitempty"`
	SubmittedBy                       *UserReference              `json:"submittedBy,omitempty"`
	SubmittedDate                     string                      `json:"submittedDate,omitempty"`
	Substatus                         string                      `json:"substatus,omitempty"`
	SyncVersion                       int                         `json:"syncVersion,omitempty"`
	User                              *UserReference              `json:"user,omitempty"`
}

type TimeOffSettingsRequest struct {
	SubmissionEarliestDaysFromNow int                    `json:"submissionEarliestDaysFromNow,omitempty"`
	SubmissionLatestDate          *ValueWrapperLocalDate `json:"submissionLatestDate,omitempty"`
	SubmissionLatestDaysFromNow   int                    `json:"submissionLatestDaysFromNow,omitempty"`
	SubmissionRangeEnforced       bool                   `json:"submissionRangeEnforced,omitempty"`
	SubmissionRangeType           string                 `json:"submissionRangeType,omitempty"`
}

type TimeOffSettingsResponse struct {
	SubmissionEarliestDaysFromNow int    `json:"submissionEarliestDaysFromNow,omitempty"`
	SubmissionLatestDate          string `json:"submissionLatestDate,omitempty"`
	SubmissionLatestDaysFromNow   int    `json:"submissionLatestDaysFromNow,omitempty"`
	SubmissionRangeEnforced       bool   `json:"submissionRangeEnforced,omitempty"`
	SubmissionRangeType           string `json:"submissionRangeType,omitempty"`
}

type TransfersFullTimeEquivalent struct {
	DestinationStaffingGroupId string `json:"destinationStaffingGroupId,omitempty"`
	TransferType               string `json:"transferType,omitempty"`
}

type UnavailableTime struct {
	Id       string       `json:"id,omitempty"`
	Notes    string       `json:"notes,omitempty"`
	TimeSpan *WfmTimeSpan `json:"timeSpan,omitempty"`
}

type UnavailableTimeListing struct {
	Entities []*UnavailableTime `json:"entities,omitempty"`
}

type UnavailableTimesManagementUnitSettings struct {
	Enabled        bool                     `json:"enabled,omitempty"`
	ManagementUnit *ManagementUnitReference `json:"managementUnit,omitempty"`
}

type UnavailableTimesValidationResult struct {
	InvalidWorkPlans                    []*WorkPlanReference                 `json:"invalidWorkPlans,omitempty"`
	Valid                               bool                                 `json:"valid,omitempty"`
	WorkPlanConstraintsViolationMessage *WorkPlanConstraintsViolationMessage `json:"workPlanConstraintsViolationMessage,omitempty"`
}

type UnavailableTimesViolationMessageArgument struct {
	Type  string `json:"type,omitempty"`
	Value string `json:"value,omitempty"`
}

type UpdateActivityCodeRequest struct {
	AgentTimeOffSelectable bool                           `json:"agentTimeOffSelectable,omitempty"`
	Category               string                         `json:"category,omitempty"`
	CountsAsPaidTime       bool                           `json:"countsAsPaidTime,omitempty"`
	CountsAsWorkTime       bool                           `json:"countsAsWorkTime,omitempty"`
	CountsTowardShrinkage  bool                           `json:"countsTowardShrinkage,omitempty"`
	Interruptible          bool                           `json:"interruptible,omitempty"`
	LengthInMinutes        int                            `json:"lengthInMinutes,omitempty"`
	Metadata               *WfmVersionedEntityMetadata    `json:"metadata,omitempty"`
	Name                   string                         `json:"name,omitempty"`
	PlannedShrinkage       bool                           `json:"plannedShrinkage,omitempty"`
	PlanningGroupIds       *ListWrapperString             `json:"planningGroupIds,omitempty"`
	SecondaryPresences     *ListWrapperSecondaryPresence  `json:"secondaryPresences,omitempty"`
	Style                  *ValueWrapperActivityCodeStyle `json:"style,omitempty"`
}

type UpdateActivityPlanRequest struct {
	ActivityCodeId             string                                              `json:"activityCodeId,omitempty"`
	AttendeesSearchRule        *ValueWrapperUserSearchRule                         `json:"attendeesSearchRule,omitempty"`
	CountsAsPaidTime           bool                                                `json:"countsAsPaidTime,omitempty"`
	Description                string                                              `json:"description,omitempty"`
	FacilitatorsSearchRule     *ValueWrapperUserSearchRule                         `json:"facilitatorsSearchRule,omitempty"`
	FixedAvailability          *ListWrapperFixedAvailability                       `json:"fixedAvailability,omitempty"`
	GroupSettings              *ValueWrapperGroupSettings                          `json:"groupSettings,omitempty"`
	LengthMinutes              int                                                 `json:"lengthMinutes,omitempty"`
	Name                       string                                              `json:"name,omitempty"`
	OptimizationObjective      string                                              `json:"optimizationObjective,omitempty"`
	RecurrenceSettings         *RecurrenceSettingsBase                             `json:"recurrenceSettings,omitempty"`
	ServiceGoalImpactOverrides *ValueWrapperActivityPlanServiceGoalImpactOverrides `json:"serviceGoalImpactOverrides,omitempty"`
	State                      string                                              `json:"state,omitempty"`
	TransitionTimeMinutes      int                                                 `json:"transitionTimeMinutes,omitempty"`
	Type                       string                                              `json:"type,omitempty"`
}

type UpdateAdherenceAdjustmentAdminRequest struct {
	LengthMinutes int                         `json:"lengthMinutes,omitempty"`
	Metadata      *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	ReasonCodeId  string                      `json:"reasonCodeId,omitempty"`
	ReviewerNotes string                      `json:"reviewerNotes,omitempty"`
	StartDate     string                      `json:"startDate,omitempty"`
	Status        string                      `json:"status,omitempty"`
}

type UpdateAdherenceAdjustmentAgentRequest struct {
	LengthMinutes  int                         `json:"lengthMinutes,omitempty"`
	Metadata       *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	ReasonCodeId   string                      `json:"reasonCodeId,omitempty"`
	StartDate      string                      `json:"startDate,omitempty"`
	SubmitterNotes string                      `json:"submitterNotes,omitempty"`
}

type UpdateAdherenceAdjustmentsBulkItem struct {
	Id            string                      `json:"id,omitempty"`
	Metadata      *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	ReviewerNotes string                      `json:"reviewerNotes,omitempty"`
	Status        string                      `json:"status,omitempty"`
}

type UpdateAdherenceAdjustmentsBulkRequest struct {
	Adjustments []*UpdateAdherenceAdjustmentsBulkItem `json:"adjustments,omitempty"`
}

type UpdateAdherenceAdjustmentsReasonCodeRequest struct {
	Metadata *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	Name     string                      `json:"name,omitempty"`
	State    string                      `json:"state,omitempty"`
}

type UpdateAdherenceAdjustmentsReasonCodesBulkItem struct {
	Id       string                      `json:"id,omitempty"`
	Metadata *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	Name     string                      `json:"name,omitempty"`
	State    string                      `json:"state,omitempty"`
}

type UpdateAdherenceAdjustmentsReasonCodesBulkRequest struct {
	ReasonCodes []*UpdateAdherenceAdjustmentsReasonCodesBulkItem `json:"reasonCodes,omitempty"`
}

type UpdateAdherenceExplanationStatusRequest struct {
	Status string `json:"status,omitempty"`
}

type UpdateAgentScheduleBiddingPreference struct {
	AgentScheduleBidPreferences []*AgentScheduleBiddingPreferencePriority `json:"agentScheduleBidPreferences,omitempty"`
	Submitted                   bool                                      `json:"submitted,omitempty"`
}

type UpdateAgentWorkPlanBiddingPreference struct {
	AgentWorkPlanBidPreferences []*AgentWorkPlanBiddingPreferenceRequest `json:"agentWorkPlanBidPreferences,omitempty"`
	Submitted                   bool                                     `json:"submitted,omitempty"`
}

type UpdateAlternativeShiftBuSettingsRequest struct {
	EnabledGranularities       *ListWrapperAlternativeShiftBuSettingsGranularity      `json:"enabledGranularities,omitempty"`
	Metadata                   *WfmVersionedEntityMetadata                            `json:"metadata,omitempty"`
	MinMinutesBeforeStartTime  int                                                    `json:"minMinutesBeforeStartTime,omitempty"`
	RetainedActivityCategories *ListWrapperAlternativeShiftBuSettingsActivityCategory `json:"retainedActivityCategories,omitempty"`
}

type UpdateBuAdherenceAdjustmentsSettingsRequest struct {
	Metadata                      *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	SubmissionRangeConstraintDays int                         `json:"submissionRangeConstraintDays,omitempty"`
}

type UpdateBusinessUnitRequest struct {
	DivisionId string                             `json:"divisionId,omitempty"`
	Name       string                             `json:"name,omitempty"`
	Settings   *UpdateBusinessUnitSettingsRequest `json:"settings,omitempty"`
}

type UpdateBusinessUnitSettingsRequest struct {
	Coaching             *BuActivitySettingsRequest      `json:"coaching,omitempty"`
	Learning             *BuActivitySettingsRequest      `json:"learning,omitempty"`
	Metadata             *WfmVersionedEntityMetadata     `json:"metadata,omitempty"`
	Notifications        *BuNotificationSettingsRequest  `json:"notifications,omitempty"`
	Scheduling           *BuSchedulingSettingsRequest    `json:"scheduling,omitempty"`
	ShortTermForecasting *BuShortTermForecastingSettings `json:"shortTermForecasting,omitempty"`
	StartDayOfWeek       string                          `json:"startDayOfWeek,omitempty"`
	TimeZone             string                          `json:"timeZone,omitempty"`
}

type UpdateCapacityPlanRequest struct {
	Description                                    string                                           `json:"description,omitempty"`
	EndBusinessUnitDate                            string                                           `json:"endBusinessUnitDate,omitempty"`
	Forecast                                       *ValueWrapperBuShortTermForecastReference        `json:"forecast,omitempty"`
	FullTimeEquivalentWeeklyHours                  float64                                          `json:"fullTimeEquivalentWeeklyHours,omitempty"`
	ImportedForecast                               *ValueWrapperCapacityPlanImportedForecastRequest `json:"importedForecast,omitempty"`
	Metadata                                       *CapacityPlanMetadata                            `json:"metadata,omitempty"`
	Name                                           string                                           `json:"name,omitempty"`
	StartBusinessUnitDate                          string                                           `json:"startBusinessUnitDate,omitempty"`
	UseLatestPlanningGroupStaffingGroupAssociation bool                                             `json:"useLatestPlanningGroupStaffingGroupAssociation,omitempty"`
}

type UpdateEvaluateTimeOffJobStatus struct {
	Status string `json:"status,omitempty"`
}

type UpdateManagementUnitRequest struct {
	DivisionId string                         `json:"divisionId,omitempty"`
	Name       string                         `json:"name,omitempty"`
	Settings   *ManagementUnitSettingsRequest `json:"settings,omitempty"`
}

type UpdateManagementUnitsSettingsRequest struct {
	Enabled bool `json:"enabled,omitempty"`
}

type UpdateMuAgentRequest struct {
	Schedulable bool   `json:"schedulable,omitempty"`
	UserId      string `json:"userId,omitempty"`
}

type UpdateMuAgentWorkPlanFailureResponse struct {
	Failure            string         `json:"failure,omitempty"`
	NotFoundWorkPlanId string         `json:"notFoundWorkPlanId,omitempty"`
	User               *UserReference `json:"user,omitempty"`
}

type UpdateMuAgentWorkPlanRequest struct {
	UserId            string                                              `json:"userId,omitempty"`
	WorkPlanId        *ValueWrapperString                                 `json:"workPlanId,omitempty"`
	WorkPlanOverrides *WorkPlanOverrideListWrapperWorkPlanOverrideRequest `json:"workPlanOverrides,omitempty"`
}

type UpdateMuAgentWorkPlansBatchRequest struct {
	Entities []*UpdateMuAgentWorkPlanRequest `json:"entities,omitempty"`
}

type UpdateMuAgentWorkPlansBatchResponse struct {
	Failures []*UpdateMuAgentWorkPlanFailureResponse `json:"failures,omitempty"`
}

type UpdateMuAgentsRequest struct {
	Entities []*UpdateMuAgentRequest `json:"entities,omitempty"`
}

type UpdateNotificationResponse struct {
	Id             string `json:"id,omitempty"`
	MutableGroupId string `json:"mutableGroupId,omitempty"`
}

type UpdateNotificationsRequest struct {
	Entities []*WfmUserNotification `json:"entities,omitempty"`
}

type UpdateNotificationsResponse struct {
	Entities []*UpdateNotificationResponse `json:"entities,omitempty"`
}

type UpdatePlanningGroupRequest struct {
	Metadata              *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	Name                  string                      `json:"name,omitempty"`
	RoutePaths            *SetWrapperRoutePathRequest `json:"routePaths,omitempty"`
	ServiceGoalTemplateId string                      `json:"serviceGoalTemplateId,omitempty"`
}

type UpdateScheduleBid struct {
	AgentRankingType         string                            `json:"agentRankingType,omitempty"`
	BidWindowEndDate         string                            `json:"bidWindowEndDate,omitempty"`
	BidWindowStartDate       string                            `json:"bidWindowStartDate,omitempty"`
	EffectiveDate            string                            `json:"effectiveDate,omitempty"`
	EndOverridesAndRotations bool                              `json:"endOverridesAndRotations,omitempty"`
	Forecast                 *BuShortTermForecastWeekReference `json:"forecast,omitempty"`
	Name                     string                            `json:"name,omitempty"`
	RankingTiebreakerType    string                            `json:"rankingTiebreakerType,omitempty"`
	Status                   string                            `json:"status,omitempty"`
	WeeksToSchedule          int                               `json:"weeksToSchedule,omitempty"`
}

type UpdateScheduleUploadResponse struct {
	Headers          map[string]any              `json:"headers,omitempty"`
	UploadBodySchema *UpdateScheduleUploadSchema `json:"uploadBodySchema,omitempty"`
	UploadKey        string                      `json:"uploadKey,omitempty"`
	Url              string                      `json:"url,omitempty"`
}

type UpdateScheduleUploadSchema struct {
	AgentSchedules    []*BuUpdateAgentScheduleUploadSchema                             `json:"agentSchedules,omitempty"`
	Description       string                                                           `json:"description,omitempty"`
	HeadcountForecast *BuHeadcountForecastBuPlanningGroupHeadcountForecastUploadSchema `json:"headcountForecast,omitempty"`
	Metadata          *WfmVersionedEntityMetadata                                      `json:"metadata,omitempty"`
	Published         bool                                                             `json:"published,omitempty"`
	ShortTermForecast *BuShortTermForecastReference                                    `json:"shortTermForecast,omitempty"`
}

type UpdateServiceGoalTemplate struct {
	AbandonRate          *BuAbandonRate                     `json:"abandonRate,omitempty"`
	AverageSpeedOfAnswer *BuAverageSpeedOfAnswer            `json:"averageSpeedOfAnswer,omitempty"`
	ImpactOverride       *ServiceGoalTemplateImpactOverride `json:"impactOverride,omitempty"`
	Metadata             *WfmVersionedEntityMetadata        `json:"metadata,omitempty"`
	Name                 string                             `json:"name,omitempty"`
	ServiceLevel         *BuServiceLevel                    `json:"serviceLevel,omitempty"`
}

type UpdateShiftTradeJobRequest struct {
	AcceptableIntervals *ListWrapperRequiredDateRange            `json:"acceptableIntervals,omitempty"`
	ExpirationDate      *ValueWrapperDate                        `json:"expirationDate,omitempty"`
	Metadata            *WfmVersionedEntityMetadata              `json:"metadata,omitempty"`
	ReviewNote          *ValueWrapperString                      `json:"reviewNote,omitempty"`
	Target              *ValueWrapperShiftTradeTargetRequestItem `json:"target,omitempty"`
	WeekDate            string                                   `json:"weekDate,omitempty"`
}

type UpdateShiftTradeStateJobRequest struct {
	Metadata *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	State    string                      `json:"state,omitempty"`
	WeekDate string                      `json:"weekDate,omitempty"`
}

type UpdateStaffingGroupRequest struct {
	Metadata         *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	Name             string                      `json:"name,omitempty"`
	PlanningGroupIds *SetWrapperString           `json:"planningGroupIds,omitempty"`
	UserIds          *SetWrapperString           `json:"userIds,omitempty"`
}

type UpdateTimeOffLimitRequest struct {
	DefaultLimitMinutes int                         `json:"defaultLimitMinutes,omitempty"`
	Metadata            *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
}

type UpdateTimeOffPlanBusinessUnitAssociation struct {
	ManagementUnitIds *SetWrapperString `json:"managementUnitIds,omitempty"`
	StaffingGroupIds  *SetWrapperString `json:"staffingGroupIds,omitempty"`
}

type UpdateTimeOffPlanManagementUnitAssociation struct {
	StaffingGroupIds *SetWrapperString `json:"staffingGroupIds,omitempty"`
}

type UpdateTimeOffPlanRequest struct {
	Active                              bool                         `json:"active,omitempty"`
	ActivityCodeIds                     *SetWrapperString            `json:"activityCodeIds,omitempty"`
	AutoApprovalRule                    string                       `json:"autoApprovalRule,omitempty"`
	DaysBeforeStartToExpireFromWaitlist int                          `json:"daysBeforeStartToExpireFromWaitlist,omitempty"`
	HrisTimeOffType                     *ValueWrapperHrisTimeOffType `json:"hrisTimeOffType,omitempty"`
	Metadata                            *WfmVersionedEntityMetadata  `json:"metadata,omitempty"`
	Name                                string                       `json:"name,omitempty"`
	TimeOffLimitIds                     *SetWrapperString            `json:"timeOffLimitIds,omitempty"`
}

type UpdateUnavailableTime struct {
	Delete   bool         `json:"delete,omitempty"`
	Id       string       `json:"id,omitempty"`
	Notes    string       `json:"notes,omitempty"`
	TimeSpan *WfmTimeSpan `json:"timeSpan,omitempty"`
}

type UpdateUnavailableTimesRequest struct {
	Entities []*UpdateUnavailableTime `json:"entities,omitempty"`
}

type UpdateWorkPlanBid struct {
	AgentRankingType              string                            `json:"agentRankingType,omitempty"`
	BidWindowEndDate              string                            `json:"bidWindowEndDate,omitempty"`
	BidWindowStartDate            string                            `json:"bidWindowStartDate,omitempty"`
	EffectiveDate                 string                            `json:"effectiveDate,omitempty"`
	EndOverridesAndRotations      bool                              `json:"endOverridesAndRotations,omitempty"`
	Forecast                      *BuShortTermForecastWeekReference `json:"forecast,omitempty"`
	Name                          string                            `json:"name,omitempty"`
	RankingTiebreakerType         string                            `json:"rankingTiebreakerType,omitempty"`
	Status                        string                            `json:"status,omitempty"`
	WorkPlanFieldsVisibleToAgents *ListWrapperAgentWorkPlanField    `json:"workPlanFieldsVisibleToAgents,omitempty"`
}

type UpdateWorkPlanRotationAgentRequest struct {
	DateRange *DateRangeWithOptionalEnd `json:"dateRange,omitempty"`
	Delete    bool                      `json:"delete,omitempty"`
	Position  int                       `json:"position,omitempty"`
	UserId    string                    `json:"userId,omitempty"`
}

type UpdateWorkPlanRotationRequest struct {
	Agents    []*UpdateWorkPlanRotationAgentRequest `json:"agents,omitempty"`
	DateRange *DateRangeWithOptionalEnd             `json:"dateRange,omitempty"`
	Enabled   bool                                  `json:"enabled,omitempty"`
	Metadata  *WfmVersionedEntityMetadata           `json:"metadata,omitempty"`
	Name      string                                `json:"name,omitempty"`
	Pattern   *WorkPlanPatternRequest               `json:"pattern,omitempty"`
}

type UploadUrlRequestBody struct {
	ContentLengthBytes int64 `json:"contentLengthBytes,omitempty"`
}

type UserActivity struct {
	ActiveQueueIds          []string                       `json:"activeQueueIds,omitempty"`
	DateActiveQueuesChanged string                         `json:"dateActiveQueuesChanged,omitempty"`
	Id                      string                         `json:"id,omitempty"`
	OutOfOffice             *UserActivityOutOfOffice       `json:"outOfOffice,omitempty"`
	Presence                *UserActivityAdherencePresence `json:"presence,omitempty"`
	RoutingStatus           *UserActivityRoutingStatus     `json:"routingStatus,omitempty"`
}

type UserActivityAdherencePresence struct {
	ModifiedDate       string                          `json:"modifiedDate,omitempty"`
	PresenceDefinition *UserActivityPresenceDefinition `json:"presenceDefinition,omitempty"`
	PresenceMessage    string                          `json:"presenceMessage,omitempty"`
}

type UserActivityListing struct {
	Entities []*UserActivity `json:"entities,omitempty"`
}

type UserActivityOutOfOffice struct {
	Active       bool   `json:"active,omitempty"`
	ModifiedDate string `json:"modifiedDate,omitempty"`
}

type UserActivityPresenceDefinition struct {
	Id             string `json:"id,omitempty"`
	SystemPresence string `json:"systemPresence,omitempty"`
}

type UserActivityRoutingStatus struct {
	StartTime string `json:"startTime,omitempty"`
	Status    string `json:"status,omitempty"`
}

type UserListScheduleRequestBody struct {
	EndDate       string   `json:"endDate,omitempty"`
	LoadFullWeeks bool     `json:"loadFullWeeks,omitempty"`
	StartDate     string   `json:"startDate,omitempty"`
	UserIds       []string `json:"userIds,omitempty"`
}

type UserNextActivityReminder struct {
	ActivityCategory string `json:"activityCategory,omitempty"`
	StartDate        string `json:"startDate,omitempty"`
}

type UserReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type UserScheduleAdherence struct {
	ActiveQueues                    []*QueueReference             `json:"activeQueues,omitempty"`
	ActiveQueuesModifiedTime        string                        `json:"activeQueuesModifiedTime,omitempty"`
	ActualActivityCategory          string                        `json:"actualActivityCategory,omitempty"`
	AdherenceExplanation            *RealTimeAdherenceExplanation `json:"adherenceExplanation,omitempty"`
	AdherenceState                  string                        `json:"adherenceState,omitempty"`
	BusinessUnit                    *BusinessUnitReference        `json:"businessUnit,omitempty"`
	Id                              string                        `json:"id,omitempty"`
	Impact                          string                        `json:"impact,omitempty"`
	IsOutOfOffice                   bool                          `json:"isOutOfOffice,omitempty"`
	ManagementUnit                  *ManagementUnitReference      `json:"managementUnit,omitempty"`
	Name                            string                        `json:"name,omitempty"`
	NextActivityReminders           []*UserNextActivityReminder   `json:"nextActivityReminders,omitempty"`
	OrganizationSecondaryPresenceId string                        `json:"organizationSecondaryPresenceId,omitempty"`
	PresenceUpdateTime              string                        `json:"presenceUpdateTime,omitempty"`
	RemovedFromManagementUnit       bool                          `json:"removedFromManagementUnit,omitempty"`
	RoutingStatus                   string                        `json:"routingStatus,omitempty"`
	ScheduledActivityCategory       string                        `json:"scheduledActivityCategory,omitempty"`
	ScheduledActivityCode           *ActivityCodeSummary          `json:"scheduledActivityCode,omitempty"`
	SelfUri                         string                        `json:"selfUri,omitempty"`
	SuppressOnTimeReminder          bool                          `json:"suppressOnTimeReminder,omitempty"`
	SystemPresence                  string                        `json:"systemPresence,omitempty"`
	Team                            *TeamReference                `json:"team,omitempty"`
	TimeOfAdherenceChange           string                        `json:"timeOfAdherenceChange,omitempty"`
	User                            *UserReference                `json:"user,omitempty"`
}

type UserScheduleAdherenceListing struct {
	DownloadUrl string                   `json:"downloadUrl,omitempty"`
	Entities    []*UserScheduleAdherence `json:"entities,omitempty"`
}

type UserScheduleContainer struct {
	ManagementUnitTimeZone string                   `json:"managementUnitTimeZone,omitempty"`
	PublishedSchedules     []*WeekScheduleReference `json:"publishedSchedules,omitempty"`
	UserSchedules          map[string]any           `json:"userSchedules,omitempty"`
}

type UserSearchRule struct {
	Parts []*UserSearchRulePart `json:"parts,omitempty"`
}

type UserSearchRulePart struct {
	Ids       []string `json:"ids,omitempty"`
	Operation string   `json:"operation,omitempty"`
	Selector  string   `json:"selector,omitempty"`
}

type UserStaffingGroupListing struct {
	DownloadUrl string                       `json:"downloadUrl,omitempty"`
	Entities    []*UserStaffingGroupResponse `json:"entities,omitempty"`
}

type UserStaffingGroupResponse struct {
	EndDate       string                  `json:"endDate,omitempty"`
	StaffingGroup *StaffingGroupReference `json:"staffingGroup,omitempty"`
	StartDate     string                  `json:"startDate,omitempty"`
	User          *UserReference          `json:"user,omitempty"`
}

type UserTimeOffIntegrationStatusResponse struct {
	IntegrationStatus string                   `json:"integrationStatus,omitempty"`
	TimeOffRequest    *TimeOffRequestReference `json:"timeOffRequest,omitempty"`
	User              *UserReference           `json:"user,omitempty"`
}

type UserTimeOffIntegrationStatusResponseListing struct {
	Entities []*UserTimeOffIntegrationStatusResponse `json:"entities,omitempty"`
}

type UserTimeOffRequestReference struct {
	Id      string         `json:"id,omitempty"`
	SelfUri string         `json:"selfUri,omitempty"`
	User    *UserReference `json:"user,omitempty"`
}

type UsersActivityRequest struct {
	UserIds []string `json:"userIds,omitempty"`
}

type ValidateAgentUnavailableTimesRequest struct {
	UnavailableTimes   []*UpdateUnavailableTime `json:"unavailableTimes,omitempty"`
	ValidationWeekDate string                   `json:"validationWeekDate,omitempty"`
}

type ValidateAgentUnavailableTimesResponse struct {
	Id     string                            `json:"id,omitempty"`
	Result *UnavailableTimesValidationResult `json:"result,omitempty"`
	Status string                            `json:"status,omitempty"`
}

type ValidateWorkPlanMessages struct {
	ConstraintConflictMessage *ConstraintConflictMessage               `json:"constraintConflictMessage,omitempty"`
	ViolationMessages         []*WorkPlanConfigurationViolationMessage `json:"violationMessages,omitempty"`
}

type ValidateWorkPlanResponse struct {
	Messages *ValidateWorkPlanMessages `json:"messages,omitempty"`
	Valid    bool                      `json:"valid,omitempty"`
	WorkPlan *WorkPlanReference        `json:"workPlan,omitempty"`
}

type ValidationServiceAsyncResponse struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ValidationServiceRequest struct {
	DateImportEnded string `json:"dateImportEnded,omitempty"`
	UploadKey       string `json:"uploadKey,omitempty"`
}

type ValueWrapperActivityCodeStyle struct {
	Value *ActivityCodeStyle `json:"value,omitempty"`
}

type ValueWrapperActivityPlanServiceGoalImpactOverrides struct {
	Value *ActivityPlanServiceGoalImpactOverrides `json:"value,omitempty"`
}

type ValueWrapperBuShortTermForecastReference struct {
	Value *BuShortTermForecastReference `json:"value,omitempty"`
}

type ValueWrapperCapacityPlanImportedForecastRequest struct {
	Value *CapacityPlanImportedForecastRequest `json:"value,omitempty"`
}

type ValueWrapperDate struct {
	Value string `json:"value,omitempty"`
}

type ValueWrapperGroupSettings struct {
	Value *GroupSettings `json:"value,omitempty"`
}

type ValueWrapperHrisTimeOffType struct {
	Value *HrisTimeOffType `json:"value,omitempty"`
}

type ValueWrapperInstant struct {
	Value string `json:"value,omitempty"`
}

type ValueWrapperInteger struct {
	Value int `json:"value,omitempty"`
}

type ValueWrapperLocalDate struct {
	Value string `json:"value,omitempty"`
}

type ValueWrapperMonthlyPlanningPeriodSettings struct {
	Value *MonthlyPlanningPeriodSettings `json:"value,omitempty"`
}

type ValueWrapperPlanningPeriodSettings struct {
	Value *PlanningPeriodSettings `json:"value,omitempty"`
}

type ValueWrapperShiftTradeTargetRequestItem struct {
	Value *ShiftTradeTargetRequestItem `json:"value,omitempty"`
}

type ValueWrapperString struct {
	Value string `json:"value,omitempty"`
}

type ValueWrapperUserSearchRule struct {
	Value *UserSearchRule `json:"value,omitempty"`
}

type WaitlistPosition struct {
	Date             string                   `json:"date,omitempty"`
	TimeOffLimit     *TimeOffLimitReference   `json:"timeOffLimit,omitempty"`
	TimeOffRequest   *TimeOffRequestReference `json:"timeOffRequest,omitempty"`
	WaitlistPosition int                      `json:"waitlistPosition,omitempty"`
}

type WaitlistPositionListing struct {
	Entities []*WaitlistPosition `json:"entities,omitempty"`
}

type WeekSchedule struct {
	AgentSchedulesVersion int                           `json:"agentSchedulesVersion,omitempty"`
	Description           string                        `json:"description,omitempty"`
	GenerationResults     *WeekScheduleGenerationResult `json:"generationResults,omitempty"`
	HeadcountForecast     *HeadcountForecast            `json:"headcountForecast,omitempty"`
	Id                    string                        `json:"id,omitempty"`
	Metadata              *WfmVersionedEntityMetadata   `json:"metadata,omitempty"`
	Published             bool                          `json:"published,omitempty"`
	SelfUri               string                        `json:"selfUri,omitempty"`
	ShortTermForecast     *ShortTermForecastReference   `json:"shortTermForecast,omitempty"`
	UserSchedules         map[string]any                `json:"userSchedules,omitempty"`
	WeekDate              string                        `json:"weekDate,omitempty"`
}

type WeekScheduleGenerationResult struct {
	AgentWarningCount int                          `json:"agentWarningCount,omitempty"`
	AgentWarnings     []*ScheduleGenerationWarning `json:"agentWarnings,omitempty"`
	Failed            bool                         `json:"failed,omitempty"`
	RunId             string                       `json:"runId,omitempty"`
}

type WeekScheduleListItemResponse struct {
	Description       string                        `json:"description,omitempty"`
	GenerationResults *WeekScheduleGenerationResult `json:"generationResults,omitempty"`
	Id                string                        `json:"id,omitempty"`
	Metadata          *WfmVersionedEntityMetadata   `json:"metadata,omitempty"`
	Published         bool                          `json:"published,omitempty"`
	SelfUri           string                        `json:"selfUri,omitempty"`
	ShortTermForecast *ShortTermForecastReference   `json:"shortTermForecast,omitempty"`
	WeekDate          string                        `json:"weekDate,omitempty"`
}

type WeekScheduleListResponse struct {
	Entities []*WeekScheduleListItemResponse `json:"entities,omitempty"`
}

type WeekScheduleReference struct {
	Id       string `json:"id,omitempty"`
	SelfUri  string `json:"selfUri,omitempty"`
	WeekDate string `json:"weekDate,omitempty"`
}

type WeekScheduleResponse struct {
	DownloadUrl string        `json:"downloadUrl,omitempty"`
	Result      *WeekSchedule `json:"result,omitempty"`
}

type WeekShiftTradeListResponse struct {
	DownloadUrl string                    `json:"downloadUrl,omitempty"`
	Entities    []*WeekShiftTradeResponse `json:"entities,omitempty"`
}

type WeekShiftTradeMatchesSummaryResponse struct {
	Count                   int    `json:"count,omitempty"`
	CrossWeekReceivingCount int    `json:"crossWeekReceivingCount,omitempty"`
	WeekDate                string `json:"weekDate,omitempty"`
}

type WeekShiftTradeResponse struct {
	MatchReview *ShiftTradeMatchReviewResponse `json:"matchReview,omitempty"`
	Trade       *ShiftTradeResponse            `json:"trade,omitempty"`
}

type WfmAgent struct {
	AcceptDirectShiftTrades bool                        `json:"acceptDirectShiftTrades,omitempty"`
	Id                      string                      `json:"id,omitempty"`
	Languages               []*LanguageReference        `json:"languages,omitempty"`
	Metadata                *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	Queues                  []*QueueReference           `json:"queues,omitempty"`
	Schedulable             bool                        `json:"schedulable,omitempty"`
	SelfUri                 string                      `json:"selfUri,omitempty"`
	Skills                  []*RoutingSkillReference    `json:"skills,omitempty"`
	User                    *UserReference              `json:"user,omitempty"`
	WorkPlan                *WorkPlanReference          `json:"workPlan,omitempty"`
	WorkPlanOverrides       []*WorkPlanOverride         `json:"workPlanOverrides,omitempty"`
	WorkPlanRotation        *WorkPlanRotationReference  `json:"workPlanRotation,omitempty"`
}

type WfmAgentHistoricalAdherenceJobReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	Status  string `json:"status,omitempty"`
}

type WfmAgentHistoricalAdherenceResponse struct {
	DownloadUrls []string                                 `json:"downloadUrls,omitempty"`
	Job          *WfmAgentHistoricalAdherenceJobReference `json:"job,omitempty"`
	Result       *WfmAgentHistoricalAdherenceResult       `json:"result,omitempty"`
}

type WfmAgentHistoricalAdherenceResult struct {
	Actuals                      []*HistoricalAdherenceActuals       `json:"actuals,omitempty"`
	AdherencePercentage          float64                             `json:"adherencePercentage,omitempty"`
	CalculationsCompletedDate    string                              `json:"calculationsCompletedDate,omitempty"`
	ConformancePercentage        float64                             `json:"conformancePercentage,omitempty"`
	DayMetrics                   []*AgentAdherenceDayMetrics         `json:"dayMetrics,omitempty"`
	EndDate                      string                              `json:"endDate,omitempty"`
	ExceptionInfo                []*HistoricalAdherenceExceptionInfo `json:"exceptionInfo,omitempty"`
	Impact                       string                              `json:"impact,omitempty"`
	ScheduledActivities          []*AgentAdherenceScheduledActivity  `json:"scheduledActivities,omitempty"`
	SecondaryPresenceLookupItems []*SecondaryPresenceLookupItem      `json:"secondaryPresenceLookupItems,omitempty"`
	StartDate                    string                              `json:"startDate,omitempty"`
	TargetAdherencePercentage    float64                             `json:"targetAdherencePercentage,omitempty"`
	User                         *UserReference                      `json:"user,omitempty"`
}

type WfmEntityMetadata struct {
	CreatedBy    *UserReference `json:"createdBy,omitempty"`
	DateCreated  string         `json:"dateCreated,omitempty"`
	DateModified string         `json:"dateModified,omitempty"`
	ModifiedBy   *UserReference `json:"modifiedBy,omitempty"`
}

type WfmForecastModificationIntervalOffsetValue struct {
	IntervalIndex int     `json:"intervalIndex,omitempty"`
	Value         float64 `json:"value,omitempty"`
}

type WfmHistoricalAdherenceBulkItem struct {
	EndDate           string   `json:"endDate,omitempty"`
	IncludeActuals    bool     `json:"includeActuals,omitempty"`
	IncludeExceptions bool     `json:"includeExceptions,omitempty"`
	ManagementUnitId  string   `json:"managementUnitId,omitempty"`
	StartDate         string   `json:"startDate,omitempty"`
	UserIds           []string `json:"userIds,omitempty"`
}

type WfmHistoricalAdherenceBulkJobReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	Status  string `json:"status,omitempty"`
}

type WfmHistoricalAdherenceBulkQuery struct {
	Items    []*WfmHistoricalAdherenceBulkItem `json:"items,omitempty"`
	TimeZone string                            `json:"timeZone,omitempty"`
}

type WfmHistoricalAdherenceBulkResponse struct {
	DownloadResult *WfmHistoricalAdherenceBulkResult       `json:"downloadResult,omitempty"`
	DownloadUrls   []string                                `json:"downloadUrls,omitempty"`
	Job            *WfmHistoricalAdherenceBulkJobReference `json:"job,omitempty"`
}

type WfmHistoricalAdherenceBulkResult struct {
	EndDate                       string                                  `json:"endDate,omitempty"`
	LookupIdToSecondaryPresenceId map[string]any                          `json:"lookupIdToSecondaryPresenceId,omitempty"`
	ManagementUnitId              string                                  `json:"managementUnitId,omitempty"`
	StartDate                     string                                  `json:"startDate,omitempty"`
	UserResults                   []*WfmHistoricalAdherenceBulkUserResult `json:"userResults,omitempty"`
}

type WfmHistoricalAdherenceBulkUserDayMetrics struct {
	ActualLengthSeconds        int     `json:"actualLengthSeconds,omitempty"`
	AdherencePercentage        float64 `json:"adherencePercentage,omitempty"`
	AdherenceScheduleSeconds   int     `json:"adherenceScheduleSeconds,omitempty"`
	ConformanceActualSeconds   int     `json:"conformanceActualSeconds,omitempty"`
	ConformancePercentage      float64 `json:"conformancePercentage,omitempty"`
	ConformanceScheduleSeconds int     `json:"conformanceScheduleSeconds,omitempty"`
	DayStartOffsetSeconds      int     `json:"dayStartOffsetSeconds,omitempty"`
	ExceptionCount             int     `json:"exceptionCount,omitempty"`
	ExceptionDurationSeconds   int     `json:"exceptionDurationSeconds,omitempty"`
	ImpactSeconds              int     `json:"impactSeconds,omitempty"`
	ScheduleLengthSeconds      int     `json:"scheduleLengthSeconds,omitempty"`
}

type WfmHistoricalAdherenceBulkUserResult struct {
	Actuals               []*HistoricalAdherenceActuals               `json:"actuals,omitempty"`
	AdherencePercentage   float64                                     `json:"adherencePercentage,omitempty"`
	ConformancePercentage float64                                     `json:"conformancePercentage,omitempty"`
	DayMetrics            []*WfmHistoricalAdherenceBulkUserDayMetrics `json:"dayMetrics,omitempty"`
	ExceptionInfo         []*HistoricalAdherenceExceptionInfo         `json:"exceptionInfo,omitempty"`
	Impact                string                                      `json:"impact,omitempty"`
	UserId                string                                      `json:"userId,omitempty"`
}

type WfmHistoricalAdherenceQuery struct {
	EndDate           string   `json:"endDate,omitempty"`
	IncludeExceptions bool     `json:"includeExceptions,omitempty"`
	StartDate         string   `json:"startDate,omitempty"`
	TeamIds           []string `json:"teamIds,omitempty"`
	TimeZone          string   `json:"timeZone,omitempty"`
	UserIds           []string `json:"userIds,omitempty"`
}

type WfmHistoricalAdherenceQueryForAgent struct {
	EndDate   string `json:"endDate,omitempty"`
	StartDate string `json:"startDate,omitempty"`
	TimeZone  string `json:"timeZone,omitempty"`
}

type WfmHistoricalAdherenceQueryForTeams struct {
	EndDate           string   `json:"endDate,omitempty"`
	IncludeExceptions bool     `json:"includeExceptions,omitempty"`
	StartDate         string   `json:"startDate,omitempty"`
	TimeZone          string   `json:"timeZone,omitempty"`
	UserIds           []string `json:"userIds,omitempty"`
}

type WfmHistoricalAdherenceResponse struct {
	DownloadResult *WfmHistoricalAdherenceResultWrapper `json:"downloadResult,omitempty"`
	DownloadUrl    string                               `json:"downloadUrl,omitempty"`
	DownloadUrls   []string                             `json:"downloadUrls,omitempty"`
	Id             string                               `json:"id,omitempty"`
	QueryState     string                               `json:"queryState,omitempty"`
}

type WfmHistoricalAdherenceResultWrapper struct {
	Data                          []*HistoricalAdherenceQueryResult `json:"data,omitempty"`
	EntityId                      string                            `json:"entityId,omitempty"`
	LookupIdToSecondaryPresenceId map[string]any                    `json:"lookupIdToSecondaryPresenceId,omitempty"`
}

type WfmHistoricalShrinkageRequest struct {
	EndDate     string `json:"endDate,omitempty"`
	Granularity string `json:"granularity,omitempty"`
	StartDate   string `json:"startDate,omitempty"`
	TimeZone    string `json:"timeZone,omitempty"`
}

type WfmHistoricalShrinkageResponse struct {
	DownloadResult *HistoricalShrinkageResultListing `json:"downloadResult,omitempty"`
	DownloadUrls   []string                          `json:"downloadUrls,omitempty"`
	OperationId    string                            `json:"operationId,omitempty"`
	State          string                            `json:"state,omitempty"`
}

type WfmHistoricalShrinkageTeamsRequest struct {
	EndDate     string `json:"endDate,omitempty"`
	Granularity string `json:"granularity,omitempty"`
	StartDate   string `json:"startDate,omitempty"`
	TimeZone    string `json:"timeZone,omitempty"`
}

type WfmIntegrationListing struct {
	Entities []*WfmIntegrationResponse `json:"entities,omitempty"`
}

type WfmIntegrationReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WfmIntegrationResponse struct {
	Active  bool   `json:"active,omitempty"`
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WfmIntradayPlanningGroupListing struct {
	Entities     []*ForecastPlanningGroupResponse `json:"entities,omitempty"`
	NoDataReason string                           `json:"noDataReason,omitempty"`
}

type WfmProcessUploadRequest struct {
	UploadKey string `json:"uploadKey,omitempty"`
}

type WfmServiceGoalImpact struct {
	DecreaseByPercent float64 `json:"decreaseByPercent,omitempty"`
	IncreaseByPercent float64 `json:"increaseByPercent,omitempty"`
}

type WfmServiceGoalImpactSettings struct {
	AbandonRate          *WfmServiceGoalImpact `json:"abandonRate,omitempty"`
	AverageSpeedOfAnswer *WfmServiceGoalImpact `json:"averageSpeedOfAnswer,omitempty"`
	ServiceLevel         *WfmServiceGoalImpact `json:"serviceLevel,omitempty"`
}

type WfmTimeSpan struct {
	LengthMinutes int    `json:"lengthMinutes,omitempty"`
	StartDate     string `json:"startDate,omitempty"`
}

type WfmUserEntityListing struct {
	Entities []*UserReference `json:"entities,omitempty"`
}

type WfmUserNotification struct {
	AdherenceExplanation        *AdherenceExplanationNotification `json:"adherenceExplanation,omitempty"`
	AgentNotification           bool                              `json:"agentNotification,omitempty"`
	AlternativeShift            *AlternativeShiftNotification     `json:"alternativeShift,omitempty"`
	Id                          string                            `json:"id,omitempty"`
	MarkedAsRead                bool                              `json:"markedAsRead,omitempty"`
	MutableGroupId              string                            `json:"mutableGroupId,omitempty"`
	OtherNotificationIdsInGroup []string                          `json:"otherNotificationIdsInGroup,omitempty"`
	ShiftTrade                  *ShiftTradeNotification           `json:"shiftTrade,omitempty"`
	TimeOffRequest              *TimeOffRequestNotification       `json:"timeOffRequest,omitempty"`
	Timestamp                   string                            `json:"timestamp,omitempty"`
	Type                        string                            `json:"type,omitempty"`
}

type WfmVersionedEntityMetadata struct {
	CreatedBy    *UserReference `json:"createdBy,omitempty"`
	DateCreated  string         `json:"dateCreated,omitempty"`
	DateModified string         `json:"dateModified,omitempty"`
	ModifiedBy   *UserReference `json:"modifiedBy,omitempty"`
	Version      int            `json:"version,omitempty"`
}

type WorkPlan struct {
	AgentCount                                       int                            `json:"agentCount,omitempty"`
	Agents                                           []*DeletableUserReference      `json:"agents,omitempty"`
	ConstrainMaximumConsecutiveWorkingDays           bool                           `json:"constrainMaximumConsecutiveWorkingDays,omitempty"`
	ConstrainMaximumConsecutiveWorkingWeekends       bool                           `json:"constrainMaximumConsecutiveWorkingWeekends,omitempty"`
	ConstrainMaximumWorkingWeekendsPerPlanningPeriod bool                           `json:"constrainMaximumWorkingWeekendsPerPlanningPeriod,omitempty"`
	ConstrainMinimumTimeBetweenShifts                bool                           `json:"constrainMinimumTimeBetweenShifts,omitempty"`
	ConstrainPaidTimeGranularity                     bool                           `json:"constrainPaidTimeGranularity,omitempty"`
	ConstrainWeeklyPaidTime                          bool                           `json:"constrainWeeklyPaidTime,omitempty"`
	Enabled                                          bool                           `json:"enabled,omitempty"`
	FlexibleWeeklyPaidTime                           bool                           `json:"flexibleWeeklyPaidTime,omitempty"`
	Id                                               string                         `json:"id,omitempty"`
	MaximumConsecutiveWorkingDays                    int                            `json:"maximumConsecutiveWorkingDays,omitempty"`
	MaximumConsecutiveWorkingWeekends                int                            `json:"maximumConsecutiveWorkingWeekends,omitempty"`
	MaximumDays                                      int                            `json:"maximumDays,omitempty"`
	MaximumDaysOffPerPlanningPeriod                  int                            `json:"maximumDaysOffPerPlanningPeriod,omitempty"`
	MaximumPaidMinutesPerPlanningPeriod              int                            `json:"maximumPaidMinutesPerPlanningPeriod,omitempty"`
	MaximumWorkingWeekendsPerPlanningPeriod          int                            `json:"maximumWorkingWeekendsPerPlanningPeriod,omitempty"`
	Metadata                                         *WfmVersionedEntityMetadata    `json:"metadata,omitempty"`
	MinimumConsecutiveNonWorkingMinutesPerWeek       int                            `json:"minimumConsecutiveNonWorkingMinutesPerWeek,omitempty"`
	MinimumDaysOffPerPlanningPeriod                  int                            `json:"minimumDaysOffPerPlanningPeriod,omitempty"`
	MinimumPaidMinutesPerPlanningPeriod              int                            `json:"minimumPaidMinutesPerPlanningPeriod,omitempty"`
	MinimumShiftStartDistanceMinutes                 int                            `json:"minimumShiftStartDistanceMinutes,omitempty"`
	MinimumTimeBetweenShiftsMinutes                  int                            `json:"minimumTimeBetweenShiftsMinutes,omitempty"`
	MinimumWorkingDaysPerWeek                        int                            `json:"minimumWorkingDaysPerWeek,omitempty"`
	Name                                             string                         `json:"name,omitempty"`
	OptionalDays                                     *SetWrapperDayOfWeek           `json:"optionalDays,omitempty"`
	PaidTimeGranularityMinutes                       int                            `json:"paidTimeGranularityMinutes,omitempty"`
	SelfUri                                          string                         `json:"selfUri,omitempty"`
	ShiftStartVariancePeriod                         string                         `json:"shiftStartVariancePeriod,omitempty"`
	ShiftStartVarianceType                           string                         `json:"shiftStartVarianceType,omitempty"`
	ShiftStartVariances                              *ListWrapperShiftStartVariance `json:"shiftStartVariances,omitempty"`
	Shifts                                           []*WorkPlanShift               `json:"shifts,omitempty"`
	Valid                                            bool                           `json:"valid,omitempty"`
	WeeklyExactPaidMinutes                           int                            `json:"weeklyExactPaidMinutes,omitempty"`
	WeeklyMaximumPaidMinutes                         int                            `json:"weeklyMaximumPaidMinutes,omitempty"`
	WeeklyMinimumPaidMinutes                         int                            `json:"weeklyMinimumPaidMinutes,omitempty"`
}

type WorkPlanActivity struct {
	ActivityCodeId                     string `json:"activityCodeId,omitempty"`
	CountsAsContiguousWorkTime         bool   `json:"countsAsContiguousWorkTime,omitempty"`
	CountsAsPaidTime                   bool   `json:"countsAsPaidTime,omitempty"`
	Delete                             bool   `json:"delete,omitempty"`
	Description                        string `json:"description,omitempty"`
	EarliestStartTimeMinutes           int    `json:"earliestStartTimeMinutes,omitempty"`
	ExactStartTimeMinutes              int    `json:"exactStartTimeMinutes,omitempty"`
	FlexibleStartTime                  bool   `json:"flexibleStartTime,omitempty"`
	Id                                 string `json:"id,omitempty"`
	LatestStartTimeMinutes             int    `json:"latestStartTimeMinutes,omitempty"`
	LengthMinutes                      int    `json:"lengthMinutes,omitempty"`
	MaximumLengthFromShiftEndMinutes   int    `json:"maximumLengthFromShiftEndMinutes,omitempty"`
	MinimumLengthFromShiftEndMinutes   int    `json:"minimumLengthFromShiftEndMinutes,omitempty"`
	MinimumLengthFromShiftStartMinutes int    `json:"minimumLengthFromShiftStartMinutes,omitempty"`
	StartTimeIncrementMinutes          int    `json:"startTimeIncrementMinutes,omitempty"`
	StartTimeIsRelativeToShiftStart    bool   `json:"startTimeIsRelativeToShiftStart,omitempty"`
	ValidationId                       string `json:"validationId,omitempty"`
}

type WorkPlanBid struct {
	AgentRankingType              string                            `json:"agentRankingType,omitempty"`
	BidType                       string                            `json:"bidType,omitempty"`
	BidWindowEndDate              string                            `json:"bidWindowEndDate,omitempty"`
	BidWindowStartDate            string                            `json:"bidWindowStartDate,omitempty"`
	EffectiveDate                 string                            `json:"effectiveDate,omitempty"`
	EndOverridesAndRotations      bool                              `json:"endOverridesAndRotations,omitempty"`
	Forecast                      *BuShortTermForecastWeekReference `json:"forecast,omitempty"`
	Id                            string                            `json:"id,omitempty"`
	Metadata                      *WorkPlanBidMetadata              `json:"metadata,omitempty"`
	Name                          string                            `json:"name,omitempty"`
	PublishedDate                 string                            `json:"publishedDate,omitempty"`
	RankingTiebreakerType         string                            `json:"rankingTiebreakerType,omitempty"`
	SelfUri                       string                            `json:"selfUri,omitempty"`
	Status                        string                            `json:"status,omitempty"`
	WorkPlanFieldsVisibleToAgents []string                          `json:"workPlanFieldsVisibleToAgents,omitempty"`
}

type WorkPlanBidGroup struct {
	Agents         []*UserReference            `json:"agents,omitempty"`
	ManagementUnit *ManagementUnitReference    `json:"managementUnit,omitempty"`
	Name           string                      `json:"name,omitempty"`
	PlanningGroups []*PlanningGroupReference   `json:"planningGroups,omitempty"`
	WorkPlans      []*BidGroupWorkPlanResponse `json:"workPlans,omitempty"`
}

type WorkPlanBidGroupCreate struct {
	AgentIds         []string                   `json:"agentIds,omitempty"`
	ManagementUnitId string                     `json:"managementUnitId,omitempty"`
	Name             string                     `json:"name,omitempty"`
	PlanningGroupIds []string                   `json:"planningGroupIds,omitempty"`
	WorkPlans        []*BidGroupWorkPlanRequest `json:"workPlans,omitempty"`
}

type WorkPlanBidGroupResponse struct {
	Id               string               `json:"id,omitempty"`
	Metadata         *WorkPlanBidMetadata `json:"metadata,omitempty"`
	SelfUri          string               `json:"selfUri,omitempty"`
	WorkPlanBidGroup *WorkPlanBidGroup    `json:"workPlanBidGroup,omitempty"`
}

type WorkPlanBidGroupSummary struct {
	AgentCount         int                      `json:"agentCount,omitempty"`
	Id                 string                   `json:"id,omitempty"`
	ManagementUnit     *ManagementUnitReference `json:"managementUnit,omitempty"`
	Name               string                   `json:"name,omitempty"`
	PlanningGroupCount int                      `json:"planningGroupCount,omitempty"`
	SelfUri            string                   `json:"selfUri,omitempty"`
	WorkPlanCount      int                      `json:"workPlanCount,omitempty"`
}

type WorkPlanBidGroupSummaryList struct {
	WorkPlanBidGroupSummaryList []*WorkPlanBidGroupSummary `json:"workPlanBidGroupSummaryList,omitempty"`
}

type WorkPlanBidGroupUpdate struct {
	AgentIds         *ListWrapperString                  `json:"agentIds,omitempty"`
	ManagementUnitId string                              `json:"managementUnitId,omitempty"`
	Name             string                              `json:"name,omitempty"`
	PlanningGroupIds *ListWrapperString                  `json:"planningGroupIds,omitempty"`
	WorkPlans        *ListWrapperBidGroupWorkPlanRequest `json:"workPlans,omitempty"`
}

type WorkPlanBidListResponse struct {
	Entities []*WorkPlanBid `json:"entities,omitempty"`
}

type WorkPlanBidMetadata struct {
	CreatedBy    *UserReference `json:"createdBy,omitempty"`
	CreatedDate  string         `json:"createdDate,omitempty"`
	ModifiedBy   *UserReference `json:"modifiedBy,omitempty"`
	ModifiedDate string         `json:"modifiedDate,omitempty"`
}

type WorkPlanBidRanks struct {
	BiddingTieBreaker          string `json:"biddingTieBreaker,omitempty"`
	Id                         string `json:"id,omitempty"`
	SelfUri                    string `json:"selfUri,omitempty"`
	WorkPlanBiddingPerformance int    `json:"workPlanBiddingPerformance,omitempty"`
}

type WorkPlanConfigurationViolationMessage struct {
	Arguments []*WorkPlanValidationMessageArgument `json:"arguments,omitempty"`
	Severity  string                               `json:"severity,omitempty"`
	Type      string                               `json:"type,omitempty"`
}

type WorkPlanConstraintConflictMessage struct {
	Arguments []*WorkPlanValidationMessageArgument `json:"arguments,omitempty"`
	Type      string                               `json:"type,omitempty"`
}

type WorkPlanConstraintMessage struct {
	Arguments []*WorkPlanValidationMessageArgument `json:"arguments,omitempty"`
	Type      string                               `json:"type,omitempty"`
}

type WorkPlanConstraintViolationMessage struct {
	Arguments []*UnavailableTimesViolationMessageArgument `json:"arguments,omitempty"`
	Type      string                                      `json:"type,omitempty"`
}

type WorkPlanConstraintsViolationMessage struct {
	FixableConstraintsMessages []*WorkPlanConstraintViolationMessage `json:"fixableConstraintsMessages,omitempty"`
	Type                       string                                `json:"type,omitempty"`
}

type WorkPlanListItemResponse struct {
	AgentCount                                       int                            `json:"agentCount,omitempty"`
	Agents                                           []*DeletableUserReference      `json:"agents,omitempty"`
	ConstrainMaximumConsecutiveWorkingDays           bool                           `json:"constrainMaximumConsecutiveWorkingDays,omitempty"`
	ConstrainMaximumConsecutiveWorkingWeekends       bool                           `json:"constrainMaximumConsecutiveWorkingWeekends,omitempty"`
	ConstrainMaximumWorkingWeekendsPerPlanningPeriod bool                           `json:"constrainMaximumWorkingWeekendsPerPlanningPeriod,omitempty"`
	ConstrainMinimumTimeBetweenShifts                bool                           `json:"constrainMinimumTimeBetweenShifts,omitempty"`
	ConstrainPaidTimeGranularity                     bool                           `json:"constrainPaidTimeGranularity,omitempty"`
	ConstrainWeeklyPaidTime                          bool                           `json:"constrainWeeklyPaidTime,omitempty"`
	Enabled                                          bool                           `json:"enabled,omitempty"`
	FlexibleWeeklyPaidTime                           bool                           `json:"flexibleWeeklyPaidTime,omitempty"`
	Id                                               string                         `json:"id,omitempty"`
	MaximumConsecutiveWorkingDays                    int                            `json:"maximumConsecutiveWorkingDays,omitempty"`
	MaximumConsecutiveWorkingWeekends                int                            `json:"maximumConsecutiveWorkingWeekends,omitempty"`
	MaximumDays                                      int                            `json:"maximumDays,omitempty"`
	MaximumDaysOffPerPlanningPeriod                  int                            `json:"maximumDaysOffPerPlanningPeriod,omitempty"`
	MaximumPaidMinutesPerPlanningPeriod              int                            `json:"maximumPaidMinutesPerPlanningPeriod,omitempty"`
	MaximumWorkingWeekendsPerPlanningPeriod          int                            `json:"maximumWorkingWeekendsPerPlanningPeriod,omitempty"`
	Metadata                                         *WfmVersionedEntityMetadata    `json:"metadata,omitempty"`
	MinimumConsecutiveNonWorkingMinutesPerWeek       int                            `json:"minimumConsecutiveNonWorkingMinutesPerWeek,omitempty"`
	MinimumDaysOffPerPlanningPeriod                  int                            `json:"minimumDaysOffPerPlanningPeriod,omitempty"`
	MinimumPaidMinutesPerPlanningPeriod              int                            `json:"minimumPaidMinutesPerPlanningPeriod,omitempty"`
	MinimumShiftStartDistanceMinutes                 int                            `json:"minimumShiftStartDistanceMinutes,omitempty"`
	MinimumTimeBetweenShiftsMinutes                  int                            `json:"minimumTimeBetweenShiftsMinutes,omitempty"`
	MinimumWorkingDaysPerWeek                        int                            `json:"minimumWorkingDaysPerWeek,omitempty"`
	Name                                             string                         `json:"name,omitempty"`
	OptionalDays                                     *SetWrapperDayOfWeek           `json:"optionalDays,omitempty"`
	PaidTimeGranularityMinutes                       int                            `json:"paidTimeGranularityMinutes,omitempty"`
	SelfUri                                          string                         `json:"selfUri,omitempty"`
	ShiftStartVariancePeriod                         string                         `json:"shiftStartVariancePeriod,omitempty"`
	ShiftStartVarianceType                           string                         `json:"shiftStartVarianceType,omitempty"`
	ShiftStartVariances                              *ListWrapperShiftStartVariance `json:"shiftStartVariances,omitempty"`
	Shifts                                           []*WorkPlanShift               `json:"shifts,omitempty"`
	Valid                                            bool                           `json:"valid,omitempty"`
	WeeklyExactPaidMinutes                           int                            `json:"weeklyExactPaidMinutes,omitempty"`
	WeeklyMaximumPaidMinutes                         int                            `json:"weeklyMaximumPaidMinutes,omitempty"`
	WeeklyMinimumPaidMinutes                         int                            `json:"weeklyMinimumPaidMinutes,omitempty"`
}

type WorkPlanListResponse struct {
	DownloadUrl string                      `json:"downloadUrl,omitempty"`
	Entities    []*WorkPlanListItemResponse `json:"entities,omitempty"`
}

type WorkPlanOverride struct {
	StartDate string             `json:"startDate,omitempty"`
	WeekCount int                `json:"weekCount,omitempty"`
	WorkPlan  *WorkPlanReference `json:"workPlan,omitempty"`
}

type WorkPlanOverrideListWrapperWorkPlanOverrideRequest struct {
	DeleteAll bool                       `json:"deleteAll,omitempty"`
	Values    []*WorkPlanOverrideRequest `json:"values,omitempty"`
}

type WorkPlanOverrideRequest struct {
	Action     string `json:"action,omitempty"`
	StartDate  string `json:"startDate,omitempty"`
	WeekCount  int    `json:"weekCount,omitempty"`
	WorkPlanId string `json:"workPlanId,omitempty"`
}

type WorkPlanPatternRequest struct {
	WorkPlanIds []string `json:"workPlanIds,omitempty"`
}

type WorkPlanPatternResponse struct {
	WorkPlans []*WorkPlanReference `json:"workPlans,omitempty"`
}

type WorkPlanReference struct {
	Id             string                   `json:"id,omitempty"`
	ManagementUnit *ManagementUnitReference `json:"managementUnit,omitempty"`
	SelfUri        string                   `json:"selfUri,omitempty"`
}

type WorkPlanRotationAgentResponse struct {
	DateRange *DateRangeWithOptionalEnd `json:"dateRange,omitempty"`
	Position  int                       `json:"position,omitempty"`
	User      *UserReference            `json:"user,omitempty"`
}

type WorkPlanRotationListResponse struct {
	Entities []*WorkPlanRotationResponse `json:"entities,omitempty"`
}

type WorkPlanRotationReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WorkPlanRotationResponse struct {
	AgentCount int                              `json:"agentCount,omitempty"`
	Agents     []*WorkPlanRotationAgentResponse `json:"agents,omitempty"`
	DateRange  *DateRangeWithOptionalEnd        `json:"dateRange,omitempty"`
	Enabled    bool                             `json:"enabled,omitempty"`
	Id         string                           `json:"id,omitempty"`
	Metadata   *WfmVersionedEntityMetadata      `json:"metadata,omitempty"`
	Name       string                           `json:"name,omitempty"`
	Pattern    *WorkPlanPatternResponse         `json:"pattern,omitempty"`
	SelfUri    string                           `json:"selfUri,omitempty"`
}

type WorkPlanShift struct {
	Activities                           []*WorkPlanActivity             `json:"activities,omitempty"`
	ConstrainContiguousWorkTime          bool                            `json:"constrainContiguousWorkTime,omitempty"`
	ConstrainDayOff                      bool                            `json:"constrainDayOff,omitempty"`
	ConstrainEarliestStopTime            bool                            `json:"constrainEarliestStopTime,omitempty"`
	ConstrainLatestStopTime              bool                            `json:"constrainLatestStopTime,omitempty"`
	ConstrainStopTime                    bool                            `json:"constrainStopTime,omitempty"`
	DayOffRule                           string                          `json:"dayOffRule,omitempty"`
	Days                                 *SetWrapperDayOfWeek            `json:"days,omitempty"`
	Delete                               bool                            `json:"delete,omitempty"`
	EarliestStartTimeMinutesFromMidnight int                             `json:"earliestStartTimeMinutesFromMidnight,omitempty"`
	EarliestStopTimeMinutesFromMidnight  int                             `json:"earliestStopTimeMinutesFromMidnight,omitempty"`
	ExactPaidTimeMinutes                 int                             `json:"exactPaidTimeMinutes,omitempty"`
	ExactStartTimeMinutesFromMidnight    int                             `json:"exactStartTimeMinutesFromMidnight,omitempty"`
	FlexiblePaidTime                     bool                            `json:"flexiblePaidTime,omitempty"`
	FlexibleStartTime                    bool                            `json:"flexibleStartTime,omitempty"`
	Id                                   string                          `json:"id,omitempty"`
	LatestStartTimeMinutesFromMidnight   int                             `json:"latestStartTimeMinutesFromMidnight,omitempty"`
	LatestStopTimeMinutesFromMidnight    int                             `json:"latestStopTimeMinutesFromMidnight,omitempty"`
	MaximumContiguousWorkTimeMinutes     int                             `json:"maximumContiguousWorkTimeMinutes,omitempty"`
	MaximumPaidTimeMinutes               int                             `json:"maximumPaidTimeMinutes,omitempty"`
	MinimumContiguousWorkTimeMinutes     int                             `json:"minimumContiguousWorkTimeMinutes,omitempty"`
	MinimumPaidTimeMinutes               int                             `json:"minimumPaidTimeMinutes,omitempty"`
	Name                                 string                          `json:"name,omitempty"`
	PlanningPeriodConstraints            *PlanningPeriodShiftConstraints `json:"planningPeriodConstraints,omitempty"`
	StartIncrementMinutes                int                             `json:"startIncrementMinutes,omitempty"`
	ValidationId                         string                          `json:"validationId,omitempty"`
}

type WorkPlanValidationMessageArgument struct {
	Type  string `json:"type,omitempty"`
	Value string `json:"value,omitempty"`
}

type WorkPlanValidationRequest struct {
	AgentCount                                       int                            `json:"agentCount,omitempty"`
	Agents                                           []*DeletableUserReference      `json:"agents,omitempty"`
	ConstrainMaximumConsecutiveWorkingDays           bool                           `json:"constrainMaximumConsecutiveWorkingDays,omitempty"`
	ConstrainMaximumConsecutiveWorkingWeekends       bool                           `json:"constrainMaximumConsecutiveWorkingWeekends,omitempty"`
	ConstrainMaximumWorkingWeekendsPerPlanningPeriod bool                           `json:"constrainMaximumWorkingWeekendsPerPlanningPeriod,omitempty"`
	ConstrainMinimumTimeBetweenShifts                bool                           `json:"constrainMinimumTimeBetweenShifts,omitempty"`
	ConstrainPaidTimeGranularity                     bool                           `json:"constrainPaidTimeGranularity,omitempty"`
	ConstrainWeeklyPaidTime                          bool                           `json:"constrainWeeklyPaidTime,omitempty"`
	Enabled                                          bool                           `json:"enabled,omitempty"`
	FlexibleWeeklyPaidTime                           bool                           `json:"flexibleWeeklyPaidTime,omitempty"`
	Id                                               string                         `json:"id,omitempty"`
	MaximumConsecutiveWorkingDays                    int                            `json:"maximumConsecutiveWorkingDays,omitempty"`
	MaximumConsecutiveWorkingWeekends                int                            `json:"maximumConsecutiveWorkingWeekends,omitempty"`
	MaximumDays                                      int                            `json:"maximumDays,omitempty"`
	MaximumDaysOffPerPlanningPeriod                  int                            `json:"maximumDaysOffPerPlanningPeriod,omitempty"`
	MaximumPaidMinutesPerPlanningPeriod              int                            `json:"maximumPaidMinutesPerPlanningPeriod,omitempty"`
	MaximumWorkingWeekendsPerPlanningPeriod          int                            `json:"maximumWorkingWeekendsPerPlanningPeriod,omitempty"`
	MinimumConsecutiveNonWorkingMinutesPerWeek       int                            `json:"minimumConsecutiveNonWorkingMinutesPerWeek,omitempty"`
	MinimumDaysOffPerPlanningPeriod                  int                            `json:"minimumDaysOffPerPlanningPeriod,omitempty"`
	MinimumPaidMinutesPerPlanningPeriod              int                            `json:"minimumPaidMinutesPerPlanningPeriod,omitempty"`
	MinimumShiftStartDistanceMinutes                 int                            `json:"minimumShiftStartDistanceMinutes,omitempty"`
	MinimumTimeBetweenShiftsMinutes                  int                            `json:"minimumTimeBetweenShiftsMinutes,omitempty"`
	MinimumWorkingDaysPerWeek                        int                            `json:"minimumWorkingDaysPerWeek,omitempty"`
	Name                                             string                         `json:"name,omitempty"`
	OptionalDays                                     *SetWrapperDayOfWeek           `json:"optionalDays,omitempty"`
	PaidTimeGranularityMinutes                       int                            `json:"paidTimeGranularityMinutes,omitempty"`
	SelfUri                                          string                         `json:"selfUri,omitempty"`
	ShiftStartVariancePeriod                         string                         `json:"shiftStartVariancePeriod,omitempty"`
	ShiftStartVarianceType                           string                         `json:"shiftStartVarianceType,omitempty"`
	ShiftStartVariances                              *ListWrapperShiftStartVariance `json:"shiftStartVariances,omitempty"`
	Shifts                                           []*WorkPlanShift               `json:"shifts,omitempty"`
	Valid                                            bool                           `json:"valid,omitempty"`
	WeeklyExactPaidMinutes                           int                            `json:"weeklyExactPaidMinutes,omitempty"`
	WeeklyMaximumPaidMinutes                         int                            `json:"weeklyMaximumPaidMinutes,omitempty"`
	WeeklyMinimumPaidMinutes                         int                            `json:"weeklyMinimumPaidMinutes,omitempty"`
}
