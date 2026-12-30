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
// MasterSupplier, memakai s.svc / s.repo yang SAMA (satu service & repository
// untuk seluruh sub-module gudang).

func (s *FarmasiGudangServiceTestSuite) Test_CreateMasterSupplier_Superadmin_Success() {
	req := &dto.CreateMasterSupplierRequest{Name: "Test MasterSupplier"}
	actor := superadminActor()

	s.repo.On("CreateMasterSupplier", mock.AnythingOfType("*models.MasterSupplier")).Return(nil)

	result, err := s.svc.CreateMasterSupplier(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateMasterSupplier_Forbidden() {
	req := &dto.CreateMasterSupplierRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateMasterSupplier(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateMasterSupplier_RepoError() {
	req := &dto.CreateMasterSupplierRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreateMasterSupplier", mock.AnythingOfType("*models.MasterSupplier")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateMasterSupplier(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetMasterSupplierByID_Success() {
	actor := superadminActor()
	item := factories.NewMasterSupplierFactory().Make()
	item.ID = 1

	s.repo.On("GetMasterSupplierByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetMasterSupplierByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetMasterSupplierByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetMasterSupplierByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetMasterSupplierByID(context.Background(),999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_GetMasterSupplierByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetMasterSupplierByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListMasterSupplier_Success() {
	actor := superadminActor()
	filter := &dto.FilterMasterSupplierRequest{}
	items := []models.MasterSupplier{
		*factories.NewMasterSupplierFactory().Make(),
		*factories.NewMasterSupplierFactory().Make(),
	}

	s.repo.On("ListMasterSupplier", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListMasterSupplier(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListMasterSupplier_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterMasterSupplierRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListMasterSupplier(context.Background(),1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateMasterSupplier_Success() {
	actor := superadminActor()
	existing := factories.NewMasterSupplierFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdateMasterSupplierRequest{Name: &newName}

	s.repo.On("GetMasterSupplierByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateMasterSupplier", mock.AnythingOfType("*models.MasterSupplier")).Return(nil)

	result, err := s.svc.UpdateMasterSupplier(context.Background(),1, req, actor)

	s.NoError(err)
	s.Equal(newName, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateMasterSupplier_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateMasterSupplierRequest{}

	s.repo.On("GetMasterSupplierByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateMasterSupplier(context.Background(),999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateMasterSupplier_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateMasterSupplierRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateMasterSupplier(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteMasterSupplier_Success() {
	actor := superadminActor()
	existing := factories.NewMasterSupplierFactory().Make()
	existing.ID = 1

	s.repo.On("GetMasterSupplierByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteMasterSupplier", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteMasterSupplier(context.Background(),1, actor)

	s.NoError(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteMasterSupplier_NotFound() {
	actor := superadminActor()

	s.repo.On("GetMasterSupplierByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteMasterSupplier(context.Background(),999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteMasterSupplier_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteMasterSupplier(context.Background(),1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}
