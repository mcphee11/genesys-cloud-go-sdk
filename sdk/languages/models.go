package languages

type AvailableTranslations struct {
	Builtin     []string `json:"builtin,omitempty"`
	OrgSpecific []string `json:"orgSpecific,omitempty"`
}

type Language struct {
	DateModified string `json:"dateModified,omitempty"`
	Id           string `json:"id,omitempty"`
	Name         string `json:"name,omitempty"`
	SelfUri      string `json:"selfUri,omitempty"`
	State        string `json:"state,omitempty"`
	Version      string `json:"version,omitempty"`
}

type LanguageEntityListing struct {
	Entities    []*Language `json:"entities,omitempty"`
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
