package notifications

type AvailableTopic struct {
	Description                     *string                   `json:"description,omitempty"`
	Enforced                        *bool                     `json:"enforced,omitempty"`
	Id                              *string                   `json:"id,omitempty"`
	PermissionDetails               []*PermissionDetails      `json:"permissionDetails,omitempty"`
	PublicApiTemplateUriPaths       []string                  `json:"publicApiTemplateUriPaths,omitempty"`
	RequiresAnyValidator            *bool                     `json:"requiresAnyValidator,omitempty"`
	RequiresCurrentUser             *bool                     `json:"requiresCurrentUser,omitempty"`
	RequiresCurrentUserOrPermission *bool                     `json:"requiresCurrentUserOrPermission,omitempty"`
	RequiresDivisionPermissions     *bool                     `json:"requiresDivisionPermissions,omitempty"`
	RequiresPermissions             []string                  `json:"requiresPermissions,omitempty"`
	Schema                          map[string]map[string]any `json:"schema,omitempty"`
	TopicParameters                 []string                  `json:"topicParameters,omitempty"`
	Transports                      []string                  `json:"transports,omitempty"`
	Visibility                      *string                   `json:"visibility,omitempty"`
}

type AvailableTopicEntityListing struct {
	Entities []*AvailableTopic `json:"entities,omitempty"`
}

type Channel struct {
	ConnectUri *string `json:"connectUri,omitempty"`
	Expires    *string `json:"expires,omitempty"`
	Id         *string `json:"id,omitempty"`
}

type ChannelEntityListing struct {
	Entities []*Channel `json:"entities,omitempty"`
}

type ChannelTopic struct {
	Id                 *string  `json:"id,omitempty"`
	MissingPermissions []string `json:"missingPermissions,omitempty"`
	RejectionReason    *string  `json:"rejectionReason,omitempty"`
	SelfUri            *string  `json:"selfUri,omitempty"`
	State              *string  `json:"state,omitempty"`
}

type ChannelTopicEntityListing struct {
	Entities []*ChannelTopic `json:"entities,omitempty"`
}

type PermissionDetails struct {
	AllowsCurrentUser *bool    `json:"allowsCurrentUser,omitempty"`
	Enforced          *bool    `json:"enforced,omitempty"`
	Permissions       []string `json:"permissions,omitempty"`
	Type              *string  `json:"type,omitempty"`
}
