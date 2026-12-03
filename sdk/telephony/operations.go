package telephony

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteTelephonyOrganizationLinkTargetOrganizationId: Delete a link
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

// GetTelephonyAgentGreetings: Get an agent's greetings.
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

// GetTelephonyAgentsGreetingsMe: Get the agent's own greetings.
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

// GetTelephonyCallsMetrics: Get the concurrent call metrics for a given organization.
func GetTelephonyCallsMetrics(
	ctx context.Context,
	c *client.Client,
	metricType string,
) (*OrganizationCallMetrics, error) {
	path := "/api/v2/telephony/calls/metrics"

	query := url.Values{}
	if metricType != "" {
		query.Set("metricType", metricType)
	}
	var out *OrganizationCallMetrics
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyMediaregions: Retrieve the list of AWS regions media can stream through.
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

// GetTelephonyNumbersRouting: Get Number Routings by organizationId
func GetTelephonyNumbersRouting(
	ctx context.Context,
	c *client.Client,
	before string,
	after string,
	pageSize string,
	numberId string,
	activeRoutingOrganizationId string,
	ownerOrganizationId string,
	status string,
) (*NumberRoutingListing, error) {
	path := "/api/v2/telephony/numbers/routing"

	query := url.Values{}
	if before != "" {
		query.Set("before", before)
	}
	if after != "" {
		query.Set("after", after)
	}
	if pageSize != "" {
		query.Set("pageSize", pageSize)
	}
	if numberId != "" {
		query.Set("numberId", numberId)
	}
	if activeRoutingOrganizationId != "" {
		query.Set("activeRoutingOrganizationId", activeRoutingOrganizationId)
	}
	if ownerOrganizationId != "" {
		query.Set("ownerOrganizationId", ownerOrganizationId)
	}
	if status != "" {
		query.Set("status", status)
	}
	var out *NumberRoutingListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyOrganizationLink: Get organization links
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

// GetTelephonyOrganizationLinkRegions: Get all the replica regions by primary region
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

// GetTelephonyPrefixes: Get prefixes
func GetTelephonyPrefixes(
	ctx context.Context,
	c *client.Client,
	before string,
	after string,
	pageSize string,
	prefix string,
	pType string,
) (*PrefixListing, error) {
	path := "/api/v2/telephony/prefixes"

	query := url.Values{}
	if before != "" {
		query.Set("before", before)
	}
	if after != "" {
		query.Set("after", after)
	}
	if pageSize != "" {
		query.Set("pageSize", pageSize)
	}
	if prefix != "" {
		query.Set("prefix", prefix)
	}
	if pType != "" {
		query.Set("type", pType)
	}
	var out *PrefixListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyPrefixesSimulateCall: Simulate call to test fraud prefix functionality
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

// GetTelephonySettings: Get the global telephony configuration.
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

// GetTelephonySipmessagesConversation: Get a SIP message.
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

// GetTelephonySipmessagesConversationHeaders: Get SIP headers.
func GetTelephonySipmessagesConversationHeaders(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	keys []string,
) (*Callheader, error) {
	path := "/api/v2/telephony/sipmessages/conversations/{conversationId}/headers"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	for _, v := range keys {
		if v != "" {
			query.Add("keys", v)
		}
	}
	var out *Callheader
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonySiptraces: Fetch SIP metadata
func GetTelephonySiptraces(
	ctx context.Context,
	c *client.Client,
	callId string,
	toUser string,
	fromUser string,
	conversationId string,
	dateStart string,
	dateEnd string,
) (*SipSearchResult, error) {
	path := "/api/v2/telephony/siptraces"

	query := url.Values{}
	if callId != "" {
		query.Set("callId", callId)
	}
	if toUser != "" {
		query.Set("toUser", toUser)
	}
	if fromUser != "" {
		query.Set("fromUser", fromUser)
	}
	if conversationId != "" {
		query.Set("conversationId", conversationId)
	}
	if dateStart != "" {
		query.Set("dateStart", dateStart)
	}
	if dateEnd != "" {
		query.Set("dateEnd", dateEnd)
	}
	var out *SipSearchResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonySiptracesDownloadDownloadId: Get signed S3 URL for a pcap download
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

// PatchTelephonyOrganizationLinkApproveRequestingOrganizationId: Approving a requested link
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

// PostTelephonyNumbersRouting: Update the routing of numbers for one or multiple organizations
func PostTelephonyNumbersRouting(
	ctx context.Context,
	c *client.Client,
	body []*NumberRoutingRequest,
) error {
	path := "/api/v2/telephony/numbers/routing"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostTelephonyNumbersRoutingAll: Re-route all numbers on an organization
func PostTelephonyNumbersRoutingAll(
	ctx context.Context,
	c *client.Client,
	body *DisasterRecoveryAllRoutingRequest,
) error {
	path := "/api/v2/telephony/numbers/routing/all"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostTelephonyNumbersRoutingReset: Reset routing for organization
func PostTelephonyNumbersRoutingReset(
	ctx context.Context,
	c *client.Client,
	body *NumberRoutingResetOrganizationRequest,
) error {
	path := "/api/v2/telephony/numbers/routing/reset"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostTelephonyOrganizationLink: Create a link with an organization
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

// PostTelephonyPrefixesBulk: Bulk save prefixes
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

// PostTelephonySiptracesDownload: Request a download of a pcap file to S3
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

// PutTelephonyAgentGreetings: Updates an agent's greetings.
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

// PutTelephonyAgentsGreetingsMe: Updates the agent's own greetings.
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

// PutTelephonySettings: Update the global telephony configuration.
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
