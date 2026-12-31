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
// PemusnahanItem, memakai s.svc / s.repo yang SAMA (satu service & repository
// untuk seluruh sub-module gudang).

func (s *FarmasiGudangServiceTestSuite) Test_CreatePemusnahanItem_Superadmin_Success() {
	req := &dto.CreatePemusnahanItemRequest{Name: "Test PemusnahanItem"}
	actor := superadminActor()

	s.repo.On("CreatePemusnahanItem", mock.AnythingOfType("*models.PemusnahanItem")).Return(nil)

	result, err := s.svc.CreatePemusnahanItem(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreatePemusnahanItem_Forbidden() {
	req := &dto.CreatePemusnahanItemRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreatePemusnahanItem(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreatePemusnahanItem_RepoError() {
	req := &dto.CreatePemusnahanItemRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreatePemusnahanItem", mock.AnythingOfType("*models.PemusnahanItem")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreatePemusnahanItem(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetPemusnahanItemByID_Success() {
	actor := superadminActor()
	item := factories.NewPemusnahanItemFactory().Make()
	item.ID = 1

	s.repo.On("GetPemusnahanItemByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetPemusnahanItemByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetPemusnahanItemByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetPemusnahanItemByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetPemusnahanItemByID(context.Background(),999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_GetPemusnahanItemByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetPemusnahanItemByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListPemusnahanItem_Success() {
	actor := superadminActor()
	filter := &dto.FilterPemusnahanItemRequest{}
	items := []models.PemusnahanItem{
		*factories.NewPemusnahanItemFactory().Make(),
		*factories.NewPemusnahanItemFactory().Make(),
	}

	s.repo.On("ListPemusnahanItem", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListPemusnahanItem(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListPemusnahanItem_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterPemusnahanItemRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListPemusnahanItem(context.Background(),1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdatePemusnahanItem_Success() {
	actor := superadminActor()
	existing := factories.NewPemusnahanItemFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdatePemusnahanItemRequest{Name: &newName}

	s.repo.On("GetPemusnahanItemByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdatePemusnahanItem", mock.AnythingOfType("*models.PemusnahanItem")).Return(nil)

	result, err := s.svc.UpdatePemusnahanItem(context.Background(),1, req, actor)

	s.NoError(err)
	s.Equal(newName, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdatePemusnahanItem_NotFound() {
	actor := superadminActor()
	req := &dto.UpdatePemusnahanItemRequest{}

	s.repo.On("GetPemusnahanItemByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdatePemusnahanItem(context.Background(),999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdatePemusnahanItem_Forbidden() {
	actor := regularActor()
	req := &dto.UpdatePemusnahanItemRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdatePemusnahanItem(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeletePemusnahanItem_Success() {
	actor := superadminActor()
	existing := factories.NewPemusnahanItemFactory().Make()
	existing.ID = 1

	s.repo.On("GetPemusnahanItemByID", int64(1)).Return(existing, nil)
	s.repo.On("DeletePemusnahanItem", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeletePemusnahanItem(context.Background(),1, actor)

	s.NoError(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeletePemusnahanItem_NotFound() {
	actor := superadminActor()

	s.repo.On("GetPemusnahanItemByID", int64(999)).Return(nil, nil)

	err := s.svc.DeletePemusnahanItem(context.Background(),999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_DeletePemusnahanItem_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeletePemusnahanItem(context.Background(),1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}
