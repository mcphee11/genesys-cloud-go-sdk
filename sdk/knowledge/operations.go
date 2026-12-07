package knowledge

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteKnowledgeConnection: Delete connection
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

// DeleteKnowledgeKnowledgebase: Delete knowledge base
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

// DeleteKnowledgeKnowledgebaseCategory: Delete category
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

// DeleteKnowledgeKnowledgebaseDocument: Delete document.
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

// DeleteKnowledgeKnowledgebaseDocumentVariation: Delete a variation for a document.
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

// DeleteKnowledgeKnowledgebaseExportJob: Delete export job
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

// DeleteKnowledgeKnowledgebaseImportJob: Delete import job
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

// DeleteKnowledgeKnowledgebaseLabel: Delete label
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

// DeleteKnowledgeKnowledgebaseSourcesSalesforceSourceId: Delete Salesforce Knowledge integration source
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

// DeleteKnowledgeKnowledgebaseSourcesServicenowSourceId: Delete ServiceNow Knowledge integration source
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

// DeleteKnowledgeKnowledgebaseSynchronizeJob: Delete synchronization job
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

// DeleteKnowledgeSetting: Delete Knowledge setting.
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

// DeleteKnowledgeSource: Delete source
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

// DeleteKnowledgeSourceSynchronizationDeletion: Remove a deletion entry associated with the synchronization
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

// DeleteKnowledgeSourceSynchronizationUpload: Remove a file upload entry associated with the synchronization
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

// GetKnowledgeConnection: Get connection
func GetKnowledgeConnection(
	ctx context.Context,
	c *client.Client,
	connectionId string,
	expand []string,
) (*ConnectionResponse, error) {
	path := "/api/v2/knowledge/connections/{connectionId}"
	path = strings.ReplaceAll(path, "{"+"connectionId"+"}", url.PathEscape(fmt.Sprint(connectionId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *ConnectionResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeConnectionOptions: Get connection options
func GetKnowledgeConnectionOptions(
	ctx context.Context,
	c *client.Client,
	connectionId string,
	after string,
	pageSize string,
	parentId string,
) (*ConnectionOptionListing, error) {
	path := "/api/v2/knowledge/connections/{connectionId}/options"
	path = strings.ReplaceAll(path, "{"+"connectionId"+"}", url.PathEscape(fmt.Sprint(connectionId)))

	query := url.Values{}
	if after != "" {
		query.Set("after", after)
	}
	if pageSize != "" {
		query.Set("pageSize", pageSize)
	}
	if parentId != "" {
		query.Set("parentId", parentId)
	}
	var out *ConnectionOptionListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeConnections: Get connections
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

// GetKnowledgeGuestSessionCategories: Get categories
func GetKnowledgeGuestSessionCategories(
	ctx context.Context,
	c *client.Client,
	sessionId string,
	before string,
	after string,
	pageSize string,
	parentId string,
	isRoot bool,
	name string,
	sortBy string,
	expand string,
	includeDocumentCount bool,
) (*GuestCategoryResponseListing, error) {
	path := "/api/v2/knowledge/guest/sessions/{sessionId}/categories"
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))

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
	if parentId != "" {
		query.Set("parentId", parentId)
	}
	query.Set("isRoot", fmt.Sprint(isRoot))
	if name != "" {
		query.Set("name", name)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if expand != "" {
		query.Set("expand", expand)
	}
	query.Set("includeDocumentCount", fmt.Sprint(includeDocumentCount))
	var out *GuestCategoryResponseListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeGuestSessionDocument: Get a knowledge document by ID.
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

// GetKnowledgeGuestSessionDocuments: Get documents.
func GetKnowledgeGuestSessionDocuments(
	ctx context.Context,
	c *client.Client,
	sessionId string,
	categoryId []string,
	pageSize int,
) (*KnowledgeGuestDocumentResponseListing, error) {
	path := "/api/v2/knowledge/guest/sessions/{sessionId}/documents"
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))

	query := url.Values{}
	for _, v := range categoryId {
		if v != "" {
			query.Add("categoryId", v)
		}
	}
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *KnowledgeGuestDocumentResponseListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeIntegrationOptions: Get sync options available for a knowledge-connect integration
func GetKnowledgeIntegrationOptions(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	knowledgeBaseIds []string,
) (*KnowledgeIntegrationOptionsResponse, error) {
	path := "/api/v2/knowledge/integrations/{integrationId}/options"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	for _, v := range knowledgeBaseIds {
		if v != "" {
			query.Add("knowledgeBaseIds", v)
		}
	}
	var out *KnowledgeIntegrationOptionsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebase: Get knowledge base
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

// GetKnowledgeKnowledgebaseCategories: Get categories
func GetKnowledgeKnowledgebaseCategories(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	before string,
	after string,
	pageSize string,
	parentId string,
	isRoot bool,
	name string,
	sortBy string,
	expand string,
	includeDocumentCount bool,
) (*CategoryResponseListing, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/categories"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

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
	if parentId != "" {
		query.Set("parentId", parentId)
	}
	query.Set("isRoot", fmt.Sprint(isRoot))
	if name != "" {
		query.Set("name", name)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if expand != "" {
		query.Set("expand", expand)
	}
	query.Set("includeDocumentCount", fmt.Sprint(includeDocumentCount))
	var out *CategoryResponseListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseCategory: Get category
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

// GetKnowledgeKnowledgebaseDocument: Get document.
func GetKnowledgeKnowledgebaseDocument(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
	expand []string,
	state string,
) (*KnowledgeDocumentResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if state != "" {
		query.Set("state", state)
	}
	var out *KnowledgeDocumentResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseDocumentFeedback: Get a list of feedback records given on a document
func GetKnowledgeKnowledgebaseDocumentFeedback(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
	before string,
	after string,
	pageSize string,
	onlyCommented bool,
	documentVersionId string,
	documentVariationId string,
	appType string,
	queryType string,
	userId string,
	queueId string,
	state string,
) (*KnowledgeDocumentFeedbackResponseListing, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/feedback"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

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
	query.Set("onlyCommented", fmt.Sprint(onlyCommented))
	if documentVersionId != "" {
		query.Set("documentVersionId", documentVersionId)
	}
	if documentVariationId != "" {
		query.Set("documentVariationId", documentVariationId)
	}
	if appType != "" {
		query.Set("appType", appType)
	}
	if queryType != "" {
		query.Set("queryType", queryType)
	}
	if userId != "" {
		query.Set("userId", userId)
	}
	if queueId != "" {
		query.Set("queueId", queueId)
	}
	if state != "" {
		query.Set("state", state)
	}
	var out *KnowledgeDocumentFeedbackResponseListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseDocumentFeedbackFeedbackId: Get a single feedback record given on a document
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

// GetKnowledgeKnowledgebaseDocumentVariation: Get a variation for a document.
func GetKnowledgeKnowledgebaseDocumentVariation(
	ctx context.Context,
	c *client.Client,
	documentVariationId string,
	documentId string,
	knowledgeBaseId string,
	documentState string,
	expand []string,
) (*DocumentVariationResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/variations/{documentVariationId}"
	path = strings.ReplaceAll(path, "{"+"documentVariationId"+"}", url.PathEscape(fmt.Sprint(documentVariationId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	if documentState != "" {
		query.Set("documentState", documentState)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *DocumentVariationResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseDocumentVariations: Get variations for a document.
func GetKnowledgeKnowledgebaseDocumentVariations(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
	before string,
	after string,
	pageSize string,
	documentState string,
	expand []string,
) (*DocumentVariationResponseListing, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/variations"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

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
	if documentState != "" {
		query.Set("documentState", documentState)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *DocumentVariationResponseListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseDocumentVersion: Get document version.
func GetKnowledgeKnowledgebaseDocumentVersion(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
	versionId string,
	expand []string,
) (*KnowledgeDocumentVersion, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/versions/{versionId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *KnowledgeDocumentVersion
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseDocumentVersionVariation: Get variation for the given document version.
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

// GetKnowledgeKnowledgebaseDocumentVersionVariations: Get variations for the given document version.
func GetKnowledgeKnowledgebaseDocumentVersionVariations(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
	versionId string,
	before string,
	after string,
	pageSize string,
) (*KnowledgeDocumentVersionVariationListing, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/versions/{versionId}/variations"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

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
	var out *KnowledgeDocumentVersionVariationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseDocumentVersions: Get document versions.
func GetKnowledgeKnowledgebaseDocumentVersions(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	documentId string,
	before string,
	after string,
	pageSize string,
	expand []string,
) (*KnowledgeDocumentVersionListing, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/{documentId}/versions"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"documentId"+"}", url.PathEscape(fmt.Sprint(documentId)))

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
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *KnowledgeDocumentVersionListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseDocuments: Get documents.
func GetKnowledgeKnowledgebaseDocuments(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	before string,
	after string,
	pageSize string,
	interval string,
	documentId []string,
	categoryId []string,
	includeSubcategories bool,
	includeDrafts bool,
	labelIds []string,
	expand []string,
	externalIds []string,
) (*KnowledgeDocumentResponseListing, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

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
	if interval != "" {
		query.Set("interval", interval)
	}
	for _, v := range documentId {
		if v != "" {
			query.Add("documentId", v)
		}
	}
	for _, v := range categoryId {
		if v != "" {
			query.Add("categoryId", v)
		}
	}
	query.Set("includeSubcategories", fmt.Sprint(includeSubcategories))
	query.Set("includeDrafts", fmt.Sprint(includeDrafts))
	for _, v := range labelIds {
		if v != "" {
			query.Add("labelIds", v)
		}
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	for _, v := range externalIds {
		if v != "" {
			query.Add("externalIds", v)
		}
	}
	var out *KnowledgeDocumentResponseListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseDocumentsFeedback: Get a list of feedback records given on documents in a knowledge base
func GetKnowledgeKnowledgebaseDocumentsFeedback(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	before string,
	after string,
	pageSize string,
	onlyCommented bool,
	documentVersionId string,
	documentVariationId string,
	appType string,
	queryType string,
	userId string,
	queueId string,
	state string,
) (*KnowledgeDocumentFeedbackResponseListing, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/feedback"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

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
	query.Set("onlyCommented", fmt.Sprint(onlyCommented))
	if documentVersionId != "" {
		query.Set("documentVersionId", documentVersionId)
	}
	if documentVariationId != "" {
		query.Set("documentVariationId", documentVariationId)
	}
	if appType != "" {
		query.Set("appType", appType)
	}
	if queryType != "" {
		query.Set("queryType", queryType)
	}
	if userId != "" {
		query.Set("userId", userId)
	}
	if queueId != "" {
		query.Set("queueId", queueId)
	}
	if state != "" {
		query.Set("state", state)
	}
	var out *KnowledgeDocumentFeedbackResponseListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseExportJob: Get export job report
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

// GetKnowledgeKnowledgebaseImportJob: Get import job report
func GetKnowledgeKnowledgebaseImportJob(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	importJobId string,
	expand []string,
) (*KnowledgeImportJobResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/import/jobs/{importJobId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"importJobId"+"}", url.PathEscape(fmt.Sprint(importJobId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *KnowledgeImportJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseLabel: Get label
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

// GetKnowledgeKnowledgebaseLabels: Get labels
func GetKnowledgeKnowledgebaseLabels(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	before string,
	after string,
	pageSize string,
	name string,
	includeDocumentCount bool,
) (*LabelListing, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/labels"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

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
	if name != "" {
		query.Set("name", name)
	}
	query.Set("includeDocumentCount", fmt.Sprint(includeDocumentCount))
	var out *LabelListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseOperations: Get operations
func GetKnowledgeKnowledgebaseOperations(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	before string,
	after string,
	pageSize string,
	userId []string,
	pType []string,
	status []string,
	interval string,
	sourceId []string,
) (*OperationListing, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/operations"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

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
	for _, v := range userId {
		if v != "" {
			query.Add("userId", v)
		}
	}
	for _, v := range pType {
		if v != "" {
			query.Add("type", v)
		}
	}
	for _, v := range status {
		if v != "" {
			query.Add("status", v)
		}
	}
	if interval != "" {
		query.Set("interval", interval)
	}
	for _, v := range sourceId {
		if v != "" {
			query.Add("sourceId", v)
		}
	}
	var out *OperationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseOperationsUsersQuery: Get ids of operation creator users and oauth clients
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

// GetKnowledgeKnowledgebaseParseJob: Get parse job report
func GetKnowledgeKnowledgebaseParseJob(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	parseJobId string,
	expand []string,
) (*KnowledgeParseJobResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/parse/jobs/{parseJobId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"parseJobId"+"}", url.PathEscape(fmt.Sprint(parseJobId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *KnowledgeParseJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseSources: Get Knowledge integration sources
func GetKnowledgeKnowledgebaseSources(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	pType string,
	expand []string,
	ids []string,
) ([]*SourceBaseResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	if pType != "" {
		query.Set("type", pType)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	for _, v := range ids {
		if v != "" {
			query.Add("ids", v)
		}
	}
	var out []*SourceBaseResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseSourcesSalesforceSourceId: Get Salesforce Knowledge integration source
func GetKnowledgeKnowledgebaseSourcesSalesforceSourceId(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	sourceId string,
	expand []string,
) (*SalesforceSourceResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/salesforce/{sourceId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *SalesforceSourceResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseSourcesServicenowSourceId: Get ServiceNow Knowledge integration source
func GetKnowledgeKnowledgebaseSourcesServicenowSourceId(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	sourceId string,
	expand []string,
) (*ServiceNowSourceResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/sources/servicenow/{sourceId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *ServiceNowSourceResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseSynchronizeJob: Get synchronization job report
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

// GetKnowledgeKnowledgebaseUnansweredGroup: Get knowledge base unanswered group for a particular groupId
func GetKnowledgeKnowledgebaseUnansweredGroup(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	groupId string,
	app string,
	dateStart string,
	dateEnd string,
) (*UnansweredGroup, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/unanswered/groups/{groupId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))

	query := url.Values{}
	if app != "" {
		query.Set("app", app)
	}
	if dateStart != "" {
		query.Set("dateStart", dateStart)
	}
	if dateEnd != "" {
		query.Set("dateEnd", dateEnd)
	}
	var out *UnansweredGroup
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseUnansweredGroupPhrasegroup: Get knowledge base unanswered phrase group for a particular phraseGroupId
func GetKnowledgeKnowledgebaseUnansweredGroupPhrasegroup(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	groupId string,
	phraseGroupId string,
	app string,
	dateStart string,
	dateEnd string,
) (*UnansweredPhraseGroup, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/unanswered/groups/{groupId}/phrasegroups/{phraseGroupId}"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))
	path = strings.ReplaceAll(path, "{"+"groupId"+"}", url.PathEscape(fmt.Sprint(groupId)))
	path = strings.ReplaceAll(path, "{"+"phraseGroupId"+"}", url.PathEscape(fmt.Sprint(phraseGroupId)))

	query := url.Values{}
	if app != "" {
		query.Set("app", app)
	}
	if dateStart != "" {
		query.Set("dateStart", dateStart)
	}
	if dateEnd != "" {
		query.Set("dateEnd", dateEnd)
	}
	var out *UnansweredPhraseGroup
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseUnansweredGroups: Get knowledge base unanswered groups
func GetKnowledgeKnowledgebaseUnansweredGroups(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	app string,
	dateStart string,
	dateEnd string,
) (*UnansweredGroups, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/unanswered/groups"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	if app != "" {
		query.Set("app", app)
	}
	if dateStart != "" {
		query.Set("dateStart", dateStart)
	}
	if dateEnd != "" {
		query.Set("dateEnd", dateEnd)
	}
	var out *UnansweredGroups
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeKnowledgebaseUploadsUrlsJob: Get content upload from URL job status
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

// GetKnowledgeKnowledgebases: Get knowledge bases
func GetKnowledgeKnowledgebases(
	ctx context.Context,
	c *client.Client,
	before string,
	after string,
	limit string,
	pageSize string,
	name string,
	coreLanguage string,
	published bool,
	sortBy string,
	sortOrder string,
) (*KnowledgeBaseListing, error) {
	path := "/api/v2/knowledge/knowledgebases"

	query := url.Values{}
	if before != "" {
		query.Set("before", before)
	}
	if after != "" {
		query.Set("after", after)
	}
	if limit != "" {
		query.Set("limit", limit)
	}
	if pageSize != "" {
		query.Set("pageSize", pageSize)
	}
	if name != "" {
		query.Set("name", name)
	}
	if coreLanguage != "" {
		query.Set("coreLanguage", coreLanguage)
	}
	query.Set("published", fmt.Sprint(published))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *KnowledgeBaseListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeSetting: Get Knowledge setting.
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

// GetKnowledgeSettings: Get Knowledge settings.
func GetKnowledgeSettings(
	ctx context.Context,
	c *client.Client,
	before string,
	after string,
	pageSize string,
	name string,
	sourceId string,
	sortBy string,
	sortOrder string,
) (*KnowledgeSettingListing, error) {
	path := "/api/v2/knowledge/settings"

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
	if name != "" {
		query.Set("name", name)
	}
	if sourceId != "" {
		query.Set("sourceId", sourceId)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *KnowledgeSettingListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeSource: Get source
func GetKnowledgeSource(
	ctx context.Context,
	c *client.Client,
	sourceId string,
	expand []string,
) (*V3SourceExpandableResponse, error) {
	path := "/api/v2/knowledge/sources/{sourceId}"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *V3SourceExpandableResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeSourceSynchronization: Get a specific synchronization of a source.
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

// GetKnowledgeSourceSynchronizationDeletion: Get a deletion entry associated with the synchronization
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

// GetKnowledgeSourceSynchronizationDeletions: Get deletion entries associated with the synchronization.
func GetKnowledgeSourceSynchronizationDeletions(
	ctx context.Context,
	c *client.Client,
	sourceId string,
	synchronizationId string,
	before string,
	after string,
	pageSize string,
) (*V3SynchronizationDeletionListing, error) {
	path := "/api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId}/deletions"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))
	path = strings.ReplaceAll(path, "{"+"synchronizationId"+"}", url.PathEscape(fmt.Sprint(synchronizationId)))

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
	var out *V3SynchronizationDeletionListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeSourceSynchronizationUpload: Get a file upload entry associated with the synchronization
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

// GetKnowledgeSourceSynchronizationUploads: Get file upload entries associated with the synchronization
func GetKnowledgeSourceSynchronizationUploads(
	ctx context.Context,
	c *client.Client,
	sourceId string,
	synchronizationId string,
	before string,
	after string,
	pageSize string,
) (*V3SynchronizationUploadListing, error) {
	path := "/api/v2/knowledge/sources/{sourceId}/synchronizations/{synchronizationId}/uploads"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))
	path = strings.ReplaceAll(path, "{"+"synchronizationId"+"}", url.PathEscape(fmt.Sprint(synchronizationId)))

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
	var out *V3SynchronizationUploadListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeSourceSynchronizations: Get synchronizations of a source.
func GetKnowledgeSourceSynchronizations(
	ctx context.Context,
	c *client.Client,
	sourceId string,
	before string,
	after string,
	pageSize string,
) (*V3SynchronizationListing, error) {
	path := "/api/v2/knowledge/sources/{sourceId}/synchronizations"
	path = strings.ReplaceAll(path, "{"+"sourceId"+"}", url.PathEscape(fmt.Sprint(sourceId)))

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
	var out *V3SynchronizationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeSources: List sources
func GetKnowledgeSources(
	ctx context.Context,
	c *client.Client,
	expand []string,
) (*V3SourceExpandableListing, error) {
	path := "/api/v2/knowledge/sources"

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *V3SourceExpandableListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeSourcesSynchronizations: Get synchronizations of all sources of the organization.
func GetKnowledgeSourcesSynchronizations(
	ctx context.Context,
	c *client.Client,
	before string,
	after string,
	pageSize string,
) (*V3SynchronizationListing, error) {
	path := "/api/v2/knowledge/sources/synchronizations"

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
	var out *V3SynchronizationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeSourcesTags: Get tags across sources for the organization
func GetKnowledgeSourcesTags(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	tagName string,
	sourceIds string,
) (*OrgV3SourcesTagsResponse, error) {
	path := "/api/v2/knowledge/sources/tags"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if tagName != "" {
		query.Set("tagName", tagName)
	}
	if sourceIds != "" {
		query.Set("sourceIds", sourceIds)
	}
	var out *OrgV3SourcesTagsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetKnowledgeSourcesTagsGrouped: Get tags grouped by source for the organization
func GetKnowledgeSourcesTagsGrouped(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	tagName string,
) (*V3SourceTagsGroupedResponse, error) {
	path := "/api/v2/knowledge/sources/tags/grouped"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if tagName != "" {
		query.Set("tagName", tagName)
	}
	var out *V3SourceTagsGroupedResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchKnowledgeConnection: Update connection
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

// PatchKnowledgeGuestSessionDocumentsSearchSearchId: Update search result.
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

// PatchKnowledgeKnowledgebase: Update knowledge base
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

// PatchKnowledgeKnowledgebaseCategory: Update category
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

// PatchKnowledgeKnowledgebaseChunksSearchSearchId: Register chunk search result.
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

// PatchKnowledgeKnowledgebaseDocument: Update document.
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

// PatchKnowledgeKnowledgebaseDocumentFeedbackFeedbackId: Update feedback on a document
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

// PatchKnowledgeKnowledgebaseDocumentVariation: Update a variation for a document.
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

// PatchKnowledgeKnowledgebaseDocumentsSearchSearchId: Update search result.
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

// PatchKnowledgeKnowledgebaseImportJob: Start import job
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

// PatchKnowledgeKnowledgebaseLabel: Update label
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

// PatchKnowledgeKnowledgebaseParseJob: Send update to the parse operation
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

// PatchKnowledgeKnowledgebaseSynchronizeJob: Update synchronization job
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

// PatchKnowledgeKnowledgebaseUnansweredGroupPhrasegroup: Update a Knowledge base unanswered phrase group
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

// PatchKnowledgeSetting: Update Knowledge setting.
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

// PatchKnowledgeSourceSynchronization: Update synchronization.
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

// PostKnowledgeConnections: Create new connection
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

// PostKnowledgeDocumentuploads: Creates a presigned URL for uploading a knowledge import file with a set of documents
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

// PostKnowledgeGuestSessionDocumentCopies: Indicate that the document was copied by the user.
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

// PostKnowledgeGuestSessionDocumentFeedback: Give feedback on a document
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

// PostKnowledgeGuestSessionDocumentViews: Create view event for a document.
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

// PostKnowledgeGuestSessionDocumentsAnswers: Answer documents.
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

// PostKnowledgeGuestSessionDocumentsPresentations: Indicate that documents were presented to the user.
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

// PostKnowledgeGuestSessionDocumentsSearch: Search the documents in a guest session.
func PostKnowledgeGuestSessionDocumentsSearch(
	ctx context.Context,
	c *client.Client,
	sessionId string,
	expand []string,
	body *KnowledgeDocumentGuestSearchRequest,
) (*KnowledgeDocumentGuestSearch, error) {
	path := "/api/v2/knowledge/guest/sessions/{sessionId}/documents/search"
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *KnowledgeDocumentGuestSearch
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeGuestSessionDocumentsSearchSuggestions: Query the knowledge documents to provide suggestions for auto completion.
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

// PostKnowledgeGuestSessions: Create guest session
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

// PostKnowledgeKnowledgebaseCategories: Create new category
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

// PostKnowledgeKnowledgebaseChunksSearch: Search for chunks in a knowledge base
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

// PostKnowledgeKnowledgebaseDocumentCopies: Indicate that the document was copied by the user.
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

// PostKnowledgeKnowledgebaseDocumentFeedback: Give feedback on a document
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

// PostKnowledgeKnowledgebaseDocumentVariations: Create a variation for a document.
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

// PostKnowledgeKnowledgebaseDocumentVersions: Creates or restores a document version.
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

// PostKnowledgeKnowledgebaseDocumentViews: Create view for a document.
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

// PostKnowledgeKnowledgebaseDocuments: Create document.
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

// PostKnowledgeKnowledgebaseDocumentsAnswers: Answer documents.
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

// PostKnowledgeKnowledgebaseDocumentsBulkRemove: Bulk remove documents.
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

// PostKnowledgeKnowledgebaseDocumentsBulkUpdate: Bulk update documents.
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

// PostKnowledgeKnowledgebaseDocumentsPresentations: Indicate that documents were presented to the user.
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

// PostKnowledgeKnowledgebaseDocumentsQuery: Query for knowledge documents.
func PostKnowledgeKnowledgebaseDocumentsQuery(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	expand []string,
	body *KnowledgeDocumentQuery,
) (*KnowledgeDocumentQueryResponse, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/query"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *KnowledgeDocumentQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseDocumentsSearch: Search the documents in a knowledge base.
func PostKnowledgeKnowledgebaseDocumentsSearch(
	ctx context.Context,
	c *client.Client,
	knowledgeBaseId string,
	expand []string,
	body *KnowledgeDocumentSearchRequest,
) (*KnowledgeDocumentSearch, error) {
	path := "/api/v2/knowledge/knowledgebases/{knowledgeBaseId}/documents/search"
	path = strings.ReplaceAll(path, "{"+"knowledgeBaseId"+"}", url.PathEscape(fmt.Sprint(knowledgeBaseId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *KnowledgeDocumentSearch
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostKnowledgeKnowledgebaseDocumentsSearchSuggestions: Query the knowledge documents to provide suggestions for auto completion.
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

// PostKnowledgeKnowledgebaseDocumentsVersionsBulkAdd: Bulk add document versions.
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

// PostKnowledgeKnowledgebaseExportJobs: Create export job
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

// PostKnowledgeKnowledgebaseImportJobs: Create import job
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

// PostKnowledgeKnowledgebaseLabels: Create new label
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

// PostKnowledgeKnowledgebaseParseJobImport: Import the parsed articles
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

// PostKnowledgeKnowledgebaseParseJobs: Create parse job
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

// PostKnowledgeKnowledgebaseSourcesSalesforce: Create Salesforce Knowledge integration source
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

// PostKnowledgeKnowledgebaseSourcesSalesforceSourceIdSync: Start sync on Salesforce Knowledge integration source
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

// PostKnowledgeKnowledgebaseSourcesServicenow: Create ServiceNow Knowledge integration source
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

// PostKnowledgeKnowledgebaseSourcesServicenowSourceIdSync: Start synchronization on ServiceNow Knowledge integration source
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

// PostKnowledgeKnowledgebaseSynchronizeJobs: Create synchronization job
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

// PostKnowledgeKnowledgebaseUploadsUrlsJobs: Create content upload from URL job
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

// PostKnowledgeKnowledgebases: Create new knowledge base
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

// PostKnowledgeSearch: Get Knowledge Search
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

// PostKnowledgeSearchPreview: Get Knowledge Search Preview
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

// PostKnowledgeSettings: Create Knowledge setting.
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

// PostKnowledgeSourceSynchronizationDeletions: Mark a previously synced file for deletion in the synchronization.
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

// PostKnowledgeSourceSynchronizationUploads: Create presigned URL for uploading a file in the synchronization.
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

// PostKnowledgeSourceSynchronizations: Start a manual synchronization from a source.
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

// PostKnowledgeSources: Create a new source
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

// PostKnowledgeSourcesFilesCounts: Get per-source file counts for the selected tag filter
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

// PutKnowledgeKnowledgebaseSourcesSalesforceSourceId: Update Salesforce Knowledge integration source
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

// PutKnowledgeKnowledgebaseSourcesServicenowSourceId: Update ServiceNow Knowledge integration source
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

// PutKnowledgeSource: Update the source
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
