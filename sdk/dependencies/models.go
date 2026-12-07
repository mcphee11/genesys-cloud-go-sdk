package dependencies

type DependencyCount struct {
	EstimatedCount *int `json:"estimatedCount,omitempty"`
}

type DependencyEntity struct {
	EntityId   string `json:"entityId"`
	EntityType string `json:"entityType"`
}

type DependencyEntityListing struct {
	Entities    []*DependencyEntity `json:"entities,omitempty"`
	NextUri     *string             `json:"nextUri,omitempty"`
	PreviousUri *string             `json:"previousUri,omitempty"`
	SelfUri     *string             `json:"selfUri,omitempty"`
}
