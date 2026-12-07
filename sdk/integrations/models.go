package integrations

type Action struct {
	Category      *string         `json:"category,omitempty"`
	Config        *ActionConfig   `json:"config,omitempty"`
	Contract      *ActionContract `json:"contract,omitempty"`
	Id            *string         `json:"id,omitempty"`
	IntegrationId *string         `json:"integrationId,omitempty"`
	Name          *string         `json:"name,omitempty"`
	Secure        *bool           `json:"secure,omitempty"`
	SelfUri       *string         `json:"selfUri,omitempty"`
	Version       *int            `json:"version,omitempty"`
}

type ActionCertificate struct {
	Certificate      *string `json:"certificate,omitempty"`
	SigningAuthority *string `json:"signingAuthority,omitempty"`
	Status           *string `json:"status,omitempty"`
	Type             *string `json:"type,omitempty"`
}

type ActionCertificateListing struct {
	Entities    []*ActionCertificate `json:"entities,omitempty"`
	FirstUri    *string              `json:"firstUri,omitempty"`
	LastUri     *string              `json:"lastUri,omitempty"`
	NextUri     *string              `json:"nextUri,omitempty"`
	PageCount   *int                 `json:"pageCount,omitempty"`
	PageNumber  *int                 `json:"pageNumber,omitempty"`
	PageSize    *int                 `json:"pageSize,omitempty"`
	PreviousUri *string              `json:"previousUri,omitempty"`
	SelfUri     *string              `json:"selfUri,omitempty"`
	Total       *int64               `json:"total,omitempty"`
}

type ActionConfig struct {
	Request        *RequestConfig  `json:"request,omitempty"`
	Response       *ResponseConfig `json:"response,omitempty"`
	TimeoutSeconds *int            `json:"timeoutSeconds,omitempty"`
}

type ActionContract struct {
	Input  *ActionInput  `json:"input,omitempty"`
	Output *ActionOutput `json:"output,omitempty"`
}

type ActionContractInput struct {
	Input  *PostInputContract  `json:"input"`
	Output *PostOutputContract `json:"output"`
}

type ActionEntityListing struct {
	Entities    []*Action `json:"entities,omitempty"`
	FirstUri    *string   `json:"firstUri,omitempty"`
	LastUri     *string   `json:"lastUri,omitempty"`
	NextUri     *string   `json:"nextUri,omitempty"`
	PageCount   *int      `json:"pageCount,omitempty"`
	PageNumber  *int      `json:"pageNumber,omitempty"`
	PageSize    *int      `json:"pageSize,omitempty"`
	PreviousUri *string   `json:"previousUri,omitempty"`
	SelfUri     *string   `json:"selfUri,omitempty"`
	Total       *int64    `json:"total,omitempty"`
}

type ActionInput struct {
	InputSchema          *JsonSchemaDocument `json:"inputSchema,omitempty"`
	InputSchemaFlattened *JsonSchemaDocument `json:"inputSchemaFlattened,omitempty"`
	InputSchemaUri       *string             `json:"inputSchemaUri,omitempty"`
}

type ActionOutput struct {
	ErrorSchema            *JsonSchemaDocument          `json:"errorSchema,omitempty"`
	ErrorSchemaFlattened   *FlattenedJsonSchemaDocument `json:"errorSchemaFlattened,omitempty"`
	ErrorSchemaUri         *string                      `json:"errorSchemaUri,omitempty"`
	SuccessSchema          *JsonSchemaDocument          `json:"successSchema,omitempty"`
	SuccessSchemaFlattened *FlattenedJsonSchemaDocument `json:"successSchemaFlattened,omitempty"`
	SuccessSchemaUri       *string                      `json:"successSchemaUri,omitempty"`
}

type AddressableEntityRef struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type AsyncJob struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
	State   *string `json:"state,omitempty"`
}

type AudioConnectorIntegration struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type AudioConnectorIntegrationEntityListing struct {
	Entities    []*AudioConnectorIntegration `json:"entities,omitempty"`
	FirstUri    *string                      `json:"firstUri,omitempty"`
	LastUri     *string                      `json:"lastUri,omitempty"`
	NextUri     *string                      `json:"nextUri,omitempty"`
	PageCount   *int                         `json:"pageCount,omitempty"`
	PageNumber  *int                         `json:"pageNumber,omitempty"`
	PageSize    *int                         `json:"pageSize,omitempty"`
	PreviousUri *string                      `json:"previousUri,omitempty"`
	SelfUri     *string                      `json:"selfUri,omitempty"`
	Total       *int64                       `json:"total,omitempty"`
}

type BotConnectorBot struct {
	BotCompositeTag *string                   `json:"botCompositeTag,omitempty"`
	Description     *string                   `json:"description,omitempty"`
	Id              string                    `json:"id"`
	Name            *string                   `json:"name,omitempty"`
	SelfUri         *string                   `json:"selfUri,omitempty"`
	Versions        []*BotConnectorBotVersion `json:"versions"`
}

type BotConnectorBotSummaryEntityListing struct {
	Entities    []*BotSummary `json:"entities,omitempty"`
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

type BotConnectorBotVersion struct {
	Intents            []*BotIntent `json:"intents"`
	SupportedLanguages []string     `json:"supportedLanguages"`
	Version            string       `json:"version"`
}

type BotConnectorBotVersionSummaryEntityListing struct {
	Entities    []*BotVersionSummary `json:"entities,omitempty"`
	FirstUri    *string              `json:"firstUri,omitempty"`
	LastUri     *string              `json:"lastUri,omitempty"`
	NextUri     *string              `json:"nextUri,omitempty"`
	PageCount   *int                 `json:"pageCount,omitempty"`
	PageNumber  *int                 `json:"pageNumber,omitempty"`
	PageSize    *int                 `json:"pageSize,omitempty"`
	PreviousUri *string              `json:"previousUri,omitempty"`
	SelfUri     *string              `json:"selfUri,omitempty"`
	Total       *int64               `json:"total,omitempty"`
}

type BotExecutionConfiguration struct {
	BotCredentials *NuanceBotCredentials `json:"botCredentials"`
	BotId          string                `json:"botId"`
	ExecutionHost  string                `json:"executionHost"`
}

type BotIntent struct {
	Name  string              `json:"name"`
	Slots map[string]*BotSlot `json:"slots,omitempty"`
}

type BotList struct {
	ChatBots []*BotConnectorBot `json:"chatBots"`
}

type BotSlot struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type BotSummary struct {
	BotCompositeTag *string `json:"botCompositeTag,omitempty"`
	Description     *string `json:"description,omitempty"`
	Id              string  `json:"id"`
	Name            string  `json:"name"`
}

type BotVersionSummary struct {
	BotCompositeTag *string `json:"botCompositeTag,omitempty"`
	Description     *string `json:"description,omitempty"`
	Id              string  `json:"id"`
	Name            string  `json:"name"`
	Version         string  `json:"version"`
}

type Category struct {
	Name *string `json:"name,omitempty"`
}

type CategoryEntityListing struct {
	Entities   []*Category `json:"entities,omitempty"`
	PageCount  *int        `json:"pageCount,omitempty"`
	PageNumber *int        `json:"pageNumber,omitempty"`
	PageSize   *int        `json:"pageSize,omitempty"`
	Total      *int64      `json:"total,omitempty"`
}

type ClientApp struct {
	Attributes      map[string]string           `json:"attributes,omitempty"`
	Config          *ClientAppConfigurationInfo `json:"config,omitempty"`
	Id              *string                     `json:"id,omitempty"`
	IntegrationType *IntegrationType            `json:"integrationType,omitempty"`
	IntendedState   string                      `json:"intendedState"`
	Name            *string                     `json:"name,omitempty"`
	Notes           *string                     `json:"notes,omitempty"`
	ReportedState   *IntegrationStatusInfo      `json:"reportedState,omitempty"`
	SelfUri         *string                     `json:"selfUri,omitempty"`
}

type ClientAppConfigurationInfo struct {
	Current   *IntegrationConfiguration `json:"current,omitempty"`
	Effective *EffectiveConfiguration   `json:"effective,omitempty"`
}

type ClientAppEntityListing struct {
	Entities    []*ClientApp `json:"entities,omitempty"`
	FirstUri    *string      `json:"firstUri,omitempty"`
	LastUri     *string      `json:"lastUri,omitempty"`
	NextUri     *string      `json:"nextUri,omitempty"`
	PageCount   *int         `json:"pageCount,omitempty"`
	PageNumber  *int         `json:"pageNumber,omitempty"`
	PageSize    *int         `json:"pageSize,omitempty"`
	PreviousUri *string      `json:"previousUri,omitempty"`
	SelfUri     *string      `json:"selfUri,omitempty"`
	Total       *int64       `json:"total,omitempty"`
}

type ComplexVariableInfo struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type CreateIntegrationRequest struct {
	Id              *string          `json:"id,omitempty"`
	IntegrationType *IntegrationType `json:"integrationType"`
	Name            string           `json:"name"`
	SelfUri         *string          `json:"selfUri,omitempty"`
}

type Credential struct {
	CredentialFields map[string]string `json:"credentialFields,omitempty"`
	Id               *string           `json:"id,omitempty"`
	Name             *string           `json:"name,omitempty"`
	SelfUri          *string           `json:"selfUri,omitempty"`
	Type             *CredentialType   `json:"type"`
}

type CredentialInfo struct {
	CreatedDate  *string         `json:"createdDate,omitempty"`
	Id           *string         `json:"id,omitempty"`
	ModifiedDate *string         `json:"modifiedDate,omitempty"`
	Name         *string         `json:"name,omitempty"`
	SelfUri      *string         `json:"selfUri,omitempty"`
	Type         *CredentialType `json:"type,omitempty"`
}

type CredentialInfoCursorListing struct {
	Entities    []*CredentialInfo `json:"entities,omitempty"`
	NextUri     *string           `json:"nextUri,omitempty"`
	PreviousUri *string           `json:"previousUri,omitempty"`
	SelfUri     *string           `json:"selfUri,omitempty"`
}

type CredentialInfoListing struct {
	Entities    []*CredentialInfo `json:"entities,omitempty"`
	FirstUri    *string           `json:"firstUri,omitempty"`
	LastUri     *string           `json:"lastUri,omitempty"`
	NextUri     *string           `json:"nextUri,omitempty"`
	PageCount   *int              `json:"pageCount,omitempty"`
	PageNumber  *int              `json:"pageNumber,omitempty"`
	PageSize    *int              `json:"pageSize,omitempty"`
	PreviousUri *string           `json:"previousUri,omitempty"`
	SelfUri     *string           `json:"selfUri,omitempty"`
	Total       *int64            `json:"total,omitempty"`
}

type CredentialSpecification struct {
	CredentialTypes []string `json:"credentialTypes,omitempty"`
	Required        *bool    `json:"required,omitempty"`
	Title           *string  `json:"title,omitempty"`
}

type CredentialType struct {
	DisplayOrder []string       `json:"displayOrder,omitempty"`
	Id           *string        `json:"id,omitempty"`
	Name         *string        `json:"name,omitempty"`
	Properties   map[string]any `json:"properties,omitempty"`
	Required     []string       `json:"required,omitempty"`
}

type Detail struct {
	EntityId   *string `json:"entityId,omitempty"`
	EntityName *string `json:"entityName,omitempty"`
	ErrorCode  *string `json:"errorCode,omitempty"`
	FieldName  *string `json:"fieldName,omitempty"`
}

type DialogflowAgent struct {
	Environments []string            `json:"environments,omitempty"`
	Id           *string             `json:"id,omitempty"`
	Integration  *DomainEntityRef    `json:"integration,omitempty"`
	Intents      []*DialogflowIntent `json:"intents,omitempty"`
	Languages    []string            `json:"languages,omitempty"`
	Name         *string             `json:"name,omitempty"`
	Project      *DialogflowProject  `json:"project,omitempty"`
	SelfUri      *string             `json:"selfUri,omitempty"`
}

type DialogflowAgentSummary struct {
	Description *string            `json:"description,omitempty"`
	Id          *string            `json:"id,omitempty"`
	Integration *DomainEntityRef   `json:"integration,omitempty"`
	Name        *string            `json:"name,omitempty"`
	Project     *DialogflowProject `json:"project,omitempty"`
	SelfUri     *string            `json:"selfUri,omitempty"`
}

type DialogflowAgentSummaryEntityListing struct {
	Entities    []*DialogflowAgentSummary `json:"entities,omitempty"`
	FirstUri    *string                   `json:"firstUri,omitempty"`
	LastUri     *string                   `json:"lastUri,omitempty"`
	NextUri     *string                   `json:"nextUri,omitempty"`
	PageCount   *int                      `json:"pageCount,omitempty"`
	PageNumber  *int                      `json:"pageNumber,omitempty"`
	PageSize    *int                      `json:"pageSize,omitempty"`
	PreviousUri *string                   `json:"previousUri,omitempty"`
	SelfUri     *string                   `json:"selfUri,omitempty"`
	Total       *int64                    `json:"total,omitempty"`
}

type DialogflowCXAgent struct {
	Environments []*DialogflowCXEnvironment `json:"environments,omitempty"`
	Id           *string                    `json:"id,omitempty"`
	Integration  *DomainEntityRef           `json:"integration,omitempty"`
	Languages    []string                   `json:"languages,omitempty"`
	Name         *string                    `json:"name,omitempty"`
	Project      *DialogflowCXProject       `json:"project,omitempty"`
	SelfUri      *string                    `json:"selfUri,omitempty"`
}

type DialogflowCXAgentSummary struct {
	Description *string              `json:"description,omitempty"`
	Id          *string              `json:"id,omitempty"`
	Integration *DomainEntityRef     `json:"integration,omitempty"`
	Name        *string              `json:"name,omitempty"`
	Project     *DialogflowCXProject `json:"project,omitempty"`
	SelfUri     *string              `json:"selfUri,omitempty"`
}

type DialogflowCXAgentSummaryEntityListing struct {
	Entities    []*DialogflowCXAgentSummary `json:"entities,omitempty"`
	FirstUri    *string                     `json:"firstUri,omitempty"`
	LastUri     *string                     `json:"lastUri,omitempty"`
	NextUri     *string                     `json:"nextUri,omitempty"`
	PageCount   *int                        `json:"pageCount,omitempty"`
	PageNumber  *int                        `json:"pageNumber,omitempty"`
	PageSize    *int                        `json:"pageSize,omitempty"`
	PreviousUri *string                     `json:"previousUri,omitempty"`
	SelfUri     *string                     `json:"selfUri,omitempty"`
	Total       *int64                      `json:"total,omitempty"`
}

type DialogflowCXEnvironment struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type DialogflowCXProject struct {
	Id   *string `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
}

type DialogflowIntent struct {
	Name       string                          `json:"name"`
	Parameters map[string]*DialogflowParameter `json:"parameters"`
}

type DialogflowParameter struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type DialogflowProject struct {
	Id   *string `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
}

type DomainEntityRef struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type DraftValidationResult struct {
	Errors []*ErrorBody `json:"errors,omitempty"`
	Valid  *bool        `json:"valid,omitempty"`
}

type EffectiveConfiguration struct {
	Advanced    map[string]map[string]any  `json:"advanced"`
	Credentials map[string]*CredentialInfo `json:"credentials"`
	Name        string                     `json:"name"`
	Notes       string                     `json:"notes"`
	Properties  map[string]map[string]any  `json:"properties"`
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

type FlattenedJsonSchemaDocument struct {
	ArrayProperties []string            `json:"arrayProperties,omitempty"`
	Schema          *JsonSchemaDocument `json:"schema,omitempty"`
}

type Function struct {
	DateCreated    *string `json:"dateCreated,omitempty"`
	Description    string  `json:"description"`
	Handler        string  `json:"handler"`
	Id             *string `json:"id,omitempty"`
	Name           *string `json:"name,omitempty"`
	Runtime        string  `json:"runtime"`
	TimeoutSeconds *int    `json:"timeoutSeconds,omitempty"`
	ZipId          *string `json:"zipId,omitempty"`
}

type FunctionConfig struct {
	Function               *Function            `json:"function,omitempty"`
	Id                     *string              `json:"id,omitempty"`
	SelfUri                *string              `json:"selfUri,omitempty"`
	UploadExceptionHistory []*FunctionZipConfig `json:"uploadExceptionHistory,omitempty"`
	Zip                    *FunctionZipConfig   `json:"zip,omitempty"`
}

type FunctionRuntime struct {
	DateEndOfLife *string `json:"dateEndOfLife,omitempty"`
	Description   *string `json:"description,omitempty"`
	Name          *string `json:"name,omitempty"`
	Status        *string `json:"status,omitempty"`
}

type FunctionZipConfig struct {
	DateCreated  *string `json:"dateCreated,omitempty"`
	ErrorMessage *string `json:"errorMessage,omitempty"`
	Id           *string `json:"id,omitempty"`
	Name         *string `json:"name,omitempty"`
	RequestId    *string `json:"requestId,omitempty"`
	Status       *string `json:"status,omitempty"`
}

type HelpLink struct {
	Description *string `json:"description,omitempty"`
	Title       *string `json:"title,omitempty"`
	Uri         *string `json:"uri,omitempty"`
}

type Image struct {
	ImageUri   *string `json:"imageUri,omitempty"`
	Resolution *string `json:"resolution,omitempty"`
}

type Integration struct {
	Attributes      map[string]string             `json:"attributes,omitempty"`
	Config          *IntegrationConfigurationInfo `json:"config,omitempty"`
	Id              *string                       `json:"id,omitempty"`
	IntegrationType *IntegrationType              `json:"integrationType,omitempty"`
	IntendedState   string                        `json:"intendedState"`
	Name            *string                       `json:"name,omitempty"`
	Notes           *string                       `json:"notes,omitempty"`
	ReportedState   *IntegrationStatusInfo        `json:"reportedState,omitempty"`
	SelfUri         *string                       `json:"selfUri,omitempty"`
}

type IntegrationConfiguration struct {
	Advanced    map[string]any             `json:"advanced"`
	Credentials map[string]*CredentialInfo `json:"credentials"`
	Id          *string                    `json:"id,omitempty"`
	Name        string                     `json:"name"`
	Notes       string                     `json:"notes"`
	Properties  map[string]any             `json:"properties"`
	SelfUri     *string                    `json:"selfUri,omitempty"`
	Version     int                        `json:"version"`
}

type IntegrationConfigurationInfo struct {
	Current *IntegrationConfiguration `json:"current,omitempty"`
}

type IntegrationEntityListing struct {
	Entities    []*Integration `json:"entities,omitempty"`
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

type IntegrationStatusInfo struct {
	Code        *string      `json:"code,omitempty"`
	Detail      *MessageInfo `json:"detail,omitempty"`
	Effective   *string      `json:"effective,omitempty"`
	LastUpdated *string      `json:"lastUpdated,omitempty"`
}

type IntegrationType struct {
	Category                  *string                             `json:"category,omitempty"`
	ConfigAdvancedSchemaUri   *string                             `json:"configAdvancedSchemaUri,omitempty"`
	ConfigPropertiesSchemaUri *string                             `json:"configPropertiesSchemaUri,omitempty"`
	Credentials               map[string]*CredentialSpecification `json:"credentials,omitempty"`
	Description               *string                             `json:"description,omitempty"`
	FaqUri                    *string                             `json:"faqUri,omitempty"`
	HelpLinks                 []*HelpLink                         `json:"helpLinks,omitempty"`
	HelpUri                   *string                             `json:"helpUri,omitempty"`
	Id                        string                              `json:"id"`
	Images                    []*Image                            `json:"images,omitempty"`
	MarketplaceUri            *string                             `json:"marketplaceUri,omitempty"`
	MaxInstances              *int                                `json:"maxInstances,omitempty"`
	Name                      *string                             `json:"name,omitempty"`
	NonInstallable            *bool                               `json:"nonInstallable,omitempty"`
	PrivacyPolicyUri          *string                             `json:"privacyPolicyUri,omitempty"`
	Provider                  *string                             `json:"provider,omitempty"`
	SalesContactUri           *string                             `json:"salesContactUri,omitempty"`
	SelfUri                   *string                             `json:"selfUri,omitempty"`
	SupportContactUri         *string                             `json:"supportContactUri,omitempty"`
	TermsOfServiceUri         *string                             `json:"termsOfServiceUri,omitempty"`
	UserPermissions           []string                            `json:"userPermissions,omitempty"`
	VendorName                *string                             `json:"vendorName,omitempty"`
	VendorOAuthClientIds      []string                            `json:"vendorOAuthClientIds,omitempty"`
	VendorWebsiteUri          *string                             `json:"vendorWebsiteUri,omitempty"`
}

type IntegrationTypeEntityListing struct {
	Entities    []*IntegrationType `json:"entities,omitempty"`
	FirstUri    *string            `json:"firstUri,omitempty"`
	LastUri     *string            `json:"lastUri,omitempty"`
	NextUri     *string            `json:"nextUri,omitempty"`
	PageCount   *int               `json:"pageCount,omitempty"`
	PageNumber  *int               `json:"pageNumber,omitempty"`
	PageSize    *int               `json:"pageSize,omitempty"`
	PreviousUri *string            `json:"previousUri,omitempty"`
	SelfUri     *string            `json:"selfUri,omitempty"`
	Total       *int64             `json:"total,omitempty"`
}

type JsonSchemaDocument struct {
	AdditionalProperties map[string]any            `json:"additionalProperties,omitempty"`
	Description          *string                   `json:"description,omitempty"`
	Id                   *string                   `json:"id,omitempty"`
	Properties           map[string]map[string]any `json:"properties,omitempty"`
	Required             []string                  `json:"required,omitempty"`
	Schema               *string                   `json:"$schema,omitempty"`
	Title                *string                   `json:"title,omitempty"`
	Type                 *string                   `json:"type,omitempty"`
}

type LanguageOverride struct {
	Engine   string `json:"engine"`
	Language string `json:"language"`
	Voice    string `json:"voice"`
}

type LexBot struct {
	Description *string `json:"description,omitempty"`
	Id          *string `json:"id,omitempty"`
	Name        *string `json:"name,omitempty"`
	SelfUri     *string `json:"selfUri,omitempty"`
}

type LexBotAlias struct {
	Bot           *LexBot      `json:"bot,omitempty"`
	BotVersion    *string      `json:"botVersion,omitempty"`
	FailureReason *string      `json:"failureReason,omitempty"`
	Id            *string      `json:"id,omitempty"`
	Intents       []*LexIntent `json:"intents,omitempty"`
	Language      *string      `json:"language,omitempty"`
	Name          *string      `json:"name,omitempty"`
	SelfUri       *string      `json:"selfUri,omitempty"`
	Status        string       `json:"status"`
}

type LexBotAliasEntityListing struct {
	Entities    []*LexBotAlias `json:"entities,omitempty"`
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

type LexBotEntityListing struct {
	Entities    []*LexBot `json:"entities,omitempty"`
	FirstUri    *string   `json:"firstUri,omitempty"`
	LastUri     *string   `json:"lastUri,omitempty"`
	NextUri     *string   `json:"nextUri,omitempty"`
	PageCount   *int      `json:"pageCount,omitempty"`
	PageNumber  *int      `json:"pageNumber,omitempty"`
	PageSize    *int      `json:"pageSize,omitempty"`
	PreviousUri *string   `json:"previousUri,omitempty"`
	SelfUri     *string   `json:"selfUri,omitempty"`
	Total       *int64    `json:"total,omitempty"`
}

type LexIntent struct {
	Description *string             `json:"description,omitempty"`
	Name        string              `json:"name"`
	Slots       map[string]*LexSlot `json:"slots"`
	Version     string              `json:"version"`
}

type LexSlot struct {
	Description *string `json:"description,omitempty"`
	Name        string  `json:"name"`
	Priority    *int    `json:"priority,omitempty"`
	Type        string  `json:"type"`
}

type LexV2Bot struct {
	BotId       string  `json:"botId"`
	Description *string `json:"description,omitempty"`
	Id          *string `json:"id,omitempty"`
	Name        *string `json:"name,omitempty"`
	Region      string  `json:"region"`
	SelfUri     *string `json:"selfUri,omitempty"`
}

type LexV2BotAlias struct {
	AliasId    string         `json:"aliasId"`
	Bot        *LexV2Bot      `json:"bot,omitempty"`
	BotVersion *string        `json:"botVersion,omitempty"`
	Id         *string        `json:"id,omitempty"`
	Intents    []*LexV2Intent `json:"intents,omitempty"`
	Language   *string        `json:"language,omitempty"`
	Name       *string        `json:"name,omitempty"`
	Region     string         `json:"region"`
	SelfUri    *string        `json:"selfUri,omitempty"`
	Status     *string        `json:"status,omitempty"`
}

type LexV2BotAliasEntityListing struct {
	Entities    []*LexV2BotAlias `json:"entities,omitempty"`
	FirstUri    *string          `json:"firstUri,omitempty"`
	LastUri     *string          `json:"lastUri,omitempty"`
	NextUri     *string          `json:"nextUri,omitempty"`
	PageCount   *int             `json:"pageCount,omitempty"`
	PageNumber  *int             `json:"pageNumber,omitempty"`
	PageSize    *int             `json:"pageSize,omitempty"`
	PreviousUri *string          `json:"previousUri,omitempty"`
	SelfUri     *string          `json:"selfUri,omitempty"`
	Total       *int64           `json:"total,omitempty"`
}

type LexV2BotEntityListing struct {
	Entities    []*LexV2Bot `json:"entities,omitempty"`
	FirstUri    *string     `json:"firstUri,omitempty"`
	LastUri     *string     `json:"lastUri,omitempty"`
	NextUri     *string     `json:"nextUri,omitempty"`
	PageCount   *int        `json:"pageCount,omitempty"`
	PageNumber  *int        `json:"pageNumber,omitempty"`
	PageSize    *int        `json:"pageSize,omitempty"`
	PreviousUri *string     `json:"previousUri,omitempty"`
	SelfUri     *string     `json:"selfUri,omitempty"`
	Total       *int64      `json:"total,omitempty"`
}

type LexV2Intent struct {
	Description *string               `json:"description,omitempty"`
	IntentId    string                `json:"intentId"`
	IntentName  string                `json:"intentName"`
	Slots       map[string]*LexV2Slot `json:"slots"`
}

type LexV2Slot struct {
	Description *string `json:"description,omitempty"`
	SlotId      string  `json:"slotId"`
	SlotName    string  `json:"slotName"`
	SlotTypeId  string  `json:"slotTypeId"`
	Type        string  `json:"type"`
}

type Limit struct {
	Key       *string `json:"key,omitempty"`
	Namespace *string `json:"namespace,omitempty"`
	Value     *int64  `json:"value,omitempty"`
}

type MessageInfo struct {
	LocalizableMessageCode *string           `json:"localizableMessageCode,omitempty"`
	Message                *string           `json:"message,omitempty"`
	MessageParams          map[string]string `json:"messageParams,omitempty"`
	MessageWithParams      *string           `json:"messageWithParams,omitempty"`
}

type NuanceApplication struct {
	Id   string `json:"id"`
	Name string `json:"name"`
	Tag  string `json:"tag"`
}

type NuanceBot struct {
	Application        *NuanceApplication       `json:"application"`
	Channels           []*NuanceChannel         `json:"channels,omitempty"`
	Credentials        []*NuanceBotCredentials  `json:"credentials,omitempty"`
	Geography          *NuanceGeography         `json:"geography"`
	Id                 string                   `json:"id"`
	IntegrationId      string                   `json:"integrationId"`
	Locales            []string                 `json:"locales,omitempty"`
	Name               string                   `json:"name"`
	NuanceEnvironment  *NuanceEnvironment       `json:"nuanceEnvironment"`
	NuanceOrganization *NuanceOrganization      `json:"nuanceOrganization"`
	SelfUri            *string                  `json:"selfUri,omitempty"`
	TransferNodes      []*NuanceBotTransferNode `json:"transferNodes,omitempty"`
	Variables          []*NuanceBotVariable     `json:"variables,omitempty"`
}

type NuanceBotCredentials struct {
	AppId                string  `json:"appId"`
	ClientId             string  `json:"clientId"`
	ClientSecret         *string `json:"clientSecret,omitempty"`
	ClientSecretProvided *bool   `json:"clientSecretProvided,omitempty"`
}

type NuanceBotEntityListing struct {
	Entities    []*NuanceBot `json:"entities,omitempty"`
	FirstUri    *string      `json:"firstUri,omitempty"`
	LastUri     *string      `json:"lastUri,omitempty"`
	NextUri     *string      `json:"nextUri,omitempty"`
	PageCount   *int         `json:"pageCount,omitempty"`
	PageNumber  *int         `json:"pageNumber,omitempty"`
	PageSize    *int         `json:"pageSize,omitempty"`
	PreviousUri *string      `json:"previousUri,omitempty"`
	SelfUri     *string      `json:"selfUri,omitempty"`
	Total       *int64       `json:"total,omitempty"`
}

type NuanceBotLaunchSettings struct {
	BotExecutionConfigurations []*BotExecutionConfiguration `json:"botExecutionConfigurations"`
}

type NuanceBotTransferNode struct {
	Description      *string              `json:"description,omitempty"`
	Id               string               `json:"id"`
	Name             string               `json:"name"`
	RequestVariables []*NuanceBotVariable `json:"requestVariables,omitempty"`
	Type             string               `json:"type"`
}

type NuanceBotVariable struct {
	ComplexGenericVariableInfo *ComplexVariableInfo `json:"complexGenericVariableInfo,omitempty"`
	Description                *string              `json:"description,omitempty"`
	Id                         string               `json:"id"`
	Name                       string               `json:"name"`
	Reserved                   *bool                `json:"reserved,omitempty"`
	SimpleVariableInfo         *string              `json:"simpleVariableInfo,omitempty"`
}

type NuanceChannel struct {
	Color *string  `json:"color,omitempty"`
	Id    string   `json:"id"`
	Modes []string `json:"modes,omitempty"`
	Name  string   `json:"name"`
}

type NuanceEnvironment struct {
	EnvironmentDesignation string  `json:"environmentDesignation"`
	ExecutionHost          *string `json:"executionHost,omitempty"`
	Id                     string  `json:"id"`
	Name                   string  `json:"name"`
}

type NuanceGeography struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type NuanceOrganization struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type PostActionInput struct {
	Category      string               `json:"category"`
	Config        *ActionConfig        `json:"config"`
	Contract      *ActionContractInput `json:"contract"`
	IntegrationId string               `json:"integrationId"`
	Name          string               `json:"name"`
	Secure        *bool                `json:"secure,omitempty"`
}

type PostInputContract struct {
	InputSchema *JsonSchemaDocument `json:"inputSchema"`
}

type PostOutputContract struct {
	SuccessSchema *JsonSchemaDocument `json:"successSchema"`
}

type PublishDraftInput struct {
	Version int `json:"version"`
}

type RequestConfig struct {
	Headers            map[string]string `json:"headers,omitempty"`
	RequestTemplate    *string           `json:"requestTemplate,omitempty"`
	RequestTemplateUri *string           `json:"requestTemplateUri,omitempty"`
	RequestType        *string           `json:"requestType,omitempty"`
	RequestUrlTemplate *string           `json:"requestUrlTemplate,omitempty"`
}

type ResponseConfig struct {
	SuccessTemplate        *string           `json:"successTemplate,omitempty"`
	SuccessTemplateUri     *string           `json:"successTemplateUri,omitempty"`
	TranslationMap         map[string]string `json:"translationMap,omitempty"`
	TranslationMapDefaults map[string]string `json:"translationMapDefaults,omitempty"`
}

type SttEngineEntity struct {
	GrammarBased *bool                 `json:"grammarBased,omitempty"`
	Id           *string               `json:"id,omitempty"`
	Name         *string               `json:"name,omitempty"`
	ReplacedBy   *AddressableEntityRef `json:"replacedBy,omitempty"`
	SelfUri      *string               `json:"selfUri,omitempty"`
}

type SttEngineEntityListing struct {
	Entities    []*SttEngineEntity `json:"entities,omitempty"`
	FirstUri    *string            `json:"firstUri,omitempty"`
	LastUri     *string            `json:"lastUri,omitempty"`
	NextUri     *string            `json:"nextUri,omitempty"`
	PageCount   *int               `json:"pageCount,omitempty"`
	PageNumber  *int               `json:"pageNumber,omitempty"`
	PageSize    *int               `json:"pageSize,omitempty"`
	PreviousUri *string            `json:"previousUri,omitempty"`
	SelfUri     *string            `json:"selfUri,omitempty"`
	Total       *int64             `json:"total,omitempty"`
}

type TestExecutionOperationResult struct {
	DurationMs *int64         `json:"durationMs,omitempty"`
	Error      *ErrorBody     `json:"error,omitempty"`
	Name       *string        `json:"name,omitempty"`
	Result     map[string]any `json:"result,omitempty"`
	Step       *int           `json:"step,omitempty"`
	Success    *bool          `json:"success,omitempty"`
}

type TestExecutionResult struct {
	DurationMs  *int64                          `json:"durationMs,omitempty"`
	Error       *ErrorBody                      `json:"error,omitempty"`
	FinalResult map[string]any                  `json:"finalResult,omitempty"`
	Operations  []*TestExecutionOperationResult `json:"operations,omitempty"`
	Success     *bool                           `json:"success,omitempty"`
}

type TrustedCertificateInfo struct {
	Description  *string `json:"description,omitempty"`
	SerialNumber *string `json:"serialNumber,omitempty"`
	Signature    *string `json:"signature,omitempty"`
}

type TrustedCertificates struct {
	Entities []*TrustedCertificateInfo `json:"entities,omitempty"`
	Total    *int                      `json:"total,omitempty"`
}

type TtsEngineEntity struct {
	Id            *string           `json:"id,omitempty"`
	IsDefault     *bool             `json:"isDefault,omitempty"`
	IsSecure      *bool             `json:"isSecure,omitempty"`
	Languages     []string          `json:"languages"`
	Name          *string           `json:"name,omitempty"`
	OutputFormats []string          `json:"outputFormats"`
	SelfUri       *string           `json:"selfUri,omitempty"`
	Voices        []*TtsVoiceEntity `json:"voices,omitempty"`
}

type TtsEngineEntityListing struct {
	Entities    []*TtsEngineEntity `json:"entities,omitempty"`
	FirstUri    *string            `json:"firstUri,omitempty"`
	LastUri     *string            `json:"lastUri,omitempty"`
	NextUri     *string            `json:"nextUri,omitempty"`
	PageCount   *int               `json:"pageCount,omitempty"`
	PageNumber  *int               `json:"pageNumber,omitempty"`
	PageSize    *int               `json:"pageSize,omitempty"`
	PreviousUri *string            `json:"previousUri,omitempty"`
	SelfUri     *string            `json:"selfUri,omitempty"`
	Total       *int64             `json:"total,omitempty"`
}

type TtsSettings struct {
	DefaultEngine     string              `json:"defaultEngine"`
	LanguageOverrides []*LanguageOverride `json:"languageOverrides"`
}

type TtsVoiceEntity struct {
	DisplayName     *string          `json:"displayName,omitempty"`
	Engine          *TtsEngineEntity `json:"engine"`
	Gender          string           `json:"gender"`
	Id              *string          `json:"id,omitempty"`
	IsDefault       *bool            `json:"isDefault,omitempty"`
	Language        string           `json:"language"`
	Name            *string          `json:"name,omitempty"`
	Provider        *string          `json:"provider,omitempty"`
	SelfUri         *string          `json:"selfUri,omitempty"`
	SupportedModels []string         `json:"supportedModels,omitempty"`
	VoiceType       *string          `json:"voiceType,omitempty"`
}

type TtsVoiceEntityListing struct {
	Entities    []*TtsVoiceEntity `json:"entities,omitempty"`
	FirstUri    *string           `json:"firstUri,omitempty"`
	LastUri     *string           `json:"lastUri,omitempty"`
	NextUri     *string           `json:"nextUri,omitempty"`
	PageCount   *int              `json:"pageCount,omitempty"`
	PageNumber  *int              `json:"pageNumber,omitempty"`
	PageSize    *int              `json:"pageSize,omitempty"`
	PreviousUri *string           `json:"previousUri,omitempty"`
	SelfUri     *string           `json:"selfUri,omitempty"`
	Total       *int64            `json:"total,omitempty"`
}

type UCI10n struct {
	Name *string `json:"name,omitempty"`
}

type UCIcon struct {
	Vector string `json:"vector"`
}

type UCThirdPartyPresence struct {
	DateModified *string `json:"dateModified,omitempty"`
	Email        string  `json:"email"`
	Message      *string `json:"message,omitempty"`
	Presence     string  `json:"presence"`
}

type UnifiedCommunicationsIntegration struct {
	BadgeIcons                map[string]*UCIcon    `json:"badgeIcons"`
	I10n                      map[string]*UCI10n    `json:"i10n"`
	Icon                      *UCIcon               `json:"icon"`
	Id                        *string               `json:"id,omitempty"`
	IncludeBadge              *bool                 `json:"includeBadge,omitempty"`
	IntegrationPresenceSource string                `json:"integrationPresenceSource"`
	Name                      *string               `json:"name,omitempty"`
	OauthScopes               []string              `json:"oauthScopes,omitempty"`
	PbxPermission             string                `json:"pbxPermission"`
	PollIntervalSec           *int                  `json:"pollIntervalSec,omitempty"`
	PolledPresence            bool                  `json:"polledPresence"`
	SelfUri                   *string               `json:"selfUri,omitempty"`
	UcIntegrationKey          *AddressableEntityRef `json:"ucIntegrationKey"`
	UserPermissions           []string              `json:"userPermissions"`
}

type UnifiedCommunicationsIntegrationListing struct {
	Entities    []*UnifiedCommunicationsIntegration `json:"entities,omitempty"`
	FirstUri    *string                             `json:"firstUri,omitempty"`
	LastUri     *string                             `json:"lastUri,omitempty"`
	NextUri     *string                             `json:"nextUri,omitempty"`
	PageCount   *int                                `json:"pageCount,omitempty"`
	PageNumber  *int                                `json:"pageNumber,omitempty"`
	PageSize    *int                                `json:"pageSize,omitempty"`
	PreviousUri *string                             `json:"previousUri,omitempty"`
	SelfUri     *string                             `json:"selfUri,omitempty"`
	Total       *int64                              `json:"total,omitempty"`
}

type UpdateActionInput struct {
	Category *string       `json:"category,omitempty"`
	Config   *ActionConfig `json:"config,omitempty"`
	Name     *string       `json:"name,omitempty"`
	Version  int           `json:"version"`
}

type UpdateDraftInput struct {
	Category *string              `json:"category,omitempty"`
	Config   *ActionConfig        `json:"config,omitempty"`
	Contract *ActionContractInput `json:"contract,omitempty"`
	Name     *string              `json:"name,omitempty"`
	Secure   *bool                `json:"secure,omitempty"`
	Version  int                  `json:"version"`
}

type UserApp struct {
	Config          *UserAppConfigurationInfo `json:"config,omitempty"`
	Id              *string                   `json:"id,omitempty"`
	IntegrationType *IntegrationType          `json:"integrationType,omitempty"`
	Name            *string                   `json:"name,omitempty"`
	SelfUri         *string                   `json:"selfUri,omitempty"`
}

type UserAppConfigurationInfo struct {
	Current   *IntegrationConfiguration `json:"current,omitempty"`
	Effective *EffectiveConfiguration   `json:"effective,omitempty"`
}

type UserAppEntityListing struct {
	Entities    []*UserApp `json:"entities,omitempty"`
	FirstUri    *string    `json:"firstUri,omitempty"`
	LastUri     *string    `json:"lastUri,omitempty"`
	NextUri     *string    `json:"nextUri,omitempty"`
	PageCount   *int       `json:"pageCount,omitempty"`
	PageNumber  *int       `json:"pageNumber,omitempty"`
	PageSize    *int       `json:"pageSize,omitempty"`
	PreviousUri *string    `json:"previousUri,omitempty"`
	SelfUri     *string    `json:"selfUri,omitempty"`
	Total       *int64     `json:"total,omitempty"`
}

type WebhookInvocationResponse struct {
	InvocationId string `json:"invocationId"`
}
