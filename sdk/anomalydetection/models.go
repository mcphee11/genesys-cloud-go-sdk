package anomalydetection

type AnomalyConsensusAnalysis struct {
	Anomalous     bool    `json:"anomalous,omitempty"`
	ConsensusType string  `json:"consensusType,omitempty"`
	Deviation     float64 `json:"deviation,omitempty"`
	ExpectedValue float64 `json:"expectedValue,omitempty"`
	LowerBound    float64 `json:"lowerBound,omitempty"`
	UpperBound    float64 `json:"upperBound,omitempty"`
}

type AnomalyDetectionAvailableQueue struct {
	Allowed                   bool   `json:"allowed,omitempty"`
	AverageInteractionsPerDay int    `json:"averageInteractionsPerDay,omitempty"`
	Id                        string `json:"id,omitempty"`
	SelfUri                   string `json:"selfUri,omitempty"`
}

type AnomalyDetectionAvailableQueueListing struct {
	Entities    []*AnomalyDetectionAvailableQueue `json:"entities,omitempty"`
	FirstUri    string                            `json:"firstUri,omitempty"`
	LastUri     string                            `json:"lastUri,omitempty"`
	NextUri     string                            `json:"nextUri,omitempty"`
	PageCount   int                               `json:"pageCount,omitempty"`
	PageNumber  int                               `json:"pageNumber,omitempty"`
	PageSize    int                               `json:"pageSize,omitempty"`
	PreviousUri string                            `json:"previousUri,omitempty"`
	SelfUri     string                            `json:"selfUri,omitempty"`
	Total       int64                             `json:"total,omitempty"`
}

type AnomalyDetectionMonitoredQueue struct {
	DateLastEvaluated   string  `json:"dateLastEvaluated,omitempty"`
	DateModified        string  `json:"dateModified,omitempty"`
	Id                  string  `json:"id,omitempty"`
	OverallAnomalyScore float64 `json:"overallAnomalyScore,omitempty"`
	SelfUri             string  `json:"selfUri,omitempty"`
}

type AnomalyDetectionMonitoredQueueListing struct {
	Entities             []*AnomalyDetectionMonitoredQueue `json:"entities,omitempty"`
	TotalQueuesMonitored int                               `json:"totalQueuesMonitored,omitempty"`
}

type AnomalyDetectionMonitoredQueuesUpdateRequest struct {
	Operations []*AnomalyDetectionMonitoringQueueOperation `json:"operations,omitempty"`
}

type AnomalyDetectionMonitoringQueueOperation struct {
	Operation string   `json:"operation,omitempty"`
	QueueIds  []string `json:"queueIds,omitempty"`
}

type AnomalyDetectionQueueAnalysis struct {
	AnalysisCode     string                              `json:"analysisCode,omitempty"`
	DateLastUpdated  string                              `json:"dateLastUpdated,omitempty"`
	MediaType        string                              `json:"mediaType,omitempty"`
	Metric           string                              `json:"metric,omitempty"`
	TimeIntervalData []*AnomalyDetectionTimeIntervalData `json:"timeIntervalData,omitempty"`
}

type AnomalyDetectionQueueAnalysisResponse struct {
	Analyses []*AnomalyDetectionQueueAnalysis `json:"analyses,omitempty"`
	Id       string                           `json:"id,omitempty"`
	SelfUri  string                           `json:"selfUri,omitempty"`
}

type AnomalyDetectionSettingsRequest struct {
	StartDayOfWeek string `json:"startDayOfWeek,omitempty"`
	TimeZone       string `json:"timeZone,omitempty"`
}

type AnomalyDetectionSettingsResponse struct {
	DateModified   string `json:"dateModified,omitempty"`
	StartDayOfWeek string `json:"startDayOfWeek,omitempty"`
	TimeZone       string `json:"timeZone,omitempty"`
}

type AnomalyDetectionTimeIntervalData struct {
	DateIntervalEnd   string  `json:"dateIntervalEnd,omitempty"`
	DateIntervalStart string  `json:"dateIntervalStart,omitempty"`
	ExpectedValue     float64 `json:"expectedValue,omitempty"`
	LowerBound        float64 `json:"lowerBound,omitempty"`
	UpperBound        float64 `json:"upperBound,omitempty"`
}

type AnomalyFilterRequest struct {
	Filters  *AnomalyQueryFilters `json:"filters,omitempty"`
	Interval string               `json:"interval,omitempty"`
}

type AnomalyQueryClause struct {
	Operator   string                   `json:"operator,omitempty"`
	Predicates []*AnomalyQueryPredicate `json:"predicates,omitempty"`
}

type AnomalyQueryFilters struct {
	Clauses    []*AnomalyQueryClause    `json:"clauses,omitempty"`
	Operator   string                   `json:"operator,omitempty"`
	Predicates []*AnomalyQueryPredicate `json:"predicates,omitempty"`
}

type AnomalyQueryPredicate struct {
	Dimension string         `json:"dimension,omitempty"`
	Operator  string         `json:"operator,omitempty"`
	Value     map[string]any `json:"value,omitempty"`
}

type AnomalyQueryRequest struct {
	Filters    *AnomalyQueryFilters `json:"filters,omitempty"`
	Interval   string               `json:"interval,omitempty"`
	PageNumber int                  `json:"pageNumber,omitempty"`
	PageSize   int                  `json:"pageSize,omitempty"`
}

type AnomalySummary struct {
	AnomalyCount      int    `json:"anomalyCount,omitempty"`
	DateIntervalEnd   string `json:"dateIntervalEnd,omitempty"`
	DateIntervalStart string `json:"dateIntervalStart,omitempty"`
}

type AnomalySummaryRequest struct {
	Filters  *AnomalyQueryFilters    `json:"filters,omitempty"`
	Interval string                  `json:"interval,omitempty"`
	Settings *AnomalySummarySettings `json:"settings,omitempty"`
}

type AnomalySummaryResponse struct {
	Interval  string            `json:"interval,omitempty"`
	Summaries []*AnomalySummary `json:"summaries,omitempty"`
	TimeZone  string            `json:"timeZone,omitempty"`
}

type AnomalySummarySettings struct {
	Granularity string `json:"granularity,omitempty"`
}

type DivisionReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type QueueAnomalyExport struct {
	AnomalyScorePercent float64                     `json:"anomalyScorePercent,omitempty"`
	ConsensusAnalyses   []*AnomalyConsensusAnalysis `json:"consensusAnalyses,omitempty"`
	DateAnomalyDetected string                      `json:"dateAnomalyDetected,omitempty"`
	DateExpires         string                      `json:"dateExpires,omitempty"`
	DateIntervalEnd     string                      `json:"dateIntervalEnd,omitempty"`
	DateIntervalStart   string                      `json:"dateIntervalStart,omitempty"`
	DateModified        string                      `json:"dateModified,omitempty"`
	DetectedValue       float64                     `json:"detectedValue,omitempty"`
	Deviation           float64                     `json:"deviation,omitempty"`
	DivisionId          string                      `json:"divisionId,omitempty"`
	ExpectedValue       float64                     `json:"expectedValue,omitempty"`
	FalsePositive       bool                        `json:"falsePositive,omitempty"`
	Id                  string                      `json:"id,omitempty"`
	LowerBound          float64                     `json:"lowerBound,omitempty"`
	MediaType           string                      `json:"mediaType,omitempty"`
	Metric              string                      `json:"metric,omitempty"`
	QueueId             string                      `json:"queueId,omitempty"`
	UpperBound          float64                     `json:"upperBound,omitempty"`
}

type QueueAnomalyExportJob struct {
	DownloadTemplate *QueueAnomalyExportJobTemplate `json:"downloadTemplate,omitempty"`
	DownloadUrl      string                         `json:"downloadUrl,omitempty"`
	Id               string                         `json:"id,omitempty"`
	SelfUri          string                         `json:"selfUri,omitempty"`
	Status           string                         `json:"status,omitempty"`
}

type QueueAnomalyExportJobTemplate struct {
	Entities []*QueueAnomalyExport `json:"entities,omitempty"`
}

type QueueAnomalyQueryListing struct {
	Entities    []*QueueAnomalyResponse `json:"entities,omitempty"`
	FirstUri    string                  `json:"firstUri,omitempty"`
	Interval    string                  `json:"interval,omitempty"`
	LastUri     string                  `json:"lastUri,omitempty"`
	NextUri     string                  `json:"nextUri,omitempty"`
	PageCount   int                     `json:"pageCount,omitempty"`
	PageNumber  int                     `json:"pageNumber,omitempty"`
	PageSize    int                     `json:"pageSize,omitempty"`
	PreviousUri string                  `json:"previousUri,omitempty"`
	SelfUri     string                  `json:"selfUri,omitempty"`
	TimeZone    string                  `json:"timeZone,omitempty"`
	Total       int64                   `json:"total,omitempty"`
}

type QueueAnomalyResponse struct {
	AnomalyScorePercent float64                     `json:"anomalyScorePercent,omitempty"`
	ConsensusAnalyses   []*AnomalyConsensusAnalysis `json:"consensusAnalyses,omitempty"`
	DateAnomalyDetected string                      `json:"dateAnomalyDetected,omitempty"`
	DateExpires         string                      `json:"dateExpires,omitempty"`
	DateIntervalEnd     string                      `json:"dateIntervalEnd,omitempty"`
	DateIntervalStart   string                      `json:"dateIntervalStart,omitempty"`
	DateModified        string                      `json:"dateModified,omitempty"`
	DetectedValue       float64                     `json:"detectedValue,omitempty"`
	Deviation           float64                     `json:"deviation,omitempty"`
	Division            *DivisionReference          `json:"division,omitempty"`
	ExpectedValue       float64                     `json:"expectedValue,omitempty"`
	FalsePositive       bool                        `json:"falsePositive,omitempty"`
	Id                  string                      `json:"id,omitempty"`
	LowerBound          float64                     `json:"lowerBound,omitempty"`
	MediaType           string                      `json:"mediaType,omitempty"`
	Metric              string                      `json:"metric,omitempty"`
	Queue               *QueueReference             `json:"queue,omitempty"`
	SelfUri             string                      `json:"selfUri,omitempty"`
	UpperBound          float64                     `json:"upperBound,omitempty"`
}

type QueueAnomalyUpdateRequest struct {
	FalsePositive bool `json:"falsePositive,omitempty"`
}

type QueueReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}
