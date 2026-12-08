package downloads

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

type GetDownloadOptions struct {
	ContentDisposition *string
	IssueRedirect      *bool
	RedirectToAuth     *bool
}

// GetDownload calls the GET /api/v2/downloads/{downloadId} endpoint.
// Issues a redirect to a signed secure download URL for specified download
//
// this method will issue a redirect to the url to the content
func GetDownload(
	ctx context.Context,
	c *client.Client,
	downloadId string,
	opts *GetDownloadOptions,
) (*UrlResponse, error) {
	path := "/api/v2/downloads/{downloadId}"
	path = strings.ReplaceAll(path, "{"+"downloadId"+"}", url.PathEscape(fmt.Sprint(downloadId)))

	query := url.Values{}
	if opts != nil {
		if opts.ContentDisposition != nil {
			query.Set("contentDisposition", *opts.ContentDisposition)
		}
		if opts.IssueRedirect != nil {
			query.Set("issueRedirect", fmt.Sprint(*opts.IssueRedirect))
		}
		if opts.RedirectToAuth != nil {
			query.Set("redirectToAuth", fmt.Sprint(*opts.RedirectToAuth))
		}
	}
	var out *UrlResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}
