package greetings

type DefaultGreetingList struct {
	CreatedBy    *string              `json:"createdBy,omitempty"`
	CreatedDate  *string              `json:"createdDate,omitempty"`
	Greetings    map[string]*Greeting `json:"greetings,omitempty"`
	Id           *string              `json:"id,omitempty"`
	ModifiedBy   *string              `json:"modifiedBy,omitempty"`
	ModifiedDate *string              `json:"modifiedDate,omitempty"`
	Name         *string              `json:"name,omitempty"`
	Owner        *GreetingOwner       `json:"owner,omitempty"`
	OwnerType    *string              `json:"ownerType,omitempty"`
	SelfUri      *string              `json:"selfUri,omitempty"`
}

type DomainEntity struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}

type DomainEntityListing struct {
	Entities    []*DomainEntity `json:"entities,omitempty"`
	FirstUri    *string         `json:"firstUri,omitempty"`
	LastUri     *string         `json:"lastUri,omitempty"`
	NextUri     *string         `json:"nextUri,omitempty"`
	PageCount   *int            `json:"pageCount,omitempty"`
	PageNumber  *int            `json:"pageNumber,omitempty"`
	PageSize    *int            `json:"pageSize,omitempty"`
	PreviousUri *string         `json:"previousUri,omitempty"`
	SelfUri     *string         `json:"selfUri,omitempty"`
	Total       *int64          `json:"total,omitempty"`
}

type Greeting struct {
	AudioFile    *GreetingAudioFile `json:"audioFile,omitempty"`
	AudioTTS     *string            `json:"audioTTS,omitempty"`
	CreatedBy    *string            `json:"createdBy,omitempty"`
	CreatedDate  *string            `json:"createdDate,omitempty"`
	Id           *string            `json:"id,omitempty"`
	ModifiedBy   *string            `json:"modifiedBy,omitempty"`
	ModifiedDate *string            `json:"modifiedDate,omitempty"`
	Name         *string            `json:"name,omitempty"`
	Owner        *DomainEntity      `json:"owner"`
	OwnerType    string             `json:"ownerType"`
	SelfUri      *string            `json:"selfUri,omitempty"`
	Type         string             `json:"type"`
}

type GreetingAudioFile struct {
	DurationMilliseconds *int64  `json:"durationMilliseconds,omitempty"`
	SelfUri              *string `json:"selfUri,omitempty"`
	SizeBytes            *int64  `json:"sizeBytes,omitempty"`
}

type GreetingListing struct {
	Entities    []*Greeting `json:"entities,omitempty"`
	FirstUri    *string     `json:"firstUri,omitempty"`
	LastUri     *string     `json:"lastUri,omitempty"`
	NextUri     *string     `json:"nextUri,omitempty"`
	PageCount   *int        `json:"pageCount,omitempty"`
	PageNumber  *int        `json:"pageNumber,omitempty"`
	PageSize    *int        `json:"pageSize,omitempty"`
	PreviousUri *string     `json:"previousUri,omitempty"`
	SelfUri     *string     `json:"selfUri,omitempty"`
	Total       *int64      `json:"total,omitempty"`
}

type GreetingMediaInfo struct {
	Id            *string `json:"id,omitempty"`
	MediaFileUri  *string `json:"mediaFileUri,omitempty"`
	MediaImageUri *string `json:"mediaImageUri,omitempty"`
}

type GreetingOwner struct {
	Id      *string `json:"id,omitempty"`
	Name    *string `json:"name,omitempty"`
	SelfUri *string `json:"selfUri,omitempty"`
}
