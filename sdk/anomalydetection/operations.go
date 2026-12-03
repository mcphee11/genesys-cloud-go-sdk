package anomalydetection

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// GetSignalsAnomalydetectionQueueAnalysis: Get forecasted bounds and analysis for the specified queue
func GetSignalsAnomalydetectionQueueAnalysis(
	ctx context.Context,
	c *client.Client,
	queueId string,
	metrics []string,
	mediaTypes []string,
	startTime string,
	endTime string,
) (*AnomalyDetectionQueueAnalysisResponse, error) {
	path := "/api/v2/signals/anomalydetection/queues/{queueId}/analysis"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	for _, v := range metrics {
		if v != "" {
			query.Add("metrics", v)
		}
	}
	for _, v := range mediaTypes {
		if v != "" {
			query.Add("mediaTypes", v)
		}
	}
	if startTime != "" {
		query.Set("startTime", startTime)
	}
	if endTime != "" {
		query.Set("endTime", endTime)
	}
	var out *AnomalyDetectionQueueAnalysisResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSignalsAnomalydetectionQueueAnomaliesExportsJob: Get status of the queue anomaly export job
func GetSignalsAnomalydetectionQueueAnomaliesExportsJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*QueueAnomalyExportJob, error) {
	path := "/api/v2/signals/anomalydetection/queue/anomalies/exports/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *QueueAnomalyExportJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSignalsAnomalydetectionQueueAnomaly: Get a queue anomaly by ID
func GetSignalsAnomalydetectionQueueAnomaly(
	ctx context.Context,
	c *client.Client,
	anomalyId string,
) (*QueueAnomalyResponse, error) {
	path := "/api/v2/signals/anomalydetection/queue/anomalies/{anomalyId}"
	path = strings.ReplaceAll(path, "{"+"anomalyId"+"}", url.PathEscape(fmt.Sprint(anomalyId)))

	query := url.Values{}
	var out *QueueAnomalyResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSignalsAnomalydetectionQueuesAvailable: Get queues available for anomaly detection monitoring
func GetSignalsAnomalydetectionQueuesAvailable(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
) (*AnomalyDetectionAvailableQueueListing, error) {
	path := "/api/v2/signals/anomalydetection/queues/available"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *AnomalyDetectionAvailableQueueListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSignalsAnomalydetectionQueuesMonitored: Get the list of queues currently enabled for anomaly detection monitoring
func GetSignalsAnomalydetectionQueuesMonitored(
	ctx context.Context,
	c *client.Client,
) (*AnomalyDetectionMonitoredQueueListing, error) {
	path := "/api/v2/signals/anomalydetection/queues/monitored"

	query := url.Values{}
	var out *AnomalyDetectionMonitoredQueueListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSignalsAnomalydetectionSettings: Get organization specific anomaly settings
func GetSignalsAnomalydetectionSettings(
	ctx context.Context,
	c *client.Client,
) (*AnomalyDetectionSettingsResponse, error) {
	path := "/api/v2/signals/anomalydetection/settings"

	query := url.Values{}
	var out *AnomalyDetectionSettingsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchSignalsAnomalydetectionQueueAnomaly: Update a queue anomaly by ID
func PatchSignalsAnomalydetectionQueueAnomaly(
	ctx context.Context,
	c *client.Client,
	anomalyId string,
	body *QueueAnomalyUpdateRequest,
) (*QueueAnomalyResponse, error) {
	path := "/api/v2/signals/anomalydetection/queue/anomalies/{anomalyId}"
	path = strings.ReplaceAll(path, "{"+"anomalyId"+"}", url.PathEscape(fmt.Sprint(anomalyId)))

	query := url.Values{}
	var out *QueueAnomalyResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchSignalsAnomalydetectionQueuesMonitored: Add or remove queues from anomaly detection monitoring
func PatchSignalsAnomalydetectionQueuesMonitored(
	ctx context.Context,
	c *client.Client,
	body *AnomalyDetectionMonitoredQueuesUpdateRequest,
) (*AnomalyDetectionMonitoredQueueListing, error) {
	path := "/api/v2/signals/anomalydetection/queues/monitored"

	query := url.Values{}
	var out *AnomalyDetectionMonitoredQueueListing
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSignalsAnomalydetectionQueueAnomaliesExportsJobs: Create a queue anomaly export job
func PostSignalsAnomalydetectionQueueAnomaliesExportsJobs(
	ctx context.Context,
	c *client.Client,
	body *AnomalyFilterRequest,
) (*QueueAnomalyExportJob, error) {
	path := "/api/v2/signals/anomalydetection/queue/anomalies/exports/jobs"

	query := url.Values{}
	var out *QueueAnomalyExportJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSignalsAnomalydetectionQueueAnomaliesQuery: Query for queue anomalies
func PostSignalsAnomalydetectionQueueAnomaliesQuery(
	ctx context.Context,
	c *client.Client,
	body *AnomalyQueryRequest,
) (*QueueAnomalyQueryListing, error) {
	path := "/api/v2/signals/anomalydetection/queue/anomalies/query"

	query := url.Values{}
	var out *QueueAnomalyQueryListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSignalsAnomalydetectionQueueAnomaliesSummary: Get summary of queue anomalies
func PostSignalsAnomalydetectionQueueAnomaliesSummary(
	ctx context.Context,
	c *client.Client,
	body *AnomalySummaryRequest,
) (*AnomalySummaryResponse, error) {
	path := "/api/v2/signals/anomalydetection/queue/anomalies/summary"

	query := url.Values{}
	var out *AnomalySummaryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutSignalsAnomalydetectionSettings: Update organization specific anomaly settings
func PutSignalsAnomalydetectionSettings(
	ctx context.Context,
	c *client.Client,
	body *AnomalyDetectionSettingsRequest,
) (*AnomalyDetectionSettingsResponse, error) {
	path := "/api/v2/signals/anomalydetection/settings"

	query := url.Values{}
	var out *AnomalyDetectionSettingsResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
