package dataprivacy

type MaskingRule struct {
	DateCreated         *string  `json:"dateCreated,omitempty"`
	DateModified        *string  `json:"dateModified,omitempty"`
	Definition          string   `json:"definition"`
	Description         *string  `json:"description,omitempty"`
	Direction           *string  `json:"direction,omitempty"`
	Enabled             bool     `json:"enabled"`
	Id                  *string  `json:"id,omitempty"`
	Integrations        []string `json:"integrations,omitempty"`
	Name                string   `json:"name"`
	SubstituteCharacter string   `json:"substituteCharacter"`
	Type                string   `json:"type"`
}

type MaskingRuleListing struct {
	Entities []*MaskingRule `json:"entities,omitempty"`
}

type MaskingRuleValidateRequest struct {
	Definition string `json:"definition"`
	Text       string `json:"text"`
}

type MaskingRuleValidateResponse struct {
	MaskedText        *string `json:"maskedText,omitempty"`
	Valid             *bool   `json:"valid,omitempty"`
	ValidationMessage *string `json:"validationMessage,omitempty"`
}
