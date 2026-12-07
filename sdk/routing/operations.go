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

// DeleteRoutingQueue: Delete a queue
func DeleteRoutingQueue(
	ctx context.Context,
	c *client.Client,
	queueId string,
	forceDelete bool,
) error {
	path := "/api/v2/routing/queues/{queueId}"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	query.Set("forceDelete", fmt.Sprint(forceDelete))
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

// DeleteRoutingSkillexpressions: Archive a set of skill expressions to remove them from the set of active expressions
func DeleteRoutingSkillexpressions(
	ctx context.Context,
	c *client.Client,
	id []string,
) error {
	path := "/api/v2/routing/skillexpressions"

	query := url.Values{}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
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

// DeleteRoutingUtilizationLabel: Delete a utilization label
func DeleteRoutingUtilizationLabel(
	ctx context.Context,
	c *client.Client,
	labelId string,
	forceDelete bool,
) error {
	path := "/api/v2/routing/utilization/labels/{labelId}"
	path = strings.ReplaceAll(path, "{"+"labelId"+"}", url.PathEscape(fmt.Sprint(labelId)))

	query := url.Values{}
	query.Set("forceDelete", fmt.Sprint(forceDelete))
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

// GetRoutingAssessments: Retrieve all benefit assessments.
func GetRoutingAssessments(
	ctx context.Context,
	c *client.Client,
	before string,
	after string,
	limit string,
	pageSize string,
	queueId []string,
) (*AssessmentListing, error) {
	path := "/api/v2/routing/assessments"

	query := url.Values{}
	if before != "" {
		query.Set("before", before)
	}
	if after != "" {
		query.Set("after", after)
	}
	if limit != "" {
		query.Set("limit", limit)
	}
	if pageSize != "" {
		query.Set("pageSize", pageSize)
	}
	for _, v := range queueId {
		if v != "" {
			query.Add("queueId", v)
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

// GetRoutingAssessmentsJobs: Retrieve all benefit assessment jobs.
func GetRoutingAssessmentsJobs(
	ctx context.Context,
	c *client.Client,
	divisionId []string,
) (*AssessmentJobListing, error) {
	path := "/api/v2/routing/assessments/jobs"

	query := url.Values{}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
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

// GetRoutingEmailDomain: Get domain
func GetRoutingEmailDomain(
	ctx context.Context,
	c *client.Client,
	domainId string,
	expand string,
) (*InboundDomain, error) {
	path := "/api/v2/routing/email/domains/{domainId}"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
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

// GetRoutingEmailDomainRoute: Get a route
func GetRoutingEmailDomainRoute(
	ctx context.Context,
	c *client.Client,
	domainName string,
	routeId string,
	expand []string,
) (*InboundRoute, error) {
	path := "/api/v2/routing/email/domains/{domainName}/routes/{routeId}"
	path = strings.ReplaceAll(path, "{"+"domainName"+"}", url.PathEscape(fmt.Sprint(domainName)))
	path = strings.ReplaceAll(path, "{"+"routeId"+"}", url.PathEscape(fmt.Sprint(routeId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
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

// GetRoutingEmailDomainRoutes: Get routes
func GetRoutingEmailDomainRoutes(
	ctx context.Context,
	c *client.Client,
	domainName string,
	pageSize int,
	pageNumber int,
	pattern string,
	expand []string,
) (*InboundRouteEntityListing, error) {
	path := "/api/v2/routing/email/domains/{domainName}/routes"
	path = strings.ReplaceAll(path, "{"+"domainName"+"}", url.PathEscape(fmt.Sprint(domainName)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if pattern != "" {
		query.Set("pattern", pattern)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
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

// GetRoutingEmailDomains: Get domains
func GetRoutingEmailDomains(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	excludeStatus bool,
	filter string,
	expand string,
) (*InboundDomainEntityListing, error) {
	path := "/api/v2/routing/email/domains"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("excludeStatus", fmt.Sprint(excludeStatus))
	if filter != "" {
		query.Set("filter", filter)
	}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *InboundDomainEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingEmailOutboundDomain: Get domain
func GetRoutingEmailOutboundDomain(
	ctx context.Context,
	c *client.Client,
	domainId string,
	expand string,
) (*OutboundDomain, error) {
	path := "/api/v2/routing/email/outbound/domains/{domainId}"
	path = strings.ReplaceAll(path, "{"+"domainId"+"}", url.PathEscape(fmt.Sprint(domainId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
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

// GetRoutingEmailOutboundDomains: Get outbound domains
func GetRoutingEmailOutboundDomains(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	filter string,
	expand string,
) (*OutboundDomainEntityListing, error) {
	path := "/api/v2/routing/email/outbound/domains"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if filter != "" {
		query.Set("filter", filter)
	}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *OutboundDomainEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingEmailSetting: Get a paged list of email routing settings.
func GetRoutingEmailSetting(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
) (*EmailSettingEntityListing, error) {
	path := "/api/v2/routing/email/setting"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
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

// GetRoutingLanguages: Get the list of supported languages.
func GetRoutingLanguages(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortOrder string,
	name string,
	id []string,
) (*LanguageEntityListing, error) {
	path := "/api/v2/routing/languages"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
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

// GetRoutingMessageRecipients: Get recipients
func GetRoutingMessageRecipients(
	ctx context.Context,
	c *client.Client,
	messengerType string,
	name string,
	pageSize int,
	pageNumber int,
) (*RecipientListing, error) {
	path := "/api/v2/routing/message/recipients"

	query := url.Values{}
	if messengerType != "" {
		query.Set("messengerType", messengerType)
	}
	if name != "" {
		query.Set("name", name)
	}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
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

// GetRoutingPredictors: Retrieve all predictors.
func GetRoutingPredictors(
	ctx context.Context,
	c *client.Client,
	before string,
	after string,
	limit string,
	pageSize string,
	queueId []string,
	kpiId string,
	state string,
) (*PredictorListing, error) {
	path := "/api/v2/routing/predictors"

	query := url.Values{}
	if before != "" {
		query.Set("before", before)
	}
	if after != "" {
		query.Set("after", after)
	}
	if limit != "" {
		query.Set("limit", limit)
	}
	if pageSize != "" {
		query.Set("pageSize", pageSize)
	}
	for _, v := range queueId {
		if v != "" {
			query.Add("queueId", v)
		}
	}
	if kpiId != "" {
		query.Set("kpiId", kpiId)
	}
	if state != "" {
		query.Set("state", state)
	}
	var out *PredictorListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingPredictorsKeyperformanceindicator: Retrieve a single Key Performance Indicator.
func GetRoutingPredictorsKeyperformanceindicator(
	ctx context.Context,
	c *client.Client,
	kpiId string,
	expand []string,
) (*KeyPerformanceIndicator, error) {
	path := "/api/v2/routing/predictors/keyperformanceindicators/{kpiId}"
	path = strings.ReplaceAll(path, "{"+"kpiId"+"}", url.PathEscape(fmt.Sprint(kpiId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *KeyPerformanceIndicator
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingPredictorsKeyperformanceindicators: Get a list of Key Performance Indicators
func GetRoutingPredictorsKeyperformanceindicators(
	ctx context.Context,
	c *client.Client,
	kpiGroup string,
	expand []string,
) (*KeyPerformanceIndicatorEntityListing, error) {
	path := "/api/v2/routing/predictors/keyperformanceindicators"

	query := url.Values{}
	if kpiGroup != "" {
		query.Set("kpiGroup", kpiGroup)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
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

// GetRoutingQueue: Get details about this queue.
func GetRoutingQueue(
	ctx context.Context,
	c *client.Client,
	queueId string,
	expand []string,
	forceMemberRecount bool,
) (*Queue, error) {
	path := "/api/v2/routing/queues/{queueId}"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	query.Set("forceMemberRecount", fmt.Sprint(forceMemberRecount))
	var out *Queue
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingQueueAssistant: Get an assistant associated with a queue.
func GetRoutingQueueAssistant(
	ctx context.Context,
	c *client.Client,
	queueId string,
	expand []string,
	languageVariation string,
	fallbackToPrimaryAssistant bool,
) (*AssistantQueue, error) {
	path := "/api/v2/routing/queues/{queueId}/assistant"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if languageVariation != "" {
		query.Set("languageVariation", languageVariation)
	}
	query.Set("fallbackToPrimaryAssistant", fmt.Sprint(fallbackToPrimaryAssistant))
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

// GetRoutingQueueEstimatedwaittime: Get Estimated Wait Time
func GetRoutingQueueEstimatedwaittime(
	ctx context.Context,
	c *client.Client,
	queueId string,
	conversationId string,
) (*EstimatedWaitTimePredictions, error) {
	path := "/api/v2/routing/queues/{queueId}/estimatedwaittime"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	if conversationId != "" {
		query.Set("conversationId", conversationId)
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

// GetRoutingQueueMediatypeEstimatedwaittime: Get Estimated Wait Time
func GetRoutingQueueMediatypeEstimatedwaittime(
	ctx context.Context,
	c *client.Client,
	queueId string,
	mediaType string,
	labelId string,
) (*EstimatedWaitTimePredictions, error) {
	path := "/api/v2/routing/queues/{queueId}/mediatypes/{mediaType}/estimatedwaittime"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))
	path = strings.ReplaceAll(path, "{"+"mediaType"+"}", url.PathEscape(fmt.Sprint(mediaType)))

	query := url.Values{}
	if labelId != "" {
		query.Set("labelId", labelId)
	}
	var out *EstimatedWaitTimePredictions
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingQueueMembers: Get the members of this queue.
func GetRoutingQueueMembers(
	ctx context.Context,
	c *client.Client,
	queueId string,
	pageNumber int,
	pageSize int,
	sortOrder string,
	expand []string,
	name string,
	profileSkills []string,
	skills []string,
	languages []string,
	routingStatus []string,
	presence []string,
	memberBy string,
	joined bool,
) (*QueueMemberEntityListing, error) {
	path := "/api/v2/routing/queues/{queueId}/members"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range profileSkills {
		if v != "" {
			query.Add("profileSkills", v)
		}
	}
	for _, v := range skills {
		if v != "" {
			query.Add("skills", v)
		}
	}
	for _, v := range languages {
		if v != "" {
			query.Add("languages", v)
		}
	}
	for _, v := range routingStatus {
		if v != "" {
			query.Add("routingStatus", v)
		}
	}
	for _, v := range presence {
		if v != "" {
			query.Add("presence", v)
		}
	}
	if memberBy != "" {
		query.Set("memberBy", memberBy)
	}
	query.Set("joined", fmt.Sprint(joined))
	var out *QueueMemberEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingQueueUsers: DEPRECATED: use GET /routing/queues/{queueId}/members.  Get the members of this queue.
func GetRoutingQueueUsers(
	ctx context.Context,
	c *client.Client,
	queueId string,
	pageNumber int,
	pageSize int,
	sortOrder string,
	expand []string,
	joined bool,
	name string,
	profileSkills []string,
	skills []string,
	languages []string,
	routingStatus []string,
	presence []string,
) (*QueueMemberEntityListingV1, error) {
	path := "/api/v2/routing/queues/{queueId}/users"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	query.Set("joined", fmt.Sprint(joined))
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range profileSkills {
		if v != "" {
			query.Add("profileSkills", v)
		}
	}
	for _, v := range skills {
		if v != "" {
			query.Add("skills", v)
		}
	}
	for _, v := range languages {
		if v != "" {
			query.Add("languages", v)
		}
	}
	for _, v := range routingStatus {
		if v != "" {
			query.Add("routingStatus", v)
		}
	}
	for _, v := range presence {
		if v != "" {
			query.Add("presence", v)
		}
	}
	var out *QueueMemberEntityListingV1
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingQueueWrapupcodes: Get the wrap-up codes for a queue
func GetRoutingQueueWrapupcodes(
	ctx context.Context,
	c *client.Client,
	queueId string,
	pageSize int,
	pageNumber int,
	name string,
) (*WrapupCodeEntityListing, error) {
	path := "/api/v2/routing/queues/{queueId}/wrapupcodes"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if name != "" {
		query.Set("name", name)
	}
	var out *WrapupCodeEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingQueues: Get list of queues.
func GetRoutingQueues(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	sortOrder string,
	name string,
	id []string,
	divisionId []string,
	peerId []string,
	cannedResponseLibraryId string,
	hasPeer bool,
	expand []string,
) (*QueueEntityListing, error) {
	path := "/api/v2/routing/queues"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	for _, v := range peerId {
		if v != "" {
			query.Add("peerId", v)
		}
	}
	if cannedResponseLibraryId != "" {
		query.Set("cannedResponseLibraryId", cannedResponseLibraryId)
	}
	query.Set("hasPeer", fmt.Sprint(hasPeer))
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *QueueEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingQueuesDivisionviews: Get a paged listing of simplified queue objects, filterable by name, queue ID(s), or division ID(s).
func GetRoutingQueuesDivisionviews(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	sortOrder string,
	name string,
	id []string,
	divisionId []string,
) (*QueueEntityListing, error) {
	path := "/api/v2/routing/queues/divisionviews"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	var out *QueueEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingQueuesDivisionviewsAll: Get a paged listing of simplified queue objects, sorted by name.  Can be used to get a digest of all queues in an organization.
func GetRoutingQueuesDivisionviewsAll(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortOrder string,
) (*QueueEntityListing, error) {
	path := "/api/v2/routing/queues/divisionviews/all"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *QueueEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingQueuesMe: Get a paged listing of queues the user is a member of.
func GetRoutingQueuesMe(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	joined bool,
	sortOrder string,
) (*UserQueueEntityListing, error) {
	path := "/api/v2/routing/queues/me"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("joined", fmt.Sprint(joined))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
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

// GetRoutingSkillexpression: Get a skill expression by ID
func GetRoutingSkillexpression(
	ctx context.Context,
	c *client.Client,
	expressionId string,
	includeArchived bool,
	format string,
) (*SkillExpression, error) {
	path := "/api/v2/routing/skillexpressions/{expressionId}"
	path = strings.ReplaceAll(path, "{"+"expressionId"+"}", url.PathEscape(fmt.Sprint(expressionId)))

	query := url.Values{}
	query.Set("includeArchived", fmt.Sprint(includeArchived))
	if format != "" {
		query.Set("format", format)
	}
	var out *SkillExpression
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingSkillexpressions: Get skill expressions
func GetRoutingSkillexpressions(
	ctx context.Context,
	c *client.Client,
	format string,
	includeArchived bool,
	id []string,
) (*SkillExpressionEntityListing, error) {
	path := "/api/v2/routing/skillexpressions"

	query := url.Values{}
	if format != "" {
		query.Set("format", format)
	}
	query.Set("includeArchived", fmt.Sprint(includeArchived))
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	var out *SkillExpressionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingSkillexpressionsQueueQueueId: Get skill expressions associated with a queue
func GetRoutingSkillexpressionsQueueQueueId(
	ctx context.Context,
	c *client.Client,
	queueId string,
	format string,
	includeArchived bool,
) (*SkillExpressionEntityListing, error) {
	path := "/api/v2/routing/skillexpressions/queue/{queueId}"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	if format != "" {
		query.Set("format", format)
	}
	query.Set("includeArchived", fmt.Sprint(includeArchived))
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

// GetRoutingSkillgroupMembers: Get skill group members
func GetRoutingSkillgroupMembers(
	ctx context.Context,
	c *client.Client,
	skillGroupId string,
	pageSize int,
	after string,
	before string,
	expand string,
) (*SkillGroupMemberEntityListing, error) {
	path := "/api/v2/routing/skillgroups/{skillGroupId}/members"
	path = strings.ReplaceAll(path, "{"+"skillGroupId"+"}", url.PathEscape(fmt.Sprint(skillGroupId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	if after != "" {
		query.Set("after", after)
	}
	if before != "" {
		query.Set("before", before)
	}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *SkillGroupMemberEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingSkillgroupMembersDivisions: Get list of member divisions for this skill group.
func GetRoutingSkillgroupMembersDivisions(
	ctx context.Context,
	c *client.Client,
	skillGroupId string,
	expand string,
) (*SkillGroupMemberDivisionList, error) {
	path := "/api/v2/routing/skillgroups/{skillGroupId}/members/divisions"
	path = strings.ReplaceAll(path, "{"+"skillGroupId"+"}", url.PathEscape(fmt.Sprint(skillGroupId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *SkillGroupMemberDivisionList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingSkillgroups: Get skill group listing
func GetRoutingSkillgroups(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	name string,
	after string,
	before string,
) (*SkillGroupEntityListing, error) {
	path := "/api/v2/routing/skillgroups"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	if name != "" {
		query.Set("name", name)
	}
	if after != "" {
		query.Set("after", after)
	}
	if before != "" {
		query.Set("before", before)
	}
	var out *SkillGroupEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingSkills: Get the list of routing skills. View permission enforcement only applies to skills assigned to a division.
func GetRoutingSkills(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	name string,
	id []string,
) (*SkillEntityListing, error) {
	path := "/api/v2/routing/skills"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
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

// GetRoutingSmsAddresses: Get a list of Addresses for SMS
func GetRoutingSmsAddresses(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
) (*SmsAddressEntityListing, error) {
	path := "/api/v2/routing/sms/addresses"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *SmsAddressEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingSmsAvailablephonenumbers: Get a list of available phone numbers for SMS provisioning.
func GetRoutingSmsAvailablephonenumbers(
	ctx context.Context,
	c *client.Client,
	countryCode string,
	region string,
	city string,
	areaCode string,
	phoneNumberType string,
	pattern string,
	addressRequirement string,
) (*SMSAvailablePhoneNumberEntityListing, error) {
	path := "/api/v2/routing/sms/availablephonenumbers"

	query := url.Values{}
	if countryCode != "" {
		query.Set("countryCode", countryCode)
	}
	if region != "" {
		query.Set("region", region)
	}
	if city != "" {
		query.Set("city", city)
	}
	if areaCode != "" {
		query.Set("areaCode", areaCode)
	}
	if phoneNumberType != "" {
		query.Set("phoneNumberType", phoneNumberType)
	}
	if pattern != "" {
		query.Set("pattern", pattern)
	}
	if addressRequirement != "" {
		query.Set("addressRequirement", addressRequirement)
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

// GetRoutingSmsPhonenumber: Get a phone number provisioned for SMS.
func GetRoutingSmsPhonenumber(
	ctx context.Context,
	c *client.Client,
	phoneNumberId string,
	expand string,
) (*SmsPhoneNumber, error) {
	path := "/api/v2/routing/sms/phonenumbers/{phoneNumberId}"
	path = strings.ReplaceAll(path, "{"+"phoneNumberId"+"}", url.PathEscape(fmt.Sprint(phoneNumberId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *SmsPhoneNumber
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetRoutingSmsPhonenumbers: Get a list of provisioned phone numbers.
func GetRoutingSmsPhonenumbers(
	ctx context.Context,
	c *client.Client,
	phoneNumber string,
	phoneNumberType []string,
	phoneNumberStatus []string,
	countryCode []string,
	pageSize int,
	pageNumber int,
	sortBy string,
	sortOrder string,
	language string,
	integrationId string,
	supportedContentId string,
	expand []string,
) (*SmsPhoneNumberEntityListing, error) {
	path := "/api/v2/routing/sms/phonenumbers"

	query := url.Values{}
	if phoneNumber != "" {
		query.Set("phoneNumber", phoneNumber)
	}
	for _, v := range phoneNumberType {
		if v != "" {
			query.Add("phoneNumberType", v)
		}
	}
	for _, v := range phoneNumberStatus {
		if v != "" {
			query.Add("phoneNumberStatus", v)
		}
	}
	for _, v := range countryCode {
		if v != "" {
			query.Add("countryCode", v)
		}
	}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if language != "" {
		query.Set("language", language)
	}
	if integrationId != "" {
		query.Set("integration.id", integrationId)
	}
	if supportedContentId != "" {
		query.Set("supportedContent.id", supportedContentId)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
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

// GetRoutingUtilizationLabels: Get list of utilization labels
func GetRoutingUtilizationLabels(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortOrder string,
	name string,
) (*UtilizationLabelEntityListing, error) {
	path := "/api/v2/routing/utilization/labels"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if name != "" {
		query.Set("name", name)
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

// GetRoutingWrapupcodes: Get list of wrapup codes.
func GetRoutingWrapupcodes(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	sortOrder string,
	name string,
	id []string,
	divisionId []string,
) (*WrapupCodeEntityListing, error) {
	path := "/api/v2/routing/wrapupcodes"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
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

// GetRoutingWrapupcodesDivisionviews: Get a paged listing of simplified wrapup code objects, filterable by name, wrapup code ID(s), or division ID(s).
func GetRoutingWrapupcodesDivisionviews(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	name string,
	id []string,
	divisionId []string,
	includeState string,
) (*WrapupCodeEntityListing, error) {
	path := "/api/v2/routing/wrapupcodes/divisionviews"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	if includeState != "" {
		query.Set("includeState", includeState)
	}
	var out *WrapupCodeEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserQueues: Get queues for user
func GetUserQueues(
	ctx context.Context,
	c *client.Client,
	userId string,
	pageSize int,
	pageNumber int,
	joined bool,
	divisionId []string,
) (*UserQueueEntityListing, error) {
	path := "/api/v2/users/{userId}/queues"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("joined", fmt.Sprint(joined))
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	var out *UserQueueEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserSkillgroups: Get skill groups for a user
func GetUserSkillgroups(
	ctx context.Context,
	c *client.Client,
	userId string,
	pageSize int,
	after string,
	before string,
) (*UserSkillGroupEntityListing, error) {
	path := "/api/v2/users/{userId}/skillgroups"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	if after != "" {
		query.Set("after", after)
	}
	if before != "" {
		query.Set("before", before)
	}
	var out *UserSkillGroupEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchRoutingConversation: Update attributes of an in-queue conversation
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

// PatchUserQueues: Join or unjoin a set of queues for a user
func PatchUserQueues(
	ctx context.Context,
	c *client.Client,
	userId string,
	divisionId []string,
	body []*UserQueue,
) (*UserQueueEntityListing, error) {
	path := "/api/v2/users/{userId}/queues"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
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

// PostRoutingQueueMembers: Bulk add or delete up to 100 queue members
func PostRoutingQueueMembers(
	ctx context.Context,
	c *client.Client,
	queueId string,
	delete bool,
	body []*WritableEntity,
) error {
	path := "/api/v2/routing/queues/{queueId}/members"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	query.Set("delete", fmt.Sprint(delete))
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostRoutingQueueUsers: DEPRECATED: use POST /routing/queues/{queueId}/members.  Bulk add or delete up to 100 queue members.
func PostRoutingQueueUsers(
	ctx context.Context,
	c *client.Client,
	queueId string,
	delete bool,
	body []*WritableEntity,
) error {
	path := "/api/v2/routing/queues/{queueId}/users"
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	query.Set("delete", fmt.Sprint(delete))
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
