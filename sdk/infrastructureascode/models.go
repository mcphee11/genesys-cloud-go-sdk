package infrastructureascode

type AcceleratorInput struct {
	AcceleratorId string                  `json:"acceleratorId"`
	DryRun        *bool                   `json:"dryRun,omitempty"`
	Parameters    []*AcceleratorParameter `json:"parameters,omitempty"`
}

type AcceleratorList struct {
	Entities    []*AcceleratorMetadata `json:"entities,omitempty"`
	FirstUri    *string                `json:"firstUri,omitempty"`
	LastUri     *string                `json:"lastUri,omitempty"`
	NextUri     *string                `json:"nextUri,omitempty"`
	PageCount   *int                   `json:"pageCount,omitempty"`
	PageNumber  *int                   `json:"pageNumber,omitempty"`
	PageSize    *int                   `json:"pageSize,omitempty"`
	PreviousUri *string                `json:"previousUri,omitempty"`
	SelfUri     *string                `json:"selfUri,omitempty"`
	Total       *int64                 `json:"total,omitempty"`
}

type AcceleratorMetadata struct {
	Classification *string  `json:"classification,omitempty"`
	Description    *string  `json:"description,omitempty"`
	Id             *string  `json:"id,omitempty"`
	Name           *string  `json:"name,omitempty"`
	Origin         *string  `json:"origin,omitempty"`
	SelfUri        *string  `json:"selfUri,omitempty"`
	Tags           []string `json:"tags,omitempty"`
	Type           *string  `json:"type,omitempty"`
}

type AcceleratorParameter struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type AcceleratorSpecification struct {
	Classification *string                  `json:"classification,omitempty"`
	Description    *string                  `json:"description,omitempty"`
	Documentation  []*MetadataDocumentation `json:"documentation,omitempty"`
	Id             *string                  `json:"id,omitempty"`
	Name           *string                  `json:"name,omitempty"`
	Origin         *string                  `json:"origin,omitempty"`
	Permissions    []string                 `json:"permissions,omitempty"`
	Presentation   []*MetadataPresentation  `json:"presentation,omitempty"`
	Products       []string                 `json:"products,omitempty"`
	Results        *MetadataResults         `json:"results,omitempty"`
	SelfUri        *string                  `json:"selfUri,omitempty"`
	Tags           []string                 `json:"tags,omitempty"`
	Type           *string                  `json:"type,omitempty"`
}

type ErrorInfo struct {
	Code    *string `json:"code,omitempty"`
	Message *string `json:"message,omitempty"`
}

type InfrastructureascodeJob struct {
	AcceleratorId   *string        `json:"acceleratorId,omitempty"`
	DateSubmitted   *string        `json:"dateSubmitted,omitempty"`
	DryRun          bool           `json:"dryRun"`
	ErrorInfo       *ErrorInfo     `json:"errorInfo,omitempty"`
	Id              *string        `json:"id,omitempty"`
	Results         *string        `json:"results,omitempty"`
	RollbackResults *string        `json:"rollbackResults,omitempty"`
	SelfUri         *string        `json:"selfUri,omitempty"`
	Status          *string        `json:"status,omitempty"`
	SubmittedBy     *UserReference `json:"submittedBy,omitempty"`
}

type MetadataDocumentation struct {
	Description *string `json:"description,omitempty"`
	Location    *string `json:"location,omitempty"`
}

type MetadataPresentation struct {
	Schema *MetadataSchema `json:"schema,omitempty"`
	Title  *string         `json:"title,omitempty"`
}

type MetadataProperty struct {
	Default     *string  `json:"default,omitempty"`
	Description *string  `json:"description,omitempty"`
	Displayname *string  `json:"displayname,omitempty"`
	Enum        []string `json:"enum,omitempty"`
	Help        *string  `json:"help,omitempty"`
	Sensitive   *string  `json:"sensitive,omitempty"`
	Type        *string  `json:"type,omitempty"`
}

type MetadataResultEntity struct {
	Description *string `json:"description,omitempty"`
	Type        *string `json:"type,omitempty"`
	Visibility  *string `json:"visibility,omitempty"`
}

type MetadataResults struct {
	Entities []*MetadataResultEntity `json:"entities,omitempty"`
}

type MetadataSchema struct {
	Description *string                        `json:"description,omitempty"`
	Properties  []map[string]*MetadataProperty `json:"properties,omitempty"`
	Required    []string                       `json:"required,omitempty"`
	Title       *string                        `json:"title,omitempty"`
	Type        *string                        `json:"type,omitempty"`
}

type UserReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}
