package intents

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteIntentsCategory: Delete category for categoryId
func DeleteIntentsCategory(
	ctx context.Context,
	c *client.Client,
	categoryId string,
) error {
	path := "/api/v2/intents/categories/{categoryId}"
	path = strings.ReplaceAll(path, "{"+"categoryId"+"}", url.PathEscape(fmt.Sprint(categoryId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteIntentsCustomerintent: Delete customer intent for customerIntentId
func DeleteIntentsCustomerintent(
	ctx context.Context,
	c *client.Client,
	customerIntentId string,
) error {
	path := "/api/v2/intents/customerintents/{customerIntentId}"
	path = strings.ReplaceAll(path, "{"+"customerIntentId"+"}", url.PathEscape(fmt.Sprint(customerIntentId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetIntentsAssignmentsExternalcontact: Get customer intent assignments for externalContactId
func GetIntentsAssignmentsExternalcontact(
	ctx context.Context,
	c *client.Client,
	externalContactId string,
	pageSize int,
	pageNumber int,
) (*CustomerIntentAssignmentListing, error) {
	path := "/api/v2/intents/assignments/externalcontacts/{externalContactId}"
	path = strings.ReplaceAll(path, "{"+"externalContactId"+"}", url.PathEscape(fmt.Sprint(externalContactId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	var out *CustomerIntentAssignmentListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntentsCategories: Get categories
func GetIntentsCategories(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	queryValue string,
) (*IntentsCategoryListing, error) {
	path := "/api/v2/intents/categories"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if queryValue != "" {
		query.Set("queryValue", queryValue)
	}
	var out *IntentsCategoryListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntentsCategory: Get category for categoryId
func GetIntentsCategory(
	ctx context.Context,
	c *client.Client,
	categoryId string,
	includeUsage bool,
) (*IntentsCategory, error) {
	path := "/api/v2/intents/categories/{categoryId}"
	path = strings.ReplaceAll(path, "{"+"categoryId"+"}", url.PathEscape(fmt.Sprint(categoryId)))

	query := url.Values{}
	query.Set("includeUsage", fmt.Sprint(includeUsage))
	var out *IntentsCategory
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntentsCustomerintent: Get customer intent for customerIntentId
func GetIntentsCustomerintent(
	ctx context.Context,
	c *client.Client,
	customerIntentId string,
	includeUsage bool,
) (*CustomerIntentResponse, error) {
	path := "/api/v2/intents/customerintents/{customerIntentId}"
	path = strings.ReplaceAll(path, "{"+"customerIntentId"+"}", url.PathEscape(fmt.Sprint(customerIntentId)))

	query := url.Values{}
	query.Set("includeUsage", fmt.Sprint(includeUsage))
	var out *CustomerIntentResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntentsCustomerintentSourceintents: Get source intents mapped to a customer intent
func GetIntentsCustomerintentSourceintents(
	ctx context.Context,
	c *client.Client,
	customerIntentId string,
	pageSize int,
	pageNumber int,
	queryValue string,
) (*CustomerSourceIntentListing, error) {
	path := "/api/v2/intents/customerintents/{customerIntentId}/sourceintents"
	path = strings.ReplaceAll(path, "{"+"customerIntentId"+"}", url.PathEscape(fmt.Sprint(customerIntentId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if queryValue != "" {
		query.Set("queryValue", queryValue)
	}
	var out *CustomerSourceIntentListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntentsCustomerintents: Get customer intents
func GetIntentsCustomerintents(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	queryValue string,
	categoryId string,
) (*CustomerIntentListing, error) {
	path := "/api/v2/intents/customerintents"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if queryValue != "" {
		query.Set("queryValue", queryValue)
	}
	if categoryId != "" {
		query.Set("categoryId", categoryId)
	}
	var out *CustomerIntentListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntentsSourceintents: Get all mapped source intents by type. If no type selected default is type Segment
func GetIntentsSourceintents(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	pType string,
	sourceId string,
) (*CustomerSourceIntentListing, error) {
	path := "/api/v2/intents/sourceintents"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if pType != "" {
		query.Set("type", pType)
	}
	if sourceId != "" {
		query.Set("sourceId", sourceId)
	}
	var out *CustomerSourceIntentListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchIntentsCategory: Patch category for categoryId
func PatchIntentsCategory(
	ctx context.Context,
	c *client.Client,
	categoryId string,
	body *IntentsCategoryPatch,
) (*IntentsCategory, error) {
	path := "/api/v2/intents/categories/{categoryId}"
	path = strings.ReplaceAll(path, "{"+"categoryId"+"}", url.PathEscape(fmt.Sprint(categoryId)))

	query := url.Values{}
	var out *IntentsCategory
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchIntentsCustomerintent: Patch customer intent for customerIntentId
func PatchIntentsCustomerintent(
	ctx context.Context,
	c *client.Client,
	customerIntentId string,
	body *CustomerIntentPatch,
) (*CustomerIntentResponse, error) {
	path := "/api/v2/intents/customerintents/{customerIntentId}"
	path = strings.ReplaceAll(path, "{"+"customerIntentId"+"}", url.PathEscape(fmt.Sprint(customerIntentId)))

	query := url.Values{}
	var out *CustomerIntentResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntentsAssignmentsExternalcontactCustomerintentAssignment: Create customer intent assignment for external contact
func PostIntentsAssignmentsExternalcontactCustomerintentAssignment(
	ctx context.Context,
	c *client.Client,
	externalContactId string,
	customerIntentId string,
	body *CustomerIntentAssignmentRequest,
) (*CustomerIntentAssignmentResponse, error) {
	path := "/api/v2/intents/assignments/externalcontacts/{externalContactId}/customerintents/{customerIntentId}/assignment"
	path = strings.ReplaceAll(path, "{"+"externalContactId"+"}", url.PathEscape(fmt.Sprint(externalContactId)))
	path = strings.ReplaceAll(path, "{"+"customerIntentId"+"}", url.PathEscape(fmt.Sprint(customerIntentId)))

	query := url.Values{}
	var out *CustomerIntentAssignmentResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntentsCategories: Create category
func PostIntentsCategories(
	ctx context.Context,
	c *client.Client,
	body *IntentsCategory,
) (*IntentsCategory, error) {
	path := "/api/v2/intents/categories"

	query := url.Values{}
	var out *IntentsCategory
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntentsCustomerintentSourceintentsBulkAdd: Bulk add source intents to a customer intent
func PostIntentsCustomerintentSourceintentsBulkAdd(
	ctx context.Context,
	c *client.Client,
	customerIntentId string,
	body *BulkAddSourceIntentsRequest,
) (*BulkSourceIntentsResponse, error) {
	path := "/api/v2/intents/customerintents/{customerIntentId}/sourceintents/bulk/add"
	path = strings.ReplaceAll(path, "{"+"customerIntentId"+"}", url.PathEscape(fmt.Sprint(customerIntentId)))

	query := url.Values{}
	var out *BulkSourceIntentsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntentsCustomerintentSourceintentsBulkRemove: Bulk remove source intents mapped to a customer intent
func PostIntentsCustomerintentSourceintentsBulkRemove(
	ctx context.Context,
	c *client.Client,
	customerIntentId string,
	body *BulkRemoveSourceIntentsRequest,
) (*BulkSourceIntentsResponse, error) {
	path := "/api/v2/intents/customerintents/{customerIntentId}/sourceintents/bulk/remove"
	path = strings.ReplaceAll(path, "{"+"customerIntentId"+"}", url.PathEscape(fmt.Sprint(customerIntentId)))

	query := url.Values{}
	var out *BulkSourceIntentsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntentsCustomerintents: Create customer intents
func PostIntentsCustomerintents(
	ctx context.Context,
	c *client.Client,
	body *CustomerIntent,
) (*CustomerIntentResponse, error) {
	path := "/api/v2/intents/customerintents"

	query := url.Values{}
	var out *CustomerIntentResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntentsCustomerintentsBulkRetrieve: Get customer intents by IDs
func PostIntentsCustomerintentsBulkRetrieve(
	ctx context.Context,
	c *client.Client,
	body *BatchGetCustomerIntentsRequest,
) ([]*CustomerIntentResponse, error) {
	path := "/api/v2/intents/customerintents/bulk/retrieve"

	query := url.Values{}
	var out []*CustomerIntentResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
