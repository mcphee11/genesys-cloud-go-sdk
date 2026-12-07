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

// GetInfrastructureascodeAccelerator: Get information about an accelerator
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

// GetInfrastructureascodeAccelerators: Get a list of available accelerators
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

type GetInfrastructureascodeJobOptions struct {
	Details *bool
}

// GetInfrastructureascodeJob: Get job status and results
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

// GetInfrastructureascodeJobs: Get job history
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

// PostInfrastructureascodeJobs: Create a Job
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
