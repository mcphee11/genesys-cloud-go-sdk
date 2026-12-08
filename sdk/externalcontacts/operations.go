package externalcontacts

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteExternalcontactsContact calls the DELETE /api/v2/externalcontacts/contacts/{contactId} endpoint.
// Delete an external contact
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

// DeleteExternalcontactsContactNote calls the DELETE /api/v2/externalcontacts/contacts/{contactId}/notes/{noteId} endpoint.
// Delete a note for an external contact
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

// DeleteExternalcontactsContactsSchema calls the DELETE /api/v2/externalcontacts/contacts/schemas/{schemaId} endpoint.
// Delete a schema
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

// DeleteExternalcontactsExternalsource calls the DELETE /api/v2/externalcontacts/externalsources/{externalSourceId} endpoint.
// Delete an External Source. WARNING: Any records that reference this External Source will not be automatically cleaned up. Those records will still be editable, but their External IDs may not be fully viewable.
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

// DeleteExternalcontactsImportCsvSetting calls the DELETE /api/v2/externalcontacts/import/csv/settings/{settingsId} endpoint.
// Delete settings for CSV import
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

// DeleteExternalcontactsImportSetting calls the DELETE /api/v2/externalcontacts/import/settings/{settingsId} endpoint.
// Delete Settings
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

// DeleteExternalcontactsOrganization calls the DELETE /api/v2/externalcontacts/organizations/{externalOrganizationId} endpoint.
// Delete an external organization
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

// DeleteExternalcontactsOrganizationNote calls the DELETE /api/v2/externalcontacts/organizations/{externalOrganizationId}/notes/{noteId} endpoint.
// Delete a note for an external organization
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

// DeleteExternalcontactsOrganizationTrustor calls the DELETE /api/v2/externalcontacts/organizations/{externalOrganizationId}/trustor endpoint.
// Unlink the Trustor for this External Organization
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

// DeleteExternalcontactsRelationship calls the DELETE /api/v2/externalcontacts/relationships/{relationshipId} endpoint.
// Delete a relationship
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

// GetExternalcontactsContact calls the GET /api/v2/externalcontacts/contacts/{contactId} endpoint.
// Fetch an external contact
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

// GetExternalcontactsContactIdentifiers calls the GET /api/v2/externalcontacts/contacts/{contactId}/identifiers endpoint.
// List the identifiers for a contact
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

// GetExternalcontactsContactJourneySegments calls the GET /api/v2/externalcontacts/contacts/{contactId}/journey/segments endpoint.
// Retrieve segment assignments by external contact ID.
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

// GetExternalcontactsContactJourneySessions calls the GET /api/v2/externalcontacts/contacts/{contactId}/journey/sessions endpoint.
// Retrieve all sessions for a given external contact.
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

// GetExternalcontactsContactNote calls the GET /api/v2/externalcontacts/contacts/{contactId}/notes/{noteId} endpoint.
// Fetch a note for an external contact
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

// GetExternalcontactsContactNotes calls the GET /api/v2/externalcontacts/contacts/{contactId}/notes endpoint.
// List notes for an external contact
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

// GetExternalcontactsContactNotesAllPages fetches all pages from GetExternalcontactsContactNotes and concatenates Entities into a single *NoteListing.
func GetExternalcontactsContactNotesAllPages(
	ctx context.Context,
	c *client.Client,
	contactId string,
	opts *GetExternalcontactsContactNotesOptions,
) (*NoteListing, error) {
	var reqOpts GetExternalcontactsContactNotesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetExternalcontactsContactNotes(
		ctx,
		c,
		contactId,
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

		nextPage, err := GetExternalcontactsContactNotes(
			ctx,
			c,
			contactId,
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

type GetExternalcontactsContactUnresolvedOptions struct {
	Expand []string
}

// GetExternalcontactsContactUnresolved calls the GET /api/v2/externalcontacts/contacts/{contactId}/unresolved endpoint.
// Fetch an unresolved external contact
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

// GetExternalcontactsContacts calls the GET /api/v2/externalcontacts/contacts endpoint.
// Search for external contacts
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

// GetExternalcontactsContactsAllPages fetches all pages from GetExternalcontactsContacts and concatenates Entities into a single *ContactListing.
func GetExternalcontactsContactsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsContactsOptions,
) (*ContactListing, error) {
	var reqOpts GetExternalcontactsContactsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetExternalcontactsContacts(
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

		nextPage, err := GetExternalcontactsContacts(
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

// GetExternalcontactsContactsExport calls the GET /api/v2/externalcontacts/contacts/exports/{exportId} endpoint.
// Get export for exportId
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

// GetExternalcontactsContactsExports calls the GET /api/v2/externalcontacts/contacts/exports endpoint.
// List contact exports for organization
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

// GetExternalcontactsContactsSchema calls the GET /api/v2/externalcontacts/contacts/schemas/{schemaId} endpoint.
// Get a schema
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

// GetExternalcontactsContactsSchemaVersion calls the GET /api/v2/externalcontacts/contacts/schemas/{schemaId}/versions/{versionId} endpoint.
// Get a specific version of a schema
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

// GetExternalcontactsContactsSchemaVersions calls the GET /api/v2/externalcontacts/contacts/schemas/{schemaId}/versions endpoint.
// Get all versions of an external contact's schema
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

// GetExternalcontactsContactsSchemas calls the GET /api/v2/externalcontacts/contacts/schemas endpoint.
// Get a list of schemas.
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

// GetExternalcontactsContactsSchemasCoretype calls the GET /api/v2/externalcontacts/contacts/schemas/coretypes/{coreTypeName} endpoint.
// Get a specific named core type.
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

// GetExternalcontactsContactsSchemasCoretypes calls the GET /api/v2/externalcontacts/contacts/schemas/coretypes endpoint.
// Get the core types from which all schemas are built.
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

// GetExternalcontactsContactsSchemasLimits calls the GET /api/v2/externalcontacts/contacts/schemas/limits endpoint.
// Get quantitative limits on schemas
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

// GetExternalcontactsExternalsource calls the GET /api/v2/externalcontacts/externalsources/{externalSourceId} endpoint.
// Fetch an External Source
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

// GetExternalcontactsExternalsources calls the GET /api/v2/externalcontacts/externalsources endpoint.
// Fetch a list of External Sources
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

// GetExternalcontactsGraphsClusterscan calls the GET /api/v2/externalcontacts/graphs/clusterscans/{scanId} endpoint.
// Returns a single cluster scan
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

// GetExternalcontactsGraphsClusterscanCluster calls the GET /api/v2/externalcontacts/graphs/clusterscans/{scanId}/clusters/{clusterId} endpoint.
// Returns a single cluster found by a scan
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

// GetExternalcontactsGraphsClusterscanClusters calls the GET /api/v2/externalcontacts/graphs/clusterscans/{scanId}/clusters endpoint.
// Returns a list of clusters found by a scan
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

// GetExternalcontactsGraphsClusterscanStatistics calls the GET /api/v2/externalcontacts/graphs/clusterscans/{scanId}/statistics endpoint.
// Returns the statistics about a single cluster scan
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

// GetExternalcontactsGraphsClusterscans calls the GET /api/v2/externalcontacts/graphs/clusterscans endpoint.
// Returns a list of cluster scans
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

// GetExternalcontactsGraphsClusterscansLatest calls the GET /api/v2/externalcontacts/graphs/clusterscans/latest endpoint.
// Returns the latest cluster scan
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

// GetExternalcontactsGraphsClusterscansLatestStatistics calls the GET /api/v2/externalcontacts/graphs/clusterscans/latest/statistics endpoint.
// Returns the statistics about the latest cluster scan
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

// GetExternalcontactsGraphsSettings calls the GET /api/v2/externalcontacts/graphs/settings endpoint.
// Returns the org-wide settings for ExternalContact graph operations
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

// GetExternalcontactsImportCsvSetting calls the GET /api/v2/externalcontacts/import/csv/settings/{settingsId} endpoint.
// Get settings for CSV import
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

// GetExternalcontactsImportCsvSettings calls the GET /api/v2/externalcontacts/import/csv/settings endpoint.
// Retrieve all settings for organization filtered by externalSettingsId if provided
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

// GetExternalcontactsImportCsvUploadDetails calls the GET /api/v2/externalcontacts/import/csv/uploads/{uploadId}/details endpoint.
// Get details for CSV upload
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

// GetExternalcontactsImportCsvUploadPreview calls the GET /api/v2/externalcontacts/import/csv/uploads/{uploadId}/preview endpoint.
// Get preview for CSV upload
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

// GetExternalcontactsImportJob calls the GET /api/v2/externalcontacts/import/jobs/{jobId} endpoint.
// Get job based on id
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

// GetExternalcontactsImportJobs calls the GET /api/v2/externalcontacts/import/jobs endpoint.
// List jobs for organization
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

// GetExternalcontactsImportSetting calls the GET /api/v2/externalcontacts/import/settings/{settingsId} endpoint.
// Get setting based on id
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

// GetExternalcontactsImportSettings calls the GET /api/v2/externalcontacts/import/settings endpoint.
// List settings for organization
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

// GetExternalcontactsNotesExport calls the GET /api/v2/externalcontacts/notes/exports/{exportId} endpoint.
// Get notes export for exportId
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

// GetExternalcontactsNotesExports calls the GET /api/v2/externalcontacts/notes/exports endpoint.
// List note exports for organization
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

// GetExternalcontactsOrganization calls the GET /api/v2/externalcontacts/organizations/{externalOrganizationId} endpoint.
// Fetch an external organization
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

// GetExternalcontactsOrganizationContacts calls the GET /api/v2/externalcontacts/organizations/{externalOrganizationId}/contacts endpoint.
// Search for external contacts in an external organization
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

// GetExternalcontactsOrganizationContactsAllPages fetches all pages from GetExternalcontactsOrganizationContacts and concatenates Entities into a single *ContactListing.
func GetExternalcontactsOrganizationContactsAllPages(
	ctx context.Context,
	c *client.Client,
	externalOrganizationId string,
	opts *GetExternalcontactsOrganizationContactsOptions,
) (*ContactListing, error) {
	var reqOpts GetExternalcontactsOrganizationContactsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetExternalcontactsOrganizationContacts(
		ctx,
		c,
		externalOrganizationId,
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

		nextPage, err := GetExternalcontactsOrganizationContacts(
			ctx,
			c,
			externalOrganizationId,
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

// GetExternalcontactsOrganizationIdentifiers calls the GET /api/v2/externalcontacts/organizations/{externalOrganizationId}/identifiers endpoint.
// List the identifiers for an external organization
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

// GetExternalcontactsOrganizationNote calls the GET /api/v2/externalcontacts/organizations/{externalOrganizationId}/notes/{noteId} endpoint.
// Fetch a note for an external organization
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

// GetExternalcontactsOrganizationNotes calls the GET /api/v2/externalcontacts/organizations/{externalOrganizationId}/notes endpoint.
// List notes for an external organization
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

// GetExternalcontactsOrganizationNotesAllPages fetches all pages from GetExternalcontactsOrganizationNotes and concatenates Entities into a single *NoteListing.
func GetExternalcontactsOrganizationNotesAllPages(
	ctx context.Context,
	c *client.Client,
	externalOrganizationId string,
	opts *GetExternalcontactsOrganizationNotesOptions,
) (*NoteListing, error) {
	var reqOpts GetExternalcontactsOrganizationNotesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetExternalcontactsOrganizationNotes(
		ctx,
		c,
		externalOrganizationId,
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

		nextPage, err := GetExternalcontactsOrganizationNotes(
			ctx,
			c,
			externalOrganizationId,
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

type GetExternalcontactsOrganizationRelationshipsOptions struct {
	PageSize   *int
	PageNumber *int
	Expand     []string
	SortOrder  *string
}

// GetExternalcontactsOrganizationRelationships calls the GET /api/v2/externalcontacts/organizations/{externalOrganizationId}/relationships endpoint.
// Fetch a relationship for an external organization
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

// GetExternalcontactsOrganizationRelationshipsAllPages fetches all pages from GetExternalcontactsOrganizationRelationships and concatenates Entities into a single *RelationshipListing.
func GetExternalcontactsOrganizationRelationshipsAllPages(
	ctx context.Context,
	c *client.Client,
	externalOrganizationId string,
	opts *GetExternalcontactsOrganizationRelationshipsOptions,
) (*RelationshipListing, error) {
	var reqOpts GetExternalcontactsOrganizationRelationshipsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetExternalcontactsOrganizationRelationships(
		ctx,
		c,
		externalOrganizationId,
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

		nextPage, err := GetExternalcontactsOrganizationRelationships(
			ctx,
			c,
			externalOrganizationId,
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

// GetExternalcontactsOrganizations calls the GET /api/v2/externalcontacts/organizations endpoint.
// Search for external organizations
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

// GetExternalcontactsOrganizationsAllPages fetches all pages from GetExternalcontactsOrganizations and concatenates Entities into a single *ExternalOrganizationListing.
func GetExternalcontactsOrganizationsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetExternalcontactsOrganizationsOptions,
) (*ExternalOrganizationListing, error) {
	var reqOpts GetExternalcontactsOrganizationsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetExternalcontactsOrganizations(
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

		nextPage, err := GetExternalcontactsOrganizations(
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

// GetExternalcontactsOrganizationsExport calls the GET /api/v2/externalcontacts/organizations/exports/{exportId} endpoint.
// Get organizations export for exportId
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

// GetExternalcontactsOrganizationsExports calls the GET /api/v2/externalcontacts/organizations/exports endpoint.
// List organization exports for organization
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

// GetExternalcontactsOrganizationsSchema calls the GET /api/v2/externalcontacts/organizations/schemas/{schemaId} endpoint.
// Get a schema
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

// GetExternalcontactsOrganizationsSchemaVersion calls the GET /api/v2/externalcontacts/organizations/schemas/{schemaId}/versions/{versionId} endpoint.
// Get a specific version of a schema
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

// GetExternalcontactsOrganizationsSchemaVersions calls the GET /api/v2/externalcontacts/organizations/schemas/{schemaId}/versions endpoint.
// Get all versions of an external organization's schema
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

// GetExternalcontactsOrganizationsSchemas calls the GET /api/v2/externalcontacts/organizations/schemas endpoint.
// Get a list of schemas.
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

// GetExternalcontactsOrganizationsSchemasCoretype calls the GET /api/v2/externalcontacts/organizations/schemas/coretypes/{coreTypeName} endpoint.
// Get a specific named core type.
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

// GetExternalcontactsOrganizationsSchemasCoretypes calls the GET /api/v2/externalcontacts/organizations/schemas/coretypes endpoint.
// Get the core types from which all schemas are built.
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

// GetExternalcontactsOrganizationsSchemasLimits calls the GET /api/v2/externalcontacts/organizations/schemas/limits endpoint.
// Get quantitative limits on schemas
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

// GetExternalcontactsRelationship calls the GET /api/v2/externalcontacts/relationships/{relationshipId} endpoint.
// Fetch a relationship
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

// GetExternalcontactsRelationshipsExport calls the GET /api/v2/externalcontacts/relationships/exports/{exportId} endpoint.
// Get relationships export for exportId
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

// GetExternalcontactsRelationshipsExports calls the GET /api/v2/externalcontacts/relationships/exports endpoint.
// List relationship exports for organization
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

// GetExternalcontactsReversewhitepageslookup calls the GET /api/v2/externalcontacts/reversewhitepageslookup endpoint.
// Look up contacts based on an attribute. Maximum of 25 values returned.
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

// GetExternalcontactsScanContacts calls the GET /api/v2/externalcontacts/scan/contacts endpoint.
// Scan for external contacts using paging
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

// GetExternalcontactsScanContactsDivisionviewsAll calls the GET /api/v2/externalcontacts/scan/contacts/divisionviews/all endpoint.
// Scan for external contacts using paging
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

// GetExternalcontactsScanNotes calls the GET /api/v2/externalcontacts/scan/notes endpoint.
// Scan for notes using paging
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

// GetExternalcontactsScanNotesDivisionviewsAll calls the GET /api/v2/externalcontacts/scan/notes/divisionviews/all endpoint.
// Scan for notes using paging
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

// GetExternalcontactsScanOrganizations calls the GET /api/v2/externalcontacts/scan/organizations endpoint.
// Scan for external organizations using paging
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

// GetExternalcontactsScanOrganizationsDivisionviewsAll calls the GET /api/v2/externalcontacts/scan/organizations/divisionviews/all endpoint.
// Scan for external organizations using paging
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

// GetExternalcontactsScanRelationships calls the GET /api/v2/externalcontacts/scan/relationships endpoint.
// Scan for relationships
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

// GetExternalcontactsScanRelationshipsDivisionviewsAll calls the GET /api/v2/externalcontacts/scan/relationships/divisionviews/all endpoint.
// Scan for relationships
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

// PatchExternalcontactsContact calls the PATCH /api/v2/externalcontacts/contacts/{contactId} endpoint.
// Update specific fields of an external contact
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

// PatchExternalcontactsContactIdentifiers calls the PATCH /api/v2/externalcontacts/contacts/{contactId}/identifiers endpoint.
// Claim or release identifiers for a contact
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

// PatchExternalcontactsContactNote calls the PATCH /api/v2/externalcontacts/contacts/{contactId}/notes/{noteId} endpoint.
// Update a Contact Note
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

// PatchExternalcontactsOrganization calls the PATCH /api/v2/externalcontacts/organizations/{externalOrganizationId} endpoint.
// Update specific fields of an external organization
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

// PatchExternalcontactsOrganizationIdentifiers calls the PATCH /api/v2/externalcontacts/organizations/{externalOrganizationId}/identifiers endpoint.
// Claim or release identifiers for an external organization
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

// PatchExternalcontactsOrganizationNote calls the PATCH /api/v2/externalcontacts/organizations/{externalOrganizationId}/notes/{noteId} endpoint.
// Update an External Organization Note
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

// PatchExternalcontactsRelationship calls the PATCH /api/v2/externalcontacts/relationships/{relationshipId} endpoint.
// Update specific fields of a relationship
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

// PostExternalcontactsBulkContacts calls the POST /api/v2/externalcontacts/bulk/contacts endpoint.
// Bulk fetch contacts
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

// PostExternalcontactsBulkContactsAdd calls the POST /api/v2/externalcontacts/bulk/contacts/add endpoint.
// Bulk add contacts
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

// PostExternalcontactsBulkContactsDivisionviews calls the POST /api/v2/externalcontacts/bulk/contacts/divisionviews endpoint.
// Bulk fetch contacts across divisions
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

// PostExternalcontactsBulkContactsEnrich calls the POST /api/v2/externalcontacts/bulk/contacts/enrich endpoint.
// Bulk Enrich Contacts - Run up to 10 Enrich operations per request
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

// PostExternalcontactsBulkContactsRemove calls the POST /api/v2/externalcontacts/bulk/contacts/remove endpoint.
// Bulk remove contacts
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

// PostExternalcontactsBulkContactsUnresolved calls the POST /api/v2/externalcontacts/bulk/contacts/unresolved endpoint.
// Bulk fetch unresolved ancestor contacts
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

// PostExternalcontactsBulkContactsUpdate calls the POST /api/v2/externalcontacts/bulk/contacts/update endpoint.
// Bulk update contacts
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

// PostExternalcontactsBulkNotes calls the POST /api/v2/externalcontacts/bulk/notes endpoint.
// Bulk fetch notes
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

// PostExternalcontactsBulkNotesAdd calls the POST /api/v2/externalcontacts/bulk/notes/add endpoint.
// Bulk add notes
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

// PostExternalcontactsBulkNotesRemove calls the POST /api/v2/externalcontacts/bulk/notes/remove endpoint.
// Bulk remove notes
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

// PostExternalcontactsBulkNotesUpdate calls the POST /api/v2/externalcontacts/bulk/notes/update endpoint.
// Bulk update notes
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

// PostExternalcontactsBulkOrganizations calls the POST /api/v2/externalcontacts/bulk/organizations endpoint.
// Bulk fetch organizations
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

// PostExternalcontactsBulkOrganizationsAdd calls the POST /api/v2/externalcontacts/bulk/organizations/add endpoint.
// Bulk add organizations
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

// PostExternalcontactsBulkOrganizationsDivisionviews calls the POST /api/v2/externalcontacts/bulk/organizations/divisionviews endpoint.
// Bulk fetch organizations across divisions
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

// PostExternalcontactsBulkOrganizationsEnrich calls the POST /api/v2/externalcontacts/bulk/organizations/enrich endpoint.
// Bulk enrich external organizations - Run up to 10 Enrich operations per request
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

// PostExternalcontactsBulkOrganizationsRemove calls the POST /api/v2/externalcontacts/bulk/organizations/remove endpoint.
// Bulk remove organizations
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

// PostExternalcontactsBulkOrganizationsUpdate calls the POST /api/v2/externalcontacts/bulk/organizations/update endpoint.
// Bulk update organizations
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

// PostExternalcontactsBulkRelationships calls the POST /api/v2/externalcontacts/bulk/relationships endpoint.
// Bulk fetch relationships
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

// PostExternalcontactsBulkRelationshipsAdd calls the POST /api/v2/externalcontacts/bulk/relationships/add endpoint.
// Bulk add relationships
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

// PostExternalcontactsBulkRelationshipsRemove calls the POST /api/v2/externalcontacts/bulk/relationships/remove endpoint.
// Bulk remove relationships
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

// PostExternalcontactsBulkRelationshipsUpdate calls the POST /api/v2/externalcontacts/bulk/relationships/update endpoint.
// Bulk update relationships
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

// PostExternalcontactsContactJourneySegments calls the POST /api/v2/externalcontacts/contacts/{contactId}/journey/segments endpoint.
// Assign/Unassign up to 10 segments to/from an external contact or, if a segment is already assigned, update the expiry date of the segment assignment. Any unprocessed segment assignments are returned in the body for the client to retry, in the event of a partial success.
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

// PostExternalcontactsContactNotes calls the POST /api/v2/externalcontacts/contacts/{contactId}/notes endpoint.
// Create a note for an external contact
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

// PostExternalcontactsContactPromotion calls the POST /api/v2/externalcontacts/contacts/{contactId}/promotion endpoint.
// Promote an observed contact (ephemeral or identified) to a curated contact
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

// PostExternalcontactsContacts calls the POST /api/v2/externalcontacts/contacts endpoint.
// Create an external contact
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

// PostExternalcontactsContactsEnrich calls the POST /api/v2/externalcontacts/contacts/enrich endpoint.
// Modify or create an External Contact, with powerful behaviors for finding and combining data with pre-existing Contacts.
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

// PostExternalcontactsContactsExports calls the POST /api/v2/externalcontacts/contacts/exports endpoint.
// Create bulk export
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

// PostExternalcontactsContactsMerge calls the POST /api/v2/externalcontacts/contacts/merge endpoint.
// Merge up to 25 contacts into a new contact record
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

// PostExternalcontactsContactsSchemas calls the POST /api/v2/externalcontacts/contacts/schemas endpoint.
// Create a schema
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

// PostExternalcontactsContactsSearch calls the POST /api/v2/externalcontacts/contacts/search endpoint.
// Search for external contacts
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

// PostExternalcontactsExternalsources calls the POST /api/v2/externalcontacts/externalsources endpoint.
// Create an External Source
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

// PostExternalcontactsIdentifierlookup calls the POST /api/v2/externalcontacts/identifierlookup endpoint.
// Fetch a contact using an identifier type and value.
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

// PostExternalcontactsIdentifierlookupContacts calls the POST /api/v2/externalcontacts/identifierlookup/contacts endpoint.
// Fetch a contact using an identifier type and value.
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

// PostExternalcontactsIdentifierlookupOrganizations calls the POST /api/v2/externalcontacts/identifierlookup/organizations endpoint.
// Fetch an external organization using an identifier type and value.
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

// PostExternalcontactsImportCsvJobs calls the POST /api/v2/externalcontacts/import/csv/jobs endpoint.
// Create CSV import job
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

// PostExternalcontactsImportCsvSettings calls the POST /api/v2/externalcontacts/import/csv/settings endpoint.
// Create settings for CSV import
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

// PostExternalcontactsImportCsvUploads calls the POST /api/v2/externalcontacts/import/csv/uploads endpoint.
// Get url for CSV upload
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

// PostExternalcontactsImportJobs calls the POST /api/v2/externalcontacts/import/jobs endpoint.
// Create a new job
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

// PostExternalcontactsImportSettings calls the POST /api/v2/externalcontacts/import/settings endpoint.
// Create a new settings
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

// PostExternalcontactsMergeContacts calls the POST /api/v2/externalcontacts/merge/contacts endpoint.
// Merge two contacts into a new contact record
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

// PostExternalcontactsNotesExports calls the POST /api/v2/externalcontacts/notes/exports endpoint.
// Create notes export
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

// PostExternalcontactsOrganizationNotes calls the POST /api/v2/externalcontacts/organizations/{externalOrganizationId}/notes endpoint.
// Create a note for an external organization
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

// PostExternalcontactsOrganizations calls the POST /api/v2/externalcontacts/organizations endpoint.
// Create an external organization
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

// PostExternalcontactsOrganizationsEnrich calls the POST /api/v2/externalcontacts/organizations/enrich endpoint.
// Modify or create an External Org, with powerful behaviors for finding and combining data with pre-existing External Orgs.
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

// PostExternalcontactsOrganizationsExports calls the POST /api/v2/externalcontacts/organizations/exports endpoint.
// Create organizations export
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

// PostExternalcontactsOrganizationsSchemas calls the POST /api/v2/externalcontacts/organizations/schemas endpoint.
// Create a schema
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

// PostExternalcontactsRelationships calls the POST /api/v2/externalcontacts/relationships endpoint.
// Create a relationship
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

// PostExternalcontactsRelationshipsExports calls the POST /api/v2/externalcontacts/relationships/exports endpoint.
// Create relationships export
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

// PutExternalcontactsContact calls the PUT /api/v2/externalcontacts/contacts/{contactId} endpoint.
// Update an external contact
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

// PutExternalcontactsContactNote calls the PUT /api/v2/externalcontacts/contacts/{contactId}/notes/{noteId} endpoint.
// Update a note for an external contact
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

// PutExternalcontactsContactsSchema calls the PUT /api/v2/externalcontacts/contacts/schemas/{schemaId} endpoint.
// Update a schema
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

// PutExternalcontactsConversation calls the PUT /api/v2/externalcontacts/conversations/{conversationId} endpoint.
// Associate/disassociate an external contact with a conversation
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

// PutExternalcontactsExternalsource calls the PUT /api/v2/externalcontacts/externalsources/{externalSourceId} endpoint.
// Update an External Source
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

// PutExternalcontactsGraphsClusterscanClusterMerge calls the PUT /api/v2/externalcontacts/graphs/clusterscans/{scanId}/clusters/{clusterId}/merge endpoint.
// Merge a single cluster found by a scan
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

// PutExternalcontactsGraphsSettings calls the PUT /api/v2/externalcontacts/graphs/settings endpoint.
// Updates the org-wide settings for ExternalContact graph operations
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

// PutExternalcontactsImportCsvSetting calls the PUT /api/v2/externalcontacts/import/csv/settings/{settingsId} endpoint.
// Update settings for CSV import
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

// PutExternalcontactsImportJob calls the PUT /api/v2/externalcontacts/import/jobs/{jobId} endpoint.
// Update Job's workflow status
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

// PutExternalcontactsImportSetting calls the PUT /api/v2/externalcontacts/import/settings/{settingsId} endpoint.
// Update settings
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

// PutExternalcontactsOrganization calls the PUT /api/v2/externalcontacts/organizations/{externalOrganizationId} endpoint.
// Update an external organization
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

// PutExternalcontactsOrganizationNote calls the PUT /api/v2/externalcontacts/organizations/{externalOrganizationId}/notes/{noteId} endpoint.
// Update a note for an external organization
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

// PutExternalcontactsOrganizationTrustorTrustorId calls the PUT /api/v2/externalcontacts/organizations/{externalOrganizationId}/trustor/{trustorId} endpoint.
// Links a Trustor with an External Organization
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

// PutExternalcontactsOrganizationsSchema calls the PUT /api/v2/externalcontacts/organizations/schemas/{schemaId} endpoint.
// Update a schema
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

// PutExternalcontactsRelationship calls the PUT /api/v2/externalcontacts/relationships/{relationshipId} endpoint.
// Update a relationship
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
