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
// ObatGolongan, memakai s.svc / s.repo yang SAMA (satu service & repository
// untuk seluruh sub-module obat).

func (s *FarmasiObatServiceTestSuite) Test_CreateObatGolongan_Superadmin_Success() {
	req := &dto.CreateObatGolonganRequest{
		Code:  "GOL-TEST-001",
		Label: "Test ObatGolongan",
	}
	actor := superadminActor()

	// cek duplikat code & label → tidak ada data
	s.repo.On("GetObatGolonganByCode", "GOL-TEST-001").Return(nil, nil)
	s.repo.On("GetObatGolonganByLabel", "Test ObatGolongan").Return(nil, nil)
	s.repo.On("CreateObatGolongan", mock.AnythingOfType("*models.ObatGolongan")).Return(nil)

	result, err := s.svc.CreateObatGolongan(context.Background(), req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Code, result.Code)
	s.Equal(req.Label, result.Label)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObatGolongan_DuplicateCode() {
	req := &dto.CreateObatGolonganRequest{
		Code:  "GOL-DUP",
		Label: "Test",
	}
	actor := superadminActor()
	existing := factories.NewObatGolonganFactory().Make()
	existing.Code = "GOL-DUP"

	s.repo.On("GetObatGolonganByCode", "GOL-DUP").Return(existing, nil)

	result, err := s.svc.CreateObatGolongan(context.Background(), req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusConflict, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObatGolongan_DuplicateLabel() {
	req := &dto.CreateObatGolonganRequest{
		Code:  "GOL-NEW",
		Label: "Dup Label",
	}
	actor := superadminActor()
	existing := factories.NewObatGolonganFactory().Make()
	existing.Label = "Dup Label"

	s.repo.On("GetObatGolonganByCode", "GOL-NEW").Return(nil, nil)
	s.repo.On("GetObatGolonganByLabel", "Dup Label").Return(existing, nil)

	result, err := s.svc.CreateObatGolongan(context.Background(), req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusConflict, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObatGolongan_Forbidden() {
	req := &dto.CreateObatGolonganRequest{
		Code:  "GOL-TEST",
		Label: "Test",
	}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateObatGolongan(context.Background(), req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObatGolongan_RepoError() {
	req := &dto.CreateObatGolonganRequest{
		Code:  "GOL-TEST",
		Label: "Test",
	}
	actor := superadminActor()

	s.repo.On("GetObatGolonganByCode", "GOL-TEST").Return(nil, nil)
	s.repo.On("GetObatGolonganByLabel", "Test").Return(nil, nil)
	s.repo.On("CreateObatGolongan", mock.AnythingOfType("*models.ObatGolongan")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateObatGolongan(context.Background(), req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatGolonganByID_Success() {
	actor := superadminActor()
	item := factories.NewObatGolonganFactory().Make()
	item.ID = 1

	s.repo.On("GetObatGolonganByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetObatGolonganByID(context.Background(), 1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
	s.Equal(item.Code, result.Code)
	s.Equal(item.Label, result.Label)
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatGolonganByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetObatGolonganByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetObatGolonganByID(context.Background(), 999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatGolonganByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetObatGolonganByID(context.Background(), 1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObatGolongan_Success() {
	actor := superadminActor()
	filter := &dto.FilterObatGolonganRequest{}
	items := []models.ObatGolongan{
		*factories.NewObatGolonganFactory().Make(),
		*factories.NewObatGolonganFactory().Make(),
	}

	s.repo.On("ListObatGolongan", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListObatGolongan(context.Background(), 1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObatGolongan_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterObatGolonganRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListObatGolongan(context.Background(), 1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObatGolongan_Success() {
	actor := superadminActor()
	existing := factories.NewObatGolonganFactory().Make()
	existing.ID = 1
	existing.Code = "GOL-OLD"
	existing.Label = "Old Label"

	newCode := "GOL-NEW"
	newLabel := "New Label"
	req := &dto.UpdateObatGolonganRequest{
		Code:  &newCode,
		Label: &newLabel,
	}

	s.repo.On("GetObatGolonganByID", int64(1)).Return(existing, nil)
	s.repo.On("GetObatGolonganByCode", "GOL-NEW").Return(nil, nil)
	s.repo.On("GetObatGolonganByLabel", "New Label").Return(nil, nil)
	s.repo.On("UpdateObatGolongan", mock.AnythingOfType("*models.ObatGolongan")).Return(nil)

	result, err := s.svc.UpdateObatGolongan(context.Background(), 1, req, actor)

	s.NoError(err)
	s.Equal(newCode, result.Code)
	s.Equal(newLabel, result.Label)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObatGolongan_DuplicateCode() {
	actor := superadminActor()
	existing := factories.NewObatGolonganFactory().Make()
	existing.ID = 1
	existing.Code = "GOL-OLD"

	duplicate := factories.NewObatGolonganFactory().Make()
	duplicate.Code = "GOL-DUP"

	newCode := "GOL-DUP"
	req := &dto.UpdateObatGolonganRequest{Code: &newCode}

	s.repo.On("GetObatGolonganByID", int64(1)).Return(existing, nil)
	s.repo.On("GetObatGolonganByCode", "GOL-DUP").Return(duplicate, nil)

	result, err := s.svc.UpdateObatGolongan(context.Background(), 1, req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusConflict, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObatGolongan_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateObatGolonganRequest{}

	s.repo.On("GetObatGolonganByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateObatGolongan(context.Background(), 999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObatGolongan_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateObatGolonganRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateObatGolongan(context.Background(), 1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObatGolongan_Success() {
	actor := superadminActor()
	existing := factories.NewObatGolonganFactory().Make()
	existing.ID = 1

	s.repo.On("GetObatGolonganByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteObatGolongan", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteObatGolongan(context.Background(), 1, actor)

	s.NoError(err)
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObatGolongan_NotFound() {
	actor := superadminActor()

	s.repo.On("GetObatGolonganByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteObatGolongan(context.Background(), 999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObatGolongan_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteObatGolongan(context.Background(), 1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}
