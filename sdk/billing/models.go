package billing

type BillingUsage struct {
	Name       string                  `json:"name,omitempty"`
	Resources  []*BillingUsageResource `json:"resources,omitempty"`
	TotalUsage string                  `json:"totalUsage,omitempty"`
}

type BillingUsageReport struct {
	EndDate   string          `json:"endDate,omitempty"`
	Id        string          `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	SelfUri   string          `json:"selfUri,omitempty"`
	StartDate string          `json:"startDate,omitempty"`
	Status    string          `json:"status,omitempty"`
	Usages    []*BillingUsage `json:"usages,omitempty"`
}

type BillingUsageResource struct {
	Date string `json:"date,omitempty"`
	Name string `json:"name,omitempty"`
}

type NamedEntity struct {
	Id   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

type SubscriptionOverviewUsage struct {
	BundleQuantity    string `json:"bundleQuantity,omitempty"`
	Grouping          string `json:"grouping,omitempty"`
	IsCancellable     bool   `json:"isCancellable,omitempty"`
	IsThirdParty      bool   `json:"isThirdParty,omitempty"`
	Name              string `json:"name,omitempty"`
	OveragePrice      string `json:"overagePrice,omitempty"`
	PartNumber        string `json:"partNumber,omitempty"`
	PrepayPrice       string `json:"prepayPrice,omitempty"`
	PrepayQuantity    string `json:"prepayQuantity,omitempty"`
	UnitOfMeasureType string `json:"unitOfMeasureType,omitempty"`
	UsageNotes        string `json:"usageNotes,omitempty"`
	UsageQuantity     string `json:"usageQuantity,omitempty"`
}

type TrusteeBillingOverview struct {
	BillingPeriodEndDate   string                       `json:"billingPeriodEndDate,omitempty"`
	BillingPeriodStartDate string                       `json:"billingPeriodStartDate,omitempty"`
	ContractAmendmentDate  string                       `json:"contractAmendmentDate,omitempty"`
	ContractEffectiveDate  string                       `json:"contractEffectiveDate,omitempty"`
	ContractEndDate        string                       `json:"contractEndDate,omitempty"`
	Currency               string                       `json:"currency,omitempty"`
	EnabledProducts        []string                     `json:"enabledProducts,omitempty"`
	Id                     string                       `json:"id,omitempty"`
	InRampPeriod           bool                         `json:"inRampPeriod,omitempty"`
	MinimumMonthlyAmount   string                       `json:"minimumMonthlyAmount,omitempty"`
	Name                   string                       `json:"name,omitempty"`
	Organization           *NamedEntity                 `json:"organization,omitempty"`
	RampPeriodEndDate      string                       `json:"rampPeriodEndDate,omitempty"`
	RampPeriodStartDate    string                       `json:"rampPeriodStartDate,omitempty"`
	SelfUri                string                       `json:"selfUri,omitempty"`
	SubscriptionType       string                       `json:"subscriptionType,omitempty"`
	Usages                 []*SubscriptionOverviewUsage `json:"usages,omitempty"`
}
