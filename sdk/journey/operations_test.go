package journey_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/journey"
)

func TestJourneyEndpoints(t *testing.T) {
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

	t.Run("DeleteJourneyActionmap", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/journey/actionmaps/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := journey.DeleteJourneyActionmap(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteJourneyActionmap failed: %v", err)
		}
	})
	t.Run("DeleteJourneyActiontemplate", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/journey/actiontemplates/test-id"
		wantQuery = map[string]string{"hardDelete": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := journey.DeleteJourneyActiontemplate(ctx, c, "test-id", &journey.DeleteJourneyActiontemplateOptions{HardDelete: client.Ptr(true)})
		if err != nil {
			t.Fatalf("DeleteJourneyActiontemplate failed: %v", err)
		}
	})
	t.Run("DeleteJourneyExternaleventsConfiguration", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/journey/externalevents/configurations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := journey.DeleteJourneyExternaleventsConfiguration(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteJourneyExternaleventsConfiguration failed: %v", err)
		}
	})
	t.Run("DeleteJourneyExternaleventsSchema", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/journey/externalevents/schemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := journey.DeleteJourneyExternaleventsSchema(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteJourneyExternaleventsSchema failed: %v", err)
		}
	})
	t.Run("DeleteJourneyOutcome", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/journey/outcomes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := journey.DeleteJourneyOutcome(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteJourneyOutcome failed: %v", err)
		}
	})
	t.Run("DeleteJourneyOutcomesPredictor", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/journey/outcomes/predictors/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := journey.DeleteJourneyOutcomesPredictor(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteJourneyOutcomesPredictor failed: %v", err)
		}
	})
	t.Run("DeleteJourneySegment", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/journey/segments/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := journey.DeleteJourneySegment(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteJourneySegment failed: %v", err)
		}
	})
	t.Run("DeleteJourneyView", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/journey/views/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := journey.DeleteJourneyView(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteJourneyView failed: %v", err)
		}
	})
	t.Run("DeleteJourneyViewSchedules", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/journey/views/test-id/schedules"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.DeleteJourneyViewSchedules(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteJourneyViewSchedules failed: %v", err)
		}
	})
	t.Run("GetJourneyActionmap", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/actionmaps/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyActionmap(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetJourneyActionmap failed: %v", err)
		}
	})
	t.Run("GetJourneyActionmaps", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/actionmaps"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyActionmaps(ctx, c, &journey.GetJourneyActionmapsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetJourneyActionmaps failed: %v", err)
		}
	})
	t.Run("GetJourneyActionmapsEstimatesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/actionmaps/estimates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := journey.GetJourneyActionmapsEstimatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetJourneyActionmapsEstimatesJob failed: %v", err)
		}
	})
	t.Run("GetJourneyActionmapsEstimatesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/actionmaps/estimates/jobs/test-id/results"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyActionmapsEstimatesJobResults(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetJourneyActionmapsEstimatesJobResults failed: %v", err)
		}
	})
	t.Run("GetJourneyActiontarget", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/actiontargets/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyActiontarget(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetJourneyActiontarget failed: %v", err)
		}
	})
	t.Run("GetJourneyActiontargets", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/actiontargets"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyActiontargets(ctx, c, &journey.GetJourneyActiontargetsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetJourneyActiontargets failed: %v", err)
		}
	})
	t.Run("GetJourneyActiontemplate", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/actiontemplates/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyActiontemplate(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetJourneyActiontemplate failed: %v", err)
		}
	})
	t.Run("GetJourneyActiontemplates", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/actiontemplates"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyActiontemplates(ctx, c, &journey.GetJourneyActiontemplatesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetJourneyActiontemplates failed: %v", err)
		}
	})
	t.Run("GetJourneyDeploymentCustomerPing", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/deployments/test-id/customers/test-id/ping"
		wantQuery = map[string]string{"dl": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyDeploymentCustomerPing(ctx, c, "test-id", "test-id", &journey.GetJourneyDeploymentCustomerPingOptions{Dl: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetJourneyDeploymentCustomerPing failed: %v", err)
		}
	})
	t.Run("GetJourneyExternaleventsConfiguration", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/externalevents/configurations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyExternaleventsConfiguration(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetJourneyExternaleventsConfiguration failed: %v", err)
		}
	})
	t.Run("GetJourneyExternaleventsConfigurations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/externalevents/configurations"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyExternaleventsConfigurations(ctx, c, &journey.GetJourneyExternaleventsConfigurationsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetJourneyExternaleventsConfigurations failed: %v", err)
		}
	})
	t.Run("GetJourneyExternaleventsSchema", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/externalevents/schemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyExternaleventsSchema(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetJourneyExternaleventsSchema failed: %v", err)
		}
	})
	t.Run("GetJourneyExternaleventsSchemaVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/externalevents/schemas/test-id/versions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyExternaleventsSchemaVersion(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetJourneyExternaleventsSchemaVersion failed: %v", err)
		}
	})
	t.Run("GetJourneyExternaleventsSchemaVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/externalevents/schemas/test-id/versions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyExternaleventsSchemaVersions(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetJourneyExternaleventsSchemaVersions failed: %v", err)
		}
	})
	t.Run("GetJourneyExternaleventsSchemas", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/externalevents/schemas"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyExternaleventsSchemas(ctx, c)
		if err != nil {
			t.Fatalf("GetJourneyExternaleventsSchemas failed: %v", err)
		}
	})
	t.Run("GetJourneyExternaleventsSchemasCoretype", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/externalevents/schemas/coretypes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyExternaleventsSchemasCoretype(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetJourneyExternaleventsSchemasCoretype failed: %v", err)
		}
	})
	t.Run("GetJourneyExternaleventsSchemasCoretypes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/externalevents/schemas/coretypes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyExternaleventsSchemasCoretypes(ctx, c)
		if err != nil {
			t.Fatalf("GetJourneyExternaleventsSchemasCoretypes failed: %v", err)
		}
	})
	t.Run("GetJourneyExternaleventsSchemasLimits", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/externalevents/schemas/limits"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyExternaleventsSchemasLimits(ctx, c)
		if err != nil {
			t.Fatalf("GetJourneyExternaleventsSchemasLimits failed: %v", err)
		}
	})
	t.Run("GetJourneyOutcome", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/outcomes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyOutcome(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetJourneyOutcome failed: %v", err)
		}
	})
	t.Run("GetJourneyOutcomes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/outcomes"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyOutcomes(ctx, c, &journey.GetJourneyOutcomesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetJourneyOutcomes failed: %v", err)
		}
	})
	t.Run("GetJourneyOutcomesPredictor", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/outcomes/predictors/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyOutcomesPredictor(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetJourneyOutcomesPredictor failed: %v", err)
		}
	})
	t.Run("GetJourneyOutcomesPredictors", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/outcomes/predictors"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyOutcomesPredictors(ctx, c)
		if err != nil {
			t.Fatalf("GetJourneyOutcomesPredictors failed: %v", err)
		}
	})
	t.Run("GetJourneySegment", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/segments/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneySegment(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetJourneySegment failed: %v", err)
		}
	})
	t.Run("GetJourneySegments", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/segments"
		wantQuery = map[string]string{"sortBy": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneySegments(ctx, c, &journey.GetJourneySegmentsOptions{SortBy: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetJourneySegments failed: %v", err)
		}
	})
	t.Run("GetJourneySession", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/sessions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneySession(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetJourneySession failed: %v", err)
		}
	})
	t.Run("GetJourneySessionEvents", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/sessions/test-id/events"
		wantQuery = map[string]string{"pageSize": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneySessionEvents(ctx, c, "test-id", &journey.GetJourneySessionEventsOptions{PageSize: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetJourneySessionEvents failed: %v", err)
		}
	})
	t.Run("GetJourneySessionOutcomescores", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/sessions/test-id/outcomescores"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneySessionOutcomescores(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetJourneySessionOutcomescores failed: %v", err)
		}
	})
	t.Run("GetJourneyView", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/views/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyView(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetJourneyView failed: %v", err)
		}
	})
	t.Run("GetJourneyViewSchedules", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/views/test-id/schedules"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyViewSchedules(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetJourneyViewSchedules failed: %v", err)
		}
	})
	t.Run("GetJourneyViewVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/views/test-id/versions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyViewVersion(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetJourneyViewVersion failed: %v", err)
		}
	})
	t.Run("GetJourneyViewVersionChart", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/views/test-id/versions/test-id/charts/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyViewVersionChart(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetJourneyViewVersionChart failed: %v", err)
		}
	})
	t.Run("GetJourneyViewVersionChartVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/views/test-id/versions/test-id/charts/test-id/versions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyViewVersionChartVersion(ctx, c, "test-id", "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetJourneyViewVersionChartVersion failed: %v", err)
		}
	})
	t.Run("GetJourneyViewVersionJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/views/test-id/versions/test-id/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyViewVersionJob(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetJourneyViewVersionJob failed: %v", err)
		}
	})
	t.Run("GetJourneyViewVersionJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/views/test-id/versions/test-id/jobs/test-id/results"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyViewVersionJobResults(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetJourneyViewVersionJobResults failed: %v", err)
		}
	})
	t.Run("GetJourneyViewVersionJobResultsChart", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/views/test-id/versions/test-id/jobs/test-id/results/charts/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyViewVersionJobResultsChart(ctx, c, "test-id", "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetJourneyViewVersionJobResultsChart failed: %v", err)
		}
	})
	t.Run("GetJourneyViewVersionJobsLatest", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/views/test-id/versions/test-id/jobs/latest"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyViewVersionJobsLatest(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetJourneyViewVersionJobsLatest failed: %v", err)
		}
	})
	t.Run("GetJourneyViews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/views"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyViews(ctx, c, &journey.GetJourneyViewsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetJourneyViews failed: %v", err)
		}
	})
	t.Run("GetJourneyViewsDataDetails", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/views/data/details"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyViewsDataDetails(ctx, c)
		if err != nil {
			t.Fatalf("GetJourneyViewsDataDetails failed: %v", err)
		}
	})
	t.Run("GetJourneyViewsEventdefinition", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/views/eventdefinitions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyViewsEventdefinition(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetJourneyViewsEventdefinition failed: %v", err)
		}
	})
	t.Run("GetJourneyViewsEventdefinitions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/views/eventdefinitions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyViewsEventdefinitions(ctx, c)
		if err != nil {
			t.Fatalf("GetJourneyViewsEventdefinitions failed: %v", err)
		}
	})
	t.Run("GetJourneyViewsEventdefinitionsExternal", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/views/eventdefinitions/external"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyViewsEventdefinitionsExternal(ctx, c)
		if err != nil {
			t.Fatalf("GetJourneyViewsEventdefinitionsExternal failed: %v", err)
		}
	})
	t.Run("GetJourneyViewsEventdefinitionsExternalChanges", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/views/eventdefinitions/external/changes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyViewsEventdefinitionsExternalChanges(ctx, c)
		if err != nil {
			t.Fatalf("GetJourneyViewsEventdefinitionsExternalChanges failed: %v", err)
		}
	})
	t.Run("GetJourneyViewsJobs", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/views/jobs"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyViewsJobs(ctx, c, &journey.GetJourneyViewsJobsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetJourneyViewsJobs failed: %v", err)
		}
	})
	t.Run("GetJourneyViewsJobsMe", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/views/jobs/me"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyViewsJobsMe(ctx, c, &journey.GetJourneyViewsJobsMeOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetJourneyViewsJobsMe failed: %v", err)
		}
	})
	t.Run("GetJourneyViewsSchedules", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/journey/views/schedules"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.GetJourneyViewsSchedules(ctx, c, &journey.GetJourneyViewsSchedulesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetJourneyViewsSchedules failed: %v", err)
		}
	})
	t.Run("PatchJourneyActionmap", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/journey/actionmaps/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PatchJourneyActionmap(ctx, c, "test-id", &journey.PatchActionMap{})
		if err != nil {
			t.Fatalf("PatchJourneyActionmap failed: %v", err)
		}
	})
	t.Run("PatchJourneyActiontemplate", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/journey/actiontemplates/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PatchJourneyActiontemplate(ctx, c, "test-id", &journey.PatchActionTemplate{})
		if err != nil {
			t.Fatalf("PatchJourneyActiontemplate failed: %v", err)
		}
	})
	t.Run("PatchJourneyExternaleventsConfiguration", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/journey/externalevents/configurations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PatchJourneyExternaleventsConfiguration(ctx, c, "test-id", &journey.UpdateExternalEventsConfigurationRequest{})
		if err != nil {
			t.Fatalf("PatchJourneyExternaleventsConfiguration failed: %v", err)
		}
	})
	t.Run("PatchJourneyOutcome", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/journey/outcomes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PatchJourneyOutcome(ctx, c, "test-id", &journey.PatchOutcome{})
		if err != nil {
			t.Fatalf("PatchJourneyOutcome failed: %v", err)
		}
	})
	t.Run("PatchJourneySegment", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/journey/segments/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PatchJourneySegment(ctx, c, "test-id", &journey.PatchSegment{})
		if err != nil {
			t.Fatalf("PatchJourneySegment failed: %v", err)
		}
	})
	t.Run("PatchJourneyViewVersionJob", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/journey/views/test-id/versions/test-id/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PatchJourneyViewVersionJob(ctx, c, "test-id", "test-id", "test-id", &journey.JourneyViewJob{})
		if err != nil {
			t.Fatalf("PatchJourneyViewVersionJob failed: %v", err)
		}
	})
	t.Run("PostJourneyActionmaps", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/journey/actionmaps"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PostJourneyActionmaps(ctx, c, &journey.ActionMap{})
		if err != nil {
			t.Fatalf("PostJourneyActionmaps failed: %v", err)
		}
	})
	t.Run("PostJourneyActionmapsEstimatesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/journey/actionmaps/estimates/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PostJourneyActionmapsEstimatesJobs(ctx, c, &journey.ActionMapEstimateRequest{})
		if err != nil {
			t.Fatalf("PostJourneyActionmapsEstimatesJobs failed: %v", err)
		}
	})
	t.Run("PostJourneyActiontemplates", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/journey/actiontemplates"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PostJourneyActiontemplates(ctx, c, &journey.ActionTemplate{})
		if err != nil {
			t.Fatalf("PostJourneyActiontemplates failed: %v", err)
		}
	})
	t.Run("PostJourneyDeploymentActionevent", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/journey/deployments/test-id/actionevent"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := journey.PostJourneyDeploymentActionevent(ctx, c, "test-id", &journey.ActionEventRequest{})
		if err != nil {
			t.Fatalf("PostJourneyDeploymentActionevent failed: %v", err)
		}
	})
	t.Run("PostJourneyDeploymentAppevents", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/journey/deployments/test-id/appevents"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PostJourneyDeploymentAppevents(ctx, c, "test-id", &journey.AppEventRequest{})
		if err != nil {
			t.Fatalf("PostJourneyDeploymentAppevents failed: %v", err)
		}
	})
	t.Run("PostJourneyDeploymentWebevents", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/journey/deployments/test-id/webevents"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PostJourneyDeploymentWebevents(ctx, c, "test-id", &journey.WebEventRequest{})
		if err != nil {
			t.Fatalf("PostJourneyDeploymentWebevents failed: %v", err)
		}
	})
	t.Run("PostJourneyExternaleventsConfigurationEvents", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/journey/externalevents/configurations/test-id/events"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PostJourneyExternaleventsConfigurationEvents(ctx, c, "test-id", &journey.ExternalEventsRequest{})
		if err != nil {
			t.Fatalf("PostJourneyExternaleventsConfigurationEvents failed: %v", err)
		}
	})
	t.Run("PostJourneyExternaleventsConfigurations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/journey/externalevents/configurations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PostJourneyExternaleventsConfigurations(ctx, c, &journey.CreateExternalEventsConfigurationRequest{})
		if err != nil {
			t.Fatalf("PostJourneyExternaleventsConfigurations failed: %v", err)
		}
	})
	t.Run("PostJourneyExternaleventsSchemas", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/journey/externalevents/schemas"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PostJourneyExternaleventsSchemas(ctx, c, &journey.JourneyJsonSchemaRequest{})
		if err != nil {
			t.Fatalf("PostJourneyExternaleventsSchemas failed: %v", err)
		}
	})
	t.Run("PostJourneyFlowsPathsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/journey/flows/paths/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PostJourneyFlowsPathsQuery(ctx, c, &journey.FlowPathsQuery{})
		if err != nil {
			t.Fatalf("PostJourneyFlowsPathsQuery failed: %v", err)
		}
	})
	t.Run("PostJourneyOutcomes", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/journey/outcomes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PostJourneyOutcomes(ctx, c, &journey.OutcomeRequest{})
		if err != nil {
			t.Fatalf("PostJourneyOutcomes failed: %v", err)
		}
	})
	t.Run("PostJourneyOutcomesPredictors", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/journey/outcomes/predictors"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PostJourneyOutcomesPredictors(ctx, c, &journey.OutcomePredictorRequest{})
		if err != nil {
			t.Fatalf("PostJourneyOutcomesPredictors failed: %v", err)
		}
	})
	t.Run("PostJourneySegments", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/journey/segments"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PostJourneySegments(ctx, c, &journey.JourneySegmentRequest{})
		if err != nil {
			t.Fatalf("PostJourneySegments failed: %v", err)
		}
	})
	t.Run("PostJourneyViewSchedules", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/journey/views/test-id/schedules"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PostJourneyViewSchedules(ctx, c, "test-id", &journey.JourneyViewSchedule{})
		if err != nil {
			t.Fatalf("PostJourneyViewSchedules failed: %v", err)
		}
	})
	t.Run("PostJourneyViewVersionJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/journey/views/test-id/versions/test-id/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PostJourneyViewVersionJobs(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("PostJourneyViewVersionJobs failed: %v", err)
		}
	})
	t.Run("PostJourneyViewVersions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/journey/views/test-id/versions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PostJourneyViewVersions(ctx, c, "test-id", &journey.JourneyView{})
		if err != nil {
			t.Fatalf("PostJourneyViewVersions failed: %v", err)
		}
	})
	t.Run("PostJourneyViews", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/journey/views"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PostJourneyViews(ctx, c, &journey.JourneyView{})
		if err != nil {
			t.Fatalf("PostJourneyViews failed: %v", err)
		}
	})
	t.Run("PostJourneyViewsEncodingsValidate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/journey/views/encodings/validate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PostJourneyViewsEncodingsValidate(ctx, c, []*journey.Label{{}})
		if err != nil {
			t.Fatalf("PostJourneyViewsEncodingsValidate failed: %v", err)
		}
	})
	t.Run("PutJourneyExternaleventsSchema", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/journey/externalevents/schemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PutJourneyExternaleventsSchema(ctx, c, "test-id", &journey.JourneySchemaUpdateRequest{})
		if err != nil {
			t.Fatalf("PutJourneyExternaleventsSchema failed: %v", err)
		}
	})
	t.Run("PutJourneyViewSchedules", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/journey/views/test-id/schedules"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PutJourneyViewSchedules(ctx, c, "test-id", &journey.JourneyViewSchedule{})
		if err != nil {
			t.Fatalf("PutJourneyViewSchedules failed: %v", err)
		}
	})
	t.Run("PutJourneyViewVersion", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/journey/views/test-id/versions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PutJourneyViewVersion(ctx, c, "test-id", "test-id", &journey.JourneyView{})
		if err != nil {
			t.Fatalf("PutJourneyViewVersion failed: %v", err)
		}
	})
	t.Run("PutJourneyViewsEventdefinition", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/journey/views/eventdefinitions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PutJourneyViewsEventdefinition(ctx, c, "test-id", &journey.UpdateExternalEventRequest{})
		if err != nil {
			t.Fatalf("PutJourneyViewsEventdefinition failed: %v", err)
		}
	})
	t.Run("PutJourneyViewsEventdefinitionActivate", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/journey/views/eventdefinitions/test-id/activate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := journey.PutJourneyViewsEventdefinitionActivate(ctx, c, "test-id", &journey.ActivateExternalEventRequest{})
		if err != nil {
			t.Fatalf("PutJourneyViewsEventdefinitionActivate failed: %v", err)
		}
	})
}
