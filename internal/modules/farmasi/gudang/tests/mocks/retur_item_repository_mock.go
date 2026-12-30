package mocks

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
)

// Method di bawah ini ditempelkan ke FarmasiGudangRepositoryMock yang
// sama dengan mock entitas utama (lihat tests/mocks/gudang_repository_mock.go).

func (m *FarmasiGudangRepositoryMock) CreateReturItem(ctx context.Context,item *models.ReturItem) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiGudangRepositoryMock) GetReturItemByID(ctx context.Context,id int64) (*models.ReturItem, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ReturItem), args.Error(1)
}

func (m *FarmasiGudangRepositoryMock) ListReturItem(ctx context.Context,page, pageSize int, filter *dto.FilterReturItemRequest) ([]models.ReturItem, int64, error) {
	args := m.Called(page, pageSize, filter)
	return args.Get(0).([]models.ReturItem), args.Get(1).(int64), args.Error(2)
}

func (m *FarmasiGudangRepositoryMock) UpdateReturItem(ctx context.Context,item *models.ReturItem) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiGudangRepositoryMock) DeleteReturItem(ctx context.Context,id int64, deletedBy int64) error {
	args := m.Called(id, deletedBy)
	return args.Error(0)
}
