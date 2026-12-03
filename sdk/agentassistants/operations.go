package agentassistants

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteAssistant: Delete an assistant.
func DeleteAssistant(
	ctx context.Context,
	c *client.Client,
	assistantId string,
) error {
	path := "/api/v2/assistants/{assistantId}"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAssistantQueue: Disassociate a queue from an assistant.
func DeleteAssistantQueue(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	queueId string,
) error {
	path := "/api/v2/assistants/{assistantId}/queues/{queueId}"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAssistantQueues: Disassociate the queues from an assistant for the given assistant ID and queue IDs.
func DeleteAssistantQueues(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	queueIds string,
) error {
	path := "/api/v2/assistants/{assistantId}/queues"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))

	query := url.Values{}
	if queueIds != "" {
		query.Set("queueIds", queueIds)
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAssistantsAgentchecklist: Delete an agent checklist
func DeleteAssistantsAgentchecklist(
	ctx context.Context,
	c *client.Client,
	agentChecklistId string,
) error {
	path := "/api/v2/assistants/agentchecklists/{agentChecklistId}"
	path = strings.ReplaceAll(path, "{"+"agentChecklistId"+"}", url.PathEscape(fmt.Sprint(agentChecklistId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetAssistant: Get an assistant.
func GetAssistant(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	expand string,
	languageVariation string,
	fallbackToPrimaryAssistant bool,
) (*Assistant, error) {
	path := "/api/v2/assistants/{assistantId}"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	if languageVariation != "" {
		query.Set("languageVariation", languageVariation)
	}
	query.Set("fallbackToPrimaryAssistant", fmt.Sprint(fallbackToPrimaryAssistant))
	var out *Assistant
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAssistantQueue: Get queue Information for an assistant.
func GetAssistantQueue(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	queueId string,
	expand string,
) (*AssistantQueue, error) {
	path := "/api/v2/assistants/{assistantId}/queues/{queueId}"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *AssistantQueue
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAssistantQueueUsersJob: Get job details.
func GetAssistantQueueUsersJob(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	queueId string,
	jobId string,
) (*AssistantQueueUsersJobsResponse, error) {
	path := "/api/v2/assistants/{assistantId}/queues/{queueId}/users/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AssistantQueueUsersJobsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAssistantQueues: Get all the queues associated with an assistant.
func GetAssistantQueues(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	before string,
	after string,
	pageSize string,
	expand string,
) (*AssistantQueueListing, error) {
	path := "/api/v2/assistants/{assistantId}/queues"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))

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
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *AssistantQueueListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAssistants: Get all assistants.
func GetAssistants(
	ctx context.Context,
	c *client.Client,
	before string,
	after string,
	limit string,
	pageSize string,
	name string,
	expand string,
) (*AssistantListing, error) {
	path := "/api/v2/assistants"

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
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *AssistantListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAssistantsAgentchecklist: Get an agent checklist
func GetAssistantsAgentchecklist(
	ctx context.Context,
	c *client.Client,
	agentChecklistId string,
) (*AgentChecklist, error) {
	path := "/api/v2/assistants/agentchecklists/{agentChecklistId}"
	path = strings.ReplaceAll(path, "{"+"agentChecklistId"+"}", url.PathEscape(fmt.Sprint(agentChecklistId)))

	query := url.Values{}
	var out *AgentChecklist
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAssistantsAgentchecklists: Get the list of agent checklists
func GetAssistantsAgentchecklists(
	ctx context.Context,
	c *client.Client,
	before string,
	after string,
	pageSize string,
	namePrefix string,
	language string,
	sortOrder string,
	sortBy string,
	agentChecklistIds []string,
) (*AgentChecklistListing, error) {
	path := "/api/v2/assistants/agentchecklists"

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
	if namePrefix != "" {
		query.Set("namePrefix", namePrefix)
	}
	if language != "" {
		query.Set("language", language)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range agentChecklistIds {
		if v != "" {
			query.Add("agentChecklistIds", v)
		}
	}
	var out *AgentChecklistListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAssistantsAgentchecklistsLanguages: Get the list of supported languages
func GetAssistantsAgentchecklistsLanguages(
	ctx context.Context,
	c *client.Client,
) (*EntityListing, error) {
	path := "/api/v2/assistants/agentchecklists/languages"

	query := url.Values{}
	var out *EntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAssistantsQueues: Get all queues assigned to any assistant.
func GetAssistantsQueues(
	ctx context.Context,
	c *client.Client,
	before string,
	after string,
	pageSize string,
	queueIds string,
	expand string,
) (*AssistantQueueListing, error) {
	path := "/api/v2/assistants/queues"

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
	if queueIds != "" {
		query.Set("queueIds", queueIds)
	}
	if expand != "" {
		query.Set("expand", expand)
	}
	var out *AssistantQueueListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchAssistant: Update an assistant.
func PatchAssistant(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	body *Assistant,
) (*Assistant, error) {
	path := "/api/v2/assistants/{assistantId}"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))

	query := url.Values{}
	var out *Assistant
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchAssistantQueues: Update Queues for an Assistant.
func PatchAssistantQueues(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	body []*AssistantQueue,
) (*AssistantQueueListing, error) {
	path := "/api/v2/assistants/{assistantId}/queues"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))

	query := url.Values{}
	var out *AssistantQueueListing
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAssistantQueueUsersBulkAdd: Bulk add users to assistant-queue (requires manual assignment mode).
func PostAssistantQueueUsersBulkAdd(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	queueId string,
	body *AssistantQueueUsersBulkAddRequest,
) (*BulkResponse, error) {
	path := "/api/v2/assistants/{assistantId}/queues/{queueId}/users/bulk/add"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	var out *BulkResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAssistantQueueUsersBulkRemove: Bulk remove users from assistant-queue (requires manual assignment mode).
func PostAssistantQueueUsersBulkRemove(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	queueId string,
	body *AssistantQueueUsersBulkRemoveRequest,
) (*BulkResponse, error) {
	path := "/api/v2/assistants/{assistantId}/queues/{queueId}/users/bulk/remove"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	var out *BulkResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAssistantQueueUsersJobs: Start a new job to assistant-queue.
func PostAssistantQueueUsersJobs(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	queueId string,
	body *AssistantQueueUsersJobsRequest,
) (*AssistantQueueUsersJobsResponse, error) {
	path := "/api/v2/assistants/{assistantId}/queues/{queueId}/users/jobs"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	var out *AssistantQueueUsersJobsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAssistantQueueUsersQuery: Query for users in the assistant-queue (requires manual assignment mode).
func PostAssistantQueueUsersQuery(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	queueId string,
	expand []string,
	body *AssistantQueueUsersQueryRequest,
) (*AssistantQueueUsersQueryResponse, error) {
	path := "/api/v2/assistants/{assistantId}/queues/{queueId}/users/query"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *AssistantQueueUsersQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAssistants: Create an Assistant.
func PostAssistants(
	ctx context.Context,
	c *client.Client,
	body *Assistant,
) (*Assistant, error) {
	path := "/api/v2/assistants"

	query := url.Values{}
	var out *Assistant
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAssistantsAgentchecklists: Create an agent checklist
func PostAssistantsAgentchecklists(
	ctx context.Context,
	c *client.Client,
	body *AgentChecklist,
) (*AgentChecklist, error) {
	path := "/api/v2/assistants/agentchecklists"

	query := url.Values{}
	var out *AgentChecklist
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutAssistantQueue: Create a queue assistant association.
func PutAssistantQueue(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	queueId string,
	body *AssistantQueue,
) (*AssistantQueue, error) {
	path := "/api/v2/assistants/{assistantId}/queues/{queueId}"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	var out *AssistantQueue
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutAssistantsAgentchecklist: Update an agent checklist
func PutAssistantsAgentchecklist(
	ctx context.Context,
	c *client.Client,
	agentChecklistId string,
	body *AgentChecklist,
) (*AgentChecklist, error) {
	path := "/api/v2/assistants/agentchecklists/{agentChecklistId}"
	path = strings.ReplaceAll(path, "{"+"agentChecklistId"+"}", url.PathEscape(fmt.Sprint(agentChecklistId)))

	query := url.Values{}
	var out *AgentChecklist
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
