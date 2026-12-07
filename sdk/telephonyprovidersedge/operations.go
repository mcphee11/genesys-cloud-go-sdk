package telephonyprovidersedge

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteTelephonyProvidersEdge: Delete a edge.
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

// DeleteTelephonyProvidersEdgeLogicalinterface: Delete an edge logical interface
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

// DeleteTelephonyProvidersEdgeSoftwareupdate: Cancels any in-progress update for this edge.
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

// DeleteTelephonyProvidersEdgesAlertablepresences: Deletes alertable presences overrides.
func DeleteTelephonyProvidersEdgesAlertablepresences(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/telephony/providers/edges/alertablepresences"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteTelephonyProvidersEdgesCertificateauthority: Delete a certificate authority.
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

// DeleteTelephonyProvidersEdgesDidpool: Delete a DID Pool by ID.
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

// DeleteTelephonyProvidersEdgesEdgegroup: Delete an edge group.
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

// DeleteTelephonyProvidersEdgesExtensionpool: Delete an extension pool by ID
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

// DeleteTelephonyProvidersEdgesPhone: Delete a Phone by ID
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

// DeleteTelephonyProvidersEdgesPhonebasesetting: Delete a Phone Base Settings by ID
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

// DeleteTelephonyProvidersEdgesSite: Delete a Site by ID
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

// DeleteTelephonyProvidersEdgesSiteOutboundroute: Delete Outbound Route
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

// DeleteTelephonyProvidersEdgesTrunkbasesetting: Delete a Trunk Base Settings object by ID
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

// GetTelephonyProvidersEdge: Get edge.
func GetTelephonyProvidersEdge(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	expand []string,
) (*Edge, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *Edge
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgeDiagnosticNslookup: Get networking-related information from an Edge for a target IP or host.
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

// GetTelephonyProvidersEdgeDiagnosticPing: Get networking-related information from an Edge for a target IP or host.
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

// GetTelephonyProvidersEdgeDiagnosticRoute: Get networking-related information from an Edge for a target IP or host.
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

// GetTelephonyProvidersEdgeDiagnosticTracepath: Get networking-related information from an Edge for a target IP or host.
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

// GetTelephonyProvidersEdgeLogicalinterface: Get an edge logical interface
func GetTelephonyProvidersEdgeLogicalinterface(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	interfaceId string,
	expand []string,
) (*DomainLogicalInterface, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/logicalinterfaces/{interfaceId}"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))
	path = strings.ReplaceAll(path, "{"+"interfaceId"+"}", url.PathEscape(fmt.Sprint(interfaceId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *DomainLogicalInterface
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgeLogicalinterfaces: Get edge logical interfaces.
func GetTelephonyProvidersEdgeLogicalinterfaces(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	expand []string,
) (*LogicalInterfaceEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/logicalinterfaces"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *LogicalInterfaceEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgeLogsJob: Get an Edge logs job.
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

// GetTelephonyProvidersEdgeMetrics: Get the edge metrics.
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

// GetTelephonyProvidersEdgePhysicalinterface: Get edge physical interface.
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

// GetTelephonyProvidersEdgePhysicalinterfaces: Retrieve a list of all configured physical interfaces from a specific edge.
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

// GetTelephonyProvidersEdgeSetuppackage: Get the setup package for a locally deployed edge device. This is needed to complete the setup process for the virtual edge.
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

// GetTelephonyProvidersEdgeSoftwareupdate: Gets software update status information about any edge.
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

// GetTelephonyProvidersEdgeSoftwareversions: Gets all the available software versions for this edge.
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

// GetTelephonyProvidersEdgeTrunks: Get the list of available trunks for the given Edge.
func GetTelephonyProvidersEdgeTrunks(
	ctx context.Context,
	c *client.Client,
	edgeId string,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	trunkBaseId string,
	trunkType string,
) (*TrunkEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/{edgeId}/trunks"
	path = strings.ReplaceAll(path, "{"+"edgeId"+"}", url.PathEscape(fmt.Sprint(edgeId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if trunkBaseId != "" {
		query.Set("trunkBase.id", trunkBaseId)
	}
	if trunkType != "" {
		query.Set("trunkType", trunkType)
	}
	var out *TrunkEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdges: Get the list of edges.
func GetTelephonyProvidersEdges(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	name string,
	siteId string,
	edgeGroupId string,
	sortBy string,
	managed bool,
	showCloudMedia bool,
) (*EdgeEntityListing, error) {
	path := "/api/v2/telephony/providers/edges"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if name != "" {
		query.Set("name", name)
	}
	if siteId != "" {
		query.Set("site.id", siteId)
	}
	if edgeGroupId != "" {
		query.Set("edgeGroup.id", edgeGroupId)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	query.Set("managed", fmt.Sprint(managed))
	query.Set("showCloudMedia", fmt.Sprint(showCloudMedia))
	var out *EdgeEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesAlertablepresences: Get the list alertable presences. The 'type' query parameter can be used to If there are any overrides, this is the list of overrides; if there are no overrides, it is the default list.
func GetTelephonyProvidersEdgesAlertablepresences(
	ctx context.Context,
	c *client.Client,
	pType string,
) (*AlertablePresences, error) {
	path := "/api/v2/telephony/providers/edges/alertablepresences"

	query := url.Values{}
	if pType != "" {
		query.Set("type", pType)
	}
	var out *AlertablePresences
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesCertificateauthorities: Get the list of certificate authorities.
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

// GetTelephonyProvidersEdgesCertificateauthority: Get a certificate authority.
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

// GetTelephonyProvidersEdgesDid: Get a DID by ID.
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

// GetTelephonyProvidersEdgesDidpool: Get a DID Pool by ID.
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

// GetTelephonyProvidersEdgesDidpools: Get a listing of DID Pools
func GetTelephonyProvidersEdgesDidpools(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	id []string,
) (*DIDPoolEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/didpools"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	var out *DIDPoolEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesDidpoolsDids: Get a listing of unassigned and/or assigned numbers in a set of DID Pools.
func GetTelephonyProvidersEdgesDidpoolsDids(
	ctx context.Context,
	c *client.Client,
	pType string,
	id []string,
	numberMatch string,
	pageSize int,
	pageNumber int,
	sortOrder string,
) (*DIDNumberEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/didpools/dids"

	query := url.Values{}
	if pType != "" {
		query.Set("type", pType)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if numberMatch != "" {
		query.Set("numberMatch", numberMatch)
	}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *DIDNumberEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesDids: Get a listing of DIDs
func GetTelephonyProvidersEdgesDids(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	sortOrder string,
	phoneNumber string,
	ownerId string,
	didPoolId string,
	id []string,
) (*DIDEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/dids"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if phoneNumber != "" {
		query.Set("phoneNumber", phoneNumber)
	}
	if ownerId != "" {
		query.Set("owner.id", ownerId)
	}
	if didPoolId != "" {
		query.Set("didPool.id", didPoolId)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	var out *DIDEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesEdgegroup: Get edge group.
func GetTelephonyProvidersEdgesEdgegroup(
	ctx context.Context,
	c *client.Client,
	edgeGroupId string,
	expand []string,
) (*EdgeGroup, error) {
	path := "/api/v2/telephony/providers/edges/edgegroups/{edgeGroupId}"
	path = strings.ReplaceAll(path, "{"+"edgeGroupId"+"}", url.PathEscape(fmt.Sprint(edgeGroupId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *EdgeGroup
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesEdgegroupEdgetrunkbase: Gets the edge trunk base associated with the edge group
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

// GetTelephonyProvidersEdgesEdgegroups: Get the list of edge groups.
func GetTelephonyProvidersEdgesEdgegroups(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	name string,
	sortBy string,
	managed bool,
) (*EdgeGroupEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/edgegroups"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if name != "" {
		query.Set("name", name)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	query.Set("managed", fmt.Sprint(managed))
	var out *EdgeGroupEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesEdgeversionreport: Get the edge version report.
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

// GetTelephonyProvidersEdgesExpired: List of edges more than 4 edge versions behind the latest software.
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

// GetTelephonyProvidersEdgesExtension: Get an extension by ID.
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

// GetTelephonyProvidersEdgesExtensionpool: Get an extension pool by ID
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

// GetTelephonyProvidersEdgesExtensionpools: Get a listing of extension pools
func GetTelephonyProvidersEdgesExtensionpools(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	number string,
	divisionId []string,
) (*ExtensionPoolEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/extensionpools"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if number != "" {
		query.Set("number", number)
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	var out *ExtensionPoolEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesExtensionpoolsDivisionviews: Get a pageable list of basic extension pool objects filterable by query parameters.
func GetTelephonyProvidersEdgesExtensionpoolsDivisionviews(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	id []string,
	name string,
	divisionId []string,
) (*ExtensionPoolDivisionViewEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/extensionpools/divisionviews"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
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
	var out *ExtensionPoolDivisionViewEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesExtensions: Get a listing of extensions
func GetTelephonyProvidersEdgesExtensions(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	sortOrder string,
	number string,
) (*ExtensionEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/extensions"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if number != "" {
		query.Set("number", number)
	}
	var out *ExtensionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesLine: Get a Line by ID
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

// GetTelephonyProvidersEdgesLinebasesetting: Get a line base settings object by ID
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

// GetTelephonyProvidersEdgesLinebasesettings: Get a listing of line base settings objects
func GetTelephonyProvidersEdgesLinebasesettings(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	expand []string,
) (*LineBaseEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/linebasesettings"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *LineBaseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesLines: Get a list of Lines
func GetTelephonyProvidersEdgesLines(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	name string,
	sortBy string,
	expand []string,
) (*LineEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/lines"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if name != "" {
		query.Set("name", name)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *LineEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesLinesTemplate: Get a Line instance template based on a Line Base Settings object. This object can then be modified and saved as a new Line instance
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

// GetTelephonyProvidersEdgesLogicalinterfaces: Get edge logical interfaces.
func GetTelephonyProvidersEdgesLogicalinterfaces(
	ctx context.Context,
	c *client.Client,
	edgeIds string,
	expand []string,
) (*LogicalInterfaceEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/logicalinterfaces"

	query := url.Values{}
	if edgeIds != "" {
		query.Set("edgeIds", edgeIds)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *LogicalInterfaceEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesMetrics: Get the metrics for a list of edges.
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

// GetTelephonyProvidersEdgesOutboundroutes: Get outbound routes
func GetTelephonyProvidersEdgesOutboundroutes(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	name string,
	siteId string,
	externalTrunkBasesIds string,
	sortBy string,
) (*OutboundRouteEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/outboundroutes"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if name != "" {
		query.Set("name", name)
	}
	if siteId != "" {
		query.Set("site.id", siteId)
	}
	if externalTrunkBasesIds != "" {
		query.Set("externalTrunkBases.ids", externalTrunkBasesIds)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	var out *OutboundRouteEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesPhone: Get a Phone by ID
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

// GetTelephonyProvidersEdgesPhonebasesetting: Get a Phone Base Settings object by ID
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

// GetTelephonyProvidersEdgesPhonebasesettings: Get a list of Phone Base Settings objects
func GetTelephonyProvidersEdgesPhonebasesettings(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	sortOrder string,
	expand []string,
	name string,
) (*PhoneBaseEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/phonebasesettings"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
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
	var out *PhoneBaseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesPhonebasesettingsAvailablemetabases: Get a list of available makes and models to create a new Phone Base Settings
func GetTelephonyProvidersEdgesPhonebasesettingsAvailablemetabases(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
) (*PhoneMetaBaseEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/phonebasesettings/availablemetabases"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *PhoneMetaBaseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesPhonebasesettingsTemplate: Get a Phone Base Settings instance template from a given make and model. This object can then be modified and saved as a new Phone Base Settings instance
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

// GetTelephonyProvidersEdgesPhones: Get a list of Phone Instances. A maximum of 10,000 results is returned when filtering the results or sorting by a field other than the ID. Sorting by only the ID has no result limit. Each filter supports a wildcard, *, as a value to search for partial values.
func GetTelephonyProvidersEdgesPhones(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	siteId string,
	webRtcUserId string,
	phoneBaseSettingsId string,
	linesLoggedInUserId string,
	linesDefaultForUserId string,
	phoneHardwareId string,
	linesId string,
	linesName string,
	name string,
	statusOperationalStatus string,
	secondaryStatusOperationalStatus string,
	expand []string,
	fields []string,
) (*PhoneEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/phones"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if siteId != "" {
		query.Set("site.id", siteId)
	}
	if webRtcUserId != "" {
		query.Set("webRtcUser.id", webRtcUserId)
	}
	if phoneBaseSettingsId != "" {
		query.Set("phoneBaseSettings.id", phoneBaseSettingsId)
	}
	if linesLoggedInUserId != "" {
		query.Set("lines.loggedInUser.id", linesLoggedInUserId)
	}
	if linesDefaultForUserId != "" {
		query.Set("lines.defaultForUser.id", linesDefaultForUserId)
	}
	if phoneHardwareId != "" {
		query.Set("phone_hardwareId", phoneHardwareId)
	}
	if linesId != "" {
		query.Set("lines.id", linesId)
	}
	if linesName != "" {
		query.Set("lines.name", linesName)
	}
	if name != "" {
		query.Set("name", name)
	}
	if statusOperationalStatus != "" {
		query.Set("status.operationalStatus", statusOperationalStatus)
	}
	if secondaryStatusOperationalStatus != "" {
		query.Set("secondaryStatus.operationalStatus", secondaryStatusOperationalStatus)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	for _, v := range fields {
		if v != "" {
			query.Add("fields", v)
		}
	}
	var out *PhoneEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesPhonesTemplate: Get a Phone instance template based on a Phone Base Settings object. This object can then be modified and saved as a new Phone instance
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

// GetTelephonyProvidersEdgesPhysicalinterfaces: Get physical interfaces for edges.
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

// GetTelephonyProvidersEdgesSite: Get a Site by ID.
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

// GetTelephonyProvidersEdgesSiteNumberplan: Get a Number Plan by ID.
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

// GetTelephonyProvidersEdgesSiteNumberplans: Get the list of Number Plans for this Site. Only fetches the first 200 records.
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

// GetTelephonyProvidersEdgesSiteNumberplansClassifications: Get a list of Classifications for this Site
func GetTelephonyProvidersEdgesSiteNumberplansClassifications(
	ctx context.Context,
	c *client.Client,
	siteId string,
	classification string,
) ([]string, error) {
	path := "/api/v2/telephony/providers/edges/sites/{siteId}/numberplans/classifications"
	path = strings.ReplaceAll(path, "{"+"siteId"+"}", url.PathEscape(fmt.Sprint(siteId)))

	query := url.Values{}
	if classification != "" {
		query.Set("classification", classification)
	}
	var out []string
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesSiteOutboundroute: Get an outbound route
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

// GetTelephonyProvidersEdgesSiteOutboundroutes: Get outbound routes
func GetTelephonyProvidersEdgesSiteOutboundroutes(
	ctx context.Context,
	c *client.Client,
	siteId string,
	pageSize int,
	pageNumber int,
	name string,
	externalTrunkBasesIds string,
	sortBy string,
) (*OutboundRouteBaseEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/sites/{siteId}/outboundroutes"
	path = strings.ReplaceAll(path, "{"+"siteId"+"}", url.PathEscape(fmt.Sprint(siteId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if name != "" {
		query.Set("name", name)
	}
	if externalTrunkBasesIds != "" {
		query.Set("externalTrunkBases.ids", externalTrunkBasesIds)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	var out *OutboundRouteBaseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesSiteSiteconnections: Get site connections for a site.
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

// GetTelephonyProvidersEdgesSites: Get the list of Sites.
func GetTelephonyProvidersEdgesSites(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	sortOrder string,
	name string,
	locationId string,
	managed bool,
	expand []string,
) (*SiteEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/sites"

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
	if locationId != "" {
		query.Set("location.id", locationId)
	}
	query.Set("managed", fmt.Sprint(managed))
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *SiteEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesSitesSearch: Search sites using the q64 value returned from a previous search
func GetTelephonyProvidersEdgesSitesSearch(
	ctx context.Context,
	c *client.Client,
	q64 string,
	expand []string,
) (*SitesSearchResponse, error) {
	path := "/api/v2/telephony/providers/edges/sites/search"

	query := url.Values{}
	if q64 != "" {
		query.Set("q64", q64)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *SitesSearchResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesTimezones: Get a list of Edge-compatible time zones
func GetTelephonyProvidersEdgesTimezones(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
) (*TimeZoneEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/timezones"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *TimeZoneEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesTrunk: Get a Trunk by ID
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

// GetTelephonyProvidersEdgesTrunkMetrics: Get the trunk metrics.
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

// GetTelephonyProvidersEdgesTrunkbasesetting: Get a Trunk Base Settings object by ID
func GetTelephonyProvidersEdgesTrunkbasesetting(
	ctx context.Context,
	c *client.Client,
	trunkBaseSettingsId string,
	ignoreHidden bool,
) (*TrunkBase, error) {
	path := "/api/v2/telephony/providers/edges/trunkbasesettings/{trunkBaseSettingsId}"
	path = strings.ReplaceAll(path, "{"+"trunkBaseSettingsId"+"}", url.PathEscape(fmt.Sprint(trunkBaseSettingsId)))

	query := url.Values{}
	query.Set("ignoreHidden", fmt.Sprint(ignoreHidden))
	var out *TrunkBase
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesTrunkbasesettings: Get Trunk Base Settings listing
func GetTelephonyProvidersEdgesTrunkbasesettings(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	recordingEnabled bool,
	ignoreHidden bool,
	managed bool,
	expand []string,
	name string,
) (*TrunkBaseEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/trunkbasesettings"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	query.Set("recordingEnabled", fmt.Sprint(recordingEnabled))
	query.Set("ignoreHidden", fmt.Sprint(ignoreHidden))
	query.Set("managed", fmt.Sprint(managed))
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if name != "" {
		query.Set("name", name)
	}
	var out *TrunkBaseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesTrunkbasesettingsAvailablemetabases: Get a list of available makes and models to create a new Trunk Base Settings
func GetTelephonyProvidersEdgesTrunkbasesettingsAvailablemetabases(
	ctx context.Context,
	c *client.Client,
	pType string,
	pageSize int,
	pageNumber int,
) (*TrunkMetabaseEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/trunkbasesettings/availablemetabases"

	query := url.Values{}
	if pType != "" {
		query.Set("type", pType)
	}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *TrunkMetabaseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesTrunkbasesettingsSiteSiteId: Get Trunk Base Settings listing for site
func GetTelephonyProvidersEdgesTrunkbasesettingsSiteSiteId(
	ctx context.Context,
	c *client.Client,
	siteId string,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
) (*TrunkBaseEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/trunkbasesettings/site/{siteId}"
	path = strings.ReplaceAll(path, "{"+"siteId"+"}", url.PathEscape(fmt.Sprint(siteId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *TrunkBaseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesTrunkbasesettingsTemplate: Get a Trunk Base Settings instance template from a given make and model. This object can then be modified and saved as a new Trunk Base Settings instance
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

// GetTelephonyProvidersEdgesTrunks: Get the list of available trunks.
func GetTelephonyProvidersEdgesTrunks(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	edgeId string,
	trunkBaseId string,
	trunkType string,
) (*TrunkEntityListing, error) {
	path := "/api/v2/telephony/providers/edges/trunks"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if edgeId != "" {
		query.Set("edge.id", edgeId)
	}
	if trunkBaseId != "" {
		query.Set("trunkBase.id", trunkBaseId)
	}
	if trunkType != "" {
		query.Set("trunkType", trunkType)
	}
	var out *TrunkEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyProvidersEdgesTrunksMetrics: Get the metrics for a list of trunks.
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

// GetTelephonyProvidersEdgesTrunkswithrecording: Get Counts of trunks that have recording disabled or enabled
func GetTelephonyProvidersEdgesTrunkswithrecording(
	ctx context.Context,
	c *client.Client,
	trunkType string,
) (*TrunkRecordingEnabledCount, error) {
	path := "/api/v2/telephony/providers/edges/trunkswithrecording"

	query := url.Values{}
	if trunkType != "" {
		query.Set("trunkType", trunkType)
	}
	var out *TrunkRecordingEnabledCount
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetTelephonyTrunkbasesettingMetrics: Get the trunkbase metrics.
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

// GetTelephonyTrunkbasesettingsMetrics: Get the trunkbase metrics for the specified ids.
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

// PatchTelephonyProvidersEdgesSiteSiteconnections: Disable site connections for a site.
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

// PostTelephonyProvidersEdgeDiagnosticNslookup: Nslookup request command to collect networking-related information from an Edge for a target IP or host.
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

// PostTelephonyProvidersEdgeDiagnosticPing: Ping Request command to collect networking-related information from an Edge for a target IP or host.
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

// PostTelephonyProvidersEdgeDiagnosticRoute: Route request command to collect networking-related information from an Edge for a target IP or host.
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

// PostTelephonyProvidersEdgeDiagnosticTracepath: Tracepath request command to collect networking-related information from an Edge for a target IP or host.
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

// PostTelephonyProvidersEdgeLogicalinterfaces: Create an edge logical interface.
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

// PostTelephonyProvidersEdgeLogsJobUpload: Request that the specified fileIds be uploaded from the Edge.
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

// PostTelephonyProvidersEdgeLogsJobs: Create a job to upload a list of Edge logs.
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

// PostTelephonyProvidersEdgeOfflineconfiguration: Create a file that can be used to configure a hardware Edge's settings.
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

// PostTelephonyProvidersEdgeReboot: Reboot an Edge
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

// PostTelephonyProvidersEdgeSoftwareupdate: Starts a software update for this edge.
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

// PostTelephonyProvidersEdgeStatuscode: Take an Edge in or out of service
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

// PostTelephonyProvidersEdgeUnpair: Unpair an Edge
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

// PostTelephonyProvidersEdges: Create an edge.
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

// PostTelephonyProvidersEdgesAddressvalidation: Validates a street address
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

// PostTelephonyProvidersEdgesCertificateauthorities: Create a certificate authority.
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

// PostTelephonyProvidersEdgesDidpools: Create a new DID pool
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

// PostTelephonyProvidersEdgesEdgegroups: Create an edge group.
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

// PostTelephonyProvidersEdgesExtensionpools: Create a new extension pool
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

// PostTelephonyProvidersEdgesPhoneReboot: Reboot a Phone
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

// PostTelephonyProvidersEdgesPhonebasesettings: Create a new Phone Base Settings object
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

// PostTelephonyProvidersEdgesPhones: Create a new Phone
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

// PostTelephonyProvidersEdgesPhonesReboot: Reboot Multiple Phones
func PostTelephonyProvidersEdgesPhonesReboot(
	ctx context.Context,
	c *client.Client,
	body *PhonesReboot,
) error {
	path := "/api/v2/telephony/providers/edges/phones/reboot"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostTelephonyProvidersEdgesSiteOutboundroutes: Create outbound route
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

// PostTelephonyProvidersEdgesSites: Create a Site.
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

// PostTelephonyProvidersEdgesSitesSearch: Search sites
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

// PostTelephonyProvidersEdgesTrunkbasesettings: Create a Trunk Base Settings object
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

// PostTelephonyProvidersEdgesTrunkbasesettingsSearch: Search Trunk Base Settings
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

// PostTelephonyProvidersEdgesTrunksSearch: Search for trunks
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

// PutTelephonyProvidersEdge: Update a edge.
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

// PutTelephonyProvidersEdgeLogicalinterface: Update an edge logical interface.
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

// PutTelephonyProvidersEdgesAlertablepresences: Creates or updates alertable presences overrides.
func PutTelephonyProvidersEdgesAlertablepresences(
	ctx context.Context,
	c *client.Client,
	body *AlertablePresences,
) error {
	path := "/api/v2/telephony/providers/edges/alertablepresences"

	query := url.Values{}
	return c.DoJSON(ctx, "PUT", path, query, body, nil)
}

// PutTelephonyProvidersEdgesCertificateauthority: Update a certificate authority.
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

// PutTelephonyProvidersEdgesDidpool: Update a DID Pool by ID.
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

// PutTelephonyProvidersEdgesEdgegroup: Update an edge group.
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

// PutTelephonyProvidersEdgesEdgegroupEdgetrunkbase: Update the edge trunk base associated with the edge group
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

// PutTelephonyProvidersEdgesExtensionpool: Update an extension pool by ID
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

// PutTelephonyProvidersEdgesPhone: Update a Phone by ID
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

// PutTelephonyProvidersEdgesPhonebasesetting: Update a Phone Base Settings by ID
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

// PutTelephonyProvidersEdgesSite: Update a Site by ID.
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

// PutTelephonyProvidersEdgesSiteNumberplans: Update the list of Number Plans. A user can update maximum 200 number plans at a time.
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

// PutTelephonyProvidersEdgesSiteOutboundroute: Update outbound route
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

// PutTelephonyProvidersEdgesSiteSiteconnections: Update site connections for a site.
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

// PutTelephonyProvidersEdgesTrunkbasesetting: Update a Trunk Base Settings object by ID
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
