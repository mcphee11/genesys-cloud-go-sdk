package alerting

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteAlertingAlert: Delete an alert
func DeleteAlertingAlert(
	ctx context.Context,
	c *client.Client,
	alertId string,
) error {
	path := "/api/v2/alerting/alerts/{alertId}"
	path = strings.ReplaceAll(path, "{"+"alertId"+"}", url.PathEscape(fmt.Sprint(alertId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteAlertingAlertsAll: Delete all alerts for the user
func DeleteAlertingAlertsAll(
	ctx context.Context,
	c *client.Client,
) (*Empty, error) {
	path := "/api/v2/alerting/alerts/all"

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteAlertingRule: Delete a rule.
func DeleteAlertingRule(
	ctx context.Context,
	c *client.Client,
	ruleId string,
) error {
	path := "/api/v2/alerting/rules/{ruleId}"
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetAlertingAlert: Get an alert
func GetAlertingAlert(
	ctx context.Context,
	c *client.Client,
	alertId string,
) (*CommonAlert, error) {
	path := "/api/v2/alerting/alerts/{alertId}"
	path = strings.ReplaceAll(path, "{"+"alertId"+"}", url.PathEscape(fmt.Sprint(alertId)))

	query := url.Values{}
	var out *CommonAlert
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetAlertingRule: Get a rule.
func GetAlertingRule(
	ctx context.Context,
	c *client.Client,
	ruleId string,
) (*CommonRule, error) {
	path := "/api/v2/alerting/rules/{ruleId}"
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	var out *CommonRule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchAlertingAlert: Allows an entity to mute/snooze an alert, update the unread status of the alert, or close an alert.
//
// Snoozing an alert temporarily stop it from resending notifications to individualsas well as other services within Genesys Cloud for a given period.  Muting an alert will only block the notifications to individuals. Closing an alert will mark it as closed.
func PatchAlertingAlert(
	ctx context.Context,
	c *client.Client,
	alertId string,
	body *AlertRequest,
) (*CommonAlert, error) {
	path := "/api/v2/alerting/alerts/{alertId}"
	path = strings.ReplaceAll(path, "{"+"alertId"+"}", url.PathEscape(fmt.Sprint(alertId)))

	query := url.Values{}
	var out *CommonAlert
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchAlertingAlertsAll: Updates all alerts
func PatchAlertingAlertsAll(
	ctx context.Context,
	c *client.Client,
	body *CommonAllAlertUpdateRequest,
) (*Empty, error) {
	path := "/api/v2/alerting/alerts/all"

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchAlertingAlertsBulk: Bulk alert updates
func PatchAlertingAlertsBulk(
	ctx context.Context,
	c *client.Client,
	body *CommonAlertBulkUpdateRequest,
) (*BulkResponse, error) {
	path := "/api/v2/alerting/alerts/bulk"

	query := url.Values{}
	var out *BulkResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchAlertingRulesBulk: Bulk update of notification lists
func PatchAlertingRulesBulk(
	ctx context.Context,
	c *client.Client,
	body *CommonRuleBulkUpdateNotificationsRequest,
) (*BulkResponse, error) {
	path := "/api/v2/alerting/rules/bulk"

	query := url.Values{}
	var out *BulkResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAlertingAlertsQuery: Gets a paged list of alerts. The max page size is 50
func PostAlertingAlertsQuery(
	ctx context.Context,
	c *client.Client,
	body *GetAlertQuery,
) (*AlertListing, error) {
	path := "/api/v2/alerting/alerts/query"

	query := url.Values{}
	var out *AlertListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAlertingRules: Create a Rule.
func PostAlertingRules(
	ctx context.Context,
	c *client.Client,
	body *CommonRule,
) (*CommonRule, error) {
	path := "/api/v2/alerting/rules"

	query := url.Values{}
	var out *CommonRule
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAlertingRulesBulkRemove: Bulk remove rules
func PostAlertingRulesBulkRemove(
	ctx context.Context,
	c *client.Client,
	body *CommonRuleBulkDeleteRequest,
) (*BulkResponse, error) {
	path := "/api/v2/alerting/rules/bulk/remove"

	query := url.Values{}
	var out *BulkResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostAlertingRulesQuery: Get a paged list of rules.  The max size of the page is 50 items.
func PostAlertingRulesQuery(
	ctx context.Context,
	c *client.Client,
	body *GetRulesQuery,
) (*CommonRuleContainer, error) {
	path := "/api/v2/alerting/rules/query"

	query := url.Values{}
	var out *CommonRuleContainer
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutAlertingAlert: Update an alert read status
func PutAlertingAlert(
	ctx context.Context,
	c *client.Client,
	alertId string,
	body *AlertingUnreadStatus,
) (*AlertingUnreadStatus, error) {
	path := "/api/v2/alerting/alerts/{alertId}"
	path = strings.ReplaceAll(path, "{"+"alertId"+"}", url.PathEscape(fmt.Sprint(alertId)))

	query := url.Values{}
	var out *AlertingUnreadStatus
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutAlertingRule: Update a rule
func PutAlertingRule(
	ctx context.Context,
	c *client.Client,
	ruleId string,
	body *ModifiableRuleProperties,
) (*CommonRule, error) {
	path := "/api/v2/alerting/rules/{ruleId}"
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	var out *CommonRule
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
