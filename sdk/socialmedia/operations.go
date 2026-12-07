package socialmedia

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteSocialmediaEscalationrule: Delete an escalation rule.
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

// DeleteSocialmediaTopic: Delete a social topic.
func DeleteSocialmediaTopic(
	ctx context.Context,
	c *client.Client,
	topicId string,
	hardDelete bool,
) error {
	path := "/api/v2/socialmedia/topics/{topicId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))

	query := url.Values{}
	query.Set("hardDelete", fmt.Sprint(hardDelete))
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId: Delete a Facebook data ingestion rule.
func DeleteSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	facebookIngestionRuleId string,
	hardDelete bool,
) error {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/facebook/{facebookIngestionRuleId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"facebookIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(facebookIngestionRuleId)))

	query := url.Values{}
	query.Set("hardDelete", fmt.Sprint(hardDelete))
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId: Delete a Instagram data ingestion rule.
func DeleteSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	instagramIngestionRuleId string,
	hardDelete bool,
) error {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/instagram/{instagramIngestionRuleId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"instagramIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(instagramIngestionRuleId)))

	query := url.Values{}
	query.Set("hardDelete", fmt.Sprint(hardDelete))
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteSocialmediaTopicDataingestionrulesOpenOpenId: Delete a open data ingestion rule.
func DeleteSocialmediaTopicDataingestionrulesOpenOpenId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	openId string,
	hardDelete bool,
) error {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/open/{openId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"openId"+"}", url.PathEscape(fmt.Sprint(openId)))

	query := url.Values{}
	query.Set("hardDelete", fmt.Sprint(hardDelete))
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId: Delete a X (formally Twitter) data ingestion rule.
func DeleteSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	twitterIngestionRuleId string,
	hardDelete bool,
) error {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/twitter/{twitterIngestionRuleId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"twitterIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(twitterIngestionRuleId)))

	query := url.Values{}
	query.Set("hardDelete", fmt.Sprint(hardDelete))
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetSocialmediaAnalyticsAggregatesJob: Get status for async query for social media aggregates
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

// GetSocialmediaAnalyticsAggregatesJobResults: Fetch a page of results for an async social media query
func GetSocialmediaAnalyticsAggregatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
) (*SocialMediaAsyncAggregateQueryResponse, error) {
	path := "/api/v2/socialmedia/analytics/aggregates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *SocialMediaAsyncAggregateQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaAnalyticsMessagesJob: Get status for async query for social media messages job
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

// GetSocialmediaAnalyticsMessagesJobResults: Fetch a page of results for an async social media messages query
func GetSocialmediaAnalyticsMessagesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
	cursor string,
) (*SocialMediaAsyncDetailQueryResponse, error) {
	path := "/api/v2/socialmedia/analytics/messages/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	var out *SocialMediaAsyncDetailQueryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaEscalationrule: Get a single escalation rule.
func GetSocialmediaEscalationrule(
	ctx context.Context,
	c *client.Client,
	escalationRuleId string,
	expand string,
) (*EscalationRuleResponse, error) {
	path := "/api/v2/socialmedia/escalationrules/{escalationRuleId}"
	path = strings.ReplaceAll(path, "{"+"escalationRuleId"+"}", url.PathEscape(fmt.Sprint(escalationRuleId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *EscalationRuleResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaEscalationrules: Retrieve all escalation rules for a division.
func GetSocialmediaEscalationrules(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	divisionId string,
) (*SocialEscalationResponseEntityListing, error) {
	path := "/api/v2/socialmedia/escalationrules"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if divisionId != "" {
		query.Set("divisionId", divisionId)
	}
	var out *SocialEscalationResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaTopic: Get a single social topic.
func GetSocialmediaTopic(
	ctx context.Context,
	c *client.Client,
	topicId string,
	includeDeleted bool,
) (*SocialTopicWithDataIngestionRuleMetadataResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))

	query := url.Values{}
	query.Set("includeDeleted", fmt.Sprint(includeDeleted))
	var out *SocialTopicWithDataIngestionRuleMetadataResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaTopicDataingestionrules: Retrieve all social topic data ingestion rules with pagination.
func GetSocialmediaTopicDataingestionrules(
	ctx context.Context,
	c *client.Client,
	topicId string,
	pageNumber int,
	pageSize int,
	includeDeleted bool,
) (*GenericDataIngestionRuleResponseEntityListing, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("includeDeleted", fmt.Sprint(includeDeleted))
	var out *GenericDataIngestionRuleResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId: Get a single Facebook data ingestion rule.
func GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	facebookIngestionRuleId string,
	includeDeleted bool,
) (*FacebookDataIngestionRuleResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/facebook/{facebookIngestionRuleId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"facebookIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(facebookIngestionRuleId)))

	query := url.Values{}
	query.Set("includeDeleted", fmt.Sprint(includeDeleted))
	var out *FacebookDataIngestionRuleResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersion: Get a single Facebook data ingestion rule version.
func GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersion(
	ctx context.Context,
	c *client.Client,
	topicId string,
	facebookIngestionRuleId string,
	dataIngestionRuleVersion string,
	includeDeleted bool,
) (*FacebookDataIngestionRuleVersionResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/facebook/{facebookIngestionRuleId}/versions/{dataIngestionRuleVersion}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"facebookIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(facebookIngestionRuleId)))
	path = strings.ReplaceAll(path, "{"+"dataIngestionRuleVersion"+"}", url.PathEscape(fmt.Sprint(dataIngestionRuleVersion)))

	query := url.Values{}
	query.Set("includeDeleted", fmt.Sprint(includeDeleted))
	var out *FacebookDataIngestionRuleVersionResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersions: Get the Facebook data ingestion rule versions.
func GetSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleIdVersions(
	ctx context.Context,
	c *client.Client,
	topicId string,
	facebookIngestionRuleId string,
	pageNumber int,
	pageSize int,
	includeDeleted bool,
) (*FacebookDataIngestionRuleVersionResponseEntityListing, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/facebook/{facebookIngestionRuleId}/versions"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"facebookIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(facebookIngestionRuleId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("includeDeleted", fmt.Sprint(includeDeleted))
	var out *FacebookDataIngestionRuleVersionResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId: Get a single Instagram data ingestion rule.
func GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	instagramIngestionRuleId string,
	includeDeleted bool,
) (*InstagramDataIngestionRuleResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/instagram/{instagramIngestionRuleId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"instagramIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(instagramIngestionRuleId)))

	query := url.Values{}
	query.Set("includeDeleted", fmt.Sprint(includeDeleted))
	var out *InstagramDataIngestionRuleResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersion: Get a single Instagram data ingestion rule version.
func GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersion(
	ctx context.Context,
	c *client.Client,
	topicId string,
	instagramIngestionRuleId string,
	dataIngestionRuleVersion string,
	includeDeleted bool,
) (*InstagramDataIngestionRuleVersionResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/instagram/{instagramIngestionRuleId}/versions/{dataIngestionRuleVersion}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"instagramIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(instagramIngestionRuleId)))
	path = strings.ReplaceAll(path, "{"+"dataIngestionRuleVersion"+"}", url.PathEscape(fmt.Sprint(dataIngestionRuleVersion)))

	query := url.Values{}
	query.Set("includeDeleted", fmt.Sprint(includeDeleted))
	var out *InstagramDataIngestionRuleVersionResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersions: Get the Instagram data ingestion rule versions.
func GetSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleIdVersions(
	ctx context.Context,
	c *client.Client,
	topicId string,
	instagramIngestionRuleId string,
	pageNumber int,
	pageSize int,
	includeDeleted bool,
) (*InstagramDataIngestionRuleVersionResponseEntityListing, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/instagram/{instagramIngestionRuleId}/versions"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"instagramIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(instagramIngestionRuleId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("includeDeleted", fmt.Sprint(includeDeleted))
	var out *InstagramDataIngestionRuleVersionResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaTopicDataingestionrulesOpenOpenId: Get a single open data ingestion rule.
func GetSocialmediaTopicDataingestionrulesOpenOpenId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	openId string,
	includeDeleted bool,
) (*OpenDataIngestionRuleResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/open/{openId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"openId"+"}", url.PathEscape(fmt.Sprint(openId)))

	query := url.Values{}
	query.Set("includeDeleted", fmt.Sprint(includeDeleted))
	var out *OpenDataIngestionRuleResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaTopicDataingestionrulesOpenOpenIdVersion: Get a single Open data ingestion rule version.
func GetSocialmediaTopicDataingestionrulesOpenOpenIdVersion(
	ctx context.Context,
	c *client.Client,
	topicId string,
	openId string,
	dataIngestionRuleVersion string,
	includeDeleted bool,
) (*OpenDataIngestionRuleVersionResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/open/{openId}/versions/{dataIngestionRuleVersion}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"openId"+"}", url.PathEscape(fmt.Sprint(openId)))
	path = strings.ReplaceAll(path, "{"+"dataIngestionRuleVersion"+"}", url.PathEscape(fmt.Sprint(dataIngestionRuleVersion)))

	query := url.Values{}
	query.Set("includeDeleted", fmt.Sprint(includeDeleted))
	var out *OpenDataIngestionRuleVersionResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaTopicDataingestionrulesOpenOpenIdVersions: Get the Open data ingestion rule versions.
func GetSocialmediaTopicDataingestionrulesOpenOpenIdVersions(
	ctx context.Context,
	c *client.Client,
	topicId string,
	openId string,
	pageNumber int,
	pageSize int,
	includeDeleted bool,
) (*OpenDataIngestionRuleVersionResponseEntityListing, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/open/{openId}/versions"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"openId"+"}", url.PathEscape(fmt.Sprint(openId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("includeDeleted", fmt.Sprint(includeDeleted))
	var out *OpenDataIngestionRuleVersionResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId: Get a single X (formally Twitter) data ingestion rule.
func GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId(
	ctx context.Context,
	c *client.Client,
	topicId string,
	twitterIngestionRuleId string,
	includeDeleted bool,
) (*TwitterDataIngestionRuleResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/twitter/{twitterIngestionRuleId}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"twitterIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(twitterIngestionRuleId)))

	query := url.Values{}
	query.Set("includeDeleted", fmt.Sprint(includeDeleted))
	var out *TwitterDataIngestionRuleResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersion: Get a single X (formally Twitter) data ingestion rule version.
func GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersion(
	ctx context.Context,
	c *client.Client,
	topicId string,
	twitterIngestionRuleId string,
	dataIngestionRuleVersion string,
	includeDeleted bool,
) (*TwitterDataIngestionRuleVersionResponse, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/twitter/{twitterIngestionRuleId}/versions/{dataIngestionRuleVersion}"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"twitterIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(twitterIngestionRuleId)))
	path = strings.ReplaceAll(path, "{"+"dataIngestionRuleVersion"+"}", url.PathEscape(fmt.Sprint(dataIngestionRuleVersion)))

	query := url.Values{}
	query.Set("includeDeleted", fmt.Sprint(includeDeleted))
	var out *TwitterDataIngestionRuleVersionResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersions: Get the Open data ingestion rule versions.
func GetSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleIdVersions(
	ctx context.Context,
	c *client.Client,
	topicId string,
	twitterIngestionRuleId string,
	pageNumber int,
	pageSize int,
	includeDeleted bool,
) (*TwitterDataIngestionRuleVersionResponseEntityListing, error) {
	path := "/api/v2/socialmedia/topics/{topicId}/dataingestionrules/twitter/{twitterIngestionRuleId}/versions"
	path = strings.ReplaceAll(path, "{"+"topicId"+"}", url.PathEscape(fmt.Sprint(topicId)))
	path = strings.ReplaceAll(path, "{"+"twitterIngestionRuleId"+"}", url.PathEscape(fmt.Sprint(twitterIngestionRuleId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("includeDeleted", fmt.Sprint(includeDeleted))
	var out *TwitterDataIngestionRuleVersionResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetSocialmediaTopics: Retrieve all social topics.
func GetSocialmediaTopics(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	divisionIds []string,
	includeDeleted bool,
	name string,
	ids []string,
) (*SocialTopicWithDataIngestionRuleMetadataResponseEntityListing, error) {
	path := "/api/v2/socialmedia/topics"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	for _, v := range divisionIds {
		if v != "" {
			query.Add("divisionIds", v)
		}
	}
	query.Set("includeDeleted", fmt.Sprint(includeDeleted))
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range ids {
		if v != "" {
			query.Add("ids", v)
		}
	}
	var out *SocialTopicWithDataIngestionRuleMetadataResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchSocialmediaTopic: Update a social topic.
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

// PatchSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId: Update the status of a Facebook data ingestion rule.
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

// PatchSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId: Update the status of a Instagram data ingestion rule.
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

// PatchSocialmediaTopicDataingestionrulesOpenOpenId: Update the status of a open data ingestion rule.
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

// PatchSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId: Update the status of a X (formally Twitter) data ingestion rule.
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

// PostSocialmediaAnalyticsAggregatesJobs: Query for social media aggregates asynchronously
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

// PostSocialmediaAnalyticsMessagesJobs: Query for social media messages asynchronously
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

// PostSocialmediaEscalationrules: Create an escalation rule.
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

// PostSocialmediaEscalationsMessages: Escalate message to a conversation manually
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

// PostSocialmediaTopicDataingestionrulesFacebook: Create an Facebook data ingestion rule.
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

// PostSocialmediaTopicDataingestionrulesInstagram: Create an Instagram data ingestion rule.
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

// PostSocialmediaTopicDataingestionrulesOpen: Create an open data ingestion rule.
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

// PostSocialmediaTopicDataingestionrulesOpenRuleIdMessagesBulk: Ingest a list of Open Social Messages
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

// PostSocialmediaTopicDataingestionrulesOpenRuleIdReactionsBulk: Ingest a list of Open Social Reactions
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

// PostSocialmediaTopicDataingestionrulesTwitter: Create an twitter data ingestion rule.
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

// PostSocialmediaTopics: Create a social topic.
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

// PostSocialmediaTwitterHistoricalTweets: Retrieves historical tweet count for search terms, optional countries list and the current limit and usage for the organization.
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

// PutSocialmediaEscalationrule: Update the escalation rule.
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

// PutSocialmediaTopicDataingestionrulesFacebookFacebookIngestionRuleId: Update the Facebook data ingestion rule.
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

// PutSocialmediaTopicDataingestionrulesInstagramInstagramIngestionRuleId: Update the Instagram data ingestion rule.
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

// PutSocialmediaTopicDataingestionrulesOpenOpenId: Update the open data ingestion rule.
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

// PutSocialmediaTopicDataingestionrulesTwitterTwitterIngestionRuleId: Update the X (formally Twitter) data ingestion rule.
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
