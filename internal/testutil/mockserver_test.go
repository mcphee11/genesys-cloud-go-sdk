package testutil

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMockServer_RejectsBadAuthAndMissingBearer(t *testing.T) {
	srv := NewMockServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"ok": "true"})
	}))

	// Unauthenticated API call should get 401 when RequireBearer is true.
	resp, err := http.Get(srv.Server.URL + "/api/v2/ping")
	if err != nil {
		t.Fatalf("GET /api/v2/ping: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", resp.StatusCode)
	}

	// Bad Basic credentials on /oauth/token should get 401.
	req, err := http.NewRequest(http.MethodPost, srv.Server.URL+"/oauth/token", bytes.NewBufferString("grant_type=client_credentials"))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.SetBasicAuth("wrong", "creds")
	authResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST /oauth/token: %v", err)
	}
	authResp.Body.Close()
	if authResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("auth status = %d, want 401", authResp.StatusCode)
	}
}

func TestMockServer_ReadAndWriteJSON(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}

	rec := httptest.NewRecorder()
	WriteJSON(rec, http.StatusCreated, payload{Name: "alpha"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
	var decoded payload
	if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
		t.Fatalf("decode WriteJSON output: %v", err)
	}
	if decoded.Name != "alpha" {
		t.Fatalf("decoded = %+v, want alpha", decoded)
	}

	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"name":"beta"}`))
	got := ReadJSON[payload](t, req)
	if got.Name != "beta" {
		t.Fatalf("ReadJSON = %+v, want beta", got)
	}
}
