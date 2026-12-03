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

// DeleteArchitectPrompt: Delete specified user prompt
func DeleteArchitectPrompt(
	ctx context.Context,
	c *client.Client,
	promptId string,
	allResources bool,
) error {
	path := "/api/v2/architect/prompts/{promptId}"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))

	query := url.Values{}
	query.Set("allResources", fmt.Sprint(allResources))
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

// DeleteFlowsDatatable: deletes a specific datatable by id
func DeleteFlowsDatatable(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	force bool,
) error {
	path := "/api/v2/flows/datatables/{datatableId}"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))

	query := url.Values{}
	query.Set("force", fmt.Sprint(force))
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteFlowsDatatableRow: Delete a row entry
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

// GetArchitectCapabilities: Get Architect capabilities such as actions, data types, flow types, functions, and languages
func GetArchitectCapabilities(
	ctx context.Context,
	c *client.Client,
	expand []string,
	language []string,
) (*Capabilities, error) {
	path := "/api/v2/architect/capabilities"

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	for _, v := range language {
		if v != "" {
			query.Add("language", v)
		}
	}
	var out *Capabilities
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectDependencytracking: Get Dependency Tracking objects that have a given display name
func GetArchitectDependencytracking(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	name string,
	objectType []string,
	consumedResources bool,
	consumingResources bool,
	consumedResourceType []string,
	consumingResourceType []string,
) (*DependencyObjectEntityListing, error) {
	path := "/api/v2/architect/dependencytracking"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range objectType {
		if v != "" {
			query.Add("objectType", v)
		}
	}
	query.Set("consumedResources", fmt.Sprint(consumedResources))
	query.Set("consumingResources", fmt.Sprint(consumingResources))
	for _, v := range consumedResourceType {
		if v != "" {
			query.Add("consumedResourceType", v)
		}
	}
	for _, v := range consumingResourceType {
		if v != "" {
			query.Add("consumingResourceType", v)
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

// GetArchitectDependencytrackingConsumedresources: Get resources that are consumed by a given Dependency Tracking object
func GetArchitectDependencytrackingConsumedresources(
	ctx context.Context,
	c *client.Client,
	id string,
	version string,
	objectType string,
	resourceType []string,
	pageNumber int,
	pageSize int,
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
	for _, v := range resourceType {
		if v != "" {
			query.Add("resourceType", v)
		}
	}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *ConsumedResourcesEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectDependencytrackingConsumingresources: Get resources that consume a given Dependency Tracking object
func GetArchitectDependencytrackingConsumingresources(
	ctx context.Context,
	c *client.Client,
	id string,
	objectType string,
	resourceType []string,
	version string,
	pageNumber int,
	pageSize int,
	flowFilter string,
) (*ConsumingResourcesEntityListing, error) {
	path := "/api/v2/architect/dependencytracking/consumingresources"

	query := url.Values{}
	if id != "" {
		query.Set("id", id)
	}
	if objectType != "" {
		query.Set("objectType", objectType)
	}
	for _, v := range resourceType {
		if v != "" {
			query.Add("resourceType", v)
		}
	}
	if version != "" {
		query.Set("version", version)
	}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if flowFilter != "" {
		query.Set("flowFilter", flowFilter)
	}
	var out *ConsumingResourcesEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectDependencytrackingDeletedresourceconsumers: Get Dependency Tracking objects that consume deleted resources
func GetArchitectDependencytrackingDeletedresourceconsumers(
	ctx context.Context,
	c *client.Client,
	name string,
	objectType []string,
	flowFilter string,
	consumedResources bool,
	consumedResourceType []string,
	pageNumber int,
	pageSize int,
) (*DependencyObjectEntityListing, error) {
	path := "/api/v2/architect/dependencytracking/deletedresourceconsumers"

	query := url.Values{}
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range objectType {
		if v != "" {
			query.Add("objectType", v)
		}
	}
	if flowFilter != "" {
		query.Set("flowFilter", flowFilter)
	}
	query.Set("consumedResources", fmt.Sprint(consumedResources))
	for _, v := range consumedResourceType {
		if v != "" {
			query.Add("consumedResourceType", v)
		}
	}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *DependencyObjectEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectDependencytrackingObject: Get a Dependency Tracking object
func GetArchitectDependencytrackingObject(
	ctx context.Context,
	c *client.Client,
	id string,
	version string,
	objectType string,
	consumedResources bool,
	consumingResources bool,
	consumedResourceType []string,
	consumingResourceType []string,
	consumedResourceRequest bool,
) (*DependencyObject, error) {
	path := "/api/v2/architect/dependencytracking/object"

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
	query.Set("consumedResources", fmt.Sprint(consumedResources))
	query.Set("consumingResources", fmt.Sprint(consumingResources))
	for _, v := range consumedResourceType {
		if v != "" {
			query.Add("consumedResourceType", v)
		}
	}
	for _, v := range consumingResourceType {
		if v != "" {
			query.Add("consumingResourceType", v)
		}
	}
	query.Set("consumedResourceRequest", fmt.Sprint(consumedResourceRequest))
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

// GetArchitectDependencytrackingTypes: Get Dependency Tracking types.
func GetArchitectDependencytrackingTypes(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
) (*DependencyTypeEntityListing, error) {
	path := "/api/v2/architect/dependencytracking/types"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *DependencyTypeEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectDependencytrackingUpdatedresourceconsumers: Get Dependency Tracking objects that depend on updated resources
func GetArchitectDependencytrackingUpdatedresourceconsumers(
	ctx context.Context,
	c *client.Client,
	name string,
	objectType []string,
	consumedResources bool,
	consumedResourceType []string,
	pageNumber int,
	pageSize int,
) (*DependencyObjectEntityListing, error) {
	path := "/api/v2/architect/dependencytracking/updatedresourceconsumers"

	query := url.Values{}
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range objectType {
		if v != "" {
			query.Add("objectType", v)
		}
	}
	query.Set("consumedResources", fmt.Sprint(consumedResources))
	for _, v := range consumedResourceType {
		if v != "" {
			query.Add("consumedResourceType", v)
		}
	}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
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

// GetArchitectEmergencygroups: Get a list of emergency groups.
func GetArchitectEmergencygroups(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	name string,
) (*EmergencyGroupListing, error) {
	path := "/api/v2/architect/emergencygroups"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if name != "" {
		query.Set("name", name)
	}
	var out *EmergencyGroupListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectEmergencygroupsDivisionviews: Get a pageable list of basic emergency group objects filterable by query parameters.
func GetArchitectEmergencygroupsDivisionviews(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	id []string,
	name string,
	divisionId []string,
) (*EmergencyGroupDivisionViewEntityListing, error) {
	path := "/api/v2/architect/emergencygroups/divisionviews"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	var out *EmergencyGroupDivisionViewEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectGrammar: Get a grammar
func GetArchitectGrammar(
	ctx context.Context,
	c *client.Client,
	grammarId string,
	includeFileUrls bool,
) (*Grammar, error) {
	path := "/api/v2/architect/grammars/{grammarId}"
	path = strings.ReplaceAll(path, "{"+"grammarId"+"}", url.PathEscape(fmt.Sprint(grammarId)))

	query := url.Values{}
	query.Set("includeFileUrls", fmt.Sprint(includeFileUrls))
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

// GetArchitectGrammars: Get a pageable list of grammars, filtered by query parameters
func GetArchitectGrammars(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	id []string,
	name string,
	description string,
	nameOrDescription string,
	includeFileUrls bool,
) (*GrammarListing, error) {
	path := "/api/v2/architect/grammars"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if name != "" {
		query.Set("name", name)
	}
	if description != "" {
		query.Set("description", description)
	}
	if nameOrDescription != "" {
		query.Set("nameOrDescription", nameOrDescription)
	}
	query.Set("includeFileUrls", fmt.Sprint(includeFileUrls))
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

// GetArchitectIvrs: Get IVR configs.
func GetArchitectIvrs(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	name string,
	dnis string,
	scheduleGroup string,
	expand []string,
) (*IVREntityListing, error) {
	path := "/api/v2/architect/ivrs"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if name != "" {
		query.Set("name", name)
	}
	if dnis != "" {
		query.Set("dnis", dnis)
	}
	if scheduleGroup != "" {
		query.Set("scheduleGroup", scheduleGroup)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *IVREntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectIvrsDivisionviews: Get a pageable list of basic ivr configuration information objects filterable by query parameters.
func GetArchitectIvrsDivisionviews(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	id []string,
	name string,
	divisionId []string,
) (*IVRDivisionViewEntityListing, error) {
	path := "/api/v2/architect/ivrs/divisionviews"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	var out *IVRDivisionViewEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectPrompt: Get specified user prompt
func GetArchitectPrompt(
	ctx context.Context,
	c *client.Client,
	promptId string,
	includeMediaUris bool,
	includeResources bool,
	language []string,
) (*Prompt, error) {
	path := "/api/v2/architect/prompts/{promptId}"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))

	query := url.Values{}
	query.Set("includeMediaUris", fmt.Sprint(includeMediaUris))
	query.Set("includeResources", fmt.Sprint(includeResources))
	for _, v := range language {
		if v != "" {
			query.Add("language", v)
		}
	}
	var out *Prompt
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectPromptHistoryHistoryId: Get generated prompt history
func GetArchitectPromptHistoryHistoryId(
	ctx context.Context,
	c *client.Client,
	promptId string,
	historyId string,
	pageNumber int,
	pageSize int,
	sortOrder string,
	sortBy string,
	action []string,
) (*HistoryListing, error) {
	path := "/api/v2/architect/prompts/{promptId}/history/{historyId}"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))
	path = strings.ReplaceAll(path, "{"+"historyId"+"}", url.PathEscape(fmt.Sprint(historyId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range action {
		if v != "" {
			query.Add("action", v)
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

// GetArchitectPromptResources: Get a pageable list of user prompt resources
func GetArchitectPromptResources(
	ctx context.Context,
	c *client.Client,
	promptId string,
	pageNumber int,
	pageSize int,
) (*PromptAssetEntityListing, error) {
	path := "/api/v2/architect/prompts/{promptId}/resources"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *PromptAssetEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectPrompts: Get a pageable list of user prompts
func GetArchitectPrompts(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	name []string,
	description string,
	nameOrDescription string,
	sortBy string,
	sortOrder string,
	includeMediaUris bool,
	includeResources bool,
	language []string,
	divisionId []string,
) (*PromptEntityListing, error) {
	path := "/api/v2/architect/prompts"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	for _, v := range name {
		if v != "" {
			query.Add("name", v)
		}
	}
	if description != "" {
		query.Set("description", description)
	}
	if nameOrDescription != "" {
		query.Set("nameOrDescription", nameOrDescription)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	query.Set("includeMediaUris", fmt.Sprint(includeMediaUris))
	query.Set("includeResources", fmt.Sprint(includeResources))
	for _, v := range language {
		if v != "" {
			query.Add("language", v)
		}
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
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

// GetArchitectSchedulegroups: Get a list of schedule groups.
func GetArchitectSchedulegroups(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	name string,
	scheduleIds string,
	divisionId []string,
) (*ScheduleGroupEntityListing, error) {
	path := "/api/v2/architect/schedulegroups"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if name != "" {
		query.Set("name", name)
	}
	if scheduleIds != "" {
		query.Set("scheduleIds", scheduleIds)
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	var out *ScheduleGroupEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectSchedulegroupsDivisionviews: Get a pageable list of basic schedule group configuration information objects filterable by query parameters.
func GetArchitectSchedulegroupsDivisionviews(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	id []string,
	name string,
	divisionId []string,
) (*ScheduleGroupDivisionViewEntityListing, error) {
	path := "/api/v2/architect/schedulegroups/divisionviews"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	var out *ScheduleGroupDivisionViewEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectSchedules: Get a list of schedules.
func GetArchitectSchedules(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	name string,
	divisionId []string,
) (*ScheduleEntityListing, error) {
	path := "/api/v2/architect/schedules"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	var out *ScheduleEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectSchedulesDivisionviews: Get a pageable list of basic schedule configuration information objects filterable by query parameters.
func GetArchitectSchedulesDivisionviews(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	id []string,
	name string,
	divisionId []string,
) (*ScheduleDivisionViewEntityListing, error) {
	path := "/api/v2/architect/schedules/divisionviews"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	var out *ScheduleDivisionViewEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectSystemprompt: Get a system prompt
func GetArchitectSystemprompt(
	ctx context.Context,
	c *client.Client,
	promptId string,
	includeMediaUris bool,
	includeResources bool,
	language []string,
) (*SystemPrompt, error) {
	path := "/api/v2/architect/systemprompts/{promptId}"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))

	query := url.Values{}
	query.Set("includeMediaUris", fmt.Sprint(includeMediaUris))
	query.Set("includeResources", fmt.Sprint(includeResources))
	for _, v := range language {
		if v != "" {
			query.Add("language", v)
		}
	}
	var out *SystemPrompt
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectSystempromptHistoryHistoryId: Get generated prompt history
func GetArchitectSystempromptHistoryHistoryId(
	ctx context.Context,
	c *client.Client,
	promptId string,
	historyId string,
	pageNumber int,
	pageSize int,
	sortOrder string,
	sortBy string,
	action []string,
) (*HistoryListing, error) {
	path := "/api/v2/architect/systemprompts/{promptId}/history/{historyId}"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))
	path = strings.ReplaceAll(path, "{"+"historyId"+"}", url.PathEscape(fmt.Sprint(historyId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range action {
		if v != "" {
			query.Add("action", v)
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

// GetArchitectSystempromptResources: Get system prompt resources.
func GetArchitectSystempromptResources(
	ctx context.Context,
	c *client.Client,
	promptId string,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
) (*SystemPromptAssetEntityListing, error) {
	path := "/api/v2/architect/systemprompts/{promptId}/resources"
	path = strings.ReplaceAll(path, "{"+"promptId"+"}", url.PathEscape(fmt.Sprint(promptId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *SystemPromptAssetEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetArchitectSystemprompts: Get System Prompts
func GetArchitectSystemprompts(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	name string,
	description string,
	nameOrDescription string,
	includeMediaUris bool,
	includeResources bool,
	language []string,
) (*SystemPromptEntityListing, error) {
	path := "/api/v2/architect/systemprompts"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if name != "" {
		query.Set("name", name)
	}
	if description != "" {
		query.Set("description", description)
	}
	if nameOrDescription != "" {
		query.Set("nameOrDescription", nameOrDescription)
	}
	query.Set("includeMediaUris", fmt.Sprint(includeMediaUris))
	query.Set("includeResources", fmt.Sprint(includeResources))
	for _, v := range language {
		if v != "" {
			query.Add("language", v)
		}
	}
	var out *SystemPromptEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlow: Get flow
func GetFlow(
	ctx context.Context,
	c *client.Client,
	flowId string,
	deleted bool,
) (*Flow, error) {
	path := "/api/v2/flows/{flowId}"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))

	query := url.Values{}
	query.Set("deleted", fmt.Sprint(deleted))
	var out *Flow
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowHistoryHistoryId: Get generated flow history
func GetFlowHistoryHistoryId(
	ctx context.Context,
	c *client.Client,
	flowId string,
	historyId string,
	pageNumber int,
	pageSize int,
	sortOrder string,
	sortBy string,
	action []string,
) (*HistoryListing, error) {
	path := "/api/v2/flows/{flowId}/history/{historyId}"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))
	path = strings.ReplaceAll(path, "{"+"historyId"+"}", url.PathEscape(fmt.Sprint(historyId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range action {
		if v != "" {
			query.Add("action", v)
		}
	}
	var out *HistoryListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowInstancesSettingsLoglevels: Retrieves the log level for a flow by flow id.
func GetFlowInstancesSettingsLoglevels(
	ctx context.Context,
	c *client.Client,
	flowId string,
	expand []string,
) (*FlowSettingsResponse, error) {
	path := "/api/v2/flows/{flowId}/instances/settings/loglevels"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *FlowSettingsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowLatestconfiguration: Get the latest configuration for flow
func GetFlowLatestconfiguration(
	ctx context.Context,
	c *client.Client,
	flowId string,
	deleted bool,
) (map[string]any, error) {
	path := "/api/v2/flows/{flowId}/latestconfiguration"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))

	query := url.Values{}
	query.Set("deleted", fmt.Sprint(deleted))
	var out map[string]any
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowVersion: Get flow version
func GetFlowVersion(
	ctx context.Context,
	c *client.Client,
	flowId string,
	versionId string,
	deleted string,
) (*FlowVersion, error) {
	path := "/api/v2/flows/{flowId}/versions/{versionId}"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	if deleted != "" {
		query.Set("deleted", deleted)
	}
	var out *FlowVersion
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowVersionConfiguration: Get flow version configuration
func GetFlowVersionConfiguration(
	ctx context.Context,
	c *client.Client,
	flowId string,
	versionId string,
	deleted string,
) (map[string]any, error) {
	path := "/api/v2/flows/{flowId}/versions/{versionId}/configuration"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	if deleted != "" {
		query.Set("deleted", deleted)
	}
	var out map[string]any
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowVersionHealth: Get overall health scores for all intents present in the NLU domain version associated with the bot flow version.
func GetFlowVersionHealth(
	ctx context.Context,
	c *client.Client,
	flowId string,
	versionId string,
	language string,
) (*FlowHealth, error) {
	path := "/api/v2/flows/{flowId}/versions/{versionId}/health"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	if language != "" {
		query.Set("language", language)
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

// GetFlowVersions: Get flow version list
func GetFlowVersions(
	ctx context.Context,
	c *client.Client,
	flowId string,
	pageNumber int,
	pageSize int,
	deleted bool,
) (*FlowVersionEntityListing, error) {
	path := "/api/v2/flows/{flowId}/versions"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("deleted", fmt.Sprint(deleted))
	var out *FlowVersionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlows: Get a pageable list of flows, filtered by query parameters
func GetFlows(
	ctx context.Context,
	c *client.Client,
	pType []string,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	id []string,
	name string,
	description string,
	nameOrDescription string,
	publishVersionId string,
	editableBy string,
	lockedBy string,
	lockedByClientId string,
	secure string,
	deleted bool,
	includeSchemas bool,
	virtualAgentEnabled bool,
	publishedAfter string,
	publishedBefore string,
	divisionId []string,
) (*FlowEntityListing, error) {
	path := "/api/v2/flows"

	query := url.Values{}
	for _, v := range pType {
		if v != "" {
			query.Add("type", v)
		}
	}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if name != "" {
		query.Set("name", name)
	}
	if description != "" {
		query.Set("description", description)
	}
	if nameOrDescription != "" {
		query.Set("nameOrDescription", nameOrDescription)
	}
	if publishVersionId != "" {
		query.Set("publishVersionId", publishVersionId)
	}
	if editableBy != "" {
		query.Set("editableBy", editableBy)
	}
	if lockedBy != "" {
		query.Set("lockedBy", lockedBy)
	}
	if lockedByClientId != "" {
		query.Set("lockedByClientId", lockedByClientId)
	}
	if secure != "" {
		query.Set("secure", secure)
	}
	query.Set("deleted", fmt.Sprint(deleted))
	query.Set("includeSchemas", fmt.Sprint(includeSchemas))
	query.Set("virtualAgentEnabled", fmt.Sprint(virtualAgentEnabled))
	if publishedAfter != "" {
		query.Set("publishedAfter", publishedAfter)
	}
	if publishedBefore != "" {
		query.Set("publishedBefore", publishedBefore)
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	var out *FlowEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsDatatable: Returns a specific datatable by id
func GetFlowsDatatable(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	expand string,
) (*DataTable, error) {
	path := "/api/v2/flows/datatables/{datatableId}"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *DataTable
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsDatatableExportJob: Returns the state information about an export job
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

// GetFlowsDatatableImportJob: Returns the state information about an import job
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

// GetFlowsDatatableImportJobs: Get all recent import jobs
func GetFlowsDatatableImportJobs(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	pageNumber int,
	pageSize int,
) (*DataTableImportEntityListing, error) {
	path := "/api/v2/flows/datatables/{datatableId}/import/jobs"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *DataTableImportEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsDatatableRow: Returns a specific row for the datatable
func GetFlowsDatatableRow(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	rowId string,
	showbrief bool,
) (map[string]any, error) {
	path := "/api/v2/flows/datatables/{datatableId}/rows/{rowId}"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))
	path = strings.ReplaceAll(path, "{"+"rowId"+"}", url.PathEscape(fmt.Sprint(rowId)))

	query := url.Values{}
	query.Set("showbrief", fmt.Sprint(showbrief))
	var out map[string]any
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsDatatableRows: Returns the rows for the datatable with the given id
func GetFlowsDatatableRows(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	pageNumber int,
	pageSize int,
	showbrief bool,
	sortOrder string,
) (*DataTableRowEntityListing, error) {
	path := "/api/v2/flows/datatables/{datatableId}/rows"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("showbrief", fmt.Sprint(showbrief))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *DataTableRowEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsDatatables: Retrieve a list of datatables for the org
func GetFlowsDatatables(
	ctx context.Context,
	c *client.Client,
	expand string,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	divisionId []string,
	name string,
) (*DataTablesDomainEntityListing, error) {
	path := "/api/v2/flows/datatables"

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	if name != "" {
		query.Set("name", name)
	}
	var out *DataTablesDomainEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsDatatablesDivisionview: Returns a specific datatable by id
func GetFlowsDatatablesDivisionview(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	expand string,
) (*DataTable, error) {
	path := "/api/v2/flows/datatables/divisionviews/{datatableId}"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *DataTable
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsDatatablesDivisionviews: Retrieve a list of datatables for the org
func GetFlowsDatatablesDivisionviews(
	ctx context.Context,
	c *client.Client,
	expand string,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	divisionId []string,
	name string,
) (*DataTablesDomainEntityListing, error) {
	path := "/api/v2/flows/datatables/divisionviews"

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	if name != "" {
		query.Set("name", name)
	}
	var out *DataTablesDomainEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsDivisionviews: Get a pageable list of basic flow information objects filterable by query parameters.
func GetFlowsDivisionviews(
	ctx context.Context,
	c *client.Client,
	pType []string,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	id []string,
	name string,
	publishVersionId string,
	publishedAfter string,
	publishedBefore string,
	divisionId []string,
	includeSchemas bool,
) (*FlowDivisionViewEntityListing, error) {
	path := "/api/v2/flows/divisionviews"

	query := url.Values{}
	for _, v := range pType {
		if v != "" {
			query.Add("type", v)
		}
	}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if name != "" {
		query.Set("name", name)
	}
	if publishVersionId != "" {
		query.Set("publishVersionId", publishVersionId)
	}
	if publishedAfter != "" {
		query.Set("publishedAfter", publishedAfter)
	}
	if publishedBefore != "" {
		query.Set("publishedBefore", publishedBefore)
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	query.Set("includeSchemas", fmt.Sprint(includeSchemas))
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

// GetFlowsExportJob: Fetch Architect Export Job Status
func GetFlowsExportJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
	expand []string,
) (*ArchitectExportJobStateResponse, error) {
	path := "/api/v2/flows/export/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *ArchitectExportJobStateResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsInstance: Start a process (job) to prepare a download of a singular flow execution data instance by Id
func GetFlowsInstance(
	ctx context.Context,
	c *client.Client,
	instanceId string,
	expand string,
) (*GetFlowExecutionDataJobResult, error) {
	path := "/api/v2/flows/instances/{instanceId}"
	path = strings.ReplaceAll(path, "{"+"instanceId"+"}", url.PathEscape(fmt.Sprint(instanceId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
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

// GetFlowsInstancesQuerycapabilities: Retrieve a list of capabilities that the org can use to query for execution data
func GetFlowsInstancesQuerycapabilities(
	ctx context.Context,
	c *client.Client,
	expand string,
) (*FlowsQueryCriteriaResponse, error) {
	path := "/api/v2/flows/instances/querycapabilities"

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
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

// GetFlowsInstancesSettingsLoglevels: Retrieve a list of LogLevels for the organization.
func GetFlowsInstancesSettingsLoglevels(
	ctx context.Context,
	c *client.Client,
	expand []string,
	pageNumber int,
	pageSize int,
) (*FlowSettingsResponseEntityListing, error) {
	path := "/api/v2/flows/instances/settings/loglevels"

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *FlowSettingsResponseEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsInstancesSettingsLoglevelsCharacteristics: Gets the available flow log level characteristics for this organization.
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

// GetFlowsInstancesSettingsLoglevelsDefault: Returns the flow default log level.
func GetFlowsInstancesSettingsLoglevelsDefault(
	ctx context.Context,
	c *client.Client,
	expand []string,
) (*FlowSettingsResponse, error) {
	path := "/api/v2/flows/instances/settings/loglevels/default"

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *FlowSettingsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsJob: Fetch Architect Job Status
func GetFlowsJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
	expand []string,
) (*ArchitectJobStateResponse, error) {
	path := "/api/v2/flows/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *ArchitectJobStateResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsLookup: Look up flows by ID
func GetFlowsLookup(
	ctx context.Context,
	c *client.Client,
	id []string,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
) (*FlowEntityListing, error) {
	path := "/api/v2/flows/lookup"

	query := url.Values{}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *FlowEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsMilestone: Get a flow milestone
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

// GetFlowsMilestones: Get a pageable list of flow milestones, filtered by query parameters
func GetFlowsMilestones(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	id []string,
	name string,
	description string,
	nameOrDescription string,
	divisionId []string,
) (*FlowMilestoneListing, error) {
	path := "/api/v2/flows/milestones"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if name != "" {
		query.Set("name", name)
	}
	if description != "" {
		query.Set("description", description)
	}
	if nameOrDescription != "" {
		query.Set("nameOrDescription", nameOrDescription)
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	var out *FlowMilestoneListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsMilestonesDivisionviews: Get a pageable list of basic flow milestone information objects filterable by query parameters.
func GetFlowsMilestonesDivisionviews(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	id []string,
	name string,
	divisionId []string,
) (*FlowMilestoneDivisionViewEntityListing, error) {
	path := "/api/v2/flows/milestones/divisionviews"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	var out *FlowMilestoneDivisionViewEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsOutcome: Get a flow outcome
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

// GetFlowsOutcomes: Get a pageable list of flow outcomes, filtered by query parameters
func GetFlowsOutcomes(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	id []string,
	name string,
	description string,
	nameOrDescription string,
	divisionId []string,
) (*FlowOutcomeListing, error) {
	path := "/api/v2/flows/outcomes"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if name != "" {
		query.Set("name", name)
	}
	if description != "" {
		query.Set("description", description)
	}
	if nameOrDescription != "" {
		query.Set("nameOrDescription", nameOrDescription)
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	var out *FlowOutcomeListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsOutcomesDivisionviews: Get a pageable list of basic flow outcome information objects filterable by query parameters.
func GetFlowsOutcomesDivisionviews(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	sortBy string,
	sortOrder string,
	id []string,
	name string,
	divisionId []string,
) (*FlowOutcomeDivisionViewEntityListing, error) {
	path := "/api/v2/flows/outcomes/divisionviews"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	for _, v := range id {
		if v != "" {
			query.Add("id", v)
		}
	}
	if name != "" {
		query.Set("name", name)
	}
	for _, v := range divisionId {
		if v != "" {
			query.Add("divisionId", v)
		}
	}
	var out *FlowOutcomeDivisionViewEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetFlowsValidateJob: Fetch Architect Validate Job Status
func GetFlowsValidateJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
	expand []string,
) (*ArchitectValidateJobStateResponse, error) {
	path := "/api/v2/flows/validate/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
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

// PostFlowInstancesSettingsLoglevels: Set the logLevel for a particular flow id
func PostFlowInstancesSettingsLoglevels(
	ctx context.Context,
	c *client.Client,
	flowId string,
	expand []string,
	body *FlowLogLevelRequest,
) (*FlowSettingsResponse, error) {
	path := "/api/v2/flows/{flowId}/instances/settings/loglevels"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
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
	body map[string]any,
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

// PostFlows: Create flow
func PostFlows(
	ctx context.Context,
	c *client.Client,
	language string,
	body *Flow,
) (*Flow, error) {
	path := "/api/v2/flows"

	query := url.Values{}
	if language != "" {
		query.Set("language", language)
	}
	var out *Flow
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostFlowsActionsCheckin: Check-in flow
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

// PostFlowsActionsPublish: Publish flow
func PostFlowsActionsPublish(
	ctx context.Context,
	c *client.Client,
	flow string,
	version string,
) (*Operation, error) {
	path := "/api/v2/flows/actions/publish"

	query := url.Values{}
	if flow != "" {
		query.Set("flow", flow)
	}
	if version != "" {
		query.Set("version", version)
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
func PostFlowsDatatableRows(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	body map[string]any,
) (map[string]any, error) {
	path := "/api/v2/flows/datatables/{datatableId}/rows"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))

	query := url.Values{}
	var out map[string]any
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostFlowsDatatables: Create a new datatable with the specified json-schema definition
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

// PostFlowsInstancesJobs: Start a process (job) that will prepare a list of execution data IDs for download.
func PostFlowsInstancesJobs(
	ctx context.Context,
	c *client.Client,
	expand string,
	body *ExecutionDataRequest,
) (*GetFlowExecutionDataJobResult, error) {
	path := "/api/v2/flows/instances/jobs"

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *GetFlowExecutionDataJobResult
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostFlowsInstancesQuery: Query the database of existing flow histories to look for particular flow criteria
func PostFlowsInstancesQuery(
	ctx context.Context,
	c *client.Client,
	indexOnly bool,
	pageSize int,
	body *CriteriaQuery,
) (*FlowResultEntityListing, error) {
	path := "/api/v2/flows/instances/query"

	query := url.Values{}
	query.Set("indexOnly", fmt.Sprint(indexOnly))
	query.Set("pageSize", fmt.Sprint(pageSize))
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

// PutFlowInstancesSettingsLoglevels: Edit the logLevel for a particular flow id
func PutFlowInstancesSettingsLoglevels(
	ctx context.Context,
	c *client.Client,
	flowId string,
	expand []string,
	body *FlowLogLevelRequest,
) (*FlowSettingsResponse, error) {
	path := "/api/v2/flows/{flowId}/instances/settings/loglevels"
	path = strings.ReplaceAll(path, "{"+"flowId"+"}", url.PathEscape(fmt.Sprint(flowId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *FlowSettingsResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutFlowsDatatable: Updates a specific datatable by id
func PutFlowsDatatable(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	expand string,
	body *DataTable,
) (*DataTable, error) {
	path := "/api/v2/flows/datatables/{datatableId}"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *DataTable
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutFlowsDatatableRow: Update a row entry
func PutFlowsDatatableRow(
	ctx context.Context,
	c *client.Client,
	datatableId string,
	rowId string,
	body map[string]any,
) (map[string]any, error) {
	path := "/api/v2/flows/datatables/{datatableId}/rows/{rowId}"
	path = strings.ReplaceAll(path, "{"+"datatableId"+"}", url.PathEscape(fmt.Sprint(datatableId)))
	path = strings.ReplaceAll(path, "{"+"rowId"+"}", url.PathEscape(fmt.Sprint(rowId)))

	query := url.Values{}
	var out map[string]any
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutFlowsInstancesSettingsLoglevelsDefault: Edit the flow default log level.
func PutFlowsInstancesSettingsLoglevelsDefault(
	ctx context.Context,
	c *client.Client,
	expand []string,
	body *FlowLogLevelRequest,
) (*FlowSettingsResponse, error) {
	path := "/api/v2/flows/instances/settings/loglevels/default"

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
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

// PutFlowsOutcome: Updates a flow outcome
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
