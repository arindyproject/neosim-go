package tests

import (
	"context"
	"fmt"
	"net/http"

	"github.com/stretchr/testify/mock"

	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
	"neosim_go/internal/modules/farmasi/obat/tests/factories"

	appErrors "neosim_go/internal/shared/errors"
)

// Catatan: suite FarmasiObatServiceTestSuite, TestMain, dan helper
// (superadminActor, regularActor, mockNoPermissions, dst) sudah didefinisikan
// di obat_service_test.go. File ini HANYA menambah skenario test untuk
// ObatRak, memakai s.svc / s.repo yang SAMA (satu service & repository
// untuk seluruh sub-module obat).

func (s *FarmasiObatServiceTestSuite) Test_CreateObatRak_Superadmin_Success() {
	req := &dto.CreateObatRakRequest{Name: "Test ObatRak"}
	actor := superadminActor()

	s.repo.On("CreateObatRak", mock.AnythingOfType("*models.ObatRak")).Return(nil)

	result, err := s.svc.CreateObatRak(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObatRak_Forbidden() {
	req := &dto.CreateObatRakRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateObatRak(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObatRak_RepoError() {
	req := &dto.CreateObatRakRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreateObatRak", mock.AnythingOfType("*models.ObatRak")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateObatRak(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatRakByID_Success() {
	actor := superadminActor()
	item := factories.NewObatRakFactory().Make()
	item.ID = 1

	s.repo.On("GetObatRakByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetObatRakByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatRakByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetObatRakByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetObatRakByID(context.Background(),999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatRakByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetObatRakByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObatRak_Success() {
	actor := superadminActor()
	filter := &dto.FilterObatRakRequest{}
	items := []models.ObatRak{
		*factories.NewObatRakFactory().Make(),
		*factories.NewObatRakFactory().Make(),
	}

	s.repo.On("ListObatRak", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListObatRak(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObatRak_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterObatRakRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListObatRak(context.Background(),1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObatRak_Success() {
	actor := superadminActor()
	existing := factories.NewObatRakFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdateObatRakRequest{Name: &newName}

	s.repo.On("GetObatRakByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateObatRak", mock.AnythingOfType("*models.ObatRak")).Return(nil)

	result, err := s.svc.UpdateObatRak(context.Background(),1, req, actor)

	s.NoError(err)
	s.Equal(newName, result.Name)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObatRak_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateObatRakRequest{}

	s.repo.On("GetObatRakByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateObatRak(context.Background(),999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObatRak_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateObatRakRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateObatRak(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObatRak_Success() {
	actor := superadminActor()
	existing := factories.NewObatRakFactory().Make()
	existing.ID = 1

	s.repo.On("GetObatRakByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteObatRak", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteObatRak(context.Background(),1, actor)

	s.NoError(err)
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObatRak_NotFound() {
	actor := superadminActor()

	s.repo.On("GetObatRakByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteObatRak(context.Background(),999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObatRak_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteObatRak(context.Background(),1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}
