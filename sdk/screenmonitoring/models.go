package screenmonitoring

type AddressableEntityRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ScreenMonitorSettings struct {
	EnableAgentNotifications                bool `json:"enableAgentNotifications,omitempty"`
	MaxSimultaneousScreenMonitoringSessions int  `json:"maxSimultaneousScreenMonitoringSessions,omitempty"`
}

type ScreenMonitoringDetails struct {
	Count int `json:"count,omitempty"`
}

type ScreenMonitoringSession struct {
	Conversation       *AddressableEntityRef `json:"conversation,omitempty"`
	DateCreated        string                `json:"dateCreated,omitempty"`
	MonitoringType     string                `json:"monitoringType,omitempty"`
	ParticipantId      string                `json:"participantId,omitempty"`
	ScreenMonitoringId string                `json:"screenMonitoringId,omitempty"`
	SelfUri            string                `json:"selfUri,omitempty"`
	SourceUser         *AddressableEntityRef `json:"sourceUser,omitempty"`
	TargetUser         *AddressableEntityRef `json:"targetUser,omitempty"`
}

type ScreenMonitoringSessionEntityListing struct {
	Entities []*ScreenMonitoringSession `json:"entities,omitempty"`
}

type ScreenMonitoringUserDetails struct {
	Count      int                   `json:"count,omitempty"`
	TargetUser *AddressableEntityRef `json:"targetUser,omitempty"`
}

type ScreenMonitoringUserDetailsEntityListing struct {
	Entities []*ScreenMonitoringUserDetails `json:"entities,omitempty"`
}

type StartScreenMonitorResponseBody struct {
	ScreenMonitoringId string `json:"screenMonitoringId,omitempty"`
}
