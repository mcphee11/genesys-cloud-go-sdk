package backgroundassistant

type BackgroundAssistantUserAuthenticatedInfo struct {
	BackgroundAssistantId string `json:"backgroundAssistantId,omitempty"`
}

type SignedData struct {
	Jwt string `json:"jwt,omitempty"`
}
