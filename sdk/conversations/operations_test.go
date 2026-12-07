package conversations_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/conversations"
)

func TestConversationsEndpoints(t *testing.T) {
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

	t.Run("DeleteConversation", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/conversations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.DeleteConversation(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteConversation failed: %v", err)
		}
	})
	t.Run("DeleteConversationCustomattribute", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/conversations/test-id/customattributes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.DeleteConversationCustomattribute(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteConversationCustomattribute failed: %v", err)
		}
	})
	t.Run("DeleteConversationParticipantCode", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/conversations/test-id/participants/test-id/codes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.DeleteConversationParticipantCode(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteConversationParticipantCode failed: %v", err)
		}
	})
	t.Run("DeleteConversationParticipantFlaggedreason", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/conversations/test-id/participants/test-id/flaggedreason"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.DeleteConversationParticipantFlaggedreason(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteConversationParticipantFlaggedreason failed: %v", err)
		}
	})
	t.Run("DeleteConversationsCallParticipantCommunicationPostflowaction", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/communications/test-id/postflowaction"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.DeleteConversationsCallParticipantCommunicationPostflowaction(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteConversationsCallParticipantCommunicationPostflowaction failed: %v", err)
		}
	})
	t.Run("DeleteConversationsCallParticipantConsult", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/consult"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.DeleteConversationsCallParticipantConsult(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteConversationsCallParticipantConsult failed: %v", err)
		}
	})
	t.Run("DeleteConversationsEmailDraft", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/conversations/emails/test-id/draft"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.DeleteConversationsEmailDraft(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteConversationsEmailDraft failed: %v", err)
		}
	})
	t.Run("DeleteConversationsEmailMessagesDraftAttachment", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/conversations/emails/test-id/messages/draft/attachments/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.DeleteConversationsEmailMessagesDraftAttachment(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteConversationsEmailMessagesDraftAttachment failed: %v", err)
		}
	})
	t.Run("DeleteConversationsMessagesCachedmediaCachedMediaItemId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/conversations/messages/cachedmedia/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.DeleteConversationsMessagesCachedmediaCachedMediaItemId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteConversationsMessagesCachedmediaCachedMediaItemId failed: %v", err)
		}
	})
	t.Run("DeleteConversationsMessagingIntegrationsAppleIntegrationId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/conversations/messaging/integrations/apple/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.DeleteConversationsMessagingIntegrationsAppleIntegrationId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteConversationsMessagingIntegrationsAppleIntegrationId failed: %v", err)
		}
	})
	t.Run("DeleteConversationsMessagingIntegrationsFacebookIntegrationId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/conversations/messaging/integrations/facebook/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.DeleteConversationsMessagingIntegrationsFacebookIntegrationId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteConversationsMessagingIntegrationsFacebookIntegrationId failed: %v", err)
		}
	})
	t.Run("DeleteConversationsMessagingIntegrationsInstagramIntegrationId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/conversations/messaging/integrations/instagram/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.DeleteConversationsMessagingIntegrationsInstagramIntegrationId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteConversationsMessagingIntegrationsInstagramIntegrationId failed: %v", err)
		}
	})
	t.Run("DeleteConversationsMessagingIntegrationsOpenIntegrationId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/conversations/messaging/integrations/open/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.DeleteConversationsMessagingIntegrationsOpenIntegrationId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteConversationsMessagingIntegrationsOpenIntegrationId failed: %v", err)
		}
	})
	t.Run("DeleteConversationsMessagingIntegrationsTwitterIntegrationId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/conversations/messaging/integrations/twitter/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.DeleteConversationsMessagingIntegrationsTwitterIntegrationId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteConversationsMessagingIntegrationsTwitterIntegrationId failed: %v", err)
		}
	})
	t.Run("DeleteConversationsMessagingIntegrationsWhatsappIntegrationId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/conversations/messaging/integrations/whatsapp/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.DeleteConversationsMessagingIntegrationsWhatsappIntegrationId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteConversationsMessagingIntegrationsWhatsappIntegrationId failed: %v", err)
		}
	})
	t.Run("DeleteConversationsMessagingSetting", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/conversations/messaging/settings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.DeleteConversationsMessagingSetting(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteConversationsMessagingSetting failed: %v", err)
		}
	})
	t.Run("DeleteConversationsMessagingSettingsDefault", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/conversations/messaging/settings/default"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.DeleteConversationsMessagingSettingsDefault(ctx, c)
		if err != nil {
			t.Fatalf("DeleteConversationsMessagingSettingsDefault failed: %v", err)
		}
	})
	t.Run("DeleteConversationsMessagingSupportedcontentSupportedContentId", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/conversations/messaging/supportedcontent/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.DeleteConversationsMessagingSupportedcontentSupportedContentId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteConversationsMessagingSupportedcontentSupportedContentId failed: %v", err)
		}
	})
	t.Run("GetConversation", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversation(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversation failed: %v", err)
		}
	})
	t.Run("GetConversationAccessattributes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/accessattributes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationAccessattributes(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationAccessattributes failed: %v", err)
		}
	})
	t.Run("GetConversationCommunicationAgentchecklist", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/communications/test-id/agentchecklists/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationCommunicationAgentchecklist(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationCommunicationAgentchecklist failed: %v", err)
		}
	})
	t.Run("GetConversationCommunicationAgentchecklistJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/communications/test-id/agentchecklists/test-id/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationCommunicationAgentchecklistJob(ctx, c, "test-id", "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationCommunicationAgentchecklistJob failed: %v", err)
		}
	})
	t.Run("GetConversationCommunicationAgentchecklists", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/communications/test-id/agentchecklists"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationCommunicationAgentchecklists(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationCommunicationAgentchecklists failed: %v", err)
		}
	})
	t.Run("GetConversationCommunicationInternalmessage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/communications/test-id/internalmessages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationCommunicationInternalmessage(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationCommunicationInternalmessage failed: %v", err)
		}
	})
	t.Run("GetConversationCommunicationInternalmessages", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/communications/test-id/internalmessages"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationCommunicationInternalmessages(ctx, c, "test-id", "test-id", &conversations.GetConversationCommunicationInternalmessagesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetConversationCommunicationInternalmessages failed: %v", err)
		}
	})
	t.Run("GetConversationCustomattribute", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/customattributes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationCustomattribute(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationCustomattribute failed: %v", err)
		}
	})
	t.Run("GetConversationCustomattributes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/customattributes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationCustomattributes(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationCustomattributes failed: %v", err)
		}
	})
	t.Run("GetConversationParticipantSecureivrsession", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/participants/test-id/secureivrsessions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationParticipantSecureivrsession(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationParticipantSecureivrsession failed: %v", err)
		}
	})
	t.Run("GetConversationParticipantSecureivrsessions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/participants/test-id/secureivrsessions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationParticipantSecureivrsessions(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationParticipantSecureivrsessions failed: %v", err)
		}
	})
	t.Run("GetConversationParticipantWrapup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/participants/test-id/wrapup"
		wantQuery = map[string]string{"provisional": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationParticipantWrapup(ctx, c, "test-id", "test-id", &conversations.GetConversationParticipantWrapupOptions{Provisional: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetConversationParticipantWrapup failed: %v", err)
		}
	})
	t.Run("GetConversationParticipantWrapupcodes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/participants/test-id/wrapupcodes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := conversations.GetConversationParticipantWrapupcodes(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationParticipantWrapupcodes failed: %v", err)
		}
	})
	t.Run("GetConversationSecureattributes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/secureattributes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationSecureattributes(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationSecureattributes failed: %v", err)
		}
	})
	t.Run("GetConversationSuggestion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/suggestions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationSuggestion(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationSuggestion failed: %v", err)
		}
	})
	t.Run("GetConversationSuggestions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/suggestions"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationSuggestions(ctx, c, "test-id", &conversations.GetConversationSuggestionsOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetConversationSuggestions failed: %v", err)
		}
	})
	t.Run("GetConversationSummaries", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/test-id/summaries"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationSummaries(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationSummaries failed: %v", err)
		}
	})
	t.Run("GetConversations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations"
		wantQuery = map[string]string{"communicationType": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversations(ctx, c, &conversations.GetConversationsOptions{CommunicationType: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetConversations failed: %v", err)
		}
	})
	t.Run("GetConversationsCall", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/calls/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsCall(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsCall failed: %v", err)
		}
	})
	t.Run("GetConversationsCallParticipantCommunicationWrapup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/communications/test-id/wrapup"
		wantQuery = map[string]string{"provisional": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsCallParticipantCommunicationWrapup(ctx, c, "test-id", "test-id", "test-id", &conversations.GetConversationsCallParticipantCommunicationWrapupOptions{Provisional: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetConversationsCallParticipantCommunicationWrapup failed: %v", err)
		}
	})
	t.Run("GetConversationsCallParticipantWrapup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/wrapup"
		wantQuery = map[string]string{"provisional": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsCallParticipantWrapup(ctx, c, "test-id", "test-id", &conversations.GetConversationsCallParticipantWrapupOptions{Provisional: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetConversationsCallParticipantWrapup failed: %v", err)
		}
	})
	t.Run("GetConversationsCallParticipantWrapupcodes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/wrapupcodes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := conversations.GetConversationsCallParticipantWrapupcodes(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationsCallParticipantWrapupcodes failed: %v", err)
		}
	})
	t.Run("GetConversationsCallback", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/callbacks/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsCallback(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsCallback failed: %v", err)
		}
	})
	t.Run("GetConversationsCallbackParticipantCommunicationWrapup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/callbacks/test-id/participants/test-id/communications/test-id/wrapup"
		wantQuery = map[string]string{"provisional": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsCallbackParticipantCommunicationWrapup(ctx, c, "test-id", "test-id", "test-id", &conversations.GetConversationsCallbackParticipantCommunicationWrapupOptions{Provisional: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetConversationsCallbackParticipantCommunicationWrapup failed: %v", err)
		}
	})
	t.Run("GetConversationsCallbackParticipantWrapup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/callbacks/test-id/participants/test-id/wrapup"
		wantQuery = map[string]string{"provisional": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsCallbackParticipantWrapup(ctx, c, "test-id", "test-id", &conversations.GetConversationsCallbackParticipantWrapupOptions{Provisional: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetConversationsCallbackParticipantWrapup failed: %v", err)
		}
	})
	t.Run("GetConversationsCallbackParticipantWrapupcodes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/callbacks/test-id/participants/test-id/wrapupcodes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := conversations.GetConversationsCallbackParticipantWrapupcodes(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationsCallbackParticipantWrapupcodes failed: %v", err)
		}
	})
	t.Run("GetConversationsCallbacks", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/callbacks"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsCallbacks(ctx, c)
		if err != nil {
			t.Fatalf("GetConversationsCallbacks failed: %v", err)
		}
	})
	t.Run("GetConversationsCalls", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/calls"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsCalls(ctx, c)
		if err != nil {
			t.Fatalf("GetConversationsCalls failed: %v", err)
		}
	})
	t.Run("GetConversationsCallsHistory", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/calls/history"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsCallsHistory(ctx, c, &conversations.GetConversationsCallsHistoryOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetConversationsCallsHistory failed: %v", err)
		}
	})
	t.Run("GetConversationsCallsMaximumconferenceparties", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/calls/maximumconferenceparties"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsCallsMaximumconferenceparties(ctx, c)
		if err != nil {
			t.Fatalf("GetConversationsCallsMaximumconferenceparties failed: %v", err)
		}
	})
	t.Run("GetConversationsCobrowsesession", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/cobrowsesessions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsCobrowsesession(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsCobrowsesession failed: %v", err)
		}
	})
	t.Run("GetConversationsCobrowsesessionParticipantCommunicationWrapup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/cobrowsesessions/test-id/participants/test-id/communications/test-id/wrapup"
		wantQuery = map[string]string{"provisional": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsCobrowsesessionParticipantCommunicationWrapup(ctx, c, "test-id", "test-id", "test-id", &conversations.GetConversationsCobrowsesessionParticipantCommunicationWrapupOptions{Provisional: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetConversationsCobrowsesessionParticipantCommunicationWrapup failed: %v", err)
		}
	})
	t.Run("GetConversationsCobrowsesessionParticipantWrapup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/cobrowsesessions/test-id/participants/test-id/wrapup"
		wantQuery = map[string]string{"provisional": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsCobrowsesessionParticipantWrapup(ctx, c, "test-id", "test-id", &conversations.GetConversationsCobrowsesessionParticipantWrapupOptions{Provisional: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetConversationsCobrowsesessionParticipantWrapup failed: %v", err)
		}
	})
	t.Run("GetConversationsCobrowsesessionParticipantWrapupcodes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/cobrowsesessions/test-id/participants/test-id/wrapupcodes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := conversations.GetConversationsCobrowsesessionParticipantWrapupcodes(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationsCobrowsesessionParticipantWrapupcodes failed: %v", err)
		}
	})
	t.Run("GetConversationsCobrowsesessions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/cobrowsesessions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsCobrowsesessions(ctx, c)
		if err != nil {
			t.Fatalf("GetConversationsCobrowsesessions failed: %v", err)
		}
	})
	t.Run("GetConversationsCustomattributesSchema", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/customattributes/schemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsCustomattributesSchema(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsCustomattributesSchema failed: %v", err)
		}
	})
	t.Run("GetConversationsCustomattributesSchemaVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/customattributes/schemas/test-id/versions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsCustomattributesSchemaVersion(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationsCustomattributesSchemaVersion failed: %v", err)
		}
	})
	t.Run("GetConversationsCustomattributesSchemaVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/customattributes/schemas/test-id/versions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsCustomattributesSchemaVersions(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsCustomattributesSchemaVersions failed: %v", err)
		}
	})
	t.Run("GetConversationsCustomattributesSchemas", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/customattributes/schemas"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsCustomattributesSchemas(ctx, c)
		if err != nil {
			t.Fatalf("GetConversationsCustomattributesSchemas failed: %v", err)
		}
	})
	t.Run("GetConversationsCustomattributesSchemasCoretype", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/customattributes/schemas/coretypes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsCustomattributesSchemasCoretype(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsCustomattributesSchemasCoretype failed: %v", err)
		}
	})
	t.Run("GetConversationsCustomattributesSchemasCoretypes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/customattributes/schemas/coretypes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsCustomattributesSchemasCoretypes(ctx, c)
		if err != nil {
			t.Fatalf("GetConversationsCustomattributesSchemasCoretypes failed: %v", err)
		}
	})
	t.Run("GetConversationsCustomattributesSchemasLimits", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/customattributes/schemas/limits"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsCustomattributesSchemasLimits(ctx, c)
		if err != nil {
			t.Fatalf("GetConversationsCustomattributesSchemasLimits failed: %v", err)
		}
	})
	t.Run("GetConversationsEmail", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/emails/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsEmail(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsEmail failed: %v", err)
		}
	})
	t.Run("GetConversationsEmailMessage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/emails/test-id/messages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsEmailMessage(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationsEmailMessage failed: %v", err)
		}
	})
	t.Run("GetConversationsEmailMessages", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/emails/test-id/messages"
		wantQuery = map[string]string{"includeAgentlessStitchedMessages": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsEmailMessages(ctx, c, "test-id", &conversations.GetConversationsEmailMessagesOptions{IncludeAgentlessStitchedMessages: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetConversationsEmailMessages failed: %v", err)
		}
	})
	t.Run("GetConversationsEmailMessagesDraft", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/emails/test-id/messages/draft"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsEmailMessagesDraft(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsEmailMessagesDraft failed: %v", err)
		}
	})
	t.Run("GetConversationsEmailParticipantCommunicationWrapup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/emails/test-id/participants/test-id/communications/test-id/wrapup"
		wantQuery = map[string]string{"provisional": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsEmailParticipantCommunicationWrapup(ctx, c, "test-id", "test-id", "test-id", &conversations.GetConversationsEmailParticipantCommunicationWrapupOptions{Provisional: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetConversationsEmailParticipantCommunicationWrapup failed: %v", err)
		}
	})
	t.Run("GetConversationsEmailParticipantWrapup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/emails/test-id/participants/test-id/wrapup"
		wantQuery = map[string]string{"provisional": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsEmailParticipantWrapup(ctx, c, "test-id", "test-id", &conversations.GetConversationsEmailParticipantWrapupOptions{Provisional: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetConversationsEmailParticipantWrapup failed: %v", err)
		}
	})
	t.Run("GetConversationsEmailParticipantWrapupcodes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/emails/test-id/participants/test-id/wrapupcodes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := conversations.GetConversationsEmailParticipantWrapupcodes(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationsEmailParticipantWrapupcodes failed: %v", err)
		}
	})
	t.Run("GetConversationsEmailSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/emails/test-id/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsEmailSettings(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsEmailSettings failed: %v", err)
		}
	})
	t.Run("GetConversationsEmails", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/emails"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsEmails(ctx, c)
		if err != nil {
			t.Fatalf("GetConversationsEmails failed: %v", err)
		}
	})
	t.Run("GetConversationsInternalmessage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/internalmessages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsInternalmessage(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsInternalmessage failed: %v", err)
		}
	})
	t.Run("GetConversationsInternalmessages", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/internalmessages"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsInternalmessages(ctx, c)
		if err != nil {
			t.Fatalf("GetConversationsInternalmessages failed: %v", err)
		}
	})
	t.Run("GetConversationsKeyconfiguration", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/keyconfigurations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsKeyconfiguration(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsKeyconfiguration failed: %v", err)
		}
	})
	t.Run("GetConversationsKeyconfigurations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/keyconfigurations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsKeyconfigurations(ctx, c)
		if err != nil {
			t.Fatalf("GetConversationsKeyconfigurations failed: %v", err)
		}
	})
	t.Run("GetConversationsMessage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessage(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsMessage failed: %v", err)
		}
	})
	t.Run("GetConversationsMessageCommunicationMessagesMedia", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messages/test-id/communications/test-id/messages/media"
		wantQuery = map[string]string{"status": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessageCommunicationMessagesMedia(ctx, c, "test-id", "test-id", &conversations.GetConversationsMessageCommunicationMessagesMediaOptions{Status: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetConversationsMessageCommunicationMessagesMedia failed: %v", err)
		}
	})
	t.Run("GetConversationsMessageCommunicationMessagesMediaMediaId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messages/test-id/communications/test-id/messages/media/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessageCommunicationMessagesMediaMediaId(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationsMessageCommunicationMessagesMediaMediaId failed: %v", err)
		}
	})
	t.Run("GetConversationsMessageDetails", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messages/test-id/details"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessageDetails(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsMessageDetails failed: %v", err)
		}
	})
	t.Run("GetConversationsMessageMessage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messages/test-id/messages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessageMessage(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationsMessageMessage failed: %v", err)
		}
	})
	t.Run("GetConversationsMessageParticipantCommunicationWrapup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messages/test-id/participants/test-id/communications/test-id/wrapup"
		wantQuery = map[string]string{"provisional": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessageParticipantCommunicationWrapup(ctx, c, "test-id", "test-id", "test-id", &conversations.GetConversationsMessageParticipantCommunicationWrapupOptions{Provisional: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetConversationsMessageParticipantCommunicationWrapup failed: %v", err)
		}
	})
	t.Run("GetConversationsMessageParticipantWrapup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messages/test-id/participants/test-id/wrapup"
		wantQuery = map[string]string{"provisional": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessageParticipantWrapup(ctx, c, "test-id", "test-id", &conversations.GetConversationsMessageParticipantWrapupOptions{Provisional: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetConversationsMessageParticipantWrapup failed: %v", err)
		}
	})
	t.Run("GetConversationsMessageParticipantWrapupcodes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messages/test-id/participants/test-id/wrapupcodes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := conversations.GetConversationsMessageParticipantWrapupcodes(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetConversationsMessageParticipantWrapupcodes failed: %v", err)
		}
	})
	t.Run("GetConversationsMessages", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messages"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessages(ctx, c)
		if err != nil {
			t.Fatalf("GetConversationsMessages failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagesCachedmedia", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messages/cachedmedia"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagesCachedmedia(ctx, c, &conversations.GetConversationsMessagesCachedmediaOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetConversationsMessagesCachedmedia failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagesCachedmediaCachedMediaItemId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messages/cachedmedia/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagesCachedmediaCachedMediaItemId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsMessagesCachedmediaCachedMediaItemId failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingFacebookApp", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/facebook/app"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingFacebookApp(ctx, c)
		if err != nil {
			t.Fatalf("GetConversationsMessagingFacebookApp failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingFacebookPermissions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/facebook/permissions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingFacebookPermissions(ctx, c)
		if err != nil {
			t.Fatalf("GetConversationsMessagingFacebookPermissions failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingIdentityresolutionIntegrationsAppleIntegrationId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/identityresolution/integrations/apple/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingIdentityresolutionIntegrationsAppleIntegrationId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsMessagingIdentityresolutionIntegrationsAppleIntegrationId failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingIdentityresolutionIntegrationsFacebookIntegrationId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/identityresolution/integrations/facebook/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingIdentityresolutionIntegrationsFacebookIntegrationId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsMessagingIdentityresolutionIntegrationsFacebookIntegrationId failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingIdentityresolutionIntegrationsInstagramIntegrationId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/identityresolution/integrations/instagram/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingIdentityresolutionIntegrationsInstagramIntegrationId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsMessagingIdentityresolutionIntegrationsInstagramIntegrationId failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingIdentityresolutionIntegrationsOpenIntegrationId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/identityresolution/integrations/open/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingIdentityresolutionIntegrationsOpenIntegrationId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsMessagingIdentityresolutionIntegrationsOpenIntegrationId failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingIdentityresolutionIntegrationsTwitterIntegrationId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/identityresolution/integrations/twitter/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingIdentityresolutionIntegrationsTwitterIntegrationId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsMessagingIdentityresolutionIntegrationsTwitterIntegrationId failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingIdentityresolutionIntegrationsWhatsappIntegrationId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/identityresolution/integrations/whatsapp/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingIdentityresolutionIntegrationsWhatsappIntegrationId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsMessagingIdentityresolutionIntegrationsWhatsappIntegrationId failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingIntegrationTwitterOauthSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/integrations/test-id/twitter/oauth/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingIntegrationTwitterOauthSettings(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsMessagingIntegrationTwitterOauthSettings failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingIntegrations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/integrations"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingIntegrations(ctx, c, &conversations.GetConversationsMessagingIntegrationsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetConversationsMessagingIntegrations failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingIntegrationsApple", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/integrations/apple"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingIntegrationsApple(ctx, c, &conversations.GetConversationsMessagingIntegrationsAppleOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetConversationsMessagingIntegrationsApple failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingIntegrationsAppleIntegrationId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/integrations/apple/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingIntegrationsAppleIntegrationId(ctx, c, "test-id", &conversations.GetConversationsMessagingIntegrationsAppleIntegrationIdOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetConversationsMessagingIntegrationsAppleIntegrationId failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingIntegrationsFacebook", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/integrations/facebook"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingIntegrationsFacebook(ctx, c, &conversations.GetConversationsMessagingIntegrationsFacebookOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetConversationsMessagingIntegrationsFacebook failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingIntegrationsFacebookIntegrationId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/integrations/facebook/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingIntegrationsFacebookIntegrationId(ctx, c, "test-id", &conversations.GetConversationsMessagingIntegrationsFacebookIntegrationIdOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetConversationsMessagingIntegrationsFacebookIntegrationId failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingIntegrationsInstagram", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/integrations/instagram"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingIntegrationsInstagram(ctx, c, &conversations.GetConversationsMessagingIntegrationsInstagramOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetConversationsMessagingIntegrationsInstagram failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingIntegrationsInstagramIntegrationId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/integrations/instagram/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingIntegrationsInstagramIntegrationId(ctx, c, "test-id", &conversations.GetConversationsMessagingIntegrationsInstagramIntegrationIdOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetConversationsMessagingIntegrationsInstagramIntegrationId failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingIntegrationsOpen", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/integrations/open"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingIntegrationsOpen(ctx, c, &conversations.GetConversationsMessagingIntegrationsOpenOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetConversationsMessagingIntegrationsOpen failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingIntegrationsOpenIntegrationId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/integrations/open/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingIntegrationsOpenIntegrationId(ctx, c, "test-id", &conversations.GetConversationsMessagingIntegrationsOpenIntegrationIdOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetConversationsMessagingIntegrationsOpenIntegrationId failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingIntegrationsTwitter", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/integrations/twitter"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingIntegrationsTwitter(ctx, c, &conversations.GetConversationsMessagingIntegrationsTwitterOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetConversationsMessagingIntegrationsTwitter failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingIntegrationsTwitterIntegrationId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/integrations/twitter/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingIntegrationsTwitterIntegrationId(ctx, c, "test-id", &conversations.GetConversationsMessagingIntegrationsTwitterIntegrationIdOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetConversationsMessagingIntegrationsTwitterIntegrationId failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingIntegrationsTwitterOauthSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/integrations/twitter/oauth/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingIntegrationsTwitterOauthSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetConversationsMessagingIntegrationsTwitterOauthSettings failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingIntegrationsWhatsapp", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/integrations/whatsapp"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingIntegrationsWhatsapp(ctx, c, &conversations.GetConversationsMessagingIntegrationsWhatsappOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetConversationsMessagingIntegrationsWhatsapp failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingIntegrationsWhatsappIntegrationId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/integrations/whatsapp/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingIntegrationsWhatsappIntegrationId(ctx, c, "test-id", &conversations.GetConversationsMessagingIntegrationsWhatsappIntegrationIdOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetConversationsMessagingIntegrationsWhatsappIntegrationId failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingOauthAppleCallback", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/oauth/apple/callback"
		wantQuery = map[string]string{"code": "test", "error": "test", "state": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingOauthAppleCallback(ctx, c, "test", "test", &conversations.GetConversationsMessagingOauthAppleCallbackOptions{Error: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetConversationsMessagingOauthAppleCallback failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingSetting", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/settings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingSetting(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsMessagingSetting failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/settings"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingSettings(ctx, c, &conversations.GetConversationsMessagingSettingsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetConversationsMessagingSettings failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingSettingsDefault", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/settings/default"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingSettingsDefault(ctx, c)
		if err != nil {
			t.Fatalf("GetConversationsMessagingSettingsDefault failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingSupportedcontent", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/supportedcontent"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingSupportedcontent(ctx, c, &conversations.GetConversationsMessagingSupportedcontentOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetConversationsMessagingSupportedcontent failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingSupportedcontentDefault", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/supportedcontent/default"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingSupportedcontentDefault(ctx, c)
		if err != nil {
			t.Fatalf("GetConversationsMessagingSupportedcontentDefault failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingSupportedcontentSupportedContentId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/supportedcontent/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingSupportedcontentSupportedContentId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsMessagingSupportedcontentSupportedContentId failed: %v", err)
		}
	})
	t.Run("GetConversationsMessagingThreadingtimeline", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/messaging/threadingtimeline"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsMessagingThreadingtimeline(ctx, c)
		if err != nil {
			t.Fatalf("GetConversationsMessagingThreadingtimeline failed: %v", err)
		}
	})
	t.Run("GetConversationsScreenmonitor", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/screenmonitors/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsScreenmonitor(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsScreenmonitor failed: %v", err)
		}
	})
	t.Run("GetConversationsScreenmonitors", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/screenmonitors"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsScreenmonitors(ctx, c)
		if err != nil {
			t.Fatalf("GetConversationsScreenmonitors failed: %v", err)
		}
	})
	t.Run("GetConversationsScreenshareParticipantCommunicationWrapup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/screenshares/test-id/participants/test-id/communications/test-id/wrapup"
		wantQuery = map[string]string{"provisional": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsScreenshareParticipantCommunicationWrapup(ctx, c, "test-id", "test-id", "test-id", &conversations.GetConversationsScreenshareParticipantCommunicationWrapupOptions{Provisional: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetConversationsScreenshareParticipantCommunicationWrapup failed: %v", err)
		}
	})
	t.Run("GetConversationsSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetConversationsSettings failed: %v", err)
		}
	})
	t.Run("GetConversationsSocialParticipantCommunicationWrapup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/socials/test-id/participants/test-id/communications/test-id/wrapup"
		wantQuery = map[string]string{"provisional": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsSocialParticipantCommunicationWrapup(ctx, c, "test-id", "test-id", "test-id", &conversations.GetConversationsSocialParticipantCommunicationWrapupOptions{Provisional: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetConversationsSocialParticipantCommunicationWrapup failed: %v", err)
		}
	})
	t.Run("GetConversationsVideoParticipantCommunicationWrapup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/videos/test-id/participants/test-id/communications/test-id/wrapup"
		wantQuery = map[string]string{"provisional": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsVideoParticipantCommunicationWrapup(ctx, c, "test-id", "test-id", "test-id", &conversations.GetConversationsVideoParticipantCommunicationWrapupOptions{Provisional: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetConversationsVideoParticipantCommunicationWrapup failed: %v", err)
		}
	})
	t.Run("GetConversationsVideosMeeting", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/conversations/videos/meetings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.GetConversationsVideosMeeting(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetConversationsVideosMeeting failed: %v", err)
		}
	})
	t.Run("PatchConversationCustomattributes", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/test-id/customattributes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PatchConversationCustomattributes(ctx, c, "test-id", &conversations.CustomAttributesPatchRequest{})
		if err != nil {
			t.Fatalf("PatchConversationCustomattributes failed: %v", err)
		}
	})
	t.Run("PatchConversationCustomattributesBulk", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/test-id/customattributes/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationCustomattributesBulk(ctx, c, "test-id", []*conversations.CustomAttributesPatchRequest{{}})
		if err != nil {
			t.Fatalf("PatchConversationCustomattributesBulk failed: %v", err)
		}
	})
	t.Run("PatchConversationParticipant", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/test-id/participants/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PatchConversationParticipant(ctx, c, "test-id", "test-id", &conversations.MediaParticipantRequest{})
		if err != nil {
			t.Fatalf("PatchConversationParticipant failed: %v", err)
		}
	})
	t.Run("PatchConversationParticipantAttributes", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/test-id/participants/test-id/attributes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PatchConversationParticipantAttributes(ctx, c, "test-id", "test-id", &conversations.ParticipantAttributes{})
		if err != nil {
			t.Fatalf("PatchConversationParticipantAttributes failed: %v", err)
		}
	})
	t.Run("PatchConversationRecordingstate", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/test-id/recordingstate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PatchConversationRecordingstate(ctx, c, "test-id", &conversations.SetRecordingState{})
		if err != nil {
			t.Fatalf("PatchConversationRecordingstate failed: %v", err)
		}
	})
	t.Run("PatchConversationSecureattributes", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/test-id/secureattributes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := conversations.PatchConversationSecureattributes(ctx, c, "test-id", &conversations.ConversationSecureAttributes{})
		if err != nil {
			t.Fatalf("PatchConversationSecureattributes failed: %v", err)
		}
	})
	t.Run("PatchConversationSuggestion", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/test-id/suggestions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationSuggestion(ctx, c, "test-id", "test-id", &conversations.SuggestionPatchRequest{})
		if err != nil {
			t.Fatalf("PatchConversationSuggestion failed: %v", err)
		}
	})
	t.Run("PatchConversationSummaryEngagements", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/test-id/summaries/test-id/engagements"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PatchConversationSummaryEngagements(ctx, c, "test-id", "test-id", &conversations.EngagementRequest{})
		if err != nil {
			t.Fatalf("PatchConversationSummaryEngagements failed: %v", err)
		}
	})
	t.Run("PatchConversationSummaryFeedback", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/test-id/summaries/test-id/feedback"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PatchConversationSummaryFeedback(ctx, c, "test-id", "test-id", &conversations.FeedbackUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchConversationSummaryFeedback failed: %v", err)
		}
	})
	t.Run("PatchConversationUtilizationlabel", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/test-id/utilizationlabel"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := conversations.PatchConversationUtilizationlabel(ctx, c, "test-id", &conversations.ConversationUtilizationLabelUpdate{})
		if err != nil {
			t.Fatalf("PatchConversationUtilizationlabel failed: %v", err)
		}
	})
	t.Run("PatchConversationsAftercallworkConversationIdParticipantCommunication", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/aftercallwork/test-id/participants/test-id/communications/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsAftercallworkConversationIdParticipantCommunication(ctx, c, "test-id", "test-id", "test-id", &conversations.AfterCallWorkUpdate{})
		if err != nil {
			t.Fatalf("PatchConversationsAftercallworkConversationIdParticipantCommunication failed: %v", err)
		}
	})
	t.Run("PatchConversationsCall", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/calls/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsCall(ctx, c, "test-id", &conversations.Conversation{})
		if err != nil {
			t.Fatalf("PatchConversationsCall failed: %v", err)
		}
	})
	t.Run("PatchConversationsCallConference", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/calls/test-id/conference"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PatchConversationsCallConference(ctx, c, "test-id", &conversations.UpdateConferenceRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsCallConference failed: %v", err)
		}
	})
	t.Run("PatchConversationsCallParticipant", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PatchConversationsCallParticipant(ctx, c, "test-id", "test-id", &conversations.MediaParticipantRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsCallParticipant failed: %v", err)
		}
	})
	t.Run("PatchConversationsCallParticipantAttributes", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/attributes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsCallParticipantAttributes(ctx, c, "test-id", "test-id", &conversations.ParticipantAttributes{})
		if err != nil {
			t.Fatalf("PatchConversationsCallParticipantAttributes failed: %v", err)
		}
	})
	t.Run("PatchConversationsCallParticipantCommunication", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/communications/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsCallParticipantCommunication(ctx, c, "test-id", "test-id", "test-id", &conversations.MediaParticipantRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsCallParticipantCommunication failed: %v", err)
		}
	})
	t.Run("PatchConversationsCallParticipantCommunicationPostflowaction", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/communications/test-id/postflowaction"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PatchConversationsCallParticipantCommunicationPostflowaction(ctx, c, "test-id", "test-id", "test-id", &conversations.MandatoryPostCallActionInput{})
		if err != nil {
			t.Fatalf("PatchConversationsCallParticipantCommunicationPostflowaction failed: %v", err)
		}
	})
	t.Run("PatchConversationsCallParticipantConsult", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/consult"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsCallParticipantConsult(ctx, c, "test-id", "test-id", &conversations.ConsultTransferUpdate{})
		if err != nil {
			t.Fatalf("PatchConversationsCallParticipantConsult failed: %v", err)
		}
	})
	t.Run("PatchConversationsCallParticipantUserUserId", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/user/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PatchConversationsCallParticipantUserUserId(ctx, c, "test-id", "test-id", "test-id", &conversations.MediaParticipantRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsCallParticipantUserUserId failed: %v", err)
		}
	})
	t.Run("PatchConversationsCallback", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/callbacks/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsCallback(ctx, c, "test-id", &conversations.Conversation{})
		if err != nil {
			t.Fatalf("PatchConversationsCallback failed: %v", err)
		}
	})
	t.Run("PatchConversationsCallbackParticipant", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/callbacks/test-id/participants/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PatchConversationsCallbackParticipant(ctx, c, "test-id", "test-id", &conversations.MediaParticipantRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsCallbackParticipant failed: %v", err)
		}
	})
	t.Run("PatchConversationsCallbackParticipantAttributes", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/callbacks/test-id/participants/test-id/attributes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsCallbackParticipantAttributes(ctx, c, "test-id", "test-id", &conversations.ParticipantAttributes{})
		if err != nil {
			t.Fatalf("PatchConversationsCallbackParticipantAttributes failed: %v", err)
		}
	})
	t.Run("PatchConversationsCallbackParticipantCommunication", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/callbacks/test-id/participants/test-id/communications/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsCallbackParticipantCommunication(ctx, c, "test-id", "test-id", "test-id", &conversations.MediaParticipantRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsCallbackParticipantCommunication failed: %v", err)
		}
	})
	t.Run("PatchConversationsCallbacks", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/callbacks"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsCallbacks(ctx, c, &conversations.PatchCallbackRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsCallbacks failed: %v", err)
		}
	})
	t.Run("PatchConversationsCobrowsesession", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/cobrowsesessions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsCobrowsesession(ctx, c, "test-id", &conversations.Conversation{})
		if err != nil {
			t.Fatalf("PatchConversationsCobrowsesession failed: %v", err)
		}
	})
	t.Run("PatchConversationsCobrowsesessionParticipant", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/cobrowsesessions/test-id/participants/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PatchConversationsCobrowsesessionParticipant(ctx, c, "test-id", "test-id", &conversations.MediaParticipantRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsCobrowsesessionParticipant failed: %v", err)
		}
	})
	t.Run("PatchConversationsCobrowsesessionParticipantAttributes", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/cobrowsesessions/test-id/participants/test-id/attributes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsCobrowsesessionParticipantAttributes(ctx, c, "test-id", "test-id", &conversations.ParticipantAttributes{})
		if err != nil {
			t.Fatalf("PatchConversationsCobrowsesessionParticipantAttributes failed: %v", err)
		}
	})
	t.Run("PatchConversationsCobrowsesessionParticipantCommunication", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/cobrowsesessions/test-id/participants/test-id/communications/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsCobrowsesessionParticipantCommunication(ctx, c, "test-id", "test-id", "test-id", &conversations.MediaParticipantRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsCobrowsesessionParticipantCommunication failed: %v", err)
		}
	})
	t.Run("PatchConversationsEmail", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/emails/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsEmail(ctx, c, "test-id", &conversations.Conversation{})
		if err != nil {
			t.Fatalf("PatchConversationsEmail failed: %v", err)
		}
	})
	t.Run("PatchConversationsEmailDraft", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/emails/test-id/draft"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsEmailDraft(ctx, c, "test-id", &conversations.PatchDraftRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsEmailDraft failed: %v", err)
		}
	})
	t.Run("PatchConversationsEmailMessagesDraft", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/emails/test-id/messages/draft"
		wantQuery = map[string]string{"autoFill": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsEmailMessagesDraft(ctx, c, "test-id", &conversations.DraftManipulationRequest{}, &conversations.PatchConversationsEmailMessagesDraftOptions{AutoFill: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PatchConversationsEmailMessagesDraft failed: %v", err)
		}
	})
	t.Run("PatchConversationsEmailParticipant", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/emails/test-id/participants/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PatchConversationsEmailParticipant(ctx, c, "test-id", "test-id", &conversations.MediaParticipantRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsEmailParticipant failed: %v", err)
		}
	})
	t.Run("PatchConversationsEmailParticipantAttributes", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/emails/test-id/participants/test-id/attributes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsEmailParticipantAttributes(ctx, c, "test-id", "test-id", &conversations.ParticipantAttributes{})
		if err != nil {
			t.Fatalf("PatchConversationsEmailParticipantAttributes failed: %v", err)
		}
	})
	t.Run("PatchConversationsEmailParticipantCommunication", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/emails/test-id/participants/test-id/communications/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsEmailParticipantCommunication(ctx, c, "test-id", "test-id", "test-id", &conversations.MediaParticipantRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsEmailParticipantCommunication failed: %v", err)
		}
	})
	t.Run("PatchConversationsEmailParticipantParkingstate", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/emails/test-id/participants/test-id/parkingstate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PatchConversationsEmailParticipantParkingstate(ctx, c, "test-id", "test-id", &conversations.ParkingStateRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsEmailParticipantParkingstate failed: %v", err)
		}
	})
	t.Run("PatchConversationsMessage", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/messages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsMessage(ctx, c, "test-id", &conversations.Conversation{})
		if err != nil {
			t.Fatalf("PatchConversationsMessage failed: %v", err)
		}
	})
	t.Run("PatchConversationsMessageParticipant", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/messages/test-id/participants/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PatchConversationsMessageParticipant(ctx, c, "test-id", "test-id", &conversations.MediaParticipantRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsMessageParticipant failed: %v", err)
		}
	})
	t.Run("PatchConversationsMessageParticipantAttributes", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/messages/test-id/participants/test-id/attributes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsMessageParticipantAttributes(ctx, c, "test-id", "test-id", &conversations.ParticipantAttributes{})
		if err != nil {
			t.Fatalf("PatchConversationsMessageParticipantAttributes failed: %v", err)
		}
	})
	t.Run("PatchConversationsMessageParticipantCommunication", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/messages/test-id/participants/test-id/communications/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsMessageParticipantCommunication(ctx, c, "test-id", "test-id", "test-id", &conversations.MediaParticipantRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsMessageParticipantCommunication failed: %v", err)
		}
	})
	t.Run("PatchConversationsMessageParticipantParkingstate", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/messages/test-id/participants/test-id/parkingstate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PatchConversationsMessageParticipantParkingstate(ctx, c, "test-id", "test-id", &conversations.ParkingStateRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsMessageParticipantParkingstate failed: %v", err)
		}
	})
	t.Run("PatchConversationsMessagingIntegrationsAppleIntegrationId", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/messaging/integrations/apple/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsMessagingIntegrationsAppleIntegrationId(ctx, c, "test-id", &conversations.AppleIntegrationUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsMessagingIntegrationsAppleIntegrationId failed: %v", err)
		}
	})
	t.Run("PatchConversationsMessagingIntegrationsFacebookIntegrationId", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/messaging/integrations/facebook/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsMessagingIntegrationsFacebookIntegrationId(ctx, c, "test-id", &conversations.FacebookIntegrationUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsMessagingIntegrationsFacebookIntegrationId failed: %v", err)
		}
	})
	t.Run("PatchConversationsMessagingIntegrationsInstagramIntegrationId", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/messaging/integrations/instagram/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsMessagingIntegrationsInstagramIntegrationId(ctx, c, "test-id", &conversations.InstagramIntegrationUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsMessagingIntegrationsInstagramIntegrationId failed: %v", err)
		}
	})
	t.Run("PatchConversationsMessagingIntegrationsOpenIntegrationId", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/messaging/integrations/open/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsMessagingIntegrationsOpenIntegrationId(ctx, c, "test-id", &conversations.OpenIntegrationUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsMessagingIntegrationsOpenIntegrationId failed: %v", err)
		}
	})
	t.Run("PatchConversationsMessagingIntegrationsTwitterIntegrationId", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/messaging/integrations/twitter/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsMessagingIntegrationsTwitterIntegrationId(ctx, c, "test-id", &conversations.TwitterIntegrationUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsMessagingIntegrationsTwitterIntegrationId failed: %v", err)
		}
	})
	t.Run("PatchConversationsMessagingIntegrationsWhatsappEmbeddedsignupIntegrationId", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/messaging/integrations/whatsapp/embeddedsignup/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsMessagingIntegrationsWhatsappEmbeddedsignupIntegrationId(ctx, c, "test-id", &conversations.WhatsAppEmbeddedSignupIntegrationActivationRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsMessagingIntegrationsWhatsappEmbeddedsignupIntegrationId failed: %v", err)
		}
	})
	t.Run("PatchConversationsMessagingIntegrationsWhatsappIntegrationId", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/messaging/integrations/whatsapp/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsMessagingIntegrationsWhatsappIntegrationId(ctx, c, "test-id", &conversations.WhatsAppIntegrationUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsMessagingIntegrationsWhatsappIntegrationId failed: %v", err)
		}
	})
	t.Run("PatchConversationsMessagingSetting", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/messaging/settings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsMessagingSetting(ctx, c, "test-id", &conversations.MessagingSettingPatchRequest{})
		if err != nil {
			t.Fatalf("PatchConversationsMessagingSetting failed: %v", err)
		}
	})
	t.Run("PatchConversationsMessagingSupportedcontentSupportedContentId", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/messaging/supportedcontent/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PatchConversationsMessagingSupportedcontentSupportedContentId(ctx, c, "test-id", &conversations.SupportedContent{})
		if err != nil {
			t.Fatalf("PatchConversationsMessagingSupportedcontentSupportedContentId failed: %v", err)
		}
	})
	t.Run("PatchConversationsSettings", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/conversations/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PatchConversationsSettings(ctx, c, &conversations.Settings{})
		if err != nil {
			t.Fatalf("PatchConversationsSettings failed: %v", err)
		}
	})
	t.Run("PostConversationAssign", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/assign"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := conversations.PostConversationAssign(ctx, c, "test-id", &conversations.ConversationUser{})
		if err != nil {
			t.Fatalf("PostConversationAssign failed: %v", err)
		}
	})
	t.Run("PostConversationBarge", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/barge"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationBarge(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostConversationBarge failed: %v", err)
		}
	})
	t.Run("PostConversationCobrowse", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/cobrowse"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationCobrowse(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostConversationCobrowse failed: %v", err)
		}
	})
	t.Run("PostConversationCommunicationAgentchecklist", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/communications/test-id/agentchecklists/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationCommunicationAgentchecklist(ctx, c, "test-id", "test-id", "test-id", &conversations.ChecklistActivationPayload{})
		if err != nil {
			t.Fatalf("PostConversationCommunicationAgentchecklist failed: %v", err)
		}
	})
	t.Run("PostConversationCommunicationAgentchecklistAgentaction", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/communications/test-id/agentchecklists/test-id/agentaction"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationCommunicationAgentchecklistAgentaction(ctx, c, "test-id", "test-id", "test-id", &conversations.AgentActionPayload{})
		if err != nil {
			t.Fatalf("PostConversationCommunicationAgentchecklistAgentaction failed: %v", err)
		}
	})
	t.Run("PostConversationCommunicationAgentchecklistJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/communications/test-id/agentchecklists/test-id/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationCommunicationAgentchecklistJobs(ctx, c, "test-id", "test-id", "test-id", &conversations.ChecklistInferenceJobPayload{})
		if err != nil {
			t.Fatalf("PostConversationCommunicationAgentchecklistJobs failed: %v", err)
		}
	})
	t.Run("PostConversationCommunicationAgentchecklistsFinalize", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/communications/test-id/agentchecklists/finalize"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationCommunicationAgentchecklistsFinalize(ctx, c, "test-id", "test-id", &conversations.ChecklistFinalizePayload{})
		if err != nil {
			t.Fatalf("PostConversationCommunicationAgentchecklistsFinalize failed: %v", err)
		}
	})
	t.Run("PostConversationCommunicationInternalmessages", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/communications/test-id/internalmessages"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationCommunicationInternalmessages(ctx, c, "test-id", "test-id", &conversations.InternalMessageRequest{})
		if err != nil {
			t.Fatalf("PostConversationCommunicationInternalmessages failed: %v", err)
		}
	})
	t.Run("PostConversationDisconnect", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/disconnect"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := conversations.PostConversationDisconnect(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostConversationDisconnect failed: %v", err)
		}
	})
	t.Run("PostConversationParticipantCallbacks", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/participants/test-id/callbacks"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationParticipantCallbacks(ctx, c, "test-id", "test-id", &conversations.CreateCallbackOnConversationCommand{})
		if err != nil {
			t.Fatalf("PostConversationParticipantCallbacks failed: %v", err)
		}
	})
	t.Run("PostConversationParticipantDigits", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/participants/test-id/digits"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationParticipantDigits(ctx, c, "test-id", "test-id", &conversations.Digits{})
		if err != nil {
			t.Fatalf("PostConversationParticipantDigits failed: %v", err)
		}
	})
	t.Run("PostConversationParticipantInternalmessagesUsersCommunications", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/participants/test-id/internalmessages/users/communications"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationParticipantInternalmessagesUsersCommunications(ctx, c, "test-id", "test-id", &conversations.MessagingConferWithUserRequest{})
		if err != nil {
			t.Fatalf("PostConversationParticipantInternalmessagesUsersCommunications failed: %v", err)
		}
	})
	t.Run("PostConversationParticipantReplace", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/participants/test-id/replace"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationParticipantReplace(ctx, c, "test-id", "test-id", &conversations.TransferRequest{})
		if err != nil {
			t.Fatalf("PostConversationParticipantReplace failed: %v", err)
		}
	})
	t.Run("PostConversationParticipantReplaceAgent", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/participants/test-id/replace/agent"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationParticipantReplaceAgent(ctx, c, "test-id", "test-id", &conversations.TransferToAgentRequest{})
		if err != nil {
			t.Fatalf("PostConversationParticipantReplaceAgent failed: %v", err)
		}
	})
	t.Run("PostConversationParticipantReplaceContactExternal", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/participants/test-id/replace/contact/external"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationParticipantReplaceContactExternal(ctx, c, "test-id", "test-id", &conversations.TransferToExternalContactRequest{})
		if err != nil {
			t.Fatalf("PostConversationParticipantReplaceContactExternal failed: %v", err)
		}
	})
	t.Run("PostConversationParticipantReplaceExternal", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/participants/test-id/replace/external"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationParticipantReplaceExternal(ctx, c, "test-id", "test-id", &conversations.TransferToExternalRequest{})
		if err != nil {
			t.Fatalf("PostConversationParticipantReplaceExternal failed: %v", err)
		}
	})
	t.Run("PostConversationParticipantReplaceQueue", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/participants/test-id/replace/queue"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationParticipantReplaceQueue(ctx, c, "test-id", "test-id", &conversations.TransferToQueueRequest{})
		if err != nil {
			t.Fatalf("PostConversationParticipantReplaceQueue failed: %v", err)
		}
	})
	t.Run("PostConversationParticipantSecureivrsessions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/participants/test-id/secureivrsessions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationParticipantSecureivrsessions(ctx, c, "test-id", "test-id", &conversations.CreateSecureSession{})
		if err != nil {
			t.Fatalf("PostConversationParticipantSecureivrsessions failed: %v", err)
		}
	})
	t.Run("PostConversationParticipantTransfer", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/participants/test-id/transfer"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationParticipantTransfer(ctx, c, "test-id", "test-id", &conversations.TransferToAddressRequest{})
		if err != nil {
			t.Fatalf("PostConversationParticipantTransfer failed: %v", err)
		}
	})
	t.Run("PostConversationSuggestionEngagement", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/suggestions/test-id/engagement"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationSuggestionEngagement(ctx, c, "test-id", "test-id", &conversations.SuggestionEngagement{})
		if err != nil {
			t.Fatalf("PostConversationSuggestionEngagement failed: %v", err)
		}
	})
	t.Run("PostConversationSuggestionsFeedback", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/suggestions/feedback"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationSuggestionsFeedback(ctx, c, "test-id", &conversations.Feedback{})
		if err != nil {
			t.Fatalf("PostConversationSuggestionsFeedback failed: %v", err)
		}
	})
	t.Run("PostConversationSummaryFeedback", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/test-id/summaries/test-id/feedback"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationSummaryFeedback(ctx, c, "test-id", "test-id", &conversations.FeedbackAddRequest{})
		if err != nil {
			t.Fatalf("PostConversationSummaryFeedback failed: %v", err)
		}
	})
	t.Run("PostConversationsCall", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/calls/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsCall(ctx, c, "test-id", &conversations.CallCommand{})
		if err != nil {
			t.Fatalf("PostConversationsCall failed: %v", err)
		}
	})
	t.Run("PostConversationsCallParticipantBarge", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/barge"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationsCallParticipantBarge(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("PostConversationsCallParticipantBarge failed: %v", err)
		}
	})
	t.Run("PostConversationsCallParticipantCoach", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/coach"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationsCallParticipantCoach(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("PostConversationsCallParticipantCoach failed: %v", err)
		}
	})
	t.Run("PostConversationsCallParticipantCommunicationSummaries", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/communications/test-id/summaries"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsCallParticipantCommunicationSummaries(ctx, c, "test-id", "test-id", "test-id", &conversations.OnDemandConversationSummaryRequest{})
		if err != nil {
			t.Fatalf("PostConversationsCallParticipantCommunicationSummaries failed: %v", err)
		}
	})
	t.Run("PostConversationsCallParticipantCommunicationWrapup", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/communications/test-id/wrapup"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationsCallParticipantCommunicationWrapup(ctx, c, "test-id", "test-id", "test-id", &conversations.WrapupInput{})
		if err != nil {
			t.Fatalf("PostConversationsCallParticipantCommunicationWrapup failed: %v", err)
		}
	})
	t.Run("PostConversationsCallParticipantConsult", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/consult"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsCallParticipantConsult(ctx, c, "test-id", "test-id", &conversations.ConsultTransfer{})
		if err != nil {
			t.Fatalf("PostConversationsCallParticipantConsult failed: %v", err)
		}
	})
	t.Run("PostConversationsCallParticipantConsultAgent", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/consult/agent"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsCallParticipantConsultAgent(ctx, c, "test-id", "test-id", &conversations.ConsultTransferToAgent{})
		if err != nil {
			t.Fatalf("PostConversationsCallParticipantConsultAgent failed: %v", err)
		}
	})
	t.Run("PostConversationsCallParticipantConsultContactExternal", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/consult/contact/external"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsCallParticipantConsultContactExternal(ctx, c, "test-id", "test-id", &conversations.ConsultTransferToExternalContact{})
		if err != nil {
			t.Fatalf("PostConversationsCallParticipantConsultContactExternal failed: %v", err)
		}
	})
	t.Run("PostConversationsCallParticipantConsultExternal", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/consult/external"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsCallParticipantConsultExternal(ctx, c, "test-id", "test-id", &conversations.ConsultTransferToExternal{})
		if err != nil {
			t.Fatalf("PostConversationsCallParticipantConsultExternal failed: %v", err)
		}
	})
	t.Run("PostConversationsCallParticipantConsultQueue", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/consult/queue"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsCallParticipantConsultQueue(ctx, c, "test-id", "test-id", &conversations.ConsultTransferToQueue{})
		if err != nil {
			t.Fatalf("PostConversationsCallParticipantConsultQueue failed: %v", err)
		}
	})
	t.Run("PostConversationsCallParticipantMonitor", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/monitor"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationsCallParticipantMonitor(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("PostConversationsCallParticipantMonitor failed: %v", err)
		}
	})
	t.Run("PostConversationsCallParticipantReplace", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/replace"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationsCallParticipantReplace(ctx, c, "test-id", "test-id", &conversations.TransferRequest{})
		if err != nil {
			t.Fatalf("PostConversationsCallParticipantReplace failed: %v", err)
		}
	})
	t.Run("PostConversationsCallParticipantSnippetRecord", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/snippet/record"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := conversations.PostConversationsCallParticipantSnippetRecord(ctx, c, "test-id", "test-id", &conversations.SnippetRecordingRequest{})
		if err != nil {
			t.Fatalf("PostConversationsCallParticipantSnippetRecord failed: %v", err)
		}
	})
	t.Run("PostConversationsCallParticipantVoiceConsult", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/voice/consult"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsCallParticipantVoiceConsult(ctx, c, "test-id", "test-id", &conversations.ConsultTransferToAddress{})
		if err != nil {
			t.Fatalf("PostConversationsCallParticipantVoiceConsult failed: %v", err)
		}
	})
	t.Run("PostConversationsCallParticipants", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/calls/test-id/participants"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsCallParticipants(ctx, c, "test-id", &conversations.Conversation{})
		if err != nil {
			t.Fatalf("PostConversationsCallParticipants failed: %v", err)
		}
	})
	t.Run("PostConversationsCallParticipantsUserUserId", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/calls/test-id/participants/user/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsCallParticipantsUserUserId(ctx, c, "test-id", "test-id", &conversations.Conversation{})
		if err != nil {
			t.Fatalf("PostConversationsCallParticipantsUserUserId failed: %v", err)
		}
	})
	t.Run("PostConversationsCallbackParticipantCommunicationWrapup", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/callbacks/test-id/participants/test-id/communications/test-id/wrapup"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationsCallbackParticipantCommunicationWrapup(ctx, c, "test-id", "test-id", "test-id", &conversations.WrapupInput{})
		if err != nil {
			t.Fatalf("PostConversationsCallbackParticipantCommunicationWrapup failed: %v", err)
		}
	})
	t.Run("PostConversationsCallbackParticipantReplace", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/callbacks/test-id/participants/test-id/replace"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationsCallbackParticipantReplace(ctx, c, "test-id", "test-id", &conversations.TransferRequest{})
		if err != nil {
			t.Fatalf("PostConversationsCallbackParticipantReplace failed: %v", err)
		}
	})
	t.Run("PostConversationsCallbacks", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/callbacks"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsCallbacks(ctx, c, &conversations.CreateCallbackCommand{})
		if err != nil {
			t.Fatalf("PostConversationsCallbacks failed: %v", err)
		}
	})
	t.Run("PostConversationsCallbacksBulkDisconnect", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/callbacks/bulk/disconnect"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationsCallbacksBulkDisconnect(ctx, c, &conversations.BulkCallbackDisconnectRequest{})
		if err != nil {
			t.Fatalf("PostConversationsCallbacksBulkDisconnect failed: %v", err)
		}
	})
	t.Run("PostConversationsCallbacksBulkUpdate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/callbacks/bulk/update"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsCallbacksBulkUpdate(ctx, c, &conversations.BulkCallbackPatchRequest{})
		if err != nil {
			t.Fatalf("PostConversationsCallbacksBulkUpdate failed: %v", err)
		}
	})
	t.Run("PostConversationsCalls", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/calls"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsCalls(ctx, c, &conversations.CreateCallRequest{})
		if err != nil {
			t.Fatalf("PostConversationsCalls failed: %v", err)
		}
	})
	t.Run("PostConversationsCallsUserUserId", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/calls/user/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsCallsUserUserId(ctx, c, "test-id", &conversations.CreateCallRequest{})
		if err != nil {
			t.Fatalf("PostConversationsCallsUserUserId failed: %v", err)
		}
	})
	t.Run("PostConversationsCobrowsesessionParticipantCommunicationWrapup", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/cobrowsesessions/test-id/participants/test-id/communications/test-id/wrapup"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationsCobrowsesessionParticipantCommunicationWrapup(ctx, c, "test-id", "test-id", "test-id", &conversations.WrapupInput{})
		if err != nil {
			t.Fatalf("PostConversationsCobrowsesessionParticipantCommunicationWrapup failed: %v", err)
		}
	})
	t.Run("PostConversationsCobrowsesessionParticipantReplace", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/cobrowsesessions/test-id/participants/test-id/replace"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationsCobrowsesessionParticipantReplace(ctx, c, "test-id", "test-id", &conversations.TransferRequest{})
		if err != nil {
			t.Fatalf("PostConversationsCobrowsesessionParticipantReplace failed: %v", err)
		}
	})
	t.Run("PostConversationsCustomattributesSchemas", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/customattributes/schemas"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsCustomattributesSchemas(ctx, c, &conversations.ConversationJsonSchemaRequest{})
		if err != nil {
			t.Fatalf("PostConversationsCustomattributesSchemas failed: %v", err)
		}
	})
	t.Run("PostConversationsCustomattributesSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/customattributes/search"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsCustomattributesSearch(ctx, c, &conversations.ConversationCustomAttributesSearchRequest{})
		if err != nil {
			t.Fatalf("PostConversationsCustomattributesSearch failed: %v", err)
		}
	})
	t.Run("PostConversationsEmailDraft", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/emails/test-id/draft"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsEmailDraft(ctx, c, "test-id", &conversations.CreateDraftRequest{})
		if err != nil {
			t.Fatalf("PostConversationsEmailDraft failed: %v", err)
		}
	})
	t.Run("PostConversationsEmailInboundmessages", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/emails/test-id/inboundmessages"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsEmailInboundmessages(ctx, c, "test-id", &conversations.InboundMessageRequest{})
		if err != nil {
			t.Fatalf("PostConversationsEmailInboundmessages failed: %v", err)
		}
	})
	t.Run("PostConversationsEmailMessages", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/emails/test-id/messages"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsEmailMessages(ctx, c, "test-id", &conversations.EmailMessage{})
		if err != nil {
			t.Fatalf("PostConversationsEmailMessages failed: %v", err)
		}
	})
	t.Run("PostConversationsEmailMessagesDraftAttachmentsCopy", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/emails/test-id/messages/draft/attachments/copy"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsEmailMessagesDraftAttachmentsCopy(ctx, c, "test-id", &conversations.CopyAttachmentsRequest{})
		if err != nil {
			t.Fatalf("PostConversationsEmailMessagesDraftAttachmentsCopy failed: %v", err)
		}
	})
	t.Run("PostConversationsEmailMessagesDraftAttachmentsUploads", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/emails/test-id/messages/draft/attachments/uploads"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsEmailMessagesDraftAttachmentsUploads(ctx, c, "test-id", &conversations.UploadAttachmentRequest{})
		if err != nil {
			t.Fatalf("PostConversationsEmailMessagesDraftAttachmentsUploads failed: %v", err)
		}
	})
	t.Run("PostConversationsEmailParticipantCommunicationWrapup", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/emails/test-id/participants/test-id/communications/test-id/wrapup"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationsEmailParticipantCommunicationWrapup(ctx, c, "test-id", "test-id", "test-id", &conversations.WrapupInput{})
		if err != nil {
			t.Fatalf("PostConversationsEmailParticipantCommunicationWrapup failed: %v", err)
		}
	})
	t.Run("PostConversationsEmailParticipantReplace", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/emails/test-id/participants/test-id/replace"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationsEmailParticipantReplace(ctx, c, "test-id", "test-id", &conversations.TransferRequest{})
		if err != nil {
			t.Fatalf("PostConversationsEmailParticipantReplace failed: %v", err)
		}
	})
	t.Run("PostConversationsEmailReconnect", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/emails/test-id/reconnect"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationsEmailReconnect(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostConversationsEmailReconnect failed: %v", err)
		}
	})
	t.Run("PostConversationsEmails", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/emails"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsEmails(ctx, c, &conversations.CreateEmailRequest{})
		if err != nil {
			t.Fatalf("PostConversationsEmails failed: %v", err)
		}
	})
	t.Run("PostConversationsEmailsAgentless", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/emails/agentless"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsEmailsAgentless(ctx, c, &conversations.AgentlessEmailSendRequestDto{})
		if err != nil {
			t.Fatalf("PostConversationsEmailsAgentless failed: %v", err)
		}
	})
	t.Run("PostConversationsFaxes", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/faxes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsFaxes(ctx, c, &conversations.FaxSendRequest{})
		if err != nil {
			t.Fatalf("PostConversationsFaxes failed: %v", err)
		}
	})
	t.Run("PostConversationsKeyconfigurations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/keyconfigurations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsKeyconfigurations(ctx, c, &conversations.ConversationEncryptionConfiguration{})
		if err != nil {
			t.Fatalf("PostConversationsKeyconfigurations failed: %v", err)
		}
	})
	t.Run("PostConversationsKeyconfigurationsValidate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/keyconfigurations/validate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsKeyconfigurationsValidate(ctx, c, &conversations.ConversationEncryptionConfiguration{})
		if err != nil {
			t.Fatalf("PostConversationsKeyconfigurationsValidate failed: %v", err)
		}
	})
	t.Run("PostConversationsMessageCommunicationMessages", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messages/test-id/communications/test-id/messages"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsMessageCommunicationMessages(ctx, c, "test-id", "test-id", &conversations.AdditionalMessage{})
		if err != nil {
			t.Fatalf("PostConversationsMessageCommunicationMessages failed: %v", err)
		}
	})
	t.Run("PostConversationsMessageCommunicationMessagesMediaUploads", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messages/test-id/communications/test-id/messages/media/uploads"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsMessageCommunicationMessagesMediaUploads(ctx, c, "test-id", "test-id", &conversations.UploadMediaRequest{})
		if err != nil {
			t.Fatalf("PostConversationsMessageCommunicationMessagesMediaUploads failed: %v", err)
		}
	})
	t.Run("PostConversationsMessageCommunicationSocialmediaMessages", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messages/test-id/communications/test-id/socialmedia/messages"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsMessageCommunicationSocialmediaMessages(ctx, c, "test-id", "test-id", &conversations.AdditionalSocialMediaMessage{})
		if err != nil {
			t.Fatalf("PostConversationsMessageCommunicationSocialmediaMessages failed: %v", err)
		}
	})
	t.Run("PostConversationsMessageCommunicationTyping", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messages/test-id/communications/test-id/typing"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationsMessageCommunicationTyping(ctx, c, "test-id", "test-id", &conversations.MessageTypingEventRequest{})
		if err != nil {
			t.Fatalf("PostConversationsMessageCommunicationTyping failed: %v", err)
		}
	})
	t.Run("PostConversationsMessageInboundOpenEvent", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messages/test-id/inbound/open/event"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsMessageInboundOpenEvent(ctx, c, "test-id", &conversations.OpenInboundNormalizedEvent{})
		if err != nil {
			t.Fatalf("PostConversationsMessageInboundOpenEvent failed: %v", err)
		}
	})
	t.Run("PostConversationsMessageInboundOpenMessage", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messages/test-id/inbound/open/message"
		wantQuery = map[string]string{"prefetchConversationId": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsMessageInboundOpenMessage(ctx, c, "test-id", &conversations.OpenInboundNormalizedMessage{}, &conversations.PostConversationsMessageInboundOpenMessageOptions{PrefetchConversationId: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostConversationsMessageInboundOpenMessage failed: %v", err)
		}
	})
	t.Run("PostConversationsMessageInboundOpenReceipt", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messages/test-id/inbound/open/receipt"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsMessageInboundOpenReceipt(ctx, c, "test-id", &conversations.OpenInboundNormalizedReceipt{})
		if err != nil {
			t.Fatalf("PostConversationsMessageInboundOpenReceipt failed: %v", err)
		}
	})
	t.Run("PostConversationsMessageInboundOpenStructuredResponse", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messages/test-id/inbound/open/structured/response"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsMessageInboundOpenStructuredResponse(ctx, c, "test-id", &conversations.OpenInboundStructuredResponseMessage{})
		if err != nil {
			t.Fatalf("PostConversationsMessageInboundOpenStructuredResponse failed: %v", err)
		}
	})
	t.Run("PostConversationsMessageMessagesBulk", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messages/test-id/messages/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsMessageMessagesBulk(ctx, c, "test-id", []string{"test"})
		if err != nil {
			t.Fatalf("PostConversationsMessageMessagesBulk failed: %v", err)
		}
	})
	t.Run("PostConversationsMessageParticipantCommunicationSummaries", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messages/test-id/participants/test-id/communications/test-id/summaries"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsMessageParticipantCommunicationSummaries(ctx, c, "test-id", "test-id", "test-id", &conversations.OnDemandConversationSummaryRequest{})
		if err != nil {
			t.Fatalf("PostConversationsMessageParticipantCommunicationSummaries failed: %v", err)
		}
	})
	t.Run("PostConversationsMessageParticipantCommunicationWrapup", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messages/test-id/participants/test-id/communications/test-id/wrapup"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationsMessageParticipantCommunicationWrapup(ctx, c, "test-id", "test-id", "test-id", &conversations.WrapupInput{})
		if err != nil {
			t.Fatalf("PostConversationsMessageParticipantCommunicationWrapup failed: %v", err)
		}
	})
	t.Run("PostConversationsMessageParticipantMonitor", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messages/test-id/participants/test-id/monitor"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationsMessageParticipantMonitor(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("PostConversationsMessageParticipantMonitor failed: %v", err)
		}
	})
	t.Run("PostConversationsMessageParticipantReplace", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messages/test-id/participants/test-id/replace"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationsMessageParticipantReplace(ctx, c, "test-id", "test-id", &conversations.TransferRequest{})
		if err != nil {
			t.Fatalf("PostConversationsMessageParticipantReplace failed: %v", err)
		}
	})
	t.Run("PostConversationsMessageParticipantTakeover", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messages/test-id/participants/test-id/takeover"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationsMessageParticipantTakeover(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("PostConversationsMessageParticipantTakeover failed: %v", err)
		}
	})
	t.Run("PostConversationsMessages", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messages"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsMessages(ctx, c, &conversations.CreateOutboundMessagingConversationRequest{})
		if err != nil {
			t.Fatalf("PostConversationsMessages failed: %v", err)
		}
	})
	t.Run("PostConversationsMessagesAgentless", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messages/agentless"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsMessagesAgentless(ctx, c, &conversations.SendAgentlessOutboundMessageRequest{})
		if err != nil {
			t.Fatalf("PostConversationsMessagesAgentless failed: %v", err)
		}
	})
	t.Run("PostConversationsMessagesInboundOpen", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messages/inbound/open"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsMessagesInboundOpen(ctx, c, &conversations.OpenNormalizedMessage{})
		if err != nil {
			t.Fatalf("PostConversationsMessagesInboundOpen failed: %v", err)
		}
	})
	t.Run("PostConversationsMessagingIntegrationsApple", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messaging/integrations/apple"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsMessagingIntegrationsApple(ctx, c, &conversations.AppleIntegrationRequest{})
		if err != nil {
			t.Fatalf("PostConversationsMessagingIntegrationsApple failed: %v", err)
		}
	})
	t.Run("PostConversationsMessagingIntegrationsFacebook", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messaging/integrations/facebook"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsMessagingIntegrationsFacebook(ctx, c, &conversations.FacebookIntegrationRequest{})
		if err != nil {
			t.Fatalf("PostConversationsMessagingIntegrationsFacebook failed: %v", err)
		}
	})
	t.Run("PostConversationsMessagingIntegrationsInstagram", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messaging/integrations/instagram"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsMessagingIntegrationsInstagram(ctx, c, &conversations.InstagramIntegrationRequest{})
		if err != nil {
			t.Fatalf("PostConversationsMessagingIntegrationsInstagram failed: %v", err)
		}
	})
	t.Run("PostConversationsMessagingIntegrationsOpen", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messaging/integrations/open"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsMessagingIntegrationsOpen(ctx, c, &conversations.OpenIntegrationRequest{})
		if err != nil {
			t.Fatalf("PostConversationsMessagingIntegrationsOpen failed: %v", err)
		}
	})
	t.Run("PostConversationsMessagingIntegrationsTwitter", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messaging/integrations/twitter"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsMessagingIntegrationsTwitter(ctx, c, &conversations.TwitterIntegrationRequest{})
		if err != nil {
			t.Fatalf("PostConversationsMessagingIntegrationsTwitter failed: %v", err)
		}
	})
	t.Run("PostConversationsMessagingIntegrationsWhatsapp", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messaging/integrations/whatsapp"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsMessagingIntegrationsWhatsapp(ctx, c, &conversations.WhatsAppIntegrationRequest{})
		if err != nil {
			t.Fatalf("PostConversationsMessagingIntegrationsWhatsapp failed: %v", err)
		}
	})
	t.Run("PostConversationsMessagingIntegrationsWhatsappEmbeddedsignup", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messaging/integrations/whatsapp/embeddedsignup"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsMessagingIntegrationsWhatsappEmbeddedsignup(ctx, c, &conversations.WhatsAppEmbeddedSignupIntegrationRequest{})
		if err != nil {
			t.Fatalf("PostConversationsMessagingIntegrationsWhatsappEmbeddedsignup failed: %v", err)
		}
	})
	t.Run("PostConversationsMessagingSettings", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messaging/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsMessagingSettings(ctx, c, &conversations.MessagingSettingRequest{})
		if err != nil {
			t.Fatalf("PostConversationsMessagingSettings failed: %v", err)
		}
	})
	t.Run("PostConversationsMessagingSupportedcontent", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/messaging/supportedcontent"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsMessagingSupportedcontent(ctx, c, &conversations.SupportedContent{})
		if err != nil {
			t.Fatalf("PostConversationsMessagingSupportedcontent failed: %v", err)
		}
	})
	t.Run("PostConversationsParticipantsAttributesSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/participants/attributes/search"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsParticipantsAttributesSearch(ctx, c, &conversations.ConversationParticipantSearchRequest{})
		if err != nil {
			t.Fatalf("PostConversationsParticipantsAttributesSearch failed: %v", err)
		}
	})
	t.Run("PostConversationsScreenshareParticipantCommunicationWrapup", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/screenshares/test-id/participants/test-id/communications/test-id/wrapup"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationsScreenshareParticipantCommunicationWrapup(ctx, c, "test-id", "test-id", "test-id", &conversations.WrapupInput{})
		if err != nil {
			t.Fatalf("PostConversationsScreenshareParticipantCommunicationWrapup failed: %v", err)
		}
	})
	t.Run("PostConversationsSocialParticipantCommunicationWrapup", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/socials/test-id/participants/test-id/communications/test-id/wrapup"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationsSocialParticipantCommunicationWrapup(ctx, c, "test-id", "test-id", "test-id", &conversations.WrapupInput{})
		if err != nil {
			t.Fatalf("PostConversationsSocialParticipantCommunicationWrapup failed: %v", err)
		}
	})
	t.Run("PostConversationsVideoParticipantCommunicationWrapup", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/videos/test-id/participants/test-id/communications/test-id/wrapup"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PostConversationsVideoParticipantCommunicationWrapup(ctx, c, "test-id", "test-id", "test-id", &conversations.WrapupInput{})
		if err != nil {
			t.Fatalf("PostConversationsVideoParticipantCommunicationWrapup failed: %v", err)
		}
	})
	t.Run("PostConversationsVideosMeetings", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/conversations/videos/meetings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PostConversationsVideosMeetings(ctx, c, &conversations.GenerateMeetingIdRequest{})
		if err != nil {
			t.Fatalf("PostConversationsVideosMeetings failed: %v", err)
		}
	})
	t.Run("PutConversationAccessattributes", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/test-id/accessattributes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := conversations.PutConversationAccessattributes(ctx, c, "test-id", &conversations.ConversationAccessAttributesUpdate{})
		if err != nil {
			t.Fatalf("PutConversationAccessattributes failed: %v", err)
		}
	})
	t.Run("PutConversationCustomattributes", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/test-id/customattributes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PutConversationCustomattributes(ctx, c, "test-id", &conversations.CustomAttributesUpdateRequest{})
		if err != nil {
			t.Fatalf("PutConversationCustomattributes failed: %v", err)
		}
	})
	t.Run("PutConversationCustomattributesBulk", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/test-id/customattributes/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PutConversationCustomattributesBulk(ctx, c, "test-id", []*conversations.CustomAttributesUpdateRequest{{}})
		if err != nil {
			t.Fatalf("PutConversationCustomattributesBulk failed: %v", err)
		}
	})
	t.Run("PutConversationParticipantFlaggedreason", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/test-id/participants/test-id/flaggedreason"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := conversations.PutConversationParticipantFlaggedreason(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("PutConversationParticipantFlaggedreason failed: %v", err)
		}
	})
	t.Run("PutConversationSecureattributes", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/test-id/secureattributes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := conversations.PutConversationSecureattributes(ctx, c, "test-id", &conversations.ConversationSecureAttributes{})
		if err != nil {
			t.Fatalf("PutConversationSecureattributes failed: %v", err)
		}
	})
	t.Run("PutConversationTags", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/test-id/tags"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := conversations.PutConversationTags(ctx, c, "test-id", &conversations.ConversationTagsUpdate{})
		if err != nil {
			t.Fatalf("PutConversationTags failed: %v", err)
		}
	})
	t.Run("PutConversationsCallParticipantCommunicationUuidata", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/calls/test-id/participants/test-id/communications/test-id/uuidata"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PutConversationsCallParticipantCommunicationUuidata(ctx, c, "test-id", "test-id", "test-id", &conversations.SetUuiDataRequest{})
		if err != nil {
			t.Fatalf("PutConversationsCallParticipantCommunicationUuidata failed: %v", err)
		}
	})
	t.Run("PutConversationsCallRecordingstate", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/calls/test-id/recordingstate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := conversations.PutConversationsCallRecordingstate(ctx, c, "test-id", &conversations.SetRecordingState{})
		if err != nil {
			t.Fatalf("PutConversationsCallRecordingstate failed: %v", err)
		}
	})
	t.Run("PutConversationsCallbackRecordingstate", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/callbacks/test-id/recordingstate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := conversations.PutConversationsCallbackRecordingstate(ctx, c, "test-id", &conversations.SetRecordingState{})
		if err != nil {
			t.Fatalf("PutConversationsCallbackRecordingstate failed: %v", err)
		}
	})
	t.Run("PutConversationsCobrowsesessionRecordingstate", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/cobrowsesessions/test-id/recordingstate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := conversations.PutConversationsCobrowsesessionRecordingstate(ctx, c, "test-id", &conversations.SetRecordingState{})
		if err != nil {
			t.Fatalf("PutConversationsCobrowsesessionRecordingstate failed: %v", err)
		}
	})
	t.Run("PutConversationsCustomattributesSchema", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/customattributes/schemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PutConversationsCustomattributesSchema(ctx, c, "test-id", &conversations.ConversationSchemaUpdateRequest{})
		if err != nil {
			t.Fatalf("PutConversationsCustomattributesSchema failed: %v", err)
		}
	})
	t.Run("PutConversationsEmailMessagesDraft", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/emails/test-id/messages/draft"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PutConversationsEmailMessagesDraft(ctx, c, "test-id", &conversations.EmailMessage{})
		if err != nil {
			t.Fatalf("PutConversationsEmailMessagesDraft failed: %v", err)
		}
	})
	t.Run("PutConversationsEmailRecordingstate", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/emails/test-id/recordingstate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := conversations.PutConversationsEmailRecordingstate(ctx, c, "test-id", &conversations.SetRecordingState{})
		if err != nil {
			t.Fatalf("PutConversationsEmailRecordingstate failed: %v", err)
		}
	})
	t.Run("PutConversationsKeyconfiguration", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/keyconfigurations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PutConversationsKeyconfiguration(ctx, c, "test-id", &conversations.ConversationEncryptionConfiguration{})
		if err != nil {
			t.Fatalf("PutConversationsKeyconfiguration failed: %v", err)
		}
	})
	t.Run("PutConversationsMessageRecordingstate", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/messages/test-id/recordingstate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := conversations.PutConversationsMessageRecordingstate(ctx, c, "test-id", &conversations.SetRecordingState{})
		if err != nil {
			t.Fatalf("PutConversationsMessageRecordingstate failed: %v", err)
		}
	})
	t.Run("PutConversationsMessagingIdentityresolutionIntegrationsAppleIntegrationId", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/messaging/identityresolution/integrations/apple/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PutConversationsMessagingIdentityresolutionIntegrationsAppleIntegrationId(ctx, c, "test-id", &conversations.AppleIdentityResolutionConfig{})
		if err != nil {
			t.Fatalf("PutConversationsMessagingIdentityresolutionIntegrationsAppleIntegrationId failed: %v", err)
		}
	})
	t.Run("PutConversationsMessagingIdentityresolutionIntegrationsFacebookIntegrationId", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/messaging/identityresolution/integrations/facebook/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PutConversationsMessagingIdentityresolutionIntegrationsFacebookIntegrationId(ctx, c, "test-id", &conversations.FacebookIdentityResolutionConfig{})
		if err != nil {
			t.Fatalf("PutConversationsMessagingIdentityresolutionIntegrationsFacebookIntegrationId failed: %v", err)
		}
	})
	t.Run("PutConversationsMessagingIdentityresolutionIntegrationsInstagramIntegrationId", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/messaging/identityresolution/integrations/instagram/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PutConversationsMessagingIdentityresolutionIntegrationsInstagramIntegrationId(ctx, c, "test-id", &conversations.InstagramIdentityResolutionConfig{})
		if err != nil {
			t.Fatalf("PutConversationsMessagingIdentityresolutionIntegrationsInstagramIntegrationId failed: %v", err)
		}
	})
	t.Run("PutConversationsMessagingIdentityresolutionIntegrationsOpenIntegrationId", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/messaging/identityresolution/integrations/open/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PutConversationsMessagingIdentityresolutionIntegrationsOpenIntegrationId(ctx, c, "test-id", &conversations.OpenMessagingIdentityResolutionConfig{})
		if err != nil {
			t.Fatalf("PutConversationsMessagingIdentityresolutionIntegrationsOpenIntegrationId failed: %v", err)
		}
	})
	t.Run("PutConversationsMessagingIdentityresolutionIntegrationsTwitterIntegrationId", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/messaging/identityresolution/integrations/twitter/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PutConversationsMessagingIdentityresolutionIntegrationsTwitterIntegrationId(ctx, c, "test-id", &conversations.TwitterIdentityResolutionConfig{})
		if err != nil {
			t.Fatalf("PutConversationsMessagingIdentityresolutionIntegrationsTwitterIntegrationId failed: %v", err)
		}
	})
	t.Run("PutConversationsMessagingIdentityresolutionIntegrationsWhatsappIntegrationId", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/messaging/identityresolution/integrations/whatsapp/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PutConversationsMessagingIdentityresolutionIntegrationsWhatsappIntegrationId(ctx, c, "test-id", &conversations.WhatsAppIdentityResolutionConfig{})
		if err != nil {
			t.Fatalf("PutConversationsMessagingIdentityresolutionIntegrationsWhatsappIntegrationId failed: %v", err)
		}
	})
	t.Run("PutConversationsMessagingSettingsDefault", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/messaging/settings/default"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PutConversationsMessagingSettingsDefault(ctx, c, &conversations.MessagingSettingDefaultRequest{})
		if err != nil {
			t.Fatalf("PutConversationsMessagingSettingsDefault failed: %v", err)
		}
	})
	t.Run("PutConversationsMessagingSupportedcontentDefault", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/messaging/supportedcontent/default"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PutConversationsMessagingSupportedcontentDefault(ctx, c, &conversations.SupportedContentReference{})
		if err != nil {
			t.Fatalf("PutConversationsMessagingSupportedcontentDefault failed: %v", err)
		}
	})
	t.Run("PutConversationsMessagingThreadingtimeline", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/messaging/threadingtimeline"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := conversations.PutConversationsMessagingThreadingtimeline(ctx, c, &conversations.ConversationThreadingWindow{})
		if err != nil {
			t.Fatalf("PutConversationsMessagingThreadingtimeline failed: %v", err)
		}
	})
	t.Run("PutConversationsScreenshareRecordingstate", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/screenshares/test-id/recordingstate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := conversations.PutConversationsScreenshareRecordingstate(ctx, c, "test-id", &conversations.SetRecordingState{})
		if err != nil {
			t.Fatalf("PutConversationsScreenshareRecordingstate failed: %v", err)
		}
	})
	t.Run("PutConversationsSocialRecordingstate", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/socials/test-id/recordingstate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := conversations.PutConversationsSocialRecordingstate(ctx, c, "test-id", &conversations.SetRecordingState{})
		if err != nil {
			t.Fatalf("PutConversationsSocialRecordingstate failed: %v", err)
		}
	})
	t.Run("PutConversationsVideoRecordingstate", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/conversations/videos/test-id/recordingstate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := conversations.PutConversationsVideoRecordingstate(ctx, c, "test-id", &conversations.SetRecordingState{})
		if err != nil {
			t.Fatalf("PutConversationsVideoRecordingstate failed: %v", err)
		}
	})
}
