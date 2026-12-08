package fax

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteFaxDocument calls the DELETE /api/v2/fax/documents/{documentId} endpoint.
// Delete a fax document.
func DeleteFaxDocument(
	ctx context.Context,
	c *client.Client,
	documentId string,
) error {
	path := "/api/v2/fax/documents/{documentId}"
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetFaxDocument calls the GET /api/v2/fax/documents/{documentId} endpoint.
// Get a document.
func GetFaxDocument(
	ctx context.Context,
	c *client.Client,
	documentId string,
) (*FaxDocument, error) {
	path := "/api/v2/fax/documents/{documentId}"
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	var out *FaxDocument
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFaxDocumentContent calls the GET /api/v2/fax/documents/{documentId}/content endpoint.
// Download a fax document.
func GetFaxDocumentContent(
	ctx context.Context,
	c *client.Client,
	documentId string,
) (*DownloadResponse, error) {
	path := "/api/v2/fax/documents/{documentId}/content"
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	var out *DownloadResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetFaxDocumentsOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetFaxDocuments calls the GET /api/v2/fax/documents endpoint.
// Get a list of fax documents.
func GetFaxDocuments(
	ctx context.Context,
	c *client.Client,
	opts *GetFaxDocumentsOptions,
) (*FaxDocumentEntityListing, error) {
	path := "/api/v2/fax/documents"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *FaxDocumentEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFaxFaxIdStatus calls the GET /api/v2/fax/{faxId}/status endpoint.
// Get fax status
//
// Retrieves status for an outbound (sent) fax. Only the authenticated user who sent the fax can fetch its status; this operation does not expose inbound or other users' faxes. When the `result` field is present on the response body, it describes the terminal outcome of **transmitting** the fax to the remote endpoint (e.g. SUCCESS or FAILURE).
func GetFaxFaxIdStatus(
	ctx context.Context,
	c *client.Client,
	faxId string,
) (*OutboundFaxStatus, error) {
	path := "/api/v2/fax/{faxId}/status"
	path = strings.ReplaceAll(path, "{"+"faxId"+"}", url.PathEscape(fmt.Sprint(faxId)))

	query := url.Values{}
	var out *OutboundFaxStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFaxSettings calls the GET /api/v2/fax/settings endpoint.
// Get organization config for given organization
func GetFaxSettings(
	ctx context.Context,
	c *client.Client,
) (*FaxConfig, error) {
	path := "/api/v2/fax/settings"

	query := url.Values{}
	var out *FaxConfig
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFaxSummary calls the GET /api/v2/fax/summary endpoint.
// Get fax summary
func GetFaxSummary(
	ctx context.Context,
	c *client.Client,
) (*FaxSummary, error) {
	path := "/api/v2/fax/summary"

	query := url.Values{}
	var out *FaxSummary
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutFaxDocument calls the PUT /api/v2/fax/documents/{documentId} endpoint.
// Update a fax document.
func PutFaxDocument(
	ctx context.Context,
	c *client.Client,
	documentId string,
	body *FaxDocument,
) (*FaxDocument, error) {
	path := "/api/v2/fax/documents/{documentId}"
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	var out *FaxDocument
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutFaxSettings calls the PUT /api/v2/fax/settings endpoint.
// Update/write organization config for given organization
func PutFaxSettings(
	ctx context.Context,
	c *client.Client,
	body *FaxConfig,
) (*FaxConfig, error) {
	path := "/api/v2/fax/settings"

	query := url.Values{}
	var out *FaxConfig
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
