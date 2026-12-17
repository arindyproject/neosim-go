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

// ObatSatuanSeeder mengelola seeding data ObatSatuan.
// Seeder tetap punya struct sendiri per entitas (bukan digabung ke seeder
// entitas utama), karena tidak ada interface/contract yang perlu di-embed —
// seeder cuma dipanggil manual dari cmd/seed, tidak lewat DI seperti
// repository/service/handler.
type ObatSatuanSeeder struct {
	db *gorm.DB
}

func NewObatSatuanSeeder(db *gorm.DB) *ObatSatuanSeeder {
	return &ObatSatuanSeeder{db: db}
}

// ── JSON payload ──────────────────────────────────────────────────────────────

// obatSatuanSeedItem merepresentasikan satu baris data di file JSON.
type obatSatuanSeedItem struct {
	Code     string  `json:"code"`
	Label    string  `json:"label"`
	FHIRCode *string `json:"fhir_code"`
}

// seedFilePath mengembalikan path file JSON seed.
func (s *ObatSatuanSeeder) seedFilePath() string {
	return filepath.Join("internal", "modules", "farmasi", "obat", "seeders", "obat_satuan_seed.json")
}

// loadSeedItems membaca dan mem-parse file JSON seed.
func (s *ObatSatuanSeeder) loadSeedItems() ([]obatSatuanSeedItem, error) {
	raw, err := os.ReadFile(s.seedFilePath())
	if err != nil {
		return nil, err
	}
	var items []obatSatuanSeedItem
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	return items, nil
}

// ── Run ───────────────────────────────────────────────────────────────────────

func (s *ObatSatuanSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_obat_obat_satuans...")

	seedItems, err := s.loadSeedItems()
	if err != nil {
		log.Printf("   ⚠️  Gagal membaca file seed JSON: %v", err)
		// fallback ke factory agar seeding tetap jalan
		return s.runFromFactory()
	}

	for _, si := range seedItems {
		item := &models.ObatSatuan{
			Code:     si.Code,
			Label:    si.Label,
			FHIRCode: si.FHIRCode,
		}
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat ObatSatuan '%s': %v", si.Label, err)
			continue
		}
		log.Printf("   ✅ ObatSatuan '%s' dibuat.", item.Label)
	}

	log.Println("✅ farmasi_obat_obat_satuans seeding selesai!")
	return nil
}

// runFromFactory adalah fallback jika file JSON tidak tersedia.
func (s *ObatSatuanSeeder) runFromFactory() error {
	items := factories.NewObatSatuanFactory().MakeMany(10)
	for _, item := range items {
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat ObatSatuan: %v", err)
			continue
		}
		log.Printf("   ✅ ObatSatuan '%s' dibuat.", item.Label)
	}
	log.Println("✅ farmasi_obat_obat_satuans seeding selesai (fallback factory)!")
	return nil
}

// ── Fresh ─────────────────────────────────────────────────────────────────────

func (s *ObatSatuanSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_obat_obat_satuans...")
	if err := s.db.Exec("DELETE FROM farmasi_obat_obat_satuans").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_obat_obat_satuans_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence: %v", err)
	}
	return s.Run()
}

// ── seedDefault ───────────────────────────────────────────────────────────────

func (s *ObatSatuanSeeder) seedDefault(label string) error {
	var count int64
	s.db.Model(&models.ObatSatuan{}).Where("label = ?", label).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", label)
		return nil
	}
	item := factories.NewObatSatuanFactory().With("label", label).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", label)
	return nil
}
