package seeders

import (
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"
	"neosim_go/internal/modules/farmasi/gudang/tests/factories"

	"gorm.io/gorm"
)

// SuratPesananSeeder mengelola seeding data SuratPesanan.
// Seeder tetap punya struct sendiri per entitas (bukan digabung ke seeder
// entitas utama), karena tidak ada interface/contract yang perlu di-embed —
// seeder cuma dipanggil manual dari cmd/seed, tidak lewat DI seperti
// repository/service/handler.
type SuratPesananSeeder struct {
	db *gorm.DB
}

func NewSuratPesananSeeder(db *gorm.DB) *SuratPesananSeeder {
	return &SuratPesananSeeder{db: db}
}

func (s *SuratPesananSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_gudang_surat_pesanans...")

	items := factories.NewSuratPesananFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat SuratPesanan: %v", err)
			continue
		}
		log.Printf("   ✅ SuratPesanan '%s' dibuat.", item.Name)
	}

	log.Println("✅ farmasi_gudang_surat_pesanans seeding selesai!")
	return nil
}

func (s *SuratPesananSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_gudang_surat_pesanans...")
	if err := s.db.Exec("DELETE FROM farmasi_gudang_surat_pesanans").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_gudang_surat_pesanans_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

func (s *SuratPesananSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.SuratPesanan{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewSuratPesananFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
