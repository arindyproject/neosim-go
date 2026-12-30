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
// Log, memakai s.svc / s.repo yang SAMA (satu service & repository
// untuk seluruh sub-module gudang).

func (s *FarmasiGudangServiceTestSuite) Test_CreateLog_Superadmin_Success() {
	req := &dto.CreateLogRequest{Name: "Test Log"}
	actor := superadminActor()

	s.repo.On("CreateLog", mock.AnythingOfType("*models.Log")).Return(nil)

	result, err := s.svc.CreateLog(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateLog_Forbidden() {
	req := &dto.CreateLogRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateLog(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateLog_RepoError() {
	req := &dto.CreateLogRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreateLog", mock.AnythingOfType("*models.Log")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateLog(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetLogByID_Success() {
	actor := superadminActor()
	item := factories.NewLogFactory().Make()
	item.ID = 1

	s.repo.On("GetLogByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetLogByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetLogByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetLogByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetLogByID(context.Background(),999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_GetLogByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetLogByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListLog_Success() {
	actor := superadminActor()
	filter := &dto.FilterLogRequest{}
	items := []models.Log{
		*factories.NewLogFactory().Make(),
		*factories.NewLogFactory().Make(),
	}

	s.repo.On("ListLog", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListLog(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListLog_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterLogRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListLog(context.Background(),1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateLog_Success() {
	actor := superadminActor()
	existing := factories.NewLogFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdateLogRequest{Name: &newName}

	s.repo.On("GetLogByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateLog", mock.AnythingOfType("*models.Log")).Return(nil)

	result, err := s.svc.UpdateLog(context.Background(),1, req, actor)

	s.NoError(err)
	s.Equal(newName, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateLog_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateLogRequest{}

	s.repo.On("GetLogByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateLog(context.Background(),999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateLog_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateLogRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateLog(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteLog_Success() {
	actor := superadminActor()
	existing := factories.NewLogFactory().Make()
	existing.ID = 1

	s.repo.On("GetLogByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteLog", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteLog(context.Background(),1, actor)

	s.NoError(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteLog_NotFound() {
	actor := superadminActor()

	s.repo.On("GetLogByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteLog(context.Background(),999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteLog_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteLog(context.Background(),1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}
