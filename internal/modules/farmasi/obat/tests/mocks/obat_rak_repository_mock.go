package mocks

import (
	"context"
	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
)

// Method di bawah ini ditempelkan ke FarmasiObatRepositoryMock yang
// sama dengan mock entitas utama (lihat tests/mocks/obat_repository_mock.go).

func (m *FarmasiObatRepositoryMock) CreateObatRak(ctx context.Context,item *models.ObatRak) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiObatRepositoryMock) GetObatRakByID(ctx context.Context,id int64) (*models.ObatRak, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ObatRak), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) ListObatRak(ctx context.Context,page, pageSize int, filter *dto.FilterObatRakRequest) ([]models.ObatRak, int64, error) {
	args := m.Called(page, pageSize, filter)
	return args.Get(0).([]models.ObatRak), args.Get(1).(int64), args.Error(2)
}

func (m *FarmasiObatRepositoryMock) UpdateObatRak(ctx context.Context,item *models.ObatRak) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiObatRepositoryMock) DeleteObatRak(ctx context.Context,id int64, deletedBy int64) error {
	args := m.Called(id, deletedBy)
	return args.Error(0)
}
