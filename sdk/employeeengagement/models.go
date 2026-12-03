package employeeengagement

type Celebration struct {
	CreatedBy    *UserReference `json:"createdBy,omitempty"`
	DateCreated  string         `json:"dateCreated,omitempty"`
	Id           string         `json:"id,omitempty"`
	Note         string         `json:"note,omitempty"`
	Recipient    *UserReference `json:"recipient,omitempty"`
	SelfUri      string         `json:"selfUri,omitempty"`
	SourceEntity *SourceEntity  `json:"sourceEntity,omitempty"`
	Title        string         `json:"title,omitempty"`
	Type         string         `json:"type,omitempty"`
}

type CelebrationStateParam struct {
	State string `json:"state,omitempty"`
}

type ContestCompleteData struct {
	Anonymization string                `json:"anonymization,omitempty"`
	DateEnd       string                `json:"dateEnd,omitempty"`
	Metrics       []*ContestDataMetrics `json:"metrics,omitempty"`
	Prizes        []*ContestDataPrizes  `json:"prizes,omitempty"`
	Winners       []*ContestDataWinners `json:"winners,omitempty"`
}

type ContestCompleteDataScore struct {
	Score float64 `json:"score,omitempty"`
}

type ContestDataMetrics struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ContestDataPrizes struct {
	ImageId string `json:"imageId,omitempty"`
	Name    string `json:"name,omitempty"`
	Tier    int    `json:"tier,omitempty"`
}

type ContestDataWinners struct {
	ContestScore *ContestCompleteDataScore  `json:"contestScore,omitempty"`
	Tier         int                        `json:"tier,omitempty"`
	Users        []*ContestDataWinnersUsers `json:"users,omitempty"`
	WinnersCount int                        `json:"winnersCount,omitempty"`
}

type ContestDataWinnersUsers struct {
	Id      string `json:"id,omitempty"`
	Rank    int    `json:"rank,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type CreateRecognition struct {
	ContextId   string `json:"contextId,omitempty"`
	ContextType string `json:"contextType,omitempty"`
	Note        string `json:"note,omitempty"`
	RecipientId string `json:"recipientId,omitempty"`
	Title       string `json:"title,omitempty"`
	Type        string `json:"type,omitempty"`
}

type GetCelebrationListing struct {
	Entities    []*Celebration `json:"entities,omitempty"`
	FirstUri    string         `json:"firstUri,omitempty"`
	LastUri     string         `json:"lastUri,omitempty"`
	NextUri     string         `json:"nextUri,omitempty"`
	PageCount   int            `json:"pageCount,omitempty"`
	PageNumber  int            `json:"pageNumber,omitempty"`
	PageSize    int            `json:"pageSize,omitempty"`
	PreviousUri string         `json:"previousUri,omitempty"`
	SelfUri     string         `json:"selfUri,omitempty"`
	Total       int64          `json:"total,omitempty"`
}

type Recognition struct {
	ContextId        string         `json:"contextId,omitempty"`
	ContextType      string         `json:"contextType,omitempty"`
	CreatedBy        *UserReference `json:"createdBy,omitempty"`
	DateAcknowledged string         `json:"dateAcknowledged,omitempty"`
	DateCreated      string         `json:"dateCreated,omitempty"`
	DateDisplayed    string         `json:"dateDisplayed,omitempty"`
	Id               string         `json:"id,omitempty"`
	Note             string         `json:"note,omitempty"`
	Recipient        *UserReference `json:"recipient,omitempty"`
	SelfUri          string         `json:"selfUri,omitempty"`
	Title            string         `json:"title,omitempty"`
	Type             string         `json:"type,omitempty"`
}

type RecognitionBase struct {
	ContextId   string         `json:"contextId,omitempty"`
	ContextType string         `json:"contextType,omitempty"`
	CreatedBy   *UserReference `json:"createdBy,omitempty"`
	DateCreated string         `json:"dateCreated,omitempty"`
	Id          string         `json:"id,omitempty"`
	Note        string         `json:"note,omitempty"`
	Recipient   *UserReference `json:"recipient,omitempty"`
	SelfUri     string         `json:"selfUri,omitempty"`
	Title       string         `json:"title,omitempty"`
	Type        string         `json:"type,omitempty"`
}

type Recognitions struct {
	Entities   []*Recognition `json:"entities,omitempty"`
	PageCount  int            `json:"pageCount,omitempty"`
	PageNumber int            `json:"pageNumber,omitempty"`
	PageSize   int            `json:"pageSize,omitempty"`
	Total      int64          `json:"total,omitempty"`
}

type SourceEntity struct {
	ContestCompleteData *ContestCompleteData `json:"contestCompleteData,omitempty"`
	Id                  string               `json:"id,omitempty"`
	SelfUri             string               `json:"selfUri,omitempty"`
	Type                string               `json:"type,omitempty"`
}

type UserReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}
