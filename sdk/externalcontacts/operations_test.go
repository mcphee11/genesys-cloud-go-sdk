package externalcontacts_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/externalcontacts"
)

func TestExternalcontactsEndpoints(t *testing.T) {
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

	t.Run("DeleteExternalcontactsContact", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/externalcontacts/contacts/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.DeleteExternalcontactsContact(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteExternalcontactsContact failed: %v", err)
		}
	})
	t.Run("DeleteExternalcontactsContactNote", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/externalcontacts/contacts/test-id/notes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.DeleteExternalcontactsContactNote(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteExternalcontactsContactNote failed: %v", err)
		}
	})
	t.Run("DeleteExternalcontactsContactsSchema", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/externalcontacts/contacts/schemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := externalcontacts.DeleteExternalcontactsContactsSchema(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteExternalcontactsContactsSchema failed: %v", err)
		}
	})
	t.Run("DeleteExternalcontactsExternalsource", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/externalcontacts/externalsources/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.DeleteExternalcontactsExternalsource(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteExternalcontactsExternalsource failed: %v", err)
		}
	})
	t.Run("DeleteExternalcontactsImportCsvSetting", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/externalcontacts/import/csv/settings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := externalcontacts.DeleteExternalcontactsImportCsvSetting(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteExternalcontactsImportCsvSetting failed: %v", err)
		}
	})
	t.Run("DeleteExternalcontactsImportSetting", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/externalcontacts/import/settings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := externalcontacts.DeleteExternalcontactsImportSetting(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteExternalcontactsImportSetting failed: %v", err)
		}
	})
	t.Run("DeleteExternalcontactsOrganization", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/externalcontacts/organizations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.DeleteExternalcontactsOrganization(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteExternalcontactsOrganization failed: %v", err)
		}
	})
	t.Run("DeleteExternalcontactsOrganizationNote", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/externalcontacts/organizations/test-id/notes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.DeleteExternalcontactsOrganizationNote(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteExternalcontactsOrganizationNote failed: %v", err)
		}
	})
	t.Run("DeleteExternalcontactsOrganizationTrustor", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/externalcontacts/organizations/test-id/trustor"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := externalcontacts.DeleteExternalcontactsOrganizationTrustor(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteExternalcontactsOrganizationTrustor failed: %v", err)
		}
	})
	t.Run("DeleteExternalcontactsRelationship", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/externalcontacts/relationships/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.DeleteExternalcontactsRelationship(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteExternalcontactsRelationship failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsContact", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/contacts/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsContact(ctx, c, "test-id", &externalcontacts.GetExternalcontactsContactOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetExternalcontactsContact failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsContactIdentifiers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/contacts/test-id/identifiers"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsContactIdentifiers(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetExternalcontactsContactIdentifiers failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsContactJourneySegments", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/contacts/test-id/journey/segments"
		wantQuery = map[string]string{"includeMerged": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsContactJourneySegments(ctx, c, "test-id", &externalcontacts.GetExternalcontactsContactJourneySegmentsOptions{IncludeMerged: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetExternalcontactsContactJourneySegments failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsContactJourneySessions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/contacts/test-id/journey/sessions"
		wantQuery = map[string]string{"pageSize": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsContactJourneySessions(ctx, c, "test-id", &externalcontacts.GetExternalcontactsContactJourneySessionsOptions{PageSize: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetExternalcontactsContactJourneySessions failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsContactNote", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/contacts/test-id/notes/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsContactNote(ctx, c, "test-id", "test-id", &externalcontacts.GetExternalcontactsContactNoteOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetExternalcontactsContactNote failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsContactNotes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/contacts/test-id/notes"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsContactNotes(ctx, c, "test-id", &externalcontacts.GetExternalcontactsContactNotesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetExternalcontactsContactNotes failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsContactUnresolved", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/contacts/test-id/unresolved"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsContactUnresolved(ctx, c, "test-id", &externalcontacts.GetExternalcontactsContactUnresolvedOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetExternalcontactsContactUnresolved failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsContacts", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/contacts"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsContacts(ctx, c, &externalcontacts.GetExternalcontactsContactsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetExternalcontactsContacts failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsContactsExport", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/contacts/exports/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsContactsExport(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetExternalcontactsContactsExport failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsContactsExports", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/contacts/exports"
		wantQuery = map[string]string{"divisionIds": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsContactsExports(ctx, c, &externalcontacts.GetExternalcontactsContactsExportsOptions{DivisionIds: []string{"val"}})
		if err != nil {
			t.Fatalf("GetExternalcontactsContactsExports failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsContactsSchema", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/contacts/schemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsContactsSchema(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetExternalcontactsContactsSchema failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsContactsSchemaVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/contacts/schemas/test-id/versions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsContactsSchemaVersion(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetExternalcontactsContactsSchemaVersion failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsContactsSchemaVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/contacts/schemas/test-id/versions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsContactsSchemaVersions(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetExternalcontactsContactsSchemaVersions failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsContactsSchemas", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/contacts/schemas"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsContactsSchemas(ctx, c)
		if err != nil {
			t.Fatalf("GetExternalcontactsContactsSchemas failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsContactsSchemasCoretype", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/contacts/schemas/coretypes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsContactsSchemasCoretype(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetExternalcontactsContactsSchemasCoretype failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsContactsSchemasCoretypes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/contacts/schemas/coretypes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsContactsSchemasCoretypes(ctx, c)
		if err != nil {
			t.Fatalf("GetExternalcontactsContactsSchemasCoretypes failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsContactsSchemasLimits", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/contacts/schemas/limits"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsContactsSchemasLimits(ctx, c)
		if err != nil {
			t.Fatalf("GetExternalcontactsContactsSchemasLimits failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsExternalsource", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/externalsources/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsExternalsource(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetExternalcontactsExternalsource failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsExternalsources", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/externalsources"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsExternalsources(ctx, c, &externalcontacts.GetExternalcontactsExternalsourcesOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetExternalcontactsExternalsources failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsGraphsClusterscan", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/graphs/clusterscans/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsGraphsClusterscan(ctx, c, "test-id", &externalcontacts.GetExternalcontactsGraphsClusterscanOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetExternalcontactsGraphsClusterscan failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsGraphsClusterscanCluster", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/graphs/clusterscans/test-id/clusters/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsGraphsClusterscanCluster(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetExternalcontactsGraphsClusterscanCluster failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsGraphsClusterscanClusters", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/graphs/clusterscans/test-id/clusters"
		wantQuery = map[string]string{"limit": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsGraphsClusterscanClusters(ctx, c, "test-id", &externalcontacts.GetExternalcontactsGraphsClusterscanClustersOptions{Limit: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetExternalcontactsGraphsClusterscanClusters failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsGraphsClusterscanStatistics", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/graphs/clusterscans/test-id/statistics"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsGraphsClusterscanStatistics(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetExternalcontactsGraphsClusterscanStatistics failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsGraphsClusterscans", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/graphs/clusterscans"
		wantQuery = map[string]string{"limit": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsGraphsClusterscans(ctx, c, &externalcontacts.GetExternalcontactsGraphsClusterscansOptions{Limit: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetExternalcontactsGraphsClusterscans failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsGraphsClusterscansLatest", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/graphs/clusterscans/latest"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsGraphsClusterscansLatest(ctx, c, &externalcontacts.GetExternalcontactsGraphsClusterscansLatestOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetExternalcontactsGraphsClusterscansLatest failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsGraphsClusterscansLatestStatistics", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/graphs/clusterscans/latest/statistics"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsGraphsClusterscansLatestStatistics(ctx, c)
		if err != nil {
			t.Fatalf("GetExternalcontactsGraphsClusterscansLatestStatistics failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsGraphsSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/graphs/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsGraphsSettings(ctx, c)
		if err != nil {
			t.Fatalf("GetExternalcontactsGraphsSettings failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsImportCsvSetting", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/import/csv/settings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsImportCsvSetting(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetExternalcontactsImportCsvSetting failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsImportCsvSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/import/csv/settings"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsImportCsvSettings(ctx, c, &externalcontacts.GetExternalcontactsImportCsvSettingsOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetExternalcontactsImportCsvSettings failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsImportCsvUploadDetails", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/import/csv/uploads/test-id/details"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsImportCsvUploadDetails(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetExternalcontactsImportCsvUploadDetails failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsImportCsvUploadPreview", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/import/csv/uploads/test-id/preview"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsImportCsvUploadPreview(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetExternalcontactsImportCsvUploadPreview failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsImportJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/import/jobs/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsImportJob(ctx, c, "test-id", &externalcontacts.GetExternalcontactsImportJobOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetExternalcontactsImportJob failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsImportJobs", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/import/jobs"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsImportJobs(ctx, c, &externalcontacts.GetExternalcontactsImportJobsOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetExternalcontactsImportJobs failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsImportSetting", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/import/settings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsImportSetting(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetExternalcontactsImportSetting failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsImportSettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/import/settings"
		wantQuery = map[string]string{"after": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsImportSettings(ctx, c, &externalcontacts.GetExternalcontactsImportSettingsOptions{After: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetExternalcontactsImportSettings failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsNotesExport", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/notes/exports/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsNotesExport(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetExternalcontactsNotesExport failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsNotesExports", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/notes/exports"
		wantQuery = map[string]string{"divisionIds": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsNotesExports(ctx, c, &externalcontacts.GetExternalcontactsNotesExportsOptions{DivisionIds: []string{"val"}})
		if err != nil {
			t.Fatalf("GetExternalcontactsNotesExports failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsOrganization", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/organizations/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsOrganization(ctx, c, "test-id", &externalcontacts.GetExternalcontactsOrganizationOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetExternalcontactsOrganization failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsOrganizationContacts", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/organizations/test-id/contacts"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsOrganizationContacts(ctx, c, "test-id", &externalcontacts.GetExternalcontactsOrganizationContactsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetExternalcontactsOrganizationContacts failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsOrganizationIdentifiers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/organizations/test-id/identifiers"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsOrganizationIdentifiers(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetExternalcontactsOrganizationIdentifiers failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsOrganizationNote", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/organizations/test-id/notes/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsOrganizationNote(ctx, c, "test-id", "test-id", &externalcontacts.GetExternalcontactsOrganizationNoteOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetExternalcontactsOrganizationNote failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsOrganizationNotes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/organizations/test-id/notes"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsOrganizationNotes(ctx, c, "test-id", &externalcontacts.GetExternalcontactsOrganizationNotesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetExternalcontactsOrganizationNotes failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsOrganizationRelationships", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/organizations/test-id/relationships"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsOrganizationRelationships(ctx, c, "test-id", &externalcontacts.GetExternalcontactsOrganizationRelationshipsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetExternalcontactsOrganizationRelationships failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsOrganizations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/organizations"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsOrganizations(ctx, c, &externalcontacts.GetExternalcontactsOrganizationsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetExternalcontactsOrganizations failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsOrganizationsExport", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/organizations/exports/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsOrganizationsExport(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetExternalcontactsOrganizationsExport failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsOrganizationsExports", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/organizations/exports"
		wantQuery = map[string]string{"divisionIds": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsOrganizationsExports(ctx, c, &externalcontacts.GetExternalcontactsOrganizationsExportsOptions{DivisionIds: []string{"val"}})
		if err != nil {
			t.Fatalf("GetExternalcontactsOrganizationsExports failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsOrganizationsSchema", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/organizations/schemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsOrganizationsSchema(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetExternalcontactsOrganizationsSchema failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsOrganizationsSchemaVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/organizations/schemas/test-id/versions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsOrganizationsSchemaVersion(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetExternalcontactsOrganizationsSchemaVersion failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsOrganizationsSchemaVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/organizations/schemas/test-id/versions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsOrganizationsSchemaVersions(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetExternalcontactsOrganizationsSchemaVersions failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsOrganizationsSchemas", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/organizations/schemas"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsOrganizationsSchemas(ctx, c)
		if err != nil {
			t.Fatalf("GetExternalcontactsOrganizationsSchemas failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsOrganizationsSchemasCoretype", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/organizations/schemas/coretypes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsOrganizationsSchemasCoretype(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetExternalcontactsOrganizationsSchemasCoretype failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsOrganizationsSchemasCoretypes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/organizations/schemas/coretypes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsOrganizationsSchemasCoretypes(ctx, c)
		if err != nil {
			t.Fatalf("GetExternalcontactsOrganizationsSchemasCoretypes failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsOrganizationsSchemasLimits", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/organizations/schemas/limits"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsOrganizationsSchemasLimits(ctx, c)
		if err != nil {
			t.Fatalf("GetExternalcontactsOrganizationsSchemasLimits failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsRelationship", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/relationships/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsRelationship(ctx, c, "test-id", &externalcontacts.GetExternalcontactsRelationshipOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetExternalcontactsRelationship failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsRelationshipsExport", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/relationships/exports/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsRelationshipsExport(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetExternalcontactsRelationshipsExport failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsRelationshipsExports", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/relationships/exports"
		wantQuery = map[string]string{"divisionIds": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsRelationshipsExports(ctx, c, &externalcontacts.GetExternalcontactsRelationshipsExportsOptions{DivisionIds: []string{"val"}})
		if err != nil {
			t.Fatalf("GetExternalcontactsRelationshipsExports failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsReversewhitepageslookup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/reversewhitepageslookup"
		wantQuery = map[string]string{"expand": "val", "lookupVal": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsReversewhitepageslookup(ctx, c, "test", &externalcontacts.GetExternalcontactsReversewhitepageslookupOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetExternalcontactsReversewhitepageslookup failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsScanContacts", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/scan/contacts"
		wantQuery = map[string]string{"limit": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsScanContacts(ctx, c, &externalcontacts.GetExternalcontactsScanContactsOptions{Limit: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetExternalcontactsScanContacts failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsScanContactsDivisionviewsAll", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/scan/contacts/divisionviews/all"
		wantQuery = map[string]string{"limit": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsScanContactsDivisionviewsAll(ctx, c, &externalcontacts.GetExternalcontactsScanContactsDivisionviewsAllOptions{Limit: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetExternalcontactsScanContactsDivisionviewsAll failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsScanNotes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/scan/notes"
		wantQuery = map[string]string{"limit": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsScanNotes(ctx, c, &externalcontacts.GetExternalcontactsScanNotesOptions{Limit: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetExternalcontactsScanNotes failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsScanNotesDivisionviewsAll", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/scan/notes/divisionviews/all"
		wantQuery = map[string]string{"limit": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsScanNotesDivisionviewsAll(ctx, c, &externalcontacts.GetExternalcontactsScanNotesDivisionviewsAllOptions{Limit: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetExternalcontactsScanNotesDivisionviewsAll failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsScanOrganizations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/scan/organizations"
		wantQuery = map[string]string{"limit": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsScanOrganizations(ctx, c, &externalcontacts.GetExternalcontactsScanOrganizationsOptions{Limit: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetExternalcontactsScanOrganizations failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsScanOrganizationsDivisionviewsAll", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/scan/organizations/divisionviews/all"
		wantQuery = map[string]string{"limit": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsScanOrganizationsDivisionviewsAll(ctx, c, &externalcontacts.GetExternalcontactsScanOrganizationsDivisionviewsAllOptions{Limit: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetExternalcontactsScanOrganizationsDivisionviewsAll failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsScanRelationships", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/scan/relationships"
		wantQuery = map[string]string{"limit": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsScanRelationships(ctx, c, &externalcontacts.GetExternalcontactsScanRelationshipsOptions{Limit: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetExternalcontactsScanRelationships failed: %v", err)
		}
	})
	t.Run("GetExternalcontactsScanRelationshipsDivisionviewsAll", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/externalcontacts/scan/relationships/divisionviews/all"
		wantQuery = map[string]string{"limit": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.GetExternalcontactsScanRelationshipsDivisionviewsAll(ctx, c, &externalcontacts.GetExternalcontactsScanRelationshipsDivisionviewsAllOptions{Limit: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetExternalcontactsScanRelationshipsDivisionviewsAll failed: %v", err)
		}
	})
	t.Run("PatchExternalcontactsContact", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/externalcontacts/contacts/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PatchExternalcontactsContact(ctx, c, "test-id", &externalcontacts.ExternalContactsPatchRequest{})
		if err != nil {
			t.Fatalf("PatchExternalcontactsContact failed: %v", err)
		}
	})
	t.Run("PatchExternalcontactsContactIdentifiers", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/externalcontacts/contacts/test-id/identifiers"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PatchExternalcontactsContactIdentifiers(ctx, c, "test-id", &externalcontacts.IdentifierClaimRequest{})
		if err != nil {
			t.Fatalf("PatchExternalcontactsContactIdentifiers failed: %v", err)
		}
	})
	t.Run("PatchExternalcontactsContactNote", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/externalcontacts/contacts/test-id/notes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PatchExternalcontactsContactNote(ctx, c, "test-id", "test-id", &externalcontacts.ExternalContactsPatchRequest{})
		if err != nil {
			t.Fatalf("PatchExternalcontactsContactNote failed: %v", err)
		}
	})
	t.Run("PatchExternalcontactsOrganization", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/externalcontacts/organizations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PatchExternalcontactsOrganization(ctx, c, "test-id", &externalcontacts.ExternalContactsPatchRequest{})
		if err != nil {
			t.Fatalf("PatchExternalcontactsOrganization failed: %v", err)
		}
	})
	t.Run("PatchExternalcontactsOrganizationIdentifiers", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/externalcontacts/organizations/test-id/identifiers"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PatchExternalcontactsOrganizationIdentifiers(ctx, c, "test-id", &externalcontacts.ExternalOrganizationIdentifierClaimRequest{})
		if err != nil {
			t.Fatalf("PatchExternalcontactsOrganizationIdentifiers failed: %v", err)
		}
	})
	t.Run("PatchExternalcontactsOrganizationNote", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/externalcontacts/organizations/test-id/notes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PatchExternalcontactsOrganizationNote(ctx, c, "test-id", "test-id", &externalcontacts.ExternalContactsPatchRequest{})
		if err != nil {
			t.Fatalf("PatchExternalcontactsOrganizationNote failed: %v", err)
		}
	})
	t.Run("PatchExternalcontactsRelationship", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/externalcontacts/relationships/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PatchExternalcontactsRelationship(ctx, c, "test-id", &externalcontacts.ExternalContactsPatchRequest{})
		if err != nil {
			t.Fatalf("PatchExternalcontactsRelationship failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsBulkContacts", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/bulk/contacts"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsBulkContacts(ctx, c, &externalcontacts.BulkIdsRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsBulkContacts failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsBulkContactsAdd", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/bulk/contacts/add"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsBulkContactsAdd(ctx, c, &externalcontacts.BulkContactsRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsBulkContactsAdd failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsBulkContactsDivisionviews", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/bulk/contacts/divisionviews"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsBulkContactsDivisionviews(ctx, c, &externalcontacts.BulkIdsRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsBulkContactsDivisionviews failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsBulkContactsEnrich", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/bulk/contacts/enrich"
		wantQuery = map[string]string{"dryRun": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsBulkContactsEnrich(ctx, c, &externalcontacts.BulkContactsEnrichRequest{}, &externalcontacts.PostExternalcontactsBulkContactsEnrichOptions{DryRun: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostExternalcontactsBulkContactsEnrich failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsBulkContactsRemove", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/bulk/contacts/remove"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsBulkContactsRemove(ctx, c, &externalcontacts.BulkIdsRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsBulkContactsRemove failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsBulkContactsUnresolved", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/bulk/contacts/unresolved"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsBulkContactsUnresolved(ctx, c, &externalcontacts.BulkIdsRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsBulkContactsUnresolved failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsBulkContactsUpdate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/bulk/contacts/update"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsBulkContactsUpdate(ctx, c, &externalcontacts.BulkContactsRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsBulkContactsUpdate failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsBulkNotes", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/bulk/notes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsBulkNotes(ctx, c, &externalcontacts.BulkIdsRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsBulkNotes failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsBulkNotesAdd", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/bulk/notes/add"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsBulkNotesAdd(ctx, c, &externalcontacts.BulkNotesRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsBulkNotesAdd failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsBulkNotesRemove", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/bulk/notes/remove"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsBulkNotesRemove(ctx, c, &externalcontacts.BulkIdsRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsBulkNotesRemove failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsBulkNotesUpdate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/bulk/notes/update"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsBulkNotesUpdate(ctx, c, &externalcontacts.BulkNotesRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsBulkNotesUpdate failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsBulkOrganizations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/bulk/organizations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsBulkOrganizations(ctx, c, &externalcontacts.BulkIdsRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsBulkOrganizations failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsBulkOrganizationsAdd", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/bulk/organizations/add"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsBulkOrganizationsAdd(ctx, c, &externalcontacts.BulkOrganizationsRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsBulkOrganizationsAdd failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsBulkOrganizationsDivisionviews", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/bulk/organizations/divisionviews"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsBulkOrganizationsDivisionviews(ctx, c, &externalcontacts.BulkIdsRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsBulkOrganizationsDivisionviews failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsBulkOrganizationsEnrich", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/bulk/organizations/enrich"
		wantQuery = map[string]string{"dryRun": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsBulkOrganizationsEnrich(ctx, c, &externalcontacts.BulkOrganizationsEnrichRequest{}, &externalcontacts.PostExternalcontactsBulkOrganizationsEnrichOptions{DryRun: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostExternalcontactsBulkOrganizationsEnrich failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsBulkOrganizationsRemove", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/bulk/organizations/remove"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsBulkOrganizationsRemove(ctx, c, &externalcontacts.BulkIdsRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsBulkOrganizationsRemove failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsBulkOrganizationsUpdate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/bulk/organizations/update"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsBulkOrganizationsUpdate(ctx, c, &externalcontacts.BulkOrganizationsRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsBulkOrganizationsUpdate failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsBulkRelationships", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/bulk/relationships"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsBulkRelationships(ctx, c, &externalcontacts.BulkIdsRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsBulkRelationships failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsBulkRelationshipsAdd", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/bulk/relationships/add"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsBulkRelationshipsAdd(ctx, c, &externalcontacts.BulkRelationshipsRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsBulkRelationshipsAdd failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsBulkRelationshipsRemove", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/bulk/relationships/remove"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsBulkRelationshipsRemove(ctx, c, &externalcontacts.BulkIdsRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsBulkRelationshipsRemove failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsBulkRelationshipsUpdate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/bulk/relationships/update"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsBulkRelationshipsUpdate(ctx, c, &externalcontacts.BulkRelationshipsRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsBulkRelationshipsUpdate failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsContactJourneySegments", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/contacts/test-id/journey/segments"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsContactJourneySegments(ctx, c, "test-id", &externalcontacts.UpdateSegmentAssignmentRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsContactJourneySegments failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsContactNotes", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/contacts/test-id/notes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsContactNotes(ctx, c, "test-id", &externalcontacts.Note{})
		if err != nil {
			t.Fatalf("PostExternalcontactsContactNotes failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsContactPromotion", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/contacts/test-id/promotion"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsContactPromotion(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostExternalcontactsContactPromotion failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsContacts", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/contacts"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsContacts(ctx, c, &externalcontacts.ExternalContact{})
		if err != nil {
			t.Fatalf("PostExternalcontactsContacts failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsContactsEnrich", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/contacts/enrich"
		wantQuery = map[string]string{"dryRun": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsContactsEnrich(ctx, c, &externalcontacts.ContactEnrichRequest{}, &externalcontacts.PostExternalcontactsContactsEnrichOptions{DryRun: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostExternalcontactsContactsEnrich failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsContactsExports", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/contacts/exports"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsContactsExports(ctx, c, &externalcontacts.ContactsExport{})
		if err != nil {
			t.Fatalf("PostExternalcontactsContactsExports failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsContactsMerge", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/contacts/merge"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsContactsMerge(ctx, c, &externalcontacts.MergeContactsRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsContactsMerge failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsContactsSchemas", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/contacts/schemas"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsContactsSchemas(ctx, c, &externalcontacts.DataSchema{})
		if err != nil {
			t.Fatalf("PostExternalcontactsContactsSchemas failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsContactsSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/contacts/search"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsContactsSearch(ctx, c, &externalcontacts.ContactSearchRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsContactsSearch failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsExternalsources", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/externalsources"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsExternalsources(ctx, c, &externalcontacts.ExternalSource{})
		if err != nil {
			t.Fatalf("PostExternalcontactsExternalsources failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsIdentifierlookup", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/identifierlookup"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsIdentifierlookup(ctx, c, &externalcontacts.ContactIdentifier{}, &externalcontacts.PostExternalcontactsIdentifierlookupOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("PostExternalcontactsIdentifierlookup failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsIdentifierlookupContacts", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/identifierlookup/contacts"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsIdentifierlookupContacts(ctx, c, &externalcontacts.ContactIdentifier{}, &externalcontacts.PostExternalcontactsIdentifierlookupContactsOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("PostExternalcontactsIdentifierlookupContacts failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsIdentifierlookupOrganizations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/identifierlookup/organizations"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsIdentifierlookupOrganizations(ctx, c, &externalcontacts.ExternalOrganizationIdentifier{}, &externalcontacts.PostExternalcontactsIdentifierlookupOrganizationsOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("PostExternalcontactsIdentifierlookupOrganizations failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsImportCsvJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/import/csv/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsImportCsvJobs(ctx, c, &externalcontacts.CsvJobRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsImportCsvJobs failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsImportCsvSettings", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/import/csv/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsImportCsvSettings(ctx, c, &externalcontacts.CsvSettings{})
		if err != nil {
			t.Fatalf("PostExternalcontactsImportCsvSettings failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsImportCsvUploads", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/import/csv/uploads"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsImportCsvUploads(ctx, c, &externalcontacts.CsvUploadRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsImportCsvUploads failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsImportJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/import/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsImportJobs(ctx, c, &externalcontacts.ContactImportJobRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsImportJobs failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsImportSettings", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/import/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsImportSettings(ctx, c, &externalcontacts.ContactImportSettings{})
		if err != nil {
			t.Fatalf("PostExternalcontactsImportSettings failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsMergeContacts", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/merge/contacts"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsMergeContacts(ctx, c, &externalcontacts.MergeRequest{})
		if err != nil {
			t.Fatalf("PostExternalcontactsMergeContacts failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsNotesExports", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/notes/exports"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsNotesExports(ctx, c, &externalcontacts.NotesExport{})
		if err != nil {
			t.Fatalf("PostExternalcontactsNotesExports failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsOrganizationNotes", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/organizations/test-id/notes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsOrganizationNotes(ctx, c, "test-id", &externalcontacts.Note{})
		if err != nil {
			t.Fatalf("PostExternalcontactsOrganizationNotes failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsOrganizations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/organizations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsOrganizations(ctx, c, &externalcontacts.ExternalOrganization{})
		if err != nil {
			t.Fatalf("PostExternalcontactsOrganizations failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsOrganizationsEnrich", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/organizations/enrich"
		wantQuery = map[string]string{"dryRun": "true"}
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsOrganizationsEnrich(ctx, c, &externalcontacts.ExternalOrganizationEnrichRequest{}, &externalcontacts.PostExternalcontactsOrganizationsEnrichOptions{DryRun: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostExternalcontactsOrganizationsEnrich failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsOrganizationsExports", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/organizations/exports"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsOrganizationsExports(ctx, c, &externalcontacts.OrganizationsExport{})
		if err != nil {
			t.Fatalf("PostExternalcontactsOrganizationsExports failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsOrganizationsSchemas", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/organizations/schemas"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsOrganizationsSchemas(ctx, c, &externalcontacts.DataSchema{})
		if err != nil {
			t.Fatalf("PostExternalcontactsOrganizationsSchemas failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsRelationships", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/relationships"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsRelationships(ctx, c, &externalcontacts.Relationship{})
		if err != nil {
			t.Fatalf("PostExternalcontactsRelationships failed: %v", err)
		}
	})
	t.Run("PostExternalcontactsRelationshipsExports", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/externalcontacts/relationships/exports"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PostExternalcontactsRelationshipsExports(ctx, c, &externalcontacts.RelationshipsExport{})
		if err != nil {
			t.Fatalf("PostExternalcontactsRelationshipsExports failed: %v", err)
		}
	})
	t.Run("PutExternalcontactsContact", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/externalcontacts/contacts/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PutExternalcontactsContact(ctx, c, "test-id", &externalcontacts.ExternalContact{})
		if err != nil {
			t.Fatalf("PutExternalcontactsContact failed: %v", err)
		}
	})
	t.Run("PutExternalcontactsContactNote", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/externalcontacts/contacts/test-id/notes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PutExternalcontactsContactNote(ctx, c, "test-id", "test-id", &externalcontacts.Note{})
		if err != nil {
			t.Fatalf("PutExternalcontactsContactNote failed: %v", err)
		}
	})
	t.Run("PutExternalcontactsContactsSchema", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/externalcontacts/contacts/schemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PutExternalcontactsContactsSchema(ctx, c, "test-id", &externalcontacts.DataSchema{})
		if err != nil {
			t.Fatalf("PutExternalcontactsContactsSchema failed: %v", err)
		}
	})
	t.Run("PutExternalcontactsConversation", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/externalcontacts/conversations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := externalcontacts.PutExternalcontactsConversation(ctx, c, "test-id", &externalcontacts.ConversationAssociation{})
		if err != nil {
			t.Fatalf("PutExternalcontactsConversation failed: %v", err)
		}
	})
	t.Run("PutExternalcontactsExternalsource", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/externalcontacts/externalsources/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PutExternalcontactsExternalsource(ctx, c, "test-id", &externalcontacts.ExternalSource{})
		if err != nil {
			t.Fatalf("PutExternalcontactsExternalsource failed: %v", err)
		}
	})
	t.Run("PutExternalcontactsGraphsClusterscanClusterMerge", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/externalcontacts/graphs/clusterscans/test-id/clusters/test-id/merge"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PutExternalcontactsGraphsClusterscanClusterMerge(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("PutExternalcontactsGraphsClusterscanClusterMerge failed: %v", err)
		}
	})
	t.Run("PutExternalcontactsGraphsSettings", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/externalcontacts/graphs/settings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PutExternalcontactsGraphsSettings(ctx, c, &externalcontacts.GraphSettings{})
		if err != nil {
			t.Fatalf("PutExternalcontactsGraphsSettings failed: %v", err)
		}
	})
	t.Run("PutExternalcontactsImportCsvSetting", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/externalcontacts/import/csv/settings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PutExternalcontactsImportCsvSetting(ctx, c, "test-id", &externalcontacts.CsvSettings{})
		if err != nil {
			t.Fatalf("PutExternalcontactsImportCsvSetting failed: %v", err)
		}
	})
	t.Run("PutExternalcontactsImportJob", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/externalcontacts/import/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PutExternalcontactsImportJob(ctx, c, "test-id", &externalcontacts.ContactImportJobStatusUpdateRequest{})
		if err != nil {
			t.Fatalf("PutExternalcontactsImportJob failed: %v", err)
		}
	})
	t.Run("PutExternalcontactsImportSetting", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/externalcontacts/import/settings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PutExternalcontactsImportSetting(ctx, c, "test-id", &externalcontacts.ContactImportSettings{})
		if err != nil {
			t.Fatalf("PutExternalcontactsImportSetting failed: %v", err)
		}
	})
	t.Run("PutExternalcontactsOrganization", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/externalcontacts/organizations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PutExternalcontactsOrganization(ctx, c, "test-id", &externalcontacts.ExternalOrganization{})
		if err != nil {
			t.Fatalf("PutExternalcontactsOrganization failed: %v", err)
		}
	})
	t.Run("PutExternalcontactsOrganizationNote", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/externalcontacts/organizations/test-id/notes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PutExternalcontactsOrganizationNote(ctx, c, "test-id", "test-id", &externalcontacts.Note{})
		if err != nil {
			t.Fatalf("PutExternalcontactsOrganizationNote failed: %v", err)
		}
	})
	t.Run("PutExternalcontactsOrganizationTrustorTrustorId", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/externalcontacts/organizations/test-id/trustor/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PutExternalcontactsOrganizationTrustorTrustorId(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("PutExternalcontactsOrganizationTrustorTrustorId failed: %v", err)
		}
	})
	t.Run("PutExternalcontactsOrganizationsSchema", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/externalcontacts/organizations/schemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PutExternalcontactsOrganizationsSchema(ctx, c, "test-id", &externalcontacts.DataSchema{})
		if err != nil {
			t.Fatalf("PutExternalcontactsOrganizationsSchema failed: %v", err)
		}
	})
	t.Run("PutExternalcontactsRelationship", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/externalcontacts/relationships/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := externalcontacts.PutExternalcontactsRelationship(ctx, c, "test-id", &externalcontacts.Relationship{})
		if err != nil {
			t.Fatalf("PutExternalcontactsRelationship failed: %v", err)
		}
	})
}
