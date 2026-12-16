package seeders

import (
	"log"

	"neosim_go/internal/modules/farmasi/farmasi/models"
	"neosim_go/internal/modules/farmasi/farmasi/tests/factories"

	"gorm.io/gorm"
)

// FarmasiSeeder mengelola seeding data Farmasi
type FarmasiSeeder struct {
	db *gorm.DB
}

func NewFarmasiSeeder(db *gorm.DB) *FarmasiSeeder {
	return &FarmasiSeeder{db: db}
}

func (s *FarmasiSeeder) Run() error {
	log.Println("🌱 Seeding farmasis...")

	items := factories.NewFarmasiFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat Farmasi: %v", err)
			continue
		}
		log.Printf("   ✅ Farmasi '%s' dibuat.", item.Name)
	}

	log.Println("✅ farmasis seeding selesai!")
	return nil
}

func (s *FarmasiSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasis...")
	if err := s.db.Exec("DELETE FROM farmasis").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasis_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

func (s *FarmasiSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.Farmasi{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewFarmasiFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
