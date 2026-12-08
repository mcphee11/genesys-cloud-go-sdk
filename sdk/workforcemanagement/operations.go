package workforcemanagement

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteWorkforcemanagementAdherenceAdjustment calls the DELETE /api/v2/workforcemanagement/adherence/adjustments/{adjustmentId} endpoint.
// Delete an adherence adjustment for the current user
func DeleteWorkforcemanagementAdherenceAdjustment(
	ctx context.Context,
	c *client.Client,
	adjustmentId string,
) error {
	path := "/api/v2/workforcemanagement/adherence/adjustments/{adjustmentId}"
	path = strings.ReplaceAll(path, "{"+"adjustmentId"+"}", url.PathEscape(fmt.Sprint(adjustmentId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementAgentAdherenceAdjustment calls the DELETE /api/v2/workforcemanagement/agents/{agentId}/adherence/adjustments/{adjustmentId} endpoint.
// Delete an adherence adjustment for the requested agent
func DeleteWorkforcemanagementAgentAdherenceAdjustment(
	ctx context.Context,
	c *client.Client,
	agentId string,
	adjustmentId string,
) error {
	path := "/api/v2/workforcemanagement/agents/{agentId}/adherence/adjustments/{adjustmentId}"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))
	path = strings.ReplaceAll(path, "{"+"adjustmentId"+"}", url.PathEscape(fmt.Sprint(adjustmentId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementBusinessunit calls the DELETE /api/v2/workforcemanagement/businessunits/{businessUnitId} endpoint.
// Delete business unit
//
// A business unit cannot be deleted if it contains one or more management units
func DeleteWorkforcemanagementBusinessunit(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
) error {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementBusinessunitActivitycode calls the DELETE /api/v2/workforcemanagement/businessunits/{businessUnitId}/activitycodes/{activityCodeId} endpoint.
// Deletes an activity code
func DeleteWorkforcemanagementBusinessunitActivitycode(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	activityCodeId string,
) error {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activitycodes/{activityCodeId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"activityCodeId"+"}", url.PathEscape(fmt.Sprint(activityCodeId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementBusinessunitAdherenceAdjustmentsBulk calls the DELETE /api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/bulk endpoint.
// Delete adherence adjustments in bulk for a business unit
func DeleteWorkforcemanagementBusinessunitAdherenceAdjustmentsBulk(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	adjustmentIds []string,
) error {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/bulk"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	for _, v := range adjustmentIds {
		if v != "" {
			query.Add("adjustmentIds", v)
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncode calls the DELETE /api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/reasoncodes/{reasonCodeId} endpoint.
// Delete an adherence adjustment reason code for a business unit
func DeleteWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncode(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	reasonCodeId string,
) error {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/reasoncodes/{reasonCodeId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"reasonCodeId"+"}", url.PathEscape(fmt.Sprint(reasonCodeId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodesBulk calls the DELETE /api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/reasoncodes/bulk endpoint.
// Delete adherence adjustment reason codes in bulk for a business unit
func DeleteWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodesBulk(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	ids []string,
) error {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/reasoncodes/bulk"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	for _, v := range ids {
		if v != "" {
			query.Add("ids", v)
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type DeleteWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocationshistoryOptions struct {
	BeforeDateId *string
}

// DeleteWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocationshistory calls the DELETE /api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/{capacityPlanId}/staffinggroupallocationshistory endpoint.
// Delete staffing group allocations history created for a capacity plan before the given date
func DeleteWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocationshistory(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	capacityPlanId string,
	opts *DeleteWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocationshistoryOptions,
) error {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/{capacityPlanId}/staffinggroupallocationshistory"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"capacityPlanId"+"}", url.PathEscape(fmt.Sprint(capacityPlanId)))

	query := url.Values{}
	if opts != nil {
		if opts.BeforeDateId != nil {
			query.Set("beforeDateId", *opts.BeforeDateId)
		}
	}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementBusinessunitPlanninggroup calls the DELETE /api/v2/workforcemanagement/businessunits/{businessUnitId}/planninggroups/{planningGroupId} endpoint.
// Deletes the planning group
func DeleteWorkforcemanagementBusinessunitPlanninggroup(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	planningGroupId string,
) error {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/planninggroups/{planningGroupId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"planningGroupId"+"}", url.PathEscape(fmt.Sprint(planningGroupId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementBusinessunitSchedulebid calls the DELETE /api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId} endpoint.
// Delete a schedule bid
func DeleteWorkforcemanagementBusinessunitSchedulebid(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
) error {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementBusinessunitSchedulebidGroup calls the DELETE /api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId}/groups/{bidGroupId} endpoint.
// Delete a schedule bid group by bid group Id
func DeleteWorkforcemanagementBusinessunitSchedulebidGroup(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
	bidGroupId string,
) error {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId}/groups/{bidGroupId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))
	path = strings.ReplaceAll(path, "{"+"bidGroupId"+"}", url.PathEscape(fmt.Sprint(bidGroupId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementBusinessunitSchedulingRun calls the DELETE /api/v2/workforcemanagement/businessunits/{businessUnitId}/scheduling/runs/{runId} endpoint.
// Cancel a scheduling run
func DeleteWorkforcemanagementBusinessunitSchedulingRun(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	runId string,
) error {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/scheduling/runs/{runId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"runId"+"}", url.PathEscape(fmt.Sprint(runId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementBusinessunitServicegoaltemplate calls the DELETE /api/v2/workforcemanagement/businessunits/{businessUnitId}/servicegoaltemplates/{serviceGoalTemplateId} endpoint.
// Delete a service goal template
func DeleteWorkforcemanagementBusinessunitServicegoaltemplate(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	serviceGoalTemplateId string,
) error {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/servicegoaltemplates/{serviceGoalTemplateId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"serviceGoalTemplateId"+"}", url.PathEscape(fmt.Sprint(serviceGoalTemplateId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementBusinessunitStaffinggroup calls the DELETE /api/v2/workforcemanagement/businessunits/{businessUnitId}/staffinggroups/{staffingGroupId} endpoint.
// Deletes a staffing group
func DeleteWorkforcemanagementBusinessunitStaffinggroup(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	staffingGroupId string,
) error {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/staffinggroups/{staffingGroupId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"staffingGroupId"+"}", url.PathEscape(fmt.Sprint(staffingGroupId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementBusinessunitTimeofflimit calls the DELETE /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId} endpoint.
// Deletes a time-off limit object
func DeleteWorkforcemanagementBusinessunitTimeofflimit(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	timeOffLimitId string,
) error {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"timeOffLimitId"+"}", url.PathEscape(fmt.Sprint(timeOffLimitId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementBusinessunitTimeoffplan calls the DELETE /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeoffplans/{timeOffPlanId} endpoint.
// Deletes a time-off plan
func DeleteWorkforcemanagementBusinessunitTimeoffplan(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	timeOffPlanId string,
) error {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/timeoffplans/{timeOffPlanId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"timeOffPlanId"+"}", url.PathEscape(fmt.Sprint(timeOffPlanId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementBusinessunitWeekSchedule calls the DELETE /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId} endpoint.
// Delete a schedule
func DeleteWorkforcemanagementBusinessunitWeekSchedule(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekId string,
	scheduleId string,
) (*BuAsyncScheduleResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekId"+"}", url.PathEscape(fmt.Sprint(weekId)))
	path = strings.ReplaceAll(path, "{"+"scheduleId"+"}", url.PathEscape(fmt.Sprint(scheduleId)))

	query := url.Values{}
	var out *BuAsyncScheduleResponse
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteWorkforcemanagementBusinessunitWeekShorttermforecast calls the DELETE /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/{forecastId} endpoint.
// Delete a short term forecast
//
// Must not be tied to any schedules
func DeleteWorkforcemanagementBusinessunitWeekShorttermforecast(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekDateId string,
	forecastId string,
) error {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/{forecastId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekDateId"+"}", url.PathEscape(fmt.Sprint(weekDateId)))
	path = strings.ReplaceAll(path, "{"+"forecastId"+"}", url.PathEscape(fmt.Sprint(forecastId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementBusinessunitWorkplanbid calls the DELETE /api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId} endpoint.
// Delete a work plan bid
func DeleteWorkforcemanagementBusinessunitWorkplanbid(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
) error {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementBusinessunitWorkplanbidGroup calls the DELETE /api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId}/groups/{bidGroupId} endpoint.
// Delete a bid group by bid group Id
func DeleteWorkforcemanagementBusinessunitWorkplanbidGroup(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
	bidGroupId string,
) error {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId}/groups/{bidGroupId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))
	path = strings.ReplaceAll(path, "{"+"bidGroupId"+"}", url.PathEscape(fmt.Sprint(bidGroupId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementCalendarUrlIcs calls the DELETE /api/v2/workforcemanagement/calendar/url/ics endpoint.
// Disable generated calendar link for the current user
func DeleteWorkforcemanagementCalendarUrlIcs(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/workforcemanagement/calendar/url/ics"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementManagementunit calls the DELETE /api/v2/workforcemanagement/managementunits/{managementUnitId} endpoint.
// Delete management unit
func DeleteWorkforcemanagementManagementunit(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
) error {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementManagementunitTimeofflimit calls the DELETE /api/v2/workforcemanagement/managementunits/{managementUnitId}/timeofflimits/{timeOffLimitId} endpoint.
// Deletes a time off limit object. Deprecated: Use /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId} instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func DeleteWorkforcemanagementManagementunitTimeofflimit(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	timeOffLimitId string,
) error {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/timeofflimits/{timeOffLimitId}"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"timeOffLimitId"+"}", url.PathEscape(fmt.Sprint(timeOffLimitId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementManagementunitTimeoffplan calls the DELETE /api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffplans/{timeOffPlanId} endpoint.
// Deletes a time off plan. Deprecated: Use /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeoffplans/{timeOffPlanId} instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func DeleteWorkforcemanagementManagementunitTimeoffplan(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	timeOffPlanId string,
) error {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffplans/{timeOffPlanId}"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"timeOffPlanId"+"}", url.PathEscape(fmt.Sprint(timeOffPlanId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementManagementunitWorkplan calls the DELETE /api/v2/workforcemanagement/managementunits/{managementUnitId}/workplans/{workPlanId} endpoint.
// Delete a work plan
func DeleteWorkforcemanagementManagementunitWorkplan(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	workPlanId string,
) error {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/workplans/{workPlanId}"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"workPlanId"+"}", url.PathEscape(fmt.Sprint(workPlanId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteWorkforcemanagementManagementunitWorkplanrotation calls the DELETE /api/v2/workforcemanagement/managementunits/{managementUnitId}/workplanrotations/{workPlanRotationId} endpoint.
// Delete a work plan rotation
func DeleteWorkforcemanagementManagementunitWorkplanrotation(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	workPlanRotationId string,
) error {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/workplanrotations/{workPlanRotationId}"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"workPlanRotationId"+"}", url.PathEscape(fmt.Sprint(workPlanRotationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetWorkforcemanagementAdherence calls the GET /api/v2/workforcemanagement/adherence endpoint.
// Get a list of UserScheduleAdherence records for the requested users
func GetWorkforcemanagementAdherence(
	ctx context.Context,
	c *client.Client,
	userId []string,
) ([]*UserScheduleAdherence, error) {
	path := "/api/v2/workforcemanagement/adherence"

	query := url.Values{}
	for _, v := range userId {
		if v != "" {
			query.Add("userId", v)
		}
	}
	var out []*UserScheduleAdherence
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementAdherenceAdjustment calls the GET /api/v2/workforcemanagement/adherence/adjustments/{adjustmentId} endpoint.
// Get an adherence adjustment for the current user
func GetWorkforcemanagementAdherenceAdjustment(
	ctx context.Context,
	c *client.Client,
	adjustmentId string,
) (*CurrentAgentAdherenceAdjustment, error) {
	path := "/api/v2/workforcemanagement/adherence/adjustments/{adjustmentId}"
	path = strings.ReplaceAll(path, "{"+"adjustmentId"+"}", url.PathEscape(fmt.Sprint(adjustmentId)))

	query := url.Values{}
	var out *CurrentAgentAdherenceAdjustment
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementAdherenceExplanation calls the GET /api/v2/workforcemanagement/adherence/explanations/{explanationId} endpoint.
// Get an adherence explanation for the current user
func GetWorkforcemanagementAdherenceExplanation(
	ctx context.Context,
	c *client.Client,
	explanationId string,
) (*AdherenceExplanationResponse, error) {
	path := "/api/v2/workforcemanagement/adherence/explanations/{explanationId}"
	path = strings.ReplaceAll(path, "{"+"explanationId"+"}", url.PathEscape(fmt.Sprint(explanationId)))

	query := url.Values{}
	var out *AdherenceExplanationResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementAdherenceExplanationsJob calls the GET /api/v2/workforcemanagement/adherence/explanations/jobs/{jobId} endpoint.
// Query the status of an adherence explanation operation. Only the user who started the operation can query the status
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementAdherenceExplanationsJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AdherenceExplanationJob, error) {
	path := "/api/v2/workforcemanagement/adherence/explanations/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AdherenceExplanationJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementAdherenceHistoricalBulkJob calls the GET /api/v2/workforcemanagement/adherence/historical/bulk/jobs/{jobId} endpoint.
// Request to fetch the status of the historical adherence bulk job. Only the user who started the operation can query the status
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementAdherenceHistoricalBulkJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*WfmHistoricalAdherenceBulkResponse, error) {
	path := "/api/v2/workforcemanagement/adherence/historical/bulk/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *WfmHistoricalAdherenceBulkResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementAdherenceHistoricalJob calls the GET /api/v2/workforcemanagement/adherence/historical/jobs/{jobId} endpoint.
// Query the status of a historical adherence request operation. Only the user who started the operation can query the status
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementAdherenceHistoricalJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*WfmHistoricalAdherenceResponse, error) {
	path := "/api/v2/workforcemanagement/adherence/historical/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *WfmHistoricalAdherenceResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementAgentAdherenceAdjustment calls the GET /api/v2/workforcemanagement/agents/{agentId}/adherence/adjustments/{adjustmentId} endpoint.
// Get an adherence adjustment for the requested agent
func GetWorkforcemanagementAgentAdherenceAdjustment(
	ctx context.Context,
	c *client.Client,
	agentId string,
	adjustmentId string,
) (*AdherenceAdjustment, error) {
	path := "/api/v2/workforcemanagement/agents/{agentId}/adherence/adjustments/{adjustmentId}"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))
	path = strings.ReplaceAll(path, "{"+"adjustmentId"+"}", url.PathEscape(fmt.Sprint(adjustmentId)))

	query := url.Values{}
	var out *AdherenceAdjustment
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementAgentAdherenceExplanation calls the GET /api/v2/workforcemanagement/agents/{agentId}/adherence/explanations/{explanationId} endpoint.
// Get an adherence explanation
func GetWorkforcemanagementAgentAdherenceExplanation(
	ctx context.Context,
	c *client.Client,
	agentId string,
	explanationId string,
) (*AdherenceExplanationResponse, error) {
	path := "/api/v2/workforcemanagement/agents/{agentId}/adherence/explanations/{explanationId}"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))
	path = strings.ReplaceAll(path, "{"+"explanationId"+"}", url.PathEscape(fmt.Sprint(explanationId)))

	query := url.Values{}
	var out *AdherenceExplanationResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementAgentManagementunit calls the GET /api/v2/workforcemanagement/agents/{agentId}/managementunit endpoint.
// Get the management unit to which the agent belongs
func GetWorkforcemanagementAgentManagementunit(
	ctx context.Context,
	c *client.Client,
	agentId string,
) (*AgentManagementUnitReference, error) {
	path := "/api/v2/workforcemanagement/agents/{agentId}/managementunit"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))

	query := url.Values{}
	var out *AgentManagementUnitReference
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementAgentsMeAdherenceHistoricalJob calls the GET /api/v2/workforcemanagement/agents/me/adherence/historical/jobs/{jobId} endpoint.
// Request to fetch the status of the agent adherence job. Only the user who started the operation can query the status
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementAgentsMeAdherenceHistoricalJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*WfmAgentHistoricalAdherenceResponse, error) {
	path := "/api/v2/workforcemanagement/agents/me/adherence/historical/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *WfmAgentHistoricalAdherenceResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementAgentsMeManagementunit calls the GET /api/v2/workforcemanagement/agents/me/managementunit endpoint.
// Get the management unit to which the currently logged in agent belongs
func GetWorkforcemanagementAgentsMeManagementunit(
	ctx context.Context,
	c *client.Client,
) (*AgentManagementUnitReference, error) {
	path := "/api/v2/workforcemanagement/agents/me/managementunit"

	query := url.Values{}
	var out *AgentManagementUnitReference
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementAlternativeshiftsOffersJob calls the GET /api/v2/workforcemanagement/alternativeshifts/offers/jobs/{jobId} endpoint.
// Query the status of an alternative shift offers operation. Only the user who started the operation can query the status
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementAlternativeshiftsOffersJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AlternativeShiftJobResponse, error) {
	path := "/api/v2/workforcemanagement/alternativeshifts/offers/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AlternativeShiftJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementAlternativeshiftsOffersSearchJob calls the GET /api/v2/workforcemanagement/alternativeshifts/offers/search/jobs/{jobId} endpoint.
// Query the status of an alternative shift search offers operation. Only the user who started the operation can query the status
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementAlternativeshiftsOffersSearchJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AlternativeShiftJobResponse, error) {
	path := "/api/v2/workforcemanagement/alternativeshifts/offers/search/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AlternativeShiftJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementAlternativeshiftsSettings calls the GET /api/v2/workforcemanagement/alternativeshifts/settings endpoint.
// Get alternative shifts settings from the current logged in agent’s business unit
func GetWorkforcemanagementAlternativeshiftsSettings(
	ctx context.Context,
	c *client.Client,
) (*AlternativeShiftBuSettingsResponse, error) {
	path := "/api/v2/workforcemanagement/alternativeshifts/settings"

	query := url.Values{}
	var out *AlternativeShiftBuSettingsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementAlternativeshiftsTrade calls the GET /api/v2/workforcemanagement/alternativeshifts/trades/{tradeId} endpoint.
// Get my alternative shift trade by trade ID
func GetWorkforcemanagementAlternativeshiftsTrade(
	ctx context.Context,
	c *client.Client,
	tradeId string,
) (*AlternativeShiftTradeResponse, error) {
	path := "/api/v2/workforcemanagement/alternativeshifts/trades/{tradeId}"
	path = strings.ReplaceAll(path, "{"+"tradeId"+"}", url.PathEscape(fmt.Sprint(tradeId)))

	query := url.Values{}
	var out *AlternativeShiftTradeResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementAlternativeshiftsTradesOptions struct {
	ForceAsync *bool
}

// GetWorkforcemanagementAlternativeshiftsTrades calls the GET /api/v2/workforcemanagement/alternativeshifts/trades endpoint.
// Get a list of my alternative shifts trades
func GetWorkforcemanagementAlternativeshiftsTrades(
	ctx context.Context,
	c *client.Client,
	opts *GetWorkforcemanagementAlternativeshiftsTradesOptions,
) (*ListAlternativeShiftTradesResponse, error) {
	path := "/api/v2/workforcemanagement/alternativeshifts/trades"

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
	}
	var out *ListAlternativeShiftTradesResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementAlternativeshiftsTradesJob calls the GET /api/v2/workforcemanagement/alternativeshifts/trades/jobs/{jobId} endpoint.
// Query the status of an alternative shift trades operation. Only the user who started the operation can query the status
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementAlternativeshiftsTradesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AlternativeShiftJobResponse, error) {
	path := "/api/v2/workforcemanagement/alternativeshifts/trades/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AlternativeShiftJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementAlternativeshiftsTradesStateJob calls the GET /api/v2/workforcemanagement/alternativeshifts/trades/state/jobs/{jobId} endpoint.
// Query the status of an alternative shift trade state operation. Only the user who started the operation can query the status
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementAlternativeshiftsTradesStateJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*AlternativeShiftJobResponse, error) {
	path := "/api/v2/workforcemanagement/alternativeshifts/trades/state/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AlternativeShiftJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitOptions struct {
	Expand                                    []string
	IncludeSchedulingDefaultMessageSeverities *bool
}

// GetWorkforcemanagementBusinessunit calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId} endpoint.
// Get business unit
//
// Expanding "settings" will retrieve all settings.  All other expands will retrieve only the requested settings field(s).
func GetWorkforcemanagementBusinessunit(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	opts *GetWorkforcemanagementBusinessunitOptions,
) (*BusinessUnitResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.IncludeSchedulingDefaultMessageSeverities != nil {
			query.Set("includeSchedulingDefaultMessageSeverities", fmt.Sprint(*opts.IncludeSchedulingDefaultMessageSeverities))
		}
	}
	var out *BusinessUnitResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitActivitycode calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/activitycodes/{activityCodeId} endpoint.
// Get an activity code
func GetWorkforcemanagementBusinessunitActivitycode(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	activityCodeId string,
) (*BusinessUnitActivityCode, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activitycodes/{activityCodeId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"activityCodeId"+"}", url.PathEscape(fmt.Sprint(activityCodeId)))

	query := url.Values{}
	var out *BusinessUnitActivityCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitActivitycodesOptions struct {
	ForceDownloadService *bool
}

// GetWorkforcemanagementBusinessunitActivitycodes calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/activitycodes endpoint.
// Get activity codes
func GetWorkforcemanagementBusinessunitActivitycodes(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	opts *GetWorkforcemanagementBusinessunitActivitycodesOptions,
) (*BusinessUnitActivityCodeListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activitycodes"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *BusinessUnitActivityCodeListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitActivityplan calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId} endpoint.
// Get an activity plan
func GetWorkforcemanagementBusinessunitActivityplan(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	activityPlanId string,
) (*ActivityPlanResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"activityPlanId"+"}", url.PathEscape(fmt.Sprint(activityPlanId)))

	query := url.Values{}
	var out *ActivityPlanResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitActivityplanDeletionsJob calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/deletions/jobs/{jobId} endpoint.
// Gets an activity plan deletion job
func GetWorkforcemanagementBusinessunitActivityplanDeletionsJob(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	activityPlanId string,
	jobId string,
) (*ActivityPlanJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/deletions/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"activityPlanId"+"}", url.PathEscape(fmt.Sprint(activityPlanId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ActivityPlanJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitActivityplanJobs calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/jobs endpoint.
// Gets the latest job for an activity plan in the business unit
func GetWorkforcemanagementBusinessunitActivityplanJobs(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	activityPlanId string,
) (*ActivityPlanJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/jobs"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"activityPlanId"+"}", url.PathEscape(fmt.Sprint(activityPlanId)))

	query := url.Values{}
	var out *ActivityPlanJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitActivityplanOccurrence calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/occurrences/{occurrenceId} endpoint.
// Get a specific occurrence for the activity plan
func GetWorkforcemanagementBusinessunitActivityplanOccurrence(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	activityPlanId string,
	occurrenceId string,
) (*ActivityPlanOccurrenceResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/occurrences/{occurrenceId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"activityPlanId"+"}", url.PathEscape(fmt.Sprint(activityPlanId)))
	path = strings.ReplaceAll(path, "{"+"occurrenceId"+"}", url.PathEscape(fmt.Sprint(occurrenceId)))

	query := url.Values{}
	var out *ActivityPlanOccurrenceResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitActivityplanOccurrenceDeletionsJob calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/occurrences/{occurrenceId}/deletions/jobs/{jobId} endpoint.
// Gets an occurrence deletion job
func GetWorkforcemanagementBusinessunitActivityplanOccurrenceDeletionsJob(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	activityPlanId string,
	occurrenceId string,
	jobId string,
) (*ActivityPlanJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/occurrences/{occurrenceId}/deletions/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"activityPlanId"+"}", url.PathEscape(fmt.Sprint(activityPlanId)))
	path = strings.ReplaceAll(path, "{"+"occurrenceId"+"}", url.PathEscape(fmt.Sprint(occurrenceId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ActivityPlanJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitActivityplanOccurrenceSessionUsersDeletionsJob calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/occurrences/{occurrenceId}/sessions/{sessionId}/users/deletions/jobs/{jobId} endpoint.
// Gets a session users deletion job
func GetWorkforcemanagementBusinessunitActivityplanOccurrenceSessionUsersDeletionsJob(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	activityPlanId string,
	occurrenceId string,
	sessionId string,
	jobId string,
) (*ActivityPlanJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/occurrences/{occurrenceId}/sessions/{sessionId}/users/deletions/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"activityPlanId"+"}", url.PathEscape(fmt.Sprint(activityPlanId)))
	path = strings.ReplaceAll(path, "{"+"occurrenceId"+"}", url.PathEscape(fmt.Sprint(occurrenceId)))
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ActivityPlanJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitActivityplanOccurrenceSessionsDeletionsJob calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/occurrences/{occurrenceId}/sessions/deletions/jobs/{jobId} endpoint.
// Gets an activity plan sessions deletion job
func GetWorkforcemanagementBusinessunitActivityplanOccurrenceSessionsDeletionsJob(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	activityPlanId string,
	occurrenceId string,
	jobId string,
) (*ActivityPlanJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/occurrences/{occurrenceId}/sessions/deletions/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"activityPlanId"+"}", url.PathEscape(fmt.Sprint(activityPlanId)))
	path = strings.ReplaceAll(path, "{"+"occurrenceId"+"}", url.PathEscape(fmt.Sprint(occurrenceId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ActivityPlanJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitActivityplanOccurrences calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/occurrences endpoint.
// Get all occurrences for an activity plan
func GetWorkforcemanagementBusinessunitActivityplanOccurrences(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	activityPlanId string,
) (*ActivityPlanOccurrenceListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/occurrences"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"activityPlanId"+"}", url.PathEscape(fmt.Sprint(activityPlanId)))

	query := url.Values{}
	var out *ActivityPlanOccurrenceListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitActivityplanOccurrencesDeletionsJob calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/occurrences/deletions/jobs/{jobId} endpoint.
// Gets an occurrences deletion job
func GetWorkforcemanagementBusinessunitActivityplanOccurrencesDeletionsJob(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	activityPlanId string,
	jobId string,
) (*ActivityPlanJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/occurrences/deletions/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"activityPlanId"+"}", url.PathEscape(fmt.Sprint(activityPlanId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ActivityPlanJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitActivityplanRunsJob calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/runs/jobs/{jobId} endpoint.
// Gets an activity plan run job
func GetWorkforcemanagementBusinessunitActivityplanRunsJob(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	activityPlanId string,
	jobId string,
) (*ActivityPlanJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/runs/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"activityPlanId"+"}", url.PathEscape(fmt.Sprint(activityPlanId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ActivityPlanJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitActivityplansOptions struct {
	State *string
}

// GetWorkforcemanagementBusinessunitActivityplans calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans endpoint.
// Get activity plans
func GetWorkforcemanagementBusinessunitActivityplans(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	opts *GetWorkforcemanagementBusinessunitActivityplansOptions,
) (*ActivityPlanListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.State != nil {
			query.Set("state", *opts.State)
		}
	}
	var out *ActivityPlanListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitActivityplansJobs calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/jobs endpoint.
// Gets the latest job for all activity plans in the business unit
func GetWorkforcemanagementBusinessunitActivityplansJobs(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
) (*ActivityPlanJobListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/jobs"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *ActivityPlanJobListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitAdherenceAdjustmentsBulk calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/bulk endpoint.
// Get adherence adjustments in bulk by ID for a business unit
func GetWorkforcemanagementBusinessunitAdherenceAdjustmentsBulk(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	adjustmentIds []string,
) (*AdherenceAdjustmentsListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/bulk"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	for _, v := range adjustmentIds {
		if v != "" {
			query.Add("adjustmentIds", v)
		}
	}
	var out *AdherenceAdjustmentsListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitAdherenceAdjustmentsQueryJob calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/query/jobs/{jobId} endpoint.
// Query the status of an async adherence adjustments query job. Only the user who started the operation can query the status
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementBusinessunitAdherenceAdjustmentsQueryJob(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	jobId string,
) (*BuAdherenceAdjustmentsQueryJob, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/query/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *BuAdherenceAdjustmentsQueryJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitAdherenceAdjustmentsQueryJobs calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/query/jobs endpoint.
// Get query job history for the logged in user.
func GetWorkforcemanagementBusinessunitAdherenceAdjustmentsQueryJobs(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
) (*BuAdherenceAdjustmentsQueryJobsReferenceListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/query/jobs"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *BuAdherenceAdjustmentsQueryJobsReferenceListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncode calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/reasoncodes/{reasonCodeId} endpoint.
// Get an adherence adjustment reason code for a business unit
func GetWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncode(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	reasonCodeId string,
) (*AdherenceAdjustmentsReasonCode, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/reasoncodes/{reasonCodeId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"reasonCodeId"+"}", url.PathEscape(fmt.Sprint(reasonCodeId)))

	query := url.Values{}
	var out *AdherenceAdjustmentsReasonCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodes calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/reasoncodes endpoint.
// Get adherence adjustment reason codes for a business unit
func GetWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodes(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
) (*AdherenceAdjustmentsReasonCodesListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/reasoncodes"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *AdherenceAdjustmentsReasonCodesListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodesBulk calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/reasoncodes/bulk endpoint.
// Get adherence adjustment reason codes in bulk by ID for a business unit. This API can return deleted reason codes.
func GetWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodesBulk(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	ids []string,
) (*AdherenceAdjustmentsReasonCodesListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/reasoncodes/bulk"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	for _, v := range ids {
		if v != "" {
			query.Add("ids", v)
		}
	}
	var out *AdherenceAdjustmentsReasonCodesListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitAdherenceAdjustmentsSettings calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/settings endpoint.
// Get adherence adjustments settings for a business unit
func GetWorkforcemanagementBusinessunitAdherenceAdjustmentsSettings(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
) (*BuAdherenceAdjustmentsSettings, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/settings"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *BuAdherenceAdjustmentsSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitAlternativeshiftsSettings calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/alternativeshifts/settings endpoint.
// Get alternative shifts settings for a business unit
func GetWorkforcemanagementBusinessunitAlternativeshiftsSettings(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
) (*AlternativeShiftBuSettingsResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/alternativeshifts/settings"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *AlternativeShiftBuSettingsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitAlternativeshiftsTrade calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/alternativeshifts/trades/{tradeId} endpoint.
// Get an alternative shifts trade in a business unit for a given trade ID
func GetWorkforcemanagementBusinessunitAlternativeshiftsTrade(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	tradeId string,
) (*AlternativeShiftTradeResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/alternativeshifts/trades/{tradeId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"tradeId"+"}", url.PathEscape(fmt.Sprint(tradeId)))

	query := url.Values{}
	var out *AlternativeShiftTradeResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitAlternativeshiftsTradesSearchJob calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/alternativeshifts/trades/search/jobs/{jobId} endpoint.
// Query the status of an alternative shift search trade operation. Only the user who started the operation can query the status
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementBusinessunitAlternativeshiftsTradesSearchJob(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	jobId string,
) (*BuAlternativeShiftJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/alternativeshifts/trades/search/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *BuAlternativeShiftJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitCapacityplan calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/{capacityPlanId} endpoint.
// Get a capacity plan
func GetWorkforcemanagementBusinessunitCapacityplan(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	capacityPlanId string,
) (*CapacityPlanResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/{capacityPlanId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"capacityPlanId"+"}", url.PathEscape(fmt.Sprint(capacityPlanId)))

	query := url.Values{}
	var out *CapacityPlanResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitCapacityplanForecastOptions struct {
	Granularity *string
}

// GetWorkforcemanagementBusinessunitCapacityplanForecast calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/{capacityPlanId}/forecast endpoint.
// Get a capacity plan's forecast inputs
func GetWorkforcemanagementBusinessunitCapacityplanForecast(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	capacityPlanId string,
	opts *GetWorkforcemanagementBusinessunitCapacityplanForecastOptions,
) (*CapacityPlanForecastInputsResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/{capacityPlanId}/forecast"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"capacityPlanId"+"}", url.PathEscape(fmt.Sprint(capacityPlanId)))

	query := url.Values{}
	if opts != nil {
		if opts.Granularity != nil {
			query.Set("granularity", *opts.Granularity)
		}
	}
	var out *CapacityPlanForecastInputsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocationsOptions struct {
	Granularity *string
}

// GetWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocations calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/{capacityPlanId}/staffinggroupallocations endpoint.
// Get a capacity plan's staffing group allocations
func GetWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocations(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	capacityPlanId string,
	opts *GetWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocationsOptions,
) (*CapacityPlanStaffingGroupAllocationsResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/{capacityPlanId}/staffinggroupallocations"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"capacityPlanId"+"}", url.PathEscape(fmt.Sprint(capacityPlanId)))

	query := url.Values{}
	if opts != nil {
		if opts.Granularity != nil {
			query.Set("granularity", *opts.Granularity)
		}
	}
	var out *CapacityPlanStaffingGroupAllocationsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitCapacityplanStaffingrequirements calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/{capacityPlanId}/staffingrequirements endpoint.
// Get a capacity plan's staffing requirements
func GetWorkforcemanagementBusinessunitCapacityplanStaffingrequirements(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	capacityPlanId string,
) (*CapacityPlanStaffingRequirementResult, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/{capacityPlanId}/staffingrequirements"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"capacityPlanId"+"}", url.PathEscape(fmt.Sprint(capacityPlanId)))

	query := url.Values{}
	var out *CapacityPlanStaffingRequirementResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitCapacityplanningLongtermrequirementsAutomaticbestmethodWeekForecastOptions struct {
	Granularity *string
}

// GetWorkforcemanagementBusinessunitCapacityplanningLongtermrequirementsAutomaticbestmethodWeekForecast calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplanning/longtermrequirements/automaticbestmethod/weeks/{weekDateId}/forecasts/{forecastId} endpoint.
// Get the latest long term staffing requirements for a business unit
func GetWorkforcemanagementBusinessunitCapacityplanningLongtermrequirementsAutomaticbestmethodWeekForecast(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekDateId string,
	forecastId string,
	opts *GetWorkforcemanagementBusinessunitCapacityplanningLongtermrequirementsAutomaticbestmethodWeekForecastOptions,
) (*LongTermRequirementsResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplanning/longtermrequirements/automaticbestmethod/weeks/{weekDateId}/forecasts/{forecastId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekDateId"+"}", url.PathEscape(fmt.Sprint(weekDateId)))
	path = strings.ReplaceAll(path, "{"+"forecastId"+"}", url.PathEscape(fmt.Sprint(forecastId)))

	query := url.Values{}
	if opts != nil {
		if opts.Granularity != nil {
			query.Set("granularity", *opts.Granularity)
		}
	}
	var out *LongTermRequirementsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitCapacityplans calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans endpoint.
// Get list of capacity plans for a business unit
func GetWorkforcemanagementBusinessunitCapacityplans(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
) (*CapacityPlansListResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *CapacityPlansListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitDecisionmetricsJob calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/decisionmetrics/jobs/{jobId} endpoint.
// Gets the status of the given job
func GetWorkforcemanagementBusinessunitDecisionmetricsJob(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	jobId string,
) (*DecisionMetricsUpdateJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/decisionmetrics/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *DecisionMetricsUpdateJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitIntradayPlanninggroups calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/intraday/planninggroups endpoint.
// Get intraday planning groups for the given date
func GetWorkforcemanagementBusinessunitIntradayPlanninggroups(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	date string,
) (*WfmIntradayPlanningGroupListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/intraday/planninggroups"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if date != "" {
		query.Set("date", date)
	}
	var out *WfmIntradayPlanningGroupListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportForecastJob calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/mainforecast/continuousforecast/session/export/forecast/jobs/{jobId} endpoint.
// Get status of the session export job
func GetWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportForecastJob(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	jobId string,
) (*AggregatedSessionExportJobStatus, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/mainforecast/continuousforecast/session/export/forecast/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AggregatedSessionExportJobStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportHistoricalJob calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/mainforecast/continuousforecast/session/export/historical/jobs/{jobId} endpoint.
// Get status of the historical export job
func GetWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportHistoricalJob(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	jobId string,
) (*AggregatedHistoricalExportJobStatus, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/mainforecast/continuousforecast/session/export/historical/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AggregatedHistoricalExportJobStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportSnapshotJob calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/mainforecast/continuousforecast/session/export/snapshot/jobs/{jobId} endpoint.
// Get status of the snapshot export job
func GetWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportSnapshotJob(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	jobId string,
) (*AggregatedSnapshotExportJobStatus, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/mainforecast/continuousforecast/session/export/snapshot/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AggregatedSnapshotExportJobStatus
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitManagementunitsOptions struct {
	Feature    *string
	DivisionId *string
}

// GetWorkforcemanagementBusinessunitManagementunits calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/managementunits endpoint.
// Get all authorized management units in the business unit
func GetWorkforcemanagementBusinessunitManagementunits(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	opts *GetWorkforcemanagementBusinessunitManagementunitsOptions,
) (*ManagementUnitListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/managementunits"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.Feature != nil {
			query.Set("feature", *opts.Feature)
		}
		if opts.DivisionId != nil {
			query.Set("divisionId", *opts.DivisionId)
		}
	}
	var out *ManagementUnitListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitMinimumstaffingSettings calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/minimumstaffing/settings endpoint.
// Get minimum staffing settings for a business unit
func GetWorkforcemanagementBusinessunitMinimumstaffingSettings(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
) (*MinimumStaffingResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/minimumstaffing/settings"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *MinimumStaffingResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitOpportunityOptions struct {
	Expand *string
}

// GetWorkforcemanagementBusinessunitOpportunity calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/opportunities/{opportunityId} endpoint.
// Get opportunity details
func GetWorkforcemanagementBusinessunitOpportunity(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	opportunityId string,
	opts *GetWorkforcemanagementBusinessunitOpportunityOptions,
) (*OpportunityResultWithAgentIds, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/opportunities/{opportunityId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"opportunityId"+"}", url.PathEscape(fmt.Sprint(opportunityId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *OpportunityResultWithAgentIds
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitPlanninggroup calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/planninggroups/{planningGroupId} endpoint.
// Get a planning group
func GetWorkforcemanagementBusinessunitPlanninggroup(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	planningGroupId string,
) (*PlanningGroup, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/planninggroups/{planningGroupId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"planningGroupId"+"}", url.PathEscape(fmt.Sprint(planningGroupId)))

	query := url.Values{}
	var out *PlanningGroup
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitPlanninggroups calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/planninggroups endpoint.
// Gets list of planning groups
func GetWorkforcemanagementBusinessunitPlanninggroups(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
) (*PlanningGroupList, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/planninggroups"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *PlanningGroupList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitSchedulebid calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId} endpoint.
// Get a schedule bid
func GetWorkforcemanagementBusinessunitSchedulebid(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
) (*ScheduleBid, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))

	query := url.Values{}
	var out *ScheduleBid
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitSchedulebidGroup calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId}/groups/{bidGroupId} endpoint.
// Get a schedule bid group
func GetWorkforcemanagementBusinessunitSchedulebidGroup(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
	bidGroupId string,
) (*ScheduleBidGroupResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId}/groups/{bidGroupId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))
	path = strings.ReplaceAll(path, "{"+"bidGroupId"+"}", url.PathEscape(fmt.Sprint(bidGroupId)))

	query := url.Values{}
	var out *ScheduleBidGroupResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitSchedulebidGroupPreferencesOptions struct {
	ForceDownloadService *bool
	Expand               []string
}

// GetWorkforcemanagementBusinessunitSchedulebidGroupPreferences calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId}/groups/{bidGroupId}/preferences endpoint.
// Get agents schedule bid preferences for a bid group
func GetWorkforcemanagementBusinessunitSchedulebidGroupPreferences(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
	bidGroupId string,
	opts *GetWorkforcemanagementBusinessunitSchedulebidGroupPreferencesOptions,
) (*AdminAgentScheduleBidPreferenceResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId}/groups/{bidGroupId}/preferences"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))
	path = strings.ReplaceAll(path, "{"+"bidGroupId"+"}", url.PathEscape(fmt.Sprint(bidGroupId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *AdminAgentScheduleBidPreferenceResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitSchedulebidGroupsSummary calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId}/groups/summary endpoint.
// Get summary of bid groups that belong to a schedule bid
func GetWorkforcemanagementBusinessunitSchedulebidGroupsSummary(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
) (*ScheduleBidGroupSummaryList, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId}/groups/summary"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))

	query := url.Values{}
	var out *ScheduleBidGroupSummaryList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitSchedulebids calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids endpoint.
// Get list of schedule bids
func GetWorkforcemanagementBusinessunitSchedulebids(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
) (*ScheduleBidListResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *ScheduleBidListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitSchedulerSettings calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/scheduler/settings endpoint.
// Get scheduler settings for a business unit
func GetWorkforcemanagementBusinessunitSchedulerSettings(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
) (*BuSchedulerSettingsResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/scheduler/settings"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *BuSchedulerSettingsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitSchedulingRun calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/scheduling/runs/{runId} endpoint.
// Get a scheduling run
func GetWorkforcemanagementBusinessunitSchedulingRun(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	runId string,
) (*BuScheduleRun, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/scheduling/runs/{runId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"runId"+"}", url.PathEscape(fmt.Sprint(runId)))

	query := url.Values{}
	var out *BuScheduleRun
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitSchedulingRunResult calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/scheduling/runs/{runId}/result endpoint.
// Get the result of a rescheduling operation
func GetWorkforcemanagementBusinessunitSchedulingRunResult(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	runId string,
	managementUnitIds []string,
	expand []string,
) (*BuRescheduleResult, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/scheduling/runs/{runId}/result"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"runId"+"}", url.PathEscape(fmt.Sprint(runId)))

	query := url.Values{}
	for _, v := range managementUnitIds {
		if v != "" {
			query.Add("managementUnitIds", v)
		}
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *BuRescheduleResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitSchedulingRuns calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/scheduling/runs endpoint.
// Get the list of scheduling runs
func GetWorkforcemanagementBusinessunitSchedulingRuns(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
) (*BuScheduleRunListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/scheduling/runs"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *BuScheduleRunListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitServicegoaltemplateOptions struct {
	Expand []string
}

// GetWorkforcemanagementBusinessunitServicegoaltemplate calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/servicegoaltemplates/{serviceGoalTemplateId} endpoint.
// Get a service goal template
func GetWorkforcemanagementBusinessunitServicegoaltemplate(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	serviceGoalTemplateId string,
	opts *GetWorkforcemanagementBusinessunitServicegoaltemplateOptions,
) (*ServiceGoalTemplate, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/servicegoaltemplates/{serviceGoalTemplateId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"serviceGoalTemplateId"+"}", url.PathEscape(fmt.Sprint(serviceGoalTemplateId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *ServiceGoalTemplate
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitServicegoaltemplatesOptions struct {
	Expand []string
}

// GetWorkforcemanagementBusinessunitServicegoaltemplates calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/servicegoaltemplates endpoint.
// Gets list of service goal templates
func GetWorkforcemanagementBusinessunitServicegoaltemplates(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	opts *GetWorkforcemanagementBusinessunitServicegoaltemplatesOptions,
) (*ServiceGoalTemplateList, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/servicegoaltemplates"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *ServiceGoalTemplateList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitShifttradingTradesEvaluateJob calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/shifttrading/trades/evaluate/jobs/{jobId} endpoint.
// View results of the evaluate shift trades in a management unit per week operation. Only the user who started the operation can query the status
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementBusinessunitShifttradingTradesEvaluateJob(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	jobId string,
) (*ShiftTradeEvaluateTradesBuJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/shifttrading/trades/evaluate/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ShiftTradeEvaluateTradesBuJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitShifttradingTradesQueryJob calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/shifttrading/trades/query/jobs/{jobId} endpoint.
// View results of the query shift trades in a management unit per user operation. Only the user who started the operation can query the status
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementBusinessunitShifttradingTradesQueryJob(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	jobId string,
) (*ShiftTradeQueryTradesBuJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/shifttrading/trades/query/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ShiftTradeQueryTradesBuJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitShifttradingTradesStateBulkJob calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/shifttrading/trades/state/bulk/jobs/{jobId} endpoint.
// View results of bulk update trades states operation. Only the user who started the operation can query the status.
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementBusinessunitShifttradingTradesStateBulkJob(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	jobId string,
) (*ShiftTradeBulkUpdateTradeStateBuJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/shifttrading/trades/state/bulk/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ShiftTradeBulkUpdateTradeStateBuJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitShifttradingUnmatchedSearchJob calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/shifttrading/unmatched/search/jobs/{jobId} endpoint.
// View result of potential shift trade matches for the current user. Only the user who started the operation can query the status
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementBusinessunitShifttradingUnmatchedSearchJob(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	jobId string,
) (*ShiftTradeSearchUnmatchedTradesBuJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/shifttrading/unmatched/search/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ShiftTradeSearchUnmatchedTradesBuJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitShifttradingWeeksSummaryJob calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/shifttrading/weeks/summary/jobs/{jobId} endpoint.
// View results of the retrieve the summary of shift trades in a matched state per week operation. Only the user who started the operation can query the status
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementBusinessunitShifttradingWeeksSummaryJob(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	jobId string,
) (*ShiftTradeQueryWeekSummariesBuJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/shifttrading/weeks/summary/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ShiftTradeQueryWeekSummariesBuJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitStaffinggroup calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/staffinggroups/{staffingGroupId} endpoint.
// Gets a staffing group
func GetWorkforcemanagementBusinessunitStaffinggroup(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	staffingGroupId string,
) (*StaffingGroupResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/staffinggroups/{staffingGroupId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"staffingGroupId"+"}", url.PathEscape(fmt.Sprint(staffingGroupId)))

	query := url.Values{}
	var out *StaffingGroupResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitStaffinggroupsOptions struct {
	ManagementUnitId     *string
	ForceDownloadService *bool
}

// GetWorkforcemanagementBusinessunitStaffinggroups calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/staffinggroups endpoint.
// Gets a list of staffing groups
func GetWorkforcemanagementBusinessunitStaffinggroups(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	opts *GetWorkforcemanagementBusinessunitStaffinggroupsOptions,
) (*StaffingGroupListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/staffinggroups"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.ManagementUnitId != nil {
			query.Set("managementUnitId", *opts.ManagementUnitId)
		}
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *StaffingGroupListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitTimeofflimit calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId} endpoint.
// Gets a time-off limit object
//
// Returns properties of time-off limit object, but not daily values
func GetWorkforcemanagementBusinessunitTimeofflimit(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	timeOffLimitId string,
) (*BuTimeOffLimitResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"timeOffLimitId"+"}", url.PathEscape(fmt.Sprint(timeOffLimitId)))

	query := url.Values{}
	var out *BuTimeOffLimitResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitTimeofflimitGranularityconversionJob calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId}/granularityconversion/jobs/{jobId} endpoint.
// Query the convert time-off limit granularity job operation. Only the user who started the operation can query the status.
func GetWorkforcemanagementBusinessunitTimeofflimitGranularityconversionJob(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	timeOffLimitId string,
	jobId string,
) (*BuConvertTimeOffLimitGranularityJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId}/granularityconversion/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"timeOffLimitId"+"}", url.PathEscape(fmt.Sprint(timeOffLimitId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *BuConvertTimeOffLimitGranularityJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitTimeofflimitGranularityconversionJobsOptions struct {
	Statuses *string
}

// GetWorkforcemanagementBusinessunitTimeofflimitGranularityconversionJobs calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId}/granularityconversion/jobs endpoint.
// Query the list of convert time-off limit granularity job operation.
func GetWorkforcemanagementBusinessunitTimeofflimitGranularityconversionJobs(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	timeOffLimitId string,
	opts *GetWorkforcemanagementBusinessunitTimeofflimitGranularityconversionJobsOptions,
) (*BuConvertTimeOffGranularityLimitJobListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId}/granularityconversion/jobs"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"timeOffLimitId"+"}", url.PathEscape(fmt.Sprint(timeOffLimitId)))

	query := url.Values{}
	if opts != nil {
		if opts.Statuses != nil {
			query.Set("statuses", *opts.Statuses)
		}
	}
	var out *BuConvertTimeOffGranularityLimitJobListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitTimeofflimitsOptions struct {
	ManagementUnitId *string
}

// GetWorkforcemanagementBusinessunitTimeofflimits calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits endpoint.
// Gets a list of time-off limit objects
func GetWorkforcemanagementBusinessunitTimeofflimits(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	opts *GetWorkforcemanagementBusinessunitTimeofflimitsOptions,
) (*BuTimeOffLimitListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.ManagementUnitId != nil {
			query.Set("managementUnitId", *opts.ManagementUnitId)
		}
	}
	var out *BuTimeOffLimitListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitTimeoffplan calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeoffplans/{timeOffPlanId} endpoint.
// Gets a time-off plan
func GetWorkforcemanagementBusinessunitTimeoffplan(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	timeOffPlanId string,
) (*BuTimeOffPlanResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/timeoffplans/{timeOffPlanId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"timeOffPlanId"+"}", url.PathEscape(fmt.Sprint(timeOffPlanId)))

	query := url.Values{}
	var out *BuTimeOffPlanResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitTimeoffplansOptions struct {
	ManagementUnitId     *string
	ForceDownloadService *bool
	Expand               []string
}

// GetWorkforcemanagementBusinessunitTimeoffplans calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeoffplans endpoint.
// Gets a list of time-off plans
func GetWorkforcemanagementBusinessunitTimeoffplans(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	opts *GetWorkforcemanagementBusinessunitTimeoffplansOptions,
) (*BuTimeOffPlanListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/timeoffplans"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.ManagementUnitId != nil {
			query.Set("managementUnitId", *opts.ManagementUnitId)
		}
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *BuTimeOffPlanListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitUsersOptions struct {
	ManagementUnitIds []string
}

// GetWorkforcemanagementBusinessunitUsers calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/users endpoint.
// Get users in the business unit
func GetWorkforcemanagementBusinessunitUsers(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	opts *GetWorkforcemanagementBusinessunitUsersOptions,
) (*BuUserListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/users"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.ManagementUnitIds {
			if v != "" {
				query.Add("managementUnitIds", v)
			}
		}
	}
	var out *BuUserListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitWeekScheduleOptions struct {
	Expand *string
}

// GetWorkforcemanagementBusinessunitWeekSchedule calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId} endpoint.
// Get the metadata for the schedule, describing which management units and agents are in the scheduleSchedule data can then be loaded with the query route
func GetWorkforcemanagementBusinessunitWeekSchedule(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekId string,
	scheduleId string,
	opts *GetWorkforcemanagementBusinessunitWeekScheduleOptions,
) (*BuScheduleMetadata, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekId"+"}", url.PathEscape(fmt.Sprint(weekId)))
	path = strings.ReplaceAll(path, "{"+"scheduleId"+"}", url.PathEscape(fmt.Sprint(scheduleId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *BuScheduleMetadata
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitWeekScheduleGenerationresults calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/generationresults endpoint.
// Get the generation results for a generated schedule
func GetWorkforcemanagementBusinessunitWeekScheduleGenerationresults(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekId string,
	scheduleId string,
) (*ScheduleGenerationResult, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/generationresults"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekId"+"}", url.PathEscape(fmt.Sprint(weekId)))
	path = strings.ReplaceAll(path, "{"+"scheduleId"+"}", url.PathEscape(fmt.Sprint(scheduleId)))

	query := url.Values{}
	var out *ScheduleGenerationResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitWeekScheduleHeadcountforecastOptions struct {
	ForceDownload *bool
}

// GetWorkforcemanagementBusinessunitWeekScheduleHeadcountforecast calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/headcountforecast endpoint.
// Get the headcount forecast by planning group for the schedule
func GetWorkforcemanagementBusinessunitWeekScheduleHeadcountforecast(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekId string,
	scheduleId string,
	opts *GetWorkforcemanagementBusinessunitWeekScheduleHeadcountforecastOptions,
) (*BuHeadcountForecastResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/headcountforecast"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekId"+"}", url.PathEscape(fmt.Sprint(weekId)))
	path = strings.ReplaceAll(path, "{"+"scheduleId"+"}", url.PathEscape(fmt.Sprint(scheduleId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceDownload != nil {
			query.Set("forceDownload", fmt.Sprint(*opts.ForceDownload))
		}
	}
	var out *BuHeadcountForecastResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitWeekScheduleHistoryAgent calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/history/agents/{agentId} endpoint.
// Loads agent's schedule history.
func GetWorkforcemanagementBusinessunitWeekScheduleHistoryAgent(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekId string,
	scheduleId string,
	agentId string,
) (*BuAgentScheduleHistoryResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/history/agents/{agentId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekId"+"}", url.PathEscape(fmt.Sprint(weekId)))
	path = strings.ReplaceAll(path, "{"+"scheduleId"+"}", url.PathEscape(fmt.Sprint(scheduleId)))
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))

	query := url.Values{}
	var out *BuAgentScheduleHistoryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitWeekSchedulePerformancepredictions calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/performancepredictions endpoint.
// Get the performance prediction for the associated schedule
func GetWorkforcemanagementBusinessunitWeekSchedulePerformancepredictions(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekId string,
	scheduleId string,
) (*PerformancePredictionResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/performancepredictions"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekId"+"}", url.PathEscape(fmt.Sprint(weekId)))
	path = strings.ReplaceAll(path, "{"+"scheduleId"+"}", url.PathEscape(fmt.Sprint(scheduleId)))

	query := url.Values{}
	var out *PerformancePredictionResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitWeekSchedulePerformancepredictionsRecalculation calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/performancepredictions/recalculations/{recalculationId} endpoint.
// Get recalculated performance prediction result
func GetWorkforcemanagementBusinessunitWeekSchedulePerformancepredictionsRecalculation(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekId string,
	scheduleId string,
	recalculationId string,
) (*PerformancePredictionRecalculationResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/performancepredictions/recalculations/{recalculationId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekId"+"}", url.PathEscape(fmt.Sprint(weekId)))
	path = strings.ReplaceAll(path, "{"+"scheduleId"+"}", url.PathEscape(fmt.Sprint(scheduleId)))
	path = strings.ReplaceAll(path, "{"+"recalculationId"+"}", url.PathEscape(fmt.Sprint(recalculationId)))

	query := url.Values{}
	var out *PerformancePredictionRecalculationResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitWeekSchedulesOptions struct {
	EarliestWeekDate     *string
	LatestWeekDate       *string
	IncludeOnlyPublished *bool
	Expand               *string
}

// GetWorkforcemanagementBusinessunitWeekSchedules calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules endpoint.
// Get the list of week schedules for the specified week
//
// Use "recent" (without quotes) for the `weekId` path parameter to fetch all schedules for up to +/- 26 weeks from the current date. Response will include any schedule which spans the specified week
func GetWorkforcemanagementBusinessunitWeekSchedules(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekId string,
	opts *GetWorkforcemanagementBusinessunitWeekSchedulesOptions,
) (*BuScheduleListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekId"+"}", url.PathEscape(fmt.Sprint(weekId)))

	query := url.Values{}
	if opts != nil {
		if opts.EarliestWeekDate != nil {
			query.Set("earliestWeekDate", *opts.EarliestWeekDate)
		}
		if opts.LatestWeekDate != nil {
			query.Set("latestWeekDate", *opts.LatestWeekDate)
		}
		if opts.IncludeOnlyPublished != nil {
			query.Set("includeOnlyPublished", fmt.Sprint(*opts.IncludeOnlyPublished))
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *BuScheduleListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitWeekShorttermforecastOptions struct {
	Expand []string
}

// GetWorkforcemanagementBusinessunitWeekShorttermforecast calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/{forecastId} endpoint.
// Get a short term forecast
func GetWorkforcemanagementBusinessunitWeekShorttermforecast(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekDateId string,
	forecastId string,
	opts *GetWorkforcemanagementBusinessunitWeekShorttermforecastOptions,
) (*BuShortTermForecast, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/{forecastId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekDateId"+"}", url.PathEscape(fmt.Sprint(weekDateId)))
	path = strings.ReplaceAll(path, "{"+"forecastId"+"}", url.PathEscape(fmt.Sprint(forecastId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *BuShortTermForecast
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitWeekShorttermforecastDataOptions struct {
	WeekNumber           *int
	ForceDownloadService *bool
}

// GetWorkforcemanagementBusinessunitWeekShorttermforecastData calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/{forecastId}/data endpoint.
// Get the result of a short term forecast calculation
//
// Includes modifications unless you pass the doNotApplyModifications query parameter
func GetWorkforcemanagementBusinessunitWeekShorttermforecastData(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekDateId string,
	forecastId string,
	opts *GetWorkforcemanagementBusinessunitWeekShorttermforecastDataOptions,
) (*BuForecastResultResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/{forecastId}/data"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekDateId"+"}", url.PathEscape(fmt.Sprint(weekDateId)))
	path = strings.ReplaceAll(path, "{"+"forecastId"+"}", url.PathEscape(fmt.Sprint(forecastId)))

	query := url.Values{}
	if opts != nil {
		if opts.WeekNumber != nil {
			query.Set("weekNumber", fmt.Sprint(*opts.WeekNumber))
		}
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *BuForecastResultResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitWeekShorttermforecastGenerationresults calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/{forecastId}/generationresults endpoint.
// Gets the forecast generation results
func GetWorkforcemanagementBusinessunitWeekShorttermforecastGenerationresults(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekDateId string,
	forecastId string,
) (*BuForecastGenerationResult, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/{forecastId}/generationresults"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekDateId"+"}", url.PathEscape(fmt.Sprint(weekDateId)))
	path = strings.ReplaceAll(path, "{"+"forecastId"+"}", url.PathEscape(fmt.Sprint(forecastId)))

	query := url.Values{}
	var out *BuForecastGenerationResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitWeekShorttermforecastLongtermforecastdataOptions struct {
	ForceDownloadService *bool
}

// GetWorkforcemanagementBusinessunitWeekShorttermforecastLongtermforecastdata calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/{forecastId}/longtermforecastdata endpoint.
// Get the result of a long term forecast calculation
//
// Includes modifications unless you pass the doNotApplyModifications query parameter
func GetWorkforcemanagementBusinessunitWeekShorttermforecastLongtermforecastdata(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekDateId string,
	forecastId string,
	opts *GetWorkforcemanagementBusinessunitWeekShorttermforecastLongtermforecastdataOptions,
) (*LongTermForecastResultResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/{forecastId}/longtermforecastdata"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekDateId"+"}", url.PathEscape(fmt.Sprint(weekDateId)))
	path = strings.ReplaceAll(path, "{"+"forecastId"+"}", url.PathEscape(fmt.Sprint(forecastId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *LongTermForecastResultResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitWeekShorttermforecastPlanninggroups calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/{forecastId}/planninggroups endpoint.
// Gets the forecast planning group snapshot
func GetWorkforcemanagementBusinessunitWeekShorttermforecastPlanninggroups(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekDateId string,
	forecastId string,
) (*ForecastPlanningGroupsResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/{forecastId}/planninggroups"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekDateId"+"}", url.PathEscape(fmt.Sprint(weekDateId)))
	path = strings.ReplaceAll(path, "{"+"forecastId"+"}", url.PathEscape(fmt.Sprint(forecastId)))

	query := url.Values{}
	var out *ForecastPlanningGroupsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitWeekShorttermforecastStaffingrequirementOptions struct {
	WeekNumbers []string
	Expand      []string
}

// GetWorkforcemanagementBusinessunitWeekShorttermforecastStaffingrequirement calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/{forecastId}/staffingrequirement endpoint.
// Get the staffing requirement by planning group for a forecast
func GetWorkforcemanagementBusinessunitWeekShorttermforecastStaffingrequirement(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekDateId string,
	forecastId string,
	opts *GetWorkforcemanagementBusinessunitWeekShorttermforecastStaffingrequirementOptions,
) (*BuForecastStaffingRequirementsResultResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/{forecastId}/staffingrequirement"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekDateId"+"}", url.PathEscape(fmt.Sprint(weekDateId)))
	path = strings.ReplaceAll(path, "{"+"forecastId"+"}", url.PathEscape(fmt.Sprint(forecastId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.WeekNumbers {
			if v != "" {
				query.Add("weekNumbers", v)
			}
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *BuForecastStaffingRequirementsResultResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitWeekShorttermforecasts calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts endpoint.
// Get short term forecasts
//
// Use "recent" (without quotes) for the `weekDateId` path parameter to fetch all forecasts for up to +/- 26 weeks from the current date. Response will include any forecast which spans the specified week
func GetWorkforcemanagementBusinessunitWeekShorttermforecasts(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekDateId string,
) (*BuShortTermForecastListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekDateId"+"}", url.PathEscape(fmt.Sprint(weekDateId)))

	query := url.Values{}
	var out *BuShortTermForecastListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitWorkplanbid calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId} endpoint.
// Get a work plan bid
func GetWorkforcemanagementBusinessunitWorkplanbid(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
) (*WorkPlanBid, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))

	query := url.Values{}
	var out *WorkPlanBid
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitWorkplanbidGroup calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId}/groups/{bidGroupId} endpoint.
// Get a bid group by bid group Id
func GetWorkforcemanagementBusinessunitWorkplanbidGroup(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
	bidGroupId string,
) (*WorkPlanBidGroupResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId}/groups/{bidGroupId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))
	path = strings.ReplaceAll(path, "{"+"bidGroupId"+"}", url.PathEscape(fmt.Sprint(bidGroupId)))

	query := url.Values{}
	var out *WorkPlanBidGroupResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitWorkplanbidGroupPreferences calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId}/groups/{bidGroupId}/preferences endpoint.
// Gets the work plan preferences of all the agents in the work plan bid group
func GetWorkforcemanagementBusinessunitWorkplanbidGroupPreferences(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
	bidGroupId string,
) (*AdminAgentWorkPlanPreferenceResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId}/groups/{bidGroupId}/preferences"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))
	path = strings.ReplaceAll(path, "{"+"bidGroupId"+"}", url.PathEscape(fmt.Sprint(bidGroupId)))

	query := url.Values{}
	var out *AdminAgentWorkPlanPreferenceResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitWorkplanbidGroupsSummary calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId}/groups/summary endpoint.
// Get summary of bid groups that belong to a work plan bid
func GetWorkforcemanagementBusinessunitWorkplanbidGroupsSummary(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
) (*WorkPlanBidGroupSummaryList, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId}/groups/summary"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))

	query := url.Values{}
	var out *WorkPlanBidGroupSummaryList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementBusinessunitWorkplanbids calls the GET /api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids endpoint.
// Get list of work plan bids
func GetWorkforcemanagementBusinessunitWorkplanbids(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
) (*WorkPlanBidListResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *WorkPlanBidListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitsOptions struct {
	Feature    *string
	DivisionId *string
}

// GetWorkforcemanagementBusinessunits calls the GET /api/v2/workforcemanagement/businessunits endpoint.
// Get business units
func GetWorkforcemanagementBusinessunits(
	ctx context.Context,
	c *client.Client,
	opts *GetWorkforcemanagementBusinessunitsOptions,
) (*BusinessUnitListing, error) {
	path := "/api/v2/workforcemanagement/businessunits"

	query := url.Values{}
	if opts != nil {
		if opts.Feature != nil {
			query.Set("feature", *opts.Feature)
		}
		if opts.DivisionId != nil {
			query.Set("divisionId", *opts.DivisionId)
		}
	}
	var out *BusinessUnitListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementBusinessunitsDivisionviewsOptions struct {
	DivisionId []string
}

// GetWorkforcemanagementBusinessunitsDivisionviews calls the GET /api/v2/workforcemanagement/businessunits/divisionviews endpoint.
// Get business units across divisions
func GetWorkforcemanagementBusinessunitsDivisionviews(
	ctx context.Context,
	c *client.Client,
	opts *GetWorkforcemanagementBusinessunitsDivisionviewsOptions,
) (*BusinessUnitListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/divisionviews"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *BusinessUnitListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementCalendarDataIcs calls the GET /api/v2/workforcemanagement/calendar/data/ics endpoint.
// Get ics formatted calendar based on shareable link
func GetWorkforcemanagementCalendarDataIcs(
	ctx context.Context,
	c *client.Client,
	calendarId string,
) (string, error) {
	path := "/api/v2/workforcemanagement/calendar/data/ics"

	query := url.Values{}
	if calendarId != "" {
		query.Set("calendarId", calendarId)
	}
	var out string
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementCalendarUrlIcs calls the GET /api/v2/workforcemanagement/calendar/url/ics endpoint.
// Get existing calendar link for the current user
func GetWorkforcemanagementCalendarUrlIcs(
	ctx context.Context,
	c *client.Client,
) (*CalendarUrlResponse, error) {
	path := "/api/v2/workforcemanagement/calendar/url/ics"

	query := url.Values{}
	var out *CalendarUrlResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementHistoricaldataBulkRemoveJob calls the GET /api/v2/workforcemanagement/historicaldata/bulk/remove/jobs/{jobId} endpoint.
// Retrieves delete job status for historical data imports associated with the job id
func GetWorkforcemanagementHistoricaldataBulkRemoveJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*HistoricalImportDeleteFilesJobResponse, error) {
	path := "/api/v2/workforcemanagement/historicaldata/bulk/remove/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *HistoricalImportDeleteFilesJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementHistoricaldataBulkRemoveJobs calls the GET /api/v2/workforcemanagement/historicaldata/bulk/remove/jobs endpoint.
// Retrieves all delete job status for historical data
func GetWorkforcemanagementHistoricaldataBulkRemoveJobs(
	ctx context.Context,
	c *client.Client,
) (*HistoricalImportOverallDeleteStatusResponse, error) {
	path := "/api/v2/workforcemanagement/historicaldata/bulk/remove/jobs"

	query := url.Values{}
	var out *HistoricalImportOverallDeleteStatusResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementHistoricaldataImportstatus calls the GET /api/v2/workforcemanagement/historicaldata/importstatus endpoint.
// Retrieves status of the historical data imports of the organization
func GetWorkforcemanagementHistoricaldataImportstatus(
	ctx context.Context,
	c *client.Client,
) (*HistoricalImportStatusListing, error) {
	path := "/api/v2/workforcemanagement/historicaldata/importstatus"

	query := url.Values{}
	var out *HistoricalImportStatusListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementHistoricaldataImportstatusJobId calls the GET /api/v2/workforcemanagement/historicaldata/importstatus/{jobId} endpoint.
// Retrieves status of the historical data imports associated with job id
func GetWorkforcemanagementHistoricaldataImportstatusJobId(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*HistoricalImportStatusJobResponse, error) {
	path := "/api/v2/workforcemanagement/historicaldata/importstatus/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *HistoricalImportStatusJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementIntegrationsHris calls the GET /api/v2/workforcemanagement/integrations/hris endpoint.
// Get integrations
func GetWorkforcemanagementIntegrationsHris(
	ctx context.Context,
	c *client.Client,
) (*WfmIntegrationListing, error) {
	path := "/api/v2/workforcemanagement/integrations/hris"

	query := url.Values{}
	var out *WfmIntegrationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementIntegrationsHrisTimeofftypesJob calls the GET /api/v2/workforcemanagement/integrations/hris/timeofftypes/jobs/{jobId} endpoint.
// Query the results of time off types job
func GetWorkforcemanagementIntegrationsHrisTimeofftypesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*HrisTimeOffTypesJobResponse, error) {
	path := "/api/v2/workforcemanagement/integrations/hris/timeofftypes/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *HrisTimeOffTypesJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementManagementunitOptions struct {
	Expand []string
}

// GetWorkforcemanagementManagementunit calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId} endpoint.
// Get management unit
//
// settings.shortTermForecasting is deprecated and now lives on the business unit
func GetWorkforcemanagementManagementunit(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	opts *GetWorkforcemanagementManagementunitOptions,
) (*ManagementUnit, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *ManagementUnit
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementManagementunitActivitycodes calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/activitycodes endpoint.
// Deprecated: Instead use /api/v2/workforcemanagement/businessunits/{businessUnitId}/activitycodes. Get the list of activity codes
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetWorkforcemanagementManagementunitActivitycodes(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
) (*ActivityCodeContainer, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/activitycodes"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *ActivityCodeContainer
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementManagementunitAdherenceOptions struct {
	ForceDownloadService *bool
}

// GetWorkforcemanagementManagementunitAdherence calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/adherence endpoint.
// Get a list of user schedule adherence records for the requested management unit
func GetWorkforcemanagementManagementunitAdherence(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	opts *GetWorkforcemanagementManagementunitAdherenceOptions,
) (*UserScheduleAdherenceListing, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/adherence"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *UserScheduleAdherenceListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementManagementunitAgentOptions struct {
	ExcludeCapabilities *bool
	Expand              []string
}

// GetWorkforcemanagementManagementunitAgent calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/agents/{agentId} endpoint.
// Get data for agent in the management unit
func GetWorkforcemanagementManagementunitAgent(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	agentId string,
	opts *GetWorkforcemanagementManagementunitAgentOptions,
) (*WfmAgent, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/agents/{agentId}"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))

	query := url.Values{}
	if opts != nil {
		if opts.ExcludeCapabilities != nil {
			query.Set("excludeCapabilities", fmt.Sprint(*opts.ExcludeCapabilities))
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *WfmAgent
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementManagementunitAgentShifttrades calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/agents/{agentId}/shifttrades endpoint.
// Gets all the shift trades for a given agent
//
// Deprecated. Use new route instead (/businessunits/{businessUnitId}/shifttrading/trades/query/jobs)
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetWorkforcemanagementManagementunitAgentShifttrades(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	agentId string,
) (*ShiftTradeListResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/agents/{agentId}/shifttrades"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))

	query := url.Values{}
	var out *ShiftTradeListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementManagementunitDecisionmetrics calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/decisionmetrics endpoint.
// Gets the decision metrics of all user in given management unit
func GetWorkforcemanagementManagementunitDecisionmetrics(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
) (*DecisionMetricsResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/decisionmetrics"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *DecisionMetricsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementManagementunitSelfscheduleSettings calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/selfschedule/settings endpoint.
// Get admin self-scheduling settings for a management unit
func GetWorkforcemanagementManagementunitSelfscheduleSettings(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
) (*SelfScheduleManagementUnitSettings, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/selfschedule/settings"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *SelfScheduleManagementUnitSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementManagementunitShifttradesMatched calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/shifttrades/matched endpoint.
// Gets a summary of all shift trades in the matched state
//
// Deprecated. Use new route instead (/businessunits/{businessUnitId}/shifttrading/weeks/summary/jobs)
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetWorkforcemanagementManagementunitShifttradesMatched(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
) (*ShiftTradeMatchesSummaryResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/shifttrades/matched"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *ShiftTradeMatchesSummaryResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementManagementunitShifttradesUsers calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/shifttrades/users endpoint.
// Gets list of users available for whom you can send direct shift trade requests
func GetWorkforcemanagementManagementunitShifttradesUsers(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
) (*WfmUserEntityListing, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/shifttrades/users"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *WfmUserEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementManagementunitTimeofflimit calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/timeofflimits/{timeOffLimitId} endpoint.
// Gets a time off limit object
//
// Returns properties of time off limit object, but not daily values. Deprecated: Use /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId} instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetWorkforcemanagementManagementunitTimeofflimit(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	timeOffLimitId string,
) (*TimeOffLimit, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/timeofflimits/{timeOffLimitId}"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"timeOffLimitId"+"}", url.PathEscape(fmt.Sprint(timeOffLimitId)))

	query := url.Values{}
	var out *TimeOffLimit
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementManagementunitTimeofflimits calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/timeofflimits endpoint.
// Gets a list of time off limit objects under management unit.
//
// Currently only one time off limit object is allowed under management unit, so the list contains either 0 or 1 element. Deprecated: Use /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetWorkforcemanagementManagementunitTimeofflimits(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
) (*TimeOffLimitListing, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/timeofflimits"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *TimeOffLimitListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementManagementunitTimeoffplan calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffplans/{timeOffPlanId} endpoint.
// Gets a time off plan. Deprecated: Use /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeoffplans/{timeOffPlanId} instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetWorkforcemanagementManagementunitTimeoffplan(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	timeOffPlanId string,
) (*TimeOffPlan, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffplans/{timeOffPlanId}"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"timeOffPlanId"+"}", url.PathEscape(fmt.Sprint(timeOffPlanId)))

	query := url.Values{}
	var out *TimeOffPlan
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementManagementunitTimeoffplans calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffplans endpoint.
// Gets a list of time off plans. Deprecated: Use /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeoffplans instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetWorkforcemanagementManagementunitTimeoffplans(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
) (*TimeOffPlanListing, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffplans"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *TimeOffPlanListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementManagementunitUserTimeoffrequest calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/users/{userId}/timeoffrequests/{timeOffRequestId} endpoint.
// Get a time off request
func GetWorkforcemanagementManagementunitUserTimeoffrequest(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	userId string,
	timeOffRequestId string,
) (*TimeOffRequestResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/users/{userId}/timeoffrequests/{timeOffRequestId}"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"timeOffRequestId"+"}", url.PathEscape(fmt.Sprint(timeOffRequestId)))

	query := url.Values{}
	var out *TimeOffRequestResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementManagementunitUserTimeoffrequestTimeofflimits calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/users/{userId}/timeoffrequests/{timeOffRequestId}/timeofflimits endpoint.
// Retrieves time off limit, allocated and waitlisted values according to specific time off request
func GetWorkforcemanagementManagementunitUserTimeoffrequestTimeofflimits(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	userId string,
	timeOffRequestId string,
) (*QueryTimeOffLimitValuesResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/users/{userId}/timeoffrequests/{timeOffRequestId}/timeofflimits"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"timeOffRequestId"+"}", url.PathEscape(fmt.Sprint(timeOffRequestId)))

	query := url.Values{}
	var out *QueryTimeOffLimitValuesResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementManagementunitUserTimeoffrequests calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/users/{userId}/timeoffrequests endpoint.
// Get a list of time off requests for a given user
func GetWorkforcemanagementManagementunitUserTimeoffrequests(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	userId string,
) (*TimeOffRequestList, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/users/{userId}/timeoffrequests"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *TimeOffRequestList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementManagementunitUsers calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/users endpoint.
// Get users in the management unit
func GetWorkforcemanagementManagementunitUsers(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
) (*WfmUserEntityListing, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/users"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *WfmUserEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementManagementunitWeekScheduleOptions struct {
	Expand               *string
	ForceDownloadService *bool
}

// GetWorkforcemanagementManagementunitWeekSchedule calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/weeks/{weekId}/schedules/{scheduleId} endpoint.
// Deprecated.  Use the equivalent business unit resource instead. Get a week schedule
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetWorkforcemanagementManagementunitWeekSchedule(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	weekId string,
	scheduleId string,
	opts *GetWorkforcemanagementManagementunitWeekScheduleOptions,
) (*WeekScheduleResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/weeks/{weekId}/schedules/{scheduleId}"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekId"+"}", url.PathEscape(fmt.Sprint(weekId)))
	path = strings.ReplaceAll(path, "{"+"scheduleId"+"}", url.PathEscape(fmt.Sprint(scheduleId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *WeekScheduleResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementManagementunitWeekSchedulesOptions struct {
	IncludeOnlyPublished *bool
	EarliestWeekDate     *string
	LatestWeekDate       *string
}

// GetWorkforcemanagementManagementunitWeekSchedules calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/weeks/{weekId}/schedules endpoint.
// Deprecated.  Use the equivalent business unit resource instead. Get the list of schedules in a week in management unit
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetWorkforcemanagementManagementunitWeekSchedules(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	weekId string,
	opts *GetWorkforcemanagementManagementunitWeekSchedulesOptions,
) (*WeekScheduleListResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/weeks/{weekId}/schedules"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekId"+"}", url.PathEscape(fmt.Sprint(weekId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeOnlyPublished != nil {
			query.Set("includeOnlyPublished", fmt.Sprint(*opts.IncludeOnlyPublished))
		}
		if opts.EarliestWeekDate != nil {
			query.Set("earliestWeekDate", *opts.EarliestWeekDate)
		}
		if opts.LatestWeekDate != nil {
			query.Set("latestWeekDate", *opts.LatestWeekDate)
		}
	}
	var out *WeekScheduleListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementManagementunitWeekShifttradesOptions struct {
	EvaluateMatches        *bool
	IncludeCrossWeekShifts *bool
	ForceDownloadService   *bool
}

// GetWorkforcemanagementManagementunitWeekShifttrades calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/weeks/{weekDateId}/shifttrades endpoint.
// Gets all the shift trades for a given week
//
// Deprecated. Use new route instead (/businessunits/{businessUnitId}/shifttrading/trades/evaluate/jobs)
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetWorkforcemanagementManagementunitWeekShifttrades(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	weekDateId string,
	opts *GetWorkforcemanagementManagementunitWeekShifttradesOptions,
) (*WeekShiftTradeListResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/weeks/{weekDateId}/shifttrades"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekDateId"+"}", url.PathEscape(fmt.Sprint(weekDateId)))

	query := url.Values{}
	if opts != nil {
		if opts.EvaluateMatches != nil {
			query.Set("evaluateMatches", fmt.Sprint(*opts.EvaluateMatches))
		}
		if opts.IncludeCrossWeekShifts != nil {
			query.Set("includeCrossWeekShifts", fmt.Sprint(*opts.IncludeCrossWeekShifts))
		}
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *WeekShiftTradeListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementManagementunitWorkplanOptions struct {
	IncludeOnly []string
}

// GetWorkforcemanagementManagementunitWorkplan calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/workplans/{workPlanId} endpoint.
// Get a work plan
func GetWorkforcemanagementManagementunitWorkplan(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	workPlanId string,
	opts *GetWorkforcemanagementManagementunitWorkplanOptions,
) (*WorkPlan, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/workplans/{workPlanId}"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"workPlanId"+"}", url.PathEscape(fmt.Sprint(workPlanId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.IncludeOnly {
			if v != "" {
				query.Add("includeOnly", v)
			}
		}
	}
	var out *WorkPlan
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementManagementunitWorkplanrotation calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/workplanrotations/{workPlanRotationId} endpoint.
// Get a work plan rotation
func GetWorkforcemanagementManagementunitWorkplanrotation(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	workPlanRotationId string,
) (*WorkPlanRotationResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/workplanrotations/{workPlanRotationId}"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"workPlanRotationId"+"}", url.PathEscape(fmt.Sprint(workPlanRotationId)))

	query := url.Values{}
	var out *WorkPlanRotationResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementManagementunitWorkplanrotationsOptions struct {
	Expand []string
}

// GetWorkforcemanagementManagementunitWorkplanrotations calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/workplanrotations endpoint.
// Get work plan rotations
func GetWorkforcemanagementManagementunitWorkplanrotations(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	opts *GetWorkforcemanagementManagementunitWorkplanrotationsOptions,
) (*WorkPlanRotationListResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/workplanrotations"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *WorkPlanRotationListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementManagementunitWorkplansOptions struct {
	Expand               []string
	Exclude              []string
	ForceDownloadService *bool
}

// GetWorkforcemanagementManagementunitWorkplans calls the GET /api/v2/workforcemanagement/managementunits/{managementUnitId}/workplans endpoint.
// Get work plans
//
// "expand=details" is deprecated
func GetWorkforcemanagementManagementunitWorkplans(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	opts *GetWorkforcemanagementManagementunitWorkplansOptions,
) (*WorkPlanListResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/workplans"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		for _, v := range opts.Exclude {
			if v != "" {
				query.Add("exclude", v)
			}
		}
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *WorkPlanListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetWorkforcemanagementManagementunitsOptions struct {
	PageSize   *int
	PageNumber *int
	Expand     *string
	Feature    *string
	DivisionId *string
}

// GetWorkforcemanagementManagementunits calls the GET /api/v2/workforcemanagement/managementunits endpoint.
// Get management units
func GetWorkforcemanagementManagementunits(
	ctx context.Context,
	c *client.Client,
	opts *GetWorkforcemanagementManagementunitsOptions,
) (*ManagementUnitListing, error) {
	path := "/api/v2/workforcemanagement/managementunits"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.Feature != nil {
			query.Set("feature", *opts.Feature)
		}
		if opts.DivisionId != nil {
			query.Set("divisionId", *opts.DivisionId)
		}
	}
	var out *ManagementUnitListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementManagementunitsAllPages fetches all pages from GetWorkforcemanagementManagementunits and concatenates Entities into a single *ManagementUnitListing.
func GetWorkforcemanagementManagementunitsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetWorkforcemanagementManagementunitsOptions,
) (*ManagementUnitListing, error) {
	var reqOpts GetWorkforcemanagementManagementunitsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetWorkforcemanagementManagementunits(
		ctx,
		c,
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

		nextPage, err := GetWorkforcemanagementManagementunits(
			ctx,
			c,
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

type GetWorkforcemanagementManagementunitsDivisionviewsOptions struct {
	DivisionId []string
}

// GetWorkforcemanagementManagementunitsDivisionviews calls the GET /api/v2/workforcemanagement/managementunits/divisionviews endpoint.
// Get management units across divisions
func GetWorkforcemanagementManagementunitsDivisionviews(
	ctx context.Context,
	c *client.Client,
	opts *GetWorkforcemanagementManagementunitsDivisionviewsOptions,
) (*ManagementUnitListing, error) {
	path := "/api/v2/workforcemanagement/managementunits/divisionviews"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.DivisionId {
			if v != "" {
				query.Add("divisionId", v)
			}
		}
	}
	var out *ManagementUnitListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementNotifications calls the GET /api/v2/workforcemanagement/notifications endpoint.
// Get a list of notifications for the current user
//
// Notifications are only initially sent if you have the relevant Notify and Edit permissions
func GetWorkforcemanagementNotifications(
	ctx context.Context,
	c *client.Client,
) (*NotificationsResponse, error) {
	path := "/api/v2/workforcemanagement/notifications"

	query := url.Values{}
	var out *NotificationsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementSchedulebidPreference calls the GET /api/v2/workforcemanagement/schedulebids/{bidId}/preference endpoint.
// Gets an agent's schedule bidding preference
func GetWorkforcemanagementSchedulebidPreference(
	ctx context.Context,
	c *client.Client,
	bidId string,
) (*AgentScheduleBiddingPreferenceResponse, error) {
	path := "/api/v2/workforcemanagement/schedulebids/{bidId}/preference"
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))

	query := url.Values{}
	var out *AgentScheduleBiddingPreferenceResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementSchedulebidSchedulesets calls the GET /api/v2/workforcemanagement/schedulebids/{bidId}/schedulesets endpoint.
// Gets an agent's schedule sets for a bid
func GetWorkforcemanagementSchedulebidSchedulesets(
	ctx context.Context,
	c *client.Client,
	bidId string,
) (*AgentScheduleBidScheduleSetResponse, error) {
	path := "/api/v2/workforcemanagement/schedulebids/{bidId}/schedulesets"
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))

	query := url.Values{}
	var out *AgentScheduleBidScheduleSetResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementSchedulebids calls the GET /api/v2/workforcemanagement/schedulebids endpoint.
// Gets the list of schedule bids that belong to an agent. It will fetch an open bid or upcoming bid or a bid that is closed recently
func GetWorkforcemanagementSchedulebids(
	ctx context.Context,
	c *client.Client,
) (*AgentScheduleBids, error) {
	path := "/api/v2/workforcemanagement/schedulebids"

	query := url.Values{}
	var out *AgentScheduleBids
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementSchedulingjob calls the GET /api/v2/workforcemanagement/schedulingjobs/{jobId} endpoint.
// Get status of the scheduling job
func GetWorkforcemanagementSchedulingjob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*SchedulingStatusResponse, error) {
	path := "/api/v2/workforcemanagement/schedulingjobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *SchedulingStatusResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementSelfscheduleActivitymove calls the GET /api/v2/workforcemanagement/selfschedule/activitymoves/{activityMoveId} endpoint.
// Lookup a single agent activity move based on its identifier
func GetWorkforcemanagementSelfscheduleActivitymove(
	ctx context.Context,
	c *client.Client,
	activityMoveId string,
) (*SelfScheduleActivityMoveListItem, error) {
	path := "/api/v2/workforcemanagement/selfschedule/activitymoves/{activityMoveId}"
	path = strings.ReplaceAll(path, "{"+"activityMoveId"+"}", url.PathEscape(fmt.Sprint(activityMoveId)))

	query := url.Values{}
	var out *SelfScheduleActivityMoveListItem
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementSelfscheduleJob calls the GET /api/v2/workforcemanagement/selfschedule/jobs/{jobId} endpoint.
// View result of create self-schedule activity move operation. Only the user who started the operation can query the status
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementSelfscheduleJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*SelfScheduleJob, error) {
	path := "/api/v2/workforcemanagement/selfschedule/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *SelfScheduleJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementSelfscheduleOffersJob calls the GET /api/v2/workforcemanagement/selfschedule/offers/jobs/{jobId} endpoint.
// View result of self-schedule search for best time for offer operation. Only the user who started the operation can query the status
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementSelfscheduleOffersJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*SelfScheduleOffersJob, error) {
	path := "/api/v2/workforcemanagement/selfschedule/offers/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *SelfScheduleOffersJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementSelfscheduleQuery calls the GET /api/v2/workforcemanagement/selfschedule/query endpoint.
// Query self-schedule activity moves for agent
func GetWorkforcemanagementSelfscheduleQuery(
	ctx context.Context,
	c *client.Client,
) (*SelfScheduleQuery, error) {
	path := "/api/v2/workforcemanagement/selfschedule/query"

	query := url.Values{}
	var out *SelfScheduleQuery
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementSelfscheduleSettings calls the GET /api/v2/workforcemanagement/selfschedule/settings endpoint.
// Agent gets the self-schedule management unit settings.
func GetWorkforcemanagementSelfscheduleSettings(
	ctx context.Context,
	c *client.Client,
) (*SelfScheduleAgentManagementUnitSettings, error) {
	path := "/api/v2/workforcemanagement/selfschedule/settings"

	query := url.Values{}
	var out *SelfScheduleAgentManagementUnitSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementShifttrades calls the GET /api/v2/workforcemanagement/shifttrades endpoint.
// Gets all of my shift trades
//
// Deprecated. Use new route instead (/shifttrading/trades/mine/query/jobs)
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetWorkforcemanagementShifttrades(
	ctx context.Context,
	c *client.Client,
) (*ShiftTradeListResponse, error) {
	path := "/api/v2/workforcemanagement/shifttrades"

	query := url.Values{}
	var out *ShiftTradeListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementShifttradingTradeJob calls the GET /api/v2/workforcemanagement/shifttrading/trades/{tradeId}/jobs/{jobId} endpoint.
// View result of update trade operation. Only the user who started the operation can query the status
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementShifttradingTradeJob(
	ctx context.Context,
	c *client.Client,
	tradeId string,
	jobId string,
) (*ShiftTradeUpdateTradeJobResponse, error) {
	path := "/api/v2/workforcemanagement/shifttrading/trades/{tradeId}/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"tradeId"+"}", url.PathEscape(fmt.Sprint(tradeId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ShiftTradeUpdateTradeJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementShifttradingTradeMatchJob calls the GET /api/v2/workforcemanagement/shifttrading/trades/{tradeId}/match/jobs/{jobId} endpoint.
// View result of match shift trade operation. Only the receiving user who started the operation can query the status.
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementShifttradingTradeMatchJob(
	ctx context.Context,
	c *client.Client,
	tradeId string,
	jobId string,
) (*ShiftTradeMatchTradeJobResponse, error) {
	path := "/api/v2/workforcemanagement/shifttrading/trades/{tradeId}/match/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"tradeId"+"}", url.PathEscape(fmt.Sprint(tradeId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ShiftTradeMatchTradeJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementShifttradingTradeStateJob calls the GET /api/v2/workforcemanagement/shifttrading/trades/{tradeId}/state/jobs/{jobId} endpoint.
// View result of update trade state operation. Only the user who started the operation can query the status.
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementShifttradingTradeStateJob(
	ctx context.Context,
	c *client.Client,
	tradeId string,
	jobId string,
) (*ShiftTradeUpdateTradeStateJobResponse, error) {
	path := "/api/v2/workforcemanagement/shifttrading/trades/{tradeId}/state/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"tradeId"+"}", url.PathEscape(fmt.Sprint(tradeId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ShiftTradeUpdateTradeStateJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementShifttradingTradesJob calls the GET /api/v2/workforcemanagement/shifttrading/trades/jobs/{jobId} endpoint.
// View result of create trade operation. Only the user who started the operation can query the status
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementShifttradingTradesJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*ShiftTradeAddTradeJobResponse, error) {
	path := "/api/v2/workforcemanagement/shifttrading/trades/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ShiftTradeAddTradeJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementShifttradingTradesMineQueryJob calls the GET /api/v2/workforcemanagement/shifttrading/trades/mine/query/jobs/{jobId} endpoint.
// View results of retrieve all my shift trade operation. Only the user who started the operation can query the status
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementShifttradingTradesMineQueryJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*ShiftTradeQueryAgentTradesJobResponse, error) {
	path := "/api/v2/workforcemanagement/shifttrading/trades/mine/query/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ShiftTradeQueryAgentTradesJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementShrinkageJob calls the GET /api/v2/workforcemanagement/shrinkage/jobs/{jobId} endpoint.
// Request to fetch the status of the historical shrinkage query
func GetWorkforcemanagementShrinkageJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*WfmHistoricalShrinkageResponse, error) {
	path := "/api/v2/workforcemanagement/shrinkage/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *WfmHistoricalShrinkageResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementTeamAdherence calls the GET /api/v2/workforcemanagement/teams/{teamId}/adherence endpoint.
// Get a list of user schedule adherence records for the requested team
func GetWorkforcemanagementTeamAdherence(
	ctx context.Context,
	c *client.Client,
	teamId string,
) (*UserScheduleAdherenceListing, error) {
	path := "/api/v2/workforcemanagement/teams/{teamId}/adherence"
	path = strings.ReplaceAll(path, "{"+"teamId"+"}", url.PathEscape(fmt.Sprint(teamId)))

	query := url.Values{}
	var out *UserScheduleAdherenceListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementTimeoffbalanceJob calls the GET /api/v2/workforcemanagement/timeoffbalance/jobs/{jobId} endpoint.
// Query the results of time off types job
func GetWorkforcemanagementTimeoffbalanceJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*TimeOffBalanceJobResponse, error) {
	path := "/api/v2/workforcemanagement/timeoffbalance/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *TimeOffBalanceJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementTimeoffrequest calls the GET /api/v2/workforcemanagement/timeoffrequests/{timeOffRequestId} endpoint.
// Get a time off request for the current user
func GetWorkforcemanagementTimeoffrequest(
	ctx context.Context,
	c *client.Client,
	timeOffRequestId string,
) (*TimeOffRequestResponse, error) {
	path := "/api/v2/workforcemanagement/timeoffrequests/{timeOffRequestId}"
	path = strings.ReplaceAll(path, "{"+"timeOffRequestId"+"}", url.PathEscape(fmt.Sprint(timeOffRequestId)))

	query := url.Values{}
	var out *TimeOffRequestResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementTimeoffrequestWaitlistpositions calls the GET /api/v2/workforcemanagement/timeoffrequests/{timeOffRequestId}/waitlistpositions endpoint.
// Get the daily waitlist positions of a time off request for the current user
func GetWorkforcemanagementTimeoffrequestWaitlistpositions(
	ctx context.Context,
	c *client.Client,
	timeOffRequestId string,
) (*WaitlistPositionListing, error) {
	path := "/api/v2/workforcemanagement/timeoffrequests/{timeOffRequestId}/waitlistpositions"
	path = strings.ReplaceAll(path, "{"+"timeOffRequestId"+"}", url.PathEscape(fmt.Sprint(timeOffRequestId)))

	query := url.Values{}
	var out *WaitlistPositionListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementTimeoffrequests calls the GET /api/v2/workforcemanagement/timeoffrequests endpoint.
// Get a list of time off requests for the current user
func GetWorkforcemanagementTimeoffrequests(
	ctx context.Context,
	c *client.Client,
) (*TimeOffRequestList, error) {
	path := "/api/v2/workforcemanagement/timeoffrequests"

	query := url.Values{}
	var out *TimeOffRequestList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementTimeoffrequestsEvaluateJob calls the GET /api/v2/workforcemanagement/timeoffrequests/evaluate/jobs/{jobId} endpoint.
// Query the status of time-off request evaluation job operation. Only the user who started the operation can query the status
//
// Job details are only retained if the initial request returned a 202 ACCEPTED response
func GetWorkforcemanagementTimeoffrequestsEvaluateJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*EvaluateTimeOffResponse, error) {
	path := "/api/v2/workforcemanagement/timeoffrequests/evaluate/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *EvaluateTimeOffResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementUnavailabletimesSettings calls the GET /api/v2/workforcemanagement/unavailabletimes/settings endpoint.
// Get availability management unit's settings for agent
func GetWorkforcemanagementUnavailabletimesSettings(
	ctx context.Context,
	c *client.Client,
) (*ManagementUnitAvailabilitySettingsResponse, error) {
	path := "/api/v2/workforcemanagement/unavailabletimes/settings"

	query := url.Values{}
	var out *ManagementUnitAvailabilitySettingsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementUnavailabletimesValidationJob calls the GET /api/v2/workforcemanagement/unavailabletimes/validation/jobs/{jobId} endpoint.
// Query agent unavailable times validation job
func GetWorkforcemanagementUnavailabletimesValidationJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*QueryAgentUnavailableTimesValidationJobResponse, error) {
	path := "/api/v2/workforcemanagement/unavailabletimes/validation/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *QueryAgentUnavailableTimesValidationJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementUserWorkplanbidranks calls the GET /api/v2/workforcemanagement/users/{userId}/workplanbidranks endpoint.
// Get work plan bid ranks for a user
func GetWorkforcemanagementUserWorkplanbidranks(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*WorkPlanBidRanks, error) {
	path := "/api/v2/workforcemanagement/users/{userId}/workplanbidranks"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *WorkPlanBidRanks
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementWorkplanbidPreferences calls the GET /api/v2/workforcemanagement/workplanbids/{bidId}/preferences endpoint.
// Gets an agent's work plan bidding preference
func GetWorkforcemanagementWorkplanbidPreferences(
	ctx context.Context,
	c *client.Client,
	bidId string,
) (*AgentWorkPlanBiddingPreferenceResponse, error) {
	path := "/api/v2/workforcemanagement/workplanbids/{bidId}/preferences"
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))

	query := url.Values{}
	var out *AgentWorkPlanBiddingPreferenceResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementWorkplanbidWorkplans calls the GET /api/v2/workforcemanagement/workplanbids/{bidId}/workplans endpoint.
// Gets an agent's work plans for a bid
func GetWorkforcemanagementWorkplanbidWorkplans(
	ctx context.Context,
	c *client.Client,
	bidId string,
) (*AgentWorkPlanListResponse, error) {
	path := "/api/v2/workforcemanagement/workplanbids/{bidId}/workplans"
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))

	query := url.Values{}
	var out *AgentWorkPlanListResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetWorkforcemanagementWorkplanbids calls the GET /api/v2/workforcemanagement/workplanbids endpoint.
// Gets the list of work plan bids that belong to an agent
func GetWorkforcemanagementWorkplanbids(
	ctx context.Context,
	c *client.Client,
) (*AgentWorkPlanBids, error) {
	path := "/api/v2/workforcemanagement/workplanbids"

	query := url.Values{}
	var out *AgentWorkPlanBids
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementAdherenceAdjustment calls the PATCH /api/v2/workforcemanagement/adherence/adjustments/{adjustmentId} endpoint.
// Update an adherence adjustment for the current user
func PatchWorkforcemanagementAdherenceAdjustment(
	ctx context.Context,
	c *client.Client,
	adjustmentId string,
	body *UpdateAdherenceAdjustmentAgentRequest,
) (*CurrentAgentAdherenceAdjustment, error) {
	path := "/api/v2/workforcemanagement/adherence/adjustments/{adjustmentId}"
	path = strings.ReplaceAll(path, "{"+"adjustmentId"+"}", url.PathEscape(fmt.Sprint(adjustmentId)))

	query := url.Values{}
	var out *CurrentAgentAdherenceAdjustment
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementAgentAdherenceAdjustment calls the PATCH /api/v2/workforcemanagement/agents/{agentId}/adherence/adjustments/{adjustmentId} endpoint.
// Update an adherence adjustment for the requested agent
func PatchWorkforcemanagementAgentAdherenceAdjustment(
	ctx context.Context,
	c *client.Client,
	agentId string,
	adjustmentId string,
	body *UpdateAdherenceAdjustmentAdminRequest,
) (*AdherenceAdjustment, error) {
	path := "/api/v2/workforcemanagement/agents/{agentId}/adherence/adjustments/{adjustmentId}"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))
	path = strings.ReplaceAll(path, "{"+"adjustmentId"+"}", url.PathEscape(fmt.Sprint(adjustmentId)))

	query := url.Values{}
	var out *AdherenceAdjustment
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementAgentAdherenceExplanation calls the PATCH /api/v2/workforcemanagement/agents/{agentId}/adherence/explanations/{explanationId} endpoint.
// Update an adherence explanation
func PatchWorkforcemanagementAgentAdherenceExplanation(
	ctx context.Context,
	c *client.Client,
	agentId string,
	explanationId string,
	body *UpdateAdherenceExplanationStatusRequest,
) (*AdherenceExplanationAsyncResponse, error) {
	path := "/api/v2/workforcemanagement/agents/{agentId}/adherence/explanations/{explanationId}"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))
	path = strings.ReplaceAll(path, "{"+"explanationId"+"}", url.PathEscape(fmt.Sprint(explanationId)))

	query := url.Values{}
	var out *AdherenceExplanationAsyncResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementAgentUnavailabletimes calls the PATCH /api/v2/workforcemanagement/agents/{agentId}/unavailabletimes endpoint.
// Update unavailable times for the requested agent
//
// Large requests will be partitioned into multiple internal processing batches. Validation will occur against each internal batch independently rather than against the final combined state represented by the entire request
func PatchWorkforcemanagementAgentUnavailabletimes(
	ctx context.Context,
	c *client.Client,
	agentId string,
	body *UpdateUnavailableTimesRequest,
) (*BulkUpdateAgentUnavailableTimesResponse, error) {
	path := "/api/v2/workforcemanagement/agents/{agentId}/unavailabletimes"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))

	query := url.Values{}
	var out *BulkUpdateAgentUnavailableTimesResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementAlternativeshiftsTrade calls the PATCH /api/v2/workforcemanagement/alternativeshifts/trades/{tradeId} endpoint.
// Update my alternative shifts trade by trade ID
func PatchWorkforcemanagementAlternativeshiftsTrade(
	ctx context.Context,
	c *client.Client,
	tradeId string,
	body *AgentUpdateAlternativeShiftTradeRequest,
) (*AlternativeShiftTradeResponse, error) {
	path := "/api/v2/workforcemanagement/alternativeshifts/trades/{tradeId}"
	path = strings.ReplaceAll(path, "{"+"tradeId"+"}", url.PathEscape(fmt.Sprint(tradeId)))

	query := url.Values{}
	var out *AlternativeShiftTradeResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementAlternativeshiftsTradesStateJobs calls the PATCH /api/v2/workforcemanagement/alternativeshifts/trades/state/jobs endpoint.
// Bulk update alternative shift trade states
func PatchWorkforcemanagementAlternativeshiftsTradesStateJobs(
	ctx context.Context,
	c *client.Client,
	body *AdminBulkUpdateAlternativeShiftTradeStateRequest,
) (*AlternativeShiftAsyncResponse, error) {
	path := "/api/v2/workforcemanagement/alternativeshifts/trades/state/jobs"

	query := url.Values{}
	var out *AlternativeShiftAsyncResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PatchWorkforcemanagementBusinessunitOptions struct {
	IncludeSchedulingDefaultMessageSeverities *bool
}

// PatchWorkforcemanagementBusinessunit calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId} endpoint.
// Update business unit
func PatchWorkforcemanagementBusinessunit(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *UpdateBusinessUnitRequest,
	opts *PatchWorkforcemanagementBusinessunitOptions,
) (*BusinessUnitResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeSchedulingDefaultMessageSeverities != nil {
			query.Set("includeSchedulingDefaultMessageSeverities", fmt.Sprint(*opts.IncludeSchedulingDefaultMessageSeverities))
		}
	}
	var out *BusinessUnitResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitActivitycode calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/activitycodes/{activityCodeId} endpoint.
// Update an activity code
func PatchWorkforcemanagementBusinessunitActivitycode(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	activityCodeId string,
	body *UpdateActivityCodeRequest,
) (*BusinessUnitActivityCode, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activitycodes/{activityCodeId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"activityCodeId"+"}", url.PathEscape(fmt.Sprint(activityCodeId)))

	query := url.Values{}
	var out *BusinessUnitActivityCode
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitActivitycodesBulk calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/activitycodes/bulk endpoint.
// Update multiple activity codes
func PatchWorkforcemanagementBusinessunitActivitycodesBulk(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *BulkUpdateActivityCodeRequest,
) (*BulkUpdateActivityCodeResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activitycodes/bulk"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *BulkUpdateActivityCodeResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitActivityplan calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId} endpoint.
// Update an activity plan
//
// If a job associated with the activity plan is in 'Processing' state the activity plan cannot be updated
func PatchWorkforcemanagementBusinessunitActivityplan(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	activityPlanId string,
	body *UpdateActivityPlanRequest,
) (*ActivityPlanResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"activityPlanId"+"}", url.PathEscape(fmt.Sprint(activityPlanId)))

	query := url.Values{}
	var out *ActivityPlanResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitAdherenceAdjustmentsBulk calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/bulk endpoint.
// Update adherence adjustments in bulk for a business unit
func PatchWorkforcemanagementBusinessunitAdherenceAdjustmentsBulk(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *UpdateAdherenceAdjustmentsBulkRequest,
) (*AdherenceAdjustmentsListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/bulk"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *AdherenceAdjustmentsListing
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncode calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/reasoncodes/{reasonCodeId} endpoint.
// Update an adherence adjustment reason code for a business unit
func PatchWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncode(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	reasonCodeId string,
	body *UpdateAdherenceAdjustmentsReasonCodeRequest,
) (*AdherenceAdjustmentsReasonCode, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/reasoncodes/{reasonCodeId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"reasonCodeId"+"}", url.PathEscape(fmt.Sprint(reasonCodeId)))

	query := url.Values{}
	var out *AdherenceAdjustmentsReasonCode
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodesBulk calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/reasoncodes/bulk endpoint.
// Update adherence adjustment reason codes in bulk for a business unit
func PatchWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodesBulk(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *UpdateAdherenceAdjustmentsReasonCodesBulkRequest,
) (*AdherenceAdjustmentsReasonCodesListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/reasoncodes/bulk"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *AdherenceAdjustmentsReasonCodesListing
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitAdherenceAdjustmentsSettings calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/settings endpoint.
// Update adherence adjustments settings for a business unit
func PatchWorkforcemanagementBusinessunitAdherenceAdjustmentsSettings(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *UpdateBuAdherenceAdjustmentsSettingsRequest,
) (*BuAdherenceAdjustmentsSettings, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/settings"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *BuAdherenceAdjustmentsSettings
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitAlternativeshiftsSettings calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/alternativeshifts/settings endpoint.
// Update alternative shifts settings for a business unit
func PatchWorkforcemanagementBusinessunitAlternativeshiftsSettings(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *UpdateAlternativeShiftBuSettingsRequest,
) (*AlternativeShiftBuSettingsResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/alternativeshifts/settings"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *AlternativeShiftBuSettingsResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitCapacityplan calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/{capacityPlanId} endpoint.
// Update a capacity plan configuration
func PatchWorkforcemanagementBusinessunitCapacityplan(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	capacityPlanId string,
	body *UpdateCapacityPlanRequest,
) (*CapacityPlanResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/{capacityPlanId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"capacityPlanId"+"}", url.PathEscape(fmt.Sprint(capacityPlanId)))

	query := url.Values{}
	var out *CapacityPlanResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitMinimumstaffingSettings calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/minimumstaffing/settings endpoint.
// Update minimum staffing settings for a business unit
func PatchWorkforcemanagementBusinessunitMinimumstaffingSettings(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *MinimumStaffingRequest,
) (*MinimumStaffingResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/minimumstaffing/settings"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *MinimumStaffingResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitOpportunity calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/opportunities/{opportunityId} endpoint.
// Update the opportunity
//
// Only opportunities with Draft status can be updated.
func PatchWorkforcemanagementBusinessunitOpportunity(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	opportunityId string,
	body *PatchOpportunityRequest,
) (*OpportunityResult, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/opportunities/{opportunityId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"opportunityId"+"}", url.PathEscape(fmt.Sprint(opportunityId)))

	query := url.Values{}
	var out *OpportunityResult
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitPlanninggroup calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/planninggroups/{planningGroupId} endpoint.
// Updates the planning group
//
// If the request body contains queue references in route paths, routing:queue:view is required in each referenced queue's division.
func PatchWorkforcemanagementBusinessunitPlanninggroup(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	planningGroupId string,
	body *UpdatePlanningGroupRequest,
) (*PlanningGroup, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/planninggroups/{planningGroupId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"planningGroupId"+"}", url.PathEscape(fmt.Sprint(planningGroupId)))

	query := url.Values{}
	var out *PlanningGroup
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitSchedulebid calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId} endpoint.
// Update a schedule bid
func PatchWorkforcemanagementBusinessunitSchedulebid(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
	body *UpdateScheduleBid,
) (*ScheduleBid, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))

	query := url.Values{}
	var out *ScheduleBid
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitSchedulebidGroup calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId}/groups/{bidGroupId} endpoint.
// Update a schedule bid group by bid group Id
func PatchWorkforcemanagementBusinessunitSchedulebidGroup(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
	bidGroupId string,
	body *ScheduleBidGroupUpdate,
) (*ScheduleBidGroupResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId}/groups/{bidGroupId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))
	path = strings.ReplaceAll(path, "{"+"bidGroupId"+"}", url.PathEscape(fmt.Sprint(bidGroupId)))

	query := url.Values{}
	var out *ScheduleBidGroupResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitSchedulebidGroupPreferences calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId}/groups/{bidGroupId}/preferences endpoint.
// Overrides the assigned schedule bid for the specified agents
func PatchWorkforcemanagementBusinessunitSchedulebidGroupPreferences(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
	bidGroupId string,
	body *AgentsBidAssignedScheduleSetOverrideRequest,
) (*AdminAgentScheduleBidPreferenceResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId}/groups/{bidGroupId}/preferences"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))
	path = strings.ReplaceAll(path, "{"+"bidGroupId"+"}", url.PathEscape(fmt.Sprint(bidGroupId)))

	query := url.Values{}
	var out *AdminAgentScheduleBidPreferenceResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitSchedulerSettings calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/scheduler/settings endpoint.
// Update scheduler settings for a business unit
func PatchWorkforcemanagementBusinessunitSchedulerSettings(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *BuSchedulerSettingsRequest,
) (*BuSchedulerSettingsResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/scheduler/settings"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *BuSchedulerSettingsResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitSchedulingRun calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/scheduling/runs/{runId} endpoint.
// Mark a schedule run as applied
func PatchWorkforcemanagementBusinessunitSchedulingRun(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	runId string,
	body *PatchBuScheduleRunRequest,
) error {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/scheduling/runs/{runId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"runId"+"}", url.PathEscape(fmt.Sprint(runId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchWorkforcemanagementBusinessunitServicegoaltemplate calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/servicegoaltemplates/{serviceGoalTemplateId} endpoint.
// Updates a service goal template
func PatchWorkforcemanagementBusinessunitServicegoaltemplate(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	serviceGoalTemplateId string,
	body *UpdateServiceGoalTemplate,
) (*ServiceGoalTemplate, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/servicegoaltemplates/{serviceGoalTemplateId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"serviceGoalTemplateId"+"}", url.PathEscape(fmt.Sprint(serviceGoalTemplateId)))

	query := url.Values{}
	var out *ServiceGoalTemplate
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitStaffinggroup calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/staffinggroups/{staffingGroupId} endpoint.
// Updates a staffing group
func PatchWorkforcemanagementBusinessunitStaffinggroup(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	staffingGroupId string,
	body *UpdateStaffingGroupRequest,
) (*StaffingGroupResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/staffinggroups/{staffingGroupId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"staffingGroupId"+"}", url.PathEscape(fmt.Sprint(staffingGroupId)))

	query := url.Values{}
	var out *StaffingGroupResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitTimeoffplan calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeoffplans/{timeOffPlanId} endpoint.
// Updates a time-off plan
func PatchWorkforcemanagementBusinessunitTimeoffplan(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	timeOffPlanId string,
	body *BuUpdateTimeOffPlanRequest,
) (*BuTimeOffPlanResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/timeoffplans/{timeOffPlanId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"timeOffPlanId"+"}", url.PathEscape(fmt.Sprint(timeOffPlanId)))

	query := url.Values{}
	var out *BuTimeOffPlanResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitWorkplanbid calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId} endpoint.
// Update work plan bid
func PatchWorkforcemanagementBusinessunitWorkplanbid(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
	body *UpdateWorkPlanBid,
) (*WorkPlanBid, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))

	query := url.Values{}
	var out *WorkPlanBid
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitWorkplanbidGroup calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId}/groups/{bidGroupId} endpoint.
// Update a bid group by bid group Id
func PatchWorkforcemanagementBusinessunitWorkplanbidGroup(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
	bidGroupId string,
	body *WorkPlanBidGroupUpdate,
) (*WorkPlanBidGroupResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId}/groups/{bidGroupId}"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))
	path = strings.ReplaceAll(path, "{"+"bidGroupId"+"}", url.PathEscape(fmt.Sprint(bidGroupId)))

	query := url.Values{}
	var out *WorkPlanBidGroupResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementBusinessunitWorkplanbidGroupPreferences calls the PATCH /api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId}/groups/{bidGroupId}/preferences endpoint.
// Overrides the assigned work plan for the specified agents
func PatchWorkforcemanagementBusinessunitWorkplanbidGroupPreferences(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
	bidGroupId string,
	body *AgentsBidAssignedWorkPlanOverrideRequest,
) (*AdminAgentWorkPlanPreferenceResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId}/groups/{bidGroupId}/preferences"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))
	path = strings.ReplaceAll(path, "{"+"bidGroupId"+"}", url.PathEscape(fmt.Sprint(bidGroupId)))

	query := url.Values{}
	var out *AdminAgentWorkPlanPreferenceResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementManagementunit calls the PATCH /api/v2/workforcemanagement/managementunits/{managementUnitId} endpoint.
// Update the requested management unit
func PatchWorkforcemanagementManagementunit(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	body *UpdateManagementUnitRequest,
) (*ManagementUnit, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *ManagementUnit
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementManagementunitAgents calls the PATCH /api/v2/workforcemanagement/managementunits/{managementUnitId}/agents endpoint.
// Update agent configurations
func PatchWorkforcemanagementManagementunitAgents(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	body *UpdateMuAgentsRequest,
) error {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/agents"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchWorkforcemanagementManagementunitAgentsWorkplansBulk calls the PATCH /api/v2/workforcemanagement/managementunits/{managementUnitId}/agents/workplans/bulk endpoint.
// Updates agent work plan configuration
func PatchWorkforcemanagementManagementunitAgentsWorkplansBulk(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	body *UpdateMuAgentWorkPlansBatchRequest,
) (*UpdateMuAgentWorkPlansBatchResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/agents/workplans/bulk"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *UpdateMuAgentWorkPlansBatchResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementManagementunitSelfscheduleSettings calls the PATCH /api/v2/workforcemanagement/managementunits/{managementUnitId}/selfschedule/settings endpoint.
// Update admin self-scheduling settings for a management unit
func PatchWorkforcemanagementManagementunitSelfscheduleSettings(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	body *SelfScheduleManagementUnitSettingsRequest,
) (*SelfScheduleManagementUnitSettings, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/selfschedule/settings"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *SelfScheduleManagementUnitSettings
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementManagementunitTimeofflimit calls the PATCH /api/v2/workforcemanagement/managementunits/{managementUnitId}/timeofflimits/{timeOffLimitId} endpoint.
// Updates a time off limit object.
//
// Updates time off limit object properties, but not daily values. Deprecated: Updating defaultLimitMinutes is no longer supported
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PatchWorkforcemanagementManagementunitTimeofflimit(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	timeOffLimitId string,
	body *UpdateTimeOffLimitRequest,
) (*TimeOffLimit, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/timeofflimits/{timeOffLimitId}"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"timeOffLimitId"+"}", url.PathEscape(fmt.Sprint(timeOffLimitId)))

	query := url.Values{}
	var out *TimeOffLimit
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementManagementunitTimeoffplan calls the PATCH /api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffplans/{timeOffPlanId} endpoint.
// Updates a time off plan. Deprecated: Use /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeoffplans/{timeOffPlanId} instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PatchWorkforcemanagementManagementunitTimeoffplan(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	timeOffPlanId string,
	body *UpdateTimeOffPlanRequest,
) (*TimeOffPlan, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffplans/{timeOffPlanId}"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"timeOffPlanId"+"}", url.PathEscape(fmt.Sprint(timeOffPlanId)))

	query := url.Values{}
	var out *TimeOffPlan
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementManagementunitTimeoffrequestUserIntegrationstatus calls the PATCH /api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffrequests/{timeOffRequestId}/users/{userId}/integrationstatus endpoint.
// Set integration status for a time off request.
func PatchWorkforcemanagementManagementunitTimeoffrequestUserIntegrationstatus(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	timeOffRequestId string,
	userId string,
	body *SetTimeOffIntegrationStatusRequest,
) (*UserTimeOffIntegrationStatusResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffrequests/{timeOffRequestId}/users/{userId}/integrationstatus"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"timeOffRequestId"+"}", url.PathEscape(fmt.Sprint(timeOffRequestId)))
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *UserTimeOffIntegrationStatusResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementManagementunitUnavailabletimesSettings calls the PATCH /api/v2/workforcemanagement/managementunits/{managementUnitId}/unavailabletimes/settings endpoint.
// Update management unit availability settings
func PatchWorkforcemanagementManagementunitUnavailabletimesSettings(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	body *UpdateManagementUnitsSettingsRequest,
) (*ManagementUnitAvailabilitySettingsResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/unavailabletimes/settings"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *ManagementUnitAvailabilitySettingsResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementManagementunitUserTimeoffrequest calls the PATCH /api/v2/workforcemanagement/managementunits/{managementUnitId}/users/{userId}/timeoffrequests/{timeOffRequestId} endpoint.
// Update a time off request
func PatchWorkforcemanagementManagementunitUserTimeoffrequest(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	userId string,
	timeOffRequestId string,
	body *AdminTimeOffRequestPatch,
) (*TimeOffRequestResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/users/{userId}/timeoffrequests/{timeOffRequestId}"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"timeOffRequestId"+"}", url.PathEscape(fmt.Sprint(timeOffRequestId)))

	query := url.Values{}
	var out *TimeOffRequestResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementManagementunitWeekShifttrade calls the PATCH /api/v2/workforcemanagement/managementunits/{managementUnitId}/weeks/{weekDateId}/shifttrades/{tradeId} endpoint.
// Updates a shift trade. This route can only be called by the initiating agent
//
// Deprecated. Use new route instead (/shifttrading/trades/{tradeId}/jobs)
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PatchWorkforcemanagementManagementunitWeekShifttrade(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	weekDateId string,
	tradeId string,
	body *PatchShiftTradeRequest,
) (*ShiftTradeResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/weeks/{weekDateId}/shifttrades/{tradeId}"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekDateId"+"}", url.PathEscape(fmt.Sprint(weekDateId)))
	path = strings.ReplaceAll(path, "{"+"tradeId"+"}", url.PathEscape(fmt.Sprint(tradeId)))

	query := url.Values{}
	var out *ShiftTradeResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PatchWorkforcemanagementManagementunitWorkplanOptions struct {
	ValidationMode *string
}

// PatchWorkforcemanagementManagementunitWorkplan calls the PATCH /api/v2/workforcemanagement/managementunits/{managementUnitId}/workplans/{workPlanId} endpoint.
// Update a work plan
func PatchWorkforcemanagementManagementunitWorkplan(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	workPlanId string,
	body *WorkPlan,
	opts *PatchWorkforcemanagementManagementunitWorkplanOptions,
) (*WorkPlan, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/workplans/{workPlanId}"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"workPlanId"+"}", url.PathEscape(fmt.Sprint(workPlanId)))

	query := url.Values{}
	if opts != nil {
		if opts.ValidationMode != nil {
			query.Set("validationMode", *opts.ValidationMode)
		}
	}
	var out *WorkPlan
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementManagementunitWorkplanrotation calls the PATCH /api/v2/workforcemanagement/managementunits/{managementUnitId}/workplanrotations/{workPlanRotationId} endpoint.
// Update a work plan rotation
func PatchWorkforcemanagementManagementunitWorkplanrotation(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	workPlanRotationId string,
	body *UpdateWorkPlanRotationRequest,
) (*WorkPlanRotationResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/workplanrotations/{workPlanRotationId}"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"workPlanRotationId"+"}", url.PathEscape(fmt.Sprint(workPlanRotationId)))

	query := url.Values{}
	var out *WorkPlanRotationResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementTimeoffrequest calls the PATCH /api/v2/workforcemanagement/timeoffrequests/{timeOffRequestId} endpoint.
// Update a time off request for the current user
func PatchWorkforcemanagementTimeoffrequest(
	ctx context.Context,
	c *client.Client,
	timeOffRequestId string,
	body *AgentTimeOffRequestPatch,
) (*TimeOffRequestResponse, error) {
	path := "/api/v2/workforcemanagement/timeoffrequests/{timeOffRequestId}"
	path = strings.ReplaceAll(path, "{"+"timeOffRequestId"+"}", url.PathEscape(fmt.Sprint(timeOffRequestId)))

	query := url.Values{}
	var out *TimeOffRequestResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementTimeoffrequestsEvaluateJobStatus calls the PATCH /api/v2/workforcemanagement/timeoffrequests/evaluate/jobs/{jobId}/status endpoint.
// Update status of time-off request evaluation job operation
//
// This endpoint acknowledges the cancellation request, but does not wait for the job to stop. A successful response only indicates that the cancellation has been requested. The job may continue running until it reaches a cancellation point and terminates
func PatchWorkforcemanagementTimeoffrequestsEvaluateJobStatus(
	ctx context.Context,
	c *client.Client,
	jobId string,
	body *UpdateEvaluateTimeOffJobStatus,
) (*EvaluateTimeOffJobResponse, error) {
	path := "/api/v2/workforcemanagement/timeoffrequests/evaluate/jobs/{jobId}/status"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *EvaluateTimeOffJobResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementUnavailabletimes calls the PATCH /api/v2/workforcemanagement/unavailabletimes endpoint.
// Update agent unavailable times
func PatchWorkforcemanagementUnavailabletimes(
	ctx context.Context,
	c *client.Client,
	body *UpdateUnavailableTimesRequest,
) (*UnavailableTimeListing, error) {
	path := "/api/v2/workforcemanagement/unavailabletimes"

	query := url.Values{}
	var out *UnavailableTimeListing
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementUserWorkplanbidranks calls the PATCH /api/v2/workforcemanagement/users/{userId}/workplanbidranks endpoint.
// Update work plan bid ranks for a user
func PatchWorkforcemanagementUserWorkplanbidranks(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *WorkPlanBidRanks,
) (*WorkPlanBidRanks, error) {
	path := "/api/v2/workforcemanagement/users/{userId}/workplanbidranks"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *WorkPlanBidRanks
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementUsersWorkplanbidranksBulk calls the PATCH /api/v2/workforcemanagement/users/workplanbidranks/bulk endpoint.
// Update bulk work plan bid ranks on users. Max 50 users can be updated at a time.
func PatchWorkforcemanagementUsersWorkplanbidranksBulk(
	ctx context.Context,
	c *client.Client,
	body []*WorkPlanBidRanks,
) (*EntityListing, error) {
	path := "/api/v2/workforcemanagement/users/workplanbidranks/bulk"

	query := url.Values{}
	var out *EntityListing
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchWorkforcemanagementWorkplanbidPreferences calls the PATCH /api/v2/workforcemanagement/workplanbids/{bidId}/preferences endpoint.
// Update an agent's work plan bidding preference
func PatchWorkforcemanagementWorkplanbidPreferences(
	ctx context.Context,
	c *client.Client,
	bidId string,
	body *UpdateAgentWorkPlanBiddingPreference,
) (*AgentWorkPlanBiddingPreferenceResponse, error) {
	path := "/api/v2/workforcemanagement/workplanbids/{bidId}/preferences"
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))

	query := url.Values{}
	var out *AgentWorkPlanBiddingPreferenceResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementAdherenceAdjustments calls the POST /api/v2/workforcemanagement/adherence/adjustments endpoint.
// Submit an adherence adjustment for the current user
func PostWorkforcemanagementAdherenceAdjustments(
	ctx context.Context,
	c *client.Client,
	body *AddAdherenceAdjustmentAgentRequest,
) (*CurrentAgentAdherenceAdjustment, error) {
	path := "/api/v2/workforcemanagement/adherence/adjustments"

	query := url.Values{}
	var out *CurrentAgentAdherenceAdjustment
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementAdherenceAdjustmentsQueryOptions struct {
	Before   *string
	After    *string
	PageSize *string
}

// PostWorkforcemanagementAdherenceAdjustmentsQuery calls the POST /api/v2/workforcemanagement/adherence/adjustments/query endpoint.
// Query adherence adjustments for the current user
func PostWorkforcemanagementAdherenceAdjustmentsQuery(
	ctx context.Context,
	c *client.Client,
	body *AgentQueryAdherenceAdjustmentsRequest,
	opts *PostWorkforcemanagementAdherenceAdjustmentsQueryOptions,
) (*CurrentAgentCursorAdherenceAdjustmentsListing, error) {
	path := "/api/v2/workforcemanagement/adherence/adjustments/query"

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
	var out *CurrentAgentCursorAdherenceAdjustmentsListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementAdherenceExplanations calls the POST /api/v2/workforcemanagement/adherence/explanations endpoint.
// Submit an adherence explanation for the current user
func PostWorkforcemanagementAdherenceExplanations(
	ctx context.Context,
	c *client.Client,
	body *AddAdherenceExplanationAgentRequest,
) (*AdherenceExplanationAsyncResponse, error) {
	path := "/api/v2/workforcemanagement/adherence/explanations"

	query := url.Values{}
	var out *AdherenceExplanationAsyncResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementAdherenceExplanationsQueryOptions struct {
	ForceAsync           *bool
	ForceDownloadService *bool
}

// PostWorkforcemanagementAdherenceExplanationsQuery calls the POST /api/v2/workforcemanagement/adherence/explanations/query endpoint.
// Query adherence explanations for the current user
func PostWorkforcemanagementAdherenceExplanationsQuery(
	ctx context.Context,
	c *client.Client,
	body *AgentQueryAdherenceExplanationsRequest,
	opts *PostWorkforcemanagementAdherenceExplanationsQueryOptions,
) (*QueryAdherenceExplanationsResponse, error) {
	path := "/api/v2/workforcemanagement/adherence/explanations/query"

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *QueryAdherenceExplanationsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementAdherenceHistoricalBulk calls the POST /api/v2/workforcemanagement/adherence/historical/bulk endpoint.
// Request a historical adherence report in bulk
func PostWorkforcemanagementAdherenceHistoricalBulk(
	ctx context.Context,
	c *client.Client,
	body *WfmHistoricalAdherenceBulkQuery,
) (*WfmHistoricalAdherenceBulkResponse, error) {
	path := "/api/v2/workforcemanagement/adherence/historical/bulk"

	query := url.Values{}
	var out *WfmHistoricalAdherenceBulkResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementAgentAdherenceAdjustments calls the POST /api/v2/workforcemanagement/agents/{agentId}/adherence/adjustments endpoint.
// Submit an adherence adjustment on behalf of the requested agent
func PostWorkforcemanagementAgentAdherenceAdjustments(
	ctx context.Context,
	c *client.Client,
	agentId string,
	body *AddAdherenceAdjustmentAdminRequest,
) (*AdherenceAdjustment, error) {
	path := "/api/v2/workforcemanagement/agents/{agentId}/adherence/adjustments"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))

	query := url.Values{}
	var out *AdherenceAdjustment
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementAgentAdherenceAdjustmentsQueryOptions struct {
	Before   *string
	After    *string
	PageSize *string
}

// PostWorkforcemanagementAgentAdherenceAdjustmentsQuery calls the POST /api/v2/workforcemanagement/agents/{agentId}/adherence/adjustments/query endpoint.
// Query adherence adjustments for the requested agent
func PostWorkforcemanagementAgentAdherenceAdjustmentsQuery(
	ctx context.Context,
	c *client.Client,
	agentId string,
	body *AgentQueryAdherenceAdjustmentsRequest,
	opts *PostWorkforcemanagementAgentAdherenceAdjustmentsQueryOptions,
) (*CursorAdherenceAdjustmentsListing, error) {
	path := "/api/v2/workforcemanagement/agents/{agentId}/adherence/adjustments/query"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))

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
	var out *CursorAdherenceAdjustmentsListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementAgentAdherenceExplanations calls the POST /api/v2/workforcemanagement/agents/{agentId}/adherence/explanations endpoint.
// Add an adherence explanation for the requested user
func PostWorkforcemanagementAgentAdherenceExplanations(
	ctx context.Context,
	c *client.Client,
	agentId string,
	body *AddAdherenceExplanationAdminRequest,
) (*AdherenceExplanationAsyncResponse, error) {
	path := "/api/v2/workforcemanagement/agents/{agentId}/adherence/explanations"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))

	query := url.Values{}
	var out *AdherenceExplanationAsyncResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementAgentAdherenceExplanationsQueryOptions struct {
	ForceAsync           *bool
	ForceDownloadService *bool
}

// PostWorkforcemanagementAgentAdherenceExplanationsQuery calls the POST /api/v2/workforcemanagement/agents/{agentId}/adherence/explanations/query endpoint.
// Query adherence explanations for the given agent across a specified range
func PostWorkforcemanagementAgentAdherenceExplanationsQuery(
	ctx context.Context,
	c *client.Client,
	agentId string,
	body *AgentQueryAdherenceExplanationsRequest,
	opts *PostWorkforcemanagementAgentAdherenceExplanationsQueryOptions,
) (*AgentQueryAdherenceExplanationsResponse, error) {
	path := "/api/v2/workforcemanagement/agents/{agentId}/adherence/explanations/query"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *AgentQueryAdherenceExplanationsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementAgentUnavailabletimesQuery calls the POST /api/v2/workforcemanagement/agents/{agentId}/unavailabletimes/query endpoint.
// Get agent unavailable times
func PostWorkforcemanagementAgentUnavailabletimesQuery(
	ctx context.Context,
	c *client.Client,
	agentId string,
	body *QueryAgentUnavailableTimesRequest,
) (*UnavailableTimeListing, error) {
	path := "/api/v2/workforcemanagement/agents/{agentId}/unavailabletimes/query"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))

	query := url.Values{}
	var out *UnavailableTimeListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementAgents calls the POST /api/v2/workforcemanagement/agents endpoint.
// Move agents in and out of management unit
func PostWorkforcemanagementAgents(
	ctx context.Context,
	c *client.Client,
	body *MoveAgentsRequest,
) (*MoveAgentsResponse, error) {
	path := "/api/v2/workforcemanagement/agents"

	query := url.Values{}
	var out *MoveAgentsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementAgentsIntegrationsHrisQuery calls the POST /api/v2/workforcemanagement/agents/integrations/hris/query endpoint.
// Query integrations for agents
func PostWorkforcemanagementAgentsIntegrationsHrisQuery(
	ctx context.Context,
	c *client.Client,
	body *QueryAgentsIntegrationsRequest,
) (*AgentsIntegrationsListing, error) {
	path := "/api/v2/workforcemanagement/agents/integrations/hris/query"

	query := url.Values{}
	var out *AgentsIntegrationsListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementAgentsMeAdherenceHistoricalJobsOptions struct {
	Expand []string
}

// PostWorkforcemanagementAgentsMeAdherenceHistoricalJobs calls the POST /api/v2/workforcemanagement/agents/me/adherence/historical/jobs endpoint.
// Request an agent historical adherence report
//
// The maximum supported range for historical adherence queries is 31 days, or 7 days when the expand query parameter includes any of the following: exceptionInfo, actuals, scheduledActivities
func PostWorkforcemanagementAgentsMeAdherenceHistoricalJobs(
	ctx context.Context,
	c *client.Client,
	body *WfmHistoricalAdherenceQueryForAgent,
	opts *PostWorkforcemanagementAgentsMeAdherenceHistoricalJobsOptions,
) (*WfmAgentHistoricalAdherenceResponse, error) {
	path := "/api/v2/workforcemanagement/agents/me/adherence/historical/jobs"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *WfmAgentHistoricalAdherenceResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementAgentsMePossibleworkshifts calls the POST /api/v2/workforcemanagement/agents/me/possibleworkshifts endpoint.
// Get agent possible work shifts for requested time frame
func PostWorkforcemanagementAgentsMePossibleworkshifts(
	ctx context.Context,
	c *client.Client,
	body *AgentPossibleWorkShiftsRequest,
) (*AgentPossibleWorkShiftsResponse, error) {
	path := "/api/v2/workforcemanagement/agents/me/possibleworkshifts"

	query := url.Values{}
	var out *AgentPossibleWorkShiftsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementAgentsOpportunitiesEnrollmentsBulkAdd calls the POST /api/v2/workforcemanagement/agents/opportunities/enrollments/bulk/add endpoint.
// Bulk add enrollments to opportunities for the authenticated agent
//
// Allows an agent to enroll in opportunities. This endpoint can return partial success.
func PostWorkforcemanagementAgentsOpportunitiesEnrollmentsBulkAdd(
	ctx context.Context,
	c *client.Client,
	body *AgentBulkAddOpportunityEnrollmentsRequest,
) (*AgentBulkAddOpportunityEnrollmentsResponse, error) {
	path := "/api/v2/workforcemanagement/agents/opportunities/enrollments/bulk/add"

	query := url.Values{}
	var out *AgentBulkAddOpportunityEnrollmentsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementAgentsOpportunitiesEnrollmentsBulkStatusesUpdate calls the POST /api/v2/workforcemanagement/agents/opportunities/enrollments/bulk/statuses/update endpoint.
// Bulk update enrollment status for the authenticated agent
//
// Allows an agent to update the status of their enrollments (e.g. withdraw). Returns partial success if some enrollments cannot be updated.
func PostWorkforcemanagementAgentsOpportunitiesEnrollmentsBulkStatusesUpdate(
	ctx context.Context,
	c *client.Client,
	body *AgentBulkStatusUpdateOpportunityEnrollmentsRequest,
) (*AgentBulkStatusUpdateOpportunityEnrollmentsResponse, error) {
	path := "/api/v2/workforcemanagement/agents/opportunities/enrollments/bulk/statuses/update"

	query := url.Values{}
	var out *AgentBulkStatusUpdateOpportunityEnrollmentsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementAgentsOpportunitiesQueryOptions struct {
	Expand               *string
	ForceDownloadService *bool
}

// PostWorkforcemanagementAgentsOpportunitiesQuery calls the POST /api/v2/workforcemanagement/agents/opportunities/query endpoint.
// Query opportunities for the authenticated agent
//
// Queries within the specified date range. Each opportunity includes the agent's enrollment details if they have enrolled.
func PostWorkforcemanagementAgentsOpportunitiesQuery(
	ctx context.Context,
	c *client.Client,
	body *QueryOpportunitiesRequest,
	opts *PostWorkforcemanagementAgentsOpportunitiesQueryOptions,
) (*AgentQueryOpportunitiesResponse, error) {
	path := "/api/v2/workforcemanagement/agents/opportunities/query"

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *AgentQueryOpportunitiesResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementAgentschedulesManagementunitsMineOptions struct {
	ForceAsync           *bool
	ForceDownloadService *bool
}

// PostWorkforcemanagementAgentschedulesManagementunitsMine calls the POST /api/v2/workforcemanagement/agentschedules/managementunits/mine endpoint.
// Fetch agent schedules for the logged in user's management unit
func PostWorkforcemanagementAgentschedulesManagementunitsMine(
	ctx context.Context,
	c *client.Client,
	body *AgentMuScheduleQuery,
	opts *PostWorkforcemanagementAgentschedulesManagementunitsMineOptions,
) (*AgentMuQueryResponse, error) {
	path := "/api/v2/workforcemanagement/agentschedules/managementunits/mine"

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *AgentMuQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementAgentschedulesMineOptions struct {
	Expand []string
}

// PostWorkforcemanagementAgentschedulesMine calls the POST /api/v2/workforcemanagement/agentschedules/mine endpoint.
// Get published schedule for the current user
func PostWorkforcemanagementAgentschedulesMine(
	ctx context.Context,
	c *client.Client,
	body *BuGetCurrentAgentScheduleRequest,
	opts *PostWorkforcemanagementAgentschedulesMineOptions,
) (*BuCurrentAgentScheduleSearchResponse, error) {
	path := "/api/v2/workforcemanagement/agentschedules/mine"

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *BuCurrentAgentScheduleSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementAlternativeshiftsOffersJobs calls the POST /api/v2/workforcemanagement/alternativeshifts/offers/jobs endpoint.
// Request a list of alternative shift offers for a given schedule
func PostWorkforcemanagementAlternativeshiftsOffersJobs(
	ctx context.Context,
	c *client.Client,
	body *AlternativeShiftOffersRequest,
) (*AlternativeShiftAsyncResponse, error) {
	path := "/api/v2/workforcemanagement/alternativeshifts/offers/jobs"

	query := url.Values{}
	var out *AlternativeShiftAsyncResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementAlternativeshiftsOffersSearchJobs calls the POST /api/v2/workforcemanagement/alternativeshifts/offers/search/jobs endpoint.
// Request a search of alternative shift offers for a given shift
func PostWorkforcemanagementAlternativeshiftsOffersSearchJobs(
	ctx context.Context,
	c *client.Client,
	body *AlternativeShiftSearchOffersRequest,
) (*AlternativeShiftAsyncResponse, error) {
	path := "/api/v2/workforcemanagement/alternativeshifts/offers/search/jobs"

	query := url.Values{}
	var out *AlternativeShiftAsyncResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementAlternativeshiftsTrades calls the POST /api/v2/workforcemanagement/alternativeshifts/trades endpoint.
// Create my alternative shift trade using an existing offer's jobId
func PostWorkforcemanagementAlternativeshiftsTrades(
	ctx context.Context,
	c *client.Client,
	body *CreateAlternativeShiftTradeRequest,
) (*AlternativeShiftTradeResponse, error) {
	path := "/api/v2/workforcemanagement/alternativeshifts/trades"

	query := url.Values{}
	var out *AlternativeShiftTradeResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitActivitycodes calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/activitycodes endpoint.
// Create a new activity code
func PostWorkforcemanagementBusinessunitActivitycodes(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *CreateActivityCodeRequest,
) (*BusinessUnitActivityCode, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activitycodes"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *BusinessUnitActivityCode
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitActivityplanDeletionsJobs calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/deletions/jobs endpoint.
// Delete an activity plan
//
// Triggers a job to delete the activity plan. No further changes to the activity plan can be made
func PostWorkforcemanagementBusinessunitActivityplanDeletionsJobs(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	activityPlanId string,
) (*ActivityPlanJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/deletions/jobs"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"activityPlanId"+"}", url.PathEscape(fmt.Sprint(activityPlanId)))

	query := url.Values{}
	var out *ActivityPlanJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitActivityplanOccurrenceDeletionsJobs calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/occurrences/{occurrenceId}/deletions/jobs endpoint.
// Delete an occurrence for the activity plan
//
// Triggers a job to delete an occurrence of the activity plan. The activity plan cannot be updated until the job completes
func PostWorkforcemanagementBusinessunitActivityplanOccurrenceDeletionsJobs(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	activityPlanId string,
	occurrenceId string,
) (*ActivityPlanJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/occurrences/{occurrenceId}/deletions/jobs"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"activityPlanId"+"}", url.PathEscape(fmt.Sprint(activityPlanId)))
	path = strings.ReplaceAll(path, "{"+"occurrenceId"+"}", url.PathEscape(fmt.Sprint(occurrenceId)))

	query := url.Values{}
	var out *ActivityPlanJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitActivityplanOccurrenceSessionUsersDeletionsJobs calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/occurrences/{occurrenceId}/sessions/{sessionId}/users/deletions/jobs endpoint.
// Triggers a job to delete users from a session in the activity plan occurrence
func PostWorkforcemanagementBusinessunitActivityplanOccurrenceSessionUsersDeletionsJobs(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	activityPlanId string,
	occurrenceId string,
	sessionId string,
	body *ActivityPlanDeletionSessionUserIds,
) (*ActivityPlanJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/occurrences/{occurrenceId}/sessions/{sessionId}/users/deletions/jobs"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"activityPlanId"+"}", url.PathEscape(fmt.Sprint(activityPlanId)))
	path = strings.ReplaceAll(path, "{"+"occurrenceId"+"}", url.PathEscape(fmt.Sprint(occurrenceId)))
	path = strings.ReplaceAll(path, "{"+"sessionId"+"}", url.PathEscape(fmt.Sprint(sessionId)))

	query := url.Values{}
	var out *ActivityPlanJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitActivityplanOccurrenceSessionsDeletionsJobs calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/occurrences/{occurrenceId}/sessions/deletions/jobs endpoint.
// Triggers a job to delete sessions for the activity plan occurrence
func PostWorkforcemanagementBusinessunitActivityplanOccurrenceSessionsDeletionsJobs(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	activityPlanId string,
	occurrenceId string,
	body *ActivityPlanDeletionSessionIds,
) (*ActivityPlanJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/occurrences/{occurrenceId}/sessions/deletions/jobs"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"activityPlanId"+"}", url.PathEscape(fmt.Sprint(activityPlanId)))
	path = strings.ReplaceAll(path, "{"+"occurrenceId"+"}", url.PathEscape(fmt.Sprint(occurrenceId)))

	query := url.Values{}
	var out *ActivityPlanJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitActivityplanOccurrencesDeletionsJobs calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/occurrences/deletions/jobs endpoint.
// Delete occurrences for the activity plan
//
// Triggers a job to delete occurrences of the activity plan. The activity plan cannot be updated until the job completes
func PostWorkforcemanagementBusinessunitActivityplanOccurrencesDeletionsJobs(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	activityPlanId string,
	body *ActivityPlanDeletionOccurrenceIds,
) (*ActivityPlanOccurrencesDeletionJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/occurrences/deletions/jobs"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"activityPlanId"+"}", url.PathEscape(fmt.Sprint(activityPlanId)))

	query := url.Values{}
	var out *ActivityPlanOccurrencesDeletionJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitActivityplanRunsJobs calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/runs/jobs endpoint.
// Run an activity plan manually
//
// Triggers a job running the activity plan. The activity plan cannot be updated until the job completes
func PostWorkforcemanagementBusinessunitActivityplanRunsJobs(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	activityPlanId string,
) (*ActivityPlanRunJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans/{activityPlanId}/runs/jobs"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"activityPlanId"+"}", url.PathEscape(fmt.Sprint(activityPlanId)))

	query := url.Values{}
	var out *ActivityPlanRunJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitActivityplans calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans endpoint.
// Create an activity plan
func PostWorkforcemanagementBusinessunitActivityplans(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *CreateActivityPlanRequest,
) (*ActivityPlanResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/activityplans"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *ActivityPlanResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementBusinessunitAdherenceAdjustmentsQueryOptions struct {
	Before   *string
	After    *string
	PageSize *string
}

// PostWorkforcemanagementBusinessunitAdherenceAdjustmentsQuery calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/query endpoint.
// Query adherence adjustments for a business unit. Results will be returned using cursor pagination
func PostWorkforcemanagementBusinessunitAdherenceAdjustmentsQuery(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *BuQueryAdherenceAdjustmentsRequest,
	opts *PostWorkforcemanagementBusinessunitAdherenceAdjustmentsQueryOptions,
) (*CursorAdherenceAdjustmentsListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/query"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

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
	var out *CursorAdherenceAdjustmentsListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitAdherenceAdjustmentsQueryJobs calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/query/jobs endpoint.
// Creates an async query job for adherence adjustments in a business unit.
func PostWorkforcemanagementBusinessunitAdherenceAdjustmentsQueryJobs(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *BuQueryAdherenceAdjustmentsRequest,
) (*BuAdherenceAdjustmentsQueryJob, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/query/jobs"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *BuAdherenceAdjustmentsQueryJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodes calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/reasoncodes endpoint.
// Create an adherence adjustment reason code for a business unit
func PostWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodes(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *CreateAdherenceAdjustmentsReasonCodeRequest,
) (*AdherenceAdjustmentsReasonCode, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/reasoncodes"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *AdherenceAdjustmentsReasonCode
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodesBulk calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/reasoncodes/bulk endpoint.
// Create adherence adjustment reason codes in bulk for a business unit
func PostWorkforcemanagementBusinessunitAdherenceAdjustmentsReasoncodesBulk(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *CreateAdherenceAdjustmentsReasonCodesBulkRequest,
) (*AdherenceAdjustmentsReasonCodesListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/adjustments/reasoncodes/bulk"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *AdherenceAdjustmentsReasonCodesListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementBusinessunitAdherenceExplanationsQueryOptions struct {
	ForceAsync           *bool
	ForceDownloadService *bool
}

// PostWorkforcemanagementBusinessunitAdherenceExplanationsQuery calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/explanations/query endpoint.
// Query adherence explanations across an entire business unit for the requested period
func PostWorkforcemanagementBusinessunitAdherenceExplanationsQuery(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *BuQueryAdherenceExplanationsRequest,
	opts *PostWorkforcemanagementBusinessunitAdherenceExplanationsQueryOptions,
) (*BuQueryAdherenceExplanationsResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/adherence/explanations/query"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *BuQueryAdherenceExplanationsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementBusinessunitAgentschedulesSearchOptions struct {
	ForceAsync           *bool
	ForceDownloadService *bool
}

// PostWorkforcemanagementBusinessunitAgentschedulesSearch calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/agentschedules/search endpoint.
// Search published schedules
func PostWorkforcemanagementBusinessunitAgentschedulesSearch(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *BuSearchAgentSchedulesRequest,
	opts *PostWorkforcemanagementBusinessunitAgentschedulesSearchOptions,
) (*BuAsyncAgentSchedulesSearchResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/agentschedules/search"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *BuAsyncAgentSchedulesSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementBusinessunitAlternativeshiftsTradesSearchOptions struct {
	ForceAsync *bool
}

// PostWorkforcemanagementBusinessunitAlternativeshiftsTradesSearch calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/alternativeshifts/trades/search endpoint.
// List alternative shifts trades for a given management unit or agent
func PostWorkforcemanagementBusinessunitAlternativeshiftsTradesSearch(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *SearchAlternativeShiftTradesRequest,
	opts *PostWorkforcemanagementBusinessunitAlternativeshiftsTradesSearchOptions,
) (*BuListAlternativeShiftTradesResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/alternativeshifts/trades/search"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
	}
	var out *BuListAlternativeShiftTradesResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitCapacityplanCopy calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/{capacityPlanId}/copy endpoint.
// Copy a capacity plan
func PostWorkforcemanagementBusinessunitCapacityplanCopy(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	capacityPlanId string,
	body *CopyCapacityPlanRequest,
) (*CapacityPlanResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/{capacityPlanId}/copy"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"capacityPlanId"+"}", url.PathEscape(fmt.Sprint(capacityPlanId)))

	query := url.Values{}
	var out *CapacityPlanResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitCapacityplanRequirementGenerate calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/{capacityPlanId}/requirement/generate endpoint.
// Regenerate requirements for capacity plan
func PostWorkforcemanagementBusinessunitCapacityplanRequirementGenerate(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	capacityPlanId string,
) (*CapacityPlanStaffingRequirementResult, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/{capacityPlanId}/requirement/generate"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"capacityPlanId"+"}", url.PathEscape(fmt.Sprint(capacityPlanId)))

	query := url.Values{}
	var out *CapacityPlanStaffingRequirementResult
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocations calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/{capacityPlanId}/staffinggroupallocations endpoint.
// Create staffing group allocations for a capacity plan
func PostWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocations(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	capacityPlanId string,
	body *CreateCapacityPlanStaffingGroupMetricChangeRequest,
) (*CapacityPlanStaffingGroupMetricChangeResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/{capacityPlanId}/staffinggroupallocations"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"capacityPlanId"+"}", url.PathEscape(fmt.Sprint(capacityPlanId)))

	query := url.Values{}
	var out *CapacityPlanStaffingGroupMetricChangeResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocationshistoryQuery calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/{capacityPlanId}/staffinggroupallocationshistory/query endpoint.
// Query staffing groups allocations history for a capacity plan
func PostWorkforcemanagementBusinessunitCapacityplanStaffinggroupallocationshistoryQuery(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	capacityPlanId string,
	body *QueryCapacityPlanStaffingGroupMetricChangeHistory,
) (*CapacityPlanStaffingGroupMetricChangeHistoryListResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/{capacityPlanId}/staffinggroupallocationshistory/query"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"capacityPlanId"+"}", url.PathEscape(fmt.Sprint(capacityPlanId)))

	query := url.Values{}
	var out *CapacityPlanStaffingGroupMetricChangeHistoryListResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitCapacityplanningLongtermrequirementsAutomaticbestmethodWeekForecastForceregenerate calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplanning/longtermrequirements/automaticbestmethod/weeks/{weekDateId}/forecasts/{forecastId}/forceregenerate endpoint.
// Force regenerate the latest long term staffing requirements for a business unit
func PostWorkforcemanagementBusinessunitCapacityplanningLongtermrequirementsAutomaticbestmethodWeekForecastForceregenerate(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekDateId string,
	forecastId string,
) (*LongTermRequirementsResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplanning/longtermrequirements/automaticbestmethod/weeks/{weekDateId}/forecasts/{forecastId}/forceregenerate"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekDateId"+"}", url.PathEscape(fmt.Sprint(weekDateId)))
	path = strings.ReplaceAll(path, "{"+"forecastId"+"}", url.PathEscape(fmt.Sprint(forecastId)))

	query := url.Values{}
	var out *LongTermRequirementsResponse
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitCapacityplans calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans endpoint.
// Create a new capacity plan
func PostWorkforcemanagementBusinessunitCapacityplans(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *CapacityPlanRequest,
) (*CapacityPlanResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *CapacityPlanResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitCapacityplansBulkRemove calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/bulk/remove endpoint.
// Delete capacity plans in a business unit
func PostWorkforcemanagementBusinessunitCapacityplansBulkRemove(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *CapacityPlanDeleteRequest,
) error {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/bulk/remove"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostWorkforcemanagementBusinessunitCapacityplansForecastUploadurls calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/forecast/uploadurls endpoint.
// Creates signed upload URLs for importing hourly and daily forecasts for a capacity plan
//
// Returns two upload URLs, one for the hourly forecast and one for the daily forecast. Once both uploads are complete, call POST /capacityplans (new capacity plan) or PATCH /capacityplans/{capacityPlanId} (existing capacity plan) or POST /capacityplans/{capacityPlanId}/copy (copy capacity plan) with both upload keys in importedForecast
func PostWorkforcemanagementBusinessunitCapacityplansForecastUploadurls(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *CapacityPlanForecastImportUploadRequest,
) (*CapacityPlanForecastImportUploadResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/capacityplans/forecast/uploadurls"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *CapacityPlanForecastImportUploadResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitDecisionmetricsUpdate calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/decisionmetrics/update endpoint.
// Initiates the decision metrics update process
func PostWorkforcemanagementBusinessunitDecisionmetricsUpdate(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *DecisionMetricsUpdateJobRequest,
) (*DecisionMetricsUpdateJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/decisionmetrics/update"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *DecisionMetricsUpdateJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitDecisionmetricsUpdateUploadurl calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/decisionmetrics/update/uploadurl endpoint.
// Creates a signed upload URL for updating decision metrics
func PostWorkforcemanagementBusinessunitDecisionmetricsUpdateUploadurl(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *UploadUrlRequestBody,
) (*DecisionMetricsUploadResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/decisionmetrics/update/uploadurl"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *DecisionMetricsUploadResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementBusinessunitIntradayOptions struct {
	ForceAsync *bool
}

// PostWorkforcemanagementBusinessunitIntraday calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/intraday endpoint.
// Get intraday data for the given date for the requested planningGroupIds
func PostWorkforcemanagementBusinessunitIntraday(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *IntradayPlanningGroupRequest,
	opts *PostWorkforcemanagementBusinessunitIntradayOptions,
) (*AsyncIntradayResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/intraday"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
	}
	var out *AsyncIntradayResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportForecastJobs calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/mainforecast/continuousforecast/session/export/forecast/jobs endpoint.
// Create a session export job
func PostWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportForecastJobs(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *AggregatedExportJobRequest,
) (*AggregatedSessionExportJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/mainforecast/continuousforecast/session/export/forecast/jobs"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *AggregatedSessionExportJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportHistoricalJobs calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/mainforecast/continuousforecast/session/export/historical/jobs endpoint.
// Create a historical export job
func PostWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportHistoricalJobs(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *AggregatedExportJobRequest,
) (*AggregatedHistoricalExportJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/mainforecast/continuousforecast/session/export/historical/jobs"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *AggregatedHistoricalExportJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportSnapshotJobs calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/mainforecast/continuousforecast/session/export/snapshot/jobs endpoint.
// Create a snapshot export job
func PostWorkforcemanagementBusinessunitMainforecastContinuousforecastSessionExportSnapshotJobs(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *AggregatedExportSnapshotJobRequest,
) (*AggregatedSnapshotExportJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/mainforecast/continuousforecast/session/export/snapshot/jobs"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *AggregatedSnapshotExportJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitOpportunitiesBulkAdd calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/opportunities/bulk/add endpoint.
// Bulk add opportunities
func PostWorkforcemanagementBusinessunitOpportunitiesBulkAdd(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *BulkAddOpportunitiesRequest,
) (*BulkAddOpportunitiesResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/opportunities/bulk/add"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *BulkAddOpportunitiesResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitOpportunitiesBulkPublish calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/opportunities/bulk/publish endpoint.
// Bulk publish opportunities
//
// Published opportunities become available for agent enrollment when they open. Returns partial success if some opportunities cannot be published.
func PostWorkforcemanagementBusinessunitOpportunitiesBulkPublish(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *BulkOpportunitiesRequest,
) (*BulkPublishOpportunitiesResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/opportunities/bulk/publish"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *BulkPublishOpportunitiesResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitOpportunitiesBulkRemove calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/opportunities/bulk/remove endpoint.
// Bulk remove opportunities
//
// This operation is permanent and cannot be undone. Returns partial success if some opportunities cannot be removed.
func PostWorkforcemanagementBusinessunitOpportunitiesBulkRemove(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *BulkOpportunitiesRequest,
) (*BulkRemoveOpportunitiesResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/opportunities/bulk/remove"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *BulkRemoveOpportunitiesResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitOpportunitiesBulkStatusesUpdate calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/opportunities/bulk/statuses/update endpoint.
// Bulk update opportunities status
//
// If status is Closed, pending enrollments are automatically denied; approved enrollments remain in schedules. Returns partial success if some opportunities cannot be updated.
func PostWorkforcemanagementBusinessunitOpportunitiesBulkStatusesUpdate(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *BulkOpportunitiesStatusUpdateRequest,
) (*BulkOpportunitiesStatusUpdateResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/opportunities/bulk/statuses/update"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *BulkOpportunitiesStatusUpdateResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitOpportunitiesEnrollmentsBulkStatusesUpdate calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/opportunities/enrollments/bulk/statuses/update endpoint.
// Bulk update enrollment status
//
// Updates the status of enrollments (approve/deny). Returns partial success if some enrollments cannot be updated.
func PostWorkforcemanagementBusinessunitOpportunitiesEnrollmentsBulkStatusesUpdate(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *BulkOpportunityEnrollmentsStatusUpdateRequest,
) (*BulkUpdateOpportunityEnrollmentsStatusResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/opportunities/enrollments/bulk/statuses/update"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *BulkUpdateOpportunityEnrollmentsStatusResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementBusinessunitOpportunitiesEnrollmentsQueryOptions struct {
	Expand               *string
	ForceDownloadService *bool
}

// PostWorkforcemanagementBusinessunitOpportunitiesEnrollmentsQuery calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/opportunities/enrollments/query endpoint.
// Query enrollments
//
// For more information about opportunities, use the expand parameter.
func PostWorkforcemanagementBusinessunitOpportunitiesEnrollmentsQuery(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *QueryOpportunityEnrollmentsRequest,
	opts *PostWorkforcemanagementBusinessunitOpportunitiesEnrollmentsQueryOptions,
) (*QueryOpportunityEnrollmentsResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/opportunities/enrollments/query"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *QueryOpportunityEnrollmentsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitOpportunitiesExternalactivitiesQuery calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/opportunities/externalactivities/query endpoint.
// Query opportunities by external activity IDs
func PostWorkforcemanagementBusinessunitOpportunitiesExternalactivitiesQuery(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *BulkOpportunitiesExternalActivitiesRequest,
) (*QueryExternalActivityOpportunitiesResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/opportunities/externalactivities/query"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *QueryExternalActivityOpportunitiesResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementBusinessunitOpportunitiesQueryOptions struct {
	ForceDownloadService *bool
}

// PostWorkforcemanagementBusinessunitOpportunitiesQuery calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/opportunities/query endpoint.
// Query opportunities within the specified date range
func PostWorkforcemanagementBusinessunitOpportunitiesQuery(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *QueryOpportunitiesRequest,
	opts *PostWorkforcemanagementBusinessunitOpportunitiesQueryOptions,
) (*QueryOpportunitiesResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/opportunities/query"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *QueryOpportunitiesResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitPlanninggroups calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/planninggroups endpoint.
// Adds a new planning group
//
// If the request body contains queue references in route paths, routing:queue:view is required in each referenced queue's division.
func PostWorkforcemanagementBusinessunitPlanninggroups(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *CreatePlanningGroupRequest,
) (*PlanningGroup, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/planninggroups"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *PlanningGroup
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitSchedulebidCopy calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId}/copy endpoint.
// Copy a schedule bid
func PostWorkforcemanagementBusinessunitSchedulebidCopy(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
	body *CopyScheduleBid,
) (*ScheduleBid, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId}/copy"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))

	query := url.Values{}
	var out *ScheduleBid
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitSchedulebidGroups calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId}/groups endpoint.
// Add a bid group in a given schedule bid
func PostWorkforcemanagementBusinessunitSchedulebidGroups(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
	body *ScheduleBidGroupCreate,
) (*ScheduleBidGroupResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/{bidId}/groups"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))

	query := url.Values{}
	var out *ScheduleBidGroupResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitSchedulebids calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids endpoint.
// Create a new schedule bid
func PostWorkforcemanagementBusinessunitSchedulebids(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *CreateScheduleBid,
) (*ScheduleBid, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *ScheduleBid
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitSchedulebidsEffectiveschedulesets calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/effectiveschedulesets endpoint.
// Fetch all the agents with effective schedule set for the given BU
func PostWorkforcemanagementBusinessunitSchedulebidsEffectiveschedulesets(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *QueryEffectiveScheduleSetsRequest,
) (*AgentsEffectiveScheduleSetResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/schedulebids/effectiveschedulesets"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *AgentsEffectiveScheduleSetResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitServicegoaltemplates calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/servicegoaltemplates endpoint.
// Adds a new service goal template
func PostWorkforcemanagementBusinessunitServicegoaltemplates(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *CreateServiceGoalTemplate,
) (*ServiceGoalTemplate, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/servicegoaltemplates"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *ServiceGoalTemplate
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementBusinessunitShifttradingTradesEvaluateJobsOptions struct {
	ForceAsync           *bool
	ForceDownloadService *bool
}

// PostWorkforcemanagementBusinessunitShifttradingTradesEvaluateJobs calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/shifttrading/trades/evaluate/jobs endpoint.
// Queries and evaluates against shift trade configuration shift trades in a management unit per week
func PostWorkforcemanagementBusinessunitShifttradingTradesEvaluateJobs(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *EvaluateShiftTradeListJobRequest,
	opts *PostWorkforcemanagementBusinessunitShifttradingTradesEvaluateJobsOptions,
) (*ShiftTradeEvaluateTradesBuJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/shifttrading/trades/evaluate/jobs"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *ShiftTradeEvaluateTradesBuJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementBusinessunitShifttradingTradesQueryJobsOptions struct {
	ForceAsync           *bool
	ForceDownloadService *bool
}

// PostWorkforcemanagementBusinessunitShifttradingTradesQueryJobs calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/shifttrading/trades/query/jobs endpoint.
// Queries shift trades in a management unit per user
func PostWorkforcemanagementBusinessunitShifttradingTradesQueryJobs(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *QueryShiftTradeListJobRequest,
	opts *PostWorkforcemanagementBusinessunitShifttradingTradesQueryJobsOptions,
) (*ShiftTradeQueryTradesBuJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/shifttrading/trades/query/jobs"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *ShiftTradeQueryTradesBuJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementBusinessunitShifttradingTradesStateBulkJobsOptions struct {
	ForceAsync           *bool
	ForceDownloadService *bool
}

// PostWorkforcemanagementBusinessunitShifttradingTradesStateBulkJobs calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/shifttrading/trades/state/bulk/jobs endpoint.
// Bulk update multiple trade states. Permits a supervisor to approve or deny multiple trades.
func PostWorkforcemanagementBusinessunitShifttradingTradesStateBulkJobs(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *BulkUpdateShiftTradeListJobRequest,
	opts *PostWorkforcemanagementBusinessunitShifttradingTradesStateBulkJobsOptions,
) (*ShiftTradeBulkUpdateTradeStateBuJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/shifttrading/trades/state/bulk/jobs"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *ShiftTradeBulkUpdateTradeStateBuJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementBusinessunitShifttradingUnmatchedSearchJobsOptions struct {
	ForceAsync           *bool
	ForceDownloadService *bool
}

// PostWorkforcemanagementBusinessunitShifttradingUnmatchedSearchJobs calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/shifttrading/unmatched/search/jobs endpoint.
// Start an async job to find potential shift trade matches for the current receiving user
func PostWorkforcemanagementBusinessunitShifttradingUnmatchedSearchJobs(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *SearchUnmatchedShiftTradeListJobRequest,
	opts *PostWorkforcemanagementBusinessunitShifttradingUnmatchedSearchJobsOptions,
) (*ShiftTradeSearchUnmatchedTradesBuJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/shifttrading/unmatched/search/jobs"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *ShiftTradeSearchUnmatchedTradesBuJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementBusinessunitShifttradingWeeksSummaryJobsOptions struct {
	ForceAsync *bool
}

// PostWorkforcemanagementBusinessunitShifttradingWeeksSummaryJobs calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/shifttrading/weeks/summary/jobs endpoint.
// Retrieves the summary of shift trades in a matched state per week
func PostWorkforcemanagementBusinessunitShifttradingWeeksSummaryJobs(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *QueryWeekSummaryListJobRequest,
	opts *PostWorkforcemanagementBusinessunitShifttradingWeeksSummaryJobsOptions,
) (*ShiftTradeQueryWeekSummariesBuJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/shifttrading/weeks/summary/jobs"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
	}
	var out *ShiftTradeQueryWeekSummariesBuJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitStaffinggroups calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/staffinggroups endpoint.
// Creates a new staffing group
func PostWorkforcemanagementBusinessunitStaffinggroups(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *CreateStaffingGroupRequest,
) (*StaffingGroupResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/staffinggroups"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *StaffingGroupResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitStaffinggroupsPlanninggroupsQuery calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/staffinggroups/planninggroups/query endpoint.
// Gets a list of planning group to staffing groups list association
func PostWorkforcemanagementBusinessunitStaffinggroupsPlanninggroupsQuery(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *QueryPlanningGroupToStaffingGroupsRequest,
) (*PlanningGroupToStaffingGroupsListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/staffinggroups/planninggroups/query"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *PlanningGroupToStaffingGroupsListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementBusinessunitStaffinggroupsQueryOptions struct {
	ForceDownloadService *bool
}

// PostWorkforcemanagementBusinessunitStaffinggroupsQuery calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/staffinggroups/query endpoint.
// Gets staffing group associations for a list of user IDs
func PostWorkforcemanagementBusinessunitStaffinggroupsQuery(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *QueryUserStaffingGroupListRequest,
	opts *PostWorkforcemanagementBusinessunitStaffinggroupsQueryOptions,
) (*UserStaffingGroupListing, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/staffinggroups/query"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *UserStaffingGroupListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitTimeofflimitGranularityconversion calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId}/granularityconversion endpoint.
// Converts existing time-off limit to another granularity.
func PostWorkforcemanagementBusinessunitTimeofflimitGranularityconversion(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	timeOffLimitId string,
	body *BuConvertTimeOffLimitGranularityJobRequest,
) (*BuConvertTimeOffLimitGranularityJobResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId}/granularityconversion"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"timeOffLimitId"+"}", url.PathEscape(fmt.Sprint(timeOffLimitId)))

	query := url.Values{}
	var out *BuConvertTimeOffLimitGranularityJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitTimeofflimitValuesImport calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId}/values/import endpoint.
// Starts importing the uploaded time-off limit values
//
// Call after uploading the time-off limit values data to the url supplied by the /import/uploadurl route
func PostWorkforcemanagementBusinessunitTimeofflimitValuesImport(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	timeOffLimitId string,
	body *BuImportTimeOffLimitValuesRequest,
) (*BuTimeOffLimitResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId}/values/import"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"timeOffLimitId"+"}", url.PathEscape(fmt.Sprint(timeOffLimitId)))

	query := url.Values{}
	var out *BuTimeOffLimitResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitTimeofflimitValuesImportUploadurl calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId}/values/import/uploadurl endpoint.
// Creates a signed upload URL for importing values into time-off limit
//
// Once the upload is complete, call the /import route to start the import process
func PostWorkforcemanagementBusinessunitTimeofflimitValuesImportUploadurl(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	timeOffLimitId string,
	body *BuTimeOffLimitValuesImportUploadUrlRequest,
) (*BuImportTimeOffLimitValuesUploadResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId}/values/import/uploadurl"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"timeOffLimitId"+"}", url.PathEscape(fmt.Sprint(timeOffLimitId)))

	query := url.Values{}
	var out *BuImportTimeOffLimitValuesUploadResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitTimeofflimitValuesQuery calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId}/values/query endpoint.
// Retrieves time-off limit related values based on a given set of filters.
func PostWorkforcemanagementBusinessunitTimeofflimitValuesQuery(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	timeOffLimitId string,
	body *QueryTimeOffLimitValuesForGranularityRequest,
) (*BuTimeOffLimitValuesForGranularityResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId}/values/query"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"timeOffLimitId"+"}", url.PathEscape(fmt.Sprint(timeOffLimitId)))

	query := url.Values{}
	var out *BuTimeOffLimitValuesForGranularityResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitTimeofflimits calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits endpoint.
// Creates a new time-off limit object
func PostWorkforcemanagementBusinessunitTimeofflimits(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *BuCreateTimeOffLimitRequest,
) (*BuTimeOffLimitResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *BuTimeOffLimitResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitTimeofflimitsValuesQuery calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/values/query endpoint.
// Retrieves time-off limit related values based on a given set of filters. Deprecated: Use /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId}/values/query instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostWorkforcemanagementBusinessunitTimeofflimitsValuesQuery(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *QueryTimeOffLimitValuesRequest,
) (*BuTimeOffLimitValuesResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/values/query"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *BuTimeOffLimitValuesResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitTimeoffplans calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeoffplans endpoint.
// Creates a new time-off plan
func PostWorkforcemanagementBusinessunitTimeoffplans(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *BuCreateTimeOffPlanRequest,
) (*BuTimeOffPlanResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/timeoffplans"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *BuTimeOffPlanResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitUnavailabletimesSchedulesQuery calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/unavailabletimes/schedules/query endpoint.
// Get agent schedule generation unavailable times
func PostWorkforcemanagementBusinessunitUnavailabletimesSchedulesQuery(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *QueryAgentScheduleUnavailableTimesRequest,
) (*QueryAgentScheduleUnavailableTimesResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/unavailabletimes/schedules/query"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *QueryAgentScheduleUnavailableTimesResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitUnavailabletimesSettingsQuery calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/unavailabletimes/settings/query endpoint.
// Query availability management units settings
func PostWorkforcemanagementBusinessunitUnavailabletimesSettingsQuery(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *QueryAvailabilityManagementUnitsSettingsRequest,
) (*QueryAvailabilityManagementUnitsSettingsResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/unavailabletimes/settings/query"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *QueryAvailabilityManagementUnitsSettingsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementBusinessunitWeekScheduleAgentschedulesQueryOptions struct {
	ForceAsync           *bool
	ForceDownloadService *bool
}

// PostWorkforcemanagementBusinessunitWeekScheduleAgentschedulesQuery calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/agentschedules/query endpoint.
// Loads agent schedule data from the schedule. Used in combination with the metadata route
func PostWorkforcemanagementBusinessunitWeekScheduleAgentschedulesQuery(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekId string,
	scheduleId string,
	body *BuQueryAgentSchedulesRequest,
	opts *PostWorkforcemanagementBusinessunitWeekScheduleAgentschedulesQueryOptions,
) (*BuAsyncAgentSchedulesQueryResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/agentschedules/query"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekId"+"}", url.PathEscape(fmt.Sprint(weekId)))
	path = strings.ReplaceAll(path, "{"+"scheduleId"+"}", url.PathEscape(fmt.Sprint(scheduleId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *BuAsyncAgentSchedulesQueryResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitWeekScheduleCopy calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/copy endpoint.
// Copy a schedule
func PostWorkforcemanagementBusinessunitWeekScheduleCopy(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekId string,
	scheduleId string,
	body *BuCopyScheduleRequest,
) (*BuAsyncScheduleResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/copy"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekId"+"}", url.PathEscape(fmt.Sprint(weekId)))
	path = strings.ReplaceAll(path, "{"+"scheduleId"+"}", url.PathEscape(fmt.Sprint(scheduleId)))

	query := url.Values{}
	var out *BuAsyncScheduleResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitWeekSchedulePerformancepredictionsRecalculations calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/performancepredictions/recalculations endpoint.
// Request a daily recalculation of the performance prediction for the associated schedule
func PostWorkforcemanagementBusinessunitWeekSchedulePerformancepredictionsRecalculations(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekId string,
	scheduleId string,
	body *WfmProcessUploadRequest,
) (*PerformancePredictionRecalculationResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/performancepredictions/recalculations"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekId"+"}", url.PathEscape(fmt.Sprint(weekId)))
	path = strings.ReplaceAll(path, "{"+"scheduleId"+"}", url.PathEscape(fmt.Sprint(scheduleId)))

	query := url.Values{}
	var out *PerformancePredictionRecalculationResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitWeekSchedulePerformancepredictionsRecalculationsUploadurl calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/performancepredictions/recalculations/uploadurl endpoint.
// Upload daily activity changes to be able to request a performance prediction recalculation
func PostWorkforcemanagementBusinessunitWeekSchedulePerformancepredictionsRecalculationsUploadurl(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekId string,
	scheduleId string,
	body *UploadUrlRequestBody,
) (*PerformancePredictionRecalculationUploadResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/performancepredictions/recalculations/uploadurl"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekId"+"}", url.PathEscape(fmt.Sprint(weekId)))
	path = strings.ReplaceAll(path, "{"+"scheduleId"+"}", url.PathEscape(fmt.Sprint(scheduleId)))

	query := url.Values{}
	var out *PerformancePredictionRecalculationUploadResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitWeekScheduleReschedule calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/reschedule endpoint.
// Start a rescheduling run
func PostWorkforcemanagementBusinessunitWeekScheduleReschedule(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekId string,
	scheduleId string,
	body *BuRescheduleRequest,
) (*BuAsyncScheduleRunResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/reschedule"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekId"+"}", url.PathEscape(fmt.Sprint(weekId)))
	path = strings.ReplaceAll(path, "{"+"scheduleId"+"}", url.PathEscape(fmt.Sprint(scheduleId)))

	query := url.Values{}
	var out *BuAsyncScheduleRunResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitWeekScheduleUpdate calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/update endpoint.
// Starts processing a schedule update
//
// Call after uploading the schedule data to the url supplied by the /update/uploadurl route
func PostWorkforcemanagementBusinessunitWeekScheduleUpdate(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekId string,
	scheduleId string,
	body *ProcessScheduleUpdateUploadRequest,
) (*BuAsyncScheduleResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/update"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekId"+"}", url.PathEscape(fmt.Sprint(weekId)))
	path = strings.ReplaceAll(path, "{"+"scheduleId"+"}", url.PathEscape(fmt.Sprint(scheduleId)))

	query := url.Values{}
	var out *BuAsyncScheduleResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitWeekScheduleUpdateUploadurl calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/update/uploadurl endpoint.
// Creates a signed upload URL for updating a schedule
//
// Once the upload is complete, call the /{scheduleId}/update route to start the schedule update process
func PostWorkforcemanagementBusinessunitWeekScheduleUpdateUploadurl(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekId string,
	scheduleId string,
	body *UploadUrlRequestBody,
) (*UpdateScheduleUploadResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/{scheduleId}/update/uploadurl"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekId"+"}", url.PathEscape(fmt.Sprint(weekId)))
	path = strings.ReplaceAll(path, "{"+"scheduleId"+"}", url.PathEscape(fmt.Sprint(scheduleId)))

	query := url.Values{}
	var out *UpdateScheduleUploadResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitWeekSchedules calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules endpoint.
// Create a blank schedule
func PostWorkforcemanagementBusinessunitWeekSchedules(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekId string,
	body *BuCreateBlankScheduleRequest,
) (*BuScheduleMetadata, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekId"+"}", url.PathEscape(fmt.Sprint(weekId)))

	query := url.Values{}
	var out *BuScheduleMetadata
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitWeekSchedulesGenerate calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/generate endpoint.
// Generate a schedule
func PostWorkforcemanagementBusinessunitWeekSchedulesGenerate(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekId string,
	body *BuGenerateScheduleRequest,
) (*BuAsyncScheduleRunResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/generate"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekId"+"}", url.PathEscape(fmt.Sprint(weekId)))

	query := url.Values{}
	var out *BuAsyncScheduleRunResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitWeekSchedulesImport calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/import endpoint.
// Starts processing a schedule import
//
// Call after uploading the schedule data to the url supplied by the /import/uploadurl route
func PostWorkforcemanagementBusinessunitWeekSchedulesImport(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekId string,
	body *WfmProcessUploadRequest,
) (*ScheduleUploadProcessingResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/import"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekId"+"}", url.PathEscape(fmt.Sprint(weekId)))

	query := url.Values{}
	var out *ScheduleUploadProcessingResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitWeekSchedulesImportUploadurl calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/import/uploadurl endpoint.
// Creates a signed upload URL for importing a schedule
//
// Once the upload is complete, call the /import route to start the schedule import process
func PostWorkforcemanagementBusinessunitWeekSchedulesImportUploadurl(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekId string,
	body *UploadUrlRequestBody,
) (*ImportScheduleUploadResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekId}/schedules/import/uploadurl"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekId"+"}", url.PathEscape(fmt.Sprint(weekId)))

	query := url.Values{}
	var out *ImportScheduleUploadResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementBusinessunitWeekShorttermforecastCopyOptions struct {
	ForceAsync *bool
}

// PostWorkforcemanagementBusinessunitWeekShorttermforecastCopy calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/{forecastId}/copy endpoint.
// Copy a short term forecast
func PostWorkforcemanagementBusinessunitWeekShorttermforecastCopy(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekDateId string,
	forecastId string,
	body *CopyBuForecastRequest,
	opts *PostWorkforcemanagementBusinessunitWeekShorttermforecastCopyOptions,
) (*AsyncForecastOperationResult, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/{forecastId}/copy"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekDateId"+"}", url.PathEscape(fmt.Sprint(weekDateId)))
	path = strings.ReplaceAll(path, "{"+"forecastId"+"}", url.PathEscape(fmt.Sprint(forecastId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
	}
	var out *AsyncForecastOperationResult
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementBusinessunitWeekShorttermforecastsGenerateOptions struct {
	ForceAsync *bool
}

// PostWorkforcemanagementBusinessunitWeekShorttermforecastsGenerate calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/generate endpoint.
// Generate a short term forecast
func PostWorkforcemanagementBusinessunitWeekShorttermforecastsGenerate(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekDateId string,
	body *GenerateBuForecastRequest,
	opts *PostWorkforcemanagementBusinessunitWeekShorttermforecastsGenerateOptions,
) (*AsyncForecastOperationResult, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/generate"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekDateId"+"}", url.PathEscape(fmt.Sprint(weekDateId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
	}
	var out *AsyncForecastOperationResult
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitWeekShorttermforecastsImport calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/import endpoint.
// Starts importing the uploaded short term forecast
//
// Call after uploading the forecast data to the url supplied by the /import/uploadurl route
func PostWorkforcemanagementBusinessunitWeekShorttermforecastsImport(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekDateId string,
	body *WfmProcessUploadRequest,
) (*ImportForecastResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/import"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekDateId"+"}", url.PathEscape(fmt.Sprint(weekDateId)))

	query := url.Values{}
	var out *ImportForecastResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitWeekShorttermforecastsImportUploadurl calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/import/uploadurl endpoint.
// Creates a signed upload URL for importing a short term forecast
//
// Once the upload is complete, call the /import route to start the short term forecast import process
func PostWorkforcemanagementBusinessunitWeekShorttermforecastsImportUploadurl(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	weekDateId string,
	body *UploadUrlRequestBody,
) (*ImportForecastUploadResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/weeks/{weekDateId}/shorttermforecasts/import/uploadurl"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekDateId"+"}", url.PathEscape(fmt.Sprint(weekDateId)))

	query := url.Values{}
	var out *ImportForecastUploadResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitWorkplanbidCopy calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId}/copy endpoint.
// Copy a work plan bid
func PostWorkforcemanagementBusinessunitWorkplanbidCopy(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
	body *CopyWorkPlanBid,
) (*WorkPlanBid, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId}/copy"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))

	query := url.Values{}
	var out *WorkPlanBid
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitWorkplanbidGroups calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId}/groups endpoint.
// Add a bid group in a given work plan bid
func PostWorkforcemanagementBusinessunitWorkplanbidGroups(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	bidId string,
	body *WorkPlanBidGroupCreate,
) (*WorkPlanBidGroupResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids/{bidId}/groups"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))

	query := url.Values{}
	var out *WorkPlanBidGroupResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementBusinessunitWorkplanbids calls the POST /api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids endpoint.
// Create a new work plan bid
func PostWorkforcemanagementBusinessunitWorkplanbids(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	body *CreateWorkPlanBid,
) (*WorkPlanBid, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/workplanbids"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))

	query := url.Values{}
	var out *WorkPlanBid
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementBusinessunitsOptions struct {
	IncludeSchedulingDefaultMessageSeverities *bool
}

// PostWorkforcemanagementBusinessunits calls the POST /api/v2/workforcemanagement/businessunits endpoint.
// Add a new business unit
//
// It may take a minute or two for a new business unit to be available for api operations
func PostWorkforcemanagementBusinessunits(
	ctx context.Context,
	c *client.Client,
	body *CreateBusinessUnitRequest,
	opts *PostWorkforcemanagementBusinessunitsOptions,
) (*BusinessUnitResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits"

	query := url.Values{}
	if opts != nil {
		if opts.IncludeSchedulingDefaultMessageSeverities != nil {
			query.Set("includeSchedulingDefaultMessageSeverities", fmt.Sprint(*opts.IncludeSchedulingDefaultMessageSeverities))
		}
	}
	var out *BusinessUnitResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementCalendarUrlIcsOptions struct {
	Language *string
}

// PostWorkforcemanagementCalendarUrlIcs calls the POST /api/v2/workforcemanagement/calendar/url/ics endpoint.
// Create a newly generated calendar link for the current user; if the current user has previously generated one, the generated link will be returned
func PostWorkforcemanagementCalendarUrlIcs(
	ctx context.Context,
	c *client.Client,
	opts *PostWorkforcemanagementCalendarUrlIcsOptions,
) (*CalendarUrlResponse, error) {
	path := "/api/v2/workforcemanagement/calendar/url/ics"

	query := url.Values{}
	if opts != nil {
		if opts.Language != nil {
			query.Set("language", *opts.Language)
		}
	}
	var out *CalendarUrlResponse
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementHistoricaldataBulkRemoveJobs calls the POST /api/v2/workforcemanagement/historicaldata/bulk/remove/jobs endpoint.
// Delete the list of the historical data import entries
func PostWorkforcemanagementHistoricaldataBulkRemoveJobs(
	ctx context.Context,
	c *client.Client,
	body *HistoricalImportDeleteFilesJobRequest,
) (*HistoricalImportDeleteFilesJobResponse, error) {
	path := "/api/v2/workforcemanagement/historicaldata/bulk/remove/jobs"

	query := url.Values{}
	var out *HistoricalImportDeleteFilesJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementHistoricaldataValidate calls the POST /api/v2/workforcemanagement/historicaldata/validate endpoint.
// Trigger validation process for historical import
func PostWorkforcemanagementHistoricaldataValidate(
	ctx context.Context,
	c *client.Client,
	body *ValidationServiceRequest,
) (*ValidationServiceAsyncResponse, error) {
	path := "/api/v2/workforcemanagement/historicaldata/validate"

	query := url.Values{}
	var out *ValidationServiceAsyncResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementIntegrationsHriTimeofftypesJobs calls the POST /api/v2/workforcemanagement/integrations/hris/{hrisIntegrationId}/timeofftypes/jobs endpoint.
// Get list of time off types configured in integration
func PostWorkforcemanagementIntegrationsHriTimeofftypesJobs(
	ctx context.Context,
	c *client.Client,
	hrisIntegrationId string,
) (*HrisTimeOffTypesResponse, error) {
	path := "/api/v2/workforcemanagement/integrations/hris/{hrisIntegrationId}/timeofftypes/jobs"
	path = strings.ReplaceAll(path, "{"+"hrisIntegrationId"+"}", url.PathEscape(fmt.Sprint(hrisIntegrationId)))

	query := url.Values{}
	var out *HrisTimeOffTypesResponse
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementManagementunitAgentsWorkplansQueryOptions struct {
	ForceDownloadService *bool
}

// PostWorkforcemanagementManagementunitAgentsWorkplansQuery calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/agents/workplans/query endpoint.
// Get agents work plans configuration
func PostWorkforcemanagementManagementunitAgentsWorkplansQuery(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	body *GetAgentsWorkPlansRequest,
	opts *PostWorkforcemanagementManagementunitAgentsWorkplansQueryOptions,
) (*AgentsWorkPlansResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/agents/workplans/query"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *AgentsWorkPlansResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementManagementunitAgentschedulesSearchOptions struct {
	ForceAsync           *bool
	ForceDownloadService *bool
}

// PostWorkforcemanagementManagementunitAgentschedulesSearch calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/agentschedules/search endpoint.
// Query published schedules for given given time range for set of users
func PostWorkforcemanagementManagementunitAgentschedulesSearch(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	body *BuSearchAgentSchedulesRequest,
	opts *PostWorkforcemanagementManagementunitAgentschedulesSearchOptions,
) (*BuAsyncAgentSchedulesSearchResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/agentschedules/search"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *BuAsyncAgentSchedulesSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementManagementunitHistoricaladherencequery calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/historicaladherencequery endpoint.
// Request a historical adherence report
//
// The maximum supported range for historical adherence queries is 31 days, or 7 days with includeExceptions = true
func PostWorkforcemanagementManagementunitHistoricaladherencequery(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	body *WfmHistoricalAdherenceQuery,
) (*WfmHistoricalAdherenceResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/historicaladherencequery"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *WfmHistoricalAdherenceResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementManagementunitMove calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/move endpoint.
// Move the requested management unit to a new business unit
//
// Returns status 200 if the management unit is already in the requested business unit
func PostWorkforcemanagementManagementunitMove(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	body *MoveManagementUnitRequest,
) (*MoveManagementUnitResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/move"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *MoveManagementUnitResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementManagementunitSchedulesSearch calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/schedules/search endpoint.
// Query published schedules for given given time range for set of users
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostWorkforcemanagementManagementunitSchedulesSearch(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	body *UserListScheduleRequestBody,
) (*UserScheduleContainer, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/schedules/search"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *UserScheduleContainer
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementManagementunitShrinkageJobs calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/shrinkage/jobs endpoint.
// Request a historical shrinkage report
//
// The maximum supported range for historical shrinkage queries is up to 32 days. Historical Shrinkage for a given date range can be queried in two modes - granular and aggregated. To see granular shrinkage information, provide granularity in the request body.
func PostWorkforcemanagementManagementunitShrinkageJobs(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	body *WfmHistoricalShrinkageRequest,
) (*WfmHistoricalShrinkageResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/shrinkage/jobs"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *WfmHistoricalShrinkageResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementManagementunitTimeofflimits calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/timeofflimits endpoint.
// Creates a new time off limit object under management unit.
//
// Only one limit object is allowed under management unit, so an attempt to create second object will fail. Deprecated: Use /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostWorkforcemanagementManagementunitTimeofflimits(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	body *CreateTimeOffLimitRequest,
) (*TimeOffLimit, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/timeofflimits"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *TimeOffLimit
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementManagementunitTimeofflimitsValuesQuery calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/timeofflimits/values/query endpoint.
// Retrieves time off limit related values based on a given set of filters. Deprecated: Use /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId}/values/query instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostWorkforcemanagementManagementunitTimeofflimitsValuesQuery(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	body *QueryTimeOffLimitValuesRequest,
) (*QueryTimeOffLimitValuesResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/timeofflimits/values/query"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *QueryTimeOffLimitValuesResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementManagementunitTimeoffplans calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffplans endpoint.
// Creates a new time off plan. Deprecated: Use /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeoffplans instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostWorkforcemanagementManagementunitTimeoffplans(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	body *CreateTimeOffPlanRequest,
) (*TimeOffPlan, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffplans"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *TimeOffPlan
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementManagementunitTimeoffrequests calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffrequests endpoint.
// Create a new time off request
func PostWorkforcemanagementManagementunitTimeoffrequests(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	body *CreateAdminTimeOffRequest,
) (*TimeOffRequestList, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffrequests"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *TimeOffRequestList
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementManagementunitTimeoffrequestsEvaluateJobs calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffrequests/evaluate/jobs endpoint.
// Evaluate a list of time-off requests for auto-approval
func PostWorkforcemanagementManagementunitTimeoffrequestsEvaluateJobs(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	body *EvaluateTimeOffRequest,
) (*EvaluateTimeOffJobResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffrequests/evaluate/jobs"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *EvaluateTimeOffJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementManagementunitTimeoffrequestsIntegrationstatusQuery calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffrequests/integrationstatus/query endpoint.
// Retrieves integration statuses for a list of time off requests
func PostWorkforcemanagementManagementunitTimeoffrequestsIntegrationstatusQuery(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	body *QueryTimeOffIntegrationStatusRequest,
) (*UserTimeOffIntegrationStatusResponseListing, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffrequests/integrationstatus/query"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *UserTimeOffIntegrationStatusResponseListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementManagementunitTimeoffrequestsQueryOptions struct {
	ForceDownloadService *bool
}

// PostWorkforcemanagementManagementunitTimeoffrequestsQuery calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffrequests/query endpoint.
// Fetches time off requests matching the conditions specified in the request body
//
// Request body requires one of the following: statuses == [Pending] or date range to be specified and less than or equal to 33 days. All other fields are filters
func PostWorkforcemanagementManagementunitTimeoffrequestsQuery(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	body *TimeOffRequestQueryBody,
	opts *PostWorkforcemanagementManagementunitTimeoffrequestsQueryOptions,
) (*TimeOffRequestListing, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffrequests/query"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *TimeOffRequestListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementManagementunitTimeoffrequestsWaitlistpositionsQuery calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffrequests/waitlistpositions/query endpoint.
// Retrieves daily waitlist position for a list of time off requests
func PostWorkforcemanagementManagementunitTimeoffrequestsWaitlistpositionsQuery(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	body *QueryWaitlistPositionsRequest,
) (*WaitlistPositionListing, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/timeoffrequests/waitlistpositions/query"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *WaitlistPositionListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementManagementunitUserTimeoffbalanceJobs calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/users/{userId}/timeoffbalance/jobs endpoint.
// Query time off balances for a given user for specified activity code and dates
func PostWorkforcemanagementManagementunitUserTimeoffbalanceJobs(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	userId string,
	body *TimeOffBalanceRequest,
) (*TimeOffBalancesResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/users/{userId}/timeoffbalance/jobs"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *TimeOffBalancesResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementManagementunitUserTimeoffrequestTimeoffbalanceJobs calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/users/{userId}/timeoffrequests/{timeOffRequestId}/timeoffbalance/jobs endpoint.
// Query time off balances for dates spanned by a given time off request
func PostWorkforcemanagementManagementunitUserTimeoffrequestTimeoffbalanceJobs(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	userId string,
	timeOffRequestId string,
) (*TimeOffBalancesResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/users/{userId}/timeoffrequests/{timeOffRequestId}/timeoffbalance/jobs"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"timeOffRequestId"+"}", url.PathEscape(fmt.Sprint(timeOffRequestId)))

	query := url.Values{}
	var out *TimeOffBalancesResponse
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementManagementunitUserTimeoffrequestsEstimateOptions struct {
	IncludeOnly *string
}

// PostWorkforcemanagementManagementunitUserTimeoffrequestsEstimate calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/users/{userId}/timeoffrequests/estimate endpoint.
// Estimates available time off for an agent
func PostWorkforcemanagementManagementunitUserTimeoffrequestsEstimate(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	userId string,
	body *EstimateAvailableTimeOffRequest,
	opts *PostWorkforcemanagementManagementunitUserTimeoffrequestsEstimateOptions,
) (*EstimateAvailableTimeOffResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/users/{userId}/timeoffrequests/estimate"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeOnly != nil {
			query.Set("includeOnly", *opts.IncludeOnly)
		}
	}
	var out *EstimateAvailableTimeOffResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementManagementunitWeekShifttradeMatch calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/weeks/{weekDateId}/shifttrades/{tradeId}/match endpoint.
// Matches a shift trade. This route can only be called by the receiving agent
//
// Deprecated. Use new route instead (/shifttrading/trades/{tradeId}/match/jobs)
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostWorkforcemanagementManagementunitWeekShifttradeMatch(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	weekDateId string,
	tradeId string,
	body *MatchShiftTradeRequest,
) (*MatchShiftTradeResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/weeks/{weekDateId}/shifttrades/{tradeId}/match"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekDateId"+"}", url.PathEscape(fmt.Sprint(weekDateId)))
	path = strings.ReplaceAll(path, "{"+"tradeId"+"}", url.PathEscape(fmt.Sprint(tradeId)))

	query := url.Values{}
	var out *MatchShiftTradeResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementManagementunitWeekShifttrades calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/weeks/{weekDateId}/shifttrades endpoint.
// Adds a shift trade
//
// Deprecated. Use new route instead (/shifttrading/trades/jobs)
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostWorkforcemanagementManagementunitWeekShifttrades(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	weekDateId string,
	body *AddShiftTradeRequest,
) (*ShiftTradeResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/weeks/{weekDateId}/shifttrades"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekDateId"+"}", url.PathEscape(fmt.Sprint(weekDateId)))

	query := url.Values{}
	var out *ShiftTradeResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementManagementunitWeekShifttradesSearchOptions struct {
	ForceDownloadService *bool
}

// PostWorkforcemanagementManagementunitWeekShifttradesSearch calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/weeks/{weekDateId}/shifttrades/search endpoint.
// Searches for potential shift trade matches for the current agent
//
// Deprecated. Use new route instead (/businessunits/{businessUnitId}/shifttrading/unmatched/search/jobs)
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostWorkforcemanagementManagementunitWeekShifttradesSearch(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	weekDateId string,
	body *SearchShiftTradesRequest,
	opts *PostWorkforcemanagementManagementunitWeekShifttradesSearchOptions,
) (*SearchShiftTradesResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/weeks/{weekDateId}/shifttrades/search"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekDateId"+"}", url.PathEscape(fmt.Sprint(weekDateId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *SearchShiftTradesResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementManagementunitWeekShifttradesStateBulkOptions struct {
	ForceAsync *bool
}

// PostWorkforcemanagementManagementunitWeekShifttradesStateBulk calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/weeks/{weekDateId}/shifttrades/state/bulk endpoint.
// Updates the state of a batch of shift trades
//
// Admin functionality is not supported with "mine". Deprecated. Use new route instead (/businessunits/{buId}/shifttrading/trades/state/bulk/jobs)
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostWorkforcemanagementManagementunitWeekShifttradesStateBulk(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	weekDateId string,
	body *BulkShiftTradeStateUpdateRequest,
	opts *PostWorkforcemanagementManagementunitWeekShifttradesStateBulkOptions,
) (*BulkUpdateShiftTradeStateResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/weeks/{weekDateId}/shifttrades/state/bulk"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"weekDateId"+"}", url.PathEscape(fmt.Sprint(weekDateId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
	}
	var out *BulkUpdateShiftTradeStateResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementManagementunitWorkplanCopy calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/workplans/{workPlanId}/copy endpoint.
// Create a copy of work plan
func PostWorkforcemanagementManagementunitWorkplanCopy(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	workPlanId string,
	body *CopyWorkPlan,
) (*WorkPlan, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/workplans/{workPlanId}/copy"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"workPlanId"+"}", url.PathEscape(fmt.Sprint(workPlanId)))

	query := url.Values{}
	var out *WorkPlan
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementManagementunitWorkplanValidateOptions struct {
	Expand []string
}

// PostWorkforcemanagementManagementunitWorkplanValidate calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/workplans/{workPlanId}/validate endpoint.
// Validate Work Plan
func PostWorkforcemanagementManagementunitWorkplanValidate(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	workPlanId string,
	body *WorkPlanValidationRequest,
	opts *PostWorkforcemanagementManagementunitWorkplanValidateOptions,
) (*ValidateWorkPlanResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/workplans/{workPlanId}/validate"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"workPlanId"+"}", url.PathEscape(fmt.Sprint(workPlanId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *ValidateWorkPlanResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementManagementunitWorkplanrotationCopy calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/workplanrotations/{workPlanRotationId}/copy endpoint.
// Create a copy of work plan rotation
func PostWorkforcemanagementManagementunitWorkplanrotationCopy(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	workPlanRotationId string,
	body *CopyWorkPlanRotationRequest,
) (*WorkPlanRotationResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/workplanrotations/{workPlanRotationId}/copy"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"workPlanRotationId"+"}", url.PathEscape(fmt.Sprint(workPlanRotationId)))

	query := url.Values{}
	var out *WorkPlanRotationResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementManagementunitWorkplanrotations calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/workplanrotations endpoint.
// Create a new work plan rotation
func PostWorkforcemanagementManagementunitWorkplanrotations(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	body *AddWorkPlanRotationRequest,
) (*WorkPlanRotationResponse, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/workplanrotations"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	var out *WorkPlanRotationResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementManagementunitWorkplansOptions struct {
	ValidationMode *string
}

// PostWorkforcemanagementManagementunitWorkplans calls the POST /api/v2/workforcemanagement/managementunits/{managementUnitId}/workplans endpoint.
// Create a new work plan
func PostWorkforcemanagementManagementunitWorkplans(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	body *CreateWorkPlan,
	opts *PostWorkforcemanagementManagementunitWorkplansOptions,
) (*WorkPlan, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/workplans"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))

	query := url.Values{}
	if opts != nil {
		if opts.ValidationMode != nil {
			query.Set("validationMode", *opts.ValidationMode)
		}
	}
	var out *WorkPlan
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementManagementunits calls the POST /api/v2/workforcemanagement/managementunits endpoint.
// Add a management unit
//
// It may take a minute or two for a new management unit to be available for api operations
func PostWorkforcemanagementManagementunits(
	ctx context.Context,
	c *client.Client,
	body *CreateManagementUnitApiRequest,
) (*ManagementUnit, error) {
	path := "/api/v2/workforcemanagement/managementunits"

	query := url.Values{}
	var out *ManagementUnit
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementNotificationsUpdate calls the POST /api/v2/workforcemanagement/notifications/update endpoint.
// Mark a list of notifications as read or unread
func PostWorkforcemanagementNotificationsUpdate(
	ctx context.Context,
	c *client.Client,
	body *UpdateNotificationsRequest,
) (*UpdateNotificationsResponse, error) {
	path := "/api/v2/workforcemanagement/notifications/update"

	query := url.Values{}
	var out *UpdateNotificationsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementSchedules calls the POST /api/v2/workforcemanagement/schedules endpoint.
// Get published schedule for the current user
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostWorkforcemanagementSchedules(
	ctx context.Context,
	c *client.Client,
	body *CurrentUserScheduleRequestBody,
) (*UserScheduleContainer, error) {
	path := "/api/v2/workforcemanagement/schedules"

	query := url.Values{}
	var out *UserScheduleContainer
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementSelfscheduleJobs calls the POST /api/v2/workforcemanagement/selfschedule/jobs endpoint.
// Agent starts an async job to edit a shift request by updating the start time of one or more activities.
func PostWorkforcemanagementSelfscheduleJobs(
	ctx context.Context,
	c *client.Client,
	body *SelfScheduleJobRequest,
) (*SelfScheduleJob, error) {
	path := "/api/v2/workforcemanagement/selfschedule/jobs"

	query := url.Values{}
	var out *SelfScheduleJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementSelfscheduleOffersJobs calls the POST /api/v2/workforcemanagement/selfschedule/offers/jobs endpoint.
// Agent starts async job to search for best time for offers
func PostWorkforcemanagementSelfscheduleOffersJobs(
	ctx context.Context,
	c *client.Client,
	body *SelfScheduleOffersJobRequest,
) (*SelfScheduleOffersJob, error) {
	path := "/api/v2/workforcemanagement/selfschedule/offers/jobs"

	query := url.Values{}
	var out *SelfScheduleOffersJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementShifttradingTradeJobsOptions struct {
	ForceAsync *bool
}

// PostWorkforcemanagementShifttradingTradeJobs calls the POST /api/v2/workforcemanagement/shifttrading/trades/{tradeId}/jobs endpoint.
// Updates a shift trade. This route can only be called by the initiating user
func PostWorkforcemanagementShifttradingTradeJobs(
	ctx context.Context,
	c *client.Client,
	tradeId string,
	body *UpdateShiftTradeJobRequest,
	opts *PostWorkforcemanagementShifttradingTradeJobsOptions,
) (*ShiftTradeUpdateTradeJobResponse, error) {
	path := "/api/v2/workforcemanagement/shifttrading/trades/{tradeId}/jobs"
	path = strings.ReplaceAll(path, "{"+"tradeId"+"}", url.PathEscape(fmt.Sprint(tradeId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
	}
	var out *ShiftTradeUpdateTradeJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementShifttradingTradeMatchJobsOptions struct {
	ForceAsync *bool
}

// PostWorkforcemanagementShifttradingTradeMatchJobs calls the POST /api/v2/workforcemanagement/shifttrading/trades/{tradeId}/match/jobs endpoint.
// Matches a shift trade. This route can only be called by the receiving user
func PostWorkforcemanagementShifttradingTradeMatchJobs(
	ctx context.Context,
	c *client.Client,
	tradeId string,
	body *MatchShiftTradeJobRequest,
	opts *PostWorkforcemanagementShifttradingTradeMatchJobsOptions,
) (*ShiftTradeMatchTradeJobResponse, error) {
	path := "/api/v2/workforcemanagement/shifttrading/trades/{tradeId}/match/jobs"
	path = strings.ReplaceAll(path, "{"+"tradeId"+"}", url.PathEscape(fmt.Sprint(tradeId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
	}
	var out *ShiftTradeMatchTradeJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementShifttradingTradeStateJobsOptions struct {
	ForceAsync *bool
}

// PostWorkforcemanagementShifttradingTradeStateJobs calls the POST /api/v2/workforcemanagement/shifttrading/trades/{tradeId}/state/jobs endpoint.
// Update trade state by a user
func PostWorkforcemanagementShifttradingTradeStateJobs(
	ctx context.Context,
	c *client.Client,
	tradeId string,
	body *UpdateShiftTradeStateJobRequest,
	opts *PostWorkforcemanagementShifttradingTradeStateJobsOptions,
) (*ShiftTradeUpdateTradeStateJobResponse, error) {
	path := "/api/v2/workforcemanagement/shifttrading/trades/{tradeId}/state/jobs"
	path = strings.ReplaceAll(path, "{"+"tradeId"+"}", url.PathEscape(fmt.Sprint(tradeId)))

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
	}
	var out *ShiftTradeUpdateTradeStateJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementShifttradingTradesJobsOptions struct {
	ForceAsync *bool
}

// PostWorkforcemanagementShifttradingTradesJobs calls the POST /api/v2/workforcemanagement/shifttrading/trades/jobs endpoint.
// Add a shift trade job
func PostWorkforcemanagementShifttradingTradesJobs(
	ctx context.Context,
	c *client.Client,
	body *AddShiftTradeJobRequest,
	opts *PostWorkforcemanagementShifttradingTradesJobsOptions,
) (*ShiftTradeAddTradeJobResponse, error) {
	path := "/api/v2/workforcemanagement/shifttrading/trades/jobs"

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
	}
	var out *ShiftTradeAddTradeJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementShifttradingTradesMineQueryJobsOptions struct {
	ForceAsync           *bool
	ForceDownloadService *bool
}

// PostWorkforcemanagementShifttradingTradesMineQueryJobs calls the POST /api/v2/workforcemanagement/shifttrading/trades/mine/query/jobs endpoint.
// Retrieve all my shift trades where I am either the initiating or receiving user
func PostWorkforcemanagementShifttradingTradesMineQueryJobs(
	ctx context.Context,
	c *client.Client,
	body *QueryAgentShiftTradeListJobRequest,
	opts *PostWorkforcemanagementShifttradingTradesMineQueryJobsOptions,
) (*ShiftTradeQueryAgentTradesJobResponse, error) {
	path := "/api/v2/workforcemanagement/shifttrading/trades/mine/query/jobs"

	query := url.Values{}
	if opts != nil {
		if opts.ForceAsync != nil {
			query.Set("forceAsync", fmt.Sprint(*opts.ForceAsync))
		}
		if opts.ForceDownloadService != nil {
			query.Set("forceDownloadService", fmt.Sprint(*opts.ForceDownloadService))
		}
	}
	var out *ShiftTradeQueryAgentTradesJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementTeamAdherenceHistorical calls the POST /api/v2/workforcemanagement/teams/{teamId}/adherence/historical endpoint.
// Request a teams historical adherence report
//
// The maximum supported range for historical adherence queries is 31 days, or 7 days with includeExceptions = true
func PostWorkforcemanagementTeamAdherenceHistorical(
	ctx context.Context,
	c *client.Client,
	teamId string,
	body *WfmHistoricalAdherenceQueryForTeams,
) (*WfmHistoricalAdherenceResponse, error) {
	path := "/api/v2/workforcemanagement/teams/{teamId}/adherence/historical"
	path = strings.ReplaceAll(path, "{"+"teamId"+"}", url.PathEscape(fmt.Sprint(teamId)))

	query := url.Values{}
	var out *WfmHistoricalAdherenceResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementTeamShrinkageJobs calls the POST /api/v2/workforcemanagement/teams/{teamId}/shrinkage/jobs endpoint.
// Request a historical shrinkage report
//
// The maximum supported range for historical shrinkage queries is up to 32 days
func PostWorkforcemanagementTeamShrinkageJobs(
	ctx context.Context,
	c *client.Client,
	teamId string,
	body *WfmHistoricalShrinkageTeamsRequest,
) (*WfmHistoricalShrinkageResponse, error) {
	path := "/api/v2/workforcemanagement/teams/{teamId}/shrinkage/jobs"
	path = strings.ReplaceAll(path, "{"+"teamId"+"}", url.PathEscape(fmt.Sprint(teamId)))

	query := url.Values{}
	var out *WfmHistoricalShrinkageResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementTimeoffbalanceJobs calls the POST /api/v2/workforcemanagement/timeoffbalance/jobs endpoint.
// Query time off balances for the current user for specified activity code and dates
func PostWorkforcemanagementTimeoffbalanceJobs(
	ctx context.Context,
	c *client.Client,
	body *TimeOffBalanceRequest,
) (*TimeOffBalancesResponse, error) {
	path := "/api/v2/workforcemanagement/timeoffbalance/jobs"

	query := url.Values{}
	var out *TimeOffBalancesResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementTimeofflimitsAvailableQuery calls the POST /api/v2/workforcemanagement/timeofflimits/available/query endpoint.
// Queries available time off for the current user
func PostWorkforcemanagementTimeofflimitsAvailableQuery(
	ctx context.Context,
	c *client.Client,
	body *AvailableTimeOffRequest,
) (*AvailableTimeOffResponse, error) {
	path := "/api/v2/workforcemanagement/timeofflimits/available/query"

	query := url.Values{}
	var out *AvailableTimeOffResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementTimeoffrequests calls the POST /api/v2/workforcemanagement/timeoffrequests endpoint.
// Create a time off request for the current user
func PostWorkforcemanagementTimeoffrequests(
	ctx context.Context,
	c *client.Client,
	body *CreateAgentTimeOffRequest,
) (*TimeOffRequestResponse, error) {
	path := "/api/v2/workforcemanagement/timeoffrequests"

	query := url.Values{}
	var out *TimeOffRequestResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostWorkforcemanagementTimeoffrequestsEstimateOptions struct {
	IncludeOnly *string
}

// PostWorkforcemanagementTimeoffrequestsEstimate calls the POST /api/v2/workforcemanagement/timeoffrequests/estimate endpoint.
// Estimates available time off for current user
func PostWorkforcemanagementTimeoffrequestsEstimate(
	ctx context.Context,
	c *client.Client,
	body *EstimateAvailableTimeOffRequest,
	opts *PostWorkforcemanagementTimeoffrequestsEstimateOptions,
) (*EstimateAvailableTimeOffResponse, error) {
	path := "/api/v2/workforcemanagement/timeoffrequests/estimate"

	query := url.Values{}
	if opts != nil {
		if opts.IncludeOnly != nil {
			query.Set("includeOnly", *opts.IncludeOnly)
		}
	}
	var out *EstimateAvailableTimeOffResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementTimeoffrequestsIntegrationstatusQuery calls the POST /api/v2/workforcemanagement/timeoffrequests/integrationstatus/query endpoint.
// Retrieves integration statuses for a list of current user time off requests
func PostWorkforcemanagementTimeoffrequestsIntegrationstatusQuery(
	ctx context.Context,
	c *client.Client,
	body *CurrentUserTimeOffIntegrationStatusRequest,
) (*TimeOffIntegrationStatusResponseListing, error) {
	path := "/api/v2/workforcemanagement/timeoffrequests/integrationstatus/query"

	query := url.Values{}
	var out *TimeOffIntegrationStatusResponseListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementUnavailabletimesQuery calls the POST /api/v2/workforcemanagement/unavailabletimes/query endpoint.
// Get agent unavailable times
func PostWorkforcemanagementUnavailabletimesQuery(
	ctx context.Context,
	c *client.Client,
	body *QueryAgentUnavailableTimesRequest,
) (*UnavailableTimeListing, error) {
	path := "/api/v2/workforcemanagement/unavailabletimes/query"

	query := url.Values{}
	var out *UnavailableTimeListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementUnavailabletimesValidationJobs calls the POST /api/v2/workforcemanagement/unavailabletimes/validation/jobs endpoint.
// Validates proposed changes to an agent's unavailable time spans against scheduling rules and constraints for a specific week
func PostWorkforcemanagementUnavailabletimesValidationJobs(
	ctx context.Context,
	c *client.Client,
	body *ValidateAgentUnavailableTimesRequest,
) (*ValidateAgentUnavailableTimesResponse, error) {
	path := "/api/v2/workforcemanagement/unavailabletimes/validation/jobs"

	query := url.Values{}
	var out *ValidateAgentUnavailableTimesResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostWorkforcemanagementUsersActivity calls the POST /api/v2/workforcemanagement/users/activity endpoint.
// Get a list of UserScheduleAdherence records for the requested users
func PostWorkforcemanagementUsersActivity(
	ctx context.Context,
	c *client.Client,
	body *UsersActivityRequest,
) (*UserActivityListing, error) {
	path := "/api/v2/workforcemanagement/users/activity"

	query := url.Values{}
	var out *UserActivityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutWorkforcemanagementAgentIntegrationsHris calls the PUT /api/v2/workforcemanagement/agents/{agentId}/integrations/hris endpoint.
// Update integrations for agent
func PutWorkforcemanagementAgentIntegrationsHris(
	ctx context.Context,
	c *client.Client,
	agentId string,
	body *AgentIntegrationsRequest,
) (*AgentIntegrationsResponse, error) {
	path := "/api/v2/workforcemanagement/agents/{agentId}/integrations/hris"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))

	query := url.Values{}
	var out *AgentIntegrationsResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutWorkforcemanagementBusinessunitTimeofflimitValues calls the PUT /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId}/values endpoint.
// Sets daily values for a date range of time-off limit object
//
// Note that only limit daily values can be set through API, allocated and waitlisted values are read-only for time-off limit API
func PutWorkforcemanagementBusinessunitTimeofflimitValues(
	ctx context.Context,
	c *client.Client,
	businessUnitId string,
	timeOffLimitId string,
	body *BuSetTimeOffLimitValuesRequest,
) (*BuTimeOffLimitResponse, error) {
	path := "/api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId}/values"
	path = strings.ReplaceAll(path, "{"+"businessUnitId"+"}", url.PathEscape(fmt.Sprint(businessUnitId)))
	path = strings.ReplaceAll(path, "{"+"timeOffLimitId"+"}", url.PathEscape(fmt.Sprint(timeOffLimitId)))

	query := url.Values{}
	var out *BuTimeOffLimitResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutWorkforcemanagementManagementunitTimeofflimitValues calls the PUT /api/v2/workforcemanagement/managementunits/{managementUnitId}/timeofflimits/{timeOffLimitId}/values endpoint.
// Sets daily values for a date range of time off limit object
//
// Note that only limit daily values can be set through API, allocated and waitlisted values are read-only for time off limit API. Deprecated: Use /api/v2/workforcemanagement/businessunits/{businessUnitId}/timeofflimits/{timeOffLimitId}/values instead
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PutWorkforcemanagementManagementunitTimeofflimitValues(
	ctx context.Context,
	c *client.Client,
	managementUnitId string,
	timeOffLimitId string,
	body *SetTimeOffLimitValuesRequest,
) (*TimeOffLimit, error) {
	path := "/api/v2/workforcemanagement/managementunits/{managementUnitId}/timeofflimits/{timeOffLimitId}/values"
	path = strings.ReplaceAll(path, "{"+"managementUnitId"+"}", url.PathEscape(fmt.Sprint(managementUnitId)))
	path = strings.ReplaceAll(path, "{"+"timeOffLimitId"+"}", url.PathEscape(fmt.Sprint(timeOffLimitId)))

	query := url.Values{}
	var out *TimeOffLimit
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutWorkforcemanagementSchedulebidPreference calls the PUT /api/v2/workforcemanagement/schedulebids/{bidId}/preference endpoint.
// Update an agent's schedule set preference
func PutWorkforcemanagementSchedulebidPreference(
	ctx context.Context,
	c *client.Client,
	bidId string,
	body *UpdateAgentScheduleBiddingPreference,
) (*AgentScheduleBiddingPreferenceResponse, error) {
	path := "/api/v2/workforcemanagement/schedulebids/{bidId}/preference"
	path = strings.ReplaceAll(path, "{"+"bidId"+"}", url.PathEscape(fmt.Sprint(bidId)))

	query := url.Values{}
	var out *AgentScheduleBiddingPreferenceResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
