# genesys-cloud-go-sdk

GO native Genesys Cloud SDK build NO DEPENDENCIES.

This is NOT an official Genesys Cloud SDK, but a SDK built by myself to allow for a GO standard lib only version of the Genesys Cloud SDK. This also is broken up into multiple packages to allow for a more modular approach to using the SDK allowing for a smaller footprint in your code base.

This SDK supports all the endpoints of the Genesys Cloud API that are in the swagger file. 

Genesys Cloud Swagger file can be found: [swagger](https://api.mypurecloud.com/api/v2/docs/swagger)

## Latest Build:
[![Genesys Cloud Go SDK Build](https://github.com/mcphee11/genesys-cloud-go-sdk/actions/workflows/genesys-cloud-go-sdk-ci.yml/badge.svg)](https://github.com/mcphee11/genesys-cloud-go-sdk/actions/workflows/genesys-cloud-go-sdk-ci.yml)
[![Latest Release](https://img.shields.io/github/v/release/mcphee11/genesys-cloud-go-sdk)](https://github.com/mcphee11/genesys-cloud-go-sdk/releases)

## SDK Features:

The below features are baked into the SDK and you don't need to worry about implementing your own versions of these features.

- Rate Limit handling (429 retry after x)
- Automatic token refresh
- Automatic MaxRetries (default 4)
- Additional `AllPages` Function to allow the SDK to do paging and return a concat response entity

One of my core reasons for building this is making a feature rich SDK that's light weight and removes supply chain attack with removing ALL dependencies...

In my testing the below results are from my linux machine from the GO '~/go/pkg/mod/github.com' directory based on the specific individual folder for that version of the SDK as below:

Genesys Cloud Official Platform SDK:
`v203 - Size: 103M - 6913 files - Basic Example built 12M - 16 indirect dependencies`

My Genesys Cloud SDK:
`v0.1.0 - Size: 8.3M - 261 files - Basic Example built 9.3M - 0 dependencies`

One of the main reasons I built this SDK is because of 'build' time... in the later versions of the official SDK I'm unable to use it in a Google Cloud function as a default image size runs out of CPU & RAM when just trying to build the cloud function...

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

	ctx := context.Background()
	fmt.Println("SDK imported and initialized cleanly")

	resp, err := users.GetUsers(ctx, c, &users.GetUsersOptions{})
	if err != nil {
		fmt.Println("Error fetching users:", err)
		return
	}

	fmt.Printf("Total users: %d (Page %d of %d)\n", *resp.Total, *resp.PageNumber, *resp.PageCount)
	for _, u := range resp.Entities {
		if u == nil {
			continue
		}
		fmt.Printf("- ID: %s | Name: %s | Email: %s | State: %s\n", *u.Id, *u.Name, *u.Email, *u.State)
	}
}

```
### Paging:

If like me you deal with endpoints where you have to handle a LOT of paging yourself and concat responses. I have made this easier with additional `AllPages` functions on endpoints that have paging, this returns all the page results into the one response object.

For example with the above if there were multiple pages of users you would need to call each page. Instead all you need to do is update the `GetUsers` function to the below:

```
resp, err := users.GetUsersAllPages(ctx, c, &users.GetUsersOptions{})
```

This will then have ALL users in `resp` based on the default `State` etc of the endpoint your calling. This simple changes then handles all the paging requirements in the background.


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
