package seeders

import (
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"
	"neosim_go/internal/modules/farmasi/gudang/tests/factories"

	"gorm.io/gorm"
)

// PemusnahanSeeder mengelola seeding data Pemusnahan.
// Seeder tetap punya struct sendiri per entitas (bukan digabung ke seeder
// entitas utama), karena tidak ada interface/contract yang perlu di-embed —
// seeder cuma dipanggil manual dari cmd/seed, tidak lewat DI seperti
// repository/service/handler.
type PemusnahanSeeder struct {
	db *gorm.DB
}

func NewPemusnahanSeeder(db *gorm.DB) *PemusnahanSeeder {
	return &PemusnahanSeeder{db: db}
}

func (s *PemusnahanSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_gudang_pemusnahans...")

	items := factories.NewPemusnahanFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat Pemusnahan: %v", err)
			continue
		}
		log.Printf("   ✅ Pemusnahan '%s' dibuat.", item.Name)
	}

	log.Println("✅ farmasi_gudang_pemusnahans seeding selesai!")
	return nil
}

func (s *PemusnahanSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_gudang_pemusnahans...")
	if err := s.db.Exec("DELETE FROM farmasi_gudang_pemusnahans").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_gudang_pemusnahans_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

func (s *PemusnahanSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.Pemusnahan{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewPemusnahanFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
