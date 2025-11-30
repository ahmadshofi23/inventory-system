package armada

import (
	"errors"
	"inventory-system/configs"
	"time"
)

type ArmadaService struct{}

// Tambah Armada
func (s *ArmadaService) AddArmada(a *Armada) error {
	if a.Name == "" || a.Plate == "" || a.Type == "" {
		return errors.New("semua field armada harus diisi")
	}
	a.CreatedAt = time.Now()
	a.UpdatedAt = time.Now()
	return CreateArmada(a)
}

// List Armada
func (s *ArmadaService) GetAllArmada() ([]Armada, error) {
	return GetAllArmada()
}

// Tambah Biaya Armada
func (s *ArmadaService) AddArmadaCost(cost *ArmadaCost) error {
	if _, err := GetArmadaByID(cost.ArmadaID); err != nil {
		return errors.New("armada tidak ditemukan")
	}
	if cost.Amount <= 0 {
		return errors.New("jumlah biaya harus > 0")
	}
	if cost.CreatedAt.IsZero() {
		cost.CreatedAt = time.Now()
	}
	cost.UpdatedAt = time.Now()

	// simpan biaya
	if err := CreateArmadaCost(cost); err != nil {
		return err
	}

	// preload Armada
	return configs.DB.Preload("Armada").First(cost, cost.ID).Error
}

// Laporan Biaya Armada
func (s *ArmadaService) GetArmadaCostReport(start, end string) ([]ArmadaCost, error) {
	return GetArmadaCostByDateRange(start, end)
}
