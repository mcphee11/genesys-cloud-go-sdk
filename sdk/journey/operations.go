package journey

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteJourneyActionmap calls the DELETE /api/v2/journey/actionmaps/{actionMapId} endpoint.
// Delete single action map.
func DeleteJourneyActionmap(
	ctx context.Context,
	c *client.Client,
	actionMapId string,
) error {
	path := "/api/v2/journey/actionmaps/{actionMapId}"
	path = strings.ReplaceAll(path, "{"+"actionMapId"+"}", url.PathEscape(fmt.Sprint(actionMapId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type DeleteJourneyActiontemplateOptions struct {
	HardDelete *bool
}

// DeleteJourneyActiontemplate calls the DELETE /api/v2/journey/actiontemplates/{actionTemplateId} endpoint.
// Delete a single action template.
func DeleteJourneyActiontemplate(
	ctx context.Context,
	c *client.Client,
	actionTemplateId string,
	opts *DeleteJourneyActiontemplateOptions,
) error {
	path := "/api/v2/journey/actiontemplates/{actionTemplateId}"
	path = strings.ReplaceAll(path, "{"+"actionTemplateId"+"}", url.PathEscape(fmt.Sprint(actionTemplateId)))

	query := url.Values{}
	if opts != nil {
		if opts.HardDelete != nil {
			query.Set("hardDelete", fmt.Sprint(*opts.HardDelete))
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteJourneyExternaleventsConfiguration calls the DELETE /api/v2/journey/externalevents/configurations/{configId} endpoint.
// Delete an external events configuration.
func DeleteJourneyExternaleventsConfiguration(
	ctx context.Context,
	c *client.Client,
	configId string,
) error {
	path := "/api/v2/journey/externalevents/configurations/{configId}"
	path = strings.ReplaceAll(path, "{"+"configId"+"}", url.PathEscape(fmt.Sprint(configId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteJourneyExternaleventsSchema calls the DELETE /api/v2/journey/externalevents/schemas/{schemaId} endpoint.
// Delete a schema
func DeleteJourneyExternaleventsSchema(
	ctx context.Context,
	c *client.Client,
	schemaId string,
) error {
	path := "/api/v2/journey/externalevents/schemas/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteJourneyOutcomesPredictor calls the DELETE /api/v2/journey/outcomes/predictors/{predictorId} endpoint.
// Deprecated. Delete an outcome predictor.
//
// Journey Outcomes is being removed. See https://help.genesys.cloud/announcements/genesys-cloud/deprecation-journey-outcomes/
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func DeleteJourneyOutcomesPredictor(
	ctx context.Context,
	c *client.Client,
	predictorId string,
) error {
	path := "/api/v2/journey/outcomes/predictors/{predictorId}"
	path = strings.ReplaceAll(path, "{"+"predictorId"+"}", url.PathEscape(fmt.Sprint(predictorId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteJourneySegment calls the DELETE /api/v2/journey/segments/{segmentId} endpoint.
// Delete a segment.
func DeleteJourneySegment(
	ctx context.Context,
	c *client.Client,
	segmentId string,
) error {
	path := "/api/v2/journey/segments/{segmentId}"
	path = strings.ReplaceAll(path, "{"+"segmentId"+"}", url.PathEscape(fmt.Sprint(segmentId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteJourneyView calls the DELETE /api/v2/journey/views/{viewId} endpoint.
// Delete a Journey View by ID
//
// deletes all versions
func DeleteJourneyView(
	ctx context.Context,
	c *client.Client,
	viewId string,
) error {
	path := "/api/v2/journey/views/{viewId}"
	path = strings.ReplaceAll(path, "{"+"viewId"+"}", url.PathEscape(fmt.Sprint(viewId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteJourneyViewSchedules calls the DELETE /api/v2/journey/views/{viewId}/schedules endpoint.
// Delete the Schedule of a JourneyView
func DeleteJourneyViewSchedules(
	ctx context.Context,
	c *client.Client,
	viewId string,
) (*JourneyViewSchedule, error) {
	path := "/api/v2/journey/views/{viewId}/schedules"
	path = strings.ReplaceAll(path, "{"+"viewId"+"}", url.PathEscape(fmt.Sprint(viewId)))

	query := url.Values{}
	var out *JourneyViewSchedule
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyActionmap calls the GET /api/v2/journey/actionmaps/{actionMapId} endpoint.
// Retrieve a single action map.
func GetJourneyActionmap(
	ctx context.Context,
	c *client.Client,
	actionMapId string,
) (*ActionMap, error) {
	path := "/api/v2/journey/actionmaps/{actionMapId}"
	path = strings.ReplaceAll(path, "{"+"actionMapId"+"}", url.PathEscape(fmt.Sprint(actionMapId)))

	query := url.Values{}
	var out *ActionMap
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetJourneyActionmapsOptions struct {
	PageNumber   *int
	PageSize     *int
	SortBy       *string
	FilterField  *string
	FilterValue  *string
	ActionMapIds []string
	QueryFields  []string
	QueryValue   *string
}

// GetJourneyActionmaps calls the GET /api/v2/journey/actionmaps endpoint.
// Retrieve all action maps.
func GetJourneyActionmaps(
	ctx context.Context,
	c *client.Client,
	opts *GetJourneyActionmapsOptions,
) (*ActionMapListing, error) {
	path := "/api/v2/journey/actionmaps"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.FilterField != nil {
			query.Set("filterField", *opts.FilterField)
		}
		if opts.FilterValue != nil {
			query.Set("filterValue", *opts.FilterValue)
		}
		for _, v := range opts.ActionMapIds {
			if v != "" {
				query.Add("actionMapIds", v)
			}
		}
		for _, v := range opts.QueryFields {
			if v != "" {
				query.Add("queryFields", v)
			}
		}
		if opts.QueryValue != nil {
			query.Set("queryValue", *opts.QueryValue)
		}
	}
	var out *ActionMapListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyActionmapsAllPages fetches all pages from GetJourneyActionmaps and concatenates Entities into a single *ActionMapListing.
func GetJourneyActionmapsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetJourneyActionmapsOptions,
) (*ActionMapListing, error) {
	var reqOpts GetJourneyActionmapsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetJourneyActionmaps(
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

		nextPage, err := GetJourneyActionmaps(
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

// GetJourneyActionmapsEstimatesJob calls the GET /api/v2/journey/actionmaps/estimates/jobs/{jobId} endpoint.
// Deprecated. Get status of job.
//
// Journey Outcomes is being removed. See https://help.genesys.cloud/announcements/genesys-cloud/deprecation-journey-outcomes/
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetJourneyActionmapsEstimatesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (string, error) {
	path := "/api/v2/journey/actionmaps/estimates/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyActionmapsEstimatesJobResults calls the GET /api/v2/journey/actionmaps/estimates/jobs/{jobId}/results endpoint.
// Deprecated. Get estimates from completed job.
//
// Journey Outcomes is being removed. See https://help.genesys.cloud/announcements/genesys-cloud/deprecation-journey-outcomes/
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetJourneyActionmapsEstimatesJobResults(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*ActionMapEstimateResult, error) {
	path := "/api/v2/journey/actionmaps/estimates/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ActionMapEstimateResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyActiontarget calls the GET /api/v2/journey/actiontargets/{actionTargetId} endpoint.
// Deprecated. Retrieve a single action target.
//
// ACD Chat v2.0 in Genesys Predictive Engagement is deprecated and being removed. See https://community.genesys.com/discussion/deprecation-acd-chat-v20-support-in-genesys-predictive-engagement
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetJourneyActiontarget(
	ctx context.Context,
	c *client.Client,
	actionTargetId string,
) (*ActionTarget, error) {
	path := "/api/v2/journey/actiontargets/{actionTargetId}"
	path = strings.ReplaceAll(path, "{"+"actionTargetId"+"}", url.PathEscape(fmt.Sprint(actionTargetId)))

	query := url.Values{}
	var out *ActionTarget
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetJourneyActiontargetsOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetJourneyActiontargets calls the GET /api/v2/journey/actiontargets endpoint.
// Deprecated. Retrieve all action targets.
//
// ACD Chat v2.0 in Genesys Predictive Engagement is deprecated and being removed. See https://community.genesys.com/discussion/deprecation-acd-chat-v20-support-in-genesys-predictive-engagement
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetJourneyActiontargets(
	ctx context.Context,
	c *client.Client,
	opts *GetJourneyActiontargetsOptions,
) (*ActionTargetListing, error) {
	path := "/api/v2/journey/actiontargets"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *ActionTargetListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyActiontargetsAllPages fetches all pages from GetJourneyActiontargets and concatenates Entities into a single *ActionTargetListing.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetJourneyActiontargetsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetJourneyActiontargetsOptions,
) (*ActionTargetListing, error) {
	var reqOpts GetJourneyActiontargetsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetJourneyActiontargets(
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

		nextPage, err := GetJourneyActiontargets(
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

// GetJourneyActiontemplate calls the GET /api/v2/journey/actiontemplates/{actionTemplateId} endpoint.
// Retrieve a single action template.
func GetJourneyActiontemplate(
	ctx context.Context,
	c *client.Client,
	actionTemplateId string,
) (*ActionTemplate, error) {
	path := "/api/v2/journey/actiontemplates/{actionTemplateId}"
	path = strings.ReplaceAll(path, "{"+"actionTemplateId"+"}", url.PathEscape(fmt.Sprint(actionTemplateId)))

	query := url.Values{}
	var out *ActionTemplate
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetJourneyActiontemplatesOptions struct {
	PageNumber  *int
	PageSize    *int
	SortBy      *string
	MediaType   *string
	State       *string
	QueryFields []string
	QueryValue  *string
}

// GetJourneyActiontemplates calls the GET /api/v2/journey/actiontemplates endpoint.
// Retrieve all action templates.
func GetJourneyActiontemplates(
	ctx context.Context,
	c *client.Client,
	opts *GetJourneyActiontemplatesOptions,
) (*ActionTemplateListing, error) {
	path := "/api/v2/journey/actiontemplates"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.MediaType != nil {
			query.Set("mediaType", *opts.MediaType)
		}
		if opts.State != nil {
			query.Set("state", *opts.State)
		}
		for _, v := range opts.QueryFields {
			if v != "" {
				query.Add("queryFields", v)
			}
		}
		if opts.QueryValue != nil {
			query.Set("queryValue", *opts.QueryValue)
		}
	}
	var out *ActionTemplateListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyActiontemplatesAllPages fetches all pages from GetJourneyActiontemplates and concatenates Entities into a single *ActionTemplateListing.
func GetJourneyActiontemplatesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetJourneyActiontemplatesOptions,
) (*ActionTemplateListing, error) {
	var reqOpts GetJourneyActiontemplatesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetJourneyActiontemplates(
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

		nextPage, err := GetJourneyActiontemplates(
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

type GetJourneyDeploymentCustomerPingOptions struct {
	Dl                          *string
	Dt                          *string
	AppNamespace                *string
	SessionId                   *string
	SinceLastBeaconMilliseconds *int64
}

// GetJourneyDeploymentCustomerPing calls the GET /api/v2/journey/deployments/{deploymentId}/customers/{customerCookieId}/ping endpoint.
// Send a ping.
func GetJourneyDeploymentCustomerPing(
	ctx context.Context,
	c *client.Client,
	deploymentId string,
	customerCookieId string,
	opts *GetJourneyDeploymentCustomerPingOptions,
) (*DeploymentPing, error) {
	path := "/api/v2/journey/deployments/{deploymentId}/customers/{customerCookieId}/ping"
	path = strings.ReplaceAll(path, "{"+"deploymentId"+"}", url.PathEscape(fmt.Sprint(deploymentId)))
	path = strings.ReplaceAll(path, "{"+"customerCookieId"+"}", url.PathEscape(fmt.Sprint(customerCookieId)))

	query := url.Values{}
	if opts != nil {
		if opts.Dl != nil {
			query.Set("dl", *opts.Dl)
		}
		if opts.Dt != nil {
			query.Set("dt", *opts.Dt)
		}
		if opts.AppNamespace != nil {
			query.Set("appNamespace", *opts.AppNamespace)
		}
		if opts.SessionId != nil {
			query.Set("sessionId", *opts.SessionId)
		}
		if opts.SinceLastBeaconMilliseconds != nil {
			query.Set("sinceLastBeaconMilliseconds", fmt.Sprint(*opts.SinceLastBeaconMilliseconds))
		}
	}
	var out *DeploymentPing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyExternaleventsConfiguration calls the GET /api/v2/journey/externalevents/configurations/{configId} endpoint.
// Get an external events configuration
func GetJourneyExternaleventsConfiguration(
	ctx context.Context,
	c *client.Client,
	configId string,
) (*ExternalEventsConfiguration, error) {
	path := "/api/v2/journey/externalevents/configurations/{configId}"
	path = strings.ReplaceAll(path, "{"+"configId"+"}", url.PathEscape(fmt.Sprint(configId)))

	query := url.Values{}
	var out *ExternalEventsConfiguration
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetJourneyExternaleventsConfigurationsOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetJourneyExternaleventsConfigurations calls the GET /api/v2/journey/externalevents/configurations endpoint.
// Get all external event configurations.
func GetJourneyExternaleventsConfigurations(
	ctx context.Context,
	c *client.Client,
	opts *GetJourneyExternaleventsConfigurationsOptions,
) (*ExternalEventsConfigurationListing, error) {
	path := "/api/v2/journey/externalevents/configurations"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *ExternalEventsConfigurationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyExternaleventsConfigurationsAllPages fetches all pages from GetJourneyExternaleventsConfigurations and concatenates Entities into a single *ExternalEventsConfigurationListing.
func GetJourneyExternaleventsConfigurationsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetJourneyExternaleventsConfigurationsOptions,
) (*ExternalEventsConfigurationListing, error) {
	var reqOpts GetJourneyExternaleventsConfigurationsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetJourneyExternaleventsConfigurations(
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

		nextPage, err := GetJourneyExternaleventsConfigurations(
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

// GetJourneyExternaleventsSchema calls the GET /api/v2/journey/externalevents/schemas/{schemaId} endpoint.
// Get a schema
func GetJourneyExternaleventsSchema(
	ctx context.Context,
	c *client.Client,
	schemaId string,
) (*JourneyExternalEventsSchema, error) {
	path := "/api/v2/journey/externalevents/schemas/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *JourneyExternalEventsSchema
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyExternaleventsSchemaVersion calls the GET /api/v2/journey/externalevents/schemas/{schemaId}/versions/{versionId} endpoint.
// Get a specific version of a schema
func GetJourneyExternaleventsSchemaVersion(
	ctx context.Context,
	c *client.Client,
	schemaId string,
	versionId string,
) (*JourneyExternalEventsSchema, error) {
	path := "/api/v2/journey/externalevents/schemas/{schemaId}/versions/{versionId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	var out *JourneyExternalEventsSchema
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyExternaleventsSchemaVersions calls the GET /api/v2/journey/externalevents/schemas/{schemaId}/versions endpoint.
// Get all versions of a External Events schema
func GetJourneyExternaleventsSchemaVersions(
	ctx context.Context,
	c *client.Client,
	schemaId string,
) (*JourneyExternalEventsSchemaListing, error) {
	path := "/api/v2/journey/externalevents/schemas/{schemaId}/versions"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *JourneyExternalEventsSchemaListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyExternaleventsSchemas calls the GET /api/v2/journey/externalevents/schemas endpoint.
// Get a list of schemas.
func GetJourneyExternaleventsSchemas(
	ctx context.Context,
	c *client.Client,
) (*JourneyExternalEventsSchemaListing, error) {
	path := "/api/v2/journey/externalevents/schemas"

	query := url.Values{}
	var out *JourneyExternalEventsSchemaListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyExternaleventsSchemasCoretype calls the GET /api/v2/journey/externalevents/schemas/coretypes/{coreTypeName} endpoint.
// Get a core type from which all schemas are built
func GetJourneyExternaleventsSchemasCoretype(
	ctx context.Context,
	c *client.Client,
	coreTypeName string,
) (*Coretype, error) {
	path := "/api/v2/journey/externalevents/schemas/coretypes/{coreTypeName}"
	path = strings.ReplaceAll(path, "{"+"coreTypeName"+"}", url.PathEscape(fmt.Sprint(coreTypeName)))

	query := url.Values{}
	var out *Coretype
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyExternaleventsSchemasCoretypes calls the GET /api/v2/journey/externalevents/schemas/coretypes endpoint.
// Get the list of core types enabled for a specific namespace.
func GetJourneyExternaleventsSchemasCoretypes(
	ctx context.Context,
	c *client.Client,
) (*CoretypeListing, error) {
	path := "/api/v2/journey/externalevents/schemas/coretypes"

	query := url.Values{}
	var out *CoretypeListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyExternaleventsSchemasLimits calls the GET /api/v2/journey/externalevents/schemas/limits endpoint.
// Get quantitative limits on schemas
func GetJourneyExternaleventsSchemasLimits(
	ctx context.Context,
	c *client.Client,
) (*SchemaQuantityLimits, error) {
	path := "/api/v2/journey/externalevents/schemas/limits"

	query := url.Values{}
	var out *SchemaQuantityLimits
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyOutcomesPredictor calls the GET /api/v2/journey/outcomes/predictors/{predictorId} endpoint.
// Deprecated. Retrieve a single outcome predictor.
//
// Journey Outcomes is being removed. See https://help.genesys.cloud/announcements/genesys-cloud/deprecation-journey-outcomes/
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetJourneyOutcomesPredictor(
	ctx context.Context,
	c *client.Client,
	predictorId string,
) (*OutcomePredictor, error) {
	path := "/api/v2/journey/outcomes/predictors/{predictorId}"
	path = strings.ReplaceAll(path, "{"+"predictorId"+"}", url.PathEscape(fmt.Sprint(predictorId)))

	query := url.Values{}
	var out *OutcomePredictor
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyOutcomesPredictors calls the GET /api/v2/journey/outcomes/predictors endpoint.
// Deprecated. Retrieve all outcome predictors.
//
// Journey Outcomes is being removed. See https://help.genesys.cloud/announcements/genesys-cloud/deprecation-journey-outcomes/
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetJourneyOutcomesPredictors(
	ctx context.Context,
	c *client.Client,
) (*OutcomePredictorListing, error) {
	path := "/api/v2/journey/outcomes/predictors"

	query := url.Values{}
	var out *OutcomePredictorListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneySegment calls the GET /api/v2/journey/segments/{segmentId} endpoint.
// Retrieve a single segment.
func GetJourneySegment(
	ctx context.Context,
	c *client.Client,
	segmentId string,
) (*JourneySegment, error) {
	path := "/api/v2/journey/segments/{segmentId}"
	path = strings.ReplaceAll(path, "{"+"segmentId"+"}", url.PathEscape(fmt.Sprint(segmentId)))

	query := url.Values{}
	var out *JourneySegment
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetJourneySegmentsOptions struct {
	SortBy       *string
	PageSize     *int
	PageNumber   *int
	IsActive     *bool
	SegmentIds   []string
	QueryFields  []string
	QueryValue   *string
	DisplayNames []string
}

// GetJourneySegments calls the GET /api/v2/journey/segments endpoint.
// Retrieve all segments.
func GetJourneySegments(
	ctx context.Context,
	c *client.Client,
	opts *GetJourneySegmentsOptions,
) (*SegmentListing, error) {
	path := "/api/v2/journey/segments"

	query := url.Values{}
	if opts != nil {
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.IsActive != nil {
			query.Set("isActive", fmt.Sprint(*opts.IsActive))
		}
		for _, v := range opts.SegmentIds {
			if v != "" {
				query.Add("segmentIds", v)
			}
		}
		for _, v := range opts.QueryFields {
			if v != "" {
				query.Add("queryFields", v)
			}
		}
		if opts.QueryValue != nil {
			query.Set("queryValue", *opts.QueryValue)
		}
		for _, v := range opts.DisplayNames {
			if v != "" {
				query.Add("displayNames", v)
			}
		}
	}
	var out *SegmentListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneySegmentsAllPages fetches all pages from GetJourneySegments and concatenates Entities into a single *SegmentListing.
func GetJourneySegmentsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetJourneySegmentsOptions,
) (*SegmentListing, error) {
	var reqOpts GetJourneySegmentsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetJourneySegments(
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

		nextPage, err := GetJourneySegments(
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

// GetJourneySession calls the GET /api/v2/journey/sessions/{sessionId} endpoint.
// Retrieve a single session.
func GetJourneySession(
	ctx context.Context,
	c *client.Client,
	sessionId string,
) (*Session, error) {
	path := "/api/v2/journey/sessions/{sessionId}"
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))

	query := url.Values{}
	var out *Session
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetJourneySessionEventsOptions struct {
	PageSize  *string
	After     *string
	EventType *string
}

// GetJourneySessionEvents calls the GET /api/v2/journey/sessions/{sessionId}/events endpoint.
// Retrieve all events for a given session.
func GetJourneySessionEvents(
	ctx context.Context,
	c *client.Client,
	sessionId string,
	opts *GetJourneySessionEventsOptions,
) (*EventListing, error) {
	path := "/api/v2/journey/sessions/{sessionId}/events"
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.EventType != nil {
			query.Set("eventType", *opts.EventType)
		}
	}
	var out *EventListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneySessionOutcomescores calls the GET /api/v2/journey/sessions/{sessionId}/outcomescores endpoint.
// Deprecated. Retrieve latest outcome score associated with a session for all outcomes.
//
// Journey Outcomes is being removed. See https://help.genesys.cloud/announcements/genesys-cloud/deprecation-journey-outcomes/
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetJourneySessionOutcomescores(
	ctx context.Context,
	c *client.Client,
	sessionId string,
) (*OutcomeScoresResult, error) {
	path := "/api/v2/journey/sessions/{sessionId}/outcomescores"
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))

	query := url.Values{}
	var out *OutcomeScoresResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyView calls the GET /api/v2/journey/views/{viewId} endpoint.
// Get a Journey View by ID
//
// returns the latest version
func GetJourneyView(
	ctx context.Context,
	c *client.Client,
	viewId string,
) (*JourneyView, error) {
	path := "/api/v2/journey/views/{viewId}"
	path = strings.ReplaceAll(path, "{"+"viewId"+"}", url.PathEscape(fmt.Sprint(viewId)))

	query := url.Values{}
	var out *JourneyView
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyViewSchedules calls the GET /api/v2/journey/views/{viewId}/schedules endpoint.
// Get the Schedule for a JourneyView
func GetJourneyViewSchedules(
	ctx context.Context,
	c *client.Client,
	viewId string,
) (*JourneyViewSchedule, error) {
	path := "/api/v2/journey/views/{viewId}/schedules"
	path = strings.ReplaceAll(path, "{"+"viewId"+"}", url.PathEscape(fmt.Sprint(viewId)))

	query := url.Values{}
	var out *JourneyViewSchedule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyViewVersion calls the GET /api/v2/journey/views/{viewId}/versions/{versionId} endpoint.
// Get a Journey View by ID and version
func GetJourneyViewVersion(
	ctx context.Context,
	c *client.Client,
	viewId string,
	versionId string,
) (*JourneyView, error) {
	path := "/api/v2/journey/views/{viewId}/versions/{versionId}"
	path = strings.ReplaceAll(path, "{"+"viewId"+"}", url.PathEscape(fmt.Sprint(viewId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	var out *JourneyView
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyViewVersionChart calls the GET /api/v2/journey/views/{viewId}/versions/{journeyViewVersion}/charts/{chartId} endpoint.
// Get a Chart by ID
//
// returns the latest version
func GetJourneyViewVersionChart(
	ctx context.Context,
	c *client.Client,
	viewId string,
	journeyViewVersion string,
	chartId string,
) (*JourneyViewChart, error) {
	path := "/api/v2/journey/views/{viewId}/versions/{journeyViewVersion}/charts/{chartId}"
	path = strings.ReplaceAll(path, "{"+"viewId"+"}", url.PathEscape(fmt.Sprint(viewId)))
	path = strings.ReplaceAll(path, "{"+"journeyViewVersion"+"}", url.PathEscape(fmt.Sprint(journeyViewVersion)))
	path = strings.ReplaceAll(path, "{"+"chartId"+"}", url.PathEscape(fmt.Sprint(chartId)))

	query := url.Values{}
	var out *JourneyViewChart
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyViewVersionChartVersion calls the GET /api/v2/journey/views/{viewId}/versions/{journeyViewVersion}/charts/{chartId}/versions/{chartVersion} endpoint.
// Get a Chart by ID and version
func GetJourneyViewVersionChartVersion(
	ctx context.Context,
	c *client.Client,
	viewId string,
	journeyViewVersion string,
	chartId string,
	chartVersion string,
) (*JourneyViewChart, error) {
	path := "/api/v2/journey/views/{viewId}/versions/{journeyViewVersion}/charts/{chartId}/versions/{chartVersion}"
	path = strings.ReplaceAll(path, "{"+"viewId"+"}", url.PathEscape(fmt.Sprint(viewId)))
	path = strings.ReplaceAll(path, "{"+"journeyViewVersion"+"}", url.PathEscape(fmt.Sprint(journeyViewVersion)))
	path = strings.ReplaceAll(path, "{"+"chartId"+"}", url.PathEscape(fmt.Sprint(chartId)))
	path = strings.ReplaceAll(path, "{"+"chartVersion"+"}", url.PathEscape(fmt.Sprint(chartVersion)))

	query := url.Values{}
	var out *JourneyViewChart
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyViewVersionJob calls the GET /api/v2/journey/views/{viewId}/versions/{journeyVersionId}/jobs/{jobId} endpoint.
// Get the job for a journey view version.
func GetJourneyViewVersionJob(
	ctx context.Context,
	c *client.Client,
	viewId string,
	journeyVersionId string,
	jobId string,
) (*JourneyViewJob, error) {
	path := "/api/v2/journey/views/{viewId}/versions/{journeyVersionId}/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"viewId"+"}", url.PathEscape(fmt.Sprint(viewId)))
	path = strings.ReplaceAll(path, "{"+"journeyVersionId"+"}", url.PathEscape(fmt.Sprint(journeyVersionId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *JourneyViewJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyViewVersionJobResults calls the GET /api/v2/journey/views/{viewId}/versions/{journeyViewVersion}/jobs/{jobId}/results endpoint.
// Get the result of a job for a journey view version.
func GetJourneyViewVersionJobResults(
	ctx context.Context,
	c *client.Client,
	viewId string,
	journeyViewVersion string,
	jobId string,
) (*JourneyViewResult, error) {
	path := "/api/v2/journey/views/{viewId}/versions/{journeyViewVersion}/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"viewId"+"}", url.PathEscape(fmt.Sprint(viewId)))
	path = strings.ReplaceAll(path, "{"+"journeyViewVersion"+"}", url.PathEscape(fmt.Sprint(journeyViewVersion)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *JourneyViewResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyViewVersionJobResultsChart calls the GET /api/v2/journey/views/{viewId}/versions/{journeyVersionId}/jobs/{jobId}/results/charts/{chartId} endpoint.
// Get the chart result associated with a journey view job.
func GetJourneyViewVersionJobResultsChart(
	ctx context.Context,
	c *client.Client,
	viewId string,
	journeyVersionId string,
	jobId string,
	chartId string,
) (*JourneyViewChartResult, error) {
	path := "/api/v2/journey/views/{viewId}/versions/{journeyVersionId}/jobs/{jobId}/results/charts/{chartId}"
	path = strings.ReplaceAll(path, "{"+"viewId"+"}", url.PathEscape(fmt.Sprint(viewId)))
	path = strings.ReplaceAll(path, "{"+"journeyVersionId"+"}", url.PathEscape(fmt.Sprint(journeyVersionId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))
	path = strings.ReplaceAll(path, "{"+"chartId"+"}", url.PathEscape(fmt.Sprint(chartId)))

	query := url.Values{}
	var out *JourneyViewChartResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyViewVersionJobsLatest calls the GET /api/v2/journey/views/{viewId}/versions/{journeyVersionId}/jobs/latest endpoint.
// Get the latest job of a journey view version.
func GetJourneyViewVersionJobsLatest(
	ctx context.Context,
	c *client.Client,
	viewId string,
	journeyVersionId string,
) (*JourneyViewJob, error) {
	path := "/api/v2/journey/views/{viewId}/versions/{journeyVersionId}/jobs/latest"
	path = strings.ReplaceAll(path, "{"+"viewId"+"}", url.PathEscape(fmt.Sprint(viewId)))
	path = strings.ReplaceAll(path, "{"+"journeyVersionId"+"}", url.PathEscape(fmt.Sprint(journeyVersionId)))

	query := url.Values{}
	var out *JourneyViewJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetJourneyViewsOptions struct {
	PageNumber      *int
	PageSize        *int
	NameOrCreatedBy *string
	Expand          *string
	Id              *string
}

// GetJourneyViews calls the GET /api/v2/journey/views endpoint.
// Get a list of Journey Views
func GetJourneyViews(
	ctx context.Context,
	c *client.Client,
	opts *GetJourneyViewsOptions,
) (*JourneyViewListing, error) {
	path := "/api/v2/journey/views"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.NameOrCreatedBy != nil {
			query.Set("nameOrCreatedBy", *opts.NameOrCreatedBy)
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.Id != nil {
			query.Set("id", *opts.Id)
		}
	}
	var out *JourneyViewListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyViewsAllPages fetches all pages from GetJourneyViews and concatenates Entities into a single *JourneyViewListing.
func GetJourneyViewsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetJourneyViewsOptions,
) (*JourneyViewListing, error) {
	var reqOpts GetJourneyViewsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetJourneyViews(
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

		nextPage, err := GetJourneyViews(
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

// GetJourneyViewsDataDetails calls the GET /api/v2/journey/views/data/details endpoint.
// Get details about the data available for journey queries including oldest and newest event dates
func GetJourneyViewsDataDetails(
	ctx context.Context,
	c *client.Client,
) (*DataRange, error) {
	path := "/api/v2/journey/views/data/details"

	query := url.Values{}
	var out *DataRange
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetJourneyViewsEffortScoresOptions struct {
	Days *int
	Band *string
}

// GetJourneyViewsEffortScores calls the GET /api/v2/journey/views/effort/scores endpoint.
// Get effort score data
func GetJourneyViewsEffortScores(
	ctx context.Context,
	c *client.Client,
	opts *GetJourneyViewsEffortScoresOptions,
) (*EffortScoreResponse, error) {
	path := "/api/v2/journey/views/effort/scores"

	query := url.Values{}
	if opts != nil {
		if opts.Days != nil {
			query.Set("days", fmt.Sprint(*opts.Days))
		}
		if opts.Band != nil {
			query.Set("band", *opts.Band)
		}
	}
	var out *EffortScoreResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyViewsEventdefinition calls the GET /api/v2/journey/views/eventdefinitions/{eventDefinitionId} endpoint.
// Get an Event Definition
func GetJourneyViewsEventdefinition(
	ctx context.Context,
	c *client.Client,
	eventDefinitionId string,
) (*JourneyEventDefinition, error) {
	path := "/api/v2/journey/views/eventdefinitions/{eventDefinitionId}"
	path = strings.ReplaceAll(path, "{"+"eventDefinitionId"+"}", url.PathEscape(fmt.Sprint(eventDefinitionId)))

	query := url.Values{}
	var out *JourneyEventDefinition
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyViewsEventdefinitions calls the GET /api/v2/journey/views/eventdefinitions endpoint.
// Get a list of Event Definitions
func GetJourneyViewsEventdefinitions(
	ctx context.Context,
	c *client.Client,
) (*JourneyEventDefinitionListing, error) {
	path := "/api/v2/journey/views/eventdefinitions"

	query := url.Values{}
	var out *JourneyEventDefinitionListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyViewsEventdefinitionsExternal calls the GET /api/v2/journey/views/eventdefinitions/external endpoint.
// Get external events for journey views
func GetJourneyViewsEventdefinitionsExternal(
	ctx context.Context,
	c *client.Client,
) (*GetExternalEventsResponse, error) {
	path := "/api/v2/journey/views/eventdefinitions/external"

	query := url.Values{}
	var out *GetExternalEventsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyViewsEventdefinitionsExternalChanges calls the GET /api/v2/journey/views/eventdefinitions/external/changes endpoint.
// Get changes in external event definitions
func GetJourneyViewsEventdefinitionsExternalChanges(
	ctx context.Context,
	c *client.Client,
) (*ExternalEventChangesResponse, error) {
	path := "/api/v2/journey/views/eventdefinitions/external/changes"

	query := url.Values{}
	var out *ExternalEventChangesResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetJourneyViewsJobsOptions struct {
	PageNumber *int
	PageSize   *int
	Interval   *string
	Statuses   *string
}

// GetJourneyViewsJobs calls the GET /api/v2/journey/views/jobs endpoint.
// Get the jobs for an organization.
func GetJourneyViewsJobs(
	ctx context.Context,
	c *client.Client,
	opts *GetJourneyViewsJobsOptions,
) (*JourneyViewJobListing, error) {
	path := "/api/v2/journey/views/jobs"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Interval != nil {
			query.Set("interval", *opts.Interval)
		}
		if opts.Statuses != nil {
			query.Set("statuses", *opts.Statuses)
		}
	}
	var out *JourneyViewJobListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyViewsJobsAllPages fetches all pages from GetJourneyViewsJobs and concatenates Entities into a single *JourneyViewJobListing.
func GetJourneyViewsJobsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetJourneyViewsJobsOptions,
) (*JourneyViewJobListing, error) {
	var reqOpts GetJourneyViewsJobsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetJourneyViewsJobs(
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

		nextPage, err := GetJourneyViewsJobs(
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

type GetJourneyViewsJobsMeOptions struct {
	PageNumber *int
	PageSize   *int
	Interval   *string
	Statuses   *string
}

// GetJourneyViewsJobsMe calls the GET /api/v2/journey/views/jobs/me endpoint.
// Get my jobs
func GetJourneyViewsJobsMe(
	ctx context.Context,
	c *client.Client,
	opts *GetJourneyViewsJobsMeOptions,
) (*JourneyViewJobListing, error) {
	path := "/api/v2/journey/views/jobs/me"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Interval != nil {
			query.Set("interval", *opts.Interval)
		}
		if opts.Statuses != nil {
			query.Set("statuses", *opts.Statuses)
		}
	}
	var out *JourneyViewJobListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyViewsJobsMeAllPages fetches all pages from GetJourneyViewsJobsMe and concatenates Entities into a single *JourneyViewJobListing.
func GetJourneyViewsJobsMeAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetJourneyViewsJobsMeOptions,
) (*JourneyViewJobListing, error) {
	var reqOpts GetJourneyViewsJobsMeOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetJourneyViewsJobsMe(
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

		nextPage, err := GetJourneyViewsJobsMe(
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

type GetJourneyViewsSchedulesOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetJourneyViewsSchedules calls the GET /api/v2/journey/views/schedules endpoint.
// Get the journey schedules for an organization.
func GetJourneyViewsSchedules(
	ctx context.Context,
	c *client.Client,
	opts *GetJourneyViewsSchedulesOptions,
) (*JourneyViewScheduleListing, error) {
	path := "/api/v2/journey/views/schedules"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *JourneyViewScheduleListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetJourneyViewsSchedulesAllPages fetches all pages from GetJourneyViewsSchedules and concatenates Entities into a single *JourneyViewScheduleListing.
func GetJourneyViewsSchedulesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetJourneyViewsSchedulesOptions,
) (*JourneyViewScheduleListing, error) {
	var reqOpts GetJourneyViewsSchedulesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetJourneyViewsSchedules(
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

		nextPage, err := GetJourneyViewsSchedules(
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

// PatchJourneyActionmap calls the PATCH /api/v2/journey/actionmaps/{actionMapId} endpoint.
// Update single action map.
func PatchJourneyActionmap(
	ctx context.Context,
	c *client.Client,
	actionMapId string,
	body *PatchActionMap,
) (*ActionMap, error) {
	path := "/api/v2/journey/actionmaps/{actionMapId}"
	path = strings.ReplaceAll(path, "{"+"actionMapId"+"}", url.PathEscape(fmt.Sprint(actionMapId)))

	query := url.Values{}
	var out *ActionMap
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchJourneyActiontemplate calls the PATCH /api/v2/journey/actiontemplates/{actionTemplateId} endpoint.
// Update a single action template.
func PatchJourneyActiontemplate(
	ctx context.Context,
	c *client.Client,
	actionTemplateId string,
	body *PatchActionTemplate,
) (*ActionTemplate, error) {
	path := "/api/v2/journey/actiontemplates/{actionTemplateId}"
	path = strings.ReplaceAll(path, "{"+"actionTemplateId"+"}", url.PathEscape(fmt.Sprint(actionTemplateId)))

	query := url.Values{}
	var out *ActionTemplate
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchJourneyExternaleventsConfiguration calls the PATCH /api/v2/journey/externalevents/configurations/{configId} endpoint.
// Update an external events configuration.
func PatchJourneyExternaleventsConfiguration(
	ctx context.Context,
	c *client.Client,
	configId string,
	body *UpdateExternalEventsConfigurationRequest,
) (*ExternalEventsConfiguration, error) {
	path := "/api/v2/journey/externalevents/configurations/{configId}"
	path = strings.ReplaceAll(path, "{"+"configId"+"}", url.PathEscape(fmt.Sprint(configId)))

	query := url.Values{}
	var out *ExternalEventsConfiguration
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchJourneySegment calls the PATCH /api/v2/journey/segments/{segmentId} endpoint.
// Update a segment.
func PatchJourneySegment(
	ctx context.Context,
	c *client.Client,
	segmentId string,
	body *PatchSegment,
) (*JourneySegment, error) {
	path := "/api/v2/journey/segments/{segmentId}"
	path = strings.ReplaceAll(path, "{"+"segmentId"+"}", url.PathEscape(fmt.Sprint(segmentId)))

	query := url.Values{}
	var out *JourneySegment
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchJourneyViewVersionJob calls the PATCH /api/v2/journey/views/{viewId}/versions/{journeyVersionId}/jobs/{jobId} endpoint.
// Update the job for a journey view version. Only the status can be changed and only to Cancelled
func PatchJourneyViewVersionJob(
	ctx context.Context,
	c *client.Client,
	viewId string,
	journeyVersionId string,
	jobId string,
	body *JourneyViewJob,
) (*JourneyViewJob, error) {
	path := "/api/v2/journey/views/{viewId}/versions/{journeyVersionId}/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"viewId"+"}", url.PathEscape(fmt.Sprint(viewId)))
	path = strings.ReplaceAll(path, "{"+"journeyVersionId"+"}", url.PathEscape(fmt.Sprint(journeyVersionId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *JourneyViewJob
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostJourneyActionmaps calls the POST /api/v2/journey/actionmaps endpoint.
// Create an action map.
func PostJourneyActionmaps(
	ctx context.Context,
	c *client.Client,
	body *ActionMap,
) (*ActionMap, error) {
	path := "/api/v2/journey/actionmaps"

	query := url.Values{}
	var out *ActionMap
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostJourneyActionmapsEstimatesJobs calls the POST /api/v2/journey/actionmaps/estimates/jobs endpoint.
// Deprecated. Query for estimates
//
// Journey Outcomes is being removed. See https://help.genesys.cloud/announcements/genesys-cloud/deprecation-journey-outcomes/
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostJourneyActionmapsEstimatesJobs(
	ctx context.Context,
	c *client.Client,
	body *ActionMapEstimateRequest,
) (*EstimateJobAsyncResponse, error) {
	path := "/api/v2/journey/actionmaps/estimates/jobs"

	query := url.Values{}
	var out *EstimateJobAsyncResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostJourneyActiontemplates calls the POST /api/v2/journey/actiontemplates endpoint.
// Create a single action template.
func PostJourneyActiontemplates(
	ctx context.Context,
	c *client.Client,
	body *ActionTemplate,
) (*ActionTemplate, error) {
	path := "/api/v2/journey/actiontemplates"

	query := url.Values{}
	var out *ActionTemplate
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostJourneyDeploymentActionevent calls the POST /api/v2/journey/deployments/{deploymentId}/actionevent endpoint.
// Sends an action event, which is used for changing the state of actions that have been offered to the user.
func PostJourneyDeploymentActionevent(
	ctx context.Context,
	c *client.Client,
	deploymentId string,
	body *ActionEventRequest,
) error {
	path := "/api/v2/journey/deployments/{deploymentId}/actionevent"
	path = strings.ReplaceAll(path, "{"+"deploymentId"+"}", url.PathEscape(fmt.Sprint(deploymentId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostJourneyDeploymentAppevents calls the POST /api/v2/journey/deployments/{deploymentId}/appevents endpoint.
// Send a journey app event, used for tracking customer activity on an application.
func PostJourneyDeploymentAppevents(
	ctx context.Context,
	c *client.Client,
	deploymentId string,
	body *AppEventRequest,
) (*AppEventResponse, error) {
	path := "/api/v2/journey/deployments/{deploymentId}/appevents"
	path = strings.ReplaceAll(path, "{"+"deploymentId"+"}", url.PathEscape(fmt.Sprint(deploymentId)))

	query := url.Values{}
	var out *AppEventResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostJourneyDeploymentWebevents calls the POST /api/v2/journey/deployments/{deploymentId}/webevents endpoint.
// Send a journey web event, used for tracking customer activity on a website.
func PostJourneyDeploymentWebevents(
	ctx context.Context,
	c *client.Client,
	deploymentId string,
	body *WebEventRequest,
) (*WebEventResponse, error) {
	path := "/api/v2/journey/deployments/{deploymentId}/webevents"
	path = strings.ReplaceAll(path, "{"+"deploymentId"+"}", url.PathEscape(fmt.Sprint(deploymentId)))

	query := url.Values{}
	var out *WebEventResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostJourneyExternaleventsConfigurationEvents calls the POST /api/v2/journey/externalevents/configurations/{configurationId}/events endpoint.
// Create external events
func PostJourneyExternaleventsConfigurationEvents(
	ctx context.Context,
	c *client.Client,
	configurationId string,
	body *ExternalEventsRequest,
) (*ExternalEventsResponse, error) {
	path := "/api/v2/journey/externalevents/configurations/{configurationId}/events"
	path = strings.ReplaceAll(path, "{"+"configurationId"+"}", url.PathEscape(fmt.Sprint(configurationId)))

	query := url.Values{}
	var out *ExternalEventsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostJourneyExternaleventsConfigurations calls the POST /api/v2/journey/externalevents/configurations endpoint.
// Create an external events configuration.
func PostJourneyExternaleventsConfigurations(
	ctx context.Context,
	c *client.Client,
	body *CreateExternalEventsConfigurationRequest,
) (*ExternalEventsConfiguration, error) {
	path := "/api/v2/journey/externalevents/configurations"

	query := url.Values{}
	var out *ExternalEventsConfiguration
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostJourneyExternaleventsSchemas calls the POST /api/v2/journey/externalevents/schemas endpoint.
// Create a schema
func PostJourneyExternaleventsSchemas(
	ctx context.Context,
	c *client.Client,
	body *JourneyJsonSchemaRequest,
) (*JourneyExternalEventsSchema, error) {
	path := "/api/v2/journey/externalevents/schemas"

	query := url.Values{}
	var out *JourneyExternalEventsSchema
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostJourneyFlowsPathsQuery calls the POST /api/v2/journey/flows/paths/query endpoint.
// Query for flow paths.
func PostJourneyFlowsPathsQuery(
	ctx context.Context,
	c *client.Client,
	body *FlowPathsQuery,
) (*FlowPaths, error) {
	path := "/api/v2/journey/flows/paths/query"

	query := url.Values{}
	var out *FlowPaths
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostJourneyOutcomesPredictors calls the POST /api/v2/journey/outcomes/predictors endpoint.
// Deprecated. Create an outcome predictor.
//
// Journey Outcomes is being removed. See https://help.genesys.cloud/announcements/genesys-cloud/deprecation-journey-outcomes/
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostJourneyOutcomesPredictors(
	ctx context.Context,
	c *client.Client,
	body *OutcomePredictorRequest,
) (*OutcomePredictor, error) {
	path := "/api/v2/journey/outcomes/predictors"

	query := url.Values{}
	var out *OutcomePredictor
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostJourneySegments calls the POST /api/v2/journey/segments endpoint.
// Create a segment.
func PostJourneySegments(
	ctx context.Context,
	c *client.Client,
	body *JourneySegmentRequest,
) (*JourneySegment, error) {
	path := "/api/v2/journey/segments"

	query := url.Values{}
	var out *JourneySegment
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostJourneyViewSchedules calls the POST /api/v2/journey/views/{viewId}/schedules endpoint.
// Add a new Schedule to a JourneyView
func PostJourneyViewSchedules(
	ctx context.Context,
	c *client.Client,
	viewId string,
	body *JourneyViewSchedule,
) (*JourneyViewSchedule, error) {
	path := "/api/v2/journey/views/{viewId}/schedules"
	path = strings.ReplaceAll(path, "{"+"viewId"+"}", url.PathEscape(fmt.Sprint(viewId)))

	query := url.Values{}
	var out *JourneyViewSchedule
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostJourneyViewVersionJobs calls the POST /api/v2/journey/views/{viewId}/versions/{journeyVersionId}/jobs endpoint.
// Submit a job request for a journey view version.
func PostJourneyViewVersionJobs(
	ctx context.Context,
	c *client.Client,
	viewId string,
	journeyVersionId string,
) (*JourneyViewJob, error) {
	path := "/api/v2/journey/views/{viewId}/versions/{journeyVersionId}/jobs"
	path = strings.ReplaceAll(path, "{"+"viewId"+"}", url.PathEscape(fmt.Sprint(viewId)))
	path = strings.ReplaceAll(path, "{"+"journeyVersionId"+"}", url.PathEscape(fmt.Sprint(journeyVersionId)))

	query := url.Values{}
	var out *JourneyViewJob
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostJourneyViewVersions calls the POST /api/v2/journey/views/{viewId}/versions endpoint.
// Update a Journey View by ID
//
// creates a new version
func PostJourneyViewVersions(
	ctx context.Context,
	c *client.Client,
	viewId string,
	body *JourneyView,
) (*JourneyView, error) {
	path := "/api/v2/journey/views/{viewId}/versions"
	path = strings.ReplaceAll(path, "{"+"viewId"+"}", url.PathEscape(fmt.Sprint(viewId)))

	query := url.Values{}
	var out *JourneyView
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostJourneyViews calls the POST /api/v2/journey/views endpoint.
// Create a new Journey View
func PostJourneyViews(
	ctx context.Context,
	c *client.Client,
	body *JourneyView,
) (*JourneyView, error) {
	path := "/api/v2/journey/views"

	query := url.Values{}
	var out *JourneyView
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostJourneyViewsEncodingsValidate calls the POST /api/v2/journey/views/encodings/validate endpoint.
// Validate whether an encoding exist for a label/value combination.
//
// True indicates a valid encoding
func PostJourneyViewsEncodingsValidate(
	ctx context.Context,
	c *client.Client,
	body []*Label,
) (*EntityListing, error) {
	path := "/api/v2/journey/views/encodings/validate"

	query := url.Values{}
	var out *EntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutJourneyExternaleventsSchema calls the PUT /api/v2/journey/externalevents/schemas/{schemaId} endpoint.
// Update a schema
func PutJourneyExternaleventsSchema(
	ctx context.Context,
	c *client.Client,
	schemaId string,
	body *JourneySchemaUpdateRequest,
) (*JourneyExternalEventsSchema, error) {
	path := "/api/v2/journey/externalevents/schemas/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *JourneyExternalEventsSchema
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutJourneyViewSchedules calls the PUT /api/v2/journey/views/{viewId}/schedules endpoint.
// Update the Schedule for a JourneyView
func PutJourneyViewSchedules(
	ctx context.Context,
	c *client.Client,
	viewId string,
	body *JourneyViewSchedule,
) (*JourneyViewSchedule, error) {
	path := "/api/v2/journey/views/{viewId}/schedules"
	path = strings.ReplaceAll(path, "{"+"viewId"+"}", url.PathEscape(fmt.Sprint(viewId)))

	query := url.Values{}
	var out *JourneyViewSchedule
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutJourneyViewVersion calls the PUT /api/v2/journey/views/{viewId}/versions/{versionId} endpoint.
// Update a Journey View by ID and version
//
// does not create a new version
func PutJourneyViewVersion(
	ctx context.Context,
	c *client.Client,
	viewId string,
	versionId string,
	body *JourneyView,
) (*JourneyView, error) {
	path := "/api/v2/journey/views/{viewId}/versions/{versionId}"
	path = strings.ReplaceAll(path, "{"+"viewId"+"}", url.PathEscape(fmt.Sprint(viewId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	var out *JourneyView
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutJourneyViewsEventdefinition calls the PUT /api/v2/journey/views/eventdefinitions/{eventDefinitionId} endpoint.
// Update external event for journey views
func PutJourneyViewsEventdefinition(
	ctx context.Context,
	c *client.Client,
	eventDefinitionId string,
	body *UpdateExternalEventRequest,
) (*UpdateExternalEventResponse, error) {
	path := "/api/v2/journey/views/eventdefinitions/{eventDefinitionId}"
	path = strings.ReplaceAll(path, "{"+"eventDefinitionId"+"}", url.PathEscape(fmt.Sprint(eventDefinitionId)))

	query := url.Values{}
	var out *UpdateExternalEventResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutJourneyViewsEventdefinitionActivate calls the PUT /api/v2/journey/views/eventdefinitions/{eventDefinitionId}/activate endpoint.
// Activate external event for journey views
func PutJourneyViewsEventdefinitionActivate(
	ctx context.Context,
	c *client.Client,
	eventDefinitionId string,
	body *ActivateExternalEventRequest,
) (*ActivateExternalEventResponse, error) {
	path := "/api/v2/journey/views/eventdefinitions/{eventDefinitionId}/activate"
	path = strings.ReplaceAll(path, "{"+"eventDefinitionId"+"}", url.PathEscape(fmt.Sprint(eventDefinitionId)))

	query := url.Values{}
	var out *ActivateExternalEventResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
