package identityprovider

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteIdentityprovider: Delete Identity Provider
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

// DeleteIdentityprovidersAdfs: Delete ADFS Identity Provider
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

// DeleteIdentityprovidersCic: Delete Customer Interaction Center (CIC) Identity Provider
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

// DeleteIdentityprovidersGeneric: Delete Generic SAML Identity Provider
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

// DeleteIdentityprovidersGsuite: Delete G Suite Identity Provider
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

// DeleteIdentityprovidersIdentitynow: Delete IdentityNow Provider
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

// DeleteIdentityprovidersOkta: Delete Okta Identity Provider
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

// DeleteIdentityprovidersOnelogin: Delete OneLogin Identity Provider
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

// DeleteIdentityprovidersPing: Delete Ping Identity Provider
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

// DeleteIdentityprovidersPurecloud: Delete PureCloud Identity Provider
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

// DeleteIdentityprovidersPureengage: Delete PureEngage Identity Provider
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

// DeleteIdentityprovidersSalesforce: Delete Salesforce Identity Provider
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

// GetIdentityprovider: Get Identity Provider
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

// GetIdentityproviders: The list of identity providers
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

// GetIdentityprovidersAdfs: Get ADFS Identity Provider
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

// GetIdentityprovidersCic: Get Customer Interaction Center (CIC) Identity Provider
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

// GetIdentityprovidersGeneric: Get Generic SAML Identity Provider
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

// GetIdentityprovidersGsuite: Get G Suite Identity Provider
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

// GetIdentityprovidersIdentitynow: Get IdentityNow Provider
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

// GetIdentityprovidersOkta: Get Okta Identity Provider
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

// GetIdentityprovidersOnelogin: Get OneLogin Identity Provider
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

// GetIdentityprovidersPing: Get Ping Identity Provider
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

// GetIdentityprovidersPurecloud: Get PureCloud Identity Provider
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

// GetIdentityprovidersPureengage: Get PureEngage Identity Provider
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

// GetIdentityprovidersSalesforce: Get Salesforce Identity Provider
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

// PostIdentityproviders: Create Identity Provider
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

// PutIdentityprovider: Update Identity Provider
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

// PutIdentityprovidersAdfs: Update/Create ADFS Identity Provider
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

// PutIdentityprovidersCic: Update/Create Customer Interaction Center (CIC) Identity Provider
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

// PutIdentityprovidersGeneric: Update/Create Generic SAML Identity Provider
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

// PutIdentityprovidersGsuite: Update/Create G Suite Identity Provider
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

// PutIdentityprovidersIdentitynow: Update/Create IdentityNow Provider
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

// PutIdentityprovidersOkta: Update/Create Okta Identity Provider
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

// PutIdentityprovidersOnelogin: Update/Create OneLogin Identity Provider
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

// PutIdentityprovidersPing: Update/Create Ping Identity Provider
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

// PutIdentityprovidersPurecloud: Update/Create PureCloud Identity Provider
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

// PutIdentityprovidersPureengage: Update/Create PureEngage Identity Provider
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

// PutIdentityprovidersSalesforce: Update/Create Salesforce Identity Provider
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
