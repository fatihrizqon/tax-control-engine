package entity

type TrialBalanceRow struct {
	AccountCode string
	AccountName string
	Debit       float64
	Credit      float64
}

type TrialBalanceAggregate struct {
	Revenue          float64
	COGS             float64
	OperatingExpense float64
	OtherIncome      float64
	OtherExpense     float64
	PPNMasukan       float64
	PPNKeluaran      float64
}
