package seeders

import (
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"
	"neosim_go/internal/modules/farmasi/gudang/tests/factories"

	"gorm.io/gorm"
)

// LogSeeder mengelola seeding data Log.
// Seeder tetap punya struct sendiri per entitas (bukan digabung ke seeder
// entitas utama), karena tidak ada interface/contract yang perlu di-embed —
// seeder cuma dipanggil manual dari cmd/seed, tidak lewat DI seperti
// repository/service/handler.
type LogSeeder struct {
	db *gorm.DB
}

func NewLogSeeder(db *gorm.DB) *LogSeeder {
	return &LogSeeder{db: db}
}

func (s *LogSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_gudang_logs...")

	items := factories.NewLogFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat Log: %v", err)
			continue
		}
		log.Printf("   ✅ Log '%s' dibuat.", item.Name)
	}

	log.Println("✅ farmasi_gudang_logs seeding selesai!")
	return nil
}

func (s *LogSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_gudang_logs...")
	if err := s.db.Exec("DELETE FROM farmasi_gudang_logs").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_gudang_logs_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

func (s *LogSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.Log{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewLogFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
