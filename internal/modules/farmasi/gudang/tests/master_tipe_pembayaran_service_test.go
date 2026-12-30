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
// MasterTipePembayaran, memakai s.svc / s.repo yang SAMA (satu service & repository
// untuk seluruh sub-module gudang).

func (s *FarmasiGudangServiceTestSuite) Test_CreateMasterTipePembayaran_Superadmin_Success() {
	req := &dto.CreateMasterTipePembayaranRequest{Name: "Test MasterTipePembayaran"}
	actor := superadminActor()

	s.repo.On("CreateMasterTipePembayaran", mock.AnythingOfType("*models.MasterTipePembayaran")).Return(nil)

	result, err := s.svc.CreateMasterTipePembayaran(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateMasterTipePembayaran_Forbidden() {
	req := &dto.CreateMasterTipePembayaranRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateMasterTipePembayaran(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateMasterTipePembayaran_RepoError() {
	req := &dto.CreateMasterTipePembayaranRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreateMasterTipePembayaran", mock.AnythingOfType("*models.MasterTipePembayaran")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateMasterTipePembayaran(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetMasterTipePembayaranByID_Success() {
	actor := superadminActor()
	item := factories.NewMasterTipePembayaranFactory().Make()
	item.ID = 1

	s.repo.On("GetMasterTipePembayaranByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetMasterTipePembayaranByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetMasterTipePembayaranByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetMasterTipePembayaranByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetMasterTipePembayaranByID(context.Background(),999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_GetMasterTipePembayaranByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetMasterTipePembayaranByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListMasterTipePembayaran_Success() {
	actor := superadminActor()
	filter := &dto.FilterMasterTipePembayaranRequest{}
	items := []models.MasterTipePembayaran{
		*factories.NewMasterTipePembayaranFactory().Make(),
		*factories.NewMasterTipePembayaranFactory().Make(),
	}

	s.repo.On("ListMasterTipePembayaran", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListMasterTipePembayaran(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListMasterTipePembayaran_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterMasterTipePembayaranRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListMasterTipePembayaran(context.Background(),1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateMasterTipePembayaran_Success() {
	actor := superadminActor()
	existing := factories.NewMasterTipePembayaranFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdateMasterTipePembayaranRequest{Name: &newName}

	s.repo.On("GetMasterTipePembayaranByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateMasterTipePembayaran", mock.AnythingOfType("*models.MasterTipePembayaran")).Return(nil)

	result, err := s.svc.UpdateMasterTipePembayaran(context.Background(),1, req, actor)

	s.NoError(err)
	s.Equal(newName, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateMasterTipePembayaran_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateMasterTipePembayaranRequest{}

	s.repo.On("GetMasterTipePembayaranByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateMasterTipePembayaran(context.Background(),999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateMasterTipePembayaran_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateMasterTipePembayaranRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateMasterTipePembayaran(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteMasterTipePembayaran_Success() {
	actor := superadminActor()
	existing := factories.NewMasterTipePembayaranFactory().Make()
	existing.ID = 1

	s.repo.On("GetMasterTipePembayaranByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteMasterTipePembayaran", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteMasterTipePembayaran(context.Background(),1, actor)

	s.NoError(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteMasterTipePembayaran_NotFound() {
	actor := superadminActor()

	s.repo.On("GetMasterTipePembayaranByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteMasterTipePembayaran(context.Background(),999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteMasterTipePembayaran_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteMasterTipePembayaran(context.Background(),1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}
