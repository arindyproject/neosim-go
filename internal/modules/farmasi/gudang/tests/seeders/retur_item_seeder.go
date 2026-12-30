package seeders

import (
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"
	"neosim_go/internal/modules/farmasi/gudang/tests/factories"

	"gorm.io/gorm"
)

// ReturItemSeeder mengelola seeding data ReturItem.
// Seeder tetap punya struct sendiri per entitas (bukan digabung ke seeder
// entitas utama), karena tidak ada interface/contract yang perlu di-embed —
// seeder cuma dipanggil manual dari cmd/seed, tidak lewat DI seperti
// repository/service/handler.
type ReturItemSeeder struct {
	db *gorm.DB
}

func NewReturItemSeeder(db *gorm.DB) *ReturItemSeeder {
	return &ReturItemSeeder{db: db}
}

func (s *ReturItemSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_gudang_retur_items...")

	items := factories.NewReturItemFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat ReturItem: %v", err)
			continue
		}
		log.Printf("   ✅ ReturItem '%s' dibuat.", item.Name)
	}

	log.Println("✅ farmasi_gudang_retur_items seeding selesai!")
	return nil
}

func (s *ReturItemSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_gudang_retur_items...")
	if err := s.db.Exec("DELETE FROM farmasi_gudang_retur_items").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_gudang_retur_items_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

func (s *ReturItemSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.ReturItem{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewReturItemFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
