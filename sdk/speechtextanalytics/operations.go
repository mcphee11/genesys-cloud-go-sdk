package speechtextanalytics

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteSpeechandtextanalyticsCategory calls the DELETE /api/v2/speechandtextanalytics/categories/{categoryId} endpoint.
// Delete a Speech & Text Analytics category by ID
func DeleteSpeechandtextanalyticsCategory(
	ctx context.Context,
	c *client.Client,
	categoryId string,
) error {
	path := "/api/v2/speechandtextanalytics/categories/{categoryId}"
	path = strings.ReplaceAll(path, "{"+"categoryId"+"}", url.PathEscape(fmt.Sprint(categoryId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteSpeechandtextanalyticsDictionaryfeedbackDictionaryFeedbackId calls the DELETE /api/v2/speechandtextanalytics/dictionaryfeedback/{dictionaryFeedbackId} endpoint.
// Delete a Speech & Text Analytics DictionaryFeedback by Id
func DeleteSpeechandtextanalyticsDictionaryfeedbackDictionaryFeedbackId(
	ctx context.Context,
	c *client.Client,
	dictionaryFeedbackId string,
) error {
	path := "/api/v2/speechandtextanalytics/dictionaryfeedback/{dictionaryFeedbackId}"
	path = strings.ReplaceAll(path, "{"+"dictionaryFeedbackId"+"}", url.PathEscape(fmt.Sprint(dictionaryFeedbackId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type DeleteSpeechandtextanalyticsProgramOptions struct {
	ForceDelete *bool
}

// DeleteSpeechandtextanalyticsProgram calls the DELETE /api/v2/speechandtextanalytics/programs/{programId} endpoint.
// Delete a Speech & Text Analytics program by id
func DeleteSpeechandtextanalyticsProgram(
	ctx context.Context,
	c *client.Client,
	programId string,
	opts *DeleteSpeechandtextanalyticsProgramOptions,
) (*DeleteProgramResponse, error) {
	path := "/api/v2/speechandtextanalytics/programs/{programId}"
	path = strings.ReplaceAll(path, "{"+"programId"+"}", url.PathEscape(fmt.Sprint(programId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceDelete != nil {
			query.Set("forceDelete", fmt.Sprint(*opts.ForceDelete))
		}
	}
	var out *DeleteProgramResponse
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteSpeechandtextanalyticsReprocessingJob calls the DELETE /api/v2/speechandtextanalytics/reprocessing/jobs/{jobId} endpoint.
// Delete a Speech & Text Analytics Reprocessing job by Id
func DeleteSpeechandtextanalyticsReprocessingJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) error {
	path := "/api/v2/speechandtextanalytics/reprocessing/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteSpeechandtextanalyticsSentimentfeedback calls the DELETE /api/v2/speechandtextanalytics/sentimentfeedback endpoint.
// Delete All Speech & Text Analytics SentimentFeedback
func DeleteSpeechandtextanalyticsSentimentfeedback(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/speechandtextanalytics/sentimentfeedback"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteSpeechandtextanalyticsSentimentfeedbackSentimentFeedbackId calls the DELETE /api/v2/speechandtextanalytics/sentimentfeedback/{sentimentFeedbackId} endpoint.
// Delete a Speech & Text Analytics SentimentFeedback by Id
func DeleteSpeechandtextanalyticsSentimentfeedbackSentimentFeedbackId(
	ctx context.Context,
	c *client.Client,
	sentimentFeedbackId string,
) error {
	path := "/api/v2/speechandtextanalytics/sentimentfeedback/{sentimentFeedbackId}"
	path = strings.ReplaceAll(path, "{"+"sentimentFeedbackId"+"}", url.PathEscape(fmt.Sprint(sentimentFeedbackId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteSpeechandtextanalyticsTopic calls the DELETE /api/v2/speechandtextanalytics/topics/{topicId} endpoint.
// Delete a Speech & Text Analytics topic by id
func DeleteSpeechandtextanalyticsTopic(
	ctx context.Context,
	c *client.Client,
	topicId string,
) error {
	path := "/api/v2/speechandtextanalytics/topics/{topicId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type GetSpeechandtextanalyticsCategoriesOptions struct {
	PageSize   *int
	PageNumber *int
	Name       *string
	SortOrder  *string
	SortBy     *string
	Ids        []string
}

// GetSpeechandtextanalyticsCategories calls the GET /api/v2/speechandtextanalytics/categories endpoint.
// Get the list of Speech and Text Analytics categories
func GetSpeechandtextanalyticsCategories(
	ctx context.Context,
	c *client.Client,
	opts *GetSpeechandtextanalyticsCategoriesOptions,
) (*CategoriesEntityListing, error) {
	path := "/api/v2/speechandtextanalytics/categories"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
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
		for _, v := range opts.Ids {
			if v != "" {
				query.Add("ids", v)
			}
		}
	}
	var out *CategoriesEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsCategoriesAllPages fetches all pages from GetSpeechandtextanalyticsCategories and concatenates Entities into a single *CategoriesEntityListing.
func GetSpeechandtextanalyticsCategoriesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetSpeechandtextanalyticsCategoriesOptions,
) (*CategoriesEntityListing, error) {
	var reqOpts GetSpeechandtextanalyticsCategoriesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetSpeechandtextanalyticsCategories(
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

		nextPage, err := GetSpeechandtextanalyticsCategories(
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

// GetSpeechandtextanalyticsCategory calls the GET /api/v2/speechandtextanalytics/categories/{categoryId} endpoint.
// Get a Speech & Text Analytics Category by ID
func GetSpeechandtextanalyticsCategory(
	ctx context.Context,
	c *client.Client,
	categoryId string,
) (*StaCategory, error) {
	path := "/api/v2/speechandtextanalytics/categories/{categoryId}"
	path = strings.ReplaceAll(path, "{"+"categoryId"+"}", url.PathEscape(fmt.Sprint(categoryId)))

	query := url.Values{}
	var out *StaCategory
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsConversation calls the GET /api/v2/speechandtextanalytics/conversations/{conversationId} endpoint.
// Get Speech and Text Analytics for a specific conversation
func GetSpeechandtextanalyticsConversation(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) (*ConversationMetrics, error) {
	path := "/api/v2/speechandtextanalytics/conversations/{conversationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *ConversationMetrics
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSpeechandtextanalyticsConversationCategoriesOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetSpeechandtextanalyticsConversationCategories calls the GET /api/v2/speechandtextanalytics/conversations/{conversationId}/categories endpoint.
// Get the list of detected Speech and Text Analytics categories of conversation
func GetSpeechandtextanalyticsConversationCategories(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	opts *GetSpeechandtextanalyticsConversationCategoriesOptions,
) (*ConversationCategoriesEntityListing, error) {
	path := "/api/v2/speechandtextanalytics/conversations/{conversationId}/categories"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *ConversationCategoriesEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsConversationCategoriesAllPages fetches all pages from GetSpeechandtextanalyticsConversationCategories and concatenates Entities into a single *ConversationCategoriesEntityListing.
func GetSpeechandtextanalyticsConversationCategoriesAllPages(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	opts *GetSpeechandtextanalyticsConversationCategoriesOptions,
) (*ConversationCategoriesEntityListing, error) {
	var reqOpts GetSpeechandtextanalyticsConversationCategoriesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetSpeechandtextanalyticsConversationCategories(
		ctx,
		c,
		conversationId,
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

		nextPage, err := GetSpeechandtextanalyticsConversationCategories(
			ctx,
			c,
			conversationId,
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

// GetSpeechandtextanalyticsConversationCommunicationTranscriptoutline calls the GET /api/v2/speechandtextanalytics/conversations/{conversationId}/communications/{communicationId}/transcriptoutline endpoint.
// Get the transcript outline for a specific conversation and communication.
func GetSpeechandtextanalyticsConversationCommunicationTranscriptoutline(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	communicationId string,
) (*TranscriptOutlineResponse, error) {
	path := "/api/v2/speechandtextanalytics/conversations/{conversationId}/communications/{communicationId}/transcriptoutline"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	var out *TranscriptOutlineResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsConversationCommunicationTranscripturl calls the GET /api/v2/speechandtextanalytics/conversations/{conversationId}/communications/{communicationId}/transcripturl endpoint.
// Get the pre-signed S3 URL for the transcript of a specific communication of a conversation
func GetSpeechandtextanalyticsConversationCommunicationTranscripturl(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	communicationId string,
) (*TranscriptUrl, error) {
	path := "/api/v2/speechandtextanalytics/conversations/{conversationId}/communications/{communicationId}/transcripturl"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	var out *TranscriptUrl
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsConversationCommunicationTranscripturls calls the GET /api/v2/speechandtextanalytics/conversations/{conversationId}/communications/{communicationId}/transcripturls endpoint.
// Get the list of pre-signed S3 URL for the transcripts of a specific communication of a conversation
func GetSpeechandtextanalyticsConversationCommunicationTranscripturls(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	communicationId string,
) (*TranscriptUrls, error) {
	path := "/api/v2/speechandtextanalytics/conversations/{conversationId}/communications/{communicationId}/transcripturls"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	var out *TranscriptUrls
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsConversationSentiments calls the GET /api/v2/speechandtextanalytics/conversations/{conversationId}/sentiments endpoint.
// Get sentiment data
func GetSpeechandtextanalyticsConversationSentiments(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) (*SentimentData, error) {
	path := "/api/v2/speechandtextanalytics/conversations/{conversationId}/sentiments"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *SentimentData
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsConversationSummaries calls the GET /api/v2/speechandtextanalytics/conversations/{conversationId}/summaries endpoint.
// Get conversation summaries by conversation id.
func GetSpeechandtextanalyticsConversationSummaries(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) (*SpeechTextAnalyticsConversationSummaryListing, error) {
	path := "/api/v2/speechandtextanalytics/conversations/{conversationId}/summaries"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *SpeechTextAnalyticsConversationSummaryListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSpeechandtextanalyticsDictionaryfeedbackOptions struct {
	Dialect             *string
	TranscriptionEngine *string
	NextPage            *string
	PageSize            *int
}

// GetSpeechandtextanalyticsDictionaryfeedback calls the GET /api/v2/speechandtextanalytics/dictionaryfeedback endpoint.
// Get the list of Speech & Text Analytics dictionary feedbacks
func GetSpeechandtextanalyticsDictionaryfeedback(
	ctx context.Context,
	c *client.Client,
	opts *GetSpeechandtextanalyticsDictionaryfeedbackOptions,
) (*DictionaryFeedbackEntityListing, error) {
	path := "/api/v2/speechandtextanalytics/dictionaryfeedback"

	query := url.Values{}
	if opts != nil {
		if opts.Dialect != nil {
			query.Set("dialect", *opts.Dialect)
		}
		if opts.TranscriptionEngine != nil {
			query.Set("transcriptionEngine", *opts.TranscriptionEngine)
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *DictionaryFeedbackEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsDictionaryfeedbackDictionaryFeedbackId calls the GET /api/v2/speechandtextanalytics/dictionaryfeedback/{dictionaryFeedbackId} endpoint.
// Get a Speech & Text Analytics dictionary feedback by id
func GetSpeechandtextanalyticsDictionaryfeedbackDictionaryFeedbackId(
	ctx context.Context,
	c *client.Client,
	dictionaryFeedbackId string,
) (*DictionaryFeedback, error) {
	path := "/api/v2/speechandtextanalytics/dictionaryfeedback/{dictionaryFeedbackId}"
	path = strings.ReplaceAll(path, "{"+"dictionaryFeedbackId"+"}", url.PathEscape(fmt.Sprint(dictionaryFeedbackId)))

	query := url.Values{}
	var out *DictionaryFeedback
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsProgram calls the GET /api/v2/speechandtextanalytics/programs/{programId} endpoint.
// Get a Speech & Text Analytics program by id
func GetSpeechandtextanalyticsProgram(
	ctx context.Context,
	c *client.Client,
	programId string,
) (*Program, error) {
	path := "/api/v2/speechandtextanalytics/programs/{programId}"
	path = strings.ReplaceAll(path, "{"+"programId"+"}", url.PathEscape(fmt.Sprint(programId)))

	query := url.Values{}
	var out *Program
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsProgramMappings calls the GET /api/v2/speechandtextanalytics/programs/{programId}/mappings endpoint.
// Get Speech & Text Analytics program mappings to queues and flows by id
func GetSpeechandtextanalyticsProgramMappings(
	ctx context.Context,
	c *client.Client,
	programId string,
) (*TopicsDefinitionsProgramMappings, error) {
	path := "/api/v2/speechandtextanalytics/programs/{programId}/mappings"
	path = strings.ReplaceAll(path, "{"+"programId"+"}", url.PathEscape(fmt.Sprint(programId)))

	query := url.Values{}
	var out *TopicsDefinitionsProgramMappings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsProgramSettingsInsights calls the GET /api/v2/speechandtextanalytics/programs/{programId}/settings/insights endpoint.
// Get AI Insights settings of a program
func GetSpeechandtextanalyticsProgramSettingsInsights(
	ctx context.Context,
	c *client.Client,
	programId string,
) (*ProgramInsightsSettings, error) {
	path := "/api/v2/speechandtextanalytics/programs/{programId}/settings/insights"
	path = strings.ReplaceAll(path, "{"+"programId"+"}", url.PathEscape(fmt.Sprint(programId)))

	query := url.Values{}
	var out *ProgramInsightsSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsProgramSettingsProcessing calls the GET /api/v2/speechandtextanalytics/programs/{programId}/settings/processing endpoint.
// Get program processing settings
func GetSpeechandtextanalyticsProgramSettingsProcessing(
	ctx context.Context,
	c *client.Client,
	programId string,
) (*ProgramProcessingSettings, error) {
	path := "/api/v2/speechandtextanalytics/programs/{programId}/settings/processing"
	path = strings.ReplaceAll(path, "{"+"programId"+"}", url.PathEscape(fmt.Sprint(programId)))

	query := url.Values{}
	var out *ProgramProcessingSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsProgramTranscriptionengines calls the GET /api/v2/speechandtextanalytics/programs/{programId}/transcriptionengines endpoint.
// Get transcription engine settings of a program
func GetSpeechandtextanalyticsProgramTranscriptionengines(
	ctx context.Context,
	c *client.Client,
	programId string,
) (*ProgramTranscriptionEngines, error) {
	path := "/api/v2/speechandtextanalytics/programs/{programId}/transcriptionengines"
	path = strings.ReplaceAll(path, "{"+"programId"+"}", url.PathEscape(fmt.Sprint(programId)))

	query := url.Values{}
	var out *ProgramTranscriptionEngines
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSpeechandtextanalyticsProgramsOptions struct {
	NextPage  *string
	PageSize  *int
	State     *string
	Name      *string
	Ids       []string
	SortBy    *string
	SortOrder *string
}

// GetSpeechandtextanalyticsPrograms calls the GET /api/v2/speechandtextanalytics/programs endpoint.
// Get the list of Speech & Text Analytics programs
func GetSpeechandtextanalyticsPrograms(
	ctx context.Context,
	c *client.Client,
	opts *GetSpeechandtextanalyticsProgramsOptions,
) (*ProgramsEntityListing, error) {
	path := "/api/v2/speechandtextanalytics/programs"

	query := url.Values{}
	if opts != nil {
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.State != nil {
			query.Set("state", *opts.State)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.Ids {
			if v != "" {
				query.Add("ids", v)
			}
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *ProgramsEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsProgramsGeneralJob calls the GET /api/v2/speechandtextanalytics/programs/general/jobs/{jobId} endpoint.
// Get a Speech & Text Analytics general program job by id
func GetSpeechandtextanalyticsProgramsGeneralJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*GeneralProgramJob, error) {
	path := "/api/v2/speechandtextanalytics/programs/general/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *GeneralProgramJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSpeechandtextanalyticsProgramsMappingsOptions struct {
	NextPage *string
	PageSize *int
}

// GetSpeechandtextanalyticsProgramsMappings calls the GET /api/v2/speechandtextanalytics/programs/mappings endpoint.
// Get the list of Speech & Text Analytics programs mappings to queues and flows
func GetSpeechandtextanalyticsProgramsMappings(
	ctx context.Context,
	c *client.Client,
	opts *GetSpeechandtextanalyticsProgramsMappingsOptions,
) (*TopicsDefinitionsProgramsMappingsEntityListing, error) {
	path := "/api/v2/speechandtextanalytics/programs/mappings"

	query := url.Values{}
	if opts != nil {
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *TopicsDefinitionsProgramsMappingsEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsProgramsPublishjob calls the GET /api/v2/speechandtextanalytics/programs/publishjobs/{jobId} endpoint.
// Get a Speech & Text Analytics publish programs job by id
func GetSpeechandtextanalyticsProgramsPublishjob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*ProgramJob, error) {
	path := "/api/v2/speechandtextanalytics/programs/publishjobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ProgramJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSpeechandtextanalyticsProgramsSettingsInsightsOptions struct {
	PageSize   *int
	PageNumber *int
	ProgramIds []string
}

// GetSpeechandtextanalyticsProgramsSettingsInsights calls the GET /api/v2/speechandtextanalytics/programs/settings/insights endpoint.
// Get the list of program AI Insights settings for the organization
func GetSpeechandtextanalyticsProgramsSettingsInsights(
	ctx context.Context,
	c *client.Client,
	opts *GetSpeechandtextanalyticsProgramsSettingsInsightsOptions,
) (*ProgramInsightsSettingsEntityListing, error) {
	path := "/api/v2/speechandtextanalytics/programs/settings/insights"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		for _, v := range opts.ProgramIds {
			if v != "" {
				query.Add("programIds", v)
			}
		}
	}
	var out *ProgramInsightsSettingsEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsProgramsSettingsInsightsAllPages fetches all pages from GetSpeechandtextanalyticsProgramsSettingsInsights and concatenates Entities into a single *ProgramInsightsSettingsEntityListing.
func GetSpeechandtextanalyticsProgramsSettingsInsightsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetSpeechandtextanalyticsProgramsSettingsInsightsOptions,
) (*ProgramInsightsSettingsEntityListing, error) {
	var reqOpts GetSpeechandtextanalyticsProgramsSettingsInsightsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetSpeechandtextanalyticsProgramsSettingsInsights(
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

		nextPage, err := GetSpeechandtextanalyticsProgramsSettingsInsights(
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

type GetSpeechandtextanalyticsProgramsSettingsProcessingOptions struct {
	PageSize   *int
	PageNumber *int
	ProgramIds []string
}

// GetSpeechandtextanalyticsProgramsSettingsProcessing calls the GET /api/v2/speechandtextanalytics/programs/settings/processing endpoint.
// Get the list of program processing settings for the organization
func GetSpeechandtextanalyticsProgramsSettingsProcessing(
	ctx context.Context,
	c *client.Client,
	opts *GetSpeechandtextanalyticsProgramsSettingsProcessingOptions,
) (*ProgramProcessingSettingsEntityListing, error) {
	path := "/api/v2/speechandtextanalytics/programs/settings/processing"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		for _, v := range opts.ProgramIds {
			if v != "" {
				query.Add("programIds", v)
			}
		}
	}
	var out *ProgramProcessingSettingsEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsProgramsSettingsProcessingAllPages fetches all pages from GetSpeechandtextanalyticsProgramsSettingsProcessing and concatenates Entities into a single *ProgramProcessingSettingsEntityListing.
func GetSpeechandtextanalyticsProgramsSettingsProcessingAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetSpeechandtextanalyticsProgramsSettingsProcessingOptions,
) (*ProgramProcessingSettingsEntityListing, error) {
	var reqOpts GetSpeechandtextanalyticsProgramsSettingsProcessingOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetSpeechandtextanalyticsProgramsSettingsProcessing(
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

		nextPage, err := GetSpeechandtextanalyticsProgramsSettingsProcessing(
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

// GetSpeechandtextanalyticsProgramsTopiclinksJob calls the GET /api/v2/speechandtextanalytics/programs/topiclinks/jobs/{jobId} endpoint.
// Get a Speech & Text Analytics program-topic links job by id
func GetSpeechandtextanalyticsProgramsTopiclinksJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*ProgramTopicLinksJob, error) {
	path := "/api/v2/speechandtextanalytics/programs/topiclinks/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ProgramTopicLinksJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsProgramsTranscriptionenginesDialects calls the GET /api/v2/speechandtextanalytics/programs/transcriptionengines/dialects endpoint.
// Get supported dialects for each transcription engine
func GetSpeechandtextanalyticsProgramsTranscriptionenginesDialects(
	ctx context.Context,
	c *client.Client,
) (*SupportedDialectsEntityListing, error) {
	path := "/api/v2/speechandtextanalytics/programs/transcriptionengines/dialects"

	query := url.Values{}
	var out *SupportedDialectsEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSpeechandtextanalyticsProgramsUnpublishedOptions struct {
	NextPage *string
	PageSize *int
}

// GetSpeechandtextanalyticsProgramsUnpublished calls the GET /api/v2/speechandtextanalytics/programs/unpublished endpoint.
// Get the list of Speech & Text Analytics unpublished programs
func GetSpeechandtextanalyticsProgramsUnpublished(
	ctx context.Context,
	c *client.Client,
	opts *GetSpeechandtextanalyticsProgramsUnpublishedOptions,
) (*UnpublishedProgramsEntityListing, error) {
	path := "/api/v2/speechandtextanalytics/programs/unpublished"

	query := url.Values{}
	if opts != nil {
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *UnpublishedProgramsEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsReprocessingJob calls the GET /api/v2/speechandtextanalytics/reprocessing/jobs/{jobId} endpoint.
// Get a Speech & Text Analytics reprocess job by id
func GetSpeechandtextanalyticsReprocessingJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*ReprocessJobResponse, error) {
	path := "/api/v2/speechandtextanalytics/reprocessing/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ReprocessJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsReprocessingJobInteractions calls the GET /api/v2/speechandtextanalytics/reprocessing/jobs/{jobId}/interactions endpoint.
// Get a Speech & Text Analytics Reprocessing interactions statuses by job id
func GetSpeechandtextanalyticsReprocessingJobInteractions(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*ReprocessInteractionsByJobIdResponse, error) {
	path := "/api/v2/speechandtextanalytics/reprocessing/jobs/{jobId}/interactions"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ReprocessInteractionsByJobIdResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSpeechandtextanalyticsReprocessingJobsOptions struct {
	PageSize   *int
	PageNumber *int
	SortOrder  *string
	Name       *string
}

// GetSpeechandtextanalyticsReprocessingJobs calls the GET /api/v2/speechandtextanalytics/reprocessing/jobs endpoint.
// Get the list of Speech & Text Analytics reprocess jobs
func GetSpeechandtextanalyticsReprocessingJobs(
	ctx context.Context,
	c *client.Client,
	opts *GetSpeechandtextanalyticsReprocessingJobsOptions,
) (*ReprocessJobEntityListingResponse, error) {
	path := "/api/v2/speechandtextanalytics/reprocessing/jobs"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
	}
	var out *ReprocessJobEntityListingResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsReprocessingJobsAllPages fetches all pages from GetSpeechandtextanalyticsReprocessingJobs and concatenates Entities into a single *ReprocessJobEntityListingResponse.
func GetSpeechandtextanalyticsReprocessingJobsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetSpeechandtextanalyticsReprocessingJobsOptions,
) (*ReprocessJobEntityListingResponse, error) {
	var reqOpts GetSpeechandtextanalyticsReprocessingJobsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetSpeechandtextanalyticsReprocessingJobs(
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

		nextPage, err := GetSpeechandtextanalyticsReprocessingJobs(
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

// GetSpeechandtextanalyticsSentimentDialects calls the GET /api/v2/speechandtextanalytics/sentiment/dialects endpoint.
// Get the list of Speech & Text Analytics sentiment supported dialects
func GetSpeechandtextanalyticsSentimentDialects(
	ctx context.Context,
	c *client.Client,
) (*EntityListing, error) {
	path := "/api/v2/speechandtextanalytics/sentiment/dialects"

	query := url.Values{}
	var out *EntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSpeechandtextanalyticsSentimentfeedbackOptions struct {
	Dialect *string
}

// GetSpeechandtextanalyticsSentimentfeedback calls the GET /api/v2/speechandtextanalytics/sentimentfeedback endpoint.
// Get the list of Speech & Text Analytics SentimentFeedback
func GetSpeechandtextanalyticsSentimentfeedback(
	ctx context.Context,
	c *client.Client,
	opts *GetSpeechandtextanalyticsSentimentfeedbackOptions,
) (*SentimentFeedbackEntityListing, error) {
	path := "/api/v2/speechandtextanalytics/sentimentfeedback"

	query := url.Values{}
	if opts != nil {
		if opts.Dialect != nil {
			query.Set("dialect", *opts.Dialect)
		}
	}
	var out *SentimentFeedbackEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsSettings calls the GET /api/v2/speechandtextanalytics/settings endpoint.
// Get Speech And Text Analytics Settings
func GetSpeechandtextanalyticsSettings(
	ctx context.Context,
	c *client.Client,
) (*SpeechTextAnalyticsSettingsResponse, error) {
	path := "/api/v2/speechandtextanalytics/settings"

	query := url.Values{}
	var out *SpeechTextAnalyticsSettingsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsTopic calls the GET /api/v2/speechandtextanalytics/topics/{topicId} endpoint.
// Get a Speech & Text Analytics topic by id
func GetSpeechandtextanalyticsTopic(
	ctx context.Context,
	c *client.Client,
	topicId string,
) (*Topic, error) {
	path := "/api/v2/speechandtextanalytics/topics/{topicId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))

	query := url.Values{}
	var out *Topic
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSpeechandtextanalyticsTopicsOptions struct {
	NextPage   *string
	PageSize   *int
	PageNumber *int
	State      *string
	Name       *string
	Ids        []string
	Dialects   []string
	SortBy     *string
	SortOrder  *string
}

// GetSpeechandtextanalyticsTopics calls the GET /api/v2/speechandtextanalytics/topics endpoint.
// Get the list of Speech & Text Analytics topics
func GetSpeechandtextanalyticsTopics(
	ctx context.Context,
	c *client.Client,
	opts *GetSpeechandtextanalyticsTopicsOptions,
) (*TopicsEntityListing, error) {
	path := "/api/v2/speechandtextanalytics/topics"

	query := url.Values{}
	if opts != nil {
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.State != nil {
			query.Set("state", *opts.State)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.Ids {
			if v != "" {
				query.Add("ids", v)
			}
		}
		for _, v := range opts.Dialects {
			if v != "" {
				query.Add("dialects", v)
			}
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *TopicsEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsTopicsAllPages fetches all pages from GetSpeechandtextanalyticsTopics and concatenates Entities into a single *TopicsEntityListing.
func GetSpeechandtextanalyticsTopicsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetSpeechandtextanalyticsTopicsOptions,
) (*TopicsEntityListing, error) {
	var reqOpts GetSpeechandtextanalyticsTopicsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetSpeechandtextanalyticsTopics(
		ctx,
		c,
		&reqOpts,
	)
	if err != nil || first == nil {
		return first, err
	}

	pageCount := client.Deref(first.PageCount)
	if pageCount <= 1 || len(first.Entities) == 0 {
		return first, nil
	}

	for page := 2; page <= pageCount; page++ {
		if err := ctx.Err(); err != nil {
			return first, err
		}
		reqOpts.PageNumber = client.Ptr(page)

		nextPage, err := GetSpeechandtextanalyticsTopics(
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
	first.PageCount = client.Ptr(1)
	return first, nil
}

// GetSpeechandtextanalyticsTopicsDialects calls the GET /api/v2/speechandtextanalytics/topics/dialects endpoint.
// Get list of supported Speech & Text Analytics topics dialects
func GetSpeechandtextanalyticsTopicsDialects(
	ctx context.Context,
	c *client.Client,
) (*EntityListing, error) {
	path := "/api/v2/speechandtextanalytics/topics/dialects"

	query := url.Values{}
	var out *EntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSpeechandtextanalyticsTopicsGeneralOptions struct {
	Dialect *string
}

// GetSpeechandtextanalyticsTopicsGeneral calls the GET /api/v2/speechandtextanalytics/topics/general endpoint.
// Get the Speech & Text Analytics general topics for a given dialect
func GetSpeechandtextanalyticsTopicsGeneral(
	ctx context.Context,
	c *client.Client,
	opts *GetSpeechandtextanalyticsTopicsGeneralOptions,
) (*GeneralTopicsEntityListing, error) {
	path := "/api/v2/speechandtextanalytics/topics/general"

	query := url.Values{}
	if opts != nil {
		if opts.Dialect != nil {
			query.Set("dialect", *opts.Dialect)
		}
	}
	var out *GeneralTopicsEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSpeechandtextanalyticsTopicsGeneralStatusOptions struct {
	Dialect *string
}

// GetSpeechandtextanalyticsTopicsGeneralStatus calls the GET /api/v2/speechandtextanalytics/topics/general/status endpoint.
// Get the list of general topics from the org and the system with their current status
func GetSpeechandtextanalyticsTopicsGeneralStatus(
	ctx context.Context,
	c *client.Client,
	opts *GetSpeechandtextanalyticsTopicsGeneralStatusOptions,
) (*UnifiedGeneralTopicEntityListing, error) {
	path := "/api/v2/speechandtextanalytics/topics/general/status"

	query := url.Values{}
	if opts != nil {
		if opts.Dialect != nil {
			query.Set("dialect", *opts.Dialect)
		}
	}
	var out *UnifiedGeneralTopicEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsTopicsGeneratedphrasesJob calls the GET /api/v2/speechandtextanalytics/topics/generatedphrases/jobs/{jobId} endpoint.
// Get a Speech & Text Analytics GenAI phrases job by id
func GetSpeechandtextanalyticsTopicsGeneratedphrasesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*GenAIPhrasesJob, error) {
	path := "/api/v2/speechandtextanalytics/topics/generatedphrases/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *GenAIPhrasesJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsTopicsPublishjob calls the GET /api/v2/speechandtextanalytics/topics/publishjobs/{jobId} endpoint.
// Get a Speech & Text Analytics publish topics job by id
func GetSpeechandtextanalyticsTopicsPublishjob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*TopicJob, error) {
	path := "/api/v2/speechandtextanalytics/topics/publishjobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *TopicJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsTopicsTestphraseJob calls the GET /api/v2/speechandtextanalytics/topics/testphrase/jobs/{jobId} endpoint.
// Get a Speech & Text Analytics test topics phrase job by id
func GetSpeechandtextanalyticsTopicsTestphraseJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*TestTopicPhraseJob, error) {
	path := "/api/v2/speechandtextanalytics/topics/testphrase/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *TestTopicPhraseJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSpeechandtextanalyticsTranslationsLanguageConversationOptions struct {
	CommunicationId *string
	RecordingId     *string
}

// GetSpeechandtextanalyticsTranslationsLanguageConversation calls the GET /api/v2/speechandtextanalytics/translations/languages/{languageId}/conversations/{conversationId} endpoint.
// Translate a single interaction recording (or an email conversation)
func GetSpeechandtextanalyticsTranslationsLanguageConversation(
	ctx context.Context,
	c *client.Client,
	languageId string,
	conversationId string,
	opts *GetSpeechandtextanalyticsTranslationsLanguageConversationOptions,
) (*CommunicationTranslationList, error) {
	path := "/api/v2/speechandtextanalytics/translations/languages/{languageId}/conversations/{conversationId}"
	path = strings.ReplaceAll(path, "{"+"languageId"+"}", url.PathEscape(fmt.Sprint(languageId)))
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	if opts != nil {
		if opts.CommunicationId != nil {
			query.Set("communicationId", *opts.CommunicationId)
		}
		if opts.RecordingId != nil {
			query.Set("recordingId", *opts.RecordingId)
		}
	}
	var out *CommunicationTranslationList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSpeechandtextanalyticsTranslationsLanguages calls the GET /api/v2/speechandtextanalytics/translations/languages endpoint.
// Get supported translation languages
func GetSpeechandtextanalyticsTranslationsLanguages(
	ctx context.Context,
	c *client.Client,
) (*TranslateSupportedLanguageList, error) {
	path := "/api/v2/speechandtextanalytics/translations/languages"

	query := url.Values{}
	var out *TranslateSupportedLanguageList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchSpeechandtextanalyticsProgramSettingsProcessing calls the PATCH /api/v2/speechandtextanalytics/programs/{programId}/settings/processing endpoint.
// Update program processing settings
func PatchSpeechandtextanalyticsProgramSettingsProcessing(
	ctx context.Context,
	c *client.Client,
	programId string,
	body *ProcessingSettingsRequest,
) (*ProgramProcessingSettingsPatchResponse, error) {
	path := "/api/v2/speechandtextanalytics/programs/{programId}/settings/processing"
	path = strings.ReplaceAll(path, "{"+"programId"+"}", url.PathEscape(fmt.Sprint(programId)))

	query := url.Values{}
	var out *ProgramProcessingSettingsPatchResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchSpeechandtextanalyticsSettings calls the PATCH /api/v2/speechandtextanalytics/settings endpoint.
// Patch Speech And Text Analytics Settings
func PatchSpeechandtextanalyticsSettings(
	ctx context.Context,
	c *client.Client,
	body *SpeechTextAnalyticsSettingsRequest,
) (*SpeechTextAnalyticsSettingsResponse, error) {
	path := "/api/v2/speechandtextanalytics/settings"

	query := url.Values{}
	var out *SpeechTextAnalyticsSettingsResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSpeechandtextanalyticsCategories calls the POST /api/v2/speechandtextanalytics/categories endpoint.
// Create new Speech & Text Analytics category
func PostSpeechandtextanalyticsCategories(
	ctx context.Context,
	c *client.Client,
	body *CategoryRequest,
) (*StaCategory, error) {
	path := "/api/v2/speechandtextanalytics/categories"

	query := url.Values{}
	var out *StaCategory
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSpeechandtextanalyticsDictionaryfeedback calls the POST /api/v2/speechandtextanalytics/dictionaryfeedback endpoint.
// Create a Speech & Text Analytics DictionaryFeedback
func PostSpeechandtextanalyticsDictionaryfeedback(
	ctx context.Context,
	c *client.Client,
	body *DictionaryFeedback,
) (*DictionaryFeedback, error) {
	path := "/api/v2/speechandtextanalytics/dictionaryfeedback"

	query := url.Values{}
	var out *DictionaryFeedback
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSpeechandtextanalyticsPrograms calls the POST /api/v2/speechandtextanalytics/programs endpoint.
// Create new Speech & Text Analytics program
func PostSpeechandtextanalyticsPrograms(
	ctx context.Context,
	c *client.Client,
	body *ProgramRequest,
) (*Program, error) {
	path := "/api/v2/speechandtextanalytics/programs"

	query := url.Values{}
	var out *Program
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSpeechandtextanalyticsProgramsGeneralJobs calls the POST /api/v2/speechandtextanalytics/programs/general/jobs endpoint.
// Create new Speech & Text Analytics general program job
func PostSpeechandtextanalyticsProgramsGeneralJobs(
	ctx context.Context,
	c *client.Client,
	body *GeneralProgramJobRequest,
) (*GeneralProgramJob, error) {
	path := "/api/v2/speechandtextanalytics/programs/general/jobs"

	query := url.Values{}
	var out *GeneralProgramJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSpeechandtextanalyticsProgramsPublishjobs calls the POST /api/v2/speechandtextanalytics/programs/publishjobs endpoint.
// Create new Speech & Text Analytics publish programs job
func PostSpeechandtextanalyticsProgramsPublishjobs(
	ctx context.Context,
	c *client.Client,
	body *ProgramJobRequest,
) (*ProgramJob, error) {
	path := "/api/v2/speechandtextanalytics/programs/publishjobs"

	query := url.Values{}
	var out *ProgramJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSpeechandtextanalyticsReprocessingJobs calls the POST /api/v2/speechandtextanalytics/reprocessing/jobs endpoint.
// Create a Speech & Text Analytics reprocess job.
func PostSpeechandtextanalyticsReprocessingJobs(
	ctx context.Context,
	c *client.Client,
	body *CreateReprocessJobRequest,
) (*ReprocessJobResponse, error) {
	path := "/api/v2/speechandtextanalytics/reprocessing/jobs"

	query := url.Values{}
	var out *ReprocessJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSpeechandtextanalyticsSentimentfeedback calls the POST /api/v2/speechandtextanalytics/sentimentfeedback endpoint.
// Create a Speech & Text Analytics SentimentFeedback
func PostSpeechandtextanalyticsSentimentfeedback(
	ctx context.Context,
	c *client.Client,
	body *SentimentFeedback,
) (*SentimentFeedback, error) {
	path := "/api/v2/speechandtextanalytics/sentimentfeedback"

	query := url.Values{}
	var out *SentimentFeedback
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSpeechandtextanalyticsTopics calls the POST /api/v2/speechandtextanalytics/topics endpoint.
// Create new Speech & Text Analytics topic
func PostSpeechandtextanalyticsTopics(
	ctx context.Context,
	c *client.Client,
	body *TopicRequest,
) (*Topic, error) {
	path := "/api/v2/speechandtextanalytics/topics"

	query := url.Values{}
	var out *Topic
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSpeechandtextanalyticsTopicsGeneratedphrasesJobs calls the POST /api/v2/speechandtextanalytics/topics/generatedphrases/jobs endpoint.
// Create new Speech & Text Analytics GenAI topic phrases generation job
func PostSpeechandtextanalyticsTopicsGeneratedphrasesJobs(
	ctx context.Context,
	c *client.Client,
	body *GenAIPhrasesJobRequest,
) (*GenAIPhrasesJobs, error) {
	path := "/api/v2/speechandtextanalytics/topics/generatedphrases/jobs"

	query := url.Values{}
	var out *GenAIPhrasesJobs
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSpeechandtextanalyticsTopicsPublishjobs calls the POST /api/v2/speechandtextanalytics/topics/publishjobs endpoint.
// Create new Speech & Text Analytics publish topics job
func PostSpeechandtextanalyticsTopicsPublishjobs(
	ctx context.Context,
	c *client.Client,
	body *TopicJobRequest,
) (*TopicJob, error) {
	path := "/api/v2/speechandtextanalytics/topics/publishjobs"

	query := url.Values{}
	var out *TopicJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSpeechandtextanalyticsTopicsTestphraseJobs calls the POST /api/v2/speechandtextanalytics/topics/testphrase/jobs endpoint.
// Create new Speech & Text Analytics test topic phrase job
func PostSpeechandtextanalyticsTopicsTestphraseJobs(
	ctx context.Context,
	c *client.Client,
	body *TestTopicPhraseJobRequest,
) (*TestTopicPhraseJobs, error) {
	path := "/api/v2/speechandtextanalytics/topics/testphrase/jobs"

	query := url.Values{}
	var out *TestTopicPhraseJobs
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutSpeechandtextanalyticsCategory calls the PUT /api/v2/speechandtextanalytics/categories/{categoryId} endpoint.
// Update a Speech & Text Analytics category by ID
func PutSpeechandtextanalyticsCategory(
	ctx context.Context,
	c *client.Client,
	categoryId string,
	body *CategoryRequest,
) (*StaCategory, error) {
	path := "/api/v2/speechandtextanalytics/categories/{categoryId}"
	path = strings.ReplaceAll(path, "{"+"categoryId"+"}", url.PathEscape(fmt.Sprint(categoryId)))

	query := url.Values{}
	var out *StaCategory
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutSpeechandtextanalyticsDictionaryfeedbackDictionaryFeedbackId calls the PUT /api/v2/speechandtextanalytics/dictionaryfeedback/{dictionaryFeedbackId} endpoint.
// Update existing Speech & Text Analytics dictionary feedback by id
func PutSpeechandtextanalyticsDictionaryfeedbackDictionaryFeedbackId(
	ctx context.Context,
	c *client.Client,
	dictionaryFeedbackId string,
	body *DictionaryFeedback,
) (*DictionaryFeedback, error) {
	path := "/api/v2/speechandtextanalytics/dictionaryfeedback/{dictionaryFeedbackId}"
	path = strings.ReplaceAll(path, "{"+"dictionaryFeedbackId"+"}", url.PathEscape(fmt.Sprint(dictionaryFeedbackId)))

	query := url.Values{}
	var out *DictionaryFeedback
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutSpeechandtextanalyticsProgram calls the PUT /api/v2/speechandtextanalytics/programs/{programId} endpoint.
// Update existing Speech & Text Analytics program
func PutSpeechandtextanalyticsProgram(
	ctx context.Context,
	c *client.Client,
	programId string,
	body *ProgramRequest,
) (*Program, error) {
	path := "/api/v2/speechandtextanalytics/programs/{programId}"
	path = strings.ReplaceAll(path, "{"+"programId"+"}", url.PathEscape(fmt.Sprint(programId)))

	query := url.Values{}
	var out *Program
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutSpeechandtextanalyticsProgramMappings calls the PUT /api/v2/speechandtextanalytics/programs/{programId}/mappings endpoint.
// Set Speech & Text Analytics program mappings to queues and flows
func PutSpeechandtextanalyticsProgramMappings(
	ctx context.Context,
	c *client.Client,
	programId string,
	body *ProgramMappingsRequest,
) (*TopicsDefinitionsProgramMappings, error) {
	path := "/api/v2/speechandtextanalytics/programs/{programId}/mappings"
	path = strings.ReplaceAll(path, "{"+"programId"+"}", url.PathEscape(fmt.Sprint(programId)))

	query := url.Values{}
	var out *TopicsDefinitionsProgramMappings
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutSpeechandtextanalyticsProgramSettingsInsights calls the PUT /api/v2/speechandtextanalytics/programs/{programId}/settings/insights endpoint.
// Update AI Insights settings of a program
func PutSpeechandtextanalyticsProgramSettingsInsights(
	ctx context.Context,
	c *client.Client,
	programId string,
	body *InsightsSettingsRequest,
) (*ProgramInsightsSettings, error) {
	path := "/api/v2/speechandtextanalytics/programs/{programId}/settings/insights"
	path = strings.ReplaceAll(path, "{"+"programId"+"}", url.PathEscape(fmt.Sprint(programId)))

	query := url.Values{}
	var out *ProgramInsightsSettings
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutSpeechandtextanalyticsProgramTranscriptionengines calls the PUT /api/v2/speechandtextanalytics/programs/{programId}/transcriptionengines endpoint.
// Update transcription engine settings of a program
func PutSpeechandtextanalyticsProgramTranscriptionengines(
	ctx context.Context,
	c *client.Client,
	programId string,
	body *TranscriptionEnginesRequest,
) (*ProgramTranscriptionEngines, error) {
	path := "/api/v2/speechandtextanalytics/programs/{programId}/transcriptionengines"
	path = strings.ReplaceAll(path, "{"+"programId"+"}", url.PathEscape(fmt.Sprint(programId)))

	query := url.Values{}
	var out *ProgramTranscriptionEngines
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutSpeechandtextanalyticsSettings calls the PUT /api/v2/speechandtextanalytics/settings endpoint.
// Update Speech And Text Analytics Settings
func PutSpeechandtextanalyticsSettings(
	ctx context.Context,
	c *client.Client,
	body *SpeechTextAnalyticsSettingsRequest,
) (*SpeechTextAnalyticsSettingsResponse, error) {
	path := "/api/v2/speechandtextanalytics/settings"

	query := url.Values{}
	var out *SpeechTextAnalyticsSettingsResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutSpeechandtextanalyticsTopic calls the PUT /api/v2/speechandtextanalytics/topics/{topicId} endpoint.
// Update existing Speech & Text Analytics topic
func PutSpeechandtextanalyticsTopic(
	ctx context.Context,
	c *client.Client,
	topicId string,
	body *TopicRequest,
) (*Topic, error) {
	path := "/api/v2/speechandtextanalytics/topics/{topicId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))

	query := url.Values{}
	var out *Topic
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
