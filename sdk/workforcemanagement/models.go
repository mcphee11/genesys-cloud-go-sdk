package workforcemanagement

type ActivityCode struct {
	AgentTimeOffSelectable *bool                       `json:"agentTimeOffSelectable,omitempty"`
	Category               *string                     `json:"category,omitempty"`
	CountsAsPaidTime       *bool                       `json:"countsAsPaidTime,omitempty"`
	CountsAsWorkTime       *bool                       `json:"countsAsWorkTime,omitempty"`
	Id                     string                      `json:"id"`
	IsActive               *bool                       `json:"isActive,omitempty"`
	IsDefault              *bool                       `json:"isDefault,omitempty"`
	LengthInMinutes        *int                        `json:"lengthInMinutes,omitempty"`
	Metadata               *WfmVersionedEntityMetadata `json:"metadata"`
	Name                   *string                     `json:"name,omitempty"`
	SelfUri                *string                     `json:"selfUri,omitempty"`
}

type ActivityCodeContainer struct {
	ActivityCodes map[string]*ActivityCode    `json:"activityCodes,omitempty"`
	Metadata      *WfmVersionedEntityMetadata `json:"metadata"`
}

type ActivityCodeReference struct {
	Id      string  `json:"id"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type ActivityCodeStyle struct {
	BackgroundColor string `json:"backgroundColor"`
	TextColorTheme  string `json:"textColorTheme"`
}

type ActivityCodeSummary struct {
	Id                 string               `json:"id"`
	Name               *string              `json:"name,omitempty"`
	SecondaryPresences []*SecondaryPresence `json:"secondaryPresences,omitempty"`
	SelfUri            *string              `json:"selfUri,omitempty"`
}

type ActivityCodesReference struct {
	Ids     []string `json:"ids,omitempty"`
	SelfUri *string  `json:"selfUri,omitempty"`
}

type ActivityPlanAbandonRateImpactOverride struct {
	IncreaseByPercent float64 `json:"increaseByPercent"`
}

type ActivityPlanAsaImpactOverride struct {
	IncreaseByPercent float64 `json:"increaseByPercent"`
}

type ActivityPlanDeletionOccurrenceIds struct {
	Ids []string `json:"ids"`
}

type ActivityPlanDeletionSessionIds struct {
	Ids []string `json:"ids"`
}

type ActivityPlanDeletionSessionUserIds struct {
	Ids []string `json:"ids"`
}

type ActivityPlanJobException struct {
	ExceptionType string                             `json:"exceptionType"`
	Occurrences   []*ActivityPlanOccurrenceReference `json:"occurrences"`
}

type ActivityPlanJobListing struct {
	Entities []*ActivityPlanJobResponse `json:"entities,omitempty"`
}

type ActivityPlanJobResponse struct {
	ActivityPlan *ActivityPlanStructureWithOccurrenceSessionsUsersReference `json:"activityPlan"`
	Error        *ErrorBody                                                 `json:"error,omitempty"`
	Exceptions   []*ActivityPlanJobException                                `json:"exceptions"`
	Id           string                                                     `json:"id"`
	Occurrence   *ActivityPlanOccurrenceReference                           `json:"occurrence,omitempty"`
	SelfUri      *string                                                    `json:"selfUri,omitempty"`
	Status       string                                                     `json:"status"`
	Type         string                                                     `json:"type"`
}

type ActivityPlanListItem struct {
	ActivityCode          *ActivityCodeReference     `json:"activityCode"`
	CreatedBy             *UserReference             `json:"createdBy"`
	CreatedDate           string                     `json:"createdDate"`
	Description           string                     `json:"description"`
	Id                    string                     `json:"id"`
	InitialSchedulePeriod *SchedulingPeriodBase      `json:"initialSchedulePeriod,omitempty"`
	LastRunBy             *UserReference             `json:"lastRunBy,omitempty"`
	LastRunDate           *string                    `json:"lastRunDate,omitempty"`
	ManagementUnits       []*ManagementUnitReference `json:"managementUnits,omitempty"`
	ModifiedBy            *UserReference             `json:"modifiedBy"`
	ModifiedDate          string                     `json:"modifiedDate"`
	Name                  string                     `json:"name"`
	OptimizationObjective string                     `json:"optimizationObjective"`
	RecurrenceSettings    *RecurrenceSettings        `json:"recurrenceSettings,omitempty"`
	SelfUri               *string                    `json:"selfUri,omitempty"`
	State                 string                     `json:"state"`
	Type                  string                     `json:"type"`
}

type ActivityPlanListing struct {
	Entities []*ActivityPlanListItem `json:"entities,omitempty"`
}

type ActivityPlanOccurrenceListItem struct {
	AffectedScheduleIndexes   []int              `json:"affectedScheduleIndexes"`
	CreatedBy                 *UserReference     `json:"createdBy"`
	Edited                    *bool              `json:"edited,omitempty"`
	Facilitated               bool               `json:"facilitated"`
	Id                        string             `json:"id"`
	RunDate                   string             `json:"runDate"`
	ScheduledAttendeesCount   int                `json:"scheduledAttendeesCount"`
	SelfUri                   *string            `json:"selfUri,omitempty"`
	SessionCount              int                `json:"sessionCount"`
	SessionDateRange          *RequiredDateRange `json:"sessionDateRange"`
	UnscheduledAttendeesCount int                `json:"unscheduledAttendeesCount"`
	ViolationCount            *int               `json:"violationCount,omitempty"`
}

type ActivityPlanOccurrenceListing struct {
	Entities  []*ActivityPlanOccurrenceListItem `json:"entities,omitempty"`
	Schedules []*BuScheduleSummary              `json:"schedules"`
}

type ActivityPlanOccurrenceReference struct {
	Id      string  `json:"id"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type ActivityPlanOccurrenceResponse struct {
	AffectedSchedules    []*BuScheduleSummary                          `json:"affectedSchedules"`
	CreatedBy            *UserReference                                `json:"createdBy"`
	Edited               *bool                                         `json:"edited,omitempty"`
	Facilitated          bool                                          `json:"facilitated"`
	Id                   string                                        `json:"id"`
	RunDate              string                                        `json:"runDate"`
	SelfUri              *string                                       `json:"selfUri,omitempty"`
	SessionDateRange     *RequiredDateRange                            `json:"sessionDateRange"`
	Sessions             []*ActivityPlanOccurrenceSessionWithAttendees `json:"sessions"`
	UnscheduledAttendees []*ActivityPlanUnscheduledAttendee            `json:"unscheduledAttendees"`
	Violations           []*ActivityPlanOccurrenceViolation            `json:"violations,omitempty"`
}

type ActivityPlanOccurrenceSessionWithAttendees struct {
	Attendees  []*UserReference                `json:"attendees,omitempty"`
	Edited     *bool                           `json:"edited,omitempty"`
	Id         string                          `json:"id"`
	SelfUri    *string                         `json:"selfUri,omitempty"`
	Violations []*ActivityPlanSessionViolation `json:"violations,omitempty"`
}

type ActivityPlanOccurrenceSessionsUsersStructureReference struct {
	Id       string                                   `json:"id"`
	SelfUri  *string                                  `json:"selfUri,omitempty"`
	Sessions []*ActivityPlanSessionStructureReference `json:"sessions"`
}

type ActivityPlanOccurrenceViolation struct {
	Details *ActivityPlanViolationDetails `json:"details,omitempty"`
	Type    string                        `json:"type"`
}

type ActivityPlanOccurrencesDeletionJobResponse struct {
	ActivityPlan *ActivityPlanStructureWithOccurrencesReference `json:"activityPlan"`
	Error        *ErrorBody                                     `json:"error,omitempty"`
	Exceptions   []*ActivityPlanJobException                    `json:"exceptions"`
	Id           string                                         `json:"id"`
	SelfUri      *string                                        `json:"selfUri,omitempty"`
	Status       string                                         `json:"status"`
}

type ActivityPlanReference struct {
	Id      string  `json:"id"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type ActivityPlanResponse struct {
	ActivityCode               *ActivityCodeReference                  `json:"activityCode"`
	AttendeesSearchRule        *UserSearchRule                         `json:"attendeesSearchRule,omitempty"`
	CountsAsPaidTime           bool                                    `json:"countsAsPaidTime"`
	CreatedBy                  *UserReference                          `json:"createdBy"`
	CreatedDate                string                                  `json:"createdDate"`
	Description                string                                  `json:"description"`
	Facilitated                bool                                    `json:"facilitated"`
	FacilitatorsSearchRule     *UserSearchRule                         `json:"facilitatorsSearchRule,omitempty"`
	FixedAvailability          []*FixedAvailability                    `json:"fixedAvailability,omitempty"`
	GroupSettings              *GroupSettings                          `json:"groupSettings,omitempty"`
	Id                         string                                  `json:"id"`
	InitialSchedulePeriod      *SchedulingPeriod                       `json:"initialSchedulePeriod"`
	LastRunBy                  *UserReference                          `json:"lastRunBy,omitempty"`
	LastRunDate                *string                                 `json:"lastRunDate,omitempty"`
	LengthMinutes              int                                     `json:"lengthMinutes"`
	ManagementUnits            []*ManagementUnitReference              `json:"managementUnits,omitempty"`
	ModifiedBy                 *UserReference                          `json:"modifiedBy"`
	ModifiedDate               string                                  `json:"modifiedDate"`
	Name                       string                                  `json:"name"`
	OptimizationObjective      string                                  `json:"optimizationObjective"`
	RecurrenceSettings         *RecurrenceSettings                     `json:"recurrenceSettings,omitempty"`
	SelfUri                    *string                                 `json:"selfUri,omitempty"`
	ServiceGoalImpactOverrides *ActivityPlanServiceGoalImpactOverrides `json:"serviceGoalImpactOverrides,omitempty"`
	StartTimeIncrementMinutes  *int                                    `json:"startTimeIncrementMinutes,omitempty"`
	State                      string                                  `json:"state"`
	TransitionTimeMinutes      int                                     `json:"transitionTimeMinutes"`
	Type                       string                                  `json:"type"`
}

type ActivityPlanRunJobResponse struct {
	ActivityPlan *ActivityPlanReference      `json:"activityPlan"`
	Error        *ErrorBody                  `json:"error,omitempty"`
	Exceptions   []*ActivityPlanJobException `json:"exceptions"`
	Id           string                      `json:"id"`
	SelfUri      *string                     `json:"selfUri,omitempty"`
	Status       string                      `json:"status"`
}

type ActivityPlanServiceGoalImpactOverrides struct {
	AbandonRate          *ActivityPlanAbandonRateImpactOverride  `json:"abandonRate"`
	AverageSpeedOfAnswer *ActivityPlanAsaImpactOverride          `json:"averageSpeedOfAnswer"`
	ServiceLevel         *ActivityPlanServiceLevelImpactOverride `json:"serviceLevel"`
}

type ActivityPlanServiceLevelImpactOverride struct {
	DecreaseByPercent float64 `json:"decreaseByPercent"`
}

type ActivityPlanSessionStructureReference struct {
	Id      string           `json:"id"`
	SelfUri *string          `json:"selfUri,omitempty"`
	Users   []*UserReference `json:"users,omitempty"`
}

type ActivityPlanSessionViolation struct {
	Details *ActivityPlanViolationDetails `json:"details,omitempty"`
	Type    string                        `json:"type"`
}

type ActivityPlanStructureWithOccurrenceSessionsUsersReference struct {
	Id          string                                                   `json:"id"`
	Occurrences []*ActivityPlanOccurrenceSessionsUsersStructureReference `json:"occurrences"`
	SelfUri     *string                                                  `json:"selfUri,omitempty"`
}

type ActivityPlanStructureWithOccurrencesReference struct {
	Id          string                             `json:"id"`
	Occurrences []*ActivityPlanOccurrenceReference `json:"occurrences"`
	SelfUri     *string                            `json:"selfUri,omitempty"`
}

type ActivityPlanUnscheduledAttendee struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type ActivityPlanViolationDetails struct {
	Actual   string `json:"actual"`
	Expected string `json:"expected"`
}

type AddAdherenceAdjustmentAdminRequest struct {
	LengthMinutes  int     `json:"lengthMinutes"`
	ReasonCodeId   string  `json:"reasonCodeId"`
	StartDate      string  `json:"startDate"`
	Status         *string `json:"status,omitempty"`
	SubmitterNotes *string `json:"submitterNotes,omitempty"`
}

type AddAdherenceAdjustmentAgentRequest struct {
	LengthMinutes  int     `json:"lengthMinutes"`
	ReasonCodeId   string  `json:"reasonCodeId"`
	StartDate      string  `json:"startDate"`
	SubmitterNotes *string `json:"submitterNotes,omitempty"`
}

type AddAdherenceExplanationAdminRequest struct {
	LengthMinutes int     `json:"lengthMinutes"`
	Notes         *string `json:"notes,omitempty"`
	StartDate     string  `json:"startDate"`
	Status        *string `json:"status,omitempty"`
	Type          string  `json:"type"`
}

type AddAdherenceExplanationAgentRequest struct {
	LengthMinutes int     `json:"lengthMinutes"`
	Notes         *string `json:"notes,omitempty"`
	StartDate     string  `json:"startDate"`
	Type          string  `json:"type"`
}

type AddOpportunityBody struct {
	ActivityCodeId string  `json:"activityCodeId"`
	ApprovalType   string  `json:"approvalType"`
	Capacity       int     `json:"capacity"`
	DeadlineDate   string  `json:"deadlineDate"`
	Description    *string `json:"description,omitempty"`
	EndDate        string  `json:"endDate"`
	Name           string  `json:"name"`
	OpenDate       *string `json:"openDate,omitempty"`
	StartDate      string  `json:"startDate"`
}

type AddShiftTradeJobRequest struct {
	AcceptableIntervals []*RequiredDateRange         `json:"acceptableIntervals,omitempty"`
	ExpirationDate      *string                      `json:"expirationDate,omitempty"`
	InitiatingShift     *InitiatingShiftRequestItem  `json:"initiatingShift"`
	ReviewNote          *string                      `json:"reviewNote,omitempty"`
	Target              *ShiftTradeTargetRequestItem `json:"target,omitempty"`
}

type AddShiftTradeRequest struct {
	AcceptableIntervals []string `json:"acceptableIntervals,omitempty"`
	Expiration          *string  `json:"expiration,omitempty"`
	InitiatingShiftId   string   `json:"initiatingShiftId"`
	ReceivingUserId     *string  `json:"receivingUserId,omitempty"`
	ScheduleId          string   `json:"scheduleId"`
}

type AddWorkPlanRotationAgentRequest struct {
	DateRange *DateRangeWithOptionalEnd `json:"dateRange"`
	Position  int                       `json:"position"`
	UserId    string                    `json:"userId"`
}

type AddWorkPlanRotationRequest struct {
	Agents    []*AddWorkPlanRotationAgentRequest `json:"agents,omitempty"`
	DateRange *DateRangeWithOptionalEnd          `json:"dateRange"`
	Name      string                             `json:"name"`
	Pattern   *WorkPlanPatternRequest            `json:"pattern"`
}

type AdherenceAdjustment struct {
	Agent          *UserReference                           `json:"agent"`
	BusinessUnit   *BusinessUnitReference                   `json:"businessUnit"`
	Expired        bool                                     `json:"expired"`
	Id             string                                   `json:"id"`
	LengthMinutes  int                                      `json:"lengthMinutes"`
	ManagementUnit *ManagementUnitReference                 `json:"managementUnit"`
	Metadata       *WfmVersionedEntityMetadata              `json:"metadata"`
	ReasonCode     *AdherenceAdjustmentsReasonCodeReference `json:"reasonCode"`
	ReviewedBy     *UserReference                           `json:"reviewedBy,omitempty"`
	ReviewedDate   *string                                  `json:"reviewedDate,omitempty"`
	ReviewerNotes  *string                                  `json:"reviewerNotes,omitempty"`
	SelfUri        *string                                  `json:"selfUri,omitempty"`
	StartDate      string                                   `json:"startDate"`
	Status         string                                   `json:"status"`
	SubmitterNotes *string                                  `json:"submitterNotes,omitempty"`
}

type AdherenceAdjustmentsListing struct {
	Entities []*AdherenceAdjustment `json:"entities,omitempty"`
}

type AdherenceAdjustmentsReasonCode struct {
	Id       string                      `json:"id"`
	Metadata *WfmVersionedEntityMetadata `json:"metadata"`
	Name     *string                     `json:"name,omitempty"`
	SelfUri  *string                     `json:"selfUri,omitempty"`
	State    string                      `json:"state"`
}

type AdherenceAdjustmentsReasonCodeReference struct {
	Id      string  `json:"id"`
	SelfUri *string `json:"selfUri,omitempty"`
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
	DownloadUrl                *string                                        `json:"downloadUrl,omitempty"`
	Error                      *ErrorBody                                     `json:"error,omitempty"`
	Id                         *string                                        `json:"id,omitempty"`
	SelfUri                    *string                                        `json:"selfUri,omitempty"`
	Status                     *string                                        `json:"status,omitempty"`
	Type                       *string                                        `json:"type,omitempty"`
}

type AdherenceExplanationJobReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
	Status  *string `json:"status,omitempty"`
	Type    *string `json:"type,omitempty"`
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
	Id             *string                  `json:"id,omitempty"`
	LengthMinutes  *int                     `json:"lengthMinutes,omitempty"`
	ManagementUnit *ManagementUnitReference `json:"managementUnit,omitempty"`
	Notes          *string                  `json:"notes,omitempty"`
	SelfUri        *string                  `json:"selfUri,omitempty"`
	StartDate      *string                  `json:"startDate,omitempty"`
	Status         *string                  `json:"status,omitempty"`
	Type           *string                  `json:"type,omitempty"`
}

type AdherenceExplanationResponse struct {
	Agent          *UserReference           `json:"agent"`
	BusinessUnit   *BusinessUnitReference   `json:"businessUnit"`
	Id             *string                  `json:"id,omitempty"`
	LengthMinutes  int                      `json:"lengthMinutes"`
	ManagementUnit *ManagementUnitReference `json:"managementUnit"`
	Notes          *string                  `json:"notes,omitempty"`
	ReviewedBy     *UserReference           `json:"reviewedBy,omitempty"`
	ReviewedDate   *string                  `json:"reviewedDate,omitempty"`
	SelfUri        *string                  `json:"selfUri,omitempty"`
	StartDate      string                   `json:"startDate"`
	Status         string                   `json:"status"`
	Type           string                   `json:"type"`
}

type AdherenceSettings struct {
	AdherenceExceptionThresholdSeconds *int                       `json:"adherenceExceptionThresholdSeconds,omitempty"`
	AdherenceTargetPercent             *int                       `json:"adherenceTargetPercent,omitempty"`
	IgnoredActivityCategories          *IgnoredActivityCategories `json:"ignoredActivityCategories,omitempty"`
	IgnoredActivityCodeIds             *IgnoredActivityCodeIds    `json:"ignoredActivityCodeIds,omitempty"`
	NonOnQueueActivitiesEquivalent     *bool                      `json:"nonOnQueueActivitiesEquivalent,omitempty"`
	SevereAlertThresholdMinutes        *int                       `json:"severeAlertThresholdMinutes,omitempty"`
	TrackOnQueueActivity               *bool                      `json:"trackOnQueueActivity,omitempty"`
}

type AdminAgentScheduleBidBiddingPreference struct {
	Agent                                *UserReference                            `json:"agent"`
	AgentScheduleBidPreferencePriorities []*AgentScheduleBiddingPreferencePriority `json:"agentScheduleBidPreferencePriorities"`
	AssignedScheduleSetId                *string                                   `json:"assignedScheduleSetId,omitempty"`
	EndDate                              *string                                   `json:"endDate,omitempty"`
	OverriddenScheduleSetId              *string                                   `json:"overriddenScheduleSetId,omitempty"`
	OverrideReason                       *string                                   `json:"overrideReason,omitempty"`
	Submitted                            bool                                      `json:"submitted"`
}

type AdminAgentScheduleBidPreferenceResponse struct {
	DownloadUrl *string                           `json:"downloadUrl,omitempty"`
	Result      *AdminAgentScheduleSetPreferences `json:"result,omitempty"`
}

type AdminAgentScheduleSetPreferences struct {
	AgentsScheduleBidPreferences []*AdminAgentScheduleBidBiddingPreference `json:"agentsScheduleBidPreferences"`
	Bid                          *ScheduleBidReference                     `json:"bid,omitempty"`
	BidGroup                     *ScheduleBidGroupReference                `json:"bidGroup,omitempty"`
	Id                           string                                    `json:"id"`
	SelfUri                      *string                                   `json:"selfUri,omitempty"`
}

type AdminAgentWorkPlanBiddingPreference struct {
	Agent              *UserReference     `json:"agent"`
	AssignedWorkPlan   *WorkPlanReference `json:"assignedWorkPlan,omitempty"`
	OverriddenWorkPlan *WorkPlanReference `json:"overriddenWorkPlan,omitempty"`
	OverrideReason     *string            `json:"overrideReason,omitempty"`
	Priorities         []int              `json:"priorities,omitempty"`
	Submitted          bool               `json:"submitted"`
}

type AdminAgentWorkPlanPreferenceResponse struct {
	AgentWorkPlanBidPreferences []*AdminAgentWorkPlanBiddingPreference `json:"agentWorkPlanBidPreferences"`
	Id                          string                                 `json:"id"`
	SelfUri                     *string                                `json:"selfUri,omitempty"`
	WorkPlans                   []*WorkPlanReference                   `json:"workPlans"`
}

type AdminBulkUpdateAlternativeShiftTradeState struct {
	Metadata *WfmVersionedEntityMetadata `json:"metadata"`
	State    string                      `json:"state"`
	TradeId  string                      `json:"tradeId"`
}

type AdminBulkUpdateAlternativeShiftTradeStateRequest struct {
	Entities         []*AdminBulkUpdateAlternativeShiftTradeState `json:"entities,omitempty"`
	ManagementUnitId string                                       `json:"managementUnitId"`
}

type AdminTimeOffRequestPatch struct {
	ActivityCodeId                    *string                     `json:"activityCodeId,omitempty"`
	DailyDurationMinutes              *int                        `json:"dailyDurationMinutes,omitempty"`
	DurationMinutes                   []int                       `json:"durationMinutes,omitempty"`
	FullDayEarliestStartOffsetMinutes *ListWrapperInteger         `json:"fullDayEarliestStartOffsetMinutes,omitempty"`
	FullDayLatestEndOffsetMinutes     *ListWrapperInteger         `json:"fullDayLatestEndOffsetMinutes,omitempty"`
	FullDayManagementUnitDates        []string                    `json:"fullDayManagementUnitDates,omitempty"`
	Metadata                          *WfmVersionedEntityMetadata `json:"metadata"`
	Notes                             *string                     `json:"notes,omitempty"`
	Paid                              *bool                       `json:"paid,omitempty"`
	PartialDayStartDateTimes          []string                    `json:"partialDayStartDateTimes,omitempty"`
	PayableMinutes                    []int                       `json:"payableMinutes,omitempty"`
	Status                            *string                     `json:"status,omitempty"`
}

type AgentAddOpportunityEnrollment struct {
	OpportunityId string `json:"opportunityId"`
}

type AgentAdherenceDayMetrics struct {
	ActualLengthSeconds        int      `json:"actualLengthSeconds"`
	AdherencePercentage        *float64 `json:"adherencePercentage,omitempty"`
	AdherenceScheduleSeconds   int      `json:"adherenceScheduleSeconds"`
	ConformanceActualSeconds   *int     `json:"conformanceActualSeconds,omitempty"`
	ConformancePercentage      *float64 `json:"conformancePercentage,omitempty"`
	ConformanceScheduleSeconds *int     `json:"conformanceScheduleSeconds,omitempty"`
	DayStartOffsetSeconds      int      `json:"dayStartOffsetSeconds"`
	ExceptionCount             int      `json:"exceptionCount"`
	ExceptionDurationSeconds   int      `json:"exceptionDurationSeconds"`
	ImpactSeconds              int      `json:"impactSeconds"`
	ScheduleLengthSeconds      int      `json:"scheduleLengthSeconds"`
}

type AgentAdherenceScheduledActivity struct {
	ActivityCodeId     string `json:"activityCodeId"`
	EndOffsetSeconds   int    `json:"endOffsetSeconds"`
	StartOffsetSeconds int    `json:"startOffsetSeconds"`
}

type AgentAssignedScheduleSetList struct {
	AgentAssignedShiftSets []*AgentAssignedShiftSet `json:"agentAssignedShiftSets"`
}

type AgentAssignedShiftSet struct {
	Agents            []*AssignedAgentDetails      `json:"agents"`
	EffectiveWorkPlan *ShiftSetEffectiveWorkPlan   `json:"effectiveWorkPlan"`
	Id                string                       `json:"id"`
	Shifts            []*ScheduleBidScheduledShift `json:"shifts"`
}

type AgentBidScheduleSetOverrideRequest struct {
	AgentId               string  `json:"agentId"`
	OverrideReason        *string `json:"overrideReason,omitempty"`
	OverrideScheduleSetId *string `json:"overrideScheduleSetId,omitempty"`
}

type AgentBidWorkPlanOverrideRequest struct {
	AgentId            string  `json:"agentId"`
	OverrideReason     *string `json:"overrideReason,omitempty"`
	OverrideWorkPlanId *string `json:"overrideWorkPlanId,omitempty"`
}

type AgentBulkAddOpportunityEnrollment struct {
	Id            *string `json:"id,omitempty"`
	OpportunityId string  `json:"opportunityId"`
}

type AgentBulkAddOpportunityEnrollmentResult struct {
	Enrollment *AgentBulkAddOpportunityEnrollment `json:"enrollment"`
	Error      *BulkOpportunitiesError            `json:"error,omitempty"`
	Status     string                             `json:"status"`
}

type AgentBulkAddOpportunityEnrollmentsRequest struct {
	Enrollments []*AgentAddOpportunityEnrollment `json:"enrollments"`
}

type AgentBulkAddOpportunityEnrollmentsResponse struct {
	ErrorCount int                                        `json:"errorCount"`
	Results    []*AgentBulkAddOpportunityEnrollmentResult `json:"results"`
}

type AgentBulkStatusUpdateOpportunityEnrollmentsRequest struct {
	EnrollmentIds []string `json:"enrollmentIds"`
	Status        string   `json:"status"`
}

type AgentBulkStatusUpdateOpportunityEnrollmentsResponse struct {
	ErrorCount int                                  `json:"errorCount"`
	Results    []*BulkOpportunitiesEnrollmentResult `json:"results"`
}

type AgentBusinessUnitOpportunities struct {
	Id            *string                        `json:"id,omitempty"`
	Opportunities []*AgentQueryOpportunityResult `json:"opportunities"`
	SelfUri       *string                        `json:"selfUri,omitempty"`
}

type AgentCountRange struct {
	Maximum int `json:"maximum"`
	Minimum int `json:"minimum"`
}

type AgentEffectiveBid struct {
	DownloadTemplate *AgentAssignedScheduleSetList `json:"downloadTemplate,omitempty"`
	DownloadUrl      string                        `json:"downloadUrl"`
	EffectiveDate    string                        `json:"effectiveDate"`
	EndDate          *string                       `json:"endDate,omitempty"`
	Id               string                        `json:"id"`
	Name             *string                       `json:"name,omitempty"`
	SelfUri          *string                       `json:"selfUri,omitempty"`
}

type AgentIntegrationAssociationRequest struct {
	AgentExternalId string `json:"agentExternalId"`
	IntegrationId   string `json:"integrationId"`
	Locked          bool   `json:"locked"`
}

type AgentIntegrationAssociationResponse struct {
	AgentExternalId string                   `json:"agentExternalId"`
	Integration     *WfmIntegrationReference `json:"integration"`
	Locked          bool                     `json:"locked"`
}

type AgentIntegrationsRequest struct {
	AssociatedIntegrations []*AgentIntegrationAssociationRequest `json:"associatedIntegrations"`
	SelectedIntegrationId  *string                               `json:"selectedIntegrationId,omitempty"`
}

type AgentIntegrationsResponse struct {
	Agent                  *UserReference                         `json:"agent"`
	AssociatedIntegrations []*AgentIntegrationAssociationResponse `json:"associatedIntegrations"`
	SelectedIntegration    *WfmIntegrationReference               `json:"selectedIntegration,omitempty"`
	UserSelected           *bool                                  `json:"userSelected,omitempty"`
}

type AgentManagementUnitReference struct {
	BusinessUnit   *BusinessUnitReference   `json:"businessUnit,omitempty"`
	ManagementUnit *ManagementUnitReference `json:"managementUnit,omitempty"`
	User           *UserReference           `json:"user,omitempty"`
}

type AgentMuQueryResponse struct {
	DownloadUrl *string                `json:"downloadUrl,omitempty"`
	Error       *ErrorBody             `json:"error,omitempty"`
	OperationId string                 `json:"operationId"`
	Result      *AgentMuScheduleResult `json:"result,omitempty"`
	Status      string                 `json:"status"`
}

type AgentMuScheduleItem struct {
	Agent                     *UserReference          `json:"agent"`
	FullDayTimeOffMarkerDates []string                `json:"fullDayTimeOffMarkerDates"`
	Shifts                    []*AgentMuScheduleShift `json:"shifts"`
}

type AgentMuScheduleQuery struct {
	EndDate   string `json:"endDate"`
	StartDate string `json:"startDate"`
}

type AgentMuScheduleResult struct {
	AgentSchedules     []*AgentMuScheduleItem   `json:"agentSchedules"`
	ReferenceStartDate string                   `json:"referenceStartDate"`
	VisibilityRange    *ScheduleVisibilityRange `json:"visibilityRange,omitempty"`
}

type AgentMuScheduleShift struct {
	Activities         []*AgentScheduleShiftActivity `json:"activities"`
	LengthMinutes      int                           `json:"lengthMinutes"`
	StartOffsetMinutes int                           `json:"startOffsetMinutes"`
}

type AgentOpportunityEnrollmentResult struct {
	DenialCode                         *string                                        `json:"denialCode,omitempty"`
	Id                                 *string                                        `json:"id,omitempty"`
	Metadata                           *WfmVersionedEntityMetadata                    `json:"metadata"`
	ReviewNote                         *string                                        `json:"reviewNote,omitempty"`
	Schedule                           *BuScheduleReference                           `json:"schedule,omitempty"`
	ScheduleChangeConstraintEvaluation *OpportunityScheduleChangeConstraintEvaluation `json:"scheduleChangeConstraintEvaluation,omitempty"`
	ShiftActivityRuleEvaluation        *OpportunityShiftActivityRuleEvaluation        `json:"shiftActivityRuleEvaluation,omitempty"`
	Status                             string                                         `json:"status"`
	SystemMessageCode                  *string                                        `json:"systemMessageCode,omitempty"`
}

type AgentPossibleWorkShiftsRequest struct {
	WeekCount     int    `json:"weekCount"`
	WeekStartDate string `json:"weekStartDate"`
}

type AgentPossibleWorkShiftsResponse struct {
	Pattern                        []int                        `json:"pattern,omitempty"`
	SchedulerIntervalLengthMinutes *int                         `json:"schedulerIntervalLengthMinutes,omitempty"`
	TimeZone                       *string                      `json:"timeZone,omitempty"`
	WeekStartDate                  *string                      `json:"weekStartDate,omitempty"`
	WeeklyPossibleWorkShifts       []*PossibleWorkShiftsForWeek `json:"weeklyPossibleWorkShifts,omitempty"`
}

type AgentQueryAdherenceAdjustmentsRequest struct {
	EndDate       string   `json:"endDate"`
	ReasonCodeIds []string `json:"reasonCodeIds,omitempty"`
	StartDate     string   `json:"startDate"`
	Statuses      []string `json:"statuses,omitempty"`
	SubmitterIds  []string `json:"submitterIds,omitempty"`
}

type AgentQueryAdherenceExplanationsRequest struct {
	EndDate   string `json:"endDate"`
	StartDate string `json:"startDate"`
}

type AgentQueryAdherenceExplanationsResponse struct {
	DownloadUrl *string                                        `json:"downloadUrl,omitempty"`
	Job         *AdherenceExplanationJobReference              `json:"job,omitempty"`
	Result      *AdherenceExplanationListingAgentQueryResponse `json:"result,omitempty"`
}

type AgentQueryOpportunities struct {
	BusinessUnits []*AgentBusinessUnitOpportunities `json:"businessUnits"`
	NextStartDate *string                           `json:"nextStartDate,omitempty"`
}

type AgentQueryOpportunitiesResponse struct {
	DownloadUrl *string                  `json:"downloadUrl,omitempty"`
	Result      *AgentQueryOpportunities `json:"result,omitempty"`
}

type AgentQueryOpportunityResult struct {
	ActivityCodeId   string                                         `json:"activityCodeId"`
	Capacity         int                                            `json:"capacity"`
	DeadlineDate     string                                         `json:"deadlineDate"`
	Description      *string                                        `json:"description,omitempty"`
	EndDate          string                                         `json:"endDate"`
	Enrollment       *AgentOpportunityEnrollmentResult              `json:"enrollment,omitempty"`
	EnrollmentCounts *PendingAndApprovedOpportunityEnrollmentCounts `json:"enrollmentCounts"`
	Id               *string                                        `json:"id,omitempty"`
	Metadata         *WfmVersionedEntityMetadata                    `json:"metadata"`
	Name             string                                         `json:"name"`
	StartDate        string                                         `json:"startDate"`
	Status           string                                         `json:"status"`
}

type AgentQueueTimeRequest struct {
	AgentId                         string   `json:"agentId"`
	OnQueueActivityCodeIds          []string `json:"onQueueActivityCodeIds,omitempty"`
	OnQueueLengthMinutesPerInterval []int    `json:"onQueueLengthMinutesPerInterval"`
	StartOffsetMinutes              []int    `json:"startOffsetMinutes"`
}

type AgentScheduleBid struct {
	BidType            string  `json:"bidType"`
	BidWindowEndDate   string  `json:"bidWindowEndDate"`
	BidWindowStartDate string  `json:"bidWindowStartDate"`
	EffectiveDate      string  `json:"effectiveDate"`
	Id                 string  `json:"id"`
	Name               *string `json:"name,omitempty"`
	SelfUri            *string `json:"selfUri,omitempty"`
	Status             string  `json:"status"`
}

type AgentScheduleBidScheduleSetResponse struct {
	DownloadTemplate *BidGroupScheduleSet `json:"downloadTemplate,omitempty"`
	DownloadUrl      string               `json:"downloadUrl"`
}

type AgentScheduleBiddingPreferencePriority struct {
	Priority      *int   `json:"priority,omitempty"`
	ScheduleSetId string `json:"scheduleSetId"`
}

type AgentScheduleBiddingPreferenceResponse struct {
	AgentScheduleBidPreferences []*AgentScheduleBiddingPreferencePriority `json:"agentScheduleBidPreferences"`
	AssignedScheduleSetId       *string                                   `json:"assignedScheduleSetId,omitempty"`
	Id                          *string                                   `json:"id,omitempty"`
	OverriddenScheduleSetId     *string                                   `json:"overriddenScheduleSetId,omitempty"`
	OverrideReason              *string                                   `json:"overrideReason,omitempty"`
	SelfUri                     *string                                   `json:"selfUri,omitempty"`
	Submitted                   bool                                      `json:"submitted"`
}

type AgentScheduleBids struct {
	AgentScheduleBids []*AgentScheduleBid    `json:"agentScheduleBids"`
	BusinessUnit      *BusinessUnitReference `json:"businessUnit"`
	Id                *string                `json:"id,omitempty"`
	SelfUri           *string                `json:"selfUri,omitempty"`
}

type AgentScheduleShiftActivity struct {
	ActivityCategory   string `json:"activityCategory"`
	LengthMinutes      int    `json:"lengthMinutes"`
	StartOffsetMinutes int    `json:"startOffsetMinutes"`
}

type AgentScheduleUnavailableTime struct {
	Notes    *string      `json:"notes,omitempty"`
	TimeSpan *WfmTimeSpan `json:"timeSpan"`
}

type AgentTimeOffRequestPatch struct {
	FullDayEarliestStartOffsetMinutes *ListWrapperInteger `json:"fullDayEarliestStartOffsetMinutes,omitempty"`
	FullDayLatestEndOffsetMinutes     *ListWrapperInteger `json:"fullDayLatestEndOffsetMinutes,omitempty"`
	MarkedAsRead                      *bool               `json:"markedAsRead,omitempty"`
	Notes                             *string             `json:"notes,omitempty"`
	Status                            *string             `json:"status,omitempty"`
}

type AgentUpdateAlternativeShiftTradeRequest struct {
	Metadata   *WfmVersionedEntityMetadata `json:"metadata"`
	ReviewNote *string                     `json:"reviewNote,omitempty"`
	State      *string                     `json:"state,omitempty"`
}

type AgentWorkPlan struct {
	ConstrainWeeklyPaidTime  bool                  `json:"constrainWeeklyPaidTime"`
	FlexibleWeeklyPaidTime   bool                  `json:"flexibleWeeklyPaidTime"`
	Id                       string                `json:"id"`
	Name                     *string               `json:"name,omitempty"`
	OptionalDays             *SetWrapperDayOfWeek  `json:"optionalDays,omitempty"`
	SelfUri                  *string               `json:"selfUri,omitempty"`
	Shifts                   []*AgentWorkPlanShift `json:"shifts"`
	WeeklyExactPaidMinutes   int                   `json:"weeklyExactPaidMinutes"`
	WeeklyMaximumPaidMinutes int                   `json:"weeklyMaximumPaidMinutes"`
	WeeklyMinimumPaidMinutes int                   `json:"weeklyMinimumPaidMinutes"`
}

type AgentWorkPlanActivity struct {
	CountsAsPaidTime bool `json:"countsAsPaidTime"`
	LengthMinutes    int  `json:"lengthMinutes"`
}

type AgentWorkPlanBid struct {
	BidType                       *string  `json:"bidType,omitempty"`
	BidWindowEndDate              string   `json:"bidWindowEndDate"`
	BidWindowStartDate            string   `json:"bidWindowStartDate"`
	EffectiveDate                 string   `json:"effectiveDate"`
	Id                            string   `json:"id"`
	Name                          *string  `json:"name,omitempty"`
	SelfUri                       *string  `json:"selfUri,omitempty"`
	Status                        string   `json:"status"`
	WorkPlanFieldsVisibleToAgents []string `json:"workPlanFieldsVisibleToAgents"`
}

type AgentWorkPlanBiddingPreference struct {
	Priority *int               `json:"priority,omitempty"`
	WorkPlan *WorkPlanReference `json:"workPlan"`
}

type AgentWorkPlanBiddingPreferenceRequest struct {
	Priority   *int   `json:"priority,omitempty"`
	WorkPlanId string `json:"workPlanId"`
}

type AgentWorkPlanBiddingPreferenceResponse struct {
	AgentWorkPlanBidPreferences []*AgentWorkPlanBiddingPreference `json:"agentWorkPlanBidPreferences"`
	AssignedWorkPlan            *WorkPlanReference                `json:"assignedWorkPlan,omitempty"`
	Id                          *string                           `json:"id,omitempty"`
	OverriddenWorkPlan          *WorkPlanReference                `json:"overriddenWorkPlan,omitempty"`
	OverrideReason              *string                           `json:"overrideReason,omitempty"`
	SelfUri                     *string                           `json:"selfUri,omitempty"`
	Submitted                   bool                              `json:"submitted"`
}

type AgentWorkPlanBids struct {
	AgentWorkPlanBids []*AgentWorkPlanBid    `json:"agentWorkPlanBids"`
	BusinessUnit      *BusinessUnitReference `json:"businessUnit,omitempty"`
	Id                *string                `json:"id,omitempty"`
	SelfUri           *string                `json:"selfUri,omitempty"`
}

type AgentWorkPlanListResponse struct {
	Entities       []*AgentWorkPlan         `json:"entities,omitempty"`
	ManagementUnit *ManagementUnitReference `json:"managementUnit"`
}

type AgentWorkPlanShift struct {
	Activities                           []*AgentWorkPlanActivity `json:"activities"`
	ConstrainLatestStopTime              bool                     `json:"constrainLatestStopTime"`
	Days                                 *SetWrapperDayOfWeek     `json:"days"`
	EarliestStartTimeMinutesFromMidnight int                      `json:"earliestStartTimeMinutesFromMidnight"`
	EarliestStopTimeMinutesFromMidnight  int                      `json:"earliestStopTimeMinutesFromMidnight"`
	ExactPaidTimeMinutes                 int                      `json:"exactPaidTimeMinutes"`
	ExactStartTimeMinutesFromMidnight    int                      `json:"exactStartTimeMinutesFromMidnight"`
	FlexiblePaidTime                     bool                     `json:"flexiblePaidTime"`
	FlexibleStartTime                    bool                     `json:"flexibleStartTime"`
	LatestStartTimeMinutesFromMidnight   int                      `json:"latestStartTimeMinutesFromMidnight"`
	LatestStopTimeMinutesFromMidnight    int                      `json:"latestStopTimeMinutesFromMidnight"`
	MaximumPaidTimeMinutes               int                      `json:"maximumPaidTimeMinutes"`
	MinimumPaidTimeMinutes               int                      `json:"minimumPaidTimeMinutes"`
}

type AgentWorkPlans struct {
	User                      *UserReference `json:"user"`
	WorkPlanLookupKeysPerWeek []int          `json:"workPlanLookupKeysPerWeek"`
}

type AgentsBidAssignedScheduleSetOverrideRequest struct {
	AgentScheduleSetOverrides []*AgentBidScheduleSetOverrideRequest `json:"agentScheduleSetOverrides"`
}

type AgentsBidAssignedWorkPlanOverrideRequest struct {
	AgentWorkPlanOverrides []*AgentBidWorkPlanOverrideRequest `json:"agentWorkPlanOverrides"`
}

type AgentsEffectiveScheduleSetResponse struct {
	EffectiveBids []*AgentEffectiveBid `json:"effectiveBids"`
}

type AgentsIntegrationsListing struct {
	Entities []*AgentIntegrationsResponse `json:"entities,omitempty"`
}

type AgentsWorkPlansResponse struct {
	DownloadUrl *string                  `json:"downloadUrl,omitempty"`
	Result      *MuAgentsWorkPlansResult `json:"result,omitempty"`
}

type AggregatedExportJobRequest struct {
	DateEnd          *string  `json:"dateEnd,omitempty"`
	DateStart        *string  `json:"dateStart,omitempty"`
	Delimiter        *string  `json:"delimiter,omitempty"`
	Granularity      *string  `json:"granularity,omitempty"`
	PlanningGroupIds []string `json:"planningGroupIds,omitempty"`
	TimeZone         *string  `json:"timeZone,omitempty"`
}

type AggregatedExportSnapshotJobRequest struct {
	DateEnd          *string  `json:"dateEnd,omitempty"`
	DateStart        *string  `json:"dateStart,omitempty"`
	Delimiter        *string  `json:"delimiter,omitempty"`
	Granularity      *string  `json:"granularity,omitempty"`
	PlanningGroupIds []string `json:"planningGroupIds,omitempty"`
	SnapshotId       string   `json:"snapshotId"`
	TimeZone         *string  `json:"timeZone,omitempty"`
}

type AggregatedHistoricalExportJobResponse struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type AggregatedHistoricalExportJobStatus struct {
	DownloadUrl *string                `json:"downloadUrl,omitempty"`
	Error       *CsvExportErrorDetails `json:"error,omitempty"`
	Id          string                 `json:"id"`
	SelfUri     *string                `json:"selfUri,omitempty"`
	Status      string                 `json:"status"`
}

type AggregatedSessionExportJobResponse struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type AggregatedSessionExportJobStatus struct {
	DownloadUrl *string                `json:"downloadUrl,omitempty"`
	Error       *CsvExportErrorDetails `json:"error,omitempty"`
	Id          string                 `json:"id"`
	SelfUri     *string                `json:"selfUri,omitempty"`
	Status      string                 `json:"status"`
}

type AggregatedSnapshotExportJobResponse struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type AggregatedSnapshotExportJobStatus struct {
	DownloadUrl *string                `json:"downloadUrl,omitempty"`
	Error       *CsvExportErrorDetails `json:"error,omitempty"`
	Id          string                 `json:"id"`
	SelfUri     *string                `json:"selfUri,omitempty"`
	Status      string                 `json:"status"`
}

type AlternativeShiftAgentScheduledShift struct {
	Activities    []*BuAgentScheduleActivity `json:"activities"`
	DayIndex      int                        `json:"dayIndex"`
	LengthMinutes int                        `json:"lengthMinutes"`
	ReferenceKey  string                     `json:"referenceKey"`
	StartDate     string                     `json:"startDate"`
}

type AlternativeShiftAsyncResponse struct {
	Job *AlternativeShiftJobReference `json:"job"`
}

type AlternativeShiftBuSettingsResponse struct {
	EnabledGranularities       []string                    `json:"enabledGranularities"`
	Metadata                   *WfmVersionedEntityMetadata `json:"metadata"`
	MinMinutesBeforeStartTime  int                         `json:"minMinutesBeforeStartTime"`
	RetainedActivityCategories []string                    `json:"retainedActivityCategories"`
}

type AlternativeShiftBulkUpdateTradesResponseTemplate struct {
	Entities []*AlternativeShiftTradeBulkUpdateTemplateItem `json:"entities,omitempty"`
}

type AlternativeShiftJobReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
	Status  string  `json:"status"`
	Type    string  `json:"type"`
}

type AlternativeShiftJobResponse struct {
	BulkUpdateTradesResults *AlternativeShiftBulkUpdateTradesResponseTemplate `json:"bulkUpdateTradesResults,omitempty"`
	DownloadUrl             *string                                           `json:"downloadUrl,omitempty"`
	Error                   *ErrorBody                                        `json:"error,omitempty"`
	Id                      *string                                           `json:"id,omitempty"`
	SelfUri                 *string                                           `json:"selfUri,omitempty"`
	Status                  string                                            `json:"status"`
	Type                    string                                            `json:"type"`
	ViewOffersResults       *AlternativeShiftOffersViewResponseTemplate       `json:"viewOffersResults,omitempty"`
	ViewTradesResults       *AlternativeShiftTradesViewResponseTemplate       `json:"viewTradesResults,omitempty"`
}

type AlternativeShiftNotification struct {
	Granularity         string         `json:"granularity"`
	Id                  *string        `json:"id,omitempty"`
	InitiatingShiftDate string         `json:"initiatingShiftDate"`
	InitiatingUser      *UserReference `json:"initiatingUser"`
	NewState            *string        `json:"newState,omitempty"`
	ReceivingShiftDate  *string        `json:"receivingShiftDate,omitempty"`
	ReceivingUser       *UserReference `json:"receivingUser,omitempty"`
	SelfUri             *string        `json:"selfUri,omitempty"`
	WeekDate            string         `json:"weekDate"`
}

type AlternativeShiftOffersRequest struct {
	QueryWeekDate string                          `json:"queryWeekDate"`
	Schedule      *AlternativeShiftScheduleLookup `json:"schedule"`
}

type AlternativeShiftOffersViewResponseTemplate struct {
	AgentId          string                                 `json:"agentId"`
	AlternativeDays  []*AlternativeShiftAgentScheduledShift `json:"alternativeDays"`
	BusinessUnitId   string                                 `json:"businessUnitId"`
	JobId            string                                 `json:"jobId"`
	ManagementUnitId string                                 `json:"managementUnitId"`
	OfferWeekDate    string                                 `json:"offerWeekDate"`
	Schedule         *AlternativeShiftScheduleLookup        `json:"schedule"`
	Shifts           []*AlternativeShiftAgentScheduledShift `json:"shifts"`
}

type AlternativeShiftScheduleLookup struct {
	Id       string `json:"id"`
	WeekDate string `json:"weekDate"`
}

type AlternativeShiftSearchOffersRequest struct {
	AcceptableIntervals []string                        `json:"acceptableIntervals,omitempty"`
	InitiatingShift     *InitiatingAlternativeShift     `json:"initiatingShift"`
	QueryWeekDate       string                          `json:"queryWeekDate"`
	Schedule            *AlternativeShiftScheduleLookup `json:"schedule"`
}

type AlternativeShiftTradeBulkUpdateTemplateItem struct {
	AdminDateReviewed *string                     `json:"adminDateReviewed,omitempty"`
	AdminReviewedBy   *UserReference              `json:"adminReviewedBy,omitempty"`
	FailureReason     *string                     `json:"failureReason,omitempty"`
	Metadata          *WfmVersionedEntityMetadata `json:"metadata"`
	State             string                      `json:"state"`
	TradeId           string                      `json:"tradeId"`
}

type AlternativeShiftTradeListing struct {
	Entities []*AlternativeShiftTradeResponse `json:"entities,omitempty"`
}

type AlternativeShiftTradeResponse struct {
	AdminDateReviewed  *string                                `json:"adminDateReviewed,omitempty"`
	AdminReviewedBy    *UserReference                         `json:"adminReviewedBy,omitempty"`
	ExistingShifts     []*AlternativeShiftAgentScheduledShift `json:"existingShifts"`
	ExpirationDate     *string                                `json:"expirationDate,omitempty"`
	Id                 *string                                `json:"id,omitempty"`
	ManagementUnit     *ManagementUnitReference               `json:"managementUnit"`
	Metadata           *WfmVersionedEntityMetadata            `json:"metadata"`
	OfferedShifts      []*AlternativeShiftAgentScheduledShift `json:"offeredShifts"`
	ProcessingStatus   *string                                `json:"processingStatus,omitempty"`
	ReviewNote         *string                                `json:"reviewNote,omitempty"`
	Schedule           *AlternativeShiftScheduleLookup        `json:"schedule"`
	SelfUri            *string                                `json:"selfUri,omitempty"`
	ShiftOfferJobId    string                                 `json:"shiftOfferJobId"`
	State              string                                 `json:"state"`
	SystemDateReviewed *string                                `json:"systemDateReviewed,omitempty"`
	User               *UserReference                         `json:"user"`
	Violations         []string                               `json:"violations"`
	WeekDate           *string                                `json:"weekDate,omitempty"`
}

type AlternativeShiftTradesViewResponseTemplate struct {
	Entities []*AlternativeShiftTradeResponse `json:"entities,omitempty"`
}

type AssignedAgentDetails struct {
	EndDate *string `json:"endDate,omitempty"`
	Id      string  `json:"id"`
}

type AsyncForecastOperationResult struct {
	OperationId *string              `json:"operationId,omitempty"`
	Progress    *int                 `json:"progress,omitempty"`
	Result      *BuShortTermForecast `json:"result,omitempty"`
	Status      *string              `json:"status,omitempty"`
}

type AsyncIntradayResponse struct {
	OperationId *string             `json:"operationId,omitempty"`
	Result      *BuIntradayResponse `json:"result,omitempty"`
	Status      *string             `json:"status,omitempty"`
}

type AvailabilityRange struct {
	EarliestStartMinutesFromMidnight int `json:"earliestStartMinutesFromMidnight"`
	LatestEndMinutesFromMidnight     int `json:"latestEndMinutesFromMidnight"`
}

type AvailableTimeOffRange struct {
	AvailableMinutesPerInterval   []int                  `json:"availableMinutesPerInterval,omitempty"`
	Granularity                   *string                `json:"granularity,omitempty"`
	StartDate                     *string                `json:"startDate,omitempty"`
	TimeOffLimit                  *TimeOffLimitReference `json:"timeOffLimit,omitempty"`
	WaitlistEnabled               *bool                  `json:"waitlistEnabled,omitempty"`
	WaitlistedRequestsPerInterval []int                  `json:"waitlistedRequestsPerInterval,omitempty"`
}

type AvailableTimeOffRequest struct {
	ActivityCodeId         string            `json:"activityCodeId"`
	DateRanges             []*LocalDateRange `json:"dateRanges,omitempty"`
	SupportedGranularities []string          `json:"supportedGranularities,omitempty"`
}

type AvailableTimeOffResponse struct {
	Values []*AvailableTimeOffRange `json:"values,omitempty"`
}

type BidGroupScheduleSet struct {
	ShiftSets []*ShiftSet `json:"shiftSets"`
}

type BidGroupWorkPlanRequest struct {
	AgentCountRange     *AgentCountRange `json:"agentCountRange,omitempty"`
	OverrideAgentCount  *int             `json:"overrideAgentCount,omitempty"`
	SuggestedAgentCount *int             `json:"suggestedAgentCount,omitempty"`
	WorkPlanId          string           `json:"workPlanId"`
}

type BidGroupWorkPlanResponse struct {
	AgentCountRange     *AgentCountRange         `json:"agentCountRange,omitempty"`
	Id                  *string                  `json:"id,omitempty"`
	ManagementUnit      *ManagementUnitReference `json:"managementUnit,omitempty"`
	OverrideAgentCount  *int                     `json:"overrideAgentCount,omitempty"`
	SelfUri             *string                  `json:"selfUri,omitempty"`
	SuggestedAgentCount *int                     `json:"suggestedAgentCount,omitempty"`
}

type BidGroupWorkPlanRotationRequest struct {
	AgentCount         int    `json:"agentCount"`
	WorkPlanRotationId string `json:"workPlanRotationId"`
}

type BidGroupWorkPlanRotationResponse struct {
	AgentCount     int                      `json:"agentCount"`
	Id             string                   `json:"id"`
	ManagementUnit *ManagementUnitReference `json:"managementUnit"`
	SelfUri        *string                  `json:"selfUri,omitempty"`
}

type BuAbandonRate struct {
	Include bool `json:"include"`
	Percent *int `json:"percent,omitempty"`
}

type BuActivitySettingsRequest struct {
	DefaultActivityCodeId *string `json:"defaultActivityCodeId,omitempty"`
}

type BuActivitySettingsResponse struct {
	DefaultActivityCode *ActivityCodeReference `json:"defaultActivityCode,omitempty"`
}

type BuAdherenceAdjustmentsQueryJob struct {
	DownloadUrl *string                      `json:"downloadUrl,omitempty"`
	Error       *ErrorBody                   `json:"error,omitempty"`
	Id          string                       `json:"id"`
	Result      *AdherenceAdjustmentsListing `json:"result,omitempty"`
	SelfUri     *string                      `json:"selfUri,omitempty"`
	Status      *string                      `json:"status,omitempty"`
}

type BuAdherenceAdjustmentsQueryJobsReference struct {
	CreatedDate string  `json:"createdDate"`
	Id          string  `json:"id"`
	SelfUri     *string `json:"selfUri,omitempty"`
	Status      string  `json:"status"`
}

type BuAdherenceAdjustmentsQueryJobsReferenceListing struct {
	Entities []*BuAdherenceAdjustmentsQueryJobsReference `json:"entities,omitempty"`
}

type BuAdherenceAdjustmentsSettings struct {
	Metadata                      *WfmVersionedEntityMetadata `json:"metadata"`
	SubmissionRangeConstraintDays int                         `json:"submissionRangeConstraintDays"`
}

type BuAgentScheduleActivity struct {
	ActivityCodeId            string  `json:"activityCodeId"`
	Description               string  `json:"description"`
	ExternalActivityId        *string `json:"externalActivityId,omitempty"`
	ExternalActivityType      *string `json:"externalActivityType,omitempty"`
	LengthMinutes             int     `json:"lengthMinutes"`
	Paid                      *bool   `json:"paid,omitempty"`
	PayableMinutes            *int    `json:"payableMinutes,omitempty"`
	StartDate                 string  `json:"startDate"`
	TimeOffRequestId          *string `json:"timeOffRequestId,omitempty"`
	TimeOffRequestSyncVersion *int    `json:"timeOffRequestSyncVersion,omitempty"`
}

type BuAgentScheduleHistoryChange struct {
	Deletes               *BuAgentScheduleHistoryDeletedChange  `json:"deletes,omitempty"`
	FullDayTimeOffMarkers []*BuFullDayTimeOffMarker             `json:"fullDayTimeOffMarkers,omitempty"`
	Metadata              *BuAgentScheduleHistoryChangeMetadata `json:"metadata,omitempty"`
	Shifts                []*BuAgentScheduleShift               `json:"shifts,omitempty"`
}

type BuAgentScheduleHistoryChangeMetadata struct {
	DateModified *string        `json:"dateModified,omitempty"`
	ModifiedBy   *UserReference `json:"modifiedBy,omitempty"`
}

type BuAgentScheduleHistoryDeletedChange struct {
	AgentSchedule             *bool    `json:"agentSchedule,omitempty"`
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
	Id        *string `json:"id,omitempty"`
	SelfUri   *string `json:"selfUri,omitempty"`
	WeekCount *int    `json:"weekCount,omitempty"`
	WeekDate  *string `json:"weekDate,omitempty"`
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
	Id              *string                    `json:"id,omitempty"`
	LengthMinutes   *int                       `json:"lengthMinutes,omitempty"`
	ManuallyEdited  *bool                      `json:"manuallyEdited,omitempty"`
	Schedule        *BuScheduleReference       `json:"schedule,omitempty"`
	StartDate       *string                    `json:"startDate,omitempty"`
	WorkPlanId      *string                    `json:"workPlanId,omitempty"`
	WorkPlanShiftId *string                    `json:"workPlanShiftId,omitempty"`
}

type BuAgentScheduleShiftRequest struct {
	Activities      []*BuAgentScheduleActivity `json:"activities,omitempty"`
	Id              *string                    `json:"id,omitempty"`
	LengthMinutes   *int                       `json:"lengthMinutes,omitempty"`
	ManuallyEdited  *bool                      `json:"manuallyEdited,omitempty"`
	Schedule        *BuScheduleReference       `json:"schedule,omitempty"`
	StartDate       *string                    `json:"startDate,omitempty"`
	WorkPlanId      *ValueWrapperString        `json:"workPlanId,omitempty"`
	WorkPlanShiftId *ValueWrapperString        `json:"workPlanShiftId,omitempty"`
}

type BuAgentScheduleUpdate struct {
	ShiftStartDates []string `json:"shiftStartDates,omitempty"`
	Type            *string  `json:"type,omitempty"`
}

type BuAgentSchedulesQueryResponse struct {
	AgentSchedules       []*BuAgentScheduleQueryResponse `json:"agentSchedules,omitempty"`
	BusinessUnitTimeZone *string                         `json:"businessUnitTimeZone,omitempty"`
}

type BuAgentSchedulesSearchResponseBuAgentScheduleSearchResponse struct {
	AgentSchedules       []*BuAgentScheduleSearchResponse             `json:"agentSchedules,omitempty"`
	BusinessUnitTimeZone *string                                      `json:"businessUnitTimeZone,omitempty"`
	PublishedSchedules   []*BuAgentSchedulePublishedScheduleReference `json:"publishedSchedules,omitempty"`
}

type BuAlternativeShiftJobResponse struct {
	BulkUpdateTradesResults *AlternativeShiftBulkUpdateTradesResponseTemplate `json:"bulkUpdateTradesResults,omitempty"`
	DownloadUrl             *string                                           `json:"downloadUrl,omitempty"`
	Error                   *ErrorBody                                        `json:"error,omitempty"`
	Id                      string                                            `json:"id"`
	SelfUri                 *string                                           `json:"selfUri,omitempty"`
	Status                  string                                            `json:"status"`
	Type                    string                                            `json:"type"`
	ViewOffersResults       *AlternativeShiftOffersViewResponseTemplate       `json:"viewOffersResults,omitempty"`
	ViewTradesResults       *AlternativeShiftTradesViewResponseTemplate       `json:"viewTradesResults,omitempty"`
}

type BuAsyncAgentSchedulesQueryResponse struct {
	DownloadUrl *string                        `json:"downloadUrl,omitempty"`
	OperationId *string                        `json:"operationId,omitempty"`
	Progress    *int                           `json:"progress,omitempty"`
	Result      *BuAgentSchedulesQueryResponse `json:"result,omitempty"`
	Status      *string                        `json:"status,omitempty"`
}

type BuAsyncAgentSchedulesSearchResponse struct {
	DownloadUrl *string                                                      `json:"downloadUrl,omitempty"`
	OperationId *string                                                      `json:"operationId,omitempty"`
	Progress    *int                                                         `json:"progress,omitempty"`
	Result      *BuAgentSchedulesSearchResponseBuAgentScheduleSearchResponse `json:"result,omitempty"`
	Status      *string                                                      `json:"status,omitempty"`
}

type BuAsyncScheduleResponse struct {
	OperationId *string             `json:"operationId,omitempty"`
	Result      *BuScheduleMetadata `json:"result,omitempty"`
	Status      *string             `json:"status,omitempty"`
}

type BuAsyncScheduleRunResponse struct {
	OperationId *string        `json:"operationId,omitempty"`
	Result      *BuScheduleRun `json:"result,omitempty"`
	Status      *string        `json:"status,omitempty"`
}

type BuAverageSpeedOfAnswer struct {
	Include bool `json:"include"`
	Seconds *int `json:"seconds,omitempty"`
}

type BuConvertTimeOffGranularityLimitJobListing struct {
	Entities []*BuConvertTimeOffLimitGranularityJobResponse `json:"entities,omitempty"`
}

type BuConvertTimeOffLimitGranularityJobProgress struct {
	DateEarliestComplete *string `json:"dateEarliestComplete,omitempty"`
	DateLatestComplete   *string `json:"dateLatestComplete,omitempty"`
	NumberOfDaysComplete *int    `json:"numberOfDaysComplete,omitempty"`
	PercentageComplete   *int    `json:"percentageComplete,omitempty"`
}

type BuConvertTimeOffLimitGranularityJobRequest struct {
	FullDayTimeOffStartTime *string `json:"fullDayTimeOffStartTime,omitempty"`
	Granularity             string  `json:"granularity"`
}

type BuConvertTimeOffLimitGranularityJobResponse struct {
	Error        *ErrorBody                                   `json:"error,omitempty"`
	Id           string                                       `json:"id"`
	Progress     *BuConvertTimeOffLimitGranularityJobProgress `json:"progress,omitempty"`
	SelfUri      *string                                      `json:"selfUri,omitempty"`
	Status       string                                       `json:"status"`
	TimeOffLimit *BuTimeOffLimitReference                     `json:"timeOffLimit"`
}

type BuCopyScheduleRequest struct {
	Description     string `json:"description"`
	IncludeForecast *bool  `json:"includeForecast,omitempty"`
	WeekDate        string `json:"weekDate"`
}

type BuCreateBlankScheduleRequest struct {
	Description       string                        `json:"description"`
	ShortTermForecast *BuShortTermForecastReference `json:"shortTermForecast,omitempty"`
	WeekCount         int                           `json:"weekCount"`
}

type BuCreateTimeOffLimitRequest struct {
	FullDayTimeOffStartTime *string `json:"fullDayTimeOffStartTime,omitempty"`
	Granularity             *string `json:"granularity,omitempty"`
	ManagementUnitId        *string `json:"managementUnitId,omitempty"`
	StaffingGroupId         *string `json:"staffingGroupId,omitempty"`
}

type BuCreateTimeOffPlanRequest struct {
	ActivityCodeIds                     []string                                    `json:"activityCodeIds,omitempty"`
	AutoApprovalRule                    *string                                     `json:"autoApprovalRule,omitempty"`
	AutoPublishApprovedTimeOffRequests  *bool                                       `json:"autoPublishApprovedTimeOffRequests,omitempty"`
	BusinessUnitAssociation             *CreateTimeOffPlanBusinessUnitAssociation   `json:"businessUnitAssociation,omitempty"`
	CountAgainstTimeOffLimits           *bool                                       `json:"countAgainstTimeOffLimits,omitempty"`
	DaysBeforeStartToExpireFromWaitlist *int                                        `json:"daysBeforeStartToExpireFromWaitlist,omitempty"`
	Enabled                             *bool                                       `json:"enabled,omitempty"`
	HrisTimeOffType                     *HrisTimeOffType                            `json:"hrisTimeOffType,omitempty"`
	ManagementUnitAssociation           *CreateTimeOffPlanManagementUnitAssociation `json:"managementUnitAssociation,omitempty"`
	Name                                string                                      `json:"name"`
	OverrideDates                       []*OverrideDate                             `json:"overrideDates,omitempty"`
	RestrictedActivityCodeIds           []string                                    `json:"restrictedActivityCodeIds,omitempty"`
}

type BuCurrentAgentScheduleSearchResponse struct {
	AgentSchedules       []*BuScheduleSearchAgentScheduleResponse     `json:"agentSchedules,omitempty"`
	BusinessUnitTimeZone *string                                      `json:"businessUnitTimeZone,omitempty"`
	EndDate              *string                                      `json:"endDate,omitempty"`
	PublishedSchedules   []*BuAgentSchedulePublishedScheduleReference `json:"publishedSchedules,omitempty"`
	StartDate            *string                                      `json:"startDate,omitempty"`
	Updates              []*BuAgentScheduleUpdate                     `json:"updates,omitempty"`
	VisibilityRange      *ScheduleVisibilityRange                     `json:"visibilityRange,omitempty"`
}

type BuForecastGenerationPlanningGroupResult struct {
	MetricResults   []*BuForecastTimeSeriesResult `json:"metricResults,omitempty"`
	PlanningGroupId *string                       `json:"planningGroupId,omitempty"`
}

type BuForecastGenerationResult struct {
	PlanningGroupResults []*BuForecastGenerationPlanningGroupResult `json:"planningGroupResults,omitempty"`
}

type BuForecastModificationResponse struct {
	DisplayGranularity   string                                        `json:"displayGranularity"`
	Enabled              bool                                          `json:"enabled"`
	EndIntervalIndex     *int                                          `json:"endIntervalIndex,omitempty"`
	Granularity          string                                        `json:"granularity"`
	LegacyMetric         *string                                       `json:"legacyMetric,omitempty"`
	Metric               string                                        `json:"metric"`
	PlanningGroupIds     []string                                      `json:"planningGroupIds"`
	SecondaryGranularity *string                                       `json:"secondaryGranularity,omitempty"`
	SecondaryValues      []*WfmForecastModificationIntervalOffsetValue `json:"secondaryValues,omitempty"`
	StartIntervalIndex   *int                                          `json:"startIntervalIndex,omitempty"`
	Type                 string                                        `json:"type"`
	Value                *float64                                      `json:"value,omitempty"`
	Values               []*WfmForecastModificationIntervalOffsetValue `json:"values"`
}

type BuForecastResult struct {
	PlanningGroups     []*ForecastPlanningGroupData `json:"planningGroups,omitempty"`
	ReferenceStartDate *string                      `json:"referenceStartDate,omitempty"`
	WeekCount          *int                         `json:"weekCount,omitempty"`
	WeekNumber         *int                         `json:"weekNumber,omitempty"`
}

type BuForecastResultResponse struct {
	DownloadUrl *string           `json:"downloadUrl,omitempty"`
	Result      *BuForecastResult `json:"result,omitempty"`
}

type BuForecastStaffingRequirementsResult struct {
	DownloadUrl                       string                                   `json:"downloadUrl"`
	DownloadUrlExpirationDate         string                                   `json:"downloadUrlExpirationDate"`
	PlanningGroupStaffingRequirements []*StaffingRequirementsPlanningGroupData `json:"planningGroupStaffingRequirements,omitempty"`
	WeekNumber                        int                                      `json:"weekNumber"`
}

type BuForecastStaffingRequirementsResultResponse struct {
	BusinessUnitId        string                                  `json:"businessUnitId"`
	Forecast              *BuShortTermForecastReference           `json:"forecast"`
	IntervalLengthMinutes int                                     `json:"intervalLengthMinutes"`
	ReferenceStartDate    string                                  `json:"referenceStartDate"`
	Results               []*BuForecastStaffingRequirementsResult `json:"results,omitempty"`
	State                 string                                  `json:"state"`
	WeekCount             int                                     `json:"weekCount"`
}

type BuForecastTimeSeriesResult struct {
	ForecastType      *string `json:"forecastType,omitempty"`
	ForecastingMethod *string `json:"forecastingMethod,omitempty"`
	Metric            *string `json:"metric,omitempty"`
}

type BuFullDayTimeOffMarker struct {
	ActivityCodeId            *string `json:"activityCodeId,omitempty"`
	BusinessUnitDate          *string `json:"businessUnitDate,omitempty"`
	Delete                    *bool   `json:"delete,omitempty"`
	Description               *string `json:"description,omitempty"`
	EndOffsetMinutes          *int    `json:"endOffsetMinutes,omitempty"`
	LengthMinutes             *int    `json:"lengthMinutes,omitempty"`
	Paid                      *bool   `json:"paid,omitempty"`
	PayableMinutes            *int    `json:"payableMinutes,omitempty"`
	StartOffsetMinutes        *int    `json:"startOffsetMinutes,omitempty"`
	TimeOffRequestId          *string `json:"timeOffRequestId,omitempty"`
	TimeOffRequestSyncVersion *int    `json:"timeOffRequestSyncVersion,omitempty"`
}

type BuGenerateScheduleRequest struct {
	Description       string                        `json:"description"`
	Options           *SchedulingOptionsRequest     `json:"options,omitempty"`
	ShortTermForecast *BuShortTermForecastReference `json:"shortTermForecast,omitempty"`
	WeekCount         int                           `json:"weekCount"`
}

type BuGetCurrentAgentScheduleRequest struct {
	EndDate   string `json:"endDate"`
	StartDate string `json:"startDate"`
}

type BuHeadcountForecastBuPlanningGroupHeadcountForecastResult struct {
	Entities           []*BuPlanningGroupHeadcountForecastResult `json:"entities,omitempty"`
	ReferenceStartDate *string                                   `json:"referenceStartDate,omitempty"`
}

type BuHeadcountForecastBuPlanningGroupHeadcountForecastUploadSchema struct {
	Entities           []*BuPlanningGroupHeadcountForecastUploadSchema `json:"entities,omitempty"`
	ReferenceStartDate *string                                         `json:"referenceStartDate,omitempty"`
}

type BuHeadcountForecastResponse struct {
	DownloadUrl *string                                                    `json:"downloadUrl,omitempty"`
	Result      *BuHeadcountForecastBuPlanningGroupHeadcountForecastResult `json:"result,omitempty"`
}

type BuImportAgentScheduleUploadSchema struct {
	FullDayTimeOffMarkers []*BuFullDayTimeOffMarker      `json:"fullDayTimeOffMarkers,omitempty"`
	Shifts                []*BuAgentScheduleShiftRequest `json:"shifts,omitempty"`
	UserId                string                         `json:"userId"`
	WorkPlanId            *ValueWrapperString            `json:"workPlanId,omitempty"`
	WorkPlanIdsPerWeek    *ListWrapperString             `json:"workPlanIdsPerWeek,omitempty"`
}

type BuImportShortTermForecastSchema struct {
	CanUseForScheduling    *bool                                `json:"canUseForScheduling,omitempty"`
	Description            string                               `json:"description"`
	LongTermPlanningGroups []*LongTermForecastPlanningGroupData `json:"longTermPlanningGroups,omitempty"`
	PlanningGroups         []*ForecastPlanningGroupData         `json:"planningGroups"`
	WeekCount              int                                  `json:"weekCount"`
}

type BuImportTimeOffLimitValue struct {
	ImportDateTime string `json:"importDateTime"`
	ImportMinutes  *int   `json:"importMinutes,omitempty"`
}

type BuImportTimeOffLimitValuesRequest struct {
	UploadKey string `json:"uploadKey"`
}

type BuImportTimeOffLimitValuesSchema struct {
	LimitValues []*BuImportTimeOffLimitValue `json:"limitValues"`
	Metadata    *WfmVersionedEntityMetadata  `json:"metadata"`
}

type BuImportTimeOffLimitValuesUploadResponse struct {
	Headers          map[string]string                 `json:"headers,omitempty"`
	UploadBodySchema *BuImportTimeOffLimitValuesSchema `json:"uploadBodySchema,omitempty"`
	UploadKey        *string                           `json:"uploadKey,omitempty"`
	Url              *string                           `json:"url,omitempty"`
}

type BuIntradayDataGroup struct {
	ForecastDataPerInterval              []*BuIntradayForecastData            `json:"forecastDataPerInterval,omitempty"`
	ForecastDataSummary                  *BuIntradayForecastData              `json:"forecastDataSummary,omitempty"`
	MediaType                            *string                              `json:"mediaType,omitempty"`
	PerformancePredictionDataPerInterval []*IntradayPerformancePredictionData `json:"performancePredictionDataPerInterval,omitempty"`
	PerformancePredictionDataSummary     *IntradayPerformancePredictionData   `json:"performancePredictionDataSummary,omitempty"`
	ScheduleDataPerInterval              []*BuIntradayScheduleData            `json:"scheduleDataPerInterval,omitempty"`
	ScheduleDataSummary                  *BuIntradayScheduleData              `json:"scheduleDataSummary,omitempty"`
}

type BuIntradayForecastData struct {
	AverageHandleTimeSeconds *float64 `json:"averageHandleTimeSeconds,omitempty"`
	Offered                  *float64 `json:"offered,omitempty"`
}

type BuIntradayResponse struct {
	Categories            []string                      `json:"categories,omitempty"`
	EndDate               *string                       `json:"endDate,omitempty"`
	IntervalLengthMinutes *int                          `json:"intervalLengthMinutes,omitempty"`
	IntradayDataGroupings []*BuIntradayDataGroup        `json:"intradayDataGroupings,omitempty"`
	NoDataReason          *string                       `json:"noDataReason,omitempty"`
	Schedule              *BuScheduleReference          `json:"schedule,omitempty"`
	ShortTermForecast     *BuShortTermForecastReference `json:"shortTermForecast,omitempty"`
	StartDate             *string                       `json:"startDate,omitempty"`
}

type BuIntradayScheduleData struct {
	OnQueueTimeSeconds *int64 `json:"onQueueTimeSeconds,omitempty"`
}

type BuListAlternativeShiftTradesResponse struct {
	Job    *BuAlternativeShiftJobResponse `json:"job,omitempty"`
	Result *AlternativeShiftTradeListing  `json:"result,omitempty"`
}

type BuManagementUnitScheduleSummary struct {
	AgentCount     *int                     `json:"agentCount,omitempty"`
	Agents         []*UserReference         `json:"agents,omitempty"`
	EndDate        *string                  `json:"endDate,omitempty"`
	ManagementUnit *ManagementUnitReference `json:"managementUnit,omitempty"`
	StartDate      *string                  `json:"startDate,omitempty"`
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
	PlanningGroupId                     string    `json:"planningGroupId"`
	RequiredPerInterval                 []float64 `json:"requiredPerInterval,omitempty"`
	RequiredWithoutShrinkagePerInterval []float64 `json:"requiredWithoutShrinkagePerInterval,omitempty"`
}

type BuQueryAdherenceAdjustmentsRequest struct {
	EndDate           string   `json:"endDate"`
	ManagementUnitIds []string `json:"managementUnitIds,omitempty"`
	ReasonCodeIds     []string `json:"reasonCodeIds,omitempty"`
	StartDate         string   `json:"startDate"`
	Statuses          []string `json:"statuses,omitempty"`
	SubmitterIds      []string `json:"submitterIds,omitempty"`
	UserIds           []string `json:"userIds,omitempty"`
}

type BuQueryAdherenceExplanationsRequest struct {
	AgentIds          []string `json:"agentIds,omitempty"`
	EndDate           string   `json:"endDate"`
	ManagementUnitIds []string `json:"managementUnitIds,omitempty"`
	StartDate         string   `json:"startDate"`
}

type BuQueryAdherenceExplanationsResponse struct {
	DownloadUrl *string                                     `json:"downloadUrl,omitempty"`
	Job         *AdherenceExplanationJobReference           `json:"job,omitempty"`
	Result      *AdherenceExplanationListingBuQueryResponse `json:"result,omitempty"`
}

type BuQueryAgentSchedulesRequest struct {
	ManagementUnitId string   `json:"managementUnitId"`
	TeamIds          []string `json:"teamIds,omitempty"`
	UserIds          []string `json:"userIds,omitempty"`
}

type BuRescheduleAgentScheduleResult struct {
	DownloadResult *MuRescheduleResultWrapper `json:"downloadResult,omitempty"`
	DownloadUrl    *string                    `json:"downloadUrl,omitempty"`
	ManagementUnit *ManagementUnitReference   `json:"managementUnit,omitempty"`
}

type BuRescheduleRequest struct {
	ActivityCodeIds                 []string `json:"activityCodeIds,omitempty"`
	ActivitySmoothingType           *string  `json:"activitySmoothingType,omitempty"`
	AgentIds                        []string `json:"agentIds,omitempty"`
	DoNotChangeDailyPaidTime        bool     `json:"doNotChangeDailyPaidTime"`
	DoNotChangeManuallyEditedShifts bool     `json:"doNotChangeManuallyEditedShifts"`
	DoNotChangeShiftStartTimes      bool     `json:"doNotChangeShiftStartTimes"`
	DoNotChangeWeeklyPaidTime       bool     `json:"doNotChangeWeeklyPaidTime"`
	EndDate                         *string  `json:"endDate,omitempty"`
	InduceScheduleVariability       *bool    `json:"induceScheduleVariability,omitempty"`
	ManagementUnitIds               []string `json:"managementUnitIds"`
	StartDate                       *string  `json:"startDate,omitempty"`
	UseUnavailableTimesSnapshot     *bool    `json:"useUnavailableTimesSnapshot,omitempty"`
}

type BuRescheduleResult struct {
	AgentSchedules               []*BuRescheduleAgentScheduleResult                         `json:"agentSchedules,omitempty"`
	GenerationResults            *ScheduleGenerationResult                                  `json:"generationResults,omitempty"`
	GenerationResultsDownloadUrl *string                                                    `json:"generationResultsDownloadUrl,omitempty"`
	HeadcountForecast            *BuHeadcountForecastBuPlanningGroupHeadcountForecastResult `json:"headcountForecast,omitempty"`
	HeadcountForecastDownloadUrl *string                                                    `json:"headcountForecastDownloadUrl,omitempty"`
}

type BuScheduleListItem struct {
	Description       *string                          `json:"description,omitempty"`
	GenerationResults *ScheduleGenerationResultSummary `json:"generationResults,omitempty"`
	Id                *string                          `json:"id,omitempty"`
	Metadata          *WfmVersionedEntityMetadata      `json:"metadata,omitempty"`
	Published         *bool                            `json:"published,omitempty"`
	SelfUri           *string                          `json:"selfUri,omitempty"`
	ShortTermForecast *BuShortTermForecastReference    `json:"shortTermForecast,omitempty"`
	WeekCount         *int                             `json:"weekCount,omitempty"`
	WeekDate          *string                          `json:"weekDate,omitempty"`
}

type BuScheduleListing struct {
	Entities []*BuScheduleListItem `json:"entities,omitempty"`
}

type BuScheduleMetadata struct {
	Description       *string                            `json:"description,omitempty"`
	GenerationResults *ScheduleGenerationResultSummary   `json:"generationResults,omitempty"`
	Id                *string                            `json:"id,omitempty"`
	ManagementUnits   []*BuManagementUnitScheduleSummary `json:"managementUnits,omitempty"`
	Metadata          *WfmVersionedEntityMetadata        `json:"metadata,omitempty"`
	Published         *bool                              `json:"published,omitempty"`
	SelfUri           *string                            `json:"selfUri,omitempty"`
	ShortTermForecast *BuShortTermForecastReference      `json:"shortTermForecast,omitempty"`
	WeekCount         *int                               `json:"weekCount,omitempty"`
	WeekDate          *string                            `json:"weekDate,omitempty"`
}

type BuScheduleNotificationsCategorySettings struct {
	ActivityCategory      string `json:"activityCategory"`
	EarlyReminderEnabled  bool   `json:"earlyReminderEnabled"`
	OnTimeReminderEnabled bool   `json:"onTimeReminderEnabled"`
}

type BuScheduleNotificationsSettingsRequest struct {
	ActivityCategorySettings []*BuScheduleNotificationsCategorySettings `json:"activityCategorySettings,omitempty"`
	EarlyReminderMinutes     *int                                       `json:"earlyReminderMinutes,omitempty"`
}

type BuScheduleNotificationsSettingsResponse struct {
	ActivityCategorySettings []*BuScheduleNotificationsCategorySettings `json:"activityCategorySettings"`
	EarlyReminderMinutes     int                                        `json:"earlyReminderMinutes"`
}

type BuScheduleReference struct {
	Id       *string `json:"id,omitempty"`
	SelfUri  *string `json:"selfUri,omitempty"`
	WeekDate *string `json:"weekDate,omitempty"`
}

type BuScheduleReferenceForMuRoute struct {
	BusinessUnit *BusinessUnitReference `json:"businessUnit,omitempty"`
	Id           *string                `json:"id,omitempty"`
	SelfUri      *string                `json:"selfUri,omitempty"`
	WeekDate     *string                `json:"weekDate,omitempty"`
}

type BuScheduleRun struct {
	Id                           string                           `json:"id"`
	IntradayRescheduling         *bool                            `json:"intradayRescheduling,omitempty"`
	MessageCount                 *int                             `json:"messageCount,omitempty"`
	MessageSeverityCounts        []*SchedulerMessageSeverityCount `json:"messageSeverityCounts,omitempty"`
	PercentComplete              *float64                         `json:"percentComplete,omitempty"`
	ReschedulingOptions          *ReschedulingOptionsRunResponse  `json:"reschedulingOptions,omitempty"`
	ReschedulingResultExpiration *string                          `json:"reschedulingResultExpiration,omitempty"`
	Schedule                     *BuScheduleReference             `json:"schedule,omitempty"`
	ScheduleDescription          *string                          `json:"scheduleDescription,omitempty"`
	SchedulerRunId               *string                          `json:"schedulerRunId,omitempty"`
	SchedulingCanceledBy         *UserReference                   `json:"schedulingCanceledBy,omitempty"`
	SchedulingCompletedTime      *string                          `json:"schedulingCompletedTime,omitempty"`
	SchedulingStartTime          *string                          `json:"schedulingStartTime,omitempty"`
	SchedulingStartedBy          *UserReference                   `json:"schedulingStartedBy,omitempty"`
	SelfUri                      *string                          `json:"selfUri,omitempty"`
	State                        *string                          `json:"state,omitempty"`
	TargetWeek                   *string                          `json:"targetWeek,omitempty"`
	WeekCount                    *int                             `json:"weekCount,omitempty"`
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
	Id        *string `json:"id,omitempty"`
	Published bool    `json:"published"`
	SelfUri   *string `json:"selfUri,omitempty"`
	WeekCount int     `json:"weekCount"`
	WeekDate  *string `json:"weekDate,omitempty"`
}

type BuSchedulerSettingsRequest struct {
	ConsistentServiceLevelSmoothing *bool                       `json:"consistentServiceLevelSmoothing,omitempty"`
	Metadata                        *WfmVersionedEntityMetadata `json:"metadata"`
}

type BuSchedulerSettingsResponse struct {
	ConsistentServiceLevelSmoothing bool                        `json:"consistentServiceLevelSmoothing"`
	Metadata                        *WfmVersionedEntityMetadata `json:"metadata"`
}

type BuSchedulingSettingsRequest struct {
	ActivitySmoothingType             *string                         `json:"activitySmoothingType,omitempty"`
	AllowWorkPlanPerMinuteGranularity *bool                           `json:"allowWorkPlanPerMinuteGranularity,omitempty"`
	EnableTimeOffFullDayEstimation    *bool                           `json:"enableTimeOffFullDayEstimation,omitempty"`
	InduceScheduleVariability         *bool                           `json:"induceScheduleVariability,omitempty"`
	MessageSeverities                 []*SchedulerMessageTypeSeverity `json:"messageSeverities,omitempty"`
	ServiceGoalImpact                 *WfmServiceGoalImpactSettings   `json:"serviceGoalImpact,omitempty"`
	SyncTimeOffProperties             *SetWrapperSyncTimeOffProperty  `json:"syncTimeOffProperties,omitempty"`
}

type BuSchedulingSettingsResponse struct {
	ActivitySmoothingType             string                          `json:"activitySmoothingType"`
	AllowWorkPlanPerMinuteGranularity bool                            `json:"allowWorkPlanPerMinuteGranularity"`
	EnableTimeOffFullDayEstimation    bool                            `json:"enableTimeOffFullDayEstimation"`
	InduceScheduleVariability         bool                            `json:"induceScheduleVariability"`
	MessageSeverities                 []*SchedulerMessageTypeSeverity `json:"messageSeverities"`
	ServiceGoalImpact                 *WfmServiceGoalImpactSettings   `json:"serviceGoalImpact"`
	SyncTimeOffProperties             []string                        `json:"syncTimeOffProperties"`
}

type BuSearchAgentSchedulesRequest struct {
	EndDate   string   `json:"endDate"`
	StartDate string   `json:"startDate"`
	UserIds   []string `json:"userIds,omitempty"`
}

type BuServiceLevel struct {
	Include bool `json:"include"`
	Percent *int `json:"percent,omitempty"`
	Seconds *int `json:"seconds,omitempty"`
}

type BuSetTimeOffLimitValuesRequest struct {
	Metadata *WfmVersionedEntityMetadata `json:"metadata"`
	Values   []*BuTimeOffLimitRange      `json:"values,omitempty"`
}

type BuShortTermForecast struct {
	CanUseForScheduling   *bool                             `json:"canUseForScheduling,omitempty"`
	CreationMethod        *string                           `json:"creationMethod,omitempty"`
	Description           *string                           `json:"description,omitempty"`
	GenerationResults     *BuForecastGenerationResult       `json:"generationResults,omitempty"`
	Id                    string                            `json:"id"`
	Legacy                *bool                             `json:"legacy,omitempty"`
	Metadata              *WfmVersionedEntityMetadata       `json:"metadata,omitempty"`
	Modifications         []*BuForecastModificationResponse `json:"modifications,omitempty"`
	PlanningGroups        *ForecastPlanningGroupsResponse   `json:"planningGroups,omitempty"`
	PlanningGroupsVersion *int                              `json:"planningGroupsVersion,omitempty"`
	ReferenceStartDate    *string                           `json:"referenceStartDate,omitempty"`
	SelfUri               *string                           `json:"selfUri,omitempty"`
	SourceDays            []*ForecastSourceDayPointer       `json:"sourceDays,omitempty"`
	TimeZone              *string                           `json:"timeZone,omitempty"`
	WeekCount             *int                              `json:"weekCount,omitempty"`
	WeekDate              *string                           `json:"weekDate,omitempty"`
}

type BuShortTermForecastListItem struct {
	CanUseForScheduling *bool                       `json:"canUseForScheduling,omitempty"`
	CreationMethod      *string                     `json:"creationMethod,omitempty"`
	Description         *string                     `json:"description,omitempty"`
	Id                  string                      `json:"id"`
	Legacy              *bool                       `json:"legacy,omitempty"`
	Metadata            *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	SelfUri             *string                     `json:"selfUri,omitempty"`
	WeekCount           *int                        `json:"weekCount,omitempty"`
	WeekDate            *string                     `json:"weekDate,omitempty"`
}

type BuShortTermForecastListing struct {
	Entities []*BuShortTermForecastListItem `json:"entities,omitempty"`
}

type BuShortTermForecastReference struct {
	Description *string `json:"description,omitempty"`
	Id          *string `json:"id,omitempty"`
	SelfUri     *string `json:"selfUri,omitempty"`
	WeekDate    string  `json:"weekDate"`
}

type BuShortTermForecastWeekReference struct {
	Description *string `json:"description,omitempty"`
	Id          string  `json:"id"`
	SelfUri     *string `json:"selfUri,omitempty"`
	WeekDate    string  `json:"weekDate"`
	WeekNumber  int     `json:"weekNumber"`
}

type BuShortTermForecastingSettings struct {
	DefaultHistoryWeeks *int `json:"defaultHistoryWeeks,omitempty"`
}

type BuTimeOffLimitListing struct {
	Entities []*BuTimeOffLimitResponse `json:"entities,omitempty"`
}

type BuTimeOffLimitRange struct {
	LimitMinutesPerDay            []int  `json:"limitMinutesPerDay,omitempty"`
	LimitMinutesPerFifteenMinutes []int  `json:"limitMinutesPerFifteenMinutes,omitempty"`
	StartDate                     string `json:"startDate"`
}

type BuTimeOffLimitReference struct {
	Id      string  `json:"id"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type BuTimeOffLimitResponse struct {
	FullDayTimeOffStartTime *string                     `json:"fullDayTimeOffStartTime,omitempty"`
	Granularity             *string                     `json:"granularity,omitempty"`
	Id                      string                      `json:"id"`
	ManagementUnit          *ManagementUnitReference    `json:"managementUnit,omitempty"`
	Metadata                *WfmVersionedEntityMetadata `json:"metadata"`
	SelfUri                 *string                     `json:"selfUri,omitempty"`
	StaffingGroup           *StaffingGroupReference     `json:"staffingGroup,omitempty"`
}

type BuTimeOffLimitValueRange struct {
	AllocatedMinutesPerInterval   []int                       `json:"allocatedMinutesPerInterval"`
	Granularity                   string                      `json:"granularity"`
	Id                            string                      `json:"id"`
	LimitMinutesPerInterval       []int                       `json:"limitMinutesPerInterval"`
	Metadata                      *WfmVersionedEntityMetadata `json:"metadata"`
	SelfUri                       *string                     `json:"selfUri,omitempty"`
	StartDate                     string                      `json:"startDate"`
	TimeOffLimit                  *BuTimeOffLimitReference    `json:"timeOffLimit"`
	WaitlistedMinutesPerInterval  []int                       `json:"waitlistedMinutesPerInterval"`
	WaitlistedRequestsPerInterval []int                       `json:"waitlistedRequestsPerInterval"`
}

type BuTimeOffLimitValues struct {
	StartDate               string              `json:"startDate"`
	ValuesPerDay            *TimeOffLimitValues `json:"valuesPerDay,omitempty"`
	ValuesPerFifteenMinutes *TimeOffLimitValues `json:"valuesPerFifteenMinutes,omitempty"`
}

type BuTimeOffLimitValuesForGranularityResponse struct {
	Granularity  string                      `json:"granularity"`
	LimitValues  []*BuTimeOffLimitValues     `json:"limitValues,omitempty"`
	Metadata     *WfmVersionedEntityMetadata `json:"metadata"`
	TimeOffLimit *BuTimeOffLimitReference    `json:"timeOffLimit"`
}

type BuTimeOffLimitValuesImportUploadUrlRequest struct {
	ContentLengthBytes int64 `json:"contentLengthBytes"`
}

type BuTimeOffLimitValuesResponse struct {
	Values []*BuTimeOffLimitValueRange `json:"values,omitempty"`
}

type BuTimeOffPlanListing struct {
	DownloadUrl *string                  `json:"downloadUrl,omitempty"`
	Entities    []*BuTimeOffPlanResponse `json:"entities,omitempty"`
}

type BuTimeOffPlanResponse struct {
	ActivityCodeIds                     []string                              `json:"activityCodeIds"`
	AutoApprovalRule                    string                                `json:"autoApprovalRule"`
	AutoPublishApprovedTimeOffRequests  *bool                                 `json:"autoPublishApprovedTimeOffRequests,omitempty"`
	BusinessUnitAssociation             *TimeOffPlanBusinessUnitAssociation   `json:"businessUnitAssociation,omitempty"`
	CountAgainstTimeOffLimits           bool                                  `json:"countAgainstTimeOffLimits"`
	DaysBeforeStartToExpireFromWaitlist int                                   `json:"daysBeforeStartToExpireFromWaitlist"`
	Enabled                             bool                                  `json:"enabled"`
	HrisTimeOffType                     *HrisTimeOffType                      `json:"hrisTimeOffType,omitempty"`
	Id                                  string                                `json:"id"`
	ManagementUnitAssociation           *TimeOffPlanManagementUnitAssociation `json:"managementUnitAssociation,omitempty"`
	Metadata                            *WfmVersionedEntityMetadata           `json:"metadata"`
	Name                                string                                `json:"name"`
	OverrideDates                       []*OverrideDate                       `json:"overrideDates,omitempty"`
	RestrictedActivityCodes             *ActivityCodesReference               `json:"restrictedActivityCodes,omitempty"`
	SelfUri                             *string                               `json:"selfUri,omitempty"`
	TimeOffLimits                       []*BuTimeOffLimitReference            `json:"timeOffLimits,omitempty"`
}

type BuUpdateAgentScheduleShift struct {
	Activities      []*BuAgentScheduleActivity `json:"activities,omitempty"`
	Delete          *bool                      `json:"delete,omitempty"`
	Id              *string                    `json:"id,omitempty"`
	LengthMinutes   *int                       `json:"lengthMinutes,omitempty"`
	ManuallyEdited  *bool                      `json:"manuallyEdited,omitempty"`
	Schedule        *BuScheduleReference       `json:"schedule,omitempty"`
	StartDate       *string                    `json:"startDate,omitempty"`
	WorkPlanId      *ValueWrapperString        `json:"workPlanId,omitempty"`
	WorkPlanShiftId *ValueWrapperString        `json:"workPlanShiftId,omitempty"`
}

type BuUpdateAgentScheduleUploadSchema struct {
	Delete                *bool                         `json:"delete,omitempty"`
	FullDayTimeOffMarkers []*BuFullDayTimeOffMarker     `json:"fullDayTimeOffMarkers,omitempty"`
	Metadata              *WfmVersionedEntityMetadata   `json:"metadata,omitempty"`
	Shifts                []*BuUpdateAgentScheduleShift `json:"shifts,omitempty"`
	UserId                string                        `json:"userId"`
	WorkPlanId            *ValueWrapperString           `json:"workPlanId,omitempty"`
	WorkPlanIdsPerWeek    *ListWrapperString            `json:"workPlanIdsPerWeek,omitempty"`
}

type BuUpdateTimeOffPlanRequest struct {
	ActivityCodeIds                     *SetWrapperString                           `json:"activityCodeIds,omitempty"`
	AutoApprovalRule                    *string                                     `json:"autoApprovalRule,omitempty"`
	AutoPublishApprovedTimeOffRequests  *bool                                       `json:"autoPublishApprovedTimeOffRequests,omitempty"`
	BusinessUnitAssociation             *UpdateTimeOffPlanBusinessUnitAssociation   `json:"businessUnitAssociation,omitempty"`
	CountAgainstTimeOffLimits           *bool                                       `json:"countAgainstTimeOffLimits,omitempty"`
	DaysBeforeStartToExpireFromWaitlist *int                                        `json:"daysBeforeStartToExpireFromWaitlist,omitempty"`
	Enabled                             *bool                                       `json:"enabled,omitempty"`
	HrisTimeOffType                     *ValueWrapperHrisTimeOffType                `json:"hrisTimeOffType,omitempty"`
	ManagementUnitAssociation           *UpdateTimeOffPlanManagementUnitAssociation `json:"managementUnitAssociation,omitempty"`
	Metadata                            *WfmVersionedEntityMetadata                 `json:"metadata"`
	Name                                *string                                     `json:"name,omitempty"`
	OverrideDates                       *ListWrapperOverrideDate                    `json:"overrideDates,omitempty"`
	RestrictedActivityCodeIds           *SetWrapperString                           `json:"restrictedActivityCodeIds,omitempty"`
}

type BuUserListing struct {
	ManagementUnits []*ManagementUnitUserListing `json:"managementUnits"`
}

type BulkAddOpportunitiesRequest struct {
	AgentIds      []string              `json:"agentIds,omitempty"`
	Opportunities []*AddOpportunityBody `json:"opportunities"`
}

type BulkAddOpportunitiesResponse struct {
	Opportunities []*OpportunityResult `json:"opportunities"`
}

type BulkOpportunitiesEnrollmentResult struct {
	Enrollment *OpportunityEnrollment  `json:"enrollment"`
	Error      *BulkOpportunitiesError `json:"error,omitempty"`
	Status     string                  `json:"status"`
}

type BulkOpportunitiesError struct {
	ErrorCode string `json:"errorCode"`
}

type BulkOpportunitiesExternalActivitiesRequest struct {
	Ids []string `json:"ids"`
}

type BulkOpportunitiesReferenceResult struct {
	Error       *BulkOpportunitiesError `json:"error,omitempty"`
	Opportunity *OpportunityReference   `json:"opportunity"`
	Status      string                  `json:"status"`
}

type BulkOpportunitiesRequest struct {
	Ids []string `json:"ids"`
}

type BulkOpportunitiesStatusUpdateRequest struct {
	OpportunityIds []string `json:"opportunityIds"`
	Status         string   `json:"status"`
}

type BulkOpportunitiesStatusUpdateResponse struct {
	ErrorCount int                                 `json:"errorCount"`
	Results    []*BulkOpportunitiesReferenceResult `json:"results"`
}

type BulkOpportunityEnrollmentsStatusUpdateRequest struct {
	EnrollmentIds []string `json:"enrollmentIds"`
	ReviewNote    *string  `json:"reviewNote,omitempty"`
	Status        string   `json:"status"`
}

type BulkPublishOpportunitiesResponse struct {
	ErrorCount int                                 `json:"errorCount"`
	Results    []*BulkOpportunitiesReferenceResult `json:"results"`
}

type BulkRemoveOpportunitiesResponse struct {
	ErrorCount int                              `json:"errorCount"`
	Results    []*BulkRemoveOpportunitiesResult `json:"results"`
}

type BulkRemoveOpportunitiesResult struct {
	Error         *BulkOpportunitiesError `json:"error,omitempty"`
	OpportunityId string                  `json:"opportunityId"`
	Status        string                  `json:"status"`
}

type BulkShiftTradeStateUpdateRequest struct {
	Entities []*BulkUpdateShiftTradeStateRequestItem `json:"entities"`
}

type BulkUpdateActivityCodeRequest struct {
	Entities []*BulkUpdateActivityCodeRequestItem `json:"entities,omitempty"`
}

type BulkUpdateActivityCodeRequestItem struct {
	AgentTimeOffSelectable *bool                          `json:"agentTimeOffSelectable,omitempty"`
	Category               *string                        `json:"category,omitempty"`
	CountsAsPaidTime       *bool                          `json:"countsAsPaidTime,omitempty"`
	CountsAsWorkTime       *bool                          `json:"countsAsWorkTime,omitempty"`
	CountsTowardShrinkage  *bool                          `json:"countsTowardShrinkage,omitempty"`
	Id                     string                         `json:"id"`
	Interruptible          *bool                          `json:"interruptible,omitempty"`
	LengthInMinutes        *int                           `json:"lengthInMinutes,omitempty"`
	Metadata               *WfmVersionedEntityMetadata    `json:"metadata"`
	Name                   *string                        `json:"name,omitempty"`
	PlannedShrinkage       *bool                          `json:"plannedShrinkage,omitempty"`
	PlanningGroupIds       *ListWrapperString             `json:"planningGroupIds,omitempty"`
	Style                  *ValueWrapperActivityCodeStyle `json:"style,omitempty"`
}

type BulkUpdateActivityCodeResponse struct {
	Entities []*BusinessUnitActivityCode `json:"entities,omitempty"`
}

type BulkUpdateAgentUnavailableTimesResponse struct {
	Error   *ErrorBody                                   `json:"error,omitempty"`
	Results []*BulkUpdateAgentUnavailableTimesResultItem `json:"results"`
}

type BulkUpdateAgentUnavailableTimesResultItem struct {
	Status          string                 `json:"status"`
	UnavailableTime *TargetUnavailableTime `json:"unavailableTime,omitempty"`
}

type BulkUpdateOpportunityEnrollmentsStatusResponse struct {
	ErrorCount int                                  `json:"errorCount"`
	Results    []*BulkOpportunitiesEnrollmentResult `json:"results"`
}

type BulkUpdateShiftTradeListJobRequest struct {
	Entities          []*BulkUpdateShiftTradeStateRequestItem `json:"entities"`
	ManagementUnitIds []string                                `json:"managementUnitIds"`
	WeekDates         []string                                `json:"weekDates"`
}

type BulkUpdateShiftTradeStateRequestItem struct {
	Id       *string                     `json:"id,omitempty"`
	Metadata *WfmVersionedEntityMetadata `json:"metadata"`
	State    string                      `json:"state"`
}

type BulkUpdateShiftTradeStateResponse struct {
	OperationId *string                          `json:"operationId,omitempty"`
	Result      *BulkUpdateShiftTradeStateResult `json:"result,omitempty"`
	Status      *string                          `json:"status,omitempty"`
}

type BulkUpdateShiftTradeStateResult struct {
	Entities []*BulkUpdateShiftTradeStateResultItem `json:"entities,omitempty"`
}

type BulkUpdateShiftTradeStateResultItem struct {
	FailureReason *string                     `json:"failureReason,omitempty"`
	Id            *string                     `json:"id,omitempty"`
	Metadata      *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	ReviewedBy    *UserReference              `json:"reviewedBy,omitempty"`
	ReviewedDate  *string                     `json:"reviewedDate,omitempty"`
	State         *string                     `json:"state,omitempty"`
}

type BusinessUnitActivityCode struct {
	Active                 *bool                       `json:"active,omitempty"`
	AgentTimeOffSelectable *bool                       `json:"agentTimeOffSelectable,omitempty"`
	Category               *string                     `json:"category,omitempty"`
	CountsAsPaidTime       *bool                       `json:"countsAsPaidTime,omitempty"`
	CountsAsWorkTime       *bool                       `json:"countsAsWorkTime,omitempty"`
	CountsTowardShrinkage  *bool                       `json:"countsTowardShrinkage,omitempty"`
	DefaultCode            *bool                       `json:"defaultCode,omitempty"`
	Id                     string                      `json:"id"`
	Interruptible          *bool                       `json:"interruptible,omitempty"`
	LengthInMinutes        *int                        `json:"lengthInMinutes,omitempty"`
	Metadata               *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	Name                   *string                     `json:"name,omitempty"`
	PlannedShrinkage       *bool                       `json:"plannedShrinkage,omitempty"`
	PlanningGroups         []*PlanningGroupReference   `json:"planningGroups,omitempty"`
	SecondaryPresences     []*SecondaryPresence        `json:"secondaryPresences,omitempty"`
	SelfUri                *string                     `json:"selfUri,omitempty"`
	Style                  *ActivityCodeStyle          `json:"style,omitempty"`
}

type BusinessUnitActivityCodeListing struct {
	DownloadUrl *string                     `json:"downloadUrl,omitempty"`
	Entities    []*BusinessUnitActivityCode `json:"entities,omitempty"`
}

type BusinessUnitListItem struct {
	Authorized *bool              `json:"authorized,omitempty"`
	Division   *DivisionReference `json:"division,omitempty"`
	Id         *string            `json:"id,omitempty"`
	Name       *string            `json:"name,omitempty"`
	SelfUri    *string            `json:"selfUri,omitempty"`
}

type BusinessUnitListing struct {
	Entities []*BusinessUnitListItem `json:"entities,omitempty"`
}

type BusinessUnitReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type BusinessUnitResponse struct {
	Division *DivisionReference            `json:"division,omitempty"`
	Id       *string                       `json:"id,omitempty"`
	Name     *string                       `json:"name,omitempty"`
	SelfUri  *string                       `json:"selfUri,omitempty"`
	Settings *BusinessUnitSettingsResponse `json:"settings,omitempty"`
}

type BusinessUnitSettingsResponse struct {
	Coaching             *BuActivitySettingsResponse     `json:"coaching,omitempty"`
	Learning             *BuActivitySettingsResponse     `json:"learning,omitempty"`
	Metadata             *WfmVersionedEntityMetadata     `json:"metadata"`
	Notifications        *BuNotificationSettingsResponse `json:"notifications,omitempty"`
	Scheduling           *BuSchedulingSettingsResponse   `json:"scheduling,omitempty"`
	ShortTermForecasting *BuShortTermForecastingSettings `json:"shortTermForecasting,omitempty"`
	StartDayOfWeek       string                          `json:"startDayOfWeek"`
	TimeZone             string                          `json:"timeZone"`
}

type CalendarUrlResponse struct {
	CalendarUrl *string `json:"calendarUrl,omitempty"`
	SelfUri     *string `json:"selfUri,omitempty"`
}

type CapacityPlanDeleteRequest struct {
	CapacityPlanIds []string `json:"capacityPlanIds"`
}

type CapacityPlanForecastActualValues struct {
	AverageHandleTimeSecondsPerInterval []float64 `json:"averageHandleTimeSecondsPerInterval"`
	OfferedPerInterval                  []float64 `json:"offeredPerInterval"`
}

type CapacityPlanForecastDistribution struct {
	DayOfWeek               string    `json:"dayOfWeek"`
	DistributionPerInterval []float64 `json:"distributionPerInterval"`
}

type CapacityPlanForecastDistributionValues struct {
	AverageHandleTimeDistributions []*CapacityPlanForecastDistribution `json:"averageHandleTimeDistributions"`
	OfferedDistributions           []*CapacityPlanForecastDistribution `json:"offeredDistributions"`
}

type CapacityPlanForecastImportSchema struct {
	BusinessUnitStartDate string                               `json:"businessUnitStartDate"`
	Granularity           string                               `json:"granularity"`
	PlanningGroups        []*CapacityPlanForecastPlanningGroup `json:"planningGroups"`
}

type CapacityPlanForecastImportUpload struct {
	Headers          map[string]string                 `json:"headers,omitempty"`
	UploadBodySchema *CapacityPlanForecastImportSchema `json:"uploadBodySchema,omitempty"`
	UploadKey        *string                           `json:"uploadKey,omitempty"`
	Url              *string                           `json:"url,omitempty"`
}

type CapacityPlanForecastImportUploadRequest struct {
	DailyForecast  *UploadUrlRequestBody `json:"dailyForecast"`
	HourlyForecast *UploadUrlRequestBody `json:"hourlyForecast"`
}

type CapacityPlanForecastImportUploadResponse struct {
	DailyForecast  *CapacityPlanForecastImportUpload `json:"dailyForecast"`
	HourlyForecast *CapacityPlanForecastImportUpload `json:"hourlyForecast"`
}

type CapacityPlanForecastInputsResponse struct {
	BusinessUnit     *BusinessUnitReference              `json:"businessUnit"`
	CapacityPlan     *CapacityPlanReference              `json:"capacityPlan"`
	DownloadTemplate *CapacityPlanForecastInputsTemplate `json:"downloadTemplate,omitempty"`
	DownloadUrl      string                              `json:"downloadUrl"`
}

type CapacityPlanForecastInputsTemplate struct {
	CapacityPlanForecastSummary *CapacityPlanForecastMetrics      `json:"capacityPlanForecastSummary"`
	Granularity                 string                            `json:"granularity"`
	Months                      []string                          `json:"months,omitempty"`
	PlanningGroupsForecastData  []*ForecastInputPlanningGroupData `json:"planningGroupsForecastData"`
	ReferenceBusinessUnitDate   string                            `json:"referenceBusinessUnitDate"`
}

type CapacityPlanForecastMetrics struct {
	AverageHandleTime []float64 `json:"averageHandleTime"`
	Volume            []float64 `json:"volume"`
}

type CapacityPlanForecastPlanningGroup struct {
	Actual          *CapacityPlanForecastActualValues       `json:"actual,omitempty"`
	Distribution    *CapacityPlanForecastDistributionValues `json:"distribution,omitempty"`
	PlanningGroupId string                                  `json:"planningGroupId"`
}

type CapacityPlanImportedForecast struct {
	WeekCount int    `json:"weekCount"`
	WeekDate  string `json:"weekDate"`
}

type CapacityPlanImportedForecastRequest struct {
	DailyForecastUploadKey  string `json:"dailyForecastUploadKey"`
	HourlyForecastUploadKey string `json:"hourlyForecastUploadKey"`
}

type CapacityPlanListItem struct {
	EndBusinessUnitDate   string                `json:"endBusinessUnitDate"`
	Id                    string                `json:"id"`
	Metadata              *CapacityPlanMetadata `json:"metadata"`
	Name                  *string               `json:"name,omitempty"`
	SelfUri               *string               `json:"selfUri,omitempty"`
	StartBusinessUnitDate string                `json:"startBusinessUnitDate"`
}

type CapacityPlanMetadata struct {
	CreatedBy    *UserReference `json:"createdBy,omitempty"`
	CreatedDate  *string        `json:"createdDate,omitempty"`
	ModifiedBy   *UserReference `json:"modifiedBy"`
	ModifiedDate string         `json:"modifiedDate"`
	Version      int            `json:"version"`
}

type CapacityPlanMetricsSummary struct {
	AttritionFullTimeEquivalentCount          []float64 `json:"attritionFullTimeEquivalentCount"`
	AttritionPercentage                       []float64 `json:"attritionPercentage"`
	EndOfMonthPlannedFullTimeEquivalentCount  []float64 `json:"endOfMonthPlannedFullTimeEquivalentCount,omitempty"`
	ExtraTimeUnderTimeFullTimeEquivalentCount []float64 `json:"extraTimeUnderTimeFullTimeEquivalentCount"`
	NetFullTimeEquivalentCount                []float64 `json:"netFullTimeEquivalentCount"`
	NewHireFullTimeEquivalentCount            []float64 `json:"newHireFullTimeEquivalentCount"`
	PlannedFullTimeEquivalentCount            []float64 `json:"plannedFullTimeEquivalentCount"`
	RequiredStaffFullTimeEquivalentCount      []float64 `json:"requiredStaffFullTimeEquivalentCount"`
	ShrinkageFullTimeEquivalentCount          []float64 `json:"shrinkageFullTimeEquivalentCount"`
	ShrinkagePercentage                       []float64 `json:"shrinkagePercentage"`
	StaffingOverUnderFullTimeEquivalentCount  []float64 `json:"staffingOverUnderFullTimeEquivalentCount"`
	StartingFullTimeEquivalentCount           []float64 `json:"startingFullTimeEquivalentCount"`
	TransfersFullTimeEquivalentCount          []float64 `json:"transfersFullTimeEquivalentCount"`
}

type CapacityPlanReference struct {
	Id      string  `json:"id"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type CapacityPlanRequest struct {
	Description                   *string                              `json:"description,omitempty"`
	EndBusinessUnitDate           string                               `json:"endBusinessUnitDate"`
	Forecast                      *BuShortTermForecastReference        `json:"forecast,omitempty"`
	FullTimeEquivalentWeeklyHours float64                              `json:"fullTimeEquivalentWeeklyHours"`
	ImportedForecast              *CapacityPlanImportedForecastRequest `json:"importedForecast,omitempty"`
	Name                          string                               `json:"name"`
	StaffingGroupAllocations      []*CreateStaffingGroupAllocation     `json:"staffingGroupAllocations"`
	StartBusinessUnitDate         string                               `json:"startBusinessUnitDate"`
}

type CapacityPlanResponse struct {
	Description                   *string                       `json:"description,omitempty"`
	EndBusinessUnitDate           string                        `json:"endBusinessUnitDate"`
	Forecast                      *BuShortTermForecastReference `json:"forecast,omitempty"`
	FullTimeEquivalentWeeklyHours float64                       `json:"fullTimeEquivalentWeeklyHours"`
	Id                            string                        `json:"id"`
	ImportedForecast              *CapacityPlanImportedForecast `json:"importedForecast,omitempty"`
	Metadata                      *CapacityPlanMetadata         `json:"metadata"`
	Name                          *string                       `json:"name,omitempty"`
	SelfUri                       *string                       `json:"selfUri,omitempty"`
	StartBusinessUnitDate         string                        `json:"startBusinessUnitDate"`
}

type CapacityPlanStaffingGroupAllocationsResponse struct {
	CapacityPlan                  *CapacityPlanReference                    `json:"capacityPlan"`
	DownloadTemplate              *StaffingGroupAllocationsResponseTemplate `json:"downloadTemplate,omitempty"`
	DownloadUrl                   string                                    `json:"downloadUrl"`
	FullTimeEquivalentWeeklyHours float64                                   `json:"fullTimeEquivalentWeeklyHours"`
}

type CapacityPlanStaffingGroupMetricChangeHistoryListResponse struct {
	Entities []*StaffingGroupMetricChangeResponse `json:"entities,omitempty"`
}

type CapacityPlanStaffingGroupMetricChangeResponse struct {
	CreatedBy                   *UserReference               `json:"createdBy"`
	CreatedDate                 string                       `json:"createdDate"`
	Metric                      string                       `json:"metric"`
	Notes                       *string                      `json:"notes,omitempty"`
	NumberOfWeeks               int                          `json:"numberOfWeeks"`
	StaffingGroups              []*StaffingGroupReference    `json:"staffingGroups"`
	TransfersFullTimeEquivalent *TransfersFullTimeEquivalent `json:"transfersFullTimeEquivalent,omitempty"`
	Value                       float64                      `json:"value"`
	Version                     int                          `json:"version"`
	WeekStartNumber             int                          `json:"weekStartNumber"`
}

type CapacityPlanStaffingRequirementResult struct {
	BusinessUnit              *BusinessUnitReference                     `json:"businessUnit"`
	CapacityPlan              *CapacityPlanReference                     `json:"capacityPlan"`
	DownloadTemplate          *StaffingRequirementResultResponseTemplate `json:"downloadTemplate,omitempty"`
	DownloadUrl               *string                                    `json:"downloadUrl,omitempty"`
	ErrorCode                 *string                                    `json:"errorCode,omitempty"`
	Granularity               string                                     `json:"granularity"`
	ReferenceBusinessUnitDate string                                     `json:"referenceBusinessUnitDate"`
	Status                    string                                     `json:"status"`
}

type CapacityPlanningPlanningGroupAllocation struct {
	OverUnderFullTimeEquivalentCount             []float64                                      `json:"overUnderFullTimeEquivalentCount"`
	PlanningGroupId                              string                                         `json:"planningGroupId"`
	RequiredStaffFullTimeEquivalentCount         []float64                                      `json:"requiredStaffFullTimeEquivalentCount"`
	StaffingGroupFullTimeEquivalentContributions []*StaffingGroupFullTimeEquivalentContribution `json:"staffingGroupFullTimeEquivalentContributions"`
	TotalPlannedFullTimeEquivalentCount          []float64                                      `json:"totalPlannedFullTimeEquivalentCount"`
}

type CapacityPlansListResponse struct {
	Entities []*CapacityPlanListItem `json:"entities,omitempty"`
}

type ConstraintConflictMessage struct {
	ConflictedConstraintMessages []*WorkPlanConstraintMessage       `json:"conflictedConstraintMessages,omitempty"`
	Message                      *WorkPlanConstraintConflictMessage `json:"message,omitempty"`
}

type CopyBuForecastRequest struct {
	Description string `json:"description"`
	WeekDate    string `json:"weekDate"`
}

type CopyCapacityPlanRequest struct {
	Description           *string                                          `json:"description,omitempty"`
	EndBusinessUnitDate   string                                           `json:"endBusinessUnitDate"`
	Forecast              *ValueWrapperBuShortTermForecastReference        `json:"forecast,omitempty"`
	ImportedForecast      *ValueWrapperCapacityPlanImportedForecastRequest `json:"importedForecast,omitempty"`
	Name                  string                                           `json:"name"`
	StartBusinessUnitDate string                                           `json:"startBusinessUnitDate"`
}

type CopyScheduleBid struct {
	Name string `json:"name"`
}

type CopyWorkPlan struct {
	Name string `json:"name"`
}

type CopyWorkPlanBid struct {
	Name string `json:"name"`
}

type CopyWorkPlanRotationRequest struct {
	Name string `json:"name"`
}

type CreateActivityCodeRequest struct {
	AgentTimeOffSelectable *bool                `json:"agentTimeOffSelectable,omitempty"`
	Category               string               `json:"category"`
	CountsAsPaidTime       *bool                `json:"countsAsPaidTime,omitempty"`
	CountsAsWorkTime       *bool                `json:"countsAsWorkTime,omitempty"`
	CountsTowardShrinkage  *bool                `json:"countsTowardShrinkage,omitempty"`
	Interruptible          *bool                `json:"interruptible,omitempty"`
	LengthInMinutes        *int                 `json:"lengthInMinutes,omitempty"`
	Name                   string               `json:"name"`
	PlannedShrinkage       *bool                `json:"plannedShrinkage,omitempty"`
	PlanningGroupIds       []string             `json:"planningGroupIds,omitempty"`
	SecondaryPresences     []*SecondaryPresence `json:"secondaryPresences,omitempty"`
	Style                  *ActivityCodeStyle   `json:"style,omitempty"`
}

type CreateActivityPlanRequest struct {
	ActivityCodeId             string                                  `json:"activityCodeId"`
	AttendeesSearchRule        *UserSearchRule                         `json:"attendeesSearchRule,omitempty"`
	CountsAsPaidTime           bool                                    `json:"countsAsPaidTime"`
	Description                *string                                 `json:"description,omitempty"`
	Facilitated                *bool                                   `json:"facilitated,omitempty"`
	FacilitatorsSearchRule     *UserSearchRule                         `json:"facilitatorsSearchRule,omitempty"`
	FixedAvailability          []*FixedAvailability                    `json:"fixedAvailability,omitempty"`
	GroupSettings              *GroupSettings                          `json:"groupSettings,omitempty"`
	InitialSchedulePeriod      *SchedulingPeriod                       `json:"initialSchedulePeriod"`
	LengthMinutes              int                                     `json:"lengthMinutes"`
	ManagementUnitIds          []string                                `json:"managementUnitIds,omitempty"`
	Name                       string                                  `json:"name"`
	OptimizationObjective      string                                  `json:"optimizationObjective"`
	RecurrenceSettings         *RecurrenceSettings                     `json:"recurrenceSettings,omitempty"`
	ServiceGoalImpactOverrides *ActivityPlanServiceGoalImpactOverrides `json:"serviceGoalImpactOverrides,omitempty"`
	StartTimeIncrementMinutes  *int                                    `json:"startTimeIncrementMinutes,omitempty"`
	State                      string                                  `json:"state"`
	TransitionTimeMinutes      int                                     `json:"transitionTimeMinutes"`
	Type                       string                                  `json:"type"`
}

type CreateAdherenceAdjustmentsReasonCodeRequest struct {
	Name  string `json:"name"`
	State string `json:"state"`
}

type CreateAdherenceAdjustmentsReasonCodesBulkRequest struct {
	ReasonCodes []*CreateAdherenceAdjustmentsReasonCodeRequest `json:"reasonCodes"`
}

type CreateAdminTimeOffRequest struct {
	ActivityCodeId                    string           `json:"activityCodeId"`
	DailyDurationMinutes              *int             `json:"dailyDurationMinutes,omitempty"`
	DurationMinutes                   []int            `json:"durationMinutes,omitempty"`
	FullDayEarliestStartOffsetMinutes []int            `json:"fullDayEarliestStartOffsetMinutes,omitempty"`
	FullDayLatestEndOffsetMinutes     []int            `json:"fullDayLatestEndOffsetMinutes,omitempty"`
	FullDayManagementUnitDates        []string         `json:"fullDayManagementUnitDates,omitempty"`
	Notes                             *string          `json:"notes,omitempty"`
	Paid                              *bool            `json:"paid,omitempty"`
	PartialDayStartDateTimes          []string         `json:"partialDayStartDateTimes,omitempty"`
	PayableMinutes                    []int            `json:"payableMinutes,omitempty"`
	Status                            string           `json:"status"`
	Users                             []*UserReference `json:"users"`
}

type CreateAgentTimeOffRequest struct {
	ActivityCodeId                    string   `json:"activityCodeId"`
	DailyDurationMinutes              *int     `json:"dailyDurationMinutes,omitempty"`
	DurationMinutes                   []int    `json:"durationMinutes,omitempty"`
	FullDayEarliestStartOffsetMinutes []int    `json:"fullDayEarliestStartOffsetMinutes,omitempty"`
	FullDayLatestEndOffsetMinutes     []int    `json:"fullDayLatestEndOffsetMinutes,omitempty"`
	FullDayManagementUnitDates        []string `json:"fullDayManagementUnitDates,omitempty"`
	Notes                             *string  `json:"notes,omitempty"`
	PartialDayStartDateTimes          []string `json:"partialDayStartDateTimes,omitempty"`
	PayableMinutes                    []int    `json:"payableMinutes,omitempty"`
}

type CreateAlternativeShiftTradeRequest struct {
	AlternativeShiftTradeGranularity string   `json:"alternativeShiftTradeGranularity"`
	DropShiftReferenceKeys           []string `json:"dropShiftReferenceKeys,omitempty"`
	ExpirationDate                   *string  `json:"expirationDate,omitempty"`
	JobId                            string   `json:"jobId"`
	PickupShiftReferenceKeys         []string `json:"pickupShiftReferenceKeys,omitempty"`
	ReviewNote                       *string  `json:"reviewNote,omitempty"`
}

type CreateBusinessUnitRequest struct {
	DivisionId string                             `json:"divisionId"`
	Name       string                             `json:"name"`
	Settings   *CreateBusinessUnitSettingsRequest `json:"settings"`
}

type CreateBusinessUnitSettingsRequest struct {
	Coaching             *BuActivitySettingsRequest      `json:"coaching,omitempty"`
	Learning             *BuActivitySettingsRequest      `json:"learning,omitempty"`
	Notifications        *BuNotificationSettingsRequest  `json:"notifications,omitempty"`
	Scheduling           *BuSchedulingSettingsRequest    `json:"scheduling,omitempty"`
	ShortTermForecasting *BuShortTermForecastingSettings `json:"shortTermForecasting,omitempty"`
	StartDayOfWeek       string                          `json:"startDayOfWeek"`
	TimeZone             string                          `json:"timeZone"`
}

type CreateCapacityPlanStaffingGroupMetricChangeRequest struct {
	Metric                      string                       `json:"metric"`
	Notes                       *string                      `json:"notes,omitempty"`
	NumberOfWeeks               int                          `json:"numberOfWeeks"`
	StaffingGroupIds            []string                     `json:"staffingGroupIds"`
	TransfersFullTimeEquivalent *TransfersFullTimeEquivalent `json:"transfersFullTimeEquivalent,omitempty"`
	Value                       float64                      `json:"value"`
	Version                     int                          `json:"version"`
	WeekStartNumber             int                          `json:"weekStartNumber"`
}

type CreateManagementUnitApiRequest struct {
	BusinessUnitId string                               `json:"businessUnitId"`
	DivisionId     *string                              `json:"divisionId,omitempty"`
	Name           string                               `json:"name"`
	Settings       *CreateManagementUnitSettingsRequest `json:"settings,omitempty"`
	StartDayOfWeek *string                              `json:"startDayOfWeek,omitempty"`
	TimeZone       *string                              `json:"timeZone,omitempty"`
}

type CreateManagementUnitSettingsRequest struct {
	Adherence            *AdherenceSettings            `json:"adherence,omitempty"`
	Scheduling           *SchedulingSettingsRequest    `json:"scheduling,omitempty"`
	ShiftTrading         *ShiftTradeSettings           `json:"shiftTrading,omitempty"`
	ShortTermForecasting *ShortTermForecastingSettings `json:"shortTermForecasting,omitempty"`
	TimeOff              *TimeOffSettingsRequest       `json:"timeOff,omitempty"`
}

type CreatePlanningGroupRequest struct {
	Name                  string              `json:"name"`
	RoutePaths            []*RoutePathRequest `json:"routePaths"`
	ServiceGoalTemplateId string              `json:"serviceGoalTemplateId"`
}

type CreateScheduleBid struct {
	AgentRankingType         string                            `json:"agentRankingType"`
	BidWindowEndDate         string                            `json:"bidWindowEndDate"`
	BidWindowStartDate       string                            `json:"bidWindowStartDate"`
	EffectiveDate            string                            `json:"effectiveDate"`
	EndOverridesAndRotations *bool                             `json:"endOverridesAndRotations,omitempty"`
	Forecast                 *BuShortTermForecastWeekReference `json:"forecast,omitempty"`
	Name                     string                            `json:"name"`
	RankingTiebreakerType    string                            `json:"rankingTiebreakerType"`
	WeeksToSchedule          int                               `json:"weeksToSchedule"`
}

type CreateServiceGoalTemplate struct {
	AbandonRate          *BuAbandonRate                     `json:"abandonRate,omitempty"`
	AverageSpeedOfAnswer *BuAverageSpeedOfAnswer            `json:"averageSpeedOfAnswer,omitempty"`
	ImpactOverride       *ServiceGoalTemplateImpactOverride `json:"impactOverride,omitempty"`
	Name                 string                             `json:"name"`
	ServiceLevel         *BuServiceLevel                    `json:"serviceLevel,omitempty"`
}

type CreateStaffingGroupAllocation struct {
	InitialAttritionPercentage            float64 `json:"initialAttritionPercentage"`
	InitialShrinkagePercentage            float64 `json:"initialShrinkagePercentage"`
	StaffingGroupId                       string  `json:"staffingGroupId"`
	StartingWeeklyFullTimeEquivalentCount float64 `json:"startingWeeklyFullTimeEquivalentCount"`
}

type CreateStaffingGroupRequest struct {
	ManagementUnitId *string  `json:"managementUnitId,omitempty"`
	Name             string   `json:"name"`
	PlanningGroupIds []string `json:"planningGroupIds,omitempty"`
	UserIds          []string `json:"userIds,omitempty"`
}

type CreateTimeOffLimitRequest struct {
	DefaultLimitMinutes *int    `json:"defaultLimitMinutes,omitempty"`
	Granularity         *string `json:"granularity,omitempty"`
}

type CreateTimeOffPlanBusinessUnitAssociation struct {
	ManagementUnitIds []string `json:"managementUnitIds,omitempty"`
	StaffingGroupIds  []string `json:"staffingGroupIds,omitempty"`
}

type CreateTimeOffPlanManagementUnitAssociation struct {
	ManagementUnitId string   `json:"managementUnitId"`
	StaffingGroupIds []string `json:"staffingGroupIds,omitempty"`
}

type CreateTimeOffPlanRequest struct {
	Active                              bool             `json:"active"`
	ActivityCodeIds                     []string         `json:"activityCodeIds,omitempty"`
	AutoApprovalRule                    string           `json:"autoApprovalRule"`
	DaysBeforeStartToExpireFromWaitlist *int             `json:"daysBeforeStartToExpireFromWaitlist,omitempty"`
	HrisTimeOffType                     *HrisTimeOffType `json:"hrisTimeOffType,omitempty"`
	Name                                string           `json:"name"`
	TimeOffLimitIds                     []string         `json:"timeOffLimitIds,omitempty"`
}

type CreateWorkPlan struct {
	Agents                                           []*UserReference               `json:"agents,omitempty"`
	ConstrainMaximumConsecutiveWorkingDays           *bool                          `json:"constrainMaximumConsecutiveWorkingDays,omitempty"`
	ConstrainMaximumConsecutiveWorkingWeekends       *bool                          `json:"constrainMaximumConsecutiveWorkingWeekends,omitempty"`
	ConstrainMaximumWorkingWeekendsPerPlanningPeriod *bool                          `json:"constrainMaximumWorkingWeekendsPerPlanningPeriod,omitempty"`
	ConstrainMinimumTimeBetweenShifts                *bool                          `json:"constrainMinimumTimeBetweenShifts,omitempty"`
	ConstrainPaidTimeGranularity                     *bool                          `json:"constrainPaidTimeGranularity,omitempty"`
	ConstrainWeeklyPaidTime                          *bool                          `json:"constrainWeeklyPaidTime,omitempty"`
	Enabled                                          *bool                          `json:"enabled,omitempty"`
	FlexibleWeeklyPaidTime                           *bool                          `json:"flexibleWeeklyPaidTime,omitempty"`
	MaximumConsecutiveWorkingDays                    *int                           `json:"maximumConsecutiveWorkingDays,omitempty"`
	MaximumConsecutiveWorkingWeekends                *int                           `json:"maximumConsecutiveWorkingWeekends,omitempty"`
	MaximumDays                                      *int                           `json:"maximumDays,omitempty"`
	MaximumDaysOffPerPlanningPeriod                  *int                           `json:"maximumDaysOffPerPlanningPeriod,omitempty"`
	MaximumPaidMinutesPerPlanningPeriod              *int                           `json:"maximumPaidMinutesPerPlanningPeriod,omitempty"`
	MaximumWorkingWeekendsPerPlanningPeriod          *int                           `json:"maximumWorkingWeekendsPerPlanningPeriod,omitempty"`
	MinimumConsecutiveNonWorkingMinutesPerWeek       *int                           `json:"minimumConsecutiveNonWorkingMinutesPerWeek,omitempty"`
	MinimumDaysOffPerPlanningPeriod                  *int                           `json:"minimumDaysOffPerPlanningPeriod,omitempty"`
	MinimumPaidMinutesPerPlanningPeriod              *int                           `json:"minimumPaidMinutesPerPlanningPeriod,omitempty"`
	MinimumShiftStartDistanceMinutes                 *int                           `json:"minimumShiftStartDistanceMinutes,omitempty"`
	MinimumTimeBetweenShiftsMinutes                  *int                           `json:"minimumTimeBetweenShiftsMinutes,omitempty"`
	MinimumWorkingDaysPerWeek                        *int                           `json:"minimumWorkingDaysPerWeek,omitempty"`
	Name                                             string                         `json:"name"`
	OptionalDays                                     *SetWrapperDayOfWeek           `json:"optionalDays,omitempty"`
	PaidTimeGranularityMinutes                       *int                           `json:"paidTimeGranularityMinutes,omitempty"`
	ShiftStartVariancePeriod                         *string                        `json:"shiftStartVariancePeriod,omitempty"`
	ShiftStartVarianceType                           *string                        `json:"shiftStartVarianceType,omitempty"`
	ShiftStartVariances                              *ListWrapperShiftStartVariance `json:"shiftStartVariances,omitempty"`
	Shifts                                           []*CreateWorkPlanShift         `json:"shifts,omitempty"`
	WeeklyExactPaidMinutes                           *int                           `json:"weeklyExactPaidMinutes,omitempty"`
	WeeklyMaximumPaidMinutes                         *int                           `json:"weeklyMaximumPaidMinutes,omitempty"`
	WeeklyMinimumPaidMinutes                         *int                           `json:"weeklyMinimumPaidMinutes,omitempty"`
}

type CreateWorkPlanActivity struct {
	ActivityCodeId                     *string `json:"activityCodeId,omitempty"`
	CountsAsContiguousWorkTime         *bool   `json:"countsAsContiguousWorkTime,omitempty"`
	CountsAsPaidTime                   *bool   `json:"countsAsPaidTime,omitempty"`
	Description                        *string `json:"description,omitempty"`
	EarliestStartTimeMinutes           *int    `json:"earliestStartTimeMinutes,omitempty"`
	ExactStartTimeMinutes              *int    `json:"exactStartTimeMinutes,omitempty"`
	FlexibleStartTime                  *bool   `json:"flexibleStartTime,omitempty"`
	LatestStartTimeMinutes             *int    `json:"latestStartTimeMinutes,omitempty"`
	LengthMinutes                      *int    `json:"lengthMinutes,omitempty"`
	MaximumLengthFromShiftEndMinutes   *int    `json:"maximumLengthFromShiftEndMinutes,omitempty"`
	MinimumLengthFromShiftEndMinutes   *int    `json:"minimumLengthFromShiftEndMinutes,omitempty"`
	MinimumLengthFromShiftStartMinutes *int    `json:"minimumLengthFromShiftStartMinutes,omitempty"`
	StartTimeIncrementMinutes          *int    `json:"startTimeIncrementMinutes,omitempty"`
	StartTimeIsRelativeToShiftStart    *bool   `json:"startTimeIsRelativeToShiftStart,omitempty"`
}

type CreateWorkPlanBid struct {
	AgentRankingType              string                            `json:"agentRankingType"`
	BidWindowEndDate              string                            `json:"bidWindowEndDate"`
	BidWindowStartDate            string                            `json:"bidWindowStartDate"`
	EffectiveDate                 string                            `json:"effectiveDate"`
	EndOverridesAndRotations      *bool                             `json:"endOverridesAndRotations,omitempty"`
	Forecast                      *BuShortTermForecastWeekReference `json:"forecast,omitempty"`
	Name                          string                            `json:"name"`
	RankingTiebreakerType         string                            `json:"rankingTiebreakerType"`
	WorkPlanFieldsVisibleToAgents []string                          `json:"workPlanFieldsVisibleToAgents"`
}

type CreateWorkPlanShift struct {
	Activities                           []*CreateWorkPlanActivity       `json:"activities,omitempty"`
	ConstrainContiguousWorkTime          *bool                           `json:"constrainContiguousWorkTime,omitempty"`
	ConstrainDayOff                      *bool                           `json:"constrainDayOff,omitempty"`
	ConstrainEarliestStopTime            *bool                           `json:"constrainEarliestStopTime,omitempty"`
	ConstrainLatestStopTime              *bool                           `json:"constrainLatestStopTime,omitempty"`
	ConstrainStopTime                    *bool                           `json:"constrainStopTime,omitempty"`
	DayOffRule                           *string                         `json:"dayOffRule,omitempty"`
	Days                                 *SetWrapperDayOfWeek            `json:"days,omitempty"`
	EarliestStartTimeMinutesFromMidnight *int                            `json:"earliestStartTimeMinutesFromMidnight,omitempty"`
	EarliestStopTimeMinutesFromMidnight  *int                            `json:"earliestStopTimeMinutesFromMidnight,omitempty"`
	ExactPaidTimeMinutes                 *int                            `json:"exactPaidTimeMinutes,omitempty"`
	ExactStartTimeMinutesFromMidnight    *int                            `json:"exactStartTimeMinutesFromMidnight,omitempty"`
	FlexiblePaidTime                     *bool                           `json:"flexiblePaidTime,omitempty"`
	FlexibleStartTime                    *bool                           `json:"flexibleStartTime,omitempty"`
	LatestStartTimeMinutesFromMidnight   *int                            `json:"latestStartTimeMinutesFromMidnight,omitempty"`
	LatestStopTimeMinutesFromMidnight    *int                            `json:"latestStopTimeMinutesFromMidnight,omitempty"`
	MaximumContiguousWorkTimeMinutes     *int                            `json:"maximumContiguousWorkTimeMinutes,omitempty"`
	MaximumPaidTimeMinutes               *int                            `json:"maximumPaidTimeMinutes,omitempty"`
	MinimumContiguousWorkTimeMinutes     *int                            `json:"minimumContiguousWorkTimeMinutes,omitempty"`
	MinimumPaidTimeMinutes               *int                            `json:"minimumPaidTimeMinutes,omitempty"`
	Name                                 string                          `json:"name"`
	PlanningPeriodConstraints            *PlanningPeriodShiftConstraints `json:"planningPeriodConstraints,omitempty"`
	StartIncrementMinutes                *int                            `json:"startIncrementMinutes,omitempty"`
}

type CsvExportErrorDetails struct {
	ErrorCode    string `json:"errorCode"`
	ErrorMessage string `json:"errorMessage"`
}

type CurrentAgentAdherenceAdjustment struct {
	Agent          *UserReference                           `json:"agent"`
	BusinessUnit   *BusinessUnitReference                   `json:"businessUnit"`
	Expired        bool                                     `json:"expired"`
	Id             string                                   `json:"id"`
	LengthMinutes  int                                      `json:"lengthMinutes"`
	ManagementUnit *ManagementUnitReference                 `json:"managementUnit"`
	Metadata       *WfmVersionedEntityMetadata              `json:"metadata"`
	ReasonCode     *AdherenceAdjustmentsReasonCodeReference `json:"reasonCode"`
	ReviewedBy     *UserReference                           `json:"reviewedBy,omitempty"`
	ReviewedDate   *string                                  `json:"reviewedDate,omitempty"`
	ReviewerNotes  *string                                  `json:"reviewerNotes,omitempty"`
	SelfUri        *string                                  `json:"selfUri,omitempty"`
	StartDate      string                                   `json:"startDate"`
	Status         string                                   `json:"status"`
	SubmitterNotes *string                                  `json:"submitterNotes,omitempty"`
}

type CurrentAgentCursorAdherenceAdjustmentsListing struct {
	Entities    []*CurrentAgentAdherenceAdjustment `json:"entities,omitempty"`
	NextUri     *string                            `json:"nextUri,omitempty"`
	PreviousUri *string                            `json:"previousUri,omitempty"`
	SelfUri     *string                            `json:"selfUri,omitempty"`
}

type CurrentUserScheduleRequestBody struct {
	EndDate       string `json:"endDate"`
	LoadFullWeeks *bool  `json:"loadFullWeeks,omitempty"`
	StartDate     string `json:"startDate"`
}

type CurrentUserTimeOffIntegrationStatusRequest struct {
	TimeOffRequestIds []string `json:"timeOffRequestIds"`
}

type CursorAdherenceAdjustmentsListing struct {
	Entities    []*AdherenceAdjustment `json:"entities,omitempty"`
	NextUri     *string                `json:"nextUri,omitempty"`
	PreviousUri *string                `json:"previousUri,omitempty"`
	SelfUri     *string                `json:"selfUri,omitempty"`
}

type DailyPossibleShift struct {
	DayOfWeek                             *string `json:"dayOfWeek,omitempty"`
	EarliestShiftStartMinutesFromMidnight *int    `json:"earliestShiftStartMinutesFromMidnight,omitempty"`
	IntervalScheduleProbabilities         []int   `json:"intervalScheduleProbabilities,omitempty"`
	MaximumPaidTimeMinutes                *int    `json:"maximumPaidTimeMinutes,omitempty"`
	MinimumPaidTimeMinutes                *int    `json:"minimumPaidTimeMinutes,omitempty"`
	Required                              *bool   `json:"required,omitempty"`
}

type DateRange struct {
	EndDate   *string `json:"endDate,omitempty"`
	StartDate *string `json:"startDate,omitempty"`
}

type DateRangeWithOptionalEnd struct {
	EndBusinessUnitDate   *string `json:"endBusinessUnitDate,omitempty"`
	StartBusinessUnitDate string  `json:"startBusinessUnitDate"`
}

type DayOfWeekMinimums struct {
	DaysOfWeek   []string `json:"daysOfWeek"`
	MinimumValue float64  `json:"minimumValue"`
}

type DecisionMetricsData struct {
	Metadata        *WfmEntityMetadata `json:"metadata,omitempty"`
	PerformanceRank *int               `json:"performanceRank,omitempty"`
	TieBreakerValue *int               `json:"tieBreakerValue,omitempty"`
	User            *UserReference     `json:"user"`
}

type DecisionMetricsJobReference struct {
	Id      string  `json:"id"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type DecisionMetricsResponse struct {
	Entities []*DecisionMetricsData `json:"entities,omitempty"`
}

type DecisionMetricsUpdateError struct {
	Errors []string       `json:"errors"`
	User   *UserReference `json:"user"`
}

type DecisionMetricsUpdateJobRequest struct {
	UploadKey string `json:"uploadKey"`
}

type DecisionMetricsUpdateJobResponse struct {
	Job          *DecisionMetricsJobReference  `json:"job"`
	Metadata     *WfmEntityMetadata            `json:"metadata"`
	Status       string                        `json:"status"`
	UpdateErrors []*DecisionMetricsUpdateError `json:"updateErrors"`
	UploadKey    string                        `json:"uploadKey"`
}

type DecisionMetricsUploadData struct {
	PerformanceRank *ValueWrapperInteger `json:"performanceRank,omitempty"`
	TieBreakerValue *ValueWrapperInteger `json:"tieBreakerValue,omitempty"`
	UserId          string               `json:"userId"`
}

type DecisionMetricsUploadResponse struct {
	Headers          map[string]string            `json:"headers,omitempty"`
	UploadBodySchema *DecisionMetricsUploadSchema `json:"uploadBodySchema,omitempty"`
	UploadKey        *string                      `json:"uploadKey,omitempty"`
	Url              *string                      `json:"url,omitempty"`
}

type DecisionMetricsUploadSchema struct {
	UserMetrics []*DecisionMetricsUploadData `json:"userMetrics"`
}

type DeletableUserReference struct {
	Delete  *bool   `json:"delete,omitempty"`
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type Detail struct {
	EntityId   *string `json:"entityId,omitempty"`
	EntityName *string `json:"entityName,omitempty"`
	ErrorCode  *string `json:"errorCode,omitempty"`
	FieldName  *string `json:"fieldName,omitempty"`
}

type DivisionReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type EntityListing struct {
	Entities []map[string]any `json:"entities,omitempty"`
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

type EstimateAvailableFullDayTimeOffRequest struct {
	Date                     string `json:"date"`
	RequestedDurationMinutes *int   `json:"requestedDurationMinutes,omitempty"`
}

type EstimateAvailableFullDayTimeOffResponse struct {
	Date                       string  `json:"date"`
	DurationMinutes            int     `json:"durationMinutes"`
	EarliestStartOffsetMinutes *int    `json:"earliestStartOffsetMinutes,omitempty"`
	Flexible                   bool    `json:"flexible"`
	LatestEndOffsetMinutes     *int    `json:"latestEndOffsetMinutes,omitempty"`
	OverrideDateType           *string `json:"overrideDateType,omitempty"`
	PayableMinutes             int     `json:"payableMinutes"`
}

type EstimateAvailablePartialDayTimeOffRequest struct {
	Date                     string `json:"date"`
	RequestedDurationMinutes *int   `json:"requestedDurationMinutes,omitempty"`
}

type EstimateAvailablePartialDayTimeOffResponse struct {
	Date             string  `json:"date"`
	DurationMinutes  int     `json:"durationMinutes"`
	Flexible         bool    `json:"flexible"`
	OverrideDateType *string `json:"overrideDateType,omitempty"`
	PayableMinutes   int     `json:"payableMinutes"`
}

type EstimateAvailableTimeOffRequest struct {
	ActivityCodeId  string                                       `json:"activityCodeId"`
	FullDayDates    []*EstimateAvailableFullDayTimeOffRequest    `json:"fullDayDates,omitempty"`
	Paid            bool                                         `json:"paid"`
	PartialDayDates []*EstimateAvailablePartialDayTimeOffRequest `json:"partialDayDates,omitempty"`
}

type EstimateAvailableTimeOffResponse struct {
	ActivityCodeId  string                                        `json:"activityCodeId"`
	FullDayDates    []*EstimateAvailableFullDayTimeOffResponse    `json:"fullDayDates,omitempty"`
	Paid            bool                                          `json:"paid"`
	PartialDayDates []*EstimateAvailablePartialDayTimeOffResponse `json:"partialDayDates,omitempty"`
	User            *UserReference                                `json:"user"`
}

type EvaluateShiftTradeListJobRequest struct {
	ManagementUnitIds []string `json:"managementUnitIds"`
	WeekDates         []string `json:"weekDates"`
}

type EvaluateShiftTradeListJobResponseItem struct {
	Entities []*EvaluatedShiftTradeResponseItem `json:"entities,omitempty"`
}

type EvaluateTimeOffAutoApproval struct {
	Metadata         *WfmVersionedEntityMetadata `json:"metadata"`
	TimeOffRequestId string                      `json:"timeOffRequestId"`
	UserId           string                      `json:"userId"`
}

type EvaluateTimeOffJobReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
	Status  string  `json:"status"`
}

type EvaluateTimeOffJobResponse struct {
	Job *EvaluateTimeOffJobReference `json:"job"`
}

type EvaluateTimeOffRequest struct {
	Entities []*EvaluateTimeOffAutoApproval `json:"entities"`
}

type EvaluateTimeOffResponse struct {
	Error   *ErrorBody                        `json:"error,omitempty"`
	Id      *string                           `json:"id,omitempty"`
	Result  *TimeOffRequestBulkEvaluateResult `json:"result"`
	SelfUri *string                           `json:"selfUri,omitempty"`
	Status  string                            `json:"status"`
}

type EvaluatedShiftTradeResponseItem struct {
	MatchReview *ShiftTradeMatchReviewResponse `json:"matchReview,omitempty"`
	Trade       *ShiftTradeResponseItem        `json:"trade"`
}

type FixedAvailability struct {
	AvailabilityRange *AvailabilityRange      `json:"availabilityRange,omitempty"`
	DateRange         *RequiredLocalDateRange `json:"dateRange,omitempty"`
	DaysOfWeek        []string                `json:"daysOfWeek,omitempty"`
}

type ForecastAbandonRateResponse struct {
	Percent *int `json:"percent,omitempty"`
}

type ForecastAverageSpeedOfAnswerResponse struct {
	Seconds *int `json:"seconds,omitempty"`
}

type ForecastInputPlanningGroupData struct {
	CapacityPlanForecastMetrics *CapacityPlanForecastMetrics `json:"capacityPlanForecastMetrics"`
	PlanningGroupId             string                       `json:"planningGroupId"`
}

type ForecastMetadata struct {
	DateCreated             *string `json:"dateCreated,omitempty"`
	DateStart               *string `json:"dateStart,omitempty"`
	ForecastId              *string `json:"forecastId,omitempty"`
	IntervalLengthInMinutes *string `json:"intervalLengthInMinutes,omitempty"`
	Source                  *string `json:"source,omitempty"`
	TimeZone                *string `json:"timeZone,omitempty"`
}

type ForecastPlanningGroupData struct {
	AverageHandleTimeSecondsPerInterval []float64 `json:"averageHandleTimeSecondsPerInterval"`
	OfferedPerInterval                  []float64 `json:"offeredPerInterval"`
	PlanningGroupId                     string    `json:"planningGroupId"`
}

type ForecastPlanningGroupResponse struct {
	Id                  *string                              `json:"id,omitempty"`
	Name                *string                              `json:"name,omitempty"`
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
	Percent *int `json:"percent,omitempty"`
	Seconds *int `json:"seconds,omitempty"`
}

type ForecastSourceDayPointer struct {
	DataKey   *string `json:"dataKey,omitempty"`
	Date      *string `json:"date,omitempty"`
	DayOfWeek *string `json:"dayOfWeek,omitempty"`
	FileName  *string `json:"fileName,omitempty"`
	Weight    *int    `json:"weight,omitempty"`
}

type GenerateBuForecastRequest struct {
	CanUseForScheduling *bool  `json:"canUseForScheduling,omitempty"`
	Description         string `json:"description"`
	WeekCount           *int   `json:"weekCount,omitempty"`
}

type GetAgentsWorkPlansRequest struct {
	AgentIds  []string `json:"agentIds"`
	StartDate string   `json:"startDate"`
	WeekCount int      `json:"weekCount"`
}

type GroupSettings struct {
	MaximumConcurrentSessions *int `json:"maximumConcurrentSessions,omitempty"`
	MaximumGroupSize          *int `json:"maximumGroupSize,omitempty"`
	MaximumTotalSessions      *int `json:"maximumTotalSessions,omitempty"`
	MinimumGroupSize          *int `json:"minimumGroupSize,omitempty"`
}

type HeadcountForecast struct {
	Required                 []*HeadcountInterval `json:"required"`
	RequiredWithoutShrinkage []*HeadcountInterval `json:"requiredWithoutShrinkage"`
}

type HeadcountInterval struct {
	Interval string  `json:"interval"`
	Value    float64 `json:"value"`
}

type HistoricalAdherenceActuals struct {
	ActualActivityCategory          *string `json:"actualActivityCategory,omitempty"`
	ActualSecondaryPresenceLookupId *string `json:"actualSecondaryPresenceLookupId,omitempty"`
	EndOffsetSeconds                *int    `json:"endOffsetSeconds,omitempty"`
	StartOffsetSeconds              *int    `json:"startOffsetSeconds,omitempty"`
}

type HistoricalAdherenceDayMetrics struct {
	ActualLengthSecs        *int     `json:"actualLengthSecs,omitempty"`
	AdherencePercentage     *float64 `json:"adherencePercentage,omitempty"`
	AdherenceScheduleSecs   *int     `json:"adherenceScheduleSecs,omitempty"`
	ConformanceActualSecs   *int     `json:"conformanceActualSecs,omitempty"`
	ConformancePercentage   *float64 `json:"conformancePercentage,omitempty"`
	ConformanceScheduleSecs *int     `json:"conformanceScheduleSecs,omitempty"`
	DayStartOffsetSecs      *int     `json:"dayStartOffsetSecs,omitempty"`
	ExceptionCount          *int     `json:"exceptionCount,omitempty"`
	ExceptionDurationSecs   *int     `json:"exceptionDurationSecs,omitempty"`
	ImpactSeconds           *int     `json:"impactSeconds,omitempty"`
	ScheduleLengthSecs      *int     `json:"scheduleLengthSecs,omitempty"`
}

type HistoricalAdherenceExceptionInfo struct {
	ActualActivityCategory              *string  `json:"actualActivityCategory,omitempty"`
	ActualActivityCodeId                *string  `json:"actualActivityCodeId,omitempty"`
	EndOffsetSeconds                    *int     `json:"endOffsetSeconds,omitempty"`
	Impact                              *string  `json:"impact,omitempty"`
	RoutingStatus                       *string  `json:"routingStatus,omitempty"`
	ScheduledActivityCategory           *string  `json:"scheduledActivityCategory,omitempty"`
	ScheduledActivityCodeId             *string  `json:"scheduledActivityCodeId,omitempty"`
	ScheduledSecondaryPresenceLookupIds []string `json:"scheduledSecondaryPresenceLookupIds,omitempty"`
	SecondaryPresenceLookupId           *string  `json:"secondaryPresenceLookupId,omitempty"`
	StartOffsetSeconds                  *int     `json:"startOffsetSeconds,omitempty"`
	SystemPresence                      *string  `json:"systemPresence,omitempty"`
}

type HistoricalAdherenceQueryResult struct {
	Actuals               []*HistoricalAdherenceActuals       `json:"actuals,omitempty"`
	ActualsEndDate        *string                             `json:"actualsEndDate,omitempty"`
	AdherencePercentage   *float64                            `json:"adherencePercentage,omitempty"`
	ConformancePercentage *float64                            `json:"conformancePercentage,omitempty"`
	DayMetrics            []*HistoricalAdherenceDayMetrics    `json:"dayMetrics,omitempty"`
	EndDate               *string                             `json:"endDate,omitempty"`
	ExceptionInfo         []*HistoricalAdherenceExceptionInfo `json:"exceptionInfo,omitempty"`
	Impact                *string                             `json:"impact,omitempty"`
	ManagementUnitId      *string                             `json:"managementUnitId,omitempty"`
	StartDate             *string                             `json:"startDate,omitempty"`
	UserId                *string                             `json:"userId,omitempty"`
}

type HistoricalDataDeleteEntity struct {
	RequestId *string `json:"requestId,omitempty"`
	Status    *string `json:"status,omitempty"`
}

type HistoricalDataDisallowedDeleteEntity struct {
	Reason    *string `json:"reason,omitempty"`
	RequestId *string `json:"requestId,omitempty"`
}

type HistoricalDataJobEntityStatus struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
	State   *string `json:"state,omitempty"`
}

type HistoricalImportDeleteFilesJobRequest struct {
	RequestIds []string `json:"requestIds"`
}

type HistoricalImportDeleteFilesJobResponse struct {
	DisallowedEntities []*HistoricalDataDisallowedDeleteEntity `json:"disallowedEntities,omitempty"`
	Entities           []*HistoricalDataDeleteEntity           `json:"entities,omitempty"`
	Id                 *string                                 `json:"id,omitempty"`
	SelfUri            *string                                 `json:"selfUri,omitempty"`
	State              *string                                 `json:"state,omitempty"`
}

type HistoricalImportOverallDeleteStatusResponse struct {
	Entities []*HistoricalDataJobEntityStatus `json:"entities,omitempty"`
	Status   *string                          `json:"status,omitempty"`
}

type HistoricalImportStatus struct {
	Active            *bool   `json:"active,omitempty"`
	DateCreated       *string `json:"dateCreated,omitempty"`
	DateImportEnded   *string `json:"dateImportEnded,omitempty"`
	DateImportStarted *string `json:"dateImportStarted,omitempty"`
	DateModified      *string `json:"dateModified,omitempty"`
	Error             *string `json:"error,omitempty"`
	FileName          *string `json:"fileName,omitempty"`
	FileSize          *int64  `json:"fileSize,omitempty"`
	RequestId         *string `json:"requestId,omitempty"`
	Status            *string `json:"status,omitempty"`
	Type              *string `json:"type,omitempty"`
}

type HistoricalImportStatusJobResponse struct {
	Id                 *string                 `json:"id,omitempty"`
	ImportStatusResult *HistoricalImportStatus `json:"importStatusResult,omitempty"`
	SelfUri            *string                 `json:"selfUri,omitempty"`
}

type HistoricalImportStatusListing struct {
	DownloadUrl *string                   `json:"downloadUrl,omitempty"`
	Entities    []*HistoricalImportStatus `json:"entities,omitempty"`
}

type HistoricalShrinkageActivityCategoryResponse struct {
	ActivityCategory             *string                                    `json:"activityCategory,omitempty"`
	ShrinkageForActivityCategory *HistoricalShrinkageAggregateResponse      `json:"shrinkageForActivityCategory,omitempty"`
	ShrinkageForActivityCodes    []*HistoricalShrinkageActivityCodeResponse `json:"shrinkageForActivityCodes,omitempty"`
}

type HistoricalShrinkageActivityCodeResponse struct {
	ActivityCodeId           *string                               `json:"activityCodeId,omitempty"`
	ShrinkageForActivityCode *HistoricalShrinkageAggregateResponse `json:"shrinkageForActivityCode,omitempty"`
}

type HistoricalShrinkageAggregateResponse struct {
	ActualShrinkagePercent    *float64 `json:"actualShrinkagePercent,omitempty"`
	ActualShrinkageSeconds    *int     `json:"actualShrinkageSeconds,omitempty"`
	PaidShrinkageSeconds      *int     `json:"paidShrinkageSeconds,omitempty"`
	PlannedShrinkageSeconds   *int     `json:"plannedShrinkageSeconds,omitempty"`
	ScheduledShrinkagePercent *float64 `json:"scheduledShrinkagePercent,omitempty"`
	ScheduledShrinkageSeconds *int     `json:"scheduledShrinkageSeconds,omitempty"`
	UnpaidShrinkageSeconds    *int     `json:"unpaidShrinkageSeconds,omitempty"`
	UnplannedShrinkageSeconds *int     `json:"unplannedShrinkageSeconds,omitempty"`
}

type HistoricalShrinkageResult struct {
	AggregatedShrinkage            *HistoricalShrinkageAggregateResponse          `json:"aggregatedShrinkage,omitempty"`
	BusinessUnitIds                []string                                       `json:"businessUnitIds,omitempty"`
	EndDate                        *string                                        `json:"endDate,omitempty"`
	ShrinkageForActivityCategories []*HistoricalShrinkageActivityCategoryResponse `json:"shrinkageForActivityCategories,omitempty"`
	StartDate                      *string                                        `json:"startDate,omitempty"`
	TotalLoggedInDurationSeconds   *int                                           `json:"totalLoggedInDurationSeconds,omitempty"`
	TotalScheduledDurationSeconds  *int                                           `json:"totalScheduledDurationSeconds,omitempty"`
}

type HistoricalShrinkageResultListing struct {
	Entities []*HistoricalShrinkageResult `json:"entities,omitempty"`
}

type HrisTimeOffType struct {
	HrisIntegrationId string  `json:"hrisIntegrationId"`
	Id                string  `json:"id"`
	Name              string  `json:"name"`
	SecondaryId       *string `json:"secondaryId,omitempty"`
}

type HrisTimeOffTypeResponse struct {
	Id          string  `json:"id"`
	Name        string  `json:"name"`
	SecondaryId *string `json:"secondaryId,omitempty"`
}

type HrisTimeOffTypesJobReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
	Status  *string `json:"status,omitempty"`
}

type HrisTimeOffTypesJobResponse struct {
	Entities []*HrisTimeOffTypeResponse `json:"entities,omitempty"`
	Status   *string                    `json:"status,omitempty"`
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
	OperationId *string              `json:"operationId,omitempty"`
	Result      *BuShortTermForecast `json:"result,omitempty"`
	Status      *string              `json:"status,omitempty"`
}

type ImportForecastUploadResponse struct {
	Headers          map[string]string                `json:"headers,omitempty"`
	UploadBodySchema *BuImportShortTermForecastSchema `json:"uploadBodySchema,omitempty"`
	UploadKey        *string                          `json:"uploadKey,omitempty"`
	Url              *string                          `json:"url,omitempty"`
}

type ImportScheduleUploadResponse struct {
	Headers          map[string]string           `json:"headers,omitempty"`
	UploadBodySchema *ImportScheduleUploadSchema `json:"uploadBodySchema,omitempty"`
	UploadKey        *string                     `json:"uploadKey,omitempty"`
	Url              *string                     `json:"url,omitempty"`
}

type ImportScheduleUploadSchema struct {
	AgentSchedules    []*BuImportAgentScheduleUploadSchema                             `json:"agentSchedules,omitempty"`
	Description       string                                                           `json:"description"`
	HeadcountForecast *BuHeadcountForecastBuPlanningGroupHeadcountForecastUploadSchema `json:"headcountForecast,omitempty"`
	Published         *bool                                                            `json:"published,omitempty"`
	ShortTermForecast *BuShortTermForecastReference                                    `json:"shortTermForecast,omitempty"`
	WeekCount         int                                                              `json:"weekCount"`
}

type InitiatingAlternativeShift struct {
	Id        string `json:"id"`
	StartDate string `json:"startDate"`
}

type InitiatingShiftRequestItem struct {
	Id       string               `json:"id"`
	Schedule *BuScheduleReference `json:"schedule"`
	WeekDate string               `json:"weekDate"`
}

type IntradayPerformancePredictionData struct {
	AverageSpeedOfAnswerSeconds *float64 `json:"averageSpeedOfAnswerSeconds,omitempty"`
	OccupancyPercent            *float64 `json:"occupancyPercent,omitempty"`
	ServiceLevelPercent         *float64 `json:"serviceLevelPercent,omitempty"`
}

type IntradayPlanningGroupRequest struct {
	BusinessUnitDate      string   `json:"businessUnitDate"`
	Categories            []string `json:"categories"`
	IntervalLengthMinutes *int     `json:"intervalLengthMinutes,omitempty"`
	PlanningGroupIds      []string `json:"planningGroupIds,omitempty"`
}

type LanguageReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type Limit struct {
	Key       *string `json:"key,omitempty"`
	Namespace *string `json:"namespace,omitempty"`
	Value     *int64  `json:"value,omitempty"`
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
	EndDate   *string `json:"endDate,omitempty"`
	StartDate *string `json:"startDate,omitempty"`
}

type LongTermForecastPlanningGroupData struct {
	AverageHandleTimeSecondsPerDay []float64 `json:"averageHandleTimeSecondsPerDay"`
	OfferedPerDay                  []float64 `json:"offeredPerDay"`
	PlanningGroupId                string    `json:"planningGroupId"`
}

type LongTermForecastResult struct {
	PlanningGroups     []*LongTermForecastPlanningGroupData `json:"planningGroups,omitempty"`
	ReferenceStartDate *string                              `json:"referenceStartDate,omitempty"`
	WeekCount          *int                                 `json:"weekCount,omitempty"`
}

type LongTermForecastResultResponse struct {
	DownloadUrl *string                 `json:"downloadUrl,omitempty"`
	Result      *LongTermForecastResult `json:"result,omitempty"`
}

type LongTermRequirements struct {
	DateGenerationStarted string                            `json:"dateGenerationStarted"`
	ForecastMetadata      *ForecastMetadata                 `json:"forecastMetadata"`
	Months                []string                          `json:"months,omitempty"`
	RequirementResults    []*PlanningGroupRequirementOutput `json:"requirementResults"`
}

type LongTermRequirementsErrorDetail struct {
	Description       string `json:"description"`
	InternalErrorCode string `json:"internalErrorCode"`
}

type LongTermRequirementsResponse struct {
	DownloadUrl          *string               `json:"downloadUrl,omitempty"`
	ErrorCode            *string               `json:"errorCode,omitempty"`
	LongTermRequirements *LongTermRequirements `json:"longTermRequirements,omitempty"`
	Status               string                `json:"status"`
}

type LongTermRequirementsServiceGoal struct {
	AbandonRateGoalPercent       float64 `json:"abandonRateGoalPercent"`
	ServiceLevelGoalPercent      float64 `json:"serviceLevelGoalPercent"`
	ServiceLevelObjectiveSeconds float64 `json:"serviceLevelObjectiveSeconds"`
	TargetAsaSec                 float64 `json:"targetAsaSec"`
	UseAbandonRateGoal           bool    `json:"useAbandonRateGoal"`
	UseAsaTarget                 bool    `json:"useAsaTarget"`
	UseServiceLevelTarget        bool    `json:"useServiceLevelTarget"`
}

type LongTermRequirementsServiceGoalDetail struct {
	Id           string                           `json:"id"`
	ServiceGoals *LongTermRequirementsServiceGoal `json:"serviceGoals"`
}

type ManagementUnit struct {
	BusinessUnit   *BusinessUnitReference          `json:"businessUnit,omitempty"`
	DateModified   *string                         `json:"dateModified,omitempty"`
	Division       *DivisionReference              `json:"division,omitempty"`
	Id             *string                         `json:"id,omitempty"`
	Metadata       *WfmVersionedEntityMetadata     `json:"metadata,omitempty"`
	ModifiedBy     *UserReference                  `json:"modifiedBy,omitempty"`
	Name           *string                         `json:"name,omitempty"`
	SelfUri        *string                         `json:"selfUri,omitempty"`
	Settings       *ManagementUnitSettingsResponse `json:"settings,omitempty"`
	StartDayOfWeek *string                         `json:"startDayOfWeek,omitempty"`
	TimeZone       *string                         `json:"timeZone,omitempty"`
	Version        *int                            `json:"version,omitempty"`
}

type ManagementUnitAvailabilitySettingsResponse struct {
	Enabled bool `json:"enabled"`
}

type ManagementUnitListing struct {
	Entities    []*ManagementUnit `json:"entities,omitempty"`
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

type ManagementUnitReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type ManagementUnitSettingsRequest struct {
	Adherence            *AdherenceSettings            `json:"adherence,omitempty"`
	Metadata             *WfmVersionedEntityMetadata   `json:"metadata"`
	Scheduling           *SchedulingSettingsRequest    `json:"scheduling,omitempty"`
	ShiftTrading         *ShiftTradeSettings           `json:"shiftTrading,omitempty"`
	ShortTermForecasting *ShortTermForecastingSettings `json:"shortTermForecasting,omitempty"`
	TimeOff              *TimeOffSettingsRequest       `json:"timeOff,omitempty"`
}

type ManagementUnitSettingsResponse struct {
	Adherence            *AdherenceSettings            `json:"adherence,omitempty"`
	Metadata             *WfmVersionedEntityMetadata   `json:"metadata"`
	Scheduling           *SchedulingSettingsResponse   `json:"scheduling,omitempty"`
	ShiftTrading         *ShiftTradeSettings           `json:"shiftTrading,omitempty"`
	ShortTermForecasting *ShortTermForecastingSettings `json:"shortTermForecasting,omitempty"`
	TimeOff              *TimeOffSettingsResponse      `json:"timeOff,omitempty"`
}

type ManagementUnitUserListing struct {
	ManagementUnit *ManagementUnitReference `json:"managementUnit"`
	Users          []*UserReference         `json:"users"`
}

type MatchShiftTradeJobRequest struct {
	Metadata          *WfmVersionedEntityMetadata `json:"metadata"`
	ReceivingSchedule *ReceivingScheduleLookup    `json:"receivingSchedule"`
	ReceivingShiftId  *string                     `json:"receivingShiftId,omitempty"`
	WeekDate          string                      `json:"weekDate"`
}

type MatchShiftTradeRequest struct {
	Metadata            *WfmVersionedEntityMetadata `json:"metadata"`
	ReceivingScheduleId string                      `json:"receivingScheduleId"`
	ReceivingShiftId    *string                     `json:"receivingShiftId,omitempty"`
}

type MatchShiftTradeResponse struct {
	AdminReviewViolations []*ShiftTradeMatchViolation `json:"adminReviewViolations,omitempty"`
	Trade                 *ShiftTradeResponse         `json:"trade,omitempty"`
	UnevaluatedRules      []string                    `json:"unevaluatedRules,omitempty"`
	Violations            []*ShiftTradeMatchViolation `json:"violations,omitempty"`
}

type MinimumStaffingRequest struct {
	ApplicableIntervals    *string                                  `json:"applicableIntervals,omitempty"`
	Enabled                *bool                                    `json:"enabled,omitempty"`
	MinimumValue           *float64                                 `json:"minimumValue,omitempty"`
	PlanningGroupOverrides *ListWrapperPlanningGroupMinimumsRequest `json:"planningGroupOverrides,omitempty"`
}

type MinimumStaffingResponse struct {
	ApplicableIntervals    string                           `json:"applicableIntervals"`
	Enabled                bool                             `json:"enabled"`
	Metadata               *WfmVersionedEntityMetadata      `json:"metadata"`
	MinimumValue           float64                          `json:"minimumValue"`
	PlanningGroupOverrides []*PlanningGroupMinimumsResponse `json:"planningGroupOverrides"`
}

type MonthlyPlanningPeriodSettings struct {
	StartDate string `json:"startDate"`
}

type MoveAgentResponse struct {
	Result *string        `json:"result,omitempty"`
	User   *UserReference `json:"user,omitempty"`
}

type MoveAgentsRequest struct {
	DestinationManagementUnitId *string  `json:"destinationManagementUnitId,omitempty"`
	UserIds                     []string `json:"userIds"`
}

type MoveAgentsResponse struct {
	DestinationManagementUnit *ManagementUnitReference `json:"destinationManagementUnit,omitempty"`
	RequestingUser            *UserReference           `json:"requestingUser,omitempty"`
	Results                   []*MoveAgentResponse     `json:"results,omitempty"`
}

type MoveManagementUnitRequest struct {
	BusinessUnitId string `json:"businessUnitId"`
}

type MoveManagementUnitResponse struct {
	BusinessUnit *BusinessUnitReference `json:"businessUnit,omitempty"`
	Status       *string                `json:"status,omitempty"`
}

type MuAgentQueueTimeRequest struct {
	AgentOnQueueTimes []*AgentQueueTimeRequest `json:"agentOnQueueTimes"`
	ManagementUnitId  string                   `json:"managementUnitId"`
}

type MuAgentsWorkPlansResult struct {
	Entities               []*AgentWorkPlans             `json:"entities,omitempty"`
	ReferenceStartWeekDate string                        `json:"referenceStartWeekDate"`
	WorkPlanLookup         map[string]*WorkPlanReference `json:"workPlanLookup"`
}

type MuRescheduleResultWrapper struct {
	AgentSchedules []*BuAgentScheduleRescheduleResponse `json:"agentSchedules,omitempty"`
}

type NotificationsResponse struct {
	Entities []*WfmUserNotification `json:"entities,omitempty"`
}

type OpportunitiesResultWithPagination struct {
	NextStartDate *string              `json:"nextStartDate,omitempty"`
	Opportunities []*OpportunityResult `json:"opportunities"`
}

type OpportunityEnrollment struct {
	Id *string `json:"id,omitempty"`
}

type OpportunityEnrollmentCounts struct {
	Approved  int `json:"approved"`
	Denied    int `json:"denied"`
	Pending   int `json:"pending"`
	Withdrawn int `json:"withdrawn"`
}

type OpportunityReference struct {
	Id      string  `json:"id"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type OpportunityResult struct {
	ActivityCodeId            string                       `json:"activityCodeId"`
	AgentCount                int                          `json:"agentCount"`
	ApprovalType              string                       `json:"approvalType"`
	Capacity                  int                          `json:"capacity"`
	ClosedDate                *string                      `json:"closedDate,omitempty"`
	DeadlineDate              string                       `json:"deadlineDate"`
	Description               *string                      `json:"description,omitempty"`
	EndDate                   string                       `json:"endDate"`
	EnrollmentCounts          *OpportunityEnrollmentCounts `json:"enrollmentCounts"`
	EnrollmentProcessingCount int                          `json:"enrollmentProcessingCount"`
	Id                        string                       `json:"id"`
	Metadata                  *WfmVersionedEntityMetadata  `json:"metadata"`
	Name                      string                       `json:"name"`
	OpenDate                  *string                      `json:"openDate,omitempty"`
	PublishedDate             *string                      `json:"publishedDate,omitempty"`
	SelfUri                   *string                      `json:"selfUri,omitempty"`
	StartDate                 string                       `json:"startDate"`
	Status                    string                       `json:"status"`
	SystemMessageCode         *string                      `json:"systemMessageCode,omitempty"`
}

type OpportunityResultWithAgentIds struct {
	ActivityCodeId            string                       `json:"activityCodeId"`
	AgentCount                int                          `json:"agentCount"`
	AgentIds                  []string                     `json:"agentIds,omitempty"`
	ApprovalType              string                       `json:"approvalType"`
	Capacity                  int                          `json:"capacity"`
	ClosedDate                *string                      `json:"closedDate,omitempty"`
	DeadlineDate              string                       `json:"deadlineDate"`
	Description               *string                      `json:"description,omitempty"`
	EndDate                   string                       `json:"endDate"`
	EnrollmentCounts          *OpportunityEnrollmentCounts `json:"enrollmentCounts"`
	EnrollmentProcessingCount int                          `json:"enrollmentProcessingCount"`
	Id                        string                       `json:"id"`
	Metadata                  *WfmVersionedEntityMetadata  `json:"metadata"`
	Name                      string                       `json:"name"`
	OpenDate                  *string                      `json:"openDate,omitempty"`
	PublishedDate             *string                      `json:"publishedDate,omitempty"`
	SelfUri                   *string                      `json:"selfUri,omitempty"`
	StartDate                 string                       `json:"startDate"`
	Status                    string                       `json:"status"`
	SystemMessageCode         *string                      `json:"systemMessageCode,omitempty"`
}

type OpportunityScheduleChangeConstraintEvaluation struct {
	EvaluationState            string  `json:"evaluationState"`
	MissingAssociationBehavior *string `json:"missingAssociationBehavior,omitempty"`
	Outcome                    *string `json:"outcome,omitempty"`
}

type OpportunityShiftActivityRuleEvaluation struct {
	EvaluationState            string  `json:"evaluationState"`
	MissingAssociationBehavior *string `json:"missingAssociationBehavior,omitempty"`
	Outcome                    *string `json:"outcome,omitempty"`
}

type OverrideDate struct {
	Date string `json:"date"`
	Type string `json:"type"`
}

type PatchBuReschedulingOptionsManagementUnitRequest struct {
	Applied          *bool  `json:"applied,omitempty"`
	ManagementUnitId string `json:"managementUnitId"`
}

type PatchBuReschedulingOptionsRequest struct {
	ManagementUnits []*PatchBuReschedulingOptionsManagementUnitRequest `json:"managementUnits,omitempty"`
}

type PatchBuScheduleRunRequest struct {
	ReschedulingOptions *PatchBuReschedulingOptionsRequest `json:"reschedulingOptions,omitempty"`
}

type PatchOpportunityRequest struct {
	ActivityCodeId *string                     `json:"activityCodeId,omitempty"`
	AgentIds       *ListWrapperString          `json:"agentIds,omitempty"`
	ApprovalType   *string                     `json:"approvalType,omitempty"`
	Capacity       *int                        `json:"capacity,omitempty"`
	DeadlineDate   *string                     `json:"deadlineDate,omitempty"`
	Description    *ValueWrapperString         `json:"description,omitempty"`
	EndDate        *string                     `json:"endDate,omitempty"`
	Metadata       *WfmVersionedEntityMetadata `json:"metadata"`
	Name           *string                     `json:"name,omitempty"`
	OpenDate       *ValueWrapperInstant        `json:"openDate,omitempty"`
	StartDate      *string                     `json:"startDate,omitempty"`
}

type PatchShiftTradeRequest struct {
	AcceptableIntervals *ListWrapperInterval        `json:"acceptableIntervals,omitempty"`
	Expiration          *ValueWrapperDate           `json:"expiration,omitempty"`
	Metadata            *WfmVersionedEntityMetadata `json:"metadata"`
	ReceivingUserId     *ValueWrapperString         `json:"receivingUserId,omitempty"`
}

type PendingAndApprovedOpportunityEnrollmentCounts struct {
	Approved int `json:"approved"`
	Pending  int `json:"pending"`
}

type PerformancePredictionOutputs struct {
	CalculationIntervalLengthMinutes int                     `json:"calculationIntervalLengthMinutes"`
	CalculationStartDate             string                  `json:"calculationStartDate"`
	PlanningGroupResults             []*PlanningGroupOutputs `json:"planningGroupResults"`
}

type PerformancePredictionRecalculationResponse struct {
	DownloadResult *PerformancePredictionOutputs `json:"downloadResult,omitempty"`
	DownloadUrl    *string                       `json:"downloadUrl,omitempty"`
	OperationId    string                        `json:"operationId"`
	State          string                        `json:"state"`
}

type PerformancePredictionRecalculationUploadResponse struct {
	Headers          map[string]string                  `json:"headers,omitempty"`
	UploadBodySchema *PerformancePredictionUploadSchema `json:"uploadBodySchema,omitempty"`
	UploadKey        *string                            `json:"uploadKey,omitempty"`
	Url              *string                            `json:"url,omitempty"`
}

type PerformancePredictionResponse struct {
	DownloadResult *PerformancePredictionOutputs `json:"downloadResult,omitempty"`
	DownloadUrl    *string                       `json:"downloadUrl,omitempty"`
	Id             string                        `json:"id"`
	ScheduleId     string                        `json:"scheduleId"`
	SelfUri        *string                       `json:"selfUri,omitempty"`
	State          string                        `json:"state"`
	WeekDate       string                        `json:"weekDate"`
}

type PerformancePredictionUploadSchema struct {
	CalculationStartDate string                     `json:"calculationStartDate"`
	OnQueueTimes         []*MuAgentQueueTimeRequest `json:"onQueueTimes"`
}

type PlanningGroup struct {
	Id                  string                        `json:"id"`
	Metadata            *WfmVersionedEntityMetadata   `json:"metadata,omitempty"`
	Name                *string                       `json:"name,omitempty"`
	RoutePaths          []*RoutePathResponse          `json:"routePaths,omitempty"`
	SelfUri             *string                       `json:"selfUri,omitempty"`
	ServiceGoalTemplate *ServiceGoalTemplateReference `json:"serviceGoalTemplate,omitempty"`
}

type PlanningGroupList struct {
	Entities []*PlanningGroup            `json:"entities,omitempty"`
	Metadata *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
}

type PlanningGroupMinimumsRequest struct {
	DayOfWeekMinimums []*DayOfWeekMinimums `json:"dayOfWeekMinimums"`
	PlanningGroupId   string               `json:"planningGroupId"`
}

type PlanningGroupMinimumsResponse struct {
	DayOfWeekMinimums []*DayOfWeekMinimums    `json:"dayOfWeekMinimums"`
	PlanningGroup     *PlanningGroupReference `json:"planningGroup"`
}

type PlanningGroupOutputs struct {
	AbandonRatePerInterval                 []float64 `json:"abandonRatePerInterval"`
	AverageSpeedOfAnswerSecondsPerInterval []float64 `json:"averageSpeedOfAnswerSecondsPerInterval"`
	OccupancyPerInterval                   []float64 `json:"occupancyPerInterval"`
	PlanningGroupId                        string    `json:"planningGroupId"`
	ServiceLevelPerInterval                []float64 `json:"serviceLevelPerInterval"`
}

type PlanningGroupReference struct {
	Id      string  `json:"id"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type PlanningGroupRequirementOutput struct {
	ErrorDetails       []*LongTermRequirementsErrorDetail     `json:"errorDetails,omitempty"`
	Id                 string                                 `json:"id"`
	Intervals          []int                                  `json:"intervals,omitempty"`
	ServiceGoalDetails *LongTermRequirementsServiceGoalDetail `json:"serviceGoalDetails,omitempty"`
}

type PlanningGroupToStaffingGroupsListing struct {
	Entities []*PlanningGroupToStaffingGroupsResponse `json:"entities,omitempty"`
}

type PlanningGroupToStaffingGroupsResponse struct {
	PlanningGroup  *PlanningGroupReference   `json:"planningGroup"`
	StaffingGroups []*StaffingGroupReference `json:"staffingGroups,omitempty"`
}

type PlanningPeriodSettings struct {
	StartDate string `json:"startDate"`
	WeekCount int    `json:"weekCount"`
}

type PlanningPeriodShiftConstraints struct {
	Enabled      *bool `json:"enabled,omitempty"`
	MaximumCount *int  `json:"maximumCount,omitempty"`
	MinimumCount *int  `json:"minimumCount,omitempty"`
}

type PossibleWorkShiftsForWeek struct {
	DailyPossibleShifts []*DailyPossibleShift `json:"dailyPossibleShifts,omitempty"`
	Id                  *int                  `json:"id,omitempty"`
}

type ProcessScheduleUpdateUploadRequest struct {
	ManagementUnitIdsForAddedTeamUsers []string `json:"managementUnitIdsForAddedTeamUsers,omitempty"`
	TeamIds                            []string `json:"teamIds,omitempty"`
	UploadKey                          string   `json:"uploadKey"`
}

type QueryAdherenceExplanationsResponse struct {
	DownloadUrl *string                           `json:"downloadUrl,omitempty"`
	Job         *AdherenceExplanationJobReference `json:"job,omitempty"`
	Result      *AdherenceExplanationListing      `json:"result,omitempty"`
}

type QueryAgentScheduleUnavailableTimesRequest struct {
	AgentId  string               `json:"agentId"`
	Schedule *BuScheduleReference `json:"schedule"`
}

type QueryAgentScheduleUnavailableTimesResponse struct {
	ConsideredInScheduleGeneration     bool                            `json:"consideredInScheduleGeneration"`
	ScheduleGenerationUnavailableTimes []*AgentScheduleUnavailableTime `json:"scheduleGenerationUnavailableTimes"`
}

type QueryAgentShiftTradeListJobRequest struct {
	WeekDates []string `json:"weekDates"`
}

type QueryAgentUnavailableTimesRequest struct {
	EndDate   string `json:"endDate"`
	StartDate string `json:"startDate"`
}

type QueryAgentUnavailableTimesValidationJobResponse struct {
	Agent   *UserReference                    `json:"agent"`
	Error   *ErrorBody                        `json:"error,omitempty"`
	Id      *string                           `json:"id,omitempty"`
	Result  *UnavailableTimesValidationResult `json:"result,omitempty"`
	SelfUri *string                           `json:"selfUri,omitempty"`
	Status  string                            `json:"status"`
}

type QueryAgentsIntegrationsRequest struct {
	AgentIds []string `json:"agentIds"`
}

type QueryAvailabilityManagementUnitsSettingsRequest struct {
	ManagementUnitIds []string `json:"managementUnitIds"`
}

type QueryAvailabilityManagementUnitsSettingsResponse struct {
	ManagementUnits []*UnavailableTimesManagementUnitSettings `json:"managementUnits"`
}

type QueryCapacityPlanStaffingGroupMetricChangeHistory struct {
	QueryEndDate     *string  `json:"queryEndDate,omitempty"`
	StaffingGroupIds []string `json:"staffingGroupIds"`
}

type QueryEffectiveScheduleSetsRequest struct {
	StartDate string `json:"startDate"`
	WeekCount int    `json:"weekCount"`
}

type QueryEnrollmentOpportunityResult struct {
	ActivityCodeId   string                                         `json:"activityCodeId"`
	Capacity         int                                            `json:"capacity"`
	DeadlineDate     string                                         `json:"deadlineDate"`
	EndDate          string                                         `json:"endDate"`
	EnrollmentCounts *PendingAndApprovedOpportunityEnrollmentCounts `json:"enrollmentCounts"`
	Id               *string                                        `json:"id,omitempty"`
	Name             string                                         `json:"name"`
	StartDate        string                                         `json:"startDate"`
	Status           string                                         `json:"status"`
}

type QueryExternalActivityOpportunitiesResponse struct {
	ExternalActivities []*QueryExternalActivityOpportunityResult `json:"externalActivities"`
}

type QueryExternalActivityOpportunityResult struct {
	Id              *string `json:"id,omitempty"`
	OpportunityName *string `json:"opportunityName,omitempty"`
}

type QueryOpportunitiesRequest struct {
	Range *RequiredDateRange `json:"range"`
}

type QueryOpportunitiesResponse struct {
	DownloadUrl *string                            `json:"downloadUrl,omitempty"`
	Result      *OpportunitiesResultWithPagination `json:"result,omitempty"`
}

type QueryOpportunityEnrollmentMetadata struct {
	CreatedBy    *UserReference `json:"createdBy,omitempty"`
	DateCreated  *string        `json:"dateCreated,omitempty"`
	DateModified *string        `json:"dateModified,omitempty"`
	DateReviewed *string        `json:"dateReviewed,omitempty"`
	ModifiedBy   *UserReference `json:"modifiedBy,omitempty"`
	ReviewedBy   *UserReference `json:"reviewedBy,omitempty"`
	Version      int            `json:"version"`
}

type QueryOpportunityEnrollmentResult struct {
	Agent                              *UserReference                                 `json:"agent"`
	DenialCode                         *string                                        `json:"denialCode,omitempty"`
	Id                                 *string                                        `json:"id,omitempty"`
	Metadata                           *QueryOpportunityEnrollmentMetadata            `json:"metadata"`
	OpportunityId                      string                                         `json:"opportunityId"`
	ReviewNote                         *string                                        `json:"reviewNote,omitempty"`
	Schedule                           *BuScheduleReference                           `json:"schedule,omitempty"`
	ScheduleChangeConstraintEvaluation *OpportunityScheduleChangeConstraintEvaluation `json:"scheduleChangeConstraintEvaluation,omitempty"`
	ShiftActivityRuleEvaluation        *OpportunityShiftActivityRuleEvaluation        `json:"shiftActivityRuleEvaluation,omitempty"`
	Status                             string                                         `json:"status"`
	SystemMessageCode                  *string                                        `json:"systemMessageCode,omitempty"`
}

type QueryOpportunityEnrollmentsRequest struct {
	OpportunityId *string            `json:"opportunityId,omitempty"`
	Range         *RequiredDateRange `json:"range,omitempty"`
}

type QueryOpportunityEnrollmentsResponse struct {
	DownloadUrl *string                            `json:"downloadUrl,omitempty"`
	Result      *QueryOpportunityEnrollmentsResult `json:"result,omitempty"`
}

type QueryOpportunityEnrollmentsResult struct {
	Enrollments   []*QueryOpportunityEnrollmentResult `json:"enrollments"`
	NextStartDate *string                             `json:"nextStartDate,omitempty"`
	Opportunities []*QueryEnrollmentOpportunityResult `json:"opportunities,omitempty"`
}

type QueryPlanningGroupToStaffingGroupsRequest struct {
	PlanningGroupIds []string `json:"planningGroupIds,omitempty"`
	StaffingGroupIds []string `json:"staffingGroupIds,omitempty"`
}

type QueryShiftTradeListJobRequest struct {
	ManagementUnitIds []string `json:"managementUnitIds"`
	UserIds           []string `json:"userIds"`
	WeekDates         []string `json:"weekDates"`
}

type QueryTimeOffIntegrationStatusRequest struct {
	TimeOffRequestLookups []*TimeOffRequestLookup `json:"timeOffRequestLookups"`
}

type QueryTimeOffLimitValuesForGranularityRequest struct {
	DateRanges []*LocalDateRange `json:"dateRanges"`
}

type QueryTimeOffLimitValuesRequest struct {
	ActivityCodeId *string           `json:"activityCodeId,omitempty"`
	DateRanges     []*LocalDateRange `json:"dateRanges"`
	TimeOffLimitId *string           `json:"timeOffLimitId,omitempty"`
}

type QueryTimeOffLimitValuesResponse struct {
	Values []*TimeOffLimitValueRange `json:"values,omitempty"`
}

type QueryUserStaffingGroupListRequest struct {
	UserIds []string `json:"userIds"`
}

type QueryWaitlistPositionsRequest struct {
	TimeOffRequests []*UserTimeOffRequestReference `json:"timeOffRequests"`
}

type QueryWeekSummaryListJobRequest struct {
	ManagementUnitIds []string `json:"managementUnitIds"`
	WeekDates         []string `json:"weekDates"`
}

type QueryWeekSummaryListJobResponseItem struct {
	Weeks []*ShiftTradeWeekSummaryResponseItem `json:"weeks"`
}

type QueueReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type RealTimeAdherenceExplanation struct {
	Id            *string `json:"id,omitempty"`
	LengthMinutes *int    `json:"lengthMinutes,omitempty"`
	SelfUri       *string `json:"selfUri,omitempty"`
	StartDate     *string `json:"startDate,omitempty"`
	Status        *string `json:"status,omitempty"`
}

type ReceivingScheduleLookup struct {
	Id string `json:"id"`
}

type RecurrenceEndSettings struct {
	LastDate  *string `json:"lastDate,omitempty"`
	NoEndDate *bool   `json:"noEndDate,omitempty"`
}

type RecurrencePeriod struct {
	Granularity string `json:"granularity"`
	Magnitude   int    `json:"magnitude"`
}

type RecurrenceSettings struct {
	EndAfter                      *RecurrenceEndSettings `json:"endAfter"`
	MinimumTimeBetweenOccurrences *RecurrencePeriod      `json:"minimumTimeBetweenOccurrences"`
	RecurrencePeriod              *RecurrencePeriod      `json:"recurrencePeriod"`
}

type RecurrenceSettingsBase struct {
	EndAfter *RecurrenceEndSettings `json:"endAfter"`
}

type RequiredDateRange struct {
	EndDate   string `json:"endDate"`
	StartDate string `json:"startDate"`
}

type RequiredLocalDateRange struct {
	EndDate   string `json:"endDate"`
	StartDate string `json:"startDate"`
}

type ReschedulingManagementUnitResponse struct {
	Applied        *bool                    `json:"applied,omitempty"`
	ManagementUnit *ManagementUnitReference `json:"managementUnit,omitempty"`
}

type ReschedulingOptionsRunResponse struct {
	ActivityCodeIds                 []string                              `json:"activityCodeIds,omitempty"`
	ActivitySmoothingType           string                                `json:"activitySmoothingType"`
	AgentCount                      *int                                  `json:"agentCount,omitempty"`
	DoNotChangeDailyPaidTime        bool                                  `json:"doNotChangeDailyPaidTime"`
	DoNotChangeManuallyEditedShifts bool                                  `json:"doNotChangeManuallyEditedShifts"`
	DoNotChangeShiftStartTimes      bool                                  `json:"doNotChangeShiftStartTimes"`
	DoNotChangeWeeklyPaidTime       bool                                  `json:"doNotChangeWeeklyPaidTime"`
	EndDate                         *string                               `json:"endDate,omitempty"`
	ExistingSchedule                *BuScheduleReference                  `json:"existingSchedule,omitempty"`
	InduceScheduleVariability       bool                                  `json:"induceScheduleVariability"`
	ManagementUnits                 []*ReschedulingManagementUnitResponse `json:"managementUnits,omitempty"`
	StartDate                       *string                               `json:"startDate,omitempty"`
	UseUnavailableTimesSnapshot     bool                                  `json:"useUnavailableTimesSnapshot"`
}

type RoutePathRequest struct {
	LanguageId          *string                     `json:"languageId,omitempty"`
	MediaType           string                      `json:"mediaType"`
	QueueId             string                      `json:"queueId"`
	SkillIds            []string                    `json:"skillIds,omitempty"`
	SourcePlanningGroup *SourcePlanningGroupRequest `json:"sourcePlanningGroup,omitempty"`
}

type RoutePathResponse struct {
	Language  *LanguageReference       `json:"language,omitempty"`
	MediaType *string                  `json:"mediaType,omitempty"`
	Queue     *QueueReference          `json:"queue,omitempty"`
	Skills    []*RoutingSkillReference `json:"skills,omitempty"`
}

type RoutingSkillReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type ScheduleBid struct {
	AgentRankingType         string                            `json:"agentRankingType"`
	BidType                  string                            `json:"bidType"`
	BidWindowEndDate         string                            `json:"bidWindowEndDate"`
	BidWindowStartDate       string                            `json:"bidWindowStartDate"`
	EffectiveDate            string                            `json:"effectiveDate"`
	EndDate                  *string                           `json:"endDate,omitempty"`
	EndOverridesAndRotations bool                              `json:"endOverridesAndRotations"`
	Forecast                 *BuShortTermForecastWeekReference `json:"forecast,omitempty"`
	Id                       string                            `json:"id"`
	Metadata                 *WorkPlanBidMetadata              `json:"metadata"`
	Name                     string                            `json:"name"`
	PublishedDate            *string                           `json:"publishedDate,omitempty"`
	RankingTiebreakerType    string                            `json:"rankingTiebreakerType"`
	SelfUri                  *string                           `json:"selfUri,omitempty"`
	Status                   string                            `json:"status"`
	WeeksToSchedule          int                               `json:"weeksToSchedule"`
}

type ScheduleBidGroup struct {
	Agents            []*UserReference                    `json:"agents"`
	DownloadTemplate  *BidGroupScheduleSet                `json:"downloadTemplate,omitempty"`
	DownloadUrl       *string                             `json:"downloadUrl,omitempty"`
	ManagementUnit    *ManagementUnitReference            `json:"managementUnit"`
	Name              string                              `json:"name"`
	PlanningGroups    []*PlanningGroupReference           `json:"planningGroups"`
	WorkPlanRotations []*BidGroupWorkPlanRotationResponse `json:"workPlanRotations,omitempty"`
	WorkPlans         []*WorkPlanReference                `json:"workPlans,omitempty"`
}

type ScheduleBidGroupCreate struct {
	AgentIds          []string                           `json:"agentIds"`
	ManagementUnitId  string                             `json:"managementUnitId"`
	Name              string                             `json:"name"`
	PlanningGroupIds  []string                           `json:"planningGroupIds"`
	WorkPlanIds       []string                           `json:"workPlanIds,omitempty"`
	WorkPlanRotations []*BidGroupWorkPlanRotationRequest `json:"workPlanRotations,omitempty"`
}

type ScheduleBidGroupReference struct {
	Id      string  `json:"id"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type ScheduleBidGroupResponse struct {
	Id               string               `json:"id"`
	Metadata         *WorkPlanBidMetadata `json:"metadata"`
	ScheduleBidGroup *ScheduleBidGroup    `json:"scheduleBidGroup"`
	SelfUri          *string              `json:"selfUri,omitempty"`
}

type ScheduleBidGroupSummary struct {
	AgentCount            int                      `json:"agentCount"`
	Id                    string                   `json:"id"`
	ManagementUnit        *ManagementUnitReference `json:"managementUnit"`
	Name                  string                   `json:"name"`
	PlanningGroupCount    int                      `json:"planningGroupCount"`
	ScheduleSetError      *ScheduleSetError        `json:"scheduleSetError,omitempty"`
	SelfUri               *string                  `json:"selfUri,omitempty"`
	WorkPlanCount         int                      `json:"workPlanCount"`
	WorkPlanRotationCount int                      `json:"workPlanRotationCount"`
}

type ScheduleBidGroupSummaryList struct {
	ScheduleBidGroupSummaries []*ScheduleBidGroupSummary `json:"scheduleBidGroupSummaries"`
}

type ScheduleBidGroupUpdate struct {
	AgentIds          *SetWrapperString                           `json:"agentIds,omitempty"`
	ManagementUnitId  *string                                     `json:"managementUnitId,omitempty"`
	Name              *string                                     `json:"name,omitempty"`
	PlanningGroupIds  *SetWrapperString                           `json:"planningGroupIds,omitempty"`
	ScheduleSets      *ListWrapperScheduleSetRequest              `json:"scheduleSets,omitempty"`
	WorkPlanIds       *SetWrapperString                           `json:"workPlanIds,omitempty"`
	WorkPlanRotations *ListWrapperBidGroupWorkPlanRotationRequest `json:"workPlanRotations,omitempty"`
}

type ScheduleBidListResponse struct {
	Entities []*ScheduleBid `json:"entities,omitempty"`
}

type ScheduleBidReference struct {
	Id      string  `json:"id"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type ScheduleBidScheduledActivity struct {
	ActivityCategory string `json:"activityCategory"`
	ActivityCodeId   string `json:"activityCodeId"`
	Description      string `json:"description"`
	LengthMinutes    int    `json:"lengthMinutes"`
	Paid             *bool  `json:"paid,omitempty"`
	StartDate        string `json:"startDate"`
}

type ScheduleBidScheduledShift struct {
	Activities      []*ScheduleBidScheduledActivity `json:"activities"`
	LengthMinutes   int                             `json:"lengthMinutes"`
	StartDate       string                          `json:"startDate"`
	WorkPlanId      *string                         `json:"workPlanId,omitempty"`
	WorkPlanShiftId *string                         `json:"workPlanShiftId,omitempty"`
}

type ScheduleGenerationMessage struct {
	Arguments []*SchedulerMessageArgument `json:"arguments,omitempty"`
	Type      *string                     `json:"type,omitempty"`
}

type ScheduleGenerationResult struct {
	Failed            *bool                           `json:"failed,omitempty"`
	MessageCount      *int                            `json:"messageCount,omitempty"`
	MessageSeverities []*SchedulerMessageTypeSeverity `json:"messageSeverities,omitempty"`
	Messages          []*ScheduleGenerationMessage    `json:"messages,omitempty"`
	RunId             *string                         `json:"runId,omitempty"`
}

type ScheduleGenerationResultSummary struct {
	Failed                *bool                            `json:"failed,omitempty"`
	MessageCount          *int                             `json:"messageCount,omitempty"`
	MessageSeverityCounts []*SchedulerMessageSeverityCount `json:"messageSeverityCounts,omitempty"`
	RunId                 *string                          `json:"runId,omitempty"`
}

type ScheduleGenerationWarning struct {
	NoNeedDays                    []string `json:"noNeedDays,omitempty"`
	ShiftsTooCloseTogether        *bool    `json:"shiftsTooCloseTogether,omitempty"`
	UnableToMeetMaxDays           *bool    `json:"unableToMeetMaxDays,omitempty"`
	UnableToMeetMaxPaidForTheWeek *bool    `json:"unableToMeetMaxPaidForTheWeek,omitempty"`
	UnableToMeetMinPaidForTheWeek *bool    `json:"unableToMeetMinPaidForTheWeek,omitempty"`
	UnableToScheduleRequiredDays  []string `json:"unableToScheduleRequiredDays,omitempty"`
	UserId                        *string  `json:"userId,omitempty"`
	UserNotLicensed               *bool    `json:"userNotLicensed,omitempty"`
}

type ScheduleReferenceWithBusinessUnit struct {
	BusinessUnit *BusinessUnitReference `json:"businessUnit"`
	Id           string                 `json:"id"`
	SelfUri      *string                `json:"selfUri,omitempty"`
	WeekDate     string                 `json:"weekDate"`
}

type ScheduleSetError struct {
	ErrorCode         string                       `json:"errorCode"`
	WorkPlanRotations []*WorkPlanRotationReference `json:"workPlanRotations,omitempty"`
	WorkPlans         []*WorkPlanReference         `json:"workPlans,omitempty"`
}

type ScheduleSetRequest struct {
	OverrideAgentCount *int   `json:"overrideAgentCount,omitempty"`
	ScheduleSetId      string `json:"scheduleSetId"`
}

type ScheduleUploadProcessingResponse struct {
	OperationId *string             `json:"operationId,omitempty"`
	Result      *BuScheduleMetadata `json:"result,omitempty"`
	Status      *string             `json:"status,omitempty"`
}

type ScheduleVisibilityRange struct {
	EndBusinessUnitDate string `json:"endBusinessUnitDate"`
	EndDate             string `json:"endDate"`
}

type ScheduleVisibilitySettingsRequest struct {
	Enabled     *bool `json:"enabled,omitempty"`
	FutureWeeks *int  `json:"futureWeeks,omitempty"`
}

type ScheduleVisibilitySettingsResponse struct {
	Enabled     bool `json:"enabled"`
	FutureWeeks int  `json:"futureWeeks"`
}

type SchedulerMessageArgument struct {
	Type  *string `json:"type,omitempty"`
	Value *string `json:"value,omitempty"`
}

type SchedulerMessageSeverityCount struct {
	Count    *int    `json:"count,omitempty"`
	Severity *string `json:"severity,omitempty"`
}

type SchedulerMessageTypeSeverity struct {
	Severity *string `json:"severity,omitempty"`
	Type     *string `json:"type,omitempty"`
}

type SchedulingNoForecastOptionsRequest struct {
	ShiftLength *string `json:"shiftLength,omitempty"`
	ShiftStart  *string `json:"shiftStart,omitempty"`
}

type SchedulingOptionsRequest struct {
	ActivitySmoothingType     *string                             `json:"activitySmoothingType,omitempty"`
	InduceScheduleVariability *bool                               `json:"induceScheduleVariability,omitempty"`
	NoForecastOptions         *SchedulingNoForecastOptionsRequest `json:"noForecastOptions,omitempty"`
}

type SchedulingPeriod struct {
	EarliestStartDate string `json:"earliestStartDate"`
	LatestEndDate     string `json:"latestEndDate"`
}

type SchedulingPeriodBase struct {
	LatestEndDate string `json:"latestEndDate"`
}

type SchedulingProcessingError struct {
	Description       *string `json:"description,omitempty"`
	InternalErrorCode *string `json:"internalErrorCode,omitempty"`
}

type SchedulingSettingsRequest struct {
	DefaultShrinkagePercent            *float64                                   `json:"defaultShrinkagePercent,omitempty"`
	MaxOccupancyPercentForDeferredWork *int                                       `json:"maxOccupancyPercentForDeferredWork,omitempty"`
	MonthlyPlanningPeriod              *ValueWrapperMonthlyPlanningPeriodSettings `json:"monthlyPlanningPeriod,omitempty"`
	PlanningPeriod                     *ValueWrapperPlanningPeriodSettings        `json:"planningPeriod,omitempty"`
	ScheduleVisibility                 *ScheduleVisibilitySettingsRequest         `json:"scheduleVisibility,omitempty"`
	ShrinkageOverrides                 *ShrinkageOverrides                        `json:"shrinkageOverrides,omitempty"`
	StartDayOfWeekend                  *string                                    `json:"startDayOfWeekend,omitempty"`
}

type SchedulingSettingsResponse struct {
	DefaultShrinkagePercent            *float64                            `json:"defaultShrinkagePercent,omitempty"`
	MaxOccupancyPercentForDeferredWork *int                                `json:"maxOccupancyPercentForDeferredWork,omitempty"`
	MonthlyPlanningPeriod              *MonthlyPlanningPeriodSettings      `json:"monthlyPlanningPeriod,omitempty"`
	PlanningPeriod                     *PlanningPeriodSettings             `json:"planningPeriod,omitempty"`
	ScheduleVisibility                 *ScheduleVisibilitySettingsResponse `json:"scheduleVisibility"`
	ShrinkageOverrides                 *ShrinkageOverrides                 `json:"shrinkageOverrides,omitempty"`
	StartDayOfWeekend                  *string                             `json:"startDayOfWeekend,omitempty"`
}

type SchedulingStatusResponse struct {
	ErrorDetails        []*SchedulingProcessingError `json:"errorDetails,omitempty"`
	Id                  *string                      `json:"id,omitempty"`
	PercentComplete     *int                         `json:"percentComplete,omitempty"`
	SchedulingResultUri *string                      `json:"schedulingResultUri,omitempty"`
	Status              *string                      `json:"status,omitempty"`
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
	ReceivingScheduleId string   `json:"receivingScheduleId"`
	ReceivingShiftIds   []string `json:"receivingShiftIds,omitempty"`
}

type SearchShiftTradesResponse struct {
	DownloadUrl *string                     `json:"downloadUrl,omitempty"`
	Trades      []*SearchShiftTradeResponse `json:"trades,omitempty"`
}

type SearchUnmatchedShiftTradeListJobRequest struct {
	ManagementUnitIds []string                 `json:"managementUnitIds"`
	ReceivingSchedule *ReceivingScheduleLookup `json:"receivingSchedule"`
	ReceivingShiftIds []string                 `json:"receivingShiftIds,omitempty"`
	WeekDates         []string                 `json:"weekDates"`
}

type SearchUnmatchedShiftTradeListJobResponseItem struct {
	Trades []*SearchUnmatchedShiftTradeResponseItem `json:"trades"`
}

type SearchUnmatchedShiftTradeResponseItem struct {
	ReceivingShiftMatches []*ShiftTradeMatchResponseItem `json:"receivingShiftMatches"`
	Trade                 *ShiftTradeResponseItem        `json:"trade"`
}

type SecondaryPresence struct {
	Id      string  `json:"id"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type SecondaryPresenceLookupItem struct {
	LookupId          *string            `json:"lookupId,omitempty"`
	SecondaryPresence *SecondaryPresence `json:"secondaryPresence,omitempty"`
}

type SelfScheduleActivityMoveListItem struct {
	ActivityCode   *ActivityCodeReference `json:"activityCode"`
	Id             string                 `json:"id"`
	LengthMinutes  int                    `json:"lengthMinutes"`
	NewDate        string                 `json:"newDate"`
	Schedule       *BuScheduleReference   `json:"schedule"`
	SelfUri        *string                `json:"selfUri,omitempty"`
	ShiftId        string                 `json:"shiftId"`
	StartDate      string                 `json:"startDate"`
	State          string                 `json:"state"`
	WorkflowStatus *string                `json:"workflowStatus,omitempty"`
}

type SelfScheduleActivityMoveRequestItem struct {
	NewDate      string `json:"newDate"`
	OfferJobId   string `json:"offerJobId"`
	ReferenceKey string `json:"referenceKey"`
}

type SelfScheduleAgentManagementUnitSettings struct {
	Enabled                                    bool     `json:"enabled"`
	MinimumMinutesBeforeEarliestScheduleChange int      `json:"minimumMinutesBeforeEarliestScheduleChange"`
	MovableActivityCategories                  []string `json:"movableActivityCategories"`
	MovableActivityCodeIds                     []string `json:"movableActivityCodeIds"`
}

type SelfScheduleJob struct {
	ActivityMoves []*SelfScheduleActivityMoveListItem `json:"activityMoves,omitempty"`
	Error         *ErrorBody                          `json:"error,omitempty"`
	Id            string                              `json:"id"`
	SelfUri       *string                             `json:"selfUri,omitempty"`
	Status        string                              `json:"status"`
}

type SelfScheduleJobRequest struct {
	ActivityMoves []*SelfScheduleActivityMoveRequestItem `json:"activityMoves"`
}

type SelfScheduleManagementUnitSettings struct {
	CheckWorkPlanConstraints                   bool                        `json:"checkWorkPlanConstraints"`
	Enabled                                    bool                        `json:"enabled"`
	Metadata                                   *WfmVersionedEntityMetadata `json:"metadata"`
	MinimumMinutesBeforeEarliestScheduleChange int                         `json:"minimumMinutesBeforeEarliestScheduleChange"`
	MovableActivityCategories                  []string                    `json:"movableActivityCategories"`
	MovableActivityCodeIds                     []string                    `json:"movableActivityCodeIds"`
}

type SelfScheduleManagementUnitSettingsRequest struct {
	CheckWorkPlanConstraints                   *bool                       `json:"checkWorkPlanConstraints,omitempty"`
	Enabled                                    *bool                       `json:"enabled,omitempty"`
	Metadata                                   *WfmVersionedEntityMetadata `json:"metadata"`
	MinimumMinutesBeforeEarliestScheduleChange *int                        `json:"minimumMinutesBeforeEarliestScheduleChange,omitempty"`
	MovableActivityCategories                  *SetWrapperActivityCategory `json:"movableActivityCategories,omitempty"`
	MovableActivityCodeIds                     *SetWrapperString           `json:"movableActivityCodeIds,omitempty"`
}

type SelfScheduleOffersActivityMoveTemplate struct {
	ActivityCode        *ActivityCodeReference `json:"activityCode"`
	AlternateStartDates []string               `json:"alternateStartDates"`
	LengthMinutes       int                    `json:"lengthMinutes"`
	ReferenceKey        string                 `json:"referenceKey"`
	Schedule            *BuScheduleReference   `json:"schedule"`
	ShiftId             string                 `json:"shiftId"`
	StartDate           string                 `json:"startDate"`
}

type SelfScheduleOffersJob struct {
	DownloadResultTemplate *SelfScheduleOffersResultTemplate `json:"downloadResultTemplate,omitempty"`
	DownloadUrl            *string                           `json:"downloadUrl,omitempty"`
	Error                  *ErrorBody                        `json:"error,omitempty"`
	Id                     string                            `json:"id"`
	SelfUri                *string                           `json:"selfUri,omitempty"`
	Status                 string                            `json:"status"`
}

type SelfScheduleOffersJobRequest struct {
	Schedule *BuScheduleReference `json:"schedule"`
	ShiftId  string               `json:"shiftId"`
}

type SelfScheduleOffersResultTemplate struct {
	ActivityMoves []*SelfScheduleOffersActivityMoveTemplate `json:"activityMoves"`
}

type SelfScheduleQuery struct {
	ActivityMoves []*SelfScheduleActivityMoveListItem `json:"activityMoves"`
}

type ServiceGoalTemplate struct {
	AbandonRate          *BuAbandonRate                     `json:"abandonRate,omitempty"`
	AverageSpeedOfAnswer *BuAverageSpeedOfAnswer            `json:"averageSpeedOfAnswer,omitempty"`
	Id                   string                             `json:"id"`
	ImpactOverride       *ServiceGoalTemplateImpactOverride `json:"impactOverride,omitempty"`
	Metadata             *WfmVersionedEntityMetadata        `json:"metadata,omitempty"`
	Name                 *string                            `json:"name,omitempty"`
	SelfUri              *string                            `json:"selfUri,omitempty"`
	ServiceLevel         *BuServiceLevel                    `json:"serviceLevel,omitempty"`
}

type ServiceGoalTemplateImpactOverride struct {
	Enabled bool                          `json:"enabled"`
	Impact  *WfmServiceGoalImpactSettings `json:"impact"`
}

type ServiceGoalTemplateList struct {
	Entities []*ServiceGoalTemplate      `json:"entities,omitempty"`
	Metadata *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
}

type ServiceGoalTemplateReference struct {
	Id      string  `json:"id"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type SetTimeOffIntegrationStatusRequest struct {
	IntegrationStatus string `json:"integrationStatus"`
}

type SetTimeOffLimitValuesRequest struct {
	Metadata *WfmVersionedEntityMetadata `json:"metadata"`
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
	EffectiveWorkPlan   *ShiftSetEffectiveWorkPlan   `json:"effectiveWorkPlan"`
	Id                  string                       `json:"id"`
	Name                string                       `json:"name"`
	OverrideAgentCount  *int                         `json:"overrideAgentCount,omitempty"`
	Shifts              []*ScheduleBidScheduledShift `json:"shifts"`
	SuggestedAgentCount int                          `json:"suggestedAgentCount"`
}

type ShiftSetEffectiveWorkPlan struct {
	PositionInRotation *int    `json:"positionInRotation,omitempty"`
	WorkPlanId         *string `json:"workPlanId,omitempty"`
	WorkPlanRotationId *string `json:"workPlanRotationId,omitempty"`
}

type ShiftStartVariance struct {
	ApplicableDays               []string `json:"applicableDays"`
	MaxShiftStartVarianceMinutes int      `json:"maxShiftStartVarianceMinutes"`
}

type ShiftTradeActivityPreviewResponse struct {
	ActivityCodeId       *string `json:"activityCodeId,omitempty"`
	CountsAsPaidTime     *bool   `json:"countsAsPaidTime,omitempty"`
	ExternalActivityId   *string `json:"externalActivityId,omitempty"`
	ExternalActivityType *string `json:"externalActivityType,omitempty"`
	LengthMinutes        *int    `json:"lengthMinutes,omitempty"`
	PayableMinutes       *int    `json:"payableMinutes,omitempty"`
	StartDate            *string `json:"startDate,omitempty"`
}

type ShiftTradeActivityRule struct {
	Action                    string  `json:"action"`
	ActivityCategory          string  `json:"activityCategory"`
	ActivityCodeIdReplacement *string `json:"activityCodeIdReplacement,omitempty"`
}

type ShiftTradeAddTradeJobResponse struct {
	AddTradeResult *ShiftTradeResponseItem `json:"addTradeResult,omitempty"`
	DownloadUrl    *string                 `json:"downloadUrl,omitempty"`
	Error          *ErrorBody              `json:"error,omitempty"`
	Id             string                  `json:"id"`
	SelfUri        *string                 `json:"selfUri,omitempty"`
	Status         string                  `json:"status"`
	Type           string                  `json:"type"`
}

type ShiftTradeBulkUpdateTradeStateBuJobResponse struct {
	BulkUpdateTradeStatesResult *BulkUpdateShiftTradeStateResult `json:"bulkUpdateTradeStatesResult,omitempty"`
	DownloadUrl                 *string                          `json:"downloadUrl,omitempty"`
	Error                       *ErrorBody                       `json:"error,omitempty"`
	Id                          string                           `json:"id"`
	SelfUri                     *string                          `json:"selfUri,omitempty"`
	Status                      string                           `json:"status"`
	Type                        string                           `json:"type"`
}

type ShiftTradeEvaluateTradesBuJobResponse struct {
	DownloadUrl          *string                                `json:"downloadUrl,omitempty"`
	Error                *ErrorBody                             `json:"error,omitempty"`
	EvaluateTradesResult *EvaluateShiftTradeListJobResponseItem `json:"evaluateTradesResult,omitempty"`
	Id                   string                                 `json:"id"`
	SelfUri              *string                                `json:"selfUri,omitempty"`
	Status               string                                 `json:"status"`
	Type                 string                                 `json:"type"`
}

type ShiftTradeExternalActivityRule struct {
	Action                    string  `json:"action"`
	ActivityCodeIdReplacement *string `json:"activityCodeIdReplacement,omitempty"`
	ExternalActivityType      string  `json:"externalActivityType"`
}

type ShiftTradeInitiatingSideResponseItem struct {
	ManagementUnit *ManagementUnitReference           `json:"managementUnit"`
	ReviewNote     *string                            `json:"reviewNote,omitempty"`
	Schedule       *ScheduleReferenceWithBusinessUnit `json:"schedule"`
	Shift          *ShiftTradeShiftResponseItem       `json:"shift"`
	User           *UserReference                     `json:"user"`
}

type ShiftTradeListJobResponse struct {
	Entities []*ShiftTradeResponseItem `json:"entities,omitempty"`
}

type ShiftTradeListResponse struct {
	Entities []*ShiftTradeResponse `json:"entities,omitempty"`
}

type ShiftTradeMatchResponseItem struct {
	Preview  *ShiftTradePreviewResponse `json:"preview"`
	ShiftIds []string                   `json:"shiftIds"`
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
	PostTradeSchedulePaidMinutes *int                       `json:"postTradeSchedulePaidMinutes,omitempty"`
	PreTradeSchedulePaidMinutes  *int                       `json:"preTradeSchedulePaidMinutes,omitempty"`
	WeeklyMaximumPaidMinutes     *int                       `json:"weeklyMaximumPaidMinutes,omitempty"`
	WeeklyMinimumPaidMinutes     *int                       `json:"weeklyMinimumPaidMinutes,omitempty"`
}

type ShiftTradeMatchTradeJobResponse struct {
	DownloadUrl      *string                          `json:"downloadUrl,omitempty"`
	Error            *ErrorBody                       `json:"error,omitempty"`
	Id               string                           `json:"id"`
	MatchTradeResult *EvaluatedShiftTradeResponseItem `json:"matchTradeResult,omitempty"`
	SelfUri          *string                          `json:"selfUri,omitempty"`
	Status           string                           `json:"status"`
	Type             string                           `json:"type"`
}

type ShiftTradeMatchViolation struct {
	Params map[string]string `json:"params,omitempty"`
	Type   *string           `json:"type,omitempty"`
}

type ShiftTradeMatchesSummaryResponse struct {
	Entities []*WeekShiftTradeMatchesSummaryResponse `json:"entities,omitempty"`
}

type ShiftTradeNotification struct {
	InitiatingShiftDate *string        `json:"initiatingShiftDate,omitempty"`
	InitiatingUser      *UserReference `json:"initiatingUser,omitempty"`
	NewState            *string        `json:"newState,omitempty"`
	OneSided            *bool          `json:"oneSided,omitempty"`
	ReceivingShiftDate  *string        `json:"receivingShiftDate,omitempty"`
	ReceivingUser       *UserReference `json:"receivingUser,omitempty"`
	TradeId             *string        `json:"tradeId,omitempty"`
	WeekDate            *string        `json:"weekDate,omitempty"`
}

type ShiftTradePreviewResponse struct {
	Activities []*ShiftTradeActivityPreviewResponse `json:"activities,omitempty"`
}

type ShiftTradeQueryAgentTradesJobResponse struct {
	DownloadUrl            *string                    `json:"downloadUrl,omitempty"`
	Error                  *ErrorBody                 `json:"error,omitempty"`
	Id                     string                     `json:"id"`
	QueryAgentTradesResult *ShiftTradeListJobResponse `json:"queryAgentTradesResult,omitempty"`
	SelfUri                *string                    `json:"selfUri,omitempty"`
	Status                 string                     `json:"status"`
	Type                   string                     `json:"type"`
}

type ShiftTradeQueryTradesBuJobResponse struct {
	DownloadUrl       *string                    `json:"downloadUrl,omitempty"`
	Error             *ErrorBody                 `json:"error,omitempty"`
	Id                string                     `json:"id"`
	QueryTradesResult *ShiftTradeListJobResponse `json:"queryTradesResult,omitempty"`
	SelfUri           *string                    `json:"selfUri,omitempty"`
	Status            string                     `json:"status"`
	Type              string                     `json:"type"`
}

type ShiftTradeQueryWeekSummariesBuJobResponse struct {
	DownloadUrl              *string                              `json:"downloadUrl,omitempty"`
	Error                    *ErrorBody                           `json:"error,omitempty"`
	Id                       string                               `json:"id"`
	QueryWeekSummariesResult *QueryWeekSummaryListJobResponseItem `json:"queryWeekSummariesResult,omitempty"`
	SelfUri                  *string                              `json:"selfUri,omitempty"`
	Status                   string                               `json:"status"`
	Type                     string                               `json:"type"`
}

type ShiftTradeReceivingSideResponseItem struct {
	Shift *ShiftTradeShiftResponseItem `json:"shift,omitempty"`
	User  *UserReference               `json:"user"`
}

type ShiftTradeResponse struct {
	AcceptableIntervals  []string                       `json:"acceptableIntervals,omitempty"`
	Expiration           *string                        `json:"expiration,omitempty"`
	Id                   *string                        `json:"id,omitempty"`
	InitiatingShiftEnd   *string                        `json:"initiatingShiftEnd,omitempty"`
	InitiatingShiftId    *string                        `json:"initiatingShiftId,omitempty"`
	InitiatingShiftStart *string                        `json:"initiatingShiftStart,omitempty"`
	InitiatingUser       *UserReference                 `json:"initiatingUser,omitempty"`
	Metadata             *WfmVersionedEntityMetadata    `json:"metadata,omitempty"`
	OneSided             *bool                          `json:"oneSided,omitempty"`
	ReceivingShiftEnd    *string                        `json:"receivingShiftEnd,omitempty"`
	ReceivingShiftId     *string                        `json:"receivingShiftId,omitempty"`
	ReceivingShiftStart  *string                        `json:"receivingShiftStart,omitempty"`
	ReceivingUser        *UserReference                 `json:"receivingUser,omitempty"`
	ReceivingWeekDate    *string                        `json:"receivingWeekDate,omitempty"`
	ReviewedBy           *UserReference                 `json:"reviewedBy,omitempty"`
	ReviewedDate         *string                        `json:"reviewedDate,omitempty"`
	Schedule             *BuScheduleReferenceForMuRoute `json:"schedule,omitempty"`
	State                *string                        `json:"state,omitempty"`
	WeekDate             *string                        `json:"weekDate,omitempty"`
}

type ShiftTradeResponseItem struct {
	AcceptableIntervals []*RequiredDateRange                  `json:"acceptableIntervals"`
	ExpirationDate      *string                               `json:"expirationDate,omitempty"`
	Id                  string                                `json:"id"`
	Initiating          *ShiftTradeInitiatingSideResponseItem `json:"initiating"`
	Metadata            *WfmVersionedEntityMetadata           `json:"metadata"`
	OneSided            bool                                  `json:"oneSided"`
	Receiving           *ShiftTradeReceivingSideResponseItem  `json:"receiving,omitempty"`
	ReviewedBy          *UserReference                        `json:"reviewedBy,omitempty"`
	ReviewedDate        *string                               `json:"reviewedDate,omitempty"`
	State               string                                `json:"state"`
	Target              *ShiftTradeTargetResponseItem         `json:"target,omitempty"`
}

type ShiftTradeSearchUnmatchedTradesBuJobResponse struct {
	DownloadUrl                 *string                                       `json:"downloadUrl,omitempty"`
	Error                       *ErrorBody                                    `json:"error,omitempty"`
	Id                          string                                        `json:"id"`
	SearchUnmatchedTradesResult *SearchUnmatchedShiftTradeListJobResponseItem `json:"searchUnmatchedTradesResult,omitempty"`
	SelfUri                     *string                                       `json:"selfUri,omitempty"`
	Status                      string                                        `json:"status"`
	Type                        string                                        `json:"type"`
}

type ShiftTradeSettings struct {
	ActivityCategoryRules                           []*ShiftTradeActivityRule         `json:"activityCategoryRules,omitempty"`
	AllowDirectTrades                               *bool                             `json:"allowDirectTrades,omitempty"`
	AutoReview                                      *bool                             `json:"autoReview,omitempty"`
	Enabled                                         *bool                             `json:"enabled,omitempty"`
	ExternalActivityRuleIgnoresActivityCategoryRule *bool                             `json:"externalActivityRuleIgnoresActivityCategoryRule,omitempty"`
	ExternalActivityRules                           []*ShiftTradeExternalActivityRule `json:"externalActivityRules,omitempty"`
	MaxTradeSpanWeeks                               *int                              `json:"maxTradeSpanWeeks,omitempty"`
	MaxTradesPerAgentPerWeek                        *int                              `json:"maxTradesPerAgentPerWeek,omitempty"`
	MinHoursInFuture                                *int                              `json:"minHoursInFuture,omitempty"`
	MinMinutesBetweenShifts                         *int                              `json:"minMinutesBetweenShifts,omitempty"`
	MinMinutesBetweenShiftsViolations               *string                           `json:"minMinutesBetweenShiftsViolations,omitempty"`
	OneSided                                        *string                           `json:"oneSided,omitempty"`
	PlanningPeriodMaxPaidViolations                 *string                           `json:"planningPeriodMaxPaidViolations,omitempty"`
	PlanningPeriodMinPaidViolations                 *string                           `json:"planningPeriodMinPaidViolations,omitempty"`
	RequiresMatchingLanguages                       *bool                             `json:"requiresMatchingLanguages,omitempty"`
	RequiresMatchingPlanningGroups                  *bool                             `json:"requiresMatchingPlanningGroups,omitempty"`
	RequiresMatchingQueues                          *bool                             `json:"requiresMatchingQueues,omitempty"`
	RequiresMatchingSkills                          *bool                             `json:"requiresMatchingSkills,omitempty"`
	UnequalPaid                                     *string                           `json:"unequalPaid,omitempty"`
	WeeklyMaxPaidViolations                         *string                           `json:"weeklyMaxPaidViolations,omitempty"`
	WeeklyMinPaidViolations                         *string                           `json:"weeklyMinPaidViolations,omitempty"`
}

type ShiftTradeShiftResponseItem struct {
	EndDate   string `json:"endDate"`
	Id        string `json:"id"`
	StartDate string `json:"startDate"`
	WeekDate  string `json:"weekDate"`
}

type ShiftTradeTargetRequestItem struct {
	UserId *string `json:"userId,omitempty"`
}

type ShiftTradeTargetResponseItem struct {
	User *UserReference `json:"user,omitempty"`
}

type ShiftTradeUpdateTradeJobResponse struct {
	DownloadUrl       *string                 `json:"downloadUrl,omitempty"`
	Error             *ErrorBody              `json:"error,omitempty"`
	Id                string                  `json:"id"`
	SelfUri           *string                 `json:"selfUri,omitempty"`
	Status            string                  `json:"status"`
	Type              string                  `json:"type"`
	UpdateTradeResult *ShiftTradeResponseItem `json:"updateTradeResult,omitempty"`
}

type ShiftTradeUpdateTradeStateJobResponse struct {
	DownloadUrl            *string                              `json:"downloadUrl,omitempty"`
	Error                  *ErrorBody                           `json:"error,omitempty"`
	Id                     string                               `json:"id"`
	SelfUri                *string                              `json:"selfUri,omitempty"`
	Status                 string                               `json:"status"`
	Type                   string                               `json:"type"`
	UpdateTradeStateResult *BulkUpdateShiftTradeStateResultItem `json:"updateTradeStateResult,omitempty"`
}

type ShiftTradeWeekSummaryResponseItem struct {
	CrossWeekReceivingMatchedCount int    `json:"crossWeekReceivingMatchedCount"`
	InitiatingMatchedCount         int    `json:"initiatingMatchedCount"`
	WeekDate                       string `json:"weekDate"`
}

type ShortTermForecastReference struct {
	Description *string `json:"description,omitempty"`
	Id          string  `json:"id"`
	SelfUri     *string `json:"selfUri,omitempty"`
	WeekDate    string  `json:"weekDate"`
}

type ShortTermForecastingSettings struct {
	DefaultHistoryWeeks *int `json:"defaultHistoryWeeks,omitempty"`
}

type ShrinkageOverride struct {
	IntervalIndex    int      `json:"intervalIndex"`
	ShrinkagePercent *float64 `json:"shrinkagePercent,omitempty"`
}

type ShrinkageOverrides struct {
	Clear  *bool                `json:"clear,omitempty"`
	Values []*ShrinkageOverride `json:"values,omitempty"`
}

type SourcePlanningGroupRequest struct {
	Id       string                      `json:"id"`
	Metadata *WfmVersionedEntityMetadata `json:"metadata"`
}

type StaffingGroupAllocation struct {
	AttritionFullTimeEquivalentCount            []float64 `json:"attritionFullTimeEquivalentCount,omitempty"`
	AttritionPercentages                        []float64 `json:"attritionPercentages"`
	BaseStartingFullTimeEquivalentCount         []float64 `json:"baseStartingFullTimeEquivalentCount,omitempty"`
	EndOfMonthPlannedFullTimeEquivalentCount    []float64 `json:"endOfMonthPlannedFullTimeEquivalentCount,omitempty"`
	ExtraTimeUnderTimeFullTimeEquivalentCount   []float64 `json:"extraTimeUnderTimeFullTimeEquivalentCount,omitempty"`
	NetFullTimeEquivalentCount                  []float64 `json:"netFullTimeEquivalentCount,omitempty"`
	NewHiresFullTimeEquivalentCount             []float64 `json:"newHiresFullTimeEquivalentCount,omitempty"`
	PlanningGroupIds                            []string  `json:"planningGroupIds,omitempty"`
	ShrinkageFullTimeEquivalentCount            []float64 `json:"shrinkageFullTimeEquivalentCount,omitempty"`
	ShrinkagePercentages                        []float64 `json:"shrinkagePercentages"`
	StaffingGroupId                             string    `json:"staffingGroupId"`
	StaffingGroupPlannedFullTimeEquivalentCount []float64 `json:"staffingGroupPlannedFullTimeEquivalentCount,omitempty"`
	StartingWeeklyFullTimeEquivalentCount       float64   `json:"startingWeeklyFullTimeEquivalentCount"`
	TransfersFullTimeEquivalentCount            []float64 `json:"transfersFullTimeEquivalentCount,omitempty"`
}

type StaffingGroupAllocationsResponseTemplate struct {
	CapacityPlanMetricsSummary *CapacityPlanMetricsSummary                `json:"capacityPlanMetricsSummary,omitempty"`
	Months                     []string                                   `json:"months,omitempty"`
	PlanningGroupAllocations   []*CapacityPlanningPlanningGroupAllocation `json:"planningGroupAllocations,omitempty"`
	StaffingGroupAllocations   []*StaffingGroupAllocation                 `json:"staffingGroupAllocations"`
}

type StaffingGroupFullTimeEquivalentContribution struct {
	PlannedFullTimeEquivalentContribution []float64 `json:"plannedFullTimeEquivalentContribution"`
	StaffingGroupId                       string    `json:"staffingGroupId"`
}

type StaffingGroupListing struct {
	DownloadUrl *string                  `json:"downloadUrl,omitempty"`
	Entities    []*StaffingGroupResponse `json:"entities,omitempty"`
}

type StaffingGroupMetricChangeResponse struct {
	CreatedBy                   *UserReference               `json:"createdBy"`
	CreatedDate                 string                       `json:"createdDate"`
	Metric                      string                       `json:"metric"`
	Notes                       *string                      `json:"notes,omitempty"`
	NumberOfWeeks               int                          `json:"numberOfWeeks"`
	StaffingGroups              []*StaffingGroupReference    `json:"staffingGroups"`
	TransfersFullTimeEquivalent *TransfersFullTimeEquivalent `json:"transfersFullTimeEquivalent,omitempty"`
	Value                       float64                      `json:"value"`
	WeekStartNumber             int                          `json:"weekStartNumber"`
}

type StaffingGroupReference struct {
	Id      string  `json:"id"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type StaffingGroupResponse struct {
	Id             string                      `json:"id"`
	ManagementUnit *ManagementUnitReference    `json:"managementUnit,omitempty"`
	Metadata       *WfmVersionedEntityMetadata `json:"metadata"`
	Name           string                      `json:"name"`
	PlanningGroups []*PlanningGroupReference   `json:"planningGroups,omitempty"`
	SelfUri        *string                     `json:"selfUri,omitempty"`
	Users          []*UserReference            `json:"users,omitempty"`
}

type StaffingRequirementResultResponseTemplate struct {
	RequirementResults []*PlanningGroupRequirementOutput `json:"requirementResults"`
}

type StaffingRequirementsPlanningGroupData struct {
	EffectiveStaffPerInterval       []float64 `json:"effectiveStaffPerInterval,omitempty"`
	MinimumStaffPerInterval         []float64 `json:"minimumStaffPerInterval,omitempty"`
	PlanningGroupId                 string    `json:"planningGroupId"`
	StaffingRequirementsPerInterval []float64 `json:"staffingRequirementsPerInterval"`
}

type TargetUnavailableTime struct {
	Id string `json:"id"`
}

type TeamReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type TimeOffBalanceJobReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
	Status  *string `json:"status,omitempty"`
}

type TimeOffBalanceJobResponse struct {
	Entities []*TimeOffBalanceResponse `json:"entities,omitempty"`
	Status   *string                   `json:"status,omitempty"`
}

type TimeOffBalanceRequest struct {
	ActivityCodeIds []string          `json:"activityCodeIds"`
	DateRanges      []*LocalDateRange `json:"dateRanges,omitempty"`
}

type TimeOffBalanceResponse struct {
	ActivityCodeId             string  `json:"activityCodeId"`
	BalanceMinutesPerDay       []int   `json:"balanceMinutesPerDay,omitempty"`
	HrisTimeOffTypeId          string  `json:"hrisTimeOffTypeId"`
	HrisTimeOffTypeSecondaryId *string `json:"hrisTimeOffTypeSecondaryId,omitempty"`
	StartDate                  *string `json:"startDate,omitempty"`
}

type TimeOffBalancesResponse struct {
	Entities []*TimeOffBalanceResponse   `json:"entities,omitempty"`
	Job      *TimeOffBalanceJobReference `json:"job,omitempty"`
}

type TimeOffIntegrationStatusResponse struct {
	IntegrationStatus string                   `json:"integrationStatus"`
	TimeOffRequest    *TimeOffRequestReference `json:"timeOffRequest"`
}

type TimeOffIntegrationStatusResponseListing struct {
	Entities []*TimeOffIntegrationStatusResponse `json:"entities,omitempty"`
}

type TimeOffLimit struct {
	DefaultLimitMinutes *int                        `json:"defaultLimitMinutes,omitempty"`
	Granularity         *string                     `json:"granularity,omitempty"`
	Id                  string                      `json:"id"`
	Metadata            *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	SelfUri             *string                     `json:"selfUri,omitempty"`
}

type TimeOffLimitListing struct {
	Entities []*TimeOffLimit `json:"entities,omitempty"`
}

type TimeOffLimitRange struct {
	Granularity             string `json:"granularity"`
	LimitMinutesPerInterval []int  `json:"limitMinutesPerInterval"`
	StartDate               string `json:"startDate"`
}

type TimeOffLimitReference struct {
	Id      string  `json:"id"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type TimeOffLimitValueRange struct {
	AllocatedMinutesPerInterval   []int                       `json:"allocatedMinutesPerInterval,omitempty"`
	Granularity                   string                      `json:"granularity"`
	LimitMinutesPerInterval       []int                       `json:"limitMinutesPerInterval,omitempty"`
	Metadata                      *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	StartDate                     string                      `json:"startDate"`
	TimeOffLimit                  *TimeOffLimitReference      `json:"timeOffLimit,omitempty"`
	WaitlistedMinutesPerInterval  []int                       `json:"waitlistedMinutesPerInterval,omitempty"`
	WaitlistedRequestsPerInterval []int                       `json:"waitlistedRequestsPerInterval,omitempty"`
}

type TimeOffLimitValues struct {
	AllocatedMinutes   []int `json:"allocatedMinutes"`
	LimitMinutes       []int `json:"limitMinutes"`
	WaitlistedMinutes  []int `json:"waitlistedMinutes"`
	WaitlistedRequests []int `json:"waitlistedRequests"`
}

type TimeOffPlan struct {
	Active                              *bool                       `json:"active,omitempty"`
	ActivityCodeIds                     []string                    `json:"activityCodeIds,omitempty"`
	AutoApprovalRule                    *string                     `json:"autoApprovalRule,omitempty"`
	DaysBeforeStartToExpireFromWaitlist *int                        `json:"daysBeforeStartToExpireFromWaitlist,omitempty"`
	HrisTimeOffType                     *HrisTimeOffType            `json:"hrisTimeOffType,omitempty"`
	Id                                  string                      `json:"id"`
	Metadata                            *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	Name                                *string                     `json:"name,omitempty"`
	SelfUri                             *string                     `json:"selfUri,omitempty"`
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
	ManagementUnit *ManagementUnitReference  `json:"managementUnit"`
	StaffingGroups []*StaffingGroupReference `json:"staffingGroups,omitempty"`
}

type TimeOffRequestBulkEvaluateResult struct {
	Entities       []*TimeOffRequestBulkEvaluateTemplateItem `json:"entities,omitempty"`
	ManagementUnit *ManagementUnitReference                  `json:"managementUnit"`
}

type TimeOffRequestBulkEvaluateTemplateItem struct {
	Id               string                      `json:"id"`
	Metadata         *WfmVersionedEntityMetadata `json:"metadata"`
	ProcessingStatus string                      `json:"processingStatus"`
	SelfUri          *string                     `json:"selfUri,omitempty"`
	Status           string                      `json:"status"`
	Substatus        *string                     `json:"substatus,omitempty"`
	User             *UserReference              `json:"user"`
}

type TimeOffRequestList struct {
	Id              *string                   `json:"id,omitempty"`
	Name            *string                   `json:"name,omitempty"`
	SelfUri         *string                   `json:"selfUri,omitempty"`
	TimeOffRequests []*TimeOffRequestResponse `json:"timeOffRequests,omitempty"`
}

type TimeOffRequestListItem struct {
	ActivityCodeId                    string                      `json:"activityCodeId"`
	DailyDurationMinutes              int                         `json:"dailyDurationMinutes"`
	DurationMinutes                   []int                       `json:"durationMinutes"`
	FullDayEarliestStartOffsetMinutes []int                       `json:"fullDayEarliestStartOffsetMinutes"`
	FullDayLatestEndOffsetMinutes     []int                       `json:"fullDayLatestEndOffsetMinutes"`
	FullDayManagementUnitDates        []string                    `json:"fullDayManagementUnitDates"`
	Id                                string                      `json:"id"`
	IsFullDayRequest                  bool                        `json:"isFullDayRequest"`
	MarkedAsRead                      *bool                       `json:"markedAsRead,omitempty"`
	Metadata                          *WfmVersionedEntityMetadata `json:"metadata"`
	Notes                             string                      `json:"notes"`
	Paid                              *bool                       `json:"paid,omitempty"`
	PartialDayStartDateTimes          []string                    `json:"partialDayStartDateTimes"`
	PayableMinutes                    []int                       `json:"payableMinutes"`
	ReviewedBy                        *UserReference              `json:"reviewedBy,omitempty"`
	ReviewedDate                      *string                     `json:"reviewedDate,omitempty"`
	SelfUri                           *string                     `json:"selfUri,omitempty"`
	Status                            string                      `json:"status"`
	SubmittedBy                       *UserReference              `json:"submittedBy"`
	SubmittedDate                     string                      `json:"submittedDate"`
	Substatus                         *string                     `json:"substatus,omitempty"`
	SyncVersion                       int                         `json:"syncVersion"`
	User                              *UserReference              `json:"user"`
}

type TimeOffRequestListing struct {
	DownloadUrl *string                   `json:"downloadUrl,omitempty"`
	Entities    []*TimeOffRequestListItem `json:"entities"`
}

type TimeOffRequestLookup struct {
	TimeOffRequestId string `json:"timeOffRequestId"`
	UserId           string `json:"userId"`
}

type TimeOffRequestNotification struct {
	FullDayManagementUnitDates []string       `json:"fullDayManagementUnitDates,omitempty"`
	IsFullDayRequest           *bool          `json:"isFullDayRequest,omitempty"`
	PartialDayStartDateTimes   []string       `json:"partialDayStartDateTimes,omitempty"`
	Status                     *string        `json:"status,omitempty"`
	TimeOffRequestId           *string        `json:"timeOffRequestId,omitempty"`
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
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type TimeOffRequestResponse struct {
	ActivityCodeId                    string                      `json:"activityCodeId"`
	DailyDurationMinutes              int                         `json:"dailyDurationMinutes"`
	DurationMinutes                   []int                       `json:"durationMinutes"`
	FullDayEarliestStartOffsetMinutes []int                       `json:"fullDayEarliestStartOffsetMinutes"`
	FullDayLatestEndOffsetMinutes     []int                       `json:"fullDayLatestEndOffsetMinutes"`
	FullDayManagementUnitDates        []string                    `json:"fullDayManagementUnitDates"`
	Id                                string                      `json:"id"`
	IsFullDayRequest                  bool                        `json:"isFullDayRequest"`
	MarkedAsRead                      *bool                       `json:"markedAsRead,omitempty"`
	Metadata                          *WfmVersionedEntityMetadata `json:"metadata"`
	ModifiedBy                        *UserReference              `json:"modifiedBy,omitempty"`
	ModifiedDate                      *string                     `json:"modifiedDate,omitempty"`
	Notes                             string                      `json:"notes"`
	Paid                              *bool                       `json:"paid,omitempty"`
	PartialDayStartDateTimes          []string                    `json:"partialDayStartDateTimes"`
	PayableMinutes                    []int                       `json:"payableMinutes"`
	ReviewedBy                        *UserReference              `json:"reviewedBy,omitempty"`
	ReviewedDate                      *string                     `json:"reviewedDate,omitempty"`
	SelfUri                           *string                     `json:"selfUri,omitempty"`
	Status                            string                      `json:"status"`
	SubmittedBy                       *UserReference              `json:"submittedBy"`
	SubmittedDate                     string                      `json:"submittedDate"`
	Substatus                         *string                     `json:"substatus,omitempty"`
	SyncVersion                       int                         `json:"syncVersion"`
	User                              *UserReference              `json:"user"`
}

type TimeOffSettingsRequest struct {
	SubmissionEarliestDaysFromNow *int                   `json:"submissionEarliestDaysFromNow,omitempty"`
	SubmissionLatestDate          *ValueWrapperLocalDate `json:"submissionLatestDate,omitempty"`
	SubmissionLatestDaysFromNow   *int                   `json:"submissionLatestDaysFromNow,omitempty"`
	SubmissionRangeEnforced       *bool                  `json:"submissionRangeEnforced,omitempty"`
	SubmissionRangeType           *string                `json:"submissionRangeType,omitempty"`
}

type TimeOffSettingsResponse struct {
	SubmissionEarliestDaysFromNow *int    `json:"submissionEarliestDaysFromNow,omitempty"`
	SubmissionLatestDate          *string `json:"submissionLatestDate,omitempty"`
	SubmissionLatestDaysFromNow   *int    `json:"submissionLatestDaysFromNow,omitempty"`
	SubmissionRangeEnforced       *bool   `json:"submissionRangeEnforced,omitempty"`
	SubmissionRangeType           *string `json:"submissionRangeType,omitempty"`
}

type TransfersFullTimeEquivalent struct {
	DestinationStaffingGroupId *string `json:"destinationStaffingGroupId,omitempty"`
	TransferType               *string `json:"transferType,omitempty"`
}

type UnavailableTime struct {
	Id       *string      `json:"id,omitempty"`
	Notes    *string      `json:"notes,omitempty"`
	TimeSpan *WfmTimeSpan `json:"timeSpan"`
}

type UnavailableTimeListing struct {
	Entities []*UnavailableTime `json:"entities,omitempty"`
}

type UnavailableTimesManagementUnitSettings struct {
	Enabled        bool                     `json:"enabled"`
	ManagementUnit *ManagementUnitReference `json:"managementUnit"`
}

type UnavailableTimesValidationResult struct {
	InvalidWorkPlans                    []*WorkPlanReference                 `json:"invalidWorkPlans"`
	Valid                               bool                                 `json:"valid"`
	WorkPlanConstraintsViolationMessage *WorkPlanConstraintsViolationMessage `json:"workPlanConstraintsViolationMessage,omitempty"`
}

type UnavailableTimesViolationMessageArgument struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type UpdateActivityCodeRequest struct {
	AgentTimeOffSelectable *bool                          `json:"agentTimeOffSelectable,omitempty"`
	Category               *string                        `json:"category,omitempty"`
	CountsAsPaidTime       *bool                          `json:"countsAsPaidTime,omitempty"`
	CountsAsWorkTime       *bool                          `json:"countsAsWorkTime,omitempty"`
	CountsTowardShrinkage  *bool                          `json:"countsTowardShrinkage,omitempty"`
	Interruptible          *bool                          `json:"interruptible,omitempty"`
	LengthInMinutes        *int                           `json:"lengthInMinutes,omitempty"`
	Metadata               *WfmVersionedEntityMetadata    `json:"metadata"`
	Name                   *string                        `json:"name,omitempty"`
	PlannedShrinkage       *bool                          `json:"plannedShrinkage,omitempty"`
	PlanningGroupIds       *ListWrapperString             `json:"planningGroupIds,omitempty"`
	SecondaryPresences     *ListWrapperSecondaryPresence  `json:"secondaryPresences,omitempty"`
	Style                  *ValueWrapperActivityCodeStyle `json:"style,omitempty"`
}

type UpdateActivityPlanRequest struct {
	ActivityCodeId             *string                                             `json:"activityCodeId,omitempty"`
	AttendeesSearchRule        *ValueWrapperUserSearchRule                         `json:"attendeesSearchRule,omitempty"`
	CountsAsPaidTime           *bool                                               `json:"countsAsPaidTime,omitempty"`
	Description                *string                                             `json:"description,omitempty"`
	FacilitatorsSearchRule     *ValueWrapperUserSearchRule                         `json:"facilitatorsSearchRule,omitempty"`
	FixedAvailability          *ListWrapperFixedAvailability                       `json:"fixedAvailability,omitempty"`
	GroupSettings              *ValueWrapperGroupSettings                          `json:"groupSettings,omitempty"`
	LengthMinutes              *int                                                `json:"lengthMinutes,omitempty"`
	Name                       *string                                             `json:"name,omitempty"`
	OptimizationObjective      *string                                             `json:"optimizationObjective,omitempty"`
	RecurrenceSettings         *RecurrenceSettingsBase                             `json:"recurrenceSettings,omitempty"`
	ServiceGoalImpactOverrides *ValueWrapperActivityPlanServiceGoalImpactOverrides `json:"serviceGoalImpactOverrides,omitempty"`
	State                      *string                                             `json:"state,omitempty"`
	TransitionTimeMinutes      *int                                                `json:"transitionTimeMinutes,omitempty"`
	Type                       *string                                             `json:"type,omitempty"`
}

type UpdateAdherenceAdjustmentAdminRequest struct {
	LengthMinutes  *int                        `json:"lengthMinutes,omitempty"`
	Metadata       *WfmVersionedEntityMetadata `json:"metadata"`
	ReasonCodeId   *string                     `json:"reasonCodeId,omitempty"`
	ReviewerNotes  *string                     `json:"reviewerNotes,omitempty"`
	StartDate      *string                     `json:"startDate,omitempty"`
	Status         *string                     `json:"status,omitempty"`
	SubmitterNotes *string                     `json:"submitterNotes,omitempty"`
}

type UpdateAdherenceAdjustmentAgentRequest struct {
	LengthMinutes  *int                        `json:"lengthMinutes,omitempty"`
	Metadata       *WfmVersionedEntityMetadata `json:"metadata"`
	ReasonCodeId   *string                     `json:"reasonCodeId,omitempty"`
	StartDate      *string                     `json:"startDate,omitempty"`
	SubmitterNotes *string                     `json:"submitterNotes,omitempty"`
}

type UpdateAdherenceAdjustmentsBulkItem struct {
	Id            *string                     `json:"id,omitempty"`
	Metadata      *WfmVersionedEntityMetadata `json:"metadata"`
	ReviewerNotes *string                     `json:"reviewerNotes,omitempty"`
	Status        *string                     `json:"status,omitempty"`
}

type UpdateAdherenceAdjustmentsBulkRequest struct {
	Adjustments []*UpdateAdherenceAdjustmentsBulkItem `json:"adjustments"`
}

type UpdateAdherenceAdjustmentsReasonCodeRequest struct {
	Metadata *WfmVersionedEntityMetadata `json:"metadata"`
	Name     *string                     `json:"name,omitempty"`
	State    *string                     `json:"state,omitempty"`
}

type UpdateAdherenceAdjustmentsReasonCodesBulkItem struct {
	Id       string                      `json:"id"`
	Metadata *WfmVersionedEntityMetadata `json:"metadata"`
	Name     *string                     `json:"name,omitempty"`
	State    *string                     `json:"state,omitempty"`
}

type UpdateAdherenceAdjustmentsReasonCodesBulkRequest struct {
	ReasonCodes []*UpdateAdherenceAdjustmentsReasonCodesBulkItem `json:"reasonCodes"`
}

type UpdateAdherenceExplanationStatusRequest struct {
	Status *string `json:"status,omitempty"`
}

type UpdateAgentScheduleBiddingPreference struct {
	AgentScheduleBidPreferences []*AgentScheduleBiddingPreferencePriority `json:"agentScheduleBidPreferences"`
	Submitted                   bool                                      `json:"submitted"`
}

type UpdateAgentWorkPlanBiddingPreference struct {
	AgentWorkPlanBidPreferences []*AgentWorkPlanBiddingPreferenceRequest `json:"agentWorkPlanBidPreferences"`
	Submitted                   bool                                     `json:"submitted"`
}

type UpdateAlternativeShiftBuSettingsRequest struct {
	EnabledGranularities       *ListWrapperAlternativeShiftBuSettingsGranularity      `json:"enabledGranularities,omitempty"`
	Metadata                   *WfmVersionedEntityMetadata                            `json:"metadata"`
	MinMinutesBeforeStartTime  *int                                                   `json:"minMinutesBeforeStartTime,omitempty"`
	RetainedActivityCategories *ListWrapperAlternativeShiftBuSettingsActivityCategory `json:"retainedActivityCategories,omitempty"`
}

type UpdateBuAdherenceAdjustmentsSettingsRequest struct {
	Metadata                      *WfmVersionedEntityMetadata `json:"metadata"`
	SubmissionRangeConstraintDays *int                        `json:"submissionRangeConstraintDays,omitempty"`
}

type UpdateBusinessUnitRequest struct {
	DivisionId *string                            `json:"divisionId,omitempty"`
	Name       *string                            `json:"name,omitempty"`
	Settings   *UpdateBusinessUnitSettingsRequest `json:"settings,omitempty"`
}

type UpdateBusinessUnitSettingsRequest struct {
	Coaching             *BuActivitySettingsRequest      `json:"coaching,omitempty"`
	Learning             *BuActivitySettingsRequest      `json:"learning,omitempty"`
	Metadata             *WfmVersionedEntityMetadata     `json:"metadata"`
	Notifications        *BuNotificationSettingsRequest  `json:"notifications,omitempty"`
	Scheduling           *BuSchedulingSettingsRequest    `json:"scheduling,omitempty"`
	ShortTermForecasting *BuShortTermForecastingSettings `json:"shortTermForecasting,omitempty"`
	StartDayOfWeek       *string                         `json:"startDayOfWeek,omitempty"`
	TimeZone             *string                         `json:"timeZone,omitempty"`
}

type UpdateCapacityPlanRequest struct {
	Description                                    *string                                          `json:"description,omitempty"`
	EndBusinessUnitDate                            *string                                          `json:"endBusinessUnitDate,omitempty"`
	Forecast                                       *ValueWrapperBuShortTermForecastReference        `json:"forecast,omitempty"`
	FullTimeEquivalentWeeklyHours                  *float64                                         `json:"fullTimeEquivalentWeeklyHours,omitempty"`
	ImportedForecast                               *ValueWrapperCapacityPlanImportedForecastRequest `json:"importedForecast,omitempty"`
	Metadata                                       *CapacityPlanMetadata                            `json:"metadata"`
	Name                                           *string                                          `json:"name,omitempty"`
	StartBusinessUnitDate                          *string                                          `json:"startBusinessUnitDate,omitempty"`
	UseLatestPlanningGroupStaffingGroupAssociation *bool                                            `json:"useLatestPlanningGroupStaffingGroupAssociation,omitempty"`
}

type UpdateEvaluateTimeOffJobStatus struct {
	Status string `json:"status"`
}

type UpdateManagementUnitRequest struct {
	DivisionId *string                        `json:"divisionId,omitempty"`
	Name       *string                        `json:"name,omitempty"`
	Settings   *ManagementUnitSettingsRequest `json:"settings,omitempty"`
}

type UpdateManagementUnitsSettingsRequest struct {
	Enabled *bool `json:"enabled,omitempty"`
}

type UpdateMuAgentRequest struct {
	Schedulable *bool  `json:"schedulable,omitempty"`
	UserId      string `json:"userId"`
}

type UpdateMuAgentWorkPlanFailureResponse struct {
	Failure            string         `json:"failure"`
	NotFoundWorkPlanId *string        `json:"notFoundWorkPlanId,omitempty"`
	User               *UserReference `json:"user"`
}

type UpdateMuAgentWorkPlanRequest struct {
	UserId            string                                              `json:"userId"`
	WorkPlanId        *ValueWrapperString                                 `json:"workPlanId,omitempty"`
	WorkPlanOverrides *WorkPlanOverrideListWrapperWorkPlanOverrideRequest `json:"workPlanOverrides,omitempty"`
}

type UpdateMuAgentWorkPlansBatchRequest struct {
	Entities []*UpdateMuAgentWorkPlanRequest `json:"entities,omitempty"`
}

type UpdateMuAgentWorkPlansBatchResponse struct {
	Failures []*UpdateMuAgentWorkPlanFailureResponse `json:"failures"`
}

type UpdateMuAgentsRequest struct {
	Entities []*UpdateMuAgentRequest `json:"entities,omitempty"`
}

type UpdateNotificationResponse struct {
	Id             *string `json:"id,omitempty"`
	MutableGroupId *string `json:"mutableGroupId,omitempty"`
}

type UpdateNotificationsRequest struct {
	Entities []*WfmUserNotification `json:"entities"`
}

type UpdateNotificationsResponse struct {
	Entities []*UpdateNotificationResponse `json:"entities,omitempty"`
}

type UpdatePlanningGroupRequest struct {
	Metadata              *WfmVersionedEntityMetadata `json:"metadata"`
	Name                  *string                     `json:"name,omitempty"`
	RoutePaths            *SetWrapperRoutePathRequest `json:"routePaths,omitempty"`
	ServiceGoalTemplateId *string                     `json:"serviceGoalTemplateId,omitempty"`
}

type UpdateScheduleBid struct {
	AgentRankingType         *string                           `json:"agentRankingType,omitempty"`
	BidWindowEndDate         *string                           `json:"bidWindowEndDate,omitempty"`
	BidWindowStartDate       *string                           `json:"bidWindowStartDate,omitempty"`
	EffectiveDate            *string                           `json:"effectiveDate,omitempty"`
	EndOverridesAndRotations *bool                             `json:"endOverridesAndRotations,omitempty"`
	Forecast                 *BuShortTermForecastWeekReference `json:"forecast,omitempty"`
	Name                     *string                           `json:"name,omitempty"`
	RankingTiebreakerType    *string                           `json:"rankingTiebreakerType,omitempty"`
	Status                   *string                           `json:"status,omitempty"`
	WeeksToSchedule          *int                              `json:"weeksToSchedule,omitempty"`
}

type UpdateScheduleUploadResponse struct {
	Headers          map[string]string           `json:"headers,omitempty"`
	UploadBodySchema *UpdateScheduleUploadSchema `json:"uploadBodySchema,omitempty"`
	UploadKey        *string                     `json:"uploadKey,omitempty"`
	Url              *string                     `json:"url,omitempty"`
}

type UpdateScheduleUploadSchema struct {
	AgentSchedules    []*BuUpdateAgentScheduleUploadSchema                             `json:"agentSchedules,omitempty"`
	Description       *string                                                          `json:"description,omitempty"`
	HeadcountForecast *BuHeadcountForecastBuPlanningGroupHeadcountForecastUploadSchema `json:"headcountForecast,omitempty"`
	Metadata          *WfmVersionedEntityMetadata                                      `json:"metadata"`
	Published         *bool                                                            `json:"published,omitempty"`
	ShortTermForecast *BuShortTermForecastReference                                    `json:"shortTermForecast,omitempty"`
}

type UpdateServiceGoalTemplate struct {
	AbandonRate          *BuAbandonRate                     `json:"abandonRate,omitempty"`
	AverageSpeedOfAnswer *BuAverageSpeedOfAnswer            `json:"averageSpeedOfAnswer,omitempty"`
	ImpactOverride       *ServiceGoalTemplateImpactOverride `json:"impactOverride,omitempty"`
	Metadata             *WfmVersionedEntityMetadata        `json:"metadata"`
	Name                 *string                            `json:"name,omitempty"`
	ServiceLevel         *BuServiceLevel                    `json:"serviceLevel,omitempty"`
}

type UpdateShiftTradeJobRequest struct {
	AcceptableIntervals *ListWrapperRequiredDateRange            `json:"acceptableIntervals,omitempty"`
	ExpirationDate      *ValueWrapperDate                        `json:"expirationDate,omitempty"`
	Metadata            *WfmVersionedEntityMetadata              `json:"metadata"`
	ReviewNote          *ValueWrapperString                      `json:"reviewNote,omitempty"`
	Target              *ValueWrapperShiftTradeTargetRequestItem `json:"target,omitempty"`
	WeekDate            string                                   `json:"weekDate"`
}

type UpdateShiftTradeStateJobRequest struct {
	Metadata *WfmVersionedEntityMetadata `json:"metadata"`
	State    string                      `json:"state"`
	WeekDate string                      `json:"weekDate"`
}

type UpdateStaffingGroupRequest struct {
	Metadata         *WfmVersionedEntityMetadata `json:"metadata"`
	Name             *string                     `json:"name,omitempty"`
	PlanningGroupIds *SetWrapperString           `json:"planningGroupIds,omitempty"`
	UserIds          *SetWrapperString           `json:"userIds,omitempty"`
}

type UpdateTimeOffLimitRequest struct {
	DefaultLimitMinutes *int                        `json:"defaultLimitMinutes,omitempty"`
	Metadata            *WfmVersionedEntityMetadata `json:"metadata"`
}

type UpdateTimeOffPlanBusinessUnitAssociation struct {
	ManagementUnitIds *SetWrapperString `json:"managementUnitIds,omitempty"`
	StaffingGroupIds  *SetWrapperString `json:"staffingGroupIds,omitempty"`
}

type UpdateTimeOffPlanManagementUnitAssociation struct {
	StaffingGroupIds *SetWrapperString `json:"staffingGroupIds,omitempty"`
}

type UpdateTimeOffPlanRequest struct {
	Active                              *bool                        `json:"active,omitempty"`
	ActivityCodeIds                     *SetWrapperString            `json:"activityCodeIds,omitempty"`
	AutoApprovalRule                    *string                      `json:"autoApprovalRule,omitempty"`
	DaysBeforeStartToExpireFromWaitlist *int                         `json:"daysBeforeStartToExpireFromWaitlist,omitempty"`
	HrisTimeOffType                     *ValueWrapperHrisTimeOffType `json:"hrisTimeOffType,omitempty"`
	Metadata                            *WfmVersionedEntityMetadata  `json:"metadata"`
	Name                                *string                      `json:"name,omitempty"`
	TimeOffLimitIds                     *SetWrapperString            `json:"timeOffLimitIds,omitempty"`
}

type UpdateUnavailableTime struct {
	Delete   *bool        `json:"delete,omitempty"`
	Id       *string      `json:"id,omitempty"`
	Notes    *string      `json:"notes,omitempty"`
	TimeSpan *WfmTimeSpan `json:"timeSpan,omitempty"`
}

type UpdateUnavailableTimesRequest struct {
	Entities []*UpdateUnavailableTime `json:"entities"`
}

type UpdateWorkPlanBid struct {
	AgentRankingType              *string                           `json:"agentRankingType,omitempty"`
	BidWindowEndDate              *string                           `json:"bidWindowEndDate,omitempty"`
	BidWindowStartDate            *string                           `json:"bidWindowStartDate,omitempty"`
	EffectiveDate                 *string                           `json:"effectiveDate,omitempty"`
	EndOverridesAndRotations      *bool                             `json:"endOverridesAndRotations,omitempty"`
	Forecast                      *BuShortTermForecastWeekReference `json:"forecast,omitempty"`
	Name                          *string                           `json:"name,omitempty"`
	RankingTiebreakerType         *string                           `json:"rankingTiebreakerType,omitempty"`
	Status                        *string                           `json:"status,omitempty"`
	WorkPlanFieldsVisibleToAgents *ListWrapperAgentWorkPlanField    `json:"workPlanFieldsVisibleToAgents,omitempty"`
}

type UpdateWorkPlanRotationAgentRequest struct {
	DateRange *DateRangeWithOptionalEnd `json:"dateRange,omitempty"`
	Delete    *bool                     `json:"delete,omitempty"`
	Position  *int                      `json:"position,omitempty"`
	UserId    string                    `json:"userId"`
}

type UpdateWorkPlanRotationRequest struct {
	Agents    []*UpdateWorkPlanRotationAgentRequest `json:"agents,omitempty"`
	DateRange *DateRangeWithOptionalEnd             `json:"dateRange,omitempty"`
	Enabled   *bool                                 `json:"enabled,omitempty"`
	Metadata  *WfmVersionedEntityMetadata           `json:"metadata"`
	Name      *string                               `json:"name,omitempty"`
	Pattern   *WorkPlanPatternRequest               `json:"pattern,omitempty"`
}

type UploadUrlRequestBody struct {
	ContentLengthBytes int64 `json:"contentLengthBytes"`
}

type UserActivity struct {
	ActiveQueueIds          []string                       `json:"activeQueueIds"`
	DateActiveQueuesChanged *string                        `json:"dateActiveQueuesChanged,omitempty"`
	Id                      string                         `json:"id"`
	OutOfOffice             *UserActivityOutOfOffice       `json:"outOfOffice,omitempty"`
	Presence                *UserActivityAdherencePresence `json:"presence,omitempty"`
	RoutingStatus           *UserActivityRoutingStatus     `json:"routingStatus,omitempty"`
}

type UserActivityAdherencePresence struct {
	ModifiedDate       string                          `json:"modifiedDate"`
	PresenceDefinition *UserActivityPresenceDefinition `json:"presenceDefinition"`
	PresenceMessage    *string                         `json:"presenceMessage,omitempty"`
}

type UserActivityListing struct {
	Entities []*UserActivity `json:"entities,omitempty"`
}

type UserActivityOutOfOffice struct {
	Active       *bool   `json:"active,omitempty"`
	ModifiedDate *string `json:"modifiedDate,omitempty"`
}

type UserActivityPresenceDefinition struct {
	Id             string `json:"id"`
	SystemPresence string `json:"systemPresence"`
}

type UserActivityRoutingStatus struct {
	StartTime string `json:"startTime"`
	Status    string `json:"status"`
}

type UserListScheduleRequestBody struct {
	EndDate       string   `json:"endDate"`
	LoadFullWeeks *bool    `json:"loadFullWeeks,omitempty"`
	StartDate     string   `json:"startDate"`
	UserIds       []string `json:"userIds"`
}

type UserNextActivityReminder struct {
	ActivityCategory *string `json:"activityCategory,omitempty"`
	StartDate        *string `json:"startDate,omitempty"`
}

type UserReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type UserSchedule struct {
	Delete                *bool                               `json:"delete,omitempty"`
	FullDayTimeOffMarkers []*UserScheduleFullDayTimeOffMarker `json:"fullDayTimeOffMarkers,omitempty"`
	Metadata              *WfmVersionedEntityMetadata         `json:"metadata"`
	Shifts                []*UserScheduleShift                `json:"shifts,omitempty"`
	WorkPlanId            *string                             `json:"workPlanId,omitempty"`
}

type UserScheduleActivity struct {
	ActivityCodeId   *string `json:"activityCodeId,omitempty"`
	CountsAsPaidTime *bool   `json:"countsAsPaidTime,omitempty"`
	Description      *string `json:"description,omitempty"`
	IsDstFallback    *bool   `json:"isDstFallback,omitempty"`
	LengthInMinutes  *int    `json:"lengthInMinutes,omitempty"`
	StartDate        *string `json:"startDate,omitempty"`
	TimeOffRequestId *string `json:"timeOffRequestId,omitempty"`
}

type UserScheduleAdherence struct {
	ActiveQueues                    []*QueueReference             `json:"activeQueues,omitempty"`
	ActiveQueuesModifiedTime        *string                       `json:"activeQueuesModifiedTime,omitempty"`
	ActualActivityCategory          *string                       `json:"actualActivityCategory,omitempty"`
	AdherenceExplanation            *RealTimeAdherenceExplanation `json:"adherenceExplanation,omitempty"`
	AdherenceState                  *string                       `json:"adherenceState,omitempty"`
	BusinessUnit                    *BusinessUnitReference        `json:"businessUnit,omitempty"`
	Id                              *string                       `json:"id,omitempty"`
	Impact                          *string                       `json:"impact,omitempty"`
	IsOutOfOffice                   *bool                         `json:"isOutOfOffice,omitempty"`
	ManagementUnit                  *ManagementUnitReference      `json:"managementUnit,omitempty"`
	Name                            *string                       `json:"name,omitempty"`
	NextActivityReminders           []*UserNextActivityReminder   `json:"nextActivityReminders,omitempty"`
	OrganizationSecondaryPresenceId *string                       `json:"organizationSecondaryPresenceId,omitempty"`
	PresenceUpdateTime              *string                       `json:"presenceUpdateTime,omitempty"`
	RemovedFromManagementUnit       *bool                         `json:"removedFromManagementUnit,omitempty"`
	RoutingStatus                   *string                       `json:"routingStatus,omitempty"`
	ScheduledActivityCategory       *string                       `json:"scheduledActivityCategory,omitempty"`
	ScheduledActivityCode           *ActivityCodeSummary          `json:"scheduledActivityCode,omitempty"`
	SelfUri                         *string                       `json:"selfUri,omitempty"`
	SuppressOnTimeReminder          *bool                         `json:"suppressOnTimeReminder,omitempty"`
	SystemPresence                  *string                       `json:"systemPresence,omitempty"`
	Team                            *TeamReference                `json:"team,omitempty"`
	TimeOfAdherenceChange           *string                       `json:"timeOfAdherenceChange,omitempty"`
	User                            *UserReference                `json:"user,omitempty"`
}

type UserScheduleAdherenceListing struct {
	DownloadUrl *string                  `json:"downloadUrl,omitempty"`
	Entities    []*UserScheduleAdherence `json:"entities,omitempty"`
}

type UserScheduleContainer struct {
	ManagementUnitTimeZone *string                  `json:"managementUnitTimeZone,omitempty"`
	PublishedSchedules     []*WeekScheduleReference `json:"publishedSchedules,omitempty"`
	UserSchedules          map[string]*UserSchedule `json:"userSchedules,omitempty"`
}

type UserScheduleFullDayTimeOffMarker struct {
	ActivityCodeId     *string `json:"activityCodeId,omitempty"`
	Delete             *bool   `json:"delete,omitempty"`
	Description        *string `json:"description,omitempty"`
	IsPaid             *bool   `json:"isPaid,omitempty"`
	LengthInMinutes    *int    `json:"lengthInMinutes,omitempty"`
	ManagementUnitDate *string `json:"managementUnitDate,omitempty"`
}

type UserScheduleShift struct {
	Activities      []*UserScheduleActivity `json:"activities,omitempty"`
	Delete          *bool                   `json:"delete,omitempty"`
	Id              *string                 `json:"id,omitempty"`
	LengthInMinutes *int                    `json:"lengthInMinutes,omitempty"`
	ManuallyEdited  *bool                   `json:"manuallyEdited,omitempty"`
	StartDate       *string                 `json:"startDate,omitempty"`
	WeekSchedule    *WeekScheduleReference  `json:"weekSchedule,omitempty"`
}

type UserSearchRule struct {
	Parts []*UserSearchRulePart `json:"parts"`
}

type UserSearchRulePart struct {
	Ids       []string `json:"ids"`
	Operation string   `json:"operation"`
	Selector  string   `json:"selector"`
}

type UserStaffingGroupListing struct {
	DownloadUrl *string                      `json:"downloadUrl,omitempty"`
	Entities    []*UserStaffingGroupResponse `json:"entities,omitempty"`
}

type UserStaffingGroupResponse struct {
	EndDate       *string                 `json:"endDate,omitempty"`
	StaffingGroup *StaffingGroupReference `json:"staffingGroup,omitempty"`
	StartDate     *string                 `json:"startDate,omitempty"`
	User          *UserReference          `json:"user,omitempty"`
}

type UserTimeOffIntegrationStatusResponse struct {
	IntegrationStatus string                   `json:"integrationStatus"`
	TimeOffRequest    *TimeOffRequestReference `json:"timeOffRequest"`
	User              *UserReference           `json:"user"`
}

type UserTimeOffIntegrationStatusResponseListing struct {
	Entities []*UserTimeOffIntegrationStatusResponse `json:"entities,omitempty"`
}

type UserTimeOffRequestReference struct {
	Id      *string        `json:"id,omitempty"`
	SelfUri *string        `json:"selfUri,omitempty"`
	User    *UserReference `json:"user"`
}

type UsersActivityRequest struct {
	UserIds []string `json:"userIds"`
}

type ValidateAgentUnavailableTimesRequest struct {
	UnavailableTimes   []*UpdateUnavailableTime `json:"unavailableTimes"`
	ValidationWeekDate string                   `json:"validationWeekDate"`
}

type ValidateAgentUnavailableTimesResponse struct {
	Id     *string                           `json:"id,omitempty"`
	Result *UnavailableTimesValidationResult `json:"result,omitempty"`
	Status string                            `json:"status"`
}

type ValidateWorkPlanMessages struct {
	ConstraintConflictMessage *ConstraintConflictMessage               `json:"constraintConflictMessage,omitempty"`
	ViolationMessages         []*WorkPlanConfigurationViolationMessage `json:"violationMessages,omitempty"`
}

type ValidateWorkPlanResponse struct {
	Messages *ValidateWorkPlanMessages `json:"messages,omitempty"`
	Valid    *bool                     `json:"valid,omitempty"`
	WorkPlan *WorkPlanReference        `json:"workPlan,omitempty"`
}

type ValidationServiceAsyncResponse struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type ValidationServiceRequest struct {
	DateImportEnded string `json:"dateImportEnded"`
	UploadKey       string `json:"uploadKey"`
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
	Value *string `json:"value,omitempty"`
}

type ValueWrapperGroupSettings struct {
	Value *GroupSettings `json:"value,omitempty"`
}

type ValueWrapperHrisTimeOffType struct {
	Value *HrisTimeOffType `json:"value,omitempty"`
}

type ValueWrapperInstant struct {
	Value *string `json:"value,omitempty"`
}

type ValueWrapperInteger struct {
	Value *int `json:"value,omitempty"`
}

type ValueWrapperLocalDate struct {
	Value *string `json:"value,omitempty"`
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
	Value *string `json:"value,omitempty"`
}

type ValueWrapperUserSearchRule struct {
	Value *UserSearchRule `json:"value,omitempty"`
}

type WaitlistPosition struct {
	Date             *string                  `json:"date,omitempty"`
	TimeOffLimit     *TimeOffLimitReference   `json:"timeOffLimit,omitempty"`
	TimeOffRequest   *TimeOffRequestReference `json:"timeOffRequest,omitempty"`
	WaitlistPosition *int                     `json:"waitlistPosition,omitempty"`
}

type WaitlistPositionListing struct {
	Entities []*WaitlistPosition `json:"entities,omitempty"`
}

type WeekSchedule struct {
	AgentSchedulesVersion *int                          `json:"agentSchedulesVersion,omitempty"`
	Description           *string                       `json:"description,omitempty"`
	GenerationResults     *WeekScheduleGenerationResult `json:"generationResults,omitempty"`
	HeadcountForecast     *HeadcountForecast            `json:"headcountForecast,omitempty"`
	Id                    string                        `json:"id"`
	Metadata              *WfmVersionedEntityMetadata   `json:"metadata,omitempty"`
	Published             *bool                         `json:"published,omitempty"`
	SelfUri               *string                       `json:"selfUri,omitempty"`
	ShortTermForecast     *ShortTermForecastReference   `json:"shortTermForecast,omitempty"`
	UserSchedules         map[string]*UserSchedule      `json:"userSchedules,omitempty"`
	WeekDate              *string                       `json:"weekDate,omitempty"`
}

type WeekScheduleGenerationResult struct {
	AgentWarningCount *int                         `json:"agentWarningCount,omitempty"`
	AgentWarnings     []*ScheduleGenerationWarning `json:"agentWarnings,omitempty"`
	Failed            *bool                        `json:"failed,omitempty"`
	RunId             *string                      `json:"runId,omitempty"`
}

type WeekScheduleListItemResponse struct {
	Description       *string                       `json:"description,omitempty"`
	GenerationResults *WeekScheduleGenerationResult `json:"generationResults,omitempty"`
	Id                string                        `json:"id"`
	Metadata          *WfmVersionedEntityMetadata   `json:"metadata,omitempty"`
	Published         *bool                         `json:"published,omitempty"`
	SelfUri           *string                       `json:"selfUri,omitempty"`
	ShortTermForecast *ShortTermForecastReference   `json:"shortTermForecast,omitempty"`
	WeekDate          *string                       `json:"weekDate,omitempty"`
}

type WeekScheduleListResponse struct {
	Entities []*WeekScheduleListItemResponse `json:"entities,omitempty"`
}

type WeekScheduleReference struct {
	Id       string  `json:"id"`
	SelfUri  *string `json:"selfUri,omitempty"`
	WeekDate *string `json:"weekDate,omitempty"`
}

type WeekScheduleResponse struct {
	DownloadUrl *string       `json:"downloadUrl,omitempty"`
	Result      *WeekSchedule `json:"result,omitempty"`
}

type WeekShiftTradeListResponse struct {
	DownloadUrl *string                   `json:"downloadUrl,omitempty"`
	Entities    []*WeekShiftTradeResponse `json:"entities,omitempty"`
}

type WeekShiftTradeMatchesSummaryResponse struct {
	Count                   *int    `json:"count,omitempty"`
	CrossWeekReceivingCount *int    `json:"crossWeekReceivingCount,omitempty"`
	WeekDate                *string `json:"weekDate,omitempty"`
}

type WeekShiftTradeResponse struct {
	MatchReview *ShiftTradeMatchReviewResponse `json:"matchReview,omitempty"`
	Trade       *ShiftTradeResponse            `json:"trade,omitempty"`
}

type WfmAgent struct {
	AcceptDirectShiftTrades *bool                       `json:"acceptDirectShiftTrades,omitempty"`
	Id                      string                      `json:"id"`
	Languages               []*LanguageReference        `json:"languages,omitempty"`
	Metadata                *WfmVersionedEntityMetadata `json:"metadata,omitempty"`
	Queues                  []*QueueReference           `json:"queues,omitempty"`
	Schedulable             *bool                       `json:"schedulable,omitempty"`
	SelfUri                 *string                     `json:"selfUri,omitempty"`
	Skills                  []*RoutingSkillReference    `json:"skills,omitempty"`
	User                    *UserReference              `json:"user,omitempty"`
	WorkPlan                *WorkPlanReference          `json:"workPlan,omitempty"`
	WorkPlanOverrides       []*WorkPlanOverride         `json:"workPlanOverrides,omitempty"`
	WorkPlanRotation        *WorkPlanRotationReference  `json:"workPlanRotation,omitempty"`
}

type WfmAgentHistoricalAdherenceJobReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
	Status  *string `json:"status,omitempty"`
}

type WfmAgentHistoricalAdherenceResponse struct {
	DownloadUrls []string                                 `json:"downloadUrls,omitempty"`
	Job          *WfmAgentHistoricalAdherenceJobReference `json:"job"`
	Result       *WfmAgentHistoricalAdherenceResult       `json:"result,omitempty"`
}

type WfmAgentHistoricalAdherenceResult struct {
	Actuals                      []*HistoricalAdherenceActuals       `json:"actuals,omitempty"`
	AdherencePercentage          *float64                            `json:"adherencePercentage,omitempty"`
	CalculationsCompletedDate    string                              `json:"calculationsCompletedDate"`
	ConformancePercentage        *float64                            `json:"conformancePercentage,omitempty"`
	DayMetrics                   []*AgentAdherenceDayMetrics         `json:"dayMetrics"`
	EndDate                      string                              `json:"endDate"`
	ExceptionInfo                []*HistoricalAdherenceExceptionInfo `json:"exceptionInfo,omitempty"`
	Impact                       string                              `json:"impact"`
	ScheduledActivities          []*AgentAdherenceScheduledActivity  `json:"scheduledActivities,omitempty"`
	SecondaryPresenceLookupItems []*SecondaryPresenceLookupItem      `json:"secondaryPresenceLookupItems"`
	StartDate                    string                              `json:"startDate"`
	TargetAdherencePercentage    float64                             `json:"targetAdherencePercentage"`
	User                         *UserReference                      `json:"user,omitempty"`
}

type WfmEntityMetadata struct {
	CreatedBy    *UserReference `json:"createdBy,omitempty"`
	DateCreated  *string        `json:"dateCreated,omitempty"`
	DateModified *string        `json:"dateModified,omitempty"`
	ModifiedBy   *UserReference `json:"modifiedBy,omitempty"`
}

type WfmForecastModificationIntervalOffsetValue struct {
	IntervalIndex int     `json:"intervalIndex"`
	Value         float64 `json:"value"`
}

type WfmHistoricalAdherenceBulkItem struct {
	EndDate           string   `json:"endDate"`
	IncludeActuals    *bool    `json:"includeActuals,omitempty"`
	IncludeExceptions *bool    `json:"includeExceptions,omitempty"`
	ManagementUnitId  string   `json:"managementUnitId"`
	StartDate         string   `json:"startDate"`
	UserIds           []string `json:"userIds,omitempty"`
}

type WfmHistoricalAdherenceBulkJobReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
	Status  *string `json:"status,omitempty"`
}

type WfmHistoricalAdherenceBulkQuery struct {
	Items    []*WfmHistoricalAdherenceBulkItem `json:"items"`
	TimeZone string                            `json:"timeZone"`
}

type WfmHistoricalAdherenceBulkResponse struct {
	DownloadResult *WfmHistoricalAdherenceBulkResult       `json:"downloadResult,omitempty"`
	DownloadUrls   []string                                `json:"downloadUrls,omitempty"`
	Job            *WfmHistoricalAdherenceBulkJobReference `json:"job,omitempty"`
}

type WfmHistoricalAdherenceBulkResult struct {
	EndDate                       *string                                 `json:"endDate,omitempty"`
	LookupIdToSecondaryPresenceId map[string]string                       `json:"lookupIdToSecondaryPresenceId,omitempty"`
	ManagementUnitId              *string                                 `json:"managementUnitId,omitempty"`
	StartDate                     *string                                 `json:"startDate,omitempty"`
	UserResults                   []*WfmHistoricalAdherenceBulkUserResult `json:"userResults,omitempty"`
}

type WfmHistoricalAdherenceBulkUserDayMetrics struct {
	ActualLengthSeconds        *int     `json:"actualLengthSeconds,omitempty"`
	AdherencePercentage        *float64 `json:"adherencePercentage,omitempty"`
	AdherenceScheduleSeconds   *int     `json:"adherenceScheduleSeconds,omitempty"`
	ConformanceActualSeconds   *int     `json:"conformanceActualSeconds,omitempty"`
	ConformancePercentage      *float64 `json:"conformancePercentage,omitempty"`
	ConformanceScheduleSeconds *int     `json:"conformanceScheduleSeconds,omitempty"`
	DayStartOffsetSeconds      *int     `json:"dayStartOffsetSeconds,omitempty"`
	ExceptionCount             *int     `json:"exceptionCount,omitempty"`
	ExceptionDurationSeconds   *int     `json:"exceptionDurationSeconds,omitempty"`
	ImpactSeconds              *int     `json:"impactSeconds,omitempty"`
	ScheduleLengthSeconds      *int     `json:"scheduleLengthSeconds,omitempty"`
}

type WfmHistoricalAdherenceBulkUserResult struct {
	Actuals               []*HistoricalAdherenceActuals               `json:"actuals,omitempty"`
	AdherencePercentage   *float64                                    `json:"adherencePercentage,omitempty"`
	ConformancePercentage *float64                                    `json:"conformancePercentage,omitempty"`
	DayMetrics            []*WfmHistoricalAdherenceBulkUserDayMetrics `json:"dayMetrics,omitempty"`
	ExceptionInfo         []*HistoricalAdherenceExceptionInfo         `json:"exceptionInfo,omitempty"`
	Impact                *string                                     `json:"impact,omitempty"`
	UserId                *string                                     `json:"userId,omitempty"`
}

type WfmHistoricalAdherenceQuery struct {
	EndDate           *string  `json:"endDate,omitempty"`
	IncludeExceptions *bool    `json:"includeExceptions,omitempty"`
	StartDate         string   `json:"startDate"`
	TeamIds           []string `json:"teamIds,omitempty"`
	TimeZone          *string  `json:"timeZone,omitempty"`
	UserIds           []string `json:"userIds,omitempty"`
}

type WfmHistoricalAdherenceQueryForAgent struct {
	EndDate   *string `json:"endDate,omitempty"`
	StartDate string  `json:"startDate"`
	TimeZone  *string `json:"timeZone,omitempty"`
}

type WfmHistoricalAdherenceQueryForTeams struct {
	EndDate           *string  `json:"endDate,omitempty"`
	IncludeExceptions *bool    `json:"includeExceptions,omitempty"`
	StartDate         string   `json:"startDate"`
	TimeZone          string   `json:"timeZone"`
	UserIds           []string `json:"userIds,omitempty"`
}

type WfmHistoricalAdherenceResponse struct {
	DownloadResult *WfmHistoricalAdherenceResultWrapper `json:"downloadResult,omitempty"`
	DownloadUrl    *string                              `json:"downloadUrl,omitempty"`
	DownloadUrls   []string                             `json:"downloadUrls,omitempty"`
	Id             *string                              `json:"id,omitempty"`
	QueryState     *string                              `json:"queryState,omitempty"`
}

type WfmHistoricalAdherenceResultWrapper struct {
	Data                          []*HistoricalAdherenceQueryResult `json:"data,omitempty"`
	EntityId                      *string                           `json:"entityId,omitempty"`
	LookupIdToSecondaryPresenceId map[string]string                 `json:"lookupIdToSecondaryPresenceId,omitempty"`
}

type WfmHistoricalShrinkageRequest struct {
	EndDate     *string `json:"endDate,omitempty"`
	Granularity *string `json:"granularity,omitempty"`
	StartDate   string  `json:"startDate"`
	TimeZone    *string `json:"timeZone,omitempty"`
}

type WfmHistoricalShrinkageResponse struct {
	DownloadResult *HistoricalShrinkageResultListing `json:"downloadResult,omitempty"`
	DownloadUrls   []string                          `json:"downloadUrls,omitempty"`
	OperationId    *string                           `json:"operationId,omitempty"`
	State          *string                           `json:"state,omitempty"`
}

type WfmHistoricalShrinkageTeamsRequest struct {
	EndDate     *string `json:"endDate,omitempty"`
	Granularity *string `json:"granularity,omitempty"`
	StartDate   string  `json:"startDate"`
	TimeZone    string  `json:"timeZone"`
}

type WfmIntegrationListing struct {
	Entities []*WfmIntegrationResponse `json:"entities,omitempty"`
}

type WfmIntegrationReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type WfmIntegrationResponse struct {
	Active  bool    `json:"active"`
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type WfmIntradayPlanningGroupListing struct {
	Entities     []*ForecastPlanningGroupResponse `json:"entities,omitempty"`
	NoDataReason *string                          `json:"noDataReason,omitempty"`
}

type WfmProcessUploadRequest struct {
	UploadKey string `json:"uploadKey"`
}

type WfmServiceGoalImpact struct {
	DecreaseByPercent float64 `json:"decreaseByPercent"`
	IncreaseByPercent float64 `json:"increaseByPercent"`
}

type WfmServiceGoalImpactSettings struct {
	AbandonRate          *WfmServiceGoalImpact `json:"abandonRate"`
	AverageSpeedOfAnswer *WfmServiceGoalImpact `json:"averageSpeedOfAnswer"`
	ServiceLevel         *WfmServiceGoalImpact `json:"serviceLevel"`
}

type WfmTimeSpan struct {
	LengthMinutes int    `json:"lengthMinutes"`
	StartDate     string `json:"startDate"`
}

type WfmUserEntityListing struct {
	Entities []*UserReference `json:"entities,omitempty"`
}

type WfmUserNotification struct {
	AdherenceExplanation        *AdherenceExplanationNotification `json:"adherenceExplanation,omitempty"`
	AgentNotification           *bool                             `json:"agentNotification,omitempty"`
	AlternativeShift            *AlternativeShiftNotification     `json:"alternativeShift,omitempty"`
	Id                          string                            `json:"id"`
	MarkedAsRead                bool                              `json:"markedAsRead"`
	MutableGroupId              string                            `json:"mutableGroupId"`
	OtherNotificationIdsInGroup []string                          `json:"otherNotificationIdsInGroup,omitempty"`
	ShiftTrade                  *ShiftTradeNotification           `json:"shiftTrade,omitempty"`
	TimeOffRequest              *TimeOffRequestNotification       `json:"timeOffRequest,omitempty"`
	Timestamp                   *string                           `json:"timestamp,omitempty"`
	Type                        *string                           `json:"type,omitempty"`
}

type WfmVersionedEntityMetadata struct {
	CreatedBy    *UserReference `json:"createdBy,omitempty"`
	DateCreated  *string        `json:"dateCreated,omitempty"`
	DateModified *string        `json:"dateModified,omitempty"`
	ModifiedBy   *UserReference `json:"modifiedBy,omitempty"`
	Version      int            `json:"version"`
}

type WorkPlan struct {
	AgentCount                                       *int                           `json:"agentCount,omitempty"`
	Agents                                           []*DeletableUserReference      `json:"agents,omitempty"`
	ConstrainMaximumConsecutiveWorkingDays           *bool                          `json:"constrainMaximumConsecutiveWorkingDays,omitempty"`
	ConstrainMaximumConsecutiveWorkingWeekends       *bool                          `json:"constrainMaximumConsecutiveWorkingWeekends,omitempty"`
	ConstrainMaximumWorkingWeekendsPerPlanningPeriod *bool                          `json:"constrainMaximumWorkingWeekendsPerPlanningPeriod,omitempty"`
	ConstrainMinimumTimeBetweenShifts                *bool                          `json:"constrainMinimumTimeBetweenShifts,omitempty"`
	ConstrainPaidTimeGranularity                     *bool                          `json:"constrainPaidTimeGranularity,omitempty"`
	ConstrainWeeklyPaidTime                          *bool                          `json:"constrainWeeklyPaidTime,omitempty"`
	Enabled                                          *bool                          `json:"enabled,omitempty"`
	FlexibleWeeklyPaidTime                           *bool                          `json:"flexibleWeeklyPaidTime,omitempty"`
	Id                                               string                         `json:"id"`
	MaximumConsecutiveWorkingDays                    *int                           `json:"maximumConsecutiveWorkingDays,omitempty"`
	MaximumConsecutiveWorkingWeekends                *int                           `json:"maximumConsecutiveWorkingWeekends,omitempty"`
	MaximumDays                                      *int                           `json:"maximumDays,omitempty"`
	MaximumDaysOffPerPlanningPeriod                  *int                           `json:"maximumDaysOffPerPlanningPeriod,omitempty"`
	MaximumPaidMinutesPerPlanningPeriod              *int                           `json:"maximumPaidMinutesPerPlanningPeriod,omitempty"`
	MaximumWorkingWeekendsPerPlanningPeriod          *int                           `json:"maximumWorkingWeekendsPerPlanningPeriod,omitempty"`
	Metadata                                         *WfmVersionedEntityMetadata    `json:"metadata"`
	MinimumConsecutiveNonWorkingMinutesPerWeek       *int                           `json:"minimumConsecutiveNonWorkingMinutesPerWeek,omitempty"`
	MinimumDaysOffPerPlanningPeriod                  *int                           `json:"minimumDaysOffPerPlanningPeriod,omitempty"`
	MinimumPaidMinutesPerPlanningPeriod              *int                           `json:"minimumPaidMinutesPerPlanningPeriod,omitempty"`
	MinimumShiftStartDistanceMinutes                 *int                           `json:"minimumShiftStartDistanceMinutes,omitempty"`
	MinimumTimeBetweenShiftsMinutes                  *int                           `json:"minimumTimeBetweenShiftsMinutes,omitempty"`
	MinimumWorkingDaysPerWeek                        *int                           `json:"minimumWorkingDaysPerWeek,omitempty"`
	Name                                             *string                        `json:"name,omitempty"`
	OptionalDays                                     *SetWrapperDayOfWeek           `json:"optionalDays,omitempty"`
	PaidTimeGranularityMinutes                       *int                           `json:"paidTimeGranularityMinutes,omitempty"`
	SelfUri                                          *string                        `json:"selfUri,omitempty"`
	ShiftStartVariancePeriod                         *string                        `json:"shiftStartVariancePeriod,omitempty"`
	ShiftStartVarianceType                           *string                        `json:"shiftStartVarianceType,omitempty"`
	ShiftStartVariances                              *ListWrapperShiftStartVariance `json:"shiftStartVariances,omitempty"`
	Shifts                                           []*WorkPlanShift               `json:"shifts,omitempty"`
	Valid                                            *bool                          `json:"valid,omitempty"`
	WeeklyExactPaidMinutes                           *int                           `json:"weeklyExactPaidMinutes,omitempty"`
	WeeklyMaximumPaidMinutes                         *int                           `json:"weeklyMaximumPaidMinutes,omitempty"`
	WeeklyMinimumPaidMinutes                         *int                           `json:"weeklyMinimumPaidMinutes,omitempty"`
}

type WorkPlanActivity struct {
	ActivityCodeId                     *string `json:"activityCodeId,omitempty"`
	CountsAsContiguousWorkTime         *bool   `json:"countsAsContiguousWorkTime,omitempty"`
	CountsAsPaidTime                   *bool   `json:"countsAsPaidTime,omitempty"`
	Delete                             *bool   `json:"delete,omitempty"`
	Description                        *string `json:"description,omitempty"`
	EarliestStartTimeMinutes           *int    `json:"earliestStartTimeMinutes,omitempty"`
	ExactStartTimeMinutes              *int    `json:"exactStartTimeMinutes,omitempty"`
	FlexibleStartTime                  *bool   `json:"flexibleStartTime,omitempty"`
	Id                                 *string `json:"id,omitempty"`
	LatestStartTimeMinutes             *int    `json:"latestStartTimeMinutes,omitempty"`
	LengthMinutes                      *int    `json:"lengthMinutes,omitempty"`
	MaximumLengthFromShiftEndMinutes   *int    `json:"maximumLengthFromShiftEndMinutes,omitempty"`
	MinimumLengthFromShiftEndMinutes   *int    `json:"minimumLengthFromShiftEndMinutes,omitempty"`
	MinimumLengthFromShiftStartMinutes *int    `json:"minimumLengthFromShiftStartMinutes,omitempty"`
	StartTimeIncrementMinutes          *int    `json:"startTimeIncrementMinutes,omitempty"`
	StartTimeIsRelativeToShiftStart    *bool   `json:"startTimeIsRelativeToShiftStart,omitempty"`
	ValidationId                       *string `json:"validationId,omitempty"`
}

type WorkPlanBid struct {
	AgentRankingType              string                            `json:"agentRankingType"`
	BidType                       string                            `json:"bidType"`
	BidWindowEndDate              string                            `json:"bidWindowEndDate"`
	BidWindowStartDate            string                            `json:"bidWindowStartDate"`
	EffectiveDate                 string                            `json:"effectiveDate"`
	EndOverridesAndRotations      bool                              `json:"endOverridesAndRotations"`
	Forecast                      *BuShortTermForecastWeekReference `json:"forecast,omitempty"`
	Id                            string                            `json:"id"`
	Metadata                      *WorkPlanBidMetadata              `json:"metadata,omitempty"`
	Name                          string                            `json:"name"`
	PublishedDate                 *string                           `json:"publishedDate,omitempty"`
	RankingTiebreakerType         string                            `json:"rankingTiebreakerType"`
	SelfUri                       *string                           `json:"selfUri,omitempty"`
	Status                        string                            `json:"status"`
	WorkPlanFieldsVisibleToAgents []string                          `json:"workPlanFieldsVisibleToAgents"`
}

type WorkPlanBidGroup struct {
	Agents         []*UserReference            `json:"agents"`
	ManagementUnit *ManagementUnitReference    `json:"managementUnit"`
	Name           string                      `json:"name"`
	PlanningGroups []*PlanningGroupReference   `json:"planningGroups"`
	WorkPlans      []*BidGroupWorkPlanResponse `json:"workPlans"`
}

type WorkPlanBidGroupCreate struct {
	AgentIds         []string                   `json:"agentIds"`
	ManagementUnitId string                     `json:"managementUnitId"`
	Name             string                     `json:"name"`
	PlanningGroupIds []string                   `json:"planningGroupIds"`
	WorkPlans        []*BidGroupWorkPlanRequest `json:"workPlans"`
}

type WorkPlanBidGroupResponse struct {
	Id               string               `json:"id"`
	Metadata         *WorkPlanBidMetadata `json:"metadata,omitempty"`
	SelfUri          *string              `json:"selfUri,omitempty"`
	WorkPlanBidGroup *WorkPlanBidGroup    `json:"workPlanBidGroup,omitempty"`
}

type WorkPlanBidGroupSummary struct {
	AgentCount         int                      `json:"agentCount"`
	Id                 string                   `json:"id"`
	ManagementUnit     *ManagementUnitReference `json:"managementUnit"`
	Name               string                   `json:"name"`
	PlanningGroupCount int                      `json:"planningGroupCount"`
	SelfUri            *string                  `json:"selfUri,omitempty"`
	WorkPlanCount      int                      `json:"workPlanCount"`
}

type WorkPlanBidGroupSummaryList struct {
	WorkPlanBidGroupSummaryList []*WorkPlanBidGroupSummary `json:"workPlanBidGroupSummaryList"`
}

type WorkPlanBidGroupUpdate struct {
	AgentIds         *ListWrapperString                  `json:"agentIds,omitempty"`
	ManagementUnitId *string                             `json:"managementUnitId,omitempty"`
	Name             *string                             `json:"name,omitempty"`
	PlanningGroupIds *ListWrapperString                  `json:"planningGroupIds,omitempty"`
	WorkPlans        *ListWrapperBidGroupWorkPlanRequest `json:"workPlans,omitempty"`
}

type WorkPlanBidListResponse struct {
	Entities []*WorkPlanBid `json:"entities,omitempty"`
}

type WorkPlanBidMetadata struct {
	CreatedBy    *UserReference `json:"createdBy"`
	CreatedDate  string         `json:"createdDate"`
	ModifiedBy   *UserReference `json:"modifiedBy,omitempty"`
	ModifiedDate *string        `json:"modifiedDate,omitempty"`
}

type WorkPlanBidRanks struct {
	BiddingTieBreaker          *string `json:"biddingTieBreaker,omitempty"`
	Id                         *string `json:"id,omitempty"`
	SelfUri                    *string `json:"selfUri,omitempty"`
	WorkPlanBiddingPerformance *int    `json:"workPlanBiddingPerformance,omitempty"`
}

type WorkPlanConfigurationViolationMessage struct {
	Arguments []*WorkPlanValidationMessageArgument `json:"arguments,omitempty"`
	Severity  *string                              `json:"severity,omitempty"`
	Type      *string                              `json:"type,omitempty"`
}

type WorkPlanConstraintConflictMessage struct {
	Arguments []*WorkPlanValidationMessageArgument `json:"arguments,omitempty"`
	Type      *string                              `json:"type,omitempty"`
}

type WorkPlanConstraintMessage struct {
	Arguments []*WorkPlanValidationMessageArgument `json:"arguments,omitempty"`
	Type      *string                              `json:"type,omitempty"`
}

type WorkPlanConstraintViolationMessage struct {
	Arguments []*UnavailableTimesViolationMessageArgument `json:"arguments"`
	Type      string                                      `json:"type"`
}

type WorkPlanConstraintsViolationMessage struct {
	FixableConstraintsMessages []*WorkPlanConstraintViolationMessage `json:"fixableConstraintsMessages"`
	Type                       string                                `json:"type"`
}

type WorkPlanListItemResponse struct {
	AgentCount                                       *int                           `json:"agentCount,omitempty"`
	Agents                                           []*DeletableUserReference      `json:"agents,omitempty"`
	ConstrainMaximumConsecutiveWorkingDays           *bool                          `json:"constrainMaximumConsecutiveWorkingDays,omitempty"`
	ConstrainMaximumConsecutiveWorkingWeekends       *bool                          `json:"constrainMaximumConsecutiveWorkingWeekends,omitempty"`
	ConstrainMaximumWorkingWeekendsPerPlanningPeriod *bool                          `json:"constrainMaximumWorkingWeekendsPerPlanningPeriod,omitempty"`
	ConstrainMinimumTimeBetweenShifts                *bool                          `json:"constrainMinimumTimeBetweenShifts,omitempty"`
	ConstrainPaidTimeGranularity                     *bool                          `json:"constrainPaidTimeGranularity,omitempty"`
	ConstrainWeeklyPaidTime                          *bool                          `json:"constrainWeeklyPaidTime,omitempty"`
	Enabled                                          *bool                          `json:"enabled,omitempty"`
	FlexibleWeeklyPaidTime                           *bool                          `json:"flexibleWeeklyPaidTime,omitempty"`
	Id                                               string                         `json:"id"`
	MaximumConsecutiveWorkingDays                    *int                           `json:"maximumConsecutiveWorkingDays,omitempty"`
	MaximumConsecutiveWorkingWeekends                *int                           `json:"maximumConsecutiveWorkingWeekends,omitempty"`
	MaximumDays                                      *int                           `json:"maximumDays,omitempty"`
	MaximumDaysOffPerPlanningPeriod                  *int                           `json:"maximumDaysOffPerPlanningPeriod,omitempty"`
	MaximumPaidMinutesPerPlanningPeriod              *int                           `json:"maximumPaidMinutesPerPlanningPeriod,omitempty"`
	MaximumWorkingWeekendsPerPlanningPeriod          *int                           `json:"maximumWorkingWeekendsPerPlanningPeriod,omitempty"`
	Metadata                                         *WfmVersionedEntityMetadata    `json:"metadata"`
	MinimumConsecutiveNonWorkingMinutesPerWeek       *int                           `json:"minimumConsecutiveNonWorkingMinutesPerWeek,omitempty"`
	MinimumDaysOffPerPlanningPeriod                  *int                           `json:"minimumDaysOffPerPlanningPeriod,omitempty"`
	MinimumPaidMinutesPerPlanningPeriod              *int                           `json:"minimumPaidMinutesPerPlanningPeriod,omitempty"`
	MinimumShiftStartDistanceMinutes                 *int                           `json:"minimumShiftStartDistanceMinutes,omitempty"`
	MinimumTimeBetweenShiftsMinutes                  *int                           `json:"minimumTimeBetweenShiftsMinutes,omitempty"`
	MinimumWorkingDaysPerWeek                        *int                           `json:"minimumWorkingDaysPerWeek,omitempty"`
	Name                                             *string                        `json:"name,omitempty"`
	OptionalDays                                     *SetWrapperDayOfWeek           `json:"optionalDays,omitempty"`
	PaidTimeGranularityMinutes                       *int                           `json:"paidTimeGranularityMinutes,omitempty"`
	SelfUri                                          *string                        `json:"selfUri,omitempty"`
	ShiftStartVariancePeriod                         *string                        `json:"shiftStartVariancePeriod,omitempty"`
	ShiftStartVarianceType                           *string                        `json:"shiftStartVarianceType,omitempty"`
	ShiftStartVariances                              *ListWrapperShiftStartVariance `json:"shiftStartVariances,omitempty"`
	Shifts                                           []*WorkPlanShift               `json:"shifts,omitempty"`
	Valid                                            *bool                          `json:"valid,omitempty"`
	WeeklyExactPaidMinutes                           *int                           `json:"weeklyExactPaidMinutes,omitempty"`
	WeeklyMaximumPaidMinutes                         *int                           `json:"weeklyMaximumPaidMinutes,omitempty"`
	WeeklyMinimumPaidMinutes                         *int                           `json:"weeklyMinimumPaidMinutes,omitempty"`
}

type WorkPlanListResponse struct {
	DownloadUrl *string                     `json:"downloadUrl,omitempty"`
	Entities    []*WorkPlanListItemResponse `json:"entities,omitempty"`
}

type WorkPlanOverride struct {
	StartDate string             `json:"startDate"`
	WeekCount int                `json:"weekCount"`
	WorkPlan  *WorkPlanReference `json:"workPlan"`
}

type WorkPlanOverrideListWrapperWorkPlanOverrideRequest struct {
	DeleteAll *bool                      `json:"deleteAll,omitempty"`
	Values    []*WorkPlanOverrideRequest `json:"values,omitempty"`
}

type WorkPlanOverrideRequest struct {
	Action     *string `json:"action,omitempty"`
	StartDate  string  `json:"startDate"`
	WeekCount  *int    `json:"weekCount,omitempty"`
	WorkPlanId *string `json:"workPlanId,omitempty"`
}

type WorkPlanPatternRequest struct {
	WorkPlanIds []string `json:"workPlanIds"`
}

type WorkPlanPatternResponse struct {
	WorkPlans []*WorkPlanReference `json:"workPlans,omitempty"`
}

type WorkPlanReference struct {
	Id             *string                  `json:"id,omitempty"`
	ManagementUnit *ManagementUnitReference `json:"managementUnit,omitempty"`
	SelfUri        *string                  `json:"selfUri,omitempty"`
}

type WorkPlanRotationAgentResponse struct {
	DateRange *DateRangeWithOptionalEnd `json:"dateRange,omitempty"`
	Position  *int                      `json:"position,omitempty"`
	User      *UserReference            `json:"user,omitempty"`
}

type WorkPlanRotationListResponse struct {
	Entities []*WorkPlanRotationResponse `json:"entities,omitempty"`
}

type WorkPlanRotationReference struct {
	Id      string  `json:"id"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type WorkPlanRotationResponse struct {
	AgentCount *int                             `json:"agentCount,omitempty"`
	Agents     []*WorkPlanRotationAgentResponse `json:"agents,omitempty"`
	DateRange  *DateRangeWithOptionalEnd        `json:"dateRange,omitempty"`
	Enabled    *bool                            `json:"enabled,omitempty"`
	Id         string                           `json:"id"`
	Metadata   *WfmVersionedEntityMetadata      `json:"metadata,omitempty"`
	Name       *string                          `json:"name,omitempty"`
	Pattern    *WorkPlanPatternResponse         `json:"pattern,omitempty"`
	SelfUri    *string                          `json:"selfUri,omitempty"`
}

type WorkPlanShift struct {
	Activities                           []*WorkPlanActivity             `json:"activities,omitempty"`
	ConstrainContiguousWorkTime          *bool                           `json:"constrainContiguousWorkTime,omitempty"`
	ConstrainDayOff                      *bool                           `json:"constrainDayOff,omitempty"`
	ConstrainEarliestStopTime            *bool                           `json:"constrainEarliestStopTime,omitempty"`
	ConstrainLatestStopTime              *bool                           `json:"constrainLatestStopTime,omitempty"`
	ConstrainStopTime                    *bool                           `json:"constrainStopTime,omitempty"`
	DayOffRule                           *string                         `json:"dayOffRule,omitempty"`
	Days                                 *SetWrapperDayOfWeek            `json:"days,omitempty"`
	Delete                               *bool                           `json:"delete,omitempty"`
	EarliestStartTimeMinutesFromMidnight *int                            `json:"earliestStartTimeMinutesFromMidnight,omitempty"`
	EarliestStopTimeMinutesFromMidnight  *int                            `json:"earliestStopTimeMinutesFromMidnight,omitempty"`
	ExactPaidTimeMinutes                 *int                            `json:"exactPaidTimeMinutes,omitempty"`
	ExactStartTimeMinutesFromMidnight    *int                            `json:"exactStartTimeMinutesFromMidnight,omitempty"`
	FlexiblePaidTime                     *bool                           `json:"flexiblePaidTime,omitempty"`
	FlexibleStartTime                    *bool                           `json:"flexibleStartTime,omitempty"`
	Id                                   *string                         `json:"id,omitempty"`
	LatestStartTimeMinutesFromMidnight   *int                            `json:"latestStartTimeMinutesFromMidnight,omitempty"`
	LatestStopTimeMinutesFromMidnight    *int                            `json:"latestStopTimeMinutesFromMidnight,omitempty"`
	MaximumContiguousWorkTimeMinutes     *int                            `json:"maximumContiguousWorkTimeMinutes,omitempty"`
	MaximumPaidTimeMinutes               *int                            `json:"maximumPaidTimeMinutes,omitempty"`
	MinimumContiguousWorkTimeMinutes     *int                            `json:"minimumContiguousWorkTimeMinutes,omitempty"`
	MinimumPaidTimeMinutes               *int                            `json:"minimumPaidTimeMinutes,omitempty"`
	Name                                 string                          `json:"name"`
	PlanningPeriodConstraints            *PlanningPeriodShiftConstraints `json:"planningPeriodConstraints,omitempty"`
	StartIncrementMinutes                *int                            `json:"startIncrementMinutes,omitempty"`
	ValidationId                         *string                         `json:"validationId,omitempty"`
}

type WorkPlanValidationMessageArgument struct {
	Type  *string `json:"type,omitempty"`
	Value *string `json:"value,omitempty"`
}

type WorkPlanValidationRequest struct {
	AgentCount                                       *int                           `json:"agentCount,omitempty"`
	Agents                                           []*DeletableUserReference      `json:"agents,omitempty"`
	ConstrainMaximumConsecutiveWorkingDays           *bool                          `json:"constrainMaximumConsecutiveWorkingDays,omitempty"`
	ConstrainMaximumConsecutiveWorkingWeekends       *bool                          `json:"constrainMaximumConsecutiveWorkingWeekends,omitempty"`
	ConstrainMaximumWorkingWeekendsPerPlanningPeriod *bool                          `json:"constrainMaximumWorkingWeekendsPerPlanningPeriod,omitempty"`
	ConstrainMinimumTimeBetweenShifts                *bool                          `json:"constrainMinimumTimeBetweenShifts,omitempty"`
	ConstrainPaidTimeGranularity                     *bool                          `json:"constrainPaidTimeGranularity,omitempty"`
	ConstrainWeeklyPaidTime                          *bool                          `json:"constrainWeeklyPaidTime,omitempty"`
	Enabled                                          *bool                          `json:"enabled,omitempty"`
	FlexibleWeeklyPaidTime                           *bool                          `json:"flexibleWeeklyPaidTime,omitempty"`
	Id                                               string                         `json:"id"`
	MaximumConsecutiveWorkingDays                    *int                           `json:"maximumConsecutiveWorkingDays,omitempty"`
	MaximumConsecutiveWorkingWeekends                *int                           `json:"maximumConsecutiveWorkingWeekends,omitempty"`
	MaximumDays                                      *int                           `json:"maximumDays,omitempty"`
	MaximumDaysOffPerPlanningPeriod                  *int                           `json:"maximumDaysOffPerPlanningPeriod,omitempty"`
	MaximumPaidMinutesPerPlanningPeriod              *int                           `json:"maximumPaidMinutesPerPlanningPeriod,omitempty"`
	MaximumWorkingWeekendsPerPlanningPeriod          *int                           `json:"maximumWorkingWeekendsPerPlanningPeriod,omitempty"`
	MinimumConsecutiveNonWorkingMinutesPerWeek       *int                           `json:"minimumConsecutiveNonWorkingMinutesPerWeek,omitempty"`
	MinimumDaysOffPerPlanningPeriod                  *int                           `json:"minimumDaysOffPerPlanningPeriod,omitempty"`
	MinimumPaidMinutesPerPlanningPeriod              *int                           `json:"minimumPaidMinutesPerPlanningPeriod,omitempty"`
	MinimumShiftStartDistanceMinutes                 *int                           `json:"minimumShiftStartDistanceMinutes,omitempty"`
	MinimumTimeBetweenShiftsMinutes                  *int                           `json:"minimumTimeBetweenShiftsMinutes,omitempty"`
	MinimumWorkingDaysPerWeek                        *int                           `json:"minimumWorkingDaysPerWeek,omitempty"`
	Name                                             *string                        `json:"name,omitempty"`
	OptionalDays                                     *SetWrapperDayOfWeek           `json:"optionalDays,omitempty"`
	PaidTimeGranularityMinutes                       *int                           `json:"paidTimeGranularityMinutes,omitempty"`
	SelfUri                                          *string                        `json:"selfUri,omitempty"`
	ShiftStartVariancePeriod                         *string                        `json:"shiftStartVariancePeriod,omitempty"`
	ShiftStartVarianceType                           *string                        `json:"shiftStartVarianceType,omitempty"`
	ShiftStartVariances                              *ListWrapperShiftStartVariance `json:"shiftStartVariances,omitempty"`
	Shifts                                           []*WorkPlanShift               `json:"shifts,omitempty"`
	Valid                                            *bool                          `json:"valid,omitempty"`
	WeeklyExactPaidMinutes                           *int                           `json:"weeklyExactPaidMinutes,omitempty"`
	WeeklyMaximumPaidMinutes                         *int                           `json:"weeklyMaximumPaidMinutes,omitempty"`
	WeeklyMinimumPaidMinutes                         *int                           `json:"weeklyMinimumPaidMinutes,omitempty"`
}
