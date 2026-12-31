package seeders

import (
	"embed"
	"encoding/json"
	"fmt"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed gudang_seed.json
var gudangJSONFS embed.FS

type FarmasiGudangSeedItem struct {
	Code                string  `json:"code"`
	Name                string  `json:"name"`
	Description         *string `json:"description"`
	IsAktif             *bool   `json:"is_aktif"`
	SatusehatLocationID *string `json:"satusehat_location_id"`
}

type FarmasiGudangSeeder struct{ db *gorm.DB }

func NewFarmasiGudangSeeder(db *gorm.DB) *FarmasiGudangSeeder {
	return &FarmasiGudangSeeder{db: db}
}

func (s *FarmasiGudangSeeder) Run() error {
	raw, err := gudangJSONFS.ReadFile("gudang_seed.json")
	if err != nil {
		return fmt.Errorf("baca seed gudang: %w", err)
	}
	var items []FarmasiGudangSeedItem
	if err := json.Unmarshal(raw, &items); err != nil {
		return fmt.Errorf("parse seed gudang: %w", err)
	}
	for _, it := range items {
		var n int64
		err := s.db.Model(&models.FarmasiGudang{}).
			Where("lower(code) = lower(?) OR lower(name) = lower(?)", it.Code, it.Name).
			Count(&n).Error
		if err != nil {
			return err
		}
		if n > 0 {
			log.Printf("gudang %s sudah ada, dilewati", it.Code)
			continue
		}
		m := models.FarmasiGudang{
			Code:                it.Code,
			Name:                it.Name,
			Description:         it.Description,
			IsAktif:             it.IsAktif,
			SatusehatLocationID: it.SatusehatLocationID,
		}
		if err := s.db.Create(&m).Error; err != nil {
			return fmt.Errorf("seed gudang %s: %w", it.Code, err)
		}
	}
	return nil
}

// Fresh bersifat DESTRUKTIF: menghapus permanen semua data gudang lalu mengisi ulang.
func (s *FarmasiGudangSeeder) Fresh() error {
	if err := s.db.Exec("DELETE FROM farmasi_gudangs").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_gudangs_id_seq RESTART WITH 1").Error; err != nil {
		return err
	}
	return s.Run()
}
