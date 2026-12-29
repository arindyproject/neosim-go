package seeders

import (
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"neosim_go/internal/modules/farmasi/obat/models"
	"neosim_go/internal/modules/farmasi/obat/tests/factories"
	"neosim_go/internal/shared/stringutil"

	"gorm.io/gorm"
)

//go:embed obat_seed.json
var obatJSONFS embed.FS

// ObatSeedItem merepresentasikan struktur JSON pada obat_seed.json
type ObatSeedItem struct {
	Code          *string  `json:"code"`
	KFCode        *string  `json:"kfa_code"`
	FHIRCode      *string  `json:"fhir_code"`
	BPJSCode      *string  `json:"bpjs_code"`
	Barcode       *string  `json:"barcode"`
	Name          string   `json:"name"`
	Keterangan    *string  `json:"keterangan"`
	Psikotropika  bool     `json:"psikotropika"`
	SupportBPJS   bool     `json:"support_bpjs"`
	SatuanBesarID int64    `json:"satuan_besar_id"`
	SatuanKecilID int64    `json:"satuan_kecil_id"`
	Pack          float64  `json:"pack"`
	JenisID       int64    `json:"jenis_id"`
	GolonganID    int64    `json:"golongan_id"`
	KategoriIDs   []int64  `json:"kategori_ids"`
	Margin        *float64 `json:"margin"`
	MarginKhusus  *float64 `json:"margin_khusus"`
	IsAktif       *bool    `json:"is_aktif"`
}

// FarmasiObatSeeder mengelola seeding data FarmasiObat dari obat_seed.json
type FarmasiObatSeeder struct {
	db *gorm.DB
}

func NewFarmasiObatSeeder(db *gorm.DB) *FarmasiObatSeeder {
	return &FarmasiObatSeeder{db: db}
}

func loadObatSeedData() ([]ObatSeedItem, error) {
	raw, err := obatJSONFS.ReadFile("obat_seed.json")
	if err != nil {
		return nil, fmt.Errorf("gagal membaca obat_seed.json: %w", err)
	}
	var items []ObatSeedItem
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("gagal parse obat_seed.json: %w", err)
	}
	return items, nil
}

func (s *FarmasiObatSeeder) existingKategoriIDs(ids []int64) []int64 {
	if len(ids) == 0 {
		return nil
	}
	unique := make([]int64, 0, len(ids))
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			unique = append(unique, id)
		}
	}
	if len(unique) == 0 {
		return nil
	}

	var validIDs []int64
	if err := s.db.Model(&models.ObatKategori{}).
		Where("id IN ? AND deleted_at IS NULL", unique).
		Pluck("id", &validIDs).Error; err != nil {
		log.Printf("   ⚠️  Gagal cek kategori valid: %v", err)
		return nil
	}
	return validIDs
}

func (s *FarmasiObatSeeder) Run() error {
	log.Println("🌱 Seeding farmasi_obats dari obat_seed.json...")

	seeds, err := loadObatSeedData()
	if err != nil {
		return err
	}

	createdBy := int64(1)
	updatedBy := int64(1)

	for _, src := range seeds {
		name := strings.TrimSpace(src.Name)
		if name == "" {
			continue
		}

		var existingCount int64
		s.db.Model(&models.FarmasiObat{}).Where("name = ? AND deleted_at IS NULL", name).Count(&existingCount)
		if existingCount > 0 {
			log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
			continue
		}

		margin := 20.0
		if src.Margin != nil {
			margin = *src.Margin
		}

		isAktif := true
		if src.IsAktif != nil {
			isAktif = *src.IsAktif
		}

		satuanBesarID := src.SatuanBesarID
		if satuanBesarID <= 0 {
			satuanBesarID = 1
		}
		satuanKecilID := src.SatuanKecilID
		if satuanKecilID <= 0 {
			satuanKecilID = 1
		}
		jenisID := src.JenisID
		if jenisID <= 0 {
			jenisID = 1
		}
		golonganID := src.GolonganID
		if golonganID <= 0 {
			golonganID = 1
		}

		item := &models.FarmasiObat{
			Code:          stringutil.TrimOrNil(src.Code),
			KFCode:        stringutil.TrimOrNil(src.KFCode),
			FHIRCode:      stringutil.TrimOrNil(src.FHIRCode),
			BPJSCode:      stringutil.TrimOrNil(src.BPJSCode),
			Barcode:       stringutil.TrimOrNil(src.Barcode),
			Name:          name,
			Keterangan:    stringutil.TrimOrNil(src.Keterangan),
			Psikotropika:  src.Psikotropika,
			SupportBPJS:   src.SupportBPJS,
			SatuanBesarID: satuanBesarID,
			SatuanKecilID: satuanKecilID,
			Pack:          src.Pack,
			JenisID:       jenisID,
			GolonganID:    golonganID,
			Margin:        margin,
			MarginKhusus:  src.MarginKhusus,
			IsAktif:       isAktif,
			CreatedBy:     &createdBy,
			UpdatedBy:     &updatedBy,
		}

		if err := s.db.Create(item).Error; err != nil {
			log.Printf("   ⚠️  Gagal membuat FarmasiObat '%s': %v", name, err)
			continue
		}

		validIDs := s.existingKategoriIDs(src.KategoriIDs)
		if len(validIDs) > 0 {
			kategoris := make([]models.ObatKategori, 0, len(validIDs))
			for _, kid := range validIDs {
				kategoris = append(kategoris, models.ObatKategori{ID: kid})
			}
			if err := s.db.Model(item).Association("Kategoris").Replace(kategoris); err != nil {
				log.Printf("   ⚠️  Gagal attach kategori untuk '%s': %v", name, err)
			}
		}

		log.Printf("   ✅ FarmasiObat '%s' dibuat.", item.Name)
	}

	log.Println("✅ farmasi_obats seeding selesai!")
	return nil
}

func (s *FarmasiObatSeeder) Fresh() error {
	log.Println("🗑️  Menghapus semua data farmasi_obats...")

	if err := s.db.Exec("DELETE FROM farmasi_obat_obat_kategori_pivots").Error; err != nil {
		return err
	}
	if err := s.db.Exec("DELETE FROM farmasi_obats").Error; err != nil {
		return err
	}
	if err := s.db.Exec("ALTER SEQUENCE farmasi_obats_id_seq RESTART WITH 1").Error; err != nil {
		log.Printf("Warning: Gagal reset sequence farmasi_obats: %v", err)
	}

	return s.Run()
}

func (s *FarmasiObatSeeder) seedDefault(name string) error {
	var count int64
	s.db.Model(&models.FarmasiObat{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		log.Printf("   ⏭️  '%s' sudah ada, skip.", name)
		return nil
	}
	item := factories.NewFarmasiObatFactory().With("name", name).Make()
	if err := s.db.Create(item).Error; err != nil {
		return err
	}
	log.Printf("   ✅ '%s' dibuat.", name)
	return nil
}
