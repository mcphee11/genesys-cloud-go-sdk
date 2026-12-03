package locations

type AddressableEntityRef struct {
	Id      string `json:"id,omitempty"`
	SelfUri string `json:"selfUri,omitempty"`
}

type LocationAddress struct {
	City        string `json:"city,omitempty"`
	Country     string `json:"country,omitempty"`
	CountryName string `json:"countryName,omitempty"`
	State       string `json:"state,omitempty"`
	Street1     string `json:"street1,omitempty"`
	Street2     string `json:"street2,omitempty"`
	Zipcode     string `json:"zipcode,omitempty"`
}

type LocationAddressVerificationDetails struct {
	DateFinished string `json:"dateFinished,omitempty"`
	DateStarted  string `json:"dateStarted,omitempty"`
	Service      string `json:"service,omitempty"`
	Status       string `json:"status,omitempty"`
}

type LocationCreateDefinition struct {
	Address         *LocationAddress         `json:"address,omitempty"`
	ContactUser     string                   `json:"contactUser,omitempty"`
	EmergencyNumber *LocationEmergencyNumber `json:"emergencyNumber,omitempty"`
	Name            string                   `json:"name,omitempty"`
	Notes           string                   `json:"notes,omitempty"`
	Path            []string                 `json:"path,omitempty"`
	State           string                   `json:"state,omitempty"`
	Version         int                      `json:"version,omitempty"`
}

type LocationDefinition struct {
	Address                    *LocationAddress                    `json:"address,omitempty"`
	AddressStored              bool                                `json:"addressStored,omitempty"`
	AddressVerificationDetails *LocationAddressVerificationDetails `json:"addressVerificationDetails,omitempty"`
	AddressVerified            bool                                `json:"addressVerified,omitempty"`
	ContactUser                *AddressableEntityRef               `json:"contactUser,omitempty"`
	EmergencyNumber            *LocationEmergencyNumber            `json:"emergencyNumber,omitempty"`
	FloorplanImage             []*LocationImage                    `json:"floorplanImage,omitempty"`
	Id                         string                              `json:"id,omitempty"`
	Images                     string                              `json:"images,omitempty"`
	Name                       string                              `json:"name,omitempty"`
	Notes                      string                              `json:"notes,omitempty"`
	Path                       []string                            `json:"path,omitempty"`
	ProfileImage               []*LocationImage                    `json:"profileImage,omitempty"`
	SelfUri                    string                              `json:"selfUri,omitempty"`
	State                      string                              `json:"state,omitempty"`
	Version                    int                                 `json:"version,omitempty"`
}

type LocationEmergencyNumber struct {
	E164   string `json:"e164,omitempty"`
	Number string `json:"number,omitempty"`
	Type   string `json:"type,omitempty"`
}

type LocationEntityListing struct {
	Entities    []*LocationDefinition `json:"entities,omitempty"`
	FirstUri    string                `json:"firstUri,omitempty"`
	LastUri     string                `json:"lastUri,omitempty"`
	NextUri     string                `json:"nextUri,omitempty"`
	PageCount   int                   `json:"pageCount,omitempty"`
	PageNumber  int                   `json:"pageNumber,omitempty"`
	PageSize    int                   `json:"pageSize,omitempty"`
	PreviousUri string                `json:"previousUri,omitempty"`
	SelfUri     string                `json:"selfUri,omitempty"`
	Total       int64                 `json:"total,omitempty"`
}

type LocationImage struct {
	ImageUri   string `json:"imageUri,omitempty"`
	Resolution string `json:"resolution,omitempty"`
}

type LocationSearchCriteria struct {
	DateFormat string                    `json:"dateFormat,omitempty"`
	EndValue   string                    `json:"endValue,omitempty"`
	Fields     []string                  `json:"fields,omitempty"`
	Group      []*LocationSearchCriteria `json:"group,omitempty"`
	Operator   string                    `json:"operator,omitempty"`
	StartValue string                    `json:"startValue,omitempty"`
	Type       string                    `json:"type,omitempty"`
	Value      string                    `json:"value,omitempty"`
	Values     []string                  `json:"values,omitempty"`
}

type LocationSearchRequest struct {
	Expand     []string                  `json:"expand,omitempty"`
	PageNumber int                       `json:"pageNumber,omitempty"`
	PageSize   int                       `json:"pageSize,omitempty"`
	Query      []*LocationSearchCriteria `json:"query,omitempty"`
	Sort       []*SearchSort             `json:"sort,omitempty"`
	SortBy     string                    `json:"sortBy,omitempty"`
	SortOrder  string                    `json:"sortOrder,omitempty"`
}

type LocationUpdateDefinition struct {
	Address         *LocationAddress         `json:"address,omitempty"`
	ContactUser     string                   `json:"contactUser,omitempty"`
	EmergencyNumber *LocationEmergencyNumber `json:"emergencyNumber,omitempty"`
	Name            string                   `json:"name,omitempty"`
	Notes           string                   `json:"notes,omitempty"`
	Path            []string                 `json:"path,omitempty"`
	State           string                   `json:"state,omitempty"`
	Version         int                      `json:"version,omitempty"`
}

type LocationsSearchResponse struct {
	CurrentPage  string                `json:"currentPage,omitempty"`
	NextPage     string                `json:"nextPage,omitempty"`
	PageCount    int                   `json:"pageCount,omitempty"`
	PageNumber   int                   `json:"pageNumber,omitempty"`
	PageSize     int                   `json:"pageSize,omitempty"`
	PreviousPage string                `json:"previousPage,omitempty"`
	Results      []*LocationDefinition `json:"results,omitempty"`
	Total        int64                 `json:"total,omitempty"`
	Types        []string              `json:"types,omitempty"`
}

type SearchSort struct {
	SortBy    string `json:"sortBy,omitempty"`
	SortOrder string `json:"sortOrder,omitempty"`
}
