package armada

import (
	"inventory-system/configs"
	"time"
)

// ================= Armada =================

func CreateArmada(a *Armada) error {
	return configs.DB.Create(a).Error
}

func GetAllArmada() ([]Armada, error) {
	var list []Armada
	err := configs.DB.Find(&list).Error
	return list, err
}

func GetArmadaByID(id uint) (*Armada, error) {
	var a Armada
	if err := configs.DB.First(&a, id).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

// ================= Armada Cost =================

func CreateArmadaCost(cost *ArmadaCost) error {
	return configs.DB.Create(cost).Error
}

func GetArmadaCostByDateRange(startStr, endStr string) ([]ArmadaCost, error) {
	var list []ArmadaCost

	// parse tanggal
	start, err := time.Parse("2006-01-02", startStr)
	if err != nil {
		return nil, err
	}

	end, err := time.Parse("2006-01-02", endStr)
	if err != nil {
		return nil, err
	}
	end = end.AddDate(0, 0, 1).Add(-time.Nanosecond) // inklusif sampai akhir hari

	// query dengan preload Armada
	err = configs.DB.Preload("Armada").
		Where("created_at BETWEEN ? AND ?", start, end).
		Order("created_at DESC").
		Find(&list).Error
	return list, err
}
