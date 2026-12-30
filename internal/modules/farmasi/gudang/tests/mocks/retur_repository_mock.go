package mocks

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
)

// Method di bawah ini ditempelkan ke FarmasiGudangRepositoryMock yang
// sama dengan mock entitas utama (lihat tests/mocks/gudang_repository_mock.go).

func (m *FarmasiGudangRepositoryMock) CreateRetur(ctx context.Context,item *models.Retur) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiGudangRepositoryMock) GetReturByID(ctx context.Context,id int64) (*models.Retur, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Retur), args.Error(1)
}

func (m *FarmasiGudangRepositoryMock) ListRetur(ctx context.Context,page, pageSize int, filter *dto.FilterReturRequest) ([]models.Retur, int64, error) {
	args := m.Called(page, pageSize, filter)
	return args.Get(0).([]models.Retur), args.Get(1).(int64), args.Error(2)
}

func (m *FarmasiGudangRepositoryMock) UpdateRetur(ctx context.Context,item *models.Retur) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiGudangRepositoryMock) DeleteRetur(ctx context.Context,id int64, deletedBy int64) error {
	args := m.Called(id, deletedBy)
	return args.Error(0)
}
