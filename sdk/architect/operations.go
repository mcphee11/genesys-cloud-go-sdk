package architect

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteArchitectEmergencygroup calls the DELETE /api/v2/architect/emergencygroups/{emergencyGroupId} endpoint.
// Deletes a emergency group by ID
func DeleteArchitectEmergencygroup(
	ctx context.Context,
	c *client.Client,
	emergencyGroupId string,
) error {
	path := "/api/v2/architect/emergencygroups/{emergencyGroupId}"
	path = strings.ReplaceAll(path, "{"+"emergencyGroupId"+"}", url.PathEscape(fmt.Sprint(emergencyGroupId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteArchitectGrammar calls the DELETE /api/v2/architect/grammars/{grammarId} endpoint.
// Delete a grammar.
func DeleteArchitectGrammar(
	ctx context.Context,
	c *client.Client,
	grammarId string,
) (*Empty, error) {
	path := "/api/v2/architect/grammars/{grammarId}"
	path = strings.ReplaceAll(path, "{"+"grammarId"+"}", url.PathEscape(fmt.Sprint(grammarId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteArchitectGrammarLanguage calls the DELETE /api/v2/architect/grammars/{grammarId}/languages/{languageCode} endpoint.
// Delete specified grammar language
func DeleteArchitectGrammarLanguage(
	ctx context.Context,
	c *client.Client,
	grammarId string,
	languageCode string,
) error {
	path := "/api/v2/architect/grammars/{grammarId}/languages/{languageCode}"
	path = strings.ReplaceAll(path, "{"+"grammarId"+"}", url.PathEscape(fmt.Sprint(grammarId)))
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteArchitectGrammarLanguageFilesDtmf calls the DELETE /api/v2/architect/grammars/{grammarId}/languages/{languageCode}/files/dtmf endpoint.
// Clear the DTMF mode file for the grammar language if there is one
func DeleteArchitectGrammarLanguageFilesDtmf(
	ctx context.Context,
	c *client.Client,
	grammarId string,
	languageCode string,
) error {
	path := "/api/v2/architect/grammars/{grammarId}/languages/{languageCode}/files/dtmf"
	path = strings.ReplaceAll(path, "{"+"grammarId"+"}", url.PathEscape(fmt.Sprint(grammarId)))
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteArchitectGrammarLanguageFilesVoice calls the DELETE /api/v2/architect/grammars/{grammarId}/languages/{languageCode}/files/voice endpoint.
// Clear the voice mode file for the grammar language if there is one
func DeleteArchitectGrammarLanguageFilesVoice(
	ctx context.Context,
	c *client.Client,
	grammarId string,
	languageCode string,
) error {
	path := "/api/v2/architect/grammars/{grammarId}/languages/{languageCode}/files/voice"
	path = strings.ReplaceAll(path, "{"+"grammarId"+"}", url.PathEscape(fmt.Sprint(grammarId)))
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteArchitectIvr calls the DELETE /api/v2/architect/ivrs/{ivrId} endpoint.
// Delete an IVR Config.
func DeleteArchitectIvr(
	ctx context.Context,
	c *client.Client,
	ivrId string,
) error {
	path := "/api/v2/architect/ivrs/{ivrId}"
	path = strings.ReplaceAll(path, "{"+"ivrId"+"}", url.PathEscape(fmt.Sprint(ivrId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type DeleteArchitectPromptOptions struct {
	AllResources *bool
}

// DeleteArchitectPrompt calls the DELETE /api/v2/architect/prompts/{promptId} endpoint.
// Delete specified user prompt
func DeleteArchitectPrompt(
	ctx context.Context,
	c *client.Client,
	promptId string,
	opts *DeleteArchitectPromptOptions,
) error {
	path := "/api/v2/architect/prompts/{promptId}"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))

	query := url.Values{}
	if opts != nil {
		if opts.AllResources != nil {
			query.Set("allResources", fmt.Sprint(*opts.AllResources))
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteArchitectPromptResource calls the DELETE /api/v2/architect/prompts/{promptId}/resources/{languageCode} endpoint.
// Delete specified user prompt resource
func DeleteArchitectPromptResource(
	ctx context.Context,
	c *client.Client,
	promptId string,
	languageCode string,
) error {
	path := "/api/v2/architect/prompts/{promptId}/resources/{languageCode}"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteArchitectPromptResourceAudio calls the DELETE /api/v2/architect/prompts/{promptId}/resources/{languageCode}/audio endpoint.
// Delete specified user prompt resource audio
func DeleteArchitectPromptResourceAudio(
	ctx context.Context,
	c *client.Client,
	promptId string,
	languageCode string,
) error {
	path := "/api/v2/architect/prompts/{promptId}/resources/{languageCode}/audio"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteArchitectPrompts calls the DELETE /api/v2/architect/prompts endpoint.
// Batch-delete a list of prompts
//
// Multiple IDs can be specified, in which case all specified prompts will be deleted.  Asynchronous.  Notification topic: v2.architect.prompts.{promptId}
func DeleteArchitectPrompts(
	ctx context.Context,
	c *client.Client,
	id []string,
) (*Operation, error) {
	path := "/api/v2/architect/prompts"

	query := url.Values{}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	var out *Operation
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteArchitectSchedule calls the DELETE /api/v2/architect/schedules/{scheduleId} endpoint.
// Delete a schedule by id
func DeleteArchitectSchedule(
	ctx context.Context,
	c *client.Client,
	scheduleId string,
) error {
	path := "/api/v2/architect/schedules/{scheduleId}"
	path = strings.ReplaceAll(path, "{"+"scheduleId"+"}", url.PathEscape(fmt.Sprint(scheduleId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteArchitectSchedulegroup calls the DELETE /api/v2/architect/schedulegroups/{scheduleGroupId} endpoint.
// Deletes a schedule group by ID
func DeleteArchitectSchedulegroup(
	ctx context.Context,
	c *client.Client,
	scheduleGroupId string,
) error {
	path := "/api/v2/architect/schedulegroups/{scheduleGroupId}"
	path = strings.ReplaceAll(path, "{"+"scheduleGroupId"+"}", url.PathEscape(fmt.Sprint(scheduleGroupId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteArchitectSystempromptResource calls the DELETE /api/v2/architect/systemprompts/{promptId}/resources/{languageCode} endpoint.
// Delete a system prompt resource override.
func DeleteArchitectSystempromptResource(
	ctx context.Context,
	c *client.Client,
	promptId string,
	languageCode string,
) error {
	path := "/api/v2/architect/systemprompts/{promptId}/resources/{languageCode}"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteFlow calls the DELETE /api/v2/flows/{flowId} endpoint.
// Delete flow
func DeleteFlow(
	ctx context.Context,
	c *client.Client,
	flowId string,
) error {
	path := "/api/v2/flows/{flowId}"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteFlowInstancesSettingsLoglevels calls the DELETE /api/v2/flows/{flowId}/instances/settings/loglevels endpoint.
// Deletes a log level for a flow by flow id.
//
// Deletes the associated log level for a flow by flow id
func DeleteFlowInstancesSettingsLoglevels(
	ctx context.Context,
	c *client.Client,
	flowId string,
) error {
	path := "/api/v2/flows/{flowId}/instances/settings/loglevels"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteFlows calls the DELETE /api/v2/flows endpoint.
// Batch-delete a list of flows
//
// Multiple IDs can be specified, in which case all specified flows will be deleted.  Asynchronous.  Notification topic: v2.flows.{flowId}
func DeleteFlows(
	ctx context.Context,
	c *client.Client,
	id []string,
) (*Operation, error) {
	path := "/api/v2/flows"

	query := url.Values{}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	var out *Operation
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type DeleteFlowsDatatableOptions struct {
	Force *bool
}

// DeleteFlowsDatatable calls the DELETE /api/v2/flows/datatables/{datatableId} endpoint.
// deletes a specific datatable by id
//
// Deletes an entire datatable (including the schema and data) with a given datatableId
func DeleteFlowsDatatable(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	opts *DeleteFlowsDatatableOptions,
) error {
	path := "/api/v2/flows/datatables/{datatableId}"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))

	query := url.Values{}
	if opts != nil {
		if opts.Force != nil {
			query.Set("force", fmt.Sprint(*opts.Force))
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteFlowsDatatableRow calls the DELETE /api/v2/flows/datatables/{datatableId}/rows/{rowId} endpoint.
// Delete a row entry
//
// Deletes a row with a given rowId (the value of the key field).
func DeleteFlowsDatatableRow(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	rowId string,
) error {
	path := "/api/v2/flows/datatables/{datatableId}/rows/{rowId}"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))
	path = strings.ReplaceAll(path, "{"+"rowId"+"}", url.PathEscape(fmt.Sprint(rowId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteFlowsInstancesSettingsLoglevelsDefault calls the DELETE /api/v2/flows/instances/settings/loglevels/default endpoint.
// Resets the org log level to default, base
func DeleteFlowsInstancesSettingsLoglevelsDefault(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/flows/instances/settings/loglevels/default"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteFlowsMilestone calls the DELETE /api/v2/flows/milestones/{milestoneId} endpoint.
// Delete a flow milestone.
func DeleteFlowsMilestone(
	ctx context.Context,
	c *client.Client,
	milestoneId string,
) (*Empty, error) {
	path := "/api/v2/flows/milestones/{milestoneId}"
	path = strings.ReplaceAll(path, "{"+"milestoneId"+"}", url.PathEscape(fmt.Sprint(milestoneId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetArchitectCapabilitiesOptions struct {
	Expand   []string
	Language []string
}

// GetArchitectCapabilities calls the GET /api/v2/architect/capabilities endpoint.
// Get Architect capabilities such as actions, data types, flow types, functions, and languages
func GetArchitectCapabilities(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectCapabilitiesOptions,
) (*Capabilities, error) {
	path := "/api/v2/architect/capabilities"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		for _, v := range opts.Language {
			if v != "" {
				query.Add("language", v)
			}
		}
	}
	var out *Capabilities
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetArchitectDependencytrackingOptions struct {
	PageNumber            *int
	PageSize              *int
	ObjectType            []string
	ConsumedResources     *bool
	ConsumingResources    *bool
	ConsumedResourceType  []string
	ConsumingResourceType []string
}

// GetArchitectDependencytracking calls the GET /api/v2/architect/dependencytracking endpoint.
// Get Dependency Tracking objects that have a given display name
func GetArchitectDependencytracking(
	ctx context.Context,
	c *client.Client,
	name string,
	opts *GetArchitectDependencytrackingOptions,
) (*DependencyObjectEntityListing, error) {
	path := "/api/v2/architect/dependencytracking"

	query := url.Values{}
	if name != "" {
		query.Set("name", name)
	}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		for _, v := range opts.ObjectType {
			if v != "" {
				query.Add("objectType", v)
			}
		}
		if opts.ConsumedResources != nil {
			query.Set("consumedResources", fmt.Sprint(*opts.ConsumedResources))
		}
		if opts.ConsumingResources != nil {
			query.Set("consumingResources", fmt.Sprint(*opts.ConsumingResources))
		}
		for _, v := range opts.ConsumedResourceType {
			if v != "" {
				query.Add("consumedResourceType", v)
			}
		}
		for _, v := range opts.ConsumingResourceType {
			if v != "" {
				query.Add("consumingResourceType", v)
			}
		}
	}
	var out *DependencyObjectEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectDependencytrackingAllPages fetches all pages from GetArchitectDependencytracking and concatenates Entities into a single *DependencyObjectEntityListing.
func GetArchitectDependencytrackingAllPages(
	ctx context.Context,
	c *client.Client,
	name string,
	opts *GetArchitectDependencytrackingOptions,
) (*DependencyObjectEntityListing, error) {
	var reqOpts GetArchitectDependencytrackingOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetArchitectDependencytracking(
		ctx,
		c,
		name,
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

		nextPage, err := GetArchitectDependencytracking(
			ctx,
			c,
			name,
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

// GetArchitectDependencytrackingBuild calls the GET /api/v2/architect/dependencytracking/build endpoint.
// Get Dependency Tracking build status for an organization
func GetArchitectDependencytrackingBuild(
	ctx context.Context,
	c *client.Client,
) (*DependencyStatus, error) {
	path := "/api/v2/architect/dependencytracking/build"

	query := url.Values{}
	var out *DependencyStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetArchitectDependencytrackingConsumedresourcesOptions struct {
	ResourceType []string
	PageNumber   *int
	PageSize     *int
}

// GetArchitectDependencytrackingConsumedresources calls the GET /api/v2/architect/dependencytracking/consumedresources endpoint.
// Get resources that are consumed by a given Dependency Tracking object
func GetArchitectDependencytrackingConsumedresources(
	ctx context.Context,
	c *client.Client,
	id string,
	version string,
	objectType string,
	opts *GetArchitectDependencytrackingConsumedresourcesOptions,
) (*ConsumedResourcesEntityListing, error) {
	path := "/api/v2/architect/dependencytracking/consumedresources"

	query := url.Values{}
	if id != "" {
		query.Set("id", id)
	}
	if version != "" {
		query.Set("version", version)
	}
	if objectType != "" {
		query.Set("objectType", objectType)
	}
	if opts != nil {
		for _, v := range opts.ResourceType {
			if v != "" {
				query.Add("resourceType", v)
			}
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *ConsumedResourcesEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectDependencytrackingConsumedresourcesAllPages fetches all pages from GetArchitectDependencytrackingConsumedresources and concatenates Entities into a single *ConsumedResourcesEntityListing.
func GetArchitectDependencytrackingConsumedresourcesAllPages(
	ctx context.Context,
	c *client.Client,
	id string,
	version string,
	objectType string,
	opts *GetArchitectDependencytrackingConsumedresourcesOptions,
) (*ConsumedResourcesEntityListing, error) {
	var reqOpts GetArchitectDependencytrackingConsumedresourcesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetArchitectDependencytrackingConsumedresources(
		ctx,
		c,
		id,
		version,
		objectType,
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

		nextPage, err := GetArchitectDependencytrackingConsumedresources(
			ctx,
			c,
			id,
			version,
			objectType,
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

type GetArchitectDependencytrackingConsumingresourcesOptions struct {
	ResourceType []string
	Version      *string
	PageNumber   *int
	PageSize     *int
	FlowFilter   *string
}

// GetArchitectDependencytrackingConsumingresources calls the GET /api/v2/architect/dependencytracking/consumingresources endpoint.
// Get resources that consume a given Dependency Tracking object
func GetArchitectDependencytrackingConsumingresources(
	ctx context.Context,
	c *client.Client,
	id string,
	objectType string,
	opts *GetArchitectDependencytrackingConsumingresourcesOptions,
) (*ConsumingResourcesEntityListing, error) {
	path := "/api/v2/architect/dependencytracking/consumingresources"

	query := url.Values{}
	if id != "" {
		query.Set("id", id)
	}
	if objectType != "" {
		query.Set("objectType", objectType)
	}
	if opts != nil {
		for _, v := range opts.ResourceType {
			if v != "" {
				query.Add("resourceType", v)
			}
		}
		if opts.Version != nil {
			query.Set("version", *opts.Version)
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.FlowFilter != nil {
			query.Set("flowFilter", *opts.FlowFilter)
		}
	}
	var out *ConsumingResourcesEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectDependencytrackingConsumingresourcesAllPages fetches all pages from GetArchitectDependencytrackingConsumingresources and concatenates Entities into a single *ConsumingResourcesEntityListing.
func GetArchitectDependencytrackingConsumingresourcesAllPages(
	ctx context.Context,
	c *client.Client,
	id string,
	objectType string,
	opts *GetArchitectDependencytrackingConsumingresourcesOptions,
) (*ConsumingResourcesEntityListing, error) {
	var reqOpts GetArchitectDependencytrackingConsumingresourcesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetArchitectDependencytrackingConsumingresources(
		ctx,
		c,
		id,
		objectType,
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

		nextPage, err := GetArchitectDependencytrackingConsumingresources(
			ctx,
			c,
			id,
			objectType,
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

type GetArchitectDependencytrackingDeletedresourceconsumersOptions struct {
	Name                 *string
	ObjectType           []string
	FlowFilter           *string
	ConsumedResources    *bool
	ConsumedResourceType []string
	PageNumber           *int
	PageSize             *int
}

// GetArchitectDependencytrackingDeletedresourceconsumers calls the GET /api/v2/architect/dependencytracking/deletedresourceconsumers endpoint.
// Get Dependency Tracking objects that consume deleted resources
func GetArchitectDependencytrackingDeletedresourceconsumers(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectDependencytrackingDeletedresourceconsumersOptions,
) (*DependencyObjectEntityListing, error) {
	path := "/api/v2/architect/dependencytracking/deletedresourceconsumers"

	query := url.Values{}
	if opts != nil {
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.ObjectType {
			if v != "" {
				query.Add("objectType", v)
			}
		}
		if opts.FlowFilter != nil {
			query.Set("flowFilter", *opts.FlowFilter)
		}
		if opts.ConsumedResources != nil {
			query.Set("consumedResources", fmt.Sprint(*opts.ConsumedResources))
		}
		for _, v := range opts.ConsumedResourceType {
			if v != "" {
				query.Add("consumedResourceType", v)
			}
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *DependencyObjectEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectDependencytrackingDeletedresourceconsumersAllPages fetches all pages from GetArchitectDependencytrackingDeletedresourceconsumers and concatenates Entities into a single *DependencyObjectEntityListing.
func GetArchitectDependencytrackingDeletedresourceconsumersAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectDependencytrackingDeletedresourceconsumersOptions,
) (*DependencyObjectEntityListing, error) {
	var reqOpts GetArchitectDependencytrackingDeletedresourceconsumersOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetArchitectDependencytrackingDeletedresourceconsumers(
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

		nextPage, err := GetArchitectDependencytrackingDeletedresourceconsumers(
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

type GetArchitectDependencytrackingObjectOptions struct {
	Version                 *string
	ObjectType              *string
	ConsumedResources       *bool
	ConsumingResources      *bool
	ConsumedResourceType    []string
	ConsumingResourceType   []string
	ConsumedResourceRequest *bool
}

// GetArchitectDependencytrackingObject calls the GET /api/v2/architect/dependencytracking/object endpoint.
// Get a Dependency Tracking object
func GetArchitectDependencytrackingObject(
	ctx context.Context,
	c *client.Client,
	id string,
	opts *GetArchitectDependencytrackingObjectOptions,
) (*DependencyObject, error) {
	path := "/api/v2/architect/dependencytracking/object"

	query := url.Values{}
	if id != "" {
		query.Set("id", id)
	}
	if opts != nil {
		if opts.Version != nil {
			query.Set("version", *opts.Version)
		}
		if opts.ObjectType != nil {
			query.Set("objectType", *opts.ObjectType)
		}
		if opts.ConsumedResources != nil {
			query.Set("consumedResources", fmt.Sprint(*opts.ConsumedResources))
		}
		if opts.ConsumingResources != nil {
			query.Set("consumingResources", fmt.Sprint(*opts.ConsumingResources))
		}
		for _, v := range opts.ConsumedResourceType {
			if v != "" {
				query.Add("consumedResourceType", v)
			}
		}
		for _, v := range opts.ConsumingResourceType {
			if v != "" {
				query.Add("consumingResourceType", v)
			}
		}
		if opts.ConsumedResourceRequest != nil {
			query.Set("consumedResourceRequest", fmt.Sprint(*opts.ConsumedResourceRequest))
		}
	}
	var out *DependencyObject
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectDependencytrackingType calls the GET /api/v2/architect/dependencytracking/types/{typeId} endpoint.
// Get a Dependency Tracking type.
func GetArchitectDependencytrackingType(
	ctx context.Context,
	c *client.Client,
	typeId string,
) (*DependencyType, error) {
	path := "/api/v2/architect/dependencytracking/types/{typeId}"
	path = strings.ReplaceAll(path, "{"+"typeId"+"}", url.PathEscape(fmt.Sprint(typeId)))

	query := url.Values{}
	var out *DependencyType
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetArchitectDependencytrackingTypesOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetArchitectDependencytrackingTypes calls the GET /api/v2/architect/dependencytracking/types endpoint.
// Get Dependency Tracking types.
func GetArchitectDependencytrackingTypes(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectDependencytrackingTypesOptions,
) (*DependencyTypeEntityListing, error) {
	path := "/api/v2/architect/dependencytracking/types"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *DependencyTypeEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectDependencytrackingTypesAllPages fetches all pages from GetArchitectDependencytrackingTypes and concatenates Entities into a single *DependencyTypeEntityListing.
func GetArchitectDependencytrackingTypesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectDependencytrackingTypesOptions,
) (*DependencyTypeEntityListing, error) {
	var reqOpts GetArchitectDependencytrackingTypesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetArchitectDependencytrackingTypes(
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

		nextPage, err := GetArchitectDependencytrackingTypes(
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

type GetArchitectDependencytrackingUpdatedresourceconsumersOptions struct {
	Name                 *string
	ObjectType           []string
	ConsumedResources    *bool
	ConsumedResourceType []string
	PageNumber           *int
	PageSize             *int
}

// GetArchitectDependencytrackingUpdatedresourceconsumers calls the GET /api/v2/architect/dependencytracking/updatedresourceconsumers endpoint.
// Get Dependency Tracking objects that depend on updated resources
func GetArchitectDependencytrackingUpdatedresourceconsumers(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectDependencytrackingUpdatedresourceconsumersOptions,
) (*DependencyObjectEntityListing, error) {
	path := "/api/v2/architect/dependencytracking/updatedresourceconsumers"

	query := url.Values{}
	if opts != nil {
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.ObjectType {
			if v != "" {
				query.Add("objectType", v)
			}
		}
		if opts.ConsumedResources != nil {
			query.Set("consumedResources", fmt.Sprint(*opts.ConsumedResources))
		}
		for _, v := range opts.ConsumedResourceType {
			if v != "" {
				query.Add("consumedResourceType", v)
			}
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *DependencyObjectEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectDependencytrackingUpdatedresourceconsumersAllPages fetches all pages from GetArchitectDependencytrackingUpdatedresourceconsumers and concatenates Entities into a single *DependencyObjectEntityListing.
func GetArchitectDependencytrackingUpdatedresourceconsumersAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectDependencytrackingUpdatedresourceconsumersOptions,
) (*DependencyObjectEntityListing, error) {
	var reqOpts GetArchitectDependencytrackingUpdatedresourceconsumersOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetArchitectDependencytrackingUpdatedresourceconsumers(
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

		nextPage, err := GetArchitectDependencytrackingUpdatedresourceconsumers(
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

// GetArchitectEmergencygroup calls the GET /api/v2/architect/emergencygroups/{emergencyGroupId} endpoint.
// Gets a emergency group by ID
func GetArchitectEmergencygroup(
	ctx context.Context,
	c *client.Client,
	emergencyGroupId string,
) (*EmergencyGroup, error) {
	path := "/api/v2/architect/emergencygroups/{emergencyGroupId}"
	path = strings.ReplaceAll(path, "{"+"emergencyGroupId"+"}", url.PathEscape(fmt.Sprint(emergencyGroupId)))

	query := url.Values{}
	var out *EmergencyGroup
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetArchitectEmergencygroupsOptions struct {
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
	Name       *string
}

// GetArchitectEmergencygroups calls the GET /api/v2/architect/emergencygroups endpoint.
// Get a list of emergency groups.
func GetArchitectEmergencygroups(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectEmergencygroupsOptions,
) (*EmergencyGroupListing, error) {
	path := "/api/v2/architect/emergencygroups"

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
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
	}
	var out *EmergencyGroupListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectEmergencygroupsAllPages fetches all pages from GetArchitectEmergencygroups and concatenates Entities into a single *EmergencyGroupListing.
func GetArchitectEmergencygroupsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectEmergencygroupsOptions,
) (*EmergencyGroupListing, error) {
	var reqOpts GetArchitectEmergencygroupsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetArchitectEmergencygroups(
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

		nextPage, err := GetArchitectEmergencygroups(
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

type GetArchitectEmergencygroupsDivisionviewsOptions struct {
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
	Id         []string
	Name       *string
	DivisionId []string
}

// GetArchitectEmergencygroupsDivisionviews calls the GET /api/v2/architect/emergencygroups/divisionviews endpoint.
// Get a pageable list of basic emergency group objects filterable by query parameters.
//
// This returns emergency groups consisting of name and division. If one or more IDs are specified, the search will fetch emergency groups that match the given ID(s) and not use any additional supplied query parameters in the search.
func GetArchitectEmergencygroupsDivisionviews(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectEmergencygroupsDivisionviewsOptions,
) (*EmergencyGroupDivisionViewEntityListing, error) {
	path := "/api/v2/architect/emergencygroups/divisionviews"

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
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *EmergencyGroupDivisionViewEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectEmergencygroupsDivisionviewsAllPages fetches all pages from GetArchitectEmergencygroupsDivisionviews and concatenates Entities into a single *EmergencyGroupDivisionViewEntityListing.
func GetArchitectEmergencygroupsDivisionviewsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectEmergencygroupsDivisionviewsOptions,
) (*EmergencyGroupDivisionViewEntityListing, error) {
	var reqOpts GetArchitectEmergencygroupsDivisionviewsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetArchitectEmergencygroupsDivisionviews(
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

		nextPage, err := GetArchitectEmergencygroupsDivisionviews(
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

type GetArchitectGrammarOptions struct {
	IncludeFileUrls *bool
}

// GetArchitectGrammar calls the GET /api/v2/architect/grammars/{grammarId} endpoint.
// Get a grammar
//
// Returns a specified grammar
func GetArchitectGrammar(
	ctx context.Context,
	c *client.Client,
	grammarId string,
	opts *GetArchitectGrammarOptions,
) (*Grammar, error) {
	path := "/api/v2/architect/grammars/{grammarId}"
	path = strings.ReplaceAll(path, "{"+"grammarId"+"}", url.PathEscape(fmt.Sprint(grammarId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeFileUrls != nil {
			query.Set("includeFileUrls", fmt.Sprint(*opts.IncludeFileUrls))
		}
	}
	var out *Grammar
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectGrammarLanguage calls the GET /api/v2/architect/grammars/{grammarId}/languages/{languageCode} endpoint.
// Get a grammar language.
func GetArchitectGrammarLanguage(
	ctx context.Context,
	c *client.Client,
	grammarId string,
	languageCode string,
) (*GrammarLanguage, error) {
	path := "/api/v2/architect/grammars/{grammarId}/languages/{languageCode}"
	path = strings.ReplaceAll(path, "{"+"grammarId"+"}", url.PathEscape(fmt.Sprint(grammarId)))
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	var out *GrammarLanguage
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetArchitectGrammarsOptions struct {
	PageNumber        *int
	PageSize          *int
	SortBy            *string
	SortOrder         *string
	Id                []string
	Name              *string
	Description       *string
	NameOrDescription *string
	IncludeFileUrls   *bool
}

// GetArchitectGrammars calls the GET /api/v2/architect/grammars endpoint.
// Get a pageable list of grammars, filtered by query parameters
//
// Multiple IDs can be specified, in which case all matching grammars will be returned, and no other parameters will be evaluated.
func GetArchitectGrammars(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectGrammarsOptions,
) (*GrammarListing, error) {
	path := "/api/v2/architect/grammars"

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
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.Description != nil {
			query.Set("description", *opts.Description)
		}
		if opts.NameOrDescription != nil {
			query.Set("nameOrDescription", *opts.NameOrDescription)
		}
		if opts.IncludeFileUrls != nil {
			query.Set("includeFileUrls", fmt.Sprint(*opts.IncludeFileUrls))
		}
	}
	var out *GrammarListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectGrammarsAllPages fetches all pages from GetArchitectGrammars and concatenates Entities into a single *GrammarListing.
func GetArchitectGrammarsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectGrammarsOptions,
) (*GrammarListing, error) {
	var reqOpts GetArchitectGrammarsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetArchitectGrammars(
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

		nextPage, err := GetArchitectGrammars(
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

// GetArchitectIvr calls the GET /api/v2/architect/ivrs/{ivrId} endpoint.
// Get an IVR config.
func GetArchitectIvr(
	ctx context.Context,
	c *client.Client,
	ivrId string,
) (*IVR, error) {
	path := "/api/v2/architect/ivrs/{ivrId}"
	path = strings.ReplaceAll(path, "{"+"ivrId"+"}", url.PathEscape(fmt.Sprint(ivrId)))

	query := url.Values{}
	var out *IVR
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectIvrIdentityresolution calls the GET /api/v2/architect/ivrs/{ivrId}/identityresolution endpoint.
// Get an IVR IdentityResolutionConfig.
func GetArchitectIvrIdentityresolution(
	ctx context.Context,
	c *client.Client,
	ivrId string,
) (*IVRIdentityResolutionConfig, error) {
	path := "/api/v2/architect/ivrs/{ivrId}/identityresolution"
	path = strings.ReplaceAll(path, "{"+"ivrId"+"}", url.PathEscape(fmt.Sprint(ivrId)))

	query := url.Values{}
	var out *IVRIdentityResolutionConfig
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetArchitectIvrsOptions struct {
	PageNumber    *int
	PageSize      *int
	SortBy        *string
	SortOrder     *string
	Name          *string
	Dnis          *string
	ScheduleGroup *string
	Expand        []string
}

// GetArchitectIvrs calls the GET /api/v2/architect/ivrs endpoint.
// Get IVR configs.
func GetArchitectIvrs(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectIvrsOptions,
) (*IVREntityListing, error) {
	path := "/api/v2/architect/ivrs"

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
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.Dnis != nil {
			query.Set("dnis", *opts.Dnis)
		}
		if opts.ScheduleGroup != nil {
			query.Set("scheduleGroup", *opts.ScheduleGroup)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *IVREntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectIvrsAllPages fetches all pages from GetArchitectIvrs and concatenates Entities into a single *IVREntityListing.
func GetArchitectIvrsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectIvrsOptions,
) (*IVREntityListing, error) {
	var reqOpts GetArchitectIvrsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetArchitectIvrs(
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

		nextPage, err := GetArchitectIvrs(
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

type GetArchitectIvrsDivisionviewsOptions struct {
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
	Id         []string
	Name       *string
	DivisionId []string
}

// GetArchitectIvrsDivisionviews calls the GET /api/v2/architect/ivrs/divisionviews endpoint.
// Get a pageable list of basic ivr configuration information objects filterable by query parameters.
func GetArchitectIvrsDivisionviews(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectIvrsDivisionviewsOptions,
) (*IVRDivisionViewEntityListing, error) {
	path := "/api/v2/architect/ivrs/divisionviews"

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
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *IVRDivisionViewEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectIvrsDivisionviewsAllPages fetches all pages from GetArchitectIvrsDivisionviews and concatenates Entities into a single *IVRDivisionViewEntityListing.
func GetArchitectIvrsDivisionviewsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectIvrsDivisionviewsOptions,
) (*IVRDivisionViewEntityListing, error) {
	var reqOpts GetArchitectIvrsDivisionviewsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetArchitectIvrsDivisionviews(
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

		nextPage, err := GetArchitectIvrsDivisionviews(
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

type GetArchitectPromptOptions struct {
	IncludeMediaUris *bool
	IncludeResources *bool
	Language         []string
}

// GetArchitectPrompt calls the GET /api/v2/architect/prompts/{promptId} endpoint.
// Get specified user prompt
func GetArchitectPrompt(
	ctx context.Context,
	c *client.Client,
	promptId string,
	opts *GetArchitectPromptOptions,
) (*Prompt, error) {
	path := "/api/v2/architect/prompts/{promptId}"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeMediaUris != nil {
			query.Set("includeMediaUris", fmt.Sprint(*opts.IncludeMediaUris))
		}
		if opts.IncludeResources != nil {
			query.Set("includeResources", fmt.Sprint(*opts.IncludeResources))
		}
		for _, v := range opts.Language {
			if v != "" {
				query.Add("language", v)
			}
		}
	}
	var out *Prompt
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetArchitectPromptHistoryHistoryIdOptions struct {
	PageNumber *int
	PageSize   *int
	SortOrder  *string
	SortBy     *string
	Action     []string
}

// GetArchitectPromptHistoryHistoryId calls the GET /api/v2/architect/prompts/{promptId}/history/{historyId} endpoint.
// Get generated prompt history
func GetArchitectPromptHistoryHistoryId(
	ctx context.Context,
	c *client.Client,
	promptId string,
	historyId string,
	opts *GetArchitectPromptHistoryHistoryIdOptions,
) (*HistoryListing, error) {
	path := "/api/v2/architect/prompts/{promptId}/history/{historyId}"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))
	path = strings.ReplaceAll(path, "{"+"historyId"+"}", url.PathEscape(fmt.Sprint(historyId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		for _, v := range opts.Action {
			if v != "" {
				query.Add("action", v)
			}
		}
	}
	var out *HistoryListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectPromptHistoryHistoryIdAllPages fetches all pages from GetArchitectPromptHistoryHistoryId and concatenates Entities into a single *HistoryListing.
func GetArchitectPromptHistoryHistoryIdAllPages(
	ctx context.Context,
	c *client.Client,
	promptId string,
	historyId string,
	opts *GetArchitectPromptHistoryHistoryIdOptions,
) (*HistoryListing, error) {
	var reqOpts GetArchitectPromptHistoryHistoryIdOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetArchitectPromptHistoryHistoryId(
		ctx,
		c,
		promptId,
		historyId,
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

		nextPage, err := GetArchitectPromptHistoryHistoryId(
			ctx,
			c,
			promptId,
			historyId,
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

// GetArchitectPromptResource calls the GET /api/v2/architect/prompts/{promptId}/resources/{languageCode} endpoint.
// Get specified user prompt resource
func GetArchitectPromptResource(
	ctx context.Context,
	c *client.Client,
	promptId string,
	languageCode string,
) (*PromptAsset, error) {
	path := "/api/v2/architect/prompts/{promptId}/resources/{languageCode}"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	var out *PromptAsset
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetArchitectPromptResourcesOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetArchitectPromptResources calls the GET /api/v2/architect/prompts/{promptId}/resources endpoint.
// Get a pageable list of user prompt resources
//
// The returned list is pageable, and query parameters can be used for filtering.
func GetArchitectPromptResources(
	ctx context.Context,
	c *client.Client,
	promptId string,
	opts *GetArchitectPromptResourcesOptions,
) (*PromptAssetEntityListing, error) {
	path := "/api/v2/architect/prompts/{promptId}/resources"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *PromptAssetEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectPromptResourcesAllPages fetches all pages from GetArchitectPromptResources and concatenates Entities into a single *PromptAssetEntityListing.
func GetArchitectPromptResourcesAllPages(
	ctx context.Context,
	c *client.Client,
	promptId string,
	opts *GetArchitectPromptResourcesOptions,
) (*PromptAssetEntityListing, error) {
	var reqOpts GetArchitectPromptResourcesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetArchitectPromptResources(
		ctx,
		c,
		promptId,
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

		nextPage, err := GetArchitectPromptResources(
			ctx,
			c,
			promptId,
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

type GetArchitectPromptsOptions struct {
	PageNumber        *int
	PageSize          *int
	Name              []string
	Description       *string
	NameOrDescription *string
	SortBy            *string
	SortOrder         *string
	IncludeMediaUris  *bool
	IncludeResources  *bool
	Language          []string
	DivisionId        []string
}

// GetArchitectPrompts calls the GET /api/v2/architect/prompts endpoint.
// Get a pageable list of user prompts
//
// The returned list is pageable, and query parameters can be used for filtering.  Multiple names can be specified, in which case all matching prompts will be returned, and no other filters will be evaluated.
func GetArchitectPrompts(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectPromptsOptions,
) (*PromptEntityListing, error) {
	path := "/api/v2/architect/prompts"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		for _, v := range opts.Name {
			if v != "" {
				query.Add("name", v)
			}
		}
		if opts.Description != nil {
			query.Set("description", *opts.Description)
		}
		if opts.NameOrDescription != nil {
			query.Set("nameOrDescription", *opts.NameOrDescription)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.IncludeMediaUris != nil {
			query.Set("includeMediaUris", fmt.Sprint(*opts.IncludeMediaUris))
		}
		if opts.IncludeResources != nil {
			query.Set("includeResources", fmt.Sprint(*opts.IncludeResources))
		}
		for _, v := range opts.Language {
			if v != "" {
				query.Add("language", v)
			}
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *PromptEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectPromptsAllPages fetches all pages from GetArchitectPrompts and concatenates Entities into a single *PromptEntityListing.
func GetArchitectPromptsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectPromptsOptions,
) (*PromptEntityListing, error) {
	var reqOpts GetArchitectPromptsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetArchitectPrompts(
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

		nextPage, err := GetArchitectPrompts(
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

// GetArchitectSchedule calls the GET /api/v2/architect/schedules/{scheduleId} endpoint.
// Get a schedule by ID
func GetArchitectSchedule(
	ctx context.Context,
	c *client.Client,
	scheduleId string,
) (*Schedule, error) {
	path := "/api/v2/architect/schedules/{scheduleId}"
	path = strings.ReplaceAll(path, "{"+"scheduleId"+"}", url.PathEscape(fmt.Sprint(scheduleId)))

	query := url.Values{}
	var out *Schedule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectSchedulegroup calls the GET /api/v2/architect/schedulegroups/{scheduleGroupId} endpoint.
// Gets a schedule group by ID
func GetArchitectSchedulegroup(
	ctx context.Context,
	c *client.Client,
	scheduleGroupId string,
) (*ScheduleGroup, error) {
	path := "/api/v2/architect/schedulegroups/{scheduleGroupId}"
	path = strings.ReplaceAll(path, "{"+"scheduleGroupId"+"}", url.PathEscape(fmt.Sprint(scheduleGroupId)))

	query := url.Values{}
	var out *ScheduleGroup
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetArchitectSchedulegroupsOptions struct {
	PageNumber  *int
	PageSize    *int
	SortBy      *string
	SortOrder   *string
	Name        *string
	ScheduleIds *string
	DivisionId  []string
}

// GetArchitectSchedulegroups calls the GET /api/v2/architect/schedulegroups endpoint.
// Get a list of schedule groups.
func GetArchitectSchedulegroups(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectSchedulegroupsOptions,
) (*ScheduleGroupEntityListing, error) {
	path := "/api/v2/architect/schedulegroups"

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
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.ScheduleIds != nil {
			query.Set("scheduleIds", *opts.ScheduleIds)
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *ScheduleGroupEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectSchedulegroupsAllPages fetches all pages from GetArchitectSchedulegroups and concatenates Entities into a single *ScheduleGroupEntityListing.
func GetArchitectSchedulegroupsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectSchedulegroupsOptions,
) (*ScheduleGroupEntityListing, error) {
	var reqOpts GetArchitectSchedulegroupsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetArchitectSchedulegroups(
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

		nextPage, err := GetArchitectSchedulegroups(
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

type GetArchitectSchedulegroupsDivisionviewsOptions struct {
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
	Id         []string
	Name       *string
	DivisionId []string
}

// GetArchitectSchedulegroupsDivisionviews calls the GET /api/v2/architect/schedulegroups/divisionviews endpoint.
// Get a pageable list of basic schedule group configuration information objects filterable by query parameters.
func GetArchitectSchedulegroupsDivisionviews(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectSchedulegroupsDivisionviewsOptions,
) (*ScheduleGroupDivisionViewEntityListing, error) {
	path := "/api/v2/architect/schedulegroups/divisionviews"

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
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *ScheduleGroupDivisionViewEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectSchedulegroupsDivisionviewsAllPages fetches all pages from GetArchitectSchedulegroupsDivisionviews and concatenates Entities into a single *ScheduleGroupDivisionViewEntityListing.
func GetArchitectSchedulegroupsDivisionviewsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectSchedulegroupsDivisionviewsOptions,
) (*ScheduleGroupDivisionViewEntityListing, error) {
	var reqOpts GetArchitectSchedulegroupsDivisionviewsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetArchitectSchedulegroupsDivisionviews(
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

		nextPage, err := GetArchitectSchedulegroupsDivisionviews(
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

type GetArchitectSchedulesOptions struct {
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
	Name       *string
	DivisionId []string
}

// GetArchitectSchedules calls the GET /api/v2/architect/schedules endpoint.
// Get a list of schedules.
func GetArchitectSchedules(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectSchedulesOptions,
) (*ScheduleEntityListing, error) {
	path := "/api/v2/architect/schedules"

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
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *ScheduleEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectSchedulesAllPages fetches all pages from GetArchitectSchedules and concatenates Entities into a single *ScheduleEntityListing.
func GetArchitectSchedulesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectSchedulesOptions,
) (*ScheduleEntityListing, error) {
	var reqOpts GetArchitectSchedulesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetArchitectSchedules(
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

		nextPage, err := GetArchitectSchedules(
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

type GetArchitectSchedulesDivisionviewsOptions struct {
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
	Id         []string
	Name       *string
	DivisionId []string
}

// GetArchitectSchedulesDivisionviews calls the GET /api/v2/architect/schedules/divisionviews endpoint.
// Get a pageable list of basic schedule configuration information objects filterable by query parameters.
func GetArchitectSchedulesDivisionviews(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectSchedulesDivisionviewsOptions,
) (*ScheduleDivisionViewEntityListing, error) {
	path := "/api/v2/architect/schedules/divisionviews"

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
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *ScheduleDivisionViewEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectSchedulesDivisionviewsAllPages fetches all pages from GetArchitectSchedulesDivisionviews and concatenates Entities into a single *ScheduleDivisionViewEntityListing.
func GetArchitectSchedulesDivisionviewsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectSchedulesDivisionviewsOptions,
) (*ScheduleDivisionViewEntityListing, error) {
	var reqOpts GetArchitectSchedulesDivisionviewsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetArchitectSchedulesDivisionviews(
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

		nextPage, err := GetArchitectSchedulesDivisionviews(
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

type GetArchitectSystempromptOptions struct {
	IncludeMediaUris *bool
	IncludeResources *bool
	Language         []string
}

// GetArchitectSystemprompt calls the GET /api/v2/architect/systemprompts/{promptId} endpoint.
// Get a system prompt
func GetArchitectSystemprompt(
	ctx context.Context,
	c *client.Client,
	promptId string,
	opts *GetArchitectSystempromptOptions,
) (*SystemPrompt, error) {
	path := "/api/v2/architect/systemprompts/{promptId}"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeMediaUris != nil {
			query.Set("includeMediaUris", fmt.Sprint(*opts.IncludeMediaUris))
		}
		if opts.IncludeResources != nil {
			query.Set("includeResources", fmt.Sprint(*opts.IncludeResources))
		}
		for _, v := range opts.Language {
			if v != "" {
				query.Add("language", v)
			}
		}
	}
	var out *SystemPrompt
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetArchitectSystempromptHistoryHistoryIdOptions struct {
	PageNumber *int
	PageSize   *int
	SortOrder  *string
	SortBy     *string
	Action     []string
}

// GetArchitectSystempromptHistoryHistoryId calls the GET /api/v2/architect/systemprompts/{promptId}/history/{historyId} endpoint.
// Get generated prompt history
func GetArchitectSystempromptHistoryHistoryId(
	ctx context.Context,
	c *client.Client,
	promptId string,
	historyId string,
	opts *GetArchitectSystempromptHistoryHistoryIdOptions,
) (*HistoryListing, error) {
	path := "/api/v2/architect/systemprompts/{promptId}/history/{historyId}"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))
	path = strings.ReplaceAll(path, "{"+"historyId"+"}", url.PathEscape(fmt.Sprint(historyId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		for _, v := range opts.Action {
			if v != "" {
				query.Add("action", v)
			}
		}
	}
	var out *HistoryListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectSystempromptHistoryHistoryIdAllPages fetches all pages from GetArchitectSystempromptHistoryHistoryId and concatenates Entities into a single *HistoryListing.
func GetArchitectSystempromptHistoryHistoryIdAllPages(
	ctx context.Context,
	c *client.Client,
	promptId string,
	historyId string,
	opts *GetArchitectSystempromptHistoryHistoryIdOptions,
) (*HistoryListing, error) {
	var reqOpts GetArchitectSystempromptHistoryHistoryIdOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetArchitectSystempromptHistoryHistoryId(
		ctx,
		c,
		promptId,
		historyId,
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

		nextPage, err := GetArchitectSystempromptHistoryHistoryId(
			ctx,
			c,
			promptId,
			historyId,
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

// GetArchitectSystempromptResource calls the GET /api/v2/architect/systemprompts/{promptId}/resources/{languageCode} endpoint.
// Get a system prompt resource.
func GetArchitectSystempromptResource(
	ctx context.Context,
	c *client.Client,
	promptId string,
	languageCode string,
) (*SystemPromptAsset, error) {
	path := "/api/v2/architect/systemprompts/{promptId}/resources/{languageCode}"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	var out *SystemPromptAsset
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetArchitectSystempromptResourcesOptions struct {
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
}

// GetArchitectSystempromptResources calls the GET /api/v2/architect/systemprompts/{promptId}/resources endpoint.
// Get system prompt resources.
func GetArchitectSystempromptResources(
	ctx context.Context,
	c *client.Client,
	promptId string,
	opts *GetArchitectSystempromptResourcesOptions,
) (*SystemPromptAssetEntityListing, error) {
	path := "/api/v2/architect/systemprompts/{promptId}/resources"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))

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
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *SystemPromptAssetEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectSystempromptResourcesAllPages fetches all pages from GetArchitectSystempromptResources and concatenates Entities into a single *SystemPromptAssetEntityListing.
func GetArchitectSystempromptResourcesAllPages(
	ctx context.Context,
	c *client.Client,
	promptId string,
	opts *GetArchitectSystempromptResourcesOptions,
) (*SystemPromptAssetEntityListing, error) {
	var reqOpts GetArchitectSystempromptResourcesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetArchitectSystempromptResources(
		ctx,
		c,
		promptId,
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

		nextPage, err := GetArchitectSystempromptResources(
			ctx,
			c,
			promptId,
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

type GetArchitectSystempromptsOptions struct {
	PageNumber        *int
	PageSize          *int
	SortBy            *string
	SortOrder         *string
	Name              *string
	Description       *string
	NameOrDescription *string
	IncludeMediaUris  *bool
	IncludeResources  *bool
	Language          []string
}

// GetArchitectSystemprompts calls the GET /api/v2/architect/systemprompts endpoint.
// Get System Prompts
func GetArchitectSystemprompts(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectSystempromptsOptions,
) (*SystemPromptEntityListing, error) {
	path := "/api/v2/architect/systemprompts"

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
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.Description != nil {
			query.Set("description", *opts.Description)
		}
		if opts.NameOrDescription != nil {
			query.Set("nameOrDescription", *opts.NameOrDescription)
		}
		if opts.IncludeMediaUris != nil {
			query.Set("includeMediaUris", fmt.Sprint(*opts.IncludeMediaUris))
		}
		if opts.IncludeResources != nil {
			query.Set("includeResources", fmt.Sprint(*opts.IncludeResources))
		}
		for _, v := range opts.Language {
			if v != "" {
				query.Add("language", v)
			}
		}
	}
	var out *SystemPromptEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectSystempromptsAllPages fetches all pages from GetArchitectSystemprompts and concatenates Entities into a single *SystemPromptEntityListing.
func GetArchitectSystempromptsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetArchitectSystempromptsOptions,
) (*SystemPromptEntityListing, error) {
	var reqOpts GetArchitectSystempromptsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetArchitectSystemprompts(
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

		nextPage, err := GetArchitectSystemprompts(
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

type GetFlowOptions struct {
	Deleted *bool
}

// GetFlow calls the GET /api/v2/flows/{flowId} endpoint.
// Get flow
func GetFlow(
	ctx context.Context,
	c *client.Client,
	flowId string,
	opts *GetFlowOptions,
) (*Flow, error) {
	path := "/api/v2/flows/{flowId}"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))

	query := url.Values{}
	if opts != nil {
		if opts.Deleted != nil {
			query.Set("deleted", fmt.Sprint(*opts.Deleted))
		}
	}
	var out *Flow
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetFlowHistoryHistoryIdOptions struct {
	PageNumber *int
	PageSize   *int
	SortOrder  *string
	SortBy     *string
	Action     []string
}

// GetFlowHistoryHistoryId calls the GET /api/v2/flows/{flowId}/history/{historyId} endpoint.
// Get generated flow history
func GetFlowHistoryHistoryId(
	ctx context.Context,
	c *client.Client,
	flowId string,
	historyId string,
	opts *GetFlowHistoryHistoryIdOptions,
) (*HistoryListing, error) {
	path := "/api/v2/flows/{flowId}/history/{historyId}"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))
	path = strings.ReplaceAll(path, "{"+"historyId"+"}", url.PathEscape(fmt.Sprint(historyId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		for _, v := range opts.Action {
			if v != "" {
				query.Add("action", v)
			}
		}
	}
	var out *HistoryListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowHistoryHistoryIdAllPages fetches all pages from GetFlowHistoryHistoryId and concatenates Entities into a single *HistoryListing.
func GetFlowHistoryHistoryIdAllPages(
	ctx context.Context,
	c *client.Client,
	flowId string,
	historyId string,
	opts *GetFlowHistoryHistoryIdOptions,
) (*HistoryListing, error) {
	var reqOpts GetFlowHistoryHistoryIdOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetFlowHistoryHistoryId(
		ctx,
		c,
		flowId,
		historyId,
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

		nextPage, err := GetFlowHistoryHistoryId(
			ctx,
			c,
			flowId,
			historyId,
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

type GetFlowInstancesSettingsLoglevelsOptions struct {
	Expand []string
}

// GetFlowInstancesSettingsLoglevels calls the GET /api/v2/flows/{flowId}/instances/settings/loglevels endpoint.
// Retrieves the log level for a flow by flow id.
func GetFlowInstancesSettingsLoglevels(
	ctx context.Context,
	c *client.Client,
	flowId string,
	opts *GetFlowInstancesSettingsLoglevelsOptions,
) (*FlowSettingsResponse, error) {
	path := "/api/v2/flows/{flowId}/instances/settings/loglevels"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *FlowSettingsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetFlowLatestconfigurationOptions struct {
	Deleted *bool
}

// GetFlowLatestconfiguration calls the GET /api/v2/flows/{flowId}/latestconfiguration endpoint.
// Get the latest configuration for flow
func GetFlowLatestconfiguration(
	ctx context.Context,
	c *client.Client,
	flowId string,
	opts *GetFlowLatestconfigurationOptions,
) (map[string]any, error) {
	path := "/api/v2/flows/{flowId}/latestconfiguration"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))

	query := url.Values{}
	if opts != nil {
		if opts.Deleted != nil {
			query.Set("deleted", fmt.Sprint(*opts.Deleted))
		}
	}
	var out map[string]any
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetFlowVersionOptions struct {
	Deleted *string
}

// GetFlowVersion calls the GET /api/v2/flows/{flowId}/versions/{versionId} endpoint.
// Get flow version
func GetFlowVersion(
	ctx context.Context,
	c *client.Client,
	flowId string,
	versionId string,
	opts *GetFlowVersionOptions,
) (*FlowVersion, error) {
	path := "/api/v2/flows/{flowId}/versions/{versionId}"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	if opts != nil {
		if opts.Deleted != nil {
			query.Set("deleted", *opts.Deleted)
		}
	}
	var out *FlowVersion
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetFlowVersionConfigurationOptions struct {
	Deleted *string
}

// GetFlowVersionConfiguration calls the GET /api/v2/flows/{flowId}/versions/{versionId}/configuration endpoint.
// Get flow version configuration
func GetFlowVersionConfiguration(
	ctx context.Context,
	c *client.Client,
	flowId string,
	versionId string,
	opts *GetFlowVersionConfigurationOptions,
) (map[string]any, error) {
	path := "/api/v2/flows/{flowId}/versions/{versionId}/configuration"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	if opts != nil {
		if opts.Deleted != nil {
			query.Set("deleted", *opts.Deleted)
		}
	}
	var out map[string]any
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetFlowVersionHealthOptions struct {
	Language *string
}

// GetFlowVersionHealth calls the GET /api/v2/flows/{flowId}/versions/{versionId}/health endpoint.
// Get overall health scores for all intents present in the NLU domain version associated with the bot flow version.
func GetFlowVersionHealth(
	ctx context.Context,
	c *client.Client,
	flowId string,
	versionId string,
	opts *GetFlowVersionHealthOptions,
) (*FlowHealth, error) {
	path := "/api/v2/flows/{flowId}/versions/{versionId}/health"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	if opts != nil {
		if opts.Language != nil {
			query.Set("language", *opts.Language)
		}
	}
	var out *FlowHealth
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowVersionIntentHealth calls the GET /api/v2/flows/{flowId}/versions/{versionId}/intents/{intentId}/health endpoint.
// Get health scores and other health metrics for a specific intent. This includes the health metrics for each utterance in an intent.
func GetFlowVersionIntentHealth(
	ctx context.Context,
	c *client.Client,
	flowId string,
	versionId string,
	intentId string,
	language string,
) (*FlowHealthIntent, error) {
	path := "/api/v2/flows/{flowId}/versions/{versionId}/intents/{intentId}/health"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))
	path = strings.ReplaceAll(path, "{"+"intentId"+"}", url.PathEscape(fmt.Sprint(intentId)))

	query := url.Values{}
	if language != "" {
		query.Set("language", language)
	}
	var out *FlowHealthIntent
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowVersionIntentUtteranceHealth calls the GET /api/v2/flows/{flowId}/versions/{versionId}/intents/{intentId}/utterances/{utteranceId}/health endpoint.
// Get health metrics associated with a specific utterance of an intent.
func GetFlowVersionIntentUtteranceHealth(
	ctx context.Context,
	c *client.Client,
	flowId string,
	versionId string,
	intentId string,
	utteranceId string,
	language string,
) (*FlowHealthUtterance, error) {
	path := "/api/v2/flows/{flowId}/versions/{versionId}/intents/{intentId}/utterances/{utteranceId}/health"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))
	path = strings.ReplaceAll(path, "{"+"intentId"+"}", url.PathEscape(fmt.Sprint(intentId)))
	path = strings.ReplaceAll(path, "{"+"utteranceId"+"}", url.PathEscape(fmt.Sprint(utteranceId)))

	query := url.Values{}
	if language != "" {
		query.Set("language", language)
	}
	var out *FlowHealthUtterance
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetFlowVersionsOptions struct {
	PageNumber *int
	PageSize   *int
	Deleted    *bool
}

// GetFlowVersions calls the GET /api/v2/flows/{flowId}/versions endpoint.
// Get flow version list
func GetFlowVersions(
	ctx context.Context,
	c *client.Client,
	flowId string,
	opts *GetFlowVersionsOptions,
) (*FlowVersionEntityListing, error) {
	path := "/api/v2/flows/{flowId}/versions"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Deleted != nil {
			query.Set("deleted", fmt.Sprint(*opts.Deleted))
		}
	}
	var out *FlowVersionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowVersionsAllPages fetches all pages from GetFlowVersions and concatenates Entities into a single *FlowVersionEntityListing.
func GetFlowVersionsAllPages(
	ctx context.Context,
	c *client.Client,
	flowId string,
	opts *GetFlowVersionsOptions,
) (*FlowVersionEntityListing, error) {
	var reqOpts GetFlowVersionsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetFlowVersions(
		ctx,
		c,
		flowId,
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

		nextPage, err := GetFlowVersions(
			ctx,
			c,
			flowId,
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

type GetFlowsOptions struct {
	Type                []string
	PageNumber          *int
	PageSize            *int
	SortBy              *string
	SortOrder           *string
	Id                  []string
	Name                *string
	Description         *string
	NameOrDescription   *string
	PublishVersionId    *string
	EditableBy          *string
	LockedBy            *string
	LockedByClientId    *string
	Secure              *string
	Deleted             *bool
	IncludeSchemas      *bool
	VirtualAgentEnabled *bool
	PublishedAfter      *string
	PublishedBefore     *string
	DivisionId          []string
}

// GetFlows calls the GET /api/v2/flows endpoint.
// Get a pageable list of flows, filtered by query parameters
//
// If one or more IDs are specified, the search will fetch flows that match the given ID(s) and not use any additional supplied query parameters in the search.
func GetFlows(
	ctx context.Context,
	c *client.Client,
	opts *GetFlowsOptions,
) (*FlowEntityListing, error) {
	path := "/api/v2/flows"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Type {
			if v != "" {
				query.Add("type", v)
			}
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.Description != nil {
			query.Set("description", *opts.Description)
		}
		if opts.NameOrDescription != nil {
			query.Set("nameOrDescription", *opts.NameOrDescription)
		}
		if opts.PublishVersionId != nil {
			query.Set("publishVersionId", *opts.PublishVersionId)
		}
		if opts.EditableBy != nil {
			query.Set("editableBy", *opts.EditableBy)
		}
		if opts.LockedBy != nil {
			query.Set("lockedBy", *opts.LockedBy)
		}
		if opts.LockedByClientId != nil {
			query.Set("lockedByClientId", *opts.LockedByClientId)
		}
		if opts.Secure != nil {
			query.Set("secure", *opts.Secure)
		}
		if opts.Deleted != nil {
			query.Set("deleted", fmt.Sprint(*opts.Deleted))
		}
		if opts.IncludeSchemas != nil {
			query.Set("includeSchemas", fmt.Sprint(*opts.IncludeSchemas))
		}
		if opts.VirtualAgentEnabled != nil {
			query.Set("virtualAgentEnabled", fmt.Sprint(*opts.VirtualAgentEnabled))
		}
		if opts.PublishedAfter != nil {
			query.Set("publishedAfter", *opts.PublishedAfter)
		}
		if opts.PublishedBefore != nil {
			query.Set("publishedBefore", *opts.PublishedBefore)
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *FlowEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsAllPages fetches all pages from GetFlows and concatenates Entities into a single *FlowEntityListing.
func GetFlowsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetFlowsOptions,
) (*FlowEntityListing, error) {
	var reqOpts GetFlowsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetFlows(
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

		nextPage, err := GetFlows(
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

type GetFlowsDatatableOptions struct {
	Expand *string
}

// GetFlowsDatatable calls the GET /api/v2/flows/datatables/{datatableId} endpoint.
// Returns a specific datatable by id
//
// Given a datatableId returns the datatable object and schema associated with it.
func GetFlowsDatatable(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	opts *GetFlowsDatatableOptions,
) (*DataTable, error) {
	path := "/api/v2/flows/datatables/{datatableId}"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *DataTable
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsDatatableExportJob calls the GET /api/v2/flows/datatables/{datatableId}/export/jobs/{exportJobId} endpoint.
// Returns the state information about an export job.
func GetFlowsDatatableExportJob(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	exportJobId string,
) (*DataTableExportJob, error) {
	path := "/api/v2/flows/datatables/{datatableId}/export/jobs/{exportJobId}"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))
	path = strings.ReplaceAll(path, "{"+"exportJobId"+"}", url.PathEscape(fmt.Sprint(exportJobId)))

	query := url.Values{}
	var out *DataTableExportJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsDatatableImportJob calls the GET /api/v2/flows/datatables/{datatableId}/import/jobs/{importJobId} endpoint.
// Returns the state information about an import job.
func GetFlowsDatatableImportJob(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	importJobId string,
) (*DataTableImportJob, error) {
	path := "/api/v2/flows/datatables/{datatableId}/import/jobs/{importJobId}"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))
	path = strings.ReplaceAll(path, "{"+"importJobId"+"}", url.PathEscape(fmt.Sprint(importJobId)))

	query := url.Values{}
	var out *DataTableImportJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetFlowsDatatableImportJobsOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetFlowsDatatableImportJobs calls the GET /api/v2/flows/datatables/{datatableId}/import/jobs endpoint.
// Get all recent import jobs
func GetFlowsDatatableImportJobs(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	opts *GetFlowsDatatableImportJobsOptions,
) (*DataTableImportEntityListing, error) {
	path := "/api/v2/flows/datatables/{datatableId}/import/jobs"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *DataTableImportEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsDatatableImportJobsAllPages fetches all pages from GetFlowsDatatableImportJobs and concatenates Entities into a single *DataTableImportEntityListing.
func GetFlowsDatatableImportJobsAllPages(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	opts *GetFlowsDatatableImportJobsOptions,
) (*DataTableImportEntityListing, error) {
	var reqOpts GetFlowsDatatableImportJobsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetFlowsDatatableImportJobs(
		ctx,
		c,
		datatableId,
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

		nextPage, err := GetFlowsDatatableImportJobs(
			ctx,
			c,
			datatableId,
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

type GetFlowsDatatableRowOptions struct {
	Showbrief *bool
}

// GetFlowsDatatableRow calls the GET /api/v2/flows/datatables/{datatableId}/rows/{rowId} endpoint.
// Returns a specific row for the datatable
//
// Given a datatableId and a rowId (the value of the key field) this will return the full row contents for that rowId.
func GetFlowsDatatableRow(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	rowId string,
	opts *GetFlowsDatatableRowOptions,
) (map[string]map[string]any, error) {
	path := "/api/v2/flows/datatables/{datatableId}/rows/{rowId}"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))
	path = strings.ReplaceAll(path, "{"+"rowId"+"}", url.PathEscape(fmt.Sprint(rowId)))

	query := url.Values{}
	if opts != nil {
		if opts.Showbrief != nil {
			query.Set("showbrief", fmt.Sprint(*opts.Showbrief))
		}
	}
	var out map[string]map[string]any
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetFlowsDatatableRowsOptions struct {
	PageNumber *int
	PageSize   *int
	Showbrief  *bool
	SortOrder  *string
}

// GetFlowsDatatableRows calls the GET /api/v2/flows/datatables/{datatableId}/rows endpoint.
// Returns the rows for the datatable with the given id
//
// Returns all of the rows for the datatable with the given datatableId.  By default this will just be a truncated list returning the key for each row. Set showBrief to false to return all of the row contents.
func GetFlowsDatatableRows(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	opts *GetFlowsDatatableRowsOptions,
) (*DataTableRowEntityListing, error) {
	path := "/api/v2/flows/datatables/{datatableId}/rows"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.Showbrief != nil {
			query.Set("showbrief", fmt.Sprint(*opts.Showbrief))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *DataTableRowEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsDatatableRowsAllPages fetches all pages from GetFlowsDatatableRows and concatenates Entities into a single *DataTableRowEntityListing.
func GetFlowsDatatableRowsAllPages(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	opts *GetFlowsDatatableRowsOptions,
) (*DataTableRowEntityListing, error) {
	var reqOpts GetFlowsDatatableRowsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetFlowsDatatableRows(
		ctx,
		c,
		datatableId,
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

		nextPage, err := GetFlowsDatatableRows(
			ctx,
			c,
			datatableId,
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

type GetFlowsDatatablesOptions struct {
	Expand     *string
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
	DivisionId []string
	Name       *string
}

// GetFlowsDatatables calls the GET /api/v2/flows/datatables endpoint.
// Retrieve a list of datatables for the org
//
// Returns a metadata list of the datatables associated with this org, including datatableId, name and description.
func GetFlowsDatatables(
	ctx context.Context,
	c *client.Client,
	opts *GetFlowsDatatablesOptions,
) (*DataTablesDomainEntityListing, error) {
	path := "/api/v2/flows/datatables"

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
	}
	var out *DataTablesDomainEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsDatatablesAllPages fetches all pages from GetFlowsDatatables and concatenates Entities into a single *DataTablesDomainEntityListing.
func GetFlowsDatatablesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetFlowsDatatablesOptions,
) (*DataTablesDomainEntityListing, error) {
	var reqOpts GetFlowsDatatablesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetFlowsDatatables(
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

		nextPage, err := GetFlowsDatatables(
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

type GetFlowsDatatablesDivisionviewOptions struct {
	Expand *string
}

// GetFlowsDatatablesDivisionview calls the GET /api/v2/flows/datatables/divisionviews/{datatableId} endpoint.
// Returns a specific datatable by id
//
// Given a datatableId returns the datatable object and schema associated with it.
func GetFlowsDatatablesDivisionview(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	opts *GetFlowsDatatablesDivisionviewOptions,
) (*DataTable, error) {
	path := "/api/v2/flows/datatables/divisionviews/{datatableId}"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *DataTable
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetFlowsDatatablesDivisionviewsOptions struct {
	Expand     *string
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
	DivisionId []string
	Name       *string
}

// GetFlowsDatatablesDivisionviews calls the GET /api/v2/flows/datatables/divisionviews endpoint.
// Retrieve a list of datatables for the org
//
// Returns a metadata list of the datatables associated with this org, including datatableId, name and description.
func GetFlowsDatatablesDivisionviews(
	ctx context.Context,
	c *client.Client,
	opts *GetFlowsDatatablesDivisionviewsOptions,
) (*DataTablesDomainEntityListing, error) {
	path := "/api/v2/flows/datatables/divisionviews"

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
	}
	var out *DataTablesDomainEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsDatatablesDivisionviewsAllPages fetches all pages from GetFlowsDatatablesDivisionviews and concatenates Entities into a single *DataTablesDomainEntityListing.
func GetFlowsDatatablesDivisionviewsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetFlowsDatatablesDivisionviewsOptions,
) (*DataTablesDomainEntityListing, error) {
	var reqOpts GetFlowsDatatablesDivisionviewsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetFlowsDatatablesDivisionviews(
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

		nextPage, err := GetFlowsDatatablesDivisionviews(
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

type GetFlowsDivisionviewsOptions struct {
	Type             []string
	PageNumber       *int
	PageSize         *int
	SortBy           *string
	SortOrder        *string
	Id               []string
	Name             *string
	PublishVersionId *string
	PublishedAfter   *string
	PublishedBefore  *string
	DivisionId       []string
	IncludeSchemas   *bool
}

// GetFlowsDivisionviews calls the GET /api/v2/flows/divisionviews endpoint.
// Get a pageable list of basic flow information objects filterable by query parameters.
//
// This returns a simplified version of /flow consisting of name and type. If one or more IDs are specified, the search will fetch flows that match the given ID(s) and not use any additional supplied query parameters in the search.
func GetFlowsDivisionviews(
	ctx context.Context,
	c *client.Client,
	opts *GetFlowsDivisionviewsOptions,
) (*FlowDivisionViewEntityListing, error) {
	path := "/api/v2/flows/divisionviews"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Type {
			if v != "" {
				query.Add("type", v)
			}
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.PublishVersionId != nil {
			query.Set("publishVersionId", *opts.PublishVersionId)
		}
		if opts.PublishedAfter != nil {
			query.Set("publishedAfter", *opts.PublishedAfter)
		}
		if opts.PublishedBefore != nil {
			query.Set("publishedBefore", *opts.PublishedBefore)
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
		if opts.IncludeSchemas != nil {
			query.Set("includeSchemas", fmt.Sprint(*opts.IncludeSchemas))
		}
	}
	var out *FlowDivisionViewEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsDivisionviewsAllPages fetches all pages from GetFlowsDivisionviews and concatenates Entities into a single *FlowDivisionViewEntityListing.
func GetFlowsDivisionviewsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetFlowsDivisionviewsOptions,
) (*FlowDivisionViewEntityListing, error) {
	var reqOpts GetFlowsDivisionviewsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetFlowsDivisionviews(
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

		nextPage, err := GetFlowsDivisionviews(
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

// GetFlowsExecution calls the GET /api/v2/flows/executions/{flowExecutionId} endpoint.
// Get a flow execution's details. Flow execution details are available for several days after the flow is started.
func GetFlowsExecution(
	ctx context.Context,
	c *client.Client,
	flowExecutionId string,
) (*FlowRuntimeExecution, error) {
	path := "/api/v2/flows/executions/{flowExecutionId}"
	path = strings.ReplaceAll(path, "{"+"flowExecutionId"+"}", url.PathEscape(fmt.Sprint(flowExecutionId)))

	query := url.Values{}
	var out *FlowRuntimeExecution
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetFlowsExportJobOptions struct {
	Expand []string
}

// GetFlowsExportJob calls the GET /api/v2/flows/export/jobs/{jobId} endpoint.
// Fetch Architect Export Job Status
func GetFlowsExportJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetFlowsExportJobOptions,
) (*ArchitectExportJobStateResponse, error) {
	path := "/api/v2/flows/export/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *ArchitectExportJobStateResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetFlowsInstanceOptions struct {
	Expand *string
}

// GetFlowsInstance calls the GET /api/v2/flows/instances/{instanceId} endpoint.
// Start a process (job) to prepare a download of a singular flow execution data instance by Id
//
// Returns a JobResult object that contains an ID that can be used to check status and/or download links when the process (job) is complete.
func GetFlowsInstance(
	ctx context.Context,
	c *client.Client,
	instanceId string,
	opts *GetFlowsInstanceOptions,
) (*GetFlowExecutionDataJobResult, error) {
	path := "/api/v2/flows/instances/{instanceId}"
	path = strings.ReplaceAll(path, "{"+"instanceId"+"}", url.PathEscape(fmt.Sprint(instanceId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *GetFlowExecutionDataJobResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsInstancesJob calls the GET /api/v2/flows/instances/jobs/{jobId} endpoint.
// Get the status and/or results of an asynchronous flow execution data retrieval job
func GetFlowsInstancesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*GetFlowExecutionDataJobResult, error) {
	path := "/api/v2/flows/instances/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *GetFlowExecutionDataJobResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetFlowsInstancesQuerycapabilitiesOptions struct {
	Expand *string
}

// GetFlowsInstancesQuerycapabilities calls the GET /api/v2/flows/instances/querycapabilities endpoint.
// Retrieve a list of capabilities that the org can use to query for execution data
//
// Returns the queryable parameters that can be used to build a query for execution data.
func GetFlowsInstancesQuerycapabilities(
	ctx context.Context,
	c *client.Client,
	opts *GetFlowsInstancesQuerycapabilitiesOptions,
) (*FlowsQueryCriteriaResponse, error) {
	path := "/api/v2/flows/instances/querycapabilities"

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *FlowsQueryCriteriaResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsInstancesSettingsExecutiondata calls the GET /api/v2/flows/instances/settings/executiondata endpoint.
// Get the execution history enabled setting.
func GetFlowsInstancesSettingsExecutiondata(
	ctx context.Context,
	c *client.Client,
) (*ExecutionDataFlowSettingsResponse, error) {
	path := "/api/v2/flows/instances/settings/executiondata"

	query := url.Values{}
	var out *ExecutionDataFlowSettingsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetFlowsInstancesSettingsLoglevelsOptions struct {
	Expand     []string
	PageNumber *int
	PageSize   *int
}

// GetFlowsInstancesSettingsLoglevels calls the GET /api/v2/flows/instances/settings/loglevels endpoint.
// Retrieve a list of LogLevels for the organization.
//
// Returns a paged set of LogLevels per flow id
func GetFlowsInstancesSettingsLoglevels(
	ctx context.Context,
	c *client.Client,
	opts *GetFlowsInstancesSettingsLoglevelsOptions,
) (*FlowSettingsResponseEntityListing, error) {
	path := "/api/v2/flows/instances/settings/loglevels"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *FlowSettingsResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsInstancesSettingsLoglevelsAllPages fetches all pages from GetFlowsInstancesSettingsLoglevels and concatenates Entities into a single *FlowSettingsResponseEntityListing.
func GetFlowsInstancesSettingsLoglevelsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetFlowsInstancesSettingsLoglevelsOptions,
) (*FlowSettingsResponseEntityListing, error) {
	var reqOpts GetFlowsInstancesSettingsLoglevelsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetFlowsInstancesSettingsLoglevels(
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

		nextPage, err := GetFlowsInstancesSettingsLoglevels(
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

// GetFlowsInstancesSettingsLoglevelsCharacteristics calls the GET /api/v2/flows/instances/settings/loglevels/characteristics endpoint.
// Gets the available flow log level characteristics for this organization.
//
// Log levels can be customized and this returns the set of available characteristics that can be enabled/disabled.
func GetFlowsInstancesSettingsLoglevelsCharacteristics(
	ctx context.Context,
	c *client.Client,
) (*FlowLogLevelCharacteristicsDefinitions, error) {
	path := "/api/v2/flows/instances/settings/loglevels/characteristics"

	query := url.Values{}
	var out *FlowLogLevelCharacteristicsDefinitions
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetFlowsInstancesSettingsLoglevelsDefaultOptions struct {
	Expand []string
}

// GetFlowsInstancesSettingsLoglevelsDefault calls the GET /api/v2/flows/instances/settings/loglevels/default endpoint.
// Returns the flow default log level.
//
// Returns the flow default log level which will be used if no specific flow id log level is found.
func GetFlowsInstancesSettingsLoglevelsDefault(
	ctx context.Context,
	c *client.Client,
	opts *GetFlowsInstancesSettingsLoglevelsDefaultOptions,
) (*FlowSettingsResponse, error) {
	path := "/api/v2/flows/instances/settings/loglevels/default"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *FlowSettingsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetFlowsJobOptions struct {
	Expand []string
}

// GetFlowsJob calls the GET /api/v2/flows/jobs/{jobId} endpoint.
// Fetch Architect Job Status
func GetFlowsJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetFlowsJobOptions,
) (*ArchitectJobStateResponse, error) {
	path := "/api/v2/flows/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *ArchitectJobStateResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetFlowsLookupOptions struct {
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
}

// GetFlowsLookup calls the GET /api/v2/flows/lookup endpoint.
// Look up flows by ID
//
// Returns only flows matching the specified ID(s). Returns an empty listing if no flows match the given IDs.
func GetFlowsLookup(
	ctx context.Context,
	c *client.Client,
	id []string,
	opts *GetFlowsLookupOptions,
) (*FlowEntityListing, error) {
	path := "/api/v2/flows/lookup"

	query := url.Values{}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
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
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *FlowEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsLookupAllPages fetches all pages from GetFlowsLookup and concatenates Entities into a single *FlowEntityListing.
func GetFlowsLookupAllPages(
	ctx context.Context,
	c *client.Client,
	id []string,
	opts *GetFlowsLookupOptions,
) (*FlowEntityListing, error) {
	var reqOpts GetFlowsLookupOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetFlowsLookup(
		ctx,
		c,
		id,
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

		nextPage, err := GetFlowsLookup(
			ctx,
			c,
			id,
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

// GetFlowsMilestone calls the GET /api/v2/flows/milestones/{milestoneId} endpoint.
// Get a flow milestone
//
// Returns a specified flow milestone
func GetFlowsMilestone(
	ctx context.Context,
	c *client.Client,
	milestoneId string,
) (*FlowMilestone, error) {
	path := "/api/v2/flows/milestones/{milestoneId}"
	path = strings.ReplaceAll(path, "{"+"milestoneId"+"}", url.PathEscape(fmt.Sprint(milestoneId)))

	query := url.Values{}
	var out *FlowMilestone
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetFlowsMilestonesOptions struct {
	PageNumber        *int
	PageSize          *int
	SortBy            *string
	SortOrder         *string
	Id                []string
	Name              *string
	Description       *string
	NameOrDescription *string
	DivisionId        []string
}

// GetFlowsMilestones calls the GET /api/v2/flows/milestones endpoint.
// Get a pageable list of flow milestones, filtered by query parameters
//
// Multiple IDs can be specified, in which case all matching flow milestones will be returned, and no other parameters will be evaluated.
func GetFlowsMilestones(
	ctx context.Context,
	c *client.Client,
	opts *GetFlowsMilestonesOptions,
) (*FlowMilestoneListing, error) {
	path := "/api/v2/flows/milestones"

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
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.Description != nil {
			query.Set("description", *opts.Description)
		}
		if opts.NameOrDescription != nil {
			query.Set("nameOrDescription", *opts.NameOrDescription)
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *FlowMilestoneListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsMilestonesAllPages fetches all pages from GetFlowsMilestones and concatenates Entities into a single *FlowMilestoneListing.
func GetFlowsMilestonesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetFlowsMilestonesOptions,
) (*FlowMilestoneListing, error) {
	var reqOpts GetFlowsMilestonesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetFlowsMilestones(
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

		nextPage, err := GetFlowsMilestones(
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

type GetFlowsMilestonesDivisionviewsOptions struct {
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
	Id         []string
	Name       *string
	DivisionId []string
}

// GetFlowsMilestonesDivisionviews calls the GET /api/v2/flows/milestones/divisionviews endpoint.
// Get a pageable list of basic flow milestone information objects filterable by query parameters.
//
// This returns flow milestones consisting of name and division. If one or more IDs are specified, the search will fetch flow milestones that match the given ID(s) and not use any additional supplied query parameters in the search.
func GetFlowsMilestonesDivisionviews(
	ctx context.Context,
	c *client.Client,
	opts *GetFlowsMilestonesDivisionviewsOptions,
) (*FlowMilestoneDivisionViewEntityListing, error) {
	path := "/api/v2/flows/milestones/divisionviews"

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
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *FlowMilestoneDivisionViewEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsMilestonesDivisionviewsAllPages fetches all pages from GetFlowsMilestonesDivisionviews and concatenates Entities into a single *FlowMilestoneDivisionViewEntityListing.
func GetFlowsMilestonesDivisionviewsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetFlowsMilestonesDivisionviewsOptions,
) (*FlowMilestoneDivisionViewEntityListing, error) {
	var reqOpts GetFlowsMilestonesDivisionviewsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetFlowsMilestonesDivisionviews(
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

		nextPage, err := GetFlowsMilestonesDivisionviews(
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

// GetFlowsOutcome calls the GET /api/v2/flows/outcomes/{flowOutcomeId} endpoint.
// Get a flow outcome
//
// Returns a specified flow outcome
func GetFlowsOutcome(
	ctx context.Context,
	c *client.Client,
	flowOutcomeId string,
) (*FlowOutcome, error) {
	path := "/api/v2/flows/outcomes/{flowOutcomeId}"
	path = strings.ReplaceAll(path, "{"+"flowOutcomeId"+"}", url.PathEscape(fmt.Sprint(flowOutcomeId)))

	query := url.Values{}
	var out *FlowOutcome
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetFlowsOutcomesOptions struct {
	PageNumber        *int
	PageSize          *int
	SortBy            *string
	SortOrder         *string
	Id                []string
	Name              *string
	Description       *string
	NameOrDescription *string
	DivisionId        []string
}

// GetFlowsOutcomes calls the GET /api/v2/flows/outcomes endpoint.
// Get a pageable list of flow outcomes, filtered by query parameters
//
// Multiple IDs can be specified, in which case all matching flow outcomes will be returned, and no other parameters will be evaluated.
func GetFlowsOutcomes(
	ctx context.Context,
	c *client.Client,
	opts *GetFlowsOutcomesOptions,
) (*FlowOutcomeListing, error) {
	path := "/api/v2/flows/outcomes"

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
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.Description != nil {
			query.Set("description", *opts.Description)
		}
		if opts.NameOrDescription != nil {
			query.Set("nameOrDescription", *opts.NameOrDescription)
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *FlowOutcomeListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsOutcomesAllPages fetches all pages from GetFlowsOutcomes and concatenates Entities into a single *FlowOutcomeListing.
func GetFlowsOutcomesAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetFlowsOutcomesOptions,
) (*FlowOutcomeListing, error) {
	var reqOpts GetFlowsOutcomesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetFlowsOutcomes(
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

		nextPage, err := GetFlowsOutcomes(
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

type GetFlowsOutcomesDivisionviewsOptions struct {
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
	Id         []string
	Name       *string
	DivisionId []string
}

// GetFlowsOutcomesDivisionviews calls the GET /api/v2/flows/outcomes/divisionviews endpoint.
// Get a pageable list of basic flow outcome information objects filterable by query parameters.
//
// This returns flow outcomes consisting of name and division. If one or more IDs are specified, the search will fetch flow outcomes that match the given ID(s) and not use any additional supplied query parameters in the search.
func GetFlowsOutcomesDivisionviews(
	ctx context.Context,
	c *client.Client,
	opts *GetFlowsOutcomesDivisionviewsOptions,
) (*FlowOutcomeDivisionViewEntityListing, error) {
	path := "/api/v2/flows/outcomes/divisionviews"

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
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Id {
			if v != "" {
				query.Add("id", v)
			}
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *FlowOutcomeDivisionViewEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsOutcomesDivisionviewsAllPages fetches all pages from GetFlowsOutcomesDivisionviews and concatenates Entities into a single *FlowOutcomeDivisionViewEntityListing.
func GetFlowsOutcomesDivisionviewsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetFlowsOutcomesDivisionviewsOptions,
) (*FlowOutcomeDivisionViewEntityListing, error) {
	var reqOpts GetFlowsOutcomesDivisionviewsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetFlowsOutcomesDivisionviews(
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

		nextPage, err := GetFlowsOutcomesDivisionviews(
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

type GetFlowsValidateJobOptions struct {
	Expand []string
}

// GetFlowsValidateJob calls the GET /api/v2/flows/validate/jobs/{jobId} endpoint.
// Fetch Architect Validate Job Status
func GetFlowsValidateJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetFlowsValidateJobOptions,
) (*ArchitectValidateJobStateResponse, error) {
	path := "/api/v2/flows/validate/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *ArchitectValidateJobStateResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchArchitectGrammar calls the PATCH /api/v2/architect/grammars/{grammarId} endpoint.
// Updates a grammar
func PatchArchitectGrammar(
	ctx context.Context,
	c *client.Client,
	grammarId string,
	body *Grammar,
) (*Grammar, error) {
	path := "/api/v2/architect/grammars/{grammarId}"
	path = strings.ReplaceAll(path, "{"+"grammarId"+"}", url.PathEscape(fmt.Sprint(grammarId)))

	query := url.Values{}
	var out *Grammar
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchArchitectGrammarLanguage calls the PATCH /api/v2/architect/grammars/{grammarId}/languages/{languageCode} endpoint.
// Updates a grammar language
func PatchArchitectGrammarLanguage(
	ctx context.Context,
	c *client.Client,
	grammarId string,
	languageCode string,
	body *GrammarLanguageUpdate,
) (*GrammarLanguage, error) {
	path := "/api/v2/architect/grammars/{grammarId}/languages/{languageCode}"
	path = strings.ReplaceAll(path, "{"+"grammarId"+"}", url.PathEscape(fmt.Sprint(grammarId)))
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	var out *GrammarLanguage
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchFlowsInstancesSettingsExecutiondata calls the PATCH /api/v2/flows/instances/settings/executiondata endpoint.
// Edit the execution history enabled setting.
func PatchFlowsInstancesSettingsExecutiondata(
	ctx context.Context,
	c *client.Client,
	body *ExecutionDataSettingsRequest,
) (*ExecutionDataFlowSettingsResponse, error) {
	path := "/api/v2/flows/instances/settings/executiondata"

	query := url.Values{}
	var out *ExecutionDataFlowSettingsResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostArchitectDependencytrackingBuild calls the POST /api/v2/architect/dependencytracking/build endpoint.
// Rebuild Dependency Tracking data for an organization
//
// Asynchronous.  Notification topic: v2.architect.dependencytracking.build
func PostArchitectDependencytrackingBuild(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/architect/dependencytracking/build"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, nil, nil)
}

// PostArchitectEmergencygroups calls the POST /api/v2/architect/emergencygroups endpoint.
// Creates a new emergency group
func PostArchitectEmergencygroups(
	ctx context.Context,
	c *client.Client,
	body *EmergencyGroup,
) (*EmergencyGroup, error) {
	path := "/api/v2/architect/emergencygroups"

	query := url.Values{}
	var out *EmergencyGroup
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostArchitectGrammarLanguageFilesDtmf calls the POST /api/v2/architect/grammars/{grammarId}/languages/{languageCode}/files/dtmf endpoint.
// Creates a presigned URL for uploading a grammar DTMF mode file
func PostArchitectGrammarLanguageFilesDtmf(
	ctx context.Context,
	c *client.Client,
	grammarId string,
	languageCode string,
	body *GrammarFileUploadRequest,
) (*UploadUrlResponse, error) {
	path := "/api/v2/architect/grammars/{grammarId}/languages/{languageCode}/files/dtmf"
	path = strings.ReplaceAll(path, "{"+"grammarId"+"}", url.PathEscape(fmt.Sprint(grammarId)))
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	var out *UploadUrlResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostArchitectGrammarLanguageFilesVoice calls the POST /api/v2/architect/grammars/{grammarId}/languages/{languageCode}/files/voice endpoint.
// Creates a presigned URL for uploading a grammar voice mode file
func PostArchitectGrammarLanguageFilesVoice(
	ctx context.Context,
	c *client.Client,
	grammarId string,
	languageCode string,
	body *GrammarFileUploadRequest,
) (*UploadUrlResponse, error) {
	path := "/api/v2/architect/grammars/{grammarId}/languages/{languageCode}/files/voice"
	path = strings.ReplaceAll(path, "{"+"grammarId"+"}", url.PathEscape(fmt.Sprint(grammarId)))
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	var out *UploadUrlResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostArchitectGrammarLanguages calls the POST /api/v2/architect/grammars/{grammarId}/languages endpoint.
// Create a new language for a given grammar
func PostArchitectGrammarLanguages(
	ctx context.Context,
	c *client.Client,
	grammarId string,
	body *GrammarLanguage,
) (*GrammarLanguage, error) {
	path := "/api/v2/architect/grammars/{grammarId}/languages"
	path = strings.ReplaceAll(path, "{"+"grammarId"+"}", url.PathEscape(fmt.Sprint(grammarId)))

	query := url.Values{}
	var out *GrammarLanguage
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostArchitectGrammars calls the POST /api/v2/architect/grammars endpoint.
// Create a new grammar
func PostArchitectGrammars(
	ctx context.Context,
	c *client.Client,
	body *Grammar,
) (*Grammar, error) {
	path := "/api/v2/architect/grammars"

	query := url.Values{}
	var out *Grammar
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostArchitectIvrs calls the POST /api/v2/architect/ivrs endpoint.
// Create IVR config.
func PostArchitectIvrs(
	ctx context.Context,
	c *client.Client,
	body *IVR,
) (*IVR, error) {
	path := "/api/v2/architect/ivrs"

	query := url.Values{}
	var out *IVR
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostArchitectPromptHistory calls the POST /api/v2/architect/prompts/{promptId}/history endpoint.
// Generate prompt history
//
// Asynchronous.  Notification topic: v2.architect.prompts.{promptId}
func PostArchitectPromptHistory(
	ctx context.Context,
	c *client.Client,
	promptId string,
) (*Operation, error) {
	path := "/api/v2/architect/prompts/{promptId}/history"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))

	query := url.Values{}
	var out *Operation
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostArchitectPromptResources calls the POST /api/v2/architect/prompts/{promptId}/resources endpoint.
// Create a new user prompt resource
func PostArchitectPromptResources(
	ctx context.Context,
	c *client.Client,
	promptId string,
	body *PromptAssetCreate,
) (*PromptAsset, error) {
	path := "/api/v2/architect/prompts/{promptId}/resources"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))

	query := url.Values{}
	var out *PromptAsset
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostArchitectPrompts calls the POST /api/v2/architect/prompts endpoint.
// Create a new user prompt
func PostArchitectPrompts(
	ctx context.Context,
	c *client.Client,
	body *Prompt,
) (*Prompt, error) {
	path := "/api/v2/architect/prompts"

	query := url.Values{}
	var out *Prompt
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostArchitectSchedulegroups calls the POST /api/v2/architect/schedulegroups endpoint.
// Creates a new schedule group
func PostArchitectSchedulegroups(
	ctx context.Context,
	c *client.Client,
	body *ScheduleGroup,
) (*ScheduleGroup, error) {
	path := "/api/v2/architect/schedulegroups"

	query := url.Values{}
	var out *ScheduleGroup
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostArchitectSchedules calls the POST /api/v2/architect/schedules endpoint.
// Create a new schedule.
func PostArchitectSchedules(
	ctx context.Context,
	c *client.Client,
	body *Schedule,
) (*Schedule, error) {
	path := "/api/v2/architect/schedules"

	query := url.Values{}
	var out *Schedule
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostArchitectSystempromptHistory calls the POST /api/v2/architect/systemprompts/{promptId}/history endpoint.
// Generate system prompt history
//
// Asynchronous.  Notification topic: v2.architect.systemprompts.{systemPromptId}
func PostArchitectSystempromptHistory(
	ctx context.Context,
	c *client.Client,
	promptId string,
) (*Operation, error) {
	path := "/api/v2/architect/systemprompts/{promptId}/history"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))

	query := url.Values{}
	var out *Operation
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostArchitectSystempromptResources calls the POST /api/v2/architect/systemprompts/{promptId}/resources endpoint.
// Create system prompt resource override.
func PostArchitectSystempromptResources(
	ctx context.Context,
	c *client.Client,
	promptId string,
	body *SystemPromptAsset,
) (*SystemPromptAsset, error) {
	path := "/api/v2/architect/systemprompts/{promptId}/resources"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))

	query := url.Values{}
	var out *SystemPromptAsset
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostFlowHistory calls the POST /api/v2/flows/{flowId}/history endpoint.
// Generate flow history
//
// Asynchronous.  Notification topic: v2.flows.{flowId}
func PostFlowHistory(
	ctx context.Context,
	c *client.Client,
	flowId string,
) (*Operation, error) {
	path := "/api/v2/flows/{flowId}/history"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))

	query := url.Values{}
	var out *Operation
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostFlowInstancesSettingsLoglevelsOptions struct {
	Expand []string
}

// PostFlowInstancesSettingsLoglevels calls the POST /api/v2/flows/{flowId}/instances/settings/loglevels endpoint.
// Set the logLevel for a particular flow id
//
// Assigns a new loglevel to a flow id
func PostFlowInstancesSettingsLoglevels(
	ctx context.Context,
	c *client.Client,
	flowId string,
	body *FlowLogLevelRequest,
	opts *PostFlowInstancesSettingsLoglevelsOptions,
) (*FlowSettingsResponse, error) {
	path := "/api/v2/flows/{flowId}/instances/settings/loglevels"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *FlowSettingsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostFlowVersions calls the POST /api/v2/flows/{flowId}/versions endpoint.
// Create flow version
func PostFlowVersions(
	ctx context.Context,
	c *client.Client,
	flowId string,
	body map[string]map[string]any,
) (*FlowVersion, error) {
	path := "/api/v2/flows/{flowId}/versions"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))

	query := url.Values{}
	var out *FlowVersion
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostFlowsOptions struct {
	Language *string
}

// PostFlows calls the POST /api/v2/flows endpoint.
// Create flow
func PostFlows(
	ctx context.Context,
	c *client.Client,
	body *Flow,
	opts *PostFlowsOptions,
) (*Flow, error) {
	path := "/api/v2/flows"

	query := url.Values{}
	if opts != nil {
		if opts.Language != nil {
			query.Set("language", *opts.Language)
		}
	}
	var out *Flow
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostFlowsActionsCheckin calls the POST /api/v2/flows/actions/checkin endpoint.
// Check-in flow
//
// Asynchronous.  Notification topic: v2.flows.{flowId}
func PostFlowsActionsCheckin(
	ctx context.Context,
	c *client.Client,
	flow string,
) (*Operation, error) {
	path := "/api/v2/flows/actions/checkin"

	query := url.Values{}
	if flow != "" {
		query.Set("flow", flow)
	}
	var out *Operation
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostFlowsActionsCheckout calls the POST /api/v2/flows/actions/checkout endpoint.
// Check-out flow
func PostFlowsActionsCheckout(
	ctx context.Context,
	c *client.Client,
	flow string,
) (*Flow, error) {
	path := "/api/v2/flows/actions/checkout"

	query := url.Values{}
	if flow != "" {
		query.Set("flow", flow)
	}
	var out *Flow
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostFlowsActionsDeactivate calls the POST /api/v2/flows/actions/deactivate endpoint.
// Deactivate flow
func PostFlowsActionsDeactivate(
	ctx context.Context,
	c *client.Client,
	flow string,
) (*Flow, error) {
	path := "/api/v2/flows/actions/deactivate"

	query := url.Values{}
	if flow != "" {
		query.Set("flow", flow)
	}
	var out *Flow
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostFlowsActionsPublishOptions struct {
	Version *string
}

// PostFlowsActionsPublish calls the POST /api/v2/flows/actions/publish endpoint.
// Publish flow
//
// Asynchronous.  Notification topic: v2.flows.{flowId}
func PostFlowsActionsPublish(
	ctx context.Context,
	c *client.Client,
	flow string,
	opts *PostFlowsActionsPublishOptions,
) (*Operation, error) {
	path := "/api/v2/flows/actions/publish"

	query := url.Values{}
	if flow != "" {
		query.Set("flow", flow)
	}
	if opts != nil {
		if opts.Version != nil {
			query.Set("version", *opts.Version)
		}
	}
	var out *Operation
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostFlowsActionsRevert calls the POST /api/v2/flows/actions/revert endpoint.
// Revert flow
func PostFlowsActionsRevert(
	ctx context.Context,
	c *client.Client,
	flow string,
) (*Flow, error) {
	path := "/api/v2/flows/actions/revert"

	query := url.Values{}
	if flow != "" {
		query.Set("flow", flow)
	}
	var out *Flow
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostFlowsActionsUnlock calls the POST /api/v2/flows/actions/unlock endpoint.
// Unlock flow
//
// Allows for unlocking a flow in the case where there is no flow configuration available, and thus a check-in will not unlock the flow. The user must have Architect Admin permissions to perform this action.
func PostFlowsActionsUnlock(
	ctx context.Context,
	c *client.Client,
	flow string,
) (*Flow, error) {
	path := "/api/v2/flows/actions/unlock"

	query := url.Values{}
	if flow != "" {
		query.Set("flow", flow)
	}
	var out *Flow
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostFlowsDatatableExportJobs calls the POST /api/v2/flows/datatables/{datatableId}/export/jobs endpoint.
// Begin an export process for exporting all rows from a datatable
//
// Create an export job for exporting rows. The caller can then poll for status of the export using the token returned in the response
func PostFlowsDatatableExportJobs(
	ctx context.Context,
	c *client.Client,
	datatableId string,
) (*DataTableExportJob, error) {
	path := "/api/v2/flows/datatables/{datatableId}/export/jobs"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))

	query := url.Values{}
	var out *DataTableExportJob
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostFlowsDatatableImportCsvJobs calls the POST /api/v2/flows/datatables/{datatableId}/import/csv/jobs endpoint.
// Begin an import process for importing rows from a CSV file into a datatable. CSV file is uploaded by performing a PUT request against the URL in the returned 'uploadURI' field. Headers for the PUT request must contain all headers contained in the returned 'uploadHeaders' field.
//
// Create an import job for importing rows from a CSV file. The caller can then poll for status of the import using the token returned in the response
func PostFlowsDatatableImportCsvJobs(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	body *DataTableImportJob,
) (*DataTableImportJob, error) {
	path := "/api/v2/flows/datatables/{datatableId}/import/csv/jobs"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))

	query := url.Values{}
	var out *DataTableImportJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostFlowsDatatableImportJobs calls the POST /api/v2/flows/datatables/{datatableId}/import/jobs endpoint.
// Begin an import process for importing rows into a datatable. Apps should migrate to use POST /api/v2/flows/datatables/{datatableId}/import/csv/jobs instead
//
// Create an import job for importing rows. The caller can then poll for status of the import using the token returned in the response
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostFlowsDatatableImportJobs(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	body *DataTableImportJob,
) (*DataTableImportJob, error) {
	path := "/api/v2/flows/datatables/{datatableId}/import/jobs"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))

	query := url.Values{}
	var out *DataTableImportJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostFlowsDatatableRows calls the POST /api/v2/flows/datatables/{datatableId}/rows endpoint.
// Create a new row entry for the datatable.
//
// Will add the passed in row entry to the datatable with the given datatableId after verifying it against the schema.  When building the request body within API Explorer, Pro mode should be used. The DataTableRow should be a json-ized' stream of key -> value pairs
// {
// "Field1": "XYZZY",
// "Field2": false,
// "KEY": "27272"
// }
func PostFlowsDatatableRows(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	body map[string]map[string]any,
) (map[string]map[string]any, error) {
	path := "/api/v2/flows/datatables/{datatableId}/rows"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))

	query := url.Values{}
	var out map[string]map[string]any
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostFlowsDatatables calls the POST /api/v2/flows/datatables endpoint.
// Create a new datatable with the specified json-schema definition
//
// This will create a new datatable with fields that match the property definitions in the JSON schema.  The schema's title field will be overridden by the name field in the DataTable object.  See also http://json-schema.org/
func PostFlowsDatatables(
	ctx context.Context,
	c *client.Client,
	body *DataTable,
) (*DataTable, error) {
	path := "/api/v2/flows/datatables"

	query := url.Values{}
	var out *DataTable
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostFlowsExecutions calls the POST /api/v2/flows/executions endpoint.
// Launch an instance of a flow definition, for flow types that support it such as the 'workflow' type.
//
// The launch is asynchronous, it returns as soon as the flow starts. You can use the returned ID to query its status if you need.
func PostFlowsExecutions(
	ctx context.Context,
	c *client.Client,
	body *FlowExecutionLaunchRequest,
) (*FlowExecutionLaunchResponse, error) {
	path := "/api/v2/flows/executions"

	query := url.Values{}
	var out *FlowExecutionLaunchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostFlowsExportJobs calls the POST /api/v2/flows/export/jobs endpoint.
// Register Architect Export Job
func PostFlowsExportJobs(
	ctx context.Context,
	c *client.Client,
	body *RegisterArchitectExportJob,
) (*RegisterArchitectExportJobResponse, error) {
	path := "/api/v2/flows/export/jobs"

	query := url.Values{}
	var out *RegisterArchitectExportJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostFlowsInstancesJobsOptions struct {
	Expand *string
}

// PostFlowsInstancesJobs calls the POST /api/v2/flows/instances/jobs endpoint.
// Start a process (job) that will prepare a list of execution data IDs for download.
//
// Returns a JobResult object that contains an ID that can be used to check status and/or download links when the process (job) is complete.
func PostFlowsInstancesJobs(
	ctx context.Context,
	c *client.Client,
	body *ExecutionDataRequest,
	opts *PostFlowsInstancesJobsOptions,
) (*GetFlowExecutionDataJobResult, error) {
	path := "/api/v2/flows/instances/jobs"

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *GetFlowExecutionDataJobResult
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostFlowsInstancesQueryOptions struct {
	IndexOnly *bool
	PageSize  *int
}

// PostFlowsInstancesQuery calls the POST /api/v2/flows/instances/query endpoint.
// Query the database of existing flow histories to look for particular flow criteria
//
// Returns a list of matching flow histories up to 200 max.
func PostFlowsInstancesQuery(
	ctx context.Context,
	c *client.Client,
	body *CriteriaQuery,
	opts *PostFlowsInstancesQueryOptions,
) (*FlowResultEntityListing, error) {
	path := "/api/v2/flows/instances/query"

	query := url.Values{}
	if opts != nil {
		if opts.IndexOnly != nil {
			query.Set("indexOnly", fmt.Sprint(*opts.IndexOnly))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *FlowResultEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostFlowsJobs calls the POST /api/v2/flows/jobs endpoint.
// Register Architect Job. Returns a URL where a file, such as an Architect flow YAML file, can be PUT which will then initiate the job.
func PostFlowsJobs(
	ctx context.Context,
	c *client.Client,
	body *RegisterArchitectJobRequest,
) (*RegisterArchitectJobResponse, error) {
	path := "/api/v2/flows/jobs"

	query := url.Values{}
	var out *RegisterArchitectJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostFlowsMilestones calls the POST /api/v2/flows/milestones endpoint.
// Create a flow milestone
func PostFlowsMilestones(
	ctx context.Context,
	c *client.Client,
	body *FlowMilestone,
) (*FlowMilestone, error) {
	path := "/api/v2/flows/milestones"

	query := url.Values{}
	var out *FlowMilestone
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostFlowsOutcomes calls the POST /api/v2/flows/outcomes endpoint.
// Create a flow outcome
//
// Asynchronous.  Notification topic: v2.flows.outcomes.{flowOutcomeId}
func PostFlowsOutcomes(
	ctx context.Context,
	c *client.Client,
	body *FlowOutcome,
) (*FlowOutcome, error) {
	path := "/api/v2/flows/outcomes"

	query := url.Values{}
	var out *FlowOutcome
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostFlowsValidateJobs calls the POST /api/v2/flows/validate/jobs endpoint.
// Register Architect Validate Job
func PostFlowsValidateJobs(
	ctx context.Context,
	c *client.Client,
	body *RegisterArchitectValidateJob,
) (*RegisterArchitectValidateJobResponse, error) {
	path := "/api/v2/flows/validate/jobs"

	query := url.Values{}
	var out *RegisterArchitectValidateJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutArchitectEmergencygroup calls the PUT /api/v2/architect/emergencygroups/{emergencyGroupId} endpoint.
// Updates a emergency group by ID
func PutArchitectEmergencygroup(
	ctx context.Context,
	c *client.Client,
	emergencyGroupId string,
	body *EmergencyGroup,
) (*EmergencyGroup, error) {
	path := "/api/v2/architect/emergencygroups/{emergencyGroupId}"
	path = strings.ReplaceAll(path, "{"+"emergencyGroupId"+"}", url.PathEscape(fmt.Sprint(emergencyGroupId)))

	query := url.Values{}
	var out *EmergencyGroup
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutArchitectIvr calls the PUT /api/v2/architect/ivrs/{ivrId} endpoint.
// Update an IVR Config.
func PutArchitectIvr(
	ctx context.Context,
	c *client.Client,
	ivrId string,
	body *IVR,
) (*IVR, error) {
	path := "/api/v2/architect/ivrs/{ivrId}"
	path = strings.ReplaceAll(path, "{"+"ivrId"+"}", url.PathEscape(fmt.Sprint(ivrId)))

	query := url.Values{}
	var out *IVR
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutArchitectIvrIdentityresolution calls the PUT /api/v2/architect/ivrs/{ivrId}/identityresolution endpoint.
// Update an IVR IdentityResolutionConfig.
func PutArchitectIvrIdentityresolution(
	ctx context.Context,
	c *client.Client,
	ivrId string,
	body *IVRIdentityResolutionConfig,
) (*IVRIdentityResolutionConfig, error) {
	path := "/api/v2/architect/ivrs/{ivrId}/identityresolution"
	path = strings.ReplaceAll(path, "{"+"ivrId"+"}", url.PathEscape(fmt.Sprint(ivrId)))

	query := url.Values{}
	var out *IVRIdentityResolutionConfig
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutArchitectPrompt calls the PUT /api/v2/architect/prompts/{promptId} endpoint.
// Update specified user prompt
func PutArchitectPrompt(
	ctx context.Context,
	c *client.Client,
	promptId string,
	body *Prompt,
) (*Prompt, error) {
	path := "/api/v2/architect/prompts/{promptId}"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))

	query := url.Values{}
	var out *Prompt
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutArchitectPromptResource calls the PUT /api/v2/architect/prompts/{promptId}/resources/{languageCode} endpoint.
// Update specified user prompt resource
func PutArchitectPromptResource(
	ctx context.Context,
	c *client.Client,
	promptId string,
	languageCode string,
	body *PromptAsset,
) (*PromptAsset, error) {
	path := "/api/v2/architect/prompts/{promptId}/resources/{languageCode}"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	var out *PromptAsset
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutArchitectSchedule calls the PUT /api/v2/architect/schedules/{scheduleId} endpoint.
// Update schedule by ID
func PutArchitectSchedule(
	ctx context.Context,
	c *client.Client,
	scheduleId string,
	body *Schedule,
) (*Schedule, error) {
	path := "/api/v2/architect/schedules/{scheduleId}"
	path = strings.ReplaceAll(path, "{"+"scheduleId"+"}", url.PathEscape(fmt.Sprint(scheduleId)))

	query := url.Values{}
	var out *Schedule
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutArchitectSchedulegroup calls the PUT /api/v2/architect/schedulegroups/{scheduleGroupId} endpoint.
// Updates a schedule group by ID
func PutArchitectSchedulegroup(
	ctx context.Context,
	c *client.Client,
	scheduleGroupId string,
	body *ScheduleGroup,
) (*ScheduleGroup, error) {
	path := "/api/v2/architect/schedulegroups/{scheduleGroupId}"
	path = strings.ReplaceAll(path, "{"+"scheduleGroupId"+"}", url.PathEscape(fmt.Sprint(scheduleGroupId)))

	query := url.Values{}
	var out *ScheduleGroup
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutArchitectSystempromptResource calls the PUT /api/v2/architect/systemprompts/{promptId}/resources/{languageCode} endpoint.
// Updates a system prompt resource override.
func PutArchitectSystempromptResource(
	ctx context.Context,
	c *client.Client,
	promptId string,
	languageCode string,
	body *SystemPromptAsset,
) (*SystemPromptAsset, error) {
	path := "/api/v2/architect/systemprompts/{promptId}/resources/{languageCode}"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))
	path = strings.ReplaceAll(path, "{"+"languageCode"+"}", url.PathEscape(fmt.Sprint(languageCode)))

	query := url.Values{}
	var out *SystemPromptAsset
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutFlow calls the PUT /api/v2/flows/{flowId} endpoint.
// Update flow
func PutFlow(
	ctx context.Context,
	c *client.Client,
	flowId string,
	body *Flow,
) (*Flow, error) {
	path := "/api/v2/flows/{flowId}"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))

	query := url.Values{}
	var out *Flow
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PutFlowInstancesSettingsLoglevelsOptions struct {
	Expand []string
}

// PutFlowInstancesSettingsLoglevels calls the PUT /api/v2/flows/{flowId}/instances/settings/loglevels endpoint.
// Edit the logLevel for a particular flow id
//
// Updates the loglevel for a flow id
func PutFlowInstancesSettingsLoglevels(
	ctx context.Context,
	c *client.Client,
	flowId string,
	body *FlowLogLevelRequest,
	opts *PutFlowInstancesSettingsLoglevelsOptions,
) (*FlowSettingsResponse, error) {
	path := "/api/v2/flows/{flowId}/instances/settings/loglevels"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *FlowSettingsResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PutFlowsDatatableOptions struct {
	Expand *string
}

// PutFlowsDatatable calls the PUT /api/v2/flows/datatables/{datatableId} endpoint.
// Updates a specific datatable by id
//
// Updates a schema for a datatable with the given datatableId -updates allow only new fields to be added in the schema, no changes or removals of existing fields.
func PutFlowsDatatable(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	body *DataTable,
	opts *PutFlowsDatatableOptions,
) (*DataTable, error) {
	path := "/api/v2/flows/datatables/{datatableId}"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *DataTable
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutFlowsDatatableRow calls the PUT /api/v2/flows/datatables/{datatableId}/rows/{rowId} endpoint.
// Update a row entry
//
// Updates a row with the given rowId (the value of the key field) to the new values.  When building the request body within API Explorer, Pro mode should be used. The DataTableRow should be a json-ized' stream of key -> value pairs
// {
// "Field1": "XYZZY",
// "Field2": false,
// "KEY": "27272"
// }
func PutFlowsDatatableRow(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	rowId string,
	body map[string]map[string]any,
) (map[string]map[string]any, error) {
	path := "/api/v2/flows/datatables/{datatableId}/rows/{rowId}"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))
	path = strings.ReplaceAll(path, "{"+"rowId"+"}", url.PathEscape(fmt.Sprint(rowId)))

	query := url.Values{}
	var out map[string]map[string]any
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PutFlowsInstancesSettingsLoglevelsDefaultOptions struct {
	Expand []string
}

// PutFlowsInstancesSettingsLoglevelsDefault calls the PUT /api/v2/flows/instances/settings/loglevels/default endpoint.
// Edit the flow default log level.
func PutFlowsInstancesSettingsLoglevelsDefault(
	ctx context.Context,
	c *client.Client,
	body *FlowLogLevelRequest,
	opts *PutFlowsInstancesSettingsLoglevelsDefaultOptions,
) (*FlowSettingsResponse, error) {
	path := "/api/v2/flows/instances/settings/loglevels/default"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *FlowSettingsResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutFlowsMilestone calls the PUT /api/v2/flows/milestones/{milestoneId} endpoint.
// Updates a flow milestone
func PutFlowsMilestone(
	ctx context.Context,
	c *client.Client,
	milestoneId string,
	body *FlowMilestone,
) (*FlowMilestone, error) {
	path := "/api/v2/flows/milestones/{milestoneId}"
	path = strings.ReplaceAll(path, "{"+"milestoneId"+"}", url.PathEscape(fmt.Sprint(milestoneId)))

	query := url.Values{}
	var out *FlowMilestone
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutFlowsOutcome calls the PUT /api/v2/flows/outcomes/{flowOutcomeId} endpoint.
// Updates a flow outcome.  Asynchronous.  Notification topic: v2.flowoutcomes.{flowoutcomeId}
func PutFlowsOutcome(
	ctx context.Context,
	c *client.Client,
	flowOutcomeId string,
	body *FlowOutcome,
) (*Operation, error) {
	path := "/api/v2/flows/outcomes/{flowOutcomeId}"
	path = strings.ReplaceAll(path, "{"+"flowOutcomeId"+"}", url.PathEscape(fmt.Sprint(flowOutcomeId)))

	query := url.Values{}
	var out *Operation
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
