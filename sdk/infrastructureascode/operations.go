package infrastructureascode

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

type GetInfrastructureascodeAcceleratorOptions struct {
	PreferredLanguage *string
}

// GetInfrastructureascodeAccelerator calls the GET /api/v2/infrastructureascode/accelerators/{acceleratorId} endpoint.
// Get information about an accelerator
//
// Get the complete metadata specification for an accelerator, including requirements and parameters.
func GetInfrastructureascodeAccelerator(
	ctx context.Context,
	c *client.Client,
	acceleratorId string,
	opts *GetInfrastructureascodeAcceleratorOptions,
) (*AcceleratorSpecification, error) {
	path := "/api/v2/infrastructureascode/accelerators/{acceleratorId}"
	path = strings.ReplaceAll(path, "{"+"acceleratorId"+"}", url.PathEscape(fmt.Sprint(acceleratorId)))

	query := url.Values{}
	if opts != nil {
		if opts.PreferredLanguage != nil {
			query.Set("preferredLanguage", *opts.PreferredLanguage)
		}
	}
	var out *AcceleratorSpecification
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetInfrastructureascodeAcceleratorsOptions struct {
	PageSize       *int
	PageNumber     *int
	SortBy         *string
	SortOrder      *string
	Name           *string
	Description    *string
	Origin         *string
	Type           *string
	Classification *string
	Tags           *string
}

// GetInfrastructureascodeAccelerators calls the GET /api/v2/infrastructureascode/accelerators endpoint.
// Get a list of available accelerators
//
// Search for accelerators that can be run.
func GetInfrastructureascodeAccelerators(
	ctx context.Context,
	c *client.Client,
	opts *GetInfrastructureascodeAcceleratorsOptions,
) (*AcceleratorList, error) {
	path := "/api/v2/infrastructureascode/accelerators"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.Name != nil {
			query.Set("name", *opts.Name)
		}
		if opts.Description != nil {
			query.Set("description", *opts.Description)
		}
		if opts.Origin != nil {
			query.Set("origin", *opts.Origin)
		}
		if opts.Type != nil {
			query.Set("type", *opts.Type)
		}
		if opts.Classification != nil {
			query.Set("classification", *opts.Classification)
		}
		if opts.Tags != nil {
			query.Set("tags", *opts.Tags)
		}
	}
	var out *AcceleratorList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetInfrastructureascodeAcceleratorsAllPages fetches all pages from GetInfrastructureascodeAccelerators and concatenates Entities into a single *AcceleratorList.
func GetInfrastructureascodeAcceleratorsAllPages(
	ctx context.Context,
	c *client.Client,
	opts *GetInfrastructureascodeAcceleratorsOptions,
) (*AcceleratorList, error) {
	var reqOpts GetInfrastructureascodeAcceleratorsOptions
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.PageNumber = client.Ptr(1)

	first, err := GetInfrastructureascodeAccelerators(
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

		nextPage, err := GetInfrastructureascodeAccelerators(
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

type GetInfrastructureascodeJobOptions struct {
	Details *bool
}

// GetInfrastructureascodeJob calls the GET /api/v2/infrastructureascode/jobs/{jobId} endpoint.
// Get job status and results
//
// Get the execution status of a submitted job, optionally including results and error details.
func GetInfrastructureascodeJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
	opts *GetInfrastructureascodeJobOptions,
) (*InfrastructureascodeJob, error) {
	path := "/api/v2/infrastructureascode/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	if opts != nil {
		if opts.Details != nil {
			query.Set("details", fmt.Sprint(*opts.Details))
		}
	}
	var out *InfrastructureascodeJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetInfrastructureascodeJobsOptions struct {
	MaxResults    *int
	IncludeErrors *bool
	SortBy        *string
	SortOrder     *string
	AcceleratorId *string
	SubmittedBy   *string
	Status        *string
}

// GetInfrastructureascodeJobs calls the GET /api/v2/infrastructureascode/jobs endpoint.
// Get job history
//
// Get a history of submitted jobs, optionally including error messages.
func GetInfrastructureascodeJobs(
	ctx context.Context,
	c *client.Client,
	opts *GetInfrastructureascodeJobsOptions,
) (*InfrastructureascodeJob, error) {
	path := "/api/v2/infrastructureascode/jobs"

	query := url.Values{}
	if opts != nil {
		if opts.MaxResults != nil {
			query.Set("maxResults", fmt.Sprint(*opts.MaxResults))
		}
		if opts.IncludeErrors != nil {
			query.Set("includeErrors", fmt.Sprint(*opts.IncludeErrors))
		}
		if opts.SortBy != nil {
			query.Set("sortBy", *opts.SortBy)
		}
		if opts.SortOrder != nil {
			query.Set("sortOrder", *opts.SortOrder)
		}
		if opts.AcceleratorId != nil {
			query.Set("acceleratorId", *opts.AcceleratorId)
		}
		if opts.SubmittedBy != nil {
			query.Set("submittedBy", *opts.SubmittedBy)
		}
		if opts.Status != nil {
			query.Set("status", *opts.Status)
		}
	}
	var out *InfrastructureascodeJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostInfrastructureascodeJobs calls the POST /api/v2/infrastructureascode/jobs endpoint.
// Create a Job
//
// Create and submit a job for remote execution or see job planning results.
func PostInfrastructureascodeJobs(
	ctx context.Context,
	c *client.Client,
	body *AcceleratorInput,
) (*InfrastructureascodeJob, error) {
	path := "/api/v2/infrastructureascode/jobs"

	query := url.Values{}
	var out *InfrastructureascodeJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
