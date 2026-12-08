package processautomation

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteProcessautomationScheduledtrigger calls the DELETE /api/v2/processautomation/scheduledtriggers/{scheduledTriggerId} endpoint.
// Delete a Scheduled Trigger
func DeleteProcessautomationScheduledtrigger(
	ctx context.Context,
	c *client.Client,
	scheduledTriggerId string,
) error {
	path := "/api/v2/processautomation/scheduledtriggers/{scheduledTriggerId}"
	path = strings.ReplaceAll(path, "{"+"scheduledTriggerId"+"}", url.PathEscape(fmt.Sprint(scheduledTriggerId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteProcessautomationTrigger calls the DELETE /api/v2/processautomation/triggers/{triggerId} endpoint.
// Delete a Trigger
func DeleteProcessautomationTrigger(
	ctx context.Context,
	c *client.Client,
	triggerId string,
) error {
	path := "/api/v2/processautomation/triggers/{triggerId}"
	path = strings.ReplaceAll(path, "{"+"triggerId"+"}", url.PathEscape(fmt.Sprint(triggerId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetProcessautomationScheduledtrigger calls the GET /api/v2/processautomation/scheduledtriggers/{scheduledTriggerId} endpoint.
// Retrieve a single Scheduled Trigger matching id
func GetProcessautomationScheduledtrigger(
	ctx context.Context,
	c *client.Client,
	scheduledTriggerId string,
) (*ScheduledTrigger, error) {
	path := "/api/v2/processautomation/scheduledtriggers/{scheduledTriggerId}"
	path = strings.ReplaceAll(path, "{"+"scheduledTriggerId"+"}", url.PathEscape(fmt.Sprint(scheduledTriggerId)))

	query := url.Values{}
	var out *ScheduledTrigger
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetProcessautomationScheduledtriggersOptions struct {
	Before   *string
	After    *string
	PageSize *string
	Enabled  *bool
}

// GetProcessautomationScheduledtriggers calls the GET /api/v2/processautomation/scheduledtriggers endpoint.
// Retrieves all scheduled triggers, optionally filtered by query parameters.
func GetProcessautomationScheduledtriggers(
	ctx context.Context,
	c *client.Client,
	opts *GetProcessautomationScheduledtriggersOptions,
) (*ScheduledTriggerEntityListing, error) {
	path := "/api/v2/processautomation/scheduledtriggers"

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
		if opts.Enabled != nil {
			query.Set("enabled", fmt.Sprint(*opts.Enabled))
		}
	}
	var out *ScheduledTriggerEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetProcessautomationTrigger calls the GET /api/v2/processautomation/triggers/{triggerId} endpoint.
// Retrieve a single Trigger matching id
func GetProcessautomationTrigger(
	ctx context.Context,
	c *client.Client,
	triggerId string,
) (*Trigger, error) {
	path := "/api/v2/processautomation/triggers/{triggerId}"
	path = strings.ReplaceAll(path, "{"+"triggerId"+"}", url.PathEscape(fmt.Sprint(triggerId)))

	query := url.Values{}
	var out *Trigger
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetProcessautomationTriggersOptions struct {
	Before     *string
	After      *string
	PageSize   *string
	TopicName  *string
	Enabled    *bool
	HasDelayBy *bool
}

// GetProcessautomationTriggers calls the GET /api/v2/processautomation/triggers endpoint.
// Retrieves all triggers, optionally filtered by query parameters.
func GetProcessautomationTriggers(
	ctx context.Context,
	c *client.Client,
	opts *GetProcessautomationTriggersOptions,
) (*TriggerEntityListing, error) {
	path := "/api/v2/processautomation/triggers"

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
		if opts.TopicName != nil {
			query.Set("topicName", *opts.TopicName)
		}
		if opts.Enabled != nil {
			query.Set("enabled", fmt.Sprint(*opts.Enabled))
		}
		if opts.HasDelayBy != nil {
			query.Set("hasDelayBy", fmt.Sprint(*opts.HasDelayBy))
		}
	}
	var out *TriggerEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetProcessautomationTriggersTopicsOptions struct {
	Before   *string
	After    *string
	PageSize *string
}

// GetProcessautomationTriggersTopics calls the GET /api/v2/processautomation/triggers/topics endpoint.
// Get topics available for organization
func GetProcessautomationTriggersTopics(
	ctx context.Context,
	c *client.Client,
	opts *GetProcessautomationTriggersTopicsOptions,
) (*TopicCursorEntityListing, error) {
	path := "/api/v2/processautomation/triggers/topics"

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
	var out *TopicCursorEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostProcessautomationScheduledtriggers calls the POST /api/v2/processautomation/scheduledtriggers endpoint.
// Create a scheduled Trigger
func PostProcessautomationScheduledtriggers(
	ctx context.Context,
	c *client.Client,
	body *CreateScheduledTriggerRequest,
) (*ScheduledTrigger, error) {
	path := "/api/v2/processautomation/scheduledtriggers"

	query := url.Values{}
	var out *ScheduledTrigger
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostProcessautomationTriggerTest calls the POST /api/v2/processautomation/triggers/{triggerId}/test endpoint.
// Test the matching of a Trigger based on provided event body
func PostProcessautomationTriggerTest(
	ctx context.Context,
	c *client.Client,
	triggerId string,
	body string,
) (*TestModeResults, error) {
	path := "/api/v2/processautomation/triggers/{triggerId}/test"
	path = strings.ReplaceAll(path, "{"+"triggerId"+"}", url.PathEscape(fmt.Sprint(triggerId)))

	query := url.Values{}
	var out *TestModeResults
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostProcessautomationTriggers calls the POST /api/v2/processautomation/triggers endpoint.
// Create a Trigger
func PostProcessautomationTriggers(
	ctx context.Context,
	c *client.Client,
	body *CreateTriggerRequest,
) (*Trigger, error) {
	path := "/api/v2/processautomation/triggers"

	query := url.Values{}
	var out *Trigger
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostProcessautomationTriggersTopicTest calls the POST /api/v2/processautomation/triggers/topics/{topicName}/test endpoint.
// Test the matching of all organization Triggers on given topic using provided event body
func PostProcessautomationTriggersTopicTest(
	ctx context.Context,
	c *client.Client,
	topicName string,
	body string,
) (*TestModeEventResults, error) {
	path := "/api/v2/processautomation/triggers/topics/{topicName}/test"
	path = strings.ReplaceAll(path, "{"+"topicName"+"}", url.PathEscape(fmt.Sprint(topicName)))

	query := url.Values{}
	var out *TestModeEventResults
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutProcessautomationScheduledtrigger calls the PUT /api/v2/processautomation/scheduledtriggers/{scheduledTriggerId} endpoint.
// Update a Scheduled Trigger
func PutProcessautomationScheduledtrigger(
	ctx context.Context,
	c *client.Client,
	scheduledTriggerId string,
	body *UpdateScheduledTriggerRequest,
) (*ScheduledTrigger, error) {
	path := "/api/v2/processautomation/scheduledtriggers/{scheduledTriggerId}"
	path = strings.ReplaceAll(path, "{"+"scheduledTriggerId"+"}", url.PathEscape(fmt.Sprint(scheduledTriggerId)))

	query := url.Values{}
	var out *ScheduledTrigger
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutProcessautomationTrigger calls the PUT /api/v2/processautomation/triggers/{triggerId} endpoint.
// Update a Trigger
func PutProcessautomationTrigger(
	ctx context.Context,
	c *client.Client,
	triggerId string,
	body *UpdateTriggerRequest,
) (*Trigger, error) {
	path := "/api/v2/processautomation/triggers/{triggerId}"
	path = strings.ReplaceAll(path, "{"+"triggerId"+"}", url.PathEscape(fmt.Sprint(triggerId)))

	query := url.Values{}
	var out *Trigger
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
