package mocks

import (
	"context"

	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"

	"github.com/stretchr/testify/mock"
)

// FarmasiObatRepositoryMock is a mock implementation of contracts.FarmasiObatRepository.
type FarmasiObatRepositoryMock struct {
	mock.Mock
}

func (m *FarmasiObatRepositoryMock) CreateObat(ctx context.Context, item *models.FarmasiObat) error {
	args := m.Called(ctx, item)
	return args.Error(0)
}

func (m *FarmasiObatRepositoryMock) GetObatByID(ctx context.Context, id int64) (*models.FarmasiObat, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.FarmasiObat), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) GetObatByBarcode(ctx context.Context, barcode string) (*models.FarmasiObat, error) {
	args := m.Called(ctx, barcode)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.FarmasiObat), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) GetByIDs(ctx context.Context, ids []int64) ([]models.FarmasiObat, error) {
	args := m.Called(ctx, ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.FarmasiObat), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) ListObat(ctx context.Context, page, pageSize int, filter *dto.FilterFarmasiObatRequest) ([]models.FarmasiObat, int64, error) {
	args := m.Called(ctx, page, pageSize, filter)
	var items []models.FarmasiObat
	if args.Get(0) != nil {
		items = args.Get(0).([]models.FarmasiObat)
	}
	var total int64
	if args.Get(1) != nil {
		total = args.Get(1).(int64)
	}
	return items, total, args.Error(2)
}

func (m *FarmasiObatRepositoryMock) UpdateObat(ctx context.Context, item *models.FarmasiObat, kategoris []models.ObatKategori, ket *string) error {
	args := m.Called(ctx, item, kategoris, ket)
	return args.Error(0)
}

func (m *FarmasiObatRepositoryMock) DeleteObat(ctx context.Context, id int64, deletedBy int64, alasanMenghapus *string) error {
	args := m.Called(ctx, id, deletedBy, alasanMenghapus)
	return args.Error(0)
}

func (m *FarmasiObatRepositoryMock) FindObatDuplicates(ctx context.Context, c dto.DuplicateCriteria, excludeID int64) ([]dto.DuplicateMatch, error) {
	args := m.Called(ctx, c, excludeID)
	var matches []dto.DuplicateMatch
	if args.Get(0) != nil {
		matches = args.Get(0).([]dto.DuplicateMatch)
	}
	return matches, args.Error(1)
}

func (m *FarmasiObatRepositoryMock) CountObatRef(ctx context.Context, model any, ids []int64) (int64, error) {
	args := m.Called(ctx, model, ids)
	return args.Get(0).(int64), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) ListSelectObat(ctx context.Context, search string) ([]models.FarmasiObat, error) {
	args := m.Called(search)
	return args.Get(0).([]models.FarmasiObat), args.Error(1)
}
