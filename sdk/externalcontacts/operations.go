package externalcontacts

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteExternalcontactsContact: Delete an external contact
func DeleteExternalcontactsContact(
	ctx context.Context,
	c *client.Client,
	contactId string,
) (*Empty, error) {
	path := "/api/v2/externalcontacts/contacts/{contactId}"
	path = strings.ReplaceAll(path, "{"+"contactId"+"}", url.PathEscape(fmt.Sprint(contactId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteExternalcontactsContactNote: Delete a note for an external contact
func DeleteExternalcontactsContactNote(
	ctx context.Context,
	c *client.Client,
	contactId string,
	noteId string,
) (*Empty, error) {
	path := "/api/v2/externalcontacts/contacts/{contactId}/notes/{noteId}"
	path = strings.ReplaceAll(path, "{"+"contactId"+"}", url.PathEscape(fmt.Sprint(contactId)))
	path = strings.ReplaceAll(path, "{"+"noteId"+"}", url.PathEscape(fmt.Sprint(noteId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteExternalcontactsContactsSchema: Delete a schema
func DeleteExternalcontactsContactsSchema(
	ctx context.Context,
	c *client.Client,
	schemaId string,
) error {
	path := "/api/v2/externalcontacts/contacts/schemas/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteExternalcontactsExternalsource: Delete an External Source. WARNING: Any records that reference this External Source will not be automatically cleaned up. Those records will still be editable, but their External IDs may not be fully viewable.
func DeleteExternalcontactsExternalsource(
	ctx context.Context,
	c *client.Client,
	externalSourceId string,
) (*Empty, error) {
	path := "/api/v2/externalcontacts/externalsources/{externalSourceId}"
	path = strings.ReplaceAll(path, "{"+"externalSourceId"+"}", url.PathEscape(fmt.Sprint(externalSourceId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteExternalcontactsImportCsvSetting: Delete settings for CSV import
func DeleteExternalcontactsImportCsvSetting(
	ctx context.Context,
	c *client.Client,
	settingsId string,
) error {
	path := "/api/v2/externalcontacts/import/csv/settings/{settingsId}"
	path = strings.ReplaceAll(path, "{"+"settingsId"+"}", url.PathEscape(fmt.Sprint(settingsId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteExternalcontactsImportSetting: Delete Settings
func DeleteExternalcontactsImportSetting(
	ctx context.Context,
	c *client.Client,
	settingsId string,
) error {
	path := "/api/v2/externalcontacts/import/settings/{settingsId}"
	path = strings.ReplaceAll(path, "{"+"settingsId"+"}", url.PathEscape(fmt.Sprint(settingsId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteExternalcontactsOrganization: Delete an external organization
func DeleteExternalcontactsOrganization(
	ctx context.Context,
	c *client.Client,
	externalOrganizationId string,
) (*Empty, error) {
	path := "/api/v2/externalcontacts/organizations/{externalOrganizationId}"
	path = strings.ReplaceAll(path, "{"+"externalOrganizationId"+"}", url.PathEscape(fmt.Sprint(externalOrganizationId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteExternalcontactsOrganizationNote: Delete a note for an external organization
func DeleteExternalcontactsOrganizationNote(
	ctx context.Context,
	c *client.Client,
	externalOrganizationId string,
	noteId string,
) (*Empty, error) {
	path := "/api/v2/externalcontacts/organizations/{externalOrganizationId}/notes/{noteId}"
	path = strings.ReplaceAll(path, "{"+"externalOrganizationId"+"}", url.PathEscape(fmt.Sprint(externalOrganizationId)))
	path = strings.ReplaceAll(path, "{"+"noteId"+"}", url.PathEscape(fmt.Sprint(noteId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteExternalcontactsOrganizationTrustor: Unlink the Trustor for this External Organization
func DeleteExternalcontactsOrganizationTrustor(
	ctx context.Context,
	c *client.Client,
	externalOrganizationId string,
) error {
	path := "/api/v2/externalcontacts/organizations/{externalOrganizationId}/trustor"
	path = strings.ReplaceAll(path, "{"+"externalOrganizationId"+"}", url.PathEscape(fmt.Sprint(externalOrganizationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteExternalcontactsRelationship: Delete a relationship
func DeleteExternalcontactsRelationship(
	ctx context.Context,
	c *client.Client,
	relationshipId string,
) (*Empty, error) {
	path := "/api/v2/externalcontacts/relationships/{relationshipId}"
	path = strings.ReplaceAll(path, "{"+"relationshipId"+"}", url.PathEscape(fmt.Sprint(relationshipId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsContactOptions struct {
	Expand []string
}

// GetExternalcontactsContact: Fetch an external contact
func GetExternalcontactsContact(
	ctx context.Context,
	c *client.Client,
	contactId string,
	opts *GetExternalcontactsContactOptions,
) (*ExternalContact, error) {
	path := "/api/v2/externalcontacts/contacts/{contactId}"
	path = strings.ReplaceAll(path, "{"+"contactId"+"}", url.PathEscape(fmt.Sprint(contactId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *ExternalContact
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsContactIdentifiers: List the identifiers for a contact
func GetExternalcontactsContactIdentifiers(
	ctx context.Context,
	c *client.Client,
	contactId string,
) (*ContactIdentifierListing, error) {
	path := "/api/v2/externalcontacts/contacts/{contactId}/identifiers"
	path = strings.ReplaceAll(path, "{"+"contactId"+"}", url.PathEscape(fmt.Sprint(contactId)))

	query := url.Values{}
	var out *ContactIdentifierListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsContactJourneySegmentsOptions struct {
	IncludeMerged *bool
	Limit         *int
	Expand        []string
	SegmentIds    []string
}

// GetExternalcontactsContactJourneySegments: Retrieve segment assignments by external contact ID.
func GetExternalcontactsContactJourneySegments(
	ctx context.Context,
	c *client.Client,
	contactId string,
	opts *GetExternalcontactsContactJourneySegmentsOptions,
) (*SegmentAssignmentListing, error) {
	path := "/api/v2/externalcontacts/contacts/{contactId}/journey/segments"
	path = strings.ReplaceAll(path, "{"+"contactId"+"}", url.PathEscape(fmt.Sprint(contactId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeMerged != nil {
			query.Set("includeMerged", fmt.Sprint(*opts.IncludeMerged))
		}
		if opts.Limit != nil {
			query.Set("limit", fmt.Sprint(*opts.Limit))
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		for _, v := range opts.SegmentIds {
			if v != "" {
				query.Add("segmentIds", v)
			}
		}
	}
	var out *SegmentAssignmentListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsContactJourneySessionsOptions struct {
	PageSize      *string
	After         *string
	IncludeMerged *bool
}

// GetExternalcontactsContactJourneySessions: Retrieve all sessions for a given external contact.
func GetExternalcontactsContactJourneySessions(
	ctx context.Context,
	c *client.Client,
	contactId string,
	opts *GetExternalcontactsContactJourneySessionsOptions,
) (*SessionListing, error) {
	path := "/api/v2/externalcontacts/contacts/{contactId}/journey/sessions"
	path = strings.ReplaceAll(path, "{"+"contactId"+"}", url.PathEscape(fmt.Sprint(contactId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.IncludeMerged != nil {
			query.Set("includeMerged", fmt.Sprint(*opts.IncludeMerged))
		}
	}
	var out *SessionListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsContactNoteOptions struct {
	Expand []string
}

// GetExternalcontactsContactNote: Fetch a note for an external contact
func GetExternalcontactsContactNote(
	ctx context.Context,
	c *client.Client,
	contactId string,
	noteId string,
	opts *GetExternalcontactsContactNoteOptions,
) (*Note, error) {
	path := "/api/v2/externalcontacts/contacts/{contactId}/notes/{noteId}"
	path = strings.ReplaceAll(path, "{"+"contactId"+"}", url.PathEscape(fmt.Sprint(contactId)))
	path = strings.ReplaceAll(path, "{"+"noteId"+"}", url.PathEscape(fmt.Sprint(noteId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *Note
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsContactNotesOptions struct {
	PageSize   *int
	PageNumber *int
	SortOrder  *string
	Expand     []string
}

// GetExternalcontactsContactNotes: List notes for an external contact
func GetExternalcontactsContactNotes(
	ctx context.Context,
	c *client.Client,
	contactId string,
	opts *GetExternalcontactsContactNotesOptions,
) (*NoteListing, error) {
	path := "/api/v2/externalcontacts/contacts/{contactId}/notes"
	path = strings.ReplaceAll(path, "{"+"contactId"+"}", url.PathEscape(fmt.Sprint(contactId)))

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
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *NoteListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsContactUnresolvedOptions struct {
	Expand []string
}

// GetExternalcontactsContactUnresolved: Fetch an unresolved external contact
func GetExternalcontactsContactUnresolved(
	ctx context.Context,
	c *client.Client,
	contactId string,
	opts *GetExternalcontactsContactUnresolvedOptions,
) (*ExternalContact, error) {
	path := "/api/v2/externalcontacts/contacts/{contactId}/unresolved"
	path = strings.ReplaceAll(path, "{"+"contactId"+"}", url.PathEscape(fmt.Sprint(contactId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *ExternalContact
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsContactsOptions struct {
	PageSize    *int
	PageNumber  *int
	Q           *string
	SortOrder   *string
	Expand      []string
	DivisionIds []string
}

// GetExternalcontactsContacts: Search for external contacts
func GetExternalcontactsContacts(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsContactsOptions,
) (*ContactListing, error) {
	path := "/api/v2/externalcontacts/contacts"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Q != nil {
			query.Set("q", *opts.Q)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		for _, v := range opts.DivisionIds {
			if v != "" {
				query.Add("divisionIds", v)
			}
		}
	}
	var out *ContactListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsContactsExport: Get export for exportId
func GetExternalcontactsContactsExport(
	ctx context.Context,
	c *client.Client,
	exportId string,
) (*ContactsExport, error) {
	path := "/api/v2/externalcontacts/contacts/exports/{exportId}"
	path = strings.ReplaceAll(path, "{"+"exportId"+"}", url.PathEscape(fmt.Sprint(exportId)))

	query := url.Values{}
	var out *ContactsExport
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsContactsExportsOptions struct {
	DivisionIds []string
	After       *string
	PageSize    *int
}

// GetExternalcontactsContactsExports: List contact exports for organization
func GetExternalcontactsContactsExports(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsContactsExportsOptions,
) (*ContactsExportListing, error) {
	path := "/api/v2/externalcontacts/contacts/exports"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.DivisionIds {
			if v != "" {
				query.Add("divisionIds", v)
			}
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *ContactsExportListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsContactsSchema: Get a schema
func GetExternalcontactsContactsSchema(
	ctx context.Context,
	c *client.Client,
	schemaId string,
) (*DataSchema, error) {
	path := "/api/v2/externalcontacts/contacts/schemas/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *DataSchema
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsContactsSchemaVersion: Get a specific version of a schema
func GetExternalcontactsContactsSchemaVersion(
	ctx context.Context,
	c *client.Client,
	schemaId string,
	versionId string,
) (*DataSchema, error) {
	path := "/api/v2/externalcontacts/contacts/schemas/{schemaId}/versions/{versionId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	var out *DataSchema
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsContactsSchemaVersions: Get all versions of an external contact's schema
func GetExternalcontactsContactsSchemaVersions(
	ctx context.Context,
	c *client.Client,
	schemaId string,
) (*DataSchemaListing, error) {
	path := "/api/v2/externalcontacts/contacts/schemas/{schemaId}/versions"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *DataSchemaListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsContactsSchemas: Get a list of schemas.
func GetExternalcontactsContactsSchemas(
	ctx context.Context,
	c *client.Client,
) (*DataSchemaListing, error) {
	path := "/api/v2/externalcontacts/contacts/schemas"

	query := url.Values{}
	var out *DataSchemaListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsContactsSchemasCoretype: Get a specific named core type.
func GetExternalcontactsContactsSchemasCoretype(
	ctx context.Context,
	c *client.Client,
	coreTypeName string,
) (*Coretype, error) {
	path := "/api/v2/externalcontacts/contacts/schemas/coretypes/{coreTypeName}"
	path = strings.ReplaceAll(path, "{"+"coreTypeName"+"}", url.PathEscape(fmt.Sprint(coreTypeName)))

	query := url.Values{}
	var out *Coretype
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsContactsSchemasCoretypes: Get the core types from which all schemas are built.
func GetExternalcontactsContactsSchemasCoretypes(
	ctx context.Context,
	c *client.Client,
) (*CoretypeListing, error) {
	path := "/api/v2/externalcontacts/contacts/schemas/coretypes"

	query := url.Values{}
	var out *CoretypeListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsContactsSchemasLimits: Get quantitative limits on schemas
func GetExternalcontactsContactsSchemasLimits(
	ctx context.Context,
	c *client.Client,
) (*SchemaQuantityLimits, error) {
	path := "/api/v2/externalcontacts/contacts/schemas/limits"

	query := url.Values{}
	var out *SchemaQuantityLimits
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsExternalsource: Fetch an External Source
func GetExternalcontactsExternalsource(
	ctx context.Context,
	c *client.Client,
	externalSourceId string,
) (*ExternalSource, error) {
	path := "/api/v2/externalcontacts/externalsources/{externalSourceId}"
	path = strings.ReplaceAll(path, "{"+"externalSourceId"+"}", url.PathEscape(fmt.Sprint(externalSourceId)))

	query := url.Values{}
	var out *ExternalSource
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsExternalsourcesOptions struct {
	Cursor *string
	Limit  *int
	Name   *string
	Active *bool
}

// GetExternalcontactsExternalsources: Fetch a list of External Sources
func GetExternalcontactsExternalsources(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsExternalsourcesOptions,
) (*CursorExternalSourceListing, error) {
	path := "/api/v2/externalcontacts/externalsources"

	query := url.Values{}
	if opts != nil {
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
		if opts.Limit != nil {
			query.Set("limit", fmt.Sprint(*opts.Limit))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.Active != nil {
			query.Set("active", fmt.Sprint(*opts.Active))
		}
	}
	var out *CursorExternalSourceListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsGraphsClusterscanOptions struct {
	Expand []string
}

// GetExternalcontactsGraphsClusterscan: Returns a single cluster scan
func GetExternalcontactsGraphsClusterscan(
	ctx context.Context,
	c *client.Client,
	scanId string,
	opts *GetExternalcontactsGraphsClusterscanOptions,
) (*ClusterScan, error) {
	path := "/api/v2/externalcontacts/graphs/clusterscans/{scanId}"
	path = strings.ReplaceAll(path, "{"+"scanId"+"}", url.PathEscape(fmt.Sprint(scanId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *ClusterScan
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsGraphsClusterscanCluster: Returns a single cluster found by a scan
func GetExternalcontactsGraphsClusterscanCluster(
	ctx context.Context,
	c *client.Client,
	scanId string,
	clusterId string,
) (*Cluster, error) {
	path := "/api/v2/externalcontacts/graphs/clusterscans/{scanId}/clusters/{clusterId}"
	path = strings.ReplaceAll(path, "{"+"scanId"+"}", url.PathEscape(fmt.Sprint(scanId)))
	path = strings.ReplaceAll(path, "{"+"clusterId"+"}", url.PathEscape(fmt.Sprint(clusterId)))

	query := url.Values{}
	var out *Cluster
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsGraphsClusterscanClustersOptions struct {
	Limit           *int
	Cursor          *string
	DivisionIds     []string
	MergeInfoStatus *string
}

// GetExternalcontactsGraphsClusterscanClusters: Returns a list of clusters found by a scan
func GetExternalcontactsGraphsClusterscanClusters(
	ctx context.Context,
	c *client.Client,
	scanId string,
	opts *GetExternalcontactsGraphsClusterscanClustersOptions,
) (*ClusterList, error) {
	path := "/api/v2/externalcontacts/graphs/clusterscans/{scanId}/clusters"
	path = strings.ReplaceAll(path, "{"+"scanId"+"}", url.PathEscape(fmt.Sprint(scanId)))

	query := url.Values{}
	if opts != nil {
		if opts.Limit != nil {
			query.Set("limit", fmt.Sprint(*opts.Limit))
		}
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
		for _, v := range opts.DivisionIds {
			if v != "" {
				query.Add("divisionIds", v)
			}
		}
		if opts.MergeInfoStatus != nil {
			query.Set("mergeInfo.status", *opts.MergeInfoStatus)
		}
	}
	var out *ClusterList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsGraphsClusterscanStatistics: Returns the statistics about a single cluster scan
func GetExternalcontactsGraphsClusterscanStatistics(
	ctx context.Context,
	c *client.Client,
	scanId string,
) (*ClusterScanStatistics, error) {
	path := "/api/v2/externalcontacts/graphs/clusterscans/{scanId}/statistics"
	path = strings.ReplaceAll(path, "{"+"scanId"+"}", url.PathEscape(fmt.Sprint(scanId)))

	query := url.Values{}
	var out *ClusterScanStatistics
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsGraphsClusterscansOptions struct {
	Limit  *int
	Cursor *string
	Expand []string
}

// GetExternalcontactsGraphsClusterscans: Returns a list of cluster scans
func GetExternalcontactsGraphsClusterscans(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsGraphsClusterscansOptions,
) (*ClusterScanList, error) {
	path := "/api/v2/externalcontacts/graphs/clusterscans"

	query := url.Values{}
	if opts != nil {
		if opts.Limit != nil {
			query.Set("limit", fmt.Sprint(*opts.Limit))
		}
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *ClusterScanList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsGraphsClusterscansLatestOptions struct {
	Expand []string
}

// GetExternalcontactsGraphsClusterscansLatest: Returns the latest cluster scan
func GetExternalcontactsGraphsClusterscansLatest(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsGraphsClusterscansLatestOptions,
) (*LatestClusterScan, error) {
	path := "/api/v2/externalcontacts/graphs/clusterscans/latest"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *LatestClusterScan
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsGraphsClusterscansLatestStatistics: Returns the statistics about the latest cluster scan
func GetExternalcontactsGraphsClusterscansLatestStatistics(
	ctx context.Context,
	c *client.Client,
) (*ClusterScanStatistics, error) {
	path := "/api/v2/externalcontacts/graphs/clusterscans/latest/statistics"

	query := url.Values{}
	var out *ClusterScanStatistics
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsGraphsSettings: Returns the org-wide settings for ExternalContact graph operations
func GetExternalcontactsGraphsSettings(
	ctx context.Context,
	c *client.Client,
) (*GraphSettings, error) {
	path := "/api/v2/externalcontacts/graphs/settings"

	query := url.Values{}
	var out *GraphSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsImportCsvSetting: Get settings for CSV import
func GetExternalcontactsImportCsvSetting(
	ctx context.Context,
	c *client.Client,
	settingsId string,
) (*CsvSettings, error) {
	path := "/api/v2/externalcontacts/import/csv/settings/{settingsId}"
	path = strings.ReplaceAll(path, "{"+"settingsId"+"}", url.PathEscape(fmt.Sprint(settingsId)))

	query := url.Values{}
	var out *CsvSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsImportCsvSettingsOptions struct {
	After              *string
	PageSize           *string
	ExternalSettingsId *string
}

// GetExternalcontactsImportCsvSettings: Retrieve all settings for organization filtered by externalSettingsId if provided
func GetExternalcontactsImportCsvSettings(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsImportCsvSettingsOptions,
) (*Listing, error) {
	path := "/api/v2/externalcontacts/import/csv/settings"

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		if opts.ExternalSettingsId != nil {
			query.Set("externalSettingsId", *opts.ExternalSettingsId)
		}
	}
	var out *Listing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsImportCsvUploadDetails: Get details for CSV upload
func GetExternalcontactsImportCsvUploadDetails(
	ctx context.Context,
	c *client.Client,
	uploadId string,
) (*CsvUploadDetailsResponse, error) {
	path := "/api/v2/externalcontacts/import/csv/uploads/{uploadId}/details"
	path = strings.ReplaceAll(path, "{"+"uploadId"+"}", url.PathEscape(fmt.Sprint(uploadId)))

	query := url.Values{}
	var out *CsvUploadDetailsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsImportCsvUploadPreview: Get preview for CSV upload
func GetExternalcontactsImportCsvUploadPreview(
	ctx context.Context,
	c *client.Client,
	uploadId string,
) (*CsvUploadPreviewResponse, error) {
	path := "/api/v2/externalcontacts/import/csv/uploads/{uploadId}/preview"
	path = strings.ReplaceAll(path, "{"+"uploadId"+"}", url.PathEscape(fmt.Sprint(uploadId)))

	query := url.Values{}
	var out *CsvUploadPreviewResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsImportJobOptions struct {
	Expand []string
}

// GetExternalcontactsImportJob: Get job based on id
func GetExternalcontactsImportJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetExternalcontactsImportJobOptions,
) (*ContactImportJobResponse, error) {
	path := "/api/v2/externalcontacts/import/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *ContactImportJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsImportJobsOptions struct {
	Expand    []string
	After     *string
	PageSize  *string
	SortOrder *string
	JobStatus *string
}

// GetExternalcontactsImportJobs: List jobs for organization
func GetExternalcontactsImportJobs(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsImportJobsOptions,
) (*ContactImportJobEntityListing, error) {
	path := "/api/v2/externalcontacts/import/jobs"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.JobStatus != nil {
			query.Set("jobStatus", *opts.JobStatus)
		}
	}
	var out *ContactImportJobEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsImportSetting: Get setting based on id
func GetExternalcontactsImportSetting(
	ctx context.Context,
	c *client.Client,
	settingsId string,
) (*ContactImportSettings, error) {
	path := "/api/v2/externalcontacts/import/settings/{settingsId}"
	path = strings.ReplaceAll(path, "{"+"settingsId"+"}", url.PathEscape(fmt.Sprint(settingsId)))

	query := url.Values{}
	var out *ContactImportSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsImportSettingsOptions struct {
	After     *string
	PageSize  *string
	SortOrder *string
	Name      *string
}

// GetExternalcontactsImportSettings: List settings for organization
func GetExternalcontactsImportSettings(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsImportSettingsOptions,
) (*ContactImportSettingsEntityListing, error) {
	path := "/api/v2/externalcontacts/import/settings"

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
	}
	var out *ContactImportSettingsEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsNotesExport: Get notes export for exportId
func GetExternalcontactsNotesExport(
	ctx context.Context,
	c *client.Client,
	exportId string,
) (*NotesExport, error) {
	path := "/api/v2/externalcontacts/notes/exports/{exportId}"
	path = strings.ReplaceAll(path, "{"+"exportId"+"}", url.PathEscape(fmt.Sprint(exportId)))

	query := url.Values{}
	var out *NotesExport
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsNotesExportsOptions struct {
	DivisionIds []string
	After       *string
	PageSize    *int
}

// GetExternalcontactsNotesExports: List note exports for organization
func GetExternalcontactsNotesExports(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsNotesExportsOptions,
) (*NotesExportListing, error) {
	path := "/api/v2/externalcontacts/notes/exports"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.DivisionIds {
			if v != "" {
				query.Add("divisionIds", v)
			}
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *NotesExportListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsOrganizationOptions struct {
	Expand          []string
	IncludeTrustors *bool
}

// GetExternalcontactsOrganization: Fetch an external organization
func GetExternalcontactsOrganization(
	ctx context.Context,
	c *client.Client,
	externalOrganizationId string,
	opts *GetExternalcontactsOrganizationOptions,
) (*ExternalOrganization, error) {
	path := "/api/v2/externalcontacts/organizations/{externalOrganizationId}"
	path = strings.ReplaceAll(path, "{"+"externalOrganizationId"+"}", url.PathEscape(fmt.Sprint(externalOrganizationId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.IncludeTrustors != nil {
			query.Set("includeTrustors", fmt.Sprint(*opts.IncludeTrustors))
		}
	}
	var out *ExternalOrganization
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsOrganizationContactsOptions struct {
	PageSize   *int
	PageNumber *int
	Q          *string
	SortOrder  *string
	Expand     []string
}

// GetExternalcontactsOrganizationContacts: Search for external contacts in an external organization
func GetExternalcontactsOrganizationContacts(
	ctx context.Context,
	c *client.Client,
	externalOrganizationId string,
	opts *GetExternalcontactsOrganizationContactsOptions,
) (*ContactListing, error) {
	path := "/api/v2/externalcontacts/organizations/{externalOrganizationId}/contacts"
	path = strings.ReplaceAll(path, "{"+"externalOrganizationId"+"}", url.PathEscape(fmt.Sprint(externalOrganizationId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Q != nil {
			query.Set("q", *opts.Q)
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
	var out *ContactListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsOrganizationIdentifiers: List the identifiers for an external organization
func GetExternalcontactsOrganizationIdentifiers(
	ctx context.Context,
	c *client.Client,
	externalOrganizationId string,
) (*ExternalOrganizationIdentifierListing, error) {
	path := "/api/v2/externalcontacts/organizations/{externalOrganizationId}/identifiers"
	path = strings.ReplaceAll(path, "{"+"externalOrganizationId"+"}", url.PathEscape(fmt.Sprint(externalOrganizationId)))

	query := url.Values{}
	var out *ExternalOrganizationIdentifierListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsOrganizationNoteOptions struct {
	Expand []string
}

// GetExternalcontactsOrganizationNote: Fetch a note for an external organization
func GetExternalcontactsOrganizationNote(
	ctx context.Context,
	c *client.Client,
	externalOrganizationId string,
	noteId string,
	opts *GetExternalcontactsOrganizationNoteOptions,
) (*Note, error) {
	path := "/api/v2/externalcontacts/organizations/{externalOrganizationId}/notes/{noteId}"
	path = strings.ReplaceAll(path, "{"+"externalOrganizationId"+"}", url.PathEscape(fmt.Sprint(externalOrganizationId)))
	path = strings.ReplaceAll(path, "{"+"noteId"+"}", url.PathEscape(fmt.Sprint(noteId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *Note
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsOrganizationNotesOptions struct {
	PageSize   *int
	PageNumber *int
	SortOrder  *string
	Expand     []string
}

// GetExternalcontactsOrganizationNotes: List notes for an external organization
func GetExternalcontactsOrganizationNotes(
	ctx context.Context,
	c *client.Client,
	externalOrganizationId string,
	opts *GetExternalcontactsOrganizationNotesOptions,
) (*NoteListing, error) {
	path := "/api/v2/externalcontacts/organizations/{externalOrganizationId}/notes"
	path = strings.ReplaceAll(path, "{"+"externalOrganizationId"+"}", url.PathEscape(fmt.Sprint(externalOrganizationId)))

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
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *NoteListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsOrganizationRelationshipsOptions struct {
	PageSize   *int
	PageNumber *int
	Expand     []string
	SortOrder  *string
}

// GetExternalcontactsOrganizationRelationships: Fetch a relationship for an external organization
func GetExternalcontactsOrganizationRelationships(
	ctx context.Context,
	c *client.Client,
	externalOrganizationId string,
	opts *GetExternalcontactsOrganizationRelationshipsOptions,
) (*RelationshipListing, error) {
	path := "/api/v2/externalcontacts/organizations/{externalOrganizationId}/relationships"
	path = strings.ReplaceAll(path, "{"+"externalOrganizationId"+"}", url.PathEscape(fmt.Sprint(externalOrganizationId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *RelationshipListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsOrganizationsOptions struct {
	PageSize        *int
	PageNumber      *int
	Q               *string
	TrustorId       []string
	SortOrder       *string
	Expand          []string
	IncludeTrustors *bool
	DivisionIds     []string
}

// GetExternalcontactsOrganizations: Search for external organizations
func GetExternalcontactsOrganizations(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsOrganizationsOptions,
) (*ExternalOrganizationListing, error) {
	path := "/api/v2/externalcontacts/organizations"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Q != nil {
			query.Set("q", *opts.Q)
		}
		for _, v := range opts.TrustorId {
			if v != "" {
				query.Add("trustorId", v)
			}
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.IncludeTrustors != nil {
			query.Set("includeTrustors", fmt.Sprint(*opts.IncludeTrustors))
		}
		for _, v := range opts.DivisionIds {
			if v != "" {
				query.Add("divisionIds", v)
			}
		}
	}
	var out *ExternalOrganizationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsOrganizationsExport: Get organizations export for exportId
func GetExternalcontactsOrganizationsExport(
	ctx context.Context,
	c *client.Client,
	exportId string,
) (*OrganizationsExport, error) {
	path := "/api/v2/externalcontacts/organizations/exports/{exportId}"
	path = strings.ReplaceAll(path, "{"+"exportId"+"}", url.PathEscape(fmt.Sprint(exportId)))

	query := url.Values{}
	var out *OrganizationsExport
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsOrganizationsExportsOptions struct {
	DivisionIds []string
	After       *string
	PageSize    *int
}

// GetExternalcontactsOrganizationsExports: List organization exports for organization
func GetExternalcontactsOrganizationsExports(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsOrganizationsExportsOptions,
) (*OrganizationsExportListing, error) {
	path := "/api/v2/externalcontacts/organizations/exports"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.DivisionIds {
			if v != "" {
				query.Add("divisionIds", v)
			}
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *OrganizationsExportListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsOrganizationsSchema: Get a schema
func GetExternalcontactsOrganizationsSchema(
	ctx context.Context,
	c *client.Client,
	schemaId string,
) (*DataSchema, error) {
	path := "/api/v2/externalcontacts/organizations/schemas/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *DataSchema
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsOrganizationsSchemaVersion: Get a specific version of a schema
func GetExternalcontactsOrganizationsSchemaVersion(
	ctx context.Context,
	c *client.Client,
	schemaId string,
	versionId string,
) (*DataSchema, error) {
	path := "/api/v2/externalcontacts/organizations/schemas/{schemaId}/versions/{versionId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	var out *DataSchema
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsOrganizationsSchemaVersions: Get all versions of an external organization's schema
func GetExternalcontactsOrganizationsSchemaVersions(
	ctx context.Context,
	c *client.Client,
	schemaId string,
) (*DataSchemaListing, error) {
	path := "/api/v2/externalcontacts/organizations/schemas/{schemaId}/versions"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *DataSchemaListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsOrganizationsSchemas: Get a list of schemas.
func GetExternalcontactsOrganizationsSchemas(
	ctx context.Context,
	c *client.Client,
) (*DataSchemaListing, error) {
	path := "/api/v2/externalcontacts/organizations/schemas"

	query := url.Values{}
	var out *DataSchemaListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsOrganizationsSchemasCoretype: Get a specific named core type.
func GetExternalcontactsOrganizationsSchemasCoretype(
	ctx context.Context,
	c *client.Client,
	coreTypeName string,
) (*Coretype, error) {
	path := "/api/v2/externalcontacts/organizations/schemas/coretypes/{coreTypeName}"
	path = strings.ReplaceAll(path, "{"+"coreTypeName"+"}", url.PathEscape(fmt.Sprint(coreTypeName)))

	query := url.Values{}
	var out *Coretype
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsOrganizationsSchemasCoretypes: Get the core types from which all schemas are built.
func GetExternalcontactsOrganizationsSchemasCoretypes(
	ctx context.Context,
	c *client.Client,
) (*CoretypeListing, error) {
	path := "/api/v2/externalcontacts/organizations/schemas/coretypes"

	query := url.Values{}
	var out *CoretypeListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsOrganizationsSchemasLimits: Get quantitative limits on schemas
func GetExternalcontactsOrganizationsSchemasLimits(
	ctx context.Context,
	c *client.Client,
) (*SchemaQuantityLimits, error) {
	path := "/api/v2/externalcontacts/organizations/schemas/limits"

	query := url.Values{}
	var out *SchemaQuantityLimits
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsRelationshipOptions struct {
	Expand []string
}

// GetExternalcontactsRelationship: Fetch a relationship
func GetExternalcontactsRelationship(
	ctx context.Context,
	c *client.Client,
	relationshipId string,
	opts *GetExternalcontactsRelationshipOptions,
) (*Relationship, error) {
	path := "/api/v2/externalcontacts/relationships/{relationshipId}"
	path = strings.ReplaceAll(path, "{"+"relationshipId"+"}", url.PathEscape(fmt.Sprint(relationshipId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *Relationship
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetExternalcontactsRelationshipsExport: Get relationships export for exportId
func GetExternalcontactsRelationshipsExport(
	ctx context.Context,
	c *client.Client,
	exportId string,
) (*RelationshipsExport, error) {
	path := "/api/v2/externalcontacts/relationships/exports/{exportId}"
	path = strings.ReplaceAll(path, "{"+"exportId"+"}", url.PathEscape(fmt.Sprint(exportId)))

	query := url.Values{}
	var out *RelationshipsExport
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsRelationshipsExportsOptions struct {
	DivisionIds []string
	After       *string
	PageSize    *int
}

// GetExternalcontactsRelationshipsExports: List relationship exports for organization
func GetExternalcontactsRelationshipsExports(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsRelationshipsExportsOptions,
) (*RelationshipsExportListing, error) {
	path := "/api/v2/externalcontacts/relationships/exports"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.DivisionIds {
			if v != "" {
				query.Add("divisionIds", v)
			}
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *RelationshipsExportListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsReversewhitepageslookupOptions struct {
	Expand     []string
	DivisionId *string
}

// GetExternalcontactsReversewhitepageslookup: Look up contacts based on an attribute. Maximum of 25 values returned.
func GetExternalcontactsReversewhitepageslookup(
	ctx context.Context,
	c *client.Client,
	lookupVal string,
	opts *GetExternalcontactsReversewhitepageslookupOptions,
) (*ReverseWhitepagesLookupResult, error) {
	path := "/api/v2/externalcontacts/reversewhitepageslookup"

	query := url.Values{}
	if lookupVal != "" {
		query.Set("lookupVal", lookupVal)
	}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.DivisionId != nil {
			query.Set("divisionId", *opts.DivisionId)
		}
	}
	var out *ReverseWhitepagesLookupResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsScanContactsOptions struct {
	Limit      *int
	Cursor     *string
	DivisionId *string
}

// GetExternalcontactsScanContacts: Scan for external contacts using paging
func GetExternalcontactsScanContacts(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsScanContactsOptions,
) (*CursorContactListing, error) {
	path := "/api/v2/externalcontacts/scan/contacts"

	query := url.Values{}
	if opts != nil {
		if opts.Limit != nil {
			query.Set("limit", fmt.Sprint(*opts.Limit))
		}
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
		if opts.DivisionId != nil {
			query.Set("divisionId", *opts.DivisionId)
		}
	}
	var out *CursorContactListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsScanContactsDivisionviewsAllOptions struct {
	Limit  *int
	Cursor *string
}

// GetExternalcontactsScanContactsDivisionviewsAll: Scan for external contacts using paging
func GetExternalcontactsScanContactsDivisionviewsAll(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsScanContactsDivisionviewsAllOptions,
) (*CursorContactListing, error) {
	path := "/api/v2/externalcontacts/scan/contacts/divisionviews/all"

	query := url.Values{}
	if opts != nil {
		if opts.Limit != nil {
			query.Set("limit", fmt.Sprint(*opts.Limit))
		}
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *CursorContactListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsScanNotesOptions struct {
	Limit      *int
	Cursor     *string
	DivisionId *string
}

// GetExternalcontactsScanNotes: Scan for notes using paging
func GetExternalcontactsScanNotes(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsScanNotesOptions,
) (*CursorNoteListing, error) {
	path := "/api/v2/externalcontacts/scan/notes"

	query := url.Values{}
	if opts != nil {
		if opts.Limit != nil {
			query.Set("limit", fmt.Sprint(*opts.Limit))
		}
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
		if opts.DivisionId != nil {
			query.Set("divisionId", *opts.DivisionId)
		}
	}
	var out *CursorNoteListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsScanNotesDivisionviewsAllOptions struct {
	Limit  *int
	Cursor *string
}

// GetExternalcontactsScanNotesDivisionviewsAll: Scan for notes using paging
func GetExternalcontactsScanNotesDivisionviewsAll(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsScanNotesDivisionviewsAllOptions,
) (*CursorNoteListing, error) {
	path := "/api/v2/externalcontacts/scan/notes/divisionviews/all"

	query := url.Values{}
	if opts != nil {
		if opts.Limit != nil {
			query.Set("limit", fmt.Sprint(*opts.Limit))
		}
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *CursorNoteListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsScanOrganizationsOptions struct {
	Limit      *int
	Cursor     *string
	DivisionId *string
}

// GetExternalcontactsScanOrganizations: Scan for external organizations using paging
func GetExternalcontactsScanOrganizations(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsScanOrganizationsOptions,
) (*CursorOrganizationListing, error) {
	path := "/api/v2/externalcontacts/scan/organizations"

	query := url.Values{}
	if opts != nil {
		if opts.Limit != nil {
			query.Set("limit", fmt.Sprint(*opts.Limit))
		}
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
		if opts.DivisionId != nil {
			query.Set("divisionId", *opts.DivisionId)
		}
	}
	var out *CursorOrganizationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsScanOrganizationsDivisionviewsAllOptions struct {
	Limit  *int
	Cursor *string
}

// GetExternalcontactsScanOrganizationsDivisionviewsAll: Scan for external organizations using paging
func GetExternalcontactsScanOrganizationsDivisionviewsAll(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsScanOrganizationsDivisionviewsAllOptions,
) (*CursorOrganizationListing, error) {
	path := "/api/v2/externalcontacts/scan/organizations/divisionviews/all"

	query := url.Values{}
	if opts != nil {
		if opts.Limit != nil {
			query.Set("limit", fmt.Sprint(*opts.Limit))
		}
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *CursorOrganizationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsScanRelationshipsOptions struct {
	Limit      *int
	Cursor     *string
	DivisionId *string
}

// GetExternalcontactsScanRelationships: Scan for relationships
func GetExternalcontactsScanRelationships(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsScanRelationshipsOptions,
) (*CursorRelationshipListing, error) {
	path := "/api/v2/externalcontacts/scan/relationships"

	query := url.Values{}
	if opts != nil {
		if opts.Limit != nil {
			query.Set("limit", fmt.Sprint(*opts.Limit))
		}
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
		if opts.DivisionId != nil {
			query.Set("divisionId", *opts.DivisionId)
		}
	}
	var out *CursorRelationshipListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetExternalcontactsScanRelationshipsDivisionviewsAllOptions struct {
	Limit  *int
	Cursor *string
}

// GetExternalcontactsScanRelationshipsDivisionviewsAll: Scan for relationships
func GetExternalcontactsScanRelationshipsDivisionviewsAll(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsScanRelationshipsDivisionviewsAllOptions,
) (*CursorRelationshipListing, error) {
	path := "/api/v2/externalcontacts/scan/relationships/divisionviews/all"

	query := url.Values{}
	if opts != nil {
		if opts.Limit != nil {
			query.Set("limit", fmt.Sprint(*opts.Limit))
		}
		if opts.Cursor != nil {
			query.Set("cursor", *opts.Cursor)
		}
	}
	var out *CursorRelationshipListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchExternalcontactsContact: Update specific fields of an external contact
func PatchExternalcontactsContact(
	ctx context.Context,
	c *client.Client,
	contactId string,
	body *ExternalContactsPatchRequest,
) (*ExternalContact, error) {
	path := "/api/v2/externalcontacts/contacts/{contactId}"
	path = strings.ReplaceAll(path, "{"+"contactId"+"}", url.PathEscape(fmt.Sprint(contactId)))

	query := url.Values{}
	var out *ExternalContact
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchExternalcontactsContactIdentifiers: Claim or release identifiers for a contact
func PatchExternalcontactsContactIdentifiers(
	ctx context.Context,
	c *client.Client,
	contactId string,
	body *IdentifierClaimRequest,
) (*ContactIdentifier, error) {
	path := "/api/v2/externalcontacts/contacts/{contactId}/identifiers"
	path = strings.ReplaceAll(path, "{"+"contactId"+"}", url.PathEscape(fmt.Sprint(contactId)))

	query := url.Values{}
	var out *ContactIdentifier
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchExternalcontactsContactNote: Update a Contact Note
func PatchExternalcontactsContactNote(
	ctx context.Context,
	c *client.Client,
	contactId string,
	noteId string,
	body *ExternalContactsPatchRequest,
) (*Note, error) {
	path := "/api/v2/externalcontacts/contacts/{contactId}/notes/{noteId}"
	path = strings.ReplaceAll(path, "{"+"contactId"+"}", url.PathEscape(fmt.Sprint(contactId)))
	path = strings.ReplaceAll(path, "{"+"noteId"+"}", url.PathEscape(fmt.Sprint(noteId)))

	query := url.Values{}
	var out *Note
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchExternalcontactsOrganization: Update specific fields of an external organization
func PatchExternalcontactsOrganization(
	ctx context.Context,
	c *client.Client,
	externalOrganizationId string,
	body *ExternalContactsPatchRequest,
) (*ExternalOrganization, error) {
	path := "/api/v2/externalcontacts/organizations/{externalOrganizationId}"
	path = strings.ReplaceAll(path, "{"+"externalOrganizationId"+"}", url.PathEscape(fmt.Sprint(externalOrganizationId)))

	query := url.Values{}
	var out *ExternalOrganization
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchExternalcontactsOrganizationIdentifiers: Claim or release identifiers for an external organization
func PatchExternalcontactsOrganizationIdentifiers(
	ctx context.Context,
	c *client.Client,
	externalOrganizationId string,
	body *ExternalOrganizationIdentifierClaimRequest,
) (*ExternalOrganizationIdentifier, error) {
	path := "/api/v2/externalcontacts/organizations/{externalOrganizationId}/identifiers"
	path = strings.ReplaceAll(path, "{"+"externalOrganizationId"+"}", url.PathEscape(fmt.Sprint(externalOrganizationId)))

	query := url.Values{}
	var out *ExternalOrganizationIdentifier
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchExternalcontactsOrganizationNote: Update an External Organization Note
func PatchExternalcontactsOrganizationNote(
	ctx context.Context,
	c *client.Client,
	externalOrganizationId string,
	noteId string,
	body *ExternalContactsPatchRequest,
) (*Note, error) {
	path := "/api/v2/externalcontacts/organizations/{externalOrganizationId}/notes/{noteId}"
	path = strings.ReplaceAll(path, "{"+"externalOrganizationId"+"}", url.PathEscape(fmt.Sprint(externalOrganizationId)))
	path = strings.ReplaceAll(path, "{"+"noteId"+"}", url.PathEscape(fmt.Sprint(noteId)))

	query := url.Values{}
	var out *Note
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchExternalcontactsRelationship: Update specific fields of a relationship
func PatchExternalcontactsRelationship(
	ctx context.Context,
	c *client.Client,
	relationshipId string,
	body *ExternalContactsPatchRequest,
) (*Relationship, error) {
	path := "/api/v2/externalcontacts/relationships/{relationshipId}"
	path = strings.ReplaceAll(path, "{"+"relationshipId"+"}", url.PathEscape(fmt.Sprint(relationshipId)))

	query := url.Values{}
	var out *Relationship
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsBulkContacts: Bulk fetch contacts
func PostExternalcontactsBulkContacts(
	ctx context.Context,
	c *client.Client,
	body *BulkIdsRequest,
) (*BulkFetchContactsResponse, error) {
	path := "/api/v2/externalcontacts/bulk/contacts"

	query := url.Values{}
	var out *BulkFetchContactsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsBulkContactsAdd: Bulk add contacts
func PostExternalcontactsBulkContactsAdd(
	ctx context.Context,
	c *client.Client,
	body *BulkContactsRequest,
) (*BulkContactsResponse, error) {
	path := "/api/v2/externalcontacts/bulk/contacts/add"

	query := url.Values{}
	var out *BulkContactsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsBulkContactsDivisionviews: Bulk fetch contacts across divisions
func PostExternalcontactsBulkContactsDivisionviews(
	ctx context.Context,
	c *client.Client,
	body *BulkIdsRequest,
) (*BulkFetchContactsResponse, error) {
	path := "/api/v2/externalcontacts/bulk/contacts/divisionviews"

	query := url.Values{}
	var out *BulkFetchContactsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostExternalcontactsBulkContactsEnrichOptions struct {
	DryRun *bool
}

// PostExternalcontactsBulkContactsEnrich: Bulk Enrich Contacts - Run up to 10 Enrich operations per request
//
// See the API endpoint /externalcontacts/contacts/enrich for docs on individual Enrich operations.
func PostExternalcontactsBulkContactsEnrich(
	ctx context.Context,
	c *client.Client,
	body *BulkContactsEnrichRequest,
	opts *PostExternalcontactsBulkContactsEnrichOptions,
) (*BulkContactsEnrichResponse, error) {
	path := "/api/v2/externalcontacts/bulk/contacts/enrich"

	query := url.Values{}
	if opts != nil {
		if opts.DryRun != nil {
			query.Set("dryRun", fmt.Sprint(*opts.DryRun))
		}
	}
	var out *BulkContactsEnrichResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsBulkContactsRemove: Bulk remove contacts
func PostExternalcontactsBulkContactsRemove(
	ctx context.Context,
	c *client.Client,
	body *BulkIdsRequest,
) (*BulkDeleteResponse, error) {
	path := "/api/v2/externalcontacts/bulk/contacts/remove"

	query := url.Values{}
	var out *BulkDeleteResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsBulkContactsUnresolved: Bulk fetch unresolved ancestor contacts
func PostExternalcontactsBulkContactsUnresolved(
	ctx context.Context,
	c *client.Client,
	body *BulkIdsRequest,
) (*BulkFetchContactsResponse, error) {
	path := "/api/v2/externalcontacts/bulk/contacts/unresolved"

	query := url.Values{}
	var out *BulkFetchContactsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsBulkContactsUpdate: Bulk update contacts
func PostExternalcontactsBulkContactsUpdate(
	ctx context.Context,
	c *client.Client,
	body *BulkContactsRequest,
) (*BulkContactsResponse, error) {
	path := "/api/v2/externalcontacts/bulk/contacts/update"

	query := url.Values{}
	var out *BulkContactsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsBulkNotes: Bulk fetch notes
func PostExternalcontactsBulkNotes(
	ctx context.Context,
	c *client.Client,
	body *BulkIdsRequest,
) (*BulkFetchNotesResponse, error) {
	path := "/api/v2/externalcontacts/bulk/notes"

	query := url.Values{}
	var out *BulkFetchNotesResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsBulkNotesAdd: Bulk add notes
func PostExternalcontactsBulkNotesAdd(
	ctx context.Context,
	c *client.Client,
	body *BulkNotesRequest,
) (*BulkNotesResponse, error) {
	path := "/api/v2/externalcontacts/bulk/notes/add"

	query := url.Values{}
	var out *BulkNotesResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsBulkNotesRemove: Bulk remove notes
func PostExternalcontactsBulkNotesRemove(
	ctx context.Context,
	c *client.Client,
	body *BulkIdsRequest,
) (*BulkDeleteResponse, error) {
	path := "/api/v2/externalcontacts/bulk/notes/remove"

	query := url.Values{}
	var out *BulkDeleteResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsBulkNotesUpdate: Bulk update notes
func PostExternalcontactsBulkNotesUpdate(
	ctx context.Context,
	c *client.Client,
	body *BulkNotesRequest,
) (*BulkNotesResponse, error) {
	path := "/api/v2/externalcontacts/bulk/notes/update"

	query := url.Values{}
	var out *BulkNotesResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsBulkOrganizations: Bulk fetch organizations
func PostExternalcontactsBulkOrganizations(
	ctx context.Context,
	c *client.Client,
	body *BulkIdsRequest,
) (*BulkFetchOrganizationsResponse, error) {
	path := "/api/v2/externalcontacts/bulk/organizations"

	query := url.Values{}
	var out *BulkFetchOrganizationsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsBulkOrganizationsAdd: Bulk add organizations
func PostExternalcontactsBulkOrganizationsAdd(
	ctx context.Context,
	c *client.Client,
	body *BulkOrganizationsRequest,
) (*BulkOrganizationsResponse, error) {
	path := "/api/v2/externalcontacts/bulk/organizations/add"

	query := url.Values{}
	var out *BulkOrganizationsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsBulkOrganizationsDivisionviews: Bulk fetch organizations across divisions
func PostExternalcontactsBulkOrganizationsDivisionviews(
	ctx context.Context,
	c *client.Client,
	body *BulkIdsRequest,
) (*BulkFetchOrganizationsResponse, error) {
	path := "/api/v2/externalcontacts/bulk/organizations/divisionviews"

	query := url.Values{}
	var out *BulkFetchOrganizationsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostExternalcontactsBulkOrganizationsEnrichOptions struct {
	DryRun *bool
}

// PostExternalcontactsBulkOrganizationsEnrich: Bulk enrich external organizations - Run up to 10 Enrich operations per request
//
// See the API endpoint /externalcontacts/organizations/enrich for docs on individual Enrich operations.
func PostExternalcontactsBulkOrganizationsEnrich(
	ctx context.Context,
	c *client.Client,
	body *BulkOrganizationsEnrichRequest,
	opts *PostExternalcontactsBulkOrganizationsEnrichOptions,
) (*BulkOrganizationsEnrichResponse, error) {
	path := "/api/v2/externalcontacts/bulk/organizations/enrich"

	query := url.Values{}
	if opts != nil {
		if opts.DryRun != nil {
			query.Set("dryRun", fmt.Sprint(*opts.DryRun))
		}
	}
	var out *BulkOrganizationsEnrichResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsBulkOrganizationsRemove: Bulk remove organizations
func PostExternalcontactsBulkOrganizationsRemove(
	ctx context.Context,
	c *client.Client,
	body *BulkIdsRequest,
) (*BulkDeleteResponse, error) {
	path := "/api/v2/externalcontacts/bulk/organizations/remove"

	query := url.Values{}
	var out *BulkDeleteResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsBulkOrganizationsUpdate: Bulk update organizations
func PostExternalcontactsBulkOrganizationsUpdate(
	ctx context.Context,
	c *client.Client,
	body *BulkOrganizationsRequest,
) (*BulkOrganizationsResponse, error) {
	path := "/api/v2/externalcontacts/bulk/organizations/update"

	query := url.Values{}
	var out *BulkOrganizationsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsBulkRelationships: Bulk fetch relationships
func PostExternalcontactsBulkRelationships(
	ctx context.Context,
	c *client.Client,
	body *BulkIdsRequest,
) (*BulkFetchRelationshipsResponse, error) {
	path := "/api/v2/externalcontacts/bulk/relationships"

	query := url.Values{}
	var out *BulkFetchRelationshipsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsBulkRelationshipsAdd: Bulk add relationships
func PostExternalcontactsBulkRelationshipsAdd(
	ctx context.Context,
	c *client.Client,
	body *BulkRelationshipsRequest,
) (*BulkRelationshipsResponse, error) {
	path := "/api/v2/externalcontacts/bulk/relationships/add"

	query := url.Values{}
	var out *BulkRelationshipsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsBulkRelationshipsRemove: Bulk remove relationships
func PostExternalcontactsBulkRelationshipsRemove(
	ctx context.Context,
	c *client.Client,
	body *BulkIdsRequest,
) (*BulkDeleteResponse, error) {
	path := "/api/v2/externalcontacts/bulk/relationships/remove"

	query := url.Values{}
	var out *BulkDeleteResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsBulkRelationshipsUpdate: Bulk update relationships
func PostExternalcontactsBulkRelationshipsUpdate(
	ctx context.Context,
	c *client.Client,
	body *BulkRelationshipsRequest,
) (*BulkRelationshipsResponse, error) {
	path := "/api/v2/externalcontacts/bulk/relationships/update"

	query := url.Values{}
	var out *BulkRelationshipsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsContactJourneySegments: Assign/Unassign up to 10 segments to/from an external contact or, if a segment is already assigned, update the expiry date of the segment assignment. Any unprocessed segment assignments are returned in the body for the client to retry, in the event of a partial success.
func PostExternalcontactsContactJourneySegments(
	ctx context.Context,
	c *client.Client,
	contactId string,
	body *UpdateSegmentAssignmentRequest,
) (*UpdateSegmentAssignmentResponse, error) {
	path := "/api/v2/externalcontacts/contacts/{contactId}/journey/segments"
	path = strings.ReplaceAll(path, "{"+"contactId"+"}", url.PathEscape(fmt.Sprint(contactId)))

	query := url.Values{}
	var out *UpdateSegmentAssignmentResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsContactNotes: Create a note for an external contact
func PostExternalcontactsContactNotes(
	ctx context.Context,
	c *client.Client,
	contactId string,
	body *Note,
) (*Note, error) {
	path := "/api/v2/externalcontacts/contacts/{contactId}/notes"
	path = strings.ReplaceAll(path, "{"+"contactId"+"}", url.PathEscape(fmt.Sprint(contactId)))

	query := url.Values{}
	var out *Note
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsContactPromotion: Promote an observed contact (ephemeral or identified) to a curated contact
func PostExternalcontactsContactPromotion(
	ctx context.Context,
	c *client.Client,
	contactId string,
) (*ExternalContact, error) {
	path := "/api/v2/externalcontacts/contacts/{contactId}/promotion"
	path = strings.ReplaceAll(path, "{"+"contactId"+"}", url.PathEscape(fmt.Sprint(contactId)))

	query := url.Values{}
	var out *ExternalContact
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsContacts: Create an external contact
func PostExternalcontactsContacts(
	ctx context.Context,
	c *client.Client,
	body *ExternalContact,
) (*ExternalContact, error) {
	path := "/api/v2/externalcontacts/contacts"

	query := url.Values{}
	var out *ExternalContact
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostExternalcontactsContactsEnrichOptions struct {
	DryRun *bool
}

// PostExternalcontactsContactsEnrich: Modify or create an External Contact, with powerful behaviors for finding and combining data with pre-existing Contacts.
//
// You may also submit multiple Enrich operations in one request via the Bulk Enrich API at /externalcontacts/bulk/contacts. A 201 response status indicates that a new Contact was created, whereas a 200 status indicates that a Contact was updated or a merge occurred.
func PostExternalcontactsContactsEnrich(
	ctx context.Context,
	c *client.Client,
	body *ContactEnrichRequest,
	opts *PostExternalcontactsContactsEnrichOptions,
) (*ExternalContact, error) {
	path := "/api/v2/externalcontacts/contacts/enrich"

	query := url.Values{}
	if opts != nil {
		if opts.DryRun != nil {
			query.Set("dryRun", fmt.Sprint(*opts.DryRun))
		}
	}
	var out *ExternalContact
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsContactsExports: Create bulk export
func PostExternalcontactsContactsExports(
	ctx context.Context,
	c *client.Client,
	body *ContactsExport,
) (*ContactsExport, error) {
	path := "/api/v2/externalcontacts/contacts/exports"

	query := url.Values{}
	var out *ContactsExport
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsContactsMerge: Merge up to 25 contacts into a new contact record
//
// Merge operation may fail if the resulting mergeset exceeds our default limit of 52. The valueOverride field lets you override any of the Contact fields post-merge. If any Contact field is left null in `valueOverride`, it will be taken from the most recently-modified contact in the merge set. Exception for *phone/*email fields: Conflicting data will be moved to any other available phone/email fields in the merged contact.
func PostExternalcontactsContactsMerge(
	ctx context.Context,
	c *client.Client,
	body *MergeContactsRequest,
) (*ExternalContact, error) {
	path := "/api/v2/externalcontacts/contacts/merge"

	query := url.Values{}
	var out *ExternalContact
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsContactsSchemas: Create a schema
func PostExternalcontactsContactsSchemas(
	ctx context.Context,
	c *client.Client,
	body *DataSchema,
) (*DataSchema, error) {
	path := "/api/v2/externalcontacts/contacts/schemas"

	query := url.Values{}
	var out *DataSchema
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsContactsSearch: Search for external contacts
func PostExternalcontactsContactsSearch(
	ctx context.Context,
	c *client.Client,
	body *ContactSearchRequest,
) (*ContactListing, error) {
	path := "/api/v2/externalcontacts/contacts/search"

	query := url.Values{}
	var out *ContactListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsExternalsources: Create an External Source
func PostExternalcontactsExternalsources(
	ctx context.Context,
	c *client.Client,
	body *ExternalSource,
) (*ExternalSource, error) {
	path := "/api/v2/externalcontacts/externalsources"

	query := url.Values{}
	var out *ExternalSource
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostExternalcontactsIdentifierlookupOptions struct {
	Expand []string
}

// PostExternalcontactsIdentifierlookup: Fetch a contact using an identifier type and value.
//
// NOTE: Deprecated. Please use /api/v2/externalcontacts/identifierlookup/contacts as an alternative endpoint instead. Phone number identifier values must be provided with the country code and a leading '+' symbol. Example: "+1 704 298 4733"
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostExternalcontactsIdentifierlookup(
	ctx context.Context,
	c *client.Client,
	body *ContactIdentifier,
	opts *PostExternalcontactsIdentifierlookupOptions,
) (*ExternalContact, error) {
	path := "/api/v2/externalcontacts/identifierlookup"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *ExternalContact
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostExternalcontactsIdentifierlookupContactsOptions struct {
	Expand []string
}

// PostExternalcontactsIdentifierlookupContacts: Fetch a contact using an identifier type and value.
//
// Phone number identifier values must be provided with the country code and a leading '+' symbol. Example: "+1 704 298 4733"
func PostExternalcontactsIdentifierlookupContacts(
	ctx context.Context,
	c *client.Client,
	body *ContactIdentifier,
	opts *PostExternalcontactsIdentifierlookupContactsOptions,
) (*ExternalContact, error) {
	path := "/api/v2/externalcontacts/identifierlookup/contacts"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *ExternalContact
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostExternalcontactsIdentifierlookupOrganizationsOptions struct {
	Expand []string
}

// PostExternalcontactsIdentifierlookupOrganizations: Fetch an external organization using an identifier type and value.
//
// This endpoint will only accept ExternalId type identifiers.
func PostExternalcontactsIdentifierlookupOrganizations(
	ctx context.Context,
	c *client.Client,
	body *ExternalOrganizationIdentifier,
	opts *PostExternalcontactsIdentifierlookupOrganizationsOptions,
) (*ExternalOrganization, error) {
	path := "/api/v2/externalcontacts/identifierlookup/organizations"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *ExternalOrganization
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsImportCsvJobs: Create CSV import job
func PostExternalcontactsImportCsvJobs(
	ctx context.Context,
	c *client.Client,
	body *CsvJobRequest,
) (*CsvJobResponse, error) {
	path := "/api/v2/externalcontacts/import/csv/jobs"

	query := url.Values{}
	var out *CsvJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsImportCsvSettings: Create settings for CSV import
func PostExternalcontactsImportCsvSettings(
	ctx context.Context,
	c *client.Client,
	body *CsvSettings,
) (*CsvSettings, error) {
	path := "/api/v2/externalcontacts/import/csv/settings"

	query := url.Values{}
	var out *CsvSettings
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsImportCsvUploads: Get url for CSV upload
func PostExternalcontactsImportCsvUploads(
	ctx context.Context,
	c *client.Client,
	body *CsvUploadRequest,
) (*CsvUploadResponse, error) {
	path := "/api/v2/externalcontacts/import/csv/uploads"

	query := url.Values{}
	var out *CsvUploadResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsImportJobs: Create a new job
func PostExternalcontactsImportJobs(
	ctx context.Context,
	c *client.Client,
	body *ContactImportJobRequest,
) (*ContactImportJobResponse, error) {
	path := "/api/v2/externalcontacts/import/jobs"

	query := url.Values{}
	var out *ContactImportJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsImportSettings: Create a new settings
func PostExternalcontactsImportSettings(
	ctx context.Context,
	c *client.Client,
	body *ContactImportSettings,
) (*ContactImportSettings, error) {
	path := "/api/v2/externalcontacts/import/settings"

	query := url.Values{}
	var out *ContactImportSettings
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsMergeContacts: Merge two contacts into a new contact record
//
// Two curated contacts cannot be merged. Refer to the Contact Merging article on the Developer Center for details. Deprecated: This API has been superseded by a new merge API. You are encouraged to instead use /api/v2/externalcontacts/contacts/merge, which supports merging up to 25 Contacts of any type, and overriding specific fields in the resulting Contact.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostExternalcontactsMergeContacts(
	ctx context.Context,
	c *client.Client,
	body *MergeRequest,
) (*ExternalContact, error) {
	path := "/api/v2/externalcontacts/merge/contacts"

	query := url.Values{}
	var out *ExternalContact
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsNotesExports: Create notes export
func PostExternalcontactsNotesExports(
	ctx context.Context,
	c *client.Client,
	body *NotesExport,
) (*NotesExport, error) {
	path := "/api/v2/externalcontacts/notes/exports"

	query := url.Values{}
	var out *NotesExport
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsOrganizationNotes: Create a note for an external organization
func PostExternalcontactsOrganizationNotes(
	ctx context.Context,
	c *client.Client,
	externalOrganizationId string,
	body *Note,
) (*Note, error) {
	path := "/api/v2/externalcontacts/organizations/{externalOrganizationId}/notes"
	path = strings.ReplaceAll(path, "{"+"externalOrganizationId"+"}", url.PathEscape(fmt.Sprint(externalOrganizationId)))

	query := url.Values{}
	var out *Note
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsOrganizations: Create an external organization
func PostExternalcontactsOrganizations(
	ctx context.Context,
	c *client.Client,
	body *ExternalOrganization,
) (*ExternalOrganization, error) {
	path := "/api/v2/externalcontacts/organizations"

	query := url.Values{}
	var out *ExternalOrganization
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostExternalcontactsOrganizationsEnrichOptions struct {
	DryRun *bool
}

// PostExternalcontactsOrganizationsEnrich: Modify or create an External Org, with powerful behaviors for finding and combining data with pre-existing External Orgs.
//
// You may also submit multiple Enrich operations in one request via the Bulk Enrich API at /externalcontacts/bulk/organizations. A 201 response status indicates that a new External Organization was created, whereas a 200 status indicates that an External Organization was updated
func PostExternalcontactsOrganizationsEnrich(
	ctx context.Context,
	c *client.Client,
	body *ExternalOrganizationEnrichRequest,
	opts *PostExternalcontactsOrganizationsEnrichOptions,
) (*ExternalOrganization, error) {
	path := "/api/v2/externalcontacts/organizations/enrich"

	query := url.Values{}
	if opts != nil {
		if opts.DryRun != nil {
			query.Set("dryRun", fmt.Sprint(*opts.DryRun))
		}
	}
	var out *ExternalOrganization
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsOrganizationsExports: Create organizations export
func PostExternalcontactsOrganizationsExports(
	ctx context.Context,
	c *client.Client,
	body *OrganizationsExport,
) (*OrganizationsExport, error) {
	path := "/api/v2/externalcontacts/organizations/exports"

	query := url.Values{}
	var out *OrganizationsExport
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsOrganizationsSchemas: Create a schema
func PostExternalcontactsOrganizationsSchemas(
	ctx context.Context,
	c *client.Client,
	body *DataSchema,
) (*DataSchema, error) {
	path := "/api/v2/externalcontacts/organizations/schemas"

	query := url.Values{}
	var out *DataSchema
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsRelationships: Create a relationship
func PostExternalcontactsRelationships(
	ctx context.Context,
	c *client.Client,
	body *Relationship,
) (*Relationship, error) {
	path := "/api/v2/externalcontacts/relationships"

	query := url.Values{}
	var out *Relationship
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostExternalcontactsRelationshipsExports: Create relationships export
func PostExternalcontactsRelationshipsExports(
	ctx context.Context,
	c *client.Client,
	body *RelationshipsExport,
) (*RelationshipsExport, error) {
	path := "/api/v2/externalcontacts/relationships/exports"

	query := url.Values{}
	var out *RelationshipsExport
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutExternalcontactsContact: Update an external contact
func PutExternalcontactsContact(
	ctx context.Context,
	c *client.Client,
	contactId string,
	body *ExternalContact,
) (*ExternalContact, error) {
	path := "/api/v2/externalcontacts/contacts/{contactId}"
	path = strings.ReplaceAll(path, "{"+"contactId"+"}", url.PathEscape(fmt.Sprint(contactId)))

	query := url.Values{}
	var out *ExternalContact
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutExternalcontactsContactNote: Update a note for an external contact
func PutExternalcontactsContactNote(
	ctx context.Context,
	c *client.Client,
	contactId string,
	noteId string,
	body *Note,
) (*Note, error) {
	path := "/api/v2/externalcontacts/contacts/{contactId}/notes/{noteId}"
	path = strings.ReplaceAll(path, "{"+"contactId"+"}", url.PathEscape(fmt.Sprint(contactId)))
	path = strings.ReplaceAll(path, "{"+"noteId"+"}", url.PathEscape(fmt.Sprint(noteId)))

	query := url.Values{}
	var out *Note
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutExternalcontactsContactsSchema: Update a schema
func PutExternalcontactsContactsSchema(
	ctx context.Context,
	c *client.Client,
	schemaId string,
	body *DataSchema,
) (*DataSchema, error) {
	path := "/api/v2/externalcontacts/contacts/schemas/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *DataSchema
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutExternalcontactsConversation: Associate/disassociate an external contact with a conversation
//
// To associate, supply a value for the externalContactId.  To disassociate, do not include the property at all.
func PutExternalcontactsConversation(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *ConversationAssociation,
) error {
	path := "/api/v2/externalcontacts/conversations/{conversationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PUT", path, query, body, nil)
}

// PutExternalcontactsExternalsource: Update an External Source
func PutExternalcontactsExternalsource(
	ctx context.Context,
	c *client.Client,
	externalSourceId string,
	body *ExternalSource,
) (*ExternalSource, error) {
	path := "/api/v2/externalcontacts/externalsources/{externalSourceId}"
	path = strings.ReplaceAll(path, "{"+"externalSourceId"+"}", url.PathEscape(fmt.Sprint(externalSourceId)))

	query := url.Values{}
	var out *ExternalSource
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutExternalcontactsGraphsClusterscanClusterMerge: Merge a single cluster found by a scan
func PutExternalcontactsGraphsClusterscanClusterMerge(
	ctx context.Context,
	c *client.Client,
	scanId string,
	clusterId string,
) (*Cluster, error) {
	path := "/api/v2/externalcontacts/graphs/clusterscans/{scanId}/clusters/{clusterId}/merge"
	path = strings.ReplaceAll(path, "{"+"scanId"+"}", url.PathEscape(fmt.Sprint(scanId)))
	path = strings.ReplaceAll(path, "{"+"clusterId"+"}", url.PathEscape(fmt.Sprint(clusterId)))

	query := url.Values{}
	var out *Cluster
	if err := c.DoJSON(ctx, "PUT", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutExternalcontactsGraphsSettings: Updates the org-wide settings for ExternalContact graph operations
func PutExternalcontactsGraphsSettings(
	ctx context.Context,
	c *client.Client,
	body *GraphSettings,
) (*GraphSettings, error) {
	path := "/api/v2/externalcontacts/graphs/settings"

	query := url.Values{}
	var out *GraphSettings
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutExternalcontactsImportCsvSetting: Update settings for CSV import
func PutExternalcontactsImportCsvSetting(
	ctx context.Context,
	c *client.Client,
	settingsId string,
	body *CsvSettings,
) (*CsvSettings, error) {
	path := "/api/v2/externalcontacts/import/csv/settings/{settingsId}"
	path = strings.ReplaceAll(path, "{"+"settingsId"+"}", url.PathEscape(fmt.Sprint(settingsId)))

	query := url.Values{}
	var out *CsvSettings
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutExternalcontactsImportJob: Update Job's workflow status
func PutExternalcontactsImportJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
	body *ContactImportJobStatusUpdateRequest,
) (*ContactImportJobStatusUpdateResponse, error) {
	path := "/api/v2/externalcontacts/import/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ContactImportJobStatusUpdateResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutExternalcontactsImportSetting: Update settings
func PutExternalcontactsImportSetting(
	ctx context.Context,
	c *client.Client,
	settingsId string,
	body *ContactImportSettings,
) (*ContactImportSettings, error) {
	path := "/api/v2/externalcontacts/import/settings/{settingsId}"
	path = strings.ReplaceAll(path, "{"+"settingsId"+"}", url.PathEscape(fmt.Sprint(settingsId)))

	query := url.Values{}
	var out *ContactImportSettings
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutExternalcontactsOrganization: Update an external organization
func PutExternalcontactsOrganization(
	ctx context.Context,
	c *client.Client,
	externalOrganizationId string,
	body *ExternalOrganization,
) (*ExternalOrganization, error) {
	path := "/api/v2/externalcontacts/organizations/{externalOrganizationId}"
	path = strings.ReplaceAll(path, "{"+"externalOrganizationId"+"}", url.PathEscape(fmt.Sprint(externalOrganizationId)))

	query := url.Values{}
	var out *ExternalOrganization
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutExternalcontactsOrganizationNote: Update a note for an external organization
func PutExternalcontactsOrganizationNote(
	ctx context.Context,
	c *client.Client,
	externalOrganizationId string,
	noteId string,
	body *Note,
) (*Note, error) {
	path := "/api/v2/externalcontacts/organizations/{externalOrganizationId}/notes/{noteId}"
	path = strings.ReplaceAll(path, "{"+"externalOrganizationId"+"}", url.PathEscape(fmt.Sprint(externalOrganizationId)))
	path = strings.ReplaceAll(path, "{"+"noteId"+"}", url.PathEscape(fmt.Sprint(noteId)))

	query := url.Values{}
	var out *Note
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutExternalcontactsOrganizationTrustorTrustorId: Links a Trustor with an External Organization
func PutExternalcontactsOrganizationTrustorTrustorId(
	ctx context.Context,
	c *client.Client,
	externalOrganizationId string,
	trustorId string,
) (*ExternalOrganizationTrustorLink, error) {
	path := "/api/v2/externalcontacts/organizations/{externalOrganizationId}/trustor/{trustorId}"
	path = strings.ReplaceAll(path, "{"+"externalOrganizationId"+"}", url.PathEscape(fmt.Sprint(externalOrganizationId)))
	path = strings.ReplaceAll(path, "{"+"trustorId"+"}", url.PathEscape(fmt.Sprint(trustorId)))

	query := url.Values{}
	var out *ExternalOrganizationTrustorLink
	if err := c.DoJSON(ctx, "PUT", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutExternalcontactsOrganizationsSchema: Update a schema
func PutExternalcontactsOrganizationsSchema(
	ctx context.Context,
	c *client.Client,
	schemaId string,
	body *DataSchema,
) (*DataSchema, error) {
	path := "/api/v2/externalcontacts/organizations/schemas/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *DataSchema
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutExternalcontactsRelationship: Update a relationship
func PutExternalcontactsRelationship(
	ctx context.Context,
	c *client.Client,
	relationshipId string,
	body *Relationship,
) (*Relationship, error) {
	path := "/api/v2/externalcontacts/relationships/{relationshipId}"
	path = strings.ReplaceAll(path, "{"+"relationshipId"+"}", url.PathEscape(fmt.Sprint(relationshipId)))

	query := url.Values{}
	var out *Relationship
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
