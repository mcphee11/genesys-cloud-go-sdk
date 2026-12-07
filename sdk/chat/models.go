package chat

type AddressableEntityRef struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type ChatMessageEntityListing struct {
	Entities []*ChatMessageResponse `json:"entities,omitempty"`
}

type ChatMessageResponse struct {
	AttachmentDeleted *bool                 `json:"attachmentDeleted,omitempty"`
	Body              string                `json:"body"`
	DateCreated       string                `json:"dateCreated"`
	DateModified      *string               `json:"dateModified,omitempty"`
	Edited            *bool                 `json:"edited,omitempty"`
	FileUri           *string               `json:"fileUri,omitempty"`
	Id                string                `json:"id"`
	Jid               string                `json:"jid"`
	Mentions          map[string]string     `json:"mentions,omitempty"`
	ParentThread      *Entity               `json:"parentThread,omitempty"`
	Reactions         []*ChatReaction       `json:"reactions,omitempty"`
	Thread            *Entity               `json:"thread"`
	ToJid             string                `json:"toJid"`
	ToUser            *AddressableEntityRef `json:"toUser,omitempty"`
	User              *AddressableEntityRef `json:"user,omitempty"`
}

type ChatReaction struct {
	Emoji string                  `json:"emoji"`
	Users []*AddressableEntityRef `json:"users"`
}

type ChatReactionUpdate struct {
	Reactions []string `json:"reactions"`
}

type ChatSendMessageResponse struct {
	Id string `json:"id"`
}

type ChatSettings struct {
	MessageRetentionPeriodDays *int  `json:"messageRetentionPeriodDays,omitempty"`
	ReactionsEnabled           *bool `json:"reactionsEnabled,omitempty"`
}

type ChatUserSettings struct {
	Mobile *MobileSettings `json:"mobile"`
}

type CreateRoomRequest struct {
	Description *string  `json:"description,omitempty"`
	Subject     string   `json:"subject"`
	UserIds     []string `json:"userIds,omitempty"`
}

type CreateRoomResponse struct {
	Jid string `json:"jid"`
}

type Entity struct {
	Id *string `json:"id,omitempty"`
}

type MobileNotificationSettings struct {
	When string `json:"when"`
}

type MobileSettings struct {
	Notifications *MobileNotificationSettings `json:"notifications"`
}

type OneOnOne struct {
	PinnedMessages []*AddressableEntityRef `json:"pinnedMessages,omitempty"`
}

type PinnedMessageRequest struct {
	PinnedMessageIds []string `json:"pinnedMessageIds"`
}

type Room struct {
	DateCreated      *string                 `json:"dateCreated,omitempty"`
	Description      *string                 `json:"description,omitempty"`
	Id               *string                 `json:"id,omitempty"`
	Jid              *string                 `json:"jid,omitempty"`
	Name             *string                 `json:"name,omitempty"`
	Owners           []*UserReference        `json:"owners,omitempty"`
	ParticipantLimit *int                    `json:"participantLimit,omitempty"`
	PinnedMessages   []*AddressableEntityRef `json:"pinnedMessages,omitempty"`
	RoomType         *string                 `json:"roomType,omitempty"`
	SelfUri          *string                 `json:"selfUri,omitempty"`
	Subject          *string                 `json:"subject,omitempty"`
}

type RoomParticipant struct {
	ParticipantJid string `json:"participantJid"`
}

type RoomParticipantResponse struct {
	Jid  *string               `json:"jid,omitempty"`
	User *AddressableEntityRef `json:"user,omitempty"`
}

type RoomParticipantsResponse struct {
	Participants []*RoomParticipantResponse `json:"participants,omitempty"`
}

type RoomUpdateRequest struct {
	Description      *string  `json:"description,omitempty"`
	OwnerIds         []string `json:"ownerIds,omitempty"`
	PinnedMessageIds []string `json:"pinnedMessageIds,omitempty"`
	Subject          *string  `json:"subject,omitempty"`
}

type SendMessageBody struct {
	Mentions []string `json:"mentions,omitempty"`
	Message  string   `json:"message"`
	ThreadId *string  `json:"threadId,omitempty"`
}

type UserChatSettingsPost struct {
	MentionsOnly      *bool `json:"mentionsOnly,omitempty"`
	Muted             bool  `json:"muted"`
	NotifyOnReactions *bool `json:"notifyOnReactions,omitempty"`
}

type UserReference struct {
	Id      *string `json:"id,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type UserSettingsForChat struct {
	MentionsOnly      *bool           `json:"mentionsOnly,omitempty"`
	Mobile            *MobileSettings `json:"mobile"`
	Muted             *bool           `json:"muted,omitempty"`
	NotifyOnReactions *bool           `json:"notifyOnReactions,omitempty"`
}
