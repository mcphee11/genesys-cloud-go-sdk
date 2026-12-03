package infrastructureascode

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// GetInfrastructureascodeAccelerator: Get information about an accelerator
func GetInfrastructureascodeAccelerator(
	ctx context.Context,
	c *client.Client,
	acceleratorId string,
	preferredLanguage string,
) (*AcceleratorSpecification, error) {
	path := "/api/v2/infrastructureascode/accelerators/{acceleratorId}"
	path = strings.ReplaceAll(path, "{"+"acceleratorId"+"}", url.PathEscape(fmt.Sprint(acceleratorId)))

	query := url.Values{}
	if preferredLanguage != "" {
		query.Set("preferredLanguage", preferredLanguage)
	}
	var out *AcceleratorSpecification
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetInfrastructureascodeAccelerators: Get a list of available accelerators
func GetInfrastructureascodeAccelerators(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	sortOrder string,
	name string,
	description string,
	origin string,
	pType string,
	classification string,
	tags string,
) (*AcceleratorList, error) {
	path := "/api/v2/infrastructureascode/accelerators"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if name != "" {
		query.Set("name", name)
	}
	if description != "" {
		query.Set("description", description)
	}
	if origin != "" {
		query.Set("origin", origin)
	}
	if pType != "" {
		query.Set("type", pType)
	}
	if classification != "" {
		query.Set("classification", classification)
	}
	if tags != "" {
		query.Set("tags", tags)
	}
	var out *AcceleratorList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetInfrastructureascodeJob: Get job status and results
func GetInfrastructureascodeJob(
	ctx context.Context,
	c *client.Client,
	jobId string,
	details bool,
) (*InfrastructureascodeJob, error) {
	path := "/api/v2/infrastructureascode/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	query.Set("details", fmt.Sprint(details))
	var out *InfrastructureascodeJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetInfrastructureascodeJobs: Get job history
func GetInfrastructureascodeJobs(
	ctx context.Context,
	c *client.Client,
	maxResults int,
	includeErrors bool,
	sortBy string,
	sortOrder string,
	acceleratorId string,
	submittedBy string,
	status string,
) (*InfrastructureascodeJob, error) {
	path := "/api/v2/infrastructureascode/jobs"

	query := url.Values{}
	query.Set("maxResults", fmt.Sprint(maxResults))
	query.Set("includeErrors", fmt.Sprint(includeErrors))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if acceleratorId != "" {
		query.Set("acceleratorId", acceleratorId)
	}
	if submittedBy != "" {
		query.Set("submittedBy", submittedBy)
	}
	if status != "" {
		query.Set("status", status)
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
