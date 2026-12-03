package dependencies

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// GetDependenciesTypeEntityTypeIdEntityIdConnectionsRequiredby: Get entities that require the given entity
func GetDependenciesTypeEntityTypeIdEntityIdConnectionsRequiredby(
	ctx context.Context,
	c *client.Client,
	entityType string,
	entityId string,
	pageSize string,
	beforeSourceType string,
	beforeSourceId string,
	afterSourceType string,
	afterSourceId string,
) (*DependencyEntityListing, error) {
	path := "/api/v2/dependencies/type/{entityType}/id/{entityId}/connections/requiredby"
	path = strings.ReplaceAll(path, "{"+"entityType"+"}", url.PathEscape(fmt.Sprint(entityType)))
	path = strings.ReplaceAll(path, "{"+"entityId"+"}", url.PathEscape(fmt.Sprint(entityId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("beforeSourceType", fmt.Sprint(beforeSourceType))
	query.Set("beforeSourceId", fmt.Sprint(beforeSourceId))
	query.Set("afterSourceType", fmt.Sprint(afterSourceType))
	query.Set("afterSourceId", fmt.Sprint(afterSourceId))
	var out *DependencyEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetDependenciesTypeEntityTypeIdEntityIdConnectionsRequiredbycounts: An estimated count of entities that depend on this entity, including indirect dependencies.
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

// GetDependenciesTypeEntityTypeIdEntityIdConnectionsRequires: Get entities that the given entity requires
func GetDependenciesTypeEntityTypeIdEntityIdConnectionsRequires(
	ctx context.Context,
	c *client.Client,
	entityType string,
	entityId string,
	pageSize string,
	beforeSourceType string,
	beforeSourceId string,
	afterSourceType string,
	afterSourceId string,
) (*DependencyEntityListing, error) {
	path := "/api/v2/dependencies/type/{entityType}/id/{entityId}/connections/requires"
	path = strings.ReplaceAll(path, "{"+"entityType"+"}", url.PathEscape(fmt.Sprint(entityType)))
	path = strings.ReplaceAll(path, "{"+"entityId"+"}", url.PathEscape(fmt.Sprint(entityId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("beforeSourceType", fmt.Sprint(beforeSourceType))
	query.Set("beforeSourceId", fmt.Sprint(beforeSourceId))
	query.Set("afterSourceType", fmt.Sprint(afterSourceType))
	query.Set("afterSourceId", fmt.Sprint(afterSourceId))
	var out *DependencyEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}
