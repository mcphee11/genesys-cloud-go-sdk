package users_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/users"
)

func TestUsersEndpoints(t *testing.T) {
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

	t.Run("DeleteUser", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/users/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.DeleteUser(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteUser failed: %v", err)
		}
	})
	t.Run("DeleteUserCustomattribute", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/users/test-id/customattributes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := users.DeleteUserCustomattribute(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteUserCustomattribute failed: %v", err)
		}
	})
	t.Run("DeleteUserExternalidAuthorityNameExternalKey", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/users/test-id/externalid/test-id/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := users.DeleteUserExternalidAuthorityNameExternalKey(ctx, c, "test-id", "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteUserExternalidAuthorityNameExternalKey failed: %v", err)
		}
	})
	t.Run("DeleteUserRoutinglanguage", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/users/test-id/routinglanguages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := users.DeleteUserRoutinglanguage(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteUserRoutinglanguage failed: %v", err)
		}
	})
	t.Run("DeleteUserRoutingskill", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/users/test-id/routingskills/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := users.DeleteUserRoutingskill(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteUserRoutingskill failed: %v", err)
		}
	})
	t.Run("DeleteUserStationAssociatedstation", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/users/test-id/station/associatedstation"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := users.DeleteUserStationAssociatedstation(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteUserStationAssociatedstation failed: %v", err)
		}
	})
	t.Run("DeleteUserStationDefaultstation", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/users/test-id/station/defaultstation"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := users.DeleteUserStationDefaultstation(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteUserStationDefaultstation failed: %v", err)
		}
	})
	t.Run("DeleteUserVerifier", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/users/test-id/verifiers/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := users.DeleteUserVerifier(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteUserVerifier failed: %v", err)
		}
	})
	t.Run("DeleteUsersCustomattributesSchema", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/users/customattributes/schemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := users.DeleteUsersCustomattributesSchema(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteUsersCustomattributesSchema failed: %v", err)
		}
	})
	t.Run("DeleteUsersMeVerifier", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/users/me/verifiers/test-id"
		wantQuery = map[string]string{"replacementDefaultVerifierId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.DeleteUsersMeVerifier(ctx, c, "test-id", &users.DeleteUsersMeVerifierOptions{ReplacementDefaultVerifierId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("DeleteUsersMeVerifier failed: %v", err)
		}
	})
	t.Run("DeleteUsersStationsMeAssociatedstation", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/users/stations/me/associatedstation"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := users.DeleteUsersStationsMeAssociatedstation(ctx, c)
		if err != nil {
			t.Fatalf("DeleteUsersStationsMeAssociatedstation failed: %v", err)
		}
	})
	t.Run("GetFieldconfig", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/fieldconfig"
		wantQuery = map[string]string{"type": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetFieldconfig(ctx, c, "test")
		if err != nil {
			t.Fatalf("GetFieldconfig failed: %v", err)
		}
	})
	t.Run("GetProfilesUsers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/profiles/users"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetProfilesUsers(ctx, c, &users.GetProfilesUsersOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetProfilesUsers failed: %v", err)
		}
	})
	t.Run("GetUser", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUser(ctx, c, "test-id", &users.GetUserOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetUser failed: %v", err)
		}
	})
	t.Run("GetUserAdjacents", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/adjacents"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUserAdjacents(ctx, c, "test-id", &users.GetUserAdjacentsOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetUserAdjacents failed: %v", err)
		}
	})
	t.Run("GetUserCallforwarding", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/callforwarding"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUserCallforwarding(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetUserCallforwarding failed: %v", err)
		}
	})
	t.Run("GetUserCustomattribute", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/customattributes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUserCustomattribute(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetUserCustomattribute failed: %v", err)
		}
	})
	t.Run("GetUserCustomattributesBulk", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/customattributes/bulk"
		wantQuery = map[string]string{"schemaIds": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := users.GetUserCustomattributesBulk(ctx, c, "test-id", []string{"val"})
		if err != nil {
			t.Fatalf("GetUserCustomattributesBulk failed: %v", err)
		}
	})
	t.Run("GetUserDirectreports", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/directreports"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := users.GetUserDirectreports(ctx, c, "test-id", &users.GetUserDirectreportsOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetUserDirectreports failed: %v", err)
		}
	})
	t.Run("GetUserExternalid", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/externalid"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := users.GetUserExternalid(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetUserExternalid failed: %v", err)
		}
	})
	t.Run("GetUserExternalidAuthorityName", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/externalid/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUserExternalidAuthorityName(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetUserExternalidAuthorityName failed: %v", err)
		}
	})
	t.Run("GetUserFavorites", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/favorites"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUserFavorites(ctx, c, "test-id", &users.GetUserFavoritesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetUserFavorites failed: %v", err)
		}
	})
	t.Run("GetUserOutofoffice", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/outofoffice"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUserOutofoffice(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetUserOutofoffice failed: %v", err)
		}
	})
	t.Run("GetUserProfile", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/profile"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUserProfile(ctx, c, "test-id", &users.GetUserProfileOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetUserProfile failed: %v", err)
		}
	})
	t.Run("GetUserProfileskills", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/profileskills"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := users.GetUserProfileskills(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetUserProfileskills failed: %v", err)
		}
	})
	t.Run("GetUserRoutinglanguages", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/routinglanguages"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUserRoutinglanguages(ctx, c, "test-id", &users.GetUserRoutinglanguagesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetUserRoutinglanguages failed: %v", err)
		}
	})
	t.Run("GetUserRoutingskills", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/routingskills"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUserRoutingskills(ctx, c, "test-id", &users.GetUserRoutingskillsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetUserRoutingskills failed: %v", err)
		}
	})
	t.Run("GetUserRoutingstatus", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/routingstatus"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUserRoutingstatus(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetUserRoutingstatus failed: %v", err)
		}
	})
	t.Run("GetUserState", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/state"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUserState(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetUserState failed: %v", err)
		}
	})
	t.Run("GetUserStation", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/station"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUserStation(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetUserStation failed: %v", err)
		}
	})
	t.Run("GetUserSuperiors", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/superiors"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := users.GetUserSuperiors(ctx, c, "test-id", &users.GetUserSuperiorsOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetUserSuperiors failed: %v", err)
		}
	})
	t.Run("GetUserTrustors", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/trustors"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUserTrustors(ctx, c, "test-id", &users.GetUserTrustorsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetUserTrustors failed: %v", err)
		}
	})
	t.Run("GetUserVerifier", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/verifiers/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUserVerifier(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetUserVerifier failed: %v", err)
		}
	})
	t.Run("GetUserVerifiers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/test-id/verifiers"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUserVerifiers(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetUserVerifiers failed: %v", err)
		}
	})
	t.Run("GetUsers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUsers(ctx, c, &users.GetUsersOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetUsers failed: %v", err)
		}
	})
	t.Run("GetUsersChatsMe", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/chats/me"
		wantQuery = map[string]string{"excludeClosed": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUsersChatsMe(ctx, c, &users.GetUsersChatsMeOptions{ExcludeClosed: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetUsersChatsMe failed: %v", err)
		}
	})
	t.Run("GetUsersCustomattributesSchema", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/customattributes/schemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUsersCustomattributesSchema(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetUsersCustomattributesSchema failed: %v", err)
		}
	})
	t.Run("GetUsersCustomattributesSchemaVersion", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/customattributes/schemas/test-id/versions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUsersCustomattributesSchemaVersion(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetUsersCustomattributesSchemaVersion failed: %v", err)
		}
	})
	t.Run("GetUsersCustomattributesSchemaVersions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/customattributes/schemas/test-id/versions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUsersCustomattributesSchemaVersions(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetUsersCustomattributesSchemaVersions failed: %v", err)
		}
	})
	t.Run("GetUsersCustomattributesSchemas", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/customattributes/schemas"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUsersCustomattributesSchemas(ctx, c)
		if err != nil {
			t.Fatalf("GetUsersCustomattributesSchemas failed: %v", err)
		}
	})
	t.Run("GetUsersCustomattributesSchemasCoretype", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/customattributes/schemas/coretypes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUsersCustomattributesSchemasCoretype(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetUsersCustomattributesSchemasCoretype failed: %v", err)
		}
	})
	t.Run("GetUsersCustomattributesSchemasCoretypes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/customattributes/schemas/coretypes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUsersCustomattributesSchemasCoretypes(ctx, c)
		if err != nil {
			t.Fatalf("GetUsersCustomattributesSchemasCoretypes failed: %v", err)
		}
	})
	t.Run("GetUsersCustomattributesSchemasLimits", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/customattributes/schemas/limits"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUsersCustomattributesSchemasLimits(ctx, c)
		if err != nil {
			t.Fatalf("GetUsersCustomattributesSchemasLimits failed: %v", err)
		}
	})
	t.Run("GetUsersDevelopmentActivities", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/development/activities"
		wantQuery = map[string]string{"userId": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUsersDevelopmentActivities(ctx, c, &users.GetUsersDevelopmentActivitiesOptions{UserId: []string{"val"}})
		if err != nil {
			t.Fatalf("GetUsersDevelopmentActivities failed: %v", err)
		}
	})
	t.Run("GetUsersDevelopmentActivitiesMe", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/development/activities/me"
		wantQuery = map[string]string{"moduleId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUsersDevelopmentActivitiesMe(ctx, c, &users.GetUsersDevelopmentActivitiesMeOptions{ModuleId: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetUsersDevelopmentActivitiesMe failed: %v", err)
		}
	})
	t.Run("GetUsersDevelopmentActivity", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/development/activities/test-id"
		wantQuery = map[string]string{"type": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUsersDevelopmentActivity(ctx, c, "test-id", "test")
		if err != nil {
			t.Fatalf("GetUsersDevelopmentActivity failed: %v", err)
		}
	})
	t.Run("GetUsersExternalidAuthorityNameExternalKey", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/externalid/test-id/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUsersExternalidAuthorityNameExternalKey(ctx, c, "test-id", "test-id", &users.GetUsersExternalidAuthorityNameExternalKeyOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetUsersExternalidAuthorityNameExternalKey failed: %v", err)
		}
	})
	t.Run("GetUsersMe", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/me"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUsersMe(ctx, c, &users.GetUsersMeOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetUsersMe failed: %v", err)
		}
	})
	t.Run("GetUsersMeVerifiers", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/me/verifiers"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUsersMeVerifiers(ctx, c)
		if err != nil {
			t.Fatalf("GetUsersMeVerifiers failed: %v", err)
		}
	})
	t.Run("GetUsersQuery", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/query"
		wantQuery = map[string]string{"cursor": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUsersQuery(ctx, c, &users.GetUsersQueryOptions{Cursor: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetUsersQuery failed: %v", err)
		}
	})
	t.Run("GetUsersSearch", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/search"
		wantQuery = map[string]string{"expand": "val", "q64": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUsersSearch(ctx, c, "test", &users.GetUsersSearchOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetUsersSearch failed: %v", err)
		}
	})
	t.Run("GetUsersStationsMe", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/users/stations/me"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.GetUsersStationsMe(ctx, c)
		if err != nil {
			t.Fatalf("GetUsersStationsMe failed: %v", err)
		}
	})
	t.Run("PatchUserCallforwarding", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/users/test-id/callforwarding"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PatchUserCallforwarding(ctx, c, "test-id", &users.CallForwarding{})
		if err != nil {
			t.Fatalf("PatchUserCallforwarding failed: %v", err)
		}
	})
	t.Run("PatchUserCustomattributes", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/users/test-id/customattributes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PatchUserCustomattributes(ctx, c, "test-id", &users.UserCustomAttributesUpdateRequest{})
		if err != nil {
			t.Fatalf("PatchUserCustomattributes failed: %v", err)
		}
	})
	t.Run("PatchUserCustomattributesBulk", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/users/test-id/customattributes/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PatchUserCustomattributesBulk(ctx, c, "test-id", []*users.UserCustomAttributesUpdateRequest{{}})
		if err != nil {
			t.Fatalf("PatchUserCustomattributesBulk failed: %v", err)
		}
	})
	t.Run("PatchUserOp", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/users/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PatchUserOp(ctx, c, "test-id", &users.UpdateUser{})
		if err != nil {
			t.Fatalf("PatchUserOp failed: %v", err)
		}
	})
	t.Run("PatchUserRoutinglanguage", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/users/test-id/routinglanguages/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PatchUserRoutinglanguage(ctx, c, "test-id", "test-id", &users.UserRoutingLanguage{})
		if err != nil {
			t.Fatalf("PatchUserRoutinglanguage failed: %v", err)
		}
	})
	t.Run("PatchUserRoutinglanguagesBulk", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/users/test-id/routinglanguages/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PatchUserRoutinglanguagesBulk(ctx, c, "test-id", []*users.UserRoutingLanguagePost{{}})
		if err != nil {
			t.Fatalf("PatchUserRoutinglanguagesBulk failed: %v", err)
		}
	})
	t.Run("PatchUserRoutingskillsBulk", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/users/test-id/routingskills/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PatchUserRoutingskillsBulk(ctx, c, "test-id", []*users.UserRoutingSkillPost{{}})
		if err != nil {
			t.Fatalf("PatchUserRoutingskillsBulk failed: %v", err)
		}
	})
	t.Run("PatchUsersBulk", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/users/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PatchUsersBulk(ctx, c, []*users.PatchUser{{}})
		if err != nil {
			t.Fatalf("PatchUsersBulk failed: %v", err)
		}
	})
	t.Run("PostUserExternalid", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/users/test-id/externalid"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := users.PostUserExternalid(ctx, c, "test-id", &users.UserExternalIdentifier{})
		if err != nil {
			t.Fatalf("PostUserExternalid failed: %v", err)
		}
	})
	t.Run("PostUserInvite", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/users/test-id/invite"
		wantQuery = map[string]string{"force": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := users.PostUserInvite(ctx, c, "test-id", &users.PostUserInviteOptions{Force: client.Ptr(true)})
		if err != nil {
			t.Fatalf("PostUserInvite failed: %v", err)
		}
	})
	t.Run("PostUserPassword", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/users/test-id/password"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := users.PostUserPassword(ctx, c, "test-id", &users.ChangePasswordRequest{})
		if err != nil {
			t.Fatalf("PostUserPassword failed: %v", err)
		}
	})
	t.Run("PostUserRoutinglanguages", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/users/test-id/routinglanguages"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PostUserRoutinglanguages(ctx, c, "test-id", &users.UserRoutingLanguagePost{})
		if err != nil {
			t.Fatalf("PostUserRoutinglanguages failed: %v", err)
		}
	})
	t.Run("PostUserRoutingskills", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/users/test-id/routingskills"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PostUserRoutingskills(ctx, c, "test-id", &users.UserRoutingSkillPost{})
		if err != nil {
			t.Fatalf("PostUserRoutingskills failed: %v", err)
		}
	})
	t.Run("PostUsers", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/users"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PostUsers(ctx, c, &users.CreateUser{})
		if err != nil {
			t.Fatalf("PostUsers failed: %v", err)
		}
	})
	t.Run("PostUsersCustomattributesSchemas", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/users/customattributes/schemas"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PostUsersCustomattributesSchemas(ctx, c, &users.DataSchema{})
		if err != nil {
			t.Fatalf("PostUsersCustomattributesSchemas failed: %v", err)
		}
	})
	t.Run("PostUsersDevelopmentActivitiesAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/users/development/activities/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PostUsersDevelopmentActivitiesAggregatesQuery(ctx, c, &users.DevelopmentActivityAggregateParam{})
		if err != nil {
			t.Fatalf("PostUsersDevelopmentActivitiesAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostUsersMePassword", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/users/me/password"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := users.PostUsersMePassword(ctx, c, &users.ChangeMyPasswordRequest{})
		if err != nil {
			t.Fatalf("PostUsersMePassword failed: %v", err)
		}
	})
	t.Run("PostUsersMeVerifiersTotp", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/users/me/verifiers/totp"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PostUsersMeVerifiersTotp(ctx, c, &users.CreateVerifierRequest{})
		if err != nil {
			t.Fatalf("PostUsersMeVerifiersTotp failed: %v", err)
		}
	})
	t.Run("PostUsersMeVerifiersTotpVerifierId", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/users/me/verifiers/totp/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := users.PostUsersMeVerifiersTotpVerifierId(ctx, c, "test-id", &users.ValidateVerifierRequest{})
		if err != nil {
			t.Fatalf("PostUsersMeVerifiersTotpVerifierId failed: %v", err)
		}
	})
	t.Run("PostUsersMeVerifiersWebauthnRegister", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/users/me/verifiers/webauthn/register"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PostUsersMeVerifiersWebauthnRegister(ctx, c, &users.FinishWebAuthnRegistrationRequest{})
		if err != nil {
			t.Fatalf("PostUsersMeVerifiersWebauthnRegister failed: %v", err)
		}
	})
	t.Run("PostUsersMeVerifiersWebauthnRegisterOptions", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/users/me/verifiers/webauthn/register/options"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PostUsersMeVerifiersWebauthnRegisterOptions(ctx, c)
		if err != nil {
			t.Fatalf("PostUsersMeVerifiersWebauthnRegisterOptions failed: %v", err)
		}
	})
	t.Run("PostUsersSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/users/search"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PostUsersSearch(ctx, c, &users.UserSearchRequest{})
		if err != nil {
			t.Fatalf("PostUsersSearch failed: %v", err)
		}
	})
	t.Run("PostUsersSearchTeamsAssign", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/users/search/teams/assign"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PostUsersSearchTeamsAssign(ctx, c, &users.UserSearchRequest{})
		if err != nil {
			t.Fatalf("PostUsersSearchTeamsAssign failed: %v", err)
		}
	})
	t.Run("PutUserCallforwarding", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/users/test-id/callforwarding"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PutUserCallforwarding(ctx, c, "test-id", &users.CallForwarding{})
		if err != nil {
			t.Fatalf("PutUserCallforwarding failed: %v", err)
		}
	})
	t.Run("PutUserCustomattributes", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/users/test-id/customattributes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PutUserCustomattributes(ctx, c, "test-id", &users.UserCustomAttributesUpdateRequest{})
		if err != nil {
			t.Fatalf("PutUserCustomattributes failed: %v", err)
		}
	})
	t.Run("PutUserOutofoffice", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/users/test-id/outofoffice"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PutUserOutofoffice(ctx, c, "test-id", &users.OutOfOffice{})
		if err != nil {
			t.Fatalf("PutUserOutofoffice failed: %v", err)
		}
	})
	t.Run("PutUserProfileskills", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/users/test-id/profileskills"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := users.PutUserProfileskills(ctx, c, "test-id", []string{"test"})
		if err != nil {
			t.Fatalf("PutUserProfileskills failed: %v", err)
		}
	})
	t.Run("PutUserRoutingskill", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/users/test-id/routingskills/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PutUserRoutingskill(ctx, c, "test-id", "test-id", &users.UserRoutingSkill{})
		if err != nil {
			t.Fatalf("PutUserRoutingskill failed: %v", err)
		}
	})
	t.Run("PutUserRoutingskillsBulk", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/users/test-id/routingskills/bulk"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PutUserRoutingskillsBulk(ctx, c, "test-id", []*users.UserRoutingSkillPost{{}})
		if err != nil {
			t.Fatalf("PutUserRoutingskillsBulk failed: %v", err)
		}
	})
	t.Run("PutUserRoutingstatus", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/users/test-id/routingstatus"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PutUserRoutingstatus(ctx, c, "test-id", &users.RoutingStatus{})
		if err != nil {
			t.Fatalf("PutUserRoutingstatus failed: %v", err)
		}
	})
	t.Run("PutUserState", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/users/test-id/state"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PutUserState(ctx, c, "test-id", &users.UserState{})
		if err != nil {
			t.Fatalf("PutUserState failed: %v", err)
		}
	})
	t.Run("PutUserStationAssociatedstationStationId", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/users/test-id/station/associatedstation/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := users.PutUserStationAssociatedstationStationId(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("PutUserStationAssociatedstationStationId failed: %v", err)
		}
	})
	t.Run("PutUserStationDefaultstationStationId", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/users/test-id/station/defaultstation/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := users.PutUserStationDefaultstationStationId(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("PutUserStationDefaultstationStationId failed: %v", err)
		}
	})
	t.Run("PutUserVerifier", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/users/test-id/verifiers/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PutUserVerifier(ctx, c, "test-id", "test-id", &users.UpdateVerifierRequest{})
		if err != nil {
			t.Fatalf("PutUserVerifier failed: %v", err)
		}
	})
	t.Run("PutUsersCustomattributesSchema", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/users/customattributes/schemas/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PutUsersCustomattributesSchema(ctx, c, "test-id", &users.DataSchema{})
		if err != nil {
			t.Fatalf("PutUsersCustomattributesSchema failed: %v", err)
		}
	})
	t.Run("PutUsersMeVerifier", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/users/me/verifiers/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := users.PutUsersMeVerifier(ctx, c, "test-id", &users.UpdateVerifierRequest{})
		if err != nil {
			t.Fatalf("PutUsersMeVerifier failed: %v", err)
		}
	})
	t.Run("PutUsersStationsMeAssociatedstationStationId", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/users/stations/me/associatedstation/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := users.PutUsersStationsMeAssociatedstationStationId(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PutUsersStationsMeAssociatedstationStationId failed: %v", err)
		}
	})
}
