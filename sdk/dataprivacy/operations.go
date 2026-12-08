package dataprivacy

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteDataprivacyMaskingrule calls the DELETE /api/v2/dataprivacy/maskingrules/{ruleId} endpoint.
// Delete a masking rule.
func DeleteDataprivacyMaskingrule(
	ctx context.Context,
	c *client.Client,
	ruleId string,
) error {
	path := "/api/v2/dataprivacy/maskingrules/{ruleId}"
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetDataprivacyMaskingrule calls the GET /api/v2/dataprivacy/maskingrules/{ruleId} endpoint.
// Fetch details about a masking rule.
func GetDataprivacyMaskingrule(
	ctx context.Context,
	c *client.Client,
	ruleId string,
) (*MaskingRule, error) {
	path := "/api/v2/dataprivacy/maskingrules/{ruleId}"
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	var out *MaskingRule
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetDataprivacyMaskingrules calls the GET /api/v2/dataprivacy/maskingrules endpoint.
// Retrieve the list of masking rules.
func GetDataprivacyMaskingrules(
	ctx context.Context,
	c *client.Client,
) (*MaskingRuleListing, error) {
	path := "/api/v2/dataprivacy/maskingrules"

	query := url.Values{}
	var out *MaskingRuleListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchDataprivacyMaskingrule calls the PATCH /api/v2/dataprivacy/maskingrules/{ruleId} endpoint.
// Update information about a masking rule.
func PatchDataprivacyMaskingrule(
	ctx context.Context,
	c *client.Client,
	ruleId string,
	body *MaskingRule,
) (*MaskingRule, error) {
	path := "/api/v2/dataprivacy/maskingrules/{ruleId}"
	path = strings.ReplaceAll(path, "{"+"ruleId"+"}", url.PathEscape(fmt.Sprint(ruleId)))

	query := url.Values{}
	var out *MaskingRule
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostDataprivacyMaskingrules calls the POST /api/v2/dataprivacy/maskingrules endpoint.
// Create a new masking rule resource.
func PostDataprivacyMaskingrules(
	ctx context.Context,
	c *client.Client,
	body *MaskingRule,
) (*MaskingRule, error) {
	path := "/api/v2/dataprivacy/maskingrules"

	query := url.Values{}
	var out *MaskingRule
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostDataprivacyMaskingrulesValidate calls the POST /api/v2/dataprivacy/maskingrules/validate endpoint.
// Validate masking before creating.
func PostDataprivacyMaskingrulesValidate(
	ctx context.Context,
	c *client.Client,
	body *MaskingRuleValidateRequest,
) (*MaskingRuleValidateResponse, error) {
	path := "/api/v2/dataprivacy/maskingrules/validate"

	query := url.Values{}
	var out *MaskingRuleValidateResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
