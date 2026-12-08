package contentmanagement

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

type DeleteContentmanagementDocumentOptions struct {
	Override *bool
}

// DeleteContentmanagementDocument calls the DELETE /api/v2/contentmanagement/documents/{documentId} endpoint.
// Delete a document.
func DeleteContentmanagementDocument(
	ctx context.Context,
	c *client.Client,
	documentId string,
	opts *DeleteContentmanagementDocumentOptions,
) error {
	path := "/api/v2/contentmanagement/documents/{documentId}"
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	if opts != nil {
		if opts.Override != nil {
			query.Set("override", fmt.Sprint(*opts.Override))
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteContentmanagementShare calls the DELETE /api/v2/contentmanagement/shares/{shareId} endpoint.
// Deletes an existing share.
//
// This revokes sharing rights specified in the share record
func DeleteContentmanagementShare(
	ctx context.Context,
	c *client.Client,
	shareId string,
) error {
	path := "/api/v2/contentmanagement/shares/{shareId}"
	path = strings.ReplaceAll(path, "{"+"shareId"+"}", url.PathEscape(fmt.Sprint(shareId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteContentmanagementStatusStatusId calls the DELETE /api/v2/contentmanagement/status/{statusId} endpoint.
// Cancel the command for this status
func DeleteContentmanagementStatusStatusId(
	ctx context.Context,
	c *client.Client,
	statusId string,
) error {
	path := "/api/v2/contentmanagement/status/{statusId}"
	path = strings.ReplaceAll(path, "{"+"statusId"+"}", url.PathEscape(fmt.Sprint(statusId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type DeleteContentmanagementWorkspaceOptions struct {
	MoveChildrenToWorkspaceId *string
}

// DeleteContentmanagementWorkspace calls the DELETE /api/v2/contentmanagement/workspaces/{workspaceId} endpoint.
// Delete a workspace
func DeleteContentmanagementWorkspace(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	opts *DeleteContentmanagementWorkspaceOptions,
) error {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))

	query := url.Values{}
	if opts != nil {
		if opts.MoveChildrenToWorkspaceId != nil {
			query.Set("moveChildrenToWorkspaceId", *opts.MoveChildrenToWorkspaceId)
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteContentmanagementWorkspaceMember calls the DELETE /api/v2/contentmanagement/workspaces/{workspaceId}/members/{memberId} endpoint.
// Delete a member from a workspace
func DeleteContentmanagementWorkspaceMember(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	memberId string,
) error {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}/members/{memberId}"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))
	path = strings.ReplaceAll(path, "{"+"memberId"+"}", url.PathEscape(fmt.Sprint(memberId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteContentmanagementWorkspaceTagvalue calls the DELETE /api/v2/contentmanagement/workspaces/{workspaceId}/tagvalues/{tagId} endpoint.
// Delete workspace tag
//
// Delete a tag from a workspace. Will remove this tag from all documents.
func DeleteContentmanagementWorkspaceTagvalue(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	tagId string,
) error {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}/tagvalues/{tagId}"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))
	path = strings.ReplaceAll(path, "{"+"tagId"+"}", url.PathEscape(fmt.Sprint(tagId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type GetContentmanagementDocumentOptions struct {
	Expand []string
}

// GetContentmanagementDocument calls the GET /api/v2/contentmanagement/documents/{documentId} endpoint.
// Get a document.
func GetContentmanagementDocument(
	ctx context.Context,
	c *client.Client,
	documentId string,
	opts *GetContentmanagementDocumentOptions,
) (*Document, error) {
	path := "/api/v2/contentmanagement/documents/{documentId}"
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *Document
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetContentmanagementDocumentContentOptions struct {
	Disposition *string
	ContentType *string
}

// GetContentmanagementDocumentContent calls the GET /api/v2/contentmanagement/documents/{documentId}/content endpoint.
// Download a document.
func GetContentmanagementDocumentContent(
	ctx context.Context,
	c *client.Client,
	documentId string,
	opts *GetContentmanagementDocumentContentOptions,
) (*DownloadResponse, error) {
	path := "/api/v2/contentmanagement/documents/{documentId}/content"
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	if opts != nil {
		if opts.Disposition != nil {
			query.Set("disposition", *opts.Disposition)
		}
		if opts.ContentType != nil {
			query.Set("contentType", *opts.ContentType)
		}
	}
	var out *DownloadResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetContentmanagementDocumentsOptions struct {
	Name       *string
	Expand     []string
	PageSize   *int
	PageNumber *int
	SortBy     *string
	SortOrder  *string
}

// GetContentmanagementDocuments calls the GET /api/v2/contentmanagement/documents endpoint.
// Get a list of documents.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetContentmanagementDocuments(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	opts *GetContentmanagementDocumentsOptions,
) (*DocumentEntityListing, error) {
	path := "/api/v2/contentmanagement/documents"

	query := url.Values{}
	if workspaceId != "" {
		query.Set("workspaceId", workspaceId)
	}
	if opts != nil {
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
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
	}
	var out *DocumentEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementDocumentsAllPages fetches all pages from GetContentmanagementDocuments and concatenates Entities into a single *DocumentEntityListing.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetContentmanagementDocumentsAllPages(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	opts *GetContentmanagementDocumentsOptions,
) (*DocumentEntityListing, error) {
	var reqOpts GetContentmanagementDocumentsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetContentmanagementDocuments(
		ctx,
		c,
		workspaceId,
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

		nextPage, err := GetContentmanagementDocuments(
			ctx,
			c,
			workspaceId,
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

type GetContentmanagementQueryOptions struct {
	PageSize   *int
	PageNumber *int
	SortBy     *string
	SortOrder  *string
	Expand     []string
}

// GetContentmanagementQuery calls the GET /api/v2/contentmanagement/query endpoint.
// Query content
func GetContentmanagementQuery(
	ctx context.Context,
	c *client.Client,
	queryPhrase string,
	opts *GetContentmanagementQueryOptions,
) (*QueryResults, error) {
	path := "/api/v2/contentmanagement/query"

	query := url.Values{}
	if queryPhrase != "" {
		query.Set("queryPhrase", queryPhrase)
	}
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
	}
	var out *QueryResults
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementSecurityprofile calls the GET /api/v2/contentmanagement/securityprofiles/{securityProfileId} endpoint.
// Get a Security Profile
func GetContentmanagementSecurityprofile(
	ctx context.Context,
	c *client.Client,
	securityProfileId string,
) (*SecurityProfile, error) {
	path := "/api/v2/contentmanagement/securityprofiles/{securityProfileId}"
	path = strings.ReplaceAll(path, "{"+"securityProfileId"+"}", url.PathEscape(fmt.Sprint(securityProfileId)))

	query := url.Values{}
	var out *SecurityProfile
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementSecurityprofiles calls the GET /api/v2/contentmanagement/securityprofiles endpoint.
// Get a List of Security Profiles
func GetContentmanagementSecurityprofiles(
	ctx context.Context,
	c *client.Client,
) (*SecurityProfileEntityListing, error) {
	path := "/api/v2/contentmanagement/securityprofiles"

	query := url.Values{}
	var out *SecurityProfileEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetContentmanagementShareOptions struct {
	Expand []string
}

// GetContentmanagementShare calls the GET /api/v2/contentmanagement/shares/{shareId} endpoint.
// Retrieve details about an existing share.
func GetContentmanagementShare(
	ctx context.Context,
	c *client.Client,
	shareId string,
	opts *GetContentmanagementShareOptions,
) (*Share, error) {
	path := "/api/v2/contentmanagement/shares/{shareId}"
	path = strings.ReplaceAll(path, "{"+"shareId"+"}", url.PathEscape(fmt.Sprint(shareId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *Share
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetContentmanagementSharedSharedIdOptions struct {
	Disposition *string
	ContentType *string
	Expand      *string
}

// GetContentmanagementSharedSharedId calls the GET /api/v2/contentmanagement/shared/{sharedId} endpoint.
// Get shared documents. Securely download a shared document.
//
// This method requires the download sharing URI obtained in the get document response (downloadSharingUri). Documents may be shared between users in the same workspace. Documents may also be shared between any user by creating a content management share.
func GetContentmanagementSharedSharedId(
	ctx context.Context,
	c *client.Client,
	sharedId string,
	opts *GetContentmanagementSharedSharedIdOptions,
) (*SharedResponse, error) {
	path := "/api/v2/contentmanagement/shared/{sharedId}"
	path = strings.ReplaceAll(path, "{"+"sharedId"+"}", url.PathEscape(fmt.Sprint(sharedId)))

	query := url.Values{}
	if opts != nil {
		if opts.Disposition != nil {
			query.Set("disposition", *opts.Disposition)
		}
		if opts.ContentType != nil {
			query.Set("contentType", *opts.ContentType)
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *SharedResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetContentmanagementSharesOptions struct {
	EntityId   *string
	Expand     []string
	PageSize   *int
	PageNumber *int
}

// GetContentmanagementShares calls the GET /api/v2/contentmanagement/shares endpoint.
// Gets a list of shares.  You must specify at least one filter (e.g. entityId).
//
// Failing to specify a filter will return 400.
func GetContentmanagementShares(
	ctx context.Context,
	c *client.Client,
	opts *GetContentmanagementSharesOptions,
) (*ShareEntityListing, error) {
	path := "/api/v2/contentmanagement/shares"

	query := url.Values{}
	if opts != nil {
		if opts.EntityId != nil {
			query.Set("entityId", *opts.EntityId)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *ShareEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementSharesAllPages fetches all pages from GetContentmanagementShares and concatenates Entities into a single *ShareEntityListing.
func GetContentmanagementSharesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetContentmanagementSharesOptions,
) (*ShareEntityListing, error) {
	var reqOpts GetContentmanagementSharesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetContentmanagementShares(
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

		nextPage, err := GetContentmanagementShares(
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

type GetContentmanagementStatusOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetContentmanagementStatus calls the GET /api/v2/contentmanagement/status endpoint.
// Get a list of statuses for pending operations
func GetContentmanagementStatus(
	ctx context.Context,
	c *client.Client,
	opts *GetContentmanagementStatusOptions,
) (*CommandStatusEntityListing, error) {
	path := "/api/v2/contentmanagement/status"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *CommandStatusEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementStatusAllPages fetches all pages from GetContentmanagementStatus and concatenates Entities into a single *CommandStatusEntityListing.
func GetContentmanagementStatusAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetContentmanagementStatusOptions,
) (*CommandStatusEntityListing, error) {
	var reqOpts GetContentmanagementStatusOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetContentmanagementStatus(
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

		nextPage, err := GetContentmanagementStatus(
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

// GetContentmanagementStatusStatusId calls the GET /api/v2/contentmanagement/status/{statusId} endpoint.
// Get a status.
func GetContentmanagementStatusStatusId(
	ctx context.Context,
	c *client.Client,
	statusId string,
) (*CommandStatus, error) {
	path := "/api/v2/contentmanagement/status/{statusId}"
	path = strings.ReplaceAll(path, "{"+"statusId"+"}", url.PathEscape(fmt.Sprint(statusId)))

	query := url.Values{}
	var out *CommandStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementUsage calls the GET /api/v2/contentmanagement/usage endpoint.
// Get usage details.
func GetContentmanagementUsage(
	ctx context.Context,
	c *client.Client,
) (*Usage, error) {
	path := "/api/v2/contentmanagement/usage"

	query := url.Values{}
	var out *Usage
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetContentmanagementWorkspaceOptions struct {
	Expand []string
}

// GetContentmanagementWorkspace calls the GET /api/v2/contentmanagement/workspaces/{workspaceId} endpoint.
// Get a workspace.
func GetContentmanagementWorkspace(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	opts *GetContentmanagementWorkspaceOptions,
) (*Workspace, error) {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *Workspace
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetContentmanagementWorkspaceDocumentsOptions struct {
	Expand     []string
	PageSize   *int
	PageNumber *int
	SortBy     *string
	SortOrder  *string
}

// GetContentmanagementWorkspaceDocuments calls the GET /api/v2/contentmanagement/workspaces/{workspaceId}/documents endpoint.
// Get a list of documents.
func GetContentmanagementWorkspaceDocuments(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	opts *GetContentmanagementWorkspaceDocumentsOptions,
) (*DocumentEntityListing, error) {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}/documents"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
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
	}
	var out *DocumentEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementWorkspaceDocumentsAllPages fetches all pages from GetContentmanagementWorkspaceDocuments and concatenates Entities into a single *DocumentEntityListing.
func GetContentmanagementWorkspaceDocumentsAllPages(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	opts *GetContentmanagementWorkspaceDocumentsOptions,
) (*DocumentEntityListing, error) {
	var reqOpts GetContentmanagementWorkspaceDocumentsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetContentmanagementWorkspaceDocuments(
		ctx,
		c,
		workspaceId,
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

		nextPage, err := GetContentmanagementWorkspaceDocuments(
			ctx,
			c,
			workspaceId,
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

type GetContentmanagementWorkspaceMemberOptions struct {
	Expand []string
}

// GetContentmanagementWorkspaceMember calls the GET /api/v2/contentmanagement/workspaces/{workspaceId}/members/{memberId} endpoint.
// Get a workspace member
func GetContentmanagementWorkspaceMember(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	memberId string,
	opts *GetContentmanagementWorkspaceMemberOptions,
) (*WorkspaceMember, error) {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}/members/{memberId}"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))
	path = strings.ReplaceAll(path, "{"+"memberId"+"}", url.PathEscape(fmt.Sprint(memberId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *WorkspaceMember
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetContentmanagementWorkspaceMembersOptions struct {
	PageSize   *int
	PageNumber *int
	Expand     []string
}

// GetContentmanagementWorkspaceMembers calls the GET /api/v2/contentmanagement/workspaces/{workspaceId}/members endpoint.
// Get a list workspace members
func GetContentmanagementWorkspaceMembers(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	opts *GetContentmanagementWorkspaceMembersOptions,
) (*WorkspaceMemberEntityListing, error) {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}/members"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))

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
	}
	var out *WorkspaceMemberEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementWorkspaceMembersAllPages fetches all pages from GetContentmanagementWorkspaceMembers and concatenates Entities into a single *WorkspaceMemberEntityListing.
func GetContentmanagementWorkspaceMembersAllPages(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	opts *GetContentmanagementWorkspaceMembersOptions,
) (*WorkspaceMemberEntityListing, error) {
	var reqOpts GetContentmanagementWorkspaceMembersOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetContentmanagementWorkspaceMembers(
		ctx,
		c,
		workspaceId,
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

		nextPage, err := GetContentmanagementWorkspaceMembers(
			ctx,
			c,
			workspaceId,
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

type GetContentmanagementWorkspaceTagvalueOptions struct {
	Expand []string
}

// GetContentmanagementWorkspaceTagvalue calls the GET /api/v2/contentmanagement/workspaces/{workspaceId}/tagvalues/{tagId} endpoint.
// Get a workspace tag
func GetContentmanagementWorkspaceTagvalue(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	tagId string,
	opts *GetContentmanagementWorkspaceTagvalueOptions,
) (*TagValue, error) {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}/tagvalues/{tagId}"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))
	path = strings.ReplaceAll(path, "{"+"tagId"+"}", url.PathEscape(fmt.Sprint(tagId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *TagValue
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetContentmanagementWorkspaceTagvaluesOptions struct {
	Value      *string
	PageSize   *int
	PageNumber *int
	Expand     []string
}

// GetContentmanagementWorkspaceTagvalues calls the GET /api/v2/contentmanagement/workspaces/{workspaceId}/tagvalues endpoint.
// Get a list of workspace tags
func GetContentmanagementWorkspaceTagvalues(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	opts *GetContentmanagementWorkspaceTagvaluesOptions,
) (*TagValueEntityListing, error) {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}/tagvalues"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))

	query := url.Values{}
	if opts != nil {
		if opts.Value != nil {
			query.Set("value", *opts.Value)
		}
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
	}
	var out *TagValueEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementWorkspaceTagvaluesAllPages fetches all pages from GetContentmanagementWorkspaceTagvalues and concatenates Entities into a single *TagValueEntityListing.
func GetContentmanagementWorkspaceTagvaluesAllPages(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	opts *GetContentmanagementWorkspaceTagvaluesOptions,
) (*TagValueEntityListing, error) {
	var reqOpts GetContentmanagementWorkspaceTagvaluesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetContentmanagementWorkspaceTagvalues(
		ctx,
		c,
		workspaceId,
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

		nextPage, err := GetContentmanagementWorkspaceTagvalues(
			ctx,
			c,
			workspaceId,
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

type GetContentmanagementWorkspacesOptions struct {
	PageSize   *int
	PageNumber *int
	Access     []string
	Expand     []string
}

// GetContentmanagementWorkspaces calls the GET /api/v2/contentmanagement/workspaces endpoint.
// Get a list of workspaces.
//
// Specifying 'content' access will return all workspaces the user has document access to, while 'admin' access will return all group workspaces the user has administrative rights to.
func GetContentmanagementWorkspaces(
	ctx context.Context,
	c *client.Client,
	opts *GetContentmanagementWorkspacesOptions,
) (*WorkspaceEntityListing, error) {
	path := "/api/v2/contentmanagement/workspaces"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		for _, v := range opts.Access {
			if v != "" {
				query.Add("access", v)
			}
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *WorkspaceEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementWorkspacesAllPages fetches all pages from GetContentmanagementWorkspaces and concatenates Entities into a single *WorkspaceEntityListing.
func GetContentmanagementWorkspacesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetContentmanagementWorkspacesOptions,
) (*WorkspaceEntityListing, error) {
	var reqOpts GetContentmanagementWorkspacesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetContentmanagementWorkspaces(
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

		nextPage, err := GetContentmanagementWorkspaces(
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

type PostContentmanagementDocumentOptions struct {
	Expand   *string
	Override *bool
}

// PostContentmanagementDocument calls the POST /api/v2/contentmanagement/documents/{documentId} endpoint.
// Update a document.
func PostContentmanagementDocument(
	ctx context.Context,
	c *client.Client,
	documentId string,
	body *DocumentUpdate,
	opts *PostContentmanagementDocumentOptions,
) (*Document, error) {
	path := "/api/v2/contentmanagement/documents/{documentId}"
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.Override != nil {
			query.Set("override", fmt.Sprint(*opts.Override))
		}
	}
	var out *Document
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostContentmanagementDocumentContentOptions struct {
	Override *bool
}

// PostContentmanagementDocumentContent calls the POST /api/v2/contentmanagement/documents/{documentId}/content endpoint.
// Replace the contents of a document.
func PostContentmanagementDocumentContent(
	ctx context.Context,
	c *client.Client,
	documentId string,
	body *ReplaceRequest,
	opts *PostContentmanagementDocumentContentOptions,
) (*ReplaceResponse, error) {
	path := "/api/v2/contentmanagement/documents/{documentId}/content"
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	if opts != nil {
		if opts.Override != nil {
			query.Set("override", fmt.Sprint(*opts.Override))
		}
	}
	var out *ReplaceResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostContentmanagementDocumentsOptions struct {
	CopySource *string
	MoveSource *string
	Override   *bool
}

// PostContentmanagementDocuments calls the POST /api/v2/contentmanagement/documents endpoint.
// Add a document.
func PostContentmanagementDocuments(
	ctx context.Context,
	c *client.Client,
	body *DocumentUpload,
	opts *PostContentmanagementDocumentsOptions,
) (*Document, error) {
	path := "/api/v2/contentmanagement/documents"

	query := url.Values{}
	if opts != nil {
		if opts.CopySource != nil {
			query.Set("copySource", *opts.CopySource)
		}
		if opts.MoveSource != nil {
			query.Set("moveSource", *opts.MoveSource)
		}
		if opts.Override != nil {
			query.Set("override", fmt.Sprint(*opts.Override))
		}
	}
	var out *Document
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostContentmanagementQueryOptions struct {
	Expand *string
}

// PostContentmanagementQuery calls the POST /api/v2/contentmanagement/query endpoint.
// Query content
func PostContentmanagementQuery(
	ctx context.Context,
	c *client.Client,
	body *QueryRequest,
	opts *PostContentmanagementQueryOptions,
) (*QueryResults, error) {
	path := "/api/v2/contentmanagement/query"

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *QueryResults
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostContentmanagementShares calls the POST /api/v2/contentmanagement/shares endpoint.
// Creates a new share or updates an existing share if the entity has already been shared
func PostContentmanagementShares(
	ctx context.Context,
	c *client.Client,
	body *CreateShareRequest,
) (*CreateShareResponse, error) {
	path := "/api/v2/contentmanagement/shares"

	query := url.Values{}
	var out *CreateShareResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostContentmanagementWorkspaceTagvalues calls the POST /api/v2/contentmanagement/workspaces/{workspaceId}/tagvalues endpoint.
// Create a workspace tag
func PostContentmanagementWorkspaceTagvalues(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	body *TagValue,
) (*TagValue, error) {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}/tagvalues"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))

	query := url.Values{}
	var out *TagValue
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostContentmanagementWorkspaceTagvaluesQueryOptions struct {
	Expand []string
}

// PostContentmanagementWorkspaceTagvaluesQuery calls the POST /api/v2/contentmanagement/workspaces/{workspaceId}/tagvalues/query endpoint.
// Perform a prefix query on tags in the workspace
func PostContentmanagementWorkspaceTagvaluesQuery(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	body *TagQueryRequest,
	opts *PostContentmanagementWorkspaceTagvaluesQueryOptions,
) (*TagValueEntityListing, error) {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}/tagvalues/query"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *TagValueEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostContentmanagementWorkspaces calls the POST /api/v2/contentmanagement/workspaces endpoint.
// Create a group workspace
func PostContentmanagementWorkspaces(
	ctx context.Context,
	c *client.Client,
	body *WorkspaceCreate,
) (*Workspace, error) {
	path := "/api/v2/contentmanagement/workspaces"

	query := url.Values{}
	var out *Workspace
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutContentmanagementWorkspace calls the PUT /api/v2/contentmanagement/workspaces/{workspaceId} endpoint.
// Update a workspace
func PutContentmanagementWorkspace(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	body *Workspace,
) (*Workspace, error) {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))

	query := url.Values{}
	var out *Workspace
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutContentmanagementWorkspaceMember calls the PUT /api/v2/contentmanagement/workspaces/{workspaceId}/members/{memberId} endpoint.
// Add a member to a workspace
func PutContentmanagementWorkspaceMember(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	memberId string,
	body *WorkspaceMember,
) (*WorkspaceMember, error) {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}/members/{memberId}"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))
	path = strings.ReplaceAll(path, "{"+"memberId"+"}", url.PathEscape(fmt.Sprint(memberId)))

	query := url.Values{}
	var out *WorkspaceMember
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutContentmanagementWorkspaceTagvalue calls the PUT /api/v2/contentmanagement/workspaces/{workspaceId}/tagvalues/{tagId} endpoint.
// Update a workspace tag. Will update all documents with the new tag value.
func PutContentmanagementWorkspaceTagvalue(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	tagId string,
	body *TagValue,
) (*TagValue, error) {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}/tagvalues/{tagId}"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))
	path = strings.ReplaceAll(path, "{"+"tagId"+"}", url.PathEscape(fmt.Sprint(tagId)))

	query := url.Values{}
	var out *TagValue
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
