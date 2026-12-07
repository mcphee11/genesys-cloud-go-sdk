package conversations

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteConversation: Update a conversation by disconnecting all of the participants
func DeleteConversation(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) error {
	path := "/api/v2/conversations/{conversationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteConversationCustomattribute: Delete a custom attributes record.
func DeleteConversationCustomattribute(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	attributesId string,
) error {
	path := "/api/v2/conversations/{conversationId}/customattributes/{attributesId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"attributesId"+"}", url.PathEscape(fmt.Sprint(attributesId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteConversationParticipantCode: Delete a code used to add a communication to this participant
func DeleteConversationParticipantCode(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	addCommunicationCode string,
) error {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}/codes/{addCommunicationCode}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"addCommunicationCode"+"}", url.PathEscape(fmt.Sprint(addCommunicationCode)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteConversationParticipantFlaggedreason: Remove flagged reason from conversation participant.
func DeleteConversationParticipantFlaggedreason(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
) error {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}/flaggedreason"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteConversationsCallParticipantCommunicationPostflowaction: Remove mandatory post call actions.
func DeleteConversationsCallParticipantCommunicationPostflowaction(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
) error {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/communications/{communicationId}/postflowaction"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteConversationsCallParticipantConsult: Cancel the transfer
func DeleteConversationsCallParticipantConsult(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
) error {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/consult"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteConversationsEmailDraft: Discard an email draft and reset to initial state
func DeleteConversationsEmailDraft(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) error {
	path := "/api/v2/conversations/emails/{conversationId}/draft"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteConversationsEmailMessagesDraftAttachment: Delete attachment from draft
func DeleteConversationsEmailMessagesDraftAttachment(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	attachmentId string,
) error {
	path := "/api/v2/conversations/emails/{conversationId}/messages/draft/attachments/{attachmentId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"attachmentId"+"}", url.PathEscape(fmt.Sprint(attachmentId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteConversationsMessagesCachedmediaCachedMediaItemId: Remove a cached media item asychronously
func DeleteConversationsMessagesCachedmediaCachedMediaItemId(
	ctx context.Context,
	c *client.Client,
	cachedMediaItemId string,
) error {
	path := "/api/v2/conversations/messages/cachedmedia/{cachedMediaItemId}"
	path = strings.ReplaceAll(path, "{"+"cachedMediaItemId"+"}", url.PathEscape(fmt.Sprint(cachedMediaItemId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteConversationsMessagingIntegrationsAppleIntegrationId: Delete an Apple messaging integration
func DeleteConversationsMessagingIntegrationsAppleIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
) error {
	path := "/api/v2/conversations/messaging/integrations/apple/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteConversationsMessagingIntegrationsFacebookIntegrationId: Delete a Facebook messaging integration
func DeleteConversationsMessagingIntegrationsFacebookIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
) error {
	path := "/api/v2/conversations/messaging/integrations/facebook/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteConversationsMessagingIntegrationsInstagramIntegrationId: Delete Instagram messaging integration
func DeleteConversationsMessagingIntegrationsInstagramIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
) error {
	path := "/api/v2/conversations/messaging/integrations/instagram/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteConversationsMessagingIntegrationsOpenIntegrationId: Delete an Open messaging integration
func DeleteConversationsMessagingIntegrationsOpenIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
) error {
	path := "/api/v2/conversations/messaging/integrations/open/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteConversationsMessagingIntegrationsTwitterIntegrationId: Delete Twitter messaging integration
func DeleteConversationsMessagingIntegrationsTwitterIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
) error {
	path := "/api/v2/conversations/messaging/integrations/twitter/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteConversationsMessagingIntegrationsWhatsappIntegrationId: Delete a WhatsApp messaging integration
func DeleteConversationsMessagingIntegrationsWhatsappIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
) (*WhatsAppIntegration, error) {
	path := "/api/v2/conversations/messaging/integrations/whatsapp/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *WhatsAppIntegration
	if err := c.DoJSON(ctx, "DELETE", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// DeleteConversationsMessagingSetting: Delete a messaging setting
func DeleteConversationsMessagingSetting(
	ctx context.Context,
	c *client.Client,
	messageSettingId string,
) error {
	path := "/api/v2/conversations/messaging/settings/{messageSettingId}"
	path = strings.ReplaceAll(path, "{"+"messageSettingId"+"}", url.PathEscape(fmt.Sprint(messageSettingId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteConversationsMessagingSettingsDefault: Delete the organization's default setting, a global default will be applied to integrations without settings
func DeleteConversationsMessagingSettingsDefault(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/conversations/messaging/settings/default"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteConversationsMessagingSupportedcontentSupportedContentId: Delete a supported content profile
func DeleteConversationsMessagingSupportedcontentSupportedContentId(
	ctx context.Context,
	c *client.Client,
	supportedContentId string,
) error {
	path := "/api/v2/conversations/messaging/supportedcontent/{supportedContentId}"
	path = strings.ReplaceAll(path, "{"+"supportedContentId"+"}", url.PathEscape(fmt.Sprint(supportedContentId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetConversation: Get conversation
func GetConversation(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) (*Conversation, error) {
	path := "/api/v2/conversations/{conversationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *Conversation
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationAccessattributes: Get the access attributes on a conversation.
func GetConversationAccessattributes(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) (*ConversationAccessAttributesResponse, error) {
	path := "/api/v2/conversations/{conversationId}/accessattributes"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *ConversationAccessAttributesResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationCommunicationAgentchecklist: Get checklist info for a single checklist.
func GetConversationCommunicationAgentchecklist(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	communicationId string,
	agentChecklistId string,
) (*AgentChecklistResponse, error) {
	path := "/api/v2/conversations/{conversationId}/communications/{communicationId}/agentchecklists/{agentChecklistId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))
	path = strings.ReplaceAll(path, "{"+"agentChecklistId"+"}", url.PathEscape(fmt.Sprint(agentChecklistId)))

	query := url.Values{}
	var out *AgentChecklistResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationCommunicationAgentchecklistJob: Get inference job status
func GetConversationCommunicationAgentchecklistJob(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	communicationId string,
	agentChecklistId string,
	jobId string,
) (*ChecklistInferenceJobResponse, error) {
	path := "/api/v2/conversations/{conversationId}/communications/{communicationId}/agentchecklists/{agentChecklistId}/jobs/{jobId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))
	path = strings.ReplaceAll(path, "{"+"agentChecklistId"+"}", url.PathEscape(fmt.Sprint(agentChecklistId)))
	path = strings.ReplaceAll(path, "{"+"jobId"+"}", url.PathEscape(fmt.Sprint(jobId)))

	query := url.Values{}
	var out *ChecklistInferenceJobResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationCommunicationAgentchecklists: Get information of all checklists associated with a conversation.
func GetConversationCommunicationAgentchecklists(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	communicationId string,
) (*AgentChecklistResponseList, error) {
	path := "/api/v2/conversations/{conversationId}/communications/{communicationId}/agentchecklists"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	var out *AgentChecklistResponseList
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationCommunicationInternalmessage: Get message
func GetConversationCommunicationInternalmessage(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	communicationId string,
	messageId string,
) (*InternalMessageData, error) {
	path := "/api/v2/conversations/{conversationId}/communications/{communicationId}/internalmessages/{messageId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))
	path = strings.ReplaceAll(path, "{"+"messageId"+"}", url.PathEscape(fmt.Sprint(messageId)))

	query := url.Values{}
	var out *InternalMessageData
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationCommunicationInternalmessagesOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetConversationCommunicationInternalmessages: Get messages for communication
func GetConversationCommunicationInternalmessages(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	communicationId string,
	opts *GetConversationCommunicationInternalmessagesOptions,
) (*InternalMessageDataEntityListing, error) {
	path := "/api/v2/conversations/{conversationId}/communications/{communicationId}/internalmessages"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *InternalMessageDataEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationCustomattribute: Get custom attributes by id
func GetConversationCustomattribute(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	attributesId string,
) (*CustomAttributes, error) {
	path := "/api/v2/conversations/{conversationId}/customattributes/{attributesId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"attributesId"+"}", url.PathEscape(fmt.Sprint(attributesId)))

	query := url.Values{}
	var out *CustomAttributes
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationCustomattributes: Get a list of custom attributes for a conversation.
func GetConversationCustomattributes(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) (*CustomAttributesListing, error) {
	path := "/api/v2/conversations/{conversationId}/customattributes"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *CustomAttributesListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationParticipantSecureivrsession: Fetch info on a secure session
func GetConversationParticipantSecureivrsession(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	secureSessionId string,
) (*SecureSession, error) {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}/secureivrsessions/{secureSessionId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"secureSessionId"+"}", url.PathEscape(fmt.Sprint(secureSessionId)))

	query := url.Values{}
	var out *SecureSession
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationParticipantSecureivrsessions: Get a list of secure sessions for this participant.
func GetConversationParticipantSecureivrsessions(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
) (*SecureSessionEntityListing, error) {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}/secureivrsessions"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out *SecureSessionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationParticipantWrapupOptions struct {
	Provisional *bool
}

// GetConversationParticipantWrapup: Get the wrap-up for this conversation participant.
func GetConversationParticipantWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	opts *GetConversationParticipantWrapupOptions,
) (*AssignedWrapupCode, error) {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	if opts != nil {
		if opts.Provisional != nil {
			query.Set("provisional", fmt.Sprint(*opts.Provisional))
		}
	}
	var out *AssignedWrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationParticipantWrapupcodes: Get list of wrapup codes for this conversation participant
func GetConversationParticipantWrapupcodes(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
) ([]*WrapupCode, error) {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}/wrapupcodes"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out []*WrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationSecureattributes: Get the secure attributes on a conversation.
func GetConversationSecureattributes(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) (*ConversationSecureAttributes, error) {
	path := "/api/v2/conversations/{conversationId}/secureattributes"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *ConversationSecureAttributes
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationSuggestion: Get Suggestion.
func GetConversationSuggestion(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	suggestionId string,
) (*Suggestion, error) {
	path := "/api/v2/conversations/{conversationId}/suggestions/{suggestionId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"suggestionId"+"}", url.PathEscape(fmt.Sprint(suggestionId)))

	query := url.Values{}
	var out *Suggestion
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationSuggestionsOptions struct {
	Before   *string
	After    *string
	PageSize *string
	Type     *string
	State    *string
}

// GetConversationSuggestions: Get all suggestions for a conversation.
func GetConversationSuggestions(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	opts *GetConversationSuggestionsOptions,
) (*SuggestionListing, error) {
	path := "/api/v2/conversations/{conversationId}/suggestions"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	if opts != nil {
		if opts.Before != nil {
			query.Set("before", *opts.Before)
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.PageSize != nil {
			query.Set("pageSize", *opts.PageSize)
		}
		if opts.Type != nil {
			query.Set("type", *opts.Type)
		}
		if opts.State != nil {
			query.Set("state", *opts.State)
		}
	}
	var out *SuggestionListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationSummaries: Get the summaries of the conversation.
func GetConversationSummaries(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) (*ConversationSummariesGetResponse, error) {
	path := "/api/v2/conversations/{conversationId}/summaries"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *ConversationSummariesGetResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationSummary: Get a single conversation summary by ID.
func GetConversationSummary(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	summaryId string,
) (*ConversationSummary, error) {
	path := "/api/v2/conversations/{conversationId}/summaries/{summaryId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"summaryId"+"}", url.PathEscape(fmt.Sprint(summaryId)))

	query := url.Values{}
	var out *ConversationSummary
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsOptions struct {
	CommunicationType *string
}

// GetConversations: Get active conversations for the logged in user
func GetConversations(
	ctx context.Context,
	c *client.Client,
	opts *GetConversationsOptions,
) (*ConversationEntityListing, error) {
	path := "/api/v2/conversations"

	query := url.Values{}
	if opts != nil {
		if opts.CommunicationType != nil {
			query.Set("communicationType", *opts.CommunicationType)
		}
	}
	var out *ConversationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsCall: Get call conversation
func GetConversationsCall(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) (*CallConversation, error) {
	path := "/api/v2/conversations/calls/{conversationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *CallConversation
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsCallParticipantCommunicationWrapupOptions struct {
	Provisional *bool
}

// GetConversationsCallParticipantCommunicationWrapup: Get the wrap-up for this conversation communication.
func GetConversationsCallParticipantCommunicationWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	opts *GetConversationsCallParticipantCommunicationWrapupOptions,
) (*AssignedWrapupCode, error) {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/communications/{communicationId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	if opts != nil {
		if opts.Provisional != nil {
			query.Set("provisional", fmt.Sprint(*opts.Provisional))
		}
	}
	var out *AssignedWrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsCallParticipantWrapupOptions struct {
	Provisional *bool
}

// GetConversationsCallParticipantWrapup: Get the wrap-up for this conversation participant.
func GetConversationsCallParticipantWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	opts *GetConversationsCallParticipantWrapupOptions,
) (*AssignedWrapupCode, error) {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	if opts != nil {
		if opts.Provisional != nil {
			query.Set("provisional", fmt.Sprint(*opts.Provisional))
		}
	}
	var out *AssignedWrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsCallParticipantWrapupcodes: Get list of wrapup codes for this conversation participant
func GetConversationsCallParticipantWrapupcodes(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
) ([]*WrapupCode, error) {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/wrapupcodes"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out []*WrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsCallback: Get callback conversation
func GetConversationsCallback(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) (*CallbackConversation, error) {
	path := "/api/v2/conversations/callbacks/{conversationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *CallbackConversation
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsCallbackParticipantCommunicationWrapupOptions struct {
	Provisional *bool
}

// GetConversationsCallbackParticipantCommunicationWrapup: Get the wrap-up for this conversation communication.
func GetConversationsCallbackParticipantCommunicationWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	opts *GetConversationsCallbackParticipantCommunicationWrapupOptions,
) (*AssignedWrapupCode, error) {
	path := "/api/v2/conversations/callbacks/{conversationId}/participants/{participantId}/communications/{communicationId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	if opts != nil {
		if opts.Provisional != nil {
			query.Set("provisional", fmt.Sprint(*opts.Provisional))
		}
	}
	var out *AssignedWrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsCallbackParticipantWrapupOptions struct {
	Provisional *bool
}

// GetConversationsCallbackParticipantWrapup: Get the wrap-up for this conversation participant.
func GetConversationsCallbackParticipantWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	opts *GetConversationsCallbackParticipantWrapupOptions,
) (*AssignedWrapupCode, error) {
	path := "/api/v2/conversations/callbacks/{conversationId}/participants/{participantId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	if opts != nil {
		if opts.Provisional != nil {
			query.Set("provisional", fmt.Sprint(*opts.Provisional))
		}
	}
	var out *AssignedWrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsCallbackParticipantWrapupcodes: Get list of wrapup codes for this conversation participant
func GetConversationsCallbackParticipantWrapupcodes(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
) ([]*WrapupCode, error) {
	path := "/api/v2/conversations/callbacks/{conversationId}/participants/{participantId}/wrapupcodes"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out []*WrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsCallbacks: Get the logged-in user's active conversations and their Callback participants state.
func GetConversationsCallbacks(
	ctx context.Context,
	c *client.Client,
) (*CallbackConversationEntityListing, error) {
	path := "/api/v2/conversations/callbacks"

	query := url.Values{}
	var out *CallbackConversationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsCalls: Get the logged-in user's active conversations and their Call participants state.
func GetConversationsCalls(
	ctx context.Context,
	c *client.Client,
) (*CallConversationEntityListing, error) {
	path := "/api/v2/conversations/calls"

	query := url.Values{}
	var out *CallConversationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsCallsHistoryOptions struct {
	PageSize   *int
	PageNumber *int
	Interval   *string
	Expand     []string
}

// GetConversationsCallsHistory: Get call history
func GetConversationsCallsHistory(
	ctx context.Context,
	c *client.Client,
	opts *GetConversationsCallsHistoryOptions,
) (*CallHistoryConversationEntityListing, error) {
	path := "/api/v2/conversations/calls/history"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Interval != nil {
			query.Set("interval", *opts.Interval)
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
	}
	var out *CallHistoryConversationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsCallsMaximumconferenceparties: Get the maximum number of participants that this user can have on a conference
func GetConversationsCallsMaximumconferenceparties(
	ctx context.Context,
	c *client.Client,
) (*MaxParticipants, error) {
	path := "/api/v2/conversations/calls/maximumconferenceparties"

	query := url.Values{}
	var out *MaxParticipants
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsCobrowsesession: Get cobrowse conversation
func GetConversationsCobrowsesession(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) (*CobrowseConversation, error) {
	path := "/api/v2/conversations/cobrowsesessions/{conversationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *CobrowseConversation
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsCobrowsesessionParticipantCommunicationWrapupOptions struct {
	Provisional *bool
}

// GetConversationsCobrowsesessionParticipantCommunicationWrapup: Get the wrap-up for this conversation communication.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetConversationsCobrowsesessionParticipantCommunicationWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	opts *GetConversationsCobrowsesessionParticipantCommunicationWrapupOptions,
) (*AssignedWrapupCode, error) {
	path := "/api/v2/conversations/cobrowsesessions/{conversationId}/participants/{participantId}/communications/{communicationId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	if opts != nil {
		if opts.Provisional != nil {
			query.Set("provisional", fmt.Sprint(*opts.Provisional))
		}
	}
	var out *AssignedWrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsCobrowsesessionParticipantWrapupOptions struct {
	Provisional *bool
}

// GetConversationsCobrowsesessionParticipantWrapup: Get the wrap-up for this conversation participant.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetConversationsCobrowsesessionParticipantWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	opts *GetConversationsCobrowsesessionParticipantWrapupOptions,
) (*AssignedWrapupCode, error) {
	path := "/api/v2/conversations/cobrowsesessions/{conversationId}/participants/{participantId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	if opts != nil {
		if opts.Provisional != nil {
			query.Set("provisional", fmt.Sprint(*opts.Provisional))
		}
	}
	var out *AssignedWrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsCobrowsesessionParticipantWrapupcodes: Get list of wrapup codes for this conversation participant
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetConversationsCobrowsesessionParticipantWrapupcodes(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
) ([]*WrapupCode, error) {
	path := "/api/v2/conversations/cobrowsesessions/{conversationId}/participants/{participantId}/wrapupcodes"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out []*WrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsCobrowsesessions: Get active cobrowse conversations for the logged in user
func GetConversationsCobrowsesessions(
	ctx context.Context,
	c *client.Client,
) (*CobrowseConversationEntityListing, error) {
	path := "/api/v2/conversations/cobrowsesessions"

	query := url.Values{}
	var out *CobrowseConversationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsCustomattributesSchema: Get a schema
func GetConversationsCustomattributesSchema(
	ctx context.Context,
	c *client.Client,
	schemaId string,
) (*ConversationDataSchema, error) {
	path := "/api/v2/conversations/customattributes/schemas/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *ConversationDataSchema
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsCustomattributesSchemaVersion: Get a specific version of a schema
func GetConversationsCustomattributesSchemaVersion(
	ctx context.Context,
	c *client.Client,
	schemaId string,
	versionId string,
) (*ConversationDataSchema, error) {
	path := "/api/v2/conversations/customattributes/schemas/{schemaId}/versions/{versionId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))
	path = strings.ReplaceAll(path, "{"+"versionId"+"}", url.PathEscape(fmt.Sprint(versionId)))

	query := url.Values{}
	var out *ConversationDataSchema
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsCustomattributesSchemaVersions: Get all versions of a CCA schema
func GetConversationsCustomattributesSchemaVersions(
	ctx context.Context,
	c *client.Client,
	schemaId string,
) (*ConversationDataSchemaListing, error) {
	path := "/api/v2/conversations/customattributes/schemas/{schemaId}/versions"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *ConversationDataSchemaListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsCustomattributesSchemas: Get a list of schemas.
func GetConversationsCustomattributesSchemas(
	ctx context.Context,
	c *client.Client,
) (*ConversationDataSchemaListing, error) {
	path := "/api/v2/conversations/customattributes/schemas"

	query := url.Values{}
	var out *ConversationDataSchemaListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsCustomattributesSchemasCoretype: Get the core types from which all schemas are built.
func GetConversationsCustomattributesSchemasCoretype(
	ctx context.Context,
	c *client.Client,
	coreTypeName string,
) (*Coretype, error) {
	path := "/api/v2/conversations/customattributes/schemas/coretypes/{coreTypeName}"
	path = strings.ReplaceAll(path, "{"+"coreTypeName"+"}", url.PathEscape(fmt.Sprint(coreTypeName)))

	query := url.Values{}
	var out *Coretype
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsCustomattributesSchemasCoretypes: Get the list of core types enabled for a specific namespace.
func GetConversationsCustomattributesSchemasCoretypes(
	ctx context.Context,
	c *client.Client,
) (*CoretypeListing, error) {
	path := "/api/v2/conversations/customattributes/schemas/coretypes"

	query := url.Values{}
	var out *CoretypeListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsCustomattributesSchemasLimits: Get quantitative limits on schemas
func GetConversationsCustomattributesSchemasLimits(
	ctx context.Context,
	c *client.Client,
) (*SchemaQuantityLimits, error) {
	path := "/api/v2/conversations/customattributes/schemas/limits"

	query := url.Values{}
	var out *SchemaQuantityLimits
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsEmail: Get email conversation
func GetConversationsEmail(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) (*EmailConversation, error) {
	path := "/api/v2/conversations/emails/{conversationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *EmailConversation
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsEmailMessage: Get conversation message
func GetConversationsEmailMessage(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	messageId string,
) (*EmailMessage, error) {
	path := "/api/v2/conversations/emails/{conversationId}/messages/{messageId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"messageId"+"}", url.PathEscape(fmt.Sprint(messageId)))

	query := url.Values{}
	var out *EmailMessage
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsEmailMessagesOptions struct {
	IncludeAgentlessStitchedMessages *bool
}

// GetConversationsEmailMessages: Get conversation messages
func GetConversationsEmailMessages(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	opts *GetConversationsEmailMessagesOptions,
) (*EmailMessagePreviewListing, error) {
	path := "/api/v2/conversations/emails/{conversationId}/messages"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	if opts != nil {
		if opts.IncludeAgentlessStitchedMessages != nil {
			query.Set("includeAgentlessStitchedMessages", fmt.Sprint(*opts.IncludeAgentlessStitchedMessages))
		}
	}
	var out *EmailMessagePreviewListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsEmailMessagesDraft: Get conversation draft reply
func GetConversationsEmailMessagesDraft(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) (*EmailMessage, error) {
	path := "/api/v2/conversations/emails/{conversationId}/messages/draft"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *EmailMessage
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsEmailParticipantCommunicationWrapupOptions struct {
	Provisional *bool
}

// GetConversationsEmailParticipantCommunicationWrapup: Get the wrap-up for this conversation communication.
func GetConversationsEmailParticipantCommunicationWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	opts *GetConversationsEmailParticipantCommunicationWrapupOptions,
) (*AssignedWrapupCode, error) {
	path := "/api/v2/conversations/emails/{conversationId}/participants/{participantId}/communications/{communicationId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	if opts != nil {
		if opts.Provisional != nil {
			query.Set("provisional", fmt.Sprint(*opts.Provisional))
		}
	}
	var out *AssignedWrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsEmailParticipantWrapupOptions struct {
	Provisional *bool
}

// GetConversationsEmailParticipantWrapup: Get the wrap-up for this conversation participant.
func GetConversationsEmailParticipantWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	opts *GetConversationsEmailParticipantWrapupOptions,
) (*AssignedWrapupCode, error) {
	path := "/api/v2/conversations/emails/{conversationId}/participants/{participantId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	if opts != nil {
		if opts.Provisional != nil {
			query.Set("provisional", fmt.Sprint(*opts.Provisional))
		}
	}
	var out *AssignedWrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsEmailParticipantWrapupcodes: Get list of wrapup codes for this conversation participant
func GetConversationsEmailParticipantWrapupcodes(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
) ([]*WrapupCode, error) {
	path := "/api/v2/conversations/emails/{conversationId}/participants/{participantId}/wrapupcodes"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out []*WrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsEmailSettings: Get emails settings for a given conversation
func GetConversationsEmailSettings(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) (*EmailsSettings, error) {
	path := "/api/v2/conversations/emails/{conversationId}/settings"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *EmailsSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsEmails: Get the logged-in user's active conversations and their Email participants state.
func GetConversationsEmails(
	ctx context.Context,
	c *client.Client,
) (*EmailConversationEntityListing, error) {
	path := "/api/v2/conversations/emails"

	query := url.Values{}
	var out *EmailConversationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsInternalmessage: Get internal message conversation
func GetConversationsInternalmessage(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) (*InternalMessageConversation, error) {
	path := "/api/v2/conversations/internalmessages/{conversationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *InternalMessageConversation
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsInternalmessages: Get the logged-in user's active conversations and their InternalMessage participants state.
func GetConversationsInternalmessages(
	ctx context.Context,
	c *client.Client,
) (*InternalMessageConversationEntityListing, error) {
	path := "/api/v2/conversations/internalmessages"

	query := url.Values{}
	var out *InternalMessageConversationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsKeyconfiguration: Get the encryption key configurations
func GetConversationsKeyconfiguration(
	ctx context.Context,
	c *client.Client,
	keyconfigurationsId string,
) (*ConversationEncryptionConfiguration, error) {
	path := "/api/v2/conversations/keyconfigurations/{keyconfigurationsId}"
	path = strings.ReplaceAll(path, "{"+"keyconfigurationsId"+"}", url.PathEscape(fmt.Sprint(keyconfigurationsId)))

	query := url.Values{}
	var out *ConversationEncryptionConfiguration
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsKeyconfigurations: Get a list of key configurations data
func GetConversationsKeyconfigurations(
	ctx context.Context,
	c *client.Client,
) (*ConversationEncryptionConfigurationListing, error) {
	path := "/api/v2/conversations/keyconfigurations"

	query := url.Values{}
	var out *ConversationEncryptionConfigurationListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessage: Get message conversation
func GetConversationsMessage(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) (*MessageConversation, error) {
	path := "/api/v2/conversations/messages/{conversationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *MessageConversation
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsMessageCommunicationMessagesMediaOptions struct {
	Status     *string
	PageNumber *int
	PageSize   *int
}

// GetConversationsMessageCommunicationMessagesMedia: Get message media list by status
func GetConversationsMessageCommunicationMessagesMedia(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	communicationId string,
	opts *GetConversationsMessageCommunicationMessagesMediaOptions,
) (*MessageMediaListing, error) {
	path := "/api/v2/conversations/messages/{conversationId}/communications/{communicationId}/messages/media"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	if opts != nil {
		if opts.Status != nil {
			query.Set("status", *opts.Status)
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
	}
	var out *MessageMediaListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessageCommunicationMessagesMediaMediaId: Get media
func GetConversationsMessageCommunicationMessagesMediaMediaId(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	communicationId string,
	mediaId string,
) (*MessageMediaData, error) {
	path := "/api/v2/conversations/messages/{conversationId}/communications/{communicationId}/messages/media/{mediaId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))
	path = strings.ReplaceAll(path, "{"+"mediaId"+"}", url.PathEscape(fmt.Sprint(mediaId)))

	query := url.Values{}
	var out *MessageMediaData
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessageDetails: Get message
func GetConversationsMessageDetails(
	ctx context.Context,
	c *client.Client,
	messageId string,
) (*MessageData, error) {
	path := "/api/v2/conversations/messages/{messageId}/details"
	path = strings.ReplaceAll(path, "{"+"messageId"+"}", url.PathEscape(fmt.Sprint(messageId)))

	query := url.Values{}
	var out *MessageData
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessageMessage: Get conversation message
func GetConversationsMessageMessage(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	messageId string,
) (*MessageData, error) {
	path := "/api/v2/conversations/messages/{conversationId}/messages/{messageId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"messageId"+"}", url.PathEscape(fmt.Sprint(messageId)))

	query := url.Values{}
	var out *MessageData
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsMessageParticipantCommunicationWrapupOptions struct {
	Provisional *bool
}

// GetConversationsMessageParticipantCommunicationWrapup: Get the wrap-up for this conversation communication.
func GetConversationsMessageParticipantCommunicationWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	opts *GetConversationsMessageParticipantCommunicationWrapupOptions,
) (*AssignedWrapupCode, error) {
	path := "/api/v2/conversations/messages/{conversationId}/participants/{participantId}/communications/{communicationId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	if opts != nil {
		if opts.Provisional != nil {
			query.Set("provisional", fmt.Sprint(*opts.Provisional))
		}
	}
	var out *AssignedWrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsMessageParticipantWrapupOptions struct {
	Provisional *bool
}

// GetConversationsMessageParticipantWrapup: Get the wrap-up for this conversation participant.
func GetConversationsMessageParticipantWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	opts *GetConversationsMessageParticipantWrapupOptions,
) (*AssignedWrapupCode, error) {
	path := "/api/v2/conversations/messages/{conversationId}/participants/{participantId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	if opts != nil {
		if opts.Provisional != nil {
			query.Set("provisional", fmt.Sprint(*opts.Provisional))
		}
	}
	var out *AssignedWrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessageParticipantWrapupcodes: Get list of wrapup codes for this conversation participant
func GetConversationsMessageParticipantWrapupcodes(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
) ([]*WrapupCode, error) {
	path := "/api/v2/conversations/messages/{conversationId}/participants/{participantId}/wrapupcodes"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out []*WrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessages: Get the logged-in user's active conversations and their Message participants state.
func GetConversationsMessages(
	ctx context.Context,
	c *client.Client,
) (*MessageConversationEntityListing, error) {
	path := "/api/v2/conversations/messages"

	query := url.Values{}
	var out *MessageConversationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsMessagesCachedmediaOptions struct {
	PageSize   *int
	PageNumber *int
	Url        *string
}

// GetConversationsMessagesCachedmedia: Get a list of cached media items
func GetConversationsMessagesCachedmedia(
	ctx context.Context,
	c *client.Client,
	opts *GetConversationsMessagesCachedmediaOptions,
) (*CachedMediaItemEntityListing, error) {
	path := "/api/v2/conversations/messages/cachedmedia"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Url != nil {
			query.Set("url", *opts.Url)
		}
	}
	var out *CachedMediaItemEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessagesCachedmediaCachedMediaItemId: Get a cached media item
func GetConversationsMessagesCachedmediaCachedMediaItemId(
	ctx context.Context,
	c *client.Client,
	cachedMediaItemId string,
) (*CachedMediaItem, error) {
	path := "/api/v2/conversations/messages/cachedmedia/{cachedMediaItemId}"
	path = strings.ReplaceAll(path, "{"+"cachedMediaItemId"+"}", url.PathEscape(fmt.Sprint(cachedMediaItemId)))

	query := url.Values{}
	var out *CachedMediaItem
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessagingFacebookApp: Get Genesys Facebook App Id
func GetConversationsMessagingFacebookApp(
	ctx context.Context,
	c *client.Client,
) (*FacebookAppCredentials, error) {
	path := "/api/v2/conversations/messaging/facebook/app"

	query := url.Values{}
	var out *FacebookAppCredentials
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessagingFacebookPermissions: Get a list of Facebook Permissions
func GetConversationsMessagingFacebookPermissions(
	ctx context.Context,
	c *client.Client,
) (*FacebookPermissionEntityListing, error) {
	path := "/api/v2/conversations/messaging/facebook/permissions"

	query := url.Values{}
	var out *FacebookPermissionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessagingIdentityresolutionIntegrationsAppleIntegrationId: Get Apple messaging integration identity resolution settings
func GetConversationsMessagingIdentityresolutionIntegrationsAppleIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
) (*AppleIdentityResolutionConfig, error) {
	path := "/api/v2/conversations/messaging/identityresolution/integrations/apple/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *AppleIdentityResolutionConfig
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessagingIdentityresolutionIntegrationsFacebookIntegrationId: Get Facebook messaging integration identity resolution settings
func GetConversationsMessagingIdentityresolutionIntegrationsFacebookIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
) (*FacebookIdentityResolutionConfig, error) {
	path := "/api/v2/conversations/messaging/identityresolution/integrations/facebook/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *FacebookIdentityResolutionConfig
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessagingIdentityresolutionIntegrationsInstagramIntegrationId: Get an Instagram integration identity resolution settings
func GetConversationsMessagingIdentityresolutionIntegrationsInstagramIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
) (*InstagramIdentityResolutionConfig, error) {
	path := "/api/v2/conversations/messaging/identityresolution/integrations/instagram/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *InstagramIdentityResolutionConfig
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessagingIdentityresolutionIntegrationsOpenIntegrationId: Get an open messaging integration Identity Resolution settings
func GetConversationsMessagingIdentityresolutionIntegrationsOpenIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
) (*OpenMessagingIdentityResolutionConfig, error) {
	path := "/api/v2/conversations/messaging/identityresolution/integrations/open/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *OpenMessagingIdentityResolutionConfig
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessagingIdentityresolutionIntegrationsTwitterIntegrationId: Get X (Formally Twitter) messaging integration identity resolution settings
func GetConversationsMessagingIdentityresolutionIntegrationsTwitterIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
) (*TwitterIdentityResolutionConfig, error) {
	path := "/api/v2/conversations/messaging/identityresolution/integrations/twitter/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *TwitterIdentityResolutionConfig
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessagingIdentityresolutionIntegrationsWhatsappIntegrationId: Get a whatsApp integration Identity Resolution settings
func GetConversationsMessagingIdentityresolutionIntegrationsWhatsappIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
) (*WhatsAppIdentityResolutionConfig, error) {
	path := "/api/v2/conversations/messaging/identityresolution/integrations/whatsapp/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *WhatsAppIdentityResolutionConfig
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessagingIntegrationTwitterOauthSettings: Get twitter oauth settings to patch an integration
func GetConversationsMessagingIntegrationTwitterOauthSettings(
	ctx context.Context,
	c *client.Client,
	integrationId string,
) (*TwitterOAuthSettings, error) {
	path := "/api/v2/conversations/messaging/integrations/{integrationId}/twitter/oauth/settings"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *TwitterOAuthSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsMessagingIntegrationsOptions struct {
	PageSize           *int
	PageNumber         *int
	Expand             []string
	SupportedContentId *string
	MessagingSettingId *string
}

// GetConversationsMessagingIntegrations: Get a list of Integrations
func GetConversationsMessagingIntegrations(
	ctx context.Context,
	c *client.Client,
	opts *GetConversationsMessagingIntegrationsOptions,
) (*MessagingIntegrationEntityListing, error) {
	path := "/api/v2/conversations/messaging/integrations"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		for _, v := range opts.Expand {
			if v != "" {
				query.Add("expand", v)
			}
		}
		if opts.SupportedContentId != nil {
			query.Set("supportedContent.id", *opts.SupportedContentId)
		}
		if opts.MessagingSettingId != nil {
			query.Set("messagingSetting.id", *opts.MessagingSettingId)
		}
	}
	var out *MessagingIntegrationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsMessagingIntegrationsAppleOptions struct {
	PageSize           *int
	PageNumber         *int
	Expand             *string
	SupportedContentId *string
	MessagingSettingId *string
}

// GetConversationsMessagingIntegrationsApple: Get a list of Apple Integrations
func GetConversationsMessagingIntegrationsApple(
	ctx context.Context,
	c *client.Client,
	opts *GetConversationsMessagingIntegrationsAppleOptions,
) (*AppleIntegrationEntityListing, error) {
	path := "/api/v2/conversations/messaging/integrations/apple"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.SupportedContentId != nil {
			query.Set("supportedContent.id", *opts.SupportedContentId)
		}
		if opts.MessagingSettingId != nil {
			query.Set("messagingSetting.id", *opts.MessagingSettingId)
		}
	}
	var out *AppleIntegrationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsMessagingIntegrationsAppleIntegrationIdOptions struct {
	Expand *string
}

// GetConversationsMessagingIntegrationsAppleIntegrationId: Get an Apple messaging integration
func GetConversationsMessagingIntegrationsAppleIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	opts *GetConversationsMessagingIntegrationsAppleIntegrationIdOptions,
) (*AppleIntegration, error) {
	path := "/api/v2/conversations/messaging/integrations/apple/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *AppleIntegration
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsMessagingIntegrationsFacebookOptions struct {
	PageSize           *int
	PageNumber         *int
	Expand             *string
	SupportedContentId *string
	MessagingSettingId *string
}

// GetConversationsMessagingIntegrationsFacebook: Get a list of Facebook Integrations
func GetConversationsMessagingIntegrationsFacebook(
	ctx context.Context,
	c *client.Client,
	opts *GetConversationsMessagingIntegrationsFacebookOptions,
) (*FacebookIntegrationEntityListing, error) {
	path := "/api/v2/conversations/messaging/integrations/facebook"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.SupportedContentId != nil {
			query.Set("supportedContent.id", *opts.SupportedContentId)
		}
		if opts.MessagingSettingId != nil {
			query.Set("messagingSetting.id", *opts.MessagingSettingId)
		}
	}
	var out *FacebookIntegrationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsMessagingIntegrationsFacebookIntegrationIdOptions struct {
	Expand *string
}

// GetConversationsMessagingIntegrationsFacebookIntegrationId: Get a Facebook messaging integration
func GetConversationsMessagingIntegrationsFacebookIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	opts *GetConversationsMessagingIntegrationsFacebookIntegrationIdOptions,
) (*FacebookIntegration, error) {
	path := "/api/v2/conversations/messaging/integrations/facebook/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *FacebookIntegration
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsMessagingIntegrationsInstagramOptions struct {
	PageSize           *int
	PageNumber         *int
	Expand             *string
	SupportedContentId *string
	MessagingSettingId *string
}

// GetConversationsMessagingIntegrationsInstagram: Get a list of Instagram Integrations
func GetConversationsMessagingIntegrationsInstagram(
	ctx context.Context,
	c *client.Client,
	opts *GetConversationsMessagingIntegrationsInstagramOptions,
) (*InstagramIntegrationEntityListing, error) {
	path := "/api/v2/conversations/messaging/integrations/instagram"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.SupportedContentId != nil {
			query.Set("supportedContent.id", *opts.SupportedContentId)
		}
		if opts.MessagingSettingId != nil {
			query.Set("messagingSetting.id", *opts.MessagingSettingId)
		}
	}
	var out *InstagramIntegrationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsMessagingIntegrationsInstagramIntegrationIdOptions struct {
	Expand *string
}

// GetConversationsMessagingIntegrationsInstagramIntegrationId: Get Instagram messaging integration
func GetConversationsMessagingIntegrationsInstagramIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	opts *GetConversationsMessagingIntegrationsInstagramIntegrationIdOptions,
) (*InstagramIntegration, error) {
	path := "/api/v2/conversations/messaging/integrations/instagram/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *InstagramIntegration
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsMessagingIntegrationsOpenOptions struct {
	PageSize           *int
	PageNumber         *int
	Expand             *string
	SupportedContentId *string
	MessagingSettingId *string
}

// GetConversationsMessagingIntegrationsOpen: Get a list of Open messaging integrations
func GetConversationsMessagingIntegrationsOpen(
	ctx context.Context,
	c *client.Client,
	opts *GetConversationsMessagingIntegrationsOpenOptions,
) (*OpenIntegrationEntityListing, error) {
	path := "/api/v2/conversations/messaging/integrations/open"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.SupportedContentId != nil {
			query.Set("supportedContent.id", *opts.SupportedContentId)
		}
		if opts.MessagingSettingId != nil {
			query.Set("messagingSetting.id", *opts.MessagingSettingId)
		}
	}
	var out *OpenIntegrationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsMessagingIntegrationsOpenIntegrationIdOptions struct {
	Expand *string
}

// GetConversationsMessagingIntegrationsOpenIntegrationId: Get an Open messaging integration
func GetConversationsMessagingIntegrationsOpenIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	opts *GetConversationsMessagingIntegrationsOpenIntegrationIdOptions,
) (*OpenIntegration, error) {
	path := "/api/v2/conversations/messaging/integrations/open/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *OpenIntegration
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsMessagingIntegrationsTwitterOptions struct {
	PageSize           *int
	PageNumber         *int
	Expand             *string
	SupportedContentId *string
	MessagingSettingId *string
}

// GetConversationsMessagingIntegrationsTwitter: Get a list of Twitter Integrations
func GetConversationsMessagingIntegrationsTwitter(
	ctx context.Context,
	c *client.Client,
	opts *GetConversationsMessagingIntegrationsTwitterOptions,
) (*TwitterIntegrationEntityListing, error) {
	path := "/api/v2/conversations/messaging/integrations/twitter"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.SupportedContentId != nil {
			query.Set("supportedContent.id", *opts.SupportedContentId)
		}
		if opts.MessagingSettingId != nil {
			query.Set("messagingSetting.id", *opts.MessagingSettingId)
		}
	}
	var out *TwitterIntegrationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsMessagingIntegrationsTwitterIntegrationIdOptions struct {
	Expand *string
}

// GetConversationsMessagingIntegrationsTwitterIntegrationId: Get Twitter messaging integration
func GetConversationsMessagingIntegrationsTwitterIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	opts *GetConversationsMessagingIntegrationsTwitterIntegrationIdOptions,
) (*TwitterIntegration, error) {
	path := "/api/v2/conversations/messaging/integrations/twitter/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *TwitterIntegration
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessagingIntegrationsTwitterOauthSettings: Get twitter oauth settings
func GetConversationsMessagingIntegrationsTwitterOauthSettings(
	ctx context.Context,
	c *client.Client,
) (*TwitterSignupOAuthSettings, error) {
	path := "/api/v2/conversations/messaging/integrations/twitter/oauth/settings"

	query := url.Values{}
	var out *TwitterSignupOAuthSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsMessagingIntegrationsWhatsappOptions struct {
	PageSize           *int
	PageNumber         *int
	Expand             *string
	SupportedContentId *string
	MessagingSettingId *string
}

// GetConversationsMessagingIntegrationsWhatsapp: Get a list of WhatsApp Integrations
func GetConversationsMessagingIntegrationsWhatsapp(
	ctx context.Context,
	c *client.Client,
	opts *GetConversationsMessagingIntegrationsWhatsappOptions,
) (*WhatsAppIntegrationEntityListing, error) {
	path := "/api/v2/conversations/messaging/integrations/whatsapp"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
		if opts.SupportedContentId != nil {
			query.Set("supportedContent.id", *opts.SupportedContentId)
		}
		if opts.MessagingSettingId != nil {
			query.Set("messagingSetting.id", *opts.MessagingSettingId)
		}
	}
	var out *WhatsAppIntegrationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsMessagingIntegrationsWhatsappIntegrationIdOptions struct {
	Expand *string
}

// GetConversationsMessagingIntegrationsWhatsappIntegrationId: Get a WhatsApp messaging integration
func GetConversationsMessagingIntegrationsWhatsappIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	opts *GetConversationsMessagingIntegrationsWhatsappIntegrationIdOptions,
) (*WhatsAppIntegration, error) {
	path := "/api/v2/conversations/messaging/integrations/whatsapp/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	if opts != nil {
		if opts.Expand != nil {
			query.Set("expand", *opts.Expand)
		}
	}
	var out *WhatsAppIntegration
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsMessagingOauthAppleCallbackOptions struct {
	Error *string
}

// GetConversationsMessagingOauthAppleCallback: Call Authentication provider callback to validate state and code
func GetConversationsMessagingOauthAppleCallback(
	ctx context.Context,
	c *client.Client,
	code string,
	state string,
	opts *GetConversationsMessagingOauthAppleCallbackOptions,
) (*OAuthAppleAuthorizationResponse, error) {
	path := "/api/v2/conversations/messaging/oauth/apple/callback"

	query := url.Values{}
	if code != "" {
		query.Set("code", code)
	}
	if state != "" {
		query.Set("state", state)
	}
	if opts != nil {
		if opts.Error != nil {
			query.Set("error", *opts.Error)
		}
	}
	var out *OAuthAppleAuthorizationResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessagingSetting: Get a messaging setting
func GetConversationsMessagingSetting(
	ctx context.Context,
	c *client.Client,
	messageSettingId string,
) (*MessagingSetting, error) {
	path := "/api/v2/conversations/messaging/settings/{messageSettingId}"
	path = strings.ReplaceAll(path, "{"+"messageSettingId"+"}", url.PathEscape(fmt.Sprint(messageSettingId)))

	query := url.Values{}
	var out *MessagingSetting
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsMessagingSettingsOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetConversationsMessagingSettings: Get a list of messaging settings
func GetConversationsMessagingSettings(
	ctx context.Context,
	c *client.Client,
	opts *GetConversationsMessagingSettingsOptions,
) (*MessagingConfigListing, error) {
	path := "/api/v2/conversations/messaging/settings"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *MessagingConfigListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessagingSettingsDefault: Get the organization's default settings that will be used as the default when creating an integration.
func GetConversationsMessagingSettingsDefault(
	ctx context.Context,
	c *client.Client,
) (*MessagingSetting, error) {
	path := "/api/v2/conversations/messaging/settings/default"

	query := url.Values{}
	var out *MessagingSetting
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsMessagingSupportedcontentOptions struct {
	PageSize   *int
	PageNumber *int
}

// GetConversationsMessagingSupportedcontent: Get a list of Supported Content profiles
func GetConversationsMessagingSupportedcontent(
	ctx context.Context,
	c *client.Client,
	opts *GetConversationsMessagingSupportedcontentOptions,
) (*SupportedContentListing, error) {
	path := "/api/v2/conversations/messaging/supportedcontent"

	query := url.Values{}
	if opts != nil {
		if opts.PageSize != nil {
			query.Set("pageSize", fmt.Sprint(*opts.PageSize))
		}
		if opts.PageNumber != nil {
			query.Set("pageNumber", fmt.Sprint(*opts.PageNumber))
		}
	}
	var out *SupportedContentListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessagingSupportedcontentDefault: Get the organization's default supported content profile that will be used as the default when creating an integration.
func GetConversationsMessagingSupportedcontentDefault(
	ctx context.Context,
	c *client.Client,
) (*SupportedContent, error) {
	path := "/api/v2/conversations/messaging/supportedcontent/default"

	query := url.Values{}
	var out *SupportedContent
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessagingSupportedcontentSupportedContentId: Get a supported content profile
func GetConversationsMessagingSupportedcontentSupportedContentId(
	ctx context.Context,
	c *client.Client,
	supportedContentId string,
) (*SupportedContent, error) {
	path := "/api/v2/conversations/messaging/supportedcontent/{supportedContentId}"
	path = strings.ReplaceAll(path, "{"+"supportedContentId"+"}", url.PathEscape(fmt.Sprint(supportedContentId)))

	query := url.Values{}
	var out *SupportedContent
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsMessagingThreadingtimeline: Get conversation threading window timeline for each messaging type
func GetConversationsMessagingThreadingtimeline(
	ctx context.Context,
	c *client.Client,
) (*ConversationThreadingWindow, error) {
	path := "/api/v2/conversations/messaging/threadingtimeline"

	query := url.Values{}
	var out *ConversationThreadingWindow
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsScreenmonitor: Get screen monitoring conversation
func GetConversationsScreenmonitor(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) (*ScreenMonitoringConversation, error) {
	path := "/api/v2/conversations/screenmonitors/{conversationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *ScreenMonitoringConversation
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsScreenmonitors: Get active screen monitoring conversations for the logged in user
func GetConversationsScreenmonitors(
	ctx context.Context,
	c *client.Client,
) (*ScreenMonitoringConversationEntityListing, error) {
	path := "/api/v2/conversations/screenmonitors"

	query := url.Values{}
	var out *ScreenMonitoringConversationEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsScreenshareParticipantCommunicationWrapupOptions struct {
	Provisional *bool
}

// GetConversationsScreenshareParticipantCommunicationWrapup: Get the wrap-up for this conversation communication.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func GetConversationsScreenshareParticipantCommunicationWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	opts *GetConversationsScreenshareParticipantCommunicationWrapupOptions,
) (*AssignedWrapupCode, error) {
	path := "/api/v2/conversations/screenshares/{conversationId}/participants/{participantId}/communications/{communicationId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	if opts != nil {
		if opts.Provisional != nil {
			query.Set("provisional", fmt.Sprint(*opts.Provisional))
		}
	}
	var out *AssignedWrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsSettings: Get Settings
func GetConversationsSettings(
	ctx context.Context,
	c *client.Client,
) (*Settings, error) {
	path := "/api/v2/conversations/settings"

	query := url.Values{}
	var out *Settings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsSocialParticipantCommunicationWrapupOptions struct {
	Provisional *bool
}

// GetConversationsSocialParticipantCommunicationWrapup: Get the wrap-up for this conversation communication.
func GetConversationsSocialParticipantCommunicationWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	opts *GetConversationsSocialParticipantCommunicationWrapupOptions,
) (*AssignedWrapupCode, error) {
	path := "/api/v2/conversations/socials/{conversationId}/participants/{participantId}/communications/{communicationId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	if opts != nil {
		if opts.Provisional != nil {
			query.Set("provisional", fmt.Sprint(*opts.Provisional))
		}
	}
	var out *AssignedWrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetConversationsVideoParticipantCommunicationWrapupOptions struct {
	Provisional *bool
}

// GetConversationsVideoParticipantCommunicationWrapup: Get the wrap-up for this conversation communication.
func GetConversationsVideoParticipantCommunicationWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	opts *GetConversationsVideoParticipantCommunicationWrapupOptions,
) (*AssignedWrapupCode, error) {
	path := "/api/v2/conversations/videos/{conversationId}/participants/{participantId}/communications/{communicationId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	if opts != nil {
		if opts.Provisional != nil {
			query.Set("provisional", fmt.Sprint(*opts.Provisional))
		}
	}
	var out *AssignedWrapupCode
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetConversationsVideosMeeting: Gets a record for a given meetingId
func GetConversationsVideosMeeting(
	ctx context.Context,
	c *client.Client,
	meetingId string,
) (*MeetingIdRecord, error) {
	path := "/api/v2/conversations/videos/meetings/{meetingId}"
	path = strings.ReplaceAll(path, "{"+"meetingId"+"}", url.PathEscape(fmt.Sprint(meetingId)))

	query := url.Values{}
	var out *MeetingIdRecord
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationCustomattributes: Update a single custom attributes record by amending the data with only the provided fields.
func PatchConversationCustomattributes(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *CustomAttributesPatchRequest,
) error {
	path := "/api/v2/conversations/{conversationId}/customattributes"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchConversationCustomattributesBulk: Update a list of custom attributes record by amending the data with only the provided fields.
func PatchConversationCustomattributesBulk(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body []*CustomAttributesPatchRequest,
) (*CustomAttributesBulkUpdateResponseMap, error) {
	path := "/api/v2/conversations/{conversationId}/customattributes/bulk"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *CustomAttributesBulkUpdateResponseMap
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationParticipant: Update a participant.
func PatchConversationParticipant(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *MediaParticipantRequest,
) error {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchConversationParticipantAttributes: Update the attributes on a conversation participant.
func PatchConversationParticipantAttributes(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *ParticipantAttributes,
) error {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}/attributes"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchConversationRecordingstate: Update a conversation by setting its recording state
func PatchConversationRecordingstate(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *SetRecordingState,
) error {
	path := "/api/v2/conversations/{conversationId}/recordingstate"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchConversationSecureattributes: Update the secure attributes on a conversation.
func PatchConversationSecureattributes(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *ConversationSecureAttributes,
) (string, error) {
	path := "/api/v2/conversations/{conversationId}/secureattributes"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationSuggestion: Update a suggestion.
func PatchConversationSuggestion(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	suggestionId string,
	body *SuggestionPatchRequest,
) (*Suggestion, error) {
	path := "/api/v2/conversations/{conversationId}/suggestions/{suggestionId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"suggestionId"+"}", url.PathEscape(fmt.Sprint(suggestionId)))

	query := url.Values{}
	var out *Suggestion
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationSummaryEngagements: Update agent's engagement for the summary.
func PatchConversationSummaryEngagements(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	summaryId string,
	body *EngagementRequest,
) error {
	path := "/api/v2/conversations/{conversationId}/summaries/{summaryId}/engagements"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"summaryId"+"}", url.PathEscape(fmt.Sprint(summaryId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchConversationSummaryFeedback: Update the feedback for the summary.
func PatchConversationSummaryFeedback(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	summaryId string,
	body *FeedbackUpdateRequest,
) error {
	path := "/api/v2/conversations/{conversationId}/summaries/{summaryId}/feedback"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"summaryId"+"}", url.PathEscape(fmt.Sprint(summaryId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchConversationUtilizationlabel: Update the utilization label on a conversation. When there is no value provided, the system default label is applied
func PatchConversationUtilizationlabel(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *ConversationUtilizationLabelUpdate,
) (string, error) {
	path := "/api/v2/conversations/{conversationId}/utilizationlabel"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsAftercallworkConversationIdParticipantCommunication: Update after-call work for this conversation communication.
func PatchConversationsAftercallworkConversationIdParticipantCommunication(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	body *AfterCallWorkUpdate,
) (*AfterCallWorkUpdate, error) {
	path := "/api/v2/conversations/aftercallwork/{conversationId}/participants/{participantId}/communications/{communicationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	var out *AfterCallWorkUpdate
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsCall: Update a conversation by setting its recording state, merging in other conversations to create a conference, or disconnecting all of the participants
func PatchConversationsCall(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *Conversation,
) (*Conversation, error) {
	path := "/api/v2/conversations/calls/{conversationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *Conversation
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsCallConference: Update a conversation by merging in other conversations to create a conference
func PatchConversationsCallConference(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *UpdateConferenceRequest,
) error {
	path := "/api/v2/conversations/calls/{conversationId}/conference"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchConversationsCallParticipant: Update conversation participant
func PatchConversationsCallParticipant(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *MediaParticipantRequest,
) error {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchConversationsCallParticipantAttributes: Update the attributes on a conversation participant.
func PatchConversationsCallParticipantAttributes(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *ParticipantAttributes,
) (*ParticipantAttributes, error) {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/attributes"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out *ParticipantAttributes
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsCallParticipantCommunication: Update conversation participant's communication by disconnecting it. This endpoint does not update wrapup.
func PatchConversationsCallParticipantCommunication(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	body *MediaParticipantRequest,
) (*Empty, error) {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/communications/{communicationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsCallParticipantCommunicationPostflowaction: Set mandatory post call actions.  If both values are null or blank error will occur.
func PatchConversationsCallParticipantCommunicationPostflowaction(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	body *MandatoryPostCallActionInput,
) error {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/communications/{communicationId}/postflowaction"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchConversationsCallParticipantConsult: Change who can speak
func PatchConversationsCallParticipantConsult(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *ConsultTransferUpdate,
) (*ConsultTransferResponse, error) {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/consult"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out *ConsultTransferResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsCallParticipantUserUserId: Update conversation participant on behalf of a user
func PatchConversationsCallParticipantUserUserId(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	userId string,
	body *MediaParticipantRequest,
) error {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/user/{userId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchConversationsCallback: Update a conversation by disconnecting all of the participants
func PatchConversationsCallback(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *Conversation,
) (*Conversation, error) {
	path := "/api/v2/conversations/callbacks/{conversationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *Conversation
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsCallbackParticipant: Update conversation participant
func PatchConversationsCallbackParticipant(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *MediaParticipantRequest,
) error {
	path := "/api/v2/conversations/callbacks/{conversationId}/participants/{participantId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchConversationsCallbackParticipantAttributes: Update the attributes on a conversation participant.
func PatchConversationsCallbackParticipantAttributes(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *ParticipantAttributes,
) (*ParticipantAttributes, error) {
	path := "/api/v2/conversations/callbacks/{conversationId}/participants/{participantId}/attributes"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out *ParticipantAttributes
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsCallbackParticipantCommunication: Update conversation participant's communication by disconnecting it.
func PatchConversationsCallbackParticipantCommunication(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	body *MediaParticipantRequest,
) (*Empty, error) {
	path := "/api/v2/conversations/callbacks/{conversationId}/participants/{participantId}/communications/{communicationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsCallbacks: Update a scheduled callback
func PatchConversationsCallbacks(
	ctx context.Context,
	c *client.Client,
	body *PatchCallbackRequest,
) (*PatchCallbackResponse, error) {
	path := "/api/v2/conversations/callbacks"

	query := url.Values{}
	var out *PatchCallbackResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsCobrowsesession: Update a conversation by disconnecting all of the participants
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PatchConversationsCobrowsesession(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *Conversation,
) (*Conversation, error) {
	path := "/api/v2/conversations/cobrowsesessions/{conversationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *Conversation
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsCobrowsesessionParticipant: Update conversation participant
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PatchConversationsCobrowsesessionParticipant(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *MediaParticipantRequest,
) error {
	path := "/api/v2/conversations/cobrowsesessions/{conversationId}/participants/{participantId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchConversationsCobrowsesessionParticipantAttributes: Update the attributes on a conversation participant.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PatchConversationsCobrowsesessionParticipantAttributes(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *ParticipantAttributes,
) (*ParticipantAttributes, error) {
	path := "/api/v2/conversations/cobrowsesessions/{conversationId}/participants/{participantId}/attributes"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out *ParticipantAttributes
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsCobrowsesessionParticipantCommunication: Update conversation participant's communication by disconnecting it.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PatchConversationsCobrowsesessionParticipantCommunication(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	body *MediaParticipantRequest,
) (*Empty, error) {
	path := "/api/v2/conversations/cobrowsesessions/{conversationId}/participants/{participantId}/communications/{communicationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsEmail: Update a conversation by disconnecting all of the participants
func PatchConversationsEmail(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *Conversation,
) (*Conversation, error) {
	path := "/api/v2/conversations/emails/{conversationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *Conversation
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsEmailDraft: Update email draft headers or include message history
func PatchConversationsEmailDraft(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *PatchDraftRequest,
) (*EmailMessage, error) {
	path := "/api/v2/conversations/emails/{conversationId}/draft"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *EmailMessage
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PatchConversationsEmailMessagesDraftOptions struct {
	AutoFill *bool
	Discard  *bool
}

// PatchConversationsEmailMessagesDraft: Reset conversation draft to its initial state and/or auto-fill draft content
func PatchConversationsEmailMessagesDraft(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *DraftManipulationRequest,
	opts *PatchConversationsEmailMessagesDraftOptions,
) (*EmailMessage, error) {
	path := "/api/v2/conversations/emails/{conversationId}/messages/draft"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	if opts != nil {
		if opts.AutoFill != nil {
			query.Set("autoFill", fmt.Sprint(*opts.AutoFill))
		}
		if opts.Discard != nil {
			query.Set("discard", fmt.Sprint(*opts.Discard))
		}
	}
	var out *EmailMessage
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsEmailParticipant: Update conversation participant
func PatchConversationsEmailParticipant(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *MediaParticipantRequest,
) error {
	path := "/api/v2/conversations/emails/{conversationId}/participants/{participantId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchConversationsEmailParticipantAttributes: Update the attributes on a conversation participant.
func PatchConversationsEmailParticipantAttributes(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *ParticipantAttributes,
) (*ParticipantAttributes, error) {
	path := "/api/v2/conversations/emails/{conversationId}/participants/{participantId}/attributes"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out *ParticipantAttributes
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsEmailParticipantCommunication: Update conversation participant's communication by disconnecting it. This endpoint does not update wrapup.
func PatchConversationsEmailParticipantCommunication(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	body *MediaParticipantRequest,
) (*Empty, error) {
	path := "/api/v2/conversations/emails/{conversationId}/participants/{participantId}/communications/{communicationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsEmailParticipantParkingstate: Update conversation by setting its parking state
func PatchConversationsEmailParticipantParkingstate(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *ParkingStateRequest,
) error {
	path := "/api/v2/conversations/emails/{conversationId}/participants/{participantId}/parkingstate"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchConversationsMessage: Update a conversation by disconnecting all of the participants
func PatchConversationsMessage(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *Conversation,
) (*Conversation, error) {
	path := "/api/v2/conversations/messages/{conversationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *Conversation
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsMessageParticipant: Update conversation participant
func PatchConversationsMessageParticipant(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *MediaParticipantRequest,
) error {
	path := "/api/v2/conversations/messages/{conversationId}/participants/{participantId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchConversationsMessageParticipantAttributes: Update the attributes on a conversation participant.
func PatchConversationsMessageParticipantAttributes(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *ParticipantAttributes,
) (*ParticipantAttributes, error) {
	path := "/api/v2/conversations/messages/{conversationId}/participants/{participantId}/attributes"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out *ParticipantAttributes
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsMessageParticipantCommunication: Update conversation participant's communication by disconnecting it. This endpoint does not update wrapup.
func PatchConversationsMessageParticipantCommunication(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	body *MediaParticipantRequest,
) (*Empty, error) {
	path := "/api/v2/conversations/messages/{conversationId}/participants/{participantId}/communications/{communicationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsMessageParticipantParkingstate: Update conversation by setting its parking state
func PatchConversationsMessageParticipantParkingstate(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *ParkingStateRequest,
) error {
	path := "/api/v2/conversations/messages/{conversationId}/participants/{participantId}/parkingstate"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchConversationsMessagingIntegrationsAppleIntegrationId: Update an Apple messaging integration
func PatchConversationsMessagingIntegrationsAppleIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *AppleIntegrationUpdateRequest,
) (*AppleIntegration, error) {
	path := "/api/v2/conversations/messaging/integrations/apple/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *AppleIntegration
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsMessagingIntegrationsFacebookIntegrationId: Update Facebook messaging integration
func PatchConversationsMessagingIntegrationsFacebookIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *FacebookIntegrationUpdateRequest,
) (*FacebookIntegration, error) {
	path := "/api/v2/conversations/messaging/integrations/facebook/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *FacebookIntegration
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsMessagingIntegrationsInstagramIntegrationId: Update Instagram messaging integration
func PatchConversationsMessagingIntegrationsInstagramIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *InstagramIntegrationUpdateRequest,
) (*InstagramIntegration, error) {
	path := "/api/v2/conversations/messaging/integrations/instagram/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *InstagramIntegration
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsMessagingIntegrationsOpenIntegrationId: Update an Open messaging integration
func PatchConversationsMessagingIntegrationsOpenIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *OpenIntegrationUpdateRequest,
) (*OpenIntegration, error) {
	path := "/api/v2/conversations/messaging/integrations/open/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *OpenIntegration
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsMessagingIntegrationsTwitterIntegrationId: Update a Twitter messaging integration
func PatchConversationsMessagingIntegrationsTwitterIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *TwitterIntegrationUpdateRequest,
) (*TwitterIntegration, error) {
	path := "/api/v2/conversations/messaging/integrations/twitter/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *TwitterIntegration
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsMessagingIntegrationsWhatsappEmbeddedsignupIntegrationId: Activate a WhatsApp messaging integration created using the WhatsApp embedded signup flow
func PatchConversationsMessagingIntegrationsWhatsappEmbeddedsignupIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *WhatsAppEmbeddedSignupIntegrationActivationRequest,
) (*WhatsAppIntegration, error) {
	path := "/api/v2/conversations/messaging/integrations/whatsapp/embeddedsignup/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *WhatsAppIntegration
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsMessagingIntegrationsWhatsappIntegrationId: Update a WhatsApp messaging integration
func PatchConversationsMessagingIntegrationsWhatsappIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *WhatsAppIntegrationUpdateRequest,
) (*WhatsAppIntegration, error) {
	path := "/api/v2/conversations/messaging/integrations/whatsapp/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *WhatsAppIntegration
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsMessagingSetting: Update a messaging setting
func PatchConversationsMessagingSetting(
	ctx context.Context,
	c *client.Client,
	messageSettingId string,
	body *MessagingSettingPatchRequest,
) (*MessagingSetting, error) {
	path := "/api/v2/conversations/messaging/settings/{messageSettingId}"
	path = strings.ReplaceAll(path, "{"+"messageSettingId"+"}", url.PathEscape(fmt.Sprint(messageSettingId)))

	query := url.Values{}
	var out *MessagingSetting
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsMessagingSupportedcontentSupportedContentId: Update a supported content profile
func PatchConversationsMessagingSupportedcontentSupportedContentId(
	ctx context.Context,
	c *client.Client,
	supportedContentId string,
	body *SupportedContent,
) (*SupportedContent, error) {
	path := "/api/v2/conversations/messaging/supportedcontent/{supportedContentId}"
	path = strings.ReplaceAll(path, "{"+"supportedContentId"+"}", url.PathEscape(fmt.Sprint(supportedContentId)))

	query := url.Values{}
	var out *SupportedContent
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchConversationsSettings: Update Settings
func PatchConversationsSettings(
	ctx context.Context,
	c *client.Client,
	body *Settings,
) error {
	path := "/api/v2/conversations/settings"

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PostConversationAssign: Attempts to manually assign a specified conversation to a specified user.  Ignores bullseye ring, PAR score, skills, and languages.
func PostConversationAssign(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *ConversationUser,
) (string, error) {
	path := "/api/v2/conversations/{conversationId}/assign"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationBarge: Barge a conversation creating a barged in conference of connected participants.
func PostConversationBarge(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) error {
	path := "/api/v2/conversations/{conversationId}/barge"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, nil, nil)
}

// PostConversationCobrowse: Creates a cobrowse session. Requires "conversation:cobrowse:add" (for web messaging) or "conversation:cobrowsevoice:add" permission.
func PostConversationCobrowse(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) (*CobrowseWebMessagingSession, error) {
	path := "/api/v2/conversations/{conversationId}/cobrowse"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *CobrowseWebMessagingSession
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationCommunicationAgentchecklist: Agent Checklist activation API
func PostConversationCommunicationAgentchecklist(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	communicationId string,
	agentChecklistId string,
	body *ChecklistActivationPayload,
) (*AgentChecklistResponse, error) {
	path := "/api/v2/conversations/{conversationId}/communications/{communicationId}/agentchecklists/{agentChecklistId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))
	path = strings.ReplaceAll(path, "{"+"agentChecklistId"+"}", url.PathEscape(fmt.Sprint(agentChecklistId)))

	query := url.Values{}
	var out *AgentChecklistResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationCommunicationAgentchecklistAgentaction: API invoked to capture an agent action.
func PostConversationCommunicationAgentchecklistAgentaction(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	communicationId string,
	agentChecklistId string,
	body *AgentActionPayload,
) (*AgentChecklistResponse, error) {
	path := "/api/v2/conversations/{conversationId}/communications/{communicationId}/agentchecklists/{agentChecklistId}/agentaction"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))
	path = strings.ReplaceAll(path, "{"+"agentChecklistId"+"}", url.PathEscape(fmt.Sprint(agentChecklistId)))

	query := url.Values{}
	var out *AgentChecklistResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationCommunicationAgentchecklistJobs: Create inference job
func PostConversationCommunicationAgentchecklistJobs(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	communicationId string,
	agentChecklistId string,
	body *ChecklistInferenceJobPayload,
) (*ChecklistInferenceJobCreationResponse, error) {
	path := "/api/v2/conversations/{conversationId}/communications/{communicationId}/agentchecklists/{agentChecklistId}/jobs"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))
	path = strings.ReplaceAll(path, "{"+"agentChecklistId"+"}", url.PathEscape(fmt.Sprint(agentChecklistId)))

	query := url.Values{}
	var out *ChecklistInferenceJobCreationResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationCommunicationAgentchecklistsFinalize: API invoked to finalize agent checklist evaluation.
func PostConversationCommunicationAgentchecklistsFinalize(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	communicationId string,
	body *ChecklistFinalizePayload,
) (*AgentChecklistResponseList, error) {
	path := "/api/v2/conversations/{conversationId}/communications/{communicationId}/agentchecklists/finalize"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	var out *AgentChecklistResponseList
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationCommunicationInternalmessages: Send internal message
func PostConversationCommunicationInternalmessages(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	communicationId string,
	body *InternalMessageRequest,
) (*InternalMessageData, error) {
	path := "/api/v2/conversations/{conversationId}/communications/{communicationId}/internalmessages"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	var out *InternalMessageData
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationDisconnect: Performs a full conversation teardown. Issues disconnect requests for any connected media. Applies a system wrap-up code to any participants that are pending wrap-up. This is not intended to be the normal way of ending interactions but is available in the event of problems with the application to allow a resynchronization of state across all components. It is recommended that users submit a support case if they are relying on this endpoint systematically as there is likely something that needs investigation.
func PostConversationDisconnect(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) (string, error) {
	path := "/api/v2/conversations/{conversationId}/disconnect"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationParticipantCallbacks: Create a new callback for the specified participant on the conversation.
func PostConversationParticipantCallbacks(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *CreateCallbackOnConversationCommand,
) error {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}/callbacks"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationParticipantDigits: Sends DTMF to the participant
func PostConversationParticipantDigits(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *Digits,
) error {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}/digits"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationParticipantInternalmessagesUsersCommunications: Setup internal message communication with user
func PostConversationParticipantInternalmessagesUsersCommunications(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *MessagingConferWithUserRequest,
) (*MessagingConferResponse, error) {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}/internalmessages/users/communications"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out *MessagingConferResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationParticipantReplace: Replace this participant (Deprecated)
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostConversationParticipantReplace(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *TransferRequest,
) error {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}/replace"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationParticipantReplaceAgent: Replace this participant with the specified agent
func PostConversationParticipantReplaceAgent(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *TransferToAgentRequest,
) error {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}/replace/agent"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationParticipantReplaceContactExternal: Replace this participant with the an external contact
func PostConversationParticipantReplaceContactExternal(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *TransferToExternalContactRequest,
) error {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}/replace/contact/external"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationParticipantReplaceExternal: Replace this participant with the an external contact (Deprecated)
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostConversationParticipantReplaceExternal(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *TransferToExternalRequest,
) error {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}/replace/external"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationParticipantReplaceQueue: Replace this participant with the specified queue
func PostConversationParticipantReplaceQueue(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *TransferToQueueRequest,
) error {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}/replace/queue"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationParticipantSecureivrsessions: Create secure IVR session. Only a participant in the conversation can invoke a secure IVR.
func PostConversationParticipantSecureivrsessions(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *CreateSecureSession,
) (*SecureSession, error) {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}/secureivrsessions"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out *SecureSession
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationParticipantTransfer: Replace this participant by another one using the address of the destination.
func PostConversationParticipantTransfer(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *TransferToAddressRequest,
) error {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}/transfer"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationSuggestionEngagement: Save an engagement on the suggestion.
func PostConversationSuggestionEngagement(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	suggestionId string,
	body *SuggestionEngagement,
) (*SuggestionEngagement, error) {
	path := "/api/v2/conversations/{conversationId}/suggestions/{suggestionId}/engagement"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"suggestionId"+"}", url.PathEscape(fmt.Sprint(suggestionId)))

	query := url.Values{}
	var out *SuggestionEngagement
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationSuggestionsFeedback: Suggestion feedback.
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostConversationSuggestionsFeedback(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *Feedback,
) error {
	path := "/api/v2/conversations/{conversationId}/suggestions/feedback"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationSummaryFeedback: Submit feedback for the summary.
func PostConversationSummaryFeedback(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	summaryId string,
	body *FeedbackAddRequest,
) error {
	path := "/api/v2/conversations/{conversationId}/summaries/{summaryId}/feedback"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"summaryId"+"}", url.PathEscape(fmt.Sprint(summaryId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationsCall: Place a new call as part of a callback conversation.
func PostConversationsCall(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *CallCommand,
) (*Conversation, error) {
	path := "/api/v2/conversations/calls/{conversationId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *Conversation
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsCallParticipantBarge: Barge a given participant's call creating a barged in conference of connected participants.
func PostConversationsCallParticipantBarge(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
) error {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/barge"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, nil, nil)
}

// PostConversationsCallParticipantCoach: Listen in on the conversation from the point of view of a given participant while speaking to just the given participant.
func PostConversationsCallParticipantCoach(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
) error {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/coach"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, nil, nil)
}

// PostConversationsCallParticipantCommunicationSummaries: Request an on-demand summary for a call communication.
func PostConversationsCallParticipantCommunicationSummaries(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	body *OnDemandConversationSummaryRequest,
) (*OnDemandSummaryAcceptedResponse, error) {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/communications/{communicationId}/summaries"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	var out *OnDemandSummaryAcceptedResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsCallParticipantCommunicationWrapup: Apply wrap-up for this conversation communication
func PostConversationsCallParticipantCommunicationWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	body *WrapupInput,
) error {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/communications/{communicationId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationsCallParticipantConsult: Initiate and update consult transfer (Deprecated)
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostConversationsCallParticipantConsult(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *ConsultTransfer,
) (*ConsultTransferResponse, error) {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/consult"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out *ConsultTransferResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsCallParticipantConsultAgent: Initiate a consult transfer to an agent
func PostConversationsCallParticipantConsultAgent(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *ConsultTransferToAgent,
) (*ConsultTransferResponse, error) {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/consult/agent"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out *ConsultTransferResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsCallParticipantConsultContactExternal: Initiate a consult transfer to an external contact
func PostConversationsCallParticipantConsultContactExternal(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *ConsultTransferToExternalContact,
) (*ConsultTransferResponse, error) {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/consult/contact/external"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out *ConsultTransferResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsCallParticipantConsultExternal: Initiate a consult transfer to an external contact (Deprecated)
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostConversationsCallParticipantConsultExternal(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *ConsultTransferToExternal,
) (*ConsultTransferResponse, error) {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/consult/external"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out *ConsultTransferResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsCallParticipantConsultQueue: Initiate a consult transfer to a queue
func PostConversationsCallParticipantConsultQueue(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *ConsultTransferToQueue,
) (*ConsultTransferResponse, error) {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/consult/queue"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out *ConsultTransferResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsCallParticipantMonitor: Listen in on the conversation from the point of view of a given participant.
func PostConversationsCallParticipantMonitor(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
) error {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/monitor"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, nil, nil)
}

// PostConversationsCallParticipantReplace: Replace this participant with the specified user and/or address
func PostConversationsCallParticipantReplace(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *TransferRequest,
) error {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/replace"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationsCallParticipantSnippetRecord: Start/stop the snippet recording for a participant
func PostConversationsCallParticipantSnippetRecord(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *SnippetRecordingRequest,
) (string, error) {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/snippet/record"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsCallParticipantVoiceConsult: Initiate voice consult transfer
func PostConversationsCallParticipantVoiceConsult(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *ConsultTransferToAddress,
) (*ConsultTransferResponse, error) {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/voice/consult"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out *ConsultTransferResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsCallParticipants: Add participants to a conversation
func PostConversationsCallParticipants(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *Conversation,
) (*Conversation, error) {
	path := "/api/v2/conversations/calls/{conversationId}/participants"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *Conversation
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsCallParticipantsUserUserId: Add participants to a conversation on behalf of a user
func PostConversationsCallParticipantsUserUserId(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	userId string,
	body *Conversation,
) (*Conversation, error) {
	path := "/api/v2/conversations/calls/{conversationId}/participants/user/{userId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *Conversation
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsCallbackParticipantCommunicationWrapup: Apply wrap-up for this conversation communication
func PostConversationsCallbackParticipantCommunicationWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	body *WrapupInput,
) error {
	path := "/api/v2/conversations/callbacks/{conversationId}/participants/{participantId}/communications/{communicationId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationsCallbackParticipantReplace: Replace this participant with the specified user and/or address
func PostConversationsCallbackParticipantReplace(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *TransferRequest,
) error {
	path := "/api/v2/conversations/callbacks/{conversationId}/participants/{participantId}/replace"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationsCallbacks: Create a Callback
func PostConversationsCallbacks(
	ctx context.Context,
	c *client.Client,
	body *CreateCallbackCommand,
) (*CreateCallbackResponse, error) {
	path := "/api/v2/conversations/callbacks"

	query := url.Values{}
	var out *CreateCallbackResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsCallbacksBulkDisconnect: Disconnect multiple scheduled callbacks
func PostConversationsCallbacksBulkDisconnect(
	ctx context.Context,
	c *client.Client,
	body *BulkCallbackDisconnectRequest,
) error {
	path := "/api/v2/conversations/callbacks/bulk/disconnect"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationsCallbacksBulkUpdate: Update multiple scheduled callbacks
func PostConversationsCallbacksBulkUpdate(
	ctx context.Context,
	c *client.Client,
	body *BulkCallbackPatchRequest,
) (*BulkCallbackPatchResponse, error) {
	path := "/api/v2/conversations/callbacks/bulk/update"

	query := url.Values{}
	var out *BulkCallbackPatchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsCalls: Create a call conversation
func PostConversationsCalls(
	ctx context.Context,
	c *client.Client,
	body *CreateCallRequest,
) (*CreateCallResponse, error) {
	path := "/api/v2/conversations/calls"

	query := url.Values{}
	var out *CreateCallResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsCallsUserUserId: Create a call conversation on behalf of a user
func PostConversationsCallsUserUserId(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *CreateCallRequest,
) (*CreateCallResponse, error) {
	path := "/api/v2/conversations/calls/user/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *CreateCallResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsCobrowsesessionParticipantCommunicationWrapup: Apply wrap-up for this conversation communication
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostConversationsCobrowsesessionParticipantCommunicationWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	body *WrapupInput,
) error {
	path := "/api/v2/conversations/cobrowsesessions/{conversationId}/participants/{participantId}/communications/{communicationId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationsCobrowsesessionParticipantReplace: Replace this participant with the specified user and/or address
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostConversationsCobrowsesessionParticipantReplace(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *TransferRequest,
) error {
	path := "/api/v2/conversations/cobrowsesessions/{conversationId}/participants/{participantId}/replace"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationsCustomattributesSchemas: Create a schema
func PostConversationsCustomattributesSchemas(
	ctx context.Context,
	c *client.Client,
	body *ConversationJsonSchemaRequest,
) (*ConversationDataSchema, error) {
	path := "/api/v2/conversations/customattributes/schemas"

	query := url.Values{}
	var out *ConversationDataSchema
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsCustomattributesSearch: Search resources.
func PostConversationsCustomattributesSearch(
	ctx context.Context,
	c *client.Client,
	body *ConversationCustomAttributesSearchRequest,
) (*JsonSearchResponse, error) {
	path := "/api/v2/conversations/customattributes/search"

	query := url.Values{}
	var out *JsonSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsEmailDraft: Create and initialize an email draft
func PostConversationsEmailDraft(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *CreateDraftRequest,
) (*EmailMessage, error) {
	path := "/api/v2/conversations/emails/{conversationId}/draft"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *EmailMessage
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsEmailInboundmessages: Send an email to an external conversation. An external conversation is one where the provider is not PureCloud based. This endpoint allows the sender of the external email to reply or send a new message to the existing conversation. The new message will be treated as part of the existing conversation and chained to it.
func PostConversationsEmailInboundmessages(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *InboundMessageRequest,
) (*EmailConversation, error) {
	path := "/api/v2/conversations/emails/{conversationId}/inboundmessages"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *EmailConversation
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsEmailMessages: Send an email reply
func PostConversationsEmailMessages(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *EmailMessage,
) (*EmailMessageReply, error) {
	path := "/api/v2/conversations/emails/{conversationId}/messages"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *EmailMessageReply
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsEmailMessagesDraftAttachmentsCopy: Copy attachments from an email message to the current draft.
func PostConversationsEmailMessagesDraftAttachmentsCopy(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *CopyAttachmentsRequest,
) (*EmailMessage, error) {
	path := "/api/v2/conversations/emails/{conversationId}/messages/draft/attachments/copy"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *EmailMessage
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsEmailMessagesDraftAttachmentsUploads: Create a URL to upload a message attachment file
func PostConversationsEmailMessagesDraftAttachmentsUploads(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *UploadAttachmentRequest,
) (*UploadAttachmentResponse, error) {
	path := "/api/v2/conversations/emails/{conversationId}/messages/draft/attachments/uploads"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *UploadAttachmentResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsEmailParticipantCommunicationWrapup: Apply wrap-up for this conversation communication
func PostConversationsEmailParticipantCommunicationWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	body *WrapupInput,
) error {
	path := "/api/v2/conversations/emails/{conversationId}/participants/{participantId}/communications/{communicationId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationsEmailParticipantReplace: Replace this participant with the specified user and/or address
func PostConversationsEmailParticipantReplace(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *TransferRequest,
) error {
	path := "/api/v2/conversations/emails/{conversationId}/participants/{participantId}/replace"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationsEmailReconnect: Reconnect the user to the most recently disconnected customer on a fully disconnected email conversation
func PostConversationsEmailReconnect(
	ctx context.Context,
	c *client.Client,
	conversationId string,
) error {
	path := "/api/v2/conversations/emails/{conversationId}/reconnect"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, nil, nil)
}

// PostConversationsEmailSummaries: Request an on-demand summary for an email conversation.
func PostConversationsEmailSummaries(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *OnDemandConversationSummaryRequest,
) (*OnDemandEmailSummaryAcceptedResponse, error) {
	path := "/api/v2/conversations/emails/{conversationId}/summaries"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *OnDemandEmailSummaryAcceptedResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsEmails: Create an email conversation
func PostConversationsEmails(
	ctx context.Context,
	c *client.Client,
	body *CreateEmailRequest,
) (*EmailConversation, error) {
	path := "/api/v2/conversations/emails"

	query := url.Values{}
	var out *EmailConversation
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsEmailsAgentless: Create an email conversation, per API
func PostConversationsEmailsAgentless(
	ctx context.Context,
	c *client.Client,
	body *AgentlessEmailSendRequestDto,
) (*AgentlessEmailSendResponseDto, error) {
	path := "/api/v2/conversations/emails/agentless"

	query := url.Values{}
	var out *AgentlessEmailSendResponseDto
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsFaxes: Create Fax Conversation
func PostConversationsFaxes(
	ctx context.Context,
	c *client.Client,
	body *FaxSendRequest,
) (*FaxSendResponse, error) {
	path := "/api/v2/conversations/faxes"

	query := url.Values{}
	var out *FaxSendResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsKeyconfigurations: Setup configurations for encryption key creation
func PostConversationsKeyconfigurations(
	ctx context.Context,
	c *client.Client,
	body *ConversationEncryptionConfiguration,
) (*ConversationEncryptionConfiguration, error) {
	path := "/api/v2/conversations/keyconfigurations"

	query := url.Values{}
	var out *ConversationEncryptionConfiguration
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsKeyconfigurationsValidate: Validate encryption key configurations without saving it
func PostConversationsKeyconfigurationsValidate(
	ctx context.Context,
	c *client.Client,
	body *ConversationEncryptionConfiguration,
) (*ConversationEncryptionConfiguration, error) {
	path := "/api/v2/conversations/keyconfigurations/validate"

	query := url.Values{}
	var out *ConversationEncryptionConfiguration
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsMessageCommunicationMessages: Send message
func PostConversationsMessageCommunicationMessages(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	communicationId string,
	body *AdditionalMessage,
) (*MessageData, error) {
	path := "/api/v2/conversations/messages/{conversationId}/communications/{communicationId}/messages"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	var out *MessageData
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsMessageCommunicationMessagesMediaUploads: Create a URL to upload a message media file
func PostConversationsMessageCommunicationMessagesMediaUploads(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	communicationId string,
	body *UploadMediaRequest,
) (*MessageMediaUploadData, error) {
	path := "/api/v2/conversations/messages/{conversationId}/communications/{communicationId}/messages/media/uploads"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	var out *MessageMediaUploadData
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsMessageCommunicationSocialmediaMessages: Send a social media message
func PostConversationsMessageCommunicationSocialmediaMessages(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	communicationId string,
	body *AdditionalSocialMediaMessage,
) (*SocialMediaMessageData, error) {
	path := "/api/v2/conversations/messages/{conversationId}/communications/{communicationId}/socialmedia/messages"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	var out *SocialMediaMessageData
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsMessageCommunicationTyping: Send message typing event
func PostConversationsMessageCommunicationTyping(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	communicationId string,
	body *MessageTypingEventRequest,
) error {
	path := "/api/v2/conversations/messages/{conversationId}/communications/{communicationId}/typing"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationsMessageInboundOpenEvent: Send an inbound Open Event Message
func PostConversationsMessageInboundOpenEvent(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *OpenInboundNormalizedEvent,
) (*OpenEventNormalizedMessage, error) {
	path := "/api/v2/conversations/messages/{integrationId}/inbound/open/event"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *OpenEventNormalizedMessage
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

type PostConversationsMessageInboundOpenMessageOptions struct {
	PrefetchConversationId *bool
}

// PostConversationsMessageInboundOpenMessage: Send inbound Open Message
func PostConversationsMessageInboundOpenMessage(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *OpenInboundNormalizedMessage,
	opts *PostConversationsMessageInboundOpenMessageOptions,
) (*OpenMessageNormalizedMessage, error) {
	path := "/api/v2/conversations/messages/{integrationId}/inbound/open/message"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	if opts != nil {
		if opts.PrefetchConversationId != nil {
			query.Set("prefetchConversationId", fmt.Sprint(*opts.PrefetchConversationId))
		}
	}
	var out *OpenMessageNormalizedMessage
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsMessageInboundOpenReceipt: Send an inbound Open Receipt Message
func PostConversationsMessageInboundOpenReceipt(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *OpenInboundNormalizedReceipt,
) (*OpenReceiptNormalizedMessage, error) {
	path := "/api/v2/conversations/messages/{integrationId}/inbound/open/receipt"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *OpenReceiptNormalizedMessage
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsMessageInboundOpenStructuredResponse: Send inbound Open Response
func PostConversationsMessageInboundOpenStructuredResponse(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *OpenInboundStructuredResponseMessage,
) (*OpenStructuredResponseNormalizedMessage, error) {
	path := "/api/v2/conversations/messages/{integrationId}/inbound/open/structured/response"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *OpenStructuredResponseNormalizedMessage
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsMessageMessagesBulk: Get messages in batch
func PostConversationsMessageMessagesBulk(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body []string,
) (*TextMessageListing, error) {
	path := "/api/v2/conversations/messages/{conversationId}/messages/bulk"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *TextMessageListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsMessageParticipantCommunicationSummaries: Request an on-demand summary for a message communication.
func PostConversationsMessageParticipantCommunicationSummaries(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	body *OnDemandConversationSummaryRequest,
) (*OnDemandSummaryAcceptedResponse, error) {
	path := "/api/v2/conversations/messages/{conversationId}/participants/{participantId}/communications/{communicationId}/summaries"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	var out *OnDemandSummaryAcceptedResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsMessageParticipantCommunicationWrapup: Apply wrap-up for this conversation communication
func PostConversationsMessageParticipantCommunicationWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	body *WrapupInput,
) error {
	path := "/api/v2/conversations/messages/{conversationId}/participants/{participantId}/communications/{communicationId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationsMessageParticipantMonitor: Listen in on the conversation from the point of view of a given participant.
func PostConversationsMessageParticipantMonitor(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
) error {
	path := "/api/v2/conversations/messages/{conversationId}/participants/{participantId}/monitor"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, nil, nil)
}

// PostConversationsMessageParticipantReplace: Replace this participant with the specified user and/or address
func PostConversationsMessageParticipantReplace(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	body *TransferRequest,
) error {
	path := "/api/v2/conversations/messages/{conversationId}/participants/{participantId}/replace"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationsMessageParticipantTakeover: The User performing this action will takeover the conversation from the participant specified.
func PostConversationsMessageParticipantTakeover(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
) error {
	path := "/api/v2/conversations/messages/{conversationId}/participants/{participantId}/takeover"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, nil, nil)
}

// PostConversationsMessages: Create an outbound messaging conversation.
func PostConversationsMessages(
	ctx context.Context,
	c *client.Client,
	body *CreateOutboundMessagingConversationRequest,
) (*CreateOutboundMessagingConversationResponse, error) {
	path := "/api/v2/conversations/messages"

	query := url.Values{}
	var out *CreateOutboundMessagingConversationResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsMessagesAgentless: Send an agentless outbound message
func PostConversationsMessagesAgentless(
	ctx context.Context,
	c *client.Client,
	body *SendAgentlessOutboundMessageRequest,
) (*SendAgentlessOutboundMessageResponse, error) {
	path := "/api/v2/conversations/messages/agentless"

	query := url.Values{}
	var out *SendAgentlessOutboundMessageResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsMessagesInboundOpen: Send an inbound Open Message
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostConversationsMessagesInboundOpen(
	ctx context.Context,
	c *client.Client,
	body *OpenNormalizedMessage,
) (*OpenNormalizedMessage, error) {
	path := "/api/v2/conversations/messages/inbound/open"

	query := url.Values{}
	var out *OpenNormalizedMessage
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsMessagingIntegrationsApple: Create Apple Integration
func PostConversationsMessagingIntegrationsApple(
	ctx context.Context,
	c *client.Client,
	body *AppleIntegrationRequest,
) (*AppleIntegration, error) {
	path := "/api/v2/conversations/messaging/integrations/apple"

	query := url.Values{}
	var out *AppleIntegration
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsMessagingIntegrationsFacebook: Create a Facebook Integration
func PostConversationsMessagingIntegrationsFacebook(
	ctx context.Context,
	c *client.Client,
	body *FacebookIntegrationRequest,
) (*FacebookIntegration, error) {
	path := "/api/v2/conversations/messaging/integrations/facebook"

	query := url.Values{}
	var out *FacebookIntegration
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsMessagingIntegrationsInstagram: Create Instagram Integration
func PostConversationsMessagingIntegrationsInstagram(
	ctx context.Context,
	c *client.Client,
	body *InstagramIntegrationRequest,
) (*InstagramIntegration, error) {
	path := "/api/v2/conversations/messaging/integrations/instagram"

	query := url.Values{}
	var out *InstagramIntegration
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsMessagingIntegrationsOpen: Create an Open messaging integration
func PostConversationsMessagingIntegrationsOpen(
	ctx context.Context,
	c *client.Client,
	body *OpenIntegrationRequest,
) (*OpenIntegration, error) {
	path := "/api/v2/conversations/messaging/integrations/open"

	query := url.Values{}
	var out *OpenIntegration
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsMessagingIntegrationsTwitter: Create Twitter Integration
func PostConversationsMessagingIntegrationsTwitter(
	ctx context.Context,
	c *client.Client,
	body *TwitterIntegrationRequest,
) (*TwitterIntegration, error) {
	path := "/api/v2/conversations/messaging/integrations/twitter"

	query := url.Values{}
	var out *TwitterIntegration
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsMessagingIntegrationsWhatsapp: [This API is deprecated. Use POST /api/v2/conversations/messaging/integrations/whatsapp/embeddedsignup instead] Create a WhatsApp Integration
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostConversationsMessagingIntegrationsWhatsapp(
	ctx context.Context,
	c *client.Client,
	body *WhatsAppIntegrationRequest,
) (*WhatsAppIntegration, error) {
	path := "/api/v2/conversations/messaging/integrations/whatsapp"

	query := url.Values{}
	var out *WhatsAppIntegration
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsMessagingIntegrationsWhatsappEmbeddedsignup: Create a WhatsApp Integration using the WhatsApp embedded signup flow
func PostConversationsMessagingIntegrationsWhatsappEmbeddedsignup(
	ctx context.Context,
	c *client.Client,
	body *WhatsAppEmbeddedSignupIntegrationRequest,
) (*WhatsAppIntegration, error) {
	path := "/api/v2/conversations/messaging/integrations/whatsapp/embeddedsignup"

	query := url.Values{}
	var out *WhatsAppIntegration
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsMessagingSettings: Create a messaging setting
func PostConversationsMessagingSettings(
	ctx context.Context,
	c *client.Client,
	body *MessagingSettingRequest,
) (*MessagingSetting, error) {
	path := "/api/v2/conversations/messaging/settings"

	query := url.Values{}
	var out *MessagingSetting
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsMessagingSupportedcontent: Create a Supported Content profile
func PostConversationsMessagingSupportedcontent(
	ctx context.Context,
	c *client.Client,
	body *SupportedContent,
) (*SupportedContent, error) {
	path := "/api/v2/conversations/messaging/supportedcontent"

	query := url.Values{}
	var out *SupportedContent
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsParticipantsAttributesSearch: Search conversations
func PostConversationsParticipantsAttributesSearch(
	ctx context.Context,
	c *client.Client,
	body *ConversationParticipantSearchRequest,
) (*JsonCursorSearchResponse, error) {
	path := "/api/v2/conversations/participants/attributes/search"

	query := url.Values{}
	var out *JsonCursorSearchResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationsScreenshareParticipantCommunicationWrapup: Apply wrap-up for this conversation communication
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PostConversationsScreenshareParticipantCommunicationWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	body *WrapupInput,
) error {
	path := "/api/v2/conversations/screenshares/{conversationId}/participants/{participantId}/communications/{communicationId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationsSocialParticipantCommunicationWrapup: Apply wrap-up for this conversation communication
func PostConversationsSocialParticipantCommunicationWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	body *WrapupInput,
) error {
	path := "/api/v2/conversations/socials/{conversationId}/participants/{participantId}/communications/{communicationId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationsVideoParticipantCommunicationWrapup: Apply wrap-up for this conversation communication
func PostConversationsVideoParticipantCommunicationWrapup(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	body *WrapupInput,
) error {
	path := "/api/v2/conversations/videos/{conversationId}/participants/{participantId}/communications/{communicationId}/wrapup"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostConversationsVideosMeetings: Generate a meetingId for a given conferenceId
func PostConversationsVideosMeetings(
	ctx context.Context,
	c *client.Client,
	body *GenerateMeetingIdRequest,
) (*MeetingIdRecord, error) {
	path := "/api/v2/conversations/videos/meetings"

	query := url.Values{}
	var out *MeetingIdRecord
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationAccessattributes: Set the access attributes on a conversation.
func PutConversationAccessattributes(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *ConversationAccessAttributesUpdate,
) (string, error) {
	path := "/api/v2/conversations/{conversationId}/accessattributes"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationCustomattributes: Create or update a single custom attributes record. Updating replaces all data with the provided fields.
func PutConversationCustomattributes(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *CustomAttributesUpdateRequest,
) (*CustomAttributesIdResponse, error) {
	path := "/api/v2/conversations/{conversationId}/customattributes"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *CustomAttributesIdResponse
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationCustomattributesBulk: Create or update a list of custom attributes records. Updating replaces all data with the provided fields.
func PutConversationCustomattributesBulk(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body []*CustomAttributesUpdateRequest,
) (*CustomAttributesBulkUpdateResponseMap, error) {
	path := "/api/v2/conversations/{conversationId}/customattributes/bulk"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *CustomAttributesBulkUpdateResponseMap
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationParticipantFlaggedreason: Set flagged reason on conversation participant to indicate bad conversation quality.
func PutConversationParticipantFlaggedreason(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
) error {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}/flaggedreason"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PUT", path, query, nil, nil)
}

// PutConversationSecureattributes: Set the secure attributes on a conversation.
func PutConversationSecureattributes(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *ConversationSecureAttributes,
) (string, error) {
	path := "/api/v2/conversations/{conversationId}/secureattributes"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationTags: Update the tags on a conversation.
func PutConversationTags(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *ConversationTagsUpdate,
) (string, error) {
	path := "/api/v2/conversations/{conversationId}/tags"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsCallParticipantCommunicationUuidata: Set uuiData to be sent on future commands.
func PutConversationsCallParticipantCommunicationUuidata(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	communicationId string,
	body *SetUuiDataRequest,
) (*Empty, error) {
	path := "/api/v2/conversations/calls/{conversationId}/participants/{participantId}/communications/{communicationId}/uuidata"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"communicationId"+"}", url.PathEscape(fmt.Sprint(communicationId)))

	query := url.Values{}
	var out *Empty
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsCallRecordingstate: Update a conversation by setting its recording state
func PutConversationsCallRecordingstate(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *SetRecordingState,
) (string, error) {
	path := "/api/v2/conversations/calls/{conversationId}/recordingstate"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsCallbackRecordingstate: Update a conversation by setting its recording state
func PutConversationsCallbackRecordingstate(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *SetRecordingState,
) (string, error) {
	path := "/api/v2/conversations/callbacks/{conversationId}/recordingstate"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsCobrowsesessionRecordingstate: Update a conversation by setting its recording state
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PutConversationsCobrowsesessionRecordingstate(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *SetRecordingState,
) (string, error) {
	path := "/api/v2/conversations/cobrowsesessions/{conversationId}/recordingstate"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsCustomattributesSchema: Update a schema
func PutConversationsCustomattributesSchema(
	ctx context.Context,
	c *client.Client,
	schemaId string,
	body *ConversationSchemaUpdateRequest,
) (*ConversationDataSchema, error) {
	path := "/api/v2/conversations/customattributes/schemas/{schemaId}"
	path = strings.ReplaceAll(path, "{"+"schemaId"+"}", url.PathEscape(fmt.Sprint(schemaId)))

	query := url.Values{}
	var out *ConversationDataSchema
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsEmailMessagesDraft: Update conversation draft reply
func PutConversationsEmailMessagesDraft(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *EmailMessage,
) (*EmailMessage, error) {
	path := "/api/v2/conversations/emails/{conversationId}/messages/draft"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out *EmailMessage
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsEmailRecordingstate: Update a conversation by setting its recording state
func PutConversationsEmailRecordingstate(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *SetRecordingState,
) (string, error) {
	path := "/api/v2/conversations/emails/{conversationId}/recordingstate"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsKeyconfiguration: Update the encryption key configurations
func PutConversationsKeyconfiguration(
	ctx context.Context,
	c *client.Client,
	keyconfigurationsId string,
	body *ConversationEncryptionConfiguration,
) (*ConversationEncryptionConfiguration, error) {
	path := "/api/v2/conversations/keyconfigurations/{keyconfigurationsId}"
	path = strings.ReplaceAll(path, "{"+"keyconfigurationsId"+"}", url.PathEscape(fmt.Sprint(keyconfigurationsId)))

	query := url.Values{}
	var out *ConversationEncryptionConfiguration
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsMessageRecordingstate: Update a conversation by setting its recording state
func PutConversationsMessageRecordingstate(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *SetRecordingState,
) (string, error) {
	path := "/api/v2/conversations/messages/{conversationId}/recordingstate"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsMessagingIdentityresolutionIntegrationsAppleIntegrationId: Create an identity resolution settings for a Apple messaging integration
func PutConversationsMessagingIdentityresolutionIntegrationsAppleIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *AppleIdentityResolutionConfig,
) (*AppleIdentityResolutionConfig, error) {
	path := "/api/v2/conversations/messaging/identityresolution/integrations/apple/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *AppleIdentityResolutionConfig
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsMessagingIdentityresolutionIntegrationsFacebookIntegrationId: Create an identity resolution settings for a Facebook messaging integration
func PutConversationsMessagingIdentityresolutionIntegrationsFacebookIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *FacebookIdentityResolutionConfig,
) (*FacebookIdentityResolutionConfig, error) {
	path := "/api/v2/conversations/messaging/identityresolution/integrations/facebook/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *FacebookIdentityResolutionConfig
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsMessagingIdentityresolutionIntegrationsInstagramIntegrationId: Create identity resolution settings for an Instagram messaging integration
func PutConversationsMessagingIdentityresolutionIntegrationsInstagramIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *InstagramIdentityResolutionConfig,
) (*InstagramIdentityResolutionConfig, error) {
	path := "/api/v2/conversations/messaging/identityresolution/integrations/instagram/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *InstagramIdentityResolutionConfig
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsMessagingIdentityresolutionIntegrationsOpenIntegrationId: Update an open messaging integration Identity Resolution settings
func PutConversationsMessagingIdentityresolutionIntegrationsOpenIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *OpenMessagingIdentityResolutionConfig,
) (*OpenMessagingIdentityResolutionConfig, error) {
	path := "/api/v2/conversations/messaging/identityresolution/integrations/open/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *OpenMessagingIdentityResolutionConfig
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsMessagingIdentityresolutionIntegrationsTwitterIntegrationId: Create an identity resolution settings for an X (Formally Twitter) messaging integration
func PutConversationsMessagingIdentityresolutionIntegrationsTwitterIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *TwitterIdentityResolutionConfig,
) (*TwitterIdentityResolutionConfig, error) {
	path := "/api/v2/conversations/messaging/identityresolution/integrations/twitter/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *TwitterIdentityResolutionConfig
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsMessagingIdentityresolutionIntegrationsWhatsappIntegrationId: Update a whatsApp integration Identity Resolution settings
func PutConversationsMessagingIdentityresolutionIntegrationsWhatsappIntegrationId(
	ctx context.Context,
	c *client.Client,
	integrationId string,
	body *WhatsAppIdentityResolutionConfig,
) (*WhatsAppIdentityResolutionConfig, error) {
	path := "/api/v2/conversations/messaging/identityresolution/integrations/whatsapp/{integrationId}"
	path = strings.ReplaceAll(path, "{"+"integrationId"+"}", url.PathEscape(fmt.Sprint(integrationId)))

	query := url.Values{}
	var out *WhatsAppIdentityResolutionConfig
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsMessagingSettingsDefault: Set the organization's default setting that may be applied to to integrations without settings
func PutConversationsMessagingSettingsDefault(
	ctx context.Context,
	c *client.Client,
	body *MessagingSettingDefaultRequest,
) (*MessagingSetting, error) {
	path := "/api/v2/conversations/messaging/settings/default"

	query := url.Values{}
	var out *MessagingSetting
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsMessagingSupportedcontentDefault: Set the organization's default supported content profile that may be assigned to an integration when it is created.
func PutConversationsMessagingSupportedcontentDefault(
	ctx context.Context,
	c *client.Client,
	body *SupportedContentReference,
) (*SupportedContent, error) {
	path := "/api/v2/conversations/messaging/supportedcontent/default"

	query := url.Values{}
	var out *SupportedContent
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsMessagingThreadingtimeline: Update conversation threading window timeline for each messaging type
func PutConversationsMessagingThreadingtimeline(
	ctx context.Context,
	c *client.Client,
	body *ConversationThreadingWindow,
) (*ConversationThreadingWindow, error) {
	path := "/api/v2/conversations/messaging/threadingtimeline"

	query := url.Values{}
	var out *ConversationThreadingWindow
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsScreenshareRecordingstate: Update a conversation by setting its recording state
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
func PutConversationsScreenshareRecordingstate(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *SetRecordingState,
) (string, error) {
	path := "/api/v2/conversations/screenshares/{conversationId}/recordingstate"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsSocialRecordingstate: Update a conversation by setting its recording state
func PutConversationsSocialRecordingstate(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *SetRecordingState,
) (string, error) {
	path := "/api/v2/conversations/socials/{conversationId}/recordingstate"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutConversationsVideoRecordingstate: Update a conversation by setting its recording state
func PutConversationsVideoRecordingstate(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	body *SetRecordingState,
) (string, error) {
	path := "/api/v2/conversations/videos/{conversationId}/recordingstate"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))

	query := url.Values{}
	var out string
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
