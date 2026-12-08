package intents

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteIntentsCategory calls the DELETE /api/v2/intents/categories/{categoryId} endpoint.
// Delete category for categoryId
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

// DeleteIntentsCustomerintent calls the DELETE /api/v2/intents/customerintents/{customerIntentId} endpoint.
// Delete customer intent for customerIntentId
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

type GetIntentsAssignmentsExternalcontactOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetIntentsAssignmentsExternalcontact calls the GET /api/v2/intents/assignments/externalcontacts/{externalContactId} endpoint.
// Get customer intent assignments for externalContactId
func GetIntentsAssignmentsExternalcontact(
	ctx context.Context,
	c *client.Client,
	externalContactId string,
	opts *GetIntentsAssignmentsExternalcontactOptions,
) (*CustomerIntentAssignmentListing, error) {
	path := "/api/v2/intents/assignments/externalcontacts/{externalContactId}"
	path = strings.ReplaceAll(path, "{"+"externalContactId"+"}", url.PathEscape(fmt.Sprint(externalContactId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *CustomerIntentAssignmentListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntentsAssignmentsExternalcontactAllPages fetches all pages from GetIntentsAssignmentsExternalcontact and concatenates Entities into a single *CustomerIntentAssignmentListing.
func GetIntentsAssignmentsExternalcontactAllPages(
	ctx context.Context,
	c *client.Client,
	externalContactId string,
	opts *GetIntentsAssignmentsExternalcontactOptions,
) (*CustomerIntentAssignmentListing, error) {
	var reqOpts GetIntentsAssignmentsExternalcontactOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntentsAssignmentsExternalcontact(
		ctx,
		c,
		externalContactId,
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

		nextPage, err := GetIntentsAssignmentsExternalcontact(
			ctx,
			c,
			externalContactId,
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

type GetIntentsCategoriesOptions struct {
	PageSize   *int
	PageNumber *int
	QueryValue *string
}

// GetIntentsCategories calls the GET /api/v2/intents/categories endpoint.
// Get categories
func GetIntentsCategories(
	ctx context.Context,
	c *client.Client,
	opts *GetIntentsCategoriesOptions,
) (*IntentsCategoryListing, error) {
	path := "/api/v2/intents/categories"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.QueryValue != nil {
			query.Set("queryValue", *opts.QueryValue)
		}
	}
	var out *IntentsCategoryListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntentsCategoriesAllPages fetches all pages from GetIntentsCategories and concatenates Entities into a single *IntentsCategoryListing.
func GetIntentsCategoriesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetIntentsCategoriesOptions,
) (*IntentsCategoryListing, error) {
	var reqOpts GetIntentsCategoriesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntentsCategories(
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

		nextPage, err := GetIntentsCategories(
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

type GetIntentsCategoryOptions struct {
	IncludeUsage *bool
}

// GetIntentsCategory calls the GET /api/v2/intents/categories/{categoryId} endpoint.
// Get category for categoryId
func GetIntentsCategory(
	ctx context.Context,
	c *client.Client,
	categoryId string,
	opts *GetIntentsCategoryOptions,
) (*IntentsCategory, error) {
	path := "/api/v2/intents/categories/{categoryId}"
	path = strings.ReplaceAll(path, "{"+"categoryId"+"}", url.PathEscape(fmt.Sprint(categoryId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeUsage != nil {
			query.Set("includeUsage", fmt.Sprint(*opts.IncludeUsage))
		}
	}
	var out *IntentsCategory
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntentsCustomerintentOptions struct {
	IncludeUsage *bool
}

// GetIntentsCustomerintent calls the GET /api/v2/intents/customerintents/{customerIntentId} endpoint.
// Get customer intent for customerIntentId
func GetIntentsCustomerintent(
	ctx context.Context,
	c *client.Client,
	customerIntentId string,
	opts *GetIntentsCustomerintentOptions,
) (*CustomerIntentResponse, error) {
	path := "/api/v2/intents/customerintents/{customerIntentId}"
	path = strings.ReplaceAll(path, "{"+"customerIntentId"+"}", url.PathEscape(fmt.Sprint(customerIntentId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeUsage != nil {
			query.Set("includeUsage", fmt.Sprint(*opts.IncludeUsage))
		}
	}
	var out *CustomerIntentResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntentsCustomerintentSourceintentsOptions struct {
	PageSize   *int
	PageNumber *int
	QueryValue *string
}

// GetIntentsCustomerintentSourceintents calls the GET /api/v2/intents/customerintents/{customerIntentId}/sourceintents endpoint.
// Get source intents mapped to a customer intent
func GetIntentsCustomerintentSourceintents(
	ctx context.Context,
	c *client.Client,
	customerIntentId string,
	opts *GetIntentsCustomerintentSourceintentsOptions,
) (*CustomerSourceIntentListing, error) {
	path := "/api/v2/intents/customerintents/{customerIntentId}/sourceintents"
	path = strings.ReplaceAll(path, "{"+"customerIntentId"+"}", url.PathEscape(fmt.Sprint(customerIntentId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.QueryValue != nil {
			query.Set("queryValue", *opts.QueryValue)
		}
	}
	var out *CustomerSourceIntentListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntentsCustomerintentSourceintentsAllPages fetches all pages from GetIntentsCustomerintentSourceintents and concatenates Entities into a single *CustomerSourceIntentListing.
func GetIntentsCustomerintentSourceintentsAllPages(
	ctx context.Context,
	c *client.Client,
	customerIntentId string,
	opts *GetIntentsCustomerintentSourceintentsOptions,
) (*CustomerSourceIntentListing, error) {
	var reqOpts GetIntentsCustomerintentSourceintentsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntentsCustomerintentSourceintents(
		ctx,
		c,
		customerIntentId,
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

		nextPage, err := GetIntentsCustomerintentSourceintents(
			ctx,
			c,
			customerIntentId,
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

type GetIntentsCustomerintentsOptions struct {
	PageSize   *int
	PageNumber *int
	QueryValue *string
	CategoryId *string
}

// GetIntentsCustomerintents calls the GET /api/v2/intents/customerintents endpoint.
// Get customer intents
func GetIntentsCustomerintents(
	ctx context.Context,
	c *client.Client,
	opts *GetIntentsCustomerintentsOptions,
) (*CustomerIntentListing, error) {
	path := "/api/v2/intents/customerintents"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.QueryValue != nil {
			query.Set("queryValue", *opts.QueryValue)
		}
		if opts.CategoryId != nil {
			query.Set("categoryId", *opts.CategoryId)
		}
	}
	var out *CustomerIntentListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntentsCustomerintentsAllPages fetches all pages from GetIntentsCustomerintents and concatenates Entities into a single *CustomerIntentListing.
func GetIntentsCustomerintentsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetIntentsCustomerintentsOptions,
) (*CustomerIntentListing, error) {
	var reqOpts GetIntentsCustomerintentsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntentsCustomerintents(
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

		nextPage, err := GetIntentsCustomerintents(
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

type GetIntentsSourceintentsOptions struct {
	PageSize   *int
	PageNumber *int
	Type       *string
	SourceId   *string
}

// GetIntentsSourceintents calls the GET /api/v2/intents/sourceintents endpoint.
// Get all mapped source intents by type. If no type selected default is type Segment
func GetIntentsSourceintents(
	ctx context.Context,
	c *client.Client,
	opts *GetIntentsSourceintentsOptions,
) (*CustomerSourceIntentListing, error) {
	path := "/api/v2/intents/sourceintents"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Type != nil {
			query.Set("type", *opts.Type)
		}
		if opts.SourceId != nil {
			query.Set("sourceId", *opts.SourceId)
		}
	}
	var out *CustomerSourceIntentListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntentsSourceintentsAllPages fetches all pages from GetIntentsSourceintents and concatenates Entities into a single *CustomerSourceIntentListing.
func GetIntentsSourceintentsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetIntentsSourceintentsOptions,
) (*CustomerSourceIntentListing, error) {
	var reqOpts GetIntentsSourceintentsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntentsSourceintents(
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

		nextPage, err := GetIntentsSourceintents(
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

// PatchIntentsCategory calls the PATCH /api/v2/intents/categories/{categoryId} endpoint.
// Patch category for categoryId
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

// PatchIntentsCustomerintent calls the PATCH /api/v2/intents/customerintents/{customerIntentId} endpoint.
// Patch customer intent for customerIntentId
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

// PostIntentsAssignmentsExternalcontactCustomerintentAssignment calls the POST /api/v2/intents/assignments/externalcontacts/{externalContactId}/customerintents/{customerIntentId}/assignment endpoint.
// Create customer intent assignment for external contact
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

// PostIntentsCategories calls the POST /api/v2/intents/categories endpoint.
// Create category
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

// PostIntentsCustomerintentSourceintentsBulkAdd calls the POST /api/v2/intents/customerintents/{customerIntentId}/sourceintents/bulk/add endpoint.
// Bulk add source intents to a customer intent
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

// PostIntentsCustomerintentSourceintentsBulkRemove calls the POST /api/v2/intents/customerintents/{customerIntentId}/sourceintents/bulk/remove endpoint.
// Bulk remove source intents mapped to a customer intent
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

// PostIntentsCustomerintents calls the POST /api/v2/intents/customerintents endpoint.
// Create customer intents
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

// PostIntentsCustomerintentsBulkRetrieve calls the POST /api/v2/intents/customerintents/bulk/retrieve endpoint.
// Get customer intents by IDs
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
