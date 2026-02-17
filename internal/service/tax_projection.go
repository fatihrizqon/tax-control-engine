package service

import (
	"strings"

	"github.com/fatihrizqon/tax-control-engine/internal/entity"
)

type TaxProjectionService struct{}

func NewTaxProjectionService() *TaxProjectionService {
	return &TaxProjectionService{}
}

func (s *TaxProjectionService) Aggregate(rows []entity.TrialBalanceRow) entity.TrialBalanceAggregate {
	var agg entity.TrialBalanceAggregate

	for _, r := range rows {
		name := r.AccountName

		// Revenue utama (exclude lain-lain)
		if contains(name, "pendapatan", "revenue") && !contains(name, "lain") {
			agg.Revenue += r.Credit - r.Debit
			continue
		}

		// Other income
		if contains(name, "lain") && r.Credit > r.Debit {
			agg.OtherIncome += r.Credit - r.Debit
			continue
		}

		// COGS
		if contains(name, "hpp", "cogs", "harga pokok") {
			agg.COGS += r.Debit - r.Credit
			continue
		}

		// Operating expense (exclude hpp & lain-lain)
		if contains(name, "beban", "expense") && !contains(name, "harga pokok") {
			agg.OperatingExpense += r.Debit - r.Credit
			continue
		}

		// Other expense
		if contains(name, "lain") && r.Debit > r.Credit {
			agg.OtherExpense += r.Debit - r.Credit
			continue
		}

		// VAT
		if contains(name, "ppn keluaran") {
			agg.PPNKeluaran += r.Credit - r.Debit
			continue
		}

		if contains(name, "ppn masukan") {
			agg.PPNMasukan += r.Debit - r.Credit
			continue
		}
	}

	return agg
}

func (s *TaxProjectionService) Project(tb entity.TrialBalanceAggregate) entity.TaxProjectionResult {

	profitBeforeTax := tb.Revenue - tb.COGS - tb.OperatingExpense + tb.OtherIncome - tb.OtherExpense

	estimatedPPh := 0.22 * profitBeforeTax
	netPPN := tb.PPNKeluaran - tb.PPNMasukan

	taxReserve := estimatedPPh
	if netPPN > 0 {
		taxReserve += netPPN
	}

	risk := s.calculateRisk(tb, profitBeforeTax, netPPN)

	return entity.TaxProjectionResult{
		ProfitBeforeTax:      profitBeforeTax,
		EstimatedPPh:         estimatedPPh,
		NetPPN:               netPPN,
		TaxReserveSuggestion: taxReserve,
		RiskScore:            risk.Score,
		RiskLevel:            riskLevel(risk.Score),
		RiskNotes:            risk.Notes,
	}
}

func (s *TaxProjectionService) calculateRisk(tb entity.TrialBalanceAggregate, profit float64, netPPN float64) entity.RiskResult {
	score := 0
	notes := make([]string, 0)

	margin := 0.0
	if tb.Revenue != 0 {
		margin = profit / tb.Revenue * 100
	}

	if margin < 5 {
		score += 20
		notes = append(notes, "Low profit margin")
	}

	if netPPN < 0 {
		score += 15
		notes = append(notes, "Negative net PPN")
	}

	if profit < 0 {
		score += 20
		notes = append(notes, "Company in loss")
	}

	if score > 100 {
		score = 100
	}

	return entity.RiskResult{
		Score: score,
		Notes: notes,
	}
}

func riskLevel(score int) string {
	switch {
	case score >= 60:
		return "HIGH"
	case score >= 30:
		return "MEDIUM"
	default:
		return "LOW"
	}
}

func contains(text string, keywords ...string) bool {
	text = strings.ToLower(text)

	for _, k := range keywords {
		if strings.Contains(text, strings.ToLower(k)) {
			return true
		}
	}
	return false
}
