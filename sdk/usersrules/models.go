package usersrules

type UserReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type UsersRulesCreateRuleRequest struct {
	Criteria    []*UsersRulesCriteria `json:"criteria,omitempty"`
	Description string                `json:"description,omitempty"`
	Name        string                `json:"name,omitempty"`
	Type        string                `json:"type,omitempty"`
}

type UsersRulesCriteria struct {
	Group    []*UsersRulesGroupItem `json:"group,omitempty"`
	Id       string                 `json:"id,omitempty"`
	Operator string                 `json:"operator,omitempty"`
}

type UsersRulesDependent struct {
	CreatedBy      *UserReference             `json:"createdBy,omitempty"`
	CreatedDate    string                     `json:"createdDate,omitempty"`
	LastRun        *UsersRulesLastRunMetadata `json:"lastRun,omitempty"`
	RecentRunCount int64                      `json:"recentRunCount,omitempty"`
	Rule           *UsersRulesDependentRule   `json:"rule,omitempty"`
	SelfUri        string                     `json:"selfUri,omitempty"`
	Type           string                     `json:"type,omitempty"`
	TypeId         string                     `json:"typeId,omitempty"`
}

type UsersRulesDependentList struct {
	Entities    []*UsersRulesDependent `json:"entities,omitempty"`
	FirstUri    string                 `json:"firstUri,omitempty"`
	LastUri     string                 `json:"lastUri,omitempty"`
	NextUri     string                 `json:"nextUri,omitempty"`
	PageCount   int                    `json:"pageCount,omitempty"`
	PageNumber  int                    `json:"pageNumber,omitempty"`
	PageSize    int                    `json:"pageSize,omitempty"`
	PreviousUri string                 `json:"previousUri,omitempty"`
	SelfUri     string                 `json:"selfUri,omitempty"`
	Total       int64                  `json:"total,omitempty"`
}

type UsersRulesDependentRule struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type UsersRulesGroupItem struct {
	Container string             `json:"container,omitempty"`
	Id        string             `json:"id,omitempty"`
	Operator  string             `json:"operator,omitempty"`
	Values    []*UsersRulesValue `json:"values,omitempty"`
}

type UsersRulesLastRunMetadata struct {
	CreatedBy   *UserReference `json:"createdBy,omitempty"`
	CreatedDate string         `json:"createdDate,omitempty"`
	Id          string         `json:"id,omitempty"`
	ResultCount int64          `json:"resultCount,omitempty"`
}

type UsersRulesLockedCriteriaSettingsCriteria struct {
	Group    []*UsersRulesLockedCriteriaSettingsGroup `json:"group,omitempty"`
	Operator string                                   `json:"operator,omitempty"`
}

type UsersRulesLockedCriteriaSettingsGroup struct {
	Container  string   `json:"container,omitempty"`
	MaxIdCount int64    `json:"maxIdCount,omitempty"`
	Operators  []string `json:"operators,omitempty"`
}

type UsersRulesQueryResponse struct {
	Entities    []*UserReference `json:"entities,omitempty"`
	NextUri     string           `json:"nextUri,omitempty"`
	PageNumber  int              `json:"pageNumber,omitempty"`
	PageSize    int              `json:"pageSize,omitempty"`
	PreviousUri string           `json:"previousUri,omitempty"`
	SelfUri     string           `json:"selfUri,omitempty"`
}

type UsersRulesQueryRuleRequest struct {
	Criteria []*UsersRulesCriteria `json:"criteria,omitempty"`
	Type     string                `json:"type,omitempty"`
	UserIds  []string              `json:"userIds,omitempty"`
}

type UsersRulesRule struct {
	CreatedBy      *UserReference             `json:"createdBy,omitempty"`
	CreatedDate    string                     `json:"createdDate,omitempty"`
	Criteria       []*UsersRulesCriteria      `json:"criteria,omitempty"`
	DependentCount int64                      `json:"dependentCount,omitempty"`
	Description    string                     `json:"description,omitempty"`
	Id             string                     `json:"id,omitempty"`
	LastRun        *UsersRulesLastRunMetadata `json:"lastRun,omitempty"`
	ModifiedBy     *UserReference             `json:"modifiedBy,omitempty"`
	ModifiedDate   string                     `json:"modifiedDate,omitempty"`
	Name           string                     `json:"name,omitempty"`
	RecentRunCount int64                      `json:"recentRunCount,omitempty"`
	SelfUri        string                     `json:"selfUri,omitempty"`
	Type           string                     `json:"type,omitempty"`
}

type UsersRulesRuleList struct {
	Entities    []*UsersRulesRule `json:"entities,omitempty"`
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

type UsersRulesRuleSettings struct {
	AllowedContainers []string                                    `json:"allowedContainers,omitempty"`
	LockedCriteria    []*UsersRulesLockedCriteriaSettingsCriteria `json:"lockedCriteria,omitempty"`
}

type UsersRulesUpdateRuleRequest struct {
	Criteria       []*UsersRulesCriteria `json:"criteria,omitempty"`
	Description    string                `json:"description,omitempty"`
	LockedCriteria []*UsersRulesCriteria `json:"lockedCriteria,omitempty"`
	Name           string                `json:"name,omitempty"`
}

type UsersRulesValue struct {
	ContextId string   `json:"contextId,omitempty"`
	Ids       []string `json:"ids,omitempty"`
}
