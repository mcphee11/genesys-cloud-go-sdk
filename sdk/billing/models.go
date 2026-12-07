package billing

type BillingUsage struct {
	Name       string                  `json:"name"`
	Resources  []*BillingUsageResource `json:"resources"`
	TotalUsage string                  `json:"totalUsage"`
}

type BillingUsageReport struct {
	EndDate   string          `json:"endDate"`
	Id        *string         `json:"id,omitempty"`
	Name      *string         `json:"name,omitempty"`
	SelfUri   *string         `json:"selfUri,omitempty"`
	StartDate string          `json:"startDate"`
	Status    *string         `json:"status,omitempty"`
	Usages    []*BillingUsage `json:"usages"`
}

type BillingUsageResource struct {
	Date string `json:"date"`
	Name string `json:"name"`
}

type MeteredAppUsageCreate struct {
	AppId         string  `json:"appId"`
	Confirmation  *string `json:"confirmation,omitempty"`
	DateOccurred  string  `json:"dateOccurred"`
	Id            *string `json:"id,omitempty"`
	Name          *string `json:"name,omitempty"`
	SelfUri       *string `json:"selfUri,omitempty"`
	UsageQuantity float64 `json:"usageQuantity"`
}

type NamedEntity struct {
	Id   *string `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
}

type SubscriptionOverviewUsage struct {
	BundleQuantity    *string `json:"bundleQuantity,omitempty"`
	Grouping          string  `json:"grouping"`
	IsCancellable     *bool   `json:"isCancellable,omitempty"`
	IsThirdParty      *bool   `json:"isThirdParty,omitempty"`
	Name              string  `json:"name"`
	OveragePrice      *string `json:"overagePrice,omitempty"`
	PartNumber        string  `json:"partNumber"`
	PrepayPrice       *string `json:"prepayPrice,omitempty"`
	PrepayQuantity    string  `json:"prepayQuantity"`
	UnitOfMeasureType string  `json:"unitOfMeasureType"`
	UsageNotes        *string `json:"usageNotes,omitempty"`
	UsageQuantity     string  `json:"usageQuantity"`
}

type TrusteeBillingOverview struct {
	BillingPeriodEndDate   *string                      `json:"billingPeriodEndDate,omitempty"`
	BillingPeriodStartDate *string                      `json:"billingPeriodStartDate,omitempty"`
	ContractAmendmentDate  *string                      `json:"contractAmendmentDate,omitempty"`
	ContractEffectiveDate  *string                      `json:"contractEffectiveDate,omitempty"`
	ContractEndDate        *string                      `json:"contractEndDate,omitempty"`
	Currency               string                       `json:"currency"`
	EnabledProducts        []string                     `json:"enabledProducts"`
	Id                     *string                      `json:"id,omitempty"`
	InRampPeriod           *bool                        `json:"inRampPeriod,omitempty"`
	MinimumMonthlyAmount   *string                      `json:"minimumMonthlyAmount,omitempty"`
	Name                   *string                      `json:"name,omitempty"`
	Organization           *NamedEntity                 `json:"organization"`
	RampPeriodEndDate      *string                      `json:"rampPeriodEndDate,omitempty"`
	RampPeriodStartDate    *string                      `json:"rampPeriodStartDate,omitempty"`
	SelfUri                *string                      `json:"selfUri,omitempty"`
	SubscriptionType       string                       `json:"subscriptionType"`
	Usages                 []*SubscriptionOverviewUsage `json:"usages"`
}
