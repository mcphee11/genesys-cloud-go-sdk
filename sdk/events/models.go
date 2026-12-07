package events

type AudioState struct {
	CanHear  *bool `json:"canHear,omitempty"`
	CanSpeak *bool `json:"canSpeak,omitempty"`
}

type AudioUpdatedEvent struct {
	AudioState      *AudioState `json:"audioState"`
	CommunicationId string      `json:"communicationId"`
	ConversationId  string      `json:"conversationId"`
	EventDateTime   string      `json:"eventDateTime"`
	EventId         string      `json:"eventId"`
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
	CommunicationId string `json:"communicationId"`
	ConversationId  string `json:"conversationId"`
	EventDateTime   string `json:"eventDateTime"`
	EventId         string `json:"eventId"`
}

type CommunicationDispositionAppliedEvent struct {
	Code            *string  `json:"code,omitempty"`
	CommunicationId string   `json:"communicationId"`
	ConversationId  string   `json:"conversationId"`
	EventDateTime   string   `json:"eventDateTime"`
	EventId         string   `json:"eventId"`
	Notes           *string  `json:"notes,omitempty"`
	Tags            []string `json:"tags,omitempty"`
}

type CommunicationEndedEvent struct {
	CommunicationId           string  `json:"communicationId"`
	ConversationId            string  `json:"conversationId"`
	DestinationConversationId *string `json:"destinationConversationId,omitempty"`
	DisconnectType            string  `json:"disconnectType"`
	EventDateTime             string  `json:"eventDateTime"`
	EventId                   string  `json:"eventId"`
}

type ConsultTransferEvent struct {
	ConversationId             string `json:"conversationId"`
	DestinationCommunicationId string `json:"destinationCommunicationId"`
	EventDateTime              string `json:"eventDateTime"`
	EventId                    string `json:"eventId"`
	InitiatingCommunicationId  string `json:"initiatingCommunicationId"`
	ObjectCommunicationId      string `json:"objectCommunicationId"`
}

type EmailBeginTransmittingEvent struct {
	CommunicationId string `json:"communicationId"`
	ConversationId  string `json:"conversationId"`
	EventDateTime   string `json:"eventDateTime"`
	EventId         string `json:"eventId"`
}

type EmailCommunicationAnsweredEvent struct {
	CommunicationId string `json:"communicationId"`
	ConversationId  string `json:"conversationId"`
	EventDateTime   string `json:"eventDateTime"`
	EventId         string `json:"eventId"`
}

type EmailCommunicationDispositionAppliedEvent struct {
	Code            *string  `json:"code,omitempty"`
	CommunicationId string   `json:"communicationId"`
	ConversationId  string   `json:"conversationId"`
	EventDateTime   string   `json:"eventDateTime"`
	EventId         string   `json:"eventId"`
	Notes           *string  `json:"notes,omitempty"`
	Tags            []string `json:"tags,omitempty"`
}

type EmailCommunicationEndedEvent struct {
	CommunicationId string `json:"communicationId"`
	ConversationId  string `json:"conversationId"`
	DisconnectType  string `json:"disconnectType"`
	EventDateTime   string `json:"eventDateTime"`
	EventId         string `json:"eventId"`
}

type EmailCommunicationSentMessageEvent struct {
	CommunicationId string `json:"communicationId"`
	ConversationId  string `json:"conversationId"`
	EventDateTime   string `json:"eventDateTime"`
	EventId         string `json:"eventId"`
}

type EmailEndTransferEvent struct {
	CommandId             string `json:"commandId"`
	ConversationId        string `json:"conversationId"`
	EventDateTime         string `json:"eventDateTime"`
	EventId               string `json:"eventId"`
	FinalState            string `json:"finalState"`
	ObjectCommunicationId string `json:"objectCommunicationId"`
}

type EmailExternalEstablishedEvent struct {
	CommunicationId      string                     `json:"communicationId"`
	ConversationId       string                     `json:"conversationId"`
	DisplayName          *string                    `json:"displayName,omitempty"`
	EventDateTime        string                     `json:"eventDateTime"`
	EventId              string                     `json:"eventId"`
	IncludeMessage       *bool                      `json:"includeMessage,omitempty"`
	InitialConfiguration *EmailInitialConfiguration `json:"initialConfiguration"`
	SourceConfiguration  *SourceConfiguration       `json:"sourceConfiguration"`
}

type EmailFlowEstablishedEvent struct {
	CommunicationId      string                     `json:"communicationId"`
	ConversationId       string                     `json:"conversationId"`
	EventDateTime        string                     `json:"eventDateTime"`
	EventId              string                     `json:"eventId"`
	InitialConfiguration *EmailInitialConfiguration `json:"initialConfiguration"`
	SourceConfiguration  *SourceConfiguration       `json:"sourceConfiguration"`
}

type EmailHoldUpdatedEvent struct {
	CommunicationId string `json:"communicationId"`
	ConversationId  string `json:"conversationId"`
	EventDateTime   string `json:"eventDateTime"`
	EventId         string `json:"eventId"`
	Held            bool   `json:"held"`
}

type EmailInitialConfiguration struct {
	AdditionalInfo  map[string]string `json:"additionalInfo,omitempty"`
	Alerting        *bool             `json:"alerting,omitempty"`
	Bcc             []string          `json:"bcc,omitempty"`
	Cc              []string          `json:"cc,omitempty"`
	From            string            `json:"from"`
	Held            *bool             `json:"held,omitempty"`
	Inbound         *bool             `json:"inbound,omitempty"`
	InvitedBy       *string           `json:"invitedBy,omitempty"`
	PreviousEmailId *string           `json:"previousEmailId,omitempty"`
	Subject         *string           `json:"subject,omitempty"`
	To              string            `json:"to"`
}

type EmailProgressTransferEvent struct {
	CommandId                  string `json:"commandId"`
	ConversationId             string `json:"conversationId"`
	DestinationCommunicationId string `json:"destinationCommunicationId"`
	EventDateTime              string `json:"eventDateTime"`
	EventId                    string `json:"eventId"`
	ObjectCommunicationId      string `json:"objectCommunicationId"`
}

type EmailRoutingEstablishedEvent struct {
	CommunicationId      string                     `json:"communicationId"`
	ConversationId       string                     `json:"conversationId"`
	EventDateTime        string                     `json:"eventDateTime"`
	EventId              string                     `json:"eventId"`
	InitialConfiguration *EmailInitialConfiguration `json:"initialConfiguration"`
	Label                *string                    `json:"label,omitempty"`
	LanguageId           *string                    `json:"languageId,omitempty"`
	QueueId              string                     `json:"queueId"`
	SkillIds             []string                   `json:"skillIds,omitempty"`
	SourceConfiguration  *SourceConfiguration       `json:"sourceConfiguration"`
}

type EmailRoutingTransferEvent struct {
	CommandId                 string   `json:"commandId"`
	ConversationId            string   `json:"conversationId"`
	DestinationQueueId        string   `json:"destinationQueueId"`
	EventDateTime             string   `json:"eventDateTime"`
	EventId                   string   `json:"eventId"`
	InitiatingCommunicationId string   `json:"initiatingCommunicationId"`
	LanguageId                *string  `json:"languageId,omitempty"`
	ObjectCommunicationId     string   `json:"objectCommunicationId"`
	SkillIds                  []string `json:"skillIds,omitempty"`
	TargetCommunicationId     string   `json:"targetCommunicationId"`
	TransferType              string   `json:"transferType"`
}

type EmailUserEstablishedEvent struct {
	AfterCallWorkRequired *bool                      `json:"afterCallWorkRequired,omitempty"`
	CommunicationId       string                     `json:"communicationId"`
	ConversationId        string                     `json:"conversationId"`
	EventDateTime         string                     `json:"eventDateTime"`
	EventId               string                     `json:"eventId"`
	InitialConfiguration  *EmailInitialConfiguration `json:"initialConfiguration"`
	QueueId               *string                    `json:"queueId,omitempty"`
	SourceConfiguration   *SourceConfiguration       `json:"sourceConfiguration"`
	UserId                string                     `json:"userId"`
}

type EmailUserTransferEvent struct {
	CommandId                 string `json:"commandId"`
	ConversationId            string `json:"conversationId"`
	DestinationUserId         string `json:"destinationUserId"`
	EventDateTime             string `json:"eventDateTime"`
	EventId                   string `json:"eventId"`
	InitiatingCommunicationId string `json:"initiatingCommunicationId"`
	ObjectCommunicationId     string `json:"objectCommunicationId"`
	TargetCommunicationId     string `json:"targetCommunicationId"`
	TransferType              string `json:"transferType"`
}

type EndConsultTransferEvent struct {
	ConversationId string `json:"conversationId"`
	EventDateTime  string `json:"eventDateTime"`
	EventId        string `json:"eventId"`
}

type EndTransferEvent struct {
	CommandId             string `json:"commandId"`
	ConversationId        string `json:"conversationId"`
	EventDateTime         string `json:"eventDateTime"`
	EventId               string `json:"eventId"`
	FinalState            string `json:"finalState"`
	ObjectCommunicationId string `json:"objectCommunicationId"`
}

type EventError struct {
	EventId   *string `json:"eventId,omitempty"`
	Message   *string `json:"message,omitempty"`
	Retryable *bool   `json:"retryable,omitempty"`
}

type ExternalEstablishedEvent struct {
	Ani                  *string               `json:"ani,omitempty"`
	AniName              *string               `json:"aniName,omitempty"`
	CommunicationId      string                `json:"communicationId"`
	ConversationId       string                `json:"conversationId"`
	Dnis                 *string               `json:"dnis,omitempty"`
	DnisName             *string               `json:"dnisName,omitempty"`
	EventDateTime        string                `json:"eventDateTime"`
	EventId              string                `json:"eventId"`
	InitialConfiguration *InitialConfiguration `json:"initialConfiguration"`
	SourceConfiguration  *SourceConfiguration  `json:"sourceConfiguration"`
}

type HoldUpdatedEvent struct {
	CommunicationId string `json:"communicationId"`
	ConversationId  string `json:"conversationId"`
	EventDateTime   string `json:"eventDateTime"`
	EventId         string `json:"eventId"`
	Held            bool   `json:"held"`
}

type InitialConfiguration struct {
	AdditionalInfo  map[string]string `json:"additionalInfo,omitempty"`
	Alerting        *bool             `json:"alerting,omitempty"`
	AudioState      *AudioState       `json:"audioState,omitempty"`
	Inbound         *bool             `json:"inbound,omitempty"`
	InvitedBy       *string           `json:"invitedBy,omitempty"`
	RecordingActive *bool             `json:"recordingActive,omitempty"`
}

type IvrEstablishedEvent struct {
	Ani                  *string               `json:"ani,omitempty"`
	CommunicationId      string                `json:"communicationId"`
	ConversationId       string                `json:"conversationId"`
	Dnis                 *string               `json:"dnis,omitempty"`
	EventDateTime        string                `json:"eventDateTime"`
	EventId              string                `json:"eventId"`
	InitialConfiguration *InitialConfiguration `json:"initialConfiguration"`
	IvrName              *string               `json:"ivrName,omitempty"`
	IvrPhoneNumber       *string               `json:"ivrPhoneNumber,omitempty"`
	SourceConfiguration  *SourceConfiguration  `json:"sourceConfiguration"`
}

type PhoneEstablishedEvent struct {
	Ani                  *string               `json:"ani,omitempty"`
	CommunicationId      string                `json:"communicationId"`
	ConversationId       string                `json:"conversationId"`
	Dnis                 *string               `json:"dnis,omitempty"`
	EventDateTime        string                `json:"eventDateTime"`
	EventId              string                `json:"eventId"`
	InitialConfiguration *InitialConfiguration `json:"initialConfiguration"`
	PhoneNumber          *string               `json:"phoneNumber,omitempty"`
	SourceConfiguration  *SourceConfiguration  `json:"sourceConfiguration"`
}

type PhoneTransferEvent struct {
	CommandId                 string `json:"commandId"`
	ConversationId            string `json:"conversationId"`
	DestinationPhoneNumber    string `json:"destinationPhoneNumber"`
	EventDateTime             string `json:"eventDateTime"`
	EventId                   string `json:"eventId"`
	InitiatingCommunicationId string `json:"initiatingCommunicationId"`
	ObjectCommunicationId     string `json:"objectCommunicationId"`
	TargetCommunicationId     string `json:"targetCommunicationId"`
	TransferType              string `json:"transferType"`
}

type PredictiveRoutingCustomKpiAttributionEvent struct {
	AgentId           *string `json:"agentId,omitempty"`
	AssociatedValue   float64 `json:"associatedValue"`
	ConversationId    *string `json:"conversationId,omitempty"`
	EventDateTime     string  `json:"eventDateTime"`
	EventId           string  `json:"eventId"`
	ExternalContactId *string `json:"externalContactId,omitempty"`
	KpiId             string  `json:"kpiId"`
}

type ProgressConsultTransferEvent struct {
	ConversationId             string `json:"conversationId"`
	DestinationCommunicationId string `json:"destinationCommunicationId"`
	EventDateTime              string `json:"eventDateTime"`
	EventId                    string `json:"eventId"`
	InitiatingCommunicationId  string `json:"initiatingCommunicationId"`
	ObjectCommunicationId      string `json:"objectCommunicationId"`
}

type ProgressTransferEvent struct {
	CommandId                  string `json:"commandId"`
	ConversationId             string `json:"conversationId"`
	DestinationCommunicationId string `json:"destinationCommunicationId"`
	EventDateTime              string `json:"eventDateTime"`
	EventId                    string `json:"eventId"`
	ObjectCommunicationId      string `json:"objectCommunicationId"`
}

type RoutingEstablishedEvent struct {
	Ani                  *string               `json:"ani,omitempty"`
	CommunicationId      string                `json:"communicationId"`
	ConversationId       string                `json:"conversationId"`
	Dnis                 *string               `json:"dnis,omitempty"`
	EventDateTime        string                `json:"eventDateTime"`
	EventId              string                `json:"eventId"`
	InitialConfiguration *InitialConfiguration `json:"initialConfiguration"`
	LanguageId           *string               `json:"languageId,omitempty"`
	PhoneNumber          *string               `json:"phoneNumber,omitempty"`
	QueueId              string                `json:"queueId"`
	SkillIds             []string              `json:"skillIds,omitempty"`
	SourceConfiguration  *SourceConfiguration  `json:"sourceConfiguration"`
}

type RoutingTransferEvent struct {
	CommandId                 string   `json:"commandId"`
	ConversationId            string   `json:"conversationId"`
	DestinationQueueId        string   `json:"destinationQueueId"`
	EventDateTime             string   `json:"eventDateTime"`
	EventId                   string   `json:"eventId"`
	InitiatingCommunicationId string   `json:"initiatingCommunicationId"`
	LanguageId                *string  `json:"languageId,omitempty"`
	ObjectCommunicationId     string   `json:"objectCommunicationId"`
	SkillIds                  []string `json:"skillIds,omitempty"`
	TargetCommunicationId     string   `json:"targetCommunicationId"`
	TransferType              string   `json:"transferType"`
}

type SourceConfiguration struct {
	InteractionId string  `json:"interactionId"`
	SourceId      string  `json:"sourceId"`
	TagId         *string `json:"tagId,omitempty"`
}

type UserEstablishedEvent struct {
	AfterCallWorkRequired *bool                 `json:"afterCallWorkRequired,omitempty"`
	Ani                   *string               `json:"ani,omitempty"`
	CommunicationId       string                `json:"communicationId"`
	ConversationId        string                `json:"conversationId"`
	Dnis                  *string               `json:"dnis,omitempty"`
	EventDateTime         string                `json:"eventDateTime"`
	EventId               string                `json:"eventId"`
	InitialConfiguration  *InitialConfiguration `json:"initialConfiguration"`
	PhoneNumber           *string               `json:"phoneNumber,omitempty"`
	QueueId               *string               `json:"queueId,omitempty"`
	SourceConfiguration   *SourceConfiguration  `json:"sourceConfiguration"`
	StationId             *string               `json:"stationId,omitempty"`
	UserId                string                `json:"userId"`
}

type UserPresenceEvent struct {
	EventDateTime        string  `json:"eventDateTime"`
	EventId              string  `json:"eventId"`
	Message              *string `json:"message,omitempty"`
	PresenceDefinitionId *string `json:"presenceDefinitionId,omitempty"`
	SourceId             string  `json:"sourceId"`
	UserId               string  `json:"userId"`
}

type UserRoutingStatusEvent struct {
	AgentId       string `json:"agentId"`
	EventDateTime string `json:"eventDateTime"`
	EventId       string `json:"eventId"`
	SourceId      string `json:"sourceId"`
	Status        string `json:"status"`
}

type UserTransferEvent struct {
	CommandId                 string `json:"commandId"`
	ConversationId            string `json:"conversationId"`
	DestinationUserId         string `json:"destinationUserId"`
	EventDateTime             string `json:"eventDateTime"`
	EventId                   string `json:"eventId"`
	InitiatingCommunicationId string `json:"initiatingCommunicationId"`
	ObjectCommunicationId     string `json:"objectCommunicationId"`
	TargetCommunicationId     string `json:"targetCommunicationId"`
	TransferType              string `json:"transferType"`
}
