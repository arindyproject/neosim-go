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
// SuratPesananItem, memakai s.svc / s.repo yang SAMA (satu service & repository
// untuk seluruh sub-module gudang).

func (s *FarmasiGudangServiceTestSuite) Test_CreateSuratPesananItem_Superadmin_Success() {
	req := &dto.CreateSuratPesananItemRequest{Name: "Test SuratPesananItem"}
	actor := superadminActor()

	s.repo.On("CreateSuratPesananItem", mock.AnythingOfType("*models.SuratPesananItem")).Return(nil)

	result, err := s.svc.CreateSuratPesananItem(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateSuratPesananItem_Forbidden() {
	req := &dto.CreateSuratPesananItemRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateSuratPesananItem(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateSuratPesananItem_RepoError() {
	req := &dto.CreateSuratPesananItemRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreateSuratPesananItem", mock.AnythingOfType("*models.SuratPesananItem")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateSuratPesananItem(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetSuratPesananItemByID_Success() {
	actor := superadminActor()
	item := factories.NewSuratPesananItemFactory().Make()
	item.ID = 1

	s.repo.On("GetSuratPesananItemByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetSuratPesananItemByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetSuratPesananItemByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetSuratPesananItemByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetSuratPesananItemByID(context.Background(),999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_GetSuratPesananItemByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetSuratPesananItemByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListSuratPesananItem_Success() {
	actor := superadminActor()
	filter := &dto.FilterSuratPesananItemRequest{}
	items := []models.SuratPesananItem{
		*factories.NewSuratPesananItemFactory().Make(),
		*factories.NewSuratPesananItemFactory().Make(),
	}

	s.repo.On("ListSuratPesananItem", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListSuratPesananItem(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListSuratPesananItem_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterSuratPesananItemRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListSuratPesananItem(context.Background(),1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateSuratPesananItem_Success() {
	actor := superadminActor()
	existing := factories.NewSuratPesananItemFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdateSuratPesananItemRequest{Name: &newName}

	s.repo.On("GetSuratPesananItemByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateSuratPesananItem", mock.AnythingOfType("*models.SuratPesananItem")).Return(nil)

	result, err := s.svc.UpdateSuratPesananItem(context.Background(),1, req, actor)

	s.NoError(err)
	s.Equal(newName, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateSuratPesananItem_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateSuratPesananItemRequest{}

	s.repo.On("GetSuratPesananItemByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateSuratPesananItem(context.Background(),999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateSuratPesananItem_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateSuratPesananItemRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateSuratPesananItem(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteSuratPesananItem_Success() {
	actor := superadminActor()
	existing := factories.NewSuratPesananItemFactory().Make()
	existing.ID = 1

	s.repo.On("GetSuratPesananItemByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteSuratPesananItem", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteSuratPesananItem(context.Background(),1, actor)

	s.NoError(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteSuratPesananItem_NotFound() {
	actor := superadminActor()

	s.repo.On("GetSuratPesananItemByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteSuratPesananItem(context.Background(),999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteSuratPesananItem_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteSuratPesananItem(context.Background(),1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}
