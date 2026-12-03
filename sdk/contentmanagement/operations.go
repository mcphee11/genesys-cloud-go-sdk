package contentmanagement

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteContentmanagementDocument: Delete a document.
func DeleteContentmanagementDocument(
	ctx context.Context,
	c *client.Client,
	documentId string,
	override bool,
) error {
	path := "/api/v2/contentmanagement/documents/{documentId}"
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	query.Set("override", fmt.Sprint(override))
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteContentmanagementShare: Deletes an existing share.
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

// DeleteContentmanagementStatusStatusId: Cancel the command for this status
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

// DeleteContentmanagementWorkspace: Delete a workspace
func DeleteContentmanagementWorkspace(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	moveChildrenToWorkspaceId string,
) error {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))

	query := url.Values{}
	query.Set("moveChildrenToWorkspaceId", fmt.Sprint(moveChildrenToWorkspaceId))
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteContentmanagementWorkspaceMember: Delete a member from a workspace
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

// DeleteContentmanagementWorkspaceTagvalue: Delete workspace tag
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

// GetContentmanagementDocument: Get a document.
func GetContentmanagementDocument(
	ctx context.Context,
	c *client.Client,
	documentId string,
	expand []string,
) (*Document, error) {
	path := "/api/v2/contentmanagement/documents/{documentId}"
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	query.Set("expand", fmt.Sprint(expand))
	var out *Document
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementDocumentContent: Download a document.
func GetContentmanagementDocumentContent(
	ctx context.Context,
	c *client.Client,
	documentId string,
	disposition string,
	contentType string,
) (*DownloadResponse, error) {
	path := "/api/v2/contentmanagement/documents/{documentId}/content"
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	query.Set("disposition", fmt.Sprint(disposition))
	query.Set("contentType", fmt.Sprint(contentType))
	var out *DownloadResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementDocuments: Get a list of documents.
func GetContentmanagementDocuments(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	name string,
	expand []string,
	pageSize int,
	pageNumber int,
	sortBy string,
	sortOrder string,
) (*DocumentEntityListing, error) {
	path := "/api/v2/contentmanagement/documents"

	query := url.Values{}
	query.Set("workspaceId", fmt.Sprint(workspaceId))
	query.Set("name", fmt.Sprint(name))
	query.Set("expand", fmt.Sprint(expand))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("sortBy", fmt.Sprint(sortBy))
	query.Set("sortOrder", fmt.Sprint(sortOrder))
	var out *DocumentEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementQuery: Query content
func GetContentmanagementQuery(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	sortOrder string,
	queryPhrase string,
	expand []string,
) (*QueryResults, error) {
	path := "/api/v2/contentmanagement/query"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("sortBy", fmt.Sprint(sortBy))
	query.Set("sortOrder", fmt.Sprint(sortOrder))
	query.Set("queryPhrase", fmt.Sprint(queryPhrase))
	query.Set("expand", fmt.Sprint(expand))
	var out *QueryResults
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementSecurityprofile: Get a Security Profile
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

// GetContentmanagementSecurityprofiles: Get a List of Security Profiles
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

// GetContentmanagementShare: Retrieve details about an existing share.
func GetContentmanagementShare(
	ctx context.Context,
	c *client.Client,
	shareId string,
	expand []string,
) (*Share, error) {
	path := "/api/v2/contentmanagement/shares/{shareId}"
	path = strings.ReplaceAll(path, "{"+"shareId"+"}", url.PathEscape(fmt.Sprint(shareId)))

	query := url.Values{}
	query.Set("expand", fmt.Sprint(expand))
	var out *Share
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementSharedSharedId: Get shared documents. Securely download a shared document.
func GetContentmanagementSharedSharedId(
	ctx context.Context,
	c *client.Client,
	sharedId string,
	disposition string,
	contentType string,
	expand string,
) (*SharedResponse, error) {
	path := "/api/v2/contentmanagement/shared/{sharedId}"
	path = strings.ReplaceAll(path, "{"+"sharedId"+"}", url.PathEscape(fmt.Sprint(sharedId)))

	query := url.Values{}
	query.Set("disposition", fmt.Sprint(disposition))
	query.Set("contentType", fmt.Sprint(contentType))
	query.Set("expand", fmt.Sprint(expand))
	var out *SharedResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementShares: Gets a list of shares.  You must specify at least one filter (e.g. entityId).
func GetContentmanagementShares(
	ctx context.Context,
	c *client.Client,
	entityId string,
	expand []string,
	pageSize int,
	pageNumber int,
) (*ShareEntityListing, error) {
	path := "/api/v2/contentmanagement/shares"

	query := url.Values{}
	query.Set("entityId", fmt.Sprint(entityId))
	query.Set("expand", fmt.Sprint(expand))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *ShareEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementStatus: Get a list of statuses for pending operations
func GetContentmanagementStatus(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
) (*CommandStatusEntityListing, error) {
	path := "/api/v2/contentmanagement/status"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *CommandStatusEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementStatusStatusId: Get a status.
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

// GetContentmanagementUsage: Get usage details.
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

// GetContentmanagementWorkspace: Get a workspace.
func GetContentmanagementWorkspace(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	expand []string,
) (*Workspace, error) {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))

	query := url.Values{}
	query.Set("expand", fmt.Sprint(expand))
	var out *Workspace
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementWorkspaceDocuments: Get a list of documents.
func GetContentmanagementWorkspaceDocuments(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	expand []string,
	pageSize int,
	pageNumber int,
	sortBy string,
	sortOrder string,
) (*DocumentEntityListing, error) {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}/documents"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))

	query := url.Values{}
	query.Set("expand", fmt.Sprint(expand))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("sortBy", fmt.Sprint(sortBy))
	query.Set("sortOrder", fmt.Sprint(sortOrder))
	var out *DocumentEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementWorkspaceMember: Get a workspace member
func GetContentmanagementWorkspaceMember(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	memberId string,
	expand []string,
) (*WorkspaceMember, error) {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}/members/{memberId}"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))
	path = strings.ReplaceAll(path, "{"+"memberId"+"}", url.PathEscape(fmt.Sprint(memberId)))

	query := url.Values{}
	query.Set("expand", fmt.Sprint(expand))
	var out *WorkspaceMember
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementWorkspaceMembers: Get a list workspace members
func GetContentmanagementWorkspaceMembers(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	pageSize int,
	pageNumber int,
	expand []string,
) (*WorkspaceMemberEntityListing, error) {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}/members"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("expand", fmt.Sprint(expand))
	var out *WorkspaceMemberEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementWorkspaceTagvalue: Get a workspace tag
func GetContentmanagementWorkspaceTagvalue(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	tagId string,
	expand []string,
) (*TagValue, error) {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}/tagvalues/{tagId}"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))
	path = strings.ReplaceAll(path, "{"+"tagId"+"}", url.PathEscape(fmt.Sprint(tagId)))

	query := url.Values{}
	query.Set("expand", fmt.Sprint(expand))
	var out *TagValue
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementWorkspaceTagvalues: Get a list of workspace tags
func GetContentmanagementWorkspaceTagvalues(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	value string,
	pageSize int,
	pageNumber int,
	expand []string,
) (*TagValueEntityListing, error) {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}/tagvalues"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))

	query := url.Values{}
	query.Set("value", fmt.Sprint(value))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("expand", fmt.Sprint(expand))
	var out *TagValueEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetContentmanagementWorkspaces: Get a list of workspaces.
func GetContentmanagementWorkspaces(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	access []string,
	expand []string,
) (*WorkspaceEntityListing, error) {
	path := "/api/v2/contentmanagement/workspaces"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("access", fmt.Sprint(access))
	query.Set("expand", fmt.Sprint(expand))
	var out *WorkspaceEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostContentmanagementDocument: Update a document.
func PostContentmanagementDocument(
	ctx context.Context,
	c *client.Client,
	documentId string,
	expand string,
	override bool,
	body *DocumentUpdate,
) (*Document, error) {
	path := "/api/v2/contentmanagement/documents/{documentId}"
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	query.Set("expand", fmt.Sprint(expand))
	query.Set("override", fmt.Sprint(override))
	var out *Document
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostContentmanagementDocumentContent: Replace the contents of a document.
func PostContentmanagementDocumentContent(
	ctx context.Context,
	c *client.Client,
	documentId string,
	override bool,
	body *ReplaceRequest,
) error {
	path := "/api/v2/contentmanagement/documents/{documentId}/content"
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	query.Set("override", fmt.Sprint(override))
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostContentmanagementDocuments: Add a document.
func PostContentmanagementDocuments(
	ctx context.Context,
	c *client.Client,
	copySource string,
	moveSource string,
	override bool,
	body *DocumentUpload,
) (*Document, error) {
	path := "/api/v2/contentmanagement/documents"

	query := url.Values{}
	query.Set("copySource", fmt.Sprint(copySource))
	query.Set("moveSource", fmt.Sprint(moveSource))
	query.Set("override", fmt.Sprint(override))
	var out *Document
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostContentmanagementQuery: Query content
func PostContentmanagementQuery(
	ctx context.Context,
	c *client.Client,
	expand string,
	body *QueryRequest,
) (*QueryResults, error) {
	path := "/api/v2/contentmanagement/query"

	query := url.Values{}
	query.Set("expand", fmt.Sprint(expand))
	var out *QueryResults
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostContentmanagementShares: Creates a new share or updates an existing share if the entity has already been shared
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

// PostContentmanagementWorkspaceTagvalues: Create a workspace tag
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

// PostContentmanagementWorkspaceTagvaluesQuery: Perform a prefix query on tags in the workspace
func PostContentmanagementWorkspaceTagvaluesQuery(
	ctx context.Context,
	c *client.Client,
	workspaceId string,
	expand []string,
	body *TagQueryRequest,
) (*TagValueEntityListing, error) {
	path := "/api/v2/contentmanagement/workspaces/{workspaceId}/tagvalues/query"
	path = strings.ReplaceAll(path, "{"+"workspaceId"+"}", url.PathEscape(fmt.Sprint(workspaceId)))

	query := url.Values{}
	query.Set("expand", fmt.Sprint(expand))
	var out *TagValueEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostContentmanagementWorkspaces: Create a group workspace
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

// PutContentmanagementWorkspace: Update a workspace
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

// PutContentmanagementWorkspaceMember: Add a member to a workspace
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

// PutContentmanagementWorkspaceTagvalue: Update a workspace tag. Will update all documents with the new tag value.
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
