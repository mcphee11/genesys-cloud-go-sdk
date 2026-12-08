package telephony

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteTelephonyCalleridgroup calls the DELETE /api/v2/telephony/calleridgroups/{callerIdGroupId} endpoint.
// Deletes a caller id group.
func DeleteTelephonyCalleridgroup(
	ctx context.Context,
	c *client.Client,
	callerIdGroupId string,
) error {
	path := "/api/v2/telephony/calleridgroups/{callerIdGroupId}"
	path = strings.ReplaceAll(path, "{"+"callerIdGroupId"+"}", url.PathEscape(fmt.Sprint(callerIdGroupId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTelephonyOrganizationLinkTargetOrganizationId calls the DELETE /api/v2/telephony/organization/link/{targetOrganizationId} endpoint.
// Delete a link
func DeleteTelephonyOrganizationLinkTargetOrganizationId(
	ctx context.Context,
	c *client.Client,
	targetOrganizationId string,
) error {
	path := "/api/v2/telephony/organization/link/{targetOrganizationId}"
	path = strings.ReplaceAll(path, "{"+"targetOrganizationId"+"}", url.PathEscape(fmt.Sprint(targetOrganizationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetTelephonyAgentGreetings calls the GET /api/v2/telephony/agents/{agentId}/greetings endpoint.
// Get an agent's greetings.
func GetTelephonyAgentGreetings(
	ctx context.Context,
	c *client.Client,
	agentId string,
) (*AgentGreeting, error) {
	path := "/api/v2/telephony/agents/{agentId}/greetings"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))

	query := url.Values{}
	var out *AgentGreeting
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyAgentsGreetingsMe calls the GET /api/v2/telephony/agents/greetings/me endpoint.
// Get the agent's own greetings.
func GetTelephonyAgentsGreetingsMe(
	ctx context.Context,
	c *client.Client,
) (*SelfAgentGreeting, error) {
	path := "/api/v2/telephony/agents/greetings/me"

	query := url.Values{}
	var out *SelfAgentGreeting
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyCalleridgroup calls the GET /api/v2/telephony/calleridgroups/{callerIdGroupId} endpoint.
// Gets a caller id group.
func GetTelephonyCalleridgroup(
	ctx context.Context,
	c *client.Client,
	callerIdGroupId string,
) (*CallerIdGroup, error) {
	path := "/api/v2/telephony/calleridgroups/{callerIdGroupId}"
	path = strings.ReplaceAll(path, "{"+"callerIdGroupId"+"}", url.PathEscape(fmt.Sprint(callerIdGroupId)))

	query := url.Values{}
	var out *CallerIdGroup
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyCalleridgroupsOptions struct {
	PageSize   *int
	PageNumber *int
	DivisionId []string
}

// GetTelephonyCalleridgroups calls the GET /api/v2/telephony/calleridgroups endpoint.
// Lists caller id groups.
func GetTelephonyCalleridgroups(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyCalleridgroupsOptions,
) (*CallerIdGroupEntityListing, error) {
	path := "/api/v2/telephony/calleridgroups"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *CallerIdGroupEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyCalleridgroupsAllPages fetches all pages from GetTelephonyCalleridgroups and concatenates Entities into a single *CallerIdGroupEntityListing.
func GetTelephonyCalleridgroupsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyCalleridgroupsOptions,
) (*CallerIdGroupEntityListing, error) {
	var reqOpts GetTelephonyCalleridgroupsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyCalleridgroups(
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

		nextPage, err := GetTelephonyCalleridgroups(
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

type GetTelephonyCalleridgroupsEffectiveMeOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetTelephonyCalleridgroupsEffectiveMe calls the GET /api/v2/telephony/calleridgroups/effective/me endpoint.
// Gets current user's effective list of caller ids.
//
// Caller IDs are aggregated from all assigned caller ID groups, DIDs, and extensions, as well as all directory groups the user is a member of that have the 'includeGroupNumberInUserCallerIdLists' property set to true
func GetTelephonyCalleridgroupsEffectiveMe(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyCalleridgroupsEffectiveMeOptions,
) (*OwnedCallerIdPagedEntityListing, error) {
	path := "/api/v2/telephony/calleridgroups/effective/me"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *OwnedCallerIdPagedEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyCalleridgroupsEffectiveMeAllPages fetches all pages from GetTelephonyCalleridgroupsEffectiveMe and concatenates Entities into a single *OwnedCallerIdPagedEntityListing.
func GetTelephonyCalleridgroupsEffectiveMeAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyCalleridgroupsEffectiveMeOptions,
) (*OwnedCallerIdPagedEntityListing, error) {
	var reqOpts GetTelephonyCalleridgroupsEffectiveMeOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyCalleridgroupsEffectiveMe(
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

		nextPage, err := GetTelephonyCalleridgroupsEffectiveMe(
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

type GetTelephonyCallsMetricsOptions struct {
	MetricType *string
}

// GetTelephonyCallsMetrics calls the GET /api/v2/telephony/calls/metrics endpoint.
// Get the concurrent call metrics for a given organization.
func GetTelephonyCallsMetrics(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyCallsMetricsOptions,
) (*OrganizationCallMetrics, error) {
	path := "/api/v2/telephony/calls/metrics"

	query := url.Values{}
	if opts != nil {
		if opts.MetricType != nil {
			query.Set("metricType", *opts.MetricType)
		}
	}
	var out *OrganizationCallMetrics
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyMediaregions calls the GET /api/v2/telephony/mediaregions endpoint.
// Retrieve the list of AWS regions media can stream through.
func GetTelephonyMediaregions(
	ctx context.Context,
	c *client.Client,
) (*MediaRegions, error) {
	path := "/api/v2/telephony/mediaregions"

	query := url.Values{}
	var out *MediaRegions
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyNumbersRoutingOptions struct {
	Before                      *string
	After                       *string
	PageSize                    *string
	NumberId                    *string
	ActiveRoutingOrganizationId *string
	OwnerOrganizationId         *string
	Status                      *string
}

// GetTelephonyNumbersRouting calls the GET /api/v2/telephony/numbers/routing endpoint.
// Get Number Routings by organizationId
func GetTelephonyNumbersRouting(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyNumbersRoutingOptions,
) (*NumberRoutingListing, error) {
	path := "/api/v2/telephony/numbers/routing"

	query := url.Values{}
	if opts != nil {
		if opts.Before != nil {
			query.Set("before", *opts.Before)
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		if opts.NumberId != nil {
			query.Set("numberId", *opts.NumberId)
		}
		if opts.ActiveRoutingOrganizationId != nil {
			query.Set("activeRoutingOrganizationId", *opts.ActiveRoutingOrganizationId)
		}
		if opts.OwnerOrganizationId != nil {
			query.Set("ownerOrganizationId", *opts.OwnerOrganizationId)
		}
		if opts.Status != nil {
			query.Set("status", *opts.Status)
		}
	}
	var out *NumberRoutingListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyOrganizationLink calls the GET /api/v2/telephony/organization/link endpoint.
// Get organization links
func GetTelephonyOrganizationLink(
	ctx context.Context,
	c *client.Client,
) ([]*OrganizationLinkResponse, error) {
	path := "/api/v2/telephony/organization/link"

	query := url.Values{}
	var out []*OrganizationLinkResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyOrganizationLinkRegions calls the GET /api/v2/telephony/organization/link/regions endpoint.
// Get all the replica regions by primary region
func GetTelephonyOrganizationLinkRegions(
	ctx context.Context,
	c *client.Client,
) ([]*RegionResponse, error) {
	path := "/api/v2/telephony/organization/link/regions"

	query := url.Values{}
	var out []*RegionResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyPrefixesOptions struct {
	Before   *string
	After    *string
	PageSize *string
	Prefix   *string
}

// GetTelephonyPrefixes calls the GET /api/v2/telephony/prefixes endpoint.
// Get prefixes
func GetTelephonyPrefixes(
	ctx context.Context,
	c *client.Client,
	pType string,
	opts *GetTelephonyPrefixesOptions,
) (*PrefixListing, error) {
	path := "/api/v2/telephony/prefixes"

	query := url.Values{}
	if pType != "" {
		query.Set("type", pType)
	}
	if opts != nil {
		if opts.Before != nil {
			query.Set("before", *opts.Before)
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		if opts.Prefix != nil {
			query.Set("prefix", *opts.Prefix)
		}
	}
	var out *PrefixListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyPrefixesSimulateCall calls the GET /api/v2/telephony/prefixes/simulate/call endpoint.
// Simulate call to test fraud prefix functionality
func GetTelephonyPrefixesSimulateCall(
	ctx context.Context,
	c *client.Client,
	number string,
) (*CallSimulationResult, error) {
	path := "/api/v2/telephony/prefixes/simulate/call"

	query := url.Values{}
	if number != "" {
		query.Set("number", number)
	}
	var out *CallSimulationResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonySettings calls the GET /api/v2/telephony/settings endpoint.
// Get the global telephony configuration.
func GetTelephonySettings(
	ctx context.Context,
	c *client.Client,
) (*TelephonySettings, error) {
	path := "/api/v2/telephony/settings"

	query := url.Values{}
	var out *TelephonySettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonySipmessagesConversation calls the GET /api/v2/telephony/sipmessages/conversations/{conversationId} endpoint.
// Get a SIP message.
//
// Get the raw form of the SIP message
func GetTelephonySipmessagesConversation(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) (*Callmessage, error) {
	path := "/api/v2/telephony/sipmessages/conversations/{conversationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *Callmessage
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonySipmessagesConversationHeadersOptions struct {
	Keys []string
}

// GetTelephonySipmessagesConversationHeaders calls the GET /api/v2/telephony/sipmessages/conversations/{conversationId}/headers endpoint.
// Get SIP headers.
//
// Get parsed SIP headers. Returns specific headers if key query parameters are added.
func GetTelephonySipmessagesConversationHeaders(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	opts *GetTelephonySipmessagesConversationHeadersOptions,
) (*Callheader, error) {
	path := "/api/v2/telephony/sipmessages/conversations/{conversationId}/headers"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Keys {
			if v != "" {
				query.Add("keys", v)
			}
		}
	}
	var out *Callheader
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonySiptracesOptions struct {
	CallId         *string
	ToUser         *string
	FromUser       *string
	ConversationId *string
}

// GetTelephonySiptraces calls the GET /api/v2/telephony/siptraces endpoint.
// Fetch SIP metadata that matches a given parameter. If exactMatch is passed as a parameter only sip records that have exactly that value will be returned. For example, some records contain conversationId but not all relevant records for that call may contain the conversationId so only a partial view of the call will be reflected
func GetTelephonySiptraces(
	ctx context.Context,
	c *client.Client,
	dateStart string,
	dateEnd string,
	opts *GetTelephonySiptracesOptions,
) (*SipSearchResult, error) {
	path := "/api/v2/telephony/siptraces"

	query := url.Values{}
	if dateStart != "" {
		query.Set("dateStart", dateStart)
	}
	if dateEnd != "" {
		query.Set("dateEnd", dateEnd)
	}
	if opts != nil {
		if opts.CallId != nil {
			query.Set("callId", *opts.CallId)
		}
		if opts.ToUser != nil {
			query.Set("toUser", *opts.ToUser)
		}
		if opts.FromUser != nil {
			query.Set("fromUser", *opts.FromUser)
		}
		if opts.ConversationId != nil {
			query.Set("conversationId", *opts.ConversationId)
		}
	}
	var out *SipSearchResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonySiptracesDownloadDownloadId calls the GET /api/v2/telephony/siptraces/download/{downloadId} endpoint.
// Get signed S3 URL for a pcap download
func GetTelephonySiptracesDownloadDownloadId(
	ctx context.Context,
	c *client.Client,
	downloadId string,
) (*SignedUrlResponse, error) {
	path := "/api/v2/telephony/siptraces/download/{downloadId}"
	path = strings.ReplaceAll(path, "{"+"downloadId"+"}", url.PathEscape(fmt.Sprint(downloadId)))

	query := url.Values{}
	var out *SignedUrlResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchTelephonyOrganizationLinkApproveRequestingOrganizationId calls the PATCH /api/v2/telephony/organization/link/approve/{requestingOrganizationId} endpoint.
// Approving a requested link
func PatchTelephonyOrganizationLinkApproveRequestingOrganizationId(
	ctx context.Context,
	c *client.Client,
	requestingOrganizationId string,
	body *OrganizationLinkApprovalRequest,
) error {
	path := "/api/v2/telephony/organization/link/approve/{requestingOrganizationId}"
	path = strings.ReplaceAll(path, "{"+"requestingOrganizationId"+"}", url.PathEscape(fmt.Sprint(requestingOrganizationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PostTelephonyCalleridgroups calls the POST /api/v2/telephony/calleridgroups endpoint.
// Creates a caller id group.
func PostTelephonyCalleridgroups(
	ctx context.Context,
	c *client.Client,
	body *CallerIdGroup,
) (*CallerIdGroup, error) {
	path := "/api/v2/telephony/calleridgroups"

	query := url.Values{}
	var out *CallerIdGroup
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostTelephonyCalleridgroupsSearchOptions struct {
	DivisionId []string
}

// PostTelephonyCalleridgroupsSearch calls the POST /api/v2/telephony/calleridgroups/search endpoint.
// Searches caller id groups.
func PostTelephonyCalleridgroupsSearch(
	ctx context.Context,
	c *client.Client,
	body *CallerIdGroupSearchRequest,
	opts *PostTelephonyCalleridgroupsSearchOptions,
) (*CallerIdGroupsSearchResponse, error) {
	path := "/api/v2/telephony/calleridgroups/search"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *CallerIdGroupsSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyNumbersRouting calls the POST /api/v2/telephony/numbers/routing endpoint.
// Update the routing of numbers for one or multiple organizations
func PostTelephonyNumbersRouting(
	ctx context.Context,
	c *client.Client,
	body []*NumberRoutingRequest,
) error {
	path := "/api/v2/telephony/numbers/routing"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostTelephonyNumbersRoutingAll calls the POST /api/v2/telephony/numbers/routing/all endpoint.
// Re-route all numbers on an organization
func PostTelephonyNumbersRoutingAll(
	ctx context.Context,
	c *client.Client,
	body *DisasterRecoveryAllRoutingRequest,
) error {
	path := "/api/v2/telephony/numbers/routing/all"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostTelephonyNumbersRoutingReset calls the POST /api/v2/telephony/numbers/routing/reset endpoint.
// Reset routing for organization
func PostTelephonyNumbersRoutingReset(
	ctx context.Context,
	c *client.Client,
	body *NumberRoutingResetOrganizationRequest,
) error {
	path := "/api/v2/telephony/numbers/routing/reset"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostTelephonyOrganizationLink calls the POST /api/v2/telephony/organization/link endpoint.
// Create a link with an organization
func PostTelephonyOrganizationLink(
	ctx context.Context,
	c *client.Client,
	body *CreateOrganizationLink,
) (*OrganizationLink, error) {
	path := "/api/v2/telephony/organization/link"

	query := url.Values{}
	var out *OrganizationLink
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyPrefixesBulk calls the POST /api/v2/telephony/prefixes/bulk endpoint.
// Bulk save prefixes
func PostTelephonyPrefixesBulk(
	ctx context.Context,
	c *client.Client,
	body *BulkPrefixesRequest,
) (*BulkPrefixesResponse, error) {
	path := "/api/v2/telephony/prefixes/bulk"

	query := url.Values{}
	var out *BulkPrefixesResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonySiptracesDownload calls the POST /api/v2/telephony/siptraces/download endpoint.
// Request a download of a pcap file to S3
func PostTelephonySiptracesDownload(
	ctx context.Context,
	c *client.Client,
	body *SIPSearchPublicRequest,
) (*SipDownloadResponse, error) {
	path := "/api/v2/telephony/siptraces/download"

	query := url.Values{}
	var out *SipDownloadResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutTelephonyAgentGreetings calls the PUT /api/v2/telephony/agents/{agentId}/greetings endpoint.
// Updates an agent's greetings.
func PutTelephonyAgentGreetings(
	ctx context.Context,
	c *client.Client,
	agentId string,
	body *AgentGreeting,
) (*AgentGreeting, error) {
	path := "/api/v2/telephony/agents/{agentId}/greetings"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))

	query := url.Values{}
	var out *AgentGreeting
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutTelephonyAgentsGreetingsMe calls the PUT /api/v2/telephony/agents/greetings/me endpoint.
// Updates the agent's own greetings.
func PutTelephonyAgentsGreetingsMe(
	ctx context.Context,
	c *client.Client,
	body *SelfAgentGreeting,
) (*SelfAgentGreeting, error) {
	path := "/api/v2/telephony/agents/greetings/me"

	query := url.Values{}
	var out *SelfAgentGreeting
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutTelephonyCalleridgroup calls the PUT /api/v2/telephony/calleridgroups/{callerIdGroupId} endpoint.
// Updates a caller id group.
func PutTelephonyCalleridgroup(
	ctx context.Context,
	c *client.Client,
	callerIdGroupId string,
	body *CallerIdGroup,
) (*CallerIdGroup, error) {
	path := "/api/v2/telephony/calleridgroups/{callerIdGroupId}"
	path = strings.ReplaceAll(path, "{"+"callerIdGroupId"+"}", url.PathEscape(fmt.Sprint(callerIdGroupId)))

	query := url.Values{}
	var out *CallerIdGroup
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutTelephonySettings calls the PUT /api/v2/telephony/settings endpoint.
// Update the global telephony configuration.
func PutTelephonySettings(
	ctx context.Context,
	c *client.Client,
	body *TelephonySettings,
) (*TelephonySettings, error) {
	path := "/api/v2/telephony/settings"

	query := url.Values{}
	var out *TelephonySettings
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
