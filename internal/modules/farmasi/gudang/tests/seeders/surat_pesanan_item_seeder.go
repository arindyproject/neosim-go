package seeders

import (
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"
	"neosim_go/internal/modules/farmasi/gudang/tests/factories"

	"gorm.io/gorm"
)

// SuratPesananItemSeeder mengelola seeding data SuratPesananItem.
// Seeder tetap punya struct sendiri per entitas (bukan digabung ke seeder
// entitas utama), karena tidak ada interface/contract yang perlu di-embed —
// seeder cuma dipanggil manual dari cmd/seed, tidak lewat DI seperti
// repository/service/handler.
type SuratPesananItemSeeder struct {
	db *gorm.DB
}

func NewSuratPesananItemSeeder(db *gorm.DB) *SuratPesananItemSeeder {
	return &SuratPesananItemSeeder{db: db}
}

func (s *SuratPesananItemSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_gudang_surat_pesanan_items...")

	items := factories.NewSuratPesananItemFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat SuratPesananItem: %v", err)
			continue
		}
		log.Printf("   ✅ SuratPesananItem '%s' dibuat.", item.Name)
	}

	log.Println("✅ farmasi_gudang_surat_pesanan_items seeding selesai!")
	return nil
}

func (s *SuratPesananItemSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_gudang_surat_pesanan_items...")
	if err := s.db.Exec("DELETE FROM farmasi_gudang_surat_pesanan_items").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_gudang_surat_pesanan_items_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

func (s *SuratPesananItemSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.SuratPesananItem{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewSuratPesananItemFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
