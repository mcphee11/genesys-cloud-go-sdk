package billing

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// GetBillingReportsBillableusage calls the GET /api/v2/billing/reports/billableusage endpoint.
// Get a report of the billable license usages
//
// Report is of the billable usages (e.g. licenses and devices utilized) for a given period. If response's status is InProgress, wait a few seconds, then try the same request again.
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

// GetBillingTrusteebillingoverviewTrustorOrgId calls the GET /api/v2/billing/trusteebillingoverview/{trustorOrgId} endpoint.
// Get the billing overview for an organization that is managed by a partner.
//
// Tax Disclaimer: Prices returned by this API do not include applicable taxes. It is the responsibility of the customer to pay all taxes that are appropriate in their jurisdiction. See the PureCloud API Documentation in the Developer Center for more information about this API: https://developer.mypurecloud.com/api/rest/v2/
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

// PostBillingVendorusageOrganization calls the POST /api/v2/billing/vendorusage/organizations/{organizationId} endpoint.
// Submit metered app usage data.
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
