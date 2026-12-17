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

// ObatJenisSeeder mengelola seeding data ObatJenis.
// Seeder tetap punya struct sendiri per entitas (bukan digabung ke seeder
// entitas utama), karena tidak ada interface/contract yang perlu di-embed —
// seeder cuma dipanggil manual dari cmd/seed, tidak lewat DI seperti
// repository/service/handler.
type ObatJenisSeeder struct {
	db *gorm.DB
}

func NewObatJenisSeeder(db *gorm.DB) *ObatJenisSeeder {
	return &ObatJenisSeeder{db: db}
}

// ── JSON payload ──────────────────────────────────────────────────────────────

// obatJenisSeedItem merepresentasikan satu baris data di file JSON.
type obatJenisSeedItem struct {
	Code     string  `json:"code"`
	Label    string  `json:"label"`
	FHIRCode *string `json:"fhir_code"`
}

// seedFilePath mengembalikan path file JSON seed.
func (s *ObatJenisSeeder) seedFilePath() string {
	return filepath.Join("internal", "modules", "farmasi", "obat", "seeders", "obat_jenis_seed.json")
}

// loadSeedItems membaca dan mem-parse file JSON seed.
func (s *ObatJenisSeeder) loadSeedItems() ([]obatJenisSeedItem, error) {
	raw, err := os.ReadFile(s.seedFilePath())
	if err != nil {
		return nil, err
	}
	var items []obatJenisSeedItem
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	return items, nil
}

// ── Run ───────────────────────────────────────────────────────────────────────

func (s *ObatJenisSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_obat_obat_jeniss...")

	seedItems, err := s.loadSeedItems()
	if err != nil {
		log.Printf("   ⚠️  Gagal membaca file seed JSON: %v", err)
		// fallback ke factory agar seeding tetap jalan
		return s.runFromFactory()
	}

	for _, si := range seedItems {
		item := &models.ObatJenis{
			Code:     si.Code,
			Label:    si.Label,
			FHIRCode: si.FHIRCode,
		}
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat ObatJenis '%s': %v", si.Label, err)
			continue
		}
		log.Printf("   ✅ ObatJenis '%s' dibuat.", item.Label)
	}

	log.Println("✅ farmasi_obat_obat_jeniss seeding selesai!")
	return nil
}

// runFromFactory adalah fallback jika file JSON tidak tersedia.
func (s *ObatJenisSeeder) runFromFactory() error {
	items := factories.NewObatJenisFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat ObatJenis: %v", err)
			continue
		}
		log.Printf("   ✅ ObatJenis '%s' dibuat.", item.Label)
	}
	log.Println("✅ farmasi_obat_obat_jeniss seeding selesai (fallback factory)!")
	return nil
}

// ── Fresh ─────────────────────────────────────────────────────────────────────

func (s *ObatJenisSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_obat_obat_jeniss...")
	if err := s.db.Exec("DELETE FROM farmasi_obat_obat_jeniss").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_obat_obat_jeniss_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

// ── seedDefault ───────────────────────────────────────────────────────────────

func (s *ObatJenisSeeder) seedDefault(label string) error {
	var count int64
	s.db.Model(&models.ObatJenis{}).Where("label = ?", label).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", label)
		return nil
	}
	item := factories.NewObatJenisFactory().With("label", label).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", label)
	return nil
}
