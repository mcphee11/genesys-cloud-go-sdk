package languageunderstanding

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteLanguageunderstandingDomain: Delete an NLU Domain.
func DeleteLanguageunderstandingDomain(
	ctx context.Context,
	c *client.Client,
	domainId string,
) error {
	path := "/api/v2/languageunderstanding/domains/{domainId}"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteLanguageunderstandingDomainFeedbackFeedbackId: Delete the feedback on the NLU Domain Version.
func DeleteLanguageunderstandingDomainFeedbackFeedbackId(
	ctx context.Context,
	c *client.Client,
	domainId string,
	feedbackId string,
) error {
	path := "/api/v2/languageunderstanding/domains/{domainId}/feedback/{feedbackId}"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))
	path = strings.ReplaceAll(path, "{"+"feedbackId"+"}", url.PathEscape(fmt.Sprint(feedbackId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteLanguageunderstandingDomainVersion: Delete an NLU Domain Version
func DeleteLanguageunderstandingDomainVersion(
	ctx context.Context,
	c *client.Client,
	domainId string,
	domainVersionId string,
) error {
	path := "/api/v2/languageunderstanding/domains/{domainId}/versions/{domainVersionId}"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))
	path = strings.ReplaceAll(path, "{"+"domainVersionId"+"}", url.PathEscape(fmt.Sprint(domainVersionId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteLanguageunderstandingMiner: Delete a miner.
func DeleteLanguageunderstandingMiner(
	ctx context.Context,
	c *client.Client,
	minerId string,
) error {
	path := "/api/v2/languageunderstanding/miners/{minerId}"
	path = strings.ReplaceAll(path, "{"+"minerId"+"}", url.PathEscape(fmt.Sprint(minerId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteLanguageunderstandingMinerDraft: Delete a draft
func DeleteLanguageunderstandingMinerDraft(
	ctx context.Context,
	c *client.Client,
	minerId string,
	draftId string,
) error {
	path := "/api/v2/languageunderstanding/miners/{minerId}/drafts/{draftId}"
	path = strings.ReplaceAll(path, "{"+"minerId"+"}", url.PathEscape(fmt.Sprint(minerId)))
	path = strings.ReplaceAll(path, "{"+"draftId"+"}", url.PathEscape(fmt.Sprint(draftId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetLanguageunderstandingDomain: Find an NLU Domain.
func GetLanguageunderstandingDomain(
	ctx context.Context,
	c *client.Client,
	domainId string,
) (*NluDomain, error) {
	path := "/api/v2/languageunderstanding/domains/{domainId}"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	var out *NluDomain
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingDomainFeedback: Get all feedback in the given NLU Domain Version.
func GetLanguageunderstandingDomainFeedback(
	ctx context.Context,
	c *client.Client,
	domainId string,
	intentName string,
	assessment string,
	dateStart string,
	dateEnd string,
	includeDeleted bool,
	language string,
	pageNumber int,
	pageSize int,
	enableCursorPagination bool,
	includeTrainingUtterances bool,
	after string,
	fields []string,
) (*NluFeedbackListing, error) {
	path := "/api/v2/languageunderstanding/domains/{domainId}/feedback"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	if intentName != "" {
		query.Set("intentName", intentName)
	}
	if assessment != "" {
		query.Set("assessment", assessment)
	}
	if dateStart != "" {
		query.Set("dateStart", dateStart)
	}
	if dateEnd != "" {
		query.Set("dateEnd", dateEnd)
	}
	query.Set("includeDeleted", fmt.Sprint(includeDeleted))
	if language != "" {
		query.Set("language", language)
	}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("enableCursorPagination", fmt.Sprint(enableCursorPagination))
	query.Set("includeTrainingUtterances", fmt.Sprint(includeTrainingUtterances))
	if after != "" {
		query.Set("after", after)
	}
	for _, v := range fields {
		if v != "" {
			query.Add("fields", v)
		}
	}
	var out *NluFeedbackListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingDomainFeedbackFeedbackId: Find a Feedback
func GetLanguageunderstandingDomainFeedbackFeedbackId(
	ctx context.Context,
	c *client.Client,
	domainId string,
	feedbackId string,
	fields []string,
) (*NluFeedbackResponse, error) {
	path := "/api/v2/languageunderstanding/domains/{domainId}/feedback/{feedbackId}"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))
	path = strings.ReplaceAll(path, "{"+"feedbackId"+"}", url.PathEscape(fmt.Sprint(feedbackId)))

	query := url.Values{}
	for _, v := range fields {
		if v != "" {
			query.Add("fields", v)
		}
	}
	var out *NluFeedbackResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingDomainVersion: Find an NLU Domain Version.
func GetLanguageunderstandingDomainVersion(
	ctx context.Context,
	c *client.Client,
	domainId string,
	domainVersionId string,
	includeUtterances bool,
) (*NluDomainVersion, error) {
	path := "/api/v2/languageunderstanding/domains/{domainId}/versions/{domainVersionId}"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))
	path = strings.ReplaceAll(path, "{"+"domainVersionId"+"}", url.PathEscape(fmt.Sprint(domainVersionId)))

	query := url.Values{}
	query.Set("includeUtterances", fmt.Sprint(includeUtterances))
	var out *NluDomainVersion
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingDomainVersionReport: Retrieved quality report for the specified NLU Domain Version
func GetLanguageunderstandingDomainVersionReport(
	ctx context.Context,
	c *client.Client,
	domainId string,
	domainVersionId string,
) (*NluDomainVersionQualityReport, error) {
	path := "/api/v2/languageunderstanding/domains/{domainId}/versions/{domainVersionId}/report"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))
	path = strings.ReplaceAll(path, "{"+"domainVersionId"+"}", url.PathEscape(fmt.Sprint(domainVersionId)))

	query := url.Values{}
	var out *NluDomainVersionQualityReport
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingDomainVersions: Get all NLU Domain Versions for a given Domain.
func GetLanguageunderstandingDomainVersions(
	ctx context.Context,
	c *client.Client,
	domainId string,
	includeUtterances bool,
	pageNumber int,
	pageSize int,
) (*NluDomainVersionListing, error) {
	path := "/api/v2/languageunderstanding/domains/{domainId}/versions"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	query.Set("includeUtterances", fmt.Sprint(includeUtterances))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *NluDomainVersionListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingDomains: Get all NLU Domains.
func GetLanguageunderstandingDomains(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
) (*NluDomainListing, error) {
	path := "/api/v2/languageunderstanding/domains"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *NluDomainListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingIgnorephrase: Get list of all ignored phrases of the specified language code
func GetLanguageunderstandingIgnorephrase(
	ctx context.Context,
	c *client.Client,
	languageCode string,
	pageSize int,
	pageNumber int,
	text string,
	sortOrder string,
	sortBy string,
) (*IgnoredMinedPhraseListing, error) {
	path := "/api/v2/languageunderstanding/ignorephrases/{languageCode}"
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if text != "" {
		query.Set("text", text)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	var out *IgnoredMinedPhraseListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingIgnoretopic: Get list of all ignored topics of the specified language code
func GetLanguageunderstandingIgnoretopic(
	ctx context.Context,
	c *client.Client,
	languageCode string,
	pageSize int,
	pageNumber int,
	text string,
	sortOrder string,
	sortBy string,
) (*IgnoredMinedTopicListing, error) {
	path := "/api/v2/languageunderstanding/ignoretopics/{languageCode}"
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if text != "" {
		query.Set("text", text)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	var out *IgnoredMinedTopicListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingMiner: Get information about a miner.
func GetLanguageunderstandingMiner(
	ctx context.Context,
	c *client.Client,
	minerId string,
) (*Miner, error) {
	path := "/api/v2/languageunderstanding/miners/{minerId}"
	path = strings.ReplaceAll(path, "{"+"minerId"+"}", url.PathEscape(fmt.Sprint(minerId)))

	query := url.Values{}
	var out *Miner
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingMinerDraft: Get information about a draft.
func GetLanguageunderstandingMinerDraft(
	ctx context.Context,
	c *client.Client,
	minerId string,
	draftId string,
	draftIntentId string,
	draftTopicId string,
) (*Draft, error) {
	path := "/api/v2/languageunderstanding/miners/{minerId}/drafts/{draftId}"
	path = strings.ReplaceAll(path, "{"+"minerId"+"}", url.PathEscape(fmt.Sprint(minerId)))
	path = strings.ReplaceAll(path, "{"+"draftId"+"}", url.PathEscape(fmt.Sprint(draftId)))

	query := url.Values{}
	if draftIntentId != "" {
		query.Set("draftIntentId", draftIntentId)
	}
	if draftTopicId != "" {
		query.Set("draftTopicId", draftTopicId)
	}
	var out *Draft
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingMinerDrafts: Retrieve the list of drafts created.
func GetLanguageunderstandingMinerDrafts(
	ctx context.Context,
	c *client.Client,
	minerId string,
) (*DraftListing, error) {
	path := "/api/v2/languageunderstanding/miners/{minerId}/drafts"
	path = strings.ReplaceAll(path, "{"+"minerId"+"}", url.PathEscape(fmt.Sprint(minerId)))

	query := url.Values{}
	var out *DraftListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingMinerIntent: Get information about a mined intent
func GetLanguageunderstandingMinerIntent(
	ctx context.Context,
	c *client.Client,
	minerId string,
	intentId string,
	expand string,
) (*MinerIntent, error) {
	path := "/api/v2/languageunderstanding/miners/{minerId}/intents/{intentId}"
	path = strings.ReplaceAll(path, "{"+"minerId"+"}", url.PathEscape(fmt.Sprint(minerId)))
	path = strings.ReplaceAll(path, "{"+"intentId"+"}", url.PathEscape(fmt.Sprint(intentId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *MinerIntent
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingMinerIntents: Retrieve a list of mined intents.
func GetLanguageunderstandingMinerIntents(
	ctx context.Context,
	c *client.Client,
	minerId string,
	expand string,
) (*MinedIntentsListing, error) {
	path := "/api/v2/languageunderstanding/miners/{minerId}/intents"
	path = strings.ReplaceAll(path, "{"+"minerId"+"}", url.PathEscape(fmt.Sprint(minerId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *MinedIntentsListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingMinerTopic: Retrieves details of a particular topic.
func GetLanguageunderstandingMinerTopic(
	ctx context.Context,
	c *client.Client,
	minerId string,
	topicId string,
	expand string,
) (*MinerTopic, error) {
	path := "/api/v2/languageunderstanding/miners/{minerId}/topics/{topicId}"
	path = strings.ReplaceAll(path, "{"+"minerId"+"}", url.PathEscape(fmt.Sprint(minerId)))
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *MinerTopic
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingMinerTopicPhrase: Retrieves utterances related to a phrase in a topic.
func GetLanguageunderstandingMinerTopicPhrase(
	ctx context.Context,
	c *client.Client,
	minerId string,
	topicId string,
	phraseId string,
) (*MinerTopicPhrase, error) {
	path := "/api/v2/languageunderstanding/miners/{minerId}/topics/{topicId}/phrases/{phraseId}"
	path = strings.ReplaceAll(path, "{"+"minerId"+"}", url.PathEscape(fmt.Sprint(minerId)))
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"phraseId"+"}", url.PathEscape(fmt.Sprint(phraseId)))

	query := url.Values{}
	var out *MinerTopicPhrase
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingMinerTopics: Retrieve a list of mined topics.
func GetLanguageunderstandingMinerTopics(
	ctx context.Context,
	c *client.Client,
	minerId string,
) (*MinerTopicsListing, error) {
	path := "/api/v2/languageunderstanding/miners/{minerId}/topics"
	path = strings.ReplaceAll(path, "{"+"minerId"+"}", url.PathEscape(fmt.Sprint(minerId)))

	query := url.Values{}
	var out *MinerTopicsListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingMiners: Retrieve the list of miners created.
func GetLanguageunderstandingMiners(
	ctx context.Context,
	c *client.Client,
	minerType string,
) (*MinerListing, error) {
	path := "/api/v2/languageunderstanding/miners"

	query := url.Values{}
	if minerType != "" {
		query.Set("minerType", minerType)
	}
	var out *MinerListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingSettings: Get Organization Configuration
func GetLanguageunderstandingSettings(
	ctx context.Context,
	c *client.Client,
) (*NluOrganization, error) {
	path := "/api/v2/languageunderstanding/settings"

	query := url.Values{}
	var out *NluOrganization
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchLanguageunderstandingDomain: Update an NLU Domain.
func PatchLanguageunderstandingDomain(
	ctx context.Context,
	c *client.Client,
	domainId string,
	body *NluDomain,
) (*NluDomain, error) {
	path := "/api/v2/languageunderstanding/domains/{domainId}"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	var out *NluDomain
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchLanguageunderstandingMinerDraft: Save information for the draft. Either topic draft or intent draft should be sent.
func PatchLanguageunderstandingMinerDraft(
	ctx context.Context,
	c *client.Client,
	minerId string,
	draftId string,
	body *DraftRequest,
) (*Draft, error) {
	path := "/api/v2/languageunderstanding/miners/{minerId}/drafts/{draftId}"
	path = strings.ReplaceAll(path, "{"+"minerId"+"}", url.PathEscape(fmt.Sprint(minerId)))
	path = strings.ReplaceAll(path, "{"+"draftId"+"}", url.PathEscape(fmt.Sprint(draftId)))

	query := url.Values{}
	var out *Draft
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLanguageunderstandingDomainFeedback: Create feedback for the NLU Domain Version.
func PostLanguageunderstandingDomainFeedback(
	ctx context.Context,
	c *client.Client,
	domainId string,
	body *NluFeedbackRequest,
) (*NluFeedbackResponse, error) {
	path := "/api/v2/languageunderstanding/domains/{domainId}/feedback"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	var out *NluFeedbackResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLanguageunderstandingDomainVersionDetect: Detect intent, entities, etc. in the submitted text using the specified NLU domain version.
func PostLanguageunderstandingDomainVersionDetect(
	ctx context.Context,
	c *client.Client,
	domainId string,
	domainVersionId string,
	body *NluDetectionRequest,
) (*NluDetectionResponse, error) {
	path := "/api/v2/languageunderstanding/domains/{domainId}/versions/{domainVersionId}/detect"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))
	path = strings.ReplaceAll(path, "{"+"domainVersionId"+"}", url.PathEscape(fmt.Sprint(domainVersionId)))

	query := url.Values{}
	var out *NluDetectionResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLanguageunderstandingDomainVersionPublish: Publish the draft NLU Domain Version.
func PostLanguageunderstandingDomainVersionPublish(
	ctx context.Context,
	c *client.Client,
	domainId string,
	domainVersionId string,
) (*NluDomainVersion, error) {
	path := "/api/v2/languageunderstanding/domains/{domainId}/versions/{domainVersionId}/publish"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))
	path = strings.ReplaceAll(path, "{"+"domainVersionId"+"}", url.PathEscape(fmt.Sprint(domainVersionId)))

	query := url.Values{}
	var out *NluDomainVersion
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLanguageunderstandingDomainVersionTrain: Train the draft NLU Domain Version.
func PostLanguageunderstandingDomainVersionTrain(
	ctx context.Context,
	c *client.Client,
	domainId string,
	domainVersionId string,
) (*NluDomainVersionTrainingResponse, error) {
	path := "/api/v2/languageunderstanding/domains/{domainId}/versions/{domainVersionId}/train"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))
	path = strings.ReplaceAll(path, "{"+"domainVersionId"+"}", url.PathEscape(fmt.Sprint(domainVersionId)))

	query := url.Values{}
	var out *NluDomainVersionTrainingResponse
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLanguageunderstandingDomainVersions: Create an NLU Domain Version.
func PostLanguageunderstandingDomainVersions(
	ctx context.Context,
	c *client.Client,
	domainId string,
	includeUtterances bool,
	body *NluDomainVersion,
) (*NluDomainVersion, error) {
	path := "/api/v2/languageunderstanding/domains/{domainId}/versions"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	query.Set("includeUtterances", fmt.Sprint(includeUtterances))
	var out *NluDomainVersion
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLanguageunderstandingDomains: Create an NLU Domain.
func PostLanguageunderstandingDomains(
	ctx context.Context,
	c *client.Client,
	body *NluDomain,
) (*NluDomain, error) {
	path := "/api/v2/languageunderstanding/domains"

	query := url.Values{}
	var out *NluDomain
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLanguageunderstandingIgnorephrase: Add phrases to the ignored phrases list
func PostLanguageunderstandingIgnorephrase(
	ctx context.Context,
	c *client.Client,
	languageCode string,
	body *IgnorePhrasesRequest,
) (*IgnorePhrasesResponse, error) {
	path := "/api/v2/languageunderstanding/ignorephrases/{languageCode}"
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	var out *IgnorePhrasesResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLanguageunderstandingIgnorephraseRemove: Delete ignored phrases
func PostLanguageunderstandingIgnorephraseRemove(
	ctx context.Context,
	c *client.Client,
	languageCode string,
	body *RemoveEntitiesRequest,
) error {
	path := "/api/v2/languageunderstanding/ignorephrases/{languageCode}/remove"
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostLanguageunderstandingIgnoretopic: Add topics to the ignored topics list
func PostLanguageunderstandingIgnoretopic(
	ctx context.Context,
	c *client.Client,
	languageCode string,
	body *IgnoreTopicsRequest,
) (*IgnoreTopicsResponse, error) {
	path := "/api/v2/languageunderstanding/ignoretopics/{languageCode}"
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	var out *IgnoreTopicsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLanguageunderstandingIgnoretopicRemove: Delete ignored topics
func PostLanguageunderstandingIgnoretopicRemove(
	ctx context.Context,
	c *client.Client,
	languageCode string,
	body *RemoveEntitiesRequest,
) error {
	path := "/api/v2/languageunderstanding/ignoretopics/{languageCode}/remove"
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostLanguageunderstandingMinerDrafts: Create a new draft resource.
func PostLanguageunderstandingMinerDrafts(
	ctx context.Context,
	c *client.Client,
	minerId string,
	body *Draft,
) (*Draft, error) {
	path := "/api/v2/languageunderstanding/miners/{minerId}/drafts"
	path = strings.ReplaceAll(path, "{"+"minerId"+"}", url.PathEscape(fmt.Sprint(minerId)))

	query := url.Values{}
	var out *Draft
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLanguageunderstandingMinerExecute: Start the mining process. Specify date range pair with mediaType, queueIds, participantType for mining data from Genesys Cloud. Specify only uploadKey for mining through an external file.
func PostLanguageunderstandingMinerExecute(
	ctx context.Context,
	c *client.Client,
	minerId string,
	body *MinerExecuteRequest,
) (*Miner, error) {
	path := "/api/v2/languageunderstanding/miners/{minerId}/execute"
	path = strings.ReplaceAll(path, "{"+"minerId"+"}", url.PathEscape(fmt.Sprint(minerId)))

	query := url.Values{}
	var out *Miner
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLanguageunderstandingMiners: Create a unique miner.
func PostLanguageunderstandingMiners(
	ctx context.Context,
	c *client.Client,
	body *Miner,
) (*Miner, error) {
	path := "/api/v2/languageunderstanding/miners"

	query := url.Values{}
	var out *Miner
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutLanguageunderstandingDomainVersion: Update an NLU Domain Version.
func PutLanguageunderstandingDomainVersion(
	ctx context.Context,
	c *client.Client,
	domainId string,
	domainVersionId string,
	body *NluDomainVersion,
) (*NluDomainVersion, error) {
	path := "/api/v2/languageunderstanding/domains/{domainId}/versions/{domainVersionId}"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))
	path = strings.ReplaceAll(path, "{"+"domainVersionId"+"}", url.PathEscape(fmt.Sprint(domainVersionId)))

	query := url.Values{}
	var out *NluDomainVersion
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
