package userrecordings

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteUserrecording: Delete a user recording.
func DeleteUserrecording(
	ctx context.Context,
	c *client.Client,
	recordingId string,
) error {
	path := "/api/v2/userrecordings/{recordingId}"
	path = strings.ReplaceAll(path, "{"+"recordingId"+"}", url.PathEscape(fmt.Sprint(recordingId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetUserrecording: Get a user recording.
func GetUserrecording(
	ctx context.Context,
	c *client.Client,
	recordingId string,
	expand []string,
) (*UserRecording, error) {
	path := "/api/v2/userrecordings/{recordingId}"
	path = strings.ReplaceAll(path, "{"+"recordingId"+"}", url.PathEscape(fmt.Sprint(recordingId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *UserRecording
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserrecordingTranscoding: Download a user recording.
func GetUserrecordingTranscoding(
	ctx context.Context,
	c *client.Client,
	recordingId string,
	formatId string,
) (*DownloadResponse, error) {
	path := "/api/v2/userrecordings/{recordingId}/transcoding"
	path = strings.ReplaceAll(path, "{"+"recordingId"+"}", url.PathEscape(fmt.Sprint(recordingId)))

	query := url.Values{}
	if formatId != "" {
		query.Set("formatId", formatId)
	}
	var out *DownloadResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserrecordings: Get a list of user recordings.
func GetUserrecordings(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	expand []string,
) (*UserRecordingEntityListing, error) {
	path := "/api/v2/userrecordings"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *UserRecordingEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserrecordingsSummary: Get user recording summary
func GetUserrecordingsSummary(
	ctx context.Context,
	c *client.Client,
) (*FaxSummary, error) {
	path := "/api/v2/userrecordings/summary"

	query := url.Values{}
	var out *FaxSummary
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutUserrecording: Update a user recording.
func PutUserrecording(
	ctx context.Context,
	c *client.Client,
	recordingId string,
	expand []string,
	body *UserRecording,
) (*UserRecording, error) {
	path := "/api/v2/userrecordings/{recordingId}"
	path = strings.ReplaceAll(path, "{"+"recordingId"+"}", url.PathEscape(fmt.Sprint(recordingId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *UserRecording
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
