package intents

type AddressableEntityRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type BatchGetCustomerIntentsRequest struct {
	Ids []string `json:"ids,omitempty"`
}

type BulkAddSourceIntentsRequest struct {
	Items []*SourceIntent `json:"items,omitempty"`
}

type BulkRemoveSourceIntentsRequest struct {
	Items []string `json:"items,omitempty"`
}

type BulkResults struct {
	Id      string `json:"id,omitempty"`
	Success bool   `json:"success,omitempty"`
}

type BulkSourceIntentsResponse struct {
	ErrorCount     int            `json:"errorCount,omitempty"`
	ErrorResultIds []string       `json:"errorResultIds,omitempty"`
	Results        []*BulkResults `json:"results,omitempty"`
}

type CustomerIntent struct {
	CategoryId  string `json:"categoryId,omitempty"`
	Description string `json:"description,omitempty"`
	ExpiryTime  int    `json:"expiryTime,omitempty"`
	Id          string `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	SelfUri     string `json:"selfUri,omitempty"`
}

type CustomerIntentAssignmentListing struct {
	Entities    []*CustomerIntentAssignmentResponse `json:"entities,omitempty"`
	FirstUri    string                              `json:"firstUri,omitempty"`
	LastUri     string                              `json:"lastUri,omitempty"`
	NextUri     string                              `json:"nextUri,omitempty"`
	PageCount   int                                 `json:"pageCount,omitempty"`
	PageNumber  int                                 `json:"pageNumber,omitempty"`
	PageSize    int                                 `json:"pageSize,omitempty"`
	PreviousUri string                              `json:"previousUri,omitempty"`
	SelfUri     string                              `json:"selfUri,omitempty"`
	Total       int64                               `json:"total,omitempty"`
}

type CustomerIntentAssignmentRequest struct {
	ConversationId string `json:"conversationId,omitempty"`
	SessionId      string `json:"sessionId,omitempty"`
	SourceId       string `json:"sourceId,omitempty"`
	SourceType     string `json:"sourceType,omitempty"`
}

type CustomerIntentAssignmentResponse struct {
	Category                 *AddressableEntityRef `json:"category,omitempty"`
	CustomerIntent           *DomainEntityRef      `json:"customerIntent,omitempty"`
	DateMostRecentlyAssigned string                `json:"dateMostRecentlyAssigned,omitempty"`
}

type CustomerIntentListing struct {
	Entities    []*CustomerIntentResponse `json:"entities,omitempty"`
	FirstUri    string                    `json:"firstUri,omitempty"`
	LastUri     string                    `json:"lastUri,omitempty"`
	NextUri     string                    `json:"nextUri,omitempty"`
	PageCount   int                       `json:"pageCount,omitempty"`
	PageNumber  int                       `json:"pageNumber,omitempty"`
	PageSize    int                       `json:"pageSize,omitempty"`
	PreviousUri string                    `json:"previousUri,omitempty"`
	SelfUri     string                    `json:"selfUri,omitempty"`
	Total       int64                     `json:"total,omitempty"`
}

type CustomerIntentPatch struct {
	CategoryId  string `json:"categoryId,omitempty"`
	Description string `json:"description,omitempty"`
	ExpiryTime  int    `json:"expiryTime,omitempty"`
	Id          string `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	SelfUri     string `json:"selfUri,omitempty"`
}

type CustomerIntentResponse struct {
	Category    *AddressableEntityRef  `json:"category,omitempty"`
	DateCreated string                 `json:"dateCreated,omitempty"`
	Description string                 `json:"description,omitempty"`
	ExpiryTime  int                    `json:"expiryTime,omitempty"`
	Id          string                 `json:"id,omitempty"`
	Name        string                 `json:"name,omitempty"`
	SelfUri     string                 `json:"selfUri,omitempty"`
	Usage       []*CustomerIntentUsage `json:"usage,omitempty"`
}

type CustomerIntentUsage struct {
	DateCreated string           `json:"dateCreated,omitempty"`
	EntityType  string           `json:"entityType,omitempty"`
	Source      *DomainEntityRef `json:"source,omitempty"`
	SourceType  string           `json:"sourceType,omitempty"`
}

type CustomerSourceIntent struct {
	CustomerIntent *DomainEntityRef `json:"customerIntent,omitempty"`
	SourceIntent   *SourceIntent    `json:"sourceIntent,omitempty"`
}

type CustomerSourceIntentListing struct {
	Entities    []*CustomerSourceIntent `json:"entities,omitempty"`
	FirstUri    string                  `json:"firstUri,omitempty"`
	LastUri     string                  `json:"lastUri,omitempty"`
	NextUri     string                  `json:"nextUri,omitempty"`
	PageCount   int                     `json:"pageCount,omitempty"`
	PageNumber  int                     `json:"pageNumber,omitempty"`
	PageSize    int                     `json:"pageSize,omitempty"`
	PreviousUri string                  `json:"previousUri,omitempty"`
	SelfUri     string                  `json:"selfUri,omitempty"`
	Total       int64                   `json:"total,omitempty"`
}

type DomainEntityRef struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type IntentsCategory struct {
	DateCreated string                 `json:"dateCreated,omitempty"`
	Description string                 `json:"description,omitempty"`
	Id          string                 `json:"id,omitempty"`
	Name        string                 `json:"name,omitempty"`
	SelfUri     string                 `json:"selfUri,omitempty"`
	Usage       []*CustomerIntentUsage `json:"usage,omitempty"`
}

type IntentsCategoryListing struct {
	Entities    []*IntentsCategory `json:"entities,omitempty"`
	FirstUri    string             `json:"firstUri,omitempty"`
	LastUri     string             `json:"lastUri,omitempty"`
	NextUri     string             `json:"nextUri,omitempty"`
	PageCount   int                `json:"pageCount,omitempty"`
	PageNumber  int                `json:"pageNumber,omitempty"`
	PageSize    int                `json:"pageSize,omitempty"`
	PreviousUri string             `json:"previousUri,omitempty"`
	SelfUri     string             `json:"selfUri,omitempty"`
	Total       int64              `json:"total,omitempty"`
}

type IntentsCategoryPatch struct {
	Description string `json:"description,omitempty"`
	Id          string `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	SelfUri     string `json:"selfUri,omitempty"`
}

type SourceIntent struct {
	SourceId         string `json:"sourceId,omitempty"`
	SourceIntentId   string `json:"sourceIntentId,omitempty"`
	SourceIntentName string `json:"sourceIntentName,omitempty"`
	SourceName       string `json:"sourceName,omitempty"`
	SourceType       string `json:"sourceType,omitempty"`
}
