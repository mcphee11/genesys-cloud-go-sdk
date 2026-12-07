package speechtextanalytics_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/speechtextanalytics"
)

func TestSpeechtextanalyticsEndpoints(t *testing.T) {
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

	t.Run("DeleteSpeechandtextanalyticsCategory", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/speechandtextanalytics/categories/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := speechtextanalytics.DeleteSpeechandtextanalyticsCategory(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteSpeechandtextanalyticsCategory failed: %v", err)
		}
	})
	t.Run("DeleteSpeechandtextanalyticsDictionaryfeedbackDictionaryFeedbackId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/speechandtextanalytics/dictionaryfeedback/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := speechtextanalytics.DeleteSpeechandtextanalyticsDictionaryfeedbackDictionaryFeedbackId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteSpeechandtextanalyticsDictionaryfeedbackDictionaryFeedbackId failed: %v", err)
		}
	})
	t.Run("DeleteSpeechandtextanalyticsProgram", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/speechandtextanalytics/programs/test-id"
		wantQuery = map[string]string{"forceDelete": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.DeleteSpeechandtextanalyticsProgram(ctx, c, "test-id", &speechtextanalytics.DeleteSpeechandtextanalyticsProgramOptions{ForceDelete: client.Ptr(true)})
		if err != nil {
			t.Fatalf("DeleteSpeechandtextanalyticsProgram failed: %v", err)
		}
	})
	t.Run("DeleteSpeechandtextanalyticsSentimentfeedback", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/speechandtextanalytics/sentimentfeedback"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := speechtextanalytics.DeleteSpeechandtextanalyticsSentimentfeedback(ctx, c)
		if err != nil {
			t.Fatalf("DeleteSpeechandtextanalyticsSentimentfeedback failed: %v", err)
		}
	})
	t.Run("DeleteSpeechandtextanalyticsSentimentfeedbackSentimentFeedbackId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/speechandtextanalytics/sentimentfeedback/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := speechtextanalytics.DeleteSpeechandtextanalyticsSentimentfeedbackSentimentFeedbackId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteSpeechandtextanalyticsSentimentfeedbackSentimentFeedbackId failed: %v", err)
		}
	})
	t.Run("DeleteSpeechandtextanalyticsTopic", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/speechandtextanalytics/topics/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := speechtextanalytics.DeleteSpeechandtextanalyticsTopic(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteSpeechandtextanalyticsTopic failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsCategories", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/categories"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsCategories(ctx, c, &speechtextanalytics.GetSpeechandtextanalyticsCategoriesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsCategories failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsCategory", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/categories/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsCategory(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsCategory failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsConversation", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/conversations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsConversation(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsConversation failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsConversationCategories", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/conversations/test-id/categories"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsConversationCategories(ctx, c, "test-id", &speechtextanalytics.GetSpeechandtextanalyticsConversationCategoriesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsConversationCategories failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsConversationCommunicationTranscriptoutline", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/conversations/test-id/communications/test-id/transcriptoutline"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsConversationCommunicationTranscriptoutline(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsConversationCommunicationTranscriptoutline failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsConversationCommunicationTranscripturl", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/conversations/test-id/communications/test-id/transcripturl"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsConversationCommunicationTranscripturl(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsConversationCommunicationTranscripturl failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsConversationCommunicationTranscripturls", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/conversations/test-id/communications/test-id/transcripturls"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsConversationCommunicationTranscripturls(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsConversationCommunicationTranscripturls failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsConversationSentiments", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/conversations/test-id/sentiments"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsConversationSentiments(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsConversationSentiments failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsConversationSummaries", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/conversations/test-id/summaries"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsConversationSummaries(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsConversationSummaries failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsDictionaryfeedback", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/dictionaryfeedback"
		wantQuery = map[string]string{"dialect": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsDictionaryfeedback(ctx, c, &speechtextanalytics.GetSpeechandtextanalyticsDictionaryfeedbackOptions{Dialect: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsDictionaryfeedback failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsDictionaryfeedbackDictionaryFeedbackId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/dictionaryfeedback/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsDictionaryfeedbackDictionaryFeedbackId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsDictionaryfeedbackDictionaryFeedbackId failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsProgram", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/programs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsProgram(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsProgram failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsProgramMappings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/programs/test-id/mappings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsProgramMappings(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsProgramMappings failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsProgramSettingsInsights", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/programs/test-id/settings/insights"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsProgramSettingsInsights(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsProgramSettingsInsights failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsProgramSettingsProcessing", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/programs/test-id/settings/processing"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsProgramSettingsProcessing(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsProgramSettingsProcessing failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsProgramTranscriptionengines", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/programs/test-id/transcriptionengines"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsProgramTranscriptionengines(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsProgramTranscriptionengines failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsPrograms", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/programs"
		wantQuery = map[string]string{"nextPage": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsPrograms(ctx, c, &speechtextanalytics.GetSpeechandtextanalyticsProgramsOptions{NextPage: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsPrograms failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsProgramsGeneralJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/programs/general/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsProgramsGeneralJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsProgramsGeneralJob failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsProgramsMappings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/programs/mappings"
		wantQuery = map[string]string{"nextPage": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsProgramsMappings(ctx, c, &speechtextanalytics.GetSpeechandtextanalyticsProgramsMappingsOptions{NextPage: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsProgramsMappings failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsProgramsPublishjob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/programs/publishjobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsProgramsPublishjob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsProgramsPublishjob failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsProgramsSettingsInsights", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/programs/settings/insights"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsProgramsSettingsInsights(ctx, c, &speechtextanalytics.GetSpeechandtextanalyticsProgramsSettingsInsightsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsProgramsSettingsInsights failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsProgramsSettingsProcessing", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/programs/settings/processing"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsProgramsSettingsProcessing(ctx, c, &speechtextanalytics.GetSpeechandtextanalyticsProgramsSettingsProcessingOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsProgramsSettingsProcessing failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsProgramsTopiclinksJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/programs/topiclinks/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsProgramsTopiclinksJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsProgramsTopiclinksJob failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsProgramsTranscriptionenginesDialects", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/programs/transcriptionengines/dialects"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsProgramsTranscriptionenginesDialects(ctx, c)
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsProgramsTranscriptionenginesDialects failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsProgramsUnpublished", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/programs/unpublished"
		wantQuery = map[string]string{"nextPage": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsProgramsUnpublished(ctx, c, &speechtextanalytics.GetSpeechandtextanalyticsProgramsUnpublishedOptions{NextPage: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsProgramsUnpublished failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsSentimentDialects", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/sentiment/dialects"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsSentimentDialects(ctx, c)
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsSentimentDialects failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsSentimentfeedback", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/sentimentfeedback"
		wantQuery = map[string]string{"dialect": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsSentimentfeedback(ctx, c, &speechtextanalytics.GetSpeechandtextanalyticsSentimentfeedbackOptions{Dialect: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsSentimentfeedback failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsSettings failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsTopic", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/topics/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsTopic(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsTopic failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsTopics", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/topics"
		wantQuery = map[string]string{"nextPage": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsTopics(ctx, c, &speechtextanalytics.GetSpeechandtextanalyticsTopicsOptions{NextPage: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsTopics failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsTopicsDialects", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/topics/dialects"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsTopicsDialects(ctx, c)
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsTopicsDialects failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsTopicsGeneral", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/topics/general"
		wantQuery = map[string]string{"dialect": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsTopicsGeneral(ctx, c, &speechtextanalytics.GetSpeechandtextanalyticsTopicsGeneralOptions{Dialect: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsTopicsGeneral failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsTopicsGeneralStatus", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/topics/general/status"
		wantQuery = map[string]string{"dialect": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsTopicsGeneralStatus(ctx, c, &speechtextanalytics.GetSpeechandtextanalyticsTopicsGeneralStatusOptions{Dialect: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsTopicsGeneralStatus failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsTopicsGeneratedphrasesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/topics/generatedphrases/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsTopicsGeneratedphrasesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsTopicsGeneratedphrasesJob failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsTopicsPublishjob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/topics/publishjobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsTopicsPublishjob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsTopicsPublishjob failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsTopicsTestphraseJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/topics/testphrase/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsTopicsTestphraseJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsTopicsTestphraseJob failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsTranslationsLanguageConversation", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/translations/languages/test-id/conversations/test-id"
		wantQuery = map[string]string{"communicationId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsTranslationsLanguageConversation(ctx, c, "test-id", "test-id", &speechtextanalytics.GetSpeechandtextanalyticsTranslationsLanguageConversationOptions{CommunicationId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsTranslationsLanguageConversation failed: %v", err)
		}
	})
	t.Run("GetSpeechandtextanalyticsTranslationsLanguages", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/speechandtextanalytics/translations/languages"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.GetSpeechandtextanalyticsTranslationsLanguages(ctx, c)
		if err != nil {
			t.Fatalf("GetSpeechandtextanalyticsTranslationsLanguages failed: %v", err)
		}
	})
	t.Run("PatchSpeechandtextanalyticsProgramSettingsProcessing", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/speechandtextanalytics/programs/test-id/settings/processing"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.PatchSpeechandtextanalyticsProgramSettingsProcessing(ctx, c, "test-id", &speechtextanalytics.ProcessingSettingsRequest{})
		if err != nil {
			t.Fatalf("PatchSpeechandtextanalyticsProgramSettingsProcessing failed: %v", err)
		}
	})
	t.Run("PatchSpeechandtextanalyticsSettings", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/speechandtextanalytics/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.PatchSpeechandtextanalyticsSettings(ctx, c, &speechtextanalytics.SpeechTextAnalyticsSettingsRequest{})
		if err != nil {
			t.Fatalf("PatchSpeechandtextanalyticsSettings failed: %v", err)
		}
	})
	t.Run("PostSpeechandtextanalyticsCategories", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/speechandtextanalytics/categories"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.PostSpeechandtextanalyticsCategories(ctx, c, &speechtextanalytics.CategoryRequest{})
		if err != nil {
			t.Fatalf("PostSpeechandtextanalyticsCategories failed: %v", err)
		}
	})
	t.Run("PostSpeechandtextanalyticsDictionaryfeedback", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/speechandtextanalytics/dictionaryfeedback"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.PostSpeechandtextanalyticsDictionaryfeedback(ctx, c, &speechtextanalytics.DictionaryFeedback{})
		if err != nil {
			t.Fatalf("PostSpeechandtextanalyticsDictionaryfeedback failed: %v", err)
		}
	})
	t.Run("PostSpeechandtextanalyticsPrograms", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/speechandtextanalytics/programs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.PostSpeechandtextanalyticsPrograms(ctx, c, &speechtextanalytics.ProgramRequest{})
		if err != nil {
			t.Fatalf("PostSpeechandtextanalyticsPrograms failed: %v", err)
		}
	})
	t.Run("PostSpeechandtextanalyticsProgramsGeneralJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/speechandtextanalytics/programs/general/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.PostSpeechandtextanalyticsProgramsGeneralJobs(ctx, c, &speechtextanalytics.GeneralProgramJobRequest{})
		if err != nil {
			t.Fatalf("PostSpeechandtextanalyticsProgramsGeneralJobs failed: %v", err)
		}
	})
	t.Run("PostSpeechandtextanalyticsProgramsPublishjobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/speechandtextanalytics/programs/publishjobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.PostSpeechandtextanalyticsProgramsPublishjobs(ctx, c, &speechtextanalytics.ProgramJobRequest{})
		if err != nil {
			t.Fatalf("PostSpeechandtextanalyticsProgramsPublishjobs failed: %v", err)
		}
	})
	t.Run("PostSpeechandtextanalyticsSentimentfeedback", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/speechandtextanalytics/sentimentfeedback"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.PostSpeechandtextanalyticsSentimentfeedback(ctx, c, &speechtextanalytics.SentimentFeedback{})
		if err != nil {
			t.Fatalf("PostSpeechandtextanalyticsSentimentfeedback failed: %v", err)
		}
	})
	t.Run("PostSpeechandtextanalyticsTopics", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/speechandtextanalytics/topics"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.PostSpeechandtextanalyticsTopics(ctx, c, &speechtextanalytics.TopicRequest{})
		if err != nil {
			t.Fatalf("PostSpeechandtextanalyticsTopics failed: %v", err)
		}
	})
	t.Run("PostSpeechandtextanalyticsTopicsGeneratedphrasesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/speechandtextanalytics/topics/generatedphrases/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.PostSpeechandtextanalyticsTopicsGeneratedphrasesJobs(ctx, c, &speechtextanalytics.GenAIPhrasesJobRequest{})
		if err != nil {
			t.Fatalf("PostSpeechandtextanalyticsTopicsGeneratedphrasesJobs failed: %v", err)
		}
	})
	t.Run("PostSpeechandtextanalyticsTopicsPublishjobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/speechandtextanalytics/topics/publishjobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.PostSpeechandtextanalyticsTopicsPublishjobs(ctx, c, &speechtextanalytics.TopicJobRequest{})
		if err != nil {
			t.Fatalf("PostSpeechandtextanalyticsTopicsPublishjobs failed: %v", err)
		}
	})
	t.Run("PostSpeechandtextanalyticsTopicsTestphraseJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/speechandtextanalytics/topics/testphrase/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.PostSpeechandtextanalyticsTopicsTestphraseJobs(ctx, c, &speechtextanalytics.TestTopicPhraseJobRequest{})
		if err != nil {
			t.Fatalf("PostSpeechandtextanalyticsTopicsTestphraseJobs failed: %v", err)
		}
	})
	t.Run("PutSpeechandtextanalyticsCategory", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/speechandtextanalytics/categories/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.PutSpeechandtextanalyticsCategory(ctx, c, "test-id", &speechtextanalytics.CategoryRequest{})
		if err != nil {
			t.Fatalf("PutSpeechandtextanalyticsCategory failed: %v", err)
		}
	})
	t.Run("PutSpeechandtextanalyticsDictionaryfeedbackDictionaryFeedbackId", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/speechandtextanalytics/dictionaryfeedback/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.PutSpeechandtextanalyticsDictionaryfeedbackDictionaryFeedbackId(ctx, c, "test-id", &speechtextanalytics.DictionaryFeedback{})
		if err != nil {
			t.Fatalf("PutSpeechandtextanalyticsDictionaryfeedbackDictionaryFeedbackId failed: %v", err)
		}
	})
	t.Run("PutSpeechandtextanalyticsProgram", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/speechandtextanalytics/programs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.PutSpeechandtextanalyticsProgram(ctx, c, "test-id", &speechtextanalytics.ProgramRequest{})
		if err != nil {
			t.Fatalf("PutSpeechandtextanalyticsProgram failed: %v", err)
		}
	})
	t.Run("PutSpeechandtextanalyticsProgramMappings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/speechandtextanalytics/programs/test-id/mappings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.PutSpeechandtextanalyticsProgramMappings(ctx, c, "test-id", &speechtextanalytics.ProgramMappingsRequest{})
		if err != nil {
			t.Fatalf("PutSpeechandtextanalyticsProgramMappings failed: %v", err)
		}
	})
	t.Run("PutSpeechandtextanalyticsProgramSettingsInsights", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/speechandtextanalytics/programs/test-id/settings/insights"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.PutSpeechandtextanalyticsProgramSettingsInsights(ctx, c, "test-id", &speechtextanalytics.InsightsSettingsRequest{})
		if err != nil {
			t.Fatalf("PutSpeechandtextanalyticsProgramSettingsInsights failed: %v", err)
		}
	})
	t.Run("PutSpeechandtextanalyticsProgramTranscriptionengines", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/speechandtextanalytics/programs/test-id/transcriptionengines"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.PutSpeechandtextanalyticsProgramTranscriptionengines(ctx, c, "test-id", &speechtextanalytics.TranscriptionEnginesRequest{})
		if err != nil {
			t.Fatalf("PutSpeechandtextanalyticsProgramTranscriptionengines failed: %v", err)
		}
	})
	t.Run("PutSpeechandtextanalyticsSettings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/speechandtextanalytics/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.PutSpeechandtextanalyticsSettings(ctx, c, &speechtextanalytics.SpeechTextAnalyticsSettingsRequest{})
		if err != nil {
			t.Fatalf("PutSpeechandtextanalyticsSettings failed: %v", err)
		}
	})
	t.Run("PutSpeechandtextanalyticsTopic", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/speechandtextanalytics/topics/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := speechtextanalytics.PutSpeechandtextanalyticsTopic(ctx, c, "test-id", &speechtextanalytics.TopicRequest{})
		if err != nil {
			t.Fatalf("PutSpeechandtextanalyticsTopic failed: %v", err)
		}
	})
}
