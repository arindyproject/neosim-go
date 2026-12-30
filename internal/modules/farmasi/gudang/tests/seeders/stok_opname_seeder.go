package seeders

import (
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"
	"neosim_go/internal/modules/farmasi/gudang/tests/factories"

	"gorm.io/gorm"
)

// StokOpnameSeeder mengelola seeding data StokOpname.
// Seeder tetap punya struct sendiri per entitas (bukan digabung ke seeder
// entitas utama), karena tidak ada interface/contract yang perlu di-embed —
// seeder cuma dipanggil manual dari cmd/seed, tidak lewat DI seperti
// repository/service/handler.
type StokOpnameSeeder struct {
	db *gorm.DB
}

func NewStokOpnameSeeder(db *gorm.DB) *StokOpnameSeeder {
	return &StokOpnameSeeder{db: db}
}

func (s *StokOpnameSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_gudang_stok_opnames...")

	items := factories.NewStokOpnameFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat StokOpname: %v", err)
			continue
		}
		log.Printf("   ✅ StokOpname '%s' dibuat.", item.Name)
	}

	log.Println("✅ farmasi_gudang_stok_opnames seeding selesai!")
	return nil
}

func (s *StokOpnameSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_gudang_stok_opnames...")
	if err := s.db.Exec("DELETE FROM farmasi_gudang_stok_opnames").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_gudang_stok_opnames_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

func (s *StokOpnameSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.StokOpname{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewStokOpnameFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
