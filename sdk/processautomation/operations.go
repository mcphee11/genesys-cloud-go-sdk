package processautomation

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteProcessautomationScheduledtrigger: Delete a Scheduled Trigger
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

// DeleteProcessautomationTrigger: Delete a Trigger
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

// GetProcessautomationScheduledtrigger: Retrieve a single Scheduled Trigger matching id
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

// GetProcessautomationScheduledtriggers: Retrieves all scheduled triggers, optionally filtered by query parameters.
func GetProcessautomationScheduledtriggers(
	ctx context.Context,
	c *client.Client,
	before string,
	after string,
	pageSize string,
	enabled bool,
) (*ScheduledTriggerEntityListing, error) {
	path := "/api/v2/processautomation/scheduledtriggers"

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
	query.Set("enabled", fmt.Sprint(enabled))
	var out *ScheduledTriggerEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetProcessautomationTrigger: Retrieve a single Trigger matching id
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

// GetProcessautomationTriggers: Retrieves all triggers, optionally filtered by query parameters.
func GetProcessautomationTriggers(
	ctx context.Context,
	c *client.Client,
	before string,
	after string,
	pageSize string,
	topicName string,
	enabled bool,
	hasDelayBy bool,
) (*TriggerEntityListing, error) {
	path := "/api/v2/processautomation/triggers"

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
	if topicName != "" {
		query.Set("topicName", topicName)
	}
	query.Set("enabled", fmt.Sprint(enabled))
	query.Set("hasDelayBy", fmt.Sprint(hasDelayBy))
	var out *TriggerEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetProcessautomationTriggersTopics: Get topics available for organization
func GetProcessautomationTriggersTopics(
	ctx context.Context,
	c *client.Client,
	before string,
	after string,
	pageSize string,
) (*TopicCursorEntityListing, error) {
	path := "/api/v2/processautomation/triggers/topics"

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
	var out *TopicCursorEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostProcessautomationScheduledtriggers: Create a scheduled Trigger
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

// PostProcessautomationTriggerTest: Test the matching of a Trigger based on provided event body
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

// PostProcessautomationTriggers: Create a Trigger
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

// PostProcessautomationTriggersTopicTest: Test the matching of all organization Triggers on given topic using provided event body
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

// PutProcessautomationScheduledtrigger: Update a Scheduled Trigger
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

// PutProcessautomationTrigger: Update a Trigger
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
