package dataprivacy

type MaskingRule struct {
	DateCreated         string   `json:"dateCreated,omitempty"`
	DateModified        string   `json:"dateModified,omitempty"`
	Definition          string   `json:"definition,omitempty"`
	Description         string   `json:"description,omitempty"`
	Direction           string   `json:"direction,omitempty"`
	Enabled             bool     `json:"enabled,omitempty"`
	Id                  string   `json:"id,omitempty"`
	Integrations        []string `json:"integrations,omitempty"`
	Name                string   `json:"name,omitempty"`
	SubstituteCharacter string   `json:"substituteCharacter,omitempty"`
	Type                string   `json:"type,omitempty"`
}

type MaskingRuleListing struct {
	Entities []*MaskingRule `json:"entities,omitempty"`
}

type MaskingRuleValidateRequest struct {
	Definition string `json:"definition,omitempty"`
	Text       string `json:"text,omitempty"`
}

type MaskingRuleValidateResponse struct {
	MaskedText        string `json:"maskedText,omitempty"`
	Valid             bool   `json:"valid,omitempty"`
	ValidationMessage string `json:"validationMessage,omitempty"`
}
