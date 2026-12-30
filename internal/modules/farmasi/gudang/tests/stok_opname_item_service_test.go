package tests

import (
	"context"
	"fmt"
	"net/http"

	"github.com/stretchr/testify/mock"

	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	"neosim_go/internal/modules/farmasi/gudang/tests/factories"

	appErrors "neosim_go/internal/shared/errors"
)

// Catatan: suite FarmasiGudangServiceTestSuite, TestMain, dan helper
// (superadminActor, regularActor, mockNoPermissions, dst) sudah didefinisikan
// di gudang_service_test.go. File ini HANYA menambah skenario test untuk
// StokOpnameItem, memakai s.svc / s.repo yang SAMA (satu service & repository
// untuk seluruh sub-module gudang).

func (s *FarmasiGudangServiceTestSuite) Test_CreateStokOpnameItem_Superadmin_Success() {
	req := &dto.CreateStokOpnameItemRequest{Name: "Test StokOpnameItem"}
	actor := superadminActor()

	s.repo.On("CreateStokOpnameItem", mock.AnythingOfType("*models.StokOpnameItem")).Return(nil)

	result, err := s.svc.CreateStokOpnameItem(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateStokOpnameItem_Forbidden() {
	req := &dto.CreateStokOpnameItemRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateStokOpnameItem(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateStokOpnameItem_RepoError() {
	req := &dto.CreateStokOpnameItemRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreateStokOpnameItem", mock.AnythingOfType("*models.StokOpnameItem")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateStokOpnameItem(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetStokOpnameItemByID_Success() {
	actor := superadminActor()
	item := factories.NewStokOpnameItemFactory().Make()
	item.ID = 1

	s.repo.On("GetStokOpnameItemByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetStokOpnameItemByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetStokOpnameItemByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetStokOpnameItemByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetStokOpnameItemByID(context.Background(),999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_GetStokOpnameItemByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetStokOpnameItemByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListStokOpnameItem_Success() {
	actor := superadminActor()
	filter := &dto.FilterStokOpnameItemRequest{}
	items := []models.StokOpnameItem{
		*factories.NewStokOpnameItemFactory().Make(),
		*factories.NewStokOpnameItemFactory().Make(),
	}

	s.repo.On("ListStokOpnameItem", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListStokOpnameItem(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListStokOpnameItem_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterStokOpnameItemRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListStokOpnameItem(context.Background(),1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateStokOpnameItem_Success() {
	actor := superadminActor()
	existing := factories.NewStokOpnameItemFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdateStokOpnameItemRequest{Name: &newName}

	s.repo.On("GetStokOpnameItemByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateStokOpnameItem", mock.AnythingOfType("*models.StokOpnameItem")).Return(nil)

	result, err := s.svc.UpdateStokOpnameItem(context.Background(),1, req, actor)

	s.NoError(err)
	s.Equal(newName, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateStokOpnameItem_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateStokOpnameItemRequest{}

	s.repo.On("GetStokOpnameItemByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateStokOpnameItem(context.Background(),999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateStokOpnameItem_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateStokOpnameItemRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateStokOpnameItem(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteStokOpnameItem_Success() {
	actor := superadminActor()
	existing := factories.NewStokOpnameItemFactory().Make()
	existing.ID = 1

	s.repo.On("GetStokOpnameItemByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteStokOpnameItem", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteStokOpnameItem(context.Background(),1, actor)

	s.NoError(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteStokOpnameItem_NotFound() {
	actor := superadminActor()

	s.repo.On("GetStokOpnameItemByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteStokOpnameItem(context.Background(),999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteStokOpnameItem_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteStokOpnameItem(context.Background(),1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}
