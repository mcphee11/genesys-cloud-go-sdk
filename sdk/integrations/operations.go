package integrations

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteIntegration: Delete integration.
func DeleteIntegration(
	ctx context.Context,
	c *client.Client,
	integrationId string,
) (*Integration, error) {
	path := "/api/v2/integrations/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *Integration
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteIntegrationsAction: Delete an Action
func DeleteIntegrationsAction(
	ctx context.Context,
	c *client.Client,
	actionId string,
) error {
	path := "/api/v2/integrations/actions/{actionId}"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteIntegrationsActionDraft: Delete a Draft
func DeleteIntegrationsActionDraft(
	ctx context.Context,
	c *client.Client,
	actionId string,
) error {
	path := "/api/v2/integrations/actions/{actionId}/draft"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteIntegrationsCredential: Delete a set of credentials
func DeleteIntegrationsCredential(
	ctx context.Context,
	c *client.Client,
	credentialId string,
) error {
	path := "/api/v2/integrations/credentials/{credentialId}"
	path = strings.ReplaceAll(path, "{"+"credentialId"+"}", url.PathEscape(fmt.Sprint(credentialId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetIntegration: Get integration.
func GetIntegration(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	pageSize int,
	pageNumber int,
	sortBy string,
	expand []string,
	nextPage string,
	previousPage string,
) (*Integration, error) {
	path := "/api/v2/integrations/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	var out *Integration
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationConfigCurrent: Get integration configuration.
func GetIntegrationConfigCurrent(
	ctx context.Context,
	c *client.Client,
	integrationId string,
) (*IntegrationConfiguration, error) {
	path := "/api/v2/integrations/{integrationId}/config/current"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *IntegrationConfiguration
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrations: List integrations
func GetIntegrations(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	expand []string,
	nextPage string,
	previousPage string,
	ids []string,
	integrationType string,
	reportedState string,
	credentialId string,
) (*IntegrationEntityListing, error) {
	path := "/api/v2/integrations"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	for _, v := range ids {
		if v != "" {
			query.Add("ids", v)
		}
	}
	if integrationType != "" {
		query.Set("integrationType", integrationType)
	}
	if reportedState != "" {
		query.Set("reportedState", reportedState)
	}
	if credentialId != "" {
		query.Set("credentialId", credentialId)
	}
	var out *IntegrationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsAction: Retrieves a single Action matching id.
func GetIntegrationsAction(
	ctx context.Context,
	c *client.Client,
	actionId string,
	expand string,
	flatten bool,
	includeConfig bool,
) (*Action, error) {
	path := "/api/v2/integrations/actions/{actionId}"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	query.Set("flatten", fmt.Sprint(flatten))
	query.Set("includeConfig", fmt.Sprint(includeConfig))
	var out *Action
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionDraft: Retrieve a Draft
func GetIntegrationsActionDraft(
	ctx context.Context,
	c *client.Client,
	actionId string,
	expand string,
	flatten bool,
	includeConfig bool,
) (*Action, error) {
	path := "/api/v2/integrations/actions/{actionId}/draft"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	if expand != "" {
		query.Set("expand", expand)
	}
	query.Set("flatten", fmt.Sprint(flatten))
	query.Set("includeConfig", fmt.Sprint(includeConfig))
	var out *Action
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionDraftFunction: Get draft function settings for Action
func GetIntegrationsActionDraftFunction(
	ctx context.Context,
	c *client.Client,
	actionId string,
) (*FunctionConfig, error) {
	path := "/api/v2/integrations/actions/{actionId}/draft/function"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	var out *FunctionConfig
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionDraftSchema: Retrieve schema for a Draft based on filename.
func GetIntegrationsActionDraftSchema(
	ctx context.Context,
	c *client.Client,
	actionId string,
	fileName string,
	flatten bool,
) (*JsonSchemaDocument, error) {
	path := "/api/v2/integrations/actions/{actionId}/draft/schemas/{fileName}"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))
	path = strings.ReplaceAll(path, "{"+"fileName"+"}", url.PathEscape(fmt.Sprint(fileName)))

	query := url.Values{}
	query.Set("flatten", fmt.Sprint(flatten))
	var out *JsonSchemaDocument
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionDraftTemplate: Retrieve templates for a Draft based on filename.
func GetIntegrationsActionDraftTemplate(
	ctx context.Context,
	c *client.Client,
	actionId string,
	fileName string,
) (string, error) {
	path := "/api/v2/integrations/actions/{actionId}/draft/templates/{fileName}"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))
	path = strings.ReplaceAll(path, "{"+"fileName"+"}", url.PathEscape(fmt.Sprint(fileName)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionDraftValidation: Validate current Draft configuration.
func GetIntegrationsActionDraftValidation(
	ctx context.Context,
	c *client.Client,
	actionId string,
) (*DraftValidationResult, error) {
	path := "/api/v2/integrations/actions/{actionId}/draft/validation"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	var out *DraftValidationResult
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionFunction: Get published function settings for Action
func GetIntegrationsActionFunction(
	ctx context.Context,
	c *client.Client,
	actionId string,
) (*FunctionConfig, error) {
	path := "/api/v2/integrations/actions/{actionId}/function"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	var out *FunctionConfig
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionSchema: Retrieve schema for an action based on filename.
func GetIntegrationsActionSchema(
	ctx context.Context,
	c *client.Client,
	actionId string,
	fileName string,
	flatten bool,
) (*JsonSchemaDocument, error) {
	path := "/api/v2/integrations/actions/{actionId}/schemas/{fileName}"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))
	path = strings.ReplaceAll(path, "{"+"fileName"+"}", url.PathEscape(fmt.Sprint(fileName)))

	query := url.Values{}
	query.Set("flatten", fmt.Sprint(flatten))
	var out *JsonSchemaDocument
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionTemplate: Retrieve text of templates for an action based on filename.
func GetIntegrationsActionTemplate(
	ctx context.Context,
	c *client.Client,
	actionId string,
	fileName string,
) (string, error) {
	path := "/api/v2/integrations/actions/{actionId}/templates/{fileName}"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))
	path = strings.ReplaceAll(path, "{"+"fileName"+"}", url.PathEscape(fmt.Sprint(fileName)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActions: Retrieves all actions associated with filters passed in via query param.
func GetIntegrationsActions(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	nextPage string,
	previousPage string,
	sortBy string,
	sortOrder string,
	category string,
	name string,
	ids string,
	secure string,
	includeAuthActions string,
	includeConfig bool,
) (*ActionEntityListing, error) {
	path := "/api/v2/integrations/actions"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if category != "" {
		query.Set("category", category)
	}
	if name != "" {
		query.Set("name", name)
	}
	if ids != "" {
		query.Set("ids", ids)
	}
	if secure != "" {
		query.Set("secure", secure)
	}
	if includeAuthActions != "" {
		query.Set("includeAuthActions", includeAuthActions)
	}
	query.Set("includeConfig", fmt.Sprint(includeConfig))
	var out *ActionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionsCategories: Retrieves all categories of available Actions
func GetIntegrationsActionsCategories(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	nextPage string,
	previousPage string,
	sortBy string,
	sortOrder string,
	secure string,
) (*CategoryEntityListing, error) {
	path := "/api/v2/integrations/actions/categories"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if secure != "" {
		query.Set("secure", secure)
	}
	var out *CategoryEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionsCertificates: Retrieves the available mTLS client certificates in use. This endpoint will return inconsistent results while a certificate rotation is in progress.
func GetIntegrationsActionsCertificates(
	ctx context.Context,
	c *client.Client,
	status string,
	pType string,
) (*ActionCertificateListing, error) {
	path := "/api/v2/integrations/actions/certificates"

	query := url.Values{}
	if status != "" {
		query.Set("status", status)
	}
	if pType != "" {
		query.Set("type", pType)
	}
	var out *ActionCertificateListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionsCertificatesTruststore: Retrieves basic info about trusted root CA certificates
func GetIntegrationsActionsCertificatesTruststore(
	ctx context.Context,
	c *client.Client,
) (*TrustedCertificates, error) {
	path := "/api/v2/integrations/actions/certificates/truststore"

	query := url.Values{}
	var out *TrustedCertificates
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionsDrafts: Retrieves all action drafts associated with the filters passed in via query param.
func GetIntegrationsActionsDrafts(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	nextPage string,
	previousPage string,
	sortBy string,
	sortOrder string,
	category string,
	name string,
	ids string,
	secure string,
	includeAuthActions string,
	includeConfig bool,
) (*ActionEntityListing, error) {
	path := "/api/v2/integrations/actions/drafts"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	if sortOrder != "" {
		query.Set("sortOrder", sortOrder)
	}
	if category != "" {
		query.Set("category", category)
	}
	if name != "" {
		query.Set("name", name)
	}
	if ids != "" {
		query.Set("ids", ids)
	}
	if secure != "" {
		query.Set("secure", secure)
	}
	if includeAuthActions != "" {
		query.Set("includeAuthActions", includeAuthActions)
	}
	query.Set("includeConfig", fmt.Sprint(includeConfig))
	var out *ActionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsActionsFunctionsRuntimes: Get action function settings for Action
func GetIntegrationsActionsFunctionsRuntimes(
	ctx context.Context,
	c *client.Client,
) ([]*FunctionRuntime, error) {
	path := "/api/v2/integrations/actions/functions/runtimes"

	query := url.Values{}
	var out []*FunctionRuntime
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsBotconnectorIntegrationIdBot: Get a specific botConnector bot, plus versions, for this integration
func GetIntegrationsBotconnectorIntegrationIdBot(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	botId string,
	version string,
) (*BotConnectorBot, error) {
	path := "/api/v2/integrations/botconnector/{integrationId}/bots/{botId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))
	path = strings.ReplaceAll(path, "{"+"botId"+"}", url.PathEscape(fmt.Sprint(botId)))

	query := url.Values{}
	if version != "" {
		query.Set("version", version)
	}
	var out *BotConnectorBot
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsBotconnectorIntegrationIdBotVersions: Get a list of bot versions for a bot
func GetIntegrationsBotconnectorIntegrationIdBotVersions(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	botId string,
	pageNumber int,
	pageSize int,
) (*BotConnectorBotVersionSummaryEntityListing, error) {
	path := "/api/v2/integrations/botconnector/{integrationId}/bots/{botId}/versions"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))
	path = strings.ReplaceAll(path, "{"+"botId"+"}", url.PathEscape(fmt.Sprint(botId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *BotConnectorBotVersionSummaryEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsBotconnectorIntegrationIdBots: Get a list of botConnector bots for this integration
func GetIntegrationsBotconnectorIntegrationIdBots(
	ctx context.Context,
	c *client.Client,
	integrationId string,
) (*BotList, error) {
	path := "/api/v2/integrations/botconnector/{integrationId}/bots"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *BotList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsBotconnectorIntegrationIdBotsSummaries: Get a summary list of botConnector bots for this integration
func GetIntegrationsBotconnectorIntegrationIdBotsSummaries(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	pageNumber int,
	pageSize int,
) (*BotConnectorBotSummaryEntityListing, error) {
	path := "/api/v2/integrations/botconnector/{integrationId}/bots/summaries"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *BotConnectorBotSummaryEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsClientapps: List permitted client app integrations for the logged in user
func GetIntegrationsClientapps(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	expand []string,
	nextPage string,
	previousPage string,
) (*ClientAppEntityListing, error) {
	path := "/api/v2/integrations/clientapps"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	var out *ClientAppEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsCredential: Get a single credential with sensitive fields redacted
func GetIntegrationsCredential(
	ctx context.Context,
	c *client.Client,
	credentialId string,
) (*Credential, error) {
	path := "/api/v2/integrations/credentials/{credentialId}"
	path = strings.ReplaceAll(path, "{"+"credentialId"+"}", url.PathEscape(fmt.Sprint(credentialId)))

	query := url.Values{}
	var out *Credential
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsCredentials: List multiple sets of credentials
func GetIntegrationsCredentials(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
) (*CredentialInfoListing, error) {
	path := "/api/v2/integrations/credentials"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *CredentialInfoListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsCredentialsListing: List multiple sets of credentials using cursor-based paging
func GetIntegrationsCredentialsListing(
	ctx context.Context,
	c *client.Client,
	before string,
	after string,
	pageSize string,
) (*CredentialInfoCursorListing, error) {
	path := "/api/v2/integrations/credentials/listing"

	query := url.Values{}
	if before != "" {
		query.Set("before", before)
	}
	if after != "" {
		query.Set("after", after)
	}
	if pageSize != "" {
		query.Set("pageSize", pageSize)
	}
	var out *CredentialInfoCursorListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsCredentialsTypes: List all credential types
func GetIntegrationsCredentialsTypes(
	ctx context.Context,
	c *client.Client,
) ([]*CredentialType, error) {
	path := "/api/v2/integrations/credentials/types"

	query := url.Values{}
	var out []*CredentialType
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechAudioconnector: Get a list of Audio Connector integrations
func GetIntegrationsSpeechAudioconnector(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
) (*AudioConnectorIntegrationEntityListing, error) {
	path := "/api/v2/integrations/speech/audioconnector"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *AudioConnectorIntegrationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechAudioconnectorIntegrationId: Get an Audio Connector integration
func GetIntegrationsSpeechAudioconnectorIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
) (*AudioConnectorIntegration, error) {
	path := "/api/v2/integrations/speech/audioconnector/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *AudioConnectorIntegration
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechDialogflowAgent: Get details about a Dialogflow agent
func GetIntegrationsSpeechDialogflowAgent(
	ctx context.Context,
	c *client.Client,
	agentId string,
) (*DialogflowAgent, error) {
	path := "/api/v2/integrations/speech/dialogflow/agents/{agentId}"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))

	query := url.Values{}
	var out *DialogflowAgent
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechDialogflowAgents: Get a list of Dialogflow agents in the customers' Google accounts
func GetIntegrationsSpeechDialogflowAgents(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	name string,
) (*DialogflowAgentSummaryEntityListing, error) {
	path := "/api/v2/integrations/speech/dialogflow/agents"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if name != "" {
		query.Set("name", name)
	}
	var out *DialogflowAgentSummaryEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechDialogflowcxAgent: Get details about a Dialogflow CX agent
func GetIntegrationsSpeechDialogflowcxAgent(
	ctx context.Context,
	c *client.Client,
	agentId string,
) (*DialogflowCXAgent, error) {
	path := "/api/v2/integrations/speech/dialogflowcx/agents/{agentId}"
	path = strings.ReplaceAll(path, "{"+"agentId"+"}", url.PathEscape(fmt.Sprint(agentId)))

	query := url.Values{}
	var out *DialogflowCXAgent
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechDialogflowcxAgents: Get a list of Dialogflow CX agents in the customers' Google accounts
func GetIntegrationsSpeechDialogflowcxAgents(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	name string,
) (*DialogflowCXAgentSummaryEntityListing, error) {
	path := "/api/v2/integrations/speech/dialogflowcx/agents"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if name != "" {
		query.Set("name", name)
	}
	var out *DialogflowCXAgentSummaryEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechLexBotAlias: Get details about a Lex bot alias
func GetIntegrationsSpeechLexBotAlias(
	ctx context.Context,
	c *client.Client,
	aliasId string,
) (*LexBotAlias, error) {
	path := "/api/v2/integrations/speech/lex/bot/alias/{aliasId}"
	path = strings.ReplaceAll(path, "{"+"aliasId"+"}", url.PathEscape(fmt.Sprint(aliasId)))

	query := url.Values{}
	var out *LexBotAlias
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechLexBotBotIdAliases: Get a list of aliases for a bot in the customer's AWS accounts
func GetIntegrationsSpeechLexBotBotIdAliases(
	ctx context.Context,
	c *client.Client,
	botId string,
	pageNumber int,
	pageSize int,
	status string,
	name string,
) (*LexBotAliasEntityListing, error) {
	path := "/api/v2/integrations/speech/lex/bot/{botId}/aliases"
	path = strings.ReplaceAll(path, "{"+"botId"+"}", url.PathEscape(fmt.Sprint(botId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if status != "" {
		query.Set("status", status)
	}
	if name != "" {
		query.Set("name", name)
	}
	var out *LexBotAliasEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechLexBots: Get a list of Lex bots in the customers' AWS accounts
func GetIntegrationsSpeechLexBots(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	name string,
) (*LexBotEntityListing, error) {
	path := "/api/v2/integrations/speech/lex/bots"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if name != "" {
		query.Set("name", name)
	}
	var out *LexBotEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechLexv2BotAlias: Get details about a Lex V2 bot alias
func GetIntegrationsSpeechLexv2BotAlias(
	ctx context.Context,
	c *client.Client,
	aliasId string,
) (*LexV2BotAlias, error) {
	path := "/api/v2/integrations/speech/lexv2/bot/alias/{aliasId}"
	path = strings.ReplaceAll(path, "{"+"aliasId"+"}", url.PathEscape(fmt.Sprint(aliasId)))

	query := url.Values{}
	var out *LexV2BotAlias
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechLexv2BotBotIdAliases: Get a list of aliases for a Lex V2 bot
func GetIntegrationsSpeechLexv2BotBotIdAliases(
	ctx context.Context,
	c *client.Client,
	botId string,
	pageNumber int,
	pageSize int,
	status string,
	name string,
) (*LexV2BotAliasEntityListing, error) {
	path := "/api/v2/integrations/speech/lexv2/bot/{botId}/aliases"
	path = strings.ReplaceAll(path, "{"+"botId"+"}", url.PathEscape(fmt.Sprint(botId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if status != "" {
		query.Set("status", status)
	}
	if name != "" {
		query.Set("name", name)
	}
	var out *LexV2BotAliasEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechLexv2Bots: Get a list of Lex V2 bots
func GetIntegrationsSpeechLexv2Bots(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	name string,
) (*LexV2BotEntityListing, error) {
	path := "/api/v2/integrations/speech/lexv2/bots"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if name != "" {
		query.Set("name", name)
	}
	var out *LexV2BotEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechNuanceNuanceIntegrationIdBot: Get a Nuance bot in the specified Integration
func GetIntegrationsSpeechNuanceNuanceIntegrationIdBot(
	ctx context.Context,
	c *client.Client,
	nuanceIntegrationId string,
	botId string,
	expand []string,
	targetChannel string,
) (*NuanceBot, error) {
	path := "/api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/{botId}"
	path = strings.ReplaceAll(path, "{"+"nuanceIntegrationId"+"}", url.PathEscape(fmt.Sprint(nuanceIntegrationId)))
	path = strings.ReplaceAll(path, "{"+"botId"+"}", url.PathEscape(fmt.Sprint(botId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if targetChannel != "" {
		query.Set("targetChannel", targetChannel)
	}
	var out *NuanceBot
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechNuanceNuanceIntegrationIdBotJob: Get the status of an asynchronous Nuance bot GET job
func GetIntegrationsSpeechNuanceNuanceIntegrationIdBotJob(
	ctx context.Context,
	c *client.Client,
	nuanceIntegrationId string,
	botId string,
	jobId string,
) (*AsyncJob, error) {
	path := "/api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/{botId}/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"nuanceIntegrationId"+"}", url.PathEscape(fmt.Sprint(nuanceIntegrationId)))
	path = strings.ReplaceAll(path, "{"+"botId"+"}", url.PathEscape(fmt.Sprint(botId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechNuanceNuanceIntegrationIdBotJobResults: Get the result of an asynchronous Nuance bot GET job
func GetIntegrationsSpeechNuanceNuanceIntegrationIdBotJobResults(
	ctx context.Context,
	c *client.Client,
	nuanceIntegrationId string,
	botId string,
	jobId string,
) (*NuanceBot, error) {
	path := "/api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/{botId}/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"nuanceIntegrationId"+"}", url.PathEscape(fmt.Sprint(nuanceIntegrationId)))
	path = strings.ReplaceAll(path, "{"+"botId"+"}", url.PathEscape(fmt.Sprint(botId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *NuanceBot
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechNuanceNuanceIntegrationIdBots: Get a list of Nuance bots available in the specified Integration
func GetIntegrationsSpeechNuanceNuanceIntegrationIdBots(
	ctx context.Context,
	c *client.Client,
	nuanceIntegrationId string,
	pageNumber int,
	pageSize int,
	onlyRegisteredBots bool,
) (*NuanceBotEntityListing, error) {
	path := "/api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots"
	path = strings.ReplaceAll(path, "{"+"nuanceIntegrationId"+"}", url.PathEscape(fmt.Sprint(nuanceIntegrationId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("onlyRegisteredBots", fmt.Sprint(onlyRegisteredBots))
	var out *NuanceBotEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechNuanceNuanceIntegrationIdBotsJob: Get the status of an asynchronous Nuance bots GET job
func GetIntegrationsSpeechNuanceNuanceIntegrationIdBotsJob(
	ctx context.Context,
	c *client.Client,
	nuanceIntegrationId string,
	jobId string,
) (*AsyncJob, error) {
	path := "/api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"nuanceIntegrationId"+"}", url.PathEscape(fmt.Sprint(nuanceIntegrationId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *AsyncJob
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechNuanceNuanceIntegrationIdBotsJobResults: Get the result of an asynchronous Nuance bots GET job
func GetIntegrationsSpeechNuanceNuanceIntegrationIdBotsJobResults(
	ctx context.Context,
	c *client.Client,
	nuanceIntegrationId string,
	jobId string,
) (*NuanceBotEntityListing, error) {
	path := "/api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/jobs/{jobId}/results"
	path = strings.ReplaceAll(path, "{"+"nuanceIntegrationId"+"}", url.PathEscape(fmt.Sprint(nuanceIntegrationId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *NuanceBotEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechSttEngine: Get details about a STT engine
func GetIntegrationsSpeechSttEngine(
	ctx context.Context,
	c *client.Client,
	engineId string,
) (*SttEngineEntity, error) {
	path := "/api/v2/integrations/speech/stt/engines/{engineId}"
	path = strings.ReplaceAll(path, "{"+"engineId"+"}", url.PathEscape(fmt.Sprint(engineId)))

	query := url.Values{}
	var out *SttEngineEntity
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechSttEngines: Get a list of STT engines enabled for org
func GetIntegrationsSpeechSttEngines(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	name string,
) (*SttEngineEntityListing, error) {
	path := "/api/v2/integrations/speech/stt/engines"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if name != "" {
		query.Set("name", name)
	}
	var out *SttEngineEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechTtsEngine: Get details about a TTS engine
func GetIntegrationsSpeechTtsEngine(
	ctx context.Context,
	c *client.Client,
	engineId string,
	includeVoices bool,
) (*TtsEngineEntity, error) {
	path := "/api/v2/integrations/speech/tts/engines/{engineId}"
	path = strings.ReplaceAll(path, "{"+"engineId"+"}", url.PathEscape(fmt.Sprint(engineId)))

	query := url.Values{}
	query.Set("includeVoices", fmt.Sprint(includeVoices))
	var out *TtsEngineEntity
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechTtsEngineVoice: Get details about a specific voice for a TTS engine
func GetIntegrationsSpeechTtsEngineVoice(
	ctx context.Context,
	c *client.Client,
	engineId string,
	voiceId string,
) (*TtsVoiceEntity, error) {
	path := "/api/v2/integrations/speech/tts/engines/{engineId}/voices/{voiceId}"
	path = strings.ReplaceAll(path, "{"+"engineId"+"}", url.PathEscape(fmt.Sprint(engineId)))
	path = strings.ReplaceAll(path, "{"+"voiceId"+"}", url.PathEscape(fmt.Sprint(voiceId)))

	query := url.Values{}
	var out *TtsVoiceEntity
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechTtsEngineVoices: Get a list of voices for a TTS engine
func GetIntegrationsSpeechTtsEngineVoices(
	ctx context.Context,
	c *client.Client,
	engineId string,
	pageNumber int,
	pageSize int,
) (*TtsVoiceEntityListing, error) {
	path := "/api/v2/integrations/speech/tts/engines/{engineId}/voices"
	path = strings.ReplaceAll(path, "{"+"engineId"+"}", url.PathEscape(fmt.Sprint(engineId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	var out *TtsVoiceEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechTtsEngines: Get a list of TTS engines enabled for org
func GetIntegrationsSpeechTtsEngines(
	ctx context.Context,
	c *client.Client,
	pageNumber int,
	pageSize int,
	includeVoices bool,
	name string,
	language string,
) (*TtsEngineEntityListing, error) {
	path := "/api/v2/integrations/speech/tts/engines"

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("includeVoices", fmt.Sprint(includeVoices))
	if name != "" {
		query.Set("name", name)
	}
	if language != "" {
		query.Set("language", language)
	}
	var out *TtsEngineEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsSpeechTtsSettings: Get TTS settings for an org
func GetIntegrationsSpeechTtsSettings(
	ctx context.Context,
	c *client.Client,
) (*TtsSettings, error) {
	path := "/api/v2/integrations/speech/tts/settings"

	query := url.Values{}
	var out *TtsSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsType: Get integration type.
func GetIntegrationsType(
	ctx context.Context,
	c *client.Client,
	typeId string,
) (*IntegrationType, error) {
	path := "/api/v2/integrations/types/{typeId}"
	path = strings.ReplaceAll(path, "{"+"typeId"+"}", url.PathEscape(fmt.Sprint(typeId)))

	query := url.Values{}
	var out *IntegrationType
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsTypeConfigschema: Get properties config schema for an integration type.
func GetIntegrationsTypeConfigschema(
	ctx context.Context,
	c *client.Client,
	typeId string,
	configType string,
) (*JsonSchemaDocument, error) {
	path := "/api/v2/integrations/types/{typeId}/configschemas/{configType}"
	path = strings.ReplaceAll(path, "{"+"typeId"+"}", url.PathEscape(fmt.Sprint(typeId)))
	path = strings.ReplaceAll(path, "{"+"configType"+"}", url.PathEscape(fmt.Sprint(configType)))

	query := url.Values{}
	var out *JsonSchemaDocument
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsTypes: List integration types
func GetIntegrationsTypes(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	expand []string,
	nextPage string,
	previousPage string,
) (*IntegrationTypeEntityListing, error) {
	path := "/api/v2/integrations/types"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	var out *IntegrationTypeEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsUnifiedcommunicationsClientapp: UC integration client application configuration.
func GetIntegrationsUnifiedcommunicationsClientapp(
	ctx context.Context,
	c *client.Client,
	ucIntegrationId string,
) (*UnifiedCommunicationsIntegration, error) {
	path := "/api/v2/integrations/unifiedcommunications/clientapps/{ucIntegrationId}"
	path = strings.ReplaceAll(path, "{"+"ucIntegrationId"+"}", url.PathEscape(fmt.Sprint(ucIntegrationId)))

	query := url.Values{}
	var out *UnifiedCommunicationsIntegration
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsUnifiedcommunicationsClientapps: List UC integration client application configurations.
func GetIntegrationsUnifiedcommunicationsClientapps(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	expand []string,
	nextPage string,
	previousPage string,
) (*UnifiedCommunicationsIntegrationListing, error) {
	path := "/api/v2/integrations/unifiedcommunications/clientapps"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	var out *UnifiedCommunicationsIntegrationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetIntegrationsUserapps: List permitted user app integrations for the logged in user
func GetIntegrationsUserapps(
	ctx context.Context,
	c *client.Client,
	pageSize int,
	pageNumber int,
	sortBy string,
	expand []string,
	nextPage string,
	previousPage string,
	appHost string,
) (*UserAppEntityListing, error) {
	path := "/api/v2/integrations/userapps"

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	if appHost != "" {
		query.Set("appHost", appHost)
	}
	var out *UserAppEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchIntegration: Update an integration.
func PatchIntegration(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	pageSize int,
	pageNumber int,
	sortBy string,
	expand []string,
	nextPage string,
	previousPage string,
	body *Integration,
) (*Integration, error) {
	path := "/api/v2/integrations/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	if sortBy != "" {
		query.Set("sortBy", sortBy)
	}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	if nextPage != "" {
		query.Set("nextPage", nextPage)
	}
	if previousPage != "" {
		query.Set("previousPage", previousPage)
	}
	var out *Integration
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchIntegrationsAction: Patch an Action
func PatchIntegrationsAction(
	ctx context.Context,
	c *client.Client,
	actionId string,
	body *UpdateActionInput,
) (*Action, error) {
	path := "/api/v2/integrations/actions/{actionId}"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	var out *Action
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchIntegrationsActionDraft: Update an existing Draft
func PatchIntegrationsActionDraft(
	ctx context.Context,
	c *client.Client,
	actionId string,
	body *UpdateDraftInput,
) (*Action, error) {
	path := "/api/v2/integrations/actions/{actionId}/draft"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	var out *Action
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntegrations: Create an integration.
func PostIntegrations(
	ctx context.Context,
	c *client.Client,
	body *CreateIntegrationRequest,
) (*Integration, error) {
	path := "/api/v2/integrations"

	query := url.Values{}
	var out *Integration
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntegrationsActionDraft: Create a new Draft from existing Action
func PostIntegrationsActionDraft(
	ctx context.Context,
	c *client.Client,
	actionId string,
) (*Action, error) {
	path := "/api/v2/integrations/actions/{actionId}/draft"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	var out *Action
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntegrationsActionDraftPublish: Publish a Draft and make it the active Action configuration
func PostIntegrationsActionDraftPublish(
	ctx context.Context,
	c *client.Client,
	actionId string,
	body *PublishDraftInput,
) (*Action, error) {
	path := "/api/v2/integrations/actions/{actionId}/draft/publish"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	var out *Action
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntegrationsActionDraftTest: Test the execution of a draft. Responses will show execution steps broken out with intermediate results to help in debugging.
func PostIntegrationsActionDraftTest(
	ctx context.Context,
	c *client.Client,
	actionId string,
	flatten bool,
	body map[string]any,
) (*TestExecutionResult, error) {
	path := "/api/v2/integrations/actions/{actionId}/draft/test"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	query.Set("flatten", fmt.Sprint(flatten))
	var out *TestExecutionResult
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntegrationsActionExecute: Execute Action and return response from 3rd party.  Responses will follow the schemas defined on the Action for success and error.
func PostIntegrationsActionExecute(
	ctx context.Context,
	c *client.Client,
	actionId string,
	flatten bool,
	body map[string]any,
) (map[string]any, error) {
	path := "/api/v2/integrations/actions/{actionId}/execute"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	query.Set("flatten", fmt.Sprint(flatten))
	var out map[string]any
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntegrationsActionTest: Test the execution of an action. Responses will show execution steps broken out with intermediate results to help in debugging.
func PostIntegrationsActionTest(
	ctx context.Context,
	c *client.Client,
	actionId string,
	flatten bool,
	body map[string]any,
) (*TestExecutionResult, error) {
	path := "/api/v2/integrations/actions/{actionId}/test"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	query.Set("flatten", fmt.Sprint(flatten))
	var out *TestExecutionResult
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntegrationsActions: Create a new Action. Not supported for 'Function Integration' actions. Function integrations must be created as drafts to allow managing of uploading required ZIP function package before they may be used as a published action.
func PostIntegrationsActions(
	ctx context.Context,
	c *client.Client,
	body *PostActionInput,
) (*Action, error) {
	path := "/api/v2/integrations/actions"

	query := url.Values{}
	var out *Action
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntegrationsActionsDrafts: Create a new Draft
func PostIntegrationsActionsDrafts(
	ctx context.Context,
	c *client.Client,
	body *PostActionInput,
) (*Action, error) {
	path := "/api/v2/integrations/actions/drafts"

	query := url.Values{}
	var out *Action
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntegrationsCredentials: Create a set of credentials
func PostIntegrationsCredentials(
	ctx context.Context,
	c *client.Client,
	body *Credential,
) (*CredentialInfo, error) {
	path := "/api/v2/integrations/credentials"

	query := url.Values{}
	var out *CredentialInfo
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntegrationsSpeechNuanceNuanceIntegrationIdBotJobs: Get a Nuance bot in the specified Integration asynchronously
func PostIntegrationsSpeechNuanceNuanceIntegrationIdBotJobs(
	ctx context.Context,
	c *client.Client,
	nuanceIntegrationId string,
	botId string,
	expand []string,
	body string,
) (*AsyncJob, error) {
	path := "/api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/{botId}/jobs"
	path = strings.ReplaceAll(path, "{"+"nuanceIntegrationId"+"}", url.PathEscape(fmt.Sprint(nuanceIntegrationId)))
	path = strings.ReplaceAll(path, "{"+"botId"+"}", url.PathEscape(fmt.Sprint(botId)))

	query := url.Values{}
	for _, v := range expand {
		if v != "" {
			query.Add("expand", v)
		}
	}
	var out *AsyncJob
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntegrationsSpeechNuanceNuanceIntegrationIdBotsJobs: Get a list of Nuance bots in the specified Integration asynchronously
func PostIntegrationsSpeechNuanceNuanceIntegrationIdBotsJobs(
	ctx context.Context,
	c *client.Client,
	nuanceIntegrationId string,
	pageNumber int,
	pageSize int,
	onlyRegisteredBots bool,
) (*AsyncJob, error) {
	path := "/api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/jobs"
	path = strings.ReplaceAll(path, "{"+"nuanceIntegrationId"+"}", url.PathEscape(fmt.Sprint(nuanceIntegrationId)))

	query := url.Values{}
	query.Set("pageNumber", fmt.Sprint(pageNumber))
	query.Set("pageSize", fmt.Sprint(pageSize))
	query.Set("onlyRegisteredBots", fmt.Sprint(onlyRegisteredBots))
	var out *AsyncJob
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostIntegrationsSpeechNuanceNuanceIntegrationIdBotsLaunchValidate: Try out a single credential for a Nuance bot to know if the secret is correct
func PostIntegrationsSpeechNuanceNuanceIntegrationIdBotsLaunchValidate(
	ctx context.Context,
	c *client.Client,
	nuanceIntegrationId string,
	body *BotExecutionConfiguration,
) error {
	path := "/api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/launch/validate"
	path = strings.ReplaceAll(path, "{"+"nuanceIntegrationId"+"}", url.PathEscape(fmt.Sprint(nuanceIntegrationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostIntegrationsWebhookEvents: Invoke Webhook
func PostIntegrationsWebhookEvents(
	ctx context.Context,
	c *client.Client,
	tokenId string,
	body map[string]any,
) (*WebhookInvocationResponse, error) {
	path := "/api/v2/integrations/webhooks/{tokenId}/events"
	path = strings.ReplaceAll(path, "{"+"tokenId"+"}", url.PathEscape(fmt.Sprint(tokenId)))

	query := url.Values{}
	var out *WebhookInvocationResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIntegrationConfigCurrent: Update integration configuration.
func PutIntegrationConfigCurrent(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *IntegrationConfiguration,
) (*IntegrationConfiguration, error) {
	path := "/api/v2/integrations/{integrationId}/config/current"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *IntegrationConfiguration
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIntegrationsActionDraftFunction: Update draft function settings.
func PutIntegrationsActionDraftFunction(
	ctx context.Context,
	c *client.Client,
	actionId string,
	body *Function,
) (*FunctionConfig, error) {
	path := "/api/v2/integrations/actions/{actionId}/draft/function"
	path = strings.ReplaceAll(path, "{"+"actionId"+"}", url.PathEscape(fmt.Sprint(actionId)))

	query := url.Values{}
	var out *FunctionConfig
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIntegrationsBotconnectorIntegrationIdBots: Set a list of botConnector bots plus versions for this integration
func PutIntegrationsBotconnectorIntegrationIdBots(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *BotList,
) error {
	path := "/api/v2/integrations/botconnector/{integrationId}/bots"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PUT", path, query, body, nil)
}

// PutIntegrationsCredential: Update a set of credentials
func PutIntegrationsCredential(
	ctx context.Context,
	c *client.Client,
	credentialId string,
	body *Credential,
) (*CredentialInfo, error) {
	path := "/api/v2/integrations/credentials/{credentialId}"
	path = strings.ReplaceAll(path, "{"+"credentialId"+"}", url.PathEscape(fmt.Sprint(credentialId)))

	query := url.Values{}
	var out *CredentialInfo
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIntegrationsSpeechNuanceNuanceIntegrationIdBotsLaunchSettings: Update the Nuance bot list for the specific bots made available to Genesys Cloud in the specified Integration
func PutIntegrationsSpeechNuanceNuanceIntegrationIdBotsLaunchSettings(
	ctx context.Context,
	c *client.Client,
	nuanceIntegrationId string,
	body *NuanceBotLaunchSettings,
) error {
	path := "/api/v2/integrations/speech/nuance/{nuanceIntegrationId}/bots/launch/settings"
	path = strings.ReplaceAll(path, "{"+"nuanceIntegrationId"+"}", url.PathEscape(fmt.Sprint(nuanceIntegrationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PUT", path, query, body, nil)
}

// PutIntegrationsSpeechTtsSettings: Update TTS settings for an org
func PutIntegrationsSpeechTtsSettings(
	ctx context.Context,
	c *client.Client,
	body *TtsSettings,
) (*TtsSettings, error) {
	path := "/api/v2/integrations/speech/tts/settings"

	query := url.Values{}
	var out *TtsSettings
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutIntegrationsUnifiedcommunicationThirdpartypresences: Bulk integration presence ingestion
func PutIntegrationsUnifiedcommunicationThirdpartypresences(
	ctx context.Context,
	c *client.Client,
	ucIntegrationId string,
	body []*UCThirdPartyPresence,
) (string, error) {
	path := "/api/v2/integrations/unifiedcommunications/{ucIntegrationId}/thirdpartypresences"
	path = strings.ReplaceAll(path, "{"+"ucIntegrationId"+"}", url.PathEscape(fmt.Sprint(ucIntegrationId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
