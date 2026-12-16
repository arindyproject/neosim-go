package mocks

import (
	"context"
	"neosim_go/internal/modules/farmasi/farmasi/dto"
	"neosim_go/internal/modules/farmasi/farmasi/models"
	"github.com/stretchr/testify/mock"
)

// FarmasiRepositoryMock is a mock implementation of contracts.Repository.
// Ketika item ditambahkan (mode add-item), method mock untuk item tersebut
// ditempelkan ke struct INI JUGA (mis. tests/mocks/tag_repository_mock.go),
// bukan membuat mock struct baru.
type FarmasiRepositoryMock struct {
	mock.Mock
}

func (m *FarmasiRepositoryMock) CreateFarmasi(ctx context.Context,item *models.Farmasi) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiRepositoryMock) GetFarmasiByID(ctx context.Context,id int64) (*models.Farmasi, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Farmasi), args.Error(1)
}

func (m *FarmasiRepositoryMock) GetByIDs(ctx context.Context,ids []int64) ([]models.Farmasi, error) {
	args := m.Called(ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Farmasi), args.Error(1)
}

func (m *FarmasiRepositoryMock) ListFarmasi(ctx context.Context,page, pageSize int, filter *dto.FilterFarmasiRequest) ([]models.Farmasi, int64, error) {
	args := m.Called(page, pageSize, filter)
	return args.Get(0).([]models.Farmasi), args.Get(1).(int64), args.Error(2)
}

func (m *FarmasiRepositoryMock) UpdateFarmasi(ctx context.Context,item *models.Farmasi) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiRepositoryMock) DeleteFarmasi(ctx context.Context,id int64, deletedBy int64) error {
	args := m.Called(id, deletedBy)
	return args.Error(0)
}
