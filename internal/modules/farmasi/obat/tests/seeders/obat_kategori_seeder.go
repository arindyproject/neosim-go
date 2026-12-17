package seeders

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"

	"neosim_go/internal/modules/farmasi/obat/models"
	"neosim_go/internal/modules/farmasi/obat/tests/factories"

	"gorm.io/gorm"
)

// ObatKategoriSeeder mengelola seeding data ObatKategori.
// Seeder tetap punya struct sendiri per entitas (bukan digabung ke seeder
// entitas utama), karena tidak ada interface/contract yang perlu di-embed —
// seeder cuma dipanggil manual dari cmd/seed, tidak lewat DI seperti
// repository/service/handler.
type ObatKategoriSeeder struct {
	db *gorm.DB
}

func NewObatKategoriSeeder(db *gorm.DB) *ObatKategoriSeeder {
	return &ObatKategoriSeeder{db: db}
}

// ── JSON payload ──────────────────────────────────────────────────────────────

// obatKategoriSeedItem merepresentasikan satu baris data di file JSON.
type obatKategoriSeedItem struct {
	Code     string  `json:"code"`
	Label    string  `json:"label"`
	FHIRCode *string `json:"fhir_code"`
}

// seedFilePath mengembalikan path file JSON seed.
func (s *ObatKategoriSeeder) seedFilePath() string {
	return filepath.Join("internal", "modules", "farmasi", "obat", "seeders", "obat_kategori_seed.json")
}

// loadSeedItems membaca dan mem-parse file JSON seed.
func (s *ObatKategoriSeeder) loadSeedItems() ([]obatKategoriSeedItem, error) {
	raw, err := os.ReadFile(s.seedFilePath())
	if err != nil {
		return nil, err
	}
	var items []obatKategoriSeedItem
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	return items, nil
}

// ── Run ───────────────────────────────────────────────────────────────────────

func (s *ObatKategoriSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_obat_obat_kategoris...")

	seedItems, err := s.loadSeedItems()
	if err != nil {
		log.Printf("   ⚠️  Gagal membaca file seed JSON: %v", err)
		// fallback ke factory agar seeding tetap jalan
		return s.runFromFactory()
	}

	for _, si := range seedItems {
		item := &models.ObatKategori{
			Code:     si.Code,
			Label:    si.Label,
			FHIRCode: si.FHIRCode,
		}
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat ObatKategori '%s': %v", si.Label, err)
			continue
		}
		log.Printf("   ✅ ObatKategori '%s' dibuat.", item.Label)
	}

	log.Println("✅ farmasi_obat_obat_kategoris seeding selesai!")
	return nil
}

// runFromFactory adalah fallback jika file JSON tidak tersedia.
func (s *ObatKategoriSeeder) runFromFactory() error {
	items := factories.NewObatKategoriFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat ObatKategori: %v", err)
			continue
		}
		log.Printf("   ✅ ObatKategori '%s' dibuat.", item.Label)
	}
	log.Println("✅ farmasi_obat_obat_kategoris seeding selesai (fallback factory)!")
	return nil
}

// ── Fresh ─────────────────────────────────────────────────────────────────────

func (s *ObatKategoriSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_obat_obat_kategoris...")
	if err := s.db.Exec("DELETE FROM farmasi_obat_obat_kategoris").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_obat_obat_kategoris_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

// ── seedDefault ───────────────────────────────────────────────────────────────

func (s *ObatKategoriSeeder) seedDefault(label string) error {
	var count int64
	s.db.Model(&models.ObatKategori{}).Where("label = ?", label).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", label)
		return nil
	}
	item := factories.NewObatKategoriFactory().With("label", label).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", label)
	return nil
}
