package seeders

import (
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"
	"neosim_go/internal/modules/farmasi/gudang/tests/factories"

	"gorm.io/gorm"
)

// PenerimaanSeeder mengelola seeding data Penerimaan.
// Seeder tetap punya struct sendiri per entitas (bukan digabung ke seeder
// entitas utama), karena tidak ada interface/contract yang perlu di-embed —
// seeder cuma dipanggil manual dari cmd/seed, tidak lewat DI seperti
// repository/service/handler.
type PenerimaanSeeder struct {
	db *gorm.DB
}

func NewPenerimaanSeeder(db *gorm.DB) *PenerimaanSeeder {
	return &PenerimaanSeeder{db: db}
}

func (s *PenerimaanSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_gudang_penerimaans...")

	items := factories.NewPenerimaanFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat Penerimaan: %v", err)
			continue
		}
		log.Printf("   ✅ Penerimaan '%s' dibuat.", item.Name)
	}

	log.Println("✅ farmasi_gudang_penerimaans seeding selesai!")
	return nil
}

func (s *PenerimaanSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_gudang_penerimaans...")
	if err := s.db.Exec("DELETE FROM farmasi_gudang_penerimaans").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_gudang_penerimaans_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

func (s *PenerimaanSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.Penerimaan{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewPenerimaanFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
