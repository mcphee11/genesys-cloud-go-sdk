package coaching

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteCoachingAppointment calls the DELETE /api/v2/coaching/appointments/{appointmentId} endpoint.
// Delete an existing appointment
//
// Permission not required if you are the creator of the appointment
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

// DeleteCoachingAppointmentAnnotation calls the DELETE /api/v2/coaching/appointments/{appointmentId}/annotations/{annotationId} endpoint.
// Delete an existing annotation
//
// You must have the appropriate permission for the type of annotation you are updating. Permission not required if you are the creator or facilitator of the appointment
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

// GetCoachingAppointment calls the GET /api/v2/coaching/appointments/{appointmentId} endpoint.
// Retrieve an appointment
//
// Permission not required if you are the attendee, creator or facilitator of the appointment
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

// GetCoachingAppointmentAnnotation calls the GET /api/v2/coaching/appointments/{appointmentId}/annotations/{annotationId} endpoint.
// Retrieve an annotation.
//
// You must have the appropriate permission for the type of annotation you are creating. Permission not required if you are related to the appointment (only the creator or facilitator can view private annotations).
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

// GetCoachingAppointmentAnnotations calls the GET /api/v2/coaching/appointments/{appointmentId}/annotations endpoint.
// Get a list of annotations.
//
// You must have the appropriate permission for the type of annotation you are creating. Permission not required if you are related to the appointment (only the creator or facilitator can view private annotations).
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

// GetCoachingAppointmentAnnotationsAllPages fetches all pages from GetCoachingAppointmentAnnotations and concatenates Entities into a single *CoachingAnnotationList.
func GetCoachingAppointmentAnnotationsAllPages(
	ctx context.Context,
	c *client.Client,
	appointmentId string,
	opts *GetCoachingAppointmentAnnotationsOptions,
) (*CoachingAnnotationList, error) {
	var reqOpts GetCoachingAppointmentAnnotationsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetCoachingAppointmentAnnotations(
		ctx,
		c,
		appointmentId,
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

		nextPage, err := GetCoachingAppointmentAnnotations(
			ctx,
			c,
			appointmentId,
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

type GetCoachingAppointmentStatusesOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetCoachingAppointmentStatuses calls the GET /api/v2/coaching/appointments/{appointmentId}/statuses endpoint.
// Get the list of status changes for a coaching appointment.
//
// Permission not required if you are an attendee, creator or facilitator of the appointment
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

// GetCoachingAppointmentStatusesAllPages fetches all pages from GetCoachingAppointmentStatuses and concatenates Entities into a single *CoachingAppointmentStatusResponseList.
func GetCoachingAppointmentStatusesAllPages(
	ctx context.Context,
	c *client.Client,
	appointmentId string,
	opts *GetCoachingAppointmentStatusesOptions,
) (*CoachingAppointmentStatusResponseList, error) {
	var reqOpts GetCoachingAppointmentStatusesOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetCoachingAppointmentStatuses(
		ctx,
		c,
		appointmentId,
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

		nextPage, err := GetCoachingAppointmentStatuses(
			ctx,
			c,
			appointmentId,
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

// GetCoachingAppointments calls the GET /api/v2/coaching/appointments endpoint.
// Get appointments for users and optional date range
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

// GetCoachingAppointmentsAllPages fetches all pages from GetCoachingAppointments and concatenates Entities into a single *CoachingAppointmentResponseList.
func GetCoachingAppointmentsAllPages(
	ctx context.Context,
	c *client.Client,
	userIds []string,
	opts *GetCoachingAppointmentsOptions,
) (*CoachingAppointmentResponseList, error) {
	var reqOpts GetCoachingAppointmentsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetCoachingAppointments(
		ctx,
		c,
		userIds,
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

		nextPage, err := GetCoachingAppointments(
			ctx,
			c,
			userIds,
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

// GetCoachingAppointmentsMe calls the GET /api/v2/coaching/appointments/me endpoint.
// Get my appointments for a given date range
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

// GetCoachingAppointmentsMeAllPages fetches all pages from GetCoachingAppointmentsMe and concatenates Entities into a single *CoachingAppointmentResponseList.
func GetCoachingAppointmentsMeAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetCoachingAppointmentsMeOptions,
) (*CoachingAppointmentResponseList, error) {
	var reqOpts GetCoachingAppointmentsMeOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetCoachingAppointmentsMe(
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

		nextPage, err := GetCoachingAppointmentsMe(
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

type GetCoachingNotificationOptions struct {
	Expand []string
}

// GetCoachingNotification calls the GET /api/v2/coaching/notifications/{notificationId} endpoint.
// Get an existing notification
//
// Permission not required if you are the owner of the notification.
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

// GetCoachingNotifications calls the GET /api/v2/coaching/notifications endpoint.
// Retrieve the list of your notifications.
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

// GetCoachingNotificationsAllPages fetches all pages from GetCoachingNotifications and concatenates Entities into a single *CoachingNotificationList.
func GetCoachingNotificationsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetCoachingNotificationsOptions,
) (*CoachingNotificationList, error) {
	var reqOpts GetCoachingNotificationsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetCoachingNotifications(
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

		nextPage, err := GetCoachingNotifications(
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

// GetCoachingScheduleslotsJob calls the GET /api/v2/coaching/scheduleslots/jobs/{jobId} endpoint.
// Retrieve the status of the job for the slots where a coaching appointment can be scheduled.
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

// PatchCoachingAppointment calls the PATCH /api/v2/coaching/appointments/{appointmentId} endpoint.
// Update an existing appointment
//
// Permission not required if you are the creator or facilitator of the appointment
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

// PatchCoachingAppointmentAnnotation calls the PATCH /api/v2/coaching/appointments/{appointmentId}/annotations/{annotationId} endpoint.
// Update an existing annotation.
//
// You must have the appropriate permission for the type of annotation you are updating. Permission not required if you are the creator or facilitator of the appointment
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

// PatchCoachingAppointmentStatus calls the PATCH /api/v2/coaching/appointments/{appointmentId}/status endpoint.
// Update the status of a coaching appointment
//
// Permission not required if you are an attendee, creator or facilitator of the appointment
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

// PatchCoachingNotification calls the PATCH /api/v2/coaching/notifications/{notificationId} endpoint.
// Update an existing notification.
//
// Can only update your own notifications.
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

// PostCoachingAppointmentAnnotations calls the POST /api/v2/coaching/appointments/{appointmentId}/annotations endpoint.
// Create a new annotation.
//
// You must have the appropriate permission for the type of annotation you are creating. Permission not required if you are related to the appointment (only the creator or facilitator can create private annotations).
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

// PostCoachingAppointmentConversations calls the POST /api/v2/coaching/appointments/{appointmentId}/conversations endpoint.
// Add a conversation to an appointment
//
// Permission not required if you are the creator or facilitator of the appointment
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

// PostCoachingAppointments calls the POST /api/v2/coaching/appointments endpoint.
// Create a new appointment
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

// PostCoachingAppointmentsAggregatesQuery calls the POST /api/v2/coaching/appointments/aggregates/query endpoint.
// Retrieve aggregated appointment data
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

// PostCoachingScheduleslotsJobs calls the POST /api/v2/coaching/scheduleslots/jobs endpoint.
// Start job to retrieve the slots where a coaching appointment can be scheduled.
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

// PostCoachingScheduleslotsQuery calls the POST /api/v2/coaching/scheduleslots/query endpoint.
// Get list of possible slots where a coaching appointment can be scheduled.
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
