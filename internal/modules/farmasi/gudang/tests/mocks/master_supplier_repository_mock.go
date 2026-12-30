package mocks

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
)

// Method di bawah ini ditempelkan ke FarmasiGudangRepositoryMock yang
// sama dengan mock entitas utama (lihat tests/mocks/gudang_repository_mock.go).

func (m *FarmasiGudangRepositoryMock) CreateMasterSupplier(ctx context.Context,item *models.MasterSupplier) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiGudangRepositoryMock) GetMasterSupplierByID(ctx context.Context,id int64) (*models.MasterSupplier, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.MasterSupplier), args.Error(1)
}

func (m *FarmasiGudangRepositoryMock) ListMasterSupplier(ctx context.Context,page, pageSize int, filter *dto.FilterMasterSupplierRequest) ([]models.MasterSupplier, int64, error) {
	args := m.Called(page, pageSize, filter)
	return args.Get(0).([]models.MasterSupplier), args.Get(1).(int64), args.Error(2)
}

func (m *FarmasiGudangRepositoryMock) UpdateMasterSupplier(ctx context.Context,item *models.MasterSupplier) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiGudangRepositoryMock) DeleteMasterSupplier(ctx context.Context,id int64, deletedBy int64) error {
	args := m.Called(id, deletedBy)
	return args.Error(0)
}
