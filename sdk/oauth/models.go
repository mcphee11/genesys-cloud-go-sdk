package oauth

type ApiUsageClientQuery struct {
	Granularity string   `json:"granularity,omitempty"`
	GroupBy     []string `json:"groupBy,omitempty"`
	Interval    string   `json:"interval,omitempty"`
	Metrics     []string `json:"metrics,omitempty"`
}

type ApiUsageQueryResult struct {
	Cursors     *Cursors       `json:"cursors,omitempty"`
	QueryStatus string         `json:"queryStatus,omitempty"`
	Results     []*ApiUsageRow `json:"results,omitempty"`
}

type ApiUsageRow struct {
	ClientId       string `json:"clientId,omitempty"`
	ClientName     string `json:"clientName,omitempty"`
	Date           string `json:"date,omitempty"`
	HttpMethod     string `json:"httpMethod,omitempty"`
	OrganizationId string `json:"organizationId,omitempty"`
	Requests       int64  `json:"requests,omitempty"`
	Status200      int64  `json:"status200,omitempty"`
	Status300      int64  `json:"status300,omitempty"`
	Status400      int64  `json:"status400,omitempty"`
	Status429      int64  `json:"status429,omitempty"`
	Status500      int64  `json:"status500,omitempty"`
	TemplateUri    string `json:"templateUri,omitempty"`
	UserId         string `json:"userId,omitempty"`
}

type Cursors struct {
	After  string `json:"after,omitempty"`
	Before string `json:"before,omitempty"`
}

type DomainEntityRef struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type OAuthAuthorization struct {
	Client        *OAuthClient     `json:"client,omitempty"`
	CreatedBy     *DomainEntityRef `json:"createdBy,omitempty"`
	DateCreated   string           `json:"dateCreated,omitempty"`
	DateModified  string           `json:"dateModified,omitempty"`
	ModifiedBy    *DomainEntityRef `json:"modifiedBy,omitempty"`
	Pending       bool             `json:"pending,omitempty"`
	ResourceOwner *DomainEntityRef `json:"resourceOwner,omitempty"`
	Roles         []string         `json:"roles,omitempty"`
	Scope         []string         `json:"scope,omitempty"`
	SelfUri       string           `json:"selfUri,omitempty"`
	State         string           `json:"state,omitempty"`
}

type OAuthAuthorizationListing struct {
	Entities []*OAuthAuthorization `json:"entities,omitempty"`
	SelfUri  string                `json:"selfUri,omitempty"`
	Total    int64                 `json:"total,omitempty"`
}

type OAuthClient struct {
	AccessTokenValiditySeconds int64            `json:"accessTokenValiditySeconds,omitempty"`
	AuthorizedGrantType        string           `json:"authorizedGrantType,omitempty"`
	CreatedBy                  *DomainEntityRef `json:"createdBy,omitempty"`
	DateCreated                string           `json:"dateCreated,omitempty"`
	DateModified               string           `json:"dateModified,omitempty"`
	DateToDelete               string           `json:"dateToDelete,omitempty"`
	Description                string           `json:"description,omitempty"`
	Id                         string           `json:"id,omitempty"`
	ModifiedBy                 *DomainEntityRef `json:"modifiedBy,omitempty"`
	Name                       string           `json:"name,omitempty"`
	RegisteredRedirectUri      []string         `json:"registeredRedirectUri,omitempty"`
	RoleDivisions              []*RoleDivision  `json:"roleDivisions,omitempty"`
	RoleIds                    []string         `json:"roleIds,omitempty"`
	Scope                      []string         `json:"scope,omitempty"`
	Secret                     string           `json:"secret,omitempty"`
	SelfUri                    string           `json:"selfUri,omitempty"`
	State                      string           `json:"state,omitempty"`
}

type OAuthClientEntityListing struct {
	Entities    []*OAuthClient `json:"entities,omitempty"`
	FirstUri    string         `json:"firstUri,omitempty"`
	LastUri     string         `json:"lastUri,omitempty"`
	NextUri     string         `json:"nextUri,omitempty"`
	PageCount   int            `json:"pageCount,omitempty"`
	PageNumber  int            `json:"pageNumber,omitempty"`
	PageSize    int            `json:"pageSize,omitempty"`
	PreviousUri string         `json:"previousUri,omitempty"`
	SelfUri     string         `json:"selfUri,omitempty"`
	Total       int64          `json:"total,omitempty"`
}

type OAuthClientRequest struct {
	AccessTokenValiditySeconds int64           `json:"accessTokenValiditySeconds,omitempty"`
	AuthorizedGrantType        string          `json:"authorizedGrantType,omitempty"`
	DateToDelete               string          `json:"dateToDelete,omitempty"`
	Description                string          `json:"description,omitempty"`
	Name                       string          `json:"name,omitempty"`
	RegisteredRedirectUri      []string        `json:"registeredRedirectUri,omitempty"`
	RoleDivisions              []*RoleDivision `json:"roleDivisions,omitempty"`
	RoleIds                    []string        `json:"roleIds,omitempty"`
	Scope                      []string        `json:"scope,omitempty"`
	State                      string          `json:"state,omitempty"`
}

type OAuthScope struct {
	Description string `json:"description,omitempty"`
	Id          string `json:"id,omitempty"`
	SelfUri     string `json:"selfUri,omitempty"`
}

type OAuthScopeListing struct {
	Entities []*OAuthScope `json:"entities,omitempty"`
	SelfUri  string        `json:"selfUri,omitempty"`
	Total    int64         `json:"total,omitempty"`
}

type RoleDivision struct {
	DivisionId string `json:"divisionId,omitempty"`
	RoleId     string `json:"roleId,omitempty"`
}

type UsageExecutionResult struct {
	ExecutionId string `json:"executionId,omitempty"`
	ResultsUri  string `json:"resultsUri,omitempty"`
}
