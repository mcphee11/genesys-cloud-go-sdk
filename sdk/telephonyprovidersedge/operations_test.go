package telephonyprovidersedge_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/internal/testutil"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/telephonyprovidersedge"
)

func TestTelephonyprovidersedgeEndpoints(t *testing.T) {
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

	t.Run("DeleteTelephonyProvidersEdge", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/telephony/providers/edges/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephonyprovidersedge.DeleteTelephonyProvidersEdge(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteTelephonyProvidersEdge failed: %v", err)
		}
	})
	t.Run("DeleteTelephonyProvidersEdgeLogicalinterface", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/telephony/providers/edges/test-id/logicalinterfaces/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephonyprovidersedge.DeleteTelephonyProvidersEdgeLogicalinterface(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteTelephonyProvidersEdgeLogicalinterface failed: %v", err)
		}
	})
	t.Run("DeleteTelephonyProvidersEdgeSoftwareupdate", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/telephony/providers/edges/test-id/softwareupdate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephonyprovidersedge.DeleteTelephonyProvidersEdgeSoftwareupdate(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteTelephonyProvidersEdgeSoftwareupdate failed: %v", err)
		}
	})
	t.Run("DeleteTelephonyProvidersEdgesAlertablepresences", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/telephony/providers/edges/alertablepresences"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephonyprovidersedge.DeleteTelephonyProvidersEdgesAlertablepresences(ctx, c)
		if err != nil {
			t.Fatalf("DeleteTelephonyProvidersEdgesAlertablepresences failed: %v", err)
		}
	})
	t.Run("DeleteTelephonyProvidersEdgesCertificateauthority", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/telephony/providers/edges/certificateauthorities/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephonyprovidersedge.DeleteTelephonyProvidersEdgesCertificateauthority(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteTelephonyProvidersEdgesCertificateauthority failed: %v", err)
		}
	})
	t.Run("DeleteTelephonyProvidersEdgesDidpool", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/telephony/providers/edges/didpools/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephonyprovidersedge.DeleteTelephonyProvidersEdgesDidpool(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteTelephonyProvidersEdgesDidpool failed: %v", err)
		}
	})
	t.Run("DeleteTelephonyProvidersEdgesEdgegroup", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/telephony/providers/edges/edgegroups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephonyprovidersedge.DeleteTelephonyProvidersEdgesEdgegroup(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteTelephonyProvidersEdgesEdgegroup failed: %v", err)
		}
	})
	t.Run("DeleteTelephonyProvidersEdgesExtensionpool", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/telephony/providers/edges/extensionpools/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephonyprovidersedge.DeleteTelephonyProvidersEdgesExtensionpool(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteTelephonyProvidersEdgesExtensionpool failed: %v", err)
		}
	})
	t.Run("DeleteTelephonyProvidersEdgesPhone", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/telephony/providers/edges/phones/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephonyprovidersedge.DeleteTelephonyProvidersEdgesPhone(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteTelephonyProvidersEdgesPhone failed: %v", err)
		}
	})
	t.Run("DeleteTelephonyProvidersEdgesPhonebasesetting", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/telephony/providers/edges/phonebasesettings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephonyprovidersedge.DeleteTelephonyProvidersEdgesPhonebasesetting(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteTelephonyProvidersEdgesPhonebasesetting failed: %v", err)
		}
	})
	t.Run("DeleteTelephonyProvidersEdgesSite", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/telephony/providers/edges/sites/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephonyprovidersedge.DeleteTelephonyProvidersEdgesSite(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteTelephonyProvidersEdgesSite failed: %v", err)
		}
	})
	t.Run("DeleteTelephonyProvidersEdgesSiteOutboundroute", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/telephony/providers/edges/sites/test-id/outboundroutes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephonyprovidersedge.DeleteTelephonyProvidersEdgesSiteOutboundroute(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("DeleteTelephonyProvidersEdgesSiteOutboundroute failed: %v", err)
		}
	})
	t.Run("DeleteTelephonyProvidersEdgesTrunkbasesetting", func(t *testing.T) {
		wantMethod = "DELETE"
		wantPath = "/api/v2/telephony/providers/edges/trunkbasesettings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephonyprovidersedge.DeleteTelephonyProvidersEdgesTrunkbasesetting(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("DeleteTelephonyProvidersEdgesTrunkbasesetting failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdge", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdge(ctx, c, "test-id", &telephonyprovidersedge.GetTelephonyProvidersEdgeOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdge failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgeDiagnosticNslookup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/test-id/diagnostic/nslookup"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgeDiagnosticNslookup(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgeDiagnosticNslookup failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgeDiagnosticPing", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/test-id/diagnostic/ping"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgeDiagnosticPing(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgeDiagnosticPing failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgeDiagnosticRoute", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/test-id/diagnostic/route"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgeDiagnosticRoute(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgeDiagnosticRoute failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgeDiagnosticTracepath", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/test-id/diagnostic/tracepath"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgeDiagnosticTracepath(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgeDiagnosticTracepath failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgeLogicalinterface", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/test-id/logicalinterfaces/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgeLogicalinterface(ctx, c, "test-id", "test-id", &telephonyprovidersedge.GetTelephonyProvidersEdgeLogicalinterfaceOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgeLogicalinterface failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgeLogicalinterfaces", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/test-id/logicalinterfaces"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgeLogicalinterfaces(ctx, c, "test-id", &telephonyprovidersedge.GetTelephonyProvidersEdgeLogicalinterfacesOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgeLogicalinterfaces failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgeLogsJob", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/test-id/logs/jobs/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgeLogsJob(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgeLogsJob failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgeMetrics", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/test-id/metrics"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgeMetrics(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgeMetrics failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgePhysicalinterface", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/test-id/physicalinterfaces/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgePhysicalinterface(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgePhysicalinterface failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgePhysicalinterfaces", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/test-id/physicalinterfaces"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgePhysicalinterfaces(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgePhysicalinterfaces failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgeSetuppackage", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/test-id/setuppackage"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgeSetuppackage(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgeSetuppackage failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgeSoftwareupdate", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/test-id/softwareupdate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgeSoftwareupdate(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgeSoftwareupdate failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgeSoftwareversions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/test-id/softwareversions"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgeSoftwareversions(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgeSoftwareversions failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgeTrunks", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/test-id/trunks"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgeTrunks(ctx, c, "test-id", &telephonyprovidersedge.GetTelephonyProvidersEdgeTrunksOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgeTrunks failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdges", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdges(ctx, c, &telephonyprovidersedge.GetTelephonyProvidersEdgesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdges failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesAlertablepresences", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/alertablepresences"
		wantQuery = map[string]string{"type": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesAlertablepresences(ctx, c, &telephonyprovidersedge.GetTelephonyProvidersEdgesAlertablepresencesOptions{Type: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesAlertablepresences failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesCertificateauthorities", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/certificateauthorities"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesCertificateauthorities(ctx, c)
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesCertificateauthorities failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesCertificateauthority", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/certificateauthorities/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesCertificateauthority(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesCertificateauthority failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesDid", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/dids/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesDid(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesDid failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesDidpool", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/didpools/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesDidpool(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesDidpool failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesDidpools", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/didpools"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesDidpools(ctx, c, &telephonyprovidersedge.GetTelephonyProvidersEdgesDidpoolsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesDidpools failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesDidpoolsDids", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/didpools/dids"
		wantQuery = map[string]string{"id": "val", "type": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesDidpoolsDids(ctx, c, "test", &telephonyprovidersedge.GetTelephonyProvidersEdgesDidpoolsDidsOptions{Id: []string{"val"}})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesDidpoolsDids failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesDids", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/dids"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesDids(ctx, c, &telephonyprovidersedge.GetTelephonyProvidersEdgesDidsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesDids failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesEdgegroup", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/edgegroups/test-id"
		wantQuery = map[string]string{"expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesEdgegroup(ctx, c, "test-id", &telephonyprovidersedge.GetTelephonyProvidersEdgesEdgegroupOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesEdgegroup failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesEdgegroupEdgetrunkbase", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/edgegroups/test-id/edgetrunkbases/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesEdgegroupEdgetrunkbase(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesEdgegroupEdgetrunkbase failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesEdgegroups", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/edgegroups"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesEdgegroups(ctx, c, &telephonyprovidersedge.GetTelephonyProvidersEdgesEdgegroupsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesEdgegroups failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesEdgeversionreport", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/edgeversionreport"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesEdgeversionreport(ctx, c)
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesEdgeversionreport failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesExpired", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/expired"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesExpired(ctx, c)
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesExpired failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesExtension", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/extensions/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesExtension(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesExtension failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesExtensionpool", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/extensionpools/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesExtensionpool(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesExtensionpool failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesExtensionpools", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/extensionpools"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesExtensionpools(ctx, c, &telephonyprovidersedge.GetTelephonyProvidersEdgesExtensionpoolsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesExtensionpools failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesExtensionpoolsDivisionviews", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/extensionpools/divisionviews"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesExtensionpoolsDivisionviews(ctx, c, &telephonyprovidersedge.GetTelephonyProvidersEdgesExtensionpoolsDivisionviewsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesExtensionpoolsDivisionviews failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesExtensions", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/extensions"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesExtensions(ctx, c, &telephonyprovidersedge.GetTelephonyProvidersEdgesExtensionsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesExtensions failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesLine", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/lines/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesLine(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesLine failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesLinebasesetting", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/linebasesettings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesLinebasesetting(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesLinebasesetting failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesLinebasesettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/linebasesettings"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesLinebasesettings(ctx, c, &telephonyprovidersedge.GetTelephonyProvidersEdgesLinebasesettingsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesLinebasesettings failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesLines", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/lines"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesLines(ctx, c, &telephonyprovidersedge.GetTelephonyProvidersEdgesLinesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesLines failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesLinesTemplate", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/lines/template"
		wantQuery = map[string]string{"lineBaseSettingsId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesLinesTemplate(ctx, c, "test")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesLinesTemplate failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesLogicalinterfaces", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/logicalinterfaces"
		wantQuery = map[string]string{"edgeIds": "test", "expand": "val"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesLogicalinterfaces(ctx, c, "test", &telephonyprovidersedge.GetTelephonyProvidersEdgesLogicalinterfacesOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesLogicalinterfaces failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesMetrics", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/metrics"
		wantQuery = map[string]string{"edgeIds": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesMetrics(ctx, c, "test")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesMetrics failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesOutboundroutes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/outboundroutes"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesOutboundroutes(ctx, c, &telephonyprovidersedge.GetTelephonyProvidersEdgesOutboundroutesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesOutboundroutes failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesPhone", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/phones/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesPhone(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesPhone failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesPhonebasesetting", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/phonebasesettings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesPhonebasesetting(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesPhonebasesetting failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesPhonebasesettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/phonebasesettings"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesPhonebasesettings(ctx, c, &telephonyprovidersedge.GetTelephonyProvidersEdgesPhonebasesettingsOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesPhonebasesettings failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesPhonebasesettingsAvailablemetabases", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/phonebasesettings/availablemetabases"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesPhonebasesettingsAvailablemetabases(ctx, c, &telephonyprovidersedge.GetTelephonyProvidersEdgesPhonebasesettingsAvailablemetabasesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesPhonebasesettingsAvailablemetabases failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesPhonebasesettingsTemplate", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/phonebasesettings/template"
		wantQuery = map[string]string{"phoneMetabaseId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesPhonebasesettingsTemplate(ctx, c, "test")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesPhonebasesettingsTemplate failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesPhones", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/phones"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesPhones(ctx, c, &telephonyprovidersedge.GetTelephonyProvidersEdgesPhonesOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesPhones failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesPhonesTemplate", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/phones/template"
		wantQuery = map[string]string{"phoneBaseSettingsId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesPhonesTemplate(ctx, c, "test")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesPhonesTemplate failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesPhysicalinterfaces", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/physicalinterfaces"
		wantQuery = map[string]string{"edgeIds": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesPhysicalinterfaces(ctx, c, "test")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesPhysicalinterfaces failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesSite", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/sites/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesSite(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesSite failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesSiteNumberplan", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/sites/test-id/numberplans/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesSiteNumberplan(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesSiteNumberplan failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesSiteNumberplans", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/sites/test-id/numberplans"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesSiteNumberplans(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesSiteNumberplans failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesSiteNumberplansClassifications", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/sites/test-id/numberplans/classifications"
		wantQuery = map[string]string{"classification": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesSiteNumberplansClassifications(ctx, c, "test-id", &telephonyprovidersedge.GetTelephonyProvidersEdgesSiteNumberplansClassificationsOptions{Classification: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesSiteNumberplansClassifications failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesSiteOutboundroute", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/sites/test-id/outboundroutes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesSiteOutboundroute(ctx, c, "test-id", "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesSiteOutboundroute failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesSiteOutboundroutes", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/sites/test-id/outboundroutes"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesSiteOutboundroutes(ctx, c, "test-id", &telephonyprovidersedge.GetTelephonyProvidersEdgesSiteOutboundroutesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesSiteOutboundroutes failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesSiteSiteconnections", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/sites/test-id/siteconnections"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesSiteSiteconnections(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesSiteSiteconnections failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesSites", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/sites"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesSites(ctx, c, &telephonyprovidersedge.GetTelephonyProvidersEdgesSitesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesSites failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesSitesSearch", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/sites/search"
		wantQuery = map[string]string{"expand": "val", "q64": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesSitesSearch(ctx, c, "test", &telephonyprovidersedge.GetTelephonyProvidersEdgesSitesSearchOptions{Expand: []string{"val"}})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesSitesSearch failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesTimezones", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/timezones"
		wantQuery = map[string]string{"pageSize": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesTimezones(ctx, c, &telephonyprovidersedge.GetTelephonyProvidersEdgesTimezonesOptions{PageSize: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesTimezones failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesTrunk", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/trunks/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesTrunk(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesTrunk failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesTrunkMetrics", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/trunks/test-id/metrics"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesTrunkMetrics(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesTrunkMetrics failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesTrunkbasesetting", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/trunkbasesettings/test-id"
		wantQuery = map[string]string{"ignoreHidden": "true"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesTrunkbasesetting(ctx, c, "test-id", &telephonyprovidersedge.GetTelephonyProvidersEdgesTrunkbasesettingOptions{IgnoreHidden: client.Ptr(true)})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesTrunkbasesetting failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesTrunkbasesettings", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/trunkbasesettings"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesTrunkbasesettings(ctx, c, &telephonyprovidersedge.GetTelephonyProvidersEdgesTrunkbasesettingsOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesTrunkbasesettings failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesTrunkbasesettingsAvailablemetabases", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/trunkbasesettings/availablemetabases"
		wantQuery = map[string]string{"type": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesTrunkbasesettingsAvailablemetabases(ctx, c, &telephonyprovidersedge.GetTelephonyProvidersEdgesTrunkbasesettingsAvailablemetabasesOptions{Type: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesTrunkbasesettingsAvailablemetabases failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesTrunkbasesettingsSiteSiteId", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/trunkbasesettings/site/test-id"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesTrunkbasesettingsSiteSiteId(ctx, c, "test-id", &telephonyprovidersedge.GetTelephonyProvidersEdgesTrunkbasesettingsSiteSiteIdOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesTrunkbasesettingsSiteSiteId failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesTrunkbasesettingsTemplate", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/trunkbasesettings/template"
		wantQuery = map[string]string{"trunkMetabaseId": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesTrunkbasesettingsTemplate(ctx, c, "test")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesTrunkbasesettingsTemplate failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesTrunks", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/trunks"
		wantQuery = map[string]string{"pageNumber": "1"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesTrunks(ctx, c, &telephonyprovidersedge.GetTelephonyProvidersEdgesTrunksOptions{PageNumber: client.Ptr(1)})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesTrunks failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesTrunksMetrics", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/trunks/metrics"
		wantQuery = map[string]string{"trunkIds": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesTrunksMetrics(ctx, c, "test")
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesTrunksMetrics failed: %v", err)
		}
	})
	t.Run("GetTelephonyProvidersEdgesTrunkswithrecording", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/providers/edges/trunkswithrecording"
		wantQuery = map[string]string{"trunkType": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyProvidersEdgesTrunkswithrecording(ctx, c, &telephonyprovidersedge.GetTelephonyProvidersEdgesTrunkswithrecordingOptions{TrunkType: client.Ptr("test")})
		if err != nil {
			t.Fatalf("GetTelephonyProvidersEdgesTrunkswithrecording failed: %v", err)
		}
	})
	t.Run("GetTelephonyTrunkbasesettingMetrics", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/trunkbasesettings/test-id/metrics"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyTrunkbasesettingMetrics(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("GetTelephonyTrunkbasesettingMetrics failed: %v", err)
		}
	})
	t.Run("GetTelephonyTrunkbasesettingsMetrics", func(t *testing.T) {
		wantMethod = "GET"
		wantPath = "/api/v2/telephony/trunkbasesettings/metrics"
		wantQuery = map[string]string{"ids": "test"}
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.GetTelephonyTrunkbasesettingsMetrics(ctx, c, "test")
		if err != nil {
			t.Fatalf("GetTelephonyTrunkbasesettingsMetrics failed: %v", err)
		}
	})
	t.Run("PatchTelephonyProvidersEdgesSiteSiteconnections", func(t *testing.T) {
		wantMethod = "PATCH"
		wantPath = "/api/v2/telephony/providers/edges/sites/test-id/siteconnections"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PatchTelephonyProvidersEdgesSiteSiteconnections(ctx, c, "test-id", &telephonyprovidersedge.DisableSiteConnectionsRequest{})
		if err != nil {
			t.Fatalf("PatchTelephonyProvidersEdgesSiteSiteconnections failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgeDiagnosticNslookup", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/test-id/diagnostic/nslookup"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgeDiagnosticNslookup(ctx, c, "test-id", &telephonyprovidersedge.EdgeNetworkDiagnosticRequest{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgeDiagnosticNslookup failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgeDiagnosticPing", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/test-id/diagnostic/ping"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgeDiagnosticPing(ctx, c, "test-id", &telephonyprovidersedge.EdgeNetworkDiagnosticRequest{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgeDiagnosticPing failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgeDiagnosticRoute", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/test-id/diagnostic/route"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgeDiagnosticRoute(ctx, c, "test-id", &telephonyprovidersedge.EdgeNetworkDiagnosticRequest{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgeDiagnosticRoute failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgeDiagnosticTracepath", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/test-id/diagnostic/tracepath"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgeDiagnosticTracepath(ctx, c, "test-id", &telephonyprovidersedge.EdgeNetworkDiagnosticRequest{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgeDiagnosticTracepath failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgeLogicalinterfaces", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/test-id/logicalinterfaces"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgeLogicalinterfaces(ctx, c, "test-id", &telephonyprovidersedge.DomainLogicalInterface{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgeLogicalinterfaces failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgeLogsJobUpload", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/test-id/logs/jobs/test-id/upload"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephonyprovidersedge.PostTelephonyProvidersEdgeLogsJobUpload(ctx, c, "test-id", "test-id", &telephonyprovidersedge.EdgeLogsJobUploadRequest{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgeLogsJobUpload failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgeLogsJobs", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/test-id/logs/jobs"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgeLogsJobs(ctx, c, "test-id", &telephonyprovidersedge.EdgeLogsJobRequest{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgeLogsJobs failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgeOfflineconfiguration", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/test-id/offlineconfiguration"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgeOfflineconfiguration(ctx, c, "test-id", &telephonyprovidersedge.EdgeOfflineConfiguration{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgeOfflineconfiguration failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgeReboot", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/test-id/reboot"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgeReboot(ctx, c, "test-id", &telephonyprovidersedge.EdgeRebootParameters{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgeReboot failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgeSoftwareupdate", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/test-id/softwareupdate"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgeSoftwareupdate(ctx, c, "test-id", &telephonyprovidersedge.DomainEdgeSoftwareUpdateDto{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgeSoftwareupdate failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgeStatuscode", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/test-id/statuscode"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgeStatuscode(ctx, c, "test-id", &telephonyprovidersedge.EdgeServiceStateRequest{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgeStatuscode failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgeUnpair", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/test-id/unpair"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusOK
		respBody = "ok"
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgeUnpair(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgeUnpair failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdges", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdges(ctx, c, &telephonyprovidersedge.Edge{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdges failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgesAddressvalidation", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/addressvalidation"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgesAddressvalidation(ctx, c, &telephonyprovidersedge.ValidateAddressRequest{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgesAddressvalidation failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgesCertificateauthorities", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/certificateauthorities"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgesCertificateauthorities(ctx, c, &telephonyprovidersedge.DomainCertificateAuthority{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgesCertificateauthorities failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgesDidpools", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/didpools"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgesDidpools(ctx, c, &telephonyprovidersedge.DIDPool{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgesDidpools failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgesEdgegroups", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/edgegroups"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgesEdgegroups(ctx, c, &telephonyprovidersedge.EdgeGroup{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgesEdgegroups failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgesExtensionpools", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/extensionpools"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgesExtensionpools(ctx, c, &telephonyprovidersedge.ExtensionPool{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgesExtensionpools failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgesPhoneReboot", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/phones/test-id/reboot"
		wantQuery = nil
		wantHeaders = nil
		wantBody = false
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephonyprovidersedge.PostTelephonyProvidersEdgesPhoneReboot(ctx, c, "test-id")
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgesPhoneReboot failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgesPhonebasesettings", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/phonebasesettings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgesPhonebasesettings(ctx, c, &telephonyprovidersedge.PhoneBase{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgesPhonebasesettings failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgesPhones", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/phones"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgesPhones(ctx, c, &telephonyprovidersedge.Phone{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgesPhones failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgesPhonesReboot", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/phones/reboot"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephonyprovidersedge.PostTelephonyProvidersEdgesPhonesReboot(ctx, c, &telephonyprovidersedge.PhonesReboot{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgesPhonesReboot failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgesSiteOutboundroutes", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/sites/test-id/outboundroutes"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgesSiteOutboundroutes(ctx, c, "test-id", &telephonyprovidersedge.OutboundRouteBase{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgesSiteOutboundroutes failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgesSites", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/sites"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgesSites(ctx, c, &telephonyprovidersedge.Site{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgesSites failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgesSitesSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/sites/search"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgesSitesSearch(ctx, c, &telephonyprovidersedge.SiteSearchRequest{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgesSitesSearch failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgesTrunkbasesettings", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/trunkbasesettings"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgesTrunkbasesettings(ctx, c, &telephonyprovidersedge.TrunkBase{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgesTrunkbasesettings failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgesTrunkbasesettingsSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/trunkbasesettings/search"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgesTrunkbasesettingsSearch(ctx, c, &telephonyprovidersedge.TelephonySearchRequest{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgesTrunkbasesettingsSearch failed: %v", err)
		}
	})
	t.Run("PostTelephonyProvidersEdgesTrunksSearch", func(t *testing.T) {
		wantMethod = "POST"
		wantPath = "/api/v2/telephony/providers/edges/trunks/search"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PostTelephonyProvidersEdgesTrunksSearch(ctx, c, &telephonyprovidersedge.TelephonySearchRequest{})
		if err != nil {
			t.Fatalf("PostTelephonyProvidersEdgesTrunksSearch failed: %v", err)
		}
	})
	t.Run("PutTelephonyProvidersEdge", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/telephony/providers/edges/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PutTelephonyProvidersEdge(ctx, c, "test-id", &telephonyprovidersedge.Edge{})
		if err != nil {
			t.Fatalf("PutTelephonyProvidersEdge failed: %v", err)
		}
	})
	t.Run("PutTelephonyProvidersEdgeLogicalinterface", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/telephony/providers/edges/test-id/logicalinterfaces/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PutTelephonyProvidersEdgeLogicalinterface(ctx, c, "test-id", "test-id", &telephonyprovidersedge.DomainLogicalInterface{})
		if err != nil {
			t.Fatalf("PutTelephonyProvidersEdgeLogicalinterface failed: %v", err)
		}
	})
	t.Run("PutTelephonyProvidersEdgesAlertablepresences", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/telephony/providers/edges/alertablepresences"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusNoContent
		respBody = nil
		err := telephonyprovidersedge.PutTelephonyProvidersEdgesAlertablepresences(ctx, c, &telephonyprovidersedge.AlertablePresences{})
		if err != nil {
			t.Fatalf("PutTelephonyProvidersEdgesAlertablepresences failed: %v", err)
		}
	})
	t.Run("PutTelephonyProvidersEdgesCertificateauthority", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/telephony/providers/edges/certificateauthorities/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PutTelephonyProvidersEdgesCertificateauthority(ctx, c, "test-id", &telephonyprovidersedge.DomainCertificateAuthority{})
		if err != nil {
			t.Fatalf("PutTelephonyProvidersEdgesCertificateauthority failed: %v", err)
		}
	})
	t.Run("PutTelephonyProvidersEdgesDidpool", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/telephony/providers/edges/didpools/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PutTelephonyProvidersEdgesDidpool(ctx, c, "test-id", &telephonyprovidersedge.DIDPool{})
		if err != nil {
			t.Fatalf("PutTelephonyProvidersEdgesDidpool failed: %v", err)
		}
	})
	t.Run("PutTelephonyProvidersEdgesEdgegroup", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/telephony/providers/edges/edgegroups/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PutTelephonyProvidersEdgesEdgegroup(ctx, c, "test-id", &telephonyprovidersedge.EdgeGroup{})
		if err != nil {
			t.Fatalf("PutTelephonyProvidersEdgesEdgegroup failed: %v", err)
		}
	})
	t.Run("PutTelephonyProvidersEdgesEdgegroupEdgetrunkbase", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/telephony/providers/edges/edgegroups/test-id/edgetrunkbases/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PutTelephonyProvidersEdgesEdgegroupEdgetrunkbase(ctx, c, "test-id", "test-id", &telephonyprovidersedge.EdgeTrunkBase{})
		if err != nil {
			t.Fatalf("PutTelephonyProvidersEdgesEdgegroupEdgetrunkbase failed: %v", err)
		}
	})
	t.Run("PutTelephonyProvidersEdgesExtensionpool", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/telephony/providers/edges/extensionpools/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PutTelephonyProvidersEdgesExtensionpool(ctx, c, "test-id", &telephonyprovidersedge.ExtensionPool{})
		if err != nil {
			t.Fatalf("PutTelephonyProvidersEdgesExtensionpool failed: %v", err)
		}
	})
	t.Run("PutTelephonyProvidersEdgesPhone", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/telephony/providers/edges/phones/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PutTelephonyProvidersEdgesPhone(ctx, c, "test-id", &telephonyprovidersedge.Phone{})
		if err != nil {
			t.Fatalf("PutTelephonyProvidersEdgesPhone failed: %v", err)
		}
	})
	t.Run("PutTelephonyProvidersEdgesPhonebasesetting", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/telephony/providers/edges/phonebasesettings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PutTelephonyProvidersEdgesPhonebasesetting(ctx, c, "test-id", &telephonyprovidersedge.PhoneBase{})
		if err != nil {
			t.Fatalf("PutTelephonyProvidersEdgesPhonebasesetting failed: %v", err)
		}
	})
	t.Run("PutTelephonyProvidersEdgesSite", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/telephony/providers/edges/sites/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PutTelephonyProvidersEdgesSite(ctx, c, "test-id", &telephonyprovidersedge.Site{})
		if err != nil {
			t.Fatalf("PutTelephonyProvidersEdgesSite failed: %v", err)
		}
	})
	t.Run("PutTelephonyProvidersEdgesSiteNumberplans", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/telephony/providers/edges/sites/test-id/numberplans"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = []any{}
		_, err := telephonyprovidersedge.PutTelephonyProvidersEdgesSiteNumberplans(ctx, c, "test-id", []*telephonyprovidersedge.NumberPlan{{}})
		if err != nil {
			t.Fatalf("PutTelephonyProvidersEdgesSiteNumberplans failed: %v", err)
		}
	})
	t.Run("PutTelephonyProvidersEdgesSiteOutboundroute", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/telephony/providers/edges/sites/test-id/outboundroutes/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PutTelephonyProvidersEdgesSiteOutboundroute(ctx, c, "test-id", "test-id", &telephonyprovidersedge.OutboundRouteBase{})
		if err != nil {
			t.Fatalf("PutTelephonyProvidersEdgesSiteOutboundroute failed: %v", err)
		}
	})
	t.Run("PutTelephonyProvidersEdgesSiteSiteconnections", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/telephony/providers/edges/sites/test-id/siteconnections"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PutTelephonyProvidersEdgesSiteSiteconnections(ctx, c, "test-id", &telephonyprovidersedge.SiteConnections{})
		if err != nil {
			t.Fatalf("PutTelephonyProvidersEdgesSiteSiteconnections failed: %v", err)
		}
	})
	t.Run("PutTelephonyProvidersEdgesTrunkbasesetting", func(t *testing.T) {
		wantMethod = "PUT"
		wantPath = "/api/v2/telephony/providers/edges/trunkbasesettings/test-id"
		wantQuery = nil
		wantHeaders = nil
		wantBody = true
		respStatus = http.StatusOK
		respBody = map[string]any{}
		_, err := telephonyprovidersedge.PutTelephonyProvidersEdgesTrunkbasesetting(ctx, c, "test-id", &telephonyprovidersedge.TrunkBase{})
		if err != nil {
			t.Fatalf("PutTelephonyProvidersEdgesTrunkbasesetting failed: %v", err)
		}
	})
}
