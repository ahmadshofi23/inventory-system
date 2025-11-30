package finance

import (
	"inventory-system/internal/armada"
	"inventory-system/internal/sale"
)

type FinancialReport struct {
	StartDate    string  `json:"start_date"`
	EndDate      string  `json:"end_date"`
	TotalIncome  float64 `json:"total_income"`
	TotalExpense float64 `json:"total_expense"`
	NetBalance   float64 `json:"net_balance"`

	ItemSalesDetail []sale.ItemOut      `json:"income_detail"`
	ExpanseDetail   []armada.ArmadaCost `json:"expense_detail"`
}
