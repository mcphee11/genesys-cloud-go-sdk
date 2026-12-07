package aistudio_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/aistudio"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

func TestAistudioEndpoints(t *testing.T) {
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

	t.Run("DeleteAgenticVirtualagentJobs", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/agentic/virtualagents/test-id/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.DeleteAgenticVirtualagentJobs(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteAgenticVirtualagentJobs failed: %v", err)
		}
	})
	t.Run("DeleteConversationsSummariesSetting", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/conversations/summaries/settings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := aistudio.DeleteConversationsSummariesSetting(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteConversationsSummariesSetting failed: %v", err)
		}
	})
	t.Run("DeleteGuideJobs", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/guides/test-id/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.DeleteGuideJobs(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteGuideJobs failed: %v", err)
		}
	})
	t.Run("GetAgenticVirtualagent", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/agentic/virtualagents/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.GetAgenticVirtualagent(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetAgenticVirtualagent failed: %v", err)
		}
	})
	t.Run("GetAgenticVirtualagentJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/agentic/virtualagents/test-id/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.GetAgenticVirtualagentJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetAgenticVirtualagentJob failed: %v", err)
		}
	})
	t.Run("GetAgenticVirtualagentVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/agentic/virtualagents/test-id/versions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.GetAgenticVirtualagentVersion(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetAgenticVirtualagentVersion failed: %v", err)
		}
	})
	t.Run("GetAgenticVirtualagentVersionJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/agentic/virtualagents/test-id/versions/test-id/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.GetAgenticVirtualagentVersionJob(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetAgenticVirtualagentVersionJob failed: %v", err)
		}
	})
	t.Run("GetAgenticVirtualagents", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/agentic/virtualagents"
		wantQuery = map[string]string{"name": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.GetAgenticVirtualagents(ctx, c, &aistudio.GetAgenticVirtualagentsOptions{Name: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetAgenticVirtualagents failed: %v", err)
		}
	})
	t.Run("GetConversationsSummariesSetting", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/summaries/settings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.GetConversationsSummariesSetting(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsSummariesSetting failed: %v", err)
		}
	})
	t.Run("GetConversationsSummariesSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/summaries/settings"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.GetConversationsSummariesSettings(ctx, c, &aistudio.GetConversationsSummariesSettingsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetConversationsSummariesSettings failed: %v", err)
		}
	})
	t.Run("GetGuide", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/guides/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.GetGuide(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetGuide failed: %v", err)
		}
	})
	t.Run("GetGuideJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/guides/test-id/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.GetGuideJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetGuideJob failed: %v", err)
		}
	})
	t.Run("GetGuideVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/guides/test-id/versions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.GetGuideVersion(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetGuideVersion failed: %v", err)
		}
	})
	t.Run("GetGuideVersionJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/guides/test-id/versions/test-id/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.GetGuideVersionJob(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetGuideVersionJob failed: %v", err)
		}
	})
	t.Run("GetGuides", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/guides"
		wantQuery = map[string]string{"name": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.GetGuides(ctx, c, &aistudio.GetGuidesOptions{Name: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetGuides failed: %v", err)
		}
	})
	t.Run("GetGuidesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/guides/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.GetGuidesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetGuidesJob failed: %v", err)
		}
	})
	t.Run("GetGuidesTranscriptsDiscoverySnapshotId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/guides/transcripts/discovery/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.GetGuidesTranscriptsDiscoverySnapshotId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetGuidesTranscriptsDiscoverySnapshotId failed: %v", err)
		}
	})
	t.Run("GetGuidesTranscriptsSnapshotGenerate", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/guides/transcripts/snapshots/test-id/generate"
		wantQuery = map[string]string{"rfcName": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.GetGuidesTranscriptsSnapshotGenerate(ctx, c, "test-id", "test")
		if err != nil {
			t.Fatalf("GetGuidesTranscriptsSnapshotGenerate failed: %v", err)
		}
	})
	t.Run("PatchAgenticVirtualagent", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/agentic/virtualagents/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.PatchAgenticVirtualagent(ctx, c, "test-id", &aistudio.UpdateAgenticVirtualAgent{})
		if err != nil {
			t.Fatalf("PatchAgenticVirtualagent failed: %v", err)
		}
	})
	t.Run("PatchAgenticVirtualagentVersion", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/agentic/virtualagents/test-id/versions/test-id"
		wantQuery = map[string]string{"validateOnly": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.PatchAgenticVirtualagentVersion(ctx, c, "test-id", "test-id", &aistudio.UpdateAgenticVirtualAgentVersion{}, &aistudio.PatchAgenticVirtualagentVersionOptions{ValidateOnly: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PatchAgenticVirtualagentVersion failed: %v", err)
		}
	})
	t.Run("PatchGuide", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/guides/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.PatchGuide(ctx, c, "test-id", &aistudio.UpdateGuide{})
		if err != nil {
			t.Fatalf("PatchGuide failed: %v", err)
		}
	})
	t.Run("PatchGuideVersion", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/guides/test-id/versions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.PatchGuideVersion(ctx, c, "test-id", "test-id", &aistudio.UpdateGuideVersion{})
		if err != nil {
			t.Fatalf("PatchGuideVersion failed: %v", err)
		}
	})
	t.Run("PostAgenticVirtualagentVersionJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/agentic/virtualagents/test-id/versions/test-id/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.PostAgenticVirtualagentVersionJobs(ctx, c, "test-id", "test-id", &aistudio.AgenticVirtualAgentVersionPublishJobRequest{})
		if err != nil {
			t.Fatalf("PostAgenticVirtualagentVersionJobs failed: %v", err)
		}
	})
	t.Run("PostAgenticVirtualagentVersions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/agentic/virtualagents/test-id/versions"
		wantQuery = map[string]string{"validateOnly": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.PostAgenticVirtualagentVersions(ctx, c, "test-id", &aistudio.CreateAgenticVirtualAgentVersion{}, &aistudio.PostAgenticVirtualagentVersionsOptions{ValidateOnly: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostAgenticVirtualagentVersions failed: %v", err)
		}
	})
	t.Run("PostAgenticVirtualagents", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/agentic/virtualagents"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.PostAgenticVirtualagents(ctx, c, &aistudio.CreateAgenticVirtualAgent{})
		if err != nil {
			t.Fatalf("PostAgenticVirtualagents failed: %v", err)
		}
	})
	t.Run("PostConversationsSummariesPreview", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/summaries/preview"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := aistudio.PostConversationsSummariesPreview(ctx, c, &aistudio.SummarySettingWithTranscript{})
		if err != nil {
			t.Fatalf("PostConversationsSummariesPreview failed: %v", err)
		}
	})
	t.Run("PostConversationsSummariesSettings", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/summaries/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.PostConversationsSummariesSettings(ctx, c, &aistudio.SummarySetting{})
		if err != nil {
			t.Fatalf("PostConversationsSummariesSettings failed: %v", err)
		}
	})
	t.Run("PostGuideSessionTurns", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/guides/test-id/sessions/test-id/turns"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.PostGuideSessionTurns(ctx, c, "test-id", "test-id", &aistudio.GuideSessionTurnRequest{})
		if err != nil {
			t.Fatalf("PostGuideSessionTurns failed: %v", err)
		}
	})
	t.Run("PostGuideVersionJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/guides/test-id/versions/test-id/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.PostGuideVersionJobs(ctx, c, "test-id", "test-id", &aistudio.GuideVersionPublishJobRequest{})
		if err != nil {
			t.Fatalf("PostGuideVersionJobs failed: %v", err)
		}
	})
	t.Run("PostGuideVersions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/guides/test-id/versions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.PostGuideVersions(ctx, c, "test-id", &aistudio.CreateGuideVersion{})
		if err != nil {
			t.Fatalf("PostGuideVersions failed: %v", err)
		}
	})
	t.Run("PostGuides", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/guides"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.PostGuides(ctx, c, &aistudio.CreateGuide{})
		if err != nil {
			t.Fatalf("PostGuides failed: %v", err)
		}
	})
	t.Run("PostGuidesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/guides/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.PostGuidesJobs(ctx, c, &aistudio.GenerateGuideContentRequest{})
		if err != nil {
			t.Fatalf("PostGuidesJobs failed: %v", err)
		}
	})
	t.Run("PostGuidesTranscriptsDiscovery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/guides/transcripts/discovery"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.PostGuidesTranscriptsDiscovery(ctx, c, &aistudio.DiscoveryRequest{})
		if err != nil {
			t.Fatalf("PostGuidesTranscriptsDiscovery failed: %v", err)
		}
	})
	t.Run("PostGuidesTranscriptsSnapshotGenerate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/guides/transcripts/snapshots/test-id/generate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.PostGuidesTranscriptsSnapshotGenerate(ctx, c, "test-id", &aistudio.GenerateEntryRequest{})
		if err != nil {
			t.Fatalf("PostGuidesTranscriptsSnapshotGenerate failed: %v", err)
		}
	})
	t.Run("PostGuidesUploads", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/guides/uploads"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.PostGuidesUploads(ctx, c, &aistudio.UploadUrlRequest{})
		if err != nil {
			t.Fatalf("PostGuidesUploads failed: %v", err)
		}
	})
	t.Run("PutConversationsSummariesSetting", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/summaries/settings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := aistudio.PutConversationsSummariesSetting(ctx, c, "test-id", &aistudio.SummarySetting{})
		if err != nil {
			t.Fatalf("PutConversationsSummariesSetting failed: %v", err)
		}
	})
}
