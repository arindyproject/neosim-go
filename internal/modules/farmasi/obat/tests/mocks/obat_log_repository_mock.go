package mocks

import (
	"context"

	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
)

// Method ini ditempelkan ke FarmasiObatRepositoryMock milik entitas utama.

func (m *FarmasiObatRepositoryMock) GetObatLogByID(ctx context.Context, id int64) (*models.ObatLog, error) {
	args := m.Called(id)
	item, _ := args.Get(0).(*models.ObatLog)
	return item, args.Error(1)
}

func (m *FarmasiObatRepositoryMock) ListObatLog(ctx context.Context, page, pageSize int, filter *dto.FilterObatLogRequest) ([]models.ObatLog, int64, error) {
	args := m.Called(page, pageSize, filter)
	items, _ := args.Get(0).([]models.ObatLog)
	total, _ := args.Get(1).(int64)
	return items, total, args.Error(2)
}
