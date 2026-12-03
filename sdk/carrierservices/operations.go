package carrierservices

import (
	"context"
	"net/url"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// GetCarrierservicesIntegrationsEmergencylocationsMe: Get location for the logged in user
func GetCarrierservicesIntegrationsEmergencylocationsMe(
	ctx context.Context,
	c *client.Client,
	phoneNumber string,
) (*EmergencyLocation, error) {
	path := "/api/v2/carrierservices/integrations/emergencylocations/me"

	query := url.Values{}
	if phoneNumber != "" {
		query.Set("phoneNumber", phoneNumber)
	}
	var out *EmergencyLocation
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostCarrierservicesIntegrationsEmergencylocationsMe: Set current location for the logged in user
func PostCarrierservicesIntegrationsEmergencylocationsMe(
	ctx context.Context,
	c *client.Client,
	body *EmergencyLocation,
) (*EmergencyLocation, error) {
	path := "/api/v2/carrierservices/integrations/emergencylocations/me"

	query := url.Values{}
	var out *EmergencyLocation
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
