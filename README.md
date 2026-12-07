# genesys-cloud-go-sdk

GO native Genesys Cloud SDK build NO DEPENDENCIES.

This is NOT an official Genesys Cloud SDK, but a SDK built by myself to allow for a GO standard lib only version of the Genesys Cloud SDK. This also is broken up into multiple packages to allow for a more modular approach to using the SDK allowing for a smaller footprint in your code base.

This SDK supports all the endpoints of the Genesys Cloud API that are in the swagger file. 

Geneys Cloud Swagger file can be found: [swagger](https://api.mypurecloud.com/api/v2/docs/swagger)

## Latest Build:
[![Genesys Cloud Go SDK Build](https://github.com/mcphee11/genesys-cloud-go-sdk/actions/workflows/genesys-cloud-go-sdk-ci.yml/badge.svg)](https://github.com/mcphee11/genesys-cloud-go-sdk/actions/workflows/genesys-cloud-go-sdk-ci.yml)
[![Latest Release](https://img.shields.io/github/v/release/mcphee11/genesys-cloud-go-sdk)](https://github.com/mcphee11/genesys-cloud-go-sdk/releases)

## SDK Features:

The below features are baked into the SDK and you don't need to worry about implementing your own versions of these features.

- Rate Limit handling (429 retry after x)
- Automatic token refresh
- Automatic MaxRetries (default 4)

## Installing:

To use and install this SDK you can run:

```
go get github.com/mcphee11/genesys-cloud-go-sdk@latest
```

To get a specific version rather then having `latest` at the end you can specify the version eg: `v0.0.2`

## Usage:

Here is a basic example of how to use this SDK:

```
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/users"
)

func main() {
	c := client.New(client.Config{
		Region:       os.Getenv("GENESYS_REGION"), // eg: mypurecloud.com.au
		ClientID:     os.Getenv("GENESYS_CLIENT_ID"),
		ClientSecret: os.Getenv("GENESYS_CLIENT_SECRET"),
	})

	// Replace GetUsers with the exact function name/args from sdk/users/operations.go
	ctx := context.Background()
	fmt.Println("SDK imported and initialized cleanly")
	var pageSize int = 25
	var pageNumber int = 1

	resp, err := users.GetUsers(ctx, c, pageSize, pageNumber, nil, nil, "", nil, "", nil, "")
	if err != nil {
		fmt.Println("Error fetching users:", err)
		return
	}

	fmt.Printf("Total users: %d (Page %d of %d)\n", resp.Total, resp.PageNumber, resp.PageCount)
	for _, u := range resp.Entities {
		if u == nil {
			continue
		}
		fmt.Printf("- ID: %s | Name: %s | Email: %s | State: %s\n", u.Id, u.Name, u.Email, u.State)
	}
}

```

## Building it yourself locally:

To build this file you can run (note: you will need to download the swagger file yourself and put it in the root dir with the below name):

```
set -euo pipefail

go run ./cmd/gen -spec swagger.json
gofmt -w ./sdk
go build ./...
go vet ./...
go test ./...
```

To test this SDK I have created a `mockserver.go` test utility as well as test files for each endpoint to run all tests you can run:

```
go test ./...
```
