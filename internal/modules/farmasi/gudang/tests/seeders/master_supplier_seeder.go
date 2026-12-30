package seeders

import (
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"
	"neosim_go/internal/modules/farmasi/gudang/tests/factories"

	"gorm.io/gorm"
)

// MasterSupplierSeeder mengelola seeding data MasterSupplier.
// Seeder tetap punya struct sendiri per entitas (bukan digabung ke seeder
// entitas utama), karena tidak ada interface/contract yang perlu di-embed —
// seeder cuma dipanggil manual dari cmd/seed, tidak lewat DI seperti
// repository/service/handler.
type MasterSupplierSeeder struct {
	db *gorm.DB
}

func NewMasterSupplierSeeder(db *gorm.DB) *MasterSupplierSeeder {
	return &MasterSupplierSeeder{db: db}
}

func (s *MasterSupplierSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_gudang_master_suppliers...")

	items := factories.NewMasterSupplierFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat MasterSupplier: %v", err)
			continue
		}
		log.Printf("   ✅ MasterSupplier '%s' dibuat.", item.Name)
	}

	log.Println("✅ farmasi_gudang_master_suppliers seeding selesai!")
	return nil
}

func (s *MasterSupplierSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_gudang_master_suppliers...")
	if err := s.db.Exec("DELETE FROM farmasi_gudang_master_suppliers").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_gudang_master_suppliers_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

func (s *MasterSupplierSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.MasterSupplier{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewMasterSupplierFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
