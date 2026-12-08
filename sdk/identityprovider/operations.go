package identityprovider

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteIdentityprovider calls the DELETE /api/v2/identityproviders/{providerId} endpoint.
// Delete Identity Provider
func DeleteIdentityprovider(
	ctx context.Context,
	c *client.Client,
	providerId string,
) error {
	path := "/api/v2/identityproviders/{providerId}"
	path = strings.ReplaceAll(path, "{"+"providerId"+"}", url.PathEscape(fmt.Sprint(providerId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteIdentityprovidersAdfs calls the DELETE /api/v2/identityproviders/adfs endpoint.
// Delete ADFS Identity Provider
func DeleteIdentityprovidersAdfs(
	ctx context.Context,
	c *client.Client,
) (*Empty, error) {
	path := "/api/v2/identityproviders/adfs"

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteIdentityprovidersCic calls the DELETE /api/v2/identityproviders/cic endpoint.
// Delete Customer Interaction Center (CIC) Identity Provider
func DeleteIdentityprovidersCic(
	ctx context.Context,
	c *client.Client,
) (*Empty, error) {
	path := "/api/v2/identityproviders/cic"

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteIdentityprovidersGeneric calls the DELETE /api/v2/identityproviders/generic endpoint.
// Delete Generic SAML Identity Provider
func DeleteIdentityprovidersGeneric(
	ctx context.Context,
	c *client.Client,
) (*Empty, error) {
	path := "/api/v2/identityproviders/generic"

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteIdentityprovidersGsuite calls the DELETE /api/v2/identityproviders/gsuite endpoint.
// Delete G Suite Identity Provider
func DeleteIdentityprovidersGsuite(
	ctx context.Context,
	c *client.Client,
) (*Empty, error) {
	path := "/api/v2/identityproviders/gsuite"

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteIdentityprovidersIdentitynow calls the DELETE /api/v2/identityproviders/identitynow endpoint.
// Delete IdentityNow Provider
func DeleteIdentityprovidersIdentitynow(
	ctx context.Context,
	c *client.Client,
) (*Empty, error) {
	path := "/api/v2/identityproviders/identitynow"

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteIdentityprovidersOkta calls the DELETE /api/v2/identityproviders/okta endpoint.
// Delete Okta Identity Provider
func DeleteIdentityprovidersOkta(
	ctx context.Context,
	c *client.Client,
) (*Empty, error) {
	path := "/api/v2/identityproviders/okta"

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteIdentityprovidersOnelogin calls the DELETE /api/v2/identityproviders/onelogin endpoint.
// Delete OneLogin Identity Provider
func DeleteIdentityprovidersOnelogin(
	ctx context.Context,
	c *client.Client,
) (*Empty, error) {
	path := "/api/v2/identityproviders/onelogin"

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteIdentityprovidersPing calls the DELETE /api/v2/identityproviders/ping endpoint.
// Delete Ping Identity Provider
func DeleteIdentityprovidersPing(
	ctx context.Context,
	c *client.Client,
) (*Empty, error) {
	path := "/api/v2/identityproviders/ping"

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteIdentityprovidersPurecloud calls the DELETE /api/v2/identityproviders/purecloud endpoint.
// Delete PureCloud Identity Provider
func DeleteIdentityprovidersPurecloud(
	ctx context.Context,
	c *client.Client,
) (*Empty, error) {
	path := "/api/v2/identityproviders/purecloud"

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteIdentityprovidersPureengage calls the DELETE /api/v2/identityproviders/pureengage endpoint.
// Delete PureEngage Identity Provider
func DeleteIdentityprovidersPureengage(
	ctx context.Context,
	c *client.Client,
) (*Empty, error) {
	path := "/api/v2/identityproviders/pureengage"

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteIdentityprovidersSalesforce calls the DELETE /api/v2/identityproviders/salesforce endpoint.
// Delete Salesforce Identity Provider
func DeleteIdentityprovidersSalesforce(
	ctx context.Context,
	c *client.Client,
) (*Empty, error) {
	path := "/api/v2/identityproviders/salesforce"

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIdentityprovider calls the GET /api/v2/identityproviders/{providerId} endpoint.
// Get Identity Provider
func GetIdentityprovider(
	ctx context.Context,
	c *client.Client,
	providerId string,
) (*CustomProvider, error) {
	path := "/api/v2/identityproviders/{providerId}"
	path = strings.ReplaceAll(path, "{"+"providerId"+"}", url.PathEscape(fmt.Sprint(providerId)))

	query := url.Values{}
	var out *CustomProvider
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIdentityproviders calls the GET /api/v2/identityproviders endpoint.
// The list of identity providers
func GetIdentityproviders(
	ctx context.Context,
	c *client.Client,
) (*IdentityProviderEntityListing, error) {
	path := "/api/v2/identityproviders"

	query := url.Values{}
	var out *IdentityProviderEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIdentityprovidersAdfs calls the GET /api/v2/identityproviders/adfs endpoint.
// Get ADFS Identity Provider
func GetIdentityprovidersAdfs(
	ctx context.Context,
	c *client.Client,
) (*ADFS, error) {
	path := "/api/v2/identityproviders/adfs"

	query := url.Values{}
	var out *ADFS
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIdentityprovidersCic calls the GET /api/v2/identityproviders/cic endpoint.
// Get Customer Interaction Center (CIC) Identity Provider
func GetIdentityprovidersCic(
	ctx context.Context,
	c *client.Client,
) (*CustomerInteractionCenter, error) {
	path := "/api/v2/identityproviders/cic"

	query := url.Values{}
	var out *CustomerInteractionCenter
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIdentityprovidersGeneric calls the GET /api/v2/identityproviders/generic endpoint.
// Get Generic SAML Identity Provider
func GetIdentityprovidersGeneric(
	ctx context.Context,
	c *client.Client,
) (*GenericSAML, error) {
	path := "/api/v2/identityproviders/generic"

	query := url.Values{}
	var out *GenericSAML
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIdentityprovidersGsuite calls the GET /api/v2/identityproviders/gsuite endpoint.
// Get G Suite Identity Provider
func GetIdentityprovidersGsuite(
	ctx context.Context,
	c *client.Client,
) (*GSuite, error) {
	path := "/api/v2/identityproviders/gsuite"

	query := url.Values{}
	var out *GSuite
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIdentityprovidersIdentitynow calls the GET /api/v2/identityproviders/identitynow endpoint.
// Get IdentityNow Provider
func GetIdentityprovidersIdentitynow(
	ctx context.Context,
	c *client.Client,
) (*IdentityNow, error) {
	path := "/api/v2/identityproviders/identitynow"

	query := url.Values{}
	var out *IdentityNow
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIdentityprovidersOkta calls the GET /api/v2/identityproviders/okta endpoint.
// Get Okta Identity Provider
func GetIdentityprovidersOkta(
	ctx context.Context,
	c *client.Client,
) (*Okta, error) {
	path := "/api/v2/identityproviders/okta"

	query := url.Values{}
	var out *Okta
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIdentityprovidersOnelogin calls the GET /api/v2/identityproviders/onelogin endpoint.
// Get OneLogin Identity Provider
func GetIdentityprovidersOnelogin(
	ctx context.Context,
	c *client.Client,
) (*OneLogin, error) {
	path := "/api/v2/identityproviders/onelogin"

	query := url.Values{}
	var out *OneLogin
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIdentityprovidersPing calls the GET /api/v2/identityproviders/ping endpoint.
// Get Ping Identity Provider
func GetIdentityprovidersPing(
	ctx context.Context,
	c *client.Client,
) (*PingIdentity, error) {
	path := "/api/v2/identityproviders/ping"

	query := url.Values{}
	var out *PingIdentity
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIdentityprovidersPurecloud calls the GET /api/v2/identityproviders/purecloud endpoint.
// Get PureCloud Identity Provider
func GetIdentityprovidersPurecloud(
	ctx context.Context,
	c *client.Client,
) (*PureCloud, error) {
	path := "/api/v2/identityproviders/purecloud"

	query := url.Values{}
	var out *PureCloud
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIdentityprovidersPureengage calls the GET /api/v2/identityproviders/pureengage endpoint.
// Get PureEngage Identity Provider
func GetIdentityprovidersPureengage(
	ctx context.Context,
	c *client.Client,
) (*PureEngage, error) {
	path := "/api/v2/identityproviders/pureengage"

	query := url.Values{}
	var out *PureEngage
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIdentityprovidersSalesforce calls the GET /api/v2/identityproviders/salesforce endpoint.
// Get Salesforce Identity Provider
func GetIdentityprovidersSalesforce(
	ctx context.Context,
	c *client.Client,
) (*Salesforce, error) {
	path := "/api/v2/identityproviders/salesforce"

	query := url.Values{}
	var out *Salesforce
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIdentityproviders calls the POST /api/v2/identityproviders endpoint.
// Create Identity Provider
func PostIdentityproviders(
	ctx context.Context,
	c *client.Client,
	body *CustomProvider,
) (*CustomProvider, error) {
	path := "/api/v2/identityproviders"

	query := url.Values{}
	var out *CustomProvider
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIdentityprovider calls the PUT /api/v2/identityproviders/{providerId} endpoint.
// Update Identity Provider
func PutIdentityprovider(
	ctx context.Context,
	c *client.Client,
	providerId string,
	body *CustomProvider,
) (*CustomProvider, error) {
	path := "/api/v2/identityproviders/{providerId}"
	path = strings.ReplaceAll(path, "{"+"providerId"+"}", url.PathEscape(fmt.Sprint(providerId)))

	query := url.Values{}
	var out *CustomProvider
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIdentityprovidersAdfs calls the PUT /api/v2/identityproviders/adfs endpoint.
// Update/Create ADFS Identity Provider
func PutIdentityprovidersAdfs(
	ctx context.Context,
	c *client.Client,
	body *ADFS,
) (*IdentityProvider, error) {
	path := "/api/v2/identityproviders/adfs"

	query := url.Values{}
	var out *IdentityProvider
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIdentityprovidersCic calls the PUT /api/v2/identityproviders/cic endpoint.
// Update/Create Customer Interaction Center (CIC) Identity Provider
func PutIdentityprovidersCic(
	ctx context.Context,
	c *client.Client,
	body *CustomerInteractionCenter,
) (*IdentityProvider, error) {
	path := "/api/v2/identityproviders/cic"

	query := url.Values{}
	var out *IdentityProvider
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIdentityprovidersGeneric calls the PUT /api/v2/identityproviders/generic endpoint.
// Update/Create Generic SAML Identity Provider
func PutIdentityprovidersGeneric(
	ctx context.Context,
	c *client.Client,
	body *GenericSAML,
) (*IdentityProvider, error) {
	path := "/api/v2/identityproviders/generic"

	query := url.Values{}
	var out *IdentityProvider
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIdentityprovidersGsuite calls the PUT /api/v2/identityproviders/gsuite endpoint.
// Update/Create G Suite Identity Provider
func PutIdentityprovidersGsuite(
	ctx context.Context,
	c *client.Client,
	body *GSuite,
) (*IdentityProvider, error) {
	path := "/api/v2/identityproviders/gsuite"

	query := url.Values{}
	var out *IdentityProvider
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIdentityprovidersIdentitynow calls the PUT /api/v2/identityproviders/identitynow endpoint.
// Update/Create IdentityNow Provider
func PutIdentityprovidersIdentitynow(
	ctx context.Context,
	c *client.Client,
	body *IdentityNow,
) (*IdentityNow, error) {
	path := "/api/v2/identityproviders/identitynow"

	query := url.Values{}
	var out *IdentityNow
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIdentityprovidersOkta calls the PUT /api/v2/identityproviders/okta endpoint.
// Update/Create Okta Identity Provider
func PutIdentityprovidersOkta(
	ctx context.Context,
	c *client.Client,
	body *Okta,
) (*IdentityProvider, error) {
	path := "/api/v2/identityproviders/okta"

	query := url.Values{}
	var out *IdentityProvider
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIdentityprovidersOnelogin calls the PUT /api/v2/identityproviders/onelogin endpoint.
// Update/Create OneLogin Identity Provider
func PutIdentityprovidersOnelogin(
	ctx context.Context,
	c *client.Client,
	body *OneLogin,
) (*IdentityProvider, error) {
	path := "/api/v2/identityproviders/onelogin"

	query := url.Values{}
	var out *IdentityProvider
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIdentityprovidersPing calls the PUT /api/v2/identityproviders/ping endpoint.
// Update/Create Ping Identity Provider
func PutIdentityprovidersPing(
	ctx context.Context,
	c *client.Client,
	body *PingIdentity,
) (*IdentityProvider, error) {
	path := "/api/v2/identityproviders/ping"

	query := url.Values{}
	var out *IdentityProvider
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIdentityprovidersPurecloud calls the PUT /api/v2/identityproviders/purecloud endpoint.
// Update/Create PureCloud Identity Provider
func PutIdentityprovidersPurecloud(
	ctx context.Context,
	c *client.Client,
	body *PureCloud,
) (*IdentityProvider, error) {
	path := "/api/v2/identityproviders/purecloud"

	query := url.Values{}
	var out *IdentityProvider
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIdentityprovidersPureengage calls the PUT /api/v2/identityproviders/pureengage endpoint.
// Update/Create PureEngage Identity Provider
func PutIdentityprovidersPureengage(
	ctx context.Context,
	c *client.Client,
	body *PureEngage,
) (*IdentityProvider, error) {
	path := "/api/v2/identityproviders/pureengage"

	query := url.Values{}
	var out *IdentityProvider
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIdentityprovidersSalesforce calls the PUT /api/v2/identityproviders/salesforce endpoint.
// Update/Create Salesforce Identity Provider
func PutIdentityprovidersSalesforce(
	ctx context.Context,
	c *client.Client,
	body *Salesforce,
) (*IdentityProvider, error) {
	path := "/api/v2/identityproviders/salesforce"

	query := url.Values{}
	var out *IdentityProvider
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
