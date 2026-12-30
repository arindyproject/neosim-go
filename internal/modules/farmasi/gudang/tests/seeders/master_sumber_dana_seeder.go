package seeders

import (
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"
	"neosim_go/internal/modules/farmasi/gudang/tests/factories"

	"gorm.io/gorm"
)

// MasterSumberDanaSeeder mengelola seeding data MasterSumberDana.
// Seeder tetap punya struct sendiri per entitas (bukan digabung ke seeder
// entitas utama), karena tidak ada interface/contract yang perlu di-embed —
// seeder cuma dipanggil manual dari cmd/seed, tidak lewat DI seperti
// repository/service/handler.
type MasterSumberDanaSeeder struct {
	db *gorm.DB
}

func NewMasterSumberDanaSeeder(db *gorm.DB) *MasterSumberDanaSeeder {
	return &MasterSumberDanaSeeder{db: db}
}

func (s *MasterSumberDanaSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_gudang_master_sumber_danas...")

	items := factories.NewMasterSumberDanaFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat MasterSumberDana: %v", err)
			continue
		}
		log.Printf("   ✅ MasterSumberDana '%s' dibuat.", item.Name)
	}

	log.Println("✅ farmasi_gudang_master_sumber_danas seeding selesai!")
	return nil
}

func (s *MasterSumberDanaSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_gudang_master_sumber_danas...")
	if err := s.db.Exec("DELETE FROM farmasi_gudang_master_sumber_danas").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_gudang_master_sumber_danas_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

func (s *MasterSumberDanaSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.MasterSumberDana{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewMasterSumberDanaFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
