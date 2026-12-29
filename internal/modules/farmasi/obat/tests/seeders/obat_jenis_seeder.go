package seeders

import (
	_ "embed"
	"encoding/json"
	"log"
	"strings"

	"neosim_go/internal/modules/farmasi/obat/models"
	"neosim_go/internal/modules/farmasi/obat/tests/factories"
	"neosim_go/internal/shared/stringutil"

	"gorm.io/gorm"
)

//go:embed obat_jenis_seed.json
var obatJenisSeedJSON []byte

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

// loadSeedItems mem-parse file JSON seed yang di-embed.
func (s *ObatJenisSeeder) loadSeedItems() ([]obatJenisSeedItem, error) {
	var items []obatJenisSeedItem
	if err := json.Unmarshal(obatJenisSeedJSON, &items); err != nil {
		return nil, err
	}
	return items, nil
}

// ── Run ───────────────────────────────────────────────────────────────────────

func (s *ObatJenisSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_obat_obat_jeniss...")

	seedItems, err := s.loadSeedItems()
	if err != nil {
		log.Printf("   ⚠️  Gagal parse file seed JSON: %v", err)
		// fallback ke factory agar seeding tetap jalan
		return s.runFromFactory()
	}

	actorID := int64(1)

	for _, si := range seedItems {
		code := strings.TrimSpace(si.Code)
		label := strings.TrimSpace(si.Label)
		if code == "" || label == "" {
			continue
		}

		var existingCount int64
		s.db.Model(&models.ObatJenis{}).
			Where("(code = ? OR label = ?) AND deleted_at IS NULL", code, label).
			Count(&existingCount)
		if existingCount > 0 {
			log.Printf("   ⏭️  ObatJenis '%s' (%s) sudah ada, skip.", label, code)
			continue
		}

		item := &models.ObatJenis{
			Code:      code,
			Label:     label,
			FHIRCode:  stringutil.TrimOrNil(si.FHIRCode),
			CreatedBy: &actorID,
			UpdatedBy: &actorID,
		}
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat ObatJenis '%s': %v", label, err)
			continue
		}
		log.Printf("   ✅ ObatJenis '%s' dibuat.", item.Label)
	}

	log.Println("✅ farmasi_obat_obat_jeniss seeding selesai!")
	return nil
}

// runFromFactory adalah fallback jika JSON gagal di-parse.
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
	s.db.Model(&models.ObatJenis{}).Where("label = ? AND deleted_at IS NULL", label).Count(&count)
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
