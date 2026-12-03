package operationalevents

type AddressableEntityRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type EventAggregatesQueryRequest struct {
	Interval string `json:"interval,omitempty"`
}

type EventAggregatesResponse struct {
	EventDefinitionAggregates []*EventDefinitionAggregates `json:"eventDefinitionAggregates,omitempty"`
	Interval                  string                       `json:"interval,omitempty"`
}

type EventDefinition struct {
	Description string `json:"description,omitempty"`
	Id          string `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
}

type EventDefinitionAggregates struct {
	EventCount      int                   `json:"eventCount,omitempty"`
	EventDefinition *AddressableEntityRef `json:"eventDefinition,omitempty"`
}

type EventDefinitionListing struct {
	Entities []*EventDefinition `json:"entities,omitempty"`
}

type EventQueryRequest struct {
	EventDefinitionIds []string `json:"eventDefinitionIds,omitempty"`
	Interval           string   `json:"interval,omitempty"`
	SearchTerm         string   `json:"searchTerm,omitempty"`
	SortOrder          string   `json:"sortOrder,omitempty"`
}

type EventQueryResponse struct {
	Entities    []*OperationalEvent `json:"entities,omitempty"`
	NextUri     string              `json:"nextUri,omitempty"`
	PreviousUri string              `json:"previousUri,omitempty"`
	SelfUri     string              `json:"selfUri,omitempty"`
}

type OperationalEvent struct {
	Conversation      *AddressableEntityRef `json:"conversation,omitempty"`
	CurrentValue      string                `json:"currentValue,omitempty"`
	DateCreated       string                `json:"dateCreated,omitempty"`
	DateModified      string                `json:"dateModified,omitempty"`
	EntityId          string                `json:"entityId,omitempty"`
	EntityModifiedBy  string                `json:"entityModifiedBy,omitempty"`
	EntityName        string                `json:"entityName,omitempty"`
	EntityToken       string                `json:"entityToken,omitempty"`
	EntityVersion     string                `json:"entityVersion,omitempty"`
	ErrorCode         string                `json:"errorCode,omitempty"`
	EventDefinition   *AddressableEntityRef `json:"eventDefinition,omitempty"`
	ExternalContactId string                `json:"externalContactId,omitempty"`
	ParentEntityId    string                `json:"parentEntityId,omitempty"`
	PhoneNumber       string                `json:"phoneNumber,omitempty"`
	PreviousValue     string                `json:"previousValue,omitempty"`
	ReferenceId       string                `json:"referenceId,omitempty"`
	ReferenceType     string                `json:"referenceType,omitempty"`
}
