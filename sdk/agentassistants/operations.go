package agentassistants

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteAssistant calls the DELETE /api/v2/assistants/{assistantId} endpoint.
// Delete an assistant.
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

// DeleteAssistantQueue calls the DELETE /api/v2/assistants/{assistantId}/queues/{queueId} endpoint.
// Disassociate a queue from an assistant.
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

type DeleteAssistantQueuesOptions struct {
	QueueIds *string
}

// DeleteAssistantQueues calls the DELETE /api/v2/assistants/{assistantId}/queues endpoint.
// Disassociate the queues from an assistant for the given assistant ID and queue IDs.
func DeleteAssistantQueues(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	opts *DeleteAssistantQueuesOptions,
) error {
	path := "/api/v2/assistants/{assistantId}/queues"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))

	query := url.Values{}
	if opts != nil {
		if opts.QueueIds != nil {
			query.Set("queueIds", *opts.QueueIds)
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAssistantsAgentchecklist calls the DELETE /api/v2/assistants/agentchecklists/{agentChecklistId} endpoint.
// Delete an agent checklist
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

type GetAssistantOptions struct {
	Expand                     *string
	LanguageVariation          *string
	FallbackToPrimaryAssistant *bool
}

// GetAssistant calls the GET /api/v2/assistants/{assistantId} endpoint.
// Get an assistant.
func GetAssistant(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	opts *GetAssistantOptions,
) (*Assistant, error) {
	path := "/api/v2/assistants/{assistantId}"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.LanguageVariation != nil {
			query.Set("languageVariation", *opts.LanguageVariation)
		}
		if opts.FallbackToPrimaryAssistant != nil {
			query.Set("fallbackToPrimaryAssistant", fmt.Sprint(*opts.FallbackToPrimaryAssistant))
		}
	}
	var out *Assistant
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetAssistantQueueOptions struct {
	Expand *string
}

// GetAssistantQueue calls the GET /api/v2/assistants/{assistantId}/queues/{queueId} endpoint.
// Get queue Information for an assistant.
func GetAssistantQueue(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	queueId string,
	opts *GetAssistantQueueOptions,
) (*AssistantQueue, error) {
	path := "/api/v2/assistants/{assistantId}/queues/{queueId}"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *AssistantQueue
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAssistantQueueUsersJob calls the GET /api/v2/assistants/{assistantId}/queues/{queueId}/users/jobs/{jobId} endpoint.
// Get job details.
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

type GetAssistantQueuesOptions struct {
	Before   *string
	After    *string
	PageSize *string
	Expand   *string
}

// GetAssistantQueues calls the GET /api/v2/assistants/{assistantId}/queues endpoint.
// Get all the queues associated with an assistant.
func GetAssistantQueues(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	opts *GetAssistantQueuesOptions,
) (*AssistantQueueListing, error) {
	path := "/api/v2/assistants/{assistantId}/queues"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))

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
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *AssistantQueueListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetAssistantsOptions struct {
	Before   *string
	After    *string
	Limit    *string
	PageSize *string
	Name     *string
	Expand   *string
}

// GetAssistants calls the GET /api/v2/assistants endpoint.
// Get all assistants.
func GetAssistants(
	ctx context.Context,
	c *client.Client,
	opts *GetAssistantsOptions,
) (*AssistantListing, error) {
	path := "/api/v2/assistants"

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
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *AssistantListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAssistantsAgentchecklist calls the GET /api/v2/assistants/agentchecklists/{agentChecklistId} endpoint.
// Get an agent checklist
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

type GetAssistantsAgentchecklistsOptions struct {
	Before            *string
	After             *string
	PageSize          *string
	NamePrefix        *string
	Language          *string
	SortOrder         *string
	SortBy            *string
	AgentChecklistIds []string
}

// GetAssistantsAgentchecklists calls the GET /api/v2/assistants/agentchecklists endpoint.
// Get the list of agent checklists
func GetAssistantsAgentchecklists(
	ctx context.Context,
	c *client.Client,
	opts *GetAssistantsAgentchecklistsOptions,
) (*AgentChecklistListing, error) {
	path := "/api/v2/assistants/agentchecklists"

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
		if opts.NamePrefix != nil {
			query.Set("namePrefix", *opts.NamePrefix)
		}
		if opts.Language != nil {
			query.Set("language", *opts.Language)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		for _, v := range opts.AgentChecklistIds {
			if v != "" {
				query.Add("agentChecklistIds", v)
			}
		}
	}
	var out *AgentChecklistListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAssistantsAgentchecklistsLanguages calls the GET /api/v2/assistants/agentchecklists/languages endpoint.
// Get the list of supported languages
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

type GetAssistantsQueuesOptions struct {
	Before   *string
	After    *string
	PageSize *string
	QueueIds *string
	Expand   *string
}

// GetAssistantsQueues calls the GET /api/v2/assistants/queues endpoint.
// Get all queues assigned to any assistant.
func GetAssistantsQueues(
	ctx context.Context,
	c *client.Client,
	opts *GetAssistantsQueuesOptions,
) (*AssistantQueueListing, error) {
	path := "/api/v2/assistants/queues"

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
		if opts.QueueIds != nil {
			query.Set("queueIds", *opts.QueueIds)
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *AssistantQueueListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchAssistant calls the PATCH /api/v2/assistants/{assistantId} endpoint.
// Update an assistant.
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

// PatchAssistantQueues calls the PATCH /api/v2/assistants/{assistantId}/queues endpoint.
// Update Queues for an Assistant.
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

// PostAssistantQueueUsersBulkAdd calls the POST /api/v2/assistants/{assistantId}/queues/{queueId}/users/bulk/add endpoint.
// Bulk add users to assistant-queue (requires manual assignment mode).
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

// PostAssistantQueueUsersBulkRemove calls the POST /api/v2/assistants/{assistantId}/queues/{queueId}/users/bulk/remove endpoint.
// Bulk remove users from assistant-queue (requires manual assignment mode).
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

// PostAssistantQueueUsersJobs calls the POST /api/v2/assistants/{assistantId}/queues/{queueId}/users/jobs endpoint.
// Start a new job to assistant-queue.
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

type PostAssistantQueueUsersQueryOptions struct {
	Expand []string
}

// PostAssistantQueueUsersQuery calls the POST /api/v2/assistants/{assistantId}/queues/{queueId}/users/query endpoint.
// Query for users in the assistant-queue (requires manual assignment mode).
func PostAssistantQueueUsersQuery(
	ctx context.Context,
	c *client.Client,
	assistantId string,
	queueId string,
	body *AssistantQueueUsersQueryRequest,
	opts *PostAssistantQueueUsersQueryOptions,
) (*AssistantQueueUsersQueryResponse, error) {
	path := "/api/v2/assistants/{assistantId}/queues/{queueId}/users/query"
	path = strings.ReplaceAll(path, "{"+"assistantId"+"}", url.PathEscape(fmt.Sprint(assistantId)))
	path = strings.ReplaceAll(path, "{"+"queueId"+"}", url.PathEscape(fmt.Sprint(queueId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *AssistantQueueUsersQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAssistants calls the POST /api/v2/assistants endpoint.
// Create an Assistant.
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

// PostAssistantsAgentchecklists calls the POST /api/v2/assistants/agentchecklists endpoint.
// Create an agent checklist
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

// PutAssistantQueue calls the PUT /api/v2/assistants/{assistantId}/queues/{queueId} endpoint.
// Create a queue assistant association.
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

// PutAssistantsAgentchecklist calls the PUT /api/v2/assistants/agentchecklists/{agentChecklistId} endpoint.
// Update an agent checklist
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
