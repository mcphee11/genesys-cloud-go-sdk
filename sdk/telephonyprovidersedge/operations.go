package telephonyprovidersedge

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteTelephonyProvidersEdge calls the DELETE /api/v2/telephony/providers/edges/{edgeId} endpoint.
// Delete a edge.
func DeleteTelephonyProvidersEdge(
	ctx context.Context,
	c *client.Client,
	edgeId string,
) error {
	path := "/api/v2/telephony/providers/edges/{edgeId}"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTelephonyProvidersEdgeLogicalinterface calls the DELETE /api/v2/telephony/providers/edges/{edgeId}/logicalinterfaces/{interfaceId} endpoint.
// Delete an edge logical interface
func DeleteTelephonyProvidersEdgeLogicalinterface(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	interfaceId string,
) error {
	path := "/api/v2/telephony/providers/edges/{edgeId}/logicalinterfaces/{interfaceId}"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))
	path = strings.ReplaceAll(path, "{"+"interfaceId"+"}", url.PathEscape(fmt.Sprint(interfaceId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTelephonyProvidersEdgeSoftwareupdate calls the DELETE /api/v2/telephony/providers/edges/{edgeId}/softwareupdate endpoint.
// Cancels any in-progress update for this edge.
func DeleteTelephonyProvidersEdgeSoftwareupdate(
	ctx context.Context,
	c *client.Client,
	edgeId string,
) error {
	path := "/api/v2/telephony/providers/edges/{edgeId}/softwareupdate"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTelephonyProvidersEdgesAlertablepresences calls the DELETE /api/v2/telephony/providers/edges/alertablepresences endpoint.
// Deletes alertable presences overrides.
func DeleteTelephonyProvidersEdgesAlertablepresences(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/telephony/providers/edges/alertablepresences"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTelephonyProvidersEdgesCertificateauthority calls the DELETE /api/v2/telephony/providers/edges/certificateauthorities/{certificateId} endpoint.
// Delete a certificate authority.
func DeleteTelephonyProvidersEdgesCertificateauthority(
	ctx context.Context,
	c *client.Client,
	certificateId string,
) error {
	path := "/api/v2/telephony/providers/edges/certificateauthorities/{certificateId}"
	path = strings.ReplaceAll(path, "{"+"certificateId"+"}", url.PathEscape(fmt.Sprint(certificateId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTelephonyProvidersEdgesDidpool calls the DELETE /api/v2/telephony/providers/edges/didpools/{didPoolId} endpoint.
// Delete a DID Pool by ID.
func DeleteTelephonyProvidersEdgesDidpool(
	ctx context.Context,
	c *client.Client,
	didPoolId string,
) error {
	path := "/api/v2/telephony/providers/edges/didpools/{didPoolId}"
	path = strings.ReplaceAll(path, "{"+"didPoolId"+"}", url.PathEscape(fmt.Sprint(didPoolId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTelephonyProvidersEdgesEdgegroup calls the DELETE /api/v2/telephony/providers/edges/edgegroups/{edgeGroupId} endpoint.
// Delete an edge group.
func DeleteTelephonyProvidersEdgesEdgegroup(
	ctx context.Context,
	c *client.Client,
	edgeGroupId string,
) error {
	path := "/api/v2/telephony/providers/edges/edgegroups/{edgeGroupId}"
	path = strings.ReplaceAll(path, "{"+"edgeGroupId"+"}", url.PathEscape(fmt.Sprint(edgeGroupId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTelephonyProvidersEdgesExtensionpool calls the DELETE /api/v2/telephony/providers/edges/extensionpools/{extensionPoolId} endpoint.
// Delete an extension pool by ID
func DeleteTelephonyProvidersEdgesExtensionpool(
	ctx context.Context,
	c *client.Client,
	extensionPoolId string,
) error {
	path := "/api/v2/telephony/providers/edges/extensionpools/{extensionPoolId}"
	path = strings.ReplaceAll(path, "{"+"extensionPoolId"+"}", url.PathEscape(fmt.Sprint(extensionPoolId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTelephonyProvidersEdgesPhone calls the DELETE /api/v2/telephony/providers/edges/phones/{phoneId} endpoint.
// Delete a Phone by ID
func DeleteTelephonyProvidersEdgesPhone(
	ctx context.Context,
	c *client.Client,
	phoneId string,
) error {
	path := "/api/v2/telephony/providers/edges/phones/{phoneId}"
	path = strings.ReplaceAll(path, "{"+"phoneId"+"}", url.PathEscape(fmt.Sprint(phoneId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTelephonyProvidersEdgesPhonebasesetting calls the DELETE /api/v2/telephony/providers/edges/phonebasesettings/{phoneBaseId} endpoint.
// Delete a Phone Base Settings by ID
func DeleteTelephonyProvidersEdgesPhonebasesetting(
	ctx context.Context,
	c *client.Client,
	phoneBaseId string,
) error {
	path := "/api/v2/telephony/providers/edges/phonebasesettings/{phoneBaseId}"
	path = strings.ReplaceAll(path, "{"+"phoneBaseId"+"}", url.PathEscape(fmt.Sprint(phoneBaseId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTelephonyProvidersEdgesSite calls the DELETE /api/v2/telephony/providers/edges/sites/{siteId} endpoint.
// Delete a Site by ID
func DeleteTelephonyProvidersEdgesSite(
	ctx context.Context,
	c *client.Client,
	siteId string,
) error {
	path := "/api/v2/telephony/providers/edges/sites/{siteId}"
	path = strings.ReplaceAll(path, "{"+"siteId"+"}", url.PathEscape(fmt.Sprint(siteId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTelephonyProvidersEdgesSiteOutboundroute calls the DELETE /api/v2/telephony/providers/edges/sites/{siteId}/outboundroutes/{outboundRouteId} endpoint.
// Delete Outbound Route
func DeleteTelephonyProvidersEdgesSiteOutboundroute(
	ctx context.Context,
	c *client.Client,
	siteId string,
	outboundRouteId string,
) error {
	path := "/api/v2/telephony/providers/edges/sites/{siteId}/outboundroutes/{outboundRouteId}"
	path = strings.ReplaceAll(path, "{"+"siteId"+"}", url.PathEscape(fmt.Sprint(siteId)))
	path = strings.ReplaceAll(path, "{"+"outboundRouteId"+"}", url.PathEscape(fmt.Sprint(outboundRouteId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTelephonyProvidersEdgesTrunkbasesetting calls the DELETE /api/v2/telephony/providers/edges/trunkbasesettings/{trunkBaseSettingsId} endpoint.
// Delete a Trunk Base Settings object by ID
func DeleteTelephonyProvidersEdgesTrunkbasesetting(
	ctx context.Context,
	c *client.Client,
	trunkBaseSettingsId string,
) error {
	path := "/api/v2/telephony/providers/edges/trunkbasesettings/{trunkBaseSettingsId}"
	path = strings.ReplaceAll(path, "{"+"trunkBaseSettingsId"+"}", url.PathEscape(fmt.Sprint(trunkBaseSettingsId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type GetTelephonyProvidersEdgeOptions struct {
	Expand []string
}

// GetTelephonyProvidersEdge calls the GET /api/v2/telephony/providers/edges/{edgeId} endpoint.
// Get edge.
func GetTelephonyProvidersEdge(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	opts *GetTelephonyProvidersEdgeOptions,
) (*Edge, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *Edge
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgeDiagnosticNslookup calls the GET /api/v2/telephony/providers/edges/{edgeId}/diagnostic/nslookup endpoint.
// Get networking-related information from an Edge for a target IP or host.
func GetTelephonyProvidersEdgeDiagnosticNslookup(
	ctx context.Context,
	c *client.Client,
	edgeId string,
) (*EdgeNetworkDiagnosticResponse, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/diagnostic/nslookup"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	var out *EdgeNetworkDiagnosticResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgeDiagnosticPing calls the GET /api/v2/telephony/providers/edges/{edgeId}/diagnostic/ping endpoint.
// Get networking-related information from an Edge for a target IP or host.
func GetTelephonyProvidersEdgeDiagnosticPing(
	ctx context.Context,
	c *client.Client,
	edgeId string,
) (*EdgeNetworkDiagnosticResponse, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/diagnostic/ping"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	var out *EdgeNetworkDiagnosticResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgeDiagnosticRoute calls the GET /api/v2/telephony/providers/edges/{edgeId}/diagnostic/route endpoint.
// Get networking-related information from an Edge for a target IP or host.
func GetTelephonyProvidersEdgeDiagnosticRoute(
	ctx context.Context,
	c *client.Client,
	edgeId string,
) (*EdgeNetworkDiagnosticResponse, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/diagnostic/route"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	var out *EdgeNetworkDiagnosticResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgeDiagnosticTracepath calls the GET /api/v2/telephony/providers/edges/{edgeId}/diagnostic/tracepath endpoint.
// Get networking-related information from an Edge for a target IP or host.
func GetTelephonyProvidersEdgeDiagnosticTracepath(
	ctx context.Context,
	c *client.Client,
	edgeId string,
) (*EdgeNetworkDiagnosticResponse, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/diagnostic/tracepath"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	var out *EdgeNetworkDiagnosticResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyProvidersEdgeLogicalinterfaceOptions struct {
	Expand []string
}

// GetTelephonyProvidersEdgeLogicalinterface calls the GET /api/v2/telephony/providers/edges/{edgeId}/logicalinterfaces/{interfaceId} endpoint.
// Get an edge logical interface
func GetTelephonyProvidersEdgeLogicalinterface(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	interfaceId string,
	opts *GetTelephonyProvidersEdgeLogicalinterfaceOptions,
) (*DomainLogicalInterface, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/logicalinterfaces/{interfaceId}"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))
	path = strings.ReplaceAll(path, "{"+"interfaceId"+"}", url.PathEscape(fmt.Sprint(interfaceId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *DomainLogicalInterface
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyProvidersEdgeLogicalinterfacesOptions struct {
	Expand []string
}

// GetTelephonyProvidersEdgeLogicalinterfaces calls the GET /api/v2/telephony/providers/edges/{edgeId}/logicalinterfaces endpoint.
// Get edge logical interfaces.
//
// Retrieve a list of all configured logical interfaces from a specific edge.
func GetTelephonyProvidersEdgeLogicalinterfaces(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	opts *GetTelephonyProvidersEdgeLogicalinterfacesOptions,
) (*LogicalInterfaceEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/logicalinterfaces"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *LogicalInterfaceEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgeLogsJob calls the GET /api/v2/telephony/providers/edges/{edgeId}/logs/jobs/{jobId} endpoint.
// Get an Edge logs job.
func GetTelephonyProvidersEdgeLogsJob(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	jobId string,
) (*EdgeLogsJob, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/logs/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *EdgeLogsJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgeMetrics calls the GET /api/v2/telephony/providers/edges/{edgeId}/metrics endpoint.
// Get the edge metrics.
func GetTelephonyProvidersEdgeMetrics(
	ctx context.Context,
	c *client.Client,
	edgeId string,
) (*EdgeMetrics, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/metrics"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	var out *EdgeMetrics
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgePhysicalinterface calls the GET /api/v2/telephony/providers/edges/{edgeId}/physicalinterfaces/{interfaceId} endpoint.
// Get edge physical interface.
//
// Retrieve a physical interface from a specific edge.
func GetTelephonyProvidersEdgePhysicalinterface(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	interfaceId string,
) (*DomainPhysicalInterface, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/physicalinterfaces/{interfaceId}"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))
	path = strings.ReplaceAll(path, "{"+"interfaceId"+"}", url.PathEscape(fmt.Sprint(interfaceId)))

	query := url.Values{}
	var out *DomainPhysicalInterface
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgePhysicalinterfaces calls the GET /api/v2/telephony/providers/edges/{edgeId}/physicalinterfaces endpoint.
// Retrieve a list of all configured physical interfaces from a specific edge.
func GetTelephonyProvidersEdgePhysicalinterfaces(
	ctx context.Context,
	c *client.Client,
	edgeId string,
) (*PhysicalInterfaceEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/physicalinterfaces"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	var out *PhysicalInterfaceEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgeSetuppackage calls the GET /api/v2/telephony/providers/edges/{edgeId}/setuppackage endpoint.
// Get the setup package for a locally deployed edge device. This is needed to complete the setup process for the virtual edge.
func GetTelephonyProvidersEdgeSetuppackage(
	ctx context.Context,
	c *client.Client,
	edgeId string,
) (*VmPairingInfo, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/setuppackage"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	var out *VmPairingInfo
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgeSoftwareupdate calls the GET /api/v2/telephony/providers/edges/{edgeId}/softwareupdate endpoint.
// Gets software update status information about any edge.
func GetTelephonyProvidersEdgeSoftwareupdate(
	ctx context.Context,
	c *client.Client,
	edgeId string,
) (*DomainEdgeSoftwareUpdateDto, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/softwareupdate"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	var out *DomainEdgeSoftwareUpdateDto
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgeSoftwareversions calls the GET /api/v2/telephony/providers/edges/{edgeId}/softwareversions endpoint.
// Gets all the available software versions for this edge.
func GetTelephonyProvidersEdgeSoftwareversions(
	ctx context.Context,
	c *client.Client,
	edgeId string,
) (*DomainEdgeSoftwareVersionDtoEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/softwareversions"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	var out *DomainEdgeSoftwareVersionDtoEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyProvidersEdgeTrunksOptions struct {
	PageNumber  *int
	PageSize    *int
	SortBy      *string
	SortOrder   *string
	TrunkBaseId *string
	TrunkType   *string
}

// GetTelephonyProvidersEdgeTrunks calls the GET /api/v2/telephony/providers/edges/{edgeId}/trunks endpoint.
// Get the list of available trunks for the given Edge.
//
// Trunks are created by assigning trunk base settings to an Edge or Edge Group.
func GetTelephonyProvidersEdgeTrunks(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	opts *GetTelephonyProvidersEdgeTrunksOptions,
) (*TrunkEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/trunks"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.TrunkBaseId != nil {
			query.Set("trunkBase.id", *opts.TrunkBaseId)
		}
		if opts.TrunkType != nil {
			query.Set("trunkType", *opts.TrunkType)
		}
	}
	var out *TrunkEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgeTrunksAllPages fetches all pages from GetTelephonyProvidersEdgeTrunks and concatenates Entities into a single *TrunkEntityListing.
func GetTelephonyProvidersEdgeTrunksAllPages(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	opts *GetTelephonyProvidersEdgeTrunksOptions,
) (*TrunkEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgeTrunksOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdgeTrunks(
		ctx,
		c,
		edgeId,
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

		nextPage, err := GetTelephonyProvidersEdgeTrunks(
			ctx,
			c,
			edgeId,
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

type GetTelephonyProvidersEdgesOptions struct {
	PageSize       *int
	PageNumber     *int
	Name           *string
	SiteId         *string
	EdgeGroupId    *string
	SortBy         *string
	Managed        *bool
	ShowCloudMedia *bool
}

// GetTelephonyProvidersEdges calls the GET /api/v2/telephony/providers/edges endpoint.
// Get the list of edges.
func GetTelephonyProvidersEdges(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesOptions,
) (*EdgeEntityListing, error) {
	path := "/api/v2/telephony/providers/edges"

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
		if opts.SiteId != nil {
			query.Set("site.id", *opts.SiteId)
		}
		if opts.EdgeGroupId != nil {
			query.Set("edgeGroup.id", *opts.EdgeGroupId)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.Managed != nil {
			query.Set("managed", fmt.Sprint(*opts.Managed))
		}
		if opts.ShowCloudMedia != nil {
			query.Set("showCloudMedia", fmt.Sprint(*opts.ShowCloudMedia))
		}
	}
	var out *EdgeEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesAllPages fetches all pages from GetTelephonyProvidersEdges and concatenates Entities into a single *EdgeEntityListing.
func GetTelephonyProvidersEdgesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesOptions,
) (*EdgeEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdges(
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

		nextPage, err := GetTelephonyProvidersEdges(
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

type GetTelephonyProvidersEdgesAlertablepresencesOptions struct {
	Type *string
}

// GetTelephonyProvidersEdgesAlertablepresences calls the GET /api/v2/telephony/providers/edges/alertablepresences endpoint.
// Get the list alertable presences. The 'type' query parameter can be used to If there are any overrides, this is the list of overrides; if there are no overrides, it is the default list.
func GetTelephonyProvidersEdgesAlertablepresences(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesAlertablepresencesOptions,
) (*AlertablePresences, error) {
	path := "/api/v2/telephony/providers/edges/alertablepresences"

	query := url.Values{}
	if opts != nil {
		if opts.Type != nil {
			query.Set("type", *opts.Type)
		}
	}
	var out *AlertablePresences
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesCertificateauthorities calls the GET /api/v2/telephony/providers/edges/certificateauthorities endpoint.
// Get the list of certificate authorities.
func GetTelephonyProvidersEdgesCertificateauthorities(
	ctx context.Context,
	c *client.Client,
) (*CertificateAuthorityEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/certificateauthorities"

	query := url.Values{}
	var out *CertificateAuthorityEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesCertificateauthority calls the GET /api/v2/telephony/providers/edges/certificateauthorities/{certificateId} endpoint.
// Get a certificate authority.
func GetTelephonyProvidersEdgesCertificateauthority(
	ctx context.Context,
	c *client.Client,
	certificateId string,
) (*DomainCertificateAuthority, error) {
	path := "/api/v2/telephony/providers/edges/certificateauthorities/{certificateId}"
	path = strings.ReplaceAll(path, "{"+"certificateId"+"}", url.PathEscape(fmt.Sprint(certificateId)))

	query := url.Values{}
	var out *DomainCertificateAuthority
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesDid calls the GET /api/v2/telephony/providers/edges/dids/{didId} endpoint.
// Get a DID by ID.
func GetTelephonyProvidersEdgesDid(
	ctx context.Context,
	c *client.Client,
	didId string,
) (*DID, error) {
	path := "/api/v2/telephony/providers/edges/dids/{didId}"
	path = strings.ReplaceAll(path, "{"+"didId"+"}", url.PathEscape(fmt.Sprint(didId)))

	query := url.Values{}
	var out *DID
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesDidpool calls the GET /api/v2/telephony/providers/edges/didpools/{didPoolId} endpoint.
// Get a DID Pool by ID.
func GetTelephonyProvidersEdgesDidpool(
	ctx context.Context,
	c *client.Client,
	didPoolId string,
) (*DIDPool, error) {
	path := "/api/v2/telephony/providers/edges/didpools/{didPoolId}"
	path = strings.ReplaceAll(path, "{"+"didPoolId"+"}", url.PathEscape(fmt.Sprint(didPoolId)))

	query := url.Values{}
	var out *DIDPool
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyProvidersEdgesDidpoolsOptions struct {
	PageSize   *int
	PageNumber *int
	SortBy     *string
	Id         []string
}

// GetTelephonyProvidersEdgesDidpools calls the GET /api/v2/telephony/providers/edges/didpools endpoint.
// Get a listing of DID Pools
func GetTelephonyProvidersEdgesDidpools(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesDidpoolsOptions,
) (*DIDPoolEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/didpools"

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
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
	}
	var out *DIDPoolEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesDidpoolsAllPages fetches all pages from GetTelephonyProvidersEdgesDidpools and concatenates Entities into a single *DIDPoolEntityListing.
func GetTelephonyProvidersEdgesDidpoolsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesDidpoolsOptions,
) (*DIDPoolEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgesDidpoolsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdgesDidpools(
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

		nextPage, err := GetTelephonyProvidersEdgesDidpools(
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

type GetTelephonyProvidersEdgesDidpoolsDidsOptions struct {
	Id          []string
	NumberMatch *string
	PageSize    *int
	PageNumber  *int
	SortOrder   *string
}

// GetTelephonyProvidersEdgesDidpoolsDids calls the GET /api/v2/telephony/providers/edges/didpools/dids endpoint.
// Get a listing of unassigned and/or assigned numbers in a set of DID Pools.
func GetTelephonyProvidersEdgesDidpoolsDids(
	ctx context.Context,
	c *client.Client,
	pType string,
	opts *GetTelephonyProvidersEdgesDidpoolsDidsOptions,
) (*DIDNumberEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/didpools/dids"

	query := url.Values{}
	if pType != "" {
		query.Set("type", pType)
	}
	if opts != nil {
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.NumberMatch != nil {
			query.Set("numberMatch", *opts.NumberMatch)
		}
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
	var out *DIDNumberEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesDidpoolsDidsAllPages fetches all pages from GetTelephonyProvidersEdgesDidpoolsDids and concatenates Entities into a single *DIDNumberEntityListing.
func GetTelephonyProvidersEdgesDidpoolsDidsAllPages(
	ctx context.Context,
	c *client.Client,
	pType string,
	opts *GetTelephonyProvidersEdgesDidpoolsDidsOptions,
) (*DIDNumberEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgesDidpoolsDidsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdgesDidpoolsDids(
		ctx,
		c,
		pType,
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

		nextPage, err := GetTelephonyProvidersEdgesDidpoolsDids(
			ctx,
			c,
			pType,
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

type GetTelephonyProvidersEdgesDidsOptions struct {
	PageSize    *int
	PageNumber  *int
	SortBy      *string
	SortOrder   *string
	PhoneNumber *string
	OwnerId     *string
	DidPoolId   *string
	Id          []string
}

// GetTelephonyProvidersEdgesDids calls the GET /api/v2/telephony/providers/edges/dids endpoint.
// Get a listing of DIDs
func GetTelephonyProvidersEdgesDids(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesDidsOptions,
) (*DIDEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/dids"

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
		if opts.PhoneNumber != nil {
			query.Set("phoneNumber", *opts.PhoneNumber)
		}
		if opts.OwnerId != nil {
			query.Set("owner.id", *opts.OwnerId)
		}
		if opts.DidPoolId != nil {
			query.Set("didPool.id", *opts.DidPoolId)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
	}
	var out *DIDEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesDidsAllPages fetches all pages from GetTelephonyProvidersEdgesDids and concatenates Entities into a single *DIDEntityListing.
func GetTelephonyProvidersEdgesDidsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesDidsOptions,
) (*DIDEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgesDidsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdgesDids(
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

		nextPage, err := GetTelephonyProvidersEdgesDids(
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

type GetTelephonyProvidersEdgesEdgegroupOptions struct {
	Expand []string
}

// GetTelephonyProvidersEdgesEdgegroup calls the GET /api/v2/telephony/providers/edges/edgegroups/{edgeGroupId} endpoint.
// Get edge group.
func GetTelephonyProvidersEdgesEdgegroup(
	ctx context.Context,
	c *client.Client,
	edgeGroupId string,
	opts *GetTelephonyProvidersEdgesEdgegroupOptions,
) (*EdgeGroup, error) {
	path := "/api/v2/telephony/providers/edges/edgegroups/{edgeGroupId}"
	path = strings.ReplaceAll(path, "{"+"edgeGroupId"+"}", url.PathEscape(fmt.Sprint(edgeGroupId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *EdgeGroup
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesEdgegroupEdgetrunkbase calls the GET /api/v2/telephony/providers/edges/edgegroups/{edgegroupId}/edgetrunkbases/{edgetrunkbaseId} endpoint.
// Gets the edge trunk base associated with the edge group
func GetTelephonyProvidersEdgesEdgegroupEdgetrunkbase(
	ctx context.Context,
	c *client.Client,
	edgegroupId string,
	edgetrunkbaseId string,
) (*EdgeTrunkBase, error) {
	path := "/api/v2/telephony/providers/edges/edgegroups/{edgegroupId}/edgetrunkbases/{edgetrunkbaseId}"
	path = strings.ReplaceAll(path, "{"+"edgegroupId"+"}", url.PathEscape(fmt.Sprint(edgegroupId)))
	path = strings.ReplaceAll(path, "{"+"edgetrunkbaseId"+"}", url.PathEscape(fmt.Sprint(edgetrunkbaseId)))

	query := url.Values{}
	var out *EdgeTrunkBase
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyProvidersEdgesEdgegroupsOptions struct {
	PageSize   *int
	PageNumber *int
	Name       *string
	SortBy     *string
	Managed    *bool
}

// GetTelephonyProvidersEdgesEdgegroups calls the GET /api/v2/telephony/providers/edges/edgegroups endpoint.
// Get the list of edge groups.
func GetTelephonyProvidersEdgesEdgegroups(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesEdgegroupsOptions,
) (*EdgeGroupEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/edgegroups"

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
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.Managed != nil {
			query.Set("managed", fmt.Sprint(*opts.Managed))
		}
	}
	var out *EdgeGroupEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesEdgegroupsAllPages fetches all pages from GetTelephonyProvidersEdgesEdgegroups and concatenates Entities into a single *EdgeGroupEntityListing.
func GetTelephonyProvidersEdgesEdgegroupsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesEdgegroupsOptions,
) (*EdgeGroupEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgesEdgegroupsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdgesEdgegroups(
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

		nextPage, err := GetTelephonyProvidersEdgesEdgegroups(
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

// GetTelephonyProvidersEdgesEdgeversionreport calls the GET /api/v2/telephony/providers/edges/edgeversionreport endpoint.
// Get the edge version report.
//
// The report will not have consistent data about the edge version(s) until all edges have been reset.
func GetTelephonyProvidersEdgesEdgeversionreport(
	ctx context.Context,
	c *client.Client,
) (*EdgeVersionReport, error) {
	path := "/api/v2/telephony/providers/edges/edgeversionreport"

	query := url.Values{}
	var out *EdgeVersionReport
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesExpired calls the GET /api/v2/telephony/providers/edges/expired endpoint.
// List of edges more than 4 edge versions behind the latest software.
func GetTelephonyProvidersEdgesExpired(
	ctx context.Context,
	c *client.Client,
) (*ExpiredEdgeListing, error) {
	path := "/api/v2/telephony/providers/edges/expired"

	query := url.Values{}
	var out *ExpiredEdgeListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesExtension calls the GET /api/v2/telephony/providers/edges/extensions/{extensionId} endpoint.
// Get an extension by ID.
func GetTelephonyProvidersEdgesExtension(
	ctx context.Context,
	c *client.Client,
	extensionId string,
) (*Extension, error) {
	path := "/api/v2/telephony/providers/edges/extensions/{extensionId}"
	path = strings.ReplaceAll(path, "{"+"extensionId"+"}", url.PathEscape(fmt.Sprint(extensionId)))

	query := url.Values{}
	var out *Extension
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesExtensionpool calls the GET /api/v2/telephony/providers/edges/extensionpools/{extensionPoolId} endpoint.
// Get an extension pool by ID
func GetTelephonyProvidersEdgesExtensionpool(
	ctx context.Context,
	c *client.Client,
	extensionPoolId string,
) (*ExtensionPool, error) {
	path := "/api/v2/telephony/providers/edges/extensionpools/{extensionPoolId}"
	path = strings.ReplaceAll(path, "{"+"extensionPoolId"+"}", url.PathEscape(fmt.Sprint(extensionPoolId)))

	query := url.Values{}
	var out *ExtensionPool
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyProvidersEdgesExtensionpoolsOptions struct {
	PageSize   *int
	PageNumber *int
	SortBy     *string
	Number     *string
	DivisionId []string
}

// GetTelephonyProvidersEdgesExtensionpools calls the GET /api/v2/telephony/providers/edges/extensionpools endpoint.
// Get a listing of extension pools
func GetTelephonyProvidersEdgesExtensionpools(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesExtensionpoolsOptions,
) (*ExtensionPoolEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/extensionpools"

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
		if opts.Number != nil {
			query.Set("number", *opts.Number)
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *ExtensionPoolEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesExtensionpoolsAllPages fetches all pages from GetTelephonyProvidersEdgesExtensionpools and concatenates Entities into a single *ExtensionPoolEntityListing.
func GetTelephonyProvidersEdgesExtensionpoolsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesExtensionpoolsOptions,
) (*ExtensionPoolEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgesExtensionpoolsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdgesExtensionpools(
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

		nextPage, err := GetTelephonyProvidersEdgesExtensionpools(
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

type GetTelephonyProvidersEdgesExtensionpoolsDivisionviewsOptions struct {
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
	Id         []string
	Name       *string
	DivisionId []string
}

// GetTelephonyProvidersEdgesExtensionpoolsDivisionviews calls the GET /api/v2/telephony/providers/edges/extensionpools/divisionviews endpoint.
// Get a pageable list of basic extension pool objects filterable by query parameters.
//
// This returns extension pools consisting of name and division. If one or more IDs are specified, the search will fetch extension pools that match the given ID(s) and not use any additional supplied query parameters in the search.
func GetTelephonyProvidersEdgesExtensionpoolsDivisionviews(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesExtensionpoolsDivisionviewsOptions,
) (*ExtensionPoolDivisionViewEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/extensionpools/divisionviews"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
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
	}
	var out *ExtensionPoolDivisionViewEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesExtensionpoolsDivisionviewsAllPages fetches all pages from GetTelephonyProvidersEdgesExtensionpoolsDivisionviews and concatenates Entities into a single *ExtensionPoolDivisionViewEntityListing.
func GetTelephonyProvidersEdgesExtensionpoolsDivisionviewsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesExtensionpoolsDivisionviewsOptions,
) (*ExtensionPoolDivisionViewEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgesExtensionpoolsDivisionviewsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdgesExtensionpoolsDivisionviews(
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

		nextPage, err := GetTelephonyProvidersEdgesExtensionpoolsDivisionviews(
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

type GetTelephonyProvidersEdgesExtensionsOptions struct {
	PageSize   *int
	PageNumber *int
	SortBy     *string
	SortOrder  *string
	Number     *string
}

// GetTelephonyProvidersEdgesExtensions calls the GET /api/v2/telephony/providers/edges/extensions endpoint.
// Get a listing of extensions
func GetTelephonyProvidersEdgesExtensions(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesExtensionsOptions,
) (*ExtensionEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/extensions"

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
		if opts.Number != nil {
			query.Set("number", *opts.Number)
		}
	}
	var out *ExtensionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesExtensionsAllPages fetches all pages from GetTelephonyProvidersEdgesExtensions and concatenates Entities into a single *ExtensionEntityListing.
func GetTelephonyProvidersEdgesExtensionsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesExtensionsOptions,
) (*ExtensionEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgesExtensionsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdgesExtensions(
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

		nextPage, err := GetTelephonyProvidersEdgesExtensions(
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

// GetTelephonyProvidersEdgesLine calls the GET /api/v2/telephony/providers/edges/lines/{lineId} endpoint.
// Get a Line by ID
func GetTelephonyProvidersEdgesLine(
	ctx context.Context,
	c *client.Client,
	lineId string,
) (*Line, error) {
	path := "/api/v2/telephony/providers/edges/lines/{lineId}"
	path = strings.ReplaceAll(path, "{"+"lineId"+"}", url.PathEscape(fmt.Sprint(lineId)))

	query := url.Values{}
	var out *Line
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesLinebasesetting calls the GET /api/v2/telephony/providers/edges/linebasesettings/{lineBaseId} endpoint.
// Get a line base settings object by ID
func GetTelephonyProvidersEdgesLinebasesetting(
	ctx context.Context,
	c *client.Client,
	lineBaseId string,
) (*LineBase, error) {
	path := "/api/v2/telephony/providers/edges/linebasesettings/{lineBaseId}"
	path = strings.ReplaceAll(path, "{"+"lineBaseId"+"}", url.PathEscape(fmt.Sprint(lineBaseId)))

	query := url.Values{}
	var out *LineBase
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyProvidersEdgesLinebasesettingsOptions struct {
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
	Expand     []string
}

// GetTelephonyProvidersEdgesLinebasesettings calls the GET /api/v2/telephony/providers/edges/linebasesettings endpoint.
// Get a listing of line base settings objects
func GetTelephonyProvidersEdgesLinebasesettings(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesLinebasesettingsOptions,
) (*LineBaseEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/linebasesettings"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *LineBaseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesLinebasesettingsAllPages fetches all pages from GetTelephonyProvidersEdgesLinebasesettings and concatenates Entities into a single *LineBaseEntityListing.
func GetTelephonyProvidersEdgesLinebasesettingsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesLinebasesettingsOptions,
) (*LineBaseEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgesLinebasesettingsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdgesLinebasesettings(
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

		nextPage, err := GetTelephonyProvidersEdgesLinebasesettings(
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

type GetTelephonyProvidersEdgesLinesOptions struct {
	PageSize   *int
	PageNumber *int
	Name       *string
	SortBy     *string
	Expand     []string
}

// GetTelephonyProvidersEdgesLines calls the GET /api/v2/telephony/providers/edges/lines endpoint.
// Get a list of Lines
func GetTelephonyProvidersEdgesLines(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesLinesOptions,
) (*LineEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/lines"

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
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *LineEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesLinesAllPages fetches all pages from GetTelephonyProvidersEdgesLines and concatenates Entities into a single *LineEntityListing.
func GetTelephonyProvidersEdgesLinesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesLinesOptions,
) (*LineEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgesLinesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdgesLines(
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

		nextPage, err := GetTelephonyProvidersEdgesLines(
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

// GetTelephonyProvidersEdgesLinesTemplate calls the GET /api/v2/telephony/providers/edges/lines/template endpoint.
// Get a Line instance template based on a Line Base Settings object. This object can then be modified and saved as a new Line instance
func GetTelephonyProvidersEdgesLinesTemplate(
	ctx context.Context,
	c *client.Client,
	lineBaseSettingsId string,
) (*Line, error) {
	path := "/api/v2/telephony/providers/edges/lines/template"

	query := url.Values{}
	if lineBaseSettingsId != "" {
		query.Set("lineBaseSettingsId", lineBaseSettingsId)
	}
	var out *Line
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyProvidersEdgesLogicalinterfacesOptions struct {
	Expand []string
}

// GetTelephonyProvidersEdgesLogicalinterfaces calls the GET /api/v2/telephony/providers/edges/logicalinterfaces endpoint.
// Get edge logical interfaces.
//
// Retrieve the configured logical interfaces for a list edges. Only 100 edges can be requested at a time.
func GetTelephonyProvidersEdgesLogicalinterfaces(
	ctx context.Context,
	c *client.Client,
	edgeIds string,
	opts *GetTelephonyProvidersEdgesLogicalinterfacesOptions,
) (*LogicalInterfaceEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/logicalinterfaces"

	query := url.Values{}
	if edgeIds != "" {
		query.Set("edgeIds", edgeIds)
	}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *LogicalInterfaceEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesMetrics calls the GET /api/v2/telephony/providers/edges/metrics endpoint.
// Get the metrics for a list of edges.
func GetTelephonyProvidersEdgesMetrics(
	ctx context.Context,
	c *client.Client,
	edgeIds string,
) ([]*EdgeMetrics, error) {
	path := "/api/v2/telephony/providers/edges/metrics"

	query := url.Values{}
	if edgeIds != "" {
		query.Set("edgeIds", edgeIds)
	}
	var out []*EdgeMetrics
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyProvidersEdgesOutboundroutesOptions struct {
	PageSize              *int
	PageNumber            *int
	Name                  *string
	SiteId                *string
	ExternalTrunkBasesIds *string
	SortBy                *string
}

// GetTelephonyProvidersEdgesOutboundroutes calls the GET /api/v2/telephony/providers/edges/outboundroutes endpoint.
// Get outbound routes
func GetTelephonyProvidersEdgesOutboundroutes(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesOutboundroutesOptions,
) (*OutboundRouteEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/outboundroutes"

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
		if opts.SiteId != nil {
			query.Set("site.id", *opts.SiteId)
		}
		if opts.ExternalTrunkBasesIds != nil {
			query.Set("externalTrunkBases.ids", *opts.ExternalTrunkBasesIds)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
	}
	var out *OutboundRouteEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesOutboundroutesAllPages fetches all pages from GetTelephonyProvidersEdgesOutboundroutes and concatenates Entities into a single *OutboundRouteEntityListing.
func GetTelephonyProvidersEdgesOutboundroutesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesOutboundroutesOptions,
) (*OutboundRouteEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgesOutboundroutesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdgesOutboundroutes(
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

		nextPage, err := GetTelephonyProvidersEdgesOutboundroutes(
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

// GetTelephonyProvidersEdgesPhone calls the GET /api/v2/telephony/providers/edges/phones/{phoneId} endpoint.
// Get a Phone by ID
func GetTelephonyProvidersEdgesPhone(
	ctx context.Context,
	c *client.Client,
	phoneId string,
) (*Phone, error) {
	path := "/api/v2/telephony/providers/edges/phones/{phoneId}"
	path = strings.ReplaceAll(path, "{"+"phoneId"+"}", url.PathEscape(fmt.Sprint(phoneId)))

	query := url.Values{}
	var out *Phone
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesPhonebasesetting calls the GET /api/v2/telephony/providers/edges/phonebasesettings/{phoneBaseId} endpoint.
// Get a Phone Base Settings object by ID
func GetTelephonyProvidersEdgesPhonebasesetting(
	ctx context.Context,
	c *client.Client,
	phoneBaseId string,
) (*PhoneBase, error) {
	path := "/api/v2/telephony/providers/edges/phonebasesettings/{phoneBaseId}"
	path = strings.ReplaceAll(path, "{"+"phoneBaseId"+"}", url.PathEscape(fmt.Sprint(phoneBaseId)))

	query := url.Values{}
	var out *PhoneBase
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyProvidersEdgesPhonebasesettingsOptions struct {
	PageSize   *int
	PageNumber *int
	SortBy     *string
	SortOrder  *string
	Expand     []string
	Name       *string
}

// GetTelephonyProvidersEdgesPhonebasesettings calls the GET /api/v2/telephony/providers/edges/phonebasesettings endpoint.
// Get a list of Phone Base Settings objects
func GetTelephonyProvidersEdgesPhonebasesettings(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesPhonebasesettingsOptions,
) (*PhoneBaseEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/phonebasesettings"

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
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
	}
	var out *PhoneBaseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesPhonebasesettingsAllPages fetches all pages from GetTelephonyProvidersEdgesPhonebasesettings and concatenates Entities into a single *PhoneBaseEntityListing.
func GetTelephonyProvidersEdgesPhonebasesettingsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesPhonebasesettingsOptions,
) (*PhoneBaseEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgesPhonebasesettingsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdgesPhonebasesettings(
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

		nextPage, err := GetTelephonyProvidersEdgesPhonebasesettings(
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

type GetTelephonyProvidersEdgesPhonebasesettingsAvailablemetabasesOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetTelephonyProvidersEdgesPhonebasesettingsAvailablemetabases calls the GET /api/v2/telephony/providers/edges/phonebasesettings/availablemetabases endpoint.
// Get a list of available makes and models to create a new Phone Base Settings
func GetTelephonyProvidersEdgesPhonebasesettingsAvailablemetabases(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesPhonebasesettingsAvailablemetabasesOptions,
) (*PhoneMetaBaseEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/phonebasesettings/availablemetabases"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *PhoneMetaBaseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesPhonebasesettingsAvailablemetabasesAllPages fetches all pages from GetTelephonyProvidersEdgesPhonebasesettingsAvailablemetabases and concatenates Entities into a single *PhoneMetaBaseEntityListing.
func GetTelephonyProvidersEdgesPhonebasesettingsAvailablemetabasesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesPhonebasesettingsAvailablemetabasesOptions,
) (*PhoneMetaBaseEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgesPhonebasesettingsAvailablemetabasesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdgesPhonebasesettingsAvailablemetabases(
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

		nextPage, err := GetTelephonyProvidersEdgesPhonebasesettingsAvailablemetabases(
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

// GetTelephonyProvidersEdgesPhonebasesettingsTemplate calls the GET /api/v2/telephony/providers/edges/phonebasesettings/template endpoint.
// Get a Phone Base Settings instance template from a given make and model. This object can then be modified and saved as a new Phone Base Settings instance
func GetTelephonyProvidersEdgesPhonebasesettingsTemplate(
	ctx context.Context,
	c *client.Client,
	phoneMetabaseId string,
) (*PhoneBase, error) {
	path := "/api/v2/telephony/providers/edges/phonebasesettings/template"

	query := url.Values{}
	if phoneMetabaseId != "" {
		query.Set("phoneMetabaseId", phoneMetabaseId)
	}
	var out *PhoneBase
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyProvidersEdgesPhonesOptions struct {
	PageNumber                       *int
	PageSize                         *int
	SortBy                           *string
	SortOrder                        *string
	SiteId                           *string
	WebRtcUserId                     *string
	PhoneBaseSettingsId              *string
	LinesLoggedInUserId              *string
	LinesDefaultForUserId            *string
	PhoneHardwareId                  *string
	LinesId                          *string
	LinesName                        *string
	Name                             *string
	StatusOperationalStatus          *string
	SecondaryStatusOperationalStatus *string
	Expand                           []string
	Fields                           []string
}

// GetTelephonyProvidersEdgesPhones calls the GET /api/v2/telephony/providers/edges/phones endpoint.
// Get a list of Phone Instances. A maximum of 10,000 results is returned when filtering the results or sorting by a field other than the ID. Sorting by only the ID has no result limit. Each filter supports a wildcard, *, as a value to search for partial values.
func GetTelephonyProvidersEdgesPhones(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesPhonesOptions,
) (*PhoneEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/phones"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.SiteId != nil {
			query.Set("site.id", *opts.SiteId)
		}
		if opts.WebRtcUserId != nil {
			query.Set("webRtcUser.id", *opts.WebRtcUserId)
		}
		if opts.PhoneBaseSettingsId != nil {
			query.Set("phoneBaseSettings.id", *opts.PhoneBaseSettingsId)
		}
		if opts.LinesLoggedInUserId != nil {
			query.Set("lines.loggedInUser.id", *opts.LinesLoggedInUserId)
		}
		if opts.LinesDefaultForUserId != nil {
			query.Set("lines.defaultForUser.id", *opts.LinesDefaultForUserId)
		}
		if opts.PhoneHardwareId != nil {
			query.Set("phone_hardwareId", *opts.PhoneHardwareId)
		}
		if opts.LinesId != nil {
			query.Set("lines.id", *opts.LinesId)
		}
		if opts.LinesName != nil {
			query.Set("lines.name", *opts.LinesName)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.StatusOperationalStatus != nil {
			query.Set("status.operationalStatus", *opts.StatusOperationalStatus)
		}
		if opts.SecondaryStatusOperationalStatus != nil {
			query.Set("secondaryStatus.operationalStatus", *opts.SecondaryStatusOperationalStatus)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		for _, v := range opts.Fields {
			if v != "" {
				query.Add("fields", v)
			}
		}
	}
	var out *PhoneEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesPhonesAllPages fetches all pages from GetTelephonyProvidersEdgesPhones and concatenates Entities into a single *PhoneEntityListing.
func GetTelephonyProvidersEdgesPhonesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesPhonesOptions,
) (*PhoneEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgesPhonesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdgesPhones(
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

		nextPage, err := GetTelephonyProvidersEdgesPhones(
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

// GetTelephonyProvidersEdgesPhonesTemplate calls the GET /api/v2/telephony/providers/edges/phones/template endpoint.
// Get a Phone instance template based on a Phone Base Settings object. This object can then be modified and saved as a new Phone instance
func GetTelephonyProvidersEdgesPhonesTemplate(
	ctx context.Context,
	c *client.Client,
	phoneBaseSettingsId string,
) (*Phone, error) {
	path := "/api/v2/telephony/providers/edges/phones/template"

	query := url.Values{}
	if phoneBaseSettingsId != "" {
		query.Set("phoneBaseSettingsId", phoneBaseSettingsId)
	}
	var out *Phone
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesPhysicalinterfaces calls the GET /api/v2/telephony/providers/edges/physicalinterfaces endpoint.
// Get physical interfaces for edges.
//
// Retrieves a list of all configured physical interfaces for a list of edges. Only 100 edges can be requested at a time.
func GetTelephonyProvidersEdgesPhysicalinterfaces(
	ctx context.Context,
	c *client.Client,
	edgeIds string,
) (*PhysicalInterfaceEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/physicalinterfaces"

	query := url.Values{}
	if edgeIds != "" {
		query.Set("edgeIds", edgeIds)
	}
	var out *PhysicalInterfaceEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesSite calls the GET /api/v2/telephony/providers/edges/sites/{siteId} endpoint.
// Get a Site by ID.
func GetTelephonyProvidersEdgesSite(
	ctx context.Context,
	c *client.Client,
	siteId string,
) (*Site, error) {
	path := "/api/v2/telephony/providers/edges/sites/{siteId}"
	path = strings.ReplaceAll(path, "{"+"siteId"+"}", url.PathEscape(fmt.Sprint(siteId)))

	query := url.Values{}
	var out *Site
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesSiteNumberplan calls the GET /api/v2/telephony/providers/edges/sites/{siteId}/numberplans/{numberPlanId} endpoint.
// Get a Number Plan by ID.
func GetTelephonyProvidersEdgesSiteNumberplan(
	ctx context.Context,
	c *client.Client,
	siteId string,
	numberPlanId string,
) (*NumberPlan, error) {
	path := "/api/v2/telephony/providers/edges/sites/{siteId}/numberplans/{numberPlanId}"
	path = strings.ReplaceAll(path, "{"+"siteId"+"}", url.PathEscape(fmt.Sprint(siteId)))
	path = strings.ReplaceAll(path, "{"+"numberPlanId"+"}", url.PathEscape(fmt.Sprint(numberPlanId)))

	query := url.Values{}
	var out *NumberPlan
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesSiteNumberplans calls the GET /api/v2/telephony/providers/edges/sites/{siteId}/numberplans endpoint.
// Get the list of Number Plans for this Site. Only fetches the first 200 records.
func GetTelephonyProvidersEdgesSiteNumberplans(
	ctx context.Context,
	c *client.Client,
	siteId string,
) ([]*NumberPlan, error) {
	path := "/api/v2/telephony/providers/edges/sites/{siteId}/numberplans"
	path = strings.ReplaceAll(path, "{"+"siteId"+"}", url.PathEscape(fmt.Sprint(siteId)))

	query := url.Values{}
	var out []*NumberPlan
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyProvidersEdgesSiteNumberplansClassificationsOptions struct {
	Classification *string
}

// GetTelephonyProvidersEdgesSiteNumberplansClassifications calls the GET /api/v2/telephony/providers/edges/sites/{siteId}/numberplans/classifications endpoint.
// Get a list of Classifications for this Site
func GetTelephonyProvidersEdgesSiteNumberplansClassifications(
	ctx context.Context,
	c *client.Client,
	siteId string,
	opts *GetTelephonyProvidersEdgesSiteNumberplansClassificationsOptions,
) ([]string, error) {
	path := "/api/v2/telephony/providers/edges/sites/{siteId}/numberplans/classifications"
	path = strings.ReplaceAll(path, "{"+"siteId"+"}", url.PathEscape(fmt.Sprint(siteId)))

	query := url.Values{}
	if opts != nil {
		if opts.Classification != nil {
			query.Set("classification", *opts.Classification)
		}
	}
	var out []string
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesSiteOutboundroute calls the GET /api/v2/telephony/providers/edges/sites/{siteId}/outboundroutes/{outboundRouteId} endpoint.
// Get an outbound route
func GetTelephonyProvidersEdgesSiteOutboundroute(
	ctx context.Context,
	c *client.Client,
	siteId string,
	outboundRouteId string,
) (*OutboundRouteBase, error) {
	path := "/api/v2/telephony/providers/edges/sites/{siteId}/outboundroutes/{outboundRouteId}"
	path = strings.ReplaceAll(path, "{"+"siteId"+"}", url.PathEscape(fmt.Sprint(siteId)))
	path = strings.ReplaceAll(path, "{"+"outboundRouteId"+"}", url.PathEscape(fmt.Sprint(outboundRouteId)))

	query := url.Values{}
	var out *OutboundRouteBase
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyProvidersEdgesSiteOutboundroutesOptions struct {
	PageSize              *int
	PageNumber            *int
	Name                  *string
	ExternalTrunkBasesIds *string
	SortBy                *string
}

// GetTelephonyProvidersEdgesSiteOutboundroutes calls the GET /api/v2/telephony/providers/edges/sites/{siteId}/outboundroutes endpoint.
// Get outbound routes
func GetTelephonyProvidersEdgesSiteOutboundroutes(
	ctx context.Context,
	c *client.Client,
	siteId string,
	opts *GetTelephonyProvidersEdgesSiteOutboundroutesOptions,
) (*OutboundRouteBaseEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/sites/{siteId}/outboundroutes"
	path = strings.ReplaceAll(path, "{"+"siteId"+"}", url.PathEscape(fmt.Sprint(siteId)))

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
		if opts.ExternalTrunkBasesIds != nil {
			query.Set("externalTrunkBases.ids", *opts.ExternalTrunkBasesIds)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
	}
	var out *OutboundRouteBaseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesSiteOutboundroutesAllPages fetches all pages from GetTelephonyProvidersEdgesSiteOutboundroutes and concatenates Entities into a single *OutboundRouteBaseEntityListing.
func GetTelephonyProvidersEdgesSiteOutboundroutesAllPages(
	ctx context.Context,
	c *client.Client,
	siteId string,
	opts *GetTelephonyProvidersEdgesSiteOutboundroutesOptions,
) (*OutboundRouteBaseEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgesSiteOutboundroutesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdgesSiteOutboundroutes(
		ctx,
		c,
		siteId,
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

		nextPage, err := GetTelephonyProvidersEdgesSiteOutboundroutes(
			ctx,
			c,
			siteId,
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

// GetTelephonyProvidersEdgesSiteSiteconnections calls the GET /api/v2/telephony/providers/edges/sites/{siteId}/siteconnections endpoint.
// Get site connections for a site.
func GetTelephonyProvidersEdgesSiteSiteconnections(
	ctx context.Context,
	c *client.Client,
	siteId string,
) (*SiteConnections, error) {
	path := "/api/v2/telephony/providers/edges/sites/{siteId}/siteconnections"
	path = strings.ReplaceAll(path, "{"+"siteId"+"}", url.PathEscape(fmt.Sprint(siteId)))

	query := url.Values{}
	var out *SiteConnections
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyProvidersEdgesSitesOptions struct {
	PageSize   *int
	PageNumber *int
	SortBy     *string
	SortOrder  *string
	Name       *string
	LocationId *string
	Managed    *bool
	Expand     []string
}

// GetTelephonyProvidersEdgesSites calls the GET /api/v2/telephony/providers/edges/sites endpoint.
// Get the list of Sites.
func GetTelephonyProvidersEdgesSites(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesSitesOptions,
) (*SiteEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/sites"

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
		if opts.LocationId != nil {
			query.Set("location.id", *opts.LocationId)
		}
		if opts.Managed != nil {
			query.Set("managed", fmt.Sprint(*opts.Managed))
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *SiteEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesSitesAllPages fetches all pages from GetTelephonyProvidersEdgesSites and concatenates Entities into a single *SiteEntityListing.
func GetTelephonyProvidersEdgesSitesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesSitesOptions,
) (*SiteEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgesSitesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdgesSites(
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

		nextPage, err := GetTelephonyProvidersEdgesSites(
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

type GetTelephonyProvidersEdgesSitesSearchOptions struct {
	Expand []string
}

// GetTelephonyProvidersEdgesSitesSearch calls the GET /api/v2/telephony/providers/edges/sites/search endpoint.
// Search sites using the q64 value returned from a previous search
func GetTelephonyProvidersEdgesSitesSearch(
	ctx context.Context,
	c *client.Client,
	q64 string,
	opts *GetTelephonyProvidersEdgesSitesSearchOptions,
) (*SitesSearchResponse, error) {
	path := "/api/v2/telephony/providers/edges/sites/search"

	query := url.Values{}
	if q64 != "" {
		query.Set("q64", q64)
	}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *SitesSearchResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyProvidersEdgesTimezonesOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetTelephonyProvidersEdgesTimezones calls the GET /api/v2/telephony/providers/edges/timezones endpoint.
// Get a list of Edge-compatible time zones
func GetTelephonyProvidersEdgesTimezones(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesTimezonesOptions,
) (*TimeZoneEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/timezones"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *TimeZoneEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesTimezonesAllPages fetches all pages from GetTelephonyProvidersEdgesTimezones and concatenates Entities into a single *TimeZoneEntityListing.
func GetTelephonyProvidersEdgesTimezonesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesTimezonesOptions,
) (*TimeZoneEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgesTimezonesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdgesTimezones(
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

		nextPage, err := GetTelephonyProvidersEdgesTimezones(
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

// GetTelephonyProvidersEdgesTrunk calls the GET /api/v2/telephony/providers/edges/trunks/{trunkId} endpoint.
// Get a Trunk by ID
func GetTelephonyProvidersEdgesTrunk(
	ctx context.Context,
	c *client.Client,
	trunkId string,
) (*Trunk, error) {
	path := "/api/v2/telephony/providers/edges/trunks/{trunkId}"
	path = strings.ReplaceAll(path, "{"+"trunkId"+"}", url.PathEscape(fmt.Sprint(trunkId)))

	query := url.Values{}
	var out *Trunk
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesTrunkMetrics calls the GET /api/v2/telephony/providers/edges/trunks/{trunkId}/metrics endpoint.
// Get the trunk metrics.
func GetTelephonyProvidersEdgesTrunkMetrics(
	ctx context.Context,
	c *client.Client,
	trunkId string,
) (*TrunkMetrics, error) {
	path := "/api/v2/telephony/providers/edges/trunks/{trunkId}/metrics"
	path = strings.ReplaceAll(path, "{"+"trunkId"+"}", url.PathEscape(fmt.Sprint(trunkId)))

	query := url.Values{}
	var out *TrunkMetrics
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyProvidersEdgesTrunkbasesettingOptions struct {
	IgnoreHidden *bool
}

// GetTelephonyProvidersEdgesTrunkbasesetting calls the GET /api/v2/telephony/providers/edges/trunkbasesettings/{trunkBaseSettingsId} endpoint.
// Get a Trunk Base Settings object by ID
//
// Managed properties will not be returned unless the user is assigned the internal:trunk:edit permission.
func GetTelephonyProvidersEdgesTrunkbasesetting(
	ctx context.Context,
	c *client.Client,
	trunkBaseSettingsId string,
	opts *GetTelephonyProvidersEdgesTrunkbasesettingOptions,
) (*TrunkBase, error) {
	path := "/api/v2/telephony/providers/edges/trunkbasesettings/{trunkBaseSettingsId}"
	path = strings.ReplaceAll(path, "{"+"trunkBaseSettingsId"+"}", url.PathEscape(fmt.Sprint(trunkBaseSettingsId)))

	query := url.Values{}
	if opts != nil {
		if opts.IgnoreHidden != nil {
			query.Set("ignoreHidden", fmt.Sprint(*opts.IgnoreHidden))
		}
	}
	var out *TrunkBase
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyProvidersEdgesTrunkbasesettingsOptions struct {
	PageNumber       *int
	PageSize         *int
	SortBy           *string
	SortOrder        *string
	RecordingEnabled *bool
	IgnoreHidden     *bool
	Managed          *bool
	Expand           []string
	Name             *string
}

// GetTelephonyProvidersEdgesTrunkbasesettings calls the GET /api/v2/telephony/providers/edges/trunkbasesettings endpoint.
// Get Trunk Base Settings listing
//
// Managed properties will not be returned unless the user is assigned the internal:trunk:edit permission.
func GetTelephonyProvidersEdgesTrunkbasesettings(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesTrunkbasesettingsOptions,
) (*TrunkBaseEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/trunkbasesettings"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.RecordingEnabled != nil {
			query.Set("recordingEnabled", fmt.Sprint(*opts.RecordingEnabled))
		}
		if opts.IgnoreHidden != nil {
			query.Set("ignoreHidden", fmt.Sprint(*opts.IgnoreHidden))
		}
		if opts.Managed != nil {
			query.Set("managed", fmt.Sprint(*opts.Managed))
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
	}
	var out *TrunkBaseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesTrunkbasesettingsAllPages fetches all pages from GetTelephonyProvidersEdgesTrunkbasesettings and concatenates Entities into a single *TrunkBaseEntityListing.
func GetTelephonyProvidersEdgesTrunkbasesettingsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesTrunkbasesettingsOptions,
) (*TrunkBaseEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgesTrunkbasesettingsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdgesTrunkbasesettings(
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

		nextPage, err := GetTelephonyProvidersEdgesTrunkbasesettings(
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

type GetTelephonyProvidersEdgesTrunkbasesettingsAvailablemetabasesOptions struct {
	Type       *string
	PageSize   *int
	PageNumber *int
}

// GetTelephonyProvidersEdgesTrunkbasesettingsAvailablemetabases calls the GET /api/v2/telephony/providers/edges/trunkbasesettings/availablemetabases endpoint.
// Get a list of available makes and models to create a new Trunk Base Settings
func GetTelephonyProvidersEdgesTrunkbasesettingsAvailablemetabases(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesTrunkbasesettingsAvailablemetabasesOptions,
) (*TrunkMetabaseEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/trunkbasesettings/availablemetabases"

	query := url.Values{}
	if opts != nil {
		if opts.Type != nil {
			query.Set("type", *opts.Type)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *TrunkMetabaseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesTrunkbasesettingsAvailablemetabasesAllPages fetches all pages from GetTelephonyProvidersEdgesTrunkbasesettingsAvailablemetabases and concatenates Entities into a single *TrunkMetabaseEntityListing.
func GetTelephonyProvidersEdgesTrunkbasesettingsAvailablemetabasesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesTrunkbasesettingsAvailablemetabasesOptions,
) (*TrunkMetabaseEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgesTrunkbasesettingsAvailablemetabasesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdgesTrunkbasesettingsAvailablemetabases(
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

		nextPage, err := GetTelephonyProvidersEdgesTrunkbasesettingsAvailablemetabases(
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

type GetTelephonyProvidersEdgesTrunkbasesettingsSiteSiteIdOptions struct {
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
}

// GetTelephonyProvidersEdgesTrunkbasesettingsSiteSiteId calls the GET /api/v2/telephony/providers/edges/trunkbasesettings/site/{siteId} endpoint.
// Get Trunk Base Settings listing for site
//
// Managed properties will not be returned unless the user is assigned the internal:trunk:edit permission.
func GetTelephonyProvidersEdgesTrunkbasesettingsSiteSiteId(
	ctx context.Context,
	c *client.Client,
	siteId string,
	opts *GetTelephonyProvidersEdgesTrunkbasesettingsSiteSiteIdOptions,
) (*TrunkBaseEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/trunkbasesettings/site/{siteId}"
	path = strings.ReplaceAll(path, "{"+"siteId"+"}", url.PathEscape(fmt.Sprint(siteId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *TrunkBaseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesTrunkbasesettingsSiteSiteIdAllPages fetches all pages from GetTelephonyProvidersEdgesTrunkbasesettingsSiteSiteId and concatenates Entities into a single *TrunkBaseEntityListing.
func GetTelephonyProvidersEdgesTrunkbasesettingsSiteSiteIdAllPages(
	ctx context.Context,
	c *client.Client,
	siteId string,
	opts *GetTelephonyProvidersEdgesTrunkbasesettingsSiteSiteIdOptions,
) (*TrunkBaseEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgesTrunkbasesettingsSiteSiteIdOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdgesTrunkbasesettingsSiteSiteId(
		ctx,
		c,
		siteId,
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

		nextPage, err := GetTelephonyProvidersEdgesTrunkbasesettingsSiteSiteId(
			ctx,
			c,
			siteId,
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

// GetTelephonyProvidersEdgesTrunkbasesettingsTemplate calls the GET /api/v2/telephony/providers/edges/trunkbasesettings/template endpoint.
// Get a Trunk Base Settings instance template from a given make and model. This object can then be modified and saved as a new Trunk Base Settings instance
func GetTelephonyProvidersEdgesTrunkbasesettingsTemplate(
	ctx context.Context,
	c *client.Client,
	trunkMetabaseId string,
) (*TrunkBase, error) {
	path := "/api/v2/telephony/providers/edges/trunkbasesettings/template"

	query := url.Values{}
	if trunkMetabaseId != "" {
		query.Set("trunkMetabaseId", trunkMetabaseId)
	}
	var out *TrunkBase
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyProvidersEdgesTrunksOptions struct {
	PageNumber  *int
	PageSize    *int
	SortBy      *string
	SortOrder   *string
	EdgeId      *string
	TrunkBaseId *string
	TrunkType   *string
}

// GetTelephonyProvidersEdgesTrunks calls the GET /api/v2/telephony/providers/edges/trunks endpoint.
// Get the list of available trunks.
//
// Trunks are created by assigning trunk base settings to an Edge or Edge Group.
func GetTelephonyProvidersEdgesTrunks(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesTrunksOptions,
) (*TrunkEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/trunks"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.EdgeId != nil {
			query.Set("edge.id", *opts.EdgeId)
		}
		if opts.TrunkBaseId != nil {
			query.Set("trunkBase.id", *opts.TrunkBaseId)
		}
		if opts.TrunkType != nil {
			query.Set("trunkType", *opts.TrunkType)
		}
	}
	var out *TrunkEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesTrunksAllPages fetches all pages from GetTelephonyProvidersEdgesTrunks and concatenates Entities into a single *TrunkEntityListing.
func GetTelephonyProvidersEdgesTrunksAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesTrunksOptions,
) (*TrunkEntityListing, error) {
	var reqOpts GetTelephonyProvidersEdgesTrunksOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetTelephonyProvidersEdgesTrunks(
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

		nextPage, err := GetTelephonyProvidersEdgesTrunks(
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

// GetTelephonyProvidersEdgesTrunksMetrics calls the GET /api/v2/telephony/providers/edges/trunks/metrics endpoint.
// Get the metrics for a list of trunks.
func GetTelephonyProvidersEdgesTrunksMetrics(
	ctx context.Context,
	c *client.Client,
	trunkIds string,
) ([]*TrunkMetrics, error) {
	path := "/api/v2/telephony/providers/edges/trunks/metrics"

	query := url.Values{}
	if trunkIds != "" {
		query.Set("trunkIds", trunkIds)
	}
	var out []*TrunkMetrics
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetTelephonyProvidersEdgesTrunkswithrecordingOptions struct {
	TrunkType *string
}

// GetTelephonyProvidersEdgesTrunkswithrecording calls the GET /api/v2/telephony/providers/edges/trunkswithrecording endpoint.
// Get Counts of trunks that have recording disabled or enabled
func GetTelephonyProvidersEdgesTrunkswithrecording(
	ctx context.Context,
	c *client.Client,
	opts *GetTelephonyProvidersEdgesTrunkswithrecordingOptions,
) (*TrunkRecordingEnabledCount, error) {
	path := "/api/v2/telephony/providers/edges/trunkswithrecording"

	query := url.Values{}
	if opts != nil {
		if opts.TrunkType != nil {
			query.Set("trunkType", *opts.TrunkType)
		}
	}
	var out *TrunkRecordingEnabledCount
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyTrunkbasesettingMetrics calls the GET /api/v2/telephony/trunkbasesettings/{trunkBaseId}/metrics endpoint.
// Get the trunkbase metrics.
func GetTelephonyTrunkbasesettingMetrics(
	ctx context.Context,
	c *client.Client,
	trunkBaseId string,
) (*TrunkBaseMetrics, error) {
	path := "/api/v2/telephony/trunkbasesettings/{trunkBaseId}/metrics"
	path = strings.ReplaceAll(path, "{"+"trunkBaseId"+"}", url.PathEscape(fmt.Sprint(trunkBaseId)))

	query := url.Values{}
	var out *TrunkBaseMetrics
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyTrunkbasesettingsMetrics calls the GET /api/v2/telephony/trunkbasesettings/metrics endpoint.
// Get the trunkbase metrics for the specified ids.
func GetTelephonyTrunkbasesettingsMetrics(
	ctx context.Context,
	c *client.Client,
	ids string,
) (*TrunkBaseMetricsEntityListing, error) {
	path := "/api/v2/telephony/trunkbasesettings/metrics"

	query := url.Values{}
	if ids != "" {
		query.Set("ids", ids)
	}
	var out *TrunkBaseMetricsEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchTelephonyProvidersEdgesSiteSiteconnections calls the PATCH /api/v2/telephony/providers/edges/sites/{siteId}/siteconnections endpoint.
// Disable site connections for a site.
func PatchTelephonyProvidersEdgesSiteSiteconnections(
	ctx context.Context,
	c *client.Client,
	siteId string,
	body *DisableSiteConnectionsRequest,
) (*SiteConnections, error) {
	path := "/api/v2/telephony/providers/edges/sites/{siteId}/siteconnections"
	path = strings.ReplaceAll(path, "{"+"siteId"+"}", url.PathEscape(fmt.Sprint(siteId)))

	query := url.Values{}
	var out *SiteConnections
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgeDiagnosticNslookup calls the POST /api/v2/telephony/providers/edges/{edgeId}/diagnostic/nslookup endpoint.
// Nslookup request command to collect networking-related information from an Edge for a target IP or host.
func PostTelephonyProvidersEdgeDiagnosticNslookup(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	body *EdgeNetworkDiagnosticRequest,
) (*EdgeNetworkDiagnostic, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/diagnostic/nslookup"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	var out *EdgeNetworkDiagnostic
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgeDiagnosticPing calls the POST /api/v2/telephony/providers/edges/{edgeId}/diagnostic/ping endpoint.
// Ping Request command to collect networking-related information from an Edge for a target IP or host.
func PostTelephonyProvidersEdgeDiagnosticPing(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	body *EdgeNetworkDiagnosticRequest,
) (*EdgeNetworkDiagnostic, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/diagnostic/ping"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	var out *EdgeNetworkDiagnostic
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgeDiagnosticRoute calls the POST /api/v2/telephony/providers/edges/{edgeId}/diagnostic/route endpoint.
// Route request command to collect networking-related information from an Edge for a target IP or host.
func PostTelephonyProvidersEdgeDiagnosticRoute(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	body *EdgeNetworkDiagnosticRequest,
) (*EdgeNetworkDiagnostic, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/diagnostic/route"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	var out *EdgeNetworkDiagnostic
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgeDiagnosticTracepath calls the POST /api/v2/telephony/providers/edges/{edgeId}/diagnostic/tracepath endpoint.
// Tracepath request command to collect networking-related information from an Edge for a target IP or host.
func PostTelephonyProvidersEdgeDiagnosticTracepath(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	body *EdgeNetworkDiagnosticRequest,
) (*EdgeNetworkDiagnostic, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/diagnostic/tracepath"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	var out *EdgeNetworkDiagnostic
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgeLogicalinterfaces calls the POST /api/v2/telephony/providers/edges/{edgeId}/logicalinterfaces endpoint.
// Create an edge logical interface.
//
// Create
func PostTelephonyProvidersEdgeLogicalinterfaces(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	body *DomainLogicalInterface,
) (*DomainLogicalInterface, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/logicalinterfaces"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	var out *DomainLogicalInterface
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgeLogsJobUpload calls the POST /api/v2/telephony/providers/edges/{edgeId}/logs/jobs/{jobId}/upload endpoint.
// Request that the specified fileIds be uploaded from the Edge.
func PostTelephonyProvidersEdgeLogsJobUpload(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	jobId string,
	body *EdgeLogsJobUploadRequest,
) error {
	path := "/api/v2/telephony/providers/edges/{edgeId}/logs/jobs/{jobId}/upload"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostTelephonyProvidersEdgeLogsJobs calls the POST /api/v2/telephony/providers/edges/{edgeId}/logs/jobs endpoint.
// Create a job to upload a list of Edge logs.
func PostTelephonyProvidersEdgeLogsJobs(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	body *EdgeLogsJobRequest,
) (*EdgeLogsJobResponse, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/logs/jobs"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	var out *EdgeLogsJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgeOfflineconfiguration calls the POST /api/v2/telephony/providers/edges/{edgeId}/offlineconfiguration endpoint.
// Create a file that can be used to configure a hardware Edge's settings.
func PostTelephonyProvidersEdgeOfflineconfiguration(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	body *EdgeOfflineConfiguration,
) (*EdgeOfflineConfigurationResponse, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/offlineconfiguration"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	var out *EdgeOfflineConfigurationResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgeReboot calls the POST /api/v2/telephony/providers/edges/{edgeId}/reboot endpoint.
// Reboot an Edge
func PostTelephonyProvidersEdgeReboot(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	body *EdgeRebootParameters,
) (string, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/reboot"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgeSoftwareupdate calls the POST /api/v2/telephony/providers/edges/{edgeId}/softwareupdate endpoint.
// Starts a software update for this edge.
func PostTelephonyProvidersEdgeSoftwareupdate(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	body *DomainEdgeSoftwareUpdateDto,
) (*DomainEdgeSoftwareUpdateDto, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/softwareupdate"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	var out *DomainEdgeSoftwareUpdateDto
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgeStatuscode calls the POST /api/v2/telephony/providers/edges/{edgeId}/statuscode endpoint.
// Take an Edge in or out of service
func PostTelephonyProvidersEdgeStatuscode(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	body *EdgeServiceStateRequest,
) (string, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/statuscode"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgeUnpair calls the POST /api/v2/telephony/providers/edges/{edgeId}/unpair endpoint.
// Unpair an Edge
func PostTelephonyProvidersEdgeUnpair(
	ctx context.Context,
	c *client.Client,
	edgeId string,
) (string, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/unpair"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdges calls the POST /api/v2/telephony/providers/edges endpoint.
// Create an edge.
func PostTelephonyProvidersEdges(
	ctx context.Context,
	c *client.Client,
	body *Edge,
) (*Edge, error) {
	path := "/api/v2/telephony/providers/edges"

	query := url.Values{}
	var out *Edge
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgesAddressvalidation calls the POST /api/v2/telephony/providers/edges/addressvalidation endpoint.
// Validates a street address
func PostTelephonyProvidersEdgesAddressvalidation(
	ctx context.Context,
	c *client.Client,
	body *ValidateAddressRequest,
) (*ValidateAddressResponse, error) {
	path := "/api/v2/telephony/providers/edges/addressvalidation"

	query := url.Values{}
	var out *ValidateAddressResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgesCertificateauthorities calls the POST /api/v2/telephony/providers/edges/certificateauthorities endpoint.
// Create a certificate authority.
func PostTelephonyProvidersEdgesCertificateauthorities(
	ctx context.Context,
	c *client.Client,
	body *DomainCertificateAuthority,
) (*DomainCertificateAuthority, error) {
	path := "/api/v2/telephony/providers/edges/certificateauthorities"

	query := url.Values{}
	var out *DomainCertificateAuthority
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgesDidpools calls the POST /api/v2/telephony/providers/edges/didpools endpoint.
// Create a new DID pool
func PostTelephonyProvidersEdgesDidpools(
	ctx context.Context,
	c *client.Client,
	body *DIDPool,
) (*DIDPool, error) {
	path := "/api/v2/telephony/providers/edges/didpools"

	query := url.Values{}
	var out *DIDPool
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgesEdgegroups calls the POST /api/v2/telephony/providers/edges/edgegroups endpoint.
// Create an edge group.
func PostTelephonyProvidersEdgesEdgegroups(
	ctx context.Context,
	c *client.Client,
	body *EdgeGroup,
) (*EdgeGroup, error) {
	path := "/api/v2/telephony/providers/edges/edgegroups"

	query := url.Values{}
	var out *EdgeGroup
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgesExtensionpools calls the POST /api/v2/telephony/providers/edges/extensionpools endpoint.
// Create a new extension pool
func PostTelephonyProvidersEdgesExtensionpools(
	ctx context.Context,
	c *client.Client,
	body *ExtensionPool,
) (*ExtensionPool, error) {
	path := "/api/v2/telephony/providers/edges/extensionpools"

	query := url.Values{}
	var out *ExtensionPool
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgesPhoneReboot calls the POST /api/v2/telephony/providers/edges/phones/{phoneId}/reboot endpoint.
// Reboot a Phone
func PostTelephonyProvidersEdgesPhoneReboot(
	ctx context.Context,
	c *client.Client,
	phoneId string,
) error {
	path := "/api/v2/telephony/providers/edges/phones/{phoneId}/reboot"
	path = strings.ReplaceAll(path, "{"+"phoneId"+"}", url.PathEscape(fmt.Sprint(phoneId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, nil, nil)
}

// PostTelephonyProvidersEdgesPhonebasesettings calls the POST /api/v2/telephony/providers/edges/phonebasesettings endpoint.
// Create a new Phone Base Settings object
func PostTelephonyProvidersEdgesPhonebasesettings(
	ctx context.Context,
	c *client.Client,
	body *PhoneBase,
) (*PhoneBase, error) {
	path := "/api/v2/telephony/providers/edges/phonebasesettings"

	query := url.Values{}
	var out *PhoneBase
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgesPhones calls the POST /api/v2/telephony/providers/edges/phones endpoint.
// Create a new Phone
func PostTelephonyProvidersEdgesPhones(
	ctx context.Context,
	c *client.Client,
	body *Phone,
) (*Phone, error) {
	path := "/api/v2/telephony/providers/edges/phones"

	query := url.Values{}
	var out *Phone
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgesPhonesReboot calls the POST /api/v2/telephony/providers/edges/phones/reboot endpoint.
// Reboot Multiple Phones
func PostTelephonyProvidersEdgesPhonesReboot(
	ctx context.Context,
	c *client.Client,
	body *PhonesReboot,
) error {
	path := "/api/v2/telephony/providers/edges/phones/reboot"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostTelephonyProvidersEdgesSiteOutboundroutes calls the POST /api/v2/telephony/providers/edges/sites/{siteId}/outboundroutes endpoint.
// Create outbound route
func PostTelephonyProvidersEdgesSiteOutboundroutes(
	ctx context.Context,
	c *client.Client,
	siteId string,
	body *OutboundRouteBase,
) (*OutboundRouteBase, error) {
	path := "/api/v2/telephony/providers/edges/sites/{siteId}/outboundroutes"
	path = strings.ReplaceAll(path, "{"+"siteId"+"}", url.PathEscape(fmt.Sprint(siteId)))

	query := url.Values{}
	var out *OutboundRouteBase
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgesSites calls the POST /api/v2/telephony/providers/edges/sites endpoint.
// Create a Site.
func PostTelephonyProvidersEdgesSites(
	ctx context.Context,
	c *client.Client,
	body *Site,
) (*Site, error) {
	path := "/api/v2/telephony/providers/edges/sites"

	query := url.Values{}
	var out *Site
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgesSitesSearch calls the POST /api/v2/telephony/providers/edges/sites/search endpoint.
// Search sites
func PostTelephonyProvidersEdgesSitesSearch(
	ctx context.Context,
	c *client.Client,
	body *SiteSearchRequest,
) (*SitesSearchResponse, error) {
	path := "/api/v2/telephony/providers/edges/sites/search"

	query := url.Values{}
	var out *SitesSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgesTrunkbasesettings calls the POST /api/v2/telephony/providers/edges/trunkbasesettings endpoint.
// Create a Trunk Base Settings object
func PostTelephonyProvidersEdgesTrunkbasesettings(
	ctx context.Context,
	c *client.Client,
	body *TrunkBase,
) (*TrunkBase, error) {
	path := "/api/v2/telephony/providers/edges/trunkbasesettings"

	query := url.Values{}
	var out *TrunkBase
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgesTrunkbasesettingsSearch calls the POST /api/v2/telephony/providers/edges/trunkbasesettings/search endpoint.
// Search Trunk Base Settings
//
// Managed properties will not be returned unless the user is assigned the internal:trunk:edit permission.
func PostTelephonyProvidersEdgesTrunkbasesettingsSearch(
	ctx context.Context,
	c *client.Client,
	body *TelephonySearchRequest,
) (*TrunkBasesSearchResponse, error) {
	path := "/api/v2/telephony/providers/edges/trunkbasesettings/search"

	query := url.Values{}
	var out *TrunkBasesSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostTelephonyProvidersEdgesTrunksSearch calls the POST /api/v2/telephony/providers/edges/trunks/search endpoint.
// Search for trunks
func PostTelephonyProvidersEdgesTrunksSearch(
	ctx context.Context,
	c *client.Client,
	body *TelephonySearchRequest,
) (*TrunkInstanceSearchResponse, error) {
	path := "/api/v2/telephony/providers/edges/trunks/search"

	query := url.Values{}
	var out *TrunkInstanceSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutTelephonyProvidersEdge calls the PUT /api/v2/telephony/providers/edges/{edgeId} endpoint.
// Update a edge.
func PutTelephonyProvidersEdge(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	body *Edge,
) (*Edge, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	var out *Edge
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutTelephonyProvidersEdgeLogicalinterface calls the PUT /api/v2/telephony/providers/edges/{edgeId}/logicalinterfaces/{interfaceId} endpoint.
// Update an edge logical interface.
func PutTelephonyProvidersEdgeLogicalinterface(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	interfaceId string,
	body *DomainLogicalInterface,
) (*DomainLogicalInterface, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/logicalinterfaces/{interfaceId}"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))
	path = strings.ReplaceAll(path, "{"+"interfaceId"+"}", url.PathEscape(fmt.Sprint(interfaceId)))

	query := url.Values{}
	var out *DomainLogicalInterface
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutTelephonyProvidersEdgesAlertablepresences calls the PUT /api/v2/telephony/providers/edges/alertablepresences endpoint.
// Creates or updates alertable presences overrides.
func PutTelephonyProvidersEdgesAlertablepresences(
	ctx context.Context,
	c *client.Client,
	body *AlertablePresences,
) error {
	path := "/api/v2/telephony/providers/edges/alertablepresences"

	query := url.Values{}
	return c.DoJSON(ctx, "PUT", path, query, body, nil)
}

// PutTelephonyProvidersEdgesCertificateauthority calls the PUT /api/v2/telephony/providers/edges/certificateauthorities/{certificateId} endpoint.
// Update a certificate authority.
func PutTelephonyProvidersEdgesCertificateauthority(
	ctx context.Context,
	c *client.Client,
	certificateId string,
	body *DomainCertificateAuthority,
) (*DomainCertificateAuthority, error) {
	path := "/api/v2/telephony/providers/edges/certificateauthorities/{certificateId}"
	path = strings.ReplaceAll(path, "{"+"certificateId"+"}", url.PathEscape(fmt.Sprint(certificateId)))

	query := url.Values{}
	var out *DomainCertificateAuthority
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutTelephonyProvidersEdgesDidpool calls the PUT /api/v2/telephony/providers/edges/didpools/{didPoolId} endpoint.
// Update a DID Pool by ID.
func PutTelephonyProvidersEdgesDidpool(
	ctx context.Context,
	c *client.Client,
	didPoolId string,
	body *DIDPool,
) (*DIDPool, error) {
	path := "/api/v2/telephony/providers/edges/didpools/{didPoolId}"
	path = strings.ReplaceAll(path, "{"+"didPoolId"+"}", url.PathEscape(fmt.Sprint(didPoolId)))

	query := url.Values{}
	var out *DIDPool
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutTelephonyProvidersEdgesEdgegroup calls the PUT /api/v2/telephony/providers/edges/edgegroups/{edgeGroupId} endpoint.
// Update an edge group.
func PutTelephonyProvidersEdgesEdgegroup(
	ctx context.Context,
	c *client.Client,
	edgeGroupId string,
	body *EdgeGroup,
) (*EdgeGroup, error) {
	path := "/api/v2/telephony/providers/edges/edgegroups/{edgeGroupId}"
	path = strings.ReplaceAll(path, "{"+"edgeGroupId"+"}", url.PathEscape(fmt.Sprint(edgeGroupId)))

	query := url.Values{}
	var out *EdgeGroup
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutTelephonyProvidersEdgesEdgegroupEdgetrunkbase calls the PUT /api/v2/telephony/providers/edges/edgegroups/{edgegroupId}/edgetrunkbases/{edgetrunkbaseId} endpoint.
// Update the edge trunk base associated with the edge group
func PutTelephonyProvidersEdgesEdgegroupEdgetrunkbase(
	ctx context.Context,
	c *client.Client,
	edgegroupId string,
	edgetrunkbaseId string,
	body *EdgeTrunkBase,
) (*EdgeTrunkBase, error) {
	path := "/api/v2/telephony/providers/edges/edgegroups/{edgegroupId}/edgetrunkbases/{edgetrunkbaseId}"
	path = strings.ReplaceAll(path, "{"+"edgegroupId"+"}", url.PathEscape(fmt.Sprint(edgegroupId)))
	path = strings.ReplaceAll(path, "{"+"edgetrunkbaseId"+"}", url.PathEscape(fmt.Sprint(edgetrunkbaseId)))

	query := url.Values{}
	var out *EdgeTrunkBase
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutTelephonyProvidersEdgesExtensionpool calls the PUT /api/v2/telephony/providers/edges/extensionpools/{extensionPoolId} endpoint.
// Update an extension pool by ID
func PutTelephonyProvidersEdgesExtensionpool(
	ctx context.Context,
	c *client.Client,
	extensionPoolId string,
	body *ExtensionPool,
) (*ExtensionPool, error) {
	path := "/api/v2/telephony/providers/edges/extensionpools/{extensionPoolId}"
	path = strings.ReplaceAll(path, "{"+"extensionPoolId"+"}", url.PathEscape(fmt.Sprint(extensionPoolId)))

	query := url.Values{}
	var out *ExtensionPool
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutTelephonyProvidersEdgesPhone calls the PUT /api/v2/telephony/providers/edges/phones/{phoneId} endpoint.
// Update a Phone by ID
func PutTelephonyProvidersEdgesPhone(
	ctx context.Context,
	c *client.Client,
	phoneId string,
	body *Phone,
) (*Phone, error) {
	path := "/api/v2/telephony/providers/edges/phones/{phoneId}"
	path = strings.ReplaceAll(path, "{"+"phoneId"+"}", url.PathEscape(fmt.Sprint(phoneId)))

	query := url.Values{}
	var out *Phone
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutTelephonyProvidersEdgesPhonebasesetting calls the PUT /api/v2/telephony/providers/edges/phonebasesettings/{phoneBaseId} endpoint.
// Update a Phone Base Settings by ID
func PutTelephonyProvidersEdgesPhonebasesetting(
	ctx context.Context,
	c *client.Client,
	phoneBaseId string,
	body *PhoneBase,
) (*PhoneBase, error) {
	path := "/api/v2/telephony/providers/edges/phonebasesettings/{phoneBaseId}"
	path = strings.ReplaceAll(path, "{"+"phoneBaseId"+"}", url.PathEscape(fmt.Sprint(phoneBaseId)))

	query := url.Values{}
	var out *PhoneBase
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutTelephonyProvidersEdgesSite calls the PUT /api/v2/telephony/providers/edges/sites/{siteId} endpoint.
// Update a Site by ID.
func PutTelephonyProvidersEdgesSite(
	ctx context.Context,
	c *client.Client,
	siteId string,
	body *Site,
) (*Site, error) {
	path := "/api/v2/telephony/providers/edges/sites/{siteId}"
	path = strings.ReplaceAll(path, "{"+"siteId"+"}", url.PathEscape(fmt.Sprint(siteId)))

	query := url.Values{}
	var out *Site
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutTelephonyProvidersEdgesSiteNumberplans calls the PUT /api/v2/telephony/providers/edges/sites/{siteId}/numberplans endpoint.
// Update the list of Number Plans. A user can update maximum 200 number plans at a time.
func PutTelephonyProvidersEdgesSiteNumberplans(
	ctx context.Context,
	c *client.Client,
	siteId string,
	body []*NumberPlan,
) ([]*NumberPlan, error) {
	path := "/api/v2/telephony/providers/edges/sites/{siteId}/numberplans"
	path = strings.ReplaceAll(path, "{"+"siteId"+"}", url.PathEscape(fmt.Sprint(siteId)))

	query := url.Values{}
	var out []*NumberPlan
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutTelephonyProvidersEdgesSiteOutboundroute calls the PUT /api/v2/telephony/providers/edges/sites/{siteId}/outboundroutes/{outboundRouteId} endpoint.
// Update outbound route
func PutTelephonyProvidersEdgesSiteOutboundroute(
	ctx context.Context,
	c *client.Client,
	siteId string,
	outboundRouteId string,
	body *OutboundRouteBase,
) (*OutboundRouteBase, error) {
	path := "/api/v2/telephony/providers/edges/sites/{siteId}/outboundroutes/{outboundRouteId}"
	path = strings.ReplaceAll(path, "{"+"siteId"+"}", url.PathEscape(fmt.Sprint(siteId)))
	path = strings.ReplaceAll(path, "{"+"outboundRouteId"+"}", url.PathEscape(fmt.Sprint(outboundRouteId)))

	query := url.Values{}
	var out *OutboundRouteBase
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutTelephonyProvidersEdgesSiteSiteconnections calls the PUT /api/v2/telephony/providers/edges/sites/{siteId}/siteconnections endpoint.
// Update site connections for a site.
func PutTelephonyProvidersEdgesSiteSiteconnections(
	ctx context.Context,
	c *client.Client,
	siteId string,
	body *SiteConnections,
) (*SiteConnections, error) {
	path := "/api/v2/telephony/providers/edges/sites/{siteId}/siteconnections"
	path = strings.ReplaceAll(path, "{"+"siteId"+"}", url.PathEscape(fmt.Sprint(siteId)))

	query := url.Values{}
	var out *SiteConnections
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutTelephonyProvidersEdgesTrunkbasesetting calls the PUT /api/v2/telephony/providers/edges/trunkbasesettings/{trunkBaseSettingsId} endpoint.
// Update a Trunk Base Settings object by ID
func PutTelephonyProvidersEdgesTrunkbasesetting(
	ctx context.Context,
	c *client.Client,
	trunkBaseSettingsId string,
	body *TrunkBase,
) (*TrunkBase, error) {
	path := "/api/v2/telephony/providers/edges/trunkbasesettings/{trunkBaseSettingsId}"
	path = strings.ReplaceAll(path, "{"+"trunkBaseSettingsId"+"}", url.PathEscape(fmt.Sprint(trunkBaseSettingsId)))

	query := url.Values{}
	var out *TrunkBase
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
