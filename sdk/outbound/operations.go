package outbound

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteOutboundAttemptlimit calls the DELETE /api/v2/outbound/attemptlimits/{attemptLimitsId} endpoint.
// Delete attempt limits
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

// DeleteOutboundCallabletimeset calls the DELETE /api/v2/outbound/callabletimesets/{callableTimeSetId} endpoint.
// Delete callable time set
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

// DeleteOutboundCallanalysisresponseset calls the DELETE /api/v2/outbound/callanalysisresponsesets/{callAnalysisSetId} endpoint.
// Delete a dialer call analysis response set.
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

// DeleteOutboundCampaign calls the DELETE /api/v2/outbound/campaigns/{campaignId} endpoint.
// Delete a campaign.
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

// DeleteOutboundCampaignProgress calls the DELETE /api/v2/outbound/campaigns/{campaignId}/progress endpoint.
// Reset campaign progress and recycle the campaign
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

// DeleteOutboundCampaignrule calls the DELETE /api/v2/outbound/campaignrules/{campaignRuleId} endpoint.
// Delete Campaign Rule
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

// DeleteOutboundContactlist calls the DELETE /api/v2/outbound/contactlists/{contactListId} endpoint.
// Delete a contact list.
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

// DeleteOutboundContactlistContact calls the DELETE /api/v2/outbound/contactlists/{contactListId}/contacts/{contactId} endpoint.
// Delete a contact.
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

// DeleteOutboundContactlistContacts calls the DELETE /api/v2/outbound/contactlists/{contactListId}/contacts endpoint.
// Delete contacts from a contact list. Only contacts that are not in use by any campaign will be deleted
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

// DeleteOutboundContactlistfilter calls the DELETE /api/v2/outbound/contactlistfilters/{contactListFilterId} endpoint.
// Delete Contact List Filter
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

// DeleteOutboundContactlists calls the DELETE /api/v2/outbound/contactlists endpoint.
// Delete multiple contact lists.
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

// DeleteOutboundContactlisttemplate calls the DELETE /api/v2/outbound/contactlisttemplates/{contactListTemplateId} endpoint.
// Delete Contact List Template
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

// DeleteOutboundContactlisttemplates calls the DELETE /api/v2/outbound/contactlisttemplates endpoint.
// Delete multiple contact list templates.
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

// DeleteOutboundDigitalruleset calls the DELETE /api/v2/outbound/digitalrulesets/{digitalRuleSetId} endpoint.
// Delete an Outbound Digital Rule Set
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

// DeleteOutboundDnclist calls the DELETE /api/v2/outbound/dnclists/{dncListId} endpoint.
// Delete dialer DNC list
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

type DeleteOutboundDnclistCustomexclusioncolumnsOptions struct {
	ExpiredOnly *bool
}

// DeleteOutboundDnclistCustomexclusioncolumns calls the DELETE /api/v2/outbound/dnclists/{dncListId}/customexclusioncolumns endpoint.
// Deletes all or expired custom exclusion column entries from a DNC list.
//
// This operation is only for Internal DNC lists of custom exclusion column entries
func DeleteOutboundDnclistCustomexclusioncolumns(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	opts *DeleteOutboundDnclistCustomexclusioncolumnsOptions,
) error {
	path := "/api/v2/outbound/dnclists/{dncListId}/customexclusioncolumns"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	if opts != nil {
		if opts.ExpiredOnly != nil {
			query.Set("expiredOnly", fmt.Sprint(*opts.ExpiredOnly))
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type DeleteOutboundDnclistEmailaddressesOptions struct {
	ExpiredOnly *bool
}

// DeleteOutboundDnclistEmailaddresses calls the DELETE /api/v2/outbound/dnclists/{dncListId}/emailaddresses endpoint.
// Deletes all or expired email addresses from a DNC list.
//
// This operation is Only for Internal DNC lists of email addresses
func DeleteOutboundDnclistEmailaddresses(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	opts *DeleteOutboundDnclistEmailaddressesOptions,
) error {
	path := "/api/v2/outbound/dnclists/{dncListId}/emailaddresses"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	if opts != nil {
		if opts.ExpiredOnly != nil {
			query.Set("expiredOnly", fmt.Sprint(*opts.ExpiredOnly))
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type DeleteOutboundDnclistPhonenumbersOptions struct {
	ExpiredOnly *bool
}

// DeleteOutboundDnclistPhonenumbers calls the DELETE /api/v2/outbound/dnclists/{dncListId}/phonenumbers endpoint.
// Deletes all or expired phone numbers from a DNC list.
//
// This operation is Only for Internal DNC lists of phone numbers
func DeleteOutboundDnclistPhonenumbers(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	opts *DeleteOutboundDnclistPhonenumbersOptions,
) error {
	path := "/api/v2/outbound/dnclists/{dncListId}/phonenumbers"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	if opts != nil {
		if opts.ExpiredOnly != nil {
			query.Set("expiredOnly", fmt.Sprint(*opts.ExpiredOnly))
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type DeleteOutboundDnclistWhatsappnumbersOptions struct {
	ExpiredOnly *bool
}

// DeleteOutboundDnclistWhatsappnumbers calls the DELETE /api/v2/outbound/dnclists/{dncListId}/whatsappnumbers endpoint.
// Deletes all or expired whatsApp numbers from a DNC list.
//
// This operation is only for Internal DNC lists of whatsApp numbers
func DeleteOutboundDnclistWhatsappnumbers(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	opts *DeleteOutboundDnclistWhatsappnumbersOptions,
) error {
	path := "/api/v2/outbound/dnclists/{dncListId}/whatsappnumbers"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	if opts != nil {
		if opts.ExpiredOnly != nil {
			query.Set("expiredOnly", fmt.Sprint(*opts.ExpiredOnly))
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteOutboundFilespecificationtemplate calls the DELETE /api/v2/outbound/filespecificationtemplates/{fileSpecificationTemplateId} endpoint.
// Delete File Specification Template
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

// DeleteOutboundFilespecificationtemplatesBulk calls the DELETE /api/v2/outbound/filespecificationtemplates/bulk endpoint.
// Delete multiple file specification templates.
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

// DeleteOutboundImporttemplate calls the DELETE /api/v2/outbound/importtemplates/{importTemplateId} endpoint.
// Delete Import Template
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

// DeleteOutboundImporttemplates calls the DELETE /api/v2/outbound/importtemplates endpoint.
// Delete multiple import templates.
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

// DeleteOutboundMessagingcampaign calls the DELETE /api/v2/outbound/messagingcampaigns/{messagingCampaignId} endpoint.
// Delete an Outbound Messaging Campaign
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

// DeleteOutboundMessagingcampaignProgress calls the DELETE /api/v2/outbound/messagingcampaigns/{messagingCampaignId}/progress endpoint.
// Reset messaging campaign progress and recycle the messaging campaign
//
// Documented permissions are applicable based on campaign type.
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

// DeleteOutboundRuleset calls the DELETE /api/v2/outbound/rulesets/{ruleSetId} endpoint.
// Delete a Rule Set.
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

// DeleteOutboundSchedulesCampaign calls the DELETE /api/v2/outbound/schedules/campaigns/{campaignId} endpoint.
// Delete a dialer campaign schedule.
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

// DeleteOutboundSchedulesEmailcampaign calls the DELETE /api/v2/outbound/schedules/emailcampaigns/{emailCampaignId} endpoint.
// Delete an email campaign schedule.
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

// DeleteOutboundSchedulesMessagingcampaign calls the DELETE /api/v2/outbound/schedules/messagingcampaigns/{messagingCampaignId} endpoint.
// Delete a messaging campaign schedule.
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

// DeleteOutboundSchedulesSequence calls the DELETE /api/v2/outbound/schedules/sequences/{sequenceId} endpoint.
// Delete a dialer sequence schedule.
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

// DeleteOutboundSchedulesWhatsappcampaign calls the DELETE /api/v2/outbound/schedules/whatsappcampaigns/{whatsAppCampaignId} endpoint.
// Delete a WhatsApp campaign schedule.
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

// DeleteOutboundSequence calls the DELETE /api/v2/outbound/sequences/{sequenceId} endpoint.
// Delete a dialer campaign sequence.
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

// GetOutboundAttemptlimit calls the GET /api/v2/outbound/attemptlimits/{attemptLimitsId} endpoint.
// Get attempt limits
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

type GetOutboundAttemptlimitsOptions struct {
	PageSize         *int
	PageNumber       *int
	AllowEmptyResult *bool
	FilterType       *string
	Name             *string
	SortBy           *string
	SortOrder        *string
}

// GetOutboundAttemptlimits calls the GET /api/v2/outbound/attemptlimits endpoint.
// Query attempt limits list
func GetOutboundAttemptlimits(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundAttemptlimitsOptions,
) (*AttemptLimitsEntityListing, error) {
	path := "/api/v2/outbound/attemptlimits"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.AllowEmptyResult != nil {
			query.Set("allowEmptyResult", fmt.Sprint(*opts.AllowEmptyResult))
		}
		if opts.FilterType != nil {
			query.Set("filterType", *opts.FilterType)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *AttemptLimitsEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundAttemptlimitsAllPages fetches all pages from GetOutboundAttemptlimits and concatenates Entities into a single *AttemptLimitsEntityListing.
func GetOutboundAttemptlimitsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundAttemptlimitsOptions,
) (*AttemptLimitsEntityListing, error) {
	var reqOpts GetOutboundAttemptlimitsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundAttemptlimits(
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

		nextPage, err := GetOutboundAttemptlimits(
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

// GetOutboundCallabletimeset calls the GET /api/v2/outbound/callabletimesets/{callableTimeSetId} endpoint.
// Get callable time set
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

type GetOutboundCallabletimesetsOptions struct {
	PageSize         *int
	PageNumber       *int
	AllowEmptyResult *bool
	FilterType       *string
	Name             *string
	SortBy           *string
	SortOrder        *string
}

// GetOutboundCallabletimesets calls the GET /api/v2/outbound/callabletimesets endpoint.
// Query callable time set list
func GetOutboundCallabletimesets(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundCallabletimesetsOptions,
) (*CallableTimeSetEntityListing, error) {
	path := "/api/v2/outbound/callabletimesets"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.AllowEmptyResult != nil {
			query.Set("allowEmptyResult", fmt.Sprint(*opts.AllowEmptyResult))
		}
		if opts.FilterType != nil {
			query.Set("filterType", *opts.FilterType)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *CallableTimeSetEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCallabletimesetsAllPages fetches all pages from GetOutboundCallabletimesets and concatenates Entities into a single *CallableTimeSetEntityListing.
func GetOutboundCallabletimesetsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundCallabletimesetsOptions,
) (*CallableTimeSetEntityListing, error) {
	var reqOpts GetOutboundCallabletimesetsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundCallabletimesets(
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

		nextPage, err := GetOutboundCallabletimesets(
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

// GetOutboundCallanalysisresponseset calls the GET /api/v2/outbound/callanalysisresponsesets/{callAnalysisSetId} endpoint.
// Get a dialer call analysis response set.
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

type GetOutboundCallanalysisresponsesetsOptions struct {
	PageSize         *int
	PageNumber       *int
	AllowEmptyResult *bool
	FilterType       *string
	Name             *string
	SortBy           *string
	SortOrder        *string
}

// GetOutboundCallanalysisresponsesets calls the GET /api/v2/outbound/callanalysisresponsesets endpoint.
// Query a list of dialer call analysis response sets.
func GetOutboundCallanalysisresponsesets(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundCallanalysisresponsesetsOptions,
) (*ResponseSetEntityListing, error) {
	path := "/api/v2/outbound/callanalysisresponsesets"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.AllowEmptyResult != nil {
			query.Set("allowEmptyResult", fmt.Sprint(*opts.AllowEmptyResult))
		}
		if opts.FilterType != nil {
			query.Set("filterType", *opts.FilterType)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *ResponseSetEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCallanalysisresponsesetsAllPages fetches all pages from GetOutboundCallanalysisresponsesets and concatenates Entities into a single *ResponseSetEntityListing.
func GetOutboundCallanalysisresponsesetsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundCallanalysisresponsesetsOptions,
) (*ResponseSetEntityListing, error) {
	var reqOpts GetOutboundCallanalysisresponsesetsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundCallanalysisresponsesets(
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

		nextPage, err := GetOutboundCallanalysisresponsesets(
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

// GetOutboundCampaign calls the GET /api/v2/outbound/campaigns/{campaignId} endpoint.
// Get dialer campaign.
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

// GetOutboundCampaignAgentownedmappingpreviewResults calls the GET /api/v2/outbound/campaigns/{campaignId}/agentownedmappingpreview/results endpoint.
// Get a preview of how agents will be mapped to this campaign's contact list.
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

// GetOutboundCampaignDiagnostics calls the GET /api/v2/outbound/campaigns/{campaignId}/diagnostics endpoint.
// Get campaign diagnostics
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

// GetOutboundCampaignInteractions calls the GET /api/v2/outbound/campaigns/{campaignId}/interactions endpoint.
// Get dialer campaign interactions.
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

type GetOutboundCampaignLinedistributionOptions struct {
	IncludeOnlyActiveCampaigns *bool
	EdgeGroupId                *string
	SiteId                     *string
	UseWeight                  *bool
	RelativeWeight             *int
	OutboundLineCount          *int
}

// GetOutboundCampaignLinedistribution calls the GET /api/v2/outbound/campaigns/{campaignId}/linedistribution endpoint.
// Get line distribution information for campaigns using same Edge Group or Site as given campaign
func GetOutboundCampaignLinedistribution(
	ctx context.Context,
	c *client.Client,
	campaignId string,
	opts *GetOutboundCampaignLinedistributionOptions,
) (*CampaignOutboundLinesDistribution, error) {
	path := "/api/v2/outbound/campaigns/{campaignId}/linedistribution"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeOnlyActiveCampaigns != nil {
			query.Set("includeOnlyActiveCampaigns", fmt.Sprint(*opts.IncludeOnlyActiveCampaigns))
		}
		if opts.EdgeGroupId != nil {
			query.Set("edgeGroupId", *opts.EdgeGroupId)
		}
		if opts.SiteId != nil {
			query.Set("siteId", *opts.SiteId)
		}
		if opts.UseWeight != nil {
			query.Set("useWeight", fmt.Sprint(*opts.UseWeight))
		}
		if opts.RelativeWeight != nil {
			query.Set("relativeWeight", fmt.Sprint(*opts.RelativeWeight))
		}
		if opts.OutboundLineCount != nil {
			query.Set("outboundLineCount", fmt.Sprint(*opts.OutboundLineCount))
		}
	}
	var out *CampaignOutboundLinesDistribution
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaignProgress calls the GET /api/v2/outbound/campaigns/{campaignId}/progress endpoint.
// Get campaign progress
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

type GetOutboundCampaignSkillcombinationsOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetOutboundCampaignSkillcombinations calls the GET /api/v2/outbound/campaigns/{campaignId}/skillcombinations endpoint.
// Get the remaining and total contact count for each skill combination in a skills campaign
func GetOutboundCampaignSkillcombinations(
	ctx context.Context,
	c *client.Client,
	campaignId string,
	opts *GetOutboundCampaignSkillcombinationsOptions,
) (*PagedSkillCombinationListing, error) {
	path := "/api/v2/outbound/campaigns/{campaignId}/skillcombinations"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *PagedSkillCombinationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaignSkillcombinationsAllPages fetches all pages from GetOutboundCampaignSkillcombinations and concatenates Entities into a single *PagedSkillCombinationListing.
func GetOutboundCampaignSkillcombinationsAllPages(
	ctx context.Context,
	c *client.Client,
	campaignId string,
	opts *GetOutboundCampaignSkillcombinationsOptions,
) (*PagedSkillCombinationListing, error) {
	var reqOpts GetOutboundCampaignSkillcombinationsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundCampaignSkillcombinations(
		ctx,
		c,
		campaignId,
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

		nextPage, err := GetOutboundCampaignSkillcombinations(
			ctx,
			c,
			campaignId,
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

// GetOutboundCampaignStats calls the GET /api/v2/outbound/campaigns/{campaignId}/stats endpoint.
// Get statistics about a Dialer Campaign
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

// GetOutboundCampaignrule calls the GET /api/v2/outbound/campaignrules/{campaignRuleId} endpoint.
// Get Campaign Rule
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

type GetOutboundCampaignrulesOptions struct {
	PageSize         *int
	PageNumber       *int
	AllowEmptyResult *bool
	FilterType       *string
	Name             *string
	SortBy           *string
	SortOrder        *string
}

// GetOutboundCampaignrules calls the GET /api/v2/outbound/campaignrules endpoint.
// Query Campaign Rule list
func GetOutboundCampaignrules(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundCampaignrulesOptions,
) (*CampaignRuleEntityListing, error) {
	path := "/api/v2/outbound/campaignrules"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.AllowEmptyResult != nil {
			query.Set("allowEmptyResult", fmt.Sprint(*opts.AllowEmptyResult))
		}
		if opts.FilterType != nil {
			query.Set("filterType", *opts.FilterType)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *CampaignRuleEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaignrulesAllPages fetches all pages from GetOutboundCampaignrules and concatenates Entities into a single *CampaignRuleEntityListing.
func GetOutboundCampaignrulesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundCampaignrulesOptions,
) (*CampaignRuleEntityListing, error) {
	var reqOpts GetOutboundCampaignrulesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundCampaignrules(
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

		nextPage, err := GetOutboundCampaignrules(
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

type GetOutboundCampaignsOptions struct {
	PageSize                  *int
	PageNumber                *int
	FilterType                *string
	Name                      *string
	Id                        []string
	ContactListId             *string
	DncListIds                *string
	DistributionQueueId       *string
	EdgeGroupId               *string
	CallAnalysisResponseSetId *string
	DivisionId                []string
	SortBy                    *string
	SortOrder                 *string
}

// GetOutboundCampaigns calls the GET /api/v2/outbound/campaigns endpoint.
// Query a list of dialer campaigns.
func GetOutboundCampaigns(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundCampaignsOptions,
) (*CampaignEntityListing, error) {
	path := "/api/v2/outbound/campaigns"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.FilterType != nil {
			query.Set("filterType", *opts.FilterType)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.ContactListId != nil {
			query.Set("contactListId", *opts.ContactListId)
		}
		if opts.DncListIds != nil {
			query.Set("dncListIds", *opts.DncListIds)
		}
		if opts.DistributionQueueId != nil {
			query.Set("distributionQueueId", *opts.DistributionQueueId)
		}
		if opts.EdgeGroupId != nil {
			query.Set("edgeGroupId", *opts.EdgeGroupId)
		}
		if opts.CallAnalysisResponseSetId != nil {
			query.Set("callAnalysisResponseSetId", *opts.CallAnalysisResponseSetId)
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *CampaignEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaignsAllPages fetches all pages from GetOutboundCampaigns and concatenates Entities into a single *CampaignEntityListing.
func GetOutboundCampaignsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundCampaignsOptions,
) (*CampaignEntityListing, error) {
	var reqOpts GetOutboundCampaignsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundCampaigns(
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

		nextPage, err := GetOutboundCampaigns(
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

type GetOutboundCampaignsAllOptions struct {
	PageSize   *int
	PageNumber *int
	Id         []string
	Name       *string
	DivisionId []string
	MediaType  []string
	SortOrder  *string
}

// GetOutboundCampaignsAll calls the GET /api/v2/outbound/campaigns/all endpoint.
// Query across all types of campaigns by division
func GetOutboundCampaignsAll(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundCampaignsAllOptions,
) (*CommonCampaignEntityListing, error) {
	path := "/api/v2/outbound/campaigns/all"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
		for _, v := range opts.MediaType {
			if v != "" {
				query.Add("mediaType", v)
			}
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *CommonCampaignEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaignsAllAllPages fetches all pages from GetOutboundCampaignsAll and concatenates Entities into a single *CommonCampaignEntityListing.
func GetOutboundCampaignsAllAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundCampaignsAllOptions,
) (*CommonCampaignEntityListing, error) {
	var reqOpts GetOutboundCampaignsAllOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundCampaignsAll(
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

		nextPage, err := GetOutboundCampaignsAll(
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

type GetOutboundCampaignsAllDivisionviewsOptions struct {
	PageSize   *int
	PageNumber *int
	Id         []string
	Name       *string
	DivisionId []string
	MediaType  []string
	SortOrder  *string
}

// GetOutboundCampaignsAllDivisionviews calls the GET /api/v2/outbound/campaigns/all/divisionviews endpoint.
// Query across all types of campaigns
func GetOutboundCampaignsAllDivisionviews(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundCampaignsAllDivisionviewsOptions,
) (*CommonCampaignDivisionViewEntityListing, error) {
	path := "/api/v2/outbound/campaigns/all/divisionviews"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
		for _, v := range opts.MediaType {
			if v != "" {
				query.Add("mediaType", v)
			}
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *CommonCampaignDivisionViewEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaignsAllDivisionviewsAllPages fetches all pages from GetOutboundCampaignsAllDivisionviews and concatenates Entities into a single *CommonCampaignDivisionViewEntityListing.
func GetOutboundCampaignsAllDivisionviewsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundCampaignsAllDivisionviewsOptions,
) (*CommonCampaignDivisionViewEntityListing, error) {
	var reqOpts GetOutboundCampaignsAllDivisionviewsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundCampaignsAllDivisionviews(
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

		nextPage, err := GetOutboundCampaignsAllDivisionviews(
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

// GetOutboundCampaignsDivisionview calls the GET /api/v2/outbound/campaigns/divisionviews/{campaignId} endpoint.
// Get a basic Campaign information object
//
// This returns a simplified version of a Campaign, consisting of name and division.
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

type GetOutboundCampaignsDivisionviewsOptions struct {
	PageSize   *int
	PageNumber *int
	FilterType *string
	Name       *string
	Id         []string
	SortBy     *string
	SortOrder  *string
}

// GetOutboundCampaignsDivisionviews calls the GET /api/v2/outbound/campaigns/divisionviews endpoint.
// Query a list of basic Campaign information objects
//
// This returns a simplified version of a Campaign, consisting of name and division.
func GetOutboundCampaignsDivisionviews(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundCampaignsDivisionviewsOptions,
) (*CampaignDivisionViewListing, error) {
	path := "/api/v2/outbound/campaigns/divisionviews"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.FilterType != nil {
			query.Set("filterType", *opts.FilterType)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *CampaignDivisionViewListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundCampaignsDivisionviewsAllPages fetches all pages from GetOutboundCampaignsDivisionviews and concatenates Entities into a single *CampaignDivisionViewListing.
func GetOutboundCampaignsDivisionviewsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundCampaignsDivisionviewsOptions,
) (*CampaignDivisionViewListing, error) {
	var reqOpts GetOutboundCampaignsDivisionviewsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundCampaignsDivisionviews(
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

		nextPage, err := GetOutboundCampaignsDivisionviews(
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

type GetOutboundContactlistOptions struct {
	IncludeImportStatus *bool
	IncludeSize         *bool
}

// GetOutboundContactlist calls the GET /api/v2/outbound/contactlists/{contactListId} endpoint.
// Get a dialer contact list.
func GetOutboundContactlist(
	ctx context.Context,
	c *client.Client,
	contactListId string,
	opts *GetOutboundContactlistOptions,
) (*ContactList, error) {
	path := "/api/v2/outbound/contactlists/{contactListId}"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeImportStatus != nil {
			query.Set("includeImportStatus", fmt.Sprint(*opts.IncludeImportStatus))
		}
		if opts.IncludeSize != nil {
			query.Set("includeSize", fmt.Sprint(*opts.IncludeSize))
		}
	}
	var out *ContactList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundContactlistContact calls the GET /api/v2/outbound/contactlists/{contactListId}/contacts/{contactId} endpoint.
// Get a contact.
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

// GetOutboundContactlistContactsBulkJob calls the GET /api/v2/outbound/contactlists/{contactListId}/contacts/bulk/jobs/{jobId} endpoint.
// Get bulk operation job.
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

// GetOutboundContactlistContactsBulkJobs calls the GET /api/v2/outbound/contactlists/{contactListId}/contacts/bulk/jobs endpoint.
// Get 10 most recent bulk operation jobs associated with contact list.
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

type GetOutboundContactlistExportOptions struct {
	Download *string
}

// GetOutboundContactlistExport calls the GET /api/v2/outbound/contactlists/{contactListId}/export endpoint.
// Get the URI of a contact list export.
func GetOutboundContactlistExport(
	ctx context.Context,
	c *client.Client,
	contactListId string,
	opts *GetOutboundContactlistExportOptions,
) (*ExportUri, error) {
	path := "/api/v2/outbound/contactlists/{contactListId}/export"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))

	query := url.Values{}
	if opts != nil {
		if opts.Download != nil {
			query.Set("download", *opts.Download)
		}
	}
	var out *ExportUri
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundContactlistImportstatus calls the GET /api/v2/outbound/contactlists/{contactListId}/importstatus endpoint.
// Get dialer contactList import status.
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

// GetOutboundContactlistTimezonemappingpreview calls the GET /api/v2/outbound/contactlists/{contactListId}/timezonemappingpreview endpoint.
// Preview the result of applying Automatic Time Zone Mapping to a contact list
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

// GetOutboundContactlistfilter calls the GET /api/v2/outbound/contactlistfilters/{contactListFilterId} endpoint.
// Get Contact list filter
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

type GetOutboundContactlistfiltersOptions struct {
	PageSize         *int
	PageNumber       *int
	AllowEmptyResult *bool
	FilterType       *string
	Name             *string
	SortBy           *string
	SortOrder        *string
	ContactListId    *string
}

// GetOutboundContactlistfilters calls the GET /api/v2/outbound/contactlistfilters endpoint.
// Query Contact list filters
func GetOutboundContactlistfilters(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundContactlistfiltersOptions,
) (*ContactListFilterEntityListing, error) {
	path := "/api/v2/outbound/contactlistfilters"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.AllowEmptyResult != nil {
			query.Set("allowEmptyResult", fmt.Sprint(*opts.AllowEmptyResult))
		}
		if opts.FilterType != nil {
			query.Set("filterType", *opts.FilterType)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.ContactListId != nil {
			query.Set("contactListId", *opts.ContactListId)
		}
	}
	var out *ContactListFilterEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundContactlistfiltersAllPages fetches all pages from GetOutboundContactlistfilters and concatenates Entities into a single *ContactListFilterEntityListing.
func GetOutboundContactlistfiltersAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundContactlistfiltersOptions,
) (*ContactListFilterEntityListing, error) {
	var reqOpts GetOutboundContactlistfiltersOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundContactlistfilters(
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

		nextPage, err := GetOutboundContactlistfilters(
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

type GetOutboundContactlistsOptions struct {
	IncludeImportStatus *bool
	IncludeSize         *bool
	PageSize            *int
	PageNumber          *int
	AllowEmptyResult    *bool
	FilterType          *string
	Name                *string
	Id                  []string
	DivisionId          []string
	TimeZone            *string
	DateExpiration      []string
	SortBy              *string
	SortOrder           *string
}

// GetOutboundContactlists calls the GET /api/v2/outbound/contactlists endpoint.
// Query a list of contact lists.
//
// Any ContactList field can be used as a query parameter to filter results. Multiple values can be specified for a field, and filter type prefixes can be used inline. Example: dateCreated=greaterthan:2025-01-01T00:00:00.000Z&dateCreated=lessthan:2027-01-01T00:00:00.000Z. See https://developer.genesys.cloud/routing/outbound/filter-type for available filter types.
func GetOutboundContactlists(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundContactlistsOptions,
) (*ContactListEntityListing, error) {
	path := "/api/v2/outbound/contactlists"

	query := url.Values{}
	if opts != nil {
		if opts.IncludeImportStatus != nil {
			query.Set("includeImportStatus", fmt.Sprint(*opts.IncludeImportStatus))
		}
		if opts.IncludeSize != nil {
			query.Set("includeSize", fmt.Sprint(*opts.IncludeSize))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.AllowEmptyResult != nil {
			query.Set("allowEmptyResult", fmt.Sprint(*opts.AllowEmptyResult))
		}
		if opts.FilterType != nil {
			query.Set("filterType", *opts.FilterType)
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
		if opts.TimeZone != nil {
			query.Set("timeZone", *opts.TimeZone)
		}
		for _, v := range opts.DateExpiration {
			if v != "" {
				query.Add("dateExpiration", v)
			}
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *ContactListEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundContactlistsAllPages fetches all pages from GetOutboundContactlists and concatenates Entities into a single *ContactListEntityListing.
func GetOutboundContactlistsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundContactlistsOptions,
) (*ContactListEntityListing, error) {
	var reqOpts GetOutboundContactlistsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundContactlists(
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

		nextPage, err := GetOutboundContactlists(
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

type GetOutboundContactlistsDivisionviewOptions struct {
	IncludeImportStatus *bool
	IncludeSize         *bool
}

// GetOutboundContactlistsDivisionview calls the GET /api/v2/outbound/contactlists/divisionviews/{contactListId} endpoint.
// Get a basic ContactList information object
//
// This returns a simplified version of a ContactList, consisting of the name, division, column names, phone columns, import status, and size.
func GetOutboundContactlistsDivisionview(
	ctx context.Context,
	c *client.Client,
	contactListId string,
	opts *GetOutboundContactlistsDivisionviewOptions,
) (*ContactListDivisionView, error) {
	path := "/api/v2/outbound/contactlists/divisionviews/{contactListId}"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeImportStatus != nil {
			query.Set("includeImportStatus", fmt.Sprint(*opts.IncludeImportStatus))
		}
		if opts.IncludeSize != nil {
			query.Set("includeSize", fmt.Sprint(*opts.IncludeSize))
		}
	}
	var out *ContactListDivisionView
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetOutboundContactlistsDivisionviewsOptions struct {
	IncludeImportStatus *bool
	IncludeSize         *bool
	PageSize            *int
	PageNumber          *int
	FilterType          *string
	Name                *string
	Id                  []string
	SortBy              *string
	SortOrder           *string
}

// GetOutboundContactlistsDivisionviews calls the GET /api/v2/outbound/contactlists/divisionviews endpoint.
// Query a list of simplified contact list objects.
//
// This return a simplified version of contact lists, consisting of the name, division, column names, phone columns, import status, and size.
func GetOutboundContactlistsDivisionviews(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundContactlistsDivisionviewsOptions,
) (*ContactListDivisionViewListing, error) {
	path := "/api/v2/outbound/contactlists/divisionviews"

	query := url.Values{}
	if opts != nil {
		if opts.IncludeImportStatus != nil {
			query.Set("includeImportStatus", fmt.Sprint(*opts.IncludeImportStatus))
		}
		if opts.IncludeSize != nil {
			query.Set("includeSize", fmt.Sprint(*opts.IncludeSize))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.FilterType != nil {
			query.Set("filterType", *opts.FilterType)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *ContactListDivisionViewListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundContactlistsDivisionviewsAllPages fetches all pages from GetOutboundContactlistsDivisionviews and concatenates Entities into a single *ContactListDivisionViewListing.
func GetOutboundContactlistsDivisionviewsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundContactlistsDivisionviewsOptions,
) (*ContactListDivisionViewListing, error) {
	var reqOpts GetOutboundContactlistsDivisionviewsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundContactlistsDivisionviews(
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

		nextPage, err := GetOutboundContactlistsDivisionviews(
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

// GetOutboundContactlisttemplate calls the GET /api/v2/outbound/contactlisttemplates/{contactListTemplateId} endpoint.
// Get Contact List Template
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

type GetOutboundContactlisttemplatesOptions struct {
	PageSize         *int
	PageNumber       *int
	AllowEmptyResult *bool
	FilterType       *string
	Name             *string
	TimeZone         *string
	SortBy           *string
	SortOrder        *string
}

// GetOutboundContactlisttemplates calls the GET /api/v2/outbound/contactlisttemplates endpoint.
// Query a list of contact list templates
func GetOutboundContactlisttemplates(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundContactlisttemplatesOptions,
) (*ContactListTemplateEntityListing, error) {
	path := "/api/v2/outbound/contactlisttemplates"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.AllowEmptyResult != nil {
			query.Set("allowEmptyResult", fmt.Sprint(*opts.AllowEmptyResult))
		}
		if opts.FilterType != nil {
			query.Set("filterType", *opts.FilterType)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.TimeZone != nil {
			query.Set("timeZone", *opts.TimeZone)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *ContactListTemplateEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundContactlisttemplatesAllPages fetches all pages from GetOutboundContactlisttemplates and concatenates Entities into a single *ContactListTemplateEntityListing.
func GetOutboundContactlisttemplatesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundContactlisttemplatesOptions,
) (*ContactListTemplateEntityListing, error) {
	var reqOpts GetOutboundContactlisttemplatesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundContactlisttemplates(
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

		nextPage, err := GetOutboundContactlisttemplates(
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

// GetOutboundDiagnosticsCampaignCurrentstate calls the GET /api/v2/outbound/diagnostics/campaigns/{campaignId}/currentstate endpoint.
// Get current state for a campaign
func GetOutboundDiagnosticsCampaignCurrentstate(
	ctx context.Context,
	c *client.Client,
	campaignId string,
) (*CampaignDiagnosticCurrentState, error) {
	path := "/api/v2/outbound/diagnostics/campaigns/{campaignId}/currentstate"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	var out *CampaignDiagnosticCurrentState
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundDiagnosticsCampaignSummary calls the GET /api/v2/outbound/diagnostics/campaigns/{campaignId}/summary endpoint.
// Get diagnostic summary for a single campaign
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

// GetOutboundDigitalruleset calls the GET /api/v2/outbound/digitalrulesets/{digitalRuleSetId} endpoint.
// Get an Outbound Digital Rule Set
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

type GetOutboundDigitalrulesetsOptions struct {
	PageSize   *int
	PageNumber *int
	SortBy     *string
	SortOrder  *string
	Name       *string
	Id         []string
}

// GetOutboundDigitalrulesets calls the GET /api/v2/outbound/digitalrulesets endpoint.
// Query a list of Outbound Digital Rule Sets
func GetOutboundDigitalrulesets(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundDigitalrulesetsOptions,
) (*DigitalRuleSetEntityListing, error) {
	path := "/api/v2/outbound/digitalrulesets"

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
	}
	var out *DigitalRuleSetEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundDigitalrulesetsAllPages fetches all pages from GetOutboundDigitalrulesets and concatenates Entities into a single *DigitalRuleSetEntityListing.
func GetOutboundDigitalrulesetsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundDigitalrulesetsOptions,
) (*DigitalRuleSetEntityListing, error) {
	var reqOpts GetOutboundDigitalrulesetsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundDigitalrulesets(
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

		nextPage, err := GetOutboundDigitalrulesets(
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

type GetOutboundDnclistOptions struct {
	IncludeImportStatus *bool
	IncludeSize         *bool
}

// GetOutboundDnclist calls the GET /api/v2/outbound/dnclists/{dncListId} endpoint.
// Get dialer DNC list
func GetOutboundDnclist(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	opts *GetOutboundDnclistOptions,
) (*DncList, error) {
	path := "/api/v2/outbound/dnclists/{dncListId}"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeImportStatus != nil {
			query.Set("includeImportStatus", fmt.Sprint(*opts.IncludeImportStatus))
		}
		if opts.IncludeSize != nil {
			query.Set("includeSize", fmt.Sprint(*opts.IncludeSize))
		}
	}
	var out *DncList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetOutboundDnclistExportOptions struct {
	Download *string
}

// GetOutboundDnclistExport calls the GET /api/v2/outbound/dnclists/{dncListId}/export endpoint.
// Get the URI of a DNC list export.
func GetOutboundDnclistExport(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	opts *GetOutboundDnclistExportOptions,
) (*ExportUri, error) {
	path := "/api/v2/outbound/dnclists/{dncListId}/export"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	if opts != nil {
		if opts.Download != nil {
			query.Set("download", *opts.Download)
		}
	}
	var out *ExportUri
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundDnclistImportstatus calls the GET /api/v2/outbound/dnclists/{dncListId}/importstatus endpoint.
// Get dialer dncList import status.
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

type GetOutboundDnclistsOptions struct {
	IncludeImportStatus *bool
	IncludeSize         *bool
	PageSize            *int
	PageNumber          *int
	AllowEmptyResult    *bool
	FilterType          *string
	Name                *string
	DncSourceType       *string
	DivisionId          []string
	SortBy              *string
	SortOrder           *string
}

// GetOutboundDnclists calls the GET /api/v2/outbound/dnclists endpoint.
// Query dialer DNC lists
func GetOutboundDnclists(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundDnclistsOptions,
) (*DncListEntityListing, error) {
	path := "/api/v2/outbound/dnclists"

	query := url.Values{}
	if opts != nil {
		if opts.IncludeImportStatus != nil {
			query.Set("includeImportStatus", fmt.Sprint(*opts.IncludeImportStatus))
		}
		if opts.IncludeSize != nil {
			query.Set("includeSize", fmt.Sprint(*opts.IncludeSize))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.AllowEmptyResult != nil {
			query.Set("allowEmptyResult", fmt.Sprint(*opts.AllowEmptyResult))
		}
		if opts.FilterType != nil {
			query.Set("filterType", *opts.FilterType)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.DncSourceType != nil {
			query.Set("dncSourceType", *opts.DncSourceType)
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *DncListEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundDnclistsAllPages fetches all pages from GetOutboundDnclists and concatenates Entities into a single *DncListEntityListing.
func GetOutboundDnclistsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundDnclistsOptions,
) (*DncListEntityListing, error) {
	var reqOpts GetOutboundDnclistsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundDnclists(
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

		nextPage, err := GetOutboundDnclists(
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

type GetOutboundDnclistsDivisionviewOptions struct {
	IncludeImportStatus *bool
	IncludeSize         *bool
}

// GetOutboundDnclistsDivisionview calls the GET /api/v2/outbound/dnclists/divisionviews/{dncListId} endpoint.
// Get a basic DncList information object
//
// This returns a simplified version of a DncList, consisting of the name, division, import status, and size.
func GetOutboundDnclistsDivisionview(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	opts *GetOutboundDnclistsDivisionviewOptions,
) (*DncListDivisionView, error) {
	path := "/api/v2/outbound/dnclists/divisionviews/{dncListId}"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeImportStatus != nil {
			query.Set("includeImportStatus", fmt.Sprint(*opts.IncludeImportStatus))
		}
		if opts.IncludeSize != nil {
			query.Set("includeSize", fmt.Sprint(*opts.IncludeSize))
		}
	}
	var out *DncListDivisionView
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetOutboundDnclistsDivisionviewsOptions struct {
	IncludeImportStatus *bool
	IncludeSize         *bool
	PageSize            *int
	PageNumber          *int
	FilterType          *string
	Name                *string
	DncSourceType       *string
	Id                  []string
	SortBy              *string
	SortOrder           *string
}

// GetOutboundDnclistsDivisionviews calls the GET /api/v2/outbound/dnclists/divisionviews endpoint.
// Query a list of simplified dnc list objects.
//
// This return a simplified version of dnc lists, consisting of the name, division, import status, and size.
func GetOutboundDnclistsDivisionviews(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundDnclistsDivisionviewsOptions,
) (*DncListDivisionViewListing, error) {
	path := "/api/v2/outbound/dnclists/divisionviews"

	query := url.Values{}
	if opts != nil {
		if opts.IncludeImportStatus != nil {
			query.Set("includeImportStatus", fmt.Sprint(*opts.IncludeImportStatus))
		}
		if opts.IncludeSize != nil {
			query.Set("includeSize", fmt.Sprint(*opts.IncludeSize))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.FilterType != nil {
			query.Set("filterType", *opts.FilterType)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.DncSourceType != nil {
			query.Set("dncSourceType", *opts.DncSourceType)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *DncListDivisionViewListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundDnclistsDivisionviewsAllPages fetches all pages from GetOutboundDnclistsDivisionviews and concatenates Entities into a single *DncListDivisionViewListing.
func GetOutboundDnclistsDivisionviewsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundDnclistsDivisionviewsOptions,
) (*DncListDivisionViewListing, error) {
	var reqOpts GetOutboundDnclistsDivisionviewsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundDnclistsDivisionviews(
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

		nextPage, err := GetOutboundDnclistsDivisionviews(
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

// GetOutboundEvent calls the GET /api/v2/outbound/events/{eventId} endpoint.
// Get Dialer Event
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

type GetOutboundEventsOptions struct {
	PageSize   *int
	PageNumber *int
	FilterType *string
	Category   *string
	Level      *string
	SortBy     *string
	SortOrder  *string
}

// GetOutboundEvents calls the GET /api/v2/outbound/events endpoint.
// Query Event Logs
func GetOutboundEvents(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundEventsOptions,
) (*DialerEventEntityListing, error) {
	path := "/api/v2/outbound/events"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.FilterType != nil {
			query.Set("filterType", *opts.FilterType)
		}
		if opts.Category != nil {
			query.Set("category", *opts.Category)
		}
		if opts.Level != nil {
			query.Set("level", *opts.Level)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *DialerEventEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundEventsAllPages fetches all pages from GetOutboundEvents and concatenates Entities into a single *DialerEventEntityListing.
func GetOutboundEventsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundEventsOptions,
) (*DialerEventEntityListing, error) {
	var reqOpts GetOutboundEventsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundEvents(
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

		nextPage, err := GetOutboundEvents(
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

// GetOutboundFilespecificationtemplate calls the GET /api/v2/outbound/filespecificationtemplates/{fileSpecificationTemplateId} endpoint.
// Get File Specification Template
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

type GetOutboundFilespecificationtemplatesOptions struct {
	PageSize         *int
	PageNumber       *int
	AllowEmptyResult *bool
	FilterType       *string
	Name             *string
	SortBy           *string
	SortOrder        *string
}

// GetOutboundFilespecificationtemplates calls the GET /api/v2/outbound/filespecificationtemplates endpoint.
// Query File Specification Templates
func GetOutboundFilespecificationtemplates(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundFilespecificationtemplatesOptions,
) (*FileSpecificationTemplateEntityListing, error) {
	path := "/api/v2/outbound/filespecificationtemplates"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.AllowEmptyResult != nil {
			query.Set("allowEmptyResult", fmt.Sprint(*opts.AllowEmptyResult))
		}
		if opts.FilterType != nil {
			query.Set("filterType", *opts.FilterType)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *FileSpecificationTemplateEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundFilespecificationtemplatesAllPages fetches all pages from GetOutboundFilespecificationtemplates and concatenates Entities into a single *FileSpecificationTemplateEntityListing.
func GetOutboundFilespecificationtemplatesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundFilespecificationtemplatesOptions,
) (*FileSpecificationTemplateEntityListing, error) {
	var reqOpts GetOutboundFilespecificationtemplatesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundFilespecificationtemplates(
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

		nextPage, err := GetOutboundFilespecificationtemplates(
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

type GetOutboundImporttemplateOptions struct {
	IncludeImportStatus *bool
}

// GetOutboundImporttemplate calls the GET /api/v2/outbound/importtemplates/{importTemplateId} endpoint.
// Get Import Template
func GetOutboundImporttemplate(
	ctx context.Context,
	c *client.Client,
	importTemplateId string,
	opts *GetOutboundImporttemplateOptions,
) (*ImportTemplate, error) {
	path := "/api/v2/outbound/importtemplates/{importTemplateId}"
	path = strings.ReplaceAll(path, "{"+"importTemplateId"+"}", url.PathEscape(fmt.Sprint(importTemplateId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeImportStatus != nil {
			query.Set("includeImportStatus", fmt.Sprint(*opts.IncludeImportStatus))
		}
	}
	var out *ImportTemplate
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetOutboundImporttemplateImportstatusOptions struct {
	ListNamePrefix *string
}

// GetOutboundImporttemplateImportstatus calls the GET /api/v2/outbound/importtemplates/{importTemplateId}/importstatus endpoint.
// Get the import status for an import template.
func GetOutboundImporttemplateImportstatus(
	ctx context.Context,
	c *client.Client,
	importTemplateId string,
	opts *GetOutboundImporttemplateImportstatusOptions,
) (*ImportStatus, error) {
	path := "/api/v2/outbound/importtemplates/{importTemplateId}/importstatus"
	path = strings.ReplaceAll(path, "{"+"importTemplateId"+"}", url.PathEscape(fmt.Sprint(importTemplateId)))

	query := url.Values{}
	if opts != nil {
		if opts.ListNamePrefix != nil {
			query.Set("listNamePrefix", *opts.ListNamePrefix)
		}
	}
	var out *ImportStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetOutboundImporttemplatesOptions struct {
	IncludeImportStatus   *bool
	PageSize              *int
	PageNumber            *int
	AllowEmptyResult      *bool
	FilterType            *string
	Name                  *string
	SortBy                *string
	SortOrder             *string
	ContactListTemplateId *string
}

// GetOutboundImporttemplates calls the GET /api/v2/outbound/importtemplates endpoint.
// Query Import Templates
func GetOutboundImporttemplates(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundImporttemplatesOptions,
) (*ImportTemplateEntityListing, error) {
	path := "/api/v2/outbound/importtemplates"

	query := url.Values{}
	if opts != nil {
		if opts.IncludeImportStatus != nil {
			query.Set("includeImportStatus", fmt.Sprint(*opts.IncludeImportStatus))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.AllowEmptyResult != nil {
			query.Set("allowEmptyResult", fmt.Sprint(*opts.AllowEmptyResult))
		}
		if opts.FilterType != nil {
			query.Set("filterType", *opts.FilterType)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.ContactListTemplateId != nil {
			query.Set("contactListTemplateId", *opts.ContactListTemplateId)
		}
	}
	var out *ImportTemplateEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundImporttemplatesAllPages fetches all pages from GetOutboundImporttemplates and concatenates Entities into a single *ImportTemplateEntityListing.
func GetOutboundImporttemplatesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundImporttemplatesOptions,
) (*ImportTemplateEntityListing, error) {
	var reqOpts GetOutboundImporttemplatesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundImporttemplates(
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

		nextPage, err := GetOutboundImporttemplates(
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

// GetOutboundMessagingcampaign calls the GET /api/v2/outbound/messagingcampaigns/{messagingCampaignId} endpoint.
// Get an Outbound Messaging Campaign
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

// GetOutboundMessagingcampaignDiagnostics calls the GET /api/v2/outbound/messagingcampaigns/{messagingCampaignId}/diagnostics endpoint.
// Get messaging campaign diagnostics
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

// GetOutboundMessagingcampaignProgress calls the GET /api/v2/outbound/messagingcampaigns/{messagingCampaignId}/progress endpoint.
// Get messaging campaign's progress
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

type GetOutboundMessagingcampaignsOptions struct {
	PageSize             *int
	PageNumber           *int
	SortBy               *string
	SortOrder            *string
	Name                 *string
	ContactListId        *string
	DivisionId           []string
	Type                 *string
	SenderSmsPhoneNumber *string
	Id                   []string
	ContentTemplateId    *string
	CampaignStatus       *string
	RuleSetIds           []string
}

// GetOutboundMessagingcampaigns calls the GET /api/v2/outbound/messagingcampaigns endpoint.
// Query a list of Messaging Campaigns
func GetOutboundMessagingcampaigns(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundMessagingcampaignsOptions,
) (*MessagingCampaignEntityListing, error) {
	path := "/api/v2/outbound/messagingcampaigns"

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
		if opts.ContactListId != nil {
			query.Set("contactListId", *opts.ContactListId)
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
		if opts.Type != nil {
			query.Set("type", *opts.Type)
		}
		if opts.SenderSmsPhoneNumber != nil {
			query.Set("senderSmsPhoneNumber", *opts.SenderSmsPhoneNumber)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.ContentTemplateId != nil {
			query.Set("contentTemplateId", *opts.ContentTemplateId)
		}
		if opts.CampaignStatus != nil {
			query.Set("campaignStatus", *opts.CampaignStatus)
		}
		for _, v := range opts.RuleSetIds {
			if v != "" {
				query.Add("ruleSetIds", v)
			}
		}
	}
	var out *MessagingCampaignEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundMessagingcampaignsAllPages fetches all pages from GetOutboundMessagingcampaigns and concatenates Entities into a single *MessagingCampaignEntityListing.
func GetOutboundMessagingcampaignsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundMessagingcampaignsOptions,
) (*MessagingCampaignEntityListing, error) {
	var reqOpts GetOutboundMessagingcampaignsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundMessagingcampaigns(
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

		nextPage, err := GetOutboundMessagingcampaigns(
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

// GetOutboundMessagingcampaignsDivisionview calls the GET /api/v2/outbound/messagingcampaigns/divisionviews/{messagingCampaignId} endpoint.
// Get a basic Messaging Campaign information object
//
// This returns a simplified version of a Messaging Campaign, consisting of id, name, and division.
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

type GetOutboundMessagingcampaignsDivisionviewsOptions struct {
	PageSize             *int
	PageNumber           *int
	SortOrder            *string
	Name                 *string
	Type                 *string
	Id                   []string
	SenderSmsPhoneNumber *string
	ContentTemplateId    *string
	CampaignStatus       *string
}

// GetOutboundMessagingcampaignsDivisionviews calls the GET /api/v2/outbound/messagingcampaigns/divisionviews endpoint.
// Query a list of basic Messaging Campaign information objects
//
// This returns a listing of simplified Messaging Campaigns, each consisting of id, name, and division.
func GetOutboundMessagingcampaignsDivisionviews(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundMessagingcampaignsDivisionviewsOptions,
) (*MessagingCampaignDivisionViewEntityListing, error) {
	path := "/api/v2/outbound/messagingcampaigns/divisionviews"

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
		if opts.Type != nil {
			query.Set("type", *opts.Type)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.SenderSmsPhoneNumber != nil {
			query.Set("senderSmsPhoneNumber", *opts.SenderSmsPhoneNumber)
		}
		if opts.ContentTemplateId != nil {
			query.Set("contentTemplateId", *opts.ContentTemplateId)
		}
		if opts.CampaignStatus != nil {
			query.Set("campaignStatus", *opts.CampaignStatus)
		}
	}
	var out *MessagingCampaignDivisionViewEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundMessagingcampaignsDivisionviewsAllPages fetches all pages from GetOutboundMessagingcampaignsDivisionviews and concatenates Entities into a single *MessagingCampaignDivisionViewEntityListing.
func GetOutboundMessagingcampaignsDivisionviewsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundMessagingcampaignsDivisionviewsOptions,
) (*MessagingCampaignDivisionViewEntityListing, error) {
	var reqOpts GetOutboundMessagingcampaignsDivisionviewsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundMessagingcampaignsDivisionviews(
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

		nextPage, err := GetOutboundMessagingcampaignsDivisionviews(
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

// GetOutboundRuleset calls the GET /api/v2/outbound/rulesets/{ruleSetId} endpoint.
// Get a Rule Set by ID.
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

type GetOutboundRulesetsOptions struct {
	PageSize         *int
	PageNumber       *int
	AllowEmptyResult *bool
	FilterType       *string
	Name             *string
	SortBy           *string
	SortOrder        *string
}

// GetOutboundRulesets calls the GET /api/v2/outbound/rulesets endpoint.
// Query a list of Rule Sets.
func GetOutboundRulesets(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundRulesetsOptions,
) (*RuleSetEntityListing, error) {
	path := "/api/v2/outbound/rulesets"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.AllowEmptyResult != nil {
			query.Set("allowEmptyResult", fmt.Sprint(*opts.AllowEmptyResult))
		}
		if opts.FilterType != nil {
			query.Set("filterType", *opts.FilterType)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *RuleSetEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundRulesetsAllPages fetches all pages from GetOutboundRulesets and concatenates Entities into a single *RuleSetEntityListing.
func GetOutboundRulesetsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundRulesetsOptions,
) (*RuleSetEntityListing, error) {
	var reqOpts GetOutboundRulesetsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundRulesets(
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

		nextPage, err := GetOutboundRulesets(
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

// GetOutboundSchedulesCampaign calls the GET /api/v2/outbound/schedules/campaigns/{campaignId} endpoint.
// Get a dialer campaign schedule.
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

// GetOutboundSchedulesCampaigns calls the GET /api/v2/outbound/schedules/campaigns endpoint.
// Query for a list of dialer campaign schedules.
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

// GetOutboundSchedulesEmailcampaign calls the GET /api/v2/outbound/schedules/emailcampaigns/{emailCampaignId} endpoint.
// Get an email campaign schedule.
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

// GetOutboundSchedulesEmailcampaigns calls the GET /api/v2/outbound/schedules/emailcampaigns endpoint.
// Query for a list of email campaign schedules.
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

// GetOutboundSchedulesMessagingcampaign calls the GET /api/v2/outbound/schedules/messagingcampaigns/{messagingCampaignId} endpoint.
// Get a messaging campaign schedule.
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

// GetOutboundSchedulesMessagingcampaigns calls the GET /api/v2/outbound/schedules/messagingcampaigns endpoint.
// Query for a list of messaging campaign schedules.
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

// GetOutboundSchedulesSequence calls the GET /api/v2/outbound/schedules/sequences/{sequenceId} endpoint.
// Get a dialer sequence schedule.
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

// GetOutboundSchedulesSequences calls the GET /api/v2/outbound/schedules/sequences endpoint.
// Query for a list of dialer sequence schedules.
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

// GetOutboundSchedulesWhatsappcampaign calls the GET /api/v2/outbound/schedules/whatsappcampaigns/{whatsAppCampaignId} endpoint.
// Get a WhatsApp campaign schedule.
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

// GetOutboundSchedulesWhatsappcampaigns calls the GET /api/v2/outbound/schedules/whatsappcampaigns endpoint.
// Query for a list of WhatsApp campaign schedules.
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

// GetOutboundSequence calls the GET /api/v2/outbound/sequences/{sequenceId} endpoint.
// Get a dialer campaign sequence.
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

type GetOutboundSequencesOptions struct {
	PageSize         *int
	PageNumber       *int
	AllowEmptyResult *bool
	FilterType       *string
	Name             *string
	SortBy           *string
	SortOrder        *string
}

// GetOutboundSequences calls the GET /api/v2/outbound/sequences endpoint.
// Query a list of dialer campaign sequences.
func GetOutboundSequences(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundSequencesOptions,
) (*CampaignSequenceEntityListing, error) {
	path := "/api/v2/outbound/sequences"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.AllowEmptyResult != nil {
			query.Set("allowEmptyResult", fmt.Sprint(*opts.AllowEmptyResult))
		}
		if opts.FilterType != nil {
			query.Set("filterType", *opts.FilterType)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *CampaignSequenceEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetOutboundSequencesAllPages fetches all pages from GetOutboundSequences and concatenates Entities into a single *CampaignSequenceEntityListing.
func GetOutboundSequencesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetOutboundSequencesOptions,
) (*CampaignSequenceEntityListing, error) {
	var reqOpts GetOutboundSequencesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetOutboundSequences(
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

		nextPage, err := GetOutboundSequences(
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

// GetOutboundSettings calls the GET /api/v2/outbound/settings endpoint.
// Get the outbound settings for this organization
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

// GetOutboundWrapupcodemappings calls the GET /api/v2/outbound/wrapupcodemappings endpoint.
// Get the Dialer wrap up code mapping.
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

// PatchOutboundCampaign calls the PATCH /api/v2/outbound/campaigns/{campaignId} endpoint.
// Update a campaign.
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

// PatchOutboundDnclistCustomexclusioncolumns calls the PATCH /api/v2/outbound/dnclists/{dncListId}/customexclusioncolumns endpoint.
// Add entries to or delete entries from a DNC list.
//
// Only Internal DNC lists may be deleted from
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

// PatchOutboundDnclistEmailaddresses calls the PATCH /api/v2/outbound/dnclists/{dncListId}/emailaddresses endpoint.
// Add emails to or Delete emails from a DNC list.
//
// Only Internal DNC lists may be added to or deleted from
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

// PatchOutboundDnclistPhonenumbers calls the PATCH /api/v2/outbound/dnclists/{dncListId}/phonenumbers endpoint.
// Add numbers to or delete numbers from a DNC list.
//
// Only Internal DNC lists may be added to deleted from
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

// PatchOutboundDnclistWhatsappnumbers calls the PATCH /api/v2/outbound/dnclists/{dncListId}/whatsappnumbers endpoint.
// Add entries to or delete entries from a DNC list.
//
// Only Internal DNC lists may be deleted from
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

type PatchOutboundSettingsOptions struct {
	UseMaxCallsPerAgentDecimal *bool
}

// PatchOutboundSettings calls the PATCH /api/v2/outbound/settings endpoint.
// Update the outbound settings for this organization
func PatchOutboundSettings(
	ctx context.Context,
	c *client.Client,
	body *OutboundSettings,
	opts *PatchOutboundSettingsOptions,
) error {
	path := "/api/v2/outbound/settings"

	query := url.Values{}
	if opts != nil {
		if opts.UseMaxCallsPerAgentDecimal != nil {
			query.Set("useMaxCallsPerAgentDecimal", fmt.Sprint(*opts.UseMaxCallsPerAgentDecimal))
		}
	}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PostOutboundAttemptlimits calls the POST /api/v2/outbound/attemptlimits endpoint.
// Create attempt limits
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

// PostOutboundCallabletimesets calls the POST /api/v2/outbound/callabletimesets endpoint.
// Create callable time set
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

// PostOutboundCallanalysisresponsesets calls the POST /api/v2/outbound/callanalysisresponsesets endpoint.
// Create a dialer call analysis response set.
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

// PostOutboundCampaignAgentownedmappingpreview calls the POST /api/v2/outbound/campaigns/{campaignId}/agentownedmappingpreview endpoint.
// Initiate request for a preview of how agents will be mapped to this campaign's contact list.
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

// PostOutboundCampaignCallbackSchedule calls the POST /api/v2/outbound/campaigns/{campaignId}/callback/schedule endpoint.
// Schedule a Callback for a Dialer Campaign (Deprecated)
//
// This endpoint is deprecated and may have unexpected results. Please use "/conversations/{conversationId}/participants/{participantId}/callbacks instead."
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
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

// PostOutboundCampaignStart calls the POST /api/v2/outbound/campaigns/{campaignId}/start endpoint.
// Start the campaign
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

// PostOutboundCampaignStop calls the POST /api/v2/outbound/campaigns/{campaignId}/stop endpoint.
// Stop the campaign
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

// PostOutboundCampaignrules calls the POST /api/v2/outbound/campaignrules endpoint.
// Create Campaign Rule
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

type PostOutboundCampaignsOptions struct {
	UseMaxCallsPerAgentDecimal *bool
}

// PostOutboundCampaigns calls the POST /api/v2/outbound/campaigns endpoint.
// Create a campaign.
func PostOutboundCampaigns(
	ctx context.Context,
	c *client.Client,
	body *Campaign,
	opts *PostOutboundCampaignsOptions,
) (*Campaign, error) {
	path := "/api/v2/outbound/campaigns"

	query := url.Values{}
	if opts != nil {
		if opts.UseMaxCallsPerAgentDecimal != nil {
			query.Set("useMaxCallsPerAgentDecimal", fmt.Sprint(*opts.UseMaxCallsPerAgentDecimal))
		}
	}
	var out *Campaign
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundCampaignsPerformanceQuery calls the POST /api/v2/outbound/campaigns/performance/query endpoint.
// Get performance data for a list of campaigns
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

// PostOutboundCampaignsProgress calls the POST /api/v2/outbound/campaigns/progress endpoint.
// Get progress for a list of campaigns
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

// PostOutboundContactlistClear calls the POST /api/v2/outbound/contactlists/{contactListId}/clear endpoint.
// Deletes all contacts out of a list. All outstanding recalls or rule-scheduled callbacks for non-preview campaigns configured with the contactlist will be cancelled.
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

type PostOutboundContactlistContactsOptions struct {
	Priority        *bool
	ClearSystemData *bool
	DoNotQueue      *bool
}

// PostOutboundContactlistContacts calls the POST /api/v2/outbound/contactlists/{contactListId}/contacts endpoint.
// Add contacts to a contact list.
func PostOutboundContactlistContacts(
	ctx context.Context,
	c *client.Client,
	contactListId string,
	body []*WritableDialerContact,
	opts *PostOutboundContactlistContactsOptions,
) ([]*DialerContact, error) {
	path := "/api/v2/outbound/contactlists/{contactListId}/contacts"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))

	query := url.Values{}
	if opts != nil {
		if opts.Priority != nil {
			query.Set("priority", fmt.Sprint(*opts.Priority))
		}
		if opts.ClearSystemData != nil {
			query.Set("clearSystemData", fmt.Sprint(*opts.ClearSystemData))
		}
		if opts.DoNotQueue != nil {
			query.Set("doNotQueue", fmt.Sprint(*opts.DoNotQueue))
		}
	}
	var out []*DialerContact
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundContactlistContactsBulk calls the POST /api/v2/outbound/contactlists/{contactListId}/contacts/bulk endpoint.
// Get contacts from a contact list.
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

// PostOutboundContactlistContactsBulkRemove calls the POST /api/v2/outbound/contactlists/{contactListId}/contacts/bulk/remove endpoint.
// Start an async job to delete contacts using a filter.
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

// PostOutboundContactlistContactsBulkUpdate calls the POST /api/v2/outbound/contactlists/{contactListId}/contacts/bulk/update endpoint.
// Start an async job to bulk edit contacts.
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

// PostOutboundContactlistContactsSearch calls the POST /api/v2/outbound/contactlists/{contactListId}/contacts/search endpoint.
// Query contacts from a contact list.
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

// PostOutboundContactlistContactsSearchCounts calls the POST /api/v2/outbound/contactlists/{contactListId}/contacts/search/counts endpoint.
// Count contacts from a contact list matching filter criteria.
func PostOutboundContactlistContactsSearchCounts(
	ctx context.Context,
	c *client.Client,
	contactListId string,
	body *ContactSearchCountRequest,
) (*ContactSearchCountResponse, error) {
	path := "/api/v2/outbound/contactlists/{contactListId}/contacts/search/counts"
	path = strings.ReplaceAll(path, "{"+"contactListId"+"}", url.PathEscape(fmt.Sprint(contactListId)))

	query := url.Values{}
	var out *ContactSearchCountResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundContactlistExport calls the POST /api/v2/outbound/contactlists/{contactListId}/export endpoint.
// Initiate the export of a contact list.
//
// Returns 200 if received OK.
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

// PostOutboundContactlistfilters calls the POST /api/v2/outbound/contactlistfilters endpoint.
// Create Contact List Filter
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

// PostOutboundContactlistfiltersBulkRetrieve calls the POST /api/v2/outbound/contactlistfilters/bulk/retrieve endpoint.
// Retrieve multiple contact list filters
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

// PostOutboundContactlistfiltersPreview calls the POST /api/v2/outbound/contactlistfilters/preview endpoint.
// Get a preview of the output of a contact list filter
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

// PostOutboundContactlists calls the POST /api/v2/outbound/contactlists endpoint.
// Create a contact List.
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

// PostOutboundContactlistsBulkUpdate calls the POST /api/v2/outbound/contactlists/bulk/update endpoint.
// Bulk update contact lists.
//
// A maximum of 100 contact lists can be updated per request.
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

// PostOutboundContactlistsUploads calls the POST /api/v2/outbound/contactlists/uploads endpoint.
// Generate presigned upload URL for contact list.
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

// PostOutboundContactlisttemplates calls the POST /api/v2/outbound/contactlisttemplates endpoint.
// Create Contact List Template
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

// PostOutboundContactlisttemplatesBulkAdd calls the POST /api/v2/outbound/contactlisttemplates/bulk/add endpoint.
// Add multiple contact list templates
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

// PostOutboundContactlisttemplatesBulkRetrieve calls the POST /api/v2/outbound/contactlisttemplates/bulk/retrieve endpoint.
// Get multiple contact list templates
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

// PostOutboundConversationDnc calls the POST /api/v2/outbound/conversations/{conversationId}/dnc endpoint.
// Add phone numbers to a Dialer DNC list.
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

// PostOutboundDiagnosticsCampaignsCurrentstateBulk calls the POST /api/v2/outbound/diagnostics/campaigns/currentstate/bulk endpoint.
// Get current state for multiple campaigns
func PostOutboundDiagnosticsCampaignsCurrentstateBulk(
	ctx context.Context,
	c *client.Client,
	body *CampaignDiagnosticCurrentStateBulkRetrieveBody,
) (*CampaignDiagnosticCurrentStateEntityListing, error) {
	path := "/api/v2/outbound/diagnostics/campaigns/currentstate/bulk"

	query := url.Values{}
	var out *CampaignDiagnosticCurrentStateEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostOutboundDigitalrulesets calls the POST /api/v2/outbound/digitalrulesets endpoint.
// Create an Outbound Digital Rule Set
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

// PostOutboundDnclistEmailaddresses calls the POST /api/v2/outbound/dnclists/{dncListId}/emailaddresses endpoint.
// Add email addresses to a DNC list.
//
// Only Internal DNC lists may be appended to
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

// PostOutboundDnclistExport calls the POST /api/v2/outbound/dnclists/{dncListId}/export endpoint.
// Initiate the export of a dnc list.
//
// Returns 200 if received OK.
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

type PostOutboundDnclistPhonenumbersOptions struct {
	ExpirationDateTime *string
}

// PostOutboundDnclistPhonenumbers calls the POST /api/v2/outbound/dnclists/{dncListId}/phonenumbers endpoint.
// Add phone numbers to a DNC list.
//
// Only Internal DNC lists may be appended to
func PostOutboundDnclistPhonenumbers(
	ctx context.Context,
	c *client.Client,
	dncListId string,
	body []string,
	opts *PostOutboundDnclistPhonenumbersOptions,
) error {
	path := "/api/v2/outbound/dnclists/{dncListId}/phonenumbers"
	path = strings.ReplaceAll(path, "{"+"dncListId"+"}", url.PathEscape(fmt.Sprint(dncListId)))

	query := url.Values{}
	if opts != nil {
		if opts.ExpirationDateTime != nil {
			query.Set("expirationDateTime", *opts.ExpirationDateTime)
		}
	}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostOutboundDnclists calls the POST /api/v2/outbound/dnclists endpoint.
// Create dialer DNC list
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

// PostOutboundDnclistsUploads calls the POST /api/v2/outbound/dnclists/uploads endpoint.
// Generate presigned upload URL for dnc list.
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

// PostOutboundFilespecificationtemplates calls the POST /api/v2/outbound/filespecificationtemplates endpoint.
// Create File Specification Template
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

// PostOutboundImporttemplates calls the POST /api/v2/outbound/importtemplates endpoint.
// Create Import Template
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

// PostOutboundImporttemplatesBulkAdd calls the POST /api/v2/outbound/importtemplates/bulk/add endpoint.
// Add multiple import templates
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

// PostOutboundMessagingcampaignStart calls the POST /api/v2/outbound/messagingcampaigns/{messagingCampaignId}/start endpoint.
// Start the campaign
//
// Documented permissions are applicable based on campaign type.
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

// PostOutboundMessagingcampaignStop calls the POST /api/v2/outbound/messagingcampaigns/{messagingCampaignId}/stop endpoint.
// Stop the campaign
//
// Documented permissions are applicable based on campaign type.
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

// PostOutboundMessagingcampaigns calls the POST /api/v2/outbound/messagingcampaigns endpoint.
// Create a Messaging Campaign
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

// PostOutboundMessagingcampaignsProgress calls the POST /api/v2/outbound/messagingcampaigns/progress endpoint.
// Get progress for a list of messaging campaigns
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

// PostOutboundRulesets calls the POST /api/v2/outbound/rulesets endpoint.
// Create a Rule Set.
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

// PostOutboundSequences calls the POST /api/v2/outbound/sequences endpoint.
// Create a new campaign sequence.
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

// PutOutboundAttemptlimit calls the PUT /api/v2/outbound/attemptlimits/{attemptLimitsId} endpoint.
// Update attempt limits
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

// PutOutboundCallabletimeset calls the PUT /api/v2/outbound/callabletimesets/{callableTimeSetId} endpoint.
// Update callable time set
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

// PutOutboundCallanalysisresponseset calls the PUT /api/v2/outbound/callanalysisresponsesets/{callAnalysisSetId} endpoint.
// Update a dialer call analysis response set.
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

type PutOutboundCampaignOptions struct {
	UseMaxCallsPerAgentDecimal *bool
}

// PutOutboundCampaign calls the PUT /api/v2/outbound/campaigns/{campaignId} endpoint.
// Update a campaign.
func PutOutboundCampaign(
	ctx context.Context,
	c *client.Client,
	campaignId string,
	body *Campaign,
	opts *PutOutboundCampaignOptions,
) (*Campaign, error) {
	path := "/api/v2/outbound/campaigns/{campaignId}"
	path = strings.ReplaceAll(path, "{"+"campaignId"+"}", url.PathEscape(fmt.Sprint(campaignId)))

	query := url.Values{}
	if opts != nil {
		if opts.UseMaxCallsPerAgentDecimal != nil {
			query.Set("useMaxCallsPerAgentDecimal", fmt.Sprint(*opts.UseMaxCallsPerAgentDecimal))
		}
	}
	var out *Campaign
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutOutboundCampaignAgent calls the PUT /api/v2/outbound/campaigns/{campaignId}/agents/{userId} endpoint.
// Send notification that an agent's state changed
//
// New agent state.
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

// PutOutboundCampaignrule calls the PUT /api/v2/outbound/campaignrules/{campaignRuleId} endpoint.
// Update Campaign Rule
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

// PutOutboundContactlist calls the PUT /api/v2/outbound/contactlists/{contactListId} endpoint.
// Update a contact list.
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

// PutOutboundContactlistContact calls the PUT /api/v2/outbound/contactlists/{contactListId}/contacts/{contactId} endpoint.
// Update a contact.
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

// PutOutboundContactlistfilter calls the PUT /api/v2/outbound/contactlistfilters/{contactListFilterId} endpoint.
// Update Contact List Filter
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

// PutOutboundContactlisttemplate calls the PUT /api/v2/outbound/contactlisttemplates/{contactListTemplateId} endpoint.
// Update a contact list template.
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

// PutOutboundDigitalruleset calls the PUT /api/v2/outbound/digitalrulesets/{digitalRuleSetId} endpoint.
// Update an Outbound Digital Rule Set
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

// PutOutboundDnclist calls the PUT /api/v2/outbound/dnclists/{dncListId} endpoint.
// Update dialer DNC list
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

// PutOutboundFilespecificationtemplate calls the PUT /api/v2/outbound/filespecificationtemplates/{fileSpecificationTemplateId} endpoint.
// Update File Specification Template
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

// PutOutboundImporttemplate calls the PUT /api/v2/outbound/importtemplates/{importTemplateId} endpoint.
// Update Import Template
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

// PutOutboundMessagingcampaign calls the PUT /api/v2/outbound/messagingcampaigns/{messagingCampaignId} endpoint.
// Update an Outbound Messaging Campaign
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

// PutOutboundRuleset calls the PUT /api/v2/outbound/rulesets/{ruleSetId} endpoint.
// Update a Rule Set.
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

// PutOutboundSchedulesCampaign calls the PUT /api/v2/outbound/schedules/campaigns/{campaignId} endpoint.
// Update a new campaign schedule.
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

// PutOutboundSchedulesEmailcampaign calls the PUT /api/v2/outbound/schedules/emailcampaigns/{emailCampaignId} endpoint.
// Update an email campaign schedule.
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

// PutOutboundSchedulesMessagingcampaign calls the PUT /api/v2/outbound/schedules/messagingcampaigns/{messagingCampaignId} endpoint.
// Update a new messaging campaign schedule.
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

// PutOutboundSchedulesSequence calls the PUT /api/v2/outbound/schedules/sequences/{sequenceId} endpoint.
// Update a new sequence schedule.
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

// PutOutboundSchedulesWhatsappcampaign calls the PUT /api/v2/outbound/schedules/whatsappcampaigns/{whatsAppCampaignId} endpoint.
// Update a WhatsApp campaign schedule.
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

// PutOutboundSequence calls the PUT /api/v2/outbound/sequences/{sequenceId} endpoint.
// Update a new campaign sequence.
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

// PutOutboundWrapupcodemappings calls the PUT /api/v2/outbound/wrapupcodemappings endpoint.
// Update the Dialer wrap up code mapping.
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
