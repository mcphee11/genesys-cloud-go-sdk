package agentui

type AutoAnswerSetting struct {
	Enabled bool `json:"enabled"`
}

type AutoAnswerSettings struct {
	Settings map[string]*AutoAnswerSetting `json:"settings"`
}
