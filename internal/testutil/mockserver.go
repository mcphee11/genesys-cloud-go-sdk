package testutil

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

const (
	DefaultClientID     = "test-client-id"
	DefaultClientSecret = "test-client-secret"
)

// MockServer wraps an httptest.Server that handles Genesys OAuth client_credentials
// requests on /oauth/token and delegates all API requests to a test handler.
type MockServer struct {
	Server *httptest.Server

	AuthCalls atomic.Int32
	APICalls  atomic.Int32

	// AuthHandler optionally overrides the default /oauth/token response.
	AuthHandler http.HandlerFunc

	// RequireBearer enforces that API requests carry the latest issued Bearer token.
	RequireBearer bool

	mu         sync.RWMutex
	lastToken  string
	tokenSeq   atomic.Int64
	apiHandler http.Handler
}

// NewMockServer starts a local test server and registers t.Cleanup(Close).
func NewMockServer(t *testing.T, apiHandler http.Handler) *MockServer {
	t.Helper()

	m := &MockServer{
		RequireBearer: true,
		apiHandler:    apiHandler,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/oauth/token", m.handleAuth)
	mux.HandleFunc("/", m.handleAPI)

	m.Server = httptest.NewServer(mux)
	t.Cleanup(m.Server.Close)
	return m
}

// NewClient returns a *client.Client pointed at this mock server.
func (m *MockServer) NewClient(opts ...func(*client.Config)) *client.Client {
	cfg := client.Config{
		BaseURL:      m.Server.URL,
		AuthURL:      m.Server.URL + "/oauth/token",
		ClientID:     DefaultClientID,
		ClientSecret: DefaultClientSecret,
	}
	for _, opt := range opts {
		opt(&cfg)
	}
	return client.New(cfg)
}

// CurrentToken returns the most recently issued access token.
func (m *MockServer) CurrentToken() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.lastToken
}

func (m *MockServer) handleAuth(w http.ResponseWriter, r *http.Request) {
	m.AuthCalls.Add(1)

	if m.AuthHandler != nil {
		m.AuthHandler(w, r)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	expectedBasic := "Basic " + base64.StdEncoding.EncodeToString([]byte(DefaultClientID+":"+DefaultClientSecret))
	if r.Header.Get("Authorization") != expectedBasic {
		WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_client"})
		return
	}

	if err := r.ParseForm(); err != nil || r.Form.Get("grant_type") != "client_credentials" {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "unsupported_grant_type"})
		return
	}

	n := m.tokenSeq.Add(1)
	tok := "mock-token-" + string(rune('0'+n))
	if n > 9 {
		tok = "mock-token-many"
	}

	m.mu.Lock()
	m.lastToken = tok
	m.mu.Unlock()

	WriteJSON(w, http.StatusOK, map[string]any{
		"access_token": tok,
		"token_type":   "bearer",
		"expires_in":   3600,
	})
}

func (m *MockServer) handleAPI(w http.ResponseWriter, r *http.Request) {
	m.APICalls.Add(1)

	if m.RequireBearer {
		expected := "Bearer " + m.CurrentToken()
		if m.CurrentToken() == "" || r.Header.Get("Authorization") != expected {
			WriteJSON(w, http.StatusUnauthorized, map[string]string{"message": "bad or missing token"})
			return
		}
	}

	if m.apiHandler == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	m.apiHandler.ServeHTTP(w, r)
}

// WriteJSON writes a JSON response with the given HTTP status code.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// ReadJSON decodes a request JSON body into T, failing the test on error.
func ReadJSON[T any](t *testing.T, r *http.Request) T {
	t.Helper()
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatalf("read request body: %v", err)
	}
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("unmarshal request body %q: %v", string(raw), err)
	}
	return v
}
