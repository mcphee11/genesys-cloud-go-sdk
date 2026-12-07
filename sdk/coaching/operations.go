package coaching

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteCoachingAppointment: Delete an existing appointment
func DeleteCoachingAppointment(
	ctx context.Context,
	c *client.Client,
	appointmentId string,
) (*CoachingAppointmentReference, error) {
	path := "/api/v2/coaching/appointments/{appointmentId}"
	path = strings.ReplaceAll(path, "{"+"appointmentId"+"}", url.PathEscape(fmt.Sprint(appointmentId)))

	query := url.Values{}
	var out *CoachingAppointmentReference
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteCoachingAppointmentAnnotation: Delete an existing annotation
func DeleteCoachingAppointmentAnnotation(
	ctx context.Context,
	c *client.Client,
	appointmentId string,
	annotationId string,
) error {
	path := "/api/v2/coaching/appointments/{appointmentId}/annotations/{annotationId}"
	path = strings.ReplaceAll(path, "{"+"appointmentId"+"}", url.PathEscape(fmt.Sprint(appointmentId)))
	path = strings.ReplaceAll(path, "{"+"annotationId"+"}", url.PathEscape(fmt.Sprint(annotationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetCoachingAppointment: Retrieve an appointment
func GetCoachingAppointment(
	ctx context.Context,
	c *client.Client,
	appointmentId string,
) (*CoachingAppointmentResponse, error) {
	path := "/api/v2/coaching/appointments/{appointmentId}"
	path = strings.ReplaceAll(path, "{"+"appointmentId"+"}", url.PathEscape(fmt.Sprint(appointmentId)))

	query := url.Values{}
	var out *CoachingAppointmentResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetCoachingAppointmentAnnotation: Retrieve an annotation.
func GetCoachingAppointmentAnnotation(
	ctx context.Context,
	c *client.Client,
	appointmentId string,
	annotationId string,
) (*CoachingAnnotation, error) {
	path := "/api/v2/coaching/appointments/{appointmentId}/annotations/{annotationId}"
	path = strings.ReplaceAll(path, "{"+"appointmentId"+"}", url.PathEscape(fmt.Sprint(appointmentId)))
	path = strings.ReplaceAll(path, "{"+"annotationId"+"}", url.PathEscape(fmt.Sprint(annotationId)))

	query := url.Values{}
	var out *CoachingAnnotation
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetCoachingAppointmentAnnotationsOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetCoachingAppointmentAnnotations: Get a list of annotations.
func GetCoachingAppointmentAnnotations(
	ctx context.Context,
	c *client.Client,
	appointmentId string,
	opts *GetCoachingAppointmentAnnotationsOptions,
) (*CoachingAnnotationList, error) {
	path := "/api/v2/coaching/appointments/{appointmentId}/annotations"
	path = strings.ReplaceAll(path, "{"+"appointmentId"+"}", url.PathEscape(fmt.Sprint(appointmentId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *CoachingAnnotationList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetCoachingAppointmentStatusesOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetCoachingAppointmentStatuses: Get the list of status changes for a coaching appointment.
func GetCoachingAppointmentStatuses(
	ctx context.Context,
	c *client.Client,
	appointmentId string,
	opts *GetCoachingAppointmentStatusesOptions,
) (*CoachingAppointmentStatusResponseList, error) {
	path := "/api/v2/coaching/appointments/{appointmentId}/statuses"
	path = strings.ReplaceAll(path, "{"+"appointmentId"+"}", url.PathEscape(fmt.Sprint(appointmentId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *CoachingAppointmentStatusResponseList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetCoachingAppointmentsOptions struct {
	Interval           *string
	PageNumber         *int
	PageSize           *int
	Statuses           []string
	FacilitatorIds     []string
	SortOrder          *string
	Relationships      []string
	CompletionInterval *string
	Overdue            *string
	IntervalCondition  *string
}

// GetCoachingAppointments: Get appointments for users and optional date range
func GetCoachingAppointments(
	ctx context.Context,
	c *client.Client,
	userIds []string,
	opts *GetCoachingAppointmentsOptions,
) (*CoachingAppointmentResponseList, error) {
	path := "/api/v2/coaching/appointments"

	query := url.Values{}
	for _, v := range userIds {
		if v != "" {
			query.Add("userIds", v)
		}
	}
	if opts != nil {
		if opts.Interval != nil {
			query.Set("interval", *opts.Interval)
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		for _, v := range opts.Statuses {
			if v != "" {
				query.Add("statuses", v)
			}
		}
		for _, v := range opts.FacilitatorIds {
			if v != "" {
				query.Add("facilitatorIds", v)
			}
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Relationships {
			if v != "" {
				query.Add("relationships", v)
			}
		}
		if opts.CompletionInterval != nil {
			query.Set("completionInterval", *opts.CompletionInterval)
		}
		if opts.Overdue != nil {
			query.Set("overdue", *opts.Overdue)
		}
		if opts.IntervalCondition != nil {
			query.Set("intervalCondition", *opts.IntervalCondition)
		}
	}
	var out *CoachingAppointmentResponseList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetCoachingAppointmentsMeOptions struct {
	Interval           *string
	PageNumber         *int
	PageSize           *int
	Statuses           []string
	FacilitatorIds     []string
	SortOrder          *string
	Relationships      []string
	CompletionInterval *string
	Overdue            *string
	IntervalCondition  *string
}

// GetCoachingAppointmentsMe: Get my appointments for a given date range
func GetCoachingAppointmentsMe(
	ctx context.Context,
	c *client.Client,
	opts *GetCoachingAppointmentsMeOptions,
) (*CoachingAppointmentResponseList, error) {
	path := "/api/v2/coaching/appointments/me"

	query := url.Values{}
	if opts != nil {
		if opts.Interval != nil {
			query.Set("interval", *opts.Interval)
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		for _, v := range opts.Statuses {
			if v != "" {
				query.Add("statuses", v)
			}
		}
		for _, v := range opts.FacilitatorIds {
			if v != "" {
				query.Add("facilitatorIds", v)
			}
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		for _, v := range opts.Relationships {
			if v != "" {
				query.Add("relationships", v)
			}
		}
		if opts.CompletionInterval != nil {
			query.Set("completionInterval", *opts.CompletionInterval)
		}
		if opts.Overdue != nil {
			query.Set("overdue", *opts.Overdue)
		}
		if opts.IntervalCondition != nil {
			query.Set("intervalCondition", *opts.IntervalCondition)
		}
	}
	var out *CoachingAppointmentResponseList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetCoachingNotificationOptions struct {
	Expand []string
}

// GetCoachingNotification: Get an existing notification
func GetCoachingNotification(
	ctx context.Context,
	c *client.Client,
	notificationId string,
	opts *GetCoachingNotificationOptions,
) (*CoachingNotification, error) {
	path := "/api/v2/coaching/notifications/{notificationId}"
	path = strings.ReplaceAll(path, "{"+"notificationId"+"}", url.PathEscape(fmt.Sprint(notificationId)))

	query := url.Values{}
	if opts != nil {
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *CoachingNotification
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetCoachingNotificationsOptions struct {
	PageNumber *int
	PageSize   *int
	Expand     []string
}

// GetCoachingNotifications: Retrieve the list of your notifications.
func GetCoachingNotifications(
	ctx context.Context,
	c *client.Client,
	opts *GetCoachingNotificationsOptions,
) (*CoachingNotificationList, error) {
	path := "/api/v2/coaching/notifications"

	query := url.Values{}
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
	}
	var out *CoachingNotificationList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetCoachingScheduleslotsJob: Retrieve the status of the job for the slots where a coaching appointment can be scheduled.
func GetCoachingScheduleslotsJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
) (*CoachingScheduleSlotsJobResponse, error) {
	path := "/api/v2/coaching/scheduleslots/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *CoachingScheduleSlotsJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchCoachingAppointment: Update an existing appointment
func PatchCoachingAppointment(
	ctx context.Context,
	c *client.Client,
	appointmentId string,
	body *UpdateCoachingAppointmentRequest,
) (*CoachingAppointmentResponse, error) {
	path := "/api/v2/coaching/appointments/{appointmentId}"
	path = strings.ReplaceAll(path, "{"+"appointmentId"+"}", url.PathEscape(fmt.Sprint(appointmentId)))

	query := url.Values{}
	var out *CoachingAppointmentResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchCoachingAppointmentAnnotation: Update an existing annotation.
func PatchCoachingAppointmentAnnotation(
	ctx context.Context,
	c *client.Client,
	appointmentId string,
	annotationId string,
	body *CoachingAnnotation,
) (*CoachingAnnotation, error) {
	path := "/api/v2/coaching/appointments/{appointmentId}/annotations/{annotationId}"
	path = strings.ReplaceAll(path, "{"+"appointmentId"+"}", url.PathEscape(fmt.Sprint(appointmentId)))
	path = strings.ReplaceAll(path, "{"+"annotationId"+"}", url.PathEscape(fmt.Sprint(annotationId)))

	query := url.Values{}
	var out *CoachingAnnotation
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchCoachingAppointmentStatus: Update the status of a coaching appointment
func PatchCoachingAppointmentStatus(
	ctx context.Context,
	c *client.Client,
	appointmentId string,
	body *CoachingAppointmentStatusRequest,
) (*CoachingAppointmentStatusResponse, error) {
	path := "/api/v2/coaching/appointments/{appointmentId}/status"
	path = strings.ReplaceAll(path, "{"+"appointmentId"+"}", url.PathEscape(fmt.Sprint(appointmentId)))

	query := url.Values{}
	var out *CoachingAppointmentStatusResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchCoachingNotification: Update an existing notification.
func PatchCoachingNotification(
	ctx context.Context,
	c *client.Client,
	notificationId string,
	body *CoachingNotification,
) (*CoachingNotification, error) {
	path := "/api/v2/coaching/notifications/{notificationId}"
	path = strings.ReplaceAll(path, "{"+"notificationId"+"}", url.PathEscape(fmt.Sprint(notificationId)))

	query := url.Values{}
	var out *CoachingNotification
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostCoachingAppointmentAnnotations: Create a new annotation.
func PostCoachingAppointmentAnnotations(
	ctx context.Context,
	c *client.Client,
	appointmentId string,
	body *CoachingAnnotationCreateRequest,
) (*CoachingAnnotation, error) {
	path := "/api/v2/coaching/appointments/{appointmentId}/annotations"
	path = strings.ReplaceAll(path, "{"+"appointmentId"+"}", url.PathEscape(fmt.Sprint(appointmentId)))

	query := url.Values{}
	var out *CoachingAnnotation
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostCoachingAppointmentConversations: Add a conversation to an appointment
func PostCoachingAppointmentConversations(
	ctx context.Context,
	c *client.Client,
	appointmentId string,
	body *AddConversationRequest,
) (*AddConversationResponse, error) {
	path := "/api/v2/coaching/appointments/{appointmentId}/conversations"
	path = strings.ReplaceAll(path, "{"+"appointmentId"+"}", url.PathEscape(fmt.Sprint(appointmentId)))

	query := url.Values{}
	var out *AddConversationResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostCoachingAppointments: Create a new appointment
func PostCoachingAppointments(
	ctx context.Context,
	c *client.Client,
	body *CreateCoachingAppointmentRequest,
) (*CoachingAppointmentResponse, error) {
	path := "/api/v2/coaching/appointments"

	query := url.Values{}
	var out *CoachingAppointmentResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostCoachingAppointmentsAggregatesQuery: Retrieve aggregated appointment data
func PostCoachingAppointmentsAggregatesQuery(
	ctx context.Context,
	c *client.Client,
	body *CoachingAppointmentAggregateRequest,
) (*CoachingAppointmentAggregateResponse, error) {
	path := "/api/v2/coaching/appointments/aggregates/query"

	query := url.Values{}
	var out *CoachingAppointmentAggregateResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostCoachingScheduleslotsJobs: Start job to retrieve the slots where a coaching appointment can be scheduled.
func PostCoachingScheduleslotsJobs(
	ctx context.Context,
	c *client.Client,
	body *CoachingScheduleSlotsJobRequest,
) (*CoachingScheduleSlotsJobResponse, error) {
	path := "/api/v2/coaching/scheduleslots/jobs"

	query := url.Values{}
	var out *CoachingScheduleSlotsJobResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostCoachingScheduleslotsQuery: Get list of possible slots where a coaching appointment can be scheduled.
func PostCoachingScheduleslotsQuery(
	ctx context.Context,
	c *client.Client,
	body *CoachingSlotsRequest,
) (*CoachingSlotsResponse, error) {
	path := "/api/v2/coaching/scheduleslots/query"

	query := url.Values{}
	var out *CoachingSlotsResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
