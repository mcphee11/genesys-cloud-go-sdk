package generaldataprotectionregulation

type DialerContactId struct {
	ContactListId string `json:"contactListId,omitempty"`
	Id            string `json:"id,omitempty"`
}

type DomainEntityRef struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type GDPRJourneyCustomer struct {
	Id   string `json:"id,omitempty"`
	Type string `json:"type,omitempty"`
}

type GDPRRequest struct {
	CreatedBy        *DomainEntityRef   `json:"createdBy,omitempty"`
	CreatedDate      string             `json:"createdDate,omitempty"`
	Id               string             `json:"id,omitempty"`
	Name             string             `json:"name,omitempty"`
	ReplacementTerms []*ReplacementTerm `json:"replacementTerms,omitempty"`
	RequestType      string             `json:"requestType,omitempty"`
	ResultsUrl       string             `json:"resultsUrl,omitempty"`
	ResultsUrls      []string           `json:"resultsUrls,omitempty"`
	SelfUri          string             `json:"selfUri,omitempty"`
	Status           string             `json:"status,omitempty"`
	Subject          *GDPRSubject       `json:"subject,omitempty"`
}

type GDPRRequestEntityListing struct {
	Entities    []*GDPRRequest `json:"entities,omitempty"`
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

type GDPRSubject struct {
	Addresses         []string             `json:"addresses,omitempty"`
	DialerContactId   *DialerContactId     `json:"dialerContactId,omitempty"`
	EmailAddresses    []string             `json:"emailAddresses,omitempty"`
	ExternalContactId string               `json:"externalContactId,omitempty"`
	ExternalId        string               `json:"externalId,omitempty"`
	JourneyCustomer   *GDPRJourneyCustomer `json:"journeyCustomer,omitempty"`
	Name              string               `json:"name,omitempty"`
	PhoneNumbers      []string             `json:"phoneNumbers,omitempty"`
	SocialHandle      *SocialHandle        `json:"socialHandle,omitempty"`
	UserId            string               `json:"userId,omitempty"`
}

type GDPRSubjectEntityListing struct {
	Entities    []*GDPRSubject `json:"entities,omitempty"`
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

type ReplacementTerm struct {
	ExistingValue string `json:"existingValue,omitempty"`
	Type          string `json:"type,omitempty"`
	UpdatedValue  string `json:"updatedValue,omitempty"`
}

type SocialHandle struct {
	Type  string `json:"type,omitempty"`
	Value string `json:"value,omitempty"`
}
