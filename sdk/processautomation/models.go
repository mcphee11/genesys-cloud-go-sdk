package processautomation

type CreateScheduledTriggerRequest struct {
	Description string           `json:"description,omitempty"`
	Enabled     bool             `json:"enabled,omitempty"`
	Name        string           `json:"name,omitempty"`
	Schedule    *TriggerSchedule `json:"schedule,omitempty"`
	Target      *TriggerTarget   `json:"target,omitempty"`
}

type CreateTriggerRequest struct {
	DelayBySeconds  int              `json:"delayBySeconds,omitempty"`
	Description     string           `json:"description,omitempty"`
	Enabled         bool             `json:"enabled,omitempty"`
	EventTTLSeconds int              `json:"eventTTLSeconds,omitempty"`
	MatchCriteria   []*MatchCriteria `json:"matchCriteria,omitempty"`
	Name            string           `json:"name,omitempty"`
	Target          *TriggerTarget   `json:"target,omitempty"`
	TopicName       string           `json:"topicName,omitempty"`
}

type JsonNode struct {
}

type MatchCriteria struct {
	JsonPath string      `json:"jsonPath,omitempty"`
	Operator string      `json:"operator,omitempty"`
	Value    *JsonNode   `json:"value,omitempty"`
	Values   []*JsonNode `json:"values,omitempty"`
}

type MatchCriteriaTestResult struct {
	GeneratedJsonPathCondition string             `json:"generatedJsonPathCondition,omitempty"`
	JsonPath                   string             `json:"jsonPath,omitempty"`
	JsonPathExtraction         []*MatchTestResult `json:"jsonPathExtraction,omitempty"`
	Match                      bool               `json:"match,omitempty"`
	Operator                   string             `json:"operator,omitempty"`
	Value                      *JsonNode          `json:"value,omitempty"`
	Values                     []*JsonNode        `json:"values,omitempty"`
}

type MatchTestResult struct {
	Path  string    `json:"path,omitempty"`
	Value *JsonNode `json:"value,omitempty"`
}

type ScheduledTrigger struct {
	Description string           `json:"description,omitempty"`
	Enabled     bool             `json:"enabled,omitempty"`
	Id          string           `json:"id,omitempty"`
	Name        string           `json:"name,omitempty"`
	Schedule    *TriggerSchedule `json:"schedule,omitempty"`
	SelfUri     string           `json:"selfUri,omitempty"`
	Target      *TriggerTarget   `json:"target,omitempty"`
	Version     int64            `json:"version,omitempty"`
}

type ScheduledTriggerEntityListing struct {
	Entities    []*ScheduledTrigger `json:"entities,omitempty"`
	NextUri     string              `json:"nextUri,omitempty"`
	PreviousUri string              `json:"previousUri,omitempty"`
	SelfUri     string              `json:"selfUri,omitempty"`
}

type TestMatchesEventOperation struct {
	MatchedTriggers   []*TestModeTrigger `json:"matchedTriggers,omitempty"`
	Name              string             `json:"name,omitempty"`
	Step              int                `json:"step,omitempty"`
	UnmatchedTriggers []*TestModeTrigger `json:"unmatchedTriggers,omitempty"`
}

type TestMatchesOperation struct {
	Details []*MatchCriteriaTestResult `json:"details,omitempty"`
	Matches bool                       `json:"matches,omitempty"`
	Name    string                     `json:"name,omitempty"`
	Step    int                        `json:"step,omitempty"`
}

type TestModeEventResults struct {
	SchemaValidation       *TestSchemaOperation       `json:"schemaValidation,omitempty"`
	TriggerMatchValidation *TestMatchesEventOperation `json:"triggerMatchValidation,omitempty"`
}

type TestModeResults struct {
	JsonPathValidation *TestMatchesOperation `json:"jsonPathValidation,omitempty"`
	SchemaValidation   *TestSchemaOperation  `json:"schemaValidation,omitempty"`
	TargetValidation   *TestTargetOperation  `json:"targetValidation,omitempty"`
	TriggerMatches     bool                  `json:"triggerMatches,omitempty"`
}

type TestModeTrigger struct {
	Enabled bool   `json:"enabled,omitempty"`
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type TestSchemaOperation struct {
	Details []string `json:"details,omitempty"`
	Matches bool     `json:"matches,omitempty"`
	Name    string   `json:"name,omitempty"`
	Step    int      `json:"step,omitempty"`
}

type TestTargetOperation struct {
	Details []string `json:"details,omitempty"`
	Matches bool     `json:"matches,omitempty"`
	Name    string   `json:"name,omitempty"`
	Step    int      `json:"step,omitempty"`
}

type TopicCursorEntityListing struct {
	Entities    []string `json:"entities,omitempty"`
	NextUri     string   `json:"nextUri,omitempty"`
	PreviousUri string   `json:"previousUri,omitempty"`
	SelfUri     string   `json:"selfUri,omitempty"`
}

type Trigger struct {
	DelayBySeconds  int              `json:"delayBySeconds,omitempty"`
	Description     string           `json:"description,omitempty"`
	Enabled         bool             `json:"enabled,omitempty"`
	EventTTLSeconds int              `json:"eventTTLSeconds,omitempty"`
	Id              string           `json:"id,omitempty"`
	MatchCriteria   []*MatchCriteria `json:"matchCriteria,omitempty"`
	Name            string           `json:"name,omitempty"`
	SelfUri         string           `json:"selfUri,omitempty"`
	Target          *TriggerTarget   `json:"target,omitempty"`
	TopicName       string           `json:"topicName,omitempty"`
	Version         int64            `json:"version,omitempty"`
}

type TriggerEntityListing struct {
	Entities    []*Trigger `json:"entities,omitempty"`
	NextUri     string     `json:"nextUri,omitempty"`
	PreviousUri string     `json:"previousUri,omitempty"`
	SelfUri     string     `json:"selfUri,omitempty"`
}

type TriggerSchedule struct {
	DaysOfMonth string `json:"daysOfMonth,omitempty"`
	DaysOfWeek  string `json:"daysOfWeek,omitempty"`
	Hours       string `json:"hours,omitempty"`
	Minutes     string `json:"minutes,omitempty"`
	Months      string `json:"months,omitempty"`
	Timezone    string `json:"timezone,omitempty"`
}

type TriggerTarget struct {
	Id                     string                  `json:"id,omitempty"`
	Type                   string                  `json:"type,omitempty"`
	WorkflowTargetSettings *WorkflowTargetSettings `json:"workflowTargetSettings,omitempty"`
}

type UpdateScheduledTriggerRequest struct {
	Description string           `json:"description,omitempty"`
	Enabled     bool             `json:"enabled,omitempty"`
	Name        string           `json:"name,omitempty"`
	Schedule    *TriggerSchedule `json:"schedule,omitempty"`
	Target      *TriggerTarget   `json:"target,omitempty"`
	Version     int64            `json:"version,omitempty"`
}

type UpdateTriggerRequest struct {
	DelayBySeconds  int              `json:"delayBySeconds,omitempty"`
	Description     string           `json:"description,omitempty"`
	Enabled         bool             `json:"enabled,omitempty"`
	EventTTLSeconds int              `json:"eventTTLSeconds,omitempty"`
	MatchCriteria   []*MatchCriteria `json:"matchCriteria,omitempty"`
	Name            string           `json:"name,omitempty"`
	Target          *TriggerTarget   `json:"target,omitempty"`
	TopicName       string           `json:"topicName,omitempty"`
	Version         int64            `json:"version,omitempty"`
}

type WorkflowTargetSettings struct {
	DataFormat string `json:"dataFormat,omitempty"`
}
