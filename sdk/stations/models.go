package stations

type DomainEntityRef struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type Station struct {
	Description              *string          `json:"description,omitempty"`
	Id                       *string          `json:"id,omitempty"`
	LineAppearanceId         *string          `json:"lineAppearanceId,omitempty"`
	Name                     *string          `json:"name,omitempty"`
	PrimaryEdge              *DomainEntityRef `json:"primaryEdge,omitempty"`
	SecondaryEdge            *DomainEntityRef `json:"secondaryEdge,omitempty"`
	SelfUri                  *string          `json:"selfUri,omitempty"`
	Status                   *string          `json:"status,omitempty"`
	Type                     *string          `json:"type,omitempty"`
	UserId                   *string          `json:"userId,omitempty"`
	WebRtcCallAppearances    *int             `json:"webRtcCallAppearances,omitempty"`
	WebRtcForceTurn          *bool            `json:"webRtcForceTurn,omitempty"`
	WebRtcMediaDscp          *int             `json:"webRtcMediaDscp,omitempty"`
	WebRtcPersistentEnabled  *bool            `json:"webRtcPersistentEnabled,omitempty"`
	WebRtcRequireMediaHelper *bool            `json:"webRtcRequireMediaHelper,omitempty"`
	WebRtcUserId             *string          `json:"webRtcUserId,omitempty"`
}

type StationEntityListing struct {
	Entities              []*Station `json:"entities,omitempty"`
	FirstUri              *string    `json:"firstUri,omitempty"`
	LastUri               *string    `json:"lastUri,omitempty"`
	NextUri               *string    `json:"nextUri,omitempty"`
	PageCount             *int       `json:"pageCount,omitempty"`
	PageNumber            *int       `json:"pageNumber,omitempty"`
	PageSize              *int       `json:"pageSize,omitempty"`
	PreviousUri           *string    `json:"previousUri,omitempty"`
	SelfUri               *string    `json:"selfUri,omitempty"`
	Total                 *int64     `json:"total,omitempty"`
	TotalNumberOfEntities *int64     `json:"totalNumberOfEntities,omitempty"`
}
