package mocks

import (
	"context"
	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
	"github.com/stretchr/testify/mock"
)

// FarmasiObatRepositoryMock is a mock implementation of contracts.Repository.
// Ketika item ditambahkan (mode add-item), method mock untuk item tersebut
// ditempelkan ke struct INI JUGA (mis. tests/mocks/tag_repository_mock.go),
// bukan membuat mock struct baru.
type FarmasiObatRepositoryMock struct {
	mock.Mock
}

func (m *FarmasiObatRepositoryMock) CreateObat(ctx context.Context,item *models.FarmasiObat) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiObatRepositoryMock) GetObatByID(ctx context.Context,id int64) (*models.FarmasiObat, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.FarmasiObat), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) GetByIDs(ctx context.Context,ids []int64) ([]models.FarmasiObat, error) {
	args := m.Called(ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.FarmasiObat), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) ListObat(ctx context.Context,page, pageSize int, filter *dto.FilterFarmasiObatRequest) ([]models.FarmasiObat, int64, error) {
	args := m.Called(page, pageSize, filter)
	return args.Get(0).([]models.FarmasiObat), args.Get(1).(int64), args.Error(2)
}

func (m *FarmasiObatRepositoryMock) UpdateObat(ctx context.Context,item *models.FarmasiObat) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *FarmasiObatRepositoryMock) DeleteObat(ctx context.Context,id int64, deletedBy int64) error {
	args := m.Called(id, deletedBy)
	return args.Error(0)
}
