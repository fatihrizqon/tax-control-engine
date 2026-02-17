package entity

type TaxProjectionResult struct {
	ProfitBeforeTax      float64  `json:"profit_before_tax"`
	EstimatedPPh         float64  `json:"estimated_pph"`
	NetPPN               float64  `json:"net_ppn"`
	TaxReserveSuggestion float64  `json:"tax_reserve_suggestion"`
	RiskScore            int      `json:"risk_score"`
	RiskLevel            string   `json:"risk_level"`
	RiskNotes            []string `json:"risk_notes"`
}
