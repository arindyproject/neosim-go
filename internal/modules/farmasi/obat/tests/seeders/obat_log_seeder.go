package seeders

import (
	"fmt"
	"log"
	"math/rand/v2"
	"time"

	"neosim_go/internal/modules/farmasi/obat/helpers"
	"neosim_go/internal/modules/farmasi/obat/models"
	"neosim_go/internal/modules/farmasi/obat/tests/factories"

	"gorm.io/gorm"
)

// seedLogPrefix menandai log contoh agar bisa dihapus oleh Fresh().
const seedLogPrefix = "DATA CONTOH: "

var seedKeterangan = []string{
	"Perbaikan penulisan nama",
	"Penyesuaian deskripsi",
	"Koreksi data input",
	"Pembaruan dari bagian farmasi",
}

var seedDeskripsi = []string{
	"Analgesik dan antipiretik",
	"Antibiotik spektrum luas",
	"Antihistamin",
	"Suplemen vitamin",
	"Obat saluran pencernaan",
}

// ObatLogSeeder mengisi log contoh.
type ObatLogSeeder struct {
	db *gorm.DB
}

func NewObatLogSeeder(db *gorm.DB) *ObatLogSeeder {
	return &ObatLogSeeder{db: db}
}

func (s *ObatLogSeeder) Run() error {
	// cegah data contoh menumpuk kalau seeder dijalankan ulang
	var count int64
	if err := s.db.Model(&models.ObatLog{}).
		Where("keterangan LIKE ?", seedLogPrefix+"%").
		Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		log.Println("⏭️  ObatLog contoh sudah ada, skip.")
		return nil
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		for obatID := int64(1); obatID <= 5; obatID++ {
			if err := seedObatLogs(tx, obatID); err != nil {
				return fmt.Errorf("gagal seed ObatLog obat %d: %w", obatID, err)
			}
		}
		log.Println("✅ ObatLog contoh untuk obat ID 1-5 dibuat.")
		return nil
	})
}

// Fresh hanya menghapus log contoh, lalu membuatnya ulang.
func (s *ObatLogSeeder) Fresh() error {
	if err := s.db.Where("keterangan LIKE ?", seedLogPrefix+"%").
		Delete(&models.ObatLog{}).Error; err != nil {
		return err
	}
	return s.Run()
}

func seedObatLogs(tx *gorm.DB, obatID int64) error {
	name := fmt.Sprintf("Obat Contoh %d", obatID)
	desc := pick(seedDeskripsi)
	waktu := time.Now().AddDate(0, 0, -30).Add(time.Duration(rand.IntN(24)) * time.Hour)

	create := func(aksi string, changes helpers.Changes) error {
		item := factories.NewObatLogFactory().
			With("obat_id", obatID).
			With("aksi", aksi).
			With("changes", changes).
			With("keterangan", seedLogPrefix+pick(seedKeterangan)).
			Make()
		item.CreatedAt = waktu
		return tx.Create(item).Error
	}

	if err := create("CREATE", helpers.Changes{
		"name":        {Old: nil, New: name},
		"description": {Old: nil, New: desc},
	}); err != nil {
		return err
	}

	total := 1 + rand.IntN(4) // 1 sampai 4 update
	for i := 1; i <= total; i++ {
		waktu = waktu.Add(time.Duration(24+rand.IntN(97)) * time.Hour)
		changes := helpers.Changes{}

		if rand.IntN(2) == 0 {
			newName := fmt.Sprintf("Obat Contoh %d rev.%d", obatID, i)
			changes["name"] = helpers.FieldChange{Old: name, New: newName}
			name = newName
		} else {
			newDesc := fmt.Sprintf("%s (revisi %d)", pick(seedDeskripsi), i)
			changes["description"] = helpers.FieldChange{Old: desc, New: newDesc}
			desc = newDesc
		}

		if err := create("UPDATE", changes); err != nil {
			return err
		}
	}
	return nil
}

func pick(items []string) string {
	return items[rand.IntN(len(items))]
}
