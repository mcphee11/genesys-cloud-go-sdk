package fax

type AddressableEntityRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type DocumentThumbnail struct {
	Height     int    `json:"height,omitempty"`
	ImageUri   string `json:"imageUri,omitempty"`
	Resolution string `json:"resolution,omitempty"`
	Width      int    `json:"width,omitempty"`
}

type DomainEntityRef struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type DownloadResponse struct {
	ContentLocationUri string               `json:"contentLocationUri,omitempty"`
	Id                 string               `json:"id,omitempty"`
	ImageUri           string               `json:"imageUri,omitempty"`
	ResultUri          string               `json:"resultUri,omitempty"`
	SelfUri            string               `json:"selfUri,omitempty"`
	State              string               `json:"state,omitempty"`
	Thumbnails         []*DocumentThumbnail `json:"thumbnails,omitempty"`
}

type FaxConfig struct {
	DisableEmailPii        bool `json:"disableEmailPii,omitempty"`
	SendEmailNotifications bool `json:"sendEmailNotifications,omitempty"`
}

type FaxDocument struct {
	CallerAddress      string               `json:"callerAddress,omitempty"`
	ContentLength      int64                `json:"contentLength,omitempty"`
	ContentType        string               `json:"contentType,omitempty"`
	ContentUri         string               `json:"contentUri,omitempty"`
	CreatedBy          *DomainEntityRef     `json:"createdBy,omitempty"`
	DateCreated        string               `json:"dateCreated,omitempty"`
	DateModified       string               `json:"dateModified,omitempty"`
	DownloadSharingUri string               `json:"downloadSharingUri,omitempty"`
	Filename           string               `json:"filename,omitempty"`
	Id                 string               `json:"id,omitempty"`
	Name               string               `json:"name,omitempty"`
	PageCount          int64                `json:"pageCount,omitempty"`
	Read               bool                 `json:"read,omitempty"`
	ReceiverAddress    string               `json:"receiverAddress,omitempty"`
	SelfUri            string               `json:"selfUri,omitempty"`
	SharingUri         string               `json:"sharingUri,omitempty"`
	Thumbnails         []*DocumentThumbnail `json:"thumbnails,omitempty"`
	Workspace          *DomainEntityRef     `json:"workspace,omitempty"`
}

type FaxDocumentEntityListing struct {
	Entities    []*FaxDocument `json:"entities,omitempty"`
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

type FaxSummary struct {
	ReadCount   int `json:"readCount,omitempty"`
	TotalCount  int `json:"totalCount,omitempty"`
	UnreadCount int `json:"unreadCount,omitempty"`
}

type OutboundFaxStatus struct {
	AuditTransactionId string                `json:"auditTransactionId,omitempty"`
	DateCreated        string                `json:"dateCreated,omitempty"`
	ExpirationTime     int64                 `json:"expirationTime,omitempty"`
	Id                 string                `json:"id,omitempty"`
	InitiatingUser     *AddressableEntityRef `json:"initiatingUser,omitempty"`
	Result             string                `json:"result,omitempty"`
	SelfUri            string                `json:"selfUri,omitempty"`
	StatusCode         string                `json:"statusCode,omitempty"`
}
