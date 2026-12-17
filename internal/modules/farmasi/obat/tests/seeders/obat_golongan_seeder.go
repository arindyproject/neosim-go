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

// ObatGolonganSeeder mengelola seeding data ObatGolongan.
// Seeder tetap punya struct sendiri per entitas (bukan digabung ke seeder
// entitas utama), karena tidak ada interface/contract yang perlu di-embed —
// seeder cuma dipanggil manual dari cmd/seed, tidak lewat DI seperti
// repository/service/handler.
type ObatGolonganSeeder struct {
	db *gorm.DB
}

func NewObatGolonganSeeder(db *gorm.DB) *ObatGolonganSeeder {
	return &ObatGolonganSeeder{db: db}
}

// ── JSON payload ──────────────────────────────────────────────────────────────

// obatGolonganSeedItem merepresentasikan satu baris data di file JSON.
type obatGolonganSeedItem struct {
	Code     string  `json:"code"`
	Label    string  `json:"label"`
	FHIRCode *string `json:"fhir_code"`
}

// seedFilePath mengembalikan path file JSON seed.
// File JSON diletakkan di folder yang sama dengan seeder ini.
func (s *ObatGolonganSeeder) seedFilePath() string {
	return filepath.Join("internal", "modules", "farmasi", "obat", "seeders", "obat_golongan_seed.json")
}

// loadSeedItems membaca dan mem-parse file JSON seed.
func (s *ObatGolonganSeeder) loadSeedItems() ([]obatGolonganSeedItem, error) {
	raw, err := os.ReadFile(s.seedFilePath())
	if err != nil {
		return nil, err
	}
	var items []obatGolonganSeedItem
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	return items, nil
}

// ── Run ───────────────────────────────────────────────────────────────────────

func (s *ObatGolonganSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_obat_obat_golongans...")

	seedItems, err := s.loadSeedItems()
	if err != nil {
		log.Printf("   ⚠️  Gagal membaca file seed JSON: %v", err)
		// fallback ke factory agar seeding tetap jalan
		return s.runFromFactory()
	}

	for _, si := range seedItems {
		item := &models.ObatGolongan{
			Code:     si.Code,
			Label:    si.Label,
			FHIRCode: si.FHIRCode,
		}
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat ObatGolongan '%s': %v", si.Label, err)
			continue
		}
		log.Printf("   ✅ ObatGolongan '%s' dibuat.", item.Label)
	}

	log.Println("✅ farmasi_obat_obat_golongans seeding selesai!")
	return nil
}

// runFromFactory adalah fallback jika file JSON tidak tersedia.
func (s *ObatGolonganSeeder) runFromFactory() error {
	items := factories.NewObatGolonganFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat ObatGolongan: %v", err)
			continue
		}
		log.Printf("   ✅ ObatGolongan '%s' dibuat.", item.Label)
	}
	log.Println("✅ farmasi_obat_obat_golongans seeding selesai (fallback factory)!")
	return nil
}

// ── Fresh ─────────────────────────────────────────────────────────────────────

func (s *ObatGolonganSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_obat_obat_golongans...")
	if err := s.db.Exec("DELETE FROM farmasi_obat_obat_golongans").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_obat_obat_golongans_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

// ── seedDefault ───────────────────────────────────────────────────────────────

func (s *ObatGolonganSeeder) seedDefault(label string) error {
	var count int64
	s.db.Model(&models.ObatGolongan{}).Where("label = ?", label).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", label)
		return nil
	}
	item := factories.NewObatGolonganFactory().With("label", label).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", label)
	return nil
}
