package alerting

type AddressableEntityRef struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type AlertListing struct {
	Entities    []*CommonAlert `json:"entities,omitempty"`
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

type AlertNotification struct {
	Locale            *string  `json:"locale,omitempty"`
	NotificationTypes []string `json:"notificationTypes"`
	Recipient         string   `json:"recipient"`
}

type AlertRequest struct {
	DateEnd      *string       `json:"dateEnd,omitempty"`
	DateStart    *string       `json:"dateStart,omitempty"`
	Type         string        `json:"type"`
	Unread       *UnreadFields `json:"unread,omitempty"`
	ValidRequest *bool         `json:"validRequest,omitempty"`
}

type AlertRuleProperties struct {
	Id   *string `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
	Type string  `json:"type"`
}

type AlertSummary struct {
	AnomalyEvent           *AnomalyEventSummary  `json:"anomalyEvent,omitempty"`
	Conversation           *AddressableEntityRef `json:"conversation,omitempty"`
	Entities               []*AlertSummaryEntity `json:"entities"`
	EntitiesAreTeamMembers bool                  `json:"entitiesAreTeamMembers"`
	MetricType             string                `json:"metricType"`
}

type AlertSummaryEntity struct {
	Alerting   bool                  `json:"alerting"`
	EntityType string                `json:"entityType"`
	Group      *AddressableEntityRef `json:"group,omitempty"`
	Queue      *AddressableEntityRef `json:"queue,omitempty"`
	Team       *AddressableEntityRef `json:"team,omitempty"`
	User       *AddressableEntityRef `json:"user,omitempty"`
}

type AlertingUnreadStatus struct {
	Unread bool `json:"unread"`
}

type AnomalyEventSummary struct {
	ActualValue     float64 `json:"actualValue"`
	AnomalyScore    float64 `json:"anomalyScore"`
	ExpectedValue   float64 `json:"expectedValue"`
	MediaType       string  `json:"mediaType"`
	MetricName      string  `json:"metricName"`
	MetricValueType string  `json:"metricValueType"`
	QueueName       string  `json:"queueName"`
}

type BulkError struct {
	Code    *string `json:"code,omitempty"`
	Message *string `json:"message,omitempty"`
}

type BulkResponse struct {
	ErrorCount   *int          `json:"errorCount,omitempty"`
	ErrorIndexes []int         `json:"errorIndexes,omitempty"`
	Results      []*BulkResult `json:"results,omitempty"`
}

type BulkResult struct {
	Entity map[string]any `json:"entity,omitempty"`
	Error  *BulkError     `json:"error,omitempty"`
}

type CommonAlert struct {
	Active                    bool                  `json:"active"`
	AlertSummary              *AlertSummary         `json:"alertSummary,omitempty"`
	Conditions                *CommonRuleConditions `json:"conditions"`
	ConversationId            *string               `json:"conversationId,omitempty"`
	DateEnd                   *string               `json:"dateEnd,omitempty"`
	DateMutedUntil            string                `json:"dateMutedUntil"`
	DateSnoozedUntil          string                `json:"dateSnoozedUntil"`
	DateStart                 string                `json:"dateStart"`
	Id                        *string               `json:"id,omitempty"`
	Muted                     bool                  `json:"muted"`
	Name                      *string               `json:"name,omitempty"`
	Notifications             []*AlertNotification  `json:"notifications"`
	Rule                      *AlertRuleProperties  `json:"rule"`
	RuleUri                   *string               `json:"ruleUri,omitempty"`
	SelfUri                   *string               `json:"selfUri,omitempty"`
	Snoozed                   bool                  `json:"snoozed"`
	Unread                    bool                  `json:"unread"`
	User                      *UserReference        `json:"user"`
	WaitBetweenNotificationMs int64                 `json:"waitBetweenNotificationMs"`
}

type CommonAlertBulkUpdateRequest struct {
	AlertIds   []string          `json:"alertIds"`
	MuteSnooze *MuteSnoozeFields `json:"muteSnooze,omitempty"`
	Type       string            `json:"type"`
	Unread     *UnreadFields     `json:"unread,omitempty"`
}

type CommonAllAlertUpdateRequest struct {
	Type   string        `json:"type"`
	Unread *UnreadFields `json:"unread,omitempty"`
}

type CommonRule struct {
	Conditions                    *CommonRuleConditions `json:"conditions,omitempty"`
	DateCreated                   *string               `json:"dateCreated,omitempty"`
	DateEndMute                   *string               `json:"dateEndMute,omitempty"`
	DateLastModified              *string               `json:"dateLastModified,omitempty"`
	DateStartMute                 *string               `json:"dateStartMute,omitempty"`
	Description                   *string               `json:"description,omitempty"`
	Enabled                       *bool                 `json:"enabled,omitempty"`
	Id                            *string               `json:"id,omitempty"`
	InAlarm                       *bool                 `json:"inAlarm,omitempty"`
	Muted                         *bool                 `json:"muted,omitempty"`
	Name                          string                `json:"name"`
	Notifications                 []*AlertNotification  `json:"notifications,omitempty"`
	SelfUri                       *string               `json:"selfUri,omitempty"`
	SendExitingAlarmNotifications *bool                 `json:"sendExitingAlarmNotifications,omitempty"`
	Type                          string                `json:"type"`
	User                          *UserReference        `json:"user,omitempty"`
	Version                       *int                  `json:"version,omitempty"`
	WaitBetweenNotificationMs     *int64                `json:"waitBetweenNotificationMs,omitempty"`
}

type CommonRuleBulkDeleteRequest struct {
	RuleIds []string `json:"ruleIds"`
}

type CommonRuleBulkUpdateNotificationsRequest struct {
	Properties    *ModifiableRuleProperties `json:"properties,omitempty"`
	RuleIds       []string                  `json:"ruleIds"`
	TypesToAdd    []string                  `json:"typesToAdd,omitempty"`
	TypesToRemove []string                  `json:"typesToRemove,omitempty"`
}

type CommonRuleConditions struct {
	Clauses    []*CommonRuleConditions `json:"clauses,omitempty"`
	Id         *string                 `json:"id,omitempty"`
	Predicates []*CommonRulePredicate  `json:"predicates"`
	Type       string                  `json:"type"`
}

type CommonRuleContainer struct {
	Entities    []*CommonRule `json:"entities,omitempty"`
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

type CommonRulePredicate struct {
	Characteristic     *string                    `json:"characteristic,omitempty"`
	ComparisonOperator string                     `json:"comparisonOperator"`
	Entity             *CommonRulePredicateEntity `json:"entity"`
	MediaType          *string                    `json:"mediaType,omitempty"`
	Metric             string                     `json:"metric"`
	MetricType         string                     `json:"metricType"`
	MetricValueType    string                     `json:"metricValueType"`
	Status             *string                    `json:"status,omitempty"`
	Topic              *string                    `json:"topic,omitempty"`
	Value              float64                    `json:"value"`
}

type CommonRulePredicateEntity struct {
	EntityType string                `json:"entityType"`
	Group      *AddressableEntityRef `json:"group,omitempty"`
	Queue      *AddressableEntityRef `json:"queue,omitempty"`
	Team       *AddressableEntityRef `json:"team,omitempty"`
	User       *AddressableEntityRef `json:"user,omitempty"`
}

type Empty struct {
}

type GetAlertQuery struct {
	AlertStatus  *string `json:"alertStatus,omitempty"`
	PageNumber   *int    `json:"pageNumber,omitempty"`
	PageSize     *int    `json:"pageSize,omitempty"`
	QueryType    string  `json:"queryType"`
	RuleType     string  `json:"ruleType"`
	SortBy       *string `json:"sortBy,omitempty"`
	SortOrder    *string `json:"sortOrder,omitempty"`
	ViewedStatus *string `json:"viewedStatus,omitempty"`
}

type GetRulesQuery struct {
	EnabledType    *string `json:"enabledType,omitempty"`
	NameSearchType *string `json:"nameSearchType,omitempty"`
	PageNumber     *int    `json:"pageNumber,omitempty"`
	PageSize       *int    `json:"pageSize,omitempty"`
	QueryType      string  `json:"queryType"`
	RuleName       *string `json:"ruleName,omitempty"`
	RuleType       string  `json:"ruleType"`
	SortBy         *string `json:"sortBy,omitempty"`
	SortOrder      *string `json:"sortOrder,omitempty"`
}

type ModifiableRuleProperties struct {
	Conditions                    *CommonRuleConditions `json:"conditions,omitempty"`
	DateEndMute                   *string               `json:"dateEndMute,omitempty"`
	DateStartMute                 *string               `json:"dateStartMute,omitempty"`
	Description                   *string               `json:"description,omitempty"`
	Enabled                       *bool                 `json:"enabled,omitempty"`
	Id                            *string               `json:"id,omitempty"`
	Muted                         *bool                 `json:"muted,omitempty"`
	Name                          string                `json:"name"`
	Notifications                 []*AlertNotification  `json:"notifications,omitempty"`
	SelfUri                       *string               `json:"selfUri,omitempty"`
	SendExitingAlarmNotifications *bool                 `json:"sendExitingAlarmNotifications,omitempty"`
	WaitBetweenNotificationMs     *int64                `json:"waitBetweenNotificationMs,omitempty"`
}

type MuteSnoozeFields struct {
	DateEnd   string `json:"dateEnd"`
	DateStart string `json:"dateStart"`
}

type UnreadFields struct {
	State bool `json:"state"`
}

type UserReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}
