package mocks

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
)

// Method di bawah ini ditempelkan ke FarmasiGudangRepositoryMock yang
// sama dengan mock entitas utama (lihat tests/mocks/gudang_repository_mock.go).

func (m *FarmasiGudangRepositoryMock) CreateSuratPesananItem(ctx context.Context,item *models.SuratPesananItem) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiGudangRepositoryMock) GetSuratPesananItemByID(ctx context.Context,id int64) (*models.SuratPesananItem, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.SuratPesananItem), args.Error(1)
}

func (m *FarmasiGudangRepositoryMock) ListSuratPesananItem(ctx context.Context,page, pageSize int, filter *dto.FilterSuratPesananItemRequest) ([]models.SuratPesananItem, int64, error) {
	args := m.Called(page, pageSize, filter)
	return args.Get(0).([]models.SuratPesananItem), args.Get(1).(int64), args.Error(2)
}

func (m *FarmasiGudangRepositoryMock) UpdateSuratPesananItem(ctx context.Context,item *models.SuratPesananItem) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiGudangRepositoryMock) DeleteSuratPesananItem(ctx context.Context,id int64, deletedBy int64) error {
	args := m.Called(id, deletedBy)
	return args.Error(0)
}
