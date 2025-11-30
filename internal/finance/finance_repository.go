package finance

import (
	"inventory-system/configs"
	"inventory-system/internal/armada"
	"inventory-system/internal/sale"
	"time"
)

func GetFinancialReport(startStr, endStr string) (*FinancialReport, error) {
	start, err := time.Parse("2006-01-02", startStr)
	if err != nil {
		return nil, err
	}
	end, err := time.Parse("2006-01-02", endStr)
	if err != nil {
		return nil, err
	}
	// akhir hari inklusif
	end = end.AddDate(0, 0, 1).Add(-time.Nanosecond)

	report := &FinancialReport{
		StartDate: startStr,
		EndDate:   endStr,
	}

	// total pemasukan dari ItemOut
	var totalIncome float64
	type Result struct {
		Sum float64
	}
	var income Result
	err = configs.DB.Model(&sale.ItemOut{}).
		Select("SUM(qty * price) as sum").
		Where("created_at BETWEEN ? AND ?", start, end).
		Scan(&income).Error
	if err != nil {
		return nil, err
	}
	totalIncome = income.Sum

	// total pengeluaran dari ArmadaCost
	var expense Result
	err = configs.DB.Model(&armada.ArmadaCost{}).
		Select("SUM(amount) as sum").
		Where("created_at BETWEEN ? AND ?", start, end).
		Scan(&expense).Error
	if err != nil {
		return nil, err
	}
	report.ItemSalesDetail = []sale.ItemOut{}
	configs.DB.Where("created_at BETWEEN ? AND ?", start, end).Find(&report.ItemSalesDetail)

	report.ExpanseDetail = []armada.ArmadaCost{}
	err = configs.DB.Preload("Armada").
		Where("created_at BETWEEN ? AND ?", start, end).
		Find(&report.ExpanseDetail).Error
	if err != nil {
		return nil, err
	}

	report.TotalIncome = totalIncome
	report.TotalExpense = expense.Sum
	report.NetBalance = totalIncome - expense.Sum

	return report, nil
}
