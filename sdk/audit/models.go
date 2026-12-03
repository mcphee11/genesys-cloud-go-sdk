package audit

type AddressableEntityRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type AuditLogMessage struct {
	Action               string                `json:"action,omitempty"`
	Application          string                `json:"application,omitempty"`
	Client               *AddressableEntityRef `json:"client,omitempty"`
	Context              map[string]any        `json:"context,omitempty"`
	Entity               *DomainEntityRef      `json:"entity,omitempty"`
	EntityChanges        []*EntityChange       `json:"entityChanges,omitempty"`
	EntityType           string                `json:"entityType,omitempty"`
	EventDate            string                `json:"eventDate,omitempty"`
	Id                   string                `json:"id,omitempty"`
	InitiatingAction     *InitiatingAction     `json:"initiatingAction,omitempty"`
	Level                string                `json:"level,omitempty"`
	Message              *MessageInfo          `json:"message,omitempty"`
	PropertyChanges      []*PropertyChange     `json:"propertyChanges,omitempty"`
	RemoteIp             []string              `json:"remoteIp,omitempty"`
	ServiceName          string                `json:"serviceName,omitempty"`
	Status               string                `json:"status,omitempty"`
	TransactionInitiator bool                  `json:"transactionInitiator,omitempty"`
	User                 *DomainEntityRef      `json:"user,omitempty"`
	UserHomeOrgId        string                `json:"userHomeOrgId,omitempty"`
}

type AuditQueryEntity struct {
	Actions []string `json:"actions,omitempty"`
	Name    string   `json:"name,omitempty"`
}

type AuditQueryExecutionResultsResponse struct {
	Cursor   string             `json:"cursor,omitempty"`
	Entities []*AuditLogMessage `json:"entities,omitempty"`
	Id       string             `json:"id,omitempty"`
	PageSize int                `json:"pageSize,omitempty"`
}

type AuditQueryExecutionStatusResponse struct {
	Filters     []*AuditQueryFilter `json:"filters,omitempty"`
	Id          string              `json:"id,omitempty"`
	Interval    string              `json:"interval,omitempty"`
	ServiceName string              `json:"serviceName,omitempty"`
	Sort        []*AuditQuerySort   `json:"sort,omitempty"`
	StartDate   string              `json:"startDate,omitempty"`
	State       string              `json:"state,omitempty"`
}

type AuditQueryFilter struct {
	Property string `json:"property,omitempty"`
	Value    string `json:"value,omitempty"`
}

type AuditQueryRequest struct {
	Filters     []*AuditQueryFilter `json:"filters,omitempty"`
	Interval    string              `json:"interval,omitempty"`
	ServiceName string              `json:"serviceName,omitempty"`
	Sort        []*AuditQuerySort   `json:"sort,omitempty"`
}

type AuditQueryService struct {
	Entities []*AuditQueryEntity `json:"entities,omitempty"`
	Name     string              `json:"name,omitempty"`
}

type AuditQueryServiceMapping struct {
	Services []*AuditQueryService `json:"services,omitempty"`
}

type AuditQuerySort struct {
	Name      string `json:"name,omitempty"`
	SortOrder string `json:"sortOrder,omitempty"`
}

type AuditRealtimeQueryRequest struct {
	Filters     []*AuditQueryFilter `json:"filters,omitempty"`
	Interval    string              `json:"interval,omitempty"`
	PageNumber  int                 `json:"pageNumber,omitempty"`
	PageSize    int                 `json:"pageSize,omitempty"`
	ServiceName string              `json:"serviceName,omitempty"`
	Sort        []*AuditQuerySort   `json:"sort,omitempty"`
}

type AuditRealtimeQueryResultsResponse struct {
	Entities   []*AuditLogMessage `json:"entities,omitempty"`
	PageCount  int                `json:"pageCount,omitempty"`
	PageNumber int                `json:"pageNumber,omitempty"`
	PageSize   int                `json:"pageSize,omitempty"`
	Total      int64              `json:"total,omitempty"`
}

type AuditRealtimeRelatedRequest struct {
	AuditId      string            `json:"auditId,omitempty"`
	Sort         []*AuditQuerySort `json:"sort,omitempty"`
	TrustorOrgId string            `json:"trustorOrgId,omitempty"`
}

type AuditRealtimeRelatedResultsResponse struct {
	Entities []*AuditLogMessage `json:"entities,omitempty"`
}

type DomainEntityRef struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type EntityChange struct {
	EntityId   string   `json:"entityId,omitempty"`
	EntityName string   `json:"entityName,omitempty"`
	EntityType string   `json:"entityType,omitempty"`
	NewValues  []string `json:"newValues,omitempty"`
	OldValues  []string `json:"oldValues,omitempty"`
}

type InitiatingAction struct {
	ActionContext string `json:"actionContext,omitempty"`
	TransactionId string `json:"transactionId,omitempty"`
}

type MessageInfo struct {
	LocalizableMessageCode string         `json:"localizableMessageCode,omitempty"`
	Message                string         `json:"message,omitempty"`
	MessageParams          map[string]any `json:"messageParams,omitempty"`
	MessageWithParams      string         `json:"messageWithParams,omitempty"`
}

type PropertyChange struct {
	NewValues []string `json:"newValues,omitempty"`
	OldValues []string `json:"oldValues,omitempty"`
	Property  string   `json:"property,omitempty"`
}
