package finance

type FinanceService struct{}

var financeService = FinanceService{}

func (s *FinanceService) GetReport(start, end string) (*FinancialReport, error) {
	return GetFinancialReport(start, end)
}
