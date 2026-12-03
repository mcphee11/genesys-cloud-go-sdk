//go:build integration

package genesysgo_test

import (
	"context"
	"os"
	"testing"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

func TestLiveGenesysClientInit(t *testing.T) {
	region := os.Getenv("GENESYS_REGION")
	clientID := os.Getenv("GENESYS_CLIENT_ID")
	clientSecret := os.Getenv("GENESYS_CLIENT_SECRET")

	if region == "" || clientID == "" || clientSecret == "" {
		t.Skip("set GENESYS_REGION, GENESYS_CLIENT_ID, and GENESYS_CLIENT_SECRET to run")
	}

	c := client.New(client.Config{
		Region:       region,
		ClientID:     clientID,
		ClientSecret: clientSecret,
	})

	// Call a read-only generated function from your package with context.Background() and c
	_ = context.Background()
	_ = c
}
