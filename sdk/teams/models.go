package teams

type SearchSort struct {
	SortBy    string `json:"sortBy,omitempty"`
	SortOrder string `json:"sortOrder,omitempty"`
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

type TeamAddMemberFailure struct {
	Id     string `json:"id,omitempty"`
	Reason string `json:"reason,omitempty"`
}

type TeamEntityListing struct {
	Entities    []*Team `json:"entities,omitempty"`
	NextUri     string  `json:"nextUri,omitempty"`
	PreviousUri string  `json:"previousUri,omitempty"`
	SelfUri     string  `json:"selfUri,omitempty"`
}

type TeamMemberAddListingResponse struct {
	Entities []*UserReference        `json:"entities,omitempty"`
	Failures []*TeamAddMemberFailure `json:"failures,omitempty"`
}

type TeamMemberEntityListing struct {
	Entities    []*UserReferenceWithName `json:"entities,omitempty"`
	NextUri     string                   `json:"nextUri,omitempty"`
	PreviousUri string                   `json:"previousUri,omitempty"`
	SelfUri     string                   `json:"selfUri,omitempty"`
}

type TeamMembers struct {
	MemberIds []string `json:"memberIds,omitempty"`
}

type TeamSearchCriteria struct {
	DateFormat string                `json:"dateFormat,omitempty"`
	EndValue   string                `json:"endValue,omitempty"`
	Fields     []string              `json:"fields,omitempty"`
	Group      []*TeamSearchCriteria `json:"group,omitempty"`
	Operator   string                `json:"operator,omitempty"`
	StartValue string                `json:"startValue,omitempty"`
	Type       string                `json:"type,omitempty"`
	Value      string                `json:"value,omitempty"`
	Values     []string              `json:"values,omitempty"`
}

type TeamSearchRequest struct {
	PageNumber int                   `json:"pageNumber,omitempty"`
	PageSize   int                   `json:"pageSize,omitempty"`
	Query      []*TeamSearchCriteria `json:"query,omitempty"`
	Sort       []*SearchSort         `json:"sort,omitempty"`
	SortBy     string                `json:"sortBy,omitempty"`
	SortOrder  string                `json:"sortOrder,omitempty"`
}

type TeamsSearchResponse struct {
	CurrentPage  string   `json:"currentPage,omitempty"`
	NextPage     string   `json:"nextPage,omitempty"`
	PageCount    int      `json:"pageCount,omitempty"`
	PageNumber   int      `json:"pageNumber,omitempty"`
	PageSize     int      `json:"pageSize,omitempty"`
	PreviousPage string   `json:"previousPage,omitempty"`
	Results      []*Team  `json:"results,omitempty"`
	Total        int64    `json:"total,omitempty"`
	Types        []string `json:"types,omitempty"`
}

type UserReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type UserReferenceWithName struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type WritableDivision struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}
