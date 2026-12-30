package seeders

import (
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"
	"neosim_go/internal/modules/farmasi/gudang/tests/factories"

	"gorm.io/gorm"
)

// StokKartuSeeder mengelola seeding data StokKartu.
// Seeder tetap punya struct sendiri per entitas (bukan digabung ke seeder
// entitas utama), karena tidak ada interface/contract yang perlu di-embed —
// seeder cuma dipanggil manual dari cmd/seed, tidak lewat DI seperti
// repository/service/handler.
type StokKartuSeeder struct {
	db *gorm.DB
}

func NewStokKartuSeeder(db *gorm.DB) *StokKartuSeeder {
	return &StokKartuSeeder{db: db}
}

func (s *StokKartuSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_gudang_stok_kartus...")

	items := factories.NewStokKartuFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat StokKartu: %v", err)
			continue
		}
		log.Printf("   ✅ StokKartu '%s' dibuat.", item.Name)
	}

	log.Println("✅ farmasi_gudang_stok_kartus seeding selesai!")
	return nil
}

func (s *StokKartuSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_gudang_stok_kartus...")
	if err := s.db.Exec("DELETE FROM farmasi_gudang_stok_kartus").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_gudang_stok_kartus_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

func (s *StokKartuSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.StokKartu{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewStokKartuFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
