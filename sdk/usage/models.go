package usage

type ApiUsageOrganizationQuery struct {
	Granularity *string  `json:"granularity,omitempty"`
	GroupBy     []string `json:"groupBy,omitempty"`
	Interval    string   `json:"interval"`
	Metrics     []string `json:"metrics,omitempty"`
}

type ApiUsageQueryResult struct {
	Cursors     *Cursors       `json:"cursors,omitempty"`
	QueryStatus *string        `json:"queryStatus,omitempty"`
	Results     []*ApiUsageRow `json:"results,omitempty"`
}

type ApiUsageRow struct {
	ClientId       *string `json:"clientId,omitempty"`
	ClientName     *string `json:"clientName,omitempty"`
	Date           *string `json:"date,omitempty"`
	HttpMethod     *string `json:"httpMethod,omitempty"`
	OrganizationId *string `json:"organizationId,omitempty"`
	Requests       *int64  `json:"requests,omitempty"`
	Status200      *int64  `json:"status200,omitempty"`
	Status300      *int64  `json:"status300,omitempty"`
	Status400      *int64  `json:"status400,omitempty"`
	Status429      *int64  `json:"status429,omitempty"`
	Status500      *int64  `json:"status500,omitempty"`
	TemplateUri    *string `json:"templateUri,omitempty"`
	UserId         *string `json:"userId,omitempty"`
}

type ApiUsageSimpleSearch struct {
	HttpMethods      []string `json:"httpMethods,omitempty"`
	Interval         string   `json:"interval"`
	Metrics          []string `json:"metrics,omitempty"`
	OauthClientNames []string `json:"oauthClientNames,omitempty"`
	TemplateUris     []string `json:"templateUris,omitempty"`
}

type ClientPublicApiUsage struct {
	Date           *string `json:"date,omitempty"`
	HttpMethod     *string `json:"httpMethod,omitempty"`
	OrganizationId *string `json:"organizationId,omitempty"`
	Platform       *string `json:"platform,omitempty"`
	RequestCount   *int64  `json:"requestCount,omitempty"`
	Status200      *int64  `json:"status200,omitempty"`
	Status300      *int64  `json:"status300,omitempty"`
	Status400      *int64  `json:"status400,omitempty"`
	Status429      *int64  `json:"status429,omitempty"`
	Status500      *int64  `json:"status500,omitempty"`
	TemplateUri    *string `json:"templateUri,omitempty"`
}

type ClientPublicApiUsageQueryRequest struct {
	Granularity     *string             `json:"granularity,omitempty"`
	GroupBy         []string            `json:"groupBy,omitempty"`
	HttpMethods     []string            `json:"httpMethods,omitempty"`
	Interval        string              `json:"interval"`
	Metrics         []string            `json:"metrics,omitempty"`
	OrganizationIds []string            `json:"organizationIds,omitempty"`
	Platforms       []string            `json:"platforms,omitempty"`
	SortBy          []*UsageQuerySortBy `json:"sortBy,omitempty"`
	TemplateUris    []string            `json:"templateUris,omitempty"`
}

type ClientPublicApiUsageResultsResponse struct {
	Entities    []*ClientPublicApiUsage `json:"entities,omitempty"`
	ErrorBody   *ErrorBody              `json:"errorBody,omitempty"`
	Name        *string                 `json:"name,omitempty"`
	NextUri     *string                 `json:"nextUri,omitempty"`
	QueryStatus string                  `json:"queryStatus"`
	SelfUri     *string                 `json:"selfUri,omitempty"`
}

type ClientUsageQueryResponse struct {
	Id         string  `json:"id"`
	Name       *string `json:"name,omitempty"`
	ResultsUri *string `json:"resultsUri,omitempty"`
	SelfUri    *string `json:"selfUri,omitempty"`
}

type Cursors struct {
	After  *string `json:"after,omitempty"`
	Before *string `json:"before,omitempty"`
}

type Detail struct {
	EntityId   *string `json:"entityId,omitempty"`
	EntityName *string `json:"entityName,omitempty"`
	ErrorCode  *string `json:"errorCode,omitempty"`
	FieldName  *string `json:"fieldName,omitempty"`
}

type DomainEntityRef struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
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

type Limit struct {
	Key       *string `json:"key,omitempty"`
	Namespace *string `json:"namespace,omitempty"`
	Value     *int64  `json:"value,omitempty"`
}

type OrganizationPublicApiUsage struct {
	Date         *string          `json:"date,omitempty"`
	HttpMethod   *string          `json:"httpMethod,omitempty"`
	OauthClient  *DomainEntityRef `json:"oauthClient,omitempty"`
	Platform     *string          `json:"platform,omitempty"`
	RequestCount *int64           `json:"requestCount,omitempty"`
	Status200    *int64           `json:"status200,omitempty"`
	Status300    *int64           `json:"status300,omitempty"`
	Status400    *int64           `json:"status400,omitempty"`
	Status429    *int64           `json:"status429,omitempty"`
	Status500    *int64           `json:"status500,omitempty"`
	TemplateUri  *string          `json:"templateUri,omitempty"`
	User         *UserReference   `json:"user,omitempty"`
}

type OrganizationPublicApiUsageQueryRequest struct {
	Granularity    *string             `json:"granularity,omitempty"`
	GroupBy        []string            `json:"groupBy,omitempty"`
	HttpMethods    []string            `json:"httpMethods,omitempty"`
	Interval       string              `json:"interval"`
	Metrics        []string            `json:"metrics,omitempty"`
	OauthClientIds []string            `json:"oauthClientIds,omitempty"`
	Platforms      []string            `json:"platforms,omitempty"`
	SortBy         []*UsageQuerySortBy `json:"sortBy,omitempty"`
	TemplateUris   []string            `json:"templateUris,omitempty"`
	UserIds        []string            `json:"userIds,omitempty"`
}

type OrganizationPublicApiUsageResultsResponse struct {
	Entities    []*OrganizationPublicApiUsage `json:"entities,omitempty"`
	ErrorBody   *ErrorBody                    `json:"errorBody,omitempty"`
	Name        *string                       `json:"name,omitempty"`
	NextUri     *string                       `json:"nextUri,omitempty"`
	QueryStatus string                        `json:"queryStatus"`
	SelfUri     *string                       `json:"selfUri,omitempty"`
}

type OrganizationUsageQueryResponse struct {
	Id         string  `json:"id"`
	Name       *string `json:"name,omitempty"`
	ResultsUri *string `json:"resultsUri,omitempty"`
	SelfUri    *string `json:"selfUri,omitempty"`
}

type UsageExecutionResult struct {
	ExecutionId *string `json:"executionId,omitempty"`
	ResultsUri  *string `json:"resultsUri,omitempty"`
}

type UsageQuerySortBy struct {
	FieldName *string `json:"fieldName,omitempty"`
	Order     *string `json:"order,omitempty"`
}

type UserReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}
