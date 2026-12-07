package logcapture

type AddressableEntityRef struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type LogCaptureDownloadExecutionResponse struct {
	DateStart string                `json:"dateStart"`
	FileUrl   string                `json:"fileUrl"`
	Id        string                `json:"id"`
	SelfUri   *string               `json:"selfUri,omitempty"`
	State     string                `json:"state"`
	User      *AddressableEntityRef `json:"user"`
}

type LogCaptureQueryRequest struct {
	Interval  string  `json:"interval"`
	SortOrder *string `json:"sortOrder,omitempty"`
	UserId    string  `json:"userId"`
}

type LogCaptureQueryResponse struct {
	Entities []*LogEntry `json:"entities,omitempty"`
	NextUri  *string     `json:"nextUri,omitempty"`
	SelfUri  *string     `json:"selfUri,omitempty"`
}

type LogCaptureUserConfiguration struct {
	CaptureMethod *string `json:"captureMethod,omitempty"`
	DateExpired   string  `json:"dateExpired"`
	DateStarted   *string `json:"dateStarted,omitempty"`
	Id            *string `json:"id,omitempty"`
	SelfUri       *string `json:"selfUri,omitempty"`
}

type LogCaptureUserConfigurationListing struct {
	Entities []*LogCaptureUserConfiguration `json:"entities,omitempty"`
	SelfUri  *string                        `json:"selfUri,omitempty"`
	Total    *int64                         `json:"total,omitempty"`
}

type LogCaptureUserConfigurationResponse struct {
	DateExpired string  `json:"dateExpired"`
	DateStarted *string `json:"dateStarted,omitempty"`
	Id          *string `json:"id,omitempty"`
	SelfUri     *string `json:"selfUri,omitempty"`
}

type LogEntry struct {
	Level     *string `json:"level,omitempty"`
	Message   *string `json:"message,omitempty"`
	Timestamp *int64  `json:"timestamp,omitempty"`
}
