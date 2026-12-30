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
// Rak, memakai s.svc / s.repo yang SAMA (satu service & repository
// untuk seluruh sub-module gudang).

func (s *FarmasiGudangServiceTestSuite) Test_CreateRak_Superadmin_Success() {
	req := &dto.CreateRakRequest{Name: "Test Rak"}
	actor := superadminActor()

	s.repo.On("CreateRak", mock.AnythingOfType("*models.Rak")).Return(nil)

	result, err := s.svc.CreateRak(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateRak_Forbidden() {
	req := &dto.CreateRakRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateRak(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateRak_RepoError() {
	req := &dto.CreateRakRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreateRak", mock.AnythingOfType("*models.Rak")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateRak(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetRakByID_Success() {
	actor := superadminActor()
	item := factories.NewRakFactory().Make()
	item.ID = 1

	s.repo.On("GetRakByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetRakByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetRakByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetRakByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetRakByID(context.Background(),999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_GetRakByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetRakByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListRak_Success() {
	actor := superadminActor()
	filter := &dto.FilterRakRequest{}
	items := []models.Rak{
		*factories.NewRakFactory().Make(),
		*factories.NewRakFactory().Make(),
	}

	s.repo.On("ListRak", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListRak(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListRak_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterRakRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListRak(context.Background(),1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateRak_Success() {
	actor := superadminActor()
	existing := factories.NewRakFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdateRakRequest{Name: &newName}

	s.repo.On("GetRakByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateRak", mock.AnythingOfType("*models.Rak")).Return(nil)

	result, err := s.svc.UpdateRak(context.Background(),1, req, actor)

	s.NoError(err)
	s.Equal(newName, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateRak_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateRakRequest{}

	s.repo.On("GetRakByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateRak(context.Background(),999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateRak_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateRakRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateRak(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteRak_Success() {
	actor := superadminActor()
	existing := factories.NewRakFactory().Make()
	existing.ID = 1

	s.repo.On("GetRakByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteRak", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteRak(context.Background(),1, actor)

	s.NoError(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteRak_NotFound() {
	actor := superadminActor()

	s.repo.On("GetRakByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteRak(context.Background(),999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteRak_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteRak(context.Background(),1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}
