package learning_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/learning"
)

func TestLearningEndpoints(t *testing.T) {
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

	t.Run("DeleteLearningAssignment", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/learning/assignments/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := learning.DeleteLearningAssignment(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteLearningAssignment failed: %v", err)
		}
	})
	t.Run("DeleteLearningModule", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/learning/modules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := learning.DeleteLearningModule(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteLearningModule failed: %v", err)
		}
	})
	t.Run("GetLearningAssignment", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/learning/assignments/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.GetLearningAssignment(ctx, c, "test-id", &learning.GetLearningAssignmentOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetLearningAssignment failed: %v", err)
		}
	})
	t.Run("GetLearningAssignmentStep", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/learning/assignments/test-id/steps/test-id"
		wantQuery = map[string]string{"shareableContentObjectId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.GetLearningAssignmentStep(ctx, c, "test-id", "test-id", &learning.GetLearningAssignmentStepOptions{ShareableContentObjectId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetLearningAssignmentStep failed: %v", err)
		}
	})
	t.Run("GetLearningAssignments", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/learning/assignments"
		wantQuery = map[string]string{"moduleId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.GetLearningAssignments(ctx, c, &learning.GetLearningAssignmentsOptions{ModuleId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetLearningAssignments failed: %v", err)
		}
	})
	t.Run("GetLearningAssignmentsMe", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/learning/assignments/me"
		wantQuery = map[string]string{"moduleId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.GetLearningAssignmentsMe(ctx, c, &learning.GetLearningAssignmentsMeOptions{ModuleId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetLearningAssignmentsMe failed: %v", err)
		}
	})
	t.Run("GetLearningModule", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/learning/modules/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.GetLearningModule(ctx, c, "test-id", &learning.GetLearningModuleOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetLearningModule failed: %v", err)
		}
	})
	t.Run("GetLearningModuleJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/learning/modules/test-id/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.GetLearningModuleJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetLearningModuleJob failed: %v", err)
		}
	})
	t.Run("GetLearningModulePreview", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/learning/modules/test-id/preview"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.GetLearningModulePreview(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetLearningModulePreview failed: %v", err)
		}
	})
	t.Run("GetLearningModuleRule", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/learning/modules/test-id/rule"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.GetLearningModuleRule(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetLearningModuleRule failed: %v", err)
		}
	})
	t.Run("GetLearningModuleVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/learning/modules/test-id/versions/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.GetLearningModuleVersion(ctx, c, "test-id", "test-id", &learning.GetLearningModuleVersionOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetLearningModuleVersion failed: %v", err)
		}
	})
	t.Run("GetLearningModules", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/learning/modules"
		wantQuery = map[string]string{"types": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.GetLearningModules(ctx, c, &learning.GetLearningModulesOptions{Types: []string{"val"}})
		if err != nil {
			t.Fatalf("GetLearningModules failed: %v", err)
		}
	})
	t.Run("GetLearningModulesAssignments", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/learning/modules/assignments"
		wantQuery = map[string]string{"pageSize": "1", "userIds": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.GetLearningModulesAssignments(ctx, c, []string{"val"}, &learning.GetLearningModulesAssignmentsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetLearningModulesAssignments failed: %v", err)
		}
	})
	t.Run("GetLearningModulesCoverartCoverArtId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/learning/modules/coverart/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.GetLearningModulesCoverartCoverArtId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetLearningModulesCoverartCoverArtId failed: %v", err)
		}
	})
	t.Run("GetLearningScheduleslotsJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/learning/scheduleslots/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.GetLearningScheduleslotsJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetLearningScheduleslotsJob failed: %v", err)
		}
	})
	t.Run("GetLearningScormScormId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/learning/scorm/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.GetLearningScormScormId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetLearningScormScormId failed: %v", err)
		}
	})
	t.Run("PatchLearningAssignment", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/learning/assignments/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.PatchLearningAssignment(ctx, c, "test-id", &learning.LearningAssignmentUpdate{})
		if err != nil {
			t.Fatalf("PatchLearningAssignment failed: %v", err)
		}
	})
	t.Run("PatchLearningAssignmentReschedule", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/learning/assignments/test-id/reschedule"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.PatchLearningAssignmentReschedule(ctx, c, "test-id", &learning.LearningAssignmentReschedule{})
		if err != nil {
			t.Fatalf("PatchLearningAssignmentReschedule failed: %v", err)
		}
	})
	t.Run("PatchLearningAssignmentStep", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/learning/assignments/test-id/steps/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.PatchLearningAssignmentStep(ctx, c, "test-id", "test-id", &learning.LearningAssignmentStep{})
		if err != nil {
			t.Fatalf("PatchLearningAssignmentStep failed: %v", err)
		}
	})
	t.Run("PatchLearningModuleUserAssignments", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/learning/modules/test-id/users/test-id/assignments"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.PatchLearningModuleUserAssignments(ctx, c, "test-id", "test-id", &learning.LearningAssignmentExternalUpdate{})
		if err != nil {
			t.Fatalf("PatchLearningModuleUserAssignments failed: %v", err)
		}
	})
	t.Run("PostLearningAssessmentsScoring", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/learning/assessments/scoring"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.PostLearningAssessmentsScoring(ctx, c, &learning.LearningAssessmentScoringRequest{})
		if err != nil {
			t.Fatalf("PostLearningAssessmentsScoring failed: %v", err)
		}
	})
	t.Run("PostLearningAssignmentReassign", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/learning/assignments/test-id/reassign"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.PostLearningAssignmentReassign(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostLearningAssignmentReassign failed: %v", err)
		}
	})
	t.Run("PostLearningAssignmentReset", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/learning/assignments/test-id/reset"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.PostLearningAssignmentReset(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostLearningAssignmentReset failed: %v", err)
		}
	})
	t.Run("PostLearningAssignments", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/learning/assignments"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.PostLearningAssignments(ctx, c, &learning.LearningAssignmentCreate{})
		if err != nil {
			t.Fatalf("PostLearningAssignments failed: %v", err)
		}
	})
	t.Run("PostLearningAssignmentsAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/learning/assignments/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.PostLearningAssignmentsAggregatesQuery(ctx, c, &learning.LearningAssignmentAggregateParam{})
		if err != nil {
			t.Fatalf("PostLearningAssignmentsAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostLearningAssignmentsBulkadd", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/learning/assignments/bulkadd"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.PostLearningAssignmentsBulkadd(ctx, c, []*learning.LearningAssignmentItem{{}})
		if err != nil {
			t.Fatalf("PostLearningAssignmentsBulkadd failed: %v", err)
		}
	})
	t.Run("PostLearningAssignmentsBulkremove", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/learning/assignments/bulkremove"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.PostLearningAssignmentsBulkremove(ctx, c, []string{"test"})
		if err != nil {
			t.Fatalf("PostLearningAssignmentsBulkremove failed: %v", err)
		}
	})
	t.Run("PostLearningModuleJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/learning/modules/test-id/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.PostLearningModuleJobs(ctx, c, "test-id", &learning.LearningModuleJobRequest{})
		if err != nil {
			t.Fatalf("PostLearningModuleJobs failed: %v", err)
		}
	})
	t.Run("PostLearningModulePublish", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/learning/modules/test-id/publish"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.PostLearningModulePublish(ctx, c, "test-id", &learning.LearningModulePublishRequest{})
		if err != nil {
			t.Fatalf("PostLearningModulePublish failed: %v", err)
		}
	})
	t.Run("PostLearningModules", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/learning/modules"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.PostLearningModules(ctx, c, &learning.LearningModuleRequest{})
		if err != nil {
			t.Fatalf("PostLearningModules failed: %v", err)
		}
	})
	t.Run("PostLearningRulesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/learning/rules/query"
		wantQuery = map[string]string{"pageNumber": "1", "pageSize": "1"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.PostLearningRulesQuery(ctx, c, 1, 1, &learning.LearningAssignmentUserQuery{})
		if err != nil {
			t.Fatalf("PostLearningRulesQuery failed: %v", err)
		}
	})
	t.Run("PostLearningScheduleslotsJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/learning/scheduleslots/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.PostLearningScheduleslotsJobs(ctx, c, &learning.LearningScheduleSlotsJobRequest{})
		if err != nil {
			t.Fatalf("PostLearningScheduleslotsJobs failed: %v", err)
		}
	})
	t.Run("PostLearningScheduleslotsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/learning/scheduleslots/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.PostLearningScheduleslotsQuery(ctx, c, &learning.LearningScheduleSlotsQueryRequest{})
		if err != nil {
			t.Fatalf("PostLearningScheduleslotsQuery failed: %v", err)
		}
	})
	t.Run("PostLearningScorm", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/learning/scorm"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.PostLearningScorm(ctx, c, &learning.LearningScormUploadRequest{})
		if err != nil {
			t.Fatalf("PostLearningScorm failed: %v", err)
		}
	})
	t.Run("PutLearningModule", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/learning/modules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.PutLearningModule(ctx, c, "test-id", &learning.LearningModuleRequest{})
		if err != nil {
			t.Fatalf("PutLearningModule failed: %v", err)
		}
	})
	t.Run("PutLearningModulePreview", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/learning/modules/test-id/preview"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.PutLearningModulePreview(ctx, c, "test-id", &learning.LearningModulePreviewUpdateRequest{})
		if err != nil {
			t.Fatalf("PutLearningModulePreview failed: %v", err)
		}
	})
	t.Run("PutLearningModuleRule", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/learning/modules/test-id/rule"
		wantQuery = map[string]string{"assign": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := learning.PutLearningModuleRule(ctx, c, "test-id", &learning.LearningModuleRule{}, &learning.PutLearningModuleRuleOptions{Assign: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PutLearningModuleRule failed: %v", err)
		}
	})
}
