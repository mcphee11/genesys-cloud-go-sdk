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
	query.Set("preferredLanguage", fmt.Sprint(preferredLanguage))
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
	query.Set("sortBy", fmt.Sprint(sortBy))
	query.Set("sortOrder", fmt.Sprint(sortOrder))
	query.Set("name", fmt.Sprint(name))
	query.Set("description", fmt.Sprint(description))
	query.Set("origin", fmt.Sprint(origin))
	query.Set("type", fmt.Sprint(pType))
	query.Set("classification", fmt.Sprint(classification))
	query.Set("tags", fmt.Sprint(tags))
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
	query.Set("sortBy", fmt.Sprint(sortBy))
	query.Set("sortOrder", fmt.Sprint(sortOrder))
	query.Set("acceleratorId", fmt.Sprint(acceleratorId))
	query.Set("submittedBy", fmt.Sprint(submittedBy))
	query.Set("status", fmt.Sprint(status))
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
