package utilities

type Certificate struct {
	Certificate string `json:"certificate"`
}

type CertificateDetails struct {
	ExpirationDate *string `json:"expirationDate,omitempty"`
	Expired        *bool   `json:"expired,omitempty"`
	IssueDate      *string `json:"issueDate,omitempty"`
	Issuer         *string `json:"issuer,omitempty"`
	SignatureValid *bool   `json:"signatureValid,omitempty"`
	Subject        *string `json:"subject,omitempty"`
	Valid          *bool   `json:"valid,omitempty"`
}

type IpAddressRange struct {
	Cidr      *string `json:"cidr,omitempty"`
	Direction *string `json:"direction,omitempty"`
	Region    *string `json:"region,omitempty"`
	Service   *string `json:"service,omitempty"`
}

type IpAddressRangeListing struct {
	Entities []*IpAddressRange `json:"entities,omitempty"`
}

type ParsedCertificate struct {
	CertificateDetails []*CertificateDetails `json:"certificateDetails,omitempty"`
}

type RegionTimeZone struct {
	CanonicalId *string `json:"canonicalId,omitempty"`
	Id          *string `json:"id,omitempty"`
	Name        *string `json:"name,omitempty"`
	Offset      *int64  `json:"offset,omitempty"`
	SelfUri     *string `json:"selfUri,omitempty"`
}

type ServerDate struct {
	CurrentDate *string `json:"currentDate,omitempty"`
}

type TimeZoneEntityListing struct {
	Entities    []*RegionTimeZone `json:"entities,omitempty"`
	FirstUri    *string           `json:"firstUri,omitempty"`
	LastUri     *string           `json:"lastUri,omitempty"`
	NextUri     *string           `json:"nextUri,omitempty"`
	PageCount   *int              `json:"pageCount,omitempty"`
	PageNumber  *int              `json:"pageNumber,omitempty"`
	PageSize    *int              `json:"pageSize,omitempty"`
	PreviousUri *string           `json:"previousUri,omitempty"`
	SelfUri     *string           `json:"selfUri,omitempty"`
	Total       *int64            `json:"total,omitempty"`
}
