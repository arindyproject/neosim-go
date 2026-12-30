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
// Retur, memakai s.svc / s.repo yang SAMA (satu service & repository
// untuk seluruh sub-module gudang).

func (s *FarmasiGudangServiceTestSuite) Test_CreateRetur_Superadmin_Success() {
	req := &dto.CreateReturRequest{Name: "Test Retur"}
	actor := superadminActor()

	s.repo.On("CreateRetur", mock.AnythingOfType("*models.Retur")).Return(nil)

	result, err := s.svc.CreateRetur(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateRetur_Forbidden() {
	req := &dto.CreateReturRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateRetur(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateRetur_RepoError() {
	req := &dto.CreateReturRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreateRetur", mock.AnythingOfType("*models.Retur")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateRetur(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetReturByID_Success() {
	actor := superadminActor()
	item := factories.NewReturFactory().Make()
	item.ID = 1

	s.repo.On("GetReturByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetReturByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetReturByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetReturByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetReturByID(context.Background(),999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_GetReturByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetReturByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListRetur_Success() {
	actor := superadminActor()
	filter := &dto.FilterReturRequest{}
	items := []models.Retur{
		*factories.NewReturFactory().Make(),
		*factories.NewReturFactory().Make(),
	}

	s.repo.On("ListRetur", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListRetur(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListRetur_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterReturRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListRetur(context.Background(),1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateRetur_Success() {
	actor := superadminActor()
	existing := factories.NewReturFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdateReturRequest{Name: &newName}

	s.repo.On("GetReturByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateRetur", mock.AnythingOfType("*models.Retur")).Return(nil)

	result, err := s.svc.UpdateRetur(context.Background(),1, req, actor)

	s.NoError(err)
	s.Equal(newName, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateRetur_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateReturRequest{}

	s.repo.On("GetReturByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateRetur(context.Background(),999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateRetur_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateReturRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateRetur(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteRetur_Success() {
	actor := superadminActor()
	existing := factories.NewReturFactory().Make()
	existing.ID = 1

	s.repo.On("GetReturByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteRetur", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteRetur(context.Background(),1, actor)

	s.NoError(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteRetur_NotFound() {
	actor := superadminActor()

	s.repo.On("GetReturByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteRetur(context.Background(),999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteRetur_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteRetur(context.Background(),1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}
