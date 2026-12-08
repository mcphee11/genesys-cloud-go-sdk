package backgroundassistant

import (
	"context"
	"net/url"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// PostScreenrecordingToken calls the POST /api/v2/screenrecording/token endpoint.
// Sign identifying information for screen recording
func PostScreenrecordingToken(
	ctx context.Context,
	c *client.Client,
	body *BackgroundAssistantUserAuthenticatedInfo,
) (*SignedData, error) {
	path := "/api/v2/screenrecording/token"

	query := url.Values{}
	var out *SignedData
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
