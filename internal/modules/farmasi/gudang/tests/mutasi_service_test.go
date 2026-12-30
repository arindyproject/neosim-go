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
// Mutasi, memakai s.svc / s.repo yang SAMA (satu service & repository
// untuk seluruh sub-module gudang).

func (s *FarmasiGudangServiceTestSuite) Test_CreateMutasi_Superadmin_Success() {
	req := &dto.CreateMutasiRequest{Name: "Test Mutasi"}
	actor := superadminActor()

	s.repo.On("CreateMutasi", mock.AnythingOfType("*models.Mutasi")).Return(nil)

	result, err := s.svc.CreateMutasi(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateMutasi_Forbidden() {
	req := &dto.CreateMutasiRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateMutasi(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateMutasi_RepoError() {
	req := &dto.CreateMutasiRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreateMutasi", mock.AnythingOfType("*models.Mutasi")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateMutasi(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetMutasiByID_Success() {
	actor := superadminActor()
	item := factories.NewMutasiFactory().Make()
	item.ID = 1

	s.repo.On("GetMutasiByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetMutasiByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetMutasiByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetMutasiByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetMutasiByID(context.Background(),999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_GetMutasiByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetMutasiByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListMutasi_Success() {
	actor := superadminActor()
	filter := &dto.FilterMutasiRequest{}
	items := []models.Mutasi{
		*factories.NewMutasiFactory().Make(),
		*factories.NewMutasiFactory().Make(),
	}

	s.repo.On("ListMutasi", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListMutasi(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListMutasi_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterMutasiRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListMutasi(context.Background(),1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateMutasi_Success() {
	actor := superadminActor()
	existing := factories.NewMutasiFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdateMutasiRequest{Name: &newName}

	s.repo.On("GetMutasiByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateMutasi", mock.AnythingOfType("*models.Mutasi")).Return(nil)

	result, err := s.svc.UpdateMutasi(context.Background(),1, req, actor)

	s.NoError(err)
	s.Equal(newName, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateMutasi_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateMutasiRequest{}

	s.repo.On("GetMutasiByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateMutasi(context.Background(),999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateMutasi_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateMutasiRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateMutasi(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteMutasi_Success() {
	actor := superadminActor()
	existing := factories.NewMutasiFactory().Make()
	existing.ID = 1

	s.repo.On("GetMutasiByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteMutasi", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteMutasi(context.Background(),1, actor)

	s.NoError(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteMutasi_NotFound() {
	actor := superadminActor()

	s.repo.On("GetMutasiByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteMutasi(context.Background(),999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteMutasi_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteMutasi(context.Background(),1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}
