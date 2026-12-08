package usersrules

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteUsersRule calls the DELETE /api/v2/users/rules/{ruleId} endpoint.
// Delete an existing users rule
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

// GetUsersRule calls the GET /api/v2/users/rules/{ruleId} endpoint.
// Get a users rule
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

// GetUsersRuleDependentTypeId calls the GET /api/v2/users/rules/{ruleId}/dependents/{ruleType}/{typeId} endpoint.
// Get dependent of a users rule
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

type GetUsersRuleDependentsOptions struct {
	PageSize   *int
	PageNumber *int
	SortOrder  *string
}

// GetUsersRuleDependents calls the GET /api/v2/users/rules/{ruleId}/dependents endpoint.
// Get dependents for a users rule
func GetUsersRuleDependents(
	ctx context.Context,
	c *client.Client,
	ruleId string,
	opts *GetUsersRuleDependentsOptions,
) (*UsersRulesDependentList, error) {
	path := "/api/v2/users/rules/{ruleId}/dependents"
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *UsersRulesDependentList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersRuleDependentsAllPages fetches all pages from GetUsersRuleDependents and concatenates Entities into a single *UsersRulesDependentList.
func GetUsersRuleDependentsAllPages(
	ctx context.Context,
	c *client.Client,
	ruleId string,
	opts *GetUsersRuleDependentsOptions,
) (*UsersRulesDependentList, error) {
	var reqOpts GetUsersRuleDependentsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetUsersRuleDependents(
		ctx,
		c,
		ruleId,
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

		nextPage, err := GetUsersRuleDependents(
			ctx,
			c,
			ruleId,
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

type GetUsersRulesOptions struct {
	PageNumber *int
	PageSize   *int
	Expand     []string
	Enabled    *bool
	SearchTerm *string
	SortOrder  *string
}

// GetUsersRules calls the GET /api/v2/users/rules endpoint.
// Get the list of users rules
func GetUsersRules(
	ctx context.Context,
	c *client.Client,
	types []string,
	opts *GetUsersRulesOptions,
) (*UsersRulesRuleList, error) {
	path := "/api/v2/users/rules"

	query := url.Values{}
	for _, v := range types {
		if v != "" {
			query.Add("types", v)
		}
	}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.Enabled != nil {
			query.Set("enabled", fmt.Sprint(*opts.Enabled))
		}
		if opts.SearchTerm != nil {
			query.Set("searchTerm", *opts.SearchTerm)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
	}
	var out *UsersRulesRuleList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUsersRulesAllPages fetches all pages from GetUsersRules and concatenates Entities into a single *UsersRulesRuleList.
func GetUsersRulesAllPages(
	ctx context.Context,
	c *client.Client,
	types []string,
	opts *GetUsersRulesOptions,
) (*UsersRulesRuleList, error) {
	var reqOpts GetUsersRulesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetUsersRules(
		ctx,
		c,
		types,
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

		nextPage, err := GetUsersRules(
			ctx,
			c,
			types,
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

// GetUsersRulesSetting calls the GET /api/v2/users/rules/settings/{ruleType} endpoint.
// Get the settings for a specific users rule type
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

// PatchUsersRule calls the PATCH /api/v2/users/rules/{ruleId} endpoint.
// Update an existing users rule
//
// This will update an existing users rule with the specified fields.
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

// PostUsersRules calls the POST /api/v2/users/rules endpoint.
// Create a new rule
//
// This will create a new rule with the specified fields.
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

type PostUsersRulesQueryOptions struct {
	PageNumber *int
	PageSize   *int
}

// PostUsersRulesQuery calls the POST /api/v2/users/rules/query endpoint.
// Query the result of a users rule
//
// This will query the result of a rule.
func PostUsersRulesQuery(
	ctx context.Context,
	c *client.Client,
	body *UsersRulesQueryRuleRequest,
	opts *PostUsersRulesQueryOptions,
) (*UsersRulesQueryResponse, error) {
	path := "/api/v2/users/rules/query"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *UsersRulesQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
