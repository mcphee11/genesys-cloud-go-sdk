package usersrules

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteUsersRule: Delete an existing users rule
func DeleteUsersRule(
	ctx context.Context,
	c *client.Client,
	ruleId string,
) error {
	path := "/api/v2/users/rules/{ruleId}"
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetUsersRule: Get a users rule
func GetUsersRule(
	ctx context.Context,
	c *client.Client,
	ruleId string,
) (*UsersRulesRule, error) {
	path := "/api/v2/users/rules/{ruleId}"
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	var out *UsersRulesRule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersRuleDependentTypeId: Get dependent of a users rule
func GetUsersRuleDependentTypeId(
	ctx context.Context,
	c *client.Client,
	ruleId string,
	ruleType string,
	typeId string,
) (*UsersRulesDependent, error) {
	path := "/api/v2/users/rules/{ruleId}/dependents/{ruleType}/{typeId}"
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))
	path = strings.ReplaceAll(path, "{"+"ruleType"+"}", url.PathEscape(fmt.Sprint(ruleType)))
	path = strings.ReplaceAll(path, "{"+"typeId"+"}", url.PathEscape(fmt.Sprint(typeId)))

	query := url.Values{}
	var out *UsersRulesDependent
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersRuleDependents: Get dependents for a users rule
func GetUsersRuleDependents(
	ctx context.Context,
	c *client.Client,
	ruleId string,
	pageSize int,
	pageNumber int,
	sortOrder string,
) (*UsersRulesDependentList, error) {
	path := "/api/v2/users/rules/{ruleId}/dependents"
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *UsersRulesDependentList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersRules: Get the list of users rules
func GetUsersRules(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	types []string,
	expand []string,
	enabled bool,
	searchTerm string,
	sortOrder string,
) (*UsersRulesRuleList, error) {
	path := "/api/v2/users/rules"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	for _, v := range types {
		if v != "" {
			query.Add("types", v)
		}
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	query.Set("enabled", fmt.Sprint(enabled))
	if searchTerm != "" {
		query.Set("searchTerm", searchTerm)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	var out *UsersRulesRuleList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersRulesSetting: Get the settings for a specific users rule type
func GetUsersRulesSetting(
	ctx context.Context,
	c *client.Client,
	ruleType string,
) (*UsersRulesRuleSettings, error) {
	path := "/api/v2/users/rules/settings/{ruleType}"
	path = strings.ReplaceAll(path, "{"+"ruleType"+"}", url.PathEscape(fmt.Sprint(ruleType)))

	query := url.Values{}
	var out *UsersRulesRuleSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchUsersRule: Update an existing users rule
func PatchUsersRule(
	ctx context.Context,
	c *client.Client,
	ruleId string,
	body *UsersRulesUpdateRuleRequest,
) (*UsersRulesRule, error) {
	path := "/api/v2/users/rules/{ruleId}"
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	var out *UsersRulesRule
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUsersRules: Create a new rule
func PostUsersRules(
	ctx context.Context,
	c *client.Client,
	body *UsersRulesCreateRuleRequest,
) (*UsersRulesRule, error) {
	path := "/api/v2/users/rules"

	query := url.Values{}
	var out *UsersRulesRule
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUsersRulesQuery: Query the result of a users rule
func PostUsersRulesQuery(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	body *UsersRulesQueryRuleRequest,
) (*UsersRulesQueryResponse, error) {
	path := "/api/v2/users/rules/query"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *UsersRulesQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
