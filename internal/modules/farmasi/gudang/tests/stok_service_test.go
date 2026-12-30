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
// Stok, memakai s.svc / s.repo yang SAMA (satu service & repository
// untuk seluruh sub-module gudang).

func (s *FarmasiGudangServiceTestSuite) Test_CreateStok_Superadmin_Success() {
	req := &dto.CreateStokRequest{Name: "Test Stok"}
	actor := superadminActor()

	s.repo.On("CreateStok", mock.AnythingOfType("*models.Stok")).Return(nil)

	result, err := s.svc.CreateStok(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateStok_Forbidden() {
	req := &dto.CreateStokRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateStok(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateStok_RepoError() {
	req := &dto.CreateStokRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreateStok", mock.AnythingOfType("*models.Stok")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateStok(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetStokByID_Success() {
	actor := superadminActor()
	item := factories.NewStokFactory().Make()
	item.ID = 1

	s.repo.On("GetStokByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetStokByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetStokByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetStokByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetStokByID(context.Background(),999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_GetStokByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetStokByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListStok_Success() {
	actor := superadminActor()
	filter := &dto.FilterStokRequest{}
	items := []models.Stok{
		*factories.NewStokFactory().Make(),
		*factories.NewStokFactory().Make(),
	}

	s.repo.On("ListStok", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListStok(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListStok_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterStokRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListStok(context.Background(),1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateStok_Success() {
	actor := superadminActor()
	existing := factories.NewStokFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdateStokRequest{Name: &newName}

	s.repo.On("GetStokByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateStok", mock.AnythingOfType("*models.Stok")).Return(nil)

	result, err := s.svc.UpdateStok(context.Background(),1, req, actor)

	s.NoError(err)
	s.Equal(newName, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateStok_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateStokRequest{}

	s.repo.On("GetStokByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateStok(context.Background(),999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateStok_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateStokRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateStok(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteStok_Success() {
	actor := superadminActor()
	existing := factories.NewStokFactory().Make()
	existing.ID = 1

	s.repo.On("GetStokByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteStok", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteStok(context.Background(),1, actor)

	s.NoError(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteStok_NotFound() {
	actor := superadminActor()

	s.repo.On("GetStokByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteStok(context.Background(),999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteStok_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteStok(context.Background(),1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}
