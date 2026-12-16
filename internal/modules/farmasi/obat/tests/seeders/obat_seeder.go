package seeders

import (
	"log"

	"neosim_go/internal/modules/farmasi/obat/models"
	"neosim_go/internal/modules/farmasi/obat/tests/factories"

	"gorm.io/gorm"
)

// FarmasiObatSeeder mengelola seeding data FarmasiObat
type FarmasiObatSeeder struct {
	db *gorm.DB
}

func NewFarmasiObatSeeder(db *gorm.DB) *FarmasiObatSeeder {
	return &FarmasiObatSeeder{db: db}
}

func (s *FarmasiObatSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_obats...")

	items := factories.NewFarmasiObatFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat FarmasiObat: %v", err)
			continue
		}
		log.Printf("   ✅ FarmasiObat '%s' dibuat.", item.Name)
	}

	log.Println("✅ farmasi_obats seeding selesai!")
	return nil
}

func (s *FarmasiObatSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_obats...")
	if err := s.db.Exec("DELETE FROM farmasi_obats").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_obats_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

func (s *FarmasiObatSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.FarmasiObat{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewFarmasiObatFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
