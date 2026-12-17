package mocks

import (
	"context"
	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
)

// Method di bawah ini ditempelkan ke FarmasiObatRepositoryMock yang
// sama dengan mock entitas utama (lihat tests/mocks/obat_repository_mock.go).

func (m *FarmasiObatRepositoryMock) CreateObatSatuan(ctx context.Context, item *models.ObatSatuan) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiObatRepositoryMock) GetObatSatuanByID(ctx context.Context, id int64) (*models.ObatSatuan, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ObatSatuan), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) GetObatSatuanByCode(ctx context.Context, code string) (*models.ObatSatuan, error) {
	args := m.Called(code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ObatSatuan), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) GetObatSatuanByLabel(ctx context.Context, label string) (*models.ObatSatuan, error) {
	args := m.Called(label)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ObatSatuan), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) ListSelectObatSatuan(ctx context.Context, search string) ([]models.ObatSatuan, error) {
	args := m.Called(search)
	return args.Get(0).([]models.ObatSatuan), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) ListObatSatuan(ctx context.Context, page, pageSize int, filter *dto.FilterObatSatuanRequest) ([]models.ObatSatuan, int64, error) {
	args := m.Called(page, pageSize, filter)
	return args.Get(0).([]models.ObatSatuan), args.Get(1).(int64), args.Error(2)
}

func (m *FarmasiObatRepositoryMock) UpdateObatSatuan(ctx context.Context, item *models.ObatSatuan) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiObatRepositoryMock) DeleteObatSatuan(ctx context.Context, id int64, deletedBy int64) error {
	args := m.Called(id, deletedBy)
	return args.Error(0)
}
