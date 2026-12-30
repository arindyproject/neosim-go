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
// MasterSumberDana, memakai s.svc / s.repo yang SAMA (satu service & repository
// untuk seluruh sub-module gudang).

func (s *FarmasiGudangServiceTestSuite) Test_CreateMasterSumberDana_Superadmin_Success() {
	req := &dto.CreateMasterSumberDanaRequest{Name: "Test MasterSumberDana"}
	actor := superadminActor()

	s.repo.On("CreateMasterSumberDana", mock.AnythingOfType("*models.MasterSumberDana")).Return(nil)

	result, err := s.svc.CreateMasterSumberDana(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateMasterSumberDana_Forbidden() {
	req := &dto.CreateMasterSumberDanaRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateMasterSumberDana(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateMasterSumberDana_RepoError() {
	req := &dto.CreateMasterSumberDanaRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreateMasterSumberDana", mock.AnythingOfType("*models.MasterSumberDana")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateMasterSumberDana(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetMasterSumberDanaByID_Success() {
	actor := superadminActor()
	item := factories.NewMasterSumberDanaFactory().Make()
	item.ID = 1

	s.repo.On("GetMasterSumberDanaByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetMasterSumberDanaByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetMasterSumberDanaByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetMasterSumberDanaByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetMasterSumberDanaByID(context.Background(),999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_GetMasterSumberDanaByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetMasterSumberDanaByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListMasterSumberDana_Success() {
	actor := superadminActor()
	filter := &dto.FilterMasterSumberDanaRequest{}
	items := []models.MasterSumberDana{
		*factories.NewMasterSumberDanaFactory().Make(),
		*factories.NewMasterSumberDanaFactory().Make(),
	}

	s.repo.On("ListMasterSumberDana", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListMasterSumberDana(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListMasterSumberDana_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterMasterSumberDanaRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListMasterSumberDana(context.Background(),1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateMasterSumberDana_Success() {
	actor := superadminActor()
	existing := factories.NewMasterSumberDanaFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdateMasterSumberDanaRequest{Name: &newName}

	s.repo.On("GetMasterSumberDanaByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateMasterSumberDana", mock.AnythingOfType("*models.MasterSumberDana")).Return(nil)

	result, err := s.svc.UpdateMasterSumberDana(context.Background(),1, req, actor)

	s.NoError(err)
	s.Equal(newName, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateMasterSumberDana_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateMasterSumberDanaRequest{}

	s.repo.On("GetMasterSumberDanaByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateMasterSumberDana(context.Background(),999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateMasterSumberDana_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateMasterSumberDanaRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateMasterSumberDana(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteMasterSumberDana_Success() {
	actor := superadminActor()
	existing := factories.NewMasterSumberDanaFactory().Make()
	existing.ID = 1

	s.repo.On("GetMasterSumberDanaByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteMasterSumberDana", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteMasterSumberDana(context.Background(),1, actor)

	s.NoError(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteMasterSumberDana_NotFound() {
	actor := superadminActor()

	s.repo.On("GetMasterSumberDanaByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteMasterSumberDana(context.Background(),999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteMasterSumberDana_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteMasterSumberDana(context.Background(),1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}
