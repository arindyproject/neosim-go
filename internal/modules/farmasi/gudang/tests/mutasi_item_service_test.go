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
// MutasiItem, memakai s.svc / s.repo yang SAMA (satu service & repository
// untuk seluruh sub-module gudang).

func (s *FarmasiGudangServiceTestSuite) Test_CreateMutasiItem_Superadmin_Success() {
	req := &dto.CreateMutasiItemRequest{Name: "Test MutasiItem"}
	actor := superadminActor()

	s.repo.On("CreateMutasiItem", mock.AnythingOfType("*models.MutasiItem")).Return(nil)

	result, err := s.svc.CreateMutasiItem(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateMutasiItem_Forbidden() {
	req := &dto.CreateMutasiItemRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateMutasiItem(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateMutasiItem_RepoError() {
	req := &dto.CreateMutasiItemRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreateMutasiItem", mock.AnythingOfType("*models.MutasiItem")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateMutasiItem(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetMutasiItemByID_Success() {
	actor := superadminActor()
	item := factories.NewMutasiItemFactory().Make()
	item.ID = 1

	s.repo.On("GetMutasiItemByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetMutasiItemByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetMutasiItemByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetMutasiItemByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetMutasiItemByID(context.Background(),999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_GetMutasiItemByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetMutasiItemByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListMutasiItem_Success() {
	actor := superadminActor()
	filter := &dto.FilterMutasiItemRequest{}
	items := []models.MutasiItem{
		*factories.NewMutasiItemFactory().Make(),
		*factories.NewMutasiItemFactory().Make(),
	}

	s.repo.On("ListMutasiItem", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListMutasiItem(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListMutasiItem_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterMutasiItemRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListMutasiItem(context.Background(),1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateMutasiItem_Success() {
	actor := superadminActor()
	existing := factories.NewMutasiItemFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdateMutasiItemRequest{Name: &newName}

	s.repo.On("GetMutasiItemByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateMutasiItem", mock.AnythingOfType("*models.MutasiItem")).Return(nil)

	result, err := s.svc.UpdateMutasiItem(context.Background(),1, req, actor)

	s.NoError(err)
	s.Equal(newName, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateMutasiItem_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateMutasiItemRequest{}

	s.repo.On("GetMutasiItemByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateMutasiItem(context.Background(),999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateMutasiItem_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateMutasiItemRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateMutasiItem(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteMutasiItem_Success() {
	actor := superadminActor()
	existing := factories.NewMutasiItemFactory().Make()
	existing.ID = 1

	s.repo.On("GetMutasiItemByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteMutasiItem", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteMutasiItem(context.Background(),1, actor)

	s.NoError(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteMutasiItem_NotFound() {
	actor := superadminActor()

	s.repo.On("GetMutasiItemByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteMutasiItem(context.Background(),999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteMutasiItem_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteMutasiItem(context.Background(),1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}
