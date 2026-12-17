package mocks

import (
	"context"
	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
)

// Method di bawah ini ditempelkan ke FarmasiObatRepositoryMock yang
// sama dengan mock entitas utama (lihat tests/mocks/obat_repository_mock.go).

func (m *FarmasiObatRepositoryMock) CreateObatJenis(ctx context.Context, item *models.ObatJenis) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiObatRepositoryMock) GetObatJenisByID(ctx context.Context, id int64) (*models.ObatJenis, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ObatJenis), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) GetObatJenisByCode(ctx context.Context, code string) (*models.ObatJenis, error) {
	args := m.Called(code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ObatJenis), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) GetObatJenisByLabel(ctx context.Context, label string) (*models.ObatJenis, error) {
	args := m.Called(label)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ObatJenis), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) ListSelectObatJenis(ctx context.Context, search string) ([]models.ObatJenis, error) {
	args := m.Called(search)
	return args.Get(0).([]models.ObatJenis), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) ListObatJenis(ctx context.Context, page, pageSize int, filter *dto.FilterObatJenisRequest) ([]models.ObatJenis, int64, error) {
	args := m.Called(page, pageSize, filter)
	return args.Get(0).([]models.ObatJenis), args.Get(1).(int64), args.Error(2)
}

func (m *FarmasiObatRepositoryMock) UpdateObatJenis(ctx context.Context, item *models.ObatJenis) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiObatRepositoryMock) DeleteObatJenis(ctx context.Context, id int64, deletedBy int64) error {
	args := m.Called(id, deletedBy)
	return args.Error(0)
}
