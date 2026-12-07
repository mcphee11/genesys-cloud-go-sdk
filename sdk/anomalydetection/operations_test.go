package anomalydetection_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/anomalydetection"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

func TestAnomalydetectionEndpoints(t *testing.T) {
	var (
		wantMethod  string
		wantPath    string
		wantQuery   map[string]string
		wantHeaders map[string]string
		wantBody    bool
		respStatus  int
		respBody    any
	)

	srv := testutil.NewMockServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != wantMethod {
			t.Errorf("method = %s, want %s", r.Method, wantMethod)
		}
		if r.URL.Path != wantPath {
			t.Errorf("path = %s, want %s", r.URL.Path, wantPath)
		}
		for k, want := range wantQuery {
			if got := r.URL.Query().Get(k); got != want {
				t.Errorf("query %s = %q, want %q", k, got, want)
			}
		}
		for k, want := range wantHeaders {
			if got := r.Header.Get(k); got != want {
				t.Errorf("header %s = %q, want %q", k, got, want)
			}
		}
		if wantBody {
			b, err := io.ReadAll(r.Body)
			if err != nil || len(b) == 0 {
				t.Errorf("expected non-empty request body, len=%d err=%v", len(b), err)
			}
		}
		if respStatus == http.StatusNoContent {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		testutil.WriteJSON(w, respStatus, respBody)
	}))
	c := srv.NewClient()
	ctx := context.Background()

	t.Run("GetSignalsAnomalydetectionQueueAnalysis", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/signals/anomalydetection/queues/test-id/analysis"
		wantQuery = map[string]string{"metrics": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := anomalydetection.GetSignalsAnomalydetectionQueueAnalysis(ctx, c, "test-id", &anomalydetection.GetSignalsAnomalydetectionQueueAnalysisOptions{Metrics: []string{"val"}})
		if err != nil {
			t.Fatalf("GetSignalsAnomalydetectionQueueAnalysis failed: %v", err)
		}
	})
	t.Run("GetSignalsAnomalydetectionQueueAnomaliesExportsJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/signals/anomalydetection/queue/anomalies/exports/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := anomalydetection.GetSignalsAnomalydetectionQueueAnomaliesExportsJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetSignalsAnomalydetectionQueueAnomaliesExportsJob failed: %v", err)
		}
	})
	t.Run("GetSignalsAnomalydetectionQueueAnomaly", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/signals/anomalydetection/queue/anomalies/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := anomalydetection.GetSignalsAnomalydetectionQueueAnomaly(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetSignalsAnomalydetectionQueueAnomaly failed: %v", err)
		}
	})
	t.Run("GetSignalsAnomalydetectionQueuesAvailable", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/signals/anomalydetection/queues/available"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := anomalydetection.GetSignalsAnomalydetectionQueuesAvailable(ctx, c, &anomalydetection.GetSignalsAnomalydetectionQueuesAvailableOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetSignalsAnomalydetectionQueuesAvailable failed: %v", err)
		}
	})
	t.Run("GetSignalsAnomalydetectionQueuesMonitored", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/signals/anomalydetection/queues/monitored"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := anomalydetection.GetSignalsAnomalydetectionQueuesMonitored(ctx, c)
		if err != nil {
			t.Fatalf("GetSignalsAnomalydetectionQueuesMonitored failed: %v", err)
		}
	})
	t.Run("GetSignalsAnomalydetectionSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/signals/anomalydetection/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := anomalydetection.GetSignalsAnomalydetectionSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetSignalsAnomalydetectionSettings failed: %v", err)
		}
	})
	t.Run("PatchSignalsAnomalydetectionQueueAnomaly", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/signals/anomalydetection/queue/anomalies/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := anomalydetection.PatchSignalsAnomalydetectionQueueAnomaly(ctx, c, "test-id", &anomalydetection.QueueAnomalyUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchSignalsAnomalydetectionQueueAnomaly failed: %v", err)
		}
	})
	t.Run("PatchSignalsAnomalydetectionQueuesMonitored", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/signals/anomalydetection/queues/monitored"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := anomalydetection.PatchSignalsAnomalydetectionQueuesMonitored(ctx, c, &anomalydetection.AnomalyDetectionMonitoredQueuesUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchSignalsAnomalydetectionQueuesMonitored failed: %v", err)
		}
	})
	t.Run("PostSignalsAnomalydetectionQueueAnomaliesExportsJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/signals/anomalydetection/queue/anomalies/exports/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := anomalydetection.PostSignalsAnomalydetectionQueueAnomaliesExportsJobs(ctx, c, &anomalydetection.AnomalyFilterRequest{})
		if err != nil {
			t.Fatalf("PostSignalsAnomalydetectionQueueAnomaliesExportsJobs failed: %v", err)
		}
	})
	t.Run("PostSignalsAnomalydetectionQueueAnomaliesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/signals/anomalydetection/queue/anomalies/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := anomalydetection.PostSignalsAnomalydetectionQueueAnomaliesQuery(ctx, c, &anomalydetection.AnomalyQueryRequest{})
		if err != nil {
			t.Fatalf("PostSignalsAnomalydetectionQueueAnomaliesQuery failed: %v", err)
		}
	})
	t.Run("PostSignalsAnomalydetectionQueueAnomaliesSummary", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/signals/anomalydetection/queue/anomalies/summary"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := anomalydetection.PostSignalsAnomalydetectionQueueAnomaliesSummary(ctx, c, &anomalydetection.AnomalySummaryRequest{})
		if err != nil {
			t.Fatalf("PostSignalsAnomalydetectionQueueAnomaliesSummary failed: %v", err)
		}
	})
	t.Run("PutSignalsAnomalydetectionSettings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/signals/anomalydetection/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := anomalydetection.PutSignalsAnomalydetectionSettings(ctx, c, &anomalydetection.AnomalyDetectionSettingsRequest{})
		if err != nil {
			t.Fatalf("PutSignalsAnomalydetectionSettings failed: %v", err)
		}
	})
}
