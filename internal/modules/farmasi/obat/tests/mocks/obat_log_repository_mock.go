package mocks

import (
	"context"

	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
)

func (m *FarmasiObatRepositoryMock) GetObatLogByID(ctx context.Context, id int64) (*models.ObatLog, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ObatLog), args.Error(1)
}

func (m *FarmasiObatRepositoryMock) ListObatLog(ctx context.Context, page, pageSize int, filter *dto.FilterObatLogRequest) ([]models.ObatLog, int64, error) {
	args := m.Called(page, pageSize, filter)
	var items []models.ObatLog
	if args.Get(0) != nil {
		items = args.Get(0).([]models.ObatLog)
	}
	var total int64
	if args.Get(1) != nil {
		total = args.Get(1).(int64)
	}
	return items, total, args.Error(2)
}

func (m *FarmasiObatRepositoryMock) DeleteObatLog(ctx context.Context, id int64, deletedBy int64) error {
	args := m.Called(ctx, id, deletedBy)
	return args.Error(0)
}
