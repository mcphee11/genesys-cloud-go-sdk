package billing

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// GetBillingReportsBillableusage: Get a report of the billable license usages
func GetBillingReportsBillableusage(
	ctx context.Context,
	c *client.Client,
	startDate string,
	endDate string,
) (*BillingUsageReport, error) {
	path := "/api/v2/billing/reports/billableusage"

	query := url.Values{}
	if startDate != "" {
		query.Set("startDate", startDate)
	}
	if endDate != "" {
		query.Set("endDate", endDate)
	}
	var out *BillingUsageReport
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetBillingTrusteebillingoverviewTrustorOrgIdOptions struct {
	BillingPeriodIndex *int
}

// GetBillingTrusteebillingoverviewTrustorOrgId: Get the billing overview for an organization that is managed by a partner.
func GetBillingTrusteebillingoverviewTrustorOrgId(
	ctx context.Context,
	c *client.Client,
	trustorOrgId string,
	opts *GetBillingTrusteebillingoverviewTrustorOrgIdOptions,
) (*TrusteeBillingOverview, error) {
	path := "/api/v2/billing/trusteebillingoverview/{trustorOrgId}"
	path = strings.ReplaceAll(path, "{"+"trustorOrgId"+"}", url.PathEscape(fmt.Sprint(trustorOrgId)))

	query := url.Values{}
	if opts != nil {
		if opts.BillingPeriodIndex != nil {
			query.Set("billingPeriodIndex", fmt.Sprint(*opts.BillingPeriodIndex))
		}
	}
	var out *TrusteeBillingOverview
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostBillingVendorusageOrganization: Submit metered app usage data.
func PostBillingVendorusageOrganization(
	ctx context.Context,
	c *client.Client,
	organizationId string,
	body *MeteredAppUsageCreate,
) (*MeteredAppUsageCreate, error) {
	path := "/api/v2/billing/vendorusage/organizations/{organizationId}"
	path = strings.ReplaceAll(path, "{"+"organizationId"+"}", url.PathEscape(fmt.Sprint(organizationId)))

	query := url.Values{}
	var out *MeteredAppUsageCreate
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
