package outbound

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteOutboundAttemptlimit: Delete attempt limits
func DeleteOutboundAttemptlimit(
	ctx context.Context,
	c *client.Client,
	attemptLimitsId string,
) error {
	path := "/api/v2/outbound/attemptlimits/{attemptLimitsId}"
	path = strings.ReplaceAll(path, "{"+"attemptLimitsId"+"}", url.PathEscape(fmt.Sprint(attemptLimitsId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundCallabletimeset: Delete callable time set
func DeleteOutboundCallabletimeset(
	ctx context.Context,
	c *client.Client,
	callableTimeSetId string,
) error {
	path := "/api/v2/outbound/callabletimesets/{callableTimeSetId}"
	path = strings.ReplaceAll(path, "{"+"callableTimeSetId"+"}", url.PathEscape(fmt.Sprint(callableTimeSetId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundCallanalysisresponseset: Delete a dialer call analysis response set.
func DeleteOutboundCallanalysisresponseset(
	ctx context.Context,
	c *client.Client,
	callAnalysisSetId string,
) error {
	path := "/api/v2/outbound/callanalysisresponsesets/{callAnalysisSetId}"
	path = strings.ReplaceAll(path, "{"+"callAnalysisSetId"+"}", url.PathEscape(fmt.Sprint(callAnalysisSetId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundCampaign: Delete a campaign.
func DeleteOutboundCampaign(
	ctx context.Context,
	c *client.Client,
	campaignId string,
) (*Campaign, error) {
	path := "/api/v2/outbound/campaigns/{campaignId}"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	var out *Campaign
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteOutboundCampaignProgress: Reset campaign progress and recycle the campaign
func DeleteOutboundCampaignProgress(
	ctx context.Context,
	c *client.Client,
	campaignId string,
) error {
	path := "/api/v2/outbound/campaigns/{campaignId}/progress"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundCampaignrule: Delete Campaign Rule
func DeleteOutboundCampaignrule(
	ctx context.Context,
	c *client.Client,
	campaignRuleId string,
) error {
	path := "/api/v2/outbound/campaignrules/{campaignRuleId}"
	path = strings.ReplaceAll(path, "{"+"campaignRuleId"+"}", url.PathEscape(fmt.Sprint(campaignRuleId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundContactlist: Delete a contact list.
func DeleteOutboundContactlist(
	ctx context.Context,
	c *client.Client,
	contactListId string,
) error {
	path := "/api/v2/outbound/contactlists/{contactListId}"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundContactlistContact: Delete a contact.
func DeleteOutboundContactlistContact(
	ctx context.Context,
	c *client.Client,
	contactListId string,
	contactId string,
) error {
	path := "/api/v2/outbound/contactlists/{contactListId}/contacts/{contactId}"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))
	path = strings.ReplaceAll(path, "{"+"contactId"+"}", url.PathEscape(fmt.Sprint(contactId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundContactlistContacts: Delete contacts from a contact list. Only contacts that are not in use by any campaign will be deleted
func DeleteOutboundContactlistContacts(
	ctx context.Context,
	c *client.Client,
	contactListId string,
	contactIds []string,
) error {
	path := "/api/v2/outbound/contactlists/{contactListId}/contacts"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))

	query := url.Values{}
	for _, v := range contactIds {
		if v != "" {
			query.Add("contactIds", v)
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundContactlistfilter: Delete Contact List Filter
func DeleteOutboundContactlistfilter(
	ctx context.Context,
	c *client.Client,
	contactListFilterId string,
) error {
	path := "/api/v2/outbound/contactlistfilters/{contactListFilterId}"
	path = strings.ReplaceAll(path, "{"+"contactListFilterId"+"}", url.PathEscape(fmt.Sprint(contactListFilterId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundContactlists: Delete multiple contact lists.
func DeleteOutboundContactlists(
	ctx context.Context,
	c *client.Client,
	id []string,
) error {
	path := "/api/v2/outbound/contactlists"

	query := url.Values{}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundContactlisttemplate: Delete Contact List Template
func DeleteOutboundContactlisttemplate(
	ctx context.Context,
	c *client.Client,
	contactListTemplateId string,
) error {
	path := "/api/v2/outbound/contactlisttemplates/{contactListTemplateId}"
	path = strings.ReplaceAll(path, "{"+"contactListTemplateId"+"}", url.PathEscape(fmt.Sprint(contactListTemplateId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundContactlisttemplates: Delete multiple contact list templates.
func DeleteOutboundContactlisttemplates(
	ctx context.Context,
	c *client.Client,
	id []string,
) error {
	path := "/api/v2/outbound/contactlisttemplates"

	query := url.Values{}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundDigitalruleset: Delete an Outbound Digital Rule Set
func DeleteOutboundDigitalruleset(
	ctx context.Context,
	c *client.Client,
	digitalRuleSetId string,
) error {
	path := "/api/v2/outbound/digitalrulesets/{digitalRuleSetId}"
	path = strings.ReplaceAll(path, "{"+"digitalRuleSetId"+"}", url.PathEscape(fmt.Sprint(digitalRuleSetId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundDnclist: Delete dialer DNC list
func DeleteOutboundDnclist(
	ctx context.Context,
	c *client.Client,
	dncListId string,
) error {
	path := "/api/v2/outbound/dnclists/{dncListId}"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundDnclistCustomexclusioncolumns: Deletes all or expired custom exclusion column entries from a DNC list.
func DeleteOutboundDnclistCustomexclusioncolumns(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	expiredOnly bool,
) error {
	path := "/api/v2/outbound/dnclists/{dncListId}/customexclusioncolumns"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	query.Set("expiredOnly", fmt.Sprint(expiredOnly))
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundDnclistEmailaddresses: Deletes all or expired email addresses from a DNC list.
func DeleteOutboundDnclistEmailaddresses(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	expiredOnly bool,
) error {
	path := "/api/v2/outbound/dnclists/{dncListId}/emailaddresses"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	query.Set("expiredOnly", fmt.Sprint(expiredOnly))
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundDnclistPhonenumbers: Deletes all or expired phone numbers from a DNC list.
func DeleteOutboundDnclistPhonenumbers(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	expiredOnly bool,
) error {
	path := "/api/v2/outbound/dnclists/{dncListId}/phonenumbers"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	query.Set("expiredOnly", fmt.Sprint(expiredOnly))
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundDnclistWhatsappnumbers: Deletes all or expired whatsApp numbers from a DNC list.
func DeleteOutboundDnclistWhatsappnumbers(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	expiredOnly bool,
) error {
	path := "/api/v2/outbound/dnclists/{dncListId}/whatsappnumbers"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	query.Set("expiredOnly", fmt.Sprint(expiredOnly))
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundFilespecificationtemplate: Delete File Specification Template
func DeleteOutboundFilespecificationtemplate(
	ctx context.Context,
	c *client.Client,
	fileSpecificationTemplateId string,
) error {
	path := "/api/v2/outbound/filespecificationtemplates/{fileSpecificationTemplateId}"
	path = strings.ReplaceAll(path, "{"+"fileSpecificationTemplateId"+"}", url.PathEscape(fmt.Sprint(fileSpecificationTemplateId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundFilespecificationtemplatesBulk: Delete multiple file specification templates.
func DeleteOutboundFilespecificationtemplatesBulk(
	ctx context.Context,
	c *client.Client,
	id []string,
) error {
	path := "/api/v2/outbound/filespecificationtemplates/bulk"

	query := url.Values{}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundImporttemplate: Delete Import Template
func DeleteOutboundImporttemplate(
	ctx context.Context,
	c *client.Client,
	importTemplateId string,
) error {
	path := "/api/v2/outbound/importtemplates/{importTemplateId}"
	path = strings.ReplaceAll(path, "{"+"importTemplateId"+"}", url.PathEscape(fmt.Sprint(importTemplateId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundImporttemplates: Delete multiple import templates.
func DeleteOutboundImporttemplates(
	ctx context.Context,
	c *client.Client,
	id []string,
) error {
	path := "/api/v2/outbound/importtemplates"

	query := url.Values{}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundMessagingcampaign: Delete an Outbound Messaging Campaign
func DeleteOutboundMessagingcampaign(
	ctx context.Context,
	c *client.Client,
	messagingCampaignId string,
) (*MessagingCampaign, error) {
	path := "/api/v2/outbound/messagingcampaigns/{messagingCampaignId}"
	path = strings.ReplaceAll(path, "{"+"messagingCampaignId"+"}", url.PathEscape(fmt.Sprint(messagingCampaignId)))

	query := url.Values{}
	var out *MessagingCampaign
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteOutboundMessagingcampaignProgress: Reset messaging campaign progress and recycle the messaging campaign
func DeleteOutboundMessagingcampaignProgress(
	ctx context.Context,
	c *client.Client,
	messagingCampaignId string,
) error {
	path := "/api/v2/outbound/messagingcampaigns/{messagingCampaignId}/progress"
	path = strings.ReplaceAll(path, "{"+"messagingCampaignId"+"}", url.PathEscape(fmt.Sprint(messagingCampaignId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundRuleset: Delete a Rule Set.
func DeleteOutboundRuleset(
	ctx context.Context,
	c *client.Client,
	ruleSetId string,
) error {
	path := "/api/v2/outbound/rulesets/{ruleSetId}"
	path = strings.ReplaceAll(path, "{"+"ruleSetId"+"}", url.PathEscape(fmt.Sprint(ruleSetId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundSchedulesCampaign: Delete a dialer campaign schedule.
func DeleteOutboundSchedulesCampaign(
	ctx context.Context,
	c *client.Client,
	campaignId string,
) error {
	path := "/api/v2/outbound/schedules/campaigns/{campaignId}"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundSchedulesEmailcampaign: Delete an email campaign schedule.
func DeleteOutboundSchedulesEmailcampaign(
	ctx context.Context,
	c *client.Client,
	emailCampaignId string,
) error {
	path := "/api/v2/outbound/schedules/emailcampaigns/{emailCampaignId}"
	path = strings.ReplaceAll(path, "{"+"emailCampaignId"+"}", url.PathEscape(fmt.Sprint(emailCampaignId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundSchedulesMessagingcampaign: Delete a messaging campaign schedule.
func DeleteOutboundSchedulesMessagingcampaign(
	ctx context.Context,
	c *client.Client,
	messagingCampaignId string,
) error {
	path := "/api/v2/outbound/schedules/messagingcampaigns/{messagingCampaignId}"
	path = strings.ReplaceAll(path, "{"+"messagingCampaignId"+"}", url.PathEscape(fmt.Sprint(messagingCampaignId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundSchedulesSequence: Delete a dialer sequence schedule.
func DeleteOutboundSchedulesSequence(
	ctx context.Context,
	c *client.Client,
	sequenceId string,
) error {
	path := "/api/v2/outbound/schedules/sequences/{sequenceId}"
	path = strings.ReplaceAll(path, "{"+"sequenceId"+"}", url.PathEscape(fmt.Sprint(sequenceId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundSchedulesWhatsappcampaign: Delete a WhatsApp campaign schedule.
func DeleteOutboundSchedulesWhatsappcampaign(
	ctx context.Context,
	c *client.Client,
	whatsAppCampaignId string,
) error {
	path := "/api/v2/outbound/schedules/whatsappcampaigns/{whatsAppCampaignId}"
	path = strings.ReplaceAll(path, "{"+"whatsAppCampaignId"+"}", url.PathEscape(fmt.Sprint(whatsAppCampaignId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundSequence: Delete a dialer campaign sequence.
func DeleteOutboundSequence(
	ctx context.Context,
	c *client.Client,
	sequenceId string,
) error {
	path := "/api/v2/outbound/sequences/{sequenceId}"
	path = strings.ReplaceAll(path, "{"+"sequenceId"+"}", url.PathEscape(fmt.Sprint(sequenceId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetOutboundAttemptlimit: Get attempt limits
func GetOutboundAttemptlimit(
	ctx context.Context,
	c *client.Client,
	attemptLimitsId string,
) (*AttemptLimits, error) {
	path := "/api/v2/outbound/attemptlimits/{attemptLimitsId}"
	path = strings.ReplaceAll(path, "{"+"attemptLimitsId"+"}", url.PathEscape(fmt.Sprint(attemptLimitsId)))

	query := url.Values{}
	var out *AttemptLimits
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundAttemptlimits: Query attempt limits list
func GetOutboundAttemptlimits(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	allowEmptyResult bool,
	filterType string,
	name string,
	sortBy string,
	sortOrder string,
) (*AttemptLimitsEntityListing, error) {
	path := "/api/v2/outbound/attemptlimits"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("allowEmptyResult", fmt.Sprint(allowEmptyResult))
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if name != "" {
		query.Set("name", name)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *AttemptLimitsEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCallabletimeset: Get callable time set
func GetOutboundCallabletimeset(
	ctx context.Context,
	c *client.Client,
	callableTimeSetId string,
) (*CallableTimeSet, error) {
	path := "/api/v2/outbound/callabletimesets/{callableTimeSetId}"
	path = strings.ReplaceAll(path, "{"+"callableTimeSetId"+"}", url.PathEscape(fmt.Sprint(callableTimeSetId)))

	query := url.Values{}
	var out *CallableTimeSet
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCallabletimesets: Query callable time set list
func GetOutboundCallabletimesets(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	allowEmptyResult bool,
	filterType string,
	name string,
	sortBy string,
	sortOrder string,
) (*CallableTimeSetEntityListing, error) {
	path := "/api/v2/outbound/callabletimesets"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("allowEmptyResult", fmt.Sprint(allowEmptyResult))
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if name != "" {
		query.Set("name", name)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *CallableTimeSetEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCallanalysisresponseset: Get a dialer call analysis response set.
func GetOutboundCallanalysisresponseset(
	ctx context.Context,
	c *client.Client,
	callAnalysisSetId string,
) (*ResponseSet, error) {
	path := "/api/v2/outbound/callanalysisresponsesets/{callAnalysisSetId}"
	path = strings.ReplaceAll(path, "{"+"callAnalysisSetId"+"}", url.PathEscape(fmt.Sprint(callAnalysisSetId)))

	query := url.Values{}
	var out *ResponseSet
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCallanalysisresponsesets: Query a list of dialer call analysis response sets.
func GetOutboundCallanalysisresponsesets(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	allowEmptyResult bool,
	filterType string,
	name string,
	sortBy string,
	sortOrder string,
) (*ResponseSetEntityListing, error) {
	path := "/api/v2/outbound/callanalysisresponsesets"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("allowEmptyResult", fmt.Sprint(allowEmptyResult))
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if name != "" {
		query.Set("name", name)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *ResponseSetEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaign: Get dialer campaign.
func GetOutboundCampaign(
	ctx context.Context,
	c *client.Client,
	campaignId string,
) (*Campaign, error) {
	path := "/api/v2/outbound/campaigns/{campaignId}"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	var out *Campaign
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaignAgentownedmappingpreviewResults: Get a preview of how agents will be mapped to this campaign's contact list.
func GetOutboundCampaignAgentownedmappingpreviewResults(
	ctx context.Context,
	c *client.Client,
	campaignId string,
) (*AgentOwnedMappingPreviewListing, error) {
	path := "/api/v2/outbound/campaigns/{campaignId}/agentownedmappingpreview/results"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	var out *AgentOwnedMappingPreviewListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaignDiagnostics: Get campaign diagnostics
func GetOutboundCampaignDiagnostics(
	ctx context.Context,
	c *client.Client,
	campaignId string,
) (*CampaignDiagnostics, error) {
	path := "/api/v2/outbound/campaigns/{campaignId}/diagnostics"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	var out *CampaignDiagnostics
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaignInteractions: Get dialer campaign interactions.
func GetOutboundCampaignInteractions(
	ctx context.Context,
	c *client.Client,
	campaignId string,
) (*CampaignInteractions, error) {
	path := "/api/v2/outbound/campaigns/{campaignId}/interactions"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	var out *CampaignInteractions
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaignLinedistribution: Get line distribution information for campaigns using same Edge Group or Site as given campaign
func GetOutboundCampaignLinedistribution(
	ctx context.Context,
	c *client.Client,
	campaignId string,
	includeOnlyActiveCampaigns bool,
	edgeGroupId string,
	siteId string,
	useWeight bool,
	relativeWeight int,
	outboundLineCount int,
) (*CampaignOutboundLinesDistribution, error) {
	path := "/api/v2/outbound/campaigns/{campaignId}/linedistribution"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	query.Set("includeOnlyActiveCampaigns", fmt.Sprint(includeOnlyActiveCampaigns))
	if edgeGroupId != "" {
		query.Set("edgeGroupId", edgeGroupId)
	}
	if siteId != "" {
		query.Set("siteId", siteId)
	}
	query.Set("useWeight", fmt.Sprint(useWeight))
	query.Set("relativeWeight", fmt.Sprint(relativeWeight))
	query.Set("outboundLineCount", fmt.Sprint(outboundLineCount))
	var out *CampaignOutboundLinesDistribution
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaignProgress: Get campaign progress
func GetOutboundCampaignProgress(
	ctx context.Context,
	c *client.Client,
	campaignId string,
) (*CampaignProgress, error) {
	path := "/api/v2/outbound/campaigns/{campaignId}/progress"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	var out *CampaignProgress
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaignSkillcombinations: Get the remaining and total contact count for each skill combination in a skills campaign
func GetOutboundCampaignSkillcombinations(
	ctx context.Context,
	c *client.Client,
	campaignId string,
	pageNumber int,
	pageSize int,
) (*PagedSkillCombinationListing, error) {
	path := "/api/v2/outbound/campaigns/{campaignId}/skillcombinations"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *PagedSkillCombinationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaignStats: Get statistics about a Dialer Campaign
func GetOutboundCampaignStats(
	ctx context.Context,
	c *client.Client,
	campaignId string,
) (*CampaignStats, error) {
	path := "/api/v2/outbound/campaigns/{campaignId}/stats"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	var out *CampaignStats
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaignrule: Get Campaign Rule
func GetOutboundCampaignrule(
	ctx context.Context,
	c *client.Client,
	campaignRuleId string,
) (*CampaignRule, error) {
	path := "/api/v2/outbound/campaignrules/{campaignRuleId}"
	path = strings.ReplaceAll(path, "{"+"campaignRuleId"+"}", url.PathEscape(fmt.Sprint(campaignRuleId)))

	query := url.Values{}
	var out *CampaignRule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaignrules: Query Campaign Rule list
func GetOutboundCampaignrules(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	allowEmptyResult bool,
	filterType string,
	name string,
	sortBy string,
	sortOrder string,
) (*CampaignRuleEntityListing, error) {
	path := "/api/v2/outbound/campaignrules"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("allowEmptyResult", fmt.Sprint(allowEmptyResult))
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if name != "" {
		query.Set("name", name)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *CampaignRuleEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaigns: Query a list of dialer campaigns.
func GetOutboundCampaigns(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	filterType string,
	name string,
	id []string,
	contactListId string,
	dncListIds string,
	distributionQueueId string,
	edgeGroupId string,
	callAnalysisResponseSetId string,
	divisionId []string,
	sortBy string,
	sortOrder string,
) (*CampaignEntityListing, error) {
	path := "/api/v2/outbound/campaigns"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if contactListId != "" {
		query.Set("contactListId", contactListId)
	}
	if dncListIds != "" {
		query.Set("dncListIds", dncListIds)
	}
	if distributionQueueId != "" {
		query.Set("distributionQueueId", distributionQueueId)
	}
	if edgeGroupId != "" {
		query.Set("edgeGroupId", edgeGroupId)
	}
	if callAnalysisResponseSetId != "" {
		query.Set("callAnalysisResponseSetId", callAnalysisResponseSetId)
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *CampaignEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaignsAll: Query across all types of campaigns by division
func GetOutboundCampaignsAll(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	id []string,
	name string,
	divisionId []string,
	mediaType []string,
	sortOrder string,
) (*CommonCampaignEntityListing, error) {
	path := "/api/v2/outbound/campaigns/all"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	for _, v := range mediaType {
		if v != "" {
			query.Add("mediaType", v)
		}
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *CommonCampaignEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaignsAllDivisionviews: Query across all types of campaigns
func GetOutboundCampaignsAllDivisionviews(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	id []string,
	name string,
	divisionId []string,
	mediaType []string,
	sortOrder string,
) (*CommonCampaignDivisionViewEntityListing, error) {
	path := "/api/v2/outbound/campaigns/all/divisionviews"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	for _, v := range mediaType {
		if v != "" {
			query.Add("mediaType", v)
		}
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *CommonCampaignDivisionViewEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaignsDivisionview: Get a basic Campaign information object
func GetOutboundCampaignsDivisionview(
	ctx context.Context,
	c *client.Client,
	campaignId string,
) (*CampaignDivisionView, error) {
	path := "/api/v2/outbound/campaigns/divisionviews/{campaignId}"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	var out *CampaignDivisionView
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaignsDivisionviews: Query a list of basic Campaign information objects
func GetOutboundCampaignsDivisionviews(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	filterType string,
	name string,
	id []string,
	sortBy string,
	sortOrder string,
) (*CampaignDivisionViewListing, error) {
	path := "/api/v2/outbound/campaigns/divisionviews"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *CampaignDivisionViewListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundContactlist: Get a dialer contact list.
func GetOutboundContactlist(
	ctx context.Context,
	c *client.Client,
	contactListId string,
	includeImportStatus bool,
	includeSize bool,
) (*ContactList, error) {
	path := "/api/v2/outbound/contactlists/{contactListId}"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))

	query := url.Values{}
	query.Set("includeImportStatus", fmt.Sprint(includeImportStatus))
	query.Set("includeSize", fmt.Sprint(includeSize))
	var out *ContactList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundContactlistContact: Get a contact.
func GetOutboundContactlistContact(
	ctx context.Context,
	c *client.Client,
	contactListId string,
	contactId string,
) (*DialerContact, error) {
	path := "/api/v2/outbound/contactlists/{contactListId}/contacts/{contactId}"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))
	path = strings.ReplaceAll(path, "{"+"contactId"+"}", url.PathEscape(fmt.Sprint(contactId)))

	query := url.Values{}
	var out *DialerContact
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundContactlistContactsBulkJob: Get bulk operation job.
func GetOutboundContactlistContactsBulkJob(
	ctx context.Context,
	c *client.Client,
	contactListId string,
	jobId string,
) (*ContactsBulkOperationJob, error) {
	path := "/api/v2/outbound/contactlists/{contactListId}/contacts/bulk/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ContactsBulkOperationJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundContactlistContactsBulkJobs: Get 10 most recent bulk operation jobs associated with contact list.
func GetOutboundContactlistContactsBulkJobs(
	ctx context.Context,
	c *client.Client,
	contactListId string,
) (*ContactsBulkOperationJobListing, error) {
	path := "/api/v2/outbound/contactlists/{contactListId}/contacts/bulk/jobs"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))

	query := url.Values{}
	var out *ContactsBulkOperationJobListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundContactlistExport: Get the URI of a contact list export.
func GetOutboundContactlistExport(
	ctx context.Context,
	c *client.Client,
	contactListId string,
	download string,
) (*ExportUri, error) {
	path := "/api/v2/outbound/contactlists/{contactListId}/export"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))

	query := url.Values{}
	if download != "" {
		query.Set("download", download)
	}
	var out *ExportUri
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundContactlistImportstatus: Get dialer contactList import status.
func GetOutboundContactlistImportstatus(
	ctx context.Context,
	c *client.Client,
	contactListId string,
) (*ImportStatus, error) {
	path := "/api/v2/outbound/contactlists/{contactListId}/importstatus"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))

	query := url.Values{}
	var out *ImportStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundContactlistTimezonemappingpreview: Preview the result of applying Automatic Time Zone Mapping to a contact list
func GetOutboundContactlistTimezonemappingpreview(
	ctx context.Context,
	c *client.Client,
	contactListId string,
) (*TimeZoneMappingPreview, error) {
	path := "/api/v2/outbound/contactlists/{contactListId}/timezonemappingpreview"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))

	query := url.Values{}
	var out *TimeZoneMappingPreview
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundContactlistfilter: Get Contact list filter
func GetOutboundContactlistfilter(
	ctx context.Context,
	c *client.Client,
	contactListFilterId string,
) (*ContactListFilter, error) {
	path := "/api/v2/outbound/contactlistfilters/{contactListFilterId}"
	path = strings.ReplaceAll(path, "{"+"contactListFilterId"+"}", url.PathEscape(fmt.Sprint(contactListFilterId)))

	query := url.Values{}
	var out *ContactListFilter
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundContactlistfilters: Query Contact list filters
func GetOutboundContactlistfilters(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	allowEmptyResult bool,
	filterType string,
	name string,
	sortBy string,
	sortOrder string,
	contactListId string,
) (*ContactListFilterEntityListing, error) {
	path := "/api/v2/outbound/contactlistfilters"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("allowEmptyResult", fmt.Sprint(allowEmptyResult))
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if name != "" {
		query.Set("name", name)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if contactListId != "" {
		query.Set("contactListId", contactListId)
	}
	var out *ContactListFilterEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundContactlists: Query a list of contact lists.
func GetOutboundContactlists(
	ctx context.Context,
	c *client.Client,
	includeImportStatus bool,
	includeSize bool,
	pageSize int,
	pageNumber int,
	allowEmptyResult bool,
	filterType string,
	name string,
	id []string,
	divisionId []string,
	timeZone string,
	dateExpiration []string,
	sortBy string,
	sortOrder string,
) (*ContactListEntityListing, error) {
	path := "/api/v2/outbound/contactlists"

	query := url.Values{}
	query.Set("includeImportStatus", fmt.Sprint(includeImportStatus))
	query.Set("includeSize", fmt.Sprint(includeSize))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("allowEmptyResult", fmt.Sprint(allowEmptyResult))
	if filterType != "" {
		query.Set("filterType", filterType)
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
	if timeZone != "" {
		query.Set("timeZone", timeZone)
	}
	for _, v := range dateExpiration {
		if v != "" {
			query.Add("dateExpiration", v)
		}
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *ContactListEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundContactlistsDivisionview: Get a basic ContactList information object
func GetOutboundContactlistsDivisionview(
	ctx context.Context,
	c *client.Client,
	contactListId string,
	includeImportStatus bool,
	includeSize bool,
) (*ContactListDivisionView, error) {
	path := "/api/v2/outbound/contactlists/divisionviews/{contactListId}"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))

	query := url.Values{}
	query.Set("includeImportStatus", fmt.Sprint(includeImportStatus))
	query.Set("includeSize", fmt.Sprint(includeSize))
	var out *ContactListDivisionView
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundContactlistsDivisionviews: Query a list of simplified contact list objects.
func GetOutboundContactlistsDivisionviews(
	ctx context.Context,
	c *client.Client,
	includeImportStatus bool,
	includeSize bool,
	pageSize int,
	pageNumber int,
	filterType string,
	name string,
	id []string,
	sortBy string,
	sortOrder string,
) (*ContactListDivisionViewListing, error) {
	path := "/api/v2/outbound/contactlists/divisionviews"

	query := url.Values{}
	query.Set("includeImportStatus", fmt.Sprint(includeImportStatus))
	query.Set("includeSize", fmt.Sprint(includeSize))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *ContactListDivisionViewListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundContactlisttemplate: Get Contact List Template
func GetOutboundContactlisttemplate(
	ctx context.Context,
	c *client.Client,
	contactListTemplateId string,
) (*ContactListTemplate, error) {
	path := "/api/v2/outbound/contactlisttemplates/{contactListTemplateId}"
	path = strings.ReplaceAll(path, "{"+"contactListTemplateId"+"}", url.PathEscape(fmt.Sprint(contactListTemplateId)))

	query := url.Values{}
	var out *ContactListTemplate
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundContactlisttemplates: Query a list of contact list templates
func GetOutboundContactlisttemplates(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	allowEmptyResult bool,
	filterType string,
	name string,
	timeZone string,
	sortBy string,
	sortOrder string,
) (*ContactListTemplateEntityListing, error) {
	path := "/api/v2/outbound/contactlisttemplates"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("allowEmptyResult", fmt.Sprint(allowEmptyResult))
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if name != "" {
		query.Set("name", name)
	}
	if timeZone != "" {
		query.Set("timeZone", timeZone)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *ContactListTemplateEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundDiagnosticsCampaignSummary: Get diagnostic summary for a single campaign
func GetOutboundDiagnosticsCampaignSummary(
	ctx context.Context,
	c *client.Client,
	campaignId string,
	start string,
	end string,
) (*CampaignDiagnosticSummary, error) {
	path := "/api/v2/outbound/diagnostics/campaigns/{campaignId}/summary"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	if start != "" {
		query.Set("start", start)
	}
	if end != "" {
		query.Set("end", end)
	}
	var out *CampaignDiagnosticSummary
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundDigitalruleset: Get an Outbound Digital Rule Set
func GetOutboundDigitalruleset(
	ctx context.Context,
	c *client.Client,
	digitalRuleSetId string,
) (*DigitalRuleSet, error) {
	path := "/api/v2/outbound/digitalrulesets/{digitalRuleSetId}"
	path = strings.ReplaceAll(path, "{"+"digitalRuleSetId"+"}", url.PathEscape(fmt.Sprint(digitalRuleSetId)))

	query := url.Values{}
	var out *DigitalRuleSet
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundDigitalrulesets: Query a list of Outbound Digital Rule Sets
func GetOutboundDigitalrulesets(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	sortOrder string,
	name string,
	id []string,
) (*DigitalRuleSetEntityListing, error) {
	path := "/api/v2/outbound/digitalrulesets"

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
	var out *DigitalRuleSetEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundDnclist: Get dialer DNC list
func GetOutboundDnclist(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	includeImportStatus bool,
	includeSize bool,
) (*DncList, error) {
	path := "/api/v2/outbound/dnclists/{dncListId}"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	query.Set("includeImportStatus", fmt.Sprint(includeImportStatus))
	query.Set("includeSize", fmt.Sprint(includeSize))
	var out *DncList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundDnclistExport: Get the URI of a DNC list export.
func GetOutboundDnclistExport(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	download string,
) (*ExportUri, error) {
	path := "/api/v2/outbound/dnclists/{dncListId}/export"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	if download != "" {
		query.Set("download", download)
	}
	var out *ExportUri
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundDnclistImportstatus: Get dialer dncList import status.
func GetOutboundDnclistImportstatus(
	ctx context.Context,
	c *client.Client,
	dncListId string,
) (*ImportStatus, error) {
	path := "/api/v2/outbound/dnclists/{dncListId}/importstatus"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	var out *ImportStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundDnclists: Query dialer DNC lists
func GetOutboundDnclists(
	ctx context.Context,
	c *client.Client,
	includeImportStatus bool,
	includeSize bool,
	pageSize int,
	pageNumber int,
	allowEmptyResult bool,
	filterType string,
	name string,
	dncSourceType string,
	divisionId []string,
	sortBy string,
	sortOrder string,
) (*DncListEntityListing, error) {
	path := "/api/v2/outbound/dnclists"

	query := url.Values{}
	query.Set("includeImportStatus", fmt.Sprint(includeImportStatus))
	query.Set("includeSize", fmt.Sprint(includeSize))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("allowEmptyResult", fmt.Sprint(allowEmptyResult))
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if name != "" {
		query.Set("name", name)
	}
	if dncSourceType != "" {
		query.Set("dncSourceType", dncSourceType)
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *DncListEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundDnclistsDivisionview: Get a basic DncList information object
func GetOutboundDnclistsDivisionview(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	includeImportStatus bool,
	includeSize bool,
) (*DncListDivisionView, error) {
	path := "/api/v2/outbound/dnclists/divisionviews/{dncListId}"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	query.Set("includeImportStatus", fmt.Sprint(includeImportStatus))
	query.Set("includeSize", fmt.Sprint(includeSize))
	var out *DncListDivisionView
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundDnclistsDivisionviews: Query a list of simplified dnc list objects.
func GetOutboundDnclistsDivisionviews(
	ctx context.Context,
	c *client.Client,
	includeImportStatus bool,
	includeSize bool,
	pageSize int,
	pageNumber int,
	filterType string,
	name string,
	dncSourceType string,
	id []string,
	sortBy string,
	sortOrder string,
) (*DncListDivisionViewListing, error) {
	path := "/api/v2/outbound/dnclists/divisionviews"

	query := url.Values{}
	query.Set("includeImportStatus", fmt.Sprint(includeImportStatus))
	query.Set("includeSize", fmt.Sprint(includeSize))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if name != "" {
		query.Set("name", name)
	}
	if dncSourceType != "" {
		query.Set("dncSourceType", dncSourceType)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *DncListDivisionViewListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundEvent: Get Dialer Event
func GetOutboundEvent(
	ctx context.Context,
	c *client.Client,
	eventId string,
) (*EventLog, error) {
	path := "/api/v2/outbound/events/{eventId}"
	path = strings.ReplaceAll(path, "{"+"eventId"+"}", url.PathEscape(fmt.Sprint(eventId)))

	query := url.Values{}
	var out *EventLog
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundEvents: Query Event Logs
func GetOutboundEvents(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	filterType string,
	category string,
	level string,
	sortBy string,
	sortOrder string,
) (*DialerEventEntityListing, error) {
	path := "/api/v2/outbound/events"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if category != "" {
		query.Set("category", category)
	}
	if level != "" {
		query.Set("level", level)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *DialerEventEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundFilespecificationtemplate: Get File Specification Template
func GetOutboundFilespecificationtemplate(
	ctx context.Context,
	c *client.Client,
	fileSpecificationTemplateId string,
) (*FileSpecificationTemplate, error) {
	path := "/api/v2/outbound/filespecificationtemplates/{fileSpecificationTemplateId}"
	path = strings.ReplaceAll(path, "{"+"fileSpecificationTemplateId"+"}", url.PathEscape(fmt.Sprint(fileSpecificationTemplateId)))

	query := url.Values{}
	var out *FileSpecificationTemplate
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundFilespecificationtemplates: Query File Specification Templates
func GetOutboundFilespecificationtemplates(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	allowEmptyResult bool,
	filterType string,
	name string,
	sortBy string,
	sortOrder string,
) (*FileSpecificationTemplateEntityListing, error) {
	path := "/api/v2/outbound/filespecificationtemplates"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("allowEmptyResult", fmt.Sprint(allowEmptyResult))
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if name != "" {
		query.Set("name", name)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *FileSpecificationTemplateEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundImporttemplate: Get Import Template
func GetOutboundImporttemplate(
	ctx context.Context,
	c *client.Client,
	importTemplateId string,
	includeImportStatus bool,
) (*ImportTemplate, error) {
	path := "/api/v2/outbound/importtemplates/{importTemplateId}"
	path = strings.ReplaceAll(path, "{"+"importTemplateId"+"}", url.PathEscape(fmt.Sprint(importTemplateId)))

	query := url.Values{}
	query.Set("includeImportStatus", fmt.Sprint(includeImportStatus))
	var out *ImportTemplate
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundImporttemplateImportstatus: Get the import status for an import template.
func GetOutboundImporttemplateImportstatus(
	ctx context.Context,
	c *client.Client,
	importTemplateId string,
	listNamePrefix string,
) (*ImportStatus, error) {
	path := "/api/v2/outbound/importtemplates/{importTemplateId}/importstatus"
	path = strings.ReplaceAll(path, "{"+"importTemplateId"+"}", url.PathEscape(fmt.Sprint(importTemplateId)))

	query := url.Values{}
	if listNamePrefix != "" {
		query.Set("listNamePrefix", listNamePrefix)
	}
	var out *ImportStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundImporttemplates: Query Import Templates
func GetOutboundImporttemplates(
	ctx context.Context,
	c *client.Client,
	includeImportStatus bool,
	pageSize int,
	pageNumber int,
	allowEmptyResult bool,
	filterType string,
	name string,
	sortBy string,
	sortOrder string,
	contactListTemplateId string,
) (*ImportTemplateEntityListing, error) {
	path := "/api/v2/outbound/importtemplates"

	query := url.Values{}
	query.Set("includeImportStatus", fmt.Sprint(includeImportStatus))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("allowEmptyResult", fmt.Sprint(allowEmptyResult))
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if name != "" {
		query.Set("name", name)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if contactListTemplateId != "" {
		query.Set("contactListTemplateId", contactListTemplateId)
	}
	var out *ImportTemplateEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundMessagingcampaign: Get an Outbound Messaging Campaign
func GetOutboundMessagingcampaign(
	ctx context.Context,
	c *client.Client,
	messagingCampaignId string,
) (*MessagingCampaign, error) {
	path := "/api/v2/outbound/messagingcampaigns/{messagingCampaignId}"
	path = strings.ReplaceAll(path, "{"+"messagingCampaignId"+"}", url.PathEscape(fmt.Sprint(messagingCampaignId)))

	query := url.Values{}
	var out *MessagingCampaign
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundMessagingcampaignDiagnostics: Get messaging campaign diagnostics
func GetOutboundMessagingcampaignDiagnostics(
	ctx context.Context,
	c *client.Client,
	messagingCampaignId string,
) (*MessagingCampaignDiagnostics, error) {
	path := "/api/v2/outbound/messagingcampaigns/{messagingCampaignId}/diagnostics"
	path = strings.ReplaceAll(path, "{"+"messagingCampaignId"+"}", url.PathEscape(fmt.Sprint(messagingCampaignId)))

	query := url.Values{}
	var out *MessagingCampaignDiagnostics
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundMessagingcampaignProgress: Get messaging campaign's progress
func GetOutboundMessagingcampaignProgress(
	ctx context.Context,
	c *client.Client,
	messagingCampaignId string,
) (*CampaignProgress, error) {
	path := "/api/v2/outbound/messagingcampaigns/{messagingCampaignId}/progress"
	path = strings.ReplaceAll(path, "{"+"messagingCampaignId"+"}", url.PathEscape(fmt.Sprint(messagingCampaignId)))

	query := url.Values{}
	var out *CampaignProgress
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundMessagingcampaigns: Query a list of Messaging Campaigns
func GetOutboundMessagingcampaigns(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	sortOrder string,
	name string,
	contactListId string,
	divisionId []string,
	pType string,
	senderSmsPhoneNumber string,
	id []string,
	contentTemplateId string,
	campaignStatus string,
	ruleSetIds []string,
) (*MessagingCampaignEntityListing, error) {
	path := "/api/v2/outbound/messagingcampaigns"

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
	if contactListId != "" {
		query.Set("contactListId", contactListId)
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	if pType != "" {
		query.Set("type", pType)
	}
	if senderSmsPhoneNumber != "" {
		query.Set("senderSmsPhoneNumber", senderSmsPhoneNumber)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if contentTemplateId != "" {
		query.Set("contentTemplateId", contentTemplateId)
	}
	if campaignStatus != "" {
		query.Set("campaignStatus", campaignStatus)
	}
	for _, v := range ruleSetIds {
		if v != "" {
			query.Add("ruleSetIds", v)
		}
	}
	var out *MessagingCampaignEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundMessagingcampaignsDivisionview: Get a basic Messaging Campaign information object
func GetOutboundMessagingcampaignsDivisionview(
	ctx context.Context,
	c *client.Client,
	messagingCampaignId string,
) (*MessagingCampaignDivisionView, error) {
	path := "/api/v2/outbound/messagingcampaigns/divisionviews/{messagingCampaignId}"
	path = strings.ReplaceAll(path, "{"+"messagingCampaignId"+"}", url.PathEscape(fmt.Sprint(messagingCampaignId)))

	query := url.Values{}
	var out *MessagingCampaignDivisionView
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundMessagingcampaignsDivisionviews: Query a list of basic Messaging Campaign information objects
func GetOutboundMessagingcampaignsDivisionviews(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortOrder string,
	name string,
	pType string,
	id []string,
	senderSmsPhoneNumber string,
	contentTemplateId string,
	campaignStatus string,
) (*MessagingCampaignDivisionViewEntityListing, error) {
	path := "/api/v2/outbound/messagingcampaigns/divisionviews"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if name != "" {
		query.Set("name", name)
	}
	if pType != "" {
		query.Set("type", pType)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if senderSmsPhoneNumber != "" {
		query.Set("senderSmsPhoneNumber", senderSmsPhoneNumber)
	}
	if contentTemplateId != "" {
		query.Set("contentTemplateId", contentTemplateId)
	}
	if campaignStatus != "" {
		query.Set("campaignStatus", campaignStatus)
	}
	var out *MessagingCampaignDivisionViewEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundRuleset: Get a Rule Set by ID.
func GetOutboundRuleset(
	ctx context.Context,
	c *client.Client,
	ruleSetId string,
) (*RuleSet, error) {
	path := "/api/v2/outbound/rulesets/{ruleSetId}"
	path = strings.ReplaceAll(path, "{"+"ruleSetId"+"}", url.PathEscape(fmt.Sprint(ruleSetId)))

	query := url.Values{}
	var out *RuleSet
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundRulesets: Query a list of Rule Sets.
func GetOutboundRulesets(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	allowEmptyResult bool,
	filterType string,
	name string,
	sortBy string,
	sortOrder string,
) (*RuleSetEntityListing, error) {
	path := "/api/v2/outbound/rulesets"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("allowEmptyResult", fmt.Sprint(allowEmptyResult))
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if name != "" {
		query.Set("name", name)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *RuleSetEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundSchedulesCampaign: Get a dialer campaign schedule.
func GetOutboundSchedulesCampaign(
	ctx context.Context,
	c *client.Client,
	campaignId string,
) (*CampaignSchedule, error) {
	path := "/api/v2/outbound/schedules/campaigns/{campaignId}"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	var out *CampaignSchedule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundSchedulesCampaigns: Query for a list of dialer campaign schedules.
func GetOutboundSchedulesCampaigns(
	ctx context.Context,
	c *client.Client,
) ([]*CampaignSchedule, error) {
	path := "/api/v2/outbound/schedules/campaigns"

	query := url.Values{}
	var out []*CampaignSchedule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundSchedulesEmailcampaign: Get an email campaign schedule.
func GetOutboundSchedulesEmailcampaign(
	ctx context.Context,
	c *client.Client,
	emailCampaignId string,
) (*EmailCampaignSchedule, error) {
	path := "/api/v2/outbound/schedules/emailcampaigns/{emailCampaignId}"
	path = strings.ReplaceAll(path, "{"+"emailCampaignId"+"}", url.PathEscape(fmt.Sprint(emailCampaignId)))

	query := url.Values{}
	var out *EmailCampaignSchedule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundSchedulesEmailcampaigns: Query for a list of email campaign schedules.
func GetOutboundSchedulesEmailcampaigns(
	ctx context.Context,
	c *client.Client,
) (*EmailCampaignScheduleEntityListing, error) {
	path := "/api/v2/outbound/schedules/emailcampaigns"

	query := url.Values{}
	var out *EmailCampaignScheduleEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundSchedulesMessagingcampaign: Get a messaging campaign schedule.
func GetOutboundSchedulesMessagingcampaign(
	ctx context.Context,
	c *client.Client,
	messagingCampaignId string,
) (*MessagingCampaignSchedule, error) {
	path := "/api/v2/outbound/schedules/messagingcampaigns/{messagingCampaignId}"
	path = strings.ReplaceAll(path, "{"+"messagingCampaignId"+"}", url.PathEscape(fmt.Sprint(messagingCampaignId)))

	query := url.Values{}
	var out *MessagingCampaignSchedule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundSchedulesMessagingcampaigns: Query for a list of messaging campaign schedules.
func GetOutboundSchedulesMessagingcampaigns(
	ctx context.Context,
	c *client.Client,
) (*MessagingCampaignScheduleEntityListing, error) {
	path := "/api/v2/outbound/schedules/messagingcampaigns"

	query := url.Values{}
	var out *MessagingCampaignScheduleEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundSchedulesSequence: Get a dialer sequence schedule.
func GetOutboundSchedulesSequence(
	ctx context.Context,
	c *client.Client,
	sequenceId string,
) (*SequenceSchedule, error) {
	path := "/api/v2/outbound/schedules/sequences/{sequenceId}"
	path = strings.ReplaceAll(path, "{"+"sequenceId"+"}", url.PathEscape(fmt.Sprint(sequenceId)))

	query := url.Values{}
	var out *SequenceSchedule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundSchedulesSequences: Query for a list of dialer sequence schedules.
func GetOutboundSchedulesSequences(
	ctx context.Context,
	c *client.Client,
) ([]*SequenceSchedule, error) {
	path := "/api/v2/outbound/schedules/sequences"

	query := url.Values{}
	var out []*SequenceSchedule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundSchedulesWhatsappcampaign: Get a WhatsApp campaign schedule.
func GetOutboundSchedulesWhatsappcampaign(
	ctx context.Context,
	c *client.Client,
	whatsAppCampaignId string,
) (*WhatsAppCampaignSchedule, error) {
	path := "/api/v2/outbound/schedules/whatsappcampaigns/{whatsAppCampaignId}"
	path = strings.ReplaceAll(path, "{"+"whatsAppCampaignId"+"}", url.PathEscape(fmt.Sprint(whatsAppCampaignId)))

	query := url.Values{}
	var out *WhatsAppCampaignSchedule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundSchedulesWhatsappcampaigns: Query for a list of WhatsApp campaign schedules.
func GetOutboundSchedulesWhatsappcampaigns(
	ctx context.Context,
	c *client.Client,
) (*WhatsAppCampaignScheduleEntityListing, error) {
	path := "/api/v2/outbound/schedules/whatsappcampaigns"

	query := url.Values{}
	var out *WhatsAppCampaignScheduleEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundSequence: Get a dialer campaign sequence.
func GetOutboundSequence(
	ctx context.Context,
	c *client.Client,
	sequenceId string,
) (*CampaignSequence, error) {
	path := "/api/v2/outbound/sequences/{sequenceId}"
	path = strings.ReplaceAll(path, "{"+"sequenceId"+"}", url.PathEscape(fmt.Sprint(sequenceId)))

	query := url.Values{}
	var out *CampaignSequence
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundSequences: Query a list of dialer campaign sequences.
func GetOutboundSequences(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	allowEmptyResult bool,
	filterType string,
	name string,
	sortBy string,
	sortOrder string,
) (*CampaignSequenceEntityListing, error) {
	path := "/api/v2/outbound/sequences"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("allowEmptyResult", fmt.Sprint(allowEmptyResult))
	if filterType != "" {
		query.Set("filterType", filterType)
	}
	if name != "" {
		query.Set("name", name)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *CampaignSequenceEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundSettings: Get the outbound settings for this organization
func GetOutboundSettings(
	ctx context.Context,
	c *client.Client,
) (*OutboundSettings, error) {
	path := "/api/v2/outbound/settings"

	query := url.Values{}
	var out *OutboundSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundWrapupcodemappings: Get the Dialer wrap up code mapping.
func GetOutboundWrapupcodemappings(
	ctx context.Context,
	c *client.Client,
) (*WrapUpCodeMapping, error) {
	path := "/api/v2/outbound/wrapupcodemappings"

	query := url.Values{}
	var out *WrapUpCodeMapping
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchOutboundCampaign: Update a campaign.
func PatchOutboundCampaign(
	ctx context.Context,
	c *client.Client,
	campaignId string,
	body *CampaignPatchRequest,
) error {
	path := "/api/v2/outbound/campaigns/{campaignId}"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchOutboundDnclistCustomexclusioncolumns: Add entries to or delete entries from a DNC list.
func PatchOutboundDnclistCustomexclusioncolumns(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	body *DncPatchCustomExclusionColumnsRequest,
) error {
	path := "/api/v2/outbound/dnclists/{dncListId}/customexclusioncolumns"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchOutboundDnclistEmailaddresses: Add emails to or Delete emails from a DNC list.
func PatchOutboundDnclistEmailaddresses(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	body *DncPatchEmailsRequest,
) error {
	path := "/api/v2/outbound/dnclists/{dncListId}/emailaddresses"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchOutboundDnclistPhonenumbers: Add numbers to or delete numbers from a DNC list.
func PatchOutboundDnclistPhonenumbers(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	body *DncPatchPhoneNumbersRequest,
) error {
	path := "/api/v2/outbound/dnclists/{dncListId}/phonenumbers"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchOutboundDnclistWhatsappnumbers: Add entries to or delete entries from a DNC list.
func PatchOutboundDnclistWhatsappnumbers(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	body *DncPatchWhatsAppNumbersRequest,
) error {
	path := "/api/v2/outbound/dnclists/{dncListId}/whatsappnumbers"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchOutboundSettings: Update the outbound settings for this organization
func PatchOutboundSettings(
	ctx context.Context,
	c *client.Client,
	useMaxCallsPerAgentDecimal bool,
	body *OutboundSettings,
) error {
	path := "/api/v2/outbound/settings"

	query := url.Values{}
	query.Set("useMaxCallsPerAgentDecimal", fmt.Sprint(useMaxCallsPerAgentDecimal))
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PostOutboundAttemptlimits: Create attempt limits
func PostOutboundAttemptlimits(
	ctx context.Context,
	c *client.Client,
	body *AttemptLimits,
) (*AttemptLimits, error) {
	path := "/api/v2/outbound/attemptlimits"

	query := url.Values{}
	var out *AttemptLimits
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundCallabletimesets: Create callable time set
func PostOutboundCallabletimesets(
	ctx context.Context,
	c *client.Client,
	body *CallableTimeSet,
) (*CallableTimeSet, error) {
	path := "/api/v2/outbound/callabletimesets"

	query := url.Values{}
	var out *CallableTimeSet
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundCallanalysisresponsesets: Create a dialer call analysis response set.
func PostOutboundCallanalysisresponsesets(
	ctx context.Context,
	c *client.Client,
	body *ResponseSet,
) (*ResponseSet, error) {
	path := "/api/v2/outbound/callanalysisresponsesets"

	query := url.Values{}
	var out *ResponseSet
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundCampaignAgentownedmappingpreview: Initiate request for a preview of how agents will be mapped to this campaign's contact list.
func PostOutboundCampaignAgentownedmappingpreview(
	ctx context.Context,
	c *client.Client,
	campaignId string,
) (*Empty, error) {
	path := "/api/v2/outbound/campaigns/{campaignId}/agentownedmappingpreview"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundCampaignCallbackSchedule: Schedule a Callback for a Dialer Campaign (Deprecated)
func PostOutboundCampaignCallbackSchedule(
	ctx context.Context,
	c *client.Client,
	campaignId string,
	body *ContactCallbackRequest,
) (*ContactCallbackRequest, error) {
	path := "/api/v2/outbound/campaigns/{campaignId}/callback/schedule"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	var out *ContactCallbackRequest
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundCampaignStart: Start the campaign
func PostOutboundCampaignStart(
	ctx context.Context,
	c *client.Client,
	campaignId string,
) error {
	path := "/api/v2/outbound/campaigns/{campaignId}/start"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, nil, nil)
}

// PostOutboundCampaignStop: Stop the campaign
func PostOutboundCampaignStop(
	ctx context.Context,
	c *client.Client,
	campaignId string,
) error {
	path := "/api/v2/outbound/campaigns/{campaignId}/stop"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, nil, nil)
}

// PostOutboundCampaignrules: Create Campaign Rule
func PostOutboundCampaignrules(
	ctx context.Context,
	c *client.Client,
	body *CampaignRule,
) (*CampaignRule, error) {
	path := "/api/v2/outbound/campaignrules"

	query := url.Values{}
	var out *CampaignRule
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundCampaigns: Create a campaign.
func PostOutboundCampaigns(
	ctx context.Context,
	c *client.Client,
	useMaxCallsPerAgentDecimal bool,
	body *Campaign,
) (*Campaign, error) {
	path := "/api/v2/outbound/campaigns"

	query := url.Values{}
	query.Set("useMaxCallsPerAgentDecimal", fmt.Sprint(useMaxCallsPerAgentDecimal))
	var out *Campaign
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundCampaignsPerformanceQuery: Get performance data for a list of campaigns
func PostOutboundCampaignsPerformanceQuery(
	ctx context.Context,
	c *client.Client,
	body []string,
) (*CampaignPerformanceDataListing, error) {
	path := "/api/v2/outbound/campaigns/performance/query"

	query := url.Values{}
	var out *CampaignPerformanceDataListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundCampaignsProgress: Get progress for a list of campaigns
func PostOutboundCampaignsProgress(
	ctx context.Context,
	c *client.Client,
	body []string,
) ([]*CampaignProgress, error) {
	path := "/api/v2/outbound/campaigns/progress"

	query := url.Values{}
	var out []*CampaignProgress
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundContactlistClear: Deletes all contacts out of a list. All outstanding recalls or rule-scheduled callbacks for non-preview campaigns configured with the contactlist will be cancelled.
func PostOutboundContactlistClear(
	ctx context.Context,
	c *client.Client,
	contactListId string,
) error {
	path := "/api/v2/outbound/contactlists/{contactListId}/clear"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, nil, nil)
}

// PostOutboundContactlistContacts: Add contacts to a contact list.
func PostOutboundContactlistContacts(
	ctx context.Context,
	c *client.Client,
	contactListId string,
	priority bool,
	clearSystemData bool,
	doNotQueue bool,
	body []*WritableDialerContact,
) ([]*DialerContact, error) {
	path := "/api/v2/outbound/contactlists/{contactListId}/contacts"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))

	query := url.Values{}
	query.Set("priority", fmt.Sprint(priority))
	query.Set("clearSystemData", fmt.Sprint(clearSystemData))
	query.Set("doNotQueue", fmt.Sprint(doNotQueue))
	var out []*DialerContact
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundContactlistContactsBulk: Get contacts from a contact list.
func PostOutboundContactlistContactsBulk(
	ctx context.Context,
	c *client.Client,
	contactListId string,
	body []string,
) ([]*DialerContact, error) {
	path := "/api/v2/outbound/contactlists/{contactListId}/contacts/bulk"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))

	query := url.Values{}
	var out []*DialerContact
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundContactlistContactsBulkRemove: Start an async job to delete contacts using a filter.
func PostOutboundContactlistContactsBulkRemove(
	ctx context.Context,
	c *client.Client,
	contactListId string,
	body *ContactBulkSearchParameters,
) (*ContactsBulkOperationJob, error) {
	path := "/api/v2/outbound/contactlists/{contactListId}/contacts/bulk/remove"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))

	query := url.Values{}
	var out *ContactsBulkOperationJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundContactlistContactsBulkUpdate: Start an async job to bulk edit contacts.
func PostOutboundContactlistContactsBulkUpdate(
	ctx context.Context,
	c *client.Client,
	contactListId string,
	body *ContactBulkEditRequest,
) (*ContactsBulkOperationJob, error) {
	path := "/api/v2/outbound/contactlists/{contactListId}/contacts/bulk/update"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))

	query := url.Values{}
	var out *ContactsBulkOperationJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundContactlistContactsSearch: Query contacts from a contact list.
func PostOutboundContactlistContactsSearch(
	ctx context.Context,
	c *client.Client,
	contactListId string,
	body *ContactListingRequest,
) (*ContactListingResponse, error) {
	path := "/api/v2/outbound/contactlists/{contactListId}/contacts/search"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))

	query := url.Values{}
	var out *ContactListingResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundContactlistExport: Initiate the export of a contact list.
func PostOutboundContactlistExport(
	ctx context.Context,
	c *client.Client,
	contactListId string,
	body *ContactsExportRequest,
) (*DomainEntityRef, error) {
	path := "/api/v2/outbound/contactlists/{contactListId}/export"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))

	query := url.Values{}
	var out *DomainEntityRef
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundContactlistfilters: Create Contact List Filter
func PostOutboundContactlistfilters(
	ctx context.Context,
	c *client.Client,
	body *ContactListFilter,
) (*ContactListFilter, error) {
	path := "/api/v2/outbound/contactlistfilters"

	query := url.Values{}
	var out *ContactListFilter
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundContactlistfiltersBulkRetrieve: Retrieve multiple contact list filters
func PostOutboundContactlistfiltersBulkRetrieve(
	ctx context.Context,
	c *client.Client,
	body *ContactListFilterBulkRetrieveBody,
) (*ContactListFilterEntityListing, error) {
	path := "/api/v2/outbound/contactlistfilters/bulk/retrieve"

	query := url.Values{}
	var out *ContactListFilterEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundContactlistfiltersPreview: Get a preview of the output of a contact list filter
func PostOutboundContactlistfiltersPreview(
	ctx context.Context,
	c *client.Client,
	body *ContactListFilter,
) (*FilterPreviewResponse, error) {
	path := "/api/v2/outbound/contactlistfilters/preview"

	query := url.Values{}
	var out *FilterPreviewResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundContactlists: Create a contact List.
func PostOutboundContactlists(
	ctx context.Context,
	c *client.Client,
	body *ContactList,
) (*ContactList, error) {
	path := "/api/v2/outbound/contactlists"

	query := url.Values{}
	var out *ContactList
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundContactlistsBulkUpdate: Bulk update contact lists.
func PostOutboundContactlistsBulkUpdate(
	ctx context.Context,
	c *client.Client,
	body *ContactListsBulkEditRequest,
) (*ContactListsBulkEditResponse, error) {
	path := "/api/v2/outbound/contactlists/bulk/update"

	query := url.Values{}
	var out *ContactListsBulkEditResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundContactlistsUploads: Generate presigned upload URL for contact list.
func PostOutboundContactlistsUploads(
	ctx context.Context,
	c *client.Client,
	body *ContactListUploadUrlRequest,
) (*UploadUrlResponse, error) {
	path := "/api/v2/outbound/contactlists/uploads"

	query := url.Values{}
	var out *UploadUrlResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundContactlisttemplates: Create Contact List Template
func PostOutboundContactlisttemplates(
	ctx context.Context,
	c *client.Client,
	body *ContactListTemplate,
) (*ContactListTemplate, error) {
	path := "/api/v2/outbound/contactlisttemplates"

	query := url.Values{}
	var out *ContactListTemplate
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundContactlisttemplatesBulkAdd: Add multiple contact list templates
func PostOutboundContactlisttemplatesBulkAdd(
	ctx context.Context,
	c *client.Client,
	body []*ContactListTemplate,
) (*ContactListTemplateEntityListing, error) {
	path := "/api/v2/outbound/contactlisttemplates/bulk/add"

	query := url.Values{}
	var out *ContactListTemplateEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundContactlisttemplatesBulkRetrieve: Get multiple contact list templates
func PostOutboundContactlisttemplatesBulkRetrieve(
	ctx context.Context,
	c *client.Client,
	body *ContactListTemplateBulkRetrieveBody,
) (*ContactListTemplateEntityListing, error) {
	path := "/api/v2/outbound/contactlisttemplates/bulk/retrieve"

	query := url.Values{}
	var out *ContactListTemplateEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundConversationDnc: Add phone numbers to a Dialer DNC list.
func PostOutboundConversationDnc(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) error {
	path := "/api/v2/outbound/conversations/{conversationId}/dnc"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, nil, nil)
}

// PostOutboundDigitalrulesets: Create an Outbound Digital Rule Set
func PostOutboundDigitalrulesets(
	ctx context.Context,
	c *client.Client,
	body *DigitalRuleSet,
) (*DigitalRuleSet, error) {
	path := "/api/v2/outbound/digitalrulesets"

	query := url.Values{}
	var out *DigitalRuleSet
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundDnclistEmailaddresses: Add email addresses to a DNC list.
func PostOutboundDnclistEmailaddresses(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	body []string,
) error {
	path := "/api/v2/outbound/dnclists/{dncListId}/emailaddresses"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostOutboundDnclistExport: Initiate the export of a dnc list.
func PostOutboundDnclistExport(
	ctx context.Context,
	c *client.Client,
	dncListId string,
) (*DomainEntityRef, error) {
	path := "/api/v2/outbound/dnclists/{dncListId}/export"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	var out *DomainEntityRef
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundDnclistPhonenumbers: Add phone numbers to a DNC list.
func PostOutboundDnclistPhonenumbers(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	expirationDateTime string,
	body []string,
) error {
	path := "/api/v2/outbound/dnclists/{dncListId}/phonenumbers"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	if expirationDateTime != "" {
		query.Set("expirationDateTime", expirationDateTime)
	}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostOutboundDnclists: Create dialer DNC list
func PostOutboundDnclists(
	ctx context.Context,
	c *client.Client,
	body *DncListCreate,
) (*DncList, error) {
	path := "/api/v2/outbound/dnclists"

	query := url.Values{}
	var out *DncList
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundDnclistsUploads: Generate presigned upload URL for dnc list.
func PostOutboundDnclistsUploads(
	ctx context.Context,
	c *client.Client,
	body *DNCListUploadUrlRequest,
) (*UploadUrlResponse, error) {
	path := "/api/v2/outbound/dnclists/uploads"

	query := url.Values{}
	var out *UploadUrlResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundFilespecificationtemplates: Create File Specification Template
func PostOutboundFilespecificationtemplates(
	ctx context.Context,
	c *client.Client,
	body *FileSpecificationTemplate,
) (*FileSpecificationTemplate, error) {
	path := "/api/v2/outbound/filespecificationtemplates"

	query := url.Values{}
	var out *FileSpecificationTemplate
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundImporttemplates: Create Import Template
func PostOutboundImporttemplates(
	ctx context.Context,
	c *client.Client,
	body *ImportTemplate,
) (*ImportTemplate, error) {
	path := "/api/v2/outbound/importtemplates"

	query := url.Values{}
	var out *ImportTemplate
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundImporttemplatesBulkAdd: Add multiple import templates
func PostOutboundImporttemplatesBulkAdd(
	ctx context.Context,
	c *client.Client,
	body []*ImportTemplate,
) (*ImportTemplateEntityListing, error) {
	path := "/api/v2/outbound/importtemplates/bulk/add"

	query := url.Values{}
	var out *ImportTemplateEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundMessagingcampaignStart: Start the campaign
func PostOutboundMessagingcampaignStart(
	ctx context.Context,
	c *client.Client,
	messagingCampaignId string,
) error {
	path := "/api/v2/outbound/messagingcampaigns/{messagingCampaignId}/start"
	path = strings.ReplaceAll(path, "{"+"messagingCampaignId"+"}", url.PathEscape(fmt.Sprint(messagingCampaignId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, nil, nil)
}

// PostOutboundMessagingcampaignStop: Stop the campaign
func PostOutboundMessagingcampaignStop(
	ctx context.Context,
	c *client.Client,
	messagingCampaignId string,
) error {
	path := "/api/v2/outbound/messagingcampaigns/{messagingCampaignId}/stop"
	path = strings.ReplaceAll(path, "{"+"messagingCampaignId"+"}", url.PathEscape(fmt.Sprint(messagingCampaignId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, nil, nil)
}

// PostOutboundMessagingcampaigns: Create a Messaging Campaign
func PostOutboundMessagingcampaigns(
	ctx context.Context,
	c *client.Client,
	body *MessagingCampaign,
) (*MessagingCampaign, error) {
	path := "/api/v2/outbound/messagingcampaigns"

	query := url.Values{}
	var out *MessagingCampaign
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundMessagingcampaignsProgress: Get progress for a list of messaging campaigns
func PostOutboundMessagingcampaignsProgress(
	ctx context.Context,
	c *client.Client,
	body []string,
) ([]*CampaignProgress, error) {
	path := "/api/v2/outbound/messagingcampaigns/progress"

	query := url.Values{}
	var out []*CampaignProgress
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundRulesets: Create a Rule Set.
func PostOutboundRulesets(
	ctx context.Context,
	c *client.Client,
	body *RuleSet,
) (*RuleSet, error) {
	path := "/api/v2/outbound/rulesets"

	query := url.Values{}
	var out *RuleSet
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundSequences: Create a new campaign sequence.
func PostOutboundSequences(
	ctx context.Context,
	c *client.Client,
	body *CampaignSequence,
) (*CampaignSequence, error) {
	path := "/api/v2/outbound/sequences"

	query := url.Values{}
	var out *CampaignSequence
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundAttemptlimit: Update attempt limits
func PutOutboundAttemptlimit(
	ctx context.Context,
	c *client.Client,
	attemptLimitsId string,
	body *AttemptLimits,
) (*AttemptLimits, error) {
	path := "/api/v2/outbound/attemptlimits/{attemptLimitsId}"
	path = strings.ReplaceAll(path, "{"+"attemptLimitsId"+"}", url.PathEscape(fmt.Sprint(attemptLimitsId)))

	query := url.Values{}
	var out *AttemptLimits
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundCallabletimeset: Update callable time set
func PutOutboundCallabletimeset(
	ctx context.Context,
	c *client.Client,
	callableTimeSetId string,
	body *CallableTimeSet,
) (*CallableTimeSet, error) {
	path := "/api/v2/outbound/callabletimesets/{callableTimeSetId}"
	path = strings.ReplaceAll(path, "{"+"callableTimeSetId"+"}", url.PathEscape(fmt.Sprint(callableTimeSetId)))

	query := url.Values{}
	var out *CallableTimeSet
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundCallanalysisresponseset: Update a dialer call analysis response set.
func PutOutboundCallanalysisresponseset(
	ctx context.Context,
	c *client.Client,
	callAnalysisSetId string,
	body *ResponseSet,
) (*ResponseSet, error) {
	path := "/api/v2/outbound/callanalysisresponsesets/{callAnalysisSetId}"
	path = strings.ReplaceAll(path, "{"+"callAnalysisSetId"+"}", url.PathEscape(fmt.Sprint(callAnalysisSetId)))

	query := url.Values{}
	var out *ResponseSet
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundCampaign: Update a campaign.
func PutOutboundCampaign(
	ctx context.Context,
	c *client.Client,
	campaignId string,
	useMaxCallsPerAgentDecimal bool,
	body *Campaign,
) (*Campaign, error) {
	path := "/api/v2/outbound/campaigns/{campaignId}"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	query.Set("useMaxCallsPerAgentDecimal", fmt.Sprint(useMaxCallsPerAgentDecimal))
	var out *Campaign
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundCampaignAgent: Send notification that an agent's state changed
func PutOutboundCampaignAgent(
	ctx context.Context,
	c *client.Client,
	campaignId string,
	userId string,
	body *Agent,
) (string, error) {
	path := "/api/v2/outbound/campaigns/{campaignId}/agents/{userId}"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundCampaignrule: Update Campaign Rule
func PutOutboundCampaignrule(
	ctx context.Context,
	c *client.Client,
	campaignRuleId string,
	body *CampaignRule,
) (*CampaignRule, error) {
	path := "/api/v2/outbound/campaignrules/{campaignRuleId}"
	path = strings.ReplaceAll(path, "{"+"campaignRuleId"+"}", url.PathEscape(fmt.Sprint(campaignRuleId)))

	query := url.Values{}
	var out *CampaignRule
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundContactlist: Update a contact list.
func PutOutboundContactlist(
	ctx context.Context,
	c *client.Client,
	contactListId string,
	body *ContactList,
) (*ContactList, error) {
	path := "/api/v2/outbound/contactlists/{contactListId}"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))

	query := url.Values{}
	var out *ContactList
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundContactlistContact: Update a contact.
func PutOutboundContactlistContact(
	ctx context.Context,
	c *client.Client,
	contactListId string,
	contactId string,
	body *DialerContact,
) (*DialerContact, error) {
	path := "/api/v2/outbound/contactlists/{contactListId}/contacts/{contactId}"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))
	path = strings.ReplaceAll(path, "{"+"contactId"+"}", url.PathEscape(fmt.Sprint(contactId)))

	query := url.Values{}
	var out *DialerContact
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundContactlistfilter: Update Contact List Filter
func PutOutboundContactlistfilter(
	ctx context.Context,
	c *client.Client,
	contactListFilterId string,
	body *ContactListFilter,
) (*ContactListFilter, error) {
	path := "/api/v2/outbound/contactlistfilters/{contactListFilterId}"
	path = strings.ReplaceAll(path, "{"+"contactListFilterId"+"}", url.PathEscape(fmt.Sprint(contactListFilterId)))

	query := url.Values{}
	var out *ContactListFilter
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundContactlisttemplate: Update a contact list template.
func PutOutboundContactlisttemplate(
	ctx context.Context,
	c *client.Client,
	contactListTemplateId string,
	body *ContactListTemplate,
) (*ContactListTemplate, error) {
	path := "/api/v2/outbound/contactlisttemplates/{contactListTemplateId}"
	path = strings.ReplaceAll(path, "{"+"contactListTemplateId"+"}", url.PathEscape(fmt.Sprint(contactListTemplateId)))

	query := url.Values{}
	var out *ContactListTemplate
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundDigitalruleset: Update an Outbound Digital Rule Set
func PutOutboundDigitalruleset(
	ctx context.Context,
	c *client.Client,
	digitalRuleSetId string,
	body *DigitalRuleSet,
) (*DigitalRuleSet, error) {
	path := "/api/v2/outbound/digitalrulesets/{digitalRuleSetId}"
	path = strings.ReplaceAll(path, "{"+"digitalRuleSetId"+"}", url.PathEscape(fmt.Sprint(digitalRuleSetId)))

	query := url.Values{}
	var out *DigitalRuleSet
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundDnclist: Update dialer DNC list
func PutOutboundDnclist(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	body *DncList,
) (*DncList, error) {
	path := "/api/v2/outbound/dnclists/{dncListId}"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	var out *DncList
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundFilespecificationtemplate: Update File Specification Template
func PutOutboundFilespecificationtemplate(
	ctx context.Context,
	c *client.Client,
	fileSpecificationTemplateId string,
	body *FileSpecificationTemplate,
) (*FileSpecificationTemplate, error) {
	path := "/api/v2/outbound/filespecificationtemplates/{fileSpecificationTemplateId}"
	path = strings.ReplaceAll(path, "{"+"fileSpecificationTemplateId"+"}", url.PathEscape(fmt.Sprint(fileSpecificationTemplateId)))

	query := url.Values{}
	var out *FileSpecificationTemplate
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundImporttemplate: Update Import Template
func PutOutboundImporttemplate(
	ctx context.Context,
	c *client.Client,
	importTemplateId string,
	body *ImportTemplate,
) (*ImportTemplate, error) {
	path := "/api/v2/outbound/importtemplates/{importTemplateId}"
	path = strings.ReplaceAll(path, "{"+"importTemplateId"+"}", url.PathEscape(fmt.Sprint(importTemplateId)))

	query := url.Values{}
	var out *ImportTemplate
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundMessagingcampaign: Update an Outbound Messaging Campaign
func PutOutboundMessagingcampaign(
	ctx context.Context,
	c *client.Client,
	messagingCampaignId string,
	body *MessagingCampaign,
) (*MessagingCampaign, error) {
	path := "/api/v2/outbound/messagingcampaigns/{messagingCampaignId}"
	path = strings.ReplaceAll(path, "{"+"messagingCampaignId"+"}", url.PathEscape(fmt.Sprint(messagingCampaignId)))

	query := url.Values{}
	var out *MessagingCampaign
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundRuleset: Update a Rule Set.
func PutOutboundRuleset(
	ctx context.Context,
	c *client.Client,
	ruleSetId string,
	body *RuleSet,
) (*RuleSet, error) {
	path := "/api/v2/outbound/rulesets/{ruleSetId}"
	path = strings.ReplaceAll(path, "{"+"ruleSetId"+"}", url.PathEscape(fmt.Sprint(ruleSetId)))

	query := url.Values{}
	var out *RuleSet
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundSchedulesCampaign: Update a new campaign schedule.
func PutOutboundSchedulesCampaign(
	ctx context.Context,
	c *client.Client,
	campaignId string,
	body *CampaignSchedule,
) (*CampaignSchedule, error) {
	path := "/api/v2/outbound/schedules/campaigns/{campaignId}"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	var out *CampaignSchedule
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundSchedulesEmailcampaign: Update an email campaign schedule.
func PutOutboundSchedulesEmailcampaign(
	ctx context.Context,
	c *client.Client,
	emailCampaignId string,
	body *EmailCampaignSchedule,
) (*EmailCampaignSchedule, error) {
	path := "/api/v2/outbound/schedules/emailcampaigns/{emailCampaignId}"
	path = strings.ReplaceAll(path, "{"+"emailCampaignId"+"}", url.PathEscape(fmt.Sprint(emailCampaignId)))

	query := url.Values{}
	var out *EmailCampaignSchedule
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundSchedulesMessagingcampaign: Update a new messaging campaign schedule.
func PutOutboundSchedulesMessagingcampaign(
	ctx context.Context,
	c *client.Client,
	messagingCampaignId string,
	body *MessagingCampaignSchedule,
) (*MessagingCampaignSchedule, error) {
	path := "/api/v2/outbound/schedules/messagingcampaigns/{messagingCampaignId}"
	path = strings.ReplaceAll(path, "{"+"messagingCampaignId"+"}", url.PathEscape(fmt.Sprint(messagingCampaignId)))

	query := url.Values{}
	var out *MessagingCampaignSchedule
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundSchedulesSequence: Update a new sequence schedule.
func PutOutboundSchedulesSequence(
	ctx context.Context,
	c *client.Client,
	sequenceId string,
	body *SequenceSchedule,
) (*SequenceSchedule, error) {
	path := "/api/v2/outbound/schedules/sequences/{sequenceId}"
	path = strings.ReplaceAll(path, "{"+"sequenceId"+"}", url.PathEscape(fmt.Sprint(sequenceId)))

	query := url.Values{}
	var out *SequenceSchedule
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundSchedulesWhatsappcampaign: Update a WhatsApp campaign schedule.
func PutOutboundSchedulesWhatsappcampaign(
	ctx context.Context,
	c *client.Client,
	whatsAppCampaignId string,
	body *WhatsAppCampaignSchedule,
) (*WhatsAppCampaignSchedule, error) {
	path := "/api/v2/outbound/schedules/whatsappcampaigns/{whatsAppCampaignId}"
	path = strings.ReplaceAll(path, "{"+"whatsAppCampaignId"+"}", url.PathEscape(fmt.Sprint(whatsAppCampaignId)))

	query := url.Values{}
	var out *WhatsAppCampaignSchedule
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundSequence: Update a new campaign sequence.
func PutOutboundSequence(
	ctx context.Context,
	c *client.Client,
	sequenceId string,
	body *CampaignSequence,
) (*CampaignSequence, error) {
	path := "/api/v2/outbound/sequences/{sequenceId}"
	path = strings.ReplaceAll(path, "{"+"sequenceId"+"}", url.PathEscape(fmt.Sprint(sequenceId)))

	query := url.Values{}
	var out *CampaignSequence
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundWrapupcodemappings: Update the Dialer wrap up code mapping.
func PutOutboundWrapupcodemappings(
	ctx context.Context,
	c *client.Client,
	body *WrapUpCodeMapping,
) (*WrapUpCodeMapping, error) {
	path := "/api/v2/outbound/wrapupcodemappings"

	query := url.Values{}
	var out *WrapUpCodeMapping
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
