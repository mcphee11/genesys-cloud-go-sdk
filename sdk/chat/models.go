package chat

type AddressableEntityRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ChatMessageEntityListing struct {
	Entities []*ChatMessageResponse `json:"entities,omitempty"`
}

type ChatMessageResponse struct {
	AttachmentDeleted bool                  `json:"attachmentDeleted,omitempty"`
	Body              string                `json:"body,omitempty"`
	DateCreated       string                `json:"dateCreated,omitempty"`
	DateModified      string                `json:"dateModified,omitempty"`
	Edited            bool                  `json:"edited,omitempty"`
	FileUri           string                `json:"fileUri,omitempty"`
	Id                string                `json:"id,omitempty"`
	Jid               string                `json:"jid,omitempty"`
	Mentions          map[string]any        `json:"mentions,omitempty"`
	ParentThread      *Entity               `json:"parentThread,omitempty"`
	Reactions         []*ChatReaction       `json:"reactions,omitempty"`
	Thread            *Entity               `json:"thread,omitempty"`
	ToJid             string                `json:"toJid,omitempty"`
	ToUser            *AddressableEntityRef `json:"toUser,omitempty"`
	User              *AddressableEntityRef `json:"user,omitempty"`
}

type ChatReaction struct {
	Emoji string                  `json:"emoji,omitempty"`
	Users []*AddressableEntityRef `json:"users,omitempty"`
}

type ChatReactionUpdate struct {
	Reactions []string `json:"reactions,omitempty"`
}

type ChatSendMessageResponse struct {
	Id string `json:"id,omitempty"`
}

type ChatSettings struct {
	MessageRetentionPeriodDays int  `json:"messageRetentionPeriodDays,omitempty"`
	ReactionsEnabled           bool `json:"reactionsEnabled,omitempty"`
}

type ChatUserSettings struct {
	Mobile *MobileSettings `json:"mobile,omitempty"`
}

type CreateRoomRequest struct {
	Description string   `json:"description,omitempty"`
	Subject     string   `json:"subject,omitempty"`
	UserIds     []string `json:"userIds,omitempty"`
}

type CreateRoomResponse struct {
	Jid string `json:"jid,omitempty"`
}

type Entity struct {
	Id string `json:"id,omitempty"`
}

type MobileNotificationSettings struct {
	When string `json:"when,omitempty"`
}

type MobileSettings struct {
	Notifications *MobileNotificationSettings `json:"notifications,omitempty"`
}

type OneOnOne struct {
	PinnedMessages []*AddressableEntityRef `json:"pinnedMessages,omitempty"`
}

type PinnedMessageRequest struct {
	PinnedMessageIds []string `json:"pinnedMessageIds,omitempty"`
}

type Room struct {
	DateCreated      string                  `json:"dateCreated,omitempty"`
	Description      string                  `json:"description,omitempty"`
	Id               string                  `json:"id,omitempty"`
	Jid              string                  `json:"jid,omitempty"`
	Name             string                  `json:"name,omitempty"`
	Owners           []*UserReference        `json:"owners,omitempty"`
	ParticipantLimit int                     `json:"participantLimit,omitempty"`
	PinnedMessages   []*AddressableEntityRef `json:"pinnedMessages,omitempty"`
	RoomType         string                  `json:"roomType,omitempty"`
	SelfUri          string                  `json:"selfUri,omitempty"`
	Subject          string                  `json:"subject,omitempty"`
}

type RoomParticipant struct {
	ParticipantJid string `json:"participantJid,omitempty"`
}

type RoomParticipantResponse struct {
	Jid  string                `json:"jid,omitempty"`
	User *AddressableEntityRef `json:"user,omitempty"`
}

type RoomParticipantsResponse struct {
	Participants []*RoomParticipantResponse `json:"participants,omitempty"`
}

type RoomUpdateRequest struct {
	Description      string   `json:"description,omitempty"`
	OwnerIds         []string `json:"ownerIds,omitempty"`
	PinnedMessageIds []string `json:"pinnedMessageIds,omitempty"`
	Subject          string   `json:"subject,omitempty"`
}

type SendMessageBody struct {
	Mentions []string `json:"mentions,omitempty"`
	Message  string   `json:"message,omitempty"`
	ThreadId string   `json:"threadId,omitempty"`
}

type UserChatSettingsPost struct {
	MentionsOnly      bool `json:"mentionsOnly,omitempty"`
	Muted             bool `json:"muted,omitempty"`
	NotifyOnReactions bool `json:"notifyOnReactions,omitempty"`
}

type UserReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type UserSettingsForChat struct {
	MentionsOnly      bool            `json:"mentionsOnly,omitempty"`
	Mobile            *MobileSettings `json:"mobile,omitempty"`
	Muted             bool            `json:"muted,omitempty"`
	NotifyOnReactions bool            `json:"notifyOnReactions,omitempty"`
}
