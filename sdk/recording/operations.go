package recording

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteConversationRecordingAnnotation calls the DELETE /api/v2/conversations/{conversationId}/recordings/{recordingId}/annotations/{annotationId} endpoint.
// Delete annotation
func DeleteConversationRecordingAnnotation(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	recordingId string,
	annotationId string,
) error {
	path := "/api/v2/conversations/{conversationId}/recordings/{recordingId}/annotations/{annotationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"recordingId"+"}", url.PathEscape(fmt.Sprint(recordingId)))
	path = strings.ReplaceAll(path, "{"+"annotationId"+"}", url.PathEscape(fmt.Sprint(annotationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOrphanrecording calls the DELETE /api/v2/orphanrecordings/{orphanId} endpoint.
// Deletes a single orphan recording
func DeleteOrphanrecording(
	ctx context.Context,
	c *client.Client,
	orphanId string,
) (*OrphanRecording, error) {
	path := "/api/v2/orphanrecordings/{orphanId}"
	path = strings.ReplaceAll(path, "{"+"orphanId"+"}", url.PathEscape(fmt.Sprint(orphanId)))

	query := url.Values{}
	var out *OrphanRecording
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteRecordingCrossplatformMediaretentionpolicies calls the DELETE /api/v2/recording/crossplatform/mediaretentionpolicies endpoint.
// Delete media retention policies
//
// Bulk delete of media retention policies, this will only delete the polices that match the ids specified in the query param.
func DeleteRecordingCrossplatformMediaretentionpolicies(
	ctx context.Context,
	c *client.Client,
	ids string,
) error {
	path := "/api/v2/recording/crossplatform/mediaretentionpolicies"

	query := url.Values{}
	if ids != "" {
		query.Set("ids", ids)
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRecordingCrossplatformMediaretentionpolicy calls the DELETE /api/v2/recording/crossplatform/mediaretentionpolicies/{policyId} endpoint.
// Delete a media retention policy
func DeleteRecordingCrossplatformMediaretentionpolicy(
	ctx context.Context,
	c *client.Client,
	policyId string,
) error {
	path := "/api/v2/recording/crossplatform/mediaretentionpolicies/{policyId}"
	path = strings.ReplaceAll(path, "{"+"policyId"+"}", url.PathEscape(fmt.Sprint(policyId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRecordingJob calls the DELETE /api/v2/recording/jobs/{jobId} endpoint.
// Delete the recording bulk job
func DeleteRecordingJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/recording/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRecordingMediaretentionpolicies calls the DELETE /api/v2/recording/mediaretentionpolicies endpoint.
// Delete media retention policies
//
// Bulk delete of media retention policies, this will only delete the polices that match the ids specified in the query param.
func DeleteRecordingMediaretentionpolicies(
	ctx context.Context,
	c *client.Client,
	ids string,
) error {
	path := "/api/v2/recording/mediaretentionpolicies"

	query := url.Values{}
	if ids != "" {
		query.Set("ids", ids)
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRecordingMediaretentionpolicy calls the DELETE /api/v2/recording/mediaretentionpolicies/{policyId} endpoint.
// Delete a media retention policy
func DeleteRecordingMediaretentionpolicy(
	ctx context.Context,
	c *client.Client,
	policyId string,
) error {
	path := "/api/v2/recording/mediaretentionpolicies/{policyId}"
	path = strings.ReplaceAll(path, "{"+"policyId"+"}", url.PathEscape(fmt.Sprint(policyId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type GetConversationRecordingOptions struct {
	FormatId        *string
	EmailFormatId   *string
	ChatFormatId    *string
	MessageFormatId *string
	Download        *bool
	FileName        *string
	Locale          *string
	MediaFormats    []string
}

// GetConversationRecording calls the GET /api/v2/conversations/{conversationId}/recordings/{recordingId} endpoint.
// Gets a specific recording.
//
// Bookmark annotations will be excluded if recording:annotation:view permission is missing. If the recording:recording:viewSensitiveData permission is missing and the organization has sensitive data redaction enabled, recordings with sensitive data will be redacted.
func GetConversationRecording(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	recordingId string,
	opts *GetConversationRecordingOptions,
) (*Recording, error) {
	path := "/api/v2/conversations/{conversationId}/recordings/{recordingId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"recordingId"+"}", url.PathEscape(fmt.Sprint(recordingId)))

	query := url.Values{}
	if opts != nil {
		if opts.FormatId != nil {
			query.Set("formatId", *opts.FormatId)
		}
		if opts.EmailFormatId != nil {
			query.Set("emailFormatId", *opts.EmailFormatId)
		}
		if opts.ChatFormatId != nil {
			query.Set("chatFormatId", *opts.ChatFormatId)
		}
		if opts.MessageFormatId != nil {
			query.Set("messageFormatId", *opts.MessageFormatId)
		}
		if opts.Download != nil {
			query.Set("download", fmt.Sprint(*opts.Download))
		}
		if opts.FileName != nil {
			query.Set("fileName", *opts.FileName)
		}
		if opts.Locale != nil {
			query.Set("locale", *opts.Locale)
		}
		for _, v := range opts.MediaFormats {
			if v != "" {
				query.Add("mediaFormats", v)
			}
		}
	}
	var out *Recording
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationRecordingAnnotation calls the GET /api/v2/conversations/{conversationId}/recordings/{recordingId}/annotations/{annotationId} endpoint.
// Get annotation
func GetConversationRecordingAnnotation(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	recordingId string,
	annotationId string,
) (*Annotation, error) {
	path := "/api/v2/conversations/{conversationId}/recordings/{recordingId}/annotations/{annotationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"recordingId"+"}", url.PathEscape(fmt.Sprint(recordingId)))
	path = strings.ReplaceAll(path, "{"+"annotationId"+"}", url.PathEscape(fmt.Sprint(annotationId)))

	query := url.Values{}
	var out *Annotation
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationRecordingAnnotations calls the GET /api/v2/conversations/{conversationId}/recordings/{recordingId}/annotations endpoint.
// Get annotations for recording
func GetConversationRecordingAnnotations(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	recordingId string,
) ([]*Annotation, error) {
	path := "/api/v2/conversations/{conversationId}/recordings/{recordingId}/annotations"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"recordingId"+"}", url.PathEscape(fmt.Sprint(recordingId)))

	query := url.Values{}
	var out []*Annotation
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationRecordingmetadata calls the GET /api/v2/conversations/{conversationId}/recordingmetadata endpoint.
// Get recording metadata for a conversation. Does not return playable media nor system annotations. Bookmark annotations will be excluded if either recording:recording:view or recording:annotation:view permission is missing.
func GetConversationRecordingmetadata(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) ([]*RecordingMetadata, error) {
	path := "/api/v2/conversations/{conversationId}/recordingmetadata"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out []*RecordingMetadata
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationRecordingmetadataRecordingId calls the GET /api/v2/conversations/{conversationId}/recordingmetadata/{recordingId} endpoint.
// Get metadata for a specific recording. Does not return playable media. Bookmark annotations will be excluded if either recording:recording:view or recording:annotation:view permission is missing.
func GetConversationRecordingmetadataRecordingId(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	recordingId string,
) (*RecordingMetadata, error) {
	path := "/api/v2/conversations/{conversationId}/recordingmetadata/{recordingId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"recordingId"+"}", url.PathEscape(fmt.Sprint(recordingId)))

	query := url.Values{}
	var out *RecordingMetadata
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationRecordingsOptions struct {
	MaxWaitMs                                  *int
	FormatId                                   *string
	MediaFormats                               []string
	Locale                                     *string
	IncludePauseAnnotationsForScreenRecordings *bool
}

// GetConversationRecordings calls the GET /api/v2/conversations/{conversationId}/recordings endpoint.
// Get all of a Conversation's Recordings.
//
// Bookmark annotations will be excluded if recording:annotation:view permission is missing. If the recording:recording:viewSensitiveData permission is missing and the organization has sensitive data redaction enabled, recordings with sensitive data will be redacted.
func GetConversationRecordings(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	opts *GetConversationRecordingsOptions,
) ([]*Recording, error) {
	path := "/api/v2/conversations/{conversationId}/recordings"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	if opts != nil {
		if opts.MaxWaitMs != nil {
			query.Set("maxWaitMs", fmt.Sprint(*opts.MaxWaitMs))
		}
		if opts.FormatId != nil {
			query.Set("formatId", *opts.FormatId)
		}
		for _, v := range opts.MediaFormats {
			if v != "" {
				query.Add("mediaFormats", v)
			}
		}
		if opts.Locale != nil {
			query.Set("locale", *opts.Locale)
		}
		if opts.IncludePauseAnnotationsForScreenRecordings != nil {
			query.Set("includePauseAnnotationsForScreenRecordings", fmt.Sprint(*opts.IncludePauseAnnotationsForScreenRecordings))
		}
	}
	var out []*Recording
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrphanrecording calls the GET /api/v2/orphanrecordings/{orphanId} endpoint.
// Gets a single orphan recording
func GetOrphanrecording(
	ctx context.Context,
	c *client.Client,
	orphanId string,
) (*OrphanRecording, error) {
	path := "/api/v2/orphanrecordings/{orphanId}"
	path = strings.ReplaceAll(path, "{"+"orphanId"+"}", url.PathEscape(fmt.Sprint(orphanId)))

	query := url.Values{}
	var out *OrphanRecording
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetOrphanrecordingMediaOptions struct {
	FormatId        *string
	EmailFormatId   *string
	ChatFormatId    *string
	MessageFormatId *string
	Download        *bool
	FileName        *string
	Locale          *string
	MediaFormats    []string
}

// GetOrphanrecordingMedia calls the GET /api/v2/orphanrecordings/{orphanId}/media endpoint.
// Gets the media of a single orphan recording
//
// A 202 response means the orphaned media is currently transcoding and will be available shortly.A 200 response denotes the transcoded orphan media is available now and is contained in the response body.
func GetOrphanrecordingMedia(
	ctx context.Context,
	c *client.Client,
	orphanId string,
	opts *GetOrphanrecordingMediaOptions,
) (*Recording, error) {
	path := "/api/v2/orphanrecordings/{orphanId}/media"
	path = strings.ReplaceAll(path, "{"+"orphanId"+"}", url.PathEscape(fmt.Sprint(orphanId)))

	query := url.Values{}
	if opts != nil {
		if opts.FormatId != nil {
			query.Set("formatId", *opts.FormatId)
		}
		if opts.EmailFormatId != nil {
			query.Set("emailFormatId", *opts.EmailFormatId)
		}
		if opts.ChatFormatId != nil {
			query.Set("chatFormatId", *opts.ChatFormatId)
		}
		if opts.MessageFormatId != nil {
			query.Set("messageFormatId", *opts.MessageFormatId)
		}
		if opts.Download != nil {
			query.Set("download", fmt.Sprint(*opts.Download))
		}
		if opts.FileName != nil {
			query.Set("fileName", *opts.FileName)
		}
		if opts.Locale != nil {
			query.Set("locale", *opts.Locale)
		}
		for _, v := range opts.MediaFormats {
			if v != "" {
				query.Add("mediaFormats", v)
			}
		}
	}
	var out *Recording
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetOrphanrecordingsOptions struct {
	PageSize        *int
	PageNumber      *int
	SortBy          *string
	Expand          []string
	NextPage        *string
	PreviousPage    *string
	HasConversation *bool
	Media           *string
}

// GetOrphanrecordings calls the GET /api/v2/orphanrecordings endpoint.
// Gets all orphan recordings. When querying without 'hasConversation = true', the results are capped at 500 orphan recordings
func GetOrphanrecordings(
	ctx context.Context,
	c *client.Client,
	opts *GetOrphanrecordingsOptions,
) (*OrphanRecordingListing, error) {
	path := "/api/v2/orphanrecordings"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
		if opts.HasConversation != nil {
			query.Set("hasConversation", fmt.Sprint(*opts.HasConversation))
		}
		if opts.Media != nil {
			query.Set("media", *opts.Media)
		}
	}
	var out *OrphanRecordingListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrphanrecordingsAllPages fetches all pages from GetOrphanrecordings and concatenates Entities into a single *OrphanRecordingListing.
func GetOrphanrecordingsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOrphanrecordingsOptions,
) (*OrphanRecordingListing, error) {
	var reqOpts GetOrphanrecordingsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOrphanrecordings(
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

		nextPage, err := GetOrphanrecordings(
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

// GetRecordingBatchrequest calls the GET /api/v2/recording/batchrequests/{jobId} endpoint.
// Get the status and results for a batch request job, only the user that submitted the job may retrieve results. Each result may contain either a URL to a recording or an error; additionally, a recording could be associated with multiple results.
func GetRecordingBatchrequest(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*BatchDownloadJobStatusResult, error) {
	path := "/api/v2/recording/batchrequests/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *BatchDownloadJobStatusResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRecordingCrossplatformMediaretentionpoliciesOptions struct {
	PageSize            *int
	PageNumber          *int
	SortBy              *string
	Expand              []string
	NextPage            *string
	PreviousPage        *string
	Name                *string
	Enabled             *bool
	Summary             *bool
	HasErrors           *bool
	DeleteDaysThreshold *int
}

// GetRecordingCrossplatformMediaretentionpolicies calls the GET /api/v2/recording/crossplatform/mediaretentionpolicies endpoint.
// Gets media retention policy list with query options to filter on name and enabled.
//
// for a less verbose response, add summary=true to this endpoint
func GetRecordingCrossplatformMediaretentionpolicies(
	ctx context.Context,
	c *client.Client,
	opts *GetRecordingCrossplatformMediaretentionpoliciesOptions,
) (*PolicyEntityListing, error) {
	path := "/api/v2/recording/crossplatform/mediaretentionpolicies"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.Enabled != nil {
			query.Set("enabled", fmt.Sprint(*opts.Enabled))
		}
		if opts.Summary != nil {
			query.Set("summary", fmt.Sprint(*opts.Summary))
		}
		if opts.HasErrors != nil {
			query.Set("hasErrors", fmt.Sprint(*opts.HasErrors))
		}
		if opts.DeleteDaysThreshold != nil {
			query.Set("deleteDaysThreshold", fmt.Sprint(*opts.DeleteDaysThreshold))
		}
	}
	var out *PolicyEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRecordingCrossplatformMediaretentionpoliciesAllPages fetches all pages from GetRecordingCrossplatformMediaretentionpolicies and concatenates Entities into a single *PolicyEntityListing.
func GetRecordingCrossplatformMediaretentionpoliciesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetRecordingCrossplatformMediaretentionpoliciesOptions,
) (*PolicyEntityListing, error) {
	var reqOpts GetRecordingCrossplatformMediaretentionpoliciesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRecordingCrossplatformMediaretentionpolicies(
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

		nextPage, err := GetRecordingCrossplatformMediaretentionpolicies(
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

// GetRecordingCrossplatformMediaretentionpolicy calls the GET /api/v2/recording/crossplatform/mediaretentionpolicies/{policyId} endpoint.
// Get a media retention policy
func GetRecordingCrossplatformMediaretentionpolicy(
	ctx context.Context,
	c *client.Client,
	policyId string,
) (*CrossPlatformPolicy, error) {
	path := "/api/v2/recording/crossplatform/mediaretentionpolicies/{policyId}"
	path = strings.ReplaceAll(path, "{"+"policyId"+"}", url.PathEscape(fmt.Sprint(policyId)))

	query := url.Values{}
	var out *CrossPlatformPolicy
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRecordingJob calls the GET /api/v2/recording/jobs/{jobId} endpoint.
// Get the status of the job associated with the job id.
func GetRecordingJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*RecordingJob, error) {
	path := "/api/v2/recording/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *RecordingJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRecordingJobFailedrecordingsOptions struct {
	PageSize     *int
	PageNumber   *int
	IncludeTotal *bool
	Cursor       *string
}

// GetRecordingJobFailedrecordings calls the GET /api/v2/recording/jobs/{jobId}/failedrecordings endpoint.
// Get IDs of recordings that the bulk job failed for
func GetRecordingJobFailedrecordings(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetRecordingJobFailedrecordingsOptions,
) (*FailedRecordingEntityListing, error) {
	path := "/api/v2/recording/jobs/{jobId}/failedrecordings"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.IncludeTotal != nil {
			query.Set("includeTotal", fmt.Sprint(*opts.IncludeTotal))
		}
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *FailedRecordingEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRecordingJobFailedrecordingsAllPages fetches all pages from GetRecordingJobFailedrecordings and concatenates Entities into a single *FailedRecordingEntityListing.
func GetRecordingJobFailedrecordingsAllPages(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetRecordingJobFailedrecordingsOptions,
) (*FailedRecordingEntityListing, error) {
	var reqOpts GetRecordingJobFailedrecordingsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRecordingJobFailedrecordings(
		ctx,
		c,
		jobId,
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

		nextPage, err := GetRecordingJobFailedrecordings(
			ctx,
			c,
			jobId,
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

type GetRecordingJobsOptions struct {
	PageSize       *int
	PageNumber     *int
	SortBy         *string
	State          *string
	ShowOnlyMyJobs *bool
	JobType        *string
	IncludeTotal   *bool
	Cursor         *string
}

// GetRecordingJobs calls the GET /api/v2/recording/jobs endpoint.
// Get the status of all jobs within the user's organization
func GetRecordingJobs(
	ctx context.Context,
	c *client.Client,
	opts *GetRecordingJobsOptions,
) (*RecordingJobEntityListing, error) {
	path := "/api/v2/recording/jobs"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.State != nil {
			query.Set("state", *opts.State)
		}
		if opts.ShowOnlyMyJobs != nil {
			query.Set("showOnlyMyJobs", fmt.Sprint(*opts.ShowOnlyMyJobs))
		}
		if opts.JobType != nil {
			query.Set("jobType", *opts.JobType)
		}
		if opts.IncludeTotal != nil {
			query.Set("includeTotal", fmt.Sprint(*opts.IncludeTotal))
		}
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *RecordingJobEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRecordingJobsAllPages fetches all pages from GetRecordingJobs and concatenates Entities into a single *RecordingJobEntityListing.
func GetRecordingJobsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetRecordingJobsOptions,
) (*RecordingJobEntityListing, error) {
	var reqOpts GetRecordingJobsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRecordingJobs(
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

		nextPage, err := GetRecordingJobs(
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

// GetRecordingKeyconfiguration calls the GET /api/v2/recording/keyconfigurations/{keyConfigurationId} endpoint.
// Get the encryption key configurations
func GetRecordingKeyconfiguration(
	ctx context.Context,
	c *client.Client,
	keyConfigurationId string,
) (*RecordingEncryptionConfiguration, error) {
	path := "/api/v2/recording/keyconfigurations/{keyConfigurationId}"
	path = strings.ReplaceAll(path, "{"+"keyConfigurationId"+"}", url.PathEscape(fmt.Sprint(keyConfigurationId)))

	query := url.Values{}
	var out *RecordingEncryptionConfiguration
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRecordingKeyconfigurations calls the GET /api/v2/recording/keyconfigurations endpoint.
// Get a list of key configurations data
func GetRecordingKeyconfigurations(
	ctx context.Context,
	c *client.Client,
) (*RecordingEncryptionConfigurationListing, error) {
	path := "/api/v2/recording/keyconfigurations"

	query := url.Values{}
	var out *RecordingEncryptionConfigurationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRecordingMediaretentionpoliciesOptions struct {
	PageSize            *int
	PageNumber          *int
	SortBy              *string
	Expand              []string
	NextPage            *string
	PreviousPage        *string
	Name                *string
	Enabled             *bool
	Summary             *bool
	HasErrors           *bool
	DeleteDaysThreshold *int
}

// GetRecordingMediaretentionpolicies calls the GET /api/v2/recording/mediaretentionpolicies endpoint.
// Gets media retention policy list with query options to filter on name and enabled.
//
// for a less verbose response, add summary=true to this endpoint
func GetRecordingMediaretentionpolicies(
	ctx context.Context,
	c *client.Client,
	opts *GetRecordingMediaretentionpoliciesOptions,
) (*PolicyEntityListing, error) {
	path := "/api/v2/recording/mediaretentionpolicies"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.Enabled != nil {
			query.Set("enabled", fmt.Sprint(*opts.Enabled))
		}
		if opts.Summary != nil {
			query.Set("summary", fmt.Sprint(*opts.Summary))
		}
		if opts.HasErrors != nil {
			query.Set("hasErrors", fmt.Sprint(*opts.HasErrors))
		}
		if opts.DeleteDaysThreshold != nil {
			query.Set("deleteDaysThreshold", fmt.Sprint(*opts.DeleteDaysThreshold))
		}
	}
	var out *PolicyEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRecordingMediaretentionpoliciesAllPages fetches all pages from GetRecordingMediaretentionpolicies and concatenates Entities into a single *PolicyEntityListing.
func GetRecordingMediaretentionpoliciesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetRecordingMediaretentionpoliciesOptions,
) (*PolicyEntityListing, error) {
	var reqOpts GetRecordingMediaretentionpoliciesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRecordingMediaretentionpolicies(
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

		nextPage, err := GetRecordingMediaretentionpolicies(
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

// GetRecordingMediaretentionpolicy calls the GET /api/v2/recording/mediaretentionpolicies/{policyId} endpoint.
// Get a media retention policy
func GetRecordingMediaretentionpolicy(
	ctx context.Context,
	c *client.Client,
	policyId string,
) (*Policy, error) {
	path := "/api/v2/recording/mediaretentionpolicies/{policyId}"
	path = strings.ReplaceAll(path, "{"+"policyId"+"}", url.PathEscape(fmt.Sprint(policyId)))

	query := url.Values{}
	var out *Policy
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRecordingRecordingkeysOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetRecordingRecordingkeys calls the GET /api/v2/recording/recordingkeys endpoint.
// Get encryption key list
func GetRecordingRecordingkeys(
	ctx context.Context,
	c *client.Client,
	opts *GetRecordingRecordingkeysOptions,
) (*EncryptionKeyEntityListing, error) {
	path := "/api/v2/recording/recordingkeys"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *EncryptionKeyEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRecordingRecordingkeysAllPages fetches all pages from GetRecordingRecordingkeys and concatenates Entities into a single *EncryptionKeyEntityListing.
func GetRecordingRecordingkeysAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetRecordingRecordingkeysOptions,
) (*EncryptionKeyEntityListing, error) {
	var reqOpts GetRecordingRecordingkeysOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRecordingRecordingkeys(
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

		nextPage, err := GetRecordingRecordingkeys(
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

// GetRecordingRecordingkeysRotationschedule calls the GET /api/v2/recording/recordingkeys/rotationschedule endpoint.
// Get key rotation schedule
func GetRecordingRecordingkeysRotationschedule(
	ctx context.Context,
	c *client.Client,
) (*KeyRotationSchedule, error) {
	path := "/api/v2/recording/recordingkeys/rotationschedule"

	query := url.Values{}
	var out *KeyRotationSchedule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRecordingSettingsOptions struct {
	CreateDefault *bool
}

// GetRecordingSettings calls the GET /api/v2/recording/settings endpoint.
// Get the Recording Settings for the Organization
func GetRecordingSettings(
	ctx context.Context,
	c *client.Client,
	opts *GetRecordingSettingsOptions,
) (*RecordingSettings, error) {
	path := "/api/v2/recording/settings"

	query := url.Values{}
	if opts != nil {
		if opts.CreateDefault != nil {
			query.Set("createDefault", fmt.Sprint(*opts.CreateDefault))
		}
	}
	var out *RecordingSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRecordingSnippetsSettings calls the GET /api/v2/recording/snippets/settings endpoint.
// Get the Snippet Recording Settings for the Organization
func GetRecordingSnippetsSettings(
	ctx context.Context,
	c *client.Client,
) (*SnippetRecordingSettings, error) {
	path := "/api/v2/recording/snippets/settings"

	query := url.Values{}
	var out *SnippetRecordingSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRecordingUploadsReport calls the GET /api/v2/recording/uploads/reports/{reportId} endpoint.
// Get the status of a recording upload status report
func GetRecordingUploadsReport(
	ctx context.Context,
	c *client.Client,
	reportId string,
) (*RecordingUploadReport, error) {
	path := "/api/v2/recording/uploads/reports/{reportId}"
	path = strings.ReplaceAll(path, "{"+"reportId"+"}", url.PathEscape(fmt.Sprint(reportId)))

	query := url.Values{}
	var out *RecordingUploadReport
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRecordingsRetentionQueryOptions struct {
	Cursor   *string
	PageSize *int
}

// GetRecordingsRetentionQuery calls the GET /api/v2/recordings/retention/query endpoint.
// Query for recording retention data
func GetRecordingsRetentionQuery(
	ctx context.Context,
	c *client.Client,
	retentionThresholdDays int,
	opts *GetRecordingsRetentionQueryOptions,
) (*RecordingRetentionCursorEntityListing, error) {
	path := "/api/v2/recordings/retention/query"

	query := url.Values{}
	query.Set("retentionThresholdDays", fmt.Sprint(retentionThresholdDays))
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *RecordingRetentionCursorEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRecordingsScreensessionsDetails calls the GET /api/v2/recordings/screensessions/details endpoint.
// Retrieves an object containing the total number of concurrent active screen recordings
func GetRecordingsScreensessionsDetails(
	ctx context.Context,
	c *client.Client,
) (*ScreenRecordingActiveSessions, error) {
	path := "/api/v2/recordings/screensessions/details"

	query := url.Values{}
	var out *ScreenRecordingActiveSessions
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchRecordingCrossplatformMediaretentionpolicy calls the PATCH /api/v2/recording/crossplatform/mediaretentionpolicies/{policyId} endpoint.
// Patch a media retention policy
func PatchRecordingCrossplatformMediaretentionpolicy(
	ctx context.Context,
	c *client.Client,
	policyId string,
	body *CrossPlatformPolicyUpdate,
) (*CrossPlatformPolicy, error) {
	path := "/api/v2/recording/crossplatform/mediaretentionpolicies/{policyId}"
	path = strings.ReplaceAll(path, "{"+"policyId"+"}", url.PathEscape(fmt.Sprint(policyId)))

	query := url.Values{}
	var out *CrossPlatformPolicy
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchRecordingMediaretentionpolicy calls the PATCH /api/v2/recording/mediaretentionpolicies/{policyId} endpoint.
// Patch a media retention policy
func PatchRecordingMediaretentionpolicy(
	ctx context.Context,
	c *client.Client,
	policyId string,
	body *PolicyUpdate,
) (*Policy, error) {
	path := "/api/v2/recording/mediaretentionpolicies/{policyId}"
	path = strings.ReplaceAll(path, "{"+"policyId"+"}", url.PathEscape(fmt.Sprint(policyId)))

	query := url.Values{}
	var out *Policy
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationRecordingAnnotations calls the POST /api/v2/conversations/{conversationId}/recordings/{recordingId}/annotations endpoint.
// Create annotation
//
// If the annotation does not exist on the recording, it is created. If it already exists, it is updated. The recording:annotation:add permission is required for creates, and recording:annotation:edit is required for updates.
func PostConversationRecordingAnnotations(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	recordingId string,
	body *Annotation,
) (*Annotation, error) {
	path := "/api/v2/conversations/{conversationId}/recordings/{recordingId}/annotations"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"recordingId"+"}", url.PathEscape(fmt.Sprint(recordingId)))

	query := url.Values{}
	var out *Annotation
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRecordingBatchrequests calls the POST /api/v2/recording/batchrequests endpoint.
// Submit a batch download request for recordings. Recordings in response will be in their original format/codec - configured in the Trunk configuration. If the recording:recording:viewSensitiveData permission is missing and the organization has sensitive data redaction enabled, recordings with sensitive data will be excluded from the batch download.
func PostRecordingBatchrequests(
	ctx context.Context,
	c *client.Client,
	body *BatchDownloadJobSubmission,
) (*BatchDownloadJobSubmissionResult, error) {
	path := "/api/v2/recording/batchrequests"

	query := url.Values{}
	var out *BatchDownloadJobSubmissionResult
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRecordingCrossplatformMediaretentionpolicies calls the POST /api/v2/recording/crossplatform/mediaretentionpolicies endpoint.
// Create media retention policy
//
// Policy does not work retroactively
func PostRecordingCrossplatformMediaretentionpolicies(
	ctx context.Context,
	c *client.Client,
	body *CrossPlatformPolicyCreate,
) (*CrossPlatformPolicy, error) {
	path := "/api/v2/recording/crossplatform/mediaretentionpolicies"

	query := url.Values{}
	var out *CrossPlatformPolicy
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRecordingJobs calls the POST /api/v2/recording/jobs endpoint.
// Create a recording bulk job.
//
// Each organization can run up to a maximum of two concurrent jobs that are either in pending or processing state. Furthermore, the recording:recording:viewSensitiveData permission is required to access recordings with PCI DSS and/or PII data when redaction is enabled for their organization. If the requester does not have that permission and includeRecordingsWithSensitiveData is set to true, then their request will be rejected. It is recommended to query over smaller time periods so your request does not time out.
func PostRecordingJobs(
	ctx context.Context,
	c *client.Client,
	body *RecordingJobsQuery,
) (*RecordingJob, error) {
	path := "/api/v2/recording/jobs"

	query := url.Values{}
	var out *RecordingJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRecordingKeyconfigurations calls the POST /api/v2/recording/keyconfigurations endpoint.
// Setup configurations for encryption key creation
func PostRecordingKeyconfigurations(
	ctx context.Context,
	c *client.Client,
	body *RecordingEncryptionConfiguration,
) (*RecordingEncryptionConfiguration, error) {
	path := "/api/v2/recording/keyconfigurations"

	query := url.Values{}
	var out *RecordingEncryptionConfiguration
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRecordingKeyconfigurationsValidate calls the POST /api/v2/recording/keyconfigurations/validate endpoint.
// Validate encryption key configurations without saving it
func PostRecordingKeyconfigurationsValidate(
	ctx context.Context,
	c *client.Client,
	body *RecordingEncryptionConfiguration,
) (*RecordingEncryptionConfiguration, error) {
	path := "/api/v2/recording/keyconfigurations/validate"

	query := url.Values{}
	var out *RecordingEncryptionConfiguration
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRecordingLocalkeys calls the POST /api/v2/recording/localkeys endpoint.
// create a local key management recording key
func PostRecordingLocalkeys(
	ctx context.Context,
	c *client.Client,
	body *LocalEncryptionKeyRequest,
) (*EncryptionKey, error) {
	path := "/api/v2/recording/localkeys"

	query := url.Values{}
	var out *EncryptionKey
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRecordingMediaretentionpolicies calls the POST /api/v2/recording/mediaretentionpolicies endpoint.
// Create media retention policy
//
// Policy does not work retroactively
func PostRecordingMediaretentionpolicies(
	ctx context.Context,
	c *client.Client,
	body *PolicyCreate,
) (*Policy, error) {
	path := "/api/v2/recording/mediaretentionpolicies"

	query := url.Values{}
	var out *Policy
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRecordingRecordingkeys calls the POST /api/v2/recording/recordingkeys endpoint.
// Create encryption key
func PostRecordingRecordingkeys(
	ctx context.Context,
	c *client.Client,
) (*EncryptionKey, error) {
	path := "/api/v2/recording/recordingkeys"

	query := url.Values{}
	var out *EncryptionKey
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRecordingUploadsReports calls the POST /api/v2/recording/uploads/reports endpoint.
// Creates a recording upload status report
func PostRecordingUploadsReports(
	ctx context.Context,
	c *client.Client,
	body *RecordingUploadReportRequest,
) (*RecordingUploadReport, error) {
	path := "/api/v2/recording/uploads/reports"

	query := url.Values{}
	var out *RecordingUploadReport
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRecordingsDeletionprotection calls the POST /api/v2/recordings/deletionprotection endpoint.
// Get a list of conversations with protected recordings
func PostRecordingsDeletionprotection(
	ctx context.Context,
	c *client.Client,
	body *ConversationDeletionProtectionQuery,
) ([]*AddressableEntityRef, error) {
	path := "/api/v2/recordings/deletionprotection"

	query := url.Values{}
	var out []*AddressableEntityRef
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRecordingsScreensessionsAcknowledge calls the POST /api/v2/recordings/screensessions/acknowledge endpoint.
// Acknowledge a screen recording.
func PostRecordingsScreensessionsAcknowledge(
	ctx context.Context,
	c *client.Client,
	body *AcknowledgeScreenRecordingRequest,
) error {
	path := "/api/v2/recordings/screensessions/acknowledge"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostRecordingsScreensessionsMetadata calls the POST /api/v2/recordings/screensessions/metadata endpoint.
// Provide meta-data a screen recording.
func PostRecordingsScreensessionsMetadata(
	ctx context.Context,
	c *client.Client,
	body *ScreenRecordingMetaDataRequest,
) error {
	path := "/api/v2/recordings/screensessions/metadata"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

type PutConversationRecordingOptions struct {
	ClearExport *bool
}

// PutConversationRecording calls the PUT /api/v2/conversations/{conversationId}/recordings/{recordingId} endpoint.
// Updates the retention records on a recording.
//
// Currently supports updating and removing both archive and delete dates for eligible recordings. A request to change the archival date of an archived recording will result in a restoration of the recording until the new date set. Required permissions depend on the operation: view (recording, screenRecording, or snippetRecording) is always required; editRetention is required when updating retention dates except for restoration; restore is required when restoring an archived recording.
func PutConversationRecording(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	recordingId string,
	body *Recording,
	opts *PutConversationRecordingOptions,
) (*Recording, error) {
	path := "/api/v2/conversations/{conversationId}/recordings/{recordingId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"recordingId"+"}", url.PathEscape(fmt.Sprint(recordingId)))

	query := url.Values{}
	if opts != nil {
		if opts.ClearExport != nil {
			query.Set("clearExport", fmt.Sprint(*opts.ClearExport))
		}
	}
	var out *Recording
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationRecordingAnnotation calls the PUT /api/v2/conversations/{conversationId}/recordings/{recordingId}/annotations/{annotationId} endpoint.
// Update annotation
//
// If the annotation does not exist on the recording, it is created. If it already exists, it is updated. The recording:annotation:add permission is required for creates, and recording:annotation:edit is required for updates.
func PutConversationRecordingAnnotation(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	recordingId string,
	annotationId string,
	body *Annotation,
) (*Annotation, error) {
	path := "/api/v2/conversations/{conversationId}/recordings/{recordingId}/annotations/{annotationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"recordingId"+"}", url.PathEscape(fmt.Sprint(recordingId)))
	path = strings.ReplaceAll(path, "{"+"annotationId"+"}", url.PathEscape(fmt.Sprint(annotationId)))

	query := url.Values{}
	var out *Annotation
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOrphanrecording calls the PUT /api/v2/orphanrecordings/{orphanId} endpoint.
// Updates an orphan recording to a regular recording with retention values
//
// If this operation is successful the orphan will no longer exist. It will be replaced by the resulting recording in the response. This replacement recording is accessible by the normal Recording api.
func PutOrphanrecording(
	ctx context.Context,
	c *client.Client,
	orphanId string,
	body *OrphanUpdateRequest,
) (*Recording, error) {
	path := "/api/v2/orphanrecordings/{orphanId}"
	path = strings.ReplaceAll(path, "{"+"orphanId"+"}", url.PathEscape(fmt.Sprint(orphanId)))

	query := url.Values{}
	var out *Recording
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRecordingCrossplatformMediaretentionpolicy calls the PUT /api/v2/recording/crossplatform/mediaretentionpolicies/{policyId} endpoint.
// Update a media retention policy
//
// Policy does not work retroactively
func PutRecordingCrossplatformMediaretentionpolicy(
	ctx context.Context,
	c *client.Client,
	policyId string,
	body *CrossPlatformPolicy,
) (*CrossPlatformPolicy, error) {
	path := "/api/v2/recording/crossplatform/mediaretentionpolicies/{policyId}"
	path = strings.ReplaceAll(path, "{"+"policyId"+"}", url.PathEscape(fmt.Sprint(policyId)))

	query := url.Values{}
	var out *CrossPlatformPolicy
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRecordingJob calls the PUT /api/v2/recording/jobs/{jobId} endpoint.
// Execute the recording bulk job.
//
// Each organization can run up to a maximum of two concurrent jobs that are either in pending or processing state. A job must be executed by the same user whom originally created the job.  In addition, the user must have permission to update the recording's retention.
func PutRecordingJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
	body *ExecuteRecordingJobsQuery,
) (*RecordingJob, error) {
	path := "/api/v2/recording/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *RecordingJob
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRecordingKeyconfiguration calls the PUT /api/v2/recording/keyconfigurations/{keyConfigurationId} endpoint.
// Update the encryption key configurations
func PutRecordingKeyconfiguration(
	ctx context.Context,
	c *client.Client,
	keyConfigurationId string,
	body *RecordingEncryptionConfiguration,
) (*RecordingEncryptionConfiguration, error) {
	path := "/api/v2/recording/keyconfigurations/{keyConfigurationId}"
	path = strings.ReplaceAll(path, "{"+"keyConfigurationId"+"}", url.PathEscape(fmt.Sprint(keyConfigurationId)))

	query := url.Values{}
	var out *RecordingEncryptionConfiguration
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRecordingMediaretentionpolicy calls the PUT /api/v2/recording/mediaretentionpolicies/{policyId} endpoint.
// Update a media retention policy
//
// Policy does not work retroactively. In the conditions.forUsers section, each user object can include the 'id' field containing the user's unique identifier. Example: [{"id":"<userId>"}].
func PutRecordingMediaretentionpolicy(
	ctx context.Context,
	c *client.Client,
	policyId string,
	body *Policy,
) (*Policy, error) {
	path := "/api/v2/recording/mediaretentionpolicies/{policyId}"
	path = strings.ReplaceAll(path, "{"+"policyId"+"}", url.PathEscape(fmt.Sprint(policyId)))

	query := url.Values{}
	var out *Policy
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRecordingRecordingkeysRotationschedule calls the PUT /api/v2/recording/recordingkeys/rotationschedule endpoint.
// Update key rotation schedule
func PutRecordingRecordingkeysRotationschedule(
	ctx context.Context,
	c *client.Client,
	body *KeyRotationSchedule,
) (*KeyRotationSchedule, error) {
	path := "/api/v2/recording/recordingkeys/rotationschedule"

	query := url.Values{}
	var out *KeyRotationSchedule
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRecordingSettings calls the PUT /api/v2/recording/settings endpoint.
// Update the Recording Settings for the Organization
func PutRecordingSettings(
	ctx context.Context,
	c *client.Client,
	body *RecordingSettings,
) (*RecordingSettings, error) {
	path := "/api/v2/recording/settings"

	query := url.Values{}
	var out *RecordingSettings
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRecordingSnippetsSettings calls the PUT /api/v2/recording/snippets/settings endpoint.
// Update the Snippet Recording Settings for the Organization
func PutRecordingSnippetsSettings(
	ctx context.Context,
	c *client.Client,
	body *SnippetRecordingSettings,
) (*SnippetRecordingSettings, error) {
	path := "/api/v2/recording/snippets/settings"

	query := url.Values{}
	var out *SnippetRecordingSettings
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PutRecordingsDeletionprotectionOptions struct {
	Protect *bool
}

// PutRecordingsDeletionprotection calls the PUT /api/v2/recordings/deletionprotection endpoint.
// Apply or revoke recording protection for conversations
func PutRecordingsDeletionprotection(
	ctx context.Context,
	c *client.Client,
	body *ConversationDeletionProtectionQuery,
	opts *PutRecordingsDeletionprotectionOptions,
) (*ManageDeleteProtectionResult, error) {
	path := "/api/v2/recordings/deletionprotection"

	query := url.Values{}
	if opts != nil {
		if opts.Protect != nil {
			query.Set("protect", fmt.Sprint(*opts.Protect))
		}
	}
	var out *ManageDeleteProtectionResult
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
