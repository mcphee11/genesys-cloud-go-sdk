package coaching

type AddConversationRequest struct {
	ConversationId string `json:"conversationId,omitempty"`
}

type AddConversationResponse struct {
	Appointment  *CoachingAppointmentReference `json:"appointment,omitempty"`
	Conversation *ConversationReference        `json:"conversation,omitempty"`
}

type AvailableTime struct {
	ActivityCategory string                `json:"activityCategory,omitempty"`
	DateStart        string                `json:"dateStart,omitempty"`
	IsPaid           bool                  `json:"isPaid,omitempty"`
	LengthInMinutes  int                   `json:"lengthInMinutes,omitempty"`
	WfmSchedule      *WfmScheduleReference `json:"wfmSchedule,omitempty"`
}

type CoachingAnnotation struct {
	AccessType   string         `json:"accessType,omitempty"`
	CreatedBy    *UserReference `json:"createdBy,omitempty"`
	DateCreated  string         `json:"dateCreated,omitempty"`
	DateModified string         `json:"dateModified,omitempty"`
	Id           string         `json:"id,omitempty"`
	IsDeleted    bool           `json:"isDeleted,omitempty"`
	ModifiedBy   *UserReference `json:"modifiedBy,omitempty"`
	SelfUri      string         `json:"selfUri,omitempty"`
	Text         string         `json:"text,omitempty"`
}

type CoachingAnnotationCreateRequest struct {
	AccessType string `json:"accessType,omitempty"`
	Text       string `json:"text,omitempty"`
}

type CoachingAnnotationList struct {
	Entities    []*CoachingAnnotation `json:"entities,omitempty"`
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

type CoachingAppointmentAggregateRequest struct {
	Filter   *QueryRequestFilter `json:"filter,omitempty"`
	GroupBy  []string            `json:"groupBy,omitempty"`
	Interval string              `json:"interval,omitempty"`
	Metrics  []string            `json:"metrics,omitempty"`
}

type CoachingAppointmentAggregateResponse struct {
	Results []*QueryResponseGroupedData `json:"results,omitempty"`
}

type CoachingAppointmentReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type CoachingAppointmentResponse struct {
	Attendees         []*UserReference         `json:"attendees,omitempty"`
	Conversations     []*ConversationReference `json:"conversations,omitempty"`
	CreatedBy         *UserReference           `json:"createdBy,omitempty"`
	DateCompleted     string                   `json:"dateCompleted,omitempty"`
	DateCreated       string                   `json:"dateCreated,omitempty"`
	DateModified      string                   `json:"dateModified,omitempty"`
	DateStart         string                   `json:"dateStart,omitempty"`
	Description       string                   `json:"description,omitempty"`
	Documents         []*DocumentReference     `json:"documents,omitempty"`
	ExternalLinks     []string                 `json:"externalLinks,omitempty"`
	Facilitator       *UserReference           `json:"facilitator,omitempty"`
	Id                string                   `json:"id,omitempty"`
	IsOverdue         bool                     `json:"isOverdue,omitempty"`
	LengthInMinutes   int                      `json:"lengthInMinutes,omitempty"`
	Location          string                   `json:"location,omitempty"`
	ModifiedBy        *UserReference           `json:"modifiedBy,omitempty"`
	Name              string                   `json:"name,omitempty"`
	SelfUri           string                   `json:"selfUri,omitempty"`
	ShareInsightsData bool                     `json:"shareInsightsData,omitempty"`
	Status            string                   `json:"status,omitempty"`
	WfmSchedule       *WfmScheduleReference    `json:"wfmSchedule,omitempty"`
}

type CoachingAppointmentResponseList struct {
	Entities    []*CoachingAppointmentResponse `json:"entities,omitempty"`
	FirstUri    string                         `json:"firstUri,omitempty"`
	LastUri     string                         `json:"lastUri,omitempty"`
	NextUri     string                         `json:"nextUri,omitempty"`
	PageCount   int                            `json:"pageCount,omitempty"`
	PageNumber  int                            `json:"pageNumber,omitempty"`
	PageSize    int                            `json:"pageSize,omitempty"`
	PreviousUri string                         `json:"previousUri,omitempty"`
	SelfUri     string                         `json:"selfUri,omitempty"`
	Total       int64                          `json:"total,omitempty"`
}

type CoachingAppointmentStatusRequest struct {
	Status string `json:"status,omitempty"`
}

type CoachingAppointmentStatusResponse struct {
	Appointment *CoachingAppointmentReference `json:"appointment,omitempty"`
	CreatedBy   *UserReference                `json:"createdBy,omitempty"`
	DateCreated string                        `json:"dateCreated,omitempty"`
	Status      string                        `json:"status,omitempty"`
}

type CoachingAppointmentStatusResponseList struct {
	Entities   []*CoachingAppointmentStatusResponse `json:"entities,omitempty"`
	PageCount  int                                  `json:"pageCount,omitempty"`
	PageNumber int                                  `json:"pageNumber,omitempty"`
	PageSize   int                                  `json:"pageSize,omitempty"`
	Total      int64                                `json:"total,omitempty"`
}

type CoachingNotification struct {
	ActionType      string                       `json:"actionType,omitempty"`
	Appointment     *CoachingAppointmentResponse `json:"appointment,omitempty"`
	DateStart       string                       `json:"dateStart,omitempty"`
	Id              string                       `json:"id,omitempty"`
	LengthInMinutes int                          `json:"lengthInMinutes,omitempty"`
	MarkedAsRead    bool                         `json:"markedAsRead,omitempty"`
	Name            string                       `json:"name,omitempty"`
	Relationship    string                       `json:"relationship,omitempty"`
	SelfUri         string                       `json:"selfUri,omitempty"`
	Status          string                       `json:"status,omitempty"`
	User            *UserReference               `json:"user,omitempty"`
}

type CoachingNotificationList struct {
	Entities    []*CoachingNotification `json:"entities,omitempty"`
	FirstUri    string                  `json:"firstUri,omitempty"`
	LastUri     string                  `json:"lastUri,omitempty"`
	NextUri     string                  `json:"nextUri,omitempty"`
	PageCount   int                     `json:"pageCount,omitempty"`
	PageNumber  int                     `json:"pageNumber,omitempty"`
	PageSize    int                     `json:"pageSize,omitempty"`
	PreviousUri string                  `json:"previousUri,omitempty"`
	SelfUri     string                  `json:"selfUri,omitempty"`
	Total       int64                   `json:"total,omitempty"`
}

type CoachingScheduleSlotsJobRequest struct {
	ActivityCodeId  string   `json:"activityCodeId,omitempty"`
	AttendeeIds     []string `json:"attendeeIds,omitempty"`
	FacilitatorIds  []string `json:"facilitatorIds,omitempty"`
	Intervals       []string `json:"intervals,omitempty"`
	LengthInMinutes int      `json:"lengthInMinutes,omitempty"`
	SlotsType       string   `json:"slotsType,omitempty"`
}

type CoachingScheduleSlotsJobResponse struct {
	ActivityCodeId  string                            `json:"activityCodeId,omitempty"`
	AttendeeIds     []string                          `json:"attendeeIds,omitempty"`
	BusinessUnitId  string                            `json:"businessUnitId,omitempty"`
	FacilitatorIds  []string                          `json:"facilitatorIds,omitempty"`
	Id              string                            `json:"id,omitempty"`
	LengthInMinutes int                               `json:"lengthInMinutes,omitempty"`
	Results         []*CoachingScheduleSlotsJobResult `json:"results,omitempty"`
	SelfUri         string                            `json:"selfUri,omitempty"`
	SlotsType       string                            `json:"slotsType,omitempty"`
}

type CoachingScheduleSlotsJobResult struct {
	HasConflict bool                          `json:"hasConflict,omitempty"`
	Interval    string                        `json:"interval,omitempty"`
	Slot        *CoachingScheduleSlotsJobSlot `json:"slot,omitempty"`
	Status      string                        `json:"status,omitempty"`
}

type CoachingScheduleSlotsJobSchedule struct {
	Id        string `json:"id,omitempty"`
	SelfUri   string `json:"selfUri,omitempty"`
	WeekCount int    `json:"weekCount,omitempty"`
	WeekDate  string `json:"weekDate,omitempty"`
}

type CoachingScheduleSlotsJobSlot struct {
	DateStart string                            `json:"dateStart,omitempty"`
	Schedule  *CoachingScheduleSlotsJobSchedule `json:"schedule,omitempty"`
}

type CoachingSlot struct {
	DateStart          string                `json:"dateStart,omitempty"`
	DifferenceRating   string                `json:"differenceRating,omitempty"`
	LengthInMinutes    int                   `json:"lengthInMinutes,omitempty"`
	StaffingDifference float64               `json:"staffingDifference,omitempty"`
	WfmSchedule        *WfmScheduleReference `json:"wfmSchedule,omitempty"`
}

type CoachingSlotsRequest struct {
	AttendeeIds                 []string `json:"attendeeIds,omitempty"`
	FacilitatorIds              []string `json:"facilitatorIds,omitempty"`
	InterruptibleAppointmentIds []string `json:"interruptibleAppointmentIds,omitempty"`
	Interval                    string   `json:"interval,omitempty"`
	LengthInMinutes             int      `json:"lengthInMinutes,omitempty"`
}

type CoachingSlotsResponse struct {
	AttendeeSchedules     []*UserAvailableTimes  `json:"attendeeSchedules,omitempty"`
	FacilitatorSchedules  []*UserAvailableTimes  `json:"facilitatorSchedules,omitempty"`
	SuggestedSlots        []*CoachingSlot        `json:"suggestedSlots,omitempty"`
	WfmScheduleActivities []*WfmScheduleActivity `json:"wfmScheduleActivities,omitempty"`
}

type ConversationReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type CreateCoachingAppointmentRequest struct {
	AddToSchedule     bool                  `json:"addToSchedule,omitempty"`
	AttendeeIds       []string              `json:"attendeeIds,omitempty"`
	ConversationIds   []string              `json:"conversationIds,omitempty"`
	DateStart         string                `json:"dateStart,omitempty"`
	Description       string                `json:"description,omitempty"`
	DocumentIds       []string              `json:"documentIds,omitempty"`
	ExternalLinks     []string              `json:"externalLinks,omitempty"`
	FacilitatorId     string                `json:"facilitatorId,omitempty"`
	LengthInMinutes   int                   `json:"lengthInMinutes,omitempty"`
	Location          string                `json:"location,omitempty"`
	Name              string                `json:"name,omitempty"`
	ShareInsightsData bool                  `json:"shareInsightsData,omitempty"`
	WfmSchedule       *WfmScheduleReference `json:"wfmSchedule,omitempty"`
}

type DocumentReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type FullDayTimeOffMarker struct {
	ActivityCodeId   string `json:"activityCodeId,omitempty"`
	BusinessUnitDate string `json:"businessUnitDate,omitempty"`
	Description      string `json:"description,omitempty"`
	LengthMinutes    int    `json:"lengthMinutes,omitempty"`
	Paid             bool   `json:"paid,omitempty"`
	TimeOffRequestId string `json:"timeOffRequestId,omitempty"`
}

type QueryRequestClause struct {
	Predicates []*QueryRequestPredicate `json:"predicates,omitempty"`
	Type       string                   `json:"type,omitempty"`
}

type QueryRequestFilter struct {
	Clauses []*QueryRequestClause `json:"clauses,omitempty"`
	Type    string                `json:"type,omitempty"`
}

type QueryRequestPredicate struct {
	Dimension string `json:"dimension,omitempty"`
	Value     string `json:"value,omitempty"`
}

type QueryResponseData struct {
	Interval string                 `json:"interval,omitempty"`
	Metrics  []*QueryResponseMetric `json:"metrics,omitempty"`
}

type QueryResponseGroupedData struct {
	Data  []*QueryResponseData `json:"data,omitempty"`
	Group map[string]any       `json:"group,omitempty"`
}

type QueryResponseMetric struct {
	Metric string              `json:"metric,omitempty"`
	Stats  *QueryResponseStats `json:"stats,omitempty"`
}

type QueryResponseStats struct {
	Count int `json:"count,omitempty"`
}

type ScheduleActivity struct {
	ActivityCodeId       string `json:"activityCodeId,omitempty"`
	DateStart            string `json:"dateStart,omitempty"`
	Description          string `json:"description,omitempty"`
	ExternalActivityId   string `json:"externalActivityId,omitempty"`
	ExternalActivityType string `json:"externalActivityType,omitempty"`
	LengthMinutes        int    `json:"lengthMinutes,omitempty"`
	Paid                 bool   `json:"paid,omitempty"`
	TimeOffRequestId     string `json:"timeOffRequestId,omitempty"`
}

type UpdateCoachingAppointmentRequest struct {
	AddToSchedule     bool                  `json:"addToSchedule,omitempty"`
	ConversationIds   []string              `json:"conversationIds,omitempty"`
	DateStart         string                `json:"dateStart,omitempty"`
	Description       string                `json:"description,omitempty"`
	DocumentIds       []string              `json:"documentIds,omitempty"`
	ExternalLinks     []string              `json:"externalLinks,omitempty"`
	LengthInMinutes   int                   `json:"lengthInMinutes,omitempty"`
	Location          string                `json:"location,omitempty"`
	Name              string                `json:"name,omitempty"`
	ShareInsightsData bool                  `json:"shareInsightsData,omitempty"`
	Status            string                `json:"status,omitempty"`
	WfmSchedule       *WfmScheduleReference `json:"wfmSchedule,omitempty"`
}

type UserAvailableTimes struct {
	AvailableTimes []*AvailableTime `json:"availableTimes,omitempty"`
	User           *UserReference   `json:"user,omitempty"`
}

type UserReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WfmBusinessUnitReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WfmScheduleActivity struct {
	Activities            []*ScheduleActivity     `json:"activities,omitempty"`
	FullDayTimeOffMarkers []*FullDayTimeOffMarker `json:"fullDayTimeOffMarkers,omitempty"`
	UserReference         *UserReference          `json:"userReference,omitempty"`
}

type WfmScheduleReference struct {
	BusinessUnit *WfmBusinessUnitReference `json:"businessUnit,omitempty"`
	Id           string                    `json:"id,omitempty"`
	SelfUri      string                    `json:"selfUri,omitempty"`
	WeekDate     string                    `json:"weekDate,omitempty"`
}
