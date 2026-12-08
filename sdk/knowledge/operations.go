package knowledge

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteKnowledgeConnection calls the DELETE /api/v2/knowledge/connections/{connectionId} endpoint.
// Delete connection
func DeleteKnowledgeConnection(
	ctx context.Context,
	c *client.Client,
	connectionId string,
) (*ConnectionResponse, error) {
	path := "/api/v2/knowledge/connections/{connectionId}"
	path = strings.ReplaceAll(path, "{"+"connectionId"+"}", url.PathEscape(fmt.Sprint(connectionId)))

	query := url.Values{}
	var out *ConnectionResponse
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteKnowledgeKnowledgebase calls the DELETE /api/v2/knowledge/knowledgebases/{knowledgeBaseId} endpoint.
// Delete knowledge base
func DeleteKnowledgeKnowledgebase(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
) (*KnowledgeBase, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	var out *KnowledgeBase
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteKnowledgeKnowledgebaseCategory calls the DELETE /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/categories/{categoryId} endpoint.
// Delete category
func DeleteKnowledgeKnowledgebaseCategory(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	categoryId string,
) (*CategoryResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/categories/{categoryId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"categoryId"+"}", url.PathEscape(fmt.Sprint(categoryId)))

	query := url.Values{}
	var out *CategoryResponse
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteKnowledgeKnowledgebaseDocument calls the DELETE /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId} endpoint.
// Delete document.
func DeleteKnowledgeKnowledgebaseDocument(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
) error {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteKnowledgeKnowledgebaseDocumentVariation calls the DELETE /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/variations/{documentVariationId} endpoint.
// Delete a variation for a document.
func DeleteKnowledgeKnowledgebaseDocumentVariation(
	ctx context.Context,
	c *client.Client,
	documentVariationId string,
	documentId string,
	knowledgeBaseId string,
) error {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/variations/{documentVariationId}"
	path = strings.ReplaceAll(path, "{"+"documentVariationId"+"}", url.PathEscape(fmt.Sprint(documentVariationId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteKnowledgeKnowledgebaseExportJob calls the DELETE /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/export/jobs/{exportJobId} endpoint.
// Delete export job
func DeleteKnowledgeKnowledgebaseExportJob(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	exportJobId string,
) error {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/export/jobs/{exportJobId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"exportJobId"+"}", url.PathEscape(fmt.Sprint(exportJobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteKnowledgeKnowledgebaseImportJob calls the DELETE /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/import/jobs/{importJobId} endpoint.
// Delete import job
func DeleteKnowledgeKnowledgebaseImportJob(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	importJobId string,
) error {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/import/jobs/{importJobId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"importJobId"+"}", url.PathEscape(fmt.Sprint(importJobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteKnowledgeKnowledgebaseLabel calls the DELETE /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/labels/{labelId} endpoint.
// Delete label
func DeleteKnowledgeKnowledgebaseLabel(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	labelId string,
) (*LabelResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/labels/{labelId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"labelId"+"}", url.PathEscape(fmt.Sprint(labelId)))

	query := url.Values{}
	var out *LabelResponse
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteKnowledgeKnowledgebaseSourcesSalesforceSourceId calls the DELETE /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/salesforce/{sourceId} endpoint.
// Delete Salesforce Knowledge integration source
func DeleteKnowledgeKnowledgebaseSourcesSalesforceSourceId(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	sourceId string,
) error {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/salesforce/{sourceId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteKnowledgeKnowledgebaseSourcesServicenowSourceId calls the DELETE /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/servicenow/{sourceId} endpoint.
// Delete ServiceNow Knowledge integration source
func DeleteKnowledgeKnowledgebaseSourcesServicenowSourceId(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	sourceId string,
) error {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/servicenow/{sourceId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteKnowledgeKnowledgebaseSynchronizeJob calls the DELETE /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/synchronize/jobs/{syncJobId} endpoint.
// Delete synchronization job
func DeleteKnowledgeKnowledgebaseSynchronizeJob(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	syncJobId string,
) error {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/synchronize/jobs/{syncJobId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"syncJobId"+"}", url.PathEscape(fmt.Sprint(syncJobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteKnowledgeSetting calls the DELETE /api/v2/knowledge/settings/{knowledgeSettingId} endpoint.
// Delete Knowledge setting.
func DeleteKnowledgeSetting(
	ctx context.Context,
	c *client.Client,
	knowledgeSettingId string,
) error {
	path := "/api/v2/knowledge/settings/{knowledgeSettingId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeSettingId"+"}", url.PathEscape(fmt.Sprint(knowledgeSettingId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteKnowledgeSource calls the DELETE /api/v2/knowledge/sources/{sourceId} endpoint.
// Delete source
func DeleteKnowledgeSource(
	ctx context.Context,
	c *client.Client,
	sourceId string,
) error {
	path := "/api/v2/knowledge/sources/{sourceId}"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteKnowledgeSourceSynchronizationDeletion calls the DELETE /api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId}/deletions/{fileId} endpoint.
// Remove a deletion entry associated with the synchronization
func DeleteKnowledgeSourceSynchronizationDeletion(
	ctx context.Context,
	c *client.Client,
	sourceId string,
	synchronizationId string,
	fileId string,
) error {
	path := "/api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId}/deletions/{fileId}"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))
	path = strings.ReplaceAll(path, "{"+"synchronizationId"+"}", url.PathEscape(fmt.Sprint(synchronizationId)))
	path = strings.ReplaceAll(path, "{"+"fileId"+"}", url.PathEscape(fmt.Sprint(fileId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteKnowledgeSourceSynchronizationUpload calls the DELETE /api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId}/uploads/{fileId} endpoint.
// Remove a file upload entry associated with the synchronization
func DeleteKnowledgeSourceSynchronizationUpload(
	ctx context.Context,
	c *client.Client,
	sourceId string,
	synchronizationId string,
	fileId string,
) error {
	path := "/api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId}/uploads/{fileId}"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))
	path = strings.ReplaceAll(path, "{"+"synchronizationId"+"}", url.PathEscape(fmt.Sprint(synchronizationId)))
	path = strings.ReplaceAll(path, "{"+"fileId"+"}", url.PathEscape(fmt.Sprint(fileId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type GetKnowledgeConnectionOptions struct {
	Expand []string
}

// GetKnowledgeConnection calls the GET /api/v2/knowledge/connections/{connectionId} endpoint.
// Get connection
func GetKnowledgeConnection(
	ctx context.Context,
	c *client.Client,
	connectionId string,
	opts *GetKnowledgeConnectionOptions,
) (*ConnectionResponse, error) {
	path := "/api/v2/knowledge/connections/{connectionId}"
	path = strings.ReplaceAll(path, "{"+"connectionId"+"}", url.PathEscape(fmt.Sprint(connectionId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *ConnectionResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeConnectionOptionsOpOptions struct {
	After    *string
	PageSize *string
	ParentId *string
}

// GetKnowledgeConnectionOptionsOp calls the GET /api/v2/knowledge/connections/{connectionId}/options endpoint.
// Get connection options
func GetKnowledgeConnectionOptionsOp(
	ctx context.Context,
	c *client.Client,
	connectionId string,
	opts *GetKnowledgeConnectionOptionsOpOptions,
) (*ConnectionOptionListing, error) {
	path := "/api/v2/knowledge/connections/{connectionId}/options"
	path = strings.ReplaceAll(path, "{"+"connectionId"+"}", url.PathEscape(fmt.Sprint(connectionId)))

	query := url.Values{}
	if opts != nil {
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		if opts.ParentId != nil {
			query.Set("parentId", *opts.ParentId)
		}
	}
	var out *ConnectionOptionListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeConnections calls the GET /api/v2/knowledge/connections endpoint.
// Get connections
func GetKnowledgeConnections(
	ctx context.Context,
	c *client.Client,
) (*ConnectionListing, error) {
	path := "/api/v2/knowledge/connections"

	query := url.Values{}
	var out *ConnectionListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeGuestSessionCategoriesOptions struct {
	Before               *string
	After                *string
	PageSize             *string
	ParentId             *string
	IsRoot               *bool
	Name                 *string
	SortBy               *string
	Expand               *string
	IncludeDocumentCount *bool
}

// GetKnowledgeGuestSessionCategories calls the GET /api/v2/knowledge/guest/sessions/{sessionId}/categories endpoint.
// Get categories
func GetKnowledgeGuestSessionCategories(
	ctx context.Context,
	c *client.Client,
	sessionId string,
	opts *GetKnowledgeGuestSessionCategoriesOptions,
) (*GuestCategoryResponseListing, error) {
	path := "/api/v2/knowledge/guest/sessions/{sessionId}/categories"
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))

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
		if opts.ParentId != nil {
			query.Set("parentId", *opts.ParentId)
		}
		if opts.IsRoot != nil {
			query.Set("isRoot", fmt.Sprint(*opts.IsRoot))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.IncludeDocumentCount != nil {
			query.Set("includeDocumentCount", fmt.Sprint(*opts.IncludeDocumentCount))
		}
	}
	var out *GuestCategoryResponseListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeGuestSessionDocument calls the GET /api/v2/knowledge/guest/sessions/{sessionId}/documents/{documentId} endpoint.
// Get a knowledge document by ID.
func GetKnowledgeGuestSessionDocument(
	ctx context.Context,
	c *client.Client,
	sessionId string,
	documentId string,
) (*KnowledgeGuestDocumentResponse, error) {
	path := "/api/v2/knowledge/guest/sessions/{sessionId}/documents/{documentId}"
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	var out *KnowledgeGuestDocumentResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeGuestSessionDocumentsOptions struct {
	CategoryId []string
	PageSize   *int
}

// GetKnowledgeGuestSessionDocuments calls the GET /api/v2/knowledge/guest/sessions/{sessionId}/documents endpoint.
// Get documents.
func GetKnowledgeGuestSessionDocuments(
	ctx context.Context,
	c *client.Client,
	sessionId string,
	opts *GetKnowledgeGuestSessionDocumentsOptions,
) (*KnowledgeGuestDocumentResponseListing, error) {
	path := "/api/v2/knowledge/guest/sessions/{sessionId}/documents"
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.CategoryId {
			if v != "" {
				query.Add("categoryId", v)
			}
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *KnowledgeGuestDocumentResponseListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeIntegrationOptionsOptions struct {
	KnowledgeBaseIds []string
}

// GetKnowledgeIntegrationOptions calls the GET /api/v2/knowledge/integrations/{integrationId}/options endpoint.
// Get sync options available for a knowledge-connect integration
func GetKnowledgeIntegrationOptions(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	opts *GetKnowledgeIntegrationOptionsOptions,
) (*KnowledgeIntegrationOptionsResponse, error) {
	path := "/api/v2/knowledge/integrations/{integrationId}/options"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.KnowledgeBaseIds {
			if v != "" {
				query.Add("knowledgeBaseIds", v)
			}
		}
	}
	var out *KnowledgeIntegrationOptionsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebase calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId} endpoint.
// Get knowledge base
func GetKnowledgeKnowledgebase(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
) (*KnowledgeBase, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	var out *KnowledgeBase
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeKnowledgebaseCategoriesOptions struct {
	Before               *string
	After                *string
	PageSize             *string
	ParentId             *string
	IsRoot               *bool
	Name                 *string
	SortBy               *string
	Expand               *string
	IncludeDocumentCount *bool
}

// GetKnowledgeKnowledgebaseCategories calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/categories endpoint.
// Get categories
func GetKnowledgeKnowledgebaseCategories(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	opts *GetKnowledgeKnowledgebaseCategoriesOptions,
) (*CategoryResponseListing, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/categories"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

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
		if opts.ParentId != nil {
			query.Set("parentId", *opts.ParentId)
		}
		if opts.IsRoot != nil {
			query.Set("isRoot", fmt.Sprint(*opts.IsRoot))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.IncludeDocumentCount != nil {
			query.Set("includeDocumentCount", fmt.Sprint(*opts.IncludeDocumentCount))
		}
	}
	var out *CategoryResponseListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseCategory calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/categories/{categoryId} endpoint.
// Get category
func GetKnowledgeKnowledgebaseCategory(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	categoryId string,
) (*CategoryResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/categories/{categoryId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"categoryId"+"}", url.PathEscape(fmt.Sprint(categoryId)))

	query := url.Values{}
	var out *CategoryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeKnowledgebaseDocumentOptions struct {
	Expand []string
	State  *string
}

// GetKnowledgeKnowledgebaseDocument calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId} endpoint.
// Get document.
func GetKnowledgeKnowledgebaseDocument(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
	opts *GetKnowledgeKnowledgebaseDocumentOptions,
) (*KnowledgeDocumentResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.State != nil {
			query.Set("state", *opts.State)
		}
	}
	var out *KnowledgeDocumentResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeKnowledgebaseDocumentFeedbackOptions struct {
	Before              *string
	After               *string
	PageSize            *string
	OnlyCommented       *bool
	DocumentVersionId   *string
	DocumentVariationId *string
	AppType             *string
	QueryType           *string
	UserId              *string
	QueueId             *string
	State               *string
}

// GetKnowledgeKnowledgebaseDocumentFeedback calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/feedback endpoint.
// Get a list of feedback records given on a document
func GetKnowledgeKnowledgebaseDocumentFeedback(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
	opts *GetKnowledgeKnowledgebaseDocumentFeedbackOptions,
) (*KnowledgeDocumentFeedbackResponseListing, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/feedback"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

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
		if opts.OnlyCommented != nil {
			query.Set("onlyCommented", fmt.Sprint(*opts.OnlyCommented))
		}
		if opts.DocumentVersionId != nil {
			query.Set("documentVersionId", *opts.DocumentVersionId)
		}
		if opts.DocumentVariationId != nil {
			query.Set("documentVariationId", *opts.DocumentVariationId)
		}
		if opts.AppType != nil {
			query.Set("appType", *opts.AppType)
		}
		if opts.QueryType != nil {
			query.Set("queryType", *opts.QueryType)
		}
		if opts.UserId != nil {
			query.Set("userId", *opts.UserId)
		}
		if opts.QueueId != nil {
			query.Set("queueId", *opts.QueueId)
		}
		if opts.State != nil {
			query.Set("state", *opts.State)
		}
	}
	var out *KnowledgeDocumentFeedbackResponseListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseDocumentFeedbackFeedbackId calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/feedback/{feedbackId} endpoint.
// Get a single feedback record given on a document
func GetKnowledgeKnowledgebaseDocumentFeedbackFeedbackId(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
	feedbackId string,
) (*KnowledgeDocumentFeedbackResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/feedback/{feedbackId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))
	path = strings.ReplaceAll(path, "{"+"feedbackId"+"}", url.PathEscape(fmt.Sprint(feedbackId)))

	query := url.Values{}
	var out *KnowledgeDocumentFeedbackResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeKnowledgebaseDocumentVariationOptions struct {
	DocumentState *string
	Expand        []string
}

// GetKnowledgeKnowledgebaseDocumentVariation calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/variations/{documentVariationId} endpoint.
// Get a variation for a document.
func GetKnowledgeKnowledgebaseDocumentVariation(
	ctx context.Context,
	c *client.Client,
	documentVariationId string,
	documentId string,
	knowledgeBaseId string,
	opts *GetKnowledgeKnowledgebaseDocumentVariationOptions,
) (*DocumentVariationResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/variations/{documentVariationId}"
	path = strings.ReplaceAll(path, "{"+"documentVariationId"+"}", url.PathEscape(fmt.Sprint(documentVariationId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	if opts != nil {
		if opts.DocumentState != nil {
			query.Set("documentState", *opts.DocumentState)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *DocumentVariationResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeKnowledgebaseDocumentVariationsOptions struct {
	Before        *string
	After         *string
	PageSize      *string
	DocumentState *string
	Expand        []string
}

// GetKnowledgeKnowledgebaseDocumentVariations calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/variations endpoint.
// Get variations for a document.
func GetKnowledgeKnowledgebaseDocumentVariations(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
	opts *GetKnowledgeKnowledgebaseDocumentVariationsOptions,
) (*DocumentVariationResponseListing, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/variations"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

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
		if opts.DocumentState != nil {
			query.Set("documentState", *opts.DocumentState)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *DocumentVariationResponseListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeKnowledgebaseDocumentVersionOptions struct {
	Expand []string
}

// GetKnowledgeKnowledgebaseDocumentVersion calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/versions/{versionId} endpoint.
// Get document version.
func GetKnowledgeKnowledgebaseDocumentVersion(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
	versionId string,
	opts *GetKnowledgeKnowledgebaseDocumentVersionOptions,
) (*KnowledgeDocumentVersion, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/versions/{versionId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *KnowledgeDocumentVersion
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseDocumentVersionVariation calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/versions/{versionId}/variations/{variationId} endpoint.
// Get variation for the given document version.
func GetKnowledgeKnowledgebaseDocumentVersionVariation(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
	versionId string,
	variationId string,
) (*KnowledgeDocumentVersionVariation, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/versions/{versionId}/variations/{variationId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))
	path = strings.ReplaceAll(path, "{"+"variationId"+"}", url.PathEscape(fmt.Sprint(variationId)))

	query := url.Values{}
	var out *KnowledgeDocumentVersionVariation
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeKnowledgebaseDocumentVersionVariationsOptions struct {
	Before   *string
	After    *string
	PageSize *string
}

// GetKnowledgeKnowledgebaseDocumentVersionVariations calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/versions/{versionId}/variations endpoint.
// Get variations for the given document version.
func GetKnowledgeKnowledgebaseDocumentVersionVariations(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
	versionId string,
	opts *GetKnowledgeKnowledgebaseDocumentVersionVariationsOptions,
) (*KnowledgeDocumentVersionVariationListing, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/versions/{versionId}/variations"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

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
	}
	var out *KnowledgeDocumentVersionVariationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeKnowledgebaseDocumentVersionsOptions struct {
	Before   *string
	After    *string
	PageSize *string
	Expand   []string
}

// GetKnowledgeKnowledgebaseDocumentVersions calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/versions endpoint.
// Get document versions.
func GetKnowledgeKnowledgebaseDocumentVersions(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
	opts *GetKnowledgeKnowledgebaseDocumentVersionsOptions,
) (*KnowledgeDocumentVersionListing, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/versions"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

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
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *KnowledgeDocumentVersionListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeKnowledgebaseDocumentsOptions struct {
	Before               *string
	After                *string
	PageSize             *string
	Interval             *string
	DocumentId           []string
	CategoryId           []string
	IncludeSubcategories *bool
	IncludeDrafts        *bool
	LabelIds             []string
	Expand               []string
	ExternalIds          []string
}

// GetKnowledgeKnowledgebaseDocuments calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents endpoint.
// Get documents.
func GetKnowledgeKnowledgebaseDocuments(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	opts *GetKnowledgeKnowledgebaseDocumentsOptions,
) (*KnowledgeDocumentResponseListing, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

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
		if opts.Interval != nil {
			query.Set("interval", *opts.Interval)
		}
		for _, v := range opts.DocumentId {
			if v != "" {
				query.Add("documentId", v)
			}
		}
		for _, v := range opts.CategoryId {
			if v != "" {
				query.Add("categoryId", v)
			}
		}
		if opts.IncludeSubcategories != nil {
			query.Set("includeSubcategories", fmt.Sprint(*opts.IncludeSubcategories))
		}
		if opts.IncludeDrafts != nil {
			query.Set("includeDrafts", fmt.Sprint(*opts.IncludeDrafts))
		}
		for _, v := range opts.LabelIds {
			if v != "" {
				query.Add("labelIds", v)
			}
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		for _, v := range opts.ExternalIds {
			if v != "" {
				query.Add("externalIds", v)
			}
		}
	}
	var out *KnowledgeDocumentResponseListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeKnowledgebaseDocumentsFeedbackOptions struct {
	Before              *string
	After               *string
	PageSize            *string
	OnlyCommented       *bool
	DocumentVersionId   *string
	DocumentVariationId *string
	AppType             *string
	QueryType           *string
	UserId              *string
	QueueId             *string
	State               *string
}

// GetKnowledgeKnowledgebaseDocumentsFeedback calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/feedback endpoint.
// Get a list of feedback records given on documents in a knowledge base
func GetKnowledgeKnowledgebaseDocumentsFeedback(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	opts *GetKnowledgeKnowledgebaseDocumentsFeedbackOptions,
) (*KnowledgeDocumentFeedbackResponseListing, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/feedback"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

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
		if opts.OnlyCommented != nil {
			query.Set("onlyCommented", fmt.Sprint(*opts.OnlyCommented))
		}
		if opts.DocumentVersionId != nil {
			query.Set("documentVersionId", *opts.DocumentVersionId)
		}
		if opts.DocumentVariationId != nil {
			query.Set("documentVariationId", *opts.DocumentVariationId)
		}
		if opts.AppType != nil {
			query.Set("appType", *opts.AppType)
		}
		if opts.QueryType != nil {
			query.Set("queryType", *opts.QueryType)
		}
		if opts.UserId != nil {
			query.Set("userId", *opts.UserId)
		}
		if opts.QueueId != nil {
			query.Set("queueId", *opts.QueueId)
		}
		if opts.State != nil {
			query.Set("state", *opts.State)
		}
	}
	var out *KnowledgeDocumentFeedbackResponseListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseExportJob calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/export/jobs/{exportJobId} endpoint.
// Get export job report
func GetKnowledgeKnowledgebaseExportJob(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	exportJobId string,
) (*KnowledgeExportJobResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/export/jobs/{exportJobId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"exportJobId"+"}", url.PathEscape(fmt.Sprint(exportJobId)))

	query := url.Values{}
	var out *KnowledgeExportJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeKnowledgebaseImportJobOptions struct {
	Expand []string
}

// GetKnowledgeKnowledgebaseImportJob calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/import/jobs/{importJobId} endpoint.
// Get import job report
func GetKnowledgeKnowledgebaseImportJob(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	importJobId string,
	opts *GetKnowledgeKnowledgebaseImportJobOptions,
) (*KnowledgeImportJobResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/import/jobs/{importJobId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"importJobId"+"}", url.PathEscape(fmt.Sprint(importJobId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *KnowledgeImportJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseLabel calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/labels/{labelId} endpoint.
// Get label
func GetKnowledgeKnowledgebaseLabel(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	labelId string,
) (*LabelResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/labels/{labelId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"labelId"+"}", url.PathEscape(fmt.Sprint(labelId)))

	query := url.Values{}
	var out *LabelResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeKnowledgebaseLabelsOptions struct {
	Before               *string
	After                *string
	PageSize             *string
	Name                 *string
	IncludeDocumentCount *bool
}

// GetKnowledgeKnowledgebaseLabels calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/labels endpoint.
// Get labels
func GetKnowledgeKnowledgebaseLabels(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	opts *GetKnowledgeKnowledgebaseLabelsOptions,
) (*LabelListing, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/labels"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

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
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.IncludeDocumentCount != nil {
			query.Set("includeDocumentCount", fmt.Sprint(*opts.IncludeDocumentCount))
		}
	}
	var out *LabelListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeKnowledgebaseOperationsOptions struct {
	Before   *string
	After    *string
	PageSize *string
	UserId   []string
	Type     []string
	Status   []string
	Interval *string
	SourceId []string
}

// GetKnowledgeKnowledgebaseOperations calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/operations endpoint.
// Get operations
func GetKnowledgeKnowledgebaseOperations(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	opts *GetKnowledgeKnowledgebaseOperationsOptions,
) (*OperationListing, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/operations"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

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
		for _, v := range opts.UserId {
			if v != "" {
				query.Add("userId", v)
			}
		}
		for _, v := range opts.Type {
			if v != "" {
				query.Add("type", v)
			}
		}
		for _, v := range opts.Status {
			if v != "" {
				query.Add("status", v)
			}
		}
		if opts.Interval != nil {
			query.Set("interval", *opts.Interval)
		}
		for _, v := range opts.SourceId {
			if v != "" {
				query.Add("sourceId", v)
			}
		}
	}
	var out *OperationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseOperationsUsersQuery calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/operations/users/query endpoint.
// Get ids of operation creator users and oauth clients
func GetKnowledgeKnowledgebaseOperationsUsersQuery(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
) (*OperationCreatorUserResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/operations/users/query"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	var out *OperationCreatorUserResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeKnowledgebaseParseJobOptions struct {
	Expand []string
}

// GetKnowledgeKnowledgebaseParseJob calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/parse/jobs/{parseJobId} endpoint.
// Get parse job report
func GetKnowledgeKnowledgebaseParseJob(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	parseJobId string,
	opts *GetKnowledgeKnowledgebaseParseJobOptions,
) (*KnowledgeParseJobResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/parse/jobs/{parseJobId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"parseJobId"+"}", url.PathEscape(fmt.Sprint(parseJobId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *KnowledgeParseJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeKnowledgebaseSourcesOptions struct {
	Type   *string
	Expand []string
	Ids    []string
}

// GetKnowledgeKnowledgebaseSources calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources endpoint.
// Get Knowledge integration sources
func GetKnowledgeKnowledgebaseSources(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	opts *GetKnowledgeKnowledgebaseSourcesOptions,
) ([]*SourceBaseResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	if opts != nil {
		if opts.Type != nil {
			query.Set("type", *opts.Type)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		for _, v := range opts.Ids {
			if v != "" {
				query.Add("ids", v)
			}
		}
	}
	var out []*SourceBaseResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeKnowledgebaseSourcesSalesforceSourceIdOptions struct {
	Expand []string
}

// GetKnowledgeKnowledgebaseSourcesSalesforceSourceId calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/salesforce/{sourceId} endpoint.
// Get Salesforce Knowledge integration source
func GetKnowledgeKnowledgebaseSourcesSalesforceSourceId(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	sourceId string,
	opts *GetKnowledgeKnowledgebaseSourcesSalesforceSourceIdOptions,
) (*SalesforceSourceResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/salesforce/{sourceId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *SalesforceSourceResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeKnowledgebaseSourcesServicenowSourceIdOptions struct {
	Expand []string
}

// GetKnowledgeKnowledgebaseSourcesServicenowSourceId calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/servicenow/{sourceId} endpoint.
// Get ServiceNow Knowledge integration source
func GetKnowledgeKnowledgebaseSourcesServicenowSourceId(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	sourceId string,
	opts *GetKnowledgeKnowledgebaseSourcesServicenowSourceIdOptions,
) (*ServiceNowSourceResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/servicenow/{sourceId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *ServiceNowSourceResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseSynchronizeJob calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/synchronize/jobs/{syncJobId} endpoint.
// Get synchronization job report
func GetKnowledgeKnowledgebaseSynchronizeJob(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	syncJobId string,
) (*KnowledgeSyncJobResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/synchronize/jobs/{syncJobId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"syncJobId"+"}", url.PathEscape(fmt.Sprint(syncJobId)))

	query := url.Values{}
	var out *KnowledgeSyncJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeKnowledgebaseUnansweredGroupOptions struct {
	App       *string
	DateStart *string
	DateEnd   *string
}

// GetKnowledgeKnowledgebaseUnansweredGroup calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/unanswered/groups/{groupId} endpoint.
// Get knowledge base unanswered group for a particular groupId
func GetKnowledgeKnowledgebaseUnansweredGroup(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	groupId string,
	opts *GetKnowledgeKnowledgebaseUnansweredGroupOptions,
) (*UnansweredGroup, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/unanswered/groups/{groupId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	if opts != nil {
		if opts.App != nil {
			query.Set("app", *opts.App)
		}
		if opts.DateStart != nil {
			query.Set("dateStart", *opts.DateStart)
		}
		if opts.DateEnd != nil {
			query.Set("dateEnd", *opts.DateEnd)
		}
	}
	var out *UnansweredGroup
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeKnowledgebaseUnansweredGroupPhrasegroupOptions struct {
	App       *string
	DateStart *string
	DateEnd   *string
}

// GetKnowledgeKnowledgebaseUnansweredGroupPhrasegroup calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/unanswered/groups/{groupId}/phrasegroups/{phraseGroupId} endpoint.
// Get knowledge base unanswered phrase group for a particular phraseGroupId
func GetKnowledgeKnowledgebaseUnansweredGroupPhrasegroup(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	groupId string,
	phraseGroupId string,
	opts *GetKnowledgeKnowledgebaseUnansweredGroupPhrasegroupOptions,
) (*UnansweredPhraseGroup, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/unanswered/groups/{groupId}/phrasegroups/{phraseGroupId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))
	path = strings.ReplaceAll(path, "{"+"phraseGroupId"+"}", url.PathEscape(fmt.Sprint(phraseGroupId)))

	query := url.Values{}
	if opts != nil {
		if opts.App != nil {
			query.Set("app", *opts.App)
		}
		if opts.DateStart != nil {
			query.Set("dateStart", *opts.DateStart)
		}
		if opts.DateEnd != nil {
			query.Set("dateEnd", *opts.DateEnd)
		}
	}
	var out *UnansweredPhraseGroup
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeKnowledgebaseUnansweredGroupsOptions struct {
	App       *string
	DateStart *string
	DateEnd   *string
}

// GetKnowledgeKnowledgebaseUnansweredGroups calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/unanswered/groups endpoint.
// Get knowledge base unanswered groups
func GetKnowledgeKnowledgebaseUnansweredGroups(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	opts *GetKnowledgeKnowledgebaseUnansweredGroupsOptions,
) (*UnansweredGroups, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/unanswered/groups"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	if opts != nil {
		if opts.App != nil {
			query.Set("app", *opts.App)
		}
		if opts.DateStart != nil {
			query.Set("dateStart", *opts.DateStart)
		}
		if opts.DateEnd != nil {
			query.Set("dateEnd", *opts.DateEnd)
		}
	}
	var out *UnansweredGroups
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseUploadsUrlsJob calls the GET /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/uploads/urls/jobs/{jobId} endpoint.
// Get content upload from URL job status
func GetKnowledgeKnowledgebaseUploadsUrlsJob(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	jobId string,
) (*GetUploadSourceUrlJobStatusResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/uploads/urls/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *GetUploadSourceUrlJobStatusResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeKnowledgebasesOptions struct {
	Before       *string
	After        *string
	Limit        *string
	PageSize     *string
	Name         *string
	CoreLanguage *string
	Published    *bool
	SortBy       *string
	SortOrder    *string
}

// GetKnowledgeKnowledgebases calls the GET /api/v2/knowledge/knowledgebases endpoint.
// Get knowledge bases
func GetKnowledgeKnowledgebases(
	ctx context.Context,
	c *client.Client,
	opts *GetKnowledgeKnowledgebasesOptions,
) (*KnowledgeBaseListing, error) {
	path := "/api/v2/knowledge/knowledgebases"

	query := url.Values{}
	if opts != nil {
		if opts.Before != nil {
			query.Set("before", *opts.Before)
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.Limit != nil {
			query.Set("limit", *opts.Limit)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.CoreLanguage != nil {
			query.Set("coreLanguage", *opts.CoreLanguage)
		}
		if opts.Published != nil {
			query.Set("published", fmt.Sprint(*opts.Published))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *KnowledgeBaseListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeSetting calls the GET /api/v2/knowledge/settings/{knowledgeSettingId} endpoint.
// Get Knowledge setting.
func GetKnowledgeSetting(
	ctx context.Context,
	c *client.Client,
	knowledgeSettingId string,
) (*KnowledgeSettingsResponse, error) {
	path := "/api/v2/knowledge/settings/{knowledgeSettingId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeSettingId"+"}", url.PathEscape(fmt.Sprint(knowledgeSettingId)))

	query := url.Values{}
	var out *KnowledgeSettingsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeSettingsOptions struct {
	Before    *string
	After     *string
	PageSize  *string
	Name      *string
	SourceId  *string
	SortBy    *string
	SortOrder *string
}

// GetKnowledgeSettings calls the GET /api/v2/knowledge/settings endpoint.
// Get Knowledge settings.
func GetKnowledgeSettings(
	ctx context.Context,
	c *client.Client,
	opts *GetKnowledgeSettingsOptions,
) (*KnowledgeSettingListing, error) {
	path := "/api/v2/knowledge/settings"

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
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.SourceId != nil {
			query.Set("sourceId", *opts.SourceId)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *KnowledgeSettingListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeSourceOptions struct {
	Expand []string
}

// GetKnowledgeSource calls the GET /api/v2/knowledge/sources/{sourceId} endpoint.
// Get source
func GetKnowledgeSource(
	ctx context.Context,
	c *client.Client,
	sourceId string,
	opts *GetKnowledgeSourceOptions,
) (*V3SourceExpandableResponse, error) {
	path := "/api/v2/knowledge/sources/{sourceId}"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *V3SourceExpandableResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeSourceSynchronization calls the GET /api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId} endpoint.
// Get a specific synchronization of a source.
func GetKnowledgeSourceSynchronization(
	ctx context.Context,
	c *client.Client,
	sourceId string,
	synchronizationId string,
) (*V3Synchronization, error) {
	path := "/api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId}"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))
	path = strings.ReplaceAll(path, "{"+"synchronizationId"+"}", url.PathEscape(fmt.Sprint(synchronizationId)))

	query := url.Values{}
	var out *V3Synchronization
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeSourceSynchronizationDeletion calls the GET /api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId}/deletions/{fileId} endpoint.
// Get a deletion entry associated with the synchronization
func GetKnowledgeSourceSynchronizationDeletion(
	ctx context.Context,
	c *client.Client,
	sourceId string,
	synchronizationId string,
	fileId string,
) (*V3SynchronizationDeletion, error) {
	path := "/api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId}/deletions/{fileId}"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))
	path = strings.ReplaceAll(path, "{"+"synchronizationId"+"}", url.PathEscape(fmt.Sprint(synchronizationId)))
	path = strings.ReplaceAll(path, "{"+"fileId"+"}", url.PathEscape(fmt.Sprint(fileId)))

	query := url.Values{}
	var out *V3SynchronizationDeletion
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeSourceSynchronizationDeletionsOptions struct {
	Before   *string
	After    *string
	PageSize *string
}

// GetKnowledgeSourceSynchronizationDeletions calls the GET /api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId}/deletions endpoint.
// Get deletion entries associated with the synchronization.
func GetKnowledgeSourceSynchronizationDeletions(
	ctx context.Context,
	c *client.Client,
	sourceId string,
	synchronizationId string,
	opts *GetKnowledgeSourceSynchronizationDeletionsOptions,
) (*V3SynchronizationDeletionListing, error) {
	path := "/api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId}/deletions"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))
	path = strings.ReplaceAll(path, "{"+"synchronizationId"+"}", url.PathEscape(fmt.Sprint(synchronizationId)))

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
	}
	var out *V3SynchronizationDeletionListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeSourceSynchronizationUpload calls the GET /api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId}/uploads/{fileId} endpoint.
// Get a file upload entry associated with the synchronization
func GetKnowledgeSourceSynchronizationUpload(
	ctx context.Context,
	c *client.Client,
	sourceId string,
	synchronizationId string,
	fileId string,
) (*V3SynchronizationUpload, error) {
	path := "/api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId}/uploads/{fileId}"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))
	path = strings.ReplaceAll(path, "{"+"synchronizationId"+"}", url.PathEscape(fmt.Sprint(synchronizationId)))
	path = strings.ReplaceAll(path, "{"+"fileId"+"}", url.PathEscape(fmt.Sprint(fileId)))

	query := url.Values{}
	var out *V3SynchronizationUpload
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeSourceSynchronizationUploadsOptions struct {
	Before   *string
	After    *string
	PageSize *string
}

// GetKnowledgeSourceSynchronizationUploads calls the GET /api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId}/uploads endpoint.
// Get file upload entries associated with the synchronization
func GetKnowledgeSourceSynchronizationUploads(
	ctx context.Context,
	c *client.Client,
	sourceId string,
	synchronizationId string,
	opts *GetKnowledgeSourceSynchronizationUploadsOptions,
) (*V3SynchronizationUploadListing, error) {
	path := "/api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId}/uploads"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))
	path = strings.ReplaceAll(path, "{"+"synchronizationId"+"}", url.PathEscape(fmt.Sprint(synchronizationId)))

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
	}
	var out *V3SynchronizationUploadListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeSourceSynchronizationsOptions struct {
	Before   *string
	After    *string
	PageSize *string
}

// GetKnowledgeSourceSynchronizations calls the GET /api/v2/knowledge/sources/{sourceId}/synchronizations endpoint.
// Get synchronizations of a source.
func GetKnowledgeSourceSynchronizations(
	ctx context.Context,
	c *client.Client,
	sourceId string,
	opts *GetKnowledgeSourceSynchronizationsOptions,
) (*V3SynchronizationListing, error) {
	path := "/api/v2/knowledge/sources/{sourceId}/synchronizations"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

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
	}
	var out *V3SynchronizationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeSourcesOptions struct {
	Expand []string
}

// GetKnowledgeSources calls the GET /api/v2/knowledge/sources endpoint.
// List sources
func GetKnowledgeSources(
	ctx context.Context,
	c *client.Client,
	opts *GetKnowledgeSourcesOptions,
) (*V3SourceExpandableListing, error) {
	path := "/api/v2/knowledge/sources"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *V3SourceExpandableListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeSourcesSynchronizationsOptions struct {
	Before   *string
	After    *string
	PageSize *string
}

// GetKnowledgeSourcesSynchronizations calls the GET /api/v2/knowledge/sources/synchronizations endpoint.
// Get synchronizations of all sources of the organization.
func GetKnowledgeSourcesSynchronizations(
	ctx context.Context,
	c *client.Client,
	opts *GetKnowledgeSourcesSynchronizationsOptions,
) (*V3SynchronizationListing, error) {
	path := "/api/v2/knowledge/sources/synchronizations"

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
	}
	var out *V3SynchronizationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetKnowledgeSourcesTagsOptions struct {
	PageNumber *int
	PageSize   *int
	TagName    *string
	SourceIds  *string
}

// GetKnowledgeSourcesTags calls the GET /api/v2/knowledge/sources/tags endpoint.
// Get tags across sources for the organization
func GetKnowledgeSourcesTags(
	ctx context.Context,
	c *client.Client,
	opts *GetKnowledgeSourcesTagsOptions,
) (*OrgV3SourcesTagsResponse, error) {
	path := "/api/v2/knowledge/sources/tags"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.TagName != nil {
			query.Set("tagName", *opts.TagName)
		}
		if opts.SourceIds != nil {
			query.Set("sourceIds", *opts.SourceIds)
		}
	}
	var out *OrgV3SourcesTagsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeSourcesTagsAllPages fetches all pages from GetKnowledgeSourcesTags and concatenates Entities into a single *OrgV3SourcesTagsResponse.
func GetKnowledgeSourcesTagsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetKnowledgeSourcesTagsOptions,
) (*OrgV3SourcesTagsResponse, error) {
	var reqOpts GetKnowledgeSourcesTagsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetKnowledgeSourcesTags(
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

		nextPage, err := GetKnowledgeSourcesTags(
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

type GetKnowledgeSourcesTagsGroupedOptions struct {
	PageNumber *int
	PageSize   *int
	TagName    *string
}

// GetKnowledgeSourcesTagsGrouped calls the GET /api/v2/knowledge/sources/tags/grouped endpoint.
// Get tags grouped by source for the organization
func GetKnowledgeSourcesTagsGrouped(
	ctx context.Context,
	c *client.Client,
	opts *GetKnowledgeSourcesTagsGroupedOptions,
) (*V3SourceTagsGroupedResponse, error) {
	path := "/api/v2/knowledge/sources/tags/grouped"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.TagName != nil {
			query.Set("tagName", *opts.TagName)
		}
	}
	var out *V3SourceTagsGroupedResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeSourcesTagsGroupedAllPages fetches all pages from GetKnowledgeSourcesTagsGrouped and concatenates Entities into a single *V3SourceTagsGroupedResponse.
func GetKnowledgeSourcesTagsGroupedAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetKnowledgeSourcesTagsGroupedOptions,
) (*V3SourceTagsGroupedResponse, error) {
	var reqOpts GetKnowledgeSourcesTagsGroupedOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetKnowledgeSourcesTagsGrouped(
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

		nextPage, err := GetKnowledgeSourcesTagsGrouped(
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

// PatchKnowledgeConnection calls the PATCH /api/v2/knowledge/connections/{connectionId} endpoint.
// Update connection
func PatchKnowledgeConnection(
	ctx context.Context,
	c *client.Client,
	connectionId string,
	body *ConnectionUpdateRequest,
) (*ConnectionResponse, error) {
	path := "/api/v2/knowledge/connections/{connectionId}"
	path = strings.ReplaceAll(path, "{"+"connectionId"+"}", url.PathEscape(fmt.Sprint(connectionId)))

	query := url.Values{}
	var out *ConnectionResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchKnowledgeGuestSessionDocumentsSearchSearchId calls the PATCH /api/v2/knowledge/guest/sessions/{sessionId}/documents/search/{searchId} endpoint.
// Update search result.
func PatchKnowledgeGuestSessionDocumentsSearchSearchId(
	ctx context.Context,
	c *client.Client,
	sessionId string,
	searchId string,
	body *SearchUpdateRequest,
) error {
	path := "/api/v2/knowledge/guest/sessions/{sessionId}/documents/search/{searchId}"
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))
	path = strings.ReplaceAll(path, "{"+"searchId"+"}", url.PathEscape(fmt.Sprint(searchId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchKnowledgeKnowledgebase calls the PATCH /api/v2/knowledge/knowledgebases/{knowledgeBaseId} endpoint.
// Update knowledge base
func PatchKnowledgeKnowledgebase(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	body *KnowledgeBaseUpdateRequest,
) (*KnowledgeBase, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	var out *KnowledgeBase
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchKnowledgeKnowledgebaseCategory calls the PATCH /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/categories/{categoryId} endpoint.
// Update category
func PatchKnowledgeKnowledgebaseCategory(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	categoryId string,
	body *CategoryUpdateRequest,
) (*CategoryResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/categories/{categoryId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"categoryId"+"}", url.PathEscape(fmt.Sprint(categoryId)))

	query := url.Values{}
	var out *CategoryResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchKnowledgeKnowledgebaseChunksSearchSearchId calls the PATCH /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/chunks/search/{searchId} endpoint.
// Register chunk search result.
func PatchKnowledgeKnowledgebaseChunksSearchSearchId(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	searchId string,
	body *ChunkSearchRegisterRequest,
) error {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/chunks/search/{searchId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"searchId"+"}", url.PathEscape(fmt.Sprint(searchId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchKnowledgeKnowledgebaseDocument calls the PATCH /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId} endpoint.
// Update document.
func PatchKnowledgeKnowledgebaseDocument(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
	body *KnowledgeDocumentReq,
) (*KnowledgeDocumentResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	var out *KnowledgeDocumentResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchKnowledgeKnowledgebaseDocumentFeedbackFeedbackId calls the PATCH /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/feedback/{feedbackId} endpoint.
// Update feedback on a document
func PatchKnowledgeKnowledgebaseDocumentFeedbackFeedbackId(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
	feedbackId string,
	body *KnowledgeDocumentFeedbackUpdateRequest,
) (*KnowledgeDocumentFeedbackResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/feedback/{feedbackId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))
	path = strings.ReplaceAll(path, "{"+"feedbackId"+"}", url.PathEscape(fmt.Sprint(feedbackId)))

	query := url.Values{}
	var out *KnowledgeDocumentFeedbackResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchKnowledgeKnowledgebaseDocumentVariation calls the PATCH /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/variations/{documentVariationId} endpoint.
// Update a variation for a document.
func PatchKnowledgeKnowledgebaseDocumentVariation(
	ctx context.Context,
	c *client.Client,
	documentVariationId string,
	documentId string,
	knowledgeBaseId string,
	body *DocumentVariationRequest,
) (*DocumentVariationResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/variations/{documentVariationId}"
	path = strings.ReplaceAll(path, "{"+"documentVariationId"+"}", url.PathEscape(fmt.Sprint(documentVariationId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	var out *DocumentVariationResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchKnowledgeKnowledgebaseDocumentsSearchSearchId calls the PATCH /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/search/{searchId} endpoint.
// Update search result.
func PatchKnowledgeKnowledgebaseDocumentsSearchSearchId(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	searchId string,
	body *SearchUpdateRequest,
) error {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/search/{searchId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"searchId"+"}", url.PathEscape(fmt.Sprint(searchId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchKnowledgeKnowledgebaseImportJob calls the PATCH /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/import/jobs/{importJobId} endpoint.
// Start import job
func PatchKnowledgeKnowledgebaseImportJob(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	importJobId string,
	body *ImportStatusRequest,
) (*KnowledgeImportJobResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/import/jobs/{importJobId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"importJobId"+"}", url.PathEscape(fmt.Sprint(importJobId)))

	query := url.Values{}
	var out *KnowledgeImportJobResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchKnowledgeKnowledgebaseLabel calls the PATCH /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/labels/{labelId} endpoint.
// Update label
func PatchKnowledgeKnowledgebaseLabel(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	labelId string,
	body *LabelUpdateRequest,
) (*LabelResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/labels/{labelId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"labelId"+"}", url.PathEscape(fmt.Sprint(labelId)))

	query := url.Values{}
	var out *LabelResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchKnowledgeKnowledgebaseParseJob calls the PATCH /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/parse/jobs/{parseJobId} endpoint.
// Send update to the parse operation
func PatchKnowledgeKnowledgebaseParseJob(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	parseJobId string,
	body *KnowledgeParseJobRequestPatch,
) error {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/parse/jobs/{parseJobId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"parseJobId"+"}", url.PathEscape(fmt.Sprint(parseJobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchKnowledgeKnowledgebaseSynchronizeJob calls the PATCH /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/synchronize/jobs/{syncJobId} endpoint.
// Update synchronization job
func PatchKnowledgeKnowledgebaseSynchronizeJob(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	syncJobId string,
	body *SyncStatusRequest,
) (*KnowledgeSyncJobResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/synchronize/jobs/{syncJobId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"syncJobId"+"}", url.PathEscape(fmt.Sprint(syncJobId)))

	query := url.Values{}
	var out *KnowledgeSyncJobResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchKnowledgeKnowledgebaseUnansweredGroupPhrasegroup calls the PATCH /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/unanswered/groups/{groupId}/phrasegroups/{phraseGroupId} endpoint.
// Update a Knowledge base unanswered phrase group
func PatchKnowledgeKnowledgebaseUnansweredGroupPhrasegroup(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	groupId string,
	phraseGroupId string,
	body *UnansweredPhraseGroupPatchRequestBody,
) (*UnansweredPhraseGroupUpdateResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/unanswered/groups/{groupId}/phrasegroups/{phraseGroupId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))
	path = strings.ReplaceAll(path, "{"+"phraseGroupId"+"}", url.PathEscape(fmt.Sprint(phraseGroupId)))

	query := url.Values{}
	var out *UnansweredPhraseGroupUpdateResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchKnowledgeSetting calls the PATCH /api/v2/knowledge/settings/{knowledgeSettingId} endpoint.
// Update Knowledge setting.
func PatchKnowledgeSetting(
	ctx context.Context,
	c *client.Client,
	knowledgeSettingId string,
	body *KnowledgeSettingsRequest,
) (*KnowledgeSettingsResponse, error) {
	path := "/api/v2/knowledge/settings/{knowledgeSettingId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeSettingId"+"}", url.PathEscape(fmt.Sprint(knowledgeSettingId)))

	query := url.Values{}
	var out *KnowledgeSettingsResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchKnowledgeSourceSynchronization calls the PATCH /api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId} endpoint.
// Update synchronization.
func PatchKnowledgeSourceSynchronization(
	ctx context.Context,
	c *client.Client,
	sourceId string,
	synchronizationId string,
	body *V3SynchronizationUpdateRequest,
) (*V3Synchronization, error) {
	path := "/api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId}"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))
	path = strings.ReplaceAll(path, "{"+"synchronizationId"+"}", url.PathEscape(fmt.Sprint(synchronizationId)))

	query := url.Values{}
	var out *V3Synchronization
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeConnections calls the POST /api/v2/knowledge/connections endpoint.
// Create new connection
func PostKnowledgeConnections(
	ctx context.Context,
	c *client.Client,
	body *ConnectionCreateRequest,
) (*ConnectionCreateResponse, error) {
	path := "/api/v2/knowledge/connections"

	query := url.Values{}
	var out *ConnectionCreateResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeDocumentuploads calls the POST /api/v2/knowledge/documentuploads endpoint.
// Creates a presigned URL for uploading a knowledge import file with a set of documents
func PostKnowledgeDocumentuploads(
	ctx context.Context,
	c *client.Client,
	body *UploadUrlRequest,
) (*UploadUrlResponse, error) {
	path := "/api/v2/knowledge/documentuploads"

	query := url.Values{}
	var out *UploadUrlResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeGuestSessionDocumentCopies calls the POST /api/v2/knowledge/guest/sessions/{sessionId}/documents/{documentId}/copies endpoint.
// Indicate that the document was copied by the user.
func PostKnowledgeGuestSessionDocumentCopies(
	ctx context.Context,
	c *client.Client,
	sessionId string,
	documentId string,
	body *KnowledgeGuestDocumentCopy,
) error {
	path := "/api/v2/knowledge/guest/sessions/{sessionId}/documents/{documentId}/copies"
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostKnowledgeGuestSessionDocumentFeedback calls the POST /api/v2/knowledge/guest/sessions/{sessionId}/documents/{documentId}/feedback endpoint.
// Give feedback on a document
func PostKnowledgeGuestSessionDocumentFeedback(
	ctx context.Context,
	c *client.Client,
	sessionId string,
	documentId string,
	body *KnowledgeGuestDocumentFeedback,
) (*KnowledgeGuestDocumentFeedback, error) {
	path := "/api/v2/knowledge/guest/sessions/{sessionId}/documents/{documentId}/feedback"
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	var out *KnowledgeGuestDocumentFeedback
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeGuestSessionDocumentViews calls the POST /api/v2/knowledge/guest/sessions/{sessionId}/documents/{documentId}/views endpoint.
// Create view event for a document.
func PostKnowledgeGuestSessionDocumentViews(
	ctx context.Context,
	c *client.Client,
	sessionId string,
	documentId string,
	body *KnowledgeGuestDocumentView,
) error {
	path := "/api/v2/knowledge/guest/sessions/{sessionId}/documents/{documentId}/views"
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostKnowledgeGuestSessionDocumentsAnswers calls the POST /api/v2/knowledge/guest/sessions/{sessionId}/documents/answers endpoint.
// Answer documents.
func PostKnowledgeGuestSessionDocumentsAnswers(
	ctx context.Context,
	c *client.Client,
	sessionId string,
	body *KnowledgeDocumentsAnswerFilter,
) (*KnowledgeGuestAnswerDocumentsResponse, error) {
	path := "/api/v2/knowledge/guest/sessions/{sessionId}/documents/answers"
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))

	query := url.Values{}
	var out *KnowledgeGuestAnswerDocumentsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeGuestSessionDocumentsPresentations calls the POST /api/v2/knowledge/guest/sessions/{sessionId}/documents/presentations endpoint.
// Indicate that documents were presented to the user.
func PostKnowledgeGuestSessionDocumentsPresentations(
	ctx context.Context,
	c *client.Client,
	sessionId string,
	body *KnowledgeGuestDocumentPresentation,
) error {
	path := "/api/v2/knowledge/guest/sessions/{sessionId}/documents/presentations"
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

type PostKnowledgeGuestSessionDocumentsSearchOptions struct {
	Expand []string
}

// PostKnowledgeGuestSessionDocumentsSearch calls the POST /api/v2/knowledge/guest/sessions/{sessionId}/documents/search endpoint.
// Search the documents in a guest session.
func PostKnowledgeGuestSessionDocumentsSearch(
	ctx context.Context,
	c *client.Client,
	sessionId string,
	body *KnowledgeDocumentGuestSearchRequest,
	opts *PostKnowledgeGuestSessionDocumentsSearchOptions,
) (*KnowledgeDocumentGuestSearch, error) {
	path := "/api/v2/knowledge/guest/sessions/{sessionId}/documents/search"
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *KnowledgeDocumentGuestSearch
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeGuestSessionDocumentsSearchSuggestions calls the POST /api/v2/knowledge/guest/sessions/{sessionId}/documents/search/suggestions endpoint.
// Query the knowledge documents to provide suggestions for auto completion.
func PostKnowledgeGuestSessionDocumentsSearchSuggestions(
	ctx context.Context,
	c *client.Client,
	sessionId string,
	body *KnowledgeGuestDocumentSuggestionRequest,
) (*KnowledgeGuestDocumentSuggestion, error) {
	path := "/api/v2/knowledge/guest/sessions/{sessionId}/documents/search/suggestions"
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))

	query := url.Values{}
	var out *KnowledgeGuestDocumentSuggestion
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeGuestSessions calls the POST /api/v2/knowledge/guest/sessions endpoint.
// Create guest session
func PostKnowledgeGuestSessions(
	ctx context.Context,
	c *client.Client,
	body *KnowledgeGuestSession,
) (*KnowledgeGuestSession, error) {
	path := "/api/v2/knowledge/guest/sessions"

	query := url.Values{}
	var out *KnowledgeGuestSession
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseCategories calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/categories endpoint.
// Create new category
func PostKnowledgeKnowledgebaseCategories(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	body *CategoryCreateRequest,
) (*CategoryResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/categories"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	var out *CategoryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseChunksSearch calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/chunks/search endpoint.
// Search for chunks in a knowledge base
func PostKnowledgeKnowledgebaseChunksSearch(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	body *KnowledgeDocumentChunkRequest,
) (*KnowledgeDocumentChunkResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/chunks/search"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	var out *KnowledgeDocumentChunkResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseDocumentCopies calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/copies endpoint.
// Indicate that the document was copied by the user.
func PostKnowledgeKnowledgebaseDocumentCopies(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
	body *KnowledgeDocumentCopy,
) error {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/copies"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostKnowledgeKnowledgebaseDocumentFeedback calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/feedback endpoint.
// Give feedback on a document
func PostKnowledgeKnowledgebaseDocumentFeedback(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
	body *KnowledgeDocumentFeedback,
) (*KnowledgeDocumentFeedbackResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/feedback"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	var out *KnowledgeDocumentFeedbackResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseDocumentVariations calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/variations endpoint.
// Create a variation for a document.
func PostKnowledgeKnowledgebaseDocumentVariations(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
	body *DocumentVariationRequest,
) (*DocumentVariationResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/variations"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	var out *DocumentVariationResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseDocumentVersions calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/versions endpoint.
// Creates or restores a document version.
func PostKnowledgeKnowledgebaseDocumentVersions(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
	body *KnowledgeDocumentVersion,
) (*KnowledgeDocumentVersion, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/versions"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	var out *KnowledgeDocumentVersion
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseDocumentViews calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/views endpoint.
// Create view for a document.
func PostKnowledgeKnowledgebaseDocumentViews(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
	body *KnowledgeDocumentView,
) error {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/views"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostKnowledgeKnowledgebaseDocuments calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents endpoint.
// Create document.
func PostKnowledgeKnowledgebaseDocuments(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	body *KnowledgeDocumentReq,
) (*KnowledgeDocumentResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	var out *KnowledgeDocumentResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseDocumentsAnswers calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/answers endpoint.
// Answer documents.
func PostKnowledgeKnowledgebaseDocumentsAnswers(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	body *KnowledgeDocumentsAnswerFilter,
) (*KnowledgeAnswerDocumentsResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/answers"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	var out *KnowledgeAnswerDocumentsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseDocumentsBulkRemove calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/bulk/remove endpoint.
// Bulk remove documents.
func PostKnowledgeKnowledgebaseDocumentsBulkRemove(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	body *KnowledgeDocumentBulkRemoveRequest,
) (*BulkResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/bulk/remove"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	var out *BulkResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseDocumentsBulkUpdate calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/bulk/update endpoint.
// Bulk update documents.
func PostKnowledgeKnowledgebaseDocumentsBulkUpdate(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	body *KnowledgeDocumentBulkUpdateRequest,
) (*BulkResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/bulk/update"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	var out *BulkResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseDocumentsPresentations calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/presentations endpoint.
// Indicate that documents were presented to the user.
func PostKnowledgeKnowledgebaseDocumentsPresentations(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	body *KnowledgeDocumentPresentation,
) error {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/presentations"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

type PostKnowledgeKnowledgebaseDocumentsQueryOptions struct {
	Expand []string
}

// PostKnowledgeKnowledgebaseDocumentsQuery calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/query endpoint.
// Query for knowledge documents.
func PostKnowledgeKnowledgebaseDocumentsQuery(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	body *KnowledgeDocumentQuery,
	opts *PostKnowledgeKnowledgebaseDocumentsQueryOptions,
) (*KnowledgeDocumentQueryResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/query"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *KnowledgeDocumentQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostKnowledgeKnowledgebaseDocumentsSearchOptions struct {
	Expand []string
}

// PostKnowledgeKnowledgebaseDocumentsSearch calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/search endpoint.
// Search the documents in a knowledge base.
func PostKnowledgeKnowledgebaseDocumentsSearch(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	body *KnowledgeDocumentSearchRequest,
	opts *PostKnowledgeKnowledgebaseDocumentsSearchOptions,
) (*KnowledgeDocumentSearch, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/search"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *KnowledgeDocumentSearch
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseDocumentsSearchSuggestions calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/search/suggestions endpoint.
// Query the knowledge documents to provide suggestions for auto completion.
func PostKnowledgeKnowledgebaseDocumentsSearchSuggestions(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	body *KnowledgeDocumentSuggestionRequest,
) (*KnowledgeDocumentSuggestion, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/search/suggestions"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	var out *KnowledgeDocumentSuggestion
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseDocumentsVersionsBulkAdd calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/versions/bulk/add endpoint.
// Bulk add document versions.
func PostKnowledgeKnowledgebaseDocumentsVersionsBulkAdd(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	body *KnowledgeDocumentBulkVersionAddRequest,
) (*BulkResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/versions/bulk/add"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	var out *BulkResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseExportJobs calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/export/jobs endpoint.
// Create export job
func PostKnowledgeKnowledgebaseExportJobs(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	body *KnowledgeExportJobRequest,
) (*KnowledgeExportJobResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/export/jobs"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	var out *KnowledgeExportJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseImportJobs calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/import/jobs endpoint.
// Create import job
func PostKnowledgeKnowledgebaseImportJobs(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	body *KnowledgeImportJobRequest,
) (*KnowledgeImportJobResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/import/jobs"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	var out *KnowledgeImportJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseLabels calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/labels endpoint.
// Create new label
func PostKnowledgeKnowledgebaseLabels(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	body *LabelCreateRequest,
) (*LabelResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/labels"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	var out *LabelResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseParseJobImport calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/parse/jobs/{parseJobId}/import endpoint.
// Import the parsed articles
func PostKnowledgeKnowledgebaseParseJobImport(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	parseJobId string,
	body *KnowledgeParseJobRequestImport,
) error {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/parse/jobs/{parseJobId}/import"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"parseJobId"+"}", url.PathEscape(fmt.Sprint(parseJobId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostKnowledgeKnowledgebaseParseJobs calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/parse/jobs endpoint.
// Create parse job
func PostKnowledgeKnowledgebaseParseJobs(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	body *KnowledgeParseJobRequest,
) (*KnowledgeParseJobResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/parse/jobs"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	var out *KnowledgeParseJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseSourcesSalesforce calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/salesforce endpoint.
// Create Salesforce Knowledge integration source
func PostKnowledgeKnowledgebaseSourcesSalesforce(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	body *SalesforceSourceRequest,
) (*KnowledgeSyncJobResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/salesforce"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	var out *KnowledgeSyncJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseSourcesSalesforceSourceIdSync calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/salesforce/{sourceId}/sync endpoint.
// Start sync on Salesforce Knowledge integration source
func PostKnowledgeKnowledgebaseSourcesSalesforceSourceIdSync(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	sourceId string,
	body *KnowledgeSyncRequest,
) (*SourceSyncResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/salesforce/{sourceId}/sync"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	var out *SourceSyncResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseSourcesServicenow calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/servicenow endpoint.
// Create ServiceNow Knowledge integration source
func PostKnowledgeKnowledgebaseSourcesServicenow(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	body *ServiceNowSourceRequest,
) (*KnowledgeSyncJobResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/servicenow"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	var out *KnowledgeSyncJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseSourcesServicenowSourceIdSync calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/servicenow/{sourceId}/sync endpoint.
// Start synchronization on ServiceNow Knowledge integration source
func PostKnowledgeKnowledgebaseSourcesServicenowSourceIdSync(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	sourceId string,
	body *KnowledgeSyncRequest,
) (*SourceSyncResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/servicenow/{sourceId}/sync"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	var out *SourceSyncResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseSynchronizeJobs calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/synchronize/jobs endpoint.
// Create synchronization job
func PostKnowledgeKnowledgebaseSynchronizeJobs(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	body *KnowledgeSyncJobRequest,
) (*KnowledgeSyncJobResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/synchronize/jobs"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	var out *KnowledgeSyncJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseUploadsUrlsJobs calls the POST /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/uploads/urls/jobs endpoint.
// Create content upload from URL job
func PostKnowledgeKnowledgebaseUploadsUrlsJobs(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	body *CreateUploadSourceUrlJobRequest,
) (*CreateUploadSourceUrlJobResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/uploads/urls/jobs"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	var out *CreateUploadSourceUrlJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebases calls the POST /api/v2/knowledge/knowledgebases endpoint.
// Create new knowledge base
func PostKnowledgeKnowledgebases(
	ctx context.Context,
	c *client.Client,
	body *KnowledgeBaseCreateRequest,
) (*KnowledgeBase, error) {
	path := "/api/v2/knowledge/knowledgebases"

	query := url.Values{}
	var out *KnowledgeBase
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeSearch calls the POST /api/v2/knowledge/search endpoint.
// Get Knowledge Search
func PostKnowledgeSearch(
	ctx context.Context,
	c *client.Client,
	body *KnowledgeSourcesSearchRequest,
) (*KnowledgeSourcesSearchResponse, error) {
	path := "/api/v2/knowledge/search"

	query := url.Values{}
	var out *KnowledgeSourcesSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeSearchPreview calls the POST /api/v2/knowledge/search/preview endpoint.
// Get Knowledge Search Preview
func PostKnowledgeSearchPreview(
	ctx context.Context,
	c *client.Client,
	body *KnowledgeSearchPreviewRequest,
) (*KnowledgeSearchPreviewResponse, error) {
	path := "/api/v2/knowledge/search/preview"

	query := url.Values{}
	var out *KnowledgeSearchPreviewResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeSettings calls the POST /api/v2/knowledge/settings endpoint.
// Create Knowledge setting.
func PostKnowledgeSettings(
	ctx context.Context,
	c *client.Client,
	body *KnowledgeSettingsRequest,
) (*KnowledgeSettingsResponse, error) {
	path := "/api/v2/knowledge/settings"

	query := url.Values{}
	var out *KnowledgeSettingsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeSourceSynchronizationDeletions calls the POST /api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId}/deletions endpoint.
// Mark a previously synced file for deletion in the synchronization.
func PostKnowledgeSourceSynchronizationDeletions(
	ctx context.Context,
	c *client.Client,
	sourceId string,
	synchronizationId string,
	body *V3SynchronizationFileDeletionRequest,
) (*V3SynchronizationDeletion, error) {
	path := "/api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId}/deletions"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))
	path = strings.ReplaceAll(path, "{"+"synchronizationId"+"}", url.PathEscape(fmt.Sprint(synchronizationId)))

	query := url.Values{}
	var out *V3SynchronizationDeletion
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeSourceSynchronizationUploads calls the POST /api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId}/uploads endpoint.
// Create presigned URL for uploading a file in the synchronization.
func PostKnowledgeSourceSynchronizationUploads(
	ctx context.Context,
	c *client.Client,
	sourceId string,
	synchronizationId string,
	body *V3SynchronizationUploadUrlRequest,
) (*V3SynchronizationUploadUrlResponse, error) {
	path := "/api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId}/uploads"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))
	path = strings.ReplaceAll(path, "{"+"synchronizationId"+"}", url.PathEscape(fmt.Sprint(synchronizationId)))

	query := url.Values{}
	var out *V3SynchronizationUploadUrlResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeSourceSynchronizations calls the POST /api/v2/knowledge/sources/{sourceId}/synchronizations endpoint.
// Start a manual synchronization from a source.
func PostKnowledgeSourceSynchronizations(
	ctx context.Context,
	c *client.Client,
	sourceId string,
	body *V3StartManualSyncRequest,
) (*V3Synchronization, error) {
	path := "/api/v2/knowledge/sources/{sourceId}/synchronizations"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	var out *V3Synchronization
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeSources calls the POST /api/v2/knowledge/sources endpoint.
// Create a new source
func PostKnowledgeSources(
	ctx context.Context,
	c *client.Client,
	body *V3SourceCreateRequest,
) (*V3SourceDetailedResponse, error) {
	path := "/api/v2/knowledge/sources"

	query := url.Values{}
	var out *V3SourceDetailedResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeSourcesFilesCounts calls the POST /api/v2/knowledge/sources/files/counts endpoint.
// Get per-source file counts for the selected tag filter
func PostKnowledgeSourcesFilesCounts(
	ctx context.Context,
	c *client.Client,
	body *V3SourceFileCountsRequest,
) (*V3SourceFileCountsResponse, error) {
	path := "/api/v2/knowledge/sources/files/counts"

	query := url.Values{}
	var out *V3SourceFileCountsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutKnowledgeKnowledgebaseSourcesSalesforceSourceId calls the PUT /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/salesforce/{sourceId} endpoint.
// Update Salesforce Knowledge integration source
func PutKnowledgeKnowledgebaseSourcesSalesforceSourceId(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	sourceId string,
	body *SalesforceSourceRequest,
) (*SalesforceSourceResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/salesforce/{sourceId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	var out *SalesforceSourceResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutKnowledgeKnowledgebaseSourcesServicenowSourceId calls the PUT /api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/servicenow/{sourceId} endpoint.
// Update ServiceNow Knowledge integration source
func PutKnowledgeKnowledgebaseSourcesServicenowSourceId(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	sourceId string,
	body *ServiceNowSourceRequest,
) (*ServiceNowSourceResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/servicenow/{sourceId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	var out *ServiceNowSourceResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutKnowledgeSource calls the PUT /api/v2/knowledge/sources/{sourceId} endpoint.
// Update the source
func PutKnowledgeSource(
	ctx context.Context,
	c *client.Client,
	sourceId string,
	body *V3SourceUpdateRequest,
) (*V3SourceDetailedResponse, error) {
	path := "/api/v2/knowledge/sources/{sourceId}"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	var out *V3SourceDetailedResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
