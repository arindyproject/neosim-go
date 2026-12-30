package seeders

import (
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"
	"neosim_go/internal/modules/farmasi/gudang/tests/factories"

	"gorm.io/gorm"
)

// StokSeeder mengelola seeding data Stok.
// Seeder tetap punya struct sendiri per entitas (bukan digabung ke seeder
// entitas utama), karena tidak ada interface/contract yang perlu di-embed —
// seeder cuma dipanggil manual dari cmd/seed, tidak lewat DI seperti
// repository/service/handler.
type StokSeeder struct {
	db *gorm.DB
}

func NewStokSeeder(db *gorm.DB) *StokSeeder {
	return &StokSeeder{db: db}
}

func (s *StokSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_gudang_stoks...")

	items := factories.NewStokFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat Stok: %v", err)
			continue
		}
		log.Printf("   ✅ Stok '%s' dibuat.", item.Name)
	}

	log.Println("✅ farmasi_gudang_stoks seeding selesai!")
	return nil
}

func (s *StokSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_gudang_stoks...")
	if err := s.db.Exec("DELETE FROM farmasi_gudang_stoks").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_gudang_stoks_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

func (s *StokSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.Stok{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewStokFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
