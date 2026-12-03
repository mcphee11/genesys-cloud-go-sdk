package organization

type ApprovalNamespace struct {
	Namespace string `json:"namespace,omitempty"`
	Status    string `json:"status,omitempty"`
	Type      string `json:"type,omitempty"`
}

type EmbeddedIntegration struct {
	DomainWhitelist []string `json:"domainWhitelist,omitempty"`
	EnableWhitelist bool     `json:"enableWhitelist,omitempty"`
}

type FeatureState struct {
	Enabled bool `json:"enabled,omitempty"`
}

type FreeTrialLimit struct {
	DefaultValue int64  `json:"defaultValue,omitempty"`
	Description  string `json:"description,omitempty"`
	Key          string `json:"key,omitempty"`
	Resource     string `json:"resource,omitempty"`
}

type FreeTrialLimitDocs struct {
	Namespaces []*FreeTrialNamespace `json:"namespaces,omitempty"`
}

type FreeTrialNamespace struct {
	FriendlyName string            `json:"friendlyName,omitempty"`
	Limits       []*FreeTrialLimit `json:"limits,omitempty"`
	Name         string            `json:"name,omitempty"`
}

type IpAddressAuthentication struct {
	NetworkWhitelist []string `json:"networkWhitelist,omitempty"`
}

type Limit struct {
	Key       string `json:"key,omitempty"`
	Namespace string `json:"namespace,omitempty"`
	Value     int64  `json:"value,omitempty"`
}

type LimitChangeRequestDetails struct {
	ApprovalNamespaces []*ApprovalNamespace `json:"approvalNamespaces,omitempty"`
	CurrentValue       float64              `json:"currentValue,omitempty"`
	DateCompleted      string               `json:"dateCompleted,omitempty"`
	DateCreated        string               `json:"dateCreated,omitempty"`
	Description        string               `json:"description,omitempty"`
	Id                 string               `json:"id,omitempty"`
	Key                string               `json:"key,omitempty"`
	Namespace          string               `json:"namespace,omitempty"`
	RejectReason       string               `json:"rejectReason,omitempty"`
	RequestedValue     float64              `json:"requestedValue,omitempty"`
	SelfUri            string               `json:"selfUri,omitempty"`
	Status             string               `json:"status,omitempty"`
	StatusHistory      []*StatusChange      `json:"statusHistory,omitempty"`
	SupportCaseUrl     string               `json:"supportCaseUrl,omitempty"`
}

type LimitChangeRequestsEntityListing struct {
	Entities    []*LimitChangeRequestDetails `json:"entities,omitempty"`
	NextUri     string                       `json:"nextUri,omitempty"`
	PreviousUri string                       `json:"previousUri,omitempty"`
	SelfUri     string                       `json:"selfUri,omitempty"`
}

type LimitDocs struct {
	Configurable bool   `json:"configurable,omitempty"`
	DefaultValue int64  `json:"defaultValue,omitempty"`
	Description  string `json:"description,omitempty"`
	Key          string `json:"key,omitempty"`
	Resource     string `json:"resource,omitempty"`
	Trackable    bool   `json:"trackable,omitempty"`
}

type LimitDocumentation struct {
	Namespaces []*NamespaceDocs `json:"namespaces,omitempty"`
	Url        string           `json:"url,omitempty"`
}

type LimitsEntityListing struct {
	Entities []*Limit `json:"entities,omitempty"`
}

type NamespaceDocs struct {
	FriendlyName string       `json:"friendlyName,omitempty"`
	Limits       []*LimitDocs `json:"limits,omitempty"`
	Name         string       `json:"name,omitempty"`
}

type OrgAuthSettings struct {
	DomainAllowlist                   []string              `json:"domainAllowlist,omitempty"`
	DomainAllowlistEnabled            bool                  `json:"domainAllowlistEnabled,omitempty"`
	InactivityTimeoutExclusions       []string              `json:"inactivityTimeoutExclusions,omitempty"`
	IpAddressAllowlist                []string              `json:"ipAddressAllowlist,omitempty"`
	MultifactorAuthenticationRequired bool                  `json:"multifactorAuthenticationRequired,omitempty"`
	PasswordRequirements              *PasswordRequirements `json:"passwordRequirements,omitempty"`
	SsoLoginFirst                     bool                  `json:"ssoLoginFirst,omitempty"`
	TokenStorageLocation              string                `json:"tokenStorageLocation,omitempty"`
	UniversalLogout                   bool                  `json:"universalLogout,omitempty"`
}

type OrgWhitelistSettings struct {
	DomainWhitelist []string `json:"domainWhitelist,omitempty"`
	EnableWhitelist bool     `json:"enableWhitelist,omitempty"`
}

type Organization struct {
	DefaultCountryCode string         `json:"defaultCountryCode,omitempty"`
	DefaultLanguage    string         `json:"defaultLanguage,omitempty"`
	DefaultSiteId      string         `json:"defaultSiteId,omitempty"`
	Domain             string         `json:"domain,omitempty"`
	Features           map[string]any `json:"features,omitempty"`
	Id                 string         `json:"id,omitempty"`
	Name               string         `json:"name,omitempty"`
	ProductPlatform    string         `json:"productPlatform,omitempty"`
	SelfUri            string         `json:"selfUri,omitempty"`
	State              string         `json:"state,omitempty"`
	SupportURI         string         `json:"supportURI,omitempty"`
	ThirdPartyOrgName  string         `json:"thirdPartyOrgName,omitempty"`
	ThirdPartyURI      string         `json:"thirdPartyURI,omitempty"`
	Version            int            `json:"version,omitempty"`
	VoicemailEnabled   bool           `json:"voicemailEnabled,omitempty"`
}

type OrganizationFeatures struct {
	Chat                  bool `json:"chat,omitempty"`
	ContactCenter         bool `json:"contactCenter,omitempty"`
	Custserv              bool `json:"custserv,omitempty"`
	Directory             bool `json:"directory,omitempty"`
	Hipaa                 bool `json:"hipaa,omitempty"`
	InformalPhotos        bool `json:"informalPhotos,omitempty"`
	Pci                   bool `json:"pci,omitempty"`
	Purecloud             bool `json:"purecloud,omitempty"`
	PurecloudVoice        bool `json:"purecloudVoice,omitempty"`
	RealtimeCIC           bool `json:"realtimeCIC,omitempty"`
	UcEnabled             bool `json:"ucEnabled,omitempty"`
	UnifiedCommunications bool `json:"unifiedCommunications,omitempty"`
	XmppFederation        bool `json:"xmppFederation,omitempty"`
}

type PagedNamespaceListing struct {
}

type PasswordRequirements struct {
	ExpirationDays    int `json:"expirationDays,omitempty"`
	MinimumAgeSeconds int `json:"minimumAgeSeconds,omitempty"`
	MinimumDigits     int `json:"minimumDigits,omitempty"`
	MinimumLength     int `json:"minimumLength,omitempty"`
	MinimumLetters    int `json:"minimumLetters,omitempty"`
	MinimumLower      int `json:"minimumLower,omitempty"`
	MinimumSpecials   int `json:"minimumSpecials,omitempty"`
	MinimumUpper      int `json:"minimumUpper,omitempty"`
}

type StatusChange struct {
	DateStatusChanged string `json:"dateStatusChanged,omitempty"`
	Message           string `json:"message,omitempty"`
	Namespace         string `json:"namespace,omitempty"`
	PreviousStatus    string `json:"previousStatus,omitempty"`
	RejectReason      string `json:"rejectReason,omitempty"`
	Status            string `json:"status,omitempty"`
}
