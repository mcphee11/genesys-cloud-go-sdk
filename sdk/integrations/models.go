package integrations

type Action struct {
	Category      string          `json:"category,omitempty"`
	Config        *ActionConfig   `json:"config,omitempty"`
	Contract      *ActionContract `json:"contract,omitempty"`
	Id            string          `json:"id,omitempty"`
	IntegrationId string          `json:"integrationId,omitempty"`
	Name          string          `json:"name,omitempty"`
	Secure        bool            `json:"secure,omitempty"`
	SelfUri       string          `json:"selfUri,omitempty"`
	Version       int             `json:"version,omitempty"`
}

type ActionCertificate struct {
	Certificate      string `json:"certificate,omitempty"`
	SigningAuthority string `json:"signingAuthority,omitempty"`
	Status           string `json:"status,omitempty"`
	Type             string `json:"type,omitempty"`
}

type ActionCertificateListing struct {
	Entities    []*ActionCertificate `json:"entities,omitempty"`
	FirstUri    string               `json:"firstUri,omitempty"`
	LastUri     string               `json:"lastUri,omitempty"`
	NextUri     string               `json:"nextUri,omitempty"`
	PageCount   int                  `json:"pageCount,omitempty"`
	PageNumber  int                  `json:"pageNumber,omitempty"`
	PageSize    int                  `json:"pageSize,omitempty"`
	PreviousUri string               `json:"previousUri,omitempty"`
	SelfUri     string               `json:"selfUri,omitempty"`
	Total       int64                `json:"total,omitempty"`
}

type ActionConfig struct {
	Request        *RequestConfig  `json:"request,omitempty"`
	Response       *ResponseConfig `json:"response,omitempty"`
	TimeoutSeconds int             `json:"timeoutSeconds,omitempty"`
}

type ActionContract struct {
	Input  *ActionInput  `json:"input,omitempty"`
	Output *ActionOutput `json:"output,omitempty"`
}

type ActionContractInput struct {
	Input  *PostInputContract  `json:"input,omitempty"`
	Output *PostOutputContract `json:"output,omitempty"`
}

type ActionEntityListing struct {
	Entities    []*Action `json:"entities,omitempty"`
	FirstUri    string    `json:"firstUri,omitempty"`
	LastUri     string    `json:"lastUri,omitempty"`
	NextUri     string    `json:"nextUri,omitempty"`
	PageCount   int       `json:"pageCount,omitempty"`
	PageNumber  int       `json:"pageNumber,omitempty"`
	PageSize    int       `json:"pageSize,omitempty"`
	PreviousUri string    `json:"previousUri,omitempty"`
	SelfUri     string    `json:"selfUri,omitempty"`
	Total       int64     `json:"total,omitempty"`
}

type ActionInput struct {
	InputSchema          *JsonSchemaDocument `json:"inputSchema,omitempty"`
	InputSchemaFlattened *JsonSchemaDocument `json:"inputSchemaFlattened,omitempty"`
	InputSchemaUri       string              `json:"inputSchemaUri,omitempty"`
}

type ActionOutput struct {
	ErrorSchema            *JsonSchemaDocument          `json:"errorSchema,omitempty"`
	ErrorSchemaFlattened   *FlattenedJsonSchemaDocument `json:"errorSchemaFlattened,omitempty"`
	ErrorSchemaUri         string                       `json:"errorSchemaUri,omitempty"`
	SuccessSchema          *JsonSchemaDocument          `json:"successSchema,omitempty"`
	SuccessSchemaFlattened *FlattenedJsonSchemaDocument `json:"successSchemaFlattened,omitempty"`
	SuccessSchemaUri       string                       `json:"successSchemaUri,omitempty"`
}

type AddressableEntityRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type AsyncJob struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	State   string `json:"state,omitempty"`
}

type AudioConnectorIntegration struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type AudioConnectorIntegrationEntityListing struct {
	Entities    []*AudioConnectorIntegration `json:"entities,omitempty"`
	FirstUri    string                       `json:"firstUri,omitempty"`
	LastUri     string                       `json:"lastUri,omitempty"`
	NextUri     string                       `json:"nextUri,omitempty"`
	PageCount   int                          `json:"pageCount,omitempty"`
	PageNumber  int                          `json:"pageNumber,omitempty"`
	PageSize    int                          `json:"pageSize,omitempty"`
	PreviousUri string                       `json:"previousUri,omitempty"`
	SelfUri     string                       `json:"selfUri,omitempty"`
	Total       int64                        `json:"total,omitempty"`
}

type BotConnectorBot struct {
	BotCompositeTag string                    `json:"botCompositeTag,omitempty"`
	Description     string                    `json:"description,omitempty"`
	Id              string                    `json:"id,omitempty"`
	Name            string                    `json:"name,omitempty"`
	SelfUri         string                    `json:"selfUri,omitempty"`
	Versions        []*BotConnectorBotVersion `json:"versions,omitempty"`
}

type BotConnectorBotSummaryEntityListing struct {
	Entities    []*BotSummary `json:"entities,omitempty"`
	FirstUri    string        `json:"firstUri,omitempty"`
	LastUri     string        `json:"lastUri,omitempty"`
	NextUri     string        `json:"nextUri,omitempty"`
	PageCount   int           `json:"pageCount,omitempty"`
	PageNumber  int           `json:"pageNumber,omitempty"`
	PageSize    int           `json:"pageSize,omitempty"`
	PreviousUri string        `json:"previousUri,omitempty"`
	SelfUri     string        `json:"selfUri,omitempty"`
	Total       int64         `json:"total,omitempty"`
}

type BotConnectorBotVersion struct {
	Intents            []*BotIntent `json:"intents,omitempty"`
	SupportedLanguages []string     `json:"supportedLanguages,omitempty"`
	Version            string       `json:"version,omitempty"`
}

type BotConnectorBotVersionSummaryEntityListing struct {
	Entities    []*BotVersionSummary `json:"entities,omitempty"`
	FirstUri    string               `json:"firstUri,omitempty"`
	LastUri     string               `json:"lastUri,omitempty"`
	NextUri     string               `json:"nextUri,omitempty"`
	PageCount   int                  `json:"pageCount,omitempty"`
	PageNumber  int                  `json:"pageNumber,omitempty"`
	PageSize    int                  `json:"pageSize,omitempty"`
	PreviousUri string               `json:"previousUri,omitempty"`
	SelfUri     string               `json:"selfUri,omitempty"`
	Total       int64                `json:"total,omitempty"`
}

type BotExecutionConfiguration struct {
	BotCredentials *NuanceBotCredentials `json:"botCredentials,omitempty"`
	BotId          string                `json:"botId,omitempty"`
	ExecutionHost  string                `json:"executionHost,omitempty"`
}

type BotIntent struct {
	Name  string         `json:"name,omitempty"`
	Slots map[string]any `json:"slots,omitempty"`
}

type BotList struct {
	ChatBots []*BotConnectorBot `json:"chatBots,omitempty"`
}

type BotSummary struct {
	BotCompositeTag string `json:"botCompositeTag,omitempty"`
	Description     string `json:"description,omitempty"`
	Id              string `json:"id,omitempty"`
	Name            string `json:"name,omitempty"`
}

type BotVersionSummary struct {
	BotCompositeTag string `json:"botCompositeTag,omitempty"`
	Description     string `json:"description,omitempty"`
	Id              string `json:"id,omitempty"`
	Name            string `json:"name,omitempty"`
	Version         string `json:"version,omitempty"`
}

type Category struct {
	Name string `json:"name,omitempty"`
}

type CategoryEntityListing struct {
	Entities   []*Category `json:"entities,omitempty"`
	PageCount  int         `json:"pageCount,omitempty"`
	PageNumber int         `json:"pageNumber,omitempty"`
	PageSize   int         `json:"pageSize,omitempty"`
	Total      int64       `json:"total,omitempty"`
}

type ClientApp struct {
	Attributes      map[string]any              `json:"attributes,omitempty"`
	Config          *ClientAppConfigurationInfo `json:"config,omitempty"`
	Id              string                      `json:"id,omitempty"`
	IntegrationType *IntegrationType            `json:"integrationType,omitempty"`
	IntendedState   string                      `json:"intendedState,omitempty"`
	Name            string                      `json:"name,omitempty"`
	Notes           string                      `json:"notes,omitempty"`
	ReportedState   *IntegrationStatusInfo      `json:"reportedState,omitempty"`
	SelfUri         string                      `json:"selfUri,omitempty"`
}

type ClientAppConfigurationInfo struct {
	Current   *IntegrationConfiguration `json:"current,omitempty"`
	Effective *EffectiveConfiguration   `json:"effective,omitempty"`
}

type ClientAppEntityListing struct {
	Entities    []*ClientApp `json:"entities,omitempty"`
	FirstUri    string       `json:"firstUri,omitempty"`
	LastUri     string       `json:"lastUri,omitempty"`
	NextUri     string       `json:"nextUri,omitempty"`
	PageCount   int          `json:"pageCount,omitempty"`
	PageNumber  int          `json:"pageNumber,omitempty"`
	PageSize    int          `json:"pageSize,omitempty"`
	PreviousUri string       `json:"previousUri,omitempty"`
	SelfUri     string       `json:"selfUri,omitempty"`
	Total       int64        `json:"total,omitempty"`
}

type ComplexVariableInfo struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

type CreateIntegrationRequest struct {
	Id              string           `json:"id,omitempty"`
	IntegrationType *IntegrationType `json:"integrationType,omitempty"`
	Name            string           `json:"name,omitempty"`
	SelfUri         string           `json:"selfUri,omitempty"`
}

type Credential struct {
	CredentialFields map[string]any  `json:"credentialFields,omitempty"`
	Id               string          `json:"id,omitempty"`
	Name             string          `json:"name,omitempty"`
	SelfUri          string          `json:"selfUri,omitempty"`
	Type             *CredentialType `json:"type,omitempty"`
}

type CredentialInfo struct {
	CreatedDate  string          `json:"createdDate,omitempty"`
	Id           string          `json:"id,omitempty"`
	ModifiedDate string          `json:"modifiedDate,omitempty"`
	Name         string          `json:"name,omitempty"`
	SelfUri      string          `json:"selfUri,omitempty"`
	Type         *CredentialType `json:"type,omitempty"`
}

type CredentialInfoCursorListing struct {
	Entities    []*CredentialInfo `json:"entities,omitempty"`
	NextUri     string            `json:"nextUri,omitempty"`
	PreviousUri string            `json:"previousUri,omitempty"`
	SelfUri     string            `json:"selfUri,omitempty"`
}

type CredentialInfoListing struct {
	Entities    []*CredentialInfo `json:"entities,omitempty"`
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

type CredentialType struct {
	DisplayOrder []string       `json:"displayOrder,omitempty"`
	Id           string         `json:"id,omitempty"`
	Name         string         `json:"name,omitempty"`
	Properties   map[string]any `json:"properties,omitempty"`
	Required     []string       `json:"required,omitempty"`
}

type Detail struct {
	EntityId   string `json:"entityId,omitempty"`
	EntityName string `json:"entityName,omitempty"`
	ErrorCode  string `json:"errorCode,omitempty"`
	FieldName  string `json:"fieldName,omitempty"`
}

type DialogflowAgent struct {
	Environments []string            `json:"environments,omitempty"`
	Id           string              `json:"id,omitempty"`
	Integration  *DomainEntityRef    `json:"integration,omitempty"`
	Intents      []*DialogflowIntent `json:"intents,omitempty"`
	Languages    []string            `json:"languages,omitempty"`
	Name         string              `json:"name,omitempty"`
	Project      *DialogflowProject  `json:"project,omitempty"`
	SelfUri      string              `json:"selfUri,omitempty"`
}

type DialogflowAgentSummary struct {
	Description string             `json:"description,omitempty"`
	Id          string             `json:"id,omitempty"`
	Integration *DomainEntityRef   `json:"integration,omitempty"`
	Name        string             `json:"name,omitempty"`
	Project     *DialogflowProject `json:"project,omitempty"`
	SelfUri     string             `json:"selfUri,omitempty"`
}

type DialogflowAgentSummaryEntityListing struct {
	Entities    []*DialogflowAgentSummary `json:"entities,omitempty"`
	FirstUri    string                    `json:"firstUri,omitempty"`
	LastUri     string                    `json:"lastUri,omitempty"`
	NextUri     string                    `json:"nextUri,omitempty"`
	PageCount   int                       `json:"pageCount,omitempty"`
	PageNumber  int                       `json:"pageNumber,omitempty"`
	PageSize    int                       `json:"pageSize,omitempty"`
	PreviousUri string                    `json:"previousUri,omitempty"`
	SelfUri     string                    `json:"selfUri,omitempty"`
	Total       int64                     `json:"total,omitempty"`
}

type DialogflowCXAgent struct {
	Environments []*DialogflowCXEnvironment `json:"environments,omitempty"`
	Id           string                     `json:"id,omitempty"`
	Integration  *DomainEntityRef           `json:"integration,omitempty"`
	Languages    []string                   `json:"languages,omitempty"`
	Name         string                     `json:"name,omitempty"`
	Project      *DialogflowCXProject       `json:"project,omitempty"`
	SelfUri      string                     `json:"selfUri,omitempty"`
}

type DialogflowCXAgentSummary struct {
	Description string               `json:"description,omitempty"`
	Id          string               `json:"id,omitempty"`
	Integration *DomainEntityRef     `json:"integration,omitempty"`
	Name        string               `json:"name,omitempty"`
	Project     *DialogflowCXProject `json:"project,omitempty"`
	SelfUri     string               `json:"selfUri,omitempty"`
}

type DialogflowCXAgentSummaryEntityListing struct {
	Entities    []*DialogflowCXAgentSummary `json:"entities,omitempty"`
	FirstUri    string                      `json:"firstUri,omitempty"`
	LastUri     string                      `json:"lastUri,omitempty"`
	NextUri     string                      `json:"nextUri,omitempty"`
	PageCount   int                         `json:"pageCount,omitempty"`
	PageNumber  int                         `json:"pageNumber,omitempty"`
	PageSize    int                         `json:"pageSize,omitempty"`
	PreviousUri string                      `json:"previousUri,omitempty"`
	SelfUri     string                      `json:"selfUri,omitempty"`
	Total       int64                       `json:"total,omitempty"`
}

type DialogflowCXEnvironment struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type DialogflowCXProject struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

type DialogflowIntent struct {
	Name       string         `json:"name,omitempty"`
	Parameters map[string]any `json:"parameters,omitempty"`
}

type DialogflowProject struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

type DomainEntityRef struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type DraftValidationResult struct {
	Errors []*ErrorBody `json:"errors,omitempty"`
	Valid  bool         `json:"valid,omitempty"`
}

type EffectiveConfiguration struct {
	Advanced    map[string]any `json:"advanced,omitempty"`
	Credentials map[string]any `json:"credentials,omitempty"`
	Name        string         `json:"name,omitempty"`
	Notes       string         `json:"notes,omitempty"`
	Properties  map[string]any `json:"properties,omitempty"`
}

type ErrorBody struct {
	Code              string         `json:"code,omitempty"`
	ContextId         string         `json:"contextId,omitempty"`
	Details           []*Detail      `json:"details,omitempty"`
	EntityId          string         `json:"entityId,omitempty"`
	EntityName        string         `json:"entityName,omitempty"`
	Errors            []*ErrorBody   `json:"errors,omitempty"`
	Limit             *Limit         `json:"limit,omitempty"`
	Message           string         `json:"message,omitempty"`
	MessageParams     map[string]any `json:"messageParams,omitempty"`
	MessageWithParams string         `json:"messageWithParams,omitempty"`
	Status            int            `json:"status,omitempty"`
}

type FlattenedJsonSchemaDocument struct {
	ArrayProperties []string            `json:"arrayProperties,omitempty"`
	Schema          *JsonSchemaDocument `json:"schema,omitempty"`
}

type Function struct {
	DateCreated    string `json:"dateCreated,omitempty"`
	Description    string `json:"description,omitempty"`
	Handler        string `json:"handler,omitempty"`
	Id             string `json:"id,omitempty"`
	Name           string `json:"name,omitempty"`
	Runtime        string `json:"runtime,omitempty"`
	TimeoutSeconds int    `json:"timeoutSeconds,omitempty"`
	ZipId          string `json:"zipId,omitempty"`
}

type FunctionConfig struct {
	Function               *Function            `json:"function,omitempty"`
	Id                     string               `json:"id,omitempty"`
	SelfUri                string               `json:"selfUri,omitempty"`
	UploadExceptionHistory []*FunctionZipConfig `json:"uploadExceptionHistory,omitempty"`
	Zip                    *FunctionZipConfig   `json:"zip,omitempty"`
}

type FunctionRuntime struct {
	DateEndOfLife string `json:"dateEndOfLife,omitempty"`
	Description   string `json:"description,omitempty"`
	Name          string `json:"name,omitempty"`
	Status        string `json:"status,omitempty"`
}

type FunctionZipConfig struct {
	DateCreated  string `json:"dateCreated,omitempty"`
	ErrorMessage string `json:"errorMessage,omitempty"`
	Id           string `json:"id,omitempty"`
	Name         string `json:"name,omitempty"`
	RequestId    string `json:"requestId,omitempty"`
	Status       string `json:"status,omitempty"`
}

type HelpLink struct {
	Description string `json:"description,omitempty"`
	Title       string `json:"title,omitempty"`
	Uri         string `json:"uri,omitempty"`
}

type Image struct {
	ImageUri   string `json:"imageUri,omitempty"`
	Resolution string `json:"resolution,omitempty"`
}

type Integration struct {
	Attributes      map[string]any                `json:"attributes,omitempty"`
	Config          *IntegrationConfigurationInfo `json:"config,omitempty"`
	Id              string                        `json:"id,omitempty"`
	IntegrationType *IntegrationType              `json:"integrationType,omitempty"`
	IntendedState   string                        `json:"intendedState,omitempty"`
	Name            string                        `json:"name,omitempty"`
	Notes           string                        `json:"notes,omitempty"`
	ReportedState   *IntegrationStatusInfo        `json:"reportedState,omitempty"`
	SelfUri         string                        `json:"selfUri,omitempty"`
}

type IntegrationConfiguration struct {
	Advanced    map[string]any `json:"advanced,omitempty"`
	Credentials map[string]any `json:"credentials,omitempty"`
	Id          string         `json:"id,omitempty"`
	Name        string         `json:"name,omitempty"`
	Notes       string         `json:"notes,omitempty"`
	Properties  map[string]any `json:"properties,omitempty"`
	SelfUri     string         `json:"selfUri,omitempty"`
	Version     int            `json:"version,omitempty"`
}

type IntegrationConfigurationInfo struct {
	Current *IntegrationConfiguration `json:"current,omitempty"`
}

type IntegrationEntityListing struct {
	Entities    []*Integration `json:"entities,omitempty"`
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

type IntegrationStatusInfo struct {
	Code        string       `json:"code,omitempty"`
	Detail      *MessageInfo `json:"detail,omitempty"`
	Effective   string       `json:"effective,omitempty"`
	LastUpdated string       `json:"lastUpdated,omitempty"`
}

type IntegrationType struct {
	Category                  string         `json:"category,omitempty"`
	ConfigAdvancedSchemaUri   string         `json:"configAdvancedSchemaUri,omitempty"`
	ConfigPropertiesSchemaUri string         `json:"configPropertiesSchemaUri,omitempty"`
	Credentials               map[string]any `json:"credentials,omitempty"`
	Description               string         `json:"description,omitempty"`
	FaqUri                    string         `json:"faqUri,omitempty"`
	HelpLinks                 []*HelpLink    `json:"helpLinks,omitempty"`
	HelpUri                   string         `json:"helpUri,omitempty"`
	Id                        string         `json:"id,omitempty"`
	Images                    []*Image       `json:"images,omitempty"`
	MarketplaceUri            string         `json:"marketplaceUri,omitempty"`
	MaxInstances              int            `json:"maxInstances,omitempty"`
	Name                      string         `json:"name,omitempty"`
	NonInstallable            bool           `json:"nonInstallable,omitempty"`
	PrivacyPolicyUri          string         `json:"privacyPolicyUri,omitempty"`
	Provider                  string         `json:"provider,omitempty"`
	SalesContactUri           string         `json:"salesContactUri,omitempty"`
	SelfUri                   string         `json:"selfUri,omitempty"`
	SupportContactUri         string         `json:"supportContactUri,omitempty"`
	TermsOfServiceUri         string         `json:"termsOfServiceUri,omitempty"`
	UserPermissions           []string       `json:"userPermissions,omitempty"`
	VendorName                string         `json:"vendorName,omitempty"`
	VendorOAuthClientIds      []string       `json:"vendorOAuthClientIds,omitempty"`
	VendorWebsiteUri          string         `json:"vendorWebsiteUri,omitempty"`
}

type IntegrationTypeEntityListing struct {
	Entities    []*IntegrationType `json:"entities,omitempty"`
	FirstUri    string             `json:"firstUri,omitempty"`
	LastUri     string             `json:"lastUri,omitempty"`
	NextUri     string             `json:"nextUri,omitempty"`
	PageCount   int                `json:"pageCount,omitempty"`
	PageNumber  int                `json:"pageNumber,omitempty"`
	PageSize    int                `json:"pageSize,omitempty"`
	PreviousUri string             `json:"previousUri,omitempty"`
	SelfUri     string             `json:"selfUri,omitempty"`
	Total       int64              `json:"total,omitempty"`
}

type JsonSchemaDocument struct {
	AdditionalProperties map[string]any `json:"additionalProperties,omitempty"`
	Description          string         `json:"description,omitempty"`
	Id                   string         `json:"id,omitempty"`
	Properties           map[string]any `json:"properties,omitempty"`
	Required             []string       `json:"required,omitempty"`
	Schema               string         `json:"$schema,omitempty"`
	Title                string         `json:"title,omitempty"`
	Type                 string         `json:"type,omitempty"`
}

type LanguageOverride struct {
	Engine   string `json:"engine,omitempty"`
	Language string `json:"language,omitempty"`
	Voice    string `json:"voice,omitempty"`
}

type LexBot struct {
	Description string `json:"description,omitempty"`
	Id          string `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	SelfUri     string `json:"selfUri,omitempty"`
}

type LexBotAlias struct {
	Bot           *LexBot      `json:"bot,omitempty"`
	BotVersion    string       `json:"botVersion,omitempty"`
	FailureReason string       `json:"failureReason,omitempty"`
	Id            string       `json:"id,omitempty"`
	Intents       []*LexIntent `json:"intents,omitempty"`
	Language      string       `json:"language,omitempty"`
	Name          string       `json:"name,omitempty"`
	SelfUri       string       `json:"selfUri,omitempty"`
	Status        string       `json:"status,omitempty"`
}

type LexBotAliasEntityListing struct {
	Entities    []*LexBotAlias `json:"entities,omitempty"`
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

type LexBotEntityListing struct {
	Entities    []*LexBot `json:"entities,omitempty"`
	FirstUri    string    `json:"firstUri,omitempty"`
	LastUri     string    `json:"lastUri,omitempty"`
	NextUri     string    `json:"nextUri,omitempty"`
	PageCount   int       `json:"pageCount,omitempty"`
	PageNumber  int       `json:"pageNumber,omitempty"`
	PageSize    int       `json:"pageSize,omitempty"`
	PreviousUri string    `json:"previousUri,omitempty"`
	SelfUri     string    `json:"selfUri,omitempty"`
	Total       int64     `json:"total,omitempty"`
}

type LexIntent struct {
	Description string         `json:"description,omitempty"`
	Name        string         `json:"name,omitempty"`
	Slots       map[string]any `json:"slots,omitempty"`
	Version     string         `json:"version,omitempty"`
}

type LexV2Bot struct {
	BotId       string `json:"botId,omitempty"`
	Description string `json:"description,omitempty"`
	Id          string `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	Region      string `json:"region,omitempty"`
	SelfUri     string `json:"selfUri,omitempty"`
}

type LexV2BotAlias struct {
	AliasId    string         `json:"aliasId,omitempty"`
	Bot        *LexV2Bot      `json:"bot,omitempty"`
	BotVersion string         `json:"botVersion,omitempty"`
	Id         string         `json:"id,omitempty"`
	Intents    []*LexV2Intent `json:"intents,omitempty"`
	Language   string         `json:"language,omitempty"`
	Name       string         `json:"name,omitempty"`
	Region     string         `json:"region,omitempty"`
	SelfUri    string         `json:"selfUri,omitempty"`
	Status     string         `json:"status,omitempty"`
}

type LexV2BotAliasEntityListing struct {
	Entities    []*LexV2BotAlias `json:"entities,omitempty"`
	FirstUri    string           `json:"firstUri,omitempty"`
	LastUri     string           `json:"lastUri,omitempty"`
	NextUri     string           `json:"nextUri,omitempty"`
	PageCount   int              `json:"pageCount,omitempty"`
	PageNumber  int              `json:"pageNumber,omitempty"`
	PageSize    int              `json:"pageSize,omitempty"`
	PreviousUri string           `json:"previousUri,omitempty"`
	SelfUri     string           `json:"selfUri,omitempty"`
	Total       int64            `json:"total,omitempty"`
}

type LexV2BotEntityListing struct {
	Entities    []*LexV2Bot `json:"entities,omitempty"`
	FirstUri    string      `json:"firstUri,omitempty"`
	LastUri     string      `json:"lastUri,omitempty"`
	NextUri     string      `json:"nextUri,omitempty"`
	PageCount   int         `json:"pageCount,omitempty"`
	PageNumber  int         `json:"pageNumber,omitempty"`
	PageSize    int         `json:"pageSize,omitempty"`
	PreviousUri string      `json:"previousUri,omitempty"`
	SelfUri     string      `json:"selfUri,omitempty"`
	Total       int64       `json:"total,omitempty"`
}

type LexV2Intent struct {
	Description string         `json:"description,omitempty"`
	IntentId    string         `json:"intentId,omitempty"`
	IntentName  string         `json:"intentName,omitempty"`
	Slots       map[string]any `json:"slots,omitempty"`
}

type Limit struct {
	Key       string `json:"key,omitempty"`
	Namespace string `json:"namespace,omitempty"`
	Value     int64  `json:"value,omitempty"`
}

type MessageInfo struct {
	LocalizableMessageCode string         `json:"localizableMessageCode,omitempty"`
	Message                string         `json:"message,omitempty"`
	MessageParams          map[string]any `json:"messageParams,omitempty"`
	MessageWithParams      string         `json:"messageWithParams,omitempty"`
}

type NuanceApplication struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
	Tag  string `json:"tag,omitempty"`
}

type NuanceBot struct {
	Application        *NuanceApplication       `json:"application,omitempty"`
	Channels           []*NuanceChannel         `json:"channels,omitempty"`
	Credentials        []*NuanceBotCredentials  `json:"credentials,omitempty"`
	Geography          *NuanceGeography         `json:"geography,omitempty"`
	Id                 string                   `json:"id,omitempty"`
	IntegrationId      string                   `json:"integrationId,omitempty"`
	Locales            []string                 `json:"locales,omitempty"`
	Name               string                   `json:"name,omitempty"`
	NuanceEnvironment  *NuanceEnvironment       `json:"nuanceEnvironment,omitempty"`
	NuanceOrganization *NuanceOrganization      `json:"nuanceOrganization,omitempty"`
	SelfUri            string                   `json:"selfUri,omitempty"`
	TransferNodes      []*NuanceBotTransferNode `json:"transferNodes,omitempty"`
	Variables          []*NuanceBotVariable     `json:"variables,omitempty"`
}

type NuanceBotCredentials struct {
	AppId                string `json:"appId,omitempty"`
	ClientId             string `json:"clientId,omitempty"`
	ClientSecret         string `json:"clientSecret,omitempty"`
	ClientSecretProvided bool   `json:"clientSecretProvided,omitempty"`
}

type NuanceBotEntityListing struct {
	Entities    []*NuanceBot `json:"entities,omitempty"`
	FirstUri    string       `json:"firstUri,omitempty"`
	LastUri     string       `json:"lastUri,omitempty"`
	NextUri     string       `json:"nextUri,omitempty"`
	PageCount   int          `json:"pageCount,omitempty"`
	PageNumber  int          `json:"pageNumber,omitempty"`
	PageSize    int          `json:"pageSize,omitempty"`
	PreviousUri string       `json:"previousUri,omitempty"`
	SelfUri     string       `json:"selfUri,omitempty"`
	Total       int64        `json:"total,omitempty"`
}

type NuanceBotLaunchSettings struct {
	BotExecutionConfigurations []*BotExecutionConfiguration `json:"botExecutionConfigurations,omitempty"`
}

type NuanceBotTransferNode struct {
	Description      string               `json:"description,omitempty"`
	Id               string               `json:"id,omitempty"`
	Name             string               `json:"name,omitempty"`
	RequestVariables []*NuanceBotVariable `json:"requestVariables,omitempty"`
	Type             string               `json:"type,omitempty"`
}

type NuanceBotVariable struct {
	ComplexGenericVariableInfo *ComplexVariableInfo `json:"complexGenericVariableInfo,omitempty"`
	Description                string               `json:"description,omitempty"`
	Id                         string               `json:"id,omitempty"`
	Name                       string               `json:"name,omitempty"`
	Reserved                   bool                 `json:"reserved,omitempty"`
	SimpleVariableInfo         string               `json:"simpleVariableInfo,omitempty"`
}

type NuanceChannel struct {
	Color string   `json:"color,omitempty"`
	Id    string   `json:"id,omitempty"`
	Modes []string `json:"modes,omitempty"`
	Name  string   `json:"name,omitempty"`
}

type NuanceEnvironment struct {
	EnvironmentDesignation string `json:"environmentDesignation,omitempty"`
	ExecutionHost          string `json:"executionHost,omitempty"`
	Id                     string `json:"id,omitempty"`
	Name                   string `json:"name,omitempty"`
}

type NuanceGeography struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

type NuanceOrganization struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

type PostActionInput struct {
	Category      string               `json:"category,omitempty"`
	Config        *ActionConfig        `json:"config,omitempty"`
	Contract      *ActionContractInput `json:"contract,omitempty"`
	IntegrationId string               `json:"integrationId,omitempty"`
	Name          string               `json:"name,omitempty"`
	Secure        bool                 `json:"secure,omitempty"`
}

type PostInputContract struct {
	InputSchema *JsonSchemaDocument `json:"inputSchema,omitempty"`
}

type PostOutputContract struct {
	SuccessSchema *JsonSchemaDocument `json:"successSchema,omitempty"`
}

type PublishDraftInput struct {
	Version int `json:"version,omitempty"`
}

type RequestConfig struct {
	Headers            map[string]any `json:"headers,omitempty"`
	RequestTemplate    string         `json:"requestTemplate,omitempty"`
	RequestTemplateUri string         `json:"requestTemplateUri,omitempty"`
	RequestType        string         `json:"requestType,omitempty"`
	RequestUrlTemplate string         `json:"requestUrlTemplate,omitempty"`
}

type ResponseConfig struct {
	SuccessTemplate        string         `json:"successTemplate,omitempty"`
	SuccessTemplateUri     string         `json:"successTemplateUri,omitempty"`
	TranslationMap         map[string]any `json:"translationMap,omitempty"`
	TranslationMapDefaults map[string]any `json:"translationMapDefaults,omitempty"`
}

type SttEngineEntity struct {
	GrammarBased bool                  `json:"grammarBased,omitempty"`
	Id           string                `json:"id,omitempty"`
	Name         string                `json:"name,omitempty"`
	ReplacedBy   *AddressableEntityRef `json:"replacedBy,omitempty"`
	SelfUri      string                `json:"selfUri,omitempty"`
}

type SttEngineEntityListing struct {
	Entities    []*SttEngineEntity `json:"entities,omitempty"`
	FirstUri    string             `json:"firstUri,omitempty"`
	LastUri     string             `json:"lastUri,omitempty"`
	NextUri     string             `json:"nextUri,omitempty"`
	PageCount   int                `json:"pageCount,omitempty"`
	PageNumber  int                `json:"pageNumber,omitempty"`
	PageSize    int                `json:"pageSize,omitempty"`
	PreviousUri string             `json:"previousUri,omitempty"`
	SelfUri     string             `json:"selfUri,omitempty"`
	Total       int64              `json:"total,omitempty"`
}

type TestExecutionOperationResult struct {
	DurationMs int64          `json:"durationMs,omitempty"`
	Error      *ErrorBody     `json:"error,omitempty"`
	Name       string         `json:"name,omitempty"`
	Result     map[string]any `json:"result,omitempty"`
	Step       int            `json:"step,omitempty"`
	Success    bool           `json:"success,omitempty"`
}

type TestExecutionResult struct {
	DurationMs  int64                           `json:"durationMs,omitempty"`
	Error       *ErrorBody                      `json:"error,omitempty"`
	FinalResult map[string]any                  `json:"finalResult,omitempty"`
	Operations  []*TestExecutionOperationResult `json:"operations,omitempty"`
	Success     bool                            `json:"success,omitempty"`
}

type TrustedCertificateInfo struct {
	Description  string `json:"description,omitempty"`
	SerialNumber string `json:"serialNumber,omitempty"`
	Signature    string `json:"signature,omitempty"`
}

type TrustedCertificates struct {
	Entities []*TrustedCertificateInfo `json:"entities,omitempty"`
	Total    int                       `json:"total,omitempty"`
}

type TtsEngineEntity struct {
	Id            string            `json:"id,omitempty"`
	IsDefault     bool              `json:"isDefault,omitempty"`
	IsSecure      bool              `json:"isSecure,omitempty"`
	Languages     []string          `json:"languages,omitempty"`
	Name          string            `json:"name,omitempty"`
	OutputFormats []string          `json:"outputFormats,omitempty"`
	SelfUri       string            `json:"selfUri,omitempty"`
	Voices        []*TtsVoiceEntity `json:"voices,omitempty"`
}

type TtsEngineEntityListing struct {
	Entities    []*TtsEngineEntity `json:"entities,omitempty"`
	FirstUri    string             `json:"firstUri,omitempty"`
	LastUri     string             `json:"lastUri,omitempty"`
	NextUri     string             `json:"nextUri,omitempty"`
	PageCount   int                `json:"pageCount,omitempty"`
	PageNumber  int                `json:"pageNumber,omitempty"`
	PageSize    int                `json:"pageSize,omitempty"`
	PreviousUri string             `json:"previousUri,omitempty"`
	SelfUri     string             `json:"selfUri,omitempty"`
	Total       int64              `json:"total,omitempty"`
}

type TtsSettings struct {
	DefaultEngine     string              `json:"defaultEngine,omitempty"`
	LanguageOverrides []*LanguageOverride `json:"languageOverrides,omitempty"`
}

type TtsVoiceEntity struct {
	DisplayName     string           `json:"displayName,omitempty"`
	Engine          *TtsEngineEntity `json:"engine,omitempty"`
	Gender          string           `json:"gender,omitempty"`
	Id              string           `json:"id,omitempty"`
	IsDefault       bool             `json:"isDefault,omitempty"`
	Language        string           `json:"language,omitempty"`
	Name            string           `json:"name,omitempty"`
	Provider        string           `json:"provider,omitempty"`
	SelfUri         string           `json:"selfUri,omitempty"`
	SupportedModels []string         `json:"supportedModels,omitempty"`
	VoiceType       string           `json:"voiceType,omitempty"`
}

type TtsVoiceEntityListing struct {
	Entities    []*TtsVoiceEntity `json:"entities,omitempty"`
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

type UCIcon struct {
	Vector string `json:"vector,omitempty"`
}

type UCThirdPartyPresence struct {
	DateModified string `json:"dateModified,omitempty"`
	Email        string `json:"email,omitempty"`
	Message      string `json:"message,omitempty"`
	Presence     string `json:"presence,omitempty"`
}

type UnifiedCommunicationsIntegration struct {
	BadgeIcons                map[string]any        `json:"badgeIcons,omitempty"`
	I10n                      map[string]any        `json:"i10n,omitempty"`
	Icon                      *UCIcon               `json:"icon,omitempty"`
	Id                        string                `json:"id,omitempty"`
	IncludeBadge              bool                  `json:"includeBadge,omitempty"`
	IntegrationPresenceSource string                `json:"integrationPresenceSource,omitempty"`
	Name                      string                `json:"name,omitempty"`
	OauthScopes               []string              `json:"oauthScopes,omitempty"`
	PbxPermission             string                `json:"pbxPermission,omitempty"`
	PollIntervalSec           int                   `json:"pollIntervalSec,omitempty"`
	PolledPresence            bool                  `json:"polledPresence,omitempty"`
	SelfUri                   string                `json:"selfUri,omitempty"`
	UcIntegrationKey          *AddressableEntityRef `json:"ucIntegrationKey,omitempty"`
	UserPermissions           []string              `json:"userPermissions,omitempty"`
}

type UnifiedCommunicationsIntegrationListing struct {
	Entities    []*UnifiedCommunicationsIntegration `json:"entities,omitempty"`
	FirstUri    string                              `json:"firstUri,omitempty"`
	LastUri     string                              `json:"lastUri,omitempty"`
	NextUri     string                              `json:"nextUri,omitempty"`
	PageCount   int                                 `json:"pageCount,omitempty"`
	PageNumber  int                                 `json:"pageNumber,omitempty"`
	PageSize    int                                 `json:"pageSize,omitempty"`
	PreviousUri string                              `json:"previousUri,omitempty"`
	SelfUri     string                              `json:"selfUri,omitempty"`
	Total       int64                               `json:"total,omitempty"`
}

type UpdateActionInput struct {
	Category string        `json:"category,omitempty"`
	Config   *ActionConfig `json:"config,omitempty"`
	Name     string        `json:"name,omitempty"`
	Version  int           `json:"version,omitempty"`
}

type UpdateDraftInput struct {
	Category string               `json:"category,omitempty"`
	Config   *ActionConfig        `json:"config,omitempty"`
	Contract *ActionContractInput `json:"contract,omitempty"`
	Name     string               `json:"name,omitempty"`
	Secure   bool                 `json:"secure,omitempty"`
	Version  int                  `json:"version,omitempty"`
}

type UserApp struct {
	Config          *UserAppConfigurationInfo `json:"config,omitempty"`
	Id              string                    `json:"id,omitempty"`
	IntegrationType *IntegrationType          `json:"integrationType,omitempty"`
	Name            string                    `json:"name,omitempty"`
	SelfUri         string                    `json:"selfUri,omitempty"`
}

type UserAppConfigurationInfo struct {
	Current   *IntegrationConfiguration `json:"current,omitempty"`
	Effective *EffectiveConfiguration   `json:"effective,omitempty"`
}

type UserAppEntityListing struct {
	Entities    []*UserApp `json:"entities,omitempty"`
	FirstUri    string     `json:"firstUri,omitempty"`
	LastUri     string     `json:"lastUri,omitempty"`
	NextUri     string     `json:"nextUri,omitempty"`
	PageCount   int        `json:"pageCount,omitempty"`
	PageNumber  int        `json:"pageNumber,omitempty"`
	PageSize    int        `json:"pageSize,omitempty"`
	PreviousUri string     `json:"previousUri,omitempty"`
	SelfUri     string     `json:"selfUri,omitempty"`
	Total       int64      `json:"total,omitempty"`
}

type WebhookInvocationResponse struct {
	InvocationId string `json:"invocationId,omitempty"`
}
