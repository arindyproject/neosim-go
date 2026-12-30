package seeders

import (
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"
	"neosim_go/internal/modules/farmasi/gudang/tests/factories"

	"gorm.io/gorm"
)

// FarmasiGudangSeeder mengelola seeding data FarmasiGudang
type FarmasiGudangSeeder struct {
	db *gorm.DB
}

func NewFarmasiGudangSeeder(db *gorm.DB) *FarmasiGudangSeeder {
	return &FarmasiGudangSeeder{db: db}
}

func (s *FarmasiGudangSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_gudangs...")

	items := factories.NewFarmasiGudangFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat FarmasiGudang: %v", err)
			continue
		}
		log.Printf("   ✅ FarmasiGudang '%s' dibuat.", item.Name)
	}

	log.Println("✅ farmasi_gudangs seeding selesai!")
	return nil
}

func (s *FarmasiGudangSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_gudangs...")
	if err := s.db.Exec("DELETE FROM farmasi_gudangs").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_gudangs_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

func (s *FarmasiGudangSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.FarmasiGudang{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewFarmasiGudangFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
