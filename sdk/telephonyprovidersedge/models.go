package telephonyprovidersedge

type AddressableEntityRef struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type AlertablePresences struct {
	AlertablePresences []string `json:"alertablePresences"`
}

type CertificateAuthorityEntityListing struct {
	Entities    []*DomainCertificateAuthority `json:"entities,omitempty"`
	FirstUri    *string                       `json:"firstUri,omitempty"`
	LastUri     *string                       `json:"lastUri,omitempty"`
	NextUri     *string                       `json:"nextUri,omitempty"`
	PageCount   *int                          `json:"pageCount,omitempty"`
	PageNumber  *int                          `json:"pageNumber,omitempty"`
	PageSize    *int                          `json:"pageSize,omitempty"`
	PreviousUri *string                       `json:"previousUri,omitempty"`
	SelfUri     *string                       `json:"selfUri,omitempty"`
	Total       *int64                        `json:"total,omitempty"`
}

type CertificateDetails struct {
	ExpirationDate *string `json:"expirationDate,omitempty"`
	Expired        *bool   `json:"expired,omitempty"`
	IssueDate      *string `json:"issueDate,omitempty"`
	Issuer         *string `json:"issuer,omitempty"`
	SignatureValid *bool   `json:"signatureValid,omitempty"`
	Subject        *string `json:"subject,omitempty"`
	Valid          *bool   `json:"valid,omitempty"`
}

type ConnectedEdge struct {
	EdgeConnectionList []*EdgeConnectionInfo `json:"edgeConnectionList,omitempty"`
	Id                 *string               `json:"id,omitempty"`
	InterfaceIpAddress *string               `json:"interfaceIpAddress,omitempty"`
	InterfaceName      *string               `json:"interfaceName,omitempty"`
	Name               *string               `json:"name,omitempty"`
	SelfUri            *string               `json:"selfUri,omitempty"`
}

type Contact struct {
	Address     *string `json:"address,omitempty"`
	CountryCode *string `json:"countryCode,omitempty"`
	Display     *string `json:"display,omitempty"`
	Extension   *string `json:"extension,omitempty"`
	Integration *string `json:"integration,omitempty"`
	MediaType   *string `json:"mediaType,omitempty"`
	Type        *string `json:"type,omitempty"`
}

type DID struct {
	CreatedBy     *string          `json:"createdBy,omitempty"`
	CreatedByApp  *string          `json:"createdByApp,omitempty"`
	DateCreated   *string          `json:"dateCreated,omitempty"`
	DateModified  *string          `json:"dateModified,omitempty"`
	Description   *string          `json:"description,omitempty"`
	DidPool       *DomainEntityRef `json:"didPool,omitempty"`
	Division      *Division        `json:"division,omitempty"`
	Id            *string          `json:"id,omitempty"`
	ModifiedBy    *string          `json:"modifiedBy,omitempty"`
	ModifiedByApp *string          `json:"modifiedByApp,omitempty"`
	Name          string           `json:"name"`
	Owner         *DomainEntityRef `json:"owner,omitempty"`
	OwnerType     *string          `json:"ownerType,omitempty"`
	PhoneNumber   *string          `json:"phoneNumber,omitempty"`
	SelfUri       *string          `json:"selfUri,omitempty"`
	State         *string          `json:"state,omitempty"`
	Version       *int             `json:"version,omitempty"`
}

type DIDEntityListing struct {
	Entities              []*DID  `json:"entities,omitempty"`
	FirstUri              *string `json:"firstUri,omitempty"`
	LastUri               *string `json:"lastUri,omitempty"`
	NextUri               *string `json:"nextUri,omitempty"`
	PageCount             *int    `json:"pageCount,omitempty"`
	PageNumber            *int    `json:"pageNumber,omitempty"`
	PageSize              *int    `json:"pageSize,omitempty"`
	PreviousUri           *string `json:"previousUri,omitempty"`
	SelfUri               *string `json:"selfUri,omitempty"`
	Total                 *int64  `json:"total,omitempty"`
	TotalNumberOfEntities *int64  `json:"totalNumberOfEntities,omitempty"`
}

type DIDNumber struct {
	Assigned  *bool                 `json:"assigned,omitempty"`
	DidPool   *AddressableEntityRef `json:"didPool,omitempty"`
	Id        *string               `json:"id,omitempty"`
	Name      *string               `json:"name,omitempty"`
	Number    *string               `json:"number,omitempty"`
	Owner     *DomainEntityRef      `json:"owner,omitempty"`
	OwnerType *string               `json:"ownerType,omitempty"`
	SelfUri   *string               `json:"selfUri,omitempty"`
}

type DIDNumberEntityListing struct {
	Entities    []*DIDNumber `json:"entities,omitempty"`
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

type DIDPool struct {
	Comments         *string   `json:"comments,omitempty"`
	CreatedBy        *string   `json:"createdBy,omitempty"`
	CreatedByApp     *string   `json:"createdByApp,omitempty"`
	DateCreated      *string   `json:"dateCreated,omitempty"`
	DateModified     *string   `json:"dateModified,omitempty"`
	Description      *string   `json:"description,omitempty"`
	Division         *Division `json:"division,omitempty"`
	EndPhoneNumber   string    `json:"endPhoneNumber"`
	Id               *string   `json:"id,omitempty"`
	ModifiedBy       *string   `json:"modifiedBy,omitempty"`
	ModifiedByApp    *string   `json:"modifiedByApp,omitempty"`
	Name             string    `json:"name"`
	Provider         *string   `json:"provider,omitempty"`
	SelfUri          *string   `json:"selfUri,omitempty"`
	StartPhoneNumber string    `json:"startPhoneNumber"`
	State            *string   `json:"state,omitempty"`
	Version          *int      `json:"version,omitempty"`
}

type DIDPoolEntityListing struct {
	Entities              []*DIDPool `json:"entities,omitempty"`
	FirstUri              *string    `json:"firstUri,omitempty"`
	LastUri               *string    `json:"lastUri,omitempty"`
	NextUri               *string    `json:"nextUri,omitempty"`
	PageCount             *int       `json:"pageCount,omitempty"`
	PageNumber            *int       `json:"pageNumber,omitempty"`
	PageSize              *int       `json:"pageSize,omitempty"`
	PreviousUri           *string    `json:"previousUri,omitempty"`
	SelfUri               *string    `json:"selfUri,omitempty"`
	Total                 *int64     `json:"total,omitempty"`
	TotalNumberOfEntities *int64     `json:"totalNumberOfEntities,omitempty"`
}

type DigitLength struct {
	End   *string `json:"end,omitempty"`
	Start *string `json:"start,omitempty"`
}

type DisableSiteConnectionsRequest struct {
	Enabled *bool `json:"enabled,omitempty"`
}

type Division struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type DomainCapabilities struct {
	AutoMetric     *bool `json:"autoMetric,omitempty"`
	Dhcp           *bool `json:"dhcp,omitempty"`
	Enabled        *bool `json:"enabled,omitempty"`
	Metric         *int  `json:"metric,omitempty"`
	PingEnabled    *bool `json:"pingEnabled,omitempty"`
	SupportsMetric *bool `json:"supportsMetric,omitempty"`
}

type DomainCertificateAuthority struct {
	Certificate        string                `json:"certificate"`
	CertificateDetails []*CertificateDetails `json:"certificateDetails,omitempty"`
	CreatedBy          *string               `json:"createdBy,omitempty"`
	CreatedByApp       *string               `json:"createdByApp,omitempty"`
	DateCreated        *string               `json:"dateCreated,omitempty"`
	DateModified       *string               `json:"dateModified,omitempty"`
	Description        *string               `json:"description,omitempty"`
	Division           *Division             `json:"division,omitempty"`
	Id                 *string               `json:"id,omitempty"`
	ModifiedBy         *string               `json:"modifiedBy,omitempty"`
	ModifiedByApp      *string               `json:"modifiedByApp,omitempty"`
	Name               string                `json:"name"`
	SelfUri            *string               `json:"selfUri,omitempty"`
	Services           []string              `json:"services"`
	State              *string               `json:"state,omitempty"`
	Type               string                `json:"type"`
	Version            *int                  `json:"version,omitempty"`
}

type DomainEdgeSoftwareUpdateDto struct {
	CallDrainingWaitTimeSeconds *int64                        `json:"callDrainingWaitTimeSeconds,omitempty"`
	Current                     *bool                         `json:"current,omitempty"`
	DownloadStartTime           *string                       `json:"downloadStartTime,omitempty"`
	EdgeUri                     *string                       `json:"edgeUri,omitempty"`
	ExecuteOnIdle               *bool                         `json:"executeOnIdle,omitempty"`
	ExecuteStartTime            *string                       `json:"executeStartTime,omitempty"`
	ExecuteStopTime             *string                       `json:"executeStopTime,omitempty"`
	MaxDownloadRate             *int                          `json:"maxDownloadRate,omitempty"`
	Status                      *string                       `json:"status,omitempty"`
	Version                     *DomainEdgeSoftwareVersionDto `json:"version"`
}

type DomainEdgeSoftwareVersionDto struct {
	Current       *bool   `json:"current,omitempty"`
	EdgeUri       *string `json:"edgeUri,omitempty"`
	EdgeVersion   *string `json:"edgeVersion,omitempty"`
	Id            *string `json:"id,omitempty"`
	LatestRelease *bool   `json:"latestRelease,omitempty"`
	Name          *string `json:"name,omitempty"`
	PublishDate   *string `json:"publishDate,omitempty"`
	SelfUri       *string `json:"selfUri,omitempty"`
}

type DomainEdgeSoftwareVersionDtoEntityListing struct {
	Entities    []*DomainEdgeSoftwareVersionDto `json:"entities,omitempty"`
	FirstUri    *string                         `json:"firstUri,omitempty"`
	LastUri     *string                         `json:"lastUri,omitempty"`
	NextUri     *string                         `json:"nextUri,omitempty"`
	PageCount   *int                            `json:"pageCount,omitempty"`
	PageNumber  *int                            `json:"pageNumber,omitempty"`
	PageSize    *int                            `json:"pageSize,omitempty"`
	PreviousUri *string                         `json:"previousUri,omitempty"`
	SelfUri     *string                         `json:"selfUri,omitempty"`
	Total       *int64                          `json:"total,omitempty"`
}

type DomainEntityRef struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type DomainLogicalInterface struct {
	Addresses                         []*DomainNetworkAddress         `json:"addresses,omitempty"`
	CommandResponses                  []*DomainNetworkCommandResponse `json:"commandResponses,omitempty"`
	CreatedBy                         *string                         `json:"createdBy,omitempty"`
	CreatedByApp                      *string                         `json:"createdByApp,omitempty"`
	CurrentState                      *string                         `json:"currentState,omitempty"`
	DateCreated                       *string                         `json:"dateCreated,omitempty"`
	DateModified                      *string                         `json:"dateModified,omitempty"`
	Description                       *string                         `json:"description,omitempty"`
	Division                          *Division                       `json:"division,omitempty"`
	EdgeAssignedId                    *string                         `json:"edgeAssignedId,omitempty"`
	EdgeUri                           *string                         `json:"edgeUri,omitempty"`
	EndDate                           *string                         `json:"endDate,omitempty"`
	ExternalTrunkBaseAssignments      []*TrunkBaseAssignment          `json:"externalTrunkBaseAssignments,omitempty"`
	FriendlyName                      string                          `json:"friendlyName"`
	HardwareAddress                   string                          `json:"hardwareAddress"`
	Id                                *string                         `json:"id,omitempty"`
	IfStatus                          *string                         `json:"ifStatus,omitempty"`
	InheritPhoneTrunkBasesIPv4        *bool                           `json:"inheritPhoneTrunkBasesIPv4,omitempty"`
	InheritPhoneTrunkBasesIPv6        *bool                           `json:"inheritPhoneTrunkBasesIPv6,omitempty"`
	InterfaceType                     *string                         `json:"interfaceType,omitempty"`
	Ipv4Capabilities                  *DomainCapabilities             `json:"ipv4Capabilities,omitempty"`
	Ipv6Capabilities                  *DomainCapabilities             `json:"ipv6Capabilities,omitempty"`
	LastModifiedCorrelationId         *string                         `json:"lastModifiedCorrelationId,omitempty"`
	LastModifiedUserId                *string                         `json:"lastModifiedUserId,omitempty"`
	ModifiedBy                        *string                         `json:"modifiedBy,omitempty"`
	ModifiedByApp                     *string                         `json:"modifiedByApp,omitempty"`
	Name                              string                          `json:"name"`
	PhoneTrunkBaseAssignments         []*TrunkBaseAssignment          `json:"phoneTrunkBaseAssignments,omitempty"`
	PhysicalAdapterId                 string                          `json:"physicalAdapterId"`
	PublicNatAddressIpV4              *string                         `json:"publicNatAddressIpV4,omitempty"`
	PublicNatAddressIpV6              *string                         `json:"publicNatAddressIpV6,omitempty"`
	Routes                            []*DomainNetworkRoute           `json:"routes,omitempty"`
	SelfUri                           *string                         `json:"selfUri,omitempty"`
	StartDate                         *string                         `json:"startDate,omitempty"`
	State                             *string                         `json:"state,omitempty"`
	TraceEnabled                      *bool                           `json:"traceEnabled,omitempty"`
	UseForCloudProxyEdgeCommunication *bool                           `json:"useForCloudProxyEdgeCommunication,omitempty"`
	UseForIndirectEdgeCommunication   *bool                           `json:"useForIndirectEdgeCommunication,omitempty"`
	UseForInternalEdgeCommunication   *bool                           `json:"useForInternalEdgeCommunication,omitempty"`
	UseForWanInterface                *bool                           `json:"useForWanInterface,omitempty"`
	Version                           *int                            `json:"version,omitempty"`
	VlanTagId                         *int                            `json:"vlanTagId,omitempty"`
}

type DomainNetworkAddress struct {
	Address    *string `json:"address,omitempty"`
	Family     *int    `json:"family,omitempty"`
	Persistent *bool   `json:"persistent,omitempty"`
	Type       *string `json:"type,omitempty"`
}

type DomainNetworkCommandResponse struct {
	Acknowledged  *bool         `json:"acknowledged,omitempty"`
	CommandName   *string       `json:"commandName,omitempty"`
	CorrelationId *string       `json:"correlationId,omitempty"`
	ErrorInfo     *ErrorDetails `json:"errorInfo,omitempty"`
}

type DomainNetworkRoute struct {
	Family     *int    `json:"family,omitempty"`
	Metric     *int    `json:"metric,omitempty"`
	Nexthop    *string `json:"nexthop,omitempty"`
	Persistent *bool   `json:"persistent,omitempty"`
	Prefix     *string `json:"prefix,omitempty"`
}

type DomainPhysicalCapabilities struct {
	Team *bool `json:"team,omitempty"`
	Vlan *bool `json:"vlan,omitempty"`
}

type DomainPhysicalInterface struct {
	CreatedBy            *string                     `json:"createdBy,omitempty"`
	CreatedByApp         *string                     `json:"createdByApp,omitempty"`
	DateCreated          *string                     `json:"dateCreated,omitempty"`
	DateModified         *string                     `json:"dateModified,omitempty"`
	Description          *string                     `json:"description,omitempty"`
	Division             *Division                   `json:"division,omitempty"`
	EdgeUri              *string                     `json:"edgeUri,omitempty"`
	FriendlyName         *string                     `json:"friendlyName,omitempty"`
	HardwareAddress      *string                     `json:"hardwareAddress,omitempty"`
	Id                   *string                     `json:"id,omitempty"`
	ModifiedBy           *string                     `json:"modifiedBy,omitempty"`
	ModifiedByApp        *string                     `json:"modifiedByApp,omitempty"`
	Name                 string                      `json:"name"`
	PhysicalCapabilities *DomainPhysicalCapabilities `json:"physicalCapabilities,omitempty"`
	PortLabel            *string                     `json:"portLabel,omitempty"`
	SelfUri              *string                     `json:"selfUri,omitempty"`
	State                *string                     `json:"state,omitempty"`
	Version              *int                        `json:"version,omitempty"`
}

type Edge struct {
	ApiVersion                   *string                      `json:"apiVersion,omitempty"`
	CallDrainingState            *string                      `json:"callDrainingState,omitempty"`
	CertType                     *string                      `json:"certType,omitempty"`
	ConversationCount            *int                         `json:"conversationCount,omitempty"`
	CreatedBy                    *string                      `json:"createdBy,omitempty"`
	CreatedByApp                 *string                      `json:"createdByApp,omitempty"`
	CurrentVersion               *string                      `json:"currentVersion,omitempty"`
	DateCreated                  *string                      `json:"dateCreated,omitempty"`
	DateModified                 *string                      `json:"dateModified,omitempty"`
	Description                  *string                      `json:"description,omitempty"`
	Division                     *Division                    `json:"division,omitempty"`
	EdgeDeploymentType           *string                      `json:"edgeDeploymentType,omitempty"`
	EdgeGroup                    *EdgeGroup                   `json:"edgeGroup,omitempty"`
	Fingerprint                  *string                      `json:"fingerprint,omitempty"`
	FingerprintHint              *string                      `json:"fingerprintHint,omitempty"`
	FullSoftwareVersion          *string                      `json:"fullSoftwareVersion,omitempty"`
	Id                           *string                      `json:"id,omitempty"`
	Interfaces                   []*EdgeInterface             `json:"interfaces,omitempty"`
	Make                         *string                      `json:"make,omitempty"`
	Managed                      *bool                        `json:"managed,omitempty"`
	Model                        *string                      `json:"model,omitempty"`
	ModifiedBy                   *string                      `json:"modifiedBy,omitempty"`
	ModifiedByApp                *string                      `json:"modifiedByApp,omitempty"`
	Name                         string                       `json:"name"`
	OfflineConfigCalled          *bool                        `json:"offlineConfigCalled,omitempty"`
	OnlineStatus                 *string                      `json:"onlineStatus,omitempty"`
	OsName                       *string                      `json:"osName,omitempty"`
	PairingId                    *string                      `json:"pairingId,omitempty"`
	Patch                        *string                      `json:"patch,omitempty"`
	PhysicalEdge                 *bool                        `json:"physicalEdge,omitempty"`
	Proxy                        *string                      `json:"proxy,omitempty"`
	SelfUri                      *string                      `json:"selfUri,omitempty"`
	SerialNumber                 *string                      `json:"serialNumber,omitempty"`
	Site                         *Site                        `json:"site,omitempty"`
	SoftwareStatus               *DomainEdgeSoftwareUpdateDto `json:"softwareStatus,omitempty"`
	SoftwareVersion              *string                      `json:"softwareVersion,omitempty"`
	SoftwareVersionConfiguration *string                      `json:"softwareVersionConfiguration,omitempty"`
	SoftwareVersionPlatform      *string                      `json:"softwareVersionPlatform,omitempty"`
	SoftwareVersionTimestamp     *string                      `json:"softwareVersionTimestamp,omitempty"`
	StagedVersion                *string                      `json:"stagedVersion,omitempty"`
	State                        *string                      `json:"state,omitempty"`
	StatusCode                   *string                      `json:"statusCode,omitempty"`
	Version                      *int                         `json:"version,omitempty"`
}

type EdgeAutoUpdateConfig struct {
	End      string `json:"end"`
	Rrule    string `json:"rrule"`
	Start    string `json:"start"`
	TimeZone string `json:"timeZone"`
}

type EdgeConnectionInfo struct {
	ConnectionErrors   []string              `json:"connectionErrors,omitempty"`
	Id                 *string               `json:"id,omitempty"`
	InterfaceIpAddress *string               `json:"interfaceIpAddress,omitempty"`
	InterfaceName      *string               `json:"interfaceName,omitempty"`
	Name               *string               `json:"name,omitempty"`
	SelfUri            *string               `json:"selfUri,omitempty"`
	Site               *AddressableEntityRef `json:"site,omitempty"`
}

type EdgeEntityListing struct {
	Entities              []*Edge `json:"entities,omitempty"`
	FirstUri              *string `json:"firstUri,omitempty"`
	LastUri               *string `json:"lastUri,omitempty"`
	NextUri               *string `json:"nextUri,omitempty"`
	PageCount             *int    `json:"pageCount,omitempty"`
	PageNumber            *int    `json:"pageNumber,omitempty"`
	PageSize              *int    `json:"pageSize,omitempty"`
	PreviousUri           *string `json:"previousUri,omitempty"`
	SelfUri               *string `json:"selfUri,omitempty"`
	Total                 *int64  `json:"total,omitempty"`
	TotalNumberOfEntities *int64  `json:"totalNumberOfEntities,omitempty"`
}

type EdgeGroup struct {
	CreatedBy               *string              `json:"createdBy,omitempty"`
	CreatedByApp            *string              `json:"createdByApp,omitempty"`
	DateCreated             *string              `json:"dateCreated,omitempty"`
	DateModified            *string              `json:"dateModified,omitempty"`
	Description             *string              `json:"description,omitempty"`
	Division                *Division            `json:"division,omitempty"`
	EdgeTrunkBaseAssignment *TrunkBaseAssignment `json:"edgeTrunkBaseAssignment"`
	Hybrid                  *bool                `json:"hybrid,omitempty"`
	Id                      *string              `json:"id,omitempty"`
	Managed                 *bool                `json:"managed,omitempty"`
	ModifiedBy              *string              `json:"modifiedBy,omitempty"`
	ModifiedByApp           *string              `json:"modifiedByApp,omitempty"`
	Name                    string               `json:"name"`
	PhoneTrunkBases         []*TrunkBase         `json:"phoneTrunkBases"`
	SelfUri                 *string              `json:"selfUri,omitempty"`
	State                   *string              `json:"state,omitempty"`
	Version                 *int                 `json:"version,omitempty"`
}

type EdgeGroupEntityListing struct {
	Entities              []*EdgeGroup `json:"entities,omitempty"`
	FirstUri              *string      `json:"firstUri,omitempty"`
	LastUri               *string      `json:"lastUri,omitempty"`
	NextUri               *string      `json:"nextUri,omitempty"`
	PageCount             *int         `json:"pageCount,omitempty"`
	PageNumber            *int         `json:"pageNumber,omitempty"`
	PageSize              *int         `json:"pageSize,omitempty"`
	PreviousUri           *string      `json:"previousUri,omitempty"`
	SelfUri               *string      `json:"selfUri,omitempty"`
	Total                 *int64       `json:"total,omitempty"`
	TotalNumberOfEntities *int64       `json:"totalNumberOfEntities,omitempty"`
}

type EdgeInterface struct {
	AddressFamilyId *string            `json:"addressFamilyId,omitempty"`
	Endpoints       []*DomainEntityRef `json:"endpoints,omitempty"`
	IfName          *string            `json:"ifName,omitempty"`
	IpAddress       *string            `json:"ipAddress,omitempty"`
	LineTypes       []string           `json:"lineTypes,omitempty"`
	MacAddress      *string            `json:"macAddress,omitempty"`
	Name            *string            `json:"name,omitempty"`
	Type            *string            `json:"type,omitempty"`
}

type EdgeLogsJob struct {
	CreatedBy     *string            `json:"createdBy,omitempty"`
	CreatedByApp  *string            `json:"createdByApp,omitempty"`
	DateCreated   *string            `json:"dateCreated,omitempty"`
	DateModified  *string            `json:"dateModified,omitempty"`
	Description   *string            `json:"description,omitempty"`
	Division      *Division          `json:"division,omitempty"`
	Files         []*EdgeLogsJobFile `json:"files,omitempty"`
	Id            *string            `json:"id,omitempty"`
	ModifiedBy    *string            `json:"modifiedBy,omitempty"`
	ModifiedByApp *string            `json:"modifiedByApp,omitempty"`
	Name          string             `json:"name"`
	SelfUri       *string            `json:"selfUri,omitempty"`
	State         *string            `json:"state,omitempty"`
	Version       *int               `json:"version,omitempty"`
}

type EdgeLogsJobFile struct {
	CreatedBy     *string   `json:"createdBy,omitempty"`
	CreatedByApp  *string   `json:"createdByApp,omitempty"`
	DateCreated   *string   `json:"dateCreated,omitempty"`
	DateModified  *string   `json:"dateModified,omitempty"`
	Description   *string   `json:"description,omitempty"`
	Division      *Division `json:"division,omitempty"`
	DownloadId    *string   `json:"downloadId,omitempty"`
	EdgePath      *string   `json:"edgePath,omitempty"`
	Id            *string   `json:"id,omitempty"`
	ModifiedBy    *string   `json:"modifiedBy,omitempty"`
	ModifiedByApp *string   `json:"modifiedByApp,omitempty"`
	Name          string    `json:"name"`
	SelfUri       *string   `json:"selfUri,omitempty"`
	SizeBytes     *float64  `json:"sizeBytes,omitempty"`
	State         *string   `json:"state,omitempty"`
	TimeCreated   *string   `json:"timeCreated,omitempty"`
	TimeModified  *string   `json:"timeModified,omitempty"`
	UploadStatus  *string   `json:"uploadStatus,omitempty"`
	Version       *int      `json:"version,omitempty"`
}

type EdgeLogsJobRequest struct {
	Path    *string `json:"path,omitempty"`
	Query   *string `json:"query,omitempty"`
	Recurse *bool   `json:"recurse,omitempty"`
}

type EdgeLogsJobResponse struct {
	CreatedBy     *string   `json:"createdBy,omitempty"`
	CreatedByApp  *string   `json:"createdByApp,omitempty"`
	DateCreated   *string   `json:"dateCreated,omitempty"`
	DateModified  *string   `json:"dateModified,omitempty"`
	Description   *string   `json:"description,omitempty"`
	Division      *Division `json:"division,omitempty"`
	Id            *string   `json:"id,omitempty"`
	ModifiedBy    *string   `json:"modifiedBy,omitempty"`
	ModifiedByApp *string   `json:"modifiedByApp,omitempty"`
	Name          string    `json:"name"`
	SelfUri       *string   `json:"selfUri,omitempty"`
	State         *string   `json:"state,omitempty"`
	Version       *int      `json:"version,omitempty"`
}

type EdgeLogsJobUploadRequest struct {
	FileIds []string `json:"fileIds"`
}

type EdgeMetrics struct {
	Disks      []*EdgeMetricsDisk      `json:"disks,omitempty"`
	Edge       *DomainEntityRef        `json:"edge,omitempty"`
	EventTime  *string                 `json:"eventTime,omitempty"`
	Memory     []*EdgeMetricsMemory    `json:"memory,omitempty"`
	Networks   []*EdgeMetricsNetwork   `json:"networks,omitempty"`
	Processors []*EdgeMetricsProcessor `json:"processors,omitempty"`
	Subsystems []*EdgeMetricsSubsystem `json:"subsystems,omitempty"`
	UpTimeMsec *int64                  `json:"upTimeMsec,omitempty"`
}

type EdgeMetricsDisk struct {
	AvailableBytes *float64 `json:"availableBytes,omitempty"`
	PartitionName  *string  `json:"partitionName,omitempty"`
	TotalBytes     *float64 `json:"totalBytes,omitempty"`
}

type EdgeMetricsMemory struct {
	AvailableBytes *float64 `json:"availableBytes,omitempty"`
	TotalBytes     *float64 `json:"totalBytes,omitempty"`
	Type           *string  `json:"type,omitempty"`
}

type EdgeMetricsNetwork struct {
	BandwidthBitsPerSec *float64 `json:"bandwidthBitsPerSec,omitempty"`
	Ifname              *string  `json:"ifname,omitempty"`
	ReceivedBytesPerSec *int     `json:"receivedBytesPerSec,omitempty"`
	SentBytesPerSec     *int     `json:"sentBytesPerSec,omitempty"`
	UtilizationPct      *float64 `json:"utilizationPct,omitempty"`
}

type EdgeMetricsProcessor struct {
	ActiveTimePct     *float64 `json:"activeTimePct,omitempty"`
	CpuId             *string  `json:"cpuId,omitempty"`
	IdleTimePct       *float64 `json:"idleTimePct,omitempty"`
	PrivilegedTimePct *float64 `json:"privilegedTimePct,omitempty"`
	UserTimePct       *float64 `json:"userTimePct,omitempty"`
}

type EdgeMetricsSubsystem struct {
	DelayMs        *int                  `json:"delayMs,omitempty"`
	MediaSubsystem *EdgeMetricsSubsystem `json:"mediaSubsystem,omitempty"`
	ProcessName    *string               `json:"processName,omitempty"`
}

type EdgeNetworkDiagnostic struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type EdgeNetworkDiagnosticRequest struct {
	Host string `json:"host"`
}

type EdgeNetworkDiagnosticResponse struct {
	CommandCorrelationId *string `json:"commandCorrelationId,omitempty"`
	Diagnostics          *string `json:"diagnostics,omitempty"`
}

type EdgeOfflineConfiguration struct {
	CertType            *string                          `json:"certType,omitempty"`
	Network             *EdgeOfflineConfigurationNetwork `json:"network"`
	PairingId           string                           `json:"pairingId"`
	Proxy               *string                          `json:"proxy,omitempty"`
	Site                *DomainEntityRef                 `json:"site,omitempty"`
	UseVerificationCode *bool                            `json:"useVerificationCode,omitempty"`
}

type EdgeOfflineConfigurationInterface struct {
	Addresses        []*DomainNetworkAddress `json:"addresses,omitempty"`
	Ipv4Capabilities *DomainCapabilities     `json:"ipv4Capabilities,omitempty"`
	Ipv6Capabilities *DomainCapabilities     `json:"ipv6Capabilities,omitempty"`
	Routes           []*DomainNetworkRoute   `json:"routes,omitempty"`
}

type EdgeOfflineConfigurationNetwork struct {
	Wan *EdgeOfflineConfigurationInterface `json:"wan,omitempty"`
}

type EdgeOfflineConfigurationResponse struct {
	DownloadUrl *string `json:"downloadUrl,omitempty"`
}

type EdgeRebootParameters struct {
	CallDrainingWaitTimeSeconds *int `json:"callDrainingWaitTimeSeconds,omitempty"`
}

type EdgeServiceStateRequest struct {
	CallDrainingWaitTimeSeconds *int `json:"callDrainingWaitTimeSeconds,omitempty"`
	InService                   bool `json:"inService"`
}

type EdgeTrunkBase struct {
	CreatedBy     *string                   `json:"createdBy,omitempty"`
	CreatedByApp  *string                   `json:"createdByApp,omitempty"`
	DateCreated   *string                   `json:"dateCreated,omitempty"`
	DateModified  *string                   `json:"dateModified,omitempty"`
	Description   *string                   `json:"description,omitempty"`
	Division      *Division                 `json:"division,omitempty"`
	Id            *string                   `json:"id,omitempty"`
	InboundSite   *DomainEntityRef          `json:"inboundSite,omitempty"`
	ModifiedBy    *string                   `json:"modifiedBy,omitempty"`
	ModifiedByApp *string                   `json:"modifiedByApp,omitempty"`
	Name          string                    `json:"name"`
	Properties    map[string]map[string]any `json:"properties,omitempty"`
	SelfUri       *string                   `json:"selfUri,omitempty"`
	Site          *DomainEntityRef          `json:"site,omitempty"`
	State         *string                   `json:"state,omitempty"`
	TrunkMetabase *DomainEntityRef          `json:"trunkMetabase"`
	TrunkType     string                    `json:"trunkType"`
	Version       *int                      `json:"version,omitempty"`
}

type EdgeVersionInformation struct {
	SoftwareVersion *string `json:"softwareVersion,omitempty"`
}

type EdgeVersionReport struct {
	NewestVersion *EdgeVersionInformation `json:"newestVersion,omitempty"`
	OldestVersion *EdgeVersionInformation `json:"oldestVersion,omitempty"`
}

type ErrorDetails struct {
	Code              *string           `json:"code,omitempty"`
	ContextId         *string           `json:"contextId,omitempty"`
	Details           *string           `json:"details,omitempty"`
	Message           *string           `json:"message,omitempty"`
	MessageParams     map[string]string `json:"messageParams,omitempty"`
	MessageWithParams *string           `json:"messageWithParams,omitempty"`
	Nested            *ErrorDetails     `json:"nested,omitempty"`
	Status            *int              `json:"status,omitempty"`
}

type ExpiredEdgeListing struct {
	Entities []*DomainEntityRef `json:"entities,omitempty"`
}

type Extension struct {
	CreatedBy     *string          `json:"createdBy,omitempty"`
	CreatedByApp  *string          `json:"createdByApp,omitempty"`
	DateCreated   *string          `json:"dateCreated,omitempty"`
	DateModified  *string          `json:"dateModified,omitempty"`
	Description   *string          `json:"description,omitempty"`
	Division      *Division        `json:"division,omitempty"`
	ExtensionPool *DomainEntityRef `json:"extensionPool,omitempty"`
	Id            *string          `json:"id,omitempty"`
	ModifiedBy    *string          `json:"modifiedBy,omitempty"`
	ModifiedByApp *string          `json:"modifiedByApp,omitempty"`
	Name          string           `json:"name"`
	Number        *string          `json:"number,omitempty"`
	Owner         *DomainEntityRef `json:"owner,omitempty"`
	OwnerType     *string          `json:"ownerType,omitempty"`
	SelfUri       *string          `json:"selfUri,omitempty"`
	State         *string          `json:"state,omitempty"`
	Version       *int             `json:"version,omitempty"`
}

type ExtensionEntityListing struct {
	Entities              []*Extension `json:"entities,omitempty"`
	FirstUri              *string      `json:"firstUri,omitempty"`
	LastUri               *string      `json:"lastUri,omitempty"`
	NextUri               *string      `json:"nextUri,omitempty"`
	PageCount             *int         `json:"pageCount,omitempty"`
	PageNumber            *int         `json:"pageNumber,omitempty"`
	PageSize              *int         `json:"pageSize,omitempty"`
	PreviousUri           *string      `json:"previousUri,omitempty"`
	SelfUri               *string      `json:"selfUri,omitempty"`
	Total                 *int64       `json:"total,omitempty"`
	TotalNumberOfEntities *int64       `json:"totalNumberOfEntities,omitempty"`
}

type ExtensionPool struct {
	CreatedBy     *string           `json:"createdBy,omitempty"`
	CreatedByApp  *string           `json:"createdByApp,omitempty"`
	DateCreated   *string           `json:"dateCreated,omitempty"`
	DateModified  *string           `json:"dateModified,omitempty"`
	Description   *string           `json:"description,omitempty"`
	Division      *WritableDivision `json:"division,omitempty"`
	EndNumber     *string           `json:"endNumber,omitempty"`
	Id            *string           `json:"id,omitempty"`
	ModifiedBy    *string           `json:"modifiedBy,omitempty"`
	ModifiedByApp *string           `json:"modifiedByApp,omitempty"`
	Name          string            `json:"name"`
	SelfUri       *string           `json:"selfUri,omitempty"`
	StartNumber   *string           `json:"startNumber,omitempty"`
	State         *string           `json:"state,omitempty"`
	Version       *int              `json:"version,omitempty"`
}

type ExtensionPoolDivisionView struct {
	Division *Division `json:"division,omitempty"`
	Id       *string   `json:"id,omitempty"`
	Name     string    `json:"name"`
	SelfUri  *string   `json:"selfUri,omitempty"`
}

type ExtensionPoolDivisionViewEntityListing struct {
	Entities              []*ExtensionPoolDivisionView `json:"entities,omitempty"`
	FirstUri              *string                      `json:"firstUri,omitempty"`
	LastUri               *string                      `json:"lastUri,omitempty"`
	NextUri               *string                      `json:"nextUri,omitempty"`
	PageCount             *int                         `json:"pageCount,omitempty"`
	PageNumber            *int                         `json:"pageNumber,omitempty"`
	PageSize              *int                         `json:"pageSize,omitempty"`
	PreviousUri           *string                      `json:"previousUri,omitempty"`
	SelfUri               *string                      `json:"selfUri,omitempty"`
	Total                 *int64                       `json:"total,omitempty"`
	TotalNumberOfEntities *int64                       `json:"totalNumberOfEntities,omitempty"`
}

type ExtensionPoolEntityListing struct {
	Entities              []*ExtensionPool `json:"entities,omitempty"`
	FirstUri              *string          `json:"firstUri,omitempty"`
	LastUri               *string          `json:"lastUri,omitempty"`
	NextUri               *string          `json:"nextUri,omitempty"`
	PageCount             *int             `json:"pageCount,omitempty"`
	PageNumber            *int             `json:"pageNumber,omitempty"`
	PageSize              *int             `json:"pageSize,omitempty"`
	PreviousUri           *string          `json:"previousUri,omitempty"`
	SelfUri               *string          `json:"selfUri,omitempty"`
	Total                 *int64           `json:"total,omitempty"`
	TotalNumberOfEntities *int64           `json:"totalNumberOfEntities,omitempty"`
}

type Line struct {
	CreatedBy        *string                   `json:"createdBy,omitempty"`
	CreatedByApp     *string                   `json:"createdByApp,omitempty"`
	DateCreated      *string                   `json:"dateCreated,omitempty"`
	DateModified     *string                   `json:"dateModified,omitempty"`
	DefaultForUser   *DomainEntityRef          `json:"defaultForUser,omitempty"`
	Description      *string                   `json:"description,omitempty"`
	Division         *Division                 `json:"division,omitempty"`
	EdgeGroup        *DomainEntityRef          `json:"edgeGroup,omitempty"`
	Id               *string                   `json:"id,omitempty"`
	LineBaseSettings *DomainEntityRef          `json:"lineBaseSettings,omitempty"`
	LoggedInUser     *DomainEntityRef          `json:"loggedInUser,omitempty"`
	ModifiedBy       *string                   `json:"modifiedBy,omitempty"`
	ModifiedByApp    *string                   `json:"modifiedByApp,omitempty"`
	Name             string                    `json:"name"`
	PrimaryEdge      *Edge                     `json:"primaryEdge,omitempty"`
	Properties       map[string]map[string]any `json:"properties,omitempty"`
	SecondaryEdge    *Edge                     `json:"secondaryEdge,omitempty"`
	SelfUri          *string                   `json:"selfUri,omitempty"`
	Site             *DomainEntityRef          `json:"site,omitempty"`
	State            *string                   `json:"state,omitempty"`
	Template         *DomainEntityRef          `json:"template,omitempty"`
	Version          *int                      `json:"version,omitempty"`
}

type LineBase struct {
	CreatedBy     *string                   `json:"createdBy,omitempty"`
	CreatedByApp  *string                   `json:"createdByApp,omitempty"`
	DateCreated   *string                   `json:"dateCreated,omitempty"`
	DateModified  *string                   `json:"dateModified,omitempty"`
	Description   *string                   `json:"description,omitempty"`
	Division      *Division                 `json:"division,omitempty"`
	Id            *string                   `json:"id,omitempty"`
	LineMetaBase  *DomainEntityRef          `json:"lineMetaBase,omitempty"`
	ModifiedBy    *string                   `json:"modifiedBy,omitempty"`
	ModifiedByApp *string                   `json:"modifiedByApp,omitempty"`
	Name          string                    `json:"name"`
	Properties    map[string]map[string]any `json:"properties,omitempty"`
	SelfUri       *string                   `json:"selfUri,omitempty"`
	State         *string                   `json:"state,omitempty"`
	Version       *int                      `json:"version,omitempty"`
}

type LineBaseEntityListing struct {
	Entities              []*LineBase `json:"entities,omitempty"`
	FirstUri              *string     `json:"firstUri,omitempty"`
	LastUri               *string     `json:"lastUri,omitempty"`
	NextUri               *string     `json:"nextUri,omitempty"`
	PageCount             *int        `json:"pageCount,omitempty"`
	PageNumber            *int        `json:"pageNumber,omitempty"`
	PageSize              *int        `json:"pageSize,omitempty"`
	PreviousUri           *string     `json:"previousUri,omitempty"`
	SelfUri               *string     `json:"selfUri,omitempty"`
	Total                 *int64      `json:"total,omitempty"`
	TotalNumberOfEntities *int64      `json:"totalNumberOfEntities,omitempty"`
}

type LineEntityListing struct {
	Entities              []*Line `json:"entities,omitempty"`
	FirstUri              *string `json:"firstUri,omitempty"`
	LastUri               *string `json:"lastUri,omitempty"`
	NextUri               *string `json:"nextUri,omitempty"`
	PageCount             *int    `json:"pageCount,omitempty"`
	PageNumber            *int    `json:"pageNumber,omitempty"`
	PageSize              *int    `json:"pageSize,omitempty"`
	PreviousUri           *string `json:"previousUri,omitempty"`
	SelfUri               *string `json:"selfUri,omitempty"`
	Total                 *int64  `json:"total,omitempty"`
	TotalNumberOfEntities *int64  `json:"totalNumberOfEntities,omitempty"`
}

type LineStatus struct {
	AddressOfRecord    *string  `json:"addressOfRecord,omitempty"`
	ContactAddresses   []string `json:"contactAddresses,omitempty"`
	Id                 *string  `json:"id,omitempty"`
	Reachable          *bool    `json:"reachable,omitempty"`
	ReachableStateTime *string  `json:"reachableStateTime,omitempty"`
}

type LocationAddress struct {
	City        *string `json:"city,omitempty"`
	Country     *string `json:"country,omitempty"`
	CountryName *string `json:"countryName,omitempty"`
	State       *string `json:"state,omitempty"`
	Street1     *string `json:"street1,omitempty"`
	Street2     *string `json:"street2,omitempty"`
	Zipcode     *string `json:"zipcode,omitempty"`
}

type LocationAddressVerificationDetails struct {
	DateFinished *string `json:"dateFinished,omitempty"`
	DateStarted  *string `json:"dateStarted,omitempty"`
	Service      *string `json:"service,omitempty"`
	Status       *string `json:"status,omitempty"`
}

type LocationDefinition struct {
	Address                    *LocationAddress                    `json:"address,omitempty"`
	AddressStored              *bool                               `json:"addressStored,omitempty"`
	AddressVerificationDetails *LocationAddressVerificationDetails `json:"addressVerificationDetails,omitempty"`
	AddressVerified            *bool                               `json:"addressVerified,omitempty"`
	ContactUser                *AddressableEntityRef               `json:"contactUser,omitempty"`
	EmergencyNumber            *LocationEmergencyNumber            `json:"emergencyNumber,omitempty"`
	FloorplanImage             []*LocationImage                    `json:"floorplanImage,omitempty"`
	Id                         *string                             `json:"id,omitempty"`
	Images                     *string                             `json:"images,omitempty"`
	Name                       *string                             `json:"name,omitempty"`
	Notes                      *string                             `json:"notes,omitempty"`
	Path                       []string                            `json:"path,omitempty"`
	ProfileImage               []*LocationImage                    `json:"profileImage,omitempty"`
	SelfUri                    *string                             `json:"selfUri,omitempty"`
	State                      *string                             `json:"state,omitempty"`
	Version                    *int                                `json:"version,omitempty"`
}

type LocationEmergencyNumber struct {
	E164   *string `json:"e164,omitempty"`
	Number *string `json:"number,omitempty"`
	Type   *string `json:"type,omitempty"`
}

type LocationImage struct {
	ImageUri   *string `json:"imageUri,omitempty"`
	Resolution *string `json:"resolution,omitempty"`
}

type LogicalInterfaceEntityListing struct {
	Entities    []*DomainLogicalInterface `json:"entities,omitempty"`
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

type MetaData struct {
	PairingToken *string  `json:"pairing-token,omitempty"`
	PairingTrust []string `json:"pairing-trust,omitempty"`
	PairingUrl   *string  `json:"pairing-url,omitempty"`
}

type Metabase struct {
	CreatedBy     *string   `json:"createdBy,omitempty"`
	CreatedByApp  *string   `json:"createdByApp,omitempty"`
	DateCreated   *string   `json:"dateCreated,omitempty"`
	DateModified  *string   `json:"dateModified,omitempty"`
	Description   *string   `json:"description,omitempty"`
	Division      *Division `json:"division,omitempty"`
	Id            *string   `json:"id,omitempty"`
	ModifiedBy    *string   `json:"modifiedBy,omitempty"`
	ModifiedByApp *string   `json:"modifiedByApp,omitempty"`
	Name          string    `json:"name"`
	SelfUri       *string   `json:"selfUri,omitempty"`
	State         *string   `json:"state,omitempty"`
	Type          *string   `json:"type,omitempty"`
	Version       *int      `json:"version,omitempty"`
}

type NTPSettings struct {
	Servers []string `json:"servers,omitempty"`
}

type Number struct {
	End   *string `json:"end,omitempty"`
	Start *string `json:"start,omitempty"`
}

type NumberPlan struct {
	Classification   *string      `json:"classification,omitempty"`
	CreatedBy        *string      `json:"createdBy,omitempty"`
	CreatedByApp     *string      `json:"createdByApp,omitempty"`
	DateCreated      *string      `json:"dateCreated,omitempty"`
	DateModified     *string      `json:"dateModified,omitempty"`
	Description      *string      `json:"description,omitempty"`
	DigitLength      *DigitLength `json:"digitLength,omitempty"`
	Division         *Division    `json:"division,omitempty"`
	Id               *string      `json:"id,omitempty"`
	Match            *string      `json:"match,omitempty"`
	MatchType        *string      `json:"matchType,omitempty"`
	ModifiedBy       *string      `json:"modifiedBy,omitempty"`
	ModifiedByApp    *string      `json:"modifiedByApp,omitempty"`
	Name             string       `json:"name"`
	NormalizedFormat *string      `json:"normalizedFormat,omitempty"`
	Numbers          []*Number    `json:"numbers,omitempty"`
	Priority         *int         `json:"priority,omitempty"`
	SelfUri          *string      `json:"selfUri,omitempty"`
	State            *string      `json:"state,omitempty"`
	Version          *int         `json:"version,omitempty"`
}

type OutboundRoute struct {
	ClassificationTypes []string           `json:"classificationTypes"`
	CreatedBy           *string            `json:"createdBy,omitempty"`
	CreatedByApp        *string            `json:"createdByApp,omitempty"`
	DateCreated         *string            `json:"dateCreated,omitempty"`
	DateModified        *string            `json:"dateModified,omitempty"`
	Description         *string            `json:"description,omitempty"`
	Distribution        *string            `json:"distribution,omitempty"`
	Division            *Division          `json:"division,omitempty"`
	Enabled             *bool              `json:"enabled,omitempty"`
	ExternalTrunkBases  []*DomainEntityRef `json:"externalTrunkBases,omitempty"`
	Id                  *string            `json:"id,omitempty"`
	Managed             *bool              `json:"managed,omitempty"`
	ModifiedBy          *string            `json:"modifiedBy,omitempty"`
	ModifiedByApp       *string            `json:"modifiedByApp,omitempty"`
	Name                string             `json:"name"`
	SelfUri             *string            `json:"selfUri,omitempty"`
	Site                *Site              `json:"site,omitempty"`
	State               *string            `json:"state,omitempty"`
	Version             *int               `json:"version,omitempty"`
}

type OutboundRouteBase struct {
	ClassificationTypes []string           `json:"classificationTypes"`
	CreatedBy           *string            `json:"createdBy,omitempty"`
	CreatedByApp        *string            `json:"createdByApp,omitempty"`
	DateCreated         *string            `json:"dateCreated,omitempty"`
	DateModified        *string            `json:"dateModified,omitempty"`
	Description         *string            `json:"description,omitempty"`
	Distribution        *string            `json:"distribution,omitempty"`
	Division            *Division          `json:"division,omitempty"`
	Enabled             *bool              `json:"enabled,omitempty"`
	ExternalTrunkBases  []*DomainEntityRef `json:"externalTrunkBases,omitempty"`
	Id                  *string            `json:"id,omitempty"`
	ModifiedBy          *string            `json:"modifiedBy,omitempty"`
	ModifiedByApp       *string            `json:"modifiedByApp,omitempty"`
	Name                string             `json:"name"`
	SelfUri             *string            `json:"selfUri,omitempty"`
	State               *string            `json:"state,omitempty"`
	Version             *int               `json:"version,omitempty"`
}

type OutboundRouteBaseEntityListing struct {
	Entities              []*OutboundRouteBase `json:"entities,omitempty"`
	FirstUri              *string              `json:"firstUri,omitempty"`
	LastUri               *string              `json:"lastUri,omitempty"`
	NextUri               *string              `json:"nextUri,omitempty"`
	PageCount             *int                 `json:"pageCount,omitempty"`
	PageNumber            *int                 `json:"pageNumber,omitempty"`
	PageSize              *int                 `json:"pageSize,omitempty"`
	PreviousUri           *string              `json:"previousUri,omitempty"`
	SelfUri               *string              `json:"selfUri,omitempty"`
	Total                 *int64               `json:"total,omitempty"`
	TotalNumberOfEntities *int64               `json:"totalNumberOfEntities,omitempty"`
}

type OutboundRouteEntityListing struct {
	Entities              []*OutboundRoute `json:"entities,omitempty"`
	FirstUri              *string          `json:"firstUri,omitempty"`
	LastUri               *string          `json:"lastUri,omitempty"`
	NextUri               *string          `json:"nextUri,omitempty"`
	PageCount             *int             `json:"pageCount,omitempty"`
	PageNumber            *int             `json:"pageNumber,omitempty"`
	PageSize              *int             `json:"pageSize,omitempty"`
	PreviousUri           *string          `json:"previousUri,omitempty"`
	SelfUri               *string          `json:"selfUri,omitempty"`
	Total                 *int64           `json:"total,omitempty"`
	TotalNumberOfEntities *int64           `json:"totalNumberOfEntities,omitempty"`
}

type Phone struct {
	Capabilities      *PhoneCapabilities        `json:"capabilities,omitempty"`
	CreatedBy         *string                   `json:"createdBy,omitempty"`
	CreatedByApp      *string                   `json:"createdByApp,omitempty"`
	DateCreated       *string                   `json:"dateCreated,omitempty"`
	DateModified      *string                   `json:"dateModified,omitempty"`
	Description       *string                   `json:"description,omitempty"`
	Division          *Division                 `json:"division,omitempty"`
	Id                *string                   `json:"id,omitempty"`
	LineBaseSettings  *DomainEntityRef          `json:"lineBaseSettings,omitempty"`
	Lines             []*Line                   `json:"lines"`
	ModifiedBy        *string                   `json:"modifiedBy,omitempty"`
	ModifiedByApp     *string                   `json:"modifiedByApp,omitempty"`
	Name              string                    `json:"name"`
	PhoneBaseSettings *PhoneBaseSettings        `json:"phoneBaseSettings"`
	PhoneMetaBase     *DomainEntityRef          `json:"phoneMetaBase,omitempty"`
	PrimaryEdge       *Edge                     `json:"primaryEdge,omitempty"`
	Properties        map[string]map[string]any `json:"properties,omitempty"`
	SecondaryEdge     *Edge                     `json:"secondaryEdge,omitempty"`
	SecondaryStatus   *PhoneStatus              `json:"secondaryStatus,omitempty"`
	SelfUri           *string                   `json:"selfUri,omitempty"`
	Site              *DomainEntityRef          `json:"site"`
	StandAlone        *bool                     `json:"standAlone,omitempty"`
	State             *string                   `json:"state,omitempty"`
	Status            *PhoneStatus              `json:"status,omitempty"`
	UserAgentInfo     *UserAgentInfo            `json:"userAgentInfo,omitempty"`
	Version           *int                      `json:"version,omitempty"`
	WebRtcUser        *DomainEntityRef          `json:"webRtcUser,omitempty"`
}

type PhoneBase struct {
	Capabilities  *PhoneCapabilities        `json:"capabilities,omitempty"`
	CreatedBy     *string                   `json:"createdBy,omitempty"`
	CreatedByApp  *string                   `json:"createdByApp,omitempty"`
	DateCreated   *string                   `json:"dateCreated,omitempty"`
	DateModified  *string                   `json:"dateModified,omitempty"`
	Description   *string                   `json:"description,omitempty"`
	Division      *Division                 `json:"division,omitempty"`
	Id            *string                   `json:"id,omitempty"`
	Lines         []*LineBase               `json:"lines"`
	ModifiedBy    *string                   `json:"modifiedBy,omitempty"`
	ModifiedByApp *string                   `json:"modifiedByApp,omitempty"`
	Name          string                    `json:"name"`
	PhoneMetaBase *DomainEntityRef          `json:"phoneMetaBase"`
	Properties    map[string]map[string]any `json:"properties,omitempty"`
	SelfUri       *string                   `json:"selfUri,omitempty"`
	State         *string                   `json:"state,omitempty"`
	Version       *int                      `json:"version,omitempty"`
}

type PhoneBaseEntityListing struct {
	Entities              []*PhoneBase `json:"entities,omitempty"`
	FirstUri              *string      `json:"firstUri,omitempty"`
	LastUri               *string      `json:"lastUri,omitempty"`
	NextUri               *string      `json:"nextUri,omitempty"`
	PageCount             *int         `json:"pageCount,omitempty"`
	PageNumber            *int         `json:"pageNumber,omitempty"`
	PageSize              *int         `json:"pageSize,omitempty"`
	PreviousUri           *string      `json:"previousUri,omitempty"`
	SelfUri               *string      `json:"selfUri,omitempty"`
	Total                 *int64       `json:"total,omitempty"`
	TotalNumberOfEntities *int64       `json:"totalNumberOfEntities,omitempty"`
}

type PhoneBaseSettings struct {
	Id      string  `json:"id"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type PhoneCapabilities struct {
	AllowReboot         *bool    `json:"allowReboot,omitempty"`
	Cdm                 *bool    `json:"cdm,omitempty"`
	DualRegisters       *bool    `json:"dualRegisters,omitempty"`
	HardwareIdType      *string  `json:"hardwareIdType,omitempty"`
	MediaCodecs         []string `json:"mediaCodecs,omitempty"`
	NoCloudProvisioning *bool    `json:"noCloudProvisioning,omitempty"`
	NoRebalance         *bool    `json:"noRebalance,omitempty"`
	Provisions          *bool    `json:"provisions,omitempty"`
	Registers           *bool    `json:"registers,omitempty"`
}

type PhoneEntityListing struct {
	Entities              []*Phone `json:"entities,omitempty"`
	FirstUri              *string  `json:"firstUri,omitempty"`
	LastUri               *string  `json:"lastUri,omitempty"`
	NextUri               *string  `json:"nextUri,omitempty"`
	PageCount             *int     `json:"pageCount,omitempty"`
	PageNumber            *int     `json:"pageNumber,omitempty"`
	PageSize              *int     `json:"pageSize,omitempty"`
	PreviousUri           *string  `json:"previousUri,omitempty"`
	SelfUri               *string  `json:"selfUri,omitempty"`
	Total                 *int64   `json:"total,omitempty"`
	TotalNumberOfEntities *int64   `json:"totalNumberOfEntities,omitempty"`
}

type PhoneMetaBaseEntityListing struct {
	Entities              []*Metabase `json:"entities,omitempty"`
	FirstUri              *string     `json:"firstUri,omitempty"`
	LastUri               *string     `json:"lastUri,omitempty"`
	NextUri               *string     `json:"nextUri,omitempty"`
	PageCount             *int        `json:"pageCount,omitempty"`
	PageNumber            *int        `json:"pageNumber,omitempty"`
	PageSize              *int        `json:"pageSize,omitempty"`
	PreviousUri           *string     `json:"previousUri,omitempty"`
	SelfUri               *string     `json:"selfUri,omitempty"`
	Total                 *int64      `json:"total,omitempty"`
	TotalNumberOfEntities *int64      `json:"totalNumberOfEntities,omitempty"`
}

type PhoneStatus struct {
	Edge                      *DomainEntityRef `json:"edge,omitempty"`
	EdgesStatus               *string          `json:"edgesStatus,omitempty"`
	EventCreationTime         *string          `json:"eventCreationTime,omitempty"`
	Id                        *string          `json:"id,omitempty"`
	LineStatuses              []*LineStatus    `json:"lineStatuses,omitempty"`
	OperationalStatus         *string          `json:"operationalStatus,omitempty"`
	PhoneAssignmentToEdgeType *string          `json:"phoneAssignmentToEdgeType,omitempty"`
	Provision                 *ProvisionInfo   `json:"provision,omitempty"`
	SelfUri                   *string          `json:"selfUri,omitempty"`
}

type PhonesReboot struct {
	PhoneIds []string `json:"phoneIds,omitempty"`
	SiteId   *string  `json:"siteId,omitempty"`
}

type PhysicalInterfaceEntityListing struct {
	Entities    []*DomainPhysicalInterface `json:"entities,omitempty"`
	FirstUri    *string                    `json:"firstUri,omitempty"`
	LastUri     *string                    `json:"lastUri,omitempty"`
	NextUri     *string                    `json:"nextUri,omitempty"`
	PageCount   *int                       `json:"pageCount,omitempty"`
	PageNumber  *int                       `json:"pageNumber,omitempty"`
	PageSize    *int                       `json:"pageSize,omitempty"`
	PreviousUri *string                    `json:"previousUri,omitempty"`
	SelfUri     *string                    `json:"selfUri,omitempty"`
	Total       *int64                     `json:"total,omitempty"`
}

type ProvisionInfo struct {
	ErrorInfo *string `json:"errorInfo,omitempty"`
	Source    *string `json:"source,omitempty"`
	Time      *string `json:"time,omitempty"`
}

type RegionTimeZone struct {
	CanonicalId *string `json:"canonicalId,omitempty"`
	Id          *string `json:"id,omitempty"`
	Name        *string `json:"name,omitempty"`
	Offset      *int64  `json:"offset,omitempty"`
	SelfUri     *string `json:"selfUri,omitempty"`
}

type SearchSort struct {
	SortBy    *string `json:"sortBy,omitempty"`
	SortOrder *string `json:"sortOrder,omitempty"`
}

type Site struct {
	Addresses                   []*Contact            `json:"addresses,omitempty"`
	CallerId                    *string               `json:"callerId,omitempty"`
	CallerName                  *string               `json:"callerName,omitempty"`
	CloudProxyForceTurn         *bool                 `json:"cloudProxyForceTurn,omitempty"`
	CoreSite                    *bool                 `json:"coreSite,omitempty"`
	CreatedBy                   *string               `json:"createdBy,omitempty"`
	CreatedByApp                *string               `json:"createdByApp,omitempty"`
	DateCreated                 *string               `json:"dateCreated,omitempty"`
	DateModified                *string               `json:"dateModified,omitempty"`
	Description                 *string               `json:"description,omitempty"`
	Division                    *Division             `json:"division,omitempty"`
	EdgeAutoUpdateConfig        *EdgeAutoUpdateConfig `json:"edgeAutoUpdateConfig,omitempty"`
	Edges                       []*Edge               `json:"edges,omitempty"`
	Id                          *string               `json:"id,omitempty"`
	Location                    *LocationDefinition   `json:"location"`
	Managed                     *bool                 `json:"managed,omitempty"`
	MediaModel                  *string               `json:"mediaModel,omitempty"`
	MediaRegions                []string              `json:"mediaRegions,omitempty"`
	MediaRegionsUseLatencyBased *bool                 `json:"mediaRegionsUseLatencyBased,omitempty"`
	ModifiedBy                  *string               `json:"modifiedBy,omitempty"`
	ModifiedByApp               *string               `json:"modifiedByApp,omitempty"`
	Name                        string                `json:"name"`
	NtpSettings                 *NTPSettings          `json:"ntpSettings,omitempty"`
	PrimaryEdges                []*Edge               `json:"primaryEdges,omitempty"`
	PrimarySites                []*DomainEntityRef    `json:"primarySites,omitempty"`
	SecondaryEdges              []*Edge               `json:"secondaryEdges,omitempty"`
	SecondarySites              []*DomainEntityRef    `json:"secondarySites,omitempty"`
	SelfUri                     *string               `json:"selfUri,omitempty"`
	SiteConnections             []*SiteConnection     `json:"siteConnections,omitempty"`
	State                       *string               `json:"state,omitempty"`
	Version                     *int                  `json:"version,omitempty"`
}

type SiteConnection struct {
	CoreSite           *bool              `json:"coreSite,omitempty"`
	EdgeList           []*ConnectedEdge   `json:"edgeList,omitempty"`
	Enabled            *bool              `json:"enabled,omitempty"`
	Id                 *string            `json:"id,omitempty"`
	Managed            *bool              `json:"managed,omitempty"`
	MediaModel         *string            `json:"mediaModel,omitempty"`
	Name               *string            `json:"name,omitempty"`
	PrimaryCoreSites   []*DomainEntityRef `json:"primaryCoreSites,omitempty"`
	SecondaryCoreSites []*DomainEntityRef `json:"secondaryCoreSites,omitempty"`
	SelfUri            *string            `json:"selfUri,omitempty"`
	Type               *string            `json:"type,omitempty"`
}

type SiteConnections struct {
	Id              *string           `json:"id,omitempty"`
	Name            *string           `json:"name,omitempty"`
	SelfUri         *string           `json:"selfUri,omitempty"`
	SiteConnections []*SiteConnection `json:"siteConnections,omitempty"`
}

type SiteEntityListing struct {
	Entities              []*Site `json:"entities,omitempty"`
	FirstUri              *string `json:"firstUri,omitempty"`
	LastUri               *string `json:"lastUri,omitempty"`
	NextUri               *string `json:"nextUri,omitempty"`
	PageCount             *int    `json:"pageCount,omitempty"`
	PageNumber            *int    `json:"pageNumber,omitempty"`
	PageSize              *int    `json:"pageSize,omitempty"`
	PreviousUri           *string `json:"previousUri,omitempty"`
	SelfUri               *string `json:"selfUri,omitempty"`
	Total                 *int64  `json:"total,omitempty"`
	TotalNumberOfEntities *int64  `json:"totalNumberOfEntities,omitempty"`
}

type SiteSearchCriteria struct {
	DateFormat *string               `json:"dateFormat,omitempty"`
	EndValue   *string               `json:"endValue,omitempty"`
	Fields     []string              `json:"fields,omitempty"`
	Group      []*SiteSearchCriteria `json:"group,omitempty"`
	Operator   *string               `json:"operator,omitempty"`
	StartValue *string               `json:"startValue,omitempty"`
	Type       string                `json:"type"`
	Value      *string               `json:"value,omitempty"`
	Values     []string              `json:"values,omitempty"`
}

type SiteSearchRequest struct {
	Expand     []string              `json:"expand,omitempty"`
	PageNumber *int                  `json:"pageNumber,omitempty"`
	PageSize   *int                  `json:"pageSize,omitempty"`
	Query      []*SiteSearchCriteria `json:"query,omitempty"`
	Sort       []*SearchSort         `json:"sort,omitempty"`
	SortBy     *string               `json:"sortBy,omitempty"`
	SortOrder  *string               `json:"sortOrder,omitempty"`
}

type SitesSearchResponse struct {
	CurrentPage  *string  `json:"currentPage,omitempty"`
	NextPage     *string  `json:"nextPage,omitempty"`
	PageCount    int      `json:"pageCount"`
	PageNumber   int      `json:"pageNumber"`
	PageSize     int      `json:"pageSize"`
	PreviousPage *string  `json:"previousPage,omitempty"`
	Results      []*Site  `json:"results"`
	Total        int64    `json:"total"`
	Types        []string `json:"types"`
}

type StreetAddress struct {
	A1      string  `json:"A1"`
	A3      string  `json:"A3"`
	Country string  `json:"country"`
	HNO     string  `json:"HNO"`
	LOC     *string `json:"LOC,omitempty"`
	NAM     *string `json:"NAM,omitempty"`
	PC      string  `json:"PC"`
	RD      string  `json:"RD"`
}

type SubscriberResponse struct {
	MessageReturned []string `json:"messageReturned,omitempty"`
	Status          string   `json:"status"`
}

type TelephonySearchCriteria struct {
	DateFormat *string                    `json:"dateFormat,omitempty"`
	EndValue   *string                    `json:"endValue,omitempty"`
	Fields     []string                   `json:"fields,omitempty"`
	Group      []*TelephonySearchCriteria `json:"group,omitempty"`
	Operator   *string                    `json:"operator,omitempty"`
	StartValue *string                    `json:"startValue,omitempty"`
	Type       string                     `json:"type"`
	Value      *string                    `json:"value,omitempty"`
	Values     []string                   `json:"values,omitempty"`
}

type TelephonySearchRequest struct {
	Expand     []string                   `json:"expand,omitempty"`
	PageNumber *int                       `json:"pageNumber,omitempty"`
	PageSize   *int                       `json:"pageSize,omitempty"`
	Query      []*TelephonySearchCriteria `json:"query,omitempty"`
	Sort       []*SearchSort              `json:"sort,omitempty"`
	SortBy     *string                    `json:"sortBy,omitempty"`
	SortOrder  *string                    `json:"sortOrder,omitempty"`
}

type TimeZoneEntityListing struct {
	Entities    []*RegionTimeZone `json:"entities,omitempty"`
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

type Trunk struct {
	ConnectedStatus        *TrunkConnectedStatus      `json:"connectedStatus,omitempty"`
	CreatedBy              *string                    `json:"createdBy,omitempty"`
	CreatedByApp           *string                    `json:"createdByApp,omitempty"`
	DateCreated            *string                    `json:"dateCreated,omitempty"`
	DateModified           *string                    `json:"dateModified,omitempty"`
	Description            *string                    `json:"description,omitempty"`
	Division               *Division                  `json:"division,omitempty"`
	Edge                   *DomainEntityRef           `json:"edge,omitempty"`
	EdgeGroup              *DomainEntityRef           `json:"edgeGroup,omitempty"`
	Enabled                *bool                      `json:"enabled,omitempty"`
	Family                 *int                       `json:"family,omitempty"`
	Id                     *string                    `json:"id,omitempty"`
	InService              *bool                      `json:"inService,omitempty"`
	IpStatus               *TrunkMetricsNetworkTypeIp `json:"ipStatus,omitempty"`
	LogicalInterface       *DomainEntityRef           `json:"logicalInterface,omitempty"`
	ModifiedBy             *string                    `json:"modifiedBy,omitempty"`
	ModifiedByApp          *string                    `json:"modifiedByApp,omitempty"`
	Name                   string                     `json:"name"`
	OptionsEnabledStatus   *string                    `json:"optionsEnabledStatus,omitempty"`
	OptionsStatus          []*TrunkMetricsOptions     `json:"optionsStatus,omitempty"`
	ProxyAddressList       []string                   `json:"proxyAddressList,omitempty"`
	RegistersEnabledStatus *string                    `json:"registersEnabledStatus,omitempty"`
	RegistersStatus        []*TrunkMetricsRegisters   `json:"registersStatus,omitempty"`
	SelfUri                *string                    `json:"selfUri,omitempty"`
	State                  *string                    `json:"state,omitempty"`
	TrunkBase              *DomainEntityRef           `json:"trunkBase,omitempty"`
	TrunkMetabase          *DomainEntityRef           `json:"trunkMetabase,omitempty"`
	TrunkType              *string                    `json:"trunkType,omitempty"`
	Version                *int                       `json:"version,omitempty"`
}

type TrunkBase struct {
	CreatedBy     *string                   `json:"createdBy,omitempty"`
	CreatedByApp  *string                   `json:"createdByApp,omitempty"`
	DateCreated   *string                   `json:"dateCreated,omitempty"`
	DateModified  *string                   `json:"dateModified,omitempty"`
	Description   *string                   `json:"description,omitempty"`
	Division      *Division                 `json:"division,omitempty"`
	Id            *string                   `json:"id,omitempty"`
	InboundSite   *DomainEntityRef          `json:"inboundSite,omitempty"`
	Managed       *bool                     `json:"managed,omitempty"`
	ModifiedBy    *string                   `json:"modifiedBy,omitempty"`
	ModifiedByApp *string                   `json:"modifiedByApp,omitempty"`
	Name          string                    `json:"name"`
	Properties    map[string]map[string]any `json:"properties,omitempty"`
	SelfUri       *string                   `json:"selfUri,omitempty"`
	Site          *DomainEntityRef          `json:"site,omitempty"`
	State         *string                   `json:"state,omitempty"`
	TrunkMetabase *DomainEntityRef          `json:"trunkMetabase"`
	TrunkType     string                    `json:"trunkType"`
	Version       *int                      `json:"version,omitempty"`
}

type TrunkBaseAssignment struct {
	Family    *int       `json:"family,omitempty"`
	TrunkBase *TrunkBase `json:"trunkBase,omitempty"`
}

type TrunkBaseEntityListing struct {
	Entities              []*TrunkBase `json:"entities,omitempty"`
	FirstUri              *string      `json:"firstUri,omitempty"`
	LastUri               *string      `json:"lastUri,omitempty"`
	NextUri               *string      `json:"nextUri,omitempty"`
	PageCount             *int         `json:"pageCount,omitempty"`
	PageNumber            *int         `json:"pageNumber,omitempty"`
	PageSize              *int         `json:"pageSize,omitempty"`
	PreviousUri           *string      `json:"previousUri,omitempty"`
	SelfUri               *string      `json:"selfUri,omitempty"`
	Total                 *int64       `json:"total,omitempty"`
	TotalNumberOfEntities *int64       `json:"totalNumberOfEntities,omitempty"`
}

type TrunkBaseMetrics struct {
	EventTime         *string               `json:"eventTime,omitempty"`
	Id                *string               `json:"id,omitempty"`
	InboundCallCount  *int                  `json:"inboundCallCount,omitempty"`
	Name              *string               `json:"name,omitempty"`
	OutboundCallCount *int                  `json:"outboundCallCount,omitempty"`
	QosMismatchCount  *int                  `json:"qosMismatchCount,omitempty"`
	SelfUri           *string               `json:"selfUri,omitempty"`
	TrunkBase         *AddressableEntityRef `json:"trunkBase"`
	TrunkType         *string               `json:"trunkType,omitempty"`
}

type TrunkBaseMetricsEntityListing struct {
	Entities []*TrunkBaseMetrics `json:"entities,omitempty"`
	SelfUri  *string             `json:"selfUri,omitempty"`
	Total    *int64              `json:"total,omitempty"`
}

type TrunkBasesSearchResponse struct {
	CurrentPage  *string      `json:"currentPage,omitempty"`
	NextPage     *string      `json:"nextPage,omitempty"`
	PageCount    int          `json:"pageCount"`
	PageNumber   int          `json:"pageNumber"`
	PageSize     int          `json:"pageSize"`
	PreviousPage *string      `json:"previousPage,omitempty"`
	Results      []*TrunkBase `json:"results"`
	Total        int64        `json:"total"`
	Types        []string     `json:"types"`
}

type TrunkConnectedStatus struct {
	Connected          *bool   `json:"connected,omitempty"`
	ConnectedStateTime *string `json:"connectedStateTime,omitempty"`
}

type TrunkEntityListing struct {
	Entities              []*Trunk `json:"entities,omitempty"`
	FirstUri              *string  `json:"firstUri,omitempty"`
	LastUri               *string  `json:"lastUri,omitempty"`
	NextUri               *string  `json:"nextUri,omitempty"`
	PageCount             *int     `json:"pageCount,omitempty"`
	PageNumber            *int     `json:"pageNumber,omitempty"`
	PageSize              *int     `json:"pageSize,omitempty"`
	PreviousUri           *string  `json:"previousUri,omitempty"`
	SelfUri               *string  `json:"selfUri,omitempty"`
	Total                 *int64   `json:"total,omitempty"`
	TotalNumberOfEntities *int64   `json:"totalNumberOfEntities,omitempty"`
}

type TrunkErrorInfo struct {
	Code    *string                `json:"code,omitempty"`
	Details *TrunkErrorInfoDetails `json:"details,omitempty"`
	Text    *string                `json:"text,omitempty"`
}

type TrunkErrorInfoDetails struct {
	Code     *string `json:"code,omitempty"`
	Hostname *string `json:"hostname,omitempty"`
	Message  *string `json:"message,omitempty"`
}

type TrunkInstanceSearchResponse struct {
	CurrentPage  *string  `json:"currentPage,omitempty"`
	NextPage     *string  `json:"nextPage,omitempty"`
	PageCount    int      `json:"pageCount"`
	PageNumber   int      `json:"pageNumber"`
	PageSize     int      `json:"pageSize"`
	PreviousPage *string  `json:"previousPage,omitempty"`
	Results      []*Trunk `json:"results"`
	Total        int64    `json:"total"`
	Types        []string `json:"types"`
}

type TrunkMetabaseEntityListing struct {
	Entities              []*Metabase `json:"entities,omitempty"`
	FirstUri              *string     `json:"firstUri,omitempty"`
	LastUri               *string     `json:"lastUri,omitempty"`
	NextUri               *string     `json:"nextUri,omitempty"`
	PageCount             *int        `json:"pageCount,omitempty"`
	PageNumber            *int        `json:"pageNumber,omitempty"`
	PageSize              *int        `json:"pageSize,omitempty"`
	PreviousUri           *string     `json:"previousUri,omitempty"`
	SelfUri               *string     `json:"selfUri,omitempty"`
	Total                 *int64      `json:"total,omitempty"`
	TotalNumberOfEntities *int64      `json:"totalNumberOfEntities,omitempty"`
}

type TrunkMetrics struct {
	Calls            *TrunkMetricsCalls `json:"calls,omitempty"`
	EventTime        *string            `json:"eventTime,omitempty"`
	LogicalInterface *DomainEntityRef   `json:"logicalInterface,omitempty"`
	Qos              *TrunkMetricsQoS   `json:"qos,omitempty"`
	Trunk            *DomainEntityRef   `json:"trunk,omitempty"`
}

type TrunkMetricsCalls struct {
	InboundCallCount  *int `json:"inboundCallCount,omitempty"`
	OutboundCallCount *int `json:"outboundCallCount,omitempty"`
}

type TrunkMetricsNetworkTypeIp struct {
	Address   *string         `json:"address,omitempty"`
	ErrorInfo *TrunkErrorInfo `json:"errorInfo,omitempty"`
}

type TrunkMetricsOptions struct {
	ErrorInfo       *TrunkErrorInfo `json:"errorInfo,omitempty"`
	OptionState     *bool           `json:"optionState,omitempty"`
	OptionStateTime *string         `json:"optionStateTime,omitempty"`
	ProxyAddress    *string         `json:"proxyAddress,omitempty"`
}

type TrunkMetricsQoS struct {
	MismatchCount int `json:"mismatchCount"`
}

type TrunkMetricsRegisters struct {
	ErrorInfo         *TrunkErrorInfo `json:"errorInfo,omitempty"`
	ProxyAddress      *string         `json:"proxyAddress,omitempty"`
	RegisterState     *bool           `json:"registerState,omitempty"`
	RegisterStateTime *string         `json:"registerStateTime,omitempty"`
}

type TrunkRecordingEnabledCount struct {
	DisabledCount *int `json:"disabledCount,omitempty"`
	EnabledCount  *int `json:"enabledCount,omitempty"`
}

type UserAgentInfo struct {
	FirmwareVersion *string `json:"firmwareVersion,omitempty"`
	Manufacturer    *string `json:"manufacturer,omitempty"`
	Model           *string `json:"model,omitempty"`
}

type ValidateAddressRequest struct {
	Address *StreetAddress `json:"address,omitempty"`
}

type ValidateAddressResponse struct {
	Response *SubscriberResponse `json:"response,omitempty"`
	Valid    bool                `json:"valid"`
}

type VmPairingInfo struct {
	AuthToken *string   `json:"auth-token,omitempty"`
	EdgeId    *string   `json:"edge-id,omitempty"`
	MetaData  *MetaData `json:"meta-data,omitempty"`
	OrgId     *string   `json:"org-id,omitempty"`
}

type WritableDivision struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}
