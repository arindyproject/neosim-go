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
// ObatSatuan, memakai s.svc / s.repo yang SAMA (satu service & repository
// untuk seluruh sub-module obat).

func (s *FarmasiObatServiceTestSuite) Test_CreateObatSatuan_Superadmin_Success() {
	req := &dto.CreateObatSatuanRequest{
		Code:  "SAT-TEST-001",
		Label: "Test ObatSatuan",
	}
	actor := superadminActor()

	// cek duplikat code & label → tidak ada data
	s.repo.On("GetObatSatuanByCode", "SAT-TEST-001").Return(nil, nil)
	s.repo.On("GetObatSatuanByLabel", "Test ObatSatuan").Return(nil, nil)
	s.repo.On("CreateObatSatuan", mock.AnythingOfType("*models.ObatSatuan")).Return(nil)

	result, err := s.svc.CreateObatSatuan(context.Background(), req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Code, result.Code)
	s.Equal(req.Label, result.Label)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObatSatuan_DuplicateCode() {
	req := &dto.CreateObatSatuanRequest{
		Code:  "SAT-DUP",
		Label: "Test",
	}
	actor := superadminActor()
	existing := factories.NewObatSatuanFactory().Make()
	existing.Code = "SAT-DUP"

	s.repo.On("GetObatSatuanByCode", "SAT-DUP").Return(existing, nil)

	result, err := s.svc.CreateObatSatuan(context.Background(), req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusConflict, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObatSatuan_DuplicateLabel() {
	req := &dto.CreateObatSatuanRequest{
		Code:  "SAT-NEW",
		Label: "Dup Label",
	}
	actor := superadminActor()
	existing := factories.NewObatSatuanFactory().Make()
	existing.Label = "Dup Label"

	s.repo.On("GetObatSatuanByCode", "SAT-NEW").Return(nil, nil)
	s.repo.On("GetObatSatuanByLabel", "Dup Label").Return(existing, nil)

	result, err := s.svc.CreateObatSatuan(context.Background(), req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusConflict, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObatSatuan_Forbidden() {
	req := &dto.CreateObatSatuanRequest{
		Code:  "SAT-TEST",
		Label: "Test",
	}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateObatSatuan(context.Background(), req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObatSatuan_RepoError() {
	req := &dto.CreateObatSatuanRequest{
		Code:  "SAT-TEST",
		Label: "Test",
	}
	actor := superadminActor()

	s.repo.On("GetObatSatuanByCode", "SAT-TEST").Return(nil, nil)
	s.repo.On("GetObatSatuanByLabel", "Test").Return(nil, nil)
	s.repo.On("CreateObatSatuan", mock.AnythingOfType("*models.ObatSatuan")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateObatSatuan(context.Background(), req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatSatuanByID_Success() {
	actor := superadminActor()
	item := factories.NewObatSatuanFactory().Make()
	item.ID = 1

	s.repo.On("GetObatSatuanByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetObatSatuanByID(context.Background(), 1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
	s.Equal(item.Code, result.Code)
	s.Equal(item.Label, result.Label)
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatSatuanByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetObatSatuanByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetObatSatuanByID(context.Background(), 999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatSatuanByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetObatSatuanByID(context.Background(), 1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObatSatuan_Success() {
	actor := superadminActor()
	filter := &dto.FilterObatSatuanRequest{}
	items := []models.ObatSatuan{
		*factories.NewObatSatuanFactory().Make(),
		*factories.NewObatSatuanFactory().Make(),
	}

	s.repo.On("ListObatSatuan", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListObatSatuan(context.Background(), 1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObatSatuan_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterObatSatuanRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListObatSatuan(context.Background(), 1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObatSatuan_Success() {
	actor := superadminActor()
	existing := factories.NewObatSatuanFactory().Make()
	existing.ID = 1
	existing.Code = "SAT-OLD"
	existing.Label = "Old Label"

	newCode := "SAT-NEW"
	newLabel := "New Label"
	req := &dto.UpdateObatSatuanRequest{
		Code:  &newCode,
		Label: &newLabel,
	}

	s.repo.On("GetObatSatuanByID", int64(1)).Return(existing, nil)
	s.repo.On("GetObatSatuanByCode", "SAT-NEW").Return(nil, nil)
	s.repo.On("GetObatSatuanByLabel", "New Label").Return(nil, nil)
	s.repo.On("UpdateObatSatuan", mock.AnythingOfType("*models.ObatSatuan")).Return(nil)

	result, err := s.svc.UpdateObatSatuan(context.Background(), 1, req, actor)

	s.NoError(err)
	s.Equal(newCode, result.Code)
	s.Equal(newLabel, result.Label)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObatSatuan_DuplicateCode() {
	actor := superadminActor()
	existing := factories.NewObatSatuanFactory().Make()
	existing.ID = 1
	existing.Code = "SAT-OLD"

	duplicate := factories.NewObatSatuanFactory().Make()
	duplicate.Code = "SAT-DUP"

	newCode := "SAT-DUP"
	req := &dto.UpdateObatSatuanRequest{Code: &newCode}

	s.repo.On("GetObatSatuanByID", int64(1)).Return(existing, nil)
	s.repo.On("GetObatSatuanByCode", "SAT-DUP").Return(duplicate, nil)

	result, err := s.svc.UpdateObatSatuan(context.Background(), 1, req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusConflict, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObatSatuan_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateObatSatuanRequest{}

	s.repo.On("GetObatSatuanByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateObatSatuan(context.Background(), 999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObatSatuan_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateObatSatuanRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateObatSatuan(context.Background(), 1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObatSatuan_Success() {
	actor := superadminActor()
	existing := factories.NewObatSatuanFactory().Make()
	existing.ID = 1

	s.repo.On("GetObatSatuanByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteObatSatuan", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteObatSatuan(context.Background(), 1, actor)

	s.NoError(err)
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObatSatuan_NotFound() {
	actor := superadminActor()

	s.repo.On("GetObatSatuanByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteObatSatuan(context.Background(), 999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObatSatuan_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteObatSatuan(context.Background(), 1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}
