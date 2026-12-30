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
// SuratPesanan, memakai s.svc / s.repo yang SAMA (satu service & repository
// untuk seluruh sub-module gudang).

func (s *FarmasiGudangServiceTestSuite) Test_CreateSuratPesanan_Superadmin_Success() {
	req := &dto.CreateSuratPesananRequest{Name: "Test SuratPesanan"}
	actor := superadminActor()

	s.repo.On("CreateSuratPesanan", mock.AnythingOfType("*models.SuratPesanan")).Return(nil)

	result, err := s.svc.CreateSuratPesanan(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateSuratPesanan_Forbidden() {
	req := &dto.CreateSuratPesananRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateSuratPesanan(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateSuratPesanan_RepoError() {
	req := &dto.CreateSuratPesananRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreateSuratPesanan", mock.AnythingOfType("*models.SuratPesanan")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateSuratPesanan(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetSuratPesananByID_Success() {
	actor := superadminActor()
	item := factories.NewSuratPesananFactory().Make()
	item.ID = 1

	s.repo.On("GetSuratPesananByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetSuratPesananByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetSuratPesananByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetSuratPesananByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetSuratPesananByID(context.Background(),999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_GetSuratPesananByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetSuratPesananByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListSuratPesanan_Success() {
	actor := superadminActor()
	filter := &dto.FilterSuratPesananRequest{}
	items := []models.SuratPesanan{
		*factories.NewSuratPesananFactory().Make(),
		*factories.NewSuratPesananFactory().Make(),
	}

	s.repo.On("ListSuratPesanan", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListSuratPesanan(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListSuratPesanan_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterSuratPesananRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListSuratPesanan(context.Background(),1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateSuratPesanan_Success() {
	actor := superadminActor()
	existing := factories.NewSuratPesananFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdateSuratPesananRequest{Name: &newName}

	s.repo.On("GetSuratPesananByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateSuratPesanan", mock.AnythingOfType("*models.SuratPesanan")).Return(nil)

	result, err := s.svc.UpdateSuratPesanan(context.Background(),1, req, actor)

	s.NoError(err)
	s.Equal(newName, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateSuratPesanan_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateSuratPesananRequest{}

	s.repo.On("GetSuratPesananByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateSuratPesanan(context.Background(),999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateSuratPesanan_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateSuratPesananRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateSuratPesanan(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteSuratPesanan_Success() {
	actor := superadminActor()
	existing := factories.NewSuratPesananFactory().Make()
	existing.ID = 1

	s.repo.On("GetSuratPesananByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteSuratPesanan", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteSuratPesanan(context.Background(),1, actor)

	s.NoError(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteSuratPesanan_NotFound() {
	actor := superadminActor()

	s.repo.On("GetSuratPesananByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteSuratPesanan(context.Background(),999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteSuratPesanan_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteSuratPesanan(context.Background(),1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}
