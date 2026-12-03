package messaging

type ContentSetting struct {
	Story *StorySetting `json:"story,omitempty"`
}

type DomainEntityRef struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type EventSetting struct {
	Typing *TypingSetting `json:"typing,omitempty"`
}

type InboundOnlySetting struct {
	Inbound string `json:"inbound,omitempty"`
}

type MediaType struct {
	Type string `json:"type,omitempty"`
}

type MediaTypeAccess struct {
	Inbound  []*MediaType `json:"inbound,omitempty"`
	Outbound []*MediaType `json:"outbound,omitempty"`
}

type MediaTypes struct {
	Allow *MediaTypeAccess `json:"allow,omitempty"`
}

type MessagingConfigListing struct {
	Entities    []*MessagingSetting `json:"entities,omitempty"`
	FirstUri    string              `json:"firstUri,omitempty"`
	LastUri     string              `json:"lastUri,omitempty"`
	NextUri     string              `json:"nextUri,omitempty"`
	PageCount   int                 `json:"pageCount,omitempty"`
	PageNumber  int                 `json:"pageNumber,omitempty"`
	PageSize    int                 `json:"pageSize,omitempty"`
	PreviousUri string              `json:"previousUri,omitempty"`
	SelfUri     string              `json:"selfUri,omitempty"`
	Total       int64               `json:"total,omitempty"`
}

type MessagingSetting struct {
	Content      *ContentSetting  `json:"content,omitempty"`
	CreatedBy    *DomainEntityRef `json:"createdBy,omitempty"`
	DateCreated  string           `json:"dateCreated,omitempty"`
	DateModified string           `json:"dateModified,omitempty"`
	Event        *EventSetting    `json:"event,omitempty"`
	Id           string           `json:"id,omitempty"`
	Name         string           `json:"name,omitempty"`
	SelfUri      string           `json:"selfUri,omitempty"`
	UpdatedBy    *DomainEntityRef `json:"updatedBy,omitempty"`
	Version      string           `json:"version,omitempty"`
}

type MessagingSettingDefaultRequest struct {
	SettingId string `json:"settingId,omitempty"`
}

type MessagingSettingRequest struct {
	Content *ContentSetting `json:"content,omitempty"`
	Event   *EventSetting   `json:"event,omitempty"`
	Id      string          `json:"id,omitempty"`
	Name    string          `json:"name,omitempty"`
	SelfUri string          `json:"selfUri,omitempty"`
}

type SettingDirection struct {
	Inbound  string `json:"inbound,omitempty"`
	Outbound string `json:"outbound,omitempty"`
}

type StorySetting struct {
	Mention *InboundOnlySetting `json:"mention,omitempty"`
	Reply   *InboundOnlySetting `json:"reply,omitempty"`
}

type SupportedContent struct {
	CreatedBy    *DomainEntityRef `json:"createdBy,omitempty"`
	DateCreated  string           `json:"dateCreated,omitempty"`
	DateModified string           `json:"dateModified,omitempty"`
	Id           string           `json:"id,omitempty"`
	MediaTypes   *MediaTypes      `json:"mediaTypes,omitempty"`
	ModifiedBy   *DomainEntityRef `json:"modifiedBy,omitempty"`
	Name         string           `json:"name,omitempty"`
	SelfUri      string           `json:"selfUri,omitempty"`
	Version      int              `json:"version,omitempty"`
}

type SupportedContentListing struct {
	Entities    []*SupportedContent `json:"entities,omitempty"`
	FirstUri    string              `json:"firstUri,omitempty"`
	LastUri     string              `json:"lastUri,omitempty"`
	NextUri     string              `json:"nextUri,omitempty"`
	PageCount   int                 `json:"pageCount,omitempty"`
	PageNumber  int                 `json:"pageNumber,omitempty"`
	PageSize    int                 `json:"pageSize,omitempty"`
	PreviousUri string              `json:"previousUri,omitempty"`
	SelfUri     string              `json:"selfUri,omitempty"`
	Total       int64               `json:"total,omitempty"`
}

type TypingSetting struct {
	On *SettingDirection `json:"on,omitempty"`
}
