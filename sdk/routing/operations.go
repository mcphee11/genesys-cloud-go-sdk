package routing

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteRoutingAssessment calls the DELETE /api/v2/routing/assessments/{assessmentId} endpoint.
// Delete single benefit assessment.
func DeleteRoutingAssessment(
	ctx context.Context,
	c *client.Client,
	assessmentId string,
) error {
	path := "/api/v2/routing/assessments/{assessmentId}"
	path = strings.ReplaceAll(path, "{"+"assessmentId"+"}", url.PathEscape(fmt.Sprint(assessmentId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingDirectroutingbackupSettingsMe calls the DELETE /api/v2/routing/directroutingbackup/settings/me endpoint.
// Delete the user's Direct Routing Backup settings and revert to the Direct Routing Queue default.
func DeleteRoutingDirectroutingbackupSettingsMe(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/routing/directroutingbackup/settings/me"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingEmailDomain calls the DELETE /api/v2/routing/email/domains/{domainId} endpoint.
// Delete a domain
func DeleteRoutingEmailDomain(
	ctx context.Context,
	c *client.Client,
	domainId string,
) error {
	path := "/api/v2/routing/email/domains/{domainId}"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingEmailDomainRoute calls the DELETE /api/v2/routing/email/domains/{domainName}/routes/{routeId} endpoint.
// Delete a route
func DeleteRoutingEmailDomainRoute(
	ctx context.Context,
	c *client.Client,
	domainName string,
	routeId string,
) (*InboundRoute, error) {
	path := "/api/v2/routing/email/domains/{domainName}/routes/{routeId}"
	path = strings.ReplaceAll(path, "{"+"domainName"+"}", url.PathEscape(fmt.Sprint(domainName)))
	path = strings.ReplaceAll(path, "{"+"routeId"+"}", url.PathEscape(fmt.Sprint(routeId)))

	query := url.Values{}
	var out *InboundRoute
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteRoutingEmailOutboundDomain calls the DELETE /api/v2/routing/email/outbound/domains/{domainId} endpoint.
// Delete an outbound domain
func DeleteRoutingEmailOutboundDomain(
	ctx context.Context,
	c *client.Client,
	domainId string,
) error {
	path := "/api/v2/routing/email/outbound/domains/{domainId}"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingEmailSettingEmailSettingId calls the DELETE /api/v2/routing/email/setting/{emailSettingId} endpoint.
// Delete an email setting. Removes the email setting and its associated settings
func DeleteRoutingEmailSettingEmailSettingId(
	ctx context.Context,
	c *client.Client,
	emailSettingId string,
) error {
	path := "/api/v2/routing/email/setting/{emailSettingId}"
	path = strings.ReplaceAll(path, "{"+"emailSettingId"+"}", url.PathEscape(fmt.Sprint(emailSettingId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingLanguage calls the DELETE /api/v2/routing/languages/{languageId} endpoint.
// Delete a routing language
func DeleteRoutingLanguage(
	ctx context.Context,
	c *client.Client,
	languageId string,
) error {
	path := "/api/v2/routing/languages/{languageId}"
	path = strings.ReplaceAll(path, "{"+"languageId"+"}", url.PathEscape(fmt.Sprint(languageId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingPredictor calls the DELETE /api/v2/routing/predictors/{predictorId} endpoint.
// Delete single predictor.
func DeleteRoutingPredictor(
	ctx context.Context,
	c *client.Client,
	predictorId string,
) error {
	path := "/api/v2/routing/predictors/{predictorId}"
	path = strings.ReplaceAll(path, "{"+"predictorId"+"}", url.PathEscape(fmt.Sprint(predictorId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingPredictorsKeyperformanceindicator calls the DELETE /api/v2/routing/predictors/keyperformanceindicators/{kpiId} endpoint.
// Delete a custom Key Performance Indicator.
func DeleteRoutingPredictorsKeyperformanceindicator(
	ctx context.Context,
	c *client.Client,
	kpiId string,
) error {
	path := "/api/v2/routing/predictors/keyperformanceindicators/{kpiId}"
	path = strings.ReplaceAll(path, "{"+"kpiId"+"}", url.PathEscape(fmt.Sprint(kpiId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type DeleteRoutingQueueOptions struct {
	ForceDelete *bool
}

// DeleteRoutingQueue calls the DELETE /api/v2/routing/queues/{queueId} endpoint.
// Delete a queue
func DeleteRoutingQueue(
	ctx context.Context,
	c *client.Client,
	queueId string,
	opts *DeleteRoutingQueueOptions,
) error {
	path := "/api/v2/routing/queues/{queueId}"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceDelete != nil {
			query.Set("forceDelete", fmt.Sprint(*opts.ForceDelete))
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingQueueMember calls the DELETE /api/v2/routing/queues/{queueId}/members/{memberId} endpoint.
// Delete a queue member.
func DeleteRoutingQueueMember(
	ctx context.Context,
	c *client.Client,
	queueId string,
	memberId string,
) error {
	path := "/api/v2/routing/queues/{queueId}/members/{memberId}"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))
	path = strings.ReplaceAll(path, "{"+"memberId"+"}", url.PathEscape(fmt.Sprint(memberId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingQueueUser calls the DELETE /api/v2/routing/queues/{queueId}/users/{memberId} endpoint.
// DEPRECATED: use DELETE /routing/queues/{queueId}/members/{memberId}.  Delete queue member.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func DeleteRoutingQueueUser(
	ctx context.Context,
	c *client.Client,
	queueId string,
	memberId string,
) error {
	path := "/api/v2/routing/queues/{queueId}/users/{memberId}"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))
	path = strings.ReplaceAll(path, "{"+"memberId"+"}", url.PathEscape(fmt.Sprint(memberId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingQueueWrapupcode calls the DELETE /api/v2/routing/queues/{queueId}/wrapupcodes/{codeId} endpoint.
// Delete a wrap-up code from a queue
func DeleteRoutingQueueWrapupcode(
	ctx context.Context,
	c *client.Client,
	queueId string,
	codeId string,
) error {
	path := "/api/v2/routing/queues/{queueId}/wrapupcodes/{codeId}"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))
	path = strings.ReplaceAll(path, "{"+"codeId"+"}", url.PathEscape(fmt.Sprint(codeId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingSettings calls the DELETE /api/v2/routing/settings endpoint.
// Delete an organization's routing settings
func DeleteRoutingSettings(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/routing/settings"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingSkill calls the DELETE /api/v2/routing/skills/{skillId} endpoint.
// Delete Routing Skill
func DeleteRoutingSkill(
	ctx context.Context,
	c *client.Client,
	skillId string,
) error {
	path := "/api/v2/routing/skills/{skillId}"
	path = strings.ReplaceAll(path, "{"+"skillId"+"}", url.PathEscape(fmt.Sprint(skillId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingSkillexpression calls the DELETE /api/v2/routing/skillexpressions/{expressionId} endpoint.
// Archive a skill expression to remove it from the set of active expressions
func DeleteRoutingSkillexpression(
	ctx context.Context,
	c *client.Client,
	expressionId string,
) error {
	path := "/api/v2/routing/skillexpressions/{expressionId}"
	path = strings.ReplaceAll(path, "{"+"expressionId"+"}", url.PathEscape(fmt.Sprint(expressionId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type DeleteRoutingSkillexpressionsOptions struct {
	Id []string
}

// DeleteRoutingSkillexpressions calls the DELETE /api/v2/routing/skillexpressions endpoint.
// Archive a set of skill expressions to remove them from the set of active expressions
func DeleteRoutingSkillexpressions(
	ctx context.Context,
	c *client.Client,
	opts *DeleteRoutingSkillexpressionsOptions,
) error {
	path := "/api/v2/routing/skillexpressions"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingSkillgroup calls the DELETE /api/v2/routing/skillgroups/{skillGroupId} endpoint.
// Remove skill group definition
func DeleteRoutingSkillgroup(
	ctx context.Context,
	c *client.Client,
	skillGroupId string,
) error {
	path := "/api/v2/routing/skillgroups/{skillGroupId}"
	path = strings.ReplaceAll(path, "{"+"skillGroupId"+"}", url.PathEscape(fmt.Sprint(skillGroupId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingSmsAddress calls the DELETE /api/v2/routing/sms/addresses/{addressId} endpoint.
// Delete an Address by Id for SMS
func DeleteRoutingSmsAddress(
	ctx context.Context,
	c *client.Client,
	addressId string,
) error {
	path := "/api/v2/routing/sms/addresses/{addressId}"
	path = strings.ReplaceAll(path, "{"+"addressId"+"}", url.PathEscape(fmt.Sprint(addressId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingSmsPhonenumber calls the DELETE /api/v2/routing/sms/phonenumbers/{phoneNumberId} endpoint.
// Delete a phone number provisioned for SMS.
func DeleteRoutingSmsPhonenumber(
	ctx context.Context,
	c *client.Client,
	phoneNumberId string,
) error {
	path := "/api/v2/routing/sms/phonenumbers/{phoneNumberId}"
	path = strings.ReplaceAll(path, "{"+"phoneNumberId"+"}", url.PathEscape(fmt.Sprint(phoneNumberId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingUserDirectroutingbackupSettings calls the DELETE /api/v2/routing/users/{userId}/directroutingbackup/settings endpoint.
// Delete the user's Direct Routing Backup settings and revert to the Direct Routing Queue default.
func DeleteRoutingUserDirectroutingbackupSettings(
	ctx context.Context,
	c *client.Client,
	userId string,
) error {
	path := "/api/v2/routing/users/{userId}/directroutingbackup/settings"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingUserUtilization calls the DELETE /api/v2/routing/users/{userId}/utilization endpoint.
// Delete the user's max utilization settings and revert to the organization-wide default.
func DeleteRoutingUserUtilization(
	ctx context.Context,
	c *client.Client,
	userId string,
) error {
	path := "/api/v2/routing/users/{userId}/utilization"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingUtilization calls the DELETE /api/v2/routing/utilization endpoint.
// Delete the organization-wide max utilization settings and revert to the system default.
func DeleteRoutingUtilization(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/routing/utilization"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type DeleteRoutingUtilizationLabelOptions struct {
	ForceDelete *bool
}

// DeleteRoutingUtilizationLabel calls the DELETE /api/v2/routing/utilization/labels/{labelId} endpoint.
// Delete a utilization label
func DeleteRoutingUtilizationLabel(
	ctx context.Context,
	c *client.Client,
	labelId string,
	opts *DeleteRoutingUtilizationLabelOptions,
) error {
	path := "/api/v2/routing/utilization/labels/{labelId}"
	path = strings.ReplaceAll(path, "{"+"labelId"+"}", url.PathEscape(fmt.Sprint(labelId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceDelete != nil {
			query.Set("forceDelete", fmt.Sprint(*opts.ForceDelete))
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingWrapupcode calls the DELETE /api/v2/routing/wrapupcodes/{codeId} endpoint.
// Delete wrap-up code
func DeleteRoutingWrapupcode(
	ctx context.Context,
	c *client.Client,
	codeId string,
) error {
	path := "/api/v2/routing/wrapupcodes/{codeId}"
	path = strings.ReplaceAll(path, "{"+"codeId"+"}", url.PathEscape(fmt.Sprint(codeId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetRoutingAssessment calls the GET /api/v2/routing/assessments/{assessmentId} endpoint.
// Retrieve a single benefit assessment.
func GetRoutingAssessment(
	ctx context.Context,
	c *client.Client,
	assessmentId string,
) (*BenefitAssessment, error) {
	path := "/api/v2/routing/assessments/{assessmentId}"
	path = strings.ReplaceAll(path, "{"+"assessmentId"+"}", url.PathEscape(fmt.Sprint(assessmentId)))

	query := url.Values{}
	var out *BenefitAssessment
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingAssessmentsOptions struct {
	Before   *string
	After    *string
	Limit    *string
	PageSize *string
	QueueId  []string
}

// GetRoutingAssessments calls the GET /api/v2/routing/assessments endpoint.
// Retrieve all benefit assessments.
func GetRoutingAssessments(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingAssessmentsOptions,
) (*AssessmentListing, error) {
	path := "/api/v2/routing/assessments"

	query := url.Values{}
	if opts != nil {
		if opts.Before != nil {
			query.Set("before", *opts.Before)
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.Limit != nil {
			query.Set("limit", *opts.Limit)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		for _, v := range opts.QueueId {
			if v != "" {
				query.Add("queueId", v)
			}
		}
	}
	var out *AssessmentListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingAssessmentsJob calls the GET /api/v2/routing/assessments/jobs/{jobId} endpoint.
// Retrieve a single benefit assessments job.
func GetRoutingAssessmentsJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*BenefitAssessmentJob, error) {
	path := "/api/v2/routing/assessments/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *BenefitAssessmentJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingAssessmentsJobsOptions struct {
	DivisionId []string
}

// GetRoutingAssessmentsJobs calls the GET /api/v2/routing/assessments/jobs endpoint.
// Retrieve all benefit assessment jobs.
func GetRoutingAssessmentsJobs(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingAssessmentsJobsOptions,
) (*AssessmentJobListing, error) {
	path := "/api/v2/routing/assessments/jobs"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *AssessmentJobListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingAvailablemediatypes calls the GET /api/v2/routing/availablemediatypes endpoint.
// Get available media types
func GetRoutingAvailablemediatypes(
	ctx context.Context,
	c *client.Client,
) (*AvailableMediaTypeEntityListing, error) {
	path := "/api/v2/routing/availablemediatypes"

	query := url.Values{}
	var out *AvailableMediaTypeEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingDirectroutingbackupSettingsMe calls the GET /api/v2/routing/directroutingbackup/settings/me endpoint.
// Get the user's Direct Routing Backup settings.
func GetRoutingDirectroutingbackupSettingsMe(
	ctx context.Context,
	c *client.Client,
) (*AgentDirectRoutingBackupSettings, error) {
	path := "/api/v2/routing/directroutingbackup/settings/me"

	query := url.Values{}
	var out *AgentDirectRoutingBackupSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingEmailDomainOptions struct {
	Expand *string
}

// GetRoutingEmailDomain calls the GET /api/v2/routing/email/domains/{domainId} endpoint.
// Get domain
func GetRoutingEmailDomain(
	ctx context.Context,
	c *client.Client,
	domainId string,
	opts *GetRoutingEmailDomainOptions,
) (*InboundDomain, error) {
	path := "/api/v2/routing/email/domains/{domainId}"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *InboundDomain
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingEmailDomainDkim calls the GET /api/v2/routing/email/domains/{domainId}/dkim endpoint.
// Get domain dkim settings
func GetRoutingEmailDomainDkim(
	ctx context.Context,
	c *client.Client,
	domainId string,
) (*VerificationResult, error) {
	path := "/api/v2/routing/email/domains/{domainId}/dkim"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	var out *VerificationResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingEmailDomainMailfrom calls the GET /api/v2/routing/email/domains/{domainId}/mailfrom endpoint.
// Get domain mail from settings
func GetRoutingEmailDomainMailfrom(
	ctx context.Context,
	c *client.Client,
	domainId string,
) (*MailFromResult, error) {
	path := "/api/v2/routing/email/domains/{domainId}/mailfrom"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	var out *MailFromResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingEmailDomainRouteOptions struct {
	Expand []string
}

// GetRoutingEmailDomainRoute calls the GET /api/v2/routing/email/domains/{domainName}/routes/{routeId} endpoint.
// Get a route
func GetRoutingEmailDomainRoute(
	ctx context.Context,
	c *client.Client,
	domainName string,
	routeId string,
	opts *GetRoutingEmailDomainRouteOptions,
) (*InboundRoute, error) {
	path := "/api/v2/routing/email/domains/{domainName}/routes/{routeId}"
	path = strings.ReplaceAll(path, "{"+"domainName"+"}", url.PathEscape(fmt.Sprint(domainName)))
	path = strings.ReplaceAll(path, "{"+"routeId"+"}", url.PathEscape(fmt.Sprint(routeId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *InboundRoute
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingEmailDomainRouteIdentityresolution calls the GET /api/v2/routing/email/domains/{domainName}/routes/{routeId}/identityresolution endpoint.
// Get a route identity resolution setting.
func GetRoutingEmailDomainRouteIdentityresolution(
	ctx context.Context,
	c *client.Client,
	domainName string,
	routeId string,
) (*RouteIdentityResolutionConfig, error) {
	path := "/api/v2/routing/email/domains/{domainName}/routes/{routeId}/identityresolution"
	path = strings.ReplaceAll(path, "{"+"domainName"+"}", url.PathEscape(fmt.Sprint(domainName)))
	path = strings.ReplaceAll(path, "{"+"routeId"+"}", url.PathEscape(fmt.Sprint(routeId)))

	query := url.Values{}
	var out *RouteIdentityResolutionConfig
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingEmailDomainRoutesOptions struct {
	PageSize   *int
	PageNumber *int
	Pattern    *string
	Expand     []string
}

// GetRoutingEmailDomainRoutes calls the GET /api/v2/routing/email/domains/{domainName}/routes endpoint.
// Get routes
func GetRoutingEmailDomainRoutes(
	ctx context.Context,
	c *client.Client,
	domainName string,
	opts *GetRoutingEmailDomainRoutesOptions,
) (*InboundRouteEntityListing, error) {
	path := "/api/v2/routing/email/domains/{domainName}/routes"
	path = strings.ReplaceAll(path, "{"+"domainName"+"}", url.PathEscape(fmt.Sprint(domainName)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Pattern != nil {
			query.Set("pattern", *opts.Pattern)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *InboundRouteEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingEmailDomainRoutesAllPages fetches all pages from GetRoutingEmailDomainRoutes and concatenates Entities into a single *InboundRouteEntityListing.
func GetRoutingEmailDomainRoutesAllPages(
	ctx context.Context,
	c *client.Client,
	domainName string,
	opts *GetRoutingEmailDomainRoutesOptions,
) (*InboundRouteEntityListing, error) {
	var reqOpts GetRoutingEmailDomainRoutesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRoutingEmailDomainRoutes(
		ctx,
		c,
		domainName,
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

		nextPage, err := GetRoutingEmailDomainRoutes(
			ctx,
			c,
			domainName,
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

// GetRoutingEmailDomainVerification calls the GET /api/v2/routing/email/domains/{domainId}/verification endpoint.
// Get domain verification settings
func GetRoutingEmailDomainVerification(
	ctx context.Context,
	c *client.Client,
	domainId string,
) (*VerificationResult, error) {
	path := "/api/v2/routing/email/domains/{domainId}/verification"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	var out *VerificationResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingEmailDomainsOptions struct {
	PageSize      *int
	PageNumber    *int
	ExcludeStatus *bool
	Filter        *string
	Expand        *string
}

// GetRoutingEmailDomains calls the GET /api/v2/routing/email/domains endpoint.
// Get domains
func GetRoutingEmailDomains(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingEmailDomainsOptions,
) (*InboundDomainEntityListing, error) {
	path := "/api/v2/routing/email/domains"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.ExcludeStatus != nil {
			query.Set("excludeStatus", fmt.Sprint(*opts.ExcludeStatus))
		}
		if opts.Filter != nil {
			query.Set("filter", *opts.Filter)
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *InboundDomainEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingEmailDomainsAllPages fetches all pages from GetRoutingEmailDomains and concatenates Entities into a single *InboundDomainEntityListing.
func GetRoutingEmailDomainsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingEmailDomainsOptions,
) (*InboundDomainEntityListing, error) {
	var reqOpts GetRoutingEmailDomainsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRoutingEmailDomains(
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

		nextPage, err := GetRoutingEmailDomains(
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

type GetRoutingEmailOutboundDomainOptions struct {
	Expand *string
}

// GetRoutingEmailOutboundDomain calls the GET /api/v2/routing/email/outbound/domains/{domainId} endpoint.
// Get domain
func GetRoutingEmailOutboundDomain(
	ctx context.Context,
	c *client.Client,
	domainId string,
	opts *GetRoutingEmailOutboundDomainOptions,
) (*OutboundDomain, error) {
	path := "/api/v2/routing/email/outbound/domains/{domainId}"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *OutboundDomain
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingEmailOutboundDomainActivation calls the GET /api/v2/routing/email/outbound/domains/{domainId}/activation endpoint.
// Get activation status (cname + dkim) of an outbound domain
func GetRoutingEmailOutboundDomainActivation(
	ctx context.Context,
	c *client.Client,
	domainId string,
) (*EmailOutboundDomainResult, error) {
	path := "/api/v2/routing/email/outbound/domains/{domainId}/activation"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	var out *EmailOutboundDomainResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingEmailOutboundDomainsOptions struct {
	PageSize   *int
	PageNumber *int
	Filter     *string
	Expand     *string
}

// GetRoutingEmailOutboundDomains calls the GET /api/v2/routing/email/outbound/domains endpoint.
// Get outbound domains
func GetRoutingEmailOutboundDomains(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingEmailOutboundDomainsOptions,
) (*OutboundDomainEntityListing, error) {
	path := "/api/v2/routing/email/outbound/domains"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Filter != nil {
			query.Set("filter", *opts.Filter)
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *OutboundDomainEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingEmailOutboundDomainsAllPages fetches all pages from GetRoutingEmailOutboundDomains and concatenates Entities into a single *OutboundDomainEntityListing.
func GetRoutingEmailOutboundDomainsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingEmailOutboundDomainsOptions,
) (*OutboundDomainEntityListing, error) {
	var reqOpts GetRoutingEmailOutboundDomainsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRoutingEmailOutboundDomains(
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

		nextPage, err := GetRoutingEmailOutboundDomains(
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

type GetRoutingEmailSettingOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetRoutingEmailSetting calls the GET /api/v2/routing/email/setting endpoint.
// Get a paged list of email routing settings.
func GetRoutingEmailSetting(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingEmailSettingOptions,
) (*EmailSettingEntityListing, error) {
	path := "/api/v2/routing/email/setting"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *EmailSettingEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingEmailSettingAllPages fetches all pages from GetRoutingEmailSetting and concatenates Entities into a single *EmailSettingEntityListing.
func GetRoutingEmailSettingAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingEmailSettingOptions,
) (*EmailSettingEntityListing, error) {
	var reqOpts GetRoutingEmailSettingOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRoutingEmailSetting(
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

		nextPage, err := GetRoutingEmailSetting(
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

// GetRoutingEmailSettingEmailSettingId calls the GET /api/v2/routing/email/setting/{emailSettingId} endpoint.
// Get email setting. Returns the specified email setting that defines settings for email
func GetRoutingEmailSettingEmailSettingId(
	ctx context.Context,
	c *client.Client,
	emailSettingId string,
) (*EmailSetting, error) {
	path := "/api/v2/routing/email/setting/{emailSettingId}"
	path = strings.ReplaceAll(path, "{"+"emailSettingId"+"}", url.PathEscape(fmt.Sprint(emailSettingId)))

	query := url.Values{}
	var out *EmailSetting
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingEmailSetup calls the GET /api/v2/routing/email/setup endpoint.
// Get email setup
func GetRoutingEmailSetup(
	ctx context.Context,
	c *client.Client,
) (*EmailSetup, error) {
	path := "/api/v2/routing/email/setup"

	query := url.Values{}
	var out *EmailSetup
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingLanguage calls the GET /api/v2/routing/languages/{languageId} endpoint.
// Get a routing language
func GetRoutingLanguage(
	ctx context.Context,
	c *client.Client,
	languageId string,
) (*Language, error) {
	path := "/api/v2/routing/languages/{languageId}"
	path = strings.ReplaceAll(path, "{"+"languageId"+"}", url.PathEscape(fmt.Sprint(languageId)))

	query := url.Values{}
	var out *Language
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingLanguagesOptions struct {
	PageSize   *int
	PageNumber *int
	SortOrder  *string
	Name       *string
	Id         []string
}

// GetRoutingLanguages calls the GET /api/v2/routing/languages endpoint.
// Get the list of supported languages.
func GetRoutingLanguages(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingLanguagesOptions,
) (*LanguageEntityListing, error) {
	path := "/api/v2/routing/languages"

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
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
	}
	var out *LanguageEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingLanguagesAllPages fetches all pages from GetRoutingLanguages and concatenates Entities into a single *LanguageEntityListing.
func GetRoutingLanguagesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingLanguagesOptions,
) (*LanguageEntityListing, error) {
	var reqOpts GetRoutingLanguagesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRoutingLanguages(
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

		nextPage, err := GetRoutingLanguages(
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

// GetRoutingMessageRecipient calls the GET /api/v2/routing/message/recipients/{recipientId} endpoint.
// Get a recipient
func GetRoutingMessageRecipient(
	ctx context.Context,
	c *client.Client,
	recipientId string,
) (*Recipient, error) {
	path := "/api/v2/routing/message/recipients/{recipientId}"
	path = strings.ReplaceAll(path, "{"+"recipientId"+"}", url.PathEscape(fmt.Sprint(recipientId)))

	query := url.Values{}
	var out *Recipient
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingMessageRecipientsOptions struct {
	MessengerType *string
	Name          *string
	PageSize      *int
	PageNumber    *int
}

// GetRoutingMessageRecipients calls the GET /api/v2/routing/message/recipients endpoint.
// Get recipients
func GetRoutingMessageRecipients(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingMessageRecipientsOptions,
) (*RecipientListing, error) {
	path := "/api/v2/routing/message/recipients"

	query := url.Values{}
	if opts != nil {
		if opts.MessengerType != nil {
			query.Set("messengerType", *opts.MessengerType)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *RecipientListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingMessageRecipientsAllPages fetches all pages from GetRoutingMessageRecipients and concatenates Entities into a single *RecipientListing.
func GetRoutingMessageRecipientsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingMessageRecipientsOptions,
) (*RecipientListing, error) {
	var reqOpts GetRoutingMessageRecipientsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRoutingMessageRecipients(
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

		nextPage, err := GetRoutingMessageRecipients(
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

// GetRoutingPredictor calls the GET /api/v2/routing/predictors/{predictorId} endpoint.
// Retrieve a single predictor.
func GetRoutingPredictor(
	ctx context.Context,
	c *client.Client,
	predictorId string,
) (*Predictor, error) {
	path := "/api/v2/routing/predictors/{predictorId}"
	path = strings.ReplaceAll(path, "{"+"predictorId"+"}", url.PathEscape(fmt.Sprint(predictorId)))

	query := url.Values{}
	var out *Predictor
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingPredictorModelFeatures calls the GET /api/v2/routing/predictors/{predictorId}/models/{modelId}/features endpoint.
// Retrieve Predictor Model Features.
func GetRoutingPredictorModelFeatures(
	ctx context.Context,
	c *client.Client,
	predictorId string,
	modelId string,
) (*PredictorModelFeatureListing, error) {
	path := "/api/v2/routing/predictors/{predictorId}/models/{modelId}/features"
	path = strings.ReplaceAll(path, "{"+"predictorId"+"}", url.PathEscape(fmt.Sprint(predictorId)))
	path = strings.ReplaceAll(path, "{"+"modelId"+"}", url.PathEscape(fmt.Sprint(modelId)))

	query := url.Values{}
	var out *PredictorModelFeatureListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingPredictorModels calls the GET /api/v2/routing/predictors/{predictorId}/models endpoint.
// Retrieve Predictor Models and Top Features.
func GetRoutingPredictorModels(
	ctx context.Context,
	c *client.Client,
	predictorId string,
) (*PredictorModels, error) {
	path := "/api/v2/routing/predictors/{predictorId}/models"
	path = strings.ReplaceAll(path, "{"+"predictorId"+"}", url.PathEscape(fmt.Sprint(predictorId)))

	query := url.Values{}
	var out *PredictorModels
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingPredictorsOptions struct {
	Before   *string
	After    *string
	Limit    *string
	PageSize *string
	QueueId  []string
	KpiId    *string
	State    *string
}

// GetRoutingPredictors calls the GET /api/v2/routing/predictors endpoint.
// Retrieve all predictors.
func GetRoutingPredictors(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingPredictorsOptions,
) (*PredictorListing, error) {
	path := "/api/v2/routing/predictors"

	query := url.Values{}
	if opts != nil {
		if opts.Before != nil {
			query.Set("before", *opts.Before)
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.Limit != nil {
			query.Set("limit", *opts.Limit)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		for _, v := range opts.QueueId {
			if v != "" {
				query.Add("queueId", v)
			}
		}
		if opts.KpiId != nil {
			query.Set("kpiId", *opts.KpiId)
		}
		if opts.State != nil {
			query.Set("state", *opts.State)
		}
	}
	var out *PredictorListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingPredictorsKeyperformanceindicatorOptions struct {
	Expand []string
}

// GetRoutingPredictorsKeyperformanceindicator calls the GET /api/v2/routing/predictors/keyperformanceindicators/{kpiId} endpoint.
// Retrieve a single Key Performance Indicator.
func GetRoutingPredictorsKeyperformanceindicator(
	ctx context.Context,
	c *client.Client,
	kpiId string,
	opts *GetRoutingPredictorsKeyperformanceindicatorOptions,
) (*KeyPerformanceIndicator, error) {
	path := "/api/v2/routing/predictors/keyperformanceindicators/{kpiId}"
	path = strings.ReplaceAll(path, "{"+"kpiId"+"}", url.PathEscape(fmt.Sprint(kpiId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *KeyPerformanceIndicator
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingPredictorsKeyperformanceindicatorsOptions struct {
	KpiGroup *string
	Expand   []string
}

// GetRoutingPredictorsKeyperformanceindicators calls the GET /api/v2/routing/predictors/keyperformanceindicators endpoint.
// Get a list of Key Performance Indicators
func GetRoutingPredictorsKeyperformanceindicators(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingPredictorsKeyperformanceindicatorsOptions,
) (*KeyPerformanceIndicatorEntityListing, error) {
	path := "/api/v2/routing/predictors/keyperformanceindicators"

	query := url.Values{}
	if opts != nil {
		if opts.KpiGroup != nil {
			query.Set("kpiGroup", *opts.KpiGroup)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *KeyPerformanceIndicatorEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingPredictorsKeyperformanceindicatortypes calls the GET /api/v2/routing/predictors/keyperformanceindicatortypes endpoint.
// Get a list of Key Performance Indicators Types available.
func GetRoutingPredictorsKeyperformanceindicatortypes(
	ctx context.Context,
	c *client.Client,
) ([]*KeyPerformanceIndicatorType, error) {
	path := "/api/v2/routing/predictors/keyperformanceindicatortypes"

	query := url.Values{}
	var out []*KeyPerformanceIndicatorType
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingQueueOptions struct {
	Expand             []string
	ForceMemberRecount *bool
}

// GetRoutingQueue calls the GET /api/v2/routing/queues/{queueId} endpoint.
// Get details about this queue.
func GetRoutingQueue(
	ctx context.Context,
	c *client.Client,
	queueId string,
	opts *GetRoutingQueueOptions,
) (*Queue, error) {
	path := "/api/v2/routing/queues/{queueId}"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.ForceMemberRecount != nil {
			query.Set("forceMemberRecount", fmt.Sprint(*opts.ForceMemberRecount))
		}
	}
	var out *Queue
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingQueueAssistantOptions struct {
	Expand                     []string
	LanguageVariation          *string
	FallbackToPrimaryAssistant *bool
}

// GetRoutingQueueAssistant calls the GET /api/v2/routing/queues/{queueId}/assistant endpoint.
// Get an assistant associated with a queue.
func GetRoutingQueueAssistant(
	ctx context.Context,
	c *client.Client,
	queueId string,
	opts *GetRoutingQueueAssistantOptions,
) (*AssistantQueue, error) {
	path := "/api/v2/routing/queues/{queueId}/assistant"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.LanguageVariation != nil {
			query.Set("languageVariation", *opts.LanguageVariation)
		}
		if opts.FallbackToPrimaryAssistant != nil {
			query.Set("fallbackToPrimaryAssistant", fmt.Sprint(*opts.FallbackToPrimaryAssistant))
		}
	}
	var out *AssistantQueue
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingQueueComparisonperiod calls the GET /api/v2/routing/queues/{queueId}/comparisonperiods/{comparisonPeriodId} endpoint.
// Get a Comparison Period.
func GetRoutingQueueComparisonperiod(
	ctx context.Context,
	c *client.Client,
	queueId string,
	comparisonPeriodId string,
) (*ComparisonPeriod, error) {
	path := "/api/v2/routing/queues/{queueId}/comparisonperiods/{comparisonPeriodId}"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))
	path = strings.ReplaceAll(path, "{"+"comparisonPeriodId"+"}", url.PathEscape(fmt.Sprint(comparisonPeriodId)))

	query := url.Values{}
	var out *ComparisonPeriod
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingQueueComparisonperiods calls the GET /api/v2/routing/queues/{queueId}/comparisonperiods endpoint.
// Get list of comparison periods
func GetRoutingQueueComparisonperiods(
	ctx context.Context,
	c *client.Client,
	queueId string,
) (*ComparisonPeriodListing, error) {
	path := "/api/v2/routing/queues/{queueId}/comparisonperiods"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	var out *ComparisonPeriodListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingQueueEstimatedwaittimeOptions struct {
	ConversationId *string
}

// GetRoutingQueueEstimatedwaittime calls the GET /api/v2/routing/queues/{queueId}/estimatedwaittime endpoint.
// Get Estimated Wait Time
func GetRoutingQueueEstimatedwaittime(
	ctx context.Context,
	c *client.Client,
	queueId string,
	opts *GetRoutingQueueEstimatedwaittimeOptions,
) (*EstimatedWaitTimePredictions, error) {
	path := "/api/v2/routing/queues/{queueId}/estimatedwaittime"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	if opts != nil {
		if opts.ConversationId != nil {
			query.Set("conversationId", *opts.ConversationId)
		}
	}
	var out *EstimatedWaitTimePredictions
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingQueueIdentityresolution calls the GET /api/v2/routing/queues/{queueId}/identityresolution endpoint.
// Get Queue IdentityResolution Settings.
func GetRoutingQueueIdentityresolution(
	ctx context.Context,
	c *client.Client,
	queueId string,
) (*IdentityResolutionQueueConfig, error) {
	path := "/api/v2/routing/queues/{queueId}/identityresolution"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	var out *IdentityResolutionQueueConfig
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingQueueMediatypeEstimatedwaittimeOptions struct {
	LabelId *string
}

// GetRoutingQueueMediatypeEstimatedwaittime calls the GET /api/v2/routing/queues/{queueId}/mediatypes/{mediaType}/estimatedwaittime endpoint.
// Get Estimated Wait Time
func GetRoutingQueueMediatypeEstimatedwaittime(
	ctx context.Context,
	c *client.Client,
	queueId string,
	mediaType string,
	opts *GetRoutingQueueMediatypeEstimatedwaittimeOptions,
) (*EstimatedWaitTimePredictions, error) {
	path := "/api/v2/routing/queues/{queueId}/mediatypes/{mediaType}/estimatedwaittime"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))
	path = strings.ReplaceAll(path, "{"+"mediaType"+"}", url.PathEscape(fmt.Sprint(mediaType)))

	query := url.Values{}
	if opts != nil {
		if opts.LabelId != nil {
			query.Set("labelId", *opts.LabelId)
		}
	}
	var out *EstimatedWaitTimePredictions
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingQueueMembersOptions struct {
	PageNumber    *int
	PageSize      *int
	SortOrder     *string
	Expand        []string
	Name          *string
	ProfileSkills []string
	Skills        []string
	Languages     []string
	RoutingStatus []string
	Presence      []string
	MemberBy      *string
	Joined        *bool
}

// GetRoutingQueueMembers calls the GET /api/v2/routing/queues/{queueId}/members endpoint.
// Get the members of this queue.
func GetRoutingQueueMembers(
	ctx context.Context,
	c *client.Client,
	queueId string,
	opts *GetRoutingQueueMembersOptions,
) (*QueueMemberEntityListing, error) {
	path := "/api/v2/routing/queues/{queueId}/members"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.ProfileSkills {
			if v != "" {
				query.Add("profileSkills", v)
			}
		}
		for _, v := range opts.Skills {
			if v != "" {
				query.Add("skills", v)
			}
		}
		for _, v := range opts.Languages {
			if v != "" {
				query.Add("languages", v)
			}
		}
		for _, v := range opts.RoutingStatus {
			if v != "" {
				query.Add("routingStatus", v)
			}
		}
		for _, v := range opts.Presence {
			if v != "" {
				query.Add("presence", v)
			}
		}
		if opts.MemberBy != nil {
			query.Set("memberBy", *opts.MemberBy)
		}
		if opts.Joined != nil {
			query.Set("joined", fmt.Sprint(*opts.Joined))
		}
	}
	var out *QueueMemberEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingQueueUsersOptions struct {
	PageNumber    *int
	PageSize      *int
	SortOrder     *string
	Expand        []string
	Joined        *bool
	Name          *string
	ProfileSkills []string
	Skills        []string
	Languages     []string
	RoutingStatus []string
	Presence      []string
}

// GetRoutingQueueUsers calls the GET /api/v2/routing/queues/{queueId}/users endpoint.
// DEPRECATED: use GET /routing/queues/{queueId}/members.  Get the members of this queue.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetRoutingQueueUsers(
	ctx context.Context,
	c *client.Client,
	queueId string,
	opts *GetRoutingQueueUsersOptions,
) (*QueueMemberEntityListingV1, error) {
	path := "/api/v2/routing/queues/{queueId}/users"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.Joined != nil {
			query.Set("joined", fmt.Sprint(*opts.Joined))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.ProfileSkills {
			if v != "" {
				query.Add("profileSkills", v)
			}
		}
		for _, v := range opts.Skills {
			if v != "" {
				query.Add("skills", v)
			}
		}
		for _, v := range opts.Languages {
			if v != "" {
				query.Add("languages", v)
			}
		}
		for _, v := range opts.RoutingStatus {
			if v != "" {
				query.Add("routingStatus", v)
			}
		}
		for _, v := range opts.Presence {
			if v != "" {
				query.Add("presence", v)
			}
		}
	}
	var out *QueueMemberEntityListingV1
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingQueueUsersAllPages fetches all pages from GetRoutingQueueUsers and concatenates Entities into a single *QueueMemberEntityListingV1.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetRoutingQueueUsersAllPages(
	ctx context.Context,
	c *client.Client,
	queueId string,
	opts *GetRoutingQueueUsersOptions,
) (*QueueMemberEntityListingV1, error) {
	var reqOpts GetRoutingQueueUsersOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRoutingQueueUsers(
		ctx,
		c,
		queueId,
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

		nextPage, err := GetRoutingQueueUsers(
			ctx,
			c,
			queueId,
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

type GetRoutingQueueWrapupcodesOptions struct {
	PageSize   *int
	PageNumber *int
	Name       *string
}

// GetRoutingQueueWrapupcodes calls the GET /api/v2/routing/queues/{queueId}/wrapupcodes endpoint.
// Get the wrap-up codes for a queue
func GetRoutingQueueWrapupcodes(
	ctx context.Context,
	c *client.Client,
	queueId string,
	opts *GetRoutingQueueWrapupcodesOptions,
) (*WrapupCodeEntityListing, error) {
	path := "/api/v2/routing/queues/{queueId}/wrapupcodes"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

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
	}
	var out *WrapupCodeEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingQueueWrapupcodesAllPages fetches all pages from GetRoutingQueueWrapupcodes and concatenates Entities into a single *WrapupCodeEntityListing.
func GetRoutingQueueWrapupcodesAllPages(
	ctx context.Context,
	c *client.Client,
	queueId string,
	opts *GetRoutingQueueWrapupcodesOptions,
) (*WrapupCodeEntityListing, error) {
	var reqOpts GetRoutingQueueWrapupcodesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRoutingQueueWrapupcodes(
		ctx,
		c,
		queueId,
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

		nextPage, err := GetRoutingQueueWrapupcodes(
			ctx,
			c,
			queueId,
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

type GetRoutingQueuesOptions struct {
	PageNumber              *int
	PageSize                *int
	SortOrder               *string
	Name                    *string
	Id                      []string
	DivisionId              []string
	PeerId                  []string
	CannedResponseLibraryId *string
	HasPeer                 *bool
	Expand                  []string
}

// GetRoutingQueues calls the GET /api/v2/routing/queues endpoint.
// Get list of queues.
func GetRoutingQueues(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingQueuesOptions,
) (*QueueEntityListing, error) {
	path := "/api/v2/routing/queues"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
		for _, v := range opts.PeerId {
			if v != "" {
				query.Add("peerId", v)
			}
		}
		if opts.CannedResponseLibraryId != nil {
			query.Set("cannedResponseLibraryId", *opts.CannedResponseLibraryId)
		}
		if opts.HasPeer != nil {
			query.Set("hasPeer", fmt.Sprint(*opts.HasPeer))
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *QueueEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingQueuesAllPages fetches all pages from GetRoutingQueues and concatenates Entities into a single *QueueEntityListing.
func GetRoutingQueuesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingQueuesOptions,
) (*QueueEntityListing, error) {
	var reqOpts GetRoutingQueuesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRoutingQueues(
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

		nextPage, err := GetRoutingQueues(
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

type GetRoutingQueuesDivisionviewsOptions struct {
	PageSize   *int
	PageNumber *int
	SortBy     *string
	SortOrder  *string
	Name       *string
	Id         []string
	DivisionId []string
}

// GetRoutingQueuesDivisionviews calls the GET /api/v2/routing/queues/divisionviews endpoint.
// Get a paged listing of simplified queue objects, filterable by name, queue ID(s), or division ID(s).
func GetRoutingQueuesDivisionviews(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingQueuesDivisionviewsOptions,
) (*QueueEntityListing, error) {
	path := "/api/v2/routing/queues/divisionviews"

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
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *QueueEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingQueuesDivisionviewsAllPages fetches all pages from GetRoutingQueuesDivisionviews and concatenates Entities into a single *QueueEntityListing.
func GetRoutingQueuesDivisionviewsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingQueuesDivisionviewsOptions,
) (*QueueEntityListing, error) {
	var reqOpts GetRoutingQueuesDivisionviewsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRoutingQueuesDivisionviews(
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

		nextPage, err := GetRoutingQueuesDivisionviews(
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

type GetRoutingQueuesDivisionviewsAllOptions struct {
	PageSize   *int
	PageNumber *int
	SortOrder  *string
}

// GetRoutingQueuesDivisionviewsAll calls the GET /api/v2/routing/queues/divisionviews/all endpoint.
// Get a paged listing of simplified queue objects, sorted by name.  Can be used to get a digest of all queues in an organization.
func GetRoutingQueuesDivisionviewsAll(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingQueuesDivisionviewsAllOptions,
) (*QueueEntityListing, error) {
	path := "/api/v2/routing/queues/divisionviews/all"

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
	}
	var out *QueueEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingQueuesDivisionviewsAllAllPages fetches all pages from GetRoutingQueuesDivisionviewsAll and concatenates Entities into a single *QueueEntityListing.
func GetRoutingQueuesDivisionviewsAllAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingQueuesDivisionviewsAllOptions,
) (*QueueEntityListing, error) {
	var reqOpts GetRoutingQueuesDivisionviewsAllOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRoutingQueuesDivisionviewsAll(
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

		nextPage, err := GetRoutingQueuesDivisionviewsAll(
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

type GetRoutingQueuesMeOptions struct {
	PageNumber *int
	PageSize   *int
	Joined     *bool
	SortOrder  *string
}

// GetRoutingQueuesMe calls the GET /api/v2/routing/queues/me endpoint.
// Get a paged listing of queues the user is a member of.
func GetRoutingQueuesMe(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingQueuesMeOptions,
) (*UserQueueEntityListing, error) {
	path := "/api/v2/routing/queues/me"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Joined != nil {
			query.Set("joined", fmt.Sprint(*opts.Joined))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *UserQueueEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingQueuesMeAllPages fetches all pages from GetRoutingQueuesMe and concatenates Entities into a single *UserQueueEntityListing.
func GetRoutingQueuesMeAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingQueuesMeOptions,
) (*UserQueueEntityListing, error) {
	var reqOpts GetRoutingQueuesMeOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRoutingQueuesMe(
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

		nextPage, err := GetRoutingQueuesMe(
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

// GetRoutingSettings calls the GET /api/v2/routing/settings endpoint.
// Get an organization's routing settings
func GetRoutingSettings(
	ctx context.Context,
	c *client.Client,
) (*RoutingSettings, error) {
	path := "/api/v2/routing/settings"

	query := url.Values{}
	var out *RoutingSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingSettingsContactcenter calls the GET /api/v2/routing/settings/contactcenter endpoint.
// Get Contact Center Settings
func GetRoutingSettingsContactcenter(
	ctx context.Context,
	c *client.Client,
) (*ContactCenterSettings, error) {
	path := "/api/v2/routing/settings/contactcenter"

	query := url.Values{}
	var out *ContactCenterSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingSettingsTranscription calls the GET /api/v2/routing/settings/transcription endpoint.
// Get Transcription Settings
func GetRoutingSettingsTranscription(
	ctx context.Context,
	c *client.Client,
) (*TranscriptionSettings, error) {
	path := "/api/v2/routing/settings/transcription"

	query := url.Values{}
	var out *TranscriptionSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingSkill calls the GET /api/v2/routing/skills/{skillId} endpoint.
// Get Routing Skill
func GetRoutingSkill(
	ctx context.Context,
	c *client.Client,
	skillId string,
) (*RoutingSkill, error) {
	path := "/api/v2/routing/skills/{skillId}"
	path = strings.ReplaceAll(path, "{"+"skillId"+"}", url.PathEscape(fmt.Sprint(skillId)))

	query := url.Values{}
	var out *RoutingSkill
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingSkillexpressionOptions struct {
	IncludeArchived *bool
	Format          *string
}

// GetRoutingSkillexpression calls the GET /api/v2/routing/skillexpressions/{expressionId} endpoint.
// Get a skill expression by ID
func GetRoutingSkillexpression(
	ctx context.Context,
	c *client.Client,
	expressionId string,
	opts *GetRoutingSkillexpressionOptions,
) (*SkillExpression, error) {
	path := "/api/v2/routing/skillexpressions/{expressionId}"
	path = strings.ReplaceAll(path, "{"+"expressionId"+"}", url.PathEscape(fmt.Sprint(expressionId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeArchived != nil {
			query.Set("includeArchived", fmt.Sprint(*opts.IncludeArchived))
		}
		if opts.Format != nil {
			query.Set("format", *opts.Format)
		}
	}
	var out *SkillExpression
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingSkillexpressionsOptions struct {
	Format          *string
	IncludeArchived *bool
	Id              []string
}

// GetRoutingSkillexpressions calls the GET /api/v2/routing/skillexpressions endpoint.
// Get skill expressions
func GetRoutingSkillexpressions(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingSkillexpressionsOptions,
) (*SkillExpressionEntityListing, error) {
	path := "/api/v2/routing/skillexpressions"

	query := url.Values{}
	if opts != nil {
		if opts.Format != nil {
			query.Set("format", *opts.Format)
		}
		if opts.IncludeArchived != nil {
			query.Set("includeArchived", fmt.Sprint(*opts.IncludeArchived))
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
	}
	var out *SkillExpressionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingSkillexpressionsQueueQueueIdOptions struct {
	Format          *string
	IncludeArchived *bool
}

// GetRoutingSkillexpressionsQueueQueueId calls the GET /api/v2/routing/skillexpressions/queue/{queueId} endpoint.
// Get skill expressions associated with a queue
func GetRoutingSkillexpressionsQueueQueueId(
	ctx context.Context,
	c *client.Client,
	queueId string,
	opts *GetRoutingSkillexpressionsQueueQueueIdOptions,
) (*SkillExpressionEntityListing, error) {
	path := "/api/v2/routing/skillexpressions/queue/{queueId}"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	if opts != nil {
		if opts.Format != nil {
			query.Set("format", *opts.Format)
		}
		if opts.IncludeArchived != nil {
			query.Set("includeArchived", fmt.Sprint(*opts.IncludeArchived))
		}
	}
	var out *SkillExpressionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingSkillgroup calls the GET /api/v2/routing/skillgroups/{skillGroupId} endpoint.
// Get skill group
func GetRoutingSkillgroup(
	ctx context.Context,
	c *client.Client,
	skillGroupId string,
) (*SkillGroup, error) {
	path := "/api/v2/routing/skillgroups/{skillGroupId}"
	path = strings.ReplaceAll(path, "{"+"skillGroupId"+"}", url.PathEscape(fmt.Sprint(skillGroupId)))

	query := url.Values{}
	var out *SkillGroup
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingSkillgroupMembersOptions struct {
	PageSize *int
	After    *string
	Before   *string
	Expand   *string
}

// GetRoutingSkillgroupMembers calls the GET /api/v2/routing/skillgroups/{skillGroupId}/members endpoint.
// Get skill group members
func GetRoutingSkillgroupMembers(
	ctx context.Context,
	c *client.Client,
	skillGroupId string,
	opts *GetRoutingSkillgroupMembersOptions,
) (*SkillGroupMemberEntityListing, error) {
	path := "/api/v2/routing/skillgroups/{skillGroupId}/members"
	path = strings.ReplaceAll(path, "{"+"skillGroupId"+"}", url.PathEscape(fmt.Sprint(skillGroupId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.Before != nil {
			query.Set("before", *opts.Before)
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *SkillGroupMemberEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingSkillgroupMembersDivisionsOptions struct {
	Expand *string
}

// GetRoutingSkillgroupMembersDivisions calls the GET /api/v2/routing/skillgroups/{skillGroupId}/members/divisions endpoint.
// Get list of member divisions for this skill group.
func GetRoutingSkillgroupMembersDivisions(
	ctx context.Context,
	c *client.Client,
	skillGroupId string,
	opts *GetRoutingSkillgroupMembersDivisionsOptions,
) (*SkillGroupMemberDivisionList, error) {
	path := "/api/v2/routing/skillgroups/{skillGroupId}/members/divisions"
	path = strings.ReplaceAll(path, "{"+"skillGroupId"+"}", url.PathEscape(fmt.Sprint(skillGroupId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *SkillGroupMemberDivisionList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingSkillgroupsOptions struct {
	PageSize *int
	Name     *string
	After    *string
	Before   *string
}

// GetRoutingSkillgroups calls the GET /api/v2/routing/skillgroups endpoint.
// Get skill group listing
func GetRoutingSkillgroups(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingSkillgroupsOptions,
) (*SkillGroupEntityListing, error) {
	path := "/api/v2/routing/skillgroups"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.Before != nil {
			query.Set("before", *opts.Before)
		}
	}
	var out *SkillGroupEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingSkillsOptions struct {
	PageSize   *int
	PageNumber *int
	Name       *string
	Id         []string
}

// GetRoutingSkills calls the GET /api/v2/routing/skills endpoint.
// Get the list of routing skills. View permission enforcement only applies to skills assigned to a division.
func GetRoutingSkills(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingSkillsOptions,
) (*SkillEntityListing, error) {
	path := "/api/v2/routing/skills"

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
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
	}
	var out *SkillEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingSkillsAllPages fetches all pages from GetRoutingSkills and concatenates Entities into a single *SkillEntityListing.
func GetRoutingSkillsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingSkillsOptions,
) (*SkillEntityListing, error) {
	var reqOpts GetRoutingSkillsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRoutingSkills(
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

		nextPage, err := GetRoutingSkills(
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

// GetRoutingSmsAddress calls the GET /api/v2/routing/sms/addresses/{addressId} endpoint.
// Get an Address by Id for SMS
func GetRoutingSmsAddress(
	ctx context.Context,
	c *client.Client,
	addressId string,
) (*SmsAddress, error) {
	path := "/api/v2/routing/sms/addresses/{addressId}"
	path = strings.ReplaceAll(path, "{"+"addressId"+"}", url.PathEscape(fmt.Sprint(addressId)))

	query := url.Values{}
	var out *SmsAddress
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingSmsAddressesOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetRoutingSmsAddresses calls the GET /api/v2/routing/sms/addresses endpoint.
// Get a list of Addresses for SMS
func GetRoutingSmsAddresses(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingSmsAddressesOptions,
) (*SmsAddressEntityListing, error) {
	path := "/api/v2/routing/sms/addresses"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *SmsAddressEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingSmsAddressesAllPages fetches all pages from GetRoutingSmsAddresses and concatenates Entities into a single *SmsAddressEntityListing.
func GetRoutingSmsAddressesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingSmsAddressesOptions,
) (*SmsAddressEntityListing, error) {
	var reqOpts GetRoutingSmsAddressesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRoutingSmsAddresses(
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

		nextPage, err := GetRoutingSmsAddresses(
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

type GetRoutingSmsAvailablephonenumbersOptions struct {
	Region             *string
	City               *string
	AreaCode           *string
	Pattern            *string
	AddressRequirement *string
}

// GetRoutingSmsAvailablephonenumbers calls the GET /api/v2/routing/sms/availablephonenumbers endpoint.
// Get a list of available phone numbers for SMS provisioning.
//
// This request will return up to 30 random phone numbers matching the criteria specified.  To get additional phone numbers repeat the request.
func GetRoutingSmsAvailablephonenumbers(
	ctx context.Context,
	c *client.Client,
	countryCode string,
	phoneNumberType string,
	opts *GetRoutingSmsAvailablephonenumbersOptions,
) (*SMSAvailablePhoneNumberEntityListing, error) {
	path := "/api/v2/routing/sms/availablephonenumbers"

	query := url.Values{}
	if countryCode != "" {
		query.Set("countryCode", countryCode)
	}
	if phoneNumberType != "" {
		query.Set("phoneNumberType", phoneNumberType)
	}
	if opts != nil {
		if opts.Region != nil {
			query.Set("region", *opts.Region)
		}
		if opts.City != nil {
			query.Set("city", *opts.City)
		}
		if opts.AreaCode != nil {
			query.Set("areaCode", *opts.AreaCode)
		}
		if opts.Pattern != nil {
			query.Set("pattern", *opts.Pattern)
		}
		if opts.AddressRequirement != nil {
			query.Set("addressRequirement", *opts.AddressRequirement)
		}
	}
	var out *SMSAvailablePhoneNumberEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingSmsIdentityresolutionPhonenumber calls the GET /api/v2/routing/sms/identityresolution/phonenumbers/{addressId} endpoint.
// Get a SMS identity resolution settings.
func GetRoutingSmsIdentityresolutionPhonenumber(
	ctx context.Context,
	c *client.Client,
	addressId string,
) (*SmsIdentityResolutionConfig, error) {
	path := "/api/v2/routing/sms/identityresolution/phonenumbers/{addressId}"
	path = strings.ReplaceAll(path, "{"+"addressId"+"}", url.PathEscape(fmt.Sprint(addressId)))

	query := url.Values{}
	var out *SmsIdentityResolutionConfig
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingSmsPhonenumberOptions struct {
	Expand *string
}

// GetRoutingSmsPhonenumber calls the GET /api/v2/routing/sms/phonenumbers/{phoneNumberId} endpoint.
// Get a phone number provisioned for SMS.
//
// When no supported content profile is explicitly set on an MMS-capable phone number, the system uses the "SMS Default" profile. This default profile allows all media types (*/*) for inbound messages and specific image types (image/gif, image/jpeg, image/png) for outbound messages. The "SMS Default" profile does not have an ID and cannot be modified. To customize media filtering, create and assign a custom supported content profile using the PATCH endpoint.
func GetRoutingSmsPhonenumber(
	ctx context.Context,
	c *client.Client,
	phoneNumberId string,
	opts *GetRoutingSmsPhonenumberOptions,
) (*SmsPhoneNumber, error) {
	path := "/api/v2/routing/sms/phonenumbers/{phoneNumberId}"
	path = strings.ReplaceAll(path, "{"+"phoneNumberId"+"}", url.PathEscape(fmt.Sprint(phoneNumberId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *SmsPhoneNumber
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingSmsPhonenumbersOptions struct {
	PhoneNumber        *string
	PhoneNumberType    []string
	PhoneNumberStatus  []string
	CountryCode        []string
	PageSize           *int
	PageNumber         *int
	SortBy             *string
	SortOrder          *string
	Language           *string
	IntegrationId      *string
	SupportedContentId *string
	Expand             []string
}

// GetRoutingSmsPhonenumbers calls the GET /api/v2/routing/sms/phonenumbers endpoint.
// Get a list of provisioned phone numbers.
//
// When no supported content profile is explicitly set, the system uses the "SMS Default" profile. This default profile allows all media types (*/*) for inbound messages and specific image types (image/gif, image/jpeg, image/png) for outbound messages. The "SMS Default" profile does not have an ID and cannot be modified. To customize media filtering, create and assign a custom supported content profile.
func GetRoutingSmsPhonenumbers(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingSmsPhonenumbersOptions,
) (*SmsPhoneNumberEntityListing, error) {
	path := "/api/v2/routing/sms/phonenumbers"

	query := url.Values{}
	if opts != nil {
		if opts.PhoneNumber != nil {
			query.Set("phoneNumber", *opts.PhoneNumber)
		}
		for _, v := range opts.PhoneNumberType {
			if v != "" {
				query.Add("phoneNumberType", v)
			}
		}
		for _, v := range opts.PhoneNumberStatus {
			if v != "" {
				query.Add("phoneNumberStatus", v)
			}
		}
		for _, v := range opts.CountryCode {
			if v != "" {
				query.Add("countryCode", v)
			}
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.Language != nil {
			query.Set("language", *opts.Language)
		}
		if opts.IntegrationId != nil {
			query.Set("integration.id", *opts.IntegrationId)
		}
		if opts.SupportedContentId != nil {
			query.Set("supportedContent.id", *opts.SupportedContentId)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *SmsPhoneNumberEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingSmsPhonenumbersAllPages fetches all pages from GetRoutingSmsPhonenumbers and concatenates Entities into a single *SmsPhoneNumberEntityListing.
func GetRoutingSmsPhonenumbersAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingSmsPhonenumbersOptions,
) (*SmsPhoneNumberEntityListing, error) {
	var reqOpts GetRoutingSmsPhonenumbersOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRoutingSmsPhonenumbers(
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

		nextPage, err := GetRoutingSmsPhonenumbers(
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

// GetRoutingUserDirectroutingbackupSettings calls the GET /api/v2/routing/users/{userId}/directroutingbackup/settings endpoint.
// Get the user's Direct Routing Backup settings.
func GetRoutingUserDirectroutingbackupSettings(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*AgentDirectRoutingBackupSettings, error) {
	path := "/api/v2/routing/users/{userId}/directroutingbackup/settings"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *AgentDirectRoutingBackupSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingUserUtilization calls the GET /api/v2/routing/users/{userId}/utilization endpoint.
// Get the user's max utilization settings.  If not configured, the organization-wide default is returned.
func GetRoutingUserUtilization(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*AgentMaxUtilizationResponse, error) {
	path := "/api/v2/routing/users/{userId}/utilization"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *AgentMaxUtilizationResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingUtilization calls the GET /api/v2/routing/utilization endpoint.
// Get the organization-wide max utilization settings.
func GetRoutingUtilization(
	ctx context.Context,
	c *client.Client,
) (*UtilizationResponse, error) {
	path := "/api/v2/routing/utilization"

	query := url.Values{}
	var out *UtilizationResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingUtilizationLabel calls the GET /api/v2/routing/utilization/labels/{labelId} endpoint.
// Get details about this utilization label
func GetRoutingUtilizationLabel(
	ctx context.Context,
	c *client.Client,
	labelId string,
) (*UtilizationLabel, error) {
	path := "/api/v2/routing/utilization/labels/{labelId}"
	path = strings.ReplaceAll(path, "{"+"labelId"+"}", url.PathEscape(fmt.Sprint(labelId)))

	query := url.Values{}
	var out *UtilizationLabel
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingUtilizationLabelAgents calls the GET /api/v2/routing/utilization/labels/{labelId}/agents endpoint.
// Get list of agent ids associated with a utilization label
func GetRoutingUtilizationLabelAgents(
	ctx context.Context,
	c *client.Client,
	labelId string,
) ([]map[string]any, error) {
	path := "/api/v2/routing/utilization/labels/{labelId}/agents"
	path = strings.ReplaceAll(path, "{"+"labelId"+"}", url.PathEscape(fmt.Sprint(labelId)))

	query := url.Values{}
	var out []map[string]any
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingUtilizationLabelsOptions struct {
	PageSize   *int
	PageNumber *int
	SortOrder  *string
	Name       *string
}

// GetRoutingUtilizationLabels calls the GET /api/v2/routing/utilization/labels endpoint.
// Get list of utilization labels
func GetRoutingUtilizationLabels(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingUtilizationLabelsOptions,
) (*UtilizationLabelEntityListing, error) {
	path := "/api/v2/routing/utilization/labels"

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
	var out *UtilizationLabelEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingUtilizationLabelsAllPages fetches all pages from GetRoutingUtilizationLabels and concatenates Entities into a single *UtilizationLabelEntityListing.
func GetRoutingUtilizationLabelsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingUtilizationLabelsOptions,
) (*UtilizationLabelEntityListing, error) {
	var reqOpts GetRoutingUtilizationLabelsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRoutingUtilizationLabels(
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

		nextPage, err := GetRoutingUtilizationLabels(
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

// GetRoutingWrapupcode calls the GET /api/v2/routing/wrapupcodes/{codeId} endpoint.
// Get details about this wrap-up code.
func GetRoutingWrapupcode(
	ctx context.Context,
	c *client.Client,
	codeId string,
) (*WrapupCode, error) {
	path := "/api/v2/routing/wrapupcodes/{codeId}"
	path = strings.ReplaceAll(path, "{"+"codeId"+"}", url.PathEscape(fmt.Sprint(codeId)))

	query := url.Values{}
	var out *WrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingWrapupcodesOptions struct {
	PageSize   *int
	PageNumber *int
	SortBy     *string
	SortOrder  *string
	Name       *string
	Id         []string
	DivisionId []string
}

// GetRoutingWrapupcodes calls the GET /api/v2/routing/wrapupcodes endpoint.
// Get list of wrapup codes.
func GetRoutingWrapupcodes(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingWrapupcodesOptions,
) (*WrapupCodeEntityListing, error) {
	path := "/api/v2/routing/wrapupcodes"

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
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *WrapupCodeEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingWrapupcodesAllPages fetches all pages from GetRoutingWrapupcodes and concatenates Entities into a single *WrapupCodeEntityListing.
func GetRoutingWrapupcodesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingWrapupcodesOptions,
) (*WrapupCodeEntityListing, error) {
	var reqOpts GetRoutingWrapupcodesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRoutingWrapupcodes(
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

		nextPage, err := GetRoutingWrapupcodes(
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

// GetRoutingWrapupcodesDivisionview calls the GET /api/v2/routing/wrapupcodes/divisionviews/{codeId} endpoint.
// Get a simplified wrap-up code.
func GetRoutingWrapupcodesDivisionview(
	ctx context.Context,
	c *client.Client,
	codeId string,
) (*WrapupCode, error) {
	path := "/api/v2/routing/wrapupcodes/divisionviews/{codeId}"
	path = strings.ReplaceAll(path, "{"+"codeId"+"}", url.PathEscape(fmt.Sprint(codeId)))

	query := url.Values{}
	var out *WrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetRoutingWrapupcodesDivisionviewsOptions struct {
	PageSize     *int
	PageNumber   *int
	Name         *string
	Id           []string
	DivisionId   []string
	IncludeState *string
}

// GetRoutingWrapupcodesDivisionviews calls the GET /api/v2/routing/wrapupcodes/divisionviews endpoint.
// Get a paged listing of simplified wrapup code objects, filterable by name, wrapup code ID(s), or division ID(s).
//
// Specifying both name and ID parameters is not supported.
func GetRoutingWrapupcodesDivisionviews(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingWrapupcodesDivisionviewsOptions,
) (*WrapupCodeEntityListing, error) {
	path := "/api/v2/routing/wrapupcodes/divisionviews"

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
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
		if opts.IncludeState != nil {
			query.Set("includeState", *opts.IncludeState)
		}
	}
	var out *WrapupCodeEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingWrapupcodesDivisionviewsAllPages fetches all pages from GetRoutingWrapupcodesDivisionviews and concatenates Entities into a single *WrapupCodeEntityListing.
func GetRoutingWrapupcodesDivisionviewsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetRoutingWrapupcodesDivisionviewsOptions,
) (*WrapupCodeEntityListing, error) {
	var reqOpts GetRoutingWrapupcodesDivisionviewsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetRoutingWrapupcodesDivisionviews(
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

		nextPage, err := GetRoutingWrapupcodesDivisionviews(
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

type GetUserQueuesOptions struct {
	PageSize   *int
	PageNumber *int
	Joined     *bool
	DivisionId []string
}

// GetUserQueues calls the GET /api/v2/users/{userId}/queues endpoint.
// Get queues for user
func GetUserQueues(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetUserQueuesOptions,
) (*UserQueueEntityListing, error) {
	path := "/api/v2/users/{userId}/queues"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Joined != nil {
			query.Set("joined", fmt.Sprint(*opts.Joined))
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *UserQueueEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserQueuesAllPages fetches all pages from GetUserQueues and concatenates Entities into a single *UserQueueEntityListing.
func GetUserQueuesAllPages(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetUserQueuesOptions,
) (*UserQueueEntityListing, error) {
	var reqOpts GetUserQueuesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetUserQueues(
		ctx,
		c,
		userId,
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

		nextPage, err := GetUserQueues(
			ctx,
			c,
			userId,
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

type GetUserSkillgroupsOptions struct {
	PageSize *int
	After    *string
	Before   *string
}

// GetUserSkillgroups calls the GET /api/v2/users/{userId}/skillgroups endpoint.
// Get skill groups for a user
func GetUserSkillgroups(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetUserSkillgroupsOptions,
) (*UserSkillGroupEntityListing, error) {
	path := "/api/v2/users/{userId}/skillgroups"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.Before != nil {
			query.Set("before", *opts.Before)
		}
	}
	var out *UserSkillGroupEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchRoutingConversation calls the PATCH /api/v2/routing/conversations/{conversationId} endpoint.
// Update attributes of an in-queue conversation
//
// Returns an object indicating the updated values of all settable attributes. Supported attributes: skillIds, skillExpression, languageId, and priority.
func PatchRoutingConversation(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *RoutingConversationAttributesRequest,
) (*RoutingConversationAttributesResponse, error) {
	path := "/api/v2/routing/conversations/{conversationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *RoutingConversationAttributesResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchRoutingEmailDomain calls the PATCH /api/v2/routing/email/domains/{domainId} endpoint.
// Update domain settings
func PatchRoutingEmailDomain(
	ctx context.Context,
	c *client.Client,
	domainId string,
	body *InboundDomainPatchRequest,
) (*InboundDomain, error) {
	path := "/api/v2/routing/email/domains/{domainId}"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	var out *InboundDomain
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchRoutingEmailDomainValidate calls the PATCH /api/v2/routing/email/domains/{domainId}/validate endpoint.
// Validate domain settings
func PatchRoutingEmailDomainValidate(
	ctx context.Context,
	c *client.Client,
	domainId string,
	body *InboundDomainPatchRequest,
) (*InboundDomain, error) {
	path := "/api/v2/routing/email/domains/{domainId}/validate"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	var out *InboundDomain
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchRoutingEmailOutboundDomain calls the PATCH /api/v2/routing/email/outbound/domains/{domainId} endpoint.
// Update configurable settings for an email domain, such as changing the sending method (e.g., to or from SMTP).
func PatchRoutingEmailOutboundDomain(
	ctx context.Context,
	c *client.Client,
	domainId string,
	body *OutboundDomainPatchRequest,
) (*OutboundDomain, error) {
	path := "/api/v2/routing/email/outbound/domains/{domainId}"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	var out *OutboundDomain
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchRoutingEmailSettingEmailSettingId calls the PATCH /api/v2/routing/email/setting/{emailSettingId} endpoint.
// Update an email setting. Modifies the settings for email setting
func PatchRoutingEmailSettingEmailSettingId(
	ctx context.Context,
	c *client.Client,
	emailSettingId string,
	body *EmailSetting,
) (*EmailSetting, error) {
	path := "/api/v2/routing/email/setting/{emailSettingId}"
	path = strings.ReplaceAll(path, "{"+"emailSettingId"+"}", url.PathEscape(fmt.Sprint(emailSettingId)))

	query := url.Values{}
	var out *EmailSetting
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchRoutingPredictor calls the PATCH /api/v2/routing/predictors/{predictorId} endpoint.
// Update single predictor.
func PatchRoutingPredictor(
	ctx context.Context,
	c *client.Client,
	predictorId string,
	body *PatchPredictorRequest,
) (*Predictor, error) {
	path := "/api/v2/routing/predictors/{predictorId}"
	path = strings.ReplaceAll(path, "{"+"predictorId"+"}", url.PathEscape(fmt.Sprint(predictorId)))

	query := url.Values{}
	var out *Predictor
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchRoutingPredictorsKeyperformanceindicator calls the PATCH /api/v2/routing/predictors/keyperformanceindicators/{kpiId} endpoint.
// Update a custom Key Performance Indicator.
func PatchRoutingPredictorsKeyperformanceindicator(
	ctx context.Context,
	c *client.Client,
	kpiId string,
	body *UpdateKpiRequest,
) (*KeyPerformanceIndicator, error) {
	path := "/api/v2/routing/predictors/keyperformanceindicators/{kpiId}"
	path = strings.ReplaceAll(path, "{"+"kpiId"+"}", url.PathEscape(fmt.Sprint(kpiId)))

	query := url.Values{}
	var out *KeyPerformanceIndicator
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchRoutingQueueMember calls the PATCH /api/v2/routing/queues/{queueId}/members/{memberId} endpoint.
// Update the ring number OR joined status for a queue member.
func PatchRoutingQueueMember(
	ctx context.Context,
	c *client.Client,
	queueId string,
	memberId string,
	body *QueueMember,
) error {
	path := "/api/v2/routing/queues/{queueId}/members/{memberId}"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))
	path = strings.ReplaceAll(path, "{"+"memberId"+"}", url.PathEscape(fmt.Sprint(memberId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchRoutingQueueMembers calls the PATCH /api/v2/routing/queues/{queueId}/members endpoint.
// Join or unjoin a set of up to 100 users for a queue
//
// Users can only be joined to queues where they have membership. Non-member user-queue pairs in the request will be disregarded. Note: This operation is processed asynchronously and the response data may not reflect the final state. Changes may take time to propagate. Query the GET endpoint after a delay to retrieve the current membership status.
func PatchRoutingQueueMembers(
	ctx context.Context,
	c *client.Client,
	queueId string,
	body []*QueueMember,
) (*QueueMemberEntityListing, error) {
	path := "/api/v2/routing/queues/{queueId}/members"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	var out *QueueMemberEntityListing
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchRoutingQueueUser calls the PATCH /api/v2/routing/queues/{queueId}/users/{memberId} endpoint.
// DEPRECATED: use PATCH /routing/queues/{queueId}/members/{memberId}.  Update the ring number OR joined status for a User in a Queue.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PatchRoutingQueueUser(
	ctx context.Context,
	c *client.Client,
	queueId string,
	memberId string,
	body *QueueMember,
) error {
	path := "/api/v2/routing/queues/{queueId}/users/{memberId}"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))
	path = strings.ReplaceAll(path, "{"+"memberId"+"}", url.PathEscape(fmt.Sprint(memberId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchRoutingQueueUsers calls the PATCH /api/v2/routing/queues/{queueId}/users endpoint.
// DEPRECATED: use PATCH /routing/queues/{queueId}/members.  Join or unjoin a set of users for a queue.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PatchRoutingQueueUsers(
	ctx context.Context,
	c *client.Client,
	queueId string,
	body []*QueueMember,
) (*QueueMemberEntityListingV1, error) {
	path := "/api/v2/routing/queues/{queueId}/users"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	var out *QueueMemberEntityListingV1
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchRoutingSettingsContactcenter calls the PATCH /api/v2/routing/settings/contactcenter endpoint.
// Update Contact Center Settings
func PatchRoutingSettingsContactcenter(
	ctx context.Context,
	c *client.Client,
	body *ContactCenterSettings,
) error {
	path := "/api/v2/routing/settings/contactcenter"

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchRoutingSettingsTranscription calls the PATCH /api/v2/routing/settings/transcription endpoint.
// Patch Transcription Settings
func PatchRoutingSettingsTranscription(
	ctx context.Context,
	c *client.Client,
	body *TranscriptionSettings,
) (*TranscriptionSettings, error) {
	path := "/api/v2/routing/settings/transcription"

	query := url.Values{}
	var out *TranscriptionSettings
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchRoutingSkill calls the PATCH /api/v2/routing/skills/{skillId} endpoint.
// Update Routing Skill Division
func PatchRoutingSkill(
	ctx context.Context,
	c *client.Client,
	skillId string,
	body *UpdateSkillDivisionRequest,
) (*RoutingSkill, error) {
	path := "/api/v2/routing/skills/{skillId}"
	path = strings.ReplaceAll(path, "{"+"skillId"+"}", url.PathEscape(fmt.Sprint(skillId)))

	query := url.Values{}
	var out *RoutingSkill
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchRoutingSkillgroup calls the PATCH /api/v2/routing/skillgroups/{skillGroupId} endpoint.
// Update skill group definition
func PatchRoutingSkillgroup(
	ctx context.Context,
	c *client.Client,
	skillGroupId string,
	body *SkillGroup,
) (*SkillGroup, error) {
	path := "/api/v2/routing/skillgroups/{skillGroupId}"
	path = strings.ReplaceAll(path, "{"+"skillGroupId"+"}", url.PathEscape(fmt.Sprint(skillGroupId)))

	query := url.Values{}
	var out *SkillGroup
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchRoutingSmsPhonenumber calls the PATCH /api/v2/routing/sms/phonenumbers/{phoneNumberId} endpoint.
// Update a phone number provisioned for SMS.
//
// Use this endpoint to assign a custom supported content profile to an MMS-capable phone number. If no supported content profile is set, the phone number uses the "SMS Default" profile, which allows all media types (*/*) for inbound messages and specific image types (image/gif, image/jpeg, image/png) for outbound messages. To customize media filtering, provide a supported content profile ID in the request body.
func PatchRoutingSmsPhonenumber(
	ctx context.Context,
	c *client.Client,
	phoneNumberId string,
	body *SmsPhoneNumberPatchRequest,
) (*SmsPhoneNumber, error) {
	path := "/api/v2/routing/sms/phonenumbers/{phoneNumberId}"
	path = strings.ReplaceAll(path, "{"+"phoneNumberId"+"}", url.PathEscape(fmt.Sprint(phoneNumberId)))

	query := url.Values{}
	var out *SmsPhoneNumber
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchUserQueue calls the PATCH /api/v2/users/{userId}/queues/{queueId} endpoint.
// Join or unjoin a queue for a user
func PatchUserQueue(
	ctx context.Context,
	c *client.Client,
	queueId string,
	userId string,
	body *UserQueue,
) (*UserQueue, error) {
	path := "/api/v2/users/{userId}/queues/{queueId}"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *UserQueue
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PatchUserQueuesOptions struct {
	DivisionId []string
}

// PatchUserQueues calls the PATCH /api/v2/users/{userId}/queues endpoint.
// Join or unjoin a set of queues for a user
//
// Users can only be joined to queues where they have membership. Non-member user-queue pairs in the request will be disregarded. Note: This operation is processed asynchronously and the response data may not reflect the final state. Changes may take time to propagate. Query the GET endpoint after a delay to retrieve the current membership status.
func PatchUserQueues(
	ctx context.Context,
	c *client.Client,
	userId string,
	body []*UserQueue,
	opts *PatchUserQueuesOptions,
) (*UserQueueEntityListing, error) {
	path := "/api/v2/users/{userId}/queues"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *UserQueueEntityListing
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingAssessments calls the POST /api/v2/routing/assessments endpoint.
// Create a benefit assessment.
func PostRoutingAssessments(
	ctx context.Context,
	c *client.Client,
	body *CreateBenefitAssessmentRequest,
) (*BenefitAssessment, error) {
	path := "/api/v2/routing/assessments"

	query := url.Values{}
	var out *BenefitAssessment
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingAssessmentsJobs calls the POST /api/v2/routing/assessments/jobs endpoint.
// Create a benefit assessment job.
//
// Queues with Benefit Assessment results less than 7 days old are skipped. If every queue in the requested divisions has recent results, the request is rejected.
func PostRoutingAssessmentsJobs(
	ctx context.Context,
	c *client.Client,
	body *CreateBenefitAssessmentJobRequest,
) (*BenefitAssessmentJob, error) {
	path := "/api/v2/routing/assessments/jobs"

	query := url.Values{}
	var out *BenefitAssessmentJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingEmailDomainDkim calls the POST /api/v2/routing/email/domains/{domainId}/dkim endpoint.
// Restart domain dkim
func PostRoutingEmailDomainDkim(
	ctx context.Context,
	c *client.Client,
	domainId string,
) (*VerificationResult, error) {
	path := "/api/v2/routing/email/domains/{domainId}/dkim"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	var out *VerificationResult
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingEmailDomainMailfrom calls the POST /api/v2/routing/email/domains/{domainId}/mailfrom endpoint.
// Set domain mail from settings
func PostRoutingEmailDomainMailfrom(
	ctx context.Context,
	c *client.Client,
	domainId string,
	body *MailFromResult,
) (*MailFromResult, error) {
	path := "/api/v2/routing/email/domains/{domainId}/mailfrom"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	var out *MailFromResult
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingEmailDomainRoutes calls the POST /api/v2/routing/email/domains/{domainName}/routes endpoint.
// Create a route
func PostRoutingEmailDomainRoutes(
	ctx context.Context,
	c *client.Client,
	domainName string,
	body *InboundRoute,
) (*InboundRoute, error) {
	path := "/api/v2/routing/email/domains/{domainName}/routes"
	path = strings.ReplaceAll(path, "{"+"domainName"+"}", url.PathEscape(fmt.Sprint(domainName)))

	query := url.Values{}
	var out *InboundRoute
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingEmailDomainTestconnection calls the POST /api/v2/routing/email/domains/{domainId}/testconnection endpoint.
// Tests the custom SMTP server integration connection set on this ACD domain
//
// The request body is optional. If omitted, this endpoint will just test the connection of the Custom SMTP Server used by the ACD domain. If the body is specified, there will be an attempt to send an email message to the server.
func PostRoutingEmailDomainTestconnection(
	ctx context.Context,
	c *client.Client,
	domainId string,
	body *TestMessage,
) (*TestMessage, error) {
	path := "/api/v2/routing/email/domains/{domainId}/testconnection"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	var out *TestMessage
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingEmailDomainVerification calls the POST /api/v2/routing/email/domains/{domainId}/verification endpoint.
// Restart domain verification
func PostRoutingEmailDomainVerification(
	ctx context.Context,
	c *client.Client,
	domainId string,
) (*VerificationResult, error) {
	path := "/api/v2/routing/email/domains/{domainId}/verification"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	var out *VerificationResult
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingEmailDomains calls the POST /api/v2/routing/email/domains endpoint.
// Create a domain
func PostRoutingEmailDomains(
	ctx context.Context,
	c *client.Client,
	body *InboundDomainCreateRequest,
) (*InboundDomain, error) {
	path := "/api/v2/routing/email/domains"

	query := url.Values{}
	var out *InboundDomain
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingEmailOutboundDomainTestconnection calls the POST /api/v2/routing/email/outbound/domains/{domainId}/testconnection endpoint.
// Tests the custom SMTP server integration connection set on this outbound domain
//
// The request body is optional. If omitted, this endpoint will just test the connection of the Custom SMTP Server for the outbound domain. If the body is specified, there will be an attempt to send an email message to the server.
func PostRoutingEmailOutboundDomainTestconnection(
	ctx context.Context,
	c *client.Client,
	domainId string,
	body *TestMessage,
) (*TestMessage, error) {
	path := "/api/v2/routing/email/outbound/domains/{domainId}/testconnection"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	var out *TestMessage
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingEmailOutboundDomains calls the POST /api/v2/routing/email/outbound/domains endpoint.
// Create a domain
func PostRoutingEmailOutboundDomains(
	ctx context.Context,
	c *client.Client,
	body *OutboundDomainCreateRequest,
) (*EmailOutboundDomainResult, error) {
	path := "/api/v2/routing/email/outbound/domains"

	query := url.Values{}
	var out *EmailOutboundDomainResult
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingEmailOutboundDomainsSimulated calls the POST /api/v2/routing/email/outbound/domains/simulated endpoint.
// Create a simulated domain
func PostRoutingEmailOutboundDomainsSimulated(
	ctx context.Context,
	c *client.Client,
	body *OutboundDomainCreateRequest,
) (*EmailOutboundDomainResult, error) {
	path := "/api/v2/routing/email/outbound/domains/simulated"

	query := url.Values{}
	var out *EmailOutboundDomainResult
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingEmailSetting calls the POST /api/v2/routing/email/setting endpoint.
// Create a new email setting. Used to define various settings, that can then be associated with email domains
func PostRoutingEmailSetting(
	ctx context.Context,
	c *client.Client,
	body *EmailSetting,
) (*EmailSetting, error) {
	path := "/api/v2/routing/email/setting"

	query := url.Values{}
	var out *EmailSetting
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingLanguages calls the POST /api/v2/routing/languages endpoint.
// Create Language
func PostRoutingLanguages(
	ctx context.Context,
	c *client.Client,
	body *Language,
) (*Language, error) {
	path := "/api/v2/routing/languages"

	query := url.Values{}
	var out *Language
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingPredictors calls the POST /api/v2/routing/predictors endpoint.
// Create a predictor.
func PostRoutingPredictors(
	ctx context.Context,
	c *client.Client,
	body *CreatePredictorRequest,
) (*Predictor, error) {
	path := "/api/v2/routing/predictors"

	query := url.Values{}
	var out *Predictor
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingPredictorsKeyperformanceindicators calls the POST /api/v2/routing/predictors/keyperformanceindicators endpoint.
// Create a custom Key Performance Indicator.
func PostRoutingPredictorsKeyperformanceindicators(
	ctx context.Context,
	c *client.Client,
	body *CreateKpiRequest,
) (*KeyPerformanceIndicator, error) {
	path := "/api/v2/routing/predictors/keyperformanceindicators"

	query := url.Values{}
	var out *KeyPerformanceIndicator
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostRoutingQueueMembersOptions struct {
	Delete *bool
}

// PostRoutingQueueMembers calls the POST /api/v2/routing/queues/{queueId}/members endpoint.
// Bulk add or delete up to 100 queue members
func PostRoutingQueueMembers(
	ctx context.Context,
	c *client.Client,
	queueId string,
	body []*WritableEntity,
	opts *PostRoutingQueueMembersOptions,
) error {
	path := "/api/v2/routing/queues/{queueId}/members"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	if opts != nil {
		if opts.Delete != nil {
			query.Set("delete", fmt.Sprint(*opts.Delete))
		}
	}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

type PostRoutingQueueUsersOptions struct {
	Delete *bool
}

// PostRoutingQueueUsers calls the POST /api/v2/routing/queues/{queueId}/users endpoint.
// DEPRECATED: use POST /routing/queues/{queueId}/members.  Bulk add or delete up to 100 queue members.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostRoutingQueueUsers(
	ctx context.Context,
	c *client.Client,
	queueId string,
	body []*WritableEntity,
	opts *PostRoutingQueueUsersOptions,
) error {
	path := "/api/v2/routing/queues/{queueId}/users"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	if opts != nil {
		if opts.Delete != nil {
			query.Set("delete", fmt.Sprint(*opts.Delete))
		}
	}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostRoutingQueueWrapupcodes calls the POST /api/v2/routing/queues/{queueId}/wrapupcodes endpoint.
// Add up to 100 wrap-up codes to a queue
func PostRoutingQueueWrapupcodes(
	ctx context.Context,
	c *client.Client,
	queueId string,
	body []*WrapUpCodeReference,
) ([]*WrapupCode, error) {
	path := "/api/v2/routing/queues/{queueId}/wrapupcodes"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	var out []*WrapupCode
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingQueues calls the POST /api/v2/routing/queues endpoint.
// Create a queue
func PostRoutingQueues(
	ctx context.Context,
	c *client.Client,
	body *CreateQueueRequest,
) (*Queue, error) {
	path := "/api/v2/routing/queues"

	query := url.Values{}
	var out *Queue
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingSkillexpressionsValidate calls the POST /api/v2/routing/skillexpressions/validate endpoint.
// Validate and normalize a skill expression
func PostRoutingSkillexpressionsValidate(
	ctx context.Context,
	c *client.Client,
	body *SkillExpressionData,
) (*SkillExpressionValidationResult, error) {
	path := "/api/v2/routing/skillexpressions/validate"

	query := url.Values{}
	var out *SkillExpressionValidationResult
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingSkillgroupMembersDivisions calls the POST /api/v2/routing/skillgroups/{skillGroupId}/members/divisions endpoint.
// Add or remove member divisions for this skill group.
func PostRoutingSkillgroupMembersDivisions(
	ctx context.Context,
	c *client.Client,
	skillGroupId string,
	body *SkillGroupMemberDivisions,
) error {
	path := "/api/v2/routing/skillgroups/{skillGroupId}/members/divisions"
	path = strings.ReplaceAll(path, "{"+"skillGroupId"+"}", url.PathEscape(fmt.Sprint(skillGroupId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostRoutingSkillgroups calls the POST /api/v2/routing/skillgroups endpoint.
// Create a skill group
func PostRoutingSkillgroups(
	ctx context.Context,
	c *client.Client,
	body *SkillGroupWithMemberDivisions,
) (*SkillGroupWithMemberDivisions, error) {
	path := "/api/v2/routing/skillgroups"

	query := url.Values{}
	var out *SkillGroupWithMemberDivisions
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingSkills calls the POST /api/v2/routing/skills endpoint.
// Create Skill
func PostRoutingSkills(
	ctx context.Context,
	c *client.Client,
	body *CreateRoutingSkill,
) (*RoutingSkill, error) {
	path := "/api/v2/routing/skills"

	query := url.Values{}
	var out *RoutingSkill
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingSmsAddresses calls the POST /api/v2/routing/sms/addresses endpoint.
// Provision an Address for SMS
func PostRoutingSmsAddresses(
	ctx context.Context,
	c *client.Client,
	body *SmsAddressProvision,
) (*SmsAddress, error) {
	path := "/api/v2/routing/sms/addresses"

	query := url.Values{}
	var out *SmsAddress
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingSmsPhonenumbers calls the POST /api/v2/routing/sms/phonenumbers endpoint.
// Provision a phone number for SMS
//
// When provisioning an MMS-capable phone number, if no supported content profile is specified in the request, the system automatically assigns the "SMS Default" profile. This default profile allows all media types (*/*) for inbound messages and specific image types (image/gif, image/jpeg, image/png) for outbound messages. To use custom media filtering, specify a supported content profile ID in the request body.
func PostRoutingSmsPhonenumbers(
	ctx context.Context,
	c *client.Client,
	body *SmsPhoneNumberProvision,
) (*SmsPhoneNumber, error) {
	path := "/api/v2/routing/sms/phonenumbers"

	query := url.Values{}
	var out *SmsPhoneNumber
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingSmsPhonenumbersImport calls the POST /api/v2/routing/sms/phonenumbers/import endpoint.
// Imports a phone number for SMS
func PostRoutingSmsPhonenumbersImport(
	ctx context.Context,
	c *client.Client,
	body *SmsPhoneNumberImport,
) (*SmsPhoneNumber, error) {
	path := "/api/v2/routing/sms/phonenumbers/import"

	query := url.Values{}
	var out *SmsPhoneNumber
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingUtilizationLabels calls the POST /api/v2/routing/utilization/labels endpoint.
// Create a utilization label
func PostRoutingUtilizationLabels(
	ctx context.Context,
	c *client.Client,
	body *CreateUtilizationLabelRequest,
) (*UtilizationLabel, error) {
	path := "/api/v2/routing/utilization/labels"

	query := url.Values{}
	var out *UtilizationLabel
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostRoutingWrapupcodes calls the POST /api/v2/routing/wrapupcodes endpoint.
// Create a wrap-up code
func PostRoutingWrapupcodes(
	ctx context.Context,
	c *client.Client,
	body *WrapupCodeRequest,
) (*WrapupCode, error) {
	path := "/api/v2/routing/wrapupcodes"

	query := url.Values{}
	var out *WrapupCode
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRoutingDirectroutingbackupSettingsMe calls the PUT /api/v2/routing/directroutingbackup/settings/me endpoint.
// Update the user's Direct Routing Backup settings.
func PutRoutingDirectroutingbackupSettingsMe(
	ctx context.Context,
	c *client.Client,
	body *AgentDirectRoutingBackupSettings,
) (*AgentDirectRoutingBackupSettings, error) {
	path := "/api/v2/routing/directroutingbackup/settings/me"

	query := url.Values{}
	var out *AgentDirectRoutingBackupSettings
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRoutingEmailDomainRoute calls the PUT /api/v2/routing/email/domains/{domainName}/routes/{routeId} endpoint.
// Update a route
func PutRoutingEmailDomainRoute(
	ctx context.Context,
	c *client.Client,
	domainName string,
	routeId string,
	body *InboundRoute,
) (*InboundRoute, error) {
	path := "/api/v2/routing/email/domains/{domainName}/routes/{routeId}"
	path = strings.ReplaceAll(path, "{"+"domainName"+"}", url.PathEscape(fmt.Sprint(domainName)))
	path = strings.ReplaceAll(path, "{"+"routeId"+"}", url.PathEscape(fmt.Sprint(routeId)))

	query := url.Values{}
	var out *InboundRoute
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRoutingEmailDomainRouteIdentityresolution calls the PUT /api/v2/routing/email/domains/{domainName}/routes/{routeId}/identityresolution endpoint.
// Update identity resolution settings for a route.
func PutRoutingEmailDomainRouteIdentityresolution(
	ctx context.Context,
	c *client.Client,
	domainName string,
	routeId string,
	body *RouteIdentityResolutionConfig,
) (*RouteIdentityResolutionConfig, error) {
	path := "/api/v2/routing/email/domains/{domainName}/routes/{routeId}/identityresolution"
	path = strings.ReplaceAll(path, "{"+"domainName"+"}", url.PathEscape(fmt.Sprint(domainName)))
	path = strings.ReplaceAll(path, "{"+"routeId"+"}", url.PathEscape(fmt.Sprint(routeId)))

	query := url.Values{}
	var out *RouteIdentityResolutionConfig
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRoutingEmailOutboundDomainActivation calls the PUT /api/v2/routing/email/outbound/domains/{domainId}/activation endpoint.
// Request an activation status (cname + dkim) update of an outbound domain
func PutRoutingEmailOutboundDomainActivation(
	ctx context.Context,
	c *client.Client,
	domainId string,
) (*EmailOutboundDomainResult, error) {
	path := "/api/v2/routing/email/outbound/domains/{domainId}/activation"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	var out *EmailOutboundDomainResult
	if err := c.DoJSON(ctx, "PUT", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRoutingMessageRecipient calls the PUT /api/v2/routing/message/recipients/{recipientId} endpoint.
// Update a recipient
func PutRoutingMessageRecipient(
	ctx context.Context,
	c *client.Client,
	recipientId string,
	body *RecipientRequest,
) (*Recipient, error) {
	path := "/api/v2/routing/message/recipients/{recipientId}"
	path = strings.ReplaceAll(path, "{"+"recipientId"+"}", url.PathEscape(fmt.Sprint(recipientId)))

	query := url.Values{}
	var out *Recipient
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRoutingQueue calls the PUT /api/v2/routing/queues/{queueId} endpoint.
// Update a queue
func PutRoutingQueue(
	ctx context.Context,
	c *client.Client,
	queueId string,
	body *QueueRequest,
) (*Queue, error) {
	path := "/api/v2/routing/queues/{queueId}"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	var out *Queue
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRoutingQueueIdentityresolution calls the PUT /api/v2/routing/queues/{queueId}/identityresolution endpoint.
// Update Queue IdentityResolution Settings.
func PutRoutingQueueIdentityresolution(
	ctx context.Context,
	c *client.Client,
	queueId string,
	body *IdentityResolutionQueueConfig,
) (*IdentityResolutionQueueConfig, error) {
	path := "/api/v2/routing/queues/{queueId}/identityresolution"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	var out *IdentityResolutionQueueConfig
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRoutingSettings calls the PUT /api/v2/routing/settings endpoint.
// Update an organization's routing settings
func PutRoutingSettings(
	ctx context.Context,
	c *client.Client,
	body *RoutingSettings,
) (*RoutingSettings, error) {
	path := "/api/v2/routing/settings"

	query := url.Values{}
	var out *RoutingSettings
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRoutingSettingsTranscription calls the PUT /api/v2/routing/settings/transcription endpoint.
// Update Transcription Settings
func PutRoutingSettingsTranscription(
	ctx context.Context,
	c *client.Client,
	body *TranscriptionSettings,
) (*TranscriptionSettings, error) {
	path := "/api/v2/routing/settings/transcription"

	query := url.Values{}
	var out *TranscriptionSettings
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRoutingSmsIdentityresolutionPhonenumber calls the PUT /api/v2/routing/sms/identityresolution/phonenumbers/{addressId} endpoint.
// Update an SMS identity resolution settings.
func PutRoutingSmsIdentityresolutionPhonenumber(
	ctx context.Context,
	c *client.Client,
	addressId string,
	body *SmsIdentityResolutionConfig,
) (*SmsIdentityResolutionConfig, error) {
	path := "/api/v2/routing/sms/identityresolution/phonenumbers/{addressId}"
	path = strings.ReplaceAll(path, "{"+"addressId"+"}", url.PathEscape(fmt.Sprint(addressId)))

	query := url.Values{}
	var out *SmsIdentityResolutionConfig
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRoutingUserDirectroutingbackupSettings calls the PUT /api/v2/routing/users/{userId}/directroutingbackup/settings endpoint.
// Update the user's Direct Routing Backup settings.
func PutRoutingUserDirectroutingbackupSettings(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *AgentDirectRoutingBackupSettings,
) (*AgentDirectRoutingBackupSettings, error) {
	path := "/api/v2/routing/users/{userId}/directroutingbackup/settings"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *AgentDirectRoutingBackupSettings
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRoutingUserUtilization calls the PUT /api/v2/routing/users/{userId}/utilization endpoint.
// Update the user's max utilization settings.  Include only those media types requiring custom configuration. Any omitted media types will be set to the organization's default values.
func PutRoutingUserUtilization(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *UtilizationRequest,
) (*AgentMaxUtilizationResponse, error) {
	path := "/api/v2/routing/users/{userId}/utilization"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *AgentMaxUtilizationResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRoutingUtilization calls the PUT /api/v2/routing/utilization endpoint.
// Update the organization-wide max utilization settings.  Include only those media types requiring custom configuration. Any omitted media types will be set to the system default values.
func PutRoutingUtilization(
	ctx context.Context,
	c *client.Client,
	body *UtilizationRequest,
) (*UtilizationResponse, error) {
	path := "/api/v2/routing/utilization"

	query := url.Values{}
	var out *UtilizationResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRoutingUtilizationLabel calls the PUT /api/v2/routing/utilization/labels/{labelId} endpoint.
// Update a utilization label
func PutRoutingUtilizationLabel(
	ctx context.Context,
	c *client.Client,
	labelId string,
	body *UpdateUtilizationLabelRequest,
) (*UtilizationLabel, error) {
	path := "/api/v2/routing/utilization/labels/{labelId}"
	path = strings.ReplaceAll(path, "{"+"labelId"+"}", url.PathEscape(fmt.Sprint(labelId)))

	query := url.Values{}
	var out *UtilizationLabel
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutRoutingWrapupcode calls the PUT /api/v2/routing/wrapupcodes/{codeId} endpoint.
// Update wrap-up code
func PutRoutingWrapupcode(
	ctx context.Context,
	c *client.Client,
	codeId string,
	body *WrapupCodeRequest,
) (*WrapupCode, error) {
	path := "/api/v2/routing/wrapupcodes/{codeId}"
	path = strings.ReplaceAll(path, "{"+"codeId"+"}", url.PathEscape(fmt.Sprint(codeId)))

	query := url.Values{}
	var out *WrapupCode
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
