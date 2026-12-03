# genesys-cloud-go-sdk

GO native Genesys Cloud SDK build NO DEPENDENCIES.

This is NOT an official Genesys Cloud SDK, but a SDK built by myself to allow for a GO standard lib only version of the Genesys Cloud SDK. This also is broken up into multiple packages to allow for a more modular approach to using the SDK allowing for a smaller footprint in your code base.

This SDK supports all the endpoints of the Genesys Cloud API that are in the swagger file. 

Geneys Cloud Swagger file can be found: [swagger](https://api.mypurecloud.com/api/v2/docs/swagger)

## SDK Features:

The below features are baked into the SDK and you don't need to worry about implementing your own versions of these features.

- Rate Limit handling (429 retry after x)
- Automatic token refresh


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

To build this file you can run:

```
go run ./cmd/gen -spec swagger-v2.json
```

To test this SDK you can run (change the details to your own Genesys Cloud account):

```
GENESYS_CLIENT_ID="YOUR_ID" GENESYS_CLIENT_SECRET="YOUR_ID" GENESYS_REGION="mypurecloud.com.au" go test -v -tags=integration ./...
```

## NOTE:

While today this SDK test is based on an actual ORG if I get time I will add a mock server to allow for testing without needing to use an actual Genesys Cloud ORG as well as actual test files.
