package businessrules

type AddressableEntityRef struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type BulkAddDecisionTableRowsRequest struct {
	Rows []*CreateDecisionTableRowRequest `json:"rows"`
}

type BulkAddDecisionTableRowsResponse struct {
	Rows         []*DecisionTableRow `json:"rows"`
	TotalCreated int                 `json:"totalCreated"`
}

type BulkDeleteDecisionTableRowsRequest struct {
	RowIds []string `json:"rowIds"`
}

type BulkUpdateDecisionTableRowsRequest struct {
	Rows []*Row `json:"rows"`
}

type BulkUpdateDecisionTableRowsResponse struct {
	Rows         []*DecisionTableRow `json:"rows"`
	TotalUpdated int                 `json:"totalUpdated"`
}

type BusinessRulesDataSchema struct {
	AppliesTo   []string            `json:"appliesTo,omitempty"`
	CreatedBy   *DomainEntityRef    `json:"createdBy,omitempty"`
	DateCreated *string             `json:"dateCreated,omitempty"`
	Enabled     *bool               `json:"enabled,omitempty"`
	Id          *string             `json:"id,omitempty"`
	JsonSchema  *JsonSchemaDocument `json:"jsonSchema"`
	Name        *string             `json:"name,omitempty"`
	SelfUri     *string             `json:"selfUri,omitempty"`
	Version     int                 `json:"version"`
}

type BusinessRulesDataSchemaListing struct {
	Entities    []*BusinessRulesDataSchema `json:"entities,omitempty"`
	NextUri     *string                    `json:"nextUri,omitempty"`
	PreviousUri *string                    `json:"previousUri,omitempty"`
	SelfUri     *string                    `json:"selfUri,omitempty"`
}

type BusinessRulesParentSchemaRef struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
	Version *int    `json:"version,omitempty"`
}

type BusinessRulesSchemaCreateRequest struct {
	JsonSchema *JsonSchemaWithDefinitions `json:"jsonSchema"`
}

type BusinessRulesSchemaUpdateRequest struct {
	Enabled    *bool                      `json:"enabled,omitempty"`
	JsonSchema *JsonSchemaWithDefinitions `json:"jsonSchema"`
	Version    int                        `json:"version"`
}

type Contractual struct {
	Contractual       *Contractual `json:"contractual,omitempty"`
	SchemaPropertyKey string       `json:"schemaPropertyKey"`
}

type CopyDecisionTableRequest struct {
	Description *string `json:"description,omitempty"`
	Name        string  `json:"name"`
}

type Coretype struct {
	Current              *bool                 `json:"current,omitempty"`
	DateCreated          *string               `json:"dateCreated,omitempty"`
	Id                   *string               `json:"id,omitempty"`
	ItemValidationFields []string              `json:"itemValidationFields,omitempty"`
	ItemValidationLimits *ItemValidationLimits `json:"itemValidationLimits,omitempty"`
	Name                 *string               `json:"name,omitempty"`
	Schema               *Schema               `json:"schema,omitempty"`
	SelfUri              *string               `json:"selfUri,omitempty"`
	ValidationFields     []string              `json:"validationFields,omitempty"`
	ValidationLimits     *ValidationLimits     `json:"validationLimits,omitempty"`
	Version              *int                  `json:"version,omitempty"`
}

type CoretypeListing struct {
	Entities []*Coretype `json:"entities,omitempty"`
	SelfUri  *string     `json:"selfUri,omitempty"`
	Total    *int64      `json:"total,omitempty"`
}

type CreateDecisionTableColumnsRequest struct {
	Inputs  []*DecisionTableInputColumnRequest  `json:"inputs"`
	Outputs []*DecisionTableOutputColumnRequest `json:"outputs"`
}

type CreateDecisionTableImportJobRequest struct {
	FileName   string `json:"fileName"`
	ImportMode string `json:"importMode"`
}

type CreateDecisionTableRequest struct {
	Columns     *CreateDecisionTableColumnsRequest `json:"columns"`
	Description *string                            `json:"description,omitempty"`
	DivisionId  string                             `json:"divisionId"`
	Name        string                             `json:"name"`
	SchemaId    string                             `json:"schemaId"`
}

type CreateDecisionTableRowRequest struct {
	Inputs   map[string]*DecisionTableRowParameterValue `json:"inputs"`
	Outputs  map[string]*DecisionTableRowParameterValue `json:"outputs"`
	RowIndex *int                                       `json:"rowIndex,omitempty"`
}

type CreateDecisionTableSnapshotRequest struct {
	Notes        *string `json:"notes,omitempty"`
	SnapshotName string  `json:"snapshotName"`
}

type CreateDecisionTableVersionRequest struct {
	SourceVersion *int `json:"sourceVersion,omitempty"`
}

type DecisionTable struct {
	Columns             *DecisionTableColumns       `json:"columns,omitempty"`
	DateCreated         *string                     `json:"dateCreated,omitempty"`
	DateModified        *string                     `json:"dateModified,omitempty"`
	DatePublished       *string                     `json:"datePublished,omitempty"`
	Description         *string                     `json:"description,omitempty"`
	Division            *Division                   `json:"division,omitempty"`
	Id                  *string                     `json:"id,omitempty"`
	Latest              *DecisionTableVersionEntity `json:"latest,omitempty"`
	LatestVersionStatus *string                     `json:"latestVersionStatus,omitempty"`
	Name                *string                     `json:"name,omitempty"`
	Published           *DecisionTableVersionEntity `json:"published,omitempty"`
	PublishedContract   *DecisionTableContract      `json:"publishedContract,omitempty"`
	SelfUri             *string                     `json:"selfUri,omitempty"`
	SnapshotCount       *int                        `json:"snapshotCount,omitempty"`
}

type DecisionTableColumnDefaultRowValue struct {
	Special *string  `json:"special,omitempty"`
	Value   *string  `json:"value,omitempty"`
	Values  []string `json:"values,omitempty"`
}

type DecisionTableColumns struct {
	Inputs  []*DecisionTableInputColumn  `json:"inputs,omitempty"`
	Outputs []*DecisionTableOutputColumn `json:"outputs,omitempty"`
}

type DecisionTableContract struct {
	ExecutionInputSchema  *JsonSchemaDocument           `json:"executionInputSchema,omitempty"`
	ExecutionOutputSchema *JsonSchemaDocument           `json:"executionOutputSchema,omitempty"`
	ParentSchema          *BusinessRulesParentSchemaRef `json:"parentSchema,omitempty"`
	RowAuthoringSchema    *JsonSchemaDocument           `json:"rowAuthoringSchema,omitempty"`
}

type DecisionTableExecutionRequest struct {
	Inputs map[string]map[string]any `json:"inputs"`
}

type DecisionTableExecutionResponse struct {
	RowExecutionOutputs []*DecisionTableRowExecutionOutput `json:"rowExecutionOutputs,omitempty"`
	Table               *DecisionTableVersionEntity        `json:"table,omitempty"`
	TopMatchRows        []*DecisionTableRowEntityRef       `json:"topMatchRows,omitempty"`
	TotalMatchRowCount  *int                               `json:"totalMatchRowCount,omitempty"`
}

type DecisionTableExportJob struct {
	CreatedBy           *AddressableEntityRef        `json:"createdBy,omitempty"`
	DateCreated         *string                      `json:"dateCreated,omitempty"`
	DateDownloadExpires *string                      `json:"dateDownloadExpires,omitempty"`
	DateModified        *string                      `json:"dateModified,omitempty"`
	Download            *AddressableEntityRef        `json:"download,omitempty"`
	Error               *DecisionTableExportJobError `json:"error,omitempty"`
	ExportType          *string                      `json:"exportType,omitempty"`
	FileName            *string                      `json:"fileName,omitempty"`
	Format              *string                      `json:"format,omitempty"`
	Id                  *string                      `json:"id,omitempty"`
	RowsExported        *int                         `json:"rowsExported,omitempty"`
	SelfUri             *string                      `json:"selfUri,omitempty"`
	Status              *string                      `json:"status,omitempty"`
	TableVersion        *int                         `json:"tableVersion,omitempty"`
	TotalRows           *int                         `json:"totalRows,omitempty"`
}

type DecisionTableExportJobError struct {
	ErrorCode         *string                            `json:"errorCode,omitempty"`
	ErrorMessage      *string                            `json:"errorMessage,omitempty"`
	MessageParams     map[string]string                  `json:"messageParams,omitempty"`
	MessageWithParams *string                            `json:"messageWithParams,omitempty"`
	ValidationErrors  []*DecisionTableJobValidationError `json:"validationErrors,omitempty"`
}

type DecisionTableExportJobListing struct {
	Entities    []*DecisionTableExportJob `json:"entities,omitempty"`
	NextUri     *string                   `json:"nextUri,omitempty"`
	PreviousUri *string                   `json:"previousUri,omitempty"`
	SelfUri     *string                   `json:"selfUri,omitempty"`
}

type DecisionTableExportJobRequest struct {
	ExportType   string `json:"exportType"`
	Format       string `json:"format"`
	TableVersion *int   `json:"tableVersion,omitempty"`
}

type DecisionTableImportJob struct {
	CreatedBy     *AddressableEntityRef          `json:"createdBy,omitempty"`
	DateCompleted *string                        `json:"dateCompleted,omitempty"`
	DateCreated   *string                        `json:"dateCreated,omitempty"`
	DateExpires   *string                        `json:"dateExpires,omitempty"`
	DateModified  *string                        `json:"dateModified,omitempty"`
	Error         *DecisionTableImportJobError   `json:"error,omitempty"`
	FileName      *string                        `json:"fileName,omitempty"`
	Id            *string                        `json:"id,omitempty"`
	ImportMode    string                         `json:"importMode"`
	RowMetrics    *DecisionTableImportRowMetrics `json:"rowMetrics,omitempty"`
	SelfUri       *string                        `json:"selfUri,omitempty"`
	Status        string                         `json:"status"`
	TableVersion  *int                           `json:"tableVersion,omitempty"`
	UploadHeaders map[string]string              `json:"uploadHeaders,omitempty"`
	UploadUrl     *string                        `json:"uploadUrl,omitempty"`
}

type DecisionTableImportJobError struct {
	ErrorCode         *string                            `json:"errorCode,omitempty"`
	ErrorMessage      *string                            `json:"errorMessage,omitempty"`
	MessageParams     map[string]string                  `json:"messageParams,omitempty"`
	MessageWithParams *string                            `json:"messageWithParams,omitempty"`
	ValidationErrors  []*DecisionTableJobValidationError `json:"validationErrors,omitempty"`
}

type DecisionTableImportJobListing struct {
	Entities    []*DecisionTableImportJob `json:"entities,omitempty"`
	NextUri     *string                   `json:"nextUri,omitempty"`
	PreviousUri *string                   `json:"previousUri,omitempty"`
	SelfUri     *string                   `json:"selfUri,omitempty"`
}

type DecisionTableImportRowMetrics struct {
	RowCreateFailed *int `json:"rowCreateFailed,omitempty"`
	RowDeleteFailed *int `json:"rowDeleteFailed,omitempty"`
	RowParseFailed  *int `json:"rowParseFailed,omitempty"`
	RowUpdateFailed *int `json:"rowUpdateFailed,omitempty"`
	RowsCreated     *int `json:"rowsCreated,omitempty"`
	RowsDeleted     *int `json:"rowsDeleted,omitempty"`
	RowsParsed      *int `json:"rowsParsed,omitempty"`
	RowsUpdated     *int `json:"rowsUpdated,omitempty"`
	TotalRows       *int `json:"totalRows,omitempty"`
}

type DecisionTableInputColumn struct {
	DefaultsTo *DecisionTableColumnDefaultRowValue `json:"defaultsTo,omitempty"`
	Expression *DecisionTableInputColumnExpression `json:"expression"`
	Id         *string                             `json:"id,omitempty"`
}

type DecisionTableInputColumnExpression struct {
	Comparator  string       `json:"comparator"`
	Contractual *Contractual `json:"contractual"`
}

type DecisionTableInputColumnRequest struct {
	DefaultsTo *DecisionTableColumnDefaultRowValue `json:"defaultsTo,omitempty"`
	Expression *DecisionTableInputColumnExpression `json:"expression"`
}

type DecisionTableJobValidationError struct {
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
	RowNumber         *int              `json:"rowNumber,omitempty"`
	Status            *int              `json:"status,omitempty"`
}

type DecisionTableListing struct {
	Entities    []*DecisionTable `json:"entities,omitempty"`
	NextUri     *string          `json:"nextUri,omitempty"`
	PreviousUri *string          `json:"previousUri,omitempty"`
	SelfUri     *string          `json:"selfUri,omitempty"`
}

type DecisionTableOutputColumn struct {
	DefaultsTo *DecisionTableColumnDefaultRowValue `json:"defaultsTo,omitempty"`
	Id         *string                             `json:"id,omitempty"`
	Value      *OutputValue                        `json:"value"`
}

type DecisionTableOutputColumnRequest struct {
	DefaultsTo *DecisionTableColumnDefaultRowValue `json:"defaultsTo,omitempty"`
	Value      *OutputValue                        `json:"value"`
}

type DecisionTableRow struct {
	DateCreated  *string                                    `json:"dateCreated,omitempty"`
	DateModified *string                                    `json:"dateModified,omitempty"`
	Id           *string                                    `json:"id,omitempty"`
	Inputs       map[string]*DecisionTableRowParameterValue `json:"inputs,omitempty"`
	Outputs      map[string]*DecisionTableRowParameterValue `json:"outputs,omitempty"`
	RowIndex     *int                                       `json:"rowIndex,omitempty"`
	SelfUri      *string                                    `json:"selfUri,omitempty"`
	Table        *DecisionTableVersionEntity                `json:"table"`
}

type DecisionTableRowEntityRef struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type DecisionTableRowExecutionOutput struct {
	Outputs  map[string]map[string]any `json:"outputs"`
	RowId    string                    `json:"rowId"`
	RowIndex int                       `json:"rowIndex"`
}

type DecisionTableRowListing struct {
	Entities    []*DecisionTableRow `json:"entities,omitempty"`
	FirstUri    *string             `json:"firstUri,omitempty"`
	LastUri     *string             `json:"lastUri,omitempty"`
	NextUri     *string             `json:"nextUri,omitempty"`
	PageCount   *int                `json:"pageCount,omitempty"`
	PageNumber  *int                `json:"pageNumber,omitempty"`
	PageSize    *int                `json:"pageSize,omitempty"`
	PreviousUri *string             `json:"previousUri,omitempty"`
	SelfUri     *string             `json:"selfUri,omitempty"`
	Total       *int64              `json:"total,omitempty"`
}

type DecisionTableRowParameterValue struct {
	Literal *Literal `json:"literal,omitempty"`
}

type DecisionTableSnapshot struct {
	CreatedBy   *AddressableEntityRef `json:"createdBy,omitempty"`
	DateCreated *string               `json:"dateCreated,omitempty"`
	Name        *string               `json:"name,omitempty"`
	Notes       *string               `json:"notes,omitempty"`
}

type DecisionTableVersion struct {
	Columns        *DecisionTableColumns  `json:"columns,omitempty"`
	Contract       *DecisionTableContract `json:"contract,omitempty"`
	CreatedBy      *AddressableEntityRef  `json:"createdBy,omitempty"`
	DateCreated    *string                `json:"dateCreated,omitempty"`
	DateModified   *string                `json:"dateModified,omitempty"`
	DatePublished  *string                `json:"datePublished,omitempty"`
	Description    *string                `json:"description,omitempty"`
	Division       *Division              `json:"division,omitempty"`
	Id             *string                `json:"id,omitempty"`
	Name           *string                `json:"name,omitempty"`
	PublishedBy    *AddressableEntityRef  `json:"publishedBy,omitempty"`
	RollbackReason *string                `json:"rollbackReason,omitempty"`
	RowCount       *int                   `json:"rowCount,omitempty"`
	RowsUri        *string                `json:"rowsUri,omitempty"`
	SelfUri        *string                `json:"selfUri,omitempty"`
	Snapshot       *DecisionTableSnapshot `json:"snapshot,omitempty"`
	Status         *string                `json:"status,omitempty"`
	Version        *int                   `json:"version,omitempty"`
}

type DecisionTableVersionEntity struct {
	Division *Division `json:"division,omitempty"`
	Id       *string   `json:"id,omitempty"`
	Name     *string   `json:"name,omitempty"`
	SelfUri  *string   `json:"selfUri,omitempty"`
	Version  *int      `json:"version,omitempty"`
}

type DecisionTableVersionListing struct {
	Entities    []*DecisionTableVersion `json:"entities,omitempty"`
	NextUri     *string                 `json:"nextUri,omitempty"`
	PreviousUri *string                 `json:"previousUri,omitempty"`
	SelfUri     *string                 `json:"selfUri,omitempty"`
}

type Definition struct {
	Description *string  `json:"description,omitempty"`
	Items       *Items   `json:"items,omitempty"`
	Name        *string  `json:"name,omitempty"`
	Pattern     *string  `json:"pattern,omitempty"`
	SelfUri     *string  `json:"selfUri,omitempty"`
	Title       *string  `json:"title,omitempty"`
	Type        []string `json:"type,omitempty"`
}

type Detail struct {
	EntityId   *string `json:"entityId,omitempty"`
	EntityName *string `json:"entityName,omitempty"`
	ErrorCode  *string `json:"errorCode,omitempty"`
	FieldName  *string `json:"fieldName,omitempty"`
}

type Division struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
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

type ItemValidationLimits struct {
	MaxLength *MaxLength `json:"maxLength"`
	MinLength *MinLength `json:"minLength"`
}

type Items struct {
	Pattern *string `json:"pattern,omitempty"`
	Type    *string `json:"type,omitempty"`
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

type JsonSchemaWithDefinitions struct {
	AdditionalProperties map[string]any            `json:"additionalProperties,omitempty"`
	Definitions          map[string]*Definition    `json:"definitions,omitempty"`
	Description          *string                   `json:"description,omitempty"`
	Id                   *string                   `json:"id,omitempty"`
	Properties           map[string]map[string]any `json:"properties,omitempty"`
	Required             []string                  `json:"required,omitempty"`
	Schema               *string                   `json:"$schema,omitempty"`
	Title                *string                   `json:"title,omitempty"`
	Type                 *string                   `json:"type,omitempty"`
}

type Limit struct {
	Key       *string `json:"key,omitempty"`
	Namespace *string `json:"namespace,omitempty"`
	Value     *int64  `json:"value,omitempty"`
}

type Literal struct {
	Boolean  *bool    `json:"boolean,omitempty"`
	Date     *string  `json:"date,omitempty"`
	Datetime *string  `json:"datetime,omitempty"`
	Integer  *int64   `json:"integer,omitempty"`
	Number   *float64 `json:"number,omitempty"`
	Special  *string  `json:"special,omitempty"`
	String   *string  `json:"string,omitempty"`
	Strings  []string `json:"strings,omitempty"`
}

type MaxLength struct {
	Max int64 `json:"max"`
	Min int64 `json:"min"`
}

type MinLength struct {
	Max int64 `json:"max"`
	Min int64 `json:"min"`
}

type OutputValue struct {
	Properties        []*OutputValue `json:"properties,omitempty"`
	SchemaPropertyKey string         `json:"schemaPropertyKey"`
}

type PutDecisionTableRowRequest struct {
	Inputs  map[string]*DecisionTableRowParameterValue `json:"inputs,omitempty"`
	Outputs map[string]*DecisionTableRowParameterValue `json:"outputs,omitempty"`
}

type RollbackDecisionTableVersionRequest struct {
	RollbackReason *string `json:"rollbackReason,omitempty"`
}

type Row struct {
	Inputs  map[string]*DecisionTableRowParameterValue `json:"inputs"`
	Outputs map[string]*DecisionTableRowParameterValue `json:"outputs"`
	RowId   string                                     `json:"rowId"`
}

type RowSearchFilter struct {
	Predicates []*RowSearchPredicate `json:"predicates"`
}

type RowSearchPredicate struct {
	ColumnId string  `json:"columnId"`
	Operator string  `json:"operator"`
	Special  *string `json:"special,omitempty"`
	Value    *string `json:"value,omitempty"`
}

type Schema struct {
	Description *string  `json:"description,omitempty"`
	Items       *Items   `json:"items,omitempty"`
	Pattern     *string  `json:"pattern,omitempty"`
	Title       *string  `json:"title,omitempty"`
	Type        []string `json:"type,omitempty"`
}

type SearchDecisionTableRowsRequest struct {
	Filter *RowSearchFilter `json:"filter"`
}

type UpdateDecisionTableColumnsRequest struct {
	Inputs  []*DecisionTableInputColumnRequest  `json:"inputs,omitempty"`
	Outputs []*DecisionTableOutputColumnRequest `json:"outputs,omitempty"`
}

type UpdateDecisionTableImportJobRequest struct {
	Status string `json:"status"`
}

type UpdateDecisionTableRequest struct {
	Columns     *UpdateDecisionTableColumnsRequest `json:"columns,omitempty"`
	Description *string                            `json:"description,omitempty"`
	Name        *string                            `json:"name,omitempty"`
}

type UpdateDecisionTableVersionRequest struct {
	RowIndexUpdate *UpdateRowIndexRequest `json:"rowIndexUpdate,omitempty"`
}

type UpdateRowIndexRequest struct {
	RowId    string `json:"rowId"`
	RowIndex int    `json:"rowIndex"`
}

type ValidationLimits struct {
	MaxItems  *MaxLength `json:"maxItems,omitempty"`
	MaxLength *MaxLength `json:"maxLength,omitempty"`
	Maximum   *MaxLength `json:"maximum,omitempty"`
	MinItems  *MinLength `json:"minItems,omitempty"`
	MinLength *MinLength `json:"minLength,omitempty"`
	Minimum   *MinLength `json:"minimum,omitempty"`
}
