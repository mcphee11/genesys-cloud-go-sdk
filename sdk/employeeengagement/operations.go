package employeeengagement

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteEmployeeengagementCelebration calls the DELETE /api/v2/employeeengagement/celebrations/{celebrationId} endpoint.
// Deletes a celebration
func DeleteEmployeeengagementCelebration(
	ctx context.Context,
	c *client.Client,
	celebrationId string,
) error {
	path := "/api/v2/employeeengagement/celebrations/{celebrationId}"
	path = strings.ReplaceAll(path, "{"+"celebrationId"+"}", url.PathEscape(fmt.Sprint(celebrationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

type GetEmployeeengagementCelebrationsOptions struct {
	PageNumber *int
	PageSize   *int
}

// GetEmployeeengagementCelebrations calls the GET /api/v2/employeeengagement/celebrations endpoint.
// Get all celebrations
func GetEmployeeengagementCelebrations(
	ctx context.Context,
	c *client.Client,
	opts *GetEmployeeengagementCelebrationsOptions,
) (*GetCelebrationListing, error) {
	path := "/api/v2/employeeengagement/celebrations"

	query := url.Values{}
	if opts != nil {
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *GetCelebrationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetEmployeeengagementCelebrationsAllPages fetches all pages from GetEmployeeengagementCelebrations and concatenates Entities into a single *GetCelebrationListing.
func GetEmployeeengagementCelebrationsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetEmployeeengagementCelebrationsOptions,
) (*GetCelebrationListing, error) {
	var reqOpts GetEmployeeengagementCelebrationsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetEmployeeengagementCelebrations(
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

		nextPage, err := GetEmployeeengagementCelebrations(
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

// GetEmployeeengagementRecognition calls the GET /api/v2/employeeengagement/recognitions/{recognitionId} endpoint.
// Gets a single recognition
func GetEmployeeengagementRecognition(
	ctx context.Context,
	c *client.Client,
	recognitionId string,
) (*Recognition, error) {
	path := "/api/v2/employeeengagement/recognitions/{recognitionId}"
	path = strings.ReplaceAll(path, "{"+"recognitionId"+"}", url.PathEscape(fmt.Sprint(recognitionId)))

	query := url.Values{}
	var out *Recognition
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetEmployeeengagementRecognitionsOptions struct {
	Direction  *string
	Recipient  *string
	DateStart  *string
	DateEnd    *string
	PageSize   *int
	PageNumber *int
}

// GetEmployeeengagementRecognitions calls the GET /api/v2/employeeengagement/recognitions endpoint.
// Gets sent recognitions
func GetEmployeeengagementRecognitions(
	ctx context.Context,
	c *client.Client,
	opts *GetEmployeeengagementRecognitionsOptions,
) (*Recognitions, error) {
	path := "/api/v2/employeeengagement/recognitions"

	query := url.Values{}
	if opts != nil {
		if opts.Direction != nil {
			query.Set("direction", *opts.Direction)
		}
		if opts.Recipient != nil {
			query.Set("recipient", *opts.Recipient)
		}
		if opts.DateStart != nil {
			query.Set("dateStart", *opts.DateStart)
		}
		if opts.DateEnd != nil {
			query.Set("dateEnd", *opts.DateEnd)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *Recognitions
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetEmployeeengagementRecognitionsAllPages fetches all pages from GetEmployeeengagementRecognitions and concatenates Entities into a single *Recognitions.
func GetEmployeeengagementRecognitionsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetEmployeeengagementRecognitionsOptions,
) (*Recognitions, error) {
	var reqOpts GetEmployeeengagementRecognitionsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetEmployeeengagementRecognitions(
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

		nextPage, err := GetEmployeeengagementRecognitions(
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

// PatchEmployeeengagementCelebration calls the PATCH /api/v2/employeeengagement/celebrations/{celebrationId} endpoint.
// Set a state for a celebration
func PatchEmployeeengagementCelebration(
	ctx context.Context,
	c *client.Client,
	celebrationId string,
	body *CelebrationStateParam,
) error {
	path := "/api/v2/employeeengagement/celebrations/{celebrationId}"
	path = strings.ReplaceAll(path, "{"+"celebrationId"+"}", url.PathEscape(fmt.Sprint(celebrationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PostEmployeeengagementRecognitions calls the POST /api/v2/employeeengagement/recognitions endpoint.
// Creates a recognition
func PostEmployeeengagementRecognitions(
	ctx context.Context,
	c *client.Client,
	body *CreateRecognition,
) (*RecognitionBase, error) {
	path := "/api/v2/employeeengagement/recognitions"

	query := url.Values{}
	var out *RecognitionBase
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
