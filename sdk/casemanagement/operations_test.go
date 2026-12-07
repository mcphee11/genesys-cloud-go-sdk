package casemanagement_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/casemanagement"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

func TestCasemanagementEndpoints(t *testing.T) {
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

	t.Run("DeleteCasemanagementCase", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/casemanagement/cases/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.DeleteCasemanagementCase(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteCasemanagementCase failed: %v", err)
		}
	})
	t.Run("DeleteCasemanagementCaseCommentsMeCommentId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/casemanagement/cases/test-id/comments/me/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.DeleteCasemanagementCaseCommentsMeCommentId(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteCasemanagementCaseCommentsMeCommentId failed: %v", err)
		}
	})
	t.Run("DeleteCasemanagementCaseplan", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/casemanagement/caseplans/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.DeleteCasemanagementCaseplan(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteCasemanagementCaseplan failed: %v", err)
		}
	})
	t.Run("DeleteCasemanagementCaseplanDataschema", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/casemanagement/caseplans/test-id/dataschemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.DeleteCasemanagementCaseplanDataschema(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteCasemanagementCaseplanDataschema failed: %v", err)
		}
	})
	t.Run("DeleteCasemanagementCaseplanStageplan", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/casemanagement/caseplans/test-id/stageplans/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.DeleteCasemanagementCaseplanStageplan(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteCasemanagementCaseplanStageplan failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCase", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/cases/test-id"
		wantQuery = map[string]string{"expands": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCase(ctx, c, "test-id", &casemanagement.GetCasemanagementCaseOptions{Expands: []string{"val"}})
		if err != nil {
			t.Fatalf("GetCasemanagementCase failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCaseAssociation", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/cases/test-id/associations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCaseAssociation(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetCasemanagementCaseAssociation failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCaseAssociations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/cases/test-id/associations"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCaseAssociations(ctx, c, "test-id", &casemanagement.GetCasemanagementCaseAssociationsOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetCasemanagementCaseAssociations failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCaseComment", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/cases/test-id/comments/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCaseComment(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetCasemanagementCaseComment failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCaseComments", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/cases/test-id/comments"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCaseComments(ctx, c, "test-id", &casemanagement.GetCasemanagementCaseCommentsOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetCasemanagementCaseComments failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCaseStage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/cases/test-id/stages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCaseStage(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetCasemanagementCaseStage failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCaseStageStep", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/cases/test-id/stages/test-id/steps/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCaseStageStep(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetCasemanagementCaseStageStep failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCaseStageSteps", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/cases/test-id/stages/test-id/steps"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCaseStageSteps(ctx, c, "test-id", "test-id", &casemanagement.GetCasemanagementCaseStageStepsOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetCasemanagementCaseStageSteps failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCaseStages", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/cases/test-id/stages"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCaseStages(ctx, c, "test-id", &casemanagement.GetCasemanagementCaseStagesOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetCasemanagementCaseStages failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCaseTerminateJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/cases/test-id/terminate/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCaseTerminateJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetCasemanagementCaseTerminateJob failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCaseplan", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/caseplans/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCaseplan(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetCasemanagementCaseplan failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCaseplanVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/caseplans/test-id/versions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCaseplanVersion(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetCasemanagementCaseplanVersion failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCaseplanVersionDataschemas", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/caseplans/test-id/versions/test-id/dataschemas"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCaseplanVersionDataschemas(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetCasemanagementCaseplanVersionDataschemas failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCaseplanVersionIntakesettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/caseplans/test-id/versions/test-id/intakesettings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCaseplanVersionIntakesettings(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetCasemanagementCaseplanVersionIntakesettings failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCaseplanVersionStageplan", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/caseplans/test-id/versions/test-id/stageplans/test-id"
		wantQuery = map[string]string{"expands": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCaseplanVersionStageplan(ctx, c, "test-id", "test-id", "test-id", &casemanagement.GetCasemanagementCaseplanVersionStageplanOptions{Expands: []string{"val"}})
		if err != nil {
			t.Fatalf("GetCasemanagementCaseplanVersionStageplan failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCaseplanVersionStageplanStepplan", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/caseplans/test-id/versions/test-id/stageplans/test-id/stepplans/test-id"
		wantQuery = map[string]string{"expands": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCaseplanVersionStageplanStepplan(ctx, c, "test-id", "test-id", "test-id", "test-id", &casemanagement.GetCasemanagementCaseplanVersionStageplanStepplanOptions{Expands: []string{"val"}})
		if err != nil {
			t.Fatalf("GetCasemanagementCaseplanVersionStageplanStepplan failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCaseplanVersionStageplanStepplans", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/caseplans/test-id/versions/test-id/stageplans/test-id/stepplans"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCaseplanVersionStageplanStepplans(ctx, c, "test-id", "test-id", "test-id", &casemanagement.GetCasemanagementCaseplanVersionStageplanStepplansOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetCasemanagementCaseplanVersionStageplanStepplans failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCaseplanVersionStageplans", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/caseplans/test-id/versions/test-id/stageplans"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCaseplanVersionStageplans(ctx, c, "test-id", "test-id", &casemanagement.GetCasemanagementCaseplanVersionStageplansOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetCasemanagementCaseplanVersionStageplans failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCaseplans", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/caseplans"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCaseplans(ctx, c, &casemanagement.GetCasemanagementCaseplansOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetCasemanagementCaseplans failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCasesExternalcontact", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/cases/externalcontacts/test-id"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCasesExternalcontact(ctx, c, "test-id", &casemanagement.GetCasemanagementCasesExternalcontactOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetCasemanagementCasesExternalcontact failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCasesQueryJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/cases/query/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCasesQueryJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetCasemanagementCasesQueryJob failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCasesQueryJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/cases/query/jobs/test-id/results"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCasesQueryJobResults(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetCasemanagementCasesQueryJobResults failed: %v", err)
		}
	})
	t.Run("GetCasemanagementCasesReference", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/casemanagement/cases/references/test-id"
		wantQuery = map[string]string{"expands": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.GetCasemanagementCasesReference(ctx, c, "test-id", &casemanagement.GetCasemanagementCasesReferenceOptions{Expands: []string{"val"}})
		if err != nil {
			t.Fatalf("GetCasemanagementCasesReference failed: %v", err)
		}
	})
	t.Run("PatchCasemanagementCaseDatedue", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/casemanagement/cases/test-id/datedue"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PatchCasemanagementCaseDatedue(ctx, c, "test-id", &casemanagement.CaseDateDueUpdate{})
		if err != nil {
			t.Fatalf("PatchCasemanagementCaseDatedue failed: %v", err)
		}
	})
	t.Run("PatchCasemanagementCaseOwner", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/casemanagement/cases/test-id/owner"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PatchCasemanagementCaseOwner(ctx, c, "test-id", &casemanagement.CaseOwnerUpdate{})
		if err != nil {
			t.Fatalf("PatchCasemanagementCaseOwner failed: %v", err)
		}
	})
	t.Run("PatchCasemanagementCasePriority", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/casemanagement/cases/test-id/priority"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PatchCasemanagementCasePriority(ctx, c, "test-id", &casemanagement.CasePriorityUpdate{})
		if err != nil {
			t.Fatalf("PatchCasemanagementCasePriority failed: %v", err)
		}
	})
	t.Run("PatchCasemanagementCaseSummary", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/casemanagement/cases/test-id/summary"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PatchCasemanagementCaseSummary(ctx, c, "test-id", &casemanagement.CaseSummaryUpdate{})
		if err != nil {
			t.Fatalf("PatchCasemanagementCaseSummary failed: %v", err)
		}
	})
	t.Run("PatchCasemanagementCaseplan", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/casemanagement/caseplans/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PatchCasemanagementCaseplan(ctx, c, "test-id", &casemanagement.CaseplanUpdate{})
		if err != nil {
			t.Fatalf("PatchCasemanagementCaseplan failed: %v", err)
		}
	})
	t.Run("PatchCasemanagementCaseplanStageplan", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/casemanagement/caseplans/test-id/stageplans/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PatchCasemanagementCaseplanStageplan(ctx, c, "test-id", "test-id", &casemanagement.StageplanUpdate{})
		if err != nil {
			t.Fatalf("PatchCasemanagementCaseplanStageplan failed: %v", err)
		}
	})
	t.Run("PatchCasemanagementCaseplanStageplanStepplan", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/casemanagement/caseplans/test-id/stageplans/test-id/stepplans/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PatchCasemanagementCaseplanStageplanStepplan(ctx, c, "test-id", "test-id", "test-id", &casemanagement.StepplanUpdate{})
		if err != nil {
			t.Fatalf("PatchCasemanagementCaseplanStageplanStepplan failed: %v", err)
		}
	})
	t.Run("PostCasemanagementCaseAssociations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/casemanagement/cases/test-id/associations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PostCasemanagementCaseAssociations(ctx, c, "test-id", &casemanagement.CaseAssociationCreate{})
		if err != nil {
			t.Fatalf("PostCasemanagementCaseAssociations failed: %v", err)
		}
	})
	t.Run("PostCasemanagementCaseComments", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/casemanagement/cases/test-id/comments"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PostCasemanagementCaseComments(ctx, c, "test-id", &casemanagement.CommentCreate{})
		if err != nil {
			t.Fatalf("PostCasemanagementCaseComments failed: %v", err)
		}
	})
	t.Run("PostCasemanagementCaseTerminateJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/casemanagement/cases/test-id/terminate/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PostCasemanagementCaseTerminateJobs(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostCasemanagementCaseTerminateJobs failed: %v", err)
		}
	})
	t.Run("PostCasemanagementCaseplanDataschemas", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/casemanagement/caseplans/test-id/dataschemas"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PostCasemanagementCaseplanDataschemas(ctx, c, "test-id", &casemanagement.CaseplanDataSchemaRequest{})
		if err != nil {
			t.Fatalf("PostCasemanagementCaseplanDataschemas failed: %v", err)
		}
	})
	t.Run("PostCasemanagementCaseplanPublish", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/casemanagement/caseplans/test-id/publish"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PostCasemanagementCaseplanPublish(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostCasemanagementCaseplanPublish failed: %v", err)
		}
	})
	t.Run("PostCasemanagementCaseplanStageplanReposition", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/casemanagement/caseplans/test-id/stageplans/test-id/reposition"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PostCasemanagementCaseplanStageplanReposition(ctx, c, "test-id", "test-id", &casemanagement.StageplanReposition{})
		if err != nil {
			t.Fatalf("PostCasemanagementCaseplanStageplanReposition failed: %v", err)
		}
	})
	t.Run("PostCasemanagementCaseplanStageplans", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/casemanagement/caseplans/test-id/stageplans"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PostCasemanagementCaseplanStageplans(ctx, c, "test-id", &casemanagement.StageplanCreate{})
		if err != nil {
			t.Fatalf("PostCasemanagementCaseplanStageplans failed: %v", err)
		}
	})
	t.Run("PostCasemanagementCaseplanVersions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/casemanagement/caseplans/test-id/versions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PostCasemanagementCaseplanVersions(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostCasemanagementCaseplanVersions failed: %v", err)
		}
	})
	t.Run("PostCasemanagementCaseplans", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/casemanagement/caseplans"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PostCasemanagementCaseplans(ctx, c, &casemanagement.CaseplanCreate{})
		if err != nil {
			t.Fatalf("PostCasemanagementCaseplans failed: %v", err)
		}
	})
	t.Run("PostCasemanagementCaseplansQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/casemanagement/caseplans/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PostCasemanagementCaseplansQuery(ctx, c, &casemanagement.CaseplanQueryRequest{})
		if err != nil {
			t.Fatalf("PostCasemanagementCaseplansQuery failed: %v", err)
		}
	})
	t.Run("PostCasemanagementCases", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/casemanagement/cases"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PostCasemanagementCases(ctx, c, &casemanagement.CaseCreate{})
		if err != nil {
			t.Fatalf("PostCasemanagementCases failed: %v", err)
		}
	})
	t.Run("PostCasemanagementCasesAssociationsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/casemanagement/cases/associations/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PostCasemanagementCasesAssociationsQuery(ctx, c, &casemanagement.CaseAssociationQuery{})
		if err != nil {
			t.Fatalf("PostCasemanagementCasesAssociationsQuery failed: %v", err)
		}
	})
	t.Run("PostCasemanagementCasesQueryJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/casemanagement/cases/query/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PostCasemanagementCasesQueryJobs(ctx, c, &casemanagement.CaseQueryJobCreate{})
		if err != nil {
			t.Fatalf("PostCasemanagementCasesQueryJobs failed: %v", err)
		}
	})
	t.Run("PutCasemanagementCaseplanDataschema", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/casemanagement/caseplans/test-id/dataschemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PutCasemanagementCaseplanDataschema(ctx, c, "test-id", "test-id", &casemanagement.CaseplanDataSchemaRequest{})
		if err != nil {
			t.Fatalf("PutCasemanagementCaseplanDataschema failed: %v", err)
		}
	})
	t.Run("PutCasemanagementCaseplanIntakesettings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/casemanagement/caseplans/test-id/intakesettings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := casemanagement.PutCasemanagementCaseplanIntakesettings(ctx, c, "test-id", &casemanagement.IntakeSettingsUpdate{})
		if err != nil {
			t.Fatalf("PutCasemanagementCaseplanIntakesettings failed: %v", err)
		}
	})
}
