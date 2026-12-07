package identityprovider

type ADFS struct {
	Certificate            *string  `json:"certificate,omitempty"`
	Certificates           []string `json:"certificates,omitempty"`
	Disabled               *bool    `json:"disabled,omitempty"`
	DisplayOnLogin         *bool    `json:"displayOnLogin,omitempty"`
	ForceAuthn             *bool    `json:"forceAuthn,omitempty"`
	Id                     *string  `json:"id,omitempty"`
	IssuerURI              *string  `json:"issuerURI,omitempty"`
	LogoImageData          *string  `json:"logoImageData,omitempty"`
	MetadataURL            *string  `json:"metadataURL,omitempty"`
	Name                   *string  `json:"name,omitempty"`
	NameIdentifierFormat   *string  `json:"nameIdentifierFormat,omitempty"`
	ProviderName           *string  `json:"providerName,omitempty"`
	RelyingPartyIdentifier *string  `json:"relyingPartyIdentifier,omitempty"`
	SelfUri                *string  `json:"selfUri,omitempty"`
	SignAuthnRequests      *bool    `json:"signAuthnRequests,omitempty"`
	SloBinding             *string  `json:"sloBinding,omitempty"`
	SloURI                 *string  `json:"sloURI,omitempty"`
	SsoBinding             *string  `json:"ssoBinding,omitempty"`
	SsoTargetURI           *string  `json:"ssoTargetURI,omitempty"`
}

type CustomProvider struct {
	Certificate            *string  `json:"certificate,omitempty"`
	Certificates           []string `json:"certificates,omitempty"`
	Disabled               *bool    `json:"disabled,omitempty"`
	DisplayOnLogin         *bool    `json:"displayOnLogin,omitempty"`
	EndpointCompression    *bool    `json:"endpointCompression,omitempty"`
	ForceAuthn             *bool    `json:"forceAuthn,omitempty"`
	Id                     *string  `json:"id,omitempty"`
	IssuerURI              *string  `json:"issuerURI,omitempty"`
	LogoImageData          *string  `json:"logoImageData,omitempty"`
	MetadataURL            *string  `json:"metadataURL,omitempty"`
	Name                   *string  `json:"name,omitempty"`
	NameIdentifierFormat   *string  `json:"nameIdentifierFormat,omitempty"`
	ProviderName           *string  `json:"providerName,omitempty"`
	RelyingPartyIdentifier *string  `json:"relyingPartyIdentifier,omitempty"`
	SelfUri                *string  `json:"selfUri,omitempty"`
	SignAuthnRequests      *bool    `json:"signAuthnRequests,omitempty"`
	SloBinding             *string  `json:"sloBinding,omitempty"`
	SloURI                 *string  `json:"sloURI,omitempty"`
	SsoBinding             *string  `json:"ssoBinding,omitempty"`
	SsoTargetURI           *string  `json:"ssoTargetURI,omitempty"`
}

type CustomerInteractionCenter struct {
	Certificate            *string  `json:"certificate,omitempty"`
	Certificates           []string `json:"certificates,omitempty"`
	Disabled               *bool    `json:"disabled,omitempty"`
	DisplayOnLogin         *bool    `json:"displayOnLogin,omitempty"`
	ForceAuthn             *bool    `json:"forceAuthn,omitempty"`
	Id                     *string  `json:"id,omitempty"`
	IssuerURI              *string  `json:"issuerURI,omitempty"`
	LogoImageData          *string  `json:"logoImageData,omitempty"`
	MetadataURL            *string  `json:"metadataURL,omitempty"`
	Name                   *string  `json:"name,omitempty"`
	NameIdentifierFormat   *string  `json:"nameIdentifierFormat,omitempty"`
	ProviderName           *string  `json:"providerName,omitempty"`
	RelyingPartyIdentifier *string  `json:"relyingPartyIdentifier,omitempty"`
	SelfUri                *string  `json:"selfUri,omitempty"`
	SignAuthnRequests      *bool    `json:"signAuthnRequests,omitempty"`
	SloBinding             *string  `json:"sloBinding,omitempty"`
	SloURI                 *string  `json:"sloURI,omitempty"`
	SsoBinding             *string  `json:"ssoBinding,omitempty"`
	SsoTargetURI           *string  `json:"ssoTargetURI,omitempty"`
}

type Empty struct {
}

type GSuite struct {
	Certificate            *string  `json:"certificate,omitempty"`
	Certificates           []string `json:"certificates,omitempty"`
	Disabled               *bool    `json:"disabled,omitempty"`
	DisplayOnLogin         *bool    `json:"displayOnLogin,omitempty"`
	ForceAuthn             *bool    `json:"forceAuthn,omitempty"`
	Id                     *string  `json:"id,omitempty"`
	IssuerURI              *string  `json:"issuerURI,omitempty"`
	LogoImageData          *string  `json:"logoImageData,omitempty"`
	MetadataURL            *string  `json:"metadataURL,omitempty"`
	Name                   *string  `json:"name,omitempty"`
	NameIdentifierFormat   *string  `json:"nameIdentifierFormat,omitempty"`
	ProviderName           *string  `json:"providerName,omitempty"`
	RelyingPartyIdentifier *string  `json:"relyingPartyIdentifier,omitempty"`
	SelfUri                *string  `json:"selfUri,omitempty"`
	SignAuthnRequests      *bool    `json:"signAuthnRequests,omitempty"`
	SloBinding             *string  `json:"sloBinding,omitempty"`
	SloURI                 *string  `json:"sloURI,omitempty"`
	SsoBinding             *string  `json:"ssoBinding,omitempty"`
	SsoTargetURI           *string  `json:"ssoTargetURI,omitempty"`
}

type GenericSAML struct {
	Certificate            *string  `json:"certificate,omitempty"`
	Certificates           []string `json:"certificates,omitempty"`
	Disabled               *bool    `json:"disabled,omitempty"`
	DisplayOnLogin         *bool    `json:"displayOnLogin,omitempty"`
	EndpointCompression    *bool    `json:"endpointCompression,omitempty"`
	ForceAuthn             *bool    `json:"forceAuthn,omitempty"`
	Id                     *string  `json:"id,omitempty"`
	IssuerURI              *string  `json:"issuerURI,omitempty"`
	LogoImageData          *string  `json:"logoImageData,omitempty"`
	MetadataURL            *string  `json:"metadataURL,omitempty"`
	Name                   *string  `json:"name,omitempty"`
	NameIdentifierFormat   *string  `json:"nameIdentifierFormat,omitempty"`
	ProviderName           *string  `json:"providerName,omitempty"`
	RelyingPartyIdentifier *string  `json:"relyingPartyIdentifier,omitempty"`
	SelfUri                *string  `json:"selfUri,omitempty"`
	SignAuthnRequests      *bool    `json:"signAuthnRequests,omitempty"`
	SloBinding             *string  `json:"sloBinding,omitempty"`
	SloURI                 *string  `json:"sloURI,omitempty"`
	SsoBinding             *string  `json:"ssoBinding,omitempty"`
	SsoTargetURI           *string  `json:"ssoTargetURI,omitempty"`
}

type IdentityNow struct {
	Certificate            *string  `json:"certificate,omitempty"`
	Certificates           []string `json:"certificates,omitempty"`
	Disabled               *bool    `json:"disabled,omitempty"`
	DisplayOnLogin         *bool    `json:"displayOnLogin,omitempty"`
	ForceAuthn             *bool    `json:"forceAuthn,omitempty"`
	Id                     *string  `json:"id,omitempty"`
	IssuerURI              *string  `json:"issuerURI,omitempty"`
	LogoImageData          *string  `json:"logoImageData,omitempty"`
	MetadataURL            *string  `json:"metadataURL,omitempty"`
	Name                   *string  `json:"name,omitempty"`
	NameIdentifierFormat   *string  `json:"nameIdentifierFormat,omitempty"`
	ProviderName           *string  `json:"providerName,omitempty"`
	RelyingPartyIdentifier *string  `json:"relyingPartyIdentifier,omitempty"`
	SelfUri                *string  `json:"selfUri,omitempty"`
	SignAuthnRequests      *bool    `json:"signAuthnRequests,omitempty"`
	SloBinding             *string  `json:"sloBinding,omitempty"`
	SloURI                 *string  `json:"sloURI,omitempty"`
	SsoBinding             *string  `json:"ssoBinding,omitempty"`
	SsoTargetURI           *string  `json:"ssoTargetURI,omitempty"`
}

type IdentityProvider struct {
	Disabled *bool   `json:"disabled,omitempty"`
	Id       *string `json:"id,omitempty"`
	Name     *string `json:"name,omitempty"`
	SelfUri  *string `json:"selfUri,omitempty"`
}

type IdentityProviderEntityListing struct {
	Entities    []*SAMLProvider `json:"entities,omitempty"`
	FirstUri    *string         `json:"firstUri,omitempty"`
	LastUri     *string         `json:"lastUri,omitempty"`
	NextUri     *string         `json:"nextUri,omitempty"`
	PageCount   *int            `json:"pageCount,omitempty"`
	PageNumber  *int            `json:"pageNumber,omitempty"`
	PageSize    *int            `json:"pageSize,omitempty"`
	PreviousUri *string         `json:"previousUri,omitempty"`
	SelfUri     *string         `json:"selfUri,omitempty"`
	Total       *int64          `json:"total,omitempty"`
}

type Okta struct {
	Certificate            *string  `json:"certificate,omitempty"`
	Certificates           []string `json:"certificates,omitempty"`
	Disabled               *bool    `json:"disabled,omitempty"`
	DisplayOnLogin         *bool    `json:"displayOnLogin,omitempty"`
	ForceAuthn             *bool    `json:"forceAuthn,omitempty"`
	Id                     *string  `json:"id,omitempty"`
	IssuerURI              *string  `json:"issuerURI,omitempty"`
	LogoImageData          *string  `json:"logoImageData,omitempty"`
	MetadataURL            *string  `json:"metadataURL,omitempty"`
	Name                   *string  `json:"name,omitempty"`
	NameIdentifierFormat   *string  `json:"nameIdentifierFormat,omitempty"`
	ProviderName           *string  `json:"providerName,omitempty"`
	RelyingPartyIdentifier *string  `json:"relyingPartyIdentifier,omitempty"`
	SelfUri                *string  `json:"selfUri,omitempty"`
	SignAuthnRequests      *bool    `json:"signAuthnRequests,omitempty"`
	SloBinding             *string  `json:"sloBinding,omitempty"`
	SloURI                 *string  `json:"sloURI,omitempty"`
	SsoBinding             *string  `json:"ssoBinding,omitempty"`
	SsoTargetURI           *string  `json:"ssoTargetURI,omitempty"`
}

type OneLogin struct {
	Certificate            *string  `json:"certificate,omitempty"`
	Certificates           []string `json:"certificates,omitempty"`
	Disabled               *bool    `json:"disabled,omitempty"`
	DisplayOnLogin         *bool    `json:"displayOnLogin,omitempty"`
	ForceAuthn             *bool    `json:"forceAuthn,omitempty"`
	Id                     *string  `json:"id,omitempty"`
	IssuerURI              *string  `json:"issuerURI,omitempty"`
	LogoImageData          *string  `json:"logoImageData,omitempty"`
	MetadataURL            *string  `json:"metadataURL,omitempty"`
	Name                   *string  `json:"name,omitempty"`
	NameIdentifierFormat   *string  `json:"nameIdentifierFormat,omitempty"`
	ProviderName           *string  `json:"providerName,omitempty"`
	RelyingPartyIdentifier *string  `json:"relyingPartyIdentifier,omitempty"`
	SelfUri                *string  `json:"selfUri,omitempty"`
	SignAuthnRequests      *bool    `json:"signAuthnRequests,omitempty"`
	SloBinding             *string  `json:"sloBinding,omitempty"`
	SloURI                 *string  `json:"sloURI,omitempty"`
	SsoBinding             *string  `json:"ssoBinding,omitempty"`
	SsoTargetURI           *string  `json:"ssoTargetURI,omitempty"`
}

type PingIdentity struct {
	Certificate            *string  `json:"certificate,omitempty"`
	Certificates           []string `json:"certificates,omitempty"`
	Disabled               *bool    `json:"disabled,omitempty"`
	DisplayOnLogin         *bool    `json:"displayOnLogin,omitempty"`
	ForceAuthn             *bool    `json:"forceAuthn,omitempty"`
	Id                     *string  `json:"id,omitempty"`
	IssuerURI              *string  `json:"issuerURI,omitempty"`
	LogoImageData          *string  `json:"logoImageData,omitempty"`
	MetadataURL            *string  `json:"metadataURL,omitempty"`
	Name                   *string  `json:"name,omitempty"`
	NameIdentifierFormat   *string  `json:"nameIdentifierFormat,omitempty"`
	ProviderName           *string  `json:"providerName,omitempty"`
	RelyingPartyIdentifier *string  `json:"relyingPartyIdentifier,omitempty"`
	SelfUri                *string  `json:"selfUri,omitempty"`
	SignAuthnRequests      *bool    `json:"signAuthnRequests,omitempty"`
	SloBinding             *string  `json:"sloBinding,omitempty"`
	SloURI                 *string  `json:"sloURI,omitempty"`
	SsoBinding             *string  `json:"ssoBinding,omitempty"`
	SsoTargetURI           *string  `json:"ssoTargetURI,omitempty"`
}

type PureCloud struct {
	Disabled                     *bool    `json:"disabled,omitempty"`
	Id                           *string  `json:"id,omitempty"`
	Name                         *string  `json:"name,omitempty"`
	NativeLoginExceptionGroupIds []string `json:"nativeLoginExceptionGroupIds,omitempty"`
	NativeLoginExceptionsEnabled *bool    `json:"nativeLoginExceptionsEnabled,omitempty"`
	SelfUri                      *string  `json:"selfUri,omitempty"`
}

type PureEngage struct {
	AutoProvisionUsers     *bool    `json:"autoProvisionUsers,omitempty"`
	Certificate            *string  `json:"certificate,omitempty"`
	Certificates           []string `json:"certificates,omitempty"`
	Disabled               *bool    `json:"disabled,omitempty"`
	DisplayOnLogin         *bool    `json:"displayOnLogin,omitempty"`
	ForceAuthn             *bool    `json:"forceAuthn,omitempty"`
	Id                     *string  `json:"id,omitempty"`
	IssuerURI              *string  `json:"issuerURI,omitempty"`
	LogoImageData          *string  `json:"logoImageData,omitempty"`
	MetadataURL            *string  `json:"metadataURL,omitempty"`
	Name                   *string  `json:"name,omitempty"`
	NameIdentifierFormat   *string  `json:"nameIdentifierFormat,omitempty"`
	ProviderName           *string  `json:"providerName,omitempty"`
	RelyingPartyIdentifier *string  `json:"relyingPartyIdentifier,omitempty"`
	SelfUri                *string  `json:"selfUri,omitempty"`
	SignAuthnRequests      *bool    `json:"signAuthnRequests,omitempty"`
	SloBinding             *string  `json:"sloBinding,omitempty"`
	SloURI                 *string  `json:"sloURI,omitempty"`
	SsoBinding             *string  `json:"ssoBinding,omitempty"`
	SsoTargetURI           *string  `json:"ssoTargetURI,omitempty"`
}

type SAMLProvider struct {
	Certificate            *string  `json:"certificate,omitempty"`
	Certificates           []string `json:"certificates,omitempty"`
	Disabled               *bool    `json:"disabled,omitempty"`
	DisplayOnLogin         *bool    `json:"displayOnLogin,omitempty"`
	ForceAuthn             *bool    `json:"forceAuthn,omitempty"`
	Id                     *string  `json:"id,omitempty"`
	IssuerURI              *string  `json:"issuerURI,omitempty"`
	LogoImageData          *string  `json:"logoImageData,omitempty"`
	MetadataURL            *string  `json:"metadataURL,omitempty"`
	Name                   *string  `json:"name,omitempty"`
	NameIdentifierFormat   *string  `json:"nameIdentifierFormat,omitempty"`
	ProviderName           *string  `json:"providerName,omitempty"`
	RelyingPartyIdentifier *string  `json:"relyingPartyIdentifier,omitempty"`
	SelfUri                *string  `json:"selfUri,omitempty"`
	SignAuthnRequests      *bool    `json:"signAuthnRequests,omitempty"`
	SloBinding             *string  `json:"sloBinding,omitempty"`
	SloURI                 *string  `json:"sloURI,omitempty"`
	SsoBinding             *string  `json:"ssoBinding,omitempty"`
	SsoTargetURI           *string  `json:"ssoTargetURI,omitempty"`
}

type Salesforce struct {
	Certificate            *string  `json:"certificate,omitempty"`
	Certificates           []string `json:"certificates,omitempty"`
	Disabled               *bool    `json:"disabled,omitempty"`
	DisplayOnLogin         *bool    `json:"displayOnLogin,omitempty"`
	ForceAuthn             *bool    `json:"forceAuthn,omitempty"`
	Id                     *string  `json:"id,omitempty"`
	IssuerURI              *string  `json:"issuerURI,omitempty"`
	LogoImageData          *string  `json:"logoImageData,omitempty"`
	MetadataURL            *string  `json:"metadataURL,omitempty"`
	Name                   *string  `json:"name,omitempty"`
	NameIdentifierFormat   *string  `json:"nameIdentifierFormat,omitempty"`
	ProviderName           *string  `json:"providerName,omitempty"`
	RelyingPartyIdentifier *string  `json:"relyingPartyIdentifier,omitempty"`
	SelfUri                *string  `json:"selfUri,omitempty"`
	SignAuthnRequests      *bool    `json:"signAuthnRequests,omitempty"`
	SloBinding             *string  `json:"sloBinding,omitempty"`
	SloURI                 *string  `json:"sloURI,omitempty"`
	SsoBinding             *string  `json:"ssoBinding,omitempty"`
	SsoTargetURI           *string  `json:"ssoTargetURI,omitempty"`
}
