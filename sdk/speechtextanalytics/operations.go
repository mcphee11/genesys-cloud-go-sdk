package speechtextanalytics

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteSpeechandtextanalyticsCategory: Delete a Speech & Text Analytics category by ID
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

// DeleteSpeechandtextanalyticsDictionaryfeedbackDictionaryFeedbackId: Delete a Speech & Text Analytics DictionaryFeedback by Id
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

// DeleteSpeechandtextanalyticsProgram: Delete a Speech & Text Analytics program by id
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

// DeleteSpeechandtextanalyticsReprocessingJob: Delete a Speech & Text Analytics Reprocessing job by Id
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

// DeleteSpeechandtextanalyticsSentimentfeedback: Delete All Speech & Text Analytics SentimentFeedback
func DeleteSpeechandtextanalyticsSentimentfeedback(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/speechandtextanalytics/sentimentfeedback"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteSpeechandtextanalyticsSentimentfeedbackSentimentFeedbackId: Delete a Speech & Text Analytics SentimentFeedback by Id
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

// DeleteSpeechandtextanalyticsTopic: Delete a Speech & Text Analytics topic by id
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

// GetSpeechandtextanalyticsCategories: Get the list of Speech and Text Analytics categories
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

// GetSpeechandtextanalyticsCategory: Get a Speech & Text Analytics Category by ID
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

// GetSpeechandtextanalyticsConversation: Get Speech and Text Analytics for a specific conversation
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

// GetSpeechandtextanalyticsConversationCategories: Get the list of detected Speech and Text Analytics categories of conversation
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

// GetSpeechandtextanalyticsConversationCommunicationTranscriptoutline: Get the transcript outline for a specific conversation and communication.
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

// GetSpeechandtextanalyticsConversationCommunicationTranscripturl: Get the pre-signed S3 URL for the transcript of a specific communication of a conversation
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

// GetSpeechandtextanalyticsConversationCommunicationTranscripturls: Get the list of pre-signed S3 URL for the transcripts of a specific communication of a conversation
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

// GetSpeechandtextanalyticsConversationSentiments: Get sentiment data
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

// GetSpeechandtextanalyticsConversationSummaries: Get conversation summaries by conversation id.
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

// GetSpeechandtextanalyticsDictionaryfeedback: Get the list of Speech & Text Analytics dictionary feedbacks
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

// GetSpeechandtextanalyticsDictionaryfeedbackDictionaryFeedbackId: Get a Speech & Text Analytics dictionary feedback by id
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

// GetSpeechandtextanalyticsProgram: Get a Speech & Text Analytics program by id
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

// GetSpeechandtextanalyticsProgramMappings: Get Speech & Text Analytics program mappings to queues and flows by id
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

// GetSpeechandtextanalyticsProgramSettingsInsights: Get AI Insights settings of a program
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

// GetSpeechandtextanalyticsProgramSettingsProcessing: Get program processing settings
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

// GetSpeechandtextanalyticsProgramTranscriptionengines: Get transcription engine settings of a program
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

// GetSpeechandtextanalyticsPrograms: Get the list of Speech & Text Analytics programs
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

// GetSpeechandtextanalyticsProgramsGeneralJob: Get a Speech & Text Analytics general program job by id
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

// GetSpeechandtextanalyticsProgramsMappings: Get the list of Speech & Text Analytics programs mappings to queues and flows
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

// GetSpeechandtextanalyticsProgramsPublishjob: Get a Speech & Text Analytics publish programs job by id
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

// GetSpeechandtextanalyticsProgramsSettingsInsights: Get the list of program AI Insights settings for the organization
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

type GetSpeechandtextanalyticsProgramsSettingsProcessingOptions struct {
	PageSize   *int
	PageNumber *int
	ProgramIds []string
}

// GetSpeechandtextanalyticsProgramsSettingsProcessing: Get the list of program processing settings for the organization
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

// GetSpeechandtextanalyticsProgramsTopiclinksJob: Get a Speech & Text Analytics program-topic links job by id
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

// GetSpeechandtextanalyticsProgramsTranscriptionenginesDialects: Get supported dialects for each transcription engine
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

// GetSpeechandtextanalyticsProgramsUnpublished: Get the list of Speech & Text Analytics unpublished programs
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

// GetSpeechandtextanalyticsReprocessingJob: Get a Speech & Text Analytics reprocess job by id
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

// GetSpeechandtextanalyticsReprocessingJobInteractions: Get a Speech & Text Analytics Reprocessing interactions statuses by job id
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

// GetSpeechandtextanalyticsReprocessingJobs: Get the list of Speech & Text Analytics reprocess jobs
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

// GetSpeechandtextanalyticsSentimentDialects: Get the list of Speech & Text Analytics sentiment supported dialects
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

// GetSpeechandtextanalyticsSentimentfeedback: Get the list of Speech & Text Analytics SentimentFeedback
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

// GetSpeechandtextanalyticsSettings: Get Speech And Text Analytics Settings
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

// GetSpeechandtextanalyticsTopic: Get a Speech & Text Analytics topic by id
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

// GetSpeechandtextanalyticsTopics: Get the list of Speech & Text Analytics topics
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

// GetSpeechandtextanalyticsTopicsDialects: Get list of supported Speech & Text Analytics topics dialects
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

// GetSpeechandtextanalyticsTopicsGeneral: Get the Speech & Text Analytics general topics for a given dialect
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

// GetSpeechandtextanalyticsTopicsGeneralStatus: Get the list of general topics from the org and the system with their current status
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

// GetSpeechandtextanalyticsTopicsGeneratedphrasesJob: Get a Speech & Text Analytics GenAI phrases job by id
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

// GetSpeechandtextanalyticsTopicsPublishjob: Get a Speech & Text Analytics publish topics job by id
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

// GetSpeechandtextanalyticsTopicsTestphraseJob: Get a Speech & Text Analytics test topics phrase job by id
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

// GetSpeechandtextanalyticsTranslationsLanguageConversation: Translate a single interaction recording (or an email conversation)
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

// GetSpeechandtextanalyticsTranslationsLanguages: Get supported translation languages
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

// PatchSpeechandtextanalyticsProgramSettingsProcessing: Update program processing settings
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

// PatchSpeechandtextanalyticsSettings: Patch Speech And Text Analytics Settings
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

// PostSpeechandtextanalyticsCategories: Create new Speech & Text Analytics category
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

// PostSpeechandtextanalyticsDictionaryfeedback: Create a Speech & Text Analytics DictionaryFeedback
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

// PostSpeechandtextanalyticsPrograms: Create new Speech & Text Analytics program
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

// PostSpeechandtextanalyticsProgramsGeneralJobs: Create new Speech & Text Analytics general program job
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

// PostSpeechandtextanalyticsProgramsPublishjobs: Create new Speech & Text Analytics publish programs job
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

// PostSpeechandtextanalyticsReprocessingJobs: Create a Speech & Text Analytics reprocess job.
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

// PostSpeechandtextanalyticsSentimentfeedback: Create a Speech & Text Analytics SentimentFeedback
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

// PostSpeechandtextanalyticsTopics: Create new Speech & Text Analytics topic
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

// PostSpeechandtextanalyticsTopicsGeneratedphrasesJobs: Create new Speech & Text Analytics GenAI topic phrases generation job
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

// PostSpeechandtextanalyticsTopicsPublishjobs: Create new Speech & Text Analytics publish topics job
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

// PostSpeechandtextanalyticsTopicsTestphraseJobs: Create new Speech & Text Analytics test topic phrase job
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

// PutSpeechandtextanalyticsCategory: Update a Speech & Text Analytics category by ID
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

// PutSpeechandtextanalyticsDictionaryfeedbackDictionaryFeedbackId: Update existing Speech & Text Analytics dictionary feedback by id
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

// PutSpeechandtextanalyticsProgram: Update existing Speech & Text Analytics program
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

// PutSpeechandtextanalyticsProgramMappings: Set Speech & Text Analytics program mappings to queues and flows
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

// PutSpeechandtextanalyticsProgramSettingsInsights: Update AI Insights settings of a program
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

// PutSpeechandtextanalyticsProgramTranscriptionengines: Update transcription engine settings of a program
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

// PutSpeechandtextanalyticsSettings: Update Speech And Text Analytics Settings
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

// PutSpeechandtextanalyticsTopic: Update existing Speech & Text Analytics topic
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
