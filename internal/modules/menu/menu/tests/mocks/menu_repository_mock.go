package mocks

import (
	"context"
	"neosim_go/internal/modules/menu/menu/dto"
	"neosim_go/internal/modules/menu/menu/models"

	"github.com/stretchr/testify/mock"
)

// MenuRepositoryMock is a mock implementation of contracts.Repository.
// Ketika item ditambahkan (mode add-item), method mock untuk item tersebut
// ditempelkan ke struct INI JUGA (mis. tests/mocks/tag_repository_mock.go),
// bukan membuat mock struct baru.
type MenuRepositoryMock struct {
	mock.Mock
}

func (m *MenuRepositoryMock) CreateMenu(ctx context.Context, item *models.Menu) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *MenuRepositoryMock) GetMenuByID(ctx context.Context, id int64) (*models.Menu, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Menu), args.Error(1)
}

func (m *MenuRepositoryMock) GetByIDs(ctx context.Context, ids []int64) ([]models.Menu, error) {
	args := m.Called(ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Menu), args.Error(1)
}

func (m *MenuRepositoryMock) ListMenu(ctx context.Context, page, pageSize int, filter *dto.FilterMenuRequest) ([]models.Menu, int64, error) {
	args := m.Called(page, pageSize, filter)
	return args.Get(0).([]models.Menu), args.Get(1).(int64), args.Error(2)
}

func (m *MenuRepositoryMock) UpdateMenu(ctx context.Context, item *models.Menu) error {
	args := m.Called(item)
	return args.Error(0)
}

func (m *MenuRepositoryMock) DeleteMenu(ctx context.Context, id int64, deletedBy int64) error {
	args := m.Called(id, deletedBy)
	return args.Error(0)
}

func (m *MenuRepositoryMock) ListSelectMenu(ctx context.Context, search string) ([]models.Menu, error) {
	args := m.Called(search)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Menu), args.Error(1)
}

func (m *MenuRepositoryMock) ListMenuAll(ctx context.Context, filter *dto.FilterMenuRequest) ([]models.Menu, error) {
	args := m.Called(filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Menu), args.Error(1)
}

// ── HasChildren ───────────────────────────────────────────────────────────────
// ✅ INI YANG DIPERBAIKI: parameter pertama adalah context.Context, bukan string.
func (_m *MenuRepositoryMock) HasChildren(ctx context.Context, id int64) (bool, error) {
	ret := _m.Called(ctx, id)

	if len(ret) == 0 {
		panic("no return value specified for HasChildren")
	}

	var r0 bool
	var r1 error
	if rf, ok := ret.Get(0).(func(context.Context, int64) (bool, error)); ok {
		return rf(ctx, id)
	}
	if rf, ok := ret.Get(0).(func(context.Context, int64) bool); ok {
		r0 = rf(ctx, id)
	} else {
		r0 = ret.Get(0).(bool)
	}
	if rf, ok := ret.Get(1).(func(context.Context, int64) error); ok {
		r1 = rf(ctx, id)
	} else {
		r1 = ret.Error(1)
	}
	return r0, r1
}
