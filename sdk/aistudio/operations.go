package aistudio

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteAgenticVirtualagentJobs calls the DELETE /api/v2/agentic/virtualagents/{virtualAgentId}/jobs endpoint.
// Start the deletion of a virtualAgent.
func DeleteAgenticVirtualagentJobs(
	ctx context.Context,
	c *client.Client,
	virtualAgentId string,
) (*AgenticVirtualAgentJob, error) {
	path := "/api/v2/agentic/virtualagents/{virtualAgentId}/jobs"
	path = strings.ReplaceAll(path, "{"+"virtualAgentId"+"}", url.PathEscape(fmt.Sprint(virtualAgentId)))

	query := url.Values{}
	var out *AgenticVirtualAgentJob
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteConversationsEmailsSummariesSetting calls the DELETE /api/v2/conversations/emails/summaries/settings/{summarySettingId} endpoint.
// Delete an email summary setting.
func DeleteConversationsEmailsSummariesSetting(
	ctx context.Context,
	c *client.Client,
	summarySettingId string,
) error {
	path := "/api/v2/conversations/emails/summaries/settings/{summarySettingId}"
	path = strings.ReplaceAll(path, "{"+"summarySettingId"+"}", url.PathEscape(fmt.Sprint(summarySettingId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteConversationsSummariesSetting calls the DELETE /api/v2/conversations/summaries/settings/{summarySettingId} endpoint.
// Delete a summary setting.
func DeleteConversationsSummariesSetting(
	ctx context.Context,
	c *client.Client,
	summarySettingId string,
) error {
	path := "/api/v2/conversations/summaries/settings/{summarySettingId}"
	path = strings.ReplaceAll(path, "{"+"summarySettingId"+"}", url.PathEscape(fmt.Sprint(summarySettingId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteGuideJobs calls the DELETE /api/v2/guides/{guideId}/jobs endpoint.
// Start the deletion of a guide.
func DeleteGuideJobs(
	ctx context.Context,
	c *client.Client,
	guideId string,
) (*GuideJob, error) {
	path := "/api/v2/guides/{guideId}/jobs"
	path = strings.ReplaceAll(path, "{"+"guideId"+"}", url.PathEscape(fmt.Sprint(guideId)))

	query := url.Values{}
	var out *GuideJob
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAgenticVirtualagent calls the GET /api/v2/agentic/virtualagents/{virtualAgentId} endpoint.
// Get virtual agent.
func GetAgenticVirtualagent(
	ctx context.Context,
	c *client.Client,
	virtualAgentId string,
) (*AgenticVirtualAgent, error) {
	path := "/api/v2/agentic/virtualagents/{virtualAgentId}"
	path = strings.ReplaceAll(path, "{"+"virtualAgentId"+"}", url.PathEscape(fmt.Sprint(virtualAgentId)))

	query := url.Values{}
	var out *AgenticVirtualAgent
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAgenticVirtualagentJob calls the GET /api/v2/agentic/virtualagents/{virtualAgentId}/jobs/{jobId} endpoint.
// Get a virtualAgent job.
func GetAgenticVirtualagentJob(
	ctx context.Context,
	c *client.Client,
	virtualAgentId string,
	jobId string,
) (*AgenticVirtualAgentJob, error) {
	path := "/api/v2/agentic/virtualagents/{virtualAgentId}/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"virtualAgentId"+"}", url.PathEscape(fmt.Sprint(virtualAgentId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AgenticVirtualAgentJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAgenticVirtualagentVersion calls the GET /api/v2/agentic/virtualagents/{virtualAgentId}/versions/{versionId} endpoint.
// Get a virtual agent version.
func GetAgenticVirtualagentVersion(
	ctx context.Context,
	c *client.Client,
	virtualAgentId string,
	versionId string,
) (*AgenticVirtualAgentVersion, error) {
	path := "/api/v2/agentic/virtualagents/{virtualAgentId}/versions/{versionId}"
	path = strings.ReplaceAll(path, "{"+"virtualAgentId"+"}", url.PathEscape(fmt.Sprint(virtualAgentId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	var out *AgenticVirtualAgentVersion
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAgenticVirtualagentVersionJob calls the GET /api/v2/agentic/virtualagents/{virtualAgentId}/versions/{versionId}/jobs/{jobId} endpoint.
// Get the status of the publishing job for this virtual agent version.
func GetAgenticVirtualagentVersionJob(
	ctx context.Context,
	c *client.Client,
	virtualAgentId string,
	versionId string,
	jobId string,
) (*AgenticVirtualAgentVersionJob, error) {
	path := "/api/v2/agentic/virtualagents/{virtualAgentId}/versions/{versionId}/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"virtualAgentId"+"}", url.PathEscape(fmt.Sprint(virtualAgentId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AgenticVirtualAgentVersionJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetAgenticVirtualagentsOptions struct {
	Name         *string
	NameContains *string
	Status       *string
	SortBy       *string
	SortOrder    *string
	PageNumber   *int
	PageSize     *int
}

// GetAgenticVirtualagents calls the GET /api/v2/agentic/virtualagents endpoint.
// Get all virtual agents.
func GetAgenticVirtualagents(
	ctx context.Context,
	c *client.Client,
	opts *GetAgenticVirtualagentsOptions,
) (*AgenticVirtualAgentEntityListing, error) {
	path := "/api/v2/agentic/virtualagents"

	query := url.Values{}
	if opts != nil {
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.NameContains != nil {
			query.Set("nameContains", *opts.NameContains)
		}
		if opts.Status != nil {
			query.Set("status", *opts.Status)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *AgenticVirtualAgentEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAgenticVirtualagentsAllPages fetches all pages from GetAgenticVirtualagents and concatenates Entities into a single *AgenticVirtualAgentEntityListing.
func GetAgenticVirtualagentsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetAgenticVirtualagentsOptions,
) (*AgenticVirtualAgentEntityListing, error) {
	var reqOpts GetAgenticVirtualagentsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetAgenticVirtualagents(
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

		nextPage, err := GetAgenticVirtualagents(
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

type GetConversationsAllSummariesSettingsOptions struct {
	PageNumber *int
	PageSize   *int
	Name       *string
	SortOrder  *string
	SortBy     *string
}

// GetConversationsAllSummariesSettings calls the GET /api/v2/conversations/all/summaries/settings endpoint.
// Get all email and live summary settings.
func GetConversationsAllSummariesSettings(
	ctx context.Context,
	c *client.Client,
	opts *GetConversationsAllSummariesSettingsOptions,
) (*SummarySettingsList, error) {
	path := "/api/v2/conversations/all/summaries/settings"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
	}
	var out *SummarySettingsList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsAllSummariesSettingsAllPages fetches all pages from GetConversationsAllSummariesSettings and concatenates Entities into a single *SummarySettingsList.
func GetConversationsAllSummariesSettingsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetConversationsAllSummariesSettingsOptions,
) (*SummarySettingsList, error) {
	var reqOpts GetConversationsAllSummariesSettingsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetConversationsAllSummariesSettings(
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

		nextPage, err := GetConversationsAllSummariesSettings(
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

// GetConversationsEmailsSummariesSetting calls the GET /api/v2/conversations/emails/summaries/settings/{summarySettingId} endpoint.
// Retrieve an email summary setting.
func GetConversationsEmailsSummariesSetting(
	ctx context.Context,
	c *client.Client,
	summarySettingId string,
) (*EmailSummarySetting, error) {
	path := "/api/v2/conversations/emails/summaries/settings/{summarySettingId}"
	path = strings.ReplaceAll(path, "{"+"summarySettingId"+"}", url.PathEscape(fmt.Sprint(summarySettingId)))

	query := url.Values{}
	var out *EmailSummarySetting
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsEmailsSummariesSettingsOptions struct {
	PageNumber *int
	PageSize   *int
	Name       *string
	SortOrder  *string
	Language   *string
	SortBy     *string
}

// GetConversationsEmailsSummariesSettings calls the GET /api/v2/conversations/emails/summaries/settings endpoint.
// Get all email summary settings.
func GetConversationsEmailsSummariesSettings(
	ctx context.Context,
	c *client.Client,
	opts *GetConversationsEmailsSummariesSettingsOptions,
) (*EmailSummarySettingEntityListing, error) {
	path := "/api/v2/conversations/emails/summaries/settings"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.Language != nil {
			query.Set("language", *opts.Language)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
	}
	var out *EmailSummarySettingEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsEmailsSummariesSettingsAllPages fetches all pages from GetConversationsEmailsSummariesSettings and concatenates Entities into a single *EmailSummarySettingEntityListing.
func GetConversationsEmailsSummariesSettingsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetConversationsEmailsSummariesSettingsOptions,
) (*EmailSummarySettingEntityListing, error) {
	var reqOpts GetConversationsEmailsSummariesSettingsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetConversationsEmailsSummariesSettings(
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

		nextPage, err := GetConversationsEmailsSummariesSettings(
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

// GetConversationsSummariesSetting calls the GET /api/v2/conversations/summaries/settings/{summarySettingId} endpoint.
// Receive a summary setting.
func GetConversationsSummariesSetting(
	ctx context.Context,
	c *client.Client,
	summarySettingId string,
) (*SummarySetting, error) {
	path := "/api/v2/conversations/summaries/settings/{summarySettingId}"
	path = strings.ReplaceAll(path, "{"+"summarySettingId"+"}", url.PathEscape(fmt.Sprint(summarySettingId)))

	query := url.Values{}
	var out *SummarySetting
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsSummariesSettingsOptions struct {
	PageNumber *int
	PageSize   *int
	Name       *string
	SortOrder  *string
	Language   *string
	SortBy     *string
}

// GetConversationsSummariesSettings calls the GET /api/v2/conversations/summaries/settings endpoint.
// Get all summary settings.
func GetConversationsSummariesSettings(
	ctx context.Context,
	c *client.Client,
	opts *GetConversationsSummariesSettingsOptions,
) (*SummarySettingEntityListing, error) {
	path := "/api/v2/conversations/summaries/settings"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.Language != nil {
			query.Set("language", *opts.Language)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
	}
	var out *SummarySettingEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsSummariesSettingsAllPages fetches all pages from GetConversationsSummariesSettings and concatenates Entities into a single *SummarySettingEntityListing.
func GetConversationsSummariesSettingsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetConversationsSummariesSettingsOptions,
) (*SummarySettingEntityListing, error) {
	var reqOpts GetConversationsSummariesSettingsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetConversationsSummariesSettings(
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

		nextPage, err := GetConversationsSummariesSettings(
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

// GetGuide calls the GET /api/v2/guides/{guideId} endpoint.
// Get guide.
func GetGuide(
	ctx context.Context,
	c *client.Client,
	guideId string,
) (*Guide, error) {
	path := "/api/v2/guides/{guideId}"
	path = strings.ReplaceAll(path, "{"+"guideId"+"}", url.PathEscape(fmt.Sprint(guideId)))

	query := url.Values{}
	var out *Guide
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGuideJob calls the GET /api/v2/guides/{guideId}/jobs/{jobId} endpoint.
// Get the specified guide deletion job.
func GetGuideJob(
	ctx context.Context,
	c *client.Client,
	guideId string,
	jobId string,
) (*GuideJob, error) {
	path := "/api/v2/guides/{guideId}/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"guideId"+"}", url.PathEscape(fmt.Sprint(guideId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *GuideJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGuideVersion calls the GET /api/v2/guides/{guideId}/versions/{versionId} endpoint.
// Get a guide version.
func GetGuideVersion(
	ctx context.Context,
	c *client.Client,
	guideId string,
	versionId string,
) (*GuideVersion, error) {
	path := "/api/v2/guides/{guideId}/versions/{versionId}"
	path = strings.ReplaceAll(path, "{"+"guideId"+"}", url.PathEscape(fmt.Sprint(guideId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	var out *GuideVersion
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGuideVersionJob calls the GET /api/v2/guides/{guideId}/versions/{versionId}/jobs/{jobId} endpoint.
// Get the status of the publishing job for this guide version.
func GetGuideVersionJob(
	ctx context.Context,
	c *client.Client,
	guideId string,
	versionId string,
	jobId string,
) (*GuideVersionPublishJob, error) {
	path := "/api/v2/guides/{guideId}/versions/{versionId}/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"guideId"+"}", url.PathEscape(fmt.Sprint(guideId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *GuideVersionPublishJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetGuidesOptions struct {
	Name         *string
	NameContains *string
	Status       *string
	SortBy       *string
	SortOrder    *string
	PageNumber   *int
	PageSize     *int
}

// GetGuides calls the GET /api/v2/guides endpoint.
// Get all guides.
func GetGuides(
	ctx context.Context,
	c *client.Client,
	opts *GetGuidesOptions,
) (*GuideEntityListing, error) {
	path := "/api/v2/guides"

	query := url.Values{}
	if opts != nil {
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.NameContains != nil {
			query.Set("nameContains", *opts.NameContains)
		}
		if opts.Status != nil {
			query.Set("status", *opts.Status)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *GuideEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGuidesAllPages fetches all pages from GetGuides and concatenates Entities into a single *GuideEntityListing.
func GetGuidesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetGuidesOptions,
) (*GuideEntityListing, error) {
	var reqOpts GetGuidesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetGuides(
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

		nextPage, err := GetGuides(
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

// GetGuidesJob calls the GET /api/v2/guides/jobs/{jobId} endpoint.
// Get the status of the guide content generation job.
func GetGuidesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*GuideContentGenerationJob, error) {
	path := "/api/v2/guides/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *GuideContentGenerationJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGuidesTranscriptsDiscoverySnapshotId calls the GET /api/v2/guides/transcripts/discovery/{snapshotId} endpoint.
// Get the status of a discovery snapshot.
func GetGuidesTranscriptsDiscoverySnapshotId(
	ctx context.Context,
	c *client.Client,
	snapshotId string,
) (*GetDiscoveryResponse, error) {
	path := "/api/v2/guides/transcripts/discovery/{snapshotId}"
	path = strings.ReplaceAll(path, "{"+"snapshotId"+"}", url.PathEscape(fmt.Sprint(snapshotId)))

	query := url.Values{}
	var out *GetDiscoveryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetGuidesTranscriptsSnapshotGenerate calls the GET /api/v2/guides/transcripts/snapshots/{snapshotId}/generate endpoint.
// Get the status of a guide generation job.
func GetGuidesTranscriptsSnapshotGenerate(
	ctx context.Context,
	c *client.Client,
	snapshotId string,
	rfcName string,
) (*GetGenerationResponse, error) {
	path := "/api/v2/guides/transcripts/snapshots/{snapshotId}/generate"
	path = strings.ReplaceAll(path, "{"+"snapshotId"+"}", url.PathEscape(fmt.Sprint(snapshotId)))

	query := url.Values{}
	if rfcName != "" {
		query.Set("rfcName", rfcName)
	}
	var out *GetGenerationResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchAgenticVirtualagent calls the PATCH /api/v2/agentic/virtualagents/{virtualAgentId} endpoint.
// Update a virtual agent.
func PatchAgenticVirtualagent(
	ctx context.Context,
	c *client.Client,
	virtualAgentId string,
	body *UpdateAgenticVirtualAgent,
) (*AgenticVirtualAgent, error) {
	path := "/api/v2/agentic/virtualagents/{virtualAgentId}"
	path = strings.ReplaceAll(path, "{"+"virtualAgentId"+"}", url.PathEscape(fmt.Sprint(virtualAgentId)))

	query := url.Values{}
	var out *AgenticVirtualAgent
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PatchAgenticVirtualagentVersionOptions struct {
	ValidateOnly *bool
}

// PatchAgenticVirtualagentVersion calls the PATCH /api/v2/agentic/virtualagents/{virtualAgentId}/versions/{versionId} endpoint.
// Update a virtual agent version.
//
// When validateOnly is true, the update is validated without saving the version.
func PatchAgenticVirtualagentVersion(
	ctx context.Context,
	c *client.Client,
	virtualAgentId string,
	versionId string,
	body *UpdateAgenticVirtualAgentVersion,
	opts *PatchAgenticVirtualagentVersionOptions,
) (*AgenticVirtualAgentVersion, error) {
	path := "/api/v2/agentic/virtualagents/{virtualAgentId}/versions/{versionId}"
	path = strings.ReplaceAll(path, "{"+"virtualAgentId"+"}", url.PathEscape(fmt.Sprint(virtualAgentId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	if opts != nil {
		if opts.ValidateOnly != nil {
			query.Set("validateOnly", fmt.Sprint(*opts.ValidateOnly))
		}
	}
	var out *AgenticVirtualAgentVersion
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchGuide calls the PATCH /api/v2/guides/{guideId} endpoint.
// Update a guide.
func PatchGuide(
	ctx context.Context,
	c *client.Client,
	guideId string,
	body *UpdateGuide,
) (*Guide, error) {
	path := "/api/v2/guides/{guideId}"
	path = strings.ReplaceAll(path, "{"+"guideId"+"}", url.PathEscape(fmt.Sprint(guideId)))

	query := url.Values{}
	var out *Guide
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchGuideVersion calls the PATCH /api/v2/guides/{guideId}/versions/{versionId} endpoint.
// Update a guide version.
func PatchGuideVersion(
	ctx context.Context,
	c *client.Client,
	guideId string,
	versionId string,
	body *UpdateGuideVersion,
) (*GuideVersion, error) {
	path := "/api/v2/guides/{guideId}/versions/{versionId}"
	path = strings.ReplaceAll(path, "{"+"guideId"+"}", url.PathEscape(fmt.Sprint(guideId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	var out *GuideVersion
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAgenticVirtualagentVersionJobs calls the POST /api/v2/agentic/virtualagents/{virtualAgentId}/versions/{versionId}/jobs endpoint.
// Start the publishing of a virtual agent version.
func PostAgenticVirtualagentVersionJobs(
	ctx context.Context,
	c *client.Client,
	virtualAgentId string,
	versionId string,
	body *AgenticVirtualAgentVersionPublishJobRequest,
) (*AgenticVirtualAgentVersionPublishJob, error) {
	path := "/api/v2/agentic/virtualagents/{virtualAgentId}/versions/{versionId}/jobs"
	path = strings.ReplaceAll(path, "{"+"virtualAgentId"+"}", url.PathEscape(fmt.Sprint(virtualAgentId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	var out *AgenticVirtualAgentVersionPublishJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostAgenticVirtualagentVersionsOptions struct {
	ValidateOnly *bool
}

// PostAgenticVirtualagentVersions calls the POST /api/v2/agentic/virtualagents/{virtualAgentId}/versions endpoint.
// Create a virtual agent version.
//
// When validateOnly is true, the request is validated without creating a version.
func PostAgenticVirtualagentVersions(
	ctx context.Context,
	c *client.Client,
	virtualAgentId string,
	body *CreateAgenticVirtualAgentVersion,
	opts *PostAgenticVirtualagentVersionsOptions,
) (*AgenticVirtualAgentVersion, error) {
	path := "/api/v2/agentic/virtualagents/{virtualAgentId}/versions"
	path = strings.ReplaceAll(path, "{"+"virtualAgentId"+"}", url.PathEscape(fmt.Sprint(virtualAgentId)))

	query := url.Values{}
	if opts != nil {
		if opts.ValidateOnly != nil {
			query.Set("validateOnly", fmt.Sprint(*opts.ValidateOnly))
		}
	}
	var out *AgenticVirtualAgentVersion
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAgenticVirtualagents calls the POST /api/v2/agentic/virtualagents endpoint.
// Create a virtual agent.
func PostAgenticVirtualagents(
	ctx context.Context,
	c *client.Client,
	body *CreateAgenticVirtualAgent,
) (*AgenticVirtualAgent, error) {
	path := "/api/v2/agentic/virtualagents"

	query := url.Values{}
	var out *AgenticVirtualAgent
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsEmailsSummariesPreview calls the POST /api/v2/conversations/emails/summaries/preview endpoint.
// Trigger summary preview event generation.
func PostConversationsEmailsSummariesPreview(
	ctx context.Context,
	c *client.Client,
	body *EmailSummarySettingWithTranscript,
) error {
	path := "/api/v2/conversations/emails/summaries/preview"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationsEmailsSummariesSettings calls the POST /api/v2/conversations/emails/summaries/settings endpoint.
// Create an email summary setting.
func PostConversationsEmailsSummariesSettings(
	ctx context.Context,
	c *client.Client,
	body *EmailSummarySetting,
) (*EmailSummarySetting, error) {
	path := "/api/v2/conversations/emails/summaries/settings"

	query := url.Values{}
	var out *EmailSummarySetting
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsSummariesPreview calls the POST /api/v2/conversations/summaries/preview endpoint.
// Trigger summary preview event generation.
func PostConversationsSummariesPreview(
	ctx context.Context,
	c *client.Client,
	body *SummarySettingWithTranscript,
) error {
	path := "/api/v2/conversations/summaries/preview"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationsSummariesSettings calls the POST /api/v2/conversations/summaries/settings endpoint.
// Create a summary setting.
func PostConversationsSummariesSettings(
	ctx context.Context,
	c *client.Client,
	body *SummarySetting,
) (*SummarySetting, error) {
	path := "/api/v2/conversations/summaries/settings"

	query := url.Values{}
	var out *SummarySetting
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGuideSessionTurns calls the POST /api/v2/guides/{guideId}/sessions/{guideSessionId}/turns endpoint.
// Add a turn to a guide session.
//
// Creates a new turn in the specified guide session with the provided request data. If the session ID doesn't exist, a new session will be created automatically.
func PostGuideSessionTurns(
	ctx context.Context,
	c *client.Client,
	guideId string,
	guideSessionId string,
	body *GuideSessionTurnRequest,
) (*GuideSessionTurnResponse, error) {
	path := "/api/v2/guides/{guideId}/sessions/{guideSessionId}/turns"
	path = strings.ReplaceAll(path, "{"+"guideId"+"}", url.PathEscape(fmt.Sprint(guideId)))
	path = strings.ReplaceAll(path, "{"+"guideSessionId"+"}", url.PathEscape(fmt.Sprint(guideSessionId)))

	query := url.Values{}
	var out *GuideSessionTurnResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGuideVersionJobs calls the POST /api/v2/guides/{guideId}/versions/{versionId}/jobs endpoint.
// Start the publishing of a guide version.
func PostGuideVersionJobs(
	ctx context.Context,
	c *client.Client,
	guideId string,
	versionId string,
	body *GuideVersionPublishJobRequest,
) (*GuideVersionPublishJob, error) {
	path := "/api/v2/guides/{guideId}/versions/{versionId}/jobs"
	path = strings.ReplaceAll(path, "{"+"guideId"+"}", url.PathEscape(fmt.Sprint(guideId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	var out *GuideVersionPublishJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGuideVersions calls the POST /api/v2/guides/{guideId}/versions endpoint.
// Create a guide version.
func PostGuideVersions(
	ctx context.Context,
	c *client.Client,
	guideId string,
	body *CreateGuideVersion,
) (*GuideVersion, error) {
	path := "/api/v2/guides/{guideId}/versions"
	path = strings.ReplaceAll(path, "{"+"guideId"+"}", url.PathEscape(fmt.Sprint(guideId)))

	query := url.Values{}
	var out *GuideVersion
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGuides calls the POST /api/v2/guides endpoint.
// Create a guide.
func PostGuides(
	ctx context.Context,
	c *client.Client,
	body *CreateGuide,
) (*Guide, error) {
	path := "/api/v2/guides"

	query := url.Values{}
	var out *Guide
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGuidesJobs calls the POST /api/v2/guides/jobs endpoint.
// Start a guide content generation job.
func PostGuidesJobs(
	ctx context.Context,
	c *client.Client,
	body *GenerateGuideContentRequest,
) (*GuideContentGenerationJob, error) {
	path := "/api/v2/guides/jobs"

	query := url.Values{}
	var out *GuideContentGenerationJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGuidesTranscriptsDiscovery calls the POST /api/v2/guides/transcripts/discovery endpoint.
// Create a discovery job.
func PostGuidesTranscriptsDiscovery(
	ctx context.Context,
	c *client.Client,
	body *DiscoveryRequest,
) (*DiscoveryResponse, error) {
	path := "/api/v2/guides/transcripts/discovery"

	query := url.Values{}
	var out *DiscoveryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGuidesTranscriptsSnapshotGenerate calls the POST /api/v2/guides/transcripts/snapshots/{snapshotId}/generate endpoint.
// Create a guide generation job.
func PostGuidesTranscriptsSnapshotGenerate(
	ctx context.Context,
	c *client.Client,
	snapshotId string,
	body *GenerateEntryRequest,
) (*GenerateEntryResponse, error) {
	path := "/api/v2/guides/transcripts/snapshots/{snapshotId}/generate"
	path = strings.ReplaceAll(path, "{"+"snapshotId"+"}", url.PathEscape(fmt.Sprint(snapshotId)))

	query := url.Values{}
	var out *GenerateEntryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostGuidesUploads calls the POST /api/v2/guides/uploads endpoint.
// Generate presigned URL for uploading a file content to generate guide
func PostGuidesUploads(
	ctx context.Context,
	c *client.Client,
	body *UploadUrlRequest,
) (*UploadUrlResponse, error) {
	path := "/api/v2/guides/uploads"

	query := url.Values{}
	var out *UploadUrlResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsEmailsSummariesSetting calls the PUT /api/v2/conversations/emails/summaries/settings/{summarySettingId} endpoint.
// Update an email summary setting.
func PutConversationsEmailsSummariesSetting(
	ctx context.Context,
	c *client.Client,
	summarySettingId string,
	body *EmailSummarySetting,
) (*EmailSummarySetting, error) {
	path := "/api/v2/conversations/emails/summaries/settings/{summarySettingId}"
	path = strings.ReplaceAll(path, "{"+"summarySettingId"+"}", url.PathEscape(fmt.Sprint(summarySettingId)))

	query := url.Values{}
	var out *EmailSummarySetting
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsSummariesSetting calls the PUT /api/v2/conversations/summaries/settings/{summarySettingId} endpoint.
// Update a summary setting.
func PutConversationsSummariesSetting(
	ctx context.Context,
	c *client.Client,
	summarySettingId string,
	body *SummarySetting,
) (*SummarySetting, error) {
	path := "/api/v2/conversations/summaries/settings/{summarySettingId}"
	path = strings.ReplaceAll(path, "{"+"summarySettingId"+"}", url.PathEscape(fmt.Sprint(summarySettingId)))

	query := url.Values{}
	var out *SummarySetting
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
