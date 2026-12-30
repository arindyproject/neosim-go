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
// Penerimaan, memakai s.svc / s.repo yang SAMA (satu service & repository
// untuk seluruh sub-module gudang).

func (s *FarmasiGudangServiceTestSuite) Test_CreatePenerimaan_Superadmin_Success() {
	req := &dto.CreatePenerimaanRequest{Name: "Test Penerimaan"}
	actor := superadminActor()

	s.repo.On("CreatePenerimaan", mock.AnythingOfType("*models.Penerimaan")).Return(nil)

	result, err := s.svc.CreatePenerimaan(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreatePenerimaan_Forbidden() {
	req := &dto.CreatePenerimaanRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreatePenerimaan(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreatePenerimaan_RepoError() {
	req := &dto.CreatePenerimaanRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreatePenerimaan", mock.AnythingOfType("*models.Penerimaan")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreatePenerimaan(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetPenerimaanByID_Success() {
	actor := superadminActor()
	item := factories.NewPenerimaanFactory().Make()
	item.ID = 1

	s.repo.On("GetPenerimaanByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetPenerimaanByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetPenerimaanByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetPenerimaanByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetPenerimaanByID(context.Background(),999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_GetPenerimaanByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetPenerimaanByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListPenerimaan_Success() {
	actor := superadminActor()
	filter := &dto.FilterPenerimaanRequest{}
	items := []models.Penerimaan{
		*factories.NewPenerimaanFactory().Make(),
		*factories.NewPenerimaanFactory().Make(),
	}

	s.repo.On("ListPenerimaan", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListPenerimaan(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListPenerimaan_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterPenerimaanRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListPenerimaan(context.Background(),1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdatePenerimaan_Success() {
	actor := superadminActor()
	existing := factories.NewPenerimaanFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdatePenerimaanRequest{Name: &newName}

	s.repo.On("GetPenerimaanByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdatePenerimaan", mock.AnythingOfType("*models.Penerimaan")).Return(nil)

	result, err := s.svc.UpdatePenerimaan(context.Background(),1, req, actor)

	s.NoError(err)
	s.Equal(newName, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdatePenerimaan_NotFound() {
	actor := superadminActor()
	req := &dto.UpdatePenerimaanRequest{}

	s.repo.On("GetPenerimaanByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdatePenerimaan(context.Background(),999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdatePenerimaan_Forbidden() {
	actor := regularActor()
	req := &dto.UpdatePenerimaanRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdatePenerimaan(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeletePenerimaan_Success() {
	actor := superadminActor()
	existing := factories.NewPenerimaanFactory().Make()
	existing.ID = 1

	s.repo.On("GetPenerimaanByID", int64(1)).Return(existing, nil)
	s.repo.On("DeletePenerimaan", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeletePenerimaan(context.Background(),1, actor)

	s.NoError(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeletePenerimaan_NotFound() {
	actor := superadminActor()

	s.repo.On("GetPenerimaanByID", int64(999)).Return(nil, nil)

	err := s.svc.DeletePenerimaan(context.Background(),999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_DeletePenerimaan_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeletePenerimaan(context.Background(),1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}
