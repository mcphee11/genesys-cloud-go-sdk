package webmessaging

type ButtonComponent struct {
	Actions *ContentActions `json:"actions,omitempty"`
	Title   string          `json:"title,omitempty"`
}

type ContentActions struct {
	Textback  string `json:"textback,omitempty"`
	Url       string `json:"url,omitempty"`
	UrlTarget string `json:"urlTarget,omitempty"`
}

type ContentCard struct {
	Actions       []*ContentCardAction `json:"actions,omitempty"`
	DefaultAction *ContentCardAction   `json:"defaultAction,omitempty"`
	Description   string               `json:"description,omitempty"`
	Image         string               `json:"image,omitempty"`
	Title         string               `json:"title,omitempty"`
	Video         string               `json:"video,omitempty"`
}

type ContentCardAction struct {
	Payload string `json:"payload,omitempty"`
	Text    string `json:"text,omitempty"`
	Type    string `json:"type,omitempty"`
	Url     string `json:"url,omitempty"`
}

type ContentCarousel struct {
	Cards []*ContentCard `json:"cards,omitempty"`
}

type ContentDatePicker struct {
	AvailableTimes []*ContentDatePickerAvailableTime `json:"availableTimes,omitempty"`
	DateMaximum    string                            `json:"dateMaximum,omitempty"`
	DateMinimum    string                            `json:"dateMinimum,omitempty"`
	ImageUrl       string                            `json:"imageUrl,omitempty"`
	Subtitle       string                            `json:"subtitle,omitempty"`
	Title          string                            `json:"title,omitempty"`
}

type ContentDatePickerAvailableTime struct {
	DateTime string `json:"dateTime,omitempty"`
	Duration int64  `json:"duration,omitempty"`
}

type ConversationContentButtonResponse struct {
	OriginatingMessageId string `json:"originatingMessageId,omitempty"`
	Payload              string `json:"payload,omitempty"`
	Text                 string `json:"text,omitempty"`
	Type                 string `json:"type,omitempty"`
}

type ConversationContentDatePicker struct {
	AvailableTimes    []*ConversationContentDatePickerAvailableTime `json:"availableTimes,omitempty"`
	DateDisplayFormat string                                        `json:"dateDisplayFormat,omitempty"`
	DateMaximum       string                                        `json:"dateMaximum,omitempty"`
	DateMinimum       string                                        `json:"dateMinimum,omitempty"`
	Id                string                                        `json:"id,omitempty"`
	ImageUrl          string                                        `json:"imageUrl,omitempty"`
	Location          *ConversationContentLocation                  `json:"location,omitempty"`
	Subtitle          string                                        `json:"subtitle,omitempty"`
	Title             string                                        `json:"title,omitempty"`
}

type ConversationContentDatePickerAvailableTime struct {
	DateTime string `json:"dateTime,omitempty"`
	Duration int64  `json:"duration,omitempty"`
}

type ConversationContentForm struct {
	CannedResponseId     string                                   `json:"cannedResponseId,omitempty"`
	FormPages            []*ConversationFormPage                  `json:"formPages,omitempty"`
	Introduction         *ConversationContentIntroduction         `json:"introduction,omitempty"`
	OriginatingMessageId string                                   `json:"originatingMessageId,omitempty"`
	ReceivedMessage      *ConversationContentReceivedReplyMessage `json:"receivedMessage,omitempty"`
	ReplyMessage         *ConversationContentReceivedReplyMessage `json:"replyMessage,omitempty"`
	Response             []*ConversationFormResponseComponent     `json:"response,omitempty"`
	ShowSummary          bool                                     `json:"showSummary,omitempty"`
}

type ConversationContentInput struct {
	AutoCompleteType string `json:"autoCompleteType,omitempty"`
	Id               string `json:"id,omitempty"`
	IsMultipleLine   bool   `json:"isMultipleLine,omitempty"`
	IsRequired       bool   `json:"isRequired,omitempty"`
	KeyboardType     string `json:"keyboardType,omitempty"`
	PlaceholderText  string `json:"placeholderText,omitempty"`
	Subtitle         string `json:"subtitle,omitempty"`
	Title            string `json:"title,omitempty"`
}

type ConversationContentIntroduction struct {
	ButtonText string `json:"buttonText,omitempty"`
	ImageUrl   string `json:"imageUrl,omitempty"`
	Subtitle   string `json:"subtitle,omitempty"`
	Title      string `json:"title,omitempty"`
}

type ConversationContentListPicker struct {
	Id              string                                   `json:"id,omitempty"`
	ReceivedMessage *ConversationContentReceivedReplyMessage `json:"receivedMessage,omitempty"`
	ReplyMessage    *ConversationContentReceivedReplyMessage `json:"replyMessage,omitempty"`
	Sections        []*ConversationContentListPickerSection  `json:"sections,omitempty"`
}

type ConversationContentListPickerItem struct {
	Id       string `json:"id,omitempty"`
	ImageUrl string `json:"imageUrl,omitempty"`
	Subtitle string `json:"subtitle,omitempty"`
	Title    string `json:"title,omitempty"`
}

type ConversationContentListPickerSection struct {
	Items             []*ConversationContentListPickerItem `json:"items,omitempty"`
	MultipleSelection bool                                 `json:"multipleSelection,omitempty"`
	Title             string                               `json:"title,omitempty"`
}

type ConversationContentLocation struct {
	Address   string  `json:"address,omitempty"`
	Latitude  float64 `json:"latitude,omitempty"`
	Longitude float64 `json:"longitude,omitempty"`
	Text      string  `json:"text,omitempty"`
	Url       string  `json:"url,omitempty"`
}

type ConversationContentReceivedReplyMessage struct {
	ButtonLabel string `json:"buttonLabel,omitempty"`
	Header      string `json:"header,omitempty"`
	ImageUrl    string `json:"imageUrl,omitempty"`
	Subtitle    string `json:"subtitle,omitempty"`
	Title       string `json:"title,omitempty"`
}

type ConversationContentWheelPicker struct {
	Id    string                                `json:"id,omitempty"`
	Items []*ConversationContentWheelPickerItem `json:"items,omitempty"`
}

type ConversationContentWheelPickerItem struct {
	Id    string `json:"id,omitempty"`
	Title string `json:"title,omitempty"`
	Value string `json:"value,omitempty"`
}

type ConversationFormPage struct {
	PageComponents []*ConversationFormPageComponent `json:"pageComponents,omitempty"`
	Subtitle       string                           `json:"subtitle,omitempty"`
	Title          string                           `json:"title,omitempty"`
}

type ConversationFormPageComponent struct {
	DatePicker        *ConversationContentDatePicker  `json:"datePicker,omitempty"`
	FormComponentType string                          `json:"formComponentType,omitempty"`
	Input             *ConversationContentInput       `json:"input,omitempty"`
	ListPicker        *ConversationContentListPicker  `json:"listPicker,omitempty"`
	WheelPicker       *ConversationContentWheelPicker `json:"wheelPicker,omitempty"`
}

type ConversationFormResponseComponent struct {
	Component *ConversationFormResponseContent `json:"component,omitempty"`
	Id        string                           `json:"id,omitempty"`
}

type ConversationFormResponseContent struct {
	ButtonResponse *ConversationContentButtonResponse `json:"buttonResponse,omitempty"`
	ContentType    string                             `json:"contentType,omitempty"`
}

type PushDeviceInsertRequest struct {
	DeviceToken          string `json:"deviceToken,omitempty"`
	DeviceType           string `json:"deviceType,omitempty"`
	Language             string `json:"language,omitempty"`
	NotificationProvider string `json:"notificationProvider,omitempty"`
}

type PushDeviceUpdateRequest struct {
	DeviceToken string `json:"deviceToken,omitempty"`
	Language    string `json:"language,omitempty"`
}

type Reason struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

type RecipientAdditionalIdentifier struct {
	Type  string `json:"type,omitempty"`
	Value string `json:"value,omitempty"`
}

type WebMessagingAttachment struct {
	FileSize  int    `json:"fileSize,omitempty"`
	Filename  string `json:"filename,omitempty"`
	Id        string `json:"id,omitempty"`
	MediaType string `json:"mediaType,omitempty"`
	Mime      string `json:"mime,omitempty"`
	Sha256    string `json:"sha256,omitempty"`
	Text      string `json:"text,omitempty"`
	Url       string `json:"url,omitempty"`
}

type WebMessagingButtonResponse struct {
	Id                   string `json:"id,omitempty"`
	OriginatingMessageId string `json:"originatingMessageId,omitempty"`
	Payload              string `json:"payload,omitempty"`
	Text                 string `json:"text,omitempty"`
	Type                 string `json:"type,omitempty"`
}

type WebMessagingChannel struct {
	From      *WebMessagingRecipient `json:"from,omitempty"`
	MessageId string                 `json:"messageId,omitempty"`
	Time      string                 `json:"time,omitempty"`
	To        *WebMessagingRecipient `json:"to,omitempty"`
}

type WebMessagingContent struct {
	Attachment     *WebMessagingAttachment        `json:"attachment,omitempty"`
	ButtonResponse *WebMessagingButtonResponse    `json:"buttonResponse,omitempty"`
	Card           *ContentCard                   `json:"card,omitempty"`
	Carousel       *ContentCarousel               `json:"carousel,omitempty"`
	ContentType    string                         `json:"contentType,omitempty"`
	DatePicker     *ContentDatePicker             `json:"datePicker,omitempty"`
	Form           *ConversationContentForm       `json:"form,omitempty"`
	Generic        *WebMessagingGeneric           `json:"generic,omitempty"`
	ListPicker     *ConversationContentListPicker `json:"listPicker,omitempty"`
	QuickReply     *WebMessagingQuickReply        `json:"quickReply,omitempty"`
}

type WebMessagingEvent struct {
	CoBrowse  *WebMessagingEventCoBrowse `json:"coBrowse,omitempty"`
	EventType string                     `json:"eventType,omitempty"`
	Presence  *WebMessagingEventPresence `json:"presence,omitempty"`
	Video     *WebMessagingEventVideo    `json:"video,omitempty"`
}

type WebMessagingEventCoBrowse struct {
	SessionId        string `json:"sessionId,omitempty"`
	SessionJoinToken string `json:"sessionJoinToken,omitempty"`
	Type             string `json:"type,omitempty"`
}

type WebMessagingEventPresence struct {
	Type string `json:"type,omitempty"`
}

type WebMessagingEventVideo struct {
	Jwt        string `json:"jwt,omitempty"`
	OfferingId string `json:"offeringId,omitempty"`
	Type       string `json:"type,omitempty"`
}

type WebMessagingGeneric struct {
	Actions     *ContentActions    `json:"actions,omitempty"`
	Components  []*ButtonComponent `json:"components,omitempty"`
	Description string             `json:"description,omitempty"`
	Image       string             `json:"image,omitempty"`
	Title       string             `json:"title,omitempty"`
}

type WebMessagingMessage struct {
	Channel           *WebMessagingChannel   `json:"channel,omitempty"`
	Content           []*WebMessagingContent `json:"content,omitempty"`
	Direction         string                 `json:"direction,omitempty"`
	Events            []*WebMessagingEvent   `json:"events,omitempty"`
	Id                string                 `json:"id,omitempty"`
	Metadata          map[string]any         `json:"metadata,omitempty"`
	OriginatingEntity string                 `json:"originatingEntity,omitempty"`
	Reasons           []*Reason              `json:"reasons,omitempty"`
	Status            string                 `json:"status,omitempty"`
	Text              string                 `json:"text,omitempty"`
	Type              string                 `json:"type,omitempty"`
}

type WebMessagingMessageEntityList struct {
	Entities   []*WebMessagingMessage `json:"entities,omitempty"`
	PageCount  int                    `json:"pageCount,omitempty"`
	PageNumber int                    `json:"pageNumber,omitempty"`
	PageSize   int                    `json:"pageSize,omitempty"`
	Total      int64                  `json:"total,omitempty"`
}

type WebMessagingQuickReply struct {
	Action  string `json:"action,omitempty"`
	Image   string `json:"image,omitempty"`
	Payload string `json:"payload,omitempty"`
	Text    string `json:"text,omitempty"`
}

type WebMessagingRecipient struct {
	AdditionalIds []*RecipientAdditionalIdentifier `json:"additionalIds,omitempty"`
	FirstName     string                           `json:"firstName,omitempty"`
	Image         string                           `json:"image,omitempty"`
	LastName      string                           `json:"lastName,omitempty"`
	Nickname      string                           `json:"nickname,omitempty"`
}
