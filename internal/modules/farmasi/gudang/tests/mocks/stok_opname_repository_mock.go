package mocks

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
)

// Method di bawah ini ditempelkan ke FarmasiGudangRepositoryMock yang
// sama dengan mock entitas utama (lihat tests/mocks/gudang_repository_mock.go).

func (m *FarmasiGudangRepositoryMock) CreateStokOpname(ctx context.Context,item *models.StokOpname) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiGudangRepositoryMock) GetStokOpnameByID(ctx context.Context,id int64) (*models.StokOpname, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.StokOpname), args.Error(1)
}

func (m *FarmasiGudangRepositoryMock) ListStokOpname(ctx context.Context,page, pageSize int, filter *dto.FilterStokOpnameRequest) ([]models.StokOpname, int64, error) {
	args := m.Called(page, pageSize, filter)
	return args.Get(0).([]models.StokOpname), args.Get(1).(int64), args.Error(2)
}

func (m *FarmasiGudangRepositoryMock) UpdateStokOpname(ctx context.Context,item *models.StokOpname) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiGudangRepositoryMock) DeleteStokOpname(ctx context.Context,id int64, deletedBy int64) error {
	args := m.Called(id, deletedBy)
	return args.Error(0)
}
