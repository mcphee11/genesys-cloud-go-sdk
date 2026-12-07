package coaching_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/coaching"
)

func TestCoachingEndpoints(t *testing.T) {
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

	t.Run("DeleteCoachingAppointment", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/coaching/appointments/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := coaching.DeleteCoachingAppointment(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteCoachingAppointment failed: %v", err)
		}
	})
	t.Run("DeleteCoachingAppointmentAnnotation", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/coaching/appointments/test-id/annotations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := coaching.DeleteCoachingAppointmentAnnotation(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteCoachingAppointmentAnnotation failed: %v", err)
		}
	})
	t.Run("GetCoachingAppointment", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/coaching/appointments/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := coaching.GetCoachingAppointment(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetCoachingAppointment failed: %v", err)
		}
	})
	t.Run("GetCoachingAppointmentAnnotation", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/coaching/appointments/test-id/annotations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := coaching.GetCoachingAppointmentAnnotation(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetCoachingAppointmentAnnotation failed: %v", err)
		}
	})
	t.Run("GetCoachingAppointmentAnnotations", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/coaching/appointments/test-id/annotations"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := coaching.GetCoachingAppointmentAnnotations(ctx, c, "test-id", &coaching.GetCoachingAppointmentAnnotationsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetCoachingAppointmentAnnotations failed: %v", err)
		}
	})
	t.Run("GetCoachingAppointmentStatuses", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/coaching/appointments/test-id/statuses"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := coaching.GetCoachingAppointmentStatuses(ctx, c, "test-id", &coaching.GetCoachingAppointmentStatusesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetCoachingAppointmentStatuses failed: %v", err)
		}
	})
	t.Run("GetCoachingAppointments", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/coaching/appointments"
		wantQuery = map[string]string{"interval": "test", "userIds": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := coaching.GetCoachingAppointments(ctx, c, []string{"val"}, &coaching.GetCoachingAppointmentsOptions{Interval: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetCoachingAppointments failed: %v", err)
		}
	})
	t.Run("GetCoachingAppointmentsMe", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/coaching/appointments/me"
		wantQuery = map[string]string{"interval": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := coaching.GetCoachingAppointmentsMe(ctx, c, &coaching.GetCoachingAppointmentsMeOptions{Interval: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetCoachingAppointmentsMe failed: %v", err)
		}
	})
	t.Run("GetCoachingNotification", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/coaching/notifications/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := coaching.GetCoachingNotification(ctx, c, "test-id", &coaching.GetCoachingNotificationOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetCoachingNotification failed: %v", err)
		}
	})
	t.Run("GetCoachingNotifications", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/coaching/notifications"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := coaching.GetCoachingNotifications(ctx, c, &coaching.GetCoachingNotificationsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetCoachingNotifications failed: %v", err)
		}
	})
	t.Run("GetCoachingScheduleslotsJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/coaching/scheduleslots/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := coaching.GetCoachingScheduleslotsJob(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetCoachingScheduleslotsJob failed: %v", err)
		}
	})
	t.Run("PatchCoachingAppointment", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/coaching/appointments/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := coaching.PatchCoachingAppointment(ctx, c, "test-id", &coaching.UpdateCoachingAppointmentRequest{})
		if err != nil {
			t.Fatalf("PatchCoachingAppointment failed: %v", err)
		}
	})
	t.Run("PatchCoachingAppointmentAnnotation", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/coaching/appointments/test-id/annotations/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := coaching.PatchCoachingAppointmentAnnotation(ctx, c, "test-id", "test-id", &coaching.CoachingAnnotation{})
		if err != nil {
			t.Fatalf("PatchCoachingAppointmentAnnotation failed: %v", err)
		}
	})
	t.Run("PatchCoachingAppointmentStatus", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/coaching/appointments/test-id/status"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := coaching.PatchCoachingAppointmentStatus(ctx, c, "test-id", &coaching.CoachingAppointmentStatusRequest{})
		if err != nil {
			t.Fatalf("PatchCoachingAppointmentStatus failed: %v", err)
		}
	})
	t.Run("PatchCoachingNotification", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/coaching/notifications/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := coaching.PatchCoachingNotification(ctx, c, "test-id", &coaching.CoachingNotification{})
		if err != nil {
			t.Fatalf("PatchCoachingNotification failed: %v", err)
		}
	})
	t.Run("PostCoachingAppointmentAnnotations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/coaching/appointments/test-id/annotations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := coaching.PostCoachingAppointmentAnnotations(ctx, c, "test-id", &coaching.CoachingAnnotationCreateRequest{})
		if err != nil {
			t.Fatalf("PostCoachingAppointmentAnnotations failed: %v", err)
		}
	})
	t.Run("PostCoachingAppointmentConversations", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/coaching/appointments/test-id/conversations"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := coaching.PostCoachingAppointmentConversations(ctx, c, "test-id", &coaching.AddConversationRequest{})
		if err != nil {
			t.Fatalf("PostCoachingAppointmentConversations failed: %v", err)
		}
	})
	t.Run("PostCoachingAppointments", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/coaching/appointments"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := coaching.PostCoachingAppointments(ctx, c, &coaching.CreateCoachingAppointmentRequest{})
		if err != nil {
			t.Fatalf("PostCoachingAppointments failed: %v", err)
		}
	})
	t.Run("PostCoachingAppointmentsAggregatesQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/coaching/appointments/aggregates/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := coaching.PostCoachingAppointmentsAggregatesQuery(ctx, c, &coaching.CoachingAppointmentAggregateRequest{})
		if err != nil {
			t.Fatalf("PostCoachingAppointmentsAggregatesQuery failed: %v", err)
		}
	})
	t.Run("PostCoachingScheduleslotsJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/coaching/scheduleslots/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := coaching.PostCoachingScheduleslotsJobs(ctx, c, &coaching.CoachingScheduleSlotsJobRequest{})
		if err != nil {
			t.Fatalf("PostCoachingScheduleslotsJobs failed: %v", err)
		}
	})
	t.Run("PostCoachingScheduleslotsQuery", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/coaching/scheduleslots/query"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := coaching.PostCoachingScheduleslotsQuery(ctx, c, &coaching.CoachingSlotsRequest{})
		if err != nil {
			t.Fatalf("PostCoachingScheduleslotsQuery failed: %v", err)
		}
	})
}
