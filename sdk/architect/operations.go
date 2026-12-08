package architect

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteArchitectEmergencygroup: Deletes a emergency group by ID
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

// DeleteArchitectGrammar: Delete a grammar.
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

// DeleteArchitectGrammarLanguage: Delete specified grammar language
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

// DeleteArchitectGrammarLanguageFilesDtmf: Clear the DTMF mode file for the grammar language if there is one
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

// DeleteArchitectGrammarLanguageFilesVoice: Clear the voice mode file for the grammar language if there is one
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

// DeleteArchitectIvr: Delete an IVR Config.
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

// DeleteArchitectPrompt: Delete specified user prompt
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

// DeleteArchitectPromptResource: Delete specified user prompt resource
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

// DeleteArchitectPromptResourceAudio: Delete specified user prompt resource audio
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

// DeleteArchitectPrompts: Batch-delete a list of prompts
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

// DeleteArchitectSchedule: Delete a schedule by id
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

// DeleteArchitectSchedulegroup: Deletes a schedule group by ID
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

// DeleteArchitectSystempromptResource: Delete a system prompt resource override.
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

// DeleteFlow: Delete flow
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

// DeleteFlowInstancesSettingsLoglevels: Deletes a log level for a flow by flow id.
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

// DeleteFlows: Batch-delete a list of flows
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

// DeleteFlowsDatatable: deletes a specific datatable by id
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

// DeleteFlowsDatatableRow: Delete a row entry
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

// DeleteFlowsInstancesSettingsLoglevelsDefault: Resets the org log level to default, base
func DeleteFlowsInstancesSettingsLoglevelsDefault(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/flows/instances/settings/loglevels/default"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteFlowsMilestone: Delete a flow milestone.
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

// GetArchitectCapabilities: Get Architect capabilities such as actions, data types, flow types, functions, and languages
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

// GetArchitectDependencytracking: Get Dependency Tracking objects that have a given display name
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

// GetArchitectDependencytrackingBuild: Get Dependency Tracking build status for an organization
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

// GetArchitectDependencytrackingConsumedresources: Get resources that are consumed by a given Dependency Tracking object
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

type GetArchitectDependencytrackingConsumingresourcesOptions struct {
	ResourceType []string
	Version      *string
	PageNumber   *int
	PageSize     *int
	FlowFilter   *string
}

// GetArchitectDependencytrackingConsumingresources: Get resources that consume a given Dependency Tracking object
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

type GetArchitectDependencytrackingDeletedresourceconsumersOptions struct {
	Name                 *string
	ObjectType           []string
	FlowFilter           *string
	ConsumedResources    *bool
	ConsumedResourceType []string
	PageNumber           *int
	PageSize             *int
}

// GetArchitectDependencytrackingDeletedresourceconsumers: Get Dependency Tracking objects that consume deleted resources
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

type GetArchitectDependencytrackingObjectOptions struct {
	Version                 *string
	ObjectType              *string
	ConsumedResources       *bool
	ConsumingResources      *bool
	ConsumedResourceType    []string
	ConsumingResourceType   []string
	ConsumedResourceRequest *bool
}

// GetArchitectDependencytrackingObject: Get a Dependency Tracking object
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

// GetArchitectDependencytrackingType: Get a Dependency Tracking type.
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

// GetArchitectDependencytrackingTypes: Get Dependency Tracking types.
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

type GetArchitectDependencytrackingUpdatedresourceconsumersOptions struct {
	Name                 *string
	ObjectType           []string
	ConsumedResources    *bool
	ConsumedResourceType []string
	PageNumber           *int
	PageSize             *int
}

// GetArchitectDependencytrackingUpdatedresourceconsumers: Get Dependency Tracking objects that depend on updated resources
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

// GetArchitectEmergencygroup: Gets a emergency group by ID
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

// GetArchitectEmergencygroups: Get a list of emergency groups.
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

type GetArchitectEmergencygroupsDivisionviewsOptions struct {
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
	Id         []string
	Name       *string
	DivisionId []string
}

// GetArchitectEmergencygroupsDivisionviews: Get a pageable list of basic emergency group objects filterable by query parameters.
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

type GetArchitectGrammarOptions struct {
	IncludeFileUrls *bool
}

// GetArchitectGrammar: Get a grammar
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

// GetArchitectGrammarLanguage: Get a grammar language.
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

// GetArchitectGrammars: Get a pageable list of grammars, filtered by query parameters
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

// GetArchitectIvr: Get an IVR config.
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

// GetArchitectIvrIdentityresolution: Get an IVR IdentityResolutionConfig.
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

// GetArchitectIvrs: Get IVR configs.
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

type GetArchitectIvrsDivisionviewsOptions struct {
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
	Id         []string
	Name       *string
	DivisionId []string
}

// GetArchitectIvrsDivisionviews: Get a pageable list of basic ivr configuration information objects filterable by query parameters.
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

type GetArchitectPromptOptions struct {
	IncludeMediaUris *bool
	IncludeResources *bool
	Language         []string
}

// GetArchitectPrompt: Get specified user prompt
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

// GetArchitectPromptHistoryHistoryId: Get generated prompt history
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

// GetArchitectPromptResource: Get specified user prompt resource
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

// GetArchitectPromptResources: Get a pageable list of user prompt resources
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

// GetArchitectPrompts: Get a pageable list of user prompts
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

// GetArchitectSchedule: Get a schedule by ID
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

// GetArchitectSchedulegroup: Gets a schedule group by ID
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

// GetArchitectSchedulegroups: Get a list of schedule groups.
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

type GetArchitectSchedulegroupsDivisionviewsOptions struct {
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
	Id         []string
	Name       *string
	DivisionId []string
}

// GetArchitectSchedulegroupsDivisionviews: Get a pageable list of basic schedule group configuration information objects filterable by query parameters.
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

type GetArchitectSchedulesOptions struct {
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
	Name       *string
	DivisionId []string
}

// GetArchitectSchedules: Get a list of schedules.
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

type GetArchitectSchedulesDivisionviewsOptions struct {
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
	Id         []string
	Name       *string
	DivisionId []string
}

// GetArchitectSchedulesDivisionviews: Get a pageable list of basic schedule configuration information objects filterable by query parameters.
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

type GetArchitectSystempromptOptions struct {
	IncludeMediaUris *bool
	IncludeResources *bool
	Language         []string
}

// GetArchitectSystemprompt: Get a system prompt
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

// GetArchitectSystempromptHistoryHistoryId: Get generated prompt history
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

// GetArchitectSystempromptResource: Get a system prompt resource.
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

// GetArchitectSystempromptResources: Get system prompt resources.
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

// GetArchitectSystemprompts: Get System Prompts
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

type GetFlowOptions struct {
	Deleted *bool
}

// GetFlow: Get flow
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

// GetFlowHistoryHistoryId: Get generated flow history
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

type GetFlowInstancesSettingsLoglevelsOptions struct {
	Expand []string
}

// GetFlowInstancesSettingsLoglevels: Retrieves the log level for a flow by flow id.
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

// GetFlowLatestconfiguration: Get the latest configuration for flow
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

// GetFlowVersion: Get flow version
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

// GetFlowVersionConfiguration: Get flow version configuration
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

// GetFlowVersionHealth: Get overall health scores for all intents present in the NLU domain version associated with the bot flow version.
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

// GetFlowVersionIntentHealth: Get health scores and other health metrics for a specific intent. This includes the health metrics for each utterance in an intent.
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

// GetFlowVersionIntentUtteranceHealth: Get health metrics associated with a specific utterance of an intent.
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

// GetFlowVersions: Get flow version list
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

// GetFlows: Get a pageable list of flows, filtered by query parameters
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

type GetFlowsDatatableOptions struct {
	Expand *string
}

// GetFlowsDatatable: Returns a specific datatable by id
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

// GetFlowsDatatableExportJob: Returns the state information about an export job.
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

// GetFlowsDatatableImportJob: Returns the state information about an import job.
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

// GetFlowsDatatableImportJobs: Get all recent import jobs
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

type GetFlowsDatatableRowOptions struct {
	Showbrief *bool
}

// GetFlowsDatatableRow: Returns a specific row for the datatable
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

// GetFlowsDatatableRows: Returns the rows for the datatable with the given id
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

type GetFlowsDatatablesOptions struct {
	Expand     *string
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
	DivisionId []string
	Name       *string
}

// GetFlowsDatatables: Retrieve a list of datatables for the org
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

type GetFlowsDatatablesDivisionviewOptions struct {
	Expand *string
}

// GetFlowsDatatablesDivisionview: Returns a specific datatable by id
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

// GetFlowsDatatablesDivisionviews: Retrieve a list of datatables for the org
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

// GetFlowsDivisionviews: Get a pageable list of basic flow information objects filterable by query parameters.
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

// GetFlowsExecution: Get a flow execution's details. Flow execution details are available for several days after the flow is started.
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

// GetFlowsExportJob: Fetch Architect Export Job Status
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

// GetFlowsInstance: Start a process (job) to prepare a download of a singular flow execution data instance by Id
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

// GetFlowsInstancesJob: Get the status and/or results of an asynchronous flow execution data retrieval job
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

// GetFlowsInstancesQuerycapabilities: Retrieve a list of capabilities that the org can use to query for execution data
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

// GetFlowsInstancesSettingsExecutiondata: Get the execution history enabled setting.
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

// GetFlowsInstancesSettingsLoglevels: Retrieve a list of LogLevels for the organization.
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

// GetFlowsInstancesSettingsLoglevelsCharacteristics: Gets the available flow log level characteristics for this organization.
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

// GetFlowsInstancesSettingsLoglevelsDefault: Returns the flow default log level.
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

// GetFlowsJob: Fetch Architect Job Status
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

// GetFlowsLookup: Look up flows by ID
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

// GetFlowsMilestone: Get a flow milestone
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

// GetFlowsMilestones: Get a pageable list of flow milestones, filtered by query parameters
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

type GetFlowsMilestonesDivisionviewsOptions struct {
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
	Id         []string
	Name       *string
	DivisionId []string
}

// GetFlowsMilestonesDivisionviews: Get a pageable list of basic flow milestone information objects filterable by query parameters.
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

// GetFlowsOutcome: Get a flow outcome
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

// GetFlowsOutcomes: Get a pageable list of flow outcomes, filtered by query parameters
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

type GetFlowsOutcomesDivisionviewsOptions struct {
	PageNumber *int
	PageSize   *int
	SortBy     *string
	SortOrder  *string
	Id         []string
	Name       *string
	DivisionId []string
}

// GetFlowsOutcomesDivisionviews: Get a pageable list of basic flow outcome information objects filterable by query parameters.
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

type GetFlowsValidateJobOptions struct {
	Expand []string
}

// GetFlowsValidateJob: Fetch Architect Validate Job Status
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

// PatchArchitectGrammar: Updates a grammar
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

// PatchArchitectGrammarLanguage: Updates a grammar language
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

// PatchFlowsInstancesSettingsExecutiondata: Edit the execution history enabled setting.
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

// PostArchitectDependencytrackingBuild: Rebuild Dependency Tracking data for an organization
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

// PostArchitectEmergencygroups: Creates a new emergency group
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

// PostArchitectGrammarLanguageFilesDtmf: Creates a presigned URL for uploading a grammar DTMF mode file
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

// PostArchitectGrammarLanguageFilesVoice: Creates a presigned URL for uploading a grammar voice mode file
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

// PostArchitectGrammarLanguages: Create a new language for a given grammar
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

// PostArchitectGrammars: Create a new grammar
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

// PostArchitectIvrs: Create IVR config.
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

// PostArchitectPromptHistory: Generate prompt history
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

// PostArchitectPromptResources: Create a new user prompt resource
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

// PostArchitectPrompts: Create a new user prompt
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

// PostArchitectSchedulegroups: Creates a new schedule group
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

// PostArchitectSchedules: Create a new schedule.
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

// PostArchitectSystempromptHistory: Generate system prompt history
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

// PostArchitectSystempromptResources: Create system prompt resource override.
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

// PostFlowHistory: Generate flow history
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

// PostFlowInstancesSettingsLoglevels: Set the logLevel for a particular flow id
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

// PostFlowVersions: Create flow version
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

// PostFlows: Create flow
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

// PostFlowsActionsCheckin: Check-in flow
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

// PostFlowsActionsCheckout: Check-out flow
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

// PostFlowsActionsDeactivate: Deactivate flow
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

// PostFlowsActionsPublish: Publish flow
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

// PostFlowsActionsRevert: Revert flow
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

// PostFlowsActionsUnlock: Unlock flow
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

// PostFlowsDatatableExportJobs: Begin an export process for exporting all rows from a datatable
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

// PostFlowsDatatableImportCsvJobs: Begin an import process for importing rows from a CSV file into a datatable. CSV file is uploaded by performing a PUT request against the URL in the returned 'uploadURI' field. Headers for the PUT request must contain all headers contained in the returned 'uploadHeaders' field.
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

// PostFlowsDatatableImportJobs: Begin an import process for importing rows into a datatable. Apps should migrate to use POST /api/v2/flows/datatables/{datatableId}/import/csv/jobs instead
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

// PostFlowsDatatableRows: Create a new row entry for the datatable.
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

// PostFlowsDatatables: Create a new datatable with the specified json-schema definition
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

// PostFlowsExecutions: Launch an instance of a flow definition, for flow types that support it such as the 'workflow' type.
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

// PostFlowsExportJobs: Register Architect Export Job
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

// PostFlowsInstancesJobs: Start a process (job) that will prepare a list of execution data IDs for download.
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

// PostFlowsInstancesQuery: Query the database of existing flow histories to look for particular flow criteria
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

// PostFlowsJobs: Register Architect Job. Returns a URL where a file, such as an Architect flow YAML file, can be PUT which will then initiate the job.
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

// PostFlowsMilestones: Create a flow milestone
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

// PostFlowsOutcomes: Create a flow outcome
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

// PostFlowsValidateJobs: Register Architect Validate Job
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

// PutArchitectEmergencygroup: Updates a emergency group by ID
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

// PutArchitectIvr: Update an IVR Config.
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

// PutArchitectIvrIdentityresolution: Update an IVR IdentityResolutionConfig.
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

// PutArchitectPrompt: Update specified user prompt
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

// PutArchitectPromptResource: Update specified user prompt resource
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

// PutArchitectSchedule: Update schedule by ID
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

// PutArchitectSchedulegroup: Updates a schedule group by ID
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

// PutArchitectSystempromptResource: Updates a system prompt resource override.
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

// PutFlow: Update flow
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

// PutFlowInstancesSettingsLoglevels: Edit the logLevel for a particular flow id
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

// PutFlowsDatatable: Updates a specific datatable by id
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

// PutFlowsDatatableRow: Update a row entry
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

// PutFlowsInstancesSettingsLoglevelsDefault: Edit the flow default log level.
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

// PutFlowsMilestone: Updates a flow milestone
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

// PutFlowsOutcome: Updates a flow outcome.  Asynchronous.  Notification topic: v2.flowoutcomes.{flowoutcomeId}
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
