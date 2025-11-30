package finance

type FinancialReport struct {
	StartDate    string  `json:"start_date"`
	EndDate      string  `json:"end_date"`
	TotalIncome  float64 `json:"total_income"`
	TotalExpense float64 `json:"total_expense"`
	NetBalance   float64 `json:"net_balance"`
}
