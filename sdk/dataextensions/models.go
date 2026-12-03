package dataextensions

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

type ItemValidationLimits struct {
	MaxLength *MaxLength `json:"maxLength,omitempty"`
	MinLength *MinLength `json:"minLength,omitempty"`
}

type Items struct {
	Pattern string `json:"pattern,omitempty"`
	Type    string `json:"type,omitempty"`
}

type MaxLength struct {
	Max int64 `json:"max,omitempty"`
	Min int64 `json:"min,omitempty"`
}

type MinLength struct {
	Max int64 `json:"max,omitempty"`
	Min int64 `json:"min,omitempty"`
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

type ValidationLimits struct {
	MaxItems  *MaxLength `json:"maxItems,omitempty"`
	MaxLength *MaxLength `json:"maxLength,omitempty"`
	Maximum   *MaxLength `json:"maximum,omitempty"`
	MinItems  *MinLength `json:"minItems,omitempty"`
	MinLength *MinLength `json:"minLength,omitempty"`
	Minimum   *MinLength `json:"minimum,omitempty"`
}
