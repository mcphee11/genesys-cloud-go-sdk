package uploads

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// PostIntegrationsActionDraftFunctionUpload calls the POST /api/v2/integrations/actions/{actionId}/draft/function/upload endpoint.
// Create upload presigned URL for draft function package file.
func PostIntegrationsActionDraftFunctionUpload(
	ctx context.Context,
	c *client.Client,
	actionId string,
	body *FunctionUploadRequest,
) (*FunctionUploadResponse, error) {
	path := "/api/v2/integrations/actions/{actionId}/draft/function/upload"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	var out *FunctionUploadResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLanguageunderstandingMinerUploads calls the POST /api/v2/languageunderstanding/miners/{minerId}/uploads endpoint.
// Creates a presigned URL for uploading a chat corpus which will be used for mining by intent miner
func PostLanguageunderstandingMinerUploads(
	ctx context.Context,
	c *client.Client,
	minerId string,
	body *Empty,
) (*UploadUrlResponse, error) {
	path := "/api/v2/languageunderstanding/miners/{minerId}/uploads"
	path = strings.ReplaceAll(path, "{"+"minerId"+"}", url.PathEscape(fmt.Sprint(minerId)))

	query := url.Values{}
	var out *UploadUrlResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUploadsLearningCoverart calls the POST /api/v2/uploads/learning/coverart endpoint.
// Generates pre-signed URL to upload cover art for learning modules
func PostUploadsLearningCoverart(
	ctx context.Context,
	c *client.Client,
	body *LearningCoverArtUploadUrlRequest,
) (*UploadUrlResponse, error) {
	path := "/api/v2/uploads/learning/coverart"

	query := url.Values{}
	var out *UploadUrlResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUploadsPublicassetsImages calls the POST /api/v2/uploads/publicassets/images endpoint.
// Creates presigned url for uploading a public asset image
func PostUploadsPublicassetsImages(
	ctx context.Context,
	c *client.Client,
	body *UploadUrlRequest,
) (*UploadUrlResponse, error) {
	path := "/api/v2/uploads/publicassets/images"

	query := url.Values{}
	var out *UploadUrlResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUploadsRecordings calls the POST /api/v2/uploads/recordings endpoint.
// Creates presigned url for uploading a recording file
func PostUploadsRecordings(
	ctx context.Context,
	c *client.Client,
	body *UploadUrlRequest,
) (*UploadUrlResponse, error) {
	path := "/api/v2/uploads/recordings"

	query := url.Values{}
	var out *UploadUrlResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUploadsWorkforcemanagementHistoricaldataCsv calls the POST /api/v2/uploads/workforcemanagement/historicaldata/csv endpoint.
// Creates presigned url for uploading WFM historical data file. Requires data in csv format.
func PostUploadsWorkforcemanagementHistoricaldataCsv(
	ctx context.Context,
	c *client.Client,
	body *UploadUrlRequest,
) (*UploadUrlResponse, error) {
	path := "/api/v2/uploads/workforcemanagement/historicaldata/csv"

	query := url.Values{}
	var out *UploadUrlResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
