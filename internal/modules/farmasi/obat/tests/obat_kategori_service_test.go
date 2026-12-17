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
// ObatKategori, memakai s.svc / s.repo yang SAMA (satu service & repository
// untuk seluruh sub-module obat).

func (s *FarmasiObatServiceTestSuite) Test_CreateObatKategori_Superadmin_Success() {
	req := &dto.CreateObatKategoriRequest{
		Code:  "KAT-TEST-001",
		Label: "Test ObatKategori",
	}
	actor := superadminActor()

	// cek duplikat code & label → tidak ada data
	s.repo.On("GetObatKategoriByCode", "KAT-TEST-001").Return(nil, nil)
	s.repo.On("GetObatKategoriByLabel", "Test ObatKategori").Return(nil, nil)
	s.repo.On("CreateObatKategori", mock.AnythingOfType("*models.ObatKategori")).Return(nil)

	result, err := s.svc.CreateObatKategori(context.Background(), req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Code, result.Code)
	s.Equal(req.Label, result.Label)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObatKategori_DuplicateCode() {
	req := &dto.CreateObatKategoriRequest{
		Code:  "KAT-DUP",
		Label: "Test",
	}
	actor := superadminActor()
	existing := factories.NewObatKategoriFactory().Make()
	existing.Code = "KAT-DUP"

	s.repo.On("GetObatKategoriByCode", "KAT-DUP").Return(existing, nil)

	result, err := s.svc.CreateObatKategori(context.Background(), req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusConflict, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObatKategori_DuplicateLabel() {
	req := &dto.CreateObatKategoriRequest{
		Code:  "KAT-NEW",
		Label: "Dup Label",
	}
	actor := superadminActor()
	existing := factories.NewObatKategoriFactory().Make()
	existing.Label = "Dup Label"

	s.repo.On("GetObatKategoriByCode", "KAT-NEW").Return(nil, nil)
	s.repo.On("GetObatKategoriByLabel", "Dup Label").Return(existing, nil)

	result, err := s.svc.CreateObatKategori(context.Background(), req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusConflict, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObatKategori_Forbidden() {
	req := &dto.CreateObatKategoriRequest{
		Code:  "KAT-TEST",
		Label: "Test",
	}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateObatKategori(context.Background(), req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObatKategori_RepoError() {
	req := &dto.CreateObatKategoriRequest{
		Code:  "KAT-TEST",
		Label: "Test",
	}
	actor := superadminActor()

	s.repo.On("GetObatKategoriByCode", "KAT-TEST").Return(nil, nil)
	s.repo.On("GetObatKategoriByLabel", "Test").Return(nil, nil)
	s.repo.On("CreateObatKategori", mock.AnythingOfType("*models.ObatKategori")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateObatKategori(context.Background(), req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatKategoriByID_Success() {
	actor := superadminActor()
	item := factories.NewObatKategoriFactory().Make()
	item.ID = 1

	s.repo.On("GetObatKategoriByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetObatKategoriByID(context.Background(), 1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
	s.Equal(item.Code, result.Code)
	s.Equal(item.Label, result.Label)
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatKategoriByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetObatKategoriByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetObatKategoriByID(context.Background(), 999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatKategoriByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetObatKategoriByID(context.Background(), 1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObatKategori_Success() {
	actor := superadminActor()
	filter := &dto.FilterObatKategoriRequest{}
	items := []models.ObatKategori{
		*factories.NewObatKategoriFactory().Make(),
		*factories.NewObatKategoriFactory().Make(),
	}

	s.repo.On("ListObatKategori", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListObatKategori(context.Background(), 1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObatKategori_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterObatKategoriRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListObatKategori(context.Background(), 1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObatKategori_Success() {
	actor := superadminActor()
	existing := factories.NewObatKategoriFactory().Make()
	existing.ID = 1
	existing.Code = "KAT-OLD"
	existing.Label = "Old Label"

	newCode := "KAT-NEW"
	newLabel := "New Label"
	req := &dto.UpdateObatKategoriRequest{
		Code:  &newCode,
		Label: &newLabel,
	}

	s.repo.On("GetObatKategoriByID", int64(1)).Return(existing, nil)
	s.repo.On("GetObatKategoriByCode", "KAT-NEW").Return(nil, nil)
	s.repo.On("GetObatKategoriByLabel", "New Label").Return(nil, nil)
	s.repo.On("UpdateObatKategori", mock.AnythingOfType("*models.ObatKategori")).Return(nil)

	result, err := s.svc.UpdateObatKategori(context.Background(), 1, req, actor)

	s.NoError(err)
	s.Equal(newCode, result.Code)
	s.Equal(newLabel, result.Label)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObatKategori_DuplicateCode() {
	actor := superadminActor()
	existing := factories.NewObatKategoriFactory().Make()
	existing.ID = 1
	existing.Code = "KAT-OLD"

	duplicate := factories.NewObatKategoriFactory().Make()
	duplicate.Code = "KAT-DUP"

	newCode := "KAT-DUP"
	req := &dto.UpdateObatKategoriRequest{Code: &newCode}

	s.repo.On("GetObatKategoriByID", int64(1)).Return(existing, nil)
	s.repo.On("GetObatKategoriByCode", "KAT-DUP").Return(duplicate, nil)

	result, err := s.svc.UpdateObatKategori(context.Background(), 1, req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusConflict, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObatKategori_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateObatKategoriRequest{}

	s.repo.On("GetObatKategoriByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateObatKategori(context.Background(), 999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObatKategori_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateObatKategoriRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateObatKategori(context.Background(), 1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObatKategori_Success() {
	actor := superadminActor()
	existing := factories.NewObatKategoriFactory().Make()
	existing.ID = 1

	s.repo.On("GetObatKategoriByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteObatKategori", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteObatKategori(context.Background(), 1, actor)

	s.NoError(err)
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObatKategori_NotFound() {
	actor := superadminActor()

	s.repo.On("GetObatKategoriByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteObatKategori(context.Background(), 999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObatKategori_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteObatKategori(context.Background(), 1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}
