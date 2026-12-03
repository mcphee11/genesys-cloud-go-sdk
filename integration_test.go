//go:build integration

package genesysgo_test

import (
	"context"
	"os"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

func TestLiveGenesysClientInit(t *testing.T) {
	baseURL := os.Getenv("GENESYS_BASE_URL")
	authURL := os.Getenv("GENESYS_AUTH_URL")
	clientID := os.Getenv("GENESYS_CLIENT_ID")
	clientSecret := os.Getenv("GENESYS_CLIENT_SECRET")

	if baseURL == "" || authURL == "" || clientID == "" || clientSecret == "" {
		t.Skip("set GENESYS_BASE_URL, GENESYS_AUTH_URL, GENESYS_CLIENT_ID, and GENESYS_CLIENT_SECRET to run")
	}

	c := client.New(client.Config{
		BaseURL:      baseURL,
		AuthURL:      authURL,
		ClientID:     clientID,
		ClientSecret: clientSecret,
	})

	// Call a read-only generated function from your package with context.Background() and c
	_ = context.Background()
	_ = c
}
