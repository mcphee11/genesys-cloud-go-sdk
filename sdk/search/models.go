package search

type ArrayNode struct {
}

type DocumentationResult struct {
	Categories          []int  `json:"categories,omitempty"`
	Content             string `json:"content,omitempty"`
	Description         string `json:"description,omitempty"`
	Excerpt             string `json:"excerpt,omitempty"`
	FacetFeature        []int  `json:"facet_feature,omitempty"`
	FacetRole           []int  `json:"facet_role,omitempty"`
	FacetService        []int  `json:"facet_service,omitempty"`
	FaqCategories       []int  `json:"faq_categories,omitempty"`
	GetType             string `json:"get_type,omitempty"`
	Id                  int    `json:"id,omitempty"`
	Link                string `json:"link,omitempty"`
	Modified            string `json:"modified,omitempty"`
	Name                string `json:"name,omitempty"`
	ReleasenoteCategory []int  `json:"releasenote_category,omitempty"`
	ReleasenoteTag      []int  `json:"releasenote_tag,omitempty"`
	Service             []int  `json:"service,omitempty"`
	ServiceArea         []int  `json:"service-area,omitempty"`
	Slug                string `json:"slug,omitempty"`
	Title               string `json:"title,omitempty"`
	VideoCategories     []int  `json:"video_categories,omitempty"`
}

type DocumentationSearchCriteria struct {
	DateFormat string                         `json:"dateFormat,omitempty"`
	EndValue   string                         `json:"endValue,omitempty"`
	Fields     []string                       `json:"fields,omitempty"`
	Group      []*DocumentationSearchCriteria `json:"group,omitempty"`
	Operator   string                         `json:"operator,omitempty"`
	StartValue string                         `json:"startValue,omitempty"`
	Type       string                         `json:"type,omitempty"`
	Value      string                         `json:"value,omitempty"`
	Values     []string                       `json:"values,omitempty"`
}

type DocumentationSearchRequest struct {
	PageNumber int                            `json:"pageNumber,omitempty"`
	PageSize   int                            `json:"pageSize,omitempty"`
	Query      []*DocumentationSearchCriteria `json:"query,omitempty"`
	Sort       []*SearchSort                  `json:"sort,omitempty"`
	SortBy     string                         `json:"sortBy,omitempty"`
	SortOrder  string                         `json:"sortOrder,omitempty"`
}

type DocumentationSearchResponse struct {
	CurrentPage  string                 `json:"currentPage,omitempty"`
	NextPage     string                 `json:"nextPage,omitempty"`
	PageCount    int                    `json:"pageCount,omitempty"`
	PageNumber   int                    `json:"pageNumber,omitempty"`
	PageSize     int                    `json:"pageSize,omitempty"`
	PreviousPage string                 `json:"previousPage,omitempty"`
	Results      []*DocumentationResult `json:"results,omitempty"`
	Total        int64                  `json:"total,omitempty"`
	Types        []string               `json:"types,omitempty"`
}

type GKNDocumentationResult struct {
	Content string `json:"content,omitempty"`
	Link    string `json:"link,omitempty"`
	Title   string `json:"title,omitempty"`
	Type    string `json:"_type,omitempty"`
}

type GKNDocumentationSearchCriteria struct {
	DateFormat string                            `json:"dateFormat,omitempty"`
	EndValue   string                            `json:"endValue,omitempty"`
	Fields     []string                          `json:"fields,omitempty"`
	Group      []*GKNDocumentationSearchCriteria `json:"group,omitempty"`
	Operator   string                            `json:"operator,omitempty"`
	StartValue string                            `json:"startValue,omitempty"`
	Type       string                            `json:"type,omitempty"`
	Value      string                            `json:"value,omitempty"`
	Values     []string                          `json:"values,omitempty"`
}

type GKNDocumentationSearchRequest struct {
	PageNumber int                               `json:"pageNumber,omitempty"`
	PageSize   int                               `json:"pageSize,omitempty"`
	Query      []*GKNDocumentationSearchCriteria `json:"query,omitempty"`
	Sort       []*SearchSort                     `json:"sort,omitempty"`
	SortBy     string                            `json:"sortBy,omitempty"`
	SortOrder  string                            `json:"sortOrder,omitempty"`
}

type GKNDocumentationSearchResponse struct {
	CurrentPage  string                    `json:"currentPage,omitempty"`
	NextPage     string                    `json:"nextPage,omitempty"`
	PageCount    int                       `json:"pageCount,omitempty"`
	PageNumber   int                       `json:"pageNumber,omitempty"`
	PageSize     int                       `json:"pageSize,omitempty"`
	PreviousPage string                    `json:"previousPage,omitempty"`
	Results      []*GKNDocumentationResult `json:"results,omitempty"`
	Total        int64                     `json:"total,omitempty"`
	Types        []string                  `json:"types,omitempty"`
}

type JsonNodeSearchResponse struct {
	Aggregations *ArrayNode `json:"aggregations,omitempty"`
	CurrentPage  string     `json:"currentPage,omitempty"`
	NextPage     string     `json:"nextPage,omitempty"`
	PageCount    int        `json:"pageCount,omitempty"`
	PageNumber   int        `json:"pageNumber,omitempty"`
	PageSize     int        `json:"pageSize,omitempty"`
	PreviousPage string     `json:"previousPage,omitempty"`
	Results      *ArrayNode `json:"results,omitempty"`
	Total        int64      `json:"total,omitempty"`
	Types        []string   `json:"types,omitempty"`
}

type JsonSearchResponse struct {
	Aggregations *ArrayNode `json:"aggregations,omitempty"`
	PageCount    int        `json:"pageCount,omitempty"`
	PageNumber   int        `json:"pageNumber,omitempty"`
	PageSize     int        `json:"pageSize,omitempty"`
	Results      *ArrayNode `json:"results,omitempty"`
	Total        int64      `json:"total,omitempty"`
	Types        []string   `json:"types,omitempty"`
}

type SearchAggregation struct {
	Field string   `json:"field,omitempty"`
	Name  string   `json:"name,omitempty"`
	Order []string `json:"order,omitempty"`
	Size  int      `json:"size,omitempty"`
	Type  string   `json:"type,omitempty"`
	Value string   `json:"value,omitempty"`
}

type SearchCriteria struct {
	DateFormat string            `json:"dateFormat,omitempty"`
	EndValue   string            `json:"endValue,omitempty"`
	Fields     []string          `json:"fields,omitempty"`
	Group      []*SearchCriteria `json:"group,omitempty"`
	Operator   string            `json:"operator,omitempty"`
	StartValue string            `json:"startValue,omitempty"`
	Type       string            `json:"type,omitempty"`
	Value      string            `json:"value,omitempty"`
	Values     []string          `json:"values,omitempty"`
}

type SearchRequest struct {
	Aggregations []*SearchAggregation `json:"aggregations,omitempty"`
	Expand       []string             `json:"expand,omitempty"`
	PageNumber   int                  `json:"pageNumber,omitempty"`
	PageSize     int                  `json:"pageSize,omitempty"`
	Query        []*SearchCriteria    `json:"query,omitempty"`
	ReturnFields []string             `json:"returnFields,omitempty"`
	Sort         []*SearchSort        `json:"sort,omitempty"`
	SortBy       string               `json:"sortBy,omitempty"`
	SortOrder    string               `json:"sortOrder,omitempty"`
	Types        []string             `json:"types,omitempty"`
}

type SearchSort struct {
	SortBy    string `json:"sortBy,omitempty"`
	SortOrder string `json:"sortOrder,omitempty"`
}

type SuggestSearchCriteria struct {
	DateFormat string                   `json:"dateFormat,omitempty"`
	EndValue   string                   `json:"endValue,omitempty"`
	Fields     []string                 `json:"fields,omitempty"`
	Group      []*SuggestSearchCriteria `json:"group,omitempty"`
	Operator   string                   `json:"operator,omitempty"`
	StartValue string                   `json:"startValue,omitempty"`
	Value      string                   `json:"value,omitempty"`
	Values     []string                 `json:"values,omitempty"`
}

type SuggestSearchRequest struct {
	Expand []string                 `json:"expand,omitempty"`
	Query  []*SuggestSearchCriteria `json:"query,omitempty"`
	Types  []string                 `json:"types,omitempty"`
}

type TranscriptSearchCriteria struct {
	DateFormat string                      `json:"dateFormat,omitempty"`
	EndValue   string                      `json:"endValue,omitempty"`
	Fields     []string                    `json:"fields,omitempty"`
	Group      []*TranscriptSearchCriteria `json:"group,omitempty"`
	Operator   string                      `json:"operator,omitempty"`
	StartValue string                      `json:"startValue,omitempty"`
	Type       string                      `json:"type,omitempty"`
	Value      string                      `json:"value,omitempty"`
	Values     []string                    `json:"values,omitempty"`
}

type TranscriptSearchRequest struct {
	PageNumber   int                         `json:"pageNumber,omitempty"`
	PageSize     int                         `json:"pageSize,omitempty"`
	Query        []*TranscriptSearchCriteria `json:"query,omitempty"`
	ReturnFields []string                    `json:"returnFields,omitempty"`
	Sort         []*SearchSort               `json:"sort,omitempty"`
	SortBy       string                      `json:"sortBy,omitempty"`
	SortOrder    string                      `json:"sortOrder,omitempty"`
	Types        []string                    `json:"types,omitempty"`
}
