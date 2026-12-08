package socialmedia

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteSocialmediaEscalationrule calls the DELETE /api/v2/socialmedia/escalationrules/{escalationRuleId} endpoint.
// Delete an escalation rule.
func DeleteSocialmediaEscalationrule(
	ctx context.Context,
	c *client.Client,
	escalationRuleId string,
) error {
	path := "/api/v2/socialmedia/escalationrules/{escalationRuleId}"
	path = strings.ReplaceAll(path, "{"+"escalationRuleId"+"}", url.PathEscape(fmt.Sprint(escalationRuleId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type DeleteSocialmediaTopicOptions struct {
	HardDelete *bool
}

// DeleteSocialmediaTopic calls the DELETE /api/v2/socialmedia/topics/{topicId} endpoint.
// Delete a social topic.
func DeleteSocialmediaTopic(
	ctx context.Context,
	c *client.Client,
	topicId string,
	opts *DeleteSocialmediaTopicOptions,
) error {
	path := "/api/v2/socialmedia/topics/{topicId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))

	query := url.Values{}
	if opts != nil {
		if opts.HardDelete != nil {
			query.Set("hardDelete", fmt.Sprint(*opts.HardDelete))
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type DeleteSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdOptions struct {
	HardDelete *bool
}

// DeleteSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId calls the DELETE /api/v2/socialmedia/topics/{topicId}/dataingestionrules/facebook/{facebookIngestionRuleId} endpoint.
// Delete a Facebook data ingestion rule.
func DeleteSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	facebookIngestionRuleId string,
	opts *DeleteSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdOptions,
) error {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/facebook/{facebookIngestionRuleId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"facebookIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(facebookIngestionRuleId)))

	query := url.Values{}
	if opts != nil {
		if opts.HardDelete != nil {
			query.Set("hardDelete", fmt.Sprint(*opts.HardDelete))
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type DeleteSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdOptions struct {
	HardDelete *bool
}

// DeleteSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId calls the DELETE /api/v2/socialmedia/topics/{topicId}/dataingestionrules/instagram/{instagramIngestionRuleId} endpoint.
// Delete a Instagram data ingestion rule.
func DeleteSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	instagramIngestionRuleId string,
	opts *DeleteSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdOptions,
) error {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/instagram/{instagramIngestionRuleId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"instagramIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(instagramIngestionRuleId)))

	query := url.Values{}
	if opts != nil {
		if opts.HardDelete != nil {
			query.Set("hardDelete", fmt.Sprint(*opts.HardDelete))
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type DeleteSocialmediaTopicDataingestionrulesOpenOpenIdOptions struct {
	HardDelete *bool
}

// DeleteSocialmediaTopicDataingestionrulesOpenOpenId calls the DELETE /api/v2/socialmedia/topics/{topicId}/dataingestionrules/open/{openId} endpoint.
// Delete a open data ingestion rule.
func DeleteSocialmediaTopicDataingestionrulesOpenOpenId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	openId string,
	opts *DeleteSocialmediaTopicDataingestionrulesOpenOpenIdOptions,
) error {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/open/{openId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"openId"+"}", url.PathEscape(fmt.Sprint(openId)))

	query := url.Values{}
	if opts != nil {
		if opts.HardDelete != nil {
			query.Set("hardDelete", fmt.Sprint(*opts.HardDelete))
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type DeleteSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdOptions struct {
	HardDelete *bool
}

// DeleteSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId calls the DELETE /api/v2/socialmedia/topics/{topicId}/dataingestionrules/twitter/{twitterIngestionRuleId} endpoint.
// Delete a X (formally Twitter) data ingestion rule.
func DeleteSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	twitterIngestionRuleId string,
	opts *DeleteSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdOptions,
) error {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/twitter/{twitterIngestionRuleId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"twitterIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(twitterIngestionRuleId)))

	query := url.Values{}
	if opts != nil {
		if opts.HardDelete != nil {
			query.Set("hardDelete", fmt.Sprint(*opts.HardDelete))
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetSocialmediaAnalyticsAggregatesJob calls the GET /api/v2/socialmedia/analytics/aggregates/jobs/{jobId} endpoint.
// Get status for async query for social media aggregates
func GetSocialmediaAnalyticsAggregatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/socialmedia/analytics/aggregates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSocialmediaAnalyticsAggregatesJobResultsOptions struct {
	Cursor *string
}

// GetSocialmediaAnalyticsAggregatesJobResults calls the GET /api/v2/socialmedia/analytics/aggregates/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async social media query
func GetSocialmediaAnalyticsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetSocialmediaAnalyticsAggregatesJobResultsOptions,
) (*SocialMediaAsyncAggregateQueryResponse, error) {
	path := "/api/v2/socialmedia/analytics/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *SocialMediaAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaAnalyticsMessagesJob calls the GET /api/v2/socialmedia/analytics/messages/jobs/{jobId} endpoint.
// Get status for async query for social media messages job
func GetSocialmediaAnalyticsMessagesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AsyncQueryStatus, error) {
	path := "/api/v2/socialmedia/analytics/messages/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncQueryStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSocialmediaAnalyticsMessagesJobResultsOptions struct {
	Cursor *string
}

// GetSocialmediaAnalyticsMessagesJobResults calls the GET /api/v2/socialmedia/analytics/messages/jobs/{jobId}/results endpoint.
// Fetch a page of results for an async social media messages query
func GetSocialmediaAnalyticsMessagesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetSocialmediaAnalyticsMessagesJobResultsOptions,
) (*SocialMediaAsyncDetailQueryResponse, error) {
	path := "/api/v2/socialmedia/analytics/messages/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *SocialMediaAsyncDetailQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSocialmediaEscalationruleOptions struct {
	Expand *string
}

// GetSocialmediaEscalationrule calls the GET /api/v2/socialmedia/escalationrules/{escalationRuleId} endpoint.
// Get a single escalation rule.
func GetSocialmediaEscalationrule(
	ctx context.Context,
	c *client.Client,
	escalationRuleId string,
	opts *GetSocialmediaEscalationruleOptions,
) (*EscalationRuleResponse, error) {
	path := "/api/v2/socialmedia/escalationrules/{escalationRuleId}"
	path = strings.ReplaceAll(path, "{"+"escalationRuleId"+"}", url.PathEscape(fmt.Sprint(escalationRuleId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *EscalationRuleResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSocialmediaEscalationrulesOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetSocialmediaEscalationrules calls the GET /api/v2/socialmedia/escalationrules endpoint.
// Retrieve all escalation rules for a division.
func GetSocialmediaEscalationrules(
	ctx context.Context,
	c *client.Client,
	divisionId string,
	opts *GetSocialmediaEscalationrulesOptions,
) (*SocialEscalationResponseEntityListing, error) {
	path := "/api/v2/socialmedia/escalationrules"

	query := url.Values{}
	if divisionId != "" {
		query.Set("divisionId", divisionId)
	}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *SocialEscalationResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaEscalationrulesAllPages fetches all pages from GetSocialmediaEscalationrules and concatenates Entities into a single *SocialEscalationResponseEntityListing.
func GetSocialmediaEscalationrulesAllPages(
	ctx context.Context,
	c *client.Client,
	divisionId string,
	opts *GetSocialmediaEscalationrulesOptions,
) (*SocialEscalationResponseEntityListing, error) {
	var reqOpts GetSocialmediaEscalationrulesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetSocialmediaEscalationrules(
		ctx,
		c,
		divisionId,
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

		nextPage, err := GetSocialmediaEscalationrules(
			ctx,
			c,
			divisionId,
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

type GetSocialmediaTopicOptions struct {
	IncludeDeleted *bool
}

// GetSocialmediaTopic calls the GET /api/v2/socialmedia/topics/{topicId} endpoint.
// Get a single social topic.
func GetSocialmediaTopic(
	ctx context.Context,
	c *client.Client,
	topicId string,
	opts *GetSocialmediaTopicOptions,
) (*SocialTopicWithDataIngestionRuleMetadataResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeDeleted != nil {
			query.Set("includeDeleted", fmt.Sprint(*opts.IncludeDeleted))
		}
	}
	var out *SocialTopicWithDataIngestionRuleMetadataResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSocialmediaTopicDataingestionrulesOptions struct {
	PageNumber     *int
	PageSize       *int
	IncludeDeleted *bool
}

// GetSocialmediaTopicDataingestionrules calls the GET /api/v2/socialmedia/topics/{topicId}/dataingestionrules endpoint.
// Retrieve all social topic data ingestion rules with pagination.
func GetSocialmediaTopicDataingestionrules(
	ctx context.Context,
	c *client.Client,
	topicId string,
	opts *GetSocialmediaTopicDataingestionrulesOptions,
) (*GenericDataIngestionRuleResponseEntityListing, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.IncludeDeleted != nil {
			query.Set("includeDeleted", fmt.Sprint(*opts.IncludeDeleted))
		}
	}
	var out *GenericDataIngestionRuleResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaTopicDataingestionrulesAllPages fetches all pages from GetSocialmediaTopicDataingestionrules and concatenates Entities into a single *GenericDataIngestionRuleResponseEntityListing.
func GetSocialmediaTopicDataingestionrulesAllPages(
	ctx context.Context,
	c *client.Client,
	topicId string,
	opts *GetSocialmediaTopicDataingestionrulesOptions,
) (*GenericDataIngestionRuleResponseEntityListing, error) {
	var reqOpts GetSocialmediaTopicDataingestionrulesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetSocialmediaTopicDataingestionrules(
		ctx,
		c,
		topicId,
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

		nextPage, err := GetSocialmediaTopicDataingestionrules(
			ctx,
			c,
			topicId,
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

type GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdOptions struct {
	IncludeDeleted *bool
}

// GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId calls the GET /api/v2/socialmedia/topics/{topicId}/dataingestionrules/facebook/{facebookIngestionRuleId} endpoint.
// Get a single Facebook data ingestion rule.
func GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	facebookIngestionRuleId string,
	opts *GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdOptions,
) (*FacebookDataIngestionRuleResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/facebook/{facebookIngestionRuleId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"facebookIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(facebookIngestionRuleId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeDeleted != nil {
			query.Set("includeDeleted", fmt.Sprint(*opts.IncludeDeleted))
		}
	}
	var out *FacebookDataIngestionRuleResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersionOptions struct {
	IncludeDeleted *bool
}

// GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersion calls the GET /api/v2/socialmedia/topics/{topicId}/dataingestionrules/facebook/{facebookIngestionRuleId}/versions/{dataIngestionRuleVersion} endpoint.
// Get a single Facebook data ingestion rule version.
func GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersion(
	ctx context.Context,
	c *client.Client,
	topicId string,
	facebookIngestionRuleId string,
	dataIngestionRuleVersion string,
	opts *GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersionOptions,
) (*FacebookDataIngestionRuleVersionResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/facebook/{facebookIngestionRuleId}/versions/{dataIngestionRuleVersion}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"facebookIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(facebookIngestionRuleId)))
	path = strings.ReplaceAll(path, "{"+"dataIngestionRuleVersion"+"}", url.PathEscape(fmt.Sprint(dataIngestionRuleVersion)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeDeleted != nil {
			query.Set("includeDeleted", fmt.Sprint(*opts.IncludeDeleted))
		}
	}
	var out *FacebookDataIngestionRuleVersionResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersionsOptions struct {
	PageNumber     *int
	PageSize       *int
	IncludeDeleted *bool
}

// GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersions calls the GET /api/v2/socialmedia/topics/{topicId}/dataingestionrules/facebook/{facebookIngestionRuleId}/versions endpoint.
// Get the Facebook data ingestion rule versions.
func GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersions(
	ctx context.Context,
	c *client.Client,
	topicId string,
	facebookIngestionRuleId string,
	opts *GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersionsOptions,
) (*FacebookDataIngestionRuleVersionResponseEntityListing, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/facebook/{facebookIngestionRuleId}/versions"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"facebookIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(facebookIngestionRuleId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.IncludeDeleted != nil {
			query.Set("includeDeleted", fmt.Sprint(*opts.IncludeDeleted))
		}
	}
	var out *FacebookDataIngestionRuleVersionResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersionsAllPages fetches all pages from GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersions and concatenates Entities into a single *FacebookDataIngestionRuleVersionResponseEntityListing.
func GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersionsAllPages(
	ctx context.Context,
	c *client.Client,
	topicId string,
	facebookIngestionRuleId string,
	opts *GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersionsOptions,
) (*FacebookDataIngestionRuleVersionResponseEntityListing, error) {
	var reqOpts GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersionsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersions(
		ctx,
		c,
		topicId,
		facebookIngestionRuleId,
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

		nextPage, err := GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersions(
			ctx,
			c,
			topicId,
			facebookIngestionRuleId,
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

type GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdOptions struct {
	IncludeDeleted *bool
}

// GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId calls the GET /api/v2/socialmedia/topics/{topicId}/dataingestionrules/instagram/{instagramIngestionRuleId} endpoint.
// Get a single Instagram data ingestion rule.
func GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	instagramIngestionRuleId string,
	opts *GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdOptions,
) (*InstagramDataIngestionRuleResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/instagram/{instagramIngestionRuleId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"instagramIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(instagramIngestionRuleId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeDeleted != nil {
			query.Set("includeDeleted", fmt.Sprint(*opts.IncludeDeleted))
		}
	}
	var out *InstagramDataIngestionRuleResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersionOptions struct {
	IncludeDeleted *bool
}

// GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersion calls the GET /api/v2/socialmedia/topics/{topicId}/dataingestionrules/instagram/{instagramIngestionRuleId}/versions/{dataIngestionRuleVersion} endpoint.
// Get a single Instagram data ingestion rule version.
func GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersion(
	ctx context.Context,
	c *client.Client,
	topicId string,
	instagramIngestionRuleId string,
	dataIngestionRuleVersion string,
	opts *GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersionOptions,
) (*InstagramDataIngestionRuleVersionResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/instagram/{instagramIngestionRuleId}/versions/{dataIngestionRuleVersion}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"instagramIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(instagramIngestionRuleId)))
	path = strings.ReplaceAll(path, "{"+"dataIngestionRuleVersion"+"}", url.PathEscape(fmt.Sprint(dataIngestionRuleVersion)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeDeleted != nil {
			query.Set("includeDeleted", fmt.Sprint(*opts.IncludeDeleted))
		}
	}
	var out *InstagramDataIngestionRuleVersionResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersionsOptions struct {
	PageNumber     *int
	PageSize       *int
	IncludeDeleted *bool
}

// GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersions calls the GET /api/v2/socialmedia/topics/{topicId}/dataingestionrules/instagram/{instagramIngestionRuleId}/versions endpoint.
// Get the Instagram data ingestion rule versions.
func GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersions(
	ctx context.Context,
	c *client.Client,
	topicId string,
	instagramIngestionRuleId string,
	opts *GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersionsOptions,
) (*InstagramDataIngestionRuleVersionResponseEntityListing, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/instagram/{instagramIngestionRuleId}/versions"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"instagramIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(instagramIngestionRuleId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.IncludeDeleted != nil {
			query.Set("includeDeleted", fmt.Sprint(*opts.IncludeDeleted))
		}
	}
	var out *InstagramDataIngestionRuleVersionResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersionsAllPages fetches all pages from GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersions and concatenates Entities into a single *InstagramDataIngestionRuleVersionResponseEntityListing.
func GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersionsAllPages(
	ctx context.Context,
	c *client.Client,
	topicId string,
	instagramIngestionRuleId string,
	opts *GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersionsOptions,
) (*InstagramDataIngestionRuleVersionResponseEntityListing, error) {
	var reqOpts GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersionsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersions(
		ctx,
		c,
		topicId,
		instagramIngestionRuleId,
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

		nextPage, err := GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersions(
			ctx,
			c,
			topicId,
			instagramIngestionRuleId,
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

type GetSocialmediaTopicDataingestionrulesOpenOpenIdOptions struct {
	IncludeDeleted *bool
}

// GetSocialmediaTopicDataingestionrulesOpenOpenId calls the GET /api/v2/socialmedia/topics/{topicId}/dataingestionrules/open/{openId} endpoint.
// Get a single open data ingestion rule.
func GetSocialmediaTopicDataingestionrulesOpenOpenId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	openId string,
	opts *GetSocialmediaTopicDataingestionrulesOpenOpenIdOptions,
) (*OpenDataIngestionRuleResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/open/{openId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"openId"+"}", url.PathEscape(fmt.Sprint(openId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeDeleted != nil {
			query.Set("includeDeleted", fmt.Sprint(*opts.IncludeDeleted))
		}
	}
	var out *OpenDataIngestionRuleResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSocialmediaTopicDataingestionrulesOpenOpenIdVersionOptions struct {
	IncludeDeleted *bool
}

// GetSocialmediaTopicDataingestionrulesOpenOpenIdVersion calls the GET /api/v2/socialmedia/topics/{topicId}/dataingestionrules/open/{openId}/versions/{dataIngestionRuleVersion} endpoint.
// Get a single Open data ingestion rule version.
func GetSocialmediaTopicDataingestionrulesOpenOpenIdVersion(
	ctx context.Context,
	c *client.Client,
	topicId string,
	openId string,
	dataIngestionRuleVersion string,
	opts *GetSocialmediaTopicDataingestionrulesOpenOpenIdVersionOptions,
) (*OpenDataIngestionRuleVersionResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/open/{openId}/versions/{dataIngestionRuleVersion}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"openId"+"}", url.PathEscape(fmt.Sprint(openId)))
	path = strings.ReplaceAll(path, "{"+"dataIngestionRuleVersion"+"}", url.PathEscape(fmt.Sprint(dataIngestionRuleVersion)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeDeleted != nil {
			query.Set("includeDeleted", fmt.Sprint(*opts.IncludeDeleted))
		}
	}
	var out *OpenDataIngestionRuleVersionResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSocialmediaTopicDataingestionrulesOpenOpenIdVersionsOptions struct {
	PageNumber     *int
	PageSize       *int
	IncludeDeleted *bool
}

// GetSocialmediaTopicDataingestionrulesOpenOpenIdVersions calls the GET /api/v2/socialmedia/topics/{topicId}/dataingestionrules/open/{openId}/versions endpoint.
// Get the Open data ingestion rule versions.
func GetSocialmediaTopicDataingestionrulesOpenOpenIdVersions(
	ctx context.Context,
	c *client.Client,
	topicId string,
	openId string,
	opts *GetSocialmediaTopicDataingestionrulesOpenOpenIdVersionsOptions,
) (*OpenDataIngestionRuleVersionResponseEntityListing, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/open/{openId}/versions"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"openId"+"}", url.PathEscape(fmt.Sprint(openId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.IncludeDeleted != nil {
			query.Set("includeDeleted", fmt.Sprint(*opts.IncludeDeleted))
		}
	}
	var out *OpenDataIngestionRuleVersionResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaTopicDataingestionrulesOpenOpenIdVersionsAllPages fetches all pages from GetSocialmediaTopicDataingestionrulesOpenOpenIdVersions and concatenates Entities into a single *OpenDataIngestionRuleVersionResponseEntityListing.
func GetSocialmediaTopicDataingestionrulesOpenOpenIdVersionsAllPages(
	ctx context.Context,
	c *client.Client,
	topicId string,
	openId string,
	opts *GetSocialmediaTopicDataingestionrulesOpenOpenIdVersionsOptions,
) (*OpenDataIngestionRuleVersionResponseEntityListing, error) {
	var reqOpts GetSocialmediaTopicDataingestionrulesOpenOpenIdVersionsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetSocialmediaTopicDataingestionrulesOpenOpenIdVersions(
		ctx,
		c,
		topicId,
		openId,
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

		nextPage, err := GetSocialmediaTopicDataingestionrulesOpenOpenIdVersions(
			ctx,
			c,
			topicId,
			openId,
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

type GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdOptions struct {
	IncludeDeleted *bool
}

// GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId calls the GET /api/v2/socialmedia/topics/{topicId}/dataingestionrules/twitter/{twitterIngestionRuleId} endpoint.
// Get a single X (formally Twitter) data ingestion rule.
func GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	twitterIngestionRuleId string,
	opts *GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdOptions,
) (*TwitterDataIngestionRuleResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/twitter/{twitterIngestionRuleId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"twitterIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(twitterIngestionRuleId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeDeleted != nil {
			query.Set("includeDeleted", fmt.Sprint(*opts.IncludeDeleted))
		}
	}
	var out *TwitterDataIngestionRuleResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersionOptions struct {
	IncludeDeleted *bool
}

// GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersion calls the GET /api/v2/socialmedia/topics/{topicId}/dataingestionrules/twitter/{twitterIngestionRuleId}/versions/{dataIngestionRuleVersion} endpoint.
// Get a single X (formally Twitter) data ingestion rule version.
func GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersion(
	ctx context.Context,
	c *client.Client,
	topicId string,
	twitterIngestionRuleId string,
	dataIngestionRuleVersion string,
	opts *GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersionOptions,
) (*TwitterDataIngestionRuleVersionResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/twitter/{twitterIngestionRuleId}/versions/{dataIngestionRuleVersion}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"twitterIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(twitterIngestionRuleId)))
	path = strings.ReplaceAll(path, "{"+"dataIngestionRuleVersion"+"}", url.PathEscape(fmt.Sprint(dataIngestionRuleVersion)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeDeleted != nil {
			query.Set("includeDeleted", fmt.Sprint(*opts.IncludeDeleted))
		}
	}
	var out *TwitterDataIngestionRuleVersionResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersionsOptions struct {
	PageNumber     *int
	PageSize       *int
	IncludeDeleted *bool
}

// GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersions calls the GET /api/v2/socialmedia/topics/{topicId}/dataingestionrules/twitter/{twitterIngestionRuleId}/versions endpoint.
// Get the Open data ingestion rule versions.
func GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersions(
	ctx context.Context,
	c *client.Client,
	topicId string,
	twitterIngestionRuleId string,
	opts *GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersionsOptions,
) (*TwitterDataIngestionRuleVersionResponseEntityListing, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/twitter/{twitterIngestionRuleId}/versions"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"twitterIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(twitterIngestionRuleId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.IncludeDeleted != nil {
			query.Set("includeDeleted", fmt.Sprint(*opts.IncludeDeleted))
		}
	}
	var out *TwitterDataIngestionRuleVersionResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersionsAllPages fetches all pages from GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersions and concatenates Entities into a single *TwitterDataIngestionRuleVersionResponseEntityListing.
func GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersionsAllPages(
	ctx context.Context,
	c *client.Client,
	topicId string,
	twitterIngestionRuleId string,
	opts *GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersionsOptions,
) (*TwitterDataIngestionRuleVersionResponseEntityListing, error) {
	var reqOpts GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersionsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersions(
		ctx,
		c,
		topicId,
		twitterIngestionRuleId,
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

		nextPage, err := GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersions(
			ctx,
			c,
			topicId,
			twitterIngestionRuleId,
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

type GetSocialmediaTopicsOptions struct {
	PageNumber     *int
	PageSize       *int
	DivisionIds    []string
	IncludeDeleted *bool
	Name           *string
	Ids            []string
}

// GetSocialmediaTopics calls the GET /api/v2/socialmedia/topics endpoint.
// Retrieve all social topics.
func GetSocialmediaTopics(
	ctx context.Context,
	c *client.Client,
	opts *GetSocialmediaTopicsOptions,
) (*SocialTopicWithDataIngestionRuleMetadataResponseEntityListing, error) {
	path := "/api/v2/socialmedia/topics"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		for _, v := range opts.DivisionIds {
			if v != "" {
				query.Add("divisionIds", v)
			}
		}
		if opts.IncludeDeleted != nil {
			query.Set("includeDeleted", fmt.Sprint(*opts.IncludeDeleted))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.Ids {
			if v != "" {
				query.Add("ids", v)
			}
		}
	}
	var out *SocialTopicWithDataIngestionRuleMetadataResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaTopicsAllPages fetches all pages from GetSocialmediaTopics and concatenates Entities into a single *SocialTopicWithDataIngestionRuleMetadataResponseEntityListing.
func GetSocialmediaTopicsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetSocialmediaTopicsOptions,
) (*SocialTopicWithDataIngestionRuleMetadataResponseEntityListing, error) {
	var reqOpts GetSocialmediaTopicsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetSocialmediaTopics(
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

		nextPage, err := GetSocialmediaTopics(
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

// PatchSocialmediaTopic calls the PATCH /api/v2/socialmedia/topics/{topicId} endpoint.
// Update a social topic.
func PatchSocialmediaTopic(
	ctx context.Context,
	c *client.Client,
	topicId string,
	body *SocialTopicPatchRequest,
) (*SocialTopicResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))

	query := url.Values{}
	var out *SocialTopicResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId calls the PATCH /api/v2/socialmedia/topics/{topicId}/dataingestionrules/facebook/{facebookIngestionRuleId} endpoint.
// Update the status of a Facebook data ingestion rule.
func PatchSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	facebookIngestionRuleId string,
	body *DataIngestionRuleStatusPatchRequest,
) (*FacebookDataIngestionRuleResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/facebook/{facebookIngestionRuleId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"facebookIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(facebookIngestionRuleId)))

	query := url.Values{}
	var out *FacebookDataIngestionRuleResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId calls the PATCH /api/v2/socialmedia/topics/{topicId}/dataingestionrules/instagram/{instagramIngestionRuleId} endpoint.
// Update the status of a Instagram data ingestion rule.
func PatchSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	instagramIngestionRuleId string,
	body *DataIngestionRuleStatusPatchRequest,
) (*InstagramDataIngestionRuleResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/instagram/{instagramIngestionRuleId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"instagramIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(instagramIngestionRuleId)))

	query := url.Values{}
	var out *InstagramDataIngestionRuleResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchSocialmediaTopicDataingestionrulesOpenOpenId calls the PATCH /api/v2/socialmedia/topics/{topicId}/dataingestionrules/open/{openId} endpoint.
// Update the status of a open data ingestion rule.
func PatchSocialmediaTopicDataingestionrulesOpenOpenId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	openId string,
	body *DataIngestionRuleStatusPatchRequest,
) (*OpenDataIngestionRuleResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/open/{openId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"openId"+"}", url.PathEscape(fmt.Sprint(openId)))

	query := url.Values{}
	var out *OpenDataIngestionRuleResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId calls the PATCH /api/v2/socialmedia/topics/{topicId}/dataingestionrules/twitter/{twitterIngestionRuleId} endpoint.
// Update the status of a X (formally Twitter) data ingestion rule.
func PatchSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	twitterIngestionRuleId string,
	body *DataIngestionRuleStatusPatchRequest,
) (*TwitterDataIngestionRuleResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/twitter/{twitterIngestionRuleId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"twitterIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(twitterIngestionRuleId)))

	query := url.Values{}
	var out *TwitterDataIngestionRuleResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSocialmediaAnalyticsAggregatesJobs calls the POST /api/v2/socialmedia/analytics/aggregates/jobs endpoint.
// Query for social media aggregates asynchronously
func PostSocialmediaAnalyticsAggregatesJobs(
	ctx context.Context,
	c *client.Client,
	body *SocialMediaAsyncAggregationQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/socialmedia/analytics/aggregates/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSocialmediaAnalyticsMessagesJobs calls the POST /api/v2/socialmedia/analytics/messages/jobs endpoint.
// Query for social media messages asynchronously
func PostSocialmediaAnalyticsMessagesJobs(
	ctx context.Context,
	c *client.Client,
	body *SocialMediaAsyncDetailQuery,
) (*AsyncQueryResponse, error) {
	path := "/api/v2/socialmedia/analytics/messages/jobs"

	query := url.Values{}
	var out *AsyncQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSocialmediaEscalationrules calls the POST /api/v2/socialmedia/escalationrules endpoint.
// Create an escalation rule.
func PostSocialmediaEscalationrules(
	ctx context.Context,
	c *client.Client,
	body *EscalationRuleRequest,
) (*EscalationRuleResponse, error) {
	path := "/api/v2/socialmedia/escalationrules"

	query := url.Values{}
	var out *EscalationRuleResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSocialmediaEscalationsMessages calls the POST /api/v2/socialmedia/escalations/messages endpoint.
// Escalate message to a conversation manually
func PostSocialmediaEscalationsMessages(
	ctx context.Context,
	c *client.Client,
	divisionId string,
	body *ManualEscalationRequest,
) (*ManualEscalationResponse, error) {
	path := "/api/v2/socialmedia/escalations/messages"

	query := url.Values{}
	if divisionId != "" {
		query.Set("divisionId", divisionId)
	}
	var out *ManualEscalationResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSocialmediaTopicDataingestionrulesFacebook calls the POST /api/v2/socialmedia/topics/{topicId}/dataingestionrules/facebook endpoint.
// Create an Facebook data ingestion rule.
func PostSocialmediaTopicDataingestionrulesFacebook(
	ctx context.Context,
	c *client.Client,
	topicId string,
	body *FacebookDataIngestionRuleRequest,
) (*FacebookDataIngestionRuleResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/facebook"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))

	query := url.Values{}
	var out *FacebookDataIngestionRuleResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSocialmediaTopicDataingestionrulesInstagram calls the POST /api/v2/socialmedia/topics/{topicId}/dataingestionrules/instagram endpoint.
// Create an Instagram data ingestion rule.
func PostSocialmediaTopicDataingestionrulesInstagram(
	ctx context.Context,
	c *client.Client,
	topicId string,
	body *InstagramDataIngestionRuleRequest,
) (*InstagramDataIngestionRuleResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/instagram"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))

	query := url.Values{}
	var out *InstagramDataIngestionRuleResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSocialmediaTopicDataingestionrulesOpen calls the POST /api/v2/socialmedia/topics/{topicId}/dataingestionrules/open endpoint.
// Create an open data ingestion rule.
func PostSocialmediaTopicDataingestionrulesOpen(
	ctx context.Context,
	c *client.Client,
	topicId string,
	body *OpenDataIngestionRuleRequest,
) (*OpenDataIngestionRuleResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/open"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))

	query := url.Values{}
	var out *OpenDataIngestionRuleResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSocialmediaTopicDataingestionrulesOpenRuleIdMessagesBulk calls the POST /api/v2/socialmedia/topics/{topicId}/dataingestionrules/open/{ruleId}/messages/bulk endpoint.
// Ingest a list of Open Social Messages
//
// Ingest a list of open social messages to an ingestion rule on a topic. This endpoint will ingest and enrich these messages.  In order to call this endpoint you will need OAuth token generated using OAuth client credentials authorized with at least social scope.
func PostSocialmediaTopicDataingestionrulesOpenRuleIdMessagesBulk(
	ctx context.Context,
	c *client.Client,
	topicId string,
	ruleId string,
	body []*OpenSocialMediaNormalizedMessage,
) (*OpenSocialNormalizedMessageEntityListing, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/open/{ruleId}/messages/bulk"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	var out *OpenSocialNormalizedMessageEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSocialmediaTopicDataingestionrulesOpenRuleIdReactionsBulk calls the POST /api/v2/socialmedia/topics/{topicId}/dataingestionrules/open/{ruleId}/reactions/bulk endpoint.
// Ingest a list of Open Social Reactions
//
// Ingest a list of open social reactions to an ingestion rule on a topic. This endpoint will ingest these reactions.  In order to call this endpoint you will need OAuth token generated using OAuth client credentials authorized with at least social scope.
func PostSocialmediaTopicDataingestionrulesOpenRuleIdReactionsBulk(
	ctx context.Context,
	c *client.Client,
	topicId string,
	ruleId string,
	body *OpenSocialMediaReactionsRequest,
) (*OpenSocialReactionsNormalizedEventEntityListing, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/open/{ruleId}/reactions/bulk"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	var out *OpenSocialReactionsNormalizedEventEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSocialmediaTopicDataingestionrulesTwitter calls the POST /api/v2/socialmedia/topics/{topicId}/dataingestionrules/twitter endpoint.
// Create an twitter data ingestion rule.
func PostSocialmediaTopicDataingestionrulesTwitter(
	ctx context.Context,
	c *client.Client,
	topicId string,
	body *TwitterDataIngestionRuleRequest,
) (*TwitterDataIngestionRuleResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/twitter"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))

	query := url.Values{}
	var out *TwitterDataIngestionRuleResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSocialmediaTopics calls the POST /api/v2/socialmedia/topics endpoint.
// Create a social topic.
func PostSocialmediaTopics(
	ctx context.Context,
	c *client.Client,
	body *SocialTopicRequest,
) (*SocialTopicResponse, error) {
	path := "/api/v2/socialmedia/topics"

	query := url.Values{}
	var out *SocialTopicResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostSocialmediaTwitterHistoricalTweets calls the POST /api/v2/socialmedia/twitter/historical/tweets endpoint.
// Retrieves historical tweet count for search terms, optional countries list and the current limit and usage for the organization.
func PostSocialmediaTwitterHistoricalTweets(
	ctx context.Context,
	c *client.Client,
	body *TwitterDataHistoricalTweetRequest,
) (*TwitterDataHistoricalTweetResponse, error) {
	path := "/api/v2/socialmedia/twitter/historical/tweets"

	query := url.Values{}
	var out *TwitterDataHistoricalTweetResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutSocialmediaEscalationrule calls the PUT /api/v2/socialmedia/escalationrules/{escalationRuleId} endpoint.
// Update the escalation rule.
func PutSocialmediaEscalationrule(
	ctx context.Context,
	c *client.Client,
	escalationRuleId string,
	body *EscalationRuleRequest,
) (*EscalationRuleResponse, error) {
	path := "/api/v2/socialmedia/escalationrules/{escalationRuleId}"
	path = strings.ReplaceAll(path, "{"+"escalationRuleId"+"}", url.PathEscape(fmt.Sprint(escalationRuleId)))

	query := url.Values{}
	var out *EscalationRuleResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId calls the PUT /api/v2/socialmedia/topics/{topicId}/dataingestionrules/facebook/{facebookIngestionRuleId} endpoint.
// Update the Facebook data ingestion rule.
func PutSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	facebookIngestionRuleId string,
	body *FacebookDataIngestionRuleRequest,
) (*FacebookDataIngestionRuleResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/facebook/{facebookIngestionRuleId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"facebookIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(facebookIngestionRuleId)))

	query := url.Values{}
	var out *FacebookDataIngestionRuleResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId calls the PUT /api/v2/socialmedia/topics/{topicId}/dataingestionrules/instagram/{instagramIngestionRuleId} endpoint.
// Update the Instagram data ingestion rule.
func PutSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	instagramIngestionRuleId string,
	body *InstagramDataIngestionRuleRequest,
) (*InstagramDataIngestionRuleResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/instagram/{instagramIngestionRuleId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"instagramIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(instagramIngestionRuleId)))

	query := url.Values{}
	var out *InstagramDataIngestionRuleResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutSocialmediaTopicDataingestionrulesOpenOpenId calls the PUT /api/v2/socialmedia/topics/{topicId}/dataingestionrules/open/{openId} endpoint.
// Update the open data ingestion rule.
func PutSocialmediaTopicDataingestionrulesOpenOpenId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	openId string,
	body *OpenDataIngestionRuleRequest,
) (*OpenDataIngestionRuleResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/open/{openId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"openId"+"}", url.PathEscape(fmt.Sprint(openId)))

	query := url.Values{}
	var out *OpenDataIngestionRuleResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId calls the PUT /api/v2/socialmedia/topics/{topicId}/dataingestionrules/twitter/{twitterIngestionRuleId} endpoint.
// Update the X (formally Twitter) data ingestion rule.
func PutSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	twitterIngestionRuleId string,
	body *TwitterDataIngestionRuleRequest,
) (*TwitterDataIngestionRuleResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/twitter/{twitterIngestionRuleId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"twitterIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(twitterIngestionRuleId)))

	query := url.Values{}
	var out *TwitterDataIngestionRuleResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
