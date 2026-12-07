package anomalydetection

type AnomalyConsensusAnalysis struct {
	Anomalous     bool     `json:"anomalous"`
	ConsensusType string   `json:"consensusType"`
	Deviation     *float64 `json:"deviation,omitempty"`
	ExpectedValue *float64 `json:"expectedValue,omitempty"`
	LowerBound    *float64 `json:"lowerBound,omitempty"`
	UpperBound    *float64 `json:"upperBound,omitempty"`
}

type AnomalyDetectionAvailableQueue struct {
	Allowed                   bool    `json:"allowed"`
	AverageInteractionsPerDay int     `json:"averageInteractionsPerDay"`
	Id                        *string `json:"id,omitempty"`
	SelfUri                   *string `json:"selfUri,omitempty"`
}

type AnomalyDetectionAvailableQueueListing struct {
	Entities    []*AnomalyDetectionAvailableQueue `json:"entities,omitempty"`
	FirstUri    *string                           `json:"firstUri,omitempty"`
	LastUri     *string                           `json:"lastUri,omitempty"`
	NextUri     *string                           `json:"nextUri,omitempty"`
	PageCount   *int                              `json:"pageCount,omitempty"`
	PageNumber  *int                              `json:"pageNumber,omitempty"`
	PageSize    *int                              `json:"pageSize,omitempty"`
	PreviousUri *string                           `json:"previousUri,omitempty"`
	SelfUri     *string                           `json:"selfUri,omitempty"`
	Total       *int64                            `json:"total,omitempty"`
}

type AnomalyDetectionMonitoredQueue struct {
	DateLastEvaluated   *string  `json:"dateLastEvaluated,omitempty"`
	DateModified        string   `json:"dateModified"`
	Id                  *string  `json:"id,omitempty"`
	OverallAnomalyScore *float64 `json:"overallAnomalyScore,omitempty"`
	SelfUri             *string  `json:"selfUri,omitempty"`
}

type AnomalyDetectionMonitoredQueueListing struct {
	Entities             []*AnomalyDetectionMonitoredQueue `json:"entities,omitempty"`
	TotalQueuesMonitored int                               `json:"totalQueuesMonitored"`
}

type AnomalyDetectionMonitoredQueuesUpdateRequest struct {
	Operations []*AnomalyDetectionMonitoringQueueOperation `json:"operations"`
}

type AnomalyDetectionMonitoringQueueOperation struct {
	Operation string   `json:"operation"`
	QueueIds  []string `json:"queueIds"`
}

type AnomalyDetectionQueueAnalysis struct {
	AnalysisCode     *string                             `json:"analysisCode,omitempty"`
	DateLastUpdated  string                              `json:"dateLastUpdated"`
	MediaType        string                              `json:"mediaType"`
	Metric           string                              `json:"metric"`
	TimeIntervalData []*AnomalyDetectionTimeIntervalData `json:"timeIntervalData,omitempty"`
}

type AnomalyDetectionQueueAnalysisResponse struct {
	Analyses []*AnomalyDetectionQueueAnalysis `json:"analyses"`
	Id       *string                          `json:"id,omitempty"`
	SelfUri  *string                          `json:"selfUri,omitempty"`
}

type AnomalyDetectionSettingsRequest struct {
	StartDayOfWeek string `json:"startDayOfWeek"`
	TimeZone       string `json:"timeZone"`
}

type AnomalyDetectionSettingsResponse struct {
	DateModified   string `json:"dateModified"`
	StartDayOfWeek string `json:"startDayOfWeek"`
	TimeZone       string `json:"timeZone"`
}

type AnomalyDetectionTimeIntervalData struct {
	DateIntervalEnd   string  `json:"dateIntervalEnd"`
	DateIntervalStart string  `json:"dateIntervalStart"`
	ExpectedValue     float64 `json:"expectedValue"`
	LowerBound        float64 `json:"lowerBound"`
	UpperBound        float64 `json:"upperBound"`
}

type AnomalyFilterRequest struct {
	Filters  *AnomalyQueryFilters `json:"filters,omitempty"`
	Interval string               `json:"interval"`
}

type AnomalyQueryClause struct {
	Operator   string                   `json:"operator"`
	Predicates []*AnomalyQueryPredicate `json:"predicates"`
}

type AnomalyQueryFilters struct {
	Clauses    []*AnomalyQueryClause    `json:"clauses,omitempty"`
	Operator   string                   `json:"operator"`
	Predicates []*AnomalyQueryPredicate `json:"predicates,omitempty"`
}

type AnomalyQueryPredicate struct {
	Dimension string         `json:"dimension"`
	Operator  string         `json:"operator"`
	Value     map[string]any `json:"value"`
}

type AnomalyQueryRequest struct {
	Filters    *AnomalyQueryFilters `json:"filters,omitempty"`
	Interval   string               `json:"interval"`
	PageNumber int                  `json:"pageNumber"`
	PageSize   int                  `json:"pageSize"`
}

type AnomalySummary struct {
	AnomalyCount      int    `json:"anomalyCount"`
	DateIntervalEnd   string `json:"dateIntervalEnd"`
	DateIntervalStart string `json:"dateIntervalStart"`
}

type AnomalySummaryRequest struct {
	Filters  *AnomalyQueryFilters    `json:"filters,omitempty"`
	Interval string                  `json:"interval"`
	Settings *AnomalySummarySettings `json:"settings"`
}

type AnomalySummaryResponse struct {
	Interval  string            `json:"interval"`
	Summaries []*AnomalySummary `json:"summaries"`
	TimeZone  string            `json:"timeZone"`
}

type AnomalySummarySettings struct {
	Granularity string `json:"granularity"`
}

type DivisionReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type QueueAnomalyExport struct {
	AnomalyScorePercent float64                     `json:"anomalyScorePercent"`
	ConsensusAnalyses   []*AnomalyConsensusAnalysis `json:"consensusAnalyses"`
	DateAnomalyDetected string                      `json:"dateAnomalyDetected"`
	DateExpires         string                      `json:"dateExpires"`
	DateIntervalEnd     string                      `json:"dateIntervalEnd"`
	DateIntervalStart   string                      `json:"dateIntervalStart"`
	DateModified        string                      `json:"dateModified"`
	DetectedValue       float64                     `json:"detectedValue"`
	Deviation           *float64                    `json:"deviation,omitempty"`
	DivisionId          string                      `json:"divisionId"`
	ExpectedValue       float64                     `json:"expectedValue"`
	FalsePositive       bool                        `json:"falsePositive"`
	Id                  string                      `json:"id"`
	LowerBound          float64                     `json:"lowerBound"`
	MediaType           string                      `json:"mediaType"`
	Metric              string                      `json:"metric"`
	QueueId             string                      `json:"queueId"`
	UpperBound          float64                     `json:"upperBound"`
}

type QueueAnomalyExportJob struct {
	DownloadTemplate *QueueAnomalyExportJobTemplate `json:"downloadTemplate,omitempty"`
	DownloadUrl      *string                        `json:"downloadUrl,omitempty"`
	Id               *string                        `json:"id,omitempty"`
	SelfUri          *string                        `json:"selfUri,omitempty"`
	Status           string                         `json:"status"`
}

type QueueAnomalyExportJobTemplate struct {
	Entities []*QueueAnomalyExport `json:"entities,omitempty"`
}

type QueueAnomalyQueryListing struct {
	Entities    []*QueueAnomalyResponse `json:"entities,omitempty"`
	FirstUri    *string                 `json:"firstUri,omitempty"`
	Interval    string                  `json:"interval"`
	LastUri     *string                 `json:"lastUri,omitempty"`
	NextUri     *string                 `json:"nextUri,omitempty"`
	PageCount   *int                    `json:"pageCount,omitempty"`
	PageNumber  *int                    `json:"pageNumber,omitempty"`
	PageSize    *int                    `json:"pageSize,omitempty"`
	PreviousUri *string                 `json:"previousUri,omitempty"`
	SelfUri     *string                 `json:"selfUri,omitempty"`
	TimeZone    string                  `json:"timeZone"`
	Total       *int64                  `json:"total,omitempty"`
}

type QueueAnomalyResponse struct {
	AnomalyScorePercent float64                     `json:"anomalyScorePercent"`
	ConsensusAnalyses   []*AnomalyConsensusAnalysis `json:"consensusAnalyses"`
	DateAnomalyDetected string                      `json:"dateAnomalyDetected"`
	DateExpires         string                      `json:"dateExpires"`
	DateIntervalEnd     string                      `json:"dateIntervalEnd"`
	DateIntervalStart   string                      `json:"dateIntervalStart"`
	DateModified        string                      `json:"dateModified"`
	DetectedValue       float64                     `json:"detectedValue"`
	Deviation           *float64                    `json:"deviation,omitempty"`
	Division            *DivisionReference          `json:"division"`
	ExpectedValue       float64                     `json:"expectedValue"`
	FalsePositive       bool                        `json:"falsePositive"`
	Id                  string                      `json:"id"`
	LowerBound          float64                     `json:"lowerBound"`
	MediaType           string                      `json:"mediaType"`
	Metric              string                      `json:"metric"`
	Queue               *QueueReference             `json:"queue"`
	SelfUri             *string                     `json:"selfUri,omitempty"`
	UpperBound          float64                     `json:"upperBound"`
}

type QueueAnomalyUpdateRequest struct {
	FalsePositive bool `json:"falsePositive"`
}

type QueueReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}
