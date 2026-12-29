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

//go:embed obat_kategori_seed.json
var obatKategoriSeedJSON []byte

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

// loadSeedItems mem-parse file JSON seed yang di-embed.
func (s *ObatKategoriSeeder) loadSeedItems() ([]obatKategoriSeedItem, error) {
	var items []obatKategoriSeedItem
	if err := json.Unmarshal(obatKategoriSeedJSON, &items); err != nil {
		return nil, err
	}
	return items, nil
}

// ── Run ───────────────────────────────────────────────────────────────────────

func (s *ObatKategoriSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_obat_obat_kategoris...")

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
		s.db.Model(&models.ObatKategori{}).
			Where("(code = ? OR label = ?) AND deleted_at IS NULL", code, label).
			Count(&existingCount)
		if existingCount > 0 {
			log.Printf("   ⏭️  ObatKategori '%s' (%s) sudah ada, skip.", label, code)
			continue
		}

		item := &models.ObatKategori{
			Code:      code,
			Label:     label,
			FHIRCode:  stringutil.TrimOrNil(si.FHIRCode),
			CreatedBy: &actorID,
			UpdatedBy: &actorID,
		}
		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat ObatKategori '%s': %v", label, err)
			continue
		}
		log.Printf("   ✅ ObatKategori '%s' dibuat.", item.Label)
	}

	log.Println("✅ farmasi_obat_obat_kategoris seeding selesai!")
	return nil
}

// runFromFactory adalah fallback jika JSON gagal di-parse.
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
	//log.Println("🗑️  Menghapus semua data farmasi_obat_obat_kategoris...")

	return s.Run()
}

// ── seedDefault ───────────────────────────────────────────────────────────────

func (s *ObatKategoriSeeder) seedDefault(label string) error {
	var count int64
	s.db.Model(&models.ObatKategori{}).Where("label = ? AND deleted_at IS NULL", label).Count(&count)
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
