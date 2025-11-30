package armada

import (
	"errors"
	"inventory-system/configs"
	"time"
)

type ArmadaService struct{}

func (s *ArmadaService) AddArmada(a *Armada) error {
	if a.Name == "" || a.Plate == "" || a.Type == "" {
		return errors.New("semua field armada harus diisi")
	}
	return CreateArmada(a)
}

func (s *ArmadaService) GetAllArmada() ([]Armada, error) {
	return GetAllArmada()
}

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

	// simpan biaya
	if err := CreateArmadaCost(cost); err != nil {
		return err
	}

	// query ulang agar preload Armada
	return configs.DB.Preload("Armada").First(cost, cost.ID).Error
}

func (s *ArmadaService) GetArmadaCostReport(start, end string) ([]ArmadaCost, error) {
	return GetArmadaCostByDateRange(start, end)
}
