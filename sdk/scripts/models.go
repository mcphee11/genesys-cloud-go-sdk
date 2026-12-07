package scripts

type Division struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type ExportScriptRequest struct {
	FileName  *string `json:"fileName,omitempty"`
	VersionId *string `json:"versionId,omitempty"`
}

type ExportScriptResponse struct {
	Url *string `json:"url,omitempty"`
}

type ImportScriptStatusResponse struct {
	Message   *string `json:"message,omitempty"`
	Succeeded *bool   `json:"succeeded,omitempty"`
	Url       *string `json:"url,omitempty"`
}

type Page struct {
	CreatedDate   *string                   `json:"createdDate,omitempty"`
	Id            *string                   `json:"id,omitempty"`
	ModifiedDate  *string                   `json:"modifiedDate,omitempty"`
	Name          *string                   `json:"name,omitempty"`
	Properties    map[string]map[string]any `json:"properties,omitempty"`
	RootContainer map[string]map[string]any `json:"rootContainer,omitempty"`
	SelfUri       *string                   `json:"selfUri,omitempty"`
	VersionId     *string                   `json:"versionId,omitempty"`
}

type PublishScriptRequestData struct {
	ScriptId  string  `json:"scriptId"`
	VersionId *string `json:"versionId,omitempty"`
}

type Script struct {
	CreatedDate   *string        `json:"createdDate,omitempty"`
	CustomActions map[string]any `json:"customActions,omitempty"`
	Division      *Division      `json:"division,omitempty"`
	Features      map[string]any `json:"features,omitempty"`
	Id            *string        `json:"id,omitempty"`
	ModifiedDate  *string        `json:"modifiedDate,omitempty"`
	Name          *string        `json:"name,omitempty"`
	Pages         []*Page        `json:"pages,omitempty"`
	PublishedDate *string        `json:"publishedDate,omitempty"`
	SelfUri       *string        `json:"selfUri,omitempty"`
	StartPageId   *string        `json:"startPageId,omitempty"`
	StartPageName *string        `json:"startPageName,omitempty"`
	Variables     map[string]any `json:"variables,omitempty"`
	VersionDate   *string        `json:"versionDate,omitempty"`
	VersionId     *string        `json:"versionId,omitempty"`
}

type ScriptEntityListing struct {
	Entities           []*Script `json:"entities,omitempty"`
	FirstUri           *string   `json:"firstUri,omitempty"`
	LastUri            *string   `json:"lastUri,omitempty"`
	NextUri            *string   `json:"nextUri,omitempty"`
	PageCount          *int      `json:"pageCount,omitempty"`
	PageNumber         *int      `json:"pageNumber,omitempty"`
	PageSize           *int      `json:"pageSize,omitempty"`
	PreviousUri        *string   `json:"previousUri,omitempty"`
	SelfUri            *string   `json:"selfUri,omitempty"`
	Total              *int64    `json:"total,omitempty"`
	TruncatedDivisions *bool     `json:"truncatedDivisions,omitempty"`
}
