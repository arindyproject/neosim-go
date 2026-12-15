package seeders

import (
	_ "embed"
	"encoding/json"
	"log"
	"neosim_go/internal/modules/menu/menu/models"
	"neosim_go/internal/modules/menu/menu/tests/factories"

	"gorm.io/gorm"
)

//go:embed menus.json
var menusJSON []byte

// MenuSeeder mengelola seeding data Menu
type MenuSeeder struct {
	db *gorm.DB
}

type jsonMenu struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	Link        string   `json:"link"`
	Icon        string   `json:"icon"`
	Order       int      `json:"order"`
	IsActive    bool     `json:"is_active"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
	ParentID    *int64   `json:"parent_id"`
}

func NewMenuSeeder(db *gorm.DB) *MenuSeeder {
	return &MenuSeeder{db: db}
}

func (s *MenuSeeder) Run() error {
	log.Println("🌱 Seeding menus...")

	var menuItems []models.Menu
	if err := json.Unmarshal(menusJSON, &menuItems); err != nil {
		return err
	}

	// Peta/Map untuk menyimpan referensi ID berdasarkan Name (guna efisiensi pencarian relasi)
	mapMenu := make(map[string]int64)
	for _, item := range menuItems {

		var existing models.Menu
		// Cek eksistensi agar tidak duplikat jika dijalankan ulang
		err := s.db.Where("name = ?", item.Name).First(&existing).Error
		if err == gorm.ErrRecordNotFound {
			if err := s.db.Create(&item).Error; err != nil {
				log.Printf("   ⚠️  Gagal membuat Menu: %v", err)
				continue
			}
			mapMenu[item.Name] = item.ID
			log.Printf("   ✅ Menu '%s' dibuat.", item.Name)
		} else {
			mapMenu[existing.Name] = existing.ID
		}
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
