package events

type AudioState struct {
	CanHear  bool `json:"canHear,omitempty"`
	CanSpeak bool `json:"canSpeak,omitempty"`
}

type AudioUpdatedEvent struct {
	AudioState      *AudioState `json:"audioState,omitempty"`
	CommunicationId string      `json:"communicationId,omitempty"`
	ConversationId  string      `json:"conversationId,omitempty"`
	EventDateTime   string      `json:"eventDateTime,omitempty"`
	EventId         string      `json:"eventId,omitempty"`
}

type BatchConversationEventRequest struct {
	AudioUpdatedEvents                         []*AudioUpdatedEvent                         `json:"audioUpdatedEvents,omitempty"`
	CommunicationAnsweredEvents                []*CommunicationAnsweredEvent                `json:"communicationAnsweredEvents,omitempty"`
	CommunicationDispositionAppliedEvents      []*CommunicationDispositionAppliedEvent      `json:"communicationDispositionAppliedEvents,omitempty"`
	CommunicationEndedEvents                   []*CommunicationEndedEvent                   `json:"communicationEndedEvents,omitempty"`
	ConsultTransferEvents                      []*ConsultTransferEvent                      `json:"consultTransferEvents,omitempty"`
	EmailBeginTransmittingEvents               []*EmailBeginTransmittingEvent               `json:"emailBeginTransmittingEvents,omitempty"`
	EmailCommunicationAnsweredEvents           []*EmailCommunicationAnsweredEvent           `json:"emailCommunicationAnsweredEvents,omitempty"`
	EmailCommunicationDispositionAppliedEvents []*EmailCommunicationDispositionAppliedEvent `json:"emailCommunicationDispositionAppliedEvents,omitempty"`
	EmailCommunicationEndedEvents              []*EmailCommunicationEndedEvent              `json:"emailCommunicationEndedEvents,omitempty"`
	EmailCommunicationSentMessageEvents        []*EmailCommunicationSentMessageEvent        `json:"emailCommunicationSentMessageEvents,omitempty"`
	EmailEndTransferEvents                     []*EmailEndTransferEvent                     `json:"emailEndTransferEvents,omitempty"`
	EmailExternalEstablishedEvents             []*EmailExternalEstablishedEvent             `json:"emailExternalEstablishedEvents,omitempty"`
	EmailFlowEstablishedEvents                 []*EmailFlowEstablishedEvent                 `json:"emailFlowEstablishedEvents,omitempty"`
	EmailHoldUpdatedEvents                     []*EmailHoldUpdatedEvent                     `json:"emailHoldUpdatedEvents,omitempty"`
	EmailProgressTransferEvents                []*EmailProgressTransferEvent                `json:"emailProgressTransferEvents,omitempty"`
	EmailRoutingEstablishedEvents              []*EmailRoutingEstablishedEvent              `json:"emailRoutingEstablishedEvents,omitempty"`
	EmailRoutingTransferEvents                 []*EmailRoutingTransferEvent                 `json:"emailRoutingTransferEvents,omitempty"`
	EmailUserEstablishedEvents                 []*EmailUserEstablishedEvent                 `json:"emailUserEstablishedEvents,omitempty"`
	EmailUserTransferEvents                    []*EmailUserTransferEvent                    `json:"emailUserTransferEvents,omitempty"`
	EndConsultTransferEvents                   []*EndConsultTransferEvent                   `json:"endConsultTransferEvents,omitempty"`
	EndTransferEvents                          []*EndTransferEvent                          `json:"endTransferEvents,omitempty"`
	ExternalEstablishedEvents                  []*ExternalEstablishedEvent                  `json:"externalEstablishedEvents,omitempty"`
	HoldUpdatedEvents                          []*HoldUpdatedEvent                          `json:"holdUpdatedEvents,omitempty"`
	IvrEstablishedEvents                       []*IvrEstablishedEvent                       `json:"ivrEstablishedEvents,omitempty"`
	PhoneEstablishedEvents                     []*PhoneEstablishedEvent                     `json:"phoneEstablishedEvents,omitempty"`
	PhoneTransferEvents                        []*PhoneTransferEvent                        `json:"phoneTransferEvents,omitempty"`
	ProgressConsultTransferEvents              []*ProgressConsultTransferEvent              `json:"progressConsultTransferEvents,omitempty"`
	ProgressTransferEvents                     []*ProgressTransferEvent                     `json:"progressTransferEvents,omitempty"`
	RoutingEstablishedEvents                   []*RoutingEstablishedEvent                   `json:"routingEstablishedEvents,omitempty"`
	RoutingTransferEvents                      []*RoutingTransferEvent                      `json:"routingTransferEvents,omitempty"`
	UserEstablishedEvents                      []*UserEstablishedEvent                      `json:"userEstablishedEvents,omitempty"`
	UserTransferEvents                         []*UserTransferEvent                         `json:"userTransferEvents,omitempty"`
}

type BatchEventResponse struct {
	Errors []*EventError `json:"errors,omitempty"`
}

type BatchPredictiveRoutingCustomKpiAttributionEventRequest struct {
	CustomKpiAttributionEvents []*PredictiveRoutingCustomKpiAttributionEvent `json:"customKpiAttributionEvents,omitempty"`
}

type BatchUserPresenceEventRequest struct {
	UserPresenceEvents []*UserPresenceEvent `json:"userPresenceEvents,omitempty"`
}

type BatchUserRoutingStatusEventRequest struct {
	UserRoutingStatusEvents []*UserRoutingStatusEvent `json:"userRoutingStatusEvents,omitempty"`
}

type CommunicationAnsweredEvent struct {
	CommunicationId string `json:"communicationId,omitempty"`
	ConversationId  string `json:"conversationId,omitempty"`
	EventDateTime   string `json:"eventDateTime,omitempty"`
	EventId         string `json:"eventId,omitempty"`
}

type CommunicationDispositionAppliedEvent struct {
	Code            string   `json:"code,omitempty"`
	CommunicationId string   `json:"communicationId,omitempty"`
	ConversationId  string   `json:"conversationId,omitempty"`
	EventDateTime   string   `json:"eventDateTime,omitempty"`
	EventId         string   `json:"eventId,omitempty"`
	Notes           string   `json:"notes,omitempty"`
	Tags            []string `json:"tags,omitempty"`
}

type CommunicationEndedEvent struct {
	CommunicationId           string `json:"communicationId,omitempty"`
	ConversationId            string `json:"conversationId,omitempty"`
	DestinationConversationId string `json:"destinationConversationId,omitempty"`
	DisconnectType            string `json:"disconnectType,omitempty"`
	EventDateTime             string `json:"eventDateTime,omitempty"`
	EventId                   string `json:"eventId,omitempty"`
}

type ConsultTransferEvent struct {
	ConversationId             string `json:"conversationId,omitempty"`
	DestinationCommunicationId string `json:"destinationCommunicationId,omitempty"`
	EventDateTime              string `json:"eventDateTime,omitempty"`
	EventId                    string `json:"eventId,omitempty"`
	InitiatingCommunicationId  string `json:"initiatingCommunicationId,omitempty"`
	ObjectCommunicationId      string `json:"objectCommunicationId,omitempty"`
}

type EmailBeginTransmittingEvent struct {
	CommunicationId string `json:"communicationId,omitempty"`
	ConversationId  string `json:"conversationId,omitempty"`
	EventDateTime   string `json:"eventDateTime,omitempty"`
	EventId         string `json:"eventId,omitempty"`
}

type EmailCommunicationAnsweredEvent struct {
	CommunicationId string `json:"communicationId,omitempty"`
	ConversationId  string `json:"conversationId,omitempty"`
	EventDateTime   string `json:"eventDateTime,omitempty"`
	EventId         string `json:"eventId,omitempty"`
}

type EmailCommunicationDispositionAppliedEvent struct {
	Code            string   `json:"code,omitempty"`
	CommunicationId string   `json:"communicationId,omitempty"`
	ConversationId  string   `json:"conversationId,omitempty"`
	EventDateTime   string   `json:"eventDateTime,omitempty"`
	EventId         string   `json:"eventId,omitempty"`
	Notes           string   `json:"notes,omitempty"`
	Tags            []string `json:"tags,omitempty"`
}

type EmailCommunicationEndedEvent struct {
	CommunicationId string `json:"communicationId,omitempty"`
	ConversationId  string `json:"conversationId,omitempty"`
	DisconnectType  string `json:"disconnectType,omitempty"`
	EventDateTime   string `json:"eventDateTime,omitempty"`
	EventId         string `json:"eventId,omitempty"`
}

type EmailCommunicationSentMessageEvent struct {
	CommunicationId string `json:"communicationId,omitempty"`
	ConversationId  string `json:"conversationId,omitempty"`
	EventDateTime   string `json:"eventDateTime,omitempty"`
	EventId         string `json:"eventId,omitempty"`
}

type EmailEndTransferEvent struct {
	CommandId             string `json:"commandId,omitempty"`
	ConversationId        string `json:"conversationId,omitempty"`
	EventDateTime         string `json:"eventDateTime,omitempty"`
	EventId               string `json:"eventId,omitempty"`
	FinalState            string `json:"finalState,omitempty"`
	ObjectCommunicationId string `json:"objectCommunicationId,omitempty"`
}

type EmailExternalEstablishedEvent struct {
	CommunicationId      string                     `json:"communicationId,omitempty"`
	ConversationId       string                     `json:"conversationId,omitempty"`
	DisplayName          string                     `json:"displayName,omitempty"`
	EventDateTime        string                     `json:"eventDateTime,omitempty"`
	EventId              string                     `json:"eventId,omitempty"`
	IncludeMessage       bool                       `json:"includeMessage,omitempty"`
	InitialConfiguration *EmailInitialConfiguration `json:"initialConfiguration,omitempty"`
	SourceConfiguration  *SourceConfiguration       `json:"sourceConfiguration,omitempty"`
}

type EmailFlowEstablishedEvent struct {
	CommunicationId      string                     `json:"communicationId,omitempty"`
	ConversationId       string                     `json:"conversationId,omitempty"`
	EventDateTime        string                     `json:"eventDateTime,omitempty"`
	EventId              string                     `json:"eventId,omitempty"`
	InitialConfiguration *EmailInitialConfiguration `json:"initialConfiguration,omitempty"`
	SourceConfiguration  *SourceConfiguration       `json:"sourceConfiguration,omitempty"`
}

type EmailHoldUpdatedEvent struct {
	CommunicationId string `json:"communicationId,omitempty"`
	ConversationId  string `json:"conversationId,omitempty"`
	EventDateTime   string `json:"eventDateTime,omitempty"`
	EventId         string `json:"eventId,omitempty"`
	Held            bool   `json:"held,omitempty"`
}

type EmailInitialConfiguration struct {
	AdditionalInfo  map[string]any `json:"additionalInfo,omitempty"`
	Alerting        bool           `json:"alerting,omitempty"`
	Bcc             []string       `json:"bcc,omitempty"`
	Cc              []string       `json:"cc,omitempty"`
	From            string         `json:"from,omitempty"`
	Held            bool           `json:"held,omitempty"`
	Inbound         bool           `json:"inbound,omitempty"`
	InvitedBy       string         `json:"invitedBy,omitempty"`
	PreviousEmailId string         `json:"previousEmailId,omitempty"`
	Subject         string         `json:"subject,omitempty"`
	To              string         `json:"to,omitempty"`
}

type EmailProgressTransferEvent struct {
	CommandId                  string `json:"commandId,omitempty"`
	ConversationId             string `json:"conversationId,omitempty"`
	DestinationCommunicationId string `json:"destinationCommunicationId,omitempty"`
	EventDateTime              string `json:"eventDateTime,omitempty"`
	EventId                    string `json:"eventId,omitempty"`
	ObjectCommunicationId      string `json:"objectCommunicationId,omitempty"`
}

type EmailRoutingEstablishedEvent struct {
	CommunicationId      string                     `json:"communicationId,omitempty"`
	ConversationId       string                     `json:"conversationId,omitempty"`
	EventDateTime        string                     `json:"eventDateTime,omitempty"`
	EventId              string                     `json:"eventId,omitempty"`
	InitialConfiguration *EmailInitialConfiguration `json:"initialConfiguration,omitempty"`
	Label                string                     `json:"label,omitempty"`
	LanguageId           string                     `json:"languageId,omitempty"`
	QueueId              string                     `json:"queueId,omitempty"`
	SkillIds             []string                   `json:"skillIds,omitempty"`
	SourceConfiguration  *SourceConfiguration       `json:"sourceConfiguration,omitempty"`
}

type EmailRoutingTransferEvent struct {
	CommandId                 string   `json:"commandId,omitempty"`
	ConversationId            string   `json:"conversationId,omitempty"`
	DestinationQueueId        string   `json:"destinationQueueId,omitempty"`
	EventDateTime             string   `json:"eventDateTime,omitempty"`
	EventId                   string   `json:"eventId,omitempty"`
	InitiatingCommunicationId string   `json:"initiatingCommunicationId,omitempty"`
	LanguageId                string   `json:"languageId,omitempty"`
	ObjectCommunicationId     string   `json:"objectCommunicationId,omitempty"`
	SkillIds                  []string `json:"skillIds,omitempty"`
	TargetCommunicationId     string   `json:"targetCommunicationId,omitempty"`
	TransferType              string   `json:"transferType,omitempty"`
}

type EmailUserEstablishedEvent struct {
	AfterCallWorkRequired bool                       `json:"afterCallWorkRequired,omitempty"`
	CommunicationId       string                     `json:"communicationId,omitempty"`
	ConversationId        string                     `json:"conversationId,omitempty"`
	EventDateTime         string                     `json:"eventDateTime,omitempty"`
	EventId               string                     `json:"eventId,omitempty"`
	InitialConfiguration  *EmailInitialConfiguration `json:"initialConfiguration,omitempty"`
	QueueId               string                     `json:"queueId,omitempty"`
	SourceConfiguration   *SourceConfiguration       `json:"sourceConfiguration,omitempty"`
	UserId                string                     `json:"userId,omitempty"`
}

type EmailUserTransferEvent struct {
	CommandId                 string `json:"commandId,omitempty"`
	ConversationId            string `json:"conversationId,omitempty"`
	DestinationUserId         string `json:"destinationUserId,omitempty"`
	EventDateTime             string `json:"eventDateTime,omitempty"`
	EventId                   string `json:"eventId,omitempty"`
	InitiatingCommunicationId string `json:"initiatingCommunicationId,omitempty"`
	ObjectCommunicationId     string `json:"objectCommunicationId,omitempty"`
	TargetCommunicationId     string `json:"targetCommunicationId,omitempty"`
	TransferType              string `json:"transferType,omitempty"`
}

type EndConsultTransferEvent struct {
	ConversationId string `json:"conversationId,omitempty"`
	EventDateTime  string `json:"eventDateTime,omitempty"`
	EventId        string `json:"eventId,omitempty"`
}

type EndTransferEvent struct {
	CommandId             string `json:"commandId,omitempty"`
	ConversationId        string `json:"conversationId,omitempty"`
	EventDateTime         string `json:"eventDateTime,omitempty"`
	EventId               string `json:"eventId,omitempty"`
	FinalState            string `json:"finalState,omitempty"`
	ObjectCommunicationId string `json:"objectCommunicationId,omitempty"`
}

type EventError struct {
	EventId   string `json:"eventId,omitempty"`
	Message   string `json:"message,omitempty"`
	Retryable bool   `json:"retryable,omitempty"`
}

type ExternalEstablishedEvent struct {
	Ani                  string                `json:"ani,omitempty"`
	AniName              string                `json:"aniName,omitempty"`
	CommunicationId      string                `json:"communicationId,omitempty"`
	ConversationId       string                `json:"conversationId,omitempty"`
	Dnis                 string                `json:"dnis,omitempty"`
	DnisName             string                `json:"dnisName,omitempty"`
	EventDateTime        string                `json:"eventDateTime,omitempty"`
	EventId              string                `json:"eventId,omitempty"`
	InitialConfiguration *InitialConfiguration `json:"initialConfiguration,omitempty"`
	SourceConfiguration  *SourceConfiguration  `json:"sourceConfiguration,omitempty"`
}

type HoldUpdatedEvent struct {
	CommunicationId string `json:"communicationId,omitempty"`
	ConversationId  string `json:"conversationId,omitempty"`
	EventDateTime   string `json:"eventDateTime,omitempty"`
	EventId         string `json:"eventId,omitempty"`
	Held            bool   `json:"held,omitempty"`
}

type InitialConfiguration struct {
	AdditionalInfo  map[string]any `json:"additionalInfo,omitempty"`
	Alerting        bool           `json:"alerting,omitempty"`
	AudioState      *AudioState    `json:"audioState,omitempty"`
	Inbound         bool           `json:"inbound,omitempty"`
	InvitedBy       string         `json:"invitedBy,omitempty"`
	RecordingActive bool           `json:"recordingActive,omitempty"`
}

type IvrEstablishedEvent struct {
	Ani                  string                `json:"ani,omitempty"`
	CommunicationId      string                `json:"communicationId,omitempty"`
	ConversationId       string                `json:"conversationId,omitempty"`
	Dnis                 string                `json:"dnis,omitempty"`
	EventDateTime        string                `json:"eventDateTime,omitempty"`
	EventId              string                `json:"eventId,omitempty"`
	InitialConfiguration *InitialConfiguration `json:"initialConfiguration,omitempty"`
	IvrName              string                `json:"ivrName,omitempty"`
	IvrPhoneNumber       string                `json:"ivrPhoneNumber,omitempty"`
	SourceConfiguration  *SourceConfiguration  `json:"sourceConfiguration,omitempty"`
}

type PhoneEstablishedEvent struct {
	Ani                  string                `json:"ani,omitempty"`
	CommunicationId      string                `json:"communicationId,omitempty"`
	ConversationId       string                `json:"conversationId,omitempty"`
	Dnis                 string                `json:"dnis,omitempty"`
	EventDateTime        string                `json:"eventDateTime,omitempty"`
	EventId              string                `json:"eventId,omitempty"`
	InitialConfiguration *InitialConfiguration `json:"initialConfiguration,omitempty"`
	PhoneNumber          string                `json:"phoneNumber,omitempty"`
	SourceConfiguration  *SourceConfiguration  `json:"sourceConfiguration,omitempty"`
}

type PhoneTransferEvent struct {
	CommandId                 string `json:"commandId,omitempty"`
	ConversationId            string `json:"conversationId,omitempty"`
	DestinationPhoneNumber    string `json:"destinationPhoneNumber,omitempty"`
	EventDateTime             string `json:"eventDateTime,omitempty"`
	EventId                   string `json:"eventId,omitempty"`
	InitiatingCommunicationId string `json:"initiatingCommunicationId,omitempty"`
	ObjectCommunicationId     string `json:"objectCommunicationId,omitempty"`
	TargetCommunicationId     string `json:"targetCommunicationId,omitempty"`
	TransferType              string `json:"transferType,omitempty"`
}

type PredictiveRoutingCustomKpiAttributionEvent struct {
	AgentId           string  `json:"agentId,omitempty"`
	AssociatedValue   float64 `json:"associatedValue,omitempty"`
	ConversationId    string  `json:"conversationId,omitempty"`
	EventDateTime     string  `json:"eventDateTime,omitempty"`
	EventId           string  `json:"eventId,omitempty"`
	ExternalContactId string  `json:"externalContactId,omitempty"`
	KpiId             string  `json:"kpiId,omitempty"`
}

type ProgressConsultTransferEvent struct {
	ConversationId             string `json:"conversationId,omitempty"`
	DestinationCommunicationId string `json:"destinationCommunicationId,omitempty"`
	EventDateTime              string `json:"eventDateTime,omitempty"`
	EventId                    string `json:"eventId,omitempty"`
	InitiatingCommunicationId  string `json:"initiatingCommunicationId,omitempty"`
	ObjectCommunicationId      string `json:"objectCommunicationId,omitempty"`
}

type ProgressTransferEvent struct {
	CommandId                  string `json:"commandId,omitempty"`
	ConversationId             string `json:"conversationId,omitempty"`
	DestinationCommunicationId string `json:"destinationCommunicationId,omitempty"`
	EventDateTime              string `json:"eventDateTime,omitempty"`
	EventId                    string `json:"eventId,omitempty"`
	ObjectCommunicationId      string `json:"objectCommunicationId,omitempty"`
}

type RoutingEstablishedEvent struct {
	Ani                  string                `json:"ani,omitempty"`
	CommunicationId      string                `json:"communicationId,omitempty"`
	ConversationId       string                `json:"conversationId,omitempty"`
	Dnis                 string                `json:"dnis,omitempty"`
	EventDateTime        string                `json:"eventDateTime,omitempty"`
	EventId              string                `json:"eventId,omitempty"`
	InitialConfiguration *InitialConfiguration `json:"initialConfiguration,omitempty"`
	LanguageId           string                `json:"languageId,omitempty"`
	PhoneNumber          string                `json:"phoneNumber,omitempty"`
	QueueId              string                `json:"queueId,omitempty"`
	SkillIds             []string              `json:"skillIds,omitempty"`
	SourceConfiguration  *SourceConfiguration  `json:"sourceConfiguration,omitempty"`
}

type RoutingTransferEvent struct {
	CommandId                 string   `json:"commandId,omitempty"`
	ConversationId            string   `json:"conversationId,omitempty"`
	DestinationQueueId        string   `json:"destinationQueueId,omitempty"`
	EventDateTime             string   `json:"eventDateTime,omitempty"`
	EventId                   string   `json:"eventId,omitempty"`
	InitiatingCommunicationId string   `json:"initiatingCommunicationId,omitempty"`
	LanguageId                string   `json:"languageId,omitempty"`
	ObjectCommunicationId     string   `json:"objectCommunicationId,omitempty"`
	SkillIds                  []string `json:"skillIds,omitempty"`
	TargetCommunicationId     string   `json:"targetCommunicationId,omitempty"`
	TransferType              string   `json:"transferType,omitempty"`
}

type SourceConfiguration struct {
	InteractionId string `json:"interactionId,omitempty"`
	SourceId      string `json:"sourceId,omitempty"`
	TagId         string `json:"tagId,omitempty"`
}

type UserEstablishedEvent struct {
	AfterCallWorkRequired bool                  `json:"afterCallWorkRequired,omitempty"`
	Ani                   string                `json:"ani,omitempty"`
	CommunicationId       string                `json:"communicationId,omitempty"`
	ConversationId        string                `json:"conversationId,omitempty"`
	Dnis                  string                `json:"dnis,omitempty"`
	EventDateTime         string                `json:"eventDateTime,omitempty"`
	EventId               string                `json:"eventId,omitempty"`
	InitialConfiguration  *InitialConfiguration `json:"initialConfiguration,omitempty"`
	PhoneNumber           string                `json:"phoneNumber,omitempty"`
	QueueId               string                `json:"queueId,omitempty"`
	SourceConfiguration   *SourceConfiguration  `json:"sourceConfiguration,omitempty"`
	StationId             string                `json:"stationId,omitempty"`
	UserId                string                `json:"userId,omitempty"`
}

type UserPresenceEvent struct {
	EventDateTime        string `json:"eventDateTime,omitempty"`
	EventId              string `json:"eventId,omitempty"`
	Message              string `json:"message,omitempty"`
	PresenceDefinitionId string `json:"presenceDefinitionId,omitempty"`
	SourceId             string `json:"sourceId,omitempty"`
	UserId               string `json:"userId,omitempty"`
}

type UserRoutingStatusEvent struct {
	AgentId       string `json:"agentId,omitempty"`
	EventDateTime string `json:"eventDateTime,omitempty"`
	EventId       string `json:"eventId,omitempty"`
	SourceId      string `json:"sourceId,omitempty"`
	Status        string `json:"status,omitempty"`
}

type UserTransferEvent struct {
	CommandId                 string `json:"commandId,omitempty"`
	ConversationId            string `json:"conversationId,omitempty"`
	DestinationUserId         string `json:"destinationUserId,omitempty"`
	EventDateTime             string `json:"eventDateTime,omitempty"`
	EventId                   string `json:"eventId,omitempty"`
	InitiatingCommunicationId string `json:"initiatingCommunicationId,omitempty"`
	ObjectCommunicationId     string `json:"objectCommunicationId,omitempty"`
	TargetCommunicationId     string `json:"targetCommunicationId,omitempty"`
	TransferType              string `json:"transferType,omitempty"`
}
