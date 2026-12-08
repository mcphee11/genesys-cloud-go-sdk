package userrecordings

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteUserrecording calls the DELETE /api/v2/userrecordings/{recordingId} endpoint.
// Delete a user recording.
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

type GetUserrecordingOptions struct {
	Expand []string
}

// GetUserrecording calls the GET /api/v2/userrecordings/{recordingId} endpoint.
// Get a user recording.
func GetUserrecording(
	ctx context.Context,
	c *client.Client,
	recordingId string,
	opts *GetUserrecordingOptions,
) (*UserRecording, error) {
	path := "/api/v2/userrecordings/{recordingId}"
	path = strings.ReplaceAll(path, "{"+"recordingId"+"}", url.PathEscape(fmt.Sprint(recordingId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *UserRecording
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetUserrecordingTranscodingOptions struct {
	FormatId *string
}

// GetUserrecordingTranscoding calls the GET /api/v2/userrecordings/{recordingId}/transcoding endpoint.
// Download a user recording.
func GetUserrecordingTranscoding(
	ctx context.Context,
	c *client.Client,
	recordingId string,
	opts *GetUserrecordingTranscodingOptions,
) (*DownloadResponse, error) {
	path := "/api/v2/userrecordings/{recordingId}/transcoding"
	path = strings.ReplaceAll(path, "{"+"recordingId"+"}", url.PathEscape(fmt.Sprint(recordingId)))

	query := url.Values{}
	if opts != nil {
		if opts.FormatId != nil {
			query.Set("formatId", *opts.FormatId)
		}
	}
	var out *DownloadResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetUserrecordingsOptions struct {
	PageSize   *int
	PageNumber *int
	Expand     []string
}

// GetUserrecordings calls the GET /api/v2/userrecordings endpoint.
// Get a list of user recordings.
func GetUserrecordings(
	ctx context.Context,
	c *client.Client,
	opts *GetUserrecordingsOptions,
) (*UserRecordingEntityListing, error) {
	path := "/api/v2/userrecordings"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *UserRecordingEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserrecordingsAllPages fetches all pages from GetUserrecordings and concatenates Entities into a single *UserRecordingEntityListing.
func GetUserrecordingsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetUserrecordingsOptions,
) (*UserRecordingEntityListing, error) {
	var reqOpts GetUserrecordingsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetUserrecordings(
		ctx,
		c,
		&reqOpts,
	)
	if err != nil || first == nil {
		return first, err
	}

	pageCount := client.Deref(first.PageCount)
	if pageCount <= 1 || len(first.Entities) == 0 {
		first.PageNumber = client.Ptr(1)
		return first, nil
	}

	for page := 2; page <= pageCount; page++ {
		if err := ctx.Err(); err != nil {
			return first, err
		}
		reqOpts.PageNumber = client.Ptr(page)

		nextPage, err := GetUserrecordings(
			ctx,
			c,
			&reqOpts,
		)
		if err != nil {
			return first, err
		}
		if nextPage == nil || len(nextPage.Entities) == 0 {
			break
		}
		first.Entities = append(first.Entities, nextPage.Entities...)
	}
	first.PageNumber = client.Ptr(1)
	first.PageCount = client.Ptr(1)
	return first, nil
}

// GetUserrecordingsSummary calls the GET /api/v2/userrecordings/summary endpoint.
// Get user recording summary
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

type PutUserrecordingOptions struct {
	Expand []string
}

// PutUserrecording calls the PUT /api/v2/userrecordings/{recordingId} endpoint.
// Update a user recording.
func PutUserrecording(
	ctx context.Context,
	c *client.Client,
	recordingId string,
	body *UserRecording,
	opts *PutUserrecordingOptions,
) (*UserRecording, error) {
	path := "/api/v2/userrecordings/{recordingId}"
	path = strings.ReplaceAll(path, "{"+"recordingId"+"}", url.PathEscape(fmt.Sprint(recordingId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *UserRecording
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
