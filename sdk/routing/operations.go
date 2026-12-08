package routing

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteRoutingAssessment: Delete single benefit assessment.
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

// DeleteRoutingDirectroutingbackupSettingsMe: Delete the user's Direct Routing Backup settings and revert to the Direct Routing Queue default.
func DeleteRoutingDirectroutingbackupSettingsMe(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/routing/directroutingbackup/settings/me"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingEmailDomain: Delete a domain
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

// DeleteRoutingEmailDomainRoute: Delete a route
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

// DeleteRoutingEmailOutboundDomain: Delete an outbound domain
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

// DeleteRoutingEmailSettingEmailSettingId: Delete an email setting. Removes the email setting and its associated settings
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

// DeleteRoutingLanguage: Delete a routing language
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

// DeleteRoutingPredictor: Delete single predictor.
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

// DeleteRoutingPredictorsKeyperformanceindicator: Delete a custom Key Performance Indicator.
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

// DeleteRoutingQueue: Delete a queue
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

// DeleteRoutingQueueMember: Delete a queue member.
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

// DeleteRoutingQueueUser: DEPRECATED: use DELETE /routing/queues/{queueId}/members/{memberId}.  Delete queue member.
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

// DeleteRoutingQueueWrapupcode: Delete a wrap-up code from a queue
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

// DeleteRoutingSettings: Delete an organization's routing settings
func DeleteRoutingSettings(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/routing/settings"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteRoutingSkill: Delete Routing Skill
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

// DeleteRoutingSkillexpression: Archive a skill expression to remove it from the set of active expressions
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

// DeleteRoutingSkillexpressions: Archive a set of skill expressions to remove them from the set of active expressions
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

// DeleteRoutingSkillgroup: Remove skill group definition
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

// DeleteRoutingSmsAddress: Delete an Address by Id for SMS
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

// DeleteRoutingSmsPhonenumber: Delete a phone number provisioned for SMS.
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

// DeleteRoutingUserDirectroutingbackupSettings: Delete the user's Direct Routing Backup settings and revert to the Direct Routing Queue default.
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

// DeleteRoutingUserUtilization: Delete the user's max utilization settings and revert to the organization-wide default.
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

// DeleteRoutingUtilization: Delete the organization-wide max utilization settings and revert to the system default.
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

// DeleteRoutingUtilizationLabel: Delete a utilization label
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

// DeleteRoutingWrapupcode: Delete wrap-up code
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

// GetRoutingAssessment: Retrieve a single benefit assessment.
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

// GetRoutingAssessments: Retrieve all benefit assessments.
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

// GetRoutingAssessmentsJob: Retrieve a single benefit assessments job.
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

// GetRoutingAssessmentsJobs: Retrieve all benefit assessment jobs.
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

// GetRoutingAvailablemediatypes: Get available media types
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

// GetRoutingDirectroutingbackupSettingsMe: Get the user's Direct Routing Backup settings.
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

// GetRoutingEmailDomain: Get domain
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

// GetRoutingEmailDomainDkim: Get domain dkim settings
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

// GetRoutingEmailDomainMailfrom: Get domain mail from settings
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

// GetRoutingEmailDomainRoute: Get a route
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

// GetRoutingEmailDomainRouteIdentityresolution: Get a route identity resolution setting.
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

// GetRoutingEmailDomainRoutes: Get routes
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

// GetRoutingEmailDomainVerification: Get domain verification settings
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

// GetRoutingEmailDomains: Get domains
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

type GetRoutingEmailOutboundDomainOptions struct {
	Expand *string
}

// GetRoutingEmailOutboundDomain: Get domain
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

// GetRoutingEmailOutboundDomainActivation: Get activation status (cname + dkim) of an outbound domain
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

// GetRoutingEmailOutboundDomains: Get outbound domains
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

type GetRoutingEmailSettingOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetRoutingEmailSetting: Get a paged list of email routing settings.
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

// GetRoutingEmailSettingEmailSettingId: Get email setting. Returns the specified email setting that defines settings for email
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

// GetRoutingEmailSetup: Get email setup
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

// GetRoutingLanguage: Get a routing language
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

// GetRoutingLanguages: Get the list of supported languages.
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

// GetRoutingMessageRecipient: Get a recipient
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

// GetRoutingMessageRecipients: Get recipients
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

// GetRoutingPredictor: Retrieve a single predictor.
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

// GetRoutingPredictorModelFeatures: Retrieve Predictor Model Features.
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

// GetRoutingPredictorModels: Retrieve Predictor Models and Top Features.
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

// GetRoutingPredictors: Retrieve all predictors.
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

// GetRoutingPredictorsKeyperformanceindicator: Retrieve a single Key Performance Indicator.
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

// GetRoutingPredictorsKeyperformanceindicators: Get a list of Key Performance Indicators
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

// GetRoutingPredictorsKeyperformanceindicatortypes: Get a list of Key Performance Indicators Types available.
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

// GetRoutingQueue: Get details about this queue.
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

// GetRoutingQueueAssistant: Get an assistant associated with a queue.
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

// GetRoutingQueueComparisonperiod: Get a Comparison Period.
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

// GetRoutingQueueComparisonperiods: Get list of comparison periods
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

// GetRoutingQueueEstimatedwaittime: Get Estimated Wait Time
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

// GetRoutingQueueIdentityresolution: Get Queue IdentityResolution Settings.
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

// GetRoutingQueueMediatypeEstimatedwaittime: Get Estimated Wait Time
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

// GetRoutingQueueMembers: Get the members of this queue.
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

// GetRoutingQueueUsers: DEPRECATED: use GET /routing/queues/{queueId}/members.  Get the members of this queue.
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

type GetRoutingQueueWrapupcodesOptions struct {
	PageSize   *int
	PageNumber *int
	Name       *string
}

// GetRoutingQueueWrapupcodes: Get the wrap-up codes for a queue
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

// GetRoutingQueues: Get list of queues.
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

type GetRoutingQueuesDivisionviewsOptions struct {
	PageSize   *int
	PageNumber *int
	SortBy     *string
	SortOrder  *string
	Name       *string
	Id         []string
	DivisionId []string
}

// GetRoutingQueuesDivisionviews: Get a paged listing of simplified queue objects, filterable by name, queue ID(s), or division ID(s).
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

type GetRoutingQueuesDivisionviewsAllOptions struct {
	PageSize   *int
	PageNumber *int
	SortOrder  *string
}

// GetRoutingQueuesDivisionviewsAll: Get a paged listing of simplified queue objects, sorted by name.  Can be used to get a digest of all queues in an organization.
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

type GetRoutingQueuesMeOptions struct {
	PageNumber *int
	PageSize   *int
	Joined     *bool
	SortOrder  *string
}

// GetRoutingQueuesMe: Get a paged listing of queues the user is a member of.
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

// GetRoutingSettings: Get an organization's routing settings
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

// GetRoutingSettingsContactcenter: Get Contact Center Settings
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

// GetRoutingSettingsTranscription: Get Transcription Settings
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

// GetRoutingSkill: Get Routing Skill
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

// GetRoutingSkillexpression: Get a skill expression by ID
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

// GetRoutingSkillexpressions: Get skill expressions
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

// GetRoutingSkillexpressionsQueueQueueId: Get skill expressions associated with a queue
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

// GetRoutingSkillgroup: Get skill group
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

// GetRoutingSkillgroupMembers: Get skill group members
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

// GetRoutingSkillgroupMembersDivisions: Get list of member divisions for this skill group.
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

// GetRoutingSkillgroups: Get skill group listing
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

// GetRoutingSkills: Get the list of routing skills. View permission enforcement only applies to skills assigned to a division.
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

// GetRoutingSmsAddress: Get an Address by Id for SMS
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

// GetRoutingSmsAddresses: Get a list of Addresses for SMS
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

type GetRoutingSmsAvailablephonenumbersOptions struct {
	Region             *string
	City               *string
	AreaCode           *string
	Pattern            *string
	AddressRequirement *string
}

// GetRoutingSmsAvailablephonenumbers: Get a list of available phone numbers for SMS provisioning.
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

// GetRoutingSmsIdentityresolutionPhonenumber: Get a SMS identity resolution settings.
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

// GetRoutingSmsPhonenumber: Get a phone number provisioned for SMS.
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

// GetRoutingSmsPhonenumbers: Get a list of provisioned phone numbers.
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

// GetRoutingUserDirectroutingbackupSettings: Get the user's Direct Routing Backup settings.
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

// GetRoutingUserUtilization: Get the user's max utilization settings.  If not configured, the organization-wide default is returned.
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

// GetRoutingUtilization: Get the organization-wide max utilization settings.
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

// GetRoutingUtilizationLabel: Get details about this utilization label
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

// GetRoutingUtilizationLabelAgents: Get list of agent ids associated with a utilization label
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

// GetRoutingUtilizationLabels: Get list of utilization labels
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

// GetRoutingWrapupcode: Get details about this wrap-up code.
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

// GetRoutingWrapupcodes: Get list of wrapup codes.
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

// GetRoutingWrapupcodesDivisionview: Get a simplified wrap-up code.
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

// GetRoutingWrapupcodesDivisionviews: Get a paged listing of simplified wrapup code objects, filterable by name, wrapup code ID(s), or division ID(s).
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

type GetUserQueuesOptions struct {
	PageSize   *int
	PageNumber *int
	Joined     *bool
	DivisionId []string
}

// GetUserQueues: Get queues for user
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

type GetUserSkillgroupsOptions struct {
	PageSize *int
	After    *string
	Before   *string
}

// GetUserSkillgroups: Get skill groups for a user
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

// PatchRoutingConversation: Update attributes of an in-queue conversation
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

// PatchRoutingEmailDomain: Update domain settings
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

// PatchRoutingEmailDomainValidate: Validate domain settings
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

// PatchRoutingEmailOutboundDomain: Update configurable settings for an email domain, such as changing the sending method (e.g., to or from SMTP).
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

// PatchRoutingEmailSettingEmailSettingId: Update an email setting. Modifies the settings for email setting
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

// PatchRoutingPredictor: Update single predictor.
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

// PatchRoutingPredictorsKeyperformanceindicator: Update a custom Key Performance Indicator.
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

// PatchRoutingQueueMember: Update the ring number OR joined status for a queue member.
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

// PatchRoutingQueueMembers: Join or unjoin a set of up to 100 users for a queue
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

// PatchRoutingQueueUser: DEPRECATED: use PATCH /routing/queues/{queueId}/members/{memberId}.  Update the ring number OR joined status for a User in a Queue.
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

// PatchRoutingQueueUsers: DEPRECATED: use PATCH /routing/queues/{queueId}/members.  Join or unjoin a set of users for a queue.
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

// PatchRoutingSettingsContactcenter: Update Contact Center Settings
func PatchRoutingSettingsContactcenter(
	ctx context.Context,
	c *client.Client,
	body *ContactCenterSettings,
) error {
	path := "/api/v2/routing/settings/contactcenter"

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchRoutingSettingsTranscription: Patch Transcription Settings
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

// PatchRoutingSkill: Update Routing Skill Division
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

// PatchRoutingSkillgroup: Update skill group definition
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

// PatchRoutingSmsPhonenumber: Update a phone number provisioned for SMS.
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

// PatchUserQueue: Join or unjoin a queue for a user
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

// PatchUserQueues: Join or unjoin a set of queues for a user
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

// PostRoutingAssessments: Create a benefit assessment.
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

// PostRoutingAssessmentsJobs: Create a benefit assessment job.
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

// PostRoutingEmailDomainDkim: Restart domain dkim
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

// PostRoutingEmailDomainMailfrom: Set domain mail from settings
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

// PostRoutingEmailDomainRoutes: Create a route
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

// PostRoutingEmailDomainTestconnection: Tests the custom SMTP server integration connection set on this ACD domain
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

// PostRoutingEmailDomainVerification: Restart domain verification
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

// PostRoutingEmailDomains: Create a domain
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

// PostRoutingEmailOutboundDomainTestconnection: Tests the custom SMTP server integration connection set on this outbound domain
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

// PostRoutingEmailOutboundDomains: Create a domain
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

// PostRoutingEmailOutboundDomainsSimulated: Create a simulated domain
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

// PostRoutingEmailSetting: Create a new email setting. Used to define various settings, that can then be associated with email domains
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

// PostRoutingLanguages: Create Language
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

// PostRoutingPredictors: Create a predictor.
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

// PostRoutingPredictorsKeyperformanceindicators: Create a custom Key Performance Indicator.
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

// PostRoutingQueueMembers: Bulk add or delete up to 100 queue members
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

// PostRoutingQueueUsers: DEPRECATED: use POST /routing/queues/{queueId}/members.  Bulk add or delete up to 100 queue members.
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

// PostRoutingQueueWrapupcodes: Add up to 100 wrap-up codes to a queue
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

// PostRoutingQueues: Create a queue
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

// PostRoutingSkillexpressionsValidate: Validate and normalize a skill expression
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

// PostRoutingSkillgroupMembersDivisions: Add or remove member divisions for this skill group.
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

// PostRoutingSkillgroups: Create a skill group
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

// PostRoutingSkills: Create Skill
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

// PostRoutingSmsAddresses: Provision an Address for SMS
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

// PostRoutingSmsPhonenumbers: Provision a phone number for SMS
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

// PostRoutingSmsPhonenumbersImport: Imports a phone number for SMS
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

// PostRoutingUtilizationLabels: Create a utilization label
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

// PostRoutingWrapupcodes: Create a wrap-up code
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

// PutRoutingDirectroutingbackupSettingsMe: Update the user's Direct Routing Backup settings.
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

// PutRoutingEmailDomainRoute: Update a route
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

// PutRoutingEmailDomainRouteIdentityresolution: Update identity resolution settings for a route.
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

// PutRoutingEmailOutboundDomainActivation: Request an activation status (cname + dkim) update of an outbound domain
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

// PutRoutingMessageRecipient: Update a recipient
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

// PutRoutingQueue: Update a queue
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

// PutRoutingQueueIdentityresolution: Update Queue IdentityResolution Settings.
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

// PutRoutingSettings: Update an organization's routing settings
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

// PutRoutingSettingsTranscription: Update Transcription Settings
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

// PutRoutingSmsIdentityresolutionPhonenumber: Update an SMS identity resolution settings.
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

// PutRoutingUserDirectroutingbackupSettings: Update the user's Direct Routing Backup settings.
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

// PutRoutingUserUtilization: Update the user's max utilization settings.  Include only those media types requiring custom configuration. Any omitted media types will be set to the organization's default values.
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

// PutRoutingUtilization: Update the organization-wide max utilization settings.  Include only those media types requiring custom configuration. Any omitted media types will be set to the system default values.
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

// PutRoutingUtilizationLabel: Update a utilization label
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

// PutRoutingWrapupcode: Update wrap-up code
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
