package screenmonitoring

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteConversationParticipantScreenmonitorsSession: Stop a conversation-level screen monitoring session.
func DeleteConversationParticipantScreenmonitorsSession(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	screenMonitoringId string,
) error {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}/screenmonitors/sessions/{screenMonitoringId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"screenMonitoringId"+"}", url.PathEscape(fmt.Sprint(screenMonitoringId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteUserScreenmonitorsSession: Stop an agent-level screen monitoring session.
func DeleteUserScreenmonitorsSession(
	ctx context.Context,
	c *client.Client,
	userId string,
	screenMonitoringId string,
) error {
	path := "/api/v2/users/{userId}/screenmonitors/sessions/{screenMonitoringId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"screenMonitoringId"+"}", url.PathEscape(fmt.Sprint(screenMonitoringId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetConversationParticipantScreenmonitorsSession: Get a conversation-level screen monitoring session object using the supplied screenMonitoringId.
func GetConversationParticipantScreenmonitorsSession(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
	screenMonitoringId string,
) (*ScreenMonitoringSession, error) {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}/screenmonitors/sessions/{screenMonitoringId}"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))
	path = strings.ReplaceAll(path, "{"+"screenMonitoringId"+"}", url.PathEscape(fmt.Sprint(screenMonitoringId)))

	query := url.Values{}
	var out *ScreenMonitoringSession
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScreenmonitorsSessionsDetails: Get the details of all screen monitoring sessions for the current organization.
func GetScreenmonitorsSessionsDetails(
	ctx context.Context,
	c *client.Client,
) (*ScreenMonitoringDetails, error) {
	path := "/api/v2/screenmonitors/sessions/details"

	query := url.Values{}
	var out *ScreenMonitoringDetails
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScreenmonitorsSettings: Get the Screen Monitor Settings for the Organization
func GetScreenmonitorsSettings(
	ctx context.Context,
	c *client.Client,
) (*ScreenMonitorSettings, error) {
	path := "/api/v2/screenmonitors/settings"

	query := url.Values{}
	var out *ScreenMonitorSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetScreenmonitorsUserSessions: Get all screen monitoring sessions for the supplied userId.
func GetScreenmonitorsUserSessions(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*ScreenMonitoringSessionEntityListing, error) {
	path := "/api/v2/screenmonitors/users/{userId}/sessions"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *ScreenMonitoringSessionEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetUserScreenmonitorsSession: Get an agent-level screen monitoring session object using the supplied screenMonitoringId.
func GetUserScreenmonitorsSession(
	ctx context.Context,
	c *client.Client,
	userId string,
	screenMonitoringId string,
) (*ScreenMonitoringSession, error) {
	path := "/api/v2/users/{userId}/screenmonitors/sessions/{screenMonitoringId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"screenMonitoringId"+"}", url.PathEscape(fmt.Sprint(screenMonitoringId)))

	query := url.Values{}
	var out *ScreenMonitoringSession
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostConversationParticipantScreenmonitorsSessions: Start a conversation-level screen monitoring session.
func PostConversationParticipantScreenmonitorsSessions(
	ctx context.Context,
	c *client.Client,
	conversationId string,
	participantId string,
) (*StartScreenMonitorResponseBody, error) {
	path := "/api/v2/conversations/{conversationId}/participants/{participantId}/screenmonitors/sessions"
	path = strings.ReplaceAll(path, "{"+"conversationId"+"}", url.PathEscape(fmt.Sprint(conversationId)))
	path = strings.ReplaceAll(path, "{"+"participantId"+"}", url.PathEscape(fmt.Sprint(participantId)))

	query := url.Values{}
	var out *StartScreenMonitorResponseBody
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostScreenmonitorsSessionsUsersDetails: Get screen monitor session details for one or more users.
func PostScreenmonitorsSessionsUsersDetails(
	ctx context.Context,
	c *client.Client,
	body []string,
) (*ScreenMonitoringUserDetailsEntityListing, error) {
	path := "/api/v2/screenmonitors/sessions/users/details"

	query := url.Values{}
	var out *ScreenMonitoringUserDetailsEntityListing
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostUserScreenmonitorsSessions: Start an agent-level screen monitoring session.
func PostUserScreenmonitorsSessions(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*StartScreenMonitorResponseBody, error) {
	path := "/api/v2/users/{userId}/screenmonitors/sessions"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *StartScreenMonitorResponseBody
	if err := c.DoJSON(ctx, "POST", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PutScreenmonitorsSettings: Update the Screen Monitor Settings for the Organization
func PutScreenmonitorsSettings(
	ctx context.Context,
	c *client.Client,
	body *ScreenMonitorSettings,
) error {
	path := "/api/v2/screenmonitors/settings"

	query := url.Values{}
	return c.DoJSON(ctx, "PUT", path, query, body, nil)
}
