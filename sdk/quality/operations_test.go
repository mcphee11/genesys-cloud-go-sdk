package quality_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/quality"
)

func TestQualityEndpoints(t *testing.T) {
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

	t.Run("DeleteQualityCalibration", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/quality/calibrations/test-id"
		wantQuery = map[string]string{"calibratorId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.DeleteQualityCalibration(ctx, c, "test-id", "test")
		if err != nil {
			t.Fatalf("DeleteQualityCalibration failed: %v", err)
		}
	})
	t.Run("DeleteQualityConversationEvaluation", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/quality/conversations/test-id/evaluations/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.DeleteQualityConversationEvaluation(ctx, c, "test-id", "test-id", &quality.DeleteQualityConversationEvaluationOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("DeleteQualityConversationEvaluation failed: %v", err)
		}
	})
	t.Run("DeleteQualityForm", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/quality/forms/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := quality.DeleteQualityForm(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteQualityForm failed: %v", err)
		}
	})
	t.Run("DeleteQualityFormsEvaluation", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/quality/forms/evaluations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := quality.DeleteQualityFormsEvaluation(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteQualityFormsEvaluation failed: %v", err)
		}
	})
	t.Run("DeleteQualityFormsSurvey", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/quality/forms/surveys/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := quality.DeleteQualityFormsSurvey(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteQualityFormsSurvey failed: %v", err)
		}
	})
	t.Run("DeleteQualityProgramAgentscoringrule", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/quality/programs/test-id/agentscoringrules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := quality.DeleteQualityProgramAgentscoringrule(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteQualityProgramAgentscoringrule failed: %v", err)
		}
	})
	t.Run("GetQualityAgentsActivity", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/agents/activity"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityAgentsActivity(ctx, c, &quality.GetQualityAgentsActivityOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetQualityAgentsActivity failed: %v", err)
		}
	})
	t.Run("GetQualityCalibration", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/calibrations/test-id"
		wantQuery = map[string]string{"calibratorId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityCalibration(ctx, c, "test-id", &quality.GetQualityCalibrationOptions{CalibratorId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetQualityCalibration failed: %v", err)
		}
	})
	t.Run("GetQualityCalibrations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/calibrations"
		wantQuery = map[string]string{"calibratorId": "test", "pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityCalibrations(ctx, c, "test", &quality.GetQualityCalibrationsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetQualityCalibrations failed: %v", err)
		}
	})
	t.Run("GetQualityConversationEvaluation", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/conversations/test-id/evaluations/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityConversationEvaluation(ctx, c, "test-id", "test-id", &quality.GetQualityConversationEvaluationOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetQualityConversationEvaluation failed: %v", err)
		}
	})
	t.Run("GetQualityConversationSurveys", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/conversations/test-id/surveys"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := quality.GetQualityConversationSurveys(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetQualityConversationSurveys failed: %v", err)
		}
	})
	t.Run("GetQualityConversationsAuditsQueryTransactionId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/conversations/audits/query/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityConversationsAuditsQueryTransactionId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetQualityConversationsAuditsQueryTransactionId failed: %v", err)
		}
	})
	t.Run("GetQualityConversationsAuditsQueryTransactionIdResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/conversations/audits/query/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityConversationsAuditsQueryTransactionIdResults(ctx, c, "test-id", &quality.GetQualityConversationsAuditsQueryTransactionIdResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetQualityConversationsAuditsQueryTransactionIdResults failed: %v", err)
		}
	})
	t.Run("GetQualityEvaluationsQuery", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/evaluations/query"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityEvaluationsQuery(ctx, c, &quality.GetQualityEvaluationsQueryOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetQualityEvaluationsQuery failed: %v", err)
		}
	})
	t.Run("GetQualityEvaluatorsActivity", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/evaluators/activity"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityEvaluatorsActivity(ctx, c, &quality.GetQualityEvaluatorsActivityOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetQualityEvaluatorsActivity failed: %v", err)
		}
	})
	t.Run("GetQualityForm", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/forms/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityForm(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetQualityForm failed: %v", err)
		}
	})
	t.Run("GetQualityFormVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/forms/test-id/versions"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityFormVersions(ctx, c, "test-id", &quality.GetQualityFormVersionsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetQualityFormVersions failed: %v", err)
		}
	})
	t.Run("GetQualityForms", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/forms"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityForms(ctx, c, &quality.GetQualityFormsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetQualityForms failed: %v", err)
		}
	})
	t.Run("GetQualityFormsEvaluation", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/forms/evaluations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityFormsEvaluation(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetQualityFormsEvaluation failed: %v", err)
		}
	})
	t.Run("GetQualityFormsEvaluationVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/forms/evaluations/test-id/versions"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityFormsEvaluationVersions(ctx, c, "test-id", &quality.GetQualityFormsEvaluationVersionsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetQualityFormsEvaluationVersions failed: %v", err)
		}
	})
	t.Run("GetQualityFormsEvaluations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/forms/evaluations"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityFormsEvaluations(ctx, c, &quality.GetQualityFormsEvaluationsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetQualityFormsEvaluations failed: %v", err)
		}
	})
	t.Run("GetQualityFormsEvaluationsBulk", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/forms/evaluations/bulk"
		wantQuery = map[string]string{"id": "val", "includeLatestVersionFormName": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityFormsEvaluationsBulk(ctx, c, []string{"val"}, &quality.GetQualityFormsEvaluationsBulkOptions{IncludeLatestVersionFormName: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetQualityFormsEvaluationsBulk failed: %v", err)
		}
	})
	t.Run("GetQualityFormsEvaluationsBulkContexts", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/forms/evaluations/bulk/contexts"
		wantQuery = map[string]string{"contextId": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := quality.GetQualityFormsEvaluationsBulkContexts(ctx, c, []string{"val"})
		if err != nil {
			t.Fatalf("GetQualityFormsEvaluationsBulkContexts failed: %v", err)
		}
	})
	t.Run("GetQualityFormsSurvey", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/forms/surveys/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityFormsSurvey(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetQualityFormsSurvey failed: %v", err)
		}
	})
	t.Run("GetQualityFormsSurveyVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/forms/surveys/test-id/versions"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityFormsSurveyVersions(ctx, c, "test-id", &quality.GetQualityFormsSurveyVersionsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetQualityFormsSurveyVersions failed: %v", err)
		}
	})
	t.Run("GetQualityFormsSurveys", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/forms/surveys"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityFormsSurveys(ctx, c, &quality.GetQualityFormsSurveysOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetQualityFormsSurveys failed: %v", err)
		}
	})
	t.Run("GetQualityFormsSurveysBulk", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/forms/surveys/bulk"
		wantQuery = map[string]string{"id": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityFormsSurveysBulk(ctx, c, []string{"val"})
		if err != nil {
			t.Fatalf("GetQualityFormsSurveysBulk failed: %v", err)
		}
	})
	t.Run("GetQualityFormsSurveysBulkContexts", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/forms/surveys/bulk/contexts"
		wantQuery = map[string]string{"contextId": "val", "published": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := quality.GetQualityFormsSurveysBulkContexts(ctx, c, []string{"val"}, &quality.GetQualityFormsSurveysBulkContextsOptions{Published: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetQualityFormsSurveysBulkContexts failed: %v", err)
		}
	})
	t.Run("GetQualityProgramAgentscoringrule", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/programs/test-id/agentscoringrules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityProgramAgentscoringrule(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetQualityProgramAgentscoringrule failed: %v", err)
		}
	})
	t.Run("GetQualityProgramAgentscoringrules", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/programs/test-id/agentscoringrules"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityProgramAgentscoringrules(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetQualityProgramAgentscoringrules failed: %v", err)
		}
	})
	t.Run("GetQualityPublishedform", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/publishedforms/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityPublishedform(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetQualityPublishedform failed: %v", err)
		}
	})
	t.Run("GetQualityPublishedforms", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/publishedforms"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityPublishedforms(ctx, c, &quality.GetQualityPublishedformsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetQualityPublishedforms failed: %v", err)
		}
	})
	t.Run("GetQualityPublishedformsEvaluation", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/publishedforms/evaluations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityPublishedformsEvaluation(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetQualityPublishedformsEvaluation failed: %v", err)
		}
	})
	t.Run("GetQualityPublishedformsEvaluations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/publishedforms/evaluations"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityPublishedformsEvaluations(ctx, c, &quality.GetQualityPublishedformsEvaluationsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetQualityPublishedformsEvaluations failed: %v", err)
		}
	})
	t.Run("GetQualityPublishedformsEvaluationsDivisionview", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/publishedforms/evaluations/divisionviews/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityPublishedformsEvaluationsDivisionview(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetQualityPublishedformsEvaluationsDivisionview failed: %v", err)
		}
	})
	t.Run("GetQualityPublishedformsEvaluationsDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/publishedforms/evaluations/divisionviews"
		wantQuery = map[string]string{"id": "val", "pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityPublishedformsEvaluationsDivisionviews(ctx, c, []string{"val"}, &quality.GetQualityPublishedformsEvaluationsDivisionviewsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetQualityPublishedformsEvaluationsDivisionviews failed: %v", err)
		}
	})
	t.Run("GetQualityPublishedformsSurvey", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/publishedforms/surveys/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityPublishedformsSurvey(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetQualityPublishedformsSurvey failed: %v", err)
		}
	})
	t.Run("GetQualityPublishedformsSurveys", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/publishedforms/surveys"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityPublishedformsSurveys(ctx, c, &quality.GetQualityPublishedformsSurveysOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetQualityPublishedformsSurveys failed: %v", err)
		}
	})
	t.Run("GetQualityPublishedformsSurveysDivisionview", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/publishedforms/surveys/divisionviews/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityPublishedformsSurveysDivisionview(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetQualityPublishedformsSurveysDivisionview failed: %v", err)
		}
	})
	t.Run("GetQualityPublishedformsSurveysDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/publishedforms/surveys/divisionviews"
		wantQuery = map[string]string{"id": "val", "pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualityPublishedformsSurveysDivisionviews(ctx, c, []string{"val"}, &quality.GetQualityPublishedformsSurveysDivisionviewsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetQualityPublishedformsSurveysDivisionviews failed: %v", err)
		}
	})
	t.Run("GetQualitySurvey", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/surveys/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualitySurvey(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetQualitySurvey failed: %v", err)
		}
	})
	t.Run("GetQualitySurveysScorable", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/quality/surveys/scorable"
		wantQuery = map[string]string{"customerSurveyUrl": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.GetQualitySurveysScorable(ctx, c, "test")
		if err != nil {
			t.Fatalf("GetQualitySurveysScorable failed: %v", err)
		}
	})
	t.Run("PatchQualityFormsSurvey", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/quality/forms/surveys/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PatchQualityFormsSurvey(ctx, c, "test-id", &quality.SurveyForm{})
		if err != nil {
			t.Fatalf("PatchQualityFormsSurvey failed: %v", err)
		}
	})
	t.Run("PostQualityCalibrations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/quality/calibrations"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PostQualityCalibrations(ctx, c, &quality.CalibrationCreate{}, &quality.PostQualityCalibrationsOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostQualityCalibrations failed: %v", err)
		}
	})
	t.Run("PostQualityConversationEvaluations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/quality/conversations/test-id/evaluations"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = map[string]string{"Idempotency-Key": "test"}
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PostQualityConversationEvaluations(ctx, c, "test-id", &quality.EvaluationCreateBody{}, &quality.PostQualityConversationEvaluationsOptions{IdempotencyKey: client.Ptr("test"), Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostQualityConversationEvaluations failed: %v", err)
		}
	})
	t.Run("PostQualityConversationsAuditsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/quality/conversations/audits/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PostQualityConversationsAuditsQuery(ctx, c, &quality.QMAuditQueryRequest{})
		if err != nil {
			t.Fatalf("PostQualityConversationsAuditsQuery failed: %v", err)
		}
	})
	t.Run("PostQualityEvaluationsAggregatesQueryMe", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/quality/evaluations/aggregates/query/me"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PostQualityEvaluationsAggregatesQueryMe(ctx, c, &quality.EvaluationAggregationQueryMe{})
		if err != nil {
			t.Fatalf("PostQualityEvaluationsAggregatesQueryMe failed: %v", err)
		}
	})
	t.Run("PostQualityEvaluationsScoring", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/quality/evaluations/scoring"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PostQualityEvaluationsScoring(ctx, c, &quality.EvaluationFormAndScoringSet{})
		if err != nil {
			t.Fatalf("PostQualityEvaluationsScoring failed: %v", err)
		}
	})
	t.Run("PostQualityEvaluationsSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/quality/evaluations/search"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PostQualityEvaluationsSearch(ctx, c, &quality.EvaluationSearchRequestDTO{})
		if err != nil {
			t.Fatalf("PostQualityEvaluationsSearch failed: %v", err)
		}
	})
	t.Run("PostQualityForms", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/quality/forms"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PostQualityForms(ctx, c, &quality.EvaluationForm{})
		if err != nil {
			t.Fatalf("PostQualityForms failed: %v", err)
		}
	})
	t.Run("PostQualityFormsEvaluations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/quality/forms/evaluations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PostQualityFormsEvaluations(ctx, c, &quality.EvaluationForm{})
		if err != nil {
			t.Fatalf("PostQualityFormsEvaluations failed: %v", err)
		}
	})
	t.Run("PostQualityFormsSurveys", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/quality/forms/surveys"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PostQualityFormsSurveys(ctx, c, &quality.SurveyForm{})
		if err != nil {
			t.Fatalf("PostQualityFormsSurveys failed: %v", err)
		}
	})
	t.Run("PostQualityProgramAgentscoringrules", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/quality/programs/test-id/agentscoringrules"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PostQualityProgramAgentscoringrules(ctx, c, "test-id", &quality.AgentScoringRule{})
		if err != nil {
			t.Fatalf("PostQualityProgramAgentscoringrules failed: %v", err)
		}
	})
	t.Run("PostQualityPublishedforms", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/quality/publishedforms"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PostQualityPublishedforms(ctx, c, &quality.PublishForm{})
		if err != nil {
			t.Fatalf("PostQualityPublishedforms failed: %v", err)
		}
	})
	t.Run("PostQualityPublishedformsEvaluations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/quality/publishedforms/evaluations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PostQualityPublishedformsEvaluations(ctx, c, &quality.PublishForm{})
		if err != nil {
			t.Fatalf("PostQualityPublishedformsEvaluations failed: %v", err)
		}
	})
	t.Run("PostQualityPublishedformsSurveys", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/quality/publishedforms/surveys"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PostQualityPublishedformsSurveys(ctx, c, &quality.PublishForm{})
		if err != nil {
			t.Fatalf("PostQualityPublishedformsSurveys failed: %v", err)
		}
	})
	t.Run("PostQualitySurveys", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/quality/surveys"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PostQualitySurveys(ctx, c, &quality.CreateSurveyRequest{})
		if err != nil {
			t.Fatalf("PostQualitySurveys failed: %v", err)
		}
	})
	t.Run("PostQualitySurveysScoring", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/quality/surveys/scoring"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PostQualitySurveysScoring(ctx, c, &quality.SurveyFormAndScoringSet{})
		if err != nil {
			t.Fatalf("PostQualitySurveysScoring failed: %v", err)
		}
	})
	t.Run("PutQualityCalibration", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/quality/calibrations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PutQualityCalibration(ctx, c, "test-id", &quality.Calibration{})
		if err != nil {
			t.Fatalf("PutQualityCalibration failed: %v", err)
		}
	})
	t.Run("PutQualityConversationEvaluation", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/quality/conversations/test-id/evaluations/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PutQualityConversationEvaluation(ctx, c, "test-id", "test-id", &quality.Evaluation{}, &quality.PutQualityConversationEvaluationOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PutQualityConversationEvaluation failed: %v", err)
		}
	})
	t.Run("PutQualityForm", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/quality/forms/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PutQualityForm(ctx, c, "test-id", &quality.EvaluationForm{})
		if err != nil {
			t.Fatalf("PutQualityForm failed: %v", err)
		}
	})
	t.Run("PutQualityFormsEvaluation", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/quality/forms/evaluations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PutQualityFormsEvaluation(ctx, c, "test-id", &quality.EvaluationForm{})
		if err != nil {
			t.Fatalf("PutQualityFormsEvaluation failed: %v", err)
		}
	})
	t.Run("PutQualityFormsEvaluationAiscoringSettings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/quality/forms/evaluations/test-id/aiscoring/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PutQualityFormsEvaluationAiscoringSettings(ctx, c, "test-id", &quality.AiScoringSettings{})
		if err != nil {
			t.Fatalf("PutQualityFormsEvaluationAiscoringSettings failed: %v", err)
		}
	})
	t.Run("PutQualityFormsSurvey", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/quality/forms/surveys/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PutQualityFormsSurvey(ctx, c, "test-id", &quality.SurveyForm{})
		if err != nil {
			t.Fatalf("PutQualityFormsSurvey failed: %v", err)
		}
	})
	t.Run("PutQualityProgramAgentscoringrule", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/quality/programs/test-id/agentscoringrules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PutQualityProgramAgentscoringrule(ctx, c, "test-id", "test-id", &quality.AgentScoringRule{})
		if err != nil {
			t.Fatalf("PutQualityProgramAgentscoringrule failed: %v", err)
		}
	})
	t.Run("PutQualitySurveysScorable", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/quality/surveys/scorable"
		wantQuery = map[string]string{"customerSurveyUrl": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := quality.PutQualitySurveysScorable(ctx, c, "test", &quality.ScorableSurvey{})
		if err != nil {
			t.Fatalf("PutQualitySurveysScorable failed: %v", err)
		}
	})
}
