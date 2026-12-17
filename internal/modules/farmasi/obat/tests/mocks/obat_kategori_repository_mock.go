package mocks

import (
	"context"
	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
)

// Method di bawah ini ditempelkan ke FarmasiObatRepositoryMock yang
// sama dengan mock entitas utama (lihat tests/mocks/obat_repository_mock.go).

func (m *FarmasiObatRepositoryMock) CreateObatKategori(ctx context.Context, item *models.ObatKategori) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiObatRepositoryMock) GetObatKategoriByID(ctx context.Context, id int64) (*models.ObatKategori, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ObatKategori), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) GetObatKategoriByCode(ctx context.Context, code string) (*models.ObatKategori, error) {
	args := m.Called(code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ObatKategori), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) GetObatKategoriByLabel(ctx context.Context, label string) (*models.ObatKategori, error) {
	args := m.Called(label)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ObatKategori), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) ListSelectObatKategori(ctx context.Context, search string) ([]models.ObatKategori, error) {
	args := m.Called(search)
	return args.Get(0).([]models.ObatKategori), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) ListObatKategori(ctx context.Context, page, pageSize int, filter *dto.FilterObatKategoriRequest) ([]models.ObatKategori, int64, error) {
	args := m.Called(page, pageSize, filter)
	return args.Get(0).([]models.ObatKategori), args.Get(1).(int64), args.Error(2)
}

func (m *FarmasiObatRepositoryMock) UpdateObatKategori(ctx context.Context, item *models.ObatKategori) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiObatRepositoryMock) DeleteObatKategori(ctx context.Context, id int64, deletedBy int64) error {
	args := m.Called(id, deletedBy)
	return args.Error(0)
}
