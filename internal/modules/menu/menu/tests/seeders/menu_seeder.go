package seeders

import (
	"log"

	"neosim_go/internal/modules/menu/menu/models"
	"neosim_go/internal/modules/menu/menu/tests/factories"

	"gorm.io/gorm"
)

// MenuSeeder mengelola seeding data Menu
type MenuSeeder struct {
	db *gorm.DB
}

func NewMenuSeeder(db *gorm.DB) *MenuSeeder {
	return &MenuSeeder{db: db}
}

func (s *MenuSeeder) Run() error {
	log.Println("🌱 Seeding menus...")

	items := factories.NewMenuFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat Menu: %v", err)
			continue
		}
		log.Printf("   ✅ Menu '%s' dibuat.", item.Name)
	}

	log.Println("✅ menus seeding selesai!")
	return nil
}

func (s *MenuSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data menus...")
	if err := s.db.Exec("DELETE FROM menus").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE menus_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

func (s *MenuSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.Menu{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewMenuFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
