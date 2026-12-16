package seeders

import (
	"log"

	"neosim_go/internal/modules/farmasi/obat/models"
	"neosim_go/internal/modules/farmasi/obat/tests/factories"

	"gorm.io/gorm"
)

// ObatJenisSeeder mengelola seeding data ObatJenis.
// Seeder tetap punya struct sendiri per entitas (bukan digabung ke seeder
// entitas utama), karena tidak ada interface/contract yang perlu di-embed —
// seeder cuma dipanggil manual dari cmd/seed, tidak lewat DI seperti
// repository/service/handler.
type ObatJenisSeeder struct {
	db *gorm.DB
}

func NewObatJenisSeeder(db *gorm.DB) *ObatJenisSeeder {
	return &ObatJenisSeeder{db: db}
}

func (s *ObatJenisSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_obat_obat_jeniss...")

	items := factories.NewObatJenisFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat ObatJenis: %v", err)
			continue
		}
		log.Printf("   ✅ ObatJenis '%s' dibuat.", item.Name)
	}

	log.Println("✅ farmasi_obat_obat_jeniss seeding selesai!")
	return nil
}

func (s *ObatJenisSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_obat_obat_jeniss...")
	if err := s.db.Exec("DELETE FROM farmasi_obat_obat_jeniss").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_obat_obat_jeniss_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

func (s *ObatJenisSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.ObatJenis{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewObatJenisFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
