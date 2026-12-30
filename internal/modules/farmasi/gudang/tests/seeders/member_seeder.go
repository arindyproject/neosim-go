package seeders

import (
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"
	"neosim_go/internal/modules/farmasi/gudang/tests/factories"

	"gorm.io/gorm"
)

// MemberSeeder mengelola seeding data Member.
// Seeder tetap punya struct sendiri per entitas (bukan digabung ke seeder
// entitas utama), karena tidak ada interface/contract yang perlu di-embed —
// seeder cuma dipanggil manual dari cmd/seed, tidak lewat DI seperti
// repository/service/handler.
type MemberSeeder struct {
	db *gorm.DB
}

func NewMemberSeeder(db *gorm.DB) *MemberSeeder {
	return &MemberSeeder{db: db}
}

func (s *MemberSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_gudang_members...")

	items := factories.NewMemberFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat Member: %v", err)
			continue
		}
		log.Printf("   ✅ Member '%s' dibuat.", item.Name)
	}

	log.Println("✅ farmasi_gudang_members seeding selesai!")
	return nil
}

func (s *MemberSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_gudang_members...")
	if err := s.db.Exec("DELETE FROM farmasi_gudang_members").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_gudang_members_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

func (s *MemberSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.Member{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewMemberFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
