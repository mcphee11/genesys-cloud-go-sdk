package textbots

type AmazonLexRequest struct {
	RequestAttributes map[string]any `json:"requestAttributes,omitempty"`
	SessionAttributes map[string]any `json:"sessionAttributes,omitempty"`
}

type BotSearchResponse struct {
	BotType             string `json:"botType,omitempty"`
	Description         string `json:"description,omitempty"`
	Id                  string `json:"id,omitempty"`
	Name                string `json:"name,omitempty"`
	SelfUri             string `json:"selfUri,omitempty"`
	VirtualAgentEnabled bool   `json:"virtualAgentEnabled,omitempty"`
}

type BotSearchResponseEntityListing struct {
	Entities []*BotSearchResponse `json:"entities,omitempty"`
}

type ConversationContentAttachment struct {
	ContentSizeBytes int64  `json:"contentSizeBytes,omitempty"`
	Filename         string `json:"filename,omitempty"`
	Id               string `json:"id,omitempty"`
	MediaType        string `json:"mediaType,omitempty"`
	Mime             string `json:"mime,omitempty"`
	Sha256           string `json:"sha256,omitempty"`
	Text             string `json:"text,omitempty"`
	Url              string `json:"url,omitempty"`
}

type ConversationContentButtonResponse struct {
	OriginatingMessageId string `json:"originatingMessageId,omitempty"`
	Payload              string `json:"payload,omitempty"`
	Text                 string `json:"text,omitempty"`
	Type                 string `json:"type,omitempty"`
}

type ConversationContentCard struct {
	Actions       []*ConversationContentCardAction `json:"actions,omitempty"`
	DefaultAction *ConversationContentCardAction   `json:"defaultAction,omitempty"`
	Description   string                           `json:"description,omitempty"`
	Image         string                           `json:"image,omitempty"`
	Title         string                           `json:"title,omitempty"`
	Video         string                           `json:"video,omitempty"`
}

type ConversationContentCardAction struct {
	Payload string `json:"payload,omitempty"`
	Text    string `json:"text,omitempty"`
	Type    string `json:"type,omitempty"`
	Url     string `json:"url,omitempty"`
}

type ConversationContentCarousel struct {
	Cards []*ConversationContentCard `json:"cards,omitempty"`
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

type ConversationContentInteractiveApplication struct {
	Name            string                                   `json:"name,omitempty"`
	ReceivedMessage *ConversationContentReceivedReplyMessage `json:"receivedMessage,omitempty"`
	ReplyMessage    *ConversationContentReceivedReplyMessage `json:"replyMessage,omitempty"`
	Url             string                                   `json:"url,omitempty"`
}

type ConversationContentIntroduction struct {
	ButtonText string `json:"buttonText,omitempty"`
	ImageUrl   string `json:"imageUrl,omitempty"`
	Subtitle   string `json:"subtitle,omitempty"`
	Title      string `json:"title,omitempty"`
}

type ConversationContentLineItem struct {
	Description string  `json:"description,omitempty"`
	Identifier  string  `json:"identifier,omitempty"`
	Name        string  `json:"name,omitempty"`
	Price       float64 `json:"price,omitempty"`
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

type ConversationContentNotificationResponse struct {
	NotificationStatus   string `json:"notificationStatus,omitempty"`
	NotificationText     string `json:"notificationText,omitempty"`
	OriginatingMessageId string `json:"originatingMessageId,omitempty"`
	ReferenceId          string `json:"referenceId,omitempty"`
}

type ConversationContentNotificationTemplate struct {
	Body     *ConversationNotificationTemplateBody     `json:"body,omitempty"`
	Buttons  []*ConversationNotificationTemplateButton `json:"buttons,omitempty"`
	Footer   *ConversationNotificationTemplateFooter   `json:"footer,omitempty"`
	Header   *ConversationNotificationTemplateHeader   `json:"header,omitempty"`
	Id       string                                    `json:"id,omitempty"`
	Language string                                    `json:"language,omitempty"`
}

type ConversationContentPaymentRequest struct {
	CountryCode           string                                     `json:"countryCode,omitempty"`
	CurrencyCode          string                                     `json:"currencyCode,omitempty"`
	LineItems             []*ConversationContentLineItem             `json:"lineItems,omitempty"`
	OrderTotal            float64                                    `json:"orderTotal,omitempty"`
	PaymentPlatform       string                                     `json:"paymentPlatform,omitempty"`
	ReceivedMessage       *ConversationContentReceivedReplyMessage   `json:"receivedMessage,omitempty"`
	ReplyMessage          *ConversationContentReceivedReplyMessage   `json:"replyMessage,omitempty"`
	RequiredContactFields []*ConversationContentRequiredContactField `json:"requiredContactFields,omitempty"`
	ShippingOptions       []*ConversationContentLineItem             `json:"shippingOptions,omitempty"`
}

type ConversationContentPaymentResponse struct {
	FailureReason        string `json:"failureReason,omitempty"`
	OriginatingMessageId string `json:"originatingMessageId,omitempty"`
	PaymentStatus        string `json:"paymentStatus,omitempty"`
}

type ConversationContentPush struct {
	DeviceToken             string                                     `json:"deviceToken,omitempty"`
	DeviceTokenId           string                                     `json:"deviceTokenId,omitempty"`
	DeviceType              string                                     `json:"deviceType,omitempty"`
	Expiration              int64                                      `json:"expiration,omitempty"`
	FailedMessages          []*ConversationPushFailedMessageReferences `json:"failedMessages,omitempty"`
	NotificationMessage     *ConversationPushNotificationMessageLabel  `json:"notificationMessage,omitempty"`
	PushProviderIntegration *ConversationPushProviderIntegration       `json:"pushProviderIntegration,omitempty"`
}

type ConversationContentQuickReply struct {
	Action      string `json:"action,omitempty"`
	Image       string `json:"image,omitempty"`
	Payload     string `json:"payload,omitempty"`
	SummaryText string `json:"summaryText,omitempty"`
	Text        string `json:"text,omitempty"`
}

type ConversationContentQuickReplyV2 struct {
	Actions []*ConversationContentQuickReply `json:"actions,omitempty"`
	Title   string                           `json:"title,omitempty"`
}

type ConversationContentReaction struct {
	Count        int    `json:"count,omitempty"`
	ReactionType string `json:"reactionType,omitempty"`
}

type ConversationContentReceivedReplyMessage struct {
	ButtonLabel string `json:"buttonLabel,omitempty"`
	Header      string `json:"header,omitempty"`
	ImageUrl    string `json:"imageUrl,omitempty"`
	Subtitle    string `json:"subtitle,omitempty"`
	Title       string `json:"title,omitempty"`
}

type ConversationContentRequiredContactField struct {
	ContactField string `json:"contactField,omitempty"`
}

type ConversationContentStory struct {
	ReplyToId string `json:"replyToId,omitempty"`
	Type      string `json:"type,omitempty"`
	Url       string `json:"url,omitempty"`
}

type ConversationContentText struct {
	Body string `json:"body,omitempty"`
	Type string `json:"type,omitempty"`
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

type ConversationEventCoBrowse struct {
	SessionId        string `json:"sessionId,omitempty"`
	SessionJoinToken string `json:"sessionJoinToken,omitempty"`
	Type             string `json:"type,omitempty"`
}

type ConversationEventPresence struct {
	ReceivedMessage *ConversationContentReceivedReplyMessage `json:"receivedMessage,omitempty"`
	ReplyMessage    *ConversationContentReceivedReplyMessage `json:"replyMessage,omitempty"`
	Type            string                                   `json:"type,omitempty"`
}

type ConversationEventTyping struct {
	Duration int64  `json:"duration,omitempty"`
	Type     string `json:"type,omitempty"`
}

type ConversationEventVideo struct {
	Jwt        string `json:"jwt,omitempty"`
	OfferingId string `json:"offeringId,omitempty"`
	Type       string `json:"type,omitempty"`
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

type ConversationMessageContent struct {
	Attachment             *ConversationContentAttachment             `json:"attachment,omitempty"`
	ButtonResponse         *ConversationContentButtonResponse         `json:"buttonResponse,omitempty"`
	Card                   *ConversationContentCard                   `json:"card,omitempty"`
	Carousel               *ConversationContentCarousel               `json:"carousel,omitempty"`
	ContentType            string                                     `json:"contentType,omitempty"`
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
	EventType string                     `json:"eventType,omitempty"`
	Presence  *ConversationEventPresence `json:"presence,omitempty"`
	Typing    *ConversationEventTyping   `json:"typing,omitempty"`
	Video     *ConversationEventVideo    `json:"video,omitempty"`
}

type ConversationNotificationTemplateBody struct {
	Parameters []*ConversationNotificationTemplateParameter `json:"parameters,omitempty"`
	Text       string                                       `json:"text,omitempty"`
}

type ConversationNotificationTemplateButton struct {
	Index       int64                                        `json:"index,omitempty"`
	Parameters  []*ConversationNotificationTemplateParameter `json:"parameters,omitempty"`
	Payload     string                                       `json:"payload,omitempty"`
	PhoneNumber string                                       `json:"phoneNumber,omitempty"`
	Text        string                                       `json:"text,omitempty"`
	Type        string                                       `json:"type,omitempty"`
	Url         string                                       `json:"url,omitempty"`
}

type ConversationNotificationTemplateFooter struct {
	Text string `json:"text,omitempty"`
}

type ConversationNotificationTemplateHeader struct {
	Media      *ConversationContentAttachment               `json:"media,omitempty"`
	Parameters []*ConversationNotificationTemplateParameter `json:"parameters,omitempty"`
	Text       string                                       `json:"text,omitempty"`
	Type       string                                       `json:"type,omitempty"`
}

type ConversationNotificationTemplateParameter struct {
	Name string `json:"name,omitempty"`
	Text string `json:"text,omitempty"`
}

type ConversationPushFailedMessageReferences struct {
	Id string `json:"id,omitempty"`
}

type ConversationPushNotificationMessageLabel struct {
	Body  string `json:"body,omitempty"`
	Title string `json:"title,omitempty"`
}

type ConversationPushProviderIntegration struct {
	Id       string `json:"id,omitempty"`
	Provider string `json:"provider,omitempty"`
}

type Format struct {
	Flags []string `json:"flags,omitempty"`
}

type GenesysBotConnector struct {
	QueryParameters map[string]any `json:"queryParameters,omitempty"`
}

type GoogleDialogflowCustomSettings struct {
	Environment            string         `json:"environment,omitempty"`
	EventInputParameters   map[string]any `json:"eventInputParameters,omitempty"`
	EventName              string         `json:"eventName,omitempty"`
	WebhookQueryParameters map[string]any `json:"webhookQueryParameters,omitempty"`
}

type NuanceMixDlgSettings struct {
	ChannelId       string         `json:"channelId,omitempty"`
	InputParameters map[string]any `json:"inputParameters,omitempty"`
}

type PostTextMessage struct {
	Content []*ConversationMessageContent `json:"content,omitempty"`
	Text    string                        `json:"text,omitempty"`
	Type    string                        `json:"type,omitempty"`
}

type PostTextRequest struct {
	AmazonLexRequest         *AmazonLexRequest               `json:"amazonLexRequest,omitempty"`
	BotAlias                 string                          `json:"botAlias,omitempty"`
	BotChannels              []string                        `json:"botChannels,omitempty"`
	BotCorrelationId         string                          `json:"botCorrelationId,omitempty"`
	BotId                    string                          `json:"botId,omitempty"`
	BotSessionId             string                          `json:"botSessionId,omitempty"`
	BotSessionTimeoutMinutes int                             `json:"botSessionTimeoutMinutes,omitempty"`
	GenesysBotConnector      *GenesysBotConnector            `json:"genesysBotConnector,omitempty"`
	GoogleDialogflow         *GoogleDialogflowCustomSettings `json:"googleDialogflow,omitempty"`
	IntegrationId            string                          `json:"integrationId,omitempty"`
	LanguageCode             string                          `json:"languageCode,omitempty"`
	MessagingPlatformType    string                          `json:"messagingPlatformType,omitempty"`
	NuanceMixDlg             *NuanceMixDlgSettings           `json:"nuanceMixDlg,omitempty"`
	PostTextMessage          *PostTextMessage                `json:"postTextMessage,omitempty"`
}

type PostTextResponse struct {
	AmazonLex           map[string]any     `json:"amazonLex,omitempty"`
	BotCorrelationId    string             `json:"botCorrelationId,omitempty"`
	BotState            string             `json:"botState,omitempty"`
	GenesysBotConnector map[string]any     `json:"genesysBotConnector,omitempty"`
	GenesysDialogEngine map[string]any     `json:"genesysDialogEngine,omitempty"`
	GoogleDialogFlow    map[string]any     `json:"googleDialogFlow,omitempty"`
	IntentName          string             `json:"intentName,omitempty"`
	NuanceMixDlg        map[string]any     `json:"nuanceMixDlg,omitempty"`
	ReplyMessages       []*PostTextMessage `json:"replyMessages,omitempty"`
	Slots               map[string]any     `json:"slots,omitempty"`
}

type TextBotChannel struct {
	InputModes  []string          `json:"inputModes,omitempty"`
	Name        string            `json:"name,omitempty"`
	OutputModes []string          `json:"outputModes,omitempty"`
	UserAgent   *TextBotUserAgent `json:"userAgent,omitempty"`
}

type TextBotDisconnectAction struct {
	FlowLocation       *TextBotFlowLocation  `json:"flowLocation,omitempty"`
	FlowOutcomes       []*TextBotFlowOutcome `json:"flowOutcomes,omitempty"`
	Reason             string                `json:"reason,omitempty"`
	ReasonExtendedInfo string                `json:"reasonExtendedInfo,omitempty"`
}

type TextBotErrorInputEvent struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

type TextBotExitAction struct {
	ActiveIntent       string                  `json:"activeIntent,omitempty"`
	FlowLocation       *TextBotFlowLocation    `json:"flowLocation,omitempty"`
	FlowOutcomes       []*TextBotFlowOutcome   `json:"flowOutcomes,omitempty"`
	OutputData         *TextBotInputOutputData `json:"outputData,omitempty"`
	Reason             string                  `json:"reason,omitempty"`
	ReasonExtendedInfo string                  `json:"reasonExtendedInfo,omitempty"`
}

type TextBotFlow struct {
	Id string `json:"id,omitempty"`
}

type TextBotFlowLaunchRequest struct {
	Channel           *TextBotChannel         `json:"channel,omitempty"`
	ConversationId    string                  `json:"conversationId,omitempty"`
	ExternalSessionId string                  `json:"externalSessionId,omitempty"`
	Flow              *TextBotFlow            `json:"flow,omitempty"`
	InputData         *TextBotInputOutputData `json:"inputData,omitempty"`
	Language          string                  `json:"language,omitempty"`
}

type TextBotFlowLaunchResponse struct {
	Id string `json:"id,omitempty"`
}

type TextBotFlowLocation struct {
	ActionName   string `json:"actionName,omitempty"`
	ActionNumber int    `json:"actionNumber,omitempty"`
	SequenceName string `json:"sequenceName,omitempty"`
}

type TextBotFlowMilestone struct {
	DateReached string `json:"dateReached,omitempty"`
	Id          string `json:"id,omitempty"`
	Sequence    int64  `json:"sequence,omitempty"`
}

type TextBotFlowOutcome struct {
	DateEnd      string                  `json:"dateEnd,omitempty"`
	DateStart    string                  `json:"dateStart,omitempty"`
	Milestones   []*TextBotFlowMilestone `json:"milestones,omitempty"`
	OutcomeId    string                  `json:"outcomeId,omitempty"`
	OutcomeValue string                  `json:"outcomeValue,omitempty"`
}

type TextBotFlowTurnRequest struct {
	InputEventError     *TextBotErrorInputEvent      `json:"inputEventError,omitempty"`
	InputEventRichMedia *TextBotsRichMediaInputEvent `json:"inputEventRichMedia,omitempty"`
	InputEventType      string                       `json:"inputEventType,omitempty"`
	InputEventUserInput *TextBotUserInputEvent       `json:"inputEventUserInput,omitempty"`
	PreviousTurn        *TextBotTurnReference        `json:"previousTurn,omitempty"`
}

type TextBotFlowTurnResponse struct {
	Id                     string                     `json:"id,omitempty"`
	NextActionDisconnect   *TextBotDisconnectAction   `json:"nextActionDisconnect,omitempty"`
	NextActionExit         *TextBotExitAction         `json:"nextActionExit,omitempty"`
	NextActionType         string                     `json:"nextActionType,omitempty"`
	NextActionWaitForInput *TextBotWaitForInputAction `json:"nextActionWaitForInput,omitempty"`
	PreviousTurn           *TextBotTurnReference      `json:"previousTurn,omitempty"`
	Prompts                *TextBotOutputPrompts      `json:"prompts,omitempty"`
}

type TextBotInputOutputData struct {
	Variables map[string]any `json:"variables,omitempty"`
}

type TextBotModeConstraints struct {
	Text *TextBotTextModeConstraints `json:"text,omitempty"`
}

type TextBotModeOutputPrompts struct {
	Segments []*TextBotPromptSegment `json:"segments,omitempty"`
}

type TextBotOutputPrompts struct {
	OutputLanguage string                    `json:"outputLanguage,omitempty"`
	TextPrompts    *TextBotModeOutputPrompts `json:"textPrompts,omitempty"`
}

type TextBotPromptSegment struct {
	Content []*ConversationMessageContent `json:"content,omitempty"`
	Format  *Format                       `json:"format,omitempty"`
	Text    string                        `json:"text,omitempty"`
	Type    string                        `json:"type,omitempty"`
}

type TextBotTextModeConstraints struct {
	LanguagePreferences        []string `json:"languagePreferences,omitempty"`
	NoInputTimeoutMilliseconds int      `json:"noInputTimeoutMilliseconds,omitempty"`
}

type TextBotTranscript struct {
	Confidence float32 `json:"confidence,omitempty"`
	Text       string  `json:"text,omitempty"`
}

type TextBotTurnReference struct {
	Id string `json:"id,omitempty"`
}

type TextBotUserAgent struct {
	Name string `json:"name,omitempty"`
}

type TextBotUserInputAlternative struct {
	Transcript *TextBotTranscript `json:"transcript,omitempty"`
}

type TextBotUserInputEvent struct {
	Alternatives []*TextBotUserInputAlternative `json:"alternatives,omitempty"`
	Mode         string                         `json:"mode,omitempty"`
}

type TextBotWaitForInputAction struct {
	ModeConstraints *TextBotModeConstraints `json:"modeConstraints,omitempty"`
}

type TextBotsRichMediaInputEvent struct {
	Inputs   []*ConversationMessageContent `json:"inputs,omitempty"`
	Messages []*ConversationMessageEvent   `json:"messages,omitempty"`
}
