package architect_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/architect"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

func TestArchitectEndpoints(t *testing.T) {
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

	t.Run("DeleteArchitectEmergencygroup", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/architect/emergencygroups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := architect.DeleteArchitectEmergencygroup(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteArchitectEmergencygroup failed: %v", err)
		}
	})
	t.Run("DeleteArchitectGrammar", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/architect/grammars/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.DeleteArchitectGrammar(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteArchitectGrammar failed: %v", err)
		}
	})
	t.Run("DeleteArchitectGrammarLanguage", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/architect/grammars/test-id/languages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := architect.DeleteArchitectGrammarLanguage(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteArchitectGrammarLanguage failed: %v", err)
		}
	})
	t.Run("DeleteArchitectGrammarLanguageFilesDtmf", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/architect/grammars/test-id/languages/test-id/files/dtmf"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := architect.DeleteArchitectGrammarLanguageFilesDtmf(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteArchitectGrammarLanguageFilesDtmf failed: %v", err)
		}
	})
	t.Run("DeleteArchitectGrammarLanguageFilesVoice", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/architect/grammars/test-id/languages/test-id/files/voice"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := architect.DeleteArchitectGrammarLanguageFilesVoice(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteArchitectGrammarLanguageFilesVoice failed: %v", err)
		}
	})
	t.Run("DeleteArchitectIvr", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/architect/ivrs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := architect.DeleteArchitectIvr(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteArchitectIvr failed: %v", err)
		}
	})
	t.Run("DeleteArchitectPrompt", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/architect/prompts/test-id"
		wantQuery = map[string]string{"allResources": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := architect.DeleteArchitectPrompt(ctx, c, "test-id", &architect.DeleteArchitectPromptOptions{AllResources: client.Ptr(true)})
		if err != nil {
			t.Fatalf("DeleteArchitectPrompt failed: %v", err)
		}
	})
	t.Run("DeleteArchitectPromptResource", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/architect/prompts/test-id/resources/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := architect.DeleteArchitectPromptResource(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteArchitectPromptResource failed: %v", err)
		}
	})
	t.Run("DeleteArchitectPromptResourceAudio", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/architect/prompts/test-id/resources/test-id/audio"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := architect.DeleteArchitectPromptResourceAudio(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteArchitectPromptResourceAudio failed: %v", err)
		}
	})
	t.Run("DeleteArchitectPrompts", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/architect/prompts"
		wantQuery = map[string]string{"id": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.DeleteArchitectPrompts(ctx, c, []string{"val"})
		if err != nil {
			t.Fatalf("DeleteArchitectPrompts failed: %v", err)
		}
	})
	t.Run("DeleteArchitectSchedule", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/architect/schedules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := architect.DeleteArchitectSchedule(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteArchitectSchedule failed: %v", err)
		}
	})
	t.Run("DeleteArchitectSchedulegroup", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/architect/schedulegroups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := architect.DeleteArchitectSchedulegroup(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteArchitectSchedulegroup failed: %v", err)
		}
	})
	t.Run("DeleteArchitectSystempromptResource", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/architect/systemprompts/test-id/resources/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := architect.DeleteArchitectSystempromptResource(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteArchitectSystempromptResource failed: %v", err)
		}
	})
	t.Run("DeleteFlow", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/flows/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := architect.DeleteFlow(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteFlow failed: %v", err)
		}
	})
	t.Run("DeleteFlowInstancesSettingsLoglevels", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/flows/test-id/instances/settings/loglevels"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := architect.DeleteFlowInstancesSettingsLoglevels(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteFlowInstancesSettingsLoglevels failed: %v", err)
		}
	})
	t.Run("DeleteFlows", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/flows"
		wantQuery = map[string]string{"id": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.DeleteFlows(ctx, c, []string{"val"})
		if err != nil {
			t.Fatalf("DeleteFlows failed: %v", err)
		}
	})
	t.Run("DeleteFlowsDatatable", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/flows/datatables/test-id"
		wantQuery = map[string]string{"force": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := architect.DeleteFlowsDatatable(ctx, c, "test-id", &architect.DeleteFlowsDatatableOptions{Force: client.Ptr(true)})
		if err != nil {
			t.Fatalf("DeleteFlowsDatatable failed: %v", err)
		}
	})
	t.Run("DeleteFlowsDatatableRow", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/flows/datatables/test-id/rows/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := architect.DeleteFlowsDatatableRow(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteFlowsDatatableRow failed: %v", err)
		}
	})
	t.Run("DeleteFlowsInstancesSettingsLoglevelsDefault", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/flows/instances/settings/loglevels/default"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := architect.DeleteFlowsInstancesSettingsLoglevelsDefault(ctx, c)
		if err != nil {
			t.Fatalf("DeleteFlowsInstancesSettingsLoglevelsDefault failed: %v", err)
		}
	})
	t.Run("DeleteFlowsMilestone", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/flows/milestones/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.DeleteFlowsMilestone(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteFlowsMilestone failed: %v", err)
		}
	})
	t.Run("GetArchitectCapabilities", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/capabilities"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectCapabilities(ctx, c, &architect.GetArchitectCapabilitiesOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetArchitectCapabilities failed: %v", err)
		}
	})
	t.Run("GetArchitectDependencytracking", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/dependencytracking"
		wantQuery = map[string]string{"name": "test", "pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectDependencytracking(ctx, c, "test", &architect.GetArchitectDependencytrackingOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetArchitectDependencytracking failed: %v", err)
		}
	})
	t.Run("GetArchitectDependencytrackingBuild", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/dependencytracking/build"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectDependencytrackingBuild(ctx, c)
		if err != nil {
			t.Fatalf("GetArchitectDependencytrackingBuild failed: %v", err)
		}
	})
	t.Run("GetArchitectDependencytrackingConsumedresources", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/dependencytracking/consumedresources"
		wantQuery = map[string]string{"id": "test", "objectType": "test", "resourceType": "val", "version": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectDependencytrackingConsumedresources(ctx, c, "test", "test", "test", &architect.GetArchitectDependencytrackingConsumedresourcesOptions{ResourceType: []string{"val"}})
		if err != nil {
			t.Fatalf("GetArchitectDependencytrackingConsumedresources failed: %v", err)
		}
	})
	t.Run("GetArchitectDependencytrackingConsumingresources", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/dependencytracking/consumingresources"
		wantQuery = map[string]string{"id": "test", "objectType": "test", "resourceType": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectDependencytrackingConsumingresources(ctx, c, "test", "test", &architect.GetArchitectDependencytrackingConsumingresourcesOptions{ResourceType: []string{"val"}})
		if err != nil {
			t.Fatalf("GetArchitectDependencytrackingConsumingresources failed: %v", err)
		}
	})
	t.Run("GetArchitectDependencytrackingDeletedresourceconsumers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/dependencytracking/deletedresourceconsumers"
		wantQuery = map[string]string{"name": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectDependencytrackingDeletedresourceconsumers(ctx, c, &architect.GetArchitectDependencytrackingDeletedresourceconsumersOptions{Name: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetArchitectDependencytrackingDeletedresourceconsumers failed: %v", err)
		}
	})
	t.Run("GetArchitectDependencytrackingObject", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/dependencytracking/object"
		wantQuery = map[string]string{"id": "test", "version": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectDependencytrackingObject(ctx, c, "test", &architect.GetArchitectDependencytrackingObjectOptions{Version: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetArchitectDependencytrackingObject failed: %v", err)
		}
	})
	t.Run("GetArchitectDependencytrackingType", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/dependencytracking/types/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectDependencytrackingType(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetArchitectDependencytrackingType failed: %v", err)
		}
	})
	t.Run("GetArchitectDependencytrackingTypes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/dependencytracking/types"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectDependencytrackingTypes(ctx, c, &architect.GetArchitectDependencytrackingTypesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetArchitectDependencytrackingTypes failed: %v", err)
		}
	})
	t.Run("GetArchitectDependencytrackingUpdatedresourceconsumers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/dependencytracking/updatedresourceconsumers"
		wantQuery = map[string]string{"name": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectDependencytrackingUpdatedresourceconsumers(ctx, c, &architect.GetArchitectDependencytrackingUpdatedresourceconsumersOptions{Name: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetArchitectDependencytrackingUpdatedresourceconsumers failed: %v", err)
		}
	})
	t.Run("GetArchitectEmergencygroup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/emergencygroups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectEmergencygroup(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetArchitectEmergencygroup failed: %v", err)
		}
	})
	t.Run("GetArchitectEmergencygroups", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/emergencygroups"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectEmergencygroups(ctx, c, &architect.GetArchitectEmergencygroupsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetArchitectEmergencygroups failed: %v", err)
		}
	})
	t.Run("GetArchitectEmergencygroupsDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/emergencygroups/divisionviews"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectEmergencygroupsDivisionviews(ctx, c, &architect.GetArchitectEmergencygroupsDivisionviewsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetArchitectEmergencygroupsDivisionviews failed: %v", err)
		}
	})
	t.Run("GetArchitectGrammar", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/grammars/test-id"
		wantQuery = map[string]string{"includeFileUrls": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectGrammar(ctx, c, "test-id", &architect.GetArchitectGrammarOptions{IncludeFileUrls: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetArchitectGrammar failed: %v", err)
		}
	})
	t.Run("GetArchitectGrammarLanguage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/grammars/test-id/languages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectGrammarLanguage(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetArchitectGrammarLanguage failed: %v", err)
		}
	})
	t.Run("GetArchitectGrammars", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/grammars"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectGrammars(ctx, c, &architect.GetArchitectGrammarsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetArchitectGrammars failed: %v", err)
		}
	})
	t.Run("GetArchitectIvr", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/ivrs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectIvr(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetArchitectIvr failed: %v", err)
		}
	})
	t.Run("GetArchitectIvrIdentityresolution", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/ivrs/test-id/identityresolution"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectIvrIdentityresolution(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetArchitectIvrIdentityresolution failed: %v", err)
		}
	})
	t.Run("GetArchitectIvrs", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/ivrs"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectIvrs(ctx, c, &architect.GetArchitectIvrsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetArchitectIvrs failed: %v", err)
		}
	})
	t.Run("GetArchitectIvrsDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/ivrs/divisionviews"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectIvrsDivisionviews(ctx, c, &architect.GetArchitectIvrsDivisionviewsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetArchitectIvrsDivisionviews failed: %v", err)
		}
	})
	t.Run("GetArchitectPrompt", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/prompts/test-id"
		wantQuery = map[string]string{"includeMediaUris": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectPrompt(ctx, c, "test-id", &architect.GetArchitectPromptOptions{IncludeMediaUris: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetArchitectPrompt failed: %v", err)
		}
	})
	t.Run("GetArchitectPromptHistoryHistoryId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/prompts/test-id/history/test-id"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectPromptHistoryHistoryId(ctx, c, "test-id", "test-id", &architect.GetArchitectPromptHistoryHistoryIdOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetArchitectPromptHistoryHistoryId failed: %v", err)
		}
	})
	t.Run("GetArchitectPromptResource", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/prompts/test-id/resources/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectPromptResource(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetArchitectPromptResource failed: %v", err)
		}
	})
	t.Run("GetArchitectPromptResources", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/prompts/test-id/resources"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectPromptResources(ctx, c, "test-id", &architect.GetArchitectPromptResourcesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetArchitectPromptResources failed: %v", err)
		}
	})
	t.Run("GetArchitectPrompts", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/prompts"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectPrompts(ctx, c, &architect.GetArchitectPromptsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetArchitectPrompts failed: %v", err)
		}
	})
	t.Run("GetArchitectSchedule", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/schedules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectSchedule(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetArchitectSchedule failed: %v", err)
		}
	})
	t.Run("GetArchitectSchedulegroup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/schedulegroups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectSchedulegroup(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetArchitectSchedulegroup failed: %v", err)
		}
	})
	t.Run("GetArchitectSchedulegroups", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/schedulegroups"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectSchedulegroups(ctx, c, &architect.GetArchitectSchedulegroupsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetArchitectSchedulegroups failed: %v", err)
		}
	})
	t.Run("GetArchitectSchedulegroupsDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/schedulegroups/divisionviews"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectSchedulegroupsDivisionviews(ctx, c, &architect.GetArchitectSchedulegroupsDivisionviewsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetArchitectSchedulegroupsDivisionviews failed: %v", err)
		}
	})
	t.Run("GetArchitectSchedules", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/schedules"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectSchedules(ctx, c, &architect.GetArchitectSchedulesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetArchitectSchedules failed: %v", err)
		}
	})
	t.Run("GetArchitectSchedulesDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/schedules/divisionviews"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectSchedulesDivisionviews(ctx, c, &architect.GetArchitectSchedulesDivisionviewsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetArchitectSchedulesDivisionviews failed: %v", err)
		}
	})
	t.Run("GetArchitectSystemprompt", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/systemprompts/test-id"
		wantQuery = map[string]string{"includeMediaUris": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectSystemprompt(ctx, c, "test-id", &architect.GetArchitectSystempromptOptions{IncludeMediaUris: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetArchitectSystemprompt failed: %v", err)
		}
	})
	t.Run("GetArchitectSystempromptHistoryHistoryId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/systemprompts/test-id/history/test-id"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectSystempromptHistoryHistoryId(ctx, c, "test-id", "test-id", &architect.GetArchitectSystempromptHistoryHistoryIdOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetArchitectSystempromptHistoryHistoryId failed: %v", err)
		}
	})
	t.Run("GetArchitectSystempromptResource", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/systemprompts/test-id/resources/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectSystempromptResource(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetArchitectSystempromptResource failed: %v", err)
		}
	})
	t.Run("GetArchitectSystempromptResources", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/systemprompts/test-id/resources"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectSystempromptResources(ctx, c, "test-id", &architect.GetArchitectSystempromptResourcesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetArchitectSystempromptResources failed: %v", err)
		}
	})
	t.Run("GetArchitectSystemprompts", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/architect/systemprompts"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetArchitectSystemprompts(ctx, c, &architect.GetArchitectSystempromptsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetArchitectSystemprompts failed: %v", err)
		}
	})
	t.Run("GetFlow", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/test-id"
		wantQuery = map[string]string{"deleted": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlow(ctx, c, "test-id", &architect.GetFlowOptions{Deleted: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetFlow failed: %v", err)
		}
	})
	t.Run("GetFlowHistoryHistoryId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/test-id/history/test-id"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowHistoryHistoryId(ctx, c, "test-id", "test-id", &architect.GetFlowHistoryHistoryIdOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetFlowHistoryHistoryId failed: %v", err)
		}
	})
	t.Run("GetFlowInstancesSettingsLoglevels", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/test-id/instances/settings/loglevels"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowInstancesSettingsLoglevels(ctx, c, "test-id", &architect.GetFlowInstancesSettingsLoglevelsOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetFlowInstancesSettingsLoglevels failed: %v", err)
		}
	})
	t.Run("GetFlowLatestconfiguration", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/test-id/latestconfiguration"
		wantQuery = map[string]string{"deleted": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowLatestconfiguration(ctx, c, "test-id", &architect.GetFlowLatestconfigurationOptions{Deleted: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetFlowLatestconfiguration failed: %v", err)
		}
	})
	t.Run("GetFlowVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/test-id/versions/test-id"
		wantQuery = map[string]string{"deleted": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowVersion(ctx, c, "test-id", "test-id", &architect.GetFlowVersionOptions{Deleted: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetFlowVersion failed: %v", err)
		}
	})
	t.Run("GetFlowVersionConfiguration", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/test-id/versions/test-id/configuration"
		wantQuery = map[string]string{"deleted": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowVersionConfiguration(ctx, c, "test-id", "test-id", &architect.GetFlowVersionConfigurationOptions{Deleted: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetFlowVersionConfiguration failed: %v", err)
		}
	})
	t.Run("GetFlowVersionHealth", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/test-id/versions/test-id/health"
		wantQuery = map[string]string{"language": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowVersionHealth(ctx, c, "test-id", "test-id", &architect.GetFlowVersionHealthOptions{Language: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetFlowVersionHealth failed: %v", err)
		}
	})
	t.Run("GetFlowVersionIntentHealth", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/test-id/versions/test-id/intents/test-id/health"
		wantQuery = map[string]string{"language": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowVersionIntentHealth(ctx, c, "test-id", "test-id", "test-id", "test")
		if err != nil {
			t.Fatalf("GetFlowVersionIntentHealth failed: %v", err)
		}
	})
	t.Run("GetFlowVersionIntentUtteranceHealth", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/test-id/versions/test-id/intents/test-id/utterances/test-id/health"
		wantQuery = map[string]string{"language": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowVersionIntentUtteranceHealth(ctx, c, "test-id", "test-id", "test-id", "test-id", "test")
		if err != nil {
			t.Fatalf("GetFlowVersionIntentUtteranceHealth failed: %v", err)
		}
	})
	t.Run("GetFlowVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/test-id/versions"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowVersions(ctx, c, "test-id", &architect.GetFlowVersionsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetFlowVersions failed: %v", err)
		}
	})
	t.Run("GetFlows", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows"
		wantQuery = map[string]string{"type": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlows(ctx, c, &architect.GetFlowsOptions{Type: []string{"val"}})
		if err != nil {
			t.Fatalf("GetFlows failed: %v", err)
		}
	})
	t.Run("GetFlowsDatatable", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/datatables/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsDatatable(ctx, c, "test-id", &architect.GetFlowsDatatableOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetFlowsDatatable failed: %v", err)
		}
	})
	t.Run("GetFlowsDatatableExportJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/datatables/test-id/export/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsDatatableExportJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetFlowsDatatableExportJob failed: %v", err)
		}
	})
	t.Run("GetFlowsDatatableImportJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/datatables/test-id/import/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsDatatableImportJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetFlowsDatatableImportJob failed: %v", err)
		}
	})
	t.Run("GetFlowsDatatableImportJobs", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/datatables/test-id/import/jobs"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsDatatableImportJobs(ctx, c, "test-id", &architect.GetFlowsDatatableImportJobsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetFlowsDatatableImportJobs failed: %v", err)
		}
	})
	t.Run("GetFlowsDatatableRow", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/datatables/test-id/rows/test-id"
		wantQuery = map[string]string{"showbrief": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsDatatableRow(ctx, c, "test-id", "test-id", &architect.GetFlowsDatatableRowOptions{Showbrief: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetFlowsDatatableRow failed: %v", err)
		}
	})
	t.Run("GetFlowsDatatableRows", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/datatables/test-id/rows"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsDatatableRows(ctx, c, "test-id", &architect.GetFlowsDatatableRowsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetFlowsDatatableRows failed: %v", err)
		}
	})
	t.Run("GetFlowsDatatables", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/datatables"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsDatatables(ctx, c, &architect.GetFlowsDatatablesOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetFlowsDatatables failed: %v", err)
		}
	})
	t.Run("GetFlowsDatatablesDivisionview", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/datatables/divisionviews/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsDatatablesDivisionview(ctx, c, "test-id", &architect.GetFlowsDatatablesDivisionviewOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetFlowsDatatablesDivisionview failed: %v", err)
		}
	})
	t.Run("GetFlowsDatatablesDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/datatables/divisionviews"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsDatatablesDivisionviews(ctx, c, &architect.GetFlowsDatatablesDivisionviewsOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetFlowsDatatablesDivisionviews failed: %v", err)
		}
	})
	t.Run("GetFlowsDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/divisionviews"
		wantQuery = map[string]string{"type": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsDivisionviews(ctx, c, &architect.GetFlowsDivisionviewsOptions{Type: []string{"val"}})
		if err != nil {
			t.Fatalf("GetFlowsDivisionviews failed: %v", err)
		}
	})
	t.Run("GetFlowsExecution", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/executions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsExecution(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetFlowsExecution failed: %v", err)
		}
	})
	t.Run("GetFlowsExportJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/export/jobs/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsExportJob(ctx, c, "test-id", &architect.GetFlowsExportJobOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetFlowsExportJob failed: %v", err)
		}
	})
	t.Run("GetFlowsInstance", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/instances/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsInstance(ctx, c, "test-id", &architect.GetFlowsInstanceOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetFlowsInstance failed: %v", err)
		}
	})
	t.Run("GetFlowsInstancesJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/instances/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsInstancesJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetFlowsInstancesJob failed: %v", err)
		}
	})
	t.Run("GetFlowsInstancesQuerycapabilities", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/instances/querycapabilities"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsInstancesQuerycapabilities(ctx, c, &architect.GetFlowsInstancesQuerycapabilitiesOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetFlowsInstancesQuerycapabilities failed: %v", err)
		}
	})
	t.Run("GetFlowsInstancesSettingsExecutiondata", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/instances/settings/executiondata"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsInstancesSettingsExecutiondata(ctx, c)
		if err != nil {
			t.Fatalf("GetFlowsInstancesSettingsExecutiondata failed: %v", err)
		}
	})
	t.Run("GetFlowsInstancesSettingsLoglevels", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/instances/settings/loglevels"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsInstancesSettingsLoglevels(ctx, c, &architect.GetFlowsInstancesSettingsLoglevelsOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetFlowsInstancesSettingsLoglevels failed: %v", err)
		}
	})
	t.Run("GetFlowsInstancesSettingsLoglevelsCharacteristics", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/instances/settings/loglevels/characteristics"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsInstancesSettingsLoglevelsCharacteristics(ctx, c)
		if err != nil {
			t.Fatalf("GetFlowsInstancesSettingsLoglevelsCharacteristics failed: %v", err)
		}
	})
	t.Run("GetFlowsInstancesSettingsLoglevelsDefault", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/instances/settings/loglevels/default"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsInstancesSettingsLoglevelsDefault(ctx, c, &architect.GetFlowsInstancesSettingsLoglevelsDefaultOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetFlowsInstancesSettingsLoglevelsDefault failed: %v", err)
		}
	})
	t.Run("GetFlowsJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/jobs/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsJob(ctx, c, "test-id", &architect.GetFlowsJobOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetFlowsJob failed: %v", err)
		}
	})
	t.Run("GetFlowsLookup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/lookup"
		wantQuery = map[string]string{"id": "val", "pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsLookup(ctx, c, []string{"val"}, &architect.GetFlowsLookupOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetFlowsLookup failed: %v", err)
		}
	})
	t.Run("GetFlowsMilestone", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/milestones/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsMilestone(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetFlowsMilestone failed: %v", err)
		}
	})
	t.Run("GetFlowsMilestones", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/milestones"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsMilestones(ctx, c, &architect.GetFlowsMilestonesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetFlowsMilestones failed: %v", err)
		}
	})
	t.Run("GetFlowsMilestonesDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/milestones/divisionviews"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsMilestonesDivisionviews(ctx, c, &architect.GetFlowsMilestonesDivisionviewsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetFlowsMilestonesDivisionviews failed: %v", err)
		}
	})
	t.Run("GetFlowsOutcome", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/outcomes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsOutcome(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetFlowsOutcome failed: %v", err)
		}
	})
	t.Run("GetFlowsOutcomes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/outcomes"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsOutcomes(ctx, c, &architect.GetFlowsOutcomesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetFlowsOutcomes failed: %v", err)
		}
	})
	t.Run("GetFlowsOutcomesDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/outcomes/divisionviews"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsOutcomesDivisionviews(ctx, c, &architect.GetFlowsOutcomesDivisionviewsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetFlowsOutcomesDivisionviews failed: %v", err)
		}
	})
	t.Run("GetFlowsValidateJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/flows/validate/jobs/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.GetFlowsValidateJob(ctx, c, "test-id", &architect.GetFlowsValidateJobOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetFlowsValidateJob failed: %v", err)
		}
	})
	t.Run("PatchArchitectGrammar", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/architect/grammars/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PatchArchitectGrammar(ctx, c, "test-id", &architect.Grammar{})
		if err != nil {
			t.Fatalf("PatchArchitectGrammar failed: %v", err)
		}
	})
	t.Run("PatchArchitectGrammarLanguage", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/architect/grammars/test-id/languages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PatchArchitectGrammarLanguage(ctx, c, "test-id", "test-id", &architect.GrammarLanguageUpdate{})
		if err != nil {
			t.Fatalf("PatchArchitectGrammarLanguage failed: %v", err)
		}
	})
	t.Run("PatchFlowsInstancesSettingsExecutiondata", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/flows/instances/settings/executiondata"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PatchFlowsInstancesSettingsExecutiondata(ctx, c, &architect.ExecutionDataSettingsRequest{})
		if err != nil {
			t.Fatalf("PatchFlowsInstancesSettingsExecutiondata failed: %v", err)
		}
	})
	t.Run("PostArchitectDependencytrackingBuild", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/architect/dependencytracking/build"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := architect.PostArchitectDependencytrackingBuild(ctx, c)
		if err != nil {
			t.Fatalf("PostArchitectDependencytrackingBuild failed: %v", err)
		}
	})
	t.Run("PostArchitectEmergencygroups", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/architect/emergencygroups"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostArchitectEmergencygroups(ctx, c, &architect.EmergencyGroup{})
		if err != nil {
			t.Fatalf("PostArchitectEmergencygroups failed: %v", err)
		}
	})
	t.Run("PostArchitectGrammarLanguageFilesDtmf", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/architect/grammars/test-id/languages/test-id/files/dtmf"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostArchitectGrammarLanguageFilesDtmf(ctx, c, "test-id", "test-id", &architect.GrammarFileUploadRequest{})
		if err != nil {
			t.Fatalf("PostArchitectGrammarLanguageFilesDtmf failed: %v", err)
		}
	})
	t.Run("PostArchitectGrammarLanguageFilesVoice", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/architect/grammars/test-id/languages/test-id/files/voice"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostArchitectGrammarLanguageFilesVoice(ctx, c, "test-id", "test-id", &architect.GrammarFileUploadRequest{})
		if err != nil {
			t.Fatalf("PostArchitectGrammarLanguageFilesVoice failed: %v", err)
		}
	})
	t.Run("PostArchitectGrammarLanguages", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/architect/grammars/test-id/languages"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostArchitectGrammarLanguages(ctx, c, "test-id", &architect.GrammarLanguage{})
		if err != nil {
			t.Fatalf("PostArchitectGrammarLanguages failed: %v", err)
		}
	})
	t.Run("PostArchitectGrammars", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/architect/grammars"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostArchitectGrammars(ctx, c, &architect.Grammar{})
		if err != nil {
			t.Fatalf("PostArchitectGrammars failed: %v", err)
		}
	})
	t.Run("PostArchitectIvrs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/architect/ivrs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostArchitectIvrs(ctx, c, &architect.IVR{})
		if err != nil {
			t.Fatalf("PostArchitectIvrs failed: %v", err)
		}
	})
	t.Run("PostArchitectPromptHistory", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/architect/prompts/test-id/history"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostArchitectPromptHistory(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostArchitectPromptHistory failed: %v", err)
		}
	})
	t.Run("PostArchitectPromptResources", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/architect/prompts/test-id/resources"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostArchitectPromptResources(ctx, c, "test-id", &architect.PromptAssetCreate{})
		if err != nil {
			t.Fatalf("PostArchitectPromptResources failed: %v", err)
		}
	})
	t.Run("PostArchitectPrompts", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/architect/prompts"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostArchitectPrompts(ctx, c, &architect.Prompt{})
		if err != nil {
			t.Fatalf("PostArchitectPrompts failed: %v", err)
		}
	})
	t.Run("PostArchitectSchedulegroups", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/architect/schedulegroups"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostArchitectSchedulegroups(ctx, c, &architect.ScheduleGroup{})
		if err != nil {
			t.Fatalf("PostArchitectSchedulegroups failed: %v", err)
		}
	})
	t.Run("PostArchitectSchedules", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/architect/schedules"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostArchitectSchedules(ctx, c, &architect.Schedule{})
		if err != nil {
			t.Fatalf("PostArchitectSchedules failed: %v", err)
		}
	})
	t.Run("PostArchitectSystempromptHistory", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/architect/systemprompts/test-id/history"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostArchitectSystempromptHistory(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostArchitectSystempromptHistory failed: %v", err)
		}
	})
	t.Run("PostArchitectSystempromptResources", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/architect/systemprompts/test-id/resources"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostArchitectSystempromptResources(ctx, c, "test-id", &architect.SystemPromptAsset{})
		if err != nil {
			t.Fatalf("PostArchitectSystempromptResources failed: %v", err)
		}
	})
	t.Run("PostFlowHistory", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/test-id/history"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowHistory(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostFlowHistory failed: %v", err)
		}
	})
	t.Run("PostFlowInstancesSettingsLoglevels", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/test-id/instances/settings/loglevels"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowInstancesSettingsLoglevels(ctx, c, "test-id", &architect.FlowLogLevelRequest{}, &architect.PostFlowInstancesSettingsLoglevelsOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("PostFlowInstancesSettingsLoglevels failed: %v", err)
		}
	})
	t.Run("PostFlowVersions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/test-id/versions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowVersions(ctx, c, "test-id", map[string]map[string]any{})
		if err != nil {
			t.Fatalf("PostFlowVersions failed: %v", err)
		}
	})
	t.Run("PostFlows", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows"
		wantQuery = map[string]string{"language": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlows(ctx, c, &architect.Flow{}, &architect.PostFlowsOptions{Language: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostFlows failed: %v", err)
		}
	})
	t.Run("PostFlowsActionsCheckin", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/actions/checkin"
		wantQuery = map[string]string{"flow": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowsActionsCheckin(ctx, c, "test")
		if err != nil {
			t.Fatalf("PostFlowsActionsCheckin failed: %v", err)
		}
	})
	t.Run("PostFlowsActionsCheckout", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/actions/checkout"
		wantQuery = map[string]string{"flow": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowsActionsCheckout(ctx, c, "test")
		if err != nil {
			t.Fatalf("PostFlowsActionsCheckout failed: %v", err)
		}
	})
	t.Run("PostFlowsActionsDeactivate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/actions/deactivate"
		wantQuery = map[string]string{"flow": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowsActionsDeactivate(ctx, c, "test")
		if err != nil {
			t.Fatalf("PostFlowsActionsDeactivate failed: %v", err)
		}
	})
	t.Run("PostFlowsActionsPublish", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/actions/publish"
		wantQuery = map[string]string{"flow": "test", "version": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowsActionsPublish(ctx, c, "test", &architect.PostFlowsActionsPublishOptions{Version: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostFlowsActionsPublish failed: %v", err)
		}
	})
	t.Run("PostFlowsActionsRevert", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/actions/revert"
		wantQuery = map[string]string{"flow": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowsActionsRevert(ctx, c, "test")
		if err != nil {
			t.Fatalf("PostFlowsActionsRevert failed: %v", err)
		}
	})
	t.Run("PostFlowsActionsUnlock", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/actions/unlock"
		wantQuery = map[string]string{"flow": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowsActionsUnlock(ctx, c, "test")
		if err != nil {
			t.Fatalf("PostFlowsActionsUnlock failed: %v", err)
		}
	})
	t.Run("PostFlowsDatatableExportJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/datatables/test-id/export/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowsDatatableExportJobs(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostFlowsDatatableExportJobs failed: %v", err)
		}
	})
	t.Run("PostFlowsDatatableImportCsvJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/datatables/test-id/import/csv/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowsDatatableImportCsvJobs(ctx, c, "test-id", &architect.DataTableImportJob{})
		if err != nil {
			t.Fatalf("PostFlowsDatatableImportCsvJobs failed: %v", err)
		}
	})
	t.Run("PostFlowsDatatableImportJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/datatables/test-id/import/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowsDatatableImportJobs(ctx, c, "test-id", &architect.DataTableImportJob{})
		if err != nil {
			t.Fatalf("PostFlowsDatatableImportJobs failed: %v", err)
		}
	})
	t.Run("PostFlowsDatatableRows", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/datatables/test-id/rows"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowsDatatableRows(ctx, c, "test-id", map[string]map[string]any{})
		if err != nil {
			t.Fatalf("PostFlowsDatatableRows failed: %v", err)
		}
	})
	t.Run("PostFlowsDatatables", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/datatables"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowsDatatables(ctx, c, &architect.DataTable{})
		if err != nil {
			t.Fatalf("PostFlowsDatatables failed: %v", err)
		}
	})
	t.Run("PostFlowsExecutions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/executions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowsExecutions(ctx, c, &architect.FlowExecutionLaunchRequest{})
		if err != nil {
			t.Fatalf("PostFlowsExecutions failed: %v", err)
		}
	})
	t.Run("PostFlowsExportJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/export/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowsExportJobs(ctx, c, &architect.RegisterArchitectExportJob{})
		if err != nil {
			t.Fatalf("PostFlowsExportJobs failed: %v", err)
		}
	})
	t.Run("PostFlowsInstancesJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/instances/jobs"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowsInstancesJobs(ctx, c, &architect.ExecutionDataRequest{}, &architect.PostFlowsInstancesJobsOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PostFlowsInstancesJobs failed: %v", err)
		}
	})
	t.Run("PostFlowsInstancesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/instances/query"
		wantQuery = map[string]string{"indexOnly": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowsInstancesQuery(ctx, c, &architect.CriteriaQuery{}, &architect.PostFlowsInstancesQueryOptions{IndexOnly: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostFlowsInstancesQuery failed: %v", err)
		}
	})
	t.Run("PostFlowsJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowsJobs(ctx, c, &architect.RegisterArchitectJobRequest{})
		if err != nil {
			t.Fatalf("PostFlowsJobs failed: %v", err)
		}
	})
	t.Run("PostFlowsMilestones", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/milestones"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowsMilestones(ctx, c, &architect.FlowMilestone{})
		if err != nil {
			t.Fatalf("PostFlowsMilestones failed: %v", err)
		}
	})
	t.Run("PostFlowsOutcomes", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/outcomes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowsOutcomes(ctx, c, &architect.FlowOutcome{})
		if err != nil {
			t.Fatalf("PostFlowsOutcomes failed: %v", err)
		}
	})
	t.Run("PostFlowsValidateJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/flows/validate/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PostFlowsValidateJobs(ctx, c, &architect.RegisterArchitectValidateJob{})
		if err != nil {
			t.Fatalf("PostFlowsValidateJobs failed: %v", err)
		}
	})
	t.Run("PutArchitectEmergencygroup", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/architect/emergencygroups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PutArchitectEmergencygroup(ctx, c, "test-id", &architect.EmergencyGroup{})
		if err != nil {
			t.Fatalf("PutArchitectEmergencygroup failed: %v", err)
		}
	})
	t.Run("PutArchitectIvr", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/architect/ivrs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PutArchitectIvr(ctx, c, "test-id", &architect.IVR{})
		if err != nil {
			t.Fatalf("PutArchitectIvr failed: %v", err)
		}
	})
	t.Run("PutArchitectIvrIdentityresolution", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/architect/ivrs/test-id/identityresolution"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PutArchitectIvrIdentityresolution(ctx, c, "test-id", &architect.IVRIdentityResolutionConfig{})
		if err != nil {
			t.Fatalf("PutArchitectIvrIdentityresolution failed: %v", err)
		}
	})
	t.Run("PutArchitectPrompt", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/architect/prompts/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PutArchitectPrompt(ctx, c, "test-id", &architect.Prompt{})
		if err != nil {
			t.Fatalf("PutArchitectPrompt failed: %v", err)
		}
	})
	t.Run("PutArchitectPromptResource", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/architect/prompts/test-id/resources/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PutArchitectPromptResource(ctx, c, "test-id", "test-id", &architect.PromptAsset{})
		if err != nil {
			t.Fatalf("PutArchitectPromptResource failed: %v", err)
		}
	})
	t.Run("PutArchitectSchedule", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/architect/schedules/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PutArchitectSchedule(ctx, c, "test-id", &architect.Schedule{})
		if err != nil {
			t.Fatalf("PutArchitectSchedule failed: %v", err)
		}
	})
	t.Run("PutArchitectSchedulegroup", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/architect/schedulegroups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PutArchitectSchedulegroup(ctx, c, "test-id", &architect.ScheduleGroup{})
		if err != nil {
			t.Fatalf("PutArchitectSchedulegroup failed: %v", err)
		}
	})
	t.Run("PutArchitectSystempromptResource", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/architect/systemprompts/test-id/resources/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PutArchitectSystempromptResource(ctx, c, "test-id", "test-id", &architect.SystemPromptAsset{})
		if err != nil {
			t.Fatalf("PutArchitectSystempromptResource failed: %v", err)
		}
	})
	t.Run("PutFlow", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/flows/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PutFlow(ctx, c, "test-id", &architect.Flow{})
		if err != nil {
			t.Fatalf("PutFlow failed: %v", err)
		}
	})
	t.Run("PutFlowInstancesSettingsLoglevels", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/flows/test-id/instances/settings/loglevels"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PutFlowInstancesSettingsLoglevels(ctx, c, "test-id", &architect.FlowLogLevelRequest{}, &architect.PutFlowInstancesSettingsLoglevelsOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("PutFlowInstancesSettingsLoglevels failed: %v", err)
		}
	})
	t.Run("PutFlowsDatatable", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/flows/datatables/test-id"
		wantQuery = map[string]string{"expand": "test"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PutFlowsDatatable(ctx, c, "test-id", &architect.DataTable{}, &architect.PutFlowsDatatableOptions{Expand: client.Ptr("test")})
		if err != nil {
			t.Fatalf("PutFlowsDatatable failed: %v", err)
		}
	})
	t.Run("PutFlowsDatatableRow", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/flows/datatables/test-id/rows/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PutFlowsDatatableRow(ctx, c, "test-id", "test-id", map[string]map[string]any{})
		if err != nil {
			t.Fatalf("PutFlowsDatatableRow failed: %v", err)
		}
	})
	t.Run("PutFlowsInstancesSettingsLoglevelsDefault", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/flows/instances/settings/loglevels/default"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PutFlowsInstancesSettingsLoglevelsDefault(ctx, c, &architect.FlowLogLevelRequest{}, &architect.PutFlowsInstancesSettingsLoglevelsDefaultOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("PutFlowsInstancesSettingsLoglevelsDefault failed: %v", err)
		}
	})
	t.Run("PutFlowsMilestone", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/flows/milestones/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PutFlowsMilestone(ctx, c, "test-id", &architect.FlowMilestone{})
		if err != nil {
			t.Fatalf("PutFlowsMilestone failed: %v", err)
		}
	})
	t.Run("PutFlowsOutcome", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/flows/outcomes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := architect.PutFlowsOutcome(ctx, c, "test-id", &architect.FlowOutcome{})
		if err != nil {
			t.Fatalf("PutFlowsOutcome failed: %v", err)
		}
	})
}
