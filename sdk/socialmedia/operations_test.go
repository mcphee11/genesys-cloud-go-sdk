package socialmedia_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/socialmedia"
)

func TestSocialmediaEndpoints(t *testing.T) {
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

	t.Run("DeleteSocialmediaEscalationrule", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/socialmedia/escalationrules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := socialmedia.DeleteSocialmediaEscalationrule(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteSocialmediaEscalationrule failed: %v", err)
		}
	})
	t.Run("DeleteSocialmediaTopic", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/socialmedia/topics/test-id"
		wantQuery = map[string]string{"hardDelete": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := socialmedia.DeleteSocialmediaTopic(ctx, c, "test-id", &socialmedia.DeleteSocialmediaTopicOptions{HardDelete: client.Ptr(true)})
		if err != nil {
			t.Fatalf("DeleteSocialmediaTopic failed: %v", err)
		}
	})
	t.Run("DeleteSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/facebook/test-id"
		wantQuery = map[string]string{"hardDelete": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := socialmedia.DeleteSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId(ctx, c, "test-id", "test-id", &socialmedia.DeleteSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdOptions{HardDelete: client.Ptr(true)})
		if err != nil {
			t.Fatalf("DeleteSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId failed: %v", err)
		}
	})
	t.Run("DeleteSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/instagram/test-id"
		wantQuery = map[string]string{"hardDelete": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := socialmedia.DeleteSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId(ctx, c, "test-id", "test-id", &socialmedia.DeleteSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdOptions{HardDelete: client.Ptr(true)})
		if err != nil {
			t.Fatalf("DeleteSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId failed: %v", err)
		}
	})
	t.Run("DeleteSocialmediaTopicDataingestionrulesOpenOpenId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/open/test-id"
		wantQuery = map[string]string{"hardDelete": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := socialmedia.DeleteSocialmediaTopicDataingestionrulesOpenOpenId(ctx, c, "test-id", "test-id", &socialmedia.DeleteSocialmediaTopicDataingestionrulesOpenOpenIdOptions{HardDelete: client.Ptr(true)})
		if err != nil {
			t.Fatalf("DeleteSocialmediaTopicDataingestionrulesOpenOpenId failed: %v", err)
		}
	})
	t.Run("DeleteSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/twitter/test-id"
		wantQuery = map[string]string{"hardDelete": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := socialmedia.DeleteSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId(ctx, c, "test-id", "test-id", &socialmedia.DeleteSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdOptions{HardDelete: client.Ptr(true)})
		if err != nil {
			t.Fatalf("DeleteSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId failed: %v", err)
		}
	})
	t.Run("GetSocialmediaAnalyticsAggregatesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/socialmedia/analytics/aggregates/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.GetSocialmediaAnalyticsAggregatesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetSocialmediaAnalyticsAggregatesJob failed: %v", err)
		}
	})
	t.Run("GetSocialmediaAnalyticsAggregatesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/socialmedia/analytics/aggregates/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.GetSocialmediaAnalyticsAggregatesJobResults(ctx, c, "test-id", &socialmedia.GetSocialmediaAnalyticsAggregatesJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetSocialmediaAnalyticsAggregatesJobResults failed: %v", err)
		}
	})
	t.Run("GetSocialmediaAnalyticsMessagesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/socialmedia/analytics/messages/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.GetSocialmediaAnalyticsMessagesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetSocialmediaAnalyticsMessagesJob failed: %v", err)
		}
	})
	t.Run("GetSocialmediaAnalyticsMessagesJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/socialmedia/analytics/messages/jobs/test-id/results"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.GetSocialmediaAnalyticsMessagesJobResults(ctx, c, "test-id", &socialmedia.GetSocialmediaAnalyticsMessagesJobResultsOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetSocialmediaAnalyticsMessagesJobResults failed: %v", err)
		}
	})
	t.Run("GetSocialmediaEscalationrule", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/socialmedia/escalationrules/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.GetSocialmediaEscalationrule(ctx, c, "test-id", &socialmedia.GetSocialmediaEscalationruleOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetSocialmediaEscalationrule failed: %v", err)
		}
	})
	t.Run("GetSocialmediaEscalationrules", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/socialmedia/escalationrules"
		wantQuery = map[string]string{"divisionId": "test", "pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.GetSocialmediaEscalationrules(ctx, c, "test", &socialmedia.GetSocialmediaEscalationrulesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetSocialmediaEscalationrules failed: %v", err)
		}
	})
	t.Run("GetSocialmediaTopic", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/socialmedia/topics/test-id"
		wantQuery = map[string]string{"includeDeleted": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.GetSocialmediaTopic(ctx, c, "test-id", &socialmedia.GetSocialmediaTopicOptions{IncludeDeleted: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetSocialmediaTopic failed: %v", err)
		}
	})
	t.Run("GetSocialmediaTopicDataingestionrules", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.GetSocialmediaTopicDataingestionrules(ctx, c, "test-id", &socialmedia.GetSocialmediaTopicDataingestionrulesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetSocialmediaTopicDataingestionrules failed: %v", err)
		}
	})
	t.Run("GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/facebook/test-id"
		wantQuery = map[string]string{"includeDeleted": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId(ctx, c, "test-id", "test-id", &socialmedia.GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdOptions{IncludeDeleted: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId failed: %v", err)
		}
	})
	t.Run("GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/facebook/test-id/versions/test-id"
		wantQuery = map[string]string{"includeDeleted": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersion(ctx, c, "test-id", "test-id", "test-id", &socialmedia.GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersionOptions{IncludeDeleted: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersion failed: %v", err)
		}
	})
	t.Run("GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/facebook/test-id/versions"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersions(ctx, c, "test-id", "test-id", &socialmedia.GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersionsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersions failed: %v", err)
		}
	})
	t.Run("GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/instagram/test-id"
		wantQuery = map[string]string{"includeDeleted": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId(ctx, c, "test-id", "test-id", &socialmedia.GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdOptions{IncludeDeleted: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId failed: %v", err)
		}
	})
	t.Run("GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/instagram/test-id/versions/test-id"
		wantQuery = map[string]string{"includeDeleted": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersion(ctx, c, "test-id", "test-id", "test-id", &socialmedia.GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersionOptions{IncludeDeleted: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersion failed: %v", err)
		}
	})
	t.Run("GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/instagram/test-id/versions"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersions(ctx, c, "test-id", "test-id", &socialmedia.GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersionsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersions failed: %v", err)
		}
	})
	t.Run("GetSocialmediaTopicDataingestionrulesOpenOpenId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/open/test-id"
		wantQuery = map[string]string{"includeDeleted": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.GetSocialmediaTopicDataingestionrulesOpenOpenId(ctx, c, "test-id", "test-id", &socialmedia.GetSocialmediaTopicDataingestionrulesOpenOpenIdOptions{IncludeDeleted: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetSocialmediaTopicDataingestionrulesOpenOpenId failed: %v", err)
		}
	})
	t.Run("GetSocialmediaTopicDataingestionrulesOpenOpenIdVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/open/test-id/versions/test-id"
		wantQuery = map[string]string{"includeDeleted": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.GetSocialmediaTopicDataingestionrulesOpenOpenIdVersion(ctx, c, "test-id", "test-id", "test-id", &socialmedia.GetSocialmediaTopicDataingestionrulesOpenOpenIdVersionOptions{IncludeDeleted: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetSocialmediaTopicDataingestionrulesOpenOpenIdVersion failed: %v", err)
		}
	})
	t.Run("GetSocialmediaTopicDataingestionrulesOpenOpenIdVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/open/test-id/versions"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.GetSocialmediaTopicDataingestionrulesOpenOpenIdVersions(ctx, c, "test-id", "test-id", &socialmedia.GetSocialmediaTopicDataingestionrulesOpenOpenIdVersionsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetSocialmediaTopicDataingestionrulesOpenOpenIdVersions failed: %v", err)
		}
	})
	t.Run("GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/twitter/test-id"
		wantQuery = map[string]string{"includeDeleted": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId(ctx, c, "test-id", "test-id", &socialmedia.GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdOptions{IncludeDeleted: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId failed: %v", err)
		}
	})
	t.Run("GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/twitter/test-id/versions/test-id"
		wantQuery = map[string]string{"includeDeleted": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersion(ctx, c, "test-id", "test-id", "test-id", &socialmedia.GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersionOptions{IncludeDeleted: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersion failed: %v", err)
		}
	})
	t.Run("GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/twitter/test-id/versions"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersions(ctx, c, "test-id", "test-id", &socialmedia.GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersionsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersions failed: %v", err)
		}
	})
	t.Run("GetSocialmediaTopics", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/socialmedia/topics"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.GetSocialmediaTopics(ctx, c, &socialmedia.GetSocialmediaTopicsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetSocialmediaTopics failed: %v", err)
		}
	})
	t.Run("PatchSocialmediaTopic", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/socialmedia/topics/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PatchSocialmediaTopic(ctx, c, "test-id", &socialmedia.SocialTopicPatchRequest{})
		if err != nil {
			t.Fatalf("PatchSocialmediaTopic failed: %v", err)
		}
	})
	t.Run("PatchSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/facebook/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PatchSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId(ctx, c, "test-id", "test-id", &socialmedia.DataIngestionRuleStatusPatchRequest{})
		if err != nil {
			t.Fatalf("PatchSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId failed: %v", err)
		}
	})
	t.Run("PatchSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/instagram/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PatchSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId(ctx, c, "test-id", "test-id", &socialmedia.DataIngestionRuleStatusPatchRequest{})
		if err != nil {
			t.Fatalf("PatchSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId failed: %v", err)
		}
	})
	t.Run("PatchSocialmediaTopicDataingestionrulesOpenOpenId", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/open/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PatchSocialmediaTopicDataingestionrulesOpenOpenId(ctx, c, "test-id", "test-id", &socialmedia.DataIngestionRuleStatusPatchRequest{})
		if err != nil {
			t.Fatalf("PatchSocialmediaTopicDataingestionrulesOpenOpenId failed: %v", err)
		}
	})
	t.Run("PatchSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/twitter/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PatchSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId(ctx, c, "test-id", "test-id", &socialmedia.DataIngestionRuleStatusPatchRequest{})
		if err != nil {
			t.Fatalf("PatchSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId failed: %v", err)
		}
	})
	t.Run("PostSocialmediaAnalyticsAggregatesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/socialmedia/analytics/aggregates/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PostSocialmediaAnalyticsAggregatesJobs(ctx, c, &socialmedia.SocialMediaAsyncAggregationQuery{})
		if err != nil {
			t.Fatalf("PostSocialmediaAnalyticsAggregatesJobs failed: %v", err)
		}
	})
	t.Run("PostSocialmediaAnalyticsMessagesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/socialmedia/analytics/messages/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PostSocialmediaAnalyticsMessagesJobs(ctx, c, &socialmedia.SocialMediaAsyncDetailQuery{})
		if err != nil {
			t.Fatalf("PostSocialmediaAnalyticsMessagesJobs failed: %v", err)
		}
	})
	t.Run("PostSocialmediaEscalationrules", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/socialmedia/escalationrules"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PostSocialmediaEscalationrules(ctx, c, &socialmedia.EscalationRuleRequest{})
		if err != nil {
			t.Fatalf("PostSocialmediaEscalationrules failed: %v", err)
		}
	})
	t.Run("PostSocialmediaEscalationsMessages", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/socialmedia/escalations/messages"
		wantQuery = map[string]string{"divisionId": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PostSocialmediaEscalationsMessages(ctx, c, "test", &socialmedia.ManualEscalationRequest{})
		if err != nil {
			t.Fatalf("PostSocialmediaEscalationsMessages failed: %v", err)
		}
	})
	t.Run("PostSocialmediaTopicDataingestionrulesFacebook", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/facebook"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PostSocialmediaTopicDataingestionrulesFacebook(ctx, c, "test-id", &socialmedia.FacebookDataIngestionRuleRequest{})
		if err != nil {
			t.Fatalf("PostSocialmediaTopicDataingestionrulesFacebook failed: %v", err)
		}
	})
	t.Run("PostSocialmediaTopicDataingestionrulesInstagram", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/instagram"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PostSocialmediaTopicDataingestionrulesInstagram(ctx, c, "test-id", &socialmedia.InstagramDataIngestionRuleRequest{})
		if err != nil {
			t.Fatalf("PostSocialmediaTopicDataingestionrulesInstagram failed: %v", err)
		}
	})
	t.Run("PostSocialmediaTopicDataingestionrulesOpen", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/open"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PostSocialmediaTopicDataingestionrulesOpen(ctx, c, "test-id", &socialmedia.OpenDataIngestionRuleRequest{})
		if err != nil {
			t.Fatalf("PostSocialmediaTopicDataingestionrulesOpen failed: %v", err)
		}
	})
	t.Run("PostSocialmediaTopicDataingestionrulesOpenRuleIdMessagesBulk", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/open/test-id/messages/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PostSocialmediaTopicDataingestionrulesOpenRuleIdMessagesBulk(ctx, c, "test-id", "test-id", []*socialmedia.OpenSocialMediaNormalizedMessage{{}})
		if err != nil {
			t.Fatalf("PostSocialmediaTopicDataingestionrulesOpenRuleIdMessagesBulk failed: %v", err)
		}
	})
	t.Run("PostSocialmediaTopicDataingestionrulesOpenRuleIdReactionsBulk", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/open/test-id/reactions/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PostSocialmediaTopicDataingestionrulesOpenRuleIdReactionsBulk(ctx, c, "test-id", "test-id", &socialmedia.OpenSocialMediaReactionsRequest{})
		if err != nil {
			t.Fatalf("PostSocialmediaTopicDataingestionrulesOpenRuleIdReactionsBulk failed: %v", err)
		}
	})
	t.Run("PostSocialmediaTopicDataingestionrulesTwitter", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/twitter"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PostSocialmediaTopicDataingestionrulesTwitter(ctx, c, "test-id", &socialmedia.TwitterDataIngestionRuleRequest{})
		if err != nil {
			t.Fatalf("PostSocialmediaTopicDataingestionrulesTwitter failed: %v", err)
		}
	})
	t.Run("PostSocialmediaTopics", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/socialmedia/topics"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PostSocialmediaTopics(ctx, c, &socialmedia.SocialTopicRequest{})
		if err != nil {
			t.Fatalf("PostSocialmediaTopics failed: %v", err)
		}
	})
	t.Run("PostSocialmediaTwitterHistoricalTweets", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/socialmedia/twitter/historical/tweets"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PostSocialmediaTwitterHistoricalTweets(ctx, c, &socialmedia.TwitterDataHistoricalTweetRequest{})
		if err != nil {
			t.Fatalf("PostSocialmediaTwitterHistoricalTweets failed: %v", err)
		}
	})
	t.Run("PutSocialmediaEscalationrule", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/socialmedia/escalationrules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PutSocialmediaEscalationrule(ctx, c, "test-id", &socialmedia.EscalationRuleRequest{})
		if err != nil {
			t.Fatalf("PutSocialmediaEscalationrule failed: %v", err)
		}
	})
	t.Run("PutSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/facebook/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PutSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId(ctx, c, "test-id", "test-id", &socialmedia.FacebookDataIngestionRuleRequest{})
		if err != nil {
			t.Fatalf("PutSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId failed: %v", err)
		}
	})
	t.Run("PutSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/instagram/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PutSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId(ctx, c, "test-id", "test-id", &socialmedia.InstagramDataIngestionRuleRequest{})
		if err != nil {
			t.Fatalf("PutSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId failed: %v", err)
		}
	})
	t.Run("PutSocialmediaTopicDataingestionrulesOpenOpenId", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/open/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PutSocialmediaTopicDataingestionrulesOpenOpenId(ctx, c, "test-id", "test-id", &socialmedia.OpenDataIngestionRuleRequest{})
		if err != nil {
			t.Fatalf("PutSocialmediaTopicDataingestionrulesOpenOpenId failed: %v", err)
		}
	})
	t.Run("PutSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/socialmedia/topics/test-id/dataingestionrules/twitter/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := socialmedia.PutSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId(ctx, c, "test-id", "test-id", &socialmedia.TwitterDataIngestionRuleRequest{})
		if err != nil {
			t.Fatalf("PutSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId failed: %v", err)
		}
	})
}
