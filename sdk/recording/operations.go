package recording

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteConversationRecordingAnnotation: Delete annotation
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

// DeleteOrphanrecording: Deletes a single orphan recording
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

// DeleteRecordingCrossplatformMediaretentionpolicies: Delete media retention policies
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

// DeleteRecordingCrossplatformMediaretentionpolicy: Delete a media retention policy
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

// DeleteRecordingJob: Delete the recording bulk job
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

// DeleteRecordingMediaretentionpolicies: Delete media retention policies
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

// DeleteRecordingMediaretentionpolicy: Delete a media retention policy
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

// GetConversationRecording: Gets a specific recording.
func GetConversationRecording(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	recordingId string,
	formatId string,
	emailFormatId string,
	chatFormatId string,
	messageFormatId string,
	download bool,
	fileName string,
	locale string,
	mediaFormats []string,
) (*Recording, error) {
	path := "/api/v2/conversations/{conversationId}/recordings/{recordingId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"recordingId"+"}", url.PathEscape(fmt.Sprint(recordingId)))

	query := url.Values{}
	if formatId != "" {
		query.Set("formatId", formatId)
	}
	if emailFormatId != "" {
		query.Set("emailFormatId", emailFormatId)
	}
	if chatFormatId != "" {
		query.Set("chatFormatId", chatFormatId)
	}
	if messageFormatId != "" {
		query.Set("messageFormatId", messageFormatId)
	}
	query.Set("download", fmt.Sprint(download))
	if fileName != "" {
		query.Set("fileName", fileName)
	}
	if locale != "" {
		query.Set("locale", locale)
	}
	for _, v := range mediaFormats {
		if v != "" {
			query.Add("mediaFormats", v)
		}
	}
	var out *Recording
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationRecordingAnnotation: Get annotation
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

// GetConversationRecordingAnnotations: Get annotations for recording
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

// GetConversationRecordingmetadata: Get recording metadata for a conversation. Does not return playable media nor system annotations. Bookmark annotations will be excluded if either recording:recording:view or recording:annotation:view permission is missing.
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

// GetConversationRecordingmetadataRecordingId: Get metadata for a specific recording. Does not return playable media. Bookmark annotations will be excluded if either recording:recording:view or recording:annotation:view permission is missing.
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

// GetConversationRecordings: Get all of a Conversation's Recordings.
func GetConversationRecordings(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	maxWaitMs int,
	formatId string,
	mediaFormats []string,
	locale string,
	includePauseAnnotationsForScreenRecordings bool,
) ([]*Recording, error) {
	path := "/api/v2/conversations/{conversationId}/recordings"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	query.Set("maxWaitMs", fmt.Sprint(maxWaitMs))
	if formatId != "" {
		query.Set("formatId", formatId)
	}
	for _, v := range mediaFormats {
		if v != "" {
			query.Add("mediaFormats", v)
		}
	}
	if locale != "" {
		query.Set("locale", locale)
	}
	query.Set("includePauseAnnotationsForScreenRecordings", fmt.Sprint(includePauseAnnotationsForScreenRecordings))
	var out []*Recording
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrphanrecording: Gets a single orphan recording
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

// GetOrphanrecordingMedia: Gets the media of a single orphan recording
func GetOrphanrecordingMedia(
	ctx context.Context,
	c *client.Client,
	orphanId string,
	formatId string,
	emailFormatId string,
	chatFormatId string,
	messageFormatId string,
	download bool,
	fileName string,
	locale string,
	mediaFormats []string,
) (*Recording, error) {
	path := "/api/v2/orphanrecordings/{orphanId}/media"
	path = strings.ReplaceAll(path, "{"+"orphanId"+"}", url.PathEscape(fmt.Sprint(orphanId)))

	query := url.Values{}
	if formatId != "" {
		query.Set("formatId", formatId)
	}
	if emailFormatId != "" {
		query.Set("emailFormatId", emailFormatId)
	}
	if chatFormatId != "" {
		query.Set("chatFormatId", chatFormatId)
	}
	if messageFormatId != "" {
		query.Set("messageFormatId", messageFormatId)
	}
	query.Set("download", fmt.Sprint(download))
	if fileName != "" {
		query.Set("fileName", fileName)
	}
	if locale != "" {
		query.Set("locale", locale)
	}
	for _, v := range mediaFormats {
		if v != "" {
			query.Add("mediaFormats", v)
		}
	}
	var out *Recording
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOrphanrecordings: Gets all orphan recordings. When querying without 'hasConversation = true', the results are capped at 500 orphan recordings
func GetOrphanrecordings(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	expand []string,
	nextPage string,
	previousPage string,
	hasConversation bool,
	media string,
) (*OrphanRecordingListing, error) {
	path := "/api/v2/orphanrecordings"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	query.Set("hasConversation", fmt.Sprint(hasConversation))
	if media != "" {
		query.Set("media", media)
	}
	var out *OrphanRecordingListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRecordingBatchrequest: Get the status and results for a batch request job, only the user that submitted the job may retrieve results. Each result may contain either a URL to a recording or an error; additionally, a recording could be associated with multiple results.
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

// GetRecordingCrossplatformMediaretentionpolicies: Gets media retention policy list with query options to filter on name and enabled.
func GetRecordingCrossplatformMediaretentionpolicies(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	expand []string,
	nextPage string,
	previousPage string,
	name string,
	enabled bool,
	summary bool,
	hasErrors bool,
	deleteDaysThreshold int,
) (*PolicyEntityListing, error) {
	path := "/api/v2/recording/crossplatform/mediaretentionpolicies"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	if name != "" {
		query.Set("name", name)
	}
	query.Set("enabled", fmt.Sprint(enabled))
	query.Set("summary", fmt.Sprint(summary))
	query.Set("hasErrors", fmt.Sprint(hasErrors))
	query.Set("deleteDaysThreshold", fmt.Sprint(deleteDaysThreshold))
	var out *PolicyEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRecordingCrossplatformMediaretentionpolicy: Get a media retention policy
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

// GetRecordingJob: Get the status of the job associated with the job id.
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

// GetRecordingJobFailedrecordings: Get IDs of recordings that the bulk job failed for
func GetRecordingJobFailedrecordings(
	ctx context.Context,
	c *client.Client,
	jobId string,
	pageSize int,
	pageNumber int,
	includeTotal bool,
	cursor string,
) (*FailedRecordingEntityListing, error) {
	path := "/api/v2/recording/jobs/{jobId}/failedrecordings"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("includeTotal", fmt.Sprint(includeTotal))
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *FailedRecordingEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRecordingJobs: Get the status of all jobs within the user's organization
func GetRecordingJobs(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	state string,
	showOnlyMyJobs bool,
	jobType string,
	includeTotal bool,
	cursor string,
) (*RecordingJobEntityListing, error) {
	path := "/api/v2/recording/jobs"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if state != "" {
		query.Set("state", state)
	}
	query.Set("showOnlyMyJobs", fmt.Sprint(showOnlyMyJobs))
	if jobType != "" {
		query.Set("jobType", jobType)
	}
	query.Set("includeTotal", fmt.Sprint(includeTotal))
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *RecordingJobEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRecordingKeyconfiguration: Get the encryption key configurations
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

// GetRecordingKeyconfigurations: Get a list of key configurations data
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

// GetRecordingMediaretentionpolicies: Gets media retention policy list with query options to filter on name and enabled.
func GetRecordingMediaretentionpolicies(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	expand []string,
	nextPage string,
	previousPage string,
	name string,
	enabled bool,
	summary bool,
	hasErrors bool,
	deleteDaysThreshold int,
) (*PolicyEntityListing, error) {
	path := "/api/v2/recording/mediaretentionpolicies"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	if name != "" {
		query.Set("name", name)
	}
	query.Set("enabled", fmt.Sprint(enabled))
	query.Set("summary", fmt.Sprint(summary))
	query.Set("hasErrors", fmt.Sprint(hasErrors))
	query.Set("deleteDaysThreshold", fmt.Sprint(deleteDaysThreshold))
	var out *PolicyEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRecordingMediaretentionpolicy: Get a media retention policy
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

// GetRecordingRecordingkeys: Get encryption key list
func GetRecordingRecordingkeys(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
) (*EncryptionKeyEntityListing, error) {
	path := "/api/v2/recording/recordingkeys"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *EncryptionKeyEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRecordingRecordingkeysRotationschedule: Get key rotation schedule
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

// GetRecordingSettings: Get the Recording Settings for the Organization
func GetRecordingSettings(
	ctx context.Context,
	c *client.Client,
	createDefault bool,
) (*RecordingSettings, error) {
	path := "/api/v2/recording/settings"

	query := url.Values{}
	query.Set("createDefault", fmt.Sprint(createDefault))
	var out *RecordingSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRecordingSnippetsSettings: Get the Snippet Recording Settings for the Organization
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

// GetRecordingUploadsReport: Get the status of a recording upload status report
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

// GetRecordingsRetentionQuery: Query for recording retention data
func GetRecordingsRetentionQuery(
	ctx context.Context,
	c *client.Client,
	retentionThresholdDays int,
	cursor string,
	pageSize int,
) (*RecordingRetentionCursorEntityListing, error) {
	path := "/api/v2/recordings/retention/query"

	query := url.Values{}
	query.Set("retentionThresholdDays", fmt.Sprint(retentionThresholdDays))
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *RecordingRetentionCursorEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRecordingsScreensessionsDetails: Retrieves an object containing the total number of concurrent active screen recordings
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

// PatchRecordingCrossplatformMediaretentionpolicy: Patch a media retention policy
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

// PatchRecordingMediaretentionpolicy: Patch a media retention policy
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

// PostConversationRecordingAnnotations: Create annotation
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

// PostRecordingBatchrequests: Submit a batch download request for recordings. Recordings in response will be in their original format/codec - configured in the Trunk configuration. If the recording:recording:viewSensitiveData permission is missing and the organization has sensitive data redaction enabled, recordings with sensitive data will be excluded from the batch download.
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

// PostRecordingCrossplatformMediaretentionpolicies: Create media retention policy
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

// PostRecordingJobs: Create a recording bulk job.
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

// PostRecordingKeyconfigurations: Setup configurations for encryption key creation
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

// PostRecordingKeyconfigurationsValidate: Validate encryption key configurations without saving it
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

// PostRecordingLocalkeys: create a local key management recording key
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

// PostRecordingMediaretentionpolicies: Create media retention policy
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

// PostRecordingRecordingkeys: Create encryption key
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

// PostRecordingUploadsReports: Creates a recording upload status report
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

// PostRecordingsDeletionprotection: Get a list of conversations with protected recordings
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

// PostRecordingsScreensessionsAcknowledge: Acknowledge a screen recording.
func PostRecordingsScreensessionsAcknowledge(
	ctx context.Context,
	c *client.Client,
	body *AcknowledgeScreenRecordingRequest,
) error {
	path := "/api/v2/recordings/screensessions/acknowledge"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostRecordingsScreensessionsMetadata: Provide meta-data a screen recording.
func PostRecordingsScreensessionsMetadata(
	ctx context.Context,
	c *client.Client,
	body *ScreenRecordingMetaDataRequest,
) error {
	path := "/api/v2/recordings/screensessions/metadata"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PutConversationRecording: Updates the retention records on a recording.
func PutConversationRecording(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	recordingId string,
	clearExport bool,
	body *Recording,
) (*Recording, error) {
	path := "/api/v2/conversations/{conversationId}/recordings/{recordingId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"recordingId"+"}", url.PathEscape(fmt.Sprint(recordingId)))

	query := url.Values{}
	query.Set("clearExport", fmt.Sprint(clearExport))
	var out *Recording
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationRecordingAnnotation: Update annotation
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

// PutOrphanrecording: Updates an orphan recording to a regular recording with retention values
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

// PutRecordingCrossplatformMediaretentionpolicy: Update a media retention policy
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

// PutRecordingJob: Execute the recording bulk job.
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

// PutRecordingKeyconfiguration: Update the encryption key configurations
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

// PutRecordingMediaretentionpolicy: Update a media retention policy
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

// PutRecordingRecordingkeysRotationschedule: Update key rotation schedule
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

// PutRecordingSettings: Update the Recording Settings for the Organization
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

// PutRecordingSnippetsSettings: Update the Snippet Recording Settings for the Organization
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

// PutRecordingsDeletionprotection: Apply or revoke recording protection for conversations
func PutRecordingsDeletionprotection(
	ctx context.Context,
	c *client.Client,
	protect bool,
	body *ConversationDeletionProtectionQuery,
) (*ManageDeleteProtectionResult, error) {
	path := "/api/v2/recordings/deletionprotection"

	query := url.Values{}
	query.Set("protect", fmt.Sprint(protect))
	var out *ManageDeleteProtectionResult
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
