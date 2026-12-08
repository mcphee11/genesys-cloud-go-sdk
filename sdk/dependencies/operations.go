package dependencies

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

type GetDependenciesTypeEntityTypeIdEntityIdConnectionsRequiredbyOptions struct {
	PageSize         *string
	BeforeSourceType *string
	BeforeSourceId   *string
	AfterSourceType  *string
	AfterSourceId    *string
}

// GetDependenciesTypeEntityTypeIdEntityIdConnectionsRequiredby calls the GET /api/v2/dependencies/type/{entityType}/id/{entityId}/connections/requiredby endpoint.
// Get entities that require the given entity
func GetDependenciesTypeEntityTypeIdEntityIdConnectionsRequiredby(
	ctx context.Context,
	c *client.Client,
	entityType string,
	entityId string,
	opts *GetDependenciesTypeEntityTypeIdEntityIdConnectionsRequiredbyOptions,
) (*DependencyEntityListing, error) {
	path := "/api/v2/dependencies/type/{entityType}/id/{entityId}/connections/requiredby"
	path = strings.ReplaceAll(path, "{"+"entityType"+"}", url.PathEscape(fmt.Sprint(entityType)))
	path = strings.ReplaceAll(path, "{"+"entityId"+"}", url.PathEscape(fmt.Sprint(entityId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		if opts.BeforeSourceType != nil {
			query.Set("beforeSourceType", *opts.BeforeSourceType)
		}
		if opts.BeforeSourceId != nil {
			query.Set("beforeSourceId", *opts.BeforeSourceId)
		}
		if opts.AfterSourceType != nil {
			query.Set("afterSourceType", *opts.AfterSourceType)
		}
		if opts.AfterSourceId != nil {
			query.Set("afterSourceId", *opts.AfterSourceId)
		}
	}
	var out *DependencyEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetDependenciesTypeEntityTypeIdEntityIdConnectionsRequiredbycounts calls the GET /api/v2/dependencies/type/{entityType}/id/{entityId}/connections/requiredbycounts endpoint.
// An estimated count of entities that depend on this entity, including indirect dependencies.
func GetDependenciesTypeEntityTypeIdEntityIdConnectionsRequiredbycounts(
	ctx context.Context,
	c *client.Client,
	entityType string,
	entityId string,
) (*DependencyCount, error) {
	path := "/api/v2/dependencies/type/{entityType}/id/{entityId}/connections/requiredbycounts"
	path = strings.ReplaceAll(path, "{"+"entityType"+"}", url.PathEscape(fmt.Sprint(entityType)))
	path = strings.ReplaceAll(path, "{"+"entityId"+"}", url.PathEscape(fmt.Sprint(entityId)))

	query := url.Values{}
	var out *DependencyCount
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetDependenciesTypeEntityTypeIdEntityIdConnectionsRequiresOptions struct {
	PageSize         *string
	BeforeSourceType *string
	BeforeSourceId   *string
	AfterSourceType  *string
	AfterSourceId    *string
}

// GetDependenciesTypeEntityTypeIdEntityIdConnectionsRequires calls the GET /api/v2/dependencies/type/{entityType}/id/{entityId}/connections/requires endpoint.
// Get entities that the given entity requires
func GetDependenciesTypeEntityTypeIdEntityIdConnectionsRequires(
	ctx context.Context,
	c *client.Client,
	entityType string,
	entityId string,
	opts *GetDependenciesTypeEntityTypeIdEntityIdConnectionsRequiresOptions,
) (*DependencyEntityListing, error) {
	path := "/api/v2/dependencies/type/{entityType}/id/{entityId}/connections/requires"
	path = strings.ReplaceAll(path, "{"+"entityType"+"}", url.PathEscape(fmt.Sprint(entityType)))
	path = strings.ReplaceAll(path, "{"+"entityId"+"}", url.PathEscape(fmt.Sprint(entityId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		if opts.BeforeSourceType != nil {
			query.Set("beforeSourceType", *opts.BeforeSourceType)
		}
		if opts.BeforeSourceId != nil {
			query.Set("beforeSourceId", *opts.BeforeSourceId)
		}
		if opts.AfterSourceType != nil {
			query.Set("afterSourceType", *opts.AfterSourceType)
		}
		if opts.AfterSourceId != nil {
			query.Set("afterSourceId", *opts.AfterSourceId)
		}
	}
	var out *DependencyEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}
