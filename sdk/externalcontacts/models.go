package externalcontacts

type AchievedOutcome struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type AddressableEntityRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type AppleOpaqueId struct {
	Value string `json:"value,omitempty"`
}

type AssignedSegment struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type Biography struct {
	Biography string       `json:"biography,omitempty"`
	Education []*Education `json:"education,omitempty"`
	Hobbies   []string     `json:"hobbies,omitempty"`
	Interests []string     `json:"interests,omitempty"`
	Spouse    string       `json:"spouse,omitempty"`
}

type Browser struct {
	Family         string `json:"family,omitempty"`
	FeaturesFlash  bool   `json:"featuresFlash,omitempty"`
	FeaturesJava   bool   `json:"featuresJava,omitempty"`
	FeaturesPdf    bool   `json:"featuresPdf,omitempty"`
	FeaturesWebrtc bool   `json:"featuresWebrtc,omitempty"`
	Fingerprint    string `json:"fingerprint,omitempty"`
	IsMobile       bool   `json:"isMobile,omitempty"`
	Lang           string `json:"lang,omitempty"`
	Version        string `json:"version,omitempty"`
	ViewHeight     int    `json:"viewHeight,omitempty"`
	ViewWidth      int    `json:"viewWidth,omitempty"`
}

type BulkContactsEnrichRequest struct {
	Entities []*ContactEnrichRequest `json:"entities,omitempty"`
}

type BulkContactsEnrichResponse struct {
	ErrorCount   int                                                                                         `json:"errorCount,omitempty"`
	ErrorIndexes []int                                                                                       `json:"errorIndexes,omitempty"`
	Results      []*BulkResponseResultExternalContactContactEnrichRequestBulkEntityErrorContactEnrichRequest `json:"results,omitempty"`
}

type BulkContactsRequest struct {
	Entities []*ExternalContact `json:"entities,omitempty"`
}

type BulkContactsResponse struct {
	ErrorCount   int                                                                               `json:"errorCount,omitempty"`
	ErrorIndexes []int                                                                             `json:"errorIndexes,omitempty"`
	Results      []*BulkResponseResultExternalContactExternalContactBulkEntityErrorExternalContact `json:"results,omitempty"`
}

type BulkDeleteResponse struct {
	ErrorCount   int                                                  `json:"errorCount,omitempty"`
	ErrorIndexes []int                                                `json:"errorIndexes,omitempty"`
	Results      []*BulkResponseResultVoidEntityBulkEntityErrorEntity `json:"results,omitempty"`
}

type BulkEntityErrorContactEnrichRequest struct {
	Code      string                `json:"code,omitempty"`
	Details   []*BulkErrorDetail    `json:"details,omitempty"`
	Entity    *ContactEnrichRequest `json:"entity,omitempty"`
	Message   string                `json:"message,omitempty"`
	Retryable bool                  `json:"retryable,omitempty"`
	Status    int                   `json:"status,omitempty"`
}

type BulkEntityErrorEntity struct {
	Code      string             `json:"code,omitempty"`
	Details   []*BulkErrorDetail `json:"details,omitempty"`
	Entity    *Entity            `json:"entity,omitempty"`
	Message   string             `json:"message,omitempty"`
	Retryable bool               `json:"retryable,omitempty"`
	Status    int                `json:"status,omitempty"`
}

type BulkEntityErrorExternalContact struct {
	Code      string             `json:"code,omitempty"`
	Details   []*BulkErrorDetail `json:"details,omitempty"`
	Entity    *ExternalContact   `json:"entity,omitempty"`
	Message   string             `json:"message,omitempty"`
	Retryable bool               `json:"retryable,omitempty"`
	Status    int                `json:"status,omitempty"`
}

type BulkEntityErrorExternalOrganization struct {
	Code      string                `json:"code,omitempty"`
	Details   []*BulkErrorDetail    `json:"details,omitempty"`
	Entity    *ExternalOrganization `json:"entity,omitempty"`
	Message   string                `json:"message,omitempty"`
	Retryable bool                  `json:"retryable,omitempty"`
	Status    int                   `json:"status,omitempty"`
}

type BulkEntityErrorExternalOrganizationEnrichRequest struct {
	Code      string                             `json:"code,omitempty"`
	Details   []*BulkErrorDetail                 `json:"details,omitempty"`
	Entity    *ExternalOrganizationEnrichRequest `json:"entity,omitempty"`
	Message   string                             `json:"message,omitempty"`
	Retryable bool                               `json:"retryable,omitempty"`
	Status    int                                `json:"status,omitempty"`
}

type BulkEntityErrorNote struct {
	Code      string             `json:"code,omitempty"`
	Details   []*BulkErrorDetail `json:"details,omitempty"`
	Entity    *Note              `json:"entity,omitempty"`
	Message   string             `json:"message,omitempty"`
	Retryable bool               `json:"retryable,omitempty"`
	Status    int                `json:"status,omitempty"`
}

type BulkEntityErrorRelationship struct {
	Code      string             `json:"code,omitempty"`
	Details   []*BulkErrorDetail `json:"details,omitempty"`
	Entity    *Relationship      `json:"entity,omitempty"`
	Message   string             `json:"message,omitempty"`
	Retryable bool               `json:"retryable,omitempty"`
	Status    int                `json:"status,omitempty"`
}

type BulkErrorDetail struct {
	FieldName string `json:"fieldName,omitempty"`
	Message   string `json:"message,omitempty"`
	Value     string `json:"value,omitempty"`
}

type BulkFetchContactsResponse struct {
	ErrorCount   int                                                             `json:"errorCount,omitempty"`
	ErrorIndexes []int                                                           `json:"errorIndexes,omitempty"`
	Results      []*BulkResponseResultExternalContactEntityBulkEntityErrorEntity `json:"results,omitempty"`
}

type BulkFetchNotesResponse struct {
	ErrorCount   int                                                  `json:"errorCount,omitempty"`
	ErrorIndexes []int                                                `json:"errorIndexes,omitempty"`
	Results      []*BulkResponseResultNoteEntityBulkEntityErrorEntity `json:"results,omitempty"`
}

type BulkFetchOrganizationsResponse struct {
	ErrorCount   int                                                                  `json:"errorCount,omitempty"`
	ErrorIndexes []int                                                                `json:"errorIndexes,omitempty"`
	Results      []*BulkResponseResultExternalOrganizationEntityBulkEntityErrorEntity `json:"results,omitempty"`
}

type BulkFetchRelationshipsResponse struct {
	ErrorCount   int                                                          `json:"errorCount,omitempty"`
	ErrorIndexes []int                                                        `json:"errorIndexes,omitempty"`
	Results      []*BulkResponseResultRelationshipEntityBulkEntityErrorEntity `json:"results,omitempty"`
}

type BulkIdsRequest struct {
	Entities []*ExternalContactsEntity `json:"entities,omitempty"`
}

type BulkNotesRequest struct {
	Entities []*Note `json:"entities,omitempty"`
}

type BulkNotesResponse struct {
	ErrorCount   int                                              `json:"errorCount,omitempty"`
	ErrorIndexes []int                                            `json:"errorIndexes,omitempty"`
	Results      []*BulkResponseResultNoteNoteBulkEntityErrorNote `json:"results,omitempty"`
}

type BulkOrganizationsEnrichRequest struct {
	Entities []*ExternalOrganizationEnrichRequest `json:"entities,omitempty"`
}

type BulkOrganizationsEnrichResponse struct {
	ErrorCount   int                                                                                                                        `json:"errorCount,omitempty"`
	ErrorIndexes []int                                                                                                                      `json:"errorIndexes,omitempty"`
	Results      []*BulkResponseResultExternalOrganizationExternalOrganizationEnrichRequestBulkEntityErrorExternalOrganizationEnrichRequest `json:"results,omitempty"`
}

type BulkOrganizationsRequest struct {
	Entities []*ExternalOrganization `json:"entities,omitempty"`
}

type BulkOrganizationsResponse struct {
	ErrorCount   int                                                                                              `json:"errorCount,omitempty"`
	ErrorIndexes []int                                                                                            `json:"errorIndexes,omitempty"`
	Results      []*BulkResponseResultExternalOrganizationExternalOrganizationBulkEntityErrorExternalOrganization `json:"results,omitempty"`
}

type BulkRelationshipsRequest struct {
	Entities []*Relationship `json:"entities,omitempty"`
}

type BulkRelationshipsResponse struct {
	ErrorCount   int                                                                      `json:"errorCount,omitempty"`
	ErrorIndexes []int                                                                    `json:"errorIndexes,omitempty"`
	Results      []*BulkResponseResultRelationshipRelationshipBulkEntityErrorRelationship `json:"results,omitempty"`
}

type BulkResponseResultExternalContactContactEnrichRequestBulkEntityErrorContactEnrichRequest struct {
	Entity  *ExternalContact                     `json:"entity,omitempty"`
	Error   *BulkEntityErrorContactEnrichRequest `json:"error,omitempty"`
	Id      string                               `json:"id,omitempty"`
	Status  int                                  `json:"status,omitempty"`
	Success bool                                 `json:"success,omitempty"`
}

type BulkResponseResultExternalContactEntityBulkEntityErrorEntity struct {
	Entity  *ExternalContact       `json:"entity,omitempty"`
	Error   *BulkEntityErrorEntity `json:"error,omitempty"`
	Id      string                 `json:"id,omitempty"`
	Status  int                    `json:"status,omitempty"`
	Success bool                   `json:"success,omitempty"`
}

type BulkResponseResultExternalContactExternalContactBulkEntityErrorExternalContact struct {
	Entity  *ExternalContact                `json:"entity,omitempty"`
	Error   *BulkEntityErrorExternalContact `json:"error,omitempty"`
	Id      string                          `json:"id,omitempty"`
	Status  int                             `json:"status,omitempty"`
	Success bool                            `json:"success,omitempty"`
}

type BulkResponseResultExternalOrganizationEntityBulkEntityErrorEntity struct {
	Entity  *ExternalOrganization  `json:"entity,omitempty"`
	Error   *BulkEntityErrorEntity `json:"error,omitempty"`
	Id      string                 `json:"id,omitempty"`
	Status  int                    `json:"status,omitempty"`
	Success bool                   `json:"success,omitempty"`
}

type BulkResponseResultExternalOrganizationExternalOrganizationBulkEntityErrorExternalOrganization struct {
	Entity  *ExternalOrganization                `json:"entity,omitempty"`
	Error   *BulkEntityErrorExternalOrganization `json:"error,omitempty"`
	Id      string                               `json:"id,omitempty"`
	Status  int                                  `json:"status,omitempty"`
	Success bool                                 `json:"success,omitempty"`
}

type BulkResponseResultExternalOrganizationExternalOrganizationEnrichRequestBulkEntityErrorExternalOrganizationEnrichRequest struct {
	Entity  *ExternalOrganization                             `json:"entity,omitempty"`
	Error   *BulkEntityErrorExternalOrganizationEnrichRequest `json:"error,omitempty"`
	Id      string                                            `json:"id,omitempty"`
	Status  int                                               `json:"status,omitempty"`
	Success bool                                              `json:"success,omitempty"`
}

type BulkResponseResultNoteEntityBulkEntityErrorEntity struct {
	Entity  *Note                  `json:"entity,omitempty"`
	Error   *BulkEntityErrorEntity `json:"error,omitempty"`
	Id      string                 `json:"id,omitempty"`
	Status  int                    `json:"status,omitempty"`
	Success bool                   `json:"success,omitempty"`
}

type BulkResponseResultNoteNoteBulkEntityErrorNote struct {
	Entity  *Note                `json:"entity,omitempty"`
	Error   *BulkEntityErrorNote `json:"error,omitempty"`
	Id      string               `json:"id,omitempty"`
	Status  int                  `json:"status,omitempty"`
	Success bool                 `json:"success,omitempty"`
}

type BulkResponseResultRelationshipEntityBulkEntityErrorEntity struct {
	Entity  *Relationship          `json:"entity,omitempty"`
	Error   *BulkEntityErrorEntity `json:"error,omitempty"`
	Id      string                 `json:"id,omitempty"`
	Status  int                    `json:"status,omitempty"`
	Success bool                   `json:"success,omitempty"`
}

type BulkResponseResultRelationshipRelationshipBulkEntityErrorRelationship struct {
	Entity  *Relationship                `json:"entity,omitempty"`
	Error   *BulkEntityErrorRelationship `json:"error,omitempty"`
	Id      string                       `json:"id,omitempty"`
	Status  int                          `json:"status,omitempty"`
	Success bool                         `json:"success,omitempty"`
}

type BulkResponseResultVoidEntityBulkEntityErrorEntity struct {
	Entity  *Void                  `json:"entity,omitempty"`
	Error   *BulkEntityErrorEntity `json:"error,omitempty"`
	Id      string                 `json:"id,omitempty"`
	Status  int                    `json:"status,omitempty"`
	Success bool                   `json:"success,omitempty"`
}

type Chat struct {
	JabberId string `json:"jabberId,omitempty"`
}

type Cluster struct {
	ClusterScan *ClusterScan       `json:"clusterScan,omitempty"`
	DateCreated string             `json:"dateCreated,omitempty"`
	Division    *StarrableDivision `json:"division,omitempty"`
	Graph       *Graph             `json:"graph,omitempty"`
	Id          string             `json:"id,omitempty"`
	MergeInfo   *MergeInfo         `json:"mergeInfo,omitempty"`
	SelfUri     string             `json:"selfUri,omitempty"`
}

type ClusterList struct {
	Cursors     *Cursors   `json:"cursors,omitempty"`
	Entities    []*Cluster `json:"entities,omitempty"`
	NextUri     string     `json:"nextUri,omitempty"`
	PreviousUri string     `json:"previousUri,omitempty"`
	SelfUri     string     `json:"selfUri,omitempty"`
}

type ClusterScan struct {
	DateCompleted string                 `json:"dateCompleted,omitempty"`
	Id            string                 `json:"id,omitempty"`
	SelfUri       string                 `json:"selfUri,omitempty"`
	Statistics    *ClusterScanStatistics `json:"statistics,omitempty"`
}

type ClusterScanGraphSettings struct {
	AutomaticMergingEnabled bool `json:"automaticMergingEnabled,omitempty"`
}

type ClusterScanList struct {
	Cursors     *Cursors       `json:"cursors,omitempty"`
	Entities    []*ClusterScan `json:"entities,omitempty"`
	NextUri     string         `json:"nextUri,omitempty"`
	PreviousUri string         `json:"previousUri,omitempty"`
	SelfUri     string         `json:"selfUri,omitempty"`
}

type ClusterScanStatistics struct {
	Aggregated *ClusterStatistics `json:"aggregated,omitempty"`
	SelfUri    string             `json:"selfUri,omitempty"`
}

type ClusterStatistics struct {
	TotalAutomaticMergeFailures  int64 `json:"totalAutomaticMergeFailures,omitempty"`
	TotalAutomaticMergeSuccesses int64 `json:"totalAutomaticMergeSuccesses,omitempty"`
	TotalClusters                int64 `json:"totalClusters,omitempty"`
}

type ConnectedQueue struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ConnectedUser struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type Contact struct {
	Address     string `json:"address,omitempty"`
	CountryCode string `json:"countryCode,omitempty"`
	Display     string `json:"display,omitempty"`
	Extension   string `json:"extension,omitempty"`
	Integration string `json:"integration,omitempty"`
	MediaType   string `json:"mediaType,omitempty"`
	Type        string `json:"type,omitempty"`
}

type ContactAddress struct {
	Address1    string `json:"address1,omitempty"`
	Address2    string `json:"address2,omitempty"`
	City        string `json:"city,omitempty"`
	CountryCode string `json:"countryCode,omitempty"`
	PostalCode  string `json:"postalCode,omitempty"`
	State       string `json:"state,omitempty"`
}

type ContactAddressableEntityRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ContactEnrichOptions struct {
	Promote bool `json:"promote,omitempty"`
}

type ContactEnrichRequest struct {
	Action              string                     `json:"action,omitempty"`
	Contact             *ExternalContact           `json:"contact,omitempty"`
	Division            *WritableStarrableDivision `json:"division,omitempty"`
	FieldRules          *EnrichFieldRules          `json:"fieldRules,omitempty"`
	Id                  string                     `json:"id,omitempty"`
	MatchingIdentifiers []*ContactIdentifier       `json:"matchingIdentifiers,omitempty"`
	Options             *ContactEnrichOptions      `json:"options,omitempty"`
}

type ContactIdentifier struct {
	DateCreated    string                     `json:"dateCreated,omitempty"`
	Division       *WritableStarrableDivision `json:"division,omitempty"`
	ExternalSource *ExternalSource            `json:"externalSource,omitempty"`
	PortfolioId    string                     `json:"portfolioId,omitempty"`
	Type           string                     `json:"type,omitempty"`
	Value          string                     `json:"value,omitempty"`
}

type ContactIdentifierListing struct {
	Entities []*ContactIdentifier `json:"entities,omitempty"`
}

type ContactImportField struct {
	Included bool   `json:"included,omitempty"`
	Name     string `json:"name,omitempty"`
}

type ContactImportJobEntityListing struct {
	Cursors     *Cursors                    `json:"cursors,omitempty"`
	Entities    []*ContactImportJobResponse `json:"entities,omitempty"`
	NextUri     string                      `json:"nextUri,omitempty"`
	PreviousUri string                      `json:"previousUri,omitempty"`
	SelfUri     string                      `json:"selfUri,omitempty"`
}

type ContactImportJobMetadata struct {
	DryRunFailedCount       int    `json:"dryRunFailedCount,omitempty"`
	DryRunReportDownloadUrl string `json:"dryRunReportDownloadUrl,omitempty"`
	DryRunSuccessCount      int    `json:"dryRunSuccessCount,omitempty"`
	FileName                string `json:"fileName,omitempty"`
	ImportFailedCount       int    `json:"importFailedCount,omitempty"`
	ImportReportDownloadUrl string `json:"importReportDownloadUrl,omitempty"`
	ImportSuccessCount      int    `json:"importSuccessCount,omitempty"`
}

type ContactImportJobRequest struct {
	Division   *WritableStarrableDivision `json:"division,omitempty"`
	SettingsId string                     `json:"settingsId,omitempty"`
}

type ContactImportJobResponse struct {
	DateCreated   string                    `json:"dateCreated,omitempty"`
	Division      *StarrableDivision        `json:"division,omitempty"`
	ExecutionStep string                    `json:"executionStep,omitempty"`
	Id            string                    `json:"id,omitempty"`
	Metadata      *ContactImportJobMetadata `json:"metadata,omitempty"`
	SelfUri       string                    `json:"selfUri,omitempty"`
	Settings      *AddressableEntityRef     `json:"settings,omitempty"`
	Status        string                    `json:"status,omitempty"`
	StatusDetails string                    `json:"statusDetails,omitempty"`
}

type ContactImportJobStatusUpdateRequest struct {
	JobId  string `json:"jobId,omitempty"`
	Status string `json:"status,omitempty"`
}

type ContactImportJobStatusUpdateResponse struct {
	JobId  string `json:"jobId,omitempty"`
	Status string `json:"status,omitempty"`
}

type ContactImportSettings struct {
	DateCreated      string                `json:"dateCreated,omitempty"`
	ExternalSourceId string                `json:"externalSourceId,omitempty"`
	Id               string                `json:"id,omitempty"`
	ImportFields     []*ContactImportField `json:"importFields,omitempty"`
	MatchingCriteria []string              `json:"matchingCriteria,omitempty"`
	MergeContacts    bool                  `json:"mergeContacts,omitempty"`
	Name             string                `json:"name,omitempty"`
	SelfUri          string                `json:"selfUri,omitempty"`
}

type ContactImportSettingsEntityListing struct {
	Cursors     *Cursors                 `json:"cursors,omitempty"`
	Entities    []*ContactImportSettings `json:"entities,omitempty"`
	NextUri     string                   `json:"nextUri,omitempty"`
	PreviousUri string                   `json:"previousUri,omitempty"`
	SelfUri     string                   `json:"selfUri,omitempty"`
}

type ContactListing struct {
	Entities       []*ExternalContact `json:"entities,omitempty"`
	FirstUri       string             `json:"firstUri,omitempty"`
	LastUri        string             `json:"lastUri,omitempty"`
	NextUri        string             `json:"nextUri,omitempty"`
	PageCount      int                `json:"pageCount,omitempty"`
	PageNumber     int                `json:"pageNumber,omitempty"`
	PageSize       int                `json:"pageSize,omitempty"`
	PartialResults bool               `json:"partialResults,omitempty"`
	PreviousUri    string             `json:"previousUri,omitempty"`
	SelfUri        string             `json:"selfUri,omitempty"`
	Total          int64              `json:"total,omitempty"`
}

type ContactSearchOperation struct {
	SimpleSearch *ContactSimpleSearch `json:"simpleSearch,omitempty"`
}

type ContactSearchRequest struct {
	DivisionIds []string                `json:"divisionIds,omitempty"`
	Expand      []string                `json:"expand,omitempty"`
	Operation   *ContactSearchOperation `json:"operation,omitempty"`
	PageNumber  int                     `json:"pageNumber,omitempty"`
	PageSize    int                     `json:"pageSize,omitempty"`
}

type ContactSimpleSearch struct {
	Ids       []string `json:"ids,omitempty"`
	Query     string   `json:"query,omitempty"`
	SortOrder []string `json:"sortOrder,omitempty"`
}

type ContactVertex struct {
	Contact  *ExternalContact `json:"contact,omitempty"`
	VertexId string           `json:"vertexId,omitempty"`
}

type ContactsExport struct {
	CreatedBy       *DomainEntityRef               `json:"createdBy,omitempty"`
	DateCompletion  string                         `json:"dateCompletion,omitempty"`
	DateCreated     string                         `json:"dateCreated,omitempty"`
	DivisionIds     []string                       `json:"divisionIds,omitempty"`
	DownloadUrl     string                         `json:"downloadUrl,omitempty"`
	Id              string                         `json:"id,omitempty"`
	QueryConditions *ContactsExportQueryConditions `json:"queryConditions,omitempty"`
	ResultRowCount  int                            `json:"resultRowCount,omitempty"`
	SelfUri         string                         `json:"selfUri,omitempty"`
	Status          string                         `json:"status,omitempty"`
}

type ContactsExportComparisonFieldFilter struct {
	Field string `json:"field,omitempty"`
	Value string `json:"value,omitempty"`
}

type ContactsExportFieldFilter struct {
	Field string `json:"field,omitempty"`
	Value string `json:"value,omitempty"`
}

type ContactsExportFieldListFilter struct {
	Field  string   `json:"field,omitempty"`
	Values []string `json:"values,omitempty"`
}

type ContactsExportFilter struct {
	And []*ContactsExportFilter              `json:"and,omitempty"`
	Eq  *ContactsExportFieldFilter           `json:"eq,omitempty"`
	Gte *ContactsExportComparisonFieldFilter `json:"gte,omitempty"`
	In  *ContactsExportFieldListFilter       `json:"in,omitempty"`
	Lte *ContactsExportComparisonFieldFilter `json:"lte,omitempty"`
	Not *ContactsExportFilter                `json:"not,omitempty"`
	Or  []*ContactsExportFilter              `json:"or,omitempty"`
}

type ContactsExportListing struct {
	Entities    []*ContactsExport `json:"entities,omitempty"`
	NextUri     string            `json:"nextUri,omitempty"`
	PreviousUri string            `json:"previousUri,omitempty"`
	SelfUri     string            `json:"selfUri,omitempty"`
}

type ContactsExportQueryConditions struct {
	Filters *ContactsExportFilter `json:"filters,omitempty"`
	Limit   int                   `json:"limit,omitempty"`
}

type ContactsPatchChange struct {
	Action string         `json:"action,omitempty"`
	Field  string         `json:"field,omitempty"`
	Value  map[string]any `json:"value,omitempty"`
}

type ConversationAssociation struct {
	CommunicationId   string `json:"communicationId,omitempty"`
	ConversationId    string `json:"conversationId,omitempty"`
	ExternalContactId string `json:"externalContactId,omitempty"`
	MediaType         string `json:"mediaType,omitempty"`
}

type ConversationChannel struct {
	MessageType string `json:"messageType,omitempty"`
	Platform    string `json:"platform,omitempty"`
	Type        string `json:"type,omitempty"`
}

type ConversationUserDisposition struct {
	Code  string                `json:"code,omitempty"`
	Notes string                `json:"notes,omitempty"`
	User  *AddressableEntityRef `json:"user,omitempty"`
}

type Coretype struct {
	Current              bool                  `json:"current,omitempty"`
	DateCreated          string                `json:"dateCreated,omitempty"`
	Id                   string                `json:"id,omitempty"`
	ItemValidationFields []string              `json:"itemValidationFields,omitempty"`
	ItemValidationLimits *ItemValidationLimits `json:"itemValidationLimits,omitempty"`
	Name                 string                `json:"name,omitempty"`
	Schema               *Schema               `json:"schema,omitempty"`
	SelfUri              string                `json:"selfUri,omitempty"`
	ValidationFields     []string              `json:"validationFields,omitempty"`
	ValidationLimits     *ValidationLimits     `json:"validationLimits,omitempty"`
	Version              int                   `json:"version,omitempty"`
}

type CoretypeListing struct {
	Entities []*Coretype `json:"entities,omitempty"`
	SelfUri  string      `json:"selfUri,omitempty"`
	Total    int64       `json:"total,omitempty"`
}

type CsvJobRequest struct {
	Division   *WritableStarrableDivision `json:"division,omitempty"`
	SettingsId string                     `json:"settingsId,omitempty"`
	UploadId   string                     `json:"uploadId,omitempty"`
}

type CsvJobResponse struct {
	Job *AddressableEntityRef `json:"job,omitempty"`
}

type CsvMappingEntry struct {
	SourceField string `json:"sourceField,omitempty"`
	TargetField string `json:"targetField,omitempty"`
	ValueFormat string `json:"valueFormat,omitempty"`
}

type CsvSettings struct {
	ExternalSettingsId string             `json:"externalSettingsId,omitempty"`
	Id                 string             `json:"id,omitempty"`
	Mappings           []*CsvMappingEntry `json:"mappings,omitempty"`
	SelfUri            string             `json:"selfUri,omitempty"`
}

type CsvUploadDetailsResponse struct {
	FileName         string            `json:"fileName,omitempty"`
	UploadId         string            `json:"uploadId,omitempty"`
	ValidationResult *ValidationResult `json:"validationResult,omitempty"`
}

type CsvUploadPreviewResponse struct {
	Entries  [][]string `json:"entries,omitempty"`
	Headers  []string   `json:"headers,omitempty"`
	UploadId string     `json:"uploadId,omitempty"`
}

type CsvUploadRequest struct {
	FileName string `json:"fileName,omitempty"`
	FileSize int64  `json:"fileSize,omitempty"`
}

type CsvUploadResponse struct {
	UploadHeaders []*Header `json:"uploadHeaders,omitempty"`
	UploadId      string    `json:"uploadId,omitempty"`
	UploadUrl     string    `json:"uploadUrl,omitempty"`
}

type CursorContactListing struct {
	Cursors     *Cursors           `json:"cursors,omitempty"`
	Entities    []*ExternalContact `json:"entities,omitempty"`
	NextUri     string             `json:"nextUri,omitempty"`
	PreviousUri string             `json:"previousUri,omitempty"`
	SelfUri     string             `json:"selfUri,omitempty"`
}

type CursorExternalSourceListing struct {
	Cursors     *Cursors          `json:"cursors,omitempty"`
	Entities    []*ExternalSource `json:"entities,omitempty"`
	NextUri     string            `json:"nextUri,omitempty"`
	PreviousUri string            `json:"previousUri,omitempty"`
	SelfUri     string            `json:"selfUri,omitempty"`
}

type CursorNoteListing struct {
	Cursors     *Cursors `json:"cursors,omitempty"`
	Entities    []*Note  `json:"entities,omitempty"`
	NextUri     string   `json:"nextUri,omitempty"`
	PreviousUri string   `json:"previousUri,omitempty"`
	SelfUri     string   `json:"selfUri,omitempty"`
}

type CursorOrganizationListing struct {
	Cursors     *Cursors                `json:"cursors,omitempty"`
	Entities    []*ExternalOrganization `json:"entities,omitempty"`
	NextUri     string                  `json:"nextUri,omitempty"`
	PreviousUri string                  `json:"previousUri,omitempty"`
	SelfUri     string                  `json:"selfUri,omitempty"`
}

type CursorRelationshipListing struct {
	Cursors     *Cursors        `json:"cursors,omitempty"`
	Entities    []*Relationship `json:"entities,omitempty"`
	NextUri     string          `json:"nextUri,omitempty"`
	PreviousUri string          `json:"previousUri,omitempty"`
	SelfUri     string          `json:"selfUri,omitempty"`
}

type Cursors struct {
	After  string `json:"after,omitempty"`
	Before string `json:"before,omitempty"`
}

type DataSchema struct {
	AppliesTo   []string            `json:"appliesTo,omitempty"`
	CreatedBy   *DomainEntityRef    `json:"createdBy,omitempty"`
	DateCreated string              `json:"dateCreated,omitempty"`
	Enabled     bool                `json:"enabled,omitempty"`
	Id          string              `json:"id,omitempty"`
	JsonSchema  *JsonSchemaDocument `json:"jsonSchema,omitempty"`
	Name        string              `json:"name,omitempty"`
	SelfUri     string              `json:"selfUri,omitempty"`
	Version     int                 `json:"version,omitempty"`
}

type DataSchemaListing struct {
	Entities []*DataSchema `json:"entities,omitempty"`
	SelfUri  string        `json:"selfUri,omitempty"`
	Total    int64         `json:"total,omitempty"`
}

type Device struct {
	Category      string `json:"category,omitempty"`
	Fingerprint   string `json:"fingerprint,omitempty"`
	IsMobile      bool   `json:"isMobile,omitempty"`
	Manufacturer  string `json:"manufacturer,omitempty"`
	OsFamily      string `json:"osFamily,omitempty"`
	OsVersion     string `json:"osVersion,omitempty"`
	ScreenDensity int    `json:"screenDensity,omitempty"`
	ScreenHeight  int    `json:"screenHeight,omitempty"`
	ScreenWidth   int    `json:"screenWidth,omitempty"`
	Type          string `json:"type,omitempty"`
}

type Division struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type DomainEntityRef struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type DomainRole struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

type Education struct {
	DateEnd      string `json:"dateEnd,omitempty"`
	DateStart    string `json:"dateStart,omitempty"`
	FieldOfStudy string `json:"fieldOfStudy,omitempty"`
	Notes        string `json:"notes,omitempty"`
	School       string `json:"school,omitempty"`
}

type EmployerInfo struct {
	DateHire     string `json:"dateHire,omitempty"`
	EmployeeId   string `json:"employeeId,omitempty"`
	EmployeeType string `json:"employeeType,omitempty"`
	OfficialName string `json:"officialName,omitempty"`
}

type Empty struct {
}

type EnrichFieldRule struct {
	Action      string `json:"action,omitempty"`
	ArrayAction string `json:"arrayAction,omitempty"`
	Field       string `json:"field,omitempty"`
}

type EnrichFieldRules struct {
	DefaultAction      string             `json:"defaultAction,omitempty"`
	DefaultArrayAction string             `json:"defaultArrayAction,omitempty"`
	Rules              []*EnrichFieldRule `json:"rules,omitempty"`
}

type Entity struct {
	Id string `json:"id,omitempty"`
}

type ExternalContact struct {
	Address              *ContactAddress                `json:"address,omitempty"`
	AppleOpaqueIds       []*AppleOpaqueId               `json:"appleOpaqueIds,omitempty"`
	CanonicalContact     *ContactAddressableEntityRef   `json:"canonicalContact,omitempty"`
	CellPhone            *PhoneNumber                   `json:"cellPhone,omitempty"`
	CreateDate           string                         `json:"createDate,omitempty"`
	CustomFields         map[string]any                 `json:"customFields,omitempty"`
	Division             *WritableStarrableDivision     `json:"division,omitempty"`
	ExternalDataSources  []*ExternalDataSource          `json:"externalDataSources,omitempty"`
	ExternalIds          []*ExternalId                  `json:"externalIds,omitempty"`
	ExternalOrganization *ExternalOrganization          `json:"externalOrganization,omitempty"`
	ExternalSystemUrl    string                         `json:"externalSystemUrl,omitempty"`
	FacebookId           *FacebookId                    `json:"facebookId,omitempty"`
	FirstName            string                         `json:"firstName,omitempty"`
	HomePhone            *PhoneNumber                   `json:"homePhone,omitempty"`
	Id                   string                         `json:"id,omitempty"`
	Identifiers          []*ContactIdentifier           `json:"identifiers,omitempty"`
	InstagramId          *InstagramId                   `json:"instagramId,omitempty"`
	LastName             string                         `json:"lastName,omitempty"`
	LineId               *LineId                        `json:"lineId,omitempty"`
	MergeOperation       *MergeOperation                `json:"mergeOperation,omitempty"`
	MergeSet             []*ContactAddressableEntityRef `json:"mergeSet,omitempty"`
	MergedFrom           []*ContactAddressableEntityRef `json:"mergedFrom,omitempty"`
	MergedTo             *ContactAddressableEntityRef   `json:"mergedTo,omitempty"`
	MiddleName           string                         `json:"middleName,omitempty"`
	ModifyDate           string                         `json:"modifyDate,omitempty"`
	OtherEmail           string                         `json:"otherEmail,omitempty"`
	OtherPhone           *PhoneNumber                   `json:"otherPhone,omitempty"`
	PersonalEmail        string                         `json:"personalEmail,omitempty"`
	Salutation           string                         `json:"salutation,omitempty"`
	Schema               *DataSchema                    `json:"schema,omitempty"`
	SelfUri              string                         `json:"selfUri,omitempty"`
	SurveyOptOut         bool                           `json:"surveyOptOut,omitempty"`
	Title                string                         `json:"title,omitempty"`
	TwitterId            *TwitterId                     `json:"twitterId,omitempty"`
	Type                 string                         `json:"type,omitempty"`
	WhatsAppId           *WhatsAppId                    `json:"whatsAppId,omitempty"`
	WorkEmail            string                         `json:"workEmail,omitempty"`
	WorkPhone            *PhoneNumber                   `json:"workPhone,omitempty"`
}

type ExternalContactsEntity struct {
	Id string `json:"id,omitempty"`
}

type ExternalContactsPatchRequest struct {
	Changes []*ContactsPatchChange `json:"changes,omitempty"`
}

type ExternalDataSource struct {
	Platform string `json:"platform,omitempty"`
	Url      string `json:"url,omitempty"`
}

type ExternalId struct {
	ExternalSource *ExternalSource `json:"externalSource,omitempty"`
	Value          string          `json:"value,omitempty"`
}

type ExternalOrganization struct {
	Address             *ContactAddress                   `json:"address,omitempty"`
	CompanyType         string                            `json:"companyType,omitempty"`
	CreateDate          string                            `json:"createDate,omitempty"`
	CustomFields        map[string]any                    `json:"customFields,omitempty"`
	Division            *WritableStarrableDivision        `json:"division,omitempty"`
	EmployeeCount       int64                             `json:"employeeCount,omitempty"`
	ExternalDataSources []*ExternalDataSource             `json:"externalDataSources,omitempty"`
	ExternalIds         []*ExternalId                     `json:"externalIds,omitempty"`
	ExternalSystemUrl   string                            `json:"externalSystemUrl,omitempty"`
	FaxNumber           *PhoneNumber                      `json:"faxNumber,omitempty"`
	Id                  string                            `json:"id,omitempty"`
	Identifiers         []*ExternalOrganizationIdentifier `json:"identifiers,omitempty"`
	Industry            string                            `json:"industry,omitempty"`
	ModifyDate          string                            `json:"modifyDate,omitempty"`
	Name                string                            `json:"name,omitempty"`
	PhoneNumber         *PhoneNumber                      `json:"phoneNumber,omitempty"`
	Revenue             int64                             `json:"revenue,omitempty"`
	Schema              *DataSchema                       `json:"schema,omitempty"`
	SelfUri             string                            `json:"selfUri,omitempty"`
	Tags                []string                          `json:"tags,omitempty"`
	Tickers             []*Ticker                         `json:"tickers,omitempty"`
	Trustor             *Trustor                          `json:"trustor,omitempty"`
	TwitterId           *TwitterId                        `json:"twitterId,omitempty"`
	Websites            []string                          `json:"websites,omitempty"`
}

type ExternalOrganizationEnrichRequest struct {
	Action               string                            `json:"action,omitempty"`
	Division             *WritableStarrableDivision        `json:"division,omitempty"`
	ExternalOrganization *ExternalOrganization             `json:"externalOrganization,omitempty"`
	FieldRules           *EnrichFieldRules                 `json:"fieldRules,omitempty"`
	Id                   string                            `json:"id,omitempty"`
	MatchingIdentifiers  []*ExternalOrganizationIdentifier `json:"matchingIdentifiers,omitempty"`
}

type ExternalOrganizationIdentifier struct {
	DateCreated    string                     `json:"dateCreated,omitempty"`
	Division       *WritableStarrableDivision `json:"division,omitempty"`
	ExternalSource *ExternalSource            `json:"externalSource,omitempty"`
	Type           string                     `json:"type,omitempty"`
	Value          string                     `json:"value,omitempty"`
}

type ExternalOrganizationIdentifierClaimRequest struct {
	Identifier *ExternalOrganizationIdentifier `json:"identifier,omitempty"`
	Operation  string                          `json:"operation,omitempty"`
}

type ExternalOrganizationIdentifierListing struct {
	Entities []*ExternalOrganizationIdentifier `json:"entities,omitempty"`
}

type ExternalOrganizationListing struct {
	Entities       []*ExternalOrganization `json:"entities,omitempty"`
	FirstUri       string                  `json:"firstUri,omitempty"`
	LastUri        string                  `json:"lastUri,omitempty"`
	NextUri        string                  `json:"nextUri,omitempty"`
	PageCount      int                     `json:"pageCount,omitempty"`
	PageNumber     int                     `json:"pageNumber,omitempty"`
	PageSize       int                     `json:"pageSize,omitempty"`
	PartialResults bool                    `json:"partialResults,omitempty"`
	PreviousUri    string                  `json:"previousUri,omitempty"`
	SelfUri        string                  `json:"selfUri,omitempty"`
	Total          int64                   `json:"total,omitempty"`
}

type ExternalOrganizationTrustorLink struct {
	DateCreated             string                     `json:"dateCreated,omitempty"`
	Division                *WritableStarrableDivision `json:"division,omitempty"`
	ExternalOrganizationId  string                     `json:"externalOrganizationId,omitempty"`
	ExternalOrganizationUri string                     `json:"externalOrganizationUri,omitempty"`
	TrustorOrgId            string                     `json:"trustorOrgId,omitempty"`
}

type ExternalSource struct {
	Active            bool               `json:"active,omitempty"`
	Id                string             `json:"id,omitempty"`
	LinkConfiguration *LinkConfiguration `json:"linkConfiguration,omitempty"`
	Name              string             `json:"name,omitempty"`
	SelfUri           string             `json:"selfUri,omitempty"`
}

type FacebookId struct {
	DisplayName string              `json:"displayName,omitempty"`
	Ids         []*FacebookScopedId `json:"ids,omitempty"`
}

type FacebookScopedId struct {
	ScopedId string `json:"scopedId,omitempty"`
}

type Geolocation struct {
	City      string                `json:"city,omitempty"`
	Country   string                `json:"country,omitempty"`
	Id        string                `json:"id,omitempty"`
	Latitude  float64               `json:"latitude,omitempty"`
	Locations []*LocationDefinition `json:"locations,omitempty"`
	Longitude float64               `json:"longitude,omitempty"`
	Name      string                `json:"name,omitempty"`
	Primary   bool                  `json:"primary,omitempty"`
	Region    string                `json:"region,omitempty"`
	SelfUri   string                `json:"selfUri,omitempty"`
	Type      string                `json:"type,omitempty"`
}

type Graph struct {
	Edges    []*GraphEdge   `json:"edges,omitempty"`
	Vertices *GraphVertices `json:"vertices,omitempty"`
}

type GraphEdge struct {
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
}

type GraphSettings struct {
	AutomaticMergingEnabled bool   `json:"automaticMergingEnabled,omitempty"`
	DateModified            string `json:"dateModified,omitempty"`
	SelfUri                 string `json:"selfUri,omitempty"`
}

type GraphVertices struct {
	Contacts    []*ContactVertex    `json:"contacts,omitempty"`
	Identifiers []*IdentifierVertex `json:"identifiers,omitempty"`
}

type Group struct {
	Addresses     []*GroupContact `json:"addresses,omitempty"`
	CallsEnabled  bool            `json:"callsEnabled,omitempty"`
	DateModified  string          `json:"dateModified,omitempty"`
	Description   string          `json:"description,omitempty"`
	Email         string          `json:"email,omitempty"`
	Id            string          `json:"id,omitempty"`
	Images        []*Image        `json:"images,omitempty"`
	IncludeOwners bool            `json:"includeOwners,omitempty"`
	MemberCount   int64           `json:"memberCount,omitempty"`
	Name          string          `json:"name,omitempty"`
	Owners        []*User         `json:"owners,omitempty"`
	RolesEnabled  bool            `json:"rolesEnabled,omitempty"`
	RulesVisible  bool            `json:"rulesVisible,omitempty"`
	SelfUri       string          `json:"selfUri,omitempty"`
	State         string          `json:"state,omitempty"`
	Type          string          `json:"type,omitempty"`
	Version       int             `json:"version,omitempty"`
	Visibility    string          `json:"visibility,omitempty"`
}

type GroupContact struct {
	Address   string `json:"address,omitempty"`
	Display   string `json:"display,omitempty"`
	Extension string `json:"extension,omitempty"`
	MediaType string `json:"mediaType,omitempty"`
	Type      string `json:"type,omitempty"`
}

type Header struct {
	Name  string `json:"name,omitempty"`
	Value string `json:"value,omitempty"`
}

type IdentifierClaimRequest struct {
	Identifier *ContactIdentifier `json:"identifier,omitempty"`
	Operation  string             `json:"operation,omitempty"`
}

type IdentifierVertex struct {
	NormalizedType  string `json:"normalizedType,omitempty"`
	NormalizedValue string `json:"normalizedValue,omitempty"`
	VertexId        string `json:"vertexId,omitempty"`
}

type Image struct {
	ImageUri   string `json:"imageUri,omitempty"`
	Resolution string `json:"resolution,omitempty"`
}

type InstagramId struct {
	DisplayName string               `json:"displayName,omitempty"`
	Handle      string               `json:"handle,omitempty"`
	Ids         []*InstagramScopedId `json:"ids,omitempty"`
}

type InstagramScopedId struct {
	ScopedId string `json:"scopedId,omitempty"`
}

type ItemValidationLimits struct {
	MaxLength *MaxLength `json:"maxLength,omitempty"`
	MinLength *MinLength `json:"minLength,omitempty"`
}

type Items struct {
	Pattern string `json:"pattern,omitempty"`
	Type    string `json:"type,omitempty"`
}

type JourneyApp struct {
	BuildNumber string `json:"buildNumber,omitempty"`
	Name        string `json:"name,omitempty"`
	Namespace   string `json:"namespace,omitempty"`
	Version     string `json:"version,omitempty"`
}

type JourneyCampaign struct {
	ClickId string `json:"clickId,omitempty"`
	Content string `json:"content,omitempty"`
	Medium  string `json:"medium,omitempty"`
	Name    string `json:"name,omitempty"`
	Network string `json:"network,omitempty"`
	Source  string `json:"source,omitempty"`
	Term    string `json:"term,omitempty"`
}

type JourneyCaseAssociation struct {
	AssociatedCase *AddressableEntityRef `json:"associatedCase,omitempty"`
	CaseReference  string                `json:"caseReference,omitempty"`
	DateAssociated string                `json:"dateAssociated,omitempty"`
	Id             string                `json:"id,omitempty"`
	SelfUri        string                `json:"selfUri,omitempty"`
}

type JourneyGeolocation struct {
	Country     string  `json:"country,omitempty"`
	CountryName string  `json:"countryName,omitempty"`
	Latitude    float64 `json:"latitude,omitempty"`
	Locality    string  `json:"locality,omitempty"`
	Longitude   float64 `json:"longitude,omitempty"`
	PostalCode  string  `json:"postalCode,omitempty"`
	Region      string  `json:"region,omitempty"`
	RegionName  string  `json:"regionName,omitempty"`
	Source      string  `json:"source,omitempty"`
	Timezone    string  `json:"timezone,omitempty"`
}

type JourneyPage struct {
	Breadcrumb  []string `json:"breadcrumb,omitempty"`
	Domain      string   `json:"domain,omitempty"`
	Fragment    string   `json:"fragment,omitempty"`
	Hostname    string   `json:"hostname,omitempty"`
	Keywords    string   `json:"keywords,omitempty"`
	Lang        string   `json:"lang,omitempty"`
	Pathname    string   `json:"pathname,omitempty"`
	QueryString string   `json:"queryString,omitempty"`
	Title       string   `json:"title,omitempty"`
	Url         string   `json:"url,omitempty"`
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

type LatestClusterScan struct {
	DateCompleted string                    `json:"dateCompleted,omitempty"`
	Id            string                    `json:"id,omitempty"`
	SelfUri       string                    `json:"selfUri,omitempty"`
	Settings      *ClusterScanGraphSettings `json:"settings,omitempty"`
	Statistics    *ClusterScanStatistics    `json:"statistics,omitempty"`
}

type LineId struct {
	DisplayName string        `json:"displayName,omitempty"`
	Ids         []*LineUserId `json:"ids,omitempty"`
}

type LineUserId struct {
	UserId string `json:"userId,omitempty"`
}

type LinkConfiguration struct {
	UriTemplate string `json:"uriTemplate,omitempty"`
}

type Listing struct {
	Entities    []*CsvSettings `json:"entities,omitempty"`
	NextUri     string         `json:"nextUri,omitempty"`
	PreviousUri string         `json:"previousUri,omitempty"`
	SelfUri     string         `json:"selfUri,omitempty"`
}

type Location struct {
	Coordinates        map[string]any      `json:"coordinates,omitempty"`
	FloorplanId        string              `json:"floorplanId,omitempty"`
	Id                 string              `json:"id,omitempty"`
	LocationDefinition *LocationDefinition `json:"locationDefinition,omitempty"`
	Notes              string              `json:"notes,omitempty"`
}

type LocationAddress struct {
	City        string `json:"city,omitempty"`
	Country     string `json:"country,omitempty"`
	CountryName string `json:"countryName,omitempty"`
	State       string `json:"state,omitempty"`
	Street1     string `json:"street1,omitempty"`
	Street2     string `json:"street2,omitempty"`
	Zipcode     string `json:"zipcode,omitempty"`
}

type LocationAddressVerificationDetails struct {
	DateFinished string `json:"dateFinished,omitempty"`
	DateStarted  string `json:"dateStarted,omitempty"`
	Service      string `json:"service,omitempty"`
	Status       string `json:"status,omitempty"`
}

type LocationDefinition struct {
	Address                    *LocationAddress                    `json:"address,omitempty"`
	AddressStored              bool                                `json:"addressStored,omitempty"`
	AddressVerificationDetails *LocationAddressVerificationDetails `json:"addressVerificationDetails,omitempty"`
	AddressVerified            bool                                `json:"addressVerified,omitempty"`
	ContactUser                *AddressableEntityRef               `json:"contactUser,omitempty"`
	EmergencyNumber            *LocationEmergencyNumber            `json:"emergencyNumber,omitempty"`
	FloorplanImage             []*LocationImage                    `json:"floorplanImage,omitempty"`
	Id                         string                              `json:"id,omitempty"`
	Images                     string                              `json:"images,omitempty"`
	Name                       string                              `json:"name,omitempty"`
	Notes                      string                              `json:"notes,omitempty"`
	Path                       []string                            `json:"path,omitempty"`
	ProfileImage               []*LocationImage                    `json:"profileImage,omitempty"`
	SelfUri                    string                              `json:"selfUri,omitempty"`
	State                      string                              `json:"state,omitempty"`
	Version                    int                                 `json:"version,omitempty"`
}

type LocationEmergencyNumber struct {
	E164   string `json:"e164,omitempty"`
	Number string `json:"number,omitempty"`
	Type   string `json:"type,omitempty"`
}

type LocationImage struct {
	ImageUri   string `json:"imageUri,omitempty"`
	Resolution string `json:"resolution,omitempty"`
}

type MaxLength struct {
	Max int64 `json:"max,omitempty"`
	Min int64 `json:"min,omitempty"`
}

type MediaSummary struct {
	ContactCenter *MediaSummaryDetail `json:"contactCenter,omitempty"`
	Enterprise    *MediaSummaryDetail `json:"enterprise,omitempty"`
}

type MediaSummaryDetail struct {
	Active int `json:"active,omitempty"`
	Acw    int `json:"acw,omitempty"`
}

type MergeContactsRequest struct {
	ContactIds    []string         `json:"contactIds,omitempty"`
	ValueOverride *ExternalContact `json:"valueOverride,omitempty"`
}

type MergeError struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

type MergeInfo struct {
	DateMerged string      `json:"dateMerged,omitempty"`
	Error      *MergeError `json:"error,omitempty"`
	Status     string      `json:"status,omitempty"`
}

type MergeOperation struct {
	ResultingContact *AddressableEntityRef `json:"resultingContact,omitempty"`
	SourceContact    *AddressableEntityRef `json:"sourceContact,omitempty"`
	TargetContact    *AddressableEntityRef `json:"targetContact,omitempty"`
}

type MergeRequest struct {
	SourceContactId string `json:"sourceContactId,omitempty"`
	TargetContactId string `json:"targetContactId,omitempty"`
}

type MinLength struct {
	Max int64 `json:"max,omitempty"`
	Min int64 `json:"min,omitempty"`
}

type NetworkConnectivity struct {
	BluetoothEnabled bool   `json:"bluetoothEnabled,omitempty"`
	Carrier          string `json:"carrier,omitempty"`
	CellularEnabled  bool   `json:"cellularEnabled,omitempty"`
	WifiEnabled      bool   `json:"wifiEnabled,omitempty"`
}

type Note struct {
	CreateDate          string                     `json:"createDate,omitempty"`
	CreatedBy           *User                      `json:"createdBy,omitempty"`
	Division            *WritableStarrableDivision `json:"division,omitempty"`
	EntityId            string                     `json:"entityId,omitempty"`
	EntityType          string                     `json:"entityType,omitempty"`
	ExternalDataSources []*ExternalDataSource      `json:"externalDataSources,omitempty"`
	Id                  string                     `json:"id,omitempty"`
	ModifyDate          string                     `json:"modifyDate,omitempty"`
	NoteText            string                     `json:"noteText,omitempty"`
	SelfUri             string                     `json:"selfUri,omitempty"`
}

type NoteListing struct {
	Entities       []*Note `json:"entities,omitempty"`
	FirstUri       string  `json:"firstUri,omitempty"`
	LastUri        string  `json:"lastUri,omitempty"`
	NextUri        string  `json:"nextUri,omitempty"`
	PageCount      int     `json:"pageCount,omitempty"`
	PageNumber     int     `json:"pageNumber,omitempty"`
	PageSize       int     `json:"pageSize,omitempty"`
	PartialResults bool    `json:"partialResults,omitempty"`
	PreviousUri    string  `json:"previousUri,omitempty"`
	SelfUri        string  `json:"selfUri,omitempty"`
	Total          int64   `json:"total,omitempty"`
}

type NotesExport struct {
	CreatedBy       *DomainEntityRef            `json:"createdBy,omitempty"`
	DateCompletion  string                      `json:"dateCompletion,omitempty"`
	DateCreated     string                      `json:"dateCreated,omitempty"`
	DivisionIds     []string                    `json:"divisionIds,omitempty"`
	DownloadUrl     string                      `json:"downloadUrl,omitempty"`
	Id              string                      `json:"id,omitempty"`
	QueryConditions *NotesExportQueryConditions `json:"queryConditions,omitempty"`
	ResultRowCount  int                         `json:"resultRowCount,omitempty"`
	SelfUri         string                      `json:"selfUri,omitempty"`
	Status          string                      `json:"status,omitempty"`
}

type NotesExportComparisonFieldFilter struct {
	Field string `json:"field,omitempty"`
	Value string `json:"value,omitempty"`
}

type NotesExportFieldFilter struct {
	Field string `json:"field,omitempty"`
	Value string `json:"value,omitempty"`
}

type NotesExportFieldListFilter struct {
	Field  string   `json:"field,omitempty"`
	Values []string `json:"values,omitempty"`
}

type NotesExportFilter struct {
	And []*NotesExportFilter              `json:"and,omitempty"`
	Eq  *NotesExportFieldFilter           `json:"eq,omitempty"`
	Gte *NotesExportComparisonFieldFilter `json:"gte,omitempty"`
	In  *NotesExportFieldListFilter       `json:"in,omitempty"`
	Lte *NotesExportComparisonFieldFilter `json:"lte,omitempty"`
	Not *NotesExportFilter                `json:"not,omitempty"`
	Or  []*NotesExportFilter              `json:"or,omitempty"`
}

type NotesExportListing struct {
	Entities    []*NotesExport `json:"entities,omitempty"`
	NextUri     string         `json:"nextUri,omitempty"`
	PreviousUri string         `json:"previousUri,omitempty"`
	SelfUri     string         `json:"selfUri,omitempty"`
}

type NotesExportQueryConditions struct {
	Filters *NotesExportFilter `json:"filters,omitempty"`
	Limit   int                `json:"limit,omitempty"`
}

type OAuthLastTokenIssued struct {
	DateIssued string `json:"dateIssued,omitempty"`
}

type OrgUser struct {
	AcdAutoAnswer       bool                     `json:"acdAutoAnswer,omitempty"`
	Addresses           []*Contact               `json:"addresses,omitempty"`
	Authorization       *UserAuthorization       `json:"authorization,omitempty"`
	Biography           *Biography               `json:"biography,omitempty"`
	Certifications      []string                 `json:"certifications,omitempty"`
	Chat                *Chat                    `json:"chat,omitempty"`
	ConversationSummary *UserConversationSummary `json:"conversationSummary,omitempty"`
	DateLastLogin       string                   `json:"dateLastLogin,omitempty"`
	DateWelcomeSent     string                   `json:"dateWelcomeSent,omitempty"`
	Department          string                   `json:"department,omitempty"`
	Division            *Division                `json:"division,omitempty"`
	Email               string                   `json:"email,omitempty"`
	EmployerInfo        *EmployerInfo            `json:"employerInfo,omitempty"`
	Geolocation         *Geolocation             `json:"geolocation,omitempty"`
	Groups              []*Group                 `json:"groups,omitempty"`
	Id                  string                   `json:"id,omitempty"`
	Images              []*Image                 `json:"images,omitempty"`
	IntegrationPresence *UserPresence            `json:"integrationPresence,omitempty"`
	LanguagePreference  string                   `json:"languagePreference,omitempty"`
	Languages           []*UserRoutingLanguage   `json:"languages,omitempty"`
	LastTokenIssued     *OAuthLastTokenIssued    `json:"lastTokenIssued,omitempty"`
	Locations           []*Location              `json:"locations,omitempty"`
	Manager             *User                    `json:"manager,omitempty"`
	Name                string                   `json:"name,omitempty"`
	Organization        *Organization            `json:"organization,omitempty"`
	OutOfOffice         *OutOfOffice             `json:"outOfOffice,omitempty"`
	PreferredName       string                   `json:"preferredName,omitempty"`
	Presence            *UserPresence            `json:"presence,omitempty"`
	PrimaryContactInfo  []*Contact               `json:"primaryContactInfo,omitempty"`
	ProfileSkills       []string                 `json:"profileSkills,omitempty"`
	RoutingStatus       *RoutingStatus           `json:"routingStatus,omitempty"`
	Skills              []*UserRoutingSkill      `json:"skills,omitempty"`
	State               string                   `json:"state,omitempty"`
	Station             *UserStations            `json:"station,omitempty"`
	Team                *Team                    `json:"team,omitempty"`
	Title               string                   `json:"title,omitempty"`
	Username            string                   `json:"username,omitempty"`
	Version             int                      `json:"version,omitempty"`
	WorkPlanBidRanks    *WorkPlanBidRanks        `json:"workPlanBidRanks,omitempty"`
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

type OrganizationsExport struct {
	CreatedBy       *DomainEntityRef                    `json:"createdBy,omitempty"`
	DateCompletion  string                              `json:"dateCompletion,omitempty"`
	DateCreated     string                              `json:"dateCreated,omitempty"`
	DivisionIds     []string                            `json:"divisionIds,omitempty"`
	DownloadUrl     string                              `json:"downloadUrl,omitempty"`
	Id              string                              `json:"id,omitempty"`
	QueryConditions *OrganizationsExportQueryConditions `json:"queryConditions,omitempty"`
	ResultRowCount  int                                 `json:"resultRowCount,omitempty"`
	SelfUri         string                              `json:"selfUri,omitempty"`
	Status          string                              `json:"status,omitempty"`
}

type OrganizationsExportComparisonFieldFilter struct {
	Field string `json:"field,omitempty"`
	Value string `json:"value,omitempty"`
}

type OrganizationsExportFieldFilter struct {
	Field string `json:"field,omitempty"`
	Value string `json:"value,omitempty"`
}

type OrganizationsExportFieldListFilter struct {
	Field  string   `json:"field,omitempty"`
	Values []string `json:"values,omitempty"`
}

type OrganizationsExportFilter struct {
	And []*OrganizationsExportFilter              `json:"and,omitempty"`
	Eq  *OrganizationsExportFieldFilter           `json:"eq,omitempty"`
	Gte *OrganizationsExportComparisonFieldFilter `json:"gte,omitempty"`
	In  *OrganizationsExportFieldListFilter       `json:"in,omitempty"`
	Lte *OrganizationsExportComparisonFieldFilter `json:"lte,omitempty"`
	Not *OrganizationsExportFilter                `json:"not,omitempty"`
	Or  []*OrganizationsExportFilter              `json:"or,omitempty"`
}

type OrganizationsExportListing struct {
	Entities    []*OrganizationsExport `json:"entities,omitempty"`
	NextUri     string                 `json:"nextUri,omitempty"`
	PreviousUri string                 `json:"previousUri,omitempty"`
	SelfUri     string                 `json:"selfUri,omitempty"`
}

type OrganizationsExportQueryConditions struct {
	Filters *OrganizationsExportFilter `json:"filters,omitempty"`
	Limit   int                        `json:"limit,omitempty"`
}

type OutOfOffice struct {
	Active     bool   `json:"active,omitempty"`
	EndDate    string `json:"endDate,omitempty"`
	Id         string `json:"id,omitempty"`
	Indefinite bool   `json:"indefinite,omitempty"`
	Name       string `json:"name,omitempty"`
	SelfUri    string `json:"selfUri,omitempty"`
	StartDate  string `json:"startDate,omitempty"`
	User       *User  `json:"user,omitempty"`
}

type OutcomeAchievement struct {
	AchievedDate string           `json:"achievedDate,omitempty"`
	Outcome      *AchievedOutcome `json:"outcome,omitempty"`
}

type PhoneNumber struct {
	AcceptsSMS               bool   `json:"acceptsSMS,omitempty"`
	CountryCode              string `json:"countryCode,omitempty"`
	Display                  string `json:"display,omitempty"`
	E164                     string `json:"e164,omitempty"`
	Extension                int64  `json:"extension,omitempty"`
	NormalizationCountryCode string `json:"normalizationCountryCode,omitempty"`
	UserInput                string `json:"userInput,omitempty"`
}

type PresenceDefinition struct {
	Id             string `json:"id,omitempty"`
	SelfUri        string `json:"selfUri,omitempty"`
	SystemPresence string `json:"systemPresence,omitempty"`
}

type Referrer struct {
	Domain      string `json:"domain,omitempty"`
	Fragment    string `json:"fragment,omitempty"`
	Hostname    string `json:"hostname,omitempty"`
	Keywords    string `json:"keywords,omitempty"`
	Medium      string `json:"medium,omitempty"`
	Name        string `json:"name,omitempty"`
	Pathname    string `json:"pathname,omitempty"`
	QueryString string `json:"queryString,omitempty"`
	Url         string `json:"url,omitempty"`
}

type Relationship struct {
	Division             *WritableStarrableDivision `json:"division,omitempty"`
	ExternalDataSources  []*ExternalDataSource      `json:"externalDataSources,omitempty"`
	ExternalOrganization *ExternalOrganization      `json:"externalOrganization,omitempty"`
	Id                   string                     `json:"id,omitempty"`
	Relationship         string                     `json:"relationship,omitempty"`
	SelfUri              string                     `json:"selfUri,omitempty"`
	User                 *User                      `json:"user,omitempty"`
}

type RelationshipListing struct {
	Entities       []*Relationship `json:"entities,omitempty"`
	FirstUri       string          `json:"firstUri,omitempty"`
	LastUri        string          `json:"lastUri,omitempty"`
	NextUri        string          `json:"nextUri,omitempty"`
	PageCount      int             `json:"pageCount,omitempty"`
	PageNumber     int             `json:"pageNumber,omitempty"`
	PageSize       int             `json:"pageSize,omitempty"`
	PartialResults bool            `json:"partialResults,omitempty"`
	PreviousUri    string          `json:"previousUri,omitempty"`
	SelfUri        string          `json:"selfUri,omitempty"`
	Total          int64           `json:"total,omitempty"`
}

type RelationshipsExport struct {
	CreatedBy       *DomainEntityRef                    `json:"createdBy,omitempty"`
	DateCompletion  string                              `json:"dateCompletion,omitempty"`
	DateCreated     string                              `json:"dateCreated,omitempty"`
	DivisionIds     []string                            `json:"divisionIds,omitempty"`
	DownloadUrl     string                              `json:"downloadUrl,omitempty"`
	Id              string                              `json:"id,omitempty"`
	QueryConditions *RelationshipsExportQueryConditions `json:"queryConditions,omitempty"`
	ResultRowCount  int                                 `json:"resultRowCount,omitempty"`
	SelfUri         string                              `json:"selfUri,omitempty"`
	Status          string                              `json:"status,omitempty"`
}

type RelationshipsExportComparisonFieldFilter struct {
	Field string `json:"field,omitempty"`
	Value string `json:"value,omitempty"`
}

type RelationshipsExportFieldFilter struct {
	Field string `json:"field,omitempty"`
	Value string `json:"value,omitempty"`
}

type RelationshipsExportFieldListFilter struct {
	Field  string   `json:"field,omitempty"`
	Values []string `json:"values,omitempty"`
}

type RelationshipsExportFilter struct {
	And []*RelationshipsExportFilter              `json:"and,omitempty"`
	Eq  *RelationshipsExportFieldFilter           `json:"eq,omitempty"`
	Gte *RelationshipsExportComparisonFieldFilter `json:"gte,omitempty"`
	In  *RelationshipsExportFieldListFilter       `json:"in,omitempty"`
	Lte *RelationshipsExportComparisonFieldFilter `json:"lte,omitempty"`
	Not *RelationshipsExportFilter                `json:"not,omitempty"`
	Or  []*RelationshipsExportFilter              `json:"or,omitempty"`
}

type RelationshipsExportListing struct {
	Entities    []*RelationshipsExport `json:"entities,omitempty"`
	NextUri     string                 `json:"nextUri,omitempty"`
	PreviousUri string                 `json:"previousUri,omitempty"`
	SelfUri     string                 `json:"selfUri,omitempty"`
}

type RelationshipsExportQueryConditions struct {
	Filters *RelationshipsExportFilter `json:"filters,omitempty"`
	Limit   int                        `json:"limit,omitempty"`
}

type ResourceConditionNode struct {
	Conjunction  string                    `json:"conjunction,omitempty"`
	Operands     []*ResourceConditionValue `json:"operands,omitempty"`
	Operator     string                    `json:"operator,omitempty"`
	Terms        []*ResourceConditionNode  `json:"terms,omitempty"`
	VariableName string                    `json:"variableName,omitempty"`
}

type ResourceConditionValue struct {
	Type  string `json:"type,omitempty"`
	Value string `json:"value,omitempty"`
}

type ResourcePermissionPolicy struct {
	ActionSet             []string               `json:"actionSet,omitempty"`
	ActionSetKey          string                 `json:"actionSetKey,omitempty"`
	AllowConditions       bool                   `json:"allowConditions,omitempty"`
	Domain                string                 `json:"domain,omitempty"`
	EntityName            string                 `json:"entityName,omitempty"`
	Id                    string                 `json:"id,omitempty"`
	NamedResources        []string               `json:"namedResources,omitempty"`
	PolicyDescription     string                 `json:"policyDescription,omitempty"`
	PolicyName            string                 `json:"policyName,omitempty"`
	ResourceCondition     string                 `json:"resourceCondition,omitempty"`
	ResourceConditionNode *ResourceConditionNode `json:"resourceConditionNode,omitempty"`
}

type ReverseWhitepagesLookupResult struct {
	Contacts []*ExternalContact `json:"contacts,omitempty"`
}

type RoutingStatus struct {
	StartTime string `json:"startTime,omitempty"`
	Status    string `json:"status,omitempty"`
	UserId    string `json:"userId,omitempty"`
}

type Schema struct {
	Description string   `json:"description,omitempty"`
	Items       *Items   `json:"items,omitempty"`
	Pattern     string   `json:"pattern,omitempty"`
	Title       string   `json:"title,omitempty"`
	Type        []string `json:"type,omitempty"`
}

type SchemaQuantityLimits struct {
	Id                             string `json:"id,omitempty"`
	MaxFieldDescriptionCharacters  int    `json:"maxFieldDescriptionCharacters,omitempty"`
	MaxFieldNameCharacters         int    `json:"maxFieldNameCharacters,omitempty"`
	MaxFieldTitleCharacters        int    `json:"maxFieldTitleCharacters,omitempty"`
	MaxNumberOfFieldsPerOrg        int    `json:"maxNumberOfFieldsPerOrg,omitempty"`
	MaxNumberOfFieldsPerSchema     int    `json:"maxNumberOfFieldsPerSchema,omitempty"`
	MaxNumberOfSchemasPerOrg       int    `json:"maxNumberOfSchemasPerOrg,omitempty"`
	MaxSchemaDescriptionCharacters int    `json:"maxSchemaDescriptionCharacters,omitempty"`
	MaxSchemaNameCharacters        int    `json:"maxSchemaNameCharacters,omitempty"`
	MinFieldDescriptionCharacters  int    `json:"minFieldDescriptionCharacters,omitempty"`
	MinFieldNameCharacters         int    `json:"minFieldNameCharacters,omitempty"`
	MinFieldTitleCharacters        int    `json:"minFieldTitleCharacters,omitempty"`
	MinSchemaDescriptionCharacters int    `json:"minSchemaDescriptionCharacters,omitempty"`
	MinSchemaNameCharacters        int    `json:"minSchemaNameCharacters,omitempty"`
	Name                           string `json:"name,omitempty"`
	SelfUri                        string `json:"selfUri,omitempty"`
}

type SdkLibrary struct {
	Name    string `json:"name,omitempty"`
	Version string `json:"version,omitempty"`
}

type SegmentAssignment struct {
	DateAssigned        string                    `json:"dateAssigned,omitempty"`
	DateForUnassignment string                    `json:"dateForUnassignment,omitempty"`
	ExternalContact     *AddressableEntityRef     `json:"externalContact,omitempty"`
	Segment             *SegmentAssignmentSegment `json:"segment,omitempty"`
	Session             *SegmentAssignmentSession `json:"session,omitempty"`
}

type SegmentAssignmentListing struct {
	Entities []*SegmentAssignment `json:"entities,omitempty"`
}

type SegmentAssignmentSegment struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type SegmentAssignmentSession struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
	Type    string `json:"type,omitempty"`
}

type SegmentAssignments struct {
	Segments []*SegmentForAssignment `json:"segments,omitempty"`
}

type SegmentForAssignment struct {
	Id string `json:"id,omitempty"`
}

type SegmentForUnassignment struct {
	Id string `json:"id,omitempty"`
}

type SegmentUnassignments struct {
	Segments []*SegmentForUnassignment `json:"segments,omitempty"`
}

type Session struct {
	App                    *JourneyApp                  `json:"app,omitempty"`
	AttributeLists         map[string]any               `json:"attributeLists,omitempty"`
	Attributes             map[string]any               `json:"attributes,omitempty"`
	Authenticated          bool                         `json:"authenticated,omitempty"`
	AwayDate               string                       `json:"awayDate,omitempty"`
	Browser                *Browser                     `json:"browser,omitempty"`
	CaseAssociations       []*JourneyCaseAssociation    `json:"caseAssociations,omitempty"`
	CaseEntity             *AddressableEntityRef        `json:"caseEntity,omitempty"`
	CaseReference          string                       `json:"caseReference,omitempty"`
	CaseStatus             string                       `json:"caseStatus,omitempty"`
	Conversation           *AddressableEntityRef        `json:"conversation,omitempty"`
	ConversationChannels   []*ConversationChannel       `json:"conversationChannels,omitempty"`
	ConversationSubject    string                       `json:"conversationSubject,omitempty"`
	CreatedDate            string                       `json:"createdDate,omitempty"`
	CustomerId             string                       `json:"customerId,omitempty"`
	CustomerIdType         string                       `json:"customerIdType,omitempty"`
	Device                 *Device                      `json:"device,omitempty"`
	DivisionIds            []string                     `json:"divisionIds,omitempty"`
	DurationInSeconds      int                          `json:"durationInSeconds,omitempty"`
	EndedDate              string                       `json:"endedDate,omitempty"`
	EventCount             int                          `json:"eventCount,omitempty"`
	ExternalContact        *AddressableEntityRef        `json:"externalContact,omitempty"`
	ExternalId             string                       `json:"externalId,omitempty"`
	ExternalUrl            string                       `json:"externalUrl,omitempty"`
	Geolocation            *JourneyGeolocation          `json:"geolocation,omitempty"`
	Id                     string                       `json:"id,omitempty"`
	IdleDate               string                       `json:"idleDate,omitempty"`
	IpAddress              string                       `json:"ipAddress,omitempty"`
	IpOrganization         string                       `json:"ipOrganization,omitempty"`
	LastAcdOutcome         string                       `json:"lastAcdOutcome,omitempty"`
	LastConnectedQueue     *ConnectedQueue              `json:"lastConnectedQueue,omitempty"`
	LastConnectedUser      *ConnectedUser               `json:"lastConnectedUser,omitempty"`
	LastEvent              *SessionLastEvent            `json:"lastEvent,omitempty"`
	LastPage               *JourneyPage                 `json:"lastPage,omitempty"`
	LastScreen             string                       `json:"lastScreen,omitempty"`
	LastUserDisconnectType string                       `json:"lastUserDisconnectType,omitempty"`
	LastUserDisposition    *ConversationUserDisposition `json:"lastUserDisposition,omitempty"`
	MktCampaign            *JourneyCampaign             `json:"mktCampaign,omitempty"`
	NetworkConnectivity    *NetworkConnectivity         `json:"networkConnectivity,omitempty"`
	OriginatingDirection   string                       `json:"originatingDirection,omitempty"`
	OutcomeAchievements    []*OutcomeAchievement        `json:"outcomeAchievements,omitempty"`
	PageviewCount          int                          `json:"pageviewCount,omitempty"`
	Referrer               *Referrer                    `json:"referrer,omitempty"`
	ScreenviewCount        int                          `json:"screenviewCount,omitempty"`
	SdkLibrary             *SdkLibrary                  `json:"sdkLibrary,omitempty"`
	SearchTerms            []string                     `json:"searchTerms,omitempty"`
	SegmentAssignments     []*SessionSegmentAssignment  `json:"segmentAssignments,omitempty"`
	SelfUri                string                       `json:"selfUri,omitempty"`
	ShortId                string                       `json:"shortId,omitempty"`
	Type                   string                       `json:"type,omitempty"`
	UserAgentString        string                       `json:"userAgentString,omitempty"`
}

type SessionLastEvent struct {
	CreatedDate string `json:"createdDate,omitempty"`
	EventName   string `json:"eventName,omitempty"`
	Id          string `json:"id,omitempty"`
}

type SessionListing struct {
	Entities    []*Session `json:"entities,omitempty"`
	NextUri     string     `json:"nextUri,omitempty"`
	PreviousUri string     `json:"previousUri,omitempty"`
	SelfUri     string     `json:"selfUri,omitempty"`
}

type SessionSegmentAssignment struct {
	AssignedDate string           `json:"assignedDate,omitempty"`
	Segment      *AssignedSegment `json:"segment,omitempty"`
}

type StarrableDivision struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type Team struct {
	DateCreated  string            `json:"dateCreated,omitempty"`
	DateModified string            `json:"dateModified,omitempty"`
	Description  string            `json:"description,omitempty"`
	Division     *WritableDivision `json:"division,omitempty"`
	Id           string            `json:"id,omitempty"`
	MemberCount  int64             `json:"memberCount,omitempty"`
	Name         string            `json:"name,omitempty"`
	SelfUri      string            `json:"selfUri,omitempty"`
}

type Ticker struct {
	Exchange string `json:"exchange,omitempty"`
	Symbol   string `json:"symbol,omitempty"`
}

type TrusteeAuthorization struct {
	Permissions []string `json:"permissions,omitempty"`
}

type Trustor struct {
	Authorization *TrusteeAuthorization `json:"authorization,omitempty"`
	CreatedBy     *OrgUser              `json:"createdBy,omitempty"`
	DateCreated   string                `json:"dateCreated,omitempty"`
	Enabled       bool                  `json:"enabled,omitempty"`
	Id            string                `json:"id,omitempty"`
	Organization  *Organization         `json:"organization,omitempty"`
	SelfUri       string                `json:"selfUri,omitempty"`
}

type TwitterId struct {
	Id         string `json:"id,omitempty"`
	Name       string `json:"name,omitempty"`
	ProfileUrl string `json:"profileUrl,omitempty"`
	ScreenName string `json:"screenName,omitempty"`
	Verified   bool   `json:"verified,omitempty"`
}

type UnprocessedSegmentAssignments struct {
	Assign   *SegmentAssignments   `json:"assign,omitempty"`
	Count    int                   `json:"count,omitempty"`
	Unassign *SegmentUnassignments `json:"unassign,omitempty"`
}

type UpdateSegmentAssignmentRequest struct {
	Assign   *SegmentAssignments   `json:"assign,omitempty"`
	Unassign *SegmentUnassignments `json:"unassign,omitempty"`
}

type UpdateSegmentAssignmentResponse struct {
	UnprocessedItems *UnprocessedSegmentAssignments `json:"unprocessedItems,omitempty"`
}

type User struct {
	AcdAutoAnswer       bool                     `json:"acdAutoAnswer,omitempty"`
	Addresses           []*Contact               `json:"addresses,omitempty"`
	Authorization       *UserAuthorization       `json:"authorization,omitempty"`
	Biography           *Biography               `json:"biography,omitempty"`
	Certifications      []string                 `json:"certifications,omitempty"`
	Chat                *Chat                    `json:"chat,omitempty"`
	ConversationSummary *UserConversationSummary `json:"conversationSummary,omitempty"`
	DateLastLogin       string                   `json:"dateLastLogin,omitempty"`
	DateWelcomeSent     string                   `json:"dateWelcomeSent,omitempty"`
	Department          string                   `json:"department,omitempty"`
	Division            *Division                `json:"division,omitempty"`
	Email               string                   `json:"email,omitempty"`
	EmployerInfo        *EmployerInfo            `json:"employerInfo,omitempty"`
	Geolocation         *Geolocation             `json:"geolocation,omitempty"`
	Groups              []*Group                 `json:"groups,omitempty"`
	Id                  string                   `json:"id,omitempty"`
	Images              []*Image                 `json:"images,omitempty"`
	IntegrationPresence *UserPresence            `json:"integrationPresence,omitempty"`
	LanguagePreference  string                   `json:"languagePreference,omitempty"`
	Languages           []*UserRoutingLanguage   `json:"languages,omitempty"`
	LastTokenIssued     *OAuthLastTokenIssued    `json:"lastTokenIssued,omitempty"`
	Locations           []*Location              `json:"locations,omitempty"`
	Manager             *User                    `json:"manager,omitempty"`
	Name                string                   `json:"name,omitempty"`
	OutOfOffice         *OutOfOffice             `json:"outOfOffice,omitempty"`
	PreferredName       string                   `json:"preferredName,omitempty"`
	Presence            *UserPresence            `json:"presence,omitempty"`
	PrimaryContactInfo  []*Contact               `json:"primaryContactInfo,omitempty"`
	ProfileSkills       []string                 `json:"profileSkills,omitempty"`
	RoutingStatus       *RoutingStatus           `json:"routingStatus,omitempty"`
	SelfUri             string                   `json:"selfUri,omitempty"`
	Skills              []*UserRoutingSkill      `json:"skills,omitempty"`
	State               string                   `json:"state,omitempty"`
	Station             *UserStations            `json:"station,omitempty"`
	Team                *Team                    `json:"team,omitempty"`
	Title               string                   `json:"title,omitempty"`
	Username            string                   `json:"username,omitempty"`
	Version             int                      `json:"version,omitempty"`
	WorkPlanBidRanks    *WorkPlanBidRanks        `json:"workPlanBidRanks,omitempty"`
}

type UserAuthorization struct {
	PermissionPolicies []*ResourcePermissionPolicy `json:"permissionPolicies,omitempty"`
	Permissions        []string                    `json:"permissions,omitempty"`
	Roles              []*DomainRole               `json:"roles,omitempty"`
	UnusedRoles        []*DomainRole               `json:"unusedRoles,omitempty"`
}

type UserConversationSummary struct {
	Call             *MediaSummary `json:"call,omitempty"`
	Callback         *MediaSummary `json:"callback,omitempty"`
	Chat             *MediaSummary `json:"chat,omitempty"`
	Email            *MediaSummary `json:"email,omitempty"`
	Message          *MediaSummary `json:"message,omitempty"`
	SocialExpression *MediaSummary `json:"socialExpression,omitempty"`
	UserId           string        `json:"userId,omitempty"`
	Video            *MediaSummary `json:"video,omitempty"`
}

type UserPresence struct {
	FuturePresenceDefinition *PresenceDefinition `json:"futurePresenceDefinition,omitempty"`
	Id                       string              `json:"id,omitempty"`
	Message                  string              `json:"message,omitempty"`
	ModifiedDate             string              `json:"modifiedDate,omitempty"`
	Name                     string              `json:"name,omitempty"`
	PresenceDefinition       *PresenceDefinition `json:"presenceDefinition,omitempty"`
	Primary                  bool                `json:"primary,omitempty"`
	SelfUri                  string              `json:"selfUri,omitempty"`
	Source                   string              `json:"source,omitempty"`
	SourceId                 string              `json:"sourceId,omitempty"`
}

type UserRoutingLanguage struct {
	Id          string  `json:"id,omitempty"`
	LanguageUri string  `json:"languageUri,omitempty"`
	Name        string  `json:"name,omitempty"`
	Proficiency float64 `json:"proficiency,omitempty"`
	SelfUri     string  `json:"selfUri,omitempty"`
	State       string  `json:"state,omitempty"`
}

type UserRoutingSkill struct {
	Id          string  `json:"id,omitempty"`
	Name        string  `json:"name,omitempty"`
	Proficiency float64 `json:"proficiency,omitempty"`
	SelfUri     string  `json:"selfUri,omitempty"`
	SkillUri    string  `json:"skillUri,omitempty"`
	State       string  `json:"state,omitempty"`
}

type UserStation struct {
	AssociatedDate        string         `json:"associatedDate,omitempty"`
	AssociatedUser        *User          `json:"associatedUser,omitempty"`
	DefaultUser           *User          `json:"defaultUser,omitempty"`
	Id                    string         `json:"id,omitempty"`
	Name                  string         `json:"name,omitempty"`
	ProviderInfo          map[string]any `json:"providerInfo,omitempty"`
	Type                  string         `json:"type,omitempty"`
	WebRtcCallAppearances int            `json:"webRtcCallAppearances,omitempty"`
}

type UserStations struct {
	AssociatedStation     *UserStation `json:"associatedStation,omitempty"`
	DefaultStation        *UserStation `json:"defaultStation,omitempty"`
	EffectiveStation      *UserStation `json:"effectiveStation,omitempty"`
	LastAssociatedStation *UserStation `json:"lastAssociatedStation,omitempty"`
}

type ValidationError struct {
	LineNumber int64  `json:"lineNumber,omitempty"`
	Message    string `json:"message,omitempty"`
}

type ValidationLimits struct {
	MaxItems  *MaxLength `json:"maxItems,omitempty"`
	MaxLength *MaxLength `json:"maxLength,omitempty"`
	Maximum   *MaxLength `json:"maximum,omitempty"`
	MinItems  *MinLength `json:"minItems,omitempty"`
	MinLength *MinLength `json:"minLength,omitempty"`
	Minimum   *MinLength `json:"minimum,omitempty"`
}

type ValidationResult struct {
	Errors            []*ValidationError `json:"errors,omitempty"`
	FileEncodingValid bool               `json:"fileEncodingValid,omitempty"`
	SeparatorValid    bool               `json:"separatorValid,omitempty"`
}

type Void struct {
}

type WhatsAppBusinessScopedId struct {
	Bsuid       string `json:"bsuid,omitempty"`
	Parent      bool   `json:"parent,omitempty"`
	PortfolioId string `json:"portfolioId,omitempty"`
}

type WhatsAppId struct {
	DisplayName               string                      `json:"displayName,omitempty"`
	PhoneNumber               *PhoneNumber                `json:"phoneNumber,omitempty"`
	Username                  string                      `json:"username,omitempty"`
	WhatsAppBusinessScopedIds []*WhatsAppBusinessScopedId `json:"whatsAppBusinessScopedIds,omitempty"`
}

type WorkPlanBidRanks struct {
	BiddingTieBreaker          string `json:"biddingTieBreaker,omitempty"`
	Id                         string `json:"id,omitempty"`
	SelfUri                    string `json:"selfUri,omitempty"`
	WorkPlanBiddingPerformance int    `json:"workPlanBiddingPerformance,omitempty"`
}

type WritableDivision struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WritableStarrableDivision struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}
