package seeders

import (
	"log"

	"neosim_go/internal/modules/farmasi/obat/models"
	"neosim_go/internal/modules/farmasi/obat/tests/factories"

	"gorm.io/gorm"
)

// ObatRakSeeder mengelola seeding data ObatRak.
// Seeder tetap punya struct sendiri per entitas (bukan digabung ke seeder
// entitas utama), karena tidak ada interface/contract yang perlu di-embed —
// seeder cuma dipanggil manual dari cmd/seed, tidak lewat DI seperti
// repository/service/handler.
type ObatRakSeeder struct {
	db *gorm.DB
}

func NewObatRakSeeder(db *gorm.DB) *ObatRakSeeder {
	return &ObatRakSeeder{db: db}
}

func (s *ObatRakSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_obat_obat_raks...")

	items := factories.NewObatRakFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat ObatRak: %v", err)
			continue
		}
		log.Printf("   ✅ ObatRak '%s' dibuat.", item.Name)
	}

	log.Println("✅ farmasi_obat_obat_raks seeding selesai!")
	return nil
}

func (s *ObatRakSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_obat_obat_raks...")
	if err := s.db.Exec("DELETE FROM farmasi_obat_obat_raks").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_obat_obat_raks_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

func (s *ObatRakSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.ObatRak{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewObatRakFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
