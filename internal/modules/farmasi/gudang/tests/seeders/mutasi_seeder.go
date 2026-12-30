package seeders

import (
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"
	"neosim_go/internal/modules/farmasi/gudang/tests/factories"

	"gorm.io/gorm"
)

// MutasiSeeder mengelola seeding data Mutasi.
// Seeder tetap punya struct sendiri per entitas (bukan digabung ke seeder
// entitas utama), karena tidak ada interface/contract yang perlu di-embed —
// seeder cuma dipanggil manual dari cmd/seed, tidak lewat DI seperti
// repository/service/handler.
type MutasiSeeder struct {
	db *gorm.DB
}

func NewMutasiSeeder(db *gorm.DB) *MutasiSeeder {
	return &MutasiSeeder{db: db}
}

func (s *MutasiSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_gudang_mutasis...")

	items := factories.NewMutasiFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat Mutasi: %v", err)
			continue
		}
		log.Printf("   ✅ Mutasi '%s' dibuat.", item.Name)
	}

	log.Println("✅ farmasi_gudang_mutasis seeding selesai!")
	return nil
}

func (s *MutasiSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_gudang_mutasis...")
	if err := s.db.Exec("DELETE FROM farmasi_gudang_mutasis").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_gudang_mutasis_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

func (s *MutasiSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.Mutasi{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewMutasiFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
