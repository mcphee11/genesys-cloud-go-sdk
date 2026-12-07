package emails

type EmailSettings struct {
	MultipleRouteDestinationsOnInboundEmailEnabled *bool `json:"multipleRouteDestinationsOnInboundEmailEnabled,omitempty"`
}

type EmailThreadingSettings struct {
	StartNewConversationOnSubjectChange *bool  `json:"startNewConversationOnSubjectChange,omitempty"`
	TimeoutInMinutes                    *int64 `json:"timeoutInMinutes,omitempty"`
}
