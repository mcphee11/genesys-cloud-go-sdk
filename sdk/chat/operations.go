package chat

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/mcphee11/genesys-cloud-go-sdk/sdk/client"
)

// DeleteChatsRoomMessage calls the DELETE /api/v2/chats/rooms/{roomJid}/messages/{messageId} endpoint.
// Delete a message in a room
func DeleteChatsRoomMessage(
	ctx context.Context,
	c *client.Client,
	roomJid string,
	messageId string,
) error {
	path := "/api/v2/chats/rooms/{roomJid}/messages/{messageId}"
	path = strings.ReplaceAll(path, "{"+"roomJid"+"}", url.PathEscape(fmt.Sprint(roomJid)))
	path = strings.ReplaceAll(path, "{"+"messageId"+"}", url.PathEscape(fmt.Sprint(messageId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteChatsRoomMessagesPin calls the DELETE /api/v2/chats/rooms/{roomJid}/messages/pins/{pinnedMessageId} endpoint.
// Remove a pinned message from a room
func DeleteChatsRoomMessagesPin(
	ctx context.Context,
	c *client.Client,
	roomJid string,
	pinnedMessageId string,
) error {
	path := "/api/v2/chats/rooms/{roomJid}/messages/pins/{pinnedMessageId}"
	path = strings.ReplaceAll(path, "{"+"roomJid"+"}", url.PathEscape(fmt.Sprint(roomJid)))
	path = strings.ReplaceAll(path, "{"+"pinnedMessageId"+"}", url.PathEscape(fmt.Sprint(pinnedMessageId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteChatsRoomParticipant calls the DELETE /api/v2/chats/rooms/{roomJid}/participants/{userId} endpoint.
// Remove a user from a room.
func DeleteChatsRoomParticipant(
	ctx context.Context,
	c *client.Client,
	roomJid string,
	userId string,
) error {
	path := "/api/v2/chats/rooms/{roomJid}/participants/{userId}"
	path = strings.ReplaceAll(path, "{"+"roomJid"+"}", url.PathEscape(fmt.Sprint(roomJid)))
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteChatsUserMessage calls the DELETE /api/v2/chats/users/{userId}/messages/{messageId} endpoint.
// Delete a message to a user
func DeleteChatsUserMessage(
	ctx context.Context,
	c *client.Client,
	userId string,
	messageId string,
) error {
	path := "/api/v2/chats/users/{userId}/messages/{messageId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"messageId"+"}", url.PathEscape(fmt.Sprint(messageId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteChatsUserMessagesPin calls the DELETE /api/v2/chats/users/{userId}/messages/pins/{pinnedMessageId} endpoint.
// Remove a pinned message from a 1on1
func DeleteChatsUserMessagesPin(
	ctx context.Context,
	c *client.Client,
	userId string,
	pinnedMessageId string,
) error {
	path := "/api/v2/chats/users/{userId}/messages/pins/{pinnedMessageId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"pinnedMessageId"+"}", url.PathEscape(fmt.Sprint(pinnedMessageId)))

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// DeleteChatsUsersMeSettings calls the DELETE /api/v2/chats/users/me/settings endpoint.
// Delete a user's chat settings
func DeleteChatsUsersMeSettings(
	ctx context.Context,
	c *client.Client,
) error {
	path := "/api/v2/chats/users/me/settings"

	query := url.Values{}
	return c.DoJSON(ctx, "DELETE", path, query, nil, nil)
}

// GetChatsMessage calls the GET /api/v2/chats/messages/{messageId} endpoint.
// Get a message
func GetChatsMessage(
	ctx context.Context,
	c *client.Client,
	messageId string,
) (*ChatMessageResponse, error) {
	path := "/api/v2/chats/messages/{messageId}"
	path = strings.ReplaceAll(path, "{"+"messageId"+"}", url.PathEscape(fmt.Sprint(messageId)))

	query := url.Values{}
	var out *ChatMessageResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetChatsRoom calls the GET /api/v2/chats/rooms/{roomJid} endpoint.
// Get a room
func GetChatsRoom(
	ctx context.Context,
	c *client.Client,
	roomJid string,
) (*Room, error) {
	path := "/api/v2/chats/rooms/{roomJid}"
	path = strings.ReplaceAll(path, "{"+"roomJid"+"}", url.PathEscape(fmt.Sprint(roomJid)))

	query := url.Values{}
	var out *Room
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetChatsRoomMessage calls the GET /api/v2/chats/rooms/{roomJid}/messages/{messageIds} endpoint.
// Get messages by id(s) from a room
func GetChatsRoomMessage(
	ctx context.Context,
	c *client.Client,
	roomJid string,
	messageIds string,
) (*ChatMessageEntityListing, error) {
	path := "/api/v2/chats/rooms/{roomJid}/messages/{messageIds}"
	path = strings.ReplaceAll(path, "{"+"roomJid"+"}", url.PathEscape(fmt.Sprint(roomJid)))
	path = strings.ReplaceAll(path, "{"+"messageIds"+"}", url.PathEscape(fmt.Sprint(messageIds)))

	query := url.Values{}
	var out *ChatMessageEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetChatsRoomMessagesOptions struct {
	Limit           *string
	Before          *string
	After           *string
	ExcludeMetadata *bool
}

// GetChatsRoomMessages calls the GET /api/v2/chats/rooms/{roomJid}/messages endpoint.
// Get a room's message history
func GetChatsRoomMessages(
	ctx context.Context,
	c *client.Client,
	roomJid string,
	opts *GetChatsRoomMessagesOptions,
) (*ChatMessageEntityListing, error) {
	path := "/api/v2/chats/rooms/{roomJid}/messages"
	path = strings.ReplaceAll(path, "{"+"roomJid"+"}", url.PathEscape(fmt.Sprint(roomJid)))

	query := url.Values{}
	if opts != nil {
		if opts.Limit != nil {
			query.Set("limit", *opts.Limit)
		}
		if opts.Before != nil {
			query.Set("before", *opts.Before)
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.ExcludeMetadata != nil {
			query.Set("excludeMetadata", fmt.Sprint(*opts.ExcludeMetadata))
		}
	}
	var out *ChatMessageEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetChatsRoomParticipant calls the GET /api/v2/chats/rooms/{roomJid}/participants/{participantJid} endpoint.
// Get a room participant
func GetChatsRoomParticipant(
	ctx context.Context,
	c *client.Client,
	roomJid string,
	participantJid string,
) (*RoomParticipant, error) {
	path := "/api/v2/chats/rooms/{roomJid}/participants/{participantJid}"
	path = strings.ReplaceAll(path, "{"+"roomJid"+"}", url.PathEscape(fmt.Sprint(roomJid)))
	path = strings.ReplaceAll(path, "{"+"participantJid"+"}", url.PathEscape(fmt.Sprint(participantJid)))

	query := url.Values{}
	var out *RoomParticipant
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetChatsRoomParticipantsOptions struct {
	Notify *bool
}

// GetChatsRoomParticipants calls the GET /api/v2/chats/rooms/{roomJid}/participants endpoint.
// Get room participants in a room
func GetChatsRoomParticipants(
	ctx context.Context,
	c *client.Client,
	roomJid string,
	opts *GetChatsRoomParticipantsOptions,
) (*RoomParticipantsResponse, error) {
	path := "/api/v2/chats/rooms/{roomJid}/participants"
	path = strings.ReplaceAll(path, "{"+"roomJid"+"}", url.PathEscape(fmt.Sprint(roomJid)))

	query := url.Values{}
	if opts != nil {
		if opts.Notify != nil {
			query.Set("notify", fmt.Sprint(*opts.Notify))
		}
	}
	var out *RoomParticipantsResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetChatsSettings calls the GET /api/v2/chats/settings endpoint.
// Get Chat Settings.
func GetChatsSettings(
	ctx context.Context,
	c *client.Client,
) (*ChatSettings, error) {
	path := "/api/v2/chats/settings"

	query := url.Values{}
	var out *ChatSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetChatsThreadMessagesOptions struct {
	Limit           *string
	Before          *string
	After           *string
	ExcludeMetadata *bool
}

// GetChatsThreadMessages calls the GET /api/v2/chats/threads/{threadId}/messages endpoint.
// Get history by thread
func GetChatsThreadMessages(
	ctx context.Context,
	c *client.Client,
	threadId string,
	opts *GetChatsThreadMessagesOptions,
) (*ChatMessageEntityListing, error) {
	path := "/api/v2/chats/threads/{threadId}/messages"
	path = strings.ReplaceAll(path, "{"+"threadId"+"}", url.PathEscape(fmt.Sprint(threadId)))

	query := url.Values{}
	if opts != nil {
		if opts.Limit != nil {
			query.Set("limit", *opts.Limit)
		}
		if opts.Before != nil {
			query.Set("before", *opts.Before)
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.ExcludeMetadata != nil {
			query.Set("excludeMetadata", fmt.Sprint(*opts.ExcludeMetadata))
		}
	}
	var out *ChatMessageEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetChatsUser calls the GET /api/v2/chats/users/{userId} endpoint.
// Get information for a 1on1
func GetChatsUser(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*OneOnOne, error) {
	path := "/api/v2/chats/users/{userId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *OneOnOne
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetChatsUserMessage calls the GET /api/v2/chats/users/{userId}/messages/{messageIds} endpoint.
// Get messages by id(s) from a 1on1
func GetChatsUserMessage(
	ctx context.Context,
	c *client.Client,
	userId string,
	messageIds string,
) (*ChatMessageEntityListing, error) {
	path := "/api/v2/chats/users/{userId}/messages/{messageIds}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"messageIds"+"}", url.PathEscape(fmt.Sprint(messageIds)))

	query := url.Values{}
	var out *ChatMessageEntityListing
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

type GetChatsUserMessagesOptions struct {
	Limit           *string
	Before          *string
	After           *string
	ExcludeMetadata *bool
}

// GetChatsUserMessages calls the GET /api/v2/chats/users/{userId}/messages endpoint.
// Get 1on1 History between a user
func GetChatsUserMessages(
	ctx context.Context,
	c *client.Client,
	userId string,
	opts *GetChatsUserMessagesOptions,
) (*ChatMessageResponse, error) {
	path := "/api/v2/chats/users/{userId}/messages"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	if opts != nil {
		if opts.Limit != nil {
			query.Set("limit", *opts.Limit)
		}
		if opts.Before != nil {
			query.Set("before", *opts.Before)
		}
		if opts.After != nil {
			query.Set("after", *opts.After)
		}
		if opts.ExcludeMetadata != nil {
			query.Set("excludeMetadata", fmt.Sprint(*opts.ExcludeMetadata))
		}
	}
	var out *ChatMessageResponse
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetChatsUserSettings calls the GET /api/v2/chats/users/{userId}/settings endpoint.
// Get a user's chat settings
func GetChatsUserSettings(
	ctx context.Context,
	c *client.Client,
	userId string,
) (*ChatUserSettings, error) {
	path := "/api/v2/chats/users/{userId}/settings"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *ChatUserSettings
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// GetChatsUsersMeSettings calls the GET /api/v2/chats/users/me/settings endpoint.
// Get a user's chat settings
func GetChatsUsersMeSettings(
	ctx context.Context,
	c *client.Client,
) (*UserSettingsForChat, error) {
	path := "/api/v2/chats/users/me/settings"

	query := url.Values{}
	var out *UserSettingsForChat
	if err := c.DoJSON(ctx, "GET", path, query, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchChatsRoom calls the PATCH /api/v2/chats/rooms/{roomJid} endpoint.
// Set properties for a room
func PatchChatsRoom(
	ctx context.Context,
	c *client.Client,
	roomJid string,
	body *RoomUpdateRequest,
) error {
	path := "/api/v2/chats/rooms/{roomJid}"
	path = strings.ReplaceAll(path, "{"+"roomJid"+"}", url.PathEscape(fmt.Sprint(roomJid)))

	query := url.Values{}
	return c.DoJSON(ctx, "PATCH", path, query, body, nil)
}

// PatchChatsRoomMessage calls the PATCH /api/v2/chats/rooms/{roomJid}/messages/{messageId} endpoint.
// Edit a message in a room
func PatchChatsRoomMessage(
	ctx context.Context,
	c *client.Client,
	roomJid string,
	messageId string,
	body *SendMessageBody,
) (*ChatSendMessageResponse, error) {
	path := "/api/v2/chats/rooms/{roomJid}/messages/{messageId}"
	path = strings.ReplaceAll(path, "{"+"roomJid"+"}", url.PathEscape(fmt.Sprint(roomJid)))
	path = strings.ReplaceAll(path, "{"+"messageId"+"}", url.PathEscape(fmt.Sprint(messageId)))

	query := url.Values{}
	var out *ChatSendMessageResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchChatsSettings calls the PATCH /api/v2/chats/settings endpoint.
// Patch Chat Settings.
func PatchChatsSettings(
	ctx context.Context,
	c *client.Client,
	body *ChatSettings,
) (*ChatSettings, error) {
	path := "/api/v2/chats/settings"

	query := url.Values{}
	var out *ChatSettings
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchChatsUserMessage calls the PATCH /api/v2/chats/users/{userId}/messages/{messageId} endpoint.
// Edit a message to a user
func PatchChatsUserMessage(
	ctx context.Context,
	c *client.Client,
	userId string,
	messageId string,
	body *SendMessageBody,
) (*ChatSendMessageResponse, error) {
	path := "/api/v2/chats/users/{userId}/messages/{messageId}"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))
	path = strings.ReplaceAll(path, "{"+"messageId"+"}", url.PathEscape(fmt.Sprint(messageId)))

	query := url.Values{}
	var out *ChatSendMessageResponse
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchChatsUserSettings calls the PATCH /api/v2/chats/users/{userId}/settings endpoint.
// Update a user's chat settings
func PatchChatsUserSettings(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *ChatUserSettings,
) (*ChatUserSettings, error) {
	path := "/api/v2/chats/users/{userId}/settings"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *ChatUserSettings
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PatchChatsUsersMeSettings calls the PATCH /api/v2/chats/users/me/settings endpoint.
// Update a user's chat settings
func PatchChatsUsersMeSettings(
	ctx context.Context,
	c *client.Client,
	body *UserSettingsForChat,
) (*UserSettingsForChat, error) {
	path := "/api/v2/chats/users/me/settings"

	query := url.Values{}
	var out *UserSettingsForChat
	if err := c.DoJSON(ctx, "PATCH", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostChatsRoomMessages calls the POST /api/v2/chats/rooms/{roomJid}/messages endpoint.
// Send a message to a room
func PostChatsRoomMessages(
	ctx context.Context,
	c *client.Client,
	roomJid string,
	body *SendMessageBody,
) (*ChatSendMessageResponse, error) {
	path := "/api/v2/chats/rooms/{roomJid}/messages"
	path = strings.ReplaceAll(path, "{"+"roomJid"+"}", url.PathEscape(fmt.Sprint(roomJid)))

	query := url.Values{}
	var out *ChatSendMessageResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostChatsRoomMessagesPins calls the POST /api/v2/chats/rooms/{roomJid}/messages/pins endpoint.
// Add pinned messages for a room, up to a maximum of 5 pinned messages
func PostChatsRoomMessagesPins(
	ctx context.Context,
	c *client.Client,
	roomJid string,
	body *PinnedMessageRequest,
) error {
	path := "/api/v2/chats/rooms/{roomJid}/messages/pins"
	path = strings.ReplaceAll(path, "{"+"roomJid"+"}", url.PathEscape(fmt.Sprint(roomJid)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostChatsRoomParticipant calls the POST /api/v2/chats/rooms/{roomJid}/participants/{userId} endpoint.
// Join a room
func PostChatsRoomParticipant(
	ctx context.Context,
	c *client.Client,
	roomJid string,
	userId string,
) error {
	path := "/api/v2/chats/rooms/{roomJid}/participants/{userId}"
	path = strings.ReplaceAll(path, "{"+"roomJid"+"}", url.PathEscape(fmt.Sprint(roomJid)))
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, nil, nil)
}

// PostChatsRooms calls the POST /api/v2/chats/rooms endpoint.
// Create an adhoc room
func PostChatsRooms(
	ctx context.Context,
	c *client.Client,
	body *CreateRoomRequest,
) (*CreateRoomResponse, error) {
	path := "/api/v2/chats/rooms"

	query := url.Values{}
	var out *CreateRoomResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostChatsUserMessages calls the POST /api/v2/chats/users/{userId}/messages endpoint.
// Send a message to a user
func PostChatsUserMessages(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *SendMessageBody,
) (*ChatSendMessageResponse, error) {
	path := "/api/v2/chats/users/{userId}/messages"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	var out *ChatSendMessageResponse
	if err := c.DoJSON(ctx, "POST", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// PostChatsUserMessagesPins calls the POST /api/v2/chats/users/{userId}/messages/pins endpoint.
// Add pinned messages for a 1on1, up to a maximum of 5 pinned messages
func PostChatsUserMessagesPins(
	ctx context.Context,
	c *client.Client,
	userId string,
	body *PinnedMessageRequest,
) error {
	path := "/api/v2/chats/users/{userId}/messages/pins"
	path = strings.ReplaceAll(path, "{"+"userId"+"}", url.PathEscape(fmt.Sprint(userId)))

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PostChatsUsersMeSettings calls the POST /api/v2/chats/users/me/settings endpoint.
// Create a user's chat settings
func PostChatsUsersMeSettings(
	ctx context.Context,
	c *client.Client,
	body *UserChatSettingsPost,
) error {
	path := "/api/v2/chats/users/me/settings"

	query := url.Values{}
	return c.DoJSON(ctx, "POST", path, query, body, nil)
}

// PutChatsMessageReactions calls the PUT /api/v2/chats/messages/{messageId}/reactions endpoint.
// Update reactions to a message
func PutChatsMessageReactions(
	ctx context.Context,
	c *client.Client,
	messageId string,
	body *ChatReactionUpdate,
) error {
	path := "/api/v2/chats/messages/{messageId}/reactions"
	path = strings.ReplaceAll(path, "{"+"messageId"+"}", url.PathEscape(fmt.Sprint(messageId)))

	query := url.Values{}
	return c.DoJSON(ctx, "PUT", path, query, body, nil)
}

// PutChatsSettings calls the PUT /api/v2/chats/settings endpoint.
// Update Chat Settings.
func PutChatsSettings(
	ctx context.Context,
	c *client.Client,
	body *ChatSettings,
) (*ChatSettings, error) {
	path := "/api/v2/chats/settings"

	query := url.Values{}
	var out *ChatSettings
	if err := c.DoJSON(ctx, "PUT", path, query, body, &out); err != nil {
		return out, err
	}
	return out, nil
}
