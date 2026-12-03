package downloads

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// GetDownload: Issues a redirect to a signed secure download URL for specified download
func GetDownload(
	ctx context.Context,
	c *client.Client,
	downloadId string,
	contentDisposition string,
	issueRedirect bool,
	redirectToAuth bool,
) (*UrlResponse, error) {
	path := "/api/v2/downloads/{downloadId}"
	path = strings.ReplaceAll(path, "{"+"downloadId"+"}", url.PathEscape(fmt.Sprint(downloadId)))

	query := url.Values{}
	if contentDisposition != "" {
		query.Set("contentDisposition", contentDisposition)
	}
	query.Set("issueRedirect", fmt.Sprint(issueRedirect))
	query.Set("redirectToAuth", fmt.Sprint(redirectToAuth))
	var out *UrlResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}
