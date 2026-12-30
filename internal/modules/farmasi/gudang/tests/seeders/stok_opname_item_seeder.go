package seeders

import (
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"
	"neosim_go/internal/modules/farmasi/gudang/tests/factories"

	"gorm.io/gorm"
)

// StokOpnameItemSeeder mengelola seeding data StokOpnameItem.
// Seeder tetap punya struct sendiri per entitas (bukan digabung ke seeder
// entitas utama), karena tidak ada interface/contract yang perlu di-embed —
// seeder cuma dipanggil manual dari cmd/seed, tidak lewat DI seperti
// repository/service/handler.
type StokOpnameItemSeeder struct {
	db *gorm.DB
}

func NewStokOpnameItemSeeder(db *gorm.DB) *StokOpnameItemSeeder {
	return &StokOpnameItemSeeder{db: db}
}

func (s *StokOpnameItemSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_gudang_stok_opname_items...")

	items := factories.NewStokOpnameItemFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat StokOpnameItem: %v", err)
			continue
		}
		log.Printf("   ✅ StokOpnameItem '%s' dibuat.", item.Name)
	}

	log.Println("✅ farmasi_gudang_stok_opname_items seeding selesai!")
	return nil
}

func (s *StokOpnameItemSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_gudang_stok_opname_items...")
	if err := s.db.Exec("DELETE FROM farmasi_gudang_stok_opname_items").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_gudang_stok_opname_items_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

func (s *StokOpnameItemSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.StokOpnameItem{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewStokOpnameItemFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
