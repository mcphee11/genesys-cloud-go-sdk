package socialmedia

type AsyncQueryResponse struct {
	JobId *string `json:"jobId,omitempty"`
}

type AsyncQueryStatus struct {
	CompletionDate *string `json:"completionDate,omitempty"`
	ErrorMessage   *string `json:"errorMessage,omitempty"`
	ExpirationDate *string `json:"expirationDate,omitempty"`
	State          *string `json:"state,omitempty"`
	SubmissionDate *string `json:"submissionDate,omitempty"`
}

type ContentModeration struct {
	Categories []string `json:"categories,omitempty"`
	Flag       string   `json:"flag"`
}

type ContentReaction struct {
	Count        int    `json:"count"`
	ReactionType string `json:"reactionType"`
}

type ConversationChannelMetadata struct {
	SubType *string `json:"subType,omitempty"`
}

type ConversationContentAttachment struct {
	ContentSizeBytes *int64  `json:"contentSizeBytes,omitempty"`
	Filename         *string `json:"filename,omitempty"`
	Id               *string `json:"id,omitempty"`
	MediaType        string  `json:"mediaType"`
	Mime             *string `json:"mime,omitempty"`
	Sha256           *string `json:"sha256,omitempty"`
	Text             *string `json:"text,omitempty"`
	Url              *string `json:"url,omitempty"`
}

type ConversationContentButtonResponse struct {
	OriginatingMessageId *string `json:"originatingMessageId,omitempty"`
	Payload              string  `json:"payload"`
	Text                 string  `json:"text"`
	Type                 *string `json:"type,omitempty"`
}

type ConversationContentCard struct {
	Actions       []*ConversationContentCardAction `json:"actions"`
	DefaultAction *ConversationContentCardAction   `json:"defaultAction,omitempty"`
	Description   *string                          `json:"description,omitempty"`
	Image         *string                          `json:"image,omitempty"`
	Title         string                           `json:"title"`
	Video         *string                          `json:"video,omitempty"`
}

type ConversationContentCardAction struct {
	Payload *string `json:"payload,omitempty"`
	Text    *string `json:"text,omitempty"`
	Type    *string `json:"type,omitempty"`
	Url     *string `json:"url,omitempty"`
}

type ConversationContentCarousel struct {
	Cards []*ConversationContentCard `json:"cards"`
}

type ConversationContentDatePicker struct {
	AvailableTimes    []*ConversationContentDatePickerAvailableTime `json:"availableTimes,omitempty"`
	DateDisplayFormat *string                                       `json:"dateDisplayFormat,omitempty"`
	DateMaximum       *string                                       `json:"dateMaximum,omitempty"`
	DateMinimum       *string                                       `json:"dateMinimum,omitempty"`
	Id                *string                                       `json:"id,omitempty"`
	ImageUrl          *string                                       `json:"imageUrl,omitempty"`
	Location          *ConversationContentLocation                  `json:"location,omitempty"`
	Subtitle          *string                                       `json:"subtitle,omitempty"`
	Title             *string                                       `json:"title,omitempty"`
}

type ConversationContentDatePickerAvailableTime struct {
	DateTime *string `json:"dateTime,omitempty"`
	Duration *int64  `json:"duration,omitempty"`
}

type ConversationContentForm struct {
	CannedResponseId     string                                   `json:"cannedResponseId"`
	FormPages            []*ConversationFormPage                  `json:"formPages,omitempty"`
	Introduction         *ConversationContentIntroduction         `json:"introduction,omitempty"`
	OriginatingMessageId *string                                  `json:"originatingMessageId,omitempty"`
	ReceivedMessage      *ConversationContentReceivedReplyMessage `json:"receivedMessage,omitempty"`
	ReplyMessage         *ConversationContentReceivedReplyMessage `json:"replyMessage,omitempty"`
	Response             []*ConversationFormResponseComponent     `json:"response,omitempty"`
	ShowSummary          *bool                                    `json:"showSummary,omitempty"`
}

type ConversationContentInput struct {
	AutoCompleteType *string `json:"autoCompleteType,omitempty"`
	Id               *string `json:"id,omitempty"`
	IsMultipleLine   bool    `json:"isMultipleLine"`
	IsRequired       bool    `json:"isRequired"`
	KeyboardType     *string `json:"keyboardType,omitempty"`
	PlaceholderText  *string `json:"placeholderText,omitempty"`
	Subtitle         *string `json:"subtitle,omitempty"`
	Title            *string `json:"title,omitempty"`
}

type ConversationContentInteractiveApplication struct {
	Name            *string                                  `json:"name,omitempty"`
	ReceivedMessage *ConversationContentReceivedReplyMessage `json:"receivedMessage,omitempty"`
	ReplyMessage    *ConversationContentReceivedReplyMessage `json:"replyMessage,omitempty"`
	Url             *string                                  `json:"url,omitempty"`
}

type ConversationContentIntroduction struct {
	ButtonText string  `json:"buttonText"`
	ImageUrl   *string `json:"imageUrl,omitempty"`
	Subtitle   *string `json:"subtitle,omitempty"`
	Title      string  `json:"title"`
}

type ConversationContentLineItem struct {
	Description *string `json:"description,omitempty"`
	Identifier  *string `json:"identifier,omitempty"`
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
}

type ConversationContentListPicker struct {
	Id              *string                                  `json:"id,omitempty"`
	ReceivedMessage *ConversationContentReceivedReplyMessage `json:"receivedMessage,omitempty"`
	ReplyMessage    *ConversationContentReceivedReplyMessage `json:"replyMessage,omitempty"`
	Sections        []*ConversationContentListPickerSection  `json:"sections,omitempty"`
}

type ConversationContentListPickerItem struct {
	Id       *string `json:"id,omitempty"`
	ImageUrl *string `json:"imageUrl,omitempty"`
	Subtitle *string `json:"subtitle,omitempty"`
	Title    *string `json:"title,omitempty"`
}

type ConversationContentListPickerSection struct {
	Items             []*ConversationContentListPickerItem `json:"items,omitempty"`
	MultipleSelection *bool                                `json:"multipleSelection,omitempty"`
	Title             *string                              `json:"title,omitempty"`
}

type ConversationContentLocation struct {
	Address   *string  `json:"address,omitempty"`
	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`
	Text      *string  `json:"text,omitempty"`
	Url       *string  `json:"url,omitempty"`
}

type ConversationContentNotificationResponse struct {
	NotificationStatus   string  `json:"notificationStatus"`
	NotificationText     *string `json:"notificationText,omitempty"`
	OriginatingMessageId string  `json:"originatingMessageId"`
	ReferenceId          *string `json:"referenceId,omitempty"`
}

type ConversationContentNotificationTemplate struct {
	Body     *ConversationNotificationTemplateBody     `json:"body"`
	Buttons  []*ConversationNotificationTemplateButton `json:"buttons,omitempty"`
	Footer   *ConversationNotificationTemplateFooter   `json:"footer,omitempty"`
	Header   *ConversationNotificationTemplateHeader   `json:"header,omitempty"`
	Id       *string                                   `json:"id,omitempty"`
	Language *string                                   `json:"language,omitempty"`
}

type ConversationContentPaymentRequest struct {
	CountryCode           string                                     `json:"countryCode"`
	CurrencyCode          string                                     `json:"currencyCode"`
	LineItems             []*ConversationContentLineItem             `json:"lineItems,omitempty"`
	OrderTotal            float64                                    `json:"orderTotal"`
	PaymentPlatform       string                                     `json:"paymentPlatform"`
	ReceivedMessage       *ConversationContentReceivedReplyMessage   `json:"receivedMessage,omitempty"`
	ReplyMessage          *ConversationContentReceivedReplyMessage   `json:"replyMessage,omitempty"`
	RequiredContactFields []*ConversationContentRequiredContactField `json:"requiredContactFields,omitempty"`
	ShippingOptions       []*ConversationContentLineItem             `json:"shippingOptions,omitempty"`
}

type ConversationContentPaymentResponse struct {
	FailureReason        *string `json:"failureReason,omitempty"`
	OriginatingMessageId string  `json:"originatingMessageId"`
	PaymentStatus        string  `json:"paymentStatus"`
}

type ConversationContentPush struct {
	DeviceToken             string                                     `json:"deviceToken"`
	DeviceTokenId           string                                     `json:"deviceTokenId"`
	DeviceType              string                                     `json:"deviceType"`
	Expiration              int64                                      `json:"expiration"`
	FailedMessages          []*ConversationPushFailedMessageReferences `json:"failedMessages"`
	NotificationMessage     *ConversationPushNotificationMessageLabel  `json:"notificationMessage"`
	PushProviderIntegration *ConversationPushProviderIntegration       `json:"pushProviderIntegration"`
}

type ConversationContentQuickReply struct {
	Action      *string `json:"action,omitempty"`
	Image       *string `json:"image,omitempty"`
	Payload     string  `json:"payload"`
	SummaryText *string `json:"summaryText,omitempty"`
	Text        string  `json:"text"`
}

type ConversationContentQuickReplyV2 struct {
	Actions []*ConversationContentQuickReply `json:"actions"`
	Title   string                           `json:"title"`
}

type ConversationContentReaction struct {
	Count        int     `json:"count"`
	ReactionType *string `json:"reactionType,omitempty"`
}

type ConversationContentReceivedReplyMessage struct {
	ButtonLabel *string `json:"buttonLabel,omitempty"`
	Header      *string `json:"header,omitempty"`
	ImageUrl    *string `json:"imageUrl,omitempty"`
	Subtitle    *string `json:"subtitle,omitempty"`
	Title       *string `json:"title,omitempty"`
}

type ConversationContentRequiredContactField struct {
	ContactField string `json:"contactField"`
}

type ConversationContentStory struct {
	ReplyToId *string `json:"replyToId,omitempty"`
	Type      *string `json:"type,omitempty"`
	Url       *string `json:"url,omitempty"`
}

type ConversationContentText struct {
	Body string  `json:"body"`
	Type *string `json:"type,omitempty"`
}

type ConversationContentWheelPicker struct {
	Id    *string                               `json:"id,omitempty"`
	Items []*ConversationContentWheelPickerItem `json:"items"`
}

type ConversationContentWheelPickerItem struct {
	Id    string  `json:"id"`
	Title string  `json:"title"`
	Value *string `json:"value,omitempty"`
}

type ConversationEnrichment struct {
	Language    *ConversationEnrichmentLanguage    `json:"language,omitempty"`
	SentimentV2 *ConversationEnrichmentSentimentV2 `json:"sentimentV2,omitempty"`
}

type ConversationEnrichmentLanguage struct {
	Language string `json:"language"`
}

type ConversationEnrichmentSentimentV2 struct {
	Tag string `json:"tag"`
}

type ConversationEventCoBrowse struct {
	SessionId        *string `json:"sessionId,omitempty"`
	SessionJoinToken *string `json:"sessionJoinToken,omitempty"`
	Type             string  `json:"type"`
}

type ConversationEventPresence struct {
	ReceivedMessage *ConversationContentReceivedReplyMessage `json:"receivedMessage,omitempty"`
	ReplyMessage    *ConversationContentReceivedReplyMessage `json:"replyMessage,omitempty"`
	Type            string                                   `json:"type"`
}

type ConversationEventTyping struct {
	Duration *int64 `json:"duration,omitempty"`
	Type     string `json:"type"`
}

type ConversationEventVideo struct {
	Jwt        *string `json:"jwt,omitempty"`
	OfferingId *string `json:"offeringId,omitempty"`
	Type       string  `json:"type"`
}

type ConversationFormPage struct {
	PageComponents []*ConversationFormPageComponent `json:"pageComponents,omitempty"`
	Subtitle       string                           `json:"subtitle"`
	Title          string                           `json:"title"`
}

type ConversationFormPageComponent struct {
	DatePicker        *ConversationContentDatePicker  `json:"datePicker,omitempty"`
	FormComponentType *string                         `json:"formComponentType,omitempty"`
	Input             *ConversationContentInput       `json:"input,omitempty"`
	ListPicker        *ConversationContentListPicker  `json:"listPicker,omitempty"`
	WheelPicker       *ConversationContentWheelPicker `json:"wheelPicker,omitempty"`
}

type ConversationFormResponseComponent struct {
	Component *ConversationFormResponseContent `json:"component"`
	Id        string                           `json:"id"`
}

type ConversationFormResponseContent struct {
	ButtonResponse *ConversationContentButtonResponse `json:"buttonResponse,omitempty"`
	ContentType    *string                            `json:"contentType,omitempty"`
}

type ConversationMessageContent struct {
	Attachment             *ConversationContentAttachment             `json:"attachment,omitempty"`
	ButtonResponse         *ConversationContentButtonResponse         `json:"buttonResponse,omitempty"`
	Card                   *ConversationContentCard                   `json:"card,omitempty"`
	Carousel               *ConversationContentCarousel               `json:"carousel,omitempty"`
	ContentType            string                                     `json:"contentType"`
	DatePicker             *ConversationContentDatePicker             `json:"datePicker,omitempty"`
	Form                   *ConversationContentForm                   `json:"form,omitempty"`
	InteractiveApplication *ConversationContentInteractiveApplication `json:"interactiveApplication,omitempty"`
	ListPicker             *ConversationContentListPicker             `json:"listPicker,omitempty"`
	Location               *ConversationContentLocation               `json:"location,omitempty"`
	NotificationResponse   *ConversationContentNotificationResponse   `json:"notificationResponse,omitempty"`
	PaymentRequest         *ConversationContentPaymentRequest         `json:"paymentRequest,omitempty"`
	PaymentResponse        *ConversationContentPaymentResponse        `json:"paymentResponse,omitempty"`
	Push                   *ConversationContentPush                   `json:"push,omitempty"`
	QuickReply             *ConversationContentQuickReply             `json:"quickReply,omitempty"`
	QuickReplyV2           *ConversationContentQuickReplyV2           `json:"quickReplyV2,omitempty"`
	Reactions              []*ConversationContentReaction             `json:"reactions,omitempty"`
	Story                  *ConversationContentStory                  `json:"story,omitempty"`
	Template               *ConversationContentNotificationTemplate   `json:"template,omitempty"`
	Text                   *ConversationContentText                   `json:"text,omitempty"`
}

type ConversationMessageEvent struct {
	CoBrowse  *ConversationEventCoBrowse `json:"coBrowse,omitempty"`
	EventType string                     `json:"eventType"`
	Presence  *ConversationEventPresence `json:"presence,omitempty"`
	Typing    *ConversationEventTyping   `json:"typing,omitempty"`
	Video     *ConversationEventVideo    `json:"video,omitempty"`
}

type ConversationMessagingChannel struct {
	DateDeleted    *string                             `json:"dateDeleted,omitempty"`
	DateModified   *string                             `json:"dateModified,omitempty"`
	From           *ConversationMessagingFromRecipient `json:"from,omitempty"`
	Id             *string                             `json:"id,omitempty"`
	MessageId      *string                             `json:"messageId,omitempty"`
	Platform       *string                             `json:"platform,omitempty"`
	PublicMetadata *ConversationPublicMetadata         `json:"publicMetadata,omitempty"`
	Time           *string                             `json:"time,omitempty"`
	To             *ConversationMessagingToRecipient   `json:"to,omitempty"`
	Type           *string                             `json:"type,omitempty"`
}

type ConversationMessagingFromRecipient struct {
	AdditionalIds             []*ConversationRecipientAdditionalIdentifier `json:"additionalIds,omitempty"`
	Email                     *string                                      `json:"email,omitempty"`
	ExternalContactDivisionId *string                                      `json:"externalContactDivisionId,omitempty"`
	ExternalContactId         *string                                      `json:"externalContactId,omitempty"`
	FirstName                 *string                                      `json:"firstName,omitempty"`
	Id                        string                                       `json:"id"`
	IdType                    *string                                      `json:"idType,omitempty"`
	Image                     *string                                      `json:"image,omitempty"`
	LastName                  *string                                      `json:"lastName,omitempty"`
	Nickname                  *string                                      `json:"nickname,omitempty"`
}

type ConversationMessagingToRecipient struct {
	AdditionalIds             []*ConversationRecipientAdditionalIdentifier `json:"additionalIds,omitempty"`
	Email                     *string                                      `json:"email,omitempty"`
	ExternalContactDivisionId *string                                      `json:"externalContactDivisionId,omitempty"`
	ExternalContactId         *string                                      `json:"externalContactId,omitempty"`
	FirstName                 *string                                      `json:"firstName,omitempty"`
	Id                        string                                       `json:"id"`
	IdType                    *string                                      `json:"idType,omitempty"`
	Image                     *string                                      `json:"image,omitempty"`
	LastName                  *string                                      `json:"lastName,omitempty"`
	Nickname                  *string                                      `json:"nickname,omitempty"`
}

type ConversationNormalizedMessage struct {
	ByoSmsIntegrationId *string                          `json:"byoSmsIntegrationId,omitempty"`
	Channel             *ConversationMessagingChannel    `json:"channel,omitempty"`
	Content             []*ConversationMessageContent    `json:"content,omitempty"`
	Direction           *string                          `json:"direction,omitempty"`
	Enrichment          *ConversationEnrichment          `json:"enrichment,omitempty"`
	Events              []*ConversationMessageEvent      `json:"events,omitempty"`
	Id                  *string                          `json:"id,omitempty"`
	IsFinalReceipt      *bool                            `json:"isFinalReceipt,omitempty"`
	Metadata            map[string]string                `json:"metadata,omitempty"`
	OriginatingEntity   *string                          `json:"originatingEntity,omitempty"`
	Reasons             []*ConversationReason            `json:"reasons,omitempty"`
	RelatedMessages     []*ConversationNormalizedMessage `json:"relatedMessages,omitempty"`
	Status              *string                          `json:"status,omitempty"`
	Text                *string                          `json:"text,omitempty"`
	Type                string                           `json:"type"`
}

type ConversationNotificationTemplateBody struct {
	Parameters []*ConversationNotificationTemplateParameter `json:"parameters"`
	Text       *string                                      `json:"text,omitempty"`
}

type ConversationNotificationTemplateButton struct {
	Index       int64                                        `json:"index"`
	Parameters  []*ConversationNotificationTemplateParameter `json:"parameters,omitempty"`
	Payload     *string                                      `json:"payload,omitempty"`
	PhoneNumber *string                                      `json:"phoneNumber,omitempty"`
	Text        *string                                      `json:"text,omitempty"`
	Type        string                                       `json:"type"`
	Url         *string                                      `json:"url,omitempty"`
}

type ConversationNotificationTemplateFooter struct {
	Text *string `json:"text,omitempty"`
}

type ConversationNotificationTemplateHeader struct {
	Media      *ConversationContentAttachment               `json:"media,omitempty"`
	Parameters []*ConversationNotificationTemplateParameter `json:"parameters,omitempty"`
	Text       *string                                      `json:"text,omitempty"`
	Type       string                                       `json:"type"`
}

type ConversationNotificationTemplateParameter struct {
	Name *string `json:"name,omitempty"`
	Text string  `json:"text"`
}

type ConversationPublicMetadata struct {
	ReplyToId *string `json:"replyToId,omitempty"`
	RootId    *string `json:"rootId,omitempty"`
	Url       *string `json:"url,omitempty"`
}

type ConversationPushFailedMessageReferences struct {
	Id string `json:"id"`
}

type ConversationPushNotificationMessageLabel struct {
	Body  string `json:"body"`
	Title string `json:"title"`
}

type ConversationPushProviderIntegration struct {
	Id       string `json:"id"`
	Provider string `json:"provider"`
}

type ConversationReason struct {
	Code    *string `json:"code,omitempty"`
	Message string  `json:"message"`
}

type ConversationRecipientAdditionalIdentifier struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type DataIngestionRuleStatusPatchRequest struct {
	Status string `json:"status"`
}

type DataIngestionRulesMetadata struct {
	CountByStatus map[string]int `json:"countByStatus,omitempty"`
	Platform      *string        `json:"platform,omitempty"`
	TotalCount    *int           `json:"totalCount,omitempty"`
}

type DomainEntityRef struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type EscalationRuleRequest struct {
	Description                     *string           `json:"description,omitempty"`
	DivisionId                      string            `json:"divisionId"`
	FacebookEscalation              *EscalationTarget `json:"facebookEscalation,omitempty"`
	GoogleBusinessProfileEscalation *EscalationTarget `json:"googleBusinessProfileEscalation,omitempty"`
	InstagramEscalation             *EscalationTarget `json:"instagramEscalation,omitempty"`
	MatchCriteria                   string            `json:"matchCriteria"`
	Name                            string            `json:"name"`
	OpenEscalation                  *EscalationTarget `json:"openEscalation,omitempty"`
	Priority                        int               `json:"priority"`
	Status                          *string           `json:"status,omitempty"`
	TwitterEscalation               *EscalationTarget `json:"twitterEscalation,omitempty"`
}

type EscalationRuleResponse struct {
	DateCreated                     *string           `json:"dateCreated,omitempty"`
	DateModified                    *string           `json:"dateModified,omitempty"`
	Description                     *string           `json:"description,omitempty"`
	DivisionId                      string            `json:"divisionId"`
	FacebookEscalation              *EscalationTarget `json:"facebookEscalation,omitempty"`
	GoogleBusinessProfileEscalation *EscalationTarget `json:"googleBusinessProfileEscalation,omitempty"`
	Id                              *string           `json:"id,omitempty"`
	InstagramEscalation             *EscalationTarget `json:"instagramEscalation,omitempty"`
	MatchCriteria                   string            `json:"matchCriteria"`
	Name                            *string           `json:"name,omitempty"`
	OpenEscalation                  *EscalationTarget `json:"openEscalation,omitempty"`
	Priority                        *int              `json:"priority,omitempty"`
	SelfUri                         *string           `json:"selfUri,omitempty"`
	Status                          *string           `json:"status,omitempty"`
	TwitterEscalation               *EscalationTarget `json:"twitterEscalation,omitempty"`
}

type EscalationTarget struct {
	Destination string                    `json:"destination"`
	Override    *OverrideEscalationTarget `json:"override,omitempty"`
	TargetType  string                    `json:"targetType"`
}

type FacebookDataIngestionRuleRequest struct {
	Description   *string `json:"description,omitempty"`
	IntegrationId *string `json:"integrationId,omitempty"`
	Name          string  `json:"name"`
}

type FacebookDataIngestionRuleResponse struct {
	DateCreated       *string      `json:"dateCreated,omitempty"`
	DateModified      *string      `json:"dateModified,omitempty"`
	Description       *string      `json:"description,omitempty"`
	Id                *string      `json:"id,omitempty"`
	IngestionRuleInfo *MessageInfo `json:"ingestionRuleInfo,omitempty"`
	IntegrationId     *string      `json:"integrationId,omitempty"`
	Name              *string      `json:"name,omitempty"`
	Platform          *string      `json:"platform,omitempty"`
	SelfUri           *string      `json:"selfUri,omitempty"`
	Status            *string      `json:"status,omitempty"`
	Version           *int         `json:"version,omitempty"`
}

type FacebookDataIngestionRuleVersionResponse struct {
	DateCreated       *string      `json:"dateCreated,omitempty"`
	DateModified      *string      `json:"dateModified,omitempty"`
	Description       *string      `json:"description,omitempty"`
	Id                *string      `json:"id,omitempty"`
	IngestionRuleInfo *MessageInfo `json:"ingestionRuleInfo,omitempty"`
	IntegrationId     *string      `json:"integrationId,omitempty"`
	Name              *string      `json:"name,omitempty"`
	Platform          *string      `json:"platform,omitempty"`
	SelfUri           *string      `json:"selfUri,omitempty"`
	Status            *string      `json:"status,omitempty"`
	Version           *int         `json:"version,omitempty"`
}

type FacebookDataIngestionRuleVersionResponseEntityListing struct {
	Entities    []*FacebookDataIngestionRuleVersionResponse `json:"entities,omitempty"`
	FirstUri    *string                                     `json:"firstUri,omitempty"`
	LastUri     *string                                     `json:"lastUri,omitempty"`
	NextUri     *string                                     `json:"nextUri,omitempty"`
	PageCount   *int                                        `json:"pageCount,omitempty"`
	PageNumber  *int                                        `json:"pageNumber,omitempty"`
	PageSize    *int                                        `json:"pageSize,omitempty"`
	PreviousUri *string                                     `json:"previousUri,omitempty"`
	SelfUri     *string                                     `json:"selfUri,omitempty"`
	Total       *int64                                      `json:"total,omitempty"`
}

type GenericDataIngestionRuleResponse struct {
	Countries         []string                  `json:"countries,omitempty"`
	DateCreated       *string                   `json:"dateCreated,omitempty"`
	DateModified      *string                   `json:"dateModified,omitempty"`
	Description       *string                   `json:"description,omitempty"`
	ExternalSource    *DomainEntityRef          `json:"externalSource,omitempty"`
	Hashtags          *InstagramHashtags        `json:"hashtags,omitempty"`
	Id                *string                   `json:"id,omitempty"`
	IngestionRuleInfo *MessageInfo              `json:"ingestionRuleInfo,omitempty"`
	IntegrationId     *string                   `json:"integrationId,omitempty"`
	MessageTypes      []string                  `json:"messageTypes,omitempty"`
	Name              *string                   `json:"name,omitempty"`
	NonOwnedAccount   *InstagramNonOwnedAccount `json:"nonOwnedAccount,omitempty"`
	PageId            *string                   `json:"pageId,omitempty"`
	Platform          *string                   `json:"platform,omitempty"`
	SearchTerms       *string                   `json:"searchTerms,omitempty"`
	SelfUri           *string                   `json:"selfUri,omitempty"`
	Status            *string                   `json:"status,omitempty"`
	Version           *int                      `json:"version,omitempty"`
}

type GenericDataIngestionRuleResponseEntityListing struct {
	Entities    []*GenericDataIngestionRuleResponse `json:"entities,omitempty"`
	FirstUri    *string                             `json:"firstUri,omitempty"`
	LastUri     *string                             `json:"lastUri,omitempty"`
	NextUri     *string                             `json:"nextUri,omitempty"`
	PageCount   *int                                `json:"pageCount,omitempty"`
	PageNumber  *int                                `json:"pageNumber,omitempty"`
	PageSize    *int                                `json:"pageSize,omitempty"`
	PreviousUri *string                             `json:"previousUri,omitempty"`
	SelfUri     *string                             `json:"selfUri,omitempty"`
	Total       *int64                              `json:"total,omitempty"`
}

type InstagramDataIngestionRuleRequest struct {
	Description   *string `json:"description,omitempty"`
	IntegrationId string  `json:"integrationId"`
	Name          string  `json:"name"`
}

type InstagramDataIngestionRuleResponse struct {
	DateCreated       *string      `json:"dateCreated,omitempty"`
	DateModified      *string      `json:"dateModified,omitempty"`
	Description       *string      `json:"description,omitempty"`
	Id                *string      `json:"id,omitempty"`
	IngestionRuleInfo *MessageInfo `json:"ingestionRuleInfo,omitempty"`
	IntegrationId     *string      `json:"integrationId,omitempty"`
	Name              *string      `json:"name,omitempty"`
	Platform          *string      `json:"platform,omitempty"`
	SelfUri           *string      `json:"selfUri,omitempty"`
	Status            *string      `json:"status,omitempty"`
	Version           *int         `json:"version,omitempty"`
}

type InstagramDataIngestionRuleVersionResponse struct {
	DateCreated       *string      `json:"dateCreated,omitempty"`
	DateModified      *string      `json:"dateModified,omitempty"`
	Description       *string      `json:"description,omitempty"`
	Id                *string      `json:"id,omitempty"`
	IngestionRuleInfo *MessageInfo `json:"ingestionRuleInfo,omitempty"`
	IntegrationId     *string      `json:"integrationId,omitempty"`
	Name              *string      `json:"name,omitempty"`
	Platform          *string      `json:"platform,omitempty"`
	SelfUri           *string      `json:"selfUri,omitempty"`
	Status            *string      `json:"status,omitempty"`
	Version           *int         `json:"version,omitempty"`
}

type InstagramDataIngestionRuleVersionResponseEntityListing struct {
	Entities    []*InstagramDataIngestionRuleVersionResponse `json:"entities,omitempty"`
	FirstUri    *string                                      `json:"firstUri,omitempty"`
	LastUri     *string                                      `json:"lastUri,omitempty"`
	NextUri     *string                                      `json:"nextUri,omitempty"`
	PageCount   *int                                         `json:"pageCount,omitempty"`
	PageNumber  *int                                         `json:"pageNumber,omitempty"`
	PageSize    *int                                         `json:"pageSize,omitempty"`
	PreviousUri *string                                      `json:"previousUri,omitempty"`
	SelfUri     *string                                      `json:"selfUri,omitempty"`
	Total       *int64                                       `json:"total,omitempty"`
}

type InstagramHashtags struct {
}

type InstagramNonOwnedAccount struct {
}

type ManualEscalationRequest struct {
	EscalationTarget               *EscalationTarget `json:"escalationTarget,omitempty"`
	SocialMediaNormalizedMessageId string            `json:"socialMediaNormalizedMessageId"`
}

type ManualEscalationResponse struct {
	ConversationNormalizedMessageId *string           `json:"conversationNormalizedMessageId,omitempty"`
	EscalationStatus                *string           `json:"escalationStatus,omitempty"`
	EscalationTarget                *EscalationTarget `json:"escalationTarget,omitempty"`
	SocialMediaNormalizedMessageId  *string           `json:"socialMediaNormalizedMessageId,omitempty"`
}

type MessageInfo struct {
	LocalizableMessageCode *string           `json:"localizableMessageCode,omitempty"`
	Message                *string           `json:"message,omitempty"`
	MessageParams          map[string]string `json:"messageParams,omitempty"`
	MessageWithParams      *string           `json:"messageWithParams,omitempty"`
}

type NumericRange struct {
	Gt  *float64 `json:"gt,omitempty"`
	Gte *float64 `json:"gte,omitempty"`
	Lt  *float64 `json:"lt,omitempty"`
	Lte *float64 `json:"lte,omitempty"`
}

type OpenDataIngestionRuleRequest struct {
	Description    *string          `json:"description,omitempty"`
	ExternalSource *DomainEntityRef `json:"externalSource"`
	Name           string           `json:"name"`
}

type OpenDataIngestionRuleResponse struct {
	DateCreated       *string          `json:"dateCreated,omitempty"`
	DateModified      *string          `json:"dateModified,omitempty"`
	Description       *string          `json:"description,omitempty"`
	ExternalSource    *DomainEntityRef `json:"externalSource,omitempty"`
	Id                *string          `json:"id,omitempty"`
	IngestionRuleInfo *MessageInfo     `json:"ingestionRuleInfo,omitempty"`
	Name              *string          `json:"name,omitempty"`
	Platform          *string          `json:"platform,omitempty"`
	SelfUri           *string          `json:"selfUri,omitempty"`
	Status            *string          `json:"status,omitempty"`
	Version           *int             `json:"version,omitempty"`
}

type OpenDataIngestionRuleVersionResponse struct {
	DateCreated       *string          `json:"dateCreated,omitempty"`
	DateModified      *string          `json:"dateModified,omitempty"`
	Description       *string          `json:"description,omitempty"`
	ExternalSource    *DomainEntityRef `json:"externalSource,omitempty"`
	Id                *string          `json:"id,omitempty"`
	IngestionRuleInfo *MessageInfo     `json:"ingestionRuleInfo,omitempty"`
	Name              *string          `json:"name,omitempty"`
	Platform          *string          `json:"platform,omitempty"`
	SelfUri           *string          `json:"selfUri,omitempty"`
	Status            *string          `json:"status,omitempty"`
	Version           *int             `json:"version,omitempty"`
}

type OpenDataIngestionRuleVersionResponseEntityListing struct {
	Entities    []*OpenDataIngestionRuleVersionResponse `json:"entities,omitempty"`
	FirstUri    *string                                 `json:"firstUri,omitempty"`
	LastUri     *string                                 `json:"lastUri,omitempty"`
	NextUri     *string                                 `json:"nextUri,omitempty"`
	PageCount   *int                                    `json:"pageCount,omitempty"`
	PageNumber  *int                                    `json:"pageNumber,omitempty"`
	PageSize    *int                                    `json:"pageSize,omitempty"`
	PreviousUri *string                                 `json:"previousUri,omitempty"`
	SelfUri     *string                                 `json:"selfUri,omitempty"`
	Total       *int64                                  `json:"total,omitempty"`
}

type OpenSocialMediaChannel struct {
	From           *OpenSocialMediaRecipient      `json:"from"`
	Id             *string                        `json:"id,omitempty"`
	MessageId      string                         `json:"messageId"`
	Metadata       *ConversationChannelMetadata   `json:"metadata,omitempty"`
	Platform       *string                        `json:"platform,omitempty"`
	PublicMetadata *OpenSocialMediaPublicMetadata `json:"publicMetadata"`
	Time           string                         `json:"time"`
	To             *OpenSocialMediaRecipient      `json:"to,omitempty"`
	Type           *string                        `json:"type,omitempty"`
}

type OpenSocialMediaMessageContent struct {
	Attachment  *ConversationContentAttachment `json:"attachment,omitempty"`
	ContentType string                         `json:"contentType"`
	Reaction    *ConversationContentReaction   `json:"reaction,omitempty"`
	Text        *ConversationContentText       `json:"text,omitempty"`
}

type OpenSocialMediaNormalizedMessage struct {
	Channel  *OpenSocialMediaChannel          `json:"channel"`
	Content  []*OpenSocialMediaMessageContent `json:"content,omitempty"`
	Id       *string                          `json:"id,omitempty"`
	Metadata map[string]string                `json:"metadata,omitempty"`
	SelfUri  *string                          `json:"selfUri,omitempty"`
	Text     *string                          `json:"text,omitempty"`
	Type     *string                          `json:"type,omitempty"`
}

type OpenSocialMediaPublicMetadata struct {
	MentionIds []string `json:"mentionIds,omitempty"`
	ReplyToId  *string  `json:"replyToId,omitempty"`
	RootId     string   `json:"rootId"`
	Source     *string  `json:"source,omitempty"`
	TagIds     []string `json:"tagIds,omitempty"`
	Url        *string  `json:"url,omitempty"`
}

type OpenSocialMediaReactionsChannel struct {
	Id        *string                   `json:"id,omitempty"`
	MessageId string                    `json:"messageId"`
	Platform  *string                   `json:"platform,omitempty"`
	Time      string                    `json:"time"`
	To        *OpenSocialMediaRecipient `json:"to,omitempty"`
	Type      *string                   `json:"type,omitempty"`
}

type OpenSocialMediaReactionsEvent struct {
	Reactions []*ContentReaction `json:"reactions"`
}

type OpenSocialMediaReactionsNormalizedEvent struct {
	Channel *OpenSocialMediaReactionsChannel `json:"channel"`
	Events  []*OpenSocialMediaReactionsEvent `json:"events"`
	Id      *string                          `json:"id,omitempty"`
	SelfUri *string                          `json:"selfUri,omitempty"`
}

type OpenSocialMediaReactionsRequest struct {
	Events []*OpenSocialMediaReactionsNormalizedEvent `json:"events"`
}

type OpenSocialMediaRecipient struct {
	AdditionalIds []*OpenSocialMediaRecipientAdditionalIdentifier `json:"additionalIds,omitempty"`
	FirstName     *string                                         `json:"firstName,omitempty"`
	Id            string                                          `json:"id"`
	IdType        *string                                         `json:"idType,omitempty"`
	Image         *string                                         `json:"image,omitempty"`
	LastName      *string                                         `json:"lastName,omitempty"`
	Nickname      *string                                         `json:"nickname,omitempty"`
}

type OpenSocialMediaRecipientAdditionalIdentifier struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type OpenSocialNormalizedMessageEntityListing struct {
	Entities    []*OpenSocialMediaNormalizedMessage `json:"entities,omitempty"`
	FirstUri    *string                             `json:"firstUri,omitempty"`
	LastUri     *string                             `json:"lastUri,omitempty"`
	NextUri     *string                             `json:"nextUri,omitempty"`
	PageCount   *int                                `json:"pageCount,omitempty"`
	PageNumber  *int                                `json:"pageNumber,omitempty"`
	PageSize    *int                                `json:"pageSize,omitempty"`
	PreviousUri *string                             `json:"previousUri,omitempty"`
	SelfUri     *string                             `json:"selfUri,omitempty"`
	Total       *int64                              `json:"total,omitempty"`
}

type OpenSocialReactionsNormalizedEventEntityListing struct {
	Entities    []*OpenSocialMediaReactionsNormalizedEvent `json:"entities,omitempty"`
	FirstUri    *string                                    `json:"firstUri,omitempty"`
	LastUri     *string                                    `json:"lastUri,omitempty"`
	NextUri     *string                                    `json:"nextUri,omitempty"`
	PageCount   *int                                       `json:"pageCount,omitempty"`
	PageNumber  *int                                       `json:"pageNumber,omitempty"`
	PageSize    *int                                       `json:"pageSize,omitempty"`
	PreviousUri *string                                    `json:"previousUri,omitempty"`
	SelfUri     *string                                    `json:"selfUri,omitempty"`
	Total       *int64                                     `json:"total,omitempty"`
}

type OverrideEscalationTarget struct {
	IntegrationId string `json:"integrationId"`
}

type SocialEscalationResponseEntityListing struct {
	Entities    []*EscalationRuleResponse `json:"entities,omitempty"`
	FirstUri    *string                   `json:"firstUri,omitempty"`
	LastUri     *string                   `json:"lastUri,omitempty"`
	NextUri     *string                   `json:"nextUri,omitempty"`
	PageCount   *int                      `json:"pageCount,omitempty"`
	PageNumber  *int                      `json:"pageNumber,omitempty"`
	PageSize    *int                      `json:"pageSize,omitempty"`
	PreviousUri *string                   `json:"previousUri,omitempty"`
	SelfUri     *string                   `json:"selfUri,omitempty"`
	Total       *int64                    `json:"total,omitempty"`
}

type SocialMediaAggregateDataContainer struct {
	Data  []*SocialMediaStatisticalResponse `json:"data,omitempty"`
	Group map[string]string                 `json:"group,omitempty"`
}

type SocialMediaAggregateMetricData struct {
	Metric    *string                        `json:"metric,omitempty"`
	Qualifier *string                        `json:"qualifier,omitempty"`
	Stats     *SocialMediaStatisticalSummary `json:"stats,omitempty"`
}

type SocialMediaAsyncAggregateQueryResponse struct {
	Cursor  *string                              `json:"cursor,omitempty"`
	Results []*SocialMediaAggregateDataContainer `json:"results,omitempty"`
}

type SocialMediaAsyncAggregationQuery struct {
	Filter      *SocialMediaQueryFilter `json:"filter,omitempty"`
	Granularity *string                 `json:"granularity,omitempty"`
	GroupBy     []string                `json:"groupBy,omitempty"`
	Interval    string                  `json:"interval"`
	Metrics     []string                `json:"metrics"`
	PageSize    *int                    `json:"pageSize,omitempty"`
	TimeZone    *string                 `json:"timeZone,omitempty"`
}

type SocialMediaAsyncDetailQuery struct {
	Filter   *SocialMediaQueryFilter `json:"filter,omitempty"`
	Interval string                  `json:"interval"`
	Order    *string                 `json:"order,omitempty"`
	PageSize *int                    `json:"pageSize,omitempty"`
	TimeZone *string                 `json:"timeZone,omitempty"`
}

type SocialMediaAsyncDetailQueryResponse struct {
	Cursor  *string                           `json:"cursor,omitempty"`
	Results []*SocialMediaDetailDataContainer `json:"results,omitempty"`
}

type SocialMediaDetailDataContainer struct {
	Interval *string                              `json:"interval,omitempty"`
	Messages []*SocialMediaDetailMessageContainer `json:"messages,omitempty"`
}

type SocialMediaDetailMessageContainer struct {
	ContentModeration *ContentModeration                `json:"contentModeration,omitempty"`
	EscalationInfo    *SocialMediaMessageEscalationInfo `json:"escalationInfo,omitempty"`
	Id                *string                           `json:"id,omitempty"`
	NormalizedMessage *ConversationNormalizedMessage    `json:"normalizedMessage,omitempty"`
}

type SocialMediaMessageEscalationInfo struct {
	EscalationStatus *string `json:"escalationStatus,omitempty"`
}

type SocialMediaQueryClause struct {
	Predicates []*SocialMediaQueryPredicate `json:"predicates"`
	Type       string                       `json:"type"`
}

type SocialMediaQueryFilter struct {
	Clauses    []*SocialMediaQueryClause    `json:"clauses,omitempty"`
	Predicates []*SocialMediaQueryPredicate `json:"predicates,omitempty"`
	Type       string                       `json:"type"`
}

type SocialMediaQueryPredicate struct {
	Dimension *string       `json:"dimension,omitempty"`
	Operator  *string       `json:"operator,omitempty"`
	Range     *NumericRange `json:"range,omitempty"`
	Type      *string       `json:"type,omitempty"`
	Value     *string       `json:"value,omitempty"`
}

type SocialMediaStatisticalResponse struct {
	Interval *string                           `json:"interval,omitempty"`
	Metrics  []*SocialMediaAggregateMetricData `json:"metrics,omitempty"`
}

type SocialMediaStatisticalSummary struct {
	Average       *float64 `json:"average,omitempty"`
	Count         *int64   `json:"count,omitempty"`
	CountNegative *int64   `json:"countNegative,omitempty"`
	CountNeutral  *int64   `json:"countNeutral,omitempty"`
	CountPositive *int64   `json:"countPositive,omitempty"`
	CountUnknown  *int64   `json:"countUnknown,omitempty"`
	Current       *float64 `json:"current,omitempty"`
	Denominator   *float64 `json:"denominator,omitempty"`
	Max           *float64 `json:"max,omitempty"`
	Min           *float64 `json:"min,omitempty"`
	Numerator     *float64 `json:"numerator,omitempty"`
	P95           *int64   `json:"p95,omitempty"`
	P99           *int64   `json:"p99,omitempty"`
	Ratio         *float64 `json:"ratio,omitempty"`
	Sum           *float64 `json:"sum,omitempty"`
	Target        *float64 `json:"target,omitempty"`
}

type SocialTopicPatchRequest struct {
	Description *string `json:"description,omitempty"`
	DivisionId  *string `json:"divisionId,omitempty"`
	Name        *string `json:"name,omitempty"`
}

type SocialTopicRequest struct {
	Description *string `json:"description,omitempty"`
	DivisionId  string  `json:"divisionId"`
	Name        string  `json:"name"`
}

type SocialTopicResponse struct {
	DateCreated  *string `json:"dateCreated,omitempty"`
	DateModified *string `json:"dateModified,omitempty"`
	Description  *string `json:"description,omitempty"`
	DivisionId   *string `json:"divisionId,omitempty"`
	Id           *string `json:"id,omitempty"`
	Name         *string `json:"name,omitempty"`
	SelfUri      *string `json:"selfUri,omitempty"`
	Status       *string `json:"status,omitempty"`
}

type SocialTopicWithDataIngestionRuleMetadataResponse struct {
	DataIngestionRulesMetadata []*DataIngestionRulesMetadata `json:"dataIngestionRulesMetadata,omitempty"`
	DateCreated                *string                       `json:"dateCreated,omitempty"`
	DateModified               *string                       `json:"dateModified,omitempty"`
	Description                *string                       `json:"description,omitempty"`
	DivisionId                 *string                       `json:"divisionId,omitempty"`
	Id                         *string                       `json:"id,omitempty"`
	Name                       *string                       `json:"name,omitempty"`
	SelfUri                    *string                       `json:"selfUri,omitempty"`
	Status                     *string                       `json:"status,omitempty"`
}

type SocialTopicWithDataIngestionRuleMetadataResponseEntityListing struct {
	Entities    []*SocialTopicWithDataIngestionRuleMetadataResponse `json:"entities,omitempty"`
	FirstUri    *string                                             `json:"firstUri,omitempty"`
	LastUri     *string                                             `json:"lastUri,omitempty"`
	NextUri     *string                                             `json:"nextUri,omitempty"`
	PageCount   *int                                                `json:"pageCount,omitempty"`
	PageNumber  *int                                                `json:"pageNumber,omitempty"`
	PageSize    *int                                                `json:"pageSize,omitempty"`
	PreviousUri *string                                             `json:"previousUri,omitempty"`
	SelfUri     *string                                             `json:"selfUri,omitempty"`
	Total       *int64                                              `json:"total,omitempty"`
}

type TweetUsage struct {
	DateStart      *string `json:"dateStart,omitempty"`
	IngestionLimit *int64  `json:"ingestionLimit,omitempty"`
	TweetCount     *int64  `json:"tweetCount,omitempty"`
}

type TwitterDataHistoricalTweetRequest struct {
	Countries   []string `json:"countries,omitempty"`
	SearchTerms string   `json:"searchTerms"`
}

type TwitterDataHistoricalTweetResponse struct {
	MatchingTweets       *int64      `json:"matchingTweets,omitempty"`
	PreviousNumberOfDays *int        `json:"previousNumberOfDays,omitempty"`
	UsageStatistics      *TweetUsage `json:"usageStatistics,omitempty"`
}

type TwitterDataIngestionRuleRequest struct {
	Countries   []string `json:"countries,omitempty"`
	Description *string  `json:"description,omitempty"`
	Name        string   `json:"name"`
	SearchTerms string   `json:"searchTerms"`
}

type TwitterDataIngestionRuleResponse struct {
	Countries         []string     `json:"countries,omitempty"`
	DateCreated       *string      `json:"dateCreated,omitempty"`
	DateModified      *string      `json:"dateModified,omitempty"`
	Description       *string      `json:"description,omitempty"`
	Id                *string      `json:"id,omitempty"`
	IngestionRuleInfo *MessageInfo `json:"ingestionRuleInfo,omitempty"`
	Name              *string      `json:"name,omitempty"`
	Platform          *string      `json:"platform,omitempty"`
	SearchTerms       *string      `json:"searchTerms,omitempty"`
	SelfUri           *string      `json:"selfUri,omitempty"`
	Status            *string      `json:"status,omitempty"`
	Version           *int         `json:"version,omitempty"`
}

type TwitterDataIngestionRuleVersionResponse struct {
	Countries         []string     `json:"countries,omitempty"`
	DateCreated       *string      `json:"dateCreated,omitempty"`
	DateModified      *string      `json:"dateModified,omitempty"`
	Description       *string      `json:"description,omitempty"`
	Id                *string      `json:"id,omitempty"`
	IngestionRuleInfo *MessageInfo `json:"ingestionRuleInfo,omitempty"`
	Name              *string      `json:"name,omitempty"`
	Platform          *string      `json:"platform,omitempty"`
	SearchTerms       *string      `json:"searchTerms,omitempty"`
	SelfUri           *string      `json:"selfUri,omitempty"`
	Status            *string      `json:"status,omitempty"`
	Version           *int         `json:"version,omitempty"`
}

type TwitterDataIngestionRuleVersionResponseEntityListing struct {
	Entities    []*TwitterDataIngestionRuleVersionResponse `json:"entities,omitempty"`
	FirstUri    *string                                    `json:"firstUri,omitempty"`
	LastUri     *string                                    `json:"lastUri,omitempty"`
	NextUri     *string                                    `json:"nextUri,omitempty"`
	PageCount   *int                                       `json:"pageCount,omitempty"`
	PageNumber  *int                                       `json:"pageNumber,omitempty"`
	PageSize    *int                                       `json:"pageSize,omitempty"`
	PreviousUri *string                                    `json:"previousUri,omitempty"`
	SelfUri     *string                                    `json:"selfUri,omitempty"`
	Total       *int64                                     `json:"total,omitempty"`
}
