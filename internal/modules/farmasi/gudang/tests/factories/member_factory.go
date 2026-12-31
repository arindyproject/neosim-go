package factories

import (
	"fmt"
	"math/rand"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

// MemberFactory membuat data Member untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type MemberFactory struct {
	overrides map[string]interface{}
}

func NewMemberFactory() *MemberFactory {
	return &MemberFactory{overrides: make(map[string]interface{})}
}

func (f *MemberFactory) With(field string, value interface{}) *MemberFactory {
	f.overrides[field] = value
	return f
}

func (f *MemberFactory) Make() *models.Member {
	idx := rand.Intn(999999)
	name := fmt.Sprintf("Member %d", idx)
	desc := fmt.Sprintf("Deskripsi Member %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	return &models.Member{
		Name:        name,
		Description: &desc,
	}
}

func (f *MemberFactory) MakeMany(count int) []*models.Member {
	items := make([]*models.Member, count)
	for i := 0; i < count; i++ {
		items[i] = NewMemberFactory().Make()
	}
	return items
}
