package languageunderstanding

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteLanguageunderstandingDomain calls the DELETE /api/v2/languageunderstanding/domains/{domainId} endpoint.
// Delete an NLU Domain.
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

// DeleteLanguageunderstandingDomainFeedbackFeedbackId calls the DELETE /api/v2/languageunderstanding/domains/{domainId}/feedback/{feedbackId} endpoint.
// Delete the feedback on the NLU Domain Version.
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

// DeleteLanguageunderstandingDomainVersion calls the DELETE /api/v2/languageunderstanding/domains/{domainId}/versions/{domainVersionId} endpoint.
// Delete an NLU Domain Version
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

// DeleteLanguageunderstandingMiner calls the DELETE /api/v2/languageunderstanding/miners/{minerId} endpoint.
// Delete a miner.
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

// DeleteLanguageunderstandingMinerDraft calls the DELETE /api/v2/languageunderstanding/miners/{minerId}/drafts/{draftId} endpoint.
// Delete a draft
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

// GetLanguageunderstandingDomain calls the GET /api/v2/languageunderstanding/domains/{domainId} endpoint.
// Find an NLU Domain.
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

type GetLanguageunderstandingDomainFeedbackOptions struct {
	IntentName                *string
	Assessment                *string
	DateStart                 *string
	DateEnd                   *string
	IncludeDeleted            *bool
	Language                  *string
	PageNumber                *int
	PageSize                  *int
	EnableCursorPagination    *bool
	IncludeTrainingUtterances *bool
	After                     *string
	Fields                    []string
}

// GetLanguageunderstandingDomainFeedback calls the GET /api/v2/languageunderstanding/domains/{domainId}/feedback endpoint.
// Get all feedback in the given NLU Domain Version.
func GetLanguageunderstandingDomainFeedback(
	ctx context.Context,
	c *client.Client,
	domainId string,
	opts *GetLanguageunderstandingDomainFeedbackOptions,
) (*NluFeedbackListing, error) {
	path := "/api/v2/languageunderstanding/domains/{domainId}/feedback"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	if opts != nil {
		if opts.IntentName != nil {
			query.Set("intentName", *opts.IntentName)
		}
		if opts.Assessment != nil {
			query.Set("assessment", *opts.Assessment)
		}
		if opts.DateStart != nil {
			query.Set("dateStart", *opts.DateStart)
		}
		if opts.DateEnd != nil {
			query.Set("dateEnd", *opts.DateEnd)
		}
		if opts.IncludeDeleted != nil {
			query.Set("includeDeleted", fmt.Sprint(*opts.IncludeDeleted))
		}
		if opts.Language != nil {
			query.Set("language", *opts.Language)
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.EnableCursorPagination != nil {
			query.Set("enableCursorPagination", fmt.Sprint(*opts.EnableCursorPagination))
		}
		if opts.IncludeTrainingUtterances != nil {
			query.Set("includeTrainingUtterances", fmt.Sprint(*opts.IncludeTrainingUtterances))
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		for _, v := range opts.Fields {
			if v != "" {
				query.Add("fields", v)
			}
		}
	}
	var out *NluFeedbackListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingDomainFeedbackAllPages fetches all pages from GetLanguageunderstandingDomainFeedback and concatenates Entities into a single *NluFeedbackListing.
func GetLanguageunderstandingDomainFeedbackAllPages(
	ctx context.Context,
	c *client.Client,
	domainId string,
	opts *GetLanguageunderstandingDomainFeedbackOptions,
) (*NluFeedbackListing, error) {
	var reqOpts GetLanguageunderstandingDomainFeedbackOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetLanguageunderstandingDomainFeedback(
		ctx,
		c,
		domainId,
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

		nextPage, err := GetLanguageunderstandingDomainFeedback(
			ctx,
			c,
			domainId,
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

type GetLanguageunderstandingDomainFeedbackFeedbackIdOptions struct {
	Fields []string
}

// GetLanguageunderstandingDomainFeedbackFeedbackId calls the GET /api/v2/languageunderstanding/domains/{domainId}/feedback/{feedbackId} endpoint.
// Find a Feedback
func GetLanguageunderstandingDomainFeedbackFeedbackId(
	ctx context.Context,
	c *client.Client,
	domainId string,
	feedbackId string,
	opts *GetLanguageunderstandingDomainFeedbackFeedbackIdOptions,
) (*NluFeedbackResponse, error) {
	path := "/api/v2/languageunderstanding/domains/{domainId}/feedback/{feedbackId}"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))
	path = strings.ReplaceAll(path, "{"+"feedbackId"+"}", url.PathEscape(fmt.Sprint(feedbackId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Fields {
			if v != "" {
				query.Add("fields", v)
			}
		}
	}
	var out *NluFeedbackResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetLanguageunderstandingDomainVersionOptions struct {
	IncludeUtterances *bool
}

// GetLanguageunderstandingDomainVersion calls the GET /api/v2/languageunderstanding/domains/{domainId}/versions/{domainVersionId} endpoint.
// Find an NLU Domain Version.
func GetLanguageunderstandingDomainVersion(
	ctx context.Context,
	c *client.Client,
	domainId string,
	domainVersionId string,
	opts *GetLanguageunderstandingDomainVersionOptions,
) (*NluDomainVersion, error) {
	path := "/api/v2/languageunderstanding/domains/{domainId}/versions/{domainVersionId}"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))
	path = strings.ReplaceAll(path, "{"+"domainVersionId"+"}", url.PathEscape(fmt.Sprint(domainVersionId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeUtterances != nil {
			query.Set("includeUtterances", fmt.Sprint(*opts.IncludeUtterances))
		}
	}
	var out *NluDomainVersion
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingDomainVersionReport calls the GET /api/v2/languageunderstanding/domains/{domainId}/versions/{domainVersionId}/report endpoint.
// Retrieved quality report for the specified NLU Domain Version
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

type GetLanguageunderstandingDomainVersionsOptions struct {
	IncludeUtterances *bool
	PageNumber        *int
	PageSize          *int
}

// GetLanguageunderstandingDomainVersions calls the GET /api/v2/languageunderstanding/domains/{domainId}/versions endpoint.
// Get all NLU Domain Versions for a given Domain.
func GetLanguageunderstandingDomainVersions(
	ctx context.Context,
	c *client.Client,
	domainId string,
	opts *GetLanguageunderstandingDomainVersionsOptions,
) (*NluDomainVersionListing, error) {
	path := "/api/v2/languageunderstanding/domains/{domainId}/versions"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeUtterances != nil {
			query.Set("includeUtterances", fmt.Sprint(*opts.IncludeUtterances))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *NluDomainVersionListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingDomainVersionsAllPages fetches all pages from GetLanguageunderstandingDomainVersions and concatenates Entities into a single *NluDomainVersionListing.
func GetLanguageunderstandingDomainVersionsAllPages(
	ctx context.Context,
	c *client.Client,
	domainId string,
	opts *GetLanguageunderstandingDomainVersionsOptions,
) (*NluDomainVersionListing, error) {
	var reqOpts GetLanguageunderstandingDomainVersionsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetLanguageunderstandingDomainVersions(
		ctx,
		c,
		domainId,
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

		nextPage, err := GetLanguageunderstandingDomainVersions(
			ctx,
			c,
			domainId,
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

type GetLanguageunderstandingDomainsOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetLanguageunderstandingDomains calls the GET /api/v2/languageunderstanding/domains endpoint.
// Get all NLU Domains.
func GetLanguageunderstandingDomains(
	ctx context.Context,
	c *client.Client,
	opts *GetLanguageunderstandingDomainsOptions,
) (*NluDomainListing, error) {
	path := "/api/v2/languageunderstanding/domains"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *NluDomainListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingDomainsAllPages fetches all pages from GetLanguageunderstandingDomains and concatenates Entities into a single *NluDomainListing.
func GetLanguageunderstandingDomainsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetLanguageunderstandingDomainsOptions,
) (*NluDomainListing, error) {
	var reqOpts GetLanguageunderstandingDomainsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetLanguageunderstandingDomains(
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

		nextPage, err := GetLanguageunderstandingDomains(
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

type GetLanguageunderstandingIgnorephraseOptions struct {
	PageSize   *int
	PageNumber *int
	Text       *string
	SortOrder  *string
	SortBy     *string
}

// GetLanguageunderstandingIgnorephrase calls the GET /api/v2/languageunderstanding/ignorephrases/{languageCode} endpoint.
// Get list of all ignored phrases of the specified language code
func GetLanguageunderstandingIgnorephrase(
	ctx context.Context,
	c *client.Client,
	languageCode string,
	opts *GetLanguageunderstandingIgnorephraseOptions,
) (*IgnoredMinedPhraseListing, error) {
	path := "/api/v2/languageunderstanding/ignorephrases/{languageCode}"
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Text != nil {
			query.Set("text", *opts.Text)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
	}
	var out *IgnoredMinedPhraseListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingIgnorephraseAllPages fetches all pages from GetLanguageunderstandingIgnorephrase and concatenates Entities into a single *IgnoredMinedPhraseListing.
func GetLanguageunderstandingIgnorephraseAllPages(
	ctx context.Context,
	c *client.Client,
	languageCode string,
	opts *GetLanguageunderstandingIgnorephraseOptions,
) (*IgnoredMinedPhraseListing, error) {
	var reqOpts GetLanguageunderstandingIgnorephraseOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetLanguageunderstandingIgnorephrase(
		ctx,
		c,
		languageCode,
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

		nextPage, err := GetLanguageunderstandingIgnorephrase(
			ctx,
			c,
			languageCode,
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

type GetLanguageunderstandingIgnoretopicOptions struct {
	PageSize   *int
	PageNumber *int
	Text       *string
	SortOrder  *string
	SortBy     *string
}

// GetLanguageunderstandingIgnoretopic calls the GET /api/v2/languageunderstanding/ignoretopics/{languageCode} endpoint.
// Get list of all ignored topics of the specified language code
func GetLanguageunderstandingIgnoretopic(
	ctx context.Context,
	c *client.Client,
	languageCode string,
	opts *GetLanguageunderstandingIgnoretopicOptions,
) (*IgnoredMinedTopicListing, error) {
	path := "/api/v2/languageunderstanding/ignoretopics/{languageCode}"
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Text != nil {
			query.Set("text", *opts.Text)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
	}
	var out *IgnoredMinedTopicListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingIgnoretopicAllPages fetches all pages from GetLanguageunderstandingIgnoretopic and concatenates Entities into a single *IgnoredMinedTopicListing.
func GetLanguageunderstandingIgnoretopicAllPages(
	ctx context.Context,
	c *client.Client,
	languageCode string,
	opts *GetLanguageunderstandingIgnoretopicOptions,
) (*IgnoredMinedTopicListing, error) {
	var reqOpts GetLanguageunderstandingIgnoretopicOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetLanguageunderstandingIgnoretopic(
		ctx,
		c,
		languageCode,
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

		nextPage, err := GetLanguageunderstandingIgnoretopic(
			ctx,
			c,
			languageCode,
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

// GetLanguageunderstandingMiner calls the GET /api/v2/languageunderstanding/miners/{minerId} endpoint.
// Get information about a miner.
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

type GetLanguageunderstandingMinerDraftOptions struct {
	DraftIntentId *string
	DraftTopicId  *string
}

// GetLanguageunderstandingMinerDraft calls the GET /api/v2/languageunderstanding/miners/{minerId}/drafts/{draftId} endpoint.
// Get information about a draft.
func GetLanguageunderstandingMinerDraft(
	ctx context.Context,
	c *client.Client,
	minerId string,
	draftId string,
	opts *GetLanguageunderstandingMinerDraftOptions,
) (*Draft, error) {
	path := "/api/v2/languageunderstanding/miners/{minerId}/drafts/{draftId}"
	path = strings.ReplaceAll(path, "{"+"minerId"+"}", url.PathEscape(fmt.Sprint(minerId)))
	path = strings.ReplaceAll(path, "{"+"draftId"+"}", url.PathEscape(fmt.Sprint(draftId)))

	query := url.Values{}
	if opts != nil {
		if opts.DraftIntentId != nil {
			query.Set("draftIntentId", *opts.DraftIntentId)
		}
		if opts.DraftTopicId != nil {
			query.Set("draftTopicId", *opts.DraftTopicId)
		}
	}
	var out *Draft
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingMinerDrafts calls the GET /api/v2/languageunderstanding/miners/{minerId}/drafts endpoint.
// Retrieve the list of drafts created.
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

type GetLanguageunderstandingMinerIntentOptions struct {
	Expand *string
}

// GetLanguageunderstandingMinerIntent calls the GET /api/v2/languageunderstanding/miners/{minerId}/intents/{intentId} endpoint.
// Get information about a mined intent
func GetLanguageunderstandingMinerIntent(
	ctx context.Context,
	c *client.Client,
	minerId string,
	intentId string,
	opts *GetLanguageunderstandingMinerIntentOptions,
) (*MinerIntent, error) {
	path := "/api/v2/languageunderstanding/miners/{minerId}/intents/{intentId}"
	path = strings.ReplaceAll(path, "{"+"minerId"+"}", url.PathEscape(fmt.Sprint(minerId)))
	path = strings.ReplaceAll(path, "{"+"intentId"+"}", url.PathEscape(fmt.Sprint(intentId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *MinerIntent
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetLanguageunderstandingMinerIntentsOptions struct {
	Expand *string
}

// GetLanguageunderstandingMinerIntents calls the GET /api/v2/languageunderstanding/miners/{minerId}/intents endpoint.
// Retrieve a list of mined intents.
func GetLanguageunderstandingMinerIntents(
	ctx context.Context,
	c *client.Client,
	minerId string,
	opts *GetLanguageunderstandingMinerIntentsOptions,
) (*MinedIntentsListing, error) {
	path := "/api/v2/languageunderstanding/miners/{minerId}/intents"
	path = strings.ReplaceAll(path, "{"+"minerId"+"}", url.PathEscape(fmt.Sprint(minerId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *MinedIntentsListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetLanguageunderstandingMinerTopicOptions struct {
	Expand *string
}

// GetLanguageunderstandingMinerTopic calls the GET /api/v2/languageunderstanding/miners/{minerId}/topics/{topicId} endpoint.
// Retrieves details of a particular topic.
func GetLanguageunderstandingMinerTopic(
	ctx context.Context,
	c *client.Client,
	minerId string,
	topicId string,
	opts *GetLanguageunderstandingMinerTopicOptions,
) (*MinerTopic, error) {
	path := "/api/v2/languageunderstanding/miners/{minerId}/topics/{topicId}"
	path = strings.ReplaceAll(path, "{"+"minerId"+"}", url.PathEscape(fmt.Sprint(minerId)))
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *MinerTopic
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingMinerTopicPhrase calls the GET /api/v2/languageunderstanding/miners/{minerId}/topics/{topicId}/phrases/{phraseId} endpoint.
// Retrieves utterances related to a phrase in a topic.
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

// GetLanguageunderstandingMinerTopics calls the GET /api/v2/languageunderstanding/miners/{minerId}/topics endpoint.
// Retrieve a list of mined topics.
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

type GetLanguageunderstandingMinersOptions struct {
	MinerType *string
}

// GetLanguageunderstandingMiners calls the GET /api/v2/languageunderstanding/miners endpoint.
// Retrieve the list of miners created.
func GetLanguageunderstandingMiners(
	ctx context.Context,
	c *client.Client,
	opts *GetLanguageunderstandingMinersOptions,
) (*MinerListing, error) {
	path := "/api/v2/languageunderstanding/miners"

	query := url.Values{}
	if opts != nil {
		if opts.MinerType != nil {
			query.Set("minerType", *opts.MinerType)
		}
	}
	var out *MinerListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetLanguageunderstandingSettings calls the GET /api/v2/languageunderstanding/settings endpoint.
// Get Organization Configuration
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

// PatchLanguageunderstandingDomain calls the PATCH /api/v2/languageunderstanding/domains/{domainId} endpoint.
// Update an NLU Domain.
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

// PatchLanguageunderstandingMinerDraft calls the PATCH /api/v2/languageunderstanding/miners/{minerId}/drafts/{draftId} endpoint.
// Save information for the draft. Either topic draft or intent draft should be sent.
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

// PostLanguageunderstandingDomainFeedback calls the POST /api/v2/languageunderstanding/domains/{domainId}/feedback endpoint.
// Create feedback for the NLU Domain Version.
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

// PostLanguageunderstandingDomainVersionDetect calls the POST /api/v2/languageunderstanding/domains/{domainId}/versions/{domainVersionId}/detect endpoint.
// Detect intent, entities, etc. in the submitted text using the specified NLU domain version.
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

// PostLanguageunderstandingDomainVersionPublish calls the POST /api/v2/languageunderstanding/domains/{domainId}/versions/{domainVersionId}/publish endpoint.
// Publish the draft NLU Domain Version.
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

// PostLanguageunderstandingDomainVersionTrain calls the POST /api/v2/languageunderstanding/domains/{domainId}/versions/{domainVersionId}/train endpoint.
// Train the draft NLU Domain Version.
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

type PostLanguageunderstandingDomainVersionsOptions struct {
	IncludeUtterances *bool
}

// PostLanguageunderstandingDomainVersions calls the POST /api/v2/languageunderstanding/domains/{domainId}/versions endpoint.
// Create an NLU Domain Version.
func PostLanguageunderstandingDomainVersions(
	ctx context.Context,
	c *client.Client,
	domainId string,
	body *NluDomainVersion,
	opts *PostLanguageunderstandingDomainVersionsOptions,
) (*NluDomainVersion, error) {
	path := "/api/v2/languageunderstanding/domains/{domainId}/versions"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeUtterances != nil {
			query.Set("includeUtterances", fmt.Sprint(*opts.IncludeUtterances))
		}
	}
	var out *NluDomainVersion
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostLanguageunderstandingDomains calls the POST /api/v2/languageunderstanding/domains endpoint.
// Create an NLU Domain.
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

// PostLanguageunderstandingIgnorephrase calls the POST /api/v2/languageunderstanding/ignorephrases/{languageCode} endpoint.
// Add phrases to the ignored phrases list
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

// PostLanguageunderstandingIgnorephraseRemove calls the POST /api/v2/languageunderstanding/ignorephrases/{languageCode}/remove endpoint.
// Delete ignored phrases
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

// PostLanguageunderstandingIgnoretopic calls the POST /api/v2/languageunderstanding/ignoretopics/{languageCode} endpoint.
// Add topics to the ignored topics list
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

// PostLanguageunderstandingIgnoretopicRemove calls the POST /api/v2/languageunderstanding/ignoretopics/{languageCode}/remove endpoint.
// Delete ignored topics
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

// PostLanguageunderstandingMinerDrafts calls the POST /api/v2/languageunderstanding/miners/{minerId}/drafts endpoint.
// Create a new draft resource.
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

// PostLanguageunderstandingMinerExecute calls the POST /api/v2/languageunderstanding/miners/{minerId}/execute endpoint.
// Start the mining process. Specify date range pair with mediaType, queueIds, participantType for mining data from Genesys Cloud. Specify only uploadKey for mining through an external file.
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

// PostLanguageunderstandingMiners calls the POST /api/v2/languageunderstanding/miners endpoint.
// Create a unique miner.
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

// PutLanguageunderstandingDomainVersion calls the PUT /api/v2/languageunderstanding/domains/{domainId}/versions/{domainVersionId} endpoint.
// Update an NLU Domain Version.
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
