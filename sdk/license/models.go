package license

type AddressableLicenseDefinition struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type LicenseAssignmentRequest struct {
	LicenseId     string   `json:"licenseId,omitempty"`
	UserIdsAdd    []string `json:"userIdsAdd,omitempty"`
	UserIdsRemove []string `json:"userIdsRemove,omitempty"`
}

type LicenseBatchAssignmentRequest struct {
	Assignments []*LicenseAssignmentRequest `json:"assignments,omitempty"`
}

type LicenseDefinition struct {
	Comprises     []*LicenseDefinition            `json:"comprises,omitempty"`
	Description   string                          `json:"description,omitempty"`
	Id            string                          `json:"id,omitempty"`
	Permissions   *Permissions                    `json:"permissions,omitempty"`
	Prerequisites []*AddressableLicenseDefinition `json:"prerequisites,omitempty"`
	SelfUri       string                          `json:"selfUri,omitempty"`
}

type LicenseOrgToggle struct {
	Enabled     bool   `json:"enabled,omitempty"`
	FeatureName string `json:"featureName,omitempty"`
}

type LicenseUpdateStatus struct {
	LicenseId string `json:"licenseId,omitempty"`
	Result    string `json:"result,omitempty"`
	UserId    string `json:"userId,omitempty"`
}

type LicenseUser struct {
	Id       string               `json:"id,omitempty"`
	Licenses []*LicenseDefinition `json:"licenses,omitempty"`
	SelfUri  string               `json:"selfUri,omitempty"`
}

type Permissions struct {
	Ids []string `json:"ids,omitempty"`
}

type UserLicenses struct {
	Id       string   `json:"id,omitempty"`
	Licenses []string `json:"licenses,omitempty"`
	SelfUri  string   `json:"selfUri,omitempty"`
}

type UserLicensesEntityListing struct {
	Entities   []*UserLicenses `json:"entities,omitempty"`
	PageCount  int             `json:"pageCount,omitempty"`
	PageNumber int             `json:"pageNumber,omitempty"`
	PageSize   int             `json:"pageSize,omitempty"`
	Total      int64           `json:"total,omitempty"`
}
