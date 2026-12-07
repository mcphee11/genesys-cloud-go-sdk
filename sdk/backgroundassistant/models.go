package backgroundassistant

type BackgroundAssistantUserAuthenticatedInfo struct {
	BackgroundAssistantId string `json:"backgroundAssistantId"`
}

type SignedData struct {
	Jwt *string `json:"jwt,omitempty"`
}
