package languageunderstanding_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/languageunderstanding"
)

func TestLanguageunderstandingEndpoints(t *testing.T) {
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

	t.Run("DeleteLanguageunderstandingDomain", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/languageunderstanding/domains/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := languageunderstanding.DeleteLanguageunderstandingDomain(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteLanguageunderstandingDomain failed: %v", err)
		}
	})
	t.Run("DeleteLanguageunderstandingDomainFeedbackFeedbackId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/languageunderstanding/domains/test-id/feedback/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := languageunderstanding.DeleteLanguageunderstandingDomainFeedbackFeedbackId(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteLanguageunderstandingDomainFeedbackFeedbackId failed: %v", err)
		}
	})
	t.Run("DeleteLanguageunderstandingDomainVersion", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/languageunderstanding/domains/test-id/versions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := languageunderstanding.DeleteLanguageunderstandingDomainVersion(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteLanguageunderstandingDomainVersion failed: %v", err)
		}
	})
	t.Run("DeleteLanguageunderstandingMiner", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/languageunderstanding/miners/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := languageunderstanding.DeleteLanguageunderstandingMiner(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteLanguageunderstandingMiner failed: %v", err)
		}
	})
	t.Run("DeleteLanguageunderstandingMinerDraft", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/languageunderstanding/miners/test-id/drafts/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := languageunderstanding.DeleteLanguageunderstandingMinerDraft(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteLanguageunderstandingMinerDraft failed: %v", err)
		}
	})
	t.Run("GetLanguageunderstandingDomain", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languageunderstanding/domains/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.GetLanguageunderstandingDomain(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetLanguageunderstandingDomain failed: %v", err)
		}
	})
	t.Run("GetLanguageunderstandingDomainFeedback", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languageunderstanding/domains/test-id/feedback"
		wantQuery = map[string]string{"intentName": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.GetLanguageunderstandingDomainFeedback(ctx, c, "test-id", &languageunderstanding.GetLanguageunderstandingDomainFeedbackOptions{IntentName: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetLanguageunderstandingDomainFeedback failed: %v", err)
		}
	})
	t.Run("GetLanguageunderstandingDomainFeedbackFeedbackId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languageunderstanding/domains/test-id/feedback/test-id"
		wantQuery = map[string]string{"fields": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.GetLanguageunderstandingDomainFeedbackFeedbackId(ctx, c, "test-id", "test-id", &languageunderstanding.GetLanguageunderstandingDomainFeedbackFeedbackIdOptions{Fields: []string{"val"}})
		if err != nil {
			t.Fatalf("GetLanguageunderstandingDomainFeedbackFeedbackId failed: %v", err)
		}
	})
	t.Run("GetLanguageunderstandingDomainVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languageunderstanding/domains/test-id/versions/test-id"
		wantQuery = map[string]string{"includeUtterances": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.GetLanguageunderstandingDomainVersion(ctx, c, "test-id", "test-id", &languageunderstanding.GetLanguageunderstandingDomainVersionOptions{IncludeUtterances: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetLanguageunderstandingDomainVersion failed: %v", err)
		}
	})
	t.Run("GetLanguageunderstandingDomainVersionReport", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languageunderstanding/domains/test-id/versions/test-id/report"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.GetLanguageunderstandingDomainVersionReport(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetLanguageunderstandingDomainVersionReport failed: %v", err)
		}
	})
	t.Run("GetLanguageunderstandingDomainVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languageunderstanding/domains/test-id/versions"
		wantQuery = map[string]string{"includeUtterances": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.GetLanguageunderstandingDomainVersions(ctx, c, "test-id", &languageunderstanding.GetLanguageunderstandingDomainVersionsOptions{IncludeUtterances: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetLanguageunderstandingDomainVersions failed: %v", err)
		}
	})
	t.Run("GetLanguageunderstandingDomains", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languageunderstanding/domains"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.GetLanguageunderstandingDomains(ctx, c, &languageunderstanding.GetLanguageunderstandingDomainsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetLanguageunderstandingDomains failed: %v", err)
		}
	})
	t.Run("GetLanguageunderstandingIgnorephrase", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languageunderstanding/ignorephrases/test-id"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.GetLanguageunderstandingIgnorephrase(ctx, c, "test-id", &languageunderstanding.GetLanguageunderstandingIgnorephraseOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetLanguageunderstandingIgnorephrase failed: %v", err)
		}
	})
	t.Run("GetLanguageunderstandingIgnoretopic", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languageunderstanding/ignoretopics/test-id"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.GetLanguageunderstandingIgnoretopic(ctx, c, "test-id", &languageunderstanding.GetLanguageunderstandingIgnoretopicOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetLanguageunderstandingIgnoretopic failed: %v", err)
		}
	})
	t.Run("GetLanguageunderstandingMiner", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languageunderstanding/miners/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.GetLanguageunderstandingMiner(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetLanguageunderstandingMiner failed: %v", err)
		}
	})
	t.Run("GetLanguageunderstandingMinerDraft", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languageunderstanding/miners/test-id/drafts/test-id"
		wantQuery = map[string]string{"draftIntentId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.GetLanguageunderstandingMinerDraft(ctx, c, "test-id", "test-id", &languageunderstanding.GetLanguageunderstandingMinerDraftOptions{DraftIntentId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetLanguageunderstandingMinerDraft failed: %v", err)
		}
	})
	t.Run("GetLanguageunderstandingMinerDrafts", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languageunderstanding/miners/test-id/drafts"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.GetLanguageunderstandingMinerDrafts(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetLanguageunderstandingMinerDrafts failed: %v", err)
		}
	})
	t.Run("GetLanguageunderstandingMinerIntent", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languageunderstanding/miners/test-id/intents/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.GetLanguageunderstandingMinerIntent(ctx, c, "test-id", "test-id", &languageunderstanding.GetLanguageunderstandingMinerIntentOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetLanguageunderstandingMinerIntent failed: %v", err)
		}
	})
	t.Run("GetLanguageunderstandingMinerIntents", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languageunderstanding/miners/test-id/intents"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.GetLanguageunderstandingMinerIntents(ctx, c, "test-id", &languageunderstanding.GetLanguageunderstandingMinerIntentsOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetLanguageunderstandingMinerIntents failed: %v", err)
		}
	})
	t.Run("GetLanguageunderstandingMinerTopic", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languageunderstanding/miners/test-id/topics/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.GetLanguageunderstandingMinerTopic(ctx, c, "test-id", "test-id", &languageunderstanding.GetLanguageunderstandingMinerTopicOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetLanguageunderstandingMinerTopic failed: %v", err)
		}
	})
	t.Run("GetLanguageunderstandingMinerTopicPhrase", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languageunderstanding/miners/test-id/topics/test-id/phrases/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.GetLanguageunderstandingMinerTopicPhrase(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetLanguageunderstandingMinerTopicPhrase failed: %v", err)
		}
	})
	t.Run("GetLanguageunderstandingMinerTopics", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languageunderstanding/miners/test-id/topics"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.GetLanguageunderstandingMinerTopics(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetLanguageunderstandingMinerTopics failed: %v", err)
		}
	})
	t.Run("GetLanguageunderstandingMiners", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languageunderstanding/miners"
		wantQuery = map[string]string{"minerType": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.GetLanguageunderstandingMiners(ctx, c, &languageunderstanding.GetLanguageunderstandingMinersOptions{MinerType: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetLanguageunderstandingMiners failed: %v", err)
		}
	})
	t.Run("GetLanguageunderstandingSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/languageunderstanding/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.GetLanguageunderstandingSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetLanguageunderstandingSettings failed: %v", err)
		}
	})
	t.Run("PatchLanguageunderstandingDomain", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/languageunderstanding/domains/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.PatchLanguageunderstandingDomain(ctx, c, "test-id", &languageunderstanding.NluDomain{})
		if err != nil {
			t.Fatalf("PatchLanguageunderstandingDomain failed: %v", err)
		}
	})
	t.Run("PatchLanguageunderstandingMinerDraft", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/languageunderstanding/miners/test-id/drafts/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.PatchLanguageunderstandingMinerDraft(ctx, c, "test-id", "test-id", &languageunderstanding.DraftRequest{})
		if err != nil {
			t.Fatalf("PatchLanguageunderstandingMinerDraft failed: %v", err)
		}
	})
	t.Run("PostLanguageunderstandingDomainFeedback", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/languageunderstanding/domains/test-id/feedback"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.PostLanguageunderstandingDomainFeedback(ctx, c, "test-id", &languageunderstanding.NluFeedbackRequest{})
		if err != nil {
			t.Fatalf("PostLanguageunderstandingDomainFeedback failed: %v", err)
		}
	})
	t.Run("PostLanguageunderstandingDomainVersionDetect", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/languageunderstanding/domains/test-id/versions/test-id/detect"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.PostLanguageunderstandingDomainVersionDetect(ctx, c, "test-id", "test-id", &languageunderstanding.NluDetectionRequest{})
		if err != nil {
			t.Fatalf("PostLanguageunderstandingDomainVersionDetect failed: %v", err)
		}
	})
	t.Run("PostLanguageunderstandingDomainVersionPublish", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/languageunderstanding/domains/test-id/versions/test-id/publish"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.PostLanguageunderstandingDomainVersionPublish(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("PostLanguageunderstandingDomainVersionPublish failed: %v", err)
		}
	})
	t.Run("PostLanguageunderstandingDomainVersionTrain", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/languageunderstanding/domains/test-id/versions/test-id/train"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.PostLanguageunderstandingDomainVersionTrain(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("PostLanguageunderstandingDomainVersionTrain failed: %v", err)
		}
	})
	t.Run("PostLanguageunderstandingDomainVersions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/languageunderstanding/domains/test-id/versions"
		wantQuery = map[string]string{"includeUtterances": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.PostLanguageunderstandingDomainVersions(ctx, c, "test-id", &languageunderstanding.NluDomainVersion{}, &languageunderstanding.PostLanguageunderstandingDomainVersionsOptions{IncludeUtterances: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostLanguageunderstandingDomainVersions failed: %v", err)
		}
	})
	t.Run("PostLanguageunderstandingDomains", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/languageunderstanding/domains"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.PostLanguageunderstandingDomains(ctx, c, &languageunderstanding.NluDomain{})
		if err != nil {
			t.Fatalf("PostLanguageunderstandingDomains failed: %v", err)
		}
	})
	t.Run("PostLanguageunderstandingIgnorephrase", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/languageunderstanding/ignorephrases/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.PostLanguageunderstandingIgnorephrase(ctx, c, "test-id", &languageunderstanding.IgnorePhrasesRequest{})
		if err != nil {
			t.Fatalf("PostLanguageunderstandingIgnorephrase failed: %v", err)
		}
	})
	t.Run("PostLanguageunderstandingIgnorephraseRemove", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/languageunderstanding/ignorephrases/test-id/remove"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := languageunderstanding.PostLanguageunderstandingIgnorephraseRemove(ctx, c, "test-id", &languageunderstanding.RemoveEntitiesRequest{})
		if err != nil {
			t.Fatalf("PostLanguageunderstandingIgnorephraseRemove failed: %v", err)
		}
	})
	t.Run("PostLanguageunderstandingIgnoretopic", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/languageunderstanding/ignoretopics/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.PostLanguageunderstandingIgnoretopic(ctx, c, "test-id", &languageunderstanding.IgnoreTopicsRequest{})
		if err != nil {
			t.Fatalf("PostLanguageunderstandingIgnoretopic failed: %v", err)
		}
	})
	t.Run("PostLanguageunderstandingIgnoretopicRemove", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/languageunderstanding/ignoretopics/test-id/remove"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := languageunderstanding.PostLanguageunderstandingIgnoretopicRemove(ctx, c, "test-id", &languageunderstanding.RemoveEntitiesRequest{})
		if err != nil {
			t.Fatalf("PostLanguageunderstandingIgnoretopicRemove failed: %v", err)
		}
	})
	t.Run("PostLanguageunderstandingMinerDrafts", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/languageunderstanding/miners/test-id/drafts"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.PostLanguageunderstandingMinerDrafts(ctx, c, "test-id", &languageunderstanding.Draft{})
		if err != nil {
			t.Fatalf("PostLanguageunderstandingMinerDrafts failed: %v", err)
		}
	})
	t.Run("PostLanguageunderstandingMinerExecute", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/languageunderstanding/miners/test-id/execute"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.PostLanguageunderstandingMinerExecute(ctx, c, "test-id", &languageunderstanding.MinerExecuteRequest{})
		if err != nil {
			t.Fatalf("PostLanguageunderstandingMinerExecute failed: %v", err)
		}
	})
	t.Run("PostLanguageunderstandingMiners", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/languageunderstanding/miners"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.PostLanguageunderstandingMiners(ctx, c, &languageunderstanding.Miner{})
		if err != nil {
			t.Fatalf("PostLanguageunderstandingMiners failed: %v", err)
		}
	})
	t.Run("PutLanguageunderstandingDomainVersion", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/languageunderstanding/domains/test-id/versions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := languageunderstanding.PutLanguageunderstandingDomainVersion(ctx, c, "test-id", "test-id", &languageunderstanding.NluDomainVersion{})
		if err != nil {
			t.Fatalf("PutLanguageunderstandingDomainVersion failed: %v", err)
		}
	})
}
