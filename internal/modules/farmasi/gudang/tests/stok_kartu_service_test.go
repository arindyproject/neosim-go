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
// StokKartu, memakai s.svc / s.repo yang SAMA (satu service & repository
// untuk seluruh sub-module gudang).

func (s *FarmasiGudangServiceTestSuite) Test_CreateStokKartu_Superadmin_Success() {
	req := &dto.CreateStokKartuRequest{Name: "Test StokKartu"}
	actor := superadminActor()

	s.repo.On("CreateStokKartu", mock.AnythingOfType("*models.StokKartu")).Return(nil)

	result, err := s.svc.CreateStokKartu(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateStokKartu_Forbidden() {
	req := &dto.CreateStokKartuRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateStokKartu(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateStokKartu_RepoError() {
	req := &dto.CreateStokKartuRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreateStokKartu", mock.AnythingOfType("*models.StokKartu")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateStokKartu(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetStokKartuByID_Success() {
	actor := superadminActor()
	item := factories.NewStokKartuFactory().Make()
	item.ID = 1

	s.repo.On("GetStokKartuByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetStokKartuByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetStokKartuByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetStokKartuByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetStokKartuByID(context.Background(),999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_GetStokKartuByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetStokKartuByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListStokKartu_Success() {
	actor := superadminActor()
	filter := &dto.FilterStokKartuRequest{}
	items := []models.StokKartu{
		*factories.NewStokKartuFactory().Make(),
		*factories.NewStokKartuFactory().Make(),
	}

	s.repo.On("ListStokKartu", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListStokKartu(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListStokKartu_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterStokKartuRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListStokKartu(context.Background(),1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateStokKartu_Success() {
	actor := superadminActor()
	existing := factories.NewStokKartuFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdateStokKartuRequest{Name: &newName}

	s.repo.On("GetStokKartuByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateStokKartu", mock.AnythingOfType("*models.StokKartu")).Return(nil)

	result, err := s.svc.UpdateStokKartu(context.Background(),1, req, actor)

	s.NoError(err)
	s.Equal(newName, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateStokKartu_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateStokKartuRequest{}

	s.repo.On("GetStokKartuByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateStokKartu(context.Background(),999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateStokKartu_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateStokKartuRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateStokKartu(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteStokKartu_Success() {
	actor := superadminActor()
	existing := factories.NewStokKartuFactory().Make()
	existing.ID = 1

	s.repo.On("GetStokKartuByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteStokKartu", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteStokKartu(context.Background(),1, actor)

	s.NoError(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteStokKartu_NotFound() {
	actor := superadminActor()

	s.repo.On("GetStokKartuByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteStokKartu(context.Background(),999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteStokKartu_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteStokKartu(context.Background(),1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}
