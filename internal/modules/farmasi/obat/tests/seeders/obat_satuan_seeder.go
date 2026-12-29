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

//go:embed obat_satuan_seed.json
var obatSatuanSeedJSON []byte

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

// loadSeedItems mem-parse file JSON seed yang di-embed.
func (s *ObatSatuanSeeder) loadSeedItems() ([]obatSatuanSeedItem, error) {
	var items []obatSatuanSeedItem
	if err := json.Unmarshal(obatSatuanSeedJSON, &items); err != nil {
		return nil, err
	}
	return items, nil
}

// ── Run ───────────────────────────────────────────────────────────────────────

func (s *ObatSatuanSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_obat_obat_satuans...")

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
		s.db.Model(&models.ObatSatuan{}).
			Where("(code = ? OR label = ?) AND deleted_at IS NULL", code, label).
			Count(&existingCount)
		if existingCount > 0 {
			log.Printf("   ⏭️  ObatSatuan '%s' (%s) sudah ada, skip.", label, code)
			continue
		}

		item := &models.ObatSatuan{
			Code:      code,
			Label:     label,
			FHIRCode:  stringutil.TrimOrNil(si.FHIRCode),
			CreatedBy: &actorID,
			UpdatedBy: &actorID,
		}
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat ObatSatuan '%s': %v", label, err)
			continue
		}
		log.Printf("   ✅ ObatSatuan '%s' dibuat.", item.Label)
	}

	log.Println("✅ farmasi_obat_obat_satuans seeding selesai!")
	return nil
}

// runFromFactory adalah fallback jika JSON gagal di-parse.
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
	s.db.Model(&models.ObatSatuan{}).Where("label = ? AND deleted_at IS NULL", label).Count(&count)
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
