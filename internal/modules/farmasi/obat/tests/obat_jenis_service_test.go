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
// ObatJenis, memakai s.svc / s.repo yang SAMA (satu service & repository
// untuk seluruh sub-module obat).

func (s *FarmasiObatServiceTestSuite) Test_CreateObatJenis_Superadmin_Success() {
	req := &dto.CreateObatJenisRequest{Name: "Test ObatJenis"}
	actor := superadminActor()

	s.repo.On("CreateObatJenis", mock.AnythingOfType("*models.ObatJenis")).Return(nil)

	result, err := s.svc.CreateObatJenis(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObatJenis_Forbidden() {
	req := &dto.CreateObatJenisRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateObatJenis(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObatJenis_RepoError() {
	req := &dto.CreateObatJenisRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreateObatJenis", mock.AnythingOfType("*models.ObatJenis")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateObatJenis(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatJenisByID_Success() {
	actor := superadminActor()
	item := factories.NewObatJenisFactory().Make()
	item.ID = 1

	s.repo.On("GetObatJenisByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetObatJenisByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatJenisByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetObatJenisByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetObatJenisByID(context.Background(),999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatJenisByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetObatJenisByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObatJenis_Success() {
	actor := superadminActor()
	filter := &dto.FilterObatJenisRequest{}
	items := []models.ObatJenis{
		*factories.NewObatJenisFactory().Make(),
		*factories.NewObatJenisFactory().Make(),
	}

	s.repo.On("ListObatJenis", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListObatJenis(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObatJenis_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterObatJenisRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListObatJenis(context.Background(),1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObatJenis_Success() {
	actor := superadminActor()
	existing := factories.NewObatJenisFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdateObatJenisRequest{Name: &newName}

	s.repo.On("GetObatJenisByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateObatJenis", mock.AnythingOfType("*models.ObatJenis")).Return(nil)

	result, err := s.svc.UpdateObatJenis(context.Background(),1, req, actor)

	s.NoError(err)
	s.Equal(newName, result.Name)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObatJenis_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateObatJenisRequest{}

	s.repo.On("GetObatJenisByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateObatJenis(context.Background(),999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObatJenis_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateObatJenisRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateObatJenis(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObatJenis_Success() {
	actor := superadminActor()
	existing := factories.NewObatJenisFactory().Make()
	existing.ID = 1

	s.repo.On("GetObatJenisByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteObatJenis", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteObatJenis(context.Background(),1, actor)

	s.NoError(err)
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObatJenis_NotFound() {
	actor := superadminActor()

	s.repo.On("GetObatJenisByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteObatJenis(context.Background(),999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObatJenis_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteObatJenis(context.Background(),1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}
