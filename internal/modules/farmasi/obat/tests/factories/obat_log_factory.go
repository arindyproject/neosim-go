package factories

import (
	"encoding/json"
	"fmt"

	"neosim_go/internal/modules/farmasi/obat/helpers"
	"neosim_go/internal/modules/farmasi/obat/models"
)

// ObatLogFactory membuat data ObatLog untuk testing.
// Memakai 'rng' package-level dari factory entitas utama.
type ObatLogFactory struct {
	overrides map[string]any
}

func NewObatLogFactory() *ObatLogFactory {
	return &ObatLogFactory{overrides: make(map[string]any)}
}

// With menimpa field: obat_id (int64), aksi (string),
// changes (helpers.Changes), keterangan (string), created_by (int64).
func (f *ObatLogFactory) With(field string, value any) *ObatLogFactory {
	f.overrides[field] = value
	return f
}

func (f *ObatLogFactory) Make() *models.ObatLog {
	idx := rng.Intn(999999)

	obatID := int64(1)
	if v, ok := f.overrides["obat_id"].(int64); ok {
		obatID = v
	}

	aksi := "UPDATE"
	if v, ok := f.overrides["aksi"].(string); ok {
		aksi = v
	}

	changes := defaultChanges(aksi, idx)
	if v, ok := f.overrides["changes"].(helpers.Changes); ok {
		changes = v
	}

	ket := fmt.Sprintf("Keterangan log %d", idx)
	if v, ok := f.overrides["keterangan"].(string); ok {
		ket = v
	}

	createdBy := int64(1)
	if v, ok := f.overrides["created_by"].(int64); ok {
		createdBy = v
	}

	// helpers.Changes hanya berisi string dan nil di factory ini.
	raw, err := json.Marshal(changes)
	if err != nil {
		panic(fmt.Sprintf("factory ObatLog: %v", err))
	}

	return &models.ObatLog{
		ObatID:     obatID,
		Aksi:       aksi,
		Changes:    raw,
		Keterangan: &ket,
		CreatedBy:  &createdBy,
	}
}

func (f *ObatLogFactory) MakeMany(count int) []*models.ObatLog {
	items := make([]*models.ObatLog, count)
	for i := range items {
		items[i] = f.Make()
	}
	return items
}

func defaultChanges(aksi string, idx int) helpers.Changes {
	name := fmt.Sprintf("Obat %d", idx)

	switch aksi {
	case "CREATE":
		return helpers.Changes{"name": {Old: nil, New: name}}
	case "DELETE":
		return helpers.Changes{}
	default:
		return helpers.Changes{"name": {Old: name, New: name + " Forte"}}
	}
}
