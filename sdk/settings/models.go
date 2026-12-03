package settings

type DomainEntityRef struct {
	Id      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type ExecutionDataGlobalSettingsResponse struct {
	DateModified     string           `json:"dateModified,omitempty"`
	Enabled          bool             `json:"enabled,omitempty"`
	Id               string           `json:"id,omitempty"`
	ModifiedBy       *UserReference   `json:"modifiedBy,omitempty"`
	ModifiedByClient *DomainEntityRef `json:"modifiedByClient,omitempty"`
	Name             string           `json:"name,omitempty"`
	SelfUri          string           `json:"selfUri,omitempty"`
}

type ExecutionDataSettingsRequest struct {
	Enabled bool `json:"enabled,omitempty"`
}

type ExternalContactsSettings struct {
	ManuallyAssignDivisionsToContacts     bool `json:"manuallyAssignDivisionsToContacts,omitempty"`
	ManuallyAssignDivisionsToInteractions bool `json:"manuallyAssignDivisionsToInteractions,omitempty"`
}

type UpdatedSettingsResponse struct {
	Message string `json:"message,omitempty"`
}

type UserReference struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}
