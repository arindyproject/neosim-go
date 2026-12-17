package mocks

import (
	"context"
	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
)

// Method di bawah ini ditempelkan ke FarmasiObatRepositoryMock yang
// sama dengan mock entitas utama (lihat tests/mocks/obat_repository_mock.go).

func (m *FarmasiObatRepositoryMock) CreateObatGolongan(ctx context.Context, item *models.ObatGolongan) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiObatRepositoryMock) GetObatGolonganByID(ctx context.Context, id int64) (*models.ObatGolongan, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ObatGolongan), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) GetObatGolonganByCode(ctx context.Context, code string) (*models.ObatGolongan, error) {
	args := m.Called(code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ObatGolongan), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) GetObatGolonganByLabel(ctx context.Context, label string) (*models.ObatGolongan, error) {
	args := m.Called(label)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ObatGolongan), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) ListSelectObatGolongan(ctx context.Context, search string) ([]models.ObatGolongan, error) {
	args := m.Called(search)
	return args.Get(0).([]models.ObatGolongan), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) ListObatGolongan(ctx context.Context, page, pageSize int, filter *dto.FilterObatGolonganRequest) ([]models.ObatGolongan, int64, error) {
	args := m.Called(page, pageSize, filter)
	return args.Get(0).([]models.ObatGolongan), args.Get(1).(int64), args.Error(2)
}

func (m *FarmasiObatRepositoryMock) UpdateObatGolongan(ctx context.Context, item *models.ObatGolongan) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiObatRepositoryMock) DeleteObatGolongan(ctx context.Context, id int64, deletedBy int64) error {
	args := m.Called(id, deletedBy)
	return args.Error(0)
}
