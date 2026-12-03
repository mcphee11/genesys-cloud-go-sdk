package tokens

type DomainEntityRef struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type Entity struct {
	Id string `json:"id,omitempty"`
}

type IdleTokenTimeout struct {
	EnableIdleTokenTimeout         bool                            `json:"enableIdleTokenTimeout,omitempty"`
	IdleTokenTimeoutSeconds        int                             `json:"idleTokenTimeoutSeconds,omitempty"`
	InactivityTimeoutGroupBundles  []*InactivityTimeoutGroupBundle `json:"inactivityTimeoutGroupBundles,omitempty"`
	InactivityTimeoutGroupsEnabled bool                            `json:"inactivityTimeoutGroupsEnabled,omitempty"`
	InactivityTimeoutUnit          string                          `json:"inactivityTimeoutUnit,omitempty"`
}

type InactivityTimeoutGroupBundle struct {
	Groups                []string `json:"groups,omitempty"`
	InactivityTimeoutUnit string   `json:"inactivityTimeoutUnit,omitempty"`
	Priority              int      `json:"priority,omitempty"`
	TimeoutSeconds        int      `json:"timeoutSeconds,omitempty"`
}

type NamedEntity struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

type OrgOAuthClient struct {
	AuthorizedGrantType string           `json:"authorizedGrantType,omitempty"`
	CreatedBy           *DomainEntityRef `json:"createdBy,omitempty"`
	DateCreated         string           `json:"dateCreated,omitempty"`
	DateModified        string           `json:"dateModified,omitempty"`
	DateToDelete        string           `json:"dateToDelete,omitempty"`
	Id                  string           `json:"id,omitempty"`
	ModifiedBy          *DomainEntityRef `json:"modifiedBy,omitempty"`
	Name                string           `json:"name,omitempty"`
	Organization        *NamedEntity     `json:"organization,omitempty"`
	RoleDivisions       []*RoleDivision  `json:"roleDivisions,omitempty"`
	Scope               []string         `json:"scope,omitempty"`
	State               string           `json:"state,omitempty"`
}

type RoleDivision struct {
	DivisionId string `json:"divisionId,omitempty"`
	RoleId     string `json:"roleId,omitempty"`
}

type TokenInfo struct {
	Amr              []string             `json:"amr,omitempty"`
	AuthorizedScope  []string             `json:"authorizedScope,omitempty"`
	ClonedUser       *TokenInfoClonedUser `json:"clonedUser,omitempty"`
	DateTokenIdles   string               `json:"dateTokenIdles,omitempty"`
	HomeOrganization *NamedEntity         `json:"homeOrganization,omitempty"`
	OAuthClient      *OrgOAuthClient      `json:"OAuthClient,omitempty"`
	Organization     *NamedEntity         `json:"organization,omitempty"`
}

type TokenInfoClonedUser struct {
	Id           string  `json:"id,omitempty"`
	Organization *Entity `json:"organization,omitempty"`
}
