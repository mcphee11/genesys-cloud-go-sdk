package integrations

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteIntegration calls the DELETE /api/v2/integrations/{integrationId} endpoint.
// Delete integration.
func DeleteIntegration(
	ctx context.Context,
	c *client.Client,
	integrationId string,
) (*Integration, error) {
	path := "/api/v2/integrations/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *Integration
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteIntegrationsAction calls the DELETE /api/v2/integrations/actions/{actionId} endpoint.
// Delete an Action
func DeleteIntegrationsAction(
	ctx context.Context,
	c *client.Client,
	actionId string,
) error {
	path := "/api/v2/integrations/actions/{actionId}"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteIntegrationsActionDraft calls the DELETE /api/v2/integrations/actions/{actionId}/draft endpoint.
// Delete a Draft
func DeleteIntegrationsActionDraft(
	ctx context.Context,
	c *client.Client,
	actionId string,
) error {
	path := "/api/v2/integrations/actions/{actionId}/draft"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteIntegrationsCredential calls the DELETE /api/v2/integrations/credentials/{credentialId} endpoint.
// Delete a set of credentials
func DeleteIntegrationsCredential(
	ctx context.Context,
	c *client.Client,
	credentialId string,
) error {
	path := "/api/v2/integrations/credentials/{credentialId}"
	path = strings.ReplaceAll(path, "{"+"credentialId"+"}", url.PathEscape(fmt.Sprint(credentialId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type GetIntegrationOptions struct {
	PageSize     *int
	PageNumber   *int
	SortBy       *string
	Expand       []string
	NextPage     *string
	PreviousPage *string
}

// GetIntegration calls the GET /api/v2/integrations/{integrationId} endpoint.
// Get integration.
func GetIntegration(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	opts *GetIntegrationOptions,
) (*Integration, error) {
	path := "/api/v2/integrations/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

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
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
	}
	var out *Integration
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationConfigCurrent calls the GET /api/v2/integrations/{integrationId}/config/current endpoint.
// Get integration configuration.
func GetIntegrationConfigCurrent(
	ctx context.Context,
	c *client.Client,
	integrationId string,
) (*IntegrationConfiguration, error) {
	path := "/api/v2/integrations/{integrationId}/config/current"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *IntegrationConfiguration
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntegrationsOptions struct {
	PageSize        *int
	PageNumber      *int
	SortBy          *string
	Expand          []string
	NextPage        *string
	PreviousPage    *string
	Ids             []string
	IntegrationType *string
	ReportedState   *string
	CredentialId    *string
}

// GetIntegrations calls the GET /api/v2/integrations endpoint.
// List integrations
func GetIntegrations(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsOptions,
) (*IntegrationEntityListing, error) {
	path := "/api/v2/integrations"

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
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
		for _, v := range opts.Ids {
			if v != "" {
				query.Add("ids", v)
			}
		}
		if opts.IntegrationType != nil {
			query.Set("integrationType", *opts.IntegrationType)
		}
		if opts.ReportedState != nil {
			query.Set("reportedState", *opts.ReportedState)
		}
		if opts.CredentialId != nil {
			query.Set("credentialId", *opts.CredentialId)
		}
	}
	var out *IntegrationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsAllPages fetches all pages from GetIntegrations and concatenates Entities into a single *IntegrationEntityListing.
func GetIntegrationsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsOptions,
) (*IntegrationEntityListing, error) {
	var reqOpts GetIntegrationsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrations(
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

		nextPage, err := GetIntegrations(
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

type GetIntegrationsActionOptions struct {
	Expand        *string
	Flatten       *bool
	IncludeConfig *bool
}

// GetIntegrationsAction calls the GET /api/v2/integrations/actions/{actionId} endpoint.
// Retrieves a single Action matching id.
func GetIntegrationsAction(
	ctx context.Context,
	c *client.Client,
	actionId string,
	opts *GetIntegrationsActionOptions,
) (*Action, error) {
	path := "/api/v2/integrations/actions/{actionId}"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.Flatten != nil {
			query.Set("flatten", fmt.Sprint(*opts.Flatten))
		}
		if opts.IncludeConfig != nil {
			query.Set("includeConfig", fmt.Sprint(*opts.IncludeConfig))
		}
	}
	var out *Action
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntegrationsActionDraftOptions struct {
	Expand        *string
	Flatten       *bool
	IncludeConfig *bool
}

// GetIntegrationsActionDraft calls the GET /api/v2/integrations/actions/{actionId}/draft endpoint.
// Retrieve a Draft
func GetIntegrationsActionDraft(
	ctx context.Context,
	c *client.Client,
	actionId string,
	opts *GetIntegrationsActionDraftOptions,
) (*Action, error) {
	path := "/api/v2/integrations/actions/{actionId}/draft"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.Flatten != nil {
			query.Set("flatten", fmt.Sprint(*opts.Flatten))
		}
		if opts.IncludeConfig != nil {
			query.Set("includeConfig", fmt.Sprint(*opts.IncludeConfig))
		}
	}
	var out *Action
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionDraftFunction calls the GET /api/v2/integrations/actions/{actionId}/draft/function endpoint.
// Get draft function settings for Action
func GetIntegrationsActionDraftFunction(
	ctx context.Context,
	c *client.Client,
	actionId string,
) (*FunctionConfig, error) {
	path := "/api/v2/integrations/actions/{actionId}/draft/function"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	var out *FunctionConfig
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntegrationsActionDraftSchemaOptions struct {
	Flatten *bool
}

// GetIntegrationsActionDraftSchema calls the GET /api/v2/integrations/actions/{actionId}/draft/schemas/{fileName} endpoint.
// Retrieve schema for a Draft based on filename.
func GetIntegrationsActionDraftSchema(
	ctx context.Context,
	c *client.Client,
	actionId string,
	fileName string,
	opts *GetIntegrationsActionDraftSchemaOptions,
) (*JsonSchemaDocument, error) {
	path := "/api/v2/integrations/actions/{actionId}/draft/schemas/{fileName}"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))
	path = strings.ReplaceAll(path, "{"+"fileName"+"}", url.PathEscape(fmt.Sprint(fileName)))

	query := url.Values{}
	if opts != nil {
		if opts.Flatten != nil {
			query.Set("flatten", fmt.Sprint(*opts.Flatten))
		}
	}
	var out *JsonSchemaDocument
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionDraftTemplate calls the GET /api/v2/integrations/actions/{actionId}/draft/templates/{fileName} endpoint.
// Retrieve templates for a Draft based on filename.
func GetIntegrationsActionDraftTemplate(
	ctx context.Context,
	c *client.Client,
	actionId string,
	fileName string,
) (string, error) {
	path := "/api/v2/integrations/actions/{actionId}/draft/templates/{fileName}"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))
	path = strings.ReplaceAll(path, "{"+"fileName"+"}", url.PathEscape(fmt.Sprint(fileName)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionDraftValidation calls the GET /api/v2/integrations/actions/{actionId}/draft/validation endpoint.
// Validate current Draft configuration.
func GetIntegrationsActionDraftValidation(
	ctx context.Context,
	c *client.Client,
	actionId string,
) (*DraftValidationResult, error) {
	path := "/api/v2/integrations/actions/{actionId}/draft/validation"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	var out *DraftValidationResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionFunction calls the GET /api/v2/integrations/actions/{actionId}/function endpoint.
// Get published function settings for Action
func GetIntegrationsActionFunction(
	ctx context.Context,
	c *client.Client,
	actionId string,
) (*FunctionConfig, error) {
	path := "/api/v2/integrations/actions/{actionId}/function"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	var out *FunctionConfig
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntegrationsActionSchemaOptions struct {
	Flatten *bool
}

// GetIntegrationsActionSchema calls the GET /api/v2/integrations/actions/{actionId}/schemas/{fileName} endpoint.
// Retrieve schema for an action based on filename.
func GetIntegrationsActionSchema(
	ctx context.Context,
	c *client.Client,
	actionId string,
	fileName string,
	opts *GetIntegrationsActionSchemaOptions,
) (*JsonSchemaDocument, error) {
	path := "/api/v2/integrations/actions/{actionId}/schemas/{fileName}"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))
	path = strings.ReplaceAll(path, "{"+"fileName"+"}", url.PathEscape(fmt.Sprint(fileName)))

	query := url.Values{}
	if opts != nil {
		if opts.Flatten != nil {
			query.Set("flatten", fmt.Sprint(*opts.Flatten))
		}
	}
	var out *JsonSchemaDocument
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionTemplate calls the GET /api/v2/integrations/actions/{actionId}/templates/{fileName} endpoint.
// Retrieve text of templates for an action based on filename.
func GetIntegrationsActionTemplate(
	ctx context.Context,
	c *client.Client,
	actionId string,
	fileName string,
) (string, error) {
	path := "/api/v2/integrations/actions/{actionId}/templates/{fileName}"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))
	path = strings.ReplaceAll(path, "{"+"fileName"+"}", url.PathEscape(fmt.Sprint(fileName)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntegrationsActionsOptions struct {
	PageSize           *int
	PageNumber         *int
	NextPage           *string
	PreviousPage       *string
	SortBy             *string
	SortOrder          *string
	Category           *string
	Name               *string
	Ids                *string
	Secure             *string
	IncludeAuthActions *string
	IncludeConfig      *bool
}

// GetIntegrationsActions calls the GET /api/v2/integrations/actions endpoint.
// Retrieves all actions associated with filters passed in via query param.
func GetIntegrationsActions(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsActionsOptions,
) (*ActionEntityListing, error) {
	path := "/api/v2/integrations/actions"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.Category != nil {
			query.Set("category", *opts.Category)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.Ids != nil {
			query.Set("ids", *opts.Ids)
		}
		if opts.Secure != nil {
			query.Set("secure", *opts.Secure)
		}
		if opts.IncludeAuthActions != nil {
			query.Set("includeAuthActions", *opts.IncludeAuthActions)
		}
		if opts.IncludeConfig != nil {
			query.Set("includeConfig", fmt.Sprint(*opts.IncludeConfig))
		}
	}
	var out *ActionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionsAllPages fetches all pages from GetIntegrationsActions and concatenates Entities into a single *ActionEntityListing.
func GetIntegrationsActionsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsActionsOptions,
) (*ActionEntityListing, error) {
	var reqOpts GetIntegrationsActionsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrationsActions(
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

		nextPage, err := GetIntegrationsActions(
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

type GetIntegrationsActionsCategoriesOptions struct {
	PageSize     *int
	PageNumber   *int
	NextPage     *string
	PreviousPage *string
	SortBy       *string
	SortOrder    *string
	Secure       *string
}

// GetIntegrationsActionsCategories calls the GET /api/v2/integrations/actions/categories endpoint.
// Retrieves all categories of available Actions
func GetIntegrationsActionsCategories(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsActionsCategoriesOptions,
) (*CategoryEntityListing, error) {
	path := "/api/v2/integrations/actions/categories"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.Secure != nil {
			query.Set("secure", *opts.Secure)
		}
	}
	var out *CategoryEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionsCategoriesAllPages fetches all pages from GetIntegrationsActionsCategories and concatenates Entities into a single *CategoryEntityListing.
func GetIntegrationsActionsCategoriesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsActionsCategoriesOptions,
) (*CategoryEntityListing, error) {
	var reqOpts GetIntegrationsActionsCategoriesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrationsActionsCategories(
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

		nextPage, err := GetIntegrationsActionsCategories(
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

type GetIntegrationsActionsCertificatesOptions struct {
	Status *string
	Type   *string
}

// GetIntegrationsActionsCertificates calls the GET /api/v2/integrations/actions/certificates endpoint.
// Retrieves the available mTLS client certificates in use. This endpoint will return inconsistent results while a certificate rotation is in progress.
func GetIntegrationsActionsCertificates(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsActionsCertificatesOptions,
) (*ActionCertificateListing, error) {
	path := "/api/v2/integrations/actions/certificates"

	query := url.Values{}
	if opts != nil {
		if opts.Status != nil {
			query.Set("status", *opts.Status)
		}
		if opts.Type != nil {
			query.Set("type", *opts.Type)
		}
	}
	var out *ActionCertificateListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionsCertificatesTruststore calls the GET /api/v2/integrations/actions/certificates/truststore endpoint.
// Retrieves basic info about trusted root CA certificates
func GetIntegrationsActionsCertificatesTruststore(
	ctx context.Context,
	c *client.Client,
) (*TrustedCertificates, error) {
	path := "/api/v2/integrations/actions/certificates/truststore"

	query := url.Values{}
	var out *TrustedCertificates
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntegrationsActionsDraftsOptions struct {
	PageSize           *int
	PageNumber         *int
	NextPage           *string
	PreviousPage       *string
	SortBy             *string
	SortOrder          *string
	Category           *string
	Name               *string
	Ids                *string
	Secure             *string
	IncludeAuthActions *string
	IncludeConfig      *bool
}

// GetIntegrationsActionsDrafts calls the GET /api/v2/integrations/actions/drafts endpoint.
// Retrieves all action drafts associated with the filters passed in via query param.
func GetIntegrationsActionsDrafts(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsActionsDraftsOptions,
) (*ActionEntityListing, error) {
	path := "/api/v2/integrations/actions/drafts"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.Category != nil {
			query.Set("category", *opts.Category)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.Ids != nil {
			query.Set("ids", *opts.Ids)
		}
		if opts.Secure != nil {
			query.Set("secure", *opts.Secure)
		}
		if opts.IncludeAuthActions != nil {
			query.Set("includeAuthActions", *opts.IncludeAuthActions)
		}
		if opts.IncludeConfig != nil {
			query.Set("includeConfig", fmt.Sprint(*opts.IncludeConfig))
		}
	}
	var out *ActionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionsDraftsAllPages fetches all pages from GetIntegrationsActionsDrafts and concatenates Entities into a single *ActionEntityListing.
func GetIntegrationsActionsDraftsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsActionsDraftsOptions,
) (*ActionEntityListing, error) {
	var reqOpts GetIntegrationsActionsDraftsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrationsActionsDrafts(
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

		nextPage, err := GetIntegrationsActionsDrafts(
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

// GetIntegrationsActionsFunctionsRuntimes calls the GET /api/v2/integrations/actions/functions/runtimes endpoint.
// Get action function settings for Action
func GetIntegrationsActionsFunctionsRuntimes(
	ctx context.Context,
	c *client.Client,
) ([]*FunctionRuntime, error) {
	path := "/api/v2/integrations/actions/functions/runtimes"

	query := url.Values{}
	var out []*FunctionRuntime
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntegrationsBotconnectorIntegrationIdBotOptions struct {
	Version *string
}

// GetIntegrationsBotconnectorIntegrationIdBot calls the GET /api/v2/integrations/botconnector/{integrationId}/bots/{botId} endpoint.
// Get a specific botConnector bot, plus versions, for this integration
func GetIntegrationsBotconnectorIntegrationIdBot(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	botId string,
	opts *GetIntegrationsBotconnectorIntegrationIdBotOptions,
) (*BotConnectorBot, error) {
	path := "/api/v2/integrations/botconnector/{integrationId}/bots/{botId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))
	path = strings.ReplaceAll(path, "{"+"botId"+"}", url.PathEscape(fmt.Sprint(botId)))

	query := url.Values{}
	if opts != nil {
		if opts.Version != nil {
			query.Set("version", *opts.Version)
		}
	}
	var out *BotConnectorBot
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntegrationsBotconnectorIntegrationIdBotVersionsOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetIntegrationsBotconnectorIntegrationIdBotVersions calls the GET /api/v2/integrations/botconnector/{integrationId}/bots/{botId}/versions endpoint.
// Get a list of bot versions for a bot
func GetIntegrationsBotconnectorIntegrationIdBotVersions(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	botId string,
	opts *GetIntegrationsBotconnectorIntegrationIdBotVersionsOptions,
) (*BotConnectorBotVersionSummaryEntityListing, error) {
	path := "/api/v2/integrations/botconnector/{integrationId}/bots/{botId}/versions"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))
	path = strings.ReplaceAll(path, "{"+"botId"+"}", url.PathEscape(fmt.Sprint(botId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *BotConnectorBotVersionSummaryEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsBotconnectorIntegrationIdBotVersionsAllPages fetches all pages from GetIntegrationsBotconnectorIntegrationIdBotVersions and concatenates Entities into a single *BotConnectorBotVersionSummaryEntityListing.
func GetIntegrationsBotconnectorIntegrationIdBotVersionsAllPages(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	botId string,
	opts *GetIntegrationsBotconnectorIntegrationIdBotVersionsOptions,
) (*BotConnectorBotVersionSummaryEntityListing, error) {
	var reqOpts GetIntegrationsBotconnectorIntegrationIdBotVersionsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrationsBotconnectorIntegrationIdBotVersions(
		ctx,
		c,
		integrationId,
		botId,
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

		nextPage, err := GetIntegrationsBotconnectorIntegrationIdBotVersions(
			ctx,
			c,
			integrationId,
			botId,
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

// GetIntegrationsBotconnectorIntegrationIdBots calls the GET /api/v2/integrations/botconnector/{integrationId}/bots endpoint.
// Get a list of botConnector bots for this integration
func GetIntegrationsBotconnectorIntegrationIdBots(
	ctx context.Context,
	c *client.Client,
	integrationId string,
) (*BotList, error) {
	path := "/api/v2/integrations/botconnector/{integrationId}/bots"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *BotList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntegrationsBotconnectorIntegrationIdBotsSummariesOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetIntegrationsBotconnectorIntegrationIdBotsSummaries calls the GET /api/v2/integrations/botconnector/{integrationId}/bots/summaries endpoint.
// Get a summary list of botConnector bots for this integration
func GetIntegrationsBotconnectorIntegrationIdBotsSummaries(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	opts *GetIntegrationsBotconnectorIntegrationIdBotsSummariesOptions,
) (*BotConnectorBotSummaryEntityListing, error) {
	path := "/api/v2/integrations/botconnector/{integrationId}/bots/summaries"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *BotConnectorBotSummaryEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsBotconnectorIntegrationIdBotsSummariesAllPages fetches all pages from GetIntegrationsBotconnectorIntegrationIdBotsSummaries and concatenates Entities into a single *BotConnectorBotSummaryEntityListing.
func GetIntegrationsBotconnectorIntegrationIdBotsSummariesAllPages(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	opts *GetIntegrationsBotconnectorIntegrationIdBotsSummariesOptions,
) (*BotConnectorBotSummaryEntityListing, error) {
	var reqOpts GetIntegrationsBotconnectorIntegrationIdBotsSummariesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrationsBotconnectorIntegrationIdBotsSummaries(
		ctx,
		c,
		integrationId,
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

		nextPage, err := GetIntegrationsBotconnectorIntegrationIdBotsSummaries(
			ctx,
			c,
			integrationId,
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

type GetIntegrationsClientappsOptions struct {
	PageSize     *int
	PageNumber   *int
	SortBy       *string
	Expand       []string
	NextPage     *string
	PreviousPage *string
}

// GetIntegrationsClientapps calls the GET /api/v2/integrations/clientapps endpoint.
// List permitted client app integrations for the logged in user
func GetIntegrationsClientapps(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsClientappsOptions,
) (*ClientAppEntityListing, error) {
	path := "/api/v2/integrations/clientapps"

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
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
	}
	var out *ClientAppEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsClientappsAllPages fetches all pages from GetIntegrationsClientapps and concatenates Entities into a single *ClientAppEntityListing.
func GetIntegrationsClientappsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsClientappsOptions,
) (*ClientAppEntityListing, error) {
	var reqOpts GetIntegrationsClientappsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrationsClientapps(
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

		nextPage, err := GetIntegrationsClientapps(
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

// GetIntegrationsCredential calls the GET /api/v2/integrations/credentials/{credentialId} endpoint.
// Get a single credential with sensitive fields redacted
func GetIntegrationsCredential(
	ctx context.Context,
	c *client.Client,
	credentialId string,
) (*Credential, error) {
	path := "/api/v2/integrations/credentials/{credentialId}"
	path = strings.ReplaceAll(path, "{"+"credentialId"+"}", url.PathEscape(fmt.Sprint(credentialId)))

	query := url.Values{}
	var out *Credential
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntegrationsCredentialsOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetIntegrationsCredentials calls the GET /api/v2/integrations/credentials endpoint.
// List multiple sets of credentials
//
// This endpoint is deprecated. Please see the Listing API (GET /api/v2/integrations/credentials/listing)
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetIntegrationsCredentials(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsCredentialsOptions,
) (*CredentialInfoListing, error) {
	path := "/api/v2/integrations/credentials"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *CredentialInfoListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsCredentialsAllPages fetches all pages from GetIntegrationsCredentials and concatenates Entities into a single *CredentialInfoListing.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetIntegrationsCredentialsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsCredentialsOptions,
) (*CredentialInfoListing, error) {
	var reqOpts GetIntegrationsCredentialsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrationsCredentials(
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

		nextPage, err := GetIntegrationsCredentials(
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

type GetIntegrationsCredentialsListingOptions struct {
	Before   *string
	After    *string
	PageSize *string
}

// GetIntegrationsCredentialsListing calls the GET /api/v2/integrations/credentials/listing endpoint.
// List multiple sets of credentials using cursor-based paging
func GetIntegrationsCredentialsListing(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsCredentialsListingOptions,
) (*CredentialInfoCursorListing, error) {
	path := "/api/v2/integrations/credentials/listing"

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
	var out *CredentialInfoCursorListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsCredentialsTypes calls the GET /api/v2/integrations/credentials/types endpoint.
// List all credential types
func GetIntegrationsCredentialsTypes(
	ctx context.Context,
	c *client.Client,
) ([]*CredentialType, error) {
	path := "/api/v2/integrations/credentials/types"

	query := url.Values{}
	var out []*CredentialType
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntegrationsSpeechAudioconnectorOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetIntegrationsSpeechAudioconnector calls the GET /api/v2/integrations/speech/audioconnector endpoint.
// Get a list of Audio Connector integrations
func GetIntegrationsSpeechAudioconnector(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsSpeechAudioconnectorOptions,
) (*AudioConnectorIntegrationEntityListing, error) {
	path := "/api/v2/integrations/speech/audioconnector"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *AudioConnectorIntegrationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechAudioconnectorAllPages fetches all pages from GetIntegrationsSpeechAudioconnector and concatenates Entities into a single *AudioConnectorIntegrationEntityListing.
func GetIntegrationsSpeechAudioconnectorAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsSpeechAudioconnectorOptions,
) (*AudioConnectorIntegrationEntityListing, error) {
	var reqOpts GetIntegrationsSpeechAudioconnectorOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrationsSpeechAudioconnector(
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

		nextPage, err := GetIntegrationsSpeechAudioconnector(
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

// GetIntegrationsSpeechAudioconnectorIntegrationId calls the GET /api/v2/integrations/speech/audioconnector/{integrationId} endpoint.
// Get an Audio Connector integration
func GetIntegrationsSpeechAudioconnectorIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
) (*AudioConnectorIntegration, error) {
	path := "/api/v2/integrations/speech/audioconnector/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *AudioConnectorIntegration
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechDialogflowAgent calls the GET /api/v2/integrations/speech/dialogflow/agents/{agentId} endpoint.
// Get details about a Dialogflow agent
func GetIntegrationsSpeechDialogflowAgent(
	ctx context.Context,
	c *client.Client,
	agentId string,
) (*DialogflowAgent, error) {
	path := "/api/v2/integrations/speech/dialogflow/agents/{agentId}"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))

	query := url.Values{}
	var out *DialogflowAgent
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntegrationsSpeechDialogflowAgentsOptions struct {
	PageNumber *int
	PageSize   *int
	Name       *string
}

// GetIntegrationsSpeechDialogflowAgents calls the GET /api/v2/integrations/speech/dialogflow/agents endpoint.
// Get a list of Dialogflow agents in the customers' Google accounts
func GetIntegrationsSpeechDialogflowAgents(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsSpeechDialogflowAgentsOptions,
) (*DialogflowAgentSummaryEntityListing, error) {
	path := "/api/v2/integrations/speech/dialogflow/agents"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
	}
	var out *DialogflowAgentSummaryEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechDialogflowAgentsAllPages fetches all pages from GetIntegrationsSpeechDialogflowAgents and concatenates Entities into a single *DialogflowAgentSummaryEntityListing.
func GetIntegrationsSpeechDialogflowAgentsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsSpeechDialogflowAgentsOptions,
) (*DialogflowAgentSummaryEntityListing, error) {
	var reqOpts GetIntegrationsSpeechDialogflowAgentsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrationsSpeechDialogflowAgents(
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

		nextPage, err := GetIntegrationsSpeechDialogflowAgents(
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

// GetIntegrationsSpeechDialogflowcxAgent calls the GET /api/v2/integrations/speech/dialogflowcx/agents/{agentId} endpoint.
// Get details about a Dialogflow CX agent
func GetIntegrationsSpeechDialogflowcxAgent(
	ctx context.Context,
	c *client.Client,
	agentId string,
) (*DialogflowCXAgent, error) {
	path := "/api/v2/integrations/speech/dialogflowcx/agents/{agentId}"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))

	query := url.Values{}
	var out *DialogflowCXAgent
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntegrationsSpeechDialogflowcxAgentsOptions struct {
	PageNumber *int
	PageSize   *int
	Name       *string
}

// GetIntegrationsSpeechDialogflowcxAgents calls the GET /api/v2/integrations/speech/dialogflowcx/agents endpoint.
// Get a list of Dialogflow CX agents in the customers' Google accounts
func GetIntegrationsSpeechDialogflowcxAgents(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsSpeechDialogflowcxAgentsOptions,
) (*DialogflowCXAgentSummaryEntityListing, error) {
	path := "/api/v2/integrations/speech/dialogflowcx/agents"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
	}
	var out *DialogflowCXAgentSummaryEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechDialogflowcxAgentsAllPages fetches all pages from GetIntegrationsSpeechDialogflowcxAgents and concatenates Entities into a single *DialogflowCXAgentSummaryEntityListing.
func GetIntegrationsSpeechDialogflowcxAgentsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsSpeechDialogflowcxAgentsOptions,
) (*DialogflowCXAgentSummaryEntityListing, error) {
	var reqOpts GetIntegrationsSpeechDialogflowcxAgentsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrationsSpeechDialogflowcxAgents(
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

		nextPage, err := GetIntegrationsSpeechDialogflowcxAgents(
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

// GetIntegrationsSpeechLexBotAlias calls the GET /api/v2/integrations/speech/lex/bot/alias/{aliasId} endpoint.
// Get details about a Lex bot alias
func GetIntegrationsSpeechLexBotAlias(
	ctx context.Context,
	c *client.Client,
	aliasId string,
) (*LexBotAlias, error) {
	path := "/api/v2/integrations/speech/lex/bot/alias/{aliasId}"
	path = strings.ReplaceAll(path, "{"+"aliasId"+"}", url.PathEscape(fmt.Sprint(aliasId)))

	query := url.Values{}
	var out *LexBotAlias
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntegrationsSpeechLexBotBotIdAliasesOptions struct {
	PageNumber *int
	PageSize   *int
	Status     *string
	Name       *string
}

// GetIntegrationsSpeechLexBotBotIdAliases calls the GET /api/v2/integrations/speech/lex/bot/{botId}/aliases endpoint.
// Get a list of aliases for a bot in the customer's AWS accounts
func GetIntegrationsSpeechLexBotBotIdAliases(
	ctx context.Context,
	c *client.Client,
	botId string,
	opts *GetIntegrationsSpeechLexBotBotIdAliasesOptions,
) (*LexBotAliasEntityListing, error) {
	path := "/api/v2/integrations/speech/lex/bot/{botId}/aliases"
	path = strings.ReplaceAll(path, "{"+"botId"+"}", url.PathEscape(fmt.Sprint(botId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Status != nil {
			query.Set("status", *opts.Status)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
	}
	var out *LexBotAliasEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechLexBotBotIdAliasesAllPages fetches all pages from GetIntegrationsSpeechLexBotBotIdAliases and concatenates Entities into a single *LexBotAliasEntityListing.
func GetIntegrationsSpeechLexBotBotIdAliasesAllPages(
	ctx context.Context,
	c *client.Client,
	botId string,
	opts *GetIntegrationsSpeechLexBotBotIdAliasesOptions,
) (*LexBotAliasEntityListing, error) {
	var reqOpts GetIntegrationsSpeechLexBotBotIdAliasesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrationsSpeechLexBotBotIdAliases(
		ctx,
		c,
		botId,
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

		nextPage, err := GetIntegrationsSpeechLexBotBotIdAliases(
			ctx,
			c,
			botId,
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

type GetIntegrationsSpeechLexBotsOptions struct {
	PageNumber *int
	PageSize   *int
	Name       *string
}

// GetIntegrationsSpeechLexBots calls the GET /api/v2/integrations/speech/lex/bots endpoint.
// Get a list of Lex bots in the customers' AWS accounts
func GetIntegrationsSpeechLexBots(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsSpeechLexBotsOptions,
) (*LexBotEntityListing, error) {
	path := "/api/v2/integrations/speech/lex/bots"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
	}
	var out *LexBotEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechLexBotsAllPages fetches all pages from GetIntegrationsSpeechLexBots and concatenates Entities into a single *LexBotEntityListing.
func GetIntegrationsSpeechLexBotsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsSpeechLexBotsOptions,
) (*LexBotEntityListing, error) {
	var reqOpts GetIntegrationsSpeechLexBotsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrationsSpeechLexBots(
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

		nextPage, err := GetIntegrationsSpeechLexBots(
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

// GetIntegrationsSpeechLexv2BotAlias calls the GET /api/v2/integrations/speech/lexv2/bot/alias/{aliasId} endpoint.
// Get details about a Lex V2 bot alias
func GetIntegrationsSpeechLexv2BotAlias(
	ctx context.Context,
	c *client.Client,
	aliasId string,
) (*LexV2BotAlias, error) {
	path := "/api/v2/integrations/speech/lexv2/bot/alias/{aliasId}"
	path = strings.ReplaceAll(path, "{"+"aliasId"+"}", url.PathEscape(fmt.Sprint(aliasId)))

	query := url.Values{}
	var out *LexV2BotAlias
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntegrationsSpeechLexv2BotBotIdAliasesOptions struct {
	PageNumber *int
	PageSize   *int
	Status     *string
	Name       *string
}

// GetIntegrationsSpeechLexv2BotBotIdAliases calls the GET /api/v2/integrations/speech/lexv2/bot/{botId}/aliases endpoint.
// Get a list of aliases for a Lex V2 bot
func GetIntegrationsSpeechLexv2BotBotIdAliases(
	ctx context.Context,
	c *client.Client,
	botId string,
	opts *GetIntegrationsSpeechLexv2BotBotIdAliasesOptions,
) (*LexV2BotAliasEntityListing, error) {
	path := "/api/v2/integrations/speech/lexv2/bot/{botId}/aliases"
	path = strings.ReplaceAll(path, "{"+"botId"+"}", url.PathEscape(fmt.Sprint(botId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Status != nil {
			query.Set("status", *opts.Status)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
	}
	var out *LexV2BotAliasEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechLexv2BotBotIdAliasesAllPages fetches all pages from GetIntegrationsSpeechLexv2BotBotIdAliases and concatenates Entities into a single *LexV2BotAliasEntityListing.
func GetIntegrationsSpeechLexv2BotBotIdAliasesAllPages(
	ctx context.Context,
	c *client.Client,
	botId string,
	opts *GetIntegrationsSpeechLexv2BotBotIdAliasesOptions,
) (*LexV2BotAliasEntityListing, error) {
	var reqOpts GetIntegrationsSpeechLexv2BotBotIdAliasesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrationsSpeechLexv2BotBotIdAliases(
		ctx,
		c,
		botId,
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

		nextPage, err := GetIntegrationsSpeechLexv2BotBotIdAliases(
			ctx,
			c,
			botId,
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

type GetIntegrationsSpeechLexv2BotsOptions struct {
	PageNumber *int
	PageSize   *int
	Name       *string
}

// GetIntegrationsSpeechLexv2Bots calls the GET /api/v2/integrations/speech/lexv2/bots endpoint.
// Get a list of Lex V2 bots
func GetIntegrationsSpeechLexv2Bots(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsSpeechLexv2BotsOptions,
) (*LexV2BotEntityListing, error) {
	path := "/api/v2/integrations/speech/lexv2/bots"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
	}
	var out *LexV2BotEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechLexv2BotsAllPages fetches all pages from GetIntegrationsSpeechLexv2Bots and concatenates Entities into a single *LexV2BotEntityListing.
func GetIntegrationsSpeechLexv2BotsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsSpeechLexv2BotsOptions,
) (*LexV2BotEntityListing, error) {
	var reqOpts GetIntegrationsSpeechLexv2BotsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrationsSpeechLexv2Bots(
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

		nextPage, err := GetIntegrationsSpeechLexv2Bots(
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

type GetIntegrationsSpeechNuanceNuanceIntegrationIdBotOptions struct {
	Expand        []string
	TargetChannel *string
}

// GetIntegrationsSpeechNuanceNuanceIntegrationIdBot calls the GET /api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/{botId} endpoint.
// Get a Nuance bot in the specified Integration
func GetIntegrationsSpeechNuanceNuanceIntegrationIdBot(
	ctx context.Context,
	c *client.Client,
	nuanceIntegrationId string,
	botId string,
	opts *GetIntegrationsSpeechNuanceNuanceIntegrationIdBotOptions,
) (*NuanceBot, error) {
	path := "/api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/{botId}"
	path = strings.ReplaceAll(path, "{"+"nuanceIntegrationId"+"}", url.PathEscape(fmt.Sprint(nuanceIntegrationId)))
	path = strings.ReplaceAll(path, "{"+"botId"+"}", url.PathEscape(fmt.Sprint(botId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.TargetChannel != nil {
			query.Set("targetChannel", *opts.TargetChannel)
		}
	}
	var out *NuanceBot
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechNuanceNuanceIntegrationIdBotJob calls the GET /api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/{botId}/jobs/{jobId} endpoint.
// Get the status of an asynchronous Nuance bot GET job
func GetIntegrationsSpeechNuanceNuanceIntegrationIdBotJob(
	ctx context.Context,
	c *client.Client,
	nuanceIntegrationId string,
	botId string,
	jobId string,
) (*AsyncJob, error) {
	path := "/api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/{botId}/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"nuanceIntegrationId"+"}", url.PathEscape(fmt.Sprint(nuanceIntegrationId)))
	path = strings.ReplaceAll(path, "{"+"botId"+"}", url.PathEscape(fmt.Sprint(botId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechNuanceNuanceIntegrationIdBotJobResults calls the GET /api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/{botId}/jobs/{jobId}/results endpoint.
// Get the result of an asynchronous Nuance bot GET job
func GetIntegrationsSpeechNuanceNuanceIntegrationIdBotJobResults(
	ctx context.Context,
	c *client.Client,
	nuanceIntegrationId string,
	botId string,
	jobId string,
) (*NuanceBot, error) {
	path := "/api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/{botId}/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"nuanceIntegrationId"+"}", url.PathEscape(fmt.Sprint(nuanceIntegrationId)))
	path = strings.ReplaceAll(path, "{"+"botId"+"}", url.PathEscape(fmt.Sprint(botId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *NuanceBot
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntegrationsSpeechNuanceNuanceIntegrationIdBotsOptions struct {
	PageNumber         *int
	PageSize           *int
	OnlyRegisteredBots *bool
}

// GetIntegrationsSpeechNuanceNuanceIntegrationIdBots calls the GET /api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots endpoint.
// Get a list of Nuance bots available in the specified Integration
//
// If the 'onlyRegisteredBots' param is set, the returned data will only include the Nuance bots which have configured client secrets within the Integration,  otherwise all of the Nuance bots available to the Integration's configured discovery credentials are returned.
func GetIntegrationsSpeechNuanceNuanceIntegrationIdBots(
	ctx context.Context,
	c *client.Client,
	nuanceIntegrationId string,
	opts *GetIntegrationsSpeechNuanceNuanceIntegrationIdBotsOptions,
) (*NuanceBotEntityListing, error) {
	path := "/api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots"
	path = strings.ReplaceAll(path, "{"+"nuanceIntegrationId"+"}", url.PathEscape(fmt.Sprint(nuanceIntegrationId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.OnlyRegisteredBots != nil {
			query.Set("onlyRegisteredBots", fmt.Sprint(*opts.OnlyRegisteredBots))
		}
	}
	var out *NuanceBotEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechNuanceNuanceIntegrationIdBotsAllPages fetches all pages from GetIntegrationsSpeechNuanceNuanceIntegrationIdBots and concatenates Entities into a single *NuanceBotEntityListing.
func GetIntegrationsSpeechNuanceNuanceIntegrationIdBotsAllPages(
	ctx context.Context,
	c *client.Client,
	nuanceIntegrationId string,
	opts *GetIntegrationsSpeechNuanceNuanceIntegrationIdBotsOptions,
) (*NuanceBotEntityListing, error) {
	var reqOpts GetIntegrationsSpeechNuanceNuanceIntegrationIdBotsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrationsSpeechNuanceNuanceIntegrationIdBots(
		ctx,
		c,
		nuanceIntegrationId,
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

		nextPage, err := GetIntegrationsSpeechNuanceNuanceIntegrationIdBots(
			ctx,
			c,
			nuanceIntegrationId,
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

// GetIntegrationsSpeechNuanceNuanceIntegrationIdBotsJob calls the GET /api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/jobs/{jobId} endpoint.
// Get the status of an asynchronous Nuance bots GET job
func GetIntegrationsSpeechNuanceNuanceIntegrationIdBotsJob(
	ctx context.Context,
	c *client.Client,
	nuanceIntegrationId string,
	jobId string,
) (*AsyncJob, error) {
	path := "/api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"nuanceIntegrationId"+"}", url.PathEscape(fmt.Sprint(nuanceIntegrationId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechNuanceNuanceIntegrationIdBotsJobResults calls the GET /api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/jobs/{jobId}/results endpoint.
// Get the result of an asynchronous Nuance bots GET job
func GetIntegrationsSpeechNuanceNuanceIntegrationIdBotsJobResults(
	ctx context.Context,
	c *client.Client,
	nuanceIntegrationId string,
	jobId string,
) (*NuanceBotEntityListing, error) {
	path := "/api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"nuanceIntegrationId"+"}", url.PathEscape(fmt.Sprint(nuanceIntegrationId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *NuanceBotEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechSttEngine calls the GET /api/v2/integrations/speech/stt/engines/{engineId} endpoint.
// Get details about a STT engine
func GetIntegrationsSpeechSttEngine(
	ctx context.Context,
	c *client.Client,
	engineId string,
) (*SttEngineEntity, error) {
	path := "/api/v2/integrations/speech/stt/engines/{engineId}"
	path = strings.ReplaceAll(path, "{"+"engineId"+"}", url.PathEscape(fmt.Sprint(engineId)))

	query := url.Values{}
	var out *SttEngineEntity
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntegrationsSpeechSttEnginesOptions struct {
	PageNumber *int
	PageSize   *int
	Name       *string
}

// GetIntegrationsSpeechSttEngines calls the GET /api/v2/integrations/speech/stt/engines endpoint.
// Get a list of STT engines enabled for org
func GetIntegrationsSpeechSttEngines(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsSpeechSttEnginesOptions,
) (*SttEngineEntityListing, error) {
	path := "/api/v2/integrations/speech/stt/engines"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
	}
	var out *SttEngineEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechSttEnginesAllPages fetches all pages from GetIntegrationsSpeechSttEngines and concatenates Entities into a single *SttEngineEntityListing.
func GetIntegrationsSpeechSttEnginesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsSpeechSttEnginesOptions,
) (*SttEngineEntityListing, error) {
	var reqOpts GetIntegrationsSpeechSttEnginesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrationsSpeechSttEngines(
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

		nextPage, err := GetIntegrationsSpeechSttEngines(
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

type GetIntegrationsSpeechTtsEngineOptions struct {
	IncludeVoices *bool
}

// GetIntegrationsSpeechTtsEngine calls the GET /api/v2/integrations/speech/tts/engines/{engineId} endpoint.
// Get details about a TTS engine
func GetIntegrationsSpeechTtsEngine(
	ctx context.Context,
	c *client.Client,
	engineId string,
	opts *GetIntegrationsSpeechTtsEngineOptions,
) (*TtsEngineEntity, error) {
	path := "/api/v2/integrations/speech/tts/engines/{engineId}"
	path = strings.ReplaceAll(path, "{"+"engineId"+"}", url.PathEscape(fmt.Sprint(engineId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeVoices != nil {
			query.Set("includeVoices", fmt.Sprint(*opts.IncludeVoices))
		}
	}
	var out *TtsEngineEntity
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechTtsEngineVoice calls the GET /api/v2/integrations/speech/tts/engines/{engineId}/voices/{voiceId} endpoint.
// Get details about a specific voice for a TTS engine
func GetIntegrationsSpeechTtsEngineVoice(
	ctx context.Context,
	c *client.Client,
	engineId string,
	voiceId string,
) (*TtsVoiceEntity, error) {
	path := "/api/v2/integrations/speech/tts/engines/{engineId}/voices/{voiceId}"
	path = strings.ReplaceAll(path, "{"+"engineId"+"}", url.PathEscape(fmt.Sprint(engineId)))
	path = strings.ReplaceAll(path, "{"+"voiceId"+"}", url.PathEscape(fmt.Sprint(voiceId)))

	query := url.Values{}
	var out *TtsVoiceEntity
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntegrationsSpeechTtsEngineVoicesOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetIntegrationsSpeechTtsEngineVoices calls the GET /api/v2/integrations/speech/tts/engines/{engineId}/voices endpoint.
// Get a list of voices for a TTS engine
func GetIntegrationsSpeechTtsEngineVoices(
	ctx context.Context,
	c *client.Client,
	engineId string,
	opts *GetIntegrationsSpeechTtsEngineVoicesOptions,
) (*TtsVoiceEntityListing, error) {
	path := "/api/v2/integrations/speech/tts/engines/{engineId}/voices"
	path = strings.ReplaceAll(path, "{"+"engineId"+"}", url.PathEscape(fmt.Sprint(engineId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *TtsVoiceEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechTtsEngineVoicesAllPages fetches all pages from GetIntegrationsSpeechTtsEngineVoices and concatenates Entities into a single *TtsVoiceEntityListing.
func GetIntegrationsSpeechTtsEngineVoicesAllPages(
	ctx context.Context,
	c *client.Client,
	engineId string,
	opts *GetIntegrationsSpeechTtsEngineVoicesOptions,
) (*TtsVoiceEntityListing, error) {
	var reqOpts GetIntegrationsSpeechTtsEngineVoicesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrationsSpeechTtsEngineVoices(
		ctx,
		c,
		engineId,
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

		nextPage, err := GetIntegrationsSpeechTtsEngineVoices(
			ctx,
			c,
			engineId,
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

type GetIntegrationsSpeechTtsEnginesOptions struct {
	PageNumber    *int
	PageSize      *int
	IncludeVoices *bool
	Name          *string
	Language      *string
}

// GetIntegrationsSpeechTtsEngines calls the GET /api/v2/integrations/speech/tts/engines endpoint.
// Get a list of TTS engines enabled for org
func GetIntegrationsSpeechTtsEngines(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsSpeechTtsEnginesOptions,
) (*TtsEngineEntityListing, error) {
	path := "/api/v2/integrations/speech/tts/engines"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.IncludeVoices != nil {
			query.Set("includeVoices", fmt.Sprint(*opts.IncludeVoices))
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.Language != nil {
			query.Set("language", *opts.Language)
		}
	}
	var out *TtsEngineEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechTtsEnginesAllPages fetches all pages from GetIntegrationsSpeechTtsEngines and concatenates Entities into a single *TtsEngineEntityListing.
func GetIntegrationsSpeechTtsEnginesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsSpeechTtsEnginesOptions,
) (*TtsEngineEntityListing, error) {
	var reqOpts GetIntegrationsSpeechTtsEnginesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrationsSpeechTtsEngines(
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

		nextPage, err := GetIntegrationsSpeechTtsEngines(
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

// GetIntegrationsSpeechTtsSettings calls the GET /api/v2/integrations/speech/tts/settings endpoint.
// Get TTS settings for an org
func GetIntegrationsSpeechTtsSettings(
	ctx context.Context,
	c *client.Client,
) (*TtsSettings, error) {
	path := "/api/v2/integrations/speech/tts/settings"

	query := url.Values{}
	var out *TtsSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsType calls the GET /api/v2/integrations/types/{typeId} endpoint.
// Get integration type.
func GetIntegrationsType(
	ctx context.Context,
	c *client.Client,
	typeId string,
) (*IntegrationType, error) {
	path := "/api/v2/integrations/types/{typeId}"
	path = strings.ReplaceAll(path, "{"+"typeId"+"}", url.PathEscape(fmt.Sprint(typeId)))

	query := url.Values{}
	var out *IntegrationType
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsTypeConfigschema calls the GET /api/v2/integrations/types/{typeId}/configschemas/{configType} endpoint.
// Get properties config schema for an integration type.
func GetIntegrationsTypeConfigschema(
	ctx context.Context,
	c *client.Client,
	typeId string,
	configType string,
) (*JsonSchemaDocument, error) {
	path := "/api/v2/integrations/types/{typeId}/configschemas/{configType}"
	path = strings.ReplaceAll(path, "{"+"typeId"+"}", url.PathEscape(fmt.Sprint(typeId)))
	path = strings.ReplaceAll(path, "{"+"configType"+"}", url.PathEscape(fmt.Sprint(configType)))

	query := url.Values{}
	var out *JsonSchemaDocument
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntegrationsTypesOptions struct {
	PageSize     *int
	PageNumber   *int
	SortBy       *string
	Expand       []string
	NextPage     *string
	PreviousPage *string
}

// GetIntegrationsTypes calls the GET /api/v2/integrations/types endpoint.
// List integration types
func GetIntegrationsTypes(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsTypesOptions,
) (*IntegrationTypeEntityListing, error) {
	path := "/api/v2/integrations/types"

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
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
	}
	var out *IntegrationTypeEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsTypesAllPages fetches all pages from GetIntegrationsTypes and concatenates Entities into a single *IntegrationTypeEntityListing.
func GetIntegrationsTypesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsTypesOptions,
) (*IntegrationTypeEntityListing, error) {
	var reqOpts GetIntegrationsTypesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrationsTypes(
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

		nextPage, err := GetIntegrationsTypes(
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

// GetIntegrationsUnifiedcommunicationsClientapp calls the GET /api/v2/integrations/unifiedcommunications/clientapps/{ucIntegrationId} endpoint.
// UC integration client application configuration.
//
// This endpoint returns basic UI configuration data for the specified Unified Communications integration client application.
func GetIntegrationsUnifiedcommunicationsClientapp(
	ctx context.Context,
	c *client.Client,
	ucIntegrationId string,
) (*UnifiedCommunicationsIntegration, error) {
	path := "/api/v2/integrations/unifiedcommunications/clientapps/{ucIntegrationId}"
	path = strings.ReplaceAll(path, "{"+"ucIntegrationId"+"}", url.PathEscape(fmt.Sprint(ucIntegrationId)))

	query := url.Values{}
	var out *UnifiedCommunicationsIntegration
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetIntegrationsUnifiedcommunicationsClientappsOptions struct {
	PageSize     *int
	PageNumber   *int
	SortBy       *string
	Expand       []string
	NextPage     *string
	PreviousPage *string
}

// GetIntegrationsUnifiedcommunicationsClientapps calls the GET /api/v2/integrations/unifiedcommunications/clientapps endpoint.
// List UC integration client application configurations.
//
// This endpoint returns basic UI configuration data for all Unified Communications integrations client applications enabled.
func GetIntegrationsUnifiedcommunicationsClientapps(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsUnifiedcommunicationsClientappsOptions,
) (*UnifiedCommunicationsIntegrationListing, error) {
	path := "/api/v2/integrations/unifiedcommunications/clientapps"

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
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
	}
	var out *UnifiedCommunicationsIntegrationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsUnifiedcommunicationsClientappsAllPages fetches all pages from GetIntegrationsUnifiedcommunicationsClientapps and concatenates Entities into a single *UnifiedCommunicationsIntegrationListing.
func GetIntegrationsUnifiedcommunicationsClientappsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsUnifiedcommunicationsClientappsOptions,
) (*UnifiedCommunicationsIntegrationListing, error) {
	var reqOpts GetIntegrationsUnifiedcommunicationsClientappsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrationsUnifiedcommunicationsClientapps(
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

		nextPage, err := GetIntegrationsUnifiedcommunicationsClientapps(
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

type GetIntegrationsUserappsOptions struct {
	PageSize     *int
	PageNumber   *int
	SortBy       *string
	Expand       []string
	NextPage     *string
	PreviousPage *string
	AppHost      *string
}

// GetIntegrationsUserapps calls the GET /api/v2/integrations/userapps endpoint.
// List permitted user app integrations for the logged in user
func GetIntegrationsUserapps(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsUserappsOptions,
) (*UserAppEntityListing, error) {
	path := "/api/v2/integrations/userapps"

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
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
		if opts.AppHost != nil {
			query.Set("appHost", *opts.AppHost)
		}
	}
	var out *UserAppEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsUserappsAllPages fetches all pages from GetIntegrationsUserapps and concatenates Entities into a single *UserAppEntityListing.
func GetIntegrationsUserappsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetIntegrationsUserappsOptions,
) (*UserAppEntityListing, error) {
	var reqOpts GetIntegrationsUserappsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetIntegrationsUserapps(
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

		nextPage, err := GetIntegrationsUserapps(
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

type PatchIntegrationOptions struct {
	PageSize     *int
	PageNumber   *int
	SortBy       *string
	Expand       []string
	NextPage     *string
	PreviousPage *string
}

// PatchIntegration calls the PATCH /api/v2/integrations/{integrationId} endpoint.
// Update an integration.
func PatchIntegration(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *Integration,
	opts *PatchIntegrationOptions,
) (*Integration, error) {
	path := "/api/v2/integrations/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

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
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.NextPage != nil {
			query.Set("nextPage", *opts.NextPage)
		}
		if opts.PreviousPage != nil {
			query.Set("previousPage", *opts.PreviousPage)
		}
	}
	var out *Integration
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchIntegrationsAction calls the PATCH /api/v2/integrations/actions/{actionId} endpoint.
// Patch an Action
func PatchIntegrationsAction(
	ctx context.Context,
	c *client.Client,
	actionId string,
	body *UpdateActionInput,
) (*Action, error) {
	path := "/api/v2/integrations/actions/{actionId}"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	var out *Action
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchIntegrationsActionDraft calls the PATCH /api/v2/integrations/actions/{actionId}/draft endpoint.
// Update an existing Draft
func PatchIntegrationsActionDraft(
	ctx context.Context,
	c *client.Client,
	actionId string,
	body *UpdateDraftInput,
) (*Action, error) {
	path := "/api/v2/integrations/actions/{actionId}/draft"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	var out *Action
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntegrations calls the POST /api/v2/integrations endpoint.
// Create an integration.
func PostIntegrations(
	ctx context.Context,
	c *client.Client,
	body *CreateIntegrationRequest,
) (*Integration, error) {
	path := "/api/v2/integrations"

	query := url.Values{}
	var out *Integration
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntegrationsActionDraft calls the POST /api/v2/integrations/actions/{actionId}/draft endpoint.
// Create a new Draft from existing Action
func PostIntegrationsActionDraft(
	ctx context.Context,
	c *client.Client,
	actionId string,
) (*Action, error) {
	path := "/api/v2/integrations/actions/{actionId}/draft"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	var out *Action
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntegrationsActionDraftPublish calls the POST /api/v2/integrations/actions/{actionId}/draft/publish endpoint.
// Publish a Draft and make it the active Action configuration
func PostIntegrationsActionDraftPublish(
	ctx context.Context,
	c *client.Client,
	actionId string,
	body *PublishDraftInput,
) (*Action, error) {
	path := "/api/v2/integrations/actions/{actionId}/draft/publish"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	var out *Action
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostIntegrationsActionDraftTestOptions struct {
	Flatten *bool
}

// PostIntegrationsActionDraftTest calls the POST /api/v2/integrations/actions/{actionId}/draft/test endpoint.
// Test the execution of a draft. Responses will show execution steps broken out with intermediate results to help in debugging.
func PostIntegrationsActionDraftTest(
	ctx context.Context,
	c *client.Client,
	actionId string,
	body map[string]map[string]any,
	opts *PostIntegrationsActionDraftTestOptions,
) (*TestExecutionResult, error) {
	path := "/api/v2/integrations/actions/{actionId}/draft/test"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	if opts != nil {
		if opts.Flatten != nil {
			query.Set("flatten", fmt.Sprint(*opts.Flatten))
		}
	}
	var out *TestExecutionResult
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostIntegrationsActionExecuteOptions struct {
	Flatten *bool
}

// PostIntegrationsActionExecute calls the POST /api/v2/integrations/actions/{actionId}/execute endpoint.
// Execute Action and return response from 3rd party.  Responses will follow the schemas defined on the Action for success and error.
func PostIntegrationsActionExecute(
	ctx context.Context,
	c *client.Client,
	actionId string,
	body map[string]map[string]any,
	opts *PostIntegrationsActionExecuteOptions,
) (map[string]any, error) {
	path := "/api/v2/integrations/actions/{actionId}/execute"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	if opts != nil {
		if opts.Flatten != nil {
			query.Set("flatten", fmt.Sprint(*opts.Flatten))
		}
	}
	var out map[string]any
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostIntegrationsActionTestOptions struct {
	Flatten *bool
}

// PostIntegrationsActionTest calls the POST /api/v2/integrations/actions/{actionId}/test endpoint.
// Test the execution of an action. Responses will show execution steps broken out with intermediate results to help in debugging.
func PostIntegrationsActionTest(
	ctx context.Context,
	c *client.Client,
	actionId string,
	body map[string]map[string]any,
	opts *PostIntegrationsActionTestOptions,
) (*TestExecutionResult, error) {
	path := "/api/v2/integrations/actions/{actionId}/test"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	if opts != nil {
		if opts.Flatten != nil {
			query.Set("flatten", fmt.Sprint(*opts.Flatten))
		}
	}
	var out *TestExecutionResult
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntegrationsActions calls the POST /api/v2/integrations/actions endpoint.
// Create a new Action. Not supported for 'Function Integration' actions. Function integrations must be created as drafts to allow managing of uploading required ZIP function package before they may be used as a published action.
func PostIntegrationsActions(
	ctx context.Context,
	c *client.Client,
	body *PostActionInput,
) (*Action, error) {
	path := "/api/v2/integrations/actions"

	query := url.Values{}
	var out *Action
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntegrationsActionsDrafts calls the POST /api/v2/integrations/actions/drafts endpoint.
// Create a new Draft
func PostIntegrationsActionsDrafts(
	ctx context.Context,
	c *client.Client,
	body *PostActionInput,
) (*Action, error) {
	path := "/api/v2/integrations/actions/drafts"

	query := url.Values{}
	var out *Action
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntegrationsCredentials calls the POST /api/v2/integrations/credentials endpoint.
// Create a set of credentials
func PostIntegrationsCredentials(
	ctx context.Context,
	c *client.Client,
	body *Credential,
) (*CredentialInfo, error) {
	path := "/api/v2/integrations/credentials"

	query := url.Values{}
	var out *CredentialInfo
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostIntegrationsSpeechNuanceNuanceIntegrationIdBotJobsOptions struct {
	Expand []string
}

// PostIntegrationsSpeechNuanceNuanceIntegrationIdBotJobs calls the POST /api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/{botId}/jobs endpoint.
// Get a Nuance bot in the specified Integration asynchronously
func PostIntegrationsSpeechNuanceNuanceIntegrationIdBotJobs(
	ctx context.Context,
	c *client.Client,
	nuanceIntegrationId string,
	botId string,
	body string,
	opts *PostIntegrationsSpeechNuanceNuanceIntegrationIdBotJobsOptions,
) (*AsyncJob, error) {
	path := "/api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/{botId}/jobs"
	path = strings.ReplaceAll(path, "{"+"nuanceIntegrationId"+"}", url.PathEscape(fmt.Sprint(nuanceIntegrationId)))
	path = strings.ReplaceAll(path, "{"+"botId"+"}", url.PathEscape(fmt.Sprint(botId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *AsyncJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostIntegrationsSpeechNuanceNuanceIntegrationIdBotsJobsOptions struct {
	PageNumber         *int
	PageSize           *int
	OnlyRegisteredBots *bool
}

// PostIntegrationsSpeechNuanceNuanceIntegrationIdBotsJobs calls the POST /api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/jobs endpoint.
// Get a list of Nuance bots in the specified Integration asynchronously
func PostIntegrationsSpeechNuanceNuanceIntegrationIdBotsJobs(
	ctx context.Context,
	c *client.Client,
	nuanceIntegrationId string,
	opts *PostIntegrationsSpeechNuanceNuanceIntegrationIdBotsJobsOptions,
) (*AsyncJob, error) {
	path := "/api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/jobs"
	path = strings.ReplaceAll(path, "{"+"nuanceIntegrationId"+"}", url.PathEscape(fmt.Sprint(nuanceIntegrationId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.OnlyRegisteredBots != nil {
			query.Set("onlyRegisteredBots", fmt.Sprint(*opts.OnlyRegisteredBots))
		}
	}
	var out *AsyncJob
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntegrationsSpeechNuanceNuanceIntegrationIdBotsLaunchValidate calls the POST /api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/launch/validate endpoint.
// Try out a single credential for a Nuance bot to know if the secret is correct
func PostIntegrationsSpeechNuanceNuanceIntegrationIdBotsLaunchValidate(
	ctx context.Context,
	c *client.Client,
	nuanceIntegrationId string,
	body *BotExecutionConfiguration,
) error {
	path := "/api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/launch/validate"
	path = strings.ReplaceAll(path, "{"+"nuanceIntegrationId"+"}", url.PathEscape(fmt.Sprint(nuanceIntegrationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostIntegrationsWebhookEvents calls the POST /api/v2/integrations/webhooks/{tokenId}/events endpoint.
// Invoke Webhook
func PostIntegrationsWebhookEvents(
	ctx context.Context,
	c *client.Client,
	tokenId string,
	body map[string]map[string]any,
) (*WebhookInvocationResponse, error) {
	path := "/api/v2/integrations/webhooks/{tokenId}/events"
	path = strings.ReplaceAll(path, "{"+"tokenId"+"}", url.PathEscape(fmt.Sprint(tokenId)))

	query := url.Values{}
	var out *WebhookInvocationResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIntegrationConfigCurrent calls the PUT /api/v2/integrations/{integrationId}/config/current endpoint.
// Update integration configuration.
func PutIntegrationConfigCurrent(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *IntegrationConfiguration,
) (*IntegrationConfiguration, error) {
	path := "/api/v2/integrations/{integrationId}/config/current"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *IntegrationConfiguration
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIntegrationsActionDraftFunction calls the PUT /api/v2/integrations/actions/{actionId}/draft/function endpoint.
// Update draft function settings.
func PutIntegrationsActionDraftFunction(
	ctx context.Context,
	c *client.Client,
	actionId string,
	body *Function,
) (*FunctionConfig, error) {
	path := "/api/v2/integrations/actions/{actionId}/draft/function"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	var out *FunctionConfig
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIntegrationsBotconnectorIntegrationIdBots calls the PUT /api/v2/integrations/botconnector/{integrationId}/bots endpoint.
// Set a list of botConnector bots plus versions for this integration
func PutIntegrationsBotconnectorIntegrationIdBots(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *BotList,
) error {
	path := "/api/v2/integrations/botconnector/{integrationId}/bots"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PUT", path, query, body, nil)
}

// PutIntegrationsCredential calls the PUT /api/v2/integrations/credentials/{credentialId} endpoint.
// Update a set of credentials
func PutIntegrationsCredential(
	ctx context.Context,
	c *client.Client,
	credentialId string,
	body *Credential,
) (*CredentialInfo, error) {
	path := "/api/v2/integrations/credentials/{credentialId}"
	path = strings.ReplaceAll(path, "{"+"credentialId"+"}", url.PathEscape(fmt.Sprint(credentialId)))

	query := url.Values{}
	var out *CredentialInfo
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIntegrationsSpeechNuanceNuanceIntegrationIdBotsLaunchSettings calls the PUT /api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/launch/settings endpoint.
// Update the Nuance bot list for the specific bots made available to Genesys Cloud in the specified Integration
func PutIntegrationsSpeechNuanceNuanceIntegrationIdBotsLaunchSettings(
	ctx context.Context,
	c *client.Client,
	nuanceIntegrationId string,
	body *NuanceBotLaunchSettings,
) error {
	path := "/api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/launch/settings"
	path = strings.ReplaceAll(path, "{"+"nuanceIntegrationId"+"}", url.PathEscape(fmt.Sprint(nuanceIntegrationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PUT", path, query, body, nil)
}

// PutIntegrationsSpeechTtsSettings calls the PUT /api/v2/integrations/speech/tts/settings endpoint.
// Update TTS settings for an org
func PutIntegrationsSpeechTtsSettings(
	ctx context.Context,
	c *client.Client,
	body *TtsSettings,
) (*TtsSettings, error) {
	path := "/api/v2/integrations/speech/tts/settings"

	query := url.Values{}
	var out *TtsSettings
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIntegrationsUnifiedcommunicationThirdpartypresences calls the PUT /api/v2/integrations/unifiedcommunications/{ucIntegrationId}/thirdpartypresences endpoint.
// Bulk integration presence ingestion
//
// This endpoint accepts bulk presence updates from a 3rd-party presence integration and maps the 3rd-party user to a Genesys Cloud user via the matching email address. The 3rd-party presence value will be mapped to a Genesys Cloud organization presence definition value.
func PutIntegrationsUnifiedcommunicationThirdpartypresences(
	ctx context.Context,
	c *client.Client,
	ucIntegrationId string,
	body []*UCThirdPartyPresence,
) (string, error) {
	path := "/api/v2/integrations/unifiedcommunications/{ucIntegrationId}/thirdpartypresences"
	path = strings.ReplaceAll(path, "{"+"ucIntegrationId"+"}", url.PathEscape(fmt.Sprint(ucIntegrationId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
