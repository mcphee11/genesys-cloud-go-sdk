package recording_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/recording"
)

func TestRecordingEndpoints(t *testing.T) {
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

	t.Run("DeleteConversationRecordingAnnotation", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/conversations/test-id/recordings/test-id/annotations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := recording.DeleteConversationRecordingAnnotation(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteConversationRecordingAnnotation failed: %v", err)
		}
	})
	t.Run("DeleteOrphanrecording", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/orphanrecordings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.DeleteOrphanrecording(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteOrphanrecording failed: %v", err)
		}
	})
	t.Run("DeleteRecordingCrossplatformMediaretentionpolicies", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/recording/crossplatform/mediaretentionpolicies"
		wantQuery = map[string]string{"ids": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := recording.DeleteRecordingCrossplatformMediaretentionpolicies(ctx, c, "test")
		if err != nil {
			t.Fatalf("DeleteRecordingCrossplatformMediaretentionpolicies failed: %v", err)
		}
	})
	t.Run("DeleteRecordingCrossplatformMediaretentionpolicy", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/recording/crossplatform/mediaretentionpolicies/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := recording.DeleteRecordingCrossplatformMediaretentionpolicy(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteRecordingCrossplatformMediaretentionpolicy failed: %v", err)
		}
	})
	t.Run("DeleteRecordingJob", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/recording/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := recording.DeleteRecordingJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteRecordingJob failed: %v", err)
		}
	})
	t.Run("DeleteRecordingMediaretentionpolicies", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/recording/mediaretentionpolicies"
		wantQuery = map[string]string{"ids": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := recording.DeleteRecordingMediaretentionpolicies(ctx, c, "test")
		if err != nil {
			t.Fatalf("DeleteRecordingMediaretentionpolicies failed: %v", err)
		}
	})
	t.Run("DeleteRecordingMediaretentionpolicy", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/recording/mediaretentionpolicies/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := recording.DeleteRecordingMediaretentionpolicy(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteRecordingMediaretentionpolicy failed: %v", err)
		}
	})
	t.Run("GetConversationRecording", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/recordings/test-id"
		wantQuery = map[string]string{"formatId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetConversationRecording(ctx, c, "test-id", "test-id", &recording.GetConversationRecordingOptions{FormatId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetConversationRecording failed: %v", err)
		}
	})
	t.Run("GetConversationRecordingAnnotation", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/recordings/test-id/annotations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetConversationRecordingAnnotation(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationRecordingAnnotation failed: %v", err)
		}
	})
	t.Run("GetConversationRecordingAnnotations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/recordings/test-id/annotations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := recording.GetConversationRecordingAnnotations(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationRecordingAnnotations failed: %v", err)
		}
	})
	t.Run("GetConversationRecordingmetadata", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/recordingmetadata"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := recording.GetConversationRecordingmetadata(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationRecordingmetadata failed: %v", err)
		}
	})
	t.Run("GetConversationRecordingmetadataRecordingId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/recordingmetadata/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetConversationRecordingmetadataRecordingId(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationRecordingmetadataRecordingId failed: %v", err)
		}
	})
	t.Run("GetConversationRecordings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/recordings"
		wantQuery = map[string]string{"maxWaitMs": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := recording.GetConversationRecordings(ctx, c, "test-id", &recording.GetConversationRecordingsOptions{MaxWaitMs: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetConversationRecordings failed: %v", err)
		}
	})
	t.Run("GetOrphanrecording", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orphanrecordings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetOrphanrecording(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetOrphanrecording failed: %v", err)
		}
	})
	t.Run("GetOrphanrecordingMedia", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orphanrecordings/test-id/media"
		wantQuery = map[string]string{"formatId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetOrphanrecordingMedia(ctx, c, "test-id", &recording.GetOrphanrecordingMediaOptions{FormatId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetOrphanrecordingMedia failed: %v", err)
		}
	})
	t.Run("GetOrphanrecordings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/orphanrecordings"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetOrphanrecordings(ctx, c, &recording.GetOrphanrecordingsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetOrphanrecordings failed: %v", err)
		}
	})
	t.Run("GetRecordingBatchrequest", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/recording/batchrequests/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetRecordingBatchrequest(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRecordingBatchrequest failed: %v", err)
		}
	})
	t.Run("GetRecordingCrossplatformMediaretentionpolicies", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/recording/crossplatform/mediaretentionpolicies"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetRecordingCrossplatformMediaretentionpolicies(ctx, c, &recording.GetRecordingCrossplatformMediaretentionpoliciesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRecordingCrossplatformMediaretentionpolicies failed: %v", err)
		}
	})
	t.Run("GetRecordingCrossplatformMediaretentionpolicy", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/recording/crossplatform/mediaretentionpolicies/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetRecordingCrossplatformMediaretentionpolicy(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRecordingCrossplatformMediaretentionpolicy failed: %v", err)
		}
	})
	t.Run("GetRecordingJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/recording/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetRecordingJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRecordingJob failed: %v", err)
		}
	})
	t.Run("GetRecordingJobFailedrecordings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/recording/jobs/test-id/failedrecordings"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetRecordingJobFailedrecordings(ctx, c, "test-id", &recording.GetRecordingJobFailedrecordingsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRecordingJobFailedrecordings failed: %v", err)
		}
	})
	t.Run("GetRecordingJobs", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/recording/jobs"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetRecordingJobs(ctx, c, &recording.GetRecordingJobsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRecordingJobs failed: %v", err)
		}
	})
	t.Run("GetRecordingKeyconfiguration", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/recording/keyconfigurations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetRecordingKeyconfiguration(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRecordingKeyconfiguration failed: %v", err)
		}
	})
	t.Run("GetRecordingKeyconfigurations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/recording/keyconfigurations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetRecordingKeyconfigurations(ctx, c)
		if err != nil {
			t.Fatalf("GetRecordingKeyconfigurations failed: %v", err)
		}
	})
	t.Run("GetRecordingMediaretentionpolicies", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/recording/mediaretentionpolicies"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetRecordingMediaretentionpolicies(ctx, c, &recording.GetRecordingMediaretentionpoliciesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRecordingMediaretentionpolicies failed: %v", err)
		}
	})
	t.Run("GetRecordingMediaretentionpolicy", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/recording/mediaretentionpolicies/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetRecordingMediaretentionpolicy(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRecordingMediaretentionpolicy failed: %v", err)
		}
	})
	t.Run("GetRecordingRecordingkeys", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/recording/recordingkeys"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetRecordingRecordingkeys(ctx, c, &recording.GetRecordingRecordingkeysOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetRecordingRecordingkeys failed: %v", err)
		}
	})
	t.Run("GetRecordingRecordingkeysRotationschedule", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/recording/recordingkeys/rotationschedule"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetRecordingRecordingkeysRotationschedule(ctx, c)
		if err != nil {
			t.Fatalf("GetRecordingRecordingkeysRotationschedule failed: %v", err)
		}
	})
	t.Run("GetRecordingSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/recording/settings"
		wantQuery = map[string]string{"createDefault": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetRecordingSettings(ctx, c, &recording.GetRecordingSettingsOptions{CreateDefault: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetRecordingSettings failed: %v", err)
		}
	})
	t.Run("GetRecordingSnippetsSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/recording/snippets/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetRecordingSnippetsSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetRecordingSnippetsSettings failed: %v", err)
		}
	})
	t.Run("GetRecordingUploadsReport", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/recording/uploads/reports/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetRecordingUploadsReport(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetRecordingUploadsReport failed: %v", err)
		}
	})
	t.Run("GetRecordingsRetentionQuery", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/recordings/retention/query"
		wantQuery = map[string]string{"cursor": "test", "retentionThresholdDays": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetRecordingsRetentionQuery(ctx, c, 1, &recording.GetRecordingsRetentionQueryOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetRecordingsRetentionQuery failed: %v", err)
		}
	})
	t.Run("GetRecordingsScreensessionsDetails", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/recordings/screensessions/details"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.GetRecordingsScreensessionsDetails(ctx, c)
		if err != nil {
			t.Fatalf("GetRecordingsScreensessionsDetails failed: %v", err)
		}
	})
	t.Run("PatchRecordingCrossplatformMediaretentionpolicy", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/recording/crossplatform/mediaretentionpolicies/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PatchRecordingCrossplatformMediaretentionpolicy(ctx, c, "test-id", &recording.CrossPlatformPolicyUpdate{})
		if err != nil {
			t.Fatalf("PatchRecordingCrossplatformMediaretentionpolicy failed: %v", err)
		}
	})
	t.Run("PatchRecordingMediaretentionpolicy", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/recording/mediaretentionpolicies/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PatchRecordingMediaretentionpolicy(ctx, c, "test-id", &recording.PolicyUpdate{})
		if err != nil {
			t.Fatalf("PatchRecordingMediaretentionpolicy failed: %v", err)
		}
	})
	t.Run("PostConversationRecordingAnnotations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/recordings/test-id/annotations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PostConversationRecordingAnnotations(ctx, c, "test-id", "test-id", &recording.Annotation{})
		if err != nil {
			t.Fatalf("PostConversationRecordingAnnotations failed: %v", err)
		}
	})
	t.Run("PostRecordingBatchrequests", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/recording/batchrequests"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PostRecordingBatchrequests(ctx, c, &recording.BatchDownloadJobSubmission{})
		if err != nil {
			t.Fatalf("PostRecordingBatchrequests failed: %v", err)
		}
	})
	t.Run("PostRecordingCrossplatformMediaretentionpolicies", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/recording/crossplatform/mediaretentionpolicies"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PostRecordingCrossplatformMediaretentionpolicies(ctx, c, &recording.CrossPlatformPolicyCreate{})
		if err != nil {
			t.Fatalf("PostRecordingCrossplatformMediaretentionpolicies failed: %v", err)
		}
	})
	t.Run("PostRecordingJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/recording/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PostRecordingJobs(ctx, c, &recording.RecordingJobsQuery{})
		if err != nil {
			t.Fatalf("PostRecordingJobs failed: %v", err)
		}
	})
	t.Run("PostRecordingKeyconfigurations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/recording/keyconfigurations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PostRecordingKeyconfigurations(ctx, c, &recording.RecordingEncryptionConfiguration{})
		if err != nil {
			t.Fatalf("PostRecordingKeyconfigurations failed: %v", err)
		}
	})
	t.Run("PostRecordingKeyconfigurationsValidate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/recording/keyconfigurations/validate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PostRecordingKeyconfigurationsValidate(ctx, c, &recording.RecordingEncryptionConfiguration{})
		if err != nil {
			t.Fatalf("PostRecordingKeyconfigurationsValidate failed: %v", err)
		}
	})
	t.Run("PostRecordingLocalkeys", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/recording/localkeys"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PostRecordingLocalkeys(ctx, c, &recording.LocalEncryptionKeyRequest{})
		if err != nil {
			t.Fatalf("PostRecordingLocalkeys failed: %v", err)
		}
	})
	t.Run("PostRecordingMediaretentionpolicies", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/recording/mediaretentionpolicies"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PostRecordingMediaretentionpolicies(ctx, c, &recording.PolicyCreate{})
		if err != nil {
			t.Fatalf("PostRecordingMediaretentionpolicies failed: %v", err)
		}
	})
	t.Run("PostRecordingRecordingkeys", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/recording/recordingkeys"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PostRecordingRecordingkeys(ctx, c)
		if err != nil {
			t.Fatalf("PostRecordingRecordingkeys failed: %v", err)
		}
	})
	t.Run("PostRecordingUploadsReports", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/recording/uploads/reports"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PostRecordingUploadsReports(ctx, c, &recording.RecordingUploadReportRequest{})
		if err != nil {
			t.Fatalf("PostRecordingUploadsReports failed: %v", err)
		}
	})
	t.Run("PostRecordingsDeletionprotection", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/recordings/deletionprotection"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := recording.PostRecordingsDeletionprotection(ctx, c, &recording.ConversationDeletionProtectionQuery{})
		if err != nil {
			t.Fatalf("PostRecordingsDeletionprotection failed: %v", err)
		}
	})
	t.Run("PostRecordingsScreensessionsAcknowledge", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/recordings/screensessions/acknowledge"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := recording.PostRecordingsScreensessionsAcknowledge(ctx, c, &recording.AcknowledgeScreenRecordingRequest{})
		if err != nil {
			t.Fatalf("PostRecordingsScreensessionsAcknowledge failed: %v", err)
		}
	})
	t.Run("PostRecordingsScreensessionsMetadata", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/recordings/screensessions/metadata"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := recording.PostRecordingsScreensessionsMetadata(ctx, c, &recording.ScreenRecordingMetaDataRequest{})
		if err != nil {
			t.Fatalf("PostRecordingsScreensessionsMetadata failed: %v", err)
		}
	})
	t.Run("PutConversationRecording", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/test-id/recordings/test-id"
		wantQuery = map[string]string{"clearExport": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PutConversationRecording(ctx, c, "test-id", "test-id", &recording.Recording{}, &recording.PutConversationRecordingOptions{ClearExport: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PutConversationRecording failed: %v", err)
		}
	})
	t.Run("PutConversationRecordingAnnotation", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/test-id/recordings/test-id/annotations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PutConversationRecordingAnnotation(ctx, c, "test-id", "test-id", "test-id", &recording.Annotation{})
		if err != nil {
			t.Fatalf("PutConversationRecordingAnnotation failed: %v", err)
		}
	})
	t.Run("PutOrphanrecording", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/orphanrecordings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PutOrphanrecording(ctx, c, "test-id", &recording.OrphanUpdateRequest{})
		if err != nil {
			t.Fatalf("PutOrphanrecording failed: %v", err)
		}
	})
	t.Run("PutRecordingCrossplatformMediaretentionpolicy", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/recording/crossplatform/mediaretentionpolicies/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PutRecordingCrossplatformMediaretentionpolicy(ctx, c, "test-id", &recording.CrossPlatformPolicy{})
		if err != nil {
			t.Fatalf("PutRecordingCrossplatformMediaretentionpolicy failed: %v", err)
		}
	})
	t.Run("PutRecordingJob", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/recording/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PutRecordingJob(ctx, c, "test-id", &recording.ExecuteRecordingJobsQuery{})
		if err != nil {
			t.Fatalf("PutRecordingJob failed: %v", err)
		}
	})
	t.Run("PutRecordingKeyconfiguration", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/recording/keyconfigurations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PutRecordingKeyconfiguration(ctx, c, "test-id", &recording.RecordingEncryptionConfiguration{})
		if err != nil {
			t.Fatalf("PutRecordingKeyconfiguration failed: %v", err)
		}
	})
	t.Run("PutRecordingMediaretentionpolicy", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/recording/mediaretentionpolicies/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PutRecordingMediaretentionpolicy(ctx, c, "test-id", &recording.Policy{})
		if err != nil {
			t.Fatalf("PutRecordingMediaretentionpolicy failed: %v", err)
		}
	})
	t.Run("PutRecordingRecordingkeysRotationschedule", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/recording/recordingkeys/rotationschedule"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PutRecordingRecordingkeysRotationschedule(ctx, c, &recording.KeyRotationSchedule{})
		if err != nil {
			t.Fatalf("PutRecordingRecordingkeysRotationschedule failed: %v", err)
		}
	})
	t.Run("PutRecordingSettings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/recording/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PutRecordingSettings(ctx, c, &recording.RecordingSettings{})
		if err != nil {
			t.Fatalf("PutRecordingSettings failed: %v", err)
		}
	})
	t.Run("PutRecordingSnippetsSettings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/recording/snippets/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PutRecordingSnippetsSettings(ctx, c, &recording.SnippetRecordingSettings{})
		if err != nil {
			t.Fatalf("PutRecordingSnippetsSettings failed: %v", err)
		}
	})
	t.Run("PutRecordingsDeletionprotection", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/recordings/deletionprotection"
		wantQuery = map[string]string{"protect": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := recording.PutRecordingsDeletionprotection(ctx, c, &recording.ConversationDeletionProtectionQuery{}, &recording.PutRecordingsDeletionprotectionOptions{Protect: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PutRecordingsDeletionprotection failed: %v", err)
		}
	})
}
