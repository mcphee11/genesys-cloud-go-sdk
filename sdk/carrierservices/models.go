package carrierservices

type EmergencyLocation struct {
	Address *LocationAddress `json:"address,omitempty"`
	Did     string           `json:"did,omitempty"`
	Id      string           `json:"id,omitempty"`
	Name    string           `json:"name,omitempty"`
	SelfUri string           `json:"selfUri,omitempty"`
	Source  string           `json:"source,omitempty"`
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
