package seeders

import (
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"
	"neosim_go/internal/modules/farmasi/gudang/tests/factories"

	"gorm.io/gorm"
)

// MasterTipePembayaranSeeder mengelola seeding data MasterTipePembayaran.
// Seeder tetap punya struct sendiri per entitas (bukan digabung ke seeder
// entitas utama), karena tidak ada interface/contract yang perlu di-embed —
// seeder cuma dipanggil manual dari cmd/seed, tidak lewat DI seperti
// repository/service/handler.
type MasterTipePembayaranSeeder struct {
	db *gorm.DB
}

func NewMasterTipePembayaranSeeder(db *gorm.DB) *MasterTipePembayaranSeeder {
	return &MasterTipePembayaranSeeder{db: db}
}

func (s *MasterTipePembayaranSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_gudang_master_tipe_pembayarans...")

	items := factories.NewMasterTipePembayaranFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat MasterTipePembayaran: %v", err)
			continue
		}
		log.Printf("   ✅ MasterTipePembayaran '%s' dibuat.", item.Name)
	}

	log.Println("✅ farmasi_gudang_master_tipe_pembayarans seeding selesai!")
	return nil
}

func (s *MasterTipePembayaranSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_gudang_master_tipe_pembayarans...")
	if err := s.db.Exec("DELETE FROM farmasi_gudang_master_tipe_pembayarans").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_gudang_master_tipe_pembayarans_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

func (s *MasterTipePembayaranSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.MasterTipePembayaran{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewMasterTipePembayaranFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
