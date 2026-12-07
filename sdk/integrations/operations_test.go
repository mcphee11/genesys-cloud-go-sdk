package integrations_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/integrations"
)

func TestIntegrationsEndpoints(t *testing.T) {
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

	t.Run("DeleteIntegration", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/integrations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.DeleteIntegration(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteIntegration failed: %v", err)
		}
	})
	t.Run("DeleteIntegrationsAction", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/integrations/actions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := integrations.DeleteIntegrationsAction(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteIntegrationsAction failed: %v", err)
		}
	})
	t.Run("DeleteIntegrationsActionDraft", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/integrations/actions/test-id/draft"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := integrations.DeleteIntegrationsActionDraft(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteIntegrationsActionDraft failed: %v", err)
		}
	})
	t.Run("DeleteIntegrationsCredential", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/integrations/credentials/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := integrations.DeleteIntegrationsCredential(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteIntegrationsCredential failed: %v", err)
		}
	})
	t.Run("GetIntegration", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/test-id"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegration(ctx, c, "test-id", &integrations.GetIntegrationOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegration failed: %v", err)
		}
	})
	t.Run("GetIntegrationConfigCurrent", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/test-id/config/current"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationConfigCurrent(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationConfigCurrent failed: %v", err)
		}
	})
	t.Run("GetIntegrations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrations(ctx, c, &integrations.GetIntegrationsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrations failed: %v", err)
		}
	})
	t.Run("GetIntegrationsAction", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/actions/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsAction(ctx, c, "test-id", &integrations.GetIntegrationsActionOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetIntegrationsAction failed: %v", err)
		}
	})
	t.Run("GetIntegrationsActionDraft", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/actions/test-id/draft"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsActionDraft(ctx, c, "test-id", &integrations.GetIntegrationsActionDraftOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetIntegrationsActionDraft failed: %v", err)
		}
	})
	t.Run("GetIntegrationsActionDraftFunction", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/actions/test-id/draft/function"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsActionDraftFunction(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationsActionDraftFunction failed: %v", err)
		}
	})
	t.Run("GetIntegrationsActionDraftSchema", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/actions/test-id/draft/schemas/test-id"
		wantQuery = map[string]string{"flatten": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsActionDraftSchema(ctx, c, "test-id", "test-id", &integrations.GetIntegrationsActionDraftSchemaOptions{Flatten: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetIntegrationsActionDraftSchema failed: %v", err)
		}
	})
	t.Run("GetIntegrationsActionDraftTemplate", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/actions/test-id/draft/templates/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := integrations.GetIntegrationsActionDraftTemplate(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationsActionDraftTemplate failed: %v", err)
		}
	})
	t.Run("GetIntegrationsActionDraftValidation", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/actions/test-id/draft/validation"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsActionDraftValidation(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationsActionDraftValidation failed: %v", err)
		}
	})
	t.Run("GetIntegrationsActionFunction", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/actions/test-id/function"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsActionFunction(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationsActionFunction failed: %v", err)
		}
	})
	t.Run("GetIntegrationsActionSchema", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/actions/test-id/schemas/test-id"
		wantQuery = map[string]string{"flatten": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsActionSchema(ctx, c, "test-id", "test-id", &integrations.GetIntegrationsActionSchemaOptions{Flatten: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetIntegrationsActionSchema failed: %v", err)
		}
	})
	t.Run("GetIntegrationsActionTemplate", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/actions/test-id/templates/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := integrations.GetIntegrationsActionTemplate(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationsActionTemplate failed: %v", err)
		}
	})
	t.Run("GetIntegrationsActions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/actions"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsActions(ctx, c, &integrations.GetIntegrationsActionsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrationsActions failed: %v", err)
		}
	})
	t.Run("GetIntegrationsActionsCategories", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/actions/categories"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsActionsCategories(ctx, c, &integrations.GetIntegrationsActionsCategoriesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrationsActionsCategories failed: %v", err)
		}
	})
	t.Run("GetIntegrationsActionsCertificates", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/actions/certificates"
		wantQuery = map[string]string{"status": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsActionsCertificates(ctx, c, &integrations.GetIntegrationsActionsCertificatesOptions{Status: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetIntegrationsActionsCertificates failed: %v", err)
		}
	})
	t.Run("GetIntegrationsActionsCertificatesTruststore", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/actions/certificates/truststore"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsActionsCertificatesTruststore(ctx, c)
		if err != nil {
			t.Fatalf("GetIntegrationsActionsCertificatesTruststore failed: %v", err)
		}
	})
	t.Run("GetIntegrationsActionsDrafts", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/actions/drafts"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsActionsDrafts(ctx, c, &integrations.GetIntegrationsActionsDraftsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrationsActionsDrafts failed: %v", err)
		}
	})
	t.Run("GetIntegrationsActionsFunctionsRuntimes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/actions/functions/runtimes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := integrations.GetIntegrationsActionsFunctionsRuntimes(ctx, c)
		if err != nil {
			t.Fatalf("GetIntegrationsActionsFunctionsRuntimes failed: %v", err)
		}
	})
	t.Run("GetIntegrationsBotconnectorIntegrationIdBot", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/botconnector/test-id/bots/test-id"
		wantQuery = map[string]string{"version": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsBotconnectorIntegrationIdBot(ctx, c, "test-id", "test-id", &integrations.GetIntegrationsBotconnectorIntegrationIdBotOptions{Version: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetIntegrationsBotconnectorIntegrationIdBot failed: %v", err)
		}
	})
	t.Run("GetIntegrationsBotconnectorIntegrationIdBotVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/botconnector/test-id/bots/test-id/versions"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsBotconnectorIntegrationIdBotVersions(ctx, c, "test-id", "test-id", &integrations.GetIntegrationsBotconnectorIntegrationIdBotVersionsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrationsBotconnectorIntegrationIdBotVersions failed: %v", err)
		}
	})
	t.Run("GetIntegrationsBotconnectorIntegrationIdBots", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/botconnector/test-id/bots"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsBotconnectorIntegrationIdBots(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationsBotconnectorIntegrationIdBots failed: %v", err)
		}
	})
	t.Run("GetIntegrationsBotconnectorIntegrationIdBotsSummaries", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/botconnector/test-id/bots/summaries"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsBotconnectorIntegrationIdBotsSummaries(ctx, c, "test-id", &integrations.GetIntegrationsBotconnectorIntegrationIdBotsSummariesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrationsBotconnectorIntegrationIdBotsSummaries failed: %v", err)
		}
	})
	t.Run("GetIntegrationsClientapps", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/clientapps"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsClientapps(ctx, c, &integrations.GetIntegrationsClientappsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrationsClientapps failed: %v", err)
		}
	})
	t.Run("GetIntegrationsCredential", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/credentials/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsCredential(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationsCredential failed: %v", err)
		}
	})
	t.Run("GetIntegrationsCredentials", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/credentials"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsCredentials(ctx, c, &integrations.GetIntegrationsCredentialsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrationsCredentials failed: %v", err)
		}
	})
	t.Run("GetIntegrationsCredentialsListing", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/credentials/listing"
		wantQuery = map[string]string{"before": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsCredentialsListing(ctx, c, &integrations.GetIntegrationsCredentialsListingOptions{Before: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetIntegrationsCredentialsListing failed: %v", err)
		}
	})
	t.Run("GetIntegrationsCredentialsTypes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/credentials/types"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := integrations.GetIntegrationsCredentialsTypes(ctx, c)
		if err != nil {
			t.Fatalf("GetIntegrationsCredentialsTypes failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechAudioconnector", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/audioconnector"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechAudioconnector(ctx, c, &integrations.GetIntegrationsSpeechAudioconnectorOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechAudioconnector failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechAudioconnectorIntegrationId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/audioconnector/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechAudioconnectorIntegrationId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechAudioconnectorIntegrationId failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechDialogflowAgent", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/dialogflow/agents/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechDialogflowAgent(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechDialogflowAgent failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechDialogflowAgents", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/dialogflow/agents"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechDialogflowAgents(ctx, c, &integrations.GetIntegrationsSpeechDialogflowAgentsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechDialogflowAgents failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechDialogflowcxAgent", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/dialogflowcx/agents/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechDialogflowcxAgent(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechDialogflowcxAgent failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechDialogflowcxAgents", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/dialogflowcx/agents"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechDialogflowcxAgents(ctx, c, &integrations.GetIntegrationsSpeechDialogflowcxAgentsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechDialogflowcxAgents failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechLexBotAlias", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/lex/bot/alias/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechLexBotAlias(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechLexBotAlias failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechLexBotBotIdAliases", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/lex/bot/test-id/aliases"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechLexBotBotIdAliases(ctx, c, "test-id", &integrations.GetIntegrationsSpeechLexBotBotIdAliasesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechLexBotBotIdAliases failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechLexBots", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/lex/bots"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechLexBots(ctx, c, &integrations.GetIntegrationsSpeechLexBotsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechLexBots failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechLexv2BotAlias", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/lexv2/bot/alias/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechLexv2BotAlias(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechLexv2BotAlias failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechLexv2BotBotIdAliases", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/lexv2/bot/test-id/aliases"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechLexv2BotBotIdAliases(ctx, c, "test-id", &integrations.GetIntegrationsSpeechLexv2BotBotIdAliasesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechLexv2BotBotIdAliases failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechLexv2Bots", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/lexv2/bots"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechLexv2Bots(ctx, c, &integrations.GetIntegrationsSpeechLexv2BotsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechLexv2Bots failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechNuanceNuanceIntegrationIdBot", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/nuance/test-id/bots/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechNuanceNuanceIntegrationIdBot(ctx, c, "test-id", "test-id", &integrations.GetIntegrationsSpeechNuanceNuanceIntegrationIdBotOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechNuanceNuanceIntegrationIdBot failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechNuanceNuanceIntegrationIdBotJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/nuance/test-id/bots/test-id/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechNuanceNuanceIntegrationIdBotJob(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechNuanceNuanceIntegrationIdBotJob failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechNuanceNuanceIntegrationIdBotJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/nuance/test-id/bots/test-id/jobs/test-id/results"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechNuanceNuanceIntegrationIdBotJobResults(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechNuanceNuanceIntegrationIdBotJobResults failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechNuanceNuanceIntegrationIdBots", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/nuance/test-id/bots"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechNuanceNuanceIntegrationIdBots(ctx, c, "test-id", &integrations.GetIntegrationsSpeechNuanceNuanceIntegrationIdBotsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechNuanceNuanceIntegrationIdBots failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechNuanceNuanceIntegrationIdBotsJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/nuance/test-id/bots/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechNuanceNuanceIntegrationIdBotsJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechNuanceNuanceIntegrationIdBotsJob failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechNuanceNuanceIntegrationIdBotsJobResults", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/nuance/test-id/bots/jobs/test-id/results"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechNuanceNuanceIntegrationIdBotsJobResults(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechNuanceNuanceIntegrationIdBotsJobResults failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechSttEngine", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/stt/engines/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechSttEngine(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechSttEngine failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechSttEngines", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/stt/engines"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechSttEngines(ctx, c, &integrations.GetIntegrationsSpeechSttEnginesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechSttEngines failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechTtsEngine", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/tts/engines/test-id"
		wantQuery = map[string]string{"includeVoices": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechTtsEngine(ctx, c, "test-id", &integrations.GetIntegrationsSpeechTtsEngineOptions{IncludeVoices: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechTtsEngine failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechTtsEngineVoice", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/tts/engines/test-id/voices/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechTtsEngineVoice(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechTtsEngineVoice failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechTtsEngineVoices", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/tts/engines/test-id/voices"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechTtsEngineVoices(ctx, c, "test-id", &integrations.GetIntegrationsSpeechTtsEngineVoicesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechTtsEngineVoices failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechTtsEngines", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/tts/engines"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechTtsEngines(ctx, c, &integrations.GetIntegrationsSpeechTtsEnginesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechTtsEngines failed: %v", err)
		}
	})
	t.Run("GetIntegrationsSpeechTtsSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/speech/tts/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsSpeechTtsSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetIntegrationsSpeechTtsSettings failed: %v", err)
		}
	})
	t.Run("GetIntegrationsType", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/types/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsType(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationsType failed: %v", err)
		}
	})
	t.Run("GetIntegrationsTypeConfigschema", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/types/test-id/configschemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsTypeConfigschema(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationsTypeConfigschema failed: %v", err)
		}
	})
	t.Run("GetIntegrationsTypes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/types"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsTypes(ctx, c, &integrations.GetIntegrationsTypesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrationsTypes failed: %v", err)
		}
	})
	t.Run("GetIntegrationsUnifiedcommunicationsClientapp", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/unifiedcommunications/clientapps/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsUnifiedcommunicationsClientapp(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetIntegrationsUnifiedcommunicationsClientapp failed: %v", err)
		}
	})
	t.Run("GetIntegrationsUnifiedcommunicationsClientapps", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/unifiedcommunications/clientapps"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsUnifiedcommunicationsClientapps(ctx, c, &integrations.GetIntegrationsUnifiedcommunicationsClientappsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrationsUnifiedcommunicationsClientapps failed: %v", err)
		}
	})
	t.Run("GetIntegrationsUserapps", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/integrations/userapps"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.GetIntegrationsUserapps(ctx, c, &integrations.GetIntegrationsUserappsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetIntegrationsUserapps failed: %v", err)
		}
	})
	t.Run("PatchIntegration", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/integrations/test-id"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.PatchIntegration(ctx, c, "test-id", &integrations.Integration{}, &integrations.PatchIntegrationOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("PatchIntegration failed: %v", err)
		}
	})
	t.Run("PatchIntegrationsAction", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/integrations/actions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.PatchIntegrationsAction(ctx, c, "test-id", &integrations.UpdateActionInput{})
		if err != nil {
			t.Fatalf("PatchIntegrationsAction failed: %v", err)
		}
	})
	t.Run("PatchIntegrationsActionDraft", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/integrations/actions/test-id/draft"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.PatchIntegrationsActionDraft(ctx, c, "test-id", &integrations.UpdateDraftInput{})
		if err != nil {
			t.Fatalf("PatchIntegrationsActionDraft failed: %v", err)
		}
	})
	t.Run("PostIntegrations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/integrations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.PostIntegrations(ctx, c, &integrations.CreateIntegrationRequest{})
		if err != nil {
			t.Fatalf("PostIntegrations failed: %v", err)
		}
	})
	t.Run("PostIntegrationsActionDraft", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/integrations/actions/test-id/draft"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.PostIntegrationsActionDraft(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostIntegrationsActionDraft failed: %v", err)
		}
	})
	t.Run("PostIntegrationsActionDraftPublish", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/integrations/actions/test-id/draft/publish"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.PostIntegrationsActionDraftPublish(ctx, c, "test-id", &integrations.PublishDraftInput{})
		if err != nil {
			t.Fatalf("PostIntegrationsActionDraftPublish failed: %v", err)
		}
	})
	t.Run("PostIntegrationsActionDraftTest", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/integrations/actions/test-id/draft/test"
		wantQuery = map[string]string{"flatten": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.PostIntegrationsActionDraftTest(ctx, c, "test-id", map[string]map[string]any{}, &integrations.PostIntegrationsActionDraftTestOptions{Flatten: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostIntegrationsActionDraftTest failed: %v", err)
		}
	})
	t.Run("PostIntegrationsActionExecute", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/integrations/actions/test-id/execute"
		wantQuery = map[string]string{"flatten": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.PostIntegrationsActionExecute(ctx, c, "test-id", map[string]map[string]any{}, &integrations.PostIntegrationsActionExecuteOptions{Flatten: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostIntegrationsActionExecute failed: %v", err)
		}
	})
	t.Run("PostIntegrationsActionTest", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/integrations/actions/test-id/test"
		wantQuery = map[string]string{"flatten": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.PostIntegrationsActionTest(ctx, c, "test-id", map[string]map[string]any{}, &integrations.PostIntegrationsActionTestOptions{Flatten: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostIntegrationsActionTest failed: %v", err)
		}
	})
	t.Run("PostIntegrationsActions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/integrations/actions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.PostIntegrationsActions(ctx, c, &integrations.PostActionInput{})
		if err != nil {
			t.Fatalf("PostIntegrationsActions failed: %v", err)
		}
	})
	t.Run("PostIntegrationsActionsDrafts", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/integrations/actions/drafts"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.PostIntegrationsActionsDrafts(ctx, c, &integrations.PostActionInput{})
		if err != nil {
			t.Fatalf("PostIntegrationsActionsDrafts failed: %v", err)
		}
	})
	t.Run("PostIntegrationsCredentials", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/integrations/credentials"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.PostIntegrationsCredentials(ctx, c, &integrations.Credential{})
		if err != nil {
			t.Fatalf("PostIntegrationsCredentials failed: %v", err)
		}
	})
	t.Run("PostIntegrationsSpeechNuanceNuanceIntegrationIdBotJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/integrations/speech/nuance/test-id/bots/test-id/jobs"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.PostIntegrationsSpeechNuanceNuanceIntegrationIdBotJobs(ctx, c, "test-id", "test-id", "test", &integrations.PostIntegrationsSpeechNuanceNuanceIntegrationIdBotJobsOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("PostIntegrationsSpeechNuanceNuanceIntegrationIdBotJobs failed: %v", err)
		}
	})
	t.Run("PostIntegrationsSpeechNuanceNuanceIntegrationIdBotsJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/integrations/speech/nuance/test-id/bots/jobs"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.PostIntegrationsSpeechNuanceNuanceIntegrationIdBotsJobs(ctx, c, "test-id", &integrations.PostIntegrationsSpeechNuanceNuanceIntegrationIdBotsJobsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("PostIntegrationsSpeechNuanceNuanceIntegrationIdBotsJobs failed: %v", err)
		}
	})
	t.Run("PostIntegrationsSpeechNuanceNuanceIntegrationIdBotsLaunchValidate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/integrations/speech/nuance/test-id/bots/launch/validate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := integrations.PostIntegrationsSpeechNuanceNuanceIntegrationIdBotsLaunchValidate(ctx, c, "test-id", &integrations.BotExecutionConfiguration{})
		if err != nil {
			t.Fatalf("PostIntegrationsSpeechNuanceNuanceIntegrationIdBotsLaunchValidate failed: %v", err)
		}
	})
	t.Run("PostIntegrationsWebhookEvents", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/integrations/webhooks/test-id/events"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.PostIntegrationsWebhookEvents(ctx, c, "test-id", map[string]map[string]any{})
		if err != nil {
			t.Fatalf("PostIntegrationsWebhookEvents failed: %v", err)
		}
	})
	t.Run("PutIntegrationConfigCurrent", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/integrations/test-id/config/current"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.PutIntegrationConfigCurrent(ctx, c, "test-id", &integrations.IntegrationConfiguration{})
		if err != nil {
			t.Fatalf("PutIntegrationConfigCurrent failed: %v", err)
		}
	})
	t.Run("PutIntegrationsActionDraftFunction", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/integrations/actions/test-id/draft/function"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.PutIntegrationsActionDraftFunction(ctx, c, "test-id", &integrations.Function{})
		if err != nil {
			t.Fatalf("PutIntegrationsActionDraftFunction failed: %v", err)
		}
	})
	t.Run("PutIntegrationsBotconnectorIntegrationIdBots", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/integrations/botconnector/test-id/bots"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := integrations.PutIntegrationsBotconnectorIntegrationIdBots(ctx, c, "test-id", &integrations.BotList{})
		if err != nil {
			t.Fatalf("PutIntegrationsBotconnectorIntegrationIdBots failed: %v", err)
		}
	})
	t.Run("PutIntegrationsCredential", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/integrations/credentials/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.PutIntegrationsCredential(ctx, c, "test-id", &integrations.Credential{})
		if err != nil {
			t.Fatalf("PutIntegrationsCredential failed: %v", err)
		}
	})
	t.Run("PutIntegrationsSpeechNuanceNuanceIntegrationIdBotsLaunchSettings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/integrations/speech/nuance/test-id/bots/launch/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := integrations.PutIntegrationsSpeechNuanceNuanceIntegrationIdBotsLaunchSettings(ctx, c, "test-id", &integrations.NuanceBotLaunchSettings{})
		if err != nil {
			t.Fatalf("PutIntegrationsSpeechNuanceNuanceIntegrationIdBotsLaunchSettings failed: %v", err)
		}
	})
	t.Run("PutIntegrationsSpeechTtsSettings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/integrations/speech/tts/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := integrations.PutIntegrationsSpeechTtsSettings(ctx, c, &integrations.TtsSettings{})
		if err != nil {
			t.Fatalf("PutIntegrationsSpeechTtsSettings failed: %v", err)
		}
	})
	t.Run("PutIntegrationsUnifiedcommunicationThirdpartypresences", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/integrations/unifiedcommunications/test-id/thirdpartypresences"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := integrations.PutIntegrationsUnifiedcommunicationThirdpartypresences(ctx, c, "test-id", []*integrations.UCThirdPartyPresence{{}})
		if err != nil {
			t.Fatalf("PutIntegrationsUnifiedcommunicationThirdpartypresences failed: %v", err)
		}
	})
}
